# Glossary

This page is for anyone who meets a word in Phygital Mail or in these docs and wants to know what it means. Each term has a plain-word meaning and a pointer to the page to read next. Terms are in alphabetical order.

## A to C

**Account**: One mailbox you connect to the app, such as an IMAP mailbox, a JMAP, Exchange or POP3 mailbox, or a browser sign-in. It has a sender name, a signature and a sync range. See [Accounts](accounts.md).

**Address book**: A contacts list on a CardDAV server that you connect in Settings. The app only reads it. You cannot add or edit contacts in the app.

**Approval**: A question the app asks before something runs, for example when the Assistant wants to use a tool. The action runs only after you say yes. If the action changes after it was proposed, the app asks again. Only the app window can answer.

**Assistant**: The AI helper built into the app. The side panel next to the compose window and the Assistant page are the same helper. It is off until you add a model service. See [Assistant](assistant.md).

**Backend process**: The background process of the app. It holds your accounts and data, syncs mail, runs rules and keeps receiving mail when the window is closed. The window talks to it. Do not confuse it with a protocol backend.

**Beta**: The **Settings** page for features still being tried out. It holds switches for JMAP, Exchange (EWS), POP3, Microsoft Graph and Gmail API accounts. All are off by default. See [Settings reference](settings.md).

**Blocked sender**: A sender whose new mail goes to Junk automatically. You manage the list in **Blocked Senders**.

**Condition**: One test in a rule or view, such as "From contains Acme". You can group conditions one level deep.

**Contact**: A person you have exchanged mail with, or a person from a connected address book. The app builds contacts from your mail. Contacts are read only.

**Conversation** (in the Assistant): A back and forth chat with the Assistant, saved so you can return to it. In the mail list, the word is "thread".

## D to L

**Draft**: A message you are writing. The app saves it as you type. A draft is the only kind of mail the Assistant, plugins and connected AI apps can write.

**Draft from a program**: A draft that the Assistant, a plugin or a connected AI app made or changed. The app marks it and reminds you to check it. In Drafts, **Approve and send** sends the version you saw.

**Generate model**: The model that writes text, for summaries, translation, writing and Assistant chats. See [AI models](ai-models.md).

**IMAP**: The way the app reads mail from your server and keeps it in step. IDLE is the part of IMAP that lets the server tell the app about new mail at once.

**Judge model**: A model that only answers yes or no and single-choice questions, with a probability. The label sorter uses it. Without one, the generate model answers, more slowly.

**Label**: A tag on mail, such as Family. A message can have several. Labels stay on this computer unless you turn on **Sync labels as IMAP keywords** for an account. A label you set yourself always wins over one the model set.

**Local API**: The way other programs on your Mac talk to the app, through a socket file in the data folder. It is off by default. See [Connect your AI](connect-your-ai.md).

**Local archive**: An account made of mail you import from `.eml` files. It has no server, so it cannot sync or send. Deleting mail there is a real delete.

**Locked folder**: The encrypted disk image that holds all your app data on a Mac. The key is in the Keychain. See [Where your data lives](where-your-data-lives.md).

## M to P

**Masking**: Before text goes to a model off this device, the app swaps private values for placeholders. It swaps them back in the answer. You can also choose **Warn only** or **Block** for a category. See [Privacy](privacy.md).

**MCP**: A standard way for AI apps to use tools. Phygital Mail has an MCP server (`phygital-mail mcp`) that lets AI apps read mail and write drafts. It also lets the Assistant use MCP servers you add.

**Model service**: An AI service you add on the **Models** page, such as one with an API key or a ChatGPT sign-in, or a local gateway.

**Network proxy**: A middle server that mail, images, unsubscribes and the update check connect through. The modes are **Follow system**, **Custom** and **No proxy**.

**One-click unsubscribe**: When a mail declares it supports it, the app sends one request to the sender to unsubscribe you. Other unsubscribe methods open a web page or make a draft for you.

**Outbox**: Mail you sent that is not yet confirmed as delivered. After you click Send, the mail waits 10 seconds and you can undo it. Mail that fails stays here so you can edit it or send it again.

**Plugin**: An add-on you install from a folder or the plugin directory. A script plugin runs in a sandbox with only the permissions you approve. A native plugin has all the permissions of the app. No plugin can send mail.

**Protocol backend**: The part of the app that speaks one mail protocol, such as IMAP, POP3, JMAP, Exchange, Microsoft Graph or the Gmail API. Do not confuse it with the backend process.

## Q to Z

**Quick replies**: A few short reply drafts shown under a received message. Off by default.

**Receive only**: An account that can fetch mail but cannot send, because the sending check failed when you added it. It can send again after the check passes. Use **Check sending again** in the account's settings.

**Recognition model**: A small model that runs on this computer and helps masking find names, addresses and other values that format rules miss. It does not write text.

**Remote images**: Pictures a mail loads from the web. The app loads them through its own image fetcher, without cookies or a referrer. The default is to ask you first.

**Rescan**: Running label sorting or the security check again on mail you already have. You start it yourself.

**Rule**: A saved "when, if, then" that sorts mail on this computer: one trigger, some conditions, and a list of actions. The app only offers rule templates.

**Send later**: Mail that waits in the outbox until a time you pick. It goes out only while the app is running.

**Side rail**: The column of buttons at the left edge: **Mail**, **Sent**, **Drafts**, **Starred**, **Junk**, **Trash**, **Contacts** and **Assistant**, with **Settings** at the bottom. **Settings › General › Side menu** hides **Starred**, **Junk**, **Contacts** or **Assistant**.

**Signature**: Text added to the end of mail you write. Several accounts can share one.

**Skill**: A prompt file the Assistant or the reader can use. A skill cannot run code.

**Sync**: Bringing mail between your server and this computer. It does not mean syncing between your own devices. The app does not do that.

**Thread**: A group of related messages shown as one row in the mail list.

**Trusted sender**: A sender whose remote images load without asking, except in Junk.

**View**: A saved question that stays in the sidebar, such as mail you have not replied to. It does not change the mail.

## What next

- [How it works](how-it-works.md)
- [Settings reference](settings.md)
- [FAQ](faq.md)
- [The docs index](README.md)
