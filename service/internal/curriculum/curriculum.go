// Package curriculum holds the canonical Bsmart soroban rule tables and the
// lesson scope model (source of truth: skills/.../SKILL.md §2).
package curriculum

import (
	"sort"
	"strconv"
)

// Atom is one 2-operand rule step: operator, b (units digit of the second
// operand), x (units digit of the running value), technique and lesson.
type Atom struct {
	Op        byte // '+' or '-'
	B         int
	Technique string
	Lesson    int
	X         int
}

// NextUnit is the units digit of the step result. It only depends on the atom
// (x and b), never on the higher digits, so chains can be planned on residues.
func (a Atom) NextUnit() int {
	if a.Op == '+' {
		return (a.X + a.B) % 10
	}
	return (a.X - a.B + 10) % 10
}

type ruleCell struct {
	lesson int
	xs     []int
}

func xs(vals ...int) []int { return vals }

// table[op][b][technique]
var addTable = map[int]map[string]ruleCell{
	1: {"KCT": {1, xs(0, 1, 2, 3, 5, 6, 7, 8)}, "BN": {1, xs(4)}, "BL": {1, xs(9)}},
	2: {"KCT": {2, xs(0, 1, 2, 5, 6, 7)}, "BN": {2, xs(3, 4)}, "BL": {2, xs(8, 9)}},
	3: {"KCT": {3, xs(0, 1, 5, 6)}, "BN": {3, xs(2, 3, 4)}, "BL": {3, xs(7, 8, 9)}},
	4: {"KCT": {4, xs(0, 5)}, "BN": {4, xs(1, 2, 3, 4)}, "BL": {4, xs(6, 7, 8, 9)}},
	5: {"KCT": {5, xs(0, 1, 2, 3, 4)}, "BL": {5, xs(5, 6, 7, 8, 9)}},
	6: {"KCT": {6, xs(0, 1, 2, 3)}, "BL": {6, xs(4, 9)}, "MIX": {19, xs(5, 6, 7, 8)}},
	7: {"KCT": {7, xs(0, 1, 2)}, "BL": {7, xs(3, 4, 8, 9)}, "MIX": {20, xs(5, 6, 7)}},
	8: {"KCT": {8, xs(0, 1)}, "BL": {8, xs(2, 3, 4, 7, 8, 9)}, "MIX": {21, xs(5, 6)}},
	9: {"KCT": {9, xs(0)}, "BL": {9, xs(1, 2, 3, 4, 6, 7, 8, 9)}, "MIX": {22, xs(5)}},
}

// Subtraction: BL/MIX require borrow (x < b) and A >= 10; for b in 2..5 the BL
// cell additionally requires A > 10 (SKILL.md §2.2 + references/bsmart-rule.md §5.1).
var subTable = map[int]map[string]ruleCell{
	1: {"KCT": {10, xs(1, 2, 3, 4, 6, 7, 8, 9)}, "BN": {10, xs(5)}, "BL": {10, xs(0)}},
	2: {"KCT": {11, xs(2, 3, 4, 7, 8, 9)}, "BN": {11, xs(5, 6)}, "BL": {11, xs(1)}},
	3: {"KCT": {12, xs(3, 4, 8, 9)}, "BN": {12, xs(5, 6, 7)}, "BL": {12, xs(0, 1, 2)}},
	4: {"KCT": {13, xs(4, 9)}, "BN": {13, xs(5, 6, 7, 8)}, "BL": {13, xs(0, 1, 2, 3)}},
	5: {"KCT": {14, xs(5, 6, 7, 8, 9)}, "BL": {14, xs(0, 1, 2, 3, 4)}},
	6: {"KCT": {15, xs(6, 7, 8, 9)}, "BL": {15, xs(0, 5)}, "MIX": {23, xs(1, 2, 3, 4)}},
	7: {"KCT": {16, xs(7, 8, 9)}, "BL": {16, xs(0, 1, 5, 6)}, "MIX": {24, xs(2, 3, 4)}},
	8: {"KCT": {17, xs(8, 9)}, "BL": {17, xs(0, 1, 2, 5, 6, 7)}, "MIX": {25, xs(3, 4)}},
	9: {"KCT": {18, xs(9)}, "BL": {18, xs(0, 1, 2, 3, 5, 6, 7, 8)}, "MIX": {26, xs(4)}},
}

var tables = map[byte]map[int]map[string]ruleCell{'+': addTable, '-': subTable}

// Lesson bounds of the 26-lesson curriculum.
const (
	MinLesson = 1
	MaxLesson = 26
)

// LessonDescriptions maps a lesson number to its teaching name.
var LessonDescriptions = map[int]string{
	1: "Cộng 1", 2: "Cộng 2", 3: "Cộng 3", 4: "Cộng 4", 5: "Cộng 5",
	6: "Cộng 6 (cơ bản)", 7: "Cộng 7 (cơ bản)", 8: "Cộng 8 (cơ bản)", 9: "Cộng 9 (cơ bản)",
	10: "Trừ 1", 11: "Trừ 2", 12: "Trừ 3", 13: "Trừ 4", 14: "Trừ 5",
	15: "Trừ 6 (cơ bản)", 16: "Trừ 7 (cơ bản)", 17: "Trừ 8 (cơ bản)", 18: "Trừ 9 (cơ bản)",
	19: "Mix Cộng 6", 20: "Mix Cộng 7", 21: "Mix Cộng 8", 22: "Mix Cộng 9",
	23: "Mix Trừ 6", 24: "Mix Trừ 7", 25: "Mix Trừ 8", 26: "Mix Trừ 9",
}

