---
status: proposed
---

# Protocol backends hand over changesets, and the local side stores them; the first new protocol is JMAP

A user's mailbox does not always speak IMAP (#583): an on-premises Exchange opens only EWS (#581), some corporate mailboxes open only POP3 (#416), and Stalwart, Fastmail and Cyrus support JMAP natively ([Discussion #481](https://github.com/Phygital-Brain/phygital-mail/discussions/481)). Today every function in `core/mailsync` takes an `*imapclient.Client`, speaks IMAP and writes SQLite at the same time. The server location and the cursor in the tables also have the shape of IMAP, so a second protocol has nowhere to plug in. The design process is recorded in #584 and its sub-issues.

We put the **protocol backend** (see GLOSSARY) at the level of the **changeset**: one sync round has the receive backend hand over protocol-neutral changes and one opaque cursor. How to pull increments (UID paging, `Email/changes`, `SyncFolderItems`, delta) is decided entirely by the backend. Storing, claiming, orphans, merging, and the order within one sync round all stay local. Protocol backends live in a separate package in this repo and do not depend on `core` or `store`. IMAP/SMTP is migrated behind this seam first, with behavior unchanged. The first new protocol is JMAP.

## The seam

- **One receive backend and one send backend per account.** The receive backend provides: one sync round, fetching content by server reference (the whole message, one part, or given header fields, with parts using opaque references given by the backend), running one write-back operation, an optional Watch, and the check when an account is added. The send backend only delivers, and declares whether the server saves a Sent copy by itself. If it does not, the receive backend does "save to Sent". The outbox, approval and "send at most once" ([0003](0003-no-extension-can-send.md), [0006](0006-send-at-most-once.md)) all stay in core.
- **A write-back operation returns one of four results**: done (with the new server location), done but location unknown, failed, unsupported. "Location unknown" is today's pending claim, and the local side claims it by Message-ID plus size ([0005](0005-local-first-identity-vs-location.md)). After a pull there is one more push. It pushes the operations that became ready during the pull: those waiting for a claim, a delayed archive waiting for another location to appear, and those newly queued in the middle of the round. When no operation is ready, we do not connect to the server.
- **Watch only sends a wake signal**, with which folder or range changed. Then a sync round that pulls only that place runs at once. There is only one path that writes to the database.
- **The backend owns the connection**: dialing, reconnecting, sessions and protocol logs are all the backend's job, and credentials come from a callback given by core. An auth failure is reported to core with a uniform error, and core refreshes the token or marks "needs re-authorization".
- **Types on the seam are protocol-neutral**: flags use a neutral form (system flags as fixed fields, custom keywords as strings) and are converted to the local `\Seen` spelling at the boundary, so the public API does not change. The MIME structure uses the backend package's own types, not `imap.BodyStructure`. Folder roles are recognized by the backend. The Gmail IMAP extension (`X-GM-EXT-1`) moves inside the IMAP backend, and in the changeset it shows as "one message has several locations and its identity is stable within the account".

## Data shape

The statement "server location = UIDVALIDITY + UID" in [0005](0005-local-first-identity-vs-location.md) and [0034](0034-message-and-its-locations.md) is revised by this ADR:

- **The server location** becomes one opaque column `server_ref`, with the constraint `UNIQUE(folder_id, server_ref)`. The IMAP backend encodes UIDVALIDITY and UID into this string. When UIDVALIDITY changes, the backend sends "folder reset", and the local side clears the server locations of this folder and claims them again. Local code no longer understands UIDVALIDITY.
- **The folder** gets one opaque `server_ref` column as the unique key: IMAP uses the name and other protocols use the folder id, so a rename changes only the name.
- **Identity**: `messages.gmail_msgid` becomes the generic `server_id`. The backend declares which class the account identity belongs to: stable within the account (Gmail IMAP, JMAP, Gmail API, Graph ImmutableId), location-only (ordinary IMAP, EWS), or inbox-only (POP3). Accounts with stable identity merge as in 0034. After JMAP merges messages the id changes, and that is treated as the old message disappearing and a new message arriving.
- **Cursors** are opaque strings, with one at account level and one at folder level, and the backend decides which one to use. Each page of changes and its cursor are written in the same transaction. `synced` and `filled_since` are the local sync progress and stay local.
- **In a changeset**, deletes can be written as increments ("this location is gone"), or the backend can give a full snapshot of a folder and the local side computes the difference. Each message that newly appears is marked by the backend as newly arrived or as backfill. Reminders, rules and `message.received` all follow this mark.
- **Inbox-only accounts** are an exception to 0034: when the mail is gone from the server, only `server_ref` is cleared, and the message is still kept.

