# BSmart — Hướng dẫn cho coding agent

> File này tồn tại ở cả `AGENT.md` và `CLAUDE.md`, nội dung phải giống hệt nhau.
> Sửa một file thì chép y hệt sang file kia (không để lệch).

## 1. Dự án là gì

Web app cho giáo viên bàn tính (soroban) soạn **đề luyện tính nhẩm gồm các phép cộng/trừ**
(default 20 câu), bám chương trình 26 bài (4 kỹ thuật: Không công thức, Anh bạn nhỏ, Anh bạn lớn, Mix).
Giáo viên chọn phạm vi bài học (học tới bài N, hoặc ôn khoảng A–B), tuỳ chọn tham số + ghi chú tự do →
hệ thống sinh đề, kiểm chứng, lưu và cho tải PDF/Word/Markdown/JSON.

- Kế hoạch gốc: `plans/idea.md`
- **Nguồn chân lý nghiệp vụ**: `skills/bsmart-mental-math-worksheet/SKILL.md` (+ `references/bsmart-rule.md`).
  Mọi quy tắc về bài học/kỹ thuật phải đối chiếu file này trước khi sửa code.
- Engine sinh đề **chỉ còn thuật toán Go tất định** (`service/`), **không dùng LLM**; backend agent Python
  (deepagents/LangGraph) đã bị xoá khỏi repo. API nhận thẳng các trường JSON — **không có prompt/message/template**.
- Workspace không có git repo (tính đến lúc viết); đừng giả định có `git diff` để hoàn tác.

## 2. Cấu trúc

```
app/        Frontend React 18 + Vite + TypeScript (strict, noUnusedLocals)
service/    Backend Go thuần (port 8001): engine tất định không LLM
  storage/  Thư viện đề runtime (worksheets/<id>/ + index.json) — không sửa tay, không commit
test/       Bộ test e2e & contract ngang cấp app/: oracle từ SKILL.md + Playwright (Chrome hệ thống)
skills/     SKILL.md + references/bsmart-rule.md (nguồn chân lý nghiệp vụ)
plans/      idea.md
```

### Service — `service/` (Go, không LLM)

Layout: `cmd/server/main.go` + các package `internal/`:

| Package/File | Vai trò |
|---|---|
| `cmd/server/main.go` | entrypoint: config + storage + HTTP server |
| `internal/config` | đọc `conf.json` (`host`, `port`, `storage_dir`, `cors_origins`, `log_config`), resolve đường dẫn tương đối |
| `internal/logger` | cấu hình log4go từ `log4go.json` (console + file xoay vòng) |
| `internal/curriculum` | bảng chuẩn `addTable`/`subTable`, `Classify` (tra bảng O(1)), `Atom`, `Scope`, tên bài học |
| `internal/model` | types JSON dùng chung (`Worksheet`, `Problem`, `GenStep`, `WsMeta`, `Artifact`, `Usage`) |
| `internal/nfc` | tổ hợp NFC cho ghi chú tiếng Việt gõ dạng NFD + `CollapseSpace` |
| `internal/params` | chuẩn hoá/clamp tham số request (`Params`, `Raw`), JSON flex types |
| `internal/notes` | phân tích ghi chú tự do → `Options`, `ApplyParams`, `Clean` |
| `internal/generator` | engine sinh đề tất định có seed, O(1) mỗi bước (xem mục 3) |
| `internal/validator` | `CheckProblem`, `CheckWorksheet`, `ParseProblemString` — chốt đúng/sai theo checklist SKILL.md |
| `internal/render` | xuất artifact: `worksheet.md`, `answers.md`, `worksheet.json`, `worksheet.pdf`, `worksheet.docx` |
| `internal/storage` | lưu `service/storage/worksheets/<id>/` + `index.json`; list/get/delete, `ArtifactPath` |
| `internal/service` | orchestrate generate → validate → save, phát SSE event `meta`/`worksheet`/`done`/`error` |
| `internal/server` | HTTP routing, handlers, CORS, `MetaPayload` (`/api/meta`), format SSE |

