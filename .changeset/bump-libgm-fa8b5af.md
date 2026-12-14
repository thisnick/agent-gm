---
"@agent-gm/cli": patch
---

Bump the pinned mautrix-gmessages (libgm) dependency from fd59202 to fa8b5af, carrying the maintained background-session patch forward unchanged (it applied cleanly). `GetFullSizeImage` now returns the phone's message; Agent GM still ignores the result. New pairings record when they were made (`dest_paired_at` in the saved session), and a re-pair only falls back to a newer phone registered after that time. Sessions saved before the bump keep the previous behaviour. Upstream now reports superseded pairing attempts, account-change replies and Google's pairing error 49 as distinct errors. Agent GM does not map them yet, and error 49 is still classified as `google_permission_denied`. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
