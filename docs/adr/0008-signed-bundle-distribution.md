# ADR-0008: Signed Per-Jurisdiction Rulepack Bundle Distribution

**Date**: 2026-12-02
**Status**: accepted
**Deciders**: SynthReaper

## Context

Loading all global rulepacks on initial page load bloats the PWA, and unsigned static files could be tampered with in transit or on CDNs.

## Decision

Rulepacks are packaged into **per-jurisdiction static bundles** (`manifest.json` listing each rulepack's SHA-256 digest). The manifest is signed with **ECDSA P-256**; the portal pins the public key at build time and verifies both the manifest signature and every rulepack digest before loading. Release artifacts are also signed with `cosign`.

## Alternatives Considered

### Alternative 1: Monolithic unsigned JSON bundle
- **Pros**: One fetch, no key management.
- **Cons**: Poor scaling across jurisdictions and vulnerable to silent bundle tampering.
- **Why not**: Violates security and performance budgets.

## Consequences

### Positive
- Fast first load (fetch only the user's jurisdiction) and end-to-end integrity verification.

### Negative
- Requires signing key rotation and build-time public key pinning procedures.

### Risks
- Key compromise; mitigated by CI-protected release signing and `cosign` provenance.
