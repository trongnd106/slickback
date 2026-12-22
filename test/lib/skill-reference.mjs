// Independent oracle for skills/bsmart-mental-math-worksheet/.
// Parses the canonical tables out of SKILL.md and re-implements the
// classification formulas from references/bsmart-rule.md, so tests compare
// the Go engine against the *specification*, not against itself.

import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const HERE = path.dirname(fileURLToPath(import.meta.url));
export const REPO_ROOT = path.resolve(HERE, '..', '..');
const SKILL_DIR = path.join(REPO_ROOT, 'skills', 'bsmart-mental-math-worksheet');

export const REQ = {
  defaultCount: 20,
  countMin: 1,
  countMax: 40,
  operandsMin: 2,
  operandsMax: 5,
  digits: [1, 2, 3],
  resultMin: 1,
  resultMax: 999,
  lessons: 26,
};

// ---------------------------------------------------------------------------
// SKILL.md §2 tables: op -> b -> technique -> {lesson, xs}
//
// Columns: | Bài | Phép | b | KCT | BN | BL |. Mix rows (lesson 19-26) put the
// Mix x-set inside the last column as "*(Mix x ∈ {5,6,7,8})*" — for addition
// rows the last column is the BL cell, for subtraction rows as well (the
// mix note replaces the BL cell).
// ---------------------------------------------------------------------------
function parseXs(cell) {
  if (!cell || cell === '—') return [];
  const cleaned = cell.replace(/\*/g, '').replace(/[()]/g, '').replace(/[^0-9,]/g, '');
  return cleaned
    .split(',')
    .map((s) => s.trim())
    .filter((s) => /^\d$/.test(s))
    .map(Number);
}

function parseTable(section, op) {
  const out = {}; // b -> { b, KCT?: {lesson, xs}, BN?, BL?, MIX? }
  let started = false;
  for (const raw of section.split('\n')) {
    const line = raw.trim();
    if (!line.startsWith('|')) {
      if (started && line === '') break;
      continue;
    }
    if (/^\|[-| ]+\|$/.test(line)) {
      started = true;
      continue;
    }
    if (!started) continue;
    const cells = line.split('|').slice(1, -1).map((c) => c.trim());
    if (cells.length < 6) continue;
    const lessonCol = Number(cells[0]);
    const b = Number(cells[2]);
    if (!Number.isInteger(b) || b < 1 || b > 9) continue;
    const isMix = /mix/i.test(cells[1]);
    const row = out[b] || { b };
    out[b] = row;
    if (isMix) {
      // Mix rows: the set sits in the BL column as "*(Mix x ∈ {..})*"
      const m = /\{([^}]*)\}/.exec(cells[5]);
      const xs = m ? parseXs(m[1]) : [];
      if (xs.length) row.MIX = { lesson: lessonCol, xs };
      continue;
    }
    const kct = parseXs(cells[3]);
    const bn = parseXs(cells[4]);
    const bl = parseXs(cells[5]);
    if (kct.length) row.KCT = { lesson: lessonCol, xs: kct };
    if (bn.length) row.BN = { lesson: lessonCol, xs: bn };
    if (bl.length) row.BL = { lesson: lessonCol, xs: bl };
  }
  // Mix rows also carry the base lesson (19 -> base 6, ..., 22 -> base 9).
  for (const b of Object.keys(out)) {
    const row = out[b];
    if (row.MIX && op === '+') {
      // No additional handling: base cells stay as parsed from the base row.
    }
  }
  return out;
}

export function parseSkillTables() {
  const text = readFileSync(path.join(SKILL_DIR, 'SKILL.md'), 'utf8');
  const addStart = text.indexOf('### 2.1.');
  const subStart = text.indexOf('### 2.2.');
  const sec3 = text.indexOf('## 3.');
  return {
    '+': parseTable(text.slice(addStart, subStart), '+'),
    '-': parseTable(text.slice(subStart, sec3), '-'),
  };
}

