package curriculum

import "testing"

// Rule tables: parity with the canonical SKILL.md values.
func TestClassifyMatchesTables(t *testing.T) {
	cases := []struct {
		op   byte
		x, b int
		tech string
		les  int
	}{
		{'+', 9, 1, "BL", 1},
		{'+', 4, 1, "BN", 1},
		{'+', 0, 1, "KCT", 1},
		{'+', 5, 6, "MIX", 19},
		{'+', 5, 9, "MIX", 22},
		{'-', 0, 1, "BL", 10},
		{'-', 5, 1, "BN", 10},
		{'-', 9, 1, "KCT", 10},
		{'-', 4, 9, "MIX", 26},
	}
	for _, c := range cases {
		tech, les, ok := Classify(c.op, c.x, c.b)
		if !ok || tech != c.tech || les != c.les {
			t.Errorf("Classify(%c,%d,%d) = %q,%d,%v; want %q,%d", c.op, c.x, c.b, tech, les, ok, c.tech, c.les)
		}
	}
}

// Full parity table generated from the canonical SKILL.md tables (op, b, x -> technique, lesson).
type classRow struct {
	op   byte
	b, x int
	tech string
	les  int
}

var parityTable = []classRow{
	{'+', 1, 0, "KCT", 1},
	{'+', 1, 1, "KCT", 1},
	{'+', 1, 2, "KCT", 1},
	{'+', 1, 3, "KCT", 1},
	{'+', 1, 4, "BN", 1},
	{'+', 1, 5, "KCT", 1},
	{'+', 1, 6, "KCT", 1},
	{'+', 1, 7, "KCT", 1},
	{'+', 1, 8, "KCT", 1},
	{'+', 1, 9, "BL", 1},
	{'+', 2, 0, "KCT", 2},
	{'+', 2, 1, "KCT", 2},
	{'+', 2, 2, "KCT", 2},
	{'+', 2, 3, "BN", 2},
	{'+', 2, 4, "BN", 2},
	{'+', 2, 5, "KCT", 2},
	{'+', 2, 6, "KCT", 2},
	{'+', 2, 7, "KCT", 2},
	{'+', 2, 8, "BL", 2},
	{'+', 2, 9, "BL", 2},
	{'+', 3, 0, "KCT", 3},
	{'+', 3, 1, "KCT", 3},
	{'+', 3, 2, "BN", 3},
	{'+', 3, 3, "BN", 3},
	{'+', 3, 4, "BN", 3},
	{'+', 3, 5, "KCT", 3},
	{'+', 3, 6, "KCT", 3},
	{'+', 3, 7, "BL", 3},
	{'+', 3, 8, "BL", 3},
	{'+', 3, 9, "BL", 3},
	{'+', 4, 0, "KCT", 4},
	{'+', 4, 1, "BN", 4},
	{'+', 4, 2, "BN", 4},
	{'+', 4, 3, "BN", 4},
	{'+', 4, 4, "BN", 4},
	{'+', 4, 5, "KCT", 4},
	{'+', 4, 6, "BL", 4},
	{'+', 4, 7, "BL", 4},
	{'+', 4, 8, "BL", 4},
	{'+', 4, 9, "BL", 4},
	{'+', 5, 0, "KCT", 5},
	{'+', 5, 1, "KCT", 5},
	{'+', 5, 2, "KCT", 5},
	{'+', 5, 3, "KCT", 5},
	{'+', 5, 4, "KCT", 5},
	{'+', 5, 5, "BL", 5},
	{'+', 5, 6, "BL", 5},
	{'+', 5, 7, "BL", 5},
	{'+', 5, 8, "BL", 5},
	{'+', 5, 9, "BL", 5},
	{'+', 6, 0, "KCT", 6},
	{'+', 6, 1, "KCT", 6},
	{'+', 6, 2, "KCT", 6},
	{'+', 6, 3, "KCT", 6},
	{'+', 6, 4, "BL", 6},
	{'+', 6, 5, "MIX", 19},
	{'+', 6, 6, "MIX", 19},
	{'+', 6, 7, "MIX", 19},
	{'+', 6, 8, "MIX", 19},
	{'+', 6, 9, "BL", 6},
	{'+', 7, 0, "KCT", 7},
	{'+', 7, 1, "KCT", 7},
	{'+', 7, 2, "KCT", 7},
	{'+', 7, 3, "BL", 7},
	{'+', 7, 4, "BL", 7},
	{'+', 7, 5, "MIX", 20},
	{'+', 7, 6, "MIX", 20},
	{'+', 7, 7, "MIX", 20},
	{'+', 7, 8, "BL", 7},
	{'+', 7, 9, "BL", 7},
	{'+', 8, 0, "KCT", 8},
	{'+', 8, 1, "KCT", 8},
	{'+', 8, 2, "BL", 8},
	{'+', 8, 3, "BL", 8},
	{'+', 8, 4, "BL", 8},
	{'+', 8, 5, "MIX", 21},
	{'+', 8, 6, "MIX", 21},
	{'+', 8, 7, "BL", 8},
	{'+', 8, 8, "BL", 8},
	{'+', 8, 9, "BL", 8},
	{'+', 9, 0, "KCT", 9},
	{'+', 9, 1, "BL", 9},
	{'+', 9, 2, "BL", 9},
	{'+', 9, 3, "BL", 9},
	{'+', 9, 4, "BL", 9},
	{'+', 9, 5, "MIX", 22},
	{'+', 9, 6, "BL", 9},
	{'+', 9, 7, "BL", 9},
	{'+', 9, 8, "BL", 9},
	{'+', 9, 9, "BL", 9},
	{'-', 1, 0, "BL", 10},
	{'-', 1, 1, "KCT", 10},
	{'-', 1, 2, "KCT", 10},
	{'-', 1, 3, "KCT", 10},
	{'-', 1, 4, "KCT", 10},
	{'-', 1, 5, "BN", 10},
	{'-', 1, 6, "KCT", 10},
	{'-', 1, 7, "KCT", 10},
	{'-', 1, 8, "KCT", 10},
	{'-', 1, 9, "KCT", 10},
	{'-', 2, 0, "", 0},
	{'-', 2, 1, "BL", 11},
	{'-', 2, 2, "KCT", 11},
	{'-', 2, 3, "KCT", 11},
	{'-', 2, 4, "KCT", 11},
	{'-', 2, 5, "BN", 11},
	{'-', 2, 6, "BN", 11},
	{'-', 2, 7, "KCT", 11},
	{'-', 2, 8, "KCT", 11},
	{'-', 2, 9, "KCT", 11},
	{'-', 3, 0, "BL", 12},
	{'-', 3, 1, "BL", 12},
	{'-', 3, 2, "BL", 12},
	{'-', 3, 3, "KCT", 12},
	{'-', 3, 4, "KCT", 12},
	{'-', 3, 5, "BN", 12},
	{'-', 3, 6, "BN", 12},
	{'-', 3, 7, "BN", 12},
	{'-', 3, 8, "KCT", 12},
	{'-', 3, 9, "KCT", 12},
	{'-', 4, 0, "BL", 13},
	{'-', 4, 1, "BL", 13},
	{'-', 4, 2, "BL", 13},
	{'-', 4, 3, "BL", 13},
	{'-', 4, 4, "KCT", 13},
	{'-', 4, 5, "BN", 13},
	{'-', 4, 6, "BN", 13},
	{'-', 4, 7, "BN", 13},
	{'-', 4, 8, "BN", 13},
	{'-', 4, 9, "KCT", 13},
	{'-', 5, 0, "BL", 14},
	{'-', 5, 1, "BL", 14},
	{'-', 5, 2, "BL", 14},
	{'-', 5, 3, "BL", 14},
	{'-', 5, 4, "BL", 14},
	{'-', 5, 5, "KCT", 14},
	{'-', 5, 6, "KCT", 14},
	{'-', 5, 7, "KCT", 14},
	{'-', 5, 8, "KCT", 14},
	{'-', 5, 9, "KCT", 14},
	{'-', 6, 0, "BL", 15},
	{'-', 6, 1, "MIX", 23},
	{'-', 6, 2, "MIX", 23},
	{'-', 6, 3, "MIX", 23},
	{'-', 6, 4, "MIX", 23},
	{'-', 6, 5, "BL", 15},
	{'-', 6, 6, "KCT", 15},
	{'-', 6, 7, "KCT", 15},
	{'-', 6, 8, "KCT", 15},
	{'-', 6, 9, "KCT", 15},
	{'-', 7, 0, "BL", 16},
	{'-', 7, 1, "BL", 16},
	{'-', 7, 2, "MIX", 24},
	{'-', 7, 3, "MIX", 24},
	{'-', 7, 4, "MIX", 24},
	{'-', 7, 5, "BL", 16},
	{'-', 7, 6, "BL", 16},
	{'-', 7, 7, "KCT", 16},
	{'-', 7, 8, "KCT", 16},
	{'-', 7, 9, "KCT", 16},
	{'-', 8, 0, "BL", 17},
	{'-', 8, 1, "BL", 17},
	{'-', 8, 2, "BL", 17},
	{'-', 8, 3, "MIX", 25},
	{'-', 8, 4, "MIX", 25},
	{'-', 8, 5, "BL", 17},
	{'-', 8, 6, "BL", 17},
	{'-', 8, 7, "BL", 17},
	{'-', 8, 8, "KCT", 17},
	{'-', 8, 9, "KCT", 17},
	{'-', 9, 0, "BL", 18},
	{'-', 9, 1, "BL", 18},
	{'-', 9, 2, "BL", 18},
	{'-', 9, 3, "BL", 18},
	{'-', 9, 4, "MIX", 26},
	{'-', 9, 5, "BL", 18},
	{'-', 9, 6, "BL", 18},
	{'-', 9, 7, "BL", 18},
	{'-', 9, 8, "BL", 18},
	{'-', 9, 9, "KCT", 18},
}

