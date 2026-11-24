# Contributing

Phygital Mail is free and open source under the [AGPL-3.0](LICENSE) licence, based on Godwit (Apache-2.0, see [NOTICE](NOTICE)). You can send bug reports, fixes, translations and clearer docs. Small, focused changes are the easiest to review.

## Reporting a problem

Click **New issue** on GitHub and pick a form:

| Form | Use it when |
|---|---|
| **Something does not work** | You hit a bug or an error message |
| **Idea or feature** | You want something new or different |
| **Question** | You want to know how to do something |
| **Report a security problem, privately** | Someone could reach your mail or misuse the app. Only the maintainer sees it. See [SECURITY.md](SECURITY.md) |

**Leave out passwords, keys, tokens and real mail before posting.** Issues are public. For security problems, do not open an issue: follow [SECURITY.md](SECURITY.md).

## Changing the code

1. Read [AGENTS.md](AGENTS.md) and [GLOSSARY.md](GLOSSARY.md). They explain the code and the rules that must not break.
2. Load the tools:

   ```bash
   source ~/Desktop/phygital-mail/env.sh
   ```

   That path is the maintainer's setup. Any setup with Go, bun and the project's go tools works. The [README](README.md) lists the steps.
3. Make your change, with a test. Tests use fake data and fake mail servers only. Never use a real mailbox or a real secret in a test.
4. Run the Go tests:

   ```bash
   go test -count=1 ./...
   ```

   The `app` package takes about four minutes.
5. Run the web tests:

   ```bash
   cd web && bun run typecheck && bun run test
   ```

6. If people will notice the change, update the matching page in `docs/` and add a line under `## Unreleased` in [CHANGELOG.md](CHANGELOG.md).
7. Open a pull request. The template asks what changed, why, and the effect on privacy and safety.

## Changing a text or a language

See [TRANSLATING.md](TRANSLATING.md).

## Rules

- **Never weaken the safety rules** in [AGENTS.md](AGENTS.md). A change that touches one needs a good reason, a test and a clear note in the pull request.
- Sending stays with the user. The Assistant and plugins write drafts. MCP sends only under the **Send through MCP** setting.
- A change that sends mail or data out of the Mac needs an approval that names the recipients or the host.
- No tool may take a password or a key.
- Do not add a dependency without a strong reason.
- Keep the Godwit credit ([LICENSE-APACHE-2.0](LICENSE-APACHE-2.0), [NOTICE](NOTICE)).

## Releases (maintainers)

1. Set the new version in `mygo.config.ts` and in [CITATION.cff](CITATION.cff).
2. Move the notes under `## Unreleased` in [CHANGELOG.md](CHANGELOG.md) to a heading with the version and date.
3. Run the tests. The steps are in [docs/release-checklist.md](docs/release-checklist.md).

## Writing docs

The docs are for people who have never used a terminal.

- Short sentences (8 to 20 words), everyday words, "you". Explain a technical word the first time.
- Headings in sentence case, phrased the way a reader would ask.
- One command per code block, and say what the reader should see.
- Button and page names in **bold**, exactly as on screen. Example prompts in *italics*. Commands, settings and file names in `code`.
- No em dashes. Use colons, commas or brackets.
- Never write that something was tested unless it was. Say "not supported" with the reason.
- Where it matters: "Based on Godwit. Not made by or affiliated with Godwit or any mail provider."

## Credit and licence

By contributing, you agree that your work is shared under the [AGPL-3.0](LICENSE) licence, the same as the rest of the project. Keep the original credit ([LICENSE](LICENSE), [LICENSE-APACHE-2.0](LICENSE-APACHE-2.0), [NOTICE](NOTICE), [CITATION.cff](CITATION.cff)).
