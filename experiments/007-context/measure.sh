#!/bin/sh
set -eu
run=$1
study=./experiments/007-context
go test "$study"
printf '{"study":"007-context","stage":"controlled-replay","source_revision":"%s","started_utc":"%s","go":"%s","os":"%s","arch":"%s","first_seed":70101,"streams":32,"rates":[2,4,8],"ticks":112,"loads":["steady","burst"],"command":"go run ./experiments/007-context collect raw"}\n' \
 "$(cat "$run/revision")" "$(date -u +%FT%TZ)" "$(go env GOVERSION)" "$(go env GOOS)" "$(go env GOARCH)" > "$run/manifest.json"
go run "$study" collect "$run/raw"
go run "$study" csv "$run/raw" > "$run/queries.csv"
go run "$study" report "$run/raw" > "$run/evidence.md"
cd "$run"
printf '%s\n' '# Context replay' '[Protocol](../../007-context/replay.md)' > README.md
if command -v sha256sum >/dev/null; then set -- sha256sum; else set -- shasum -a 256; fi
"$@" revision manifest.json evidence.md queries.csv raw/*.jsonl > SHA256SUMS
sed '/^## Every observation/,$d' evidence.md
