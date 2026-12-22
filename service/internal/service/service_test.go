package service

import (
	"os"
	"path/filepath"
	"testing"

	"bsmart/service/internal/curriculum"
	"bsmart/service/internal/generator"
	"bsmart/service/internal/params"
	"bsmart/service/internal/storage"
)

func tempStore(t *testing.T) *storage.Store {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "worksheets"), 0o755); err != nil {
		t.Fatal(err)
	}
	return storage.New(dir)
}

func TestExcludeAvoidsOverlap(t *testing.T) {
	svc := New(tempStore(t))
	scope := curriculum.ScopeFromUpto(12)
	input := Input{Scope: scope, Note: "", Params: params.Params{}}
	first, _, err := svc.Generate(input, "", 12345)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := svc.Generate(input, first.ID, 12346)
	if err != nil {
		t.Fatal(err)
	}
	overlap := 0
	keys := map[string]bool{}
	for _, p := range first.Problems {
		keys[generator.ProblemKey(p.Numbers, p.Ops)] = true
	}
	for _, p := range second.Problems {
		if keys[generator.ProblemKey(p.Numbers, p.Ops)] {
			overlap++
		}
	}
	if overlap > 1 {
		t.Errorf("exclude_worksheet_id overlap = %d, want <= 1", overlap)
	}
}

func TestStreamSequence(t *testing.T) {
	svc := New(tempStore(t))
	input := Input{Scope: curriculum.ScopeFromUpto(5), Params: params.Params{}}
	events := svc.Stream(input, "", "")
	want := []string{"meta", "worksheet", "done"}
	if len(events) != len(want) {
		t.Fatalf("got %d events, want %d", len(events), len(want))
	}
	for i, typ := range want {
		if events[i]["type"] != typ {
			t.Errorf("event %d = %v, want %s", i, events[i]["type"], typ)
		}
	}
}
