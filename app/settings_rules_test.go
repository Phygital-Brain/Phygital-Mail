package app

import (
	"context"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/egoist/mygo/ui"
)

// A folder synced while the rules settings are open is offered to a folder
// condition there, without going back to Mail.
func TestSettingsRulesFolderConditionFollowsSync(t *testing.T) {
	h, acc := withAccount(t)
	p := h.openSettings("rules")
	if err := h.env.IMAP(acc.ID).User.Create("Clients", nil); err != nil {
		t.Fatal(err)
	}
	h.syncNow(acc)
	h.until("the new folder offered", func() bool {
		h.advance(refreshEvery)
		return slices.ContainsFunc(folderOptions(h.app, p.rules.folders, acc.ID), func(o kit.Option[string]) bool { return o.Label == "Clients" })
	})
}

// saveRule saves the rule in the editor through the save sheet.
func (h *harness) saveRule() {
	h.t.Helper()
	h.click("Save")
	h.click("Save and Turn On")
}

func (h *harness) rules() []core.Rule {
	h.t.Helper()
	rs, err := h.env.Svc.Rules(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	return rs
}

// A rule made in the editor labels the matching mail that arrives next; its
// switch turns it off.
func TestSettingsRulesCreate(t *testing.T) {
	h, acc := withAccount(t)
	h.openSettings("rules")
	h.see("No rules yet")
	h.click("New rule")
	h.click("Value")
	h.typeText("billing@")
	h.saveRule()
	h.see("Saved “Untitled rule”")
	h.see("New mail arrives · Sender contains billing@ → Label “Codes”")
	rs := h.rules()
	if len(rs) != 1 || !rs[0].Enabled || rs[0].Doc.Conditions[0].Value != "billing@" || rs[0].Doc.Actions[0].Label != "otp" {
		t.Fatalf("rules %+v", rs)
	}

	h.env.Deliver(t, acc.ID, "INBOX", coretest.Msg("billing@shop.example", acc.Email, "Your bill", "x"))
	h.env.Deliver(t, acc.ID, "INBOX", coretest.Msg("bob@example.com", acc.Email, "Hello", "x"))
	otp := h.labelID("otp")
	labeled := func(subject string) bool {
		page, err := h.env.Svc.ListMessages(context.Background(), core.View{Unified: "inbox"}, "", 10)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range page.Items {
			if m.Subject == subject {
				ls, err := h.env.Svc.MessageLabels(context.Background(), []int64{m.ID})
				return err == nil && len(ls[m.ID]) == 1 && ls[m.ID][0].LabelID == otp
			}
		}
		return false
	}
	h.until("the bill labeled", func() bool { return labeled("Your bill") })
	if labeled("Hello") {
		t.Error("the other mail was labeled")
	}

	h.click("Enable “Untitled rule”")
	h.until("the rule off", func() bool { return !h.rules()[0].Enabled })
}

func TestSettingsRulesBlockAction(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("rules")
	h.click("New rule")
	h.click("Value")
	h.typeText("spammer@")
	h.click("Apply label")
	h.click(i18n.T("settings.rules.action.block"))
	h.saveRule()
	h.see("Saved “Untitled rule”")
	rs := h.rules()
	if len(rs) != 1 || rs[0].Doc.Actions[0].Kind != core.ActionBlock {
		t.Fatalf("expected rule action to be block, got %+v", rs)
	}
}

// The editor offers a condition on the mail's age in whole days.
func TestSettingsRulesAgeCondition(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("rules")
	h.click("New rule")
	h.click("Field")
	h.click("Age")
	h.see("Days")
	h.saveRule()
	h.see("older than 30 days")
	rs := h.rules()
	if len(rs) != 1 || rs[0].Doc.Conditions[0].Field != core.FieldAge || rs[0].Doc.Conditions[0].Value != "30" {
		t.Fatalf("rules %+v", rs)
	}
}

// A rule's conditions go into groups: the button on a bracket's line switches
// its and or or, a group removed down to one leaves plain conditions, and Add condition group
// makes a group of the conditions so far.
func TestSettingsRulesConditionGroups(t *testing.T) {
	h, _ := withAccount(t)
	stripe := core.RuleCondition{Field: core.FieldFrom, Op: core.OpContains, Value: "stripe.com"}
	aws := core.RuleCondition{Field: core.FieldFrom, Op: core.OpContains, Value: "aws.example"}
	attached := core.RuleCondition{Field: core.FieldAttachments, Op: core.OpIs, Value: core.RuleYes}
	h.app.EditRule(core.Rule{Enabled: true, Doc: core.RuleDoc{Version: core.RuleVersion, Name: "云服务", Trigger: core.TriggerReceive, Match: core.MatchAll,
		Conditions: []core.RuleCondition{{Match: core.MatchAny, Group: []core.RuleCondition{stripe, aws}}, {Match: core.MatchAll, Group: []core.RuleCondition{attached}}},
		Actions:    []core.RuleAction{{Kind: core.ActionStar}}}}, 0, 0, "")
	h.openSettings("rules")
	h.click("Now “AND”. Click to switch")
	h.saveRule()
	h.see(") or ") // the list says its groups, and the and it was switched to or
	d := h.rules()[0].Doc
	if d.Match != core.MatchAny || d.Conditions[0].Match != core.MatchAny || len(d.Rows()) != 3 {
		t.Fatalf("saved %+v", d)
	}

	h.click("Show recent hits")
	h.click("Edit Rule")
	h.click("Remove this group") // the first: the last group's conditions are plain again
	h.click("Save")
	h.click("Save and Turn On")
	h.see("New mail arrives · Has attachments → Star")
	d = h.rules()[0].Doc
	if len(d.Conditions) != 1 || d.Conditions[0].Group != nil || d.Conditions[0].Field != core.FieldAttachments || d.Match != core.MatchAll {
		t.Fatalf("after removing a group %+v", d)
	}

	h.click("Edit Rule")
	h.click(i18n.T("settings.rules.cond_group.add"))
	h.see("Remove this group") // the condition so far is one group, the two new rows another
	h.click("Cancel")
	if d := h.rules()[0].Doc; len(d.Conditions) != 1 {
		t.Fatalf("saved without saving %+v", d)
	}
}

// Adding a group adds two conditions: with room for one, it does nothing, so
// the editor never builds a rule validRule refuses.
func TestSettingsRulesConditionGroupNeedsRoom(t *testing.T) {
	h, _ := withAccount(t)
	row := core.RuleCondition{Field: core.FieldSubject, Op: core.OpContains, Value: "a"}
	conds := slices.Repeat([]core.RuleCondition{row}, core.MaxRuleConditions-1)
	h.app.EditRule(core.Rule{Enabled: true, Doc: core.RuleDoc{Version: core.RuleVersion, Name: "满", Trigger: core.TriggerReceive, Match: core.MatchAll,
		Conditions: conds, Actions: []core.RuleAction{{Kind: core.ActionStar}}}}, 0, 0, "")
	h.openSettings("rules")
	h.click(i18n.T("settings.rules.cond_group.add"))
	if h.tt.HasText("Remove this group") {
		t.Fatal("a group added past the limit")
	}

	grouped := []core.RuleCondition{{Match: core.MatchAny, Group: conds[:len(conds)-1]}, {Match: core.MatchAll, Group: conds[:1]}}
	h.app.pages[PageSettings].(*settingsPage).rules.openEditor(core.Rule{Enabled: true, Doc: core.RuleDoc{Version: core.RuleVersion, Name: "满", Trigger: core.TriggerReceive, Match: core.MatchAll,
		Conditions: grouped, Actions: []core.RuleAction{{Kind: core.ActionStar}}}})
	h.tt.Frame()
	h.click(i18n.T("settings.rules.cond_group.add"))
	if d := h.app.pages[PageSettings].(*settingsPage).rules.edit.Doc; len(d.Conditions) != 2 {
		t.Fatalf("a group added past the limit: %d groups", len(d.Conditions))
	}
}

// A rule set to In the background is tagged in the list and, while enabled, keeps
// Phygital Mail receiving when the window closes with Background receiving at Stop when the window closes.
func TestSettingsRulesBackground(t *testing.T) {
	h, _ := notifyHarness(t, func(st *core.Settings) { st.BackgroundReceive = core.BackgroundReceiveStopOnClose })
	if h.app.KeepInBackground() {
		t.Fatal("Background receiving keeps receiving")
	}
	h.openSettings("rules")
	h.click("New rule")
	h.click("Value")
	h.typeText("billing@")
	h.saveRule()
	h.see("New mail arrives · Sender contains billing@")
	if h.tt.HasText("In the background") || h.app.KeepInBackground() {
		t.Fatal("a rule not set to In the background is tagged or keeps Phygital Mail running")
	}

	h.click("Show recent hits")
	h.click("Edit Rule")
	h.click("In the background")
	h.saveRule()
	h.until("the rule in the background", func() bool { rs := h.rules(); return len(rs) == 1 && rs[0].Background })
	h.see("In the background")
	if !h.app.KeepInBackground() {
		t.Error("closing the window would quit")
	}
	h.click("Enable “Untitled rule”")
	h.until("the rule off", func() bool { return !h.app.KeepInBackground() })
}

// An action added in the editor runs after the first; the rule's history
// shows the hit with each result, and undo puts the message back.
func TestSettingsRulesHistoryUndo(t *testing.T) {
	h, acc := withAccount(t)
	h.openSettings("rules")
	h.click("New rule")
	h.click("Value")
	h.typeText("billing@")
	h.click("Add action")
	h.see("Organize")
	h.click("Mark as read")
	h.saveRule()
	h.see("New mail arrives · Sender contains billing@ → Label “Codes” → Mark as read")

	h.env.Deliver(t, acc.ID, "INBOX", coretest.Msg("billing@shop.example", acc.Email, "Your bill", "x"))
	id := h.rules()[0].ID
	h.until("the hit", func() bool {
		hs, err := h.env.Svc.RuleHits(context.Background(), id)
		return err == nil && len(hs) == 1 && hs[0].State == core.RuleRunDone
	})
	h.waitMail("the hit counted", func() bool { return h.tt.HasText("Last 7 days: 1") })
	h.click("Show recent hits")
	h.see("Your bill")
	h.see(i18n.T("settings.rules.hits.note")) // what the hits allow, beside Delete Rule and Edit Rule
	h.see("Mark as read")
	h.click("Undo")
	h.see("Undone")
	hs, err := h.env.Svc.RuleHits(context.Background(), id)
	if err != nil || hs[0].Actions[1].State != core.RuleActionUndone {
		t.Fatalf("hits %+v %v", hs, err)
	}
}

// Saving a forward asks to confirm its recipient: going back saves nothing,
// confirming saves the rule with the recipient confirmed, tagged Sends out.
func TestSettingsRulesForwardConfirm(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("rules")
	h.click("New rule")
	h.click("Value")
	h.typeText("billing@")
	h.click("Action 1")
	h.click("Forward to")
	h.click("Recipient’s address")
	h.typeText("carol@example.com")
	h.click("Save")
	h.see("Confirm the forward recipient")
	h.see("First time to this address")
	h.click("Go back and edit")
	if rs := h.rules(); len(rs) != 0 {
		t.Fatalf("saved without confirming: %+v", rs)
	}

	h.click("Save")
	h.click("Confirm recipient")
	h.click("Save and Turn On")
	h.until("the rule saved", func() bool { return len(h.rules()) == 1 })
	if r := h.rules()[0]; len(r.Confirmed) != 1 || r.Confirmed[0] != "carol@example.com" || r.Doc.Actions[0].To != "carol@example.com" {
		t.Fatalf("rule %+v", r)
	}
	h.see("Sends out")
	h.see("Forward to carol@example.com")
}

// The confirmation says which account a forward goes out from: for a rule
// on all accounts, the one that received the mail; for one account, it.
func TestSettingsRulesForwardConfirmSender(t *testing.T) {
	for _, scoped := range []bool{false, true} {
		t.Run(map[bool]string{false: "all", true: "scoped"}[scoped], func(t *testing.T) {
			h, acc := withAccount(t)
			h.openSettings("rules")
			h.click("New rule")
			h.click("Value")
			h.typeText("billing@")
			if scoped {
				h.click("All Accounts")
				h.click(accountName(acc))
			}
			h.click("Action 1")
			h.click("Forward to")
			h.click("Recipient’s address")
			h.typeText("carol@example.com")
			h.click("Save")
			h.see("Confirm the forward recipient")
			fromReceiver, fromAccount := "Sent from the account that received it", "Sent from "+acc.Email+";"
			h.see(map[bool]string{false: fromReceiver, true: fromAccount}[scoped])
			if h.tt.HasText(map[bool]string{false: fromAccount, true: fromReceiver}[scoped]) {
				t.Errorf("scoped=%v: the confirmation names the other scope's sender", scoped)
			}
		})
	}
}

// The editor lists the existing mail its conditions match once typing
// pauses; saving can run the rule once over it.
func TestSettingsRulesPreviewRunsOnExisting(t *testing.T) {
	h, acc := withAccount(t)
	h.env.Deliver(t, acc.ID, "INBOX", coretest.Msg("billing@shop.example", acc.Email, "Your bill", "x"))
	h.env.Deliver(t, acc.ID, "INBOX", coretest.Msg("bob@example.com", acc.Email, "Hello", "x"))
	h.env.Deliver(t, acc.ID, "INBOX", coretest.Msg("billing@shop.example", acc.Email, "Old bill", "x", coretest.Date(time.Now().AddDate(0, 0, -90))))
	h.openSettings("rules")
	h.click("New rule")
	h.click("Value")
	h.typeText("billing@")
	h.advance(debounce)
	h.see("2 match.")
	h.see("Last 30 days")
	h.see("Your bill")
	if r, ok := h.tt.Find("Your bill"); !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("preview message row not visible: ok=%v bounds=%+v", ok, r)
	}
	if h.tt.HasText("Hello") || h.tt.HasText("Old bill") {
		t.Error("other mail, or mail older than 30 days, is listed")
	}
	h.click("Save")
	h.see("Save “Untitled rule”")
	h.see("Runs only: Label “Codes”.")
	h.click("Also handle the 2 existing messages")
	h.click("Save and Turn On")
	h.see("Saved “Untitled rule”; handling the existing 2 emails")
	h.until("both bills labeled by the one-time run", func() bool {
		rs := h.rules()
		if len(rs) != 1 {
			return false
		}
		hs, err := h.env.Svc.RuleHits(context.Background(), rs[0].ID)
		return err == nil && len(hs) == 2 && hs[0].State == core.RuleRunDone && hs[1].State == core.RuleRunDone
	})
}

