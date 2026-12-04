package app

import (
	"cmp"
	"slices"
	"strconv"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/icons"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// Content is the Mail page: one column on the window, either the list of the
// view or, once a mail (or a draft) is opened, that mail in its place. Each
// has its own 76 high top bar.
func (p *mailPage) Content(c *ui.Context) {
	a, th := p.a, c.Theme()
	p.viewDeleteDialog(c)
	p.viewLeaveDialog(c)
	if p.viewEdit != nil || p.reading(p.isDraftsView()) {
		p.fieldFocused = false // the bar's field is not built: it has no cursor
		if !p.searched {
			p.searchOpen = false // the filters wait for the next search
		}
	}
	if e := p.viewEdit; e != nil {
		kit.Panel(c, theme.RailRadius).Grow(1).Margin(theme.RailMargin, theme.RailMargin, theme.RailMargin, th.Space(2)).Children(func() { e.view(c) })
		return
	}
	_, isDrafts := draftsOf(p.folders, p.view)
	if p.reading(isDrafts) && !isDrafts {
		p.splitView(c)
		return
	}
	if p.reading(isDrafts) {
		p.readerBar(c, isDrafts)
		ui.Column(c).Grow(1).MinHeight(0).Margin(0, 0, theme.RailMargin, 0).Children(func() {
			if isDrafts {
				p.draftPane(c)
			} else {
				p.reader.view(c)
			}
		})
		return
	}
	p.listBar(c)
	a.statusStrip(c)
	ui.Column(c).Grow(1).MinHeight(0).Margin(0, 0, theme.RailMargin, 0).Children(func() {
		switch {
		case p.searched:
			p.listView(c)
		case p.view.Unified == "outbox":
			p.outboxView(c, i18n.T("mail.outbox"), p.outbox, "")
		case p.view.Unified == "scheduled":
			p.outboxView(c, i18n.T("mail.scheduled"), p.scheduled, i18n.T("scheduled.note"))
		case isDrafts:
			p.draftsView(c)
		default:
			p.listView(c)
		}
	})
}

// splitView is an open mail with its list beside it: the list narrowed to a
// column of two-line rows on the left, its arrow keys moving through the mail,
// and the mail on the right under its own top bar. Escape, or a click on the
// list's title, widens the list again.
func (p *mailPage) splitView(c *ui.Context) {
	t, th := theme.Of(c), c.Theme()
	a := p.a
	if a.compose == nil && c.Shortcut(0, ui.KeyEscape) { // before the list, whose own Escape would take it; a reply's Escape is its own
		p.closeReader()
		return
	}
	ui.Row(c).Grow(1).MinHeight(0).FillWidth().AlignItems(ui.Stretch).Children(func() {
		ui.Column(c).Width(min(max(a.listWidth(), theme.ListMinWidth), theme.ListMaxWidth)).Shrink(0).MinHeight(0).Children(func() {
			title, sub := p.Title()
			p.bar(c).Padding(0, th.Space(3), 0, theme.MainPadLeft).Children(func() {
				kit.Pressable(c, kit.PressableOpts{Bare: true, OnClick: p.closeReader}).Label(i18n.Tf("mail.split.back", title)).
					Gap(th.Space(2)).AlignItems(ui.Center).Shrink(1).MinWidth(0).Children(func() {
					ui.Text(c, title).FontSize(theme.TextTitle).FontWeight(theme.Semibold).LetterSpacing(theme.TitleTracking).SingleLine().Shrink(1)
					if sub != "" {
						kit.Text(c, sub, theme.TextControl).TextColor(t.Faint).SingleLine().Shrink(0)
					}
				})
			})
			ui.Column(c).Grow(1).MinHeight(0).Margin(0, 0, theme.RailMargin, 0).Children(func() {
				p.compact = true
				p.listView(c)
				p.compact = false
			})
		})
		ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).BorderWidth(0, 0, 0, theme.Hairline).BorderColor(t.Border).Children(func() {
			if a.compose != nil { // the reply first, the mail it answers under it
				// The reply grows with its text (the page's content height, under the top bar)
				// and gives way to the mail under it; until the page says, it takes its share.
				// One column either way: ui.Column adds it to the tree as it is made.
				var panel ui.Element
				if h := a.compose.frame.ContentHeight(); h > 0 {
					_, winH := c.Size()
					fit := min(h+theme.TopBar+theme.RailMargin, winH-theme.ReplyMailMin-theme.RailMargin)
					panel = ui.Column(c).Height(max(theme.TopBar, fit)).Shrink(0)
				} else {
					panel = ui.Column(c).Grow(theme.ReplyShare).Basis(0).MinHeight(0)
				}
				kit.ToastAnchor(c, panel)
				panel.Children(func() { a.ComposeView(c) })
				ui.Column(c).Grow(1).Basis(0).MinHeight(theme.ReplyMailMin).Margin(0, 0, theme.RailMargin, 0).BorderWidth(theme.Hairline, 0, 0, 0).BorderColor(t.Border).
					Children(func() {
						p.reader.underReply = true
						p.reader.view(c)
						p.reader.underReply = false
					})
				return
			}
			p.inSplit = true
			p.readerBar(c, false)
			p.inSplit = false
			ui.Column(c).Grow(1).MinHeight(0).Margin(0, 0, theme.RailMargin, 0).Children(func() { p.reader.view(c) })
		})
	})
}

