package app

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// invoices puts four mails "Invoice 1" (newest) to "Invoice 4" from Bob, the
// third with invoice-march.pdf, and puts the cursor in the search field.
func invoices(t *testing.T) (*harness, []core.Account) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	base := h.clock.Now()
	for i := 1; i <= 4; i++ {
		opts := []coretest.MsgOption{at(base, i)}
		if i == 3 {
			opts = append(opts, coretest.Attachment("invoice-march.pdf", "application/pdf", []byte("%PDF")))
		}
		h.put(accs[0], "INBOX", coretest.Msg("Bob <bob@example.com>", "alice@example.com", fmt.Sprintf("Invoice %d", i), "pay", opts...))
	}
	h.syncNow(accs[0])
	h.waitMail("four threads", func() bool { return len(h.items()) == 4 })
	h.focusSearch()
	return h, accs
}

// focusSearch puts the cursor in the top bar's search field with ⌘K.
func (h *harness) focusSearch() {
	h.t.Helper()
	h.tt.Key(ui.Cmd, ui.KeyK)
	h.until("the search field", func() bool { return h.app.mail.fieldFocused })
}

// results is whether the search has answered with n mails.
func (h *harness) results(n int) bool {
	p := h.app.mail
	return p.searched && !p.searching.loading && len(p.results) == n
}

// routeTo waits for the reader on subject's mail.
func routeTo(h *harness, subject string) {
	h.t.Helper()
	ms, err := h.env.Svc.SearchWith(h.t.Context(), core.SearchQuery{Text: subject}, 1)
	if err != nil || len(ms) != 1 {
		h.t.Fatalf("%q: %v %v", subject, ms, err)
	}
	h.until("the reader on "+subject, func() bool {
		r := h.app.route
		return r.Page == PageMail && r.MessageID == ms[0].ID && r.ThreadID == ms[0].ThreadID
	})
}

// Typing in the top bar's field searches as it goes and the results take the
// list's place: the same rows, no date captions, the bar says Search and how
// many were found. No popup is built.
func TestSearchTypingShowsResultsInPlace(t *testing.T) {
	h, _ := invoices(t)
	before := h.app.route
	if !h.tt.HasText("Today") {
		t.Fatalf("the list has no date caption to hide: %q", h.tt.Texts())
	}
	h.typeText("invoice")
	h.until("four results", func() bool { return h.results(4) })
	h.see("Invoice 4")
	h.see("4 results")
	h.see("Search")
	if h.tt.HasText("Today") || h.tt.HasText("Compose ") {
		t.Fatalf("a date caption over the results: %q", h.tt.Texts())
	}
	if h.app.route != before {
		t.Fatalf("route %+v, was %+v", h.app.route, before)
	}
	if h.tt.HasText("Attachments · ") || h.tt.HasText("Conversation") {
		t.Fatalf("a palette's tabs: %q", h.tt.Texts())
	}
}

// The first mail result is chosen, under the other kinds' sections; ↑↓ move
// through every line from the field and ↵ opens the one chosen.
func TestSearchKeysMoveAndOpen(t *testing.T) {
	h, _ := invoices(t)
	h.typeText("invoice")
	h.until("four results", func() bool { return h.results(4) })
	p := h.app.mail
	if r := rowOf(p.shownEntries, p.found.cur); r < 0 || p.results[r].Subject != "Invoice 1" {
		t.Fatalf("chosen %d: %+v", p.found.cur, p.found)
	}
	h.tt.Key(0, ui.KeyDown)
	h.tt.Key(0, ui.KeyDown)
	h.tt.Key(0, ui.KeyEnter)
	routeTo(h, "Invoice 3")

	h.tt.Key(0, ui.KeyEscape) // back to the results
	h.until("the results", func() bool { return !p.reading(false) && h.results(4) })
	h.focusSearch()
	h.tt.Key(0, ui.KeyUp) // up from Invoice 1 into the attachment above the mail
	h.tt.Key(0, ui.KeyEnter)
	routeTo(h, "Invoice 3") // its mail
}