// classAtoms(op, x, b) from SKILL.md §2 tables: {technique, lesson} or null.
export function classAtoms(op, x, b, tables = parseSkillTables()) {
  const row = tables[op][b];
  if (!row) return null;
  for (const tech of ['KCT', 'BN', 'BL', 'MIX']) {
    const cell = row[tech];
    if (cell && cell.xs.includes(x)) return { technique: tech, lesson: cell.lesson };
  }
  return null;
}

// ---------------------------------------------------------------------------
// references/bsmart-rule.md §4.2 / §5.2 programmatic formulas
// ---------------------------------------------------------------------------
export function addFormula(x, b) {
  const s = x + b;
  if ((x < 5 && s < 5) || (x >= 5 && s < 10)) return 'KCT';
  if (b <= 4 && s >= 5 && s < 10) return 'BN';
  if (s >= 10 && (x < 5 || x >= 15 - b)) return 'BL';
  if (s >= 10 && x >= 5 && x < 15 - b) return 'MIX';
  return null;
}

export function subFormula(x, b) {
  if (x >= b) {
    if (b <= 4 && x >= 5 && x < b + 5) return 'BN';
    return 'KCT';
  }
  // Borrowing branch (x < b, A >= 10)
  if (x >= 5 || x + (10 - b) < 5) return 'BL';
  return 'MIX';
}

// Lessons documented in references/bsmart-rule.md §6.
export const LESSON_NAMES = {
  1: 'Cộng 1', 2: 'Cộng 2', 3: 'Cộng 3', 4: 'Cộng 4', 5: 'Cộng 5',
  6: 'Cộng 6', 7: 'Cộng 7', 8: 'Cộng 8', 9: 'Cộng 9',
  10: 'Trừ 1', 11: 'Trừ 2', 12: 'Trừ 3', 13: 'Trừ 4', 14: 'Trừ 5',
  15: 'Trừ 6', 16: 'Trừ 7', 17: 'Trừ 8', 18: 'Trừ 9',
  19: 'Mix Cộng 6', 20: 'Mix Cộng 7', 21: 'Mix Cộng 8', 22: 'Mix Cộng 9',
  23: 'Mix Trừ 6', 24: 'Mix Trừ 7', 25: 'Mix Trừ 8', 26: 'Mix Trừ 9',
};

// Lessons in a scope. mode 'upto' -> [1..n]; 'range' -> [a..b].
export function scopeLessons(scope) {
  if (scope.mode === 'range') {
    const a = Math.max(1, Math.min(26, scope.a));
    const b = Math.max(1, Math.min(26, scope.b));
    const lo = Math.min(a, b), hi = Math.max(a, b);
    const out = [];
    for (let i = lo; i <= hi; i++) out.push(i);
    return out;
  }
  const n = Math.max(1, Math.min(26, scope.n));
  const out = [];
  for (let i = 1; i <= n; i++) out.push(i);
  return out;
}

export function subtractionAllowed(scope) {
  return scopeLessons(scope).some((l) => l >= 10);
}

// Derive the lesson of a step on (x,b,op) with the extra arithmetic rules of
// SKILL.md §2.2 / references §5.1.
export function classifyStep(op, x, b, A, tables = parseSkillTables()) {
  const r = classAtoms(op, x, b, tables);
  if (!r) return null;
  if (op === '-' && (r.technique === 'BL' || r.technique === 'MIX') && A < 10) return null;
  if (op === '-' && r.technique === 'BL' && b >= 2 && b <= 5 && !(A > 10)) return null;
  return r;
}

// Parse "12 + 34 − 21 = ?" -> {numbers:[12,34,21], ops:['+','-']}
export function parseProblem(text) {
  const s = text.replace(/=\s*\?/, '').replace(/[−–—]/g, '-').trim();
  const tokens = s.split(/\s+/).filter(Boolean);
  const numbers = [];
  const ops = [];
  for (let i = 0; i < tokens.length; i++) {
    if (i % 2 === 0) {
      if (!/^\d+$/.test(tokens[i])) return null;
      numbers.push(Number(tokens[i]));
    } else {
      if (tokens[i] !== '+' && tokens[i] !== '-') return null;
      ops.push(tokens[i]);
    }
  }
  if (tokens.length === 0 || tokens.length % 2 === 0) return null;
  return { numbers, ops };
}

