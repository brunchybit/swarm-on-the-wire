#!/bin/sh
set -eu
for dir in calibration published replication replication-2; do
    sh ../001-broadcasts/check_revision.sh "$dir/revision"
    grep -Fq "\"source_revision\": \"$(cat "$dir/revision")\"" "$dir/manifest.json"
    (cd "$dir" && if command -v sha256sum >/dev/null; then sha256sum -c SHA256SUMS; else shasum -a 256 -c SHA256SUMS; fi)
    set -- "$dir/raw"
    if [ "$dir" = calibration ]; then
        set -- cal-report "$@"
        grep -qx 'GATE PASSED' "$dir/evidence.md"
    fi
    go run . "$@" | diff -u "$dir/evidence.md" -
done
cmp published/revision replication/revision
cmp published/revision replication-2/revision
