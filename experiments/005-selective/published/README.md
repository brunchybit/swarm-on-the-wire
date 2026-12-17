# Check the selective delivery calculation

[Study protocol](../README.md) · [Generated report](evidence.md) · [Source](revision) · [Manifest](manifest.json)

Files are named by seed. Lines 1–4 are local, broadcast, informed and targeted. In [seed 5001](raw/5001.jsonl#L3), informed used 90 reports and 62 updates. At 96 bytes per update that costs 90 × 5 + 62 × 96 = 6,402 bytes. [Targeted](raw/5001.jsonl#L4) used 90 reports, 86 extra fields and 11 updates, or 450 + 344 + 1,056 = 1,850 bytes. Both scanned 5,568 values. At four bytes per update the same rows cost 698 and 838 bytes respectively.

For each seed divide informed minus targeted bytes by informed bytes. Average these percentages over the 100 seeds. Dividing aggregate totals gives a different weighting.

Each row records four workers in index order. Input holds each block’s bound and actual minimum for auditing. The sender never receives these arrays. Rounds list active reports (Local zero marks an inactive slot), last delivered version at step start, one-based scanned block ID (zero for no scan), global version after reports, and versions sent for the next step (zero for no send). A targeted report with More true uses Bound −1 for no candidate. Other policies omit that field from the cost model even though the trace shows a zero placeholder.

The [replay checker](../../../internal/selective/trace.go) verifies the traces against the recorded block summaries. A fresh run regenerates the inputs and checks the answers against all underlying integers.
