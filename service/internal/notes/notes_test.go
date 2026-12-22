package notes

import (
	"strconv"
	"strings"
	"testing"

	"bsmart/service/internal/nfc"
	"bsmart/service/internal/params"
)

func TestParseNoteFields(t *testing.T) {
	o := Parse("ưu tiên phép trừ, câu khó dần về cuối, tránh số tròn chục")
	if o.PreferOp != "sub" || !o.EasyToHard || !o.AvoidRoundResults {
		t.Errorf("unexpected opts: %+v", o)
	}
	o = Parse("ưu tiên phép cộng, câu khó dần")
	if o.PreferOp != "add" {
		t.Errorf("prefer_op = %q", o.PreferOp)
	}
	o = Parse("chỉ dùng số có 2 chữ số, tối đa 3 toán hạng")
	if len(o.Digits) != 1 || o.Digits[0] != 2 || o.MaxOperands != 3 || !o.hasMaxOperands || o.hasMinOperands {
		t.Errorf("unexpected opts: %+v", o)
	}
	empty := Parse("")
	if empty.PreferOp != "" || empty.EasyToHard || empty.HardToEasy || empty.AvoidRoundResults ||
		len(empty.Digits) != 0 || empty.Count != 0 || empty.hasMinOperands || empty.hasMaxOperands {
		t.Errorf("empty note should be empty: %+v", empty)
	}
}

func TestCleanNote(t *testing.T) {
	if got := Clean("Ưu tiên phép trừ. Mã yêu cầu: b45d74c4"); got != "Ưu tiên phép trừ" {
		t.Errorf("Clean = %q", got)
	}
	if got := Clean("ưu tiên phép trừ\ntránh số tròn chục"); got != "ưu tiên phép trừ, tránh số tròn chục" {
		t.Errorf("Clean multiline = %q", got)
	}
}

func TestParseNoteParity(t *testing.T) {
	type want struct {
		prefer       string
		easy         bool
		hard         bool
		avoid        bool
		digits       string
		minOp, maxOp string
		count        int
	}
	cases := map[string]want{
		"ưu tiên phép trừ, câu khó dần về cuối, tránh số tròn chục": {"sub", true, false, true, "", "", "", 0},
		"ưu tiên phép cộng, câu khó dần":                            {"add", true, false, false, "", "", "", 0},
		"chỉ dùng số có 2 chữ số, tối đa 3 toán hạng":               {"", false, false, false, "2", "", "3", 0},
		"từ 2 đến 4 toán hạng, gồm 15 câu":                          {"", false, false, false, "", "2", "4", 15},
		"chỉ số 1-2 chữ số, ít nhất 3 toán hạng":                    {"", false, false, false, "1,2", "3", "", 0},
		"khó trước dễ sau, nhiều phép trừ":                          {"sub", false, true, false, "", "", "", 0},
		"mỗi câu 3 toán hạng, 20 phép tính":                         {"", false, false, false, "", "3", "3", 20},
		"cộng nhiều hơn, tránh kết quả tròn":                        {"add", false, false, true, "", "", "", 0},
		"toàn số có 2 chữ số":                                       {"", false, false, false, "2", "", "", 0},
		"ưu tiên phép trừ và ưu tiên phép cộng":                     {"", false, false, false, "", "", "", 0},
		"gồm 15 câu, câu khó dần":                                   {"", true, false, false, "", "", "", 15},
		"":                                                          {"", false, false, false, "", "", "", 0},
	}
	for note, w := range cases {
		o := Parse(note)
		minOp, maxOp := "", ""
		if o.hasMinOperands {
			minOp = strconv.Itoa(o.MinOperands)
		}
		if o.hasMaxOperands {
			maxOp = strconv.Itoa(o.MaxOperands)
		}
		digits := ""
		for i, d := range o.Digits {
			if i > 0 {
				digits += ","
			}
			digits += strconv.Itoa(d)
		}
		if o.PreferOp != w.prefer || o.EasyToHard != w.easy || o.HardToEasy != w.hard ||
			o.AvoidRoundResults != w.avoid || digits != w.digits || minOp != w.minOp || maxOp != w.maxOp || o.Count != w.count {
			t.Errorf("Parse(%q) = %+v (digits %q min %q max %q); want %+v", note, o, digits, minOp, maxOp, w)
		}
	}
}

