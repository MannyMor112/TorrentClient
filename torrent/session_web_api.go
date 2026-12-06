package torrent

import (
	"bytes"
	"cmp"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/MannyMor112/TorrentClient/internal/webui"
)

const maxThroughputHistory = 120

type throughputSample struct {
	TS   int64 `json:"ts"`
	Down int   `json:"down"`
	Up   int   `json:"up"`
}

type webLimits struct {
	DownloadKBps int64 `json:"downloadKBps"`
	UploadKBps   int64 `json:"uploadKBps"`
}

type webSessionStats struct {
	Uptime                int    `json:"uptime"`
	Torrents              int    `json:"torrents"`
	Peers                 int    `json:"peers"`
	PortsAvailable        int    `json:"portsAvailable"`
	BlockListRules        int    `json:"blockListRules"`
	BlockListRecency      int    `json:"blockListRecency"`
	ReadCacheObjects      int    `json:"readCacheObjects"`
	ReadCacheSize         int64  `json:"readCacheSize"`
	ReadCacheUtilization  int    `json:"readCacheUtilization"`
	ReadsPerSecond        int    `json:"readsPerSecond"`
	ReadsActive           int    `json:"readsActive"`
	ReadsPending          int    `json:"readsPending"`
	WriteCacheObjects     int    `json:"writeCacheObjects"`
	WriteCacheSize        int64  `json:"writeCacheSize"`
	WriteCachePendingKeys int    `json:"writeCachePendingKeys"`
	WritesPerSecond       int    `json:"writesPerSecond"`
	WritesActive          int    `json:"writesActive"`
	WritesPending         int    `json:"writesPending"`
	SpeedDownload         int    `json:"speedDownload"`
	SpeedUpload           int    `json:"speedUpload"`
	SpeedRead             int    `json:"speedRead"`
	SpeedWrite            int    `json:"speedWrite"`
	BytesDownloaded       int64  `json:"bytesDownloaded"`
	BytesUploaded         int64  `json:"bytesUploaded"`
	BytesRead             int64  `json:"bytesRead"`
	BytesWritten          int64  `json:"bytesWritten"`
	Version               string `json:"version"`
	GoOS                  string `json:"goOS"`
	GoArch                string `json:"goArch"`
}

type webTorrentSummary struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	InfoHash        string  `json:"infoHash"`
	Port            int     `json:"port"`
	AddedAt         int64   `json:"addedAt"`
	Status          string  `json:"status"`
	Error           string  `json:"error,omitempty"`
	Private         bool    `json:"private"`
	Sequential      bool    `json:"sequential"`
	FileCount       int     `json:"fileCount"`
	PieceLength     uint32  `json:"pieceLength"`
	PiecesHave      uint32  `json:"piecesHave"`
	PiecesTotal     uint32  `json:"piecesTotal"`
	PiecesChecked   uint32  `json:"piecesChecked"`
	PiecesAvailable uint32  `json:"piecesAvailable"`
	BytesTotal      int64   `json:"bytesTotal"`
	BytesCompleted  int64   `json:"bytesCompleted"`
	BytesDownloaded int64   `json:"bytesDownloaded"`
	BytesUploaded   int64   `json:"bytesUploaded"`
	BytesWasted     int64   `json:"bytesWasted"`
	SpeedDownload   int     `json:"speedDownload"`
	SpeedUpload     int     `json:"speedUpload"`
	ETA             int     `json:"eta"`
	PeersTotal      int     `json:"peersTotal"`
	PeersIncoming   int     `json:"peersIncoming"`
	PeersOutgoing   int     `json:"peersOutgoing"`
	SeededFor       uint    `json:"seededFor"`
	Progress        float64 `json:"progress"`
	Ratio           float64 `json:"ratio"`
}

type webStateResponse struct {
	Session           webSessionStats     `json:"session"`
	Torrents          []webTorrentSummary `json:"torrents"`
	ThroughputHistory []throughputSample  `json:"throughputHistory"`
	Limits            webLimits           `json:"limits"`
}