// Escape clears the text, and a second Escape (or the clear button, or
// emptying the field) shows the list again where it was.
func TestSearchEscapeTwiceReturnsToTheList(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	h.putMany(accs[0], 60)
	h.waitMail("the threads", func() bool { return len(h.items()) >= 50 })
	p := h.app.mail
	h.post(func() { p.main.list.ScrollTo(30, ui.Start) })
	h.drain()
	h.tt.Frame()
	h.tt.Frame()
	first, _ := p.main.list.Visible()
	if first < 20 {
		t.Fatalf("the list did not scroll: first row %d", first)
	}

	h.focusSearch()
	h.typeText("msg")
	h.until("results", func() bool { return h.results(60) })
	h.see("60 results")
	h.tt.Key(0, ui.KeyEscape) // the text
	h.until("the text cleared, the list back", func() bool { return p.query == "" && !p.searched })
	h.tt.Key(0, ui.KeyEscape) // the search
	h.until("the search left", func() bool { return !p.searchOpen })
	h.tt.Frame()
	if now, _ := p.main.list.Visible(); now != first {
		t.Fatalf("the list is at row %d, was at %d", now, first)
	}

	h.focusSearch()
	h.typeText("msg")
	h.until("results", func() bool { return h.results(60) })
	h.click("Clear search")
	h.until("the clear button left the search", func() bool { return !p.searched && p.query == "" })
	if now, _ := p.main.list.Visible(); now != first {
		t.Fatalf("after the button the list is at row %d, was at %d", now, first)
	}
}

// Back from an opened result returns to the results, the query kept.
func TestSearchBackReturnsToResults(t *testing.T) {
	h, _ := invoices(t)
	h.typeText("invoice")
	h.until("four results", func() bool { return h.results(4) })
	h.click("Invoice 2")
	routeTo(h, "Invoice 2")
	p := h.app.mail
	if !p.reading(false) {
		t.Fatal("the mail is not open")
	}
	h.click(i18n.T("shell.back"))
	h.until("the results again", func() bool { return !p.reading(false) && h.results(4) })
	if p.query != "invoice" {
		t.Fatalf("query %q", p.query)
	}
	h.see("Invoice 4")
	h.see("4 results")
}

// A search started while a mail is open shows the results view, not the mail.
func TestSearchWhileReadingShowsResults(t *testing.T) {
	h, _ := invoices(t)
	h.typeText("invoice")
	h.until("four results", func() bool { return h.results(4) })
	h.tt.Key(0, ui.KeyEnter)
	p := h.app.mail
	h.until("the mail open", func() bool { return p.reading(false) })
	h.tt.Key(ui.Cmd, ui.KeyK)
	h.until("the results with the cursor in the field", func() bool { return !p.reading(false) && h.results(4) && p.fieldFocused })
}

// A search started while a compose is open leaves the compose as every
// navigation does: through the platform's close, which runs the search once
// the compose has gone. Kept, it stays.
func TestSearchDuringComposeGoesThroughLeave(t *testing.T) {
	h, _ := mailHarness(t, nil, "alice@example.com")
	in := h.showInline(h.newDraft("new").ID)
	in.keep = true
	h.tt.Key(ui.Cmd, ui.KeyK)
	h.drain()
	h.tt.Frame()
	if in.closes != 1 || h.app.compose == nil || h.app.mail.fieldFocused {
		t.Fatalf("closes %d, compose %v, field focused %v: the search did not wait for the close", in.closes, h.app.compose != nil, h.app.mail.fieldFocused)
	}
	in.keep = false
	h.tt.Key(ui.Cmd, ui.KeyK)
	h.until("the compose closed and the field focused", func() bool { return h.app.compose == nil && h.app.mail.fieldFocused })
	if in.closes != 2 {
		t.Fatalf("closes %d", in.closes)
	}
}

// ⌘K and ⌘F focus the field on any page; Escape leaves the search.
func TestSearchOpensOnAnyPage(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	h.put(accs[0], "INBOX", coretest.Msg("bob@example.com", "alice@example.com", "Invoice March", "pay"))
	h.syncNow(accs[0])
	h.waitMail("a thread", func() bool { return len(h.items()) == 1 })

	h.focusSearch()
	h.tt.Key(0, ui.KeyEscape)
	h.until("left", func() bool { return !h.app.mail.searchOpen })
	h.app.navigate(Route{Page: PageSettings})
	h.tt.Frame()
	h.tt.Key(ui.Cmd, ui.KeyK)
	h.until("the field on the mail page", func() bool { return h.app.route.Page == PageMail && h.app.mail.fieldFocused })

	h.tt.Key(0, ui.KeyEscape)
	h.until("left again", func() bool { return !h.app.mail.searchOpen })
	h.tt.Key(ui.Cmd, ui.KeyF) // on the mail page, as ⌘K
	h.until("the field from ⌘F", func() bool { return h.app.mail.fieldFocused })
}

