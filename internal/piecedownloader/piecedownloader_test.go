package piecedownloader

import (
	"testing"

	"github.com/MannyMor112/TorrentClient/internal/bufferpool"
	"github.com/MannyMor112/TorrentClient/internal/filesection"
	"github.com/MannyMor112/TorrentClient/internal/peerprotocol"
	"github.com/MannyMor112/TorrentClient/internal/piece"
	"github.com/stretchr/testify/assert"
)

type Message = peerprotocol.RequestMessage

const blockSize = piece.BlockSize

type TestPeer struct {
	requested []Message
	canceled  []Message
}

func (p *TestPeer) RequestPiece(index, begin, length uint32) {
	msg := Message{
		Index:  index,
		Begin:  begin,
		Length: length,
	}
	p.requested = append(p.requested, msg)
}

func (p *TestPeer) CancelPiece(index, begin, length uint32) {
	msg := Message{
		Index:  index,
		Begin:  begin,
		Length: length,
	}
	p.canceled = append(p.canceled, msg)
}

func (p *TestPeer) EnabledFast() bool { return false }

func TestPieceDownloader(t *testing.T) {
	bp := bufferpool.New(12 * blockSize)
	buf := bp.Get(10*blockSize + 42)
	pi := &piece.Piece{
		Index:  1,
		Length: 10*blockSize + 42,
		Data: []filesection.FileSection{
			{
				Length: 9*blockSize + 21,
			},
			{
				Length:  blockSize + 21,
				Padding: true,
			},
		},
	}
	pe := &TestPeer{}
	d := New(pi, pe, false, buf)
	assert.Equal(t, 10, d.remainingCount())
	assert.Equal(t, 0, d.pendingCount)
	assert.Equal(t, 0, d.doneCount)
	assert.False(t, d.Done())

	d.RequestBlocks(4)
	assert.Equal(t, 6, d.remainingCount())
	assert.Equal(t, 4, d.pendingCount)
	assert.Equal(t, 0, d.doneCount)
	assert.False(t, d.Done())
	assert.Equal(t, []Message{
		{Index: 1, Begin: 0 * blockSize, Length: blockSize},
		{Index: 1, Begin: 1 * blockSize, Length: blockSize},
		{Index: 1, Begin: 2 * blockSize, Length: blockSize},
		{Index: 1, Begin: 3 * blockSize, Length: blockSize},
	}, pe.requested)

	d.RequestBlocks(4)
	assert.Equal(t, 6, d.remainingCount())
	assert.Equal(t, 4, d.pendingCount)
	assert.Equal(t, 0, d.doneCount)
	assert.False(t, d.Done())
	assert.Equal(t, []Message{
		{Index: 1, Begin: 0 * blockSize, Length: blockSize},
		{Index: 1, Begin: 1 * blockSize, Length: blockSize},
		{Index: 1, Begin: 2 * blockSize, Length: blockSize},
		{Index: 1, Begin: 3 * blockSize, Length: blockSize},
	}, pe.requested)

	assert.Nil(t, d.GotBlock(0, make([]byte, blockSize)))
	assert.Equal(t, 4, len(pe.requested))
	assert.Equal(t, 6, d.remainingCount())
	assert.Equal(t, 3, d.pendingCount)
	assert.Equal(t, 1, d.doneCount)
	assert.False(t, d.Done())

	d.RequestBlocks(4)
	assert.Equal(t, 5, d.remainingCount())
	assert.Equal(t, 4, d.pendingCount)
	assert.Equal(t, 1, d.doneCount)
	assert.False(t, d.Done())
	assert.Equal(t, []Message{
		{Index: 1, Begin: 0 * blockSize, Length: blockSize},
		{Index: 1, Begin: 1 * blockSize, Length: blockSize},
		{Index: 1, Begin: 2 * blockSize, Length: blockSize},
		{Index: 1, Begin: 3 * blockSize, Length: blockSize},
		{Index: 1, Begin: 4 * blockSize, Length: blockSize},
	}, pe.requested)

	assert.Nil(t, d.GotBlock(1*blockSize, make([]byte, blockSize)))
	assert.Nil(t, d.GotBlock(2*blockSize, make([]byte, blockSize)))
	assert.Nil(t, d.GotBlock(3*blockSize, make([]byte, blockSize)))
	assert.Nil(t, d.GotBlock(4*blockSize, make([]byte, blockSize)))
	assert.Equal(t, 5, d.remainingCount())
	assert.Equal(t, 0, d.pendingCount)
	assert.Equal(t, 5, d.doneCount)
	assert.False(t, d.Done())

	d.RequestBlocks(4)
	assert.Equal(t, 1, d.remainingCount())
	assert.Equal(t, 4, d.pendingCount)
	assert.Equal(t, 5, d.doneCount)
	assert.False(t, d.Done())
	assert.Equal(t, []Message{
		{Index: 1, Begin: 0 * blockSize, Length: blockSize},
		{Index: 1, Begin: 1 * blockSize, Length: blockSize},
		{Index: 1, Begin: 2 * blockSize, Length: blockSize},
		{Index: 1, Begin: 3 * blockSize, Length: blockSize},
		{Index: 1, Begin: 4 * blockSize, Length: blockSize},
		{Index: 1, Begin: 5 * blockSize, Length: blockSize},
		{Index: 1, Begin: 6 * blockSize, Length: blockSize},
		{Index: 1, Begin: 7 * blockSize, Length: blockSize},
		{Index: 1, Begin: 8 * blockSize, Length: blockSize},
	}, pe.requested)

	assert.Nil(t, d.GotBlock(5*blockSize, make([]byte, blockSize)))
	assert.Equal(t, 1, d.remainingCount())
	assert.Equal(t, 3, d.pendingCount)
	assert.Equal(t, 6, d.doneCount)
	assert.False(t, d.Done())

	d.Choked()
	assert.Equal(t, 4, d.remainingCount())
	assert.Equal(t, 0, d.pendingCount)
	assert.Equal(t, 6, d.doneCount)
	assert.False(t, d.Done())

	d.RequestBlocks(99)
	assert.Nil(t, d.GotBlock(6*blockSize, make([]byte, blockSize)))
	assert.Nil(t, d.GotBlock(7*blockSize, make([]byte, blockSize)))
	assert.Nil(t, d.GotBlock(8*blockSize, make([]byte, blockSize)))
	assert.Nil(t, d.GotBlock(9*blockSize, make([]byte, 21)))
	assert.Equal(t, 0, d.remainingCount())
	assert.Equal(t, 0, d.pendingCount)
	assert.Equal(t, 10, d.doneCount)
	assert.True(t, d.Done())
}