type webTorrentDetail struct {
	Torrent    webTorrentSummary `json:"torrent"`
	Dir        string            `json:"dir"`
	PieceMap   []int             `json:"pieceMap"`
	Padding    int64             `json:"bytesPadding"`
	Allocated  int64             `json:"bytesAllocated"`
	Incomplete int64             `json:"bytesIncomplete"`
	Handshakes struct {
		Total    int `json:"total"`
		Incoming int `json:"incoming"`
		Outgoing int `json:"outgoing"`
	} `json:"handshakes"`
	Addresses struct {
		Total   int `json:"total"`
		Tracker int `json:"tracker"`
		DHT     int `json:"dht"`
		PEX     int `json:"pex"`
	} `json:"addresses"`
	Downloads struct {
		Total   int `json:"total"`
		Running int `json:"running"`
		Snubbed int `json:"snubbed"`
		Choked  int `json:"choked"`
	} `json:"downloads"`
}

type webFileItem struct {
	Path           string `json:"path"`
	Length         int64  `json:"length"`
	BytesCompleted int64  `json:"bytesCompleted"`
}

type webPeerItem struct {
	ID                 string `json:"id"`
	Client             string `json:"client"`
	Addr               string `json:"addr"`
	Source             string `json:"source"`
	ConnectedAt        int64  `json:"connectedAt"`
	Downloading        bool   `json:"downloading"`
	ClientInterested   bool   `json:"clientInterested"`
	ClientChoking      bool   `json:"clientChoking"`
	PeerInterested     bool   `json:"peerInterested"`
	PeerChoking        bool   `json:"peerChoking"`
	OptimisticUnchoked bool   `json:"optimisticUnchoked"`
	Snubbed            bool   `json:"snubbed"`
	EncryptedHandshake bool   `json:"encryptedHandshake"`
	EncryptedStream    bool   `json:"encryptedStream"`
	DownloadSpeed      int    `json:"downloadSpeed"`
	UploadSpeed        int    `json:"uploadSpeed"`
}

type webTrackerItem struct {
	URL          string `json:"url"`
	Status       string `json:"status"`
	Leechers     int    `json:"leechers"`
	Seeders      int    `json:"seeders"`
	Warning      string `json:"warning,omitempty"`
	Error        string `json:"error,omitempty"`
	LastAnnounce int64  `json:"lastAnnounce"`
	NextAnnounce int64  `json:"nextAnnounce"`
}

type webWebseedItem struct {
	URL           string `json:"url"`
	Error         string `json:"error,omitempty"`
	DownloadSpeed int    `json:"downloadSpeed"`
}

type webAPI struct {
	session *Session
	distFS  fs.FS

	stopC     chan struct{}
	doneC     chan struct{}
	startOnce sync.Once
	stopOnce  sync.Once

	histMu  sync.RWMutex
	history []throughputSample
	running bool

	clientsMu       sync.Mutex
	activeStreams   int
	hadStreamClient bool
	idleGrace       time.Duration
	onIdleShutdown  func()
	idleTimer       *time.Timer
	idleStopped     bool
	idleFired       bool
}

func newWebAPI(ses *Session) *webAPI {
	distFS, err := webui.Dist()
	if err != nil {
		distFS = nil
	}
	w := &webAPI{
		session:        ses,
		distFS:         distFS,
		stopC:          make(chan struct{}),
		doneC:          make(chan struct{}),
		history:        make([]throughputSample, 0, maxThroughputHistory),
		idleGrace:      ses.config.WebIdleShutdownGrace,
		onIdleShutdown: ses.config.OnWebIdleShutdown,
	}
	w.recordThroughputSample()
	return w
}

func (a *webAPI) onStreamOpen() {
	a.clientsMu.Lock()
	defer a.clientsMu.Unlock()
	a.activeStreams++
	a.hadStreamClient = true
	if a.idleTimer != nil {
		a.idleTimer.Stop()
		a.idleTimer = nil
	}
}

