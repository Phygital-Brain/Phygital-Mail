---
status: superseded by [0024](0024-pi-moejs-agent-runtime.md)
---

# Agent framework is Genkit Go, isolated behind the `ai` module

The agent loop, streaming output, tool calls and approval interrupts of the Assistant are all based on Genkit Go (pinned to v1.13.1). Among the three candidates it has the smallest binary (22 MB), and it has a proven tool interrupt / resume. The `ai` module exposes only its own types (stream events, tool definitions, approvals) to the outside. It does not leak Genkit types into the Service API, so changing the framework later touches only this layer.

## Consequences

- Approval is built with tool interrupts. When a call is not approved, we call `ToolContext.Interrupt`, which has no side effects. After the user approves, the host runs the real action, then returns the result with `Respond` + `ai.WithToolResponses`. **Do not use `Restart`**, or the tool runs one more time.
- Genkit requires all interrupted calls to be handled at once on resume. So when the user approves one card, the host runs it at once and records the result. When all cards are handled, the agent resumes once.
- The Genkit Anthropic plugin keeps only the root-level `type`, `properties` and `required` of the tool parameter schema. So when plugin and MCP tools are registered, we first expand `$defs` into inline definitions, and always use `ai.WithStrictSchema(false)`.

## Considered Options

- **Fantasy**: Its own agent loop rebuilds the tool parameter schema. Its Anthropic module always pulls in Bedrock / Vertex. The binary is 50 MB.
- **Eino ADK** (re-evaluated 2026-10-10): The checkpoint is an undocumented, unversioned gob structure that freezes the system prompt. On resume it calls the tool function again. When the Anthropic key is empty, it sends the environment variable `ANTHROPIC_API_KEY` to the configured address. The sonic it depends on does not support Go 1.27. We re-evaluate only if the Genkit `Respond` path breaks and Eino offers a versioned checkpoint.
- **Write our own loop on the official SDK**: We estimate 2-4 person-weeks, and protocol differences need long-term upkeep.
