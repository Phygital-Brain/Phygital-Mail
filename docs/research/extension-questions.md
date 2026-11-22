# Plugins and MCP asking the user: design research

Researched on 2026-10-24, based on PR upstream #203 (`ask_user_question`, `QuestionCard`) and go-sdk v1.8.0. This is design only. There is no code. It touches ADRs 0003, 0004, 0015, 0018 and 0020.

## Conclusion

**Asking is always a round trip: stop first, then call again after the answer. A call never hangs in the middle waiting.** When an extension needs to ask the user, the tool call ends right away and returns "input needed". The host stores the question as one SQLite approval row, and the UI shows a question card. The user's answer counts as approving one **re-call** that carries the answer. It goes through the existing `decideExternal` path.

- MCP: only the MRTR of the 2026-07-28 protocol is supported (SEP-2322, the `input_required` result). The old protocol's `elicitation/create`, sent in the middle of a tool call, is not supported.
- Plugins: a tool returns the "input needed" result made by `ctx.ui.ask(...)`. Its shape matches MRTR. There is no host API to "await the user".
- The card keeps using `QuestionCard`, and adds a source label, a destination, and several field types.

Reason: today's approvals are durable, resumable, and run at most once (ADR 0004). A request held in memory cannot do any of that. MRTR is designed as a stateless round trip, so it fits into an approval row.

## 1. MCP

### What the SDK provides (go-sdk v1.8.0)

There are two paths:

