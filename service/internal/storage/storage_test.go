package storage

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bsmart/service/internal/curriculum"
	"bsmart/service/internal/generator"
	"bsmart/service/internal/model"
	"bsmart/service/internal/notes"
)

func withTempStorage(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	// Seed a legacy index item to verify preservation of unknown fields.
	seed := `[{"id":"20260101-000000-abcdef","title":"Đề cũ","scope_label":"bài 1-5","note":"","created_at":1.5,"extra_field":42}]`
	if err := os.WriteFile(filepath.Join(dir, "index.json"), []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	return New(dir), dir
}

func TestStorageRoundTripAndIndexPreservation(t *testing.T) {
	st, dir := withTempStorage(t)
	scope := curriculum.ScopeFromUpto(12)
	meta := model.WsMeta{Title: model.DefaultTitle, ScopeLabel: scope.Label(), Scope: scope, Seed: 1, Model: "algorithm", Generator: "algorithm", Usage: model.ZeroUsage, Notes: []string{}}
	rec, err := st.Save(meta, generator.Generate(scope, 1, notes.Options{}).Problems)
	if err != nil {
		t.Fatal(err)
	}
	if !SafeID(rec.ID) {
		t.Errorf("unsafe id %q", rec.ID)
	}
	if len(rec.Files) != 5 {
		t.Errorf("files = %v", rec.Files)
	}
	for name, f := range rec.Files {
		if f.Size <= 0 {
			t.Errorf("%s size = %d", name, f.Size)
		}
		if f.Path != "/downloads/"+rec.ID+"/"+name {
			t.Errorf("%s path = %q", name, f.Path)
		}
	}
	if rec.Files["worksheet.pdf"].Size < 1024 || rec.Files["worksheet.docx"].Size < 1024 {
		t.Errorf("pdf/docx too small: %d/%d", rec.Files["worksheet.pdf"].Size, rec.Files["worksheet.docx"].Size)
	}
	if !strings.Contains(rec.Markdown, "# Đề luyện tính nhẩm Bsmart") || !strings.Contains(rec.Markdown, rec.Problems[0].Problem) {
		t.Errorf("unexpected markdown: %q", rec.Markdown)
	}

	// index.json: newest first, legacy item preserved with its extra field.
	data, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var items []map[string]any
	if err := json.Unmarshal(data, &items); err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("index items = %d, want 2", len(items))
	}
	if items[0]["id"] != rec.ID {
		t.Errorf("newest item should be first, got %v", items[0]["id"])
	}
	if items[1]["id"] != "20260101-000000-abcdef" || items[1]["extra_field"] == nil {
		t.Errorf("legacy item not preserved: %v", items[1])
	}
	if pc, ok := items[0]["problem_count"].(float64); !ok || int(pc) != 20 {
		t.Errorf("summary problem_count = %v", items[0]["problem_count"])
	}
	if preview, ok := items[0]["preview"].([]any); !ok || len(preview) != 3 {
		t.Errorf("summary preview = %v", items[0]["preview"])
	}

	// list/get/search
	if got := st.List(""); len(got) != 2 {
		t.Errorf("list = %d", len(got))
	}
	if got := st.List("ĐỀ CŨ"); len(got) != 1 {
		t.Errorf("case-insensitive search failed: %d", len(got))
	}
	if got, ok := st.Get(rec.ID); !ok || got.ID != rec.ID || len(got.Problems) != 20 {
		t.Errorf("get failed: %v %v", got, ok)
	}
	if _, ok := st.Get("../etc"); ok {
		t.Error("unsafe id should not load")
	}
	if _, ok := st.ArtifactPath(rec.ID, "../index.json"); ok {
		t.Error("path traversal should be rejected")
	}
	if _, ok := st.ArtifactPath(rec.ID, "worksheet.pdf"); !ok {
		t.Error("artifact should exist")
	}

	// delete removes dir and index entry, keeps the legacy item
	if !st.Delete(rec.ID) {
		t.Fatal("delete failed")
	}
	if _, ok := st.Get(rec.ID); ok {
		t.Error("deleted worksheet still loadable")
	}
	if got := st.List(""); len(got) != 1 {
		t.Errorf("after delete: %d items", len(got))
	}
}

func TestArtifactsContentPARITY(t *testing.T) {
	st, _ := withTempStorage(t)
	scope := curriculum.ScopeFromUpto(12)
	meta := model.WsMeta{Title: model.DefaultTitle, ScopeLabel: scope.Label(), Scope: scope, Seed: 1, Model: "algorithm", Generator: "algorithm", Usage: model.ZeroUsage, Notes: []string{}}
	rec, err := st.Save(meta, generator.Generate(scope, 1, notes.Options{}).Problems)
	if err != nil {
		t.Fatal(err)
	}
	wsDir := filepath.Join(st.WorksheetsDir(), rec.ID)

	pdf, err := os.ReadFile(filepath.Join(wsDir, "worksheet.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Error("pdf missing header")
	}
	if bytes.Contains(pdf, []byte("Roboto")) || bytes.Contains(pdf, []byte("Helvetica")) {
		t.Error("pdf should use the embedded DejaVu UTF-8 font")
	}

	docx, err := os.ReadFile(filepath.Join(wsDir, "worksheet.docx"))
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		t.Fatalf("docx is not a valid zip: %v", err)
	}
	names := map[string]bool{}
	docXML := ""
	for _, f := range zr.File {
		names[f.Name] = true
		if f.Name == "word/document.xml" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			docXML = string(b)
		}
	}
	for _, want := range []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml", "word/_rels/document.xml.rels"} {
		if !names[want] {
			t.Errorf("docx missing %s", want)
		}
	}
	if !strings.Contains(docXML, "Đề luyện tính nhẩm Bsmart") || !strings.Contains(docXML, "Đáp án") || !strings.Contains(docXML, "Bảng chú thích") {
		t.Errorf("docx document.xml missing Vietnamese content")
	}
	if !strings.Contains(docXML, rec.Problems[0].Problem) {
		t.Errorf("docx missing problem text")
	}

	md, _ := os.ReadFile(filepath.Join(wsDir, "worksheet.md"))
	if !strings.HasPrefix(string(md), "# Đề luyện tính nhẩm Bsmart") || !strings.Contains(string(md), "1) ") {
		t.Errorf("unexpected worksheet.md: %q", md)
	}
	ans, _ := os.ReadFile(filepath.Join(wsDir, "answers.md"))
	if !strings.Contains(string(ans), "# Đáp án") || !strings.Contains(string(ans), "Bảng chú thích bài học / kỹ thuật") {
		t.Errorf("unexpected answers.md: %q", ans)
	}
}
