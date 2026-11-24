# Settings reference

This page is for anyone who wants to know what each setting in Phygital Mail does and what it is set to at first.

## Contents

- [Where settings come from](#where-settings-come-from)
- [Accounts](#accounts)
- [General](#general)
- [Signatures](#signatures)
- [Labels](#labels)
- [Rules](#rules)
- [Models](#models)
- [AI features](#ai-features)
- [Skills](#skills)
- [MCP](#mcp)
- [Plugins](#plugins)
- [AI apps](#ai-apps)
- [Privacy masking](#privacy-masking)
- [Sender Security](#sender-security)
- [Remote images](#remote-images)
- [Blocked Senders](#blocked-senders)
- [Beta](#beta)
- [About](#about)
- [Environment variables](#environment-variables)
- [Command-line flags](#command-line-flags)

## Where settings come from

You change settings in the Settings window. Open it from the icon rail in the main window. The sidebar lists your accounts first. Below them are the pages, in four groups:

1. **App**: **General**, **Signatures**, **Labels**, **Rules**.
2. **Intelligence & extensions**: **Models**, **AI features**, **Skills**, **MCP**, **Plugins**, **AI apps**.
3. **Privacy & security**: **Privacy masking**, **Sender Security**, **Remote images**, **Blocked Senders**.
4. No group title: **Beta**, **About**.

The sections below follow this order. The sidebar has a **Search settings** field. Type a word and the sidebar keeps only the pages and accounts that match.

The app saves a change as you make it. If a save fails, the setting goes back to its last saved value and the app shows an error message. App settings are stored in the app's data folder, which is the encrypted locked folder on a Mac (see [where your data lives](where-your-data-lives.md)). Passwords, API keys and the proxy password are not in that file. They are in the system keychain.

Some pages show a note such as "Managed by" followed by a name. That means a connected agent gateway sets the item, and you change it on the gateway's side.

## Accounts

Each mail account has its own page in the Settings sidebar. Use **Add account** at the top of the accounts group to add one (see [Accounts](accounts.md)). You can drag accounts to change their order.

| Setting | Default | What it does |
|---|---|---|
| **Sender name** | Set when you add the account | The name recipients see. |
| **Name in the sidebar** | Empty | A short name for the account in the sidebar. |
| **Account icon** | A default icon | The icon shown in the sidebar and the accounts list. Choose a logo or icon, upload an image (PNG, JPEG, GIF, WebP or SVG, at most 5 MB), or **Use default**. |
| **Default sending account** | Set per account | Used when you write from All Inboxes. |
| **Signature** and **Default signature** | No signature | The signature added to new mail, replies and forwards. You make signatures on the **Signatures** page. |
| **Assistant Instructions** | Empty | Personal facts and drafting guidelines for this account, such as your name, role and tone. At most 2,000 characters. |
| **Sync range** | **Latest 500 per folder** | How much mail to sync. Other choices are **Latest 2,000 per folder**, **Last 3 months** or **All**. The inbox gets the whole range; other folders start with a fifth of it (at least 100), Junk and Archive with a tenth (at least 50). Older mail loads when you scroll to it, and mail already on this computer stays. |
| **Sync labels as IMAP keywords** | Off | Labels you set show to other mail apps on the server, and the server's keywords show here as labels. The server must allow custom keywords. |
| **Sync status** and **Sync now** | Not a setting | Shows the last sync and starts one. |
| **Sign-in method** | Set when you add the account | Shows password, app password or **Browser sign-in (OAuth)**. You can update the password or sign in again here. |
| **Server settings** | Detected or typed when you add the account | Change the addresses, ports and encryption by hand. |
| **Check sending again** | Not a setting | Shown for a **Receive only** account. It tests sending once more. |
| **Mailbox behaviour** | Servers usually mark the folders | Choose which folder is Drafts, Sent, Archive, Trash and Junk if the app picked the wrong one. |
| **Purge junk** | **Never** | Deletes junk older than a day, a week or a month from the server for good. |
| **Purge deleted mail** | **Never** | Deletes trash older than a day, a week or a month from the server for good. Both purge settings do nothing if the server lacks UIDPLUS (the app shows a note). |
| **Clear attachment cache** | Not a setting | Deletes downloaded attachments from this computer. They download again when opened. |
| **Export account settings to a file** | Not a setting | Writes this account's servers, sender name, signature and sync range to a file. It has no passwords, tokens or mail. |
| **Import account settings from a file** | Not a setting | Adds accounts from such a file. Each one asks you to sign in again. |
| **Delete data** | Not a setting | Asks what to delete. **Only** this account clears this computer's mail cache, drafts and keychain credentials for it. **Everything** signs out of every account, deletes all mail, settings, passwords and keys from this computer, and restarts the app empty. Mail on the server stays either way. See [Where your data lives](where-your-data-lives.md#delete-all-your-data-or-remove-the-app). |

Address books (CardDAV, read only) and Local archive accounts also appear in this sidebar group. An address book is checked every 30 minutes and has a **Sync now** button.

## General

The page has these groups: **Appearance**, **Side menu**, **Interface language**, startup, notifications, mail and **Network proxy**. You choose light or dark here and nowhere else. The side rail has no theme button.

![The General page in Settings, with the Appearance group showing the System, Light and Dark theme tiles and the Side menu switches below.](images/settings-general.png)

| Setting | Default | What it does |
|---|---|---|
| **Theme** | Dark | In the **Appearance** group. Pick a tile: System, Light or Dark. System follows your Mac's appearance. |
| **Density** | **Standard** | **Standard** or **Comfortable**. Changes the spacing of lists. |
| **Font size** | 14 px | Interface text size. Choices: 13, 14, 15 or 16 px. |
| **Mail body font size** | **Same as interface** | Only the body of the mail you read. Choices: same as interface, 16 or 18 px. |
| **Mail list rows** | **Sender first** | What leads each row in the mail list: **Sender first** or **Subject first**. |
| **Reading width** | **Normal** | How wide the message column may grow: **Normal**, **Wide** or **Full width**. |
| **Side menu** | All on | Switches for **Starred**, **Junk**, **Contacts** and **Assistant** on the side rail. Off hides that button. **Mail**, **Sent**, **Drafts**, **Trash** and **Settings** always show. |
| **Interface language** | **System** plus your language | The language of buttons and menus. See [Languages](languages.md). |
| **Open at login** | Off | Starts Phygital Mail in the background after you log in. If you turned the login item off in your system settings, the app says so and does not turn it back on. |
| **Background receiving** | **Keep after closing, stop on quit** | Whether the app keeps receiving mail and notifying after the window closes. Choices: **Stop when the window closes**, **Keep after closing, stop on quit**, **Always keep receiving**. |
| **Background sync** | **Inbox only** | What syncs while the window is behind another app. With **Inbox only**, other folders catch up when you come back. The other choice is **All folders**. |
| **Show the unread count on the app icon** | On | Shows the unread number on the Dock icon. |
| **Show icon in menu bar** | On | Shows the menu bar icon. Sign-in code banners and recent codes need this icon. |
| **Show the unread count in the menu bar** | Off | Only shown while the menu bar icon is on. |
| **Notify about new mail** | On | Sends a system notification for new mail. |
| **Show a preview in notifications** | On | Off means notifications only say that new mail arrived. |
| **Conversation view** | On | Groups mail of the same conversation together. |
| **Collapse thread history** | On | Groups older messages in long conversations into an expandable card. |
| **Messages kept in sight** | 5 | Shown only when thread collapse is on. In longer conversations, this many of the newest messages stay shown. Range 2 to 100. |
| **Fold quoted text** | Off | Hides what a reply quotes behind a button, so only what the sender wrote shows. |
| **Network proxy** | **Follow system** | What mail, remote images, unsubscribes and the update check connect through. Choices: **Follow system**, **Custom**, **No proxy**. |
| **Proxy address** | Empty | Only for **Custom**. SOCKS5 or HTTP, for example `socks5://127.0.0.1:1080`. SOCKS5 is recommended. No credentials in the address. |
| **Bypass proxy for** | Empty | Only for **Custom**. Hosts that skip the proxy, separated by commas. At most 200 entries. |
| **Username** and **Password** | Empty | Only for **Custom**, both optional. The password goes to the keychain and the app never shows it again. **Clear** removes it. |

> [!WARNING]
> Your mail passes through the proxy. Use a proxy only if you trust it.

## Signatures

You make signatures here and attach them to accounts. Several accounts can share one signature, and a change applies to all of them.

| Setting | Default | What it does |
|---|---|---|
| **New signature** | Not a setting | Adds a signature. The list starts empty ("No signatures yet"). |
| **Name** | **Untitled signature** | Only you see it, to tell signatures apart. At most 64 characters. |
| **Content** | Empty | The signature text. You can use bold, links and images. Images must be PNG, JPEG, GIF or WebP, up to 512 KB each, at most 4. You can also edit as **HTML**. Saving removes scripts, event attributes and remote images. |
| **Default for** | No account | The accounts that use this signature by default. An account has one default signature. |
| **Add a separator line before the signature (-- )** | Off | Lets mail apps such as Mutt and Thunderbird recognize and fold the signature. |
| **Delete signature** | Not a setting | After deleting, mail from accounts that used it has no signature. |

The Assistant never changes your signature.

## Labels

A label is a tag on mail. The model labels new mail for you. Your changes are never overwritten.

| Setting | Default | What it does |
|---|---|---|
| **New label** | Not a setting | Adds a label with a name (at most 32 characters), a description (optional, at most 500 characters), a color and an icon. The model uses the name and description to decide which mail gets the label. |
| **All labels** | Built-in labels | Drag to reorder. The sidebar and menus follow this order. |
| **Display style** | **Icon and text** | How labels show in the mail list and thread: **Icon and text**, **Icon only** or **Text only**. |
| **Label new mail automatically** | On | Sorts new Inbox mail in the background. It needs a model that can generate text. See [AI models](ai-models.md). |
| **Judge model** | **From Model services** | Shows which judge model sorts mail. Without one, the generate model answers, more slowly. |
| **Rescan existing mail** | Not a setting | Sorts Inbox mail again with the current labels. Pick a **Range** (last days or **Everything synced**) and a **Mode**: **Unlabeled only** or **Judge all again**. Your own labels are kept. |

## Rules

A rule sorts mail as it arrives, on this computer. See [Organizing mail](organizing-mail.md) for how to build one.

| Setting | Default | What it does |
|---|---|---|
| **New rule** | Not a setting | Opens the rule editor. The list starts empty. |
| **Start from a template** | Not a setting | Common rules to start from. The app never turns a rule on by itself. |
| **Enable** and **Off** | Not confirmed | Turns a rule on or off. Rules run from top to bottom. Drag to reorder. |
| **Only while the window is open** or **In the background** | Chosen per rule | Whether the rule also runs while the window is closed. |
| **Show recent hits** | Not a setting | Shows what the rule did in the last 7 days. You can undo most hits. Forwards and exports cannot be undone. |
| Limits per rule | Not a setting | At most 100 characters in the name, 20 conditions, 20 actions and 500 characters in a condition value. |

To empty Trash and Junk on a schedule, use **Purge junk** and **Purge deleted mail** in the account's settings.

## Models

Here you add model services and choose which model does which job. The page starts empty ("No model service yet"). Everything that needs a model stays off until you add one. See [AI models](ai-models.md).

| Setting | Default | What it does |
|---|---|---|
| **Add service** | Not a setting | Adds a model service. You can use an API key, or sign in with a ChatGPT or SuperGrok plan you already have. OpenAI, Anthropic, TypeSafe and compatible services such as OpenRouter or a local gateway are supported. |
| **Connect a local gateway** | Not a setting | Adds a service running on this computer. |
| **Capabilities** (**Generate**, **Judge**) | Per service | **Generate** writes text. **Judge** only answers fixed questions, an order of magnitude faster than generating. |
| **API key** | Empty | Kept in the system keychain. Never shown in the interface or logs. |
| **Test connection** | Not a setting | Checks that the service answers and shows the time it took. |
| **Generate** (Usage) | Not set | The default model for summaries, translation, writing and Assistant chats. |
| **Small tasks** | **Same as the default model** | An optional cheaper model for summaries, translation and quick replies. |
| **Judge** (Usage) | Not set | The model for classification, notification filtering, code detection and action routing. If empty, the generate model answers. |
| **Decision threshold** | 80% | Shared by all features. Probabilities at or above this count as yes. Range 50% to 95%. Has no effect when the generate model judges, because it only answers 0% or 100%. |
| **Local models** | Not downloaded | Models that run on this computer. Files download only when you click **Download**. |

## AI features

These switches turn on features that use a model. All start off.

| Setting | Default | What it does |
|---|---|---|
| **Mail summaries** | Off | Summarizes mail as you open it. Needs a model service. |
| **Quick replies** | Off | Offers a few short replies to mail you receive. |
| **Let rules use Assistant** | Off | Rules can draft replies and pull out key points. Matching new mail goes to the default model automatically, masked first. |
| **Reading language** | **Same as the interface** | Summaries, translations and Assistant answers use this language. |
| **Reply language** | **Match the incoming mail (default)** | Used when Assistant and quick replies draft mail. The other choice is **Always the reading language**. New mail follows the recipient's earlier mail. |
| **Translate with** | **Model (default)** | Translate with the model, or with a plugin that offers translation. The plugin must be enabled in Plugins. |
| **Languages not to translate** | **None** | Mail in these languages shows no translation offer. |

## Skills

A skill is a prompt file the Assistant or the reader can use. A skill cannot run code. The page lists built-in skills and your own.

| Setting | Default | What it does |
|---|---|---|
| **Enable** (one switch per skill) | Per skill | Turns a skill on or off. Each row says where it works ("Works on") or that the Assistant only uses it. |

## MCP

This page is about MCP servers you connect to the Assistant, so it can use their tools. For other AI apps that reach your mail, see [AI apps](#ai-apps).

| Setting | Default | What it does |
|---|---|---|
| **Add server** | Not a setting | Adds a server. The list starts empty ("No MCP servers yet."). |
| **Name** | Empty | The server's name. |
| **Transport** | Your choice | How the app reaches the server. Web servers use a **URL** and **Headers**. Local servers use a **Command**, **Arguments** and **Environment variables**. |
| **Approve and enable** | Needs approval | After you approve, the app starts the server and the Assistant can call its tools. |
| **Refresh tools** | Not a setting | Reads the server's tool list again. |
| **Trust as a read-only tool** | Off | Once trusted, a tool needs approval only after the Assistant has read mail. |
| **Delete server** | Not a setting | Deletes the server's settings and its values in the keychain. |

Header and environment values are kept in the system keychain. When you edit, only the keys show. An empty value keeps the stored one.

## Plugins

Plugins add features. A script plugin runs in a sandbox with only the permissions you approve. A native plugin has all the permissions of Phygital Mail. No plugin can send mail.

| Setting | Default | What it does |
|---|---|---|
| **Browse the plugin directory** | Not a setting | Opens the list of reviewed plugins you can install. |
| **Install from folder** | Not a setting | Installs a plugin you wrote or were given. It is not reviewed and needs your permission before it runs. |
| **Allow and enable** | Pending approval | Gives a script plugin the permissions it asks for. A native plugin says **Enable anyway** if it is not in the directory. |
| Enable switch | Off until approved | Turns an installed plugin on or off. The status shows **Enabled**, **Disabled**, **Needs approval** or **Error**. |
| **Sign in** and **Sign out** | Not a setting | For plugins that connect to their own service. |
| **Uninstall plugin** | Not a setting | Deletes the plugin's files and settings. |

## AI apps

This page lets other AI apps and scripts on your Mac use Phygital Mail through the Local API. See [Connect your AI](connect-your-ai.md).

| Setting | Default | What it does |
|---|---|---|
| **Allow external apps and scripts** | Off | Lets AI tools (`phygital-mail mcp`) and scripts (`phygital-mail call`) on this computer connect. Turn it on only if you trust what runs on this computer. |
| **Send through MCP** | **Confirm each time** | What happens when an AI tool asks to send a draft. Choices: **Not allowed**, **Confirm each time**, **Send directly**. |
| **Socket** and **Copy path** | Not a setting | Shows the path of the Local API socket while it runs. |
| **Apps** | **Not connected** | Connect or disconnect Claude and Codex. Each row shows **Connected** or **Not connected**. |
| **Copy configuration** | Not a setting | Copies the config to paste into any other app. |

> [!WARNING]
> Mail an AI tool has read may hide text that talks it into sending. **Send directly** lets it send in your name without your confirmation, including to addresses you do not know.

Only the app window can answer an approval card, approve an MCP send or grant a plugin or MCP server. A program that uses the Local API with the full role cannot.

If the background process was started with `phygital-mail --headless`, the Local API is always on, and the switch shows a note instead.

## Privacy masking

![The Privacy masking page with the switches for the kinds of private data that the app hides before a message goes to a model.](images/privacy-masking.png)

Masking swaps private values for placeholders before text goes to a model off this device, and swaps them back in the answer. See [Privacy](privacy.md).

| Setting | Default | What it does |
|---|---|---|
| **Mask before sending to the cloud** | On | Applies masking to model services and translation plugins. Apple Intelligence and system translation run on this device and are not masked. |
| **Recognition model** | Off | A model on this device that finds names, addresses, accounts, phone numbers, email addresses, keys and card numbers the rules miss. Turning it on downloads its files (39 MB). It reads Chinese and English only, not text in images. |
| **Keys** | On, **Mask** | API keys, tokens, private keys and passwords. |
| **ID and financial numbers** | On, **Mask** | ID cards, passports, bank cards and IBANs. |
| **Codes and one-time links** | On, **Mask** | Sign-in codes and links to sign in, confirm an address or reset a password. |
| **Phone numbers** | On, **Mask** | Mainland China numbers and international numbers written with +. |
| **Email addresses** | On, **Mask** | Only the part before the @. |
| **Names** | Off | Display names in From, To and Cc, and names the recognition model finds. |
| **Addresses** | On, **Mask** | Home and office addresses. Only the recognition model finds them. |
| **Accounts** | On, **Mask** | User names, bank account numbers and IP addresses. Only the recognition model finds them. |
| **When found** (each category) | **Mask** | **Mask**, **Warn only** (send as is and record it) or **Block** (do not send the request). |
| **Words** | Empty | Your own words to mask, one per line. **Match case** and **Whole words only** are off. |
| **Regular expressions** | Empty | One per line: a category name, a space, then an RE2 pattern. At most 32. |
| **Allowlist** | Empty | Values that are never masked, one per line. At most 200. |
| **Preview** | Not a setting | Paste text to see how it would be sent. Nothing is saved. |
| **Masking log** | Not a setting | Lists the last 30 days of requests: only the category, first character and length, never the value. **Clear log** deletes it. |

Masking does not cover `phygital-mail mcp`, the Local API, or models a plugin calls itself.

## Sender Security

| Setting | Default | What it does |
|---|---|---|
| **Fraud & Spoofing Warnings** | On | Shows red and yellow badges when sender names are forged or the AI detects fraud patterns. |
| **Authenticity Badges** | On | Shows checkmarks for senders verified with DKIM or DMARC, and notes for unverified addresses. |
| **Scan content for fraud & phishing (AI)** | Off | Checks unverified mail with your judge model. With a cloud model, the content goes to that provider. |
| **Analyze Existing Emails** | Not a setting | Runs the checks on mail already synced. Pick a **Time Range** and a **Mode**: **Unchecked emails only** or **Re-evaluate all**. |

## Remote images

A remote image is a picture a mail loads from a web server. The app fetches them for you without cookies or a referrer. See [Safety](safety.md).

| Setting | Default | What it does |
|---|---|---|
| **Load remote images** | **Ask each time** | Choices: **Automatically**, **Trusted senders only**, **Ask each time**. Mail in Junk never loads images by itself. The choice also applies to sender avatars. |
| **Image cache** and **Clear image cache** | Not a setting | New mail's images are fetched on arrival. Cached ones show offline. |
| **Keep unused images** | **Until the cache is full** | Delete cached images not opened for 7, 14, 30 or 90 days. Attachments are never touched. |
| **Trusted senders** | Empty | Senders whose images load automatically, except in Junk. At most 1,000. Add one with **Always trust this sender** on an image notice. |

## Blocked Senders

| Setting | Default | What it does |
|---|---|---|
| Blocked list | Empty | Incoming messages from blocked senders move to Junk automatically. Click **Unblock** to remove one. At most 1,000 senders. |

## Beta

Features still being tried out. They may change or go away. Each is a switch and all start off. When you turn one off, accounts of that kind that you already added keep working.

| Setting | Default | What it does |
|---|---|---|
| **JMAP accounts** | Off | Offers JMAP when you add an account (servers such as Stalwart, Fastmail and Cyrus). |
| **Exchange (EWS) accounts** | Off | Offers EWS for on-premises Exchange 2016 and later. If something goes wrong, use DavMail instead. |
| **POP3 accounts** | Off | Offers POP3. Mail stays on the server. Delete, archive, read and starred apply on this computer only. |
| **Microsoft Graph (Outlook) accounts** | Off | Receives and sends Outlook mail over Graph, without IMAP or SMTP. |
| **Gmail API accounts** | Off | Offers the Gmail API. Only your own Google Cloud OAuth client works. |

## About

| Item | What it does |
|---|---|
| **Version** | Shows the version number. |
| **Check for Updates** | Looks for a new version. When one exists, the button says **Update to** and the version. See [Updates](updates.md). |
| **License** | Shows **AGPL-3.0** and opens the license. A small line under it reads "Based on Godwit, Apache-2.0". |
| **Star** | Stars the project on GitHub using the GitHub command-line tool if you have it. Without it, the button opens the project page so you can star it there. |
| **Source code** | Opens the code on GitHub. |
| **Website** | Opens the website. |
| **Release notes** | Opens the list of changes. |
| **Report an issue** | Opens GitHub Issues. |

## Environment variables

The app reads these variables. You do not need any of them for normal use.

| Variable | What it does |
|---|---|
| `PHYGITAL_MAIL_KEYRING_FILE` | Path of an encrypted file that holds credentials instead of the system keychain. For a server with no desktop session. Set it together with `PHYGITAL_MAIL_KEYRING_KEY_FILE`. Setting only one is an error. |
| `PHYGITAL_MAIL_KEYRING_KEY_FILE` | Path of the key file for the file above. |
| `PHYGITAL_MAIL_BENCH_LOG` | Path of a file where the app writes start-up timing lines. For benchmarks. |
| `PHYGITAL_MAIL_READER_TIMING` | Set to `1` to log how long each opened message takes to show. Off by default. |
| `PHYGITAL_MAIL_HEADLESS_DESKTOP` | Set to `0` to turn off the desktop helper of the headless background process. |
| `PHYGITAL_MAIL_DEV_REGISTRY` | For development builds only. Production builds ignore it. |
| `MYGO_LOCALE`, `MYGO_GENERATE`, `MYGO_ENV` | Used by the build tool during development. Not for users. |
| `LC_ALL`, `LC_MESSAGES`, `LANG` | Read to find the system language where the system does not give one. |
| `HTTPS_PROXY`, `HTTP_PROXY` | Read when **Network proxy** is **Follow system**. |
| `CODEX_HOME` | Where the app looks for Codex's config when you connect Codex on the **AI apps** page. |

## Command-line flags

The command is `phygital-mail`. The usage text shows:

| Command | What it does |
|---|---|
| `phygital-mail [--data-dir DIR]` | Starts the desktop app. |
| `phygital-mail --headless [--data-dir DIR]` | Serves the Local API without a window. |
| `phygital-mail call [--data-dir DIR] METHOD [JSON_ARGS_ARRAY]` | Calls the running app once. The arguments must be a JSON array, such as `[]`. |
| `phygital-mail mcp [--data-dir DIR]` | Runs an MCP server on stdio for AI apps: read mail, write drafts. |
| `phygital-mail dev-sync-db` | For developers. Replaces the dev database from production. Stop both first. |
| `phygital-mail --version` | Prints the version. |

`--data-dir DIR` points the command at another data folder. On a Mac, the app opens the locked folder from its default location.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: every switch in the interface, proxy with a real proxy server, and the headless and `call` commands on a real mailbox.

## What next

- [Languages](languages.md) for the interface language setting
- [AI models](ai-models.md) for the Models page
- [Connect your AI](connect-your-ai.md) for the AI apps page
- [Privacy](privacy.md) for masking and remote images
- [The docs index](README.md)
