package webui

import (
	"strings"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/ai"
)

// AssistantHistory is a conversation as the Assistant panel shows it.
type AssistantHistory struct {
	// Conversation is 0 when the draft has none yet.
	Conversation int64           `json:"conversation"`
	Turns        []AssistantTurn `json:"turns"`
	// Running is the run going on (not one waiting for a decision), else 0.
	Running int64 `json:"running"`
	// Model is the conversation's model (a ModelChoice's Ref); "" for the default.
	Model string `json:"model"`
	// Effort is the conversation's reasoning effort: low, medium, high; "" for none.
	Effort string         `json:"effort"`
	Usage  AssistantUsage `json:"usage"`
}

// AssistantUsage is what a conversation took: its runs' input and output tokens,
// the latest run's last input (Context; 0 when the service reported none),
// how full its history budget is (History, from 0; past 1 the oldest turns
// are summarized or left out), and whether AssistantPage.Compact has turns to
// summarize (Compactable).
type AssistantUsage struct {
	Input   int `json:"input"`
	Output  int `json:"output"`
	Context int `json:"context"`
	// Cached is the part of Input the services read from their prompt caches.
	Cached  int     `json:"cached"`
	History float64 `json:"history"`
	// Summary is the part of History the conversation's summary takes.
	Summary     float64 `json:"summary"`
	Compactable bool    `json:"compactable"`
}

// AssistantTurn is a question and its answer (core.Turn): ID is what a run's
// events carry and Ask's rewind takes.
type AssistantTurn struct {
	ID string `json:"id"`
	// Question is the question asked; for a command (a skill run on the draft), Command.
	Question string            `json:"question"`
	Command  *AssistantCommand `json:"command"`
	// Quoted is the mail the question quoted.
	Quoted []MailHit `json:"quoted"`
	// Text is the answer, Markdown; Reasoning what the model showed of its reasoning.
	Text      string `json:"text"`
	Reasoning string `json:"reasoning"`
	// Calls are the answer's tool calls, each with its result and approval.
	Calls []AssistantTurnCall `json:"calls"`
	// Steps are the answer in the order it came (core.TurnStep).
	Steps []AssistantStep `json:"steps"`
	// Approvals are the turn's approvals that answer none of Calls (a skill's edit).
	Approvals []Approval `json:"approvals"`
	// Citations are the mail its runs showed the model, by their calls or their context.
	Citations []Citation `json:"citations"`
	Runs      []int64    `json:"runs"`
	// Elapsed is how long its runs worked, in milliseconds (0: not known, as
	// for a run before this was kept).
	Elapsed int64 `json:"elapsed"`
	// Masked is how many values were masked in what its runs sent, Warned
	// how many went as they are (Warn only).
	Masked int `json:"masked"`
	Warned int `json:"warned"`
	// CanAskAgain: Ask's rewind takes it now.
	CanAskAgain bool `json:"canAskAgain"`
	// Failed is why the question was never answered, an i18n key ("" for an
	// answered one): its turn is the last, with no answer.
	Failed string `json:"failed"`
	// Asked and Answered are when it was asked and last answered, in Unix
	// milliseconds (0: not known).
	Asked    int64 `json:"asked"`
	Answered int64 `json:"answered"`
}

// AssistantStep is a step of an answer: its reasoning or text, or a call (Call, its
// index in Calls).
type AssistantStep struct {
	Kind string `json:"kind"` // "reasoning", "text" or "call"
	Text string `json:"text"`
	Call int    `json:"call"`
}

// AssistantCommand is a command's skill and, for translate-draft, its language tag.
type AssistantCommand struct {
	Skill string `json:"skill"`
	Lang  string `json:"lang"`
}

// AssistantTurnCall is a tool call of an answer with its result and the approval it
// waits or waited on (each nil: none).
type AssistantTurnCall struct {
	Call     AssistantCall    `json:"call"`
	Result   *AssistantResult `json:"result"`
	Approval *Approval        `json:"approval"`
}

// assistantTurns is c's turns for the panel.
func assistantTurns(c core.Conversation) []AssistantTurn {
	out := make([]AssistantTurn, 0, len(c.Turns))
	for _, t := range c.Turns {
		w := AssistantTurn{ID: t.ID, Question: t.Question, Quoted: []MailHit{}, Text: t.Text, Reasoning: t.Reasoning, Calls: []AssistantTurnCall{},
			Steps: make([]AssistantStep, 0, len(t.Steps)), Approvals: []Approval{}, Citations: []Citation{}, Runs: append([]int64{}, t.Runs...), Elapsed: t.Elapsed.Milliseconds(), Masked: t.Masked, Warned: t.Warned, CanAskAgain: t.CanAskAgain}
		if t.Command != nil {
			w.Command = &AssistantCommand{Skill: t.Command.Skill, Lang: t.Command.Lang}
		}
		if t.Failed != "" {
			w.Failed = failedKey(t.Failed)
		}
		if !t.Asked.IsZero() {
			w.Asked, w.Answered = t.Asked.UnixMilli(), t.Answered.UnixMilli()
		}
		for _, q := range t.Quoted {
			c := citationOf(q)
			w.Quoted = append(w.Quoted, MailHit{ID: c.MessageID, Subject: c.Subject, From: c.From, Date: c.Date})
		}
		for _, c := range t.Calls {
			tc := AssistantTurnCall{Call: callOf(c.ToolCall)}
			if c.Result != nil {
				r := resultOf(*c.Result)
				tc.Result = &r
			}
			if c.Approval != nil {
				a := approvalOf(*c.Approval)
				tc.Approval = &a
			}
			w.Calls = append(w.Calls, tc)
		}
		for _, s := range t.Steps {
			w.Steps = append(w.Steps, AssistantStep{Kind: s.Kind, Text: s.Text, Call: s.Call})
		}
		for _, a := range t.Approvals {
			w.Approvals = append(w.Approvals, approvalOf(a))
		}
		for _, ct := range t.Cited {
			c := citationOf(ct.Citation)
			c.CallIDs = ct.CallIDs
			w.Citations = append(w.Citations, c)
		}
		out = append(out, w)
	}
	return out
}

// failedKey is the i18n key of a failed question's reason: a run's failure
// is "ai:" and its code (core), a refusal its key already (AssistantPage.Ask).
func failedKey(reason string) string {
	if code, ok := strings.CutPrefix(reason, "ai:"); ok {
		return errorKey(&ai.Error{Code: ai.Code(code)})
	}
	return reason
}
