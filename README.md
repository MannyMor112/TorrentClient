# Stratum

A fast, minimalist BitTorrent client with a clean browser UI — zero coding required to install or run.

---

## Download & Install

> **Where to download on GitHub:** Click a direct download link below, or click **[Releases](https://github.com/MannyMor112/TorrentClient/releases/latest)** in the right sidebar of this GitHub page.

### Direct Downloads (Latest Release)

| Platform | Download | Notes |
| --- | --- | --- |
| **Windows 10 / 11 (64-bit — Recommended)** | [**Download Stratum Installer (`Stratum-Windows-x64-Setup.exe`)**](https://github.com/MannyMor112/TorrentClient/releases/latest/download/Stratum-Windows-x64-Setup.exe) | Installs Start Menu & Desktop shortcuts. No admin password needed. |
| **Windows 10 / 11 (64-bit — Portable)** | [**Download Portable (`Stratum-Windows-x64.exe`)**](https://github.com/MannyMor112/TorrentClient/releases/latest/download/Stratum-Windows-x64.exe) | Single file — double-click to run with no installation. |
| **Windows (32-bit x86 — Portable)** | [**Download Portable 32-bit (`Stratum-Windows-x86.exe`)**](https://github.com/MannyMor112/TorrentClient/releases/latest/download/Stratum-Windows-x86.exe) | For older 32-bit Windows PCs. |
| **macOS (Apple Silicon M1–M4)** | [**Download for Mac (`Stratum-macOS-AppleSilicon.zip`)**](https://github.com/MannyMor112/TorrentClient/releases/latest/download/Stratum-macOS-AppleSilicon.zip) | Unzip and double-click `Start Stratum.command`. |
| **macOS (Intel)** | [**Download for Mac (`Stratum-macOS-Intel.zip`)**](https://github.com/MannyMor112/TorrentClient/releases/latest/download/Stratum-macOS-Intel.zip) | Unzip and double-click `Start Stratum.command`. |
| **Linux (x86-64 / 32-bit / ARM64)** | [**`Linux-x64`**](https://github.com/MannyMor112/TorrentClient/releases/latest/download/Stratum-Linux-x64.tar.gz) · [**`Linux-x86`**](https://github.com/MannyMor112/TorrentClient/releases/latest/download/Stratum-Linux-x86.tar.gz) · [**`Linux-arm64`**](https://github.com/MannyMor112/TorrentClient/releases/latest/download/Stratum-Linux-arm64.tar.gz) | Extract archive and run `./stratum`. |

**[Browse all release files and checksums →](https://github.com/MannyMor112/TorrentClient/releases/latest)**

---

### How to Install & Run on Windows (3 Steps)

1. Click [**Download Stratum Installer (`Stratum-Windows-x64-Setup.exe`)**](https://github.com/MannyMor112/TorrentClient/releases/latest/download/Stratum-Windows-x64-Setup.exe).
2. Double-click the downloaded file and click **Next → Install → Finish**.
   - **No administrator password required** — installs cleanly for your user account and adds Desktop & Start Menu shortcuts.
   - *First-time Windows security prompt:* Because Stratum is open-source and unsigned, Windows SmartScreen may show **"Windows protected your PC"**. Click **More info → Run anyway**. If **Windows Defender Firewall** asks about network access, click **Allow access** so torrent peers can connect.
3. **Your browser opens to Stratum (`http://127.0.0.1:7246`) automatically.** Drag and drop any `.torrent` file anywhere on the page or click **Add Torrent** to paste a magnet link.

### How It Works Day-to-Day

- **Runs quietly (no terminal window):** Stratum runs silently in the background with no terminal window cluttering your screen.
- **Keep the tab open to transfer:** **Closing the Stratum browser tab automatically stops Stratum** a few seconds later (refreshing the page or closing one of multiple open Stratum tabs will not stop it).
- **Where downloads are saved:** Automatically saved in **`Downloads\Stratum`** on Windows (`~/Downloads/Stratum` on macOS and Linux).
- **Reopening the page:** Double-clicking the Stratum shortcut while Stratum is already running simply reopens the Web UI in your browser — it does not start a duplicate copy.

---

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

## For Developers: Building from Source

Requires **Go 1.26+** (`CGO_ENABLED=0`; Node.js is only needed if you modify `web/`).

```bash
make build
./bin/stratum
```

To rebuild the frontend UI before building the Go binary (requires Node.js 20+):

```bash
make ui && make build
```

Cross-compile targets (pure Go `CGO_ENABLED=0`):

```bash
make build-linux-amd64     # Linux x86-64 -> ./bin/stratum-linux-amd64
make build-linux-386       # Linux x86 32-bit -> ./bin/stratum-linux-386
make build-linux-arm64     # Linux ARM64 -> ./bin/stratum-linux-arm64
make build-windows-amd64   # Windows x86-64 -> ./bin/stratum-windows-amd64.exe
make build-windows-386     # Windows x86 32-bit -> ./bin/stratum-windows-386.exe
make build-darwin-amd64    # macOS Intel -> ./bin/stratum-darwin-amd64
make build-darwin-arm64    # macOS Apple Silicon -> ./bin/stratum-darwin-arm64
make build-all             # Build all platforms
```

## CLI & Server Flags

Running `stratum` with no subcommand starts the daemon with default OS directories, opens the Web UI in your default browser, and reuses an already-running local instance.

```
stratum [--no-browser] [--keep-open]
stratum server [flags]
  --config FILE, -c FILE   read YAML config from FILE (OS default Stratum config path)
  --host HOST              override Web UI & RPC listen host
  --port PORT, -p PORT     override Web UI & RPC listen port
  --data-dir DIR           override download storage directory
  --db FILE                override BoltDB session state file
  --open                   open the Web UI in your default browser
```

Global flags:
- `--no-browser` — do not open the Web UI in a browser on startup
- `--keep-open` — keep Stratum running in the background after closing the browser tab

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
