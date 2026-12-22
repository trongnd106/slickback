// Package server exposes the deterministic worksheet engine over HTTP:
// JSON endpoints for meta/worksheets/downloads plus an SSE generate stream.
package server

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"bsmart/service/internal/curriculum"
	"bsmart/service/internal/model"
	"bsmart/service/internal/params"
	"bsmart/service/internal/service"
	"bsmart/service/internal/storage"
)

// Server holds the dependencies shared by the HTTP handlers.
type Server struct {
	store   *storage.Store
	service *service.Service
}

// New builds a Server over a storage root.
func New(store *storage.Store) *Server {
	return &Server{store: store, service: service.New(store)}
}

// Handler returns the full routed handler with CORS applied.
func (s *Server) Handler(corsOrigins []string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/meta", s.handleMeta)
	mux.HandleFunc("/api/worksheets", s.handleWorksheets)
	mux.HandleFunc("/api/worksheets/", s.handleWorksheetSub)
	mux.HandleFunc("/api/chat/stream", s.handleStream)
	mux.HandleFunc("/api/generate", s.handleGenerate)
	mux.HandleFunc("/downloads/", s.handleDownloads)
	return withCORS(mux, corsOrigins)
}

func withCORS(next http.Handler, origins []string) http.Handler {
	allowAll := len(origins) == 0
	allowed := make(map[string]bool, len(origins))
	for _, o := range origins {
		if o == "*" {
			allowAll = true
		}
		allowed[o] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if allowAll {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		} else if origin != "" && allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS, HEAD")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		http.Error(w, `{"detail":"internal error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(strings.TrimRight(b.String(), "\n")))
}

func writeDetail(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, map[string]string{"detail": detail})
}

func readBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	defer r.Body.Close()
	return io.ReadAll(io.LimitReader(r.Body, 1<<20))
}

// generateRequest is the JSON body of POST /api/chat/stream and /api/generate.
type generateRequest struct {
	Mode               string `json:"mode"`
	N                  *int   `json:"n"`
	A                  *int   `json:"a"`
	B                  *int   `json:"b"`
	Note               string `json:"note"`
	ExcludeWorksheetID string `json:"exclude_worksheet_id"`
	params.Raw
}

func resolveScope(mode string, n, a, b *int) (curriculum.Scope, error) {
	if mode == "range" {
		if a == nil || b == nil {
			return curriculum.Scope{}, errRangeRequiresAB
		}
		return curriculum.ScopeFromRange(*a, *b), nil
	}
	v := curriculum.MaxLesson
	if n != nil {
		v = *n
	}
	return curriculum.ScopeFromUpto(v), nil
}

type rangeError struct{}

func (rangeError) Error() string { return "mode=range requires a and b" }

var errRangeRequiresAB = rangeError{}

func parseGenerateRequest(r *http.Request) (generateRequest, service.Input, int, string) {
	var req generateRequest
	body, err := readBody(r)
	if err != nil {
		return req, service.Input{}, http.StatusBadRequest, "Không đọc được yêu cầu"
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return req, service.Input{}, http.StatusUnprocessableEntity, "JSON không hợp lệ"
	}
	scope, err := resolveScope(req.Mode, req.N, req.A, req.B)
	if err != nil {
		return req, service.Input{}, http.StatusUnprocessableEntity, err.Error()
	}
	input := service.Input{Scope: scope, Note: req.Note, Params: req.Raw.Normalize()}
	return req, input, 0, ""
}

func sseFormat(ev service.Event) string {
	t, _ := ev["type"].(string)
	if t == "" {
		t = "message"
	}
	data, _ := json.Marshal(ev)
	return "event: " + t + "\ndata: " + string(data) + "\n\n"
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"service": "bsmart-service",
	})
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, MetaPayload())
}

// handleStream emits the worksheet as server-sent events (meta, worksheet, done).
func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeDetail(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	req, input, status, detail := parseGenerateRequest(r)
	if status != 0 {
		writeDetail(w, status, detail)
		return
	}
	flush := w.(http.Flusher)
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	for _, ev := range s.service.Stream(input, storage.RandomHex(32), req.ExcludeWorksheetID) {
		if _, err := io.WriteString(w, sseFormat(ev)); err != nil {
			return
		}
		flush.Flush()
	}
}

