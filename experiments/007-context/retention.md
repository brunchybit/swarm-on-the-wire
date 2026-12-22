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

## Results on the archived streams

[Comparison rules](https://github.com/brunchybit/swarm-on-the-wire/commit/de68edb) · [Analysis source](https://github.com/brunchybit/swarm-on-the-wire/commit/bdd0cfe) · [All 1,024 cutoffs](retention.csv) · [Original data](published/raw)

| Policy at 4 records/tick | Newest / 512 | Older / 512 | All jobs / 1,024 | Current route / 1,024 | Recovered from original 61 |
|---|---:|---:|---:|---:|---:|
| FIFO | 258 | 146 | 404 | 737 | 0 |
| Current | 319 | 202 | 521 | 902 | 12 |
| Linked | 319 | 336 | 655 | 902 | 36 |

**Protection and reference counting did different work.** Both alternatives kept all 209 newest-job gains from 007A. Protecting current versions alone added 61 newest-job successes and 165 current-route successes. Those 61 additional newest-job successes are a different set from the original 61 losses, which all involved older jobs. Neither alternative can recover a job still in the queue.

The incremental value of counting references was concentrated in the two historical slots. Against Current, Linked gained 160 answers and lost 26, a net gain of 134 across the 512 older jobs. This meets our criterion for testing Linked again on fresh streams. The counts below compare each pair at the same cutoffs. Gains and losses are directional. Ties include shared failures.

| Candidate vs reference | Job gains | Job losses | Job ties | Current gains | Current losses | Current ties |
|---|---:|---:|---:|---:|---:|---:|
| Current vs FIFO | 131 | 14 | 879 | 165 | 0 | 859 |
| Linked vs FIFO | 285 | 34 | 705 | 165 | 0 | 859 |
| Linked vs Current | 160 | 26 | 838 | 0 | 0 | 1,024 |

At [seed 70101, tick 51](retention.csv#L15), Linked kept route 95 for job 100. The two other policies lost it. At [seed 70102, tick 75](retention.csv#L55), FIFO and Current kept route 157 for job 158. Linked lost it. The same heuristic that saves frequently referenced versions can discard a route that matters to a particular query.

### What the budget leaves out

Replaying fixed prefixes holds application progress constant, so additional work cannot delay later records. Linked compared up to three candidates against twelve jobs, adding up to 36 job-key comparisons per replacement. At the last scheduled cutoff (tick 105) each stream had accumulated 3,579 such comparisons. The record and index budgets were unchanged. No claim about latency, physical memory use or throughput follows. With more distinct rules than route slots, the current-version guarantee would be impossible. A trial with reordered messages would also need different handling of superseded arrivals.

As in the shared arrangements work, readers determine whether historical distinctions are valuable. Here we cannot wait for every reader to finish. Unlike the cache cost functions above, a job reference is only a proxy for a later question. This sample intentionally targets half the questions at the newest job. A workload biased toward rare dependencies could reverse the ranking. Before adopting this rule, rerun it on unseen streams, vary question popularity independently from reference counts, and measure whether extra work changes which records make the deadline.

### Reproduce the comparison

Run from the repository root. The original pinned rerun still generates 007A. The follow-up uses its immutable raw records. Verification includes both generation and an independent reconstruction which keeps four active versions separate from two retired versions.

```sh
make -C experiments verify STUDY=007-context
cd experiments/007-context
go run . retention published/raw | diff -u retention.csv -
```

Each CSV row holds one seed and cutoff. Offset zero selects the newest job. Compare each policy’s Route column to route for the historical score and each Latest column to latest for the current score. A pending job cannot supply a route. Zero denotes missing evidence. The slowOK field comes from line 4 in the seed file. All new choices replay the applied prefix from line 5. The linkChecks column is cumulative since initialization.

Recount directly in that directory with awk. Each output line shows the policy, newest, older, current, recovered losses, historical gains and historical losses against FIFO.

```sh
awk -F, '
NR>1 {
  for (i=8;i<=10;i++) {
    ok=($i==$5)
    newest[i]+=(ok && $3==0)
    older[i]+=(ok && $3>0)
    current[i]+=($(i+3)==$6)
    recovered[i]+=($7=="true" && $8!=$5 && ok)
    gains[i]+=(ok && $8!=$5)
    losses[i]+=(!ok && $8==$5)
  }
}
END {
  split("fifo current linked",name," ")
  for(i=8;i<=10;i++) print name[i-7],newest[i],older[i],current[i],recovered[i],gains[i],losses[i]
}' retention.csv
```
