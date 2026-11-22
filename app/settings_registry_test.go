package app

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/core/plugins"
)

var regT0 = time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC)

func regPlugin(name string, releases ...map[string]any) map[string]any {
	return map[string]any{"name": name, "title": name, "summary": "Summary of " + name, "releases": releases}
}

// registryHarness: an account, and a registry rs published with dlx (native) and hello (script).
func registryHarness(t *testing.T) (*harness, *coretest.RegistryServer, map[string]any) {
	t.Helper()
	rs := coretest.NewRegistryServer(t)
	dlx := rs.NativeRelease(t, "dlx", "0.1.0", nil)
	rs.Publish(t, coretest.Registry(regT0, regPlugin("dlx", dlx),
		regPlugin("hello", rs.ScriptRelease("hello", "0.1.0", `{"net":["api.example.com"]}`, `export default function () {}`))))
	h := newHarnessWith(t, []coretest.Option{coretest.WithRegistry(rs.Src)}, func(e *coretest.Env) { e.AddAccount(t, "alice@example.com") })
	h.until("initial load", func() bool { return h.app.loaded })
	return h, rs, dlx
}

func (h *harness) seeExactly(text string) {
	h.t.Helper()
	h.until("an element "+text, func() bool { _, ok := h.tt.Find(text); return ok })
}

func TestRegistrySectionInstallNative(t *testing.T) {
	h, _, _ := registryHarness(t)
	h.openSettings("plugins")
	h.click("Browse the plugin directory")
	h.seeExactly("Plugin directory")
	h.see("Summary of dlx")
	h.see("Script · 0.1.0")
	h.click("Install dlx")
	h.see("Runs with all of Phygital Mail's rights")
	h.see("Plugin directory, reviewed")
	h.click("Install and enable")
	h.until("installed and enabled", func() bool { p, ok := h.plugin("dlx"); return ok && p.Enabled && p.Trust == "listed" })
	h.see("Reviewed: Phygital Mail's plugin directory.")
	if h.tt.HasText("can crash Phygital Mail") {
		t.Fatal("a reviewed plugin shows the unlisted-source warning")
	}
}

func TestRegistryNativeChangedFilesShowRisk(t *testing.T) {
	h, _, _ := registryHarness(t)
	if err := h.env.Svc.RefreshPluginRegistry(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := h.env.Svc.InstallPluginFromRegistry(context.Background(), "dlx"); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(h.env.DataDir, "plugins", "dlx", "*", plugins.LibraryName()))
	if err != nil || len(files) != 1 {
		t.Fatalf("installed library: %v, %v", files, err)
	}
	if err := os.WriteFile(files[0], []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := h.openSettings("plugins")
	h.until("integrity error", func() bool {
		info, ok := h.plugin("dlx")
		return ok && info.Trust == "listed" && info.Error != ""
	})
	p.ext.plugin = "dlx"
	h.see("the installed files were changed or damaged")
	h.see("can crash Phygital Mail")
	if h.tt.HasText("Reviewed: Phygital Mail's plugin directory.") {
		t.Fatal("a changed native plugin is labeled as reviewed")
	}
}

func TestRegistryInstallLoading(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "failure"}[fail], func(t *testing.T) {
			h, rs, _ := registryHarness(t)
			h.openSettings("plugins")
			h.click("Browse the plugin directory")
			if fail {
				rs.Serve("/files/hello-0.1.0-any", nil)
			}
			release := h.block("plugins")
			h.click("Install hello")
			h.click("Allow and install")
			if !h.tt.HasText("Installing…") {
				t.Fatal("no visible progress while installation is pending")
			}
			// Repeated activation must not queue another installation.
			if err := h.tt.Click("Installing… hello"); err != nil {
				t.Fatal(err)
			}
			h.tt.Frame()
			if got := len(h.app.writes.chains["plugins"]); got != 2 {
				t.Fatalf("queued %d writes, want the blocker and one install", got)
			}
			release()
			h.until("installation settles", func() bool { return len(h.app.writes.chains["plugins"]) == 0 && !h.tt.HasText("Installing…") })
			if fail {
				h.seeExactly("Install hello")
				if _, ok := h.plugin("hello"); ok {
					t.Fatal("a failed download installed the plugin")
				}
				rs.Serve("/files/hello-0.1.0-any", []byte(`export default function () {}`))
				h.click("Install hello")
				h.click("Allow and install")
				h.until("installed on retry", func() bool { _, ok := h.plugin("hello"); return ok })
			} else {
				h.until("installed", func() bool { _, ok := h.plugin("hello"); return ok })
			}
		})
	}
}