func TestClassifyFullParity(t *testing.T) {
	if len(parityTable) != 180 {
		t.Fatalf("expected 180 rows, got %d", len(parityTable))
	}
	for _, r := range parityTable {
		tech, les, ok := Classify(r.op, r.x, r.b)
		if r.tech == "" {
			if ok {
				t.Errorf("Classify(%c,%d,%d) should be absent, got %q,%d", r.op, r.x, r.b, tech, les)
			}
			continue
		}
		if !ok || tech != r.tech || les != r.les {
			t.Errorf("Classify(%c,%d,%d) = %q,%d,%v; want %q,%d", r.op, r.x, r.b, tech, les, ok, r.tech, r.les)
		}
	}
}

func TestUnknownPairReturnsNone(t *testing.T) {
	if _, _, ok := Classify('-', 0, 2); ok {
		t.Fatal("subtraction (x=0,b=2) is not a curriculum rule")
	}
}

func TestAtomCountsParity(t *testing.T) {
	want := map[int]int{1: 10, 2: 10, 3: 10, 4: 10, 5: 10, 6: 6, 7: 7, 8: 8, 9: 9,
		10: 10, 11: 9, 12: 10, 13: 10, 14: 10, 15: 6, 16: 7, 17: 8, 18: 9,
		19: 4, 20: 3, 21: 2, 22: 1, 23: 4, 24: 3, 25: 2, 26: 1}
	total := 0
	for l := 1; l <= 26; l++ {
		if got := len(AtomsByLesson[l]); got != want[l] {
			t.Errorf("lesson %d: %d atoms, want %d", l, got, want[l])
		}
		total += len(AtomsByLesson[l])
	}
	if total != 179 || total != len(AllAtoms) {
		t.Errorf("atoms total = %d (all %d), want 179", total, len(AllAtoms))
	}
	add, sub := 0, 0
	for _, a := range AllAtoms {
		if a.Op == '+' {
			add++
		} else {
			sub++
		}
	}
	if add != 90 || sub != 89 {
		t.Errorf("add=%d sub=%d, want 90/89", add, sub)
	}
}