// No rule exists at first; a template opens the editor filled in and saves
// nothing until the user does.
func TestSettingsRulesTemplate(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("rules")
	h.see("No rules yet")
	h.click("Use template “Move suspicious mail to Junk”")
	h.see("The security check flags it")
	h.see("Move to Junk")
	if len(h.rules()) != 0 {
		t.Fatal("a template saved a rule")
	}
	h.click("Cancel")
	h.see("No rules yet")
	if len(h.rules()) != 0 {
		t.Fatal("cancel saved a rule")
	}
}

// Create Rule for Similar Mail… opens the editor with the sender filled in and offers
// the subject's word and the attachments as conditions.
func TestSettingsRulesFromMail(t *testing.T) {
	h, acc := withAccount(t)
	h.env.Deliver(t, acc.ID, "INBOX", coretest.Msg("AWS <billing@aws.example>", acc.Email, "Your AWS invoice is available", "x",
		coretest.Attachment("a.pdf", "application/pdf", []byte("%PDF"))))
	h.waitMail("the mail listed", func() bool { return h.tt.HasText("Your AWS invoice is available") })
	if err := h.tt.RightClick("Your AWS invoice is available"); err != nil {
		t.Fatal(err)
	}
	if err := h.tt.ChooseMenuItem("Create Rule for Similar Mail…"); err != nil {
		t.Fatal(err)
	}
	h.see("Sender filled in from “Your AWS invoice is available”. Also match on these?")
	h.click("＋ Subject contains invoice")
	h.click("＋ Has attachments")
	h.saveRule()
	h.until("the rule saved", func() bool { return len(h.rules()) == 1 })
	d := h.rules()[0].Doc
	want := []core.RuleCondition{{Field: core.FieldFrom, Op: core.OpContains, Value: "billing@aws.example"},
		{Field: core.FieldSubject, Op: core.OpContains, Value: "invoice"}, {Field: core.FieldAttachments, Op: core.OpIs, Value: core.RuleYes}}
	if d.Name != "Mail from AWS" || !reflect.DeepEqual(d.Conditions, want) {
		t.Fatalf("rule %+v", d)
	}
}

