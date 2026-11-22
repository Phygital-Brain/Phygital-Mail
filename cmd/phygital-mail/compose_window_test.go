package main

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/app"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/webui"
	"github.com/egoist/mygo"
)

// fakeWindows is the compose as the quit hook sees it.
type fakeWindows struct {
	n  int
	ok bool // what CloseAll reports
}

func (w *fakeWindows) Count() int { return w.n }
func (w *fakeWindows) CloseAll(done func(bool)) {
	if w.ok {
		w.n = 0
	}
	done(w.ok)
}

func TestQuitHookWebThenNative(t *testing.T) {
	quits := 0
	old := quitApp
	quitApp = func() { quits++ }
	t.Cleanup(func() { quitApp = old })
	natives := 0
	ws := &fakeWindows{n: 2}
	resets, kept := 0, 0
	hook := quitHook(ws, func(*mygo.QuitEvent) { natives++ }, func() { resets++ }, func() { kept++ })

	e := &mygo.QuitEvent{}
	hook(e)
	if !e.DefaultPrevented() || natives != 0 || quits != 0 || kept != 1 {
		t.Fatalf("a window kept: prevented %v, native %d, quit %d, kept %d", e.DefaultPrevented(), natives, quits, kept)
	}

	ws.ok = true
	e = &mygo.QuitEvent{}
	hook(e)
	if !e.DefaultPrevented() || natives != 0 || quits != 1 {
		t.Fatalf("all closed: prevented %v, native %d, quit %d", e.DefaultPrevented(), natives, quits)
	}

	e = &mygo.QuitEvent{} // the quit again, with no compose window
	hook(e)
	if natives != 1 || quits != 1 || resets != 2 {
		t.Fatalf("no windows: native %d, quit %d, reset %d", natives, quits, resets)
	}
}

// A quit the native flush ran for, then cancelled by a compose window the
// user kept, flushes again on the next quit instead of closing the App.
func TestQuitCancelledThenNativeFlushesAgain(t *testing.T) {
	old := quitApp
	quitApp = func() {}
	t.Cleanup(func() { quitApp = old })
	var proceed func()
	flushes, closes, quits := 0, 0, 0
	nq := &nativeQuit{beforeClose: func(p func()) { flushes++; proceed = p }, close: func() { closes++ }, quit: func() { quits++ }}
	ws := &fakeWindows{}
	hook := quitHook(ws, nq.onQuit, nq.reset, nil)

	e := &mygo.QuitEvent{} // e.g. the main window's close: no compose window yet
	hook(e)
	if !e.DefaultPrevented() || flushes != 1 {
		t.Fatalf("first quit: prevented %v, flushes %d", e.DefaultPrevented(), flushes)
	}
	proceed() // saved; it quits again
	if quits != 1 || !nq.flushed {
		t.Fatalf("after the flush: quits %d, flushed %v", quits, nq.flushed)
	}

	ws.n = 1 // a compose window opened meanwhile; the user keeps it
	e = &mygo.QuitEvent{}
	hook(e)
	if !e.DefaultPrevented() || closes != 0 {
		t.Fatalf("kept window: prevented %v, closes %d", e.DefaultPrevented(), closes)
	}

	ws.n = 0 // the user edits in the main window, closes the compose window, quits
	e = &mygo.QuitEvent{}
	hook(e)
	if !e.DefaultPrevented() || flushes != 2 || closes != 0 {
		t.Fatalf("next quit: prevented %v, flushes %d, closes %d", e.DefaultPrevented(), flushes, closes)
	}
	proceed()
	e = &mygo.QuitEvent{}
	hook(e)
	if e.DefaultPrevented() || closes != 1 {
		t.Fatalf("flushed quit: prevented %v, closes %d", e.DefaultPrevented(), closes)
	}
}