// replyInPane reports whether the open compose answers the mail open in the
// list's pane: a reply, reply all or forward started there shows in that pane,
// over the mail. Any other compose fills the window, as before.
func (p *mailPage) replyInPane() bool {
	ic := p.a.compose
	if ic == nil || p.a.route.ThreadID == 0 || ic.thread != p.a.route.ThreadID {
		return false
	}
	_, isDrafts := draftsOf(p.folders, p.view)
	if isDrafts || !p.reading(false) {
		return false
	}
	switch ic.mode {
	case "reply", "reply_all", "forward":
		return true
	}
	return false
}

// reading reports whether a mail (or draft) is open in place of the list.
func (p *mailPage) reading(isDrafts bool) bool {
	if isDrafts {
		return p.draftSel != 0
	}
	if p.view.Unified == "outbox" || p.view.Unified == "scheduled" {
		return false
	}
	return p.a.route.ThreadID != 0
}

// closeReader returns to the list: through the history when opening the mail
// put it there (so back and this agree), else in place. The list keeps its
// scroll position and choice, as it is not built meanwhile.
func (p *mailPage) closeReader() {
	if p.draftSel != 0 {
		p.draftSel = 0
		return
	}
	a := p.a
	r := a.route
	r.ThreadID, r.MessageID = 0, 0
	if n := len(a.history); n > 0 && a.history[n-1] == r {
		a.back()
		return
	}
	a.route = r
	p.reader.sync(false)
}

// bar is a top bar's row: 76 high, the main area's side padding, dragging the
// window, clear of the window's own buttons on the right.
func (p *mailPage) bar(c *ui.Context) ui.Element {
	th := c.Theme()
	return ui.Row(c).Height(theme.TopBar).FillWidth().Shrink(0).AlignItems(ui.Center).
		Padding(0, c.TitleBar().Right+theme.MainPadRight, 0, theme.MainPadLeft).Gap(th.Space(3)).DragWindow()
}

