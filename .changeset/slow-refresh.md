---
"@agent-gm/cli": patch
---

Reads no longer wait out a slow refresh: after 3 seconds (10 for a single thread) they answer from stored data with a `stale_data:` warning, and the refresh finishes in the background. The sweep now recovers a missing latest message that is older than its cutoff, and stops re-fetching threads whose latest message cannot be obtained. Refresh logs carry timings and an error code.
