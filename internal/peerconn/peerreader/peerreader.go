package peerreader

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/MannyMor112/TorrentClient/internal/bufferpool"
	"github.com/MannyMor112/TorrentClient/internal/logger"
	"github.com/MannyMor112/TorrentClient/internal/peerprotocol"
	"github.com/MannyMor112/TorrentClient/internal/piece"
	"github.com/MannyMor112/TorrentClient/internal/ratelimiter"
)

const (
	// MaxBlockSize allowed in "request" messages.
	MaxBlockSize = 16 * 1024
	// time to wait for a message. peer must send keep-alive messages to keep connection alive.
	readTimeout = 2 * time.Minute
	// buffered reader size to batch TCP reads across multiple wire frames.
	readBufferSize = 32 * 1024
)

var blockPool = bufferpool.New(piece.BlockSize)

// PeerReader is used for reading and parsing messages from a net.Conn.
type PeerReader struct {
	conn         net.Conn
	r            *bufio.Reader
	log          logger.Logger
	pieceTimeout time.Duration
	maxMsgSize   int
	bucket       *ratelimiter.Limiter
	waitTimer    *time.Timer
	messages     chan any
	stopC        chan struct{}
	doneC        chan struct{}
}

// New returns a new PeerReader by wrapping a net.Conn.
// maxMsgSize is the largest message length accepted from the peer; larger
// messages are rejected before allocating a buffer for them.
func New(conn net.Conn, l logger.Logger, pieceTimeout time.Duration, maxMsgSize int, b *ratelimiter.Limiter) *PeerReader {
	return &PeerReader{
		conn:         conn,
		r:            bufio.NewReaderSize(conn, readBufferSize),
		log:          l,
		pieceTimeout: pieceTimeout,
		maxMsgSize:   maxMsgSize,
		bucket:       b,
		messages:     make(chan any),
		stopC:        make(chan struct{}),
		doneC:        make(chan struct{}),
	}
}

// Messages returns a channel. All messages read by this PeerReader is sent to this channel.
func (p *PeerReader) Messages() <-chan any {
	return p.messages
}

// Stop the read loop.
func (p *PeerReader) Stop() {
	close(p.stopC)
}

// Done returns a channel that is closed when the read loop exists.
func (p *PeerReader) Done() chan struct{} {
	return p.doneC
}

