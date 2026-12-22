# BSmart — End-to-end & contract tests

Folder ngang cấp với `app/` và `service/`: kiểm chứng **thuật toán** theo nguồn chân lý
`skills/bsmart-mental-math-worksheet/` (SKILL.md + `references/bsmart-rule.md`) và **ứng dụng**
(frontend React chạy thật trong Chrome headless).

## Yêu cầu

- Node ≥ 20 (máy này: `PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH`)
- Go 1.23 (`~/.local/go/bin/go`)
- Google Chrome (`/usr/bin/google-chrome`) cho `playwright-core`
- `pdftotext` (poppler) để kiểm tra dấu tiếng Việt trong PDF (tuỳ chọn — có fallback)

```bash
cd test
PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm install
PATH=$HOME/.nvm/versions/node/v22.12.0/bin:$PATH pnpm test
```

## Cấu trúc

```
test/
  lib/skill-reference.mjs  oracle độc lập: parse bảng SKILL.md §2, công thức §4.2/5.2, checklist §4/§5
  lib/harness.mjs          dựng service Go tạm (storage riêng, port trống) + vite preview + Playwright
  specs/algorithm.test.mjs thuật toán: bảng 179 atom, checklist mọi phạm vi, N<10, coverage 26 bài,
                           note params (prefer_op, count clamp 40, digits, operands, easy_to_hard,
                           avoid_round_results), SSE, artifact, hiệu năng
  specs/api.test.mjs       API/service: validation 422/405/404, CORS, PDF (dấu tiếng Việt), DOCX/JSON,
                           search, ghi đồng thời index.json, restart giữ dữ liệu, conf.json, contract TS
  specs/app.test.mjs       UI: form, sinh đề, đáp án, 5 file tải, tạo đề khác, N<10, range A-B,
                           tuỳ chọn nâng cao, ghi chú, thư viện/tìm/xoá, lỗi mạng, mobile 390px
```

Mỗi spec tự khởi động service riêng với `storage_dir` tạm — không đụng tới `service/storage/` thật.

Chạy lẻ:

```bash
node --test --test-concurrency=1 specs/algorithm.test.mjs
node --test --test-concurrency=1 specs/api.test.mjs
node --test --test-concurrency=1 specs/app.test.mjs
```
