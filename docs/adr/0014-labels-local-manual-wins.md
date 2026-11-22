# Labels are stored locally only, and manual always wins

Mail labels exist only locally and are not synced to the server. Each label has a `slug` that does not change after creation, which keeps an identity ready for syncing as IMAP keywords later. Preset labels use English slugs (such as `otp`). Labels created by the user get `u` plus the id. The names and descriptions of preset labels are written in the UI language at the first start. They do not change with later language switches, because they are already the user's data.

Labeling by fixed rules is amended by [0030](0030-mail-rules.md). Rules created by the user can add labels. This is recorded as a separate source, and manual still wins.

Local-only storage is amended by [0035](0035-labels-as-imap-keywords.md). An account can turn on sync, so that labels and IMAP keywords on the server follow each other. The default is still local only.

Manual actions always win over the model. A label the user added by hand is never removed by the classifier. A label the user removed by hand (recorded as `source=manual, active=0`) is never added back, including in rescans. When a mail already has a manual record for a label, the classifier does not ask that question at all.

## Considered Options

We do not label by fixed rules such as sender, we do not rescan automatically after labels change, and we do not classify sent mail, drafts or spam.
