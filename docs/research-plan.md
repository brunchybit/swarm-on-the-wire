# Swarm on the Wire research plan

**Research question.** How does communication affect the efficiency and collective reasoning of autonomous agents?

[Why we returned to the swarm](#why-we-returned-to-the-swarm) records the decision to close 006 as calibration and study how peers reach agreement in 007.

[Experiment 001](../experiments/001-broadcasts/README.md) starts with coordination. Integer search gives all policies the same decision rule and a checkable answer. The `none` control withholds intermediate observations. A separate workload is needed to test reasoning quality when observations conflict.

Imagine an agent reporting its confidence in a hypothesis every 50 milliseconds.

| Time | Confidence | What a peer receives |
| ---: | ---: | --- |
| 0 ms | 42% | 42% |
| 50 ms | 57% | Update lost |
| 100 ms | 71% | 71% |
| 150 ms | 83% | 83% |

Once the peer has seen 71%, what would it gain from recovering the missing 57%? If it needs the latest estimate, the old value can wait forever. If it uses the trajectory to detect instability, that missing sample might change its decision.

## Hypothesis

When updates supersede one another and a network is busy or lossy, a swarm that sends replaceable observations on a best-effort channel while reliably delivering commitments will finish more correct tasks per minute than a swarm that reliably delivers every update.

The effect may disappear when inference dominates the time between decisions. It may reverse when a lost observation causes duplicate work or hides a discovery. We want to find those boundaries.

## Search design

Start with deterministic inputs and a known minimum. Delivery timing and work counts can vary. Give workers disjoint ranges of a seeded list of integers. Their job is to find the minimum of a list of nonnegative values. Include cases with a zero, where a worker can prove the answer early, and cases without one, where workers must scan or safely rule out every block.

To make intermediate updates useful, divide each range into blocks with known lower bounds. A worker can skip a block if its lower bound is at least as high as the best verified value it knows. A stale value can lead to wasted scans. An invalid bound could invalidate the answer, so test the bounds and check every result against an exhaustive scan.

Workers report improved candidates to a coordinator, which distributes the best known value. Keep assignments, final local minima, completion acknowledgments, and cancellation reliable in every run. Compare three ways of distributing intermediate best values against a control with no broadcasts.

| Condition | What happens to pending updates | What it tests |
| --- | --- | --- |
| No broadcasts | Workers use only local minima to skip blocks | How much scanning does sharing discoveries save? |
| Reliable baseline | Queue every improvement on a persistent HTTP/2 stream | What does waiting behind older updates cost? |
| Reliable, latest only | Replace unsent updates with the newest value on the same stream | How much can queue management alone save? |
| Hybrid | Send the latest value over UDP at the same send opportunities | How does this combination of UDP and simulated loss compare with HTTP/2? |

Include a sequence number and task ID in each update. Ignore obsolete or duplicate observations. A worker must report its own best candidate reliably before completing, even if the coordinator has broadcast that candidate over UDP.

**Planned primary outcome** — Correct searches completed per wall-clock minute at fixed concurrency. Report wrong answers, timeouts, and unfinished work separately. A faster run that compromises correctness fails the test.

**Mechanism** — At each decision, record the age of the worker’s latest update, how many coordinator versions it trails, and how many values it scans that the current global best would have ruled out. Count messages generated, replaced, sent, received, and applied separately.

If the two latest-only conditions perform equally well and both beat the baseline, queue management may explain the gain. If UDP improves delivery latency but leaves useful throughput unchanged, report that too.

## Current pilot

See the [experiment instructions](../README.md#check-a-result-or-run-it-yourself) for commands.

Each worker goroutine gets 48 blocks of 64 integers. One range has descending bounds to generate bursts of improvements. Workers skip eligible blocks and scan at most one block per round. The coordinator collects local minima over Go channels and offers one broadcast every three rounds, starting after round one. This deliberately creates queue pressure. The delay flag sets the pause between rounds.

- `none` opens no observation sockets. The coordinator still collects results every round, stops the search on zero, and tracks the global minimum for measurement. No messages are generated, so update age is undefined. With 100% simulated UDP loss, the workers should make the same decisions as in this control.
- Compare `Scanned` across matched runs to measure total work. For each zero condition, divide the difference in total scans between the control and a policy by total control scans. Faster discovery of a zero can save work even on blocks that were still eligible for scanning.
- `fifo` and `latest` use persistent HTTP/2 streams over TLS. `udp` uses plaintext datagrams and the latest-only queue. All three carry newline-delimited JSON.
- `Generated = Replaced + Sent + Pending` counts individual recipient updates. Sent includes attempts discarded by the UDP loss setting. Received counts messages read by workers before they finish. Unread messages can remain even on reliable streams.
- `Wasted` counts scanned values that the coordinator’s best at round start would have ruled out. Divide LagSum by Decisions for mean version lag and AgeSumNS by AgeSamples for mean age after the first update, when samples exist.
- `ElapsedNS` measures search time, excluding setup, teardown, and exhaustive verification. Pending updates expire at completion. The pilot does not measure sustained throughput.

These runs share a process, scheduler, garbage collector, and host. The seed fixes inputs and simulated drops for a given send sequence. OS scheduling still affects delivery. Compare the two HTTP/2 policies first to assess queue management. Differences between HTTP/2 and UDP also include encryption and buffering.

## What are we actually comparing?

HTTP and UDP sit at different layers. [HTTP/3](https://www.rfc-editor.org/rfc/rfc9114.html) already runs over QUIC, which uses UDP. The first experiment compares complete designs. A follow-up can compare reliable streams with [QUIC datagrams](https://www.rfc-editor.org/rfc/rfc9221.html) on the same connection to isolate delivery behavior more closely.

| Variable | Alternatives to explore |
| --- | --- |
| Transport | TCP, UDP, QUIC |
| Application messaging | Persistent HTTP/1.1, HTTP/2, WebSockets, gRPC, custom messages |
| Encoding | JSON, MessagePack, Protobuf |
| Communication pattern | Request and response, streaming, publish and subscribe, gossip |
| Topology | Coordinator, full mesh, hierarchy, sparse peer connections |
| Delivery | Reliable, best effort, or a policy chosen by message type |

A full mesh of 100 agents sending each peer one update produces 9,900 directed messages per round. At 1,000 agents that becomes 999,000. Changing who talks to whom could matter more than changing the transport.

## Experimental roadmap

The pilot runner accepts 1 to 64 workers. The five published studies use four workers each. Larger populations and the benchmark suite below are planned.

1. **Measure messaging overhead.** Replay fixed payloads without inference. Measure sustained throughput, median and p95/p99/p99.9 latency, CPU, memory, bytes on the wire, and loss. Measure connection setup separately from steady state.
2. **Run the distributed search.** Start with a single-worker reference and scale through 5, 10, 25, 50, 100, 500, and 1,000 workers. Simulate decision delays of 0, 1, 10, 100, 500, and 2,000 ms. Locate where communication starts to affect useful throughput.
3. **Degrade the network.** Vary loss, jitter, reordering, and bandwidth independently before combining them. Test partitions, slow peers, and worker failures. Track recovery time and duplicated work.
4. **Introduce language models.** Use tasks with checkable outcomes, such as fixing a failing test or solving a constraint problem. Hold model settings, prompts, tools, and budgets fixed across conditions. Measure solution quality, time to solution, token use, and cost per success.

Later experiments can ask whether gossip changes convergence, whether structured updates reduce token use, and whether sparse networks preserve useful disagreement longer than a full mesh.

## How we’ll make runs comparable

- Pair runs by input seed. Randomize condition order, warm up connections, repeat trials, and publish uncertainty intervals for paired differences.
- Fix the workload, topology, encoding, payload size, offered update rate, and resource budget for each comparison. Record any differences the protocol requires.
- Separate loopback from multi-host measurements. Use a monotonic clock for local durations and document clock synchronization error for cross-host timestamps.
- Run raw UDP trials on an isolated network with bounded send rates. Account for security and congestion control when interpreting results. See the [UDP usage guidelines](https://www.rfc-editor.org/rfc/rfc8085.html).
- Publish the commit, configuration, seeds, machine details, raw observations, and analysis behind each chart. Include failed runs and negative results.

## From the lab to the browser

The goal is for a reader to see a claim on [brunchybit.com](https://brunchybit.com), change one assumption, and reproduce the comparison locally.

**Open-source repository.** The project uses the [MIT License](../LICENSE). Each published experiment should have a documented command that reproduces its figures from saved data and another that reruns the workload.

**Hosted playground.** Let visitors change swarm size, reasoning delay, delivery policy, and packet loss under the same seed. Show useful throughput and wasted work alongside a timeline of messages. Label simulations, recorded runs, and live measurements distinctly. Keep live transport experiments in bounded, isolated workers behind the web interface. Hosting and deployment details remain open.

**Blog.** Announce the project with *What Happens When AI Agents Stop Talking Over HTTP?* Link each chart to its configuration, data, and playground scenario. Follow up with the conditions where fresh information helps, where reliability wins, and where inference hides the difference.

## When can an update change a decision?

**Original design note for 004.** The proposal below led to [Experiment 004](../experiments/004-decisions/README.md). The study used TCP loopback and varied how long decoded updates waited before workers could use them. See the [recorded results](../experiments/004-decisions/published/evidence.md) and [local replication](../experiments/004-decisions/replication/README.md).

[Experiment 003](../experiments/003-transport/README.md) found that UDP delivered updates sooner than HTTP/2 at the primary interval. Both paths scanned exactly the same number of values in every matched search. The [search loop](../search.go) pauses for 1 ms after broadcasting. Workers check their inboxes at the start of a step. The [delivery timer](../transport.go) stops after decoding, before the worker reads the update.

An exploratory check of the [original rows](../experiments/003-transport/published/raw/) found that all 5,040 interval-3 messages across all three paths decoded in under 1 ms. A reviewer can check that from the repository root with jq.

```sh
jq -s '[.[] | select(.Every == 3) | .LatencyNS[]] |
  {messages: length, maximum_ns: max, at_least_1ms: (map(select(. >= 1000000)) | length)}' \
  experiments/003-transport/published/raw/*.jsonl
```

The maximum was 573,208 ns. Those measurements alone cannot tell us whether an update reached a worker before a particular choice or whether it would have changed that choice. Prior research on the [age of incorrect information](https://arxiv.org/abs/1907.06604) also distinguishes freshness from the consequences of acting on stale state.

### What would change our approach?

Suppose a worker knows a minimum of 90 and a peer finds 42. On a block bounded below by 75, receiving 42 in time changes the action from scan to skip. On a block bounded below by 10, the same update changes nothing. Both cases can have identical delivery latency.

Track each update by task, worker and version from creation through send, decode, inbox insertion and application. For each decision, record the block bound, local minimum, last applied version, latest coordinator minimum available at that moment, actual poll time and action. Recompute that one choice with the coordinator’s information, holding the worker’s local state fixed. Keep this comparison out of the live pruning rule. Treat it as a one-step counterfactual. Use paired whole searches to measure total work because later choices can diverge.

- If consequential updates arrive after the poll, test whether reducing delivery time prevents enough scans to justify changing the transport.
- If updates arrive before the poll but stay unread, investigate inbox handling and worker scheduling.
- If earlier knowledge rarely changes an action, prioritize which information to send or choose a workload with more interdependent decisions.
- If the study cannot separate these cases, improve the trace before ranking transports.

The design should include decisions on both sides of an update’s arrival, verify actual timing, and include a control where earlier delivery cannot change the action. A timed replay can test the decision rule before real sockets introduce scheduling variance.

## Should a worker finish thinking when new evidence arrives?

**Historical proposal.** We retained the calibration and deferred the intervention comparison. See the [17 December decision](#why-we-returned-to-the-swarm). The original proposal follows.

**Candidate design for 006 · 16 December 2026.** Pause packet experiments and introduce one real language model. This design note precedes the protocol. No model, thresholds or results have been selected.

[004](../experiments/004-decisions/README.md) showed how to trace an update to a decision. The [Go search loop](../search.go) waits for every active worker before sending the next update. That barrier prevents a peer from interrupting an unfinished step. In 006, an independent event source must be able to deliver evidence while a request is running.

### What changes during a request?

Give one model a small scheduling problem with several valid solutions. A scripted peer delivers a verified new constraint, such as a room becoming unavailable. A deterministic checker enumerates feasible assignments and validates proposed schedules. Generate cases where the new constraint rules out the initial plan but leaves an alternative, cases where it removes only some alternatives, and redundant updates. Keep the sender scripted until we can measure the cost of reacting to a message separately from the cost of discovering it.

Compare two policies on identical tasks, prompts and scheduled updates.

- **Finish and check.** Let the request complete. Validate the answer under the latest constraints. Reuse it if valid, otherwise start a new request with the update.
- **Cancel and restart.** When the update arrives during generation, request cancellation and submit the revised task. Charge for the incomplete request, cancellation delay, queueing and repeated input processing. Use the same revised prompt and retry limits in both policies.

Give both policies the same total time and token budgets. Keep actions provisional until the update window closes. Check early completions against the final constraints and retain them in the comparison. Include a no-update control. A third, selective interruption rule can follow if these two policies show a tradeoff.

For example, a room closure may invalidate a booking the model is about to propose. It may also leave its schedule intact. The runtime sees the closure, but cannot consult an ungenerated answer to decide whether to cancel. Classify cases from known task constraints before execution. Treat effects grouped by eventual answers as exploratory.

### What would count as a gain?

Proposed primary outcome is the fraction of tasks with a verified solution by a fixed deadline. Count timeouts, invalid answers and failed restarts. Report paired differences across tasks, elapsed time, actual input and output tokens across all attempts, and how often a first answer remained usable. Tokens produced after an update may still be useful. Keep that count separate from discarded output.

Use a monotonic clock to log request submission, first token, scheduled and actual update delivery, cancellation request, confirmed stop, restart, completion and verification. A client stopping its stream cannot establish that the backend stopped computing. If the runtime cannot confirm a stop or count discarded tokens, mark those quantities unknown and limit claims to observable outcomes.

Calibrate early and late arrival times on disjoint pilot tasks, then freeze the offsets from request submission for both policies. Include events that miss the generation window. Randomize paired order, isolate concurrent load and record warm-up and cache behavior. A deterministic replay with measured delays can check scheduler logic. Only real generation can tell us whether completed answers remain useful.

### Prior work and open question

A targeted search on 16 December 2026 covered USENIX, ACL Anthology and arXiv using “LLM inference prefill decode”, “streaming language models” and “asynchronous inference interruption”. This preliminary review informs the design. It does not establish novelty.

- Zhong et al., [DistServe](https://www.usenix.org/conference/osdi24/presentation/zhong-yinmin), OSDI 2024 conference paper. Their serving study separates input processing from decoding. Record both when measuring the cost of restarting.
- Tong et al., [From Static Inference to Dynamic Interaction](https://aclanthology.org/2026.findings-acl.498/), Findings of ACL 2026 survey. Concurrent reading and generation are a separate capability. This proposal changes context at a request boundary and makes no claim about editing an active generation.
- Hooper et al., [Speculative Interaction Agents](https://arxiv.org/abs/2605.13360), 2026 arXiv preprint. The authors study overlapping reasoning with incoming information and tool execution. Their interaction results motivate measuring accuracy alongside latency. They do not settle the cost of discarding a potentially valid schedule in this task.

The proposed extension asks whether earlier access to a verified constraint offsets the loss of useful ongoing work. If both policies almost always succeed or fail, revisit task difficulty and the deadline on pilot inputs. If only early interruptions help, investigate a timing rule before adding a second model or varying transport.

Before any confirmatory run, commit the [five-question protocol](../experiments/CONTRIBUTING.md) with the model and weight hash, runtime, hardware, prompt templates, sampling and cache settings, verifier, arrival schedule, independent tasks, repeats, budgets, effect threshold, analysis plan and evidence format. Publish calibration separately and exclude those tasks from the study.

## Why we returned to the swarm

**Research decision · 17 December 2026.** We’re closing [006](../experiments/006-calibration/README.md) as inference calibration. We’re setting aside the proposed finish-versus-restart comparison. Our next question is whether agents reach **correct consensus** sooner when they can use one another’s observations earlier.

### How we got here

We started by asking what a swarm might gain from moving communication off HTTP. To get a checkable answer, we gave four workers a shared objective and put a coordinator in charge of collecting their discoveries. That decision shaped what we could learn.

In [003](../experiments/003-transport/README.md#results), UDP had a shorter delivery time on the primary measure, yet scan counts tied in all 60 matched pairs. In [004](../experiments/004-decisions/README.md#results-and-interpretation), delaying access to an already decoded update sometimes changed a worker’s next choice. In [005](../experiments/005-selective/README.md#results-and-interpretation), we asked how much it would cost the sender to identify those opportunities. Throughout, the [search coordinator](../search.go) or [simulated sender](../selective.go) knew the best reported value. The workers could finish with different local beliefs and the system could still return the right answer. We never required agreement.

When we introduced a language model, [one response](../experiments/006-calibration/published/raw/requests.jsonl#L5) made supervision tempting. The proposed schedule was `[2, 1, 3, 2]`. Each meeting used an allowed slot, but A and D both occupied slot 2. A verifier with the full rules could spot that conflict. We started asking whether it should interrupt the model.

That would change who makes the decision. If a supervisor can see everyone’s evidence and order a revision, faster communication might help it correct a worker sooner. Even a successful intervention would leave us unable to tell whether peers could reach agreement themselves. We still want to study that distinction. We’re starting with peers.

### What 006 established

One model answered six scheduling prompts three times each. Four prompts always passed and two always failed, including in the [fresh checkout](../experiments/006-calibration/replication/evidence.md). The [first collection](../experiments/006-calibration/published/evidence.md) showed a median 292.64 ms between first visible text and completion. The six separate close probes had a median 98.33 ms between requesting closure and observing an idle slot.

Those observations tell us where to look for an opportunity to intervene. They do not tell us whether restarting helps, whether a supervisor is necessary or how quickly four peers will agree. The errors also illustrate why agreement needs a separate correctness check. Four identical copies of the wrong schedule would be unanimous.

### Proposed 007 · When can peers use new evidence?

Give four agents separate contexts and different verified constraints on the same scheduling problem. Each agent proposes and revises its own schedule. Peers exchange facts first. Save proposed solutions, confidence and persuasion for a later study so that copying a peer’s answer cannot explain the first result.

The harness assigns inputs, delivers messages according to the chosen policy and records proposals. An offline checker can see every constraint. It never sends a correction, chooses a winner, forces a restart or stops a trial when it sees agreement. Continuing to a fixed horizon lets us observe whether agreement lasts.

Compare isolation with two sharing conditions. In both, send the same facts to the same peers over the same transport. Make a received fact available at the next model request in one condition and defer it by a fixed number of turns in the other. Keep model settings, topology and budgets matched. Record when a peer sends a fact, when it arrives, which prompt first includes it and when the recipient next revises its proposal. A fact entering an inbox does not establish that the model used it. This first comparison changes prompt timing at request boundaries. Editing an active generation remains a separate question.

Score agreement and correctness independently. Peers can agree on an invalid schedule or disagree while each holds a valid one. Record both outcomes, missing answers and failures to converge. Compare stable correct agreement by a deadline across all tasks. If we also report time to agreement, retain trials that never reach it. Isolation helps reveal how often the same model produces similar answers without communication.

Earlier access might help peers eliminate incompatible proposals. It might also leave the result unchanged if peers receive the fact in time for the same decision under both policies. Faster agreement accompanied by more wrong answers would count against using speed alone as the objective.

### How this gets us back to networking

[Du et al., ICML 2024](https://proceedings.mlr.press/v235/du24e.html) studied multiple rounds of model debate. [Cui et al., Findings of ACL 2026](https://aclanthology.org/2026.findings-acl.1600/) describe how peer influence can propagate errors. These studies motivate tracking incorrect agreement. Our proposed fact-sharing comparison cannot establish how persuasive peer conclusions would be.

If earlier context changes outcomes, the next transport question is whether delivery differences actually move facts across those prompt boundaries. If they rarely do, changing protocols may have little effect under that workload. The [original throughput hypothesis](#hypothesis) remains open.

This is a direction for 007. Before implementation, complete the [study protocol](../experiments/CONTRIBUTING.md), including the literature review, new tasks, message schedule, inference concurrency, definition of stable agreement, deadline, budgets and decision rule. Keep the 006 prompts and their relabelings out of the study.
