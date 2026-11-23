package app

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// The contacts page lists who the user exchanged mail with and chooses the
// one with the most; Unsubscribe confirms first, Archive All says how much it
// moves and its toast's Undo puts it back, Block Sender blocks; Subscriptions
// narrows the list; a person's Compose drafts to them.
func TestContactsPage(t *testing.T) {
	h, link, posts := unsubHarness(t, http.StatusOK)
	acc := h.app.accounts[0]
	ctx := context.Background()
	oneClick := []coretest.MsgOption{coretest.Header("List-Unsubscribe: <" + link + ">"), coretest.Header("List-Unsubscribe-Post: List-Unsubscribe=One-Click")}
	first := h.deliverOne(acc, coretest.Msg("Shop <news@shop.example>", acc.Email, "Deals", "Hello.", oneClick...))
	h.deliverOne(acc, coretest.Msg("Shop <news@shop.example>", acc.Email, "More deals", "Hello.", oneClick...))
	h.deliverOne(acc, coretest.Msg("Bob <bob@example.com>", acc.Email, "Lunch?", "Noon?"))
	folderOf := func(id int64) int64 {
		m, err := h.env.Svc.GetMessage(ctx, id, false)
		if err != nil {
			t.Fatal(err)
		}
		return m.FolderID
	}
	inbox, archive := h.folderOf(acc, "inbox").ID, h.folderOf(acc, "archive").ID

	h.click("Contacts")
	h.see("news@shop.example")
	h.see("bob@example.com")
	h.until("the one with the most mail chosen", func() bool { return h.app.route.Contact == "news@shop.example" })

	h.click("Unsubscribe")
	h.see("127.0.0.1")
	if posts.Load() != 0 {
		t.Fatal("posted before confirming")
	}
	h.tt.Key(0, ui.KeyEnter) // the dialog's Unsubscribe
	h.see("Unsubscribe request sent to 127.0.0.1")
	if n := posts.Load(); n != 1 {
		t.Fatalf("%d posts", n)
	}

	h.click("Archive All 2 · Can be undone")
	h.see("Archived 2 messages")
	h.until("archived", func() bool { return folderOf(first.ID) == archive })
	h.click("Undo")
	h.until("back in the inbox", func() bool { return folderOf(first.ID) == inbox })

	h.click(i18n.T("contacts.cat.subscriptions"))
	h.until("only the list", func() bool { return h.tt.HasText("news@shop.example") && !h.tt.HasText("bob@example.com") })
	h.click(i18n.T("reader.more")) // block is in the card's More menu
	h.click("Block Sender")
	h.see("Sender blocked")
	if !slices.Contains(h.app.blocked, "news@shop.example") {
		t.Fatalf("blocked %q", h.app.blocked)
	}

	h.click(i18n.T("contacts.cat.all"))
	h.app.contacts().choose("bob@example.com")
	h.click("Compose")
	if d := h.draft(h.composeOpened(0)); len(d.To) != 1 || d.To[0] != "bob@example.com" {
		t.Fatalf("draft %+v", d)
	}
}

// The reader's sender menu opens that sender on the contacts page.
func TestReaderViewContact(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	acc := accs[0]
	m := h.deliverOne(acc, coretest.Msg("Bob <Bob@Example.com>", acc.Email, "Lunch?", "Noon?"))
	h.openThread(m.ThreadID)
	h.seeBody(m.ID)
	h.click("Bob@Example.com")
	if err := h.tt.ChooseMenuItem("View Contact"); err != nil {
		t.Fatalf("%v; menu %q", err, h.tt.Menu())
	}
	h.drain()
	h.until("the contacts page", func() bool {
		return h.app.route.Page == PageContacts && h.app.route.Contact == "bob@example.com"
	})
	h.see("Compose")
}

// Until a contact's detail is read, the one shown before does not stand in
// for it: none of its mail, nor its count on Archive All.
func TestContactsDetailIsTheChosenOnes(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	acc := accs[0]
	h.deliverOne(acc, coretest.Msg("Shop <news@shop.example>", acc.Email, "Deals", "Hello."))
	h.deliverOne(acc, coretest.Msg("Shop <news@shop.example>", acc.Email, "More deals", "Hello."))
	h.deliverOne(acc, coretest.Msg("Bob <bob@example.com>", acc.Email, "Lunch?", "Noon?"))
	h.click("Contacts")
	h.see("Archive All 2")
	h.see("More deals")

	h.post(func() { h.app.route.Contact = "bob@example.com" }) // chosen, its detail not read yet
	h.drain()
	h.tt.Frame()
	if h.tt.HasText("More deals") || h.tt.HasText("Archive All 2") {
		t.Fatalf("Shop's detail under Bob: %q", h.tt.Texts())
	}
	h.post(func() { h.app.contacts().load() })
	h.see("Lunch?")
	h.see("Archive 1 Message")
}

