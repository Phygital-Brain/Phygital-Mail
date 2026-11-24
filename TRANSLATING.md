# Translating Phygital Mail

This page is for anyone who wants to fix a text or add a language.

Docs, code, commands, setting keys, file names and the product name stay in English. Only the texts people see on screen are translated. See [docs/languages.md](docs/languages.md) for how the app picks a language.

## The files

- `internal/i18n/en.json` is the base. English is the source and the default language.
- `internal/i18n/<tag>.json` holds one language each, for example `de.json` or `zh-Hant.json`. The tag is a BCP 47 code (language, and a script or region when needed).
- `internal/i18n/catalog_gen.go` is generated. Never edit it by hand.
- The language name in the **Interface language** list comes from `app/settings_general.go`. A new language needs its name there.

Each text has a key (for example `settings_ui_language`) and a value. Keep every key. Change only the value.

## Fix a text

1. Open `internal/i18n/<tag>.json` and find the line. Search for the English text in `en.json` to get the key.
2. Edit the value. Keep every placeholder such as `{arg1}` exactly as it is.
3. Run the generator:

   ```bash
   go tool mygo generate
   ```

   It rewrites `catalog_gen.go`. You should see no error.
4. Run the i18n test:

   ```bash
   go test ./internal/i18n
   ```

   You should see `ok`.
5. Open a pull request. See [CONTRIBUTING.md](CONTRIBUTING.md).

To change the English text, edit `en.json` first. Then check that the other languages still say the same thing.

## Add a language

1. Copy `internal/i18n/en.json` to `internal/i18n/<tag>.json`, for example `sv.json`.
2. Translate every value. Leave the keys and the `@` entries (they describe placeholders) as they are.
3. Add the language name, in that language, where the list is built in `app/settings_general.go`.
4. Run `go tool mygo generate`, then `go test ./internal/i18n` and `go test ./app`.
5. Add a row to the status table below, with the status `machine` unless a person read it.

## What the i18n test checks

`internal/i18n/i18n_test.go` has these checks, among others:

- `TestKeysMatch`: every language has a non-empty value for every key in `en.json`.
- `TestAllSupportedLocales`: each system language tag maps to the right shipped language, a plural text works for 1 and for 5, and an argument is put into a text.
- `TestReorderedArgumentsAndPercent`: a text can use its arguments in a different order than they are passed, and a percent sign survives.

The test does not judge how good a translation reads. A person has to do that.

## Plurals

Some texts change with a number. They use the ICU plural form:

```text
{arg1, plural, one {{arg1, number, ::group-off} attachment} other {{arg1, number, ::group-off} attachments}}
```

Write the categories your language needs. The files today use these:

| Languages | Categories used |
|---|---|
| English, German, Dutch, Turkish | `one`, `other` |
| Spanish, French, Italian, Portuguese | `one`, `many`, `other` |
| Polish, Russian | `one`, `few`, `many`, `other` |
| Japanese, Korean, Vietnamese, Simplified and Traditional Chinese | `other` |

`other` is required in every plural. Do not drop `{arg1, number, ::group-off}`: it prints the number without grouping marks.

## Rules

1. English is the source. Change English first.
2. Placeholders such as `{arg1}` stay exact.
3. Write natural speech, the way popular apps in your language do. One register for the whole language.
4. Keep every fact, number and step. Do not add or remove rules.
5. No em dashes.
6. Do not call a machine translation "reviewed".

## Status of the 15 languages

| Tag | Language | Status |
|---|---|---|
| `en` | English | source |
| `de` | German | machine |
| `es` | Spanish | machine |
| `fr` | French | machine |
| `it` | Italian | machine |
| `ja` | Japanese | machine |
| `ko` | Korean | machine |
| `nl` | Dutch | machine |
| `pl` | Polish | machine |
| `pt` | Portuguese | machine |
| `ru` | Russian | machine |
| `tr` | Turkish | machine |
| `vi` | Vietnamese | machine |
| `zh-Hans` | Simplified Chinese | machine |
| `zh-Hant` | Traditional Chinese | machine |

Meaning of the statuses:

- `machine`: made by AI, not checked by a person.
- `reviewed-by-ai`: a second AI read it as a native speaker.
- `reviewed`: a native speaker read it.

The repository holds no record that a person reviewed any language, so all are marked `machine`. If you reviewed one, say so in your pull request and the maintainer updates the table.
