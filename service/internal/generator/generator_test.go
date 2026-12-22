package generator

import (
	"strings"
	"testing"

	"bsmart/service/internal/curriculum"
	"bsmart/service/internal/notes"
	"bsmart/service/internal/params"
	"bsmart/service/internal/validator"
)

var scopes = []curriculum.Scope{
	curriculum.ScopeFromUpto(1), curriculum.ScopeFromUpto(5), curriculum.ScopeFromUpto(9), curriculum.ScopeFromUpto(10),
	curriculum.ScopeFromUpto(12), curriculum.ScopeFromUpto(18), curriculum.ScopeFromUpto(25), curriculum.ScopeFromUpto(26),
	curriculum.ScopeFromRange(1, 9), curriculum.ScopeFromRange(10, 15), curriculum.ScopeFromRange(19, 22), curriculum.ScopeFromRange(23, 26),
}

func TestGeneratedWorksheetPassesChecklist(t *testing.T) {
	for _, scope := range scopes {
		result := Generate(scope, 1234, notes.Options{})
		if len(result.Issues) != 0 {
			t.Errorf("%s: issues %v", scope.Label(), result.Issues)
		}
		check := validator.CheckWorksheet(result.Problems, scope, true, validator.ExpectedCount)
		if !check.Okay {
			t.Errorf("%s: check issues %v", scope.Label(), check.Issues)
		}
		if len(result.Problems) != 20 {
			t.Errorf("%s: %d problems, want 20", scope.Label(), len(result.Problems))
		}
	}
}

func scopeOps(scope curriculum.Scope) map[string]bool {
	ops := map[string]bool{}
	for _, lesson := range scope.Lessons() {
		if lesson <= 9 || (lesson >= 19 && lesson <= 22) {
			ops["+"] = true
		} else if (lesson >= 10 && lesson <= 18) || (lesson >= 23 && lesson <= 26) {
			ops["-"] = true
		}
	}
	return ops
}

func TestOperatorsMatchScope(t *testing.T) {
	for _, scope := range scopes {
		result := Generate(scope, 7, notes.Options{})
		ops := map[string]bool{}
		for _, p := range result.Problems {
			for _, op := range p.Ops {
				ops[op] = true
			}
		}
		expected := scopeOps(scope)
		if scope.End < 10 {
			expected = map[string]bool{"+": true}
		}
		if len(ops) != len(expected) {
			t.Errorf("%s: ops %v want %v", scope.Label(), ops, expected)
		}
		for op := range expected {
			if !ops[op] {
				t.Errorf("%s: missing op %s (got %v)", scope.Label(), op, ops)
			}
		}
	}
}

func TestProblemShapeConstraints(t *testing.T) {
	scope := curriculum.ScopeFromUpto(15)
	result := Generate(scope, 42, notes.Options{})
	keys := map[string]bool{}
	for _, p := range result.Problems {
		if len(p.Numbers) < 2 || len(p.Numbers) > 5 {
			t.Errorf("bad operand count: %v", p.Numbers)
		}
		digits := validator.DigitsCount(p.Numbers[0])
		for _, n := range p.Numbers {
			if d := validator.DigitsCount(n); d < 1 || d > 3 {
				t.Errorf("bad digit count %d", d)
			} else if d != digits {
				t.Errorf("mixed digit counts in %v", p.Numbers)
			}
		}
		if !(p.FinalResult > 0 && p.FinalResult < 1000) {
			t.Errorf("final result out of range: %d", p.FinalResult)
		}
		k := ProblemKey(p.Numbers, p.Ops)
		if keys[k] {
			t.Errorf("duplicate problem %s", p.Problem)
		}
		keys[k] = true
	}
}

func TestResultsAreCorrect(t *testing.T) {
	scope := curriculum.ScopeFromUpto(26)
	result := Generate(scope, 99, notes.Options{})
	for _, p := range result.Problems {
		acc := p.Numbers[0]
		for i, op := range p.Ops {
			if op == "+" {
				acc += p.Numbers[i+1]
			} else {
				acc -= p.Numbers[i+1]
			}
			if acc < 0 {
				t.Errorf("negative intermediate in %s", p.Problem)
			}
		}
		if acc != p.FinalResult {
			t.Errorf("%s: computed %d, stored %d", p.Problem, acc, p.FinalResult)
		}
	}
}

func TestPreferAddBiasIsApplied(t *testing.T) {
	scope := curriculum.ScopeFromUpto(12)
	plain := Generate(scope, 21, notes.Options{})
	add := Generate(scope, 21, notes.Parse("ưu tiên phép cộng"))
	plainPlus, addPlus := 0, 0
	for _, p := range plain.Problems {
		if p.Ops[0] == "+" {
			plainPlus++
		}
	}
	for _, p := range add.Problems {
		if p.Ops[0] == "+" {
			addPlus++
		}
	}
	if addPlus < plainPlus {
		t.Errorf("prefer add reduced first-plus count: %d < %d", addPlus, plainPlus)
	}
	if addPlus < 12 {
		t.Errorf("prefer add: only %d first-plus problems, want >= 12", addPlus)
	}
}

