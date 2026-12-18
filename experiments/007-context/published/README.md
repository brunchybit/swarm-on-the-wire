# Check a gain and a loss

[Protocol](../replay.md) · [Comparison](evidence.md) · [Query ledger](queries.csv) · [Manifest](manifest.json) · [Source commit](revision) · [Checksums](SHA256SUMS)

A tick is a logical step. It has no conversion to milliseconds. IDs are one-based. Events 1–4 are preloaded routes. Every subsequent pair is a route update followed by a job. The two relevant trials for seed 70101 are [line 4](raw/70101.jsonl#L4) and [line 5](raw/70101.jsonl#L5).

| Tick | Required evidence | At 2 records per tick | At 4 records per tick |
|---|---|---|---|
| 12 | Job 36 and route 27 | Applied through 28. Job pending. | Applied through 36. Both present. |
| 51 | Job 100 and route 95 | Applied through 106. Both present. | Applied through 112. Job present, route evicted. |

At tick 51 the job names rule 1 version 15. The six most recently processed route IDs at the lower rate are 95, 97, 99, 101, 103 and 105. At the higher rate they are 101, 103, 105, 107, 109 and 111. A later version cannot establish which destination handled the job. Both arms process the same 224 incoming records by tick 112.

From this directory, inspect the relevant rows with optional jq and the CSV with awk.

```sh
jq 'select(.Burst and .Rate < 8) | [.Rate, .Steps[11], .Steps[50], .Input.Events[94], .Input.Events[99]]' raw/70101.jsonl
awk -F, 'NR==1 || ($1==70101 && $2=="true" && $3<8 && ($4==12 || $4==51))' queries.csv
```

## Recount every pair

The first row of queries.csv names columns. Each subsequent row represents one cutoff with both questions. Offsets are in jobs, with zero indicating the newest. Column 8 is the required job ID, 9 the required historical route ID, 10 and 11 the supplied IDs. Zero means absent. The ledger lists expected and actual current routes separately. This calculation uses the IDs directly.

```sh
awk -F, '
NR>1 && $2=="true" && $3<8 {
    key=$1 ":" $4
    ok=($8==$10 && $9==$11)
    if ($3==2) {base[key]=ok; next}
    age=($7==0 ? "newest" : "older")
    pairs[age,base[key],ok]++
    if (base[key] && !ok) reason[$12,$13]++
}
END {
    for (k in pairs) print k,pairs[k]
    for (k in reason) print k,reason[k]
}' SUBSEP=" " queries.csv
```

| Historical query | Improved | Declined | Both succeeded | Both failed |
|---|---:|---:|---:|---:|
| Newest job | 209 | 0 | 49 | 254 |
| Older job | 56 | 61 | 90 | 305 |
| Total | 265 | 61 | 139 | 559 |

The primary difference is (265 − 61) / 1,024 = 19.92 percentage points. Each of the 32 streams has 32 paired questions, so this pooled difference equals the mean of stream differences. Uncertainty is computed by resampling streams. The age breakdown is descriptive.

## How to read a seed file

Each of six JSON lines contains the input events, scheduled queries and per-tick steps. Kind 1 represents a route and kind 2 a job. At each tick, new deliveries are the IDs after the prior Sent through the current Sent. Processing takes IDs after the prior Applied through the current Applied. The pending interval is (Applied, Sent]. Evicted lists displaced IDs. Steps are ordered by tick starting at one. A step without a scheduled query has placeholder zero answers. Inspect the [independent replay checks](../inspect.go) and [analysis](../analysis.go) for the complete calculations.
