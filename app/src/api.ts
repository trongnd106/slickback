// API client + SSE stream parser for the BSmart service server (Go).

export interface Lesson {
  lesson: number;
  name: string;
}

export interface MetaField {
  name: string;
  label: string;
  type: string;
  min?: number;
  max?: number;
  default?: unknown;
  optional?: boolean;
  options?: (string | number | { value: string; label: string })[];
  placeholder?: string;
}

export interface MetaPayload {
  lessons: Lesson[];
  problem_count: number;
  modes: { value: string; label: string }[];
  fields?: MetaField[];
}

export interface WorksheetProblem {
  problem: string;
  numbers: number[];
  ops: string[];
  final_result: number;
  num_operands: number;
  num_digits: number;
  lessons_used: number[];
  coverage: string;
  steps: {
    step: number;
    op: string;
    A: number;
    B: number;
    R: number;
    x: number;
    b: number;
    technique: string;
    lesson: number;
    lesson_name: string;
  }[];
}

export interface Artifact {
  name: string;
  path: string;
  label: string;
  mime: string;
  size: number;
}

export interface Worksheet {
  id: string;
  title: string;
  subtitle?: string;
  scope_label: string;
  scope: { mode: string; start: number; end: number };
  note?: string;
  created_at: number;
  answers: number[];
  problems: WorksheetProblem[];
  files: Record<string, Artifact>;
  lessons_covered: number[];
  markdown?: string;
  notes?: string[];
  elapsed_ms?: number;
}

export interface WorksheetSummary {
  id: string;
  title: string;
  subtitle?: string;
  scope_label: string;
  scope: { mode: string; start: number; end: number };
  note?: string;
  created_at: number;
  problem_count: number;
  preview?: string[];
  files: Record<string, Artifact>;
  lessons_covered: number[];
  notes?: string[];
  elapsed_ms?: number;
}

export type StreamEvent =
  | { type: 'meta'; session_id: string }
  | { type: 'worksheet'; worksheet: Worksheet }
  | { type: 'done'; text: string; elapsed_ms: number; worksheet_id: string | null }
  | { type: 'error'; message: string };

export interface GenerateParams {
  mode: 'upto' | 'range';
  n?: number;
  a?: number;
  b?: number;
  note?: string;
  /** Optional skill parameters; omitted fields use the SKILL.md defaults. */
  count?: number;
  min_operands?: number;
  max_operands?: number;
  digits?: number[];
  prefer_op?: 'add' | 'sub';
  easy_to_hard?: boolean;
  avoid_round_results?: boolean;
  exclude_worksheet_id?: string;
}

const ENV = (import.meta as unknown as { env?: Record<string, string> }).env ?? {};
export const API_BASE = ENV.VITE_API_BASE ?? '';

async function jsonFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, init);
  if (!res.ok) {
    let detail = res.statusText;
    try {
      const body = await res.json();
      if (body?.detail) detail = typeof body.detail === 'string' ? body.detail : JSON.stringify(body.detail);
    } catch {
      /* ignore */
    }
    throw new Error(detail);
  }
  return res.json() as Promise<T>;
}

export function fetchMeta(): Promise<MetaPayload> {
  return jsonFetch<MetaPayload>('/api/meta');
}

export function fetchWorksheets(q = ''): Promise<{ items: WorksheetSummary[] }> {
  return jsonFetch<{ items: WorksheetSummary[] }>(`/api/worksheets${q ? `?q=${encodeURIComponent(q)}` : ''}`);
}

export function fetchWorksheet(id: string): Promise<Worksheet> {
  return jsonFetch<Worksheet>(`/api/worksheets/${id}`);
}

export function deleteWorksheet(id: string): Promise<{ ok: boolean }> {
  return jsonFetch<{ ok: boolean }>(`/api/worksheets/${id}`, { method: 'DELETE' });
}

export function downloadUrl(ws: Worksheet, filename: string): string {
  const f = ws.files[filename];
  return `${API_BASE}${f ? f.path : `/downloads/${ws.id}/${filename}`}`;
}

export function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(0)} KB`;
  return `${(n / 1024 / 1024).toFixed(1)} MB`;
}

export function lessonName(meta: MetaPayload | null, n: number): string {
  return meta?.lessons.find((l) => l.lesson === n)?.name ?? `Bài ${n}`;
}

/** POST /api/chat/stream and invoke `onEvent` for each parsed SSE event. */
export async function streamGenerate(
  params: GenerateParams,
  onEvent: (ev: StreamEvent) => void,
  signal?: AbortSignal,
): Promise<void> {
  const res = await fetch(`${API_BASE}/api/chat/stream`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'text/event-stream' },
    body: JSON.stringify(params),
    signal,
  });
  if (!res.ok || !res.body) {
    let detail = `Máy chủ trả lỗi ${res.status}`;
    try {
      const body = await res.json();
      if (body?.detail) detail = typeof body.detail === 'string' ? body.detail : JSON.stringify(body.detail);
    } catch {
      /* keep the status message */
    }
    throw new Error(detail);
  }
  const reader = res.body.getReader();
  const decoder = new TextDecoder('utf-8');
  let buffer = '';
  const emit = (raw: string) => {
    const dataLines = raw.split('\n').filter((l) => l.startsWith('data:'));
    if (!dataLines.length) return;
    const payload = dataLines.map((l) => l.slice(5).trim()).join('\n');
    if (!payload) return;
    try {
      onEvent(JSON.parse(payload) as StreamEvent);
    } catch {
      /* ignore malformed chunk */
    }
  };
  for (;;) {
    const { value, done } = await reader.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });
    let idx: number;
    while ((idx = buffer.indexOf('\n\n')) >= 0) {
      emit(buffer.slice(0, idx));
      buffer = buffer.slice(idx + 2);
    }
  }
  // Flush a trailing event that was not terminated by a blank line.
  if (buffer.trim()) emit(buffer);
}
