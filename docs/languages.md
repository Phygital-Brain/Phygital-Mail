# Languages

This page is for anyone who wants to change the language of Phygital Mail, or who wants to fix or add a translation.

## Which language you see

The app picks the interface language in this order:

1. The **Interface language** setting, if you chose a language.
2. Your Mac's system language, if you left the setting on **System**.
3. English, if the app has no translation for your system language.

The app matches your system language to the closest language it ships. Any Chinese language falls back to Simplified Chinese (`zh-Hans`) if no closer match exists. Any other language the app does not ship falls back to English.

## Change the interface language

1. Open the Settings window.
2. Open the **General** page.
3. Find the **Language** section.
4. Open **Interface language** and pick a language.

The first choice reads **System** and names your current system language, for example "System (English)". Each language is listed by its own name, such as Deutsch or 日本語.

## Reading language and reply language

Two more settings are about the language of mail, not the buttons. You find them on the **AI features** page.

- **Reading language**: the language of summaries, translations and Assistant answers. The default is **Same as the interface**.
- **Reply language**: the language used when the Assistant and quick replies draft mail. The default is **Match the incoming mail (default)**. The other choice is **Always the reading language**.
- **Languages not to translate**: mail in these languages shows no translation offer.

If you never set a reading language, the app uses your interface language, then your system language, then English.

## Shipped languages

The app ships 15 languages.

| Language | Name in the list |
|---|---|
| German | Deutsch |
| English | English |
| Spanish | Español |
| French | Français |
| Italian | Italiano |
| Japanese | 日本語 |
| Korean | 한국어 |
| Dutch | Nederlands |
| Polish | Polski |
| Portuguese | Português |
| Russian | Русский |
| Turkish | Türkçe |
| Vietnamese | Tiếng Việt |
| Simplified Chinese | 简体中文 |
| Traditional Chinese | 繁體中文 |

If your system language is Taiwan Chinese, the Traditional Chinese entry reads 正體中文.

Every language has the same set of texts as English. A check in the code tests that no text is missing. The app does not say how good each translation is. English is the source language.

## What stays in English

Some text does not come from the translation files, so it does not change with the interface language:

- Mail you receive and the names of your folders on the server.
- Error details that a mail server, a model service or a plugin returns.
- Messages printed by the command line tool, for example `phygital-mail mcp: Phygital Mail is not running, or its Local API is off`.
- These help pages.

The Assistant's answers follow the **Reading language** setting, not the interface language.

## Fix a translation

You need the source code and the Go tools. See the project README on GitHub for how to set them up.

1. Open `internal/i18n/<lang>.json`, for example `de.json`.
2. Find the line and change the text. Do not change the key on the left.
3. Run the generate command from the README: `go tool mygo generate`.
4. Run the tests: `go test -count=1 ./...`.
5. Send the change to the project on GitHub as a pull request.

If the meaning of an English text changes, the other languages need to be kept in step.

## Add a language

1. Copy `internal/i18n/en.json` to `internal/i18n/<tag>.json`, for example `sv.json`, and translate the values.
2. Add the language name where the language list is built, in `app/settings_general.go`. Also check that `web/src/i18n.ts` is regenerated for the web pages.
3. Run `go tool mygo generate`, then the tests.

The language does not appear in the app until a new version is built and released.

## What we tested

We tested on macOS 27.2 (Apple M2 Max) on 2026-11-24, with fake mail servers only and no real mailbox.
Not tested: reading every shipped translation on screen, and translation quality.

## What next

- [Settings reference](settings.md) for every setting
- [Getting started](getting-started.md)
- [FAQ](faq.md)
- [The docs index](README.md)
