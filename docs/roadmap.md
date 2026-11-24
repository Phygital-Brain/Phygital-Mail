# Roadmap

This page is for anyone who wants to know where Phygital Mail has known gaps.

Nothing here is promised or has a date.

The Wanted and Maybe items come from a code and security checkup of the project. The Not planned items come from the project's design notes (ADRs).

## Wanted

- **A separate Local API token for each role.** Connected AI apps and scripts should each get their own key, so one cannot act as another. Today the Local API trusts the programs of your Mac user account (ADR 0002).
- **A window key that other programs cannot read.** Only the app window can answer approval cards, approve an MCP send, or grant a plugin or MCP server. That part is done. The gap left is that a program running as you can read `ui-token` and connect as the window.
- **App-only Keychain access for the disk key.** The key to the locked folder should be readable by Phygital Mail alone, and not by other programs you run as yourself.
- **A check that the mounted disk is the right image.** The app should confirm that the folder it opens is its own encrypted image before it writes mail into it.
- **Testing with real mailboxes.** So far the app was tested with fake mail servers only, so real providers may show problems that the tests did not.
- **A Korean date test.** The checkup found no test for how dates show in Korean, which is one of the 15 shipped languages.

## Maybe

- **Syncing accounts and settings between your own devices.** There is a design (ADR 0039) with encryption and a recovery code, but no code yet.
- **A separate helper process for native plugins.** It would let the app keep macOS library checks on for its own code (ADR 0017).
- **Importing mbox or Maildir files into a Local archive.** The design for Local archive lists these as later work (ADR 0036).
- **Saving mail from a Local archive back to a server.** The design names it as a separate later need (ADR 0036).

## Not planned

- **Plugins that send mail.** No plugin, MCP tool or Assistant action can send without you. This is a deliberate rule (ADR 0003). Sending through MCP exists only as an opt-in setting with a confirmation by default.
- **Editing contacts.** Address books and contacts are read only by design (ADR 0040).
- **Skills that run code.** A skill is a prompt only (ADR 0009).
- **AI features that are on by default.** They stay off until you add a model service (ADR 0010).

## What we tested

- macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, 2026-11-24, with fake mail servers only. None of the listed items is built, so none was tested.
- Done since the first checkup: approvals work only from the app window, and the `govulncheck` scan (2026-11-24) found no known vulnerabilities.

## What next

- [Limits](limits.md)
- [Threat model](threat-model.md)
- [Safety](safety.md)
- [The docs index](README.md)
