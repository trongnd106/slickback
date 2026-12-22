// Package notes turns a free-form teacher note into structured generation
// options. Parsing is deterministic so generation never depends on a model
// restating the note.
package notes

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"bsmart/service/internal/nfc"
	"bsmart/service/internal/params"
)

// Options is the structured result of parsing a note / overlaying params.
// Pointer/bool distinctions from the JSON API are normalised into flags here.
type Options struct {
	PreferOp          string // "add" | "sub" | ""
	EasyToHard        bool
	HardToEasy        bool
	AvoidRoundResults bool
	Digits            []int
	MinOperands       int
	MaxOperands       int
	Count             int // 0 = not requested
	hasMinOperands    bool
	hasMaxOperands    bool
}

// OperandMin returns the requested minimum operand count or 0 when unset.
func (o Options) OperandMin() int {
	if o.hasMinOperands {
		return o.MinOperands
	}
	return 0
}

// OperandMax returns the requested maximum operand count or 0 when unset.
func (o Options) OperandMax() int {
	if o.hasMaxOperands {
		return o.MaxOperands
	}
	return 0
}

// HasShapeRule reports whether any operand/digit/operator preference is set.
func (o Options) HasShapeRule() bool {
	return o.OperandMin() != 0 || o.OperandMax() != 0 || len(o.Digits) > 0 || o.PreferOp != ""
}

var spaceRe = regexp.MustCompile(`\s+`)

// normNote lower-cases, NFC-normalises and collapses whitespace (keeps
// Vietnamese diacritics).
func normNote(text string) string {
	text = strings.ToLower(nfc.NFC(text))
	text = spaceRe.ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}

func containsAny(t string, words []string) bool {
	for _, w := range words {
		if strings.Contains(t, w) {
			return true
		}
	}
	return false
}

// Parse extracts generation options from free-form Vietnamese text.
func Parse(note string) Options {
	t := normNote(note)
	opts := Options{}
	if t == "" {
		return opts
	}

	// --- operator preference -------------------------------------------------
	subWords := []string{"ưu tiên phép trừ", "ưu tiên trừ", "nhiều phép trừ", "nhiều phép tính trừ",
		"trừ nhiều hơn", "nghiêng về phép trừ", "thiên về phép trừ", "phần lớn phép trừ"}
	addWords := []string{"ưu tiên phép cộng", "ưu tiên cộng", "nhiều phép cộng", "nhiều phép tính cộng",
		"cộng nhiều hơn", "nghiêng về phép cộng", "thiên về phép cộng", "phần lớn phép cộng"}
	hasSub := containsAny(t, subWords)
	hasAdd := containsAny(t, addWords)
	if hasSub && !hasAdd {
		opts.PreferOp = "sub"
	} else if hasAdd && !hasSub {
		opts.PreferOp = "add"
	}

	// --- ordering -------------------------------------------------------------
	if containsAny(t, []string{"khó dần", "dễ đến khó", "dễ trước khó sau", "tăng dần độ khó",
		"độ khó tăng dần", "càng về cuối càng khó"}) {
		opts.EasyToHard = true
	} else if containsAny(t, []string{"khó trước dễ sau", "khó đến dễ", "giảm dần độ khó",
		"độ khó giảm dần"}) {
		opts.HardToEasy = true
	}

	// --- round results --------------------------------------------------------
	if containsAny(t, []string{"tránh số tròn", "không số tròn", "không tròn chục",
		"tránh tròn chục", "không kết quả tròn", "tránh kết quả tròn"}) {
		opts.AvoidRoundResults = true
	}

	// --- digit count -----------------------------------------------------------
	if containsAny(t, []string{"chỉ", "toàn", "tất cả", "chỉ dùng", "chỉ toàn"}) {
		found := map[int]bool{}
		for _, m := range digitsCountRe.FindAllStringSubmatch(t, -1) {
			lo, _ := strconv.Atoi(m[1])
			hi := lo
			if m[2] != "" {
				hi, _ = strconv.Atoi(m[2])
			}
			if lo > hi {
				lo, hi = hi, lo
			}
			for d := lo; d <= hi; d++ {
				found[d] = true
			}
		}
		if len(found) > 0 {
			for d := range found {
				if 1 <= d && d <= 3 {
					opts.Digits = append(opts.Digits, d)
				}
			}
			sort.Ints(opts.Digits)
		}
	}

	// --- operand count ---------------------------------------------------------
	if m := operandsRangeRe.FindStringSubmatch(t); m != nil {
		lo, _ := strconv.Atoi(m[1])
		hi, _ := strconv.Atoi(m[2])
		if lo > hi {
			lo, hi = hi, lo
		}
		opts.MinOperands, opts.MaxOperands = lo, hi
		opts.hasMinOperands, opts.hasMaxOperands = true, true
	} else if m := operandsSingleRe.FindStringSubmatch(t); m != nil {
		n, _ := strconv.Atoi(m[1])
		full := m[0]
		switch {
		case strings.Contains(full, "tối đa") || strings.Contains(full, "nhiều nhất"):
			opts.MaxOperands, opts.hasMaxOperands = n, true
		case strings.Contains(full, "ít nhất"):
			opts.MinOperands, opts.hasMinOperands = n, true
		default:
			opts.MinOperands, opts.MaxOperands = n, n
			opts.hasMinOperands, opts.hasMaxOperands = true, true
		}
	}

	// --- problem count ---------------------------------------------------------
	if m := countNoteRe.FindStringSubmatch(t); m != nil {
		n, _ := strconv.Atoi(m[1])
		// SKILL.md §1.1: count is valid in 1..40; clamp anything else.
		if n >= 1 {
			opts.Count = params.ClampInt(n, params.MinCount, params.MaxCount)
		}
	}

	return opts
}

