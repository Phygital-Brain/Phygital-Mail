# Phygital Mail

An open-source desktop mail client. Its core is a Go library that can be reused on its own. The built-in AI features and the plugins a user installs from a folder use the same extension mechanism. Identifiers in the code are in parentheses.

## Mail

**Account** (`Account`):
One mailbox the user connects (IMAP + SMTP, JMAP, EWS, or an OAuth sign-in). It has a sender name, a signature and a sync scope.
_Avoid_: mailbox (when you mean the account), provider

**Local archive** (`KindLocalArchive`):
An account with only a name. It has no IMAP, no SMTP and no credentials, and holds mail imported from .eml files. Its folders exist only on this computer. They do not sync and cannot send, and a delete there is a real delete (ADR 0036).
_Avoid_: local account, offline account

**Receive only** (`Account.ReceiveOnly`):
An account the user added with "Add anyway (receive only)" when the SMTP check failed and the IMAP check passed. It syncs as usual but never signs in to SMTP and cannot be a sender. A reply to its mail uses another account that can send (`ErrReceiveOnly` if there is none). Sending comes back when the SMTP check passes after the user changes the server, updates the password, signs in again or uses "Check sending again" (`RecheckSending`). It is not a switch. It is only the fallback when SMTP does not work.
_Avoid_: read-only account, sending disabled

**Provider** (provider):
The company or server setup that gives the mailbox, such as Gmail, QQ or Feishu/Lark. It decides the sign-in method and the server addresses.
_Avoid_: account

**Protocol backend** (`Backend`):
The protocol implementation an account uses to receive, sync or send, such as IMAP, SMTP, POP3, JMAP, EWS, Microsoft Graph or the Gmail API. An account has one receiving backend and one sending backend. They can be the same protocol: JMAP, EWS, Microsoft Graph and the Gmail API receive and send with one protocol. An Outlook account that receives over IMAP also moves only its sending to Graph when SMTP AUTH is refused. The provider decides which protocol backends an account uses by default.
_Avoid_: adapter, driver, provider (when you mean the protocol)

**Protocol feature** (`Feature`):
Whether a protocol backend can do one thing on one account, such as permanent delete, saving to Sent, or push for new mail. The protocol decides some of them. Others depend on the server, and those are recorded on the account after it connects. When a feature is missing, it comes with a one-line reason.
_Avoid_: capability (kept for plugins)

**Thread** (`Thread`):
A group of related messages joined by `References` / `In-Reply-To` / `Message-ID`. It can span folders. The mail list shows one thread per row.
_Avoid_: conversation ("conversation" is kept for the Assistant)

**Unified list**:
A virtual folder across accounts, such as "All Inboxes", "Starred" or the mail with one label.
_Avoid_: smart folder

**Wanted location / server location**:
One message can be in several folders (in Gmail: the inbox, labels, All Mail). Each location has both: whether the user sees it in that folder right now, and the last server-confirmed reference that points at it on the server (on IMAP "UIDVALIDITY + UID", on other protocols the id the server gives). The two can differ until a local change is pushed. A message on plain IMAP has only one location (ADR 0034).

**One-click unsubscribe** (`Unsubscribe`):
Phygital Mail sends one POST for the user, and only when the headers declare it as in RFC 8058 (`List-Unsubscribe-Post: List-Unsubscribe=One-Click` plus an https link). It does not follow redirects, and only a 2xx counts as sent. Other unsubscribe methods (web page, mailto) go back to the user: a web page opens in the browser, and mailto only makes a draft. Links in the body never take part.
_Avoid_: cancel subscription, auto-unsubscribe

**Remote images** (`Settings.RemoteImages`):
When a message's remote images and sender avatars load, through the image proxy. "ask" is the default: they load only after the user clicks "Load images". "auto" loads them at once, and "trusted" loads them for trusted senders only. Mail in Junk never loads them by itself.

**Address book** (`AddressBook`):
An external CardDAV address book the user connects, under accounts in Settings. A mail **account** at iCloud, Fastmail or Gmail turns it on with the same sign-in (it belongs to that account and goes when the account is removed). A server with no mailbox (Nextcloud, Radicale and others) becomes an account with only an address book. Its data is separate from mail sync. When the server has several sub-address books, each can be turned on or off. When card fields from several places conflict, the order of accounts in the Settings sidebar wins. Phygital Mail only reads cards from it, step by step (name, company and title, email and photo). It never creates, edits or writes back cards.
_Avoid_: contacts account, contact sync (when you mean two-way sync)

