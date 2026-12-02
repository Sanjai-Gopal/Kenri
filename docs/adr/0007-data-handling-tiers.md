# ADR-0007: Three-Tier Data-Handling Architecture

**Date**: 2026-12-02
**Status**: accepted
**Deciders**: SynthReaper

## Context

Citizens need zero-PII local execution, while NGOs or partners integrating via backend systems may need a stateless API or sandboxed PDF worker when WASM is not feasible.

## Decision

Kenri defines three explicit data-handling tiers:
- **Tier 0 (Local, Default):** Browser WASM engine, IndexedDB vault, client-side PDF (`pdf-lib`). Server sees nothing.
- **Tier 1 (Stateless API, Opt-in):** Go `net/http` API, in-memory evaluation, zero request-body logging, redaction middleware.
- **Tier 2 (Packet Worker, Opt-in/Self-host):** Sandboxed worker with `--network none`, read-only root, and path-jailed templates.

## Alternatives Considered

### Alternative 1: API-first backend for all users
- **Pros**: Simpler client code.
- **Cons**: Forces citizens to trust a hosted server with PII.
- **Why not**: Violates Invariant I4.

## Consequences

### Positive
- Citizens never need a server; partners get a clean, auditable opt-in path.

### Negative
- Two packet-rendering paths (`pdf-lib` in TS, `pdfcpu` in Go) must share declarative `packages/form-templates/` mappings.

### Risks
- Accidental PII logging in Tier 1; mitigated by allowlisted structured log fields and canary redaction tests.
