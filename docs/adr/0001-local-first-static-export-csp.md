# ADR-0001: Local-First Execution, Static Export, and Strict CSP

**Date**: 2026-12-02
**Status**: accepted
**Deciders**: SynthReaper

## Context

Citizens checking eligibility for benefits enter sensitive personal and financial details (income, age, category, enrollment). Sending this data to a central server creates privacy risk, compliance burden, and a single point of failure.

## Decision

The default `apps/web` portal is built with Next.js `output: 'export'` as a static PWA with no server runtime, strict Content Security Policy (`default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; connect-src 'self'`), self-hosted fonts, and zero third-party analytics. All eligibility evaluation, vault encryption, and packet generation run locally on the user's device.

## Alternatives Considered

### Alternative 1: Server-side Next.js evaluation API
- **Pros**: Smaller client bundle; easier PDF generation.
- **Cons**: Sends user PII over the network; requires hosting, privacy compliance, and trust in server operators.
- **Why not**: Violates Kenri's core local-first privacy guarantee (Invariant I4).

## Consequences

### Positive
- Zero PII leaves the device in the default build, verified by Playwright network assertions.
- Works offline as a PWA on low-end devices.

### Negative
- Initial JS (<= 170 KB gz) and lazy-loaded WASM (<= 1.2 MB br) budgets must be strictly gated in CI.

### Risks
- Low-end mobile devices may experience slower first WASM load; mitigated by lazy loading and per-jurisdiction bundles.