// Assistant's Edit in the Editor opens the editor filled in with its proposal, quoting
// what was asked; it is saved only from there, its forward recipient
// confirmed as any other's.
func TestSettingsRulesFromAssistant(t *testing.T) {
	h, _ := withAccount(t)
	h.app.EditRule(core.Rule{Enabled: true, Doc: core.RuleDoc{Version: core.RuleVersion, Name: "Stripe 发票转给会计", Trigger: core.TriggerReceive, Match: core.MatchAll,
		Conditions: []core.RuleCondition{{Field: core.FieldFrom, Op: core.OpContains, Value: "stripe.com"}},
		Actions:    []core.RuleAction{{Kind: core.ActionForward, To: "acct@company.example"}}}}, 7, 0, "Stripe 的发票转给会计")
	h.see("Assistant filled in this rule from what you said. Check it, then click Save: it takes effect only then.")
	h.see("“Stripe 的发票转给会计”")
	h.see("Back to Conversation")
	if rs := h.rules(); len(rs) != 0 {
		t.Fatalf("saved before the user did: %+v", rs)
	}
	h.click("Save")
	h.see("Confirm the forward recipient")
	h.click("Confirm recipient")
	h.click("Save and Turn On")
	h.until("the rule saved", func() bool { return len(h.rules()) == 1 })
	if r := h.rules()[0]; r.Doc.Conditions[0].Value != "stripe.com" || len(r.Confirmed) != 1 {
		t.Fatalf("rule %+v", r)
	}
}

