#!/usr/bin/env bash
set -euo pipefail

OUT_WASM="packages/engine/cmd/wasm/kenri.wasm"
MAX_BROTLI_BYTES=$((1200 * 1024)) # 1.2 MB brotli budget (ADR-0001 / ADR-0002)

GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o "$OUT_WASM" ./packages/engine/cmd/wasm
RAW_BYTES=$(wc -c < "$OUT_WASM" | tr -d ' ')
echo "WASM raw size: ${RAW_BYTES} bytes"

if command -v brotli >/dev/null 2>&1; then
  brotli -f -q 11 "$OUT_WASM" -o "${OUT_WASM}.br"
  BR_BYTES=$(wc -c < "${OUT_WASM}.br" | tr -d ' ')
  echo "WASM brotli size: ${BR_BYTES} bytes (budget: ${MAX_BROTLI_BYTES} bytes)"
  if [ "$BR_BYTES" -gt "$MAX_BROTLI_BYTES" ]; then
    echo "ERROR: WASM brotli size ${BR_BYTES} exceeds budget ${MAX_BROTLI_BYTES}"
    exit 1
  fi
else
  echo "WARN: brotli not installed; skipping compressed budget check"
fi
