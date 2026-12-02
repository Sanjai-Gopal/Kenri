# ADR-0005: Rulepack Lifecycle, Provenance, Effective-Dating, and Parameters

**Date**: 2026-12-02
**Status**: accepted
**Deciders**: SynthReaper

## Context

Government benefit thresholds change annually, and unverified rules can mislead citizens. Mixing annual thresholds into rule logic or treating draft rules as authoritative undermines trust.

## Decision

Rulepacks follow a four-stage status ladder (`draft` -> `reviewed` -> `source-verified` -> `deprecated`), require `source` + `clause` citations for all non-draft criteria, separate effective-dated `parameters` from rule logic, and enforce `review_due` staleness badges.

## Alternatives Considered

### Alternative 1: Unversioned rule files with inline constants
- **Pros**: Faster initial authoring.
- **Cons**: Breaks historical `as_of` evaluation and makes annual threshold updates risky.
- **Why not**: Violates auditability and Invariants I1–I3.

## Consequences

### Positive
- Every decision embeds `RulepackDigest` and `DecisionDigest`, and threshold updates are clean data diffs.

### Negative
- Requires `rulepack-lint` and `rulepack-diff` tooling to keep authoring ergonomic.

### Risks
- Stale rulepacks; mitigated by CI warnings and automatic stale badges past `review_due`.
