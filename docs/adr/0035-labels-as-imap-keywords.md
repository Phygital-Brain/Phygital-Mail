---
status: proposed
---

# Labels can sync to IMAP keywords per account

Other clients, scripts and mail-sorting agents mark mail with IMAP keywords, and Phygital Mail could not see them. Labels in Phygital Mail were also local only, so those tools could not see them. Now each account has a switch, "Sync labels as IMAP keywords", off by default. When it is on, the labels of that account and the keywords on the server follow each other.

This ADR revises [0014](0014-labels-local-manual-wins.md). Labels still stay local by default, and accounts with the switch on are the exception. Manual wins is unchanged.

- **A keyword is a slug.** A keyword that is not a system flag (`\Seen`), does not start with `$`, and is not a spam flag becomes the slug of a label after lowercasing. If no label has this slug, one is created. If the name is taken, " (imap)" is added. If that name is also taken, no label is created. Imported records have the source `imap`.
- **Server to local.** Import runs after each sync round and right when the switch is turned on. When a keyword is removed, the label with source `imap` is removed too. Labels set manually, by rules or by the model are not changed by import. When a new mail gets a label from a keyword, label rules run as if the model had set it.
- **Local to server.** When the user sets or removes a label manually, the keyword is pushed through the existing flag operation queue. When a label is deleted, its keyword is first removed from the server. Otherwise the next sync would create the label again. A failed push is only logged, and the label still takes effect.
- **Labels the user creates are not synced.** Their slug is `u` plus the local id, which points to a different label on each device, so another device would misread it as a keyword. To sync them, a slug that is stable across devices is needed first.
- **Turning it off only stops sync.** Labels already imported and keywords already on the server are kept.

## Considered Options

- **A global switch**: whether a server supports custom keywords, and whether to share them with other tools, differs by account.
- **On by default**: it would change the behavior for existing users and write categories that were local only to the server.
- **Detect automatically from whether `PERMANENTFLAGS` contains `\*`**: sync uses only a read-only SELECT, which does not give the writable `PERMANENTFLAGS`. On a server that does not support it, the pushed keyword does not stay, the label stays local, and the impact is limited.

## Consequences

- For an account with the switch on, labeling by hand writes to the user's own IMAP server without a new approval. This is the same path as read and star sync and involves no new host. The switch can be changed only in the settings UI and in the user's own program (`UpdateAccount`, `full`). The Assistant, plugins and `phygital-mail mcp` cannot change it.
- Each sync round reads the flagged mail in the account once. When there is a lot of mail, this should change to handle only mail whose flags changed in this round.
