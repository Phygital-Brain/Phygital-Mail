package app

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/ai"
	"github.com/Phygital-Brain/phygital-mail/core/auth"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/core/events"
	"github.com/Phygital-Brain/phygital-mail/core/plugins"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
	"github.com/emersion/go-imap/v2"
)

// shotEnv is a mail harness shaped like the design's sample data: two accounts,
// today = Fri 10/09 10:00 (the fake clock), a fake model service.
type shotEnv struct {
	*harness
	you, work core.Account
	llm       *coretest.LLM
	design    bool             // shotDesignMail's: threads, labels and gists as the design draws them
	gists     map[int64]string // a folded message's AI gist, by message
}

func day(m, d, hh, mm int) time.Time {
	return time.Date(2026, time.Month(m), d, hh, mm, 0, 0, time.Local)
}

// putSeen is put with the \Seen flag.
func (h *harness) putSeen(acc core.Account, folder string, raw []byte) {
	h.t.Helper()
	if _, err := h.env.IMAP(acc.ID).User.Append(folder, bytes.NewReader(raw), &imap.AppendOptions{Flags: []imap.Flag{imap.FlagSeen}}); err != nil {
		h.t.Fatal(err)
	}
}

// shotMail seeds the design's inbox. set adjusts the settings (summary and
// quick replies are on unless it turns them off).
func shotMail(t *testing.T, set func(*core.Settings)) *shotEnv { return shotMailWith(t, set, false) }

// shotDesignMail is shotMail with the reader's states the design draws on its
// main artboards: the proposal a thread of three, a long thread under a
// history card, labels on the rows, the folded messages' gists.
func shotDesignMail(t *testing.T, set func(*core.Settings)) *shotEnv {
	return shotMailWith(t, set, true)
}

