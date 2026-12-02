# Kenri — WOCS Project Submission Writeup

## Elevator Pitch
*Find out which benefits you qualify for, with every answer traced to the law. A rules-as-code engine that runs entirely in your browser.*

## The Problem
Billions of dollars in scholarships, grants, and welfare benefits go unclaimed because eligibility rules are buried in PDFs and government notifications, and citizens are forced to upload sensitive personal data to third-party portals just to check basic eligibility.

## What We Built
**Kenri** (権利) is a local-first rules-as-code eligibility engine (`Go` -> `WASM`) paired with a static-exported Next.js PWA (`output: 'export'`, strict CSP `connect-src 'self'`). Every evaluation is deterministic, uses three-valued Kleene (K3) logic so missing inputs never silently default to `0` or `false`, and returns clause-level citations plus counterfactual hints.

## Architecture
```mermaid
flowchart LR
    UI["Next.js Static PWA"] --> Vault["AES-256-GCM Vault + ECDSA P-256 Receipts"]
    Vault --> WASM["Kenri Go/WASM Engine"]
    Corpus["Signed YAML Rulepacks (CC-BY-4.0)"] --> WASM
    WASM --> Packet["Client-Side PDF + Checklist + .ics"]
```

## Tags & Maintainers
- **Repository:** `https://github.com/SynthReaper/Kenri`
- **Suggested Tags:** `Go`, `TypeScript`, `Web`, `Security`, `Data`
- **Maintainers:** `@SynthReaper` + 2 co-maintainers (see `MAINTAINERS.md`)
