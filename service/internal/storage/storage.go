// Package storage persists worksheets under <root>/worksheets/<id>/ with a
// manifest.json plus rendered artifacts; index.json keeps the summary list for
// the library screen. index.json is read-modify-written as a generic JSON
// array so legacy items (unknown fields) are preserved verbatim.
package storage

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"bsmart/service/internal/model"
	"bsmart/service/internal/render"
)

var indexMu sync.Mutex

// Store is a worksheet library rooted at `root`.
type Store struct {
	root string
}

// New returns a Store rooted at root (conf.json storage_dir).
func New(root string) *Store {
	return &Store{root: root}
}

// Root returns the storage root path.
func (s *Store) Root() string { return s.root }

// WorksheetsDir returns the directory holding per-worksheet folders.
func (s *Store) WorksheetsDir() string { return filepath.Join(s.root, "worksheets") }

func (s *Store) indexPath() string { return filepath.Join(s.root, "index.json") }

// EnsureDirs creates the worksheets directory when missing.
func (s *Store) EnsureDirs() error { return os.MkdirAll(s.WorksheetsDir(), 0o755) }

// readIndex returns the raw items array so unknown/legacy fields survive a
// read-modify-write cycle.
func (s *Store) readIndex() []map[string]any {
	data, err := os.ReadFile(s.indexPath())
	if err != nil {
		return []map[string]any{}
	}
	var items []map[string]any
	if err := json.Unmarshal(data, &items); err != nil {
		return []map[string]any{}
	}
	if items == nil {
		items = []map[string]any{}
	}
	return items
}

func (s *Store) writeIndex(items []map[string]any) error {
	dir := filepath.Dir(s.indexPath())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// Disable HTML escaping so "<" and "&" stay readable in the stored file.
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(items); err != nil {
		return err
	}
	tmp := s.indexPath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(buf.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.indexPath())
}

// RandomHex returns n hex characters (used for session ids).
func RandomHex(n int) string {
	b := make([]byte, (n+1)/2)
	if _, err := rand.Read(b); err != nil {
		// Fallback: time-based suffix; ids only need uniqueness.
		return hex.EncodeToString([]byte(time.Now().Format("150405.000000")))[:n]
	}
	return hex.EncodeToString(b)[:n]
}

func newWorksheetID() string {
	return time.Now().Format("20060102-150405") + "-" + RandomHex(6)
}

// Save persists a generated worksheet and its artifacts, then prepends its
// summary to index.json.
func (s *Store) Save(meta model.WsMeta, problems []model.Problem) (*model.Worksheet, error) {
	if meta.Title == "" {
		meta.Title = model.DefaultTitle
	}
	if meta.CreatedAt == 0 {
		meta.CreatedAt = float64(time.Now().UnixNano()) / 1e9
	}
	if meta.Notes == nil {
		meta.Notes = []string{}
	}
	if meta.Generator == "" {
		meta.Generator = "algorithm"
	}
	wsID := meta.ID
	if wsID == "" {
		wsID = newWorksheetID()
		meta.ID = wsID
	}
	meta.Subtitle = meta.ScopeLabel

	outDir := filepath.Join(s.WorksheetsDir(), wsID)
	files, err := render.BuildArtifacts(outDir, wsID, &meta, problems)
	if err != nil {
		return nil, err
	}
	answers := make([]int, 0, len(problems))
	lessons := map[int]bool{}
	for _, p := range problems {
		answers = append(answers, p.FinalResult)
		for _, l := range p.LessonsUsed {
			lessons[l] = true
		}
	}
	lessonsCovered := make([]int, 0, len(lessons))
	for l := range lessons {
		lessonsCovered = append(lessonsCovered, l)
	}
	sort.Ints(lessonsCovered)

	record := &model.Worksheet{
		WsMeta:         meta,
		Problems:       problems,
		Answers:        answers,
		Files:          files,
		Markdown:       render.WorksheetMarkdown(&meta, problems),
		LessonsCovered: lessonsCovered,
	}

	manifestPath := filepath.Join(outDir, "manifest.json")
	if err := writeJSONFile(manifestPath, record); err != nil {
		return nil, err
	}

	summary := map[string]any{
		"id":              record.ID,
		"title":           record.Title,
		"subtitle":        record.Subtitle,
		"scope_label":     record.ScopeLabel,
		"scope":           record.Scope,
		"note":            record.Note,
		"seed":            record.Seed,
		"created_at":      record.CreatedAt,
		"model":           record.Model,
		"elapsed_ms":      record.ElapsedMs,
		"files":           record.Files,
		"lessons_covered": record.LessonsCovered,
		"notes":           record.Notes,
		"problem_count":   len(problems),
		"preview":         previewStrings(problems),
	}

	indexMu.Lock()
	defer indexMu.Unlock()
	items := s.readIndex()
	filtered := make([]map[string]any, 0, len(items)+1)
	filtered = append(filtered, summary)
	for _, it := range items {
		if id, _ := it["id"].(string); id != wsID {
			filtered = append(filtered, it)
		}
	}
	if err := s.writeIndex(filtered); err != nil {
		return nil, err
	}
	return record, nil
}