func (a *webAPI) onStreamClose() {
	a.clientsMu.Lock()
	defer a.clientsMu.Unlock()
	if a.activeStreams > 0 {
		a.activeStreams--
	}
	if a.activeStreams == 0 && a.hadStreamClient && !a.idleStopped && !a.idleFired && a.idleGrace > 0 && a.onIdleShutdown != nil {
		if a.idleTimer != nil {
			a.idleTimer.Stop()
		}
		a.idleTimer = time.AfterFunc(a.idleGrace, a.triggerIdleShutdown)
	}
}

func (a *webAPI) onPageWake() {
	a.clientsMu.Lock()
	defer a.clientsMu.Unlock()
	if a.idleTimer == nil || a.activeStreams > 0 || a.idleStopped || a.idleFired {
		return
	}
	a.idleTimer.Stop()
	grace := max(a.idleGrace, 10*time.Second)
	a.idleTimer = time.AfterFunc(grace, a.triggerIdleShutdown)
}

func (a *webAPI) triggerIdleShutdown() {
	a.clientsMu.Lock()
	if a.idleStopped || a.idleFired || a.activeStreams > 0 {
		a.clientsMu.Unlock()
		return
	}
	a.idleFired = true
	a.idleTimer = nil
	cb := a.onIdleShutdown
	a.clientsMu.Unlock()

	if cb != nil {
		cb()
	}
}

func (a *webAPI) start() {
	a.startOnce.Do(func() {
		a.histMu.Lock()
		a.running = true
		a.histMu.Unlock()
		go a.sampleLoop()
	})
}

func (a *webAPI) stop() {
	a.stopOnce.Do(func() {
		a.clientsMu.Lock()
		a.idleStopped = true
		if a.idleTimer != nil {
			a.idleTimer.Stop()
			a.idleTimer = nil
		}
		a.clientsMu.Unlock()

		close(a.stopC)
		a.histMu.RLock()
		running := a.running
		a.histMu.RUnlock()
		if running {
			<-a.doneC
		}
	})
}

func (a *webAPI) sampleLoop() {
	defer close(a.doneC)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			a.recordThroughputSample()
		case <-a.stopC:
			return
		}
	}
}

func (a *webAPI) recordThroughputSample() {
	st := a.session.Stats()
	sample := throughputSample{
		TS:   time.Now().UnixMilli(),
		Down: st.SpeedDownload,
		Up:   st.SpeedUpload,
	}
	a.histMu.Lock()
	if len(a.history) >= maxThroughputHistory {
		copy(a.history, a.history[1:])
		a.history[len(a.history)-1] = sample
	} else {
		a.history = append(a.history, sample)
	}
	a.histMu.Unlock()
}

func (a *webAPI) snapshotHistory() []throughputSample {
	a.histMu.RLock()
	defer a.histMu.RUnlock()
	out := make([]throughputSample, len(a.history))
	copy(out, a.history)
	return out
}

func (a *webAPI) registerRoutes(mux *http.ServeMux, bridge http.Handler) {
	mux.HandleFunc("GET /api/v1/health", a.handleHealth)
	mux.HandleFunc("GET /api/v1/state", a.handleState)
	mux.HandleFunc("GET /api/v1/stream", a.handleStream)

	mux.HandleFunc("POST /api/v1/torrents/uri", a.handleAddURI)
	mux.HandleFunc("POST /api/v1/torrents/file", a.handleAddFile)
	mux.HandleFunc("POST /api/v1/torrents/batch", a.handleBatch)

	mux.HandleFunc("GET /api/v1/torrents/{id}", a.handleGetTorrent)
	mux.HandleFunc("GET /api/v1/torrents/{id}/files", a.handleGetFiles)
	mux.HandleFunc("GET /api/v1/torrents/{id}/peers", a.handleGetPeers)
	mux.HandleFunc("GET /api/v1/torrents/{id}/trackers", a.handleGetTrackers)
	mux.HandleFunc("GET /api/v1/torrents/{id}/webseeds", a.handleGetWebseeds)
	mux.HandleFunc("GET /api/v1/torrents/{id}/magnet", a.handleGetMagnet)
	mux.HandleFunc("GET /api/v1/torrents/{id}/piece-map", a.handleGetPieceMap)

	mux.HandleFunc("POST /api/v1/torrents/{id}/start", a.handleStartTorrent)
	mux.HandleFunc("POST /api/v1/torrents/{id}/stop", a.handleStopTorrent)
	mux.HandleFunc("POST /api/v1/torrents/{id}/verify", a.handleVerifyTorrent)
	mux.HandleFunc("POST /api/v1/torrents/{id}/announce", a.handleAnnounceTorrent)
	mux.HandleFunc("POST /api/v1/torrents/{id}/peers", a.handleAddPeer)
	mux.HandleFunc("POST /api/v1/torrents/{id}/trackers", a.handleAddTracker)
	mux.HandleFunc("DELETE /api/v1/torrents/{id}", a.handleDeleteTorrent)

	mux.HandleFunc("POST /api/v1/session/start-all", a.handleStartAll)
	mux.HandleFunc("POST /api/v1/session/stop-all", a.handleStopAll)
	mux.HandleFunc("GET /api/v1/settings", a.handleGetSettings)
	mux.HandleFunc("PATCH /api/v1/settings", a.handlePatchSettings)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			bridge.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeJSONError(w, http.StatusNotFound, "endpoint not found")
			return
		}
		a.serveSPA(w, r)
	})
}