**Contact** (`Contact`):
A person the user has exchanged mail with, or who comes from an enabled **address book**. Contacts are gathered across accounts and address books, and the user's own accounts are left out. Several addresses on one address book card (or on several cards that share an email) merge into one contact, but recipient completion still lists each address. Read only: it cannot be created or edited in Phygital Mail (ADR 0029, ADR 0040).
_Avoid_: sender (when you mean this concept)

**Network proxy** (`ProxyMode`, `Service.Proxy`):
The proxy that mail, remote images and unsubscribes go through. Three modes: **Follow system** (the proxy in the system network settings or in environment variables such as `HTTPS_PROXY`, the default), **Custom** (the user's own HTTP or SOCKS5 proxy, with an optional username, password and hosts that bypass it), and **No proxy**. Local addresses (localhost, `*.localhost`, loopback addresses) always connect directly.
_Avoid_: VPN

**Operation queue**:
Changes that already apply locally and wait to be pushed to the server (flags, moves, deletes).

**Outbox** (`Outbox`):
Mail the user sent that is not yet confirmed as delivered and filed. When it is not sure whether the server accepted it, it goes to **not sure it was sent**, and the user decides to confirm, send again or discard. After Send, it waits 10 seconds, and during that time the user can **undo sending** (`CancelOutbox`). While it still waits, the user can cancel it at any time. A failed one can be **edited**. In both cases the draft comes back as it was. While a draft is in the outbox it is read only and does not show in the Drafts list. It is deleted only when the mail may already be out.
**Send later** (`SendLater`) mail is also in the outbox, and waits until the time the user picked (`send_at`). Before sending starts, it is listed under **Scheduled**, where it can be canceled or edited. It is sent only while Phygital Mail runs (ADR 0042).
_Avoid_: send queue, timed send

**Draft** (`Draft`):
A message being written, saved automatically. It is the only "mail" an extension can write.

**Draft from a program** (`Draft.FromProgram`):
A draft that the Local API, `phygital-mail mcp`, a plugin or the Assistant created or changed. The mark is only local, and it stays after the user edits the draft. The thread's reply bar says a program wrote a reply, and the compose page reminds the user to check it before sending. The Drafts folder shows this mark and offers **Approve and send** (`ApproveDraft`): it sends only the version the user saw.

**Label** (`Label`):
A mail category. One message can have several. By default labels exist only locally. When an account turns on label sync, they follow the server's keywords both ways (IMAP keywords, JMAP keywords, Microsoft Graph Outlook categories) (ADR 0035). The model sets **auto labels**, the user sets or removes **manual labels**, and manual always wins.
_Avoid_: category, tag

**Rescan** (`RescanLabels`):
Running label sorting again on existing mail, started by the user.

**Rule**:
A "When … If … Then …" the user builds: one trigger, a set of conditions, and a list of actions that run in order, on this computer (ADR 0030). A rule that forwards asks the user to confirm the recipients before it is saved. Phygital Mail never creates rules by itself. Common setups are only offered as **templates**.
_Avoid_: workflow, automation (when you mean one rule), filter

**Condition group**:
A set of conditions in brackets inside the conditions of a rule or view, one level deep only, such as `(A or B) and C` (ADR 0030). The interface calls it "a group of conditions".
_Avoid_: group (that is a named set of conditions in a view)

**View**:
A question that stays open in the sidebar. It is a set of conditions that can hold several **groups** (ADR 0031). Its conditions are written like a rule's "If", but it does not depend on rules. By default it spans accounts, does not change the mail, and is a kind of **unified list**.
_Avoid_: smart mailbox, smart folder, task list

**Group**:
A named set of conditions in a view. A thread goes only into the first group it matches. Threads in no group go under **Other**.
_Avoid_: to-do, status

**Reply status**:
A view condition the system works out from the last 30 days of mail: **Not replied** (a real person wrote directly to me, and I did not reply or archive after that; clicking Send counts as a reply), or **Waiting for a reply over N days**. It is not a label.

**To handle**:
A view that exists by default and is also a template. Its condition is not replied or waiting for a reply over 3 days, and a label that is not Codes, Notifications or Newsletters. It has two groups, "To reply" and "To follow up". It is like any other view: it can be edited and deleted, and added again from the template.
_Avoid_: today, daily tasks, daily digest

**Naming template**:
A name built from variable blocks (date, subject, sender and others) and text, stored as an id such as `{date} {subject}`. It names the folders and files a rule writes. The values come from the mail and are cleaned before they are filled in.
_Avoid_: template (alone, it means a rule template), placeholder, macro

## AI

**Assistant**:
Phygital Mail's AI helper. The panel beside the compose page and the Assistant page on the icon rail are the same agent. Their setup decides the context and the tool permissions.
_Avoid_: helper, Copilot, agent (when you mean the product)

**Conversation** (conversation):
A multi-turn exchange with the Assistant, saved for later.

**Turn** (turn):
One question and answer in a conversation: one question or command from the user, and the Assistant's answer, tool calls and approvals for it. Regenerate and edit work turn by turn.
_Avoid_: round, message (when you mean one question and answer)

**Command** (command):
The user tells the Assistant directly to run one Skill on the draft, such as "Translate" or "Format". It is the question of that turn, and the model does not see it.
_Avoid_: slash command, shortcut

**Run** (run):
One execution in which the Assistant works on a turn or a command. It can stop midway to wait for approval (**interrupted**). When every approval has a result, it goes on (**resume**). A conversation has at most one unfinished run at a time.
_Avoid_: task, job

**Run ledger** (`runLedger`):
The only place that can change the state of runs and approvals. Each change first checks the old state. It is what keeps an approval to at most once.

**Sent view**:
The part of a conversation that a run really sends to the model: the first question, a summary or a note about what was left out, and the latest turns that fit in the context window.
_Avoid_: context (when you mean this part of the history)

**Proposal** (proposal):
A change to the draft body that the Assistant suggests and the user accepts or rejects. It is either a word-by-word edit or a full rewrite.
_Avoid_: suggestion, diff

**Approval** (approval):
A tool call or an egress that runs only after the user approves it. An approval is bound to the call ID, the final arguments and the version of the target object.

**Question** (question, `ask_user_question`):
A tool call where the Assistant stops and asks the user to pick from a few options or write an answer. An MCP server's form (MRTR's `input_required`) also shows as a question card, and after the answer the call runs again with it. It rides on an approval: an answer approves with the reply, each question can be skipped, and skipping all of them rejects. "Allow all" and "Allow for this conversation" do not answer for the user.

