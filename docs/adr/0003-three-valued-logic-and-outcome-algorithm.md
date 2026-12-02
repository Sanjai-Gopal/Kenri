# ADR-0003: Three-Valued (Kleene K3) Logic and Outcome Algorithm

**Date**: 2026-12-02
**Status**: accepted
**Deciders**: SynthReaper

## Context

Citizens often do not have every document or answer upfront. Defaulting missing values to `0` or `false` produces wrong eligibility answers; returning `needs_info` whenever *any* input is missing forces users to answer irrelevant questions even after a definite disqualification.

## Decision

Expressions evaluate under **three-valued Kleene logic (K3)**: `True`, `False`, `Unknown`. Missing inputs are `Unknown`. `False and Unknown = False` and `True or Unknown = True`. Outcomes follow: `not_in_force` -> `ineligible` (if any criterion definitely fails) -> `needs_info` (with minimal residual `missing_inputs`) -> `eligible`.

## Alternatives Considered

### Alternative 1: Two-valued logic with default values
- **Pros**: Simpler evaluator.
- **Cons**: Silently misclassifies missing income as `0` (false positive eligibility).
- **Why not**: Violates Invariant I6 and causes real harm.

## Consequences

### Positive
- Definite failures are never downgraded to "tell us more"; questionnaires stay minimal.

### Negative
- Requires partial evaluation and residual variable extraction.

### Risks
- Subtle K3 bugs; mitigated by property tests and conformance vectors.
