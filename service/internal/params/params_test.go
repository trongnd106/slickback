package params

import (
	"encoding/json"
	"testing"
)

func TestNormalizeClamping(t *testing.T) {
	var raw Raw
	if err := json.Unmarshal([]byte(`{"count": 999, "min_operands": 4, "max_operands": 1, "digits": [2, 9, 2], "prefer_op": "sub", "easy_to_hard": true}`), &raw); err != nil {
		t.Fatal(err)
	}
	p := raw.Normalize()
	if p.Count == nil || *p.Count != MaxCount {
		t.Errorf("count = %v, want %d", p.Count, MaxCount)
	}
	// min 4 stays 4, max 1 clamps up to 2, then the pair swaps to 2/4.
	if p.MinOperands == nil || p.MaxOperands == nil || *p.MinOperands != 2 || *p.MaxOperands != 4 {
		t.Errorf("operands = %v/%v, want 2/4 (swapped & clamped)", p.MinOperands, p.MaxOperands)
	}
	if len(p.Digits) != 1 || p.Digits[0] != 2 {
		t.Errorf("digits = %v", p.Digits)
	}
	if p.PreferOp != "sub" {
		t.Errorf("prefer_op = %q", p.PreferOp)
	}
	if p.EasyToHard == nil || !*p.EasyToHard {
		t.Errorf("easy_to_hard not set")
	}

	var empty Raw
	if err := json.Unmarshal([]byte(`{"count": "", "digits": "", "prefer_op": "bogus"}`), &empty); err != nil {
		t.Fatal(err)
	}
	if pe := empty.Normalize(); !pe.Empty() {
		t.Errorf("expected empty params, got %+v", pe)
	}
}

func TestNormalizeParity(t *testing.T) {
	var raw Raw
	_ = json.Unmarshal([]byte(`{"count": 0, "min_operands": 1, "max_operands": 9, "digits":[3,1,3,9], "prefer_op":"add", "easy_to_hard": true, "avoid_round_results": false}`), &raw)
	p := raw.Normalize()
	if p.Count == nil || *p.Count != 1 {
		t.Errorf("count = %v, want 1", p.Count)
	}
	if p.MinOperands == nil || p.MaxOperands == nil || *p.MinOperands != 2 || *p.MaxOperands != 5 {
		t.Errorf("operands = %v/%v", p.MinOperands, p.MaxOperands)
	}
	if len(p.Digits) != 2 || p.Digits[0] != 1 || p.Digits[1] != 3 {
		t.Errorf("digits = %v", p.Digits)
	}
	if p.PreferOp != "add" || p.EasyToHard == nil || !*p.EasyToHard || p.AvoidRoundResults == nil || *p.AvoidRoundResults {
		t.Errorf("flags: %+v", p)
	}

	var raw2 Raw
	_ = json.Unmarshal([]byte(`{"count": 2, "digits": "1,3"}`), &raw2)
	p2 := raw2.Normalize()
	if p2.Count == nil || *p2.Count != 2 || len(p2.Digits) != 2 || p2.Digits[0] != 1 || p2.Digits[1] != 3 {
		t.Errorf("string digits parse: %+v", p2)
	}
}
