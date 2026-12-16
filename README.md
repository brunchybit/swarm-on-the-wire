# Swarm on the Wire

**How does communication affect the work agents do and the quality of their collective decisions?**

Swarm on the Wire is a series of reproducible experiments in Go. The first study asks how much work a group can avoid by sharing discoveries. It uses synthetic workers and real HTTP/2 and UDP sockets on one machine. No model or API key is required.

[Explore the evidence](experiments/001-broadcasts/evidence.md) · [Read the study protocol](experiments/001-broadcasts/README.md) · [See the research plan](docs/research-plan.md)

## Experiment 004 · When does an earlier update change a decision?

We kept TCP fixed and held decoded updates for 2 ms before workers could read them. With a 1 ms pause between rounds, workers scanned **373.3 extra values per search** on average. With a 4 ms pause, the same hold added no work in the original run. Only 363 of 9,773 stale choices in the short delayed condition would have changed with current information.

[Follow one decision](experiments/004-decisions/published/README.md) · [Protocol and interpretation](experiments/004-decisions/README.md) · [360 searches](experiments/004-decisions/published/evidence.md) · [Fresh clone](experiments/004-decisions/replication/README.md)

Run `make -C experiments rerun STUDY=004-decisions` to collect a separate set of decision traces.
## Experiment 003 · Did faster delivery save any work?

UDP delivered updates **46.60 µs sooner** than HTTP/2 over TLS in our primary comparison. Both paths scanned exactly the same number of values in all 60 matched searches. Plain TCP had the lowest pooled median. This loopback experiment holds the queue policy and message format fixed. Its results include scheduling, serialization, encryption where used and socket handling.

[Protocol and results](experiments/003-transport/README.md) · [1,080 searches](experiments/003-transport/published/evidence.md) · [Fresh clone](experiments/003-transport/replication/README.md)

Run `make -C experiments rerun STUDY=003-transport` on Linux or macOS. Use `verify` in place of `rerun` to check the saved evidence.
## Experiment 002 · When does replacing queued updates help?

The two HTTP/2 policies tied on all 24 seed totals when the coordinator could broadcast every round. At every third round, latest-only saved **730.7 values per search** compared with FIFO. The paired 95% bootstrap interval for the change in savings was 616 to 840 values. The advantage narrowed at longer intervals. See the [prospective protocol](experiments/002-cadence/README.md), [864 observations](experiments/002-cadence/published/evidence.md) and [fresh checkout](experiments/002-cadence/replication/README.md).

Run `make -C experiments rerun STUDY=002-cadence` to repeat this study. Omit the study flag for experiment 001.

## Run experiment 001

From the repository root in a full Git checkout, run one command.

```sh
make -C experiments rerun
```

You’ll need Go 1.22+, Make, a POSIX shell, Git, tar, `sha256sum` or `shasum`, and permission to open localhost sockets.

The command verifies the archived evidence, restores the runner and analysis from the clean replication commit and runs **480 searches** across 20 seeds, two input conditions, four policies and three repetitions. It prints a comparison table and the path to your new report.

Open `experiments/runs/<run-id>/evidence.md` to inspect your results. Each scan count links to a row in the adjacent `raw/` directory. Each run gets a separate directory. The published reports stay unchanged.

### Review the evidence without running new searches

| From the repository root | What you get |
| --- | --- |
| `make -C experiments summary` | The original comparison table |
| `make -C experiments verify` | Checksum verification and byte-for-byte report checks for the original and all three local replications |
| `make -s -C experiments report` | The full Markdown report recalculated from the original observations |

The [experiment guide](experiments/README.md) walks through one calculation from the original JSON rows and explains how to analyze your own runs.

## Why start with integer search?

Suppose one worker finds 42 while another is about to scan a block whose values are all at least 75. If the second worker hears about 42 in time, it can safely skip the block. How often does the message arrive in time to save work?

**The controlled workload** is finding the smallest integer. Every policy gets the same input for a given seed and zero condition. An exhaustive scan supplies the correct answer. This lets us count unnecessary work without introducing variation from model reasoning.

**The control condition** is `none`. Workers use only their own discoveries to skip blocks. In every mode the coordinator collects results and stops the search if anyone finds zero, the smallest possible value.

| Policy | How workers learn about discoveries |
| --- | --- |
| `none` | No intermediate broadcasts |
| `fifo` | HTTP/2 sends queued improvements in order |
| `latest` | HTTP/2 replaces unsent improvements with the newest one |
| `udp` | UDP uses the same replacement rule with 25% simulated loss before transmission |

The coordinator has one broadcast opportunity every three rounds. That deliberate constraint lets a queue build up. A smaller minimum always supersedes a larger one. Tasks where agents must reconsider conflicting evidence need a different experiment.

## What did the pilot show?

In the [original observations](experiments/001-broadcasts/evidence.md#values-scanned), replacing unsent HTTP/2 updates reduced total values scanned compared with FIFO. Each row below compares the same 20 seeds across three repetitions.

| Input | FIFO scans | Latest-only scans | Reduction | Seeds with fewer / equal / more scans |
| --- | ---: | ---: | ---: | ---: |
| Without zero | 322,944 | 275,520 | 14.7% | 20 / 0 / 0 |
| With zero | 201,024 | 168,768 | 16.0% | 11 / 9 / 0 |

Compare your report’s `latest` rows with `fifo` as the reference to check the queue effect. Use the rows with `none` as the reference to see how much sharing saved overall.

The inputs and correct answers are fixed. Message arrival and scan counts can vary, as the [first](experiments/001-broadcasts/replication/evidence.md) and [second](experiments/001-broadcasts/replication-2/evidence.md) local replications show. This exploratory study measures search work. Transport speed, sustained throughput and reasoning quality remain open questions.

## Branches, commits and evidence

Before implementation, we ask [five questions](experiments/CONTRIBUTING.md). What are we testing? What do we predict? How will we show the data? How can someone check it? **What would we learn, and why would it matter?** A reproducible measurement can still miss the decision we care about. See [how this shapes the next study](docs/research-plan.md#when-can-an-update-change-a-decision).

Each study lives on an `experiment/<id>-<slug>` branch from `main`. The branch groups the work for review. A full Git commit ID identifies the code that produced the observations.

| Stage | What reviewers should find in Git |
| --- | --- |
| 1. Protocol | A `protocol(<id>)` commit records the question, hypothesis, control, metrics, seeds, stopping rule and analysis plan before implementation. |
| 2. Implementation | An `experiment(<id>)` commit fixes the runner, tests, settings and report generator. From a clean checkout, `make -C experiments collect` records the commit ID and runs an exported copy. |
| 3. Evidence | A separate `evidence(<id>)` commit adds the manifest, checksums, raw observations, generated report and interpretation. Reviewers can follow the source ID back to stage 2. |

Merge the branch with its commits intact. Squashing or rebasing can leave the recorded source ID unreachable in a fresh clone. Keep earlier observations when a correction or a new analysis changes a conclusion. Document the change in a later commit.

**Experiment 001 is retrospective.** We collected the original pilot before committing its control condition. The [original revision](experiments/001-broadcasts/revision) and [patch](experiments/001-broadcasts/changes.patch) preserve that history. Use `make -C experiments historical` to reconstruct the original runner. The [clean-commit replication](experiments/001-broadcasts/published/README.md) pins the runner and analysis to [its source revision](experiments/001-broadcasts/published/revision). It uses the same seeds. It cannot retroactively establish a prediction.

See the [contributor workflow](experiments/CONTRIBUTING.md) for collection and review steps.

## License

Swarm on the Wire is available under the [MIT License](LICENSE).
