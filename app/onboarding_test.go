package app

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/auth"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// plaintext lets the onboarding reach the loopback fake servers, which speak
// no TLS; the form itself offers only TLS and STARTTLS.
func plaintext(t *testing.T) {
	testSecurity = core.SecurityNone
	t.Cleanup(func() { testSecurity = "" })
}

// fill replaces the text of the field labelled label with value.
func (h *harness) fill(label, value string) {
	h.t.Helper()
	if r, ok := h.tt.Find(label); ok && r.H == 0 { // a field the add-account sheet's scrolling body has not shown is clipped to nothing: scroll it to the middle
		for range 20 {
			h.tt.Scroll(720, 450, 0, r.Y-450)
			h.tt.Frame()
			if r, _ = h.tt.Find(label); r.H > 0 {
				break
			}
		}
	}
	h.click(label)
	h.tt.Command("selectAll")
	h.typeText(value)
}

func (h *harness) firstRun() *onboarding {
	h.t.Helper()
	h.until("first-run onboarding", func() bool { return h.app.route.Page == PageOnboarding })
	return h.app.pages[PageOnboarding].(*onboarding)
}

// manualServers opens the manual server settings and fills in the fake servers.
func (h *harness) manualServers() {
	h.t.Helper()
	ih, ip, sh, sp, user, _ := h.env.StartServers(h.t)
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
		h.tt.Advance(2 * theme.MotionBase) // the sheet is centred: it settles as the form opens
	}
	h.fill("IMAP server", ih)
	h.fill("IMAP port", strconv.Itoa(ip))
	h.fill("SMTP server", sh)
	h.fill("SMTP port", strconv.Itoa(sp))
	h.fill("Username", user)
}

func TestOnboardingPasswordFlow(t *testing.T) {
	plaintext(t)
	h := newHarness(t)
	h.firstRun()
	h.see(strings.ToUpper(i18n.T("onboarding.headline")))
	h.see(i18n.T("onboarding.promise.keychain"))
	h.clickOther()
	h.fill("Email address", "new@example.com")
	h.manualServers()
	h.fill("Password", "secret")
	h.click("Connect")
	h.see("Connected")
	h.see("new@example.com · 4 folders") // INBOX, Sent, Trash, Archive
	o := h.app.pages[PageOnboarding].(*onboarding)
	if !o.report.OK() {
		t.Fatalf("report %+v", o.report)
	}
	if text, detail, _ := o.checkRow(o.report.Steps[1]); text != "Signed in to IMAP" || detail != "4 folders" {
		t.Fatalf("imap row %q, %q", text, detail)
	}
	h.fill("Sender name", "New Person")
	h.click("Get started")
	h.until("the mail page", func() bool { return h.app.route.Page == PageMail })
	if h.app.route.View.Unified != "inbox" {
		t.Fatalf("route %+v", h.app.route)
	}
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil || len(accs) != 1 || accs[0].Email != "new@example.com" || accs[0].Name != "New Person" || accs[0].Username != "alice" {
		t.Fatalf("accounts %+v, %v", accs, err)
	}
	for _, s := range securities {
		if s.Value == core.SecurityNone {
			t.Fatal("the form offers plaintext")
		}
	}
}

// TestOnboardingProxyFailures: a proxy failure names the proxy, never the password.
func TestOnboardingProxyFailures(t *testing.T) {
	o := &onboarding{}
	for st, want := range map[core.CheckStep]string{
		{Name: "imap", Kind: "proxy_unreachable"}: "IMAP connection failed: can't reach the proxy",
		{Name: "imap", Kind: "proxy_refused"}:     "IMAP connection failed: the proxy refused the connection",
		{Name: "smtp", Kind: "proxy_auth"}:        "SMTP connection failed: proxy authentication failed",
		{Name: "imap", Kind: "proxy_refused", Detail: "dial imap.example:993: proxy refused the tunnel: 403 Forbidden"}: "IMAP connection failed: the proxy refused the connection: 403",
	} {
		text, next, status := o.checkRow(st)
		if text != want || next != "Check the proxy settings" || status != 2 {
			t.Errorf("%s: %q, %q, %d", st.Kind, text, next, status)
		}
	}
	// the sync status says the same of a failing sync
	for kind, want := range map[string]string{
		"proxy_unreachable": "Cannot reach the proxy needed to sync imap.example",
		"proxy_refused":     "The proxy refused the connection to imap.example",
		"proxy_auth":        "Proxy authentication failed; cannot connect to imap.example",
	} {
		if got := failCause(kind, "imap.example"); got != want {
			t.Errorf("failCause(%s) = %q", kind, got)
		}
	}
}

func TestOnboardingProviderEmail(t *testing.T) {
	for _, p := range append(auth.ListProviders(), otherProvider) {
		if loginOf(p) == "oauth" || !listed(p) {
			continue
		}
		t.Run(p.ID, func(t *testing.T) {
			h := newHarness(t)
			o := h.firstRun()
			h.click(i18n.T("onboarding.more_providers")) // the less used providers wait behind it
			if p.ID == "other" {
				h.clickOther()
			} else {
				h.click(tileName(p))
			}
			want := ""
			if len(p.Domains) > 0 {
				want = "@" + p.Domains[0]
			}
			if o.email != want || !o.askEmail {
				t.Fatalf("email %q, askEmail %v; want %q, true", o.email, o.askEmail, want)
			}
			if want != "" {
				h.typeText("alice")
				if o.email != "alice"+want {
					t.Fatalf("typing before @: got %q", o.email)
				}
				h.typeText("2")
				if o.email != "alice2"+want {
					t.Fatalf("caret moved after typing: got %q", o.email)
				}
			}
		})
	}
}

func TestOnboardingProviderEmailPreserved(t *testing.T) {
	for _, email := range []string{"alice@company.example", "alice"} {
		t.Run(email, func(t *testing.T) {
			h := newHarness(t)
			o := h.firstRun()
			h.fill("Email address", email)
			if !validEmail(email) {
				h.tt.Key(0, ui.KeyEscape)
				h.tt.Frame()
			}
			h.click("Gmail")
			if o.email != email || o.askEmail == validEmail(email) {
				t.Fatalf("email %q, askEmail %v", o.email, o.askEmail)
			}
		})
	}
}

