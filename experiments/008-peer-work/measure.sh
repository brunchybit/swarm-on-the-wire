#!/bin/sh
set -eu
run=$1
stage=calibration
pids=""
cleanup() {
    for pid in $pids; do
        kill "$pid" 2>/dev/null || true
        wait "$pid" 2>/dev/null || true
    done
}
trap cleanup EXIT
trap 'exit 130' INT TERM HUP
go test ./experiments/008-peer-work
go build -o "$run/peer" ./experiments/008-peer-work
base="$HOME/.cache/swarm-on-the-wire"
server="$base/b12977/llama-b12977/llama-server"
binary=4f93ed7028b726f0df2db407d81621d939c7afff92625abd48ae1bba8f74bed6
url=https://huggingface.co/unsloth/Qwen3-4B-Instruct-2507-GGUF/resolve/a06e946bb6b655725eafa393f4a9745d460374c9/Qwen3-4B-Instruct-2507-Q4_K_M.gguf
model="$base/${url##*/}"
hash=3605803b982cb64aead44f6c1b2ae36e3acdb41d8e46c8a94c6533bc4c67e597
echo "$hash  $model" | shasum -a 256 -c -
echo "$binary  $server" | shasum -a 256 -c -
version=$("$server" --version 2>&1 | grep 'version:' | head -1)
set -- --host 127.0.0.1 --parallel 1 --ctx-size 4096 --no-cache-prompt --cache-ram 0 --slots --threads 4
jq -n --arg rev "$(cat "$run/revision")" --arg stage "$stage" --arg at "$(date -u +%FT%TZ)" \
    --arg go "$(go version)" --arg cpu "$(sysctl -n machdep.cpu.brand_string)" --arg ram "$(sysctl -n hw.memsize)" \
    --arg os "$(sw_vers -productVersion)" --arg build "$version" --arg flags "$*" --arg binary "$binary" \
    --arg url "$url" --arg hash "$hash" \
    '{study:"008-peer-work",stage:$stage,source_revision:$rev,started_utc:$at,go:$go,cpu:$cpu,ram_bytes:$ram,macOS:$os,
    runtime:$build,server_sha256:$binary,flags:$flags,ports:[18608,18609],model:$url,sha256:$hash,
    temperature:0,seed:6006,n_predict:32,cache_prompt:false,timeout_seconds:30,deadline_seconds:10,
    command:"make -C experiments collect STUDY=008-peer-work"}' > "$run/manifest.json"
for port in 18608 18609; do
    if curl -sS --max-time 2 "http://127.0.0.1:$port/health" >/dev/null 2>&1; then
        echo "Port $port busy" >&2
        exit 1
    fi
    "$server" -m "$model" "$@" --port "$port" > "$run/$port.log" 2>&1 &
    pid=$!
    pids="$pids $pid"
    i=0
    until curl -fsS --max-time 2 "http://127.0.0.1:$port/health" >/dev/null 2>&1; do
        i=$((i+1))
        if ! kill -0 "$pid" 2>/dev/null || [ "$i" -gt 90 ]; then tail -20 "$run/$port.log"; exit 1; fi
        sleep 1
    done
    kill -0 "$pid"
done
"$run/peer" calibrate "$run/raw"
"$run/peer" cal-report "$run/raw" > "$run/evidence.md"
cd "$run"
printf '%s\n' '# Peer lookup' '[Protocol](../../008-peer-work/README.md)' > README.md
shasum -a 256 revision manifest.json evidence.md raw/*.json > SHA256SUMS
sed '/^## Every observation/,$d' evidence.md