// LessonDescription returns the teaching name of a lesson.
func LessonDescription(lesson int) string {
	if d, ok := LessonDescriptions[lesson]; ok {
		return d
	}
	return "Bài " + strconv.Itoa(lesson)
}

type classResult struct {
	technique string
	lesson    int
	found     bool
}

// classLookup[opIdx][b][x]: 0 = '+', 1 = '-'. Initialised in init().
var classLookup [2][10][10]classResult

// Classify looks up (technique, lesson) for a step from the canonical tables.
// found is false when the pair is not a curriculum rule at all.
func Classify(op byte, x, b int) (technique string, lesson int, found bool) {
	opIdx := 0
	switch op {
	case '+':
	case '-':
		opIdx = 1
	default:
		return "", 0, false
	}
	if b < 0 || b > 9 || x < 0 || x > 9 {
		return "", 0, false
	}
	r := classLookup[opIdx][b][x]
	return r.technique, r.lesson, r.found
}

// Scope is the allowed lesson range. Mode is "upto" or "range".
type Scope struct {
	Mode  string `json:"mode"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

// Contains reports whether a lesson is inside the scope.
func (s Scope) Contains(lesson int) bool { return s.Start <= lesson && lesson <= s.End }

// Lessons lists every lesson of the scope in ascending order.
func (s Scope) Lessons() []int {
	out := make([]int, 0, s.End-s.Start+1)
	for n := s.Start; n <= s.End; n++ {
		out = append(out, n)
	}
	return out
}

// LessonOp is '+' for lessons 1-9 and 19-22, '-' for 10-18 and 23-26.
func LessonOp(lesson int) byte {
	if lesson <= 9 || (lesson >= 19 && lesson <= 22) {
		return '+'
	}
	return '-'
}

// SubtractionAllowed: subtraction is only taught from lesson 10 (SKILL.md §4.1).
func (s Scope) SubtractionAllowed() bool { return s.End >= 10 }

// Label is the short scope label, e.g. "bài 1-12".
func (s Scope) Label() string {
	if s.Mode == "range" {
		return "bài " + strconv.Itoa(s.Start) + "-" + strconv.Itoa(s.End)
	}
	if s.Start == 1 {
		return "bài 1-" + strconv.Itoa(s.End)
	}
	return "bài " + strconv.Itoa(s.Start) + "-" + strconv.Itoa(s.End)
}

// ClampLesson limits a lesson number to [1, 26].
func ClampLesson(n int) int {
	if n < MinLesson {
		return MinLesson
	}
	if n > MaxLesson {
		return MaxLesson
	}
	return n
}

// ScopeFromUpto builds the cumulative scope "học tới bài n".
func ScopeFromUpto(n int) Scope {
	return Scope{Mode: "upto", Start: 1, End: ClampLesson(n)}
}

// ScopeFromRange builds the review scope "ôn khoảng bài a-b".
func ScopeFromRange(a, b int) Scope {
	a, b = ClampLesson(a), ClampLesson(b)
	if a > b {
		a, b = b, a
	}
	return Scope{Mode: "range", Start: a, End: b}
}

var (
	// AllAtoms lists every rule atom in a deterministic order.
	AllAtoms []Atom
	// AtomsByLesson groups atoms by lesson number (1..26).
	AtomsByLesson [MaxLesson + 1][]Atom
)

func init() {
	for _, op := range []byte{'+', '-'} {
		opIdx := 0
		if op == '-' {
			opIdx = 1
		}
		for b, row := range tables[op] {
			for _, tech := range []string{"KCT", "BN", "BL", "MIX"} {
				cell, ok := row[tech]
				if !ok {
					continue
				}
				for _, x := range cell.xs {
					classLookup[opIdx][b][x] = classResult{tech, cell.lesson, true}
				}
			}
		}
	}
	// Fixed iteration order: op '+', '-' then b 1..9, technique table order, sorted x.
	for _, op := range []byte{'+', '-'} {
		for b := 1; b <= 9; b++ {
			row := tables[op][b]
			for _, tech := range []string{"KCT", "BN", "BL", "MIX"} {
				cell, ok := row[tech]
				if !ok {
					continue
				}
				sorted := append([]int(nil), cell.xs...)
				sort.Ints(sorted)
				for _, x := range sorted {
					atom := Atom{Op: op, B: b, Technique: tech, Lesson: cell.lesson, X: x}
					AllAtoms = append(AllAtoms, atom)
					AtomsByLesson[atom.Lesson] = append(AtomsByLesson[atom.Lesson], atom)
				}
			}
		}
	}
}
