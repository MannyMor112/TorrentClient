package bufferpool

import "sync"

// Pool is a wrapper around sync.Pool with a helper Release method on returned objects.
// Objects in the Pool are Buffers which are wrapper of a slice with a pointer to the Pool object.
type Pool struct {
	pool sync.Pool
}

// New returns a new Pool for Buffers of size buflen.
func New(buflen int) *Pool {
	return &Pool{
		pool: sync.Pool{
			New: func() any {
				b := make([]byte, buflen)
				return &b
			},
		},
	}
}

// Get returns a zeroed Buffer of length datalen from the pool. datalen must not exceed
// the buffer length given in New. Call Buffer.Release when done.
func (p *Pool) Get(datalen int) Buffer {
	buf := p.pool.Get().(*[]byte)
	b := Buffer{
		Data: (*buf)[:datalen],
		buf:  buf,
		pool: p,
	}
	clear(b.Data)
	return b
}

// GetDirty returns a Buffer of length datalen from the pool without clearing its contents.
// Use only when the caller overwrites every byte of Buffer.Data before reading.
func (p *Pool) GetDirty(datalen int) Buffer {
	buf := p.pool.Get().(*[]byte)
	return Buffer{
		Data: (*buf)[:datalen],
		buf:  buf,
		pool: p,
	}
}

// Buffer is a slice with a pointer to Pool.
type Buffer struct {
	Data []byte
	buf  *[]byte
	pool *Pool
}

// Release the Buffer and return it to the Pool.
func (b Buffer) Release() {
	// argument to Put should be pointer-like to avoid allocations
	b.pool.pool.Put(b.buf)
}
