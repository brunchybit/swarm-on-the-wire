#!/bin/sh
set -eu
run=$1
go test ./...
printf '{"study":"005-selective","source_revision":"%s","started_utc":"%s","go":"%s","os":"%s","arch":"%s","workers":4,"seed_start":5001,"seed_end":5100,"update_bytes":[96,4,16,32],"report_bytes":5,"feedback_bytes":4,"delivery":"next poll","command":"go run . -selective <raw-directory>"}\n' \
    "$(cat "$run/revision")" "$(date -u +%FT%TZ)" "$(go env GOVERSION)" "$(go env GOOS)" "$(go env GOARCH)" > "$run/manifest.json"
go run . -selective "$run/raw"
go run ./experiments/005-selective "$run/raw" > "$run/evidence.tmp"
mv "$run/evidence.tmp" "$run/evidence.md"
cd "$run"
printf '%s\n' '# Local repeat' '[Study protocol](../../005-selective/README.md)' > README.md
if command -v sha256sum >/dev/null; then set -- sha256sum; else set -- shasum -a 256; fi
"$@" revision manifest.json evidence.md raw/*.jsonl > SHA256SUMS
sed '/^## Every observation/,$d' evidence.md
echo "Fresh report: $run/evidence.md"
