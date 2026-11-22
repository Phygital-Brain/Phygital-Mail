package app

import (
	"context"
	"slices"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core/auth"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
)

func experimentalGraph(e *coretest.Env) {
	ctx := context.Background()
	st, err := e.Svc.GetSettings(ctx)
	if err == nil {
		st.ExperimentalGraph = true
		_, err = e.Svc.SetSettings(ctx, st)
	}
	if err != nil {
		panic(err)
	}
}

// With ExperimentalGraph off, Outlook goes straight to browser OAuth over IMAP
// without showing a Microsoft Graph protocol choice.
func TestOnboardingNoGraphByDefault(t *testing.T) {
	h, _ := withAccount(t)
	fo := &fakeOAuth{flows: map[string]chan flowResult{}}
	h.app.oauth = fo
	h.app.openAddAccount()
	h.click("Outlook / Hotmail")
	h.see("The sign-in page is open in your browser")
	if h.tt.HasText("Microsoft Graph (experimental)") {
		t.Fatal("Microsoft Graph offered while ExperimentalGraph is off")
	}
}

// With ExperimentalGraph on, Labs shows the switch, only newly added Outlook
// accounts offer Microsoft Graph (fixing both slots to auth.Graph), and other
// providers do not offer it.
func TestOnboardingGraph(t *testing.T) {
	h := newHarness(t, experimentalGraph)
	fo := &fakeOAuth{flows: map[string]chan flowResult{}}
	h.app.oauth = fo
	o := h.firstRun()

	// Non-Outlook providers never offer Microsoft Graph.
	h.click("Other Mail")
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	if h.tt.HasText("Microsoft Graph (experimental)") {
		t.Fatal("Microsoft Graph offered on manual server form")
	}
	h.click("← Use another address")

	// Outlook offers IMAP vs Microsoft Graph before opening the browser.
	h.click("Outlook / Hotmail")
	h.see("Microsoft Graph (experimental)")
	if in := o.input(); in.Receiving.Protocol != "" {
		t.Fatalf("default Outlook protocol = %q, want IMAP (\"\")", in.Receiving.Protocol)
	}

	h.click("Microsoft Graph (experimental)")
	in := o.input()
	if in.Receiving.Protocol != auth.Graph || in.Sending.Protocol != auth.Graph || in.Receiving.Host != "graph.microsoft.com" {
		t.Fatalf("Graph Outlook input = %+v", in)
	}
	if steps := o.checkSteps(); len(steps) != 2 || steps[1].Name != auth.Graph {
		t.Fatalf("Graph checkSteps = %+v, want [settings graph]", steps)
	}

	h.click("Sign in in the browser")
	h.see("The sign-in page is open in your browser")
	h.until("OpenURL of the sign-in page", func() bool {
		return slices.Contains(h.plat.Calls(), "OpenURL https://login.example/authorize?n=1")
	})
}

// Labs page toggles ExperimentalGraph in Settings.
func TestSettingsLabsExperimentalGraph(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("labs")
	h.see("Microsoft Graph (Outlook) accounts")
	h.click("Microsoft Graph (Outlook) accounts")
	h.until("ExperimentalGraph saved", func() bool {
		st, err := h.env.Svc.GetSettings(context.Background())
		return err == nil && st.ExperimentalGraph
	})
}