// EditRule with no settings page to open does nothing rather than panic.
func TestEditRuleWithoutSettingsPage(t *testing.T) {
	h, _ := withAccount(t)
	settings := h.app.pages[PageSettings]
	delete(h.app.pages, PageSettings)
	t.Cleanup(func() { h.app.pages[PageSettings] = settings })
	h.app.EditRule(core.Rule{}, 0, 0, "")
}

// Assistant's actions are listed but not chosen until Intelligence's Let rules use Assistant
// is on; the note on why shows while the add-action menu is open.
func TestSettingsRulesAssistantActionsNeedTheSwitch(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("rules")
	h.click("New rule")
	note := "Assistant’s actions send mail to the model and are off by default. Turn on “Let rules use Assistant” in Intelligence › Features to choose them."
	if h.tt.HasText(note) {
		t.Error("the note shows with the menu closed")
	}
	h.click("Add action")
	h.see(note)
	h.see("Turn on in Intelligence first")
}

// Delete Rule asks first, then deletes the rule and its hits.
func TestSettingsRulesDelete(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("rules")
	h.click("New rule")
	h.click("Value")
	h.typeText("billing@")
	h.saveRule()
	h.until("the rule saved", func() bool { return len(h.rules()) == 1 })
	h.click("Show recent hits")
	h.click("Delete Rule")
	h.see("Delete “Untitled rule”?")
	h.tt.Advance(2 * theme.MotionBase)
	h.tt.Frame()
	if px := h.tt.Image().RGBAAt(640, 800); px.R > 235 { // the scrim over the white panel: modal even while it draws nothing
		t.Fatalf("the dialog is not drawn: %v", px)
	}
	h.click("Cancel")
	if len(h.rules()) != 1 {
		t.Fatal("cancel deleted the rule")
	}
	h.click("Delete Rule")
	h.click("Delete")
	h.until("the rule deleted", func() bool { return len(h.rules()) == 0 })
	h.see("Deleted “Untitled rule”")
	h.see("No rules yet")
}

