package app

import (
	"context"
	"strconv"
	"testing"

	"github.com/Phygital-Brain/phygital-mail/backend/pop3"
	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/stretchr/testify/assert"
)

func experimentalPOP3(e *coretest.Env) {
	ctx := context.Background()
	st, err := e.Svc.GetSettings(ctx)
	if err == nil {
		st.ExperimentalPOP3 = true
		_, err = e.Svc.SetSettings(ctx, st)
	}
	if err != nil {
		panic(err)
	}
}

// openServers opens the server form for a new address.
func (h *harness) openServers(email string) *onboarding {
	o := h.firstRun()
	h.click("Other Mail")
	h.fill("Email address", email)
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	return o
}

// With the POP3 experiment on, the server form offers POP3: a POP3 server
// in place of the IMAP one, 995 over SSL/TLS by default.
func TestOnboardingPOP3(t *testing.T) {
	plaintext(t)
	h := newHarness(t, experimentalPOP3)
	o := h.openServers("new@example.com")
	in := h.env.StartPOP3Servers(h.t, "new@example.com")
	h.see("IMAP server") // IMAP stays the default
	h.click("POP3 (experimental)")
	h.see("POP3 server")
	if o.imapPort != "995" || o.imapSec != core.SecurityTLS {
		t.Fatalf("pop3 defaults %s %s", o.imapPort, o.imapSec)
	}
	h.fill("POP3 server", in.Receiving.Host)
	h.fill("POP3 port", strconv.Itoa(in.Receiving.Port))
	h.fill("SMTP server", in.Sending.Host)
	h.fill("SMTP port", strconv.Itoa(in.Sending.Port))
	h.fill("Username", "alice")
	h.fill("Password", "secret")
	h.click("Connect")
	h.see("Connected")
	if text, _, _ := o.checkRow(o.report.Steps[1]); text != "Signed in to POP3" {
		t.Fatalf("pop3 row %q", text)
	}
	h.click("Get started")
	h.until("the mail page", func() bool { return h.app.route.Page == PageMail })
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil || len(accs) != 1 || accs[0].Receiving.Protocol != "pop3" {
		t.Fatalf("accounts %+v, %v", accs, err)
	}
}

// POP3 over STARTTLS defaults to port 110.
func TestOnboardingPOP3PortFollowsSecurity(t *testing.T) {
	h := newHarness(t, experimentalPOP3)
	o := h.openServers("new@example.com")
	h.click("POP3 (experimental)")
	h.click("SSL/TLS") // POP3's, above SMTP's
	h.click("STARTTLS")
	h.until("port 110", func() bool { return o.imapPort == "110" })
}

// With the experiment off, the form offers IMAP only.
func TestOnboardingNoPOP3ByDefault(t *testing.T) {
	h := newHarness(t)
	h.openServers("new@example.com")
	h.see("IMAP server")
	if h.tt.HasText("POP3 (experimental)") {
		t.Fatal("POP3 offered with the experiment off")
	}
}

// A server without UIDL fails the check with words, not the reason key.
func TestOnboardingPOP3NoUIDL(t *testing.T) {
	o := &onboarding{}
	text, _, status := o.checkRow(core.CheckStep{Name: "pop3", Kind: "protocol", Detail: pop3.ReasonNoUIDL})
	assert.Equal(t, 2, status)
	assert.Equal(t, "POP3 sign-in failed: "+i18n.T("feature.reason.pop3.no_uidl"), text)
	assert.NotEqual(t, "feature.reason.pop3.no_uidl", i18n.T("feature.reason.pop3.no_uidl"))
}

// Every POP3 reason key has text in the catalog.
func TestPOP3FeatureReasonsHaveText(t *testing.T) {
	for _, r := range []string{pop3.ReasonLocalMove, pop3.ReasonLocalFlags, pop3.ReasonInboxOnly, pop3.ReasonNone, pop3.ReasonNoUIDL} {
		assert.NotEqual(t, "feature.reason."+r, i18n.T("feature.reason."+r), "no text for reason %s", r)
	}
}

// The labs page has the POP3 switch beside JMAP's.
func TestLabsPOP3Switch(t *testing.T) {
	h := newHarness(t)
	h.until("initial load", func() bool { return h.app.loaded })
	h.openSettings("labs")
	h.click("POP3 accounts")
	h.until("the experiment on", func() bool {
		st, err := h.env.Svc.GetSettings(context.Background())
		return err == nil && st.ExperimentalPOP3
	})
}
