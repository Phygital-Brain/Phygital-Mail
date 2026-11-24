<p align="center"><img src="docs/images/header.png" alt="A dark panel reads Phygital Mail with the line private mail, straight to your server, next to a blue panel with an open envelope icon." width="100%"></p>

<h1 align="center">Phygital Mail</h1>

<p align="center"><b>A private, light, local-first mail app with a built-in AI Assistant.<br>Your mail stays on your Mac, and you decide what the Assistant and other AI apps can see and do.</b></p>

<p align="center">
<a href="LICENSE"><img src="https://img.shields.io/badge/open%20source-AGPL--3.0-4D5BFF" alt="Open source: AGPL-3.0"></a>
<a href="docs/setup-computer.md"><img src="https://img.shields.io/badge/platform-macOS%20on%20Apple%20silicon-0B0D12" alt="Platform: macOS on Apple silicon"></a>
<a href="go.mod"><img src="https://img.shields.io/badge/built%20with-Go-00ADD8" alt="Built with Go"></a>
<a href="docs/where-your-data-lives.md"><img src="https://img.shields.io/badge/encrypted%20at%20rest-AES--256-C8F031?labelColor=0B0D12" alt="Encrypted at rest with AES-256"></a>
<a href="docs/privacy.md"><img src="https://img.shields.io/badge/local--first-your%20mail%20stays%20here-8A94FF?labelColor=0B0D12" alt="Local-first"></a>
<a href="docs/privacy.md"><img src="https://img.shields.io/badge/analytics%20code-none%20found-0B0D12" alt="No analytics code found"></a>
<a href="docs/roadmap.md"><img src="https://img.shields.io/badge/status-pre--release-orange" alt="Status: pre-release"></a>
</p>

<p align="center">
<a href="docs/connect-your-ai.md"><img src="https://img.shields.io/badge/MCP-server%2C%2016%20tools-black" alt="MCP server with 16 tools"></a>
<a href="docs/connect-your-ai.md"><img src="https://img.shields.io/badge/works%20with-any%20MCP%20app-d97757" alt="Works with any MCP app"></a>
<a href="docs/assistant.md"><img src="https://img.shields.io/badge/Assistant-asks%20before%20it%20acts-C8F031?labelColor=0B0D12" alt="The Assistant asks before it acts"></a>
<a href="docs/ai-models.md"><img src="https://img.shields.io/badge/models-cloud%20%C2%B7%20local%20%C2%B7%20Apple%20Intelligence-8A94FF?labelColor=0B0D12" alt="Models: cloud, local and Apple Intelligence"></a>
<a href="docs/safety.md"><img src="https://img.shields.io/badge/known%20vulnerabilities-none%20(govulncheck)-0B0D12" alt="No known vulnerabilities in govulncheck"></a>
<a href="#credits"><img src="https://img.shields.io/badge/based%20on-Godwit%20(Apache--2.0)-F1EDE4?labelColor=0B0D12" alt="Based on Godwit, Apache-2.0"></a>
</p>

<p align="center">
<a href="#quick-start-build-from-source">Quick start</a> ·
<a href="#choose-how-to-run-it">Ways to run</a> ·
<a href="#what-it-can-do">What it can do</a> ·
<a href="#safety-and-privacy">Safety</a> ·
<a href="#words-youll-see">Words</a> ·
<a href="#all-the-guides">All guides</a>
</p>

Free and open source under the AGPL-3.0 license. Use it, fork it and change it, share your changes, and keep the credit.

<details>
<summary><b>Table of contents</b></summary>