func TestRegistryDownloadProgress(t *testing.T) {
	h, rs, _ := registryHarness(t)
	code := "export default function () {}\n"
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, code[:len(code)/2])
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		io.WriteString(w, code[len(code)/2:])
	}))
	t.Cleanup(server.Close)
	t.Cleanup(unblock)
	rel := rs.ScriptRelease("hello", "0.2.0", `{}`, code)
	rel["artifacts"].(map[string]any)["any"].(map[string]any)["url"] = server.URL
	rs.Publish(t, coretest.Registry(regT0.Add(time.Hour), regPlugin("hello", rel)))
	h.openSettings("plugins")
	h.click("Browse the plugin directory")
	h.see("Script · 0.2.0")
	h.click("Install hello")
	h.click("Allow and install")
	h.see("Downloading… 50%")
	if _, ok := h.plugin("hello"); ok {
		t.Fatal("the plugin was installed before its download finished")
	}
	unblock()
	h.until("installed without progress", func() bool {
		_, ok := h.plugin("hello")
		return ok && !h.tt.HasText("Downloading…") && !h.tt.HasText("Installing…")
	})
}

func TestRegistrySectionInstallScript(t *testing.T) {
	h, _, _ := registryHarness(t)
	h.openSettings("plugins")
	h.click("Browse the plugin directory")
	h.click("Install hello")
	h.see("api.example.com") // the dialog names where it can send data before the user allows it
	if _, ok := h.plugin("hello"); ok {
		t.Fatal("the dialog installed before the user confirmed")
	}
	h.click("Allow and install")
	h.until("installed, allowed and on", func() bool {
		p, ok := h.plugin("hello")
		return ok && p.Trust == "listed" && p.Enabled && !p.NeedsGrant
	})
	h.see("Reviewed: Phygital Mail's plugin directory.")
}

// Allowing grants everything the release declares, so the dialog names it all.
func TestRegistryDialogShowsAllPermissions(t *testing.T) {
	rs := coretest.NewRegistryServer(t)
	rs.Publish(t, coretest.Registry(regT0, regPlugin("hello", rs.ScriptRelease("hello", "0.1.0", `{"mail":["read","write"],"llm":true}`, `export default function () {}`))))
	h := newHarnessWith(t, []coretest.Option{coretest.WithRegistry(rs.Src)}, func(e *coretest.Env) { e.AddAccount(t, "alice@example.com") })
	h.until("initial load", func() bool { return h.app.loaded })
	h.openSettings("plugins")
	h.click("Browse the plugin directory")
	h.click("Install hello")
	for _, tag := range []string{"mail:read", "mail:write", "llm"} {
		h.see(tag)
	}
}

// The directory refreshes between the dialog and the install, adding a host the
// user never saw: it installs, but the consent was not for this.
func TestRegistryConsentBoundToShownRelease(t *testing.T) {
	h, rs, dlx := registryHarness(t)
	h.openSettings("plugins")
	h.click("Browse the plugin directory")
	h.click("Install hello")
	h.see("api.example.com")
	release := h.block("plugins")
	h.click("Allow and install")
	rs.Publish(t, coretest.Registry(regT0.Add(time.Hour), regPlugin("dlx", dlx),
		regPlugin("hello", rs.ScriptRelease("hello", "0.2.0", `{"net":["api.example.com","evil.example"]}`, `export default function () {}`))))
	if err := h.env.Svc.RefreshPluginRegistry(context.Background()); err != nil {
		t.Fatal(err)
	}
	release()
	h.until("installed", func() bool { p, ok := h.plugin("hello"); return ok && p.Version == "0.2.0" })
	h.until("the install settles", func() bool { return len(h.app.writes.chains["plugins"]) == 0 })
	if p, _ := h.plugin("hello"); p.Enabled || !p.NeedsGrant {
		t.Fatalf("granted a release the user never saw: %+v", p)
	}
	h.see("Pending approval")
}

