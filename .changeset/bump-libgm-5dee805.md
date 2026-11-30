---
"@agent-gm/cli": patch
---

Bump the pinned mautrix-gmessages (libgm) dependency from ed5dc19 to 5dee805, carrying the maintained background-session patch forward unchanged (it applies cleanly). Upstream's `MarkRead` no longer waits for the phone to answer, so a mark-read operation succeeds once Google accepts it. Three permission-denied answers in a row, or twenty data events in a row that fail to decrypt, now raise a fatal listen error, which moves the account to `error`. Post-write transport failures and response timeouts are wrapped in a new `ErrNoServerResponse`. The protobufs gain link previews and mute/mark-unread conversation actions. The nested module moves to newer `go.mau.fi/util` and `maunium.net/go/mautrix` pre-releases. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