- [Screenshots](#screenshots)
- [What it is](#what-it-is)
- [Safety and privacy](#safety-and-privacy)
- [How it works, in one picture](#how-it-works-in-one-picture)
- [Words you'll see](#words-youll-see)
- [Choose how to run it](#choose-how-to-run-it)
- [What it can do](#what-it-can-do)
- [Quick start (build from source)](#quick-start-build-from-source)
- [All the guides](#all-the-guides)
- [This repository](#this-repository)
- [Not supported yet](#not-supported-yet)
- [Help and feedback](#help-and-feedback)
- [Contributors](#contributors)
- [Credits](#credits)
- [No warranty](#no-warranty)
- [License](#license)

</details>

> [!NOTE]
> Phygital Mail is a fork of the open source mail app [Godwit](#credits). It is not made by or affiliated with the Godwit authors.

## Screenshots

<table align="center">
<tr>
<td align="center"><img src="docs/images/main-window.png" alt="The mail window: the side rail on the left, the mail list in the middle and the reader on the right." width="420"><br><sub>The mail window: side rail, list and reader.</sub></td>
<td align="center"><img src="docs/images/screenshot-assistant.png" alt="The Assistant page: a chat with the Assistant, and an approval card that asks you before it runs a tool." width="420"><br><sub>The Assistant asks before it runs a tool.</sub></td>
</tr>
</table>

## What it is

Phygital Mail is a mail app for your Mac. It reads mail from your servers and keeps a copy in a folder on your computer that is encrypted. There is no account with us and no server of ours.

![A panel reads private by design, no account with us and no tracking, next to four tiles: encrypted with AES-256 on Mac, open source under AGPL-3.0, local and direct.](docs/images/promises.png)

It has a built-in AI Assistant that is off until you add a model. It also has an MCP server (a standard way for AI apps to use tools). With it, apps such as Claude can read your mail and write drafts. Sending through MCP is off unless you turn on **Send through MCP**, and the app window must approve it.

A short example of what you can ask the Assistant:

```text
You:        Find the mail from Acme about the invoice and write a short reply for me.
Assistant:  I found 1 thread from Acme. I wrote a draft reply. It is in Drafts, marked as
            written by a program. Check it, then send it yourself.
```

<!-- image to add: screenshot-chat.png (The Assistant in a chat: you ask for a reply, it searches your mail and saves a draft that you check before sending.) -->

## Safety and privacy

> [!WARNING]
> Phygital Mail has not been tested with a real mailbox. All testing so far used fake mail servers on macOS 27.2 with an Apple M2 Max. Try it first with an account you can afford to lose access to, and keep a backup.

- Encrypted at rest. The app data lives in an encrypted disk image (AES-256). The key is random and sits in the macOS Keychain.
- Passwords in the Keychain. Mail account passwords are stored in the Keychain, not in a file.
- Drafts only. The Assistant, plugins and connected AI apps can write drafts. The MCP tools cannot delete or move mail. No plugin can send. An MCP send needs **Send through MCP** and your approval in the app window.
- You approve. The app asks before a tool runs. Only the app window can answer approval cards or approve an MCP send.
- Masking. Before text goes to a model off your Mac, the app swaps private values for placeholders. Masking has limits, listed in [Limits](docs/limits.md).
- No analytics code. A code review found no analytics or tracking code. It was a review only, not a network capture.
- No known vulnerabilities. A `govulncheck` scan on 2026-11-24 found none. This covers known issues in Go packages only.
- **Remote images** load only when you allow it. The default is **Ask each time**.

Read more in [Safety](docs/safety.md), [Privacy](docs/privacy.md) and the [Threat model](docs/threat-model.md).

![A dark panel reads no middle man, with a line that joins your computer straight to your mail server and the words their cloud struck out.](docs/images/direct.png)

![A blue panel reads AES 256 and a lock, with the line: your mail, locked in an encrypted disk on Mac, and a beige panel that says the key is in the Keychain.](docs/images/encryption.png)

![A beige panel reads stays with you, and a dark panel says your mail only leaves for your mail server, an AI you add and images you allow.](docs/images/local.png)

![Two panels compare a message you see with the same message as the AI sees it, where the phone number, card number, code and email name are swapped for labels.](docs/images/masking.png)

## How it works, in one picture

![Three panels show the app, your data and the outside: the window and engine on your computer, an encrypted disk on Mac with keys in the Keychain, and your mail server plus an AI only if you add one.](docs/images/how-it-works.png)

The window and the engine (the backend process) are two processes. The engine syncs mail and holds your data. AI apps talk to the engine through the MCP server or the Local API. A gateway there allows, asks about or refuses each tool call. See [How it works](docs/how-it-works.md).

## Words you'll see

| Word | What it means here |
|---|---|
| Assistant | The AI helper built into the app. Off until you add a model |
| MCP | A standard way for AI apps to use tools. The app has an MCP server |
| IMAP | The way the app reads mail from your server. IDLE lets the server push new mail at once |
| Draft | A message being written. The only kind of mail an AI can write |
| Approval | A question the app asks before a tool runs |
| Locked folder | The encrypted disk image that holds your app data |
| Backend process | The background engine. It can keep running after you close the window |
| Local API | A socket that lets other programs on your Mac talk to the app. Off by default |
| Masking | Swapping private values for placeholders before text goes to an outside model |
| Beta | A Settings page with switches for experimental account types |

More in the [Glossary](docs/glossary.md).

## Choose how to run it

| Way | Where | Cost | Guide |
|---|---|---|---|
| Build from source | Your Mac, Apple silicon | Free | [Set up your computer](docs/setup-computer.md) |
| Signed download | Not available yet | Not applicable | [Roadmap](docs/roadmap.md) |

> [!TIP]
> Use the built-in Assistant with a model that runs on your Mac if you want nothing to leave it. See [AI models](docs/ai-models.md).

## What it can do

- Read and write mail with IMAP and SMTP, with drafts, signatures, send later and undo send (10 seconds). See [Reading mail](docs/reading-mail.md) and [Writing mail](docs/writing-mail.md).
- Organize with folders, labels, saved views and rules. See [Organizing mail](docs/organizing-mail.md).
- Search all your mail. See [Search](docs/search.md).
- Ask the Assistant to summarize, translate, search and draft. See [The Assistant](docs/assistant.md).
- Connect other AI apps through the MCP server, with 16 tools. See [Connect your AI](docs/connect-your-ai.md) and [Tools](docs/tools.md).
- Extend it with plugins and extra MCP servers. See [Add-ons](docs/addons.md).
- Check senders with the authentication results your provider adds. See [Sender security](docs/sender-security.md).
- Speed. On an Apple M2 Max, a cold start to the mail list took about 0.42 s without the encrypted disk, and about 0.6 s more to open it. Reopening the window took about 25 ms.

![A blue panel shows the app starts in 0.42 s, next to panels for 25 ms to reopen, 285 MB of memory and 57 MB for the whole app.](docs/images/speed.png)

![A wall lists 21 things it can do for accounts and servers.](docs/images/features-accounts-and-servers.png)

![A wall lists 19 things it can do for reading mail.](docs/images/features-reading-mail.png)

![A wall lists 18 things it can do for writing and sending mail.](docs/images/features-writing-and-sending.png)

![A wall lists 22 things it can do for organizing mail.](docs/images/features-organizing-mail.png)

![A wall lists 13 things it can do for search and contacts.](docs/images/features-search-and-contacts.png)

![A wall lists 24 things it can do for the Assistant.](docs/images/features-the-assistant.png)

![A wall lists 12 things it can do for connecting your AI.](docs/images/features-connect-your-ai.png)

![A wall lists 21 things it can do for safety and privacy.](docs/images/features-safety-and-privacy.png)

![A wall lists 15 things it can do for add-ons and languages.](docs/images/features-add-ons-and-languages.png)

![A wall lists 14 things it can do for Mac integration.](docs/images/features-mac-integration.png)

![The Settings page, with the list of pages on the left and the General page open on the right.](docs/images/settings-general.png)

## Quick start (build from source)

There is no signed download yet. You build the app on your Mac. You need a Mac with Apple silicon. You also need Go 1.27.4 and Bun 1.4.2 (the versions in `mise.toml`). The Swift compiler from Xcode or the Command Line Tools is required too.

1. Get the source code from the `Phygital-Brain/Phygital-Mail` repository on GitHub, and open a terminal in the `app/` folder.
2. Install the web page dependencies.

```bash
cd web && bun install --frozen-lockfile && cd ..
```

You should see Bun list the packages it installed.

3. Build the Apple Intelligence helper.

```bash
scripts/build-apple-intelligence.sh
```

4. Build the recognition model bridge.

```bash
scripts/build-guard-coreml.sh
```

5. Build the on-device translation helper.

```bash
scripts/build-system-translate.sh
```

Each script ends quietly when it works. It writes its file under `resources/darwin-<arch>/`.

6. Build the app.

```bash
go tool mygo build -skip-dmg -skip-notarize
```

When it finishes, the app is in `dist/darwin-arm64/`.

7. Copy the app into Applications.

```bash
cp -R "dist/darwin-arm64/Phygital Mail.app" /Applications/
```

8. Check it works. Open **Phygital Mail** from Applications. The first start creates your encrypted data and shows the first-run screens. Nothing else changes on your Mac.

> [!NOTE]
> Without a signing identity the build signs the app ad hoc and does not notarize it. Because you built it on this Mac, macOS opens it without the download prompt. Full steps, update and removal: [Set up your computer](docs/setup-computer.md).

## All the guides

Every page is in [the docs index](docs/README.md). The full list:

| Guide | Read it when |
|---|---|
| [Getting started](docs/getting-started.md) | You open the app for the first time |
| [Accounts](docs/accounts.md) | You add, change or remove a mail account |
| [Set up your computer](docs/setup-computer.md) | You build, install or remove the app |
| [Updates](docs/updates.md) | You want to know how the app updates |
| [Reading mail](docs/reading-mail.md) | You want to use the list, the reader and attachments |
| [Writing mail](docs/writing-mail.md) | You compose, reply or schedule mail |
| [Organizing mail](docs/organizing-mail.md) | You use folders, labels, views and rules |
| [Search](docs/search.md) | You need to find a message |
| [Notifications and sync](docs/notifications-and-sync.md) | You wonder how new mail arrives |
| [Sender security](docs/sender-security.md) | You want to know how the app checks a sender |
| [The Assistant](docs/assistant.md) | You want to use the built-in Assistant |
| [AI models](docs/ai-models.md) | You add a cloud, local or Apple Intelligence model |
| [Tools](docs/tools.md) | You want to see what an AI can do |
| [Connect your AI](docs/connect-your-ai.md) | You connect Claude or another AI app |
| [Examples](docs/examples.md) | You want ideas to ask |
| [Add-ons](docs/addons.md) | You add plugins or MCP servers |
| [Settings](docs/settings.md) | You look for a setting |
| [Languages](docs/languages.md) | You change the language |
| [Glossary](docs/glossary.md) | You meet a word you do not know |
| [Limits](docs/limits.md) | You want to know what the app does not do |
| [Roadmap](docs/roadmap.md) | You want to know the known gaps |
| [How it works](docs/how-it-works.md) | You want to know the parts of the app |
| [Safety](docs/safety.md) | You want the risks and what the app does about them |
| [Privacy](docs/privacy.md) | You want to know what leaves your Mac |
| [Threat model](docs/threat-model.md) | You want to know what the app protects |
| [Where your data lives](docs/where-your-data-lives.md) | You look for the files and Keychain items |
| [Undo and backups](docs/undo-and-backups.md) | You want to undo something or back up |
| [Troubleshooting](docs/troubleshooting.md) | Something goes wrong |
| [FAQ](docs/faq.md) | You have a short question |
| [Benchmarks](docs/benchmarks.md) | You work on speed in the code |
| [Process benchmark](docs/process-benchmark.md) | You measure the two-process split |
| [Release checklist](docs/release-checklist.md) | You prepare a release |

## This repository

Run all commands from the `app/` folder. Load Go and Bun first (the versions are in `mise.toml`).

| Folder | What is in it |
|---|---|
| `app/` | The window: mail views, reader, compose, drafts, outbox, settings, onboarding |
| `core/` | The engine: mail, mailsync, store (SQLite), auth, ai, gateway, skills, plugins, events |
| `backend/` | Mail protocols: IMAP, SMTP, POP3, JMAP, Exchange, Graph, Gmail |
| `cmd/phygital-mail/` | The program entry point |
| `web/` and `webui/` | The web pages in the window (source in `web/src`) |
| `internal/` | Shared code: i18n, theme, kit and more |
| `rpc/`, `rpcbind/`, `contract/` | How the window and the engine talk |
| `uiclient/` | The Local API |
| `mcpserver/` | The MCP server |
| `ownerlock/` | The lock that lets only one process open the data folder |
| `native/`, `resources/` | Swift helpers and their built output |
| `assets/` | App icon and logo |
| `scripts/` | Build and benchmark scripts |
| `packages/`, `sdk/` | The `magpie-agent` packages |
| `docs/` | User guides, plus `adr`, `research` and `agents` for developers |

Run the tests. The `app` package takes about four minutes.

```bash
go test -count=1 ./...
```

Check the web code.

```bash
cd web && bun run typecheck && bun run test
```

To change screen text, edit `internal/i18n/en.json` (English is the default), then run `go tool mygo generate`. To add a language, copy `en.json` to `internal/i18n/<tag>.json`, add its name in `app/settings_general.go`, run generate and run the tests. To change a colour, edit `internal/theme` and run `go test ./internal/theme ./app`. More in [AGENTS.md](AGENTS.md) and [GLOSSARY.md](GLOSSARY.md).

## Not supported yet

- **Other systems.** Only macOS on Apple silicon is built and tested. The encrypted disk uses a macOS tool.
- **Real mailboxes.** Only fake servers were used in testing.
- **A signed download.** There is none yet, so you build from source.
- **Sync between devices.** There is a design, but no code.
- **Deleting, moving or sending mail through MCP.** The MCP tools cannot delete or move mail. `send_draft` works only when you turn on **Send through MCP**.
- **Some account types.** JMAP, Exchange (EWS), POP3, Microsoft Graph and Gmail API are experimental. They sit behind switches in **Settings** > **Beta**, off by default.
- **Editing contacts.** Contacts are read only.

The full list is in [Limits](docs/limits.md).

## Help and feedback

| You want to | Go to |
|---|---|
| Fix a problem | [Troubleshooting](docs/troubleshooting.md) |
| Get a quick answer | [FAQ](docs/faq.md) |
| Report a bug or ask for a feature | A GitHub issue on `Phygital-Brain/Phygital-Mail` |
| Report a security problem | A private security advisory on the same repository, not a public issue. See [Safety](docs/safety.md) |

## Contributors

Contributors are listed in [CONTRIBUTORS.md](CONTRIBUTORS.md). Read [CONTRIBUTING.md](CONTRIBUTING.md) to send a change and [SECURITY.md](SECURITY.md) to report a security problem. The copyright holder is The Phygital Mail Authors.

## Credits

Phygital Mail is based on [Godwit](https://github.com/godwit-email), an open source mail app under the Apache-2.0 license. The Godwit notice is in [NOTICE](NOTICE) and the license text is in [LICENSE-APACHE-2.0](LICENSE-APACHE-2.0).

Main libraries, from `go.mod`:

- `go-imap`, `go-message`, `go-smtp`, `go-sasl` and `go-msgauth` (emersion) for mail
- `go-pop3` (knadh) and `go-ntlmssp` (Azure)
- `modelcontextprotocol/go-sdk` for the MCP server
- `zalando/go-keyring` for the Keychain
- `bluemonday` for cleaning mail HTML
- `mygo` (egoist) for builds
- `golang.org/x/crypto`, `x/net`, `x/oauth2`, `x/text` and `x/image`

You may use it, change it and share it. Keep the credit and the license texts, and share your changes under the AGPL-3.0.

## No warranty

Phygital Mail comes as is, with no warranty. Keep a backup of your mail and your data folder. See the warranty parts of [LICENSE](LICENSE) and [LICENSE-APACHE-2.0](LICENSE-APACHE-2.0).

## License

GNU AGPL-3.0, see [LICENSE](LICENSE). Parts come from Godwit under the Apache-2.0 license: see [LICENSE-APACHE-2.0](LICENSE-APACHE-2.0) and [NOTICE](NOTICE).

Copyright The Phygital Mail Authors.
