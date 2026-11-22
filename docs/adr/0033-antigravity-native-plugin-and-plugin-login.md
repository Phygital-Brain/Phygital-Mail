---
status: accepted
---

# Antigravity is built as a native plugin, and the host provides a generic plugin login entry

Google Antigravity is not built as a built-in service (replacing the approach of PR 485). It is built as a native plugin. The host adds only one vendor-neutral login entry: the capability `login` and a set of `login.*` methods. The plugin opens a loopback HTTP service on this machine and turns the OpenAI requests sent by the host SDK into ACP calls. The host's streaming, tool approval and masking need no change ([0020](0020-plugin-models-host-sdk.md)). The ACP client stays inside the plugin and is not a host standard.

## Decision

The maintainer confirmed the following points:

1. Login with a personal Google account (`oauth-personal`) is allowed. The plugin is **listed in the official catalog**, and the risk notice must be confirmed before login. The first recommendation was not to list it and to allow manual install only. After reading the reasons below, the maintainer changed to listing it. The summary of the catalog entry must state the terms risk and that mail is stored by Google.
2. The probes were run with the maintainer's account. See "Verification status" for the results.
3. macOS only. On Linux and Windows, the ACP service can only store the token as a plain text file.
4. On macOS it shares one login with the other ACP editors on this machine.
5. The code lives in the public repo `Phygital-Brain/plugin-antigravity`. Its CI builds from tags and publishes releases, and the catalog reviews against that.

## Account and data risk

The conclusion in this part is bad for users, and implementation details must not bury it.

