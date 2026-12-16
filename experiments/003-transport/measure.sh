#!/bin/sh
set -eu
run=$1
go test ./...
printf '{"study":"003-transport","source_revision":"%s","started_utc":"%s","go":"%s","os":"%s","arch":"%s","workers":4,"seed_start":3001,"seed_end":3020,"intervals":[1,2,3,5,10,20],"delay_ms":1,"zero":false,"queue":"latest","paths":["h2","tcp","udp"],"frame_bytes":96,"simulated_loss":0,"commands":["go run . -transport 1","go run . -transport 2","go run . -transport 3"]}\n' \
    "$(cat "$run/revision")" "$(date -u +%FT%TZ)" "$(go env GOVERSION)" "$(go env GOOS)" "$(go env GOARCH)" > "$run/manifest.json"
for rep in 1 2 3
do
    echo "Collecting transport repetition $rep of 3"
    go run . -transport "$rep" > "$run/raw/$rep.jsonl"
done
go run ./experiments/003-transport "$run/raw" > "$run/evidence.tmp"
mv "$run/evidence.tmp" "$run/evidence.md"
cd "$run"
printf '%s\n' '# Local repeat' '[Study protocol](../../003-transport/README.md)' > README.md
if command -v sha256sum >/dev/null; then set -- sha256sum; else set -- shasum -a 256; fi
"$@" revision manifest.json evidence.md raw/*.jsonl > SHA256SUMS
sed '/^## Every observation/,$d' evidence.md
echo "Fresh report: $run/evidence.md"
