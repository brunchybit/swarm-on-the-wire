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
