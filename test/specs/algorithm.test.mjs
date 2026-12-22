// Algorithm contract tests against skills/bsmart-mental-math-worksheet.
// These hit the real Go service over HTTP and check every generated worksheet
// with an independent oracle built from SKILL.md + references/bsmart-rule.md.

import test, { after, before } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { startService, postJSON, api, parseSSE } from '../lib/harness.mjs';
import * as ref from '../lib/skill-reference.mjs';

let svc;
before(async () => {
  svc = await startService();
});
after(async () => {
  await svc?.stop();
});

async function generateOk(body) {
  const res = await postJSON(svc.url, '/api/generate', body);
  assert.equal(res.status, 200, `generate failed: ${res.status} ${res.text}`);
  const data = JSON.parse(res.text);
  assert.ok(data.worksheet, 'response has worksheet');
  return data;
}

test('health & meta contract (no prompt template)', async () => {
  const h = await api(svc.url, '/api/health');
  assert.equal(h.status, 200);
  assert.equal(h.json.ok, true);

  const m = await api(svc.url, '/api/meta');
  assert.equal(m.status, 200);
  assert.equal(m.json.problem_count, 20);
  assert.equal(m.json.lessons.length, 26);
  assert.ok(Array.isArray(m.json.fields) && m.json.fields.length === 12);
  for (const gone of ['template', 'generate_hint', 'regenerate_hint', 'message']) {
    assert.equal(m.json[gone], undefined, `meta must not expose ${gone}`);
  }
  const fields = Object.fromEntries(m.json.fields.map((f) => [f.name, f]));
  assert.equal(fields.count.default, 20);
  assert.equal(fields.count.min, 1);
  assert.equal(fields.count.max, 40);
  assert.deepEqual(fields.digits.options, [1, 2, 3]);
  assert.equal(fields.prefer_op.default, '');
  assert.equal(fields.easy_to_hard.default, false);
  assert.equal(fields.avoid_round_results.default, false);
  assert.ok(fields.n.min === 1 && fields.n.max === 26);
});

test('range mode requires a and b (422)', async () => {
  for (const body of [{ mode: 'range' }, { mode: 'range', a: 5 }]) {
    const res = await postJSON(svc.url, '/api/generate', body);
    assert.equal(res.status, 422, JSON.stringify(body));
  }
});

test('SKILL.md §7 worked example: 41 − 13 is BL lesson 12', () => {
  const r = ref.classAtoms('-', 1, 3);
  assert.deepEqual(r, { technique: 'BL', lesson: 12 });
  const issues = ref.validateProblem(
    {
      problem: '41 − 13 = ?',
      final_result: 28,
      lessons_used: [12],
      steps: [{ step: 1, x: 1, b: 3, technique: 'BL', lesson: 12, A: 41, B: 13, R: 28 }],
    },
    { mode: 'upto', n: 12 },
  );
  assert.deepEqual(issues, []);
});

test('every hand-worked problem in the skill sample classifies exactly per the tables', () => {
  const fx = JSON.parse(
    readFileSync(path.join(ref.REPO_ROOT, 'skills/bsmart-mental-math-worksheet/worksheet_n11.json'), 'utf8'),
  );
  assert.equal(fx.length, 20);
  const tables = ref.parseSkillTables();
  for (const p of fx) {
    const parsed = ref.parseProblem(p.problem);
    p.steps.forEach((st, idx) => {
      const label = p.problem;
      const got = ref.classAtoms(parsed.ops[idx], st.x, st.b, tables);
      assert.ok(got, `${label}: (${parsed.ops[idx]} x=${st.x}, b=${st.b}) has no table cell`);
      assert.equal(got.technique, st.technique, `${label} step ${st.step} technique`);
      assert.equal(got.lesson, st.lesson, `${label} step ${st.step} lesson`);
    });
    let run = parsed.numbers[0];
    for (let i = 0; i < parsed.ops.length; i++) {
      run = parsed.ops[i] === '+' ? run + parsed.numbers[i + 1] : run - parsed.numbers[i + 1];
      assert.equal(run, p.steps[i].R, `${p.problem} step ${i + 1} result`);
    }
    assert.equal(run, p.final_result, `${p.problem} final`);
  }
});

test('canonical tables: 179 atoms, add 90 / sub 89, unknown pair absent', () => {
  const t = ref.parseSkillTables();
  let add = 0;
  let sub = 0;
  for (const b in t['+']) for (const v of Object.values(t['+'][b])) if (v.xs) add += v.xs.length;
  for (const b in t['-']) for (const v of Object.values(t['-'][b])) if (v.xs) sub += v.xs.length;
  assert.equal(add, 90);
  assert.equal(sub, 89);
  assert.equal(ref.classAtoms('-', 0, 2), null);
});

