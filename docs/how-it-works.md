# How it works

This page is for anyone who wants a picture of what runs on their Mac and where their mail goes.

![Three panels show the app, your data and the outside: the window and engine on your computer, an encrypted disk on Mac with keys in the Keychain, and your mail server plus an AI only if you add one.](images/how-it-works.png)

- [The pieces](#the-pieces)
- [When mail arrives](#when-mail-arrives)
- [When you send](#when-you-send)
- [What is stored](#what-is-stored)
- [How fast and how big it is](#how-fast-and-how-big-it-is)
- [A map of the code](#a-map-of-the-code)
- [What we tested](#what-we-tested)

## The pieces

Phygital Mail is one app made of several parts. Each has one job.

- **The window.** The part you see. The rail, the mail list and settings are drawn natively on the Mac. The message body, the compose editor, the Assistant page and the signature editor are web pages shown inside the window (ADR 0012).
- **The engine (the "backend").** A second process. It owns your accounts, your mail, labels, rules, search, sending and the Assistant. The window only asks it to do things. Only the window can answer approval cards and approve an MCP send. Closing the window can leave the engine running, so mail keeps arriving. The **Background receiving** setting decides this.
- **The web pages.** Compose, reader, Assistant and signature editor, each with its own trust level. None of them may make requests to the internet. Mail HTML sits in a sandboxed frame inside the reader.
- **The Local API.** A socket file named `mail.sock` in the data folder. Other programs on this Mac talk to the engine through it. It is only for your own user. The switch **Allow external apps and scripts** is off by default. Without it, only Phygital Mail's own window connects (ADR 0002).
- **The MCP server.** Started by `phygital-mail mcp`. It lets other AI apps read your mail and write drafts through the Local API. It has 16 tools, and `send_draft` works only if you set **Send through MCP**. See [Connect your AI](connect-your-ai.md) and [Tools](tools.md).
- **Plugins.** Extra features that run under a permission check. Native plugins run as trusted subprocesses (ADR 0015). See [Add-ons](addons.md).
- **The Assistant.** Runs inside the engine. AI features are off by default. When you use a cloud model, the app first hides sensitive values such as phone numbers and codes before the text leaves (ADR 0025). See [Assistant](assistant.md) and [Privacy](privacy.md).

Only one process may own the data folder at a time. The engine holds a lock file `mail.lock` for that.

## When mail arrives

1. The engine keeps a connection to each mail server. For IMAP it watches the inbox with IMAP IDLE (push), so the server tells it as soon as new mail arrives. Other kinds poll when the server cannot push.
2. The engine copies the new message from the server into the local store (`core/mailsync`). Only the range you chose is copied, **Latest 500 per folder** by default. The inbox gets the whole range. Other folders start with a fifth of it (at least 100 messages), and Junk and Archive with a tenth (at least 50). Older mail loads when you scroll to it.
3. The engine's mail code (`core/mail`) reads the message, cleans the HTML, finds sign-in codes and links, and checks who really sent it.
4. Your rules and labels run on the new mail (ADR 0030, 0014). They run on this computer, not on the server.
5. The engine sends a small event on its message bus. The window sees it and updates the list and unread counts. A notification can show.

If the window is closed, steps 1 to 4 still run while the engine runs. See [Notifications and sync](notifications-and-sync.md).

## When you send

1. You write in the compose page. The draft is saved as you write.
2. You press send. The message goes into the **outbox** and waits for 10 seconds. During this time you can undo the send (ADR 0006).
3. The engine sends it through SMTP (or the account's own way: JMAP, EWS, Graph or Gmail API).
4. Then it files a copy in the Sent folder. Before it adds that copy, it looks for the message by its Message-ID, so a copy that is already there is not added twice.

The rule is "send at most once". If the server answers with a hard error (5xx), the message fails at once. If the network drops or the server says "try later" (4xx), the engine retries with growing waits: 1 minute, doubling, up to 1 hour. If the server may have accepted the message but the answer was lost, the app marks it as unverified and asks you to confirm, resend or discard. It does not send again by itself. A message queued for more than 3 days fails with "Queued too long".

An AI app that talks to the MCP server can write drafts. It sends only through **Send through MCP**, and you choose what happens: **Confirm each time**, **Send directly**, or not allowed (ADR 0003, 0023). See [Writing mail](writing-mail.md) and [Undo and backups](undo-and-backups.md).

## What is stored

- Your mail data lives in an encrypted disk image (AES-256) at `~/Library/Application Support/Phygital Mail/Mail.sparsebundle`. It is opened at `.../Phygital Mail/Mail` while the app runs. The key is random and kept in the macOS Keychain (service `phygital-mail-vault`).
- Inside the image: the local database (SQLite), attachments, the outbox and an image cache.
- Mail account passwords are in the Keychain (service `phygital-mail`), never in files.
- Your mail also stays on your mail servers. Phygital Mail talks to them directly with no server in between.

See [Where your data lives](where-your-data-lives.md) for the full list.

## How fast and how big it is

Numbers from `scripts/procbench`, with 2,000 test messages and 3 runs, on an Apple M2 Max:

| What | Result |
| --- | --- |
| Cold start to the mail list, without the encrypted disk | about 0.31 s |
| Opening the encrypted disk | about 0.6 s more |
| Reopening the window while the engine runs | about 25 ms |
| Memory, all processes together | about 300 MB |
| Helper processes | 3 |

The Assistant page starts only the first time you open it. New mail on the inbox arrives by IMAP IDLE (push), so there is no wait for a timer. More in [Benchmarks](benchmarks.md).

## A map of the code

The full folder list is in [the README](../README.md), and the rules for people and tools that change the code are in [AGENTS.md](../AGENTS.md). Short map:

| Folder | What it holds |
|---|---|
| `app/` | The window: mail list, reader, compose frame, search, settings, onboarding |
| `core/` | The engine: accounts, mail, store, sync, rules, search, sending, the Assistant |
| `core/auth` | Sign-in with Google and Microsoft, and server detection |
| `core/gateway` | Decides if an Assistant tool call may run, needs approval, or is refused |
| `backend/` | One folder per server kind: IMAP, SMTP, POP3, JMAP, Exchange EWS, Graph, Gmail API |
| `cmd/phygital-mail` | The program itself: window start (`gui.go`), engine start (`backend.go`), `mcp`, `call` |
| `web/` and `webui/` | The web pages in the window, and the bridge to them |
| `rpc/`, `rpcbind/`, `uiclient/` | How the window, the engine and other programs talk to each other |
| `mcpserver/` | The MCP server |
| `internal/` | Shared parts: texts (`i18n`), colours and sizes, component kit, icons |
| `docs/adr` | The written design decisions |

For the decisions behind this design, start with ADR 0002 (single owner and Local API), 0003 (no extension can send), 0006 (send at most once), 0010 (AI off by default) and 0025 (mask at cloud egress). They are in `docs/adr`.

## What we tested

We tested macOS 27.2 on Apple M2 Max, Phygital Mail 0.1.0, on 2026-11-24, with fake mail servers only. The message paths and the folder map come from the code, and the speed numbers come from `scripts/procbench`.

We did not test a real mailbox, other Mac models, or other mailbox sizes.

## What next

- [Where your data lives](where-your-data-lives.md): the stored data in detail.
- [Threat model](threat-model.md): what the design protects against.
- [Connect your AI](connect-your-ai.md): the MCP server and the Local API.
- [The docs index](README.md)
