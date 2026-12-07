---
"@agent-gm/cli": patch
---

Bump the pinned mautrix-gmessages (libgm) dependency from 5dee805 to fd59202, carrying the maintained background-session patch forward. One `doLongPoll` hunk was merged by hand because upstream reworked its retry bookkeeping. The first listen failure in a row now retries after 2 seconds without reporting a temporary listen error. In background sessions the second failure in a row ends the poll. Re-pairing an account that already has a recorded phone ID now targets that phone, or a newer recently seen one, instead of using `--device-index`. A new pairing may record a phone ID made from the phone's device ID instead of the old numeric form. `ListContacts` now takes a page token; Agent GM passes an empty one and still reads the first page only. Upstream also adds RCS-group membership methods, stickers, and a per-client `BrowserDetails` field. Agent GM uses none of them, and its "Agent GM" device name still reaches the phone. ConfigVersion is unchanged. The live gate of spec §3.6(d) has not yet been run.

Also fixes `/mcp` refusing every bearer token in tests once the wall clock passed the fixture authorization's 90-day deadline. The MCP SDK checks `TokenInfo.Expiration` against `time.Now()`, so Agent GM now gives it the remaining lifetime measured on the injected clock. Under the real clock this is unchanged.
