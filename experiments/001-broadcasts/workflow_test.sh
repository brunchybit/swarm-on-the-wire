#!/bin/sh
# Check guardrails from a disposable repository so the developer's tree is untouched.
set -eu
here=$(cd "$(dirname "$0")" && pwd -P)
dir=$(mktemp -d)
cd "$dir"
git init -q
git -c user.name=Test -c user.email=test@example.invalid commit -qm initial --allow-empty
mkdir -p experiments/001-broadcasts
cd experiments/001-broadcasts
reject() {
    if sh "$here/run.sh" "$1" > "$dir/log" 2>&1; then exit 1; fi
    grep -F "$2" "$dir/log" || { cat "$dir/log"; exit 1; }
    test ! -d ../runs
}
touch untracked
reject collect 'clean working tree'
git add untracked
reject collect 'clean working tree'
mkdir published
echo HEAD > published/revision
reject rerun 'full commit SHA'
