// Package validator re-derives every step from the canonical curriculum tables
// and checks the SKILL.md checklist; it is the single source of truth for
// "is this worksheet correct".
package validator

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"bsmart/service/internal/curriculum"
	"bsmart/service/internal/model"
)

// ExpectedCount is the default worksheet size used for the coverage rule.
const ExpectedCount = 20

// StepCheck is one validated 2-operand step.
type StepCheck struct {
	Step      int      `json:"step"`
	Op        string   `json:"op"`
	A         int      `json:"A"`
	B         int      `json:"B"`
	R         int      `json:"R"`
	X         int      `json:"x"`
	B_        int      `json:"b"`
	Technique string   `json:"technique"`
	Lesson    int      `json:"lesson"`
	Issues    []string `json:"issues"`
}

// ProblemCheck is one validated exercise.
type ProblemCheck struct {
	Index       int         `json:"index"`
	Okay        bool        `json:"okay"`
	Problem     string      `json:"problem"`
	FinalResult int         `json:"final_result"`
	Steps       []StepCheck `json:"steps"`
	LessonsUsed []int       `json:"lessons_used"`
	NumOperands int         `json:"num_operands"`
	NumDigits   int         `json:"num_digits"`
	Issues      []string    `json:"issues"`
}

// WorksheetCheck is the result of validating a whole worksheet.
type WorksheetCheck struct {
	Okay           bool
	Problems       []ProblemCheck
	LessonsCovered []int
	MissingLessons []int
	ExtraLessons   []int
	OperatorsUsed  map[string]bool
	Issues         []string
}

// DigitsCount returns the number of decimal digits of a non-negative integer.
func DigitsCount(n int) int {
	if n < 0 {
		n = -n
	}
	return len(strconv.Itoa(n))
}

// ParseProblemString parses "12 + 34 − 21 = ?" into ([12,34,21], ['+','-']).
func ParseProblemString(text string) ([]int, []byte, bool) {
	s := strings.TrimSpace(text)
	for _, junk := range []string{"= ?", "=?", "="} {
		if strings.HasSuffix(s, junk) {
			s = strings.TrimSpace(s[:len(s)-len(junk)])
		}
	}
	s = strings.NewReplacer("−", "-", "–", "-", "—", "-").Replace(s)
	tokens := strings.Fields(s)
	if len(tokens) == 0 {
		return nil, nil, false
	}
	var numbers []int
	var ops []byte
	expectNumber := true
	for _, tok := range tokens {
		if expectNumber {
			if !isDigits(tok) {
				return nil, nil, false
			}
			n, err := strconv.Atoi(tok)
			if err != nil {
				return nil, nil, false
			}
			numbers = append(numbers, n)
			expectNumber = false
		} else {
			if tok != "+" && tok != "-" {
				return nil, nil, false
			}
			ops = append(ops, tok[0])
			expectNumber = true
		}
	}
	if expectNumber || len(numbers) != len(ops)+1 {
		return nil, nil, false
	}
	return numbers, ops, true
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) || r > '9' {
			return false
		}
	}
	return true
}

// FormatProblem renders numbers/ops as "12 + 34 = ?" (uses the Unicode minus).
func FormatProblem(numbers []int, ops []byte) string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(numbers[0]))
	for i, op := range ops {
		if i+1 >= len(numbers) {
			break
		}
		if op == '+' {
			b.WriteString(" + ")
		} else {
			b.WriteString(" − ")
		}
		b.WriteString(strconv.Itoa(numbers[i+1]))
	}
	b.WriteString(" = ?")
	return b.String()
}

