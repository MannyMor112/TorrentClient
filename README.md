# Stratum

**Stratum** is a fast, single-binary BitTorrent daemon and minimalist Web UI forked and optimized from [`cenkalti/rain`](https://github.com/cenkalti/rain) (MIT). It embeds the React/TypeScript Web UI directly into a static pure-Go (`CGO_ENABLED=0`) executable that runs natively across **x86-64 (`amd64`), x86 (`386`), and ARM64 (`arm64`)** on Linux, macOS, and Windows.

## Highlights

- **Minimalist, Professional Web UI**
  - Dark & Light themes with crisp 1px hairlines and `tabular-nums` alignment across speeds, progress, ETAs, ratios, and piece counts.
  - Real-time 1 Hz Server-Sent Events (`GET /api/v1/stream`) with a 2-minute dual-series throughput sparkline.
  - Multi-select batch controls, instant search (`/`), sort controls, global `.torrent` drag-and-drop, keyboard row navigation (`j`/`k`/`Space`), and `⌘K` / `Ctrl+K` quick-add modal.
  - Slide-over Inspector Drawer (`440px`) featuring a 128-segment piece completion map, Overview telemetry, per-file progress, connected peers (+ manual peer add), and tracker/webseed status (+ manual tracker add).
  - Live runtime global bandwidth limits (`PATCH /api/v1/settings`) applied immediately to active peer connections without disconnects.
- **Engine Optimizations** (see [BENCHMARKS.md](BENCHMARKS.md) for measured data)
  - Hardware-accelerated 64-bit `math/bits` bitfield ops (`Count` 3.21×, `All` 3.96×, `HasAnyMissingFrom` 58.26× faster).
  - O(1) availability-bucket `PiecePicker` eliminating `O(N log N)` sorts on `PickRarest` (**788.6× faster**) and `O(N)` disconnect scans (**8.22× faster**).
  - Flat-array `PieceDownloader` eliminating per-piece maps (**6.0× less memory, 5× fewer allocations**).
  - Buffered 32 KiB zero-reflection `PeerReader`, 32 KiB write-coalesced `PeerWriter` with O(1) cancel tracking, and lock-free-fast-path dynamic rate limiter.
  - Concurrent piece hash/write pipeline (`MaxConcurrentWrites: 4`, pooled `sha1` hashers, stack `[20]byte` digests) and parallel `Verifier` workers (**1.92× faster** on 2 vCPUs).
  - O(1) intrusive doubly-linked LRU `PieceCache` with `RLock` MRU hit fast-path and stack-allocated `[28]byte` keys.
- **Single Static Binary & Backwards Compatibility**
  - Compiled frontend assets live in `internal/webui/dist/` via `go:embed`, so `go build` works with Go alone (no Node.js required unless editing `web/`).
  - Preserves `POST /` JSON-RPC 2.0 (`rainrpc`) and all `rain` CLI subcommands (`server`, `client`, `download`, `torrent`).

## Quickstart

### Build & Run (Go 1.26+ required)

```bash
make build
./bin/stratum server --host 127.0.0.1 --port 7246 --data-dir ./data --db ./session.db
```

Then open `http://127.0.0.1:7246` in your browser.

To rebuild the frontend UI before building the Go binary (requires Node.js 20+):

```bash
make ui && make build
```

## Cross-Compiling for x86 & Other Platforms

All targets build with `CGO_ENABLED=0` and zero native/C dependencies:

```bash
make build-linux-amd64    # Linux x86-64 -> ./bin/stratum-linux-amd64
make build-linux-386      # Linux x86 32-bit -> ./bin/stratum-linux-386
make build-windows-amd64  # Windows x86-64 -> ./bin/stratum-windows-amd64.exe
make build-darwin-amd64   # macOS x86-64 -> ./bin/stratum-darwin-amd64
make build-linux-arm64    # Linux ARM64 -> ./bin/stratum-linux-arm64
make build-all            # Build all platforms
```

## CLI Server Flags

```
stratum server [flags]
  --config FILE, -c FILE   read YAML config from FILE (default: "$HOME/rain/config.yaml")
  --host HOST              override Web UI & RPC listen host
  --port PORT, -p PORT     override Web UI & RPC listen port
  --data-dir DIR           override download storage directory
  --db FILE                override BoltDB session state file
```

## REST & SSE API

All daemon endpoints are served alongside the embedded UI and JSON-RPC 2.0 (`POST /`):

- `GET /api/v1/health` — daemon version, OS, and architecture
- `GET /api/v1/state` — full session stats, sorted torrent summaries, 2-minute throughput history, and speed limits
- `GET /api/v1/stream` — Server-Sent Events stream pushing `event: state` every second
- `POST /api/v1/torrents/uri` — add magnet link or `.torrent` HTTP(S) URL
- `POST /api/v1/torrents/file` — multipart `.torrent` upload
- `GET /api/v1/torrents/{id}` — detailed stats and 128-bucket piece completion map
- `GET /api/v1/torrents/{id}/{files,peers,trackers,webseeds,magnet,piece-map}`
- `POST /api/v1/torrents/{id}/{start,stop,verify,announce,peers,trackers}`
- `DELETE /api/v1/torrents/{id}?keepData=true|false`
- `POST /api/v1/torrents/batch` — batch `start`, `stop`, `verify`, or `remove`
- `POST /api/v1/session/{start-all,stop-all}`
- `GET /api/v1/settings`, `PATCH /api/v1/settings` — read config/limits and live-update bandwidth limits

## Testing & Benchmarks

```bash
make test    # go test -race ./...
make bench   # run hot-path microbenchmarks
```

## License & Attribution

Licensed under the MIT License ([LICENSE](LICENSE)).  
Derived from [cenkalti/rain](https://github.com/cenkalti/rain) by Cenk Alti — see [NOTICE](NOTICE).
