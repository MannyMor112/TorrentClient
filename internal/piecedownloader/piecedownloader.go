package piecedownloader

import (
	"cmp"
	"errors"
	"slices"

	"github.com/MannyMor112/TorrentClient/internal/bufferpool"
	"github.com/MannyMor112/TorrentClient/internal/piece"
)

var (
	// ErrBlockDuplicate is returned from PieceDownloader.GotBlock method when the received block is already present.
	ErrBlockDuplicate = errors.New("received duplicate block")
	// ErrBlockNotRequested is returned from PieceDownloader.GotBlock method when the received block is not requested yet.
	ErrBlockNotRequested = errors.New("received not requested block")
	// ErrBlockInvalid is returned from PieceDownloader.GotBlock method when the received block is not in request list.
	ErrBlockInvalid = errors.New("received block is invalid")
)

const (
	blockRemaining uint8 = iota
	blockPending
	blockDone
)

// PieceDownloader downloads all blocks of a piece from a peer.
type PieceDownloader struct {
	Piece       *piece.Piece
	Peer        Peer
	AllowedFast bool
	Buffer      bufferpool.Buffer

	blocks       []piece.Block
	states       []uint8
	pendingCount int
	doneCount    int
	nextIdx      int
}

// Peer of a Torrent.
type Peer interface {
	RequestPiece(index, begin, length uint32)
	CancelPiece(index, begin, length uint32)
	EnabledFast() bool
}

// New returns a new PieceDownloader.
func New(pi *piece.Piece, pe Peer, allowedFast bool, buf bufferpool.Buffer) *PieceDownloader {
	blocks := pi.CalculateBlocks()
	return &PieceDownloader{
		Piece:       pi,
		Peer:        pe,
		AllowedFast: allowedFast,
		Buffer:      buf,
		blocks:      blocks,
		states:      make([]uint8, len(blocks)),
	}
}

func (d *PieceDownloader) remainingCount() int {
	return len(d.blocks) - d.pendingCount - d.doneCount
}

// Choked must be called when the peer has choked us. This will cancel pending requests.
func (d *PieceDownloader) Choked() {
	if d.AllowedFast {
		return
	}
	if d.Peer.EnabledFast() {
		// Peer will send cancel message for pending requests.
		return
	}
	for i, st := range d.states {
		if st == blockPending {
			d.states[i] = blockRemaining
			if i < d.nextIdx {
				d.nextIdx = i
			}
		}
	}
	d.pendingCount = 0
}

func (d *PieceDownloader) findBlock(begin, length uint32) int {
	idx := int(begin / piece.BlockSize)
	if idx < len(d.blocks) && d.blocks[idx].Begin == begin {
		if d.blocks[idx].Length == length {
			return idx
		}
		return -1
	}
	// Fallback for pieces containing BEP-47 padding files that shift block offsets.
	i, found := slices.BinarySearchFunc(d.blocks, begin, func(b piece.Block, target uint32) int {
		return cmp.Compare(b.Begin, target)
	})
	if found && d.blocks[i].Length == length {
		return i
	}
	return -1
}

// GotBlock must be called when a block is received from the peer.
func (d *PieceDownloader) GotBlock(begin uint32, data []byte) error {
	idx := d.findBlock(begin, uint32(len(data)))
	if idx < 0 {
		return ErrBlockInvalid
	}
	switch d.states[idx] {
	case blockDone:
		return ErrBlockDuplicate
	case blockPending:
		copy(d.Buffer.Data[begin:begin+uint32(len(data))], data)
		d.states[idx] = blockDone
		d.pendingCount--
		d.doneCount++
		return nil
	default:
		copy(d.Buffer.Data[begin:begin+uint32(len(data))], data)
		d.states[idx] = blockDone
		d.doneCount++
		// We got the block data although we didn't request it.
		// Data is still saved but error returned here to notify the caller about the issue.
		return ErrBlockNotRequested
	}
}

// Rejected must be called when the peer has rejected a piece request.
func (d *PieceDownloader) Rejected(begin, length uint32) bool {
	idx := d.findBlock(begin, length)
	if idx < 0 {
		return false
	}
	if d.states[idx] == blockPending {
		d.states[idx] = blockRemaining
		d.pendingCount--
		if idx < d.nextIdx {
			d.nextIdx = idx
		}
	}
	return true
}

// CancelPending is called to cancel pending requests to the peer.
// Must be called when remaining blocks are downloaded from another peer.
func (d *PieceDownloader) CancelPending() {
	if d.pendingCount == 0 {
		return
	}
	for i, st := range d.states {
		if st == blockPending {
			blk := d.blocks[i]
			d.Peer.CancelPiece(d.Piece.Index, blk.Begin, blk.Length)
		}
	}
}

// RequestBlocks is called to request remaining blocks of the piece up to `queueLength`.
func (d *PieceDownloader) RequestBlocks(queueLength int) {
	for d.pendingCount < queueLength && d.nextIdx < len(d.blocks) {
		idx := d.nextIdx
		d.nextIdx++
		if d.states[idx] != blockRemaining {
			continue
		}
		blk := d.blocks[idx]
		d.Peer.RequestPiece(d.Piece.Index, blk.Begin, blk.Length)
		d.states[idx] = blockPending
		d.pendingCount++
	}
}

// Done returns true if all blocks of the piece has been downloaded.
func (d *PieceDownloader) Done() bool {
	return d.doneCount == len(d.blocks)
}
