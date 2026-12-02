# Kenri (権利)

[![License: Apache-2.0](https://img.shields.io/badge/code-Apache--2.0-1e1b19.svg)](LICENSE)
[![Data License: CC-BY-4.0](https://img.shields.io/badge/rulepacks-CC--BY--4.0-37613d.svg)](LICENSE-DATA)
[![Go](https://img.shields.io/badge/engine-Go%201.23%2B%20%2F%20WASM-00ADD8.svg)](packages/engine)
[![DCO](https://img.shields.io/badge/DCO-Signed--off--by-cb4914.svg)](CONTRIBUTING.md)

**Deterministic rules-as-code eligibility engine and local-first portal for public benefits, scholarships, and grants.**

Every decision is computed on the user's own device by default via WebAssembly, evaluated under three-valued Kleene logic ($K_3$), and traced back to the exact legal source and clause.

---

## Why Kenri Exists

Public-benefit eligibility rules live across gazette notifications, PDFs, and fragmented portals. Checking whether you qualify usually means uploading sensitive personal data to third-party servers and re-entering the same facts for every application.

Kenri separates **rule verification** from **data custody**:

- **Zero-PII by default (Tier 0):** The web portal is a static export (`output: 'export'`) with `connect-src 'self'`. Eligibility evaluation, encrypted local storage (`AES-256-GCM`), and application packet assembly run inside your browser.
- **Three-valued logic ($K_3$):** Missing inputs evaluate to `Unknown`—never `0` or `false`. A definite disqualification (`False and Unknown = False`) stops immediately instead of asking irrelevant follow-up questions.
- **Clause-level provenance:** Non-draft criteria require a `source` and `clause`. Every `Decision` embeds a `RulepackDigest` and `DecisionDigest` so results are reproducible and auditable.
- **No LLMs in the decision path:** Rule evaluation is 100% deterministic, bounded-time, and fixed-point (`money` uses `int64` minor units + ISO currency, never floats).

---

## Architecture

```mermaid
flowchart LR
    subgraph Device["User Device (Default — Tier 0)"]
        UI["Next.js Static PWA"]
        Vault["IndexedDB Vault (AES-256-GCM) + ECDSA P-256 Receipts"]
        WASM["Go Engine (WASM <= 1.2 MB brotli)"]
        UI --> Vault
        Vault --> WASM
    end

    subgraph Corpus["Signed Rulepack Registry"]
        YAML["rulepacks/ (YAML, CC-BY-4.0)"]
        Bundle["ECDSA P-256 Signed Bundles"]
        YAML --> Bundle
    end

    subgraph Optional["Opt-In Partner Services (Tier 1)"]
        API["Stateless Go API (Zero Body Logging)"]
    end

    Bundle --> WASM
    UI -.->|"opt-in only"| API
```

| Directory | Language | Purpose |
|---|---|---|
| [`spec/`](spec/dsl.md) | YAML / JSON | DSL specification, JSON Schemas, and conformance vectors |
| [`packages/engine/`](packages/engine/evaluate.go) | Go (+ WASM) | $K_3$ parser, evaluator, counterfactual hints, and digests |
| [`tools/`](tools/) | Go | `rulepack-lint`, `rulepack-test` (`--mutate`), `rulepack-diff`, `scheme-scaffold`, `bundle` |
| [`rulepacks/`](rulepacks/) | YAML | Versioned, source-cited scheme rules (`CC-BY-4.0`) |
| [`packages/consent/`](packages/consent/) | TypeScript | WebCrypto vault, ECDSA P-256 receipts, identifier guards |
| [`apps/web/`](apps/web/) | TypeScript | Static-exported Next.js PWA (`output: 'export'`, strict CSP) |
| [`apps/api/`](apps/api/) | Go / OpenAPI 3.1 | Optional stateless Tier 1 partner API |
| [`docs/`](docs/adr/README.md) | Markdown | ADRs (`0001`–`0010`), threat model, rulepack guide, WOCS policy |

---

## Quickstart

### Prerequisites
- **Go** `1.23+`
- **Node.js** `22+` (`pnpm` for `apps/web`)
- **Git** with DCO sign-off (`git commit -s`)

### Run Tests & Checks

```bash
# Run Go engine + CLI tests
go test -v -cover ./packages/engine/... ./tools/... ./apps/api/...

# Lint and boundary-test rulepacks
go run ./tools/rulepack-lint ./rulepacks
go run ./tools/rulepack-test --mutate ./rulepacks

# Build and budget-check the WASM binary (<= 1.2 MB brotli)
bash scripts/wasm-budget.sh

# Run WOCS guard unit tests
node --test .github/scripts/wocs-guard.test.js
```

---

## Rulepack Example

Rulepacks separate effective-dated `parameters` from `criteria` and include boundary `tests` so `rulepack-test --mutate` catches off-by-one regressions:

```yaml
schema_version: 1
id: in.example.merit-scholarship
version: 0.2.0
status: draft
jurisdiction: IN
effective: { from: 2026-04-01, to: null }
parameters:
  - id: income_cap
    type: money
    currency: INR
    values: [{ from: 2026-04-01, value: 800000 }]
    source: notif
    clause: "4(b)"
criteria:
  - id: income-cap
    kind: exclude
    when: "annual_family_income > income_cap"
    source: notif
    clause: "4(b)"
    reason_key: r.income_above_cap
tests:
  - name: at the cap is eligible
    as_of: 2026-06-01
    given: { dob: 2007-01-01, annual_family_income: 800000, enrolled: true }
    expect: eligible
  - name: one unit over is ineligible
    as_of: 2026-06-01
    given: { dob: 2007-01-01, annual_family_income: 800001, enrolled: true }
    expect: ineligible
```

---

## Contributing & WOCS

Kenri participates in **Winter of Code Social (WOCS)**. All contributors—including maintainers—work from forks, sign commits with `git commit -s`, and link issues with `Closes #N`.

- [Contributing Guide](CONTRIBUTING.md)
- [WOCS Participant Guide](docs/wocs/README.md) & [Labeling Rubric](docs/wocs/LABELING.md)
- [Architecture Decision Records](docs/adr/README.md)
- [Security & Threat Model](docs/threat-model.md)

## License

- Software and tooling: [Apache-2.0](LICENSE)
- Rulepack data and scheme metadata (`rulepacks/`): [CC-BY-4.0](LICENSE-DATA)