func previewStrings(problems []model.Problem) []string {
	n := len(problems)
	if n > 3 {
		n = 3
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, problems[i].Problem)
	}
	return out
}

func writeJSONFile(path string, v any) error {
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(buf.String()), 0o644)
}

// List returns index summaries, filtered by q over title/scope_label/note/id.
func (s *Store) List(query string) []map[string]any {
	indexMu.Lock()
	items := s.readIndex()
	indexMu.Unlock()
	if query == "" {
		if items == nil {
			return []map[string]any{}
		}
		return items
	}
	q := strings.ToLower(strings.TrimSpace(query))
	out := []map[string]any{}
	for _, it := range items {
		parts := make([]string, 0, 4)
		for _, k := range []string{"title", "scope_label", "note", "id"} {
			parts = append(parts, stringifyAny(it[k]))
		}
		hay := strings.ToLower(strings.Join(parts, " "))
		if strings.Contains(hay, q) {
			out = append(out, it)
		}
	}
	return out
}

func stringifyAny(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return ""
		}
		return string(b)
	}
}

// SafeID reports whether wsID is a safe worksheet folder name.
func SafeID(wsID string) bool {
	if wsID == "" || len(wsID) >= 80 {
		return false
	}
	for _, c := range wsID {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// Get loads a stored worksheet by id.
func (s *Store) Get(wsID string) (*model.Worksheet, bool) {
	if !SafeID(wsID) {
		return nil, false
	}
	path := filepath.Join(s.WorksheetsDir(), wsID, "manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var rec model.Worksheet
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, false
	}
	// Legacy records may lack fields; normalise lists.
	if rec.Notes == nil {
		rec.Notes = []string{}
	}
	if rec.Files == nil {
		rec.Files = map[string]model.Artifact{}
	}
	if rec.Problems == nil {
		rec.Problems = []model.Problem{}
	}
	if rec.Answers == nil {
		rec.Answers = []int{}
	}
	if rec.LessonsCovered == nil {
		rec.LessonsCovered = []int{}
	}
	return &rec, true
}

// Delete removes a worksheet folder and its index entry.
func (s *Store) Delete(wsID string) bool {
	if !SafeID(wsID) {
		return false
	}
	wsDir := filepath.Join(s.WorksheetsDir(), wsID)
	if _, err := os.Stat(wsDir); err != nil {
		return false
	}
	if err := os.RemoveAll(wsDir); err != nil {
		return false
	}
	indexMu.Lock()
	defer indexMu.Unlock()
	items := s.readIndex()
	filtered := make([]map[string]any, 0, len(items))
	for _, it := range items {
		if id, _ := it["id"].(string); id != wsID {
			filtered = append(filtered, it)
		}
	}
	_ = s.writeIndex(filtered)
	return true
}

// ArtifactPath resolves a safe artifact path inside one worksheet folder.
func (s *Store) ArtifactPath(wsID, filename string) (string, bool) {
	if !SafeID(wsID) || strings.Contains(filename, "/") || strings.Contains(filename, "\\") || strings.Contains(filename, "..") || filename == "" {
		return "", false
	}
	path := filepath.Join(s.WorksheetsDir(), wsID, filename)
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return "", false
	}
	return path, true
}