// The query's hits are highlighted in the rows.
func TestSearchHighlightsHits(t *testing.T) {
	h, _ := invoices(t)
	h.typeText("invoice")
	h.until("four results", func() bool { return h.results(4) })
	h.tt.Advance(time.Second)
	h.tt.Frame()
	r, _ := h.tt.Find("Invoice 1")
	img, want := h.tt.Image(), theme.Light().Highlight.SRGB()
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X)+240; x++ {
			if got := img.RGBAAt(x, y); got.R == want.R && got.G == want.G && got.B == want.B {
				return
			}
		}
	}
	t.Fatal("Invoice 1's hit is not highlighted")
}

// A search lists past core's default page of 50, with the unread dot and the
// hover buttons the list's rows have.
func TestSearchListsMore(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	h.putMany(accs[0], 60)
	h.waitMail("the threads", func() bool { return len(h.items()) >= 50 })
	h.focusSearch()
	h.typeText("msg")
	h.until("sixty results", func() bool { return h.results(60) })
	h.post(func() { h.app.mail.found.list.ScrollToEnd() })
	h.until("the oldest of sixty", func() bool { h.tt.Frame(); return h.tt.HasText("msg 059") })
}

// Nothing found says so quietly and offers Assistant; filters alone say
// that no mail matches them.
func TestSearchNoResults(t *testing.T) {
	h, _ := invoices(t)
	h.typeText("zzz")
	h.until("none", func() bool { return h.results(0) })
	h.see("No results for \"zzz\"")
	h.see("Ask Assistant to find it")
	h.see("0 results")
}

// Loading shows the list's pills, not "no results", until the first answer.
func TestSearchLoadingShowsPills(t *testing.T) {
	h, _ := invoices(t)
	p := h.app.mail
	h.post(func() {
		p.searchOpen, p.searched, p.hlQuery = true, true, "invoice"
		p.searching.loading = true
	})
	h.drain()
	h.tt.Frame()
	if h.tt.HasText("No results for \"invoice\"") || h.tt.HasText("Invoice 4") {
		t.Fatalf("not the loading rows: %q", h.tt.Texts())
	}
	h.post(func() { p.searching.loading = false })
	h.drain()
	h.tt.Frame()
	h.see("No results for \"invoice\"")
}

// The filters are quiet chips under the bar while the field is in use. A
// filter chosen filters the mail with or without text; its chip takes it off.
func TestSearchToggleChips(t *testing.T) {
	h, _ := invoices(t)
	if h.tt.HasText("3 results") {
		t.Fatal("a count before a search")
	}
	h.typeText("invoice") // the chips show only while searching
	h.until("four", func() bool { return h.results(4) })
	h.see("Has attachments")
	h.see("Starred")
	h.click("Has attachments")
	h.until("only the mail with an attachment", func() bool { return h.results(1) && h.app.mail.results[0].Subject == "Invoice 3" })
	h.focusSearch() // the chip took the focus
	h.tt.Key(ui.Cmd, ui.KeyA)
	h.tt.Key(0, ui.KeyBackspace) // clears the text, not the chip
	h.until("the chip without text", func() bool { return h.results(1) && h.app.mail.query == "" })
	h.clickLast("Starred") // the rail's Starred has the name too
	h.until("nothing starred", func() bool { return h.results(0) })
	h.see("No mail matches the filters")
	h.clickLast("Starred")
	h.until("the attachment again", func() bool { return h.results(1) })

	h.typeText("invoice")
	h.until("text and filter", func() bool { return h.results(1) })
	h.tt.Key(ui.Cmd, ui.KeyA)
	h.tt.Key(0, ui.KeyBackspace) // clears the text, not the chip
	h.until("the chip alone", func() bool { return h.results(1) && h.app.mail.query == "" })
	h.tt.Key(0, ui.KeyEscape) // the filters
	h.until("the list", func() bool { return !h.app.mail.searched })
}

// Unread is a chip too.
func TestSearchUnreadChip(t *testing.T) {
	h, _ := invoices(t)
	h.typeText("invoice")
	h.until("four", func() bool { return h.results(4) })
	h.click("Unread")
	h.until("the filter in force", func() bool { return h.app.mail.sf.unread && h.results(4) })
	h.click("Unread")
	h.until("the filter off", func() bool { return !h.app.mail.sf.unread })
}

