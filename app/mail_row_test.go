package app

import (
	"context"
	"fmt"
	"math"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core/coretest"
)

// The date and the icons at a row's right end never shrink: a long sender
// truncates first, so the date keeps its one line at the list's width.
func TestMailRowDateStaysOnOneLine(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	acc := accs[0]
	base := h.clock.Now()
	senders := []string{
		"Alexandria Montgomery-Fitzgerald <alexandria@example.com>",
		"Bartholomew Wolfeschlegelstein <bart@example.com>",
		"Cornelius Featherstonehaugh <cornelius@example.com>",
	}
	for i, from := range senders {
		opts := []coretest.MsgOption{coretest.MessageID(fmt.Sprintf("l%d@x", i)), at(base, 60-i)}
		if i > 0 {
			opts = append(opts, coretest.InReplyTo(fmt.Sprintf("l%d@x", i-1)))
		} else {
			opts = append(opts, coretest.Attachment("plan.pdf", "application/pdf", make([]byte, 1024)))
		}
		h.put(acc, "INBOX", coretest.Msg(from, acc.Email, "Long thread", "body", opts...))
	}
	h.put(acc, "INBOX", coretest.Msg("bob@example.com", acc.Email, "Short", "body", coretest.MessageID("s@x"), at(base, 0)))
	h.syncNow(acc)
	h.waitMail("both rows", func() bool { return len(h.items()) == 2 })
	var long, short mailItem
	for _, it := range h.items() {
		if it.Subject == "Long thread" {
			long = it
		} else {
			short = it
		}
	}
	var ids []int64
	for _, m := range h.messages(long.ID) {
		ids = append(ids, m.ID)
	}
	if err := h.env.Svc.SetFlags(context.Background(), ids, []string{`\Flagged`}, nil); err != nil {
		t.Fatal(err)
	}
	h.waitMail("the long row starred", func() bool {
		for _, it := range h.items() {
			if it.Subject == "Long thread" {
				return it.Flagged > 0 && it.Attach && it.Count == len(senders)
			}
		}
		return false
	})
	now := h.app.clock.Now()
	longDate, ok := h.tt.Find(listTime(now, long.Date))
	if !ok {
		t.Fatalf("no date for the long row: %q", h.tt.Texts())
	}
	shortDate, ok := h.tt.Find(listTime(now, short.Date))
	if !ok {
		t.Fatalf("no date for the short row: %q", h.tt.Texts())
	}
	if math.Abs(float64(longDate.H-shortDate.H)) > 1 || math.Abs(float64(longDate.W)) < 1 {
		t.Errorf("the long row's date is %v, the short row's one line %v: it wrapped", longDate, shortDate)
	}
}