func (a *webAPI) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("wake") == "1" {
		a.onPageWake()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"app":     "stratum",
		"version": Version,
		"os":      runtime.GOOS,
		"arch":    runtime.GOARCH,
	})
}

func (a *webAPI) buildState() webStateResponse {
	s := a.session.Stats()
	dlLimit, ulLimit := a.session.SpeedLimits()

	torrents := a.session.ListTorrents()
	summaries := make([]webTorrentSummary, 0, len(torrents))
	for _, t := range torrents {
		summaries = append(summaries, buildTorrentSummary(t))
	}
	slices.SortFunc(summaries, func(x, y webTorrentSummary) int {
		if c := cmp.Compare(y.AddedAt, x.AddedAt); c != 0 {
			return c
		}
		return cmp.Compare(x.ID, y.ID)
	})

	return webStateResponse{
		Session: webSessionStats{
			Uptime:                int(s.Uptime / time.Second),
			Torrents:              s.Torrents,
			Peers:                 s.Peers,
			PortsAvailable:        s.PortsAvailable,
			BlockListRules:        s.BlockListRules,
			BlockListRecency:      int(s.BlockListRecency / time.Second),
			ReadCacheObjects:      s.ReadCacheObjects,
			ReadCacheSize:         s.ReadCacheSize,
			ReadCacheUtilization:  s.ReadCacheUtilization,
			ReadsPerSecond:        s.ReadsPerSecond,
			ReadsActive:           s.ReadsActive,
			ReadsPending:          s.ReadsPending,
			WriteCacheObjects:     s.WriteCacheObjects,
			WriteCacheSize:        s.WriteCacheSize,
			WriteCachePendingKeys: s.WriteCachePendingKeys,
			WritesPerSecond:       s.WritesPerSecond,
			WritesActive:          s.WritesActive,
			WritesPending:         s.WritesPending,
			SpeedDownload:         s.SpeedDownload,
			SpeedUpload:           s.SpeedUpload,
			SpeedRead:             s.SpeedRead,
			SpeedWrite:            s.SpeedWrite,
			BytesDownloaded:       s.BytesDownloaded,
			BytesUploaded:         s.BytesUploaded,
			BytesRead:             s.BytesRead,
			BytesWritten:          s.BytesWritten,
			Version:               Version,
			GoOS:                  runtime.GOOS,
			GoArch:                runtime.GOARCH,
		},
		Torrents:          summaries,
		ThroughputHistory: a.snapshotHistory(),
		Limits: webLimits{
			DownloadKBps: dlLimit,
			UploadKBps:   ulLimit,
		},
	}
}

