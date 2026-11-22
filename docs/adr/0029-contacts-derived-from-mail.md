# Contacts are derived from mail, read-only

"Contacts" is a top-level page, at the same level as Mail and the Assistant. But contacts are not stored on their own. Each time, they are derived from the mail already synced on this machine, by address (`AddrKey`), merged across accounts, and excluding the user's own accounts. So contacts cannot be created, edited or deleted, and they are not synced with external address books such as CardDAV, Google or iCloud. Several addresses of the same person count as several contacts. The "Contacts" group in ⌘K search uses the same derivation.

The part about external address book sync and merging multiple addresses has been extended by [0040](0040-readonly-carddav-address-books.md). Read-only CardDAV address books can be connected as a data source. The contact list and ⌘K search merge cards with mail activity by shared mailbox. Compose autocomplete still expands per single mailbox address. The principle that Phygital Mail does not create or edit contacts is unchanged.

Unsubscribe, archive all and block on the Contacts page are each triggered by the user by hand every time. They do not become a rule like "always handle this sender this way from now on", so they do not violate [0014](0014-labels-local-manual-wins.md). Unsubscribe still uses mail headers only (see GLOSSARY "One-click unsubscribe"), and a mailto unsubscribe only generates a draft ([0003](0003-no-extension-can-send.md)).

## Considered Options

A separate editable contacts table would allow renaming and merging addresses. But it would have to handle inconsistency with the mail, and there is no such need now. When there is so much mail that each derivation gets slow, we add a cache table derived from mail. It stays read-only.
