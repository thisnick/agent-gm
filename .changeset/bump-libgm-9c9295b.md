---
"@agent-gm/cli": patch
---

Bump the pinned mautrix-gmessages (libgm) dependency from 203ca86 to 9c9295b. When a Google response rotates a cookie, libgm now emits a cookies-updated event, and Agent GM saves the session at once instead of waiting for the 5-minute timer. libgm also deletes cookies that a response expires, and no longer saves cookie changes from a redirected response or from one that drops a required sign-in cookie. Requests now wait up to 30 seconds for response headers instead of 10. Decryption-failure logs carry more detail. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.