// A native save still running when a later quit's reset ran (the user then
// kept a compose window) must not quit the App when it completes.
func TestStaleNativeFlushDoesNotQuit(t *testing.T) {
	var proceed func()
	quits := 0
	nq := &nativeQuit{beforeClose: func(p func()) { proceed = p }, close: func() {}, quit: func() { quits++ }}
	e := &mygo.QuitEvent{}
	nq.onQuit(e) // native save starts
	old := proceed
	nq.reset() // a second quit found a compose window; the user kept it
	old()      // the first native save completes
	if quits != 0 || nq.flushed {
		t.Fatalf("stale proceed: quits %d, flushed %v", quits, nq.flushed)
	}
	nq.onQuit(&mygo.QuitEvent{}) // the next quit flushes again and its own proceed quits
	proceed()
	if quits != 1 || !nq.flushed {
		t.Fatalf("fresh proceed: quits %d, flushed %v", quits, nq.flushed)
	}
}

func TestComposeWindowNavigation(t *testing.T) {
	for _, entry := range []string{"mygo://localhost/compose.html", "http://localhost:5173/compose.html"} {
		if !sameDocument(entry, entry) || !sameDocument(entry, entry+"#x") {
			t.Errorf("%s denied itself", entry)
		}
		for _, u := range []string{"https://example.com/", "file:///etc/passwd", "mygo://localhost/other.html", "", "javascript:alert(1)"} {
			if sameDocument(entry, u) {
				t.Errorf("%s allowed %q", entry, u)
			}
		}
	}
	if sameDocument("", "") {
		t.Error("no entry yet allowed a navigation")
	}
}

// The compose page is the main window's: its slot hands a frame only to the
// compose shown, never to one closed before it (a late toast or title).
func TestComposeSlot(t *testing.T) {
	var s composeSlot
	if f, _ := s.get(0); f != nil {
		t.Fatal("a frame with none shown")
	}
	a, b := app.NewComposeFrame(nil, func() {}), app.NewComposeFrame(nil, func() {})
	s.set(3, a)
	if f, _ := s.get(3); f != a {
		t.Fatal("compose 3 has no frame")
	}
	s.set(4, b) // the next compose, opened once 3 went
	s.clear(3)  // 3's Destroy, late
	if f, _ := s.get(4); f != b {
		t.Fatal("a late clear of 3 took 4's frame")
	}
	if f, _ := s.get(3); f != nil {
		t.Fatal("3 still reaches a frame")
	}
	s.clear(4)
	if f, _ := s.get(4); f != nil {
		t.Fatal("4 cleared, still a frame")
	}
}

type pageCtxKey struct{}

// fakeInline is inlineCompose without mygo: its page is registered as a
// compose page on creation and unregistered on Destroy, which tells Windows.
type fakeInline struct {
	id      int
	key     string
	roles   *webui.Pages
	ws      *webui.Windows
	closing chan int // EmitClosing's gens
	gone    atomic.Bool
}

func (w *fakeInline) ID() int             { return w.id }
func (w *fakeInline) Focus()              {}
func (w *fakeInline) EmitClosing(gen int) { w.closing <- gen }
func (w *fakeInline) Destroy() {
	if w.gone.CompareAndSwap(false, true) {
		w.roles.Unregister(w.key)
		w.ws.Closed(w.id)
	}
}

// inlineFixture is the GUI's compose wiring with the window faked: Windows
// with One, the role registry, and the bound ComposePage.
type inlineFixture struct {
	c     *webui.Compose
	ws    *webui.Windows
	page  *webui.ComposePage
	made  []*fakeInline
	keep  atomic.Bool // what the unsaved question answers: true is Go back
	asked atomic.Int32
}

func newInlineFixture(t *testing.T) *inlineFixture {
	f := &inlineFixture{}
	roles := webui.NewPages(func(ctx context.Context) any { return ctx.Value(pageCtxKey{}) })
	c := webui.NewCompose()
	f.c = c
	f.page = webui.NewComposePage(c, webui.PageDeps{Pages: roles})
	f.ws = webui.NewWindows(c, func(int64) webui.Window {
		key := fmt.Sprintf("page %d", len(f.made)+1)
		w := &fakeInline{key: key, roles: roles, ws: f.ws, closing: make(chan int, 4)}
		w.id = roles.Register(key, webui.ComposeRole)
		f.made = append(f.made, w)
		return w
	}, func(webui.Window) bool {
		f.asked.Add(1)
		return !f.keep.Load()
	})
	f.ws.One = true
	return f
}

