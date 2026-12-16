#!/bin/sh
# Preserve partial output on failure. Each run has its own directory.
set -eu
cd "$(dirname "$0")"
here=$(pwd -P)
base=$(cat revision)
if ! git cat-file -e "$base^{commit}" 2>/dev/null; then
    echo "Missing pilot commit $base. Use a full Git checkout." >&2
    exit 1
fi
mkdir -p ../runs
root=$(cd ../runs && pwd -P)
run=$(mktemp -d "$root/001-broadcasts.XXXXXXXX")
echo "Replication directory: $run"
mkdir "$run/source" "$run/raw"
git -C ../.. archive "$base" go.mod main.go search.go search_test.go wire.go > "$run/source.tar"
tar -xf "$run/source.tar" -C "$run/source"
(
    cd "$run/source"
    # Apply against the extracted files without discovering the parent repository.
    export GIT_CEILING_DIRECTORIES="$run" GOWORK=off
    git apply "$here/changes.patch"
    go test ./...
    for i in 1 2 3
    do
        echo "Collecting repetition $i of 3"
        go run . -workers 4 -seed 42 -pairs 20 -delay 1ms -loss 0.25 > "$run/raw/$i.jsonl"
    done
)
go run . "$run/raw" > "$run/evidence.tmp"
mv "$run/evidence.tmp" "$run/evidence.md"
printf '%s\n' '# Local replication' '[Original protocol](../../001-broadcasts/README.md)' > "$run/README.md"
sed '/^## Every observation/,$d' "$run/evidence.md"
echo "Fresh report: $run/evidence.md"
