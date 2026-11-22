package app

import (
	"context"
	"strings"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/internal/richtext"
)

// A reply a program drafted for the open thread is named in the reply bar,
// and View opens it in the compose window; the user's own reply is not named.
func TestThreadProgramReplyOpens(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	acc := accs[0]
	h.env.Deliver(t, acc.ID, "INBOX", coretest.Msg("bob@example.com", acc.Email, "Question", "can you come on Friday?"))
	h.waitMail("the delivered mail", func() bool { return h.tt.HasText("Question") })
	page, err := h.env.Svc.ListMessages(context.Background(), core.View{Unified: "inbox"}, "", 10)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("inbox %+v, %v", page.Items, err)
	}
	if _, err := h.env.Svc.NewDraft(context.Background(), acc.ID, "reply", page.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	h.click("Question")
	h.see("Reply all") // open, in the list's place
	h.waitMail("the thread read again", func() bool { return true })
	if h.tt.HasText("View") {
		t.Fatal("the user's own draft is named as a program's")
	}

	mcp := core.WithExternalSource(context.Background(), core.AuditMCP)
	d, err := h.env.Svc.NewDraft(mcp, acc.ID, "reply", page.Items[0].ID)
	if err == nil {
		d.HTML = "<p>Yes, Friday works.</p>"
		d, err = h.env.Svc.SaveDraft(mcp, d)
	}
	if err != nil {
		t.Fatal(err)
	}
	h.waitMail("the program's reply", func() bool { return h.tt.HasText("A program drafted a reply: Yes, Friday works.") })
	h.click("View")
	h.until("its compose window", func() bool { return h.opens(d.ID) == 1 })
}

// programDraftsHarness opens the drafts folder on one draft phygital-mail mcp wrote,
// to bob with Cc and Bcc, its body html.
func programDraftsHarness(t *testing.T, html string) (*harness, core.Draft) {
	t.Helper()
	h, accs := mailHarness(t, nil, "alice@example.com")
	if err := h.env.IMAP(accs[0].ID).User.Create("Drafts", nil); err != nil {
		t.Fatal(err)
	}
	h.syncNow(accs[0])
	mcp := core.WithExternalSource(context.Background(), core.AuditMCP)
	d, err := h.env.Svc.NewDraft(mcp, accs[0].ID, "new", 0)
	if err == nil {
		d.Subject, d.To, d.Cc, d.Bcc, d.HTML = "Friday", []string{"bob@example.com"}, []string{"carol@example.com"}, []string{"hidden@example.net"}, html
		d, err = h.env.Svc.SaveDraft(mcp, d)
	}
	if err != nil {
		t.Fatal(err)
	}
	h.folder("Drafts")
	h.see("Friday")
	h.click("Friday")
	return h, d
}

// The drafts pane shows a program's draft with its label and every address,
// and Approve and send queues it.
func TestDraftPaneProgramDraftApproves(t *testing.T) {
	h, d := programDraftsHarness(t, "<p>Yes, Friday works.</p>")
	h.see("Written or changed by an AI tool, script, plugin or Assistant; check the recipients and text before sending")
	h.see("carol@example.com")
	h.see("hidden@example.net")
	h.click("Approve and send")
	h.draftQueued(d.ID)
}

// A program's change after the pane showed the draft voids the click.
func TestDraftPaneProgramDraftChangedRefused(t *testing.T) {
	h, d := programDraftsHarness(t, "<p>Yes, Friday works.</p>")
	h.see("Yes, Friday works.")
	d.HTML = "<p>Swapped behind the user's back.</p>"
	if _, err := h.env.Svc.SaveDraft(core.WithExternalSource(context.Background(), core.AuditMCP), d); err != nil {
		t.Fatal(err)
	}
	h.click("Approve and send") // still the text shown: the reload has not run
	h.see("Swapped behind the user's back.")
	if items, err := h.env.Svc.ListOutbox(context.Background(), d.AccountID); err != nil || len(items) != 0 {
		t.Fatalf("queued %+v, %v", items, err)
	}
}

// A draft too long to show whole is not approved from the pane: the click
// would send text the user never saw.
func TestDraftPaneProgramDraftTooLong(t *testing.T) {
	h, d := programDraftsHarness(t, "<p>Yes, Friday works."+strings.Repeat("</p><p>more", richtext.DefaultLimits.MaxBlocks)+"</p>")
	h.see("This draft is too long to show in full here. Open Continue editing to check all of it and send it from there.")
	h.click("This draft is too long to show in full here. Open Continue editing to check all of it and send it from there.") // the send button's tip
	h.waitMail("the click to settle", func() bool { return true })
	if items, err := h.env.Svc.ListOutbox(context.Background(), d.AccountID); err != nil || len(items) != 0 {
		t.Fatalf("queued %+v, %v", items, err)
	}
}