func TestOnboardingSwitchUneditedProviderEmail(t *testing.T) {
	h := newHarness(t)
	o := h.firstRun()
	h.click("Gmail")
	h.click("← Use another address")
	h.click("iCloud")
	h.typeText("alice")
	if o.email != "alice@icloud.com" {
		t.Fatalf("switching provider: got %q", o.email)
	}
}

func TestOnboardingEmailAutocomplete(t *testing.T) {
	for _, keyboard := range []bool{false, true} {
		t.Run(strconv.FormatBool(keyboard), func(t *testing.T) {
			h := newHarness(t)
			o := h.firstRun()
			h.fill("Email address", "alice@g")
			h.see("alice@gmail.com")
			if h.tt.HasText("alice@qq.com") {
				t.Fatal("suggested a domain that does not match")
			}
			if keyboard {
				h.tt.Key(0, ui.KeyDown)
				h.tt.Key(0, ui.KeyEnter)
				h.drain()
				h.tt.Frame()
			} else {
				h.click("alice@gmail.com")
			}
			if o.email != "alice@gmail.com" || o.step != stepPick {
				t.Fatalf("completion: email %q, step %v", o.email, o.step)
			}
			h.advance(debounce)
			h.see("Recognized: Gmail")
			h.click("Continue")
			if o.prov.ID != "gmail" || o.step != stepPassword || o.askEmail {
				t.Fatalf("continue: provider %q, step %v, askEmail %v", o.prov.ID, o.step, o.askEmail)
			}
		})
	}
}

func TestOnboardingSecretWhitespace(t *testing.T) {
	for _, provider := range []string{"icloud", "gmail", "qq", "exmail", "other"} {
		t.Run(provider, func(t *testing.T) {
			h := newHarness(t)
			o := h.firstRun()
			o.prov = otherProvider
			if p, ok := auth.ByID(provider); ok {
				o.prov = p
			}
			o.email = "alice@example.com"
			o.goTo(stepPassword)
			const pasted = "\r\n abcd-efgh\tijkl\u00a0mnop \n"
			o.secret = pasted
			h.tt.Frame()
			if o.input().Password != pasted {
				t.Fatal("password changed without confirmation")
			}
			h.see("Spaces, line breaks or zero-width characters detected. They may have been copied with the password. Remove them?")
			h.click("Remove whitespace")
			if o.input().Password != "abcd-efghijklmnop" {
				t.Fatalf("password after cleanup %q", o.input().Password)
			}
			if h.tt.HasText("Spaces, line breaks or zero-width characters detected") {
				t.Fatal("cleanup hint stayed after cleanup")
			}
		})
	}
}

func TestSecretZeroWidthCharacters(t *testing.T) {
	for _, invisible := range []string{"\u200b", "\ufeff", " \u200b\t\ufeff\u00a0"} {
		t.Run(strconv.Quote(invisible), func(t *testing.T) {
			secret := invisible + "abc\u200c\u200d-def" + invisible
			pasted := secret
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c, theme.Light())
				secretWhitespaceHint(c, &secret)
			}, 800, 200)
			if secret != pasted {
				t.Fatal("password changed without confirmation")
			}
			if err := tt.Click("Remove whitespace"); err != nil {
				t.Fatal(err)
			}
			if secret != "abc\u200c\u200d-def" {
				t.Fatalf("password after cleanup %q", secret)
			}
			if tt.HasText("Remove whitespace") {
				t.Fatal("cleanup hint stayed for meaningful joiners")
			}
		})
	}
}

func TestOnboardingPasswordVisibility(t *testing.T) {
	h := newHarness(t)
	o := h.firstRun()
	h.clickOther()
	h.fill("Password", "typed-secret")
	h.click("Show password")
	h.see("Hide password")
	if o.secret != "typed-secret" {
		t.Fatal("showing the password changed its value")
	}
	h.click("Hide password")
	h.see("Show password")
	if o.secret != "typed-secret" {
		t.Fatal("hiding the password changed its value")
	}
	h.click("Show password")
	o.goTo(stepPassword)
	h.tt.Frame()
	h.see("Show password")
}

func TestAccountInputOuterHeights(t *testing.T) {
	var email, password string
	var shown bool
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c, theme.Light())
		ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
			ui.Box(c).Label("email-frame").Children(func() {
				kit.Input(c, &email, kit.InputOpts{Size: kit.SizeLg})
			})
			ui.Box(c).Label("password-frame").Children(func() {
				secretInput(c, &password, &shown)
			})
		})
	}, 400, 200)
	for _, toggle := range []bool{false, true} {
		if toggle {
			if err := tt.Click("Show password"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
		}
		for _, label := range []string{"email-frame", "password-frame"} {
			r, ok := tt.Find(label)
			if !ok || r.H != 36 {
				t.Fatalf("%s outer height %v, want 36 (shown=%v)", label, r.H, shown)
			}
		}
	}
}

func TestOnboardingCheckFailure(t *testing.T) {
	plaintext(t)
	h := newHarness(t)
	o := h.firstRun()
	h.fill("Email address", "x@qq.com")
	h.advance(debounce)
	h.see("Recognized: QQ Mail")
	h.click("Continue")
	h.see("Authorization code")
	h.manualServers()
	h.fill("Authorization code", "wrong")
	h.click("Connect")
	h.see("Couldn't connect")
	h.see("IMAP sign-in failed: wrong Authorization code")
	h.see("Check that you copied all of it, or create a new one in QQ Mail")
	h.see("Waiting for the step above") // SMTP was skipped
	h.click("Re-enter the Authorization code")
	h.see("Connect")
	if o.step != stepPassword || o.secret != "wrong" || o.username != "alice" || o.imapHost == "" {
		t.Fatalf("step %d, secret %q, user %q, host %q", o.step, o.secret, o.username, o.imapHost)
	}
	if !h.tt.HasText("QQ Mail signs in with an authorization code, not your QQ password") {
		t.Fatalf("texts %q", h.tt.Texts())
	}
}

