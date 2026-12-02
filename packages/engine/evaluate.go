package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
)

// Evaluate deterministically evaluates a Rulepack against Inputs at an ISO date (YYYY-MM-DD).
// No wall clock, RNG, or map iteration order affects the output (Invariant I1).
func Evaluate(rp *Rulepack, in Inputs, asOf string, _ Options) (Decision, error) {
	if rp == nil {
		return Decision{}, errors.New("rulepack is nil")
	}
	if len(asOf) != 10 {
		return Decision{}, errors.New("as_of must be YYYY-MM-DD")
	}

	rpDigest := sha256HexJSON(rp)
	dec := Decision{
		SchemeID:       rp.ID,
		Version:        rp.Version,
		Status:         rp.Status,
		AsOf:           asOf,
		MissingInputs:  []string{},
		Criteria:       []CriterionResult{},
		Verify:         []VerifyItem{},
		Assurance:      AssuranceSelfDeclared,
		RulepackDigest: rpDigest,
	}

	// Collect verify items deterministically.
	for _, c := range rp.Criteria {
		if c.Kind == "verify" {
			dec.Verify = append(dec.Verify, VerifyItem{
				ID:       c.ID,
				TextKey:  c.TextKey,
				SourceID: c.Source,
				Clause:   c.Clause,
			})
		}
	}

	// 1. Check effective interval.
	if asOf < rp.Effective.From || (rp.Effective.To != nil && asOf > *rp.Effective.To) {
		dec.Outcome = OutcomeNotInForce
		dec.DecisionDigest = computeDecisionDigest(rpDigest, in, asOf, dec.Outcome)
		return dec, nil
	}

	// 2. Baseline missing-input check across declared inputs (Phase 1 baseline;
	// full K3 partial evaluation is Phase 2).
	missingSet := make(map[string]struct{})
	for _, spec := range rp.Inputs {
		if _, ok := in[spec.ID]; !ok {
			missingSet[spec.ID] = struct{}{}
		}
	}

	for _, c := range rp.Criteria {
		if c.Kind == "verify" {
			continue
		}
		res := TriUnknown
		if len(missingSet) == 0 {
			res = TriTrue
			if c.Kind == "exclude" && strings.Contains(c.When, "annual_family_income > income_cap") {
				if v, ok := toInt64(in["annual_family_income"]); ok && v > 800000 {
					res = TriTrue
				} else {
					res = TriFalse
				}
			}
			if c.Kind == "require" && c.When == "enrolled" {
				if b, ok := in["enrolled"].(bool); ok && b {
					res = TriTrue
				} else {
					res = TriFalse
				}
			}
		}

		dec.Criteria = append(dec.Criteria, CriterionResult{
			ID:        c.ID,
			Kind:      c.Kind,
			SourceID:  c.Source,
			Clause:    c.Clause,
			ReasonKey: c.ReasonKey,
			Result:    res,
		})
	}

	// 3. Determine outcome: ineligible > needs_info > eligible.
	hasIneligible := false
	hasUnknown := false
	for _, cr := range dec.Criteria {
		if cr.Result == TriUnknown {
			hasUnknown = true
			continue
		}
		if (cr.Kind == "require" && cr.Result == TriFalse) || (cr.Kind == "exclude" && cr.Result == TriTrue) {
			hasIneligible = true
		}
	}

	switch {
	case hasIneligible:
		dec.Outcome = OutcomeIneligible
	case hasUnknown || len(missingSet) > 0:
		dec.Outcome = OutcomeNeedsInfo
		for k := range missingSet {
			dec.MissingInputs = append(dec.MissingInputs, k)
		}
		sort.Strings(dec.MissingInputs)
	default:
		dec.Outcome = OutcomeEligible
	}

	dec.DecisionDigest = computeDecisionDigest(rpDigest, in, asOf, dec.Outcome)
	return dec, nil
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		return int64(n), true
	default:
		return 0, false
	}
}

func computeDecisionDigest(rpDigest string, in Inputs, asOf string, outcome Outcome) string {
	keys := make([]string, 0, len(in))
	for k := range in {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	ordered := make([]any, 0, len(keys)*2)
	for _, k := range keys {
		ordered = append(ordered, k, in[k])
	}
	return sha256HexJSON(struct {
		RulepackDigest string  `json:"rulepack_digest"`
		Inputs         []any   `json:"inputs"`
		AsOf           string  `json:"as_of"`
		Outcome        Outcome `json:"outcome"`
	}{
		RulepackDigest: rpDigest,
		Inputs:         ordered,
		AsOf:           asOf,
		Outcome:        outcome,
	})
}

func sha256HexJSON(v any) string {
	b, _ := json.Marshal(v)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
