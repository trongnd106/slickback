import { useMemo } from 'react';
import type { MetaPayload } from '../api';
import {
  effectiveCount,
  lessonKind,
  paramLimits,
  resolveScope,
  formatScopeLabel,
  subtractAllowed,
  type ParamLimits,
  type ParamValues,
  type ScopeValues,
} from '../scope';
import { IconSpark } from '../icons';

interface Props {
  meta: MetaPayload | null;
  values: ScopeValues;
  params: ParamValues;
  note: string;
  busy: boolean;
  error: string | null;
  onChange: (values: ScopeValues) => void;
  onParamsChange: (params: ParamValues) => void;
  onNoteChange: (note: string) => void;
  onGenerate: () => void;
}

const LESSON_N = 26;

const NOTE_SUGGESTIONS = [
  'Ưu tiên phép trừ',
  'Ưu tiên phép cộng',
  'Câu khó dần về cuối',
  'Tránh số tròn chục',
  'Chỉ dùng số có 2 chữ số',
  'Tối đa 3 toán hạng',
];

export function ScopeForm({
  meta,
  values,
  params,
  note,
  busy,
  error,
  onChange,
  onParamsChange,
  onNoteChange,
  onGenerate,
}: Props) {
  const range = useMemo(() => resolveScope(values), [values]);
  const subOk = subtractAllowed(range);
  const limits: ParamLimits = useMemo(() => paramLimits(meta), [meta]);
  const count = effectiveCount(params, limits);

  const set = (patch: Partial<ScopeValues>) => onChange({ ...values, ...patch });
  const setParam = (patch: Partial<ParamValues>) => onParamsChange({ ...params, ...patch });
  const toggleDigit = (d: number) => {
    const next = params.digits.includes(d)
      ? params.digits.filter((x) => x !== d)
      : [...params.digits, d].sort((a, b) => a - b);
    setParam({ digits: next });
  };
  const digitsField = meta?.fields?.find((f) => f.name === 'digits');

  const sliderPct = values.mode === 'upto' ? ((range.end - 1) / (LESSON_N - 1)) * 100 : 0;

  const startName = meta?.lessons.find((l) => l.lesson === range.start)?.name ?? `Bài ${range.start}`;
  const endName = meta?.lessons.find((l) => l.lesson === range.end)?.name ?? `Bài ${range.end}`;

  return (
    <form
      className="form-card"
      onSubmit={(e) => {
        e.preventDefault();
        if (!busy) onGenerate();
      }}
    >
      <div className="form-head">
        <h2 className="form-title">Thiết lập đề</h2>
        <span className="form-hint">{count} phép tính · cộng &amp; trừ</span>
      </div>

      <div className="field-label" id="mode-label">
        Phạm vi chương trình
      </div>
      <div className="segmented" role="group" aria-labelledby="mode-label">
        <button type="button" aria-pressed={values.mode === 'upto'} onClick={() => set({ mode: 'upto' })}>
          <strong>Học tới bài N</strong>
          <span>Ôn tích luỹ từ bài 1 đến N</span>
        </button>
        <button type="button" aria-pressed={values.mode === 'range'} onClick={() => set({ mode: 'range' })}>
          <strong>Ôn khoảng A–B</strong>
          <span>Chỉ luyện đúng đoạn A đến B</span>
        </button>
      </div>

      {values.mode === 'upto' ? (
        <div className="lesson-picker">
          <div className="lesson-readout">
            <span className="big" aria-live="polite">
              {String(range.end).padStart(2, '0')}
            </span>
            <span className="names">
              Học sinh đã học tới <strong>{endName}</strong>
            </span>
          </div>
          <input
            className="lesson-slider"
            type="range"
            min={1}
            max={LESSON_N}
            step={1}
            value={range.end}
            style={{ ['--pct' as string]: `${sliderPct}%` }}
            aria-label="Học tới bài"
            onChange={(e) => set({ n: Number(e.target.value) })}
          />
          <div className="slider-scale">
            <span>1 · Cộng 1</span>
            <span>19 · Mix cộng</span>
            <span>26 · Hết chương trình</span>
          </div>
        </div>
      ) : (
        <div className="lesson-picker">
          <div className="range-row">
            <div>
              <div className="field-label">Từ bài</div>
              <input
                className="num-input"
                type="number"
                min={1}
                max={26}
                value={values.a}
                aria-label="Từ bài"
                onChange={(e) => set({ a: Number(e.target.value) })}
              />
            </div>
            <span className="dash" aria-hidden="true">
              →
            </span>
            <div>
              <div className="field-label">Đến bài</div>
              <input
                className="num-input"
                type="number"
                min={1}
                max={26}
                value={values.b}
                aria-label="Đến bài"
                onChange={(e) => set({ b: Number(e.target.value) })}
              />
            </div>
          </div>
          <div className="slider-scale" style={{ marginTop: 8 }}>
            <span>{startName}</span>
            <span>{endName}</span>
          </div>
        </div>
      )}

      <div className="field-label" style={{ marginTop: 18 }}>
        Chương trình được phép ra đề
      </div>
      <div className="scope-ribbon" aria-hidden="true">
        {Array.from({ length: LESSON_N }, (_, i) => {
          const lesson = i + 1;
          const inScope = lesson >= range.start && lesson <= range.end;
          const kind = lessonKind(lesson);
          const cls = [
            'scope-cell',
            inScope ? 'in' : '',
            inScope && kind === 'sub' ? 'sub' : '',
            inScope && kind.startsWith('mix') ? 'mix' : '',
          ]
            .filter(Boolean)
            .join(' ');
          return <div key={lesson} className={cls} title={`Bài ${lesson}`} />;
        })}
      </div>
      <div className="scope-legend">
        <span>
          <i style={{ background: '#2e6f5e' }} />
          Cộng
        </span>
        <span>
          <i style={{ background: '#b23a2b' }} />
          Trừ
        </span>
        <span>
          <i style={{ background: '#d9a441' }} />
          Mix
        </span>
        <span style={{ marginLeft: 'auto' }}>{range.end - range.start + 1} bài học</span>
      </div>

      <p className="scope-summary-text" style={{ margin: '10px 0 0', fontSize: 12.5, color: 'var(--ink-faint)' }}>
        {formatScopeLabel(range, values.mode)} — {range.end >= 10 ? 'ôn cả phép cộng và phép trừ' : 'chỉ phép cộng (chưa học trừ)'}.
      </p>
      {!subOk && (
        <div className="status-strip" style={{ background: 'var(--amber-soft)', color: 'var(--amber)' }}>
          <span>
            Học sinh chưa học phép trừ (từ bài 10). Đề sẽ chỉ gồm phép cộng — đúng nguyên tắc “chỉ ra dạng đã học”.
          </span>
        </div>
      )}

      <details className="advanced-params">
        <summary>
          Tuỳ chọn nâng cao{' '}
          <span className="opt">
            · mặc định của chương trình: {limits.count.default} câu, {limits.minOperands.default}–
            {limits.maxOperands.default} toán hạng, {limits.digits.default.join(', ')} chữ số
          </span>
        </summary>

        <div className="param-grid">
          <div className="param-field">
            <label className="field-label" htmlFor="count-input">
              Số phép tính
            </label>
            <input
              id="count-input"
              className="num-input num-input-sm"
              type="number"
              min={limits.count.min}
              max={limits.count.max}
              placeholder={String(limits.count.default)}
              value={params.count}
              onChange={(e) => setParam({ count: e.target.value })}
            />
            <span className="param-hint">
              Cho phép {limits.count.min}–{limits.count.max} câu
            </span>
          </div>

          <div className="param-field">
            <div className="field-label">Số toán hạng mỗi câu</div>
            <div className="range-row">
              <input
                className="num-input num-input-sm"
                type="number"
                min={limits.minOperands.min}
                max={limits.minOperands.max}
                placeholder={String(limits.minOperands.default)}
                aria-label="Số toán hạng tối thiểu"
                value={params.minOperands}
                onChange={(e) => setParam({ minOperands: e.target.value })}
              />
              <span className="dash" aria-hidden="true">
                →
              </span>
              <input
                className="num-input num-input-sm"
                type="number"
                min={limits.maxOperands.min}
                max={limits.maxOperands.max}
                placeholder={String(limits.maxOperands.default)}
                aria-label="Số toán hạng tối đa"
                value={params.maxOperands}
                onChange={(e) => setParam({ maxOperands: e.target.value })}
              />
            </div>
            <span className="param-hint">
              Cho phép {limits.minOperands.min}–{limits.maxOperands.max} toán hạng
            </span>
          </div>

          <div className="param-field">
            <div className="field-label">
              Số chữ số <span className="opt">· không chọn = cả {limits.digits.default.join(', ')}</span>
            </div>
            <div className="digit-chips" role="group" aria-label={digitsField?.label ?? 'Số chữ số của toán hạng'}>
              {limits.digits.options.map((d) => {
                const active = params.digits.includes(d);
                return (
                  <button
                    key={d}
                    type="button"
                    className={`note-chip${active ? ' active' : ''}`}
                    aria-pressed={active}
                    onClick={() => toggleDigit(d)}
                  >
                    {d} chữ số
                  </button>
                );
              })}
            </div>
          </div>

          <div className="param-field">
            <div className="field-label">Ưu tiên toán tử</div>
            <div className="digit-chips" role="group" aria-label="Ưu tiên toán tử">
              {(
                [
                  ['', 'Cân bằng'],
                  ['add', 'Ưu tiên cộng'],
                  ['sub', 'Ưu tiên trừ'],
                ] as const
              ).map(([value, label]) => (
                <button
                  key={value || 'none'}
                  type="button"
                  className={`note-chip${params.preferOp === value ? ' active' : ''}`}
                  aria-pressed={params.preferOp === value}
                  disabled={value === 'sub' && !subOk}
                  onClick={() => setParam({ preferOp: value })}
                >
                  {label}
                </button>
              ))}
            </div>
          </div>

          <div className="param-field param-field-wide">
            <div className="digit-chips" role="group" aria-label="Tuỳ chọn thứ tự và kết quả">
              <button
                type="button"
                className={`note-chip${params.easyToHard ? ' active' : ''}`}
                aria-pressed={params.easyToHard}
                onClick={() => setParam({ easyToHard: !params.easyToHard })}
              >
                Câu khó dần về cuối
              </button>
              <button
                type="button"
                className={`note-chip${params.avoidRoundResults ? ' active' : ''}`}
                aria-pressed={params.avoidRoundResults}
                onClick={() => setParam({ avoidRoundResults: !params.avoidRoundResults })}
              >
                Tránh kết quả tròn chục
              </button>
            </div>
          </div>
        </div>
      </details>

      <div className="field-block">
        <label className="field-label" htmlFor="note-input">
          Ghi chú thêm <span className="opt">· tuỳ chọn, ngôn ngữ tự nhiên</span>
        </label>
        <textarea
          id="note-input"
          className="note-input"
          placeholder="VD: ưu tiên phép trừ, câu khó dần về cuối, tránh số tròn chục…"
          value={note}
          onChange={(e) => onNoteChange(e.target.value)}
        />
        <div className="note-chips" aria-label="Gợi ý ghi chú">
          {NOTE_SUGGESTIONS.map((s) => {
            const active = note.toLowerCase().includes(s.toLowerCase());
            return (
              <button
                key={s}
                type="button"
                className={`note-chip${active ? ' active' : ''}`}
                aria-pressed={active}
                onClick={() => {
                  if (active) {
                    const next = note
                      .split(/[,.;\n]/)
                      .map((part) => part.trim())
                      .filter((part) => part && part.toLowerCase() !== s.toLowerCase())
                      .join(', ');
                    onNoteChange(next);
                  } else {
                    const base = note.trim();
                    onNoteChange(base ? `${base.replace(/[,.;\s]+$/, '')}, ${s.toLowerCase()}` : s);
                  }
                }}
              >
                {s}
              </button>
            );
          })}
        </div>
        <p className="note-hint">
          Hệ thống hiểu các ý như: ưu tiên phép trừ/cộng, câu khó dần về cuối, tránh số tròn chục,
          số chữ số, số toán hạng. Ghi chú khác vẫn được ghi lại kèm đề.
        </p>
      </div>

      <div className="form-actions">
        <button className="btn-primary" type="submit" disabled={busy}>
          {busy ? (
            <>
              <span className="spinner" /> Đang soạn đề…
            </>
          ) : (
            <>
              <IconSpark /> Soạn đề {count} câu
            </>
          )}
        </button>
      </div>

      {error && (
        <div className="error-strip" role="alert">
          <span>⚠</span>
          <span>{error}</span>
        </div>
      )}
    </form>
  );
}
