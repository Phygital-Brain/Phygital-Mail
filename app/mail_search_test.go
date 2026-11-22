package app

import (
	"fmt"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

func TestHighlightSpans(t *testing.T) {
	th := theme.Light()
	count := func(sp []ui.Span) (n int) {
		for _, s := range sp {
			if s.Background == th.Highlight {
				n++
			}
		}
		return n
	}
	join := func(sp []ui.Span) (s string) {
		for _, x := range sp {
			s += x.Text
		}
		return s
	}
	for _, c := range []struct {
		text, q string
		hits    int
	}{
		{"Learn C++ now", "C++", 1},
		{"Learn C++ now", "", 0},
		{"MailMail", "Mail", 2},
		{"ACME corp", "acme", 1},
		{"İstanbul", "i", 0}, // no simple fold pairs İ with i
		{"Kelvin", "k", 1},
		{"Straße", "ß", 1},
	} {
		sp := highlight(th, c.text, c.q)
		if c.q == "" {
			if sp != nil {
				t.Errorf("%q: spans for an empty query", c.text)
			}
			continue
		}
		for _, x := range sp {
			if !utf8.ValidString(x.Text) {
				t.Errorf("highlight(%q, %q): span %q cuts a rune", c.text, c.q, x.Text)
			}
		}
		if got := count(sp); got != c.hits || join(sp) != c.text {
			t.Errorf("highlight(%q, %q): %d hits, text %q", c.text, c.q, got, join(sp))
		}
	}
	if sp := highlight(th, "MailMail", "Mail"); len(sp) != 2 {
		t.Errorf("MailMail: %d spans, want 2", len(sp))
	}
}

func TestHighlightDark(t *testing.T) {
	th := theme.Dark()
	sp := highlight(th, "a b", "b")
	if len(sp) != 2 || sp[1].Background != th.Highlight || sp[1].Color != th.HighlightText {
		t.Fatalf("spans %+v are not the dark tokens", sp)
	}
}

func TestDateGroups(t *testing.T) {
	loc := time.FixedZone("x", 8*3600)
	now := time.Date(2026, 10, 14, 15, 0, 0, 0, loc) // a Wednesday
	for _, c := range []struct {
		t    time.Time
		want string
	}{
		{time.Date(2026, 10, 14, 0, 0, 0, 0, loc), "Today"},
		{time.Date(2026, 10, 13, 23, 59, 0, 0, loc), "Yesterday"},
		{time.Date(2026, 10, 12, 0, 0, 0, 0, loc), "This week"},  // Monday
		{time.Date(2026, 10, 11, 23, 0, 0, 0, loc), "Earlier"},   // Sunday before
		{time.Date(2026, 10, 14, 1, 0, 0, 0, time.UTC), "Today"}, // 09:00 local
		{time.Date(2026, 1, 1, 0, 0, 0, 0, loc), "Earlier"},
	} {
		if got := dateGroup(now, c.t); got != c.want {
			t.Errorf("%v: %q, want %q", c.t, got, c.want)
		}
	}
	mon := time.Date(2026, 10, 12, 9, 0, 0, 0, loc)
	if got := dateGroup(mon, time.Date(2026, 10, 11, 9, 0, 0, 0, loc)); got != "Yesterday" {
		t.Errorf("Sunday seen from Monday: %q", got)
	}
}

func TestSearchResultFolderLine(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com", "carol@example.com")
	p := h.app.mail
	a0, a1 := accs[0].ID, accs[1].ID
	p.folders = map[int64][]core.Folder{
		a0: {{ID: 1, AccountID: a0, Role: "inbox"}, {ID: 2, AccountID: a0, Role: "sent"}},
		a1: {{ID: 3, AccountID: a1, Role: "", Name: "Receipts"}},
	}
	h.app.accounts = []core.Account{{ID: a0, Email: "alice@example.com"}, {ID: a1, Email: "carol@example.com"}}
	in := messageItem(core.MessageSummary{FolderID: 1, From: "Bob <bob@example.com>"})
	other := messageItem(core.MessageSummary{FolderID: 3, From: "bob@example.com"})
	sent := messageItem(core.MessageSummary{FolderID: 2, From: "alice@example.com", To: []string{"Lena Fischer <lena@example.com>"}})
	if got := p.folderLine(in); got != "Inbox · alice@example.com" {
		t.Errorf("inbox line %q", got)
	}
	if got := p.folderLine(other); got != "Receipts · carol@example.com" {
		t.Errorf("other account's line %q", got)
	}
	if got := folderName(core.Folder{Name: "[Gmail]/All Mail", Role: "all"}); got != "[Gmail]/All Mail" {
		t.Errorf("a role with no name of ours shows %q", got)
	}
	if got := p.resultWho(sent); got != "Me → Lena Fischer" {
		t.Errorf("sent who %q", got)
	}
	if got := p.resultWho(in); got != "Bob" {
		t.Errorf("received who %q", got)
	}
}

// openListSearch puts the cursor in the top bar's search field, as ⌘K does.
func openListSearch(h *harness) {
	h.focusSearch()
}

// searchEmpty shows the results of a search for zzz, which found nothing.
func searchEmpty(h *harness) {
	p := h.app.mail
	p.searchOpen, p.searched, p.query, p.asked, p.hlQuery, p.results = true, true, "zzz", "zzz", "zzz", nil
	h.tt.Frame()
}

func TestSearchEmptyHandsToAssistant(t *testing.T) {
	h, _, _ := askHarness(t, true)
	var asks []string
	h.app.SetAssistantAsk(func(q string, _ ...core.MessageSummary) { asks = append(asks, q) })
	h.app.navigate(Route{Page: PageMail, View: core.View{Unified: "inbox"}})
	h.tt.Frame()
	searchEmpty(h)
	h.see("No results for \"zzz\"")
	h.see("Widen sync range")
	h.click("Ask Assistant to find it")
	if h.app.route.Page != PageAssistant || len(asks) != 1 || asks[0] != "zzz" {
		t.Fatalf("route %+v, asks %q", h.app.route, asks)
	}
}

func TestSearchEmptyNoModelOnlyNavigates(t *testing.T) {
	h, _, _ := askHarness(t, false)
	var asks []string
	h.app.SetAssistantAsk(func(q string, _ ...core.MessageSummary) { asks = append(asks, q) })
	h.app.navigate(Route{Page: PageMail, View: core.View{Unified: "inbox"}})
	h.tt.Frame()
	searchEmpty(h)
	h.click("Ask Assistant to find it")
	if h.app.route.Page != PageAssistant || len(asks) != 0 {
		t.Fatalf("route %+v, asks %q", h.app.route, asks)
	}
	h.see("Add a model service")
}

func TestSearchHandoffRowAndHint(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	h.put(accs[0], "INBOX", coretest.Msg("bob@example.com", "alice@example.com", "Invoice March", "pay"))
	h.syncNow(accs[0])
	h.waitMail("a thread", func() bool { return len(h.items()) == 1 })
	var asks []string
	h.app.SetAssistantAsk(func(q string, _ ...core.MessageSummary) { asks = append(asks, q) })
	openListSearch(h)
	h.typeText("Invoice")
	h.see("Has attachments") // the filter chips show only while searching
	h.until("found", func() bool { return h.app.mail.searched && len(h.app.mail.results) == 1 })
	h.see("1 found · All accounts · Searches only mail synced to this device")
	h.see("Ask Assistant to find: \"Invoice\"")
	h.see("Inbox · alice@example.com")
}

// The wording follows the query searched, not what the field holds since.
func TestSearchEmptyUsesSearchedQuery(t *testing.T) {
	h, _, _ := askHarness(t, true)
	var asks []string
	h.app.SetAssistantAsk(func(q string, _ ...core.MessageSummary) { asks = append(asks, q) })
	h.app.navigate(Route{Page: PageMail, View: core.View{Unified: "inbox"}})
	h.tt.Frame()
	searchEmpty(h)
	h.app.mail.query, h.app.mail.asked = "edited", "edited" // edited, not searched
	h.tt.Frame()
	h.see("No results for \"zzz\"")
	h.click("Ask Assistant to find it")
	if len(asks) != 1 || asks[0] != "zzz" {
		t.Fatalf("asks %q", asks)
	}
}

// A date heading is no row: clicking it chooses nothing, and the choice
// (counted in list lines) opens the right thread. The first group's heading
// sits in the list header, the later ones in the list.
func TestDateHeadingIsNotARow(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	base := h.clock.Now()
	h.put(accs[0], "INBOX", coretest.Msg("bob@example.com", "alice@example.com", "Lunch today", "x", at(base, 0)))
	h.put(accs[0], "INBOX", coretest.Msg("bob@example.com", "alice@example.com", "Invoice March", "pay", at(base, 24)))
	h.syncNow(accs[0])
	h.waitMail("two threads", func() bool { return len(h.items()) == 2 })
	h.tt.Frame()
	p := h.app.mail
	h.see("Today")
	before := h.app.route
	h.click("Yesterday")
	if p.main.sel.Len() != 0 || p.main.cur != -1 || h.app.route != before {
		t.Fatalf("a heading was chosen: sel %d, cur %d, route %+v", p.main.sel.Len(), p.main.cur, h.app.route)
	}
	h.click("Invoice March")
	if p.main.cur != 3 || h.app.route.ThreadID != h.items()[1].ID { // Today, Lunch, Yesterday, Invoice
		t.Fatalf("cur %d, route %+v", p.main.cur, h.app.route)
	}
	if got := p.chosen(p.shown()); len(got) != 1 || got[0].Subject != "Invoice March" {
		t.Fatalf("chosen %+v", got)
	}
}

// The filter chips show only while a search is active: text in the field or a
// filter set. With the cursor in an empty field, and again once the text is
// cleared, the normal list shows alone.
func TestSearchFilterChipsOnlyWhileSearching(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	now := h.clock.Now()
	h.put(accs[0], "INBOX", coretest.Msg("bob@example.com", "alice@example.com", "Invoice March", "pay", at(now, 1)))
	h.syncNow(accs[0])
	h.waitMail("one thread", func() bool { return len(h.items()) == 1 })
	chips := func() bool { return h.tt.HasText("All accounts") || h.tt.HasText("Any sender") }

	openListSearch(h)
	if chips() {
		t.Fatal("filter chips show with the cursor in an empty field")
	}
	h.typeText("Invoice")
	h.until("results", func() bool { p := h.app.mail; return p.searched && p.hlQuery == p.query })
	h.until("the chips", chips)

	h.click("Clear search")
	h.until("the normal list", func() bool { return !h.app.mail.searched && !chips() })
	h.see("Invoice March")
}

// The chips filter the search, show what they are set to, and searching
// again with one cleared brings the rest back.
func TestSearchFilterChips(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com", "carol@example.com")
	now := h.clock.Now()
	h.put(accs[0], "INBOX", coretest.Msg("bob@example.com", "alice@example.com", "Invoice March", "pay", at(now, 1),
		coretest.Attachment("march.pdf", "application/pdf", []byte("%PDF"))))
	h.put(accs[0], "INBOX", coretest.Msg("dave@example.com", "alice@example.com", "Invoice April", "pay", at(now, 24*40)))
	h.put(accs[1], "INBOX", coretest.Msg("bob@example.com", "carol@example.com", "Invoice carol", "pay", at(now, 2)))
	h.syncNow(accs[0])
	h.syncNow(accs[1])
	h.waitMail("three threads", func() bool { return len(h.items()) == 3 })
	n := func(want int) {
		t.Helper()
		h.until(fmt.Sprintf("%d results", want), func() bool {
			p := h.app.mail
			return p.searched && p.hlQuery == p.query && len(p.results) == want
		})
	}
	openListSearch(h)
	h.typeText("Invoice")
	n(3)
	h.see("3 found · All accounts · Searches only mail synced to this device")

	h.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.app.sidebarHidden = true // the menu's accounts are then the only ones
	h.click("All accounts")
	h.click("alice@example.com")
	n(2)
	h.see("2 found · alice@example.com · Searches only mail synced to this device")

	h.click("Has attachments")
	n(1)
	h.see("Invoice March")
	h.click("Has attachments")
	n(2)

	h.click("Date")
	h.click("Last 30 days")
	n(1)
	h.click("Last 30 days") // the chip says what it is set to
	h.click("Any time")
	n(2)

	h.click("Sender")
	h.typeText("dave")
	h.tt.Key(0, ui.KeyEnter)
	n(1)
	h.see("Invoice April")
	h.click("dave")
	h.click("Any sender")
	n(2)

	h.click("Has attachments") // a filter alone searches, with the box cleared
	h.click("Clear search")
	n(1)
	h.see("Invoice March")
	if h.tt.HasText("Ask Assistant to find it") {
		t.Fatal("no text to hand Assistant, yet the row shows")
	}
	h.click("Has attachments") // nothing left to search by
	h.until("no search", func() bool { return !h.app.mail.searched })

	// The chips show only while searching: text brings them back, then the
	// filter alone keeps them once the text is cleared.
	h.focusSearch()
	h.typeText("Invoice")
	h.click("Has attachments")
	h.focusSearch()
	h.tt.Key(ui.Cmd, ui.KeyA)
	h.tt.Key(0, ui.KeyBackspace)
	h.until("the filter alone", func() bool { return h.app.mail.searched && h.app.mail.query == "" })
	h.click("Date")
	h.tt.Key(0, ui.KeyEscape) // closes the menu only
	h.drain()
	h.tt.Frame()
	if h.app.mail.sf.spanOpen || !h.app.mail.searchOpen {
		t.Fatalf("Escape: menu open %v, search open %v", h.app.mail.sf.spanOpen, h.app.mail.searchOpen)
	}
	h.tt.Key(0, ui.KeyEscape)
	h.until("the search left", func() bool { return !h.app.mail.searchOpen })
	if h.app.mail.sf != (searchFilters{}) {
		t.Fatalf("filters outlive the search: %+v", h.app.mail.sf)
	}
}
