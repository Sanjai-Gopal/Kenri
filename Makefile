.PHONY: setup verify test-guard test-go build-wasm

setup:
	@echo "==> Checking toolchain..."
	@command -v git >/dev/null 2>&1 || (echo "git is required" && exit 1)
	@command -v node >/dev/null 2>&1 || (echo "node is required" && exit 1)
	@command -v go >/dev/null 2>&1 && go version || echo "WARN: go not found in PATH"

verify:
	@bash scripts/verify.sh

test-guard:
	node --test .github/scripts/wocs-guard.test.js

test-go:
	go test -race -cover ./...

build-wasm:
	@bash scripts/wasm-budget.sh
