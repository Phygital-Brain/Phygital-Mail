package app

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Phygital-Brain/phygital-mail/backend"
	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/icons"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// The search is the mail list's own: the top bar's field takes the text, the
// results replace the rows in the same place, and what the old search
// palette found besides mail (Assistant conversations, contacts, attachments,
// the app's commands) is shown as short sections above them.

// searchFew is how many hits of each other kind a search shows.
const searchFew = 3

// hitItem is a line of a section above the mail results: what it shows and
// what choosing it does.
type hitItem struct {
	icon, title, sub string
	avatar           string    // the name its avatar shows, in place of the icon
	meta             string    // in place of when, as a contact's mail count
	when             time.Time // zero for none
	open             func()
	acts             func() []hitAct // its context menu; nil for none
}

// hitAct is an item of a hit's context menu.
type hitAct struct {
	title string
	run   func()
}

// hitGroup is a section: its heading and lines; total, when not 0, is how
// many there are in all.
type hitGroup struct {
	title string
	total int
	items []hitItem
}

// searchView is the view a search opens in: the one shown, unless it draws no
// search (Drafts, the Outbox, none yet), where it is the unified inbox.
func (p *mailPage) searchView() core.View {
	v := p.view
	if _, drafts := draftsOf(p.folders, v); drafts || v.Unified == "outbox" || v.Unified == "scheduled" || v == (core.View{}) {
		v = core.View{Unified: "inbox"}
	}
	return v
}

// openSearch puts the cursor in the top bar's search field, as ⌘K and ⌘F do:
// on the Mail page, whatever page the route shows, and with no mail or draft
// open over the list. It leaves a compose and a view being edited as any
// navigation does.
func (a *App) openSearch() {
	if a.leaveCompose(a.openSearch) || a.mail.askToLeave(a.openSearch) {
		return
	}
	p := a.mail
	if a.route.Page != PageMail {
		a.navigate(Route{Page: PageMail, View: p.searchView()})
	} else if p.viewEdit != nil {
		a.navigate(a.route) // closes the editor
	}
	if p.reading(p.isDraftsView()) {
		p.closeReader()
	}
	p.searchOpen, p.focusSearch, p.fieldFocused = true, true, false
}

// searchFor shows the mail page and opens the search afresh on query and
// filters sf, in the view left there unless it draws no search.
func (p *mailPage) searchFor(query string, sf searchFilters) {
	p.a.navigate(Route{Page: PageMail, View: p.searchView()})
	p.closeSearch()
	p.searchOpen, p.query, p.sf = true, query, sf
	p.runSearch()
}

// mailFrom lists the synced mail from addr in every account: the search,
// filtered by sender.
func (p *mailPage) mailFrom(addr string) {
	p.searchFor("", searchFilters{from: addr, fromExact: true, accSet: true})
}

// escapeSearch is Escape in the search: it clears the text first, then leaves
// the search, which shows the list again where it was.
func (p *mailPage) escapeSearch() {
	if p.query != "" {
		p.query = ""
		p.runSearch()
		return
	}
	p.closeSearch()
}

// searchKey is the search field's keys: ↑↓ move through the results and wrap,
// ↵ opens the chosen one, ⌘↵ hands the query to Assistant, Escape clears and
// then leaves.
func (p *mailPage) searchKey(k ui.TextKey) bool {
	switch {
	case k.Mods == 0 && k.Key == ui.KeyEscape:
		if k.Text() != "" {
			k.SetText("")
		}
		p.escapeSearch()
	case k.Mods == 0 && (k.Key == ui.KeyDown || k.Key == ui.KeyUp):
		p.moveFound(k.Key == ui.KeyUp)
	case k.Mods == 0 && k.Key == ui.KeyEnter:
		p.openFound()
	case k.Mods == ui.Cmd && k.Key == ui.KeyEnter:
		if q := strings.TrimSpace(k.Text()); q != "" {
			p.a.askAssistant(q)
		}
	default:
		return false
	}
	return true
}

// wrapStep is the index after i of n, or before it when up, wrapping.
func wrapStep(i, n int, up bool) int {
	if up {
		return (i + n - 1) % n
	}
	return (i + 1) % n
}

