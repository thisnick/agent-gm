# @agent-gm/cli

## 1.4.7

### Patch Changes

- 05bba01: Bump the pinned mautrix-gmessages (libgm) dependency from fa8b5af to 203ca86. Upstream removed `DoGaiaPairing`, so Agent GM now drives `StartGaiaPairing` and `FinishGaiaPairing` itself. It keeps the same order (emoji, success event, then reconnect) and still skips the reconnect in push mode. That push-mode opt-out moved out of the maintained libgm patch and into Agent GM. Agent GM passes no BotGuard attestation token. If Google demands one, pairing fails as `google_permission_denied`, as it did before the bump. Upstream also serializes `GET_UPDATES` calls, makes the RPC session ID atomic (which removes a data race), returns the decrypted size from `DownloadMedia` (Agent GM ignores it), and no longer logs raw response bodies on successful requests. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- 0c74b1e: Bump the pinned mautrix-gmessages (libgm) dependency from fd59202 to fa8b5af, carrying the maintained background-session patch forward unchanged (it applied cleanly). `GetFullSizeImage` now returns the phone's message; Agent GM still ignores the result. New pairings record when they were made (`dest_paired_at` in the saved session), and a re-pair only falls back to a newer phone registered after that time. Sessions saved before the bump keep the previous behaviour. Upstream now reports superseded pairing attempts, account-change replies and Google's pairing error 49 as distinct errors. Agent GM does not map them yet, and error 49 is still classified as `google_permission_denied`. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- 47ee58d: Bump the pinned mautrix-gmessages (libgm) dependency from 5dee805 to fd59202, carrying the maintained background-session patch forward. One `doLongPoll` hunk was merged by hand because upstream reworked its retry bookkeeping. The first listen failure in a row now retries after 2 seconds without reporting a temporary listen error. In background sessions the second failure in a row ends the poll. Re-pairing an account that already has a recorded phone ID now targets that phone, or a newer recently seen one, instead of using `--device-index`. A new pairing may record a phone ID made from the phone's device ID instead of the old numeric form. `ListContacts` now takes a page token; Agent GM passes an empty one and still reads the first page only. Upstream also adds RCS-group membership methods, stickers, and a per-client `BrowserDetails` field. Agent GM uses none of them, and its "Agent GM" device name still reaches the phone. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.

  Also fixes `/mcp` refusing every bearer token in tests once the wall clock passed the fixture authorization's 90-day deadline. The MCP SDK checks `TokenInfo.Expiration` against `time.Now()`, so Agent GM now gives it the remaining lifetime measured on the injected clock. Under the real clock this is unchanged.

## 1.4.6

### Patch Changes

- 45e2c49: A text that arrives by push now moves its thread to the top of the list and marks it unread straight away, instead of at the next refresh. The `stale_data:` warning no longer implies that received messages are missing.

## 1.4.5

### Patch Changes

- 4ce565b: Bump the pinned mautrix-gmessages (libgm) dependency from ed5dc19 to 5dee805, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream's `MarkRead` no longer waits for the phone to answer, so a mark-read operation succeeds once Google accepts it. Three permission-denied answers in a row, or twenty data events in a row that fail to decrypt, now raise a fatal listen error, which moves the account to `error`. Post-write transport failures and response timeouts are wrapped in a new `ErrNoServerResponse`. The protobufs gain link previews and mute/mark-unread conversation actions. The nested module moves to newer `go.mau.fi/util` and `maunium.net/go/mautrix` pre-releases. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- 3b1d009: Bump the pinned mautrix-gmessages (libgm) dependency from f756f0c to ed5dc19, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream's `SetTyping` now takes an explicit typing flag (Agent GM keeps sending "typing"), adds a `PairedPhoneRegistered` check for a paired phone removed from the Google account, stops counting a closed recovery ping as a response, and moves the nested module to newer `go.mau.fi/util` and `golang.org/x` releases. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- c7ea770: Reads no longer wait out a slow refresh: after 3 seconds (10 for a single thread) they answer from stored data with a `stale_data:` warning, and the refresh finishes in the background. The sweep now recovers a missing latest message that is older than its cutoff, and stops re-fetching threads whose latest message cannot be obtained. Refresh logs carry timings and an error code.

