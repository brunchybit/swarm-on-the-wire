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
