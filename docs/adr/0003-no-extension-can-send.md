# No extension can send mail

Phygital Mail gives no send ability to plugins, MCP or the Assistant. The plugin `mail` permission has only `read` and `write`, no `send`. MCP has no `Send`, and it cannot delete, move, change settings or handle approvals. The Assistant can only create or edit drafts. Sending is always triggered by the user, who clicks in the compose window (or presses ⌘Enter). This way, even if a prompt injection in a mail controls the model, the worst result is one draft.

The MCP part is amended by [0023](0023-mcp-send-setting.md). `phygital-mail mcp` can ask to send. By default the user confirms each time in Phygital Mail. The user can also change it to not allowed or to send directly. Plugins and the Assistant do not change.

Drafts written by a program are marked. The user sends them after review in the compose window or in the drafts folder (in the drafts folder the button is "Approve and send"). Only the version the user saw is sent. See [0043](0043-program-drafts-approve-and-send.md). The click still belongs to the user.

Another exception is the `full` role of the local API (see [0002](0002-single-owner-local-api.md)). It stands for the user's own programs and can send. All such sends are audited.

The `message.beforeSend` Hook can return `warn` (the user can "Send anyway") or `block` (the user can only edit the draft or disable the plugin). It cannot send for the user.

## Persistent state that sends automatically later is treated as sending

An injected model does not need to send mail itself. It is enough to leave a state that will send for it later. So any persistent state that will send automatically later, with nobody present, is treated as sending when it is created or changed. It needs user confirmation like sending ([0004](0004-permission-gateway-taint.md)), and the confirmation shows the recipient or destination domain it will send to. This state includes recipients or URLs in rules, destinations in plugin config, send settings such as "Send via MCP", and grants that let later calls skip approval. inbox-zero rates a forward rule with a fixed recipient as low risk and needs no confirmation, and `mcp:write` can also create forward rules. This is the gap this section closes.

For now, only the user in settings or the `full` role can change this state. "Send via MCP", the MCP servers and trusted read-only tools are not in the allowlist of the `mcp` role. Plugins can only read their config, not change it. The hosts a plugin can reach come only from `net` in the manifest, and a change of `net` needs a new grant. "Allow for this whole conversation" can only be granted to tools that write local data only and have no destination (today only `create_draft`). When the `full` role creates or enables a forward rule, loosens a send setting, or grants a plugin or MCP the right to skip approval, it is audited like a direct send. Future rules, scheduled sends, auto replies and so on follow this section.

The `core` method that does the action writes the audit row itself. The call source comes from the role that the local API puts in the call context. If the call will contact an external host (such as a CardDAV check, one-click unsubscribe or plugin login), the row is written first, and if it cannot be written the action does not run. If the call only changes state in the database (send enqueue, forward rules, grants, enabling contacts), the row and the write are in the same transaction. Only effective actions are recorded. A rejected call leaves no row.
