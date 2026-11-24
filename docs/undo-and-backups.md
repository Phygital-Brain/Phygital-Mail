# Undo and backups

This page is for anyone who wants to know what they can take back, and how to keep a copy of their mail data.

Contents: [What you can undo](#what-you-can-undo), [What cannot be undone](#what-cannot-be-undone), [Back up the locked folder](#back-up-the-locked-folder), [Restore a backup](#restore-a-backup)

## What you can undo

- **Send.** A sent message waits in the **Outbox** for 10 seconds. Press **Undo** (shown after **Moved to the outbox**) and it comes back as a draft. After the wait, the app says **Sending has started and can no longer be undone.**
- **Permanent delete.** Deleting for good waits 10 seconds before the app tells the server. **Deletion undone** confirms it. After that it cannot be undone.
- **Rule actions.** In a rule's history, local actions such as moving to Trash show **Undo**. Forwards and exports have already happened and can only be viewed. Forwards made by a rule go to the Outbox first and can be undone for 10 seconds.
- **Trash.** Deleted mail moves to Trash first. You can move it back until the Trash is emptied or purged.
- **Assistant draft edits.** The compose page has an **Undo** for them. How far back it goes was not tested.

## What cannot be undone

- **Empty Trash** and **Empty Spam**: permanent. The dialog says so.
- **Purge deleted mail**: mail older than the setting is deleted for good.
- **A message after sending has started.**
- **Forwards and exports** done by a rule.
- **Data a model or plugin already received.** See [Privacy](privacy.md).
- **Deleting an account's archive**: it deletes the mail and imported files for good.

For a mail account on IMAP, the server holds your mail, so removing local data does not delete it. For POP3 (experimental, off by default), mail stays on the server, but deleting, archiving, read and starred apply only on this computer. POP3 mail may exist only locally if the server removes it. This was not tested.

## Back up the locked folder

The mail server is the real backup for IMAP accounts. Back up the local data too if you want your drafts, settings, rules and local-only mail.

1. Quit Phygital Mail. Check that the engine is stopped too (closing the window can leave it running in the background).
2. In Finder, choose **Go**, **Go to Folder** and enter `~/Library/Application Support/Phygital Mail`.
3. Copy `Mail.sparsebundle` to your backup drive.
4. Keep the Keychain key. Open Keychain Access and keep the item with service `phygital-mail-vault`, for example by exporting it to a safe place.

> [!IMPORTANT]
> The copy cannot be opened without the key. Copy the image only while the app is quit. Mail account passwords are in the Keychain, service `phygital-mail`, and are not inside the image.

Time Machine copies the file when the app is quit.

## Restore a backup

1. Quit Phygital Mail.
2. Put the copy of `Mail.sparsebundle` in `~/Library/Application Support/Phygital Mail`.
3. Make sure the `phygital-mail-vault` Keychain item is the key from the same time as the copy.
4. Open the app. If the key does not match, the app says the folder exists but its key is not in the Keychain, and it will not open it.

On a new Mac, the key must come along. A new Keychain with no key cannot open the old image. Restoring on a new Mac was not tested.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: restoring a backup on a new Mac, how far back the Assistant draft **Undo** goes, and a real Time Machine backup.

## What next

- [Where your data lives](where-your-data-lives.md)
- [Safety](safety.md)
- [Accounts](accounts.md)
- [The docs index](README.md)
