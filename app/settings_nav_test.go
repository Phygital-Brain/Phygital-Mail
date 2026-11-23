package app

import (
	"slices"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/egoist/mygo/ui"
)

// pageDescs is what each page's heading says under its title.
var pageDescs = map[string]string{
	"general": "settings.general.sub", "signatures": "settings.signatures.sub", "labels": "settings.labels.sub", "rules": "settings.rules.sub",
	"models": "settings.models.desc", "features": "settings.ai.sub", "skills": "settings.skills.sub", "mcp": "settings.mcp.sub", "plugins": "settings.plugins.sub", "clients": "settings.clients.sub",
	"masking": "settings.privacy.sub", "security": "settings.security.sub", "images": "settings.remote_images.sub", "blocked": "settings.blocked.sub", "labs": "settings.labs.sub",
}

// Every page's key, the old routes included, opens a page of the sidebar and
// shows its heading.
func TestSettingsRoutesLand(t *testing.T) {
	h, _ := withAccount(t)
	shows := func(sec string) {
		t.Helper()
		if sec == "about" {
			h.see(i18n.Tf("settings.about.version", Version))
		} else {
			h.see(i18n.T(pageDescs[sec]))
		}
	}
	if len(pageDescs)+1 != len(appSections) {
		t.Fatalf("%d pages, %d with a heading to check", len(appSections), len(pageDescs))
	}
	for _, sec := range appSections {
		p := h.openSettings(sec)
		if got, _ := p.section(); got != sec {
			t.Errorf("%s opened %q", sec, got)
		}
		if _, name := p.Title(); name != pageName(sec) {
			t.Errorf("%s: title %q, want %q", sec, name, pageName(sec))
		}
		shows(sec)
	}
	for old, first := range map[string]string{"models": "models", "extensions": "skills", "privacy": "masking"} {
		h.openSettings("about") // another page first: the old route is a new one
		p := h.openSettings(old)
		if got, _ := p.section(); got != first {
			t.Errorf("old route %q opened %q, want %q", old, got, first)
		}
		shows(first)
	}
}

// The pages are grouped and ordered as the design has them, one row each.
func TestSettingsSidebarGroups(t *testing.T) {
	h, _ := withAccount(t)
	h.resize(1440, 1600)
	h.openSettings("about")
	want := []string{"Accounts", "App", "General", "Signatures", "Labels", "Rules", "Intelligence & extensions", "Models", "AI features", "Skills", "MCP", "Plugins", "AI apps", "Privacy & security", "Privacy masking", "Sender Security", "Remote images", "Blocked Senders", "Beta", "About"}
	texts := h.tt.Texts()
	at := 0
	for _, w := range want {
		i := slices.Index(texts[at:], w)
		if i < 0 {
			t.Fatalf("%q is missing or out of order in %q", w, texts)
		}
		at += i + 1
	}
	if len(appSections) != len(want)-4 { // the accounts' and the three groups' titles are not pages
		t.Errorf("%d pages in settingsNav, %d in the sidebar", len(appSections), len(want)-4)
	}
}

// Add account is a + in the accounts' title; it opens the add-account sheet.
func TestSettingsAddAccountButton(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("general")
	if h.app.addAccount != nil {
		t.Fatal("the add-account sheet is open before the click")
	}
	h.click(i18n.T("settings.add_account"))
	h.until("the sheet", func() bool { return h.app.addAccount != nil })
}

// Subpages name themselves and their page, for the title bar's breadcrumb; the
// pages of the sidebar have none.
func TestSettingsBreadcrumb(t *testing.T) {
	h, acc := withAccount(t)
	crumb := func(p *settingsPage, parent, current string) {
		t.Helper()
		h.tt.Frame()
		gotParent, gotCurrent, ok := p.Breadcrumb()
		if !ok || gotParent != parent || gotCurrent != current {
			t.Errorf("breadcrumb %q, %q, %v; want %q, %q", gotParent, gotCurrent, ok, parent, current)
		}
	}
	for _, sec := range []string{"general", "signatures", "rules", "plugins", "masking", accountRoute(acc.ID)} {
		if _, _, ok := h.openSettings(sec).Breadcrumb(); ok {
			t.Errorf("%s has a breadcrumb", sec)
		}
	}
	up := func(p *settingsPage, want string) {
		t.Helper()
		p.BreadcrumbUp()
		h.drain()
		h.tt.Frame()
		if got, _ := p.section(); got != want {
			t.Errorf("up opened %q, want %q", got, want)
		}
		if _, _, ok := p.Breadcrumb(); ok {
			t.Error("up stays in the subpage")
		}
	}
	p := h.openSettings("masklog")
	crumb(p, "Privacy masking", "Masking log")
	up(p, "masking")

	sig := h.openSignature(acc.ID, "Work")
	crumb(p, "Signatures", sig.Name)
	up(p, "signatures")

	h.openSettings("rules")
	h.click(i18n.T("settings.rules.new"))
	h.until("the editor", func() bool { return p.rules.editing })
	crumb(p, "Rules", "New rule")
	up(p, "rules")
}

// The plugin directory is the Plugins subpage.
func TestSettingsBreadcrumbPluginDirectory(t *testing.T) {
	h, _, _ := registryHarness(t)
	p := h.openSettings("plugins")
	h.click("Browse the plugin directory")
	h.seeExactly("Plugin directory")
	h.tt.Frame()
	if parent, current, ok := p.Breadcrumb(); !ok || parent != "Plugins" || current != "Plugin directory" {
		t.Errorf("breadcrumb %q, %q, %v", parent, current, ok)
	}
	p.BreadcrumbUp()
	h.tt.Frame()
	if _, _, ok := p.Breadcrumb(); ok || p.ext.onDirectory {
		t.Error("up stays in the plugin directory")
	}
	h.see("Browse the plugin directory")
}

// Typing a search narrows the sidebar to the pages that match, the pages
// that were tabs of the AI and Privacy & security pages among them, and Enter opens the
// first.
func TestSettingsSearchFindsFormerTabs(t *testing.T) {
	h, _ := withAccount(t)
	p := h.openSettings("general")
	for q, page := range map[string]string{"Local API": "clients", "Block": "blocked", "Remote images": "images", "Sender Security": "security", "Masking": "masking", "MCP": "mcp", "Skill": "skills", "sandbox": "plugins", "Translate with": "features", "Judge": "models"} {
		if m := p.matching(q); !slices.Contains(m.apps, page) {
			t.Errorf("%s: %+v, want %s", q, m, page)
		}
	}
	m := p.matching("Local API")
	if m.accounts || len(m.apps) == 0 || m.apps[0] != "clients" {
		t.Fatalf("Local API: %+v", m)
	}
	h.click("Search settings")
	h.tt.Type("Local API")
	h.tt.Frame()
	if h.tt.HasText("Beta") {
		t.Errorf("the sidebar lists a page that does not match: %q", h.tt.Texts())
	}
	h.tt.Key(0, ui.KeyEnter)
	h.drain()
	if h.app.route.Settings != "clients" {
		t.Fatalf("Enter opened %q, want clients", h.app.route.Settings)
	}
	h.see("Allow external apps and scripts")
}
