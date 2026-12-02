# Security Policy

## Reporting Vulnerabilities

Do **not** open public issues for security vulnerabilities. Use **GitHub Private Vulnerability Reporting** on `SynthReaper/Kenri` or contact the maintainers directly.

We aim to acknowledge reports within 48 hours and provide a remediation timeline within 5 business days.

## Security Guarantees

| Control | Implementation | Verification |
|---|---|---|
| **Zero-PII Default** | `apps/web` static export (`output: 'export'`), CSP `connect-src 'self'`, no third-party scripts | CSP headers + Playwright network assertions |
| **Vault & Receipts** | `AES-256-GCM` (96-bit random nonce), `PBKDF2-HMAC-SHA256` (>= 600k iterations), `ECDSA P-256` | Unit tests in `packages/consent` |
| **DSL Safety** | Non-Turing-complete AST, depth/fuel limits, fixed-point `int64` money | Go unit & fuzz tests |
| **Supply Chain** | Pinned Actions, `gitleaks`, `govulncheck`, `osv-scanner`, `cosign` provenance | `.github/workflows/security.yml` |

For the full STRIDE analysis, see [`docs/threat-model.md`](docs/threat-model.md).
