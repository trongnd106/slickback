// Package model holds the JSON payload types shared by the API, storage and
// renderer. Field names/tags match what app/src/api.ts consumes.
package model

import "bsmart/service/internal/curriculum"

// DefaultTitle is the title of every generated worksheet.
const DefaultTitle = "Đề luyện tính nhẩm Bsmart"

// GenStep is one generated 2-operand step.
type GenStep struct {
	Step       int    `json:"step"`
	Op         string `json:"op"`
	A          int    `json:"A"`
	B          int    `json:"B"`
	R          int    `json:"R"`
	X          int    `json:"x"`
	B_         int    `json:"b"`
	Technique  string `json:"technique"`
	Lesson     int    `json:"lesson"`
	LessonName string `json:"lesson_name"`
}

// Problem is one generated exercise.
type Problem struct {
	Problem     string    `json:"problem"`
	Numbers     []int     `json:"numbers"`
	Ops         []string  `json:"ops"`
	Steps       []GenStep `json:"steps"`
	FinalResult int       `json:"final_result"`
	NumOperands int       `json:"num_operands"`
	NumDigits   int       `json:"num_digits"`
	LessonsUsed []int     `json:"lessons_used"`
	Coverage    string    `json:"coverage"`
}

// Usage is the (always zero) token usage block the frontend expects.
type Usage struct {
	PromptTokens     int     `json:"prompt_tokens"`
	CompletionTokens int     `json:"completion_tokens"`
	CachedTokens     int     `json:"cached_tokens"`
	TotalTokens      int     `json:"total_tokens"`
	LLMCalls         int     `json:"llm_calls"`
	CostUnits        float64 `json:"cost_units"`
}

// ZeroUsage is the zero-valued Usage used for every worksheet.
var ZeroUsage = Usage{}

// WsMeta is the worksheet metadata shared by the stored record, the
// worksheet.json artifact and the markdown renderer.
type WsMeta struct {
	ID         string           `json:"id"`
	Title      string           `json:"title"`
	Subtitle   string           `json:"subtitle"`
	ScopeLabel string           `json:"scope_label"`
	Scope      curriculum.Scope `json:"scope"`
	Note       string           `json:"note"`
	Seed       int64            `json:"seed"`
	CreatedAt  float64          `json:"created_at"`
	Model      string           `json:"model"`
	Generator  string           `json:"generator"`
	Usage      Usage            `json:"usage"`
	ElapsedMs  int              `json:"elapsed_ms"`
	Notes      []string         `json:"notes"`
}

// Artifact is one downloadable file entry in a worksheet record.
type Artifact struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Label string `json:"label"`
	Mime  string `json:"mime"`
	Size  int    `json:"size"`
}

// Worksheet is the full worksheet record stored in manifest.json and returned
// by the API (matches app/src/api.ts Worksheet).
type Worksheet struct {
	WsMeta
	Problems       []Problem           `json:"problems"`
	Answers        []int               `json:"answers"`
	Files          map[string]Artifact `json:"files"`
	Markdown       string              `json:"markdown"`
	LessonsCovered []int               `json:"lessons_covered"`
}
