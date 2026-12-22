# Swarm on the Wire

We measured two kinds of work on one machine. Four search workers counted values scanned. We counted the tokens two local LLM agents used to complete overlapping assignments.

## Does it matter which network protocol a swarm of agents uses to communicate?

**For delivery time, yes. For search work, we saw a tie in our primary comparison.** On one machine, the median delivery time per search was 46.60 µs lower on average with UDP than with HTTP/2 over TLS. With one broadcast opportunity every third round, the workers scanned exactly the same number of values in all 60 matched pairs. The implementations also differed in encryption, buffering and dispatch. [003 results and raw rows](experiments/003-transport/published/evidence.md) · [What the timer included](experiments/003-transport/README.md#measurement-boundaries)

**For two LLM agents, UDP delivered faster but its token advantage did not repeat.** Compared with persistent HTTP/2 over TLS, B used 18.38 fewer tokens per trial with UDP in the [primary run](experiments/008-peer-work/published/evidence.md). The paths tied in the [first repeat](experiments/008-peer-work/replication/evidence.md). B used 4.08 more tokens with UDP in the [second repeat](experiments/008-peer-work/replication-2/README.md). In all 31 live pairs where only one message was used, the other sender had already missed the decision before sending. [Check the timing](experiments/008-peer-work/README.md#why-faster-delivery-did-not-settle-the-transport-question)

## How much work can one agent save another by sharing what it’s learned?

**One LLM agent saved its peer 19.1% of its tokens by sharing a lookup over HTTP/2.** A needed the result anyway. When it arrived before B checked its inbox, the runtime replaced a directory with a short peer record, saving 98 input tokens. Across 48 trials this happened 28 times. B saved 57.17 tokens per trial on average. Two same-host repeats yielded savings of 59.21 and 71.46. Both agents answered correctly throughout scoring. Calls and generated tokens stayed the same. B also copied all four deliberately wrong peer values in [calibration](experiments/008-peer-work/calibration/README.md). [Inspect a handoff](experiments/008-peer-work/published/README.md)

**Sharing the newest known minimum saved 37.3% of the group’s scans without a zero and 57.5% with a zero.** A coordinator relayed discoveries over HTTP/2. Each row totals 20 inputs run three times. All answers matched an exhaustive search.

| Search input | Values scanned without sharing | With latest-only sharing | Fewer values scanned |
| --- | ---: | ---: | ---: |
| No zero | 439,488 | 275,520 | 163,968 |
| Zero present | 397,248 | 168,768 | 228,480 |

These are group totals from an exploratory search workload. They do not tell us how many tokens one agent saved a specific peer or how much elapsed time the group saved. [001 comparison and raw rows](experiments/001-broadcasts/published/evidence.md#values-scanned) · [Check the studies](#check-a-result-or-run-it-yourself)

[Browse all experiments](experiments/README.md)

## Why start with integer search?

We want to understand how communication affects groups of AI agents. We started with four Go workers looking for the smallest integer. That gives us a fixed decision rule, a way to count work and an answer we can check by scanning every value. We can change how workers communicate without also changing how a model reasons. Experiments 001–005 require no model or API key.

Here’s [one recorded decision](experiments/004-decisions/published/raw/1-4001.jsonl#L2). A worker’s best value was 1,001. Its next block contained 64 values, all at least 980. The coordinator already knew about 829.

- At **0.659 ms** the receiver decoded the update containing 829.
- At **1.851 ms** the worker checked its inbox and decided to scan the block.
- At **2.808 ms** the update entered the inbox. We had deliberately delayed it after decoding.

Knowing 829 at the poll would have let the worker skip all 64 values. To measure the effect on a whole search, we also ran the same inputs without the delay. Skipping one block can change what a worker discovers later.

## What we observed

Studies 001–004 ran in one process on one machine. Workers synchronized after each round. The coordinator collected results reliably through Go channels and used loopback sockets for intermediate updates. Study 005 models payload bytes with guaranteed delivery before the next poll. **Work** here means the number of integer values examined. The figures below come from the original collections.

### 001 · Does sharing discoveries save work?

In the [exploratory pilot](experiments/001-broadcasts/README.md), the coordinator could broadcast after round one and every three rounds thereafter. With no zero in the input, workers scanned 439,488 values without broadcasts, 322,944 with HTTP/2 updates sent in order (FIFO), and 275,520 when HTTP/2 kept only the newest unsent update.

That last change saved **14.7% relative to FIFO** across 20 seeds repeated three times. With zero present, the search could end early. The reduction was 16.0%, with 11 seeds improving and 9 tying. Only the UDP condition included a 25% chance of dropping each update before transmission, so this pilot cannot isolate a transport effect.

[Check the arithmetic](experiments/README.md#follow-a-claim-back-to-the-data) · [480 searches](experiments/001-broadcasts/evidence.md)

### 002 · When does replacing queued updates help?

With a send opportunity every round, the two HTTP/2 policies tied on all 24 seed totals. Moving to every third round increased the average saving from keeping only the newest update by **730.7 values per search** (paired 95% bootstrap interval 616 to 840).

The other intervals were exploratory. The gap reached 784 values at five rounds, then fell to 456 at ten and 112 at twenty. Both policies scanned fewer values at interval one than at five.

[Protocol and interpretation](experiments/002-cadence/README.md) · [864 searches](experiments/002-cadence/published/evidence.md)

### 003 · Did faster delivery save work?

We kept the newest unsent update, used the same message format and injected no loss. At the three-round interval, UDP’s median delivery time per search was **46.60 µs lower on average** than HTTP/2 over TLS (paired 95% bootstrap interval 39.25 to 53.88 µs). Scan counts tied in every pair.

The timer ran from just before encoding through decoding. It excluded connection setup and stopped before the worker checked its inbox. Encryption, buffering and dispatch also differed between implementations. We cannot attribute the gap to reliable delivery alone.

[Protocol and TCP comparison](experiments/003-transport/README.md) · [1,080 searches](experiments/003-transport/published/evidence.md)

### 004 · When does a late update change a decision?

We kept TCP fixed and added a 2 ms timer between decoding and inbox delivery. With a 1 ms pause between rounds, mean scans rose from 4,201.6 to 4,574.9. With a 4 ms pause, both conditions averaged 4,201.6. The difference between those two effects was **373.3 values per search** (paired 95% bootstrap interval 329.6 to 417.1).

In the short-pause runs with the delay, workers made 9,773 block choices while behind the coordinator. Using the coordinator’s latest value would have changed 363 of those choices in isolation. Across whole searches, the delayed runs scanned 350 extra blocks. The imposed delay was much larger than the delivery gap in 003.

[Protocol and control](experiments/004-decisions/README.md) · [360 searches](experiments/004-decisions/published/evidence.md)

### 005 · Does asking who needs an update cost more than it saves?

Each worker reported the lower bound of the next block it would scan. With this extra four-byte field, the coordinator could defer an update until it changed that choice. Broadcast, informed and targeted delivery all preserved the same scan sequence for every worker.

Compared with a sender that already filters out recipients who know the new minimum, targeting saved **64.69% of modeled application bytes** at 96 bytes per update. At four bytes per update it cost **23.62% more**. Both figures average percentages across 100 inputs. This simulation assumes feedback travels with existing reports.

[Protocol and literature](experiments/005-selective/README.md) · [400 searches](experiments/005-selective/published/evidence.md) · [Check one calculation](experiments/005-selective/published/README.md)

### 006 · Calibrating a real inference request

Before testing when to interrupt a model, we measured the time available to intervene. On six local scheduling tasks, Qwen3-4B-Instruct-2507 produced four valid schedules and double-booked a slot in the other two. Three passes gave the same answers. The median interval from first visible text to completion was 292.64 ms. Whether cancelling improves success by a deadline remains open.

[Calibration and limitations](experiments/006-calibration/README.md) · [25 requests](experiments/006-calibration/published/evidence.md) · [Local repeat](experiments/006-calibration/replication/evidence.md)

[Watch a response](experiments/006-calibration/README.md#watch-the-model) with `make -C experiments replay REQUEST=4 SPEED=0.25` offline, or `make -C experiments observe` with the local model installed.

### 007 · Does faster context composition preserve more of what matters?

In a deterministic replay of 32 streams, doubling the number of records a handler could apply per tick raised historical evidence recovery from 200 to 404 of 1,024 questions during bursts. The gain came from queries about the newest job. For older jobs, 56 answers improved and 61 got worse as needed route versions were evicted. Under steady arrivals the rates tied.

[Model and results](experiments/007-context/README.md) · [Follow a gain and a loss](experiments/007-context/published/README.md) · [Verify or repeat](experiments/007-context/README.md#verify-or-repeat)

### 008 · Can a peer save inference work?

[Study design and findings](experiments/008-peer-work/README.md) · [144 live trials](experiments/008-peer-work/published/evidence.md) · [First repeat](experiments/008-peer-work/replication/evidence.md) · [Second repeat](experiments/008-peer-work/replication-2/evidence.md) · [Verify or repeat](experiments/008-peer-work/README.md#verify-or-repeat)

## What remains open?

When a peer can be wrong, how much of the saving survives verification? The two-worker lookup leaves that question open, along with the effects of larger groups, network loss and separate hosts.

## Check a result or run it yourself

Start with a full Git clone on Linux or macOS. You’ll need Go 1.22+, Make, a POSIX shell, tar, and either `sha256sum` or `shasum`. Fresh searches also need permission to open localhost sockets.

```sh
git clone https://github.com/brunchybit/swarm-on-the-wire.git
cd swarm-on-the-wire
make -C experiments summary STUDY=001-broadcasts
make -C experiments summary STUDY=003-transport
make -C experiments verify STUDY=001-broadcasts
make -C experiments verify STUDY=003-transport
make -C experiments verify STUDY=008-peer-work
```

`summary` displays the saved results. `verify` checks the archived files and rebuilds the reports from raw observations. For example, to collect 360 new searches for the decision-timing study, run the following command from the repository root.

```sh
make -C experiments rerun STUDY=004-decisions
```

Open the new `experiments/runs/<run-id>/evidence.md` alongside the [original report](experiments/004-decisions/published/evidence.md). Check the answers and coverage first, then compare the timing and scan counts. Scheduling can change both even with identical inputs.

Substitute `007-context`, `005-selective`, `003-transport`, `002-cadence` or `001-broadcasts` for the study name. Omitting `STUDY` selects 001. The [experiment guide](experiments/README.md) explains the raw files, replications and report commands.

## Branches, commits and evidence

To suggest a study, start with the [five questions](experiments/CONTRIBUTING.md). What are we testing? What do we predict? How will we show the data? How can someone check it? What would we learn, and why would it matter?

Each new protocol includes a [literature review](experiments/CONTRIBUTING.md#literature-review-and-interpretation) explaining what prior studies found, what remains open and how that evidence shaped the experiment. After collection we compare our results with those findings.

For a new study, branch from `main` as `experiment/<id>-<slug>` and open a pull request. Keep three stages visible in Git.

1. **Protocol.** Commit the prediction, controls, inputs, stopping rule and analysis plan before implementation.
2. **Implementation.** Commit the runner and analysis together. From a clean checkout, use `make -C experiments collect STUDY=<id>-<slug>` to measure that revision.
3. **Evidence.** Commit the raw observations, source ID, manifest, checksums, report and interpretation separately. Preserve the commits when merging so a fresh clone can still run the recorded source.

**Experiment 001 is retrospective.** We added the no-broadcast control before collecting the pilot data and committed it afterward. The [base revision](experiments/001-broadcasts/revision) and [patch](experiments/001-broadcasts/changes.patch) preserve that history. Use `make -C experiments historical` to reconstruct the pilot. The default rerun uses the [clean replication commit](experiments/001-broadcasts/published/revision).

If your results differ, share the study name, source commit, environment and report in an [issue](https://github.com/brunchybit/swarm-on-the-wire/issues). Keep the raw files so others can check the comparison.

## License

Swarm on the Wire is available under the [MIT License](LICENSE).
