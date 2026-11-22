package theme

import (
	"slices"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	p "github.com/Phygital-Brain/phygital-mail/internal/palette"
	"github.com/egoist/mygo/ui"
)

func TestThemeTokens(t *testing.T) {
	l := Light()
	for name, c := range map[string]struct {
		got  ui.Color
		want p.OKLCH
	}{
		"Background": {l.Background, p.White}, "PrimaryText": {l.PrimaryText, p.White},
		"Success":   {l.Success, p.Green600},
		"SuccessBg": {l.SuccessBg, p.Green50}, "SuccessBorder": {l.SuccessBorder, p.Green200}, "SuccessText": {l.SuccessText, p.Green700},
		"DangerBorder": {l.DangerBorder, p.Red200}, "DangerText": {l.DangerText, p.Red700},
		"WarningBg": {l.WarningBg, p.Amber50}, "WarningBorder": {l.WarningBorder, p.Amber300},
		"WarningText": {l.WarningText, p.Amber800}, "Danger": {l.Danger, p.Red600},
		"DangerBg": {l.DangerBg, p.Red50}, "InsBg": {l.InsBg, p.Green100}, "InsText": {l.InsText, p.Green800},
		"DelBg": {l.DelBg, p.Red50}, "DelText": {l.DelText, p.Red700},
	} {
		if c.got != c.want.Color() {
			t.Errorf("Light().%s = %v, want %v", name, c.got, c.want.Color())
		}
	}
	d := Dark()
	if !d.Dark || l.Dark {
		t.Errorf("Dark %v / %v", d.Dark, l.Dark)
	}
	// Aurora (design/SPEC.md): the colours of the two appearances.
	hex := ui.Hex
	for _, c := range []struct {
		name      string
		got, want ui.Color
	}{
		{"dark Text", d.Foreground, hex("#E4EEF7")}, {"light Text", l.Foreground, hex("#141824")},
		{"dark Muted", d.Muted, hex("#9BA7BB")}, {"light Muted", l.Muted, hex("#5C657C")},
		{"dark Faint", d.Faint, hex("#7C889C")}, {"light Faint", l.Faint, hex("#68718A")},
		{"dark Line", d.Line, hex("#E4EEF7").Alpha(0.07)}, {"light Line", l.Line, hex("#141824").Alpha(0.07)},
		{"dark Hover", d.Hover, hex("#E4EEF7").Alpha(0.05)}, {"light Hover", l.Hover, hex("#2D7CFF").Alpha(0.06)},
		{"dark Selected", d.Selected, hex("#2D7CFF").Alpha(0.14)}, {"light Selected", l.Selected, hex("#2D7CFF").Alpha(0.10)},
		{"dark Field", d.Field, ui.RGBA(255, 255, 255, 0.05)}, {"light Field", l.Field, ui.RGBA(20, 24, 36, 0.04)},
		{"dark Accent", d.Accent, hex("#2D7CFF")}, {"light Accent", l.Accent, hex("#2D7CFF")},
		{"Primary is the accent", d.Primary, hex("#2D7CFF")}, {"Unread is the accent", l.Unread, hex("#2D7CFF")},
		{"dark Base", d.Base, hex("#0B0D12")}, {"light Base", l.Base, hex("#EEF2FB")},
		{"dark GlowA", d.GlowA, hex("#2A3F86")}, {"dark GlowB", d.GlowB, hex("#4A2F80")},
		{"light GlowA", l.GlowA, hex("#BCD6FF")}, {"light GlowB", l.GlowB, hex("#F0C9EE")},
		{"dark Window glass", d.WindowGlass, ui.RGBA(16, 19, 28, 0.86)}, {"light Window glass", l.WindowGlass, ui.RGBA(255, 255, 255, 0.82)},
	} {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if ControlRadius != 14 || RailRadius != 22 || RailWidth != 72 {
		t.Errorf("Aurora sizes: control %d, rail %d wide %d", ControlRadius, RailRadius, RailWidth)
	}

	st := core.Settings{Theme: "system", Density: "compact", FontSize: 14, BodyFontSize: 15}
	if FromSettings(st, false).Dark || !FromSettings(st, true).Dark {
		t.Error("system theme does not follow the system")
	}
	if FromSettings(core.Settings{}, false).Dark || !FromSettings(core.Settings{}, true).Dark {
		t.Error("empty initial theme does not follow the system")
	}
	st.Theme = "dark"
	if !FromSettings(st, false).Dark {
		t.Error("dark theme is not dark")
	}
	st.Theme = "light"
	got := FromSettings(st, true)
	if got.Dark || got.FontSize != 14 || got.BodyFontSize != 15 || got.Scale != 1 {
		t.Errorf("light compact = dark %v, sizes %v/%v, scale %v", got.Dark, got.FontSize, got.BodyFontSize, got.Scale)
	}
	st.Density = "comfortable"
	if s := FromSettings(st, true).Scale; s != 1.25 {
		t.Errorf("comfortable scale = %v, want 1.25", s)
	}
}

func TestThemeApplyOf(t *testing.T) {
	want := FromSettings(core.Settings{Theme: "dark", Density: "comfortable", FontSize: 15, BodyFontSize: 16}, false)
	var got Tokens
	var th *ui.Theme
	tt := ui.NewTester(func(c *ui.Context) {
		Apply(c, want)
		got, th = Of(c), c.Theme()
	}, 200, 100)
	tt.Frame()
	if got != want {
		t.Errorf("Of = %+v, want %+v", got, want)
	}
	if th.Font != "" || th.FontSize != 15 || th.Background != want.Background || !th.Dark {
		t.Errorf("theme = font %q size %v dark %v", th.Font, th.FontSize, th.Dark)
	}
	// Without Apply, Of follows the window's appearance.
	var plain Tokens
	tt = ui.NewTester(func(c *ui.Context) { plain = Of(c) }, 200, 100)
	tt.SetDark(true)
	tt.Frame()
	if !plain.Dark {
		t.Error("Of without Apply ignores the dark window")
	}
}

// TestSystemFonts: the native UI uses the system's fonts, as the web pages do.
func TestSystemFonts(t *testing.T) {
	var font string
	ui.NewTester(func(c *ui.Context) { Apply(c, Light()); font = c.Theme().Font }, 10, 10)
	if font != "" {
		t.Errorf("Theme.Font = %q, want the system's (\"\")", font)
	}
	if Mono != "monospace" {
		t.Errorf("Mono = %q", Mono)
	}
}

func TestSpaceFollowsDensity(t *testing.T) {
	for density, want := range map[string]float32{"compact": 32, "comfortable": 40} {
		var got float32
		tok := FromSettings(core.Settings{Theme: "light", Density: density, FontSize: 14, BodyFontSize: 14}, false)
		ui.NewTester(func(c *ui.Context) {
			Apply(c, tok)
			got = c.Theme().Space(8)
		}, 200, 100).Frame()
		if got != want {
			t.Errorf("%s: Space(8) = %v, want %v", density, got, want)
		}
	}
}

func TestRadiusAndTextScale(t *testing.T) {
	tok := FromSettings(core.Settings{Theme: "light", Density: "comfortable", FontSize: 15, BodyFontSize: 16}, false)
	// Tailwind v4's rounded-xs … rounded-4xl, whatever the density
	if r := tok.Radius; [8]float32{r.Xs, r.Sm, r.Md, r.Lg, r.Xl, r.X2l, r.X3l, r.X4l} != [8]float32{2, 4, 6, 8, 12, 16, 24, 32} {
		t.Errorf("Radius = %+v", r)
	}
	if x := tok.Text; [5]float32{x.Xs, x.Sm, x.Base, x.Xl, x.X3l} != [5]float32{13, 15, 17, 21, 31} {
		t.Errorf("Text = %+v", x)
	}
	if Light().Text.Sm != 14 {
		t.Errorf("Light().Text.Sm = %v, want 14", Light().Text.Sm)
	}
	var th *ui.Theme
	ui.NewTester(func(c *ui.Context) { Apply(c, tok); th = c.Theme() }, 200, 100).Frame()
	if th.Radius != 8 || th.FontSize != 15 {
		t.Errorf("theme radius %v, font size %v; want 8, 15", th.Radius, th.FontSize)
	}
}

func TestMotionTokens(t *testing.T) {
	if MotionFast != 120*time.Millisecond || MotionBase != 200*time.Millisecond {
		t.Fatal("motion tokens")
	}
}

// TestShadowsAsTailwind: the shadows are Tailwind v4's, as shadcn uses them.
func TestShadowsAsTailwind(t *testing.T) {
	for name, tc := range map[string]struct{ got, want Elevation }{
		"xs": {ShadowXs, Elevation{{1, 2, 0, 0.05}}},
		"sm": {ShadowSm, Elevation{{1, 3, 0, 0.1}, {1, 2, -1, 0.1}}},
		"md": {ShadowMd, Elevation{{4, 6, -1, 0.1}, {2, 4, -2, 0.1}}},
		"lg": {ShadowLg, Elevation{{10, 15, -3, 0.1}, {4, 6, -4, 0.1}}},
		"xl": {ShadowXl, Elevation{{20, 25, -5, 0.1}, {8, 10, -6, 0.1}}},
	} {
		if !slices.Equal(tc.got, tc.want) {
			t.Errorf("shadow-%s = %v, want %v", name, tc.got, tc.want)
		}
	}
	// 0 0 0 1px #0000000a, 0 2px 8px 0 #0000000a, 0 4px 80px 8px #00000006
	if want := (Elevation{{0, 0, 1, 10.0 / 255}, {2, 8, 0, 10.0 / 255}, {4, 80, 8, 6.0 / 255}}); !slices.Equal(ShadowFloat, want) {
		t.Errorf("ShadowFloat = %v, want %v", ShadowFloat, want)
	}
	if d := Dark(); d.FloatInset != p.White.Color().Alpha(0.2) {
		t.Errorf("dark FloatInset %v", d.FloatInset)
	}
}

// TestTextNeverUnderMin: at the smallest font-size setting the scale's
// smallest step stays at MinText.
func TestTextNeverUnderMin(t *testing.T) {
	if sm := FromSettings(core.Settings{FontSize: 13}, false).Text.Xs; sm != MinText {
		t.Errorf("Sm at 13 = %v, want %v", sm, float32(MinText))
	}
}

func TestTextScaleMatchesTokens(t *testing.T) {
	tok := Light()
	x := tok.Text
	if got := [5]float32{x.Xs, x.Sm, x.Base, x.Xl, x.X3l}; got != [5]float32{12, 14, 16, 20, 30} {
		t.Errorf("Text at 14 = %+v", x)
	}
	if got := mygoTheme(tok).FontSize; got != 14 {
		t.Errorf("mygo FontSize = %v, want 14", got)
	}
}

func TestHighlightToken(t *testing.T) {
	l, d := Light(), Dark()
	if l.Highlight != p.Yellow200.Color() || l.HighlightText != p.Neutral950.Color() || l.Highlight != (ui.Color{R: 0xff, G: 0xf0, B: 0x85, A: 255}) {
		t.Errorf("light highlight = %v on %v", l.Highlight, l.HighlightText)
	}
	if d.Highlight != p.Yellow900.Color() || d.HighlightText != p.Yellow100.Color() {
		t.Errorf("dark highlight = %v on %v", d.Highlight, d.HighlightText)
	}
}

// TestDarkStatus: the dark status tints are Tailwind's -950 fill, -800 edge, -300 text.
func TestDarkStatus(t *testing.T) {
	d := Dark()
	for name, ok := range map[string]bool{
		"success": d.SuccessBg == p.Green950.Color() && d.SuccessBorder == p.Green800.Color() && d.SuccessText == p.Green300.Color(),
		"warning": d.WarningBg == p.Amber950.Color() && d.WarningBorder == p.Amber800.Color() && d.WarningText == p.Amber300.Color(),
		"danger":  d.DangerBg == p.Red950.Color() && d.DangerBorder == p.Red800.Color() && d.DangerText == p.Red300.Color(),
		"ins/del": d.InsBg == p.Green950.Color() && d.InsText == p.Green300.Color() && d.DelBg == p.Red950.Color() && d.DelText == p.Red300.Color(),
	} {
		if !ok {
			t.Errorf("dark %s tokens wrong", name)
		}
	}
}

// TestLineUI: Apply gives every text the interface's line, a text in an
// overlay too. A CJK line is at least as high: on Linux the fallback CJK
// font's own line (22 at 14 px) is taller than LineUI's 20.3.
func TestLineUI(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		Apply(c, Light())
		ui.Column(c).Children(func() {
			ui.Text(c, "Latin only")
			ui.Text(c, "中文一行")
		})
		ui.DialogBase(c, &open, func(backdrop, panel ui.Element) { ui.Text(c, "In a dialog") })
	}, 400, 300)
	tt.Frame()
	want := float32(14 * LineUI)
	for _, s := range []string{"Latin only", "In a dialog"} {
		if r, ok := tt.Find(s); !ok || r.H < want-0.1 || r.H > want+0.1 {
			t.Errorf("%q is %v high, want %v", s, r.H, want)
		}
	}
	if r, ok := tt.Find("中文一行"); !ok || r.H < want-0.1 {
		t.Errorf("%q is %v high, want at least %v", "中文一行", r.H, want)
	}
}