// A failed OAuth check in the first-run window, which has no other way out,
// offers going back to the provider list besides signing in again (#981).
func TestOnboardingOAuthCheckFailureGoesBack(t *testing.T) {
	h := newHarness(t)
	o := h.firstRun()
	fo := &fakeOAuth{flows: map[string]chan flowResult{}}
	h.app.oauth = fo
	h.click("Outlook / Hotmail")
	h.until("OpenURL of the sign-in page", func() bool {
		return slices.Contains(h.plat.Calls(), "OpenURL https://login.example/authorize?n=1")
	})
	fo.finish("f1", "me@outlook.com")
	h.until("the check", func() bool { return o.step == stepChecking })
	// The fake flow left no grant in the Service, so the check fails.
	h.see("Couldn't connect")
	h.see("Sign in again")
	h.click("← Use another address")
	h.until("the provider list", func() bool { return o.step == stepPick })
	h.see("Outlook / Hotmail")
}

func TestOnboardingDetect(t *testing.T) {
	h := newHarness(t)
	h.firstRun()
	h.fill("Email address", "x@qq.com")
	if h.tt.HasText("Recognized:") {
		t.Fatal("detected before the debounce")
	}
	h.advance(debounce)
	h.see("Recognized: QQ Mail")
	h.click("Continue")
	h.see("Authorization code")
	h.see("In QQ Mail on the web, open Settings → Account")
	h.click("Open QQ Mail settings ↗")
	h.until("OpenURL", func() bool {
		return slices.Contains(h.plat.Calls(), "OpenURL https://service.mail.qq.com/detail/0/75")
	})
}

type flowResult struct {
	email string
	err   error
}

// fakeOAuth hands out flows f1, f2, …; Await returns once the test finishes the flow.
type fakeOAuth struct {
	mu       sync.Mutex
	canceled []string
	flows    map[string]chan flowResult
	clients  []core.OAuthClient // each Begin's
	noClient bool               // this build has no OAuth client: a Begin without the user's own fails
}

func (f *fakeOAuth) Begin(_ context.Context, provider, hint string, client core.OAuthClient) (string, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients = append(f.clients, client)
	if f.noClient && client.ID == "" {
		return "", "", auth.ErrOAuthNotConfigured
	}
	n := strconv.Itoa(len(f.flows) + 1)
	f.flows["f"+n] = make(chan flowResult, 1)
	return "f" + n, "https://login.example/authorize?n=" + n, nil
}

func (f *fakeOAuth) Await(ctx context.Context, flowID string) (string, error) {
	f.mu.Lock()
	ch := f.flows[flowID]
	f.mu.Unlock()
	select {
	case r := <-ch:
		return r.email, r.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// finish signs flowID in as email.
func (f *fakeOAuth) finish(flowID, email string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.flows[flowID] <- flowResult{email: email}
}

func (f *fakeOAuth) fail(flowID string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.flows[flowID] <- flowResult{err: err}
}

func (f *fakeOAuth) Cancel(flowID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.canceled = append(f.canceled, flowID)
	if ch, ok := f.flows[flowID]; ok {
		select {
		case ch <- flowResult{err: context.Canceled}:
		default:
		}
	}
}

// began is each Begin's client so far.
func (f *fakeOAuth) began() []core.OAuthClient {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.clients)
}

func (f *fakeOAuth) Canceled() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.canceled)
}

func TestOnboardingOAuth(t *testing.T) {
	h, _ := withAccount(t)
	fo := &fakeOAuth{flows: map[string]chan flowResult{}}
	h.app.oauth = fo
	h.app.openAddAccount()
	h.see("Add account")
	h.click("Outlook / Hotmail")
	h.see("The sign-in page is open in your browser")
	h.until("OpenURL of the sign-in page", func() bool {
		return slices.Contains(h.plat.Calls(), "OpenURL https://login.example/authorize?n=1")
	})
	// Leaving the step cancels its flow.
	h.click("← Use another address")
	h.until("Cancel f1", func() bool { return slices.Equal(fo.Canceled(), []string{"f1"}) })

	h.click("Outlook / Hotmail")
	h.until("OpenURL of the second flow", func() bool {
		return slices.Contains(h.plat.Calls(), "OpenURL https://login.example/authorize?n=2")
	})
	h.click("Open the browser again")
	h.until("the sign-in page again", func() bool {
		n := 0
		for _, c := range h.plat.Calls() {
			if c == "OpenURL https://login.example/authorize?n=2" {
				n++
			}
		}
		return n == 2
	})
	fo.finish("f2", "me@outlook.com")
	h.until("the window in front", func() bool { return h.hasCall("ShowWindow") })
	o := h.app.addAccount
	h.until("the check", func() bool { return o.step == stepChecking })
	h.see("me@outlook.com")
	// The fake flow left no grant in the Service, so the check fails at the settings step.
	h.see("Couldn't connect")
	h.click("Close")
	if h.app.addAccount != nil {
		t.Fatal("sheet still open")
	}
	h.until("Cancel f2", func() bool { return slices.Equal(fo.Canceled(), []string{"f1", "f2"}) })
}

