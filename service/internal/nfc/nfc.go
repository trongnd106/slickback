// Package nfc provides minimal NFC composition for Vietnamese diacritics
// typed in decomposed (NFD) form, plus whitespace collapsing.
package nfc

import (
	"strings"
	"unicode"
)

// nfc composes decomposed Vietnamese diacritics (NFD, as macOS keyboards often
// produce) into precomposed characters (NFC), so note phrase matching works
// regardless of keyboard normalisation. Only lowercase Vietnamese vowels are
// needed because note text is lowercased before composition.

type composeKey struct {
	base  rune
	shape rune // combining circumflex/breve/horn or 0
	tone  rune // combining tone mark or 0
}

var (
	combShape = map[rune]bool{0x0302: true, 0x0306: true, 0x031B: true}
	combTone  = map[rune]bool{0x0300: true, 0x0301: true, 0x0309: true, 0x0303: true, 0x0323: true}
	composeTo = buildComposeTable()
)

const (
	combGrave = 0x0300
	combAcute = 0x0301
	combHook  = 0x0309
	combTilde = 0x0303
	combDot   = 0x0323
	combCirc  = 0x0302
	combBreve = 0x0306
	combHorn  = 0x031B
)

func buildComposeTable() map[composeKey]rune {
	type row struct {
		base  rune
		shape rune
		chars [5]rune // grave, acute, hook, tilde, dot
	}
	rows := []row{
		{'a', 0, [5]rune{'à', 'á', 'ả', 'ã', 'ạ'}},
		{'a', combBreve, [5]rune{'ằ', 'ắ', 'ẳ', 'ẵ', 'ặ'}},
		{'a', combCirc, [5]rune{'ầ', 'ấ', 'ẩ', 'ẫ', 'ậ'}},
		{'e', 0, [5]rune{'è', 'é', 'ẻ', 'ẽ', 'ẹ'}},
		{'e', combCirc, [5]rune{'ề', 'ế', 'ể', 'ễ', 'ệ'}},
		{'i', 0, [5]rune{'ì', 'í', 'ỉ', 'ĩ', 'ị'}},
		{'o', 0, [5]rune{'ò', 'ó', 'ỏ', 'õ', 'ọ'}},
		{'o', combCirc, [5]rune{'ồ', 'ố', 'ổ', 'ỗ', 'ộ'}},
		{'o', combHorn, [5]rune{'ờ', 'ớ', 'ở', 'ỡ', 'ợ'}},
		{'u', 0, [5]rune{'ù', 'ú', 'ủ', 'ũ', 'ụ'}},
		{'u', combHorn, [5]rune{'ừ', 'ứ', 'ử', 'ữ', 'ự'}},
		{'y', 0, [5]rune{'ỳ', 'ý', 'ỷ', 'ỹ', 'ỵ'}},
	}
	// Tone-less shape letters: ă â ê ô ơ ư (tone == 0).
	shapes := []struct {
		base  rune
		shape rune
		char  rune
	}{
		{'a', combBreve, 'ă'}, {'a', combCirc, 'â'}, {'e', combCirc, 'ê'},
		{'o', combCirc, 'ô'}, {'o', combHorn, 'ơ'}, {'u', combHorn, 'ư'},
	}
	tones := [5]rune{combGrave, combAcute, combHook, combTilde, combDot}
	out := map[composeKey]rune{}
	for _, r := range rows {
		for i, t := range tones {
			out[composeKey{r.base, r.shape, t}] = r.chars[i]
		}
	}
	for _, s := range shapes {
		out[composeKey{s.base, s.shape, 0}] = s.char
	}
	return out
}

func shapeRune(marks []rune) (shape, tone rune) {
	for _, m := range marks {
		if combShape[m] {
			shape = m
		} else if combTone[m] {
			tone = m
		}
	}
	return
}

// NFC composes decomposed Vietnamese diacritics into precomposed characters.
func NFC(s string) string {
	if !hasCombining(s) {
		return s
	}
	var b strings.Builder
	var base rune
	var marks []rune
	flush := func() {
		if base == 0 {
			return
		}
		shape, tone := shapeRune(marks)
		if c, ok := composeTo[composeKey{base, shape, tone}]; ok {
			b.WriteRune(c)
		} else {
			b.WriteRune(base)
			for _, m := range marks {
				b.WriteRune(m)
			}
		}
		base, marks = 0, nil
	}
	for _, r := range s {
		if unicode.Is(unicode.Mn, r) {
			if base != 0 {
				marks = append(marks, r)
			} else {
				b.WriteRune(r)
			}
			continue
		}
		flush()
		base = r
	}
	flush()
	return b.String()
}

func hasCombining(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Mn, r) {
			return true
		}
	}
	return false
}

// CollapseSpace trims and collapses runs of Unicode whitespace to one space.
func CollapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