Test đặt cạnh package (`*_test.go`), thuần tất định, không cần mạng.

**API** (`internal/server`):
- `GET /api/health` → `{ok, service}`
- `GET /api/meta` → `{lessons, problem_count, modes, fields}` — schema form, không có template prompt
- `POST /api/chat/stream` — SSE; body JSON `{mode, n?, a?, b?, note?, count?, min_operands?, max_operands?, digits?, prefer_op?, easy_to_hard?, avoid_round_results?, exclude_worksheet_id?}`; events: `meta`, `worksheet`, `done` (hoặc `error`)
- `POST /api/generate` — bản không stream: `{worksheet, text, elapsed_ms}`
- `GET /api/worksheets?q=`, `GET/DELETE /api/worksheets/{id}`
- `GET /downloads/{id}/{filename}`, `GET /api/worksheets/{id}/download/{filename}`
- `mode=range` thiếu `a` hoặc `b` → HTTP 422 `{"detail":"mode=range requires a and b"}`

Cấu hình từ `service/conf.json` (tìm cạnh working dir hoặc executable; đổi bằng `SERVICE_CONFIG`):
`host`, `port`, `storage_dir` (mặc định `storage` → `service/storage`), `cors_origins` (mặc định `["*"]`),
`log_config` (mặc định `log4go.json`). Log cấu hình bằng `service/log4go.json` (log4go, console + file
xoay vòng `logs/service.log`). Docker dùng `conf.docker.json` (`host` 0.0.0.0, `storage_dir` `/data/storage`).

### Frontend — `app/src/`

- `App.tsx` — shell 3 view: `compose` / `library` / `worksheet`; quản lý state, SSE.
- `api.ts` — types (`Worksheet`, `WorksheetProblem`, `StreamEvent`, `GenerateParams`, …), fetch, parser SSE
  `streamGenerate`; `API_BASE` từ `VITE_API_BASE` (rỗng = same-origin qua proxy).
- `scope.ts` — resolve phạm vi, label, `paramsPayload`, `paramLimits`/`defaultParamValues`/`defaultScopeValues`
  đọc từ `/api/meta`.
- `components/ScopeForm.tsx` (form + tuỳ chọn nâng cao + gợi ý note), `WorksheetView.tsx` (hiển thị đề, đáp án,
  độ phủ, nút tải), `LibraryView.tsx` (thư viện, tìm kiếm, xóa).
- `icons.tsx`, `styles.css`, `main.tsx`.
- Vite proxy `/api` và `/downloads` → `API_PROXY_TARGET` (mặc định `http://127.0.0.1:8001`).

## 3. Tối ưu thuật toán (đã làm — giữ nguyên khi sửa)

1. **`Classify` O(1)**: bảng `classLookup[op][b][x]` dựng sẵn trong `curriculum`; không duyệt slice mỗi lần.
2. **Sinh số không quét toàn miền**: `bWindow(atom, A, d, isLast)` tính trực tiếp [first, last] các `B` hợp lệ
   (cùng hàng đơn vị, bước 10) theo ràng buộc chữ số + `0 < R < 1000` + `avoid_round_results`; `pickB` lấy ngẫu
   nhiên 1 giá trị trong cấp số cộng. `pickA` lấy ngẫu nhiên `A` ứng viên rồi kiểm `bWindow` O(1).
   Không còn quét `numbersWithUnit`/`feasibleAValues`/bộ nhớ cache.
3. **Mix k/d bằng số học**: `distributeCounts` (largest remainder) thay cho việc "tile rồi lọc"; không tạo slice
   tạm thừa.
