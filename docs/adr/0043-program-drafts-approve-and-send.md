# Drafts written by programs get a local mark, and the user is asked to check before sending

Users already use scripts and AI tools to sort mail and write drafts, and the safe split of work is "programs draft, the user sends" ([0003](0003-no-extension-can-send.md)). But a draft written by a program looks the same as one the user wrote. The user cannot tell which one to read carefully, and when reading a mail does not know that a program has already written a reply (#671). So Phygital Mail marks drafts written by programs, and makes the mark visible where the user reads, looks for drafts and sends:

- **The reply bar at the bottom of a conversation** (where quick reply and "Let the Assistant help you reply" are) gets one more line, "A program wrote a reply:" plus a preview of the first sentence, and "View" opens the compose window. The reading area holds only mail, not drafts.
- **The compose window** shows "Draft from a program" at the top and asks the user to check the recipients and the content. The user sees all fields, the body and the attachments here, can change them, and then sends as usual.
- **The Drafts folder** rows in the list carry a label. The right side shows the full text and all recipients (Cc and Bcc included), and the send button is "Approve and send".

Review and sending stay where the user knows them. We do not build a separate review UI in the reading area: the compose window already shows the whole draft, and it already handles the conflict of "changed elsewhere".

**Who counts as a program.** The mark is written when a draft is created or changed through these paths: the `full` and `mcp` roles of the local API ([0002](0002-single-owner-local-api.md), that is, the user's programs and `phygital-mail mcp`), the `mail:write` of plugins (`createDraft`, `updateDraft`), and the Assistant (`create_draft`, reply and forward drafts, edits inside the compose window, and the "draft a reply" rule action). When a program adds or removes attachments on an existing draft, or switches the sending account, that also counts as a change. Actions by the user in the Phygital Mail UI do not count: the compose window, quick reply, and drafts made by mailto unsubscribe all get no mark.

**The mark exists only locally.** It is the column `drafts.from_program`, not an IMAP keyword: any IMAP client can add a keyword to a mail, so using it as the mark could be forged and could be removed by another client. Drafts in Phygital Mail also exist only locally.

**The mark stays even if the user edits the draft.** The mark means "this draft has content written by a program", not "the user has not looked at it yet". Changing one word does not mean the user read the rest. Removing the mark would make the program's text lose its warning. Also, the compose window saves automatically, so it is hard to tell "the user changed it" from "the user opened it". The mark disappears with the draft when the draft is sent or deleted.

**What goes out is the version the user saw.** When the compose window sends, it carries the revision it shows. If a program changes the draft while the window is open, saving or sending hits a conflict. The window shows "Draft changed elsewhere" and lets the user choose to keep their own or use the latest version. "Approve and send" in the Drafts folder calls `ApproveDraft(draftID, revision)`, where `revision` is the version shown on the right. If the stored revision differs, it returns `ErrStaleDraft` and sends nothing. The UI reads again, and the user must approve once more. A draft with no mark returns `ErrNotProgramDraft`.

**The send path is the same as the compose window.** `ApproveDraft` is `SendRevision` inside: `message.beforeSend` runs as usual. When there are warnings, the UI shows "Send anyway", and after confirmation it goes through `SendAcknowledgedRevision`, still bound to the same version. After that it enters the outbox, with the usual 10 second undo and at most once ([0006](0006-send-at-most-once.md)). The audit row and the outbox item are written in the same transaction, the source is `ui`, and the action is `ApproveDraft`.

**Only the UI can approve.** `ApproveDraft` is in the `uiOnly` set of `rpcbind`, so neither `full` nor `mcp` can call it. Approval stands for one click by the user, and a program cannot approve for itself. The `full` role can already send with `SendRevision` (the exception in [0003](0003-no-extension-can-send.md)), so this does not take any ability from `full`. It only makes the name "approve" true to its meaning. Whether `mcp` can send is still decided only by "Send through MCP" ([0023](0023-mcp-send-setting.md)).

## Considered Options

- **A draft card under the correspondence in the reading area, with "Approve and send" right on the card** (the first version of this ADR): the draft looks like part of the mail content. The card would have to rebuild what the compose window already has (all recipients, restoring masked values, a long body), and each missing item could let the user approve content they did not see.
- **IMAP keyword** (the original proposal in #671): other clients could also see the mark. But any client can forge or remove it, and drafts do not go to the server.
- **Build it first as a plugin card**: plugins cannot send, they can only make labels, so "Approve and send" cannot be done.
- **Remove the mark after the user edits**: see above, the mark would disappear after a small edit or an auto-save.
- **Bind approval by content hash**: the revision already goes up by one with every change (attachments included), and the compose window, the MCP send confirmation and the `updateDraft` of plugins all use it. There is no need to add another kind of version id.

## Consequences

- No new egress: each send still needs a click by the user in the UI, and the Assistant, plugins and `mcp` cannot trigger `ApproveDraft`.
- `GetThread` returns `Thread.Drafts` (reply and forward drafts in the conversation that a program wrote and that are not yet in the outbox), and the reply bar shows the latest one.
- The Drafts folder shows the draft as it will be sent: masked placeholders and link references are restored (the same as `expandDraft`), so what the user approves is the real recipients and content. Restoring is given only to the Phygital Mail UI (the `ui` role), and programs that read it back still get placeholders. When the body is too long and the right side cannot show it all (over the block limit of rich text), "Approve and send" is disabled, and the user is asked to check the full text in the compose window and send from there.
- The compose window still shows what is stored, and placeholders are restored only when sending. This is the existing behavior of the compose window, and it is the same for drafts written by the Assistant.
- When a program writes a draft (attachment add and remove, and account switch included), a `drafts.changed` event is published, and open conversations and the Drafts folder refresh.
- A new (`new`) draft belongs to no conversation, and shows the mark only in the Drafts folder.
- Send later ([0042](0042-send-later.md)) also works in the compose window for drafts written by programs.
