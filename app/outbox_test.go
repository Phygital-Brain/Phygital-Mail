package app

import (
	"context"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
)

func TestOutboxResolve(t *testing.T) {
	h, accs := mailHarness(t, []coretest.Option{coretest.WithoutAutoSync()}, "alice@example.com")
	acc := accs[0]
	ctx := context.Background()
	h.env.SMTP(acc.ID).FailAfterData(1)
	d, err := h.env.Svc.NewDraft(ctx, acc.ID, "new", 0)
	if err != nil {
		t.Fatal(err)
	}
	d.To, d.Subject, d.HTML = []string{"bob@example.com"}, "lost in transit", "<p>hi</p>"
	if d, err = h.env.Svc.SaveDraft(ctx, d); err != nil {
		t.Fatal(err)
	}
	if err := h.env.Svc.Send(ctx, d.ID); err != nil {
		t.Fatal(err)
	}
	h.env.AdvanceClock(core.UndoSendWindow)
	_ = h.env.Svc.SyncNow(ctx, acc.ID) // the SMTP connection drops after DATA: send_uncertain
	h.waitMail("the outbox entry", func() bool { return len(h.app.mail.outbox) == 1 })
	h.folder("Outbox")
	h.see("lost in transit")
	h.see("alice@example.com") // the item's account
	h.see("Not sure it was sent")
	h.see("Send again")
	h.see("Discard")
	h.click("Confirm sent")
	h.until("confirmed", func() bool {
		items, err := h.env.Svc.ListOutbox(ctx, acc.ID)
		return err == nil && len(items) == 1 && items[0].State == "sent"
	})
	h.syncNow(acc) // files it into Sent: done
	h.waitMail("the outbox empty", func() bool { return len(h.app.mail.outbox) == 0 })
	if h.tt.HasText("Confirm sent") || h.tt.HasText("lost in transit") {
		t.Fatalf("outbox still shows the item: %q", h.tt.Texts())
	}
}
