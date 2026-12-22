import { useCallback, useEffect, useRef, useState } from 'react';
import {
  fetchMeta,
  fetchWorksheet,
  fetchWorksheets,
  streamGenerate,
  type GenerateParams,
  type MetaPayload,
  type Worksheet,
  type WorksheetSummary,
} from './api';
import {
  defaultParamValues,
  defaultScopeValues,
  effectiveCount,
  formatScopeLabel,
  paramLimits,
  paramsPayload,
  resolveScope,
  type ParamValues,
  type ScopeValues,
} from './scope';
import { ScopeForm } from './components/ScopeForm';
import { WorksheetView } from './components/WorksheetView';
import { LibraryView } from './components/LibraryView';
import { AbacusArt, BrandMark } from './icons';

type View = 'compose' | 'library' | 'worksheet';

const DEFAULT_SCOPE: ScopeValues = { mode: 'upto', n: 12, a: 10, b: 15 };

export default function App() {
  const [view, setView] = useState<View>('compose');
  const [meta, setMeta] = useState<MetaPayload | null>(null);
  const [metaError, setMetaError] = useState<string | null>(null);
  const [values, setValues] = useState<ScopeValues>(DEFAULT_SCOPE);
  const [params, setParams] = useState<ParamValues>(() => defaultParamValues());
  // The form is pre-filled with the skill defaults only once; a later
  // /api/meta refresh must not clobber what the teacher already edited.
  const metaInitRef = useRef(false);
  const [note, setNote] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [worksheet, setWorksheet] = useState<Worksheet | null>(null);
  const [summary, setSummary] = useState('');
  const [libraryCount, setLibraryCount] = useState<number | null>(null);
  const [libraryRefresh, setLibraryRefresh] = useState(0);
  const abortRef = useRef<AbortController | null>(null);
  const resultRef = useRef<HTMLDivElement | null>(null);

  const applyMeta = useCallback((m: MetaPayload) => {
    setMeta(m);
    if (metaInitRef.current) return;
    metaInitRef.current = true;
    const limits = paramLimits(m);
    setValues(defaultScopeValues(m));
    setParams((prev) => {
      // Keep anything the teacher typed before meta arrived.
      const defaults = defaultParamValues(limits);
      return {
        ...defaults,
        count: prev.count.trim() ? prev.count : defaults.count,
        minOperands: prev.minOperands.trim() ? prev.minOperands : defaults.minOperands,
        maxOperands: prev.maxOperands.trim() ? prev.maxOperands : defaults.maxOperands,
        digits: prev.digits.length ? prev.digits : defaults.digits,
        preferOp: prev.preferOp,
        easyToHard: prev.easyToHard,
        avoidRoundResults: prev.avoidRoundResults,
      };
    });
  }, []);

  const fetchLibraryCount = useCallback(() => {
    fetchWorksheets('')
      .then((res: { items: WorksheetSummary[] }) => setLibraryCount(res.items.length))
      .catch(() => setLibraryCount(null));
  }, []);

  useEffect(() => {
    let alive = true;
    fetchMeta()
      .then((m) => alive && applyMeta(m))
      .catch((e: Error) => alive && setMetaError(e.message));
    return () => {
      alive = false;
    };
  }, [applyMeta]);

  useEffect(() => {
    fetchLibraryCount();
  }, [fetchLibraryCount]);

  const range = resolveScope(values);

  const runGenerate = useCallback(
    async (opts: { excludeId?: string; overrideScope?: ScopeValues; overrideNote?: string }) => {
      if (busy) return;
      const scopeValues = opts.overrideScope ?? values;
      const noteValue = opts.overrideNote ?? note;
      const scopeRange = resolveScope(scopeValues);
      const limits = paramLimits(meta);

      const reqParams: GenerateParams = {
        mode: scopeValues.mode,
        n: scopeValues.mode === 'upto' ? scopeRange.end : undefined,
        a: scopeValues.mode === 'range' ? scopeRange.start : undefined,
        b: scopeValues.mode === 'range' ? scopeRange.end : undefined,
        note: noteValue,
        ...paramsPayload(params, limits),
        exclude_worksheet_id: opts.excludeId,
      };

      abortRef.current?.abort();
      const controller = new AbortController();
      abortRef.current = controller;

      setBusy(true);
      setError(null);
      setSummary('');
      let gotWorksheet: Worksheet | null = null;
      let streamError: string | null = null;
      let doneText: string | null = null;

      try {
        await streamGenerate(
          reqParams,
          (ev) => {
            switch (ev.type) {
              case 'worksheet':
                gotWorksheet = ev.worksheet;
                break;
              case 'done':
                doneText = ev.text;
                if (gotWorksheet) {
                  gotWorksheet = { ...gotWorksheet, elapsed_ms: ev.elapsed_ms };
                }
                break;
              case 'error':
                streamError = ev.message;
                break;
              default:
                break;
            }
          },
          controller.signal,
        );

        if (streamError) throw new Error(streamError);
        if (!gotWorksheet) throw new Error('Không có đề nào được trả về.');
        if (doneText) setSummary(doneText);

        setWorksheet(gotWorksheet);
        setView('worksheet');
        setLibraryRefresh((n) => n + 1);
        fetchLibraryCount();
        window.setTimeout(() => resultRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' }), 60);
      } catch (e) {
        if ((e as Error).name === 'AbortError') return;
        setError((e as Error).message || 'Có lỗi khi soạn đề.');
      } finally {
        setBusy(false);
      }
    },
    [busy, values, params, note, meta, fetchLibraryCount],
  );

  const handleGenerate = () => runGenerate({ overrideScope: values, overrideNote: note });

  const handleRegenerate = () => {
    if (!worksheet) return;
    const scopeValues: ScopeValues =
      worksheet.scope.mode === 'range'
        ? { mode: 'range', n: values.n, a: worksheet.scope.start, b: worksheet.scope.end }
        : { mode: 'upto', n: worksheet.scope.end, a: values.a, b: values.b };
    setValues(scopeValues);
    setNote(worksheet.note ?? '');
    runGenerate({ excludeId: worksheet.id, overrideScope: scopeValues, overrideNote: worksheet.note ?? '' });
  };

  const openWorksheet = useCallback(
    async (id: string) => {
      setBusy(true);
      setError(null);
      try {
        const ws = await fetchWorksheet(id);
        setWorksheet(ws);
        setSummary('');
        setView('worksheet');
        const next: ScopeValues =
          ws.scope.mode === 'range'
            ? { mode: 'range', n: values.n, a: ws.scope.start, b: ws.scope.end }
            : { mode: 'upto', n: ws.scope.end, a: values.a, b: values.b };
        setValues(next);
        setNote(ws.note ?? '');
      } catch (e) {
        setError((e as Error).message);
      } finally {
        setBusy(false);
      }
    },
    [values.a, values.b, values.n],
  );

  return (
    <div className="app-shell">
      <header className="topbar">
        <button className="brand" type="button" onClick={() => setView('compose')} aria-label="Bsmart — trang soạn đề">
          <BrandMark className="brand-mark" />
          <span style={{ textAlign: 'left' }}>
            <span className="brand-name">Bsmart</span>
            <br />
            <span className="brand-sub">Soạn đề tính nhẩm bàn tính</span>
          </span>
        </button>

        <nav className="topbar-nav" aria-label="Điều hướng chính">
          <button
            className="nav-btn"
            aria-current={view !== 'library' ? 'page' : undefined}
            onClick={() => setView(view === 'worksheet' && worksheet ? 'worksheet' : 'compose')}
          >
            Soạn đề
          </button>
          <button className="nav-btn" aria-current={view === 'library' ? 'page' : undefined} onClick={() => setView('library')}>
            Thư viện
            {libraryCount !== null && libraryCount > 0 && <span className="nav-count">{libraryCount}</span>}
          </button>
        </nav>
      </header>

      <main className="page">
        {view === 'compose' && (
          <>
            <section className="hero">
              <div>
                <div className="hero-eyebrow">Dành cho giáo viên bàn tính</div>
                <h1 className="hero-title">
                  Đề luyện tính nhẩm <em>vừa trình độ</em>, đúng từng kỹ thuật.
                </h1>
                <p className="hero-lede">
                  Chọn phạm vi bài học học sinh đã học — hệ thống soạn đủ 20 phép tính cộng trừ, phủ trọn chương
                  trình, kèm bảng chú thích kỹ thuật và file in sẵn.
                </p>
                <div className="hero-facts">
                  <span className="hero-fact">
                    <strong>26</strong>bài học
                  </span>
                  <span className="hero-fact">
                    <strong>20</strong>phép tính mỗi đề
                  </span>
                  <span className="hero-fact">
                    <strong>4</strong>kỹ thuật bàn tính
                  </span>
                </div>
              </div>
              <div className="abacus-stage">
                <AbacusArt className="abacus-svg" />
              </div>
            </section>

            {metaError && (
              <div className="error-strip" role="alert" style={{ marginBottom: 16 }}>
                <span>⚠</span>
                <span>
                  Không kết nối được máy chủ thuật toán: {metaError}. Hãy chắc chắn máy chủ Go trong service/
                  đang chạy (cổng cấu hình trong app/.env).
                </span>
              </div>
            )}

            <ScopeForm
              meta={meta}
              values={values}
              params={params}
              note={note}
              busy={busy}
              error={error}
              onChange={setValues}
              onParamsChange={setParams}
              onNoteChange={setNote}
              onGenerate={handleGenerate}
            />
            <p style={{ marginTop: 16, fontSize: 12.5, color: 'var(--ink-faint)' }}>
              Phạm vi hiện tại: <strong>{formatScopeLabel(range, values.mode)}</strong> · {range.end - range.start + 1} bài học ·{' '}
              {range.end >= 10 ? 'có cả cộng và trừ' : 'chỉ phép cộng (chưa học trừ)'} ·{' '}
              {effectiveCount(params, paramLimits(meta))} câu
            </p>
          </>
        )}

        {view === 'library' && (
          <LibraryView
            onOpen={openWorksheet}
            onNew={() => setView('compose')}
            onDeleted={fetchLibraryCount}
            refreshKey={libraryRefresh}
          />
        )}

        {view === 'worksheet' && worksheet && (
          <div ref={resultRef}>
            <div className="library-head">
              <div>
                <h2 className="library-title">Đề vừa soạn</h2>
                <p style={{ margin: '4px 0 0', fontSize: 13.5, color: 'var(--ink-soft)' }}>
                  {worksheet.scope_label} · {worksheet.problems.length} phép tính ·{' '}
                  {worksheet.lessons_covered.length} bài học được phủ
                  {worksheet.elapsed_ms ? ` · ${(worksheet.elapsed_ms / 1000).toFixed(1)}s` : ''}
                </p>
              </div>
              <button className="btn-ghost" type="button" onClick={() => setView('compose')}>
                ← Sửa phạm vi
              </button>
            </div>

            {busy && (
              <div className="status-strip" role="status" aria-live="polite" style={{ marginBottom: 16 }}>
                <span className="dot" />
                Đang soạn đề mới…
              </div>
            )}
            {error && (
              <div className="error-strip" role="alert" style={{ marginBottom: 16 }}>
                <span>⚠</span>
                <span>{error}</span>
              </div>
            )}

            <WorksheetView
              worksheet={worksheet}
              meta={meta}
              summary={summary}
              busy={busy}
              onRegenerate={handleRegenerate}
              onBack={() => setView('library')}
            />
          </div>
        )}
      </main>
    </div>
  );
}
