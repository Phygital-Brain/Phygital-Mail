# Safety

This page is for anyone who wants to know what could go wrong with a mail app that has an AI Assistant, and what Phygital Mail does about it. You leave knowing the protections, the approvals, what to do yourself, and what the app cannot stop.

Contents: [Risks and what the app does](#risks-and-what-the-app-does), [Approvals in detail](#approvals-in-detail), [What you should do](#what-you-should-do), [What this does not protect against](#what-this-does-not-protect-against), [Found a security problem?](#found-a-security-problem)

## Risks and what the app does

| Risk | What the app does |
| --- | --- |
| Someone reads your mail from the drive | Your mail lives in a locked folder: an encrypted disk image (AES-256). The key is random and sits in the macOS Keychain (the system's store for secrets). |
| Mail passwords leak | Account passwords are kept in the Keychain, not in the mail database. |
| The Assistant sends data somewhere you did not expect | Any action that sends data out needs an approval card. The card names the recipients or the host that gets the data. |
| A message tracks that you opened it | Remote images (pictures loaded from the internet) ask first by default. Tracking pixels are always blocked, even for senders you trust. |
| A fake image link reaches a service inside your network | Image, sender logo and plugin downloads refuse local and private addresses, also after redirects. |
| A forged sender | The app checks who really sent a message (DKIM, DMARC and the receiving server's results) and warns about display names that copy another address. See [How it works](how-it-works.md). |
| A plugin reads too much | Script plugins run in a sandbox with only the permissions you approve. |
| An AI app sends mail in your name | MCP (the way other AI apps connect) can read mail and write drafts. Sending is behind the **Send through MCP** setting. |

### The locked folder

On the Mac, the app keeps its data in `~/Library/Application Support/Phygital Mail/Mail.sparsebundle`. The app opens it at `~/Library/Application Support/Phygital Mail/Mail` while it runs and shuts it when it quits. The plain folder under it stays empty. More in [Where your data lives](where-your-data-lives.md).

### Remote images and logos

**Remote images** has three modes: **Ask each time** (the default), **Trusted senders only** and **Automatically**. Images in Junk never load by themselves. Fetching a sender avatar may contact the sender's website and Gravatar, so it follows the same setting.

### Sender checks

The checks run on your computer. Green needs a passing result from the receiving server or a DKIM signature the app verified itself. The app asks public DNS for the signing keys and the DMARC policy. It does not send your message text to a checking service. A green badge does not mean the content is harmless. Details: [Sender security](sender-security.md).

### Plugins: sandbox or native

Script plugins run in a sandbox. Native plugins do not. The app says it plainly: a native plugin can read your mail, account credentials and files, reach any network address, run programs, and crash the app. The app cannot restrict it. Native plugins from the reviewed plugin directory are marked as reviewed. A file that is not listed there needs your explicit **Enable anyway**, and needs it again if the file changes. See [Add-ons](addons.md).

### MCP sending

**Send through MCP** (in **Local API** settings) has three levels: **Not allowed**, **Confirm each time** (the default) and **Send directly**. The app warns about the last one: mail an AI tool has read may hide text that talks it into sending, and it could then send in your name, including to addresses you do not know. Keep it on **Confirm each time** or **Not allowed**. The Local API itself is off by default (**Allow external apps and scripts**). See [Connect your AI](connect-your-ai.md).

## Approvals in detail

An approval is a card that stops an action until you answer. The app ties each approval to one call, its final arguments and the version of the item it acts on. If the item changes after the proposal, the app says so (**This action changed after it was proposed. Review it again.**) and you review it again.

A card in the Assistant shows what it wants to do, and for drafts the **To**, **Cc** and **Subject**. If data leaves your computer, it adds **Sends data to:** with the hosts. The buttons are:

- **Allow**: run this one action.
- **Reject**: refuse it.
- **Allow for this conversation**: skip the card for later calls of the same tool in this chat. It covers only tools with no destination, so it never covers a send to a host.
- **Allow all** and **Reject all**: answer every waiting card at once.

The Assistant cannot send mail. The card says **You still send it yourself from the compose page**. A draft written by a program, a plugin or the Assistant shows a mark, and the Drafts folder offers **Approve and send**. It sends only the version you saw.

A plugin that wants to send data out shows **Let the plugin send data?** with the host list and **Allow once**. An MCP send under **Confirm each time** opens **Send this email?** in the Phygital Mail window. If no window is open and the app cannot show a notification, it refuses and tells you.

## What you should do

1. Keep **Send through MCP** on **Confirm each time** or **Not allowed**.
2. Leave **Allow external apps and scripts** off unless you use an AI app or a script.
3. Read the recipients and hosts on every approval card before you press **Allow**.
4. Install only plugins you trust. Prefer script plugins over native ones.
5. Use a Mac user account with a password, and turn on FileVault (the Mac's full-disk encryption).
6. Keep the app updated. See [Updates](updates.md).
7. Back up the locked folder and its key as in [Undo and backups](undo-and-backups.md).

## What this does not protect against

> [!WARNING]
> The key for the locked folder is read with the system `security` tool. Any program running as you can read it without a prompt. The locked folder then protects mainly against someone who reads the drive while the Mac is off or locked out.

- **Other programs running as you.** They can read the Keychain key and the Local API token files (`api-token`, `ui-token`) in the data folder.
- **Malware on the Mac.** It can read what you can read, including opened mail.
- **A full-access program can approve cards.** A program with full Local API access can answer the Assistant's and plugins' approval cards. The approval card is only a strong guard against the Assistant and plugins, not against another program with the token.
- **A shared token.** The MCP helper and your own scripts use one token. A program with it can ask for full access, including sending mail and changing settings.
- **A native plugin.** It runs with all the app's permissions.

These are open findings from the review of 2026-11-23. See [Threat model](threat-model.md).

## Found a security problem?

Do not post it in a public issue. Use a private GitHub security advisory on the repository `Phygital-Brain/phygital-mail` (the **Security** tab, then **Report a vulnerability**). There is no `SECURITY.md` file in the repository yet, so the advisory form is the way. Ordinary bugs go to **Report an issue** in **Settings › About**.

## What next

- [Threat model](threat-model.md)
- [Privacy](privacy.md)
- [Connect your AI](connect-your-ai.md)
- [The docs index](README.md)
