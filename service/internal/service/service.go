// Package service orchestrates the deterministic pipeline: resolve inputs,
// parse the teacher note, generate, validate, persist and build the SSE event
// sequence.
package service

import (
	"strconv"
	"strings"
	"time"

	"bsmart/service/internal/curriculum"
	"bsmart/service/internal/generator"
	"bsmart/service/internal/model"
	"bsmart/service/internal/notes"
	"bsmart/service/internal/params"
	"bsmart/service/internal/storage"
)

// Input is the resolved set of structured request inputs.
type Input struct {
	Scope  curriculum.Scope
	Note   string
	Params params.Params
}

// Service wires a storage back-end to the generator pipeline.
type Service struct {
	store *storage.Store
}

// New returns a Service over store.
func New(store *storage.Store) *Service { return &Service{store: store} }

// Generate produces and stores a worksheet. When excludeID names a previous
// worksheet, a second seed is tried until the overlap is at most one problem
// so "tạo đề khác" really yields a different combination.
func (s *Service) Generate(input Input, excludeID string, seed int64) (*model.Worksheet, int, error) {
	t0 := time.Now()
	scope := input.Scope
	effectiveNote := notes.Clean(input.Note)
	noteOpts := notes.ApplyParams(notes.Parse(effectiveNote), input.Params)

	var avoid map[string]bool
	if excludeID = strings.TrimSpace(excludeID); excludeID != "" {
		if prev, ok := s.store.Get(excludeID); ok {
			avoid = make(map[string]bool, len(prev.Problems))
			for _, p := range prev.Problems {
				avoid[generator.ProblemKey(p.Numbers, p.Ops)] = true
			}
		}
	}

	result := generator.Generate(scope, seed, noteOpts)
	if len(result.Issues) == 0 && avoid != nil {
		for attempt := 1; attempt <= 5; attempt++ {
			overlap := 0
			for _, p := range result.Problems {
				if avoid[generator.ProblemKey(p.Numbers, p.Ops)] {
					overlap++
				}
			}
			if overlap <= 1 {
				break
			}
			result = generator.Generate(scope, result.Seed+104729*int64(attempt), noteOpts)
			if len(result.Issues) > 0 {
				break
			}
		}
	}
	if len(result.Issues) > 0 {
		return nil, 0, &GenerateError{Issues: result.Issues}
	}

	elapsedMs := int(time.Since(t0).Milliseconds())
	if elapsedMs < 0 {
		elapsedMs = 0
	}
	meta := model.WsMeta{
		Title:      model.DefaultTitle,
		ScopeLabel: scope.Label(),
		Scope:      scope,
		Note:       effectiveNote,
		Seed:       result.Seed,
		Model:      "algorithm",
		Generator:  "algorithm",
		Usage:      model.ZeroUsage,
		ElapsedMs:  elapsedMs,
		Notes:      result.Notes,
	}
	record, err := s.store.Save(meta, result.Problems)
	if err != nil {
		return nil, elapsedMs, err
	}
	return record, elapsedMs, nil
}

// GenerateError is returned when the generator cannot produce a valid sheet.
type GenerateError struct{ Issues []string }

func (e *GenerateError) Error() string { return "Không sinh được đề hợp lệ" }

// SummaryText is the one-line notification shown with a generated worksheet.
func SummaryText(ws *model.Worksheet) string {
	text := "Đã tạo đề " + strconv.Itoa(len(ws.Problems)) + " câu cho phạm vi " + ws.ScopeLabel +
		" (phủ " + strconv.Itoa(len(ws.LessonsCovered)) + "/" + strconv.Itoa(ws.Scope.End-ws.Scope.Start+1) + " bài học)."
	if !ws.Scope.SubtractionAllowed() {
		text += " Học sinh chưa học phép trừ (từ bài 10) nên đề chỉ gồm phép cộng."
	}
	return text
}

// Event is one SSE event, marshalled as the `data:` JSON payload.
type Event map[string]any

// Stream produces the SSE event sequence for a request: meta, worksheet, done
// (or error when generation fails).
func (s *Service) Stream(input Input, sessionID, excludeID string) []Event {
	if sessionID == "" {
		sessionID = storage.RandomHex(32)
	}
	metaEvent := Event{"type": "meta", "session_id": sessionID}
	record, elapsedMs, err := s.Generate(input, excludeID, 0)
	if err != nil {
		return append([]Event{metaEvent}, Event{"type": "error", "message": err.Error()})
	}
	return []Event{
		metaEvent,
		{"type": "worksheet", "worksheet": record},
		{"type": "done", "text": SummaryText(record), "elapsed_ms": elapsedMs, "worksheet_id": record.ID},
	}
}
