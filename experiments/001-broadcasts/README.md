# 001 · What does sharing a discovery save?

**Exploratory pilot** · [All observations](evidence.md) · [First local replication](replication/evidence.md)

## Question and hypothesis

How many integer values do workers scan when they share improving minima, compared with keeping discoveries local?

The [original hypothesis](../../docs/research-plan.md#hypothesis) predicts higher correct-task throughput from selective reliability. This pilot measures scans per search. The narrower prediction that sharing saves scans was documented after seeing the data. There was no preregistered effect threshold or significance test. Throughput remains an open question.

## Design

**Controlled workload.** The seeded integer search fixes the inputs and correct answer within each comparison. A lower minimum permanently supersedes a higher one. This makes stale information measurable but leaves out tasks where workers must reconsider conflicting evidence. Network scheduling can still change the number of scans.

**Control condition.** In `none`, the coordinator tracks the global minimum for measurement and early termination. Workers never use it to skip blocks. The [control test](../../search_test.go) checks that suppressing every UDP observation produces the same counts of decisions, scans and wasted scans on the tested inputs.

**Other comparisons.** The `latest` versus `fifo` comparison holds HTTP/2 fixed to study queue replacement. Comparing `udp` with `latest` changes transport, encryption and simulated loss together.

Four Go workers search 48 blocks of 64 integers each. One worker receives descending bounds to create bursts of improvements. Workers synchronize after each round and may skip a block whose lower bound cannot beat a known minimum. The coordinator collects answers reliably and can stop everyone when it sees zero.

Each seed from 42 through 61 produces one input with zero and one without. Every input runs under four policies in shuffled order. Three invocations repeat the same inputs, order and pseudorandom drop sequence. The 20 seeds are the units of comparison. No rows were removed from these invocations. A separate two-seed smoke test was excluded from the study design.

| Policy | What can change a worker’s pruning decision? |
| --- | --- |
| none (control) | Local findings only |
| fifo | Local findings plus queued HTTP/2 updates in order |
| latest | Local findings plus HTTP/2 updates that replace unsent older ones |
| udp | Same replacement policy over UDP with 25% simulated loss before sending |

Every third round starting with round one offers one broadcast. The pause between rounds is 1 ms. HTTP/2 uses TLS. UDP is plaintext. All workers share a process and use loopback. Recorded environment was Go 1.27.5 on darwin/arm64 with GOMAXPROCS 10. Host load and exact OS build were not recorded.

## What the evidence shows

Against FIFO, latest-only HTTP/2 reduced total scans by **14.7% without zero** and **16.0% with zero**. In the latter group, 11 seeds improved and 9 tied. UDP scanned more values in aggregate than latest-only HTTP/2 in both groups. Only UDP had simulated loss, so that comparison cannot isolate a transport effect.

[Check every seed and repetition](evidence.md#every-observation). For example, in run 1 without zero, seed 42 went from [6,656 scans with local findings](raw/1.jsonl#L3) to [4,032 with latest-only HTTP/2](raw/1.jsonl#L1). That saves 2,624 scans on this input.

For each zero condition, sum Scanned over the 60 observations per policy. Divide by 60 for the mean. Savings are 100 × (reference total − policy total) / reference total. For example, (322944 − 275520) / 322944 gives 14.7% rounded. For the win, tie and loss counts, sum the three repetitions within each seed before comparing. The [full report](evidence.md) includes comparisons against the no-broadcast control.

[The first local replication](replication/evidence.md) changed the latest-only total with zero from 168768 to 169024. The corresponding reduction against FIFO changed from 16.0% to 15.9%. Socket delivery relative to round boundaries can vary. Repeating the same inputs checks execution variability and gives no additional independent seeds. These descriptive comparisons cannot establish an effect on language models, network speed or throughput.

[The second local replication](replication-2/evidence.md) measured 14.6% savings without zero and 16.0% with zero. Both reruns used the original host.

## Verify the evidence

For shortcuts, see [Working with experiments](../README.md). From the repository root, run `make -C experiments verify` or `make -C experiments rerun`.

From this directory in a full Git checkout, check the saved inputs, regenerate all four reports and compare them byte for byte. Use `sha256sum -c SHA256SUMS` on systems that provide it.

```sh
shasum -a 256 -c SHA256SUMS
go test .
go run . | diff -u evidence.md -
go run . replication/raw | diff -u replication/evidence.md -
go run . replication-2/raw | diff -u replication-2/evidence.md -
go run . published/raw | diff -u published/evidence.md -
```

[The Go analysis](report.go) checks the paired design, settings, recorded answers against Expected, and counter consistency. The hashes detect changes relative to this archive. A fresh search recomputes the exhaustive answers.

## Repeat the historical search

```sh
sh rerun.sh
```

[The script](rerun.sh) exports the Go files at the [base commit](revision), applies the [uncommitted pilot changes](changes.patch), runs the tests, and executes the following command three times. It prints a unique directory under `experiments/runs/` containing the reconstructed source, raw rows and report. Keep that directory to compare your results with the original.

```sh
go run . -workers 4 -seed 42 -pairs 20 -delay 1ms -loss 0.25
```

Expect the same input coverage and correct answers. Compare paired scan totals, ties and reversals. Preserve discrepancies and any partial output separately.

## Repeat the clean commit

The [clean replication](published/README.md) uses the same inputs and design. Run `make -C experiments rerun` from the repository root to reproduce its pinned runner and analysis. The historical patch is only needed for the earlier pilot.
