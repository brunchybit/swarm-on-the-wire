# 003 · Does faster observation delivery change the search?

## Question and design

Can UDP reduce the time it takes a worker to receive an update when both sender policies discard obsolete unsent observations? Will that change the work performed? Study 002 found that the frequency of send opportunities matters. Hold the policy fixed at latest-only and cross six intervals (1, 2, 3, 5, 10, 20 rounds starting after round one) with three loopback implementations.

- Persistent HTTP/2 over TLS is the reference. Four response streams share a client and server.
- Plain TCP uses a persistent connection per worker. It supplies a second reference without TLS or HTTP framing.
- UDP uses one sender and one receiving socket per worker. Inject no drops, jitter or delay into any network path.

Retain the four-worker nonzero search, 1 ms pause, fixed bounds and synchronized rounds from 002. Use the same 96-byte padded JSON line format for all three. Workers report results in process. The policy and encoding are fixed. Search feedback can change the number and contents of updates. TLS, multiplexing, system calls, buffering and the Go scheduler remain parts of the comparison.

## Predictions and decision rule

The primary comparison is UDP versus HTTP/2 at interval 3, the original constrained schedule. For each search take the nearest-rank median of all delivered recipient updates. Within each seed average the three medians per transport. Subtract UDP from HTTP/2 and average the 20 paired differences. Predict a reduction greater than **10 microseconds**, one percent of the configured round pause. This threshold is a design choice.

Bootstrap whole paired seeds with replacement using Go math/rand seed 3003, 10,000 samples of size 20. Use sorted indices 249 and 9749 for a 95% percentile interval. Support the prediction if its lower endpoint exceeds 10 microseconds. Count it against if the upper endpoint is at most 10. Otherwise report inconclusive. Compare before rounding. Incomplete delivery makes the primary conclusion inconclusive because missing slow messages could bias the comparison.

We also expect little change in scans. Report the matched HTTP/2 minus UDP scan difference at interval 3 with the same paired bootstrap as a secondary estimate. A band of ±64 values represents one block. All other comparisons, including raw TCP and tails, are descriptive. No ranking or timing target is a test assertion.

## Measurement boundaries

- Use the same process monotonic clock from immediately before encoding each recipient’s send until JSON decode at the receiver, before worker polling. Exclude setup. Retain every latency sample and distinguish decoded updates from those read and applied before search completion. Allow up to 100 ms after search for outstanding messages. Report missing deliveries and never impute a latency.
- Report pooled nearest-rank p50, p95 and p99 by condition separately from the primary mean of per-search medians. Show decision age after first update, scanned and wasted values, wall time, process user plus system CPU during search, and generated, sent, decoded, read and applied counts.
- Count application payload bytes and sender socket bytes during delivery, including HTTP/2 and TLS writes after setup. This excludes IP and transport headers, acknowledgments and reverse traffic. These measurements cannot establish total network costs.
- This is a single-host application comparison. It cannot isolate protocol costs, assess loss resilience or establish a benefit for AI inference.

## Collection and evidence

Use seeds 3001–3020 inclusive, three repeats, 18 conditions per seed, 1,080 searches. Iterate seeds in order. For each seed shuffle the interval-major list (HTTP/2, TCP, UDP) with a Go math/rand stream seeded once per repetition with 3003 plus repetition number (1–3). Use different inputs for development. No interim stopping for performance. Preserve partial files and stop on implementation errors, wrong answers, empty latency samples or invalid counters. Reject duplicate or missing conditions. Document retries and exclusions. Retain raw observations, environment, checksums, source revision and a report linking every search. Repeat in a separate checkout, preserving the result independently.

## Results

[Protocol commit](https://github.com/brunchybit/swarm-on-the-wire/commit/dfaa5f3) · [Source revision](published/revision) · [Every observation](published/evidence.md) · [Check the arithmetic](published/README.md)

All 1,080 searches in the original collection completed with correct answers. All sent messages were decoded. No exclusions or retries. At the primary interval, UDP reduced the paired per-search median by **46.60 µs** (95% bootstrap interval 39.25 to 53.88). The entire interval cleared the 10 µs threshold.

**Did the search benefit?** All 60 matched HTTP/2 and UDP searches at interval 3 scanned identical numbers of values. The paired mean difference and both bootstrap endpoints were zero. This reflects those observed pairs only. Each transport sent 1,680 observations and workers consumed 1,452 before finishing. The remaining 228 were decoded but never read by a worker.

| Interval 3 | Pooled p50 | Pooled p99 | Mean age at decision | Mean search time | Mean process CPU |
| --- | ---: | ---: | ---: | ---: | ---: |
| HTTP/2 over TLS | 104.67 µs | 293.75 µs | 2.286 ms | 23.170 ms | 2.660 ms |
| TCP | 49.58 µs | 164.50 µs | 2.339 ms | 23.561 ms | 1.884 ms |
| UDP | 63.00 µs | 235.58 µs | 2.409 ms | 24.050 ms | 2.538 ms |

TCP had the lowest pooled median. UDP delivered faster than HTTP/2 on the primary comparison but had a longer descriptive mean search time. Workers only read updates at round boundaries. An earlier arrival can leave a decision unchanged if both updates are available by the same poll. We did not measure the cause of the wall-time ordering.

HTTP/2 dispatches through a handler goroutine and shares an encrypted connection. TCP writes directly to separate sockets. UDP sends synchronously from a shared socket. Clocks include application encoding, dispatch, buffering, scheduling and decoding. Setup is excluded. CPU covers the whole Go process around the search, including worker setup and any concurrent runtime work. Repetition on one host cannot establish how these results transfer to other hosts or workloads.

## Reproduce

Use a full Git checkout with Linux or macOS for process CPU accounting. From the root, check the archived inputs and regenerate the report, then collect a separate run.

```sh
make -C experiments verify STUDY=003-transport
make -s -C experiments report STUDY=003-transport | diff -u experiments/003-transport/published/evidence.md -
make -C experiments rerun STUDY=003-transport
```

The saved report must regenerate exactly. Fresh runs can differ in timing, decision and scan counts. Inspect their primary interval and delivery completeness before interpreting the result. See the [experiment guide](../README.md) for prerequisites.

The [fresh-clone repeat](replication/README.md) observed a 55.04 µs reduction and the same zero scan difference. The two collections use the same 20 seeds and remain separate.