// listBar is the list's top bar: the menu and the view's name with its unread
// count, the all/unread choice, then the search field and New mail.
func (p *mailPage) listBar(c *ui.Context) {
	a, t, th := p.a, theme.Of(c), c.Theme()
	title, sub := p.Title()
	if p.a.route.View.Unified == "inbox" && p.inboxUnread() == 0 {
		sub = i18n.T("mail.all_read")
	}
	if p.searched { // a quiet Search state, with how many were found
		title, sub = i18n.T("mail.search"), p.searchCount()
	}
	p.bar(c).Children(func() {
		anchor := kit.Pressable(c, kit.PressableOpts{Bare: true, OnClick: func() { p.menuOpen = !p.menuOpen }}).
			Label(title).Height(theme.TileSize).Padding(0, th.Space(2)).Gap(th.Space(2.5)).AlignItems(ui.Center).Shrink(1).MinWidth(0).Expanded(p.menuOpen)
		anchor.Children(func() {
			ui.Icon(c, icons.Get("menu")).Size(theme.BarIcon, theme.BarIcon).Shrink(0).TextColor(t.Muted).Role(ui.RoleNone)
			ui.Text(c, title).FontSize(theme.TextTitle).FontWeight(theme.Semibold).LetterSpacing(theme.TitleTracking).SingleLine().Shrink(1).Role(ui.RoleNone)
			ui.Icon(c, icons.Get("chevron-down")).Size(theme.ChevronIcon, theme.ChevronIcon).Shrink(0).TextColor(t.Muted).Role(ui.RoleNone)
		})
		kit.MenuCardAt(c, anchor, &p.menuOpen, ui.AnchorBottomStart, ui.AnchorTopStart, th.Space(1.5), func() { p.foldersMenu(c) })
		p.titleMenu(c) // a saved view's own menu
		if sub != "" {
			kit.Text(c, sub, theme.TextControl).TextColor(t.Faint).SingleLine().Shrink(0)
		}
		if text := a.syncingText(); text != "" {
			kit.Text(c, text, theme.TextControl).TextColor(t.Faint).SingleLine().Shrink(0)
		}
		if p.showsFilterTabs() {
			p.filterToggle(c)
		}
		ui.Spacer(c)
		p.searchField(c)
		compose := kit.Button(c, i18n.T("mail.compose"), kit.ButtonOpts{Icon: "square-pen"}).Height(theme.ButtonHeight).PaddingX(theme.ButtonPadX).Radius(theme.ControlRadius).FontSize(theme.TextControl).FontWeight(theme.Semibold).Shrink(0)
		compose.OnClick(p.compose)
	})
}

// filterToggle is the quiet all/unread choice: two small words, the one in
// force in the text colour.
func (p *mailPage) filterToggle(c *ui.Context) {
	t, th := theme.Of(c), c.Theme()
	ui.Row(c).Gap(th.Space(0.5)).AlignItems(ui.Center).Shrink(0).Margin(0, 0, 0, th.Space(2)).Children(func() {
		for i, label := range []string{i18n.T("mail.filter.all"), i18n.T("mail.filter.unread")} {
			on := p.filter == i
			b := kit.Pressable(c, kit.PressableOpts{Bare: true, OnClick: func() { p.filter = i }}).Label(label).
				Height(theme.FilterHeight).Padding(0, th.Space(2)).Radius(theme.ControlRadius).AlignItems(ui.Center)
			if on {
				b.Background(t.Field)
			} else if b.Hovered() {
				b.Background(t.Hover)
			}
			b.Children(func() {
				col := t.Faint
				if on || b.Hovered() {
					col = t.Foreground
				}
				kit.Text(c, label, theme.TextDate).FontWeight(500).TextColor(col).SingleLine().Role(ui.RoleNone)
			})
		}
	})
}

// searchField is the 250 wide search field of the list's top bar: a real text
// field. Typing searches as it goes and the results take the list's place;
// ↑↓ move through them, ↵ opens one, Escape clears the text and then leaves.
func (p *mailPage) searchField(c *ui.Context) {
	t, th := theme.Of(c), c.Theme()
	box := ui.Row(c.Key("search-field")).Width(theme.SearchWidth).Height(theme.SearchHeight).Padding(0, theme.SearchPad).Gap(th.Space(2.5)).AlignItems(ui.Center).
		Radius(theme.ControlRadius).Shrink(1).MinWidth(theme.SearchMin).Background(t.Field).Role(ui.RoleGroup).Label(i18n.T("mail.search"))
	ring := ui.Transparent
	if box.FocusWithin() {
		ring = t.Accent.Alpha(0.4) // the design's focus ring: 2 outside, the control's radius
	} else if box.Hovered() {
		box.Background(t.Field.Mix(t.Foreground, 0.06))
	}
	box.Shadow(0, 0, 0, theme.SearchRing, ring)
	box.Children(func() {
		ui.Icon(c, icons.Get("search")).Size(theme.SearchIcon, theme.SearchIcon).Shrink(0).TextColor(t.Faint).Role(ui.RoleNone)
		in := kit.Input(c, &p.query, kit.InputOpts{Bare: true, Placeholder: i18n.T("mail.search")}).Label(i18n.T("mail.search")).FocusRing(false).
			Grow(1).Shrink(1).MinWidth(0).Height(theme.SearchHeight).FontSize(theme.TextControl).OnTextKey(p.searchKey)
		if p.focusSearch {
			in.Focus()
			p.focusSearch = false
		}
		if focused := in.Focused(); focused != p.fieldFocused {
			p.fieldFocused = focused
			if focused {
				p.searchOpen = true // the filters show under the bar
			}
		}
		if p.query != "" {
			kit.IconButton(c, "x", i18n.T("mail.search.clear"), kit.ButtonOpts{Variant: kit.Ghost, Size: kit.SizeXs}).Shrink(0).OnClick(p.clearSearch)
		}
	})
	if p.query != p.asked { // typed: search again, as each key comes
		p.runSearch()
	}
}

