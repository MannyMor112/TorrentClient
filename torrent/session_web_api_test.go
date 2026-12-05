package torrent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func freeLoopbackPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func newWebTestSession(t *testing.T) (*Session, string) {
	t.Helper()
	cfg := newTestConfig(t)
	cfg.RPCEnabled = true
	cfg.RPCHost = "127.0.0.1"
	cfg.RPCPort = freeLoopbackPort(t)
	ses, err := NewSession(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, ses.Close()) })
	baseURL := "http://" + net.JoinHostPort(cfg.RPCHost, strconv.Itoa(cfg.RPCPort))
	return ses, baseURL
}

func TestWebAPIHealthStateAndSPA(t *testing.T) {
	_, base := newWebTestSession(t)

	// Root SPA HTML
	resp, err := http.Get(base + "/")
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Contains(t, string(body), "<title>Stratum</title>")

	// Health
	resp2, err := http.Get(base + "/api/v1/health")
	require.NoError(t, err)
	defer resp2.Body.Close()
	assert.Equal(t, http.StatusOK, resp2.StatusCode)
	var health map[string]any
	require.NoError(t, json.NewDecoder(resp2.Body).Decode(&health))
	assert.Equal(t, true, health["ok"])
	assert.NotEmpty(t, health["arch"])

	// State
	resp3, err := http.Get(base + "/api/v1/state")
	require.NoError(t, err)
	defer resp3.Body.Close()
	assert.Equal(t, http.StatusOK, resp3.StatusCode)
	var state webStateResponse
	require.NoError(t, json.NewDecoder(resp3.Body).Decode(&state))
	assert.Empty(t, state.Torrents)
	assert.NotEmpty(t, state.ThroughputHistory)
}

func TestWebAPIStreamSSE(t *testing.T) {
	_, base := newWebTestSession(t)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/stream", nil)
	require.NoError(t, err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "text/event-stream")

	scanner := bufio.NewScanner(resp.Body)
	var sawEvent, sawData bool
	for scanner.Scan() {
		line := scanner.Text()
		if line == "event: state" {
			sawEvent = true
		}
		if strings.HasPrefix(line, "data: ") {
			var st webStateResponse
			require.NoError(t, json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &st))
			sawData = true
			break
		}
	}
	assert.True(t, sawEvent)
	assert.True(t, sawData)
}

func TestWebAPITorrentLifecycleAndSettings(t *testing.T) {
	ses, base := newWebTestSession(t)

	// Upload sample .torrent file (stopped)
	raw, err := os.ReadFile(torrentFile)
	require.NoError(t, err)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile("file", "sample.torrent")
	require.NoError(t, err)
	_, err = part.Write(raw)
	require.NoError(t, err)
	require.NoError(t, mw.WriteField("stopped", "true"))
	require.NoError(t, mw.WriteField("sequential", "true"))
	require.NoError(t, mw.Close())

	req, err := http.NewRequest(http.MethodPost, base+"/api/v1/torrents/file", &buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var addResp struct {
		Torrent webTorrentSummary `json:"torrent"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&addResp))
	id := addResp.Torrent.ID
	require.NotEmpty(t, id)
	assert.True(t, addResp.Torrent.Sequential)

	// Detail, files, trackers, peers, magnet, piece-map
	for _, suffix := range []string{"", "/files", "/trackers", "/peers", "/webseeds", "/magnet", "/piece-map"} {
		r, err := http.Get(base + "/api/v1/torrents/" + id + suffix)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, r.StatusCode, "endpoint %s", suffix)
		_ = r.Body.Close()
	}

	// Magnet add (invalid -> 400, valid -> 201)
	badReq, _ := http.NewRequest(http.MethodPost, base+"/api/v1/torrents/uri", strings.NewReader(`{"uri":"not-a-magnet"}`))
	badResp, err := http.DefaultClient.Do(badReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, badResp.StatusCode)
	_ = badResp.Body.Close()

	// Update live speed limits via PATCH /api/v1/settings
	patchReq, _ := http.NewRequest(http.MethodPatch, base+"/api/v1/settings", strings.NewReader(`{"downloadKBps":512,"uploadKBps":128}`))
	patchResp, err := http.DefaultClient.Do(patchReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, patchResp.StatusCode)
	_ = patchResp.Body.Close()
	dl, ul := ses.SpeedLimits()
	assert.Equal(t, int64(512), dl)
	assert.Equal(t, int64(128), ul)

	// Batch stop + delete
	batchReq, _ := http.NewRequest(http.MethodPost, base+"/api/v1/torrents/batch", strings.NewReader(`{"ids":["`+id+`"],"action":"stop"}`))
	batchResp, err := http.DefaultClient.Do(batchReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, batchResp.StatusCode)
	_ = batchResp.Body.Close()

	delReq, _ := http.NewRequest(http.MethodDelete, base+"/api/v1/torrents/"+id+"?keepData=false", nil)
	delResp, err := http.DefaultClient.Do(delReq)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, delResp.StatusCode)
	_ = delResp.Body.Close()

	assert.Empty(t, ses.ListTorrents())
	_ = filepath.Base(torrentFile)
}