// handleGenerate returns the generated worksheet as plain JSON.
func (s *Server) handleGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeDetail(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	req, input, status, detail := parseGenerateRequest(r)
	if status != 0 {
		writeDetail(w, status, detail)
		return
	}
	record, elapsedMs, err := s.service.Generate(input, req.ExcludeWorksheetID, 0)
	if err != nil {
		writeDetail(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"worksheet":  record,
		"text":       service.SummaryText(record),
		"elapsed_ms": elapsedMs,
	})
}

func (s *Server) handleWorksheets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeDetail(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	q := r.URL.Query().Get("q")
	items := s.store.List(q)
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// handleWorksheetSub routes /api/worksheets/{id}, its DELETE, and the
// /api/worksheets/{id}/download/{filename} alias.
func (s *Server) handleWorksheetSub(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/worksheets/")
	if rest == "" {
		writeDetail(w, http.StatusNotFound, "Không tìm thấy đề")
		return
	}
	if idx := strings.Index(rest, "/download/"); idx >= 0 {
		wsID := rest[:idx]
		filename := rest[idx+len("/download/"):]
		if r.Method != http.MethodGet {
			writeDetail(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		s.serveArtifact(w, r, wsID, filename)
		return
	}
	if strings.Contains(rest, "/") {
		writeDetail(w, http.StatusNotFound, "Không tìm thấy đề")
		return
	}
	wsID := rest
	switch r.Method {
	case http.MethodGet:
		rec, ok := s.store.Get(wsID)
		if !ok {
			writeDetail(w, http.StatusNotFound, "Không tìm thấy đề")
			return
		}
		writeJSON(w, http.StatusOK, rec)
	case http.MethodDelete:
		if !s.store.Delete(wsID) {
			writeDetail(w, http.StatusNotFound, "Không tìm thấy đề")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		writeDetail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (s *Server) handleDownloads(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeDetail(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/downloads/")
	idx := strings.Index(rest, "/")
	if idx <= 0 {
		writeDetail(w, http.StatusNotFound, "Không tìm thấy tệp")
		return
	}
	s.serveArtifact(w, r, rest[:idx], rest[idx+1:])
}

// serveArtifact rejects unsafe ids/paths, requires a manifest entry
// (worksheet.json excepted), and sets a friendly download filename.
func (s *Server) serveArtifact(w http.ResponseWriter, r *http.Request, wsID, filename string) {
	path, ok := s.store.ArtifactPath(wsID, filename)
	if !ok {
		writeDetail(w, http.StatusNotFound, "Không tìm thấy tệp")
		return
	}
	rec, _ := s.store.Get(wsID)
	var meta model.Artifact
	found := false
	if rec != nil {
		meta, found = rec.Files[filename]
	}
	if !found && filename != "worksheet.json" {
		writeDetail(w, http.StatusNotFound, "Không tìm thấy tệp")
		return
	}
	downloadName := filename
	switch filename {
	case "worksheet.pdf":
		downloadName = "bsmart-de-" + wsID + ".pdf"
	case "worksheet.docx":
		downloadName = "bsmart-de-" + wsID + ".docx"
	case "worksheet.md":
		downloadName = "bsmart-de-" + wsID + ".md"
	case "answers.md":
		downloadName = "bsmart-dap-an-" + wsID + ".md"
	}
	mime := meta.Mime
	if mime == "" {
		mime = "application/octet-stream"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		writeDetail(w, http.StatusNotFound, "Không tìm thấy tệp")
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", `attachment; filename="`+downloadName+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// ListenAndServe builds the server and blocks until it fails.
func (s *Server) ListenAndServe(host, port string, corsOrigins []string) error {
	httpSrv := &http.Server{
		Addr:              host + ":" + port,
		Handler:           s.Handler(corsOrigins),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return httpSrv.ListenAndServe()
}