// CheckProblem validates one exercise against the rule tables + SKILL.md.
func CheckProblem(index int, numbers []int, ops []byte, scope curriculum.Scope) ProblemCheck {
	issues := []string{}
	steps := []StepCheck{}

	nOperands := len(numbers)
	if nOperands < 2 || nOperands > 5 {
		issues = append(issues, fmt.Sprintf("cần 2-5 toán hạng, có %d", nOperands))
	}
	digitSet := map[int]bool{}
	for _, n := range numbers {
		digitSet[DigitsCount(n)] = true
	}
	if len(digitSet) > 1 {
		counts := make([]int, 0, len(digitSet))
		for d := range digitSet {
			counts = append(counts, d)
		}
		sort.Ints(counts)
		issues = append(issues, fmt.Sprintf("các toán hạng không cùng số chữ số: %v", counts))
	}
	for _, n := range numbers {
		if DigitsCount(n) > 3 {
			issues = append(issues, fmt.Sprintf("toán hạng %d có hơn 3 chữ số", n))
		}
	}

	running := numbers[0]
	lessonsUsed := []int{}
	for i, op := range ops {
		if i+1 >= len(numbers) {
			break
		}
		operand := numbers[i+1]
		A, B := running, operand
		x, b := A%10, B%10
		R := A + B
		if op == '-' {
			R = A - B
		}
		stepIssues := []string{}
		if op == '-' && R < 0 {
			stepIssues = append(stepIssues, fmt.Sprintf("bước %d: kết quả trung gian âm (%d − %d = %d)", i+1, A, B, R))
		}
		if op == '-' && R == 0 && i < len(ops)-1 {
			stepIssues = append(stepIssues, fmt.Sprintf("bước %d: kết quả trung gian bằng 0 — bước sau không xác định x", i+1))
		}
		technique, lesson, found := curriculum.Classify(op, x, b)
		if !found {
			stepIssues = append(stepIssues, fmt.Sprintf("bước %d: cặp (x=%d, b=%d) không có trong bảng quy tắc cho phép '%c'", i+1, x, b, op))
		} else {
			lessonsUsed = append(lessonsUsed, lesson)
			if op == '-' && (technique == "BL" || technique == "MIX") {
				if A < 10 {
					stepIssues = append(stepIssues, fmt.Sprintf("bước %d: BL/Mix cần A≥10 (A=%d)", i+1, A))
				}
				if !(x < b) {
					stepIssues = append(stepIssues, fmt.Sprintf("bước %d: BL/Mix cần mượn chục (x<b) nhưng x=%d, b=%d", i+1, x, b))
				}
			}
			if op == '-' && technique == "BL" && b >= 2 && b <= 5 && !(A > 10) {
				stepIssues = append(stepIssues, fmt.Sprintf("bước %d: BL với b=%d cần A > 10 (A=%d)", i+1, b, A))
			}
			if !scope.Contains(lesson) {
				stepIssues = append(stepIssues, fmt.Sprintf("bước %d: bài %d (%s) ngoài phạm vi %s", i+1, lesson, curriculum.LessonDescription(lesson), scope.Label()))
			}
		}
		if op == '-' && !scope.SubtractionAllowed() {
			stepIssues = append(stepIssues, "phép trừ chưa được học trong phạm vi này")
		}
		opStr := "+"
		if op == '-' {
			opStr = "-"
		}
		stepTech := technique
		if !found {
			stepTech = ""
		}
		steps = append(steps, StepCheck{
			Step: i + 1, Op: opStr, A: A, B: B, R: R, X: x, B_: b,
			Technique: stepTech, Lesson: lesson, Issues: stepIssues,
		})
		issues = append(issues, stepIssues...)
		running = R
	}

	finalResult := running
	if !(finalResult > 0 && finalResult < 1000) {
		issues = append(issues, fmt.Sprintf("kết quả cuối %d không thoả 0 < R < 1000", finalResult))
	}

	maxDigits := 0
	for d := range digitSet {
		if d > maxDigits {
			maxDigits = d
		}
	}
	return ProblemCheck{
		Index:       index,
		Okay:        len(issues) == 0,
		Problem:     FormatProblem(numbers, ops),
		FinalResult: finalResult,
		Steps:       steps,
		LessonsUsed: SortedUnique(lessonsUsed),
		NumOperands: nOperands,
		NumDigits:   maxDigits,
		Issues:      issues,
	}
}

