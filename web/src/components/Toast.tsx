import { X } from 'lucide-react';
import type { ToastMessage } from '../types';

export function ToastContainer({
  toasts,
  onDismiss,
}: {
  toasts: ToastMessage[];
  onDismiss: (id: number) => void;
}) {
  if (toasts.length === 0) return null;

  return (
    <div className="pointer-events-none fixed right-4 bottom-4 z-50 flex flex-col gap-2">
      {toasts.map((t) => {
        const dotColor =
          t.kind === 'error'
            ? 'var(--red)'
            : t.kind === 'success'
              ? 'var(--emerald)'
              : 'var(--accent)';
        return (
          <div
            key={t.id}
            className="pointer-events-auto flex items-center gap-2.5 rounded-md px-3 py-2 text-[12.5px] text-[var(--text-primary)]"
            style={{
              backgroundColor: 'var(--bg-surface)',
              border: '1px solid var(--border-strong)',
              boxShadow: 'var(--shadow-modal)',
            }}
          >
            <span
              className="h-1.5 w-1.5 shrink-0 rounded-full"
              style={{ backgroundColor: dotColor }}
            />
            <span>{t.text}</span>
            <button
              type="button"
              onClick={() => onDismiss(t.id)}
              className="ml-1 text-[var(--text-muted)] hover:text-[var(--text-primary)]"
            >
              <X className="h-3 w-3" />
            </button>
          </div>
        );
      })}
    </div>
  );
}
