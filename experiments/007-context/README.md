# 007 · Does faster context composition preserve more of what matters?

[Controlled replay specification](replay.md) fixes the first stage. The network and model comparisons remain proposals.

**Controlled replay complete.** [Results](#results-of-controlled-replay) · [Verify or repeat](#verify-or-repeat) · [Research rationale](../../docs/research-plan.md#why-we-returned-to-the-swarm) · [Literature and scope](literature.md) · [Study index](../README.md)

## 1. What are we testing?

**Context evolves between requests. A request carries one bounded view of it.** Several handlers can interpret the same environment differently. A routing handler knows which destination a rule selects. A job handler knows which rule a job used. Neither alone can tell us where that job went.

Does increasing the rate at which these facts can be combined improve the evidence available at a fixed decision time? We test that mechanism first. Then we ask whether changing the communication path moves enough evidence across the same deadlines to matter.

### Model

Let $k$ count transitions local to handler $i$. Let $t$ be elapsed time in the experiment. A handler updates its state from local observations $e$ and messages $M$ it actually consumes. Either input may be empty.

$$
C_i^{(k+1)}=f_i(C_i^{(k)},e_i^{(k)},M_i^{(k)})
$$

Let $N_i(t)$ count transitions completed by $t$. Workers progress independently. A queued message has arrived but its contents have yet to influence state. Let $V_{r,i}(t)$ denote the contribution from handler $i$ that consumer $r$ has actually incorporated by $t$. It can lag behind $C_i^{(N_i(t))}$ or be absent.

$$
C_r(t)=\bigoplus_i V_{r,i}(t)
\qquad
P_r(t,q,B)=\pi(C_r(t),q,B)
\qquad
|P_r| \le B
$$

The operator $\oplus$ is a defined composition rule. In [001](../001-broadcasts/README.md) the minimum could be merged in any order and repeated bounds were harmless. Here composition is a join on a rule identifier **and version**. Keep the constituent evidence and its provenance. Joining by the latest rule alone can silently rewrite history. We assume no global instantaneous snapshot or general commutativity of eviction and merging.

For a question $q$ revealed at $t$, the offline reference $G(t)$ contains every source event through $t$, even if it was delayed or dropped. The reference uses no future events. The projection contains at most $B$ fixed-width evidence records. The consumer never reads $G$, the generator seed, pending queues or another worker’s untransmitted state.

$$
U_q(t)=U(P_r(t,q,B),G(t),q)\in\{0,1\}
\qquad
\bar U_s=\frac{1}{|Q_s|}\sum_{(t,q)\in Q_s} U_q(t)
$$

Score 1 exactly when a reader can recover the reference answer from the supplied records, including every required link and the right version, with no contradictory answer. Score empty, stale, partial, over-budget and late projections 0. For each stream and question family, include every scheduled query of that family in $Q_s$. This is evidence sufficiency for a specified question family. It does not imply an LLM would interpret the evidence correctly or that the projection is optimal for arbitrary questions.

### A counterexample to keeping only the latest value

| Tick | Source | History X | History Y |
|---|---|---|---|
| 1 | Routes | Rule R version 8 selects A | Rule R version 8 selects B |
| 2 | Jobs | Job 41 starts under R8 | Job 41 starts under R8 |
| 3 | Routes | R9 selects C | R9 selects C |
| 4–49 | Both | Same unrelated events | Same unrelated events |
| 50 | Consumer | Ask about job 41 | Ask about job 41 |

The current route is C in both histories. The job went to A in X and B in Y. A reader of only the identical suffix cannot distinguish them. At $B=2$, the job record and matching R8 record suffice. At $B=1$ a historical answer cannot carry both proofs under this encoding. This illustration checks the scorer and stays out of the scored inputs.

### A proposed workload

Use synthetic, replayable streams. Assign immutable event IDs. Route versions increase per rule. Each job starts once, naming the version active at the source. Split records between two producers and send them to one composition handler. That handler maintains a bucket per (rule, version) with a route slot and references to retained jobs. One transition consumes one record. A job links to the bucket even if the route has yet to arrive. Filling the route slot makes that evidence available to all linked jobs at once. Eviction clears the slot or removes a job link. Reclaim empty buckets. A current-route index tracks the highest retained version per rule. The projection follows existing links without scanning history or draining a queue. Only the offline evaluator can flag a stale response when the latest source version is missing.

Ask both current-route questions and historical job questions at fixed, equally spaced cutoffs. Current questions require the latest source version of the requested rule. Historical questions require a job record and the matching route record. Select only existing targets. Mix short and long lags, revisions, unrelated bursts and intervals of quiet. Include historical queries for unchanged rules. Hide targets until the cutoff. Replay identical questions and source events under each condition. Neither producer can select observations using future queries.

## 2. What do we predict?

**Primary hypothesis.** On streams with bursts, raising the composition handler’s service capacity will increase the mean fraction of scheduled historical queries with sufficient evidence at the cutoff. Keep source rate $\lambda$, delivery schedule, memory, projection budget $B$ and query cadence $T$ fixed within each pair. Raising capacity costs resources. Record them.

For stream $s$, compute the mean over historical questions alone, then compare paired means across streams.

$$
D_s=\bar U_{s,\mathrm{fast}}-\bar U_{s,\mathrm{base}}
\qquad
\Delta=\frac{1}{S}\sum_{s=1}^{S}D_s
$$

Manipulate the **allowed rate** $\mu$ of consuming queued records. Measure completed transitions, changed state, incorporated versions and evictions separately. Correlating a high observed transition count with success would mix up load, duplicates and available work. Never rank arms by transition count alone.

| Possible result | Check before interpreting it |
|---|---|
| Improvement | Did the needed version enter the index before the query only at higher capacity? |
| Saturation | Do gains diminish across at least three rates once queues drain? |
| Degradation | Did faster processing evict a still-relevant record before the question arrived? |
| No detectable difference | Did both arms carry the same evidence, or did different successes and failures cancel? |

A small or uncertain contrast alone cannot demonstrate equivalence. If working sets fit, delivery is complete and both handlers finish the same input prefix, an order-preserving deterministic implementation should agree exactly. Use that as a control.

### Why the sign can change

Consider a queue that already contains R8, job 41 and R9 in that order. Give the handler room for one route version and one job, set $B=2$, and ask about job 41 after one tick. At one record per tick it lacks the job. At two it holds both proofs. At three it has evicted R8. The corresponding historical scores are **0, 1, 0**, while the current-route scores are **0, 0, 1**. This is a hand-worked test fixture, excluded from measurement. Keep the queue budget equal across arms. With two route slots the fastest arm can answer both questions.

### Separate capacity from transport

1. **Controlled replay.** Feed the same timestamped deliveries into bounded FIFO queues, vary service slots per tick and use the same deterministic tie order. Discard unused capacity. Fix queue sizes, drop policy and oldest-inserted eviction per index. Count queued bytes against memory. Freeze state at each cutoff before revealing the query. Queries cannot mutate state. Keep the deadline fixed even if a queue has outstanding work. This stage measures a modeled intervention.
2. **Network comparison.** Hold service capacity fixed and send matched streams over persistent TCP, HTTP/2 and UDP using real sockets. Match application encoding, batching, topology and offered load. Record framing, TLS, ordering, retries and actual losses. Compare implementations wherever guarantees differ. Trace source emission, decode, enqueue, application, eviction and projection against the cutoff. Record whether different paths changed a particular query’s evidence. A lower median delivery latency alone cannot support a behavioral claim.
3. **Downstream validation, later.** Only consider inference on a task requiring judgment beyond exact lookup. Test complete versus deliberately incomplete evidence first. Hold prompt order, token budget, model and admission cadence fixed. Score the model separately. The synthetic lookup task needs no LLM.

Use a centralized versioned index with the same selection rule as the primary reference for any claim about distribution. Compare a tuned recent window and latest-only retention separately to isolate memory policy. Give all bounded designs equal total storage including queues, indexes and replicas. An unbounded reference belongs only in the scorer. Compare current questions separately to expose any price paid for keeping history. If a simple central lookup wins, say so.

## 3. What evidence would we show?

Plot historical and current success rates against configured capacity by offered load. Alongside each curve show the paired differences, uncertainty, queue depth over time, retained bytes, message traffic and costs. Distinguish finite burst recovery from sustained operation with a growing backlog. Include failures and ties.

Publish a row per scheduled query linking the source records and versions, both observed projections, decision cutoff, reference proofs and scores. Link each missing record to send, receipt, queue, application and eviction events where available. Preserve unknown causes. Show cases where faster processing helps and hurts, if observed. Aggregate by independent stream seed. Repeats under different scheduling are dependent observations.

## 4. How could a reviewer check it?

A separate offline evaluator should reconstruct source history and independently replay the consumer’s visible state. Check recorded inputs and independently recompute the score so a lucky answer without supporting evidence fails. Test the two histories above, duplicate IDs, older versions arriving late, cutoff ties, eviction before a delayed query, total loss, insufficient budget and identical drained states. Reconstruct the report from immutable logs, then repeat the pinned revision in a fresh checkout. Publish any live timing variation separately.

**Before implementing the scored study**, freeze the generator, independent seeds, load and lag mix, budgets, queue sizes, exact tick order, cadence, rates, primary pair, repeat counts, stopping and infrastructure failure rules, uncertainty method and minimum worthwhile difference. Use separate calibration inputs to check for floor and ceiling effects. Record these decisions prospectively under the [study guidelines](../CONTRIBUTING.md). No existing measurement establishes those numbers.

## 5. What would the result change?

[The literature review](literature.md) explains why this question follows from 001–006. Hindsight measured recovery before eviction. AWStream showed a freshness and fidelity trade-off under load. Work on information value motivates scoring what a reader can reconstruct. Here the target is the effect of applying records at different rates on a bounded view requested later. No claim of novelty.

If a faster handler rescues queries, inspect whether a transport change could advance those same records. If evictions dominate, test retention before spending on bandwidth. If both rates fail even with immediate delivery, inspect budgets and projection rules. If all policies recover identical evidence, the data offer no reason to prefer a faster path for these queries. Append interpretation against prior work only after collection.

## Results of controlled replay

[Protocol commit](https://github.com/brunchybit/swarm-on-the-wire/commit/b91a78d) · [Excluded calibration](calibration/evidence.md) · [Pinned source](published/revision) · [Report](published/evidence.md) · [All cutoffs](published/queries.csv) · [Worked gain and loss](published/README.md)

Under bursts, increasing service capacity from 2 to 4 records per tick raised historical recovery from 200 to 404 of 1,024 questions. The paired gain was **19.92 percentage points** with a 95% bootstrap interval of 17.48 to 22.36 across 32 streams. This clears the predeclared 5-point threshold. Both arms failed 559 of the same questions. Even the higher rate answered fewer than half.

### Evidence available at the cutoff

One block represents about five percentage points. Each cell below uses 1,024 scheduled questions. Only the burst historical comparison of 4 versus 2 is primary.

```text
Load     Rate   Historical                     Current
Steady      2   ███████████        53.1%       ████████████████    81.4%
            4   ███████████        53.1%       ████████████████    81.4%
            8   ███████████        53.1%       ████████████████    81.4%
Burst       2   ████               19.5%       █████████           43.6%
            4   ████████           39.5%       ██████████████      72.0%
            8   ███████████        54.1%       █████████████████   82.6%
```

**The demand mix matters.** Half the questions targeted the newest job. Its score rose from 49 to 258 of 512. Older jobs went from 151 to 146 of 512. The [paired recount](published/README.md#recount-every-pair) shows 56 gains and 61 losses for older jobs. In all 61 losses the faster handler still had the job and had evicted its route. This descriptive split gives no basis for claiming a general penalty for older questions.

The mechanism is visible in the queue. At steady load the handler receives two records per tick and every rate keeps up. During bursts the slow handler finishes successive ticks with 4, 8, 8, 8, 6, 4, 2 and 0 records pending. The middle rate leaves 2, 4, 2, 0, 0, 0, 0 and 0. The highest rate leaves zero throughout. A newest job waiting in the queue cannot answer a question. Applying that job earlier can push an older route out of the six available slots. At 8, even an empty queue leaves 470 historical questions without evidence.

All rates applied the same number of records by the end. The replay varies available service slots in a deterministic schedule. It cannot estimate CPU savings, elapsed network latency or sustainable production throughput. A current question can refer to different source prefixes across load patterns. Compare rates **within** a pattern.

### Interpretation

As in [004](../004-decisions/README.md), crossing a decision boundary can change work or evidence. Unlike the running minimum from [001](../001-broadcasts/README.md), later state can destroy a needed historical distinction. [Hindsight and AWStream](literature.md#the-most-relevant-evidence) motivated recording evictions alongside timeliness. Here earlier application itself can displace evidence even though delivery is lossless. Hindsight delayed retrieval in a tracing system. AWStream tested adaptation under constrained bandwidth. Neither effect size transfers to these logical ticks.

This is a single versioned index with two simulated sources. We have not tested the case for distributing the index, changing retention policy or invoking a model. The next transport question is whether real path differences move enough **specific records** across cutoffs to change evidence under matched service limits. Log both gains and losses. Hold question mix and memory constant. A separate retention comparison is warranted if the consumer primarily needs older history.

## Verify or repeat

From a full checkout, run these commands from the repository root. No model, live sockets or external datasets are needed.

```sh
make -C experiments summary STUDY=007-context
make -C experiments verify STUDY=007-context
make -C experiments rerun STUDY=007-context
```

Verification checks both source revisions, hashes, all trials, the report and the CSV. Rerun exports the recorded scored revision to a new directory under experiments/runs. Compare raw files, evidence.md and queries.csv exactly. The manifest captures a new time and environment. A fresh local clone reproduced those files byte for byte. This checks reproducibility on the same seeds and adds no independent observations. For the schema and an independent recount see the [archive guide](published/README.md).

The [calibration archive](calibration/README.md) contains only the four reserved development streams. Both arms showed successes and failures. We kept the generator and settings unchanged. No scored seeds were excluded.

## Exploratory retention follow-up

[Which route should we evict?](retention.md) replays the published burst prefixes under two alternative rules. With six route slots, protecting current versions and retaining historical versions linked to more jobs recovered 36 of the 61 original losses. It also broke 34 answers that FIFO got right. [Check each cutoff](retention.csv). These results reuse the same 32 streams and hold processing progress fixed despite extra work.
