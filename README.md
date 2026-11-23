# Phygital Mail

Phygital Mail is a private, light, local-first mail app for the Mac. It has an AI assistant built in. It also runs an MCP server, so other AI apps can read your mail and write drafts.

Your mail stays on your computer. You decide what the assistant can see and do.

## User guide

How to use every part of the app, step by step: [the docs index](docs/README.md).

## Build

Load the local Go and Bun tools first:

```sh
source ~/Desktop/phygital-mail/env.sh
```

Then, in the `app/` folder:

```sh
cd web && bun install --frozen-lockfile && cd ..
scripts/build-apple-intelligence.sh
scripts/build-guard-coreml.sh
scripts/build-system-translate.sh
go tool mygo build -skip-dmg -skip-notarize
```

The app is in `dist/darwin-arm64/`.

## Where things are

Top-level folders:

- `app/`: the Mac window you see. It draws the mail list, the reader, compose, search, settings and onboarding (the first-run screens).
- `core/`: the engine. It holds your accounts, mail, labels, rules, search, sending and the Assistant. It does not draw anything.
- `backend/`: the code that talks to mail servers, one folder per kind (IMAP, SMTP, POP3, JMAP, Exchange, Graph, Gmail).
- `cmd/`: the programs. `cmd/phygital-mail` is the app itself.
- `webui/`: the bridge between the native window and the web pages (compose, reader, Assistant, signature).
- `web/`: the web pages that sit inside the window: compose, reader, Assistant, signature, and the mail preview. Their source is in `web/src`.
- `internal/`: shared parts. Texts (`i18n`), colours and sizes (`theme`), the component kit (`kit`), icons, avatars, the image cache, proxy and system-language helpers.
- `rpc/`, `rpcbind/`, `uiclient/`: how the window and the engine talk to each other, and how other programs talk to the engine on this Mac (the Local API).
- `mcpserver/`: the MCP server that lets other AI apps read mail and write drafts.
- `contract/`: tests that check the engine behaves the same through every door.
- `ownerlock/`: makes sure only one copy of the app owns the data folder at a time.
- `native/` and `resources/`: small Mac helpers written in Swift (Apple Intelligence, on-device translation, the recognition model) and their built files.
- `assets/`: the app icon and logo.
- `scripts/`: build and measure scripts.
- `packages/` and `sdk/`: the `magpie-agent` package and the type files for plugin authors.
- `docs/`: decisions (`docs/adr`), research, the release checklist and notes for agents.
- `dist/`: the built app. It is made by the build and is not committed.

Inside `core/`:

- `core/mail`: reads mail files (MIME), cleans HTML, finds sign-in codes and links, and checks who really sent a message.
- `core/mailsync`: copies mail from the servers into the local store.
- `core/store`: the local database (SQLite) and its files.
- `core/auth`: sign-in with Google, Microsoft and others, and finding the right server for an address.
- `core/ai`: models, prompts and the check that hides private data before it goes to a model.
- `core/gateway`: decides if a tool call by the Assistant may run, needs your approval, or is refused.
- `core/skills`: reusable instructions (skills) for the Assistant.
- `core/plugins`: runs plugins and checks what each one may do.
- `core/events`: small message bus that tells the window something changed.
- `core/conn`, `core/coretest`, `core/internal`: connection tests, a ready-made engine for tests, and fake servers for tests.

Inside `app/` the files are grouped by name:

- `app.go`, `aurora.go`, `layout.go`, `shell.go`: the window, the icon rail and the page frame.
- `mail_*.go`, `search.go`, `savedview*.go`, `labels.go`: the mail list, filters, search and views.
- `reader*.go`: the open message.
- `compose_frame.go`, `drafts.go`, `outbox.go`: writing and sending.
- `settings*.go`, `onboarding*.go`: settings pages and adding accounts.
- `testdata/`: sample files used by the tests.

## How to

Build the app:

1. Run `source ~/Desktop/phygital-mail/env.sh`.
2. Run `cd web && bun install --frozen-lockfile && cd ..`.
3. Run `go tool mygo build -skip-dmg -skip-notarize`. The Mac helper scripts in the Build section above come first on a clean checkout.

Run the tests:

1. Run `source ~/Desktop/phygital-mail/env.sh`.
2. Go tests: `go test -count=1 ./...`. The `app` package takes about four minutes.
3. Web tests: `cd web && bun run typecheck && bun run test`.

Change a text:

1. Open `internal/i18n/<lang>.json`, for example `en.json`, and edit the line.
2. Run `go tool mygo generate`.
3. English is the default. Keep the other languages in step if the meaning changes.

Add a language:

1. Copy `internal/i18n/en.json` to `internal/i18n/<tag>.json`, for example `sv.json`, and translate the values.
2. Add the language name where the language list is built (`app/settings_general.go`) and, for pages, check `web/src/i18n.ts` is regenerated.
3. Run `go tool mygo generate`, then the tests.

Change a colour:

1. Open `internal/theme`. Colours and sizes are named there ("semantic" names such as Background, Muted, Unread).
2. Raw colour values come from `internal/palette`.
3. Run `go test ./internal/theme ./app`.

Design spec: the design is written in `~/Desktop/phygital-mail/design/SPEC.md`. That file is outside this repo, so it is not in git.

## License

Phygital Mail is licensed under the GNU AGPL 3.0 (see LICENSE). Third-party notices are in NOTICE and LICENSE-APACHE-2.0.
