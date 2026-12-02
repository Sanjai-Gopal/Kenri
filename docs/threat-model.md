# Kenri Threat Model (STRIDE)

| Threat | Example | Mitigation | Verification |
|---|---|---|---|
| **Spoofing** | Fake rulepack bundle served by compromised CDN | ECDSA P-256 signed `manifest.json`, build-time pinned public key, SHA-256 digest checks per rulepack | Bundle signature & digest unit tests |
| **Tampering** | PR silently lowers an income threshold | `rulepack-diff` PR comment showing who gains/loses eligibility, CODEOWNERS per jurisdiction, `rulepack-lint` citation check, `rulepack-test --mutate` | CI `rulepack-diff` + mutation gates |
| **Repudiation** | "The tool told me I was eligible" | `RulepackDigest` + `DecisionDigest` embedded in every `Decision`, status badges (`draft`/`reviewed`/`source-verified`), fixed i18n wording | Golden conformance tests + UI snapshot tests |
| **Information Disclosure** | Logs or third-party scripts capture PII | `next build` static export (`output: 'export'`), CSP `connect-src 'self'`, zero analytics, Tier 1 no-body-logging + canary redaction tests | Playwright zero-exfiltration network assertion |
| **Denial of Service** | Pathological expression or oversized payload | Non-Turing-complete DSL (no loops/recursion/regex), AST depth & fuel limits, API request size caps, Go native fuzzing | Fuzz targets + boundary tests |
| **Elevation of Privilege** | Malicious PDF template or SSRF in monitor | Tier 2 `--network none` + read-only root + path jail to `packages/form-templates/`; monitor host allowlist + post-DNS IP re-check | Sandbox & SSRF unit tests |
| **Contributor Abuse** | PR workflow runs untrusted code with write token | `pull_request_target` runs base-branch code only; `workflow_run` validates integer PR number; outside contributors require workflow approval | `wocs-guard.test.js` + repo settings |
