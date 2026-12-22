# Calibration only

Both primary arms include successes and failures. These four seeds are excluded from measurement.

Across 128 paired burst queries, 33 improved, 8 declined, 20 succeeded in both and 67 failed in both. The independent units are 4 streams.

Historical and current totals each have 128 opportunities per row. Newest job and older job each have 64. Pending and evicted count missing historical records. Both counts queries missing both records.

|Load|Rate|Historical|Current|Newest job|Older job|Pending|Evicted|Both|
|---|---|---|---|---|---|---|---|---|
|steady|2|75|105|56|19|0|53|0|
|steady|4|75|105|56|19|0|53|0|
|steady|8|75|105|56|19|0|53|0|
|burst|2|28|61|8|20|99|40|39|
|burst|4|53|104|36|17|32|52|9|
|burst|8|74|114|58|16|0|54|0|

Peak logical bytes include queued and retained records. Traffic excludes four preloaded records per stream. No drops. Every cycle drained.

|Load|Rate|Peak queue|Peak bytes|Applied|Source bytes|Evictions|Unused slots|
|---|---|---|---|---|---|---|---|
|steady|2|2|320|896|14336|840|0|
|steady|4|2|320|896|14336|840|896|
|steady|8|2|320|896|14336|840|2688|
|burst|2|10|448|896|14336|840|0|
|burst|4|8|416|896|14336|840|896|
|burst|8|6|384|896|14336|840|2688|

[Every query and proof](queries.csv) · [Manifest](manifest.json)

## Every observation

Cells link to the source trace and show historical / current successes out of 32 each. Difference counts historical gains less losses under bursts.

|Seed|Steady 2|Steady 4|Steady 8|Burst 2|Burst 4|Burst 8|Difference|
|---|---|---|---|---|---|---|---|
|70001|[22 / 27](raw/70001.jsonl#L1)|[22 / 27](raw/70001.jsonl#L2)|[22 / 27](raw/70001.jsonl#L3)|[7 / 11](raw/70001.jsonl#L4)|[14 / 27](raw/70001.jsonl#L5)|[19 / 29](raw/70001.jsonl#L6)|+7|
|70002|[19 / 27](raw/70002.jsonl#L1)|[19 / 27](raw/70002.jsonl#L2)|[19 / 27](raw/70002.jsonl#L3)|[9 / 16](raw/70002.jsonl#L4)|[14 / 25](raw/70002.jsonl#L5)|[18 / 26](raw/70002.jsonl#L6)|+5|
|70003|[16 / 26](raw/70003.jsonl#L1)|[16 / 26](raw/70003.jsonl#L2)|[16 / 26](raw/70003.jsonl#L3)|[6 / 18](raw/70003.jsonl#L4)|[11 / 27](raw/70003.jsonl#L5)|[17 / 30](raw/70003.jsonl#L6)|+5|
|70004|[18 / 25](raw/70004.jsonl#L1)|[18 / 25](raw/70004.jsonl#L2)|[18 / 25](raw/70004.jsonl#L3)|[6 / 16](raw/70004.jsonl#L4)|[14 / 25](raw/70004.jsonl#L5)|[20 / 29](raw/70004.jsonl#L6)|+8|
