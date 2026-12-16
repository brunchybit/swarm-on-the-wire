# From a poll to a decision

[Protocol](../README.md) · [Report](evidence.md) · [Manifest](manifest.json) · [Pinned source](revision)

Each raw file holds one repetition and seed, with one line per condition. In [repetition 1, seed 4001, line 2](raw/1-4001.jsonl#L2), worker 0 knew 1,001 and faced a block bounded below by 980. The coordinator had already found 829.

| Event | Time from the trace origin |
| --- | ---: |
| Worker 0 decoded version 1 | 0.659 ms |
| Worker polled its inbox | 1.851 ms |
| Worker decided to scan the block | 1.851 ms |
| Version 1 entered the inbox | 2.808 ms |
| Worker applied version 1 | 2.928 ms |

The worker could have skipped all 64 values with 829. The decoder already had the update, but the release timer kept it out of the inbox. The block improved the local minimum to 981, so removing this scan could also affect later choices.

Inspect the exact timestamps in nanoseconds from this directory.

```sh
jq 'select(.PauseMS == 1 and .HoldMS == 2 and (.Blind | not)) |
  .Workers[0] | {update: .Messages[0], poll: .Polls[1]}' raw/1-4001.jsonl
```

Messages use one-based versions in send order. A poll’s Global and Applied are version numbers. Zero means no version. Message Applied is a timestamp, with zero for never applied. Local and After are the worker’s best values before and after a step. The initial local value is the largest signed Go int, a stand-in for an unknown minimum. Each Choices entry holds the time, lower bound and scan decision. A poll can cover several skipped blocks and at most one scanned block.
