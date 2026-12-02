# Governance

Kenri is maintained by the core team listed in [MAINTAINERS.md](MAINTAINERS.md).

## Architectural Decisions

Material design choices—language runtimes, DSL semantics, cryptography, data-handling tiers, and licensing—are documented as Architecture Decision Records in [`docs/adr/`](docs/adr/README.md).

## Branch Protection (`main`)

- Direct pushes and force pushes are disabled.
- Squash merges only; linear commit history required; auto-merge is disabled.
- Required checks: `verify-all`, `wocs-guard`, `dco`.
- Minimum 1 maintainer approval + `CODEOWNERS` review on the latest commit (stale approvals are dismissed on new pushes).
- **Conflict of Interest (COI):** Authors listed in [`.github/coi.json`](.github/coi.json) require **2 independent maintainer approvals** on the latest commit and are excluded from scored WOCS pools.