**Model service** (`ModelService`):
A model API the user adds (OpenAI compatible, Anthropic compatible, or a subscription sign-in). It is referred to by a **slug** that does not change.
_Avoid_: provider (when you mean the service), backend

**Managed config** (`ManagedBy`):
Model services, MCP servers and skills, plus instructions for the Assistant, that an agent gateway (such as magpie) writes into `~/.phygital-mail/external`. Phygital Mail syncs them in, and the interface marks them "Managed by magpie". They can be changed only on the gateway's side. The model the gateway picks is read directly as the default model in use (`DefaultModelBy`) and is not written into settings. When the model connection is removed, its model services go too and the default model goes back to the user's own. The other items follow the gateway's library (ADR 0041).
_Avoid_: external service, imported config

**Generate model**:
The model that writes text, for summaries, translation, the Assistant and more. The **default model** (`DefaultModel`) is its default. The **small tasks model** (`SmallModel`) is optional, for summaries, translation and quick replies.

**Judge model** (judge, `JudgeService`):
A model that only answers yes/no, single-choice and score questions, with a probability, such as the model the label sorter uses. With no judge model, the generate model answers instead.
_Avoid_: classification model, classifier (when you mean the model)

**Quick replies** (`QuickReplies`):
A few complete reply drafts shown at the bottom of a received message.
_Avoid_: fast reply, smart reply

**Translate with** (`Translator`):
Whether translation uses the built-in model or a plugin that provides the `translate` capability.

**Masking** (mask):
Personal data and secrets in all text sent to a cloud service (mail, drafts, user input, tool results, history) are handled by category. **Mask** swaps them for placeholders before sending. Placeholders in the model's output are swapped back before the user sees them, a tool runs, or mail goes out. **Warn only** sends them as is and only records them. **Block** does not send the request at all. Cloud services include model services and translation plugins. Apple Intelligence and system translation run on this computer and are not masked.
_Avoid_: hiding, anonymizing, redact

**Recognition model**:
A small model that runs on this computer during masking. It finds values in the text that rules cannot find (names and addresses in a body, and so on) and hands them to masking by category. It does not write text and is not a model service. A model service on localhost is still masked.
_Avoid_: local model, NER, masking model

## Extensions

**Skill**:
A `SKILL.md` prompt file. It can be hooked into the interface with `phygital-mail-` metadata. It cannot run code.
_Avoid_: skill script, prompt plugin

**Plugin** (Plugin):
An extension with a `plugin.json`. The user installs it from a folder. A **script plugin** is JS that runs in a sandbox, limited by the permissions its manifest declares. A **native plugin** is a shared library that runs in a child process. It is trusted code and has no permission limits.
_Avoid_: extension (when you mean a plugin), add-on