// Without an app password, Gmail signs in with the user's own OAuth client.
func TestOnboardingOwnOAuthClient(t *testing.T) {
	h, _ := withAccount(t)
	fo := &fakeOAuth{flows: map[string]chan flowResult{}}
	h.app.oauth = fo
	h.app.openAddAccount()
	h.click("Gmail")
	h.see("App password")
	h.see("Without 2-Step Verification, in the Advanced Protection Program, or with app passwords blocked by an admin, you cannot create one: sign in with the browser instead.")
	h.fill("Email address", "me@gmail.com")
	o := h.app.addAccount
	o.secret = "abcd" // the field shares its label with its tab
	h.click("Sign in with browser")
	h.click("Enter the client ID and secret manually")
	h.fill("Client ID", " 123.apps.googleusercontent.com ")
	o.client.secret = "GOCSPX-s3cret" // below the sheet's fold
	o.tab = 0                         // back to the app password and over again: each tab keeps what was typed in it
	h.tt.Frame()
	if o.secret != "abcd" {
		t.Fatalf("app password %q after switching tabs", o.secret)
	}
	h.click("Sign in with browser")
	h.click("Sign in in the browser")
	h.see("Sign in to your Google account in the browser")
	h.until("OpenURL of the sign-in page", func() bool {
		return slices.Contains(h.plat.Calls(), "OpenURL https://login.example/authorize?n=1")
	})
	fo.mu.Lock()
	got := fo.clients
	fo.mu.Unlock()
	if want := []core.OAuthClient{{ID: "123.apps.googleusercontent.com", Secret: "GOCSPX-s3cret"}}; !slices.Equal(got, want) {
		t.Fatalf("clients %+v, want %+v", got, want)
	}
	fo.finish("f1", "me@gmail.com")
	h.until("the check", func() bool { return o.step == stepChecking })
	if in := o.input(); in.OAuthFlowID != "f1" || in.Password != "" {
		t.Fatalf("input %+v signs in with neither the flow nor only it", in)
	}
	h.see("Couldn't connect") // the fake flow left no grant in the Service
	h.click("Sign in again")
	h.until("the second flow, with the same client", func() bool {
		fo.mu.Lock()
		defer fo.mu.Unlock()
		return len(fo.clients) == 2 && fo.clients[1] == fo.clients[0]
	})
	h.click("← Use another address")
	h.click("Gmail")
	h.see("App password")
	if o.tab != 0 {
		t.Fatal("a fresh pick starts on the browser sign-in, not the app password")
	}
}

// The client_secret_….json Google Cloud offers fills the own client in, chosen or dropped.
func TestOnboardingClientFile(t *testing.T) {
	h, _ := withAccount(t)
	fo := &fakeOAuth{flows: map[string]chan flowResult{}}
	h.app.oauth = fo
	dir := t.TempDir()
	file := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	desktop := file("client_secret_123.json", `{"installed":{"client_id":"123-abc.apps.googleusercontent.com","client_secret":"GOCSPX-s3cret"}}`)
	web := file("client_secret_web.json", `{"web":{"client_id":"9-web.apps.googleusercontent.com","client_secret":"GOCSPX-web"}}`)
	other := file("notes.txt", "hello")

	h.app.openAddAccount()
	h.click("Gmail")
	h.fill("Email address", "me@company.com")
	h.click("Sign in with browser")
	drop := "Drop the downloaded client_secret_….json here"
	h.see(drop)
	dropOn := func(path string) {
		h.t.Helper()
		// As click: out of the window or clipped to nothing by the sheet's scroller, scroll it to the middle;
		// retry while the centred sheet still moves under the point.
		deadline := time.Now().Add(10 * time.Second)
		for {
			r, _ := h.tt.Find(drop)
			if r.Y < 0 || r.Y+r.H > 820-8 || r.H == 0 {
				h.tt.Scroll(900, 400, 0, r.Y-400)
			} else if h.tt.DropFiles(r.X+r.W/2, r.Y+r.H/2, path) {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("the drop row took no file (row %v)", r)
			}
			h.drain()
			h.tt.Frame()
			h.tt.Advance(time.Second / 60)
		}
		h.drain()
		h.tt.Frame()
	}

	o := h.app.addAccount
	o.client.id = "typed.apps.googleusercontent.com"
	dropOn(web)
	h.see("This is a Web application client; a Desktop app one is needed")
	h.see("Enter the client ID and secret manually") // what was typed stays in sight
	h.click("Change")
	if o.client.id != "typed.apps.googleusercontent.com" {
		t.Fatalf("client ID %q: a failed file dropped what was typed", o.client.id)
	}
	dropOn(other)
	h.see("This is not an OAuth client file")
	h.click("Change")

	h.plat.mu.Lock()
	h.plat.files = []string{desktop}
	h.plat.mu.Unlock()
	h.click("Choose file…")
	h.see("Imported")
	h.click("← Use another address")
	h.click(i18n.T("onboarding.more_providers"))
	h.click("QQ Mail")
	h.click("← Use another address")
	h.click("Gmail")
	h.click("Sign in with browser")
	h.see(drop) // another provider in between drops the import
	h.click("Choose file…")
	h.see("Imported")
	h.click("Change")
	h.see(drop)
	h.click("Choose file…")
	h.see("123-abc.apps.googleusercontent.com")
	h.click("Sign in in the browser")
	h.until("the sign-in, with the file's client", func() bool {
		fo.mu.Lock()
		defer fo.mu.Unlock()
		return len(fo.clients) == 1 && fo.clients[0] == core.OAuthClient{ID: "123-abc.apps.googleusercontent.com", Secret: "GOCSPX-s3cret"}
	})
}

// Thunderbird's verified client signs Gmail in with nothing to fill in, under a notice of what it means.
func TestOnboardingPublicClient(t *testing.T) {
	h, _ := withAccount(t)
	fo := &fakeOAuth{flows: map[string]chan flowResult{}}
	h.app.oauth = fo
	gmail, _ := auth.ByID("gmail")
	pub := gmail.OAuth.Public
	if pub == nil {
		t.Fatal("Gmail offers no public client")
	}
	h.app.openAddAccount()
	h.click("Gmail")
	h.fill("Email address", "me@gmail.com")
	h.click("Sign in with browser")
	h.click("Thunderbird's public client")
	h.see("Before you use it")
	h.see("Phygital Mail is not affiliated with Mozilla")
	if h.tt.HasText("Drop the downloaded client_secret_….json here") {
		t.Fatal("the own client's file row shows for Thunderbird's client")
	}
	h.click("Sign in in the browser")
	h.until("the sign-in, with Thunderbird's client", func() bool {
		fo.mu.Lock()
		defer fo.mu.Unlock()
		return len(fo.clients) == 1 && fo.clients[0] == core.OAuthClient{ID: pub.ID, Secret: pub.Secret}
	})
}

