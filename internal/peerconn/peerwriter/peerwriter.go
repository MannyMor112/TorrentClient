package peerwriter

import (
	"bytes"
	"container/list"
	"encoding/binary"
	"io"
	"net"
	"slices"
	"time"

	"github.com/MannyMor112/TorrentClient/internal/logger"
	"github.com/MannyMor112/TorrentClient/internal/peerprotocol"
	"github.com/MannyMor112/TorrentClient/internal/ratelimiter"
)

const (
	keepAlivePeriod    = 2 * time.Minute
	writeCoalesceLimit = 32 * 1024
	maxServedRequests  = 131072
)

// PeerWriter is responsible for writing BitTorrent protocol messages to the peer connection.
type PeerWriter struct {
	conn                  net.Conn
	queueC                chan peerprotocol.Message
	cancelC               chan peerprotocol.CancelMessage
	writeQueue            *list.List
	queuedPieces          map[peerprotocol.RequestMessage][]*list.Element
	maxQueuedRequests     int
	fastEnabled           bool
	currentQueuedRequests int
	writeC                chan peerprotocol.Message
	messages              chan any
	servedRequests        map[peerprotocol.RequestMessage]struct{}
	bucket                *ratelimiter.Limiter
	log                   logger.Logger
	stopC                 chan struct{}
	doneC                 chan struct{}
}

// New returns a new PeerWriter by wrapping a net.Conn.
func New(conn net.Conn, l logger.Logger, maxQueuedRequests int, fastEnabled bool, b *ratelimiter.Limiter) *PeerWriter {
	return &PeerWriter{
		conn:              conn,
		queueC:            make(chan peerprotocol.Message),
		cancelC:           make(chan peerprotocol.CancelMessage),
		writeQueue:        list.New(),
		queuedPieces:      make(map[peerprotocol.RequestMessage][]*list.Element),
		maxQueuedRequests: maxQueuedRequests,
		fastEnabled:       fastEnabled,
		writeC:            make(chan peerprotocol.Message),
		messages:          make(chan any),
		servedRequests:    make(map[peerprotocol.RequestMessage]struct{}),
		bucket:            b,
		log:               l,
		stopC:             make(chan struct{}),
		doneC:             make(chan struct{}),
	}
}

// Messages returns a channel. Various events from the writer are sent to this channel.
func (p *PeerWriter) Messages() <-chan any {
	return p.messages
}

// SendMessage is used to send a protocol message to the Peer.
func (p *PeerWriter) SendMessage(msg peerprotocol.Message) {
	select {
	case p.queueC <- msg:
	case <-p.doneC:
	}
}

// SendPiece is used to send a "piece" message to the Peer.
// Data is not read when the method is called.
// Data is read by the run loop when writing the piece message.
func (p *PeerWriter) SendPiece(msg peerprotocol.RequestMessage, pi io.ReaderAt) {
	m := Piece{Data: pi, RequestMessage: msg}
	select {
	case p.queueC <- m:
	case <-p.doneC:
	}
}

// CancelRequest cancels the previously received "request" message.
func (p *PeerWriter) CancelRequest(msg peerprotocol.CancelMessage) {
	select {
	case p.cancelC <- msg:
	case <-p.doneC:
	}
}

// Stop the writer loop.
func (p *PeerWriter) Stop() {
	close(p.stopC)
}

// Done returns a channel that is closed when run loop exists.
func (p *PeerWriter) Done() chan struct{} {
	return p.doneC
}

// Run the writer loop.
func (p *PeerWriter) Run() {
	defer close(p.doneC)

	go p.messageWriter()

	for {
		var (
			e      *list.Element
			msg    peerprotocol.Message
			writeC chan peerprotocol.Message
		)
		if p.writeQueue.Len() > 0 {
			e = p.writeQueue.Front()
			msg = e.Value.(peerprotocol.Message)
			writeC = p.writeC
		}
		select {
		case msg = <-p.queueC:
			p.queueMessage(msg)
		case writeC <- msg:
			p.writeQueue.Remove(e)
			if pi, ok := msg.(Piece); ok {
				p.currentQueuedRequests--
				p.removeQueuedPieceElem(pi.RequestMessage, e)
			}
		case cm := <-p.cancelC:
			p.cancelRequest(cm)
		case <-p.stopC:
			return
		}
	}
}

