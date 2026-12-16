# 004 · When does an earlier update change a decision?

## 1. Question and controls

At a fixed transport and send schedule, does delaying access to a decoded observation increase work more when workers poll frequently?

In [003](../003-transport/README.md) delivery times differed while the primary scan counts tied. All 5,040 original interval-3 deliveries decoded in less than the 1 ms pause. That timer stopped before the worker polled. We now manipulate **post-decode availability**, leaving transport unchanged.

Four workers, persistent plaintext TCP loopback connections, 96-byte updates, one send opportunity after every nonterminal round, no injected packet loss. Use the 003 nonzero minimum search. Each worker polls once per active round, skips eligible blocks and scans at most one. The coordinator collects local minima reliably. Workers can prune using only their local result and applied observations.

| Block bounds | Requested pause after sends | Additional hold after decode |
| --- | --- | --- |
| Original | 1 ms | 0 or 2 ms |
| Original | 4 ms | 0 or 2 ms |
| All zero | 1 ms | 0 or 2 ms |

The zero-hold path makes decoded messages available immediately. The 2 ms path schedules release with a timer. Actual release and poll times are measured. The long pause gives delayed observations a chance to arrive before use. In the negative control, keep the values and messages but set all bounds to zero. No positive minimum can rule out a block, so every search must scan all 12,288 values. This is a mechanism test with real clocks. It does not simulate packet loss or estimate the benefit of choosing UDP.

## 2. Prediction and analysis

Within a seed and pause, subtract mean values scanned with immediate access from the mean with a 2 ms hold. The primary effect is the short-pause difference minus the long-pause difference, using original bounds. Predict more than **64 extra values per search**, one full block, as the practical threshold. Average over seeds. Use 10,000 paired bootstrap samples of 20 whole seed effects with replacement using Go math/rand seed 4004. Take sorted indices 249 and 9749 for the 95% interval. A lower endpoint above 64 supports the prediction, an upper endpoint at or below 64 counts against it, otherwise call it inconclusive. Decide before rounding.

Check the intervention using the first active worker poll after each addressed send, excluding sends to finished workers. A miss means inbox insertion after that poll. For original bounds, require the pooled miss rate with the short pause and 2 ms hold to exceed both the short immediate and long delayed rates by at least 50 percentage points. Otherwise report an inconclusive timing contrast regardless of the primary estimate. This threshold is a design choice.

Use 20 fresh seeds 4001–4020 in order and three repetitions. Shuffle the six cells per seed in table order with immediate access first, using one random stream per repetition seeded 4004 plus repetition number 1–3. Fixed budget of 360 complete searches. Development uses other seeds. Stop on a failed exhaustive answer check, inconsistent or incomplete traces, missing cells or negative control failure. Keep partial data, explain any retries and exclude nothing. No early stopping on effect size.

## 3. Evidence plan

Record creation, send, decode, insertion and application times by worker and version on one monotonic clock. Record each poll and block decision, including the lower bound, worker’s local minimum, applied and global versions and actual action. Zero version means no observation. Use the coordinator snapshot at round start for analysis only. It stays fixed during the step.

A consequential stale decision scans a block the global minimum would have skipped, holding that worker’s local state fixed. Count stale decisions with unchanged actions separately. Distinguish updates still in transit, decoded but waiting, and already available at poll time. Retain the full trace and link each search. A one-step comparison cannot account for changed later discoveries, so use complete paired searches for the primary estimate.

## 4. Verification plan

Archive raw observations, environment, settings, checksums, source ID and the generated report. Reconstruct the decisions and timing comparisons from saved rows. Verify report bytes and repeat from the pinned source in a fresh clone. Keep the repeat separate. Scheduling and scan counts may differ. Reusing the seeds adds no independent inputs.

## 5. Why this could change our approach

[Prior work on incorrect information](https://arxiv.org/abs/1907.06604) distinguishes the age of a message from the consequences of stale state. Here an update from 90 to 42 changes a decision on a block bounded by 75 but leaves a block bounded by 10 eligible. The open question is whether those local changes accumulate into a meaningful reduction in whole searches.

If the effect clears the threshold, investigate how to get consequential updates to workers before they commit to work. If exposure changes but few decisions do, prioritize relevance or a more interdependent workload. If many local actions change without net savings, investigate downstream work. If the exposure check fails, improve timing control before comparing protocols. The workload cannot establish reasoning quality or savings in inference tokens.

## Results and interpretation

[Protocol commit](https://github.com/brunchybit/swarm-on-the-wire/commit/7f48694) · [Examples and field definitions](published/README.md) · [All observations](published/evidence.md)

The first collection completed all 360 searches with correct answers and no retries or exclusions. With the 1 ms pause, holding decoded messages for 2 ms moved all 3,800 eligible updates past the next poll. Immediate delivery missed zero out of 3,837. With the 4 ms pause neither path missed a poll. The number of eligible sends can change when the search takes a different path.

For the original bounds, the short-pause total rose from 252,096 to 274,496 values over 60 searches. The long-pause total stayed at 252,096. The difference between the two effects was **373.3 values per search** (paired 95% bootstrap interval 329.6 to 417.1). Both the timing check and the one-block threshold passed.

Of 9,773 stale choices in the short delayed condition, **363 (3.7%)** would have changed if the worker knew the coordinator’s best. The first sufficient update had already been decoded in every case. These 363 local opportunities amount to 23,232 values. The matched whole searches differed by 22,400 values, or 350 blocks. A different choice can change what workers find and when, so adding up isolated opportunities overstates the net savings here.

In the negative control all 4,524 eligible delayed updates missed the next poll, yet both paths scanned all 12,288 values per search. A late message matters only when it could change the decision. In this implementation each poll drains all available updates under a lock, so available but unread observations are structurally unlikely. The intervention deliberately spans a poll. Its magnitude cannot be extrapolated to the microsecond differences in 003.

The next engineering question is how to recognize and prioritize consequential observations. We have not established a reason to switch transports.

## Verify or repeat

From a full checkout at the repository root, use the [experiment tools](../README.md).

```sh
make -C experiments verify STUDY=004-decisions
make -s -C experiments report STUDY=004-decisions | diff -u experiments/004-decisions/published/evidence.md -
make -C experiments rerun STUDY=004-decisions
```

The archive check recomputes the report using [the decision audit](../../internal/decisions/trace.go) and [paired analysis](report.go). The rerun collects new traces in a separate directory. Check the measured miss rates before comparing the intervals.

The [fresh checkout](replication/README.md) repeated the same design on the same host. Its estimate was 389.3 values per search. Both runs satisfied the decision rule. Treat these as repeated measurements of the same 20 inputs.
