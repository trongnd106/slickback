package server

import (
	"bsmart/service/internal/curriculum"
	"bsmart/service/internal/params"
)

// Form schema served to the frontend (/api/meta): only the structured fields
// the service actually consumes. No prompt template — the API takes
// JSON fields directly.

type lessonEntry struct {
	Lesson int    `json:"lesson"`
	Name   string `json:"name"`
}

type optionEntry struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// MetaField is one form field description (mirrors app/src/api.ts MetaField).
type MetaField struct {
	Name        string         `json:"name"`
	Label       string         `json:"label"`
	Type        string         `json:"type"`
	Min         *int           `json:"min,omitempty"`
	Max         *int           `json:"max,omitempty"`
	Default     *any           `json:"default,omitempty"`
	Optional    bool           `json:"optional,omitempty"`
	Options     any            `json:"options,omitempty"`
	Placeholder string         `json:"placeholder,omitempty"`
	VisibleWhen map[string]any `json:"visible_when,omitempty"`
}

func intPtr(v int) *int { return &v }
func anyPtr(v any) *any { return &v }

// MetaPayload builds the /api/meta response body.
func MetaPayload() map[string]any {
	lessons := make([]lessonEntry, 0, curriculum.MaxLesson)
	for n := curriculum.MinLesson; n <= curriculum.MaxLesson; n++ {
		lessons = append(lessons, lessonEntry{Lesson: n, Name: curriculum.LessonDescriptions[n]})
	}
	fields := []MetaField{
		{Name: "mode", Label: "Phạm vi", Type: "select", Options: []optionEntry{{"upto", "Học tới bài N"}, {"range", "Ôn khoảng bài A-B"}}, Default: anyPtr("upto")},
		{Name: "n", Label: "Học tới bài", Type: "int", Min: intPtr(1), Max: intPtr(26), Default: anyPtr(12), VisibleWhen: map[string]any{"mode": "upto"}},
		{Name: "a", Label: "Từ bài", Type: "int", Min: intPtr(1), Max: intPtr(26), Default: anyPtr(10), VisibleWhen: map[string]any{"mode": "range"}},
		{Name: "b", Label: "Đến bài", Type: "int", Min: intPtr(1), Max: intPtr(26), Default: anyPtr(15), VisibleWhen: map[string]any{"mode": "range"}},
		{Name: "count", Label: "Số phép tính", Type: "int", Min: intPtr(params.MinCount), Max: intPtr(params.MaxCount), Default: anyPtr(params.DefaultCount), Optional: true, Placeholder: "Mặc định 20"},
		{Name: "min_operands", Label: "Số toán hạng tối thiểu", Type: "int", Min: intPtr(2), Max: intPtr(5), Default: anyPtr(2), Optional: true},
		{Name: "max_operands", Label: "Số toán hạng tối đa", Type: "int", Min: intPtr(2), Max: intPtr(5), Default: anyPtr(5), Optional: true},
		{Name: "digits", Label: "Số chữ số", Type: "multiselect", Options: []int{1, 2, 3}, Default: anyPtr([]int{1, 2, 3}), Optional: true},
		{Name: "prefer_op", Label: "Ưu tiên toán tử", Type: "select", Options: []optionEntry{{"", "Cân bằng"}, {"add", "Ưu tiên cộng"}, {"sub", "Ưu tiên trừ"}}, Default: anyPtr(""), Optional: true},
		{Name: "easy_to_hard", Label: "Câu khó dần về cuối", Type: "bool", Default: anyPtr(false), Optional: true},
		{Name: "avoid_round_results", Label: "Tránh kết quả tròn chục", Type: "bool", Default: anyPtr(false), Optional: true},
		{Name: "note", Label: "Ghi chú", Type: "textarea", Placeholder: "VD: ưu tiên phép trừ, câu khó dần về cuối...", Optional: true},
	}
	return map[string]any{
		"lessons":       lessons,
		"problem_count": params.DefaultCount,
		"modes": []optionEntry{
			{Value: "upto", Label: "Học tới bài N"},
			{Value: "range", Label: "Ôn khoảng bài A-B"},
		},
		"fields": fields,
	}
}
