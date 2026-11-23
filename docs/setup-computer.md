# Set up your computer

This page is for someone who wants to run Phygital Mail on a Mac. You leave with the app built from source, installed in Applications, and a clear list of what to delete if you ever remove it.

- [What you need](#what-you-need)
- [Build the app](#build-the-app)
- [Install it in Applications](#install-it-in-applications)
- [Where things are on disk](#where-things-are-on-disk)
- [Update by rebuilding](#update-by-rebuilding)
- [Remove the app and all its data](#remove-the-app-and-all-its-data)
- [What we tested](#what-we-tested)

## What you need

- A Mac. The built app in this repo is for Apple silicon (`darwin-arm64`).
- Go 1.27.4 and Bun 1.4.2. These are the versions in `mise.toml`.
- The Swift compiler (`xcrun swiftc`, from Xcode or the Command Line Tools). Three build scripts use it for small Mac helpers: Apple Intelligence, on-device translation and the recognition model bridge. The Apple Intelligence script targets macOS 26, so it needs an SDK that has it. Which Xcode version you need is not tested.
- The source code, from the `Phygital-Brain/phygital-mail` repository on GitHub.

## Build the app

All commands run from the `app/` folder of the repository. First make sure Go and Bun are on your `PATH`, in the shell you use for the build.

1. Install the web page dependencies.

```bash
cd web && bun install --frozen-lockfile && cd ..
```

You should see Bun list the packages it installed, then return to the `app/` folder.

2. Build the Apple Intelligence helper.

```bash
scripts/build-apple-intelligence.sh
```

3. Build the recognition model bridge.

```bash
scripts/build-guard-coreml.sh
```

4. Build the on-device translation helper.

```bash
scripts/build-system-translate.sh
```

Each script ends quietly when it works. It writes its file under `resources/darwin-<arch>/`.

5. Build the app. The two flags skip the disk image and Apple notarization, which a local build does not need.

```bash
go tool mygo build -skip-dmg -skip-notarize
```

When it finishes, the app is in `dist/darwin-arm64/`.

> [!NOTE]
> Without a signing identity set, the build signs the app ad hoc (`mygo.config.ts`). It is not notarized. Because you built it on this Mac, it does not carry the download quarantine mark, so macOS opens it without the "downloaded from the internet" prompt.

## Install it in Applications

1. Open the folder `dist/darwin-arm64/` in Finder.
2. Drag `Phygital Mail.app` into your **Applications** folder.
3. Open it from Applications. The first start creates your encrypted data (see [Where your data lives](where-your-data-lives.md)).

You can also run it straight from `dist/darwin-arm64/`.

If you copy with the shell, one command does it:

```bash
cp -R "dist/darwin-arm64/Phygital Mail.app" /Applications/
```

If an older copy is there, quit the app first and replace it.

## Where things are on disk

| What | Where |
|---|---|
| The app | `Phygital Mail.app` (in `dist/darwin-arm64/`, or in Applications after you copy it) |
| Encrypted data image | `~/Library/Application Support/Phygital Mail/Mail.sparsebundle` |
| The data folder while the app runs | `~/Library/Application Support/Phygital Mail/Mail` (the image mounted here) |
| Update choices | `updater.json`, in the app's user data folder (see [Updates](updates.md)) |
| Disk key | macOS Keychain, service `phygital-mail-vault`, account `disk-key` |
| Mail account passwords | macOS Keychain, service `phygital-mail` |

The image is AES-256 encrypted. Its key is random and stays in the Keychain, so you never type it. It holds the database, attachments, outbox and image cache. The image can grow up to a 200 GB ceiling, but it takes only the space its files use. While the app runs, the image is mounted in the `Mail` folder. When the app quits, the app detaches it.

The window and the engine (the "backend") are two processes. Closing the window can leave the engine running in the background, so new mail keeps coming in. The **Background receiving** setting in **Settings** decides this. It has three choices: **Stop when the window closes**, **Keep after closing, stop on quit** (the default) and **Always keep receiving**. See [Notifications and sync](notifications-and-sync.md).

## Update by rebuilding

This build has no update feed, so you update by building again (see [Updates](updates.md)).

1. Quit Phygital Mail. Use **Quit** from the menu.
2. In the repository, get the version you want.
3. Run the build steps above. The helper scripts only need to run again if their Swift files changed.
4. Replace `Phygital Mail.app` in Applications with the new one.
5. Open it. Your mail and settings are still in the encrypted image.

## Remove the app and all its data

Removing the app alone leaves your encrypted data and Keychain items behind. To remove everything:

1. Export your account settings if you want them later: **Settings**, an account, **Export…**. The export has no passwords and no mail.
2. Quit Phygital Mail completely. Use **Quit** in the **Phygital Mail** menu. If the engine keeps running in the background, end it in Activity Monitor before you go on. The process name was not checked.
3. Drag `Phygital Mail.app` from Applications to the Trash.
4. Delete the folder `~/Library/Application Support/Phygital Mail`. It holds `Mail.sparsebundle` (all your mail data) and `updater.json`.
5. Open **Keychain Access**. Search for `phygital-mail`. Delete the items with service `phygital-mail-vault` and service `phygital-mail`.
6. Empty the Trash.

> [!CAUTION]
> Deleting the sparsebundle deletes your local mail cache, drafts, outbox and attachments for good. Mail on your servers is not touched. If you delete the Keychain key `phygital-mail-vault` and keep the image, nobody can open the image again, you included.

Other macOS files, such as notification permissions, were not checked. macOS may keep small entries for them.

## What we tested

- The app was tested on macOS 27.2 (Apple M2 Max) on 2026-11-23, with fake mail servers only. No real mailbox was tested.
- Starting the app took about 1.2 seconds. About 0.6 seconds of that is opening the encrypted disk. Opening the window again took about 22 ms.
- New mail on the inbox arrives by IMAP IDLE (push).
- The steps on this page were written from the code and the build files. We did not run the build or the removal steps while writing. Treat them as not tested on a clean Mac.

## What next

- [Getting started](getting-started.md): open the app and add your first account.
- [Updates](updates.md): how updating works in this build.
- [Where your data lives](where-your-data-lives.md): what is inside the encrypted image.
- [The docs index](README.md)