func TestAddAccountSheet(t *testing.T) {
	plaintext(t)
	h, _ := withAccount(t)
	h.app.openAddAccount()
	h.see("Add account")
	h.clickOther()
	h.fill("Email address", "second@example.com")
	h.manualServers()
	h.fill("Password", "secret")
	h.click("Connect")
	h.see("Connected")
	o := h.app.addAccount
	b := o.confetti
	if b == nil {
		t.Fatal("no confetti on success")
	}
	h.tt.Frame()
	if o.confetti != b || !b.launched {
		t.Fatalf("confetti %p (launched %v), want %p launched", o.confetti, b.launched, b)
	}
	h.advance(confettiLife)
	h.tt.Frame()
	if o.confetti != nil {
		t.Fatal("confetti still in the air after its life")
	}
	h.fill("Sender name", "Second") // the pieces never covered the form
	h.click("Done")
	h.until("the new account's settings", func() bool { return h.app.route.Page == PageSettings })
	if h.app.addAccount != nil {
		t.Fatal("sheet still open")
	}
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil || len(accs) != 2 {
		t.Fatalf("accounts %+v, %v", accs, err)
	}
	var added core.Account
	for _, a := range accs {
		if a.Email == "second@example.com" {
			added = a
		}
	}
	if want := "account:" + strconv.FormatInt(added.ID, 10); added.ID == 0 || h.app.route.Settings != want || added.Name != "Second" || added.Sync != (core.SyncRange{Limit: 500}) {
		t.Fatalf("route %+v, added %+v", h.app.route, added)
	}
}

// toDone takes the first-run onboarding through the check of a new account
// on fake servers, to the done page.
func (h *harness) toDone(email string) *onboarding {
	h.t.Helper()
	o := h.firstRun()
	h.clickOther()
	h.fill("Email address", email)
	h.manualServers()
	h.fill("Password", "secret")
	h.click("Connect")
	h.see("Connected")
	h.fill("Sender name", "Saved Name")
	return o
}

func TestOnboardingSaveDisablesEdits(t *testing.T) {
	plaintext(t)
	h := newHarness(t)
	o := h.toDone("new@example.com")
	release := make(chan struct{})
	add := o.add
	o.add = func(ctx context.Context, in core.AccountInput) (core.Account, error) {
		<-release
		return add(ctx, in)
	}
	h.click("Get started")
	h.until("saving", func() bool { return o.adding })
	h.click("Sender name")
	h.typeText("Changed")
	if o.name != "Saved Name" {
		t.Fatalf("name edited while saving: %q", o.name)
	}
	close(release)
	h.until("the mail page", func() bool { return h.app.route.Page == PageMail })
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil || len(accs) != 1 || accs[0].Name != "Saved Name" {
		t.Fatalf("accounts %+v, %v", accs, err)
	}
}

// The range chosen is saved with the account, in one write: a sync started
// by the add never sees the default first.
func TestOnboardingSyncRangeRetry(t *testing.T) {
	plaintext(t)
	h := newHarness(t)
	o := h.toDone("new@example.com")
	o.sync = core.SyncRange{Months: 3}
	adds, fails := 0, 1
	add := o.add
	o.add = func(ctx context.Context, in core.AccountInput) (core.Account, error) {
		adds++
		if in.Sync == nil || *in.Sync != (core.SyncRange{Months: 3}) {
			t.Errorf("added with %+v", in.Sync)
		}
		if fails > 0 {
			fails--
			return core.Account{}, errors.New("boom")
		}
		return add(ctx, in)
	}
	h.click("Get started")
	h.see("Something went wrong: boom")
	if h.app.route.Page != PageOnboarding || o.step != stepDone {
		t.Fatalf("finished after a failed add: route %+v, step %d", h.app.route, o.step)
	}
	h.click("Retry")
	h.until("the mail page", func() bool { return h.app.route.Page == PageMail })
	accs, err := h.env.Svc.ListAccounts(context.Background())
	if err != nil || len(accs) != 1 || accs[0].Sync != (core.SyncRange{Months: 3}) || adds != 2 {
		t.Fatalf("accounts %+v, %v, %d adds", accs, err, adds)
	}
}

func TestOnboardingSettingsErrors(t *testing.T) {
	h := newHarness(t)
	h.firstRun()
	h.clickOther()
	h.fill("Email address", "new@example.com")
	h.fill("Password", "secret")
	h.click("Connect")
	h.see("The server settings are wrong: no IMAP server")
	h.see("Enter the server address under Set up servers manually")
	h.click("Set up servers manually")
	h.fill("IMAP server", "127.0.0.1")
	h.fill("SMTP server", "127.0.0.1")
	h.fill("IMAP port", "99999")
	h.click("Connect")
	h.see("The server settings are wrong: IMAP port “99999” is not valid")
	h.see("A port is a number from 1 to 65535, such as 993 or 465")
	for _, s := range h.tt.Texts() {
		if strings.Contains(s, "required") || strings.Contains(s, "range") {
			t.Fatalf("raw core error shown: %q", s)
		}
	}
}

func TestOnboardingDetectedBadgeInInput(t *testing.T) {
	h := newHarness(t)
	h.firstRun()
	h.fill("Email address", "x@qq.com")
	h.advance(debounce)
	h.see("Recognized: QQ Mail")
	h.tt.Advance(2 * theme.MotionFast)
	in, ok1 := h.tt.Find("Email address")
	badge, ok2 := h.tt.Find("Recognized: QQ Mail")
	if !ok1 || !ok2 {
		t.Fatalf("input %v, badge %v", ok1, ok2)
	}
	if in.H != 34 {
		t.Fatalf("email input is %v high, want 34 inside its 36-high frame", in.H)
	}
	if badge.X < in.X+in.W || badge.Y < in.Y || badge.Y+badge.H > in.Y+in.H {
		t.Fatalf("badge %v is not trailing the input %v", badge, in)
	}
	// The row around them draws the box: its right border sits just past the badge.
	img, want, found := h.tt.Image(), theme.Light().Ring.SRGB(), false // focused after the fill
	y := int(badge.Y + badge.H/2)
	for x := int(badge.X + badge.W); x < int(badge.X+badge.W)+24 && !found; x++ { // the badge's and the box's padding
		got := img.RGBAAt(x, y)
		found = max(diff(got.R, want.R), diff(got.G, want.G), diff(got.B, want.B)) <= 4
	}
	if !found {
		t.Fatal("no input border right of the badge")
	}
}

