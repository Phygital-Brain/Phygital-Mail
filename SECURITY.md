# Security policy

Phygital Mail reads, stores and sends your mail, and it lets AI apps read mail and write drafts. Report security problems as described below.

Based on Godwit. Not made by or affiliated with Godwit or any mail provider. Problems in Godwit itself go to the Godwit project.

> [!IMPORTANT]
> Phygital Mail is pre-release software and has not had an outside security audit. See [docs/threat-model.md](docs/threat-model.md) for what is known and what is still open.

## Supported versions

Only the latest release gets security fixes. Updating is the fix. See [docs/updates.md](docs/updates.md).

| Version | Security fixes |
|---|---|
| The latest release ([see Releases](https://github.com/Phygital-Brain/Phygital-Mail/releases/latest)) | Yes |
| Anything older | No, please update |

## Reporting a problem

Please **do not** open a public issue, discussion or pull request for a security problem.

1. Open [a private security advisory](https://github.com/Phygital-Brain/Phygital-Mail/security/advisories/new). Only the maintainer sees it.
2. Include what the next section lists.
3. Never send real passwords, keys, tokens or real mail. Use test data and fake accounts.

There is no email contact. Use private reporting.

## What to include

- The app version (shown in **Settings › About**) and your macOS version.
- What you found, and which part of the code it is in, if you know.
- The steps to reproduce it.
- What an attacker could do with it, and what they need first.

## What happens next

| When | What |
|---|---|
| Within 3 days | You get a first answer saying the report arrived |
| Within 10 days | The maintainer confirms the problem, or explains why it is not one, and agrees a plan with you |
| Usually within 30 days | A fixed release is published |
| After the release | The advisory is published |

The maintainer works on this in spare time. You hear from the maintainer if a date moves. Please keep the problem private until the fixed release is out, or until 90 days have passed, whichever comes first.

## Credit

If you want, you are named in the published advisory and in [CHANGELOG.md](CHANGELOG.md). Give the name or GitHub account to use, or say you prefer to stay anonymous. There is no paid bug bounty.

## Testing in good faith

If you follow this policy, the maintainer will not take action against you for your research. Please:

- test only on your own Mac, your own data and fake mail servers, or accounts you have permission to test
- never open, read or change other people's data
- stop and report as soon as you see someone else's data
- do not run denial-of-service tests against a mail server you do not own

## In scope

These come from [docs/threat-model.md](docs/threat-model.md) and [docs/safety.md](docs/safety.md).

- Any way to read the locked folder (the encrypted disk image) or the mail inside it without the Keychain key, or to make the app write mail unencrypted.
- Any way to read mail account passwords or the Local API token files without the access the docs describe.
- Any way to send mail, send data to a host, or grant a plugin or MCP server without the approval the docs promise.
- Any way to approve an approval card outside the app window. Only the app window can approve.
- Any way for an AI app, the Assistant or a plugin to exceed its permissions.
- Any way to get around the **Send through MCP** setting.
- Any way for received mail to load remote content, run script or reach a local address against the privacy settings.
- Any way to fake the sender checks so forged mail shows as verified.
- Any change that damages the user's mail or data and cannot be undone.

## Out of scope

- An AI model following instructions hidden in a message (prompt injection). That is a known limit of today's AI models.
- The defences are in [docs/safety.md](docs/safety.md). Send improvements as normal issues.
- A user asking the Assistant to do something harmful to their own data, after they approved it.
- Programs running as you that read the Keychain key or the Local API token files, malware on the Mac, and native plugins. The [threat model](docs/threat-model.md) lists these as limits.
- A mail provider or a model service you choose reading what you send them.
- Problems in Godwit itself, in a mail provider, in macOS or in your AI app. Please report those to them.
- The open findings already listed in [docs/threat-model.md](docs/threat-model.md).
- Problems in a dependency that the app does not use in a harmful way.
- Reports from automated scanners with no attack that works.

## Keeping your own setup safe

- Update when a new release comes out.
- Keep **Send through MCP** on **Confirm each time** or **Not allowed**.
- Keep the Local API off unless you need it.
- Use a Mac login password and FileVault, and keep backups.
- More in [docs/safety.md](docs/safety.md) and [docs/privacy.md](docs/privacy.md).
