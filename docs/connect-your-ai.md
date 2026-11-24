# Connect your AI

This page is for anyone who uses an AI app such as Claude and wants it to read their mail and write drafts.

![A wall lists 12 things it can do for connecting your AI, such as the MCP server, draft tools, Send through MCP and Claude and Codex connections.](images/features-connect-your-ai.png)

- [How the connection works](#how-the-connection-works)
- [Turn on the Local API](#turn-on-the-local-api)
- [Claude](#claude)
- [Claude Code](#claude-code)
- [ChatGPT (Codex)](#chatgpt-codex)
- [Antigravity](#antigravity)
- [Grok](#grok)
- [Other MCP apps](#other-mcp-apps)
- [The Local API for your own programs](#the-local-api-for-your-own-programs)
- [If it does not connect](#if-it-does-not-connect)
- [What we tested](#what-we-tested)

## How the connection works

Phygital Mail has an MCP server. MCP is a standard way for an AI app to use outside tools. The AI app starts the command `phygital-mail mcp`. That command talks to the running Phygital Mail on your Mac, through a local socket (a private file-based connection that never leaves your computer).

Over MCP, an AI app can read mail and write drafts. It cannot delete, move, change settings or handle accounts. Sending depends on the **Send through MCP** setting, which asks you each time by default. The question appears in the Phygital Mail window, and only you can answer it there: an AI app cannot approve its own send. See [Tools](tools.md) for the 16 tools.

Three facts to know first:

- Phygital Mail must be running, and the Local API must be on. Without them, `phygital-mail mcp` stops with a message that Phygital Mail is not running or its Local API is off.
- Masking does not cover an AI app you connect. It reads your mail as it is, and its maker's rules apply to what it does with it. See [Privacy](privacy.md).
- The AI app is a separate program. Its own settings decide whether it asks you before it calls a tool.

## Turn on the Local API

The Local API is off by default.

1. Open **Settings**.
2. In the group **Intelligence & extensions**, click **AI apps**.
3. Under **Local API**, turn on **Allow external apps and scripts**.

The help text reads: lets AI tools (`phygital-mail mcp`) and scripts (`phygital-mail call`) on this computer connect. Turn it on only if you trust what runs on this computer.

After you turn it on, a **Socket** row shows the path of the local socket with **Copy path**. A section **Apps** appears below it.

![The AI apps page with Allow external apps and scripts switched on, the Socket row with Copy path, and the Apps list with a Connected and a Not connected row.](images/ai-apps-page.png)

If you start the background process yourself with `phygital-mail --headless`, the Local API is always on, and the page says so.

On the same page, **Send through MCP** decides if an AI app may send. See [Tools](tools.md#the-send-through-mcp-setting).

## Connect an app

In the **Apps** section, each AI app found on your Mac has a row and a switch. The row says **Connected** or **Not connected**. An app that is not installed does not appear.

1. Turn on the switch of the app.
2. Read the message that appears. It tells you the last step.
3. Restart the app, or start a new session, so it reads the new setting.

Turn the switch off to disconnect. Phygital Mail changes only its own entry, named `phygital-mail`, in the app's config. Everything else in that file stays as it was. If the file cannot be read as the right format, the app leaves it alone and shows an error.

If a row reads **Connected to another Phygital Mail; click to connect this one**, the app points to a different copy of Phygital Mail, or to this one in a different place. Click it to point the app here.

## Claude

Claude is the desktop app.

1. Turn on the switch for **Claude**.
2. Phygital Mail opens Claude with an extension file named `Phygital Mail.mcpb`. The message reads: Opened Claude. Click Install there to finish.
3. In Claude, click **Install**.

The app counts as connected once Claude has the extension installed. To remove it, use Claude: turning the switch off shows **Remove Phygital Mail in Claude's Settings › Extensions**, because only Claude can uninstall its extension.

On a system where the extension does not apply, the app writes to `claude_desktop_config.json` in Claude's settings folder instead. Not tested.

## Claude Code

Claude Code is the command-line coding tool. It is listed when the folder `~/.claude` exists.

1. Turn on the switch for **Claude Code**.
2. Start a new Claude Code session. The message reads: Connected Claude Code. A new session can use Phygital Mail.

The entry goes into `~/.claude.json`.

## ChatGPT (Codex)

Listed when the Codex folder exists. That is `~/.codex`, or the folder named by the `CODEX_HOME` setting if you have it.

1. Turn on the switch for **ChatGPT (Codex)**.
2. Restart Codex.

The entry goes into `config.toml` in that folder, as a `[mcp_servers.phygital-mail]` table. Your other settings and comments in the file stay.

## Antigravity

Listed when the folder `~/.gemini/antigravity` exists.

1. Turn on the switch for **Antigravity**.
2. Restart Antigravity.

The entry goes into `~/.gemini/config/mcp_config.json`.

## Grok

Listed when the folder `~/.grok` exists.

1. Turn on the switch for **Grok**.
2. Restart Grok.

The entry goes into `~/.grok/config.toml`, in the same style as Codex.

## Other MCP apps

Any app that can run an MCP server from a command can use Phygital Mail. Not tested with apps other than the five above.

1. Turn on **Allow external apps and scripts**.
2. Under **Apps**, click **Copy configuration**.
3. Paste it into the other app's MCP server settings.

The copied text is a command and its arguments, like this:

```json
{"command": "/path/to/phygital-mail", "args": ["mcp"]}
```

The command is the full path of the Phygital Mail program that is running now. That is why you copy it from the app: the path depends on where the app is installed. If you moved the data folder, `args` also holds `--data-dir` and the folder.

The same command by hand is:

```bash
phygital-mail mcp
```

You should see nothing printed. It waits for an AI app to talk to it through its standard input and output. This command is meant to be started by the AI app, not by you. If Phygital Mail is not running, it prints a message and exits with code 2.

## The Local API for your own programs

The Local API is the full set of Phygital Mail's methods, offered on the same socket. Scripts and programs of your own can use it. The command `phygital-mail call` is a small client for it.

```bash
phygital-mail call ListAccounts
```

If `phygital-mail` is not on your PATH, type the full path of the program instead. You should see a JSON list of your accounts, printed on one line. Method names are the app's own names, such as `ListAccounts`, `Search` and `Send`. A method with arguments takes them as a JSON array:

```bash
phygital-mail call Search '[0, "invoice", 20]'
```

Here the arguments are an account ID, the words to find and a limit. Whether `0` means all accounts: not checked. The arguments of the other methods are not listed here. Not tested with a real mailbox.

An error prints as `code: message` and the command exits with 1. Use `--data-dir DIR` if the data folder is not the default.

> [!WARNING]
> A program that has the Local API token gets full access. This is more than MCP gives. It can read mail, send mail, and change accounts and settings. When the Local API is on, the app writes the token to a file named `api-token` in the data folder, readable only by you. Any program running as you can read it. Turn the Local API off when you do not need it. The token is removed when you do.

MCP and the Local API are different roles. The MCP server can only read mail and write drafts. The full Local API has no such limit. Only the **Send through MCP** setting restrains MCP sends. A send made through the full Local API is recorded in the audit log, but it does not ask you.

## If it does not connect

- Check that Phygital Mail is running and **Allow external apps and scripts** is on.
- Restart the AI app after you connect it. Claude Code needs a new session.
- If an app is missing from the list, it is not found on your Mac. The app looks for its settings folder.
- If you see an error when turning a switch on, the app's config file may be damaged. Phygital Mail does not overwrite a file it cannot read.
- If Phygital Mail quits or updates, the MCP server ends. The AI app shows it stopped, and you can start it again.

See [Troubleshooting](troubleshooting.md) for more.

## What we tested

- macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, 2026-11-24, with fake mail servers only.
- Tested with scripted clients against a fake mailbox. Not tested: the real Claude, Claude Code, ChatGPT (Codex), Antigravity and Grok apps, and their current config file formats.

## What next

- [Tools](tools.md): what an AI app can do, and the send setting.
- [Examples](examples.md): things to ask a connected app.
- [Safety](safety.md): what stays protected.
- [Privacy](privacy.md): what leaves your Mac.
- [The docs index](README.md)