export function digitsCount(n) {
  return String(Math.abs(n)).length;
}

// Validate one problem against the SKILL.md checklist. Returns array of issues.
export function validateProblem(problem, scope, tables = parseSkillTables()) {
  const issues = [];
  const parsed = parseProblem(problem.problem);
  if (!parsed) {
    issues.push('không parse được đề');
    return issues;
  }
  const { numbers, ops } = parsed;
  const k = numbers.length;
  if (k < REQ.operandsMin || k > REQ.operandsMax) issues.push(`số toán hạng ${k} ngoài 2-5`);
  const ds = numbers.map(digitsCount);
  if (ds.some((d) => d < 1 || d > 3)) issues.push(`có toán hạng >3 chữ số: ${numbers}`);
  if (new Set(ds).size > 1) issues.push(`toán hạng không cùng số chữ số: ${numbers}`);
  let running = numbers[0];
  const lessons = [];
  for (let i = 0; i < ops.length; i++) {
    const A = running;
    const B = numbers[i + 1];
    const op = ops[i];
    const x = A % 10, b = B % 10;
    const R = op === '+' ? A + B : A - B;
    if (op === '-' && R < 0) issues.push(`bước ${i + 1}: trung gian âm`);
    if (op === '-' && R === 0 && i < ops.length - 1) issues.push(`bước ${i + 1}: trung gian = 0`);
    const r = classAtoms(op, x, b, tables);
    if (!r) {
      issues.push(`bước ${i + 1}: (${op} x=${x}, b=${b}) không thuộc bảng`);
      running = R;
      continue;
    }
    if (op === '-' && (r.technique === 'BL' || r.technique === 'MIX') && A < 10) issues.push(`bước ${i + 1}: BL/MIX cần A≥10`);
    if (op === '-' && r.technique === 'BL' && b >= 2 && b <= 5 && !(A > 10)) issues.push(`bước ${i + 1}: BL b=${b} cần A>10`);
    if (!scopeLessons(scope).includes(r.lesson)) issues.push(`bước ${i + 1}: bài ${r.lesson} ngoài phạm vi`);
    lessons.push(r.lesson);
    running = R;
  }
  if (!(running > 0 && running < 1000)) issues.push(`kết quả cuối ${running} không thoả 0<R<1000`);
  if (problem.final_result !== running) issues.push(`final_result ${problem.final_result} != tính lại ${running}`);
  // steps metadata consistency (when present)
  if (Array.isArray(problem.steps)) {
    let run2 = numbers[0];
    problem.steps.forEach((s, idx) => {
      const op = ops[idx];
      const B = numbers[idx + 1];
      if (s.A !== run2 || s.B !== B || s.x !== run2 % 10 || s.b !== B % 10) issues.push(`step ${idx + 1} số liệu không khớp`);
      const r2 = classAtoms(op, run2 % 10, B % 10, tables);
      if (r2 && (s.technique !== r2.technique || s.lesson !== r2.lesson)) {
        issues.push(`step ${idx + 1} kỹ thuật/bài ${s.technique}/${s.lesson} != spec ${r2.technique}/${r2.lesson}`);
      }
      run2 = s.R;
    });
  }
  // lessons_used is optional on loose fixtures (the skill's sample JSON omits
  // it); enforce it whenever the engine supplies it.
  if (Array.isArray(problem.lessons_used)) {
    const wantLessons = [...new Set(lessons)].sort((a, b) => a - b);
    const gotLessons = [...problem.lessons_used].sort((a, b) => a - b);
    if (JSON.stringify(wantLessons) !== JSON.stringify(gotLessons)) {
      issues.push(`lessons_used ${JSON.stringify(gotLessons)} != ${JSON.stringify(wantLessons)}`);
    }
  }
  return issues;
}

