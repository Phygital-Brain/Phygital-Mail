# Plugins are unified only at the capability layer, and the host API is for JS plugins only

Script plugins and native plugins plug into the app through the same **capability layer**. The manifest declares `capabilities` (such as `translate`, `models`). The requests, responses and error codes are exactly the same for both runtimes, and each has an adapter (`jsTranslator`, `nativeTranslator` and so on). The settings page lists channels from this, with no need to load the plugin first. Install, grant, enable and disable, config and uninstall also use the same `plugins` table and the same Service methods.

Host APIs such as `ctx.mail` / `ctx.net` / `ctx.llm` / `ctx.storage` are **for JS plugins only**. They exist so that code in the sandbox can get things done within a controlled range. Native code can already read files and use the network directly, so giving it these APIs adds no limit and only enlarges the ABI surface. If a real need appears (for example, a native plugin needs to call the model the user chose), we add a host callback then. The subprocess protocol is two-way, so it would only be one more kind of message.

## Consequences

Model translation is not put into the `translator` interface: it streams, while plugins return once. The split point is one check in `runSkill`, and the "Translation method" dropdown is the same for the user.
