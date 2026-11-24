# Troubleshooting

This page is for anyone whose Phygital Mail does not do what they expect. Find the place where it fails below. The texts in quotes are the exact messages from the app.

## Contents

- [Install and first start](#install-and-first-start)
- [The locked folder](#the-locked-folder)
- [Adding an account and sign-in](#adding-an-account-and-sign-in)
- [Sync and new mail](#sync-and-new-mail)
- [Sending and the outbox](#sending-and-the-outbox)
- [The Assistant and models](#the-assistant-and-models)
- [Connected AI apps](#connected-ai-apps)
- [Plugins](#plugins)
- [Still stuck?](#still-stuck)
- [What we tested](#what-we-tested)

## Install and first start

**The window does not open.**

- Why: the app could not open its data. Check the locked folder first (next section).
- Fix: read the next section. The app prints its start-up errors on a line that begins `phygital-mail:`. This is shown when you start the command from a terminal. How Finder shows it is not tested.

**"Phygital Mail's background process stopped unexpectedly. Open Phygital Mail again to restart it."**

- Why: the background process (the part that holds your accounts and syncs mail) quit.
- Fix: open Phygital Mail again. It restarts the process.

**"Phygital Mail {version} is running in the background, started with phygital-mail --headless; this is Phygital Mail {version}. Stop it, then open Phygital Mail again."**

- Why: an older background process, started with `--headless`, is still running and has another version than the window.
- Fix: stop that process, then open the app again. See the [command-line flags](settings.md#command-line-flags).

**The menu bar icon is missing.**

- Why: **Show icon in menu bar** is off. Sign-in code banners and recent codes need the icon.
- Fix: turn it on in **General**. Without it, open the app from the Dock.

**Open at login does not work.**

- What you see: "Login startup is off for Phygital Mail in your system's settings; turn it back on there"
- Why: you turned the login item off in the system settings. The app does not turn it back on.
- Fix: turn it on in the system settings.

## The locked folder

On a Mac, the app keeps all its data in one encrypted disk image. A random key opens it, and the key is in your Keychain. If the Keychain does not give the key, the folder stays closed. See [Where your data lives](where-your-data-lives.md).

> [!IMPORTANT]
> Never delete the disk image or the Keychain key to "fix" a problem. The app never makes a new key over an existing image, because the mail in it would be unreachable for good. Mail that you read from a mail server is still on that server. Deleting nothing is always safe.

**"locked folder: Mail.sparsebundle exists but its key is not in the Keychain"** (the message shows the full path of the image)

- Why: the image is there, but the Keychain item for it is not. The item is named `phygital-mail-vault`. Check another Mac, another keychain, or a removal.
- What it means for your mail: mail on your mail server is safe. A fresh copy of the app can download it again when you add the account. Mail that exists only in the image, such as a **Local archive** or drafts and settings, stays in the image and cannot be read without the key.
- Fix: open Keychain Access and search for `phygital-mail-vault`. If you have a backup of your login keychain, restore the item from it. Leave the image where it is. Ask for help in GitHub Issues if the item is gone.

**"locked folder: read the key from the Keychain: ..."**

- Why: the Keychain refused or could not answer. Check that it is unlocked.
- Fix: unlock your login keychain, or log out and in again. Then open the app.

**"locked folder: store the key in the Keychain: ..."**

- Why: on the very first start, the app could not save its new key.
- Fix: unlock the login keychain, then open the app again.

**"locked folder: create: ..."** and **"locked folder: open: ..."**

- Why: the macOS disk tool `hdiutil` failed to make or open the image. The end of the message holds the tool's own error text.
- Fix: check free space on your disk. Then open the app again. If it keeps failing, send the full message to GitHub Issues.

**"locked folder: the image did not mount"**

- Why: the open command ended without a mounted folder.
- Fix: open the app again. If it stays, send the message to GitHub Issues.

## Adding an account and sign-in

**"Enter a full email address."**

- Why: the address is not complete. Fix: type the full address, such as `you@example.com`.

**"IMAP sign-in failed: ..."** or **"SMTP authentication failed: ..."**

- Why: the server refused the sign-in. The reason after the colon says why: wrong password, server not found, timed out, or encrypted connection failed.
- Fix: follow the hint under the message. Check the password, the server address, the port and the encryption. A port is a number from 1 to 65535, such as 993 or 465. Some providers need an app password or an authorization code and not your normal password. The app says so when it recognizes the provider.

**"The server settings are wrong: ..."**

- Fix: open **Set up servers manually** and check the server address, port and encryption.

**"Couldn't connect"** with "can't reach the proxy", "the proxy refused the connection" or "proxy authentication failed"

- Why: your **Network proxy** setting blocks the connection.
- Fix: check the proxy in **General**, or choose **No proxy** to test.

**"Sending didn't pass, so this account will only receive mail and can't send."**

- Why: the receive check passed and the send check failed. You can choose **Add anyway (receive only)**.
- Fix: fix the server settings or the password later. Then open the account's settings and click **Check sending again**.

**"This address is already added. To sign in again, open it in Settings › Accounts."**

- Fix: open the account in Settings and sign in again there.

**"Sign-in did not finish"** (shown in the browser) or "the browser sign-in expired"

- Fix: go back to Phygital Mail and try again. Use **Open the browser again** if you closed the page.

**"Spaces, line breaks or zero-width characters detected."**

- Why: you copied hidden characters with the password. Fix: click **Remove whitespace**.

**JMAP, Exchange, POP3, Graph or Gmail API is not in the list.**

- Why: these are experimental and off by default. Fix: turn them on in **Beta**.

## Sync and new mail

The sync status shows in the main window. It reads **Synced**, **Syncing…**, **Sync failed** or **Sign-in required**.

**"Sign-in required"** or **"Sign-in expired"**

- What you see: "The sign-in expired, so this account stopped syncing and new mail is not arriving. Sign in again and it catches up."
- Why: a browser sign-in token ran out.
- Fix: open the account's settings and sign in again. Mail on this computer stays readable and searchable. Mail you write waits in the outbox until you sign in.

**"No saved {password}"**

- Why: the Keychain has no password for this account. Syncing is paused.
- Fix: enter the password again in the account's settings.

**"{password} refused"**

- Why: the server does not accept the saved password. Check whether it changed or expired.
- Fix: update it in the account's settings.

**"Keychain unavailable"**

- Why: the system keychain cannot be opened. Fix: unlock it, then click **Retry now**.

**"Certificate problem"**

- Why: the encrypted connection to the server failed its check. Fix: check the server address and port. If it stays, report it in GitHub Issues with the exact message.

**"Retrying"** with a reason such as "Cannot find the server ..." or "... is not responding"

- Why: the network or server is down for now. The app keeps retrying until the network or server answers.
- Fix: check your network. If it stays, check the server address and port. Click **Retry now** or **Sync all now**.

**New mail arrives late.**

- Why: new Inbox mail normally arrives by IMAP IDLE, where the server pushes a notice. If the window is behind another app, **Background sync** set to **Inbox only** syncs only the Inbox, and other folders catch up when you come back. If **Background receiving** is **Stop when the window closes**, closing the window stops receiving.
- Fix: set **Background receiving** to **Keep after closing, stop on quit** or **Always keep receiving**. Use **Sync now** to test.

**No notifications.**

- Fix: check **Notify about new mail** in **General**, and check the system notification settings for the app.

## Sending and the outbox

Mail you send waits 10 seconds so you can undo it. Then it moves through these states: **Waiting to send**, **Sending**, **Sent, waiting to file in Sent**.

**"Sending has started and can no longer be undone."**

- Why: the 10 seconds are over. Fix: none. Ask the recipient, or wait.

**"Sending failed"** with a reason

- "The server refused the recipient {address}": the address is wrong or blocked. Edit the mail and fix the address.
- "The server refused the sender address": the sender address is not allowed on this account. Check the sender or the account.
- "The message is too large": reduce the attachments. The limit is 25 MB.
- "The server refused the message": the server rejected the content. Edit and send again.
- "Queued too long and not sent": the app could not reach the server for a long time. Click **Send again** when you are online.

**"Not sure it was sent"**

- Why: the server did not clearly answer.
- Fix: look in the Sent folder on the server first. Then choose **Confirm sent**, **Send again** or **Discard**.

**"Retrying (next at ...)"**

- Fix: wait, or click **Retry now**. **Edit** brings the draft back.

**The account cannot send.**

- Why: check whether it is **Receive only**. Fix: see [Adding an account and sign-in](#adding-an-account-and-sign-in).

**"This draft still holds a placeholder that stood in for private information. Replace it with the real text before sending."**

- Why: a masking placeholder from the Assistant is still in the text. Fix: type the real text.

**"A link in this draft points to an email that is no longer available. Replace the link before sending."**

- Fix: replace the link.

**"Extension ... blocked sending: ..."**

- Why: a plugin that checks mail before sending refused it. Fix: read the reason, then edit the mail or disable the plugin.

## The Assistant and models

**"No model is set up. Add a model service in Settings."**

- Fix: open **Models** and add a service. See [AI models](ai-models.md).

**"The model service rejected the API key."** or **"API key rejected (401/403)"**

- Fix: enter a valid key in the service's settings, then use **Test connection**.

**"The selected model was not found. Choose another in Settings."**

- Fix: pick another model, or use **Refresh list** in the service.

**"The model service is limiting requests. Try again later."**, **"The model service is unavailable."**, **"The response stopped before it finished."**

- Why: the service is busy or down. Fix: try again later.

**"Your ChatGPT plan's usage limit is reached"**

- Fix: wait for the plan to reset, or use another service.

**"Privacy masking blocked this request: it contains {category}"**

- Why: a category is set to **Block** in **Privacy masking**.
- Fix: remove the value from the text, or change the category to **Mask**.

**"Assistant is still responding. Wait for it or stop it first."**

- Fix: wait, or stop the answer.

**Summaries, translation or labels do nothing.**

- Why: the feature is off, or there is no model. Fix: turn on **Mail summaries**, check **Models**, and use **Test connection**. The **Models** page shows an alert when the generate model cannot connect.

**"The translation plugin is not running."**

- Fix: enable the plugin in **Plugins**, or translate with the model again.

**"Download these languages for translation in System Settings..."**

- Why: system translation needs the languages installed. Fix: follow the path in the message.

## Connected AI apps

**"Phygital Mail is not running, or its Local API is off"**

- This is printed by `phygital-mail mcp`, with a reason in brackets.
- Why: the app is not open, or **Allow external apps and scripts** is off.
- Fix: open Phygital Mail. Open **AI apps** and turn on **Allow external apps and scripts**. Then start the AI app again.

**"phygital-mail mcp: lost the connection to Phygital Mail (it quit or restarted)"**

- Fix: open the app again, then restart the AI app.

**"Connected {app}. Restart it to use Phygital Mail."**

- Fix: restart that app. A new session picks up the connection.

**"sending through MCP is off; ..."**

- Why: **Send through MCP** is **Not allowed**. Fix: change it only if you trust the AI app. See [Connect your AI](connect-your-ai.md).

**"Phygital Mail cannot ask you to confirm right now: no Phygital Mail window is open and it cannot show a notification."**

- Fix: open the Phygital Mail window, then ask again.

**"too many sends are waiting for the user in Phygital Mail; ..."**

- Fix: answer the waiting confirmations. At most 5 can wait, and each goes stale after 10 minutes.

**An approval card or an MCP send waits and nothing happens.**

- Why: only the Phygital Mail window can answer approval cards and MCP sends. A script or program that uses the Local API, even with full access, cannot.
- Fix: open the Phygital Mail window and answer there.

**"The draft is open in a compose window in Phygital Mail; the user can send it there."**

- Fix: send it from the window yourself.

## Plugins

**"Needs approval"**

- Fix: open the plugin, read its permissions, and choose **Allow and enable** if you accept.

**"The plugin quit unexpectedly. Try again."**, **"The plugin did not answer in time. Try again."**

- Why: the plugin crashed or is slow. After 3 failed calls in a row, the app disables the plugin.
- Fix: enable it again, or contact its author.

**"The plugin answered in a way Phygital Mail cannot use. Contact its author."**

- Fix: update the plugin or remove it.

**"Can't read the plugin directory right now"**

- Why: no connection to the plugin directory. Installed plugins are not affected. Fix: click **Retry**.

**"The downloaded file does not match the plugin directory; it was discarded."** and **"The plugin directory's signature is wrong; it was not used."**

- Why: the check of the download failed. Fix: try again later. Do not install the file by hand.

**"Phygital Mail's plugin directory no longer trusts this file."**

- Fix: uninstall the plugin.

## Still stuck?

Open an issue at [github.com/Phygital-Brain/phygital-mail/issues](https://github.com/Phygital-Brain/phygital-mail/issues). The **Report an issue** link on the **About** page opens the same place. Write the exact message you saw and the steps before it. Do not paste passwords, API keys or private mail.

## What we tested

We tested macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, on 2026-11-24, with fake mail servers only. The messages in quotes come from `internal/i18n/en.json` and the code, and we made most failures on purpose with fake servers.

We did not test failures that only a real provider produces, such as rate limits, a locked account, or a server that changes its certificate.

## What next

- [Where your data lives](where-your-data-lives.md)
- [Undo and backups](undo-and-backups.md)
- [FAQ](faq.md)
- [The docs index](README.md)
