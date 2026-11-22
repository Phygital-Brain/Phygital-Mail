package app

import (
	"context"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/auth"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
)

func experimentalEWS(e *coretest.Env) {
	ctx := context.Background()
	st, err := e.Svc.GetSettings(ctx)
	if err == nil {
		st.ExperimentalEWS = true
		_, err = e.Svc.SetSettings(ctx, st)
	}
	if err != nil {
		panic(err)
	}
}

// With the EWS experiment on, the server form offers Exchange (EWS): the
// EWS URL and the login name in place of the IMAP and SMTP servers, and the
// check names the EWS host.
func TestOnboardingEWS(t *testing.T) {
	h := newHarness(t, experimentalEWS)
	o := h.firstRun()
	h.click("Other Mail")
	h.fill("Email address", "new@example.com")
	_, srv := h.env.StartEWSServers(h.t, "new@example.com")
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	h.click("Exchange (EWS)")
	h.click("Advanced: enter the EWS URL")
	h.see("EWS URL")
	if h.tt.HasText("SMTP server") {
		t.Fatal("an EWS account asked for an SMTP server")
	}
	h.fill("EWS URL", srv.URL())
	h.fill("Login name", "alice")
	h.fill("Password", "secret")

	srv.SetVersion(15, 0)
	h.click("Connect")
	h.see("The server version is too old")
	srv.SetVersion(15, 2)
	h.click("Set up servers manually")
	h.click("Connect")

	h.see("Connected")
	host := srv.URL()[len("http://"):]
	host = host[:len(host)-len("/EWS/Exchange.asmx")]
	if text, detail, _ := o.checkRow(o.report.Steps[1]); text != "Signed in to EWS" || detail != "EWS host: "+host+" · 6 folders" {
		t.Fatalf("ews row %q, %q", text, detail)
	}
	h.click("Get started")
	h.until("the mail page", func() bool { return h.app.route.Page == PageMail })
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil || len(accs) != 1 || accs[0].Receiving.Protocol != "ews" || accs[0].Sending.Protocol != "ews" || accs[0].Username != "alice" {
		t.Fatalf("accounts %+v, %v", accs, err)
	}
}

// Without an EWS URL the check finds it by Autodiscover, asking before the
// password goes to a host outside the address's domain; the check then
// names the EWS host found.
func TestOnboardingEWSAutodiscover(t *testing.T) {
	h := newHarness(t, experimentalEWS)
	o := h.firstRun()
	h.click("Other Mail")
	h.fill("Email address", "new@example.com")
	_, srv, ad := h.env.StartEWSAutodiscover(h.t, "new@example.com")
	ad.RedirectURL("autodiscover.example.com", "ad.example.net")
	ad.Serve("ad.example.net")
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	h.click("Exchange (EWS)")
	h.fill("Login name", "alice")
	h.fill("Password", "secret")
	h.click("Connect")
	h.see("Autodiscover wants to send your password to ad.example.net")
	if ad.Credentialed("ad.example.net") {
		t.Fatal("the password went to ad.example.net before the user confirmed it")
	}
	h.click("Send to ad.example.net")

	h.see("Connected")
	if o.report.URL != srv.URL() {
		t.Fatalf("found %q, want %q", o.report.URL, srv.URL())
	}
	h.click("Get started")
	h.until("the mail page", func() bool { return h.app.route.Page == PageMail })
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil || len(accs) != 1 || accs[0].Receiving.Path != "/EWS/Exchange.asmx" {
		t.Fatalf("accounts %+v, %v", accs, err)
	}
}

// When Autodiscover finds nothing, the form opens the EWS URL field.
func TestOnboardingEWSAutodiscoverFails(t *testing.T) {
	h := newHarness(t, experimentalEWS)
	h.firstRun()
	h.click("Other Mail")
	h.fill("Email address", "new@example.com")
	h.env.StartEWSAutodiscover(h.t, "new@example.com")
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	h.click("Exchange (EWS)")
	if h.tt.HasText("usually ending in /EWS/Exchange.asmx") { // the field's help
		t.Fatal("the EWS URL field shows before Autodiscover failed")
	}
	h.fill("Login name", "alice")
	h.fill("Password", "secret")
	h.click("Connect")
	h.see("Autodiscover found no EWS URL")
	h.click("Set up servers manually")
	h.see("usually ending in /EWS/Exchange.asmx")
}