// SortedUnique returns the distinct elements of vals sorted ascending.
func SortedUnique(vals []int) []int {
	set := map[int]bool{}
	for _, v := range vals {
		set[v] = true
	}
	out := make([]int, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

func problemOps(p model.Problem) []byte {
	ops := make([]byte, 0, len(p.Ops))
	for _, o := range p.Ops {
		if o == "" {
			ops = append(ops, '-')
		} else {
			ops = append(ops, o[0])
		}
	}
	return ops
}

// CheckWorksheet validates a whole worksheet (the problems are generated
// problems or parsed from their problem string).
func CheckWorksheet(problems []model.Problem, scope curriculum.Scope, requireCoverage bool, expCount int) WorksheetCheck {
	issues := []string{}
	checks := []ProblemCheck{}
	for i, item := range problems {
		var numbers []int
		var ops []byte
		if len(item.Numbers) > 0 && len(item.Ops) > 0 {
			numbers = item.Numbers
			ops = problemOps(item)
		} else {
			parsedN, parsedOps, ok := ParseProblemString(item.Problem)
			if !ok {
				issues = append(issues, fmt.Sprintf("câu %d: không phân tích được '%s'", i+1, item.Problem))
				continue
			}
			numbers, ops = parsedN, parsedOps
		}
		pc := CheckProblem(i+1, numbers, ops, scope)
		if !pc.Okay {
			issues = append(issues, fmt.Sprintf("câu %d (%s): %s", i+1, pc.Problem, strings.Join(pc.Issues, "; ")))
		}
		checks = append(checks, pc)
	}

	if len(problems) != expCount {
		issues = append(issues, fmt.Sprintf("phải có đúng %d câu, hiện có %d", expCount, len(problems)))
	}

	// duplicate detection
	seen := map[string]int{}
	for _, pc := range checks {
		if prev, ok := seen[pc.Problem]; ok {
			issues = append(issues, fmt.Sprintf("câu %d trùng y hệt câu %d: %s", pc.Index, prev, pc.Problem))
		} else {
			seen[pc.Problem] = pc.Index
		}
	}

	coveredSet := map[int]bool{}
	for _, pc := range checks {
		for _, l := range pc.LessonsUsed {
			coveredSet[l] = true
		}
	}
	covered := make([]int, 0, len(coveredSet))
	for l := range coveredSet {
		covered = append(covered, l)
	}
	sort.Ints(covered)
	inScopeList := scope.Lessons()
	extra := []int{}
	for _, l := range covered {
		if !scope.Contains(l) {
			extra = append(extra, l)
		}
	}
	missing := []int{}
	for _, l := range inScopeList {
		if !coveredSet[l] {
			missing = append(missing, l)
		}
	}

	if len(extra) > 0 {
		issues = append(issues, fmt.Sprintf("có bài học ngoài phạm vi: %v", extra))
	}

	if requireCoverage {
		allowedCount := len(inScopeList)
		if allowedCount <= expCount {
			if len(missing) > 0 {
				parts := make([]string, 0, len(missing))
				for _, l := range missing {
					parts = append(parts, fmt.Sprintf("bài %d (%s)", l, curriculum.LessonDescription(l)))
				}
				issues = append(issues, "thiếu bài học trong phạm vi: "+strings.Join(parts, ", "))
			}
		} else if expCount == ExpectedCount {
			// L > count. With the default count any gap is flagged (CLAUDE.md
			// invariant 5); a smaller custom count only needs distinct lessons.
			if len(missing) > 0 && len(covered) < allowedCount {
				issues = append(issues, fmt.Sprintf("L=%d > %d: chưa phủ được các bài %v (phủ %d/%d)",
					allowedCount, expCount, missing, len(covered), allowedCount))
			}
		} else {
			need := allowedCount
			if expCount < need {
				need = expCount
			}
			if len(covered) < need {
				issues = append(issues, fmt.Sprintf("L=%d > %d: chỉ phủ %d/%d bài, cần ít nhất %d",
					allowedCount, expCount, len(covered), allowedCount, need))
			}
		}
	}

	operatorsUsed := map[string]bool{}
	for _, pc := range checks {
		if len(pc.Steps) > 0 {
			operatorsUsed[pc.Steps[0].Op] = true
		}
		for _, s := range pc.Steps {
			operatorsUsed[s.Op] = true
		}
	}
	hasAddScope, hasSubScope := false, false
	for _, l := range inScopeList {
		if l <= 9 || (l >= 19 && l <= 22) {
			hasAddScope = true
		}
		if (l >= 10 && l <= 18) || (l >= 23 && l <= 26) {
			hasSubScope = true
		}
	}
	if !scope.SubtractionAllowed() {
		if operatorsUsed["-"] {
			issues = append(issues, "N<10: không được phép có phép trừ trong đề")
		}
	} else if hasAddScope && hasSubScope && expCount > 1 {
		if !operatorsUsed["+"] || !operatorsUsed["-"] {
			ops := make([]string, 0, len(operatorsUsed))
			for o := range operatorsUsed {
				ops = append(ops, o)
			}
			sort.Strings(ops)
			issues = append(issues, fmt.Sprintf("đề phải có cả phép cộng và phép trừ (hiện có: %v)", ops))
		}
	}
	okay := len(issues) == 0
	for _, pc := range checks {
		if !pc.Okay {
			okay = false
		}
	}
	return WorksheetCheck{
		Okay:           okay,
		Problems:       checks,
		LessonsCovered: covered,
		MissingLessons: missing,
		ExtraLessons:   extra,
		OperatorsUsed:  operatorsUsed,
		Issues:         issues,
	}
}
