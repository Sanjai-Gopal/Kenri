# Rulepack Authoring Guide

Rulepacks live under `rulepacks/<jurisdiction>/<category>/<slug>/`:

```text
rulepacks/in/example/merit-scholarship/
├─ scheme.yaml   # Catalog metadata (multilingual names, URLs, benefit summary)
├─ OWNERS        # Named jurisdiction reviewers (feeds CODEOWNERS)
└─ 0.2.0.yaml    # Effective-dated criteria, parameters, and boundary tests
```

## Step-by-Step

1. **Scaffold the directory:**
   ```bash
   go run ./tools/scheme-scaffold in my-scheme
   ```
2. **Add `sources[]`:** Record the official notification URL, retrieval date, and `snapshot_sha256`.
3. **Define `inputs[]`:** Set `type` (`bool`, `int`, `decimal`, `money`, `date`, `enum`, `string`), `pii` (`none`, `personal`, `sensitive`), `mutable`, and `ask` i18n key.
4. **Extract thresholds into `parameters[]`:** Never hardcode annual caps inside `criteria[].when`. Give each parameter effective `{ from, value, source, clause }`.
5. **Write `criteria[]`:**
   - `require`: `when` must be `True` (else `ineligible`).
   - `exclude`: `when` must be `False` (if `True`, `ineligible`).
   - `verify`: Authority-checked document; never blocks eligibility, always shown to the user.
6. **Add boundary `tests[]`:** Include cases at `cap` (`eligible`) and `cap + 1` (`ineligible`), plus `needs_info` and `not_in_force` cases.
7. **Validate:**
   ```bash
   go run ./tools/rulepack-lint ./rulepacks
   go run ./tools/rulepack-test --mutate ./rulepacks
   ```