4. **Phủ bài học**: `planCoverage` dùng phân phối trọng số cộng dồn một lần; `ks` được shuffle **trước** khi lập
   plan để `caps` khớp số toán hạng thật của từng câu. Khi câu có bài mục tiêu, `builder.reqLesson`/`reqHit`
   ưu tiên chọn atom đúng bài đó (cả bước đầu lẫn bước tiếp) cho tới khi đạt, rồi mới nới cho các bài khác.
   Không thêm LLM nào. Với phạm vi 26 bài, trung bình ~2.4 attempt là xong (trước ~10+).
5. **Kiểm chứng**: `validator.CheckProblem`/`CheckWorksheet` giữ nguyên là chốt cuối; mọi thay đổi generator phải qua
   `go test ./...`.

## 4. Bất biến & luật chơi (đọc trước khi sửa)

1. **Không có LLM.** Mọi phép tính do `internal/generator` sinh và `internal/validator` kiểm chứng. API không nhận
   prompt/message; ghi chú đi qua trường `note` rồi được `internal/notes` phân tích tất định.
2. **Bảng trong `internal/curriculum` là chuẩn** (theo bảng ở SKILL.md mục 2). Công thức lập trình hoá trong
   `references/bsmart-rule.md` lệch bảng ở vài cặp (x, b) — bảng thắng (vd. cộng x=9,b=1 → BL bài 1;
   trừ x=0,b=2 không tồn tại). Không sửa bảng nếu chưa đối chiếu SKILL.md.
3. Ràng buộc số học: mỗi bước trừ BL/MIX cần mượn (`x < b`) và `A ≥ 10`; BL với `b ∈ 2..5` cần `A > 10`;
   mọi kết quả trung gian `≥ 0`; kết quả cuối `0 < R < 1000`; mỗi câu 2–5 toán hạng (1–3 chữ số),
   **các toán hạng trong cùng câu cùng số chữ số**; bài học của câu = bài lớn nhất trong các bước.
   Trung gian giữa chuỗi cũng phải cùng số chữ số với toán hạng (điều kiện `rlo,rhi = digitRange(d)` trong
   `bWindow` — đã thử nới ra 1..999 và làm giảm chất lượng, đừng nới lại).
4. `N < 10` (hoặc khoảng A–B nằm trọn trong 1–9): **không được có phép trừ**; phải báo rõ cho giáo viên
   (generator thêm note, `service.SummaryText` nhắc, UI hiện cảnh báo trong form).
5. Kiểm kê coverage: phủ đủ mọi bài trong phạm vi khi L ≤ 20; L > 20 thì flag nếu còn thiếu.
6. **Ghi chú giáo viên** lấy từ trường `note` của request; `notes.Clean` gỡ mảnh template cũ ("Mã yêu cầu: …")
   trước khi lưu/phân tích. Tham số JSON (`prefer_op`, `digits`, …) luôn thắng câu chữ trong ghi chú
   (`notes.ApplyParams`). Ghi chú nhiều dòng gộp thành một dòng ngăn bằng dấu phẩy.
7. **Đồng bộ frontend ↔ service**: `app/src/api.ts` (`GenerateParams`, `StreamEvent`, `MetaPayload`) phải khớp
   `service/internal/server` (`server.go`, `meta.go`), `internal/params` và `internal/service` (SSE events).
   Thêm trường request mới → sửa cả hai phía; thêm event SSE mới → sửa `internal/service` + `internal/server` và
   `StreamEvent` trong `api.ts`. JSON worksheet/summary khớp giữa `internal/model`/`internal/storage` và
   `app/src/api.ts`.
8. **PDF tiếng Việt**: chỉ dùng font có dấu (DejaVuSans / DejaVuSans-Bold trong `internal/render`); không
   dùng font built-in của fpdf (mất dấu).
9. **Bảo mật**: không hardcode secret; sandbox không còn (không có backend thực thi lệnh). Không thêm
   đường dẫn ngoài `service/storage/` cho `storage.Store.ArtifactPath` (`safeID`, chặn `..`, `/`, `\\`).
