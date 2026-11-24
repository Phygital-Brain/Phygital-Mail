# Privacy

This page is for anyone who wants to know what leaves their Mac and what stays.

Contents: [What leaves your computer](#what-leaves-your-computer), [Encryption at a glance](#encryption-at-a-glance), [What is kept](#what-is-kept), [What the AI sees and masking](#what-the-ai-sees-and-masking), [Logs](#logs), [Deleting everything](#deleting-everything), [What we tested](#what-we-tested)

## What leaves your computer

- **Mail server traffic.** The app talks to your mail provider to read and send mail. That is its job.
- **The AI model you pick.** Assistant and the other AI features send text to the model service you choose. Apple Intelligence and system translation run on the Mac and send nothing out. With no model set up, nothing goes to a model.
- **Update checks.** The app asks GitHub for the latest release, about a minute after start and then every 6 hours. GitHub sees your IP address, as with any download. No account and no mail data are sent. You can turn off automatic checks in the update window. See [Updates](updates.md).
- **Remote images.** Loaded only when you allow it. The default is **Ask each time**. Tracking pixels are always blocked.
- **Sender logos and avatars.** Loading them may contact the sender's website and Gravatar. They follow the **Remote images** setting.
- **Sender checks.** Only public DNS questions for DKIM keys and DMARC policy. No message text.
- **Recognition model download.** If you turn on the recognition model in privacy masking, the app downloads its files (39 MB) from Hugging Face, or its mirror.
- **Plugin traffic.** A plugin that sends data out needs your approval and the card names the host. A native plugin is not limited: see [Safety](safety.md).

![A beige panel reads stays with you, and a dark panel says your mail only leaves for your mail server, an AI you add and images you allow, with no analytics and no cloud copy.](images/local.png)

The code review found no analytics or tracking code. The review read the code. It did not capture network traffic.

## Encryption at a glance

- Your mail data sits in an encrypted disk image (AES-256) with a random key in the Keychain.
- Mail account passwords sit in the Keychain.
- Mail in transit uses the TLS settings of your account (for example IMAP 993 TLS). The code has no `InsecureSkipVerify`.
- The key can be read by any program running as you: [Threat model](threat-model.md).

![A blue panel reads AES 256 and a lock, with the line: your mail, locked in an encrypted disk on Mac, and a beige panel that says the key is in the Keychain and the disk is closed when you quit.](images/encryption.png)

## What is kept

The data folder is `~/Library/Application Support/Phygital Mail/Mail` (the opened locked folder).

![Two panels compare a message you see with the same message as the AI sees it, where the phone number, card number, code and email name are swapped for the labels PHONE, BANK_CARD, CODE and EMAIL.](images/masking.png)

| Item | Where | Who can read it |
| --- | --- | --- |
| `mail.db` (SQLite database: messages, accounts, settings) | Locked folder | You and programs running as you while the app runs; nobody without the key when it is shut |
| `cache` (attachments, images, recognition model files) | Locked folder | Same |
| `outbox` (mail waiting to send) | Locked folder | Same |
| `drafts` | Locked folder | Same |
| `api-token` (for the Local API, written only when it is on) | Data folder, permission 0600 | Programs running as you |
| `ui-token` | Data folder, permission 0600 | Programs running as you |
| `mail.sock` (the Local API socket) | Data folder, permission 0600 | Programs running as you |
| `window-state.json` (window size and place) | `~/Library/Application Support/Phygital Mail`, beside the image | Programs running as you |
| `updater.json` (your update choices) | `~/Library/Application Support/Phygital Mail`, beside the image | Programs running as you |
| Account passwords, MCP server values | macOS Keychain, service `phygital-mail` | Programs running as you |
| Disk key | macOS Keychain, service `phygital-mail-vault` | Programs running as you |
| Masking log (kept 30 days) | Not confirmed; likely the database | Not confirmed |

The two `.json` files sit beside the image, not inside it. This comes from the framework's code and was not checked on a real Mac.

## What the AI sees and masking

A model sees what the feature sends it: for example the message you ask about. **Mask before sending to the cloud** (**Privacy masking**) is on by default. Keys, ID numbers and similar values go out as placeholders and come back as real values. Each category (**Keys**, **ID and financial numbers**, **Codes and one-time links**, **Phone numbers**, **Email addresses**, **Names**, **Addresses**, **Accounts**) has its own **When found** choice: **Mask**, **Warn only** or **Block**. Names are off by default.

> [!NOTE]
> Masking does not cover `phygital-mail mcp`, the Local API or the models a plugin calls itself. Apple Intelligence and system translation are not masked, because they run on this device.

The **Masking log** records what requests held: the category, first character and length, never the value. It is kept 30 days. You can clear it. See [AI models](ai-models.md).

## Logs

The recent log lives in memory only (`app/recentlog.go`, 100 lines) and is never written to disk by that code. The log goes to stderr through a filter that replaces credentials and extension secrets. When you report an issue, the report link masks your home folder, email addresses and host names. The report link goes through your browser, and GitHub issues are public. Read it before you send. Whether the framework writes log files in `~/Library/Logs/Phygital Mail` is not confirmed.

## Deleting everything

1. Quit Phygital Mail.
2. Delete `~/Library/Application Support/Phygital Mail`. It holds the locked folder and its files.
3. In Keychain Access, delete the items with service `phygital-mail` and `phygital-mail-vault`.
4. Delete folders named `Phygital Mail` or `io.phygital.mail` in `~/Library/Caches` and `~/Library/Logs`, and `~/.phygital-mail` if it exists.
5. Delete the app from Applications.

Mail on the server stays. Delete it with your mail provider. Details: [Where your data lives](where-your-data-lives.md).

## What next

- [Safety](safety.md)
- [Where your data lives](where-your-data-lives.md)
- [AI models](ai-models.md)
- [The docs index](README.md)

## What we tested

We tested macOS 27.2 on Apple M2 Max, Phygital Mail 0.1.0, on 2026-11-24, with fake mail servers only. The list of outside connections comes from reading the code, so a connection the review missed would not show here.

We did not test a real mailbox, the log folder `~/Library/Logs/Phygital Mail`, or the masking log location (both marked "not confirmed" above).

## What next

- [Safety](safety.md): what the app protects and what it does not.
- [Threat model](threat-model.md): the open findings.
- [AI models](ai-models.md): masking and the model services.
- [The docs index](README.md)