func TestOnboardingDoneBadgeUsesSuccessTokens(t *testing.T) {
	plaintext(t)
	h := newHarness(t)
	h.toDone("done@example.com")
	title, ok := h.tt.Find("Connected")
	if !ok {
		t.Fatal("no done title")
	}
	img, want := h.tt.Image(), theme.Light().SuccessBg.SRGB()
	found := false
	for x := int(title.X) - theme.DoneBadge - 12; x < int(title.X) && !found; x++ { // the badge is left of the title
		for y := int(title.Y) - 12; y < int(title.Y)+30 && !found; y++ {
			got := img.RGBAAt(x, y)
			found = max(diff(got.R, want.R), diff(got.G, want.G), diff(got.B, want.B)) <= 4
		}
	}
	if !found {
		t.Fatal("no SuccessBg badge left of the done title")
	}
}

func TestOnboardingManualLabels(t *testing.T) {
	h := newHarness(t)
	h.firstRun()
	h.clickOther()
	if _, open := h.tt.Find("IMAP server"); !open {
		h.click("Set up servers manually")
	}
	h.see("IMAP server")
	if _, ok := h.tt.Find("Port"); !ok {
		t.Fatalf("no bare Port label: %q", h.tt.Texts())
	}
}

func TestOnboardingEmailRowRingsOnFocus(t *testing.T) {
	h := newHarness(t)
	h.firstRun()
	h.click("Email address")
	h.tt.Advance(2 * theme.MotionFast)
	in, _ := h.tt.Find("Email address")
	img, want := h.tt.Image(), theme.Light().Ring.SRGB()
	y, found := int(in.Y+in.H/2), false
	for x := int(in.X) - 16; x < int(in.X) && !found; x++ { // the row's left border, left of its padding
		got := img.RGBAAt(x, y)
		found = max(diff(got.R, want.R), diff(got.G, want.G), diff(got.B, want.B)) <= 4
	}
	if !found {
		t.Fatal("focused email row has no ring-coloured border")
	}
}

func TestOnboardingFeishuLarkTile(t *testing.T) {
	h := newHarness(t)
	o := h.firstRun()
	h.click(i18n.T("onboarding.more_providers"))
	h.see("Feishu/Lark Mail")
	if lark, _ := auth.ByID("lark"); listed(lark) {
		t.Fatal("Lark has a tile of its own")
	}
	h.click("Feishu/Lark Mail")
	h.see("Feishu/Lark Mail")
	if o.prov.ID != "feishu" || o.imapHost != "imap.feishu.cn" {
		t.Fatalf("tile chose %s on %s", o.prov.ID, o.imapHost)
	}
	lark, _ := auth.ByID("lark")
	o.email = "a@corp.example"
	o.found(lark, o.email)
	if o.prov.ID != "lark" || o.imapHost != "imap.larksuite.com" || o.smtpHost != "smtp.larksuite.com" {
		t.Fatalf("a Lark address left %s on %s/%s", o.prov.ID, o.imapHost, o.smtpHost)
	}
	h.see("Lark Mail")

	feishu, _ := auth.ByID("feishu")
	o.smtpHost = "smtp.custom.example"
	o.found(feishu, o.email)
	if o.prov.ID != "lark" || o.imapHost != "imap.larksuite.com" || o.smtpHost != "smtp.custom.example" {
		t.Fatalf("edited servers were replaced: %s on %s/%s", o.prov.ID, o.imapHost, o.smtpHost)
	}
}

func TestOnboardingFeishuLarkTileAfterDetection(t *testing.T) {
	h := newHarness(t)
	o := h.firstRun()
	lark, _ := auth.ByID("lark")
	o.email = "a@corp.example"
	o.found(lark, o.email) // detected on the pick screen
	h.click(i18n.T("onboarding.more_providers"))
	h.click("Feishu/Lark Mail")
	if o.prov.ID != "lark" || o.imapHost != "imap.larksuite.com" {
		t.Fatalf("tile chose %s on %s for a Lark address", o.prov.ID, o.imapHost)
	}
}

func TestOnboardingOtherTileFillsDetectedServers(t *testing.T) {
	h := newHarness(t)
	o := h.firstRun()
	h.clickOther()
	o.email = "a@corp.example"

	// A blind guess leaves the manual fields empty.
	o.detectedSrc = auth.SourceGuess
	o.found(auth.Provider{ID: "other", Entries: auth.IMAPSMTP(auth.Server{Host: "imap.corp.example", Port: 993, Security: core.SecurityTLS},
		auth.Server{Host: "smtp.corp.example", Port: 465, Security: core.SecurityTLS}, "password")}, o.email)
	if o.imapHost != "" || o.smtpHost != "" {
		t.Fatalf("guess filled manual hosts: %q / %q", o.imapHost, o.smtpHost)
	}

	// An MX-detected corporate host fills the manual fields unless edited.
	o.detectedSrc = auth.SourceMX
	o.found(auth.Provider{ID: "other", Entries: auth.IMAPSMTP(auth.Server{Host: "imap.icoremail.net", Port: 993, Security: core.SecurityTLS},
		auth.Server{Host: "smtp.icoremail.net", Port: 465, Security: core.SecurityTLS}, "password")}, o.email)
	if o.imapHost != "imap.icoremail.net" || o.smtpHost != "smtp.icoremail.net" || !o.manual {
		t.Fatalf("MX hosts not filled: %q / %q (manual=%v)", o.imapHost, o.smtpHost, o.manual)
	}

	o.smtpHost = "smtp.custom.example"
	o.found(auth.Provider{ID: "other", Entries: auth.IMAPSMTP(auth.Server{Host: "imap.qiye.aliyun.com", Port: 993, Security: core.SecurityTLS},
		auth.Server{Host: "smtp.qiye.aliyun.com", Port: 465, Security: core.SecurityTLS}, "password")}, o.email)
	if o.imapHost != "imap.icoremail.net" || o.smtpHost != "smtp.custom.example" {
		t.Fatalf("edited servers were replaced: %q / %q", o.imapHost, o.smtpHost)
	}
}

