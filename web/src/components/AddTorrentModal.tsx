import { FileUp, Link2, X } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { addTorrentFile, addTorrentURI } from '../api';

interface AddTorrentModalProps {
  open: boolean;
  initialFile: File | null;
  onClose: () => void;
  onAdded: (name: string) => void;
  onError: (msg: string) => void;
}

export function AddTorrentModal({
  open,
  initialFile,
  onClose,
  onAdded,
  onError,
}: AddTorrentModalProps) {
  const [mode, setMode] = useState<'uri' | 'file'>('uri');
  const [uriText, setUriText] = useState('');
  const [file, setFile] = useState<File | null>(null);
  const [startImmediately, setStartImmediately] = useState(true);
  const [sequential, setSequential] = useState(false);
  const [stopAfterDownload, setStopAfterDownload] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (initialFile) {
      setFile(initialFile);
      setMode('file');
    }
  }, [initialFile]);

  useEffect(() => {
    if (!open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [open, onClose]);

  if (!open) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      if (mode === 'uri') {
        const lines = uriText
          .split('\n')
          .map((l) => l.trim())
          .filter(Boolean);
        if (lines.length === 0) {
          onError('Enter at least one magnet link or torrent URL');
          return;
        }
        let lastName = '';
        for (const uri of lines) {
          const res = await addTorrentURI({
            uri,
            stopped: !startImmediately,
            sequential,
            stopAfterDownload,
          });
          lastName = res.torrent.name || res.torrent.infoHash;
        }
        setUriText('');
        onAdded(lines.length > 1 ? `${lines.length} torrents` : lastName);
        onClose();
      } else {
        if (!file) {
          onError('Select a .torrent file to upload');
          return;
        }
        const res = await addTorrentFile({
          file,
          stopped: !startImmediately,
          sequential,
          stopAfterDownload,
        });
        setFile(null);
        onAdded(res.torrent.name || res.torrent.infoHash);
        onClose();
      }
    } catch (err) {
      onError(err instanceof Error ? err.message : 'Failed to add torrent');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-40 flex items-center justify-center bg-black/60 p-4 backdrop-blur-[2px]"
      onClick={onClose}
    >
      <div
        className="w-full max-w-lg rounded-lg"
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
          <h2 className="text-[14px] font-semibold text-[var(--text-primary)]">
            Add Torrent
          </h2>
          <button
            type="button"
            onClick={onClose}
            className="rounded p-1 text-[var(--text-muted)] hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-4">
          {/* Mode Tabs */}
          <div
            className="mb-3 grid grid-cols-2 rounded-md p-0.5"
            style={{
              backgroundColor: 'var(--bg-input)',
              border: '1px solid var(--border-subtle)',
            }}
          >
            <button
              type="button"
              onClick={() => setMode('uri')}
              className="flex items-center justify-center gap-1.5 rounded py-1.5 text-[12px] font-medium transition-colors"
              style={{
                backgroundColor: mode === 'uri' ? 'var(--bg-surface-active)' : 'transparent',
                color: mode === 'uri' ? 'var(--text-primary)' : 'var(--text-secondary)',
              }}
            >
              <Link2 className="h-3.5 w-3.5" />
              Magnet / URL
            </button>
            <button
              type="button"
              onClick={() => setMode('file')}
              className="flex items-center justify-center gap-1.5 rounded py-1.5 text-[12px] font-medium transition-colors"
              style={{
                backgroundColor: mode === 'file' ? 'var(--bg-surface-active)' : 'transparent',
                color: mode === 'file' ? 'var(--text-primary)' : 'var(--text-secondary)',
              }}
            >
              <FileUp className="h-3.5 w-3.5" />
              .torrent File
            </button>
          </div>

          {mode === 'uri' ? (
            <textarea
              rows={4}
              autoFocus
              value={uriText}
              onChange={(e) => setUriText(e.target.value)}
              placeholder="magnet:?xt=urn:btih:...&#10;https://example.com/archive.torrent"
              className="font-mono-code w-full resize-none rounded-md p-2.5 text-[12px] text-[var(--text-primary)] placeholder-[var(--text-muted)] outline-none"
              style={{
                backgroundColor: 'var(--bg-input)',
                border: '1px solid var(--border-subtle)',
              }}
            />
          ) : (
            <div
              onClick={() => fileInputRef.current?.click()}
              onDragOver={(e) => e.preventDefault()}
              onDrop={(e) => {
                e.preventDefault();
                const dropped = e.dataTransfer.files[0];
                if (dropped) setFile(dropped);
              }}
              className="flex cursor-pointer flex-col items-center justify-center rounded-md py-8 text-center transition-colors hover:bg-[var(--bg-surface-hover)]"
              style={{
                backgroundColor: 'var(--bg-input)',
                border: '1px dashed var(--border-strong)',
              }}
            >
              <FileUp className="mb-2 h-6 w-6 text-[var(--text-muted)]" />
              {file ? (
                <div className="px-4">
                  <div className="text-[12.5px] font-medium text-[var(--text-primary)]">
                    {file.name}
                  </div>
                  <div className="text-[11px] text-[var(--text-muted)]">
                    {(file.size / 1024).toFixed(1)} KiB · Click to replace
                  </div>
                </div>
              ) : (
                <div>
                  <div className="text-[12.5px] text-[var(--text-secondary)]">
                    Click to select or drag a <span className="font-mono-code">.torrent</span> file
                  </div>
                </div>
              )}
              <input
                ref={fileInputRef}
                type="file"
                accept=".torrent,application/x-bittorrent"
                className="hidden"
                onChange={(e) => setFile(e.target.files?.[0] ?? null)}
              />
            </div>
          )}

          {/* Options */}
          <div className="mt-3.5 space-y-2 text-[12.5px] text-[var(--text-secondary)]">
            <label className="flex cursor-pointer items-center gap-2">
              <input
                type="checkbox"
                checked={startImmediately}
                onChange={(e) => setStartImmediately(e.target.checked)}
                className="accent-[var(--accent)]"
              />
              <span>Start transfer immediately</span>
            </label>
            <label className="flex cursor-pointer items-center gap-2">
              <input
                type="checkbox"
                checked={sequential}
                onChange={(e) => setSequential(e.target.checked)}
                className="accent-[var(--accent)]"
              />
              <span>Sequential download (prioritize file head/tail edges)</span>
            </label>
            <label className="flex cursor-pointer items-center gap-2">
              <input
                type="checkbox"
                checked={stopAfterDownload}
                onChange={(e) => setStopAfterDownload(e.target.checked)}
                className="accent-[var(--accent)]"
              />
              <span>Stop automatically after download completes</span>
            </label>
          </div>

          <div className="mt-5 flex items-center justify-end gap-2">
            <button
              type="button"
              onClick={onClose}
              className="h-8 rounded-md px-3 text-[12px] text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)]"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={submitting}
              className="h-8 rounded-md px-3.5 text-[12px] font-medium text-white disabled:opacity-50"
              style={{ backgroundColor: 'var(--accent)' }}
            >
              {submitting ? 'Adding...' : 'Add Transfer'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
