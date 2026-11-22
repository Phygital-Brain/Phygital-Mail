package app

import (
	"context"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core/coretest"
)

// A message sent later is listed under Scheduled, with the note that only a
// running Phygital Mail sends it, not in the outbox and with no undo toast; Edit
// takes it back and opens its draft.
func TestScheduledList(t *testing.T) {
	h, accs := mailHarness(t, []coretest.Option{coretest.WithoutAutoSync()}, "alice@example.com")
	acc := accs[0]
	ctx := context.Background()
	d, err := h.env.Svc.NewDraft(ctx, acc.ID, "new", 0)
	if err != nil {
		t.Fatal(err)
	}
	d.To, d.Subject, d.HTML = []string{"bob@example.com"}, "good morning", "<p>hi</p>"
	if d, err = h.env.Svc.SaveDraft(ctx, d); err != nil {
		t.Fatal(err)
	}
	if err := h.env.Svc.SendLater(ctx, d.ID, d.Revision, h.app.clock.Now().Add(time.Hour), ""); err != nil {
		t.Fatal(err)
	}
	h.waitMail("listed under Scheduled", func() bool {
		return len(h.app.mail.scheduled) == 1 && len(h.app.mail.outbox) == 0
	})
	h.openMenu()
	h.waitMail("the menu lists it", func() bool { return h.tt.HasText("Scheduled") })
	if h.tt.HasText("Sending") || h.tt.HasText("Outbox") {
		t.Fatalf("a scheduled message shows as sending: %q", h.tt.Texts())
	}
	h.clickMenu("Scheduled")
	h.see("good morning")
	h.see("Phygital Mail sends scheduled mail only while it is running")
	h.see("Cancel sending")
	h.click("Edit")
	if id := h.composeOpened(0); id != d.ID {
		t.Fatalf("opened draft %d, want %d", id, d.ID)
	}
	if n := h.outbox(acc); n != 0 {
		t.Fatalf("%d items still in the outbox", n)
	}
}