const SCOPES = [
  { name: 'upto 1', req: { mode: 'upto', n: 1 }, scope: { mode: 'upto', n: 1 } },
  { name: 'upto 5', req: { mode: 'upto', n: 5 }, scope: { mode: 'upto', n: 5 } },
  { name: 'upto 9', req: { mode: 'upto', n: 9 }, scope: { mode: 'upto', n: 9 } },
  { name: 'upto 10', req: { mode: 'upto', n: 10 }, scope: { mode: 'upto', n: 10 } },
  { name: 'upto 12', req: { mode: 'upto', n: 12 }, scope: { mode: 'upto', n: 12 } },
  { name: 'upto 18', req: { mode: 'upto', n: 18 }, scope: { mode: 'upto', n: 18 } },
  { name: 'upto 25', req: { mode: 'upto', n: 25 }, scope: { mode: 'upto', n: 25 } },
  { name: 'upto 26', req: { mode: 'upto', n: 26 }, scope: { mode: 'upto', n: 26 } },
  { name: 'range 1-9', req: { mode: 'range', a: 1, b: 9 }, scope: { mode: 'range', a: 1, b: 9 } },
  { name: 'range 10-15', req: { mode: 'range', a: 10, b: 15 }, scope: { mode: 'range', a: 10, b: 15 } },
  { name: 'range 19-22', req: { mode: 'range', a: 19, b: 22 }, scope: { mode: 'range', a: 19, b: 22 } },
  { name: 'range 23-26', req: { mode: 'range', a: 23, b: 26 }, scope: { mode: 'range', a: 23, b: 26 } },
];

test('generated worksheets satisfy the SKILL.md checklist for every scope', async () => {
  for (const s of SCOPES) {
    for (let round = 0; round < 3; round++) {
      const data = await generateOk(s.req);
      const ws = data.worksheet;
      assert.equal(ws.problems.length, 20, `${s.name}: count`);
      const report = ref.validateWorksheet(ws, s.scope);
      assert.deepEqual(report.issues, [], `${s.name} round ${round}: ${report.issues.join(' | ')}`);
    }
  }
});

test('N<10: no subtraction and the teacher is told why', async () => {
  for (const req of [{ mode: 'upto', n: 5 }, { mode: 'upto', n: 9 }, { mode: 'range', a: 1, b: 9 }]) {
    const data = await generateOk(req);
    const ws = data.worksheet;
    for (const p of ws.problems) {
      assert.ok(!p.ops.includes('-'), `subtraction in ${p.problem}`);
    }
    assert.ok(
      (ws.notes || []).some((n) => n.includes('chưa học phép trừ')),
      'worksheet notes must explain no-subtraction',
    );
    assert.ok(data.text.includes('chưa học phép trừ'), 'summary text mentions it');
  }
});

test('scope with both operators contains both + and −; subtraction-only ranges stay −', async () => {
  for (const req of [
    { mode: 'upto', n: 10 },
    { mode: 'upto', n: 18 },
    { mode: 'upto', n: 26 },
    { mode: 'range', a: 5, b: 20 },
    { mode: 'range', a: 19, b: 26 },
  ]) {
    const data = await generateOk(req);
    const ops = new Set(data.worksheet.problems.flatMap((p) => p.ops));
    assert.ok(ops.has('+') && ops.has('-'), `${JSON.stringify(req)} ops=${[...ops]}`);
  }
  // Lessons 10-15 are subtraction-only: adding + would require lessons < A.
  for (const req of [
    { mode: 'range', a: 10, b: 15 },
    { mode: 'range', a: 19, b: 22 },
  ]) {
    const data = await generateOk(req);
    const ops = new Set(data.worksheet.problems.flatMap((p) => p.ops));
    assert.deepEqual([...ops], req.a >= 19 ? ['+'] : ['-'], JSON.stringify(req));
  }
});

test('full curriculum 1-26 covers all 26 lessons via multi-step problems', async () => {
  for (let i = 0; i < 5; i++) {
    const data = await generateOk({ mode: 'upto', n: 26 });
    const covered = new Set(data.worksheet.problems.flatMap((p) => p.lessons_used));
    assert.equal(covered.size, 26, `missing ${[...Array(26)].map((_, k) => k + 1).filter((l) => !covered.has(l))}`);
  }
});

