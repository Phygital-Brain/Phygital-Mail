package app

import (
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
)

// The rail's folder buttons open that folder of the account and light up;
// a button the Side menu setting hides is gone.
func TestRailFolderButtons(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	for _, name := range []string{"Drafts", "Junk", "Trash"} {
		_ = h.env.IMAP(accs[0].ID).User.Create(name, nil)
	}
	h.syncNow(accs[0])
	// The window learns the new folders on its next refresh; click only once
	// it knows all four, or a button opens the fallback (the inbox).
	h.waitMail("the sent, drafts, junk and trash folders", func() bool {
		for _, role := range []string{"sent", "drafts", "junk", "trash"} {
			if _, ok := h.app.roleRoute(role); !ok {
				return false
			}
		}
		return true
	})
	h.tt.Frame()
	for label, role := range map[string]string{"Sent": "sent", "Drafts": "drafts", "Junk": "junk", "Trash": "trash"} {
		h.click(label)
		h.tt.Frame()
		f, ok := h.app.mail.folder(h.app.route.View.FolderID)
		if !ok || f.Role != role {
			t.Fatalf("%s opened %+v, want the %s folder", label, h.app.route, role)
		}
		if got := h.app.railSection(); got != role {
			t.Fatalf("%s lights %q", label, got)
		}
	}
	h.click("Starred")
	if h.app.route.View.Unified != "starred" {
		t.Fatalf("Starred opened %+v", h.app.route)
	}
	st := h.app.settings
	st.RailHidden = core.SetRailShown(st, "junk", false)
	h.app.settings = st
	h.tt.Frame()
	if h.tt.HasText("Junk") {
		t.Fatal("the hidden Junk button still shows")
	}
	if !h.tt.HasText("Trash") {
		t.Fatal("Trash is always on the rail")
	}
}

// A folder no account has gets no rail button: one that does nothing only
// confuses.
func TestRailHidesMissingFolders(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	h.syncNow(accs[0])
	h.waitMail("the sent folder", func() bool { _, ok := h.app.roleRoute("sent"); return ok })
	h.tt.Frame()
	if _, ok := h.app.roleRoute("junk"); ok {
		t.Skip("the test server made a Junk folder")
	}
	if h.tt.HasText("Junk") {
		t.Fatal("a Junk button shows for an account without Junk")
	}
	if !h.tt.HasText("Sent") {
		t.Fatal("the Sent button is gone")
	}
}
