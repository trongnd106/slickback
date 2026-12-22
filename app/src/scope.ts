// Scope + parameter helpers shared by the form and the API payload builder.

import type { MetaPayload } from './api';

export type Mode = 'upto' | 'range';

export interface ScopeValues {
  mode: Mode;
  n: number;
  a: number;
  b: number;
}

export interface ScopeRange {
  start: number;
  end: number;
}

/** Optional skill parameters; blank/empty means "use the SKILL.md default". */
export interface ParamValues {
  count: string;
  minOperands: string;
  maxOperands: string;
  digits: number[];
  preferOp: '' | 'add' | 'sub';
  easyToHard: boolean;
  avoidRoundResults: boolean;
}

/** Bounds and defaults for the optional parameters (mirrors service/internal/params). */
export interface ParamLimits {
  count: { min: number; max: number; default: number };
  minOperands: { min: number; max: number; default: number };
  maxOperands: { min: number; max: number; default: number };
  digits: { options: number[]; default: number[] };
}

export const DEFAULT_PARAM_LIMITS: ParamLimits = {
  count: { min: 1, max: 40, default: 20 },
  minOperands: { min: 2, max: 5, default: 2 },
  maxOperands: { min: 2, max: 5, default: 5 },
  digits: { options: [1, 2, 3], default: [1, 2, 3] },
};

function fieldMeta(meta: MetaPayload | null, name: string) {
  return meta?.fields?.find((f) => f.name === name);
}

function readBounds(meta: MetaPayload | null, name: string, fallback: { min: number; max: number; default: number }) {
  const f = fieldMeta(meta, name);
  return {
    min: typeof f?.min === 'number' ? f.min : fallback.min,
    max: typeof f?.max === 'number' ? f.max : fallback.max,
    default: typeof f?.default === 'number' ? f.default : fallback.default,
  };
}

/** Derive param bounds/defaults from `/api/meta` so the form never drifts from the backend. */
export function paramLimits(meta: MetaPayload | null): ParamLimits {
  const digitsField = fieldMeta(meta, 'digits');
  const options = Array.isArray(digitsField?.options)
    ? digitsField.options.filter((n): n is number => typeof n === 'number')
    : [];
  const defaults = Array.isArray(digitsField?.default)
    ? digitsField.default.filter((n): n is number => typeof n === 'number')
    : [];
  return {
    count: readBounds(meta, 'count', DEFAULT_PARAM_LIMITS.count),
    minOperands: readBounds(meta, 'min_operands', DEFAULT_PARAM_LIMITS.minOperands),
    maxOperands: readBounds(meta, 'max_operands', DEFAULT_PARAM_LIMITS.maxOperands),
    digits: {
      options: options.length ? options : DEFAULT_PARAM_LIMITS.digits.options,
      default: defaults.length ? [...defaults].sort((a, b) => a - b) : DEFAULT_PARAM_LIMITS.digits.default,
    },
  };
}

/** Form values pre-filled with the skill defaults (so the teacher sees what applies). */
export function defaultParamValues(limits: ParamLimits = DEFAULT_PARAM_LIMITS): ParamValues {
  return {
    count: String(limits.count.default),
    minOperands: String(limits.minOperands.default),
    maxOperands: String(limits.maxOperands.default),
    digits: [...limits.digits.default],
    preferOp: '',
    easyToHard: false,
    avoidRoundResults: false,
  };
}

/** Scope defaults from `/api/meta` (fallback matches the backend meta payload). */
export function defaultScopeValues(meta: MetaPayload | null): ScopeValues {
  const modeField = fieldMeta(meta, 'mode');
  const num = (name: string, fallback: number) => {
    const f = fieldMeta(meta, name);
    return typeof f?.default === 'number' ? f.default : fallback;
  };
  return {
    mode: modeField?.default === 'range' ? 'range' : 'upto',
    n: num('n', 12),
    a: num('a', 10),
    b: num('b', 15),
  };
}

