# WOCS Labeling Rubric

Difficulty labels reflect **the work required**, never the contributor:

| Label | Scope | Examples |
|---|---|---|
| `difficulty/beginner` | Docs, typos, small synthetic test additions, single-key translations | Fix tutorial gaps; add 3 boundary tests; translate `reason_key` strings |
| `difficulty/intermediate` | Self-contained features, rulepacks with sources, endpoints, audits | New scheme rulepack; `rulepack-lint` check; Playwright network test; axe audit |
| `difficulty/advanced` | Core engine semantics, cryptography, fuzzing, WASM size/perf | K3 partial evaluator; counterfactual solver; vault + ECDSA P-256 receipts; signed bundles |

## Rules
- Every scored issue has **exactly one** `type/*`, **one** `area/*`, and **one** `difficulty/*` label.
- `difficulty/*` is applied **only by a write-access maintainer who is not the PR author** before assignment (`wocs-guard` enforces this).
- Maintainers and COI-register members (`.github/coi.json`) never carry the `wocs` label.
