package piecepicker

import (
	"testing"

	"github.com/MannyMor112/TorrentClient/internal/bitfield"
	"github.com/MannyMor112/TorrentClient/internal/filesection"
	"github.com/MannyMor112/TorrentClient/internal/peer"
	"github.com/MannyMor112/TorrentClient/internal/piece"
)

func setupPickerBench(numPieces, numPeers int) (*PiecePicker, []*peer.Peer) {
	pieces := make([]piece.Piece, numPieces)
	for i := range pieces {
		pieces[i] = piece.Piece{
			Index:  uint32(i),
			Length: 16 * 1024,
			Data:   filesection.Piece{{Name: "bench.bin", Offset: int64(i) * 16 * 1024, Length: 16 * 1024}},
		}
	}
	pp := New(pieces, 2, nil, false)
	peers := make([]*peer.Peer, numPeers)
	for p := range peers {
		pe := &peer.Peer{
			ID:       [20]byte{byte(p), byte(p >> 8)},
			Bitfield: bitfield.New(uint32(numPieces)),
		}
		peers[p] = pe
		// Give each peer a distinct availability pattern so buckets/rarity vary realistically.
		for i := 0; i < numPieces; i++ {
			if (i+p)%3 != 0 || p == 0 {
				pp.HandleHave(pe, uint32(i))
			}
		}
	}
	return pp, peers
}

func BenchmarkPickRarest(b *testing.B) {
	const numPieces = 16384
	const numPeers = 64
	pp, peers := setupPickerBench(numPieces, numPeers)
	pe := peers[0]

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pi, _ := pp.PickFor(pe)
		if pi == nil {
			b.Fatal("expected a piece")
		}
		pp.HandleCancelDownload(pe, pi.Index)
	}
}

func BenchmarkHandleDisconnect(b *testing.B) {
	const numPieces = 16384
	const numPeers = 64
	pp, peers := setupPickerBench(numPieces, numPeers)
	target := peers[0]

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pp.HandleDisconnect(target)
		b.StopTimer()
		for j := uint32(0); j < numPieces; j++ {
			pp.HandleHave(target, j)
		}
		b.StartTimer()
	}
}
