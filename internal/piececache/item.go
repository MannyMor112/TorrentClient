package piececache

import (
	"sync"
	"sync/atomic"
)

type item struct {
	key              string
	value            []byte
	loaded           bool
	err              error
	lastAccessedNano atomic.Int64
	prev             *item
	next             *item
	inList           bool
	sync.Mutex
}