func shotMailWith(t *testing.T, set func(*core.Settings), design bool) *shotEnv {
	t.Helper()
	s := &shotEnv{design: design}
	h := newHarnessWith(t, nil, func(e *coretest.Env) {
		s.you, s.work = addQQ(t, e, "you@example.com"), e.AddAccount(t, "work@company.example")
		def := true // the second account took the default
		if _, err := e.Svc.UpdateAccount(context.Background(), s.you.ID, core.AccountPatch{IsDefault: &def}); err != nil {
			t.Fatal(err)
		}
		s.llm = e.LLM(t)
		t.Cleanup(s.llm.Release)
		st, err := e.Svc.GetSettings(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		st.Summary, st.QuickReplies = true, true
		if design {
			st.AutoLabel = false // the labels are put by hand: the classifier would take the scripted model turns
		}
		if set != nil {
			set(&st)
		}
		if _, err := e.Svc.SetSettings(context.Background(), st); err != nil {
			t.Fatal(err)
		}
	})
	s.harness = h
	h.until("the mail page", func() bool { return h.app.loaded && h.app.route.Page == PageMail })
	h.resize(1440, 900)
	h.advance(time.Hour) // 10:00
	you, work := s.you, s.work
	m := func(from, subj, body, id string, when time.Time, o ...coretest.MsgOption) []byte {
		return coretest.Msg(from, you.Email, subj, body, append([]coretest.MsgOption{coretest.MessageID(id), coretest.Date(when)}, o...)...)
	}
	flightHTML := `<p>Dear passenger,</p><p>Your flight NW 1858 departs tomorrow at 14:20.</p>` + strings.Repeat(`<img src="https://img.northwind.example/p.png">`, 3)
	h.put(you, "INBOX", m("Code Host <noreply@codehost.example>", "[Code Host] Your sign-in code", "Someone is trying to sign in to your account. Your code is 482913, valid for 10 minutes.", "otp@x", day(10, 9, 9, 41)))
	h.put(you, "INBOX", m("Northwind Airlines <checkin@northwind.example>", "Check-in reminder: NW 1858 Shanghai → Chengdu", "Your flight departs tomorrow at 14:20. Online check-in is now open.", "fl@x", day(10, 9, 8, 15), coretest.HTML(flightHTML)))
	lena := []coretest.MsgOption{coretest.Attachment("Q4-proposal.pdf", "application/pdf", make([]byte, 218*1024*3/4))}
	if design {
		lena = append(lena, coretest.InReplyTo("alex@x"))
		h.putDesignThreads(you, m)
	}
	h.putSeen(you, "INBOX", m("Lena Fischer <lena@partner.example>", "Q4 partnership proposal",
		"Hi,\n\nFollowing up on our call last week, I put together a draft proposal for the Q4 partnership. The main points are a shared launch in November and a joint webinar.\n\nCould you take a look and let me know by Friday whether the timeline works on your side?\n\nBest, Lena",
		"lena@x", day(10, 8, 21, 3), lena...))
	h.putSeen(you, "INBOX", m("Finance <finance@company.example>", "October expense report approved", "Your October travel expense report has been approved. The payment arrives within 3 business days.", "fin@x", day(10, 5, 11, 0)))
	h.putSeen(you, "INBOX", m("Acme Cloud <billing@acme.example>", "Your receipt for October", "Thanks for your payment. Amount: [AMOUNT]", "acme@x", day(10, 2, 9, 0)))
	h.putSeen(you, "Sent", coretest.Msg("Me <you@example.com>", "Lena Fischer <lena@partner.example>", "Re: proposal timeline", "Sounds good. Let us aim to finalize the proposal by Friday.", coretest.MessageID("sent@x"), coretest.Date(day(10, 3, 10, 0))))
	h.putSeen(work, "Archive", coretest.Msg("Mark Chen <mark@partner.example>", work.Email, "Partnership proposal — revised deck", "Attached is the revised proposal deck with the pricing.", coretest.MessageID("mark@x"), coretest.Date(day(9, 28, 15, 0))))
	for _, f := range []string{"Projects/Q4/Contracts", "Projects/Q4/Invoices", "Projects/Expenses"} { // the design's nested folders
		if err := h.env.IMAP(work.ID).User.Create(f, nil); err != nil {
			t.Fatal(err)
		}
	}
	h.put(work, "Projects/Q4/Contracts", coretest.Msg("Mark Chen <mark@partner.example>", work.Email, "Final contract", "Please find the final contract attached.", coretest.MessageID("contract@x"), coretest.Date(day(10, 7, 16, 0))))
	h.syncNow(you)
	h.syncNow(work)
	h.waitMail("the sample mail", func() bool {
		return h.tt.HasText("Q4 partnership proposal") && h.tt.HasText("Your receipt for October")
	})
	if design {
		s.labelDesignMail()
	}
	return s
}

// putDesignThreads puts the proposal's two earlier messages and the long
// thread, before the proposal that answers them (m builds a message to you).
func (h *harness) putDesignThreads(you core.Account, m func(from, subj, body, id string, when time.Time, o ...coretest.MsgOption) []byte) {
	lena, alex := "Lena Fischer <lena@partner.example>", "Alex Kim <alex@partner.example>"
	h.putSeen(you, "INBOX", m(lena, "Q4 partnership proposal", "Proposing a joint launch at the end of October. First draft attached.", "lena0@x", day(10, 2, 10, 0)))
	h.putSeen(you, "INBOX", m(alex, "Re: Q4 partnership proposal", "October is too tight for us. Could we move it to November?", "alex@x", day(10, 3, 15, 0), coretest.InReplyTo("lena0@x")))
	people := []string{"Mark Chen <mark@partner.example>", lena, alex, "Mark Chen <mark@partner.example>", lena, alex, "Mark Chen <mark@partner.example>", "Sofia Rossi <sofia@partner.example>"}
	notes := []string{"Legal finished reviewing the first draft of the agreement", "The webinar guest list has changed", "The budget sheet is updated, see attached", "Second draft of the press release, please comment", "Landing page copy is final", "Launch date still to be decided", "Contract terms confirmed", "Summing up where we are"}
	parent := ""
	for i, from := range people {
		id := fmt.Sprintf("long%d@x", i)
		body := notes[i] + "."
		if i == len(people)-1 {
			body = "Hi all,\n\nSumming up where we are so far, by area below. Each area names its owner: please confirm yours, and reply to this mail if anything is off.\n\nLaunch date: the second week of November. The exact day waits on the venue, and both sides kept some slack.\n\nNext step: please reply by Friday to confirm the parts you own."
		}
		opts := []coretest.MsgOption{}
		if parent != "" {
			opts = append(opts, coretest.InReplyTo(parent))
		}
		h.putSeen(you, "INBOX", m(from, "November joint launch: plan and owners", body, id, day(10, 1+i, 18, 40), opts...))
		parent = id
	}
}

// idOf is the inbox message whose text starts with phrase.
func (s *shotEnv) idOf(phrase string) int64 {
	h := s.harness
	h.t.Helper()
	inbox, err := h.env.Svc.ListMessages(context.Background(), core.View{Unified: "inbox"}, "", 200)
	if err != nil {
		h.t.Fatal(err)
	}
	i := slices.IndexFunc(inbox.Items, func(m core.MessageSummary) bool { return strings.Contains(m.Snippet, phrase) })
	if i < 0 {
		h.t.Fatalf("no message with %q among %d", phrase, len(inbox.Items))
	}
	return inbox.Items[i].ID
}

// labelDesignMail puts the design's labels on the rows, and the gists on the
// proposal's folded messages, which the reader asks the model for otherwise.
func (s *shotEnv) labelDesignMail() {
	h := s.harness
	ctx := context.Background()
	ids := map[string]int64{} // by a phrase of the message's start
	for _, phrase := range []string{"code is 482913", "Online check-in is now open", "Proposing a joint launch", "October is too tight", "Following up on our call", "Summing up where we are", "expense report has been approved", "Second draft of the press release", "Landing page copy is final", "Launch date still to be decided", "Contract terms confirmed"} {
		ids[phrase] = s.idOf(phrase)
	}
	labels, err := h.env.Svc.ListLabels(ctx)
	if err != nil {
		h.t.Fatal(err)
	}
	named := map[string]int64{}
	for _, l := range labels {
		named[l.Slug] = l.ID
	}
	for name, in := range map[string]core.LabelInput{
		"q4":      {Name: "Q4 Project", Color: "violet", Icon: "briefcase-4"},
		"expense": {Name: "Expenses", Color: "pink", Icon: "money-dollar-circle"},
	} {
		l, err := h.env.Svc.CreateLabel(ctx, in)
		if err != nil {
			h.t.Fatal(err)
		}
		named[name] = l.ID
	}
	for _, put := range []struct {
		phrase string
		labels []string
	}{
		{"code is 482913", []string{"otp"}},
		{"Online check-in is now open", []string{"travel", "calendar", "order"}}, // not notice: core gives a notice no quick replies
		{"Following up on our call", []string{"q4"}},
		{"Summing up where we are", []string{"q4"}},
		{"expense report has been approved", []string{"expense", "notice"}},
	} {
		for _, slug := range put.labels {
			if err := h.env.Svc.SetLabel(ctx, []int64{ids[put.phrase]}, named[slug], true); err != nil {
				h.t.Fatal(err)
			}
		}
	}
	s.gists = map[int64]string{
		ids["Proposing a joint launch"]:          "Proposing a joint launch at the end of October, first draft attached",
		ids["October is too tight"]:              "October is too tight, suggests moving to November",
		ids["Second draft of the press release"]: "Second draft of the press release, please comment",
		ids["Landing page copy is final"]:        "Landing page copy is final",
		ids["Launch date still to be decided"]:   "Launch date still to be decided",
		ids["Contract terms confirmed"]:          "Contract terms confirmed",
	}
	s.app.mail.reader.gistFn = func(_ context.Context, id int64) (string, error) { return s.gists[id], nil }
	h.waitMail("the labels", func() bool { return h.app.mail.sectionShown("labels") })
}

// addQQ adds the default account as a QQ mailbox on fake servers, so its
// settings show QQ's logo and meta as the design does.
func addQQ(t *testing.T, e *coretest.Env, email string) core.Account {
	t.Helper()
	ih, ip, sh, sp, user, pass := e.StartServers(t)
	acc, err := e.Svc.AddAccount(context.Background(), core.AccountInput{Email: email, Name: "you", Username: user, Password: pass, IsDefault: true,
		Receiving: core.Server{Host: ih, Port: ip, Security: core.SecurityNone}, Sending: core.Server{Host: sh, Port: sp, Security: core.SecurityNone}, Provider: "qq"})
	if err != nil {
		t.Fatal(err)
	}
	return acc
}

// shotDrafts adds the design's three drafts and opens the drafts folder.
func (s *shotEnv) shotDrafts() {
	h := s.harness
	if err := h.env.IMAP(s.you.ID).User.Create("Drafts", nil); err != nil {
		h.t.Fatal(err)
	}
	h.syncNow(s.you)
	for _, d := range []struct{ to, subj, html string }{
		{"", "", "<p>Weekly meeting notes: launch date, webinar agenda, budget…</p>"},
		{"Finance <finance@company.example>", "Travel expenses: extra receipts", "<p>Attached are the hotel invoices for the October trip.</p>"},
		{"Lena Fischer <lena@partner.example>", "Re: Q4 partnership proposal", "<p>Hi Lena,</p><p>Thank you for the proposal. November works well for us; would it be possible to move the webinar back by one week?</p><p>Best,</p>"},
	} {
		dr, err := h.env.Svc.NewDraft(context.Background(), s.you.ID, "new", 0)
		if err != nil {
			h.t.Fatal(err)
		}
		dr.Subject, dr.HTML = d.subj, d.html
		if d.to != "" {
			dr.To = []string{d.to}
		}
		if _, err = h.env.Svc.SaveDraft(context.Background(), dr); err != nil {
			h.t.Fatal(err)
		}
	}
	f := h.folderOf(s.you, "drafts")
	h.post(func() { h.app.navigate(Route{Page: PageMail, View: core.View{FolderID: f.ID}}) })
	h.see("Travel expenses: extra receipts")
}

// shotInstall installs a plugin made on the spot; grant also approves its
// permissions and enables it.
func shotInstall(t *testing.T, h *harness, name, manifest, index string, grant bool) {
	t.Helper()
	dir := t.TempDir()
	for f, body := range map[string]string{"plugin.json": manifest, "index.ts": index} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	if _, err := h.env.Svc.InstallPlugin(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if !grant {
		return
	}
	if err := h.env.Svc.GrantPermission(ctx, name); err != nil {
		t.Fatal(err)
	}
	if err := h.env.Svc.SetPluginEnabled(ctx, name, true); err != nil {
		t.Fatal(err)
	}
}

// shotDescs are the design's plugin descriptions.
var shotDescs = map[string]string{"flight-cards": "Shows a trip card on flight mail", "attachment-check": "Checks for missing attachments before sending"}

// shotPlugin installs an enabled plugin with a card on the messages whose
// subject has match.
func shotPlugin(t *testing.T, h *harness, name, match, card string) {
	t.Helper()
	shotInstall(t, h, name, fmt.Sprintf(`{"name":%q,"version":"0.1.0","description":%q,"main":"index.ts","permissions":{"mail":["read"]}}`, name, shotDescs[name]),
		fmt.Sprintf(`export default function (ctx: any) { ctx.cards.register({ match: (m: any) => m.subject.includes(%q), render: (m: any) => (%s) }) }`, match, card), true)
}

// TestShots writes screenshots named after the design's artboards to
// $PHYGITAL_MAIL_SHOTS, to compare with them by eye. Skipped unless the variable is set.
func TestShots(t *testing.T) {
	dir := os.Getenv("PHYGITAL_MAIL_SHOTS")
	if dir == "" {
		t.Skip("PHYGITAL_MAIL_SHOTS not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(h *harness, dir, name string) {
		h.t.Helper()
		h.tt.Advance(2 * theme.MotionBase)
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, h.tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	dark := os.Getenv("PHYGITAL_MAIL_SHOTS_DARK") // also each shot in dark mode, there (the design has no dark artboards)
	if dark != "" {
		if err := os.MkdirAll(dark, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// The app's theme is a setting (dark by default): a shot is taken light in
	// dir and, with PHYGITAL_MAIL_SHOTS_DARK, dark there.
	setTheme := func(h *harness, th string) {
		h.t.Helper()
		h.setSettings(func(st *core.Settings) { st.Theme = th })
		h.drain() // the saves' events land first, with the theme they carried
		h.advance(refreshEvery)
		h.setSettings(func(st *core.Settings) { st.Theme = th })
		h.tt.SetDark(th == "dark") // a redraw, as the app's own change gives
		h.tt.Frame()
	}
	shot := func(h *harness, name string) {
		h.t.Helper()
		setTheme(h, "light")
		h.tt.Frame()
		h.advance(refreshEvery)
		write(h, dir, name)
		if dark != "" {
			setTheme(h, "dark")
			h.advance(refreshEvery)
			write(h, dark, name)
			setTheme(h, "light")
		}
	}
	// quick turns quick replies on once the open message is there (they and the
	// summary would race for the scripted turns otherwise).
	quick := func(s *shotEnv) {
		s.setSettings(func(st *core.Settings) { st.QuickReplies = true })
		r := s.app.mail.reader
		m, _ := r.last()
		r.loadQuick(m.ID, false)
	}
	// openLena opens the proposal thread and waits for its summary and quick
	// replies (the fake model answers in the order scripted).
	openLena := func(s *shotEnv) {
		writeSkill(t, s.env, "brief") // the design's skill under More
		todo := "Needs your confirmation by Friday"
		if s.design { // the thread's digest, each step citing its message
			cite := func(phrase string) string { return fmt.Sprintf(` <mail id="%d"/>`, s.idOf(phrase)) }
			todo = "Reply by Friday to confirm whether November works"
			s.llm.Script(coretest.Turn{Text: []string{"- Lena proposed a joint launch at the end of October" + cite("Proposing a joint launch") + "\n- Alex said October is too tight and asked for November" + cite("October is too tight") +
				"\n- Lena sent a revised proposal: a joint launch in November plus a joint webinar (PDF attached)" + cite("Following up on our call") + "\nTODO: " + todo + "\n"}})
		} else {
			s.llm.Script(coretest.Turn{Text: []string{"- Lena sent a draft Q4 partnership proposal (PDF attached).\n- Main points: a joint launch in November and a joint webinar.\n- Needs your confirmation by Friday on whether the timeline works.\n"}})
		}
		s.click("Q4 partnership proposal")
		s.see(todo)
		s.llm.Script(coretest.Turn{Text: []string{`{"replies":[{"label":"Agree","html":"<p>Hi Lena, thanks for the proposal. November works for us, happy to move ahead.</p>"},{"label":"Agree with a change","html":"<p>Hi Lena, November works, but could we move the webinar one week later?</p>"},{"label":"Reply later","html":"<p>Hi Lena, thanks! I will review it with the team and get back to you by Friday.</p>"}]}`}})
		quick(s)
		s.see("Hi Lena, thanks! I will review it")
	}
	noQuick := func(st *core.Settings) { st.QuickReplies = false }
	t.Run("Aurora", func(t *testing.T) {
		s := shotDesignMail(t, noQuick)
		s.resize(1280, 820)
		s.see("Q4 partnership proposal")
		shot(s.harness, "AuroraList")
		s.app.mail.menuOpen = true
		shot(s.harness, "AuroraMenu")
		s.app.mail.menuOpen = false
		s.click("Q4 partnership proposal")
		s.see("3 messages")
		shot(s.harness, "AuroraRead")
		s.click("Back")
		s.see("Q4 partnership proposal")
		shot(s.harness, "AuroraListBack")
		r, _ := s.tt.Find("Sofia Rossi, Mark Chen, Alex Kim, Lena Fischer")
		s.tt.Move(r.X+r.W+300, r.Y+r.H/2) // over the row: its buttons
		s.tt.Frame()
		shot(s.harness, "AuroraHover")
	})
	t.Run("AuroraEmpty", func(t *testing.T) {
		h, _ := mailHarness(t, nil, "you@example.com")
		h.resize(1280, 820)
		h.see("Inbox zero")
		shot(h, "AuroraEmpty")
		for _, th := range []string{"light", "dark"} { // not through shot: its refresh would end the loading
			setTheme(h, th)
			h.post(func() { h.app.mail.list.loading = true })
			h.drain()
			h.tt.Frame()
			dir := dir
			if th == "dark" {
				dir = dark
			}
			if dir != "" {
				write(h, dir, "AuroraLoading")
			}
		}
	})
	t.Run("Contacts", func(t *testing.T) {
		s := shotMail(t, noAuto)
		unsub := coretest.Header("List-Unsubscribe: <https://news.northwind.example/u?t=1>")
		for i, subj := range []string{"This week's fare deals", "Your miles expire soon", "Autumn destinations we love"} {
			s.put(s.you, "INBOX", coretest.Msg("Northwind Airlines <news@northwind.example>", s.you.Email, subj, "Hand-picked offers.",
				coretest.MessageID(fmt.Sprint("nw", i, "@x")), coretest.Date(day(10, 9-i, 7, 30)), unsub))
		}
		s.syncNow(s.you)
		s.click("Contacts")
		s.see("news@northwind.example")
		shot(s.harness, "Contacts")
		s.app.contacts().choose("lena@partner.example")
		s.see("Last Exchanged")
		shot(s.harness, "ContactsPerson")
	})
	noAuto := func(st *core.Settings) { st.QuickReplies, st.Summary = false, false }

	t.Run("SettingsRulesForward", func(t *testing.T) {
		s := shotMail(t, noAuto)
		s.openSettings("rules")
		s.click("New rule")
		s.click("Value")
		s.typeText("billing@")
		s.click("Action 1")
		s.click("Forward to")
		s.click("Recipient’s address")
		s.typeText("accountant@company.example")
		s.click("Save")
		s.see("First time to this address")
		shot(s.harness, "SettingsRulesForward")
	})
	t.Run("Scheduled", func(t *testing.T) {
		s := shotMail(t, noAuto)
		ctx := context.Background()
		d, err := s.env.Svc.NewDraft(ctx, s.you.ID, "new", 0)
		if err != nil {
			t.Fatal(err)
		}
		d.To, d.Subject, d.HTML = []string{"Lena Fischer <lena@partner.example>"}, "Re: Q4 partnership proposal", "<p>November works.</p>"
		if d, err = s.env.Svc.SaveDraft(ctx, d); err != nil {
			t.Fatal(err)
		}
		if err := s.env.Svc.SendLater(ctx, d.ID, d.Revision, day(10, 12, 8, 0), ""); err != nil {
			t.Fatal(err)
		}
		s.waitMail("listed under Scheduled", func() bool { return len(s.app.mail.scheduled) == 1 })
		s.folder("Scheduled")
		s.see("Re: Q4 partnership proposal")
		shot(s.harness, "Scheduled")
	})

	t.Run("Main", func(t *testing.T) {
		s := shotDesignMail(t, noQuick)
		openLena(s)
		shot(s.harness, "Main")
		// Translation keeps the message's body page, below the summary. The mail is
		// English, so the reading language is Chinese: this shot shows a Chinese translation.
		s.setSettings(func(st *core.Settings) { st.ReadingLanguage = "zh-Hans" })
		s.llm.Script(coretest.Turn{Text: []string{`{"texts":["你好，\n\n接着上周的通话，我整理了一份 Q4 合作的提案草稿。要点是 11 月联合发布，以及一场联合网络研讨会。\n\n能否在周五前看一下，告诉我时间安排对你们来说是否可行？\n\n祝好，Lena"],"source":"en"}`}})
		s.click("Translate")
		s.see("Show original")
		m, _ := s.app.mail.reader.last()
		s.seeTranslation(m.ID, "能否在周五前看一下")
		shot(s.harness, "MainTranslated")
	})
	for _, v := range []struct {
		name string
		evs  func(s *shotEnv) []events.Event
		wait time.Duration
	}{
		{"MainSyncOk", func(s *shotEnv) []events.Event { return nil }, 0},
		{"MainSyncRetrying", func(s *shotEnv) []events.Event {
			return []events.Event{{Type: events.SyncFailed, AccountID: s.you.ID, Kind: "connect", Error: "dial tcp: connection refused"}}
		}, 0},
		{"MainSyncPassword", func(s *shotEnv) []events.Event {
			return []events.Event{{Type: events.SyncFailed, AccountID: s.you.ID, Kind: "auth", Error: "login refused"},
				{Type: events.SyncFailed, AccountID: s.work.ID, Kind: "timeout", Error: "i/o timeout"}}
		}, 0},
		{"MainSyncFailed", func(s *shotEnv) []events.Event {
			return []events.Event{{Type: events.SyncFailed, AccountID: s.you.ID, Kind: "timeout", Error: "i/o timeout"}}
		}, 2 * time.Hour},
	} {
		t.Run(v.name, func(t *testing.T) {
			s := shotMail(t, noAuto)
			s.settle()
			s.post(func() {
				for _, ev := range v.evs(s) {
					s.app.onEvent(ev)
				}
			})
			s.drain()
			s.advance(v.wait)
			s.app.syncOpen = true
			shot(s.harness, v.name)
		})
	}
	t.Run("MainWindows", func(t *testing.T) {
		old := goos
		goos = "windows"
		defer func() { goos = old }()
		s := shotMail(t, noQuick)
		s.tt.SetTitleBar(ui.TitleBar{Height: 40, Right: 138}) // 3 caption buttons of 46 px
		openLena(s)
		shot(s.harness, "MainWindows")
	})
	t.Run("MainDefault", func(t *testing.T) { // the design's default window
		s := shotDesignMail(t, noQuick)
		s.resize(1280, 820)
		openLena(s)
		shot(s.harness, "MainDefault")
	})
	t.Run("MainCompact", func(t *testing.T) { // the least window, with the sidebar folded (surface mail-compact)
		s := shotDesignMail(t, noQuick)
		s.resize(960, 600)
		s.app.sidebarHidden = true
		openLena(s)
		shot(s.harness, "MainCompact")
	})
	t.Run("MainLongThread", func(t *testing.T) { // a long thread under its history card, no summary (129:303)
		s := shotDesignMail(t, noQuick)
		todo := "Confirm the parts you own by Friday"
		s.llm.Script(coretest.Turn{Text: []string{"- The conclusions so far, summed up by area\nTODO: " + todo + "\n"}})
		s.click("November joint launch: plan and owners")
		s.see(todo)
		s.see("3 earlier emails")
		s.post(func() { s.app.mail.reader.toggleSummary() }) // the design shows the thread without it
		s.until("the summary hidden", func() bool { s.tt.Frame(); return !s.tt.HasText(todo) })
		shot(s.harness, "MainLongThread")
		// Scrolled past the header: slim sticky bar pinned at the top (666:2751).
		r := s.app.mail.reader
		last, _ := r.last()
		s.seeBody(last.ID)
		s.post(func() {
			if b := r.bodies[last.ID]; b != nil && b.view != nil {
				s.app.BodyHeight(b.view, last.ID, 1200)
			}
		})
		s.tt.Frame()
		s.tt.Advance(2 * theme.MotionBase)
		s.post(func() { r.scroll.Y = r.headerH + 220 })
		s.until("sticky header collapsed", func() bool { s.tt.Frame(); return r.barTop <= 45 })
		shot(s.harness, "MainScrolled")
	})
	t.Run("MainAttachments", func(t *testing.T) { // a message with several attachments, one chosen (215:2091)
		s := shotDesignMail(t, noQuick)
		file := func(name, kind string, kb int) coretest.MsgOption {
			return coretest.Attachment(name, kind, make([]byte, kb*1024*3/4))
		}
		s.putSeen(s.you, "INBOX", coretest.Msg("Lena Fischer <lena@partner.example>", s.you.Email, "Q4 revised proposal",
			"Hi,\n\nThanks for the quick reply. November works on our side. I have attached a revised proposal and the webinar dates.",
			coretest.MessageID("rev@x"), coretest.Date(day(10, 8, 22, 0)),
			file("proposal-revised.pdf", "application/pdf", 218), file("webinar-dates.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", 86)))
		s.syncNow(s.you)
		s.waitMail("the revised proposal", func() bool { return s.tt.HasText("Q4 revised proposal") })
		s.click("Q4 revised proposal")
		s.see("proposal-revised.pdf")
		s.click(i18n.Tf("reader.attachments.select_item", "proposal-revised.pdf"))
		s.see(i18n.Tf("reader.attachments.selected", 1, 2))
		shot(s.harness, "MainAttachments")
	})
	t.Run("MainDrafts", func(t *testing.T) {
		s := shotMail(t, noAuto)
		s.shotDrafts()
		s.click("Re: Q4 partnership proposal")
		s.see("Continue editing")
		s.plat.setComposeOpen(s.app.mail.draftSel, true) // the design's editing state
		s.app.ComposeWindowsChanged()
		s.see("Open in the editor")
		shot(s.harness, "MainDrafts")
	})
	t.Run("MainWrite", func(t *testing.T) { // the design's Write: a reply in the main window, in the list's place (the page itself is a web view: blank here)
		s := shotMail(t, noAuto)
		ctx := context.Background()
		page, err := s.env.Svc.Search(ctx, s.you.ID, "Q4 partnership proposal", 1)
		if err != nil || len(page) == 0 {
			t.Fatalf("search %v, %v", page, err)
		}
		d, err := s.env.Svc.NewDraft(ctx, s.you.ID, "reply", page[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		in := s.showInline(d.ID)
		in.frame.SetTitleBar(d.Subject, i18n.Tf("mail.draft.saved", "11:42"))
		s.see(i18n.T("reader.reply"))
		shot(s.harness, "MainWrite")
	})
	t.Run("MainProgramDraft", func(t *testing.T) { // a reply phygital-mail mcp wrote, named in its thread's reply bar (ADR 0043; no artboard)
		s := shotMail(t, noAuto)
		ctx := context.Background()
		page, err := s.env.Svc.Search(ctx, s.you.ID, "Q4 partnership proposal", 1)
		if err != nil || len(page) == 0 {
			t.Fatalf("search %v, %v", page, err)
		}
		mcp := core.WithExternalSource(ctx, core.AuditMCP)
		d, err := s.env.Svc.NewDraft(mcp, s.you.ID, "reply", page[0].ID)
		if err == nil {
			d.HTML = "<p>Hi Lena,</p><p>Thanks for the proposal. November works for us, happy to move ahead.</p>"
			d, err = s.env.Svc.SaveDraft(mcp, d)
		}
		if err != nil {
			t.Fatal(err)
		}
		s.click("Q4 partnership proposal")
		s.see("A program drafted a reply: Hi Lena,")
		shot(s.harness, "MainProgramDraft")
		s.shotDrafts()
		s.post(func() { s.app.mail.draftSel = d.ID })
		s.see("Written or changed by an AI tool")
		shot(s.harness, "MainProgramDraftFolder")
		// open in a compose window too: both notices, as wide as each other
		s.plat.setComposeOpen(d.ID, true)
		s.post(func() { s.app.mail.setDrafts() })
		s.see("Draft from a program")
		shot(s.harness, "MainProgramDraftEditing")
	})
	t.Run("MainOlder", func(t *testing.T) { // the row while older mail loads (no artboard: compared by eye)
		s := shotDesignMail(t, noAuto)
		f := s.folderOf(s.you, "inbox")
		s.post(func() { s.app.navigate(Route{Page: PageMail, View: core.View{FolderID: f.ID}}) })
		s.until("the folder", func() bool { return s.app.mail.view.FolderID == f.ID && !s.app.mail.list.loading })
		s.post(func() { s.app.mail.stopOlder(); s.app.mail.older.read.loading = true })
		shot(s.harness, "MainOlder")
	})
	t.Run("Search", func(t *testing.T) { // the in-window search: the field in the top bar, the results in the list's place
		s := shotMail(t, noAuto)
		s.focusSearch()
		s.typeText("proposal") // the filter chips show only while searching
		s.until("the first results", func() bool { return s.app.mail.searched && !s.app.mail.searching.loading })
		s.click("Has attachments")
		s.until("the filter", func() bool { return s.app.mail.sf.attach && !s.app.mail.searching.loading })
		shot(s.harness, "SearchFilters")
		s.click("Has attachments")
		s.until("the filter off", func() bool { return !s.app.mail.sf.attach })
		s.until("the results", func() bool {
			return s.app.mail.searched && !s.app.mail.searching.loading && len(s.app.mail.results) > 0
		})
		shot(s.harness, "SearchResults")
		s.focusSearch()
		s.tt.Key(ui.Cmd, ui.KeyA)
		s.typeText("zzzz")
		s.until("no results", func() bool { return s.tt.HasText("No results for \"zzzz\"") })
		shot(s.harness, "SearchNoResults")
	})
	t.Run("MainSearch", func(t *testing.T) {
		s := shotMail(t, noAuto)
		search := func(q string) {
			s.post(func() { s.app.mail.searchFor(q, searchFilters{}) }) // the palette's View all opens the list's search with its query
			s.advance(debounce)
		}
		search("Q3 budget v4")
		s.waitMail("no results", func() bool { return s.tt.HasText("No results for \"Q3 budget v4\"") })
		shot(s.harness, "MainSearchEmpty")
		// the design's results: the proposal open, and chosen among them
		s.tt.Key(0, ui.KeyEscape)
		s.click("Q4 partnership proposal")
		s.see("Q4-proposal.pdf")
		search("proposal")
		s.waitMail("the results", func() bool {
			return s.tt.HasText("Partnership proposal — revised deck") && s.tt.HasText("Re: proposal timeline")
		})
		shot(s.harness, "MainSearch")
	})
	t.Run("MainOTP", func(t *testing.T) {
		s := shotDesignMail(t, noAuto)
		writeSkill(t, s.env, "brief")
		// the built-in sign-in codes plugin draws the card
		s.click("[Code Host] Your sign-in code")
		s.see("482913") // the code, on its copy button
		s.see("Copied") // the label the button is sized for
		shot(s.harness, "MainOTP")
	})
	t.Run("MainFlight", func(t *testing.T) {
		s := shotDesignMail(t, noAuto)
		writeSkill(t, s.env, "brief")
		shotPlugin(t, s.harness, "flight-cards", "NW 1858", `{ title: "Flight NW 1858 · departs tomorrow 14:20 · gate [TBD]", fields: [{ label: "", value: "PVG → CTU" }, { label: "Seat", value: "[to pick] · baggage [to confirm]" }], buttons: [{ label: "Check in online", kind: "open-url", value: "https://northwind.example/checkin" }] }`)
		s.click("Check-in reminder: NW 1858 Shanghai → Chengdu")
		s.see("Check in online")
		s.llm.Script(coretest.Turn{Text: []string{`{"replies":[{"label":"Confirm","html":"<p>Thanks, checked in. See you on board.</p>"},{"label":"Change flight","html":"<p>Hi, I would like to move my flight to the next day. How do I do that?</p>"}]}`}})
		quick(s)
		s.see("Thanks, checked in. See you on board.")
		shot(s.harness, "MainFlight")
	})
	// modelsSetup swaps the fake model service for the design's: the views
	// (normal, broken, gen-only) pick which of the three and their tests.
	modelsSetup := func(s *shotEnv, view string) {
		ctx := context.Background()
		list, err := s.env.Svc.ListModelServices(ctx)
		if err != nil {
			t.Fatal(err)
		}
		s.setSettings(func(st *core.Settings) { st.DefaultModel, st.SmallModel, st.JudgeService = "", "", "" })
		for _, ms := range list {
			if err := s.env.Svc.RemoveModelService(ctx, ms.ID); err != nil {
				t.Fatal(err)
			}
		}
		defer func() { // a load still under way read the sample's settings: the newest applies
			want := s.app.settings.DefaultModel
			s.app.load()
			s.until("the app reads the design's settings", func() bool { return s.app.settings.DefaultModel == want })
		}()
		if view == "empty" {
			return
		}
		all := []core.ModelServiceInput{
			{Name: "OpenAI", Kind: "openai-responses", BaseURL: "https://api.openai.com/v1", APIKey: "k1", Models: []string{"[MODEL A]", "[MODEL B]"}, JudgeFormat: "decisions", JudgeModel: "gpt-6-luna"},
			{Name: "Anthropic", Kind: "anthropic", BaseURL: "https://api.anthropic.com/v1", APIKey: "k2", Models: []string{"[MODEL D]"}},
			// the design's address is http://127.0.0.1:[PORT]/v1, which no service can store
			{Name: "Local gateway", Kind: "openai", BaseURL: "http://127.0.0.1:8080/v1", APIKey: "k3", Models: []string{"[MODEL F]", "[MODEL G]", "[MODEL H]"}},
		}
		if view == "gen-only" {
			all = all[1:]
		}
		for _, in := range all {
			if _, err := s.env.Svc.AddModelService(ctx, in); err != nil {
				t.Fatal(err)
			}
		}
		s.setSettings(func(st *core.Settings) {
			st.DefaultModel, st.JudgeService = "openai/[MODEL A]", "openai"
			if view == "gen-only" {
				st.DefaultModel, st.JudgeService = "anthropic/[MODEL D]", ""
			}
		})
	}
	// modelsStatus gives the listed services the design's test results:
	// stored tests need a reachable service, which the design's addresses aren't.
	modelsStatus := func(s *shotEnv, view string) {
		m := s.app.pages[PageSettings].(*settingsPage).models
		m.serviceAvatar = func(context.Context, int64) (core.Avatar, error) { return core.Avatar{}, nil } // no favicons off the network
		ok := func(ms int) core.CapStatus { return core.CapStatus{State: "ok", LatencyMs: ms} }
		auth := core.CapStatus{State: "fail", Code: "auth", HTTPStatus: 401}
		for i, svc := range m.services {
			switch {
			case svc.Name == "OpenAI" && view == "broken":
				m.services[i].Status = map[string]core.CapStatus{core.CapGen: auth, core.CapJudge: auth}
			case svc.Name == "OpenAI":
				m.services[i].Status = map[string]core.CapStatus{core.CapGen: ok(812), core.CapJudge: ok(143)}
			case svc.Name == "Anthropic":
				m.services[i].Status = map[string]core.CapStatus{core.CapGen: ok(812)}
			}
		}
		// A signed-in subscription, as the design lists one; adding one for real needs a browser.
		m.services = append(m.services, core.ModelService{ID: 99, Name: "ChatGPT", Provider: core.ProviderChatGPT, Email: "you@example.com", BaseURL: "https://api.openai.com/v1",
			Kind: ai.KindResponses, Models: []string{"gpt-5.2"}, Status: map[string]core.CapStatus{core.CapGen: ok(640)}})
	}
	// scrolled shoots a long settings page as the design's frames do: where its state is (the section titled at), then its header, then its last item.
	scrolled := func(s *shotEnv, at, name string) {
		scroll := func(dy float32) { s.tt.Scroll(900, 400, 0, dy); s.tt.Frame() }
		scroll(-100000)
		r, ok := s.tt.Find(at)
		if !ok {
			t.Fatalf("no %q on the page; texts %q", at, s.tt.Texts())
		}
		scroll(r.Y - 80)
		shot(s.harness, name)
		scroll(-100000)
		shot(s.harness, name+"Top")
		scroll(100000)
		shot(s.harness, name+"End")
		scroll(-100000)
	}
	t.Run("Settings", func(t *testing.T) {
		s := shotMail(t, noAuto)
		modelsSetup(s, "normal")
		// The design's account has the Personal signature as its default and an Assistant instruction.
		sig, err := s.env.Svc.CreateSignature(context.Background(), "Personal")
		if err != nil {
			t.Fatal(err)
		}
		html, ai := "you\nyou@example.com", "Name: you\nNote: keep replies to colleagues short and direct; add the expense report number to mail for Finance."
		if _, err := s.env.Svc.UpdateSignature(context.Background(), sig.ID, core.SignaturePatch{HTML: &html}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.env.Svc.UpdateAccount(context.Background(), s.you.ID, core.AccountPatch{SignatureID: &sig.ID, AIInstructions: &ai}); err != nil {
			t.Fatal(err)
		}
		s.post(s.app.load)
		s.openSettings(accountRoute(s.you.ID))
		s.see("Signature")
		s.see("Preview")
		shot(s.harness, "SettingsAccounts")
		// The whole account page, as SettingsAccountsReauth draws it (Mailbox behaviour below the fold).
		for _, n := range []string{"Drafts", "Junk Email"} {
			if err := s.env.IMAP(s.work.ID).User.Create(n, nil); err != nil {
				t.Fatal(err)
			}
		}
		s.syncNow(s.work)
		name, alias := "[Your name]", "Work"
		if _, err := s.env.Svc.UpdateAccount(context.Background(), s.work.ID, core.AccountPatch{Name: &name, Alias: &alias}); err != nil {
			t.Fatal(err)
		}
		s.env.IMAP(s.work.ID).SetPassword("expired")
		_ = s.env.Svc.SyncNow(context.Background(), s.work.ID) // rejected: the account needs signing in again
		// The design's account is Outlook, signed in with OAuth, on Microsoft's
		// servers: the local test servers can't be those, so the page is shown
		// the account as the design has it.
		fetch := s.app.fetch
		s.app.fetch = func(ctx context.Context) (core.Settings, []core.Account, error) {
			st, accs, err := fetch(ctx)
			for i, acc := range accs {
				if acc.ID == s.work.ID {
					acc.Provider, acc.AuthType, acc.StatusDetail = "outlook", "oauth", ""
					acc.Receiving.Host, acc.Receiving.Port, acc.Receiving.Security = "outlook.office365.com", 993, core.SecurityTLS
					acc.Sending.Host, acc.Sending.Port, acc.Sending.Security = "smtp.office365.com", 587, core.SecurityStartTLS
					accs[i] = acc
				}
			}
			return st, accs, err
		}
		s.resize(1440, 2010)
		s.openSettings(accountRoute(s.work.ID))
		s.see("Junk Email")
		s.until("the reauth banner", func() bool {
			s.advance(refreshEvery) // the throttled refresh reloads the accounts
			return s.tt.HasText("Sign-in required")
		})
		s.advance(3 * time.Hour) // the design's "stopped syncing 3 hours ago"
		shot(s.harness, "SettingsAccountsReauth")
		s.resize(1440, 900)
		// The design's sending-refused account: QQ, receive-only.
		outlook := s.app.fetch
		s.app.fetch = func(ctx context.Context) (core.Settings, []core.Account, error) {
			st, accs, err := outlook(ctx)
			for i, acc := range accs {
				if acc.ID == s.you.ID {
					acc.ReceiveOnly = true
					acc.Receiving.Host, acc.Receiving.Port, acc.Receiving.Security = "imap.qq.com", 993, core.SecurityTLS
					acc.Sending.Host, acc.Sending.Port, acc.Sending.Security = "smtp.qq.com", 465, core.SecurityTLS
					accs[i] = acc
				}
			}
			return st, accs, err
		}
		s.openSettings(accountRoute(s.you.ID))
		s.post(s.app.load) // no event comes: the page reads the account again
		s.until("the receive-only rows", func() bool { return s.tt.HasText("Check sending again") })
		scrolled(s, "Sign-in and servers", "SettingsAccountsReceiveOnly")
		// Fastmail over JMAP: the one server row is the session's address.
		s.app.fetch = func(ctx context.Context) (core.Settings, []core.Account, error) {
			st, accs, err := outlook(ctx)
			for i, acc := range accs {
				if acc.ID == s.you.ID {
					acc.Provider, acc.ReceiveOnly = "fastmail", false
					acc.Receiving = core.Server{Protocol: auth.JMAP, Host: "api.fastmail.com", Port: 443, Security: core.SecurityTLS}
					acc.Sending = acc.Receiving
					accs[i] = acc
				}
			}
			return st, accs, err
		}
		s.post(s.app.load)
		s.until("the JMAP rows", func() bool { return s.tt.HasText("https://api.fastmail.com:443/.well-known/jmap") })
		// The design's Fastmail account has its address book linked.
		s.post(func() {
			s.app.loads.Stop()
			s.app.addressBooks = []core.AddressBook{{
				ID: 7, Preset: core.PresetFastmail, Name: "Fastmail", URL: "https://carddav.fastmail.com", AuthType: "password", Username: "me@fastmail.com",
				Status: "ok", LastSyncedAt: s.clock.Now().Add(-5 * time.Minute), Account: s.you.ID,
				Collections: []core.AddressBookCollection{{ID: 1, AddressBookID: 7, Name: "Contacts", Enabled: true, CardCount: 212}},
			}}
		})
		s.tt.Frame()
		scrolled(s, "Sign-in and servers", "SettingsAccountsJMAP")
		s.app.fetch = outlook
		s.openSettings("labels")
		s.see("Rescan existing mail")
		s.post(func() { // a rescan under way, as the design has it
			v := s.app.pages[PageSettings].(*settingsPage).labels
			v.started, v.total, v.pending = true, 3560, 3036
		})
		s.tt.Frame()
		s.see("Rescanning")
		scrolled(s, "Rescan existing mail", "SettingsLabelsRescan")
		s.openSettings("general")
		s.see("Density")
		shot(s.harness, "SettingsGeneral")
		s.openSettings("rules")
		s.click("New rule")
		s.click("Add condition")
		shot(s.harness, "SettingsRulesEditor")
		s.click("Add condition group")
		shot(s.harness, "SettingsRulesOr")
		s.openSettings("models")
		s.see("OpenAI")
		modelsStatus(s, "normal")
		shot(s.harness, "SettingsModels")
		s.post(func() { // a local judge plugin's models: one downloading, one downloaded, one too large here
			m := s.app.pages[PageSettings].(*settingsPage).models
			judge := func(id, name string) plugins.ProviderModel {
				return plugins.ProviderModel{ID: id, Name: name, Transport: "plugin", Operation: "judge", Assets: map[string]string{"model": id}}
			}
			m.plugins = append(m.plugins, core.PluginModels{Plugin: "startlux",
				Models: []plugins.ProviderModel{judge("4b", "StartLux Decision 4B Q4"), func() plugins.ProviderModel {
					m := judge("2b", "StartLux Decision 2B Q8")
					m.Description = plugins.Text{Default: "Slow on this computer; best for labeling new mail only", ByLang: map[string]string{"zh-CN": "在这台电脑上较慢，建议只给新邮件打标签"}}
					return m
				}(), judge("9b", "StartLux Decision 9B")},
				Files: map[string]core.ModelStatus{
					"4b": {State: core.ModelNotDownloaded, TotalBytes: 2_710_000_000},
					"2b": {State: core.ModelDownloaded, TotalBytes: 2_010_000_000, DownloadedBytes: 2_010_000_000},
					"9b": {State: core.ModelErrorState, TotalBytes: 9_000_000_000, Error: &core.ModelError{Code: "insufficient_memory"}},
				}})
			s.app.settings.JudgeService = "plugin/startlux/2b" // a long name in the judge's select
			m.downloads = map[string]*modelDownload{"plugin/startlux/4b": {cancel: func() {},
				status: core.ModelStatus{State: core.ModelDownloading, DownloadedBytes: 1_220_000_000, TotalBytes: 2_710_000_000}}}
		})
		s.see("Local models")
		scrolled(s, "Local models", "SettingsModelsLocal")
		s.post(func() {
			m := s.app.pages[PageSettings].(*settingsPage).models
			m.plugins, m.downloads = m.plugins[:len(m.plugins)-1], nil
		})
		s.click("Add service")
		s.see("Continue with ChatGPT")
		shot(s.harness, "SettingsModelsSheetSubscription")
		s.click("API key")
		s.see("Other service")
		s.see("https://api.openai.com/v1")
		shot(s.harness, "SettingsModelsSheet")
	})
	// The dialog's states, as the design's preset() makes them: the form is
	// set as the user would have left it; nothing reaches a real service.
	dlg := func(state string) func(m *modelsView) {
		ready := func(m *modelsView) *modelForm {
			m.add()
			m.group, m.form = 1, newForm(core.ProviderOpenAI)
			f := m.form
			f.key, f.offered, f.models, f.list = strings.Repeat("k", 20), []string{"[MODEL A]", "[MODEL B]", "[MODEL C]"}, []string{"[MODEL A]", "[MODEL B]"}, listing{state: "ok", n: 3}
			return f
		}
		tested := func(f *modelForm, gen, judge capTest) { f.edited(); f.gen, f.judge = gen, judge }
		ok := func(ms int) capTest {
			return capResult(ai.KindResponses, core.CapStatus{State: "ok", LatencyMs: ms}, nil)
		}
		edit := func(m *modelsView) *modelForm { m.openEdit(m.services[0]); return m.form }
		return map[string]func(m *modelsView){
			"SettingsModelsAddReady":   func(m *modelsView) { tested(ready(m), ok(812), ok(143)) },
			"SettingsModelsAddTesting": func(m *modelsView) { tested(ready(m), capTest{state: "testing"}, capTest{state: "testing"}) },
			"SettingsModelsAddFailed": func(m *modelsView) {
				tested(ready(m), ok(812), capResult(string(ai.FormatDecisions), core.CapStatus{State: "fail", Code: "forbidden", HTTPStatus: 403}, ai.ErrModelForbidden))
			},
			"SettingsModelsAddFetchFailed": func(m *modelsView) {
				m.addLocal()
				f := m.form
				f.name, f.baseURL, f.list, f.offered, f.models = "Company gateway", "https://llm.example.com/v1", listing{state: "fail", err: "404"}, []string{"[MODEL X]"}, []string{"[MODEL X]"}
			},
			"SettingsModelsAddOther": func(m *modelsView) {
				f := newForm(core.ProviderOther)
				m.form, m.open, m.group = f, true, 1
				f.pickGateway("OpenRouter", "https://openrouter.ai/api/v1")
				f.key, f.kind, f.list = strings.Repeat("k", 18), ai.KindAnthropic, listing{state: "ok", n: 3}
				f.offered, f.models = []string{"[VENDOR/MODEL A]", "[VENDOR/MODEL B]", "[VENDOR/MODEL C]"}, []string{"[VENDOR/MODEL A]", "[VENDOR/MODEL B]"}
				f.judgeOn, f.judgeFormat, f.judgeModel = true, string(ai.FormatSystemOne), "jev-latest"
			},
			"SettingsModelsAddTypeSafe": func(m *modelsView) {
				m.form, m.open, m.group = newForm(core.ProviderTypeSafe), true, 1
				m.form.key, m.form.judgeModels, m.form.judgeList = strings.Repeat("k", 15), []string{"jev-latest", "jev-preview", "jev-1.13.0"}, listing{state: "ok", n: 3}
			},
			"SettingsModelsAddNoCap":           func(m *modelsView) { f := ready(m); f.genOn, f.judgeOn = false, false },
			"SettingsModelsEdit":               func(m *modelsView) { edit(m) },
			"SettingsModelsEditDisableDefault": func(m *modelsView) { edit(m).genOn = false },
			"SettingsModelsEditDelete":         func(m *modelsView) { edit(m).confirmDel = true },
		}[state]
	}
	for _, name := range []string{"SettingsModelsAddReady", "SettingsModelsAddTesting", "SettingsModelsAddFailed", "SettingsModelsAddFetchFailed", "SettingsModelsAddOther",
		"SettingsModelsAddTypeSafe", "SettingsModelsAddNoCap", "SettingsModelsEdit", "SettingsModelsEditDisableDefault", "SettingsModelsEditDelete"} {
		t.Run(name, func(t *testing.T) {
			s := shotMail(t, noAuto)
			modelsSetup(s, "normal")
			s.openSettings("models")
			s.see("Anthropic")
			modelsStatus(s, "normal")
			m := s.app.pages[PageSettings].(*settingsPage).models
			m.checkService = func(context.Context, int64, core.ModelServiceInput) (core.ServiceCheck, error) {
				return core.ServiceCheck{Models: []string{"[MODEL A]", "[MODEL B]", "[MODEL C]"}, ListSupported: true}, nil
			}
			dlg(name)(m)
			s.drain()
			shot(s.harness, name)
		})
	}
	for _, v := range []struct{ view, name string }{{"broken", "SettingsModelsBroken"}, {"gen-only", "SettingsModelsGenOnly"}, {"empty", "SettingsModelsEmpty"}} {
		t.Run(v.name, func(t *testing.T) {
			s := shotMail(t, noAuto)
			modelsSetup(s, v.view)
			s.openSettings("models")
			s.see("Add service")
			if v.view != "empty" {
				s.see("Anthropic")
				modelsStatus(s, v.view)
			} else {
				s.see("No model service yet")
			}
			shot(s.harness, v.name)
		})
	}
	t.Run("SettingsPluginDirectory", func(t *testing.T) {
		rs := coretest.NewRegistryServer(t)
		dlx := regPlugin("dlx", rs.NativeRelease(t, "dlx", "0.1.0", nil))
		dlx["title"], dlx["publisher"], dlx["category"], dlx["dataFlow"] = "DLX", "Phygital Mail Community", "translate", "third-party"
		dlx["summary"] = "Translates mail and selected text, with no setup. The text goes to a third-party translation service through an unofficial API, which may be rate-limited or stop working."
		lux := regPlugin("startlux", rs.NativeRelease(t, "startlux", "0.1.0", nil))
		lux["title"], lux["publisher"], lux["category"], lux["dataFlow"] = "StartLux", "Phygital Mail", "models", "local"
		lux["summary"] = "Local judge model: labels mail and answers yes/no questions on this computer. Mail never leaves it."
		zen := regPlugin("zen-free", rs.ScriptRelease("zen-free", "0.1.0", `{"net":["opencode.ai","models.opencode.ai","raw.githubusercontent.com"]}`, `export default function () {}`))
		zen["title"], zen["publisher"], zen["category"], zen["dataFlow"] = "Zen Free", "Phygital Mail", "models", "third-party"
		zen["summary"] = "OpenCode Zen's free models. Prompts, context and tools go to a third-party service through an unofficial API."
		zen["homepage"] = "https://github.com/Phygital-Brain/plugins/tree/main/packages/zen-free"
		rs.Publish(t, coretest.Registry(regT0, dlx, lux, zen))
		rs.Src.Client = &http.Client{Transport: &rawGitHub{base: rs.Src.Client.Transport, files: map[string]string{
			"/Phygital-Brain/plugins/main/packages/zen-free/README.md": "# Zen Free for Phygital Mail\n\nUse OpenCode Zen's free models in Phygital Mail, with no API key.\n\n## Usage\n\n1. In Phygital Mail, open Settings → Extensions and install Zen Free from the plugin directory.\n2. Enable the plugin and allow the network access it asks for.\n",
		}}}
		h := newHarnessWith(t, []coretest.Option{coretest.WithRegistry(rs.Src)}, func(e *coretest.Env) { e.AddAccount(t, "alice@example.com") })
		h.until("initial load", func() bool { return h.app.loaded })
		h.resize(1440, 900)
		h.openSettings("plugins")
		h.see("Browse the plugin directory")
		shot(h, "SettingsExtensionsPlugins")
		h.click("Browse the plugin directory")
		h.see("Zen Free")
		shot(h, "SettingsPluginDirectory")
		ext := h.app.pages[PageSettings].(*settingsPage).ext
		entries := ext.reg.Entries
		ext.installing, ext.installProgress = "dlx", core.PluginInstallProgress{Stage: "download", Done: 64, Total: 100}
		shot(h, "SettingsPluginDirectoryInstalling")
		ext.installing, ext.reg.Stale = "", "offline"
		shot(h, "SettingsPluginDirectoryStale")
		ext.reg.Entries = nil
		shot(h, "SettingsPluginDirectoryOffline")
		ext.reg.Stale = ""
		shot(h, "SettingsPluginDirectoryEmpty")
		ext.reg.Entries = entries
		h.click("Install zen-free")
		h.see("The text below comes from the plugin's GitHub page and isn't part of the review.")
		shot(h, "SettingsPluginInstallDialog")
	})
	t.Run("SettingsExtensions", func(t *testing.T) {
		s := shotMail(t, noAuto)
		shotInstall(t, s.harness, "deepl-translate", `{"name":"deepl-translate","version":"0.1.0","description":"Translates mail with DeepL, without a language model","main":"index.ts",
			"permissions":{"mail":["read"],"net":["api-free.deepl.com","api.deepl.com"]},
			"config":[{"key":"apiKey","type":"secret","label":"DeepL API Key"},
				{"key":"plan","type":"select","label":"Plan","options":[{"value":"free","label":"Free"},{"value":"pro","label":"Pro"}],"default":"free"}]}`,
			`export default function (_ctx: any) {}`, false)
		shotPlugin(t, s.harness, "flight-cards", "NW", `{ title: "Flight", fields: [] }`)
		shotPlugin(t, s.harness, "attachment-check", "-", `{ title: "Attachment", fields: [] }`)
		s.openSettings("plugins")
		s.see("deepl-translate")
		s.see("attachment-check")
		shot(s.harness, "SettingsExtensions")

		p := s.aiTab(aiFeatures)
		s.see("Reading language")
		shot(s.harness, "SettingsAIFeatures")
		s.aiTab(aiMCP)
		s.see("Add server")
		shot(s.harness, "SettingsAIMCP")
		s.aiTab(aiApps)
		s.see("Allow external apps and scripts")
		shot(s.harness, "SettingsAIApps")
		e, _ := s.app.mcpEnv() // Claude connected, Codex, Antigravity and Grok there but not
		for _, dir := range []string{".codex", ".gemini/antigravity", ".grok"} {
			if err := os.MkdirAll(filepath.Join(e.Home, dir), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.MkdirAll(filepath.Join(e.Home, "Library", "Application Support", "Claude"), 0o755); err != nil {
			t.Fatal(err)
		}
		installClaudeExtension(t, e.Home, s.app.mcpServer())
		s.post(func() { // serving: the rows to connect a client show
			s.app.settings.LocalAPI = true
			s.plat.mu.Lock()
			s.plat.dataDir = "/Users/you/Library/Application Support/Phygital Mail"
			s.plat.mu.Unlock()
		})
		s.openSettings("general") // back: the AI apps are read again
		s.openSettings("clients")
		s.see("ChatGPT (Codex)")
		shot(s.harness, "SettingsAIAppsOn")
		for i, name := range []string{"SettingsPrivacy", "SettingsPrivacyImages", "SettingsPrivacyBlocked"} {
			s.openSettings([]string{"masking", "images", "blocked"}[i])
			shot(s.harness, name)
		}
		s.openSettings("masklog")
		s.post(func() { // the design's sample: two requests, one blocked
			at := s.clock.Now().Add(-time.Hour)
			p.maskLog = []core.MaskRecord{
				{At: at, Request: 2, Feature: "skill", Kind: "EMAIL", Category: "emails", First: "h", Len: 16, Action: core.MaskMask, Source: core.MaskSourceRule},
				{At: at, Request: 2, Feature: "skill", Kind: "ID_CARD", Category: "ids", First: "3", Len: 18, Action: core.MaskBlock, Source: core.MaskSourceRule},
				{At: at.Add(-time.Hour), Request: 1, Feature: "assistant", Kind: "NAME", Category: "names", Len: 2, Action: core.MaskMask, Source: core.MaskSourceRecognizer},
				{At: at.Add(-time.Hour), Request: 1, Feature: "assistant", Kind: "PHONE", Category: "phones", First: "1", Len: 11, Action: core.MaskWarn, Source: core.MaskSourceRule},
			}
			p.logFilter.open = map[string]bool{"2": true}
		})
		s.see("Blocked requests")
		shot(s.harness, "SettingsMaskLog")
	})
	t.Run("SettingsStates", func(t *testing.T) {
		page := func(s *shotEnv) *settingsPage { return s.app.pages[PageSettings].(*settingsPage) }
		ctx := context.Background()
		// shotNow shoots at once: the shot's wait for refreshes would read the page's lists again over what the fixture set on them.
		shotNow := func(h *harness, name string) {
			h.t.Helper()
			h.drain()
			h.tt.Frame()
			write(h, dir, name)
			if dark != "" {
				h.tt.SetDark(true)
				write(h, dark, name)
				h.tt.SetDark(false)
				h.tt.Frame()
			}
		}
		t.Run("SettingsGeneralProxy", func(t *testing.T) {
			s := shotMail(t, func(st *core.Settings) {
				noAuto(st)
				st.ProxyMode, st.ProxyURL, st.ProxyBypass = core.ProxyCustom, "socks5://127.0.0.1:1080", []string{"localhost", "127.0.0.1", "*.corp.example"}
			})
			s.openSettings("general")
			s.see("Network proxy")
			for range 3 { // the page's height is only known as it is laid out
				s.tt.Frame()
				s.tt.Scroll(900, 400, 0, 100000)
			}
			s.tt.Frame()
			shot(s.harness, "SettingsGeneralProxy")
		})
		t.Run("SettingsLabelsEdit", func(t *testing.T) {
			s := shotDesignMail(t, noAuto)
			s.openSettings("labels")
			s.see("Q4 Project")
			p := page(s)
			s.post(func() {
				i := slices.IndexFunc(s.app.labels, func(l core.Label) bool { return l.Name == "Q4 Project" })
				l := s.app.labels[i]
				l.Description = "Schedules, reviews and deliverables for the Q4 project. Lena Fischer and Mark Chen send most of it."
				p.labels.open(l)
			})
			shot(s.harness, "SettingsLabelsEdit")
		})
		rulesPage := func(t *testing.T) (*shotEnv, []core.Rule) {
			s := shotMail(t, noAuto)
			var out []core.Rule
			for _, r := range []core.Rule{
				{Enabled: true, Background: true, Doc: core.RuleDoc{Name: "File bills", Conditions: []core.RuleCondition{{Field: core.FieldSubject, Op: core.OpContains, Value: "invoice"}, {Field: core.FieldAttachments, Op: core.OpIs, Value: core.RuleYes}},
					Actions: []core.RuleAction{{Kind: core.ActionLabel, Label: "bill"}, {Kind: core.ActionPDF, Dir: "/Users/you/Bills", Naming: core.NamingPresets[0]}, {Kind: core.ActionArchive}}}},
				{Enabled: true, Doc: core.RuleDoc{Name: "Keep newsletters out of the inbox", Trigger: core.TriggerLabel, TriggerArg: "newsletter", Actions: []core.RuleAction{{Kind: core.ActionRead}, {Kind: core.ActionArchive}}}},
				{Enabled: false, Doc: core.RuleDoc{Name: "Forward invoices to your accountant", Conditions: []core.RuleCondition{{Field: core.FieldFrom, Op: core.OpContains, Value: "acme.example"}, {Field: core.FieldSubject, Op: core.OpContains, Value: "invoice"}},
					Actions: []core.RuleAction{{Kind: core.ActionForward, To: "accountant@company.example"}}}},
			} {
				r.Doc.Version, r.Doc.Match = core.RuleVersion, core.MatchAll
				if r.Doc.Trigger == "" {
					r.Doc.Trigger = core.TriggerReceive
				}
				id, err := s.env.Svc.SaveRule(ctx, r)
				if err != nil {
					t.Fatal(err)
				}
				r.ID = id
				out = append(out, r)
			}
			s.openSettings("rules")
			s.see("Keep newsletters out of the inbox")
			now := s.clock.Now()
			act := func(kind, state, failure string, a core.RuleAction) core.RuleActionResult {
				return core.RuleActionResult{Kind: kind, State: state, Failure: failure, Action: a}
			}
			ok := []core.RuleActionResult{
				act(core.ActionLabel, core.RuleActionDone, "", core.RuleAction{Kind: core.ActionLabel, Label: "Bills"}),
				act(core.ActionPDF, core.RuleActionDone, "", core.RuleAction{Kind: core.ActionPDF, Dir: "/Users/you/Bills", Naming: core.NamingPresets[0]}),
				act(core.ActionArchive, core.RuleActionDone, "", core.RuleAction{Kind: core.ActionArchive}),
			}
			s.post(func() {
				v := page(s).rules
				v.counts = map[int64]int{out[0].ID: 4, out[1].ID: 12}
				v.open = out[0].ID
				v.hits = []core.RuleHit{
					{RunID: 1, MessageID: 1, From: "Acme Cloud", Subject: "Invoice #1261 for October", At: now.Add(-48 * time.Minute), State: core.RuleRunDone, Actions: ok},
					{RunID: 2, MessageID: 2, From: "Northwind Airlines", Subject: "Invoice for booking NW-58213", At: now.Add(-26 * time.Hour), State: core.RuleRunDone, Actions: ok},
					{RunID: 3, MessageID: 3, From: "Finance", Subject: "October invoice issued, please check", At: now.Add(-72 * time.Hour), State: core.RuleRunFailed, Actions: []core.RuleActionResult{ok[0],
						act(core.ActionPDF, core.RuleActionFailed, core.RuleFailWrite, core.RuleAction{Kind: core.ActionPDF, Dir: "/Users/you/Bills", Naming: core.NamingPresets[0]}), act(core.ActionArchive, core.RuleActionNotRun, "", core.RuleAction{Kind: core.ActionArchive})}},
					{RunID: 4, MessageID: 0, From: "Acme Cloud", Subject: "Invoice #1198", At: now.Add(-120 * time.Hour), State: core.RuleRunDone, Actions: ok},
				}
			})
			s.tt.Frame()
			return s, out
		}
		t.Run("SettingsRulesList", func(t *testing.T) {
			s, _ := rulesPage(t)
			shotNow(s.harness, "SettingsRulesList")
		})
		t.Run("SettingsRulesDelete", func(t *testing.T) {
			s, rules := rulesPage(t)
			s.post(func() { v := page(s).rules; v.deleting, v.deleteOpen = &rules[0], true })
			shotNow(s.harness, "SettingsRulesDelete")
		})
		editor := func(t *testing.T, name string, doc core.RuleDoc) {
			s := shotMail(t, noAuto)
			s.openSettings("rules")
			s.see("New rule")
			doc.Version, doc.Name, doc.Trigger, doc.Match = core.RuleVersion, name, core.TriggerReceive, core.MatchAll
			s.post(func() { page(s).rules.openEditor(core.Rule{Enabled: true, Doc: doc}) })
			s.see("Existing mail")
			s.advance(5 * time.Second) // the preview's debounce
			s.until("the preview", func() bool { return !s.tt.HasText("Looking for matching mail…") })
			shot(s.harness, "SettingsRulesEditor"+strings.ReplaceAll(name, " ", ""))
		}
		t.Run("SettingsRulesEditorFilled", func(t *testing.T) {
			editor(t, "Acme Bills", core.RuleDoc{Conditions: []core.RuleCondition{{Field: core.FieldFrom, Op: core.OpContains, Value: "acme.example"}, {Field: core.FieldSubject, Op: core.OpContains, Value: "receipt"}},
				Actions: []core.RuleAction{{Kind: core.ActionLabel, Label: "bill"}, {Kind: core.ActionArchive}}})
		})
		t.Run("SettingsRulesEditorGroups", func(t *testing.T) {
			editor(t, "Acme Bills Grouped", core.RuleDoc{Conditions: []core.RuleCondition{
				{Match: core.MatchAny, Group: []core.RuleCondition{{Field: core.FieldFrom, Op: core.OpContains, Value: "acme.example"}, {Field: core.FieldFrom, Op: core.OpContains, Value: "acme-billing.example"}}},
				{Match: core.MatchAny, Group: []core.RuleCondition{{Field: core.FieldSubject, Op: core.OpContains, Value: "invoice"}, {Field: core.FieldSubject, Op: core.OpContains, Value: "receipt"}}}},
				Actions: []core.RuleAction{{Kind: core.ActionLabel, Label: "bill"}, {Kind: core.ActionArchive}}})
		})
		t.Run("SettingsRulesEditorFile", func(t *testing.T) {
			editor(t, "Save contract attachments", core.RuleDoc{Conditions: []core.RuleCondition{{Field: core.FieldSubject, Op: core.OpContains, Value: "contract"}},
				Actions: []core.RuleAction{{Kind: core.ActionAttachments, Dir: "/Users/you/Documents/Contracts", Subfolder: true, Naming: "{date} - {subject}_backup"}}})
		})
		t.Run("SettingsSignatureLinkBad", func(t *testing.T) {
			s := shotMail(t, noAuto)
			var ids []int64
			for _, sig := range []struct{ name, html string }{
				{"Work", "<p><b>Chen Wang</b></p><p>Product Manager · Company Inc.</p><p><a href=\"https://www.company.example\">www.company.example</a></p>"},
				{"Personal", "<p>Best,</p><p>Chen Wang</p>"},
			} {
				created, err := s.env.Svc.CreateSignature(ctx, sig.name)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := s.env.Svc.UpdateSignature(ctx, created.ID, core.SignaturePatch{HTML: &sig.html}); err != nil {
					t.Fatal(err)
				}
				ids = append(ids, created.ID)
			}
			for acc, id := range map[int64]int64{s.work.ID: ids[0], s.you.ID: ids[1]} {
				if _, err := s.env.Svc.UpdateAccount(ctx, acc, core.AccountPatch{SignatureID: &id}); err != nil {
					t.Fatal(err)
				}
			}
			s.app.load()
			s.until("the signatures", func() bool { return len(s.app.signatures) == 2 })
			s.openSettings("signatures")
			s.see("Personal")
			shot(s.harness, "SettingsSignatures")
			s.openSettings(signatureRoute(ids[0]))
			s.see("Default for")
			shot(s.harness, "SettingsSignatureDetail")
			s.post(func() {
				s.app.SignatureLink("https://www.company.example", func(string, bool) {})
				l := page(s).sigLink
				l.url, l.bad, l.focused = "www.company.example", true, true
			})
			shot(s.harness, "SettingsSignatureLinkBad")
		})
		t.Run("SettingsPluginsNative", func(t *testing.T) {
			s := shotMail(t, noAuto)
			shotInstall(t, s.harness, "deepl-translate", `{"name":"deepl-translate","version":"0.1.0","description":"Translates mail with DeepL, without a language model","main":"index.ts","permissions":{"mail":["read"],"net":["api.deepl.com"]}}`, `export default function (_ctx: any) {}`, false)
			shotPlugin(t, s.harness, "flight-cards", "NW", `{ title: "Flight", fields: [] }`)
			shotPlugin(t, s.harness, "attachment-check", "-", `{ title: "Attachment", fields: [] }`)
			s.openSettings("plugins")
			s.see("flight-cards")
			native := func(name, desc, reason string, enabled, grant bool) core.PluginInfo {
				return core.PluginInfo{Name: name, Version: "0.3.0", Description: plugins.Text{Default: desc}, Native: true, Enabled: enabled, NeedsGrant: grant, DisabledReason: reason,
					Trust: map[bool]string{true: "", false: "user"}[grant], LibraryHash: "9f86d081884c7d659a2feaa0c55ad0150a08"}
			}
			ext := page(s).ext
			s.post(func() {
				ext.plugins = append(ext.plugins, native("antigravity", "Use Gemini models through Antigravity", "", false, true), native("startlux", "Local judge model", "", true, false))
				ext.plugin = ""
				ext.later = map[string]bool{"antigravity": false, "deepl-translate": true}
			})
			shotNow(s.harness, "SettingsPluginsNative")
			s.post(func() {
				i := slices.IndexFunc(ext.plugins, func(p core.PluginInfo) bool { return p.Name == "startlux" })
				ext.plugins[i].Enabled, ext.plugins[i].DisabledReason = false, "trust_revoked"
				ext.plugin = "startlux"
				ext.later["antigravity"] = true
				native := &ext.plugins[i]
				native.Trust = ""
			})
			shotNow(s.harness, "SettingsPluginsRevoked")
			s.post(func() {
				ext.plugin, ext.loginPage, ext.loginPageOpen = "", "https://accounts.google.com/o/oauth2/auth", true
			})
			shotNow(s.harness, "SettingsPluginsLogin")
		})
		t.Run("SettingsMagpie", func(t *testing.T) {
			s := shotMail(t, noAuto)
			modelsSetup(s, "normal")
			s.openSettings("models")
			s.see("Anthropic")
			modelsStatus(s, "normal")
			m := page(s).models
			s.post(func() {
				m.services = append(m.services[:3:3], core.ModelService{ID: 98, Name: "magpie", Slug: "magpie", Provider: core.ProviderOther, Kind: ai.KindOpenAI, BaseURL: "http://127.0.0.1:47811/v1", ManagedBy: "magpie",
					Models: []string{"claude-sonnet-4.5", "gpt-5", "gemini-2.5"}, JudgeFormat: "decisions", JudgeModel: "magpie-judge",
					Status: map[string]core.CapStatus{core.CapGen: {State: "ok", LatencyMs: 96}}})
				s.app.settings.DefaultModel, s.app.settings.DefaultModelBy = "magpie/claude-sonnet-4.5", "magpie"
			})
			s.tt.Frame()
			shotNow(s.harness, "SettingsModelsManaged")
			s.openSettings("mcp")
			ext := page(s).ext
			tools := []core.MCPTool{{Name: "List issues in the workspace", ReadOnlyHint: true, Trusted: true}, {Name: "Get an issue by its ID", ReadOnlyHint: true, Trusted: true}, {Name: "Search Linear's documentation", ReadOnlyHint: true},
				{Name: "Create a new issue"}, {Name: "Update an existing issue"}, {Name: "Comment on an issue"}}
			linear := core.MCPServer{ID: 1, Name: "Linear", Transport: "HTTP", URL: "https://mcp.linear.app/mcp", Enabled: true, Granted: true, Tools: tools}
			s.post(func() { ext.servers, ext.mcp = []core.MCPServer{linear}, 1 })
			s.tt.Frame()
			shotNow(s.harness, "SettingsMCPLinear")
			s.post(func() {
				ext.servers = []core.MCPServer{linear, {ID: 2, Name: "magpie", Transport: "HTTP", URL: "http://127.0.0.1:47811/mcp", ManagedBy: "magpie"}}
				ext.mcp = 2
			})
			s.tt.Frame()
			shotNow(s.harness, "SettingsMCPManaged")
			s.openSettings("skills")
			s.post(func() {
				ext.skills = append([]core.SkillInfo{{Name: "research-brief", Icon: "sparkles", ManagedBy: "magpie", Enabled: true, Description: "Turn a thread into a short research brief with sources"},
					{Name: "meeting-notes", Icon: "sparkles", ManagedBy: "magpie", Description: "Pull decisions and action items out of a meeting thread"}}, ext.skills...)
			})
			s.tt.Frame()
			shotNow(s.harness, "SettingsSkillsManaged")
		})
		t.Run("SettingsAIAppsDirect", func(t *testing.T) {
			s := shotMail(t, noAuto)
			s.openSettings("clients")
			s.post(func() { s.app.settings.LocalAPI, s.app.settings.MCPSend = true, core.MCPSendDirect })
			s.tt.Frame()
			shotNow(s.harness, "SettingsAIAppsDirect")
		})
		t.Run("SettingsAbout", func(t *testing.T) {
			s := shotMail(t, noAuto)
			s.plat.mu.Lock()
			s.plat.latest = "1.40.0"
			s.plat.mu.Unlock()
			s.openSettings("about")
			s.see("Update to 1.40.0")
			shot(s.harness, "SettingsAboutUpdate")
		})
		recognition := func(t *testing.T, name string, serve http.HandlerFunc) {
			h := recognitionModelHarness(t, serve)
			h.resize(1440, 900)
			h.openSettings("masking")
			h.see(i18n.T("settings.masking.recognition_model.missing"))
			h.click(i18n.T("settings.masking.recognition_model"))
			shot(h, name)
		}
		t.Run("SettingsMaskingDownloading", func(t *testing.T) {
			recognition(t, "SettingsMaskingDownloading", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", "330781")
				w.Write(make([]byte, 1000))
				w.(http.Flusher).Flush()
				<-r.Context().Done()
			})
		})
		t.Run("SettingsMaskingFailed", func(t *testing.T) {
			recognition(t, "SettingsMaskingFailed", func(w http.ResponseWriter, r *http.Request) { w.Write(make([]byte, 330781)) })
		})
		t.Run("SettingsMaskLogStates", func(t *testing.T) {
			s := shotMail(t, noAuto)
			s.openSettings("masklog")
			s.see("Masking log")
			shotNow(s.harness, "SettingsMaskLogCleared")
			s.post(func() { // the design's sample, as SettingsMaskLog has it: two requests, one blocked
				at := s.clock.Now().Add(-time.Hour)
				p := page(s)
				p.maskLog = []core.MaskRecord{
					{At: at, Request: 2, Feature: "skill", Kind: "EMAIL", Category: "emails", First: "h", Len: 16, Action: core.MaskMask, Source: core.MaskSourceRule},
					{At: at, Request: 2, Feature: "skill", Kind: "ID_CARD", Category: "ids", First: "3", Len: 18, Action: core.MaskBlock, Source: core.MaskSourceRule},
					{At: at.Add(-time.Hour), Request: 1, Feature: "assistant", Kind: "NAME", Category: "names", Len: 2, Action: core.MaskMask, Source: core.MaskSourceRecognizer},
				}
				p.logFilter.result, p.logFilter.open = core.MaskBlock, map[string]bool{"2": true}
			})
			shotNow(s.harness, "SettingsMaskLogBlocked")
		})
		t.Run("SettingsPages", func(t *testing.T) {
			s := shotMail(t, noAuto)
			for _, v := range []struct{ sec, see, name string }{
				{"security", "Sender Security", "SettingsSecurity"}, {"labs", "JMAP accounts", "SettingsLabs"}, {"about", "Check for Updates", "SettingsAbout"},
				{"skills", "Format", "SettingsSkills"}, {"mcp", "Add server", "SettingsMCP"}, {"features", "Mail summaries", "SettingsFeatures"},
			} {
				s.openSettings(v.sec)
				s.see(v.see)
				shot(s.harness, v.name)
			}
		})
	})
	t.Run("Toasts", func(t *testing.T) {
		s := shotMail(t, noQuick)
		openLena(s)
		s.app.toastAs(kit.ToastSuccess, "MailSent")
		s.app.toastAs(kit.ToastWarning, "Skipped work@company.example: no archive folder")
		s.app.toasts = append(s.app.toasts, ui.Toast{ID: "archived", Title: "Archived 3 emails", Action: "Undo", Data: kit.ToastData{Deadline: s.clock.Now().Add(core.UndoArchiveWindow)}})
		s.see("Undo")
		s.tt.Advance(2 * theme.MotionBase)
		shot(s.harness, "Toasts")
		front, _ := s.tt.Find("Undo")
		s.tt.Move(front.X+front.W/2, front.Y+front.H/2)
		s.tt.Advance(2 * theme.MotionBase)
		shot(s.harness, "ToastsExpanded")
	})
	t.Run("SettingsAccountDialogs", func(t *testing.T) {
		s := shotMail(t, noAuto)
		s.openSettings(accountRoute(s.you.ID))
		s.see("Signature")
		page := func() *settingsPage { return s.app.pages[PageSettings].(*settingsPage) }
		open := func(kind, name string, setup func(*settingsPage)) {
			s.post(func() {
				acc, _ := s.app.accountByID(s.you.ID)
				p := page()
				p.openDialog(kind, acc)
				if setup != nil {
					setup(p)
				}
			})
			s.tt.Advance(2 * theme.MotionBase)
			shot(s.harness, name)
			s.post(page().closeDialog)
			s.tt.Advance(2 * theme.MotionBase)
		}
		open("password", "SettingsAccountPassword", func(p *settingsPage) { p.secret = "abcdefghijklmnop" })
		open("servers", "SettingsAccountServers", nil)
		open("cache", "SettingsAccountCache", nil)
		open("remove", "SettingsAccountRemove", nil)
		s.post(func() {
			p := page()
			p.importPath, p.importOpen = "accounts.json", true
			p.importPreview = core.AccountImportPreview{Accounts: []core.AccountImportEntry{
				{Email: "lisa@163.com", Name: "Lisa Wang", Signature: "Work", ReceivingProtocol: "imap", ReceivingHost: "imap.163.com", ReceivingPort: 993,
					SendingProtocol: "smtp", SendingHost: "smtp.163.com", SendingPort: 465, Username: "lisa@163.com"},
				{Email: "ops@company.example", Name: "Ops on call", ReceiveOnly: true, AIInstructions: true, Username: "ops", ReceivingProtocol: "imap",
					ReceivingHost: "mail.company.example", ReceivingPort: 993, SendingProtocol: "smtp", SendingHost: "mail.company.example", SendingPort: 587},
				{Email: "you@example.com", Existing: true, Username: "you@example.com", ReceivingProtocol: "imap", ReceivingHost: "imap.qq.com", ReceivingPort: 993,
					SendingProtocol: "smtp", SendingHost: "smtp.qq.com", SendingPort: 465},
			}}
		})
		s.tt.Advance(2 * theme.MotionBase)
		shot(s.harness, "SettingsAccountImport")
	})
	t.Run("SettingsAccountKinds", func(t *testing.T) {
		s := shotMail(t, noAuto)
		arch, err := s.env.Svc.AddLocalArchive(context.Background(), "Archive 2023")
		if err != nil {
			t.Fatal(err)
		}
		s.post(s.app.load)
		s.until("the archive", func() bool { _, ok := s.app.accountByID(arch.ID); return ok })
		s.openSettings(accountRoute(arch.ID))
		s.tt.Frame()
		shot(s.harness, "SettingsAccountArchive")
		s.post(func() {
			s.app.loads.Stop()
			s.app.addressBooks = []core.AddressBook{{
				ID: 9, Preset: core.PresetCustom, Name: "Nextcloud", URL: "https://cloud.example.org/remote.php/dav", AuthType: "password", Username: "me",
				Status: "ok", LastSyncedAt: s.clock.Now().Add(-5 * time.Minute),
				Collections: []core.AddressBookCollection{{ID: 2, AddressBookID: 9, Href: "/contacts/", Name: "Contacts", Enabled: true, CardCount: 248},
					{ID: 3, AddressBookID: 9, Href: "/colleagues/", Name: "Colleagues", Enabled: true, CardCount: 36}},
			}}
			s.app.navigate(Route{Page: PageSettings, Settings: addressBookRoute(9)})
		})
		s.tt.Frame()
		shot(s.harness, "SettingsAddressBook")
	})
	t.Run("AddAccountSheet", func(t *testing.T) {
		s := shotMail(t, noAuto)
		s.openSettings(accountRoute(s.you.ID))
		s.app.openAddAccount()
		s.see("Add account")
		s.fill("Email address", "12345678@qq.com")
		s.advance(debounce)
		s.see("Recognized: QQ Mail")
		shot(s.harness, "AddAccountSheet")
	})
	t.Run("AddAccountConnected", func(t *testing.T) {
		plaintext(t)
		s := shotMail(t, noAuto)
		s.openSettings(accountRoute(s.you.ID))
		s.app.openAddAccount()
		s.see("Add account")
		s.fill("Email address", "12345678@qq.com")
		s.advance(debounce)
		s.see("Recognized: QQ Mail")
		s.click("Continue")
		s.see("Authorization code")
		s.fill("Authorization code", "abcdefghijklmnop")
		shot(s.harness, "AddAccountPassword")
		s.manualServers()
		s.fill("Authorization code", "secret") // the test servers' password
		shot(s.harness, "AddAccountManual")
		s.click("Connect")
		s.see("Connected")
		s.tt.Advance(confettiLife)
		shot(s.harness, "AddAccountConnected")
		s.click("Done")
		s.until("the new account's settings", func() bool { return s.app.addAccount == nil && s.app.route.Settings != accountRoute(s.you.ID) })
		s.see("Default sending account")
		shot(s.harness, "AddAccountNewAccount")
	})
	// onboarding starts the first run, on fake servers for the checks.
	onboarding := func(t *testing.T) *harness {
		plaintext(t)
		h := newHarness(t)
		h.resize(1440, 900)
		h.firstRun()
		return h
	}
	qq := func(h *harness) {
		h.fill("Email address", "12345678@qq.com")
		h.advance(debounce)
		h.see("Recognized: QQ Mail")
	}
	t.Run("Onboarding", func(t *testing.T) {
		h := onboarding(t)
		qq(h)
		shot(h, "Onboarding")
		h.click("Continue")
		h.see("Authorization code")
		h.fill("Authorization code", "abcdefghijk")
		shot(h, "OnboardingPassword")
		h.manualServers()
		shot(h, "OnboardingManualServers")
		h.fill("Authorization code", "wrong")
		h.click("Connect")
		h.see("Couldn't connect")
		h.see("Waiting for the step above")
		shot(h, "OnboardingError")
	})
	t.Run("OnboardingDone", func(t *testing.T) {
		h := onboarding(t)
		qq(h)
		h.click("Continue")
		h.see("Authorization code")
		h.manualServers()
		h.fill("Authorization code", "secret")
		h.click("Connect")
		h.see("Connected")
		shot(h, "OnboardingDone")
	})
	t.Run("OnboardingOAuth", func(t *testing.T) {
		h := onboarding(t)
		h.app.oauth = &fakeOAuth{flows: map[string]chan flowResult{}}
		h.click("Outlook / Hotmail")
		h.see("The sign-in page is open in your browser")
		shot(h, "OnboardingOAuth")
	})
	t.Run("OnboardingOwnOAuthClient", func(t *testing.T) {
		h := onboarding(t)
		h.click("Gmail")
		h.see("App password")
		shot(h, "OnboardingGmail")
		h.fill("Email address", "me@gmail.com")
		h.click("Sign in with browser")
		h.see("Drop the downloaded client_secret_….json here")
		shot(h, "OnboardingOwnOAuthClient")
		h.click("Thunderbird's public client")
		h.see("Phygital Mail is not affiliated with Mozilla")
		shot(h, "OnboardingPublicOAuthClient")
	})
}
