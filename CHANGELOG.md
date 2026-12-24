# Changelog

## Unreleased

- Security: updated 10 web libraries with known problems. Most only help to build the app. The app looks and works the same (2026-12-24).

## 0.1.4

- Security: built with Go 1.27.5 and an updated network library (golang.org/x/net 0.64.0). Together they close 4 known problems that the app's code reaches: three could make it slow or use much memory, one matters only with an https proxy (2026-12-24).
- Security: updated the compression library (klauspost/compress) to v1.20.2, and settings text for AI programs is now built in a safer way (2026-12-24).
- Fix: folders keep their role, such as Trash or Sent, on servers that name the role only when asked (2026-12-24).
- Fix: a connection that the server drops now counts as a connection problem (2026-12-24).
- Fix: replies to a mail with an unusual Message-ID stay in the same conversation (2026-12-24).
- Fix: sender names written in more alphabets show correctly in contacts and the mail list (2026-12-24).
- The four mail fixes come from Godwit 1.46 to 1.48.

## 0.1.3

- Security: an AI program's send request now shows the mail exactly as it will be sent (2026-12-16).
- Privacy: requests to AI model services now go through the proxy set in Settings (2026-12-16).
- Fix: mail that arrived below the last sync point is now imported. The first sync after the update can take longer (2026-12-16).
- Fix: a failed attachment save keeps the file that was already there, and a mail that cannot be read is not saved as a rebuilt copy (2026-12-16).
- Fix: folders that swap names on the server now sync correctly (2026-12-16).
- Faster sync: the inbox shows new mail sooner, the mail watch stays open after the Mac wakes, and folders with no change are skipped (CONDSTORE). This updates the mail database once, so older versions cannot open it after the update (2026-12-16).
- These fixes come from Godwit 1.45 and 1.46.

## 0.1.2

- Security: updated the compression library (klauspost/compress) to v1.18.7, which fixes a high-severity out-of-bounds write in its s2 code (2026-12-04).
- Security: updated the cryptography library (cloudflare/circl) to v1.6.3, which fixes a low-severity error in one secp384r1 calculation (2026-12-04).

## 0.1.1

- No change to the app. This release tests that 0.1.0 updates itself (2026-12-04).
- The README tells how to download and install the app (2026-12-04).
- The repository has the brand logos and the design files (2026-12-04).

## 0.1.0

The first Phygital Mail release. Everything below was done after the fork from Godwit.

- The first sync is lighter: the inbox keeps the whole sync range (500 by default), other folders start with a fifth of it (at least 100), Junk and Archive with a tenth (at least 50). Older mail loads when you scroll, and mail already on this computer stays (2026-11-24).
- A new account syncs its Inbox first, then Sent and Drafts, then the other folders. Before, a server that lists Trash or Archive first made you wait for those before any inbox mail showed (2026-11-24).
- A new setup window in the brand's night and blue: a large "Bring your mail in" title in the brand's display face, four facts (encrypted by default, straight to your server, passwords in the system keychain, the AI you pick), and on the right one question, the six popular providers, and links to more providers, another mail server and import (2026-11-24).
- Every account page has one **Delete…** button under Export and delete. It asks what to delete: only this account, or everything. Everything signs out of every account, deletes all mail, passwords and keys from this computer, and restarts the app empty (2026-11-24).
- Export on an account page saves only that account's settings (2026-11-24).
- The side menu shows only the folder buttons your accounts have: no Junk button for an account without a Junk folder (2026-11-24).
- The account icon picker has 28 more logos: mail providers (Proton Mail, Zoho Mail, GMX, Microsoft 365, Google Workspace, HEY, mailbox.org, Posteo, WEB.DE, mail.com, Yandex Mail, PrivateMail, StartMail, Runbox, Mailfence, Infomaniak, Migadu), hosting mail (GoDaddy, Namecheap, IONOS, Hostinger, Titan, Rackspace) and self-hosted servers (Nextcloud, mailcow, Mail-in-a-Box, Stalwart, Zimbra). It hides 126, 163, Tencent Exmail and DingTalk (2026-11-24).
- The app updates itself from GitHub Releases. It installs only updates signed with our own key (2026-11-24).
- Cold start is about 20% faster: the engine opens your mail while the Mac's window system starts (2026-11-24).
- Security: only the app window can approve Assistant cards, MCP sends and plugin or MCP server grants. A program with the Local API full role can no longer do these (2026-11-24).
- Security: updated the Excel library (excelize) to v2.11.1, which fixes 10 known vulnerabilities reached through Excel attachments (2026-11-24).
- Added tests for the rail's folder buttons and for hiding one (2026-11-24).
- About now shows the AGPL-3.0 licence, with a line crediting Godwit (Apache-2.0) (2026-11-23).
- The Assistant page starts on first use, not at app start. In a test with 2,000 messages, memory fell from 523 to 285 MiB, helper processes from 8 to 3, and cold start from 502 to 416 ms (2026-11-23).
- The rail gets **Drafts**, **Junk** and **Trash** buttons. A new **Side menu** setting hides the optional buttons (2026-11-23).
- The **Labs** settings page is now called **Beta** (2026-11-23).
- Contacts moves into the new look: filters on top, a list, and the contact's card. A new filter, **Waiting on you**, shows contacts with unread mail (2026-11-23).
- Writing mail moves into the main window with a new layout: subject first, buttons at the top right (2026-11-23).
- The theme is chosen in **Settings › General › Appearance** only. The rail has no theme switch (2026-11-23).
- The message body sits on the window's glow, with no dark box behind it (2026-11-23).
- The logo is the **Mail** button. Date captions and the sync banner no longer show as dark blocks (2026-11-23).
- Added user docs: 29 pages in `docs/` (2026-11-23).
- Test runs leave the locked folder shut. A second profile can no longer open your real mail. Start time in the test went from 1256 to 544 ms because a run no longer mounts the real folder (2026-11-23).
- English is the default language. All 15 languages stay. Notes and tests moved from Chinese to English (2026-11-22).
- The server list knows Namecheap Private Email, for its own addresses and for custom domains (2026-11-22).
- Writing mail: links ask first, and mailbox search needs the Assistant (2026-11-22).
- Search happens inside the window. Results replace the list, and the popup is gone (2026-11-22).
- Compose, reply and forward open inside the main window. The separate compose window is gone (2026-11-22).
- Privacy: remote images and sender logos ask first. The logo certificate fetch reaches public addresses only (2026-11-22).
- New look called Aurora: an icon rail replaces the sidebar, one mail list, mail opens in place, dark by default (2026-11-22).
- First commit: the fork of Godwit as Phygital Mail (2026-11-21).

## Earlier history

Earlier history, including the tags v0.0.0 to v1.39.3 and the version in `mygo.config.ts`, is Godwit's. Those tags are not part of this branch's history, and this file does not describe them.
