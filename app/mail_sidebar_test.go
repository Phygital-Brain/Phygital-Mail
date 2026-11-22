package app

import (
	"strings"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
)

func TestSidebarFolders(t *testing.T) {
	fs := []core.Folder{
		{ID: 1, Name: "INBOX", Role: "inbox", Delim: ".", Unread: 3},
		{ID: 2, Name: "[Gmail]/All Mail", Role: "archive", Delim: "/"}, // ListFolders resolves All Mail as the archive
		{ID: 3, Name: "[Gmail]/Starred", Role: "flagged", Delim: "/"},
		{ID: 4, Name: "[Gmail]/Important", Delim: "/"}, // no row of ours: shown as it is
		{ID: 5, Name: "[Gmail]/Spam", Role: "junk", Delim: "/"},
		{ID: 6, Name: "INBOX.Projects.Q4.Contracts", Delim: ".", Unread: 2},
		{ID: 7, Name: "INBOX.Projects.Expenses", Delim: ".", Unread: 1},
		{ID: 8, Name: "Projects Old", Delim: "."},
		{ID: 9, Name: "INBOX.Projects", Delim: "."},
		{ID: 10, Name: "flat", Delim: ""},
		{ID: 12, Name: "Projects", Delim: ".", Unread: 4}, // not INBOX.Projects, though it shows the same name
	}
	var got []string
	for _, f := range sidebarFolders(7, fs) {
		row := strings.Repeat("  ", f.depth-1) + f.name
		if f.ID == 0 && f.Role == "" {
			row += " (prefix)"
		}
		if f.kids {
			row += " +" + string(rune('0'+f.sum))
		}
		got = append(got, row)
	}
	want := []string{
		"Inbox", "Starred", "Drafts", "Archive", "Junk", // drafts are local
		"Projects +3", "  Expenses", "  Q4 (prefix) +2", "    Contracts", "Projects", "Projects Old",
		"[Gmail] (prefix) +0", "  Important", "flat",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("rows\n%q\nwant\n%q", got, want)
	}
}

func (h *harness) folderNamed(acc core.Account, name string) core.Folder {
	h.t.Helper()
	for _, f := range h.app.mail.folders[acc.ID] {
		if f.Name == name {
			return f
		}
	}
	h.t.Fatalf("no folder %s", name)
	return core.Folder{}
}
