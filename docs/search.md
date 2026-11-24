# Search

This page is for anyone who needs to find a message, a contact, an attachment or a setting.

![A wall lists 13 things it can do for search and contacts, such as command-K search, filters, search that works offline, a contacts page and address book sync.](images/features-search-and-contacts.png)

On this page:

- [Search your mail](#search-your-mail)
- [What the search reads](#what-the-search-reads)
- [Filters](#filters)
- [Other results above your mail](#other-results-above-your-mail)
- [Why a search finds nothing](#why-a-search-finds-nothing)
- [Search on the mail server](#search-on-the-mail-server)
- [Search in the compose page](#search-in-the-compose-page)
- [Search in settings](#search-in-settings)

## Search your mail

<!-- image to add: search.png (The search window with a word typed in and a list of matching example messages below it.) -->

Search happens inside the main window. There is no pop-up. The results replace the mail list, in the same place.

1. Click the **Search** field in the top bar. Cmd+K or Cmd+F puts the cursor there too.
2. Type. The app searches as you type.
3. Use the up and down arrows to move through the results, and Enter to open one.
4. Press Escape once to clear the text. Press it again to leave the search and see your list as it was.

The top bar shows the count, such as **12 results**. A line above the list says how many it found and where, for example **12 found · All accounts · Searches only mail synced to this device**. The search reads at most 200 results. Past that, the line shows `200+`.

Press Cmd+Enter in the field to hand your words to the Assistant. See [The Assistant](assistant.md).

Each result shows the sender (for mail you sent, **Me →** the first recipient), the subject, a start of the text, and the folder and account. The words you searched for are highlighted.

The search covers the account of the view you are in. In a view that spans accounts (such as **All Inboxes**), it covers every account. In Drafts, the Outbox or Scheduled, it opens in **All Inboxes**. The account chip in the filters changes this.

## What the search reads

The app reads these parts of each message: the subject, the sender, the text of the body and the names of its labels. It does not read attachment contents.

How your words are read:

- Words can come in any order. Every word must be in the message, as a whole word or as part of one.
- Case does not matter.
- Words of three characters or more use a fast index. Shorter words (one or two characters) scan the subject, sender and body, which can be slower on a large mailbox.
- Put words in double quotes to keep a phrase together, as in *"quarterly report"*.
- A message with a label whose name matches your whole text also matches.
- Results are ordered by best match: messages that hold every word in the subject or sender come first, then the rest. Inside each group the newest message comes first.

The search box has no operators. Typing `from:sam` searches for those characters. Use the filters below.

## Filters

Click the **Search** field and a **Filters** row appears under the top bar. Each chip narrows the results:

| Chip | What it does |
| --- | --- |
| Account (**All accounts** or an address) | Limits the search to one account. |
| **Sender** | Opens a box (**Name or address**). It matches part of the From line, any case. Choose **Any sender** to clear it. |
| **Date** | **Any time**, **Today**, **Last 7 days**, **Last 30 days** or **This year**. |
| **Has attachments** | Only mail with attachments. |
| **Unread** | Only unread mail. |
| **Starred** | Only starred mail. |
| **Label** | **Any label**, or **Only** one label. |

Filters work with no text at all. For example, choose **Has attachments** and **Last 7 days** to list recent mail with files.

To keep a search, choose **Save as view** in the strip above the results. The view's editor opens with the conditions filled in from the search. See [Organizing mail](organizing-mail.md).

## Other results above your mail

When you type text and set no filter, short sections can appear above the mail results. Each shows up to 3 items.

- **Conversations**: your past Assistant conversations. A right-click menu can open or delete one.
- **Contacts**: people from your mail and address books. Their menu has **Compose**, **Show their mail** and **Copy address**.
- **Attachments**: files by name. Their menu has **Preview**, **Save as…** and **Open its mail**.
- **Actions**: app commands whose name holds your text. They are **Compose**, **New conversation**, **Go to Drafts**, **Mark all as read**, **Empty Trash**, **Empty Spam**, **Manage labels**, **Add account** and **Open Settings**.

## Why a search finds nothing

The search reads only mail synced to this computer. It does not ask the mail server. Older mail may not be here yet, depending on the account's sync range.

When nothing matches, the list says **No results for** your words, and explains that only synced mail was searched. It names the sync range when all your accounts share one. Two buttons help:

- **Ask Assistant to find it** hands your words to the Assistant.
- **Widen sync range** opens the account's settings. The **Sync range** choices are **Latest 500 per folder**, **Latest 2,000 per folder**, **Last 3 months** and **All**. A wider range downloads more mail.

If only filters are set and nothing matches, the list says **No mail matches the filters**.

## Search on the mail server

Not supported. The app never sends a search to your mail server, for the window or for the Assistant. Both search mail already on this computer. The Assistant's mail search tool and the search tool of the MCP server read the same local mail. To find older mail, widen the sync range as above.

This differs from what some mail apps do. Searches therefore stay on your computer, and they work offline.

## Search in the compose page

The compose page has a **Quote an email** picker with **Search mail**. It finds mail from every account so the Assistant can quote it. It belongs to the Assistant. Without a model set up, it finds nothing. After you add a model, it works. See [AI models](ai-models.md) and [Writing mail](writing-mail.md). The address fields have their own contact suggestions, which need no model.

## Search in settings

The Settings sidebar has a **Search settings** field. Type a word. The sidebar then lists only the pages with a title or setting that holds it, in the language of the app. It also finds an account by its email address. Clear the field to see every page again. See [Settings](settings.md).

The **Contacts** page has its own **Filter by name or address** field.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: search on a large real mailbox, and search on the mail server of a real provider.

## What next

- [Reading mail](reading-mail.md)
- [Organizing mail](organizing-mail.md)
- [The Assistant](assistant.md)
- [Accounts](accounts.md)
- [The docs index](README.md)