// statusStrip is the update card and the sync alert, a row between the top bar
// and the list, only while there is something to say.
func (a *App) statusStrip(c *ui.Context) {
	hs := a.syncHealths()
	trouble := len(hs) > 0 && a.syncBatch == nil && (hs[0].level == syncAction || hs[0].level == syncRetrying)
	if a.latest == "" && !trouble {
		return
	}
	var alert ui.Element
	var has bool
	ui.Column(c).FillWidth().Shrink(0).Padding(0, theme.MainPadRight, 0, theme.MainPadLeft).Children(func() {
		a.updateCard(c)
		alert, has = a.syncAlertCard(c, hs)
	})
	if has {
		kit.PopoverAt(c, alert, &a.syncOpen, ui.AnchorBottomStart, ui.AnchorTopStart, theme.PopupOffset, func() { a.syncMenu(c, hs) })
	}
}

// readerBar is the open mail's top bar: back at the left, the actions at the
// right. Escape goes back too.
func (p *mailPage) readerBar(c *ui.Context, isDrafts bool) {
	if c.Shortcut(0, ui.KeyEscape) {
		p.closeReader()
		return
	}
	if r, ok := p.openReader(); ok && !isDrafts && p.reader.prev == nil {
		// The list's keys, on the open mail: as in the list, E archives, # or
		// Delete trash it, U marks it unread, S stars it.
		for _, k := range []struct {
			mods ui.Modifiers
			key  ui.Key
			act  string
		}{{0, ui.KeyE, "archive"}, {ui.Shift, ui.Key3, "delete"}, {0, ui.KeyBackspace, "delete"}, {0, ui.KeyDelete, "delete"}, {0, ui.KeyU, "unread"}, {0, ui.KeyS, "toggle_star"}} {
			if c.Shortcut(k.mods, k.key) {
				r.act(k.act)
				if k.act == "unread" {
					p.closeReader()
				}
			}
		}
	}
	bar := p.bar(c).Children(func() {
		// Beside the list, the list's title goes back and the list steps through
		// the mail: a narrow bar leaves its own back and steps to them.
		if !p.inSplit {
			kit.TileButton(c, "arrow-left", i18n.T("shell.back"), kit.TileOpts{Size: theme.TileSize, Radius: theme.ControlRadius, Icon: theme.BarIcon, Field: true}).OnClick(p.closeReader)
		}
		if !isDrafts && (!p.inSplit || p.readerBarW == 0 || p.readerBarW >= theme.ReaderNamedActions) {
			p.readerNav(c)
		}
		ui.Spacer(c)
		if isDrafts {
			return
		}
		p.readerActions(c)
	})
	p.readerBarW = bar.LayoutBounds().W
}

// readerNav steps to the list's previous and next mail without going back
// to it, as the list's arrow keys do.
func (p *mailPage) readerNav(c *ui.Context) {
	rows := p.shown()
	i := p.openIndex(rows)
	opts := kit.TileOpts{Size: theme.TileSize, Radius: theme.ControlRadius, Icon: theme.BarIcon}
	for _, s := range []struct {
		icon, key string
		d         int
	}{{"chevron-up", "reader.previous", -1}, {"chevron-down", "reader.next", 1}} {
		o := opts
		o.Disabled = i < 0 || i+s.d < 0 || i+s.d >= len(rows)
		b := kit.TileButton(c, s.icon, i18n.T(s.key), o)
		if !o.Disabled {
			b.OnClick(func() { p.open(rows, i+s.d) })
		}
	}
}

// openIndex is the open mail's place in rows, -1 when it is not among them.
func (p *mailPage) openIndex(rows []mailItem) int {
	open := p.openKey()
	return slices.IndexFunc(rows, func(r mailItem) bool { return r.key() == open })
}

// openKey is the open mail's list key.
func (p *mailPage) openKey() string {
	rt := p.a.route
	if rt.MessageID != 0 {
		return mailItem{ID: rt.MessageID}.key()
	}
	return mailItem{ID: rt.ThreadID, Thread: true}.key()
}