func TestEasyToHardOrdersProblems(t *testing.T) {
	scope := curriculum.ScopeFromUpto(12)
	result := Generate(scope, 31, notes.Parse("câu khó dần về cuối"))
	prev := -1.0
	for _, p := range result.Problems {
		k := difficultyKey(p)
		if k < prev {
			t.Errorf("not sorted: %v then %v", prev, k)
		}
		prev = k
	}
}

func TestDigitRestrictionRespectedWhenCoverageAllows(t *testing.T) {
	scope := curriculum.ScopeFromUpto(12)
	result := Generate(scope, 5, notes.Parse("chỉ dùng số có 2 chữ số"))
	if len(result.Issues) != 0 {
		t.Fatal(result.Issues)
	}
	for _, p := range result.Problems {
		if p.NumDigits != 2 {
			t.Errorf("num_digits = %d, want 2", p.NumDigits)
		}
	}
}

func TestAvoidRoundResults(t *testing.T) {
	scope := curriculum.ScopeFromUpto(12)
	result := Generate(scope, 9, notes.Parse("tránh số tròn chục"))
	if len(result.Issues) != 0 {
		t.Fatal(result.Issues)
	}
	for _, p := range result.Problems {
		if p.FinalResult%10 == 0 {
			t.Errorf("final result %d is round in %s", p.FinalResult, p.Problem)
		}
		for _, s := range p.Steps {
			if s.R%10 == 0 {
				t.Errorf("step result %d is round in %s", s.R, p.Problem)
			}
		}
	}
}

func TestNarrowNoteIsRelaxedOnlyWhenNeededForFullCoverage(t *testing.T) {
	scope := curriculum.ScopeFromUpto(26)
	result := Generate(scope, 123, notes.Parse("chỉ 2-3 chữ số, tối đa 3 toán hạng"))
	if len(result.Issues) != 0 {
		t.Fatal(result.Issues)
	}
	lessons := map[int]bool{}
	for _, p := range result.Problems {
		for _, l := range p.LessonsUsed {
			lessons[l] = true
		}
	}
	if len(lessons) != 26 {
		t.Errorf("covered %d lessons, want 26", len(lessons))
	}
}

func TestN10HasNoSubtractionAndNote(t *testing.T) {
	scope := curriculum.ScopeFromUpto(5)
	result := Generate(scope, 55, notes.Options{})
	if len(result.Notes) == 0 || !strings.Contains(result.Notes[0], "chưa học phép trừ") {
		t.Errorf("expected no-subtraction note, got %v", result.Notes)
	}
	for _, p := range result.Problems {
		for _, op := range p.Ops {
			if op == "-" {
				t.Errorf("subtraction in N<10 worksheet: %s", p.Problem)
			}
		}
	}
}

func TestCustomCount(t *testing.T) {
	scope := curriculum.ScopeFromUpto(12)
	c := 15
	result := Generate(scope, 77, notes.ApplyParams(notes.Options{}, params.Params{Count: &c}))
	if len(result.Issues) != 0 {
		t.Fatal(result.Issues)
	}
	if len(result.Problems) != 15 {
		t.Errorf("got %d problems, want 15", len(result.Problems))
	}
	if check := validator.CheckWorksheet(result.Problems, scope, true, 15); !check.Okay {
		t.Errorf("check failed: %v", check.Issues)
	}
}

func TestFullCoverageAcrossManySeeds(t *testing.T) {
	scope := curriculum.ScopeFromUpto(26)
	for seed := int64(1); seed <= 30; seed++ {
		result := Generate(scope, seed*7919+31, notes.Options{})
		if len(result.Issues) != 0 {
			t.Fatalf("seed %d: issues %v", seed, result.Issues)
		}
		if len(result.Problems) != params.DefaultCount {
			t.Fatalf("seed %d: %d problems", seed, len(result.Problems))
		}
	}
}

func TestOneDigitRequestWithSubtractionInScopeIsExplained(t *testing.T) {
	// SKILL.md §1.1: contradictory params → follow the curriculum rule and
	// tell the teacher clearly.
	scope := curriculum.ScopeFromUpto(12)
	for _, opts := range []notes.Options{
		notes.ApplyParams(notes.Options{}, params.Params{Digits: []int{1}}),
		notes.Parse("chỉ dùng số có 1 chữ số"),
	} {
		result := Generate(scope, 5, opts)
		if len(result.Issues) != 0 {
			t.Fatal(result.Issues)
		}
		for _, p := range result.Problems {
			if p.NumDigits < 2 {
				t.Fatalf("subtraction scope must use at least 2 digits: %s", p.Problem)
			}
		}
		found := false
		for _, n := range result.Notes {
			if strings.Contains(n, "1 chữ số") {
				found = true
			}
		}
		if !found {
			t.Errorf("expected a note explaining the 1-digit override, got %v", result.Notes)
		}
	}
}
