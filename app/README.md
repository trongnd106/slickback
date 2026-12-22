# BSmart — Frontend (React + Vite + TypeScript)

Giao diện cho giáo viên: form chọn phạm vi bài học + tham số, gọi API sinh đề của máy chủ thuật toán
(stream SSE), hiển thị đề/đáp án/bảng chú thích kỹ thuật, tải file, và thư viện đề đã lưu.

## Chạy

Yêu cầu **Node ≥ 20** (node mặc định của máy là v12 — build sẽ fail):

```bash
cd app
cp .env.example .env                                           # lần đầu; tuỳ chọn
PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm install
PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm dev      # http://localhost:5173
PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm build    # tsc -b && vite build → dist/
PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm preview  # http://localhost:4173 (dùng dist/)
```

Dev server proxy `/api` và `/downloads` → `API_PROXY_TARGET` (mặc định `http://127.0.0.1:8001`, máy chủ thuật toán Go).

Cấu hình đọc từ `app/.env` (copy từ `.env.example`; biến môi trường thật ưu tiên hơn file):

| Biến | Mặc định | Ý nghĩa |
|---|---|---|
| `VITE_API_BASE` | rỗng | base URL máy chủ API (rỗng = same-origin qua proxy) |
| `API_PROXY_TARGET` | `http://127.0.0.1:8001` | đích proxy `/api`, `/downloads` của Vite dev/preview |
| `DEV_PORT` | `5173` | cổng `pnpm dev` |
| `PREVIEW_PORT` | `4173` | cổng `pnpm preview` |

## Cấu trúc `src/`

- `App.tsx` — shell 3 view (`compose` / `library` / `worksheet`), state form, SSE.
- `api.ts` — types (`Worksheet`, `WorksheetProblem`, `StreamEvent`, …), fetch, parser SSE `streamGenerate`.
- `scope.ts` — resolve phạm vi, label, `paramsPayload`, `paramLimits`/`defaultParamValues`/`defaultScopeValues`
  đọc mặc định & giới hạn từ `/api/meta`.
- `components/ScopeForm.tsx` — form phạm vi + "Tuỳ chọn nâng cao" (điền sẵn mặc định) + ghi chú tự do.
- `components/WorksheetView.tsx` — tờ đề, đáp án, độ phủ bài học, nút tải file.
- `components/LibraryView.tsx` — thư viện, tìm kiếm, xoá.
- `icons.tsx`, `styles.css`, `main.tsx`.
- Font Be Vietnam Pro + Literata bundle qua `@fontsource` (không gọi CDN).

## Build & Docker

`pnpm build` chạy `tsc -b` với strict + `noUnusedLocals`/`noUnusedParameters` — phải sạch.

```bash
docker build -t bsmart-app ./app
docker run --rm -p 8080:80 bsmart-app
```

Image 2 stage: `node:22-alpine` build → `nginx:1.27-alpine` phục vụ `dist/`. `nginx.conf` trong thư mục này
proxy `/api/`, `/downloads/` → `service:8001` (tắt buffering cho SSE).
`pnpm-workspace.yaml` bật postinstall của `esbuild` cho pnpm 10/12.