10. Cấu hình service (Go): `service/conf.json` + `service/log4go.json` (không còn `.env`); biến `SERVICE_CONFIG`
    chỉ đường dẫn conf.json. Frontend (`app/.env`): `VITE_API_BASE`, `API_PROXY_TARGET`, `DEV_PORT`, `PREVIEW_PORT`.
11. `service/storage/` là dữ liệu runtime (hàng trăm đề + `index.json` vài trăm KB); không sửa tay, không đưa vào tài liệu code.
12. **Không tự ý đọc/tải hình ảnh nếu user không cung cấp.** Tuyệt đối không tự gọi lệnh hay tool đọc
    hình ảnh (Read ảnh, screenshot, render ảnh, OCR, xem file `.png/.jpg/.webp/...`) khi user không đưa
    hình ảnh vào ngữ cảnh: lệnh đó sẽ timeout và bị retry rất nhiều lần cho tới khi phiên làm việc
    hỏng/break. Chỉ đọc hình ảnh khi user cung cấp trực tiếp, hoặc được user yêu cầu rõ ràng.

## 5. Lệnh

Algorithm server (Go 1.23, đã cài ở `~/.local/go/bin/go`; module tải được qua proxy):

```bash
cd service
PATH=$HOME/.local/go/bin:$PATH go test ./...        # test tất định, không cần mạng
PATH=$HOME/.local/go/bin:$PATH go run ./cmd/server  # nghe 127.0.0.1:8001
PATH=$HOME/.local/go/bin:$PATH go build -o bsmart-service ./cmd/server
```

Frontend — **phải dùng Node ≥ 20**: node mặc định của máy là v12 và `pnpm build` sẽ fail.

```bash
cd app
PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm dev      # 5173
PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm build    # tsc -b && vite build → dist/
```

Test e2e / contract (folder `test/` ngang cấp `app/`):

```bash
cd test
PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm install   # lần đầu
PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm test      # 40+ test: algorithm, api, app
```

Docker: `docker compose up --build` (services `service`, `app`; thư viện mount `./service/storage`).

## 6. Quy ước khi làm việc

- Sửa quy tắc/generator/validator → chạy `go test ./...` trong `service/`; thêm test vào `internal/<package>/*_test.go`
  tương ứng (thuần tất định). Giữ coverage 100% khi sửa generator.
- Sửa hành vi API/UI/thuật toán → chạy thêm bộ test `test/`: `cd test && PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm test`
  (`specs/algorithm.test.mjs` đối chiếu SKILL.md bằng oracle độc lập `test/lib/skill-reference.mjs`;
  `specs/api.test.mjs`; `specs/app.test.mjs` Playwright + `/usr/bin/google-chrome`). Test tự dựng service + storage tạm,
  không đụng `service/storage/` thật. Viết test RED trước khi sửa code (TDD).
- Sửa frontend → `pnpm build` (strict, `noUnusedLocals`) phải sạch; giữ phong cách hiện có trong
  `styles.css` (font Be Vietnam Pro + Literata đã bundle qua `@fontsource`, không gọi font CDN).
- Việc UI/UX lớn: tham khảo skill `react-best-practices` và `frontend-design` (trong `~/.claude/skills`).
- Text hướng người dùng (UI, thông báo lỗi) viết bằng tiếng Việt; tên biến/hàm/chú thích code
  bằng tiếng Anh (chú thích giải thích "vì sao", không kể lại code).
- Giữ code tối giản, không thêm thành phần thừa (theo `plans/idea.md`); tránh thêm dependency khi
  thư viện hiện có làm được.
- Sau khi sửa: nếu server đang chạy, kiểm tra end-to-end bằng một lệnh gọi thử
  (`curl -N -X POST http://127.0.0.1:8001/api/chat/stream -H 'Content-Type: application/json' -d '{"mode":"upto","n":12}'`).