// The detail holds all the mail between the contact and the user, read a
// page at a time as it scrolls to its end.
func TestContactsMailReadsOn(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	acc := accs[0]
	n := contactMailPage + 5
	for i := range n {
		h.put(acc, "INBOX", coretest.Msg("Shop <news@shop.example>", acc.Email, fmt.Sprintf("Deal %02d", i), "Hello.", coretest.MessageID(fmt.Sprintf("d%d@x", i))))
	}
	h.syncNow(acc)
	h.click("Contacts")
	h.see(strconv.Itoa(n)) // Received, on the card
	p := h.app.contacts()
	// the first page, or more already where the card shows its end at once
	h.until("the first page", func() bool { return len(p.mail) >= contactMailPage })
	h.until("the rest, read on at the end", func() bool {
		h.tt.Scroll(1100, 400, 0, 100000)
		h.drain()
		h.tt.Frame()
		return len(p.mail) == n && p.cursor == ""
	})
}

// Contacts show their avatars as the reader does, under the remote-image
// setting: none is fetched while remote images are asked for, the initial
// shows instead.
func TestContactsAvatarPolicy(t *testing.T) {
	for _, tc := range []struct {
		mode    string
		fetched bool
	}{{"ask", false}, {"auto", true}} {
		t.Run(tc.mode, func(t *testing.T) {
			var hits atomic.Int64
			h, acc := avatarHarness(t, tc.mode, func(w http.ResponseWriter, req *http.Request) { hits.Add(1); w.Write(readerAvatarSVG) })
			h.deliverOne(acc, coretest.Msg("Bob <bob@example.com>", acc.Email, "Avatar", "plain body"))
			h.click("Contacts")
			h.see("bob@example.com")
			initial := func() bool { return slices.Contains(h.tt.Texts(), "B") }
			if tc.fetched {
				h.until("the avatar", func() bool { h.drain(); h.tt.Frame(); return hits.Load() > 0 && !initial() })
				return
			}
			h.until("the initial", initial)
			for range 5 {
				h.tt.Frame()
				h.drain()
			}
			if hits.Load() != 0 {
				t.Fatalf("fetched %d avatars", hits.Load())
			}
		})
	}
}

// An avatar read before the contact's first received mail (none then) does
// not stick: that mail is the newest, and its sender avatar loads.
func TestContactsAvatarFollowsNewestMessage(t *testing.T) {
	var hits atomic.Int64
	h, acc := avatarHarness(t, "auto", func(w http.ResponseWriter, req *http.Request) { hits.Add(1); w.Write(readerAvatarSVG) })
	h.post(func() { h.app.contacts().avatar(core.Contact{Address: "bob@example.com"}) })
	for range 5 {
		h.tt.Frame()
		h.drain()
	}
	h.deliverOne(acc, coretest.Msg("Bob <bob@example.com>", acc.Email, "Avatar", "plain body"))
	h.click("Contacts")
	h.see("bob@example.com")
	h.until("the avatar", func() bool {
		h.drain()
		h.tt.Frame()
		return hits.Load() > 0 && !slices.Contains(h.tt.Texts(), "B")
	})
}

