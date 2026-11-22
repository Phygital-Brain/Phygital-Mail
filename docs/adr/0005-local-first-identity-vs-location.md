# Local first: a mail's identity and its location are separate

All changes are first written to SQLite and the operation queue. The UI responds at once, and the sync module pushes to the server in the background. Service does not expose the IMAP UID (when UIDVALIDITY changes, all UIDs become invalid). It exposes only a local ID that does not change during the whole life of the mail.

Each mail records two locations. The **expected location** is the folder the user sees, and local changes take effect at once. The **server location** is the last confirmed folder + UIDVALIDITY + UID. A fetch deduplicates by server location, so a move that is not yet pushed does not cause a mail in the source folder to be imported again.

The location part is amended by [0034](0034-message-and-its-locations.md). One mail can have several locations, and each location has its own expected location and server location. On Gmail, the same `X-GM-MSGID` is one mail. Plain IMAP still has one location.

The shape of the server location is amended by [0037](0037-protocol-backends.md). It is no longer UIDVALIDITY + UID. It is an opaque reference from the protocol backend. A UIDVALIDITY change is reported by the IMAP backend as "folder reset".

## Consequences

- After a move, if the server returns COPYUID, the server location is updated directly. If it does not, the mail enters "pending claim". At the next fetch of the target folder, a mail is matched back only if its Message-ID is not empty and it is the unique match together with the size. If the match is ambiguous, the mail is marked as a conflict and imported as a new mail.
- Each operation in the queue records the "folder + UIDVALIDITY + UID" it targets. Before a push, UIDVALIDITY is checked. An operation that does not match is marked as a conflict and is not replayed. Operations on the same mail run in order.
- `Delete` only moves the mail to the trash. Service has no hard delete.