## 1.4.4

### Patch Changes

- 9a37467: Bump the pinned mautrix-gmessages (libgm) dependency from 6026696 to 3bf5e3a, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream now stops its acknowledgment timer on disconnect, reads the long-poll stream with a smaller buffer, logs more detail when an incoming message can't be decoded, reports a Google-account pairing timeout as "phone hasn't been seen recently" when the phone has been offline for over 48 hours, and returns an error instead of panicking when media is downloaded on a nil client. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- b75bc98: Bump the pinned mautrix-gmessages (libgm) dependency from 3bf5e3a to f756f0c, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream now reports a failed attachment download as an HTTP error instead of trying to decrypt the error page, accepts Google-account pairing server keys with short coordinates (fixing an intermittent pairing failure), and fills in conversation and message IDs from nested fields when Google sends them without the top-level ones. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.

## 1.4.3

### Patch Changes

- 7b885f7: Bump the pinned mautrix-gmessages (libgm) dependency from c1697e9 to 6026696, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream's media upload and download calls now take a `context.Context`, so cancelling a request aborts the transfer instead of abandoning it; media HTTP failures now surface as typed HTTP errors. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- be0253a: Bump the pinned mautrix-gmessages (libgm) dependency from 186284e to c1697e9, carrying the maintained background-session patch forward. Upstream added re-pairing with the previously paired phone (`DestPhoneID`, `HasOtherGaiaPhone`), a new `conversations.proto` field, and an atomic `longPollingConn`; only the `Client` struct hunk of the patch needed a manual port. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
- 3f662df: The MCP instructions and the `send_message` argument descriptions now warn that a captioned media send on an RCS thread loses its attachment while still reporting `succeeded`, and say to send the text and the file as two calls instead; they also say that a send the phone refuses spends the upload.

## 1.4.2

### Patch Changes

- 7d6767e: Bump the pinned mautrix-gmessages (libgm) dependency from caaeaa7 to 186284e, carrying the maintained background-session patch forward unchanged. The only vendored change is a nil-receiver guard in `ListConversations`. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.

## 1.4.1

### Patch Changes

- 66a0244: Bump the pinned mautrix-gmessages (libgm) dependency from d7b1aaf to caaeaa7, carrying the maintained background-session patch forward. Upstream acks pending events immediately on logout, and `FinishGaiaPairing`'s returned phone ID now prefers a new `DestRegDevice.UnknownTS` field over the old `UnknownInt` whenever Google populates it, so a pairing performed after this bump may store a differently-shaped phone_id than one performed before it; phone_id is not an account key, so existing and new accounts are identified as before. ConfigVersion is unchanged and still stale against Google, so conversation creation stays exposed until upstream publishes a newer one. The live gate of spec §3.6(d) is not yet recorded; see `docs/upstream-pin.md`.

## 1.4.0

### Minor Changes

- 9bb19ee: Add owner-declared OAuth clients, for connectors that cannot register themselves. `POST /v1/admin/clients` and `agm admin clients create <client-id> --redirect <uri>` declare a public client whose id the owner chooses, which is what a connector that asks its operator to paste a client*id needs; an id beginning client* is refused, since that prefix is what /oauth/register mints. Such a client may carry --default-resource, letting it omit `resource` at /oauth/authorize, read as this server's one canonical resource. Nothing else is relaxed: the redirect rules, PKCE, the enrollment code and the owner's approval all apply unchanged, and creation writes a client.created audit row. Migration 0009 adds the two columns; existing registrations read back unchanged.

## 1.3.3

### Patch Changes

