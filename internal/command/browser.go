package command

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func browserHost(host string) string {
	switch strings.TrimSpace(host) {
	case "", "0.0.0.0", "::", "[::]":
		return "127.0.0.1"
	default:
		return host
	}
}

func isStratumRunning(baseURL string) bool {
	client := &http.Client{Timeout: 500 * time.Millisecond}
	defer client.CloseIdleConnections()

	resp, err := client.Get(strings.TrimRight(baseURL, "/") + "/api/v1/health?wake=1")
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false
	}

	var payload struct {
		OK  bool   `json:"ok"`
		App string `json:"app"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false
	}
	return payload.OK && payload.App == "stratum"
}
