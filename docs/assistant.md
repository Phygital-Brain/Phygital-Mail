# The Assistant

This page is for anyone who wants to ask Phygital Mail questions about their mail in plain words.

![A wall lists 24 things it can do for the Assistant, such as conversations, approval cards, bulk classification, local models and Apple Intelligence.](images/features-the-assistant.png)

- [Open the Assistant](#open-the-assistant)
- [What the Assistant can do](#what-the-assistant-can-do)
- [Conversations and history](#conversations-and-history)
- [The menus in the input box](#the-menus-in-the-input-box)
- [What it asks first](#what-it-asks-first)
- [Skills](#skills)
- [What is sent to the model](#what-is-sent-to-the-model)
- [What the Assistant cannot do](#what-the-assistant-cannot-do)
- [What we tested](#what-we-tested)

## Open the Assistant

The Assistant needs a model first (the AI service that writes the answers). Without one, the page says it needs a model service to answer. Add one in [AI models](ai-models.md).

You can reach the Assistant in four ways:

1. Click **Assistant** in the side rail. This opens the Assistant page. The Assistant starts only the first time you open it, so the first open takes a moment. If the button is missing, **Settings › General › Side menu** has a switch that hides or shows it.
2. In the reader, click **Ask Assistant** to ask about the mail you are reading.
3. In a search with no good hit, click **Ask Assistant to find it**.
4. On a message, choose **Ask Assistant to reply to** a sender. This starts a reply draft.

The compose window has its own, smaller Assistant beside your draft. It rewrites the draft text and shows each change for you to accept or reject. See [Writing mail](writing-mail.md).

## What the Assistant can do

The Assistant reads the mail of all your accounts. It works through built-in tools (small actions it can call). The full list is in [Tools](tools.md). It can:

- Search mail, read a message, read a whole thread, and read the text of an attachment (PDF, Word, Excel, PowerPoint, CSV, HTML or plain text).
- Search your contacts.
- Ask a bulk question over many messages, such as which ones are newsletters.
- List the links in a message and open one in your browser, after you approve.
- Write a draft, a reply or a forward. These are saved as drafts, never sent.
- Archive, trash, mark as spam, mark read or unread, star or unstar messages, after you approve.
- Unsubscribe from a mailing list, after you approve.
- Propose a mail rule. You save it yourself.
- Create a Skill, after you approve.
- Ask you a question with choices when it needs a decision from you.

When an answer comes from a mail, the Assistant cites it. A cited mail appears as a card you can click to open it. The Assistant cites only mail its tools returned.

Sign-off and style come from your account. Before it writes a draft, the Assistant reads the name and instructions you set for that account under **Assistant Instructions** in the account settings. It signs with that name and does not invent contact details.

## Conversations and history

Each question starts or continues a conversation. The first question becomes its title.

- Click **New conversation** to start a fresh one.
- Your past conversations are listed under **Recent** on the Assistant page. Click one to open it. Conversations without a title show as **Untitled conversation**.
- To remove a conversation, right-click it and choose **Delete**.
- The search palette also lists your conversations under **Conversations**, and has an action **New conversation**.
- To change a question you already sent, click **Edit** on it. Sending replaces that question and everything that followed.
- Click **Regenerate** to get another answer to the same question.
- Click **Stop** to stop an answer that is still running.

Conversations are stored in the app's encrypted data, with the rest of your mail data. See [Where your data lives](where-your-data-lives.md).

A long conversation can outgrow the model's memory. The small ring near the send button shows how full it is. Hover it to see **Context**, the last request size and the total tokens (pieces of text) used. Choose **Compact** to turn older turns into a summary. The Assistant also compacts on its own before the limit.

## The menus in the input box

The input box has two menus.

**The plus button (Add).** It has **Quote an email**. You can also type `@` in the box. Pick a message and it is attached to your question. You can quote up to 10 messages.

**The slash menu.** Type `/` at the start of the box to open **Commands**. Type more letters to filter the list. Use the arrow keys to move, Enter or Tab to pick, and Escape to close or go back.

| Group | Command | What it does |
|---|---|---|
| Skills | One entry per Skill | Puts the Skill's name in the box so you can add your question. |
| Conversation | **New conversation** | Starts a new conversation. |
| Conversation | **Compact** | Summarizes the older turns. Greyed out when there is nothing to compact. |
| Conversation | **Reasoning effort** | Choose **Default**, **Low**, **Medium** or **High** for this conversation. |
| Conversation | **Model** | Choose the model for this conversation, or open **Model service settings**. |

A model you pick here stays with that conversation. The default comes from Settings. See [AI models](ai-models.md).

## What it asks first

The Assistant answers questions on its own. It asks you before it changes anything or sends data anywhere. Each request shows as a card that reads **Assistant wants to: ...**, with the details (for a draft: **To**, **Cc**, **Subject**).

Buttons on a card:

- **Allow** does that one action.
- **Reject** declines it.
- **Allow for this conversation** lets the Assistant repeat the same action in this conversation without asking again.
- When several actions wait together, **Allow all** and **Reject all** appear above them. The count reads for example "3 actions await you".

The Assistant asks first before each of these:

- Writing a draft, a reply or a forward.
- Deleting a draft.
- Moving mail to Trash, Archive or Spam.
- Marking mail read, unread or starred.
- Unsubscribing, opening a link, creating a Skill or proposing a rule.
- Using any tool from a plugin or an MCP server you added.

**Allow for this conversation** is narrow on purpose. It shows only when all of these are true:

- The tool is on a short list the code allows. Today that list holds one tool: `create_draft`.
- The action has no destination. A card that says **Sends data to: ...** (for example a link to open, or a one-click unsubscribe) never offers it.
- The tool is built into the app, not from a plugin or an MCP server.

The permission lives in memory. It ends when you close the app or the conversation.

A card also goes stale. If the tool, plugin or MCP server changed after the Assistant proposed the action, the action does not run. The card shows **Didn't finish**, and the Assistant is told why.

After you decide, the card shows **Allowed**, **Rejected** or **Didn't finish**.

You can answer a card only in the Phygital Mail window. A script or program that uses the Local API, even with full access, cannot press **Allow** for you.

<!-- image to add: assistant-approval-card.png (An Assistant approval card reading Assistant wants to, with a draft to Sam at example.org, the To, Cc and Subject lines, and the Allow and Reject buttons.) -->

## Skills

A Skill is a saved prompt: a short set of instructions for a task, such as shortening text or proofreading. The Assistant can load a Skill when you name it.

Built-in Skills: Format, Humanize, Longer, Proofread, Shorter, More formal, Friendlier, and a few for summaries and translation. Each is a folder with a `SKILL.md` file. Skills never run scripts.

To use one, type `/` and pick it, or start a question with its name, such as */proofread* and then your text.

Manage Skills in **Settings**, group **Intelligence & extensions**, page **Skills**. Each Skill has a switch. Your own Skills sit in the data folder under `skills/`.

You can ask the Assistant to save a Skill, for example *Save these instructions as a Skill called weekly-summary.* A card titled **Create a Skill** shows these fields before anything is saved:

- **Identifier**: lowercase letters, digits and single hyphens, at most 64 characters.
- **Display name** and **Icon**.
- **Description** and **Instructions**.
- **Works on** and **Output**: **Run in Assistant** or **Show in a panel**.

It never replaces a Skill that already exists, and it does not run the new Skill.

## What is sent to the model

When the model is a cloud service, the text it reads goes to that service. Phygital Mail first masks private values. See [Privacy](privacy.md) for the full picture.

Masking is on by default. Before text leaves your Mac, the app replaces values such as keys, ID and card numbers, codes, phone numbers and the name part of email addresses with placeholders. When the answer comes back, it puts the real values back. A line under the answer reads for example "Masked 3 values".

You control masking in **Settings**, group **Privacy & security**, page **Privacy masking**:

- The switch **Mask before sending to the cloud**.
- A category list. Each category can be on or off, and each has **When found**: **Mask**, **Warn only** or **Block**. **Names** is off by default.
- **Recognition model**: a small model that runs on your Mac to find names and addresses the rules miss. See [AI models](ai-models.md).
- Your own words, patterns and an allowlist.
- **View the masking log**: the last 30 days of requests, showing category, first character and length of each value, never the value itself. You can clear it.

> [!WARNING]
> Masking does not cover `phygital-mail mcp`, the Local API, or the models a plugin calls on its own. An AI app you connect reads your mail as it is. See [Connect your AI](connect-your-ai.md).

Apple Intelligence and system translation run on your Mac. Nothing leaves it, so they are not masked.

If a message contains text that tries to give the Assistant orders, the app marks it as suspected instructions and treats it as plain mail content. It does not follow it.

## What the Assistant cannot do

- It cannot send mail. It writes drafts. You open the draft and send it yourself. The card says **You still send it yourself from the compose page**.
- It cannot save a rule. It proposes one, and you save it from the card or the rule editor. A rule that forwards needs you to confirm each recipient.
- It cannot change settings, accounts or your signature.
- It cannot read images or archives in attachments.
- It cannot do anything outside your mail on its own. Tools from plugins and MCP servers you add are the only way to reach more, and each asks first.

A draft the Assistant wrote shows **Draft · not sent yet** with **Open in compose**. Drafts written by a program are marked so you can tell.

## What we tested

- macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, 2026-11-24, with fake mail servers only.
- Tested with a scripted model, not a real one. Not tested: answer quality with a real model, a real mailbox, and any cloud model service.

## What next

- [Tools](tools.md): every tool the Assistant and a connected AI app can use.
- [Examples](examples.md): things to ask.
- [AI models](ai-models.md): choose and add a model.
- [Writing mail](writing-mail.md): the Assistant in the compose window.
- [The docs index](README.md)