// TestLabelColors: each label color is a Tailwind step set, -100/-200/-700 in
// the light and -950/-800/-300 in the dark; gray is neutral with Primary's dot.
func TestLabelColors(t *testing.T) {
	lc := func(dot ui.Color, fill, edge, text p.OKLCH) LabelColor {
		return LabelColor{Dot: dot, Fill: fill.Color(), Edge: edge.Color(), Text: text.Color()}
	}
	l, d := Light(), Dark()
	for i, n := range LabelNames {
		if l.Labels[i] == (LabelColor{}) || d.Labels[i] == (LabelColor{}) {
			t.Errorf("label color %s unset", n)
		}
	}
	for name, c := range map[string]struct{ got, want LabelColor }{
		"light red":     {l.Label("red"), lc(p.Red500.Color(), p.Red100, p.Red200, p.Red700)},
		"dark red":      {d.Label("red"), lc(p.Red500.Color(), p.Red950, p.Red800, p.Red300)},
		"light gray":    {l.Label("gray"), lc(l.Primary, p.Neutral100, p.Neutral200, p.Neutral700)},
		"dark gray":     {d.Label("gray"), lc(d.Primary, p.Neutral800, p.Neutral700, p.Neutral300)},
		"light pink":    {l.Label("pink"), lc(p.Pink500.Color(), p.Pink100, p.Pink200, p.Pink700)},
		"light teal":    {l.Label("teal"), lc(p.Teal500.Color(), p.Teal100, p.Teal200, p.Teal700)},
		"dark sky":      {d.Label("sky"), lc(p.Sky500.Color(), p.Sky950, p.Sky800, p.Sky300)},
		"light cyan":    {l.Label("cyan"), lc(p.Cyan500.Color(), p.Cyan100, p.Cyan200, p.Cyan700)},
		"dark indigo":   {d.Label("indigo"), lc(p.Indigo500.Color(), p.Indigo950, p.Indigo800, p.Indigo300)},
		"light emerald": {l.Label("emerald"), lc(p.Emerald500.Color(), p.Emerald100, p.Emerald200, p.Emerald700)},
		"dark fuchsia":  {d.Label("fuchsia"), lc(p.Fuchsia500.Color(), p.Fuchsia950, p.Fuchsia800, p.Fuchsia300)},
	} {
		if c.got != c.want {
			t.Errorf("%s = %+v, want %+v", name, c.got, c.want)
		}
	}
}
