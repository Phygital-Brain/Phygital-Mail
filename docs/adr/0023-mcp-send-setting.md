---
status: proposed
---

# Whether MCP can send is a user setting, and the default is to confirm each time in Phygital Mail

`phygital-mail mcp` gains `send_draft(draft_id, revision)`. The "Send" button on the card ([0022](0022-mcp-apps-show-tools.md)) calls it too. A click in the view is turned into `tools/call` by the host. On the Phygital Mail side it cannot be told apart from a call by the model itself. So both must follow the same rule. The rule is set by **"Send via MCP"** in the "Local API" settings. The decision is made in the owner's core. The `phygital-mail mcp` process has no say:

- **Not allowed**: returns an error that tells the user to open Phygital Mail.
- **Confirm each time** (default): creates an approval bound to the draft's revision at that moment. Phygital Mail brings the confirm window to the front and also sends a system notification that points to it (clicking the notification opens the window). The window shows the sending account, all recipients, the subject and the body. Only after the user clicks "Send" does the mail go to the outbox. The tool returns at once with "Waiting for the user to confirm in Phygital Mail". It does not block until confirmation.
- **Send directly**: goes into the outbox with no confirmation. The audit log records it as an MCP send.

Whichever option is chosen, sending then follows the at-most-once rule in [0006](0006-send-at-most-once.md) as usual.

## Considered Options

- **Never allow sending** (the original [0003](0003-no-extension-can-send.md)): the user writes and reviews the draft in the host, then must switch back to Phygital Mail, find the draft and send it. The experience is too poor.
- **Only the card button can send, the model cannot call it**: MCP Apps can mark a tool as visible to the view only. But only the host enforces this, and Phygital Mail cannot check it. An injected model could still reach it.
- **A "Send" action directly on the system notification**: one click and no window switch. But the notification cannot hold the body, so the user would send without seeing the content. The mygo notification also has no action buttons today.
- **Tier automatically by recipient** (send directly to addresses already mailed, confirm new addresses): this cuts the number of confirmations. But the rule is hard to explain, and "already mailed" must first be recognized reliably. Kept as a later optimization on top of "Confirm each time".

## Consequences

- The confirm window must put the recipients in the most visible place and mark addresses that are mailed for the first time. The point of this step is that the user really takes a look. The confirm window must not be made so that it passes with a casual click.
- An approval expires when the draft is changed again (revision changes) or when nobody handles it in 10 minutes. What the user confirms is always the version that will be sent.
- `--headless` has no confirm window, so "Confirm each time" equals "Not allowed". This is revised by [0038](0038-backend-process-owns-the-engine.md): when no UI is present, the backend keeps the request pending and sends a notification that has no mail content. Clicking the notification brings up the UI to confirm. Only when no UI is connected and no notification can be sent (no graphical session) does "Confirm each time" equal "Not allowed". Then it returns an error different from the one for "Not allowed".
- "Send directly" means that an AI tool manipulated by a prompt injection hidden in mail can send mail in the user's name without confirmation, including to unknown addresses. In that case the outbound approval in [0004](0004-permission-gateway-taint.md) also no longer applies. The settings page must state this risk clearly when this option is chosen.
- The method allowlist for the `mcp` role ([0002](0002-single-owner-local-api.md)) gains one method to request sending. Nothing else changes: it still cannot delete, move, change settings or handle approvals. Plugins and the Assistant still cannot send.
- Setting text (Chinese UI strings, translated here):
  - Title "Send via MCP", options "Not allowed / Confirm each time / Send directly".
  - Description: "How to handle it when an AI tool connected through MCP, such as Claude or ChatGPT, asks to send a draft. When you choose 'Confirm each time', Phygital Mail shows a confirm window, and you check the recipients and content before sending."
  - Hint when "Send directly" is chosen: "The mail an AI tool has read may hide content that tricks it into sending mail. Once you choose this, it can send mail in your name without your confirmation, including to unknown addresses."
  - In `settings_local_api_help`, "can only read mail and create drafts, cannot send" becomes "can read mail and write drafts, see the setting below for whether it can send".