// Validate an entire worksheet against SKILL.md §4/§5 checklist.
export function validateWorksheet(ws, scope, opts = {}) {
  const issues = [];
  const expected = opts.count ?? ws.problems.length ?? REQ.defaultCount;
  if (ws.problems.length !== expected) issues.push(`đúng ${expected} câu, có ${ws.problems.length}`);
  const tables = parseSkillTables();
  const seen = new Set();
  const covered = new Set();
  const opsSeen = new Set();
  ws.problems.forEach((p, i) => {
    const errs = validateProblem(p, scope, tables);
    for (const e of errs) issues.push(`câu ${i + 1} (${p.problem}): ${e}`);
    if (seen.has(p.problem)) issues.push(`câu ${i + 1}: trùng y hệt`);
    seen.add(p.problem);
    for (const l of p.lessons_used) covered.add(l);
    for (const op of p.ops) opsSeen.add(op);
  });
  const inScope = scopeLessons(scope);
  for (const l of covered) if (!inScope.includes(l)) issues.push(`bài ${l} ngoài phạm vi`);
  const missing = inScope.filter((l) => !covered.has(l));
  const L = inScope.length;
  if (L <= expected && missing.length) issues.push(`thiếu bài: ${missing.join(',')}`);
  if (!subtractionAllowed(scope) && opsSeen.has('-')) issues.push('N<10: không được có phép trừ');
  const scopeHasAdd = inScope.some((l) => l <= 9 || (l >= 19 && l <= 22));
  const scopeHasSub = inScope.some((l) => (l >= 10 && l <= 18) || (l >= 23 && l <= 26));
  if (subtractionAllowed(scope) && scopeHasAdd && scopeHasSub && expected > 1) {
    if (!opsSeen.has('+') || !opsSeen.has('-')) issues.push(`phải có cả + và − (đang có ${[...opsSeen].join('')})`);
  }
  // optional note expectations
  if (opts.easyToHard) {
    const key = (p) => p.num_digits * 10 + p.num_operands * 3;
    for (let i = 1; i < ws.problems.length; i++) {
      if (key(ws.problems[i]) < key(ws.problems[i - 1]) && key(ws.problems[i - 1]) - key(ws.problems[i]) > 1) {
        issues.push(`easy_to_hard: câu ${i} khó hơn câu ${i + 1}`.replace('1', String(i)).replace('i', String(i + 1)));
        break;
      }
    }
  }
  if (opts.avoidRoundResults) {
    for (const p of ws.problems) {
      if (p.final_result % 10 === 0) issues.push(`tránh tròn: kết quả ${p.final_result}`);
      for (const s of p.steps || []) if (s.R % 10 === 0) issues.push(`tránh tròn: bước R=${s.R}`);
    }
  }
  if (opts.digits) {
    for (const p of ws.problems) if (!opts.digits.includes(p.num_digits)) issues.push(`chữ số ${p.num_digits} không nằm trong ${opts.digits}`);
  }
  if (opts.minOperands || opts.maxOperands) {
    const lo = opts.minOperands || 2, hi = opts.maxOperands || 5;
    for (const p of ws.problems) if (p.num_operands < lo || p.num_operands > hi) issues.push(`số toán hạng ${p.num_operands} ngoài ${lo}-${hi}`);
  }
  if (opts.preferOp) {
    const want = opts.preferOp === 'sub' ? '-' : '+';
    const cnt = ws.problems.filter((p) => p.ops[0] === want).length;
    if (cnt < Math.ceil(ws.problems.length * 0.5)) issues.push(`ưu tiên ${opts.preferOp}: chỉ ${cnt}/${ws.problems.length} câu bắt đầu bằng ${want}`);
  }
  return { issues, covered: [...covered].sort((a, b) => a - b), missing, opsSeen: [...opsSeen] };
}

// The worked example in SKILL.md §7 ("41 − 13 → BL bài 12").
export const WORKED_EXAMPLE = { op: '-', x: 1, b: 3, technique: 'BL', lesson: 12 };
