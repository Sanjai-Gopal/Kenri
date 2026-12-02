# ADR-0004: Non-Turing-Complete Expression DSL and Fixed-Point Types

**Date**: 2026-12-02
**Status**: accepted
**Deciders**: SynthReaper

## Context

Rulepack criteria must be safe to evaluate on untrusted/community-contributed rules without infinite loops, floating-point rounding errors, or currency mismatches.

## Decision

The rulepack expression language is **non-Turing-complete by construction**: no user-defined functions, no loops, no I/O, no regex, plus depth/node limits and an evaluation fuel counter. Numeric types use fixed-point `decimal` and `money` (`int64` minor units + ISO currency), never IEEE-754 floats.

## Alternatives Considered

### Alternative 1: Embedded Lua / JavaScript / Starlark
- **Pros**: Expressive general-purpose scripting.
- **Cons**: Harder to statically type-check, extract residual `missing_inputs`, or bound execution time safely.
- **Why not**: Breaks static analysis, mutation testing, and K3 partial evaluation.

## Consequences

### Positive
- Bounded execution time, deterministic rounding, and static type safety in `rulepack-lint`.

### Negative
- Complex legal formulas must be expressed via whitelisted built-ins (`years_between`, `between`, `sum`, etc.).

### Risks
- Parser bugs on malformed YAML expressions; mitigated by continuous Go native fuzzing.
