import {
  Activity,
  AlertCircle,
  ArrowDown,
  ArrowUp,
  CheckCircle2,
  Download,
  Layers,
  Moon,
  PauseCircle,
  Settings,
  Sun,
  Upload,
} from 'lucide-react';
import type { StreamStatus } from '../api';
import { formatDuration, formatSpeed } from '../format';
import type { FilterKey, SessionStats, ThroughputSample } from '../types';

interface SidebarProps {
  filter: FilterKey;
  onFilterChange: (next: FilterKey) => void;
  counts: Record<FilterKey, number>;
  session: SessionStats | null;
  history: ThroughputSample[];
  streamStatus: StreamStatus;
  theme: 'dark' | 'light';
  onToggleTheme: () => void;
  onOpenSettings: () => void;
}

const NAV_ITEMS: { key: FilterKey; label: string; icon: typeof Layers }[] = [
  { key: 'all', label: 'All Transfers', icon: Layers },
  { key: 'active', label: 'Active', icon: Activity },
  { key: 'downloading', label: 'Downloading', icon: Download },
  { key: 'seeding', label: 'Seeding', icon: Upload },
  { key: 'completed', label: 'Completed', icon: CheckCircle2 },
  { key: 'stopped', label: 'Stopped', icon: PauseCircle },
  { key: 'error', label: 'Errors', icon: AlertCircle },
];

function ThroughputSparkline({ history }: { history: ThroughputSample[] }) {
  const width = 200;
  const height = 64;
  const samples = history.length >= 2 ? history : [{ ts: 0, down: 0, up: 0 }, { ts: 1, down: 0, up: 0 }];

  let maxVal = 1024;
  for (const s of samples) {
    if (s.down > maxVal) maxVal = s.down;
    if (s.up > maxVal) maxVal = s.up;
  }

  const buildPath = (pick: (s: ThroughputSample) => number) => {
    const pts = samples.map((s, idx) => {
      const x = (idx / Math.max(samples.length - 1, 1)) * width;
      const y = height - 4 - (pick(s) / maxVal) * (height - 10);
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    });
    return {
      line: `M ${pts.join(' L ')}`,
      area: `M 0,${height} L ${pts.join(' L ')} L ${width},${height} Z`,
    };
  };

  const dl = buildPath((s) => s.down);
  const ul = buildPath((s) => s.up);

  return (
    <div className="relative">
      <svg
        viewBox={`0 0 ${width} ${height}`}
        className="h-16 w-full overflow-visible"
        preserveAspectRatio="none"
        aria-label="Live aggregate throughput"
      >
        <defs>
          <linearGradient id="dlGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--accent)" stopOpacity="0.22" />
            <stop offset="100%" stopColor="var(--accent)" stopOpacity="0" />
          </linearGradient>
          <linearGradient id="ulGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--violet)" stopOpacity="0.18" />
            <stop offset="100%" stopColor="var(--violet)" stopOpacity="0" />
          </linearGradient>
        </defs>
        <line
          x1="0"
          y1={height / 2}
          x2={width}
          y2={height / 2}
          stroke="var(--border-subtle)"
          strokeDasharray="2 3"
          strokeWidth="1"
        />
        <path d={ul.area} fill="url(#ulGrad)" />
        <path d={dl.area} fill="url(#dlGrad)" />
        <path d={ul.line} fill="none" stroke="var(--violet)" strokeWidth="1.25" strokeLinejoin="round" />
        <path d={dl.line} fill="none" stroke="var(--accent)" strokeWidth="1.5" strokeLinejoin="round" />
      </svg>
      <div className="mt-1 flex items-center justify-between text-[10px] text-[var(--text-muted)] tabular-nums">
        <span>2m window</span>
        <span>Peak {formatSpeed(maxVal)}</span>
      </div>
    </div>
  );
}

