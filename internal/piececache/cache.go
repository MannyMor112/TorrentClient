package piececache

import (
	"sync"
	"time"

	"github.com/MannyMor112/TorrentClient/internal/semaphore"
	"github.com/rcrowley/go-metrics"
)

// Cache is an O(1) intrusive doubly-linked LRU piece cache of certain size.
// Items in the cache expire lazily and via a single periodic reaper after TTL.
type Cache struct {
	size, maxSize int64
	ttl           time.Duration
	items         map[string]*item
	head          *item // most recently used
	tail          *item // least recently used
	m             sync.RWMutex
	sem           *semaphore.Semaphore
	stopC         chan struct{}
	doneC         chan struct{}
	closeOnce     sync.Once

	NumCached      metrics.Meter
	NumTotal       metrics.Meter
	NumLoad        metrics.Meter
	NumLoadedBytes metrics.Meter
}

// Loader is a function that loads data from a piece.
type Loader func() ([]byte, error)

// New returns new Cache.
func New(maxSize int64, ttl time.Duration, parallelReads uint) *Cache {
	c := &Cache{
		maxSize:        maxSize,
		ttl:            ttl,
		items:          make(map[string]*item),
		sem:            semaphore.New(int(parallelReads)),
		stopC:          make(chan struct{}),
		doneC:          make(chan struct{}),
		NumCached:      metrics.NewMeter(),
		NumTotal:       metrics.NewMeter(),
		NumLoad:        metrics.NewMeter(),
		NumLoadedBytes: metrics.NewMeter(),
	}
	if ttl > 0 {
		interval := min(max(ttl/2, 10*time.Millisecond), 10*time.Second)
		go c.reapLoop(interval)
	} else {
		close(c.doneC)
	}
	return c
}

func (c *Cache) reapLoop(interval time.Duration) {
	defer close(c.doneC)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			now := time.Now().UnixNano()
			c.m.Lock()
			c.evictExpiredLocked(now)
			c.m.Unlock()
		case <-c.stopC:
			return
		}
	}
}

// Close the cache and release all resources. It stops the reaper goroutine,
// drops all cached items, and stops the metrics meters.
func (c *Cache) Close() {
	c.closeOnce.Do(func() {
		close(c.stopC)
		<-c.doneC
		c.Clear()
		c.NumCached.Stop()
		c.NumTotal.Stop()
		c.NumLoad.Stop()
		c.NumLoadedBytes.Stop()
	})
}

// Clear the cache. Drops all items in cache.
func (c *Cache) Clear() {
	c.m.Lock()
	for cur := c.head; cur != nil; {
		next := cur.next
		cur.prev = nil
		cur.next = nil
		cur.inList = false
		cur = next
	}
	clear(c.items)
	c.head = nil
	c.tail = nil
	c.size = 0
	c.m.Unlock()
}

// Len returns the number of items in the cache. Items may be in different sizes.
func (c *Cache) Len() int {
	now := time.Now().UnixNano()
	c.m.RLock()
	needEvict := c.tail != nil && c.isExpired(c.tail, now)
	n := len(c.items)
	c.m.RUnlock()
	if !needEvict {
		return n
	}
	c.m.Lock()
	c.evictExpiredLocked(now)
	n = len(c.items)
	c.m.Unlock()
	return n
}

// LoadsActive returns the number of active Loader calls.
func (c *Cache) LoadsActive() int {
	return c.sem.Len()
}

// LoadsWaiting returns the number of waiting Loader calls.
func (c *Cache) LoadsWaiting() int {
	return c.sem.Waiting()
}

// Size returns the total size of the items in the cache.
func (c *Cache) Size() int64 {
	now := time.Now().UnixNano()
	c.m.RLock()
	needEvict := c.tail != nil && c.isExpired(c.tail, now)
	sz := c.size
	c.m.RUnlock()
	if !needEvict {
		return sz
	}
	c.m.Lock()
	c.evictExpiredLocked(now)
	sz = c.size
	c.m.Unlock()
	return sz
}

// Utilization is a number between 0 and 100 that returns the hit-ratio of the cache.
func (c *Cache) Utilization() int {
	total := c.NumTotal.Rate1()
	if total == 0 {
		return 0
	}
	return int((100 * c.NumCached.Rate1()) / total)
}