**Capability** (capability):
A feature a plugin declares in its manifest, built on one contract for both kinds of plugin, such as `translate` or `models`. Only a native plugin can declare `login` (the user signs in to the plugin's own service).

**Action / Card / Tool / Hook**:
A plugin's four extension points. An **Action** is a button in the interface. A **Card** is a declarative card the plugin returns and the client draws. A **Tool** is a tool the Assistant can call. A **Hook** is a callback for a mail event (`message.received`, `message.beforeSend`).

**Trust source** (`trust`):
How a grant came about. Phygital Mail has no plugin registry, so the source in use is `user`: the user saw the risk notice and granted it.

**Show tools** (`show_mail`, `show_draft`):
The only tools in `phygital-mail mcp` with an MCP Apps interface. The model calls them when the user wants to see a message or a draft, and they open a plain-text card in the host. The other tools only return data.
_Avoid_: preview tool, widget

**Source mark** (`holds_mail`):
A lasting mark that a conversation or plugin has received mail content. An egress from something with this mark is treated as one that has read mail.
_Avoid_: taint

## Running

**Backend process**:
Phygital Mail's background process. It owns the data folder, accounts and credentials, sync workers, rules and labels. It keeps receiving mail and sends notifications when the interface is not there. It is not the same as a "protocol backend" (an implementation such as IMAP or JMAP) (ADR 0038).
_Avoid_: daemon, server side

**Interface**:
Phygital Mail's graphical client process. It uses the backend through the Local API and never opens the database itself. Closing the window hides it first, and after 5 minutes hidden the interface process quits. Quitting the app quits the backend with it by default (ADR 0038).
_Avoid_: front end, GUI

**Aurora layout**:
The main window's design: a floating icon rail (Mail, Sent, Starred, Contacts, Assistant, Settings) and one mail column. The list of the view fills the column, and a mail or draft opens in its place. Compose, reply and forward open inside the main window. Search uses the field in the top bar, and its results replace the list, with no popup (`app/aurora.go`, `app/mail_aurora.go`).
_Avoid_: three-pane layout, compose window, search palette

**Owner**:
The process that holds the data folder lock (`ownerlock`, `<data folder>/mail.lock`) and is the only one that can open the database. Another process that tries gets `ErrAnotherOwner`. After the split, the backend process always has this role (ADR 0038).
_Avoid_: main process

**Background receiving**:
A three-way choice that decides whether the backend keeps receiving when the interface is gone (ADR 0038). **Stop when the window closes**: closing the window quits the backend the interface started, with it. **Keep after closing, stop on quit** (the default): after the window closes, the backend and the tray stay, and quitting the app quits the backend. **Always keep receiving**: quitting the app closes only the interface, the backend stays, and the tray menu also has "Quit and Stop Receiving". When the interface is already gone, the tray's "Quit" has no interface to close and is the same as "Quit and Stop Receiving". When a background rule is on, at least the second choice applies. The backend reads it, and a change applies at once. It replaces the old "keep running after closing" switch.

**Cross-device sync**:
Bringing accounts, settings and credentials to the user's other devices. Off by default. The data is encrypted and kept in storage the user picks (ADR 0039). The ADR is a design only, with no implementation yet. "Sync" alone means receiving and syncing with the mail server.
_Avoid_: cloud sync, account sync, backup

**Sync key**:
The key that encrypts cross-device sync data. It exists only on the user's own devices, and the storage cannot get it (ADR 0039).
_Avoid_: master password, passphrase

**Device pairing**:
A device that has the sync key gives it to a new device. The old device shows a QR code or a one-time code, and the new device scans it or types it once (ADR 0039).

**Recovery code**:
A code the user gets the first time cross-device sync is turned on. When every device is lost, it gets the sync key back (ADR 0039).
_Avoid_: backup passphrase

**Redact** (`Redact`):
Replacing known credentials and plugin secrets in logs, error messages and plugin output with `[redacted]`, so they cannot be recovered.
_Avoid_: masking (when you mean this)

**Local API**:
The JSON-RPC the owner serves on `mail.sock`, limited by the `ui`, `full` or `mcp` role.
_Avoid_: local server

**Error code**:
The stable name of an error on the Local API (such as `stale_draft`). Renaming it breaks the API. The interface text key is `error.<code>` by default and is registered only once, in the `rpcbind` error table.
_Avoid_: wire code, error number (when you mean the numeric JSON-RPC code)