export function Sidebar({
  filter,
  onFilterChange,
  counts,
  session,
  history,
  streamStatus,
  theme,
  onToggleTheme,
  onOpenSettings,
}: SidebarProps) {
  const statusDot =
    streamStatus === 'connected'
      ? 'var(--emerald)'
      : streamStatus === 'reconnecting'
        ? 'var(--amber)'
        : 'var(--text-muted)';

  return (
    <aside
      className="flex h-full w-[240px] shrink-0 flex-col select-none"
      style={{
        backgroundColor: 'var(--bg-sidebar)',
        borderRight: '1px solid var(--border-subtle)',
      }}
    >
      {/* Brand header */}
      <div
        className="flex h-12 items-center justify-between px-4"
        style={{ borderBottom: '1px solid var(--border-subtle)' }}
      >
        <div className="flex items-center gap-2.5">
          <svg width="18" height="18" viewBox="0 0 18 18" fill="none" aria-hidden="true">
            <rect x="2" y="3" width="14" height="2" rx="1" fill="var(--text-primary)" />
            <rect x="2" y="8" width="10" height="2" rx="1" fill="var(--accent)" />
            <rect x="2" y="13" width="14" height="2" rx="1" fill="var(--text-secondary)" />
          </svg>
          <span className="text-[14px] font-semibold tracking-tight text-[var(--text-primary)]">
            Stratum
          </span>
        </div>
        <div
          className="flex items-center gap-1.5 text-[11px] text-[var(--text-muted)]"
          title={`Daemon stream: ${streamStatus}`}
        >
          <span className="h-1.5 w-1.5 rounded-full" style={{ backgroundColor: statusDot }} />
          <span className="capitalize">
            {streamStatus === 'connected' ? 'Live' : streamStatus}
          </span>
        </div>
      </div>

      {/* Filter navigation */}
      <nav className="flex-1 space-y-0.5 overflow-y-auto px-2.5 py-3">
        <div className="px-2 pb-1.5 text-[10px] font-medium tracking-wider text-[var(--text-muted)] uppercase">
          Transfers
        </div>
        {NAV_ITEMS.map(({ key, label, icon: Icon }) => {
          const active = filter === key;
          const count = counts[key] ?? 0;
          return (
            <button
              key={key}
              type="button"
              onClick={() => onFilterChange(key)}
              className="flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-left text-[13px] transition-colors"
              style={{
                backgroundColor: active ? 'var(--bg-surface-active)' : 'transparent',
                color: active ? 'var(--text-primary)' : 'var(--text-secondary)',
                fontWeight: active ? 500 : 400,
              }}
            >
              <span className="flex items-center gap-2.5">
                <Icon
                  className="h-3.5 w-3.5 shrink-0"
                  style={{
                    color:
                      key === 'error' && count > 0
                        ? 'var(--red)'
                        : active
                          ? 'var(--accent)'
                          : 'var(--text-muted)',
                  }}
                />
                {label}
              </span>
              <span
                className="tabular-nums text-[11px]"
                style={{
                  color:
                    key === 'error' && count > 0
                      ? 'var(--red)'
                      : active
                        ? 'var(--text-primary)'
                        : 'var(--text-muted)',
                }}
              >
                {count}
              </span>
            </button>
          );
        })}
      </nav>

      {/* Docked throughput telemetry */}
      <div
        className="mx-2.5 mb-2.5 rounded-md p-3"
        style={{
          backgroundColor: 'var(--bg-surface)',
          border: '1px solid var(--border-subtle)',
        }}
      >
        <div className="mb-2 flex items-center justify-between text-[11px] font-medium text-[var(--text-secondary)]">
          <span>Throughput</span>
          <span className="tabular-nums text-[10px] text-[var(--text-muted)]">
            {session ? `${session.peers} peers` : '—'}
          </span>
        </div>

        <div className="mb-2.5 grid grid-cols-2 gap-2">
          <div>
            <div className="flex items-center gap-1 text-[10px] text-[var(--text-muted)]">
              <ArrowDown className="h-3 w-3" style={{ color: 'var(--accent)' }} />
              Down
            </div>
            <div className="tabular-nums text-[12px] font-medium text-[var(--text-primary)]">
              {formatSpeed(session?.speedDownload ?? 0)}
            </div>
          </div>
          <div>
            <div className="flex items-center gap-1 text-[10px] text-[var(--text-muted)]">
              <ArrowUp className="h-3 w-3" style={{ color: 'var(--violet)' }} />
              Up
            </div>
            <div className="tabular-nums text-[12px] font-medium text-[var(--text-primary)]">
              {formatSpeed(session?.speedUpload ?? 0)}
            </div>
          </div>
        </div>

        <ThroughputSparkline history={history} />

        <div
          className="mt-2.5 flex items-center justify-between pt-2 text-[10px] text-[var(--text-muted)] tabular-nums"
          style={{ borderTop: '1px solid var(--border-subtle)' }}
        >
          <span>Cache hit {session ? `${session.readCacheUtilization}%` : '—'}</span>
          <span>Up {session ? formatDuration(session.uptime) : '—'}</span>
        </div>
      </div>

      {/* Footer actions */}
      <div
        className="flex items-center justify-between px-3 py-2.5"
        style={{ borderTop: '1px solid var(--border-subtle)' }}
      >
        <button
          type="button"
          onClick={onOpenSettings}
          className="flex items-center gap-2 rounded-md px-2 py-1 text-[12px] text-[var(--text-secondary)] transition-colors hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
        >
          <Settings className="h-3.5 w-3.5" />
          Settings
        </button>
        <button
          type="button"
          onClick={onToggleTheme}
          className="rounded-md p-1.5 text-[var(--text-secondary)] transition-colors hover:bg-[var(--bg-surface-hover)] hover:text-[var(--text-primary)]"
          title={theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme'}
          aria-label="Toggle theme"
        >
          {theme === 'dark' ? <Sun className="h-3.5 w-3.5" /> : <Moon className="h-3.5 w-3.5" />}
        </button>
      </div>
    </aside>
  );
}
