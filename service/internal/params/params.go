// Package params carries the optional worksheet parameters: the JSON body
// shape, clamping and the defaults from SKILL.md §1.1.
package params

import (
	"bytes"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
)

const (
	DefaultCount       = 20
	MinCount           = 1
	MaxCount           = 40
	DefaultMinOperands = 2
	DefaultMaxOperands = 5
)

// DefaultDigits is the default digit set of the worksheet.
var DefaultDigits = []int{1, 2, 3}

// Params holds only the fields the caller actually supplied (blank/absent
// fields are nil so the note or the skill defaults can still take effect).
type Params struct {
	Count             *int
	MinOperands       *int
	MaxOperands       *int
	Digits            []int
	PreferOp          string
	EasyToHard        *bool
	AvoidRoundResults *bool
}

// Empty reports whether no parameter was supplied.
func (p Params) Empty() bool {
	return p.Count == nil && p.MinOperands == nil && p.MaxOperands == nil &&
		len(p.Digits) == 0 && p.PreferOp == "" && p.EasyToHard == nil && p.AvoidRoundResults == nil
}

// Raw mirrors the optional JSON fields of a generate request body. It is
// embedded in the request struct.
type Raw struct {
	Count             *FlexInt   `json:"count"`
	MinOperands       *FlexInt   `json:"min_operands"`
	MaxOperands       *FlexInt   `json:"max_operands"`
	Digits            FlexDigits `json:"digits"`
	PreferOp          *string    `json:"prefer_op"`
	EasyToHard        *bool      `json:"easy_to_hard"`
	AvoidRoundResults *bool      `json:"avoid_round_results"`
}

// Normalize clamps and validates the raw JSON fields.
func (r Raw) Normalize() Params {
	var out Params
	if r.Count != nil && r.Count.set {
		v := ClampInt(int(r.Count.v), MinCount, MaxCount)
		out.Count = &v
	}
	hasLo := r.MinOperands != nil && r.MinOperands.set
	hasHi := r.MaxOperands != nil && r.MaxOperands.set
	if hasLo || hasHi {
		lo, hi := DefaultMinOperands, DefaultMaxOperands
		if hasLo {
			lo = ClampInt(int(r.MinOperands.v), 2, 5)
		}
		if hasHi {
			hi = ClampInt(int(r.MaxOperands.v), 2, 5)
		}
		if lo > hi {
			lo, hi = hi, lo
		}
		out.MinOperands, out.MaxOperands = &lo, &hi
	}
	digits := parseDigits(r.Digits)
	if len(digits) > 0 {
		out.Digits = digits
	}
	if r.PreferOp != nil && (*r.PreferOp == "add" || *r.PreferOp == "sub") {
		out.PreferOp = *r.PreferOp
	}
	if r.EasyToHard != nil {
		v := *r.EasyToHard
		out.EasyToHard = &v
	}
	if r.AvoidRoundResults != nil {
		v := *r.AvoidRoundResults
		out.AvoidRoundResults = &v
	}
	return out
}

func parseDigits(raw FlexDigits) []int {
	set := map[int]bool{}
	for _, v := range raw.ints {
		if 1 <= v && v <= 3 {
			set[v] = true
		}
	}
	out := make([]int, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

// ClampInt limits v to [lo, hi].
func ClampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// FlexInt accepts a JSON number, numeric string, or null/"" (unset).
type FlexInt struct {
	v   int64
	set bool
}

// Set reports whether a value was present in the JSON.
func (f FlexInt) Set() bool { return f.set }

// Value returns the parsed integer.
func (f FlexInt) Value() int { return int(f.v) }

func (f *FlexInt) UnmarshalJSON(b []byte) error {
	t := bytes.TrimSpace(b)
	if len(t) == 0 || string(t) == "null" {
		return nil
	}
	if t[0] == '"' {
		var s string
		if err := json.Unmarshal(t, &s); err != nil {
			return nil
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return nil
		}
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			f.v, f.set = n, true
		}
		return nil
	}
	var n float64
	if err := json.Unmarshal(t, &n); err != nil {
		return nil
	}
	f.v, f.set = int64(n), true
	return nil
}

// FlexDigits accepts [2,3], "2,3", or a single number.
type FlexDigits struct {
	ints []int
}

// Ints returns the parsed digit values (unsorted, may contain duplicates).
func (d FlexDigits) Ints() []int { return append([]int(nil), d.ints...) }

func (d *FlexDigits) UnmarshalJSON(b []byte) error {
	t := bytes.TrimSpace(b)
	if len(t) == 0 || string(t) == "null" {
		return nil
	}
	switch t[0] {
	case '[':
		var arr []json.RawMessage
		if err := json.Unmarshal(t, &arr); err != nil {
			return nil
		}
		for _, item := range arr {
			var fi FlexInt
			_ = fi.UnmarshalJSON(item)
			if fi.set {
				d.ints = append(d.ints, int(fi.v))
			}
		}
	case '"':
		var s string
		if err := json.Unmarshal(t, &s); err == nil {
			for _, r := range s {
				if r >= '1' && r <= '3' {
					d.ints = append(d.ints, int(r-'0'))
				}
			}
		}
	default:
		var fi FlexInt
		_ = fi.UnmarshalJSON(t)
		if fi.set {
			d.ints = append(d.ints, int(fi.v))
		}
	}
	return nil
}
