import { AlertTriangle, X } from 'lucide-react';
import { useEffect, useState } from 'react';
import type { TorrentSummary } from '../types';

interface RemoveModalProps {
  targets: TorrentSummary[];
  onClose: () => void;
  onConfirm: (deleteData: boolean) => Promise<void>;
}

export function RemoveModal({ targets, onClose, onConfirm }: RemoveModalProps) {
  const [deleteData, setDeleteData] = useState(false);
  const [removing, setRemoving] = useState(false);

  useEffect(() => {
    setDeleteData(false);
  }, [targets]);

  useEffect(() => {
    if (targets.length === 0) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [targets.length, onClose]);

  if (targets.length === 0) return null;

  const handleConfirm = async () => {
    setRemoving(true);
    try {
      await onConfirm(deleteData);
      onClose();
    } finally {
      setRemoving(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-[2px]"
      onClick={onClose}
    >
      <div
        className="w-full max-w-md rounded-lg"
        style={{
          backgroundColor: 'var(--bg-surface)',
          border: '1px solid var(--border-strong)',
          boxShadow: 'var(--shadow-modal)',
        }}
        onClick={(e) => e.stopPropagation()}
      >
        <div
          className="flex items-center justify-between px-4 py-3"
          style={{ borderBottom: '1px solid var(--border-subtle)' }}
        >
          <div className="flex items-center gap-2">
            <AlertTriangle className="h-4 w-4" style={{ color: 'var(--red)' }} />
            <h2 className="text-[14px] font-semibold text-[var(--text-primary)]">
              Remove {targets.length === 1 ? 'Transfer' : `${targets.length} Transfers`}
            </h2>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded p-1 text-[var(--text-muted)] hover:bg-[var(--bg-surface-hover)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="p-4">
          <p className="text-[12.5px] text-[var(--text-secondary)]">
            {targets.length === 1 ? (
              <>
                Remove{' '}
                <span className="font-medium text-[var(--text-primary)]">
                  {targets[0].name || targets[0].infoHash}
                </span>{' '}
                from Stratum?
              </>
            ) : (
              <>Remove {targets.length} selected transfers from Stratum?</>
            )}
          </p>

          <label
            className="mt-4 flex cursor-pointer items-center gap-2.5 rounded-md p-2.5 text-[12.5px]"
            style={{
              backgroundColor: deleteData ? 'var(--red-soft)' : 'var(--bg-input)',
              border: `1px solid ${deleteData ? 'rgba(239, 68, 68, 0.3)' : 'var(--border-subtle)'}`,
              color: deleteData ? 'var(--red)' : 'var(--text-secondary)',
            }}
          >
            <input
              type="checkbox"
              checked={deleteData}
              onChange={(e) => setDeleteData(e.target.checked)}
              className="accent-[var(--red)]"
            />
            <span>Also delete downloaded files from disk</span>
          </label>

          <div className="mt-5 flex justify-end gap-2">
            <button
              type="button"
              onClick={onClose}
              className="h-8 rounded-md px-3 text-[12px] text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)]"
            >
              Cancel
            </button>
            <button
              type="button"
              onClick={handleConfirm}
              disabled={removing}
              className="h-8 rounded-md px-3.5 text-[12px] font-medium text-white disabled:opacity-50"
              style={{ backgroundColor: 'var(--red)' }}
            >
              {removing ? 'Removing...' : 'Remove'}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