// moveFound moves the choice one result down or up, over the section
// headings.
func (p *mailPage) moveFound(up bool) {
	es := p.shownEntries
	ls := p.ls()
	n := len(es)
	if n == 0 {
		return
	}
	i := ls.cur
	for range n {
		if i < 0 && up {
			i = 0
		}
		i = wrapStep(i, n, up)
		if es[i].head == "" && es[i].sect == "" {
			break
		}
	}
	ls.list.Choose(i) // the list keeps the choice with its item
	ls.sel.Clear()
	ls.sel.Add(p.entryKey(es[i], p.shownRows))
	ls.list.ScrollIntoView(i)
}

// openFound opens the result chosen, as ↵ in the list does.
func (p *mailPage) openFound() {
	es, rows := p.shownEntries, p.shownRows
	i := p.ls().cur
	if i < 0 || i >= len(es) {
		return
	}
	switch e := es[i]; {
	case e.hit:
		if open := p.hitFlat[e.row].open; open != nil {
			open()
		}
	case e.head == "" && e.sect == "" && e.group == "" && e.row < len(rows):
		p.openItem(rows[e.row])
	}
}

// entryKey is the identity of an entry of the list, which keeps its choice.
func (p *mailPage) entryKey(e listEntry, rows []mailItem) string {
	switch {
	case e.group != "":
		return "g:" + e.group // two groups may share a name
	case e.head != "":
		return "h:" + e.head
	case e.sect != "":
		return "s:" + e.sect
	case e.hit:
		return "x:" + strconv.Itoa(e.row)
	}
	return rows[e.row].key()
}

// hitEntries are the lines the sections add above the mail results.
func (p *mailPage) hitEntries() []listEntry {
	var out []listEntry
	i := 0
	for _, g := range p.hits {
		head := g.title
		if g.total > len(g.items) {
			head += " · " + strconv.Itoa(g.total)
		}
		out = append(out, listEntry{sect: head})
		for range g.items {
			out = append(out, listEntry{hit: true, row: i})
			i++
		}
	}
	return out
}

// firstEntry is the entry a new search chooses: the mail that is open, else
// the first mail result, else the first hit; -1 for none.
func (p *mailPage) firstEntry(es []listEntry, open func(it mailItem) bool) int {
	mail, hit := -1, -1
	for i, e := range es {
		switch {
		case e.head != "" || e.sect != "" || e.group != "":
		case e.hit:
			if hit < 0 {
				hit = i
			}
		default:
			if open != nil && open(p.results[e.row]) {
				return i
			}
			if mail < 0 {
				mail = i
			}
		}
	}
	if mail >= 0 {
		return mail
	}
	return hit
}

// sectionHead is a section's heading: a quiet caption, as a date's.
func (p *mailPage) sectionHead(c *ui.Context, head string) {
	t, th := theme.Of(c), c.Theme()
	kit.Text(c, head, theme.TextCaption).FontWeight(500).TextColor(t.Faint).Padding(th.Space(3), th.Space(2), th.Space(1), theme.RowPadLeft+theme.RowDot)
}

// hitRow is one line of a section: its picture, its name, what else there is
// to know, and when. A click opens it; its context menu has the rest.
func (p *mailPage) hitRow(c *ui.Context, h hitItem) ui.Element {
	t, th := theme.Of(c), c.Theme()
	row := ui.Row(c).Height(theme.HitHeight).FillWidth().AlignItems(ui.Center).Padding(0, theme.RowPadRight, 0, theme.RowPadLeft).Label(h.title)
	row.Children(func() {
		ui.Row(c).Width(theme.RowDot).Shrink(0).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			if h.avatar != "" {
				kit.AvatarSized(c, h.avatar, theme.HitAvatar)
			} else {
				ui.Icon(c, icons.Get(h.icon)).Size(theme.IconSm, theme.IconSm).TextColor(t.Muted).Role(ui.RoleNone)
			}
		})
		ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Gap(th.Space(3)).AlignItems(ui.Center).Padding(0, 0, 0, th.Space(2)).Children(func() {
			ui.Text(c, h.title).FontSize(theme.TextRow).FontWeight(500).TextColor(t.Foreground).SingleLine().Shrink(1)
			if h.sub != "" {
				ui.Text(c, h.sub).FontSize(theme.TextRow).TextColor(t.Muted).SingleLine().Shrink(subjectShrink)
			}
		})
		when := h.meta
		if when == "" && !h.when.IsZero() {
			when = listTime(p.a.clock.Now(), h.when)
		}
		if when != "" {
			kit.Text(c, when, theme.TextDate).TextColor(t.Faint).SingleLine().Shrink(0)
		}
	})
	if row.RowClicked() && h.open != nil {
		h.open()
	}
	if h.acts != nil {
		row.ContextMenu(func(m *ui.Menu) {
			for _, act := range h.acts() {
				if m.Item(act.title).Chosen() {
					act.run()
				}
			}
		})
	}
	return row
}

