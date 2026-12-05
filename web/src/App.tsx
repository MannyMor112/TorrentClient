import { Menu, UploadCloud } from 'lucide-react';
import { useCallback, useEffect, useMemo, useState } from 'react';
import {
  addTorrentURI,
  batchTorrents,
  removeTorrent,
  startTorrent,
  stopTorrent,
  updateSettings,
  useSessionStream,
  verifyTorrent,
} from './api';
import { AddTorrentModal } from './components/AddTorrentModal';
import { InspectorDrawer } from './components/InspectorDrawer';
import { RemoveModal } from './components/RemoveModal';
import { SettingsModal } from './components/SettingsModal';
import { Sidebar } from './components/Sidebar';
import { ToastContainer } from './components/Toast';
import { Toolbar } from './components/Toolbar';
import { TransferTable } from './components/TransferTable';
import type { FilterKey, SortDir, SortKey, SpeedLimits, ToastMessage, TorrentSummary } from './types';

function matchesFilter(t: TorrentSummary, filter: FilterKey): boolean {
  switch (filter) {
    case 'all':
      return true;
    case 'active':
      return (
        t.speedDownload > 0 ||
        t.speedUpload > 0 ||
        t.status === 'Downloading' ||
        t.status === 'Downloading Metadata' ||
        t.status === 'Verifying' ||
        t.status === 'Allocating'
      );
    case 'downloading':
      return (
        t.status === 'Downloading' ||
        t.status === 'Downloading Metadata' ||
        t.status === 'Allocating'
      );
    case 'seeding':
      return t.status === 'Seeding';
    case 'completed':
      return t.progress >= 1;
    case 'stopped':
      return t.status === 'Stopped' || t.status === 'Stopping';
    case 'error':
      return Boolean(t.error);
  }
}

