import {
  CheckSquare,
  Pause,
  Play,
  Plus,
  RefreshCw,
  Square,
  Trash2,
  UploadCloud,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import { formatBytes, formatEta, formatRatio, formatSpeed } from '../format';
import type { TorrentSummary } from '../types';
import { StatusBadge } from './StatusBadge';

interface TransferTableProps {
  torrents: TorrentSummary[];
  totalCount: number;
  selectedIds: Set<string>;
  activeId: string | null;
  onToggleSelect: (id: string) => void;
  onSelectAll: (ids: string[]) => void;
  onInspect: (id: string) => void;
  onStart: (id: string) => void;
  onStop: (id: string) => void;
  onVerify: (id: string) => void;
  onRemove: (torrent: TorrentSummary) => void;
  onQuickAddURI: (uri: string) => Promise<void>;
  onOpenAddModal: () => void;
}

export function TransferTable({
  torrents,
  totalCount,
  selectedIds,
  activeId,
  onToggleSelect,
  onSelectAll,
  onInspect,
  onStart,
  onStop,
  onVerify,
  onRemove,
  onQuickAddURI,
  onOpenAddModal,
}: TransferTableProps) {
  const [quickUri, setQuickUri] = useState('');
  const [submittingQuick, setSubmittingQuick] = useState(false);

  const allSelected =
    torrents.length > 0 && torrents.every((t) => selectedIds.has(t.id));

  // Keyboard navigation (j/k/ArrowDown/ArrowUp/Space)
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      if (
        target?.tagName === 'INPUT' ||
        target?.tagName === 'TEXTAREA' ||
        target?.tagName === 'SELECT'
      ) {
        return;
      }
      if (torrents.length === 0) return;

      if (e.key === 'j' || e.key === 'ArrowDown') {
        e.preventDefault();
        const curIdx = torrents.findIndex((t) => t.id === activeId);
        const nextIdx = curIdx < 0 ? 0 : Math.min(curIdx + 1, torrents.length - 1);
        onInspect(torrents[nextIdx].id);
      } else if (e.key === 'k' || e.key === 'ArrowUp') {
        e.preventDefault();
        const curIdx = torrents.findIndex((t) => t.id === activeId);
        const prevIdx = curIdx < 0 ? 0 : Math.max(curIdx - 1, 0);
        onInspect(torrents[prevIdx].id);
      } else if (e.key === ' ' && activeId) {
        e.preventDefault();
        onToggleSelect(activeId);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [torrents, activeId, onInspect, onToggleSelect]);

  const handleQuickSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = quickUri.trim();
    if (!trimmed) return;
    setSubmittingQuick(true);
    try {
      await onQuickAddURI(trimmed);
      setQuickUri('');
    } finally {
      setSubmittingQuick(false);
    }
  };

  if (totalCount === 0) {
    return (
      <div className="flex flex-1 items-center justify-center p-8">
        <div
          className="w-full max-w-md rounded-lg p-6 text-center"
          style={{
            backgroundColor: 'var(--bg-surface)',
            border: '1px solid var(--border-subtle)',
          }}
        >
          <div
            className="mx-auto mb-3 flex h-10 w-10 items-center justify-center rounded-md"
            style={{
              backgroundColor: 'var(--accent-soft)',
              color: 'var(--accent)',
            }}
          >
            <UploadCloud className="h-5 w-5" />
          </div>
          <h2 className="text-[14px] font-medium text-[var(--text-primary)]">
            No active transfers
          </h2>
          <p className="mt-1 text-[12px] text-[var(--text-secondary)]">
            Drop a <span className="font-mono-code">.torrent</span> file anywhere in this window or paste a magnet link below.
          </p>

          <form onSubmit={handleQuickSubmit} className="mt-4 flex gap-2">
            <input
              type="text"
              value={quickUri}
              onChange={(e) => setQuickUri(e.target.value)}
              placeholder="magnet:?xt=urn:btih:..."
              className="h-8 flex-1 rounded-md px-2.5 text-[12px] text-[var(--text-primary)] placeholder-[var(--text-muted)] outline-none"
              style={{
                backgroundColor: 'var(--bg-input)',
                border: '1px solid var(--border-subtle)',
              }}
            />
            <button
              type="submit"
              disabled={submittingQuick || !quickUri.trim()}
              className="h-8 rounded-md px-3 text-[12px] font-medium text-white disabled:opacity-50"
              style={{ backgroundColor: 'var(--accent)' }}
            >
              Add
            </button>
          </form>

          <button
            type="button"
            onClick={onOpenAddModal}
            className="mt-3 inline-flex items-center gap-1 text-[11.5px] text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
          >
            <Plus className="h-3.5 w-3.5" />
            Or upload a .torrent file with options (⌘K)
          </button>
        </div>
      </div>
    );
  }

  if (torrents.length === 0) {
    return (
      <div className="flex flex-1 items-center justify-center p-8 text-[13px] text-[var(--text-muted)]">
        No transfers match the current filter.
      </div>
    );
  }

  return (
    <div className="flex-1 overflow-auto">
      <table className="w-full min-w-[780px] border-collapse text-left">
        <thead
          className="sticky top-0 z-10 text-[11px] font-medium tracking-wide text-[var(--text-muted)] uppercase"
          style={{
            backgroundColor: 'var(--bg-canvas)',
            borderBottom: '1px solid var(--border-subtle)',
          }}
        >
          <tr>
            <th className="w-9 py-2 pl-4 pr-1">
              <button
                type="button"
                onClick={() =>
                  onSelectAll(allSelected ? [] : torrents.map((t) => t.id))
                }
                className="flex items-center text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                aria-label={allSelected ? 'Deselect all' : 'Select all'}
              >
                {allSelected ? (
                  <CheckSquare className="h-3.5 w-3.5" style={{ color: 'var(--accent)' }} />
                ) : (
                  <Square className="h-3.5 w-3.5" />
                )}
              </button>
            </th>
            <th className="py-2 pr-3">Name</th>
            <th className="w-24 py-2 px-2 text-right">Size</th>
            <th className="w-36 py-2 px-2">Progress</th>
            <th className="w-28 py-2 px-2">Status</th>
            <th className="w-24 py-2 px-2 text-right">Down</th>
            <th className="w-24 py-2 px-2 text-right">Up</th>
            <th className="w-20 py-2 px-2 text-right">ETA</th>
            <th className="w-16 py-2 px-2 text-right">Peers</th>
            <th className="w-16 py-2 px-2 text-right">Ratio</th>
            <th className="w-24 py-2 pr-4 pl-2 text-right" />
          </tr>
        </thead>
        <tbody>
          {torrents.map((t) => {
            const selected = selectedIds.has(t.id);
            const inspected = activeId === t.id;
            const isStopped = t.status === 'Stopped' || t.status === 'Stopping';
            const pct = Math.min(100, Math.max(0, t.progress * 100));
            const barColor = t.error
              ? 'var(--red)'
              : t.status === 'Seeding' || pct >= 100
                ? 'var(--emerald)'
                : t.status === 'Verifying' || t.status === 'Allocating'
                  ? 'var(--amber)'
                  : 'var(--accent)';

            return (
              <tr
                key={t.id}
                onClick={() => onInspect(t.id)}
                className="group cursor-pointer transition-colors"
                style={{
                  height: 44,
                  borderBottom: '1px solid var(--border-subtle)',
                  backgroundColor: inspected
                    ? 'var(--bg-surface-active)'
                    : selected
                      ? 'var(--accent-soft)'
                      : 'transparent',
                }}
              >
                <td
                  className="py-1.5 pl-4 pr-1"
                  onClick={(e) => {
                    e.stopPropagation();
                    onToggleSelect(t.id);
                  }}
                >
                  <button
                    type="button"
                    className="flex items-center text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                    aria-label={`Select ${t.name || t.infoHash}`}
                  >
                    {selected ? (
                      <CheckSquare className="h-3.5 w-3.5" style={{ color: 'var(--accent)' }} />
                    ) : (
                      <Square className="h-3.5 w-3.5" />
                    )}
                  </button>
                </td>

                <td className="max-w-[280px] py-1.5 pr-3">
                  <div className="flex items-center gap-2">
                    <span className="truncate font-medium text-[var(--text-primary)]">
                      {t.name || t.infoHash}
                    </span>
                    {t.sequential && (
                      <span
                        className="shrink-0 rounded px-1 py-0.5 text-[10px] text-[var(--text-muted)]"
                        style={{ border: '1px solid var(--border-subtle)' }}
                      >
                        SEQ
                      </span>
                    )}
                    {t.private && (
                      <span
                        className="shrink-0 rounded px-1 py-0.5 text-[10px] text-[var(--text-muted)]"
                        style={{ border: '1px solid var(--border-subtle)' }}
                      >
                        PRIV
                      </span>
                    )}
                  </div>
                  {t.error && (
                    <div className="truncate text-[11px]" style={{ color: 'var(--red)' }}>
                      {t.error}
                    </div>
                  )}
                </td>

                <td className="tabular-nums py-1.5 px-2 text-right text-[var(--text-secondary)]">
                  {t.bytesTotal > 0 ? formatBytes(t.bytesTotal) : '—'}
                </td>

                <td className="py-1.5 px-2">
                  <div className="flex items-center gap-2">
                    <div
                      className="h-[3px] flex-1 overflow-hidden rounded-full"
                      style={{ backgroundColor: 'var(--border-strong)' }}
                    >
                      <div
                        className="h-full rounded-full transition-all duration-300"
                        style={{
                          width: `${pct.toFixed(1)}%`,
                          backgroundColor: barColor,
                        }}
                      />
                    </div>
                    <span className="tabular-nums w-10 text-right text-[11.5px] text-[var(--text-secondary)]">
                      {pct.toFixed(pct === 100 || pct === 0 ? 0 : 1)}%
                    </span>
                  </div>
                </td>

                <td className="py-1.5 px-2">
                  <StatusBadge status={t.status} hasError={Boolean(t.error)} />
                </td>

                <td className="tabular-nums py-1.5 px-2 text-right">
                  <span
                    style={{
                      color:
                        t.speedDownload > 0 ? 'var(--text-primary)' : 'var(--text-muted)',
                    }}
                  >
                    {t.speedDownload > 0 ? formatSpeed(t.speedDownload) : '—'}
                  </span>
                </td>

                <td className="tabular-nums py-1.5 px-2 text-right">
                  <span
                    style={{
                      color:
                        t.speedUpload > 0 ? 'var(--text-primary)' : 'var(--text-muted)',
                    }}
                  >
                    {t.speedUpload > 0 ? formatSpeed(t.speedUpload) : '—'}
                  </span>
                </td>

                <td className="tabular-nums py-1.5 px-2 text-right text-[var(--text-secondary)]">
                  {formatEta(t.eta)}
                </td>

                <td className="tabular-nums py-1.5 px-2 text-right text-[var(--text-secondary)]">
                  {t.peersTotal}
                </td>

                <td className="tabular-nums py-1.5 px-2 text-right text-[var(--text-secondary)]">
                  {formatRatio(t.ratio)}
                </td>

                <td
                  className="py-1.5 pr-4 pl-2 text-right"
                  onClick={(e) => e.stopPropagation()}
                >
                  <div className="flex items-center justify-end gap-0.5 opacity-0 transition-opacity group-hover:opacity-100">
                    {isStopped ? (
                      <button
                        type="button"
                        onClick={() => onStart(t.id)}
                        className="rounded p-1 text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
                        title="Start"
                      >
                        <Play className="h-3.5 w-3.5" />
                      </button>
                    ) : (
                      <button
                        type="button"
                        onClick={() => onStop(t.id)}
                        className="rounded p-1 text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
                        title="Stop"
                      >
                        <Pause className="h-3.5 w-3.5" />
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={() => onVerify(t.id)}
                      className="rounded p-1 text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
                      title="Verify pieces"
                    >
                      <RefreshCw className="h-3.5 w-3.5" />
                    </button>
                    <button
                      type="button"
                      onClick={() => onRemove(t)}
                      className="rounded p-1 text-[var(--text-secondary)] hover:bg-[var(--red-soft)] hover:text-[var(--red)]"
                      title="Remove"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