// readerActions are the open mail's actions in its top bar, the answers last,
// where the eye ends the line: archive, delete, star and a menu of the rest,
// then forward, reply all and reply, the one filled button. On a bar too narrow
// for their names the three answers show as icons.
func (p *mailPage) readerActions(c *ui.Context) {
	r, ok := p.openReader()
	if !ok {
		return
	}
	th := c.Theme()
	opts := kit.TileOpts{Size: theme.TileSize, Radius: theme.ControlRadius, Icon: theme.BarIcon}
	tile := func(icon, label string) ui.Element { return kit.TileButton(c, icon, label, opts) }
	named := p.readerBarW == 0 || p.readerBarW >= theme.ReaderNamedActions
	// While a switch builds, the pane keeps the thread before it and ignores input; so do its actions.
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(th.Space(0.5)).IgnoreInput(p.reader.prev != nil).Children(func() {
		role := p.currentFolderRole()
		act := func(icon, label, act string) {
			if why := p.cannot(r.items(), act); why != "" {
				off := opts
				off.Disabled = true
				kit.TileButton(c, icon, why, off)
				return
			}
			tile(icon, label).OnClick(func() { r.act(act) })
		}
		if role != "archive" {
			act("archive", i18n.T("mail.action.archive"), "archive")
		}
		act("trash-2", i18n.T("mail.action.delete"), "delete")
		starIcon, starTip := "star", i18n.T("mail.action.star")
		if r.starred() {
			starIcon, starTip = "star-fill", i18n.T("mail.action.unstar")
		}
		if named { // a narrow bar keeps the star in More
			act(starIcon, starTip, "toggle_star")
		}
		more := tile("ellipsis", i18n.T("reader.more"))
		more.Menu(func(m *ui.Menu) {
			var items []struct{ icon, label, act string }
			if !named {
				items = append(items, struct{ icon, label, act string }{starIcon, starTip, "toggle_star"})
			}
			if role != "inbox" {
				items = append(items, struct{ icon, label, act string }{"inbox", i18n.T("mail.action.inbox"), "inbox"})
			}
			if role != "junk" {
				items = append(items, struct{ icon, label, act string }{"spam", i18n.T("mail.action.junk"), "junk"})
			}
			for _, it := range items {
				why := p.cannot(r.items(), it.act)
				if m.Item(it.label).Icon(menuIcon(it.icon)).Disabled(why != "").Subtitle(why).Chosen() {
					r.act(it.act)
				}
			}
			if len(items) > 0 {
				m.Separator()
			}
			if m.Item(i18n.T("reader.save")).Icon(menuIcon("save")).Chosen() {
				r.saveMail()
			}
			if m.Item(i18n.T("reader.print")).Icon(menuIcon("printer")).Chosen() {
				r.printMail()
			}
		})
		kit.Separator(c, true).Height(theme.BarIcon).Margin(0, th.Space(1.5), 0, th.Space(1.5))
		for _, m := range []struct {
			icon, key, mode string
			v               kit.Variant
		}{{"forward", "reader.forward", "forward", kit.Secondary}, {"reply-all", "reader.reply_all", "reply_all", kit.Secondary}, {"reply", "reader.reply", "reply", kit.Default}} {
			if !named {
				tile(m.icon, i18n.T(m.key)).OnClick(func() { r.draft(m.mode) })
				continue
			}
			kit.Button(c, i18n.T(m.key), kit.ButtonOpts{Variant: m.v, Size: kit.SizeSm, Icon: m.icon}).OnClick(func() { r.draft(m.mode) })
		}
	})
}

// openItem opens the row for it in place of the list: opening is a step in
// the history, so back (and the Back button, and Escape) return to the list.
func (p *mailPage) openItem(it mailItem) {
	rows := p.shown()
	i := slices.IndexFunc(rows, func(r mailItem) bool { return r.key() == it.key() })
	if i < 0 {
		return
	}
	a := p.a
	if a.route.ThreadID == 0 {
		a.history, a.ahead = append(a.history, a.route), nil
	}
	p.open(rows, i)
}