// answer is compose w's page answering its last Closing.
func (f *inlineFixture) answer(t *testing.T, w *fakeInline, saved bool) {
	t.Helper()
	select {
	case gen := <-w.closing:
		ctx := context.WithValue(context.Background(), pageCtxKey{}, w.key)
		if err := f.page.Closed(ctx, gen, saved); err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the page was never asked to flush")
	}
}

// Quitting with the compose open in the main window prevents the quit,
// asks its page to flush, and quits once it answered saved and went; a
// failed save asks, and keeping it keeps the App.
func TestQuitHookInlineComposeFlushesFirst(t *testing.T) {
	quits := make(chan struct{}, 2)
	old := quitApp
	quitApp = func() { quits <- struct{}{} }
	t.Cleanup(func() { quitApp = old })
	f := newInlineFixture(t)
	natives, kept := 0, make(chan struct{}, 2)
	hook := quitHook(f.ws, func(*mygo.QuitEvent) { natives++ }, func() {}, func() { kept <- struct{}{} })

	f.ws.Open(1)
	w := f.made[0]
	f.keep.Store(true)
	e := &mygo.QuitEvent{}
	hook(e)
	if !e.DefaultPrevented() || natives != 0 {
		t.Fatalf("prevented %v, native %d", e.DefaultPrevented(), natives)
	}
	f.answer(t, w, false)
	select {
	case <-kept:
	case <-time.After(5 * time.Second):
		t.Fatal("keeping the compose did not cancel the quit")
	}
	if f.asked.Load() != 1 || w.gone.Load() || f.ws.Count() != 1 {
		t.Fatalf("asked %d, gone %v, count %d", f.asked.Load(), w.gone.Load(), f.ws.Count())
	}

	f.keep.Store(false)
	e = &mygo.QuitEvent{}
	hook(e)
	f.answer(t, w, true)
	select {
	case <-quits:
	case <-time.After(5 * time.Second):
		t.Fatal("the quit did not go on once the compose went")
	}
	if !w.gone.Load() || f.ws.Count() != 0 || f.asked.Load() != 1 {
		t.Fatalf("gone %v, count %d, asked %d", w.gone.Load(), f.ws.Count(), f.asked.Load())
	}
	hook(&mygo.QuitEvent{}) // the quit again: no compose, the native part
	if natives != 1 {
		t.Fatalf("native %d", natives)
	}
}

// Opening a second draft while one shows closes the first through its page's
// flush, then shows the second; the first's page then reaches nothing.
func TestInlineComposeSecondDraftAfterFirstWent(t *testing.T) {
	f := newInlineFixture(t)
	env := coretest.New(t)
	acc := env.AddAccount(t, "alice@example.com")
	f.c.SetService(env.Svc)
	var ids []int64
	for range 2 {
		d, err := env.Svc.NewDraft(t.Context(), acc.ID, "new", 0)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, d.ID)
	}
	f.ws.Open(ids[0])
	a := f.made[0]
	f.ws.Open(ids[1])
	if len(f.made) != 1 {
		t.Fatal("the second opened beside the first")
	}
	f.answer(t, a, true)
	deadline := time.Now().Add(5 * time.Second)
	for !f.ws.IsOpen(ids[1]) {
		if time.Now().After(deadline) {
			t.Fatal("the second never opened")
		}
		time.Sleep(time.Millisecond)
	}
	if !a.gone.Load() || f.ws.IsOpen(ids[0]) || len(f.made) != 2 {
		t.Fatalf("first gone %v, open %v, made %d", a.gone.Load(), f.ws.IsOpen(ids[0]), len(f.made))
	}
	ctx := context.WithValue(context.Background(), pageCtxKey{}, a.key)
	if err := f.page.Closed(ctx, 1, true); !errors.Is(err, webui.ErrWrongPage) {
		t.Fatalf("the first's page after it went: %v", err)
	}
}

func TestQuitHookIsNotARelaunch(t *testing.T) {
	quitHook(&fakeWindows{}, func(*mygo.QuitEvent) {}, func() {}, nil)(&mygo.QuitEvent{})
	if relaunching.Load() {
		t.Fatal("a plain quit counted as a relaunch")
	}
}
