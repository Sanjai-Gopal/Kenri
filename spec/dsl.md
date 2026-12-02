# Kenri Rulepack DSL Specification (v1)

## 1. Overview
A rulepack is a declarative YAML document describing eligibility criteria, typed inputs, effective-dated parameters, derived values, official citations, and boundary tests for a single scheme version.

## 2. Criterion Kinds
- `require`: `when` must be `True`; if `False`, outcome is `ineligible`.
- `exclude`: `when` must be `False`; if `True`, outcome is `ineligible`.
- `verify`: Authority-verified check (e.g., certificate); never decides outcome, always surfaced to the user.

## 3. Types
`bool`, `int`, `decimal` (fixed-point), `money` (`int64` minor units + currency), `date` (`YYYY-MM-DD`), `enum`, `string`, `list<person>`.

## 4. Expression Language
Non-Turing-complete by construction: literals, identifiers, comparisons (`== != < <= > >=`), `in`, `and`, `or`, `not`, `+ - * /`, and whitelisted functions (`years_between`, `months_between`, `between`, `min`, `max`, `is_set`, `any`, `all`, `count`, `sum`).

## 5. Three-Valued Evaluation (Kleene K3)
Missing inputs evaluate to `Unknown` (`Tri = 2`).
- `False and Unknown = False`
- `True or Unknown = True`
- `not Unknown = Unknown`

Outcome order:
1. `as_of` outside `effective` interval -> `not_in_force`
2. Any `require` is `False` or `exclude` is `True` -> `ineligible`
3. Else any `require`/`exclude` is `Unknown` -> `needs_info` (with minimal residual `missing_inputs`)
4. Else -> `eligible`
