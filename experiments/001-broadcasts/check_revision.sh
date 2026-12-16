#!/bin/sh
set -eu
rev=$(cat "$1")
if [ "${#rev}" -ne 40 ] || ! printf '%s\n' "$rev" | grep -Eq '^[0-9a-f]{40}$'; then
    echo "$1 must contain a full commit SHA" >&2
    exit 1
fi
if ! git merge-base --is-ancestor "$rev" HEAD; then
    echo "$1 references $rev outside the current history. Check out the full history." >&2
    exit 1
fi
