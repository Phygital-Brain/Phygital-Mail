# Tools

This page is for anyone who wants to know what the Assistant and a connected AI app can do with your mail.

A tool is a small action an AI can call, such as "search mail" or "create a draft". The AI picks the tool. The app runs it and checks the rules.

- [The 16 tools](#the-16-tools)
- [The Assistant's built-in tools](#the-assistants-built-in-tools)
- [When a tool says no](#when-a-tool-says-no)
- [Limits](#limits)
- [Asking first](#asking-first)
- [The Send through MCP setting](#the-send-through-mcp-setting)
- [What we tested](#what-we-tested)

## The 16 tools

These tools belong to the MCP server (`phygital-mail mcp`). MCP is a standard way for an AI app to use outside tools. An AI app such as Claude connects to it. See [Connect your AI](connect-your-ai.md).

| Tool | What it does | Changes anything? |
|---|---|---|
| `list_accounts` | Lists your mail accounts: ID, address, name, and which is the default. | No |
| `list_folders` | Lists an account's folders with IDs, roles and unread counts. | No |
| `list_threads` | Lists conversations, newest first, in one folder or across all inboxes or starred mail. | No |
| `list_views` | Lists your views (saved lists of conversations) with their groups and unread counts. | No |
| `list_view_threads` | Lists the conversations in one view, group by group. Marks nothing as read. | No |
| `get_thread` | Gets the messages of a conversation, oldest first, without bodies. | No |
| `get_message` | Gets a message's plain-text body (up to 64 KB) and details. Attachments are listed by name, type and size, never fetched. | No |
| `search` | Searches synced mail in one account or in all. | No |
| `search_contacts` | Searches contacts from synced mail and enabled address books. | No |
| `list_drafts` | Lists an account's drafts, latest saved first. | No |
| `get_draft` | Gets a draft: recipients, subject, editable body, quoted mail, signature and its revision number. | No |
| `show_draft` | Shows a draft to you as a card, where the AI app can display one. Elsewhere it returns what `get_draft` returns. | No |
| `show_mail` | Shows a message or conversation to you as a card, where the AI app can display one. | No |
| `create_draft` | Creates a draft for you to review. It is not sent. | Yes: saves a draft |
| `update_draft` | Changes a draft's subject, recipients or plain-text body. The quote and signature stay. | Yes: changes a draft |
| `send_draft` | Asks Phygital Mail to send a draft. The **Send through MCP** setting decides what happens. | Only if you allow it |

All other tools only read. No tool deletes, moves or marks mail, changes settings, or touches accounts.

Text that comes from a mail (subjects, bodies, names) is wrapped in a marker that says it is untrusted. This tells the AI to treat it as data only.

A draft written by an AI app is marked in the drafts list, so you can tell. Check the recipients and text before you send.

## The Assistant's built-in tools

The Assistant page uses its own set of built-in tools. There are **28**. The Assistant also gets the tools of running plugins and of MCP servers you added. See [Add-ons](addons.md).

| Tool | What it does | Asks first? |
|---|---|---|
| `search_mail` | Searches mail by content, subject, sender and labels. Can filter by sender, dates and account. | No |
| `search_contacts` | Searches your contacts. | No |
| `get_message` | Reads one message. | No |
| `get_thread` | Reads every message of a thread. | No |
| `read_attachment` | Reads the text of an attachment: PDF, Word, Excel, PowerPoint, CSV, HTML or plain text. Images and archives are not readable. | No |
| `classify_mail` | Asks fixed questions about many messages at once, such as "is it a newsletter?". | No |
| `get_all_links` | Lists the links in a message. | No |
| `get_account_profile` | Reads the name and instructions you set for the sending account. | No |
| `list_skills` | Lists the Skills it can use. | No |
| `use_skill` | Loads a Skill's instructions. | No |
| `read_skill_file` | Reads a reference file of a Skill. | No |
| `list_rules` | Lists your mail rules. | No |
| `ask_user_question` | Asks you 1 to 4 questions with choices. | You answer it |
| `create_draft` | Proposes a new draft. | Yes |
| `reply_to_mail` | Proposes a reply draft. Can reply to all. | Yes |
| `forward_mail` | Proposes a forward draft. Copies the attachments. | Yes |
| `delete_draft` | Proposes deleting a draft. | Yes |
| `move_to_trash` | Moves messages to Trash. | Yes |
| `archive_mail` | Archives messages. | Yes |
| `mark_as_spam` | Moves messages to Junk. | Yes |
| `mark_as_read` | Marks messages as read. | Yes |
| `mark_as_unread` | Marks messages as unread. | Yes |
| `star_mail` | Stars messages. | Yes |
| `unstar_mail` | Removes the star. | Yes |
| `unsubscribe` | Unsubscribes using the message's unsubscribe header. | Yes |
| `open_link_in_browser` | Opens an http or https link in your browser. | Yes |
| `propose_rule` | Proposes a mail rule. It saves nothing. You save it yourself. | Yes |
| `create_skill` | Proposes a new Skill. | Yes |

None of these tools sends mail.

Two more tools exist only in the compose window's helper: `update_draft` and `update_selection`. They change the draft you have open, and you accept or reject each change. They are not part of the 28.

## When a tool says no

A tool can refuse. The AI is told why and can try again, or tell you. Common cases:

- **Stale draft.** A draft changed after the AI read it. `update_draft` and `send_draft` need the draft's revision number. If it is old, nothing is saved or sent, and the AI must read the draft again.
- **Bad arguments.** A new draft needs `to` and `subject`. A reply with `reply_all` needs the message to reply to. A reply cannot use a different account than the original message. Addresses must be valid.
- **No default account.** If you have no default account and the AI gives none, the tool says so.
- **Account cannot send.** A local archive has no mail server. A receive-only account only receives mail.
- **No unsubscribe header.** The message must offer one. For a link-only method, the app does not click it for you. It says to open the link in your browser.
- **Link not allowed.** Only `http://` and `https://` links open.
- **You said no.** A rejected approval card is reported to the AI as declined.
- **Sending is off.** See the setting below.

## Limits

- Lists and searches return at most 50 items per call over MCP. Use the next-page value the tool returns.
- The Assistant's search returns at most 20 results per call.
- `get_message` returns at most 64 KB of body over MCP. A longer body is cut and marked "(body truncated)".
- The Assistant's `classify_mail` handles at most 50 messages per call, and 10 when the generate model does the judging.
- You can quote up to 10 messages in one Assistant question.
- A connected AI app sees mail as it is. Masking does not cover it. See [Privacy](privacy.md).

## Asking first

In the Assistant, every tool that changes something shows a card first. Read [The Assistant](assistant.md) for the buttons.

Over MCP there is no card for drafts. `create_draft` and `update_draft` save a draft at once, because a draft is harmless until you send it. Sending is the part that asks. See the next section.

## The Send through MCP setting

By default, an AI app cannot send your mail without you. You choose how `send_draft` behaves in **Settings**, group **Intelligence & extensions**, page **AI apps**, row **Send through MCP**. The page also holds the **Local API** section. The setting reads "What happens when an AI tool such as Claude or ChatGPT asks over MCP to send a draft."

| Choice | What happens |
|---|---|
| **Not allowed** | `send_draft` fails. The AI is told sending is off. |
| **Confirm each time** (the default) | The tool returns at once with "waiting for the user to confirm". Phygital Mail shows a window titled **Send this email?** with the draft. You check it and send, or decline. |
| **Send directly** | The draft is queued in the outbox with no question. A warning appears: mail an AI tool has read may hide content that talks it into sending, and it can send in your name, including to addresses you do not know. |

> [!CAUTION]
> **Send directly** lets an AI app send mail in your name with no check. Use **Confirm each time** unless you have a reason.

Details of **Confirm each time**:

1. The AI app calls `send_draft`.
2. Phygital Mail shows **Send this email?** in the app window. Only the app window can answer it. A program that uses the Local API with full access cannot approve a send.
3. The window says that an AI tool asks to send this draft, and shows the recipients. Recipients you have never written to from that account are marked **First time**.
4. The **Send** button is off for 2 seconds after a request appears, so you cannot press it by habit.
5. You send or decline.

The rules around it:

- A request waits 10 minutes. After that it goes stale and sends nothing.
- At most 5 requests wait at once. The AI is told to ask again after you answer.
- Only the version of the draft you saw is sent. If the draft changed, the request is stale and nothing is sent.
- If a request is waiting and you quit the app, it is dropped unsent.
- If the draft is open in a compose window, **Send directly** is refused. You send it from that window.
- If no window is open and no notification can be posted, the AI is told to ask again once you open Phygital Mail.
- If a plugin warns about the message, the window asks you to answer the warning (**Send anyway**) first.
- Each decision is recorded as an MCP send in the audit log.

## What we tested

- macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, 2026-11-24, with fake mail servers only.
- Not tested: a connected AI app talking to the **Send this email?** window by hand.

<!-- image to add: send-this-email.png (The Send this email? window showing a draft to Sam at example.org, the First time mark, and the Send button and the way to decline.) -->

## What next

- [Connect your AI](connect-your-ai.md): connect an AI app and the Local API.
- [Examples](examples.md): things to ask.
- [The Assistant](assistant.md): approval cards and Skills.
- [Safety](safety.md): what the app protects and what it does not.
- [The docs index](README.md)
