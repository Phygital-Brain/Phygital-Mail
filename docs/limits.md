# Limits

This page is for anyone who wants to know what Phygital Mail does not do, and why. It covers the confirmed limits on platform, mail, accounts, sending, AI and sizes. Every item comes from the code or a design note (ADR) in the project.

## Contents

- [Platform](#platform)
- [Mail and attachments](#mail-and-attachments)
- [Accounts and protocols](#accounts-and-protocols)
- [Sending](#sending)
- [Connected AI apps and plugins](#connected-ai-apps-and-plugins)
- [Privacy masking](#privacy-masking)
- [Counts and sizes](#counts-and-sizes)
- [Not built yet](#not-built-yet)
- [What we tested](#what-we-tested)

## Platform

- **The locked folder works only on macOS.** It is an encrypted disk image made with the macOS tool `hdiutil`. On other systems the app uses the data folder as it is, with no disk encryption from the app.
- **The locked folder has a 200 GB ceiling.** The image only takes the space your files use, but it cannot grow past 200 GB.
- **Apple Intelligence and system translation are macOS features.** The code for them exists only for macOS.
- **The app was tested on macOS 27.2 on an Apple M2 Max, with fake mail servers only.** No real mailbox was tested. See [What we tested](#what-we-tested).

## Mail and attachments

- **Attachments and messages over 25 MB are refused.** The app shows "The attachment exceeds the size limit." The outbox shows "The message is too large" if a server refuses a big message.
- **The attachment cache holds up to 2 GB.** When it is full, the oldest files are removed. They download again when you open them.
- **Remote images are off until you allow them.** The default is **Ask each time**. Mail in Junk never loads images by itself.
- **Unsubscribe sends one request, and only for mail that declares one-click unsubscribe.** The app does not follow redirects. Other methods open a web page or make a draft for you to send.
- **Reply status in views looks back 30 days.** "Waiting for a reply" can be set up to 29 days.
- **Condition groups in rules and views go one level deep.** You cannot put a group inside a group.

## Accounts and protocols

- **Contacts are read only.** The app reads CardDAV address books and builds contacts from your mail. You cannot create or edit a contact.
- **A Local archive cannot sync or send.** It holds mail imported from `.eml` files. Deleting mail there is permanent. The app cannot add mail back to a server. It does not read mbox or Maildir files.
- **POP3 accounts are experimental (switch in **Settings › Beta**), and deleting or archiving applies only on this computer.** Mail stays on the server.
- **Exchange (EWS) works only with on-premises Exchange 2016 and later, and it is experimental.** For other cases the app suggests DavMail.
- **Gmail API works only with your own Google Cloud OAuth client, and it is experimental.** App passwords and Thunderbird's public client do not work with it.
- **JMAP and Microsoft Graph accounts are experimental.** You turn them on in **Beta**.
- **Purging junk and trash needs UIDPLUS on the server.** Without it the app purges nothing and says so.
- **Labels stay on this computer by default.** They reach the server only when you turn on **Sync labels as IMAP keywords**, and the server must allow custom keywords.
- **There is no sync between your own devices.** The design exists (ADR 0039) but has no code.

## Sending

- **A receive only account cannot send.** It becomes a sender again after the sending check passes.
- **Undo send lasts 10 seconds.** After that, sending has started and cannot be undone.
- **Send later runs only while the app is running.** A scheduled mail waits for the background process.
- **No plugin can send mail.** The Assistant only writes drafts. Plugins can read and change mail, but not send.

## Connected AI apps and plugins

- **The Local API is off by default.** Connected AI apps cannot reach the app until you turn on **Allow external apps and scripts**. It blocks other users of your Mac. Programs you run as yourself can still reach it (ADR 0002). Even with full access, a program cannot answer approval cards, approve an MCP send, or grant a plugin or MCP server: only the app window can.
- **The MCP server has 16 tools.** It can read mail and write drafts. It cannot delete mail, move mail or change settings. `send_draft` works only under **Send through MCP**, and the default there is **Confirm each time**.
- **At most 5 MCP send requests can wait for your answer.** A request goes stale after 10 minutes.
- **A script plugin can use only the permissions you approve.** A native plugin has all the permissions of the app and the app cannot restrict it. The app disables a plugin after 3 failed calls in a row.
- **A skill is a prompt.** It cannot run programs.

## Privacy masking

- **Masking covers model services and translation plugins.** It does not cover `phygital-mail mcp`, the Local API, or models that a plugin calls by itself.
- **Apple Intelligence and system translation are not masked.** They run on this device.
- **The recognition model reads Chinese and English only, and not text in images.** It makes mistakes. The allowlist can fix them.
- **Names are not masked by default.** A display name is often a brand.

## Counts and sizes

| Item | Limit |
|---|---|
| Label name | 32 characters |
| Label description | 500 characters |
| Signature name | 64 characters |
| Signature images | 4 per signature, each PNG, JPEG, GIF or WebP up to 512 KB |
| Account icon | PNG, JPEG, GIF, WebP or SVG, up to 5 MB |
| Assistant Instructions | 2,000 characters per account |
| Rule name | 100 characters |
| Rule conditions | 20 per rule |
| Rule actions | 20 per rule |
| Condition value | 500 characters |
| Messages kept in sight | 2 to 100 |
| Decision threshold | 50% to 95% |
| Custom masking patterns | 32 |
| Masking allowlist | 200 values |
| Proxy bypass entries | 200 |
| Trusted senders | 1,000 |
| Blocked senders | 1,000 |
| Remote image retention | 0 (until the cache is full) to 365 days |
| Masking log | 30 days |

## Not built yet

- **Syncing accounts and settings between devices.** Design only (ADR 0039).
- **Separate Local API tokens per role, and stricter Keychain access for the disk key.** See [Roadmap](roadmap.md).

## What we tested

- macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, 2026-11-24, with fake mail servers only.
- The limits come from the code and the design notes (ADR), checked on macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, 2026-11-24, with fake mail servers only.
- **Not tested: real mailboxes**, and systems other than macOS 27.2 on Apple silicon.

## What next

- [Roadmap](roadmap.md)
- [Safety](safety.md)
- [Threat model](threat-model.md)
- [The docs index](README.md)
