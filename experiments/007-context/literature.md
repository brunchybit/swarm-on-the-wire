# When the evidence matters later

**Swarm on the Wire · Research note · 17 December 2026**

Targeted review for the proposed study. The local evidence comes from [main at 096d55f](https://github.com/brunchybit/swarm-on-the-wire/tree/096d55fd673b71993e558b9828bba063c7642b0d/experiments).

## The decision

Test whether workers can supply **the right history before a decision deadline**. Keep decision times fixed and give a centralized system the same chance to win.

A fixed window couples three decisions. How long is an observation recoverable? Which observations reach the consumer? When does the consumer act? A running system can choose each independently. Even with a fixed inference cadence, retained history can span minutes while the prompt contains just a few events.

A five-second example makes the distinction concrete. Two workers see a job change owners and a routing rule change. Neither event is unusual. Another worker later sees the job fail. A current snapshot may correctly identify the present owner and route while missing the route that applied to the job. A query for current ownership and a query about the failure need different evidence. Treating both as freshness problems gives the wrong target for the second query.

## The most relevant evidence

### A later signal can recover earlier events, until eviction

Lei Zhang et al., [The Benefit of Hindsight: Tracing Edge-Cases in Distributed Systems](https://www.usenix.org/conference/nsdi23/presentation/zhang-lei), NSDI 2023. Hindsight records traces locally and uses detectable symptoms and identifiers to recover them across hosts. In the authors’ [event horizon experiment, Figure 4b and discussion](https://www.usenix.org/system/files/nsdi23-zhang-lei.pdf#page=11), adding 500 ms of trigger delay with a 10 MB pool per agent reduced coherent trace capture from nearly 100% to 58%. At 600 ms it was below 20%. With 100 MB, the system exceeded 90% through 3 s of delay in that workload.

This is the closest systems precedent for the original telemetry problem. The delayed trigger was an experimental intervention. It says nothing about which transport would cause that delay. Hindsight also has a strong advantage over an open-ended inference problem. Trace identifiers and programmed triggers identify what to retrieve. A design given equivalent identifiers should compete against direct lookup before it claims to discover relevance.

### Freshness and accuracy can move in opposite directions

Ben Zhang et al., [AWStream: Adaptive Wide-Area Streaming Analytics](https://awstream.github.io/paper/awstream.pdf), SIGCOMM 2018, especially Figure 11. Under bandwidth shaping in the augmented reality application, reliable streaming accumulated delay while the UDP video path lost accuracy. Adaptive application policies achieved a better combination in that setup. The authors also evaluated a distributed top-k log workload. Their video implementations and adaptation choices differed. Figure 11 is not a controlled comparison of transport alone.

For this project, compare the *same* selection policy across transport implementations. Count unrecovered evidence and late replies together in the main outcome. Looking only at successfully delivered messages could give a fast but lossy policy a misleading advantage.

### Recovering evidence and using it are separate tests

Min and Song, [Don’t Scroll Back: Missing-Evidence Memory for Streaming Dialogue Summarization](https://arxiv.org/pdf/2608.09043#page=8), 2026 **preprint**, peer review unverified. Tables 2–3 compare memory and summaries in streaming dialogue. The authors find that providing full history can still lead to worse coverage of the current window and less concise summaries than retrieval. They measure recovery of historical dependencies separately from their appearance in generated summaries. This is close to the proposed evaluation, though it studies dialogue rather than network traffic.

Liu et al., [Lost in the Middle: How Language Models Use Long Contexts](https://aclanthology.org/2024.tacl-1.9/), TACL 2024. On multi-document question answering and key-value retrieval, the position of relevant information affected model performance. Preserve order across matched prompts or randomize it independently. A complete evidence set can still yield a wrong answer.

## What adjacent fields already establish

| Primary source | Evidence and scope | Consequence for the experiment |
|---|---|---|
| Akidau et al., [The Dataflow Model](https://www.vldb.org/pvldb/vol8/p1792-Akidau.pdf), PVLDB 2015, Figures 7–14 | Their model separates event-time grouping, triggers for publishing results and how partial results accumulate. The same events can produce multiple output schedules. | Record source time, arrival, retention, context selection and the inference cutoff separately. Score a late correction as late even when it eventually restores the right state. |
| Bifet and Gavaldà, [Learning from Time-Changing Data with Adaptive Windowing](https://epubs.siam.org/doi/10.1137/1.9781611972771.42), SDM 2007, [algorithm and analysis](https://www.cs.upc.edu/~Gavalda/papers/adwin06.pdf) | ADWIN changes its window in response to statistical evidence of change in a bounded stream. An individually ordinary event may later matter without any detectable shift in mean. | Include an adaptive baseline with an explicitly chosen signal. Test cases where a change detector should work and cases where it has no signal. |
| Huang, Yi and Zhang, [Randomized Algorithms for Tracking Distributed Count, Frequencies, and Ranks](https://www.cse.ust.hk/~yike/pods12-rand-hhq.pdf), PODS 2012, Theorem 2.1 and §2.2 | For approximate distributed counting in their model, two-way randomized communication improves the asymptotic communication cost over deterministic tracking in the applicable parameter regime. The target statistic and error tolerance are specified. | Count control traffic and return trips. There is no corresponding guarantee here for unspecified future questions. |
| Nath et al., [Synopsis Diffusion for Robust Aggregation in Sensor Networks](https://www.microsoft.com/en-us/research/publication/synopsis-diffusion-for-robust-aggregation-in-sensor-networks/), ACM TOSN 2008, [paper](https://www.cs.cmu.edu/~srini/papers/papers/2008-Nath-tosn/2008-Nath-tosn.pdf) | Order- and duplicate-insensitive summaries allow multipath aggregation without counting a contribution twice for supported statistics. A unique observation can still disappear on every path. | Distinguish mergeable aggregates from evidence requiring the actual event. Test duplication, reordering and missing unique records separately. |
| Yates, [The Age of Gossip in Networks](https://doi.org/10.1109/ISIT45174.2021.9517796), ISIT 2021, [Theorem 2](https://par.nsf.gov/servlets/purl/10317083) | Under the symmetric complete-network model, expected version lag grows logarithmically with node count. Version lag counts updates behind the source. | Report version lag alongside elapsed age. The newest version can omit the transition a historical query needs. |
| Ayan et al., [Age-of-Information vs. Value-of-Information Scheduling for Cellular Networked Control Systems](https://doi.org/10.1145/3302509.3311050), ICCPS 2019, [model and simulations](https://arxiv.org/pdf/1903.05356) | In simulated heterogeneous control loops, assigning transmission priority using uncertainty and system dynamics improved control performance over the compared age-based approach. | Relevance requires a downstream objective. A value function computed from hidden future labels would leak the answer. |
| Pappas and Kountouris, [Goal-oriented communication for real-time tracking in autonomous systems](https://www.eurecom.fr/en/publication/6615), IEEE ICAS 2021, [§3.3 and Figures 3–4](https://www.eurecom.edu/publication/6615/download/comsys-publi-6615.pdf) | For a two-state process and unreliable channel, they distinguish state reconstruction errors from their asymmetric consequences for actuation. | Report false assertions separately from omissions. Define any cost weights before collection and show unweighted counts too. |
| Jiang et al., [LongLLMLingua](https://aclanthology.org/2024.acl-long.91/), ACL 2024 | Query-aware compression reduced latency and improved some long-context task scores in their evaluation. The question is available during compression. | Separate selection **before** a question exists from compression **after** it is known. Giving only one policy the question early invalidates the comparison. |
| Wang et al., [StreamMeCo](https://aclanthology.org/2026.findings-acl.647/), Findings of ACL 2026, [Table 1](https://aclanthology.org/2026.findings-acl.647.pdf#page=7) | Graph-based memory pruning and time-sensitive retrieval were evaluated against eviction alternatives including FIFO on streaming video benchmarks. | A relationship-aware retention policy is a credible comparator. Video accuracy and retrieval timing do not establish transport benefits. |
| Malekabbasi, Wang and Bermbach, [DisCEdge](https://doi.org/10.1145/3805621.3807656), [EuroMLSys 2026 workshop](https://euromlsys.eu/), [paper](https://arxiv.org/pdf/2511.22599) | Their edge prototype replicated tokenized user context and reduced median response times by up to 14.46% against raw-text handling. The problem was moving existing context across edge nodes. | Freeze the representation and tokenizer. Encoding alone can change synchronization cost, independent of what observations survive. |

## What the project evidence contributes

- [001](../001-broadcasts/published/evidence.md) and [002](../002-cadence/published/evidence.md) concern a running minimum. A better bound preserves the pruning use of a weaker bound. The advantage of replacing queued values disappeared at every-round delivery. This supports a latest-only control for current state queries. It gives no assurance for historical queries.
- [003](../003-transport/published/evidence.md) measured a 46.60 µs primary UDP advantage over HTTP/2 with TLS on loopback and zero paired scan difference. [004](../004-decisions/published/evidence.md) moved availability across a poll with a 2 ms hold. Only 363 of 9,773 stale choices would individually have changed. In the blind control 4,524 sends missed the next poll and work stayed unchanged. We need both an opportunity to miss a deadline and a reason that missing it affects the result.
- [005](../005-selective/published/evidence.md) found 64.69% modeled savings for targeted delivery at 96 bytes and 23.62% extra cost at four bytes relative to informed delivery. Feedback was useful under some cost assumptions. Account for index updates, queries, replies, acknowledgements and retries.
- [006](../006-calibration/published/evidence.md) measured 390.83 ms median completion on six repeated local prompts. The [repeat](../006-calibration/replication/evidence.md) measured 375.64 ms. Neither run measured ingestion capacity, an appropriate inference cadence or the value of historical context. There is no basis for choosing a 390 ms window from these numbers.

## What 007 takes from the review

The first intervention varies how much state the receiver can compose between fixed cutoffs. We keep history placement fixed. Local retention with on-demand fetching is a separate alternative if the receiver repeatedly loses the right evidence. Changing placement, transport and processing capacity together would make their effects hard to distinguish.

[Back to the design](README.md)

## Search scope and limits

Targeted search on 17 December 2026, Chicago time. Reviewed proceedings, author manuscripts and program records from USENIX, ACM, SIAM, PVLDB, IEEE venues, ACL Anthology and arXiv. Search terms included “distributed monitoring randomized tracking,” “ADWIN adaptive windowing,” “version age of gossip,” “synopsis diffusion,” “age vs value of information scheduling,” “goal-oriented communication actuation error,” “Hindsight retroactive sampling,” “adaptive wide-area streaming analytics,” “distributed context management edge LLM,” “streaming memory missing evidence” and “question agnostic context compression.” The venue papers above are published proceedings or journal work unless marked as workshop or preprint. The workshop is treated separately. The preprint supplies an evaluation idea and is not needed to establish the systems result.

This was a focused search, not a systematic review. No claim of novelty follows. Prior work already covers retrospective collection, selective communication, freshness and bounded memory. The open comparison **for this project** is the interaction of where history is retained, when its relevance becomes known and how much usable evidence different network paths deliver under the same budget. None of the reviewed studies establishes a winning transport or a model-quality gain for that combination.