test('re-generate with exclude_worksheet_id yields a different combination', async () => {
  const first = await generateOk({ mode: 'upto', n: 12 });
  const second = await generateOk({
    mode: 'upto',
    n: 12,
    exclude_worksheet_id: first.worksheet.id,
  });
  const key = (p) => `${p.numbers.join(',')}|${p.ops.join(',')}`;
  const prev = new Set(first.worksheet.problems.map(key));
  const overlap = second.worksheet.problems.filter((p) => prev.has(key(p))).length;
  assert.ok(overlap <= 1, `overlap=${overlap}`);
});

test('prefer_op biases operator share the way SKILL.md §1.1 promises', async () => {
  const share = async (extra) => {
    let plus = 0;
    let minus = 0;
    for (let i = 0; i < 12; i++) {
      const d = await generateOk({ mode: 'upto', n: 12, ...extra });
      for (const p of d.worksheet.problems) {
        for (const op of p.ops) op === '+' ? plus++ : minus++;
      }
    }
    return { plusShare: plus / (plus + minus), minusShare: minus / (plus + minus) };
  };
  const neutral = await share({});
  const preferAdd = await share({ prefer_op: 'add' });
  const preferSub = await share({ prefer_op: 'sub' });
  assert.ok(
    preferAdd.plusShare > neutral.plusShare,
    `prefer add: ${preferAdd.plusShare.toFixed(3)} vs neutral ${neutral.plusShare.toFixed(3)}`,
  );
  assert.ok(
    preferSub.minusShare > neutral.minusShare,
    `prefer sub: ${preferSub.minusShare.toFixed(3)} vs neutral ${neutral.minusShare.toFixed(3)}`,
  );
});

test('note params: count / digits / operands / easy_to_hard / avoid_round_results', async () => {
  const c = await generateOk({ mode: 'upto', n: 12, count: 12 });
  assert.equal(c.worksheet.problems.length, 12);

  const d = await generateOk({ mode: 'upto', n: 12, digits: [2] });
  const report = ref.validateWorksheet(d.worksheet, { mode: 'upto', n: 12 }, { count: 20 });
  assert.deepEqual(report.issues, []);
  for (const p of d.worksheet.problems) assert.equal(p.num_digits, 2);

  const k = await generateOk({ mode: 'upto', n: 12, min_operands: 3, max_operands: 3 });
  for (const p of k.worksheet.problems) assert.equal(p.num_operands, 3);

  const e = await generateOk({ mode: 'upto', n: 12, easy_to_hard: true });
  // Size is digits then operands; formula steps may nudge a problem by up to
  // ~2 within the same size tier, so allow only that small slack.
  const size = (p) => p.num_digits * 10 + p.num_operands * 3;
  for (let i = 1; i < e.worksheet.problems.length; i++) {
    assert.ok(
      size(e.worksheet.problems[i]) + 2 >= size(e.worksheet.problems[i - 1]),
      `easy_to_hard inversion at ${i}: ${size(e.worksheet.problems[i - 1])} -> ${size(e.worksheet.problems[i])}`,
    );
  }
  assert.ok(
    size(e.worksheet.problems[0]) <= size(e.worksheet.problems[e.worksheet.problems.length - 1]),
    'easiest problem comes first',
  );

  const a = await generateOk({ mode: 'upto', n: 12, avoid_round_results: true });
  for (const p of a.worksheet.problems) {
    assert.notEqual(p.final_result % 10, 0, `round final ${p.final_result}`);
    for (const st of p.steps) assert.notEqual(st.R % 10, 0, `round step ${st.R}`);
  }
});

test('free-form note phrases are honoured (and count capped at 40 per SKILL.md)', async () => {
  const sub = await generateOk({ mode: 'upto', n: 12, note: 'ưu tiên phép trừ, câu khó dần về cuối' });
  assert.ok(sub.worksheet.note.includes('ưu tiên phép trừ'));
  const size = (p) => p.num_digits * 10 + p.num_operands * 3;
  for (let i = 1; i < sub.worksheet.problems.length; i++) {
    assert.ok(size(sub.worksheet.problems[i]) + 2 >= size(sub.worksheet.problems[i - 1]), 'note easy_to_hard');
  }

  // SKILL.md §1.1: count valid range is 1..40 — a note asking for 50 clamps.
  const c = await generateOk({ mode: 'upto', n: 12, note: 'gồm 50 câu' });
  assert.equal(c.worksheet.problems.length, ref.REQ.countMax, 'note count must clamp to 40');
});

test('explicit params override note phrases when the program rule allows it', async () => {
  const d = await generateOk({ mode: 'upto', n: 9, note: 'chỉ dùng số có 3 chữ số', digits: [1] });
  for (const p of d.worksheet.problems) assert.equal(p.num_digits, 1, 'explicit digits override note');
});

