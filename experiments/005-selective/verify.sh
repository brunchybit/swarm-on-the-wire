#!/bin/sh
set -eu
if [ ! -d replication ]; then sh ../001-broadcasts/check_revision.sh published/revision; exit 0; fi
cmp published/revision replication/revision
for dir in published replication
do
    sh ../001-broadcasts/check_revision.sh "$dir/revision"
    grep -Fq "\"source_revision\":\"$(cat "$dir/revision")\"" "$dir/manifest.json"
done
(cd replication && if command -v sha256sum >/dev/null; then sha256sum -c SHA256SUMS; else shasum -a 256 -c SHA256SUMS; fi)
go run . replication/raw | diff -u replication/evidence.md -
diff -r published/raw replication/raw
cmp published/evidence.md replication/evidence.md