var (
	digitsCountRe    = regexp.MustCompile(`(?:số\s*)?([123])\s*(?:-\s*([123])\s*)?chữ số`)
	operandsRangeRe  = regexp.MustCompile(`từ\s*([2-5])\s*(?:đến|-|tới)\s*([2-5])\s*toán hạng`)
	operandsSingleRe = regexp.MustCompile(`(?:chỉ|mỗi câu|tối đa|nhiều nhất|ít nhất)\s*(?:dùng|dùng đúng|đúng)?\s*([2-5])\s*toán hạng`)
	// Go's ASCII-only `\b` mis-treats Vietnamese letters as word boundaries, so
	// the equivalent of Python's Unicode `\b` is spelled out with \p{L}/\p{N}.
	countNoteRe = regexp.MustCompile(`(?:^|[^\p{L}\p{N}_])(\d{1,3})\s*(?:câu|phép tính)(?:$|[^\p{L}\p{N}_])`)
)

// ApplyParams overlays explicit request parameters on options parsed from the
// note. Explicit params always win over note phrases.
func ApplyParams(opts Options, p params.Params) Options {
	out := opts
	out.Digits = append([]int(nil), opts.Digits...)
	if p.PreferOp != "" {
		out.PreferOp = p.PreferOp
	}
	if p.MinOperands != nil {
		out.MinOperands, out.hasMinOperands = *p.MinOperands, true
	}
	if p.MaxOperands != nil {
		out.MaxOperands, out.hasMaxOperands = *p.MaxOperands, true
	}
	if len(p.Digits) > 0 {
		out.Digits = append([]int(nil), p.Digits...)
	}
	if p.EasyToHard != nil && *p.EasyToHard {
		out.EasyToHard, out.HardToEasy = true, false
	}
	if p.AvoidRoundResults != nil && *p.AvoidRoundResults {
		out.AvoidRoundResults = true
	}
	if p.Count != nil && *p.Count != 0 {
		out.Count = *p.Count
	}
	return out
}

var (
	reqIDRe      = regexp.MustCompile(`Mã yêu cầu:\s*[A-Za-z0-9_-]+`)
	reqIDParenRe = regexp.MustCompile(`(?i)\(\s*mã yêu cầu:?\s*[^)]*\)`)
)

// Clean strips legacy template artefacts ("Mã yêu cầu: ...") from a note before
// storing it and keeps multi-line clauses separated with a comma.
func Clean(raw string) string {
	text := raw
	text = reqIDRe.ReplaceAllString(text, "")
	text = reqIDParenRe.ReplaceAllString(text, "")
	rawLines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		line = nfc.CollapseSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	text = strings.Join(lines, ", ")
	text = spaceRe.ReplaceAllString(text, " ")
	return strings.TrimFunc(text, func(r rune) bool {
		return strings.ContainsRune(" .;,-\n", r)
	})
}
