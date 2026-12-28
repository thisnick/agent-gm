# Maintained libgm patch: background request sessions

Read this record before updating the upstream pin or changing connection
behavior. It describes the implementation shipped in Agent GM v1.3.0 and
carried forward onto the `b0d61b4`, then the `d7b1aaf`, `caaeaa7`, `186284e`, `c1697e9`, `6026696`, `3bf5e3a`, `f756f0c`, `ed5dc19`, `5dee805`, `fd59202`, `fa8b5af`, `203ca86`, and now the `9c9295b`
pin, including its known limitations.

## Source and reproducible patch

- Upstream: <https://github.com/mautrix/gmessages>.
- Base commit: `9c9295b99c3d9335878292286f6d8a11db81f003`.
- Go version: `v0.2612.1-0.20261222153721-9c9295b99c3d`.
- Imported files: upstream `pkg/libgm`, `go.mod`, `go.sum`, `LICENSE`, and
  `LICENSE.exceptions`. The Matrix connector is not copied.
- First shipped in commit `1f8659ed279ac1f30526078c77613def7822145a` (PR #15),
  against base commit `be48a58b733825f6dfd6bb630af5f236d3bc9ae8`. Carried
  forward onto `b0d61b4`, then `d7b1aaf`, then `caaeaa7`, then `186284e`, then `c1697e9`, then `6026696`, then `3bf5e3a`, then `f756f0c`, then `ed5dc19`, then `5dee805`, then `fd59202`, then `fa8b5af`, then `203ca86`, and now `9c9295b` per the procedure
  below; see [docs/upstream-pin.md](../../docs/upstream-pin.md) for what
  changed in each bump and what upstream now does natively (the former
  `doLongPollContext` split and the `dittoPinger` context fields). The
  `d7b1aaf` bump added nothing to and retired nothing from the patch; only the
  `readLongPoll` hunk had to be merged by hand. The `caaeaa7` bump likewise
  added nothing to and retired nothing from the patch; only the
  `sendAckRequest` hunk had to be merged by hand, because upstream's own new
  nil-receiver guard on `sendAckRequest` lands inside the same function this
  patch splits into `sendAckRequest`/`sendAckRequestContext` (see its row
  below). The `186284e` bump added nothing to and retired nothing from the
  patch; its only `pkg/libgm` change (a nil-receiver guard in
  `ListConversations`, `methods.go`) is outside every patched file and the
  patch applied cleanly. The `c1697e9` bump likewise added nothing to and
  retired nothing from the patch; only the `Client` struct hunk in `client.go`
  (the `DisablePostPairConnect`/`backgroundBusy` fields) had to be ported by
  hand, because upstream's `longPollingConn` change and `DestPhoneID` field
  moved the surrounding lines. The `6026696` bump again added nothing to and
  retired nothing from the patch; it applied cleanly and only line offsets
  moved (upstream's `media.go`, `pair.go` and `AuthData` changes are outside
  every patched hunk). The `3bf5e3a` bump also added nothing to and retired nothing from the patch; it applied cleanly and only line offsets moved. Upstream's changes (a stopped ack ticker, `stopAckInterval`, in `session_handler.go`/`client.go`; a 32 KiB long-poll read buffer; richer decode-failure logging; `ErrPhoneInactive` in gaia pairing; nil-receiver guards on media downloads) are outside every patched hunk, but the `startAckInterval`/`stopAckInterval` pair now sits beside this patch's `sendAckRequestContext` split. The `f756f0c` bump likewise added nothing to and retired nothing from the patch; it applied cleanly and only line offsets moved (one hunk in `pair_google.go`, by four lines). Upstream's changes (`fillMissingIDs` in `event_handler.go`'s `decryptInternalMessage`; zero-padding short server-key coordinates in `ProcessServerInit`; a non-2xx status check returning `events.HTTPError` in `DownloadMedia`; a new `RenameGroupData`/`RENAME_GROUP` in `client.proto`) are outside every patched hunk. The `ed5dc19` bump likewise added nothing to and retired nothing from the patch; it applied cleanly and only line offsets moved (the `longpoll.go` hunks by two lines, the `pair_google.go` hunk by four). Upstream's changes (a new exported `PairedPhoneRegistered` plus a `signInGaia`/`gaiaPrimaryDevices` refactor in `pair_google.go`; `dittoPinger.WaitForResponse` ignoring a closed ping channel instead of counting it as a response; a debug log for field-11 data events in `event_handler.go`; and a breaking `SetTyping(ctx, convID, typing bool, simPayload)` signature in `methods.go`) are outside every patched hunk. The recovery pinger change touches a path this patch disables in background mode, so it does not affect `RunBackground`. The `5dee805` bump likewise added nothing to and retired nothing from the patch; it applied cleanly and only line offsets moved (the `session_handler.go` hunks by 25 lines, `client.go` by one). Upstream's changes (a `postMessage` helper in `session_handler.go` that raises `ListenFatalError{ErrPairingPermissionDenied}` after three consecutive 403s and wraps post-write transport failures and response-wait context expiry in `ErrNoServerResponse`; an `hmacFailures` counter in `HandleRPCMsg` raising `ListenFatalError{ErrPairingKeysRejected}` after twenty consecutive HMAC failures; a fire-and-forget `MarkRead`; new `LinkPreview` and `ConversationActionStatus` protobuf values) are outside every patched hunk. `sendAckRequestContext` does not go through the new `postMessage`, so ACK 403s are not counted. The `fd59202` bump also added nothing to and retired nothing from the patch, but one `longpoll.go` hunk had to be merged by hand. Upstream `9df4e49` rewrote the retry bookkeeping at the top of `doLongPoll`: `errorCount := 1` became `errorCount := 0` plus an `errored` flag and a `retryIn` helper that retries the first consecutive failure after 2 s silently and, in background mode, gives up on the second. So the hunk adding the `ctx.Err()` early return and `refreshAuthTokenContext(ctx, nil)` no longer applied textually, and the token-refresh and listen-request `time.Sleep` hunks went with it. They were ported by intent: the early return and the context-aware refresh still open the retry loop, and all three retry delays still go through `waitBackgroundRetry`. The `client.go` hunks moved by six lines and `pair_google.go` by thirteen. Upstream's other changes (exported `CancelGaiaPairing`, device-selection and finish-data changes in `pair_google.go`, a per-client `BrowserDetails` field, RCS-group methods, stickers, and `ListContacts(ctx, pageToken)`) are outside every patched hunk. The `fa8b5af` bump added nothing to and retired nothing from the patch; it applied cleanly and only line offsets moved (`longpoll.go` by two lines, `session_handler.go` by five, `pair_google.go` by one). Upstream's changes (`requestUpdatesAfterGap` now fires `NoDataReceived` synchronously and sends its `GET_UPDATES` from its own goroutine, so its four callers no longer spawn one; `AuthData.DestPairedAt` and a stricter newer-phone fallback in `StartGaiaPairing`; `ErrPairingSuperseded` from `FinishGaiaPairing`; `ErrResponseWasAccountChange` from `typedResponse`; `events.ErrAttestationRequired` and tachyon-code matching in `RequestError.Is`; a `BasicErrorResponse` fallback decode in `typedHTTPResponse`; `GetFullSizeImage` returning `*gmproto.Message`; and the removal of `pkg/libgm/gmtest`) are outside every patched hunk. The `doLongPoll` gap catch-up that calls it is not new and is not gated on `!background`: `RunBackground` passes `loggedIn=true`, so a reconnect more than `longPollGapCatchUp` (1 min) after the stream dropped would send `GET_UPDATES` inside a batch. Background mode's 2 s first retry and give-up on the second failure make that gap unlikely within one batch, but it is unguarded; audit it if that retry policy changes. The `203ca86` bump **retired** part of the patch and ported one hunk by hand. Upstream `9ebaced` deleted `DoGaiaPairing`, the only place the `DisablePostPairConnect` check lived, so that field (`client.go`) and its check (`pair_google.go`) are gone. The push-mode opt-out now lives in Agent GM: `internal/gm.StartGooglePairing` drives `StartGaiaPairing`/`FinishGaiaPairing` itself and skips its post-pair `Reconnect` when `SetPushPairingMode` was called. Upstream `ce5b0a3` turned `SessionHandler.sessionID` into an `atomic.Pointer[string]`, so `RunBackground`'s "initialize if empty" hunk no longer compiled. It was ported by intent to `if c.CurrentSessionID() == "" { c.sessionHandler.ResetSessionID() }`, and the `uuid` import was dropped. Every other hunk applied with offsets only. Upstream's other changes (serialised `getUpdates` behind a `ChanMutex`, with `cancelAllResponseWaiters` now cancelling its waiters; `longPollingConn` cleared by `CompareAndSwap`; `DownloadMedia` returning a size; BotGuard tokens on `StartGaiaPairing`; `PairSuccessful.QRData` removed; no response-body dump in the success log) are outside every remaining hunk. `RunBackground` still never calls `SetActiveSession`/`getUpdates` itself. The gap catch-up inside a background `doLongPoll` now goes through `getUpdates(ctx, false)`, which keeps the existing session ID. The `9c9295b` bump added nothing to and retired nothing from the patch; it applied cleanly and only line offsets moved (`client.go` by 62 to 65 lines, from upstream's new cookie code above `NewClient`). Upstream's changes (`UpdateCookiesFromResponse` now returns a `CookieUpdate`, deletes expired cookies, and refuses to persist changes from a redirected response or one that drops one of the exported `RequiredCookies`, keeping them out of `MarshalJSON` through an unexported `lastAcceptedCookies`; a new `events.CookiesUpdated` fired synchronously from the HTTP path for accepted changes; `NewClient` raising `ResponseHeaderTimeout` to at least 30 s; extra fields on the decrypt-failure log in `HandleRPCMsg`, which now raises the HMAC `ListenFatalError` after logging; and a header-capture diagnostic in `DownloadMedia`) are outside every patched hunk. `refreshAuthTokenContext` still reaches cookie handling only through `makeProtobufHTTPRequest*`, which now calls the new `updateCookies`, so a background batch can emit `CookiesUpdated`; Agent GM persists the session on it (`internal/accounts.Account.Apply`).