1. **Old path, a server request in the middle of a call**: `ClientOptions.ElicitationHandler func(ctx, *ElicitRequest) (*ElicitResult, error)`. If a handler is set, the client declares the `elicitation` capability (and from 2025-11-25 on, it also declares `form`). The server sends `elicitation/create` while `CallTool` is running, and `CallTool` blocks until the handler returns. The SDK first checks the schema, then checks the content of `accept` against the schema (`elicit` in `client.go`).
2. **New path, MRTR** (`mrtr.go`, protocol `2026-07-28`, which is also the SDK's `latestProtocolVersion`): `CallTool` returns `resultType: "input_required"`, with `InputRequests` (id to `*ElicitParams`) and an opaque `RequestState`. The client calls `CallTool` again, with `InputResponses` (id to `*ElicitResult`) and the same `RequestState` unchanged. By default the SDK installs a middleware that runs this loop in memory (at most 10 rounds). It does this by calling the same `ElicitationHandler`. If you set `ClientOptions.MultiRoundTrip.Disabled = true`, `CallToolResult.NeedsInput()` is handed to the caller as it is. On a session with the new protocol, the server-side `ServerSession.Elicit` can no longer start a server request (`assertServerInitiatedRequestAllowed`). A server written with the SDK in the MRTR style still falls back to the old path when it meets an old client (`serverMultiRoundTripMiddleware`).

`ElicitResult.Action` has three values: `accept` (with `Content map[string]any`), `decline` (the user refused clearly), and `cancel` (the user closed it without a choice).

### Schemas the spec allows (form mode)

`requestedSchema` is a flat `object`. It has only top-level properties, and each property is a primitive type (the SDK's `validateElicitSchema` rejects nesting):

| Field | Constraints | How it looks on the card |
|---|---|---|
| `string` | `minLength`, `maxLength`, `format` (email, uri, date, date-time), `default` | A question with free input only (new: no options) |
| `number` / `integer` | `minimum`, `maximum`, `default` | Number input |
| `boolean` | `default` | Two options, "Yes / No" |
| Single-choice enum | `string` with `enum`, or `oneOf: [{const, title}]` (the old `enumNames` is also accepted) | Options. Up to 4 use the current buttons. More use a dropdown list |
| Multi-choice enum | `array`, with `items` that has `enum` or `anyOf`, plus `minItems` / `maxItems` | `multiSelect` |

Each property's `title` maps to the card header, and `description` maps to the description. `required` decides whether it can be skipped. The top-level `message` goes at the top of the card. The spec says a server **must not** ask for sensitive information (passwords, keys) in form mode. URL mode (open a web address, for example for OAuth) is a different thing. We **do not declare it and do not support it**. It lets a server send the user to any web address.

### Mapping to approvals

1. When connecting, set `MultiRoundTrip.Disabled = true` and declare only `elicitation.form`.
2. `callMCP` gets `res.NeedsInput()`:
   - If `InputRequests` is empty, the server is load-shedding. Treat it as a failed tool call, and tell the model "Server busy".
   - If it holds requests other than elicitation (sampling, roots), or URL mode: fail the call with "Phygital Mail does not support".
   - Otherwise return a new error, `errNeedsInput{requests, state}`.
3. When the Assistant's execution layer gets `errNeedsInput`, it **creates one new pending approval row**. This happens both for a trusted tool in a running run and for an approved call inside `decideExternal`. `Tool` is still this MCP tool. `Args` is `{args, inputRequests, requestState}`. `Binding` is the same `version:definitionHash`. The source is `mcp:<name>`. Then the run stops, and the original call's approval is marked done. The model is told "Waiting for the user to answer the question from <server>", and it may not fill in an answer itself.
4. The user's answer (an extended `AnswerQuestion`, where the answer is turned into typed `Content` by the schema) approves this row. Execution is `decideExternal`. It checks the binding again, then calls `CallTool` once more with `InputResponses` and `RequestState`. The result returns to the model the same way as today (`mcpUntrusted`). If it returns `input_required` again, a new row is created. **Each call gets at most 3 rounds**, and more than that fails.
5. Optional fields can be skipped one by one. Skipped fields are left out of the answer. If all are skipped, the call is rejected and **the server is not contacted again** (MRTR is stateless, so the server needs no cleanup). The model is told the user did not answer. `decline` and `cancel` are not sent for now. If some server needs to know the user refused, add it later.

### Restart, cancel, timeout

- **Restart**: The question row stays in SQLite. After the user answers, the call is retried on a new connection with `RequestState`. MRTR requires the server to put the state it needs into `RequestState`, so this works under the spec. If the server rejects stale state, that is an ordinary failure, and the model is told. The re-call is an external execution. If it crashes during execution, it is recorded as `uncertain` and not retried, as in ADR 0004.
- **Cancel**: `CancelRun` closes a pending question the same way as other pending approvals, without contacting the server. MRTR is stateless, so nothing is left hanging on the server side.
- **Timeout**: While waiting for the user, no connection or request is open. So no user timeout is needed, and a question can stay pending like any other approval. `mcpCallTimeout` (60 seconds) still limits only each actual call.
- **Server version or tool definition changed**: The binding does not match, and the question row is marked stale (this is what happens today).

### Rejected option: support the old `elicitation/create` in the middle of a call

A workable approach: the handler creates a "live" question row. While it waits for the user, it pauses `mcpCallTimeout`, and it has its own cap, for example 10 minutes, after which it replies `cancel`. At startup, leftover live rows are marked stale. We do not do it, for these reasons:

- **The request lives only in memory**: A restart, a disconnect, or a stopped server loses the request. The outcome of the card and the call could only be patched with a new "live" state, and ADR 0004's at-most-once rule would need an exception for it.
- **Unclear ownership**: The handler's `ctx` does not say which `CallTool` the elicitation belongs to. When one server has concurrent calls over stdio, there is no reliable way to attach it to one call of one run.
- **A trusted call in a running run** would leave the run in the "running" state while it waits for the user. But the current UI and `recoverRuns` both assume that a waiting run is "interrupted".
- Servers written with a newer SDK switch to MRTR automatically under the new protocol, and the old path is on its way out.

Cost: servers that support only the old protocol cannot ask questions. They get "The client does not support elicitation" (the capability is not declared. If the server sends it anyway, the handler replies with a JSON-RPC error and does not answer `cancel` for the user). If needed, we can add a capped live path later, for **approved external calls only**.

## 2. Plugins

Current state: host calls from script plugins (`ctx.mail.*`, `ctx.llm.*`) are Promises in the VM. But the VM runs only one call at a time (`VM.Call` goes through one channel), and the cap for an external call is `externalTimeout`, 60 seconds. If a plugin did `await ctx.ui.askUser()` and waited minutes for the user, its translation, its hooks and its other tools would all be blocked, and the JS state would have to be replayed after a restart. So we **do not build an await-style API**.

The approach is the same round trip as MCP:

```js
ctx.tools.register({ name: "book_room", /* ... */ async run(args, input) {
  if (!input?.answers) return ctx.ui.ask({ message: "Which room to book?", schema: {/* same as MCP requestedSchema */}, state: "..." })
  // input.answers: { action: "accept" | "decline" | "cancel", content }
}})
```

- `ctx.ui.ask` only builds a marked return value. The host uses the mark to recognize it, and a plugin cannot forge any other shape. The fields use a subset of MCP's `requestedSchema` directly, so the card needs only one converter.
- `state` is an opaque string owned by the plugin (with a size cap). It is stored in the approval row and given back unchanged on the re-call. The plugin's in-memory state does not need to survive a restart.
- Native plugins (ADR 0015, 0018): add the same `input_required` field to the tool result's JSON envelope, so requests and responses stay the same in both runtimes. ADR 0018 says the host API is for JS only. There is no conflict here: this is a **result shape**, not a host callback.
- Only **tools** may ask. An Action is triggered by the user by hand and has its own UI. Background calls such as hooks, `message.received`, translation, and the model have no place to show a card. When they return `ask`, it is always treated as an error.

Zero-code alternative: the tool returns an error, for example "Missing room parameter, ask the user", and the model then asks with `ask_user_question`. This works, but the plugin cannot confirm that the answer really came from the user. The model might make one up. Any case that needs the user's own confirmation needs a question relayed by the host. The plugin docs can list this as the way to write it when no confirmation is needed.

## 3. Card

Keep using `QuestionCard` (`web/src/assistant/Panel.tsx`) and `questionnaire.tsx`, and add these:

- **Source label**, in the title row. Content cannot override it: "MCP server *name* is asking" or "Plugin *name* is asking". It uses the host's icon and name, not the name or icon the server reports about itself. `message` and the text of each field are shown as **plain text** (no Markdown and no links rendered). It looks visibly different from the Assistant's own questions.
- **Destination** line: "Your answer will be sent to mcp:*name*". For a plugin, it shows the plugin name, and also lists the `net` hosts if the plugin declared them.
- Fixed hint: "Phygital Mail will never ask for your password or verification code here".
- Field types: besides the current options and multi-select, add plain text, number, date, yes / no, and a dropdown list for more than 4 options. Validate in the frontend by the schema, and validate again in the backend.
- Three outcomes: submit (accept), refuse (decline), close or skip (cancel). A required question cannot be skipped alone.

## 4. Security (ADR 0003, 0004)

- **Who can ask**: Only an MCP or plugin **tool call** running inside an Assistant run can ask, and it can ask only the user. The question lands in the conversation that started the run. Background events, translation, model requests and Actions cannot ask. Each call gets at most 3 rounds. Each round has caps on the number of fields and on text length (keep `ask_user_question`'s 1 to 4 questions, and for now limit extended fields to 8 or fewer).
- **No auto-answer**: A question can be accepted only by the extended `AnswerQuestion`. "Allow all", "Allow for this whole conversation" and the trusted-tool mark never answer for the user (`ResolveAll` in #203 already skips questions, and extension questions keep that). No default answer is submitted automatically. A form that the old protocol sends in the middle of a call is not auto-answered with `cancel` or `decline`. It gets a protocol error (the client has no handler).
- **Egress and taint**: The answer is an outbound send, and the destination is this extension (`mcp:<name>`, or the plugin and its net hosts). The user may put content from a message into the answer, and the run that made the original call may have read mail. The re-call goes through external execution, so it is still under ADR 0004's egress check. The difference: **the answer card itself is the approval for this outbound send**. The card shows the destination, and the user does not need to approve it again. For a plugin, before the re-call, the run is first marked `holds_mail` (if it read mail), the same as today.
- **At most once**: The re-call is a new external execution. If it crashes during execution, it is recorded as `uncertain` and is not sent again (ADR 0004). A tool can deduplicate by itself using the call ID `approval:<id>`.
- **No sending mail** (ADR 0003): This mechanism gives extensions no new ability. It only hands the user's answer to the extension.
- **Audit**: Each time a server asks, one `input_required` audit row is written, and the re-call writes `executed` / `failed` as usual. The answer is stored in the approval row exactly as the user filled it in (it must be sent as it is, so there is no Redact). Audit and logs do not record the answer.
- **The model never sees the answer**: Answers for MCP and plugins go only to the extension. They do not enter the model context. The model sees only the result the extension returns, and that result is marked as untrusted data as usual.

## 5. Order of work

The first three steps (MCP) are done: the form is stored in the `approvals.input` column (`core/mcp_question.go`), and the card reads `Approval.form`.

1. The generic backend approval for "extension question": the shape of `Args`, `AnswerQuestion` supporting typed content, the binding check, the round cap, `ResolveAll` skipping.
2. MCP MRTR: turn off the automatic middleware, make `callMCP` handle `NeedsInput`, create question rows in both execution paths. Use `mcpTestTransport` to start an MRTR test server.
3. Card: source, destination, new field types.
4. Plugins: `ctx.ui.ask`, tool re-calls that carry `input`, the envelope field for native plugins, the plugin docs.

## Open questions

- Do MCP only first? Plugin questions have no concrete user right now.
- The cap on fields for extension questions: is 8 right? For more than 4 options, use a dropdown list, or relax the card?
- Do servers on the old protocol need the rejected live path above? This depends on which servers users actually use.
