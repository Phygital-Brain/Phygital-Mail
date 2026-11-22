package app

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/core/plugins"
)

// withNativeTranslator installs, grants and (if on) enables the native fixture dlx.
func withNativeTranslator(t *testing.T, on bool) func(*coretest.Env) {
	return func(e *coretest.Env) {
		ctx := context.Background()
		if _, err := e.Svc.InstallPlugin(ctx, coretest.NativePluginFixture(t, "dlx", "0.1.0", nil, nil)); err != nil {
			t.Fatal(err)
		}
		if err := e.Svc.GrantPermission(ctx, "dlx"); err != nil {
			t.Fatal(err)
		}
		if on {
			if err := e.Svc.SetPluginEnabled(ctx, "dlx", true); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestReaderTranslatesWithPlugin(t *testing.T) {
	h, acc, _ := aiHarness(t, false, func(st *core.Settings) { st.Translator = "plugin/dlx" }, withNativeTranslator(t, true))
	m := h.deliverOne(acc, coretest.Msg("bob@example.com", acc.Email, "Hi", "the original words"))
	h.openThread(m.ThreadID)
	h.seeBody(m.ID)
	h.click("Translate")
	h.seeTranslation(m.ID, "[zh-Hans] the original words")
	h.see("Translated into Chinese · dlx")
}

func TestReaderTranslatorOff(t *testing.T) {
	h, acc, _ := aiHarness(t, false, func(st *core.Settings) { st.Translator = "plugin/dlx" }, withNativeTranslator(t, false))
	m := h.deliverOne(acc, coretest.Msg("bob@example.com", acc.Email, "Hi", "the original words"))
	h.openThread(m.ThreadID)
	h.seeBody(m.ID)
	h.click("Translate")
	h.see("The translation plugin is not running")
}

func TestTranslatorSetting(t *testing.T) {
	h := newHarness(t, func(e *coretest.Env) { e.AddAccount(t, "alice@example.com") }, withNativeTranslator(t, true))
	h.until("initial load", func() bool { return h.app.loaded })
	h.aiTab(aiFeatures)
	h.see("Translate with")
	h.click("Model (default)")
	h.click("dlx")
	h.until("saved", func() bool {
		st, err := h.env.Svc.GetSettings(context.Background())
		return err == nil && st.Translator == "plugin/dlx"
	})
	if err := h.env.Svc.SetPluginEnabled(context.Background(), "dlx", false); err != nil {
		t.Fatal(err)
	}
	h.openSettings("plugins")
	h.aiTab(aiFeatures)
	h.see("dlx (off)")
}

func TestTranslatorSettingUsesRegistryTitle(t *testing.T) {
	h, rs, dlx := registryHarness(t)
	en := regPlugin("dlx", dlx)
	en["title"] = map[string]string{"default": "DLX", "zh-CN": "DLX 翻译"}
	rs.Publish(t, coretest.Registry(regT0.Add(time.Hour), en))
	ctx := context.Background()
	if err := h.env.Svc.RefreshPluginRegistry(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := h.env.Svc.InstallPluginFromRegistry(ctx, "dlx"); err != nil {
		t.Fatal(err)
	}
	h.aiTab(aiFeatures)
	h.click("Model (default)")
	h.click("DLX")
	h.until("saved with the stable ID", func() bool {
		st, err := h.env.Svc.GetSettings(ctx)
		return err == nil && st.Translator == "plugin/dlx"
	})
	if err := h.env.Svc.SetPluginEnabled(ctx, "dlx", false); err != nil {
		t.Fatal(err)
	}
	h.openSettings("plugins")
	h.aiTab(aiFeatures)
	h.see("DLX (off)")
}

func TestScriptTranslatorPermissionLine(t *testing.T) {
	h, _ := withAccount(t)
	if _, err := h.env.Svc.InstallPlugin(context.Background(), coretest.PluginFixture(t, "translate-demo")); err != nil {
		t.Fatal(err)
	}
	h.openSettings("plugins")
	h.see("Pending approval")
	h.see("Gets the mail you translate")
}

// A native plugin's crash, timeout or broken answer reads as Phygital Mail's own
// words, not the plugin's stderr.
func TestHumanizeNativeFailures(t *testing.T) {
	for err, want := range map[error]string{
		fmt.Errorf("translation plugin dlx: %w: panic: secret stack", plugins.ErrNativeExited): "The plugin quit unexpectedly. Try again.",
		fmt.Errorf("translation plugin dlx: %w (translate after 1m0s)", plugins.ErrTimeout):    "The plugin did not answer in time. Try again.",
		fmt.Errorf("translation plugin dlx: %w: rc=-1", plugins.ErrNativeABI):                  "The plugin answered in a way Phygital Mail cannot use. Contact its author.",
	} {
		if got := humanize(err); got != want {
			t.Errorf("humanize(%v) = %q, want %q", err, got, want)
		}
	}
}
