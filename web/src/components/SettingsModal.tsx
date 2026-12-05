import { Pause, Play, X } from 'lucide-react';
import { useEffect, useState } from 'react';
import { fetchSettings, startAllTorrents, stopAllTorrents, updateSettings } from '../api';
import { formatBytes, formatSpeed } from '../format';
import type { DaemonConfigSnapshot, SessionStats, SpeedLimits } from '../types';

interface SettingsModalProps {
  open: boolean;
  session: SessionStats | null;
  limits: SpeedLimits;
  onClose: () => void;
  onLimitsUpdated: (next: SpeedLimits) => void;
  onToast: (kind: 'success' | 'error' | 'info', text: string) => void;
}

export function SettingsModal({
  open,
  session,
  limits,
  onClose,
  onLimitsUpdated,
  onToast,
}: SettingsModalProps) {
  const [dlDraft, setDlDraft] = useState(String(limits.downloadKBps));
  const [ulDraft, setUlDraft] = useState(String(limits.uploadKBps));
  const [config, setConfig] = useState<DaemonConfigSnapshot | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!open) return;
    setDlDraft(String(limits.downloadKBps));
    setUlDraft(String(limits.uploadKBps));
    void fetchSettings()
      .then((res) => setConfig(res.config))
      .catch(() => {});
  }, [open, limits.downloadKBps, limits.uploadKBps]);

  useEffect(() => {
    if (!open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [open, onClose]);

  if (!open) return null;

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      const next = await updateSettings({
        downloadKBps: Math.max(0, Math.floor(Number(dlDraft) || 0)),
        uploadKBps: Math.max(0, Math.floor(Number(ulDraft) || 0)),
      });
      onLimitsUpdated(next.limits);
      onToast('success', 'Speed limits updated');
      onClose();
    } catch (err) {
      onToast('error', err instanceof Error ? err.message : 'Failed to save settings');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div
      className="fixed inset-0 z-40 flex items-center justify-center bg-black/60 p-4 backdrop-blur-[2px]"
      onClick={onClose}
    >
      <div
        className="max-h-[90vh] w-full max-w-xl overflow-y-auto rounded-lg"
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
          <div>
            <h2 className="text-[14px] font-semibold text-[var(--text-primary)]">
              Daemon Settings & Engine Telemetry
            </h2>
            <p className="text-[11px] text-[var(--text-muted)]">
              {session ? `Stratum v${session.version} · ${session.goOS}/${session.goArch}` : 'Stratum'}
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded p-1 text-[var(--text-muted)] hover:bg-[var(--bg-surface-hover)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="space-y-5 p-4">
          {/* Live bandwidth limits */}
          <form onSubmit={handleSave} className="space-y-3">
            <div className="flex items-center justify-between">
              <h3 className="text-[12px] font-medium text-[var(--text-primary)]">
                Global Bandwidth Limits
              </h3>
              <div className="flex gap-1.5">
                <button
                  type="button"
                  onClick={() =>
                    void startAllTorrents()
                      .then(() => onToast('info', 'Started all transfers'))
                      .catch((err) =>
                        onToast('error', err instanceof Error ? err.message : 'Failed'),
                      )
                  }
                  className="inline-flex items-center gap-1 rounded px-2 py-1 text-[11px] text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)]"
                  style={{ border: '1px solid var(--border-subtle)' }}
                >
                  <Play className="h-3 w-3" />
                  Start All
                </button>
                <button
                  type="button"
                  onClick={() =>
                    void stopAllTorrents()
                      .then(() => onToast('info', 'Stopped all transfers'))
                      .catch((err) =>
                        onToast('error', err instanceof Error ? err.message : 'Failed'),
                      )
                  }
                  className="inline-flex items-center gap-1 rounded px-2 py-1 text-[11px] text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)]"
                  style={{ border: '1px solid var(--border-subtle)' }}
                >
                  <Pause className="h-3 w-3" />
                  Stop All
                </button>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <label className="block">
                <span className="mb-1 block text-[11px] text-[var(--text-secondary)]">
                  Download Limit (KB/s, 0 = ∞)
                </span>
                <input
                  type="number"
                  min={0}
                  value={dlDraft}
                  onChange={(e) => setDlDraft(e.target.value)}
                  className="tabular-nums h-8 w-full rounded-md px-2.5 text-[12.5px] text-[var(--text-primary)] outline-none"
                  style={{
                    backgroundColor: 'var(--bg-input)',
                    border: '1px solid var(--border-subtle)',
                  }}
                />
              </label>
              <label className="block">
                <span className="mb-1 block text-[11px] text-[var(--text-secondary)]">
                  Upload Limit (KB/s, 0 = ∞)
                </span>
                <input
                  type="number"
                  min={0}
                  value={ulDraft}
                  onChange={(e) => setUlDraft(e.target.value)}
                  className="tabular-nums h-8 w-full rounded-md px-2.5 text-[12.5px] text-[var(--text-primary)] outline-none"
                  style={{
                    backgroundColor: 'var(--bg-input)',
                    border: '1px solid var(--border-subtle)',
                  }}
                />
              </label>
            </div>

            <div className="flex justify-end">
              <button
                type="submit"
                disabled={saving}
                className="h-8 rounded-md px-3.5 text-[12px] font-medium text-white disabled:opacity-50"
                style={{ backgroundColor: 'var(--accent)' }}
              >
                {saving ? 'Applying...' : 'Save Limits'}
              </button>
            </div>
          </form>

          {/* Engine Telemetry */}
          {session && (
            <div style={{ borderTop: '1px solid var(--border-subtle)', paddingTop: 16 }}>
              <h3 className="mb-2.5 text-[12px] font-medium text-[var(--text-primary)]">
                Engine Telemetry
              </h3>
              <div className="grid grid-cols-3 gap-2">
                <TelemetryBox
                  label="Read Cache Hit"
                  value={`${session.readCacheUtilization}%`}
                />
                <TelemetryBox
                  label="Read Cache Used"
                  value={`${formatBytes(session.readCacheSize)} (${session.readCacheObjects})`}
                />
                <TelemetryBox
                  label="Write Pool Used"
                  value={`${formatBytes(session.writeCacheSize)} (${session.writeCacheObjects})`}
                />
                <TelemetryBox
                  label="Disk Read Rate"
                  value={`${formatSpeed(session.speedRead)}`}
                />
                <TelemetryBox
                  label="Disk Write Rate"
                  value={`${formatSpeed(session.speedWrite)}`}
                />
                <TelemetryBox
                  label="Disk Queue"
                  value={`R:${session.readsActive}/${session.readsPending} · W:${session.writesActive}/${session.writesPending}`}
                />
              </div>
            </div>
          )}

          {/* Read-only configuration snapshot */}
          {config && (
            <div style={{ borderTop: '1px solid var(--border-subtle)', paddingTop: 16 }}>
              <h3 className="mb-2.5 text-[12px] font-medium text-[var(--text-primary)]">
                Session Configuration
              </h3>
              <div className="grid grid-cols-2 gap-2 text-[11.5px]">
                <ConfigItem label="Data Directory" value={config.dataDir} mono />
                <ConfigItem
                  label="Peer Port Range"
                  value={`${config.portBegin}–${config.portEnd}`}
                  mono
                />
                <ConfigItem
                  label="DHT / PEX"
                  value={`${config.dhtEnabled ? `DHT :${config.dhtPort}` : 'DHT off'} · ${
                    config.pexEnabled ? 'PEX on' : 'PEX off'
                  }`}
                />
                <ConfigItem
                  label="I/O Concurrency"
                  value={`${config.maxConcurrentWrites} writers · ${config.parallelReads}R/${config.parallelWrites}W`}
                />
                <ConfigItem
                  label="Cache Capacity"
                  value={`Read ${formatBytes(config.readCacheSize, 0)} · Write ${formatBytes(config.writeCacheSize, 0)}`}
                />
                <ConfigItem
                  label="Web / RPC Bind"
                  value={`${config.rpcHost}:${config.rpcPort}`}
                  mono
                />
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function TelemetryBox({ label, value }: { label: string; value: string }) {
  return (
    <div
      className="rounded-md px-2.5 py-2"
      style={{
        backgroundColor: 'var(--bg-input)',
        border: '1px solid var(--border-subtle)',
      }}
    >
      <div className="text-[10.5px] text-[var(--text-muted)]">{label}</div>
      <div className="tabular-nums mt-0.5 truncate text-[12px] font-medium text-[var(--text-primary)]">
        {value}
      </div>
    </div>
  );
}

function ConfigItem({
  label,
  value,
  mono,
}: {
  label: string;
  value: string;
  mono?: boolean;
}) {
  return (
    <div
      className="rounded-md px-2.5 py-1.5"
      style={{
        backgroundColor: 'var(--bg-input)',
        border: '1px solid var(--border-subtle)',
      }}
    >
      <div className="text-[10px] text-[var(--text-muted)]">{label}</div>
      <div
        className={`mt-0.5 truncate text-[11.5px] text-[var(--text-secondary)] ${
          mono ? 'font-mono-code' : ''
        }`}
        title={value}
      >
        {value}
      </div>
    </div>
  );
}
