package webui

import (
	"log"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

var (
	// Closing tells a compose page its compose is closing: it flushes its
	// input and calls ComposePage.Closed with the payload, the close
	// attempt, so an answer to an earlier attempt counts for nothing.
	Closing = mygo.NewEvent[int]("closing")
	// ThemeChanged carries the theme to every page when the settings change.
	ThemeChanged = mygo.NewEvent[Theme]("theme")
)

// closeWait is how long a closing compose waits for its page before asking.
const closeWait = 5 * time.Second

// Window is one compose, as Windows drives it: a compose page and what shows
// it (in the app, the main window's place for it, app.ComposeFrame). ID is
// unique to it, never reused while Windows knows it: its session's key.
type Window interface {
	ID() int
	Focus()
	// Destroy takes the compose away without asking again; Windows.Closed is
	// told once it has gone.
	Destroy()
	// EmitClosing tells the page to flush and call Closed with gen.
	EmitClosing(gen int)
}

// starter is a Window whose page loads only on Start, which Windows calls
// once the draft is attached: the page's first call finds its session.
type starter interface{ Start() }

// winState is where a window is in closing.
type winState int

const (
	idle       winState = iota
	waiting             // for its page's answer, or the timeout
	asking              // the user whether to close it anyway
	destroying          // until it reports Closed
)

// win is an open window. gen counts its close attempts, so a timer of an
// earlier one does nothing.
type win struct {
	w     Window
	draft int64
	state winState
	gen   int
	stop  func() bool
}

// closeBatch is a CloseAll or Leave waiting for its windows: left are the
// ones not gone or kept yet, kept whether the user kept any. dones are the
// callers waiting, quit whether a CloseAll is among them.
type closeBatch struct {
	left  map[int]bool
	kept  bool
	dones []func(ok bool)
	quit  bool
}

// Windows opens one compose per draft and lets none close or quit with input
// unsaved: a compose closes once its page reports its last input saved, or
// the user chose to close it anyway. No timeout closes one. With One, at most
// one is open: opening another draft closes it first.
type Windows struct {
	c         *Compose
	newWindow func(draftID int64) Window
	ask       func(w Window) bool
	after     func(d time.Duration, f func()) (stop func() bool) // the clock; tests swap it
	spawn     func(f func())                                     // runs a release; tests swap it

	mu      sync.Mutex // never held while calling a Window, ask or a done
	byDraft map[int64]*win
	byID    map[int]*win
	batch   *closeBatch // the CloseAll in progress
	// releasing holds the drafts whose closed window is being released:
	// true when an Open waits for that to finish.
	releasing map[int64]bool
	// opening holds the drafts whose window is being made: true when an
	// Open joined it, to focus the window once it exists.
	opening map[int64]bool

	// OnChange, when set (before any window opens), is called after a window
	// registers and after a closed window's release, the empty-draft delete
	// included: IsOpen has changed. Never under mu.
	OnChange func()
	// OnOpening, when set, is called once Open has reserved a draft and
	// before its window is made, never under mu: IsOpen is already true. It
	// may block, so whoever must know (the backend's Send directly) knows first.
	OnOpening func()

	// One, when set before any Open, keeps at most one window: Open of
	// another draft closes the open one as Leave does, flush and question
	// included, and opens the draft once it has gone; when the user keeps the
	// open one, the draft does not open (and is deleted if empty, as nothing
	// ever showed it). The last Open waiting wins.
	One  bool
	next int64 // One: the draft to open once the open window has gone; 0 none
}

// IsOpen reports whether draftID's window is open or being made.
func (ws *Windows) IsOpen(draftID int64) bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	_, making := ws.opening[draftID]
	return making || ws.byDraft[draftID] != nil
}

