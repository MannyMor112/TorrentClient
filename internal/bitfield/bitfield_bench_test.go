package bitfield

import "testing"

func BenchmarkBitfieldCount(b *testing.B) {
	bf := New(65536)
	for i := uint32(0); i < 65536; i += 3 {
		bf.Set(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var sink uint32
	for i := 0; i < b.N; i++ {
		sink += bf.Count()
	}
	_ = sink
}

func BenchmarkBitfieldAll(b *testing.B) {
	bf := New(65536)
	for i := uint32(0); i < 65536; i++ {
		bf.Set(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var sink bool
	for i := 0; i < b.N; i++ {
		sink = bf.All()
	}
	_ = sink
}

func BenchmarkInterestedScan(b *testing.B) {
	local := New(65536)
	remote := New(65536)
	for i := uint32(0); i < 65536; i++ {
		local.Set(i)
		remote.Set(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	var sink bool
	for i := 0; i < b.N; i++ {
		sink = local.HasAnyMissingFrom(remote)
	}
	_ = sink
}
