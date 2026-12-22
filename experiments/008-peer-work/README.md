# 008 · Does sharing a lookup save a peer inference work?

**Prospective protocol, 22 December 2026.** [Research question](../../docs/research-plan.md#the-remaining-question) · [Review](#5-what-would-this-change)

## 1. What are we testing?

Two model-backed workers have overlapping assignments. A must report one three-digit value from a directory. B must submit that value and one or three values from a private directory. A's answer is its own deliverable. B has the shared directory locally and can finish alone. A never sees B’s answer. Only the offline evaluator checks the values.

The engineering choice is whether to let a timely result replace repeated input in B’s prompt, then whether to change the communication path. This is a bounded lookup workload with an explicit runtime policy. An ordinary map lookup would be cheaper. We do not claim that a model is needed for this task.

- Launch A’s lookup and B’s private lookup together on separate instances of the same local model. Each instance serves one slot on the same host. Record start skew and all call boundaries with one monotonic client clock.
- **None** runs A and withholds its answer. **H2** sends the actual answer by POST on a prewarmed persistent HTTP/2 TLS connection. **UDP** sends the same application format in one datagram. Use IPv4 loopback, one JSON record carrying task, requested key and exact output text. No induced loss, batching, application retry or waiting for A at the decision. Verify negotiated protocol and reuse. A fresh connection per trial is warmed before timing. No claim about reliability alone, production networks or encrypted datagrams.
- Immediately after B’s private call, atomically snapshot the inbox. Late arrivals stay logged. A matching task, key and three-digit payload is eligible. If eligible B asks its model to read the short peer record instead of submitting the full shared directory. B can request LOOKUP, which triggers a full lookup. Otherwise B submits the directory directly. B's deliverable combines the two model responses. Retain wrong, malformed and incomplete answers. There is no oracle feedback. Prompt substitution is programmed, so any change in token count measures this architecture. It cannot establish spontaneous collaboration.
- For every bundle of three live trials, separately send the exact H2 trial packet over both warmed paths after the bundle. Compare observed replay delivery durations to the original H2 poll minus its send time, including negative slack. Alternate probe order. This descriptive check holds payload and available time fixed. No replay tokens or claims about counterfactual model answers. Keep the live and probe results separate.

## 2. What do we predict?

Let W be server-reported prompt plus generated tokens for B across its private call, shared call and any fallback. Compare matched tasks. Positive differences mean savings.

| Contrast | Difference | Worthwhile threshold |
|---|---|---|
| Primary sharing | W(none) − W(H2) | above 20 tokens per trial |
| Transport | W(H2) − W(UDP) | above 10 tokens per trial |

We predict worthwhile sharing savings. We expect no worthwhile extra UDP advantage because both deliveries often fit or miss the same decision. A positive UDP effect is possible near the poll. Also report UDP relative to none. Thresholds are project choices, approximately one short instruction and half of one, unrelated to measured dollar costs. Separately show prompt, generation, calls, total A+B usage, correctness, time and late arrivals. Do not equate token count with compute.

Average the two repeats per task. Use 24 distinct tasks as units. Resample 12 whole tasks with replacement per stratum, short first then long, ascending task ID within stratum, using one Go math/rand stream seeded 88003 for 10,000 draws with Intn(12). Apply the same indices to both token and B correctness differences. Report sorted zero-based entries 249 and 9749 as paired percentile intervals. For each contrast, require the lower token endpoint above the threshold and the lower endpoint for candidate minus reference B success by deadline at least −5 percentage points. An upper endpoint at or below the token threshold counts against a worthwhile gain. An upper quality endpoint below −5 points counts against acceptable quality. Otherwise report unresolved comparisons. Use unrounded endpoints. The 5-point tolerance is a workload decision. A constant bootstrap or no observed errors cannot certify population noninferiority. These are marginal intervals on a small, balanced workload with no power or general equivalence claim.

### Frozen inputs, schedule and failures

Use Go math/rand with seed 88000 + task ID. For each of shared then private, assign the first 16 elements of a fresh Perm(900) plus 100 to keys A through P, then choose target keys from a fresh Perm(16). A always has one target. B has one private target on even IDs and three on odd IDs. Use IDs 100–123 only after calibration. Shuffle all 24 IDs independently per pass with a continuing RNG seeded 88002. Within each stratum and pass shuffle two copies of the six lexicographically ordered permutations of h2, none, udp using that same RNG, assigning in encounter order after shuffling IDs. Run bundles consecutively. Two passes, no optional stopping. Compare stratum results descriptively. Publish all outputs.

Pin Qwen3-4B-Instruct-2507 Q4_K_M and b12977 from the [calibration work](../006-calibration/README.md), verify hashes and use temperature zero, seed 6006, 32 generated tokens, 4096 context per server, four threads, no prompt caching. Warm each server once. Deadline 10 seconds from launch per worker, timeout 30 seconds per call. Grade every scheduled trial. Wrong answers, generation limits, malformed answers and missed deadlines fail. Score B only if all values match in requested order. Retain partial rows. UDP absent after a one-second receive timeout counts as undelivered. Infrastructure errors, absent token accounting, unverified H2 reuse or corrupt coverage invalidate the run. Explain any full restart and never replace individual answers.

### Calibration gate

Separate IDs 0–3. For each, collect the three live arms and probes. Additionally run B’s model on four preloaded fixtures per task (withheld, correct, plausible wrong, unrelated key), isolated from timing estimates. Verify the correct fixture can save tokens with a correct answer, a missing or irrelevant record selects the full directory, and retain errors from plausible wrong values. Require at least three of four unaided B completions correct, at least three correct fixture savings and at least one timely real peer result. If any fail, document the failure and revise prospectively on disjoint seeds. No tuning on scored data. A fresh local repeat of the scored revision is separate from primary inference.

## 3. What will reviewers see?

A ledger per task with the full prompts, server counters and completions, encoded message, receive and poll times, actual choice, verification, fallback, and both workers’ usage. Show changes in all directions, late and unused messages, errors and whether the path changed inclusion. A wire advantage can disappear before the next decision. Timings are client observations including dispatch. Latency starts just before the application write after serialization. The deadline includes inference and any B fallback but excludes link setup.

## 4. How can someone check it?

Regenerate all inputs and order, reconstruct eligibility and every prompt from the recorded prefix, check transport, trial coverage, deadlines and both agent answers, then rebuild tables and intervals offline. Compare revision, hashes and reports in a fresh checkout. Re-run the same code and parameters on the pinned host. Archive variations separately. Use TDD for parsing, loss, stale packets, poll timing, malformed data, scoring and intervals. Keep model calls out of CI.

## 5. What would this change?

Targeted review on 22 December 2026. Searched the ACL Anthology and PMLR for multiagent debate, communication redundancy and token-efficient collaboration. This search leaves novelty open.

- Du et al., [Improving Factuality and Reasoning in Language Models through Multiagent Debate](https://proceedings.mlr.press/v235/du24e.html), ICML 2024, peer-reviewed proceedings. Multiple model instances exchanged and revised answers, with improvements on selected reasoning and factuality evaluations. Exchanging information can change quality, so measure both agents’ final answers. This study uses a single opportunity to reuse work.
- Wang et al., [AgentDropout](https://aclanthology.org/2025.acl-long.1170/), ACL 2025 long paper, peer-reviewed proceedings. The [paper](https://aclanthology.org/2025.acl-long.1170.pdf#page=1) reports reductions in both prompt and completion tokens through eliminating communication and agents in selected tasks. Additional communication can itself be overhead. Keep A active in the control and count every input and fallback.
- [003](../003-transport/README.md) found identical scan counts despite faster UDP delivery. [004](../004-decisions/README.md) found only some late updates mattered. [006](../006-calibration/README.md) used one slot and had incorrect outputs even at temperature zero. These motivate a one-poll trace, two model slots, and an incorrect-message control. None of those measurements establishes peer inference savings.

If sharing helps while both paths deliver the same useful information, favor reuse over a transport change on this workload. If only UDP passes the benefit and quality checks, inspect the matched timing probes before attributing any difference to delivery. If messages add overhead or propagate errors, retain independent lookup. Distinguish lack of evidence from evidence against the engineering threshold. No claims about arbitrary swarms or all protocols.

## Results and interpretation · 22 December 2026

**Reuse a trusted lookup on the existing path for this workload.** We found no reproducible reason to switch paths for token savings. The [calibration](calibration/README.md) passed before scoring. Both collections used [the same revision](published/revision), 24 new tasks, two passes and 48 trials per condition. The repeat used a fresh clone on the same host. We kept every trial and analyzed the collections separately.

| B tokens saved per trial, mean [paired 95% interval] | [Primary](published/evidence.md) | [Local repeat](replication/evidence.md) |
|---|---|---|
| HTTP/2 vs none | 57.17 [51.04, 63.29] | 59.21 [53.08, 65.33] |
| UDP vs HTTP/2 | 18.38 [6.12, 30.62] | 0.00 [−8.17, 8.17] |
| UDP vs none, descriptive | 75.54 [63.29, 87.79] | 59.21 [53.08, 65.33] |

Both agents answered correctly by deadline on all 144 trials in each run. The observed paired quality differences and their intervals were zero. A ceiling on an easy task leaves uncertainty about less reliable agents. B copied the wrong value in [all four deliberate corruptions](calibration/evidence.md). The runtime checks the message shape and identity. It cannot tell whether the peer is right.

### Where the work went

Every timely peer answer replaced a 143-token directory prompt with 45 tokens, saving 98 prompt tokens on scored tasks. Late answers saved zero. The model never requested fallback. B made 96 calls and generated 576 tokens per condition. A consumed 7,056 tokens per condition regardless of sharing.

In the primary collection, B used 14,400 tokens alone, 11,656 with HTTP/2 and 10,774 with UDP. HTTP/2 saved 2,744 tokens, or 19.1% of B's usage and 12.8% of the pair's 21,456-token baseline. B's mean finish time went from 828 ms to 775 ms with HTTP/2 and 758 ms with UDP. The repeat means were 837, 778 and 779 ms respectively. Timing comparisons are descriptive. These counts do not measure compute, energy or billed cost. Creating A solely to help B would cost more tokens than it saved.

Both paths delivered in time on all 24 three-key trials per run. On the 24 single-key trials HTTP/2 and UDP were used 4 and 13 times in the primary collection and 5 times each in the repeat. The longer private assignment gave B more time to hear from A. The saving depends on that task mix and the explicit prompt policy.

### Why faster delivery did not settle the transport question

UDP had lower observed live delivery times at the median (51.75 vs 104.54 µs, then 51.50 vs 116.04 µs). Reports use the lower middle observation for even samples. All packets arrived. The primary interval crossed our 10-token threshold and the repeat's upper endpoint fell below it. That leaves the primary comparison unresolved and the repeat against a worthwhile UDP gain.

A retrospective check explains why the live difference is hard to attribute. Across the 11 primary and eight repeat bundles where inclusion differed, the losing path **sent after B polled** every time. Even instantaneous delivery at that send time would miss. [Follow a win in each direction](published/README.md). To check that observation, run the following in each archive directory. The output lists every split bundle with the unused path and its positive send delay in nanoseconds.

```sh
jq -c 'select(([.Live[] | select(.Inbox!="")] | length)==1)
  | .Live[] | select(.Mode!="none" and .Inbox=="")
  | [input_filename,.Mode,.Wire.Sent-.Poll]' raw/0*.json
```

With identical bytes and the HTTP/2 time budget fixed, only one probe pair per collection split, both favoring UDP ([primary](published/raw/037.json), [repeat](replication/raw/014.json)). Neither split coincided with a live difference. Probes ran later and cannot recover an unobserved live outcome. Both workers run in one Go process using separate local inference processes sharing hardware. UDP reads immediately after the write in the sending goroutine. HTTP/2 uses TLS and a server handler. These paths include dispatch differences. We cannot isolate the cost of reliability or predict behavior across hosts or under loss.

### Relation to prior evidence

Like [003](../003-transport/published/evidence.md), faster UDP delivery did not give a consistent work advantage. Unlike the 60 tied primary search pairs there, individual live decisions differed here. The poll boundary in [004](../004-decisions/README.md) helps explain why. [006](../006-calibration/README.md) showed errors on a different scheduling task. Perfect live lookup accuracy here gives no assurance for that setting.

The [review above](#5-what-would-this-change) motivated the quality check and separate token counts. Du et al. studied answer revision through debate. Our workers had no opportunity to improve on unaided accuracy and propagated bad inputs in calibration. Wang et al. reported savings in both input and generation when pruning collaboration. Here we kept both workers and saved only input by adding a message. Different tasks, models and interventions preclude a numerical comparison. This extends our controls to one real model-to-model handoff. It leaves open whether uncertain discoveries are worth verifying and how often a larger swarm would have useful work in common.

### Additional same-host repeat · 22 December 2026

The [third scored collection](replication-2/README.md) used the same pinned source and tasks with a different Go version. We retained the original two analyses above and evaluated this extra run separately. [All 144 trials](replication-2/evidence.md) were correct by deadline. HTTP/2 sharing saved B 71.46 tokens per trial [61.25, 81.67]. UDP saved 67.38 [57.17, 79.62] relative to no sharing. The UDP advantage over HTTP/2 changed sign to −4.08 [−20.42, 12.25]. That interval includes both zero and the 10-token threshold, so the comparison remains unresolved.

UDP again had lower median delivery time (55.12 vs 113.08 µs). In all 12 new live disagreements, the unused message was sent after the poll. That makes 31 of 31 across the three runs (11 + 8 + 12). Run the timing check above in `replication-2` as well. Only [one replay pair](replication-2/raw/034.json) split. The reversal reinforces our decision to keep the existing path for this workload. It does not establish an HTTP/2 advantage.

## Verify or repeat

From the repository root in a full clone, use Go 1.22+, Make, a POSIX shell and shasum or sha256sum. The tests open loopback sockets. Offline review needs no weights or external service.

```sh
make -C experiments summary STUDY=008-peer-work
make -C experiments verify STUDY=008-peer-work
make -s -C experiments report STUDY=008-peer-work | diff -u experiments/008-peer-work/published/evidence.md -
```

Verification checks source ancestry, file hashes and exact regeneration of all four reports. [The evaluator](report.go) regenerates tasks and order, checks the packet against A's output, reconstructs the inbox at the poll and verifies B's prompts and fallback sequence. It grades both workers against the generated directories and recomputes the paired intervals. Token counts and timestamps are recorded observations. Checksums and replay cannot independently measure the original clock or prove what the server charged.

For example, to recalculate B's usage by path directly from the raw files with jq, run this from the root. Switch to `replication` or `replication-2` to inspect either repeat.

```sh
jq -s '[.[].Live[]] | group_by(.Mode) | map({
  path: .[0].Mode, trials: length,
  calls: ([.[] | .Private, .Final[]] | length),
  tokens: ([.[] | .Private, .Final[] | .In + .Out] | add)
})' experiments/008-peer-work/published/raw/0*.json
```

### Live collection on Apple silicon

The [manifest](published/manifest.json) records the host, model, runtime and command. Use macOS with jq, curl, tar, shasum and free local ports 18608 and 18609. The following downloads the pinned runtime and multi-gigabyte weights into the study cache. Skip downloads if already installed. The runner checks the binary and weights on each launch.

```sh
set -e
base="$HOME/.cache/swarm-on-the-wire"
rt="$base/b12977"
file=llama-b12977-bin-macos-arm64.tar.gz
mkdir -p "$rt"
curl -fsSL --retry 2 "https://github.com/ggml-org/llama.cpp/releases/download/b12977/$file" -o "$rt/$file"
echo "3eca6041c3a4e1a42c56136c34b88c55f5dc52028b8947f3e688548de1d7b1c9  $rt/$file" | shasum -a 256 -c -
tar -xzf "$rt/$file" -C "$rt"
manifest=experiments/008-peer-work/published/manifest.json
url=$(jq -r .model "$manifest")
curl -fsSL --retry 2 "$url" -o "$base/${url##*/}"
echo "$(jq -r .sha256 "$manifest")  $base/${url##*/}" | shasum -a 256 -c -
```

Run the pinned scored revision with `env PATH="/usr/bin:$PATH" caffeinate -i make -C experiments rerun STUDY=008-peer-work`. To repeat the excluded calibration separately, use a clean checkout of the commit in [calibration/revision](calibration/revision) and replace `rerun` with `collect`. Both print a new path under `experiments/runs/`. Compare coverage, correctness, usage, inbox decisions and time in that order. Task inputs and schedule must match. Timing, inclusion, model outputs and savings can vary even on the same machine. Keep each run separate.
