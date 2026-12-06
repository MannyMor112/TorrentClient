import { useEffect, useRef, useState } from 'react';
import type {
  SessionState,
  SettingsResponse,
  SpeedLimits,
  TorrentDetail,
  TorrentFileItem,
  TorrentPeerItem,
  TorrentSummary,
  TorrentTrackerItem,
  TorrentWebseedItem,
} from './types';

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, init);
  const text = await res.text();
  let data: unknown = undefined;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = text;
    }
  }
  if (!res.ok) {
    const errMsg =
      typeof data === 'object' && data !== null && 'error' in data
        ? String((data as { error: unknown }).error)
        : `Request failed (${res.status})`;
    throw new Error(errMsg);
  }
  return data as T;
}

export type StreamStatus = 'connecting' | 'connected' | 'reconnecting';

export function useSessionStream() {
  const [state, setState] = useState<SessionState | null>(null);
  const [status, setStatus] = useState<StreamStatus>('connecting');
  const [error, setError] = useState<string | null>(null);
  const esRef = useRef<EventSource | null>(null);

  const refreshNow = async () => {
    try {
      const next = await request<SessionState>('/api/v1/state');
      setState(next);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to fetch state');
    }
  };

  useEffect(() => {
    let active = true;

    void refreshNow();

    const connect = () => {
      if (!active) return;
      const es = new EventSource('/api/v1/stream');
      esRef.current = es;

      es.onopen = () => {
        if (!active) return;
        setStatus('connected');
        setError(null);
      };

      es.addEventListener('state', (ev) => {
        if (!active) return;
        try {
          const parsed = JSON.parse((ev as MessageEvent<string>).data) as SessionState;
          setState(parsed);
          setStatus('connected');
          setError(null);
        } catch {
          // ignore malformed event
        }
      });

      es.onerror = () => {
        if (!active) return;
        setStatus('reconnecting');
      };
    };

    connect();

    const closeStreamOnExit = () => {
      esRef.current?.close();
      esRef.current = null;
    };
    window.addEventListener('pagehide', closeStreamOnExit);
    window.addEventListener('beforeunload', closeStreamOnExit);

    return () => {
      active = false;
      window.removeEventListener('pagehide', closeStreamOnExit);
      window.removeEventListener('beforeunload', closeStreamOnExit);
      closeStreamOnExit();
    };
  }, []);

  return { state, status, error, refreshNow };
}

export function addTorrentURI(payload: {
  uri: string;
  stopped: boolean;
  sequential: boolean;
  stopAfterDownload: boolean;
}) {
  return request<{ torrent: TorrentSummary }>('/api/v1/torrents/uri', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function addTorrentFile(payload: {
  file: File;
  stopped: boolean;
  sequential: boolean;
  stopAfterDownload: boolean;
}) {
  const fd = new FormData();
  fd.append('file', payload.file);
  fd.append('stopped', String(payload.stopped));
  fd.append('sequential', String(payload.sequential));
  fd.append('stopAfterDownload', String(payload.stopAfterDownload));
  return request<{ torrent: TorrentSummary }>('/api/v1/torrents/file', {
    method: 'POST',
    body: fd,
  });
}

export function fetchTorrentDetail(id: string) {
  return request<TorrentDetail>(`/api/v1/torrents/${encodeURIComponent(id)}`);
}

export function fetchTorrentFiles(id: string) {
  return request<{ files: TorrentFileItem[]; statsAvailable: boolean }>(
    `/api/v1/torrents/${encodeURIComponent(id)}/files`,
  );
}

export function fetchTorrentPeers(id: string) {
  return request<{ peers: TorrentPeerItem[] }>(
    `/api/v1/torrents/${encodeURIComponent(id)}/peers`,
  );
}

export function fetchTorrentTrackers(id: string) {
  return request<{ trackers: TorrentTrackerItem[] }>(
    `/api/v1/torrents/${encodeURIComponent(id)}/trackers`,
  );
}

export function fetchTorrentWebseeds(id: string) {
  return request<{ webseeds: TorrentWebseedItem[] }>(
    `/api/v1/torrents/${encodeURIComponent(id)}/webseeds`,
  );
}

export function fetchTorrentMagnet(id: string) {
  return request<{ magnet: string }>(`/api/v1/torrents/${encodeURIComponent(id)}/magnet`);
}

export function startTorrent(id: string) {
  return request<{ ok: boolean }>(`/api/v1/torrents/${encodeURIComponent(id)}/start`, {
    method: 'POST',
  });
}

export function stopTorrent(id: string) {
  return request<{ ok: boolean }>(`/api/v1/torrents/${encodeURIComponent(id)}/stop`, {
    method: 'POST',
  });
}

export function verifyTorrent(id: string) {
  return request<{ ok: boolean }>(`/api/v1/torrents/${encodeURIComponent(id)}/verify`, {
    method: 'POST',
  });
}

export function announceTorrent(id: string) {
  return request<{ ok: boolean }>(`/api/v1/torrents/${encodeURIComponent(id)}/announce`, {
    method: 'POST',
  });
}

export function addPeer(id: string, addr: string) {
  return request<{ ok: boolean }>(`/api/v1/torrents/${encodeURIComponent(id)}/peers`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ addr }),
  });
}

export function addTracker(id: string, url: string) {
  return request<{ ok: boolean }>(`/api/v1/torrents/${encodeURIComponent(id)}/trackers`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url }),
  });
}

export function removeTorrent(id: string, keepData: boolean) {
  return request<{ ok: boolean }>(
    `/api/v1/torrents/${encodeURIComponent(id)}?keepData=${keepData ? 'true' : 'false'}`,
    { method: 'DELETE' },
  );
}

export function batchTorrents(
  ids: string[],
  action: 'start' | 'stop' | 'verify' | 'remove',
  keepData = true,
) {
  return request<{ ok: boolean; processed: number }>('/api/v1/torrents/batch', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ids, action, keepData }),
  });
}

export function startAllTorrents() {
  return request<{ ok: boolean }>('/api/v1/session/start-all', { method: 'POST' });
}

export function stopAllTorrents() {
  return request<{ ok: boolean }>('/api/v1/session/stop-all', { method: 'POST' });
}

export function fetchSettings() {
  return request<SettingsResponse>('/api/v1/settings');
}

export function updateSettings(limits: SpeedLimits) {
  return request<{ limits: SpeedLimits }>('/api/v1/settings', {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(limits),
  });
}
