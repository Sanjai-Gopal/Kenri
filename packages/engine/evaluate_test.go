package engine

import "testing"

func sampleRulepack() *Rulepack {
	return &Rulepack{
		SchemaVersion: 1,
		ID:            "in.example.merit-scholarship",
		Version:       "0.2.0",
		Status:        "draft",
		Jurisdiction:  "IN",
		Authority:     "Example Education Board (synthetic)",
		Effective:     EffectiveInterval{From: "2026-04-01"},
		Inputs: []InputSpec{
			{ID: "dob", Type: "date"},
			{ID: "annual_family_income", Type: "money", Mutable: true},
			{ID: "enrolled", Type: "bool", Mutable: true},
		},
		Criteria: []Criterion{
			{ID: "income-cap", Kind: "exclude", When: "annual_family_income > income_cap", Source: "notif", Clause: "4(b)", ReasonKey: "r.income_above_cap"},
			{ID: "enrolled", Kind: "require", When: "enrolled", Source: "notif", Clause: "3(c)", ReasonKey: "r.not_enrolled"},
			{ID: "enrolment-certificate", Kind: "verify", TextKey: "v.enrolment_certificate", Source: "notif", Clause: "5(a)"},
		},
	}
}

func TestEvaluateOutcomesAndDeterminism(t *testing.T) {
	rp := sampleRulepack()

	d1, err := Evaluate(rp, Inputs{"dob": "2007-01-01", "annual_family_income": 800000, "enrolled": true}, "2026-06-01", Options{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d1.Outcome != OutcomeEligible {
		t.Fatalf("expected eligible, got %s", d1.Outcome)
	}
	if len(d1.Verify) != 1 {
		t.Fatalf("expected 1 verify item, got %d", len(d1.Verify))
	}

	// Byte-identical determinism check (Invariant I1)
	d2, _ := Evaluate(rp, Inputs{"enrolled": true, "annual_family_income": 800000, "dob": "2007-01-01"}, "2026-06-01", Options{})
	if d1.DecisionDigest != d2.DecisionDigest {
		t.Fatalf("decision digest not deterministic: %s vs %s", d1.DecisionDigest, d2.DecisionDigest)
	}

	// Over income cap -> ineligible
	dOver, _ := Evaluate(rp, Inputs{"dob": "2007-01-01", "annual_family_income": 800001, "enrolled": true}, "2026-06-01", Options{})
	if dOver.Outcome != OutcomeIneligible {
		t.Fatalf("expected ineligible, got %s", dOver.Outcome)
	}

	// Missing input -> needs_info
	dMissing, _ := Evaluate(rp, Inputs{"dob": "2007-01-01", "annual_family_income": 500000}, "2026-06-01", Options{})
	if dMissing.Outcome != OutcomeNeedsInfo {
		t.Fatalf("expected needs_info, got %s", dMissing.Outcome)
	}

	// Before effective date -> not_in_force
	dEarly, _ := Evaluate(rp, Inputs{"dob": "2007-01-01", "annual_family_income": 500000, "enrolled": true}, "2026-03-31", Options{})
	if dEarly.Outcome != OutcomeNotInForce {
		t.Fatalf("expected not_in_force, got %s", dEarly.Outcome)
	}
}
