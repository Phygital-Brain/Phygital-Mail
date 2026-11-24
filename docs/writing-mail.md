# Writing mail

This page is for anyone who writes, replies to or forwards mail in Phygital Mail.

![A wall lists 18 things it can do for writing and sending, such as autosaved drafts, signatures, send later, send now with undo and a pre-send check.](images/features-writing-and-sending.png)

On this page:

- [Start a message](#start-a-message)
- [Recipients and contacts](#recipients-and-contacts)
- [Write the text](#write-the-text)
- [Attachments](#attachments)
- [Signatures](#signatures)
- [Drafts](#drafts)
- [Send, undo and send later](#send-undo-and-send-later)
- [The outbox and retries](#the-outbox-and-retries)
- [Checks before sending](#checks-before-sending)
- [Writing with the Assistant](#writing-with-the-assistant)

## Start a message

![The compose page with a recipient, a subject, some text and the Send button.](images/compose.png)

The compose page opens inside the main window, in place of the mail list. A top bar shows what you are writing (**New message**, **Reply**, **Reply all** or **Forward**), the save status, and a close button. Press **Back**, the close button or Escape to leave. Leaving saves the draft first. If a save fails, the app asks before it closes.

Ways to start:

1. New message: choose **Compose**. It is also in the menu bar icon menu.
2. Reply, reply all, forward: use the buttons at the top right of an open message, or right-click a row. See [Reading mail](reading-mail.md).
3. From a link: a `mailto:` link in a message opens a draft with its fields filled in.
4. From a search result: a contact found by [search](search.md) has a **Compose** action in its menu.

What the app fills in for you:

- **Reply** goes to the message's Reply-To address, or to its sender if there is none. **Reply all** also puts the other To and Cc people into Cc. Your own address is dropped.
- The subject gets `Re: ` or `Fwd: ` unless it already has one.
- A reply or forward quotes the original under your text. The quote is behind a toggle (**Show the quoted message (read-only for the assistant)**).
- A forward copies the original's attachments (not inline pictures). A forward of a forward keeps your added notes and attachments.
- The signature goes at the end.

The message leaves from the account you chose in **From** (**Sending account**). A reply uses the account that received the mail. If that account is a local archive, or an account that cannot send ("receive only"), the app uses your default sending account. You cannot start a new message from a local archive.

## Recipients and contacts

**To** is always visible. **Cc · Bcc** opens **Cc**, **Bcc** and **Reply-To**. They open on their own when they already hold a value.

- Type an address, then press Enter or a comma, or leave the field. It turns into a chip. An invalid address shows in red, and the page says **Invalid address** with the text.
- A cross on the chip removes it.
- While you type, the field suggests contacts: people you have exchanged mail with and your cached address books. Press the up or down arrow to move, Enter or a click to take one, Escape to close the list.
- You can also type `Name <you@example.com>`.

Suggestions are local. The app does not search a directory on the internet. More in [Accounts](accounts.md) for address books.

## Write the text

The formatting row has **Bold**, **Italic**, **Underline**, **Strikethrough**, **Link**, **Bulleted list**, **Numbered list**, **Quote**, **Font family**, **Font size**, **Undo** and **Redo**. In the main window it floats above the text you select. The **Formatting** button (Aa) keeps it shown at the bottom. The top bar holds **Close** and the save state at the left, and attach, **Formatting**, **Send later…** (the clock), the sending account and **Send** at the right. The subject comes first, then **To**.

A link accepts `http://`, `https://` and `mailto:` addresses only. Clicking a link inside the compose page does not open your browser at once. The app first shows the **Open this link?** dialog with the whole address, as it does for links in mail.

## Attachments

Choose **Attach files**. A file picker opens. Each file can be at most 25 MiB. A file that is too large or cannot be read is named in a message, and the others still attach. Click the cross next to a file to remove it.

## Signatures

Open **Settings**, **Signatures**.

1. Choose **New signature**.
2. Give it a **Name**. Only you see it.
3. Write it in the editor under **Content**.
4. Under **Default for**, turn on the accounts that should use it.

An account has one default signature. Turning one on replaces the old one. Several accounts can share a signature, and a change to it reaches all of them.

**Add a separator line before the signature (-- )** helps other mail apps recognise and fold the signature. The signature is added when the draft starts, after the quote in a reply.

## Drafts

The app saves your draft by itself, one second after you stop typing. The top bar shows **Saving…**, then **Draft saved** with the time. It shows **Not saved** if a save did not work.

Drafts are stored on this computer. The app does not put them in the mail server's Drafts folder, so other mail apps do not see them. Each account has a **Drafts** entry in the folders menu.

In the **Drafts** list:

- Click a draft to preview it. **Continue editing** (or a double click, or Enter) opens it in the compose page. **Delete draft** removes it.
- **Editing** marks a draft that is open in the compose page.
- **Draft from a program** marks a draft that an AI app, a script, a plugin or the Assistant wrote or changed. Read the recipients and text before you send it. The button **Approve and send** sends only the version you saw. Only the app window can approve a send. A program cannot approve its own draft. See [Connect your AI](connect-your-ai.md).

If the draft changes somewhere else while you edit (another window, or a program), a dialog titled **This draft was changed elsewhere** asks you to choose **Keep my version** or **Use the latest version**.

## Send, undo and send later

**Send** is the main button. Cmd+Enter does the same. The arrow next to it opens a menu:

| Choice | What it does |
| --- | --- |
| **Send now** | Sends with the usual 10 second undo wait. |
| **Send tonight at** a time | Offered only before 21:00. Sends at 21:00. |
| **Send tomorrow at** a time | Sends tomorrow at 08:00. |
| **Send later…** | Opens a dialog with **Date** and **Time**, then **Schedule**. A past time gives **Pick a time in the future.** |

### Undo send

After you send, the message waits in the outbox for 10 seconds. A toast titled **Sending** shows who it goes to (the first two recipients, then a count such as +3) and the subject. The receivers come first so that you can spot a wrong address before the message leaves. Press **Undo** in that time. The draft comes back as it was. After 10 seconds the toast says **Sending has started and can no longer be undone.**

### Send later

A scheduled message waits in the **Scheduled** list in the folders menu. There you can **Edit** or **Cancel sending** it.

> [!IMPORTANT]
> Phygital Mail sends scheduled mail only while it is running, in a window or in the background. If it is not running at the time, the message goes out the next time Phygital Mail starts. See [Notifications and sync](notifications-and-sync.md) for background running.

## The outbox and retries

**Outbox** shows only while it holds mail. It lists each message with its state. Rows say who it goes to first.

| State on screen | What it means |
| --- | --- |
| **Sending soon, can be undone** | In the 10 second wait. |
| **Waiting to send** | Queued. |
| **Retrying (next at** a time**)** | The server said "try later". The app tries again. |
| **Sending** | In progress. |
| **Sent, waiting to file in Sent** and **Filing in Sent** | The server took it. The app now files a copy in Sent. |
| **Sending failed** | The server refused it, or it waited too long. |
| **Not sure it was sent** | The app could not tell whether the server took it. |
| **Sent; not sure it was filed in Sent** | The server took it, but the copy in Sent is not confirmed. |

How retries work:

- A temporary refusal, or a failure before the server accepted the message, queues it again. The wait starts at 1 minute and doubles each time, up to 1 hour.
- A permanent refusal fails the message at once. The reason names the cause, such as **The server refused the recipient** with the address, **The server refused the sender address**, **The message is too large** or **The server refused the message**.
- A message queued for more than 3 days fails with **Queued too long and not sent**.
- If the server refuses your sign-in, the message stays queued and the outbox pauses until you sign in again.
- If the app stopped while a message was being sent, the next start marks it **Not sure it was sent**. This way the app never sends the same message twice without asking you.

Buttons on a row:

- **Retry now** on a message that waits for a retry.
- **Cancel sending** on a queued message. The draft comes back. **Edit** does the same for a scheduled message and opens the draft.
- On a failed message: **Edit**, **Send again** or **Discard**.
- On **Not sure it was sent**: **Confirm sent**, **Send again** or **Discard**. **Send again** can deliver the message twice if the first try had worked. For the filing case only **Confirm sent** and **Discard** are offered, because the server already took the message.

A draft in the outbox is read-only. The Drafts list says **This message is in the outbox. Cancel sending to edit it.** Once a message may have gone out, its draft is deleted.

Sent mail is filed in the account's Sent folder. Accounts that only have an inbox (POP3) keep the sent copy on this computer.

## Checks before sending

A plugin can check a message before it goes. The page then says **Check before sending** with the warning and the plugin's name. The button changes to **Send anyway**. A plugin can also block a message. The Assistant, plugins and AI apps can write drafts. You send with **Send**, or with **Approve and send** in the Drafts list. An AI app can ask to send a draft only through the **Send through MCP** setting (**Not allowed**, **Confirm each time** or **Send directly**). With **Confirm each time**, a card titled **Send this email?** asks you first. See [Connect your AI](connect-your-ai.md).

## Writing with the Assistant

The compose page has an Assistant panel for drafting and rewriting. It needs a model. Without one, you can only translate the draft with a translation plugin. The panel's **Quote an email** picker (**Search mail**) reads mail from every account, so it works only after you add a model. Without a model it finds nothing. See [The Assistant](assistant.md) and [AI models](ai-models.md).

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: delivery to a real recipient. A fake server may handle retries and the copy in Sent differently.

## What next

- [Reading mail](reading-mail.md)
- [Organizing mail](organizing-mail.md)
- [Undo and backups](undo-and-backups.md)
- [Settings](settings.md)
- [The docs index](README.md)