func TestPieceDownloaderErrorsRejectCancelAndMidPadding(t *testing.T) {
	bp := bufferpool.New(4 * blockSize)
	buf := bp.Get(2*blockSize + 100)
	defer buf.Release()

	// Mid-piece padding shifts the final data block's Begin past blockSize+100.
	pi := &piece.Piece{
		Index:  2,
		Length: 2*blockSize + 100,
		Data: []filesection.FileSection{
			{Length: 100},
			{Length: blockSize, Padding: true},
			{Length: blockSize},
		},
	}
	pe := &TestPeer{}
	d := New(pi, pe, false, buf)
	d.RequestBlocks(1)
	assert.Equal(t, []Message{{Index: 2, Begin: 0, Length: 100}}, pe.requested)

	// Invalid offset/length
	assert.ErrorIs(t, d.GotBlock(0, make([]byte, 50)), ErrBlockInvalid)
	assert.ErrorIs(t, d.GotBlock(12345, make([]byte, 100)), ErrBlockInvalid)

	// Unrequested block via binary-search fallback path (begin = blockSize+100)
	assert.ErrorIs(t, d.GotBlock(blockSize+100, make([]byte, blockSize)), ErrBlockNotRequested)
	assert.ErrorIs(t, d.GotBlock(blockSize+100, make([]byte, blockSize)), ErrBlockDuplicate)

	// Reject & re-request block 0
	assert.False(t, d.Rejected(0, 999))
	assert.True(t, d.Rejected(0, 100))
	assert.Equal(t, 0, d.pendingCount)
	d.RequestBlocks(4)
	assert.Equal(t, 1, d.pendingCount)
	d.CancelPending()
	assert.Equal(t, []Message{{Index: 2, Begin: 0, Length: 100}}, pe.canceled)
	assert.Nil(t, d.GotBlock(0, make([]byte, 100)))
	assert.True(t, d.Done())
}
