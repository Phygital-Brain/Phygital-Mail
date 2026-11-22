---
status: proposed
---

# Cross-device sync: ciphertext lives in the user's own storage, the sync key stays on the user's devices

When the user changes device, they must re-add accounts one by one today (item 3 of #652). Account export and import (#739, #740) carry no credentials, so each account must be authorized again. Users want it to be automatic, like in the Apple ecosystem. Phygital Mail runs no service and has no account system. So this data can only live in storage the user already has, and the key must not be given to that storage.

We settle on **cross-device sync** (see GLOSSARY): accounts, settings and credentials are encrypted record by record with a **sync key**, and only the ciphertext goes to the carrier the user picks. The sync key exists only on the user's own devices. This ADR is only a design and has no implementation.

## Decision

- **What is synced**: accounts (protocol backend and server, login name, sender name, signature, sync range), settings, and credentials (passwords, OAuth tokens). Mail is not included, because it lives on the mail server. Local archives are not synced. Whether rules, labels and views join is decided separately.
- **The user picks one carrier**, and only one is used at a time:
  - **iCloud** (CloudKit private database): only for users whose devices are all Apple devices.
  - **WebDAV or S3**: the user's own. Users with Windows or Linux devices connect all devices (Mac included) to the same one.
- **One ciphertext format, two carriers.** Records are encrypted before they leave the device, and the carrier sees only ciphertext.
- **How the sync key reaches a new device**:
  - iCloud: the sync key is a syncable item in iCloud Keychain. A new device that signs in to the same Apple account has it, and the user does nothing.
  - WebDAV/S3: **device pairing**. The old device shows a QR code or a one-time code, and the new device scans it or types it once. The first time cross-device sync is turned on, the user gets a **recovery code**. It is used to recover when all devices are lost. If the recovery code is also lost, the only way is to add the accounts again.
- **Conflicts**: per record, the later write wins.
- **Access credentials of the carrier** (address, account and key for WebDAV/S3) are stored on each device in the local keychain. They are not synced, and a new device needs them filled in once.
- **Where credentials land**: mailbox credentials that are synced in are written into the local keychain, and after that they are read from the local machine as today, not fetched from the carrier each time.
- **Run by the backend process** ([0038](0038-backend-process-owns-the-engine.md)), so sync works when the UI is not open.
- **Off by default**. Until now credentials never left the machine, and this ADR changes that. When it is turned on: WebDAV/S3 needs a one-time approval that names the target host, and leaves an audit row, because later uploads happen with no user present. iCloud needs one clear consent.

## Considered Options

- **Use only the encrypted fields of CloudKit**: the cheapest to build. But it is end-to-end encrypted only when the user has turned on "Advanced Data Protection". For users who have not, Apple holds the key. A sync key in iCloud Keychain is always end-to-end for all users.
- **Store mailbox credentials directly as syncable keychain items**: also end-to-end and fully automatic. But all credential reads and writes would have to move to the system keychain API, and it solves only the Apple side. WebDAV/S3 would need another scheme.
- **A key derived from a passphrase**: the simplest to build, and it can recover without an old device. But every new device needs the passphrase, which is exactly what we want to avoid. The storage owner can also guess the passphrase offline.
- **Keep the sync key together with the data**: a new device only fills in the access credentials, fully automatic. But the storage owner, or anyone who gets the access credentials, can read the passwords and tokens of all mailboxes.
- **A fixed carrier per platform** (CloudKit for Apple, WebDAV/S3 for others): a user with both a Mac and a Windows computer would never get the two devices in sync.
- **The Mac writes to both as a bridge**: the same data has two carriers, and conflicts and ordering need one more layer of handling.
- **Windows and Linux read the same container through CloudKit Web Services**: it needs a web login, and one login lasts at most two weeks. Web access is off by default for accounts with Advanced Data Protection, and some developers report it is still refused after turning it on again.
- **A folder in the user's cloud drive** (iCloud Drive, OneDrive and the like): no network call and not counted as egress. But folder-level sync has no conditional write, so conflicts can only be guessed from timestamps.
- **A service run by Phygital Mail**: one scheme for all three platforms, and it can push. But it means running servers and an account system, and holding the user's mailbox credentials for them.
- **Sync only the configuration, and authorize credentials again on each device**: the safest. It is just the experience that account export and import already give, and it does not answer "changing device should be automatic".

## Consequences

- **The macOS build has to change**: iCloud Keychain and CloudKit both require the app to embed a provisioning profile with the matching entitlements. The sync key must be read and written with the system keychain API. The `security` command line tool we use today to read and write credentials cannot write syncable items. We still do not use cgo ([0001](0001-pure-go-no-cgo.md)). Only the sync key changes API, and mailbox credential reads and writes stay as they are.
- **Keychain access is decided by the main executable of the process.** The backend process can read the sync key only if it is inside the `Phygital Mail.app` bundle (0038). If the backend is a second executable in the bundle, its entitlement setup must be verified on a real device (#719).
- **Windows and Linux cannot be fully automatic**: a new device must fill in the carrier access credentials once and pair once. Among the mail clients we researched, the automatic ones rely either on an Apple account or on the vendor's own servers.
- **Changing carrier is a migration**: moving from iCloud to WebDAV/S3 (for example after adding a Windows computer) means uploading again, and the other devices pair again.
- **Revoking a device**: change the sync key, and the other devices pair again. The lost device still has mailbox credentials in its local keychain. For that, the user must change the password or revoke the authorization at the mail provider, and cross-device sync cannot do it.
- **One copy of an OAuth token is shared by several devices.** For providers that rotate the refresh token, a refresh on one device may invalidate the one held by another. At implementation time we must first verify each provider's behavior, and then decide whether to sync the new token and retry, or to authorize each device separately for such accounts. Not verified yet.
- **Later write wins loses one side**: when two devices change the same account at the same time, the earlier change is lost.
- **When the recovery code is lost and no other device exists, recovery is impossible.** There is no way to get it back.
- **These platform conclusions come only from documentation and developer forums.** They are not verified on a real Developer ID build: the exact requirements for a Developer ID app to use iCloud Keychain and CloudKit, and whether the backend process can receive CloudKit change pushes. Run one verification for each before implementation.