// The password must not go to the servers found for the address typed before.
func TestOnboardingOtherTileClearsServersOfPreviousAddress(t *testing.T) {
	h := newHarness(t)
	o := h.firstRun()
	h.clickOther()

	o.email = "a@corp.example"
	o.detectedSrc = auth.SourceMX
	o.found(auth.Provider{ID: "other", Entries: auth.IMAPSMTP(auth.Server{Host: "c3.icoremail.net", Port: 993, Security: core.SecurityTLS},
		auth.Server{Host: "c3.icoremail.net", Port: 465, Security: core.SecurityTLS}, "password")}, o.email)

	o.email = "a@corp.example.cn"
	o.detectedSrc = auth.SourceGuess
	o.found(auth.Provider{ID: "other", Entries: auth.IMAPSMTP(auth.Server{Host: "imap.corp.example.cn", Port: 993, Security: core.SecurityTLS},
		auth.Server{Host: "smtp.corp.example.cn", Port: 465, Security: core.SecurityTLS}, "password")}, o.email)
	if o.imapHost != "" || o.smtpHost != "" || imapOf(o.prov).Host != "" {
		t.Fatalf("kept the previous address's servers: %q / %q", o.imapHost, o.smtpHost)
	}
	if o.imapPort != "993" || o.smtpPort != "465" || o.imapSec != core.SecurityTLS || o.smtpSec != core.SecurityTLS {
		t.Fatalf("defaults not restored: %s %s / %s %s", o.imapPort, o.imapSec, o.smtpPort, o.smtpSec)
	}

	// With nothing filled in, a guess leaves what the user chose alone.
	o.imapPort = "143"
	o.email = "a@other.example"
	o.found(auth.Provider{ID: "other", Entries: auth.IMAPSMTP(auth.Server{Host: "imap.other.example", Port: 993, Security: core.SecurityTLS},
		auth.Server{Host: "smtp.other.example", Port: 465, Security: core.SecurityTLS}, "password")}, o.email)
	if o.imapPort != "143" {
		t.Fatalf("guess replaced the edited port: %s", o.imapPort)
	}
}

// Connecting before the new address's detection finished must wait for it.
func TestOnboardingOtherTileConnectWaitsForDetection(t *testing.T) {
	h := newHarness(t)
	o := h.firstRun()
	h.clickOther()

	o.email, o.secret = "a@corp.example", "secret"
	o.detectedSrc = auth.SourceMX
	o.found(auth.Provider{ID: "other", Entries: auth.IMAPSMTP(auth.Server{Host: "stale.invalid", Port: 993, Security: core.SecurityTLS},
		auth.Server{Host: "stale.invalid", Port: 465, Security: core.SecurityTLS}, "password")}, o.email)

	o.email = "a@no-mx.invalid"
	o.connect()
	h.until("detected", func() bool { return o.detectedFor == o.email })
	if o.imapHost != "" || o.smtpHost != "" {
		t.Fatalf("connected with the previous address's servers: %q / %q", o.imapHost, o.smtpHost)
	}
	if o.invalid == "" {
		t.Fatal("no servers left, but the check was not refused")
	}
}

// SRV finds IMAP and SMTP apart: the same IMAP host says nothing about SMTP.
func TestOnboardingOtherTileAppliesServersWithSameIMAPHost(t *testing.T) {
	h := newHarness(t)
	o := h.firstRun()
	h.clickOther()

	imap := auth.Server{Host: "mail.example", Port: 993, Security: core.SecurityTLS}
	o.email = "a@one.example"
	o.detectedSrc = auth.SourceSRV
	o.found(auth.Provider{ID: "other", Entries: auth.IMAPSMTP(imap, auth.Server{Host: "smtp.one.example", Port: 465, Security: core.SecurityTLS}, "password")}, o.email)

	two := auth.Server{Host: "smtp.two.example", Port: 587, Security: core.SecurityStartTLS}
	o.email = "a@two.example"
	o.found(auth.Provider{ID: "other", Entries: auth.IMAPSMTP(imap, two, "password")}, o.email)
	if o.smtpHost != two.Host || o.smtpPort != "587" || o.smtpSec != two.Security {
		t.Fatalf("kept the previous address's SMTP: %s:%s %s", o.smtpHost, o.smtpPort, o.smtpSec)
	}

	// The same servers again leave an edited port alone.
	o.imapPort = "1993"
	o.found(auth.Provider{ID: "other", Entries: auth.IMAPSMTP(imap, two, "password")}, o.email)
	if o.imapPort != "1993" {
		t.Fatalf("same servers replaced the edited port: %s", o.imapPort)
	}
}

// The username found for the address before goes with it; one the user typed stays.
func TestOnboardingOtherTileUsernameFollowsDetection(t *testing.T) {
	o := &onboarding{step: stepPassword, prov: otherProvider, email: "a@web.de"}
	o.setServers(otherProvider)
	found := otherProvider
	found.Entries = auth.IMAPSMTP(auth.Server{Host: "imap.web.de", Port: 993, Security: core.SecurityTLS}, auth.Server{Host: "smtp.web.de", Port: 465, Security: core.SecurityTLS}, "password")
	o.detectedSrc = auth.SourceDomain

	found.Username = "a"
	o.found(found, "a@web.de")
	if o.username != "a" {
		t.Fatalf("username = %q, want a", o.username)
	}
	o.imapPort = "1143"
	found.Username = "b"
	o.found(found, "b@web.de") // same servers
	if o.username != "b" {
		t.Fatalf("username = %q, want b", o.username)
	}
	if o.imapPort != "1143" {
		t.Fatalf("imap port = %q, a new username must not reset it", o.imapPort)
	}
	o.username = "typed"
	found.Username = "c"
	o.found(found, "c@web.de")
	if o.username != "typed" {
		t.Fatalf("username = %q, want what was typed", o.username)
	}
}

