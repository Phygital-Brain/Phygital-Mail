# Examples

This page is for anyone who has the Assistant or a connected AI app and wonders what to ask. It gives prompts you can copy and change for finding mail, writing replies, tidying and rules. Every prompt here uses only tools the app has.

Two labels help you pick:

- **Assistant** means you type it in the [Assistant](assistant.md).
- **AI app** means it also works in a connected app such as Claude, over MCP. A connected app has the 16 tools in [Tools](tools.md): it reads mail and writes drafts, nothing more.

Names and addresses below are made up. Use your own.

- [Find and read](#find-and-read)
- [Write and reply](#write-and-reply)
- [Tidy and organize](#tidy-and-organize)
- [Rules and labels](#rules-and-labels)
- [Tips for better answers](#tips-for-better-answers)
- [What we tested](#what-we-tested)

## Find and read

These only read. Nothing asks for approval.

- *Who is still waiting for my reply from last week?* (Assistant. This is the example the page itself offers.)
- *Find the last three mails from sam@example.org and summarize each in one line.* (Assistant, AI app)
- *Show me mail from Acme since the start of the month that has an attachment.* (Assistant, AI app. The Assistant can filter by sender and dates.)
- *Read the thread about the Acme contract and list what is still open.* (Assistant, AI app)
- *What does the PDF attached to Sam's last mail say about the delivery date?* (Assistant. It reads PDF, Word, Excel, PowerPoint, CSV, HTML and plain text. It cannot read images or archives. A connected app sees attachments only by name, type and size.)
- *Which of these 20 mails are newsletters, and which need an answer?* (Assistant. It asks the model fixed questions over many messages at once.)
- *List every link in the mail from the bank notice.* (Assistant)
- *What is Sam's email address at Acme?* (Assistant, AI app. It searches contacts from your mail and enabled address books.)
- *How many unread mails are in each folder of my work account?* (AI app. It lists accounts and folders with unread counts.)
- *Show me what is in my To handle view.* (AI app. It lists your views and their conversations without marking anything as read.)

In the Assistant, type `@` to quote a mail, then ask about it: *Quote the mail from Sam, then ask: what did he want?*

## Write and reply

Everything here makes a draft. Nothing is sent. You open the draft and click send yourself.

- *Draft a reply to Sam's last mail. Accept the dates, but move the webinar one week later.* (Assistant. A card asks you to approve the draft.)
- *Reply to all on the Acme thread and thank everyone.* (Assistant)
- *Write a short mail to sam@example.org asking for the invoice. Subject: Invoice for March.* (Assistant, AI app)
- *Forward the mail with the booking to you@example.com and add one line on top.* (Assistant. A forward copies the attachments.)
- *Make my open draft to Acme shorter and more friendly.* (AI app. It reads the draft and changes its text. Your signature and the quoted mail stay.)
- *Delete the draft I started to Sam yesterday.* (Assistant. A card asks first.)
- *Show me the draft you wrote.* (AI app. A host that can show cards shows it as a card.)

The Assistant reads the name and instructions you set under **Assistant Instructions** for the sending account. It signs with that name. See [Writing mail](writing-mail.md).

> [!NOTE]
> If you ask an AI app to send, it asks Phygital Mail. By default, Phygital Mail shows **Send this email?** and waits for you. See [Tools](tools.md#the-send-through-mcp-setting).

## Tidy and organize

Each of these asks first in the Assistant. A card shows the action and how many messages it touches. A connected AI app cannot do any of these. It has no tool to move or mark mail.

- *Archive all newsletters from last month.* (Assistant. It finds them, then asks.)
- *Mark everything from Acme as read.* (Assistant)
- *Star the mail with the contract and the one with the invoice.* (Assistant)
- *Move these obvious spam mails to Junk.* (Assistant)
- *Move the 12 shipping notices to Trash.* (Assistant)
- *Unsubscribe me from the weekly digest from example.org.* (Assistant. It works only when the mail offers an unsubscribe header. If the method is a web link, the app tells you to open the link yourself.)
- *Open the link in that mail in my browser.* (Assistant. The card shows the full address first.)

When many cards wait, use **Allow all** or **Reject all**.

## Rules and labels

A rule acts on new mail by itself, so the Assistant only proposes one. It saves nothing. You review it, then save it.

- *Show me the rules I already have.* (Assistant)
- *Make a rule: when mail arrives from example.org, label it Billing and star it.* (Assistant. It proposes the rule in a card and in the rule editor. A banner reads that you must click **Save** for it to take effect.)
- *Make a rule that archives mail older than 30 days from the Promotions label.* (Assistant. A rule can test the age in days, labels, folders, sender, subject and body.)
- *Make a rule that saves attachments of mail from Acme to a folder.* (Assistant. Rules can also save a mail as PDF or `.eml`. They only create files, never replace one.)
- *Make a rule that forwards invoices to you@example.com.* (Assistant. The app asks you to confirm each recipient before it saves a rule that forwards.)

Labels: the Assistant and the AI apps have no tool to create a label or to put one on a single mail. A rule can add or remove a label that already exists. For labels themselves, see [Organizing mail](organizing-mail.md).

Two rule actions use the model: *have Assistant draft a reply*, and *have Assistant save key points*. They send the mail to your model service, and they work only when **Let rules use Assistant** is on in the Intelligence settings.

## Tips for better answers

- Name the account, sender and time you mean. The Assistant's search returns at most 20 results per call.
- Ask for one job at a time. A card appears for each change.
- Quote a mail with `@` so the Assistant reads exactly that one.
- Start with `/` to use a Skill, such as */proofread* followed by your text.
- Say *do not draft anything yet* when you only want facts.

## What we tested

- macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, 2026-11-24, with fake mail servers only.
- The tools behind each prompt (see [Tools](tools.md)) were tested with scripted clients and a scripted model.
- Not tested: how well a real model understands each prompt.

## What next

- [The Assistant](assistant.md): menus, approvals and Skills.
- [Tools](tools.md): every tool and its limits.
- [Connect your AI](connect-your-ai.md): use an outside AI app.
- [Rules and views](organizing-mail.md): sorting mail by hand and by rule.
- [The docs index](README.md)
