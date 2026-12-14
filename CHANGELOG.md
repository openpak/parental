# Changelog — parental

`git log` stays the source of truth; this file is the readable summary.

## v0.2.3 — 2026-12-14

- Handle termination during service restarts. Allow active requests up to six seconds to finish. Long-lived connections can close at the deadline.

## v0.2.1 — 2026-11-05
- `parental rekey`: moves every device blob from `PARENTAL_BLOB_KEY_OLD` to `PARENTAL_BLOB_KEY` in one transaction (all or nothing), each blob opened under the new key before commit; repeatable, prints counts only. Run with the service stopped, then start it on the new key. `blobseal.Reseal` is the per-blob step

## v0.2.0 — 2026-11-03
- Per-request logging: one slog line per HTTP request (method, path, status, ms) and per gRPC unary call (method, code, ms) on stderr via internal/httplog. Query strings, headers and bodies are never logged; /healthz and /metrics are skipped.

## v0.1.0

- Profile key `openverse` (`off`, `read`, `read_post`): the parent-controlled OpenVerse access of a
  supervised account, off when never set. `GetProfile` returns the effective level in `openverse`
  (`read_post` for an account nobody supervises).

- First version: the console-neutral parental-controls core. Postgres with embedded
  migrations; supervision (owner and guardians, invite and accept), v1 restriction profiles,
  per-network overrides, device records with pairing codes and optimistic versions, usage
  ingestion with dedup and 30-day / 5000-event retention, an audit trail and the
  `parental_changed` event stream (poll and subscribe).
- gRPC `openpak.parental.v1.Parental` on 20171 with adapter keys bound to namespaces; HTTP on
  20170 behind the website's key and the user's account-core session (whoami).
- Follows the account core's event stream and purges deleted accounts.
- Device blobs are sealed at rest (AES-256-GCM, `PARENTAL_BLOB_KEY`, key id and nonce beside
  each ciphertext); blobs in clear are sealed at start. A start without the key is refused
  unless `PARENTAL_BLOB_INSECURE_PLAINTEXT=1` (development only).
