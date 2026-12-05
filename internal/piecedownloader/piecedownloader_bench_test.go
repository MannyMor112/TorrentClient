package piecedownloader

import (
	"testing"

	"github.com/MannyMor112/TorrentClient/internal/bufferpool"
	"github.com/MannyMor112/TorrentClient/internal/filesection"
	"github.com/MannyMor112/TorrentClient/internal/piece"
)

type benchPeer struct{}

func (benchPeer) RequestPiece(uint32, uint32, uint32) {}
func (benchPeer) CancelPiece(uint32, uint32, uint32)  {}
func (benchPeer) EnabledFast() bool                   { return false }

func BenchmarkPieceDownloaderLifecycle(b *testing.B) {
	const pieceLen = 2 * 1024 * 1024 // 128 x 16 KiB blocks
	pool := bufferpool.New(pieceLen)
	pi := &piece.Piece{
		Index:  0,
		Length: pieceLen,
		Data:   filesection.Piece{{Name: "bench.bin", Offset: 0, Length: pieceLen}},
	}
	blockData := make([]byte, piece.BlockSize)
	pe := benchPeer{}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := pool.Get(pieceLen)
		d := New(pi, pe, false, buf)
		d.RequestBlocks(64)
		for begin := uint32(0); begin < pieceLen; begin += piece.BlockSize {
			if err := d.GotBlock(begin, blockData); err != nil {
				b.Fatal(err)
			}
			if !d.Done() {
				d.RequestBlocks(64)
			}
		}
		if !d.Done() {
			b.Fatal("expected piece downloader to be done")
		}
		buf.Release()
	}
}
