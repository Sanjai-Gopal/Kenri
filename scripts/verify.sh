#!/usr/bin/env bash
set -euo pipefail

step() {
  local needs="$1" name="$2"
  shift 2
  if [ -e "$needs" ]; then
    echo "==> $name"
    "$@"
  else
    echo "--> skip $name ($needs not present yet)"
  fi
}

if command -v golangci-lint >/dev/null 2>&1; then
  step go.work "go lint" golangci-lint run ./...
else
  echo "--> skip go lint (golangci-lint not installed)"
fi

if command -v go >/dev/null 2>&1; then
  step go.work "go test" go test -race -cover ./...
  step packages/engine/cmd/wasm "wasm + budget" bash scripts/wasm-budget.sh
  step tools/rulepack-lint "rulepack lint" go run ./tools/rulepack-lint ./rulepacks
  step tools/rulepack-test "rulepack test" go run ./tools/rulepack-test ./rulepacks
else
  echo "--> skip go test / wasm / rulepack CLI (go not in PATH)"
fi

if command -v pnpm >/dev/null 2>&1; then
  step apps/web/package.json "web checks" pnpm --filter web lint test
else
  echo "--> skip web checks (pnpm not in PATH)"
fi

step apps/api/openapi.yaml "openapi check" bash scripts/oasdiff.sh
step .github/scripts/wocs-guard.test.js "guard tests" node --test .github/scripts/wocs-guard.test.js
