# Where your data lives

This page is for anyone who wants to find, back up or remove the files Phygital Mail makes.

![A blue panel reads AES 256 and a lock, with the line: your mail, locked in an encrypted disk on Mac, and a beige panel that says the key is in the Keychain and the disk is closed when you quit.](images/encryption.png)

Contents: [Inside the locked folder](#inside-the-locked-folder), [Outside the locked folder](#outside-the-locked-folder), [Keychain items](#keychain-items), [Caches and logs](#caches-and-logs), [External folder](#external-folder)

## Summary

| What | Where | Locked? |
| --- | --- | --- |
| The encrypted image | `~/Library/Application Support/Phygital Mail/Mail.sparsebundle` | It is the lock |
| Opened data folder | `~/Library/Application Support/Phygital Mail/Mail` | Open while the app runs |
| Mail database, cache, outbox, drafts | Inside the data folder | Yes |
| Tokens and socket | Inside the data folder | Yes |
| Window position, update choices | `~/Library/Application Support/Phygital Mail/window-state.json` and `updater.json` | No, beside the image |
| Disk key and passwords | macOS Keychain | Keychain |
| Caches and logs | `~/Library/Caches`, `~/Library/Logs` | No |
| External gateway files | `~/.phygital-mail/external` | No |

## Inside the locked folder

The disk image opens at `~/Library/Application Support/Phygital Mail/Mail` while the app runs. The image has a size ceiling of 200 GB, but it only takes the space its files use. Inside:

- `mail.db`: the SQLite database with messages, accounts and settings.
- `cache`: downloaded mail files, the image cache and recognition model files.
- `drafts` and `outbox`: drafts, and mail waiting to send.
- `api-token`, `ui-token`, `mail.sock`: how the window and other programs talk to the engine. See [Privacy](privacy.md).

When the app is shut, the folder `Mail` is empty.

## Outside the locked folder

The folder `~/Library/Application Support/Phygital Mail` holds the image itself. The app framework also keeps `window-state.json` (window size and place) and `updater.json` (update choices) in its user data folder, which is this folder on a Mac. This comes from the framework's code. It was not checked on a real Mac.

## Keychain items

- Service `phygital-mail-vault`: the random key that opens the locked folder.
- Service `phygital-mail`: mail account passwords. The setting text also says that MCP server environment variables and headers are kept in the system keychain.

Without the first item the folder cannot be opened. See [Undo and backups](undo-and-backups.md).

## Caches and logs

The framework chooses `~/Library/Caches/Phygital Mail` for caches and `~/Library/Logs/Phygital Mail` for logs. Another place, `io.phygital.mail`, can hold system data for the app. Look in `~/Library/Caches` and `~/Library/Logs` for folders with either name. Which files the app puts there was not checked.

The app's own recent log is in memory only.

## External folder

`~/.phygital-mail/external` is where an agent gateway writes files that Phygital Mail mirrors. Only the default data folder reads it. See `externalDir` in `cmd/phygital-mail/datadir.go`. It sits outside the locked folder.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: the contents of the cache and log folders, and where the app framework puts `window-state.json` and `updater.json` on a real Mac.

## What next

- [Privacy](privacy.md)
- [Undo and backups](undo-and-backups.md)
- [Safety](safety.md)
- [The docs index](README.md)
