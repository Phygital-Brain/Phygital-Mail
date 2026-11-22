package app

import (
	"path/filepath"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
)

// A file action writes to the folder picked, one subfolder per message by
// default; the path preview follows the naming, and Custom… opens the
// token field, whose naming every file action to that folder shares.
func TestSettingsRulesFileActions(t *testing.T) {
	h, _ := withAccount(t)
	h.plat.dir = t.TempDir()
	h.openSettings("rules")
	h.click("New rule")
	h.click("Value")
	h.typeText("billing@")
	h.click("Action 1")
	h.click("Save attachments to")
	h.click("Choose folder…")
	h.see(h.plat.dir)
	h.see(filepath.Join(h.plat.dir, "2026-11-03 Invoice #1234 from Acme Inc", "invoice.pdf"))
	h.click("Date Subject")
	h.click("Year / Month / Date Subject")
	h.see(filepath.Join(h.plat.dir, "2026", "11", "2026-11-03 Invoice #1234 from Acme Inc", "invoice.pdf"))
	h.click("Year / Month / Date Subject")
	h.click("Custom…")
	h.click("Sender domain")
	h.see(filepath.Join(h.plat.dir, "2026", "11", "2026-11-03 Invoice #1234 from Acme Incstripe.com", "invoice.pdf"))
	h.click("Add action")
	h.click("Export original email to")
	h.click("Save")
	h.click("Save and Turn On")
	h.see("Save attachments to “" + filepath.Base(h.plat.dir) + "”")

	rs := h.rules()
	want := core.RuleAction{Kind: core.ActionAttachments, Dir: h.plat.dir, Subfolder: true, Naming: "{year}/{month}/{date} {subject}{domain}"}
	if len(rs) != 1 || len(rs[0].Doc.Actions) != 2 || rs[0].Doc.Actions[0] != want {
		t.Fatalf("rules %+v", rs)
	}
	// The new action took the folder and naming of the one before it.
	want.Kind = core.ActionEML
	if rs[0].Doc.Actions[1] != want {
		t.Fatalf("second action %+v", rs[0].Doc.Actions[1])
	}
}

// TestFileReadyNeedsAbsoluteFolder: a typed folder core would reject keeps
// the editor's Save off, rather than closing the editor on a failed save.
func TestFileReadyNeedsAbsoluteFolder(t *testing.T) {
	abs := filepath.Join(t.TempDir(), "Invoices")
	for dir, want := range map[string]bool{abs: true, "Invoices": false, "~/Documents": false, "": false} {
		d := &core.RuleDoc{Actions: []core.RuleAction{{Kind: core.ActionPDF, Dir: dir, Subfolder: true, Naming: core.NamingPresets[0]}}}
		if got := fileReady(d); got != want {
			t.Errorf("fileReady(%q) = %v, want %v", dir, got, want)
		}
	}
}

// TestFileFollowerKeepsNamingUntilSaved: a folder typed through another
// action's keeps the action's own naming; saving gives a follower its leader's.
func TestFileFollowerKeepsNamingUntilSaved(t *testing.T) {
	dir := t.TempDir() // absolute on every platform, as fileReady needs
	d := &core.RuleDoc{Actions: []core.RuleAction{
		{Kind: core.ActionPDF, Dir: dir, Subfolder: true, Naming: core.NamingPresets[0]},
		{Kind: core.ActionEML, Dir: dir, Subfolder: false, Naming: "{subject}"},
	}}
	if !fileReady(d) {
		t.Fatal("a follower's own naming should not block saving")
	}
	syncFollowers(d)
	if f := d.Actions[1]; f.Subfolder != true || f.Naming != core.NamingPresets[0] {
		t.Fatalf("follower after sync = %+v", f)
	}
}
