# Upstream pins

Serves spec §3.6. Every dependency Agent GM pins by an exact revision is
recorded here, one row per pin, plus the entry each bump adds. The bump
procedures are in [operations.md](operations.md#the-libgm-pin-policy); this
page is the record they write to.

## The pins today

| Dependency | Pinned | Why this one | Bumped on |
|---|---|---|---|
| `go.mau.fi/mautrix-gmessages` (`pkg/libgm`) | `9c9295b99c3d9335878292286f6d8a11db81f003` (`9c9295b`), `ConfigVersion` 2026.9.2 (unchanged) | The Google Messages client library. Its `ConfigVersion` must be current enough for Google to accept conversation creation | `203ca86` → `9c9295b`, automated gate only — **live gate outstanding**; see Bumps below |
| `github.com/modelcontextprotocol/go-sdk` | `v1.7.0` | The MCP protocol layer. It decides the JSON-RPC framing, the `WWW-Authenticate` challenge on `/mcp` and the RFC 9728 handler | initial pin, `v1.0.0` |
| Node | `22` (`devbox.json`, and `actions/setup-node` in `release.yml`) | Runs the `@agent-gm/cli` postinstall shim and packs the npm tarball | initial pin, `v1.0.0` |
| npm | `>= 11.5.1`, installed into a scratch prefix by `release.yml` and passed to `scripts/release.sh` as `AGENT_GM_NPM` | Trusted publishing (OIDC) is not implemented before 11.5.1: an older npm publishes unauthenticated and the registry answers `404`. Node 22 ships npm 10 | `v1.0.1` |

The `libgm` pin is the only one recorded in three places — `go.mod`,
`internal/gm/pin.go` and spec §3.6 — and `devbox run pin-consistency` fails if
they diverge. `GOFLAGS=-mod=readonly` is set so an accidental `go get` cannot
move any of them.

## Bumping a pin

For libgm, begin with the [maintained patch and reapplication guide](../third_party/mautrix-gmessages/AGENT_GM_PATCHES.md).
The local `replace` means the imported source must be updated as well as the
recorded hashes. The guide distinguishes direct library tests, adapter tests,
live validation, and known gaps; verify reconstruction against each new base.

The full procedures, with the commands, are in
[operations.md](operations.md#the-libgm-pin-policy) (`libgm`) and
[operations.md](operations.md#the-go-sdk-pin) (`go-sdk`). In outline:

- **`libgm`** — update all three places in one commit; diff `pkg/libgm` and
  `pkg/connector` between the old and new commits; `devbox run
  fixture-validation`; `devbox run check && devbox run conformance`; then a
  **live gate** run by the maintainer by hand — pair, list, send one text,
  receive a reply.
- **`go-sdk`** — update `go.mod`; `devbox run check`; then `devbox run
  conformance`, which is the gate, checked against
  `scripts/mcp-conformance-baseline.yaml` in both directions. No live gate:
  nothing in the SDK touches Google.
- **Node or npm** — `devbox run release-dry-run`, which packs the tarball and
  installs it for real, is the whole gate.

A bump is its own change, never a drive-by commit, and never part of a routine
upgrade.

## What a bump entry records

Add a section below on every bump, so the next reader can see what moved
without cloning anything:

```markdown
## <dependency> <old> → <new> (<release>)

- **`ConfigVersion`**: <before> → <after>.               (libgm only)
- **Symbols in spec §3.1 that changed**: <each one, or "none">.
- **Delivery-state and event vocabulary**: every added, removed or renamed
  enum value, or "none".
- **Wire behaviour that changed**: status codes, headers, error codes.
- **Gate**: what was run and what it did — for `libgm`, the live gate, with
  what was sent and what came back.
```

A bump with no entry here is a bump nobody can review later.

## Bumps

## `libgm` 203ca86 → 9c9295b (unreleased, live gate outstanding)

Twelve upstream commits, 2026-12-21 to 2026-12-22 (pseudo-version
`v0.2612.1-0.20261222153721-9c9295b99c3d`, after upstream's `v0.2612.0`
tag). Eight touch only `pkg/connector`, CI or Docker and are not vendored:
`bf85401` (#221, RCS-group power levels after leaving), `484068a` (#220,
no state echoes for leaves), `411742a` (Alpine 3.25), `51be2cb` (CI checks
that `go.mod` dependencies are on default branches), `52217b0` (#211,
`deduplicateDM` timestamp), `3e70fe6` (#213, catch-up sync before live
events when push throttling ends), `0276721` (#216, un-uploaded RBM JSON
media parts) and `34608b5` (#217, delayed pending-attachment requests).
Four touch the vendored tree:

- `9c9295b` (#219): `client.go`, `events/ready.go`, `http.go`.
  `UpdateCookiesFromResponse` now returns a `CookieUpdate{Changed, Rejected}`
  and builds a new map instead of mutating in place. A cookie with a negative
  `MaxAge`, or an `Expires` in the past, is deleted. If the response came
  through a redirect, or the change would drop one of the newly exported
  `libgm.RequiredCookies` (`SID`, `HSID`, `OSID`, `SSID`, `APISID`,
  `SAPISID`), the live map still takes the change but it is marked rejected:
  `AuthData.MarshalJSON` then writes the unexported `lastAcceptedCookies`
  instead, so a save persists only accepted changes. `SetCookies` clears that
  state. A new `Client.updateCookies` (used by `fetchConfig` and
  `makeProtobufHTTPRequestFull`) logs rejected changes at debug and fires the
  new **`events.CookiesUpdated`** for accepted ones. It fires synchronously,
  on whatever goroutine made the request. Upstream's connector saves the
  session on it. **Agent GM change:** `internal/gm` maps it to
  `EventCookiesUpdated`, and `Account.Apply` persists the session on it the
  same way it does for `EventAuthTokenRefreshed`
  (`TestCookiesUpdatedPersistsTheSession`). Before this, a rotated cookie
  was saved only by the 5-minute dirty timer. That timer stays as the
  backstop. `login.go` reads `libgm.RequiredCookies` instead of its own local
  list, so fixture assertion 15 now reads the list from `client.go`.
- `e1384dc` (#212): `client.go`. `NewClient` raises
  `httpSettings.ResponseHeaderTimeout` to at least 30 s. Agent GM passes
  `exhttp.SensibleClientSettings` (10 s), so every libgm request, the long
  poll included, now waits up to 30 s for response headers.
- `7da0e91` (#215): `media.go`. When `DownloadMedia` cannot read the stream
  header, it logs status, protocol, lengths, the first three body bytes (hex)
  and some `X-Goog-*` headers through `zerolog.Ctx(ctx)` before returning
  the same error. Agent GM's request context carries no zerolog logger, so
  the line goes to zerolog's disabled default and Agent GM sees no change.
  The returned error and size are unchanged.
- `5f88ecd` (#218): `event_handler.go`. The `HandleRPCMsg` decrypt-failure
  log gains `timestamp`, `start_execute`, `skip_count`, `hmac_failures` and
  `dest_paired_at`. The HMAC-limit `ListenFatalError` is now raised after the
  log line and the ACK queueing, not before. The same condition and limit
  apply.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: `AuthData.UpdateCookiesFromResponse`
  signature (returns `CookieUpdate`); added `RequiredCookies`,
  `CookieUpdate`, `events.CookiesUpdated`. Fixture assertion 1 (signature) and
  assertion 15 (required-cookie list location) were updated; the spec's
  cookie-rotation and persistence paragraphs and the §3.4 event table now
  describe the event.
- **Delivery-state and event vocabulary**: one new event,
  `events.CookiesUpdated`. No message-status, `ActionType` or protobuf
  changes.
- **Wire behaviour that changed**: none on the wire. Locally, the response
  header timeout is now 30 s instead of 10 s. Cookies a response expires are
  deleted instead of being kept with their old value. Cookie changes from a
  redirected response, or ones that drop a required cookie, are no longer
  saved to disk.
- **`go.mod` in the nested module**: `go.mau.fi/util` v0.12.0 →
  `v0.12.1-0.20261216160501-f1666fa6a536`, `maunium.net/go/mautrix` v0.34.0 →
  `v0.34.1-0.20261221174311-7662dd0bd070`. The root `go mod tidy` raised
  `go.mau.fi/util` to match.
- **Interaction with the maintained patch**: none. The patch applied cleanly
  with offsets only (`client.go` hunks by 62 to 65 lines). It was
  regenerated (only `@@` line numbers and `index` lines moved), and new-base
  reconstruction matches the vendored tree exactly, including `go.mod`,
  `go.sum`, both licenses and the `build.sh` mode. `refreshAuthTokenContext`
  still goes through `makeProtobufHTTPRequest*`, so it now reaches
  `updateCookies` and can fire `CookiesUpdated` inside a background batch.
- **Race suppressions**: no change. `HandleRPCMsg`'s new `skip_count` log
  field reads `skipCount` in the frame that race 1 already names. The cookie
  code is behind `CookiesLock`.
- **Follow-ups (not in this bump)**: in push mode, `PersistSession` waits
  for the passive gate, so an `EventCookiesUpdated` (like an
  `EventAuthTokenRefreshed` before it) raised inside a batch holds the
  account's event loop until the batch ends. Events buffer meanwhile, up to
  `EventBufferSize` (1024). Consider persisting asynchronously, as upstream's
  connector does. Earlier follow-ups still stand.
- **Gate**: automated only. Passed: `pin-consistency`, `go build`,
  root `go test ./...` (all packages), the nested `pkg/libgm` tests under
  `-race`, and `fixture-validation` against a fresh `9c9295b` clone. Not run:
  `golangci-lint`, `conformance`, `devbox run check` (no Devbox in the
  environment that made this bump). **Live gate**: **not recorded**. Spec
  §3.6(d) requires the maintainer to pair, list, send one text and receive a
  reply by hand. For this bump, also confirm the session file is rewritten
  after a cookie rotation.

## `libgm` fa8b5af → 203ca86 (unreleased, live gate outstanding)

Eight upstream commits, 2026-12-14 to 2026-12-16 (pseudo-version
`v0.2612.1-0.20261216190219-203ca862b12d`, after upstream's `v0.2612.0`
tag). Three touch only `pkg/connector` or the bridge binary and are not
vendored: `4c5af55` (version bump to v26.12, root `go.mod`), `fd6d79a`
(creating a bridged chat when the phone omits the conversation) and `17a2f40`
(per-login inbox/archive chat sync). Five touch the vendored tree:

- `9ebaced` (#198): `botguard.go`, `botguard.js` (new), `authentication.proto`,
  `http.go`, `pair_google.go`. **Breaking:** `DoGaiaPairing` and
  `GaiaPairingState` are removed, and `StartGaiaPairing` takes a third
  argument, `token *BotGuardToken`, an attestation token a webview mints by
  running the embedded `BotGuardExtractJS`. The sign-in request's unnamed
  `Inner.SomeData` is renamed `RefreshKey`, and a `BotGuardToken` (field 39) is
  added. `signInGaia` is folded into `signInGaiaGetToken`;
  `PairedPhoneRegistered` and `HasOtherGaiaPhone` now use
  `signInGaiaInitial`, which omits the refresh key. `http.go` gains
  `makeProtobufHTTPRequestFull`, which can set or delete per-request headers
  (the token's `User-Agent`/`Sec-Ch-Ua*`). Agent GM passes `nil`, so headers
  and payload are as before. If Google demands attestation, pairing fails with
  `events.ErrAttestationRequired`, which Agent GM still classifies as
  `google_permission_denied` (see the `fa8b5af` entry). Upstream's connector
  then shows a webview step, which Agent GM has no equivalent for.
  **Agent GM change:** `internal/gm.StartGooglePairing` now runs
  `StartGaiaPairing(ctx, ctx, nil)`, the emoji callback and
  `FinishGaiaPairing` itself. It then feeds `events.PairSuccessful` through
  its own handler synchronously and, unless `SetPushPairingMode` was called,
  `Reconnect`s in a goroutine. These are the steps and the order of the
  deleted wrapper. The push-mode opt-out moved out of libgm into a
  `LibGM.pushPairing` flag (see the patch entry below).
- `ce5b0a3` (#196): `client.go`, `longpoll.go`, `methods.go`,
  `session_handler.go`. `SessionHandler.sessionID` is now an
  `atomic.Pointer[string]` (read through `CurrentSessionID()`).
  `SetActiveSession` and `requestUpdatesAfterGap` both go through a new
  `getUpdates(ctx, newSession)`, serialised by `getUpdatesLock` (an
  `exsync.ChanMutex`). Only `SetActiveSession` resets the session ID;
  the gap catch-up reuses it unless it is empty. `cancelAllResponseWaiters`
  now also cancels pending `getUpdates` waiters with `ErrConnectionClosed`.
  This removes the old `sessionID` data race, so `requestUpdatesAfterGap`'s
  goroutine no longer reads a plain string field.
- `58cb852` (#200): `longpoll.go`. `doLongPoll` clears `longPollingConn` with
  `CompareAndSwap` against its own connection, so a newer connection stored
  by a concurrent reconnect is no longer clobbered. The connector half makes
  a Google relogin `Disconnect` before `Connect`. Agent GM's re-auth path
  is not that code.
- `a447e8d` (#206): `crypto/aesgcmstream.go`, `media.go`. **Breaking:**
  `DownloadMedia` returns `(io.ReadCloser, int64, error)`. The new middle value
  is the plaintext size computed from `Content-Length` via the new
  `AESGCMDecryptStream.DecryptedSize`, or -1. It also rejects a stream header
  whose chunk size is not larger than nonce plus tag. `rawDownload` discards
  the size, because it reads the whole body anyway. Assertion 1 and the spec
  §3.1 row were updated.
- `203ca86` (#208): `events/qr.go`, `http.go`, `pair.go`.
  `events.PairSuccessful.QRData` is removed (Agent GM never read it). The
  success debug log in `typedHTTPResponse` no longer dumps the response body
  or parsed message, which could include tokens. `Unpair` only takes the gaia
  path when the session is a Google account.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: `DoGaiaPairing` removed (row now
  records the removal); `StartGaiaPairing` signature; `DownloadMedia`
  signature; `events.PairSuccessful` loses `QRData` (spec event-table row updated). Added:
  `BotGuardToken`, `ParseBotGuardToken`, `BotGuardClientError`,
  `BotGuardExtractJS`, `gmproto.BotGuardToken`,
  `AESGCMDecryptStream.DecryptedSize`. D31's rationale is annotated, because
  the `DoGaiaPairing` it relied on is gone.
- **Delivery-state and event vocabulary**: no change to message statuses or
  `ActionType`s. Event `PairSuccessful` lost a field. Proto: sign-in field 36
  renamed (`RefreshKey`, same number and type); new field 39.
- **Wire behaviour that changed**: with a nil token, none for pairing.
  `PairedPhoneRegistered`/`HasOtherGaiaPhone` now sign in without the refresh
  key. `GET_UPDATES` calls are serialised, and the gap catch-up keeps the
  current session ID.
- **`go.mod` in the nested module**: toolchain go1.27.4 → go1.27.5;
  `go.mau.fi/util` → `v0.12.0`, `maunium.net/go/mautrix` → `v0.34.0`,
  `golang.org/x/crypto` v0.60.0 → v0.62.0, `x/exp`, `x/net` v0.65.0,
  `x/sys` v0.51.0, `x/text` v0.45.0, plus indirect `websocket`, `go-sqlite3`,
  `goid`, `gjson` and `goldmark` bumps. The root `go mod tidy` raised
  `coder/websocket`, `go.mau.fi/util`, `x/crypto`, `x/text`, `x/exp`, `x/net`
  and `x/sys` to match.
- **Interaction with the maintained patch**: one piece retired and one hunk
  ported by hand. The `DisablePostPairConnect` field (`client.go`) and its
  check in `DoGaiaPairing` (`pair_google.go`) are **retired**. The function
  they patched no longer exists upstream, and the opt-out now lives in
  Agent GM, as `AGENT_GM_PATCHES.md` had anticipated. `RunBackground`'s
  session-ID initialisation was ported by intent to the new atomic field:
  `if c.CurrentSessionID() == "" { c.sessionHandler.ResetSessionID() }`.
  Every other hunk applied with offsets only. The patch was regenerated, and
  new-base reconstruction matches the vendored tree exactly, including
  `go.mod`, `go.sum`, both licenses and the `build.sh` mode.
- **Race suppressions**: the `sessionID` read that the previous entry noted is
  now atomic upstream.
- **Follow-ups (not in this bump)**: decide whether Agent GM should surface
  `events.ErrAttestationRequired` as its own code now that a BotGuard path
  exists upstream (Agent GM cannot mint tokens without a browser; `agm pair`'s
  Chrome capture could, in principle, run `BotGuardExtractJS`); populate
  D31's last-seen/count from the now-available `*PairingSession`; use
  `DownloadMedia`'s size to stream instead of buffering. Earlier follow-ups
  still stand.
- **Gate**: automated only. Passed: `pin-consistency`, `go build`, `go vet`,
  root `go test -race ./...` (all packages), the nested `pkg/libgm` tests under
  `-race` (including upstream's new `crypto` tests), and `fixture-validation`
  against a fresh `203ca86` clone (after updating assertion 1 for
  `DownloadMedia` and `StartGaiaPairing` and dropping `DoGaiaPairing`).
  `golangci-lint` could not run here (the installed binary predates Go 1.27).
  `conformance` was not run. **Live gate**: **not recorded**, and this bump
  changes the pairing call sequence. Spec §3.6(d) requires the maintainer to
  pair (in both active and push mode, confirming that push mode still makes no
  active reconnect), list, send one text and receive a reply by hand.

## `libgm` fd59202 → fa8b5af (unreleased, live gate outstanding)

Twelve upstream commits, 2026-12-07 to 2026-12-13 (pseudo-version
`v0.2611.1-0.20261212231658-fa8b5afa5972`). Five touch only
`pkg/connector` and are not vendored: `2d85d27` (connector capability flags),
`b5d7fea` (skip stale forward backfill), `d32944e` (batched avatar fetch),
`721041a` (re-ID moved DMs), and the connector halves of the commits below.
Eight touch the vendored tree:

- `c1e8f69` (#119, direct media): `client.proto`, `methods.go`.
  `GetFullSizeImageResponse` gains `message = 1`. **Breaking:**
  `GetFullSizeImage` now returns `(*gmproto.Message, error)` instead of
  `(*gmproto.GetFullSizeImageResponse, error)`. The adapter
  (`rawRequestFullSizeImage`) discards the result, so it compiles unchanged.
  Assertion 1 and the spec §3.1 row were updated.
- `2ab2378` (#193): `session_handler.go`. New
  `ErrResponseWasAccountChange`: `typedResponse` returns it when the phone's
  reply carries only `EncryptedData2` (an account change) instead of a
  response. Agent GM does not map it, so it reaches callers as an
  unclassified error. Upstream's connector reports it as "phone rejected the
  request, re-link".
- `452e224` (#187): `client.go`, `pair_google.go`. New
  `AuthData.DestPairedAt time.Time` (`json:"dest_paired_at,omitzero"`), set
  by `FinishGaiaPairing` and copied by `CopyForRepair`. `StartGaiaPairing`'s
  fallback to a newer recently seen phone now also requires that phone's ID
  to be newer than `DestPairedAt` when it is set. Agent GM stores `AuthData`
  as JSON, so new pairings persist the field. Sessions saved before the bump
  have it zero and keep the previous rule. An older binary ignores the field.
- `7a30191` (#169): `longpoll.go`. `requestUpdatesAfterGap` now fires
  `events.NoDataReceived` synchronously and sends its `GET_UPDATES` from its
  own goroutine; its four callers no longer wrap it in `go`. Agent GM's event
  handler is non-blocking (`emit`), so the synchronous event is safe.
- `6cf063c` (#162): `conversations.proto`. `Conversation.unknownTimestamp`
  (field 28) is renamed `markedUnreadTimestamp`. Agent GM does not read it.
  Nested `go.mod` dependency bumps (below).
- `1b5df46` (#194): `pair_google.go`. New `ErrPairingSuperseded`, returned by
  `FinishGaiaPairing` for `NOT_LATEST_ATTEMPT` and
  `NEW_REQUEST_WHILE_WAITING_FOR_VERIFICATION`. Before the bump these fell
  into the generic finish-error branch. Agent GM's `translateError` does not
  map it, so it still surfaces as an unclassified pairing error. Upstream's
  connector reports it as a cancelled login.
- `6a9286e`: removes `pkg/libgm/gmtest`. Assertion 19 excluded that
  directory; the exclusion is now a no-op and its comment says so.
- `fa8b5af` (#195): `events/ready.go`, `authentication.proto`, `http.go`.
  `ErrorResponse.ErrorClass` gains `TachyonError{code}`. New
  `events.ErrAttestationRequired` (type 7, tachyon code 49). `RequestError.Is`
  now matches a target that carries a tachyon code on type and code instead
  of type and message. A target without one, as all three sentinels Agent GM
  checks are, still matches on type and message. `typedHTTPResponse` falls
  back to a new `BasicErrorResponse` (type, message) when the full
  `ErrorResponse` does not decode. Error 49 has the same type and message as
  `ErrCallerNoPermission`, so Agent GM still classifies it as
  `google_permission_denied`, as before.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: `GetFullSizeImage` return type
  (spec row updated); `StartGaiaPairing` fallback rule (spec row updated).
  `RequestError.Is` semantics (spec §3.5 note updated). Added:
  `AuthData.DestPairedAt`, `ErrPairingSuperseded`,
  `ErrResponseWasAccountChange`, `events.ErrAttestationRequired`,
  `gmproto.BasicErrorResponse`, `ErrorResponse_TachyonError`. Removed:
  `pkg/libgm/gmtest`.
- **Delivery-state and event vocabulary**: no change to message statuses,
  event types or `ActionType`s. One proto field renamed
  (`markedUnreadTimestamp`, same number).
- **Wire behaviour that changed**: superseded gaia pairings and account-change
  replies now produce distinct errors; HTTP error bodies that only decode as
  `BasicErrorResponse` now become `RequestError`s instead of bare
  `HTTPError`s. No request changes.
- **`go.mod` in the nested module**: `go.mau.fi/util` →
  `v0.11.2-0.20261208185107-21e4fb43c84a`, `golang.org/x/crypto` v0.59.0 →
  v0.60.0, `golang.org/x/exp` → `v0.0.0-20261204235906-32bfc6760be1`,
  `golang.org/x/net` v0.62.0 → v0.63.0, `maunium.net/go/mautrix` →
  `v0.33.1-0.20261209132959-7e9dc9d610ce`, `golang.org/x/sync` becomes
  direct, plus indirect `goid`/`tidwall` bumps. The root `go mod tidy`
  raised `go.mau.fi/util`, `x/crypto`, `x/exp` and `x/net` to match.
- **Interaction with the maintained patch**: nothing retired, nothing added,
  no hand-merge. It applied cleanly with offsets only (`longpoll.go` +2,
  `session_handler.go` +5, `pair_google.go` +1). The patch was regenerated
  (index and hunk-header lines only), and new-base reconstruction matches the
  vendored tree exactly, including `go.mod`, `go.sum`, both licenses and the
  `build.sh` mode.
- **Race suppressions**: `requestUpdatesAfterGap`'s goroutine reads
  `sessionHandler.sessionID` as the old caller-side goroutine did. Unchanged.
- **Follow-ups (not in this bump)**: map `ErrPairingSuperseded` (to
  `pairing_cancelled`, as upstream does), `ErrResponseWasAccountChange` and
  `events.ErrAttestationRequired` to their own codes; use
  `GetFullSizeImage`'s returned message instead of waiting for the update.
  Earlier follow-ups from the `fd59202` entry still stand.
- **Gate**: automated only. Passed: `pin-consistency`, `go build`, `go vet`,
  root `go test ./...` (all packages, including `internal/mcp`), the nested
  `pkg/libgm` tests under `-race`, and `fixture-validation` against a
  `fa8b5af` checkout (after updating assertion 1 for `GetFullSizeImage`).
  `golangci-lint`, `conformance` and the live gate were not run here.
  **Live gate**: **not recorded**. Spec §3.6(d) requires the maintainer to
  pair, list, send one text and receive a reply by hand.

## `libgm` 5dee805 → fd59202 (unreleased, live gate outstanding)

Twelve upstream commits, 2026-11-30 to 2026-12-03 (the pseudo-version stays
`v0.2611.1-…`, now `v0.2611.1-0.20261203155623-fd59202d5b5c`). Two are
outside the vendored paths and are not vendored: `7eeee65` (CI) and `0196ebe`
(connector back-off when another browser keeps taking over). `93368f0` and
`5c40ab9` are `pkg/connector` changes that only moved the nested module's
`maunium.net/go/mautrix` pre-release. Eight touch the vendored `pkg/libgm`:

- `6efd9a9`: `pair_google.go`. `cancelGaiaPairing` is exported as
  `CancelGaiaPairing(ctx, *PairingSession) error`. It is nil-safe, sends at
  most once per session (new `PairingSession.ended atomic.Bool`, which
  `FinishGaiaPairing` also sets once the finish response arrives), and runs
  under a fresh `GaiaCancelTimeout` (5 s) context detached from the caller's
  cancellation. The cancel-failure warnings now log the cancel error rather
  than the original one. Agent GM does not call it; `DoGaiaPairing` uses it
  internally as before.
- `35e8ebc`: `pair_google.go`, `authentication.proto`. Device enumeration in
  `gaiaPrimaryDevices` now takes Android devices (`UnknownInt3` 1 or 4, with
  a populated `Item8`) from `DeviceData.UnknownItems3` first, then falls back
  to the old `UnknownItems2` `UnknownInt4 == 1` list, de-duplicated by reg
  ID. When `AuthData.DestPhoneID` is already set, `StartGaiaPairing` no
  longer uses `GaiaHackyDeviceSwitcher`. It targets the device with that ID,
  or failing that the newest device with a larger ID seen within
  `GaiaPhoneInactiveAfter` (48 h), and otherwise returns `ErrPhoneNotFound`.
  A first pairing (`DestPhoneID == 0`) still uses
  `primaryDevices[switcher % len]` after the newest-first sort.
  `HasOtherGaiaPhone` now reports only a *newer* phone ID (`>` instead of
  `!=`). `FinishGaiaPairing` decrypts the finish response's `UnknownBytes`
  (AES-GCM with the request-crypto AES key) into new
  `gmproto.GaiaPairingFinishData`. When that yields a device ID, the returned
  phone ID is `"<sourceID>/<device ID>"` instead of
  `"<sourceID>/<destRegDevice int>"`, and the old form is kept on new
  `PairingSession.LegacyPhoneID`. Agent GM's `phone_id` column is opaque and
  not an account key (spec §3.2 D28), so this is informational. A new pairing
  may store the new shape.
- `c213afe`: `client.go`. `postConnect` logs an `ErrPhoneNotResponding` from
  `IsBugleDefault` as a warning instead of an error. Log level only.
- `3d849ae`: `client.proto`, `methods.go`, `event_handler.go`. New
  `LeaveRCSGroup`, `AddParticipantToRCSGroup` and
  `RemoveParticipantFromRCSGroup` methods with request/response messages and
  action-type mappings. Agent GM does not use them.
- `471c345`: new `stickers.go` / `stickers.proto`. `ListStickerPacks` (a
  separate `sticker-pa.googleapis.com` endpoint with its own
  `util.StickerAPIKey`) and `DownloadSticker`. `DownloadAvatar` is factored
  through a shared `downloadPublicFile`. Agent GM does not use them. No change
  to the shared Google API key Agent GM relies on.
- `89db461`: `methods.go`, `client.proto`. **Breaking:**
  `ListContacts(ctx)` → `ListContacts(ctx, pageToken string)`.
  `ListContactsRequest` gains `pageToken`/`query` and `ListContactsResponse`
  gains `nextPageToken`. The adapter (`internal/gm/libgm.go`
  `rawListContacts`) now passes `""`, so it still reads the first page only,
  as before.
- `9df4e49`: `longpoll.go`. The listen loop's three retry paths (token
  refresh failure, listen-request error, HTTP ≥ 400) share a `retryIn`
  helper. The **first** consecutive failure now retries after 2 s silently,
  with no `ListenTemporaryError`. Later failures emit `ListenTemporaryError`
  (when logged in) and back off `(n+1)*5` s. In background mode the second
  consecutive failure ends the poll (previously: 4 s, then give up on the
  next). The `!loggedIn` HTTP-error path no longer closes the body separately,
  because `tryReadBody` closes it. `ListenRecovered` still fires on the first
  successful connect.
- `fd59202`: `client.go`, `pair.go`, `pair_google.go`. New
  `Client.BrowserDetails *gmproto.BrowserDetails`, defaulted by `NewClient`
  to the package-level `util.BrowserDetailsMessage` pointer. The QR
  (`RegisterPhoneRelay`) and gaia pairing requests now send
  `c.BrowserDetails`. Upstream's connector stops mutating the global and
  assigns its own per-connector value to each client. Agent GM still mutates
  `util.BrowserDetailsMessage.OS` once (`internal/gm/device.go`). Because
  `NewClient` copies the same pointer, every client still sends the "Agent
  GM" device name, so behaviour is unchanged. Assertion 22 was updated to pin
  both facts (`NewClient`'s default and `c.BrowserDetails` in the gaia
  request). Moving to a per-client value would be a cleaner follow-up.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: `ListContacts` signature (spec row
  updated); `StartGaiaPairing` device selection and `FinishGaiaPairing`'s
  phone-ID shape (spec rows updated). Added: `CancelGaiaPairing`,
  `GaiaCancelTimeout`, `PairingSession.DestDeviceID`/`LegacyPhoneID`,
  `Client.BrowserDetails`, the three RCS-group methods, `ListStickerPacks`,
  `DownloadSticker`.
- **Delivery-state and event vocabulary**: no change to message statuses or
  event types. New `ActionType` response mappings for the RCS-group actions.
  New enums `AddParticipantToRCSGroupResponse.Status` and
  `RemoveParticipantFromRCSGroupResponse.Result`.
- **Wire behaviour that changed**: the first listen failure is retried after
  2 s without a `ListenTemporaryError`. Re-pairing an account whose
  `DestPhoneID` is set can now select a newer phone automatically.
- **`go.mod` in the nested module**: `maunium.net/go/mautrix`
  `v0.33.1-0.20261124203058-ef9b6a2833c4` →
  `v0.33.1-0.20261201134405-8ab817763b0e`. The root `go.mod` needed only the
  pin's pseudo-version, and `go mod tidy` left `go.sum` unchanged.
- **Interaction with the maintained patch**: nothing retired and nothing
  added, but **one hand-merge**. The `doLongPoll` hunk that adds the
  `ctx.Err()` early return and `refreshAuthTokenContext(ctx, nil)` no longer
  applied, because `9df4e49` rewrote the lines above it (`errorCount := 1` →
  `errorCount := 0` / `errored` / `retryIn`). It was ported by intent: the
  early return and the context-aware refresh sit at the top of the retry
  loop as before, and the token-refresh and listen-request `time.Sleep`
  retries became `waitBackgroundRetry(ctx, …)` again. The HTTP ≥ 400 retry
  hunk, the recovery-pinger guard and the `readLongPoll` hunks applied as-is.
  The `client.go` hunks moved by +6 lines and `pair_google.go` by +13. The
  patch was regenerated, and new-base reconstruction matches the vendored
  tree exactly, including `go.mod`, `go.sum`, both licenses and the
  `build.sh` mode.
- **Race suppressions**: no new shared state on the listen path (`retryIn`'s
  counters are goroutine-local). `PairingSession.ended` is atomic.
  Unchanged.
- **Follow-ups (not in this bump)**: page through contacts with the new
  `pageToken`/`nextPageToken` instead of reading only the first page; set
  `Client.BrowserDetails` per client instead of mutating the global; the
  earlier `ErrNoServerResponse` / `ListenFatalError`-cause follow-ups from
  the `5dee805` entry still stand.
- **Gate**: automated only. Passed: `pin-consistency`, `go build`, `go vet`,
  the nested `pkg/libgm` race test, `fixture-validation` against a `fd59202`
  checkout (after updating assertions 1, 16 and 22 for the moved code), and
  `internal/gm` tests. Root `go test ./...` fails only in `internal/mcp`
  (SDK-client `Unauthorized` / origin 401s). The same tests fail on an
  untouched `main` checkout, so this bump did not cause them. One
  `internal/wire` run flaked and passed on rerun. `golangci-lint`,
  `conformance` and the live gate were not run here.
  **Live gate**: **not recorded**. Spec §3.6(d) requires the maintainer to
  pair, list, send one text and receive a reply by hand. A fresh pairing
  also shows which phone-ID shape Google now returns.

## `libgm` ed5dc19 → 5dee805 (unreleased, live gate outstanding)

Fifteen upstream commits, 2026-11-23 to 2026-11-28 (the pseudo-version stays
`v0.2611.1-…`, now `v0.2611.1-0.20261129001336-5dee8050c9ec`). Nine are
`pkg/connector` only and are not vendored: `cfaf697`, `fb0f764`, `bd9de45`,
`f3838c9`, `67e3c99`, `6b4d176`, `6d8ba56` (backfill and chat-sync fixes),
and `7e6fc9b` / `7ea3fd9` (localizable login messages, which also moved the
nested module's `go.mau.fi/util` and `maunium.net/go/mautrix`). Six touch the
vendored `pkg/libgm`:

- `0f21ed9` — `conversations.proto` / `.pb.go`: `Message` gains
  `LinkPreview linkPreview = 13` (new message `LinkPreview {URL, title,
  description, imageURL, domain}`). Agent GM does not read it yet.
- `cdbe4a4` — `session_handler.go`: request POSTs are factored into
  `postMessage`, which counts consecutive `events.ErrCallerNoPermission`
  (403) answers and, on the third in a row, triggers
  `events.ListenFatalError{ErrPairingPermissionDenied}` (new exported
  sentinel). The event does not stop the long poll. `translateError` maps the
  wrapped error to `gm.ErrCallerNoPermission`, so `IsFatalListenError` is
  false and the supervisor moves the account to `error` / `listen_error`
  rather than `signed_out`.
- `5994925` — `crypto/aesctr.go` exports `ErrHMACMismatch`;
  `HandleRPCMsg` (`event_handler.go`) counts consecutive HMAC failures from
  this pairing's browser/mobile pair (honouring `skipCount`) in a new
  `Client.hmacFailures atomic.Int32`, and at 20 triggers
  `events.ListenFatalError{ErrPairingKeysRejected}` (new exported sentinel);
  any successfully decrypted data event resets it. Same mapping as above:
  `error` / `listen_error`, not `signed_out`. This runs in `RunBackground`
  sessions too.
- `d07c0a5` — `session_handler.go`: when an async request's POST fails after
  the request body was fully written and the error is not an
  `events.HTTPError`, the error is wrapped in new sentinel
  `ErrNoServerResponse` ("request was sent, but the server didn't respond");
  a context expiry while waiting for the phone's response is also wrapped as
  `ErrNoServerResponse: <ctx err>`. `errors.Is(err, context.*)` still holds.
  Agent GM does not translate `ErrNoServerResponse` yet, so these still
  settle as `failed`; upstream treats them as "may have reached Google" and
  keeps the send pending. See the follow-up note below.
- `4f24c49` — `client.proto` / `.pb.go`: `ConversationActionStatus` gains
  `MUTE_CONVERSATION = 5`, `UNMUTE_CONVERSATION = 6` and `MARK_UNREAD = 14`.
  The `UpdateConversation` comment in `internal/gm/libgm.go` (no
  mark-unread action at the pin) is now out of date; not changed here.
- `5dee805` — `methods.go`: `MarkRead` no longer waits for the phone's
  response. It sends via `sendAsyncMessageWithID`, returns `nil` once Google
  accepts the POST, and cancels the response waiter after
  `responseHardTimeout`. Agent GM's `mark_read` operation therefore settles
  `succeeded` on HTTP acceptance and can no longer go `pending` with
  `phone_not_responding`. Signature unchanged.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: `MarkRead` behaviour (above; spec
  row updated). Added: `ErrNoServerResponse`, `ErrPairingPermissionDenied`,
  `ErrPairingKeysRejected`, `crypto.ErrHMACMismatch`.
- **Delivery-state and event vocabulary**: `ConversationActionStatus` +3
  values (above). No new event types; `ListenFatalError` has two new causes.
- **Wire behaviour that changed**: `MarkRead` is fire-and-forget; three 403s
  in a row or twenty HMAC failures in a row now raise `ListenFatalError`.
- **`go.mod` in the nested module**: `go.mau.fi/util` v0.11.1 →
  `v0.11.2-0.20261123232031-42f343a1bef8`, `maunium.net/go/mautrix` v0.33.0 →
  `v0.33.1-0.20261124203058-ef9b6a2833c4`. The root `go.mod` was re-tidied:
  `go.mau.fi/util` raised to match.
- **Interaction with the maintained patch**: nothing retired, nothing added;
  the patch applies cleanly to pristine `5dee805` (the `session_handler.go`
  hunks moved by +25 lines, `client.go` by +1) and was regenerated.
  New-base reconstruction matches the vendored tree exactly, including
  `go.mod`, `go.sum` and both licenses. `sendAckRequestContext` still uses
  `makeProtobufHTTPRequest` directly, so ACK 403s are not counted by the new
  `postMessage` permission-denied counter.
- **Race suppressions**: `HandleRPCMsg` now also reads/writes `skipCount`
  on the HMAC-failure path; it is already covered by the existing
  `race_top:` entry. `hmacFailures` and `permissionDenials` are atomics.
- **Follow-ups (not in this bump)**: decide whether `ErrNoServerResponse` on
  sends should map to `pending` (D5 currently reserves `pending` for
  `ErrPhoneNotResponding` only); decide whether the two new
  `ListenFatalError` causes should be `signed_out` (re-pair needed) rather
  than `error`; consider exposing `MARK_UNREAD`/mute via `UpdateConversation`.
- **Gate**: automated only — `pin-consistency`, `go build`, `go vet`, root
  `go test ./... -race` (one run hit a timing flake in
  `TestRefreshCookiesReconnectsSignedOutAccountWithoutProcessRestart`, fake
  backend, passes in isolation and on rerun on both old and new pins), the
  nested `pkg/libgm` race test, `fixture-validation` against a `5dee805`
  checkout, `conformance` (baseline holds), `lint-names`, `no-real-numbers`,
  `no-deployment-host`. `golangci-lint` was not run locally; CI runs it.
  **Live gate**: **not recorded**; spec §3.6(d) requires the maintainer to
  pair, list, send one text and receive a reply by hand. Also exercise
  mark-read (now fire-and-forget).

## `libgm` f756f0c → ed5dc19 (unreleased, live gate outstanding)

Nine upstream commits, 2026-11-16 to 2026-11-19 (upstream tagged `v0.2611.0`
at `3c3a878`, so the pseudo-version is now `v0.2611.1-…`). Six are
`pkg/connector` or release-only and are not vendored: `3c3a878` (bump version
to v26.11, which also moved the nested module's dependencies), `56e5162`
(startchat: fetch contacts once for nameless participant lookups), `cd2ffcd`
(warn about dropped old messages only when their ID is higher), `dc09c71`
(explain generic SMS/MMS send failures), `e599aed` (don't queue unchanged
CONNECTED bridge states) and `97528a9` (use dimensions and the sender MIME
type for incoming media). Three touch the vendored `pkg/libgm`:

- `105163a` — **breaking API change**: `(*Client).SetTyping` (`methods.go`)
  gains a `typing bool` argument, now
  `SetTyping(ctx, convID string, typing bool, simPayload *gmproto.SIMPayload)`,
  so callers can send typing *stops*. `internal/gm/libgm.go`'s
  `rawSetTyping` now passes `true`, which keeps Agent GM's current behaviour;
  the `internal/upstream` signature assertion and spec §3.1 were updated. The
  same commit makes the upstream bridge send typing only in RCS chats; Agent
  GM's REST `POST /v1/conversations/{id}/typing` does not filter by
  conversation type (informational; not changed here).
- `9f58c76` — `decryptInternalMessage` (`event_handler.go`) logs a debug line
  for data events whose content is only encrypted field 11. Logging only.
- `ed5dc19` — `pair_google.go`: `signInGaiaGetToken` is split into
  `signInGaia` plus the token step, `getGaiaPrimaryDevices`'s parsing moves
  to a free function `gaiaPrimaryDevices`, and a new exported
  `(*Client).PairedPhoneRegistered(ctx) (bool, error)` reports whether the
  paired phone (`DestRegID` or `DestPhoneID`) is still among the Google
  account's primary devices. Agent GM does not call it yet. `longpoll.go`:
  `dittoPinger.WaitForResponse` now treats a *closed* ping channel as no
  response instead of calling `OnRespond`; the recovery pinger only runs for
  active connections, so `RunBackground` is unaffected.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: `SetTyping` (above). Added:
  `PairedPhoneRegistered`.
- **Delivery-state and event vocabulary**: unchanged; no `gmproto` change.
- **Wire behaviour that changed**: none on the paths Agent GM uses; the ping
  channel change only affects the active-mode recovery pinger.
- **`go.mod` in the nested module**: toolchain `go1.27.2` → `go1.27.4`;
  `go.mau.fi/util` v0.11.0 → v0.11.1, `golang.org/x/crypto` v0.58.0 → v0.59.0,
  `maunium.net/go/mautrix` v0.32.0 → v0.33.0 and minor `x/*` bumps. The root
  `go.mod` was re-tidied: `go.mau.fi/util` v0.11.1, `x/crypto` v0.59.0,
  `x/text` v0.44.0, `x/exp`, `x/net`, `x/sync`, `x/sys` raised to match. The
  root `require` pins `v0.2611.1-0.20261119194137-ed5dc19eb2b4`.
- **Interaction with the maintained patch**: nothing retired, nothing added;
  the patch applies cleanly to pristine `ed5dc19` (the `longpoll.go` hunks
  moved by +2 lines, the `DoGaiaPairing` hunk by +4) and was regenerated.
  Old-base reconstruction matched before the bump; new-base reconstruction
  matches the vendored tree exactly, including `go.mod`, `go.sum` and both
  licenses.
- **Spec citations**: `file:line` citations into `pair_google.go` (after
  line 80) and `longpoll.go` (after line 229) are now offset; they were not
  renumbered in this bump.
- **Gate**: automated only — `pin-consistency`, `go build`, `go vet` (linux,
  windows, darwin/arm64), root `go test ./... -race`, the nested `pkg/libgm`
  race test, `fixture-validation` against a fresh `ed5dc19` clone,
  `conformance` (baseline holds), `lint-names`, `no-real-numbers`,
  `no-deployment-host`. `golangci-lint` was not run locally (the installed
  binary was built with Go 1.25); CI runs it. **Live gate**: **not
  recorded**; spec §3.6(d) requires the maintainer to pair, list, send one
  text and receive a reply by hand. Also exercise the typing endpoint
  (`SetTyping` signature changed) and a Google-account re-pair
  (`pair_google.go` changed).

## `libgm` 3bf5e3a → f756f0c (unreleased, live gate outstanding)

Eight upstream commits, 2026-11-09 to 2026-11-16. Four are `pkg/connector`
only and are not vendored: `0956207` (chatinfo: check participant visibility
before warning about a missing number), `2a4a130` (chatinfo: pause ghost
avatar fetches after the phone doesn't answer one), `b826f89`
(handlegmessages: treat SIM cards without a subscription as missing) and
`f756f0c` (backfill: deduplicate forward backfill of empty portals by message
ID). Four touch the vendored `pkg/libgm`:

- `4e0fecb` — `DownloadMedia` (`media.go`) now checks the HTTP status and, on
  a non-2xx response, closes the body and returns `events.HTTPError{Action:
  "downloading media"}` instead of handing back a stream that decrypts the
  error page. `internal/gm`'s `translateError` already maps `events.HTTPError`
  to `gm.HTTPError` (`google_http_error`), so a failed attachment download now
  surfaces as that error rather than a decryption failure from `io.ReadAll`.
- `11e304c` — `client.proto` / `client.pb.go`: new `RenameGroupData { string
  name = 1; }` as field 7 of `UpdateConversationRequest.data`, and a new enum
  value `ConversationActionStatus.RENAME_GROUP = 17`. Agent GM does not use
  either yet; the rest of that commit (renaming RCS groups from Matrix) is
  `pkg/connector`.
- `ec50396` — `PairingSession.ProcessServerInit` (`pair_google.go`) accepts
  server key coordinates shorter than 32 bytes and left-pads them with zeros
  into the 65-byte uncompressed P-256 point, instead of rejecting them.
  Coordinates longer than 32 bytes are still an error. Fixes an intermittent
  Google-account pairing failure when a coordinate has leading zero bytes.
- `b580a1a` — `decryptInternalMessage` (`event_handler.go`) now calls a new
  `fillMissingIDs` on decoded data events: for `UpdateEvents`,
  `ListConversationsResponse`, `GetConversationResponse`,
  `GetOrCreateConversationResponse` and `ListMessagesResponse` it fills an
  empty `Conversation.ConversationID` / `LatestMessageID` and
  `Message.MessageID` / `ConversationID` from the nested
  `SomeKindOfGroupID` / `LatestMessageAnotherID` / `AnotherMessageID` fields.
  Before this, Agent GM would have seen such conversations and messages with
  empty IDs.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: none in signature. `DownloadMedia`
  gains a new error return path (above).
- **Delivery-state and event vocabulary**: added
  `ConversationActionStatus.RENAME_GROUP = 17` and the `RenameGroupData`
  message. No delivery-state, message-status or event enum changed.
- **Wire behaviour that changed**: media downloads with a non-2xx status are
  reported as HTTP errors; short server-key coordinates in gaia pairing are
  accepted; missing top-level IDs are back-filled from nested ones.
- **`go.mod` in the nested module**: unchanged (`go.mod`/`go.sum` identical).
  The root `require` pins `v0.2610.1-0.20261116095921-f756f0cb7428`.
- **Interaction with the maintained patch**: nothing retired, nothing added;
  the patch applies cleanly to pristine `f756f0c` (only the `DoGaiaPairing`
  hunk's line offset moved, 313 → 317) and was regenerated. Old-base
  reconstruction matched before the bump; new-base reconstruction matches the
  vendored tree exactly, including `go.mod`, `go.sum` and both licenses.
- **Spec citations**: `file:line` citations into `event_handler.go` (+1 after
  line 104, +49 after line 133), `pair_google.go` (lines after 250 moved by +4) and
  `gmproto/client.pb.go` are now offset; they were not renumbered in this bump.
- **Repository check**: the full 40-character `f756f0c` hash contains a
  ten-digit decimal run bounded by hex letters, which
  `scripts/no-real-numbers.sh` flagged as a phone number. The script now
  masks full 40-character hex commit hashes before matching; numbers next to
  letters are still caught.
- **Gate**: automated only — `pin-consistency`, `go build`, `go vet`, root
  `go test ./... -race`, the nested `pkg/libgm` race test, `fixture-validation`
  against a fresh `f756f0c` clone, `lint-names`, `no-real-numbers`,
  `no-deployment-host`. **Live gate**: **not recorded**; spec §3.6(d) requires
  the maintainer to pair, list, send one text and receive a reply by hand.
  Also exercise a Google-account re-pair (`pair_google.go` changed) and an
  attachment download (`media.go` changed).

## `libgm` 6026696 → 3bf5e3a (unreleased, live gate outstanding)

Seventeen upstream commits, 2026-10-26 to 2026-11-07. Most are `pkg/connector`
or tooling (bridgelint pre-commit hook, startchat/chatinfo/chatsync fixes) and
are not vendored. Five touch the vendored `pkg/libgm`: `d49e4d7` (32 KiB
long-poll read buffer, `longpoll.go`), `34e0490` (`ErrPhoneInactive` /
`GaiaPhoneInactiveAfter` in `pair_google.go`), `ef5c4b1` (stop the ack ticker
on disconnect: `SessionHandler.ackStop`, `stopAckInterval`, called from
`Client.Disconnect`), `1aca87b` (more fields on the "Failed to decode incoming
RPC message" log) and `e7e197c` (`DownloadMedia`/`DownloadAvatar` return
`ErrClientIsNil` on a nil client).

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: none breaking. Added
  `libgm.ErrPhoneInactive` and `libgm.GaiaPhoneInactiveAfter` (48h): a gaia
  pairing timeout is now wrapped with `ErrPhoneInactive` when the phone's
  `LastSeen` is older than that. `startAckInterval` takes `ackMapLock` and is
  now stoppable.
- **Delivery-state and event vocabulary**: none. No `.proto` changed.
- **Wire behaviour that changed**: none on the wire. The long-poll reader
  buffer shrank from 2.5 MiB to 32 KiB per read (accumulation unchanged).
- **`go.mod` in the nested module**: unchanged. The root `require` pins
  `v0.2610.1-0.20261107153443-3bf5e3ade989`.
- **Interaction with the maintained patch**: nothing retired, nothing added;
  the patch applies cleanly to pristine `3bf5e3a` (only line offsets moved) and
  was regenerated. Old-base reconstruction matched before the bump; new-base
  reconstruction matches the vendored tree exactly. Review note: the upstream
  `ackStop` change makes `Disconnect` stop the ack ticker, which the
  background-session path (`RunBackground`, which sends its own final ACKs)
  does not depend on.
- **Gate**: see the automated-gate results recorded in the PR. **Live gate**:
  **not recorded**; spec §3.6(d) requires the maintainer to pair, list, send
  one text and receive a reply by hand. Also exercise a Google-account
  re-pair, since `pair_google.go` changed.

## `libgm` c1697e9 → 6026696 (unreleased, live gate outstanding)

Four upstream commits, 2026-10-19 to 2026-10-23: `ab98fe9` (set name when
creating groups; `pkg/connector` only), `83d029c` (re-pair on a copy of the
existing session), `3e25c2f` (map errors to message statuses; mostly
`pkg/connector`) and `6026696` (lock cookies in auth data when marshaling).
Three touch the vendored `pkg/libgm`: `client.go`, `media.go`, `pair.go`.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: **breaking** for `UploadMedia`,
  `DownloadMedia`, `StartUploadMedia` and `FinalizeUploadMedia`: each now takes
  a leading `ctx context.Context` and builds its requests with
  `http.NewRequestWithContext`. `internal/gm` no longer wraps the two it calls
  in a goroutine plus `select`; it passes the caller's `ctx` through, so
  cancelling now aborts the HTTP request. Added: `AuthData.MarshalJSON` (takes
  `CookiesLock` while marshaling) and `AuthData.CopyForRepair`.
- **Delivery-state and event vocabulary**: none. No `.proto` changed.
- **Wire behaviour that changed**: media upload/download/avatar failures now
  return `events.HTTPError{Action, Resp}` instead of a bare
  `unexpected status code N` / `avatar download http N` error. `Unpair` returns
  `nil` without a request for a Google account with no `PairingID`.
- **`go.mod` in the nested module**: unchanged from `c1697e9`. The root
  `require` pins `v0.2610.1-0.20261023204119-6026696bf7cd`.
- **Interaction with the maintained patch**: nothing retired, nothing added;
  the patch applies cleanly to pristine `6026696` (only line offsets moved) and
  was regenerated. Old-base reconstruction matched before the bump; new-base
  reconstruction matches the vendored tree exactly.
- **Gate**, automated: `go build ./...`, `go test ./...`, nested
  `go test ./pkg/libgm -race`, `scripts/pin-consistency.sh`, and the
  `fixtures`-tagged `internal/upstream` validation against `6026696` all pass.
  **Live gate**: **not recorded**; spec §3.6(d) requires the maintainer to
  pair, list, send one text and receive a reply by hand. Also exercise one
  media send and one media download, since their call path changed.

## `libgm` 186284e → c1697e9 (unreleased, live gate outstanding)

Nine upstream commits, 2026-10-12 to 2026-10-18, by the upstream maintainer and
contributors. Four touch the vendored `pkg/libgm`: `8c17c77` (bridge location
messages; `.proto` only), `5a43d57` (re-pair with the previously paired phone),
`1bd3a84` (report another phone on the account after gaia logout; `pkg/connector`
plus the `HasOtherGaiaPhone` helper from `5a43d57`) and `c1697e9` (atomic
`longPollingConn`). The rest are `pkg/connector` only or a version bump to `v26.10`.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: none removed or retyped. Added:
  `AuthData.DestPhoneID` (set by `FinishGaiaPairing`, persisted in the session
  JSON, `omitempty`), `Client.HasOtherGaiaPhone`, `ErrPhoneNotFound`.
  `StartGaiaPairing` now restricts to the device matching `DestPhoneID` when
  set, and device enumeration moved into `getGaiaPrimaryDevices`.
  `Client.longPollingConn` is now `atomic.Pointer[io.ReadCloser]` (unexported).
- **Delivery-state and event vocabulary**: new proto message `LocationContent`
  and `MessageInfo.data` oneof field `locationContent = 5`. No enum values
  added or removed.
- **Wire behaviour that changed**: none.
- **`go.mod` in the nested module**: copied verbatim from upstream; toolchain
  go1.27.1 → go1.27.2, `go.mau.fi/util` v0.11.0, `maunium.net/go/mautrix`
  v0.32.0 (connector-only), and x/crypto, x/net, x/sys, x/text, x/sync bumps.
  The root `require` pins `v0.2610.1-0.20261017225230-c1697e99a45b`.
- **Interaction with the maintained patch**: nothing retired, nothing added.
  The `client.go` hunk adding `DisablePostPairConnect`/`backgroundBusy` did not
  apply textually because upstream rewrote the neighbouring `Client` struct
  fields; it was ported by hand (same two fields, same position). All other
  hunks applied cleanly. Old-base (`186284e`) reconstruction matched the
  committed tree before the bump, and new-base reconstruction from the
  regenerated patch matches the vendored tree exactly. The patch's own
  `longPollingConn` uses (none) are unaffected by the atomic change.
- **Gate**, automated: see the PR description. **Live gate**: **not
  recorded**; spec §3.6(d) requires the maintainer to pair, list, send one
  text and receive a reply by hand. Note the new `DestPhoneID` only affects
  pairings performed after this bump.

## `libgm` caaeaa7 → 186284e (unreleased, live gate outstanding)

Two upstream commits by the upstream maintainer, 2026-10-05 and 2026-10-11:
`03662ea` (add support for blocking chats; `pkg/connector` only) and `186284e`
(`chatsync,libgm: fix panic`).

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged).
- **Symbols in spec §3.1 that changed**: none. The only vendored change is
  `methods.go`: `ListConversations` now returns `ErrClientIsNil` when called
  on a nil `*Client` instead of panicking. Signature unchanged.
- **Delivery-state and event vocabulary**: none. No `.proto` changed.
- **Wire behaviour that changed**: none.
- **`go.mod` in the nested module**: copied verbatim from upstream
  `186284e`; the only change is `maunium.net/go/mautrix` `0748d1ea` →
  `f14e6b5f` (connector-only, not compiled here). The root `require` now pins
  `v0.2609.1-0.20261010212621-186284eea622`.
- **`pkg/connector`** (not vendored): `capabilities.go`, `chatinfo.go`,
  `chatsync.go`, `handlematrix.go` implement chat blocking and the panic fix.
  None of it is behaviour Agent GM mirrors.
- **Interaction with the maintained patch**: nothing retired, nothing added;
  the patch applies cleanly to pristine `186284e` and is unchanged. Old-base
  (`caaeaa7`) reconstruction matched the committed tree before the bump.
- **Gate**, automated: see the PR description. **Live gate**: **not
  recorded**; spec §3.6(d) requires the maintainer to pair, list, send one
  text and receive a reply by hand.

## `libgm` d7b1aaf → caaeaa7 (unreleased, live gate outstanding)

Six upstream commits, all by the upstream maintainer between 2026-09-16 and
2026-09-22: `1574ae8` (`pkg/connector` only), `26b9ec6` (version bump to
`v26.09`, `go.mod`/`go.sum` and `CHANGELOG.md` only), `c6d5cae` (`pkg/connector`
only), `c1b622f` ack pending events immediately on logout, `a3ce80c` more
stable id for Google logins, `caaeaa7` allow re-pairing with existing cookies.
Three touch the vendored `pkg/libgm`: `c1b622f`, `a3ce80c`, `caaeaa7`.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged; no fresher `ConfigVersion`
  has been published upstream since the `d7b1aaf` bump).
- **Symbols in spec §3.1 that changed**:
  - `pair_google.go`: the local `primaryDeviceID` struct gained an `UnknownTS
    uint64` field, populated from `dev.GetItem8().GetUnknownTimestamp()` (new
    in `a3ce80c`) inside `StartGaiaPairing`. **`FinishGaiaPairing`'s returned
    phone ID changed**: it was
    `fmt.Sprintf("%s/%d", ..., ps.DestRegDevice.UnknownInt)` and is now
    `fmt.Sprintf("%s/%d", ..., cmp.Or(ps.DestRegDevice.UnknownTS,
    ps.DestRegDevice.UnknownInt))` — it prefers the new `UnknownTS` field
    whenever Google populates it (falling back to the old `UnknownInt`
    otherwise). Agent GM stores this string verbatim in the `phone_id` column
    and treats it as opaque: it is not part of account identity, which is
    `AuthData.Mobile.SourceID` (spec §3.2, D28, where this return value is
    listed among the device-scoped fields that are unusable as an account
    key). So the effect is cosmetic: a pairing performed after this bump may
    store a differently-shaped second component than one performed before it,
    for the same physical phone, if Google now returns a nonzero
    `Item8.UnknownTimestamp`. Existing rows are never recomputed. Neither
    `StartGaiaPairing`'s nor `FinishGaiaPairing`'s signature moved.
  - `pkg/libgm/gmproto/authentication.proto` / `authentication.pb.go`:
    `RPCGaiaData.Item4.Item8.unknownTimestamp` widened from `int32` to
    `uint64` (`a3ce80c`), and a new sibling field `unknownInt2` (`int32`, tag
    4) was added but is not read by Agent GM or by libgm's own pairing code.
  - `client.go`: `AuthData` gained a `ClearPairing()` method (zeroes
    `Browser`, `Mobile`, `TachyonAuthToken`, `TachyonExpiry`, `TachyonTTL`,
    `WebEncryptionKey`, `PairingID`) and `AuthData.TachyonExpiry`'s JSON tag
    changed from `omitempty` to `omitzero` (`caaeaa7`, for the connector's new
    re-pairing-with-existing-cookies flow in `pkg/connector/login.go`, not
    vendored). Agent GM does not call `ClearPairing` and does not serialize
    `AuthData` through `encoding/json` for this field's purpose, so this is
    available-but-unused, not a behavior change for Agent GM today.
  - `event_handler.go`: `handleUpdatesEvent`'s `GaiaLoggedOut` branch now
    calls `c.sessionHandler.sendAckRequest()` before triggering the event
    (`c1b622f`), so the pending-events ack fires immediately on logout instead
    of waiting for the next ack tick. Agent GM's `EventGaiaLoggedOut` handling
    (`internal/gm/libgm.go:852`) does not change; this only affects when
    upstream's own ack HTTP request fires relative to the logout event, which
    Agent GM does not observe directly.
  - `session_handler.go`: `sendAckRequest` (now `sendAckRequestContext`, see
    the patch note below) gained a nil-receiver guard so the new
    unconditional call above cannot panic on a nil `*SessionHandler`.
  - Nothing else in §3.1 moved.
- **Delivery-state and event vocabulary**: none. No `.proto` file other than
  `authentication.proto` changed, and that change (above) is pairing-only,
  not delivery-state or event traffic.
- **Wire behaviour that changed**: an ack request for queued events now fires
  synchronously when a `GaiaLoggedOut` event is decoded, rather than waiting
  for the next five-second ack tick or the next `RunBackground` drain.
  Nothing else observed; the `Item8.unknownTimestamp` widening is a decode
  change for a field libgm already read as part of pairing, not a new
  request/response shape.
- **`go.mod` in the nested module**: copied verbatim from upstream `caaeaa7`,
  same as every prior bump (`AGENT_GM_PATCHES.md`'s imported-files list).
  `go.mau.fi/util` `8d876c16` → `a4c0d5b8`, `maunium.net/go/mautrix`
  `e984191a` → `0748d1ea` (connector-only, not compiled here),
  `github.com/stretchr/testify` `v1.11.1` → `v1.12.0`, `golang.org/x/crypto`
  `v0.55.0` → `v0.57.0`, `golang.org/x/exp`, `golang.org/x/net`,
  `golang.org/x/sys`, `golang.org/x/text`, `github.com/mattn/go-sqlite3`,
  `github.com/petermattis/goid` and `github.com/yuin/goldmark` each moved to
  their upstream-pinned patch releases. `go build`/`go vet`/`go test` against
  the nested module (only `pkg/libgm` present, `pkg/connector` not vendored)
  are unaffected by the requires only the connector would need
  (`github.com/lib/pq`, `github.com/skip2/go-qrcode`,
  `maunium.net/go/mauflag`) still being listed — same as at `d7b1aaf`, where
  they are present too and equally unused by the vendored subset. The root
  `go.mod`'s `replace` and the local import of the patched tree are
  unchanged; the root `require` now pins
  `v0.2609.1-0.20260922114237-caaeaa7d8d56`.
- **`pkg/connector`** (not vendored): `bridgestate.go`, `client.go`,
  `handlegmessages.go` and `login.go` implement re-pairing with existing
  cookies (`caaeaa7`); `capabilities.go` rejects captions in RCS chats
  (`c6d5cae`); `handlegmessages.go` also stops forcing the other-user sender
  on DM deletions (`1574ae8`). None of it is behaviour Agent GM mirrors.
- **Interaction with the maintained patch**
  (`third_party/mautrix-gmessages/AGENT_GM_PATCHES.md`): nothing retired,
  nothing added. Every hunk applied cleanly against the pristine `caaeaa7`
  tree except `session_handler.go`'s `sendAckRequest`, where upstream's new
  nil-receiver guard (`c1b622f`) lands inside the same function this patch
  splits into `sendAckRequest`/`sendAckRequestContext`; that hunk was merged
  by hand, moving the guard into `sendAckRequestContext` (the real body) and
  returning `nil` instead of a bare `return`. The patch file was regenerated
  from pristine `caaeaa7` and reconstructs the committed tree exactly (still 7
  files: `background_session.go`, `background_session_test.go`, `client.go`,
  `gmproto/build.sh`, `longpoll.go`, `pair_google.go`, `session_handler.go`).
- **Race suppressions** (`scripts/race-suppressions.txt`): re-audited against
  the `caaeaa7` diff. None of the four touched files (`client.go`,
  `event_handler.go`, `session_handler.go`, `pair_google.go`) intersect
  `postConnect`, `HandleRPCMsg`, `closeLongPolling` or `doLongPoll`, the four
  suppressed frames; no new unsynchronized access was introduced in this
  bump's diff. `longpoll.go`, where those frames live, is unchanged by
  `caaeaa7`.
- **Gate**, automated: `go build ./...` and `go vet ./...` are clean in the
  nested `third_party/mautrix-gmessages` module against the reconstructed
  `caaeaa7` + patch tree; `CGO_ENABLED=1 go test ./pkg/libgm/... -race
  -count=1` passes there (`TestPassiveCancellationNeverClaimsActiveSession`
  among them). The old-base reconstruction check in the patch guide was run
  first and matched pristine `d7b1aaf` exactly; the new-base reconstruction
  (pristine `caaeaa7` + regenerated patch) matches the committed tree exactly
  (`diff -rq`, zero output). `pin-consistency`, `fixture-validation` (the
  §13.4 assertions against a fresh clone of `caaeaa7`; none of them assert on
  `FinishGaiaPairing`'s implementation, only its signature, so they do not
  exercise the `UnknownTS`/`UnknownInt` change above), `lint-names`,
  `no-real-numbers` and `no-deployment-host` pass, as do `go vet` for Windows
  and Darwin and `CGO_ENABLED=1 go test ./... -race -count=1` at the root.
  CI on the PR (#29) passed every job, including `check` (which runs
  `golangci-lint`) and `conformance`.
- **Live gate**: **not recorded.** Spec §3.6(d) requires pair, list, send one
  text, receive a reply, run by the maintainer by hand against a real paired
  account; this bump was prepared by an automated dependency-update routine
  with no phone to pair against, and no run has been recorded here since. It
  is owed. Beyond the usual list/send/receive/session-reload suite, check:
  (1) what `FinishGaiaPairing` returns on a fresh pairing, i.e. whether
  Google now populates `Item8.UnknownTimestamp` (informational; `phone_id` is
  not an account key); (2) that a `GaiaLoggedOut` event (logging the
  paired Google account out, or waiting for cookies to expire) still reaches
  `EventGaiaLoggedOut` correctly now that libgm acks pending events
  synchronously on that path.
- **What the gate did not cover**: everything the live gate above would have
  covered — a fresh pairing, list, send, receive, session reload, and the
  `GaiaLoggedOut` path — plus media and group creation, unchanged from the
  `d7b1aaf` bump.

## `libgm` b0d61b4 → d7b1aaf (unreleased)

Eight upstream commits, all by the upstream maintainer on 2026-09-11 and
2026-09-14: `a894267` (`.github` only), `40b0f43` (`pkg/connector/login.go`
only), `6ce6b49` streaming downloads, `10110fd` full `ListConversationsRequest`,
`612eadb` empty phone in `DeleteConversation`, `f4089e7` (connector only),
`e6cc299` long-poll timeout logs, `d7b1aaf` nil safety on public methods.

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged; still stale against
  Google's live version, 2026.9.10 at the gate below, so §3.6 D3 still
  applies to conversation creation).
- **Symbols in spec §3.1 that changed**:
  - `methods.go`: `ListConversations(ctx, count int, folder)` became
    `ListConversations(ctx, req *gmproto.ListConversationsRequest)`. Agent GM's
    one call site (`internal/gm/libgm.go`, `rawListConversations`) now builds
    `&gmproto.ListConversationsRequest{Count, Folder}`; the
    `conversationsFetchedOnce` behaviour (§3.7) is unchanged.
  - `media.go`: `DownloadMedia(mediaID, key)` returns `io.ReadCloser` instead
    of `[]byte` — a streaming AES-GCM decryptor (`crypto.AESGCMDecryptStream`,
    new file `crypto/aesgcmstream.go`) over the HTTP body, decrypting chunk by
    chunk with a 4 MiB chunk ceiling. Agent GM's one call site (`rawDownload`)
    drains it with `io.ReadAll` inside the existing goroutine and closes it, so
    `Backend.Download` still returns `[]byte` and the media cache is unchanged.
  - `media.go`: `DownloadAvatar` keeps its signature but is now capped at
    5 MiB by `http.MaxBytesReader`; a larger avatar fails the read instead of
    being buffered.
  - `methods.go`: `DeleteConversation` now sends `Phone` only when non-empty
    (`ptr.NonZero`). Agent GM always passes a phone, so no observable change.
  - `client.go` and friends: every public method on a nil `*Client` (and
    `ResetSessionID`/`buildMessage` on a nil `*SessionHandler`) now returns
    `ErrClientIsNil` or no-ops instead of panicking; `getSessionHandler()` is
    the nil-safe accessor `methods.go` uses. Agent GM never holds a nil client,
    so this is defensive only. `triggerEvent` takes `any` instead of
    `interface{}` (identical type).
  - Nothing else in §3.1 moved; `NewClient`, `Connect`, `ConnectBackground`,
    `Reconnect`, pairing and every RPC wrapper keep their `b0d61b4` signatures.
- **Delivery-state and event vocabulary**: none. No `.proto` file changed.
- **Wire behaviour that changed**: none on the Google side. Downloads now
  decrypt as the body streams rather than after `io.ReadAll`; the request
  headers and URL are the same. The foreground long-poll read timeout
  (`e6cc299`) only adds `last_read_start`/`last_read` to the warning it
  already logged.
- **`go.mod` in the nested module**: `go.mau.fi/util` `eb612d93` → `8d876c16`
  (for `ptr.NonZero`), `maunium.net/go/mautrix` `4ed72472` → `e984191a`
  (connector-only, not compiled here), and `gabriel-vasile/mimetype` dropped
  as a direct requirement. The root `go.mod` follows `go.mau.fi/util`; the
  `replace` and the local import of the patched tree are unchanged.
- **`pkg/connector`** (not vendored): `handlegmessages.go` streams downloads
  into Matrix uploads, `chatsync.go` dispatches `GMChatResync` asynchronously,
  `login.go` fixes the override-login context. None of it is behaviour Agent
  GM mirrors.
- **Interaction with the maintained patch**
  (`third_party/mautrix-gmessages/AGENT_GM_PATCHES.md`): nothing retired,
  nothing added. Every hunk applied cleanly against the pristine `d7b1aaf`
  tree except `readLongPoll`, where upstream's `lastRead`/`lastReadStart`
  timestamps land inside the function the patch rewrites; that hunk was
  merged by hand and both sides are kept. The patch file was regenerated from
  pristine `d7b1aaf`, reconstructs the committed tree exactly, and now carries
  18 hunks (was 17: the timestamps split one `readLongPoll` hunk in two).
- **Race suppressions** (`scripts/race-suppressions.txt`): re-audited. Upstream
  added no locking around `skipCount`, `longPollingConn`, `listenID` or
  `disconnecting`, and the four suppressed frames (`postConnect`,
  `HandleRPCMsg`, `closeLongPolling`, `doLongPoll`) still exist and still
  perform the accesses; every entry stays.
- **Gate**, automated: `go build ./...` and `go vet ./...` are clean at the
  root and in the nested module; `CGO_ENABLED=1 go test ./... -race -count=1`
  passes at the root and `CGO_ENABLED=1 go test ./pkg/libgm -race -count=1`
  in the nested module (`TestPassiveCancellationNeverClaimsActiveSession`
  among them); `pin-consistency`, `fixture-validation` (the §13.4 assertions
  against a fresh clone of `d7b1aaf`, with the two signature strings above
  updated), `lint-names`, `no-real-numbers`, `no-deployment-host` and
  `changeset-check` pass, as does `conformance` against
  `scripts/mcp-conformance-baseline.yaml` in both directions. The old-base
  reconstruction check in the patch guide was run first and matched pristine
  `b0d61b4` exactly.
- **Live gate** (spec §3.6(d), §13.3), run by the coordinator on 2026-09-14
  against the real paired account from this branch at `59f4ab6` plus the two
  test-harness changes below, with the deployment stopped so the gate owned
  the session and a copy of the data directory taken first; every test with
  `-race` and the suppression list:
  - **list** — the approved direct conversation is in
    `ListConversations(FolderInbox)` through the new request struct and
    ingests to a `conv_` ID.
  - **send one text** — `SendText` returned `SUCCESS`; the echo carried the
    sent `TmpID`, then `sending` and `sent`; confirmed in the receiving
    handset's SMS thread.
  - **receive a reply** — the inbound text from the approved number arrived
    inside the ten-second window with the right direction and sender.
  - **session reload** — the account reloaded from its session file and
    reached `connected` without re-pairing.
  - **ConfigVersion and default SMS app** — `config_version_compiled`
    2026.9.2.4.6 against `config_version_live` **2026.9.10.4.6** (Google moved
    from 2026.9.9 since the last gate), so `stale=true`; `is_default_sms_app=true`.
    Upstream `d7b1aaf` is upstream `HEAD` and still carries 2026.9.2, so
    conversation *creation* stays exposed to `google_undocumented_status` (D3).
  - **media download** (the path this bump rewrote) — every attachment in the
    approved direct conversation(s), eight files from 5 KB to 2.4 MB, PNG and
    a HEIF that Google serves as a JPEG, downloaded through the streaming
    decryptor. **The same test run from the `b0d61b4` checkout against the
    same data produced byte-identical files** (`cmp` on all of them), so the
    chunked `AESGCMDecryptStream` reproduces the old `io.ReadAll`-then-decrypt
    output exactly, including across chunk boundaries. Note for anyone
    reading the store: Google declares the *original* size on an attachment
    it has transcoded, so `size_bytes` can be smaller than the download;
    that predates this bump.
  - **media send** — `Upload` of a 5 KB PNG, an immediate `Download` of the
    fresh upload (identical bytes), `SendMedia` with a caption returned
    `SUCCESS`, the echo carried the `TmpID` and one attachment, then
    `sending` and `sent`; the attachment, downloaded after it was listed, is
    identical to the uploaded file. Two observations: the phone answers
    `FAILURE_3` to the header-only `tinyJPEG` the Slice 2 gate uses through
    the server, so this leg sends a real image; and the `sent` echo does not
    yet carry the media id and key, which appear once the message is listed.
  - **Harness changes made to run it**, both in `internal/livegate`: the send
    guard (`refuseUnlessOnlyApproved`) now ignores a *hidden* participant
    that carries the owner's own number — Google Messages lists the paired
    phone a second time on this thread as a non-"me" participant, on both
    pins, and the old guard refused to send; and `media_live_test.go` adds the
    two media tests above.
- **What the gate did not cover**: a fresh pairing, an *inbound* MMS from the
  test phone (its automation sends SMS only; download was exercised on
  attachments the phone had already received and on the echo of the media
  send), the push-mode checklist, and group creation. One `openLive` connect
  during the run timed out with `phone_not_responding` after 60 s and
  succeeded on the next attempt; the same happened on no other of the
  eleven connects, and the old pin was not tried at that moment, so it is
  recorded as transient rather than attributed.
- **Reviewer notes on the vendored tree**: upstream's `readLongPoll` now
  writes `lastRead`/`lastReadStart` in the read loop and reads them from the
  one-minute foreground timeout goroutine without synchronisation. That is a
  new upstream race site that fires only when the foreground long-poll goes
  a minute without a read, so the gate did not hit it; it is outside the four
  suppressed frames and would fail a `-race` run that did. `DownloadMedia`
  still does not check the HTTP status code (it never did), so a non-2xx body
  now fails in the decryptor's header check instead of the old
  `failed to decrypt media`.

## `libgm` be48a58 → b0d61b4 (unreleased)

- **`ConfigVersion`**: 2026.9.2 → 2026.9.2 (unchanged; not urgent under D3).
- **Symbols in spec §3.1 that changed**:
  - `client.go`: `NewClient(authData, pk, logger)` gained a fourth parameter,
    `httpSettings exhttp.ClientSettings`; it replaces the hardcoded transport
    and the removed `SetProxy` method (proxying is now configured through
    `exhttp.ClientSettings.WithProxy` before the client is built). Agent GM's
    two call sites (`internal/gm/libgm.go`) now pass
    `exhttp.SensibleClientSettings`.
  - `client.go`: `Connect`, `ConnectBackground` and `Reconnect` all gained a
    leading `ctx context.Context` parameter, threaded down into
    `startLongPolling`/`doLongPoll`. Agent GM's callers already had a context
    in scope at every call site and now pass it through.
  - `pair_google.go`: `StartGaiaPairing(ctx)` became
    `StartGaiaPairing(ctx, bgCtx context.Context)` — a second, longer-lived
    context for the pairing long-poll goroutine, separate from the
    per-request `ctx`. `DoGaiaPairing` (Agent GM's only entry point) passes
    `ctx` for both and is otherwise unchanged.
  - `pair.go`: `StartLogin()` became `StartLogin(ctx context.Context)`. Dead
    code for Agent GM (D19: QR pairing is withdrawn and unused), updated for
    compilation only.
  - No symbol was removed from spec §3.1 except `SetProxy`, which Agent GM
    never called.
- **Delivery-state and event vocabulary**: none. No `.proto` file changed
  between the two commits.
- **Wire behaviour that changed**: none observed. The two commits that touch
  `pkg/libgm/longpoll.go` (`e00c4031`, `2acd3449`) add a per-request
  `context.CancelFunc` and a one-minute read-timeout cancellation for the
  *foreground* (non-background) long-poll path — a case Agent GM's own
  `Connect` uses but the maintained patch does not touch. They do not change
  status codes, headers, or the wire payloads.
- **Interaction with the maintained patch**
  (`third_party/mautrix-gmessages/AGENT_GM_PATCHES.md`): upstream's own
  `e00c40312938...` commit threads `context.Context` through `doLongPoll` and
  the `dittoPinger`, which is the same intent as the patch's former
  `doLongPollContext` split and its ad hoc `ctx`/`reconnectCtx` fields on
  `dittoPinger` — upstream now carries both natively, so that part of the
  patch is retired rather than re-applied. What the patch still adds on top,
  unchanged in effect: `RunBackground`/`waitBackgroundRetry`/`backgroundBusy`
  (`background_session.go`), `refreshAuthTokenContext`
  (reintroduced in `client.go`, since upstream does not have a
  context-aware `refreshAuthToken`), the `loggedIn && !background` recovery
  pinger gate, the three `time.Sleep` → `waitBackgroundRetry` swaps and the
  `ctx.Err()` early-return in `doLongPoll`'s retry loop, and `readLongPoll`'s
  `backgroundBusy`-aware idle-close (closing the specific response body via
  `idleClosed`/`rc.Close()` rather than `closeLongPolling()`, and counting an
  intentional idle close as a clean return). `patches/background-session.patch`
  was regenerated from the new base against this tree.
- **Gate**: `devbox run check` is clean, including `golangci-lint`, at the
  repository root, and `CGO_ENABLED=1 go test ./pkg/libgm -race -count=1`
  passes in the nested `third_party/mautrix-gmessages` module
  (`TestPassiveCancellationNeverClaimsActiveSession` among them).
  `devbox run pin-consistency`, `devbox run fixture-validation` and
  `devbox run conformance` all pass, conformance against
  `scripts/mcp-conformance-baseline.yaml` in both directions.
- **Live gate** (spec §3.6(d), §13.3), run by the coordinator by hand against
  the real paired account, with the deployment stopped so the gate owned the
  session and a copy of the data directory taken first:
  - **list** — the approved direct conversation is in
    `ListConversations(FolderInbox)` and ingests to a `conv_` ID.
  - **send one text** — `SendText` returned `SUCCESS`; the remote echo carried
    back the same bare-UUID `TmpID` that was sent, followed by delivery states
    `sending` then `sent`. Confirmed on the receiving handset as well as in
    the echo, so this is a real send and not a reported one.
  - **receive a reply** — an inbound message with the expected text arrived
    from the approved number inside the test's ten-second window and was
    ingested with the right direction and sender.
  - **session reload** — every account reloaded from its session file,
    connected without re-pairing, and reached `connected` with the session
    still present.
  - **ConfigVersion and default SMS app** — `config_version_compiled`
    2026.9.2.4.6 against `config_version_live` 2026.9.9.4.6, so `stale=true`,
    and `is_default_sms_app=true`. **The pin is stale against Google even
    after this bump**: upstream `b0d61b4` is upstream `HEAD` and still carries
    2026.9.2, so there is no fresher pin to take. Conversation *creation*
    stays exposed to `google_undocumented_status` (§3.6 D3) until upstream
    publishes a newer `ConfigVersion`; sends into existing conversations are
    unaffected, as this gate shows.
- **What the gate did not cover**, so that nobody reads the above as more than
  it is:
  - **a fresh `pair`.** The gate attached to the existing pairing and proved
    session reload instead; re-pairing needs the owner at the physical handset
    and a Google sign-in. §3.6(d) names pairing, and it was not exercised.
  - **the push-mode checklist** in
    [`AGENT_GM_PATCHES.md`](../third_party/mautrix-gmessages/AGENT_GM_PATCHES.md#live-gate-for-a-pin-or-connection-change).
    The §13.3 suite connects actively (`AGENT_GM_CONNECTION_MODE` is read only
    by the server), so push receipt, background fetch, the fifteen-minute
    catch-up and pending-wake restart recovery are deployment-time checks
    (step 7 of that list) and are still owed after release.
  - **media, and group creation.** Text only; claim neither.
  The gate ran with `-race` and the suppression list added in the same release
  (spec §13.3), so the two unsynchronised upstream fields it names were
  ignored and everything else was still watched.

`go-sdk` is unchanged at this bump. npm moved at `v1.0.1` for the reason in
the table.
