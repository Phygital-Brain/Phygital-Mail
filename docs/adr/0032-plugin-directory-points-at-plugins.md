---
status: proposed
---

# The plugin directory only maintains pointers, and registry.json is composed at publish time

The `registry.json` in `Phygital-Brain/plugins` puts the versions and file lists of all plugins together, while the release information of a plugin is produced by its own repo. This changes to a repo that maintains only one directory. Each entry has display information, and points by commit SHA to the `phygital-mail-plugin.json` that the plugin maintains itself. CI fetches these files by commit SHA, validates them, composes `registry.json`, and publishes it with a signature. The way the app reads and validates it does not change ([0016](0016-signed-plugin-registry.md)).

A directory entry says what the plugin is, and is controlled by the reviewer:

```json
{
  "name": "zen-free",
  "title": { "default": "Zen Free" },
  "summary": { "default": "…", "zh-Hans": "…" },
  "category": "models",
  "publisher": "Phygital Mail",
  "dataFlow": "third-party",
  "homepage": "https://github.com/Phygital-Brain/plugins/tree/main/packages/zen-free",
  "source": { "repo": "Phygital-Brain/plugins", "path": "packages/zen-free/phygital-mail-plugin.json", "sha": "<full commit SHA>" }
}
```

`phygital-mail-plugin.json` says what the plugin released, and is maintained by the author. Its content is `name` and `releases`, in the same format as in the current `registry.json`, including the URL, size and SHA-256 of each file.

## Considered Options

- **The app reads plugin JSON directly** (`index.json` plus one file per plugin): the app cannot validate the content by commit SHA alone and can only trust GitHub and TLS. This JSON decides which binary passes validation, which breaks 0016 "do not depend on who controls the CDN". Using the file SHA-256 instead would need one more mirror layer and a per-plugin cache, and would publish two formats at once. It is not worth it with only a few plugins.
- **The author signs with their own key, and releases do not go through a PR**: releases are easier, but "reviewed" no longer holds. If an author's key leaks, a native plugin could be pushed to all users.
- **No display information in the directory, all of it in the plugin JSON**: when an author releases a new version, they could quietly play down the risk notes.

## Consequences

- A release has two steps: the author publishes a commit that contains the new `phygital-mail-plugin.json`, then opens a PR that changes the `sha` in the directory. This PR is the review. The PR check must show the difference between the composed result and the live `registry.json`, and the review is of this difference.
- `releases` must accumulate. If an installed old version is not in the list, the app treats it as revoked.
- `registry.json` is no longer committed to the repo and is a CI product. `updated` is written by CI at composition and is no longer edited by hand. The commit SHA must be the full 40 characters.
- Revocation: deleting a directory entry revokes the whole plugin. `revoked` on an entry (a list of versions) revokes a single version, without the author's help.
- When the commit of some plugin cannot be fetched (the repo was deleted or its history rewritten), composition fails and all publishing is stuck. Then delete or change that entry and publish again.
- The old format is not maintained, and there is no compatibility layer. The URL and `schema` do not change, and the new fields sit on the plugin entries. Old app versions cannot read them, but still receive the list and revocations as usual, which needs no extra work.
- `phygital-mail-registry build` does the composing and requires every entry to have `category`, `publisher` and `dataFlow`. `CheckRegistry` validates strictly, so the CI of the plugin repo must use a version that has these fields.
- The composed file is still one file, downloaded as a whole, with the limit `maxRegistry` (4 MB). Splitting is considered when it nears the limit.
- `name` cannot change after publishing. To change the display name, change only `title`.
- The README in the dialog is read directly from the GitHub repo that `homepage` points to. It tries `README.<language>.md` first, then `README.md`. It is not pinned to a version and is not within the scope of the review, and the UI must say so. It is requested only when the user opens the dialog, loads no remote images, and its content is not sent to a model. For risk notes, the directory entry is the authority.
