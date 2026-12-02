# ADR-0010: Dual Licensing (Apache-2.0 Code, CC-BY-4.0 Data) and DCO

**Date**: 2026-12-02
**Status**: accepted
**Deciders**: SynthReaper

## Context

Kenri contains both software (engine, tools, portal, API) and curated legal-rule datasets (`rulepacks/`). Software and data have different reuse and attribution needs.

## Decision

All software is licensed under **Apache-2.0** (`LICENSE`), and all rulepack data under `rulepacks/` is licensed under **CC-BY-4.0** (`LICENSE-DATA`). All commits require a **Developer Certificate of Origin (DCO)** `Signed-off-by:` trailer, enforced in CI.

## Alternatives Considered

### Alternative 1: Single MIT/Apache-2.0 license with CLA
- **Pros**: One license file.
- **Cons**: CLAs add friction for open-source/WOCS contributors; Apache-2.0 is less standard for pure datasets than CC-BY-4.0.
- **Why not**: DCO + Apache-2.0/CC-BY-4.0 is frictionless and standard for civic-tech projects.

## Consequences

### Positive
- Clear patent grant on code and explicit attribution on curated rulepacks.

### Negative
- Contributors must use `git commit -s`.

### Risks
- Official government form PDFs may have restrictive reuse terms; mitigated by using field mappings instead of redistributing PDFs.
