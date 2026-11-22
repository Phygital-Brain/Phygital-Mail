package app

import (
	"context"
	"net"
	"strconv"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
)

func experimentalJMAP(e *coretest.Env) {
	ctx := context.Background()
	st, err := e.Svc.GetSettings(ctx)
	if err == nil {
		st.ExperimentalJMAP = true
		_, err = e.Svc.SetSettings(ctx, st)
	}
	if err != nil {
		panic(err)
	}
}

// With the JMAP experiment on, the server form offers JMAP: a session URL
// in place of IMAP and SMTP, and the check names the session's host.
func TestOnboardingJMAP(t *testing.T) {
	h := newHarness(t, experimentalJMAP)
	o := h.firstRun()
	h.click("Other Mail")
	h.fill("Email address", "new@example.com")
	in := h.env.StartJMAPServers(h.t, "new@example.com")
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	h.click("JMAP (experimental)")
	h.see("Session URL")
	if h.tt.HasText("SMTP server") {
		t.Fatal("SMTP server fields shown for JMAP")
	}
	jmapHost := net.JoinHostPort(in.Receiving.Host, strconv.Itoa(in.Receiving.Port))
	h.fill("Session URL", "http://"+jmapHost+"/.well-known/jmap")
	h.fill("Username", "alice")
	h.fill("Password", "secret")
	h.click("Connect")
	h.see("Connected")
	if len(o.report.Steps) != 3 {
		t.Fatalf("steps %+v", o.report.Steps)
	}
	if text, _, _ := o.checkRow(o.report.Steps[2]); text != "Allowed to send over JMAP" {
		t.Fatalf("jmap_send row %q", text)
	}
	if text, detail, _ := o.checkRow(o.report.Steps[1]); text != "Signed in to JMAP" || detail != "Session host: "+jmapHost+" · 1 folders" {
		t.Fatalf("jmap row %q, %q", text, detail)
	}
	h.click("Get started")
	h.until("the mail page", func() bool { return h.app.route.Page == PageMail })
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil || len(accs) != 1 || accs[0].Receiving.Protocol != "jmap" || accs[0].Sending.Protocol != "jmap" || accs[0].Receiving.Path != "" {
		t.Fatalf("accounts %+v, %v", accs, err)
	}
}

// JMAP can sign in with an API token, used for both receiving and sending
// without any SMTP server or separate SMTP password.
func TestOnboardingJMAPAPIToken(t *testing.T) {
	h := newHarness(t, experimentalJMAP)
	h.firstRun()
	h.see("Fastmail") // listed, with its JMAP entry's API token preset
	h.click("Other Mail")
	h.fill("Email address", "new@example.com")
	in := h.env.StartJMAPServers(h.t, "new@example.com")
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	h.click("JMAP (experimental)")
	jmapHost := net.JoinHostPort(in.Receiving.Host, strconv.Itoa(in.Receiving.Port))
	h.fill("Session URL", "http://"+jmapHost+"/.well-known/jmap")
	h.click("API token")
	if h.tt.HasText("SMTP password") || h.tt.HasText("SMTP server") {
		t.Fatal("SMTP fields shown for JMAP API token")
	}
	h.fill("Username", "alice")
	h.fill("API token", "secret")
	h.click("Connect")
	h.see("Connected")
	h.click("Get started")
	h.until("the mail page", func() bool { return h.app.route.Page == PageMail })
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil || len(accs) != 1 || accs[0].Receiving.Auth != core.AuthAPIToken || accs[0].Sending.Protocol != "jmap" || accs[0].Sending.Auth != core.AuthAPIToken {
		t.Fatalf("accounts %+v, %v", accs, err)
	}
}

// A JMAP server without urn:ietf:params:jmap:submission fails only the
// sending step, with its localized reason, and can be added receive-only.
func TestOnboardingJMAPNoSubmission(t *testing.T) {
	h := newHarness(t, experimentalJMAP)
	h.firstRun()
	// Add one account first to grab the underlying JMAP server handle, then
	// disable submission and try onboarding another address on it.
	in := h.env.StartJMAPServers(h.t, "seed@example.com")
	seed, err := h.env.Svc.AddAccount(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	h.env.JMAP(seed.ID).DisableSubmission()

	h.click("Other Mail")
	h.fill("Email address", "nosend@example.com")
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	h.click("JMAP (experimental)")
	jmapHost := net.JoinHostPort(in.Receiving.Host, strconv.Itoa(in.Receiving.Port))
	h.fill("Session URL", "http://"+jmapHost+"/.well-known/jmap")
	h.fill("Username", "alice")
	h.fill("Password", "secret")
	h.click("Connect")
	h.see("Sending over JMAP isn’t allowed: The server (or this API token) doesn't allow sending mail over JMAP.")
	h.see("Signed in to JMAP")
	h.click("Add anyway (receive only)") // receiving works: the account may still be added
	h.click("Get started")
	h.until("the mail page", func() bool { return h.app.route.Page == PageMail })
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var added bool
	for _, a := range accs {
		added = added || a.Email == "nosend@example.com" && a.ReceiveOnly
	}
	if !added {
		t.Fatalf("accounts = %+v, want nosend@example.com receive-only", accs)
	}
}

// An account whose JMAP signs in with an API token updates its token in
// settings and shows no SMTP server or separate SMTP password.
func TestSettingsJMAPAPITokenAccount(t *testing.T) {
	var acc core.Account
	h := newHarness(t, func(e *coretest.Env) {
		experimentalJMAP(e)
		in := e.StartJMAPServers(t, "tok@example.com")
		in.Receiving.Auth = core.AuthAPIToken
		var err error
		if acc, err = e.Svc.AddAccount(context.Background(), in); err != nil {
			t.Fatal(err)
		}
	})
	h.until("initial load", func() bool { return h.app.loaded })
	p := h.openSettings(accountRoute(acc.ID))
	h.see("Update API token")
	if h.tt.HasText("SMTP") {
		t.Fatal("SMTP shown for JMAP account in settings")
	}
	h.env.JMAP(acc.ID).SetPassword("token-new")
	h.click("Update API token")
	h.fill("API token", "token-new")
	h.click("Save")
	h.see("API token updated")

	h.click("Edit")
	h.see("Session URL")
	if h.tt.HasText("IMAP server") || h.tt.HasText("SMTP server") {
		t.Fatal("IMAP or SMTP server fields shown in JMAP edit-servers dialog")
	}
	h.click("Save")
	h.until("the dialog closes", func() bool { return p.dialog == "" })
}

// With the experiment off, the form offers IMAP only.
func TestOnboardingNoJMAPByDefault(t *testing.T) {
	h := newHarness(t)
	h.firstRun()
	h.click("Other Mail")
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	h.see("IMAP server")
	if h.tt.HasText("JMAP (experimental)") {
		t.Fatal("JMAP offered with the experiment off")
	}
}