// The trigger can be kept to one account; the rule stores its id, and the
// list says which.
func TestSettingsRulesAccountScope(t *testing.T) {
	h, acc := withAccount(t)
	h.openSettings("rules")
	h.click("New rule")
	h.see("All Accounts")
	h.click("Value")
	h.typeText("billing@")
	h.click("All Accounts")
	h.click(accountName(acc)) // the option is an item of the system menu, which takes no keys here
	h.saveRule()
	h.until("the rule saved", func() bool { return len(h.rules()) == 1 })
	if d := h.rules()[0].Doc; d.Account != acc.ID {
		t.Fatalf("rule %+v", d)
	}
	h.see("New mail arrives in " + accountName(acc) + " · Sender contains billing@")
}

// The templates are the design's six.
func TestSettingsRulesTemplates(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("rules")
	for _, name := range []string{"File bills", "Keep newsletters out of the inbox", "Move suspicious mail to Junk", "Forward invoices to your accountant", "Save contract attachments", "Draft replies to clients"} {
		h.see(name)
	}
	h.click("Use template “File bills”")
	h.see("Export PDF to")
	h.click("Cancel")
	// Without Intelligence's switch the reply template leaves out Assistant's action and says why.
	h.click("Use template “Draft replies to clients”")
	h.see("Assistant’s actions send mail to the model and are off by default. Turn on “Let rules use Assistant” in Intelligence › Features to choose them.")
}