func (p *PeerWriter) removeQueuedPieceElem(req peerprotocol.RequestMessage, e *list.Element) {
	elems := p.queuedPieces[req]
	for i, el := range elems {
		if el == e {
			if len(elems) == 1 {
				delete(p.queuedPieces, req)
			} else {
				p.queuedPieces[req] = append(elems[:i], elems[i+1:]...)
			}
			return
		}
	}
}

func (p *PeerWriter) queueMessage(msg peerprotocol.Message) {
	var isPiece bool
	var req peerprotocol.RequestMessage
	switch msg2 := msg.(type) {
	case peerprotocol.ChokeMessage:
		p.cancelQueuedPieceMessages()
	case Piece:
		// Reject request if peer queued too many requests
		if p.currentQueuedRequests >= p.maxQueuedRequests {
			if !p.fastEnabled {
				// Drop message silently
				return
			}
			// break leaves the switch, so the reject is queued below.
			msg = peerprotocol.RejectMessage{RequestMessage: msg2.RequestMessage}
			break
		}
		p.currentQueuedRequests++
		isPiece = true
		req = msg2.RequestMessage
	}
	e := p.writeQueue.PushBack(msg)
	if isPiece {
		p.queuedPieces[req] = append(p.queuedPieces[req], e)
	}
}

func (p *PeerWriter) cancelQueuedPieceMessages() {
	var next *list.Element
	for e := p.writeQueue.Front(); e != nil; e = next {
		next = e.Next()
		if _, ok := e.Value.(Piece); ok {
			p.writeQueue.Remove(e)
			p.currentQueuedRequests--
		}
	}
	clear(p.queuedPieces)
}

func (p *PeerWriter) cancelRequest(cm peerprotocol.CancelMessage) {
	elems := p.queuedPieces[cm.RequestMessage]
	if len(elems) == 0 {
		return
	}
	e := elems[0]
	p.writeQueue.Remove(e)
	p.currentQueuedRequests--
	if len(elems) == 1 {
		delete(p.queuedPieces, cm.RequestMessage)
	} else {
		p.queuedPieces[cm.RequestMessage] = elems[1:]
	}
}

func (p *PeerWriter) messageWriter() {
	defer p.conn.Close()

	// Disable write deadline that is previously set by handshaker.
	err := p.conn.SetWriteDeadline(time.Time{})
	if _, ok := err.(*net.OpError); ok {
		p.log.Debugln("cannot set deadline:", err)
		return
	}
	if err != nil {
		p.log.Error(err)
		return
	}

	keepAliveTicker := time.NewTicker(keepAlivePeriod / 2)
	defer keepAliveTicker.Stop()

	var waitTimer *time.Timer
	defer func() {
		if waitTimer != nil {
			waitTimer.Stop()
		}
	}()

	outBuf := make([]byte, 0, writeCoalesceLimit)
	var extBuf bytes.Buffer

	for {
		select {
		case msg := <-p.writeC:
			outBuf = outBuf[:0]
			var uploadedBytes uint32
			var rateWait time.Duration

			for {
				// Reject duplicate requests
				if pi, ok := msg.(Piece); ok {
					if _, ok = p.servedRequests[pi.RequestMessage]; ok {
						msg = peerprotocol.RejectMessage{RequestMessage: pi.RequestMessage}
					} else {
						if len(p.servedRequests) >= maxServedRequests {
							clear(p.servedRequests)
						}
						p.servedRequests[pi.RequestMessage] = struct{}{}
					}
				}

				prevLen := len(outBuf)
				outBuf, err = appendMessageFrame(outBuf, msg, &extBuf)
				if err != nil {
					select {
					case <-p.stopC:
						return
					default:
					}
					p.log.Errorf("cannot serialize message [%v]: %s", msg.ID(), err.Error())
					return
				}

				if pi, ok := msg.(Piece); ok {
					frameLen := len(outBuf) - prevLen
					if p.bucket != nil {
						if d := p.bucket.Take(int64(frameLen)); d > 0 {
							if prevLen > 0 {
								if !p.writeBatch(outBuf[:prevLen], uploadedBytes, msg.ID()) {
									return
								}
								copy(outBuf, outBuf[prevLen:])
								outBuf = outBuf[:frameLen]
								uploadedBytes = 0
							}
							uploadedBytes += pi.Length
							rateWait = d
							break
						}
					}
					uploadedBytes += pi.Length
				}

				if len(outBuf) >= writeCoalesceLimit {
					break
				}
				select {
				case nextMsg := <-p.writeC:
					msg = nextMsg
				default:
					goto flush
				}
			}

		flush:
			if rateWait > 0 {
				if !waitForRateLimit(&waitTimer, rateWait, p.stopC) {
					return
				}
			}
			if !p.writeBatch(outBuf, uploadedBytes, peerprotocol.Piece) {
				return
			}
			if cap(outBuf) > 64*1024 {
				outBuf = make([]byte, 0, writeCoalesceLimit)
			}
		case <-keepAliveTicker.C:
			_, err := p.conn.Write([]byte{0, 0, 0, 0})
			if _, ok := err.(*net.OpError); ok {
				p.log.Debugf("cannot write keepalive message: %s", err.Error())
				return
			}
			if err != nil {
				p.log.Errorf("cannot write keepalive message: %s", err.Error())
				return
			}
		case <-p.stopC:
			return
		}
	}
}