- Exact source delta: [patches/background-session.patch](patches/background-session.patch).
  Paths are relative to the upstream repository root. The patch includes new
  source/tests, changes to existing files, and the mode difference noted below.

The root `go.mod` uses a local `replace` pointing here. Updating its `require`
version alone does **not** change the compiled library. Builds use the committed
source; the patch is a maintenance artifact and is not applied during builds.

## Why the patch exists

Upstream already has `ConnectBackground()`: open a receive stream, process
pending events, acknowledge them, and return after idle closure. It skips the
normal `postConnect` that claims an active session. The upstream bridge uses
this through its background entry point; its normal lifecycle instead keeps
an active connection for live events and catch-up.

The background API does not coordinate explicit fetch/send requests with
listener readiness and lifetime. Its recovery pinger can also eventually call
`SetActiveSession` or reconnect. Our extension coordinates temporary sessions
for existing RPCs and prevents that recovery behavior in background mode.

No new protocol commands, protobuf definitions, encryption, or shared Google
API key changes were introduced. Passive requests are a locally maintained
extension tested in practice, not a Google guarantee or a complete upstream
background request API.

## Changes and invariants to preserve

| File / symbol | Change and reason |
| --- | --- |
| `pkg/libgm/background_session.go`: `RunBackground` | New context/callback entry point. Checks login; initializes the private RPC session ID if empty (via `CurrentSessionID()`/`ResetSessionID()` since `203ca86`, when the field became atomic) without `SetActiveSession` / `GET_UPDATES`; opens the listener and waits for readiness; runs the callback; waits for drain; sends final acknowledgments. Requests must not race listener startup or outlive their response stream. Since `b0d61b4`, upstream's own `doLongPoll` already takes a `ctx context.Context`, so `RunBackground` calls `c.doLongPoll(ctx, true, true, ...)` directly; the patch no longer needs its own `doLongPollContext` wrapper (below). |
| Same file: `waitBackgroundRetry` | Context-aware retry delay so cancellation interrupts waits. |
| `pkg/libgm/client.go`: `backgroundBusy` | Atomic flag postpones idle closure while the callback runs. It is not a concurrency lock; callers serialize sessions. |
| Same file: `refreshAuthTokenContext`, `RegisterPush` | Adds context-aware token-refresh HTTP, keeps the original wrapper, and passes the registration context through. Upstream has never had a context-aware `refreshAuthToken`; re-added on every bump so far, including `b0d61b4` and `d7b1aaf`. Upstream's `d7b1aaf` nil-receiver guards (`ErrClientIsNil`, `getSessionHandler()`) sit in other functions of this file and do not touch these hunks; `RunBackground` still reaches `c.sessionHandler` directly, after a `checkLoggedIn` that now fails a nil receiver first. |
| `pkg/libgm/longpoll.go`: `doLongPoll` | As of `b0d61b4`, upstream's own `doLongPoll(ctx context.Context, loggedIn, background bool, onFirstConnect func()) bool` already threads a caller-supplied context down (added by upstream commit `e00c40312938...`), which is the same intent as this patch's former `doLongPollContext` split — retired rather than reapplied. What the patch still adds on top: an `ctx.Err()` early-return and `refreshAuthTokenContext(ctx, nil)` (instead of the unauthenticated `refreshAuthToken(nil)`) at the top of the retry loop, and swapping its three `time.Sleep(...)` retry delays for `waitBackgroundRetry(ctx, ...)` so a canceled context interrupts them. Since `fd59202` (upstream `9df4e49`) the delays come from upstream's `retryIn` helper (first failure 2 s; background gives up on the second); the patch wraps whatever delay it returns and leaves the bookkeeping alone. |
| Same file: recovery pinger | Starts only when `loggedIn && !background`, preventing background recovery from claiming active status. Upstream's `dittoPinger` gained its own `ctx`/`reconnectCtx` fields in `b0d61b4` (upstream commit `e00c40312938...`, replacing its prior `context.TODO()` uses in `Ping`/`recoveryLoop`) — those are upstream's own now, not part of this patch. Audit any new upstream recovery path on each bump. |
| Same file: `readLongPoll` | Postpones idle close by one second while busy (`Reset(time.Second)` on the shared `closeIn` timer, re-checked in a loop), and closes the specific response body (`rc.Close()`) rather than the global connection (`closeLongPolling()`). Tracks intentional idle closure in an `idleClosed atomic.Bool` and treats it as a clean/expected read stop (`errors.Is(..., io.EOF) \|\| c.disconnecting \|\| idleClosed.Load()`) and a successful return (`receivedEvents \|\| idleClosed.Load()`) even with no events. Since `b0d61b4` upstream's own `readLongPoll` additionally takes a `cancel context.CancelFunc` and runs a second, *foreground*-only idle-read timeout (`1 * time.Minute`, canceling `ctx` — a case this patch does not touch) alongside the background timer this patch modifies; both timers now share one `closeIn *time.Timer` variable and are stopped via one `defer closeIn.Stop()` once assigned. In `d7b1aaf` upstream (commit `e6cc299`) added `lastRead`/`lastReadStart` timestamps around `reader.Read` and on the *foreground* timeout log, inside this same function, so the hunk no longer applied textually and was merged by hand: the background branch, the `idleClosed` bookkeeping and the return value are the patch's; the two timestamps are upstream's and are kept. |
| ~~`pkg/libgm/client.go`, `pair_google.go`: `DisablePostPairConnect`~~ | **Retired at `203ca86`.** It was an optional flag checked in `DoGaiaPairing` after `PairSuccessful`, before the asynchronous reconnect, so that push-mode pairing would not immediately become active. Upstream `9ebaced` deleted `DoGaiaPairing`. Agent GM's `internal/gm.StartGooglePairing` now calls `StartGaiaPairing`/`FinishGaiaPairing` directly, emits the success event, and reconnects only when not in push mode (`LibGM.pushPairing`, set by `SetPushPairingMode`). The invariant (push-mode pairing must not claim an active session) is unchanged, but it is now Agent GM code rather than patch code. |
| `pkg/libgm/session_handler.go`: `sendAckRequestContext` | Adds an error-returning helper and keeps the original void wrapper. `RunBackground` reports ACK errors; existing ACK requeue behavior is retained. See the cancellation gap below. Upstream's only change to `session_handler.go` through `d7b1aaf` is nil guards on `ResetSessionID` and `buildMessage`, which do not overlap this hunk. In `caaeaa7` upstream (commit `c1b622f`) added a nil-receiver guard (`if s == nil { return }`) as the first statement of the *original* `sendAckRequest()`, to let the new `GaiaLoggedOut` handling in `event_handler.go` call it unconditionally; that upstream hunk no longer applied textually, since this patch had already turned `sendAckRequest()` into a one-line wrapper around `sendAckRequestContext`. Merged by hand: the guard now opens `sendAckRequestContext` (the real body both the wrapper and any future direct caller reach) rather than the wrapper, returning `nil` instead of bare `return`. |
| `pkg/libgm/background_session_test.go` | Direct library cancellation/no-active-request regression test, described below. |