func TestContactsSidebarRefreshAndZeroMail(t *testing.T) {
	h, accs := mailHarness(t, []coretest.Option{coretest.WithoutAutoSync()}, "alice@example.com")
	acc := accs[0]
	h.deliverOne(acc, coretest.Msg("Bob <bob@example.com>", acc.Email, "Lunch?", "Noon?"))

	srv := h.env.StartCardDAV(t)
	photoB64 := base64.StdEncoding.EncodeToString(readerAvatarSVG)
	srv.PutCard("contacts", "zero", "BEGIN:VCARD\r\nVERSION:4.0\r\nFN:Zero Person\r\nEMAIL:zero@example.com\r\nPHOTO:data:image/svg+xml;base64,"+photoB64+"\r\nEND:VCARD\r\n")
	if _, err := h.env.Svc.AddAddressBook(context.Background(), core.AddressBookInput{
		Preset: core.PresetCustom, Name: "通讯录一", URL: srv.URL(), Username: "alice", Password: "secret",
	}); err != nil {
		t.Fatal(err)
	}

	h.click("Contacts")
	h.see(i18n.T("contacts.cat.all"))
	h.see(i18n.T("contacts.cat.people"))
	h.see("Address book")
	h.see(i18n.T("contacts.cat.subscriptions"))
	h.see("Blocked")
	h.see("bob@example.com")
	h.see("zero@example.com")

	// i18n.T("contacts.cat.people") includes received-only Bob (Messages > 0) and excludes zero-mail contacts.
	h.click(i18n.T("contacts.cat.people"))
	h.until("only contacts with mail", func() bool {
		return h.tt.HasText("bob@example.com") && !h.tt.HasText("zero@example.com")
	})

	// "Address book" shows enabled address-book contacts and excludes mail-only Bob.
	h.click("Address book")
	h.see("1 contact")
	h.click("zero@example.com")
	h.until("Zero Person chosen and Bob gone from list and detail", func() bool {
		return h.app.contacts().detailOf == "zero@example.com" && !h.app.contacts().read.loading && !h.tt.HasText("bob@example.com")
	})
	// Zero-mail contact omits row timestamp (never renders 1970/0001), shows "—" in last stat,
	// disables Archive All, and loads its CardDAV PHOTO even with Latest == 0.
	h.see("—")
	h.see(i18n.T("contacts.stat.received")) // its numbers on the card, 0 each
	for _, s := range h.tt.Texts() {
		if strings.Contains(s, "1970") || strings.Contains(s, "0001") {
			t.Fatalf("unexpected zero timestamp %q in %q", s, h.tt.Texts())
		}
	}
	h.until("zero-mail CardDAV avatar loaded", func() bool {
		h.drain()
		h.tt.Frame()
		return !slices.Contains(h.tt.Texts(), "Z")
	})

	// Manual refresh button pulls newly added remote card, and updates removed avatar.
	srv.PutCard("contacts", "zero", "BEGIN:VCARD\r\nVERSION:4.0\r\nFN:Zero Person\r\nEMAIL:zero@example.com\r\nEND:VCARD\r\n")
	srv.PutCard("contacts", "carol", "BEGIN:VCARD\r\nVERSION:4.0\r\nFN:Carol New\r\nEMAIL:carol@example.com\r\nEND:VCARD\r\n")
	h.click("Sync address books")
	h.see("Carol New")
	h.until("removed CardDAV avatar invalidated back to initial", func() bool {
		h.drain()
		h.tt.Frame()
		return slices.Contains(h.tt.Texts(), "Z")
	})

	// ⌘R shortcut also triggers manual refresh.
	srv.PutCard("contacts", "dan", "BEGIN:VCARD\r\nVERSION:4.0\r\nFN:Dan Shortcut\r\nEMAIL:dan@example.com\r\nEND:VCARD\r\n")
	h.tt.Key(ui.Cmd, ui.KeyR)
	h.see("Dan Shortcut")
}