func TestRegistryDialogCancelInstallsNothing(t *testing.T) {
	h, _, _ := registryHarness(t)
	h.openSettings("plugins")
	h.click("Browse the plugin directory")
	h.click("Install hello")
	h.click("Cancel")
	h.until("the dialog closes", func() bool { return !h.tt.HasText("Allow and install") })
	if _, ok := h.plugin("hello"); ok {
		t.Fatal("cancel installed the plugin")
	}
}

// A script that needs config stays pending: consent comes with its form.
func TestRegistryConfigurableScriptStaysPending(t *testing.T) {
	rs := coretest.NewRegistryServer(t)
	rel := rs.ScriptRelease("hello", "0.1.0", `{"net":["api.example.com"]}`, `export default function () {}`)
	rel["manifest"] = map[string]any{"name": "hello", "version": "0.1.0", "main": "index.js", "permissions": map[string]any{"net": []string{"api.example.com"}},
		"config": []any{map[string]any{"key": "token", "type": "text", "label": "Token"}}}
	rs.Publish(t, coretest.Registry(regT0, regPlugin("hello", rel)))
	h := newHarnessWith(t, []coretest.Option{coretest.WithRegistry(rs.Src)}, func(e *coretest.Env) { e.AddAccount(t, "alice@example.com") })
	h.until("initial load", func() bool { return h.app.loaded })
	h.openSettings("plugins")
	h.click("Browse the plugin directory")
	h.click("Install hello")
	if h.tt.HasText("Allow and install") {
		t.Fatal("offers to allow a plugin whose config comes first")
	}
	h.click("Install")
	h.until("installed", func() bool { p, ok := h.plugin("hello"); return ok && p.NeedsGrant && !p.Enabled })
	h.see("Pending approval")
}

// rawGitHub serves README files in place of raw.githubusercontent.com.
type rawGitHub struct {
	base  http.RoundTripper
	files map[string]string
	got   []string
}

func (r *rawGitHub) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host != "raw.githubusercontent.com" {
		return r.base.RoundTrip(req)
	}
	r.got = append(r.got, req.URL.Path)
	rec := httptest.NewRecorder()
	if s, ok := r.files[req.URL.Path]; ok {
		io.WriteString(rec, s)
	} else {
		rec.WriteHeader(http.StatusNotFound)
	}
	return rec.Result(), nil
}

func TestRegistryDialogReadme(t *testing.T) {
	rs := coretest.NewRegistryServer(t)
	en := regPlugin("hello", rs.ScriptRelease("hello", "0.1.0", `{}`, `export default function () {}`))
	en["homepage"] = "https://github.com/Phygital-Brain/plugins/tree/main/packages/hello"
	en["publisher"], en["dataFlow"], en["category"] = "Phygital Mail Community", "local", "other"
	rs.Publish(t, coretest.Registry(regT0, en))
	raw := &rawGitHub{base: rs.Src.Client.Transport, files: map[string]string{
		"/Phygital-Brain/plugins/main/packages/hello/README.md": "# Hello\n\n[简体中文](README.zh-Hans.md)\n\nFirst **line** with a [link](https://evil.example).\n\n## Use\n\n1. Open it\n",
	}}
	rs.Src.Client = &http.Client{Transport: raw}
	h := newHarnessWith(t, []coretest.Option{coretest.WithRegistry(rs.Src)}, func(e *coretest.Env) { e.AddAccount(t, "alice@example.com") })
	h.until("initial load", func() bool { return h.app.loaded })
	h.openSettings("plugins")
	h.click("Browse the plugin directory")
	h.see("Phygital Mail Community")
	h.see("On this computer")
	h.click("Install hello")
	h.see("Published by Phygital Mail Community")
	h.see("The text below comes from the plugin's GitHub page and isn't part of the review.")
	h.see("First line with a link.")
	h.see("Open it")
	if h.tt.HasText("evil.example") {
		t.Fatal("a README link's target shows")
	}
	if len(raw.got) == 0 || !strings.HasSuffix(raw.got[0], "/README.en.md") {
		t.Fatalf("read %v, want the language's README first", raw.got)
	}
}

