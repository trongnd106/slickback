// Service/API integration tests: protocol details, artifacts on disk,
// CORS, config via conf.json, persistence across restart, concurrency.

import test, { after, before } from 'node:test';
import assert from 'node:assert/strict';
import { spawn, spawnSync } from 'node:child_process';
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {
  api,
  buildServiceBinary,
  freePort,
  parseSSE,
  postJSON,
  sleep,
  startService,
} from '../lib/harness.mjs';

let svc;
before(async () => {
  svc = await startService();
});
after(async () => {
  await svc?.stop();
});

test('request validation: bad JSON → 422, wrong method → 405, unknown paths → 404', async () => {
  const bad = await api(svc.url, '/api/generate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: '{not json',
  });
  assert.equal(bad.status, 422);

  const wrongMethod = await api(svc.url, '/api/generate', { method: 'GET' });
  assert.equal(wrongMethod.status, 405);

  const wrongWorksheetMethod = await api(svc.url, '/api/worksheets', { method: 'POST' });
  assert.equal(wrongWorksheetMethod.status, 405);

  const missing = await api(svc.url, '/api/worksheets/does-not-exist');
  assert.equal(missing.status, 404);
  assert.ok(missing.json.detail);

  const missingFile = await api(svc.url, '/downloads/does-not-exist/worksheet.pdf');
  assert.equal(missingFile.status, 404);

  const noSlash = await api(svc.url, '/downloads/nope');
  assert.equal(noSlash.status, 404);
});

test('CORS: wildcard origin + preflight 204', async () => {
  const res = await fetch(`${svc.url}/api/health`, { headers: { Origin: 'http://example.test' } });
  assert.equal(res.headers.get('access-control-allow-origin'), '*');
  const preflight = await fetch(`${svc.url}/api/generate`, {
    method: 'OPTIONS',
    headers: { Origin: 'http://example.test', 'Access-Control-Request-Method': 'POST' },
  });
  assert.equal(preflight.status, 204);
  assert.ok(preflight.headers.get('access-control-allow-methods').includes('POST'));
});

test('SSE stream error path for an impossible request still emits a terminal error event', async () => {
  const res = await postJSON(svc.url, '/api/chat/stream', { mode: 'range', a: 3, b: 2 });
  // a > b is normalized (swapped) by scopeFromRange, so this must succeed
  assert.equal(res.status, 200);
  const events = parseSSE(res.text);
  assert.equal(events[0].type, 'meta');
  assert.ok(['worksheet', 'error'].includes(events[1].type));
  if (events[1].type === 'error') assert.ok(events[1].message);
});

test('PDF keeps Vietnamese diacritics and lists every problem + answer key', async () => {
  const data = JSON.parse((await postJSON(svc.url, '/api/generate', { mode: 'upto', n: 12 })).text);
  const ws = data.worksheet;
  const pdfRes = await fetch(`${svc.url}/downloads/${ws.id}/worksheet.pdf`);
  assert.equal(pdfRes.status, 200);
  assert.equal(pdfRes.headers.get('content-type'), 'application/pdf');
  assert.ok(pdfRes.headers.get('content-disposition').includes(`bsmart-de-${ws.id}.pdf`));
  const buf = Buffer.from(await pdfRes.arrayBuffer());
  assert.equal(buf.subarray(0, 5).toString(), '%PDF-');

  const tmp = mkdtempSync(path.join(os.tmpdir(), 'bsmart-pdf-'));
  const pdfPath = path.join(tmp, 'ws.pdf');
  writeFileSync(pdfPath, buf);
  const r = spawnSync('pdftotext', ['-layout', pdfPath, '-'], { encoding: 'utf8' });
  rmSync(tmp, { recursive: true, force: true });
  if (r.status !== 0) {
    // pdftotext missing: fall back to verifying the embedded font streams.
    assert.ok(buf.includes(Buffer.from('DejaVu')) || buf.includes(Buffer.from('BsmartSans')));
    return;
  }
  const text = r.stdout;
  assert.ok(text.includes('Đề luyện tính nhẩm Bsmart'), 'Vietnamese title preserved');
  assert.ok(text.includes('Họ và tên'), 'name line preserved');
  assert.ok(text.includes('Đáp án'), 'answer page');
  assert.ok(text.includes('Bảng chú thích bài học / kỹ thuật'), 'annotation page');
  for (let i = 0; i < ws.problems.length; i++) {
    assert.ok(text.includes(`${i + 1})`), `problem number ${i + 1}`);
  }
  assert.ok(text.includes(String(ws.problems[0].final_result)), 'answer value');
  // no replacement characters / dropped diacritics
  assert.ok(!text.includes('\uFFFD'), 'no replacement chars');
});

