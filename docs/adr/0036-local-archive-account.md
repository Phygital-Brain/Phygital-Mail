---
status: proposed
---

# Local .eml import into a "Local archive" account, the original file is the mail itself

Some users have limited mailbox space. They download mail as .eml files and delete the copy on the server (#509). These old mails are no longer on the server, and sync cannot bring them back. The users want to view and search them offline in Phygital Mail, without uploading them.

Imported mail goes into a new kind of account: **Local archive**. It has no IMAP or SMTP, does not sync, and cannot send mail. The user picks a batch of .eml files or a folder. Phygital Mail copies each file under `archive/` in the data directory, and this copy is the original of the mail. `GetRawMessage` reads it and attachments are parsed from it. They do not enter the attachment cache and are not subject to cache eviction. Headers, body and full-text index are parsed with `core/mail` as usual and written to `messages`, `message_locations` and `messages_fts`. So lists, threads, search, labels and contact grouping need no separate code for it.

- **It does not count as new mail.** Import does not write `message.received` and does not trigger rules ([0030](0030-mail-rules.md)), plugins or AI classification. If thousands of old mails were treated as new, a rule with an outbound action would send the old mails out. If the user wants to run rules on them, they use the existing "run once on existing matching mail" in 0030. Outbound and AI actions still do not run on old mail.
- **Locations are local only.** Mail in a local archive has only a location and no server location. Its folders are local folders the user creates in this account, and they match no server. So the meaning "uid empty = not pushed yet" in 0005 applies only to accounts with a server. Sync, the operation queue and purge do not handle local archive accounts.
- **Delete is a real delete.** This revises "Service provides no hard delete" in [0005](0005-local-first-identity-vs-location.md). In a local archive no server keeps a copy for the user. Delete goes to the Trash first, and emptying the Trash also deletes the original under `archive/`. Other accounts are unchanged.
- **Repeat imports are skipped.** Within one account, duplicates are detected by the SHA-256 of the original. Importing the same file twice counts as one mail. Message-ID does not decide identity (same as [0034](0034-message-and-its-locations.md)). Two mails with the same Message-ID and different content count as two mails.
- **No egress.** Import only reads local files the user picked and only writes the local data directory. It connects to no host. Import is started by the user in the UI, and the new Service method goes into `full`, not `audit`. The Assistant, plugins and `phygital-mail mcp` do not offer import.

## Considered Options

- **Import into a folder of an existing IMAP account**: it saves one kind of account. But mail with no server location would be treated by sync and the operation queue as a move waiting to be pushed. It would end up either APPENDed to the server (which is what the user does not want) or marked as a conflict. Attachments are downloaded from the server on demand, and they could not be fetched either.
- **Store only the parsed result and keep no original file**: it saves space. But exporting .eml (the `eml` action in 0030), forwarding with the original attachments, and re-parsing after a parser improvement all need the original. The attachment cache can be evicted, so it cannot hold originals.
- **APPEND to the server after import**: this is a different need (mail migration). It can be built later if someone asks, and it does not conflict with the local archive.
- **mbox, Maildir**: nobody asked, so not now. Later they can be split into several .eml files and use the same import path.

## Consequences

- Everywhere the account model assumes a server (connection check, sync scheduling, purge policy, sender identity, unsubscribe, MCP send) must skip local archive accounts.
- Mail in a local archive cannot be replied to or forwarded with its own identity. The draft uses the default account that has SMTP, and the user can change it in the compose window.
- A local archive has no address of the user (only a placeholder address). Grouping by subject would treat the user's inbox address as a shared participant. So its mail is grouped into threads only by References, In-Reply-To and Message-ID, with no subject fallback.
- Backup of the data directory and the usage count must include `archive/`. Deleting a whole local archive account deletes all the originals in it, and the UI must say so clearly.
