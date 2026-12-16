#!/bin/sh
# Use the selected tree for the runner, study settings and analysis.
set -eu
case "${1:-}" in
    collect)
        rev=$(git rev-parse HEAD)
        status=$(git status --porcelain --untracked-files=all)
        if [ -n "$status" ]; then
            echo 'Collection requires a clean working tree, including the index and untracked files.' >&2
            exit 1
        fi ;;
    rerun)
        rev=$(cat published/revision)
        if ! printf '%s\n' "$rev" | grep -Eq '^[0-9a-f]{40}$'; then
            echo 'Expected a full commit SHA in published/revision.' >&2
            exit 1
        fi ;;
    *) echo 'Use collect or rerun.' >&2; exit 2 ;;
esac
git cat-file -e "$rev^{commit}" || { echo 'Use a full Git checkout.' >&2; exit 1; }
mkdir -p ../runs
study=$(basename "$(pwd)")
root=$(cd ../runs && pwd -P)
run=$(mktemp -d "$root/$study.XXXXXXXX")
echo "Replication directory: $run"
printf '%s\n' "$rev" > "$run/revision"
mkdir "$run/source" "$run/raw"
git -C ../.. archive "$rev" > "$run/source.tar"
tar -xf "$run/source.tar" -C "$run/source"
cd "$run/source"
export GOWORK=off GIT_CEILING_DIRECTORIES="$run"
sh "experiments/$study/measure.sh" "$run"
