---
status: proposed
---

# IMAP sync imports UIDs below the cursor that local storage lacks

An IMAP folder's cursor is `UIDVALIDITY:UID`, and new mail is found only with `UID SEARCH UID last+1:*`, above the cursor. This assumes the server gives out UIDs in arrival order, and that a FETCH that returns OK left no message out. Some IMAP gateways to Exchange break both:

- Their UIDs are not in arrival order. In one measured inbox, mail that arrived at 00:11 had UID 9559 and mail that arrived at 06:44 had 9544: new mail showed up at positions the cursor had already passed.
- While the gateway refetches a message from its backend, it takes the message out of its cached list for a while, and a FETCH in that time returns OK without it. When the new-mail page's FETCH leaves out a UID in the middle, the cursor still moves to the highest UID the page returned.

In both cases the message lands below the cursor, and later rounds never look for it. The full flags snapshot (`FolderSnapshot`) lists these UIDs, but local storage only diffs flags and expunges of locations it already has, and ignores unknown ones. The result is silent mail loss: compared with an archive that synced the same gateway on its own, two accounts missed 135 and 29 messages (sent mail included) over two to three weeks, all of them UIDs below the cursor.

## Decision

- **Whenever we have the server's full set of UIDs below the cursor, import the ones local storage lacks.** The snapshot's `UID FETCH 1:last (FLAGS)` already returns that set: minus the locations held locally, what is left (leaving out messages marked `\Deleted`) is imported as usual (`fillGaps`). No extra server command: only a real gap costs one more FETCH.
- **Do not hold the cursor back.** A UID the new-mail page left out does not stop the cursor below it: the snapshot later in the same round imports it (once the gateway has refetched it), or the next round does. Holding the cursor would let one message the server can never return keep flags and expunges from every location above it.
- **Fill only within the sync window.** A count window fills only among the server's newest N messages (below them belongs to backfill and loading older mail; drawing the line at the oldest UID held would let one old message kept in Gmail's All Mail pull it far down). A months window first narrows the candidates with one `UID SEARCH UID first:last SINCE date UNDELETED`. A folder whose first sync or range backfill is not done is not filled: those import it in pages. Filling also goes in pages and counts toward the round's `Pages` budget.
- **Recent mail counts as new mail.** A filled message whose INTERNALDATE is within 24 hours (`gapRecent`) is handled as an arrival (notification, receive rules); older ones go into the folder quietly, as a backfill. On these gateways most new mail comes in this way, so it cannot all be treated as old; the backlog the first round after the upgrade fills is mostly older, so it does not pop up dozens of notifications at once.
- **One Info log line** (folder, count, UID range), so it shows whether a server often does this.

## Alternatives

- **`UID SEARCH ALL` each round and compare.** It fills the gaps, but costs a large folder a few hundred KB more each round; the snapshot already carries the same UID list.
- **Hold the cursor only when a FETCH leaves out part of a page.** It does not solve UIDs given out of order, which is the main cause of lost mail on these gateways.
- **Fix it in the gateway.** The UIDs come from Exchange and the gateway only passes them on; filling on the client side works for any such server.

## Consequences

- A folder that is not skipped takes the snapshot each round, so mail that shows up below the cursor is filled in the round it shows up. On a CONDSTORE server (values from LIST-STATUS or STATUS), a round is skipped only when UIDVALIDITY, HIGHESTMODSEQ, UIDNEXT and MESSAGES are all unchanged and nothing needs filling; NOMODSEQ or a UIDVALIDITY change drops the baseline. The snapshot is taken anyway, so without a gap there is no extra command; a months-window folder with gap candidates (old mail outside the window too) costs one more `UID SEARCH` with `SINCE` each round, which returns only UIDs within the window.
- Whether a message is held is judged by its local location: a location being moved keeps its `server_ref` until the operation is pushed, so it is not taken for a gap and imported again.
- A message the server can never FETCH is fetched again (alone) each round.
- The first round after the upgrade brings back the mail lost before (the whole window); after that only new gaps cost an extra FETCH.
- No database migration, no new egress, and the Local API and MCP are unchanged.
