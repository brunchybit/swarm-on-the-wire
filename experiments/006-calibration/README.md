# 006 · Inference calibration

Exploratory pilot for the [interruption design](../../docs/research-plan.md#should-a-worker-finish-thinking-when-new-evidence-arrives). Reserve all pilot tasks and their relabelings for development. The later comparison needs a separate protocol, new inputs and a new evidence directory.

## 1. Question and controls

Can we observe a useful window for an update during a local scheduling request? Run one local Qwen3-4B-Instruct-2507 Q4_K_M model in llama.cpp with a single slot. No competing requests, peer messages or task changes. Hold template, temperature zero, seed 6006, prompt caching off, context 4096 and maximum 128 generated tokens fixed. Record model revision, weight SHA-256, runtime, environment and commands.

Use six fixed, small scheduling instances with four meetings and four distinct slots. Each meeting lists allowed slots. Include constrained and flexible cases. Enumerate all permutations independently of model output. Accept only a JSON array of four integers giving a valid assignment in meeting order. Retain formatting failures and incorrect answers.

After one unscored warm-up, rotate task order by one each pass for three complete passes. Then probe each task once more, closing the response after the fourth nonempty streamed text event. Poll the single server slot for up to five seconds. Record when it first reports idle. A chunk can contain several tokens. Idle detection includes polling delay and cannot establish exact stop time or tokens saved. Keep natural completions and missed interrupts visible. Do not send restart prompts in this pilot.

## 2. Expectations and analysis

We expect some valid schedules and a measurable gap between first visible text and stream completion. No significance test or policy threshold. Report strict validity by task, repeat variation, nearest-rank median and p90 first-text and completion times, and individual close-to-idle observations. Use elapsed monotonic client time from submission. Count server token totals when available. Preserve unknowns. Stop on infrastructure errors, keep partial logs and describe any reruns. Cap each request at 30 seconds. No performance-based exclusions.

## 3. Evidence

Publish all 25 requests including warm-up, prompts, text events, elapsed times, server timing fields when present, termination and slot observations. Store generated reports, manifest, pinned source and checksums separately from the later study. Show invalid answers alongside valid ones. Repeated prompts are repeated measures.

## 4. Independent checks

Test the verifier on valid, invalid and malformed responses, stream parsing on synthetic events, and rejection of incomplete datasets. Rebuild the report offline from archived rows. Re-run from the pinned revision with matching weights and runtime in a separate checkout. Compare coverage and response validity. Exact timings may vary.

## 5. Why calibrate?

The [16 December 2026 literature review](../../docs/research-plan.md#prior-work-and-open-question) covers Zhong et al. (OSDI 2024), Tong et al. (Findings of ACL 2026) and Hooper et al. (arXiv preprint). DistServe separates prompt work and decoding, motivating separate first-text and completion clocks. Concurrent input and speculative tool use address different capabilities. None of those results supplies arrival offsets or demonstrates backend cancellation for this model on this host. This is an instrumentation check extending the poll timing question in [004](../004-decisions/README.md).

If outputs are unusable or trivial, revise task difficulty before a policy comparison. If fixed offsets cannot fall within enough active requests, redesign the workload. If server activity cannot be verified, restrict later claims to client outcomes. Compare observed timings and limits with this plan before choosing budgets. This pilot cannot answer whether interruption improves deadline success.
