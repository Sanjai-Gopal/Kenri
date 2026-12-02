# ADR-0002: Go and TypeScript Only; Standard Go WASM with Size Gate

**Date**: 2026-12-02
**Status**: accepted
**Deciders**: SynthReaper

## Context

Kenri needs a single deterministic decision engine that runs both natively (CLI tools, optional Tier 1 API) and in the browser (Tier 0 PWA). Maintaining separate Rust and Go implementations creates drift and doubles contributor onboarding cost.

## Decision

Kenri standardizes on **Go + TypeScript only**. The decision engine and rulepack CLI tools are written in Go, compiled to standard Go WASM (`GOOS=js GOARCH=wasm`) with a strict CI size budget (`<= 1.2 MB` brotli).

## Alternatives Considered

### Alternative 1: Rust core + Go API
- **Pros**: Smaller WASM binary (~150 KB).
- **Cons**: Splits contributor skills across three languages and requires FFI/WASM glue between Go services and Rust core.
- **Why not**: Unnecessary complexity during WOCS; standard Go WASM is sufficient with lazy loading and brotli compression.

## Consequences

### Positive
- One engine codebase for CLI, API, and browser WASM, verified by shared conformance vectors.

### Negative
- Standard Go WASM binaries are larger than Rust/TinyGo.

### Risks
- Binary growth exceeding 1.2 MB brotli; mitigated by `scripts/wasm-budget.sh` in CI and revisiting TinyGo if the budget fails.
