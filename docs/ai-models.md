# AI models

This page is for anyone who wants the Assistant, summaries, translation and writing help to work.

![Two panels compare a message you see with the same message as the AI sees it, where the phone number, card number, code and email name are swapped for the labels PHONE, BANK_CARD, CODE and EMAIL.](images/masking.png)

- [What a model is for](#what-a-model-is-for)
- [Open the models page](#open-the-models-page)
- [Add a cloud service with an API key](#add-a-cloud-service-with-an-api-key)
- [Use your ChatGPT or Grok plan](#use-your-chatgpt-or-grok-plan)
- [Use a local gateway](#use-a-local-gateway)
- [Choose which model does which task](#choose-which-model-does-which-task)
- [Apple Intelligence](#apple-intelligence)
- [Models that run on your Mac](#models-that-run-on-your-mac)
- [The recognition model](#the-recognition-model)
- [On-device translation](#on-device-translation)
- [The model catalog](#the-model-catalog)
- [Where your keys are kept](#where-your-keys-are-kept)
- [What we tested](#what-we-tested)

## What a model is for

Phygital Mail has no model of its own for writing. Summaries, translation, writing help, smart views and the [Assistant](assistant.md) all use a model service you add. A model service is a company or program that runs an AI model and answers requests.

A service can have two jobs:

- **Generate**: write text. This is for summaries, translation, writing and Assistant chats.
- **Judge**: answer fixed questions fast. This is for classification, notification filtering, code detection and action routing. One key can turn on both.

If no service can generate, those features are unavailable and the Assistant tells you it needs a model service.

## Open the models page

1. Open **Settings**.
2. In the group **Intelligence & extensions**, click **Models**.

The page is titled **Models**. A **Services** list shows each service with its status: **OK**, **Untested** or **Key invalid**. Right-click a service and choose **Test connection** to check it. A good test reads for example "Connected · 240 ms".

<!-- image to add: models-page.png (The Models page with a Services list that shows one service marked OK and one marked Untested, and the Usage card with Generate, Judge and Small tasks.) -->

## Add a cloud service with an API key

1. On the **Models** page, click **Add service**.
2. Under **API key**, pick a provider: **OpenAI**, **Anthropic**, **TypeSafe**, or **Other service**.
3. Paste the key into **API key**. Use **Show API key** to check what you pasted.
4. Leave **Address** as it is for the three named providers. For **Other service**, enter the address of the service.
5. Under **Capabilities**, turn on **Generate**, **Judge**, or both. If a provider offers several formats, pick one under **Generate format** or **Judge format**.
6. Pick at least one model to generate with. Once the key is filled in, the app asks the service for its model list ("Fetching /models…"). Click a model to select it, or use **Add a model ID** if the service does not list its models.
7. Click **Test connection**, then **Add**.

If a test fails, the dialog says **A test failed; you can still add it and fix it later**. Possible results are **Invalid API key**, **Access denied**, **Timed out** and **Connection failed**.

Formats the app knows: OpenAI Responses, Chat Completions and Anthropic Messages for generating. OpenAI Decisions and TypeSafe System One for judging. A service that has no judge format uses its generate model to judge, more slowly.

**Other service** has quick presets under **Common**: OpenRouter, Vercel AI Gateway, LiteLLM and a local gateway. OpenRouter and Vercel AI Gateway are cloud services. The key goes to that service.

## Use your ChatGPT or Grok plan

You can sign in with a plan you already pay for instead of using an API key.

1. Click **Add service**.
2. Under **Subscription**, click **Your ChatGPT plan** or **Your SuperGrok or X Premium plan**.
3. Click **Continue with ChatGPT** or **Sign in with SuperGrok**. Your browser opens the sign-in page.
4. Finish signing in. The app continues by itself.

If the page does not open, click **Reopen**. If it says port 1455 is in use, close any Codex CLI that is signing in and try again. A ChatGPT account may be refused with **This ChatGPT account isn't eligible for subscription sharing**. Under a subscription, the generating model judges too.

## Use a local gateway

A local gateway is a program on your own Mac that offers a model through an address such as `http://127.0.0.1:PORT/v1`. Phygital Mail does not run one for you.

1. Start your gateway first.
2. Click **Add service**, then pick **Other service**.
3. Choose the **Local gateway** preset (or **LiteLLM**). Type the port and path.
4. Leave the key empty if your gateway needs none.
5. Click **Test connection**, then **Add**.

Text sent to a local gateway stays on your Mac only if the gateway itself runs the model on your Mac. If the gateway forwards to a cloud model, the text goes there. Check what your gateway does.

## Choose which model does which task

The **Models** page has a **Usage** card with three choices:

| Choice | Used for |
|---|---|
| **Generate** | Summaries, translation, writing and Assistant chats. |
| **Judge** | Classification, notification filtering, code detection and action routing. |
| **Small tasks** | Summaries, translation and quick replies can use a cheaper model. The default is **Same as the default model**. |

If the default generate service cannot connect, the card shows an alert with **Fix**. **Decision threshold** sets how sure a judge must be to count as yes. The range is 50% to 95%, default 80%. Higher is stricter.

Deleting a service asks you to confirm. Skills that used it fall back to the default model, and its key is removed from the Keychain.

In an Assistant conversation you can pick another model or **Reasoning effort** with the `/` menu. See [The Assistant](assistant.md).

## Apple Intelligence

On a Mac, the **Services** list can show **Apple Intelligence** with the line **On-device intelligence · Generate · Judge**. It runs on your Mac and nothing leaves it, so it is not masked.

- It appears only when the app build includes its helper. Whether the Mac's system model is ready is checked when it is used.
- It offers two models: one for **Small tasks** (the code describes it as on-device summaries and quick replies) and one for **Judge** (on-device classification and labeling).
- It has a limit. When instructions or input are too long for the on-device model, the request fails as unavailable.
- It has nothing to edit. Right-click it and choose **Test connection** to check it.

It is not offered as the default model for **Generate**, so the Assistant does not use it. This comes from the code (the Apple model is marked as a small-task model). Not tested on a Mac.

## Models that run on your Mac

Some plugins ship a model whose files are downloaded to your Mac. They appear in a **Local models** section with the note: models that run on this computer, downloaded only when you ask, and what they read stays here.

Each row shows a state: **Not downloaded**, **Downloading**, **Checking files**, **Downloaded**, or an error such as **Needs more memory than this computer has**. Buttons are **Download**, **Cancel**, **Download again** and **Remove files**.

This section is empty unless a running plugin offers such a model. See [Add-ons](addons.md).

## The recognition model

The recognition model is a small model that finds private values for [masking](privacy.md). It runs on your Mac, not on a model service. It finds names, addresses, accounts, phone numbers, email addresses, keys and card numbers that simple rules miss.

- Turn it on in **Settings**, group **Privacy & security**, page **Privacy masking**, section **Recognition model**.
- Turning it on first downloads its files, 39 MB, from Hugging Face or a mirror. The app checks the files against a known checksum.
- It runs on CoreML (Apple's on-device engine) when it can, otherwise on the CPU. The page says which.
- It reads Chinese and English only, and not text in images. It makes mistakes. The allowlist fixes a wrong hit.
- If its files go missing, the rules alone mask until it downloads them again.

## On-device translation

On macOS 26 or later, the app can use the Mac's own Translation framework. It runs on your Mac and is not masked. It is not offered on older macOS versions, or in a build without its bridge.

The language packs are not in Phygital Mail. If a language is missing, the app says: download these languages in **System Settings**, **General**, **Language & Region**, **Translation Languages**, then translate again.

With no model service set up, the compose window says that you can only translate the draft with the translation plugin. See [Languages](languages.md).

## The model catalog

To show model names and sizes, the app reads a public catalog from `https://models.dev/api.json`. It fetches the list in the background and keeps it in the data folder. It refreshes when the copy is a day old, or after six hours when a model is not in the list.

The catalog gives display names and the context window (how much text a model can read at once). It is a download of a public list. Whether the request carries anything about you: not checked.

## Where your keys are kept

API keys live in the macOS Keychain, not in the app's files. The page says they are never shown in the interface or logs. Subscription sign-ins keep their refresh token there too. If you change a service's address, the app asks you to enter the key again.

Deleting a service removes its key from the Keychain.

> [!NOTE]
> A cloud model sees the text you give it. Masking replaces private values before sending. A model you run through a gateway, a plugin or an AI app you connect has its own rules. See [Privacy](privacy.md) and [Safety](safety.md).

## What we tested

- macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, 2026-11-24, with fake mail servers only.
- Tested with scripted fake model services. Not tested: a real API key, the ChatGPT and SuperGrok sign-in, Apple Intelligence, the local recognition model download, and on-device translation.

## What next

- [The Assistant](assistant.md): what the model does for you.
- [Privacy](privacy.md): masking and what leaves your Mac.
- [Languages](languages.md): reading and reply languages.
- [Add-ons](addons.md): plugins that add models.
- [The docs index](README.md)