test('1-digit request with subtraction in scope: program rule wins and the teacher is told', async () => {
  // SKILL.md §1.1: contradictory params → follow the curriculum rule and say so.
  for (const extra of [{ digits: [1] }, { note: 'chỉ dùng số có 1 chữ số' }]) {
    const d = await generateOk({ mode: 'upto', n: 12, ...extra });
    for (const p of d.worksheet.problems) {
      assert.ok(p.num_digits >= 2, `${JSON.stringify(extra)}: ${p.problem} is ${p.num_digits} digits`);
    }
    assert.ok(
      (d.worksheet.notes || []).some((n) => n.includes('1 chữ số')),
      `${JSON.stringify(extra)}: notes must explain the 1-digit override, got ${JSON.stringify(d.worksheet.notes)}`,
    );
  }
});

test('SSE stream emits meta, worksheet, done and the worksheet is valid', async () => {
  const res = await postJSON(svc.url, '/api/chat/stream', { mode: 'upto', n: 12, note: 'ưu tiên phép cộng' });
  assert.equal(res.status, 200);
  assert.ok(res.headers.get('content-type').startsWith('text/event-stream'));
  const events = parseSSE(res.text);
  assert.deepEqual(
    events.map((e) => e.type),
    ['meta', 'worksheet', 'done'],
  );
  assert.ok(events[0].session_id);
  const ws = events[1].worksheet;
  assert.deepEqual(ref.validateWorksheet(ws, { mode: 'upto', n: 12 }).issues, []);
  assert.equal(events[2].worksheet_id, ws.id);
  assert.ok(events[2].text.length > 0);
  assert.equal(typeof events[2].elapsed_ms, 'number');
});

test('stored artifacts: manifest, markdown, answers, json, pdf, docx', async () => {
  const data = await generateOk({ mode: 'upto', n: 12 });
  const ws = data.worksheet;
  const files = Object.keys(ws.files).sort();
  assert.deepEqual(files, ['answers.md', 'worksheet.docx', 'worksheet.json', 'worksheet.md', 'worksheet.pdf']);

  const md = await api(svc.url, `/downloads/${ws.id}/worksheet.md`);
  assert.equal(md.status, 200);
  assert.ok(md.text.startsWith('# Đề luyện tính nhẩm Bsmart'));
  assert.ok(md.text.includes('1) '));

  const ans = await api(svc.url, `/downloads/${ws.id}/answers.md`);
  assert.equal(ans.status, 200);
  assert.ok(ans.text.includes('# Đáp án'));
  assert.ok(ans.text.includes('Bảng chú thích bài học / kỹ thuật'));
  assert.ok(ans.text.includes(String(ws.problems[0].final_result)));

  const j = await api(svc.url, `/downloads/${ws.id}/worksheet.json`);
  assert.equal(j.status, 200);
  assert.equal(j.json.problems.length, 20);
  assert.deepEqual(j.json.answers, ws.answers);

  const pdf = await api(svc.url, `/downloads/${ws.id}/worksheet.pdf`);
  assert.equal(pdf.status, 200);
  assert.ok(pdf.text.startsWith('%PDF-'));

  const docx = await api(svc.url, `/downloads/${ws.id}/worksheet.docx`);
  assert.equal(docx.status, 200);

  const summary = await api(svc.url, '/api/worksheets');
  assert.equal(summary.status, 200);
  assert.ok(summary.json.items.length >= 1);
  assert.equal(summary.json.items[0].id, ws.id);

  const detail = await api(svc.url, `/api/worksheets/${ws.id}`);
  assert.equal(detail.status, 200);
  assert.equal(detail.json.id, ws.id);

  const del = await api(svc.url, `/api/worksheets/${ws.id}`, { method: 'DELETE' });
  assert.equal(del.status, 200);
  const gone = await api(svc.url, `/api/worksheets/${ws.id}`);
  assert.equal(gone.status, 404);
});

test('path traversal in artifact paths is rejected', async () => {
  const res = await api(svc.url, '/downloads/../index.json');
  assert.equal(res.status, 404);
  const res2 = await api(svc.url, '/api/worksheets/..%2Findex.json');
  assert.equal(res2.status, 404);
});

test('generation stays fast (deterministic engine)', async () => {
  const t0 = Date.now();
  for (let i = 0; i < 10; i++) await generateOk({ mode: 'upto', n: 26 });
  const per = (Date.now() - t0) / 10;
  assert.ok(per < 500, `avg ${per}ms per full-curriculum worksheet`);
});
