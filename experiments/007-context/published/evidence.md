# Context recovery at the cutoff

Burst historical recovery, 4 minus 2 records per tick, changed by **+19.92 percentage points** (paired 95% interval 17.48 to 22.36). Decision for a gain above 5 points **supported**.

Across 1024 paired burst queries, 265 improved, 61 declined, 139 succeeded in both and 559 failed in both. The independent units are 32 streams.

Historical and current totals each have 1024 opportunities per row. Newest job and older job each have 512. Pending and evicted count missing historical records. Both counts queries missing both records.

|Load|Rate|Historical|Current|Newest job|Older job|Pending|Evicted|Both|
|---|---|---|---|---|---|---|---|---|
|steady|2|544|834|412|132|0|480|0|
|steady|4|544|834|412|132|0|480|0|
|steady|8|544|834|412|132|0|480|0|
|burst|2|200|446|49|151|799|349|324|
|burst|4|404|737|258|146|251|444|75|
|burst|8|554|846|420|134|0|470|0|

Peak logical bytes include queued and retained records. Traffic excludes four preloaded records per stream. No drops. Every cycle drained.

|Load|Rate|Peak queue|Peak bytes|Applied|Source bytes|Evictions|Unused slots|
|---|---|---|---|---|---|---|---|
|steady|2|2|320|7168|114688|6720|0|
|steady|4|2|320|7168|114688|6720|7168|
|steady|8|2|320|7168|114688|6720|21504|
|burst|2|10|448|7168|114688|6720|0|
|burst|4|8|416|7168|114688|6720|7168|
|burst|8|6|384|7168|114688|6720|21504|

[Every query and proof](queries.csv) · [Manifest](manifest.json)

## Every observation

Cells link to the source trace and show historical / current successes out of 32 each. Difference counts historical gains less losses under bursts.

