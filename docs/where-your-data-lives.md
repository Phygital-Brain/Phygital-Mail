# Where your data lives

This page is for anyone who wants to find, back up or remove the files Phygital Mail makes.

![A blue panel reads AES 256 and a lock, with the line: your mail, locked in an encrypted disk on Mac, and a beige panel that says the key is in the Keychain and the disk is closed when you quit.](images/encryption.png)

Contents: [Inside the locked folder](#inside-the-locked-folder), [Outside the locked folder](#outside-the-locked-folder), [Keychain items](#keychain-items), [Caches and logs](#caches-and-logs), [External folder](#external-folder), [Delete all your data or remove the app](#delete-all-your-data-or-remove-the-app)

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

## Delete all your data or remove the app

Dragging the app to the Trash does not delete your mail or passwords: macOS does not tell an app it is being removed. So delete your data first, from inside the app.

1. Open **Settings**, click any account, and click **Delete…** under **Export and delete**.
2. Choose **Everything: all accounts and settings**, then click **Delete Everything**. The app signs out of every account and deletes its passwords and keys from the Keychain. Then it restarts, deletes the locked folder, its key and its caches, and opens empty, like a first install.
3. To remove the app as well, quit it and drag `Phygital Mail.app` to the Trash.

Mail on your mail server stays. Mail waiting in the Outbox and local archives are lost for good. An update never deletes anything: it keeps your accounts and mail.

Two things stay, because other programs own them: an AI app you connected keeps its Phygital Mail entry (remove it in that app, or turn it off in **Settings › AI apps** first), and `~/.phygital-mail/external` belongs to the agent gateway that wrote it.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: the contents of the cache and log folders, and where the app framework puts `window-state.json` and `updater.json` on a real Mac.

## What next

- [Privacy](privacy.md)
- [Undo and backups](undo-and-backups.md)
- [Safety](safety.md)
- [The docs index](README.md)
