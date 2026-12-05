package piecewriter

import (
	"crypto/sha1"
	"hash"
	"sync"

	"github.com/MannyMor112/TorrentClient/internal/bufferpool"
	"github.com/MannyMor112/TorrentClient/internal/piece"
	"github.com/MannyMor112/TorrentClient/internal/semaphore"
	"github.com/rcrowley/go-metrics"
)

var sha1Pool = sync.Pool{
	New: func() any {
		return sha1.New()
	},
}

// PieceWriter writes the data in the buffer to disk.
type PieceWriter struct {
	Piece  *piece.Piece
	Source any
	Buffer bufferpool.Buffer

	HashOK bool
	Error  error
}

// New returns new PieceWriter for a given piece.
func New(p *piece.Piece, source any, buf bufferpool.Buffer) *PieceWriter {
	return &PieceWriter{
		Piece:  p,
		Source: source,
		Buffer: buf,
	}
}

// Run checks the hash, then writes the data in the buffer to the disk.
func (w *PieceWriter) Run(resultC chan *PieceWriter, closeC chan struct{}, writesPerSecond, writeBytesPerSecond metrics.Meter, sem *semaphore.Semaphore) {
	h := sha1Pool.Get().(hash.Hash)
	h.Reset()
	w.HashOK = w.Piece.VerifyHash(w.Buffer.Data, h)
	sha1Pool.Put(h)

	if w.HashOK {
		writesPerSecond.Mark(1)
		writeBytesPerSecond.Mark(int64(len(w.Buffer.Data)))
		sem.Wait()
		_, w.Error = w.Piece.Data.Write(w.Buffer.Data)
		sem.Signal()
	}
	select {
	case resultC <- w:
	case <-closeC:
	}
}