There is also a packaging-only mode difference: `pkg/libgm/gmproto/build.sh`
is `100644` locally versus `100755` upstream, with identical contents. The
patch records the existing mode for exact reconstruction; background mode
does not require this difference. Review the mode explicitly on future imports.

`RunBackground` does **not** lock concurrent callers. Agent GM's
`internal/gm/push.go` uses a per-account gate around protocol access and session
persistence. Its `WithSession` context marker lets sequential nested RPCs share
one batch. Do not overlap batches with each other or with `Connect` /
`Disconnect`; do not retain the callback context or launch concurrent requests
through it. Agent GM currently bounds an outer batch to two minutes.

## Known limitations

- `sendAckRequestContext(ctx)` accepts a context but still calls
  `makeProtobufHTTPRequest`, not `makeProtobufHTTPRequestContext`. Final ACK
  HTTP does **not** honor that cancellation context. Errors are exposed, but
  fully cancellable ACKs are not implemented. The patch records the shipped
  code, including this gap; do not remove this note without fixing/testing it.
- The callback must honor cancellation. A deadline cannot forcibly interrupt
  arbitrary callback code or upstream operations that ignore their context.
- The direct library test covers one mocked cancellation path. It does not
  establish every recovery/error branch, successful idle drain, busy-listener
  timing, token-refresh cancellation, or ACK failure/cancellation. Add focused
  regression coverage when changing those paths.
