# Experiment 001 · Clean-commit replication

[Protocol](../README.md) · [Manifest](manifest.json) · [Full evidence](evidence.md) · [Checksums](SHA256SUMS)

The [source revision](revision) records the runner, measurement script and analysis used in this run. The three repetitions reuse the original 20 seeds on the same host. All 480 answers matched the exhaustive minimum. Latest-only HTTP/2 reduced scans relative to FIFO by 14.7% without zero and 16.0% with zero. These rounded savings agree with the original pilot. This is a local repeat of an exploratory analysis.

From the repository root, run `make -C experiments verify` to check the saved bytes and reports. Use `make -C experiments rerun` to execute this revision again. Your new dataset will be in `experiments/runs/`. The [historical pilot](../evidence.md) remains separate.