export function App() {
  const { state, status: streamStatus, refreshNow } = useSessionStream();
  const [theme, setTheme] = useState<'dark' | 'light'>(() => {
    const saved = window.localStorage.getItem('stratum-theme');
    return saved === 'light' ? 'light' : 'dark';
  });
  const [filter, setFilter] = useState<FilterKey>('all');
  const [search, setSearch] = useState('');
  const [sortKey, setSortKey] = useState<SortKey>('added');
  const [sortDir, setSortDir] = useState<SortDir>('desc');
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set());
  const [activeId, setActiveId] = useState<string | null>(null);
  const [addOpen, setAddOpen] = useState(false);
  const [droppedFile, setDroppedFile] = useState<File | null>(null);
  const [draggingFile, setDraggingFile] = useState(false);
  const [removeTargets, setRemoveTargets] = useState<TorrentSummary[]>([]);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [toasts, setToasts] = useState<ToastMessage[]>([]);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    window.localStorage.setItem('stratum-theme', theme);
  }, [theme]);

  const pushToast = useCallback((kind: ToastMessage['kind'], text: string) => {
    const id = Date.now() + Math.random();
    setToasts((prev) => [...prev.slice(-3), { id, kind, text }]);
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id));
    }, 3200);
  }, []);

  // Global .torrent file drag-and-drop
  useEffect(() => {
    let depth = 0;
    const onDragEnter = (e: DragEvent) => {
      if (e.dataTransfer?.types.includes('Files')) {
        depth++;
        setDraggingFile(true);
      }
    };
    const onDragOver = (e: DragEvent) => {
      if (e.dataTransfer?.types.includes('Files')) {
        e.preventDefault();
      }
    };
    const onDragLeave = () => {
      depth = Math.max(0, depth - 1);
      if (depth === 0) setDraggingFile(false);
    };
    const onDrop = (e: DragEvent) => {
      depth = 0;
      setDraggingFile(false);
      const f = e.dataTransfer?.files?.[0];
      if (f && f.name.endsWith('.torrent')) {
        e.preventDefault();
        setDroppedFile(f);
        setAddOpen(true);
      }
    };
    window.addEventListener('dragenter', onDragEnter);
    window.addEventListener('dragover', onDragOver);
    window.addEventListener('dragleave', onDragLeave);
    window.addEventListener('drop', onDrop);
    return () => {
      window.removeEventListener('dragenter', onDragEnter);
      window.removeEventListener('dragover', onDragOver);
      window.removeEventListener('dragleave', onDragLeave);
      window.removeEventListener('drop', onDrop);
    };
  }, []);

  const torrents = state?.torrents ?? [];
  const limits: SpeedLimits = state?.limits ?? { downloadKBps: 0, uploadKBps: 0 };

  const counts = useMemo<Record<FilterKey, number>>(() => {
    const c: Record<FilterKey, number> = {
      all: torrents.length,
      active: 0,
      downloading: 0,
      seeding: 0,
      completed: 0,
      stopped: 0,
      error: 0,
    };
    for (const t of torrents) {
      if (matchesFilter(t, 'active')) c.active++;
      if (matchesFilter(t, 'downloading')) c.downloading++;
      if (matchesFilter(t, 'seeding')) c.seeding++;
      if (matchesFilter(t, 'completed')) c.completed++;
      if (matchesFilter(t, 'stopped')) c.stopped++;
      if (matchesFilter(t, 'error')) c.error++;
    }
    return c;
  }, [torrents]);

  const filteredTorrents = useMemo(() => {
    const q = search.trim().toLowerCase();
    const list = torrents.filter((t) => {
      if (!matchesFilter(t, filter)) return false;
      if (!q) return true;
      return (
        t.name.toLowerCase().includes(q) ||
        t.infoHash.toLowerCase().includes(q) ||
        t.id.toLowerCase().includes(q)
      );
    });

    const dir = sortDir === 'asc' ? 1 : -1;
    list.sort((a, b) => {
      switch (sortKey) {
        case 'name':
          return dir * a.name.localeCompare(b.name);
        case 'size':
          return dir * (a.bytesTotal - b.bytesTotal);
        case 'progress':
          return dir * (a.progress - b.progress);
        case 'down':
          return dir * (a.speedDownload - b.speedDownload);
        case 'up':
          return dir * (a.speedUpload - b.speedUpload);
        case 'added':
        default:
          return dir * (a.addedAt - b.addedAt);
      }
    });
    return list;
  }, [torrents, filter, search, sortKey, sortDir]);

  const activeTorrent = useMemo(
    () => torrents.find((t) => t.id === activeId) ?? null,
    [torrents, activeId],
  );

  const handleToggleSelect = useCallback((id: string) => {
    setSelectedIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }, []);

  const handleSelectAll = useCallback((ids: string[]) => {
    setSelectedIds(new Set(ids));
  }, []);

  const handleStart = async (id: string) => {
    try {
      await startTorrent(id);
      await refreshNow();
    } catch (e) {
      pushToast('error', e instanceof Error ? e.message : 'Failed to start');
    }
  };

  const handleStop = async (id: string) => {
    try {
      await stopTorrent(id);
      await refreshNow();
    } catch (e) {
      pushToast('error', e instanceof Error ? e.message : 'Failed to stop');
    }
  };

  const handleVerify = async (id: string) => {
    try {
      await verifyTorrent(id);
      pushToast('info', 'Verification queued');
      await refreshNow();
    } catch (e) {
      pushToast('error', e instanceof Error ? e.message : 'Failed to verify');
    }
  };

  const handleBatchAction = async (action: 'start' | 'stop' | 'verify') => {
    const ids = Array.from(selectedIds);
    if (ids.length === 0) return;
    try {
      await batchTorrents(ids, action);
      pushToast('info', `${action[0].toUpperCase()}${action.slice(1)} applied to ${ids.length} transfers`);
      await refreshNow();
    } catch (e) {
      pushToast('error', e instanceof Error ? e.message : 'Batch action failed');
    }
  };

  const handleConfirmRemove = async (deleteData: boolean) => {
    const ids = removeTargets.map((t) => t.id);
    if (ids.length === 1) {
      await removeTorrent(ids[0], !deleteData);
    } else {
      await batchTorrents(ids, 'remove', !deleteData);
    }
    setSelectedIds((prev) => {
      const next = new Set(prev);
      for (const id of ids) next.delete(id);
      return next;
    });
    if (activeId && ids.includes(activeId)) setActiveId(null);
    pushToast('success', `Removed ${ids.length === 1 ? 'transfer' : `${ids.length} transfers`}`);
    await refreshNow();
  };

  const handleUpdateLimits = async (next: SpeedLimits) => {
    try {
      await updateSettings(next);
      pushToast('success', 'Speed limits updated');
      await refreshNow();
    } catch (e) {
      pushToast('error', e instanceof Error ? e.message : 'Failed to update limits');
    }
  };

  const handleQuickAddURI = async (uri: string) => {
    try {
      const res = await addTorrentURI({
        uri,
        stopped: false,
        sequential: false,
        stopAfterDownload: false,
      });
      pushToast('success', `Added ${res.torrent.name || res.torrent.infoHash}`);
      await refreshNow();
    } catch (e) {
      pushToast('error', e instanceof Error ? e.message : 'Failed to add URI');
    }
  };

  return (
    <div className="flex h-full w-full overflow-hidden">
      {/* Desktop sidebar */}
      <div className="hidden h-full md:flex">
        <Sidebar
          filter={filter}
          onFilterChange={setFilter}
          counts={counts}
          session={state?.session ?? null}
          history={state?.throughputHistory ?? []}
          streamStatus={streamStatus}
          theme={theme}
          onToggleTheme={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))}
          onOpenSettings={() => setSettingsOpen(true)}
        />
      </div>

      {/* Mobile sidebar drawer */}
      {mobileMenuOpen && (
        <div
          className="fixed inset-0 z-40 flex bg-black/50 md:hidden"
          onClick={() => setMobileMenuOpen(false)}
        >
          <div className="h-full" onClick={(e) => e.stopPropagation()}>
            <Sidebar
              filter={filter}
              onFilterChange={(f) => {
                setFilter(f);
                setMobileMenuOpen(false);
              }}
              counts={counts}
              session={state?.session ?? null}
              history={state?.throughputHistory ?? []}
              streamStatus={streamStatus}
              theme={theme}
              onToggleTheme={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))}
              onOpenSettings={() => {
                setMobileMenuOpen(false);
                setSettingsOpen(true);
              }}
            />
          </div>
        </div>
      )}

      {/* Main Content */}
      <div className="flex min-w-0 flex-1 flex-col">
        <div className="flex items-center">
          <button
            type="button"
            onClick={() => setMobileMenuOpen(true)}
            className="flex h-12 items-center px-3 text-[var(--text-secondary)] md:hidden"
            style={{ borderBottom: '1px solid var(--border-subtle)' }}
            aria-label="Open menu"
          >
            <Menu className="h-4 w-4" />
          </button>
          <div className="min-w-0 flex-1">
            <Toolbar
              search={search}
              onSearchChange={setSearch}
              sortKey={sortKey}
              sortDir={sortDir}
              onSortChange={setSortKey}
              onToggleSortDir={() => setSortDir((d) => (d === 'asc' ? 'desc' : 'asc'))}
              selectedCount={selectedIds.size}
              onBatchAction={handleBatchAction}
              onBatchRemove={() =>
                setRemoveTargets(torrents.filter((t) => selectedIds.has(t.id)))
              }
              onClearSelection={() => setSelectedIds(new Set())}
              limits={limits}
              onUpdateLimits={handleUpdateLimits}
              onOpenAdd={() => {
                setDroppedFile(null);
                setAddOpen(true);
              }}
            />
          </div>
        </div>

        <TransferTable
          torrents={filteredTorrents}
          totalCount={torrents.length}
          selectedIds={selectedIds}
          activeId={activeId}
          onToggleSelect={handleToggleSelect}
          onSelectAll={handleSelectAll}
          onInspect={(id) => setActiveId((cur) => (cur === id ? null : id))}
          onStart={handleStart}
          onStop={handleStop}
          onVerify={handleVerify}
          onRemove={(t) => setRemoveTargets([t])}
          onQuickAddURI={handleQuickAddURI}
          onOpenAddModal={() => {
            setDroppedFile(null);
            setAddOpen(true);
          }}
        />
      </div>

      {/* Inspector Drawer */}
      {activeTorrent && (
        <InspectorDrawer
          torrent={activeTorrent}
          onClose={() => setActiveId(null)}
          onStart={handleStart}
          onStop={handleStop}
          onVerify={handleVerify}
          onRemove={(t) => setRemoveTargets([t])}
          onToast={pushToast}
        />
      )}

      {/* Global file drop overlay */}
      {draggingFile && (
        <div
          className="pointer-events-none fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-[2px]"
          style={{ border: '2px dashed var(--accent)' }}
        >
          <div
            className="flex flex-col items-center gap-2 rounded-lg px-6 py-5"
            style={{
              backgroundColor: 'var(--bg-surface)',
              border: '1px solid var(--border-strong)',
            }}
          >
            <UploadCloud className="h-7 w-7" style={{ color: 'var(--accent)' }} />
            <span className="text-[13px] font-medium text-[var(--text-primary)]">
              Drop .torrent file to add transfer
            </span>
          </div>
        </div>
      )}

      {/* Modals */}
      <AddTorrentModal
        open={addOpen}
        initialFile={droppedFile}
        onClose={() => {
          setAddOpen(false);
          setDroppedFile(null);
        }}
        onAdded={(name) => {
          pushToast('success', `Added ${name}`);
          void refreshNow();
        }}
        onError={(msg) => pushToast('error', msg)}
      />

      <RemoveModal
        targets={removeTargets}
        onClose={() => setRemoveTargets([])}
        onConfirm={handleConfirmRemove}
      />

      <SettingsModal
        open={settingsOpen}
        session={state?.session ?? null}
        limits={limits}
        onClose={() => setSettingsOpen(false)}
        onLimitsUpdated={() => void refreshNow()}
        onToast={pushToast}
      />

      <ToastContainer
        toasts={toasts}
        onDismiss={(id) => setToasts((prev) => prev.filter((t) => t.id !== id))}
      />
    </div>
  );
}

export default App;
