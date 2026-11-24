# Frequently asked questions

This page is for anyone with a quick question about Phygital Mail.

Contents: [The basics](#the-basics), [Your data and safety](#your-data-and-safety), [Compatibility](#compatibility), [Running it](#running-it), [Passwords and keys](#passwords-and-keys), [Still have a question?](#still-have-a-question), [What we tested](#what-we-tested)

## The basics

<details><summary><b>What is Phygital Mail?</b></summary>

A private, local-first mail app for the Mac with a built-in AI Assistant. Your mail is stored on your computer, and you decide what the Assistant may see and do. It also runs an MCP server so other AI apps can read mail and write drafts. See [How it works](how-it-works.md).

</details>

<details><summary><b>Is it free?</b></summary>

Yes. The code is free software under the GNU Affero General Public License 3.0 (AGPL-3.0). You may use, study and change it under that licence. It is based on Godwit, which is under Apache-2.0. **Settings › About** shows both. The AI model service you connect may charge its own fees.

</details>

<details><summary><b>Do I need to code?</b></summary>

No. You add an account, read and write mail, and talk to the Assistant in plain words. Plugins and scripts are optional. See [Getting started](getting-started.md).

</details>

<details><summary><b>Is it affiliated with Godwit or any mail provider?</b></summary>

No. It is a fork of the open source app Godwit, and the project notice credits the Godwit Authors. Nothing in the code ties it to any mail provider. Provider names appear only so the app can detect their settings. See [Accounts](accounts.md).

</details>

<details><summary><b>Which languages does it speak?</b></summary>

The screens come in 15 languages: English (the default), German, Spanish, French, Italian, Japanese, Korean, Dutch, Polish, Portuguese, Russian, Turkish, Vietnamese, Simplified Chinese and Traditional Chinese. See [Languages](languages.md).

</details>

<details><summary><b>Where do I report a bug?</b></summary>

Open **Settings › About** and choose **Report an issue**. It opens a GitHub issue with details that the app has masked. Read it before you send, because issues on GitHub are public. See [Troubleshooting](troubleshooting.md).

</details>

<details><summary><b>Where do I report a security problem?</b></summary>

Use a private GitHub security advisory on `Phygital-Brain/phygital-mail`, not a public issue. See [Safety](safety.md).

</details>

## Your data and safety

<details><summary><b>Does it send my data anywhere?</b></summary>

Only where you point it. It talks to your mail provider and the AI model service you pick. Remote images load only when you allow them. It also asks GitHub if a new version exists. See [Privacy](privacy.md).

</details>

<details><summary><b>Where is my mail stored?</b></summary>

On your Mac, in an encrypted disk image called `Mail.sparsebundle`, in `~/Library/Application Support/Phygital Mail`. For IMAP accounts the server still holds the mail too. See [Where your data lives](where-your-data-lives.md).

</details>

<details><summary><b>Is my mail encrypted?</b></summary>

On the drive, yes: AES-256 with a random key kept in the macOS Keychain. The limit is that any program running as you can read that key. See [Threat model](threat-model.md).

</details>

<details><summary><b>What can the AI not do?</b></summary>

It cannot send mail. The Assistant writes drafts, and you send from the compose page. Actions that send data out need your approval. Other AI apps connected over MCP can read mail and write drafts, and sending is behind the **Send through MCP** setting. See [Assistant](assistant.md).

</details>

<details><summary><b>What does the AI see?</b></summary>

The text a feature sends to the model, such as the message you ask about. **Mask before sending to the cloud** is on by default and swaps sensitive values for placeholders. Apple Intelligence runs on your Mac. See [Privacy](privacy.md).

</details>

<details><summary><b>Can the AI send mail without asking me?</b></summary>

No, not by default. **Send through MCP** is set to **Confirm each time**, and you answer in the Phygital Mail window. It has a **Send directly** level, which the app warns about. See [Tools](tools.md#the-send-through-mcp-setting).

</details>

<details><summary><b>Can I undo a change?</b></summary>

Some changes, yes. Send has a 10-second **Undo**, permanent delete has a 10-second window, and Trash holds deleted mail. Emptying Trash cannot be undone. See [Undo and backups](undo-and-backups.md).

</details>

<details><summary><b>Has it had a security audit?</b></summary>

No. There was no outside audit. There was one code review on 2026-11-23 with open findings. A scan of the code libraries (`govulncheck`, 2026-11-24) found no known vulnerabilities. See [Threat model](threat-model.md).

</details>

<details><summary><b>Can another program approve the Assistant's cards for me?</b></summary>

No. Only the Phygital Mail window can answer approval cards, approve an MCP send, or grant a plugin or MCP server. A program using the Local API with full access cannot. One gap stays open: a program running as you can read `ui-token` and connect as the window. See [Safety](safety.md).

</details>

<details><summary><b>Do websites know when I open a message?</b></summary>

No, not through remote images by default. They ask first, and tracking pixels are always blocked. See [Reading mail](reading-mail.md).

</details>

## Compatibility

<details><summary><b>Which AI apps work with it?</b></summary>

Apps that speak MCP can connect. **Settings** names Claude and Codex as local AI apps, and you can copy the configuration for any other app. Only those two names appear in the settings text. See [Connect your AI](connect-your-ai.md).

</details>

<details><summary><b>Which AI models can the Assistant use?</b></summary>

The model presets include ChatGPT, Anthropic, Grok, a local gateway, Apple Intelligence and **Other service**. Which ones work for you depends on your account. See [AI models](ai-models.md).

</details>

<details><summary><b>Which mail accounts work?</b></summary>

The code has backends for IMAP, SMTP, POP3, JMAP, Exchange, Microsoft Graph and Gmail. JMAP, POP3, Exchange (EWS), Microsoft Graph and Gmail API accounts are off until you turn them on in **Settings › Beta**. Only fake servers were tested. Real mailboxes are not tested. See [Accounts](accounts.md).

</details>

<details><summary><b>Does it work on Windows, Linux or iPhone?</b></summary>

Not supported. This guide covers the Mac only, because the locked folder code is for macOS. See [Limits](limits.md).

</details>

<details><summary><b>Which Macs does it need?</b></summary>

It was tested on macOS 27.2 on an Apple M2 Max. The build described in the repository is for Apple Silicon. Other Macs were not tested. See [Setup on your computer](setup-computer.md).

</details>

## Running it

<details><summary><b>How do I update?</b></summary>

The app checks GitHub Releases for a new version and offers to install it. It installs only updates signed with our key. You can also build again from newer code. See [Updates](updates.md).

</details>

<details><summary><b>How do I remove it?</b></summary>

Quit the app, delete the app, delete `~/Library/Application Support/Phygital Mail`, and delete the Keychain items with service `phygital-mail` and `phygital-mail-vault`. See [Privacy](privacy.md).

</details>

<details><summary><b>Is it fast to start?</b></summary>

Yes. On an Apple M2 Max, the mail list shows about 0.31 s after launch without the encrypted disk, and opening the disk adds about 0.6 s. Reopening the window takes about 25 ms. Memory is about 300 MB over all processes. See [How it works](how-it-works.md#how-fast-and-how-big-it-is).

</details>

<details><summary><b>Why is something still running after I close the window?</b></summary>

That is the engine. The window and the engine are two processes. Closing the window can leave the engine running in the background so mail keeps arriving. See [Notifications and sync](notifications-and-sync.md).

</details>

<details><summary><b>How does new mail arrive?</b></summary>

By push. The app keeps an IMAP IDLE line open on the inbox, so the server tells it at once. See [Notifications and sync](notifications-and-sync.md).

</details>

<details><summary><b>Can I run it for scripts and other apps?</b></summary>

Yes, through the Local API, which is off by default. Turn on **Allow external apps and scripts** only if you trust what runs on your computer. See [Connect your AI](connect-your-ai.md).

</details>

## Passwords and keys

<details><summary><b>Where are my mail passwords?</b></summary>

In the macOS Keychain, under the service `phygital-mail`. They are not in the mail database. See [Where your data lives](where-your-data-lives.md).

</details>

<details><summary><b>What is the locked folder key?</b></summary>

A random key that opens the encrypted disk image. It lives in the Keychain under `phygital-mail-vault`. Without it the image cannot be opened. See [Undo and backups](undo-and-backups.md).

</details>

<details><summary><b>Does the app ask for a password to open my mail?</b></summary>

No. It reads the key from the Keychain on its own, so you type nothing. That also means other programs running as you can read it. See [Safety](safety.md).

</details>

<details><summary><b>What if I lose the Keychain key?</b></summary>

The locked folder cannot be opened and the data inside is not recoverable by the app. Mail on the server is the way back for IMAP accounts. Back up the key with the image. See [Undo and backups](undo-and-backups.md).

</details>

<details><summary><b>Does the app keep API keys for AI services?</b></summary>

Yes, in the macOS Keychain, not in the app's files. See [AI models](ai-models.md#where-your-keys-are-kept).

</details>

## Still have a question?

<details><summary><b>Can I hide buttons in the side rail?</b></summary>

Yes, some. **Settings › General › Side menu** hides **Starred**, **Junk**, **Contacts** or **Assistant**. **Mail**, **Sent**, **Drafts**, **Trash** and **Settings** always show. A folder button is greyed when the account has no such folder. See [Settings](settings.md).

</details>

<details><summary><b>Where do I look next?</b></summary>

Start at [the docs index](README.md), then try [Troubleshooting](troubleshooting.md) and the [Glossary](glossary.md). If the answer is missing, use **Report an issue** in **Settings › About**.

</details>

<details><summary><b>What does the app not do?</b></summary>

It has no outside audit, was tested only on fake servers, and cannot protect against programs running as you. See [Limits](limits.md) and [Roadmap](roadmap.md).

</details>

## What we tested

We tested macOS 27.2 on Apple M2 Max, Phygital Mail 0.1.0, on 2026-11-24, with fake mail servers only. Each answer comes from the code, the screen texts, or the page it links to.

We did not test a real mailbox, Intel Macs, or any system other than macOS.

## What next

- [Getting started](getting-started.md)
- [Safety](safety.md)
- [Troubleshooting](troubleshooting.md)
- [The docs index](README.md)
