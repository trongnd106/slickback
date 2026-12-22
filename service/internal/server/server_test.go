package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bsmart/service/internal/params"
	"bsmart/service/internal/storage"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "worksheets"), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := `[{"id":"20260101-000000-abcdef","title":"Đề cũ","scope_label":"bài 1-5","note":"","created_at":1.5,"extra_field":42}]`
	if err := os.WriteFile(filepath.Join(dir, "index.json"), []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := New(storage.New(dir))
	ts := httptest.NewServer(srv.Handler([]string{"*"}))
	t.Cleanup(ts.Close)
	return ts
}

func parseSSE(raw string) []map[string]any {
	events := []map[string]any{}
	for _, block := range strings.Split(raw, "\n\n") {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		var dataLines []string
		for _, line := range strings.Split(block, "\n") {
			if strings.HasPrefix(line, "data:") {
				dataLines = append(dataLines, strings.TrimSpace(line[5:]))
			}
		}
		payload := strings.Join(dataLines, "\n")
		if payload == "" {
			continue
		}
		var ev map[string]any
		if err := json.Unmarshal([]byte(payload), &ev); err == nil {
			events = append(events, ev)
		}
	}
	return events
}

func TestHTTPEndpoints(t *testing.T) {
	ts := newTestServer(t)

	get := func(path string) (*http.Response, []byte) {
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp, b
	}
	post := func(path, body string) (*http.Response, []byte) {
		resp, err := http.Post(ts.URL+path, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp, b
	}

	resp, body := get("/api/health")
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"ok":true`) || resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("health: %d %s", resp.StatusCode, body)
	}

	resp, body = get("/api/meta")
	var meta map[string]any
	if err := json.Unmarshal(body, &meta); err != nil || resp.StatusCode != 200 {
		t.Fatalf("meta: %d %v", resp.StatusCode, err)
	}
	for _, k := range []string{"lessons", "problem_count", "modes", "fields"} {
		if _, ok := meta[k]; !ok {
			t.Errorf("meta missing key %s", k)
		}
	}
	for _, gone := range []string{"template", "generate_hint", "regenerate_hint"} {
		if _, ok := meta[gone]; ok {
			t.Errorf("meta must not carry prompt field %s", gone)
		}
	}
	if len(meta["lessons"].([]any)) != 26 || len(meta["fields"].([]any)) != 12 {
		t.Errorf("meta lessons/fields count wrong")
	}

	// 422 for range missing b
	resp, body = post("/api/chat/stream", `{"mode":"range","a":5}`)
	if resp.StatusCode != 422 || !strings.Contains(string(body), "mode=range requires a and b") {
		t.Errorf("range missing b: %d %s", resp.StatusCode, body)
	}

	// SSE stream: sequence + field shapes
	resp, body = post("/api/chat/stream", `{"mode":"upto","n":12,"note":"ưu tiên phép trừ, câu khó dần"}`)
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("stream: %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	events := parseSSE(string(body))
	wantTypes := []string{"meta", "worksheet", "done"}
	if len(events) != len(wantTypes) {
		t.Fatalf("got %d events, want %d: %s", len(events), len(wantTypes), body)
	}
	for i, typ := range wantTypes {
		if events[i]["type"] != typ {
			t.Errorf("event %d = %v, want %s", i, events[i]["type"], typ)
		}
	}
	if events[0]["model"] != nil || events[0]["session_id"] == nil || events[0]["session_id"] == "" {
		t.Errorf("meta event: %v", events[0])
	}
	ws := events[1]["worksheet"].(map[string]any)
	for _, k := range []string{"id", "title", "subtitle", "scope_label", "scope", "note", "seed", "created_at", "model", "generator", "usage", "elapsed_ms", "notes", "problems", "answers", "files", "markdown", "lessons_covered"} {
		if _, ok := ws[k]; !ok {
			t.Errorf("worksheet missing key %s", k)
		}
	}
	if ws["scope_label"] != "bài 1-12" || ws["model"] != "algorithm" {
		t.Errorf("worksheet meta: %v %v", ws["scope_label"], ws["model"])
	}
	p0 := ws["problems"].([]any)[0].(map[string]any)
	for _, k := range []string{"problem", "numbers", "ops", "final_result", "num_operands", "num_digits", "lessons_used", "coverage", "steps"} {
		if _, ok := p0[k]; !ok {
			t.Errorf("problem missing key %s", k)
		}
	}
	st0 := p0["steps"].([]any)[0].(map[string]any)
	for _, k := range []string{"step", "op", "A", "B", "R", "x", "b", "technique", "lesson", "lesson_name"} {
		if _, ok := st0[k]; !ok {
			t.Errorf("step missing key %s", k)
		}
	}
	done := events[2]
	if done["text"] == "" || done["worksheet_id"] != ws["id"] {
		t.Errorf("done event: %v", done)
	}
	if _, ok := done["elapsed_ms"].(float64); !ok {
		t.Errorf("done elapsed_ms missing")
	}
	wsID := ws["id"].(string)

	// /api/generate
	resp, body = post("/api/generate", `{"mode":"range","a":10,"b":15,"unknown_extra":true}`)
	var gen map[string]any
	if err := json.Unmarshal(body, &gen); err != nil || resp.StatusCode != 200 {
		t.Fatalf("generate: %d %s", resp.StatusCode, body)
	}
	if gen["worksheet"] == nil || gen["text"] == "" {
		t.Errorf("generate response shape: %v", gen)
	}
	if gen["worksheet"].(map[string]any)["scope_label"] != "bài 10-15" {
		t.Errorf("range label: %v", gen["worksheet"].(map[string]any)["scope_label"])
	}

	// list + detail + delete
	resp, body = get("/api/worksheets")
	var list struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(body, &list); err != nil || len(list.Items) != 3 {
		t.Errorf("list: %d %s", len(list.Items), body)
	}
	resp, body = get("/api/worksheets/" + wsID)
	if resp.StatusCode != 200 || !strings.Contains(string(body), wsID) {
		t.Errorf("detail: %d", resp.StatusCode)
	}
	resp, body = get("/api/worksheets/nope-does-not-exist")
	if resp.StatusCode != 404 || !strings.Contains(string(body), "Không tìm thấy đề") {
		t.Errorf("missing detail: %d %s", resp.StatusCode, body)
	}

	// downloads
	resp, body = get("/downloads/" + wsID + "/worksheet.pdf")
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "application/pdf" {
		t.Errorf("pdf download: %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	wantCD := `filename="bsmart-de-` + wsID + `.pdf"`
	if !strings.Contains(resp.Header.Get("Content-Disposition"), wantCD) {
		t.Errorf("pdf disposition = %q", resp.Header.Get("Content-Disposition"))
	}
	resp, _ = get("/api/worksheets/" + wsID + "/download/worksheet.docx")
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Disposition"), "bsmart-de-"+wsID+".docx") {
		t.Errorf("docx download: %d %s", resp.StatusCode, resp.Header.Get("Content-Disposition"))
	}
	resp, _ = get("/downloads/" + wsID + "/answers.md")
	if !strings.Contains(resp.Header.Get("Content-Disposition"), "bsmart-dap-an-"+wsID+".md") {
		t.Errorf("answers disposition: %q", resp.Header.Get("Content-Disposition"))
	}
	resp, _ = get("/downloads/" + wsID + "/worksheet.json")
	if resp.StatusCode != 200 || !strings.Contains(resp.Header.Get("Content-Disposition"), `filename="worksheet.json"`) {
		t.Errorf("json disposition: %q", resp.Header.Get("Content-Disposition"))
	}
	resp, _ = get("/downloads/" + wsID + "/..%2Findex.json")
	if resp.StatusCode != 404 {
		t.Errorf("traversal should 404, got %d", resp.StatusCode)
	}
	resp, _ = get("/api/worksheets/" + wsID)
	if resp.StatusCode != 200 {
		t.Fatal("expected detail before delete")
	}
	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/api/worksheets/"+wsID, nil)
	dresp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	dresp.Body.Close()
	if dresp.StatusCode != 200 {
		t.Errorf("delete: %d", dresp.StatusCode)
	}
	resp, _ = get("/api/worksheets/" + wsID)
	if resp.StatusCode != 404 {
		t.Errorf("deleted worksheet should 404")
	}
}

func TestMetaPayloadShape(t *testing.T) {
	m := MetaPayload()
	if m["problem_count"] != params.DefaultCount {
		t.Errorf("problem_count: %v", m["problem_count"])
	}
	fields := m["fields"].([]MetaField)
	if len(fields) != 12 {
		t.Fatalf("fields = %d", len(fields))
	}
	byName := map[string]MetaField{}
	for _, f := range fields {
		byName[f.Name] = f
	}
	if *byName["count"].Default != 20 || *byName["min_operands"].Min != 2 || *byName["n"].Max != 26 {
		t.Errorf("field bounds wrong")
	}
	if byName["prefer_op"].Default == nil || byName["easy_to_hard"].Default == nil {
		t.Errorf("option defaults missing")
	}
	if _, ok := m["template"]; ok {
		t.Errorf("meta must not expose a prompt template")
	}
	data, _ := json.Marshal(m)
	var decoded map[string]any
	_ = json.Unmarshal(data, &decoded)
	f0 := decoded["fields"].([]any)[8].(map[string]any)
	if f0["name"] != "prefer_op" {
		t.Fatalf("field order changed: %v", f0["name"])
	}
	if def, ok := f0["default"]; !ok || def != "" {
		t.Errorf("prefer_op default not emitted as empty string: %v %v", def, ok)
	}
	if opts, ok := f0["options"].([]any); !ok || len(opts) != 3 {
		t.Errorf("prefer_op options: %v", f0["options"])
	}
}
