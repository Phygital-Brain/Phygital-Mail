---
status: accepted
---

# Conversations live in SQLite, one row per message, not JSONL

Conversations of the Assistant (messages, runs, approvals, references, summaries) stay in `mail.db`. A message is no longer part of a whole `conversations.state` that is rewritten each time. It is one row, ordered by a sequence number that only grows within the conversation and is never reused. Draft changes, approval completion and audit rows must be committed in the same transaction (the at-most-once rule of [0004](0004-permission-gateway-taint.md) depends on this). Moving messages or approvals into files would split this transaction across two stores.

## Considered Options

- **One JSONL file per conversation** (what Claude Code, Codex and pi do): Their pending approvals live only in memory, and the process exit counts as cancel. Tool effects are also not in another database that needs atomic commit. So append-only files are enough for them. The systems that must keep approvals across restarts all use a database: Goose (#4648), opencode (#10597), nanobot (#5943) and OpenClaw (#98236) all migrated from files to SQLite. Claude Code 0.2.113 migrated from SQLite to JSONL because the better-sqlite3 native module could not be installed (anthropics/claude-code#978). Go and the SQLite built into mygo do not have this problem.
- **Only messages in JSONL, approvals stay in the database**: We would need a commit point for "how many lines the file was written to" and a reconcile step at startup. No system in our research does this.
- **Keep the whole blob**: Each save rewrites the whole conversation, indexes are inferred from position, and a rollback rewrites the whole thing.

## Consequences

- A rollback deletes the rows after some sequence number. The sequence number is assigned by a counter on the conversation, and it is not reused after rows are deleted.
- The database changes to `auto_vacuum=INCREMENTAL`, and `incremental_vacuum` runs in batches when idle. An existing database gets one VACUUM at startup, and if free disk space is not enough, it waits until the next time. After a conversation is deleted, when enough free space exists (at least 64 MiB and 25% of the file), it is handed back to the file system. We do not promise unrecoverable deletion (`secure_delete` is not turned on).
- The migration is a Go backfill at startup. It splits conversations into rows one by one. A bad conversation is skipped and its old data is kept. Before the migration, a copy of `mail.db` is made, and the next version deletes it. After `user_version` is raised, old versions cannot open the new database.