|Seed|Steady 2|Steady 4|Steady 8|Burst 2|Burst 4|Burst 8|Difference|
|---|---|---|---|---|---|---|---|
|70101|[15 / 26](raw/70101.jsonl#L1)|[15 / 26](raw/70101.jsonl#L2)|[15 / 26](raw/70101.jsonl#L3)|[5 / 13](raw/70101.jsonl#L4)|[9 / 23](raw/70101.jsonl#L5)|[15 / 28](raw/70101.jsonl#L6)|+4|
|70102|[19 / 27](raw/70102.jsonl#L1)|[19 / 27](raw/70102.jsonl#L2)|[19 / 27](raw/70102.jsonl#L3)|[3 / 16](raw/70102.jsonl#L4)|[12 / 26](raw/70102.jsonl#L5)|[19 / 28](raw/70102.jsonl#L6)|+9|
|70103|[15 / 27](raw/70103.jsonl#L1)|[15 / 27](raw/70103.jsonl#L2)|[15 / 27](raw/70103.jsonl#L3)|[6 / 16](raw/70103.jsonl#L4)|[10 / 23](raw/70103.jsonl#L5)|[14 / 26](raw/70103.jsonl#L6)|+4|
|70104|[18 / 22](raw/70104.jsonl#L1)|[18 / 22](raw/70104.jsonl#L2)|[18 / 22](raw/70104.jsonl#L3)|[7 / 11](raw/70104.jsonl#L4)|[15 / 24](raw/70104.jsonl#L5)|[19 / 27](raw/70104.jsonl#L6)|+8|
|70105|[14 / 25](raw/70105.jsonl#L1)|[14 / 25](raw/70105.jsonl#L2)|[14 / 25](raw/70105.jsonl#L3)|[5 / 17](raw/70105.jsonl#L4)|[8 / 25](raw/70105.jsonl#L5)|[13 / 26](raw/70105.jsonl#L6)|+3|
|70106|[19 / 26](raw/70106.jsonl#L1)|[19 / 26](raw/70106.jsonl#L2)|[19 / 26](raw/70106.jsonl#L3)|[4 / 15](raw/70106.jsonl#L4)|[14 / 24](raw/70106.jsonl#L5)|[19 / 25](raw/70106.jsonl#L6)|+10|
|70107|[16 / 24](raw/70107.jsonl#L1)|[16 / 24](raw/70107.jsonl#L2)|[16 / 24](raw/70107.jsonl#L3)|[6 / 13](raw/70107.jsonl#L4)|[11 / 22](raw/70107.jsonl#L5)|[16 / 26](raw/70107.jsonl#L6)|+5|
|70108|[14 / 25](raw/70108.jsonl#L1)|[14 / 25](raw/70108.jsonl#L2)|[14 / 25](raw/70108.jsonl#L3)|[3 / 15](raw/70108.jsonl#L4)|[9 / 21](raw/70108.jsonl#L5)|[14 / 23](raw/70108.jsonl#L6)|+6|
|70109|[16 / 25](raw/70109.jsonl#L1)|[16 / 25](raw/70109.jsonl#L2)|[16 / 25](raw/70109.jsonl#L3)|[10 / 12](raw/70109.jsonl#L4)|[15 / 20](raw/70109.jsonl#L5)|[17 / 25](raw/70109.jsonl#L6)|+5|
|70110|[19 / 22](raw/70110.jsonl#L1)|[19 / 22](raw/70110.jsonl#L2)|[19 / 22](raw/70110.jsonl#L3)|[9 / 8](raw/70110.jsonl#L4)|[18 / 19](raw/70110.jsonl#L5)|[20 / 21](raw/70110.jsonl#L6)|+9|
|70111|[14 / 30](raw/70111.jsonl#L1)|[14 / 30](raw/70111.jsonl#L2)|[14 / 30](raw/70111.jsonl#L3)|[3 / 18](raw/70111.jsonl#L4)|[13 / 24](raw/70111.jsonl#L5)|[14 / 29](raw/70111.jsonl#L6)|+10|
|70112|[18 / 29](raw/70112.jsonl#L1)|[18 / 29](raw/70112.jsonl#L2)|[18 / 29](raw/70112.jsonl#L3)|[4 / 11](raw/70112.jsonl#L4)|[11 / 24](raw/70112.jsonl#L5)|[19 / 31](raw/70112.jsonl#L6)|+7|
|70113|[19 / 28](raw/70113.jsonl#L1)|[19 / 28](raw/70113.jsonl#L2)|[19 / 28](raw/70113.jsonl#L3)|[12 / 11](raw/70113.jsonl#L4)|[15 / 24](raw/70113.jsonl#L5)|[20 / 27](raw/70113.jsonl#L6)|+3|
|70114|[16 / 21](raw/70114.jsonl#L1)|[16 / 21](raw/70114.jsonl#L2)|[16 / 21](raw/70114.jsonl#L3)|[2 / 9](raw/70114.jsonl#L4)|[8 / 22](raw/70114.jsonl#L5)|[15 / 25](raw/70114.jsonl#L6)|+6|
|70115|[16 / 24](raw/70115.jsonl#L1)|[16 / 24](raw/70115.jsonl#L2)|[16 / 24](raw/70115.jsonl#L3)|[7 / 15](raw/70115.jsonl#L4)|[13 / 23](raw/70115.jsonl#L5)|[18 / 26](raw/70115.jsonl#L6)|+6|
|70116|[17 / 26](raw/70116.jsonl#L1)|[17 / 26](raw/70116.jsonl#L2)|[17 / 26](raw/70116.jsonl#L3)|[8 / 13](raw/70116.jsonl#L4)|[13 / 22](raw/70116.jsonl#L5)|[17 / 28](raw/70116.jsonl#L6)|+5|
|70117|[18 / 28](raw/70117.jsonl#L1)|[18 / 28](raw/70117.jsonl#L2)|[18 / 28](raw/70117.jsonl#L3)|[7 / 12](raw/70117.jsonl#L4)|[13 / 20](raw/70117.jsonl#L5)|[17 / 26](raw/70117.jsonl#L6)|+6|
|70118|[19 / 28](raw/70118.jsonl#L1)|[19 / 28](raw/70118.jsonl#L2)|[19 / 28](raw/70118.jsonl#L3)|[6 / 16](raw/70118.jsonl#L4)|[12 / 26](raw/70118.jsonl#L5)|[18 / 29](raw/70118.jsonl#L6)|+6|
|70119|[15 / 29](raw/70119.jsonl#L1)|[15 / 29](raw/70119.jsonl#L2)|[15 / 29](raw/70119.jsonl#L3)|[8 / 22](raw/70119.jsonl#L4)|[11 / 25](raw/70119.jsonl#L5)|[18 / 25](raw/70119.jsonl#L6)|+3|
|70120|[17 / 27](raw/70120.jsonl#L1)|[17 / 27](raw/70120.jsonl#L2)|[17 / 27](raw/70120.jsonl#L3)|[2 / 14](raw/70120.jsonl#L4)|[9 / 21](raw/70120.jsonl#L5)|[16 / 28](raw/70120.jsonl#L6)|+7|
|70121|[17 / 25](raw/70121.jsonl#L1)|[17 / 25](raw/70121.jsonl#L2)|[17 / 25](raw/70121.jsonl#L3)|[7 / 13](raw/70121.jsonl#L4)|[14 / 22](raw/70121.jsonl#L5)|[16 / 25](raw/70121.jsonl#L6)|+7|
|70122|[16 / 27](raw/70122.jsonl#L1)|[16 / 27](raw/70122.jsonl#L2)|[16 / 27](raw/70122.jsonl#L3)|[5 / 18](raw/70122.jsonl#L4)|[8 / 22](raw/70122.jsonl#L5)|[15 / 24](raw/70122.jsonl#L6)|+3|
|70123|[18 / 27](raw/70123.jsonl#L1)|[18 / 27](raw/70123.jsonl#L2)|[18 / 27](raw/70123.jsonl#L3)|[11 / 19](raw/70123.jsonl#L4)|[17 / 25](raw/70123.jsonl#L5)|[21 / 28](raw/70123.jsonl#L6)|+6|
|70124|[19 / 25](raw/70124.jsonl#L1)|[19 / 25](raw/70124.jsonl#L2)|[19 / 25](raw/70124.jsonl#L3)|[8 / 13](raw/70124.jsonl#L4)|[11 / 23](raw/70124.jsonl#L5)|[17 / 25](raw/70124.jsonl#L6)|+3|
|70125|[16 / 28](raw/70125.jsonl#L1)|[16 / 28](raw/70125.jsonl#L2)|[16 / 28](raw/70125.jsonl#L3)|[6 / 14](raw/70125.jsonl#L4)|[15 / 22](raw/70125.jsonl#L5)|[18 / 27](raw/70125.jsonl#L6)|+9|
|70126|[17 / 26](raw/70126.jsonl#L1)|[17 / 26](raw/70126.jsonl#L2)|[17 / 26](raw/70126.jsonl#L3)|[5 / 11](raw/70126.jsonl#L4)|[14 / 22](raw/70126.jsonl#L5)|[16 / 28](raw/70126.jsonl#L6)|+9|
|70127|[15 / 26](raw/70127.jsonl#L1)|[15 / 26](raw/70127.jsonl#L2)|[15 / 26](raw/70127.jsonl#L3)|[6 / 15](raw/70127.jsonl#L4)|[12 / 23](raw/70127.jsonl#L5)|[15 / 25](raw/70127.jsonl#L6)|+6|
|70128|[20 / 28](raw/70128.jsonl#L1)|[20 / 28](raw/70128.jsonl#L2)|[20 / 28](raw/70128.jsonl#L3)|[8 / 15](raw/70128.jsonl#L4)|[15 / 25](raw/70128.jsonl#L5)|[21 / 28](raw/70128.jsonl#L6)|+7|
|70129|[20 / 26](raw/70129.jsonl#L1)|[20 / 26](raw/70129.jsonl#L2)|[20 / 26](raw/70129.jsonl#L3)|[4 / 13](raw/70129.jsonl#L4)|[12 / 26](raw/70129.jsonl#L5)|[19 / 28](raw/70129.jsonl#L6)|+8|
|70130|[15 / 24](raw/70130.jsonl#L1)|[15 / 24](raw/70130.jsonl#L2)|[15 / 24](raw/70130.jsonl#L3)|[8 / 12](raw/70130.jsonl#L4)|[13 / 22](raw/70130.jsonl#L5)|[19 / 23](raw/70130.jsonl#L6)|+5|
|70131|[19 / 28](raw/70131.jsonl#L1)|[19 / 28](raw/70131.jsonl#L2)|[19 / 28](raw/70131.jsonl#L3)|[8 / 11](raw/70131.jsonl#L4)|[18 / 23](raw/70131.jsonl#L5)|[19 / 29](raw/70131.jsonl#L6)|+10|
|70132|[18 / 25](raw/70132.jsonl#L1)|[18 / 25](raw/70132.jsonl#L2)|[18 / 25](raw/70132.jsonl#L3)|[7 / 15](raw/70132.jsonl#L4)|[16 / 24](raw/70132.jsonl#L5)|[20 / 27](raw/70132.jsonl#L6)|+9|
