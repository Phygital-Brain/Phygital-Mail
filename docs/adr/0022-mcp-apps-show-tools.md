---
status: proposed
---

# phygital-mail mcp attaches a UI only to display tools, and renders bodies as plain text

`phygital-mail mcp` offers a UI through the MCP Apps extension. The goal is to let users in hosts such as Claude and ChatGPT check the original mail the agent quotes, and review the drafts it writes. The UI is attached only to two new **display tools**: `show_mail` (one message or one conversation) and `show_draft` (one draft). The existing 10 tools stay pure data interfaces and do not carry `_meta.ui.resourceUri`. A host renders one card for every call to a tool that has a UI. A model browsing the mailbox calls read tools many times in a row. So the model must open the UI explicitly when the user wants to see it. It must not appear with every read.

The view takes its data only from the `content` text of the tool result. The format is the same as the existing tools. All fields derived from mail sit inside `<untrusted_email>`, and the view parses them itself. Paging, expanding other messages and refreshing a draft all happen inside the view, which calls the existing read tools back through the host. No new card is shown.

## Considered Options

- **Attach the UI directly to the read and draft tools**: the easiest, but it floods the chat when the model calls `list_threads`, `search` and `get_message` in a row. The spec does not say how different hosts reuse the card for the same `ui://` resource.
- **Put the view data in `structuredContent`**: the clearest structure, but hosts usually hand it to the model. Values derived from mail would then appear outside the markers. This breaks the `mcpserver` rule that results are text only.
- **Put the view data in the result `_meta`**: the spec intends it to stay out of the model context. But host behavior is not guaranteed to be uniform, and security must not depend on the host.
- **Build only a draft UI**: the lowest risk. But "see the original" is exactly what users need most in a host: to check the agent's paraphrase, resolve search ambiguity and choose who to reply to.

## Consequences

- **Plain text only**: body, subject and addresses are always rendered as text nodes, with line breaks kept. HTML, Markdown and images are not parsed, and links are not clickable. The `mcp` role can only get `GetMessageText` anyway. This decision adds no local API method and relaxes none ([0002](0002-single-owner-local-api.md)). The rule in [0013](0013-web-trust-levels.md) extends to the host: the host iframe allows scripts and can call tools back, so mail HTML never goes in.
- **No network**: the UI is a single HTML file embedded in the binary with `go:embed`. Scripts and styles are all inline. It declares no `connectDomains` / `resourceDomains`. So it loads no remote images, and there are no tracking pixels.
- **The view sends no content to the model**: it does not call `ui/message` or `ui/update-model-context`. Opening, scrolling or expanding a message never feeds the body back to the model. It also cannot pass mail content off as the user's words.
- **Sending follows the setting** ([0023](0023-mcp-send-setting.md)): the "Send" button on the draft card calls `send_draft` and is handled by the "Send via MCP" setting. When the setting is "Not allowed", the button is disabled, with the hint "Send in Phygital Mail". In the first phase the card cannot edit. If editing in the card is added later, it goes through `update_draft` and its revision conflict check.
- `get_thread` has no body, so the view calls `get_message` on demand. When a body over 64 KB is truncated, the view must mark it clearly.
- A host that does not support this extension ignores `_meta`. `show_*` still returns text in the same format, so there is no need to branch on client capability.
- Once mail enters the host UI, the host handles it and Phygital Mail no longer controls it. Whichever host the user connects `phygital-mail mcp` to receives the mail it reads. This is the same as the existing read tools.
- To look at later: clickable lists for search and thread results, and light editing of drafts. HTML bodies are not scheduled by default.