- **The terms clearly forbid it.** Clause 6 of the [Antigravity additional terms](https://antigravity.google/terms) lists access to the service through third-party software as a breach. Its example is "using OpenClaw with Antigravity OAuth". The consequence can be suspension or termination of the Antigravity and / or Gemini CLI account. The [official FAQ](https://antigravity.google/docs/faq) says that wrapping `agy` in a third-party app is not supported under personal plans, and that third-party tools should use an API key instead.
- **An official ACP does not mean permission.** Google does publish an ACP service. The [ACP docs](https://antigravity.google/docs/cli/acp) list editors such as Zed and JetBrains and also mention other ACP clients, and the [ACP Registry](https://cdn.agentclientprotocol.com/registry/v1/latest/registry.json) lists it too. But all of this is about editors, and nothing says a mail client may use it. Going through ACP is much better than taking an OAuth token and calling the backend directly, but it cannot be called compliant.
- **Bans do happen.** In a [gemini-cli discussion](https://github.com/google-gemini/gemini-cli/discussions/20632) Google explains that once an account is flagged, the user must fill in a form and confirm the terms again, and a second violation is a permanent ban. User reports include paid accounts that were banned, and people whose appeals got no answer for weeks. These reports are individual cases, and the rate is unknown. In the reports, what was affected is access to Antigravity and Gemini CLI. We saw no case where Gmail or the whole Google account was disabled, but there is also **no guarantee from Google**. For Gmail users this is the most unacceptable outcome.
- **Mail is stored and may be viewed by people.** Clause 5 of the terms says that under personal plans Google records interaction content, uses it to improve products and machine learning technology, and staff and contractors may view it. It advises not to submit confidential information. Turning off telemetry does not fully stop this use. For a mail client this is more common than a ban: **every user will hit it**.
- **The difference from [0019](0019-subscription-oauth-providers.md).** What 0019 accepted was the terms risk of borrowing a client_id, and at that time no ban was named. Here the terms say it in writing, and there are real ban records. Listing it in the official catalog means Phygital Mail, as the reviewer, lists a practice that breaches the terms as "reviewed". The maintainer accepted this risk with full knowledge. The catalog entry and the confirmation before login must both say it clearly, and "reviewed" must not be read as compliant.

One thing we never do: spoof `clientInfo` as Zed or another editor. The ACP service reads this field and treats clients differently. The plugin reports `phygital-mail` honestly. Spoofing is evading detection, and the risk is greater.

The confirmation before login (it cannot be skipped) must make three things clear: this may breach the Antigravity terms and the account may be suspended; mail content is sent to Google and may be viewed by people; and a model service that uses a Gemini API key is recommended instead.

## Host: generic login entry

The new capability `login` is declared by a native plugin in `capabilities` of `plugin.json`, and `describe` must match. The ABI version is still 1: all of these are new optional methods. An old app version does not know this capability, so it cannot install such a plugin.

| Method | Request → response | Description |
| --- | --- | --- |
| `login.status` | `{}` → `{"signedIn":bool,"account":"a@x","notice":{…}}` | Shown on the extensions page. `notice` is what must be confirmed before login, and the plugin provides it |
| `login.start` | `{}` → `{"flow":"…"}` | Returns at once. Downloading the runtime and so on all happen in the background |
| `login.poll` | `{"flow"}` → `{"state":"preparing\|open\|done\|failed","url":"…","account":"…","message":"…"}` | The host polls every second, and carries the URL when `open` |
| `login.cancel` | `{"flow"}` → `{}` | The user closes the dialog, or `auth.FlowTimeout` is exceeded |
| `login.logout` | `{}` → `{}` | |

When logged out, `models.list` returns the error envelope `{"code":"login_required"}`.

We chose polling over a long call because the ABI has no cancel, a single call has a 60-second limit, and concurrency has only 4 slots, which a long call would hold up.

**Credentials belong to the plugin, and the host does not store them.** The host offers no "plugin writes to the keychain" interface. 0003 says a plugin cannot change its own configuration, and opening this door for a plugin that does not use it is not worth it. On the host side, the login flow is only a state machine.

Changes on the host:

- Add `login` to `knownCapabilities` in `core/plugins/manifest.go`, and update the description.
- Add `PluginLoginStatus`, `BeginPluginLogin`, `PollPluginLogin`, `CancelPluginLogin` and `PluginLogout` to `core.Service`. The `full` role can call all of them (`rpcbind/testdata/full_methods.txt`). `BeginPluginLogin` may cause outbound traffic, so it goes into `audit`. None of them go into the `mcp` role, and none are exposed to the Assistant or to script plugins.
- Only `https` URLs are accepted. It confirms once more before opening, and the dialog shows the host name of the URL (only known at this time). After the user agrees, the app opens it, and only once. This only prevents misuse and is not a constraint: a native plugin already has full rights ([0015](0015-native-plugins-trusted-subprocess.md)).
- After a successful login or logout, clear `rp.models` and call `forgetPluginModels`, so that the model list is fetched again.
- `configure` gains `dataDir` (`DataDir/plugins/<name>/data`, kept on update and deleted on uninstall): native plugins had no stable directory to use. It is sent only to plugins that declared `login`: a published library rejects the request when it meets an unknown field, and the plugin then fails to start.
- When the process exits, if the model list points to a loopback address, clear it and list again on the next call, because the new process has a different port.
- `pluginModelTransport` counts as a call in progress until the streaming response ends. A stream on loopback does not pass through the ABI now, and the idle timer could end the process in the middle of generation. This is a fix for every plugin with a loopback model.
- Connect the "Sign in" button of the design draft on the extensions page (`canLogin`, see `ExtensionsPlugins.dc.html` in PR 530). This part is based on PR 530.

**Outbound judgment:** Login is triggered by a click of the user's own hand, the same kind as one-click unsubscribe (0004), and an audit is recorded (source `user`, host name only, once per flow). The host adds no persistent state that sends outbound traffic unattended. Model calls go out like other cloud models and go through the masking of 0025 (a loopback address does not count as `OnDevice`). The `dataFlow` of the catalog entry is `third-party`.

## Plugin: solving the problems of PR 485 one by one

| Problem in PR 485 | Approach here | Probe result |
| --- | --- | --- |
| Plain text `acp_token.json` | Do not set `AGY_ACP_FORCE_FILE_STORAGE`. On macOS the ACP service stores the token in the system keychain by default (service `gemini`, account `antigravity-acp`). The plain text file was forced by the PR itself | Passed: no token file under `$GEMINI_HOME` |
| Built-in harness tools | `session/new` passes `_meta.antigravity.enabledTools: []`. The client capabilities declare no fs and no terminal | Passed: with the filter added there were zero tools, and neither the marker file nor the URL was touched. The control group had 15 tools, including `run_command`, `send_message` and `schedule` |
| Prompt injection | The same as above, plus a backstop: on receiving any tool call or permission request that does not belong to this MCP, cancel the turn at once and fail the request. So the worst case is the same as other models: it can only start a tool call, and it must still pass Phygital Mail approval | Tool shutdown verified. The backstop was tested only on a fake agent and never triggered on the real service |
| Lost tools | Each session passes a loopback MCP service, and `eagerMcpServers` exposes the tools directly. Before running, the ACP service sends `session/request_permission`, which carries the tool name and arguments (`_meta.mcp`, `rawInput.arguments`). The plugin turns it into OpenAI `tool_calls` and **cancels the turn**, so the tool does not run inside the plugin | Passed: a real Assistant turn completed a `search_mail` call, returned the result and answered |
| Lost roles | The system message goes into `_meta.antigravity.systemPrompt.append`. The rest of the history is encoded as a JSON array and put into the prompt, so a forged "Assistant:" in mail is only string content | Passed, but tested on only one sample. This is only a mitigation, not isolation |
| One process per call | One long-running ACP service, with a new session per request. **But each session leaves behind a harness process of about 135 MB.** The service does not declare `session/close`, and calling it does not free it. So the service restarts every 5 sessions, with an upper limit of about 0.9 GB. At the limit, a new turn waits for running turns to end. The plugin `idle` is set to 120 seconds | Passed: after the plugin process was killed all child processes exited, and the next call recovered with a new port |
| (not mentioned in the PR) Conversations written to disk | The service writes the original prompt text into `brain/` and `conversations/` under `$GEMINI_HOME/antigravity-acp/`, **which will hold mail content**. They are deleted at startup and after each turn ends | Passed: only `settings.json` remained after a turn. During a turn the files are still there, and after a process crash they are cleaned only at the next startup |
| (not mentioned in the PR) Reading user configuration | `GEMINI_HOME` points to `dataDir`. `HOME` stays real, otherwise the keychain is unusable | Passed: the tool list has none of the MCP servers and skills from the `~/.gemini` configuration |

**Known limit:** The system prompt can only be appended to, not replaced, and the harness's own coding assistant prompt is always there. Model behavior and answer quality must be tested for real.

The local loopback service listens only on `127.0.0.1`, and the path carries a random string per process (`http://127.0.0.1:<port>/<random string>/v1`). Other programs on this machine cannot guess it, so they cannot use the user's quota. We used the path, not `models.prepare` plus a request header, because prepare would send the request body through the ABI, which has a 1 MiB limit, and long conversations would exceed it.

No separate judge is built: the host's existing `ai.NewGenJudge` answers with the generation model.

The runtime is downloaded at `login.start`. A pinned version is fetched from `dl.google.com`, its size and SHA-256 are checked, and it is stored in `dataDir`. The login page is printed to stderr by the service. The plugin accepts only `accounts.google.com`, and sets `BROWSER=/usr/bin/true` to stop the service from opening a browser by itself. The registry `assets` are not used, because they are designed per model file and the UI is also tied to models. The version is updated with plugin releases. It is about 100 MB, and the confirmation must say so.

### ACP client

Use [`coder/acp-go-sdk`](https://github.com/coder/acp-go-sdk) v0.13.5, and do not write our own. Evaluation result: Apache-2.0, the core depends only on the standard library, it has `_meta`, `Authenticate`, `Logout`, `Cancel` and `SetSessionConfigOption`, and `ProtocolVersionNumber` is 1, the same as the service. It has no wrapper for `mcp/message` (issue #76). We do not use it here, because MCP goes over HTTP.

What is shared is only a very thin package `acpclient` in the plugin repo. It starts the process, does the handshake and dispatches `session/update`. When a second ACP plugin appears, we will extract it. The host is not aware of ACP.

## Verification status

It was verified with ACP service 1.4.5 and the maintainer's account, and the results are in the table above. Also, a dev build of Phygital Mail ran through the local API: install, authorize, enable; download the runtime and verify it; list models; `TestPluginModel`; and one full Assistant tool turn (the model was `gemini-3.8-flash`).

**Not verified:**

- **A real browser login.** The local keychain already had a login, so `authenticate` finished directly and never reached the Google page. With an isolated file store it was confirmed separately that the service prints the correct `accounts.google.com` address, but the authorization was not clicked through.
- **A real logout.** It would clear the login shared with the other ACP editors on this machine, so it was tested only on a fake agent.
- **The real look of the extensions page.** There are only app-layer tests (the button, the confirmation content, opening the page only once), and nobody has looked at the UI.
- **Answer quality with long conversations and real mail.** The harness's system prompt is still there.

**Upgrade rule:** Before changing the ACP service version, the tool filter check must be run again. If the built-in tools cannot be turned off, we cannot release (0003, 0004).

## Considered Options

- **A built-in service (PR 485):** puts the terms risk and about 1500 lines of protocol code into the main program of all users, and brings a plain text token too.
- **Call the Cloud Code backend directly:** take an OAuth token and call `cloudcode-pa`. There is no harness, tools and roles are natively supported, and it is the simplest. But this is exactly the piggyback behavior Google named, the ban risk is the highest, and we **do not do it**.
- **Support only an API key or Gemini Enterprise:** this is the compliant route Google recommends (`gemini-api-key`, `oauth-business`). But an API key can be connected with Phygital Mail's existing model services and needs no plugin, only the subscription quota goes unused. Still, this should be the choice recommended to the user in the confirmation before login.
- **The host stores plugin credentials:** a more complete interface, but this plugin does not use it, and 0003 does not let plugins change their own configuration. We will add it when a second plugin needs it.
- **A `login.wait` long call:** see above. It holds up slots and has no cancel.
- **Streaming over the ABI:** the ABI has no callbacks and a 4 MiB limit. Loopback HTTP, by contrast, reuses all the abilities of 0020 without changing the ABI.

## Consequences

- Every generation is slower than with an ordinary model (about 4 seconds at the least for a new session, plus a cold start of about 10 seconds once every 5 calls) and uses more tokens (the harness prompt and resent history). Batch judgments such as labeling will be clearly slower.
- The service does not provide the account email, so the UI shows only "Signed in to Google". Reading the token just for the email is not worth it.
- Uninstalling the plugin does not log out: the keychain entry is shared with other editors.
- On macOS, Phygital Mail and other ACP editors share one login. A user already logged in to Zed is logged in as soon as the plugin is installed. Logging out in Phygital Mail also logs out the other editors.
- The plugin depends on non-public details of the ACP service (`_meta.antigravity.*`). The probes must be rerun on upgrade, and if the tool filter stops working we cannot release.
- When Google tightens its policy, this plugin may stop working at any time, and may even bring account consequences for users. The user can uninstall it. Phygital Mail does no migration, and there is no data to migrate.
