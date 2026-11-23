# Updates

This page is for anyone who wants to know how Phygital Mail gets a new version. You leave knowing what the app does by itself in this build, how to update by hand, how to stay on one version, and what an update never touches.

- [What the app does by itself](#what-the-app-does-by-itself)
- [Update by hand](#update-by-hand)
- [Stay on one version](#stay-on-one-version)
- [Go back to an older version](#go-back-to-an-older-version)
- [What an update never touches](#what-an-update-never-touches)

## What the app does by itself

The app includes the MyGo updater plugin. In `cmd/phygital-mail/gui.go` it is loaded for every build that is not a Microsoft Store package. The plugin's own text says it checks for new versions once a day by default, shows the release notes, and offers to install, skip or remind you later. It keeps your choices in a file called `updater.json` in the app's user data folder: whether to check automatically, whether to install without asking, the version you skipped, and when it last checked.

The app also reads the update source on its own schedule. It asks once about a minute after start and then every 6 hours. If a newer version exists, an **Update Available** card shows above **Settings** with the version number. When an update already installed itself, the card says **Relaunch to Update**. In **Settings**, **About** shows **Check for Updates**, which becomes **Update to {version}** when a newer version is known. The **Phygital Mail** menu in the window also has **Check for Updates**.

> [!IMPORTANT]
> A build made from this repository has no update feed. `mygo.config.ts` says so in a comment: "no update feed. Updates come from a local rebuild". The MyGo updater reports itself as enabled only when the build was made with an update feed and signing key. Without them, the app never installs a new version by itself. What the **Check for Updates** window says in this case was not tested.

So the daily GitHub check exists in the code, but your build does not use it unless it was built with an update feed.

## Update by hand

1. Quit Phygital Mail.
2. In the repository, get the code you want (for example, pull the latest commits).
3. Build again with the steps in [Set up your computer](setup-computer.md#build-the-app).
4. Replace `Phygital Mail.app` in Applications with the new build.
5. Open the app.

The app version is on the **About** page of **Settings**, written as **Version** with the system and chip, for example `darwin/arm64`. The build takes its version from the `version` line in `mygo.config.ts`.

One more rule protects you here. The window and the engine must run the same version. If an older engine is still running in the background, started by you with `phygital-mail --headless`, the new window refuses to replace it. It shows: "Phygital Mail {old} is running in the background, started with phygital-mail --headless; this is Phygital Mail {new}. Stop it, then open Phygital Mail again." If the window started the old engine itself, the new window stops it and starts a new one.

## Stay on one version

In this build you do not need to do anything. It stays on the version you built until you build again. Do not rebuild from a newer commit, and the app does not change.

If you do run a build that has an update feed, the updater window lets you skip a version. The skipped version is saved in `updater.json`. You can also turn off automatic checks there. The exact labels of that window were not tested.

## Go back to an older version

You go back by building an older commit or tag of the repository, then replacing the app.

> [!WARNING]
> The local database has a version number. The code defines an error for a database that is newer than the app: "database schema is newer than this version". An older app is built to refuse to open data that a newer app has changed. If you go back across a database change, the older app may not start. Export your account settings first, and keep a copy of the data if you need it. See [Undo and backups](undo-and-backups.md). How the app tells you about this error on screen was not tested.

## What an update never touches

A new build replaces only the app bundle. Your data is in other places:

- Your mail data is in the encrypted image `~/Library/Application Support/Phygital Mail/Mail.sparsebundle`.
- The disk key and your account passwords are in the macOS Keychain.
- Your mail on the servers is not part of the app at all.

When a newer app opens the old data, it upgrades the database in place. That is why going back can fail (see above). Your settings file has its own version number and the app converts old settings when it loads them.

See [Where your data lives](where-your-data-lives.md) for the full list.

## What next

- [Set up your computer](setup-computer.md): build, install and remove the app.
- [Where your data lives](where-your-data-lives.md): what stays when you update.
- [Undo and backups](undo-and-backups.md): keep a copy before you change versions.
- [The docs index](README.md)
