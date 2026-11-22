package app

import (
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
)

// setLayout changes the settings the way the settings page does.
func (h *harness) setLayout(f func(*core.Settings)) {
	h.t.Helper()
	st := h.app.settings
	f(&st)
	h.post(func() { h.app.changeSettings(st) })
	h.drain()
	h.tt.Frame()
}

// headerMenu chooses item in the menu of the sidebar section headed header.
func (h *harness) headerMenu(header, item string) {
	h.t.Helper()
	h.until("the header "+header, func() bool { _, ok := h.tt.Find(header); return ok })
	if err := h.tt.RightClick(header); err != nil {
		h.t.Fatal(err)
	}
	if err := h.tt.ChooseMenuItem(item); err != nil {
		h.t.Fatal(err)
	}
	h.drain()
	h.tt.Frame()
}

func (h *harness) top(label string) float32 {
	h.t.Helper()
	h.until("an element "+label, func() bool { _, ok := h.tt.Find(label); return ok })
	r, _ := h.tt.Find(label)
	return r.Y
}

// The reading column's widest size follows Settings.ReaderWidth.
func TestReaderMaxWidth(t *testing.T) {
	h, _ := mailHarness(t, nil, "alice@example.com")
	normal := h.app.readerMaxWidth()
	if normal != theme.ReaderMaxWidth {
		t.Fatalf("default width %v", normal)
	}
	h.setLayout(func(st *core.Settings) { st.ReaderWidth = core.ReaderWidthWide })
	h.until("a wider column", func() bool { return h.app.readerMaxWidth() > normal })
	wide := h.app.readerMaxWidth()
	h.setLayout(func(st *core.Settings) { st.ReaderWidth = core.ReaderWidthFull })
	h.until("the widest column", func() bool { return h.app.readerMaxWidth() > wide })
}

// The list row and reading width choices are in Settings › General, and choosing one changes the settings.
func TestLayoutSettingsPage(t *testing.T) {
	h, _ := withAccount(t)
	p := h.openSettings("general")
	for _, key := range []string{"settings.list_order", "settings.reader_width"} {
		h.see(i18n.T(key))
	}
	p.st.ReaderWidth = core.ReaderWidthWide
	h.drain()
	h.tt.Frame()
	if got := h.app.settings.ReaderWidth; got != core.ReaderWidthWide {
		t.Fatalf("reader width %q after choosing it", got)
	}
}
