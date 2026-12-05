package peerreader

import (
	"github.com/MannyMor112/TorrentClient/internal/bufferpool"
	"github.com/MannyMor112/TorrentClient/internal/peerprotocol"
)

// Piece message that is read from peers.
// Data of the piece is wrapped with a bufferpool.Buffer object.
type Piece struct {
	peerprotocol.PieceMessage
	Buffer bufferpool.Buffer
}
