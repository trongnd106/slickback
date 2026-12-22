# BSmart Service (Go)

Deterministic worksheet engine and HTTP server (Go, **no LLM**): rule tables,
generator, validator, renderer and storage. Serves the React frontend
(`../app/src/api.ts`) with a structured JSON API — no prompt/message fields.

## Run

```bash
cd service
PATH=$HOME/.local/go/bin:$PATH go run ./cmd/server   # listens on 127.0.0.1:8001
# or build
PATH=$HOME/.local/go/bin:$PATH go build -o bsmart-service ./cmd/server
./bsmart-service
```

Configuration comes from **`conf.json`** (next to the working directory or the
executable; override the path with `SERVICE_CONFIG`). Relative paths in the file
resolve against the `conf.json` directory. Missing file → defaults; malformed file
→ startup error.

```json
{
  "host": "127.0.0.1",
  "port": 8001,
  "storage_dir": "storage",
  "cors_origins": ["*"],
  "log_config": "log4go.json"
}
```

| Key | Default | Meaning |
|---|---|---|
| `host` | `127.0.0.1` | bind address (Docker uses `conf.docker.json` with `0.0.0.0`) |
| `port` | `8001` | listen port |
| `storage_dir` | `storage` (i.e. `service/storage`) | worksheet library (`worksheets/<id>/`, `index.json`) |
| `cors_origins` | `["*"]` | allowed origins; `*` allows any |
| `log_config` | `log4go.json` | log4go JSON config file (console + rotating files) |

Logging is configured by **`log4go.json`** (`github.com/jeanphorn/log4go`) — see
`service/log4go.json`: console at `INFO`, rotating file `logs/service.log` (10M /
100K lines / daily). The service creates the log directory on startup.

`index.json` is updated with a mutex and an atomic temp-file rename; legacy
items are preserved verbatim, newest item inserted at index 0.

## Endpoints

- `GET /api/health` → `{"ok":true,"service":"bsmart-service"}`
- `GET /api/meta` → form schema (fields, bounds, lessons, modes) — no prompt template
- `POST /api/chat/stream` → SSE (`event: <type>\ndata: <json>\n\n`), events in order:
  `meta`, `worksheet`, `done` (or `error`).
  Body: `{mode, n, a, b, note, count, min_operands, max_operands, digits, prefer_op, easy_to_hard, avoid_round_results, exclude_worksheet_id}`.
  `mode=range` without `a`/`b` → HTTP 422 `{"detail":"mode=range requires a and b"}`.
- `POST /api/generate` → non-streaming JSON `{worksheet, text, elapsed_ms}`.
- `GET /api/worksheets?q=` → `{"items":[...]}` (newest first; search over title/scope_label/note/id).
- `GET /api/worksheets/{id}` → full manifest record (404 `{"detail":"Không tìm thấy đề"}`).
- `DELETE /api/worksheets/{id}` → `{"ok":true}` or 404.
- `GET /api/worksheets/{id}/download/{filename}` and `GET /downloads/{id}/{filename}`
  → artifact file (`worksheet.pdf|docx|md`, `answers.md`, `worksheet.json`) with
  friendly Content-Disposition names (`bsmart-de-{id}.pdf`, `bsmart-dap-an-{id}.md`, …).
  Path traversal is rejected with 404.

CORS: `Access-Control-Allow-Origin: *`, `OPTIONS` preflight answered with 204.

## Smoke test

```bash
# start against a scratch copy so the real shared library is untouched
cp -r storage /tmp/service-storage-test
jq '.storage_dir="/tmp/service-storage-test"' conf.json > /tmp/conf-test.json
SERVICE_CONFIG=/tmp/conf-test.json ./bsmart-service &

curl -s http://127.0.0.1:8001/api/health
curl -s http://127.0.0.1:8001/api/meta | head -c 200
curl -s -N -X POST http://127.0.0.1:8001/api/chat/stream \
  -H 'Content-Type: application/json' \
  -d '{"mode":"upto","n":12,"note":"ưu tiên phép trừ, câu khó dần về cuối"}'
curl -s -X POST http://127.0.0.1:8001/api/generate \
  -H 'Content-Type: application/json' -d '{"mode":"range","a":10,"b":15}'
curl -s 'http://127.0.0.1:8001/api/worksheets?q=bài'
# download the PDF / DOCX for the newest worksheet id printed above
curl -s -o /tmp/ws.pdf  http://127.0.0.1:8001/downloads/<id>/worksheet.pdf
curl -s -o /tmp/ws.docx http://127.0.0.1:8001/downloads/<id>/worksheet.docx
pdftotext -layout /tmp/ws.pdf - | head
```

## Tests

```bash
PATH=$HOME/.local/go/bin:$PATH go vet ./... && go test ./...
```

Package tests cover a full 180-row classify table, note parsing, params
clamping, generation invariants, validation, storage/index preservation,
artifact (PDF/DOCX zip) checks and HTTP endpoint tests.

## Layout

```
cmd/server/main.go        entrypoint: config + storage + HTTP server
internal/
  config/     conf.json loader (defaults, path resolution)
  logger/     log4go.json wiring (console + rolling files)
  curriculum/ canonical ADD/SUB rule tables, Classify, Atom, Scope, lesson names
  model/      JSON payload types shared by API/storage/renderer (Worksheet, Problem…)
  nfc/        NFC composition for Vietnamese notes + whitespace collapsing
  params/     optional request parameters (JSON flex types, clamping, defaults)
  notes/      free-form teacher note → generation options, ApplyParams, Clean
  generator/  seeded deterministic generator (O(1) per step, coverage planning)
  validator/  CheckWorksheet / CheckProblem / ParseProblemString (SKILL.md checklist)
  render/     markdown / json / pdf (fpdf + DejaVu) / docx artifacts
  storage/    worksheet folders, manifest.json, atomic index.json (data lives in service/storage/)
  service/    pipeline orchestration: generate → validate → save → SSE events
  server/     HTTP handlers, CORS, /api/meta schema, SSE formatting
```

External dependencies: `github.com/go-pdf/fpdf v0.9.0` (PDF) and `github.com/jeanphorn/log4go` (logging); everything else is stdlib.