// Fastmail has a tile; its sign-in is IMAP and SMTP with an app password,
// and JMAP's API token is asked for only once the server form picks JMAP.
func TestOnboardingFastmailSignsInToIMAP(t *testing.T) {
	fm, ok := auth.ByID("fastmail")
	if !ok || !listed(fm) {
		t.Fatalf("fastmail: in table %v, has a tile %v", ok, listed(fm))
	}
	h := newHarness(t)
	o := h.firstRun()
	o.email = "a@fastmail.com"
	o.choose(fm)
	if o.imapHost != "imap.fastmail.com" || o.smtpHost != "smtp.fastmail.com" || o.secretName() != "App password" {
		t.Fatalf("servers %s / %s, secret %q", o.imapHost, o.smtpHost, o.secretName())
	}
}

// A second account added from the sheet opens on its own settings page with
// Default sending account off and operable: the first account keeps the default until
// the user turns it on.
func TestAddAccountSheetNewAccountOffersDefaultSender(t *testing.T) {
	plaintext(t)
	h, first := withAccount(t)
	h.app.openAddAccount()
	h.clickOther()
	h.fill("Email address", "second@example.com")
	h.manualServers()
	h.fill("Password", "secret")
	h.click("Connect")
	h.see("Connected")
	h.click("Done")
	h.until("the new account's settings", func() bool { return h.app.route.Page == PageSettings })
	var added core.Account
	h.until("the new account listed", func() bool {
		for _, acc := range h.app.accounts {
			if acc.Email == "second@example.com" {
				added = acc
			}
		}
		return added.ID != 0
	})
	h.until("its settings page", func() bool { _, ok := h.tt.Access("Default sending account"); return ok })
	info, _ := h.tt.Access("Default sending account")
	if info.Checked || info.Disabled || added.IsDefault || added.ReceiveOnly {
		t.Fatalf("the default-sender switch: %+v, account %+v", info, added)
	}
	h.click("Default sending account")
	h.until("the new account is the default", func() bool { return h.account(added.ID).IsDefault && !h.account(first.ID).IsDefault })
	h.until("the switch on and spent", func() bool {
		info, _ := h.tt.Access("Default sending account")
		return info.Checked && info.Disabled
	})
}

// The pick step is the design's: Continue beside the address field, and the
// import link on the line of Other mail server, under the providers.
func TestOnboardingPickStepRows(t *testing.T) {
	h := newHarness(t)
	h.firstRun()
	h.see(i18n.T("onboarding.pick.question"))
	field, ok1 := h.tt.Find("Email address")
	next, ok2 := h.tt.Find("Continue")
	if !ok1 || !ok2 || next.X < field.X+field.W || next.Y > field.Y+field.H || next.Y+next.H < field.Y {
		t.Errorf("Continue %v (found %v) is not beside the address field %v (found %v)", next, ok2, field, ok1)
	}
	other, ok1 := h.tt.Find(i18n.T("onboarding.other_server"))
	imp, ok2 := h.tt.Find("Import accounts…")
	if !ok1 || !ok2 || imp.X < other.X+other.W || imp.Y > other.Y+other.H || imp.Y+imp.H < other.Y {
		t.Errorf("the import link %v (found %v) is not on the line of %v (found %v)", imp, ok2, other, ok1)
	}
}

// A failed check ends in its way on at the foot of the card, on the right:
// the servers, then the sign-in again as the main action.
func TestOnboardingCheckFailureActionsFootTheCard(t *testing.T) {
	plaintext(t)
	h := newHarness(t)
	h.firstRun()
	h.fill("Email address", "x@qq.com")
	h.advance(debounce)
	h.see("Recognized: QQ Mail")
	h.click("Continue")
	h.see("Authorization code")
	h.manualServers()
	h.fill("Authorization code", "wrong")
	h.click("Connect")
	h.see("Couldn't connect")
	last, ok1 := h.tt.Find("Waiting for the step above")
	manual, ok2 := h.tt.Find("Set up servers manually")
	retype, ok3 := h.tt.Find("Re-enter the Authorization code")
	if !ok1 || !ok2 || !ok3 {
		t.Fatalf("last step %v, manual %v, retype %v in %q", ok1, ok2, ok3, h.tt.Texts())
	}
	if manual.Y < last.Y+last.H || retype.Y < last.Y+last.H || manual.X+manual.W > retype.X {
		t.Errorf("actions manual %v, retype %v are not in order under the steps (last %v)", manual, retype, last)
	}
	if got, want := retype.X+retype.W, last.X+last.W; math.Abs(float64(got-want)) > 1 { // the steps' text fills the card's width
		t.Errorf("the actions end at %v, the steps at %v", got, want)
	}
}

// The setup window lists the popular providers first; the others wait behind
// More providers, and Fewer providers hides them again.
func TestOnboardingMoreProviders(t *testing.T) {
	h := newHarness(t)
	h.firstRun()
	h.see("Gmail")
	if h.tt.HasText("QQ Mail") {
		t.Fatal("QQ Mail shows before More providers")
	}
	h.click(i18n.T("onboarding.more_providers"))
	h.see("QQ Mail")
	h.click(i18n.T("onboarding.fewer_providers"))
	h.until("QQ Mail hidden again", func() bool { return !h.tt.HasText("QQ Mail") })
}

// clickOther opens manual setup: the setup window's Other mail server link,
// or the add-account sheet's Other Mail tile.
func (h *harness) clickOther() {
	h.t.Helper()
	if h.tt.HasText(i18n.T("onboarding.other_server")) {
		h.click(i18n.T("onboarding.other_server"))
		return
	}
	h.click("Other Mail")
}