func TestContactsMultiAddressAndActions(t *testing.T) {
	h, accs := mailHarness(t, []coretest.Option{coretest.WithoutAutoSync()}, "alice@example.com")
	acc := accs[0]

	srv := h.env.StartCardDAV(t)
	srv.PutCard("contacts", "bob", "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Bob Chen\r\nORG:Acme Corp\r\nTITLE:CTO\r\nEMAIL;TYPE=PREF:bob@home.com\r\nEMAIL:bob@work.com\r\nEND:VCARD\r\n")
	if _, err := h.env.Svc.AddAddressBook(context.Background(), core.AddressBookInput{
		Preset: core.PresetCustom, Name: "公司通讯录", URL: srv.URL(), Username: "alice", Password: "secret",
	}); err != nil {
		t.Fatal(err)
	}

	m := h.deliverOne(acc, coretest.Msg("bob@work.com", acc.Email, "Secondary Mail", "From secondary"))
	h.deliverOne(acc, coretest.Msg("Other <other@example.com>", acc.Email, "Other Mail", "Hi"))

	// Opening "View Contact" from a secondary address opens and normalizes to the merged contact.
	h.openThread(m.ThreadID)
	h.seeBody(m.ID)
	h.click("bob@work.com")
	if err := h.tt.ChooseMenuItem("View Contact"); err != nil {
		t.Fatalf("%v; menu %q", err, h.tt.Menu())
	}
	h.drain()
	h.until("merged contact opened", func() bool {
		return h.app.route.Page == PageContacts && h.app.route.Contact == "bob@home.com" && h.app.contacts().detailOf == "bob@home.com"
	})
	h.see("Bob Chen")
	h.see("Acme Corp · CTO")
	// The head shows the preferred address and +1, the other one hidden till it opens.
	h.see("bob@home.com")
	h.see("+1")
	if h.tt.HasText("bob@work.com") {
		t.Fatal("the second address shows before +1 opens")
	}
	h.see("Secondary Mail")

	// Top Archive All covers mail received from secondary addresses too.
	inbox, archive := h.folderOf(acc, "inbox").ID, h.folderOf(acc, "archive").ID
	folderOf := func(id int64) int64 {
		got, err := h.env.Svc.GetMessage(context.Background(), id, false)
		if err != nil {
			t.Fatal(err)
		}
		return got.FolderID
	}
	h.click("Archive 1 Message · Can be undone")
	h.see("Archived 1 message")
	h.until("secondary mail archived", func() bool { return folderOf(m.ID) == archive })
	h.click("Undo")
	h.until("secondary mail restored to inbox", func() bool { return folderOf(m.ID) == inbox })

	// Filter matches subtitle (ORG / TITLE) and secondary email address.
	h.fill("Filter by name or address", "CTO")
	h.see("1 contact")
	if h.tt.HasText("other@example.com") {
		t.Fatal("other@example.com matched CTO filter")
	}
	h.fill("Filter by name or address", "bob@work.com")
	h.see("1 contact")
	h.fill("Filter by name or address", "")
	h.see("2 contacts")

	// Top Compose opens popup menu with PREF address first.
	h.click("Compose")
	menu := h.tt.Menu()
	if !slices.Equal(menu, []string{"bob@home.com", "bob@work.com"}) {
		t.Fatalf("compose menu %q", menu)
	}
	if err := h.tt.ChooseMenuItem("bob@work.com"); err != nil {
		t.Fatal(err)
	}
	h.drain()
	if d := h.draft(h.composeOpened(0)); !slices.Equal(d.To, []string{"bob@work.com"}) {
		t.Fatalf("draft 0 To %q", d.To)
	}

	// The preferred address's own menu writes to it.
	h.click("Actions for bob@home.com")
	if err := h.tt.ChooseMenuItem("Compose"); err != nil {
		t.Fatalf("%v; menu %q", err, h.tt.Menu())
	}
	h.drain()
	if d := h.draft(h.composeOpened(1)); !slices.Equal(d.To, []string{"bob@home.com"}) {
		t.Fatalf("draft 1 To %q", d.To)
	}

	// +1 is a native menu of both, the preferred marked, each a submenu of its actions.
	h.click("1 more address")
	if menu := h.tt.Menu(); !slices.Equal(menu, []string{"Addresses · 2", "bob@home.com", "bob@work.com"}) {
		t.Fatalf("+1 menu %q", menu)
	}
	if err := h.tt.ChooseMenuItem("bob@work.com", "Copy email address"); err != nil {
		t.Fatalf("%v; menu %q", err, h.tt.Menu())
	}
	h.drain()
	if got := h.tt.Clipboard(); got != "bob@work.com" {
		t.Fatalf("clipboard %q", got)
	}
	h.see("Copied email address")

	// Per-address block blocks only that address, which moves to the menu's Blocked group.
	h.click("1 more address")
	if err := h.tt.ChooseMenuItem("bob@work.com", "Block Sender"); err != nil {
		t.Fatalf("%v; menu %q", err, h.tt.Menu())
	}
	h.drain()
	h.until("secondary blocked only", func() bool {
		return slices.Contains(h.app.blocked, "bob@work.com") && !slices.Contains(h.app.blocked, "bob@home.com")
	})
	h.click("1 more address")
	if menu := h.tt.Menu(); !slices.Equal(menu, []string{"Addresses · 1", "bob@home.com", "-", "Blocked · 1", "bob@work.com"}) {
		t.Fatalf("+1 menu after block %q", menu)
	}
	h.tt.Key(0, ui.KeyEscape)
	h.drain()
	h.click("Blocked")
	h.see("1 contact")

	// Whole-card block blocks every remaining address; whole-card unblock clears all of them.
	h.click(i18n.T("reader.more")) // block is in the card's More menu
	h.click("Block Sender")
	h.until("all addresses blocked", func() bool {
		return slices.Contains(h.app.blocked, "bob@home.com") && slices.Contains(h.app.blocked, "bob@work.com")
	})
	h.click(i18n.T("reader.more"))
	h.click("Unblock Sender")
	h.until("all addresses unblocked", func() bool {
		return !slices.Contains(h.app.blocked, "bob@home.com") && !slices.Contains(h.app.blocked, "bob@work.com")
	})
	h.see("0 contacts")
}

