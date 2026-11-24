# Getting started

This page is for someone opening Phygital Mail for the first time.

- [Open the app](#open-the-app)
- [The first-run screens](#the-first-run-screens)
- [The main window](#the-main-window)
- [A five-minute first tour](#a-five-minute-first-tour)

## Open the app

Phygital Mail is a Mac app. You build it from source (see [Set up your computer](setup-computer.md)), then open `Phygital Mail.app` like any other app.

The first time it starts, it makes an encrypted disk image for your mail. The key is random and sits in your macOS Keychain, so you do not type a password. On an Apple M2 Max, opening the encrypted disk took about 0.6 seconds of that first start. Without the disk, the mail list showed after about 0.31 seconds. Opening the window again later took about 25 ms. The app used about 300 MB of memory in total, over 3 helper processes. The Assistant page starts only the first time you open it.

With no account yet, the app shows the first-run screen.

## The first-run screens

<!-- image to add: first-run.png (The first-run screen with the Phygital Mail promises on the left and the Email address field with the Continue button on the right.) -->

The first-run screen has two columns.

The left column shows the **Phygital Mail** name and the headline **Bring your mail in.** Below it is the line "A fast, private mail app with nothing between you and your mail server." Under it are four facts:

- **Encrypted by default.** Your mail lives in an encrypted disk on this Mac. This one shows on macOS only.
- **Straight to your server.** The app connects to your mail provider directly. You make no account with us.
- **Passwords stay in the system keychain.** Phygital Mail never writes them to a file or a log.
- **Powered by the AI you pick.** AI stays off until you choose a model, on your Mac or in the cloud. It gets only the message you work on.

The right column walks you through these steps.

1. **Your email address.** Type your address into **Email address**. The app recognizes the provider as you type and shows a badge such as **Recognized: Gmail**. Press **Continue**. You can also pick one of the six providers under **Or start with your provider**. **More providers** shows the rest, **Other mail server** sets up any server by hand, and **Import accounts…** loads an exported file.
2. **Sign in.** The next screen depends on the provider. Some ask for a password, an **App password** or an **Authorization code**. Gmail and Outlook can sign in through your browser. The app shows a short hint with steps when the provider needs an app password. [Accounts](accounts.md) covers every kind in detail.
3. **Set up servers manually** (optional). A collapsed section on the sign-in screen lets you type the server addresses yourself.
4. **Connect.** The app checks the connection step by step. It shows **Connecting…**, then one line per step, for example **Signed in to IMAP** and **Authenticated with SMTP**.
5. **Connected.** You see a check mark, your address and your folders. Fill in **Sender name** (the name recipients see). Under **How much mail to sync first**, the default is **Latest 500 per folder**. The inbox syncs first and gets the whole range; other folders start with fewer messages. Older mail loads when you scroll to it.
6. Press **Get started** to open the main window. Press **Add another account** to repeat the steps for a second address.

If sending does not pass the check, the app offers **Add anyway (receive only)**. The account then receives mail but cannot send until you fix sending in the account settings.

Later, you add accounts from the **Add account** button in the app (see [Accounts](accounts.md)). There the same steps open in a dialog titled **Add account** instead of a full screen.

> [!NOTE]
> The first-run screen also has an **Import accounts…** button. It adds accounts from a file made by the export in account settings. The file has no passwords, so each imported account asks you to sign in again.

## The main window

![The main window with the icon rail on the left, the mail list in the middle and a message open in the reader.](images/main-window.png)

The main window has three parts.

- **The icon rail.** A narrow column on the left. From top to bottom it has **Mail** (All Inboxes, shown as the app logo), **Sent**, **Drafts**, **Starred**, **Junk**, **Trash**, **Contacts** and **Assistant**. At the bottom is **Settings**. Sent, Drafts, Junk and Trash open that folder of the account you are in. You can hide Starred, Junk, Contacts and Assistant in **Settings › General › Side menu**. You choose light or dark in **Settings › General › Appearance**.
- **The mail list.** Next to the rail. A menu under the title lets you switch between **All Inboxes**, each account's inbox, **Folders**, **Views**, **Labels** and **Other folders**. At the bottom of that menu are **Add account** and **Sync all now**.
- **The reader.** It shows the message you pick. The message body is a web page inside the window. The list, rail and settings use native Mac controls.

When a newer version is known, an **Update Available** card appears above Settings. See [Updates](updates.md) for what that means in this build.

Sync status shows how each account is doing: **Synced**, **Syncing…**, **Sync failed** or **Sign-in required**. If an account stops, **Retry now** and **Check server settings** appear in the status.

Keyboard shortcuts found in the code:

| Keys | What they do |
|---|---|
| ⌘K | Open search |
| ⌘F (in the mail list) | Open search |
| ⌘[ and ⌘] | Go back and forward |
| E | Archive the selected message |
| U | Mark it read or unread |
| S | Star or unstar it |
| Delete, Backspace or # | Move it to the trash |
| ⌘S and ⌘P (in the reader) | Save and print the open message |

## A five-minute first tour

1. Add one account as described above. Wait for **Connected**.
2. Open **Mail**. Pick a message. Read it in the reader.
3. Press S on a message to star it. Click **Starred** in the rail to see it.
4. Press ⌘K and type a word from a message. Search covers only mail synced to this computer. See [Search](search.md).
5. Open **Compose** from the app menu (the **Phygital Mail** menu at the top of the window) and write a short message to yourself. See [Writing mail](writing-mail.md).
6. Open **Assistant** in the rail. AI is off until you add a model. See [AI models](ai-models.md) and [Assistant](assistant.md).
7. Open **Settings** and look through the pages. See [Settings](settings.md).

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: signing in to a real provider such as Gmail or Outlook.

## What next

- [Accounts](accounts.md): every account kind and how to fix a failed connection.
- [Reading mail](reading-mail.md): the reader and the mail list.
- [How it works](how-it-works.md): what runs behind the window.
- [The docs index](README.md)