## Protocol capabilities

**Protocol capabilities** (`Feature`, see GLOSSARY) are declared in two layers. What is fixed with the protocol is a static table, kept in the backend package. The part that depends on the server (UIDPLUS, MOVE, IDLE, `X-GM-EXT-1`) is written to the account after connecting to the server, and the time of recording is the same as how 0034 records `X-GM-EXT-1`. There are three levels: supported, supported with a note, not supported (with a reason).

Naming rule: a difference that changes the result for the user's data is split into different names, for example "copy" (produces an independent copy) and "add to folder" (one message gets one more location). A difference only in precision or matching method keeps the same name with a one-line note. The UI greys out actions that cannot be done and states the reason, and hides a feature only when the whole feature does not exist. The tool descriptions of the Assistant do not change with the account. A call returns "Not supported: reason", so neither approval nor "trusted read-only tools" breaks ([0004](0004-permission-gateway-taint.md)). A backend with no push declares its own polling interval: 1 minute for HTTP delta endpoints, and 5 minutes for POP3 and for IMAP without IDLE.

## Accounts and providers

The provider table changes from "two slots, IMAP and SMTP" to a set of backend entries. Each entry is "protocol + endpoint + login method", and one provider can have several. The account also changes to two generic slots, a receive backend and a send backend, and Outlook's Graph send (#577) becomes one protocol in the send slot. In the local API, the account fields `IMAPHost/Port/Security` and `SMTP*` are replaced directly by generic fields. This is a breaking change.

## JMAP

- **Why JMAP first**: it tests the seam the hardest (account-level cursor, one message in several mailboxes, push, the server saving to Sent by itself, a download host different from the API host). If a user has trouble, they can go back to IMAP at any time. EWS, POP3 and others get their own work after the seam is proven (EWS is below).
- **Implementation and maintenance**: implemented and maintained by the maintainers, with contributors of #481 helping with testing and review. JMAP ships first as an experimental feature, and the user must turn it on in settings before adding a JMAP account. If maintenance stops later, it falls back to experimental: adding new accounts stops, and existing accounts are asked to switch to IMAP.
- **Host and credentials**: we trust the host given by the session. HTTP redirects are followed only on the same host, except `/.well-known/jmap` when adding an account. The session host is shown when the account is added. The first version authenticates with Basic and Bearer. Sync traffic counts as account configuration, the same as IMAP, and does not go through outbound approval.
- **Scope of the first version**: a JMAP account both receives and sends through JMAP. Sending uses `EmailSubmission/set` with `onSuccessUpdateEmail`, and the server files the copy into Sent. When the session does not support `urn:ietf:params:jmap:submission` (for example, the API token has no send permission), only the send step in the check fails, and the account can only be added or kept as receive-only. An existing IMAP account cannot be switched to JMAP in place.
- **Client library**: we use `godwit-email/go-jmap`, a fork of `git.sr.ht/~rockorager/go-jmap`. The rules are the same as for the go-imap fork, and the in-memory JMAP server also lives in this fork.

## EWS

EWS is the second protocol on this seam, and its design process is recorded in #634 and its sub-issues. It targets only on-premises Exchange Server (2016 and later) and only does mail. Exchange Online has started blocking EWS, and users there keep using IMAP or Graph.

