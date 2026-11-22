package app

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/core/store"
)

// labelState is a message_labels row as (source, active), or ("", -1) for none.
func (h *harness) labelState(msg int64, slug string) (string, int) {
	h.t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(h.env.DataDir, "mail.db"))
	if err != nil {
		h.t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(context.Background(), "SELECT source, active FROM message_labels WHERE message_id = ? AND label_id = ?", msg, h.labelID(slug))
	if err != nil {
		h.t.Fatal(err)
	}
	if len(rows.Values) == 0 {
		return "", -1
	}
	return store.Str(rows.Values[0][0]), int(store.Int(rows.Values[0][1]))
}

// labeledThread is a two-message thread; the newer message has otp from the model.
func labeledThread(t *testing.T) (*harness, int64, []core.MessageSummary) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	acc, base := accs[0], h.clock.Now()
	h.put(acc, "INBOX", coretest.Msg("bob@example.com", acc.Email, "Plan", "one", coretest.MessageID("a@x"), at(base, 2)))
	h.put(acc, "INBOX", coretest.Msg("bob@example.com", acc.Email, "Re: Plan", "two", coretest.MessageID("b@x"), coretest.InReplyTo("a@x"), at(base, 1)))
	h.syncNow(acc)
	page, err := h.env.Svc.ListThreads(context.Background(), core.View{Unified: "inbox"}, "", 10)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("threads %v %v", page.Items, err)
	}
	thread := page.Items[0].ID
	msgs := h.messages(thread)
	h.autoLabel(msgs[1].ID, "otp")
	return h, thread, msgs
}

func (h *harness) wantOff(msgs []core.MessageSummary, slug string) {
	h.t.Helper()
	for _, m := range msgs {
		h.until("the label off by hand on every message", func() bool {
			src, on := h.labelState(m.ID, slug)
			return src == "manual" && on == 0
		})
	}
}

func TestReaderLabelRow(t *testing.T) {
	h, thread, _ := labeledThread(t)
	h.openThread(thread)
	h.until("the chip and the add button", func() bool {
		h.tt.Frame()
		return h.tt.HasText("Remove label “"+h.labelName("otp")+"”") && h.tt.HasText("Add label")
	})
}

func TestReaderLabelRemove(t *testing.T) {
	h, thread, msgs := labeledThread(t)
	h.openThread(thread)
	h.until("the chip", func() bool { h.tt.Frame(); return h.tt.HasText("Remove label “" + h.labelName("otp") + "”") })
	h.click("Remove label “" + h.labelName("otp") + "”")
	h.wantOff(msgs, "otp")
	h.until("the chip gone", func() bool { h.tt.Frame(); return !h.tt.HasText("Remove label “" + h.labelName("otp") + "”") })
}

func TestReaderLabelFromSearch(t *testing.T) {
	h, thread, msgs := labeledThread(t)
	h.app.navigate(Route{Page: PageMail, View: core.View{Unified: "inbox"}, ThreadID: thread, MessageID: msgs[0].ID})
	h.until("the thread's chip on its other message", func() bool { h.tt.Frame(); return h.tt.HasText("Remove label “" + h.labelName("otp") + "”") })
	h.click("Remove label “" + h.labelName("otp") + "”")
	h.wantOff(msgs, "otp")
}

func TestReaderChipOpensMenu(t *testing.T) {
	h, thread, _ := labeledThread(t)
	h.openThread(thread)
	h.until("the chip", func() bool { h.tt.Frame(); return h.tt.HasText("Remove label “" + h.labelName("otp") + "”") })
	r, _ := h.tt.Find("Remove label “" + h.labelName("otp") + "”")
	h.tt.ClickAt(r.X-20, r.Y+r.H/2) // on the chip's name, left of its ×
	h.drain()
	h.tt.Frame()
	if !slices.Contains(h.tt.Menu(), "Manage labels…") {
		t.Fatalf("menu %q", h.tt.Menu())
	}
}

func TestReaderLabelMenu(t *testing.T) {
	h, thread, msgs := labeledThread(t)
	h.openThread(thread)
	h.until("the add button", func() bool { h.tt.Frame(); return h.tt.HasText("Add label") })
	h.click("Add label")
	menu := h.tt.Menu()
	for _, want := range []string{h.labelName("order"), h.labelName("newsletter"), h.labelName("otp") + " · By model", "Manage labels…"} {
		if !slices.Contains(menu, want) {
			t.Fatalf("no %q in menu %q", want, menu)
		}
	}
	if err := h.tt.ChooseMenuItem(h.labelName("bill")); err != nil {
		t.Fatalf("%v; menu %q", err, menu)
	}
	h.drain()
	for _, m := range msgs {
		h.until("bill on by hand", func() bool { src, on := h.labelState(m.ID, "bill"); return src == "manual" && on == 1 })
	}
	h.click("Add label")
	if slices.Contains(h.tt.Menu(), h.labelName("bill")+" · By model") {
		t.Fatalf("a label put on by hand shows as the model's: %q", h.tt.Menu())
	}
	if err := h.tt.ChooseMenuItem("Manage labels…"); err != nil {
		t.Fatalf("%v; menu %q", err, h.tt.Menu())
	}
	h.drain()
	h.until("the labels settings", func() bool { return h.app.route == Route{Page: PageSettings, Settings: "labels"} })
}
