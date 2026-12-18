# 007 · Does faster context composition preserve more of what matters?

[Controlled replay specification](replay.md) fixes the first stage. The network and model comparisons remain proposals.

**Proposed design · 17 December 2026 · Review before implementation.** No runner or results. [Research rationale](../../docs/research-plan.md#why-we-returned-to-the-swarm) · [Literature and scope](literature.md) · [Study index](../README.md)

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

### Calibration runner

The first replay runner is limited to four excluded seeds. Run `make -C experiments collect STUDY=007-context` on its clean commit. Each seed file has six JSON lines in protocol order. Events are in ID order with the four initial routes first. Steps start at tick 1. Sent and Applied are inclusive event IDs, so the pending queue at tick end is exactly the range after Applied through Sent. Zero denotes absent evidence. The CSV gives one row per cutoff and arm with expected and observed IDs. The joins use rule and version keys, and the job and route indexes share those keys without retaining copies of evicted records.