// Get item with the key from cache. If item is not in cache, load by calling `loader` func and put into the cache.
func (c *Cache) Get(key string, loader Loader) ([]byte, error) {
	// Fast read-only path: when item is already at MRU head and touched within 1s,
	// serve immediately under RLock without acquiring the exclusive mutex.
	now := time.Now().UnixNano()
	c.m.RLock()
	if i, ok := c.items[key]; ok {
		last := i.lastAccessedNano.Load()
		if last > 0 && !c.isExpired(i, now) && c.head == i && now-last < int64(time.Second) {
			val := i.value
			c.m.RUnlock()
			c.NumTotal.Mark(1)
			c.NumCached.Mark(1)
			return val, nil
		}
	}
	c.m.RUnlock()

	i := c.getItem(key, now)
	return c.getValue(i, loader)
}

func (c *Cache) getItem(key string, now int64) *item {
	c.m.Lock()
	defer c.m.Unlock()

	c.NumTotal.Mark(1)

	i, ok := c.items[key]
	if ok {
		if i.lastAccessedNano.Load() > 0 && c.isExpired(i, now) {
			c.removeItem(i)
			ok = false
		}
	}
	if ok {
		c.NumCached.Mark(1)
	} else {
		i = &item{key: key}
		c.items[key] = i
	}
	return i
}

func (c *Cache) getValue(i *item, loader Loader) ([]byte, error) {
	i.Lock()
	defer i.Unlock()

	if i.loaded {
		if i.err != nil {
			return nil, i.err
		}
		now := time.Now().UnixNano()
		c.m.Lock()
		if !c.isExpired(i, now) {
			if i.inList {
				i.lastAccessedNano.Store(now)
				c.moveToFront(i)
			}
			val := i.value
			c.m.Unlock()
			return val, nil
		}
		// Expired while waiting on item lock: evict and reload cleanly.
		if i.inList {
			c.removeItem(i)
		}
		i.loaded = false
		i.value = nil
		i.err = nil
		c.items[i.key] = i
		c.m.Unlock()
	}

	c.sem.Wait()
	i.value, i.err = loader()
	c.sem.Signal()
	i.loaded = true
	c.NumLoad.Mark(1)
	c.NumLoadedBytes.Mark(int64(len(i.value)))

	return c.handleNewItem(i)
}

func (c *Cache) handleNewItem(i *item) ([]byte, error) {
	c.m.Lock()
	defer c.m.Unlock()

	if i.err != nil {
		if c.items[i.key] == i {
			delete(c.items, i.key)
		}
		return nil, i.err
	}

	// Do not cache values larger than cache size.
	if int64(len(i.value)) > c.maxSize {
		if c.items[i.key] == i {
			delete(c.items, i.key)
		}
		return i.value, nil
	}

	now := time.Now().UnixNano()
	c.evictExpiredLocked(now)
	c.makeRoom(int64(len(i.value)))

	c.size += int64(len(i.value))
	i.lastAccessedNano.Store(now)
	c.pushFront(i)

	return i.value, nil
}

func (c *Cache) isExpired(i *item, now int64) bool {
	if c.ttl <= 0 {
		return false
	}
	last := i.lastAccessedNano.Load()
	return last > 0 && now-last >= int64(c.ttl)
}

func (c *Cache) evictExpiredLocked(now int64) {
	for c.tail != nil && c.isExpired(c.tail, now) {
		c.removeItem(c.tail)
	}
}

func (c *Cache) makeRoom(needed int64) {
	for c.maxSize-c.size < needed && c.tail != nil {
		c.removeItem(c.tail)
	}
}

func (c *Cache) removeItem(i *item) {
	if c.items[i.key] == i {
		delete(c.items, i.key)
	}
	if i.inList {
		c.unlink(i)
		c.size -= int64(len(i.value))
	}
}

func (c *Cache) pushFront(i *item) {
	if i.inList {
		c.moveToFront(i)
		return
	}
	i.prev = nil
	i.next = c.head
	if c.head != nil {
		c.head.prev = i
	}
	c.head = i
	if c.tail == nil {
		c.tail = i
	}
	i.inList = true
}

func (c *Cache) unlink(i *item) {
	if !i.inList {
		return
	}
	if i.prev != nil {
		i.prev.next = i.next
	} else {
		c.head = i.next
	}
	if i.next != nil {
		i.next.prev = i.prev
	} else {
		c.tail = i.prev
	}
	i.prev = nil
	i.next = nil
	i.inList = false
}

func (c *Cache) moveToFront(i *item) {
	if !i.inList || c.head == i {
		return
	}
	c.unlink(i)
	c.pushFront(i)
}
