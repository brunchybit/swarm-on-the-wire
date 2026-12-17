#!/bin/sh
set -eu
mode=collect
pid=
if [ "$1" = --observe ]; then
    mode=observe
    echo "Starting live observation on localhost..."
    run=$(mktemp -d)
else
    run=$1
fi
cleanup() {
    if [ -n "${pid:-}" ]; then
        kill "$pid" 2>/dev/null || true
        wait "$pid" 2>/dev/null || true
    fi
    if [ "$mode" = observe ]; then
        rm -f "$run/calibrate" "$run/server.log"
        rmdir "$run"
    fi
}
trap cleanup EXIT
trap "exit 130" INT TERM HUP
study=experiments/006-calibration
if [ "$mode" = collect ]; then go test "./$study"; fi
go build -o "$run/calibrate" "./$study"
model="$HOME/.cache/swarm-on-the-wire/Qwen3-4B-Instruct-2507-Q4_K_M.gguf"
hash=3605803b982cb64aead44f6c1b2ae36e3acdb41d8e46c8a94c6533bc4c67e597
url=https://huggingface.co/unsloth/Qwen3-4B-Instruct-2507-GGUF/resolve/a06e946bb6b655725eafa393f4a9745d460374c9/Qwen3-4B-Instruct-2507-Q4_K_M.gguf
echo "$hash  $model" | shasum -a 256 -c -
version=$(llama-server --version 2>&1 | grep 'version:' | head -1)
case "$version" in *1579b0254*) ;; *) echo "Expected llama.cpp revision 1579b0254, got $version" >&2; exit 1;; esac
set -- --host 127.0.0.1 --port 18606 --parallel 1 --ctx-size 4096 --no-cache-prompt --cache-ram 0 --slots --threads 4
if [ "$mode" = collect ]; then
    jq -n --arg rev "$(cat "$run/revision")" --arg at "$(date -u +%FT%TZ)" --arg go "$(go version)" --arg cpu "$(sysctl -n machdep.cpu.brand_string)" --arg os "$(sw_vers -productVersion)" --arg build "$version" --arg flags "$*" --arg url "$url" --arg hash "$hash" '{study:"006-calibration",source_revision:$rev,started_utc:$at,go:$go,cpu:$cpu,macOS:$os,runtime:$build,flags:$flags,model:$url,sha256:$hash,temperature:0,seed:6006,n_predict:128,requests:25}' > "$run/manifest.json"
fi
if curl -sS --max-time 2 http://127.0.0.1:18606/health >/dev/null 2>&1; then echo "Port 18606 already in use" >&2; exit 1; fi
llama-server -m "$model" "$@" > "$run/server.log" 2>&1 &
pid=$!
i=0
until curl -fsS --max-time 2 http://127.0.0.1:18606/health >/dev/null 2>&1; do
 i=$((i+1))
 if ! kill -0 "$pid" 2>/dev/null || [ "$i" -gt 90 ]; then tail -20 "$run/server.log"; exit 1; fi
 sleep 1
done
kill -0 "$pid"
if [ "$mode" = observe ]; then
    "$run/calibrate" observe
    exit 0
fi
"$run/calibrate" collect "$run/raw"
"$run/calibrate" "$run/raw" > "$run/evidence.md"
cd "$run"
printf '%s\n' '# Calibration' '[Protocol](../../006-calibration/README.md)' > README.md
if command -v sha256sum >/dev/null; then set -- sha256sum; else set -- shasum -a 256; fi
"$@" revision manifest.json evidence.md raw/*.jsonl > SHA256SUMS
sed '/^## Every observation/,$d' evidence.md
