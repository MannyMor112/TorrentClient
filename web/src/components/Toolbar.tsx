import {
  ArrowDownUp,
  CheckCheck,
  Gauge,
  Pause,
  Play,
  Plus,
  Search,
  Trash2,
  X,
} from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import type { SortDir, SortKey, SpeedLimits } from '../types';

interface ToolbarProps {
  search: string;
  onSearchChange: (v: string) => void;
  sortKey: SortKey;
  sortDir: SortDir;
  onSortChange: (key: SortKey) => void;
  onToggleSortDir: () => void;
  selectedCount: number;
  onBatchAction: (action: 'start' | 'stop' | 'verify') => void;
  onBatchRemove: () => void;
  onClearSelection: () => void;
  limits: SpeedLimits;
  onUpdateLimits: (next: SpeedLimits) => Promise<void>;
  onOpenAdd: () => void;
}

const SORT_OPTIONS: { key: SortKey; label: string }[] = [
  { key: 'added', label: 'Added' },
  { key: 'name', label: 'Name' },
  { key: 'size', label: 'Size' },
  { key: 'progress', label: 'Progress' },
  { key: 'down', label: 'Download Speed' },
  { key: 'up', label: 'Upload Speed' },
];

export function Toolbar({
  search,
  onSearchChange,
  sortKey,
  sortDir,
  onSortChange,
  onToggleSortDir,
  selectedCount,
  onBatchAction,
  onBatchRemove,
  onClearSelection,
  limits,
  onUpdateLimits,
  onOpenAdd,
}: ToolbarProps) {
  const searchRef = useRef<HTMLInputElement>(null);
  const [limitOpen, setLimitOpen] = useState(false);
  const [dlDraft, setDlDraft] = useState(String(limits.downloadKBps));
  const [ulDraft, setUlDraft] = useState(String(limits.uploadKBps));
  const [savingLimits, setSavingLimits] = useState(false);

  useEffect(() => {
    setDlDraft(String(limits.downloadKBps));
    setUlDraft(String(limits.uploadKBps));
  }, [limits.downloadKBps, limits.uploadKBps]);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      const typing =
        target?.tagName === 'INPUT' ||
        target?.tagName === 'TEXTAREA' ||
        target?.tagName === 'SELECT';
      if (e.key === '/' && !typing && !e.metaKey && !e.ctrlKey) {
        e.preventDefault();
        searchRef.current?.focus();
      } else if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        onOpenAdd();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [onOpenAdd]);

  const hasLimits = limits.downloadKBps > 0 || limits.uploadKBps > 0;

  const handleSaveLimits = async (e: React.FormEvent) => {
    e.preventDefault();
    setSavingLimits(true);
    try {
      await onUpdateLimits({
        downloadKBps: Math.max(0, Math.floor(Number(dlDraft) || 0)),
        uploadKBps: Math.max(0, Math.floor(Number(ulDraft) || 0)),
      });
      setLimitOpen(false);
    } finally {
      setSavingLimits(false);
    }
  };

  return (
    <header
      className="flex h-12 shrink-0 items-center justify-between gap-3 px-4"
      style={{
        backgroundColor: 'var(--bg-canvas)',
        borderBottom: '1px solid var(--border-subtle)',
      }}
    >
      {/* Left: Search OR batch selection bar */}
      {selectedCount > 0 ? (
        <div className="flex items-center gap-2">
          <span className="tabular-nums text-[12px] font-medium text-[var(--text-primary)]">
            {selectedCount} selected
          </span>
          <div className="mx-1 h-4 w-px" style={{ backgroundColor: 'var(--border-subtle)' }} />
          <button
            type="button"
            onClick={() => onBatchAction('start')}
            className="inline-flex items-center gap-1.5 rounded px-2.5 py-1 text-[12px] font-medium text-[var(--text-secondary)] transition-colors hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
          >
            <Play className="h-3.5 w-3.5" />
            Start
          </button>
          <button
            type="button"
            onClick={() => onBatchAction('stop')}
            className="inline-flex items-center gap-1.5 rounded px-2.5 py-1 text-[12px] font-medium text-[var(--text-secondary)] transition-colors hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
          >
            <Pause className="h-3.5 w-3.5" />
            Stop
          </button>
          <button
            type="button"
            onClick={() => onBatchAction('verify')}
            className="inline-flex items-center gap-1.5 rounded px-2.5 py-1 text-[12px] font-medium text-[var(--text-secondary)] transition-colors hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
          >
            <CheckCheck className="h-3.5 w-3.5" />
            Verify
          </button>
          <button
            type="button"
            onClick={onBatchRemove}
            className="inline-flex items-center gap-1.5 rounded px-2.5 py-1 text-[12px] font-medium transition-colors hover:bg-[var(--red-soft)]"
            style={{ color: 'var(--red)' }}
          >
            <Trash2 className="h-3.5 w-3.5" />
            Remove
          </button>
          <button
            type="button"
            onClick={onClearSelection}
            className="ml-1 rounded p-1 text-[var(--text-muted)] hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
            title="Clear selection"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        </div>
      ) : (
        <div className="relative flex max-w-sm flex-1 items-center">
          <Search className="pointer-events-none absolute left-2.5 h-3.5 w-3.5 text-[var(--text-muted)]" />
          <input
            ref={searchRef}
            type="text"
            value={search}
            onChange={(e) => onSearchChange(e.target.value)}
            placeholder="Filter transfers or infohash..."
            className="h-8 w-full rounded-md pr-12 pl-8 text-[12.5px] text-[var(--text-primary)] placeholder-[var(--text-muted)] outline-none transition-colors"
            style={{
              backgroundColor: 'var(--bg-input)',
              border: '1px solid var(--border-subtle)',
            }}
          />
          {search ? (
            <button
              type="button"
              onClick={() => onSearchChange('')}
              className="absolute right-2 rounded p-0.5 text-[var(--text-muted)] hover:text-[var(--text-primary)]"
              aria-label="Clear search"
            >
              <X className="h-3.5 w-3.5" />
            </button>
          ) : (
            <kbd
              className="pointer-events-none absolute right-2 rounded px-1.5 py-0.5 text-[10px] text-[var(--text-muted)]"
              style={{ border: '1px solid var(--border-subtle)' }}
            >
              /
            </kbd>
          )}
        </div>
      )}

      {/* Right: Sort, speed limits, primary add */}
      <div className="flex items-center gap-2">
        {/* Sort control */}
        <div
          className="hidden items-center rounded-md sm:flex"
          style={{
            backgroundColor: 'var(--bg-surface)',
            border: '1px solid var(--border-subtle)',
          }}
        >
          <select
            value={sortKey}
            onChange={(e) => onSortChange(e.target.value as SortKey)}
            aria-label="Sort transfers by"
            className="h-7 cursor-pointer bg-transparent pr-1 pl-2.5 text-[12px] text-[var(--text-secondary)] outline-none"
          >
            {SORT_OPTIONS.map((opt) => (
              <option key={opt.key} value={opt.key} style={{ backgroundColor: 'var(--bg-surface)' }}>
                {opt.label}
              </option>
            ))}
          </select>
          <button
            type="button"
            onClick={onToggleSortDir}
            className="flex h-7 items-center px-2 text-[var(--text-muted)] hover:text-[var(--text-primary)]"
            style={{ borderLeft: '1px solid var(--border-subtle)' }}
            title={`Sort ${sortDir === 'asc' ? 'ascending' : 'descending'}`}
          >
            <ArrowDownUp className="h-3 w-3" />
          </button>
        </div>

        {/* Speed limit quick popover */}
        <div className="relative">
          <button
            type="button"
            onClick={() => setLimitOpen((v) => !v)}
            className="inline-flex h-7 items-center gap-1.5 rounded-md px-2.5 text-[12px] tabular-nums transition-colors hover:bg-[var(--bg-surface-hover)]"
            style={{
              backgroundColor: hasLimits ? 'var(--amber-soft)' : 'var(--bg-surface)',
              border: `1px solid ${hasLimits ? 'rgba(245, 158, 11, 0.3)' : 'var(--border-subtle)'}`,
              color: hasLimits ? 'var(--amber)' : 'var(--text-secondary)',
            }}
            title="Global speed limits"
          >
            <Gauge className="h-3.5 w-3.5" />
            <span className="hidden md:inline">
              {hasLimits
                ? `↓${limits.downloadKBps || '∞'} / ↑${limits.uploadKBps || '∞'} KB/s`
                : 'Unlimited'}
            </span>
          </button>

          {limitOpen && (
            <form
              onSubmit={handleSaveLimits}
              className="absolute right-0 z-30 mt-1.5 w-64 rounded-lg p-3"
              style={{
                backgroundColor: 'var(--bg-surface)',
                border: '1px solid var(--border-strong)',
                boxShadow: 'var(--shadow-modal)',
              }}
            >
              <div className="mb-2.5 flex items-center justify-between">
                <span className="text-[12px] font-medium text-[var(--text-primary)]">
                  Speed Limits (KB/s)
                </span>
                <button
                  type="button"
                  onClick={() => setLimitOpen(false)}
                  className="text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                >
                  <X className="h-3.5 w-3.5" />
                </button>
              </div>
              <div className="space-y-2">
                <label className="block">
                  <span className="mb-1 block text-[11px] text-[var(--text-secondary)]">
                    Download limit (0 = unlimited)
                  </span>
                  <input
                    type="number"
                    min={0}
                    value={dlDraft}
                    onChange={(e) => setDlDraft(e.target.value)}
                    className="h-7 w-full rounded px-2 text-[12px] tabular-nums text-[var(--text-primary)] outline-none"
                    style={{
                      backgroundColor: 'var(--bg-input)',
                      border: '1px solid var(--border-subtle)',
                    }}
                  />
                </label>
                <label className="block">
                  <span className="mb-1 block text-[11px] text-[var(--text-secondary)]">
                    Upload limit (0 = unlimited)
                  </span>
                  <input
                    type="number"
                    min={0}
                    value={ulDraft}
                    onChange={(e) => setUlDraft(e.target.value)}
                    className="h-7 w-full rounded px-2 text-[12px] tabular-nums text-[var(--text-primary)] outline-none"
                    style={{
                      backgroundColor: 'var(--bg-input)',
                      border: '1px solid var(--border-subtle)',
                    }}
                  />
                </label>
              </div>
              <div className="mt-3 flex items-center justify-end gap-2">
                <button
                  type="button"
                  onClick={() => {
                    setDlDraft('0');
                    setUlDraft('0');
                  }}
                  className="rounded px-2 py-1 text-[11px] text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)]"
                >
                  Clear
                </button>
                <button
                  type="submit"
                  disabled={savingLimits}
                  className="rounded px-2.5 py-1 text-[11px] font-medium text-white transition-colors"
                  style={{ backgroundColor: 'var(--accent)' }}
                >
                  {savingLimits ? 'Saving...' : 'Apply'}
                </button>
              </div>
            </form>
          )}
        </div>

        {/* Primary Add Torrent button */}
        <button
          type="button"
          onClick={onOpenAdd}
          className="inline-flex h-7 items-center gap-1.5 rounded-md px-2.5 text-[12px] font-medium text-white transition-opacity hover:opacity-95"
          style={{ backgroundColor: 'var(--accent)' }}
        >
          <Plus className="h-3.5 w-3.5" />
          <span>Add Torrent</span>
        </button>
      </div>
    </header>
  );
}