func TestContactsFilterHistoricalAndSecondaryMergedTerms(t *testing.T) {
	h, accs := mailHarness(t, []coretest.Option{coretest.WithoutAutoSync()}, "alice@example.com")
	acc := accs[0]

	srv1 := h.env.StartCardDAV(t)
	srv1.PutCard("contacts", "bob-work", "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Bob Work\r\nORG:Acme Corp\r\nTITLE:CTO\r\nEMAIL;TYPE=PREF:bob.work@example.com\r\nEMAIL:bob.shared@example.com\r\nEND:VCARD\r\n")
	if _, err := h.env.Svc.AddAddressBook(context.Background(), core.AddressBookInput{
		Preset: core.PresetCustom, Name: "主通讯录", URL: srv1.URL(), Username: "alice", Password: "secret",
	}); err != nil {
		t.Fatal(err)
	}

	srv2 := h.env.StartCardDAV(t)
	srv2.PutCard("contacts", "bob-side", "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Bobby Studio\r\nORG:Night Owl Labs\r\nTITLE:Founder\r\nEMAIL:bob.shared@example.com\r\nEMAIL:bob.home@example.com\r\nEND:VCARD\r\n")
	if _, err := h.env.Svc.AddAddressBook(context.Background(), core.AddressBookInput{
		Preset: core.PresetCustom, Name: "副通讯录", URL: srv2.URL(), Username: "alice", Password: "secret",
	}); err != nil {
		t.Fatal(err)
	}

	h.deliverOne(acc, coretest.Msg("Robert Legacy <bob.home@example.com>", acc.Email, "Old Thread", "Hi"))
	h.deliverOne(acc, coretest.Msg("Other <other@example.com>", acc.Email, "Other", "Hello"))

	h.click("Contacts")
	h.see("2 contacts")

	for _, query := range []string{"Robert Legacy", "Bobby Studio", "Night Owl Labs", "Founder"} {
		h.fill("Filter by name or address", query)
		h.see("1 contact")
		h.see("Bob Work")
		if h.tt.HasText("other@example.com") {
			t.Fatalf("unexpected match for query %q", query)
		}
	}
}

// TestContactsActionsAreOnTheCard (design "contacts v2"): the chosen contact's
// Write is on their card, under the top bar, and archive and block are in its
// More menu.
func TestContactsActionsAreOnTheCard(t *testing.T) {
	asMac(t)
	h, accs := mailHarness(t, nil, "alice@example.com")
	h.deliverOne(accs[0], coretest.Msg("Bob <bob@example.com>", accs[0].Email, "Lunch?", "Noon?"))
	h.click("Contacts")
	h.until("bob chosen", func() bool { return h.app.route.Contact == "bob@example.com" })
	r, ok := h.tt.Find(i18n.T("palette.action.compose"))
	if !ok || r.Y < theme.TopBarHeight {
		t.Errorf("Write at %+v (found %v) is not on the card", r, ok)
	}
	if _, ok := h.tt.Find(i18n.T("reader.more")); !ok {
		t.Error("no More menu on the card")
	}
}

// TestContactsBlockNeedsAContact: with no contact chosen there is no card, so
// nothing offers to block, and no block is reported.
func TestContactsBlockNeedsAContact(t *testing.T) {
	asMac(t)
	h, _ := mailHarness(t, nil, "alice@example.com")
	h.click("Contacts")
	h.until("the contacts page", func() bool { return h.app.route.Page == PageContacts })
	for range 10 {
		h.drain()
		h.tt.Frame()
	}
	if _, ok := h.tt.Find(i18n.T("reader.more")); ok {
		t.Fatal("a contact's actions with no contact chosen")
	}
	if h.tt.HasText(i18n.T("reader.sender_blocked")) {
		t.Fatal("a block with no contact reported success")
	}
}

// TestContactMailRowsShowState: a contact's mail says which messages are
// unread, starred or replied to and where each is, on screen and in its label.
func TestContactMailRowsShowState(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	m := h.deliverOne(accs[0], coretest.Msg("Bob <bob@example.com>", accs[0].Email, "Lunch?", "Noon?"))
	if err := h.env.Svc.SetFlags(context.Background(), []int64{m.ID}, []string{`\Flagged`}, nil); err != nil {
		t.Fatal(err)
	}
	h.click("Contacts")
	h.until("bob chosen", func() bool { return h.app.route.Contact == "bob@example.com" })
	label := "Lunch? · " + i18n.Tf("mail.row.unread", 1) + " · " + i18n.T("mail.unified.starred") + " · " + i18n.T("mail.folder.inbox")
	h.until("the row with its state", func() bool { _, ok := h.tt.Find(label); return ok })
	h.see(i18n.T("mail.unified.starred"))
}
