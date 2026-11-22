---
status: accepted
---

# The agent runtime moves to pi + moejs, replacing Genkit and goja

The Assistant and other AI features now run on **pi**. `pi-ai` handles each vendor's model protocol, and `pi-agent-core` handles the agent loop. pi is written in TypeScript and runs inside **moejs**. moejs is a pure Go JS runtime, which satisfies [0001](0001-pure-go-no-cgo.md). Genkit, openai-go, anthropic-sdk-go and goja are all removed (goja in #238, the rest in #236). Script plugins also run on moejs. This ADR supersedes [0008](0008-goja-script-plugins.md) and [0007](0007-genkit-agent-framework.md).

The decision rests on the maintenance surface. Differences between vendor protocols (reasoning parameters, quirks of compatible services, subscription services) are tracked by pi-ai. Phygital Mail no longer patches protocols itself outside the Genkit plugin. A prototype on 2026-10-24 showed that the pi-ai OpenAI and Anthropic providers (official JS SDKs) can stream output and run the tool loop inside moejs.

## Boundary

- **Go stays responsible for**: storage ([0021](0021-conversations-in-sqlite-rows.md)), approvals and at-most-once ([0004](0004-permission-gateway-taint.md), [0006](0006-send-at-most-once.md)), mail tools, OAuth, log redaction, and **all HTTP**. Every pi-ai provider accepts an injected `fetch`. The `fetch` in the bundle is handed to Go and sent with the Phygital Mail model client: it does not follow redirects, and plugin models still go through the plugin client as before ([0020](0020-plugin-models-host-sdk.md)).
- **The outward types of the `ai` module do not change** (`ai.Request.Pi`, which let a run use pi during the migration, was removed together with Genkit).
- **The host only supplies the shape of standard Web APIs** (`fetch`, `Response`, `Headers`, `ReadableStream`, `AbortController`, `URL` and so on). It provides no Node API. So switching the JS engine later only needs a rewrite of the host layer.
- **Plugins and the agent do not share a runtime**: each run uses its own moejs runtime, and each script plugin uses its own. Plugin runtimes do not expose these globals by default.

## Consequences

- During the migration, the "New AI engine (pi)" switch (`Settings.PiEngine`) in the "Labs" section of settings let users try pi first. Features not yet moved to pi automatically went through Genkit. When #236 removed Genkit, it removed this switch and the "Labs" section too. All AI features now go through pi. Runs interrupted in the Genkit era (stored as pi messages or as raw Genkit messages) are also resumed on pi.
- The bundle is built by `mise run ai:bundle` with bun, minified and committed into the repo (like `mcpserver/views`). `go build` does not depend on bun. CI rebuilds the bundle and checks that the result matches the commit.
- moejs is pinned to an upstream version (`github.com/MoeForge/moejs`, currently `v0.1.0-alpha.11`). It is still alpha and has one maintainer. So every upgrade of moejs or pi must first pass the smoke test in `core/ai/pi`, which runs real provider code in moejs against a mock server. If it breaks, we fork.
- For unknown OpenAI-compatible services, pi-ai by default sends the system prompt of reasoning models with the `developer` role, and also adds `store: false`. Many compatible services accept neither, and the Genkit path sent neither. So the bundle pins these two compat options off. pi-ai treats any unknown Chat Completions `finish_reason` (for example `end_turn` from xAI) as a failure. The bundle first maps them to values pi-ai knows, following the way Genkit reads them.
- The pi-ai Anthropic provider, like the Genkit plugin, keeps only the root-level `type`, `properties` and `required` of the tool parameter schema. So `$defs` in plugin and MCP tools are still first expanded into inline definitions (`ai.NormalizeSchema`).
- Each run creates a new runtime and loads the compiled bundle. It keeps no state across runs, and on cancel the whole event loop is terminated at once.
- Conversations are always stored as pi messages (#234). Existing Genkit-format conversations are converted at startup, following [0021](0021-conversations-in-sqlite-rows.md): the database is backed up before `user_version` is raised, and conversations that cannot be converted are kept as they are. They can still be read and continued on pi, and conversion is retried at the next startup. This step cannot be rolled back, and older versions cannot open the converted database.
- Script plugins always run on moejs. esbuild compiles each plugin into one ES module (strict mode, no more downleveling). Each plugin has its own runtime and does not share the agent bundle. The memory limit is counted per macro task (`plugins.MemoryLimit`). The call deadline is enforced by `Interrupt` preemption, as before.

## Considered Options

- **Sideload the pi CLI (RPC mode)**: needs a separate program with embedded Bun shipped with the app, 31-45 MB compressed. Also, confirmation in RPC is an in-process Promise, so approval recovery across restarts would still have to be built by Phygital Mail.
- **Use only pi-agent-core, with models still called by Genkit**: only the loop is replaced. The provider maintenance surface does not shrink, and there is an extra cross-language call layer.
- **Go-native frameworks** (Eino ADK, Google ADK Go, tRPC-Agent-Go): none of them can directly replace the existing Phygital Mail approvals and storage. Moving to them would not remove that business code, and the provider layer would still need adapting one by one.
- **Run pi in goja**: goja's support for ES2017+ is incomplete, and script plugins now need esbuild downleveling to run. moejs passes all the test262 cases it runs, and by its own benchmark a call takes about half the time of Sobek.