func TestNFDNoteParsesLikeNFC(t *testing.T) {
	nfcNote := "ưu tiên phép trừ, câu khó dần về cuối"
	nfdNote := decompose(nfcNote)
	if nfdNote == nfcNote {
		t.Fatal("decompose did not produce NFD text")
	}
	want := Parse(nfcNote)
	got := Parse(nfdNote)
	if got.PreferOp != want.PreferOp || got.EasyToHard != want.EasyToHard || got.AvoidRoundResults != want.AvoidRoundResults {
		t.Errorf("NFD parse = %+v; NFC = %+v", got, want)
	}
	if nfc.NFC(nfdNote) != nfcNote {
		t.Errorf("NFC(NFD) = %q; want %q", nfc.NFC(nfdNote), nfcNote)
	}
}

// decompose builds canonical NFD input (shape mark before tone mark) for the
// lowercase Vietnamese characters used in notes.
func decompose(s string) string {
	byRune := map[rune]string{
		'ă': "a\u0306", 'â': "a\u0302", 'ê': "e\u0302",
		'ô': "o\u0302", 'ơ': "o\u031b", 'ư': "u\u031b",
		'à': "a\u0300", 'á': "a\u0301", 'ả': "a\u0309", 'ã': "a\u0303", 'ạ': "a\u0323",
		'ằ': "a\u0306\u0300", 'ắ': "a\u0306\u0301", 'ẳ': "a\u0306\u0309", 'ẵ': "a\u0306\u0303", 'ặ': "a\u0306\u0323",
		'ầ': "a\u0302\u0300", 'ấ': "a\u0302\u0301", 'ẩ': "a\u0302\u0309", 'ẫ': "a\u0302\u0303", 'ậ': "a\u0302\u0323",
		'è': "e\u0300", 'é': "e\u0301", 'ẻ': "e\u0309", 'ẽ': "e\u0303", 'ẹ': "e\u0323",
		'ề': "e\u0302\u0300", 'ế': "e\u0302\u0301", 'ể': "e\u0302\u0309", 'ễ': "e\u0302\u0303", 'ệ': "e\u0302\u0323",
		'ì': "i\u0300", 'í': "i\u0301", 'ỉ': "i\u0309", 'ĩ': "i\u0303", 'ị': "i\u0323",
		'ò': "o\u0300", 'ó': "o\u0301", 'ỏ': "o\u0309", 'õ': "o\u0303", 'ọ': "o\u0323",
		'ồ': "o\u0302\u0300", 'ố': "o\u0302\u0301", 'ổ': "o\u0302\u0309", 'ỗ': "o\u0302\u0303", 'ộ': "o\u0302\u0323",
		'ờ': "o\u031b\u0300", 'ớ': "o\u031b\u0301", 'ở': "o\u031b\u0309", 'ỡ': "o\u031b\u0303", 'ợ': "o\u031b\u0323",
		'ù': "u\u0300", 'ú': "u\u0301", 'ủ': "u\u0309", 'ũ': "u\u0303", 'ụ': "u\u0323",
		'ừ': "u\u031b\u0300", 'ứ': "u\u031b\u0301", 'ử': "u\u031b\u0309", 'ữ': "u\u031b\u0303", 'ự': "u\u031b\u0323",
		'ỳ': "y\u0300", 'ý': "y\u0301", 'ỷ': "y\u0309", 'ỹ': "y\u0303", 'ỵ': "y\u0323",
		'đ': "đ",
	}
	var b strings.Builder
	for _, r := range s {
		if d, ok := byRune[r]; ok {
			b.WriteString(d)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func TestApplyParamsPrecedence(t *testing.T) {
	noteOpts := Parse("ưu tiên phép trừ, chỉ dùng số có 2 chữ số, tối đa 3 toán hạng")
	count := 12
	prefer := "add"
	digits := []int{3}
	out := ApplyParams(noteOpts, params.Params{Count: &count, PreferOp: prefer, Digits: digits})
	if out.PreferOp != "add" {
		t.Errorf("explicit prefer_op should override note, got %q", out.PreferOp)
	}
	if len(out.Digits) != 1 || out.Digits[0] != 3 {
		t.Errorf("explicit digits should override note, got %v", out.Digits)
	}
	if out.MaxOperands != 3 || !out.hasMaxOperands {
		t.Errorf("note max_operands should survive, got %+v", out)
	}
	if out.Count != 12 {
		t.Errorf("count = %d", out.Count)
	}
}

func TestParseNoteCountClampedToSkillMax(t *testing.T) {
	// SKILL.md §1.1: count valid range is 1..40.
	o := Parse("gồm 50 câu")
	if o.Count != params.MaxCount {
		t.Errorf("Count from note = %d, want %d (clamped)", o.Count, params.MaxCount)
	}
}