// Run the read loop.
func (p *PeerReader) Run() {
	defer close(p.doneC)
	defer func() {
		if p.waitTimer != nil {
			p.waitTimer.Stop()
		}
	}()

	var err error
	defer func() {
		if err == nil {
			return
		} else if err == io.EOF { // peer closed the connection
			return
		} else if err == io.ErrUnexpectedEOF {
			return
		} else if err == errStoppedWhileWaitingBucket {
			return
		} else if _, ok := err.(*net.OpError); ok {
			return
		}
		select {
		case <-p.stopC: // don't log error if peer is stopped
		default:
			if _, ok := err.(*blockSizeError); ok {
				p.log.Debug(err)
			} else {
				p.log.Error(err)
			}
		}
	}()

	var hdr [17]byte
	var lastDeadlineSet time.Time
	needDeadlineReset := true

	for {
		now := time.Now()
		if needDeadlineReset || now.Sub(lastDeadlineSet) > readTimeout/4 {
			err = p.conn.SetReadDeadline(now.Add(readTimeout))
			if err != nil {
				return
			}
			lastDeadlineSet = now
			needDeadlineReset = false
		}

		_, err = io.ReadFull(p.r, hdr[:4])
		if err != nil {
			return
		}
		length := binary.BigEndian.Uint32(hdr[:4])

		if length == 0 { // keep-alive message
			p.log.Debug("Received message of type \"keep alive\"")
			continue
		}

		var idByte byte
		idByte, err = p.r.ReadByte()
		if err != nil {
			return
		}
		id := peerprotocol.MessageID(idByte)
		length--

		// Reject oversized messages before allocating a buffer for them. The
		// remaining variable-length messages (bitfield, extension) size a buffer
		// directly from this attacker-controlled length, so without this an
		// untrusted peer could force an arbitrarily large allocation.
		if int64(length) > int64(p.maxMsgSize) {
			err = fmt.Errorf("received message larger than allowed (%d > %d)", length, p.maxMsgSize)
			return
		}

		var msg any

		switch id {
		case peerprotocol.Choke:
			p.log.Debug("Received Choke")
			msg = peerprotocol.ChokeMessage{}
		case peerprotocol.Unchoke:
			p.log.Debug("Received Unchoke")
			msg = peerprotocol.UnchokeMessage{}
		case peerprotocol.Interested:
			p.log.Debug("Received Interested")
			msg = peerprotocol.InterestedMessage{}
		case peerprotocol.NotInterested:
			p.log.Debug("Received NotInterested")
			msg = peerprotocol.NotInterestedMessage{}
		case peerprotocol.Have:
			_, err = io.ReadFull(p.r, hdr[:4])
			if err != nil {
				return
			}
			msg = peerprotocol.HaveMessage{
				Index: binary.BigEndian.Uint32(hdr[:4]),
			}
		case peerprotocol.Bitfield:
			var bm peerprotocol.BitfieldMessage
			bm.Data = make([]byte, length)
			_, err = io.ReadFull(p.r, bm.Data)
			if err != nil {
				return
			}
			msg = bm
		case peerprotocol.Request:
			_, err = io.ReadFull(p.r, hdr[:12])
			if err != nil {
				return
			}
			rm := peerprotocol.RequestMessage{
				Index:  binary.BigEndian.Uint32(hdr[0:4]),
				Begin:  binary.BigEndian.Uint32(hdr[4:8]),
				Length: binary.BigEndian.Uint32(hdr[8:12]),
			}
			if rm.Length > MaxBlockSize {
				err = &blockSizeError{
					messageID:  id,
					got:        rm.Length,
					allowedMax: MaxBlockSize,
				}
				return
			}
			msg = rm
		case peerprotocol.Reject:
			_, err = io.ReadFull(p.r, hdr[:12])
			if err != nil {
				return
			}
			rm := peerprotocol.RejectMessage{
				RequestMessage: peerprotocol.RequestMessage{
					Index:  binary.BigEndian.Uint32(hdr[0:4]),
					Begin:  binary.BigEndian.Uint32(hdr[4:8]),
					Length: binary.BigEndian.Uint32(hdr[8:12]),
				},
			}
			p.log.Debugf("Received Reject: %+v", rm)
			msg = rm
		case peerprotocol.Cancel:
			_, err = io.ReadFull(p.r, hdr[:12])
			if err != nil {
				return
			}
			msg = peerprotocol.CancelMessage{
				RequestMessage: peerprotocol.RequestMessage{
					Index:  binary.BigEndian.Uint32(hdr[0:4]),
					Begin:  binary.BigEndian.Uint32(hdr[4:8]),
					Length: binary.BigEndian.Uint32(hdr[8:12]),
				},
			}
		case peerprotocol.Piece:
			_, err = io.ReadFull(p.r, hdr[:8])
			if err != nil {
				return
			}
			pm := peerprotocol.PieceMessage{
				Index: binary.BigEndian.Uint32(hdr[0:4]),
				Begin: binary.BigEndian.Uint32(hdr[4:8]),
			}
			length -= 8
			if length > piece.BlockSize {
				err = &blockSizeError{
					messageID:  id,
					got:        length,
					allowedMax: piece.BlockSize,
				}
				return
			}
			var buf bufferpool.Buffer
			buf, err = p.readPiece(length)
			needDeadlineReset = true
			if err != nil {
				return
			}
			msg = Piece{PieceMessage: pm, Buffer: buf}
		case peerprotocol.HaveAll:
			msg = peerprotocol.HaveAllMessage{}
		case peerprotocol.HaveNone:
			msg = peerprotocol.HaveNoneMessage{}
		case peerprotocol.AllowedFast:
			_, err = io.ReadFull(p.r, hdr[:4])
			if err != nil {
				return
			}
			msg = peerprotocol.AllowedFastMessage{
				HaveMessage: peerprotocol.HaveMessage{
					Index: binary.BigEndian.Uint32(hdr[:4]),
				},
			}
		case peerprotocol.Port:
			_, err = io.ReadFull(p.r, hdr[:2])
			if err != nil {
				return
			}
			msg = peerprotocol.PortMessage{
				Port: binary.BigEndian.Uint16(hdr[:2]),
			}
		case peerprotocol.Extension:
			buf := make([]byte, length)
			_, err = io.ReadFull(p.r, buf)
			if err != nil {
				return
			}
			var em peerprotocol.ExtensionMessage
			err = em.UnmarshalBinary(buf)
			if err != nil {
				return
			}
			msg = em.Payload
		default:
			p.log.Debugf("unhandled message type: %s", id)
			p.log.Debugln("Discarding", length, "bytes...")
			_, err = io.CopyN(io.Discard, p.r, int64(length))
			if err != nil {
				return
			}
			continue
		}
		if msg == nil {
			panic("msg unset")
		}
		select {
		case p.messages <- msg:
		case <-p.stopC:
			return
		}
	}
}

func (p *PeerReader) waitRateLimit(d time.Duration) error {
	if p.waitTimer == nil {
		p.waitTimer = time.NewTimer(d)
	} else {
		if !p.waitTimer.Stop() {
			select {
			case <-p.waitTimer.C:
			default:
			}
		}
		p.waitTimer.Reset(d)
	}
	select {
	case <-p.waitTimer.C:
		return nil
	case <-p.stopC:
		return errStoppedWhileWaitingBucket
	}
}

func (p *PeerReader) readPiece(length uint32) (buf bufferpool.Buffer, err error) {
	buf = blockPool.GetDirty(int(length))
	defer func() {
		if err != nil {
			buf.Release()
		}
	}()

	var n, m int
	for {
		if p.bucket != nil {
			if d := p.bucket.Take(int64(length)); d > 0 {
				if err = p.waitRateLimit(d); err != nil {
					return
				}
			}
		}

		err = p.conn.SetReadDeadline(time.Now().Add(p.pieceTimeout))
		if err != nil {
			return
		}
		n, err = io.ReadFull(p.r, buf.Data[m:])
		if err != nil {
			if nerr, ok := err.(net.Error); ok && nerr.Timeout() {
				// Peer didn't send the full block in allowed time.
				if n > 0 {
					// Some bytes received, peer appears to be slow, keep receiving the rest.
					m += n
					continue
				}
				// Disconnect if no bytes received.
				return
			}
			// Error other than timeout
			return
		}
		// Received full block.
		return
	}
}

var errStoppedWhileWaitingBucket = errors.New("peer reader stopped while waiting for bucket")

type blockSizeError struct {
	messageID  peerprotocol.MessageID
	got        uint32
	allowedMax uint32
}

func (e *blockSizeError) Error() string {
	return fmt.Sprintf("received %s message with block size larger than allowed (%d > %d)", e.messageID, e.got, e.allowedMax)
}