- **How it ships**: like JMAP, EWS ships first as an experimental feature (`ExperimentalEWS`). An EWS account both receives and sends through EWS. Sending uses `CreateItem` with `SendAndSaveCopy`, and the server saves to Sent by itself.
- **Identity and cursors**: identity is "location-only". The account-level cursor is the SyncState of `SyncFolderHierarchy`, and the folder-level cursor is the SyncState of `SyncFolderItems` for each folder. When a SyncState becomes invalid, the backend reports "folder reset".
- **Authentication**: only NTLMv2 and Basic. The email address and the login name are filled in separately.
- **Host and credentials**: credentials are sent only over HTTPS. When Autodiscover wants to jump to a host outside the registrable domain of the email address, the target host is first shown in the add-account UI, and credentials are sent only after the user confirms. JMAP does not need this step, because its session host comes from the address the user typed. For Autodiscover, a 302, an SRV record and `redirectUrl` can all take credentials to someone else's server. After the EWS URL is settled, the backend follows only redirects on the same host.
- **Server quirks**: there is no Go protocol library for EWS that we can fork, so the backend hand-writes a thin SOAP layer in `backend/ews`. Server quirks are fixed in this layer, and each one has a reproduction test. This is an exception to the rule "fix it in the protocol library fork". Problems in the NTLM library (Azure/go-ntlmssp) are still fixed in its fork.

## Microsoft Graph

The Microsoft Graph receive backend (`backend/graph`) lets newly added Outlook personal accounts skip IMAP and SMTP completely, and both receiving and sending go through the Graph REST API.

- **How it ships**: it ships first as an experimental feature (`ExperimentalGraph`), offered only when adding a new Outlook account. Existing IMAP accounts are not switched in place. The send slot of a Graph account is fixed to `graph`, and it delivers with `sendMail`, and the server saves the Sent copy by itself.
- **Permissions and existing accounts**: the OAuth scopes for Outlook add `Mail.ReadWrite`. Microsoft allows one token to map to only one resource. So the initial authorization code is still exchanged for an `outlook.office.com` token, and the Graph token for receiving and sending is exchanged separately from the account's refresh token. So an IMAP account added in an older version, which never granted `Mail.ReadWrite`, still asks only for `outlook.office.com` permission when refreshing its token, and keeps working. If a Graph account lacks the `Mail.ReadWrite` grant or its token is invalid, it goes straight to the existing "needs re-authorization" flow.
- **Identity, cursors and polling**: all requests carry `Prefer: IdType="ImmutableId"`, so the message id does not change after a move across folders, and identity is "stable within the account". The account-level cursor is the `deltaLink` of `/me/mailFolders/delta`, and the folder-level cursor is the `deltaLink` of `/me/mailFolders/{id}/messages/delta` for each folder. When a `deltaLink` becomes invalid (HTTP 410 or `syncStateNotFound`), it reports "folder reset". A desktop app cannot receive Graph webhook pushes, so `Watch` returns unsupported, and it polls every 1 minute.
- **Content and write-back**: the whole message is pulled as raw MIME through `/me/messages/{id}/$value`, and `backend/graph` parses the part structure itself. Read and flag use `PATCH` to update `isRead` and `flag`. Move uses `/move`. Delete moves to `deleteditems`, and permanent delete uses `/permanentDelete`. Custom keywords map to Outlook `categories` (declared in the capability table as "supported with a note"). Requests of the same account are sent one at a time, and on 429 or 503 they back off and retry by `Retry-After`.

## Gmail API

`backend/gmailapi` connects to the Gmail REST API v1 (`https://gmail.googleapis.com`). It is for Gmail users whose firewall blocks the IMAP/SMTP ports and who can only use HTTPS.

