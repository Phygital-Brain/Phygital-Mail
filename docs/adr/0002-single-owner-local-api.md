# One data directory has one owner. Other processes use the local API only

The GUI or `--headless` takes the exclusive lock `mail.lock` in the data directory before it opens the database. It holds the lock until it exits. A process that starts later fails at once. Other processes (`phygital-mail mcp`, `phygital-mail call`, the user's own programs) cannot open the database. They can only use the JSON-RPC 2.0 local API that the owner serves on `mail.sock`. Its methods map one to one to `core.Service`. This way SQLite, sync and the operation queue always have one writer.

The switch, token and role parts are amended by [0038](0038-backend-process-owns-the-engine.md). While the owner runs, `mail.sock` and the UI `ui-token` (0600, can claim only the `ui` role) always exist. The switch "Intelligence › Connect AI apps" is still off by default. It only controls whether external clients (`full`, `mcp`) can connect and whether `api-token` (0600, cannot claim the `ui` role) exists. When it is turned off, `api-token` is deleted and the existing external connections are closed. When the user starts with `--headless` explicitly, external clients are always allowed.

## Consequences

- A connection first authenticates with `api-token` (new on each start, permission 0600) and claims a role. `full` can call all methods. `mcp` can use only the read-only methods plus an allowlist for drafts.
- The trust boundary is the same OS user. The token protects against other users, not against programs of the same user. The `mcp` role is least privilege, not isolation.
- In the GUI the local API is off by default. The user turns it on in "Intelligence › Connect AI apps". With `--headless` it is always on.
- The GUI reaches the core only through Service. It does not read the database directly. An import boundary test enforces this.