- Receiving queued events is not exhaustive history synchronization. Agent GM
  owns explicit fetches and timestamp cutoffs.
- Sound and vibration require observation on the phone; HTTP success and unit
  tests cannot establish notification behavior.

## Code outside this patch

`internal/gm/push.go` owns registration/lifecycle, durable pending-wake counters,
retry, serialization, session persistence, and batching. `webpush*.go` in that
directory handles decryption. Server wiring lives in `cmd/agent-gm`.

The one-minute scoped read freshness, destination refresh before sends, and
fifteen-minute catch-up are Agent GM policy in `internal/core/refresh.go`,
`reconcile.go`, API handlers, and account workers. They are not libgm changes.

## Reconstruct and verify the current patch

Run from the Agent GM root with a clean upstream checkout containing the base
commit. These commands create a scratch tree and leave the committed source
and upstream checkout untouched. Never apply the patch to an already patched
tree.

```bash
patch_record="$PWD/third_party/mautrix-gmessages/patches/background-session.patch"
upstream_checkout=/path/to/mautrix-gmessages
patch_verify_dir=$(mktemp -d -t agent-gm-patch-verify-XXXXXX)
git -C "$upstream_checkout" archive 9c9295b99c3d9335878292286f6d8a11db81f003 \
  pkg/libgm go.mod go.sum LICENSE LICENSE.exceptions | tar -x -C "$patch_verify_dir"
git -C "$patch_verify_dir" apply --check "$patch_record"
git -C "$patch_verify_dir" apply "$patch_record"
git diff --no-index --exit-code \
  "$patch_verify_dir/pkg/libgm" third_party/mautrix-gmessages/pkg/libgm
for upstream_file in go.mod go.sum LICENSE LICENSE.exceptions; do
  cmp "$patch_verify_dir/$upstream_file" "third_party/mautrix-gmessages/$upstream_file"
done
```

