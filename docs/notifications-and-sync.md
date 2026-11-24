# Notifications and sync

This page is for anyone who wants new mail to arrive on time and to know what the app does when the window is closed.

![A wall lists 14 things it can do for Mac integration, such as the menu bar icon, new mail notifications, Dock unread count, push sync and open at login.](images/features-mac-integration.png)

On this page:

- [How mail arrives](#how-mail-arrives)
- [Sync while the window is behind other apps](#sync-while-the-window-is-behind-other-apps)
- [Sync now](#sync-now)
- [The sync status in the window](#the-sync-status-in-the-window)
- [If sync is stuck](#if-sync-is-stuck)
- [Notifications](#notifications)
- [The menu bar icon](#the-menu-bar-icon)
- [Running in the background](#running-in-the-background)

## How mail arrives

Phygital Mail runs one background worker for each account. The worker keeps an up-to-date copy of your mail on this computer.

- IMAP accounts (push): the worker keeps the inbox open and waits. IDLE is the IMAP feature that lets the server tell the app about new mail at once. When the server pushes a change, the app syncs. It restarts the wait every 25 minutes. The app also syncs every folder at least every 5 minutes.
- No IDLE, or the connection blocks it: the app logs a warning and checks again every 5 minutes (IMAP) instead. A proxy that cuts the event stream is one cause.
- Other account types: Microsoft Graph and Gmail API accounts are checked about every minute. POP3 accounts are checked every 5 minutes. POP3 gives the app an inbox only, so such an account keeps its mail on this computer and its moves are local.
- After an error: the worker waits 2 seconds, then doubles the wait for each new failure, up to 5 minutes, and tries again.

A sync round also sends changes you made while offline (a move, a star) and works through the outbox. See [Writing mail](writing-mail.md).

New mail on the inbox arrives by push. Other folders catch up in the next full round.

## Sync while the window is behind other apps

When the window is not in front, the app syncs less to save work. Set this in **Settings**, **General**, **Startup and window**, **Background sync**:

- **Inbox only** (the default): while the window is behind another app, the worker syncs only the inbox of IMAP accounts. That is where new mail needs to arrive for a notification. The other folders catch up when you bring the window back.
- **All folders**: every folder keeps syncing.

A sync you start yourself with **Sync now** is never narrowed. It covers everything.

## Sync now

Four places start a sync at once:

- The folders menu (click the title above the list): right-click an account or folder and choose **Sync** with the account name. The last row of the menu, **Sync all now**, syncs every account.
- The menu bar icon: **Sync all accounts now**.
- The account's page in **Settings**: **Sync now**.
- The status card, with **Retry now**.

Local archives have no server and are skipped.

## The sync status in the window

The window tells you the state of your accounts in a few places:

- Next to the title above the list, **Syncing…** shows while mail is being fetched.
- A status chip reads **Synced · 5 minutes ago**. It sits in the sidebar footer, or at the right of the title bar when the sidebar is hidden. If you have an account but have never synced and nothing is wrong, no chip shows.
- When an account has a problem, a card appears between the top bar and the list. It reads **Sync status**, or **2 accounts need attention** when several are red. Click it to open the details: one block per account with the status, the reason and buttons.

A small dot on the account's icon shows the state: red is **Needs attention**, amber is **Retrying**.

What each status means:

| Status | What it means | What you can do |
| --- | --- | --- |
| **Synced** | The last round worked. | Nothing. |
| **Syncing…** | A round is running. | Wait. |
| **Retrying** (amber) | The last try failed. The app keeps retrying, and this usually clears up by itself. The reason says why, for example that it cannot find the server, cannot connect, or the server is not responding. A proxy problem says so. | **Retry now**. |
| **Sync failed** (red) | It has failed for 30 minutes or more. The text says when it started and the cause. | **Retry now**, **Check server settings**. |
| **Sign-in required** | An OAuth (browser) sign-in expired. New mail does not arrive. | **Sign in again**. The account catches up after that. |
| **The server refused the sign-in** | The server refused the browser sign-in. | Sign in again. If that does not help, open the mailbox on the web, check that IMAP access is on, and clear any security prompt. |
| **Password refused** (the word changes with the sign-in type, for example **App password refused**) | The server does not accept the saved one. | Use the button **Update** with that name. Syncing is paused until then. |
| **No saved Password** (same rule for the word) | The keychain has no password for the account. It may have been removed. | Enter it again. Syncing is paused until then. |
| **Keychain unavailable** | The system keychain cannot be opened. The app cannot read the password. | Unlock the keychain, then **Retry now**. |
| **Certificate problem** | The app cannot verify the server's certificate. The setup may have changed, or the network may be intercepting the connection. This does not fix itself. | Try another network, or use **Retry now** and **Check server settings**. |

## If sync is stuck

1. Open the status card and read the reason for the account.
2. If it says the network may be down, check your connection, and use **Retry now**.
3. If it says the sign-in expired or was refused, sign in again from the button on the card. See [Accounts](accounts.md).
4. If it names the keychain, unlock it and retry. See [Where your data lives](where-your-data-lives.md).
5. If it says the certificate cannot be verified, change network, then check the server settings.
6. If it says **Sync failed** and the server address or port may have changed, open the account's settings and check them.
7. If none of these helps, see [Troubleshooting](troubleshooting.md).

The raw error shows as a tooltip on the reason text.

## Notifications

A notification shows for a message when all of these are true:

1. **Notify about new mail** is on (**Settings**, **General**, **Notifications**). It is on by default.
2. The message arrived in an inbox folder. Mail that lands in other folders does not notify.
3. The Phygital Mail window is not the front window.
4. The sender is not blocked. Mail from a blocked sender is moved to Junk with no notification. See [Reading mail](reading-mail.md).
5. The system allows notifications for the app.

The app gathers new mail for one second per account, then sends one notification for each message.

**Show a preview in notifications** (on by default) puts the sender, the subject and the start of the text in the notification. With it off, the notification only says **New mail**.

### Click a notification

Clicking brings the window to the front and opens that message. In conversation view it opens the whole thread. If you click the same notification twice within five seconds, the second click is ignored.

### Sign-in code banners

A new sign-in code takes a banner instead of a normal notification when the preview is on and the menu bar icon is on. Only the newest code in a batch does. See [Reading mail](reading-mail.md#sign-in-codes-and-links).

### Turn notifications off

Turn off **Notify about new mail** in **Settings**, **General**, **Notifications**. Nothing is sent after that. The app still syncs. Whether notifications work at all also depends on macOS settings for the app. That part is not tested here.

First-time sync of a new account: whether it sends a flood of notifications is not tested.

## The menu bar icon

<!-- image to add: menu-bar.png (The menu bar icon opened, showing the unread count and a recent sign-in code.) -->

**Show icon in menu bar** in **General** (**Startup and window**) is on by default. The icon menu has:

- **Open Phygital Mail**
- **Compose**
- **Sync all accounts now**
- **Recent codes & links**: codes and sign-in links from the last 15 minutes. A code you click is copied. A link opens in your browser straight away, with no question. If nothing is there, it reads **No codes or links in the last 15 minutes**.
- **Hide menu bar icon**
- **Quit**
- **Quit and Stop Receiving**, which shows only under **Always keep receiving**.

If you hide the icon, sign-in code banners and the recent code list go away. Open the app from the Dock instead.

Two switches show the unread count:

- **Show the unread count in the menu bar** (off by default, shown while the icon is on). The number is the unread count of the inbox. The code says the number shows on macOS only.
- **Show the unread count on the app icon** (on by default). A badge on the Dock icon.

## Running in the background

The app is two processes. The window draws what you see. The engine (the backend) syncs mail, runs rules and sends notifications. Closing the window does not always stop the engine. **Background receiving** in **General** decides:

| Choice | What happens when you close the window |
| --- | --- |
| **Stop when the window closes** | The app quits, and the engine stops with it. Exception: an enabled rule set to run **In the background** keeps it running. |
| **Keep after closing, stop on quit** (default) | The window hides. After 5 minutes hidden, the window process exits to free memory. The engine and the menu bar icon stay and keep syncing and notifying. Reopening within 5 minutes is instant. Later is a normal start. Quit stops everything. |
| **Always keep receiving** | Quitting closes only the window. The engine stays. To stop it, use **Quit and Stop Receiving** in the menu bar icon menu. |

**Open at login** starts the app in the background after you log in. If you turned it off in macOS, the app says so and tells you to turn it on in the system settings.

> [!IMPORTANT]
> Phygital Mail sends scheduled mail only while it is running, in a window or in the background. If it is not running at the time, the message goes out the next time it starts.

If a download or import is running, a hidden window waits before it exits.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: macOS notification banners on a real mailbox, and a first sync of a large new account.

## What next

- [Accounts](accounts.md)
- [Troubleshooting](troubleshooting.md)
- [Reading mail](reading-mail.md)
- [The docs index](README.md)