func buildTorrentSummary(t *Torrent) webTorrentSummary {
	st := t.Stats()
	name := st.Name
	if name == "" {
		name = t.Name()
	}
	eta := -1
	if st.ETA != nil {
		eta = int(*st.ETA / time.Second)
	}
	var errMsg string
	if st.Error != nil {
		errMsg = st.Error.Error()
	}
	var progress float64
	if st.Bytes.Total > 0 {
		progress = float64(st.Bytes.Completed) / float64(st.Bytes.Total)
		if progress > 1 {
			progress = 1
		}
	} else if st.Pieces.Total > 0 {
		progress = float64(st.Pieces.Have) / float64(st.Pieces.Total)
	}
	var ratio float64
	if st.Bytes.Downloaded > 0 {
		ratio = float64(st.Bytes.Uploaded) / float64(st.Bytes.Downloaded)
	} else if st.Bytes.Completed > 0 {
		ratio = float64(st.Bytes.Uploaded) / float64(st.Bytes.Completed)
	}
	return webTorrentSummary{
		ID:              t.ID(),
		Name:            name,
		InfoHash:        st.InfoHash.String(),
		Port:            st.Port,
		AddedAt:         t.AddedAt().UnixMilli(),
		Status:          st.Status.String(),
		Error:           errMsg,
		Private:         st.Private,
		Sequential:      t.Sequential(),
		FileCount:       st.FileCount,
		PieceLength:     st.PieceLength,
		PiecesHave:      st.Pieces.Have,
		PiecesTotal:     st.Pieces.Total,
		PiecesChecked:   st.Pieces.Checked,
		PiecesAvailable: st.Pieces.Available,
		BytesTotal:      st.Bytes.Total,
		BytesCompleted:  st.Bytes.Completed,
		BytesDownloaded: st.Bytes.Downloaded,
		BytesUploaded:   st.Bytes.Uploaded,
		BytesWasted:     st.Bytes.Wasted,
		SpeedDownload:   st.Speed.Download,
		SpeedUpload:     st.Speed.Upload,
		ETA:             eta,
		PeersTotal:      st.Peers.Total,
		PeersIncoming:   st.Peers.Incoming,
		PeersOutgoing:   st.Peers.Outgoing,
		SeededFor:       uint(st.SeededFor / time.Second),
		Progress:        progress,
		Ratio:           ratio,
	}
}

func (a *webAPI) handleState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.buildState())
}

func (a *webAPI) handleStream(w http.ResponseWriter, r *http.Request) {
	a.onStreamOpen()
	defer a.onStreamClose()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	rc := http.NewResponseController(w)
	send := func() error {
		payload, err := json.Marshal(a.buildState())
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte("event: state\ndata: ")); err != nil {
			return err
		}
		if _, err := w.Write(payload); err != nil {
			return err
		}
		if _, err := w.Write([]byte("\n\n")); err != nil {
			return err
		}
		return rc.Flush()
	}

	if err := send(); err != nil {
		return
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-a.stopC:
			return
		case <-ticker.C:
			if err := send(); err != nil {
				return
			}
		}
	}
}

