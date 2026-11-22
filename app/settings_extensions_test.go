package app

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/core/events"
	"github.com/Phygital-Brain/phygital-mail/core/plugins"
	"github.com/Phygital-Brain/phygital-mail/core/skills"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/icons"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
)

func TestMain(m *testing.M) {
	coretest.ServeMCPIfChild()
	coretest.ServeNativeIfChild()
	kit.BackdropBlur = false // slow on the Tester's CPU renderer; kit's own test covers it
	os.Exit(m.Run())
}

func (h *harness) plugin(name string) (core.PluginInfo, bool) {
	h.t.Helper()
	list, err := h.env.Svc.ListPlugins(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	for _, p := range list {
		if p.Name == name {
			return p, true
		}
	}
	return core.PluginInfo{}, false
}

func (h *harness) pluginConfig(name string) map[string]core.ConfigValue {
	h.t.Helper()
	vals, err := h.env.Svc.GetPluginConfig(context.Background(), name)
	if err != nil {
		h.t.Fatal(err)
	}
	out := map[string]core.ConfigValue{}
	for _, v := range vals {
		out[v.Key] = v
	}
	return out
}

func TestSkillsChangedRefreshesSettings(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("skills")
	e := h.app.pages[PageSettings].(*settingsPage).ext
	h.until("initial skills", func() bool { return len(e.skills) > 0 })
	writeSkill(t, h.env, "meeting-notes")
	h.app.onEvent(events.Event{Type: events.SkillsChanged})
	h.advance(refreshEvery)
	h.see("Meeting Notes")
	h.see("Brief the email")
	if !viewUnchanged([]events.Event{{Type: events.SkillsChanged}}) {
		t.Fatal("a skill change must not invalidate mail views")
	}
}

// skillRefreshApp runs real reads and writes, with their UI callbacks under
// the test's control and no background event subscription.
func skillRefreshApp(t *testing.T) (*App, *extView, func() func()) {
	t.Helper()
	env := coretest.New(t, coretest.WithoutAutoSync())
	posted := make(chan func(), 32)
	a := New(Deps{Svc: env.Svc, Post: func(f func()) { posted <- f }, Clock: newFakeClock()})
	t.Cleanup(a.cancel)
	a.route = Route{Page: PageSettings, Settings: "skills"}
	e := a.pages[PageSettings].(*settingsPage).ext
	var err error
	e.skills, err = env.Svc.ListSkills(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return a, e, func() func() {
		t.Helper()
		select {
		case f := <-posted:
			return f
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for the UI callback")
			return nil
		}
	}
}

func TestSkillsChangedOnlyRefreshesSkills(t *testing.T) {
	for name, page := range map[string]Page{"settings": PageSettings, "mail": PageMail} {
		t.Run(name, func(t *testing.T) {
			a, e, next := skillRefreshApp(t)
			a.route.Page, a.route.ThreadID = page, 1
			a.onEvent(events.Event{Type: events.SkillsChanged})
			a.clock.(*fakeClock).advance(refreshEvery)
			next()() // the coalesced refresh
			if a.loads.Gen() != 0 || a.mail.list.Gen() != 0 || e.list.Gen() != 0 || a.mail.reader.read.Gen() != 0 {
				t.Fatalf("skill event reloaded unrelated data: shell=%d mail=%d extensions=%d reader=%d", a.loads.Gen(), a.mail.list.Gen(), e.list.Gen(), a.mail.reader.read.Gen())
			}
		})
	}
}

func TestSkillWriteOnlyRefreshesSkills(t *testing.T) {
	a, e, next := skillRefreshApp(t)
	e.write("skills", func(ctx context.Context) error { return a.svc.SetSkillEnabled(ctx, "summarize", false) }, nil)
	for slices.ContainsFunc(e.skills, func(s core.SkillInfo) bool { return s.Name == "summarize" && s.Enabled }) {
		next()()
	}
	if e.list.Gen() != 0 {
		t.Fatal("a skill write reloaded plugins, registry and MCP servers")
	}
}

func TestSkillReadKeepsOptimisticToggle(t *testing.T) {
	a, e, next := skillRefreshApp(t)
	a.page().refresh([]events.Event{{Type: events.SkillsChanged}})
	stale := next() // read finished before the click; its result has not applied
	i := slices.IndexFunc(e.skills, func(s core.SkillInfo) bool { return s.Name == "summarize" })
	e.skills[i].Enabled = false
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	e.write("skills", func(ctx context.Context) error {
		select {
		case <-release:
		case <-ctx.Done():
		}
		return nil
	}, nil)
	stale()
	if e.skills[i].Enabled {
		t.Fatal("a pre-click ListSkills result replaced the optimistic toggle")
	}
}

func TestSkillReadsShareVersion(t *testing.T) {
	for _, fullFirst := range []bool{true, false} {
		name := "full_then_skills"
		if !fullFirst {
			name = "skills_then_full"
		}
		t.Run(name, func(t *testing.T) {
			a, e, next := skillRefreshApp(t)
			read := func(full bool) []func() {
				if full {
					e.load()
					return []func(){next(), next()}
				}
				a.page().refresh([]events.Event{{Type: events.SkillsChanged}})
				return []func(){next()}
			}
			stale := read(fullFirst)
			if err := a.svc.SetSkillEnabled(context.Background(), "summarize", false); err != nil {
				t.Fatal(err)
			}
			for _, apply := range read(!fullFirst) {
				apply()
			}
			for _, apply := range stale {
				apply()
			}
			if slices.ContainsFunc(e.skills, func(s core.SkillInfo) bool { return s.Name == "summarize" && s.Enabled }) {
				t.Fatal("an older full or skill-only read replaced the new skill state")
			}
			if len(e.plugins) == 0 {
				t.Fatal("the skill-only read invalidated the unrelated plugin read")
			}
		})
	}
}

func TestSkillWritesWaitForAllToggles(t *testing.T) {
	a, e, next := skillRefreshApp(t)
	for i := range e.skills {
		if e.skills[i].Name == "summarize" || e.skills[i].Name == "translate" {
			e.skills[i].Enabled = false
		}
	}
	e.write("skills", func(ctx context.Context) error { return a.svc.SetSkillEnabled(ctx, "summarize", false) }, nil)
	release := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})
	e.write("skills", func(ctx context.Context) error {
		select {
		case <-release:
		case <-ctx.Done():
			return ctx.Err()
		}
		return a.svc.SetSkillEnabled(ctx, "translate", false)
	}, nil)
	next()() // first write completes; the second is still blocked
	if len(a.writes.chains["skills"]) != 1 {
		t.Fatal("the second toggle was not queued")
	}
	a.page().refresh([]events.Event{{Type: events.SkillsChanged}})
	e.load() // an unrelated plugin refresh while the second toggle waits
	next()()
	if len(e.plugins) == 0 {
		t.Fatal("the plugin refresh did not complete while skill writes were pending")
	}
	if slices.ContainsFunc(e.skills, func(s core.SkillInfo) bool {
		return (s.Name == "summarize" || s.Name == "translate") && s.Enabled
	}) {
		t.Fatal("a refresh replaced a toggle while another skill write was pending")
	}
	e.skills = nil // the final write must reconcile the list after the queue empties
	close(release)
	for len(e.skills) == 0 {
		next()()
	}
	if slices.ContainsFunc(e.skills, func(s core.SkillInfo) bool {
		return (s.Name == "summarize" || s.Name == "translate") && s.Enabled
	}) {
		t.Fatal("the settled list did not include both saved toggles")
	}
}