// ⌘↵ in the field asks Assistant the query.
func TestSearchAsksAssistant(t *testing.T) {
	h, _, _ := askHarness(t, true)
	var asks []string
	h.app.SetAssistantAsk(func(q string, _ ...core.MessageSummary) { asks = append(asks, q) })
	h.app.navigate(Route{Page: PageSettings})
	h.tt.Frame()
	h.tt.Key(ui.Cmd, ui.KeyK)
	h.until("the field", func() bool { return h.app.mail.fieldFocused })
	h.typeText("去年的发票")
	h.tt.Key(ui.Cmd, ui.KeyEnter)
	h.until("the Assistant page", func() bool { return h.app.route.Page == PageAssistant })
	if !slices.Equal(asks, []string{"去年的发票"}) {
		t.Fatalf("asks %q", asks)
	}

}

// Without a model asking only shows the Assistant page, which says how to add one.
func TestSearchAsksNoModelOnlyNavigates(t *testing.T) {
	h, _, _ := askHarness(t, false)
	var asks []string
	h.app.SetAssistantAsk(func(q string, _ ...core.MessageSummary) { asks = append(asks, q) })
	h.focusSearch()
	h.typeText("receipt")
	h.tt.Key(ui.Cmd, ui.KeyEnter)
	h.until("the Assistant page", func() bool { return h.app.route.Page == PageAssistant })
	if len(asks) != 0 {
		t.Fatalf("asks %q", asks)
	}
	h.see("Add a model service")
}

// The Assistant row in the results asks the query the results answer.
func TestSearchAssistantRow(t *testing.T) {
	h, _, _ := askHarness(t, true)
	var asks []string
	h.app.SetAssistantAsk(func(q string, _ ...core.MessageSummary) { asks = append(asks, q) })
	h.focusSearch()
	h.typeText("receipt")
	h.until("none", func() bool { return h.results(0) })
	h.click("Ask Assistant to find it")
	h.until("asked", func() bool { return len(asks) == 1 })
	if asks[0] != "receipt" {
		t.Fatalf("asked %q", asks[0])
	}
}

// Contacts and attachments show as short sections over the mail, a contact
// with how much mail they sent; choosing one opens it. A contact's menu writes
// to them, lists their mail and copies the address; an attachment's saves it
// and opens its mail.
func TestSearchSectionsAndMenus(t *testing.T) {
	h, _ := invoices(t)
	h.typeText("bob")
	h.until("Bob's mails", func() bool { return h.tt.HasText("4 emails") })
	h.see("Contacts")
	p := h.app.mail
	var contact hitItem
	for _, it := range p.hitFlat {
		if it.avatar != "" {
			contact = it
		}
	}
	if contact.title != "Bob" || contact.acts == nil {
		t.Fatalf("hits %+v", p.hitFlat)
	}
	titles := []string{}
	for _, a := range contact.acts() {
		titles = append(titles, a.title)
	}
	if !slices.Equal(titles, []string{"Compose", "Show their mail", "Copy address"}) {
		t.Fatalf("contact menu %q", titles)
	}
	contact.acts()[2].run()
	h.until("the address copied", func() bool { return h.tt.Clipboard() == "bob@example.com" })
	contact.acts()[0].run()
	h.until("a draft to Bob", func() bool {
		return slices.ContainsFunc(h.plat.Calls(), func(c string) bool { return strings.HasPrefix(c, "OpenCompose ") })
	})

	h.app.mail.closeSearch()
	h.focusSearch()
	h.typeText("march")
	h.until("the attachment", func() bool { return h.tt.HasText("invoice-march.pdf") })
	var att hitItem
	for _, it := range p.hitFlat {
		if it.icon == "paperclip" {
			att = it
		}
	}
	acts := att.acts()
	acts[1].run()
	h.until("asked where to save", func() bool { return slices.Contains(h.plat.Calls(), "SaveFile invoice-march.pdf") })
	h.click("invoice-march.pdf")
	routeTo(h, "Invoice 3")
}

// A command whose name holds the text runs from the results, none while a
// filter is in force.
func TestSearchCommands(t *testing.T) {
	h, _ := invoices(t)
	h.typeText("Settings")
	h.until("the command", func() bool { return h.tt.HasText("Open Settings") })
	h.click("Open Settings")
	h.until("settings", func() bool { return h.app.route.Page == PageSettings })

	h.focusSearch()
	h.click("Has attachments")
	h.typeText("Settings")
	h.until("filtered, no commands", func() bool { return h.results(0) })
	if h.tt.HasText("Open Settings") {
		t.Fatal("a command with a filter in force")
	}
}

