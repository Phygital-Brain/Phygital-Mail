## What and why

<!-- What changed, and why. Link the issue if there is one. -->

## Checklist

- [ ] Tests added or updated. They use fake data and fake mail servers only.
- [ ] `go test -count=1 ./...` passes (and `cd web && bun run typecheck && bun run test` if the web changed).
- [ ] Docs updated in `docs/` if people will notice the change.
- [ ] Texts that people see are in `internal/i18n/en.json`, and `go tool mygo generate` ran. See TRANSLATING.md.
- [ ] A line added under `## Unreleased` in CHANGELOG.md.
- [ ] No secrets, real mail or personal data in the change.
- [ ] No em dashes in docs.

## Effect on privacy and safety

<!-- Does it send mail or data out of the Mac? Does it let an AI app, the Assistant or a plugin do more? Does it touch the Keychain, the locked folder, the Local API or an approval? Write "none" and say why, or describe it. -->