func TestSkillsChangedWithMailEventsRefreshesMail(t *testing.T) {
	a, _, _ := skillRefreshApp(t)
	a.route = Route{Page: PageMail, ThreadID: 1}
	a.refresh([]events.Event{{Type: events.SkillsChanged}, {Type: events.MessagesChanged}})
	if a.loads.Gen() != 1 || a.mail.list.Gen() != 1 || a.mail.reader.read.Gen() != 1 {
		t.Fatalf("mixed events skipped mail refresh: shell=%d mail=%d reader=%d", a.loads.Gen(), a.mail.list.Gen(), a.mail.reader.read.Gen())
	}
}

// TestSkillIconsAreDrawn: every icon a skill may name is one the skills page can draw.
func TestSkillIconsAreDrawn(t *testing.T) {
	for _, name := range skills.IconNames() {
		if icons.Get(name) == nil {
			t.Errorf("no icon %q", name)
		}
	}
}

// TestExtensionRowIconsExist: the icons the plugin, MCP and add-plugin rows draw are in the set (Get panics on others).
func TestExtensionRowIconsExist(t *testing.T) {
	for _, name := range []string{"cpu", "puzzle", "globe", "folder", "chevron-down", "chevron-right"} {
		if icons.Get(name) == nil {
			t.Errorf("no icon %q", name)
		}
	}
}