- **How it ships and login limits**: it ships first as an experimental feature (`ExperimentalGmailAPI`). The Gmail API accepts only OAuth (app-specific passwords are not supported), and it requires the Google Cloud project of the client to enable `gmail.googleapis.com` explicitly. The public client Mozilla registered for Thunderbird is used only for IMAP/POP3/SMTP XOAUTH2. So this backend is open only to newly added Gmail accounts that use a Google Cloud OAuth client the user created, and existing accounts cannot be switched in place. The existing `https://mail.google.com/` scope already covers the permissions of all endpoints.
- **Receiving, folders and identity**: Gmail labels map to folders (`server_ref` is the label ID). `UNREAD` is split into the `Seen` flag. `STARRED` maps both to a folder with the `flagged` role and to the `Flagged` flag. `IMPORTANT` is an ordinary folder, and `CHAT` and `CATEGORY_*` are ignored. A synthetic `[Gmail]/All Mail` (`RoleAll`) is added to hold all mail that is not spam, not trash and not a draft, matching the multi-location and archive semantics of Gmail IMAP ([0034](0034-message-and-its-locations.md)). Message identity takes the immutable `message.id` (`IdentityStable`).
- **Sync, push and sending**: the first sync calls `messages.list` by window. Increments call `history.list?startHistoryId=`, with `historyId` as the account-level cursor. When the `historyId` expires (HTTP 404), it sends a `FolderSnapshot` per folder for a full check and does not reset the identity of existing messages. Gmail API push depends on Cloud Pub/Sub, which a desktop app cannot receive directly, so `Watch` returns `ErrUnsupported` and the polling interval is 1 minute. The send slot calls `users.messages.send` (`SavesSent() == true`).
- **Host, egress and rate limits**: the Bearer token is sent only to the API host set in the account, and only same-host HTTPS redirects are followed. Sync traffic counts as account configuration and does not go through outbound approval. On HTTP 429 or 403 `rateLimitExceeded`, as with EWS, requests go one at a time per account and back off and retry.
- **Implementation and tests**: it is built directly on the standard library `net/http` and local MIME parsing, with no Google API SDK. The in-memory fake server `backend/gmailapi/gmailapitest` covers contract tests and `coretest` end-to-end tests.

## Considered Options

- **Put the seam at the level of IMAP verbs** (ListFolders, FetchByUID, StoreFlags) and let other protocols imitate IMAP: the smallest change. But the account-level cursor of JMAP and Gmail, and the SyncState of EWS, would all be forced into the shape of a UID. Himalaya, aerc and Thunderbird all did not take this road.
- **Backends write to the database directly**: the most freedom for each protocol. But it breaks "do not depend on store", and the logic for storing, claiming and merging would have to be written once in each backend.
- **Keep the integer column for the server location and add a text column**: the least migration. But every place in local code would have to handle both shapes at once.
- **Copy the four capability levels of Himalaya** (`Full / Partial / Server / None`): command line users can just read the notes. But the local storage, the UI and the Assistant of Phygital Mail must all branch on structured information, and the note text in `Partial` cannot be used to branch.
- **Report "not supported" only at run time** (what aerc does): the UI can only let the user click first and then roll back after the failure.
- **Make the JMAP backend a native plugin** ([0015](0015-native-plugins-trusted-subprocess.md)): protocol backend calls are very frequent, changes must be committed by page, and a long push connection must be kept. Moving all of this onto the JSON ABI of a subprocess costs too much.

## Consequences

- `mailsync` must first separate "what the server said" from "how the local side stores it". The storing part (locations, claiming, orphans, merging) becomes protocol-neutral code and stays in `mailsync`.
- At migration, existing data is encoded into the new columns by the same rules: `server_ref` is built from UIDVALIDITY and UID, `server_id` takes `gmail_msgid`, the `server_ref` of a folder takes the name, and the IMAP folder cursor is built from `uidvalidity/last_uid`. The behavior the user sees does not change.
- Tests: one set of backend contract tests that runs on IMAP (testmail) and JMAP (the in-memory server) at the same time. Existing coretest tests do not change by one line and serve as the regression net.
- By "IMAP server quirks" in AGENTS.md, server quirks are still fixed in the go-imap or go-jmap fork, and not in the protocol backend.
