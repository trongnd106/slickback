# Soạn đề luyện tính nhẩm bàn tính soroban

## Cấu trúc

```
app/        Frontend React 18 + Vite + TypeScript (strict) — form, thư viện, xem/tải đề
service/    Backend Go tất định (cổng 8001): engine generator + API + render file
  storage/  Thư viện đề đã lưu (worksheets/<id>/ + index.json), không commit
test/       Bộ test e2e/contract (oracle SKILL.md + API + Playwright) — xem test/README.md
skills/     Nguồn chân lý nghiệp vụ (SKILL.md + references/bsmart-rule.md)
CLAUDE.md   Hướng dẫn cho coding agent (luật chơi & bất biến)
```

Nguồn chân lý nghiệp vụ (mọi quy tắc bài học/kỹ thuật đối chiếu ở đây trước khi sửa code):
`skills/bsmart-mental-math-worksheet/SKILL.md` + `references/bsmart-rule.md`.

Xem thêm: [`app/README.md`](app/README.md) · [`service/README.md`](service/README.md).

## Chạy nhanh (không Docker)

Yêu cầu: Node ≥ 20 + `pnpm`; Go 1.23 (`~/.local/go/bin/go` trên máy này). Chạy 2 service trong 2 terminal:

```bash
# 1) Service (Go, port 8001)
cd service && PATH=$HOME/.local/go/bin:$PATH go run ./cmd/server

# 2) Frontend (port 5173) — Node ≥ 20
cd app && PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm dev
```

Mở http://localhost:5173. Vite proxy `/api`, `/downloads` → `http://127.0.0.1:8001`
(đổi bằng `API_PROXY_TARGET` trong `app/.env`).

## Chạy bằng Docker (toàn bộ stack)

```bash
docker compose up --build
```

| Service | URL | Ghi chú |
|---|---|---|
| `app` | http://localhost:8080 | nginx phục vụ bundle + proxy `/api`, `/downloads` → service |
| `service` | http://localhost:8001 | không cần key |

- Thư viện: `./service/storage` mount vào `/data/storage`.
- Cấu hình service Go: `service/conf.json` (server, storage, CORS) + `service/log4go.json` (log).
  Frontend vẫn dùng `app/.env`.

## Kiểm thử

```bash
cd service && PATH=$HOME/.local/go/bin:$PATH go test ./...   # unit test Go (bảng quy tắc, sinh đề, API, artifact)
cd app && PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm build   # tsc strict + vite build
cd test && PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm test   # e2e + contract: thuật toán theo SKILL.md, API, UI (Playwright)
```

Kiểm tra nhanh API (khi server đang chạy):

```bash
curl -s http://127.0.0.1:8001/api/health
curl -s http://127.0.0.1:8001/api/meta
curl -N -X POST http://127.0.0.1:8001/api/chat/stream -H 'Content-Type: application/json' -d '{"mode":"upto","n":12}'
curl -s -X POST http://127.0.0.1:8001/api/generate -H 'Content-Type: application/json' -d '{"mode":"range","a":10,"b":15}'
```

Chi tiết bất biến & quy ước sửa code: [`CLAUDE.md`](CLAUDE.md).