The source diff must be empty, including executable-bit differences. Remove
only that specific scratch directory after verification is complete.

## Updating to a newer upstream pin

1. Use a clean work branch and preserve unrelated user changes. Record old/new
   full commits. First reconstruct the old tree using the procedure above; a
   mismatch means there are undocumented changes to capture before proceeding.
2. Review upstream changes in `pkg/libgm` and `pkg/connector`, especially
   `ConnectBackground`, `postConnect`, recovery `GET_UPDATES`, listener lifecycle,
   RPC IDs, ACKs, pairing, and `ConfigVersion`. Check whether upstream now
   implements any patch behavior. Review new imports, API and enum changes.
3. Export the new commit's same source/module/license paths into another scratch
   directory with `git archive`. Try `git apply --check` there. If it fails,
   port the changes by intent using the table above. Do not force application,
   discard rejects, or omit failed hunks. A clean apply is not behavioral proof.
4. Replace the imported source with the reviewed scratch tree, removing files
   that upstream removed. Preserve this document and `patches/`. Retain both
   licenses and review module changes. Use Devbox for Go tooling. Keep the
   local `replace` until upstream actually provides the required behavior.
5. Update the root Go requirement/sums, `internal/gm/pin.go` (short/full hashes),
   spec section 3.6, `docs/upstream-pin.md`, and this document's base. Follow
   [the pin policy](../../docs/operations.md#the-libgm-pin-policy). Existing pin
   checks compare recorded hashes, not the imported source contents.
6. Regenerate `patches/background-session.patch` from pristine new upstream
   `pkg/libgm` to the patched tree, including new source/tests and mode changes.
   Use `git diff --no-index --src-prefix=a/ --dst-prefix=b/`; normalize directory
   prefixes to `a/pkg/libgm` and `b/pkg/libgm` while preserving hunk counts and
   `/dev/null` headers. Include no machine-specific paths or credentials.
   Reconstruct from the new base plus patch and require an exact match.
7. Run the automated and live gates below. Record API/config/enum changes and
   evidence in `docs/upstream-pin.md`. Add a changeset for an actual pin/code
   change, then use the normal reviewed release and digest-pinned deployment
   workflow with a compatible data backup.

The pairing opt-out moved into Agent GM at `203ca86`, when upstream removed
`DoGaiaPairing`: `internal/gm.StartGooglePairing` calls the exported
`StartGaiaPairing` / `FinishGaiaPairing` directly, feeds
`events.PairSuccessful{PhoneID}` through its own handler (preserving the
success-event/phone-ID handling), and only then reconnects, and only outside
push mode.

## Automated tests and their scope

Paths below are relative to the Agent GM root unless marked nested.

| Test | Evidence |
| --- | --- |
| Nested `pkg/libgm/background_session_test.go`: `TestPassiveCancellationNeverClaimsActiveSession` | Mock transport permits only one `ReceiveMessages` request. A 100 ms deadline terminates the batch and an RPC session ID exists without claiming active status. Run under `-race`. |
| `internal/gm/push_test.go`: `TestPassiveBatchReusesOneSession` | Three sequential nested calls reuse one mocked batch; verifies adapter coordination, not Google transport. |
| Same file: `TestSessionSaveHoldsPassiveGateUntilDiskWriteCompletes` | Persistence retains the gate, propagates failure, and releases the gate afterward. |
| Same file: `TestPushAcknowledgementRequiresDurableWake` | Wrong/stopped endpoints fail; unsaved wakes fail; saved wake counters persist and wakeups coalesce. This is HTTP push acknowledgment, not Google's message ACK RPC. |
| Same file: `TestPushWorkerRetriesOnlyPendingWork` | Retries a mocked failed batch until delivery, then stops fetching without another wake. |
| Same file: `TestLegacyPushKnownAnswer` | Legacy `aesgcm` known-answer decryption, corruption and malformed-header rejection. |
| `internal/gm/webpush_test.go`: `TestDecryptWebPushRFC8291` | RFC `aes128gcm` known-answer decryption, corruption/truncation and wrong-secret rejection. |
| `cmd/agent-gm/push_probe_test.go`: `TestPushReceiverAuthenticatesBeforeWake` | Diagnostic receiver rejects invalid pushes before waking; valid wakes coalesce. |
| `cmd/agent-gm/background_test.go`: `TestBackgroundDiagnosticRejectsUnsafeAccountBeforeOpeningSession` | Invalid diagnostic account arguments fail before opening a session. |
| `internal/core/refresh_test.go`: `TestFreshReadsCoalesceAndDiscoverPhoneRename` | Concurrent stale reads share a refresh; names update; stale data refetches; freshness survives coordinator recreation. |
| Same file: `TestThreadRefreshFailureKeepsCheckpointAndRetriesWithoutDuplicates` | Failed pagination does not advance the scoped checkpoint; retry honors timestamp boundary and deduplicates. |
| Same file: `TestSendAlwaysRefreshesDestinationAndDoesNotSendOnRefreshFailure` | Each send refreshes metadata; failed refresh prevents sending; idempotent retries do not send twice. |
| Same file: `TestSlowRefreshKeepsStartCutoffAndCachesFromCompletion` | Fetch-start cutoff and completion-based TTL stay distinct during slow batches. |
| Same file: `TestFreshnessPreservesExplicitEpochBackfill` | Explicit full backfills are not restricted by recent freshness. |
| `internal/api/refresh_test.go`: `TestReadRoutesRefreshGoogleDataBeforeAnswering` | Read routes fetch fake-backend changes before answering and report required-refresh failure. |

Run through Devbox from the root:

```bash
# Quick direct library regression test (separate Go module).
devbox run -- env CGO_ENABLED=1 go -C third_party/mautrix-gmessages \
  test ./pkg/libgm -race -count=1

# Required gates for an actual upstream update.
devbox run pin-consistency
devbox run fixture-validation
devbox run check
devbox run conformance
```

`devbox run check` explicitly includes the nested libgm race test, alongside
root tests, lint, vet, and repository checks. Root `go test ./...` alone does
not traverse the nested module. `fixture-validation` checks assumptions against
pristine pinned upstream, not the patched tree. Neither it nor `pin-consistency`
replaces the reconstruction check above.

## The race suppressions are part of the bump

`scripts/race-suppressions.txt` names the upstream symbols whose unsynchronised
field access the live gate ignores (spec §13.3). They describe *this* pinned
revision, so every bump re-audits them:

- if upstream added locking, delete the matching entry rather than leaving it
  to mask something new — `internal/lint` fails on an empty file, which is the
  signal to drop the `GORACE` flag from `test-live` entirely;
- if a bump introduces a new upstream race, add the **access site** and keep
  `race_top:`; never add a caller frame and never switch an entry to `race:`,
  either of which silently stops the gate from catching Agent GM's own races;
- before trusting a green live run after a bump, inject a deliberate race into
  Agent GM code on the livegate path and confirm the run goes red. A tight
  write loop plus an unconditional read works; a read inside a disabled
  `zerolog` call does not, because the compiler can sink the load into a
  branch that never executes.

## Live gate for a pin or connection change

Use an authorized test phone and a disposable copy of paired data. Stop other
processes using that pairing first: a copied database is not a new Google
pairing. Never commit phone numbers, message bodies, cookies, pairing data,
push capabilities, or tokens.

1. Exercise pairing/startup in push mode. Verify no automatic active reconnect
   and that the encrypted push subscription persists across restart.
2. Send from the test phone to the paired phone while idle. Confirm push receipt,
   completed background fetch, and exactly one stored message **before** a read
   that could refresh it. Ask the owner to verify physical sound/vibration.
3. Send from Agent GM to the test phone; confirm receipt and reply ingestion,
   destination refresh, and return to idle. Include media when the change affects
   media/session lifetime; do not claim media coverage from a text-only test.
4. Send directly from the paired phone. Inspect store/logs first to establish
   whether a push arrived. If absent, verify recovery through a stale conversation
   list and separately through a direct thread read. Deliberate stale-data
   injection belongs only in the disposable database.
5. Exercise stale/warm conversation, message, and contact reads. Observe a real
   fifteen-minute catch-up without a triggering read; confirm queued pushes are
   serviced afterward without duplicate messages.
6. Exercise error/deadline handling and pending-wake restart recovery, inspecting
   race reports from an instrumented build. Successful sends do not prove these
   failure paths; record untested cases explicitly.
7. After deployment, verify image/revision/health, repeat authorized public-URL
   send/receive checks, revoke test credentials, and remove temporary servers/data.
   Retain the rollback backup.

Historical evidence: v1.2.0 included owner-confirmed vibration with push delivery.
The v1.3.0 rollout on 2026-09-09/10 exercised a race-instrumented isolated server,
stale/warm reads, stale destination metadata, text send/receive, a user-originated
no-push text recovered through both read paths, and a real scheduled catch-up.
Production public-URL text send/receive then passed, including exactly-once
storage of a reply ingested through push before any read. The `be48a58` → `b0d61b4` pin bump passed the spec
§13.3 suite against the real paired account on 2026-09-10 — list, a real text
with its echo and `sending`/`sent` delivery states, the inbound reply, and
session reload without re-pairing — run with `-race` and the suppression list
above. That suite connects actively, so it did not cover this list's push-mode
steps, a fresh pairing, media or group creation; see
[`docs/upstream-pin.md`](../../docs/upstream-pin.md). The `b0d61b4` →
`d7b1aaf` bump passed the same suite on 2026-09-14, plus a media leg: every
attachment in the approved conversation downloaded byte-identical to the
`b0d61b4` checkout, and a real media send round-tripped; see
[`docs/upstream-pin.md`](../../docs/upstream-pin.md) for what it did not
cover. These are historical observations; repeat relevant gates for every new
upstream pin.

**No live gate has been recorded for the `186284e` → `c1697e9` pin bump
(nor the earlier `caaeaa7` → `186284e` or `d7b1aaf` → `caaeaa7` ones).**
The automated evidence (build, vet, the direct `pkg/libgm` race suite, and
`fixture-validation` against a fresh `c1697e9` clone) is recorded in
[`docs/upstream-pin.md`](../../docs/upstream-pin.md); §3.6(d)'s
pair/list/send-one-text/receive-a-reply gate against a real paired account is
run by the maintainer, by hand, and is owed. One change the automated suites
do not exercise: `FinishGaiaPairing`'s returned phone ID
(`"<sourceID>/<destRegDevice int>"`) now prefers a new
`DestRegDevice.UnknownTS` field over the old `UnknownInt` whenever Google
populates it (upstream `cmp.Or(ps.DestRegDevice.UnknownTS,
ps.DestRegDevice.UnknownInt)`), so a *new* pairing may store a
differently-shaped `phone_id` than one performed before the bump. That column
is opaque and not an account key (accounts are keyed on
`AuthData.Mobile.SourceID`, spec §3.2 D28), so this is informational; a
fresh pairing at the gate shows which value Google now sends.
