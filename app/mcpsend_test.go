package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/core/events"
)

// mcpSendHarness has an account and a draft to bob, with plan.pdf attached,
// that phygital-mail mcp asked to send under Confirm each time.
func mcpSendHarness(t *testing.T) (*harness, core.Account) {
	t.Helper()
	var acc core.Account
	h := newHarnessWith(t, []coretest.Option{coretest.WithoutAutoSync()},
		func(e *coretest.Env) { acc = e.AddAccount(t, "alice@example.com") })
	h.plat.supported = true
	h.until("initial load", func() bool { return h.app.loaded })
	ctx := context.Background()
	d, err := h.env.Svc.NewDraft(ctx, acc.ID, "new", 0)
	if err != nil {
		t.Fatal(err)
	}
	d.To, d.Subject, d.HTML = []string{"bob@example.com"}, "Quarterly plan", "<p>the plan body</p>"
	if d, err = h.env.Svc.SaveDraft(ctx, d); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(t.TempDir(), "plan.pdf")
	if err := os.WriteFile(f, make([]byte, 2048), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := h.env.Svc.AddAttachment(ctx, d.ID, f); err != nil {
		t.Fatal(err)
	}
	if d, err = h.env.Svc.GetDraft(ctx, d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.env.Svc.RequestMCPSend(ctx, d.ID, d.Revision); err != nil {
		t.Fatal(err)
	}
	return h, acc
}

func (h *harness) outbox(acc core.Account) int {
	h.t.Helper()
	out, err := h.env.Svc.ListOutbox(context.Background(), acc.ID)
	if err != nil {
		h.t.Fatal(err)
	}
	return len(out)
}

// A request shows the account, the recipients (bob marked first-time), the
// subject and the body in front, with a notification; Send sends it once.
func TestMCPSendConfirmWindow(t *testing.T) {
	h, acc := mcpSendHarness(t)
	h.see("Send this email?")
	h.see("alice@example.com")
	h.see("bob@example.com")
	h.see("First time")
	h.see("Quarterly plan")
	h.see("the plan body")
	if !h.hasCall("ShowWindow") {
		t.Fatal("the window was not brought to the front")
	}
	h.until("the notification", func() bool { return h.hasCall("Notify mcp_send:") })
	if h.outbox(acc) != 0 {
		t.Fatal("sent before the user confirmed")
	}
	h.click("Send")
	h.until("queued", func() bool { return h.outbox(acc) == 1 })
	h.until("the dialog closed", func() bool { return !h.tt.HasText("Send this email?") })
}

// A request made while no interface was open waits for the one its
// notification starts: opening the notification shows its card, with no
// second notification (the backend posted one), and Send sends it.
func TestMCPSendConfirmAfterLaunch(t *testing.T) {
	var acc core.Account
	h := newHarnessWith(t, []coretest.Option{coretest.WithoutAutoSync(), coretest.WithMCPSendNotify()},
		func(e *coretest.Env) { acc = e.AddAccount(t, "alice@example.com") })
	h.plat.supported = true
	h.until("initial load", func() bool { return h.app.loaded })
	h.dropUI()
	h.until("the UI to disconnect", func() bool { return !h.env.Svc.UIConnected() })
	ctx := context.Background()
	d, err := h.env.Svc.NewDraft(ctx, acc.ID, "new", 0)
	if err != nil {
		t.Fatal(err)
	}
	d.To, d.Subject, d.HTML = []string{"bob@example.com"}, "Quarterly plan", "<p>the plan body</p>"
	if d, err = h.env.Svc.SaveDraft(ctx, d); err != nil {
		t.Fatal(err)
	}
	if _, err := h.env.Svc.RequestMCPSend(ctx, d.ID, d.Revision); err != nil {
		t.Fatal(err)
	}
	ps, err := h.env.Svc.PendingMCPSends(ctx)
	if err != nil || len(ps) != 1 {
		t.Fatalf("pending %v %v", ps, err)
	}

	n := len(h.plat.Calls())
	h.connectUI() // the interface the click started
	h.app.Open("mcp_send:" + strconv.FormatInt(ps[0].ID, 10))
	h.see("Send this email?")
	h.see("Quarterly plan")
	h.drain()
	calls := h.plat.Calls()[n:]
	if !slices.Contains(calls, "ShowWindow") || slices.ContainsFunc(calls, func(c string) bool { return strings.HasPrefix(c, "Notify mcp_send:") }) {
		t.Fatalf("calls %q: want the window shown and no second notification", calls)
	}
	h.click("Send")
	h.until("queued", func() bool { return h.outbox(acc) == 1 })
}

// The draft's attachments, which Send sends too, show with their sizes.
func TestMCPSendConfirmAttachments(t *testing.T) {
	h, _ := mcpSendHarness(t)
	h.see("Send this email?")
	h.see("plan.pdf")
	h.see("2 KB")
}

// A plugin's warnings on Send are shown as the draft list shows them; Send anyway sends it once.
func TestMCPSendConfirmWarns(t *testing.T) {
	h, acc := mcpSendHarness(t)
	h.env.InstallPlugin(t, "send-warn")
	h.see("Send this email?")
	h.click("Send")
	h.see("Check before sending: check before sending: Quarterly plan")
	if h.outbox(acc) != 0 {
		t.Fatal("sent before the warning was acknowledged")
	}
	h.click("Send anyway")
	h.until("queued", func() bool { return h.outbox(acc) == 1 })
	h.until("the dialog gone", func() bool { return !h.tt.HasText("Send anyway") })
	h.until("its window told", func() bool { return h.hasCall("DraftDeleted ") })
	h.drain()
	if err := h.env.Svc.ResolveMCPSendAcknowledged(context.Background(), h.app.mcpSend.warnID, h.app.mcpSend.warnings.Digest, true); !errors.Is(err, core.ErrInvalidState) {
		t.Fatalf("the request was not ended: %v", err)
	}
}

// Cancelling the warnings drops the request: nothing is sent.
func TestMCPSendConfirmWarnsCancel(t *testing.T) {
	h, acc := mcpSendHarness(t)
	h.env.InstallPlugin(t, "send-warn")
	h.see("Send this email?")
	h.click("Send")
	h.see("Check before sending: check before sending: Quarterly plan")
	evs, unsub := h.env.Svc.Subscribe()
	defer unsub()
	h.click("Cancel")
	h.until("the dialog gone", func() bool { return !h.tt.HasText("Send anyway") })
	// The cancel reaches the backend off the UI thread, over the socket.
	for ended := false; !ended; {
		select {
		case ev := <-evs:
			ended = ev.Type == events.MCPSendsChanged
		case <-time.After(10 * time.Second):
			t.Fatal("the cancel never reached the backend")
		}
	}
	if err := h.env.Svc.ResolveMCPSendAcknowledged(context.Background(), h.app.mcpSend.warnID, h.app.mcpSend.warnings.Digest, true); !errors.Is(err, core.ErrInvalidState) {
		t.Fatalf("the request was not ended: %v", err)
	}
	if h.outbox(acc) != 0 {
		t.Fatal("sent after cancel")
	}
}

// A newer revision's request replaces the one shown without bringing the
// window to the front again.
func TestMCPSendConfirmReplaced(t *testing.T) {
	h, acc := mcpSendHarness(t)
	h.see("Quarterly plan")
	h.until("the notification", func() bool { return h.hasCall("Notify mcp_send:") })
	ctx := context.Background()
	ds, err := h.env.Svc.ListDrafts(ctx, acc.ID)
	if err != nil || len(ds) != 1 {
		t.Fatalf("drafts %v %v", ds, err)
	}
	d := ds[0]
	d.Subject = "Revised plan"
	if d, err = h.env.Svc.SaveDraft(ctx, d); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(t.TempDir(), "plan.pdf")
	if err := os.WriteFile(f, make([]byte, 2048), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := h.env.Svc.AddAttachment(ctx, d.ID, f); err != nil {
		t.Fatal(err)
	}
	if d, err = h.env.Svc.GetDraft(ctx, d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := h.env.Svc.RequestMCPSend(ctx, d.ID, d.Revision); err != nil {
		t.Fatal(err)
	}
	h.see("Revised plan")
	h.drain()
	shown, notified := 0, 0
	for _, c := range h.plat.Calls() {
		if c == "ShowWindow" {
			shown++
		}
		if strings.HasPrefix(c, "Notify mcp_send:") {
			notified++
		}
	}
	if shown != 1 || notified != 1 {
		t.Fatalf("brought to the front %d times, notified %d times", shown, notified)
	}
	// The user confirms the version sent: Send waits a moment, saying the draft changed.
	h.see("This changed just now; check it again before you send it.")
	h.click("Send")
	h.drain()
	if h.outbox(acc) != 0 {
		t.Fatal("the new revision was sent unseen")
	}
	h.advance(mcpSendHold)
	h.click("Send")
	h.until("queued", func() bool { return h.outbox(acc) == 1 })
}

// Closing the window drops the request: nothing is sent, the draft stays.
func TestMCPSendConfirmWindowClose(t *testing.T) {
	h, acc := mcpSendHarness(t)
	h.see("Send this email?")
	h.click("Cancel")
	h.until("rejected", func() bool {
		ps, err := h.env.Svc.PendingMCPSends(context.Background())
		return err == nil && len(ps) == 0
	})
	if h.outbox(acc) != 0 {
		t.Fatal("sent after cancel")
	}
	ds, err := h.env.Svc.ListDrafts(context.Background(), acc.ID)
	if err != nil || len(ds) != 1 {
		t.Fatalf("drafts %v %v", ds, err)
	}
}

// Picking Send directly shows its risk.
func TestMCPSendSettingRisk(t *testing.T) {
	h, _ := withAccount(t)
	h.aiTab(aiApps)
	h.see("Send through MCP")
	risk := "it can send in your name without your confirmation"
	if h.tt.HasText(risk) {
		t.Fatal("the risk shows under Confirm each time")
	}
	h.click("Confirm each time")
	h.click("Send directly")
	h.see(risk)
	h.until("saved", func() bool {
		st, err := h.env.Svc.GetSettings(context.Background())
		return err == nil && st.MCPSend == core.MCPSendDirect
	})
}
