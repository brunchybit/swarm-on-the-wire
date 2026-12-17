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

## Results and interpretation

[First report](published/evidence.md) · [Separate checkout](replication/evidence.md) · [Recorded source](published/revision) · [Protocol commit](https://github.com/brunchybit/swarm-on-the-wire/commit/7f8b1d2)

We ran [Qwen3-4B-Instruct-2507](https://huggingface.co/Qwen/Qwen3-4B-Instruct-2507) with the [pinned Unsloth quantization](published/manifest.json) on an Apple M5 with 32 GiB of memory. Each collection completed 25 requests without retries. The first request warmed the server. Each of the six scoring tasks produced identical text across three passes and a fresh local checkout. Four tasks always passed and two always failed. The 12/18 result describes six distinct prompts. It cannot estimate general scheduling accuracy.

For [task 4](published/raw/requests.jsonl#L5), the answer `[2, 1, 3, 2]` used legal slots individually but assigned slot 2 twice. [Task 6](published/raw/requests.jsonl#L7) repeated the same type of error. A failed answer after a future update could reflect a pre-existing conflict. Preserve a no-update control and validate completed answers against both constraint sets.

| Median client observation | First run | Separate checkout |
| --- | ---: | ---: |
| First visible text | 98.21 ms | 96.71 ms |
| Stream completion | 390.83 ms | 375.64 ms |
| First text to completion | 292.64 ms | 278.52 ms |
| Close request to first idle observation | 98.33 ms | 92.07 ms |

**Exploratory timing choice.** In both collections the latest first text was under 111 ms and the earliest completion was over 371 ms among complete scored requests. Candidate updates at 150 and 300 ms from submission would fall inside every observed window. Check that on new tasks and retain missed windows. The observed close-to-idle delay after the fourth text event is comparable to the time remaining at 300 ms. A late cancellation could leave little time to recover before a deadline. We did not interrupt at 300 ms or measure a restart.

All six probes in each collection observed a busy slot followed by idle. Neither the event count nor the first idle poll establishes backend stop time, discarded tokens or compute saved. As motivated by DistServe, we separate initial response and subsequent generation, though client-visible first text also includes HTTP and buffering. Unlike the streaming and speculative systems in the [review](../../docs/research-plan.md#prior-work-and-open-question), this pilot never supplied new evidence to a running request. The next comparison needs disjoint tasks, a fixed budget and verified answers by deadline.

## Watch the model

From the repository root, try a recorded failure at quarter speed. Replay needs Go and Make and works offline.

```sh
make -C experiments replay REQUEST=4 SPEED=0.25
make -C experiments replay REQUEST=19
make -C experiments replay SPEED=0
```

Request 4 double-books slot 2. Request 19 closes the stream after four visible chunks. Request IDs match the report (0 warm-up, 1–18 complete, 19–24 probes). Omit REQUEST for all 25 independent prompts. SPEED defaults to 1, fractions slow playback, values above 1 speed it up and 0 prints immediately. Times shown are the original client observations, relative to each request. Gaps between requests were not recorded.

To replay another complete collection, add `RAW=006-calibration/replication/raw` or `RAW=runs/<run-id>/raw`. Paths are relative to experiments/ unless absolute.

With the [local model and server](#verify-or-repeat) installed, watch fresh text chunks arrive live.

```sh
make -C experiments observe
make -C experiments observe REQUEST=4
```

The live viewer starts and stops its own server. A single selected request skips the other prompts, including warm-up. Display overhead can affect timings. The viewer writes no study evidence. Use the pinned rerun below for measurements. Both viewers show only the prompt and visible response. A close request can leave a partial answer. The first idle observation includes polling delay.

## Verify or repeat

From a full Git checkout, verify both reports offline with Go, Make, Git, a POSIX shell, diff and a SHA-256 tool. No model or inference service is needed for verification.

```sh
make -C experiments verify STUDY=006-calibration
make -s -C experiments report STUDY=006-calibration
```

The live pilot uses macOS, [llama.cpp revision 1579b0254](https://github.com/ggml-org/llama.cpp/tree/1579b0254) with `llama-server` on PATH, jq, curl, shasum, tar and free loopback port 18606. Download about 2.5 GB once. The [measurement script](measure.sh) checks the hash and runtime, starts a private server on localhost and stops it on exit.

```sh
(
  set -eu
  manifest=experiments/006-calibration/published/manifest.json
  base="$HOME/.cache/swarm-on-the-wire"
  mkdir -p "$base"
  url=$(jq -r .model "$manifest")
  file="$base/${url##*/}"
  if [ ! -f "$file" ]; then
    curl -fL "$url" -o "$file.part"
    echo "$(jq -r .sha256 "$manifest")  $file.part" | shasum -a 256 -c -
    mv "$file.part" "$file"
  fi
  make -C experiments rerun STUDY=006-calibration
)
```

Inspect the new report and raw file in the printed directory. Preserve failed runs. Before sharing, check server logs and Final.model for local paths. The [archived rows](published/README.md) retain the filename and omit its local directory. CI verifies saved observations only.
