#!/bin/sh
set -eu
run=$1
go test ./...
printf '{"study":"004-decisions","source_revision":"%s","started_utc":"%s","go":"%s","os":"%s","arch":"%s","workers":4,"seed_start":4001,"seed_end":4020,"pause_ms":[1,4],"hold_ms":[0,2],"blind_pause_ms":1,"transport":"tcp","repetitions":3,"command":"go run . -decisions <raw-directory>"}\n' \
    "$(cat "$run/revision")" "$(date -u +%FT%TZ)" "$(go env GOVERSION)" "$(go env GOOS)" "$(go env GOARCH)" > "$run/manifest.json"
go run . -decisions "$run/raw"
go run ./experiments/004-decisions "$run/raw" > "$run/evidence.tmp"
mv "$run/evidence.tmp" "$run/evidence.md"
cd "$run"
printf '%s\n' '# Local repeat' '[Study protocol](../../004-decisions/README.md)' > README.md
if command -v sha256sum >/dev/null; then set -- sha256sum; else set -- shasum -a 256; fi
"$@" revision manifest.json evidence.md raw/*.jsonl > SHA256SUMS
sed '/^## Every observation/,$d' evidence.md
echo "Fresh report: $run/evidence.md"
