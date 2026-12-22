# Sharing a model lookup

Excluded calibration. Correct short-prompt savings 4/4. Wrong-fixture errors 4/4.

GATE PASSED

Totals across 4 trials per path. A makes one call per trial. End times are mean seconds to final model response.

|Path|A in / out|B in / out|B calls|Combined tokens|A OK|B OK|B finish|Pair finish|
|---|---|---|---|---|---|---|---|---|
|none|572 / 16|1152 / 48|8|1788|4|4|0.827|0.827|
|h2|572 / 16|852 / 48|8|1488|4|4|0.749|0.749|
|udp|572 / 16|952 / 48|8|1588|4|4|0.768|0.768|

|Path|Arrived|Late|Used|Fallback|Live median µs|Probe median µs|Probes received|
|---|---|---|---|---|---|---|---|
|h2|4|1|3|0|113.17|57.25|4|
|udp|4|2|2|0|48.12|28.00|4|

Across 4 bundles, live H2 and UDP payloads differed in 0 and inclusion differed in 1. At the recorded H2 time budget, both matched probes fit in 3, neither fit in 1 and only one fit in 0.

## Every observation

Each link contains all calls, packets and elapsed nanoseconds from that trial start. Times in this table are milliseconds. B tokens include input and output. A zero arrival means no delivery.

|Bundle|Task|Pass|Mode|A tokens|B tokens|B calls|A OK|B OK|Send|Arrival|Poll|Used|B finish|
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
|[000](raw/000.json)|0|0|none|147|294|2|1|1|0.000|0.000|509.054|0|758.022|
|[000](raw/000.json)|0|0|h2|147|294|2|1|1|471.671|471.784|470.705|0|720.885|
|[000](raw/000.json)|0|0|udp|147|294|2|1|1|467.022|467.065|467.005|0|717.251|
|[001](raw/001.json)|1|0|none|147|306|2|1|1|0.000|0.000|659.383|0|909.012|
|[001](raw/001.json)|1|0|h2|147|206|2|1|1|474.923|475.029|660.435|1|818.642|
|[001](raw/001.json)|1|0|udp|147|206|2|1|1|470.530|470.594|659.249|1|817.778|
|[002](raw/002.json)|2|0|none|147|294|2|1|1|0.000|0.000|476.125|0|729.081|
|[002](raw/002.json)|2|0|h2|147|194|2|1|1|471.289|471.429|471.628|1|629.709|
|[002](raw/002.json)|2|0|udp|147|294|2|1|1|469.337|469.385|467.917|0|718.406|
|[003](raw/003.json)|3|0|none|147|306|2|1|1|0.000|0.000|659.476|0|910.028|
|[003](raw/003.json)|3|0|h2|147|206|2|1|1|476.385|476.507|665.934|1|826.886|
|[003](raw/003.json)|3|0|udp|147|206|2|1|1|470.978|471.056|660.088|1|817.806|
