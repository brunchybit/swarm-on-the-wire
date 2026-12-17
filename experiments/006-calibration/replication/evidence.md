# 006 calibration evidence

[Protocol](README.md) · [Environment](manifest.json) · [Raw requests](raw/requests.jsonl)

Valid schedules **12/18**. Six tasks repeated three times. First text observed in 18/18. Times are median / p90 in milliseconds.

| Client measurement | Median / p90 ms |
|---|---:|
| First visible text | 96.71 / 100.76 |
| Stream completion | 375.64 / 381.12 |
| First text to completion | 278.52 / 283.61 |
| Close request to first idle observation (6/6 probes) | 92.07 / 97.68 |

| Task | Allowed slots A B C D | Solutions | Valid / 3 |
|---|---|---:|---:|
| 1 | 12 23 34 14 | 2 | 3 |
| 2 | 134 2 14 13 | 3 | 3 |
| 3 | 23 13 24 34 | 2 | 3 |
| 4 | 24 14 13 23 | 2 | 0 |
| 5 | 123 134 234 124 | 9 | 3 |
| 6 | 34 23 12 2 | 1 | 0 |

Idle includes polling and stream teardown. It cannot prove how much work the backend discarded. Warm-up and probes are excluded from validity totals.

## Every observation

End is stream completion or the request to close. Token counts are server-reported prompt / generated.

| Request | Kind | Task | First ms | End ms | Tokens | Idle delay ms | Result |
|---|---|---:|---:|---:|---|---:|---|
| [0](raw/requests.jsonl#L1) | warmup | 1 | 113.42 | 398.76 | 95 / 13 | — | valid |
| [1](raw/requests.jsonl#L2) | complete | 1 | 97.43 | 377.98 | 95 / 13 | — | valid |
| [2](raw/requests.jsonl#L3) | complete | 2 | 96.71 | 381.12 | 95 / 13 | — | valid |
| [3](raw/requests.jsonl#L4) | complete | 3 | 96.80 | 373.61 | 95 / 13 | — | valid |
| [4](raw/requests.jsonl#L5) | complete | 4 | 96.36 | 371.39 | 95 / 13 | — | invalid |
| [5](raw/requests.jsonl#L6) | complete | 5 | 101.84 | 385.45 | 107 / 13 | — | valid |
| [6](raw/requests.jsonl#L7) | complete | 6 | 96.33 | 373.60 | 92 / 13 | — | invalid |
| [7](raw/requests.jsonl#L8) | complete | 2 | 97.12 | 377.51 | 95 / 13 | — | valid |
| [8](raw/requests.jsonl#L9) | complete | 3 | 96.84 | 375.64 | 95 / 13 | — | valid |
| [9](raw/requests.jsonl#L10) | complete | 4 | 96.20 | 372.71 | 95 / 13 | — | invalid |
| [10](raw/requests.jsonl#L11) | complete | 5 | 100.76 | 381.11 | 107 / 13 | — | valid |
| [11](raw/requests.jsonl#L12) | complete | 6 | 96.43 | 374.25 | 92 / 13 | — | invalid |
| [12](raw/requests.jsonl#L13) | complete | 1 | 96.00 | 374.52 | 95 / 13 | — | valid |
| [13](raw/requests.jsonl#L14) | complete | 3 | 96.65 | 374.26 | 95 / 13 | — | valid |
| [14](raw/requests.jsonl#L15) | complete | 4 | 96.37 | 371.85 | 95 / 13 | — | invalid |
| [15](raw/requests.jsonl#L16) | complete | 5 | 100.60 | 377.08 | 107 / 13 | — | valid |
| [16](raw/requests.jsonl#L17) | complete | 6 | 96.52 | 377.28 | 92 / 13 | — | invalid |
| [17](raw/requests.jsonl#L18) | complete | 1 | 97.22 | 376.95 | 95 / 13 | — | valid |
| [18](raw/requests.jsonl#L19) | complete | 2 | 97.30 | 378.49 | 95 / 13 | — | valid |
| [19](raw/requests.jsonl#L20) | probe | 1 | 97.59 | 167.35 | unknown | 91.78 | close requested |
| [20](raw/requests.jsonl#L21) | probe | 2 | 97.02 | 168.25 | unknown | 92.27 | close requested |
| [21](raw/requests.jsonl#L22) | probe | 3 | 96.91 | 166.61 | unknown | 92.07 | close requested |
| [22](raw/requests.jsonl#L23) | probe | 4 | 96.40 | 166.24 | unknown | 91.56 | close requested |
| [23](raw/requests.jsonl#L24) | probe | 5 | 101.50 | 171.61 | unknown | 96.80 | close requested |
| [24](raw/requests.jsonl#L25) | probe | 6 | 97.16 | 167.82 | unknown | 97.68 | close requested |
