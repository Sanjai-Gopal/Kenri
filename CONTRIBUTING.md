# Contributing to Kenri

Thanks for helping build Kenri. Please read this guide and the [Code of Conduct](CODE_OF_CONDUCT.md) before opening an issue or pull request.

## Response & Review SLAs

- **Issue triage / first response:** within 48 hours
- **PR review:** within 5 days

## Development Workflow

1. **Work from a fork.** Everyone—including maintainers—opens PRs from a personal fork of `SynthReaper/Kenri`.
2. **Claim an issue first.** Comment on an open issue with your implementation plan and wait for a maintainer to assign it. Keep at most **one** active issue claimed at a time so the backlog stays fair.
3. **Sign off every commit (DCO).** Pass `-s` when committing:
   ```bash
   git commit -s -m "feat(engine): add between() builtin"
   ```
4. **Keep PRs focused.** Target ~400 changed lines or fewer. Larger refactors should be discussed in an issue or ADR first.
5. **Link the issue.** Include `Closes #<number>` in the PR description.
6. **Verify locally before pushing:**
   ```bash
   go test -cover ./...
   node --test .github/scripts/wocs-guard.test.js
   ```

## Rulepack Contributions

- Every criterion in a `reviewed` or `source-verified` rulepack must cite a verifiable `source` and `clause`.
- Include boundary tests at both `threshold` and `threshold + 1` (verified by `rulepack-test --mutate`).
- Never include real people's names, IDs, or personal data in tests or fixtures—synthetic data only.

## AI-Assisted Contributions

- Disclose AI tool usage honestly in the PR template checkbox.
- You are expected to understand and explain every line of code in your PR during review.
- **Rulepacks are legal fact:** AI-drafted rulepacks remain `status: draft` until a human reviewer verifies every clause against the archived source (`snapshot_sha256`).