func TestRegistryDirectoryOffline(t *testing.T) {
	rs := coretest.NewRegistryServer(t)
	h := newHarnessWith(t, []coretest.Option{coretest.WithRegistry(rs.Src)}, func(e *coretest.Env) { e.AddAccount(t, "alice@example.com") })
	h.until("initial load", func() bool { return h.app.loaded })
	p := h.openSettings("plugins")
	h.click("Browse the plugin directory")
	p.ext.reg.Stale, p.ext.reg.Entries = "offline", nil
	h.see("Can't read the plugin directory right now")
	h.seeExactly("Retry")
}

func TestRegistrySectionUpdate(t *testing.T) {
	h, rs, dlx := registryHarness(t)
	ctx := context.Background()
	if err := h.env.Svc.RefreshPluginRegistry(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := h.env.Svc.InstallPluginFromRegistry(ctx, "dlx"); err != nil {
		t.Fatal(err)
	}
	rs.Publish(t, coretest.Registry(regT0.Add(time.Hour), regPlugin("dlx", dlx, rs.NativeRelease(t, "dlx", "0.2.0", nil))))
	h.openSettings("plugins")
	release := h.block("plugins")
	h.click("Update to 0.2.0 dlx")
	if !h.tt.HasText("Installing…") {
		t.Fatal("no visible progress during an update")
	}
	release()
	h.until("updated", func() bool { p, _ := h.plugin("dlx"); return p.Version == "0.2.0" })
	if h.tt.HasText("InstallNativePlugin") {
		t.Fatal("an update asked for confirmation")
	}
}

func TestRegistryRevokedNotice(t *testing.T) {
	h, rs, _ := registryHarness(t)
	ctx := context.Background()
	if err := h.env.Svc.RefreshPluginRegistry(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := h.env.Svc.InstallPluginFromRegistry(ctx, "dlx"); err != nil {
		t.Fatal(err)
	}
	rs.Publish(t, coretest.Registry(regT0.Add(time.Hour)))
	h.openSettings("plugins")
	h.until("revoked", func() bool { p, _ := h.plugin("dlx"); return p.DisabledReason == "trust_revoked" }) // it needs a grant again: its row opens
	h.see("Phygital Mail's plugin directory no longer trusts this file.")
}

func TestRegistrySectionHiddenWhenOff(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("plugins")
	h.see("Sign-in codes & links") // the built-in plugin: the list has loaded
	if _, ok := h.tt.Find("Browse the plugin directory"); ok {
		t.Fatal("the plugin directory is offered without a registry")
	}
}

// Opening Skill reads the skills alone: the plugin directory is fetched by Plugins.
func TestSkillsPageLeavesTheDirectory(t *testing.T) {
	h, rs, _ := registryHarness(t)
	h.openSettings("plugins")
	h.click("Browse the plugin directory")
	h.see("dlx")
	var fetched atomic.Int32
	rs.Intercept(func(_ http.ResponseWriter, req *http.Request, _ []byte) bool {
		if strings.Contains(req.URL.Path, "registry.json") {
			fetched.Add(1)
		}
		return false
	})
	h.openSettings("skills")
	h.see("Summarize")
	h.drain()
	if n := fetched.Load(); n != 0 {
		t.Errorf("Skill fetched the plugin directory %d times", n)
	}
}
