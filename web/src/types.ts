export interface ThroughputSample {
  ts: number;
  down: number;
  up: number;
}

export interface SpeedLimits {
  downloadKBps: number;
  uploadKBps: number;
}

export interface SessionStats {
  uptime: number;
  torrents: number;
  peers: number;
  portsAvailable: number;
  blockListRules: number;
  blockListRecency: number;
  readCacheObjects: number;
  readCacheSize: number;
  readCacheUtilization: number;
  readsPerSecond: number;
  readsActive: number;
  readsPending: number;
  writeCacheObjects: number;
  writeCacheSize: number;
  writeCachePendingKeys: number;
  writesPerSecond: number;
  writesActive: number;
  writesPending: number;
  speedDownload: number;
  speedUpload: number;
  speedRead: number;
  speedWrite: number;
  bytesDownloaded: number;
  bytesUploaded: number;
  bytesRead: number;
  bytesWritten: number;
  version: string;
  goOS: string;
  goArch: string;
}

export interface TorrentSummary {
  id: string;
  name: string;
  infoHash: string;
  port: number;
  addedAt: number;
  status: string;
  error?: string;
  private: boolean;
  sequential: boolean;
  fileCount: number;
  pieceLength: number;
  piecesHave: number;
  piecesTotal: number;
  piecesChecked: number;
  piecesAvailable: number;
  bytesTotal: number;
  bytesCompleted: number;
  bytesDownloaded: number;
  bytesUploaded: number;
  bytesWasted: number;
  speedDownload: number;
  speedUpload: number;
  eta: number;
  peersTotal: number;
  peersIncoming: number;
  peersOutgoing: number;
  seededFor: number;
  progress: number;
  ratio: number;
}

export interface SessionState {
  session: SessionStats;
  torrents: TorrentSummary[];
  throughputHistory: ThroughputSample[];
  limits: SpeedLimits;
}

export interface TorrentDetail {
  torrent: TorrentSummary;
  dir: string;
  pieceMap: number[];
  bytesPadding: number;
  bytesAllocated: number;
  bytesIncomplete: number;
  handshakes: {
    total: number;
    incoming: number;
    outgoing: number;
  };
  addresses: {
    total: number;
    tracker: number;
    dht: number;
    pex: number;
  };
  downloads: {
    total: number;
    running: number;
    snubbed: number;
    choked: number;
  };
}

export interface TorrentFileItem {
  path: string;
  length: number;
  bytesCompleted: number;
}

export interface TorrentPeerItem {
  id: string;
  client: string;
  addr: string;
  source: string;
  connectedAt: number;
  downloading: boolean;
  clientInterested: boolean;
  clientChoking: boolean;
  peerInterested: boolean;
  peerChoking: boolean;
  optimisticUnchoked: boolean;
  snubbed: boolean;
  encryptedHandshake: boolean;
  encryptedStream: boolean;
  downloadSpeed: number;
  uploadSpeed: number;
}

export interface TorrentTrackerItem {
  url: string;
  status: string;
  leechers: number;
  seeders: number;
  warning?: string;
  error?: string;
  lastAnnounce: number;
  nextAnnounce: number;
}

export interface TorrentWebseedItem {
  url: string;
  error?: string;
  downloadSpeed: number;
}

export interface DaemonConfigSnapshot {
  dataDir: string;
  host: string;
  portBegin: number;
  portEnd: number;
  dhtEnabled: boolean;
  dhtPort: number;
  pexEnabled: boolean;
  maxConcurrentWrites: number;
  parallelReads: number;
  parallelWrites: number;
  readCacheBlockSize: number;
  readCacheSize: number;
  writeCacheSize: number;
  maxPeerDial: number;
  maxPeerAccept: number;
  unchokedPeers: number;
  rpcHost: string;
  rpcPort: number;
}

export interface SettingsResponse {
  limits: SpeedLimits;
  config: DaemonConfigSnapshot;
}

export type FilterKey =
  | 'all'
  | 'active'
  | 'downloading'
  | 'seeding'
  | 'completed'
  | 'stopped'
  | 'error';

export type SortKey = 'added' | 'name' | 'size' | 'progress' | 'down' | 'up';
export type SortDir = 'asc' | 'desc';

export interface ToastMessage {
  id: number;
  kind: 'success' | 'error' | 'info';
  text: string;
}
