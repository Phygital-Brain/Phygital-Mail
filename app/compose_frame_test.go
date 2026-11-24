package app

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// stubView stands in for the compose page's web view: the Tester places it
// and calls nothing on it.
type stubView struct{ ui.NativeWebView }

// inline stands for the platform's inline compose: OpenCompose's frame
// shows at once; CloseCompose hides it and goes on, as the page's flush
// answering saved would, unless keep (the user kept it after a failed save).
type inline struct {
	h      *harness
	frame  *ComposeFrame
	keep   bool
	closes int
}

// showInline shows draft id's compose as the platform would, and makes
// CloseCompose end as the protocol does.
func (h *harness) showInline(id int64) *inline {
	h.t.Helper()
	in := &inline{h: h, frame: NewComposeFrame(stubView{}, func() {})}
	h.plat.mu.Lock()
	h.plat.closeCompose = func(then func()) {
		in.closes++
		if in.keep {
			return
		}
		f := in.frame
		h.post(func() { h.app.HideCompose(f) }) // Destroy, then the release, then then
		h.post(then)
	}
	h.plat.mu.Unlock()
	h.app.ShowCompose(in.frame, id)
	h.drain()
	h.tt.Frame()
	return in
}

func (h *harness) newDraft(mode string) core.Draft {
	h.t.Helper()
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil || len(accs) == 0 {
		h.t.Fatal("no account", err)
	}
	d, err := h.env.Svc.NewDraft(context.Background(), accs[0].ID, mode, 0)
	if err != nil {
		h.t.Fatal(err)
	}
	return d
}

