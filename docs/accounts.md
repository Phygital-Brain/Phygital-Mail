# Accounts

This page is for anyone adding, changing or removing a mail account in Phygital Mail.

![A wall lists 21 things it can do for accounts and servers, from guided setup and Google or Microsoft sign-in to beta JMAP, POP3, Exchange and Gmail API accounts.](images/features-accounts-and-servers.png)

- [Add an account](#add-an-account)
- [How the app finds your server](#how-the-app-finds-your-server)
- [IMAP and SMTP](#imap-and-smtp)
- [Namecheap Private Email](#namecheap-private-email)
- [Manual server settings](#manual-server-settings)
- [Sign in with Google](#sign-in-with-google)
- [Sign in with Microsoft](#sign-in-with-microsoft)
- [Browser sign-in](#browser-sign-in)
- [Custom OAuth client form](#custom-oauth-client-form)
- [JMAP](#jmap)
- [POP3](#pop3)
- [Exchange EWS](#exchange-ews)
- [Microsoft Graph](#microsoft-graph)
- [Gmail API](#gmail-api)
- [The connection check](#the-connection-check)
- [Edit an account](#edit-an-account)
- [Signatures per account](#signatures-per-account)
- [Address books](#address-books)
- [Remove an account](#remove-an-account)

## Add an account

<!-- image to add: add-account.png (The Add account dialog after typing an example address, with the Recognized badge and the Continue button.) -->

On your very first start, the app shows the first-run screen (see [Getting started](getting-started.md)). Later, you add an account in one of these ways:

1. Open **Settings**. Click the **+** button named **Add account** next to **Accounts** in the sidebar.
2. Or open the folder menu under the mail list title and choose **Add account**.

A dialog titled **Add account** opens. Type your address in **Email address** and press **Continue**, or pick a provider tile under **or pick a provider**. Phygital Mail keeps your password or token in the macOS Keychain. It is not written to config files and not shown in logs.

You can add more than one account. All accounts share the **All Inboxes** view.

## How the app finds your server

As you type an address, the app recognizes the provider and shows **Recognized: {name}**. Code in `core/auth/detect.go` looks in this order:

1. The built-in provider list, matched on the domain of your address (for example Gmail, Outlook, iCloud, Yahoo, AOL, Fastmail, 163, 126, QQ).
2. The mail exchanger (MX) records of your domain. This finds Google Workspace, Tencent Exmail, Feishu, Lark, DingTalk and Namecheap Private Email on custom domains.
3. A shared database of mail server settings (`godwit-email/mailservers`), by domain and by MX. The app uses an entry only if it has a password sign-in over an encrypted connection.
4. DNS SRV records for `imaps` and `submissions` (or `submission`).
5. A guess: `imap.` and `smtp.` plus your domain, both on port 993 and 465 with SSL/TLS.

If a DNS lookup fails, the app moves on to the next step. Only a malformed address is an error.

The check screen tells you where the settings came from: **From the built-in provider list** or **Set up manually**. A guess is not proof. If the connection check fails, open **Set up servers manually** and enter the settings from your provider's help pages.

## IMAP and SMTP

IMAP (the way the app reads mail from the server) and SMTP (the way it sends mail) are the default kind. Most providers work this way.

1. Enter your address and press **Continue**.
2. Choose how to sign in. The label depends on the provider: **Password**, **App password**, **Authorization code**, or **Password or authorization code**.
3. Paste the secret. The field says **Saved in the system keychain**. Use the eye button to show or hide it.
4. Press **Connect**.

Some providers need a special secret, and the app shows a hint with numbered steps:

- **App password**: Gmail, iCloud, Yahoo, AOL, Feishu and Lark. "{name} signs in with an app password, not your account password." You turn on two-step verification, create an app password, and paste it.
- **Authorization code**: 163 Mail, 126 Mail and QQ Mail. You turn on IMAP/SMTP in the web mailbox settings and generate a code.
- **Client password**: Tencent Exmail and DingTalk. With secure login on, they need a client-specific password.

If you paste a secret with spaces, line breaks or zero-width characters, the app asks **Remove whitespace**.

## Namecheap Private Email

The app detects Namecheap Private Email for its own addresses (`privateemail.com`) and for custom domains whose MX records point to `privateemail.com`. It fills in:

| Setting | Value |
|---|---|
| IMAP server | `mail.privateemail.com`, port 993, SSL/TLS |
| SMTP server | `mail.privateemail.com`, port 465, SSL/TLS |
| Sign in with | Password, with the whole address as the username |

Port 587 with STARTTLS is also a valid SMTP choice at Namecheap. The detection picks 465. If you want 587, use [manual server settings](#manual-server-settings) and set **SMTP encryption** to **STARTTLS**. This case is covered by the code and unit tests only. No real Namecheap mailbox was tested.

## Manual server settings

Open **Set up servers manually** on the sign-in screen. Fields:

| Field | Meaning |
|---|---|
| **IMAP server**, **IMAP port**, **IMAP encryption** | Where the app reads mail |
| **SMTP server**, **SMTP port**, **SMTP encryption** | Where the app sends mail |
| **Username** | Your address by default |

The encryption choices are **SSL/TLS** and **STARTTLS**. A port is a number from 1 to 65535, such as 993 or 465. If **Receiving protocol** tabs appear, they let you switch to another kind (see below).

## Sign in with Google

Gmail offers two tabs: **App password** and **Sign in with browser**.

- With an app password, you need 2-Step Verification on the Google account. Without it, in the Advanced Protection Program, or when an admin blocks app passwords, you cannot create one. Use the browser instead.
- With **Sign in with browser**, you pick the **Client**: **Thunderbird's public client** or **Your own**.

The public client is registered by Mozilla and verified by Google. The app tells you before you use it:

- No project to create, no 7-day expiry, no 100-account cap.
- Google's consent page names "Thunderbird", while Phygital Mail reads and writes your mail.
- Mozilla manages it, and Mozilla or Google may disable it at any time. Then sign in again with your own client.
- Phygital Mail is not affiliated with Mozilla.

For your own client, see [Custom OAuth client form](#custom-oauth-client-form).

## Sign in with Microsoft

Outlook (`outlook.com`, `hotmail.com`, `live.com`, `msn.com` and a few more) signs in through your browser only. There is no password tab. Phygital Mail uses its own Microsoft client and the code limits it to personal Microsoft accounts. Work or school accounts are not in the provider list. Use [Exchange EWS](#exchange-ews) or IMAP with your organization's settings for those.

1. Enter your Outlook address and press **Continue**.
2. The browser opens the sign-in page. The app shows **The sign-in page is open in your browser**.
3. Sign in and allow Phygital Mail to read and send mail.
4. The app returns on its own. Phygital Mail gets an access token and never sees your password.

If the page did not open, press **Open the browser again**.

## Browser sign-in

Browser sign-in (OAuth) is the way Google and Microsoft accounts prove who you are without a password in the app. The window and the engine hand the flow to your default browser. The app waits until the browser comes back, then shows your account.

If something goes wrong, the app says why in plain words:

- **the browser sign-in expired**: start again.
- **you signed in to a different address**: sign in as the address you typed.
- **you signed in with a different provider**: pick the matching provider tile.
- **the sign-in was not accepted**: try again with **Sign in again**.

When a token later expires, the account shows **Sign-in expired**. Open the account in **Settings** and press **Sign in again in the browser**. Mail already on this computer stays readable and searchable. Mail you write waits in the outbox until you sign in.

## Custom OAuth client form

Use this when you want your own Google client, or when Gmail API needs one.

1. In the Google Cloud console, create a project. Set the OAuth consent screen user type to External (Google Workspace accounts may choose Internal).
2. On the Audience page, click **Publish app**. This ends testing and sends nothing to Google for review. If you do not publish, Google's sign-in expires after 7 days.
3. Create an OAuth client of type **Desktop app** and download its JSON file.
4. In Phygital Mail, choose **Your own** under **Client**.
5. Drop the `client_secret_….json` file on the form, or press **Choose file…**. After import, the form says **Imported**. You can also choose **Enter the client ID and secret manually** and fill **Client ID** and **Client secret**.
6. Press **Sign in in the browser**.

A **Web application** client is rejected: "Phygital Mail receives the sign-in on this computer, which a Web application client cannot do."

Google warns "Google hasn't verified this app" the first time. Click **Advanced** to continue. A project Google has not reviewed can sign in at most 100 accounts. Internal projects have neither limit.

## JMAP

JMAP is a newer mail protocol. It is experimental in this app.

1. Open **Settings**, then **Beta**. Turn on **JMAP accounts**.
2. Add the account, open **Set up servers manually**, and pick **JMAP (experimental)** under **Receiving protocol**.
3. Enter the **Session URL**. The app looks at `/.well-known/jmap` on the host if you leave it as the default. Mail is received and sent through it.
4. Under **Sign in with**, pick **Password** or **API token**. Fastmail uses an API token.
5. Press **Connect**.

The check also tests sending. If it says "Sending over JMAP isn't allowed", use an API token that allows sending (email submission), or add the account as receive only.

## POP3

POP3 is an old protocol for servers that offer nothing else. It is experimental.

1. Open **Settings**, then **Beta**. Turn on **POP3 accounts**.
2. Add the account, open **Set up servers manually**, pick **POP3 (experimental)**.
3. Enter **POP3 server**, **POP3 port** and **POP3 encryption**. The default is port 995 with SSL/TLS, or 110 with STARTTLS. Fill the SMTP fields for sending.
4. Press **Connect**.

Mail stays on the server. Deleting, archiving, read and starred apply on this computer only.

## Exchange EWS

EWS suits an on-premises Microsoft Exchange server. The settings text says only on-premises Exchange 2016 and later are supported. It is experimental. Exchange Online (Microsoft 365) is not covered by that text, so it is not tested.

1. Open **Settings**, then **Beta**. Turn on **Exchange (EWS) accounts**.
2. Add the account and pick **Exchange (EWS)** under **Receiving protocol**.
3. Enter your **Login name**. You can use `DOMAIN\user` or your UPN, for example `user@corp.example`.
4. The app finds the server with Autodiscover. To type the address yourself, press **Advanced: enter the EWS URL** and use the **EWS URL** field. It usually ends in `/EWS/Exchange.asmx`.
5. Press **Connect**.

If Autodiscover points to a host outside your email domain, the app stops and asks first: "Autodiscover wants to send your password to {host}". Continue only if it is your organization's Exchange server. The button reads **Send to {host}**.

If EWS fails, the app suggests DavMail with an IMAP account instead.

## Microsoft Graph

Graph sends and receives Outlook mail over HTTPS, without IMAP or SMTP. It is experimental and works for personal Outlook accounts.

1. Open **Settings**, then **Beta**. Turn on **Microsoft Graph (Outlook) accounts**.
2. Add your Outlook address.
3. Pick **Microsoft Graph** next to **IMAP** under **Receiving protocol**, then press **Sign in in the browser**.

## Gmail API

The Gmail API reads and sends Gmail over Google's web API. It is experimental.

1. Open **Settings**, then **Beta**. Turn on **Gmail API accounts**.
2. Add your Gmail address, open the **Sign in with browser** tab and pick **Gmail API** under **Receiving protocol**.
3. Create your own Google Cloud OAuth client as described above. In the Cloud console, also search for and enable the Gmail API under **APIs & Services**, **Library**.
4. Import the JSON file and press **Sign in in the browser**.

App passwords and Thunderbird's public client do not work with the Gmail API.

## The connection check

After you press **Connect**, the app runs a check with one line per step. Each line moves from waiting, to running, to passed or failed.

| Account kind | Steps |
|---|---|
| IMAP and SMTP | Server settings, **IMAP sign-in**, **SMTP authentication** |
| JMAP | JMAP sign-in, **Sending over JMAP** |
| POP3 | POP3 sign-in, SMTP authentication |
| EWS | EWS sign-in |
| Graph, Gmail API | The kind's sign-in |

When a step fails, the line gives a reason and what to do next:

| Reason shown | What to try |
|---|---|
| wrong password (or secret) | Check that the password is typed correctly. |
| can't reach the server | Check the server address, port and encryption. |
| server not found | Enter the server address under **Set up servers manually**. |
| timed out | Check your network, then try again. |
| the encrypted connection failed | Check the encryption choice (SSL/TLS or STARTTLS). |
| the sign-in was not accepted | Try signing in again. |
| can't reach the proxy, or proxy refused | Check the proxy settings. |

If sending fails but receiving works, press **Add anyway (receive only)**. The account then only receives. Later, in the account's settings, press **Check sending again**.

## Edit an account

1. Open **Settings**.
2. Pick the account in the sidebar under **Accounts**.

The account page has these parts:

- **Basics**: **Sender name**, **Name in the sidebar**, **Account icon**, and **Default sending account** (used when you write from All Inboxes).
- **Sign-in and servers**: shows **Sign-in method**. For password accounts it shows "{secret} · kept in the system keychain" and an **Update** button. Use it after you change your password at the provider. **Server settings** has an **Edit** button for addresses, ports and encryption.
- **Sync**: **Sync range** (**Latest 2,000 per folder**, **Last N months**, or **All**), **Sync now** and **Sync status**.
- **Mailbox behaviour**: which folders are Drafts, Sent and Junk. Change one here if the app picked wrong.
- **Sync labels as IMAP keywords**: shows your labels to other mail apps. The server must allow custom keywords.
- **Assistant Instructions**: personal facts and drafting guidelines for this account.
- **On this computer**: size of the mail cache and attachments. **Clear attachment cache** deletes downloaded attachments. They download again when opened.
- **Export and delete**: **Export…** writes servers, sender names, signatures and sync ranges to a file, without passwords, tokens or mail. **Remove account** is here too.

## Signatures per account

Signatures are made and edited in **Settings**, **Signatures**. Several accounts can share one signature. On an account page, the **Signature** section has **Default signature**, added to new mail, replies and forwards. The options include **No signature**. An account has one default signature. The Assistant never changes it.

See [Writing mail](writing-mail.md) for how signatures appear in a draft.

## Address books

An address book (CardDAV: a standard way to share contacts) fills **Contacts**, recipient completion and the reader. Sync is read-only: names, companies, titles, email addresses and photos come in, and nothing is written back. The app checks every 30 minutes.

To add one:

1. Open **Settings**, **Address Books**, and press **Add Address Book**. Or choose **CardDAV Address Book** (Nextcloud, Radicale and other servers) in the **Add account** dialog.
2. Pick the account type: iCloud, Fastmail, Google, or a custom server.
3. Under **Account type**, choose **Automatic** (the app finds the server from the domain of your username, an email address) or **Manual**.
4. For a custom server, enter the **CardDAV server URL**. Give a domain or an HTTPS URL. The app finds address books through `/.well-known/carddav`. Under **Advanced** you can set **Server path** and port.
5. Enter the username and password. iCloud needs an app-specific password. Fastmail needs an app password with Contacts access.
6. Once connected, the app finds every address book on the server. Each has its own switch. Cards from a switched-off one do not show in Contacts.

Some mail accounts offer a **Sync {provider} contacts** option that reuses the account's sign-in, read-only. If several address books hold the same person, the order of accounts in the sidebar decides. Drag an account to change that order.

If credentials stop working, the book shows **Credentials required**. Update them there.

## Remove an account

1. Open **Settings** and pick the account.
2. Under **Export and delete**, press **Remove account**.
3. Confirm **Remove {account}?**

Removing clears this computer's mail cache, drafts and Keychain credentials for the account. Mail on the server is not affected. To keep your settings, use **Export…** first.

> [!WARNING]
> A **Local archive** (made with **New local archive**) has no server behind it. Removing it deletes all of that archive's mail and its imported original files for good. This cannot be undone.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: signing in to any real provider, and Namecheap Private Email, JMAP, POP3, Exchange (EWS) and Microsoft Graph against a real server.

## What next

- [Settings](settings.md): the **Beta** switches and other pages.
- [Troubleshooting](troubleshooting.md): when a sync or sign-in keeps failing.
- [Where your data lives](where-your-data-lives.md): what is stored for each account.
- [The docs index](README.md)