// A contact's mail is from their address exactly: notbob@ is not bob@.
func TestSearchContactExactAddress(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	h.put(accs[0], "INBOX", coretest.Msg("Bob <bob@example.com>", "alice@example.com", "From Bob", "x"))
	h.put(accs[0], "INBOX", coretest.Msg("notbob@example.com", "alice@example.com", "From notbob", "x"))
	h.syncNow(accs[0])
	h.waitMail("two threads", func() bool { return len(h.items()) == 2 })
	h.post(func() { h.app.mail.mailFrom("bob@example.com") })
	h.until("Bob's mail alone", func() bool {
		p := h.app.mail
		return p.searched && len(p.results) == 1 && p.results[0].Subject == "From Bob"
	})
}

// Left on Drafts or the Outbox, which draw no search, a contact's mail is
// listed in the inbox.
func TestSearchLeavesDraftsAndOutbox(t *testing.T) {
	h, _ := invoices(t)
	p := h.app.mail
	for _, v := range []core.View{p.firstDrafts(), {Unified: "outbox"}} {
		h.post(func() { h.app.navigate(Route{Page: PageMail, View: v}) })
		h.until("the view", func() bool { return h.app.mail.view == v })
		h.post(func() { p.mailFrom("bob@example.com") })
		h.until("the results in a list", func() bool {
			_, drafts := draftsOf(p.folders, p.view)
			return p.searched && len(p.results) == 4 && !drafts && p.view.Unified != "outbox"
		})
		h.see("4 found · All accounts · Searches only mail synced to this device")
		h.tt.Key(0, ui.KeyEscape)
	}
}

// A conversation found opens on the Assistant page; its menu deletes it once
// confirmed, and the results then show what is left.
func TestSearchConversation(t *testing.T) {
	h, _, _ := askHarness(t, true)
	ctx := t.Context()
	cv, err := h.env.Svc.NewConversation(ctx, "ask", 0)
	if err != nil {
		t.Fatal(err)
	}
	ch, err := h.env.Svc.Ask(ctx, cv.ID, "find last year's receipt")
	if err != nil {
		t.Fatal(err)
	}
	for range ch {
	}
	h.focusSearch()
	h.typeText("receipt")
	h.until("the conversation", func() bool { return len(h.app.mail.hitFlat) == 1 })
	h.see("Conversation")
	acts := h.app.mail.hitFlat[0].acts()
	if len(acts) != 2 || acts[1].title != "Delete" {
		t.Fatalf("menu %+v", acts)
	}
	acts[1].run()
	h.see("Delete this conversation?")
	h.click("Cancel")
	h.until("cancelled", func() bool { return !h.tt.HasText("Delete this conversation?") })
	if cs, _ := h.env.Svc.ListConversations(ctx, "ask"); len(cs) != 1 {
		t.Fatalf("conversations %v", cs)
	}
	h.app.mail.hitFlat[0].acts()[1].run()
	h.see("Delete this conversation?")
	h.click("Delete")
	h.until("deleted", func() bool {
		cs, _ := h.env.Svc.ListConversations(ctx, "ask")
		return len(cs) == 0 && len(h.app.mail.hitFlat) == 0
	})
}

// Writing to a contact drafts to their address as a header gives it: a
// quoted local part keeps its quotes, a comma in it stays one address, and
// #, ? and % are the address's own.
func TestSearchComposeTo(t *testing.T) {
	h, _ := mailHarness(t, nil, "alice@example.com")
	for _, c := range []struct{ key, want string }{
		{"bob@example.com", "bob@example.com"},
		{"foo#bar?baz%41@example.com", "foo#bar?baz%41@example.com"},
		{"a b@example.com", `"a b"@example.com`},
		{"a,b@example.com", `"a,b"@example.com`},
	} {
		before, _ := h.lastCompose()
		h.post(func() { h.app.composeTo(c.key) })
		var id int64
		h.until("a compose window", func() bool { id, _ = h.lastCompose(); return id != before })
		d, err := h.env.Svc.GetDraft(t.Context(), id)
		if err != nil || len(d.To) != 1 || d.To[0] != c.want {
			t.Errorf("%s: draft to %q, %v; want [%s]", c.key, d.To, err, c.want)
		}
	}
}
