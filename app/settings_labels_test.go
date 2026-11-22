package app

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/core/store"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/egoist/mygo/ui"
)

func (h *harness) labels() []core.Label {
	h.t.Helper()
	ls, err := h.env.Svc.ListLabels(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	return ls
}

// labelName is the name of the built-in label slug, in the language the Service seeded it in.
func (h *harness) labelName(slug string) string {
	h.t.Helper()
	for _, l := range h.labels() {
		if l.Slug == slug {
			return l.Name
		}
	}
	h.t.Fatalf("no label %s", slug)
	return ""
}

func (h *harness) labelsPage() {
	h.t.Helper()
	h.openSettings("labels")
	h.until("the labels page", func() bool { h.tt.Frame(); return h.tt.HasText("Edit “" + h.labelName("otp") + "”") })
}

// typeUnder types at the end of the field under the label text: the label is not the box.
func (h *harness) typeUnder(label, text string) {
	h.t.Helper()
	r, ok := h.tt.Find(label)
	if !ok {
		h.t.Fatalf("no field %s", label)
	}
	h.tt.ClickAt(r.X+r.W/2, r.Y+r.H+16)
	h.tt.Key(0, ui.KeyEnd)
	h.drain()
	h.typeText(text)
}

// withModel gives the account's Phygital Mail a model, so labels can be classified.
func (h *harness) withModel() {
	h.t.Helper()
	h.env.LLM(h.t)
	h.settle()
	h.waitMail("a model for labels", func() bool { return h.app.taskModels["labels"] })
}

func TestSettingsLabelsList(t *testing.T) {
	h, _ := withAccount(t)
	h.labelsPage()
	if n := h.countTexts("Built-in"); n != 7 {
		t.Errorf("%d built-in marks, want 7", n)
	}
	side, _ := h.tt.Find("Labels")
	sigs, _ := h.tt.Find("Signatures")
	rules, _ := h.tt.Find("Rules")
	if side.Y <= sigs.Y || side.Y >= rules.Y {
		t.Errorf("Labels at %v, want between Signatures at %v and Rules at %v", side.Y, sigs.Y, rules.Y)
	}
}

func TestSettingsLabelsCreate(t *testing.T) {
	h, _ := withAccount(t)
	h.labelsPage()
	h.click("New label")
	h.typeUnder("Name", "家人")
	h.pickColor("pink")
	h.click("heart-3")
	h.click("Create")
	h.until("the new label", func() bool {
		ls := h.labels()
		l := ls[len(ls)-1]
		return l.Name == "家人" && l.Color == "pink" && l.Icon == "heart-3"
	})
	h.click("New label")
	h.typeUnder("Name", h.labelName("bill"))
	h.see("A label with this name exists")
	n := len(h.labels())
	h.click("Create")
	h.drain()
	if len(h.labels()) != n {
		t.Error("a duplicate name was created")
	}
}

func TestSettingsLabelsEdit(t *testing.T) {
	h, _ := withAccount(t)
	h.labelsPage()
	h.click("Edit “" + h.labelName("otp") + "”")
	h.typeUnder("Description (optional)", ". Also email verification links")
	h.click("Save")
	h.until("the description saved", func() bool {
		l := h.labels()[0]
		return l.Slug == "otp" && strings.HasSuffix(l.Description, "Also email verification links")
	})
}

func TestSettingsLabelsDelete(t *testing.T) {
	h, _ := withAccount(t)
	h.labelsPage()
	h.click("Edit “" + h.labelName("otp") + "”")
	h.click("Delete label")
	h.see("Delete “" + h.labelName("otp") + "”?")
	h.see("It will be removed from 0 messages.")
	h.click("Delete")
	h.until("the label gone", func() bool { return h.labels()[0].Slug == "bill" })
}

func TestSettingsLabelsReorder(t *testing.T) {
	h, _ := withAccount(t)
	h.labelsPage()
	first, _ := h.tt.Find("Edit “" + h.labelName("otp") + "”")
	second, _ := h.tt.Find("Edit “" + h.labelName("bill") + "”")
	row := second.Y - first.Y
	x, y := first.X-row*4, first.Y+first.H/2 // on the row, left of its button
	h.tt.Move(x, y)
	h.tt.Press(x, y)
	h.tt.Move(x, y+row/2)
	h.tt.Move(x, y+row*2)
	h.tt.Release(x, y+row*2)
	h.drain()
	h.until("the new order", func() bool {
		ls := h.labels()
		return ls[0].Slug == "bill" && ls[1].Slug == "order" && ls[2].Slug == "otp"
	})
}

// TestSettingsLabelsReorderScrolls drags a label to the bottom of a list longer than the
// window allows: holding it at the list's edge scrolls the rest into reach.
func TestSettingsLabelsReorderScrolls(t *testing.T) {
	h, _ := withAccount(t)
	h.resize(1280, 600)
	h.labelsPage()
	first, _ := h.tt.Find("Edit “" + h.labelName("otp") + "”")
	second, _ := h.tt.Find("Edit “" + h.labelName("bill") + "”")
	row := second.Y - first.Y
	top := first.Y + first.H/2 - row/2
	x, y := first.X-row*4, first.Y+first.H/2
	h.tt.Move(x, y)
	h.tt.Press(x, y)
	h.tt.Move(x, y+row/2)
	end := top + 300 - 4 // the list's bottom edge: half the window
	h.tt.Move(x, end)
	for range 60 {
		h.advance(16 * time.Millisecond)
		h.tt.Frame()
	}
	h.tt.Release(x, end)
	h.drain()
	h.until("the label at the end", func() bool {
		ls := h.labels()
		return ls[len(ls)-1].Slug == "otp"
	})
}

func TestSettingsLabelsAutoSwitch(t *testing.T) {
	h, _ := withAccount(t)
	h.labelsPage()
	h.click("Label new mail automatically")
	h.until("auto-labeling off", func() bool { return !h.app.settings.AutoLabel })
}

func TestSettingsLabelsRescan(t *testing.T) {
	h, acc := withAccount(t)
	for _, s := range []string{"a", "b", "c", "d"} {
		h.put(acc, "INBOX", coretest.Msg("bob@example.com", acc.Email, s, s))
	}
	h.syncNow(acc)
	h.withModel()
	h.labelsPage()
	h.click("Judge all again")
	h.click("Rescan")
	h.until("the progress", func() bool { h.tt.Frame(); return h.tt.HasText("Rescanning · 0 of 4") })
	h.see("Rescan progress")
	db, err := store.Open(context.Background(), filepath.Join(h.env.DataDir, "mail.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Execute(context.Background(), "UPDATE messages SET labeled_at = unixepoch() WHERE id = (SELECT min(id) FROM messages WHERE labeled_at = 0)")
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	h.until("one done", func() bool {
		h.advance(2 * time.Second)
		h.tt.Frame()
		return h.tt.HasText("Rescanning · 1 of 4")
	})
	h.click("Stop")
	h.until("idle again", func() bool {
		n, err := h.env.Svc.PendingLabels(context.Background())
		_, idle := h.tt.Find(i18n.T("settings.labels.rescan.start"))
		return err == nil && n == 0 && idle
	})
}

func TestSettingsLabelsRescanWithAutoOff(t *testing.T) {
	h, acc := withAccount(t)
	h.put(acc, "INBOX", coretest.Msg("bob@example.com", acc.Email, "a", "a"))
	h.syncNow(acc)
	h.withModel()
	h.labelsPage()
	h.click("Label new mail automatically")
	h.until("auto-labeling off", func() bool { return !h.app.settings.AutoLabel })
	h.click("Rescan")
	h.until("a rescan starts anyway", func() bool { h.tt.Frame(); return h.tt.HasText("Rescanning · 0 of 1") })
}

func TestSettingsSearchFindsLabels(t *testing.T) {
	h, _ := withAccount(t)
	p := h.openSettings("general")
	for _, q := range []string{"Rescan", "Auto-labeling"} {
		if m := p.matching(q); len(m.apps) != 1 || m.apps[0] != "labels" || m.accounts {
			t.Errorf("%s: %+v", q, m)
		}
	}
}

func TestSettingsLabelsRescanNeedsModel(t *testing.T) {
	h, acc := withAccount(t)
	h.put(acc, "INBOX", coretest.Msg("bob@example.com", acc.Email, "a", "a"))
	h.syncNow(acc)
	h.labelsPage()
	h.see("No model can sort mail yet; add one in Model services first")
	h.click("Rescan")
	h.drain()
	h.tt.Frame()
	if h.tt.HasText("Rescanning") {
		t.Error("a rescan started with no model")
	}
}

func TestSettingsLabelsNameTooLong(t *testing.T) {
	h, _ := withAccount(t)
	h.labelsPage()
	h.click("New label")
	h.typeUnder("Name", strings.Repeat("长", 33))
	h.see("At most 32 characters")
	n := len(h.labels())
	h.click("Create")
	h.drain()
	h.tt.Frame()
	if len(h.labels()) != n || !h.tt.HasText("At most 32 characters") {
		t.Error("an over-long name was saved or the dialog closed")
	}
}

func TestSettingsLabelsDescriptionTooLong(t *testing.T) {
	h, _ := withAccount(t)
	h.labelsPage()
	h.click("New label")
	h.typeUnder("Name", "家人")
	h.typeUnder("Description (optional)", strings.Repeat("字", core.MaxLabelDescription+1))
	h.see("At most 500 characters")
	n := len(h.labels())
	h.click("Create")
	h.drain()
	if len(h.labels()) != n {
		t.Error("an over-long description was saved")
	}
}

// colorCell is the middle of the label dialog's color strip cell for color: the
// strip runs from the field's left edge (Name's) to its right (the right-aligned
// Create button's), between the color field's title and the icon field's.
func (h *harness) colorCell(color string) (x, y float32) {
	h.t.Helper()
	name, _ := h.tt.Find("Name")
	create, _ := h.tt.Find("Create")
	title, _ := h.tt.Find(i18n.T("settings.labels.color"))
	icons, _ := h.tt.Find(i18n.T("settings.labels.icon"))
	i := slices.Index(core.LabelColors, color)
	if i < 0 {
		h.t.Fatalf("no label color %s", color)
	}
	w := create.X + create.W - name.X
	return name.X + (float32(i)+0.5)*w/float32(len(core.LabelColors)), (title.Y + title.H + icons.Y) / 2
}

// pickColor clicks color in the label dialog's strip.
func (h *harness) pickColor(color string) {
	h.t.Helper()
	h.tt.ClickAt(h.colorCell(color))
	h.see("· " + i18n.T("label.color."+color))
}

// TestSettingsLabelsColorStrip: at either density a press on the color strip
// chooses the cell under it, and the field's title names the choice; dragging
// along it chooses each cell it passes, and the arrows step it.
func TestSettingsLabelsColorStrip(t *testing.T) {
	for _, density := range []string{"standard", "comfortable"} {
		t.Run(density, func(t *testing.T) {
			h, _ := withAccount(t)
			st, err := h.env.Svc.GetSettings(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			st.Density = density
			if _, err := h.env.Svc.SetSettings(context.Background(), st); err != nil {
				t.Fatal(err)
			}
			h.waitMail(density+" density", func() bool { return h.app.settings.Density == density })
			h.labelsPage()
			h.click("New label")
			h.see("Create")
			h.see("· Gray")
			for _, c := range slices.Backward(core.LabelColors) {
				h.pickColor(c)
			}

			x, y := h.colorCell("red")
			h.tt.Press(x, y)
			h.see("· Red")
			for _, c := range []string{"amber", "emerald", "fuchsia"} {
				x, _ := h.colorCell(c)
				h.tt.Move(x, y+20) // off the strip, as a hand drifts: the drag goes on
				h.see("· " + i18n.T("label.color."+c))
			}
			h.tt.Release(x, y)
			h.see("· Red")

			h.tt.Key(0, ui.KeyRight)
			h.see("· Orange")
			h.tt.Key(0, ui.KeyEnd)
			h.see("· Pink")
		})
	}
}

func TestSettingsLabelsDisplay(t *testing.T) {
	h, _ := withAccount(t)
	h.labelsPage()
	h.see("Display style")
	h.see("Icon and text")
	h.click("Icon and text")
	h.click("Icon only")
	h.until("label display changed to icon", func() bool {
		return h.app.settings.LabelDisplay == "icon"
	})
	st, err := h.env.Svc.GetSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.LabelDisplay != "icon" {
		t.Errorf("stored LabelDisplay %q, want icon", st.LabelDisplay)
	}
}
