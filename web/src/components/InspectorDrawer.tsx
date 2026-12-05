import {
  Check,
  Copy,
  FileText,
  Globe,
  HardDrive,
  Lock,
  Magnet,
  Pause,
  Play,
  Plus,
  Radio,
  RefreshCw,
  Trash2,
  Users,
  X,
} from 'lucide-react';
import { useCallback, useEffect, useState } from 'react';
import {
  addPeer,
  addTracker,
  announceTorrent,
  fetchTorrentDetail,
  fetchTorrentFiles,
  fetchTorrentMagnet,
  fetchTorrentPeers,
  fetchTorrentTrackers,
  fetchTorrentWebseeds,
} from '../api';
import {
  formatBytes,
  formatDuration,
  formatEta,
  formatRatio,
  formatRelativeTime,
  formatSpeed,
} from '../format';
import type {
  TorrentDetail,
  TorrentFileItem,
  TorrentPeerItem,
  TorrentSummary,
  TorrentTrackerItem,
  TorrentWebseedItem,
} from '../types';
import { StatusBadge } from './StatusBadge';

interface InspectorDrawerProps {
  torrent: TorrentSummary;
  onClose: () => void;
  onStart: (id: string) => void;
  onStop: (id: string) => void;
  onVerify: (id: string) => void;
  onRemove: (torrent: TorrentSummary) => void;
  onToast: (kind: 'success' | 'error' | 'info', text: string) => void;
}

type InspectorTab = 'overview' | 'files' | 'peers' | 'trackers';