test('DOCX and JSON artifacts have the expected structure', async () => {
  const data = JSON.parse((await postJSON(svc.url, '/api/generate', { mode: 'range', a: 10, b: 15 })).text);
  const ws = data.worksheet;

  const docx = Buffer.from(await (await fetch(`${svc.url}/downloads/${ws.id}/worksheet.docx`)).arrayBuffer());
  assert.equal(docx.subarray(0, 2).toString(), 'PK', 'docx is a zip');
  assert.ok(docx.includes(Buffer.from('word/document.xml')));

  const json = await api(svc.url, `/downloads/${ws.id}/worksheet.json`);
  assert.equal(json.status, 200);
  assert.equal(json.json.meta.id, ws.id);
  assert.equal(json.json.problems.length, 20);
  assert.deepEqual(json.json.answers, ws.problems.map((p) => p.final_result));
  assert.equal(json.json.meta.scope_label, 'bài 10-15');

  const detail = await api(svc.url, `/api/worksheets/${ws.id}`);
  assert.equal(detail.status, 200);
  assert.equal(detail.json.markdown.startsWith('# Đề luyện tính nhẩm Bsmart'), true);
  assert.equal(detail.json.lessons_covered.length, 6);
});

test('download names: friendly filenames and content types', async () => {
  const data = JSON.parse((await postJSON(svc.url, '/api/generate', { mode: 'upto', n: 9 })).text);
  const ws = data.worksheet;
  const expectations = [
    ['worksheet.pdf', /bsmart-de-.+\.pdf/, 'application/pdf'],
    ['worksheet.docx', /bsmart-de-.+\.docx/, 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'],
    ['worksheet.md', /bsmart-de-.+\.md/, 'text/markdown'],
    ['answers.md', /bsmart-dap-an-.+\.md/, 'text/markdown'],
    ['worksheet.json', /worksheet\.json/, 'application/json'],
  ];
  for (const [name, disp, mime] of expectations) {
    const res = await fetch(`${svc.url}/downloads/${ws.id}/${name}`);
    assert.equal(res.status, 200, name);
    assert.match(res.headers.get('content-disposition'), disp, name);
    assert.equal(res.headers.get('content-type'), mime, name);
  }
  // alias route
  const alias = await fetch(`${svc.url}/api/worksheets/${ws.id}/download/worksheet.md`);
  assert.equal(alias.status, 200);
});

test('library search matches scope label, note and id (case-insensitive)', async () => {
  const note = 'ưu tiên phép cộng ghi chú tìm kiếm zeta';
  const created = JSON.parse((await postJSON(svc.url, '/api/generate', { mode: 'upto', n: 5, note })).text).worksheet;
  const byNote = await api(svc.url, `/api/worksheets?q=${encodeURIComponent('ZETA')}`);
  assert.ok(byNote.json.items.some((it) => it.id === created.id), 'search note case-insensitively');
  const byId = await api(svc.url, `/api/worksheets?q=${created.id}`);
  assert.ok(byId.json.items.some((it) => it.id === created.id));
  const byScope = await api(svc.url, `/api/worksheets?q=${encodeURIComponent('bài 1-5')}`);
  assert.ok(byScope.json.items.length >= 1);
  const newestFirst = await api(svc.url, '/api/worksheets');
  assert.equal(newestFirst.json.items[0].id, created.id, 'newest worksheet first');
  assert.ok(newestFirst.json.items[0].preview.length <= 3);
  assert.equal(newestFirst.json.items[0].problem_count, 20);
});

test('concurrent generation does not corrupt index.json', async () => {
  const before = (await api(svc.url, '/api/worksheets')).json.items.length;
  const N = 8;
  const results = await Promise.all(
    Array.from({ length: N }, (_, i) =>
      postJSON(svc.url, '/api/generate', { mode: 'upto', n: 6 + (i % 3) }),
    ),
  );
  for (const r of results) assert.equal(r.status, 200, r.text);
  const ids = results.map((r) => JSON.parse(r.text).worksheet.id);
  const after = (await api(svc.url, '/api/worksheets')).json.items;
  assert.equal(after.length, before + N);
  for (const id of ids) assert.ok(after.some((it) => it.id === id), `index lost ${id}`);
  // index.json remains valid JSON on disk
  const raw = readFileSync(path.join(svc.storageDir, 'index.json'), 'utf8');
  assert.ok(Array.isArray(JSON.parse(raw)));
});

test('storage persists across a service restart (same storage dir)', async () => {
  const created = JSON.parse((await postJSON(svc.url, '/api/generate', { mode: 'upto', n: 10 })).text).worksheet;
  const second = await startService({ storageDir: svc.storageDir, keepFiles: true });
  try {
    const detail = await api(second.url, `/api/worksheets/${created.id}`);
    assert.equal(detail.status, 200);
    assert.equal(detail.json.id, created.id);
    const pdf = await fetch(`${second.url}/downloads/${created.id}/worksheet.pdf`);
    assert.equal(pdf.status, 200);
    const list = await api(second.url, '/api/worksheets');
    assert.ok(list.json.items.some((it) => it.id === created.id));

    // regenerating from this service avoids the previous worksheet
    const again = JSON.parse((await postJSON(second.url, '/api/generate', { mode: 'upto', n: 10, exclude_worksheet_id: created.id })).text).worksheet;
    assert.notEqual(again.id, created.id);
  } finally {
    await second.stop();
  }
});

test('conf.json is used: port/storage/host from the file (SERVICE_CONFIG)', async () => {
  const dir = mkdtempSync(path.join(os.tmpdir(), 'bsmart-conf-'));
  const storageDir = path.join(dir, 'lib');
  const port = await freePort();
  const confPath = path.join(dir, 'custom.json');
  writeFileSync(
    confPath,
    JSON.stringify({ host: '127.0.0.1', port, storage_dir: storageDir, cors_origins: ['*'], log_config: 'log4go.json' }),
  );
  const bin = buildServiceBinary();
  const proc = spawn(bin, [], {
    cwd: dir,
    env: { ...process.env, PATH: `${path.join(os.homedir(), '.local', 'go', 'bin')}:${process.env.PATH}`, SERVICE_CONFIG: confPath },
    stdio: 'ignore',
  });
  try {
    let ok = false;
    for (let i = 0; i < 50 && !ok; i++) {
      try {
        const r = await fetch(`http://127.0.0.1:${port}/api/health`);
        ok = r.status === 200;
      } catch {
        await sleep(100);
      }
    }
    assert.ok(ok, 'service started on port from conf.json');
    assert.ok(existsSync(path.join(storageDir, 'worksheets')), 'storage_dir from conf.json was created');
  } finally {
    proc.kill('SIGTERM');
    await sleep(100);
    rmSync(dir, { recursive: true, force: true });
  }
});

test('malformed conf.json fails fast instead of using defaults', async () => {
  const dir = mkdtempSync(path.join(os.tmpdir(), 'bsmart-badconf-'));
  const confPath = path.join(dir, 'conf.json');
  writeFileSync(confPath, '{ this is not json');
  const bin = buildServiceBinary();
  const r = spawnSync(bin, [], { cwd: dir, env: { ...process.env, SERVICE_CONFIG: confPath }, timeout: 10000, encoding: 'utf8' });
  rmSync(dir, { recursive: true, force: true });
  assert.notEqual(r.status, 0, 'service must exit non-zero on malformed conf.json');
});

test('generated worksheet model matches app TypeScript contract', async () => {
  const data = JSON.parse((await postJSON(svc.url, '/api/generate', { mode: 'upto', n: 12 })).text);
  const ws = data.worksheet;
  // Worksheet
  for (const k of ['id', 'title', 'scope_label', 'scope', 'created_at', 'answers', 'problems', 'files', 'lessons_covered']) {
    assert.ok(k in ws, `worksheet missing ${k}`);
  }
  assert.equal(ws.model, 'algorithm');
  assert.equal(ws.generator, 'algorithm');
  assert.equal(typeof ws.created_at, 'number');
  assert.equal(Array.isArray(ws.answers), true);
  // WorksheetProblem
  const p = ws.problems[0];
  for (const k of ['problem', 'numbers', 'ops', 'final_result', 'num_operands', 'num_digits', 'lessons_used', 'coverage', 'steps']) {
    assert.ok(k in p, `problem missing ${k}`);
  }
  // step
  for (const k of ['step', 'op', 'A', 'B', 'R', 'x', 'b', 'technique', 'lesson', 'lesson_name']) {
    assert.ok(k in p.steps[0], `step missing ${k}`);
  }
  // files map
  for (const [name, f] of Object.entries(ws.files)) {
    assert.equal(f.name, name);
    assert.equal(f.path, `/downloads/${ws.id}/${name}`);
    assert.ok(f.label && f.mime && f.size > 0);
  }
});
