# The plugin registry is signed with ed25519 and published to R2

The list of trusted plugins is one `registry.json`, kept in the separate repo `Phygital-Brain/plugins`. CI signs it with an ed25519 private key and uploads it to R2 together with `registry.json.sig`. The app reads it from `https://(no registry host)/plugins/registry.json`. The public key is a constant in `core` (separate from the updater key). Whether the list comes from the right source does not depend on who controls the CDN or the reverse proxy, and the Go standard library can verify the signature, so we add no dependency. The format is JSON, not YAML, because the standard library has no YAML.

All information in the list comes from the list itself: **never load the plugin file first and then read its name or capabilities from it to display them**. If the sha256 of a downloaded artifact does not match the list, it is discarded with an error, and **there is no "continue anyway"**. When a list refresh fails, the old cache is kept. A list whose `updated` is older than the cache is rejected, to prevent rollback.

## Consequences

- Native plugins and script plugins are in the same list. For a native plugin, "reviewed" means this file can be loaded, and after the user confirms the risk once at first install, it is enabled at once. For a script plugin, review **does not replace** the user's grant of permissions. The permission card is still shown after install, and the plugin is enabled only when the user clicks "Allow".
- The `trust` column records the source of the grant: `listed` (matched the list at install time) or `user` (the user granted it after seeing the risk notice). When a release is removed from the list, installed `listed` plugins are disabled with `trust_revoked`.
- Release artifacts are bare dynamic libraries (or a single `.js`), not zip packages. There is no zip-slip, and the hash in the list is the hash of that one file.