// hitFrame does what a hit's menu left to the frame: the address to copy, the
// conversation delete to confirm.
func (p *mailPage) hitFrame(c *ui.Context) {
	if p.hitClip != "" {
		c.WriteClipboard(p.hitClip)
		p.hitClip = ""
	}
	if !p.hitDelAsk {
		return
	}
	kit.Dialog(c, &p.hitDelAsk, i18n.T("palette.delete.title"),
		kit.DialogOpts{Size: kit.DialogSm, Alert: true, Desc: i18n.T("palette.delete.desc"), Close: i18n.T("common.close")}, nil, func() {
			kit.Button(c, i18n.T("common.cancel"), kit.ButtonOpts{Variant: kit.Outline}).OnClick(func() { p.hitDelAsk = false })
			kit.Button(c, i18n.T("common.delete"), kit.ButtonOpts{Variant: kit.Ghost, Tone: kit.ToneDanger}).OnClick(func() {
				p.hitDelAsk = false
				p.a.deleteConversation(p.hitDelID)
				p.a.writes.Idle(func() {
					if p.searched {
						p.search()
					}
				})
			})
		})
}

// findHits asks core for the other kinds' hits of sq: a few conversations,
// contacts and attachments.
func (p *mailPage) findHits(ctx context.Context, sq core.SearchQuery) ([]hitGroup, error) {
	if sq.Text == "" {
		return nil, nil // filters alone: these kinds have nothing to filter
	}
	res, err := p.a.svc.Find(ctx, core.FindQuery{SearchQuery: sq, Limit: searchFew})
	if err != nil {
		return nil, err
	}
	return p.hitGroups(res, sq), nil
}

// hitGroups are the sections for what Find found: conversations, contacts,
// attachments, then the app's commands whose names hold the text (not while
// filtering).
func (p *mailPage) hitGroups(r core.FindResult, sq core.SearchQuery) []hitGroup {
	var out []hitGroup
	add := func(kind string, total int, items []hitItem) {
		if len(items) > 0 {
			out = append(out, hitGroup{title: kindLabel(kind), total: total, items: items})
		}
	}
	add("conversation", r.Conversations.Total, p.convItems(r.Conversations.Items))
	add("contact", r.Contacts.Total, p.contactItems(r.Contacts.Items, sq.Text))
	add("attachment", r.Attachments.Total, p.attachmentItems(r.Attachments.Items))
	if !sq.Filtered() {
		if acts := p.actions(sq.Text); len(acts) > 0 {
			out = append(out, hitGroup{title: i18n.T("palette.actions"), items: acts})
		}
	}
	return out
}

func kindLabel(kind string) string { return i18n.T("palette.kind." + cmp.Or(kind, "all")) }

func (p *mailPage) convItems(cs []core.Conversation) []hitItem {
	out := make([]hitItem, 0, len(cs))
	for _, cv := range cs {
		id := cv.ID
		open := func() { p.a.navigate(Route{Page: PageAssistant, ConversationID: id}) }
		out = append(out, hitItem{icon: "label-chat-3", title: cmp.Or(cv.Title, i18n.T("ask.new")), when: cv.UpdatedAt, open: open,
			acts: func() []hitAct {
				return []hitAct{
					{i18n.T("palette.hint.open"), open},
					{i18n.T("ask.delete"), func() { p.hitDelAsk, p.hitDelID = true, id }},
				}
			}})
	}
	return out
}

func (p *mailPage) contactItems(cs []core.Contact, text string) []hitItem {
	q := strings.ToLower(strings.TrimSpace(text))
	out := make([]hitItem, 0, len(cs))
	for _, ct := range cs {
		addr := ct.Address
		sub := addr
		if q != "" && !strings.Contains(strings.ToLower(addr), q) {
			for _, ea := range ct.Addresses {
				if strings.Contains(strings.ToLower(ea.Address), q) {
					sub = ea.Address
					break
				}
			}
		}
		if ct.Subtitle != "" {
			sub += " · " + ct.Subtitle
		}
		out = append(out, hitItem{icon: "user", avatar: cmp.Or(ct.Name, addr), title: cmp.Or(ct.Name, addr), sub: sub, when: ct.Last, meta: i18n.Tf("palette.contact.mails", ct.Messages),
			open: func() { p.a.openContact(addr) },
			acts: func() []hitAct {
				return []hitAct{
					{i18n.T("palette.action.compose"), func() { p.a.composeTo(addr) }},
					{i18n.T("palette.act.contact_mail"), func() { p.mailFrom(addr) }},
					{i18n.T("palette.act.copy_address"), func() { p.hitClip = addr }},
				}
			}})
	}
	return out
}

