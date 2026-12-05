package verifier_test

import (
	"crypto/sha1"
	"testing"

	"github.com/MannyMor112/TorrentClient/internal/piece"
	"github.com/MannyMor112/TorrentClient/internal/verifier"
)

func BenchmarkVerifierRun(b *testing.B) {
	const numPieces = 64
	const pieceSize = 256 * 1024

	data := make([]byte, pieceSize)
	for i := range data {
		data[i] = byte(i * 31)
	}
	sum := sha1.Sum(data)

	pieces := make([]piece.Piece, numPieces)
	for i := range pieces {
		pieces[i] = newPiece(uint32(i), data, sum[:])
	}

	b.SetBytes(numPieces * pieceSize)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := verifier.New()
		progressC := make(chan verifier.Progress, numPieces)
		resultC := make(chan *verifier.Verifier, 1)
		go v.Run(pieces, progressC, resultC)
		res := <-resultC
		if res.Error != nil {
			b.Fatal(res.Error)
		}
		if res.Bitfield.Count() != numPieces {
			b.Fatalf("expected %d verified pieces, got %d", numPieces, res.Bitfield.Count())
		}
	}
}