function clamp(x: number, b: { min: number; max: number }): number {
  return Math.max(b.min, Math.min(b.max, x));
}

export function parseIntOrUndefined(raw: string): number | undefined {
  const trimmed = raw.trim();
  if (!trimmed) return undefined;
  const n = Number(trimmed);
  return Number.isFinite(n) && Number.isInteger(n) ? n : undefined;
}

/** Effective problem count: explicit value or the skill default (20). */
export function effectiveCount(p: ParamValues, limits: ParamLimits = DEFAULT_PARAM_LIMITS): number {
  const n = parseIntOrUndefined(p.count);
  if (n === undefined) return limits.count.default;
  return clamp(n, limits.count);
}

function sameDigits(a: number[], b: number[]): boolean {
  const sa = [...a].sort((x, y) => x - y);
  const sb = [...b].sort((x, y) => x - y);
  return sa.length === sb.length && sa.every((v, i) => v === sb[i]);
}

/**
 * Build the optional-parameter request fields.
 *
 * Values still equal to the skill default are omitted: an absent field lets
 * the backend fall back to defaults *and* lets a free-form note phrase like
 * "chỉ dùng số có 2 chữ số" take effect. Only real overrides are sent.
 */
export function paramsPayload(p: ParamValues, limits: ParamLimits = DEFAULT_PARAM_LIMITS): {
  count?: number;
  min_operands?: number;
  max_operands?: number;
  digits?: number[];
  prefer_op?: 'add' | 'sub';
  easy_to_hard?: boolean;
  avoid_round_results?: boolean;
} {
  const out: {
    count?: number;
    min_operands?: number;
    max_operands?: number;
    digits?: number[];
    prefer_op?: 'add' | 'sub';
    easy_to_hard?: boolean;
    avoid_round_results?: boolean;
  } = {};
  const count = parseIntOrUndefined(p.count);
  if (count !== undefined) {
    const v = clamp(count, limits.count);
    if (v !== limits.count.default) out.count = v;
  }
  const lo = parseIntOrUndefined(p.minOperands);
  const hi = parseIntOrUndefined(p.maxOperands);
  if (lo !== undefined) {
    const v = clamp(lo, limits.minOperands);
    if (v !== limits.minOperands.default) out.min_operands = v;
  }
  if (hi !== undefined) {
    const v = clamp(hi, limits.maxOperands);
    if (v !== limits.maxOperands.default) out.max_operands = v;
  }
  if (p.digits.length > 0 && !sameDigits(p.digits, limits.digits.default)) {
    out.digits = [...p.digits].sort((a, b) => a - b);
  }
  if (p.preferOp) out.prefer_op = p.preferOp;
  if (p.easyToHard) out.easy_to_hard = true;
  if (p.avoidRoundResults) out.avoid_round_results = true;
  return out;
}

export function resolveScope(v: ScopeValues): ScopeRange {
  const clampLesson = (x: number) => Math.max(1, Math.min(26, Math.round(x || 1)));
  if (v.mode === 'range') {
    const a = clampLesson(v.a);
    const b = clampLesson(v.b);
    return a <= b ? { start: a, end: b } : { start: b, end: a };
  }
  return { start: 1, end: clampLesson(v.n) };
}

export function formatScopeLabel(range: ScopeRange, mode: Mode): string {
  if (mode === 'range') return `Bài ${range.start}–${range.end}`;
  return range.end >= 26 ? 'Toàn chương trình 1–26' : `Bài 1–${range.end}`;
}

export function lessonKind(lesson: number): 'add' | 'sub' | 'mix-add' | 'mix-sub' {
  if (lesson <= 9) return 'add';
  if (lesson <= 18) return 'sub';
  if (lesson <= 22) return 'mix-add';
  return 'mix-sub';
}

export function subtractAllowed(range: ScopeRange): boolean {
  return range.end >= 10;
}