// OpenDrafts is every draft IsOpen reports, for the backend (SetComposeOpen).
func (ws *Windows) OpenDrafts() []int64 {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ids := slices.Collect(maps.Keys(ws.byDraft))
	for id := range ws.opening {
		if ws.byDraft[id] == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

func (ws *Windows) changed() {
	if ws.OnChange != nil {
		ws.OnChange()
	}
}

// NewWindows opens windows with newWindow. ask shows "Some changes weren't saved" for
// a window whose last input could not be saved: true closes it anyway.
// Windows hears the pages' final flush through c.OnClosed.
func NewWindows(c *Compose, newWindow func(draftID int64) Window, ask func(w Window) bool) *Windows {
	ws := &Windows{c: c, newWindow: newWindow, ask: ask, byDraft: map[int64]*win{}, byID: map[int]*win{}, releasing: map[int64]bool{}, opening: map[int64]bool{},
		after: func(d time.Duration, f func()) func() bool { return time.AfterFunc(d, f).Stop },
		spawn: func(f func()) { go f() }}
	c.OnClosed(ws.answer)
	c.OnDone(ws.Done)
	return ws
}

// Open shows draftID's window, opening it unless it is open already. While
// the draft's closed window is still being released, the Open waits for
// that: it opens then, unless the release deleted the draft as empty. While
// the window is being made, the Open joins that: it is focused once made.
func (ws *Windows) Open(draftID int64) {
	ws.mu.Lock()
	if x := ws.byDraft[draftID]; x != nil {
		ws.mu.Unlock()
		x.w.Focus()
		return
	}
	if _, ok := ws.opening[draftID]; ok {
		ws.opening[draftID] = true
		ws.mu.Unlock()
		return
	}
	if ws.One && (len(ws.byID) > 0 || len(ws.opening) > 0) {
		// Another is open, closing, being released or being made: it goes
		// first (make closes one made meanwhile), then openNext opens this.
		dropped := ws.next
		ws.next = draftID
		ws.mu.Unlock()
		if dropped != 0 && dropped != draftID {
			ws.drop(dropped)
		}
		ws.closeAll(ws.openNext, false)
		return
	}
	if _, ok := ws.releasing[draftID]; ok {
		ws.releasing[draftID] = true
		ws.mu.Unlock()
		return
	}
	ws.opening[draftID] = false
	ws.mu.Unlock()
	if ws.OnOpening != nil {
		ws.OnOpening()
	}
	ws.make(draftID)
}

// make makes and registers draftID's window, reserved in opening, and
// focuses it if an Open joined meanwhile. With One, an Open of another draft
// that came meanwhile closes it again.
func (ws *Windows) make(draftID int64) {
	w := ws.newWindow(draftID)
	ws.c.Attach(w.ID(), draftID)
	x := &win{w: w, draft: draftID}
	ws.mu.Lock()
	focus := ws.opening[draftID]
	delete(ws.opening, draftID)
	ws.byDraft[draftID], ws.byID[w.ID()] = x, x
	superseded := ws.One && ws.next != 0 && ws.next != draftID
	ws.mu.Unlock()
	if s, ok := w.(starter); ok {
		s.Start()
	}
	if focus {
		w.Focus()
	}
	ws.changed()
	if superseded {
		ws.closeAll(ws.openNext, false)
	}
}

// openNext ends a close One's Open started: once every window went, the
// draft waiting opens; when the user kept one, it is dropped.
func (ws *Windows) openNext(ok bool) {
	ws.mu.Lock()
	id := ws.next
	ws.next = 0
	ws.mu.Unlock()
	switch {
	case id == 0:
	case !ok:
		ws.drop(id)
	case ws.c.exists(id):
		ws.Open(id)
	default:
		log.Printf("not opening draft %d: it is gone", id)
	}
}

// drop gives up draft id, which One was to open and never showed: deleted
// if empty (Compose.dropUnopened), off the caller, as a release is.
func (ws *Windows) drop(id int64) {
	ws.spawn(func() {
		if ws.c.dropUnopened(id) {
			ws.changed()
		}
	})
}

// RequestClose starts closing window winID, from its OnClose (always
// prevented): the page flushes, then the window closes once the page
// reports saved, or asks on a failed save or after 5 s without an answer.
// A window already closing goes on as it was: one flush, one question.
func (ws *Windows) RequestClose(winID int) {
	ws.mu.Lock()
	x := ws.byID[winID]
	if x == nil || x.state != idle {
		ws.mu.Unlock()
		return
	}
	x.state = waiting
	x.gen++
	gen := x.gen
	x.stop = ws.after(closeWait, func() { ws.answer(winID, gen, false) })
	ws.mu.Unlock()
	x.w.EmitClosing(gen)
}

// answer settles a waiting window, from its page or its timer: saved
// closes it; otherwise the user chooses. gen is the close attempt answered:
// an answer for a window not waiting, or for an earlier attempt, does
// nothing.
func (ws *Windows) answer(winID, gen int, saved bool) {
	ws.mu.Lock()
	x := ws.byID[winID]
	if x == nil || x.state != waiting || gen != x.gen {
		ws.mu.Unlock()
		return
	}
	x.stop()
	if !saved {
		x.state = asking
		ws.mu.Unlock()
		closeAnyway := ws.ask(x.w)
		ws.mu.Lock()
		if ws.byID[winID] != x || x.state != asking { // it went meanwhile (Done)
			ws.mu.Unlock()
			return
		}
		if !closeAnyway {
			x.state = idle
			done := ws.settle(winID, true)
			ws.mu.Unlock()
			done()
			return
		}
	}
	x.state = destroying
	ws.mu.Unlock()
	x.w.Destroy()
}

// Done destroys window winID now, without a flush or a question: its draft
// was sent or discarded. A close or quit waiting for it settles once it has
// gone.
func (ws *Windows) Done(winID int) {
	ws.mu.Lock()
	x := ws.byID[winID]
	if x == nil || x.state == destroying {
		ws.mu.Unlock()
		return
	}
	if x.state == waiting {
		x.stop()
	}
	x.state = destroying
	ws.mu.Unlock()
	x.w.Destroy()
}

// CloseDraft destroys draftID's window, if one is open, as Done: the draft
// was deleted elsewhere.
func (ws *Windows) CloseDraft(draftID int64) {
	ws.mu.Lock()
	x := ws.byDraft[draftID]
	ws.mu.Unlock()
	if x != nil {
		ws.Done(x.w.ID())
	}
}

// Closed is told when window winID went, on any goroutine: it returns
// at once, and its page's session is released (Compose.Release, which
// waits for a call in progress and deletes an empty draft) on another
// goroutine. The window counts as open, and a CloseAll waits for it, until
// that release is done, so a quit never exits in the middle of it.
func (ws *Windows) Closed(winID int) {
	ws.mu.Lock()
	x := ws.byID[winID]
	if x != nil {
		x.state = destroying
		if ws.byDraft[x.draft] == x {
			delete(ws.byDraft, x.draft)
			ws.releasing[x.draft] = false
		}
	}
	ws.mu.Unlock()
	ws.spawn(func() {
		ws.c.Release(winID)
		if x != nil {
			// The reopen is reserved in opening under the same lock that ends
			// the release, so no Open slips in between to make a second window.
			ws.mu.Lock()
			reopen := ws.releasing[x.draft]
			delete(ws.releasing, x.draft)
			if reopen {
				ws.opening[x.draft] = false
			}
			ws.mu.Unlock()
			if reopen {
				if ws.c.exists(x.draft) {
					if ws.OnOpening != nil { // as Open does: whoever must know, first
						ws.OnOpening()
					}
					ws.make(x.draft)
				} else {
					ws.mu.Lock()
					delete(ws.opening, x.draft)
					ws.mu.Unlock()
					log.Printf("not opening draft %d: deleted as empty when its window closed", x.draft)
				}
			}
		}
		ws.mu.Lock()
		done := func() {}
		if x != nil && ws.byID[winID] == x {
			delete(ws.byID, winID)
			done = ws.settle(winID, false)
		}
		ws.mu.Unlock()
		ws.changed()
		done()
	})
}

// Count is the number of open windows.
func (ws *Windows) Count() int {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	return len(ws.byID)
}

// CloseAll closes every window as RequestClose does, for quitting; done
// reports, once every one has gone or been kept, whether all went. A
// CloseAll while one is in progress joins it: only the first done runs. It
// joins a Leave in progress too, its done running with the Leave's.
func (ws *Windows) CloseAll(done func(ok bool)) { ws.closeAll(done, true) }

// Leave closes every window as CloseAll does, for leaving the place the
// compose shows in (its back button, another page, the main window's
// close), and runs then once all have gone and been released: at once with
// none open; never when the user kept one. It joins a close in progress.
func (ws *Windows) Leave(then func()) {
	ws.closeAll(func(ok bool) {
		if ok {
			then()
		}
	}, false)
}

// closeAll is CloseAll (quit) or Leave: done runs once, with the batch.
func (ws *Windows) closeAll(done func(ok bool), quit bool) {
	ws.mu.Lock()
	if b := ws.batch; b != nil {
		if !quit || !b.quit { // a second quit's done does not run
			b.dones = append(b.dones, done)
			b.quit = b.quit || quit
		}
		ws.mu.Unlock()
		return
	}
	if len(ws.byID) == 0 {
		ws.mu.Unlock()
		done(true)
		return
	}
	b := &closeBatch{left: map[int]bool{}, dones: []func(bool){done}, quit: quit}
	var ids []int
	for id := range ws.byID {
		b.left[id] = true
		ids = append(ids, id)
	}
	ws.batch = b
	ws.mu.Unlock()
	for _, id := range ids {
		ws.RequestClose(id)
	}
}

// settle marks window id gone or kept in the CloseAll in progress and
// returns what to run once ws.mu is released: its done, when id was the
// last it waited for. ws.mu is held.
func (ws *Windows) settle(id int, kept bool) func() {
	b := ws.batch
	if b == nil || !b.left[id] {
		return func() {}
	}
	delete(b.left, id)
	b.kept = b.kept || kept
	if len(b.left) > 0 {
		return func() {}
	}
	ws.batch = nil
	return func() {
		for _, done := range b.dones {
			done(!b.kept)
		}
	}
}

// PageGlow is where a page (an inline compose, a reader body) sits in the
// main window and the window's size, in CSS pixels: the page paints the
// window's glow behind it, lined up with the glow around it.
type PageGlow struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// PageGlowed tells a page where it sits, when that changes.
var PageGlowed = mygo.NewEvent[PageGlow]("pageGlow")

// ComposeCommand is what a button of the inline compose's top bar asks its
// page to do: "send", "send-menu" (the Send button's menu, at X, Y in the
// page's CSS pixels), "send-later", "attach", "formatting" or "from" (the
// account ID).
type ComposeCommand struct {
	Action string `json:"action"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	ID     int64  `json:"id"`
}

// ComposeCommanded tells a compose page what its top bar asked.
var ComposeCommanded = mygo.NewEvent[ComposeCommand]("composeCommand")