// With the experiment off, the form offers no Exchange (EWS).
func TestOnboardingNoEWSByDefault(t *testing.T) {
	h := newHarness(t)
	h.firstRun()
	h.click("Other Mail")
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	h.see("IMAP server")
	if h.tt.HasText("Exchange (EWS)") {
		t.Fatal("EWS offered with the experiment off")
	}
}

// An EWS account's servers dialog edits its EWS URL, with no IMAP or SMTP
// server, and saves it.
func TestSettingsEWSServers(t *testing.T) {
	var acc core.Account
	h := newHarness(t, func(e *coretest.Env) {
		experimentalEWS(e)
		in, _ := e.StartEWSServers(t, "alice@example.com")
		var err error
		if acc, err = e.Svc.AddAccount(context.Background(), in); err != nil {
			t.Fatal(err)
		}
	})
	h.until("initial load", func() bool { return h.app.loaded })
	p := h.openSettings(accountRoute(acc.ID))
	h.click("Edit")
	h.see("EWS URL")
	if h.tt.HasText("IMAP server") || h.tt.HasText("SMTP server") {
		t.Fatal("an EWS account's servers dialog asks for IMAP or SMTP")
	}
	h.click("Save")
	h.until("the dialog closes", func() bool { return p.dialog == "" })
	if got := h.account(acc.ID); got.Receiving.Path != "/EWS/Exchange.asmx" || got.Receiving.Host != acc.Receiving.Host {
		t.Fatalf("stored %+v", got.Receiving)
	}
}

// A host the user let Autodiscover send the password to for one address is
// asked about again once the address changes, even when the new address's
// Autodiscover sends the client to the same host.
func TestOnboardingEWSConfirmedHostPerAddress(t *testing.T) {
	h := newHarness(t, experimentalEWS)
	h.firstRun()
	h.click("Other Mail")
	h.fill("Email address", "a@example.com")
	_, srv, ad := h.env.StartEWSAutodiscover(h.t, "a@example.com")
	ad.RedirectURL("autodiscover.example.com", "ad.example.net")
	ad.Serve("ad.example.net")
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	h.click("Exchange (EWS)")
	h.fill("Login name", "alice")
	h.fill("Password", "secret")
	srv.SetVersion(15, 0) // the check fails after Autodiscover, back to the form
	h.click("Connect")
	h.click("Send to ad.example.net")
	h.see("The server version is too old")
	h.click("Set up servers manually")

	_, _, ad = h.env.StartEWSAutodiscover(h.t, "b@example.org")
	ad.RedirectURL("autodiscover.example.org", "ad.example.net")
	ad.Serve("ad.example.net")
	h.fill("Email address", "b@example.org")
	h.click("Connect")
	h.see("Autodiscover wants to send your password to ad.example.net")
	if ad.Credentialed("ad.example.net") {
		t.Fatal("the password for b@example.org went to ad.example.net, confirmed for a@example.com only")
	}
}

// The servers dialog shows a stored EWS path, which is escaped, as it was
// typed, and saving it unchanged stores the same path.
func TestSessionURLKeepsEscapedPath(t *testing.T) {
	for _, path := range []string{"/EWS/Exchange.asmx", "/Exchange%20Services/Exchange.asmx", "/a%2Fb/Exchange.asmx"} {
		srv := core.Server{Protocol: auth.EWS, Host: "mail.example.com", Port: 443, Security: core.SecurityTLS, Path: path}
		u := sessionURL(srv)
		if want := "https://mail.example.com:443" + path; u != want {
			t.Errorf("sessionURL = %q, want %q", u, want)
		}
		if back, ok := ewsServer(u); !ok || back.Path != path {
			t.Errorf("ewsServer(%q) = %+v, %v; want path %q", u, back, ok, path)
		}
	}
}