// Dragging a rule's row moves it where the list shows, as the labels' do.
// The order is the one the rules run in.
func TestSettingsRulesReorder(t *testing.T) {
	h, _ := withAccount(t)
	for _, name := range []string{"A", "B", "C"} {
		doc := core.RuleDoc{Version: core.RuleVersion, Name: name, Trigger: core.TriggerReceive, Match: core.MatchAll,
			Actions: []core.RuleAction{{Kind: core.ActionStar}}}
		if _, err := h.env.Svc.SaveRule(context.Background(), core.Rule{Doc: doc, Enabled: true}); err != nil {
			t.Fatal(err)
		}
	}
	h.openSettings("rules")
	h.see("C")
	names := func() string {
		var s string
		for _, r := range h.rules() {
			s += r.Doc.Name
		}
		return s
	}
	first, _ := h.tt.Find("Enable “A”")
	second, _ := h.tt.Find("Enable “B”")
	row := second.Y - first.Y
	// drag moves the row at from by rows rows, as the labels' test does.
	drag := func(from int, rows float32) {
		h.t.Helper()
		x, y := first.X+first.W+row*2, first.Y+first.H/2+row*float32(from) // on the row, right of its switch
		h.tt.Move(x, y)
		h.tt.Press(x, y)
		h.tt.Move(x, y+row*rows/2)
		h.tt.Move(x, y+row*rows)
		h.tt.Release(x, y+row*rows)
		h.drain()
	}
	drag(0, 2)
	h.until("A moved after C", func() bool { return names() == "BCA" })
	drag(2, -2.4) // past the top row's middle
	h.until("A moved before B", func() bool { return names() == "ABC" })
}

// Opening a rule's hits grows the list, and closing them takes it back to
// as tall as it was, in the next frame.
func TestSettingsRulesListHeight(t *testing.T) {
	h, _ := withAccount(t)
	for _, name := range []string{"A", "B", "C"} {
		doc := core.RuleDoc{Version: core.RuleVersion, Name: name, Trigger: core.TriggerReceive, Match: core.MatchAll,
			Actions: []core.RuleAction{{Kind: core.ActionStar}}}
		if _, err := h.env.Svc.SaveRule(context.Background(), core.Rule{Doc: doc, Enabled: true}); err != nil {
			t.Fatal(err)
		}
	}
	h.openSettings("rules")
	h.see("C")
	h.tt.Frame()
	foot := func() float32 { r, _ := h.tt.Find(i18n.T("settings.rules.list.foot")); return r.Y }
	closed := foot()
	h.click("Show recent hits")
	h.see("Delete Rule")
	h.tt.Frame()
	if open := foot(); open <= closed {
		t.Fatalf("the list did not grow: %v, closed %v", open, closed)
	}
	h.click("Hide recent hits")
	h.tt.Frame()
	h.tt.Frame()
	if got := foot(); got != closed {
		t.Fatalf("the list is %v from its closed place", got-closed)
	}
}