func appendMessageFrame(outBuf []byte, msg peerprotocol.Message, extBuf *bytes.Buffer) ([]byte, error) {
	start := len(outBuf)
	outBuf = append(outBuf, 0, 0, 0, 0, 0)

	switch m := msg.(type) {
	case io.WriterTo:
		extBuf.Reset()
		if _, err := m.WriteTo(extBuf); err != nil {
			return nil, err
		}
		outBuf = append(outBuf, extBuf.Bytes()...)
	case Piece:
		need := 8 + int(m.Length)
		outBuf = slices.Grow(outBuf, need)
		dst := outBuf[start+5 : start+5+need]
		n, err := m.Read(dst)
		if err != nil && err != io.EOF {
			return nil, err
		}
		outBuf = outBuf[:start+5+n]
	default:
		var scratch [64]byte
		for {
			n, err := m.Read(scratch[:])
			if n > 0 {
				outBuf = append(outBuf, scratch[:n]...)
			}
			if err == io.EOF || n == 0 {
				break
			}
			if err != nil {
				return nil, err
			}
		}
	}

	payloadLen := len(outBuf) - (start + 5)
	binary.BigEndian.PutUint32(outBuf[start:start+4], uint32(1+payloadLen))
	outBuf[start+4] = uint8(msg.ID())
	return outBuf, nil
}

func waitForRateLimit(timer **time.Timer, d time.Duration, stopC chan struct{}) bool {
	if *timer == nil {
		*timer = time.NewTimer(d)
	} else {
		if !(*timer).Stop() {
			select {
			case <-(*timer).C:
			default:
			}
		}
		(*timer).Reset(d)
	}
	select {
	case <-(*timer).C:
		return true
	case <-stopC:
		return false
	}
}

func (p *PeerWriter) countUploadBytes(n int) {
	n -= 13 // message + piece header
	if n < 0 {
		n = 0
	}
	p.reportUploadBytes(uint32(n))
}

func (p *PeerWriter) reportUploadBytes(uploaded uint32) bool {
	if uploaded > 0 {
		select {
		case p.messages <- BlockUploaded{Length: uploaded}:
		case <-p.stopC:
			return false
		}
	}
	return true
}

func (p *PeerWriter) writeBatch(data []byte, uploadedBytes uint32, lastID peerprotocol.MessageID) bool {
	_, err := p.conn.Write(data)
	if err == nil && !p.reportUploadBytes(uploadedBytes) {
		return false
	}
	if _, ok := err.(*net.OpError); ok {
		p.log.Debugf("cannot write message [%v]: %s", lastID, err.Error())
		return false
	}
	if err != nil {
		p.log.Errorf("cannot write message [%v]: %s", lastID, err.Error())
		return false
	}
	return true
}
