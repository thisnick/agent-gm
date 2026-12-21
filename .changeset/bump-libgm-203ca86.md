---
"@agent-gm/cli": patch
---

Bump the pinned mautrix-gmessages (libgm) dependency from fa8b5af to 203ca86. Upstream removed `DoGaiaPairing`, so Agent GM now drives `StartGaiaPairing` and `FinishGaiaPairing` itself. It keeps the same order (emoji, success event, then reconnect) and still skips the reconnect in push mode. That push-mode opt-out moved out of the maintained libgm patch and into Agent GM. Agent GM passes no BotGuard attestation token. If Google demands one, pairing fails as `google_permission_denied`, as it did before the bump. Upstream also serializes `GET_UPDATES` calls, makes the RPC session ID atomic (which removes a data race), returns the decrypted size from `DownloadMedia` (Agent GM ignores it), and no longer logs raw response bodies on successful requests. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
