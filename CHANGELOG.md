# Changelog

Agent GM follows [semantic versioning](https://semver.org). The public
contract is the REST API (`docs/api.md`), the MCP tool catalogue
(`docs/mcp.md`), the OAuth surface (`docs/oauth.md`), the `agm` command line
and its exit codes (`docs/cli.md`), and the environment and settings tables
(`docs/operations.md`). A breaking change to any of those is a major version.

Two facts are recorded for every release, because neither is answerable from
the tag alone: the **GHCR digest** of the image built from that commit, and
the **pins** — `go.mau.fi/mautrix-gmessages` (libgm) and
`github.com/modelcontextprotocol/go-sdk`. Deployments pin by digest, not by
tag: a tag is a label and a digest is evidence.

## [Unreleased]

Nothing yet.

## [1.4.7] — 2026-12-21

- Bump the pinned mautrix-gmessages (libgm) dependency from fa8b5af to 203ca86. Upstream removed `DoGaiaPairing`, so Agent GM now drives `StartGaiaPairing` and `FinishGaiaPairing` itself. It keeps the same order (emoji, success event, then reconnect) and still skips the reconnect in push mode. That push-mode opt-out moved out of the maintained libgm patch and into Agent GM. Agent GM passes no BotGuard attestation token. If Google demands one, pairing fails as `google_permission_denied`, as it did before the bump. Upstream also serializes `GET_UPDATES` calls, makes the RPC session ID atomic (which removes a data race), returns the decrypted size from `DownloadMedia` (Agent GM ignores it), and no longer logs raw response bodies on successful requests. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- Bump the pinned mautrix-gmessages (libgm) dependency from fd59202 to fa8b5af, carrying the maintained background-session patch forward unchanged (it applied cleanly). `GetFullSizeImage` now returns the phone's message; Agent GM still ignores the result. New pairings record when they were made (`dest_paired_at` in the saved session), and a re-pair only falls back to a newer phone registered after that time. Sessions saved before the bump keep the previous behaviour. Upstream now reports superseded pairing attempts, account-change replies and Google's pairing error 49 as distinct errors. Agent GM does not map them yet, and error 49 is still classified as `google_permission_denied`. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- Bump the pinned mautrix-gmessages (libgm) dependency from 5dee805 to fd59202, carrying the maintained background-session patch forward. One `doLongPoll` hunk was merged by hand because upstream reworked its retry bookkeeping. The first listen failure in a row now retries after 2 seconds without reporting a temporary listen error. In background sessions the second failure in a row ends the poll. Re-pairing an account that already has a recorded phone ID now targets that phone, or a newer recently seen one, instead of using `--device-index`. A new pairing may record a phone ID made from the phone's device ID instead of the old numeric form. `ListContacts` now takes a page token; Agent GM passes an empty one and still reads the first page only. Upstream also adds RCS-group membership methods, stickers, and a per-client `BrowserDetails` field. Agent GM uses none of them, and its "Agent GM" device name still reaches the phone. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.

  Also fixes `/mcp` refusing every bearer token in tests once the wall clock passed the fixture authorization's 90-day deadline. The MCP SDK checks `TokenInfo.Expiration` against `time.Now()`, so Agent GM now gives it the remaining lifetime measured on the injected clock. Under the real clock this is unchanged.

## [1.4.6] — 2026-11-30

- A text that arrives by push now moves its thread to the top of the list and marks it unread straight away, instead of at the next refresh. The `stale_data:` warning no longer implies that received messages are missing.

## [1.4.5] — 2026-11-30

- Bump the pinned mautrix-gmessages (libgm) dependency from ed5dc19 to 5dee805, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream's `MarkRead` no longer waits for the phone to answer, so a mark-read operation succeeds once Google accepts it. Three permission-denied answers in a row, or twenty data events in a row that fail to decrypt, now raise a fatal listen error, which moves the account to `error`. Post-write transport failures and response timeouts are wrapped in a new `ErrNoServerResponse`. The protobufs gain link previews and mute/mark-unread conversation actions. The nested module moves to newer `go.mau.fi/util` and `maunium.net/go/mautrix` pre-releases. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- Bump the pinned mautrix-gmessages (libgm) dependency from f756f0c to ed5dc19, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream's `SetTyping` now takes an explicit typing flag (Agent GM keeps sending "typing"), adds a `PairedPhoneRegistered` check for a paired phone removed from the Google account, stops counting a closed recovery ping as a response, and moves the nested module to newer `go.mau.fi/util` and `golang.org/x` releases. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- Reads no longer wait out a slow refresh: after 3 seconds (10 for a single thread) they answer from stored data with a `stale_data:` warning, and the refresh finishes in the background. The sweep now recovers a missing latest message that is older than its cutoff, and stops re-fetching threads whose latest message cannot be obtained. Refresh logs carry timings and an error code.

## [1.4.4] — 2026-11-16

- Bump the pinned mautrix-gmessages (libgm) dependency from 6026696 to 3bf5e3a, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream now stops its acknowledgment timer on disconnect, reads the long-poll stream with a smaller buffer, logs more detail when an incoming message can't be decoded, reports a Google-account pairing timeout as "phone hasn't been seen recently" when the phone has been offline for over 48 hours, and returns an error instead of panicking when media is downloaded on a nil client. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- Bump the pinned mautrix-gmessages (libgm) dependency from 3bf5e3a to f756f0c, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream now reports a failed attachment download as an HTTP error instead of trying to decrypt the error page, accepts Google-account pairing server keys with short coordinates (fixing an intermittent pairing failure), and fills in conversation and message IDs from nested fields when Google sends them without the top-level ones. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.

## [1.4.3] — 2026-10-29

- Bump the pinned mautrix-gmessages (libgm) dependency from c1697e9 to 6026696, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream's media upload and download calls now take a `context.Context`, so cancelling a request aborts the transfer instead of abandoning it; media HTTP failures now surface as typed HTTP errors. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- Bump the pinned mautrix-gmessages (libgm) dependency from 186284e to c1697e9, carrying the maintained background-session patch forward. Upstream added re-pairing with the previously paired phone (`DestPhoneID`, `HasOtherGaiaPhone`), a new `conversations.proto` field, and an atomic `longPollingConn`; only the `Client` struct hunk of the patch needed a manual port. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- The MCP instructions and the `send_message` argument descriptions now warn that a captioned media send on an RCS thread loses its attachment while still reporting `succeeded`, and say to send the text and the file as two calls instead; they also say that a send the phone refuses spends the upload.

## [1.4.2] — 2026-10-12

- Bump the pinned mautrix-gmessages (libgm) dependency from caaeaa7 to 186284e, carrying the maintained background-session patch forward unchanged. The only vendored change is a nil-receiver guard in `ListConversations`. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.

## [1.4.1] — 2026-09-28

- Bump the pinned mautrix-gmessages (libgm) dependency from d7b1aaf to caaeaa7, carrying the maintained background-session patch forward. Upstream acks pending events immediately on logout, and `FinishGaiaPairing`'s returned phone ID now prefers a new `DestRegDevice.UnknownTS` field over the old `UnknownInt` whenever Google populates it, so a pairing performed after this bump may store a differently-shaped phone_id than one performed before it; phone_id is not an account key, so existing and new accounts are identified as before. ConfigVersion is unchanged and still stale against Google, so conversation creation stays exposed until upstream publishes a newer one. The live gate of spec §3.6(d) is not yet recorded; see `docs/upstream-pin.md`.

## [1.4.0] — 2026-09-15

- Add owner-declared OAuth clients, for connectors that cannot register themselves. `POST /v1/admin/clients` and `agm admin clients create <client-id> --redirect <uri>` declare a public client whose id the owner chooses, which is what a connector that asks its operator to paste a client*id needs; an id beginning client* is refused, since that prefix is what /oauth/register mints. Such a client may carry --default-resource, letting it omit `resource` at /oauth/authorize, read as this server's one canonical resource. Nothing else is relaxed: the redirect rules, PKCE, the enrollment code and the owner's approval all apply unchanged, and creation writes a client.created audit row. Migration 0009 adds the two columns; existing registrations read back unchanged.

## [1.3.3] — 2026-09-14

- Run CI on pull requests and on pushes to `main` and to version tags only. A push to any other branch started a second run of every job beside the pull request's own — the same commit, the same verdict, twice the runners — so the branch push trigger is gone and the pull request run is the one that counts. `main` keeps its push run because `version.yml` waits on it before cutting a tag and `release.yml` requires it green before publishing, and a `v*` tag keeps its run because that is what builds the image `release.yml` waits for.
- Bump the pinned mautrix-gmessages (libgm) dependency from b0d61b4 to d7b1aaf, carrying the maintained background-session patch forward. Upstream adds nil-receiver guards to the public Client methods, streams attachment downloads instead of buffering them, caps avatar downloads at 5 MiB, and takes the whole ListConversationsRequest; Agent GM adapts its two call sites and keeps the []byte Download contract. ConfigVersion is unchanged and still stale against Google, so conversation creation stays exposed until upstream publishes a newer one.

## [1.3.2] — 2026-09-14

- Cache Go's build and module caches, and golangci-lint's, between CI runs. Every job started with them empty, so each one recompiled the standard library three times over — linux, windows and darwin `vet` — and every dependency again race-instrumented, which is where `check`'s five and a half minutes went. Measured locally: 133s cold, 42s warm, 45s warm with Agent GM's own code changed, so the key is the `go.sum`/`devbox.lock` hash rather than the commit, and only the `check` job saves the entry the others read.
- Reconnect an account in-process after refreshing its Google cookies so it leaves `signed_out` immediately without restarting the server.

## [1.3.1] — 2026-09-10

- Bump the pinned `mautrix-gmessages` (`libgm`) dependency from `be48a58` to `b0d61b4`, carrying the maintained background-session patch forward onto upstream's now-native context-threaded `Connect`/`ConnectBackground`/`Reconnect`/long-polling API. `ConfigVersion` is unchanged, and still stale against Google, so conversation creation stays exposed until upstream publishes a newer one. The live gate of spec §3.6(d) passed: list, a real text to the approved number with its echo and delivery states, and the inbound reply. See `docs/upstream-pin.md` for what it did and did not cover.

- Keep `-race` on the live gate and stop it failing on the pinned libgm's own unsynchronised disconnect handshake: `devbox run test-live` now passes a `race_top:` ThreadSanitizer suppression list (`scripts/race-suppressions.txt`) naming only upstream access sites, so a race in Agent GM's own code still fails the gate while the two pre-existing upstream ones no longer make a red run uninformative. `internal/lint` holds the list to that shape, and the changeset check no longer demands a version bump for a `_test.go` or `testdata/` change, neither of which the Go toolchain puts in any build.
- Bump the pinned mautrix-gmessages (libgm) dependency from be48a58 to b0d61b4, carrying the maintained background-session patch forward onto upstream's now-native context-threaded Connect/ConnectBackground/Reconnect/long-polling API. ConfigVersion is unchanged, and still stale against Google, so conversation creation stays exposed until upstream publishes a newer one. The live gate of spec section 3.6(d) passed: list, a real text to the approved number with its echo and delivery states, and the inbound reply.

## [1.3.0] — 2026-09-10

- Refresh stale conversation, message and contact reads on demand, always refresh destinations before sending, and restore passive catch-up every fifteen minutes with durable freshness tracking and push diagnostics.

## [1.2.0] — 2026-09-09

- Default the server to durable Web Push background delivery and bounded passive API sessions, with an explicit active-mode fallback.

- Hide expired and inactive entries from admin enrollment-code, client, and authorization-request lists by default; add --all to inspect their history.

## [1.1.0] — 2026-09-08

- Add latest-activity date ranges and pinned-only conversation filters; fix participant search, direct-only filtering, and folder/type schema mismatches across MCP, REST and CLI.

## [1.0.5] — 2026-09-08

- Add copy buttons to the OAuth enrollment, review, and approval commands, with copy confirmation and manual selection when clipboard access is unavailable.

## [1.0.4] — 2026-09-08

- Make OAuth enrollment and CLI approval instructions clear, add a simple responsive design, and fix browser security policies so approval polling and the client callback work. Refreshing the completion URL safely displays the request status.

  Fix CLI enrollment and approval scope flags to send JSON arrays as required by the server.

## [1.0.3] — 2026-09-08

- The OAuth pages carry `Referrer-Policy: same-origin`, so a browser's own enrollment form post no longer arrives as `Origin: null` and is refused; a refused post now names the origin it received and is logged at warn

## [1.0.2] — 2026-09-07

- `agm auth login --admin` prints a hint when it grants all four scopes; admin sessions are narrowed with `--scopes`
- Versions are managed with changesets; the container, binaries and npm package share one version

## [1.0.1] — 2026-09-07

- Releases publish `@agent-gm/cli` through npm trusted publishing (OIDC);
  the one-time `NPM_TOKEN` used for 1.0.0 is gone. No runtime change.

## [1.0.0] — 2026-09-07

The first release. Everything below is new, so this entry describes what
Agent GM *is* rather than what changed.

| | |
|---|---|
| Container image | `ghcr.io/thisnick/agent-gm:v1.0.0` — the digest is in the GitHub release notes |
| `libgm` pin | `be48a58b733825f6dfd6bb630af5f236d3bc9ae8` (`ConfigVersion` 2026.9.2, V1=4 V2=6) |
| `go-sdk` pin | `v1.7.0` |
| npm | `@agent-gm/cli@1.0.0` |

### Google Messages, as an API

- One binary, `agent-gm`, that pairs with Google Messages over the Google
  account (gaia) flow, backfills history, ingests live, and serves it.
- **Several accounts** in one server, each with its own session file, its own
  state machine and its own backfill. Identifiers are derived from the Google
  account address rather than from the phone, so re-pairing — including onto a
  different handset — keeps every existing `conv_` and `msg_` ID.
- Sends are **synchronous and have no outbox**: a write either reaches Google
  or returns an error naming why. Every mutation returns an **operation with a
  server-minted id**, and status is checked by that id.
- **An idempotency key is optional**, and its only transport is the
  `Idempotency-Key` header. Sending one makes a repeat with the same body a
  replay that sends nothing; not sending one is the ordinary case, because an
  agent regenerates its arguments on a retry and cannot supply a stable key
  across one. If a call's result is lost, the instruction is to **look before
  sending again** — read the conversation, or list operations.
- SMS, MMS and RCS, with reactions, replies, read receipts, typing, media up
  and down, contacts and full-text search.

### Three ways in

- **REST** (`/v1`) — every route documented in `docs/api.md`, with one error
  envelope and one error-code table.
- **MCP** over streamable HTTP, with a tool catalogue an agent can read cold,
  and a conformance run against a pinned baseline in both directions.
- **`agm`**, the command line: every `/v1` route has a command, every route
  parameter has a flag, and every error code maps onto exactly one of the ten
  exit codes. `1` is deliberately unassigned, so a `1` is never Agent GM's.

### Security

- OAuth 2.1 with PKCE, dynamic client registration, enrollment codes and
  explicit owner approval. Tokens are audience-bound; refresh tokens rotate.
- Sessions are sealed with `AGENT_GM_DATA_KEY` and are a backup of the
  owner's **Google account credentials** — handled, and documented, as such.
- Logs redact by construction: no message bodies, no cookies, no tokens. A CI
  job scans the whole tree for anything resembling a real phone number.

### Packaging and operations

- Distroless container image, `nonroot`, no shell and no curl; the
  healthcheck is a subcommand. Multi-arch `linux/amd64` and `linux/arm64`.
- Release archives for `linux/{amd64,arm64}` and, for `agm`, `darwin/{amd64,
  arm64}`, with `checksums.txt` signed by cosign keyless over GitHub OIDC.
- `@agent-gm/cli` on npm: a thin wrapper that downloads the matching archive
  and verifies it against a `checksums.txt` pinned inside the npm tarball, so
  a release page compromised after publication cannot serve an already
  published version a different binary.
- Backup by `VACUUM INTO` inside the database's own transaction, and a
  **restore drill** (`devbox run restore-drill`) that CI runs on every push —
  including the documented failure mode, where the key is missing and every
  account comes back `signed_out` with its history intact.

### Known limits

- **Windows is not in the release matrix.** The cross-compile is kept green in
  CI, so it is a decision rather than a repair job, but no Windows archive is
  published.
- **`AGENT_GM_DATA_KEY` is not rotatable.** There is no in-place rotation and
  none is planned; losing it costs the sessions, not the history.
- **`AGENT_GM_PUBLIC_URL` cannot be changed casually.** It is a migration:
  every token is audience-bound and every registered client is tied to the
  old origin. See `docs/operations.md`.
- **Downgrade is not supported.** A database at a higher `user_version`
  refuses to open. Snapshot before an upgrade.
- claude.ai and ChatGPT connectors are **optional**: the third-party client
  gate was satisfied through the public URL with Codex CLI. Adding either
  later needs no code.

[Unreleased]: https://github.com/thisnick/agent-gm/compare/v1.4.7...HEAD
[1.4.7]: https://github.com/thisnick/agent-gm/releases/tag/v1.4.7
[1.4.6]: https://github.com/thisnick/agent-gm/releases/tag/v1.4.6
[1.4.5]: https://github.com/thisnick/agent-gm/releases/tag/v1.4.5
[1.4.4]: https://github.com/thisnick/agent-gm/releases/tag/v1.4.4
[1.4.3]: https://github.com/thisnick/agent-gm/releases/tag/v1.4.3
[1.4.2]: https://github.com/thisnick/agent-gm/releases/tag/v1.4.2
[1.4.1]: https://github.com/thisnick/agent-gm/releases/tag/v1.4.1
[1.4.0]: https://github.com/thisnick/agent-gm/releases/tag/v1.4.0
[1.3.3]: https://github.com/thisnick/agent-gm/releases/tag/v1.3.3
[1.3.2]: https://github.com/thisnick/agent-gm/releases/tag/v1.3.2
[1.3.1]: https://github.com/thisnick/agent-gm/releases/tag/v1.3.1
[1.3.0]: https://github.com/thisnick/agent-gm/releases/tag/v1.3.0
[1.2.0]: https://github.com/thisnick/agent-gm/releases/tag/v1.2.0
[1.1.0]: https://github.com/thisnick/agent-gm/releases/tag/v1.1.0
[1.0.5]: https://github.com/thisnick/agent-gm/releases/tag/v1.0.5
[1.0.4]: https://github.com/thisnick/agent-gm/releases/tag/v1.0.4
[1.0.3]: https://github.com/thisnick/agent-gm/releases/tag/v1.0.3
[1.0.2]: https://github.com/thisnick/agent-gm/releases/tag/v1.0.2
[1.0.1]: https://github.com/thisnick/agent-gm/releases/tag/v1.0.1
[1.0.0]: https://github.com/thisnick/agent-gm/releases/tag/v1.0.0