func TestSkillToggle(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("skills")
	h.see("Summarize")
	h.see("Built-in")
	h.click("Enable Summarize")
	h.until("summarize off", func() bool {
		list, err := h.env.Svc.ListSkills(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range list {
			if s.Name == "summarize" {
				return !s.Enabled
			}
		}
		return false
	})
}

func TestPluginInstallGrantConfigure(t *testing.T) {
	h, _ := withAccount(t)
	h.plat.dir = coretest.PluginFixture(t, "config-demo")
	p := h.openSettings("plugins")
	h.click("Choose folder")
	h.called("OpenDirectory")
	h.until("installed", func() bool { _, ok := h.plugin("config-demo"); return ok })
	h.see("Pending approval")
	h.see("套餐")
	pending := p.ext.cfgs["config-demo"]
	h.click("Allow and enable")
	// The grant has landed in the interface, not only in the Service: it
	// reads the form again, which would close a menu opened before it.
	h.until("enabled", func() bool {
		info, _ := h.plugin("config-demo")
		return info.Enabled && !info.NeedsGrant && p.ext.cfgs["config-demo"] != pending && h.tt.HasText("Uninstall plugin")
	})

	// endpoint shows only on the Pro plan.
	h.see("套餐")
	if h.tt.HasText("自定义地址") {
		t.Fatal("endpoint shows on the free plan")
	}
	h.click("Free")
	h.click("Pro")
	h.see("自定义地址")
	h.fill("自定义地址", "https://pro.example")

	// A short secret fails under its field; nothing is saved.
	h.fill("API Key", "short")
	h.click("Save")
	h.until("the field error", func() bool { f := p.ext.cfgs["config-demo"]; return f != nil && f.vals["apiKey"].err != "" })
	if h.pluginConfig("config-demo")["endpoint"].Set {
		t.Fatal("saved despite the error")
	}

	h.fill("API Key", "supersecret1")
	h.click("Save")
	h.until("saved", func() bool {
		c := h.pluginConfig("config-demo")
		return c["endpoint"].Set && c["apiKey"].Set
	})
	c := h.pluginConfig("config-demo")
	var ep, plan string
	_ = json.Unmarshal(c["endpoint"].Value, &ep)
	_ = json.Unmarshal(c["plan"].Value, &plan)
	if ep != "https://pro.example" || plan != "pro" {
		t.Fatalf("config %+v", c)
	}
	h.until("the secret field clears", func() bool {
		f := p.ext.cfgs["config-demo"]
		return f != nil && f.vals["apiKey"].s == "" && f.vals["apiKey"].set
	})
	if h.tt.HasText("supersecret1") {
		t.Fatal("the secret shows")
	}

	h.click("Pro")
	h.click("Free")
	h.until("endpoint hides", func() bool { return !h.tt.HasText("自定义地址") })
}

func TestPluginFolderInstallLoading(t *testing.T) {
	h, _ := withAccount(t)
	h.plat.dir = coretest.PluginFixture(t, "config-demo")
	h.openSettings("plugins")
	release := h.block("plugins")
	h.click("Choose folder")
	h.see("Installing…")
	release()
	h.until("installed without progress", func() bool {
		_, ok := h.plugin("config-demo")
		return ok && !h.tt.HasText("Installing…")
	})
}

func TestPluginDetailNoSend(t *testing.T) {
	h := newHarness(t, func(e *coretest.Env) {
		e.AddAccount(t, "alice@example.com")
		e.InstallPlugin(t, "config-demo")
	})
	h.until("initial load", func() bool { return h.app.loaded })
	h.openSettings("plugins")
	h.see("config-demo")
	h.click("config-demo")
	h.see("No plugin can send mail.")
	h.see("Asks for no permissions")
	h.click("Uninstall plugin")
	h.see("Uninstall config-demo?")
	h.click("Uninstall")
	h.until("uninstalled", func() bool { _, ok := h.plugin("config-demo"); return !ok })
}

func TestMCPAddAndTrust(t *testing.T) {
	h, _ := withAccount(t)
	cmd, _, env := coretest.MCPCommand(t)
	p := h.aiTab(aiMCP)
	h.click("Add server")
	h.fill("Name", "lookup-server")
	h.fill("Command", cmd)
	for k, v := range env {
		h.fill("Environment variables", k+"="+v)
	}
	h.click("Save")
	h.see("lookup-server")
	h.see(i18n.T("settings.ext.mcp.grant.help")) // a server awaiting its grant says so beside the grant
	h.see(cmd)                                   // and what the grant will start
	h.click("Approve and enable")
	h.see("lookup")
	h.see("Declares read-only (for reference only)")
	h.click("Trust as a read-only tool")
	h.until("trusted", func() bool {
		list, err := h.env.Svc.ListMCPServers(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return len(list) == 1 && len(list[0].Tools) == 1 && list[0].Tools[0].Trusted
	})

	// Editing shows the keys, never the values.
	h.click("Edit")
	h.until("the edit form", func() bool { return p.ext.mform != nil })
	for k, v := range env {
		if p.ext.mform.env != k+"=" || h.tt.HasText(v) {
			t.Fatalf("env field %q", p.ext.mform.env)
		}
	}
}

func TestPluginConfigEditDuringSave(t *testing.T) {
	h := newHarness(t, func(e *coretest.Env) {
		e.AddAccount(t, "alice@example.com")
		e.InstallPlugin(t, "config-demo")
	})
	h.until("initial load", func() bool { return h.app.loaded })
	p := h.openSettings("plugins")
	h.see("config-demo")
	h.click("config-demo") // an installed plugin opens on a click
	h.click("Free")
	h.click("Pro")
	h.fill("自定义地址", "a.example")
	release := h.block("plugins")
	h.click("Save")
	h.fill("自定义地址", " b.example ")
	release()
	stored := func() string {
		var s string
		_ = json.Unmarshal(h.pluginConfig("config-demo")["endpoint"].Value, &s)
		return s
	}
	h.until("saved", func() bool { return stored() == "a.example" })
	h.until("the later edit stays", func() bool {
		f := p.ext.cfgs["config-demo"]
		return f != nil && !f.busy && f.vals["endpoint"].s == " b.example " && f.vals["endpoint"].orig == "a.example"
	})
	h.click("Save")
	h.until("saved verbatim", func() bool { return stored() == " b.example " })
}

func TestValuesVerbatim(t *testing.T) {
	fields := []plugins.ConfigField{{Key: "t", Type: "text"}, {Key: "s", Type: "secret"}, {Key: "n", Type: "number"}}
	f := &pluginForm{vals: map[string]*cfgVal{"t": {s: " a "}, "s": {s: " secret12 "}, "n": {s: " 3 "}}}
	got := f.values(fields)
	if string(got["t"]) != `" a "` || string(got["s"]) != `" secret12 "` || string(got["n"]) != "3" {
		t.Fatalf("values %q", got)
	}
	if kv := keyValues(" K = v \nX=y"); kv["K"] != " v " || kv["X"] != "y" {
		t.Fatalf("key values %q", kv)
	}
}

func TestMCPEditDuringSave(t *testing.T) {
	h, _ := withAccount(t)
	cmd, _, _ := coretest.MCPCommand(t)
	p := h.aiTab(aiMCP)
	h.click("Add server")
	h.fill("Name", "one")
	h.fill("Command", cmd)
	release := h.block("mcp")
	h.click("Save")
	h.fill("Name", "two")
	release()
	h.until("added", func() bool {
		list, err := h.env.Svc.ListMCPServers(context.Background())
		return err == nil && len(list) == 1 && list[0].Name == "one"
	})
	h.until("the form stays with the edit", func() bool {
		f := p.ext.mform
		return f != nil && !f.busy && f.id != 0 && f.name == "two"
	})
}

// pendingHarness has config-demo installed but not approved.
func pendingHarness(t *testing.T) *harness {
	h, _ := withAccount(t)
	if _, err := h.env.Svc.InstallPlugin(context.Background(), coretest.PluginFixture(t, "config-demo")); err != nil {
		t.Fatal(err)
	}
	return h
}

func TestPluginRowSwitch(t *testing.T) {
	h := newHarness(t, func(e *coretest.Env) {
		e.AddAccount(t, "alice@example.com")
		e.InstallPlugin(t, "config-demo")
	})
	h.until("initial load", func() bool { return h.app.loaded })
	p := h.openSettings("plugins")
	h.see("config-demo") // the plugins tab shows first, each plugin one closed row
	if h.tt.HasText("Permissions it asks for") || h.tt.HasText("Uninstall plugin") {
		t.Fatal("an installed plugin opens by default")
	}
	h.click("config-demo")
	h.see("Uninstall plugin")
	h.click("config-demo")
	h.until("closed", func() bool { return !h.tt.HasText("Uninstall plugin") })
	h.click("Enable config-demo")
	// The next click must use the refreshed switch, not just the persisted value.
	h.until("off in service and view", func() bool {
		stored, _ := h.plugin("config-demo")
		return !stored.Enabled && len(h.app.writes.chains["plugins"]) == 0 &&
			slices.ContainsFunc(p.ext.plugins, func(p core.PluginInfo) bool {
				return p.Name == "config-demo" && !p.Enabled
			})
	})
	h.click("Enable config-demo")
	h.until("on", func() bool { p, _ := h.plugin("config-demo"); return p.Enabled })
}

func TestPendingPluginExcludedLine(t *testing.T) {
	got := pluginExcluded(plugins.Permissions{Mail: []string{"read"}})
	if got != "changing mail, network access, calling the language model, sending mail (no plugin can send)" {
		t.Fatalf("excluded %q", got)
	}
	got = pluginExcluded(plugins.Permissions{Mail: []string{"read", "write"}, LLM: true})
	if got != "network access, sending mail (no plugin can send)" {
		t.Fatalf("excluded %q", got)
	}
	h := pendingHarness(t)
	h.openSettings("plugins")
	h.see("config-demo")
	h.see("Pending approval")
	h.see("Permissions it asks for")
	h.see("Excludes")
	if h.tt.HasText("Save") || h.tt.HasText("Uninstall plugin") {
		t.Fatal("a pending plugin shows save or uninstall")
	}
}

// Allow and enable saves what the pending plugin's form holds, then enables it.
func TestPendingAllowSavesConfig(t *testing.T) {
	h := pendingHarness(t)
	h.openSettings("plugins")
	h.fill("API Key", "supersecret1")
	h.click("Allow and enable")
	h.until("enabled with its key", func() bool {
		p, _ := h.plugin("config-demo")
		return p.Enabled && !p.NeedsGrant && h.pluginConfig("config-demo")["apiKey"].Set
	})
}

// Allow and enable is one chained write: the form is busy meanwhile; a config error
// shows on its field only (no toast) and clears on the retry.
func TestPendingAllowBusyAndFieldError(t *testing.T) {
	h := pendingHarness(t)
	p := h.openSettings("plugins")
	h.until("the form", func() bool { return p.ext.cfgs["config-demo"] != nil })
	f := p.ext.cfgs["config-demo"]
	f.vals["plan"].s = "gold"
	release := h.block("plugins")
	h.click("Allow and enable")
	if !f.busy {
		t.Fatal("not busy while it writes")
	}
	release()
	h.until("the error on its field", func() bool { return !f.busy && f.vals["plan"].err != "" })
	msg := f.vals["plan"].err
	for range 3 {
		h.tt.Frame()
		h.drain()
	}
	if n := len(slices.DeleteFunc(h.tt.Texts(), func(s string) bool { return s != msg })); n != 1 {
		t.Fatalf("the error shows %d times, want once (no toast): %q", n, msg)
	}
	f.vals["plan"].s = "pro"
	h.click("Allow and enable")
	if f.vals["plan"].err != "" {
		t.Fatal("the old error stays during the retry")
	}
	h.until("enabled", func() bool { p, _ := h.plugin("config-demo"); return p.Enabled })
}

// A plugin row shows the manifest's description under the name, on one
// line however long (the whole text in its tooltip).
func TestPluginRowDescription(t *testing.T) {
	h, _ := withAccount(t)
	long := strings.TrimSpace(strings.Repeat("Demo plugin ", 80))
	shotInstall(t, h, "desc-demo", `{"name":"desc-demo","version":"0.1.0","description":{"default":"`+long+`","zh-CN":"演示插件"},"main":"index.ts"}`,
		`export default function (_ctx: any) {}`, true)
	h.openSettings("plugins")
	h.see("desc-demo")
	h.see("Demo plugin")
	desc, ok := h.tt.Find(long)
	sm := theme.Light().Text.Xs
	if line := sm * theme.LineUI; !ok || desc.H > line*1.5 {
		t.Fatalf("the description is %v high, a line %v: not one line", desc.H, line)
	}
}

func TestPendingNotNowCollapses(t *testing.T) {
	h := pendingHarness(t)
	h.openSettings("plugins")
	h.see("config-demo")
	h.see("Allow and enable")
	h.click("Not now")
	h.until("collapsed", func() bool { return !h.tt.HasText("Allow and enable") })
	if p, _ := h.plugin("config-demo"); !p.NeedsGrant || p.Enabled {
		t.Fatalf("core changed: %+v", p)
	}
	h.see("Pending approval")
}

// Two pending plugins each keep their own form, read once, across frames.
func TestPendingPluginsKeepOwnForms(t *testing.T) {
	h, _ := withAccount(t)
	src := coretest.PluginFixture(t, "config-demo")
	if _, err := h.env.Svc.InstallPlugin(context.Background(), src); err != nil {
		t.Fatal(err)
	}
	src2 := coretest.PluginFixture(t, "config-demo")
	m, err := os.ReadFile(src2 + "/plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	m = bytes.Replace(m, []byte(`"config-demo"`), []byte(`"config-two"`), 1)
	if err := os.WriteFile(src2+"/plugin.json", m, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := h.env.Svc.InstallPlugin(context.Background(), src2); err != nil {
		t.Fatal(err)
	}
	p := h.openSettings("plugins")
	h.see("config-two")
	h.until("both forms", func() bool { return p.ext.cfgs["config-demo"] != nil && p.ext.cfgs["config-two"] != nil })
	a, b := p.ext.cfgs["config-demo"], p.ext.cfgs["config-two"]
	a.vals["apiKey"].s, b.vals["apiKey"].s = "aaa", "bbb"
	for range 5 {
		h.tt.Frame()
		h.drain()
	}
	if p.ext.cfgs["config-demo"] != a || p.ext.cfgs["config-two"] != b || a.vals["apiKey"].s != "aaa" || b.vals["apiKey"].s != "bbb" {
		t.Fatal("a form was re-read or lost its values")
	}
	if len(p.ext.cfgBusy) != 0 {
		t.Fatal("a read is still in flight")
	}
}

// A native plugin awaiting consent shows its risk, not permissions it cannot be held to.
func TestNativePluginRiskAndGrant(t *testing.T) {
	h, _ := withAccount(t)
	h.plat.dir = coretest.NativePluginFixture(t, "dlx", "0.1.0", nil, nil)
	h.openSettings("plugins")
	h.click("Choose folder")
	h.called("OpenDirectory")
	h.until("installed", func() bool { _, ok := h.plugin("dlx"); return ok })
	h.until("the Native kind", func() bool {
		return slices.ContainsFunc(h.tt.Texts(), func(s string) bool { return strings.HasPrefix(s, "Native · ") })
	}) // its line: the page's subtitle mentions native plugins
	h.see("Pending approval")
	h.see("Runs with all of Phygital Mail's permissions")
	h.see("is not in Phygital Mail's reviewed plugin directory")
	h.see("SHA-256")
	if h.tt.HasText("Excludes") || h.tt.HasText("Permissions it asks for") || h.tt.HasText("Allow and enable") {
		t.Fatal("a native plugin shows script permissions")
	}
	h.click("Enable anyway")
	h.until("enabled", func() bool { info, _ := h.plugin("dlx"); return info.Enabled && !info.NeedsGrant })
	h.see("You allowed this file")
}

func TestScriptPluginCardUnchanged(t *testing.T) {
	h := pendingHarness(t)
	h.openSettings("plugins")
	h.see("Permissions it asks for")
	h.see("Excludes")
	h.see("Allow and enable")
	if _, pill := h.tt.Find("Native"); pill || h.tt.HasText("Enable anyway") {
		t.Fatal("a script plugin shows the native card")
	}
}

// loginFixture is a native plugin with the login capability, enabled and listed.
func loginFixture(t *testing.T, h *harness, extra map[string]any) *settingsPage {
	t.Helper()
	h.plat.dir = coretest.NativePluginFixture(t, "signin", "0.1.0", map[string]any{"name": "signin", "version": "0.1.0", "abi": 1,
		"capabilities": []string{"login"}}, extra)
	path := filepath.Join(h.plat.dir, "plugin.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m["capabilities"] = []string{"login"}
	b, _ = json.Marshal(m)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	p := h.openSettings("plugins")
	h.click("Choose folder")
	h.until("installed", func() bool { _, ok := h.plugin("signin"); return ok })
	h.click("Enable anyway")
	// In the view, not just stored. The install leaves the row open.
	h.until("enabled", func() bool {
		return slices.ContainsFunc(p.ext.plugins, func(p core.PluginInfo) bool { return p.Name == "signin" && p.Enabled && !p.NeedsGrant })
	})
	return p
}

func TestPluginSignIn(t *testing.T) {
	h, _ := withAccount(t)
	p := loginFixture(t, h, map[string]any{
		"login": map[string]any{
			"login.status": map[string]any{"signedIn": false, "notice": map[string]any{"default": "This may break the terms", "zh-Hans": "这可能违反条款"}},
			"login.start":  map[string]any{"flow": "f1"},
		},
		"loginPoll": []any{
			map[string]any{"state": "open", "url": "https://accounts.example.com/auth"},
			map[string]any{"state": "open", "url": "https://accounts.example.com/auth"},
			map[string]any{"state": "done", "account": "a@example.com"},
		},
	})
	h.until("the sign-in button", func() bool { return h.tt.HasText("Sign in") })
	h.click("Sign in")
	h.see("This may break the terms") // nothing starts before the notice is read
	if slices.ContainsFunc(h.plat.Calls(), func(c string) bool { return strings.HasPrefix(c, "OpenURL") }) {
		t.Fatal("the page opened before the user agreed")
	}
	h.click("Sign in anyway")
	h.until("the page's host", func() bool { return h.tt.HasText("accounts.example.com") })
	if slices.ContainsFunc(h.plat.Calls(), func(c string) bool { return strings.HasPrefix(c, "OpenURL") }) {
		t.Fatal("the page opened before the user saw its host")
	}
	h.click("Open")
	h.called("OpenURL https://accounts.example.com/auth")
	// The plugin is asked again only as the clock moves, so its "done" (the
	// third answer) cannot come before the click, however slow this test runs.
	h.until("the flow's end", func() bool {
		h.clock.advance(time.Second)
		return p.ext.loginFlow == ""
	})
	n := 0
	for _, c := range h.plat.Calls() {
		if c == "OpenURL https://accounts.example.com/auth" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("the page opened %d times", n)
	}
}

func TestPluginSignedInShowsAccountAndSignsOut(t *testing.T) {
	h, _ := withAccount(t)
	loginFixture(t, h, map[string]any{"login": map[string]any{"login.status": map[string]any{"signedIn": true, "account": "a@example.com"}}})
	h.until("the account", func() bool { return h.tt.HasText("Signed in as a@example.com") })
	if _, button := h.tt.Find("Sign in"); button {
		t.Fatal("no sign-in while signed in")
	}
	h.click("Sign out")
	h.until("the write", func() bool { return len(h.app.writes.chains["plugins"]) == 0 })
}

func TestSameConsentCoversTheKind(t *testing.T) {
	shown := core.RegistryEntry{Version: "1.0.0", Script: true}
	if !sameConsent(shown, core.PluginInfo{Version: "1.0.0"}) {
		t.Fatal("the release the dialog showed")
	}
	if sameConsent(shown, core.PluginInfo{Version: "1.0.0", Native: true}) {
		t.Fatal("a native release of the same version must ask again: the user approved a script's permissions")
	}
}

func TestPluginSignInPageRefused(t *testing.T) {
	h, _ := withAccount(t)
	p := loginFixture(t, h, map[string]any{
		"login":     map[string]any{"login.status": map[string]any{"signedIn": false}, "login.start": map[string]any{"flow": "f1"}},
		"loginPoll": []any{map[string]any{"state": "open", "url": "https://elsewhere.example.net/auth"}},
	})
	h.until("the sign-in button", func() bool { return h.tt.HasText("Sign in") })
	h.click("Sign in")
	h.click("Sign in anyway")
	h.until("the page's host", func() bool { return h.tt.HasText("elsewhere.example.net") })
	h.click("Cancel")
	h.until("the flow's end", func() bool { return p.ext.loginFlow == "" })
	if slices.ContainsFunc(h.plat.Calls(), func(c string) bool { return strings.HasPrefix(c, "OpenURL") }) {
		t.Fatal("a refused page opened")
	}
}

// mcpTarget is what a grant lets Phygital Mail reach: an HTTP server's host, or
// the command a stdio one starts.
func TestMCPTarget(t *testing.T) {
	for _, c := range []struct {
		s    core.MCPServer
		want string
	}{
		{core.MCPServer{Transport: "http", URL: "https://mcp.linear.app/sse"}, "mcp.linear.app"},
		{core.MCPServer{Transport: "stdio", Command: "npx", Args: []string{"-y", "server"}}, "npx -y server"},
	} {
		if got := mcpTarget(c.s); got != c.want {
			t.Errorf("mcpTarget(%+v) = %q, want %q", c.s, got, c.want)
		}
	}
}