// rowLine lays one row out (the design's 60 high: a 20 column for the unread
// dot, 190 for the sender, the rest for subject and preview, 92 for the date):
// a hovered row swaps its date for its buttons.
func (p *mailPage) rowLine(c *ui.Context, o rowOpts) ui.Element {
	if p.compact {
		return p.rowLines(c, o)
	}
	t, th := theme.Of(c), c.Theme()
	row := ui.Row(c).Height(theme.RowHeight).FillWidth().AlignItems(ui.Center).Padding(0, theme.RowPadRight, 0, theme.RowPadLeft)
	hovered := row.Hovered()
	return row.Children(func() {
		ui.Row(c).Width(theme.RowDot).Shrink(0).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			if o.unread > 0 {
				kit.Dot(c, theme.RowDotSize, t.Accent).Label(i18n.Tf("mail.row.unread", o.unread))
			}
		})
		ui.Row(c).Width(theme.RowWho).Shrink(0).Gap(th.Space(1.5)).AlignItems(ui.Center).Padding(0, th.Space(3), 0, 0).Children(func() {
			o.who()
		})
		o.middle().Grow(1).Shrink(1).MinWidth(0)
		ui.Row(c).Width(theme.RowDate).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Gap(th.Space(1.5)).Children(func() {
			if o.starred {
				ui.Icon(c, icons.Get("star-fill")).Size(theme.IconXs, theme.IconXs).Shrink(0).TextColor(t.Attention).Label(i18n.T("mail.unified.starred"))
			}
			if o.replied {
				ui.Icon(c, icons.Get("reply")).Size(theme.IconXs, theme.IconXs).Shrink(0).TextColor(t.Faint).Label(i18n.T("mail.row.replied"))
			}
			if o.attach {
				ui.Icon(c, icons.Get("paperclip")).Size(theme.IconXs, theme.IconXs).Shrink(0).TextColor(t.Faint).Label(i18n.T("mail.attachment"))
			}
			d := kit.Text(c, o.date, theme.TextDate).TextColor(t.Faint).SingleLine().Shrink(0)
			if hovered && o.actions != nil {
				d.Opacity(0)
			}
		})
		if o.actions != nil {
			bar := ui.Row(c).Absolute().Right(theme.RowActionInset).Top((theme.RowHeight - theme.RowAction) / 2).Gap(theme.RowActionGap).AlignItems(ui.Center)
			if !hovered {
				bar.Opacity(0)
			}
			bar.Children(o.actions)
		}
	})
}

// rowLines is a row in the list beside an open mail, on two lines: the unread
// dot, the sender and the date, then the subject and the start of the text.
func (p *mailPage) rowLines(c *ui.Context, o rowOpts) ui.Element {
	t, th := theme.Of(c), c.Theme()
	return ui.Column(c).FillWidth().Padding(th.Space(2.5), th.Space(3), th.Space(2.5), 0).Gap(th.Space(1)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Row(c).Width(theme.RowDot).Shrink(0).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				if o.unread > 0 {
					kit.Dot(c, theme.RowDotSize, t.Accent).Label(i18n.Tf("mail.row.unread", o.unread))
				}
			})
			ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Gap(th.Space(1.5)).AlignItems(ui.Center).Children(o.who)
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(th.Space(1.5)).Padding(0, 0, 0, th.Space(2)).Children(func() {
				if o.starred {
					ui.Icon(c, icons.Get("star-fill")).Size(theme.IconXs, theme.IconXs).Shrink(0).TextColor(t.Attention).Label(i18n.T("mail.unified.starred"))
				}
				if o.replied {
					ui.Icon(c, icons.Get("reply")).Size(theme.IconXs, theme.IconXs).Shrink(0).TextColor(t.Faint).Label(i18n.T("mail.row.replied"))
				}
				if o.attach {
					ui.Icon(c, icons.Get("paperclip")).Size(theme.IconXs, theme.IconXs).Shrink(0).TextColor(t.Faint).Label(i18n.T("mail.attachment"))
				}
				kit.Text(c, o.date, theme.TextDate).TextColor(t.Faint).SingleLine().Shrink(0)
			})
		})
		ui.Row(c).FillWidth().Padding(0, 0, 0, theme.RowDot).Children(func() {
			o.middle().Grow(1).Shrink(1).MinWidth(0)
		})
	})
}

// rowOpts are what rowLine shows: the pieces are the caller's, built inside.
type rowOpts struct {
	unread  int
	starred bool
	attach  bool
	replied bool
	date    string
	who     func()
	middle  func() ui.Element
	actions func()
}

