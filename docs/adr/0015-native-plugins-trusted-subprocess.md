# Native plugins are trusted code and run in a subprocess

A native plugin = `plugin.json` + a platform-specific dynamic library, called through a stable C ABI (`phygital_mail_plugin_init` + a function table, JSON payloads). This is a **trusted code execution mechanism, not a sandbox**. Native code runs with all the rights of Phygital Mail. Neither the docs nor the UI may suggest any limit. The `mail` / `net` permission cards of script plugins do not apply to native plugins.

Each enabled native plugin is loaded by one subprocess, `phygital-mail plugin-host`. The core and the subprocess talk with a JSON line protocol over stdio. All checks and grants are done **before loading**. The subprocess first computes the sha256 of the library file. If it does not match the granted hash, it exits and does not dlopen. A grant binds a specific file (`permission_hash` is the `source_hash` of the install snapshot). If one byte of the file changes, the user must grant again.

## Considered Options

- **dlopen in the main process** (what the prototype did): A plugin crash takes down the mail client. A Go c-shared library cannot be dlclosed safely, so disabling or upgrading needs an app restart. On Windows a loaded DLL cannot be deleted. The ABI has no cancel, so a timeout can only wait. With the subprocess design, all of these become killing a process.
- **The plugin is an executable itself** (stdio, like MCP): Less code, but the user chose the dynamic library direction, and a dynamic library lets the host control the process itself.

## Consequences

- An `ok: false` envelope returned by a plugin (rate limit, upstream error) is a normal business result and does not count as a failure. Only ABI errors, timeouts and subprocess exits count once. Three in a row disable the plugin.
- After the subprocess exits it is not restarted at once. It starts lazily at the next call. Each new process first checks `describe`, then receives the current config.