export function InspectorDrawer({
  torrent,
  onClose,
  onStart,
  onStop,
  onVerify,
  onRemove,
  onToast,
}: InspectorDrawerProps) {
  const [tab, setTab] = useState<InspectorTab>('overview');
  const [detail, setDetail] = useState<TorrentDetail | null>(null);
  const [files, setFiles] = useState<TorrentFileItem[]>([]);
  const [filesStatsAvailable, setFilesStatsAvailable] = useState(false);
  const [peers, setPeers] = useState<TorrentPeerItem[]>([]);
  const [trackers, setTrackers] = useState<TorrentTrackerItem[]>([]);
  const [webseeds, setWebseeds] = useState<TorrentWebseedItem[]>([]);
  const [copiedHash, setCopiedHash] = useState(false);
  const [peerInput, setPeerInput] = useState('');
  const [trackerInput, setTrackerInput] = useState('');

  const loadTabData = useCallback(async () => {
    try {
      const d = await fetchTorrentDetail(torrent.id);
      setDetail(d);
      if (tab === 'files') {
        const fRes = await fetchTorrentFiles(torrent.id);
        setFiles(fRes.files);
        setFilesStatsAvailable(fRes.statsAvailable);
      } else if (tab === 'peers') {
        const pRes = await fetchTorrentPeers(torrent.id);
        setPeers(pRes.peers);
      } else if (tab === 'trackers') {
        const [tRes, wRes] = await Promise.all([
          fetchTorrentTrackers(torrent.id),
          fetchTorrentWebseeds(torrent.id),
        ]);
        setTrackers(tRes.trackers);
        setWebseeds(wRes.webseeds);
      }
    } catch {
      // torrent may have been deleted
    }
  }, [torrent.id, tab]);

  useEffect(() => {
    void loadTabData();
    const timer = window.setInterval(() => {
      void loadTabData();
    }, 2000);
    return () => window.clearInterval(timer);
  }, [loadTabData]);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [onClose]);

  const isStopped = torrent.status === 'Stopped' || torrent.status === 'Stopping';

  const handleCopyHash = async () => {
    try {
      await navigator.clipboard.writeText(torrent.infoHash);
      setCopiedHash(true);
      window.setTimeout(() => setCopiedHash(false), 1500);
    } catch {
      onToast('error', 'Clipboard write failed');
    }
  };

  const handleCopyMagnet = async () => {
    try {
      const { magnet } = await fetchTorrentMagnet(torrent.id);
      await navigator.clipboard.writeText(magnet);
      onToast('success', 'Magnet link copied to clipboard');
    } catch (e) {
      onToast('error', e instanceof Error ? e.message : 'Failed to get magnet link');
    }
  };

  const handleAnnounce = async () => {
    try {
      await announceTorrent(torrent.id);
      onToast('info', 'Announced to trackers and DHT');
    } catch (e) {
      onToast('error', e instanceof Error ? e.message : 'Announce failed');
    }
  };

  const handleAddPeer = async (e: React.FormEvent) => {
    e.preventDefault();
    const addr = peerInput.trim();
    if (!addr) return;
    try {
      await addPeer(torrent.id, addr);
      setPeerInput('');
      onToast('success', `Added peer ${addr}`);
      void loadTabData();
    } catch (err) {
      onToast('error', err instanceof Error ? err.message : 'Invalid peer address');
    }
  };

  const handleAddTracker = async (e: React.FormEvent) => {
    e.preventDefault();
    const url = trackerInput.trim();
    if (!url) return;
    try {
      await addTracker(torrent.id, url);
      setTrackerInput('');
      onToast('success', 'Tracker added');
      void loadTabData();
    } catch (err) {
      onToast('error', err instanceof Error ? err.message : 'Invalid tracker URL');
    }
  };

  const pieceMap = detail?.pieceMap ?? [];

  return (
    <aside
      className="fixed inset-y-0 right-0 z-30 flex w-full max-w-[440px] flex-col"
      style={{
        backgroundColor: 'var(--bg-sidebar)',
        borderLeft: '1px solid var(--border-strong)',
        boxShadow: 'var(--shadow-modal)',
      }}
      aria-label="Torrent inspector"
    >
      {/* Header */}
      <div
        className="flex items-start justify-between gap-3 px-4 py-3.5"
        style={{ borderBottom: '1px solid var(--border-subtle)' }}
      >
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <h2 className="truncate text-[14px] font-semibold text-[var(--text-primary)]">
              {torrent.name || torrent.infoHash}
            </h2>
          </div>
          <div className="mt-1 flex items-center gap-2">
            <StatusBadge status={torrent.status} hasError={Boolean(torrent.error)} />
            <button
              type="button"
              onClick={handleCopyHash}
              className="font-mono-code inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[11px] text-[var(--text-muted)] transition-colors hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
              title="Copy InfoHash"
            >
              <span>{torrent.infoHash.slice(0, 12)}…{torrent.infoHash.slice(-6)}</span>
              {copiedHash ? (
                <Check className="h-3 w-3" style={{ color: 'var(--emerald)' }} />
              ) : (
                <Copy className="h-3 w-3" />
              )}
            </button>
          </div>
        </div>
        <button
          type="button"
          onClick={onClose}
          className="rounded p-1 text-[var(--text-muted)] hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
          aria-label="Close inspector"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      {/* Action bar */}
      <div
        className="flex items-center gap-1.5 px-4 py-2"
        style={{ borderBottom: '1px solid var(--border-subtle)' }}
      >
        {isStopped ? (
          <button
            type="button"
            onClick={() => onStart(torrent.id)}
            className="inline-flex items-center gap-1.5 rounded px-2.5 py-1 text-[12px] font-medium text-white"
            style={{ backgroundColor: 'var(--accent)' }}
          >
            <Play className="h-3 w-3" />
            Start
          </button>
        ) : (
          <button
            type="button"
            onClick={() => onStop(torrent.id)}
            className="inline-flex items-center gap-1.5 rounded px-2.5 py-1 text-[12px] font-medium text-[var(--text-primary)] hover:bg-[var(--bg-surface-hover)]"
            style={{ border: '1px solid var(--border-subtle)' }}
          >
            <Pause className="h-3 w-3" />
            Stop
          </button>
        )}
        <button
          type="button"
          onClick={() => onVerify(torrent.id)}
          className="inline-flex items-center gap-1.5 rounded px-2.5 py-1 text-[12px] text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
          style={{ border: '1px solid var(--border-subtle)' }}
        >
          <RefreshCw className="h-3 w-3" />
          Verify
        </button>
        <button
          type="button"
          onClick={handleAnnounce}
          className="inline-flex items-center gap-1.5 rounded px-2.5 py-1 text-[12px] text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
          style={{ border: '1px solid var(--border-subtle)' }}
        >
          <Radio className="h-3 w-3" />
          Announce
        </button>
        {!torrent.private && (
          <button
            type="button"
            onClick={handleCopyMagnet}
            className="inline-flex items-center gap-1.5 rounded px-2 py-1 text-[12px] text-[var(--text-secondary)] hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
            style={{ border: '1px solid var(--border-subtle)' }}
            title="Copy Magnet Link"
          >
            <Magnet className="h-3 w-3" />
          </button>
        )}
        <div className="flex-1" />
        <button
          type="button"
          onClick={() => onRemove(torrent)}
          className="inline-flex items-center gap-1 rounded px-2 py-1 text-[12px] hover:bg-[var(--red-soft)]"
          style={{ color: 'var(--red)' }}
          title="Remove torrent"
        >
          <Trash2 className="h-3.5 w-3.5" />
        </button>
      </div>

      {/* Piece Map Strip */}
      <div
        className="px-4 py-2.5"
        style={{ borderBottom: '1px solid var(--border-subtle)' }}
      >
        <div className="mb-1.5 flex items-center justify-between text-[11px]">
          <span className="text-[var(--text-secondary)]">Piece Availability & Progress</span>
          <span className="tabular-nums text-[var(--text-muted)]">
            {torrent.piecesHave} / {torrent.piecesTotal} pieces
          </span>
        </div>
        {pieceMap.length > 0 ? (
          <div
            className="flex h-2.5 w-full gap-px overflow-hidden rounded-sm p-px"
            style={{ backgroundColor: 'var(--bg-input)', border: '1px solid var(--border-subtle)' }}
          >
            {pieceMap.map((val, i) => {
              const alpha = val === 0 ? 0 : Math.max(0.18, val / 255);
              const color = torrent.progress >= 1 ? 'var(--emerald)' : 'var(--accent)';
              return (
                <div
                  key={i}
                  className="h-full flex-1 rounded-[1px]"
                  style={{
                    backgroundColor: val > 0 ? color : 'transparent',
                    opacity: val > 0 ? alpha : 1,
                  }}
                />
              );
            })}
          </div>
        ) : (
          <div className="text-[11px] text-[var(--text-muted)]">
            {torrent.status === 'Stopped'
              ? 'Piece map unavailable while stopped'
              : 'Waiting for metadata or bitfield...'}
          </div>
        )}
      </div>

      {/* Tabs */}
      <div
        className="flex gap-1 px-4 pt-2"
        style={{ borderBottom: '1px solid var(--border-subtle)' }}
      >
        {(
          [
            { key: 'overview', label: 'Overview', icon: HardDrive },
            { key: 'files', label: `Files (${torrent.fileCount})`, icon: FileText },
            { key: 'peers', label: `Peers (${torrent.peersTotal})`, icon: Users },
            { key: 'trackers', label: 'Trackers', icon: Globe },
          ] as const
        ).map(({ key, label, icon: Icon }) => {
          const active = tab === key;
          return (
            <button
              key={key}
              type="button"
              onClick={() => setTab(key)}
              className="inline-flex items-center gap-1.5 border-b-2 px-2.5 py-2 text-[12px] transition-colors"
              style={{
                borderColor: active ? 'var(--accent)' : 'transparent',
                color: active ? 'var(--text-primary)' : 'var(--text-secondary)',
                fontWeight: active ? 500 : 400,
              }}
            >
              <Icon className="h-3.5 w-3.5" />
              {label}
            </button>
          );
        })}
      </div>

      {/* Tab Body */}
      <div className="flex-1 overflow-y-auto p-4">
        {tab === 'overview' && (
          <div className="space-y-4">
            {torrent.error && (
              <div
                className="rounded-md p-2.5 text-[12px]"
                style={{
                  backgroundColor: 'var(--red-soft)',
                  border: '1px solid rgba(239, 68, 68, 0.25)',
                  color: 'var(--red)',
                }}
              >
                {torrent.error}
              </div>
            )}

            <div className="grid grid-cols-2 gap-2.5">
              <StatCell label="Download Speed" value={formatSpeed(torrent.speedDownload)} />
              <StatCell label="Upload Speed" value={formatSpeed(torrent.speedUpload)} />
              <StatCell
                label="Completed"
                value={`${formatBytes(torrent.bytesCompleted)} / ${
                  torrent.bytesTotal > 0 ? formatBytes(torrent.bytesTotal) : '—'
                }`}
              />
              <StatCell label="ETA" value={formatEta(torrent.eta)} />
              <StatCell label="Downloaded" value={formatBytes(torrent.bytesDownloaded)} />
              <StatCell label="Uploaded" value={formatBytes(torrent.bytesUploaded)} />
              <StatCell label="Share Ratio" value={formatRatio(torrent.ratio)} />
              <StatCell label="Wasted" value={formatBytes(torrent.bytesWasted)} />
              <StatCell
                label="Piece Size"
                value={torrent.pieceLength > 0 ? formatBytes(torrent.pieceLength, 0) : '—'}
              />
              <StatCell label="Seeded For" value={formatDuration(torrent.seededFor)} />
              <StatCell
                label="Peer Connections"
                value={`${torrent.peersTotal} (${torrent.peersIncoming} in / ${torrent.peersOutgoing} out)`}
              />
              <StatCell
                label="Known Addresses"
                value={
                  detail
                    ? `${detail.addresses.total} (T:${detail.addresses.tracker} D:${detail.addresses.dht} P:${detail.addresses.pex})`
                    : '—'
                }
              />
              <StatCell
                label="Active Piece Downloads"
                value={
                  detail
                    ? `${detail.downloads.running} running / ${detail.downloads.snubbed} snubbed`
                    : '—'
                }
              />
              <StatCell label="Swarm Availability" value={`${torrent.piecesAvailable} / ${torrent.piecesTotal}`} />
            </div>

            {detail?.dir && (
              <div
                className="rounded-md p-2.5"
                style={{
                  backgroundColor: 'var(--bg-surface)',
                  border: '1px solid var(--border-subtle)',
                }}
              >
                <div className="text-[10.5px] font-medium text-[var(--text-muted)] uppercase">
                  Storage Directory
                </div>
                <div className="font-mono-code mt-1 break-all text-[11.5px] text-[var(--text-secondary)]">
                  {detail.dir}
                </div>
              </div>
            )}
          </div>
        )}

        {tab === 'files' && (
          <div className="space-y-2">
            {!filesStatsAvailable && files.length > 0 && (
              <div className="mb-2 text-[11px] text-[var(--text-muted)]">
                Start torrent to inspect per-file completion progress.
              </div>
            )}
            {files.length === 0 ? (
              <div className="py-8 text-center text-[12px] text-[var(--text-muted)]">
                No file metadata available yet.
              </div>
            ) : (
              files.map((f) => {
                const pct = f.length > 0 ? Math.min(100, (f.bytesCompleted / f.length) * 100) : 0;
                return (
                  <div
                    key={f.path}
                    className="rounded-md p-2.5"
                    style={{
                      backgroundColor: 'var(--bg-surface)',
                      border: '1px solid var(--border-subtle)',
                    }}
                  >
                    <div className="flex items-start justify-between gap-2">
                      <span className="break-all text-[12px] text-[var(--text-primary)]">
                        {f.path}
                      </span>
                      <span className="tabular-nums shrink-0 text-[11px] text-[var(--text-secondary)]">
                        {formatBytes(f.length)}
                      </span>
                    </div>
                    {filesStatsAvailable && (
                      <div className="mt-1.5 flex items-center gap-2">
                        <div
                          className="h-1 flex-1 overflow-hidden rounded-full"
                          style={{ backgroundColor: 'var(--border-strong)' }}
                        >
                          <div
                            className="h-full rounded-full"
                            style={{
                              width: `${pct.toFixed(1)}%`,
                              backgroundColor: pct >= 100 ? 'var(--emerald)' : 'var(--accent)',
                            }}
                          />
                        </div>
                        <span className="tabular-nums text-[10.5px] text-[var(--text-muted)]">
                          {pct.toFixed(0)}%
                        </span>
                      </div>
                    )}
                  </div>
                );
              })
            )}
          </div>
        )}

        {tab === 'peers' && (
          <div className="space-y-3">
            <form onSubmit={handleAddPeer} className="flex gap-1.5">
              <input
                type="text"
                value={peerInput}
                onChange={(e) => setPeerInput(e.target.value)}
                placeholder="Add peer (ip:port)"
                className="font-mono-code h-7 flex-1 rounded px-2 text-[11.5px] text-[var(--text-primary)] placeholder-[var(--text-muted)] outline-none"
                style={{
                  backgroundColor: 'var(--bg-input)',
                  border: '1px solid var(--border-subtle)',
                }}
              />
              <button
                type="submit"
                disabled={!peerInput.trim()}
                className="inline-flex h-7 items-center gap-1 rounded px-2.5 text-[11.5px] font-medium text-white disabled:opacity-40"
                style={{ backgroundColor: 'var(--accent)' }}
              >
                <Plus className="h-3 w-3" />
                Add
              </button>
            </form>

            {peers.length === 0 ? (
              <div className="py-8 text-center text-[12px] text-[var(--text-muted)]">
                No peers connected.
              </div>
            ) : (
              <div className="space-y-1.5">
                {peers.map((p) => (
                  <div
                    key={p.id + p.addr}
                    className="rounded-md p-2.5"
                    style={{
                      backgroundColor: 'var(--bg-surface)',
                      border: '1px solid var(--border-subtle)',
                    }}
                  >
                    <div className="flex items-center justify-between gap-2">
                      <div className="flex min-w-0 items-center gap-1.5">
                        {p.encryptedStream && (
                          <span title="Encrypted stream">
                            <Lock
                              className="h-3 w-3 shrink-0"
                              style={{ color: 'var(--emerald)' }}
                            />
                          </span>
                        )}
                        <span className="font-mono-code truncate text-[11.5px] text-[var(--text-primary)]">
                          {p.addr}
                        </span>
                      </div>
                      <span
                        className="rounded px-1.5 py-0.5 text-[10px] text-[var(--text-muted)]"
                        style={{ border: '1px solid var(--border-subtle)' }}
                      >
                        {p.source}
                      </span>
                    </div>
                    <div className="mt-1 flex items-center justify-between text-[11px] text-[var(--text-secondary)]">
                      <span className="truncate">{p.client || 'Unknown client'}</span>
                      <span className="tabular-nums shrink-0">
                        ↓ {formatSpeed(p.downloadSpeed)} · ↑ {formatSpeed(p.uploadSpeed)}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {tab === 'trackers' && (
          <div className="space-y-3">
            <form onSubmit={handleAddTracker} className="flex gap-1.5">
              <input
                type="text"
                value={trackerInput}
                onChange={(e) => setTrackerInput(e.target.value)}
                placeholder="Add tracker URL (udp:// or http://)"
                className="font-mono-code h-7 flex-1 rounded px-2 text-[11.5px] text-[var(--text-primary)] placeholder-[var(--text-muted)] outline-none"
                style={{
                  backgroundColor: 'var(--bg-input)',
                  border: '1px solid var(--border-subtle)',
                }}
              />
              <button
                type="submit"
                disabled={!trackerInput.trim()}
                className="inline-flex h-7 items-center gap-1 rounded px-2.5 text-[11.5px] font-medium text-white disabled:opacity-40"
                style={{ backgroundColor: 'var(--accent)' }}
              >
                <Plus className="h-3 w-3" />
                Add
              </button>
            </form>

            {trackers.length === 0 ? (
              <div className="py-6 text-center text-[12px] text-[var(--text-muted)]">
                No trackers configured (using DHT/PEX).
              </div>
            ) : (
              <div className="space-y-1.5">
                {trackers.map((tr) => (
                  <div
                    key={tr.url}
                    className="rounded-md p-2.5"
                    style={{
                      backgroundColor: 'var(--bg-surface)',
                      border: '1px solid var(--border-subtle)',
                    }}
                  >
                    <div className="flex items-start justify-between gap-2">
                      <span className="font-mono-code break-all text-[11px] text-[var(--text-primary)]">
                        {tr.url}
                      </span>
                      <span
                        className="shrink-0 rounded px-1.5 py-0.5 text-[10px]"
                        style={{
                          color:
                            tr.status === 'Working'
                              ? 'var(--emerald)'
                              : tr.status === 'Not working'
                                ? 'var(--red)'
                                : 'var(--text-secondary)',
                          border: '1px solid var(--border-subtle)',
                        }}
                      >
                        {tr.status}
                      </span>
                    </div>
                    <div className="mt-1 flex items-center justify-between text-[11px] text-[var(--text-muted)] tabular-nums">
                      <span>
                        {tr.seeders} seeders · {tr.leechers} leechers
                      </span>
                      <span>
                        {tr.nextAnnounce > 0
                          ? `Next ${formatRelativeTime(tr.nextAnnounce)}`
                          : '—'}
                      </span>
                    </div>
                    {tr.error && (
                      <div className="mt-1 text-[11px]" style={{ color: 'var(--red)' }}>
                        {tr.error}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            )}

            {webseeds.length > 0 && (
              <div className="pt-2">
                <div className="mb-1.5 text-[11px] font-medium text-[var(--text-secondary)]">
                  WebSeeds ({webseeds.length})
                </div>
                <div className="space-y-1.5">
                  {webseeds.map((ws) => (
                    <div
                      key={ws.url}
                      className="rounded-md p-2"
                      style={{
                        backgroundColor: 'var(--bg-surface)',
                        border: '1px solid var(--border-subtle)',
                      }}
                    >
                      <div className="flex items-center justify-between gap-2 text-[11px]">
                        <span className="font-mono-code truncate text-[var(--text-primary)]">
                          {ws.url}
                        </span>
                        <span className="tabular-nums text-[var(--text-secondary)]">
                          {formatSpeed(ws.downloadSpeed)}
                        </span>
                      </div>
                      {ws.error && (
                        <div className="mt-0.5 text-[11px]" style={{ color: 'var(--red)' }}>
                          {ws.error}
                        </div>
                      )}
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
        )}
      </div>
    </aside>
  );
}

function StatCell({ label, value }: { label: string; value: string }) {
  return (
    <div
      className="rounded-md px-2.5 py-2"
      style={{
        backgroundColor: 'var(--bg-surface)',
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
