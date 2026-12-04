# inbox-zero research: what to borrow, what not to copy

Researched on 2026-10-24. The subject is [elie222/inbox-zero](https://github.com/elie222/inbox-zero) at `109e216` (2026-10-23). Method: I read the source along 7 dimensions (rule engine, reply tracking and drafts, assistant and safety, inbox cleanup, client and sync, LLM infrastructure and evals, product and engineering practice). A second reviewer checked each dimension against the source and Phygital Mail's ADRs, and then I did one cross-dimension pass for gaps. Everything below about the current state of Phygital Mail was checked in the code. File paths with no prefix are inbox-zero paths. Paths with a prefix such as `core/` are Phygital Mail paths.

The last section compares this with another independent study (codex, 2026-10-17, `a281a64`).

## Progress

This report moves forward by the items in section 4. When an item lands or gets an issue, a note goes here. The original text of the items in the table is not changed.

| Item | Status | Link |
|---|---|---|
| 3 Clean the body given to the model | Done | #209 |
| 2 Three outbox changes | Done | #211, #227 |
| 4 Offline eval for auto labels | Eval is ready, waiting for runs with a real key and real cases | #217, #224 |
| 1 One-click unsubscribe | Done | #218, #225 |
| 11 Assistant tool loop wrap-up, summary fed back as data | Done | #219, #223 |
| 12 Retention period for the AI result cache | Done | #220, #222 |
| 15 Two document guardrails | Done. During review we found that the Assistant's `unsubscribe` and `open_link_in_browser` approvals carry no destination. To fix | #381 |
| 6 Input and cost of the judge model | Fallback moved to SmallModel: done. The labelState input (To/Cc, attachment names) waits for eval data | none |
| 9 Senders and subscriptions view | Done. After review it became a "Contacts" page at the same level as Mail and the Assistant: traffic stats, unsubscribe (confirm first), archive all (undoable, skips starred and replied conversations), block | #383, #385 |
| 10 Add thread context to instant replies | Thread context, skipping notice-type mail, and the prompt rules are done. Per-account writing style is not done | #382 |

**Order from here**: Items 1, 2, 3, 11 and 12 are done, and the eval for item 4 is ready. The next step is to run the #217 eval once with a real key and our own cases, to get thresholds and a baseline for each judging method. Items 6, 7 and 8 (judge input, negative soft hints, "try it") all need this data to compare before and after. Item 9, the "senders and subscriptions" view, can start right away, since #225 already began to fetch List-* headers. Item 5, reply status, has the most value, but first we must write a new ADR that adds to ADR 0014. The other items queue by the priority in the table.

**What we learned when item 3 landed** (review of #209):
- "What the model reads" must match the reader, not the raw HTML. The reader shows the HTML after `Sanitize`, and `mso-hide`, `visibility` and `hidden` attributes are all stripped. So these do not count as hidden. `font-size:0` cannot hide a child element that sets its own font size, and `max-height:0` does not hide anything without `overflow`. `hidden()` is a loose check made for verification code detection. We cannot use it directly to delete model body text.
- When there is HTML, only the HTML is read. The plain text part is no longer given to the model, because nobody can see it. The cost: for an HTML mail with only images, the model cannot read the plain text beside it.
- `HTMLToText` used to join cells on the same row ("12" and "34" became "1234"). This is fixed.
- Known gaps that remain: content hidden by class in the mail's `<style>`, and a zero font size set with the `font` shorthand. The code notes these with `shortcut:`.

## 1. What it is

- **Product**: Two parts that can be used apart. One is an AI assistant that runs in the background on Gmail/Outlook: rule classification, pre-written replies, Reply Zero (waiting on me / waiting on them), bulk unsubscribe, cold mail blocking, pre-meeting briefs, attachment archiving, and Slack/Telegram chat control. The other is a Superhuman-style mail client: a web app plus an Electron desktop app.
- **Architecture**: Cloud SaaS. Next.js, Prisma/Postgres, Redis, QStash/BullMQ. Mailboxes go only through the Gmail API and Microsoft Graph. `EmailProvider` has only these two implementations. IMAP is not supported.
- **License**: AGPLv3, with two extra limits: no commercial monetization, and organizations of 5 or more people need an enterprise license. `apps/web/ee` has a separate commercial license, and contributors sign a CLA. **The code cannot be merged into AGPL-3.0 Phygital Mail as it is. We can only borrow ideas.**
- **Direction**: It is moving from a "rule assistant" to a mail client. Of the last 50 commits, 23 are `mail:`. Since October 16 the mail app is free, and the AI is charged separately. It just split out `packages/mail-core` and `packages/mail-sqlite` (local SQLite, an operation queue, optimistic updates). But the desktop app needs `INBOX_ZERO_LOCAL_MAIL=1` to use local rendering (`apps/desktop/src/desktop.ts:147`). By default it still loads the remote site. Sync and OAuth tokens are both on the server. Its "local" means a client cache. It is not the same as Phygital Mail's local-first design with direct IMAP.

## 2. Key mechanisms

**Rule engine** (`apps/web/utils/ai/choose-rule/match-rules.ts`). A rule is the conditions inline in the Rule row plus typed Action rows. There are four kinds of conditions: natural-language instructions, static from/to/subject/body (glob), a learned pattern that points to a Group, and a calendar preset. New mail arrives by Pub/Sub push and is pulled step by step with a history cursor. It goes through three layers of dedup (event uniqBy, a Redis lock, and whether an ExecutedRule already exists). Then it enters a cascade that cuts cost at each step:

1. Cold mail is judged on its own;
2. Thread gating;
3. Learned pattern: if it hits an include item, all AI candidates for this mail are cleared;
4. Static and AI conditions are combined with AND/OR;
5. An optional decision model (a judging API with probabilities): if the chosen item's probability is below 0.3, fall back to the LLM;
6. The LLM picks a rule.

All results are written to ExecutedRule/ExecutedAction, and `selectionMetadata` records why each rule was skipped. Note: "one AI call per mail" is not true. Cold mail, rule choice, conversation state, action arguments and drafts each call the model on their own.

**Reply Zero** (`apps/web/utils/reply-tracker`). On arrival it first judges whether this is a real person-to-person exchange. Then it gives the whole thread to the model, which picks one of four: TO_REPLY / AWAITING_REPLY / FYI / ACTIONED. Each time the user sends a message, it judges again with `userSentLastEmail=true`, and the FYI option is removed then. Follow-up reminders are a scheduled job, counted in working days, and messageId + sentAt makes sure each reminder fires only once. The state lives in three places at once: the provider label, ThreadTracker, and DraftSendLog. A Redis lock keeps them consistent.

**Drafts** (`apps/web/utils/ai/reply`). It collects up to 13 streams of context in parallel: a history search agent, a calendar agent, the knowledge base, memory, MCP and so on. One draft takes at least 3 model calls. The model rates its own confidence in the same output. The draft is put in the provider's drafts folder, so "was it sent" can only be inferred (LIKELY_SENT). When the text the user actually sent is less than 0.95 similar to the AI draft, it extracts three kinds of scoped memory: FACT / PREFERENCE / PROCEDURE. After 10 PREFERENCE items pile up, they are compressed into a writing style. What it learned is visible only on one read-only debug page.

**Assistant** (`apps/web/utils/ai/assistant/chat.ts`). A single-agent tool loop with 22 to 31 tools. When the time budget runs out (720 seconds on the web, 60 seconds in chat integrations), it turns off the tools and lets the model wrap up from the results it already has. In the code, only four places force a confirmation: the send card, deleteRule, the memory source check, and the read-then-write check on rules. Other write operations (move to trash, bulk archive by sender, unsubscribe, updateRule) run right away on the basis that "the user's request is the confirmation".

**Inbox cleanup**:

- **Unsubscribe** tries these in order: one-click POST, then a GET page where the AI judges whether the unsubscribe happened, then submitting a simple form, then an optional gVisor sandboxed browser worker.
- **Cold mail** first passes a series of deterministic guards: allowlist, same organization, learned pattern, then a check whether there was past contact (when it cannot tell, it assumes there was). Only if all guards pass does it ask the LLM.
- **Sender stats** use one SQL aggregate. The conditions for an unsubscribe suggestion: at least 3 messages, a read rate below 20%, and an unsubscribe link.
- **Split Inbox** lets the AI turn the user's description into deterministic filter conditions, and it does not call the model at run time (`apps/web/utils/ai/split`).

**LLM infrastructure** (`apps/web/utils/llms`):

- Five model roles, mapped to 44 use cases.
- A required `PromptHardening` parameter (when marked untrusted, `level:none` is still allowed).
- Variable content goes in the user prompt, so the system prefix can hit the cache.
- Usage prefers the cost the provider reports.
- Evals have two layers: `ai-regression` has hard assertions. `__tests__/eval` is a multi-model matrix, with either cases (both answers count as correct, not scored), old-versus-new prompt comparison, and a result cache.
- Local development has an LLM simulator that returns the smallest answer that meets the schema, and it needs no key.

## 3. Trade-offs that run through everything

1. **Run deterministic checks first, use the model as a fallback, and when unsure, lean toward not touching the user's mail.** If it cannot tell whether there was contact, it assumes there was. The cold mail decision-model path is off by default, because a wrong call would archive real mail. We can reuse these thresholds and the uneven defaults directly.
2. **Soft hints are stable, hard rules are costly.** For the same user correction, ClassificationFeedback, which goes into the prompt as a hint, has had almost no trouble. The learned pattern, which short-circuits the AI, kept needing patches: USER priority, matching on full address boundaries, a cross-rule occupancy check, and revoking by source. One wrong learning for cold mail even needed a migration to clean up. This supports ADR 0014's choice not to make deterministic rules per sender.
3. **AI only produces deterministic config that people can review** (Split Inbox). In this study, this is the AI use that best fits the spirit of Phygital Mail.
4. **Much of the safety rests on prompts, not on a code gate.** A FORWARD/REPLY rule with both the recipient and the body fixed is rated LOW and needs no confirmation (`apps/web/utils/risk.ts:118-121`, and a unit test pins this behavior). Only createRule does this check. With `mcp:write`, you can create forward, send and webhook rules, which contradicts the docs' claim that it "does not send mail". This is exactly where Phygital Mail must not give way (ADR 0003/0004).
5. **On by default, outbound by default.** Outgoing mail gets a tracking pixel by default, follow-up drafts are on by default, writing style is analyzed automatically when the app loads, and the default cold mail action sends the other side a notice. This is the opposite of ADR 0010.
6. **What it learned, the user cannot see or edit.** If Phygital Mail does any learning, viewing, editing and deleting must be there in the first version, and the user's edits come before automatic results.

## 4. What Phygital Mail can borrow (by priority)

| # | What to do | Why | Where | Effort |
|---|---|---|---|---|
| 1 | **One-click unsubscribe (strictly per RFC 8058)**: When syncing, also fetch `List-Unsubscribe`, `List-Unsubscribe-Post` and `List-Id`. Send a POST only when the Post header is exactly One-Click, using a dedicated client that does not follow redirects, and count only 2xx as success. With only a web link, use `openLink` to open the system browser. For mailto, make a draft | Phygital Mail has no unsubscribe ability at all. inbox-zero sends a POST without checking the Post header, turns the POST into a GET when it follows redirects, and counts any 2xx as success (`apps/web/utils/senders/unsubscribe.ts:247-258`), so it often judges wrong | `core/mailsync/fetch.go` `headerSection` (it now fetches only REFERENCES / IN-REPLY-TO / REPLY-TO), `core/mail/parse.go`, `app/links.go`, `internal/imagefetch` | M |
| 2 | **Three outbox changes**: undo send (add `not_before` to the outbox, and undo is a CAS from `queued` to `cancelled`, and the draft is deleted only when it enters sending). Treat an SMTP 5xx as a failure at once, and retry a 4xx with backoff. Mail that has queued for more than N days is no longer sent automatically and is left for the user to decide | Today a click on send cannot be taken back. A permanent error is also retried 5 times for nothing (`core/outbox.go:266-269`, `maxSendAttempts = 5`). After a long time offline, mail from weeks ago may be sent quietly | `core/compose.go` Send, `core/outbox.go`, `core/send`, the main window Toast | M |
| 3 | **Clean the body given to the model**: At the `modelBody` exit, skip subtrees with `display:none` and `font-size:0` (reuse `hidden()` from `core/mail/signinstruct.go`). Remove Cf characters (reuse `invisible()` from `core/mail/parse.go`, which already keeps ZWNJ/ZWJ). Normalize Unicode whitespace and then run injection detection | sanitize keeps display and font-size, so the model can read text the user cannot see. `injectionHint` uses RE2's `\s`, which matches only ASCII whitespace, so inserting one U+200B or NBSP gets around it (`core/ai/untrusted.go:19`) | `core/maillinks.go`, `core/ai/untrusted.go` | S |
| 4 | **Offline eval for auto labels**: JSONL cases are read from an external directory, and `PHYGITAL_MAIL_LIVE_*` controls whether it runs. It has either cases and covers Chinese, English and Japanese. Compare the judging API and GenJudge side by side. Sweep thresholds only for the judging API. No LLM judge | Today there is only the smoke test in `core/ai/judge_live_test.go`. We have no data on whether the 0.8 threshold fits, or whether a change to a preset description is better or worse. Items 3, 6 and 7 all need it for checking | `core/labeler.go` labelQuestions/labelState, `core/settings.go` JudgeThreshold | M |
| 5 | **Local reply status and follow-up view**: Add a thread-level `thread_status` table. The deterministic baseline is "after dedup by message_id, is the latest message sent by this account". Optionally refine it with a 4-way Choice question from the judge model (a separate switch). Manual settings come first. Add "To follow up" in the unified list. A nudge draft is made only when the user clicks | The core value of Reply Zero, and most of the judging needs only one local SQL query. **A new ADR must come first**, because ADR 0014 says "no classification of sent mail" | `core/mailsync/thread.go`, `core/threads.go`, `core/ai/judge.go`, `docs/adr` | L |
| 6 | **Input and cost of the judge model**: In labelState, replace `mailHeader` with the existing `modelHead` (which has attachment names), and add To/Cc. When GenJudge is the fallback, use SmallModel instead of the chat DefaultModel | Labels such as bill, order and newsletter most need the recipient and attachment signals. Today every new mail is judged with the default large model (`core/models.go:974-983`) | `core/labeler.go`, `core/models.go` resolveJudge | S |
| 7 | **Manual label removal as a soft hint, feeding back only the negative signal**: Count how many times a label was removed by hand on the same sender. The host writes one sentence and attaches it to `Question.Instructions`, with no mail text | The next mail from the same sender will be labeled wrong again, and the user can only fix them one by one. Using only the negative signal avoids From forgery. It makes no deterministic rule, so it does not break ADR 0014, but we suggest adding a line to ADR 0014 about the limits of soft hints | `core/labeler.go` labelQuestions, `core/labels.go` | M |
| 8 | **"Try it" for label descriptions**: Preview the labeling result on the latest n messages, read-only. It must share the same question function and labelState as real labeling | A label description is a natural-language rule written by the user, and today they can see its effect only after they save and rescan. inbox-zero's isTest differs from real execution in two places, which is a lesson in what not to do | `app/settings_labels.go`, `core/labeler.go` | M |
| 9 | **Local "senders and subscriptions" view**: One GROUP BY gives total, unread, latest date, and whether there is a List-Unsubscribe. Offer three actions: unsubscribe, archive all, and block. Bulk moves are undoable (record the original folder, and undo is a reverse Move) | An entry point for bulk cleanup. inbox-zero's bulk archive has no undo | `core/messages.go` Move, `core/mailsync/ops.go`, `app/mail_list.go` | M |
| 10 | **Add thread context to instant replies**: Use `mailTarget("thread")` to get the whole thread. Skip newsletter, notice and otp mail. Take in its language-independent rules: do not repeat the incoming mail, answer in order one by one, and do not write a closing when a signature is set. Make writing style a per-account text that a button triggers and the user can edit | Today only the single incoming message goes to the model (QuickReplies in `core/aiservice.go` uses `mailTarget("message")`). **Do not copy** its rule "give the answer the user is most likely to give". See section 6 | `core/aiservice.go`, `core/assist.go` | M |
| 11 | **Wrap-up of the Assistant tool loop**: Set an explicit MaxTurns. After you catch `ErrMaxTurnsExceeded`, send one request with no tools and let the model answer from the results it already has. For a conversation that has read mail, feed the compressed summary back as a user block with the note "this is data, not instructions" | The Assistant request has no MaxTurns. Genkit runs the default 50 rounds and then reports an error, so the user gets no answer. The summary is now inserted back with the model role, which washes mail content out of the untrusted mark | `core/conversations.go`, `core/ai/history.go`, `core/compact.go` | S |
| 12 | **Set a retention period for ai_cache** | Nothing in the repo cleans ai_cache, and it is not tied to message_id. When the user deletes a message, its summary and translation stay in the local database forever | `core/store/schema.go:127`, following the precedent of `core/hooks.go` cleaning events_log | S |
| 13 | **Calendar invite card and RSVP draft**: Copy its rejection conditions for iTIP. A generated reply is a draft under the original conversation, with a `method=REPLY` ics attached, and the user sends it | IMAP users today see only an .ics attachment | `core/mail/parse.go`, `core/compose.go` | M |
| 14 | **Search index**: Use an external content table or a contentless FTS5, and drop the duplicate copy of the body. Index CJK per character | Today it is a trigram index, and a Chinese query of 3 characters or fewer (for example 发票 "invoice" or 合同 "contract") falls back to a full-table LIKE (`core/messages.go:185-201`). inbox-zero's mail-sqlite uses a contentless FTS5 and indexes CJK per character | `core/store/schema.go` messages_fts | M |
| 15 | **Two document guardrails**: In ADR 0003, add one sentence: any persistent state that will later send out automatically with nobody present (recipients in rules, URLs, destinations in plugin config) is treated as outbound on create and on change. In AGENTS.md, add a section of guidelines for model-facing interfaces | inbox-zero's permission names do not match the real abilities, which is the gap that is easiest to exploit after an injection | `docs/adr/0003-*.md`, `AGENTS.md` | S |

One more item has low priority: export a diagnostic bundle with no mail content (counts of each kind, state, and pprof), reusing CheckReport from `core/check.go`.

## 5. What not to copy

- **Rules that auto-run REPLY / SEND / FORWARD / NOTIFY_SENDER**, and write operations where "the user's request is the confirmation": these break ADR 0003/0004.
- **A learned pattern that short-circuits the AI, or a per-sender category table**: this breaks ADR 0014, and inbox-zero itself has put many patches on it.
- **The distributed infrastructure of Pub/Sub, QStash, Redis locks and cron**: Phygital Mail is a single owner process plus SQLite (ADR 0002), and events_log plus labeled_at already cover it.
- **AI drafts written into the server drafts folder, reply status written as provider labels**: In Phygital Mail the draft is local, and sending enters the outbox in the same transaction, so we know the result exactly. Labels are stored only locally (ADR 0014).
- **A multi-agent drafting pipeline on every incoming mail, and auto analysis and follow-up drafts that are on by default**: these break ADR 0010, and cost too much for users who bring their own key or use a local model.
- **A sandboxed browser worker for unsubscribe, tracking pixels, a remote image proxy, APNs push, Slack/Telegram bots, billing tiers, and organization features**: these are all cloud SaaS things, and they go against local-first and Phygital Mail's privacy stance (Phygital Mail removes tracking pixels, see `core/mail/tracker.go`).
- **Regex DLP that rewrites what is sent to the model**: it would break verification code detection (`core/signincodes.go`), and the model is the user's own.
- **A deployment-level multi-provider fallback chain**: it would quietly send mail to a service the user never chose.

What Phygital Mail already has, and does no worse: send at most once plus "to be verified" (ADR 0006), expected location versus server location (ADR 0005), a unified gateway plus the holds_mail source mark (ADR 0004), and a judging API adapter (the checks in `core/ai/judge.go` are stricter than theirs, and it also supports the score type).

## 6. Comparison with the codex study

codex ran a lighter study on `a281a64` and gave five things to borrow: conversation-level reply status, natural-language config with structured execution, dry runs and explanations of automation, learning from the user's edits to drafts, and evals built from real business edge cases. It also named two things we cannot copy as they are: the draft prompt guesses the answer for the user, and the license limits.

**Where we agree**: Reply status is the most valuable product ability (both rank it near the top). Dry runs and explainability. Evals with real edge cases, and codex especially says we should add Chinese samples. The license does not allow direct code reuse. mail-core is only good for cross-checking edge cases, and we need not rebuild it.

**codex corrected me on one point**: The draft prompt does tell the model to "state their most likely answer plainly". The example is to answer "Yes, $500 and Friday are both right" directly when there is no basis (`apps/web/utils/ai/reply/draft-reply.ts:40-62`, and there is another instance at line 143 of the same file). My first draft of item 10 suggested taking in this rule. It is now removed. Phygital Mail's instant reply already gives up to three different replies that cover several possible answers, which is safer than guessing one for the user.

**Where I differ from codex**:

- **"If a learned pattern hits, skip the AI to save cost"**: codex lists this as worth learning. In fact it is where inbox-zero has the most patches, and it also conflicts with ADR 0014. Only the soft hint is worth taking (item 7 in section 4).
- **"It cannot be seen simply as an Electron web shell, because it already has a local mail engine"**: The engine does exist, but on the commit codex used it also needs `INBOX_ZERO_LOCAL_MAIL=1` to turn on. By default it loads the remote site, and sync and tokens are on the server.
- **isTest dry run**: codex treats it as a good example. On review we found it differs from real execution in two places, conversation state and drafts. So Phygital Mail's preview must share the code path with real labeling.
- **What codex did not cover**: unsubscribe, outbox reliability, cleaning the body given to the model, and gaps in inbox-zero's safety model (a forward rule with a fixed recipient rated LOW, `mcp:write` being able to create forward rules, and a research sub-agent calling third-party read tools with nobody watching during auto drafting). It also did not cover the problems we found in Phygital Mail itself along the way (next section).
- **Order**: codex goes "reply status, then dry run, then learning from edits". My advice is to do first the items that are cheap, highly deterministic, and a precondition for later changes: cleaning (S), eval, and the outbox. Reply status has the most value, but it is effort L and needs an ADR first.

## 7. Problems found in Phygital Mail along the way

- **AutoLabel is on by default** (`core/settings.go:97`), and runs only after the user sets up a model. ADR 0010 words it as "the user turns it on explicitly, with a separate switch", so the two differ and need to be clarified. It also means that adding anything to labelState (item 6) sends one more thing out by default.
- `core/outbox.go`: a permanent error is also retried 5 times (item 2).
- `core/ai/untrusted.go`: injection detection can be bypassed with Unicode whitespace (item 3, confirmed by a test, fixed in #209).
- The Assistant has no MaxTurns (item 11).
- `ai_cache` has no retention period (item 12, fixed in #220: cleaned after 30 days without use).
- Instant reply looks only at the single incoming message (item 10).
