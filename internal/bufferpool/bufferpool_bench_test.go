package bufferpool

import "testing"

func BenchmarkPoolGet16K(b *testing.B) {
	const size = 16 * 1024
	p := New(size)

	b.SetBytes(size)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := p.Get(size)
		buf.Release()
	}
}

func BenchmarkPoolGetDirty16K(b *testing.B) {
	const size = 16 * 1024
	p := New(size)

	b.SetBytes(size)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := p.GetDirty(size)
		buf.Release()
	}
}