func (a *webAPI) handleAddURI(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URI               string `json:"uri"`
		Stopped           bool   `json:"stopped"`
		Sequential        bool   `json:"sequential"`
		StopAfterDownload bool   `json:"stopAfterDownload"`
		StopAfterMetadata bool   `json:"stopAfterMetadata"`
		ID                string `json:"id"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.URI = strings.TrimSpace(req.URI)
	if req.URI == "" {
		writeJSONError(w, http.StatusBadRequest, "uri is required")
		return
	}
	opt := &AddTorrentOptions{
		ID:                req.ID,
		Stopped:           req.Stopped,
		Sequential:        req.Sequential,
		StopAfterDownload: req.StopAfterDownload,
		StopAfterMetadata: req.StopAfterMetadata,
	}
	t, err := a.session.AddURI(req.URI, opt)
	if err != nil {
		status := http.StatusInternalServerError
		if _, ok := errors.AsType[*InputError](err); ok {
			status = http.StatusBadRequest
		}
		writeJSONError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"torrent": buildTorrentSummary(t)})
}

func (a *webAPI) handleAddFile(w http.ResponseWriter, r *http.Request) {
	maxBytes := int64(a.session.config.MaxTorrentSize)
	if maxBytes <= 0 {
		maxBytes = 10 << 20
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(1<<20))
	if err := r.ParseMultipartForm(maxBytes); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid multipart upload: "+err.Error())
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "missing torrent file field 'file'")
		return
	}
	defer file.Close()

	parseBool := func(name string) bool {
		v := strings.ToLower(strings.TrimSpace(r.FormValue(name)))
		return v == "true" || v == "1" || v == "on"
	}
	opt := &AddTorrentOptions{
		ID:                strings.TrimSpace(r.FormValue("id")),
		Stopped:           parseBool("stopped"),
		Sequential:        parseBool("sequential"),
		StopAfterDownload: parseBool("stopAfterDownload"),
		StopAfterMetadata: parseBool("stopAfterMetadata"),
	}
	t, err := a.session.AddTorrent(file, opt)
	if err != nil {
		status := http.StatusInternalServerError
		if _, ok := errors.AsType[*InputError](err); ok {
			status = http.StatusBadRequest
		}
		writeJSONError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"torrent": buildTorrentSummary(t)})
}

func (a *webAPI) torrentOr404(w http.ResponseWriter, r *http.Request) (*Torrent, bool) {
	id := r.PathValue("id")
	t := a.session.GetTorrent(id)
	if t == nil {
		writeJSONError(w, http.StatusNotFound, "torrent not found")
		return nil, false
	}
	return t, true
}

func toIntSlice(b []uint8) []int {
	if len(b) == 0 {
		return []int{}
	}
	out := make([]int, len(b))
	for i, v := range b {
		out[i] = int(v)
	}
	return out
}

func (a *webAPI) handleGetTorrent(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	st := t.Stats()
	detail := webTorrentDetail{
		Torrent:    buildTorrentSummary(t),
		Dir:        t.Dir(),
		PieceMap:   toIntSlice(t.PieceMap(128)),
		Padding:    st.Bytes.Padding,
		Allocated:  st.Bytes.Allocated,
		Incomplete: st.Bytes.Incomplete,
	}
	detail.Handshakes.Total = st.Handshakes.Total
	detail.Handshakes.Incoming = st.Handshakes.Incoming
	detail.Handshakes.Outgoing = st.Handshakes.Outgoing
	detail.Addresses.Total = st.Addresses.Total
	detail.Addresses.Tracker = st.Addresses.Tracker
	detail.Addresses.DHT = st.Addresses.DHT
	detail.Addresses.PEX = st.Addresses.PEX
	detail.Downloads.Total = st.Downloads.Total
	detail.Downloads.Running = st.Downloads.Running
	detail.Downloads.Snubbed = st.Downloads.Snubbed
	detail.Downloads.Choked = st.Downloads.Choked
	writeJSON(w, http.StatusOK, detail)
}

func (a *webAPI) handleGetFiles(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	stats, err := t.FileStats()
	if err == nil {
		items := make([]webFileItem, len(stats))
		for i, s := range stats {
			items[i] = webFileItem{
				Path:           s.Path(),
				Length:         s.Length(),
				BytesCompleted: s.BytesCompleted,
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"files": items, "statsAvailable": true})
		return
	}
	files, err2 := t.Files()
	if err2 != nil {
		writeJSON(w, http.StatusOK, map[string]any{"files": []webFileItem{}, "statsAvailable": false, "metadataReady": false})
		return
	}
	items := make([]webFileItem, len(files))
	for i, f := range files {
		items[i] = webFileItem{
			Path:   f.Path(),
			Length: f.Length(),
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": items, "statsAvailable": false, "metadataReady": true})
}

func (a *webAPI) handleGetPeers(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	peers := t.Peers()
	items := make([]webPeerItem, len(peers))
	for i, p := range peers {
		source := "UNKNOWN"
		switch p.Source {
		case SourceTracker:
			source = "TRACKER"
		case SourceDHT:
			source = "DHT"
		case SourcePEX:
			source = "PEX"
		case SourceIncoming:
			source = "INCOMING"
		case SourceManual:
			source = "MANUAL"
		}
		items[i] = webPeerItem{
			ID:                 hex.EncodeToString(p.ID[:]),
			Client:             p.Client,
			Addr:               p.Addr.String(),
			Source:             source,
			ConnectedAt:        p.ConnectedAt.UnixMilli(),
			Downloading:        p.Downloading,
			ClientInterested:   p.ClientInterested,
			ClientChoking:      p.ClientChoking,
			PeerInterested:     p.PeerInterested,
			PeerChoking:        p.PeerChoking,
			OptimisticUnchoked: p.OptimisticUnchoked,
			Snubbed:            p.Snubbed,
			EncryptedHandshake: p.EncryptedHandshake,
			EncryptedStream:    p.EncryptedStream,
			DownloadSpeed:      p.DownloadSpeed,
			UploadSpeed:        p.UploadSpeed,
		}
	}
	slices.SortFunc(items, func(x, y webPeerItem) int {
		if c := cmp.Compare(y.DownloadSpeed+y.UploadSpeed, x.DownloadSpeed+x.UploadSpeed); c != 0 {
			return c
		}
		return cmp.Compare(x.Addr, y.Addr)
	})
	writeJSON(w, http.StatusOK, map[string]any{"peers": items})
}

func (a *webAPI) handleGetTrackers(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	trackers := t.Trackers()
	items := make([]webTrackerItem, len(trackers))
	for i, tr := range trackers {
		var errStr string
		if tr.Error != nil {
			errStr = tr.Error.Error()
		}
		var lastAnn, nextAnn int64
		if !tr.LastAnnounce.IsZero() {
			lastAnn = tr.LastAnnounce.UnixMilli()
		}
		if !tr.NextAnnounce.IsZero() {
			nextAnn = tr.NextAnnounce.UnixMilli()
		}
		items[i] = webTrackerItem{
			URL:          tr.URL,
			Status:       trackerStatusToString(tr.Status),
			Leechers:     tr.Leechers,
			Seeders:      tr.Seeders,
			Warning:      tr.Warning,
			Error:        errStr,
			LastAnnounce: lastAnn,
			NextAnnounce: nextAnn,
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"trackers": items})
}

func (a *webAPI) handleGetWebseeds(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	webseeds := t.Webseeds()
	items := make([]webWebseedItem, len(webseeds))
	for i, ws := range webseeds {
		var errStr string
		if ws.Error != nil {
			errStr = ws.Error.Error()
		}
		items[i] = webWebseedItem{
			URL:           ws.URL,
			Error:         errStr,
			DownloadSpeed: ws.DownloadSpeed,
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"webseeds": items})
}

func (a *webAPI) handleGetMagnet(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	m, err := t.Magnet()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"magnet": m})
}

func (a *webAPI) handleGetPieceMap(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	buckets := 128
	if raw := r.URL.Query().Get("buckets"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 && v <= 512 {
			buckets = v
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"pieceMap": toIntSlice(t.PieceMap(buckets))})
}

func (a *webAPI) handleStartTorrent(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	if err := t.Start(); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *webAPI) handleStopTorrent(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	if err := t.Stop(); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *webAPI) handleVerifyTorrent(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	if err := t.Verify(); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *webAPI) handleAnnounceTorrent(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	t.Announce()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *webAPI) handleAddPeer(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	var req struct {
		Addr string `json:"addr"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := t.AddPeer(strings.TrimSpace(req.Addr)); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *webAPI) handleAddTracker(w http.ResponseWriter, r *http.Request) {
	t, ok := a.torrentOr404(w, r)
	if !ok {
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := t.AddTracker(strings.TrimSpace(req.URL)); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *webAPI) handleDeleteTorrent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if a.session.GetTorrent(id) == nil {
		writeJSONError(w, http.StatusNotFound, "torrent not found")
		return
	}
	keepData := r.URL.Query().Get("keepData") == "true" || r.URL.Query().Get("keepData") == "1"
	if err := a.session.RemoveTorrent(id, keepData); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *webAPI) handleBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs      []string `json:"ids"`
		Action   string   `json:"action"`
		KeepData bool     `json:"keepData"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.IDs) == 0 {
		writeJSONError(w, http.StatusBadRequest, "ids must not be empty")
		return
	}
	processed := 0
	for _, id := range req.IDs {
		t := a.session.GetTorrent(id)
		if t == nil {
			continue
		}
		var err error
		switch req.Action {
		case "start":
			err = t.Start()
		case "stop":
			err = t.Stop()
		case "verify":
			err = t.Verify()
		case "remove":
			err = a.session.RemoveTorrent(id, req.KeepData)
		default:
			writeJSONError(w, http.StatusBadRequest, "unknown batch action: "+req.Action)
			return
		}
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		processed++
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "processed": processed})
}

func (a *webAPI) handleStartAll(w http.ResponseWriter, r *http.Request) {
	if err := a.session.StartAll(); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *webAPI) handleStopAll(w http.ResponseWriter, r *http.Request) {
	if err := a.session.StopAll(); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *webAPI) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	dl, ul := a.session.SpeedLimits()
	cfg := a.session.Config()
	writeJSON(w, http.StatusOK, map[string]any{
		"limits": webLimits{
			DownloadKBps: dl,
			UploadKBps:   ul,
		},
		"config": map[string]any{
			"dataDir":             cfg.DataDir,
			"host":                cfg.Host,
			"portBegin":           cfg.PortBegin,
			"portEnd":             cfg.PortEnd,
			"dhtEnabled":          cfg.DHTEnabled,
			"dhtPort":             cfg.DHTPort,
			"pexEnabled":          cfg.PEXEnabled,
			"maxConcurrentWrites": cfg.MaxConcurrentWrites,
			"parallelReads":       cfg.ParallelReads,
			"parallelWrites":      cfg.ParallelWrites,
			"readCacheBlockSize":  cfg.ReadCacheBlockSize,
			"readCacheSize":       cfg.ReadCacheSize,
			"writeCacheSize":      cfg.WriteCacheSize,
			"maxPeerDial":         cfg.MaxPeerDial,
			"maxPeerAccept":       cfg.MaxPeerAccept,
			"unchokedPeers":       cfg.UnchokedPeers,
			"rpcHost":             cfg.RPCHost,
			"rpcPort":             cfg.RPCPort,
		},
	})
}

func (a *webAPI) handlePatchSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DownloadKBps *int64 `json:"downloadKBps"`
		UploadKBps   *int64 `json:"uploadKBps"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	dl, ul := a.session.SpeedLimits()
	if req.DownloadKBps != nil {
		dl = max(*req.DownloadKBps, 0)
	}
	if req.UploadKBps != nil {
		ul = max(*req.UploadKBps, 0)
	}
	a.session.SetSpeedLimits(dl, ul)
	dl, ul = a.session.SpeedLimits()
	writeJSON(w, http.StatusOK, map[string]any{
		"limits": webLimits{
			DownloadKBps: dl,
			UploadKBps:   ul,
		},
	})
}

func (a *webAPI) serveSPA(w http.ResponseWriter, r *http.Request) {
	if a.distFS == nil {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	reqPath := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if reqPath == "" {
		reqPath = "index.html"
	}

	serveFile := func(name string, cacheHeader string) bool {
		f, err := a.distFS.Open(name)
		if err != nil {
			return false
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil || info.IsDir() {
			return false
		}
		data, err := io.ReadAll(f)
		if err != nil {
			return false
		}
		if ct := mime.TypeByExtension(path.Ext(name)); ct != "" {
			w.Header().Set("Content-Type", ct)
		} else if name == "index.html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}
		w.Header().Set("Cache-Control", cacheHeader)
		http.ServeContent(w, r, name, info.ModTime(), bytes.NewReader(data))
		if name == "index.html" {
			a.onPageWake()
		}
		return true
	}

	if strings.HasPrefix(reqPath, "assets/") {
		if serveFile(reqPath, "public, max-age=31536000, immutable") {
			return
		}
		http.NotFound(w, r)
		return
	}

	if serveFile(reqPath, "no-cache") {
		return
	}
	if !serveFile("index.html", "no-cache") {
		http.NotFound(w, r)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