func (p *mailPage) attachmentItems(as []core.FoundAttachment) []hitItem {
	out := make([]hitItem, 0, len(as))
	for _, at := range as {
		info, id := at.AttachmentInfo, at.MessageID
		open := func() { p.a.OpenMessage(id) }
		out = append(out, hitItem{icon: "paperclip", title: at.Filename, sub: displayName(at.From) + " · " + at.Subject, when: at.Date, open: open,
			acts: func() []hitAct {
				return []hitAct{
					{i18n.T("palette.act.preview"), func() { p.a.openAttachment(info) }},
					{i18n.T("reader.save_as"), func() { p.a.saveAttachment(info) }},
					{i18n.T("palette.act.open_mail"), open},
				}
			}})
	}
	return out
}

// actions are the app's commands whose names hold the text.
func (p *mailPage) actions(text string) []hitItem {
	a := p.a
	all := []hitItem{
		{icon: "square-pen", title: i18n.T("palette.action.compose"), open: a.Compose},
		{icon: "sparkles", title: i18n.T("palette.action.new_conversation"), open: a.NewConversation},
		{icon: "file-pen", title: i18n.T("palette.action.drafts"), open: func() { a.navigate(Route{Page: PageMail, View: p.firstDrafts()}) }},
		{icon: "check", title: i18n.T("palette.action.mark_all_read"), open: p.markAllReadAction},
		{icon: "trash-2", title: i18n.T("palette.action.empty_trash"), open: func() { p.emptyRoleAction("trash") }},
		{icon: "spam", title: i18n.T("palette.action.empty_spam"), open: func() { p.emptyRoleAction("junk") }},
		{icon: "tag", title: i18n.T("palette.action.labels"), open: func() { a.navigate(Route{Page: PageSettings, Settings: "labels"}) }},
		{icon: "plus", title: i18n.T("palette.action.add_account"), open: a.openAddAccount},
		{icon: "settings", title: i18n.T("palette.action.settings"), open: a.OpenSettings},
	}
	q := []rune(strings.TrimSpace(text))
	return slices.DeleteFunc(all, func(it hitItem) bool {
		for i := range it.title {
			if matchAt(it.title[i:], q) > 0 {
				return false
			}
		}
		return len(q) > 0
	})
}

// emptyRoleAction empties the trash or the junk folder of the account shown,
// after the confirmation the folder's own menu asks.
func (p *mailPage) emptyRoleAction(role string) {
	a := p.a
	f := p.roleFolder(p.viewAccount(a.route.View), role)
	if f.ID == 0 {
		return
	}
	if why := a.unsupported(f.AccountID, backend.FeaturePurge); why != "" {
		a.toastAs(kit.ToastWarning, why)
		return
	}
	if f.Total == 0 {
		a.toast(i18n.T("mail.folder_empty"))
		return
	}
	a.navigate(Route{Page: PageMail, View: core.View{FolderID: f.ID}})
	p.confirmEmptyFolder(f.ID, role, f.AccountID)
}

func (p *mailPage) markAllReadAction() {
	a := p.a
	v := a.route.View
	if a.route.Page != PageMail {
		v = core.View{Unified: "inbox"}
		a.navigate(Route{Page: PageMail, View: v})
	}
	p.markViewAsRead(v)
}

// firstDrafts is the first account's drafts, the local drafts where it has
// no folder for them.
func (p *mailPage) firstDrafts() core.View {
	if len(p.a.accounts) == 0 {
		return core.View{Unified: "inbox"}
	}
	acc := p.a.accounts[0].ID
	for _, f := range p.folders[acc] {
		if f.Role == "drafts" {
			return core.View{FolderID: f.ID}
		}
	}
	return localDrafts(acc)
}

// searchCount is the top bar's count of the results: "" until they are in.
func (p *mailPage) searchCount() string {
	if !p.searched || p.searching.loading && len(p.results) == 0 {
		return ""
	}
	n := strconv.Itoa(len(p.results))
	if len(p.results) >= searchLimit {
		n += "+"
	}
	return i18n.Tf("mail.search.count", n)
}
