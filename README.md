# Phygital Mail

Phygital Mail is a private, light, local-first mail app for the Mac. It has an AI assistant built in. It also runs an MCP server, so other AI apps can read your mail and write drafts.

Your mail stays on your computer. You decide what the assistant can see and do.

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

## License

Phygital Mail is licensed under the GNU AGPL 3.0 (see LICENSE). Third-party notices are in NOTICE and LICENSE-APACHE-2.0.
