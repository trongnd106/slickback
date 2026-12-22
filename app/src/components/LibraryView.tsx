import { useEffect, useMemo, useState } from 'react';
import { deleteWorksheet, fetchWorksheets, type WorksheetSummary } from '../api';
import { IconSearch, IconSpark, IconTrash } from '../icons';

interface Props {
  onOpen: (id: string) => void;
  onNew: () => void;
  onDeleted?: () => void;
  refreshKey: number;
}

function timeAgo(ts: number): string {
  const diff = Math.max(0, Date.now() / 1000 - ts);
  if (diff < 60) return 'vừa xong';
  if (diff < 3600) return `${Math.round(diff / 60)} phút trước`;
  if (diff < 86400) return `${Math.round(diff / 3600)} giờ trước`;
  const d = new Date(ts * 1000);
  return d.toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric' });
}

export function LibraryView({ onOpen, onNew, onDeleted, refreshKey }: Props) {
  const [items, setItems] = useState<WorksheetSummary[] | null>(null);
  const [query, setQuery] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [deleting, setDeleting] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    const handle = window.setTimeout(
      () => {
        fetchWorksheets(query)
          .then((res) => {
            if (alive) {
              setItems(res.items);
              setError(null);
            }
          })
          .catch((e: Error) => alive && setError(e.message));
      },
      query ? 180 : 0,
    );
    return () => {
      alive = false;
      window.clearTimeout(handle);
    };
  }, [query, refreshKey]);

  const shown = useMemo(() => items ?? [], [items]);

  const remove = async (id: string) => {
    setDeleting(id);
    try {
      await deleteWorksheet(id);
      setItems((prev) => (prev ? prev.filter((it) => it.id !== id) : prev));
      onDeleted?.();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setDeleting(null);
    }
  };

  return (
    <section aria-label="Thư viện đề">
      <div className="library-head">
        <div>
          <h2 className="library-title">Thư viện đề đã tạo</h2>
          <p style={{ margin: '4px 0 0', fontSize: 13.5, color: 'var(--ink-soft)' }}>
            Mọi đề được lưu kèm file PDF, Word, Markdown và bảng đáp án.
          </p>
        </div>
        <div className="search-box">
          <IconSearch />
          <input
            type="search"
            placeholder="Tìm theo phạm vi, ghi chú…"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            aria-label="Tìm đề"
          />
        </div>
      </div>

      {error && (
        <div className="error-strip" role="alert">
          <span>⚠</span>
          <span>Không tải được thư viện: {error}</span>
        </div>
      )}

      {items === null && !error && (
        <div className="library-grid">
          {[0, 1, 2].map((i) => (
            <div className="skeleton-card" key={i} />
          ))}
        </div>
      )}

      {items !== null && shown.length === 0 && (
        <div className="empty-state">
          <h3>{query ? 'Không tìm thấy đề phù hợp' : 'Chưa có đề nào được lưu'}</h3>
          <p>
            {query
              ? 'Thử từ khoá khác, hoặc soạn một đề mới theo phạm vi bài học bạn muốn.'
              : 'Soạn đề đầu tiên theo phạm vi bài học của học sinh — mọi đề sẽ được lưu ở đây để dùng lại và tải file.'}
          </p>
          {!query && (
            <button className="btn-primary" style={{ flex: 'none', display: 'inline-flex' }} onClick={onNew}>
              <IconSpark /> Soạn đề đầu tiên
            </button>
          )}
        </div>
      )}

      {shown.length > 0 && (
        <div className="library-grid">
          {shown.map((it, idx) => (
            <article
              key={it.id}
              className="ws-card"
              style={{ animationDelay: `${Math.min(idx, 8) * 40}ms` }}
              onClick={() => onOpen(it.id)}
              role="button"
              tabIndex={0}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  onOpen(it.id);
                }
              }}
            >
              <div className="ws-card-head">
                <span className="ws-scope-badge">{it.scope_label}</span>
                <button
                  className="ws-delete"
                  type="button"
                  aria-label="Xoá đề"
                  title="Xoá đề"
                  disabled={deleting === it.id}
                  onClick={(e) => {
                    e.stopPropagation();
                    remove(it.id);
                  }}
                >
                  <IconTrash />
                </button>
              </div>
              <h3 className="ws-card-title">{it.title}</h3>
              {it.note && <p className="ws-card-note">“{it.note}”</p>}
              <div className="ws-preview">
                {(it.preview ?? []).slice(0, 3).map((p, i) => (
                  <span key={i}>{p}</span>
                ))}
                <span style={{ color: 'var(--ink-faint)', fontSize: 12 }}>… {it.problem_count} câu</span>
              </div>
              <div className="ws-card-foot">
                <span>
                  Phủ {it.lessons_covered.length} bài · {timeAgo(it.created_at)}
                </span>
                <span className="mini-dls">
                  {['worksheet.pdf', 'worksheet.docx', 'worksheet.md'].map((f) =>
                    it.files?.[f] ? (
                      <span className="mini-dl" key={f}>
                        {f.split('.').pop()}
                      </span>
                    ) : null,
                  )}
                </span>
              </div>
            </article>
          ))}
        </div>
      )}
    </section>
  );
}
