package piececache

import (
	"fmt"
	"testing"
	"time"
)

func BenchmarkPieceCacheGetHit(b *testing.B) {
	const blockSize = 128 * 1024
	const numKeys = 64
	c := New(numKeys*blockSize*2, 10*time.Minute, 4)
	defer c.Close()

	keys := make([]string, numKeys)
	payload := make([]byte, blockSize)
	for i := range keys {
		keys[i] = fmt.Sprintf("piece-key-%04d", i)
		_, err := c.Get(keys[i], func() ([]byte, error) {
			return payload, nil
		})
		if err != nil {
			b.Fatal(err)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			k := keys[i&(numKeys-1)]
			i++
			v, err := c.Get(k, func() ([]byte, error) {
				return payload, nil
			})
			if err != nil || len(v) != blockSize {
				b.Fatalf("unexpected cache get result: len=%d err=%v", len(v), err)
			}
		}
	})
}

func BenchmarkPieceCacheEvict(b *testing.B) {
	const blockSize = 16 * 1024
	const maxItems = 64
	c := New(maxItems*blockSize, 10*time.Minute, 4)
	defer c.Close()

	keys := make([]string, maxItems*2)
	payload := make([]byte, blockSize)
	for i := range keys {
		keys[i] = fmt.Sprintf("evict-key-%04d", i)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		k := keys[i%len(keys)]
		_, err := c.Get(k, func() ([]byte, error) {
			return payload, nil
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}
