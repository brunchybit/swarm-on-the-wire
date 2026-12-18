# Which route should we evict?

**Retrospective analysis · 18 December 2026.** We chose this question after examining the [61 losses in 007A](published/README.md). This reuses recorded inputs. The primary comparison, original results and conditions for reproducing them remain unchanged. It supplies no independent confirmation.

## Question and prediction

At the same four records per tick, can a handler recover more older jobs without sacrificing newest-job answers by inspecting which versions its retained jobs reference? We expect a rule that considers references to recover more older jobs than protecting current routes alone. Count losses introduced elsewhere. A policy that repairs all 61 cases at the expense of more answers elsewhere can still lose overall.

## Frozen comparison

Replay line 5 of each of the 32 original seed files in ascending order. Keep all 1,024 paired burst cutoffs. Line 4 (two records per tick) identifies the original losses. Apply the same event prefix before each cutoff and never expose the query to the eviction function. Reuse the same 16 queue slots, 12 job slots, six route slots, four current pointers, indexes, two-record projection and query order. Preload and FIFO job eviction stay fixed.

- **FIFO** reproduces the archived four-rate answer, dropping the earliest inserted route.
- **Current** protects the latest version of each rule after considering the incoming revision. Evict the oldest superseded record. The previous version of the incoming rule is eligible immediately.
- **Linked** protects the same four versions. Among the three eligible records, evict the one referenced by the fewest resident jobs. Break ties by oldest insertion. Scan retained jobs at replacement time. No query frequencies, future job counts or auxiliary persistent counts.

On this ordered workload, a superseded route cannot acquire a new job reference. It may still support several existing jobs. Protecting the four current versions leaves only two slots for all historical dependencies. The newest source job is either pending, or its matching route is current at the completed prefix because the source always sends a job last in each pair. Both alternatives should therefore reach the same newest-job ceiling. That property need not hold for reordered delivery. Report extra comparisons and avoid claims of equal CPU or heap usage.

## Evidence and decision

Use the original full-history oracle. Count paired improvements and losses against FIFO, separately for newest, older and current questions. Show recoveries among the 61 and the net difference over all older questions, including a direct Linked versus Current comparison. Retain ties. Choose Linked for a new test only if it beats both alternatives on older jobs with no lost newest or current successes relative to FIFO. Otherwise report the trade-off. These are descriptive checks with no significance test or tuning. Do not treat queries as independent trials. Stop on any missing seed, changed source, incorrect FIFO answer or missing cutoff.

## Why inspect references?

In [Shared Arrangements](https://etos.cs.brown.edu/publications/papers/shared-arrangements%3Avldb20.pdf), McSherry et al. (PVLDB 2020, section on consolidation) describe coalescing historical state as readers advance. We borrow the question of which distinctions consumers still need. Here we must sometimes discard still-useful records. A count of linked jobs is a heuristic because actual future questions are unknown. Cao and Irani’s [Cost-Aware WWW Proxy Caching Algorithms](https://www.usenix.org/legacy/publications/library/proceedings/usits97/full_papers/cao/cao.pdf) (USITS 1997, conclusion) illustrate how the selected cost objective changes cache replacement. Their proxy workload cannot establish which rule works in this replay. These are retrospective additions to the [earlier review](literature.md), found through PVLDB and USENIX searches for streaming index compaction and cost-aware replacement on 18 December 2026.
