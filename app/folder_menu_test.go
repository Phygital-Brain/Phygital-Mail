package app

import (
	"context"
	"slices"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/egoist/mygo/ui"
)

// inMenu is where the folder menu shows an element named name: the rail's
// buttons and the list's own (Sent, Archive) are left of or right of it.
func (h *harness) inMenu(name string) (ui.Rect, bool) {
	for _, a := range h.tt.AccessAll() {
		if a.Name == name && a.Bounds.X > 90 && a.Bounds.X < 400 && a.Bounds.Y > 80 {
			return a.Bounds, true
		}
	}
	return ui.Rect{}, false
}

// The folder and account menu under the title lists the accounts with their
// inboxes, then the folders of the account in view, Starred first.
func TestFolderMenuAccountsAndFolders(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com", "carol@example.com")
	alias := "Work"
	if _, err := h.env.Svc.UpdateAccount(context.Background(), accs[0].ID, core.AccountPatch{Alias: &alias}); err != nil {
		t.Fatal(err)
	}
	h.put(accs[0], "INBOX", coretest.Msg("bob@example.com", accs[0].Email, "to alice", "x"))
	h.syncNow(accs[0])
	h.put(accs[1], "INBOX", coretest.Msg("bob@example.com", accs[1].Email, "to carol", "x"))
	h.syncNow(accs[1])
	h.waitMail("both accounts and their mail", func() bool { return h.app.mail.inboxUnread() == 2 && len(h.items()) == 2 })
	for _, s := range []string{"Compose", "All Inboxes", "2 unread"} {
		h.see(s)
	}
	h.openMenu()
	// The accounts' inboxes sit directly under All Inboxes, then the folders.
	h.waitMail("the menu", func() bool { return h.tt.HasText("Work") && h.tt.HasText("carol@example.com") })
	work, ok1 := h.inMenu("Work")
	carol, ok2 := h.inMenu("carol@example.com")
	if !ok1 || !ok2 || !(work.Y < carol.Y) {
		t.Fatalf("inbox rows: work %v (%v), carol %v (%v)", work, ok1, carol, ok2)
	}
	h.click("carol@example.com")
	if v := h.app.route.View; v.FolderID != h.folderOf(accs[1], "inbox").ID {
		t.Fatalf("clicking carol's inbox navigated to %+v", v)
	}
	// In her inbox the folders are hers, in the roles' order.
	h.openMenu()
	var ys []float32
	for _, name := range []string{"Drafts", "Sent", "Archive", "Trash"} {
		h.until("folder "+name, func() bool { _, ok := h.inMenu(name); return ok })
		r, _ := h.inMenu(name)
		ys = append(ys, r.Y)
	}
	if !slices.IsSorted(ys) {
		t.Fatalf("folders out of order: %v", ys)
	}
	count := func(s string) int { // the menu's buttons of that name
		n := 0
		for _, a := range h.tt.AccessAll() {
			if a.Name == s && a.Bounds.X > 90 && a.Bounds.X < 400 && a.Bounds.Y > 80 {
				n++
			}
		}
		return n
	}
	if n := count("Sent"); n != 1 {
		t.Fatalf("%d Sent folders, want only the account in view's", n)
	}
	if n := count("Starred"); n != 2 {
		t.Fatalf("%d Starred, want the unified one and the account's", n)
	}
	h.clickMenu("Starred") // the first of the two: all accounts'
	if v := h.app.route.View; v.Unified != "starred" {
		t.Fatalf("view %+v", v)
	}
	// Work's folders are one click away: its row is the account's inbox, and in
	// its inbox the menu lists its folders.
	h.openMenu()
	h.click("Work")
	if v := h.app.route.View; v.FolderID != h.folderOf(accs[0], "inbox").ID {
		t.Fatalf("view %+v, want Work's inbox %d", v, h.folderOf(accs[0], "inbox").ID)
	}
	h.openMenu()
	h.clickMenu("Archive")
	if v := h.app.route.View; v.FolderID != h.folderOf(accs[0], "archive").ID {
		t.Fatalf("view %+v", v)
	}
	h.openMenu()
	h.click(i18n.T("mail.add_account"))
	if h.app.route.Page != PageSettings || h.app.addAccount == nil {
		t.Fatalf("route %+v, sheet %v", h.app.route, h.app.addAccount != nil)
	}
}

// The menu's folder tree: parents that are only a path fold, a folder opens.
func TestFolderMenuFolderTree(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	srv := h.env.IMAP(accs[0].ID).User
	for _, m := range []string{"Projects/Q4/Contracts", "Projects/Q4/Invoices", "Projects/Expenses", "Clients", "Clients/Acme"} {
		if err := srv.Create(m, nil); err != nil {
			t.Fatal(err)
		}
	}
	h.put(accs[0], "Projects/Q4/Contracts", coretest.Msg("bob@example.com", accs[0].Email, "contract", "x"))
	h.put(accs[0], "Projects/Expenses", coretest.Msg("bob@example.com", accs[0].Email, "receipt", "x"))
	h.syncNow(accs[0])
	h.waitMail("the folder tree", func() bool {
		h.openMenu()
		return h.tt.HasText("Contracts")
	})
	x := func(name string) float32 {
		r, ok := h.tt.Find(name)
		if !ok {
			t.Fatalf("no %s: %q", name, h.tt.Texts())
		}
		return r.X
	}
	if d1, d2 := x("Q4")-x("Projects"), x("Contracts")-x("Q4"); d1 != 16 || d2 != 16 || x("Projects") != x("Clients") {
		t.Fatalf("indents %v %v, Projects at %v and Clients at %v", d1, d2, x("Projects"), x("Clients"))
	}
	h.click("Projects") // only a prefix: the row folds it
	h.until("Projects folded", func() bool { return !h.tt.HasText("Contracts") && !h.tt.HasText("Expenses") })
	if ts := h.tt.Texts(); slices.Index(ts, "Projects") < 0 || ts[slices.Index(ts, "Projects")+1] != "2" {
		t.Fatalf("folded Projects does not count the unread under it: %q", ts)
	}
	h.click("Projects")
	h.until("Projects unfolded", func() bool { return h.tt.HasText("Contracts") })
	h.click("Contracts")
	if v := h.app.route.View; v.FolderID == 0 {
		t.Fatalf("view %+v", v)
	}
	h.openMenu()
	h.click("Collapse Clients") // a folder itself: its chevron folds it, the row opens it
	h.until("Clients folded", func() bool { return !h.tt.HasText("Acme") })
	h.click("Clients")
	if v := h.app.route.View; v.FolderID != h.folderNamed(accs[0], "Clients").ID {
		t.Fatalf("view %+v", v)
	}
}

// The labels group's + opens Settings › Labels with the new label's dialog.
func TestFolderMenuLabelsNew(t *testing.T) {
	h, _ := mailHarness(t, nil, "alice@example.com")
	h.openMenu()
	h.click(i18n.T("settings.labels.new"))
	if h.app.route.Settings != "labels" {
		t.Fatalf("route %+v", h.app.route)
	}
	h.see(i18n.T("settings.labels.dialog.new"))
}
