package app

import (
	"context"
	"sync"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// ComposeFrame is the native layer around a compose page shown in the main
// window (design "Write"): the top bar with the save status, the page's web
// view under it and, over both, the toasts the page asks for, above its send
// bar. Its setters run on any goroutine and ask the window to draw again;
// App.ComposeView draws it on the UI thread.
type ComposeFrame struct {
	view       ui.NativeWebView
	invalidate func()

	mu            sync.Mutex
	title, status string
	toasts        []ui.Toast
	bar, field    ui.Rect   // the page's, in its own coordinates
	origin        ui.Rect   // where the view is in the window, as last laid out
	painted       bool      // the page has said it is up: before, its view is clear, not the web view's flat grey
	glow          GlowPlace // last sent to the page, after it painted (Platform.ComposeGlow)
}

// composePaintWait is the longest the view stays clear for a page that has not
// said it is up: a page that never does is shown after it.
const composePaintWait = 1500 * time.Millisecond

// NewComposeFrame is the frame of view, which invalidate draws again.
func NewComposeFrame(view ui.NativeWebView, invalidate func()) *ComposeFrame {
	f := &ComposeFrame{view: view, invalidate: invalidate}
	time.AfterFunc(composePaintWait, func() { f.set(func() { f.painted = true }) })
	return f
}

func (f *ComposeFrame) set(fn func()) {
	f.mu.Lock()
	fn()
	f.mu.Unlock()
	f.invalidate()
}

// SetTitleBar keeps title (the subject, or New message) and shows status (the save
// state) in the top bar.
func (f *ComposeFrame) SetTitleBar(title, status string) {
	f.set(func() { f.title, f.status, f.painted = title, status, true }) // its page runs: it has painted
}

// Toast shows text as a toast of kind: kit.ToastSuccess, ToastWarning,
// ToastError, or "" for a plain one.
func (f *ComposeFrame) Toast(kind, text string) {
	f.set(func() { f.toasts = append(f.toasts, ui.Toast{ID: text, Title: text, Type: kind}) })
}

// SetToastBar places the toasts above the page's bar, level with field's
// right edge; empty rectangles put them back in the window's corner.
func (f *ComposeFrame) SetToastBar(bar, field ui.Rect) {
	f.set(func() { f.bar, f.field = bar, field })
}

// Origin is where the page's view is in the window: page coordinates (a
// menu's) plus it are the window's.
func (f *ComposeFrame) Origin() (x, y int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return int(f.origin.X), int(f.origin.Y)
}

// inlineCompose is the compose the main window shows in place of its
// content: its frame, its draft and that draft's mode ("reply", "forward",
// "new"…, read once it shows), which names the top bar.
type inlineCompose struct {
	frame *ComposeFrame
	draft int64
	mode  string
}

// ShowCompose shows f, draft draftID's compose, in place of the main
// window's content, over whatever page the route shows; leaving it shows
// that page again, as it was. UI thread (the platform posts it).
func (a *App) ShowCompose(f *ComposeFrame, draftID int64) {
	ic := &inlineCompose{frame: f, draft: draftID}
	a.compose = ic
	var d core.Draft
	a.do(func(ctx context.Context) (err error) {
		d, err = a.svc.GetDraft(ctx, draftID)
		return err
	}, func(err error) {
		if err == nil {
			ic.mode = d.Mode
		}
	})
}

// HideCompose takes f away once its compose has closed (UI thread): the page
// under it shows again, and the keyboard goes back to the native content as
// the page's web view goes.
func (a *App) HideCompose(f *ComposeFrame) {
	if a.compose != nil && a.compose.frame == f {
		a.compose = nil
	}
}

// leaveCompose closes the compose shown, if one is, and runs then once it has
// gone (Platform.CloseCompose: its page flushes; a failed save asks, and
// keeping it runs nothing). It reports whether one was shown.
func (a *App) leaveCompose(then func()) bool {
	if a.compose == nil {
		return false
	}
	a.plat.CloseCompose(then)
	return true
}

// closeCompose is the compose's back and close buttons, Escape and ⌘[: back
// to where the user was.
func (a *App) closeCompose() { a.leaveCompose(func() {}) }

// composeTitle is the top bar's title: what the draft answers, else New message.
func (ic *inlineCompose) title() string {
	switch ic.mode {
	case "reply":
		return i18n.T("reader.reply")
	case "reply_all":
		return i18n.T("reader.reply_all")
	case "forward":
		return i18n.T("reader.forward")
	}
	return i18n.T("compose.new")
}

// ComposeView draws the compose shown (design "Write"): a 76 high top bar
// with back, the title, the save status chip and close, then the page's web
// view in a column at most ReaderMaxWidth wide, centred; its toasts go to the
// window's toast host, above the page's send bar.
func (a *App) ComposeView(c *ui.Context) {
	ic := a.compose
	if ic == nil {
		return
	}
	f := ic.frame
	t := theme.Of(c)
	if c.Shortcut(0, ui.KeyEscape) { // ⌘[ is the shell's (App.View)
		a.closeCompose()
	}
	f.mu.Lock()
	status, toasts, bar, field, painted := f.status, f.toasts, f.bar, f.field, f.painted
	f.toasts = nil
	f.mu.Unlock()
	for _, ts := range toasts {
		c.AddToast(ts)
	}
	tile := kit.TileOpts{Size: theme.TileSize, Radius: theme.ControlRadius, Icon: theme.BarIcon}
	a.mail.bar(c).Children(func() {
		back := tile
		back.Field = true
		kit.TileButton(c, "arrow-left", i18n.T("shell.back"), back).OnClick(a.closeCompose)
		kit.Text(c, ic.title(), t.Text.Base).FontWeight(600).SingleLine().Shrink(1)
		ui.Spacer(c)
		if status != "" { // DraftsSaved · 11:42, from the page
			kit.BadgeWith(c, status, kit.BadgeOpts{Muted: true}).Shrink(1)
		}
		kit.TileButton(c, "x", i18n.T("common.close"), tile).OnClick(a.closeCompose)
	})
	ui.Column(c).Grow(1).MinHeight(0).FillWidth().Margin(0, 0, theme.RailMargin, 0).Children(func() {
		col := ui.Column(c).Grow(1).MinHeight(0).FillWidth().MaxWidth(theme.ReaderMaxWidth).AlignSelf(ui.Center)
		col.Children(func() {
			if f.view == nil { // the page's web view could not be made: back still leaves
				ui.Column(c).Grow(1)
				return
			}
			view := kit.WebView(c, f.view).Grow(1).FillWidth()
			if !painted { // the web view is a flat grey until its page paints: leave it clear till then
				view.Opacity(0)
			}
			if b := view.Bounds(); b.W > 0 {
				ww, wh := c.Size()
				g := GlowPlace{X: int(b.X), Y: int(b.Y), W: int(ww), H: int(wh)}
				f.mu.Lock()
				f.origin = b
				send := painted && g != f.glow // once the page listens, and again as the window or the view moves
				if send {
					f.glow = g
				}
				f.mu.Unlock()
				if send {
					a.plat.ComposeGlow(f.view, g)
				}
			}
			if bar.W > 0 && field.W > 0 {
				o := view.Bounds()
				kit.ToastBarRect(c, ui.Rect{X: o.X + bar.X, Y: o.Y + bar.Y, W: bar.W, H: bar.H},
					ui.Rect{X: o.X + field.X, Y: o.Y + field.Y, W: field.W, H: field.H})
			}
		})
	})
}
