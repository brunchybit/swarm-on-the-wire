# 005 · Does asking who needs an update cost more than it saves?

**Completed study.** [Results](#results-and-interpretation) · [Original protocol](https://github.com/brunchybit/swarm-on-the-wire/commit/19d4010). This is a deterministic communication cost model for the existing search. The byte counts describe application payloads under explicit assumptions. They cannot establish network throughput, packet counts or latency.

## 1. What are we testing?

Can a coordinator reduce the combined size of updates and recipient feedback while preserving the exact sequence of blocks each worker scans?

In [004](../004-decisions/README.md), 363 of 9,773 stale block choices would have changed with fresher information in the short delayed condition. A message can affect several choices over time. The other 9,410 choices tell us nothing directly about how many messages we can suppress.

Reuse the [seeded workload and pruning rule](../../search.go) with four workers, 48 blocks of 64 integers each, no zero, synchronized rounds and one send opportunity after every nonterminal round. Use reliable delivery before the next poll in a deterministic simulation. This removes variable arrival times while we measure the cost of selecting recipients. No model, sockets, loss or sleep. No worker may use the global minimum to prune unless it has received it or found it locally.

### What the sender knows

Model a reliable end-of-round report per participating worker containing its local minimum (four bytes) and whether blocks remain (one byte). These are explicit modeling choices for information the [existing coordinator](../../search.go) reads in process. Charge these five bytes in every arm, including final reports. Use implicit worker identity and round order on dedicated channels. Exclude setup, common scheduling signals and transport framing. Count each recipient separately.

The sender may use those reports, its previous sends and the best value reported so far. For targeting, it may also use a four-byte field appended to each report from a worker with blocks remaining. Never inspect another worker’s block list, future values, seed-derived inputs or trace to make a send decision.

### Four policies on each input

| Policy | Rule |
| --- | --- |
| Local only | Collect reports and send no intermediate updates. This measures the search work with no sharing. |
| Broadcast | Send each improvement to all workers with blocks remaining. This removes traffic to finished workers from the comparison. |
| Informed baseline | Send each improvement only to active workers whose local and previously delivered minima both exceed it. This is the primary reference. |
| Targeted | Reconsider the current minimum for every active recipient every round. Send only when it changes that worker’s next scan, using the reported field below. |

Each worker finds the first remaining block it would scan using its current knowledge. It reports that block’s lower bound, or a sentinel if it would skip everything. Charge the field even when there is no improvement or the field contains the sentinel. Count the extra bound checks locally. Never inspect unscanned values to generate the field.

Suppose the worker knows 81 and the coordinator knows 61. If the first block the worker would scan has bound 50, defer the update. If the next round’s candidate has bound 70, send 61 even if the coordinator has learned nothing new. A policy that discards the deferred update permanently can miss this second opportunity.

A smaller minimum can only turn scans into skips. If it cannot rule out the first candidate, the worker will scan that same block and end its step. If it can, deliver it before the step. Under the stated timing assumptions, identical scan sequences are therefore a correctness requirement. The empirical question is how many bytes the rule saves after feedback.

## 2. What do we predict?

Predict a reduction of **more than 10% in combined application bytes** against the informed baseline at 96 bytes per recipient update, the padded payload size in [003](../003-transport/README.md). This is a chosen engineering threshold. The extra four bytes ride on the existing report. Report both directions separately.

For each policy and seed, let R count worker reports, U count recipient updates and F count appended feedback fields. Compute B = 5R + 96U + 4F. Average 100 × (B_baseline − B_targeted) / B_baseline across seeds, weighting each seed equally.

Reserve 100 study seeds 5001–5100 in ascending order, one execution per policy per seed in table order, 400 searches total. Use disjoint seeds for development. No timing outcomes or scheduling randomness. Resample 100 whole paired seeds with replacement 10,000 times using Go math/rand seed 5005. Take sorted zero-based indices 249 and 9749. Compare before rounding. A lower endpoint above 10% supports the prediction. An upper endpoint at or below 10% counts against it. Otherwise report inconclusive. This interval describes variation under this input generator.

Require exhaustive answers in every arm and identical ordered per-worker scanned block IDs for broadcast, informed baseline and targeted. Stop on disagreement, missing or duplicate data, invalid bounds, accounting errors or unexpected delivery. Keep partial output and document failures and retries. No exclusions, early stopping for effect size or seed replacement.

## 3. How will we show the evidence?

Publish every seed and arm with scan counts, ordered block IDs, reports, feedback fields, updates, bytes in each direction, extra bound checks and exhaustive answer. Link each summary to raw rows. Log the sender’s allowed inputs, send decisions and delivered versions by round and recipient. Record the original global version separately for analysis. Show paired savings, uncertainty and counts of improvements, ties and regressions.

The 96-byte format includes padding. Reprice the same traces at 4, 16 and 32 bytes per update, keeping feedback and base reports fixed. Four bytes represent just a minimum on an implicitly ordered channel. Report the pooled break-even update size as 4 × total targeted fields / total updates avoided against the informed baseline when report counts match and avoided updates are positive. Otherwise explain why no finite saving threshold exists. Also count extra messages if feedback must travel separately. These are descriptive sensitivity checks. Fewer bytes need not mean less CPU work or fewer messages.

## 4. How can a reviewer check it?

Before collection, test deferred delivery without a new improvement, equality at the bound, multiple skipped blocks, no candidate, finished recipients, and a worker that already knows the minimum. Enforce the information boundary through a sender interface accepting only reports and sender state. Test that changing hidden blocks while preserving reports leaves sends unchanged.

Publish a pinned Go runner and an independent trace check that reconstructs decisions and totals from the logged reports and deliveries. Record the source commit, commands, environment, manifests and checksums. Verify from a fresh clone and compare deterministic rows exactly, excluding run metadata. Verification and rerun commands are `make -C experiments verify STUDY=005-selective` and `make -C experiments rerun STUDY=005-selective`.

## 5. What would change our approach?

### Literature review · 16 December 2026

**Prior work.** We searched the web for “targeted multi agent communication”, “value of information team communication” and “distributed branch and bound selective incumbent sharing”. We checked primary papers and proceedings at PMLR and AAAI. This targeted search covers recipient selection and communication costs. It cannot establish priority across distributed search research.

**Established findings and limits**

- Allen, Goldman and Zilberstein (2005), [Learning to Communicate in Decentralized Systems](https://cdn.aaai.org/Workshops/2005/WS-05-09/WS05-09-001.pdf), [AAAI Multiagent Learning workshop](https://ocs.aaai.org/Press/Reports/Workshops/ws-05-09.php), peer review unverified. Their model assigns costs to messages (PDF p. 2). A worked example assigns zero cost (p. 6). We must specify what feedback costs before interpreting any reduction in sends.
- Das et al. (2019), [TarMAC: Targeted Multi-Agent Communication](https://proceedings.mlr.press/v97/das19a.html), ICML, [peer-reviewed conference paper](https://icml.cc/Conferences/2019/StyleAuthorInstructions). The authors report benefits from learned targeting and multiple communication rounds on cooperative tasks. Their [architecture](https://proceedings.mlr.press/v97/das19a/das19a.pdf) broadcasts a key for recipients to assess relevance. A recipient attending selectively to a message does not establish that the sender avoided transmitting it.
- In [004’s original traces](../004-decisions/published/evidence.md#which-stale-decisions-mattered), 9,410 stale choices were unchanged and 363 could have changed under the short delayed condition. These are decisions, not a count of redundant messages.

**Gap and contribution.** We extend 004 from retrospective classification to a prospective send rule. We replace variable inbox timing with guaranteed next-poll delivery so the rule can be tested in isolation. Can explicit feedback save application bytes beyond what a sender can infer from ordinary reports? We count traffic in both directions and compare against the informed baseline. The 10% threshold, field sizes and delivery guarantee are our assumptions. Neither cited paper predicts that threshold.

**Interpretation plan.** Compare the measured break-even size with the assumed payloads and report when feedback costs erase savings. Explain whether scan preservation holds and why a byte comparison alone cannot confirm or contradict TarMAC’s task performance findings.

### Engineering decision

If targeting saves enough across compact payloads too, test whether the benefit survives stale feedback and real sockets. If it wins only with padding, prioritize encoding. If even the 96-byte comparison fails, examine the cost of reporting every round before investing in prediction. An inconclusive interval leaves the engineering decision open. Even a positive result would leave reasoning quality, distributed throughput and learned communication untested.

## Results and interpretation

[All 400 searches](published/evidence.md) · [Worked calculation](published/README.md) · [Independent checkout](replication/README.md) · [Pinned implementation](published/revision)

The first collection completed with no retries or exclusions. All answers matched exhaustive search. The three sharing policies scanned the same ordered blocks per worker for all 100 seeds. Local-only scanned 715,584 values in total. Each sharing policy scanned 409,984.

Targeting reduced recipient updates from 4,310 to 1,022 against the informed baseline. Workers supplied 6,254 four-byte fields and made 13,412 additional bound checks. At 96 bytes per update, mean savings across seeds were **64.69%** (paired 95% bootstrap interval 63.72% to 65.66%). The lower endpoint exceeded the prespecified 10% threshold. The fresh clone reproduced every raw file and the report exactly.

The compact payload comparisons are descriptive. Targeting saved 46.54% at 32 bytes and 26.72% at 16. At four bytes it cost more on every seed, by **23.62% on average**. The 25,016 feedback bytes divided by 3,288 avoided updates give a pooled break-even size of 7.61 bytes. This ratio depends on the chosen feedback format. Separate feedback messages would also raise total messages from 10,964 informed to 13,930 targeted.

**What changed?** The [prior work](#literature-review--16-december-2026) motivated charging for communication in both directions. The sign reversal shows why that choice matters. Allen and colleagues model message costs abstractly. Our byte estimates depend on a particular representation. TarMAC studies learned attention and task performance, so these estimates cannot confirm or contradict its results. This experiment also assumes fresh feedback. It does not establish a reduction in latency, CPU time or bytes on a real network.

For this integer task, four-byte updates under the informed policy used 50,510 bytes in total, less than even the targeted worker reports alone (58,286 bytes). We would start with compact encoding here. For larger updates, delayed feedback is a useful next test because the first candidate can change before a message arrives.
