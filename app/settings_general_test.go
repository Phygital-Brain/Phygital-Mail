package app

import (
	"context"
	"math"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// TestThemeThumbLabel: the theme name is always shown under its thumbnail.
func TestThemeThumbLabel(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("general")
	h.see("Dark")
	r, ok := h.tt.Find("Dark")
	if !ok {
		t.Fatal("no dark thumbnail")
	}
	if math.Abs(float64(r.W-76)) > 0.01 || math.Abs(float64(r.H-48)) > 0.01 { // float layout: the card's title line is fractional
		t.Errorf("thumbnail %vx%v, want 76x48", r.W, r.H)
	}
}

// TestThemeThumbsDark: each thumbnail is drawn in its own theme's tokens, whatever the app theme is.
func TestThemeThumbsDark(t *testing.T) {
	h, _ := withAccount(t)
	st := h.app.settings
	st.Theme = "dark"
	h.app.changeSettings(st)
	h.openSettings("general")
	for label, tok := range map[string]theme.Tokens{"Light": theme.Light(), "Dark": theme.Dark()} {
		r, ok := h.tt.Find(label)
		if !ok {
			t.Fatalf("no %s thumbnail", label)
		}
		// the rail, under the sidebar's top margin, shows the window colour
		got, want := h.tt.Image().RGBAAt(int(r.X)+4, int(r.Y+r.H)-6), tok.Window.SRGB()
		if d := max(diff(got.R, want.R), diff(got.G, want.G), diff(got.B, want.B)); d > 8 {
			t.Errorf("%s: rail pixel %v, want %v", label, got, want)
		}
	}
	// "system" is the light window on its left half, the dark one on its right.
	r, ok := h.tt.Find("System")
	if !ok {
		t.Fatal("no system thumbnail")
	}
	for _, px := range []struct {
		x    float32
		want ui.Color
	}{{r.X + 4, theme.Light().Window}, {r.X + r.W - 4, theme.Dark().Background}} {
		got, want := h.tt.Image().RGBAAt(int(px.x), int(r.Y+r.H)-6), px.want.SRGB()
		if d := max(diff(got.R, want.R), diff(got.G, want.G), diff(got.B, want.B)); d > 8 {
			t.Errorf("system at x %v: pixel %v, want %v", px.x-r.X, got, want)
		}
	}
}

// TestThemeThumbsFit: at font 16 the thumbnails stay inside the row and clear of the label.
func TestThemeThumbsFit(t *testing.T) {
	h, _ := withAccount(t)
	st := h.app.settings
	st.FontSize = 16
	h.app.changeSettings(st)
	h.openSettings("general")
	lab, ok1 := h.tt.Find(i18n.T("settings.theme"))
	first, ok2 := h.tt.Find("System")
	last, ok3 := h.tt.Find("Dark")
	if !ok1 || !ok2 || !ok3 {
		t.Fatal("theme row not found")
	}
	if lab.X+lab.W > first.X {
		t.Errorf("label right %v past thumbnails %v", lab.X+lab.W, first.X)
	}
	if gap := last.X - (first.X + 2*(first.W+theme.ThemeTileGap)); gap != 0 {
		t.Errorf("tiles are not %v apart", theme.ThemeTileGap)
	}
	if last.X+last.W > 1280 {
		t.Errorf("thumbnails overflow: %v", last.X+last.W)
	}
}

func TestSettingsGeneralCopy(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("general")
	for _, s := range []string{"Theme", "Follows system appearance when set to System", "Starts Phygital Mail in the background after login"} {
		h.see(s)
	}
	if _, ok := h.tt.Find("Summaries, translations and Assistant's answers use this language"); ok {
		t.Fatal("Reading language is on General; it belongs to the AI features page")
	}
	h.openSettings("features")
	h.see("Summaries, translations and Assistant's answers use this language")
	h.see("Offer a few short replies to mail you receive")
}

// TestThemeThumbFocusTip: Tab focus shows the tooltip too.
func TestThemeThumbFocusTip(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("general")
	for i := 0; i < 40; i++ {
		h.tt.Key(0, ui.KeyTab)
		h.tt.Frame()
		n := 0
		for _, x := range h.tt.Texts() {
			if x == "System" {
				n++
			}
		}
		if n >= 2 {
			return
		}
	}
	t.Fatal("no tooltip after tabbing to the thumbnails")
}

// The languages are offered in the order of their tags.
func TestLanguagesByTag(t *testing.T) {
	if !slices.IsSortedFunc(languages, func(a, b struct{ tag, name string }) int { return strings.Compare(a.tag, b.tag) }) {
		t.Fatalf("languages out of tag order: %v", languages)
	}
}

// TestSettingsProxyMode: Network proxy offers both modes, says where the system
// proxy comes from, saves the chosen mode, and a search for Proxy or proxy finds it.
func TestSettingsProxyMode(t *testing.T) {
	for _, v := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
		t.Setenv(v, "")
	}
	h, _ := withAccount(t)
	p := h.openSettings("general")
	h.resize(1280, 2000) // the group sits at the page's end; ClickAt needs it in the window
	h.see("Network proxy")
	h.see("Uses the proxy in the system’s network settings")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:7890")
	h.tt.Frame()
	h.see("Uses the proxy in the HTTPS_PROXY and HTTP_PROXY environment variables")
	// the select shows Follow system, which a theme tile shows first: click it by
	// place, at the row's middle and the tiles' right edge, where controls end
	lab, _ := h.tt.Find("Proxy")
	src, _ := h.tt.Find("Uses the proxy in the HTTPS_PROXY and HTTP_PROXY environment variables")
	dark, _ := h.tt.Find("Dark")
	h.tt.ClickAt(dark.X+dark.W-8, (lab.Y+src.Y+src.H)/2)
	h.drain()
	h.tt.Frame()
	h.click("No proxy")
	h.until("proxy mode off", func() bool { return h.app.settings.ProxyMode == "off" })
	st, err := h.env.Svc.GetSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.ProxyMode != "off" {
		t.Errorf("stored ProxyMode %q, want off", st.ProxyMode)
	}
	if h.tt.HasText("Uses the proxy in the") {
		t.Error("the system proxy's source shows with No proxy")
	}

	// Custom: its address shows, and saves once it is usable
	pick := func(mode string) {
		lab, _ := h.tt.Find("Proxy")
		h.tt.ClickAt(dark.X+dark.W-8, lab.Y+lab.H/2)
		h.drain()
		h.tt.Frame()
		h.click(mode)
	}
	if h.tt.HasText("Proxy address") {
		t.Error("the custom fields show with No proxy")
	}
	pick("Custom")
	h.see("Proxy address")
	h.see("Supports SOCKS5 and HTTP")
	h.fillRow("Proxy address", "socks5://127.0.0.1:70000")
	h.see("The proxy address is invalid")
	if h.app.settings.ProxyMode != "off" {
		t.Errorf("an invalid address saved mode %q", h.app.settings.ProxyMode)
	}
	h.fillRow("Proxy address", "socks5://alice:x@127.0.0.1:7890")
	h.see("The proxy address is invalid") // credentials go in their own fields
	h.fillRow("Proxy address", "SOCKS5://127.0.0.1:7890/")
	h.until("custom proxy saved", func() bool {
		return h.app.settings.ProxyMode == "custom" && h.app.settings.ProxyURL == "socks5://127.0.0.1:7890"
	})
	if h.tt.HasText("The proxy address is invalid") {
		t.Error("the address error stays once it is valid")
	}
	// the values outlast another mode
	pick("No proxy")
	h.until("proxy mode off again", func() bool { return h.app.settings.ProxyMode == "off" })
	if h.tt.HasText("Proxy address") {
		t.Error("the custom fields show with No proxy")
	}
	pick("Custom")
	h.until("custom again", func() bool { return h.app.settings.ProxyMode == "custom" })
	st, err = h.env.Svc.GetSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.ProxyMode != "custom" || st.ProxyURL != "socks5://127.0.0.1:7890" {
		t.Errorf("stored %q %q, want custom socks5://127.0.0.1:7890", st.ProxyMode, st.ProxyURL)
	}
	// Bypass proxy for: comma-separated, saved as entries
	h.see("Bypass proxy for")
	h.fillRow("Bypass proxy for", "*.corp.example, 10.0.0.0/8 mail.lan")
	h.until("bypass saved", func() bool {
		return slices.Equal(h.app.settings.ProxyBypass, []string{"*.corp.example", "10.0.0.0/8", "mail.lan"})
	})
	pick("No proxy")
	h.until("proxy mode off once more", func() bool { return h.app.settings.ProxyMode == "off" })
	if h.tt.HasText("Bypass proxy for") {
		t.Error("the bypass field shows with No proxy")
	}
	pick("Custom")
	h.until("custom for the credentials", func() bool { return h.app.settings.ProxyMode == "custom" })

	// the username and password save; the password goes to the keychain and never shows back
	proxyUser := func() string {
		if u := h.env.Svc.Proxy(&url.URL{Scheme: "https", Host: "example.com:993"}); u != nil && u.User != nil {
			return u.User.String()
		}
		return ""
	}
	h.fillRow("Username", "alice")
	h.fillRow("Password", "pr0xy-pass")
	t.Cleanup(func() { // what the page saved, should the wait below time out
		if t.Failed() {
			t.Logf("settings user %q set %v; proxy user %q; draft pass %q sent %q", h.app.settings.ProxyUser, h.app.settings.ProxyPasswordSet, proxyUser(), p.proxy.pass, p.proxy.sent)
		}
	})
	h.until("credentials saved", func() bool {
		return proxyUser() == "alice:pr0xy-pass" && h.app.settings.ProxyPasswordSet && h.app.settings.ProxyPassword == ""
	})
	if h.app.settings.ProxyUser != "alice" || h.app.settings.ProxyPassword != "" {
		t.Errorf("settings %q %q, want alice and no password", h.app.settings.ProxyUser, h.app.settings.ProxyPassword)
	}
	p.proxy = proxyDraft{} // the page as shown afresh
	h.tt.Frame()
	if p.proxy.pass != "" || !h.app.settings.ProxyPasswordSet {
		t.Errorf("the password field shows %q, kept %v; want empty, kept", p.proxy.pass, h.app.settings.ProxyPasswordSet)
	}
	// a saved password, shown only as the placeholder, clears with Clear
	h.click("Clear")
	h.until("saved password cleared", func() bool { return proxyUser() == "alice" && !h.app.settings.ProxyPasswordSet })
	if h.tt.HasText("Clear") {
		t.Error("Clear shows with no password saved")
	}
	// erasing what was typed removes it
	h.fillRow("Password", "x")
	h.until("replaced", func() bool { return proxyUser() == "alice:x" })
	h.tt.Command("selectAll")
	h.tt.Key(0, ui.KeyBackspace)
	h.until("password removed", func() bool { return proxyUser() == "alice" })
	for _, q := range []string{"Proxy", "proxy"} {
		if m := p.matching(q); !slices.Contains(m.apps, "general") {
			t.Errorf("%s: %+v, want general", q, m)
		}
	}
}
