# 006 calibration evidence

[Protocol](README.md) · [Environment](manifest.json) · [Raw requests](raw/requests.jsonl)

Valid schedules **12/18**. Six tasks repeated three times. First text observed in 18/18. Times are median / p90 in milliseconds.

| Client measurement | Median / p90 ms |
|---|---:|
| First visible text | 98.21 / 108.33 |
| Stream completion | 390.83 / 449.97 |
| First text to completion | 292.64 / 339.44 |
| Close request to first idle observation (6/6 probes) | 98.33 / 99.91 |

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
| [0](raw/requests.jsonl#L1) | warmup | 1 | 378.12 | 657.87 | 95 / 13 | — | valid |
| [1](raw/requests.jsonl#L2) | complete | 1 | 96.80 | 376.00 | 95 / 13 | — | valid |
| [2](raw/requests.jsonl#L3) | complete | 2 | 97.03 | 389.56 | 95 / 13 | — | valid |
| [3](raw/requests.jsonl#L4) | complete | 3 | 96.72 | 377.64 | 95 / 13 | — | valid |
| [4](raw/requests.jsonl#L5) | complete | 4 | 102.40 | 434.26 | 95 / 13 | — | invalid |
| [5](raw/requests.jsonl#L6) | complete | 5 | 108.33 | 411.91 | 107 / 13 | — | valid |
| [6](raw/requests.jsonl#L7) | complete | 6 | 104.29 | 399.57 | 92 / 13 | — | invalid |
| [7](raw/requests.jsonl#L8) | complete | 2 | 99.09 | 383.59 | 95 / 13 | — | valid |
| [8](raw/requests.jsonl#L9) | complete | 3 | 97.95 | 382.65 | 95 / 13 | — | valid |
| [9](raw/requests.jsonl#L10) | complete | 4 | 96.67 | 374.08 | 95 / 13 | — | invalid |
| [10](raw/requests.jsonl#L11) | complete | 5 | 100.88 | 394.49 | 107 / 13 | — | valid |
| [11](raw/requests.jsonl#L12) | complete | 6 | 98.21 | 400.07 | 92 / 13 | — | invalid |
| [12](raw/requests.jsonl#L13) | complete | 1 | 103.62 | 419.57 | 95 / 13 | — | valid |
| [13](raw/requests.jsonl#L14) | complete | 3 | 101.79 | 460.73 | 95 / 13 | — | valid |
| [14](raw/requests.jsonl#L15) | complete | 4 | 110.53 | 449.97 | 95 / 13 | — | invalid |
| [15](raw/requests.jsonl#L16) | complete | 5 | 103.41 | 407.47 | 107 / 13 | — | valid |
| [16](raw/requests.jsonl#L17) | complete | 6 | 98.19 | 390.83 | 92 / 13 | — | invalid |
| [17](raw/requests.jsonl#L18) | complete | 1 | 97.14 | 376.28 | 95 / 13 | — | valid |
| [18](raw/requests.jsonl#L19) | complete | 2 | 97.65 | 378.12 | 95 / 13 | — | valid |
| [19](raw/requests.jsonl#L20) | probe | 1 | 96.13 | 165.93 | unknown | 98.50 | close requested |
| [20](raw/requests.jsonl#L21) | probe | 2 | 96.67 | 167.48 | unknown | 92.96 | close requested |
| [21](raw/requests.jsonl#L22) | probe | 3 | 97.33 | 169.41 | unknown | 99.40 | close requested |
| [22](raw/requests.jsonl#L23) | probe | 4 | 98.77 | 172.50 | unknown | 78.91 | close requested |
| [23](raw/requests.jsonl#L24) | probe | 5 | 103.48 | 176.35 | unknown | 98.33 | close requested |
| [24](raw/requests.jsonl#L25) | probe | 6 | 97.90 | 173.10 | unknown | 99.91 | close requested |
