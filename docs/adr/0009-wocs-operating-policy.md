# ADR-0009: WOCS Operating Policy (Labels, Assignment, COI, AI)

**Date**: 2026-12-02
**Status**: accepted
**Deciders**: SynthReaper

## Context

Kenri participates in Winter of Code Social (WOCS), which enforces strict rules around fair issue access, honest difficulty labels, no auto-merge, and conflict-of-interest (COI) reviews.

## Decision

All WOCS rules are enforced in-repo via `.github/scripts/wocs-guard.js` (split across `pull_request_target` and `workflow_run` so untrusted PR code never runs with write permissions), `.github/coi.json`, public `docs/wocs/` policies, and branch protection with no admin bypass.

## Alternatives Considered

### Alternative 1: Manual maintainer checklist only
- **Pros**: No workflow maintenance.
- **Cons**: Easy to accidentally merge an unlinked PR, stale approval, or self-labeled difficulty issue.
- **Why not**: Automated guard provides defense-in-depth alongside repo settings.

## Consequences

### Positive
- Transparent, auditable compliance with WOCS guidelines.

### Negative
- Requires at least 3 write-access maintainers so COI PRs can receive 2 independent approvals.

### Risks
- Guard workflow misconfiguration; mitigated by 10+ unit tests in `wocs-guard.test.js`.
