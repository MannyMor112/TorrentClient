package verifier

import (
	"crypto/sha1"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/MannyMor112/TorrentClient/internal/bitfield"
	"github.com/MannyMor112/TorrentClient/internal/piece"
	"github.com/MannyMor112/TorrentClient/storage"
)

// Verifier verifies the pieces on disk.
type Verifier struct {
	Bitfield *bitfield.Bitfield
	Error    error

	closeC chan struct{}
	doneC  chan struct{}
}

// Progress information about the verification.
type Progress struct {
	Checked uint32
}

// New returns a new Verifier.
func New() *Verifier {
	return &Verifier{
		closeC: make(chan struct{}),
		doneC:  make(chan struct{}),
	}
}

// Close the verifier.
func (v *Verifier) Close() {
	close(v.closeC)
	<-v.doneC
}

// Run and verify all pieces of the torrent using a bounded worker pool.
func (v *Verifier) Run(pieces []piece.Piece, progressC chan Progress, resultC chan *Verifier) {
	defer close(v.doneC)

	defer func() {
		select {
		case resultC <- v:
		case <-v.closeC:
		}
	}()

	v.Bitfield = bitfield.New(uint32(len(pieces)))
	if len(pieces) == 0 {
		return
	}

	var maxLen uint32
	for i := range pieces {
		if pieces[i].Length > maxLen {
			maxLen = pieces[i].Length
		}
	}

	workers := min(max(runtime.NumCPU(), 1), 4)
	workers = min(workers, len(pieces))

	var nextIdx atomic.Uint32
	var checked atomic.Uint32
	var mu sync.Mutex
	stopWorkers := make(chan struct{})
	var stopOnce sync.Once
	abort := func(err error) {
		mu.Lock()
		if v.Error == nil {
			v.Error = err
		}
		mu.Unlock()
		stopOnce.Do(func() { close(stopWorkers) })
	}

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			buf := make([]byte, maxLen)
			hash := sha1.New()
			for {
				select {
				case <-v.closeC:
					return
				case <-stopWorkers:
					return
				default:
				}

				idx := nextIdx.Add(1) - 1
				if int(idx) >= len(pieces) {
					return
				}
				p := &pieces[idx]
				b := buf[:p.Length]
				_, err := p.Data.ReadAt(b, 0)
				if err != nil && !errors.Is(err, storage.ErrNotWritten) {
					abort(err)
					return
				}
				if err == nil && p.VerifyHash(b, hash) {
					mu.Lock()
					v.Bitfield.Set(p.Index)
					mu.Unlock()
				}
				hash.Reset()

				select {
				case progressC <- Progress{Checked: checked.Add(1)}:
				case <-v.closeC:
					return
				case <-stopWorkers:
					return
				}
			}
		}()
	}
	wg.Wait()
}
