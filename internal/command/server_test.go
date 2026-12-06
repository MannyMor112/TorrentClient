package command

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBrowserHost(t *testing.T) {
	assert.Equal(t, "127.0.0.1", browserHost(""))
	assert.Equal(t, "127.0.0.1", browserHost("0.0.0.0"))
	assert.Equal(t, "127.0.0.1", browserHost("::"))
	assert.Equal(t, "127.0.0.1", browserHost("[::]"))
	assert.Equal(t, "127.0.0.1", browserHost("127.0.0.1"))
	assert.Equal(t, "localhost", browserHost("localhost"))
}

func TestIsStratumRunning(t *testing.T) {
	var sawWake bool
	stratumSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/health" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("wake") == "1" {
			sawWake = true
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"app":"stratum","version":"1.0.0"}`))
	}))
	defer stratumSrv.Close()
	assert.True(t, isStratumRunning(stratumSrv.URL))
	assert.True(t, sawWake)

	otherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"app":"other"}`))
	}))
	defer otherSrv.Close()
	assert.False(t, isStratumRunning(otherSrv.URL))

	notFoundSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer notFoundSrv.Close()
	assert.False(t, isStratumRunning(notFoundSrv.URL))

	closedSrv := httptest.NewServer(http.NotFoundHandler())
	closedURL := closedSrv.URL
	closedSrv.Close()
	assert.False(t, isStratumRunning(closedURL))
}
