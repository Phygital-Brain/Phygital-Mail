# Updates

This page is for anyone who wants to know how Phygital Mail gets a new version.

- [What the app does by itself](#what-the-app-does-by-itself)
- [Update by hand](#update-by-hand)
- [Stay on one version](#stay-on-one-version)
- [Go back to an older version](#go-back-to-an-older-version)
- [For maintainers: publish a release](#for-maintainers-publish-a-release)
- [What an update never touches](#what-an-update-never-touches)

## What the app does by itself

The app includes the MyGo updater plugin. Every build that is not a Microsoft Store package loads it. The plugin's own text says it checks for new versions once a day by default, shows the release notes, and offers to install, skip or remind you later. It keeps your choices in a file called `updater.json` in the app's user data folder: whether to check automatically, whether to install without asking, the version you skipped, and when it last checked.

The app also reads the update source on its own schedule. It asks once about a minute after start and then every 6 hours. If a newer version exists, an **Update Available** card shows above **Settings** with the version number. When an update already installed itself, the card says **Relaunch to Update**. In **Settings**, **About** shows **Check for Updates**, which becomes **Update to {version}** when a newer version is known. The **Phygital Mail** menu in the window also has **Check for Updates**.

The update source is the [GitHub Releases](https://github.com/Phygital-Brain/Phygital-Mail/releases) of this repository (`updates` in `mygo.config.ts`). Each release has the app as a `.tar.gz` file and a small update file for each platform, with the version, the release notes and a signature.

> [!IMPORTANT]
> The app installs an update only if its signature matches the public key built into the app. We sign updates with our own key, not with Apple. So a changed or fake download is refused, even though the app has no Apple signature.

Not tested yet: a full update from one published release to the next. The first release will be the first real test.

## Update by hand

1. Quit Phygital Mail.
2. In the repository, get the code you want (for example, pull the latest commits).
3. Build again with the steps in [Set up your computer](setup-computer.md#build-the-app).
4. Replace `Phygital Mail.app` in Applications with the new build.
5. Open the app.

The app version is on the **About** page of **Settings**, written as **Version** with the system and chip, for example `darwin/arm64`. The build takes its version from the `version` line in `mygo.config.ts`.

One more rule protects you here. The window and the engine must run the same version. If an older engine is still running in the background, started by you with `phygital-mail --headless`, the new window refuses to replace it. It shows: "Phygital Mail {old} is running in the background, started with phygital-mail --headless; this is Phygital Mail {new}. Stop it, then open Phygital Mail again." If the window started the old engine itself, the new window stops it and starts a new one.

## Stay on one version

When a new version shows, the update window lets you skip it. The skipped version is saved in `updater.json`. You can also turn off automatic checks and automatic installs there. The exact labels of that window were not tested.

## Go back to an older version

You go back by building an older commit or tag of the repository, then replacing the app.

> [!WARNING]
> The local database has a version number. The code defines an error for a database that is newer than the app: "database schema is newer than this version". An older app does not open data from a newer version. If you go back across a database change, the older app may not start. Export your account settings first, and copy your data if you need it. See [Undo and backups](undo-and-backups.md). How the app tells you about this error on screen was not tested.

## What an update never touches

A new build replaces only the app bundle. Your data is in other places:

- Your mail data is in the encrypted image `~/Library/Application Support/Phygital Mail/Mail.sparsebundle`.
- The disk key and your account passwords are in the macOS Keychain.
- Your mail on the servers is not part of the app at all.

When a newer app opens the old data, it upgrades the database in place. That is why going back can fail (see above). Your settings file has its own version number and the app converts old settings when it loads them.

See [Where your data lives](where-your-data-lives.md) for the full list.

## For maintainers: publish a release

1. Add a `## x.y.z` section to `CHANGELOG.md`, and set `version` in `mygo.config.ts` to the same number. The section becomes the release notes.
2. Push a tag `vx.y.z`. The release workflow (`.github/workflows/release.yml`) builds with the secret update key from the CI secret `MYGO_UPDATER_PRIVATE_KEY` and makes a draft GitHub release, with the app, the update files and their signatures.
3. Check the draft, then publish it. Installed apps see the newest published release.

The secret key lives only in the maintainer's password manager and in the CI secret `MYGO_UPDATER_PRIVATE_KEY`. Never put it in the repository. If it is lost, installed apps can never update again. Anyone who has it can ship code to every user.

The repository must be public, because installed apps read the releases without signing in.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
We built the app with the update key and checked that the build writes the update files. Not tested: a full update between two published releases, and going back to an older version.

## What next

- [Set up your computer](setup-computer.md): build, install and remove the app.
- [Where your data lives](where-your-data-lives.md): what stays when you update.
- [Undo and backups](undo-and-backups.md): keep a copy before you change versions.
- [The docs index](README.md)
