package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/egoist/mygo/ui"
)

// A mail opens in the list's place; the Back button, Escape and the window's
// back navigation (Cmd+[) each return to the list, the way they came.
func TestOpenMailReturnsToList(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	base := h.clock.Now()
	h.put(accs[0], "INBOX", coretest.Msg("bob@example.com", accs[0].Email, "first", "x", at(base, 1)))
	h.put(accs[0], "INBOX", coretest.Msg("bob@example.com", accs[0].Email, "second", "x", at(base, 2)))
	h.syncNow(accs[0])
	h.waitMail("two threads", func() bool { return len(h.items()) == 2 })

	open := func() {
		t.Helper()
		h.click("first")
		h.until("the mail open", func() bool { return h.app.route.ThreadID != 0 && h.tt.HasText("Reply all") })
		if !h.tt.HasText("second") { // the list stays beside the open mail
			t.Fatalf("the list is gone beside the mail: %q", h.tt.Texts())
		}
	}
	listed := func(how string) {
		t.Helper()
		h.until("the list after "+how, func() bool { return h.app.route.ThreadID == 0 && h.tt.HasText("second") })
	}
	open()
	h.clickBack()
	listed("Back")
	open()
	h.tt.Key(0, ui.KeyEscape)
	listed("Escape")
	open()
	h.tt.Key(ui.Cmd, ui.KeyBracketLeft)
	h.drain()
	h.tt.Frame()
	listed("Cmd+[")
}

// Back returns to the list at the place it was scrolled to.
func TestOpenMailKeepsListScroll(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	base := h.clock.Now()
	const n = 45 // one page
	for i := range n {
		h.put(accs[0], "INBOX", coretest.Msg("bob@example.com", accs[0].Email, fmt.Sprintf("mail %02d", i), "x", at(base, i)))
	}
	h.syncNow(accs[0])
	h.waitMail("all the mail", func() bool { return len(h.items()) == n })
	h.resize(1280, 820)
	h.tt.Scroll(700, 400, 0, 900)
	h.tt.Frame()
	first, _ := h.app.mail.ls().list.Visible()
	if first < 5 {
		t.Fatalf("the list did not scroll: first row %d", first)
	}
	row := h.items()[first+4]
	h.click(row.Subject)
	h.until("the mail open", func() bool { return h.app.route.ThreadID != 0 })
	h.clickBack()
	h.until("the list", func() bool { return h.app.route.ThreadID == 0 && h.tt.HasText(row.Subject) })
	h.tt.Frame()
	if again, _ := h.app.mail.ls().list.Visible(); again != first {
		t.Fatalf("the list is at row %d after Back, was at %d", again, first)
	}
}

// clickBack returns from an open mail to its list: beside the list, a click on
// the list's title ("Back to …"); a full-width reader's Back button otherwise.
func (h *harness) clickBack() {
	h.t.Helper()
	for _, s := range h.tt.Texts() {
		if strings.HasPrefix(s, "Back to ") {
			h.click(s)
			return
		}
	}
	h.click("Back")
}
