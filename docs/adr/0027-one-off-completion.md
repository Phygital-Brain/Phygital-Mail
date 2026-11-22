---
status: accepted
---

# One-off completions go through `complete`, and restoring happens only through the `reply` it returns

Instant replies, the one-line mail summary (gist), compaction, the plugin `llm.complete`, body translation, the judge that lets a model answer on the user's behalf, and connection tests are all **one-off completions**: no tools and no history, one round and done, then fetch the text. They all call `Service.complete(ctx, feature, req, max)`. Tagging (`mask.Tag`; an empty `feature` keeps the tag already on ctx), getting the engine, limiting to one round, reading and truncating events, and dropping the token on 401 are all done inside `complete`. The temporary engine used by the test service goes through `runText`, which sits below it.

`complete` returns `reply{Text, Usage}`. For a `Raw` request, `Text` is the model's original output and still holds placeholders. The caller first parses the JSON or HTML, then calls `reply.Restore` / `reply.RestoreHTML` on the parsed values ([0025](0025-mask-at-cloud-egress.md) requires parsing before restoring). Callers no longer take a `Masker` to restore by themselves. There are only two exceptions, and neither takes a `Masker` to restore `reply`. The judge that answers for the model hands the `Masker` to `ai.NewGenJudge`, which restores before validating the answer. Body translation must mask before splitting into segments.

## Considered Options

- **Fold auditing into `complete` too**: not adopted. Auditing stays with the caller. An audit records "what ran on which target", and it does not map one to one to calls. Translating one mail records one entry but needs several segment calls, and records nothing on a cache hit. Plugin translation and model translation share one record. Compaction and connection tests never record audits.
- **`runSkill` and compose assist (`AssistSkill`) also go through `complete`**: not adopted. `runSkill` streams text to the UI, and translation must first hold back sentinel text. Compose assist goes through conversation tasks and proposals (`claimRun`, `drive`, `job.host`). For them, `complete` would need an extra event channel and a host callback, so the interface would grow wider, and each of these has only one caller.
- **Make the `Raw` result a type that is not a string, restorable only after `Unmarshal`**: not adopted. Instant replies must first strip code fences themselves, and the judge answer is parsed in the `ai` package. Neither fits.
- **A separate `completion` struct for the parameters**: not adopted. It reuses `ai.Request` directly, and `complete` forces `MaxTurns = 1`.

## Consequences

- When adding a one-off AI feature, use `complete`. Do not call `e.Run` yourself. If it needs an audit, record it before calling `complete`.
- To decide between "plugin translation" and "model translation", look at `Settings.Translator`. Do not look at the model reference used at run time: the reference of a plugin model, `plugin/<name>/<id>`, also carries the `plugin/` prefix ([0020](0020-plugin-models-host-sdk.md)). Because of this, compose assist once recorded an extra `plugin:<name>/<id>/translate` audit for a plugin model run.