// The compose shows in the main window in place of the list (design
// "Write"): its top bar names it New message and shows the save status, the page
// sits under the bar in the content column, and its toasts rise 8 above its
// send bar, level with the bar's input, in the window's coordinates.
func TestComposeInlineFrame(t *testing.T) {
	h, _ := mailHarness(t, nil, "alice@example.com")
	route := h.app.route
	in := h.showInline(h.newDraft("new").ID)
	f := in.frame
	f.SetTitleBar("Re: Q4 partnership proposal", "Draft saved · 11:42")
	h.see("New message")
	h.see("Draft saved · 11:42")
	if h.tt.HasText("Compose") {
		t.Fatalf("the list still shows beside the compose: %q", h.tt.Texts())
	}
	title, _ := h.tt.Find("New message")
	ox, oy := f.Origin()
	if float32(oy) < title.Y+title.H || float32(oy) < theme.TopBar {
		t.Fatalf("the page at (%d, %d) is not under the top bar %v", ox, oy, title)
	}
	if h.app.route != route {
		t.Fatalf("showing the compose navigated to %+v", h.app.route)
	}

	bar, field := ui.Rect{X: 8, Y: 600, W: 844, H: 112}, ui.Rect{X: 620, Y: 660, W: 220, H: 32}
	f.SetToastBar(bar, field)
	f.Toast(kit.ToastError, "Something went wrong: boom")
	for range 3 {
		h.tt.Frame()
	}
	h.tt.Advance(2 * theme.MotionBase)
	h.tt.Frame()
	msg, ok := h.tt.Find("Something went wrong: boom")
	if !ok {
		t.Fatalf("no toast: %q", h.tt.Texts())
	}
	right, top := float32(ox)+field.X+field.W, float32(oy)+bar.Y-8 // the design's 8 above the bar
	if msg.Y+msg.H > top || msg.X+msg.W > right || msg.X < right-theme.ToastWidth {
		t.Errorf("toast text at %v, want it in the 360 wide toast ending at x %v, above y %v", msg, right, top)
	}
	if dir := os.Getenv("PHYGITAL_MAIL_SHOTS"); dir != "" {
		out, err := os.Create(filepath.Join(dir, "ComposeFrame.png"))
		if err != nil {
			t.Fatal(err)
		}
		defer out.Close()
		if err := png.Encode(out, h.tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}

// A reply's top bar says Reply, once the draft's mode is read.
func TestComposeInlineReplyTitle(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	h.env.Deliver(t, accs[0].ID, "INBOX", coretest.Msg("bob@example.com", accs[0].Email, "plan", "the plan"))
	page, err := h.env.Svc.ListMessages(context.Background(), core.View{Unified: "inbox"}, "", 10)
	if err != nil || len(page.Items) == 0 {
		t.Fatal("no message", err)
	}
	d, err := h.env.Svc.NewDraft(context.Background(), accs[0].ID, "reply", page.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	h.showInline(d.ID)
	h.see("Reply")
	if h.tt.HasText("New message") {
		t.Fatalf("a reply titled New message: %q", h.tt.Texts())
	}
}

// The close button, Escape and ⌘[ each leave through CloseCompose
// (the flush, then the close) and show the list again, the route unchanged:
// ⌘[ leaves the compose only, it does not go back in the history too.
func TestComposeInlineLeaves(t *testing.T) {
	h, _ := mailHarness(t, nil, "alice@example.com")
	route := h.app.route
	for _, how := range []string{"Close", "Escape", "Cmd+["} { // design "Write" v6: close, no back button
		in := h.showInline(h.newDraft("new").ID)
		h.see("New message")
		switch how {
		case "Escape":
			h.tt.Key(0, ui.KeyEscape)
		case "Cmd+[":
			h.tt.Key(ui.Cmd, ui.KeyBracketLeft)
		default:
			h.click(how)
		}
		h.until("the list after "+how, func() bool { return h.app.compose == nil && h.tt.HasText("Compose") })
		if in.closes != 1 {
			t.Fatalf("%s closed through CloseCompose %d times", how, in.closes)
		}
		if h.app.route != route {
			t.Fatalf("%s left to %+v", how, h.app.route)
		}
	}
}

// Another page (the rail) waits for the compose to close, then opens; when
// the user keeps the compose (its save failed), nothing moves.
func TestComposeInlineRailWaitsForClose(t *testing.T) {
	h, _ := mailHarness(t, nil, "alice@example.com")
	route := h.app.route
	in := h.showInline(h.newDraft("new").ID)
	in.keep = true
	h.click("Contacts")
	if in.closes != 1 {
		t.Fatalf("the rail closed through CloseCompose %d times", in.closes)
	}
	h.advance(0)
	if h.app.compose == nil || h.app.route != route {
		t.Fatalf("kept compose, yet compose %v, route %+v", h.app.compose, h.app.route)
	}
	in.keep = false
	h.click("Contacts")
	h.until("the contacts", func() bool { return h.app.compose == nil && h.app.route.Page == PageContacts })
	if in.closes != 2 {
		t.Fatalf("closes %d", in.closes)
	}
	h.click("Mail")
	h.until("the mail", func() bool { return h.app.route.Page == PageMail })
}

// The drafts list knows a draft open in the inline compose as being edited
// (its chip and the pane's notice, behind the compose); once it closes and
// the platform says so, the list reads it as saved again.
func TestComposeInlineDraftNoticeState(t *testing.T) {
	h, ds := draftsHarness(t, "Draft hello")
	id := ds[0].ID
	h.plat.setComposeOpen(id, true)
	h.app.ComposeWindowsChanged()
	h.showInline(id)
	h.until("the draft read as edited", func() bool { return h.app.mail.draftView[id].editing })
	if h.tt.HasText("Editing") {
		t.Fatalf("the drafts list shows beside the compose: %q", h.tt.Texts())
	}
	h.tt.Key(0, ui.KeyEscape)
	h.plat.setComposeOpen(id, false)
	h.app.ComposeWindowsChanged()
	h.until("the list, the draft saved", func() bool {
		return h.app.compose == nil && !h.app.mail.draftView[id].editing && h.tt.HasText("Draft hello") && !h.tt.HasText("Editing")
	})
	if !slices.Contains(h.plat.Calls(), "CloseCompose") {
		t.Fatal("Escape did not close the compose")
	}
}

// The compose's web view is a flat grey until its page paints: it stays clear
// until the page says it is up (its title bar call), or a moment has passed.
func TestComposeFrameClearUntilPainted(t *testing.T) {
	f := NewComposeFrame(stubView{}, func() {})
	f.mu.Lock()
	early := f.painted
	f.mu.Unlock()
	if early {
		t.Fatal("painted before its page said so")
	}
	f.SetTitleBar("Hi", "")
	f.mu.Lock()
	late := f.painted
	f.mu.Unlock()
	if !late {
		t.Fatal("still clear after its page said it is up")
	}
}

// A reply started on a mail open beside its list shows in the mail's pane:
// the list stays on the left, the reply over the mail it answers. Closing it
// leaves the mail open; a new message still fills the window.
func TestComposeReplyInPane(t *testing.T) {
	h, accs := mailHarness(t, nil, "alice@example.com")
	plan := h.deliverOne(accs[0], coretest.Msg("bob@example.com", accs[0].Email, "plan", "the plan"))
	h.deliverOne(accs[0], coretest.Msg("carol@example.com", accs[0].Email, "lunch", "lunch on Friday"))
	h.syncNow(accs[0])
	h.waitMail("both in the list", func() bool { return h.tt.HasText("lunch") && h.tt.HasText("plan") })
	h.openThread(plan.ThreadID)
	planID := plan.ID
	d, err := h.env.Svc.NewDraft(context.Background(), accs[0].ID, "reply", planID)
	if err != nil {
		t.Fatal(err)
	}
	in := h.showInline(d.ID)
	h.until("the reply in the mail's pane", func() bool { return h.app.mail.replyInPane() })
	h.tt.Frame()
	if !h.tt.HasText("lunch") || !h.tt.HasText("Reply") {
		t.Fatalf("the list or the reply is missing: %q", h.tt.Texts())
	}
	title, _ := h.tt.Find("Reply")
	if ox, oy := in.frame.Origin(); float32(ox) < title.X-1 || float32(oy) < title.Y+title.H {
		t.Fatalf("the reply's page at (%d, %d) is not in the mail's pane under its bar %v", ox, oy, title)
	}
	h.tt.Key(0, ui.KeyEscape)
	h.until("the reply closed", func() bool { return h.app.compose == nil })
	if h.app.route.ThreadID == 0 {
		t.Fatal("closing the reply closed the mail too")
	}
}
