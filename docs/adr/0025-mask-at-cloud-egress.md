---
status: accepted
---

# All text sent to the cloud is masked, at the Go egress point

Mail is full of phone numbers, ID numbers, verification codes and password-reset links. The Assistant, summaries, translation and auto-labeling send them unchanged to cloud models. Following the privacy masking in [magpie](https://github.com/yetone/magpie), Phygital Mail **masks** (see GLOSSARY) **all text** sent to cloud services. Values are first replaced with placeholders before sending. Placeholders in the model output are swapped back to the original values before the user sees them, before a tool runs, or before mail is sent. The masking point sits at the Go egress, not where the prompt is built, so no feature can bypass it.

- **Scope**: system prompt, user input, drafts (including quoted original text), tool results and history are all processed. A cloud service means a model service (including localhost, subscription logins and plugin models) and translation plugins. Only Apple Intelligence and system translation count as local, and they are not masked. Judging by BaseURL is not reliable: the Apple address is itself a loopback, and localhost may be just a proxy that forwards to the cloud.
- **Categories**: secrets, ID and financial numbers (with check digits), verification codes and one-time links (reusing `mail.SignInCode`, `EmphasizedCode`, `ActionLink`), phone numbers (mainland China mobile and landline numbers, and international numbers with `+`), email addresses (only the user name is hidden, the domain is kept, because labeling and triage depend on the domain), and person names (display names from From/To/Cc, then matched against the original in the body). The master switch is on by default, and stays on for existing users after an upgrade. Person names are off by default, because a display name is often a brand name.
- **User configuration**: each category can be set to **Mask**, **Warn only** (sent unchanged, only recorded) or **Block** (the whole request is not sent: a foreground feature reports an error that names the matched category, a background feature skips this mail, and the Assistant stops at this step). There are also custom words, custom regular expressions (up to 32, validated on save), an allowlist and a live preview. The preview saves nothing.
- **Placeholders**: the format is `{{KIND_` plus 12 base32 characters plus `}}`. That is an HMAC of "category + value" with a local key, taking 60 bits. The same value always gets the same placeholder, so the prompt cache does not break. The key is stored in the database and moves with the data directory. The database already holds the mail in plain text, so protecting the key alone has no point.
- **Placeholder table**: one global table, kept only in memory. After a restart, recomputing from stored real values (user questions, mail read by tools) gives the same placeholders.
- **Visibility**: settings has a masking log. Each request records the category, the first character and the length, kept for 30 days, with no original value. A turn of the Assistant is tagged "N items masked", and "Warn only" hits are also shown there.

## Masking points and restore points

One point cannot cover everything. Three masking points are needed:

- **M1, `host.fetch` in pi** (`core/ai/pi/pi.go`): done through a Hooks callback **before** `http.NewRequest` (the `pi` package cannot depend on `ai`). It covers every step and retry of the Assistant, summaries, instant replies, body translation, compose assist, compaction, the `llm.complete` of plugins, and all HTTP judge models. The `prepareRequest` of a plugin model runs after it, so it already gets the masked text. Whether to mask is decided by a flag on `ResolvedModel` that is set only on the Apple branch.
- **M2, plugin judge model**: handled in `pluginModelJudge.dispatch`, which does not go through HTTP.
- **M3, translation plugins**: masking and restoring are done in one place, `callTranslator`, which covers all four call sites.

Restoring runs for every model, including Apple, because the model can be switched in the middle of a conversation. The restore points are:

- Streamed text and reasoning: half a placeholder is held back first, and is flushed before tool events and the end event.
- Tool arguments (the Args hook): a placeholder that is not recognized is rejected outright and the tool does not run, the same way `toolArgs` rejects link references it does not recognize.
- Rejected calls, interruptions, `display` and conversation views: Text, Reasoning, `Calls[].Args`, plus Results and errors. When parsing tool arguments fails, pi-ai echoes the raw arguments into the tool result.
- The check before sending: sending is refused if a placeholder is still in the subject, the body, or To/Cc/Bcc/Reply-To. The envelope recipients are computed after the restore.

## Considered Options

- **Mask when building the prompt** (like the current link references `linkRefs`): it would miss arguments echoed back when pi-agent-core validation fails, approval results, and history that Apple wrote and that was later sent to the cloud. It would also need "is it cloud" passed all the way down into `mailContext`.
- **Treat localhost or the LAN as local, or one "do not mask" switch per service** (magpie): localhost may host a forwarding proxy such as LiteLLM.
- **One table per conversation, restoring only the placeholders that conversation sent**: this would stop "a compromised model replays placeholders it saw elsewhere". We chose the global table. That risk is covered by approval of write tools: the approval card shows the restored real values.
- **Store the placeholder table in the database**: old conversations could always be fully restored. But numbers from deleted mail would stay in the table forever, and a separate cleanup would be needed.
- **NER to find names and addresses in the body**: ONNX needs cgo, which breaks [0001](0001-pure-go-no-cgo.md). Magpie itself records that the model mostly gives false positives on real traffic. Not done in the first version, and settings says so plainly. Later changed to an optional recognition model, see [0028](0028-recognition-model-for-masking.md).
- **Master switch off by default** (magpie): most users would never turn it on. Masking does not send anything extra, so on by default does not conflict with [0010](0010-ai-off-by-default.md).

## Consequences

- **On error, do not send**: when a rule is faulty or recognition crashes, this request simply fails.
- **A retry reads back the original**: `strings.NewReader` makes `GetBody` of net/http return the original request body. It is used to rebuild the request when connection reuse fails or on an HTTP/2 GOAWAY. So M1 must finish before the request is built. Replacing `Body` only in a RoundTripper is not enough. The plugin model client asserts that its own Transport is `*pluginModelTransport`, so it cannot be wrapped either.
- **JSON traversal must know the protocol**: only string values are processed, and the system prompt (`system` for Anthropic, `instructions` for Responses) must be processed too. Ids, signatures and `encrypted_content` are skipped. For tool definitions only `description` is processed. Tool output is JSON inside a JSON string, so recognition runs on the unescaped text. The same goes for HTML-escaped values.
- **Restoring is tolerant but accepts only what we generated**: it matches only on the hash part and tolerates changes in case and brackets, because during translation the model may translate `EMAIL` too. A placeholder not in the table is left as is. Text of the same style that was already in the mail is first defused, as `defuseRefs` does. Restoring happens after parsing JSON and HTML, otherwise a value containing `"` or `<` would be broken.
- **Collisions**: a 60-bit hash will hardly collide even in the global table, and a collision check is added on top.
- **Judge models**: option values are masked before sending, and the answer is restored first and then validated (`ValidateAnswers`).
- **Body translation**: mask first and then split into segments, otherwise a value that is cut in two cannot be recognized.
- **Prompt cache**: it breaks once after a change to categories, custom words or the key.
- **Old conversations**: signed thinking blocks of Anthropic and encrypted reasoning of Responses stored before the switch was turned on cannot be changed. They are kept and sent back as they are. Values that the in-memory table cannot rebuild (those that appear only in the system prompt, or custom words that were deleted later) show up as the placeholder text.
- **Out of scope**: mail that `phygital-mail mcp` and the local API hand to external agents, and models that a plugin calls itself through `net.fetch`, are not masked. The settings text must say so clearly. The existing provenance marks and approvals ([0004](0004-permission-gateway-taint.md)) do not change, and the log **redaction** (`Redact`) does not change either.
- The "shape-preserving fake value" mode of magpie is not built.
