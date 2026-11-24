# Reading mail

This page is for anyone who uses Phygital Mail every day.

![A wall lists 19 things it can do for reading mail, such as conversation view, offline changes, one-click unsubscribe, mail summaries and translating mail.](images/features-reading-mail.png)

On this page:

- [The mail list](#the-mail-list)
- [Act on one message or many](#act-on-one-message-or-many)
- [Open a message](#open-a-message)
- [Images, trackers and links](#images-trackers-and-links)
- [Sender checks and badges](#sender-checks-and-badges)
- [Sign-in codes and links](#sign-in-codes-and-links)
- [Unsubscribe](#unsubscribe)
- [Attachments](#attachments)
- [Summary, translate and replies from the Assistant](#summary-translate-and-replies-from-the-assistant)
- [Local archives](#local-archives)

## The mail list

![The mail list with a few example messages, one starred and one unread, and the reader open on the right.](images/reader.png)

The mail list fills the main column. When you open a message, the message takes the list's place. Press **Back** (or Escape) to return to the list.

Each row shows:

- an unread dot, when the message or thread has unread mail;
- the sender (for a thread, the people in it);
- the subject and the start of the text;
- a paperclip, when the mail has an attachment;
- a star button, which appears when you point at the row (a starred row keeps its star);
- the number of messages, when a thread has more than one;
- the time (for today), **Yesterday**, the weekday name (this week) or the date;
- any labels, and a warning icon when the sender check found a problem.

Rows are newest first. The list adds caption lines for **Today**, **Yesterday**, **This week** and **Earlier**. The list loads 50 rows at a time.

By default one row is one thread (a group of related messages). Turn off **Conversation view** in **Settings**, **General**, **Mail** to see one row per message. A thread's star is on only when every message in it is starred.

### Switch folders and accounts

Click the title at the top of the list. A menu opens with your accounts, the folders of the account you are in, **Starred**, **Outbox** and **Scheduled** (these two show only when they hold mail), your views and your labels. **All Inboxes** shows the inboxes of every account in one list. See [Organizing mail](organizing-mail.md) for folders, labels and views.

### Show only unread mail

Above the list, choose **Unread** instead of **All**. The tabs do not show in the Outbox, in Scheduled, in a view, in Drafts or while you search. An empty inbox reads **Inbox zero**. An empty unread list reads **No unread messages**.

## Act on one message or many

You can act on a message from its row, from the open message, or on several rows at once.

### Select several rows

1. Click a row.
2. Hold Cmd and click other rows to add them or take them out. Hold Shift and click to select a range. Press Cmd+A to select all.
3. Use the keys below, or right-click a selected row.

### What you can do

Right-click a row to see the menu. These actions exist:

| Action | What it does |
| --- | --- |
| **Reply**, **Reply all**, **Forward** | Opens a draft. Offered for one message at a time, and never in Junk or Trash. |
| **Mark as read** / **Mark as unread** | Changes the read state. |
| **Star** / **Remove star** | Stars or unstars. |
| **Move to Inbox**, **Archive**, **Move to Junk**, **Delete** | Moves the mail. The folder you are already in is not offered. |
| **Labels** | Adds or removes labels. |
| **Security Assessment** | Sets the sender check by hand (see below). |
| **Create Rule for Similar Mail…** | Opens the rule editor with the sender filled in. |
| **Block Sender** / **Unblock Sender** | Moves future mail from this sender to Junk. |

Keys that work on the chosen rows and on an open message: E archives, U marks as unread (or read), S stars or unstars, and Backspace, Delete or Shift+3 deletes. Enter opens the chosen row.

A greyed-out action shows a reason under it. The reason is that the account's mail server does not support that action.

### Delete, archive and undo

- **Archive** moves mail to the account's archive folder and shows a toast with an undo. The undo window is 10 seconds. If the account has no archive folder, the app skips it and says so. The same holds for **Move to Junk** when there is no junk folder.
- **Delete** moves mail to Trash. The code shows no undo toast for it. To get mail back, open Trash and choose **Move to Inbox**.
- **Delete** inside Trash is permanent. The app asks first (**Delete permanently?**). You get 10 seconds to undo after it, then the server copy is removed.
- A local archive has no server copy, so a delete there has no undo.
- **Empty Trash** and **Empty Spam** are in the folder's right-click menu in the folders menu. **Mark all as read** is there too.

## Open a message

Click a row, or select it and press Enter.

When you open a thread, the newest message opens in full and the older ones fold. The app marks the thread's unread messages as read at that moment. If a thread is long, older messages collapse into a card labelled with the number of earlier emails. Click **Expand** to see them, or **Collapse email history** to fold them again. Turn this off with **Collapse thread history** in **General**. **Messages kept in sight** sets how many newest messages stay open (2 to 100, default 5).

Click a folded message to open it. Opening an unread message marks it read.

Above the text you see the sender and **To** line. Long lists read like "Sam and 3 others". The **Message details** card shows **From**, **To**, **Cc**, **Reply-To**, **Date** and **Account**. The sender's menu has **Copy Address** and **View Contact**.

At the top right of an open message you find **Reply**, **Reply all**, **Forward**, **Archive** (not in the archive folder), **Delete** and **More actions**. **More actions** holds star, **Move to Inbox**, **Move to Junk**, **Save email** and **Print email**. **Save email** writes an `.eml` file. Cmd+S and Cmd+P do the same for the message you last opened.

### Fold quoted text

A reply often repeats older text. With **Fold quoted text** on (in **General**, **Mail**), the quote hides behind a button. Click **Show quoted text** to open it and **Fold quoted text** to hide it again.

### Reading width

**Reading width** in **Settings**, **General**, **Appearance** has three choices: **Normal**, **Wide** and **Full width**.

### Long messages

A message that is too long shows only its beginning, with a note. Click **View in browser** to open a cleaned copy in your browser. The app removes remote images from it and deletes the temporary file when you close the message.

## Images, trackers and links

A remote image is a picture the sender hosts. Loading it tells the sender you read the message.

- By default the app blocks remote images. A note under the sender says how many it blocked. Click **Load** to load them for this message.
- **Trust sender** appears next to **Load** when you choose **Automatically** or **Trusted senders only**. It never appears in Junk, and it is hidden under **Ask each time**.
- Change the rule in **Settings**, **Remote images**, **Load remote images**: **Ask each time**, **Automatically** or **Trusted senders only**. Images in Junk never load by themselves.
- Tracking pixels (tiny images that report that you opened a message) are always blocked, even for trusted senders. The note reads **Blocked 2 trackers**.
- Sender pictures follow the same setting. When blocked, loading one may contact the sender's website and Gravatar. Click **Load** to allow it.

Links in a message ask first. A dialog titled **Open this link?** shows the whole address with the host in bold. Choose **Open**, **Copy link** or **Cancel**. A `mailto:` link opens a draft instead. Links with other schemes do nothing.

## Sender checks and badges

<!-- image to add: sender-badges.png (A message in the reader with a sender badge and the notice that remote images are blocked.) -->

The app checks who sent each message on your computer. A badge sits by the sender name. Hover to read why. Click it to change the verdict by hand. For how the checks work, see [Sender security](sender-security.md).

| Badge | What it means |
| --- | --- |
| **Certified Brand** | A certified brand with valid DMARC and a verified mark certificate (BIMI/VMC). |
| **Verified Domain** | An organisation's domain passed DMARC or DKIM. Public webmail addresses do not get this badge. |
| **Review Recommended** | Unusual signs. Check the sender before you click anything. |
| **High Fraud Risk** | The sender name or domain looks forged, authentication failed, or the AI scan judged it fraud. |
| **Marked safe by you**, **Manually flagged suspicious**, **Manually flagged threat** | Your own verdict. |

Mail with no clear result shows no badge. List rows show only the warning icons (review and fraud), not the verified ones.

Two switches in **Settings**, **Sender Security** control this. **Fraud & Spoofing Warnings** shows the red and yellow badges. **Authenticity Badges** shows the verified ones. A scan of mail content by an AI model is off by default and needs a model. A badge shows that the sender checks passed. It says nothing about the content.

To set a verdict by hand, right-click a row and open **Security Assessment**, or click the badge. Choose **Mark as safe / legitimate**, **Mark as suspicious**, **Mark as threat / phishing**, or **Restore automatic scan**.

## Sign-in codes and links

The built-in plugin **Sign-in codes & links** finds one-time codes and sign-in links in new inbox mail, on your computer. It reads only mail that arrived in the last 15 minutes.

- In an open message, a card shows the code with a **Copy** button, or a link button such as **Sign-in link**, **Confirmation link** or **Password reset link**. A link opens after the usual **Open this link?** question.
- When the window is behind another app, a small banner can show the newest code with a copy button. It shows only when **Notify about new mail** and **Show a preview in notifications** are on and the menu bar icon is on.
- The menu bar icon lists **Recent codes & links**. A code you click is copied. A link-only entry opens in your browser straight away, without the question. If nothing came in, the list says **No codes or links in the last 15 minutes**.

The app shows a code for fifteen minutes. The sender sets how long the code stays valid.

## Unsubscribe

The **Unsubscribe** button shows when a message carries a list header that allows it. The app reads only these headers, never links in the body.

- One click: a dialog (**Unsubscribe from this list?**) names the one domain that gets the request. The app sends one request. It does not follow redirects. A toast says when it worked and that it can take a few days. If it fails, you can open the unsubscribe page instead.
- Web page: the page opens in your browser after the link question.
- Mailto: the app makes a draft. It never sends it for you.

## Attachments

Attached files list under the message with their size.

- Click a file to open it. The app copies it to a temporary folder, marks it as downloaded from the internet (macOS Gatekeeper then checks it) and opens it with its app.
- Click the download button (**Save as…**) to choose where to save it.
- With several files, use **Select all** or the check boxes, then **Save selected…** or **Save all…**. If a name already exists, the app asks: **Skip**, **Replace** or **Keep both**.

## Summary, translate and replies from the Assistant

These tools need a model. See [AI models](ai-models.md).

- **Summary** shows a short summary of the message. **Mail summaries** in **Settings** makes it appear on its own. A thread summary can add a **Waiting on you** line.
- **Translate** translates the message into your reading language. A note says **Translated into** the language, and **Show original** brings the text back. If the mail is already in that language, the note says no translation is needed.
- **More skills** lists your skills and plugin actions you can run on the message.
- At the foot of the message, type in **Ask Assistant to reply to** the sender to start a reply. **Quick replies** shows a few short answers when that setting is on. Pick one, then edit it in the composer.
- A plugin can add cards and tags to a message. A card names the plugin it came from.

More in [The Assistant](assistant.md).

## Local archives

A local archive is an account with no mail server. It holds `.eml` files you import. Add one from the folders menu with **New local archive**, then use **Import .eml files…** or **Import folder…**. The import shows progress and you can cancel it. Mail already in the archive is skipped.

You can read and search archived mail. Replies to it leave from your default sending account. You cannot write a new message from an archive. A delete in an archive removes the mail and its original files from this computer for good.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: badges on real senders, unsubscribe against a real sender, and the Assistant on a real model.

## What next

- [Writing mail](writing-mail.md)
- [Organizing mail](organizing-mail.md)
- [Search](search.md)
- [Sender security](sender-security.md)
- [The docs index](README.md)
