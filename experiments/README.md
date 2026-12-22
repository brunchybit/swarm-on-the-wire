# Working with experiments

Each completed study has a question, a protocol, raw observations and a report you can rebuild. Start with the evidence to inspect a claim. Run the experiment again to see how it behaves on your machine.

| Study | Status | Original data | Same-host repetitions |
| --- | --- | --- | --- |
| [001 · What does sharing a discovery save?](001-broadcasts/README.md) | Exploratory, retrospective | [480 searches](001-broadcasts/evidence.md) | [First](001-broadcasts/replication/evidence.md) · [Second](001-broadcasts/replication-2/evidence.md) · [Clean commit](001-broadcasts/published/README.md) |
| [002 · When does replacing queued updates help?](002-cadence/README.md) | Prospective follow-up | [864 searches](002-cadence/published/evidence.md) | [Fresh clone](002-cadence/replication/README.md) |
| [003 · Does faster delivery change the search?](003-transport/README.md) | Prospective transport comparison | [1,080 searches](003-transport/published/evidence.md) | [Fresh clone](003-transport/replication/README.md) |
| [004 · When does an earlier update change a decision?](004-decisions/README.md) | Prospective timing intervention | [360 searches](004-decisions/published/evidence.md) | [Fresh clone](004-decisions/replication/README.md) |
| [005 · Does recipient feedback pay for itself?](005-selective/README.md) | Deterministic payload model | [400 searches](005-selective/published/evidence.md) | [Fresh clone](005-selective/replication/README.md) |
| [006 · Inference calibration](006-calibration/README.md) | Exploratory pilot | [25 requests](006-calibration/published/evidence.md) | [Fresh clone](006-calibration/replication/evidence.md) |
| [007 · Context composition](007-context/README.md) | Controlled replay | [32 streams](007-context/published/evidence.md) · [Query ledger](007-context/published/queries.csv) | [Exact replay check](007-context/README.md#verify-or-repeat) |
| [008 · Does sharing save peer inference work?](008-peer-work/README.md) | Two local LLM agents | [144 trials](008-peer-work/published/evidence.md) · [Excluded calibration](008-peer-work/calibration/README.md) | [Fresh clone](008-peer-work/replication/evidence.md) · [Second repeat](008-peer-work/replication-2/README.md) |

**What does 001 control for?** The same synthetic integer search runs under every policy. Compare a policy with `none` to measure the value of sharing intermediate discoveries. Compare `latest` with `fifo` to study queue management while holding HTTP/2 fixed. The [study design](001-broadcasts/README.md#design) explains the limits of each comparison.

## Select a study

Use `make -C experiments summary STUDY=008-peer-work` to compare recipient work. Use `verify` to rebuild all four reports offline. [Follow a message](008-peer-work/published/README.md) or [run the local models](008-peer-work/README.md#live-collection-on-apple-silicon).

Use `make -C experiments summary STUDY=007-context` for the burst comparison. Use `verify` for both the excluded calibration and scored evidence, or `rerun` for an exact replay. [Follow an eviction](007-context/published/README.md).

[Watch 006](006-calibration/README.md#watch-the-model) with `make -C experiments replay` offline or `make -C experiments observe` live. These two commands default to 006. Other commands default to 001.

Use `make -C experiments verify STUDY=006-calibration` for offline checks. A [live calibration](006-calibration/README.md#verify-or-repeat) requires pinned model weights and a matching local runtime on macOS.

Use `make -C experiments rerun STUDY=005-selective` for the feedback model. Each of 100 files contains four policies on one seed. [Check one example](005-selective/published/README.md). Use `verify` to compare the two archived collections byte for byte, excluding metadata.

For the decision timing study, use a full Git checkout and run `make -C experiments verify STUDY=004-decisions` or replace `verify` with `rerun` to collect new observations. Each of the 60 raw files covers six conditions for one seed and repetition. [Follow one block choice](004-decisions/published/README.md) from decode through polling and application.

For the HTTP/2, TCP and UDP comparison use `make -C experiments rerun STUDY=003-transport` from the root on Linux or macOS. Replace `rerun` with `summary`, `verify` or `report` to inspect the saved observations. The three raw files contain 360 searches each. Each row stores every decoded latency in nanoseconds. See the [primary analysis](003-transport/published/README.md) for how search medians differ from pooled percentiles.

Append `STUDY=002-cadence` to summary, verify, report, collect or rerun for the HTTP/2 interval study. Its three raw files contain 288 searches each. Run `make -C experiments verify STUDY=002-cadence` to check the published observations and the separate replication. The historical command and worked example below apply to 001.

## Choose a task

Run these commands from the repository root. The shortcuts use [Make](Makefile) and the Go standard library.

| I want to… | Command | Output |
| --- | --- | --- |
| See the recorded results | `make -C experiments summary` | The saved comparison table |
| Check the published evidence | `make -C experiments verify` | Checks on the original pilot and its three local replications |
| Recalculate the original report | `make -s -C experiments report` | Complete Markdown on stdout |
| Repeat the clean commit | `make -C experiments rerun` | A fresh directory with source, raw rows and a report |
| See the available commands | `make -C experiments help` | Command list and default study |

If you are already in this directory, use `make summary`, `make verify`, `make report` or `make rerun`. The default study is `001-broadcasts`. You can select it explicitly with `STUDY=001-broadcasts`.

Reading the [evidence](001-broadcasts/evidence.md) requires no tools. To run the commands locally, use Go 1.22 or newer, Make and a POSIX shell. Verification uses `sha256sum` or `shasum`. A fresh run also needs a Git checkout containing the [published source commit](001-broadcasts/published/revision), tar and permission to open localhost sockets. See the [direct commands](001-broadcasts/README.md#verify-the-evidence) if you do not use Make.

## Follow a claim back to the data

The first study asks how many values workers can avoid scanning by sharing discoveries. Its [report](001-broadcasts/evidence.md#values-scanned) compares policies on the same inputs. Here is how to check the reported **14.7%** reduction.

1. Find the row with **Zero present = No**, **Policy = latest** and **Reference = fifo**. Both policies use HTTP/2. Only the handling of pending updates changes.
2. Open [the per-seed table](001-broadcasts/evidence.md#without-zero). Each cell contains three linked counts in run order. The first latest-only result for seed 42 links to [the original JSON line](001-broadcasts/raw/1.jsonl#L1). Its `Scanned` value is 4032.
3. Sum all three counts across the 20 seeds for each policy. FIFO scanned 322,944 values and latest-only scanned 275,520. Dividing the difference of 47,424 by 322,944 gives 14.7% after rounding.
4. Check **Fewer**, **Equal** and **More**. The analysis compares each seed’s three-run total with the reference. For inputs without zero, latest-only used fewer scans on all 20 seeds. With zero, it improved on 11 and tied on 9.

The percentage describes search work. It says nothing directly about elapsed time, inference cost or throughput. The two input groups stay separate because finding zero lets the coordinator stop all workers early.

## How the outputs fit together

| Artifact | How it is used |
| --- | --- |
| [Study README](001-broadcasts/README.md) | Defines the question, conditions, interpretation and limits of the claims. |
| [Raw JSON Lines](001-broadcasts/raw/) | Each line records one search. One file contains 20 seeds × 2 zero conditions × 4 policies = 160 rows. Each of the three files repeats that design. |
| [Go analysis](001-broadcasts/report.go) | Pairs rows by seed, zero condition, policy and repetition. Rejects missing or duplicate combinations, inconsistent counters and answers that disagree with the recorded exhaustive minimum. |
| [Generated evidence](001-broadcasts/evidence.md) | Displays totals, means, paired comparisons and all 480 scan counts. Each number in the detailed table points to its source line. |
| [Checksums](001-broadcasts/SHA256SUMS) | Detect changes to the archived inputs, including the [base revision](001-broadcasts/revision) and [source patch](001-broadcasts/changes.patch). |

In a raw row, compare `Answer` with `Expected` first. `Scanned` counts all values examined. `Wasted` counts the subset the coordinator could already have ruled out. `ElapsedNS` excludes setup and verification. See the [measurement notes](../docs/research-plan.md#current-pilot) for update counters, lag and age.

## Recalculate from saved observations

`make verify` checks hashes and runs the [report tests](001-broadcasts/report_test.go). Each rebuilt report must match its saved Markdown byte for byte. This checks the analysis without opening sockets or collecting new measurements.

To inspect a replication independently, run the following from the repository root. An empty diff and a successful exit mean the files match.

```sh
cd experiments
make verify
make report RAW=001-broadcasts/replication/raw | diff -u 001-broadcasts/replication/evidence.md -
```

Pass a raw directory relative to `experiments/` or an absolute path. It must contain `1.jsonl`, `2.jsonl` and `3.jsonl` with the study’s exact design. Use `make rerun` to generate the complete set. A single runner invocation produces only one repetition. Keep the report beside its `raw/` directory for relative links to work.

## Collect a fresh dataset

From the repository root, run `make -C experiments rerun`. The [run script](run.sh) exports the [published revision](001-broadcasts/published/revision). Its [measurement script](001-broadcasts/measure.sh) runs the tests, collects three repetitions and generates the report using the analysis from that same commit. Each invocation prints a unique directory under `experiments/runs/`.

```text
runs/001-broadcasts.<unique-id>/
├── source/       Runner and analysis used for this execution
├── source.tar    Archive of the pinned commit
├── revision      Full source commit ID
├── manifest.json Settings, runtime and collection start time
├── SHA256SUMS    Checksums for the local evidence
├── raw/          1.jsonl, 2.jsonl and 3.jsonl
├── evidence.md   Generated report with links to the new rows
└── README.md     Link to the study protocol
```

Compare the new table with [the original](001-broadcasts/evidence.md). Check coverage and correct answers first, then the size and direction of the paired differences. Scheduling can change which updates arrive before a decision. Scan counts and timings can vary even with identical seeds. Repeating a seed does not add an independent input.

Local runs are ignored by Git. Preserve the directory if you plan to cite it. If the command fails, keep partial files and the terminal error. A missing base commit usually means the checkout is shallow. Use a full checkout for reruns. A checksum failure means the archived inputs differ from the manifest. Inspect the changes before drawing conclusions.

## Add a study

Commit the [five-question protocol](CONTRIBUTING.md) and [literature review](CONTRIBUTING.md#literature-review-and-interpretation) before writing experimental code. Append the comparison with prior findings when publishing results. Register the study above, keep its raw files separate, and document how a reviewer can rebuild the report and repeat the measurement.

## Which revision runs?

| Command from the repository root | Source |
| --- | --- |
| `make -C experiments rerun` | The published commit for both collection and analysis |
| `make -C experiments collect` | Clean HEAD, for a new evidence commit |
| `make -C experiments historical` | The original pilot revision plus its saved patch, analyzed with the current report generator |
| `make -C experiments report` | The current report generator applied to original saved rows or the selected RAW directory |

The [branching strategy](../README.md#branches-commits-and-evidence) explains why the source commit stays in Git history. The original pilot and first two archived repetitions used the patch. The [clean replication](001-broadcasts/published/README.md) records a single source commit.

## What GitHub checks

[Research CI](../.github/workflows/ci.yml) runs on pull requests targeting main, pushes to main and manual dispatches. The Go job checks formatting, vet and race tests. The evidence job checks pinned commits against the full Git history, compares the published manifest with the source ID, verifies checksums and rebuilds the archived reports.

After evidence verification, separate jobs run experiments 001–005 and 007 on Linux. Open the run summary for the comparison table. Download the experiment artifact within 14 days for its raw rows, source ID, manifest, checksums and report. A failed run may have only partial files. The workflow never commits new observations.

For 001–005, correct answers and complete coverage are required. The 006 pilot verifies both archived collections offline and retains invalid model outputs. For deterministic 005 and 007, CI also compares the new raw files and report byte for byte with the archive. For 001–004, matching the original timing, scan counts or winning policy is not a pass criterion. CI repeats the same seeds on a different host with the runner’s installed stable Go toolchain.
