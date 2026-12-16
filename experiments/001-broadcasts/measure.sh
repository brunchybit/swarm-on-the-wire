#!/bin/sh
# Invoked from the root of an exported commit. Preserve partial runs on error.
set -eu
run=$1
study=experiments/001-broadcasts
go test ./...
set -- -workers 4 -seed 42 -pairs 20 -delay 1ms -loss 0.25
printf '{"study":"001-broadcasts","source_revision":"%s","started_utc":"%s","go":"%s","os":"%s","arch":"%s","repetitions":3,"command":"go run . %s"}\n' \
    "$(cat "$run/revision")" "$(date -u +%FT%TZ)" "$(go env GOVERSION)" "$(go env GOOS)" "$(go env GOARCH)" "$*" > "$run/manifest.json"
for i in 1 2 3
do
    echo "Collecting repetition $i of 3"
    go run . "$@" > "$run/raw/$i.jsonl"
done
go run "./$study" "$run/raw" > "$run/evidence.tmp"
mv "$run/evidence.tmp" "$run/evidence.md"
cd "$run"
printf '%s\n' '# Local replication' '[Study protocol](../../001-broadcasts/README.md) · [Run manifest](manifest.json)' > README.md
if command -v sha256sum >/dev/null; then set -- sha256sum; else set -- shasum -a 256; fi
"$@" revision manifest.json evidence.md raw/*.jsonl > SHA256SUMS
sed '/^## Every observation/,$d' evidence.md
echo "Fresh report: $run/evidence.md"
