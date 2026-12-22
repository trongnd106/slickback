package validator

import (
	"strings"
	"testing"

	"bsmart/service/internal/curriculum"
	"bsmart/service/internal/model"
)

func TestParseProblemString(t *testing.T) {
	numbers, ops, ok := ParseProblemString("34 − 12 = ?")
	if !ok || len(numbers) != 2 || numbers[0] != 34 || numbers[1] != 12 || string(ops) != "-" {
		t.Fatalf("ParseProblemString = %v %q %v", numbers, ops, ok)
	}
	nums, op, ok := ParseProblemString("12 + 34 − 21 = ?")
	if !ok || len(nums) != 3 || string(op) != "+-" {
		t.Fatalf("ParseProblemString multi = %v %q %v", nums, op, ok)
	}
	if _, _, ok := ParseProblemString("12 +"); ok {
		t.Fatal("trailing operator should fail")
	}
}

func TestCheckProblemValid(t *testing.T) {
	scope := curriculum.ScopeFromUpto(12)
	pc := CheckProblem(1, []int{41, 13}, []byte{'-'}, scope)
	if !pc.Okay {
		t.Fatalf("41 − 13 should be valid: %v", pc.Issues)
	}
	if pc.FinalResult != 28 {
		t.Errorf("final = %d", pc.FinalResult)
	}
	if len(pc.LessonsUsed) == 0 || pc.LessonsUsed[0] != 12 {
		t.Errorf("lessons used = %v", pc.LessonsUsed)
	}
}

func TestValidatorRejectsUnlearnedAndWrongCount(t *testing.T) {
	scope := curriculum.ScopeFromUpto(5)
	numbers, ops, ok := ParseProblemString("34 − 12 = ?")
	if !ok || len(numbers) != 2 || numbers[0] != 34 || numbers[1] != 12 || string(ops) != "-" {
		t.Fatalf("ParseProblemString = %v %q %v", numbers, ops, ok)
	}
	check := CheckWorksheet([]model.Problem{{Numbers: numbers, Ops: []string{"-"}}}, scope, false, ExpectedCount)
	if check.Okay {
		t.Fatal("worksheet with unlearned subtraction should not be okay")
	}
	foundSub, foundCount := false, false
	for _, issue := range check.Issues {
		if strings.Contains(issue, "phép trừ chưa được học") {
			foundSub = true
		}
		if strings.Contains(issue, "20 câu") {
			foundCount = true
		}
	}
	if !foundSub || !foundCount {
		t.Errorf("missing expected issues: %v", check.Issues)
	}
}

func TestValidatorRejectsNegativeIntermediate(t *testing.T) {
	scope := curriculum.ScopeFromUpto(18)
	pc := CheckProblem(1, []int{25, 40}, []byte{'-'}, scope)
	if pc.Okay {
		t.Fatal("negative intermediate should fail")
	}
	found := false
	for _, issue := range pc.Issues {
		if strings.Contains(issue, "trung gian âm") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected negative-intermediate issue, got %v", pc.Issues)
	}
}

func TestValidatorFlagsOutOfScopeLesson(t *testing.T) {
	scope := curriculum.ScopeFromUpto(5)
	// 14 + 1 is BN lesson 1; 20 + 6 is KCT lesson 6 (out of scope)
	pc := CheckProblem(1, []int{20, 6}, []byte{'+'}, scope)
	if pc.Okay {
		t.Fatal("lesson 6 outside scope should fail")
	}
	found := false
	for _, issue := range pc.Issues {
		if strings.Contains(issue, "ngoài phạm vi") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected out-of-scope issue, got %v", pc.Issues)
	}
}

func TestCheckWorksheetDuplicates(t *testing.T) {
	scope := curriculum.ScopeFromUpto(3)
	p := model.Problem{Numbers: []int{10, 1}, Ops: []string{"+"}}
	p.Problem = FormatProblem(p.Numbers, []byte{'+'})
	check := CheckWorksheet([]model.Problem{p, p}, scope, false, 2)
	found := false
	for _, issue := range check.Issues {
		if strings.Contains(issue, "trùng") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected duplicate issue, got %v", check.Issues)
	}
}
