# Second same-host repeat · 22 December 2026

[Report](evidence.md) · [Manifest](manifest.json) · [Protocol](../README.md) · [Primary](../published/evidence.md) · [First repeat](../replication/evidence.md)

This additional local replication followed the original analysis. The operator ran the pinned rerun command in the study guide. The manifest lists the underlying collection recipe. The task set, source revision, model, server and settings matched. The [primary manifest](../published/manifest.json) records Go 1.23.4 and this run records Go 1.27.5. We cannot separate toolchain effects from scheduling variation. These are the same 24 tasks, so we report this collection separately.

All 144 trials finished correctly by deadline. B used 14,400 tokens without sharing, 10,970 with HTTP/2 and 11,166 with UDP. HTTP/2 saved 3,430 tokens (23.8% of B's baseline). UDP saved 3,234 (22.5%). A used 7,056 in every condition. B made 96 requests and generated 576 tokens per condition. All savings came from prompt input.

HTTP/2 delivered 35 usable answers by the poll and UDP delivered 33. All packets eventually arrived. In [bundle 034](raw/034.json) neither live answer made the poll. With the HTTP/2 time budget fixed at 54.958 µs, the UDP probe took 31.542 µs and HTTP/2 took 74.291 µs. This was the only split replay. It produced no model calls.