// row is one thread or message in the list: who, the subject and the start of
// the text, when. A click opens it. Unread ones have the dot and heavier type.
func (p *mailPage) row(c *ui.Context, it mailItem, toggleStar func()) ui.Element {
	t := theme.Of(c)
	subject := it.Subject
	if subject == "" {
		subject = i18n.T("mail.no_subject")
	}
	unread := it.Unread > 0
	whoW, subjW := 500, 400
	if unread {
		whoW, subjW = theme.Semibold, 500
	}
	preview := it.Snippet
	if _, line := p.viewLine(it); line != "" {
		preview = line
	}
	var row ui.Element
	row = p.rowLine(c, rowOpts{
		unread: it.Unread, starred: it.Flagged > 0, attach: it.Attach, replied: it.Replied, date: listTime(p.a.clock.Now(), it.Date),
		who: func() {
			// The sender's picture, or their initial: decoration, the name beside it says who.
			kit.AvatarImageSized(c, cmp.Or(it.Face, it.Who), p.itemAvatar(it), theme.RowAvatar).Label("").Role(ui.RoleNone)
			ui.Text(c, it.Who).FontSize(theme.TextRow).FontWeight(whoW).TextColor(t.Foreground).SingleLine().Shrink(1)
			if it.Thread && it.Count > 1 { // how many messages the conversation holds
				kit.Text(c, strconv.Itoa(it.Count), theme.TextCount).TextColor(t.Faint).Shrink(0).Label(i18n.Tf("reader.thread_count", it.Count))
			}
			securityIcon(c, p.a.settings, it.Security)
		},
		middle: func() ui.Element {
			return p.subjectLine(c, subject, subjW, preview, it.Labels)
		},
		actions: func() { p.rowActions(c, it) },
	})
	if row.RowClicked() {
		p.openItem(it)
	}
	return row
}

// subjectLine is the subject and the start of the text on one line, a gap
// between: the text is cut first, with an ellipsis, then the subject.
func (p *mailPage) subjectLine(c *ui.Context, subject string, weight int, preview string, labels []core.AppliedLabel) ui.Element {
	t, th := theme.Of(c), c.Theme()
	return ui.Row(c).Gap(th.Space(3)).AlignItems(ui.Center).Children(func() {
		ui.Text(c, subject).FontSize(theme.TextRow).FontWeight(weight).TextColor(t.Foreground).SingleLine().Shrink(1)
		if preview != "" {
			ui.Text(c, preview).FontSize(theme.TextRow).TextColor(t.Muted).SingleLine().Shrink(subjectShrink)
		}
		p.a.rowLabels(c, labels) // its labels, at the end of the line, as quiet dots
	})
}

// subjectShrink is how many times faster the text gives way than the subject.
const subjectShrink = 4

// rowActions are a hovered row's buttons: archive and delete. (The app has no
// snooze, so the design's third button is left out.)
func (p *mailPage) rowActions(c *ui.Context, it mailItem) {
	on := []mailItem{it}
	one := func(icon, label, act string) {
		why := p.cannot(on, act)
		b := kit.TileButton(c, icon, label, kit.TileOpts{Size: theme.RowAction, Radius: theme.ControlRadius, Icon: theme.RowActionIcon, Field: true, Disabled: why != ""})
		b.OnClick(func() {
			p.batch(act, on)
		})
	}
	if p.currentFolderRole() != "archive" {
		one("archive", i18n.T("mail.action.archive"), "archive")
	}
	one("trash-2", i18n.T("mail.action.delete"), "delete")
}

