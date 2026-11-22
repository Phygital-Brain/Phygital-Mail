---
status: proposed
---

# Masking can use a recognition model to find names and addresses: AstrLink Guard, pure Go inference, CoreML on Mac

The rules in [0025](0025-mask-at-cloud-egress.md) can only find values by format. They cannot find names in the mail body, addresses in signatures, foreign phone numbers without `+`, or passwords with no word like "password" in front. Following [magpie](https://github.com/yetone/magpie) (`internal/pii`), **masking** gets an optional **recognition model** (see GLOSSARY): [AstrLink Guard](https://huggingface.co/QuantumNous/astrlink-guard) (Apache-2.0), a 12-layer MiniLM int8 token classifier. It supports Chinese and English and is 39 MB. The inference code is ported from magpie (MIT) and runs in Go without cgo. On Mac it calls CoreML through a Swift bridge. The reason 0025 skipped NER was "ONNX needs cgo". That no longer holds.

- **Switch**: off by default, turned on in settings. The model is downloaded only when the switch is turned on, and the switch counts as on only after the download finishes and passes verification. If the download fails or is cancelled, the switch jumps back to off and shows the reason. The part already downloaded is kept and resumed next time. Turning on the recognition model also turns on the **Person name** category. Turning off the recognition model leaves Person name as it is, and it does not turn off with it.
- **Download**: three files at a pinned revision are downloaded from Hugging Face and checked by sha256. On failure it switches to hf-mirror automatically. It uses the system proxy. The files go under `cache/` in the data directory. They can be downloaded again if lost, and they do not move with the data directory. If the recognition model is on but the files are gone (the cache was cleared), only the rules are used, even if the model is still loaded in memory, and the files are downloaded again in the background. If this download fails, settings shows the reason. It is not retried for 5 minutes or until settings change, so that offline use does not trigger a download on every request.
- **Labels and categories**: follow the magpie mapping, but drop dates and links (links belong to the LINK rule).
  - Person name → **Person name**
  - Address → new category **Address**
  - Account (user name, bank account) and IP address → new category **Account**
  - Phone → **Phone**
  - Email → **Email**
  - Secret → **Secret**

  Address and Account are found only by the recognition model and are on by default. When the recognition model is off, they do nothing.
- **Threshold**: fixed at 0.8, the publisher's default, with no setting. Compared with the publisher's fp32 model at 0.8, the extra and missed hits of both backends are also the closest at 0.8. There is no need to set them apart.
- **Which text is read**: the same as the rules, including the system prompt, user input, mail, tool results and history. Only tool definitions are excluded. Background features (auto-labeling, auto-summary) also go through the recognition model, because masking happens at the egress, and does not distinguish foreground from background.
- **Merging**: the user's rules and words are handled first. When a recognition model result overlaps a built-in rule result, the rule wins, because the rule's category and boundary are more precise (for example, an email hides only the user name and keeps the domain).
- **Known value table**: values found by the recognition model are recorded in the global known value table. After that they are matched against the original in any text, as display names are used to find person names now. The length floor of `shortName` is reused, and the allowlist can exclude values. Accounts (including IP addresses) are the exception: they are masked only in the text where the recognition model found them. Brand and project names (`Phygital Mail`, `magpie`) are often taken as accounts, and if they entered the table they would be masked everywhere. After the recognition model is turned off, the values it recorded are no longer masked at once, and placeholders already sent are still restored.
- **False positive filter**: recognition model results first pass a filter, and then go to the category switches:
  - A secret must be at least 8 characters and not a single symbol (the same as the length requirement the rules have for secrets);
  - Pure hexadecimal of 3, 6 or 8 digits is not treated as a secret (mostly color values or short hashes, and verification codes still belong to the CODE rule).

  Every filter added later needs a matching sample in `core/ai/mask/guard/testdata/eval.json`, and then a check on a sample of real mail.
- **Inference**:
  - **All platforms**: pure Go (`core/ai/mask/guard`), using at most half of the CPU cores and no more than 4.
  - **Mac**: uses CoreML (`native/guardcoreml`). Like `native/systemtranslate`, it is a Swift dylib that Go loads with purego, so [0001](0001-pure-go-no-cgo.md) does not change. The CoreML program is generated locally from the downloaded model weights and compiled once on first use. If the dylib is missing, or CoreML cannot open, or inference fails, it falls back to pure Go. This does not count as an error.
- **Cache**: cached in memory by "text hash + model revision + backend". It is not written to the database, the same as the placeholder table (0025).
- **On error, use only the rules**: when the recognition model is on but the files are missing, loading fails or inference fails, this request is masked with the rules only and sent as usual. The reason for the error is shown only next to the recognition model switch in settings, and it does not interrupt foreground features. This is an exception to "on error, do not send" in 0025: the recognition model is an extra on top of the rules, and when it fails we fall back to the protection level 0025 had originally.
- **Visibility**: each hit in the masking log shows its source, a rule or the recognition model. The user can see where a false positive comes from and then decide whether to add an allowlist entry.

## Considered Options

- **OpenAI Privacy Filter** (the other magpie model): 1.6 GB, needs a downloaded native program `pf-serve` (ggml) that runs as a separate process. What it additionally masks is mostly values in code, which mail does not need.
- **Call CoreML through cgo** (the magpie way): breaks 0001. The Swift bridge only needs to export 6 C functions, and Phygital Mail already has a ready pattern for it.
- **Send ObjC messages directly with purego/objc** (like `notify_darwin.go`): no extra dylib, but objects such as `MLMultiArray`, `NSError` and the feature provider must be handled by hand one by one, which is error-prone.
- **ONNX Runtime**: every platform would need to ship a dynamic library of about 20 MB. This model is a single network, so a hand-written Go implementation is enough. Magpie says its results match ONNX Runtime running the int8 model (we have not checked).
- **Apple NaturalLanguage (the person name type of `NLTagger`)**: no download, but it works only on Mac and can find only person, place and organization names. It cannot find addresses or phone numbers. It was not evaluated.
- **Bundle it with the app**: works offline, but users who do not use AI would also install 39 MB more.
- **On by default** (magpie): every user must download 39 MB. On Windows and Linux each mail costs several hundred milliseconds of CPU. Things the user did not ask for should not be done by default (the spirit of [0010](0010-ai-off-by-default.md)).
- **Fail the whole request when the recognition model fails** (the 0025 way): safer, but when the model files are cleared or inference fails, the Assistant, summaries and translation would all stop, while the rules themselves still work.
- **A separate category for model-found person names**: this would allow using only the recognition model without display name matching. But for the user a person name is a person name, and it should not become two switches because of a different source.
- **Put accounts under "ID and financial numbers"**: in real mail, most accounts the recognition model marks are user names, not financial numbers.
- **Let the user tune the threshold** (magpie): the evaluation already gives a good value, and false positives are handled with the allowlist.
- **Store model results in the database**: no rerun after a restart, but values found in deleted mail would stay forever and a separate cleanup would be needed. The reason is the same as why 0025 does not store the placeholder table in the database.

## Consequences

- **Speed** (M5 Max, the latest 300 real mails, median 579 tokens):
  - **Pure Go (4 cores)**: per mail p50 249 ms, p99 2.3 s, 95 s in total for 300 mails.
  - **CoreML**: per mail p50 4 ms, p99 54 ms, 2.1 s in total for 300 mails. The compute plan puts most of the model on the GPU.
  - On Windows and Linux, when a background feature (auto-labeling) processes mail in large batches, it fills the cores given to the model.
- **For the same mail, Mac and other platforms will not mask exactly the same**: both backends approximate the int8 weights, and scores fluctuate near the threshold. Compared with the publisher's fp32 model (ONNX Runtime) on 336 text segments, fp32 finds 448 spans at 0.8:
  - **CoreML (fp16)**: 426 the same, 22 extra, 22 missed.
  - **Pure Go (int8 compute)**: 408 the same, 44 extra, 40 missed.
  - CoreML is closer to the original, and its deviation is about half that of pure Go.
- **Effect**: on 36 labeled mails (53 should be masked, 129 should not):
  - **Model only**: fp32 masks 48, pure Go 50, CoreML 47, and each over-masks 2. The extra `(415) 555-0132` and "Joe" that pure Go masks were not found by fp32 itself, so that is approximation error that happened to be right.
  - **Rules plus model**: pure Go masks 53, CoreML 51.
  - **Rules only**: masks 9.
  - In real mail, the Account and Secret categories give the most doubtful hits. Accounts include brand names, project names and promo codes. Secrets include single symbols, very short strings and color values. The filter above and "accounts do not enter the known value table" were made for them.
- **How to run the evaluation**: the labeled mail evaluation and the fp32 comparison are both tests in `core/ai/mask/guard` with an environment variable switch, and they are skipped when the variable is not set. The fp32 comparison has two steps. The first run writes out the tokens of each window. After ONNX Runtime computes the logits, a second run does the comparison.
- **What must be maintained**:
  - The ported amd64/arm64 assembly kernels.
  - The CoreML program `coreml.mlmodel`, which must be regenerated with `coreml_gen.py` when the model revision changes.
  - The new dependency `clipperhouse/uax29`, used to split characters during tokenization.
- **Text in settings**: the wording in 0025 that says "NER is not in the first version, and settings says so plainly" must be changed. The limits of the recognition model must be written as they are: false positives, Chinese and English only, and text inside screenshots is not processed.
- **Less is masked on error**: while the recognition model has an error, names, addresses and accounts are sent unchanged, and the user can see the reason only by opening settings.
- **Background cost**: on Windows and Linux, auto-labeling costs several hundred milliseconds more CPU for each new mail.
- **Prompt cache**: it breaks once after the recognition model is turned on or off, or after the backend or the model revision changes.