- d1a0317: Run CI on pull requests and on pushes to `main` and to version tags only. A push to any other branch started a second run of every job beside the pull request's own — the same commit, the same verdict, twice the runners — so the branch push trigger is gone and the pull request run is the one that counts. `main` keeps its push run because `version.yml` waits on it before cutting a tag and `release.yml` requires it green before publishing, and a `v*` tag keeps its run because that is what builds the image `release.yml` waits for.
- 88765f7: Bump the pinned mautrix-gmessages (libgm) dependency from b0d61b4 to d7b1aaf, carrying the maintained background-session patch forward. Upstream adds nil-receiver guards to the public Client methods, streams attachment downloads instead of buffering them, caps avatar downloads at 5 MiB, and takes the whole ListConversationsRequest; Agent GM adapts its two call sites and keeps the []byte Download contract. ConfigVersion is unchanged and still stale against Google, so conversation creation stays exposed until upstream publishes a newer one.

## 1.3.2

### Patch Changes

- 08d9d60: Cache Go's build and module caches, and golangci-lint's, between CI runs. Every job started with them empty, so each one recompiled the standard library three times over — linux, windows and darwin `vet` — and every dependency again race-instrumented, which is where `check`'s five and a half minutes went. Measured locally: 133s cold, 42s warm, 45s warm with Agent GM's own code changed, so the key is the `go.sum`/`devbox.lock` hash rather than the commit, and only the `check` job saves the entry the others read.
- 588d2f7: Reconnect an account in-process after refreshing its Google cookies so it leaves `signed_out` immediately without restarting the server.

## 1.3.1

### Patch Changes

- 267b3f7: Keep `-race` on the live gate and stop it failing on the pinned libgm's own unsynchronised disconnect handshake: `devbox run test-live` now passes a `race_top:` ThreadSanitizer suppression list (`scripts/race-suppressions.txt`) naming only upstream access sites, so a race in Agent GM's own code still fails the gate while the two pre-existing upstream ones no longer make a red run uninformative. `internal/lint` holds the list to that shape, and the changeset check no longer demands a version bump for a `_test.go` or `testdata/` change, neither of which the Go toolchain puts in any build.
- 7136486: Bump the pinned mautrix-gmessages (libgm) dependency from be48a58 to b0d61b4, carrying the maintained background-session patch forward onto upstream's now-native context-threaded Connect/ConnectBackground/Reconnect/long-polling API. ConfigVersion is unchanged, and still stale against Google, so conversation creation stays exposed until upstream publishes a newer one. The live gate of spec section 3.6(d) passed: list, a real text to the approved number with its echo and delivery states, and the inbound reply.

## 1.3.0

### Minor Changes

- f14e4ea: Refresh stale conversation, message and contact reads on demand, always refresh destinations before sending, and restore passive catch-up every fifteen minutes with durable freshness tracking and push diagnostics.

## 1.2.0

### Minor Changes

- 1f8659e: Default the server to durable Web Push background delivery and bounded passive API sessions, with an explicit active-mode fallback.

### Patch Changes

- 209ba90: Hide expired and inactive entries from admin enrollment-code, client, and authorization-request lists by default; add --all to inspect their history.

## 1.1.0

### Minor Changes

- 4b9b134: Add latest-activity date ranges and pinned-only conversation filters; fix participant search, direct-only filtering, and folder/type schema mismatches across MCP, REST and CLI.

## 1.0.5

### Patch Changes

- 5f4ddb8: Add copy buttons to the OAuth enrollment, review, and approval commands, with copy confirmation and manual selection when clipboard access is unavailable.

## 1.0.4

### Patch Changes

- 95ae3dd: Make OAuth enrollment and CLI approval instructions clear, add a simple responsive design, and fix browser security policies so approval polling and the client callback work. Refreshing the completion URL safely displays the request status.

  Fix CLI enrollment and approval scope flags to send JSON arrays as required by the server.

## 1.0.3

### Patch Changes

- 2649e20: The OAuth pages carry `Referrer-Policy: same-origin`, so a browser's own enrollment form post no longer arrives as `Origin: null` and is refused; a refused post now names the origin it received and is logged at warn

## 1.0.2

### Patch Changes

- 42a72e5: `agm auth login --admin` prints a hint when it grants all four scopes; admin sessions are narrowed with `--scopes`
- 7fae2a9: Versions are managed with changesets; the container, binaries and npm package share one version
