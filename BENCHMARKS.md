# Stratum Engine Optimizations & Benchmarks

All benchmarks were measured on `linux/arm64` (2 vCPUs) running Go 1.27.4 before and after the engine optimizations using:

```bash
go test -run=^$ -bench=. -benchmem -count=3 \
  ./internal/bitfield ./internal/piecepicker ./internal/piecedownloader \
  ./internal/piececache ./internal/verifier ./internal/bufferpool
```

Values below report the **median of 3 runs** (`-count=3`).

## Summary Table

| Benchmark | Baseline (Rain) | Optimized (Stratum) | Improvement |
|---|---:|---:|---:|
| `BenchmarkBitfieldCount` (65,536 bits) | `3,323 ns/op` | `1,035 ns/op` | **3.21× faster** |
| `BenchmarkBitfieldAll` (65,536 bits) | `5,504 ns/op` | `1,390 ns/op` | **3.96× faster** |
| `BenchmarkInterestedScan` (65,536 bits) | `102,298 ns/op` | `1,756 ns/op` | **58.26× faster** |
| `BenchmarkPickRarest` (16,384 pieces, 64 peers) | `74,149 ns/op` | `94.03 ns/op` | **788.6× faster** |
| `BenchmarkHandleDisconnect` (16,384 pieces, 64 peers) | `724,437 ns/op` | `88,129 ns/op` | **8.22× faster** |
| `BenchmarkPieceDownloaderLifecycle` (2 MiB piece) | `138,829 ns/op` / `9,092 B` / `15 allocs` | `118,198 ns/op` / `1,507 B` / `3 allocs` | **1.17× faster · 6.0× less memory · 5× fewer allocs** |
| `BenchmarkPieceCacheGetHit` (parallel 128 KiB reads) | `588.9 ns/op` | `535.8 ns/op` | **1.10× faster** |
| `BenchmarkPieceCacheEvict` | `1,305 ns/op` / `248 B` / `3 allocs` | `855.5 ns/op` / `112 B` / `1 alloc` | **1.53× faster · 2.2× less memory · 3× fewer allocs** |
| `BenchmarkVerifierRun` (64 × 256 KiB = 16 MiB) | `10,753,559 ns/op` (`1,560 MB/s`) | `5,606,097 ns/op` (`2,993 MB/s`) | **1.92× faster** (2 cores; scales up to 4 workers) |
| `BenchmarkPoolGet16K` vs `GetDirty` (16 KiB) | `195.6 ns/op` (`83.8 GB/s`) | `16.75 ns/op` (`978.0 GB/s`) | **11.68× faster** |

## Optimization Breakdown

### 1. Hardware-Accelerated 64-Bit Bitfield Operations (`internal/bitfield`)
- Replaced byte-by-byte table lookups (`countCache`) and bit-by-bit loops in `Count()`, `All()`, and `updateInterestedState()` with word-wise `binary.BigEndian.Uint64` + `math/bits.OnesCount64` and `bits.LeadingZeros64` (lowering cleanly to native hardware `POPCNT`/`LZCNT` on x86-64 and `CNT`/`CLZ` on ARM64).
- Added `HasAnyMissingFrom` (`(^a) & o != 0` word scan) and `ForEachSetBit` (zero-alloc bit iterator).

### 2. O(1) Availability-Bucket PiecePicker (`internal/piecepicker`)
- Eliminated per-piece `Having` pointer sets (`O(N × P)` memory and linear scans) in favor of querying each peer's `Bitfield` directly plus dynamic availability buckets (`buckets[count]`) updated in O(1) via swap-with-last removal.
- Eliminated `O(N log N)` `slices.SortFunc` calls on every `PickFor` / `pickEndgame` / `pickStalled` by scanning availability buckets and compact `requestedPieces` / `stalledPieces` active lists.
- Sped up `HandleDisconnect` by iterating only `requestedPieces` (in reverse) and `pe.Bitfield.ForEachSetBit(...)`.

### 3. Flat-Array `PieceDownloader` (`internal/piecedownloader`)
- Replaced three per-piece Go maps (`blocks`, `pending`, `done`) and a resliced `remaining` slice with a contiguous `[]piece.Block` slice and `[]uint8` state array, using direct `begin / BlockSize` indexing with `slices.BinarySearchFunc` fallback for BEP-47 padded pieces.

### 4. Zero-Reflection Buffered Wire I/O & Dynamic Rate Limiter (`internal/peerconn`, `internal/ratelimiter`)
- Increased `PeerReader` buffer size from 17 B to 32 KiB, eliminated `binary.Read` reflection using a stack `[17]byte` header, bypassed zeroing on incoming blocks via `bufferpool.GetDirty`, throttled `SetReadDeadline` calls, and reused `time.Timer` instances.
- Added `internal/ratelimiter.Limiter` with an atomic fast-path (`limit <= 0` returns immediately with zero mutex locks) and live runtime updates via `Session.SetSpeedLimits` / `PATCH /api/v1/settings`.
- Added O(1) `cancelRequest` indexing (`queuedPieces`), bounded `servedRequests` memory, and 32 KiB write coalescing in `PeerWriter`.

### 5. Non-Stalling Concurrent Piece Hash/Write Pipeline & Parallel Verifier (`torrent`, `internal/piecewriter`, `internal/verifier`)
- Raised default `MaxConcurrentWrites`, `ParallelReads`, and `ParallelWrites` to `4` and `ReadCacheBlockSize` to `256 KiB` so torrents no longer stall incoming peer blocks during every single piece hash + disk flush.
- Pooled `sha1.New()` hashers via `sync.Pool`, removed heap `[20]byte` allocations in `Piece.VerifyHash`, and added clean writer draining on torrent stop/close.
- Parallelized `Verifier.Run` across up to 4 concurrent worker goroutines with reusable per-worker buffers.

### 6. O(1) Intrusive LRU `PieceCache` & Stack-Allocated Cache Keys (`internal/piececache`, `internal/cachedpiece`)
- Replaced `container/heap` + per-entry `time.AfterFunc` timers with an intrusive doubly-linked LRU list, `RLock` fast-path for recent MRU hits (<1 s), lazy tail eviction + a single periodic reaper goroutine, and stack-allocated `[28]byte` cache keys in `CachedPiece`.
