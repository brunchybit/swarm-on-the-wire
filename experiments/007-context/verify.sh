#!/bin/sh
set -eu
for d in calibration published; do
  sh ../001-broadcasts/check_revision.sh "$d/revision"
  grep -Fq "\"source_revision\":\"$(cat "$d/revision")\"" "$d/manifest.json"
  prefix=
  if [ "$d" = calibration ]; then
    prefix=cal-
    (cd "$d" && if command -v sha256sum >/dev/null; then sha256sum -c SHA256SUMS; else shasum -a 256 -c SHA256SUMS; fi)
  fi
  go run . "${prefix}report" "$d/raw" | diff -u "$d/evidence.md" -
  go run . "${prefix}csv" "$d/raw" | diff -u "$d/queries.csv" -
done
