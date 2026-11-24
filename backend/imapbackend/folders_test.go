package imapbackend

import (
	"cmp"
	"slices"
	"strings"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/backend"
	"github.com/emersion/go-imap/v2"
)

// A role marked SPECIAL-USE beats the same role guessed from a name.
func TestRoles(t *testing.T) {
	list := []*imap.ListData{
		{Mailbox: "INBOX", Delim: '/'},
		{Mailbox: "Sent Messages", Delim: '/'},
		{Mailbox: "[Gmail]/已发邮件", Delim: '/', Attrs: []imap.MailboxAttr{imap.MailboxAttrSent}},
		{Mailbox: "[Gmail]/已加星标", Delim: '/', Attrs: []imap.MailboxAttr{imap.MailboxAttrFlagged}},
		{Mailbox: "[Gmail]/重要", Delim: '/', Attrs: []imap.MailboxAttr{imap.MailboxAttrImportant}},
		{Mailbox: "Trash", Delim: '/'},
	}
	want := []backend.Role{"inbox", "", "sent", "flagged", "", "trash"}
	if got := Roles(list); !slices.Equal(got, want) {
		t.Fatalf("roles %q, want %q", got, want)
	}
	list[2].Attrs = append(list[2].Attrs, imap.MailboxAttrNoSelect) // the marked one unusable: the guess stands
	want = []backend.Role{"inbox", "sent", "sent", "flagged", "", "trash"}
	if got := Roles(list); !slices.Equal(got, want) {
		t.Fatalf("roles %q, want %q", got, want)
	}
}

// A round syncs the inbox first, then Sent and Drafts, then the rest in the
// server's order: the Trash and Archive must not hold up the inbox.
func TestSyncOrderInboxFirst(t *testing.T) {
	fs := []*folder{
		{name: "Archive", role: backend.RoleArchive}, {name: "Trash", role: backend.RoleTrash},
		{name: "Sent", role: backend.RoleSent}, {name: "INBOX", role: backend.RoleInbox},
		{name: "Later"}, {name: "Drafts", role: backend.RoleDrafts},
	}
	slices.SortStableFunc(fs, func(x, y *folder) int { return cmp.Compare(syncRank(x.role), syncRank(y.role)) })
	var got []string
	for _, f := range fs {
		got = append(got, f.name)
	}
	if want := "INBOX Sent Drafts Archive Trash Later"; strings.Join(got, " ") != want {
		t.Fatalf("order %q, want %q", strings.Join(got, " "), want)
	}
}

// A count window keeps all of it for the inbox, a fifth (at least 100) for the
// other folders and a tenth (at least 50) for Junk and Archive; a smaller
// window, and a months or all window, are not cut.
func TestNewestPerFolder(t *testing.T) {
	for _, tc := range []struct {
		window int
		role   backend.Role
		want   int
	}{
		{500, backend.RoleInbox, 500}, {500, backend.RoleSent, 100}, {500, backend.RoleTrash, 100}, {500, "", 100},
		{500, backend.RoleJunk, 50}, {500, backend.RoleArchive, 50},
		{2000, backend.RoleSent, 400}, {2000, backend.RoleJunk, 200}, {2000, backend.RoleInbox, 2000},
		{60, backend.RoleSent, 60}, {60, backend.RoleJunk, 50}, {5, backend.RoleArchive, 5},
		{0, backend.RoleSent, 0},
	} {
		s := &syncer{req: backend.SyncRequest{Window: backend.Window{Newest: tc.window}}}
		if got := s.newest(&folder{role: tc.role}); got != tc.want {
			t.Errorf("window %d, %q: %d, want %d", tc.window, tc.role, got, tc.want)
		}
	}
}
