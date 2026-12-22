import { useMemo, useState } from 'react';
import { downloadUrl, formatBytes, lessonName, type MetaPayload, type Worksheet } from '../api';
import { IconDownload, IconRefresh } from '../icons';

interface Props {
  worksheet: Worksheet;
  meta: MetaPayload | null;
  summary?: string;
  busy: boolean;
  onRegenerate: () => void;
  onBack?: () => void;
}

const DL_ORDER = ['worksheet.pdf', 'worksheet.docx', 'worksheet.md', 'answers.md', 'worksheet.json'];

export function WorksheetView({ worksheet, meta, summary, busy, onRegenerate, onBack }: Props) {
  const [showAnswers, setShowAnswers] = useState(false);

  const files = useMemo(
    () => DL_ORDER.map((name) => worksheet.files[name]).filter(Boolean),
    [worksheet.files],
  );
  const covered = useMemo(() => new Set(worksheet.lessons_covered), [worksheet.lessons_covered]);
  const range = worksheet.scope;
  const inScopeCount = range.end - range.start + 1;
  const generatorNotes = worksheet.notes ?? [];

  return (
    <div className="viewer-layout">
      <div>
        {(summary || generatorNotes.length > 0) && (
          <div className="assistant-bubble" role="note" aria-label="Ghi chú về đề vừa soạn">
            {summary && <p className="assistant-text">{summary}</p>}
            {generatorNotes.map((n, i) => (
              <p className="assistant-detail" key={i}>
                {n}
              </p>
            ))}
          </div>
        )}
        <article className="paper-sheet" aria-label="Đề bài">
          <div className="sheet-content">
            <h2 className="sheet-title">{worksheet.title}</h2>
            <div className="sheet-meta">
              <span>
                <strong>{worksheet.scope_label}</strong>
              </span>
              <span>{worksheet.problems.length} phép tính</span>
              <span>
                Phủ <strong>{worksheet.lessons_covered.length}</strong>/{inScopeCount} bài học
              </span>
            </div>

            <div className="sheet-name-line">
              <span>Họ và tên</span>
              <span>Ngày</span>
            </div>

            <div className={`problem-grid${showAnswers ? ' show-answers' : ''}`}>
              {worksheet.problems.map((p, i) => (
                <div className="problem-row" key={`${worksheet.id}-${i}`}>
                  <span className="problem-num">{String(i + 1).padStart(2, '0')}</span>
                  <span className="problem-expr">{p.problem}</span>
                  <span className="problem-answer" aria-label={`Đáp án câu ${i + 1}`}>
                    = {p.final_result}
                  </span>
                </div>
              ))}
            </div>
          </div>
        </article>
      </div>

      <aside className="side-stack">
        <div className="side-card">
          <h3>Tải đề</h3>
          <div className="dl-list">
            {files.map((f) => (
              <a
                key={f.name}
                className="dl-btn"
                href={downloadUrl(worksheet, f.name)}
                download
                target="_blank"
                rel="noreferrer"
              >
                <span className="ext">{f.name.split('.').pop()}</span>
                <span>{f.label.replace(/^Đề\s*/, '')}</span>
                <span className="size">{formatBytes(f.size)}</span>
              </a>
            ))}
          </div>
          <button className="btn-ghost" type="button" style={{ width: '100%', justifyContent: 'center', marginTop: 10 }} onClick={onRegenerate} disabled={busy}>
            <IconRefresh /> Tạo đề khác cùng phạm vi
          </button>
        </div>

        <div className="side-card">
          <h3>Độ phủ bài học</h3>
          <div className="coverage-grid">
            {Array.from({ length: 26 }, (_, i) => {
              const lesson = i + 1;
              const hit = covered.has(lesson);
              const mix = lesson >= 19;
              return (
                <div
                  key={lesson}
                  className={`cov-cell${hit ? ' hit' : ''}${hit && mix ? ' mix' : ''}`}
                  title={`Bài ${lesson} — ${lessonName(meta, lesson)}${hit ? ' (có trong đề)' : ' (không có)'}`}
                >
                  {lesson}
                </div>
              );
            })}
          </div>
        </div>

        <div className="side-card">
          <h3>Giáo viên</h3>
          <button
            type="button"
            className="answer-toggle"
            aria-pressed={showAnswers}
            onClick={() => setShowAnswers((v) => !v)}
          >
            <span>Hiện đáp án trên đề</span>
            <span className="switch" aria-hidden="true" />
          </button>

          <details className="tech-details">
            <summary>Chú thích bài học &amp; kỹ thuật</summary>
            <table className="tech-table">
              <tbody>
                {worksheet.problems.map((p, i) => (
                  <tr key={i}>
                    <td>{i + 1}</td>
                    <td>{p.coverage}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </details>

          {onBack && (
            <button className="btn-ghost" type="button" style={{ width: '100%', justifyContent: 'center', marginTop: 14 }} onClick={onBack}>
              <IconDownload style={{ transform: 'rotate(90deg)' }} /> Về thư viện
            </button>
          )}
        </div>
      </aside>
    </div>
  );
}