// resultRow is a search result in the list's own row: the unread dot, the
// sender (or who a sent mail went to), the subject and the start of the text
// with the matches marked, the date, and the hover buttons. Its folder, where
// it is, follows the text, quiet.
func (p *mailPage) resultRow(c *ui.Context, it mailItem) ui.Element {
	t := theme.Of(c)
	q := p.hlQuery
	subject := it.Subject
	if subject == "" {
		subject = i18n.T("mail.no_subject")
	}
	whoW, subjW := 500, 400
	if it.Unread > 0 {
		whoW, subjW = theme.Semibold, 500
	}
	row := p.rowLine(c, rowOpts{
		unread: it.Unread, attach: it.Attach, starred: it.Flagged > 0, replied: it.Replied, date: listTime(p.a.clock.Now(), it.Date),
		who: func() {
			kit.AvatarImageSized(c, p.resultWho(it), p.itemAvatar(it), theme.RowAvatar).Label("").Role(ui.RoleNone)
			ui.Text(c, p.resultWho(it)).FontSize(theme.TextRow).FontWeight(whoW).TextColor(t.Foreground).SingleLine().Shrink(1)
			securityIcon(c, p.a.settings, it.Security)
		},
		middle: func() ui.Element {
			return ui.Row(c).Gap(c.Theme().Space(3)).AlignItems(ui.Center).Children(func() {
				marked(c, subject, q).FontSize(theme.TextRow).FontWeight(subjW).TextColor(t.Foreground).SingleLine().Shrink(1)
				if it.Snippet != "" {
					marked(c, it.Snippet, q).FontSize(theme.TextRow).TextColor(t.Muted).SingleLine().Shrink(subjectShrink)
				}
				p.a.rowLabels(c, it.Labels)
				if line := p.folderLine(it); line != "" { // where it is
					kit.Text(c, line, theme.TextCaption).TextColor(t.Faint).SingleLine().Shrink(subjectShrink)
				}
			})
		},
		actions: func() { p.rowActions(c, it) },
	})
	if row.RowClicked() {
		p.openItem(it)
	}
	return row
}

// skeletonRow stands in for a row while the list loads: the row's grid, each
// text a grey pill.
func (p *mailPage) skeletonRow(c *ui.Context) {
	t, th := theme.Of(c), c.Theme()
	pill := func(w float32) {
		b := ui.Box(c).Height(theme.PillHeight).Radius(t.Radius.Full).Gradient(t.SkeletonA, t.SkeletonB, 90)
		if w == 0 {
			b.Grow(1)
		} else {
			b.Width(w).Shrink(0)
		}
		if !c.Preferences().ReduceMotion { // a slow shimmer; still under reduced motion
			b.Opacity(0.55 + 0.45*b.Loop("shimmer", skeletonShimmer, ui.Bounce(ui.EaseInOut)))
		}
	}
	ui.Row(c).Height(theme.RowHeight).FillWidth().AlignItems(ui.Center).Padding(0, theme.RowPadRight, 0, theme.RowPadLeft).Children(func() {
		ui.Box(c).Width(theme.RowDot).Shrink(0)
		ui.Row(c).Width(theme.RowWho).Shrink(0).Padding(0, th.Space(3), 0, 0).Children(func() { pill(theme.PillWho) })
		ui.Row(c).Grow(1).Gap(th.Space(3)).Children(func() { pill(theme.PillSubject); pill(0) })
		ui.Row(c).Width(theme.RowDate).Shrink(0).Justify(ui.End).Children(func() { pill(theme.PillDate) })
	})
}

// skeletonShimmer is one pass of the loading pills' shimmer.
const skeletonShimmer = 1600 * time.Millisecond

// inboxZero is the empty inbox: a soft blue disc with a mail, and a calm line.
func (p *mailPage) inboxZero(c *ui.Context) {
	t, th := theme.Of(c), c.Theme()
	ui.Column(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Grow(0.5)
		ui.Column(c).AlignItems(ui.Center).Gap(th.Space(2)).Children(func() {
			kit.Dot(c, theme.EmptyDisc, t.Accent.Alpha(0.10)).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icons.Get("mail")).Size(theme.EmptyDiscIcon, theme.EmptyDiscIcon).TextColor(t.Accent).Role(ui.RoleNone)
			})
			ui.Text(c, i18n.T("mail.inbox_zero")).FontSize(theme.TextEmpty).FontWeight(theme.Semibold).Margin(th.Space(3), 0, 0, 0)
			kit.Text(c, i18n.T("mail.inbox_zero_desc"), theme.TextRow).TextColor(t.Muted)
		})
		ui.Box(c).Grow(0.5)
	})
}

// syncingText is what the top bar says while mail is being fetched: a faint
// word, "" when nothing is.
func (a *App) syncingText() string {
	if a.syncBatch != nil {
		return i18n.T("shell.sync.syncing")
	}
	if hs := a.syncHealths(); len(hs) > 0 && hs[0].level == syncBusy {
		return hs[0].status
	}
	return ""
}