// Every language's inter-group connector pill and group match toggle fit their
// labels with room for the chevron and flip match mode on click.
func TestSettingsRulesLogicButtonFitsAllLocales(t *testing.T) {
	t.Cleanup(func() { i18n.SetLanguage("en") })
	for _, lang := range i18n.Catalog.Languages() {
		i18n.SetLanguage(lang)
		for _, m := range []string{core.MatchAll, core.MatchAny} {
			outer, inner := m, m
			var wordW, matchW float32
			tt := ui.NewTester(func(c *ui.Context) {
				word := i18n.T("settings.rules.logic." + outer)
				wordW, _ = c.MeasureText(0, ui.Span{Text: word})
				match := i18n.T("settings.rules.match." + inner)
				matchW, _ = c.MeasureText(0, ui.Span{Text: match})
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					condGroupConnector(c, &outer)
					condMatchButton(c, &inner)
				})
			}, 400, 120)
			word := i18n.T("settings.rules.logic." + m)
			r, ok := tt.Find(i18n.Tf("settings.rules.logic.flip", word))
			if !ok {
				t.Fatalf("%s/%s: connector %q not found", lang, m, word)
			}
			if r.W < wordW+16 {
				t.Errorf("%s/%s (%q): connector=%+v wordW=%v", lang, m, word, r, wordW)
			}
			match := i18n.T("settings.rules.match." + m)
			mr, ok := tt.Find(i18n.Tf("settings.rules.logic.flip", match))
			if !ok {
				t.Fatalf("%s/%s: match button %q not found", lang, m, match)
			}
			if mr.W < matchW+16 {
				t.Errorf("%s/%s (%q): matchBtn=%+v matchW=%v", lang, m, match, mr, matchW)
			}
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			tt.ClickAt(mr.X+mr.W/2, mr.Y+mr.H/2)
			if outer == m || inner == m {
				t.Errorf("%s/%s: clicking did not flip outer=%q inner=%q", lang, m, outer, inner)
			}
		}
	}
}

// Dragging an action's grip handle reorders the actions inside the Then card.
func TestSettingsRulesActionDragReorder(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("rules")
	h.click("New rule")
	h.click("Value")
	h.typeText("billing@")
	h.click("Add action")
	h.click("Archive")
	rv := h.app.pages[PageSettings].(*settingsPage).rules
	if len(rv.edit.Doc.Actions) != 2 || rv.edit.Doc.Actions[0].Kind != core.ActionLabel || rv.edit.Doc.Actions[1].Kind != core.ActionArchive {
		t.Fatalf("initial actions %+v", rv.edit.Doc.Actions)
	}
	// Bring both actions into the window: the English editor is taller.
	if r, _ := h.tt.Find(i18n.Tf("settings.rules.action.n", 1)); r.Y > 400 {
		h.tt.Scroll(900, 400, 0, r.Y-400)
		h.tt.Frame()
	}
	a1, ok1 := h.tt.Find(i18n.Tf("settings.rules.action.n", 1))
	a2, ok2 := h.tt.Find(i18n.Tf("settings.rules.action.n", 2))
	if !ok1 || !ok2 {
		t.Fatalf("action selects not found: ok1=%v ok2=%v", ok1, ok2)
	}
	// Grip sits directly left of the action select (gap 8 + grip center 10).
	sx, sy := a1.X-18, a1.Y+a1.H/2
	dx, dy := a2.X-18, a2.Y+a2.H/2
	h.tt.Move(sx, sy)
	h.tt.Press(sx, sy)
	h.tt.Move(sx, (sy+dy)/2)
	h.tt.Move(dx, dy)
	h.tt.Release(dx, dy)
	h.tt.Frame()
	if rv.edit.Doc.Actions[0].Kind != core.ActionArchive || rv.edit.Doc.Actions[1].Kind != core.ActionLabel {
		t.Fatalf("after drag reorder: %+v", rv.edit.Doc.Actions)
	}
}

