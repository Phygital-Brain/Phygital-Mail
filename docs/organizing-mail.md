# Organizing mail

This page is for anyone who wants to keep a busy mailbox tidy.

![A wall lists 22 things it can do for organizing mail, such as folders, labels, saved views, local rules and rule templates.](images/features-organizing-mail.png)

On this page:

- [Folders](#folders)
- [Labels](#labels)
- [Views](#views)
- [Rules](#rules)
- [Toward inbox zero](#toward-inbox-zero)

## Folders

Click the title above the mail list to open the folders menu. For the account you are in, it lists the role folders first: **Inbox**, **Starred**, **Drafts**, **Sent**, **Archive**, **Junk** and **Trash**. Your own server folders follow, as a tree. A parent folder has a chevron that folds it. Folded, it counts the unread mail in the folders under it.

Right-click a folder to see its menu. You can **Mark all as read**, and in Trash and Junk you can **Empty Trash** or **Empty Spam**. Emptying asks first, because it deletes for good, and the app offers a 10 second undo afterwards. Each account also has **Sync** and **Edit** entries in that menu.

### Move mail between folders

From a list row, the open message or a selection, you can move mail to **Inbox**, **Archive**, **Junk** or **Trash** (**Move to Inbox**, **Archive**, **Move to Junk**, **Delete**). See [Reading mail](reading-mail.md). The app has no move to a folder of your own, and it does not support dragging mail between folders. Rules can do some of these moves for you (see below).

### Create, rename and delete folders

Phygital Mail does not create, rename or delete folders on a mail server. Do that in your provider's web mail or another mail app. The app shows what the server has after the next sync.

A **local archive** is different. It is an account with no server, and its folders live only on your computer. In its folder menu you can use **New folder…**, **Rename…** and **Delete folder**. **Delete folder** is greyed out while the folder still holds mail. Add an archive from the folders menu with **New local archive**. See [Reading mail](reading-mail.md#local-archives).

### Which folder is Drafts, Sent, Junk and Trash

Servers usually say which folder is which, and the app picks that up. If it chooses wrong, change it in **Settings**, then the account page, **Mailbox behaviour**.

## Labels

A label is a colored tag for a message. A message can have several labels. Labels live on your computer. In that account's settings you can turn on **Sync labels as IMAP keywords**, so other mail apps on the server see your labels. The server must allow custom keywords, and the setting is not available on some account types (for example Exchange EWS and Gmail API).

### Put a label on mail by hand

1. Right-click a row and open **Labels**. In an open message, click **Label** (the small plus button by the subject) instead.
2. Choose a label. A tick shows labels already on. Choose it again to remove it.
3. In the open message's menu, **Manage labels…** opens the label settings.

Labels show as small colored dots in the list, and in full inside an open message. You can also open a label as a list from the folders menu.

### Automatic labels from the AI

The app ships seven labels: **Codes**, **Bills**, **Orders**, **Travel**, **Invites**, **Notices** and **Newsletters**. A model can put them on new inbox mail for you. Tags it sets read **By model** in the menu, and a tip says **Labeled by the model**.

This needs a model. See [AI models](ai-models.md). With a cloud model, the mail text goes to that provider, so read [Privacy](privacy.md) first.

In **Settings**, **Labels**:

- **Label new mail automatically** turns the sorting on or off. It works on new mail in the inbox.
- **New label** opens a dialog. Give it a **Name** and a **Description (optional)**. The model reads both to decide which mail gets the label, so a good description helps. You can choose a color and an icon.
- **Display style** chooses **Icon and text**, **Icon only** or **Text only**.
- **Judge model** shows which model sorts mail. Without a judge model, the generation model answers more slowly.
- **Rescan existing mail** sorts old mail again after you add or change a label. Pick a **Range**, and a **Mode**: **Unlabeled only** or **Judge all again**. The model's labels are judged again. Yours are kept.
- Drag labels in **All labels** to reorder them. The menus follow this order.
- **Delete label** removes it from every message. The dialog tells you how many.

Your choice wins. A label you add is never taken off by the model. A label you remove is not added back, even by a rescan. The model does not label sent mail, drafts or spam.

## Views

A view is a saved question that stays in your folders menu. It lists the conversations that match its conditions, across your accounts unless you pick one. It does not change your mail.

### Make a view

1. Open the folders menu and choose **New view** (under **Views**). You can also start from a search with **Save as view**, or from a message with **Save as view…** in its menu. Those fill in the conditions for you.
2. Type a **Name** and choose an **Icon**.
3. Pick an **Account**, or leave it for all.
4. Add **Conditions**. Choose to match all of them or any of them. A view can use these fields: any content, sender, recipient, subject, body, attachments, label, folder, **Reply status**, **Read status**, date, star and "history" (whether you have written to the sender). With no conditions it shows all mail.
5. Optional: add **Conversation groups**. A conversation goes into the first group it matches. Conversations in no group show under **Other**. Move groups up or down, or delete them.
6. The **Live preview** on the right shows the matching conversations as you edit.
7. Choose **Create**.

A view includes past mail. A conversation stays after you reply or archive it. **Reply status** reads only the last 30 days of mail, and the waiting time is 1 to 29 days.

Start from a template if you prefer. Under **Start from a template** you find ready setups, such as **To handle**. **To handle** has two groups, **To reply** and **To follow up**.

In a view's rows, a note says why a conversation is there, such as **New reply** or **No reply · waiting 3 days**. You can add a conversation by hand with **Add to view** and take it out with **Remove**. These hand-picked ones show under **Exceptions** in the editor.

Edit or delete a view with its **View options** menu (**Edit…**, **Delete…**). Deleting a view does not touch mail or rules.

## Rules

<!-- image to add: rules-editor.png (The rule editor with one condition and one action filled in with example values.) -->

A rule sorts mail for you as it arrives. It has a trigger, conditions and actions. Rules run on your computer, from top to bottom. The app never turns a rule on by itself.

Open **Settings**, **Rules**.

### Make a rule

The quickest start is to right-click a message and choose **Create Rule for Similar Mail…**. The editor opens with the sender filled in.

Or choose **New rule**. You can also pick one under **Start from a template**: **File bills**, **Keep newsletters out of the inbox**, **Move suspicious mail to Junk**, **Forward invoices to your accountant**, **Save contract attachments** and **Draft replies to clients**. A template only fills the editor. Change it, then save.

1. Type a **Name**.
2. Choose a **Trigger**: **New mail arrives**, **A label is applied**, **The security check flags it**, or **First sync of the day**.
3. Choose the receiving account, or **All Accounts**.
4. Add conditions under **If**. Fields are **Sender**, **Recipient**, **Subject**, **Body**, **Attachments**, **Label**, **Folder** and **Age** (older than a number of days). A text field compares with **contains**, **doesn't contain** or **is**. Choose **Match all conditions** (AND) or **Match any condition** (OR). **Add condition group** adds one level of brackets. With no conditions, every mail that triggers the rule gets the action.
5. Add actions under **Then**. They run in order.
6. Under **How it runs**, choose **Only while the window is open** or **In the background**. In the background, the app keeps running after you close the window, keeps syncing and runs the rule.
7. Choose the save button. The dialog (**Save and Turn On**) can also run the rule on the existing mail that matches (**Also handle the 12 existing messages**).

### Actions

| Group | Actions |
| --- | --- |
| **Organize** | **Apply label**, **Remove label**, **Mark as read**, **Star**, **Archive**, **Move to Junk**, **Move to Trash**, **Block sender**, **Stop processing later rules** |
| **Forward** | **Forward to** an address |
| **Save to This Computer** | **Export PDF to**, **Export original email to**, **Save attachments to** a folder you choose |
| **Assistant** | **Have Assistant draft a reply**, **Have Assistant save key points to** a folder |

Facts to know:

- **Forward** needs you to confirm the recipient when you save. Only mail that arrives after saving is forwarded. Each forward goes to the Outbox first and can be undone for 10 seconds. If you change the recipient later, you confirm again.
- The file actions never overwrite a file. A name already taken gets a number. You choose the folder, whether each email gets its own folder, and the **Folder naming** from tokens such as date, subject, sender and sender domain. Images inside the body are not saved.
- The Assistant actions send mail to the model and are off by default. Turn on **Let rules use Assistant** in the Intelligence settings (**Features**) first. Matching new mail then goes to your default model automatically, masked first. What the Assistant writes only goes into Drafts.
- A rule's list row has **Show recent hits**. Local actions there have **Undo**. Forwards and exports have already happened and can only be viewed.
- Set the Trash and Junk schedule in the account's **Mailboxes** settings.

### Ask the Assistant to write a rule

In **Rules**, the empty page says **Tell Assistant how you want it sorted**. The Assistant proposes a rule as a card. It does not save it. You check the rule in the editor and click save. Only then does it take effect. A rule that forwards still needs you to confirm the recipient. See [The Assistant](assistant.md).

## Toward inbox zero

The app has no special inbox zero mode, but these parts help:

- **Archive** (key E) takes mail out of the inbox and keeps it.
- **Mark all as read** in a folder's menu clears the unread count.
- Rules can archive newsletters and bills as they come in. See above.
- When the inbox is empty, the list reads **Inbox zero** and **Nothing new. Enjoy the quiet.** The title area says **all read**.
- A view such as **To handle** lists only the conversations that still wait for you.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: folder and label changes on a real IMAP server, rule actions that forward or export mail, and automatic labels on a real model.

## What next

- [Reading mail](reading-mail.md)
- [Search](search.md)
- [The Assistant](assistant.md)
- [AI models](ai-models.md)
- [The docs index](README.md)
