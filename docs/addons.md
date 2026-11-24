# Add-ons: plugins and MCP servers

This page is for anyone who wants to add to Phygital Mail: plugins (extra features) and MCP servers (extra tools for the Assistant).

![A wall lists 15 things it can do for add-ons and languages, such as plugin permissions, MCP server setup, interface languages and on-device translation.](images/features-add-ons-and-languages.png)

- [The three kinds of add-on](#the-three-kinds-of-add-on)
- [Open the plugins page](#open-the-plugins-page)
- [The plugin directory](#the-plugin-directory)
- [Install a plugin from a folder](#install-a-plugin-from-a-folder)
- [Permissions a plugin asks for](#permissions-a-plugin-asks-for)
- [Script plugins and native plugins](#script-plugins-and-native-plugins)
- [Turn a plugin off, sign out or remove it](#turn-a-plugin-off-sign-out-or-remove-it)
- [MCP servers you add](#mcp-servers-you-add)
- [Skills](#skills)

## The three kinds of add-on

- **Plugins** add features, such as a translation service or a model. A plugin is either a script plugin or a native plugin.
- **MCP servers** are outside programs or services that give the Assistant extra tools.
- **Skills** are saved prompts that never run code. See [The Assistant](assistant.md#skills).

No add-on can send mail. The page says so under **Add plugins**: no plugin can send mail.

## Open the plugins page

1. Open **Settings**.
2. In the group **Intelligence & extensions**, click **Plugins**.

The page header explains the two kinds: script plugins run in a sandbox with only the permissions you approve, and native plugins have all the permissions of Phygital Mail.

The list **Installed** shows each plugin with a switch (**Enable plugin**) and a status: **Enabled**, **Disabled**, **Pending approval**, **Needs approval** or **Error**. Built-in ones are marked **Built-in**. Native ones are marked **Native**. If nothing is installed, the page says **No plugins installed.**

## The plugin directory

The plugin directory is a list of reviewed plugins you can install with one click. The page for it reads: every plugin here is reviewed, and before you install one you can see where it sends data and what it can do.

How it is protected:

- The list is one file signed with an ed25519 key (a kind of digital signature). Phygital Mail checks the signature against a public key built into the app. A list with a wrong signature is refused. A list older than the one the app already has is refused too.
- Each plugin release names its files and the SHA-256 checksum (a fingerprint) of each. The app checks every downloaded file against it, and discards a file that does not match. The install shows **Downloading**, then **Verifying**.
- Each plugin card shows who published it, its version, its type (script or native), its permissions, and where its data goes: **On this computer** or **Sent to a third party**. The reviewers state these, not the plugin.

> [!IMPORTANT]
> In this build, the plugin directory is not set up. The code has no directory address and no signing key, so the row **Browse the plugin directory** does not appear. The steps below are what the code does when a directory is set up. Not tested.

When a directory is on:

1. On the **Plugins** page, under **Add plugins**, click **Browse the plugin directory**.
2. Click a plugin's card to read its details: **Type**, **Permissions**, **Where data goes**, **Homepage and source**, **Version**.
3. Read the permissions and the data flow.
4. Click **Install** (or **Install and enable**, or **Allow and install** for a native plugin).

A card can say **Needs a newer Phygital Mail**, **Needs Phygital Mail X or later** or **Not available for this computer**. If a newer version exists, the button reads **Update to** that version. If the directory cannot be reached, you see **Can't read the plugin directory right now**. Installed plugins are not affected. If it could not update, the page uses the list it saw last time.

If the directory later stops trusting a plugin file, the plugin shows **Phygital Mail's plugin directory no longer trusts this file.**

## Install a plugin from a folder

Use this for a plugin you wrote or were given. It is not reviewed.

1. On the **Plugins** page, under **Add plugins**, find **Install from folder**.
2. Click **Choose folder**.
3. Pick the plugin's folder. The status shows **Installing…**.
4. The plugin appears as **Needs approval**. Click it to open.
5. Read **Permissions it asks for**. Then click **Allow and enable**, or **Not now**.

The plugin does not run until you allow it.

## Permissions a plugin asks for

A script plugin lists what it needs. The page shows each in plain words:

| Permission shown | Meaning |
|---|---|
| **Read the mail you open** | The plugin can read the message you are viewing. |
| **Change mail (flag, move, archive)** | The plugin can flag, move or archive mail. |
| **Reach only** followed by addresses | The plugin may contact only those network addresses. |
| **Gets the mail you translate and may send it to the addresses above** | A translation plugin receives the text you translate. |
| **Call the language model** | The plugin can use your model service. Judging questions may go to a different vendor. |
| **Asks for no permissions** | The plugin needs none. |

Under **Excludes**, the page also lists what the plugin cannot do: reading mail, changing mail, network access, calling the language model, and always **sending mail (no plugin can send)**.

A plugin that comes with settings shows a **Settings** form, with **Required** fields. A plugin that needs a sign-in shows **Sign in**. A sign-in dialog says the plugin will use your account to reach its service.

## Script plugins and native plugins

| | Script plugin | Native plugin |
|---|---|---|
| What it is | Code that runs in a sandbox inside the app | A program file that runs inside Phygital Mail |
| Limits | Only what you approved | None. Phygital Mail cannot restrict it |

A native plugin runs as a trusted program. The page says it runs with all of Phygital Mail's permissions. It can read your mail, account credentials and files on this computer, reach any network address, run programs, and crash Phygital Mail. Phygital Mail cannot restrict it.

When you enable a native plugin, the page shows:

- The file name and its SHA-256 fingerprint.
- Where it comes from: **Reviewed: Phygital Mail's plugin directory**, or **This file is not in Phygital Mail's reviewed plugin directory. Enable it only if you trust where it came from.**
- **Enable anyway** for a file outside the directory. After you allow a file, the page says **You allowed this file. It needs your permission again if it changes.**

> [!WARNING]
> Install a native plugin only from a source you trust. A reviewed entry in the directory tells you where its data goes. The app cannot enforce this review.

## Turn a plugin off, sign out or remove it

- To turn a plugin off, switch it off in the **Installed** list.
- To sign out of a plugin's service, open the plugin and click **Sign out**.
- To remove it, open the plugin and click **Uninstall plugin**. Confirm with **Uninstall**. The plugin's files and settings are deleted.

## MCP servers you add

An MCP server gives the Assistant more tools, such as a calendar or a notes app. You add them in **Settings**, group **Intelligence & extensions**, page **MCP**. The page says: the MCP servers you connect, and the tools they give the Assistant.

> [!CAUTION]
> A server that runs from a command (`stdio`) is a program on your Mac. It runs with your rights, and can read files and reach the network. A server you reach by address (`http`) is a service that receives what the Assistant sends it. Add only servers you trust.

To add one:

1. Click **Add server**.
2. Type a **Name**.
3. Choose **Transport**: `stdio` or `http`.
4. For `http`: enter the **URL**, and **Headers** if needed.
5. For `stdio`: enter the **Command**, **Arguments** (one per line) and **Environment variables**.
6. Confirm the form. The server shows **Needs approval**.
7. Click **Approve and enable**. The help says: once approved, Phygital Mail starts this server and the Assistant can call its tools.

Values you give as `KEY=VALUE` (headers and environment variables) are kept in the system Keychain. When you edit a server, you see only the keys. An empty value keeps the stored one.

After approval:

- **Refresh tools** reads the server's tool list again. The page shows how many tools it has.
- The server's own claim to be read-only shows as **Declares read-only (for reference only)**. The app does not rely on it.
- **Trust as a read-only tool** is a switch you set. Once trusted, a tool needs approval only after the Assistant has read mail. Without it, every call asks first.
- **Enable server** switches it on or off. **Edit** changes it.

If the server's tools change after you approved it, a pending call is stale and does not run. You approve again.

Every call from an MCP server shows a card in the Assistant. **Allow for this conversation** never applies to these tools. Mail the Assistant has read can go to a server, which is why it asks. See [The Assistant](assistant.md#what-it-asks-first).

To remove a server, click **Delete server**. The page says the server's settings and the values kept in the Keychain are deleted.

Masking does not cover the models a plugin calls on its own, or an MCP server you add. See [Privacy](privacy.md).

## Skills

Skills are listed on the page **Skills** in the same group. They are prompts and never run scripts. You switch each one on or off. See [The Assistant](assistant.md#skills).

You grant a plugin's permissions, or approve an MCP server, only in the Phygital Mail window. A script or program that uses the Local API, even with full access, cannot grant them for you.

## What we tested

- macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, 2026-11-24, with fake mail servers only.
- Tested with test plugins and a scripted MCP server. Not tested: plugins from the reviewed directory over the network, real third-party MCP servers, and native plugins on a clean Mac.

![The plugins page with the Installed list, one plugin marked Native, one marked Needs approval, and its switch to enable it.](images/plugins-page.png)

## What next

- [The Assistant](assistant.md): how it uses these tools and asks first.
- [Tools](tools.md): the built-in tools and limits.
- [Privacy](privacy.md): what leaves your Mac.
- [Safety](safety.md): what is protected.
- [The docs index](README.md)
