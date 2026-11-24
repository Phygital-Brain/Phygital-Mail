# Threat model

This page is for people who want a clear list of what Phygital Mail defends against and what it does not.

## Not audited yet

> [!IMPORTANT]
> Phygital Mail has no outside security audit. It has had one code review, on 2026-11-23, and that review has open findings. No outside party has certified these safety claims.

The review ran on fake mail servers. No real mailbox was used. It did not finish. These parts were not reviewed: the gateway rules for writing mail, the confirm path of the MCP send, `mailto:` unsubscribe, the CSS cleaner, and the content rules of the reader frame. The library flaw scan `govulncheck` was blocked then. It ran later, on 2026-11-24, and found no known vulnerabilities. The `bun audit` scan has no result yet.

## What it protects

- **Your mail at rest, when the Mac is off.** The locked folder is an AES-256 encrypted disk image. A test on the real folder showed the plain folder under it stays empty: no mail was written unencrypted.
- **Your passwords.** They sit in the Keychain, not in the database.
- **Your privacy while reading.** Tracking pixels are always blocked. Remote images ask first by default.
- **Data leaving through the Assistant.** An action that sends data out needs an approval that names the recipients or hosts.
- **Fetches to local addresses.** Image, logo and plugin fetches refuse local and private addresses, also after redirects.
- **Plugin downloads.** They are signed and checked.
- **Forged senders.** Display-name spoofing and failed authentication show warnings.
- **Sending by AI apps.** MCP sending is behind **Send through MCP**, set to **Confirm each time** by default.
- **Secure connections.** The review found no switch that turns off certificate checks (`InsecureSkipVerify`) and no secrets in the code.

## What it cannot protect

- **Programs running as you.** They can read the Keychain key and the Local API token files, so the locked folder gives little against them.
- **Malware on the Mac.** It sees what you see.
- **Full-access programs.** One with the Local API token can send mail and change settings. It cannot answer approval cards, approve an MCP send, or grant a plugin or MCP server: only the app window can. But a program running as you can read `ui-token` in the data folder and connect as the window.
- **Native plugins.** They have all of the app's permissions.
- **A mail provider that reads your mail.** The app does not change what the server holds.
- **A model service you pick.** Text you send it is theirs to handle. Masking lowers that risk and does not remove it.

## Open findings from the review

Medium:

1. The MCP helper and your own programs share one token. The program names its own role, so one with the token can ask for full access: send mail, change settings, add MCP servers. A separate token per role would fix it.
2. Approvals now work only from the app window. A full-access program is refused. This leaves one gap: a program running as you can read `ui-token` and connect as the window.
3. The locked folder key can be read by any program running as you without a prompt. The fix is to store it with an access list for the app only.

Low:

4. The app trusts any disk mounted at the data folder path and does not check it is the right one.
5. The Local API socket gets its permissions a moment after it opens. The default folder is closed to others, which covers it.
6. A speed-test tool's log keeps its token in a file whose permissions are not checked if the file already exists.
7. Image fetch connects directly to addresses in 198.18.0.0/15 when no proxy is set.
8. Google sign-in uses another app's public client ID. It does not leak anything, but it is not Phygital Mail's own.

Two other problems were fixed in the review: a second profile could open your real locked folder, and a program started with the folder path while the disk was shut could have written the database unencrypted into the empty folder.

## What we tested

The review of 2026-11-23 and the `govulncheck` run of 2026-11-24 used macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, and fake mail servers only. Finding 2 changed after the approvals rule moved to the app window.

We did not test a real mailbox, an outside audit, `bun audit`, or the review parts listed under "Not audited yet".

## What next

- [Safety](safety.md)
- [Privacy](privacy.md)
- [Limits](limits.md)
- [The docs index](README.md)