// Hovering a collapsed rule row offers a direct Edit button to open the editor
// without expanding its 7-day hit history first.
func TestSettingsRulesHoverEdit(t *testing.T) {
	h, _ := withAccount(t)
	doc := core.RuleDoc{Version: core.RuleVersion, Name: "File bills", Trigger: core.TriggerReceive, Match: core.MatchAll,
		Actions: []core.RuleAction{{Kind: core.ActionStar}}}
	if _, err := h.env.Svc.SaveRule(context.Background(), core.Rule{Doc: doc, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	h.openSettings("rules")
	h.see("File bills")
	if _, shown := h.tt.AccessByRole(ui.RoleButton, i18n.T("settings.rules.edit")); shown {
		t.Fatal("hover edit shown before hovering")
	}
	r, ok := h.tt.Find("File bills")
	if !ok {
		t.Fatal("rule row not found")
	}
	h.tt.Move(r.X+r.W/2, r.Y+r.H/2)
	h.tt.Frame()
	if _, shown := h.tt.AccessByRole(ui.RoleButton, i18n.T("settings.rules.edit")); !shown {
		t.Fatal("hover edit not shown on hover")
	}
	h.click(i18n.T("settings.rules.edit"))
	h.see("Save")
	if !h.app.pages[PageSettings].(*settingsPage).rules.editing {
		t.Fatal("clicking hover Edit did not open editor")
	}
}

// TestSettingsRulesHitActions: a done undoable action keeps its undo when a
// later action fails (beside retry) and when the message is gone since (a
// block, undone by sender), as UndoRuleRun allows.
func TestSettingsRulesHitActions(t *testing.T) {
	done := core.RuleActionResult{Kind: core.ActionStar, State: core.RuleActionDone}
	failed := core.RuleActionResult{Kind: core.ActionJunk, State: core.RuleActionFailed, Failure: core.RuleFailNoFolder}
	block := core.RuleActionResult{Kind: core.ActionBlock, State: core.RuleActionDone}
	for _, tc := range []struct {
		name        string
		hit         core.RuleHit
		retry, undo bool
	}{
		{"failed after a done action", core.RuleHit{MessageID: 1, State: core.RuleRunFailed, Actions: []core.RuleActionResult{done, failed}}, true, true},
		{"failed with nothing done", core.RuleHit{MessageID: 1, State: core.RuleRunFailed, Actions: []core.RuleActionResult{failed}}, true, false},
		{"block, message gone", core.RuleHit{State: core.RuleRunDone, Actions: []core.RuleActionResult{block}}, false, true},
		{"undone", core.RuleHit{MessageID: 1, State: core.RuleRunUndone, Actions: []core.RuleActionResult{done}}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := &rulesView{}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c, theme.Light())
				v.hit(c, core.Rule{}, tc.hit, time.Now())
			}, 600, 100)
			tt.Frame()
			if _, ok := tt.Find(i18n.T("common.retry")); ok != tc.retry {
				t.Errorf("retry shown = %v, want %v", ok, tc.retry)
			}
			if _, ok := tt.Find(i18n.T("settings.rules.hits.undo")); ok != tc.undo {
				t.Errorf("undo shown = %v, want %v", ok, tc.undo)
			}
		})
	}
}

// TestSettingsRulesActionMoveButtons: Move up and Move down reorder actions without the
// pointer, as keyboard and screen-reader users must.
func TestSettingsRulesActionMoveButtons(t *testing.T) {
	h, _ := withAccount(t)
	h.openSettings("rules")
	h.click("New rule")
	h.click("Value")
	h.typeText("billing@")
	h.click("Add action")
	h.click("Archive")
	rv := h.app.pages[PageSettings].(*settingsPage).rules
	if a := rv.edit.Doc.Actions; len(a) != 2 || a[0].Kind != core.ActionLabel {
		t.Fatalf("initial actions %+v", a)
	}
	h.click(i18n.T("settings.rules.action.down")) // the first's: the last's is disabled
	h.tt.Frame()
	if a := rv.edit.Doc.Actions; a[0].Kind != core.ActionArchive || a[1].Kind != core.ActionLabel {
		t.Fatalf("after Move down: %+v", a)
	}
}
