# 002 · Does a queue need to build up before replacing updates helps?

## Question

In [001](../001-broadcasts/README.md) we deliberately limited broadcasts to once every three rounds. Latest-only HTTP/2 scanned fewer values than FIFO. Would the advantage survive if the sender could keep up? This prospective follow-up uses new seeds. The choice of comparison was informed by 001.

## Prediction and decision rule

The coordinator generates at most one improvement per round. With a send opportunity every round there should be no unsent queue to replace. With an opportunity every third round, multiple improvements can compete for the next send.

The primary outcome is the **additional number of values saved per search** by latest-only at interval 3 compared with interval 1. For each seed, average FIFO scans minus latest-only scans over the three repeats at each interval. Subtract the interval 1 difference from the interval 3 difference. Average those paired differences over seeds.

We predict an increase larger than 64 values, one full block across the swarm per search. This is a practical threshold for this workload. Report a two-sided 95% percentile bootstrap interval using 10,000 draws of 24 whole seed differences with replacement, Go math/rand seed 2002, sorted indices 249 and 9749. A lower endpoint above 64 supports the prediction. An upper endpoint at or below 64 counts against it. Otherwise call it inconclusive. Use unrounded endpoints. The interval describes variation across these synthetic inputs, conditional on this setup.

## Fixed design

- Four workers, 48 blocks of 64 integers each, no zero. Removing early termination keeps the focus on pruning. The exhaustive minimum is the correctness check.
- FIFO is the reference at each interval. Both policies receive reliable results through the same coordinator and use HTTP/2 over TLS on loopback for observations. Keep the 1 ms inter-round delay. No artificial loss.
- Offer sends after round 1 and every k rounds thereafter while work remains. Cross k = 1, 2, 3, 5, 10, 20 with FIFO and latest-only. Interval 1 is the negative control for queue replacement. Delivery can still vary across runs.
- Seeds 1001–1024 inclusive, three repetitions, 12 conditions per seed, 864 searches. Use seeds in ascending order within each repetition. Shuffle the twelve conditions per seed with a single Go math/rand stream seeded with 2002 plus the repetition number (1–3). Use a fixed budget of 24 independent input seeds with repeated scheduling observations. No interim stopping based on effect size.
- Preserve partial output and stop on errors, missing or duplicate cells, wrong answers, inconsistent counters or replacements at interval 1. Investigate and document any retry. No exclusions or imputation. Use separate seeds for development tests.

## Evidence plan

Report all six intervals with mean scans per policy, paired savings, replacements and counts of seed wins, ties and losses. Link each scan count to its raw row. Treat intervals outside the primary contrast as descriptive. Archive commands, revision, runtime and checksums. Repeat from a fresh checkout and keep results separate. This design cannot establish throughput, transport superiority or reasoning quality.
