# Frequently asked questions

This page is for anyone with a quick question about Phygital Mail. You get a short answer and a link to the page that covers it.

## The basics

<details><summary><b>What is Phygital Mail?</b></summary>

A private, local-first mail app for the Mac with a built-in AI Assistant. Your mail is stored on your computer, and you decide what the Assistant may see and do. It also runs an MCP server so other AI apps can read mail and write drafts. See [How it works](how-it-works.md).

</details>

<details><summary><b>Is it free?</b></summary>

The code is released under the GNU Affero General Public License 3.0 (AGPL 3.0), a free software licence. You may use, study and change it under that licence. The AI model service you connect may charge its own fees. Note: the first-run screen and **Settings › About** still say Apache-2.0. The `LICENSE` file in the repository is the one that counts.

</details>

<details><summary><b>Do I need to code?</b></summary>

No. You add an account, read and write mail, and talk to the Assistant in plain words. Plugins and scripts are optional. See [Getting started](getting-started.md).

</details>

<details><summary><b>Is it affiliated with Godwit or any mail provider?</b></summary>

It is a fork of the open source app Godwit, and the project notice credits the Godwit Authors. Nothing in the code ties it to any mail provider. Provider names appear only so the app can detect their settings. See [Accounts](accounts.md).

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

Only where you point it. It talks to your mail provider, the AI model service you pick, GitHub for update checks, and remote images only when you allow them. See [Privacy](privacy.md).

</details>

<details><summary><b>Where is my mail stored?</b></summary>

On your Mac, in an encrypted disk image called `Mail.sparsebundle`. For IMAP accounts the server still holds the mail too. See [Where your data lives](where-your-data-lives.md).

</details>

<details><summary><b>Is my mail encrypted?</b></summary>

On the drive, yes: AES-256 with a random key kept in the macOS Keychain. Any program running as you can read that key. See [Threat model](threat-model.md).

</details>

<details><summary><b>What can the AI not do?</b></summary>

The Assistant cannot send mail: you send from the compose page. Actions that send data out need your approval. Other AI apps connected over MCP can read mail and write drafts, and sending is behind the **Send through MCP** setting. See [Assistant](assistant.md).

</details>

<details><summary><b>What does the AI see?</b></summary>

The text a feature sends to the model, such as the message you ask about. **Mask before sending to the cloud** is on by default and swaps sensitive values for placeholders. Apple Intelligence runs on your Mac. See [Privacy](privacy.md).

</details>

<details><summary><b>Can the AI send mail without asking me?</b></summary>

Not by default. **Send through MCP** is set to **Confirm each time**. It has a **Send directly** level, which the app warns about. See [Connect your AI](connect-your-ai.md).

</details>

<details><summary><b>Can I undo a change?</b></summary>

Some changes, yes. Send has a 10-second **Undo**, permanent delete has a 10-second window, and Trash holds deleted mail. Emptying Trash cannot be undone. See [Undo and backups](undo-and-backups.md).

</details>

<details><summary><b>Has it had a security audit?</b></summary>

No outside audit. There was one code review on 2026-11-23 with open findings. See [Threat model](threat-model.md).

</details>

<details><summary><b>Do websites know when I open a message?</b></summary>

Not through remote images by default. They ask first, and tracking pixels are always blocked. See [Reading mail](reading-mail.md).

</details>

## Compatibility

<details><summary><b>Which AI apps work with it?</b></summary>

Apps that speak MCP can connect. **Settings** names Claude and Codex as local AI apps, and you can copy the configuration for any other app. Only those two names appear in the settings text. See [Connect your AI](connect-your-ai.md).

</details>

<details><summary><b>Which AI models can the Assistant use?</b></summary>

The model presets include ChatGPT, Anthropic, Grok, a local gateway, Apple Intelligence and **Other service**. Which ones work for you depends on your account. See [AI models](ai-models.md).

</details>

<details><summary><b>Which mail accounts work?</b></summary>

The code has backends for IMAP, SMTP, POP3, JMAP, Exchange, Microsoft Graph and Gmail. POP3 is experimental and off until you turn it on in **Settings**. Only fake servers were tested, so a real mailbox may behave differently. See [Accounts](accounts.md).

</details>

<details><summary><b>Does it work on Windows, Linux or iPhone?</b></summary>

This guide covers the Mac only. The locked folder code is for macOS. See [Limits](limits.md).

</details>

<details><summary><b>Which Macs does it need?</b></summary>

It was tested on macOS 27.2 on an Apple M2 Max. The build described in the repository is for Apple Silicon. Other Macs were not tested. See [Setup on your computer](setup-computer.md).

</details>

## Running it

<details><summary><b>How do I update?</b></summary>

You update by building the app again from a newer version of the code. A build from this repository has no update feed, so it never updates itself. See [Updates](updates.md).

</details>

<details><summary><b>How do I remove it?</b></summary>

Quit the app, delete the app, delete `~/Library/Application Support/Phygital Mail`, and delete the Keychain items with service `phygital-mail` and `phygital-mail-vault`. See [Privacy](privacy.md).

</details>

<details><summary><b>Is it fast to start?</b></summary>

About 1.2 seconds on an Apple M2 Max. About 0.6 s of that is opening the encrypted disk. Reopening the window takes about 22 ms. See [How it works](how-it-works.md).

</details>

<details><summary><b>Why is something still running after I close the window?</b></summary>

The window and the engine are two processes. Closing the window can leave the engine running in the background so mail keeps arriving. See [Notifications and sync](notifications-and-sync.md).

</details>

<details><summary><b>How does new mail arrive?</b></summary>

The app keeps an IMAP IDLE (push) line open on the inbox, so new mail shows at once. See [Notifications and sync](notifications-and-sync.md).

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

Mail passwords and MCP server values go to the Keychain. Where model service keys go was not confirmed here. See [AI models](ai-models.md).

</details>

## Still have a question?

<details><summary><b>Where do I look next?</b></summary>

Start at [the docs index](README.md), then try [Troubleshooting](troubleshooting.md) and the [Glossary](glossary.md). If the answer is missing, use **Report an issue** in **Settings › About**.

</details>

<details><summary><b>What does the app not do?</b></summary>

It has no outside audit, was tested only on fake servers, and cannot protect against programs running as you. See [Limits](limits.md) and [Roadmap](roadmap.md).

</details>

## What next

- [Getting started](getting-started.md)
- [Safety](safety.md)
- [Troubleshooting](troubleshooting.md)
- [The docs index](README.md)
