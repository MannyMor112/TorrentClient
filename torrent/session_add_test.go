package torrent

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestInvalidTorrentData is test case for reproducing bug:
// https://github.com/MannyMor112/TorrentClient/issues/23
func TestInvalidTorrentData(t *testing.T) {
	s := newTestSession(t)

	body := "some garbage data"
	r := strings.NewReader(body)
	_, err := s.AddTorrent(r, nil)

	assert.Error(t, err)
}
