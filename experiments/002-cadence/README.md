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

## Observations

The [protocol commit](https://github.com/brunchybit/swarm-on-the-wire/commit/1ad4a56) preceded implementation and data collection. The [published source ID](published/revision) pins the runner, schedule and analysis. The first collection completed all 864 searches with correct answers and no exclusions or retries.

| Send opportunity | FIFO scans | Latest-only scans | Mean saved per search |
| --- | ---: | ---: | ---: |
| Every round | 292,224 | 292,224 | 0.0 |
| Every third round | 362,112 | 309,504 | 730.7 |

Subtract the two policy totals within each row and divide by 72. The difference between those savings is **730.7 values per search** with a paired 95% bootstrap interval of **616.0 to 840.0**. The lower endpoint exceeds the 64-value threshold. All 24 seed totals tied at interval 1 and all favored latest-only at interval 3.

[See the six intervals and every linked observation](published/evidence.md). The largest observed gap was at interval 5, where latest-only saved 784 values per search. At interval 20 it saved 112, with 10 ties. These comparisons are exploratory. Both policies scanned fewer values on average at interval 1 than at interval 5. A larger gap between policies does not imply a better send schedule.

The data are consistent with a limited window for queue replacement to help. When the coordinator can send every improvement, there is no backlog to replace. When send opportunities are scarce, a replacement can sit unsent until the search ends. We did not isolate that latter mechanism. This study compares application queues under an imposed round schedule on one host. It does not test UDP or model inference.

## Verification

From a full checkout at the repository root, use Go 1.22 or newer and the [experiment tools](../README.md).

```sh
make -C experiments verify STUDY=002-cadence
make -s -C experiments report STUDY=002-cadence | diff -u experiments/002-cadence/published/evidence.md -
make -C experiments rerun STUDY=002-cadence
```

The first two commands check the archive and regenerate the report. The last runs fresh searches under experiments/runs/ using the recorded revision. Expect correct answers and complete coverage. Compare the paired effect, uncertainty and decision against the protocol. Scheduling can change the results.
