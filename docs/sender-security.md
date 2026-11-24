# Sender security

This page is for anyone who wants to know what the badges on a message mean and how far to trust them.

Contents: [What the checks do](#what-the-checks-do), [What the badges mean](#what-the-badges-mean), [Turning the checks on or off](#turning-the-checks-on-or-off), [How the checks work](#how-the-checks-work), [What we tested](#what-we-tested)

## What the checks do

Phygital Mail checks who really sent a message. It reads the result the receiving mail server wrote into the message (the Authentication-Results header). If there is no usable result, it checks the DKIM signature (a digital stamp from the sender's domain) on your computer. It also compares the sender name with the real address. The AI scan of the content is a separate option and is off by default.

The checks run on your computer. Only public DNS questions leave it (for DKIM keys and the DMARC policy). Your message text does not go to a checking service. A passing check does not mean the content is harmless.

## What the badges mean

These are the texts the app shows:

| Badge | What it says |
| --- | --- |
| **Verified Domain** | The organization's domain passed DMARC or DKIM. It is not a public webmail provider. |
| **Certified Brand** | The domain passed DMARC and has a verified brand mark certificate (BIMI/VMC). |
| **Unverified** | The app could not confirm the sender. |
| **Potential Spoofing** | The sender name differs from the real domain, or it copies another email address, or authentication failed. |
| **Review Recommended** | Unusual signals. Check the sender and content before you act. |
| **High Fraud Risk** | The AI content scan classed the message as suspected fraud or phishing. |

<!-- image to add: sender-badges.png (A message from Sam at example.org with a Verified Domain badge, and a second message with a Potential Spoofing badge and its reason line.) -->

## Turning the checks on or off

1. Open **Settings**.
2. Open **Sender Security**.
3. Switch **Fraud & Spoofing Warnings** on or off. It shows the red and yellow warning badges.
4. Switch **Authenticity Badges** on or off. It shows the checkmarks and the marks for unverified addresses.
5. Switch **Scan content for fraud & phishing (AI)** on only if you accept the cost. It sends the content of unverified mail to your AI model. With a cloud model, that is the provider.
6. To check mail you already have, use **Analyze Existing Emails**: pick a **Time Range** and a **Mode** (**Unchecked emails only** or **Re-evaluate all**), then press **Analyze Now**. **Stop** ends a run.

## How the checks work

This part is for readers who want the exact rules.

There is no provider table, sender allowlist or manual server configuration.
Phygital Mail accepts provider Authentication-Results only from the group prepended
above the first Received trace. This relies on normal SMTP trace insertion; it
is not a cryptographic claim about arbitrary imported messages. Results below
that boundary are not authenticated by matching a server name, IMAP hostname,
MX record, EHLO name or an extra Received line. Those comparisons were removed.
Split receiver results above the boundary are combined only within one service
group. Older results never override the newest group.

Authentication domain properties share provider-independent normalization: balanced
quote wrappers (including escaped/nested provider quoting), surrounding spaces,
case, a final DNS root dot, and IDNA domains. Header folding, nested comments and
quoted semicolons are tokenized before result parsing; comments/reasons cannot
supply authentication properties. Interior domain whitespace, malformed quoting,
duplicate properties and invalid domain labels are rejected rather than repaired.
Nameless result clauses such as `=none smtp.remote-ip=...` are ignored in
isolation; they never grant authentication evidence or suppress valid named
checks. Named malformed authentication checks still fail closed. This tolerance
is provider-independent and does not assume that the missing method was iprev.
Mailbox properties use the domain of the parsed mailbox. These corrections do
not change the receiver trust boundary or turn an SPF-only pass into a badge.
Previously stored AI verdicts require an explicit rescan to be reassessed; this
code change does not rewrite the user's existing mailbox database. If a rejected
header was already cached as empty, its original reception headers must be
fetched again before a rescan can use the corrected parser; discarded data
cannot be reconstructed from an empty cache value.

For an unverified, signed message, Phygital Mail downloads the original RFC 5322 bytes
through the account's authenticated IMAP connection and verifies DKIM locally.
Only public DNS queries for DKIM keys and DMARC policy are sent; message contents
are not submitted to a third-party checking service. The existing 25 MiB message
limit applies, up to five signatures are checked, and DNS/raw downloads have
deadlines. Errors remain queued for retry. Oversized messages stay neutral.
The cached snippet, rendered HTML and an Authentication-Results assertion are
never substitutes for a valid signature. Duplicate/multiple From addresses,
From mismatches, changed bodies and unrelated signing domains grant no badge.
An explicit rescan repeats the original-byte verification.

Green requires an aligned trusted receiver result or locally verified DKIM.
A local DMARC pass is reported only when a published DMARC policy exists and
the verified signing domain meets its strict/relaxed alignment rule. Unknown
SPF-only results below Received cannot be authenticated locally and stay neutral.
Blue additionally requires successful BIMI certificate validation of domain,
lifetime, complete certificate chain and BIMI-specific key usage; bimi=pass alone
cannot grant blue. The certificate cache expires within an hour and never beyond
certificate validity. CRL/OCSP and Certificate Transparency are not implemented.
Authentication is not a guarantee that the sender or content is harmless.

Display-name spoofing detection operates independently. The native checks above
run whenever warnings or badges are on and never need a model. AI content
scanning is off by default, uses the configured judge, which may be remote, and
only reads unverified mail; without a configured model the native verdicts still
land. Errors and refusals remain unscanned; AI cannot change native verdicts.
Sent/draft/trash are
excluded. Queued/stopped rescans preserve existing verdicts, and stopped scans
cannot publish stale results.

Upgrade migrations invalidate preview verdicts derived from ambiguous headers.
Old cached messages are refreshed in bounded header-only batches via the existing
IMAP connection; messages requiring DKIM verification then fetch original bytes.

### Scan admission and progress

The GUI and headless app enable one background security worker. Concurrent batch
execution and manual rescan admission are guarded in the service, as well as by
disabled controls in Settings. Pending background work or an active synchronization
blocks another manual run. After Stop, the current model call may finish; its
stale write is rejected and a new run waits until that call has left the worker.
Other model features (labels, Assistant, etc.) are not serialized by this security guard.

A manual run captures one cutoff timestamp, highest message ID and total. Its
pending count uses that same scope and excludes sent/draft/trash, so older queues
and later arrivals cannot freeze or reset the progress. Completed results are
stored and published per message, rather than once per batch. The UI polls once
per second, so fast consecutive completions can still appear together. Global
queue status is separate and keeps Start disabled until all current work is idle.

The security judge uses conservative English instructions with a German reminder.
Ordinary newsletters, invoices, onboarding and requested login links alone are
not evidence of fraud. Consistent sender/service context is considered, without
allowlisting domains; polite attacks remain in scope. These instructions do not
establish model accuracy. False-positive and phishing recall must be measured on
real labeled messages with the configured model; synthetic judge tests validate
control flow only.

## What we tested

- macOS 27.2 on Apple M2 Max, Phygital Mail 1.39.3, 2026-11-24, with fake mail servers only.
- Tested with made-up messages. Not tested: real mail from real providers, accuracy on real phishing, and the AI content scan with a real model.

## What next

- [Safety](safety.md): what the app protects and what it does not.
- [Privacy](privacy.md): what leaves your computer.
- [AI models](ai-models.md): pick the model for the content scan.
- [The docs index](README.md)

