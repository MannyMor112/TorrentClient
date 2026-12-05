package piecepicker

import (
	"fmt"
	"math"

	"github.com/MannyMor112/TorrentClient/internal/peer"
	"github.com/MannyMor112/TorrentClient/internal/piece"
	"github.com/MannyMor112/TorrentClient/internal/sliceset"
	"github.com/MannyMor112/TorrentClient/internal/webseedsource"
	"github.com/rcrowley/go-metrics"
)

/*

These are the things to consider when selecting a piece for downloading:

  * Piece is done (hash checked and written to disk)
  * Piece is writing
  * Peer has the piece
  * Peer is choking us
  * Piece is marked as allowed-fast
  * Piece is requested from another peers
  * Piece is reserved for downloading by a webseed source
  * Is endgame mode activated (all pieces are requested)
  * Are there stalled peers (snubbed or choked in the middle of download)
  * Is sequential download mode enabled

Do not forget to re-check these when making changes.

*/

// PiecePicker runs an algorithm to determine which piece to download next, from which peer or webseed source.
// PiecePicker keeps track availability of pieces among peers.
type PiecePicker struct {
	webseedSources       []*webseedsource.WebseedSource
	pieces               []myPiece
	buckets              [][]*myPiece
	requestedPieces      []*myPiece
	stalledPieces        []*myPiece
	maxDuplicateDownload int
	maxWebseedPieces     int
	available            uint32
	endgame              bool

	// Pick the next piece in sequential order instead of the rarest piece.
	sequential bool
}

type myPiece struct {
	*piece.Piece
	Requested sliceset.SliceSet[peer.Peer]
	Snubbed   sliceset.SliceSet[peer.Peer]
	Choked    sliceset.SliceSet[peer.Peer]

	havingCount  int
	bucketPos    int
	requestedPos int
	stalledPos   int

	// Downloading from webseed source or marked to be downloaded later.
	RequestedWebseed *webseedsource.WebseedSource

	// The piece holds data from the first or the last fileEdgeSize bytes of a file.
	// Only set in sequential download mode.
	FileHead, FileTail bool
}

// RunningDownloads returns the number of pieces that are being downloaded actively.
// This number does not include downloads of a piece whose peers are snubbed or choked.
func (p *myPiece) RunningDownloads() int {
	return p.Requested.Len() - p.StalledDownloads()
}

// StalledDownloads returns the number of piece downloads whose peers are snubbed or choked.
func (p *myPiece) StalledDownloads() int {
	return p.Snubbed.Len() + p.Choked.Len()
}

// AvailableForWebseed returns true if the piece is allowed to be downloaded from a webseed source.
func (p *myPiece) AvailableForWebseed() bool {
	if p.Done || p.Writing {
		return false
	}
	return p.RequestedWebseed == nil
}

func peerHasPiece(pe *peer.Peer, index uint32) bool {
	return pe.Bitfield != nil && index < pe.Bitfield.Len() && pe.Bitfield.Test(index)
}

// PickableBy returns true if the piece can be requested from the peer right away.
func (p *myPiece) PickableBy(pe *peer.Peer) bool {
	if p.Done || p.Writing {
		return false
	}
	if p.Requested.Len() > 0 {
		return false
	}
	return peerHasPiece(pe, p.Index)
}

// New returns a new PiecePicker.
// If sequential is true, pieces are picked in sequential order instead of rarest-first.
func New(pieces []piece.Piece, maxDuplicateDownload int, webseedSources []*webseedsource.WebseedSource, sequential bool) *PiecePicker {
	ps := make([]myPiece, len(pieces))
	b0 := make([]*myPiece, len(pieces))
	for i := range pieces {
		ps[i] = myPiece{
			Piece:        &pieces[i],
			bucketPos:    i,
			requestedPos: -1,
			stalledPos:   -1,
		}
		b0[i] = &ps[i]
	}
	maxWebseedPieces := len(pieces) / 20 // Download 5% of pieces in a single HTTP request (see BEP19)
	if maxWebseedPieces == 0 {
		maxWebseedPieces = 1
	}
	if sequential {
		markFileEdges(ps)
	}
	return &PiecePicker{
		pieces:               ps,
		buckets:              [][]*myPiece{b0},
		maxDuplicateDownload: maxDuplicateDownload,
		maxWebseedPieces:     maxWebseedPieces,
		webseedSources:       webseedSources,
		sequential:           sequential,
	}
}

// Upper limit for the number of bytes that are downloaded first at both ends of a file.
const maxFileEdgeSize = 8 * 1024 * 1024

// fileEdgeSize returns the number of bytes at both ends of a file that are downloaded before the
// rest of the file. A single piece is not always enough: the moov atom of an MP4 file or the
// idx1 index of an AVI file is a few megabytes long on a long recording.
// qBittorrent reserves 1% of the file size for the same purpose.
func fileEdgeSize(fileSize int64) int64 {
	return max(min(fileSize/100, maxFileEdgeSize), 1)
}

// markFileEdges flags the pieces that hold data from either end of a file.
// Padding files are skipped, they don't belong to any file.
func markFileEdges(pieces []myPiece) {
	sizes := make(map[string]int64)
	for i := range pieces {
		for _, sec := range pieces[i].Data {
			if !sec.Padding {
				sizes[sec.Name] = max(sizes[sec.Name], sec.Offset+sec.Length)
			}
		}
	}
	for i := range pieces {
		for _, sec := range pieces[i].Data {
			if sec.Padding {
				continue
			}
			n := fileEdgeSize(sizes[sec.Name])
			if sec.Offset < n {
				pieces[i].FileHead = true
			}
			if sec.Offset+sec.Length > sizes[sec.Name]-n {
				pieces[i].FileTail = true
			}
		}
	}
}

// CloseWebseedDownloader closes the download from a webseed source.
func (p *PiecePicker) CloseWebseedDownloader(src *webseedsource.WebseedSource) {
	src.DownloadSpeed.Stop()
	src.DownloadSpeed = metrics.NilMeter{}
	if src.Downloader == nil {
		return
	}
	for i := src.Downloader.Begin; i < src.Downloader.End; i++ {
		if p.pieces[i].RequestedWebseed != src {
			panic(fmt.Sprintf("invalid source in piece: %d", i))
		}
		p.pieces[i].RequestedWebseed = nil
	}
	src.Downloader.Close()
	src.Downloader = nil
}

// WebseedStopAt sets the webseed downloader to stop at index `i`.
func (p *PiecePicker) WebseedStopAt(src *webseedsource.WebseedSource, i uint32) (closed bool) {
	oldEnd := src.Downloader.End
	newEnd := i
	for i := newEnd; i < oldEnd; i++ {
		if p.pieces[i].RequestedWebseed != src {
			panic(fmt.Sprintf("invalid source in piece #%d: %s", i, p.pieces[i].RequestedWebseed.URL))
		}
		p.pieces[i].RequestedWebseed = nil
	}
	src.Downloader.UpdateEnd(newEnd)
	if src.Downloader.ReadCurrent() >= newEnd {
		p.CloseWebseedDownloader(src)
		return true
	}
	return false
}

// Available returns the number of available pieces among the swarm.
func (p *PiecePicker) Available() uint32 {
	return p.available
}

// RequestedPeers returns the peers that the piece with the index is requested from.
func (p *PiecePicker) RequestedPeers(i uint32) []*peer.Peer {
	return p.pieces[i].Requested.Items
}

// RequestedWebseedSource returns the webseed source that the piece with the index is requested from.
func (p *PiecePicker) RequestedWebseedSource(i uint32) *webseedsource.WebseedSource {
	return p.pieces[i].RequestedWebseed
}

// ResetEndgame clears endgame mode so unrequested pieces (for example after a hash failure)
// are selected before duplicating active downloads.
func (p *PiecePicker) ResetEndgame() {
	p.endgame = false
}

// HandleHave must be called to set the availability of the piece at the peer.
func (p *PiecePicker) HandleHave(pe *peer.Peer, i uint32) {
	if pe.Bitfield.Test(i) {
		return
	}
	pe.Bitfield.Set(i)
	p.addHavingPeer(i)
}

// HandleAllowedFast must be called to set the allowed-fast status of the piece at peer.
func (p *PiecePicker) HandleAllowedFast(pe *peer.Peer, i uint32) {
	pe.ReceivedAllowedFast.Add(p.pieces[i].Piece)
}

// HandleSnubbed must be called to set the peer as snubbed when it is slow or stalled.
func (p *PiecePicker) HandleSnubbed(pe *peer.Peer, i uint32) {
	mp := &p.pieces[i]
	if mp.Choked.Has(pe) {
		panic("peer snubbed while choked")
	}
	mp.Snubbed.Add(pe)
	p.syncStalledPiece(mp)
}

// HandleChoke must be called to set choke status of the remote peer.
func (p *PiecePicker) HandleChoke(pe *peer.Peer, i uint32) {
	mp := &p.pieces[i]
	mp.Snubbed.Remove(pe)
	mp.Choked.Add(pe)
	p.syncStalledPiece(mp)
}

// HandleUnchoke must be called to unset choke status of the remote peer.
func (p *PiecePicker) HandleUnchoke(pe *peer.Peer, i uint32) {
	mp := &p.pieces[i]
	mp.Choked.Remove(pe)
	p.syncStalledPiece(mp)
}

// HandleCancelDownload must be called to update indexes when a piece download is canceled from the peer.
func (p *PiecePicker) HandleCancelDownload(pe *peer.Peer, i uint32) {
	mp := &p.pieces[i]
	mp.Requested.Remove(pe)
	mp.Snubbed.Remove(pe)
	mp.Choked.Remove(pe)
	if mp.Requested.Len() == 0 {
		p.removeRequestedPiece(mp)
		if !mp.Done && !mp.Writing {
			p.endgame = false
		}
	}
	p.syncStalledPiece(mp)
}

// HandleDisconnect must be called to remove the peer from internal indexes.
func (p *PiecePicker) HandleDisconnect(pe *peer.Peer) {
	for idx := len(p.requestedPieces) - 1; idx >= 0; idx-- {
		p.HandleCancelDownload(pe, p.requestedPieces[idx].Index)
	}
	if pe.Bitfield != nil {
		pe.Bitfield.ForEachSetBit(func(i uint32) {
			p.removeHavingPeer(int(i))
		})
	}
}

func (p *PiecePicker) moveBucket(mp *myPiece, oldCount, newCount int) {
	oldBucket := p.buckets[oldCount]
	pos := mp.bucketPos
	last := oldBucket[len(oldBucket)-1]
	oldBucket[pos] = last
	last.bucketPos = pos
	oldBucket[len(oldBucket)-1] = nil
	p.buckets[oldCount] = oldBucket[:len(oldBucket)-1]

	for len(p.buckets) <= newCount {
		p.buckets = append(p.buckets, nil)
	}
	mp.havingCount = newCount
	mp.bucketPos = len(p.buckets[newCount])
	p.buckets[newCount] = append(p.buckets[newCount], mp)
}

func (p *PiecePicker) addHavingPeer(i uint32) {
	if int(i) >= len(p.pieces) {
		return
	}
	mp := &p.pieces[i]
	oldCount := mp.havingCount
	p.moveBucket(mp, oldCount, oldCount+1)
	if oldCount == 0 {
		p.available++
	}
}

func (p *PiecePicker) removeHavingPeer(i int) {
	if i < 0 || i >= len(p.pieces) {
		return
	}
	mp := &p.pieces[i]
	oldCount := mp.havingCount
	if oldCount == 0 {
		return
	}
	p.moveBucket(mp, oldCount, oldCount-1)
	if oldCount == 1 {
		p.available--
	}
}

func (p *PiecePicker) addRequestedPiece(mp *myPiece) {
	if mp.requestedPos == -1 {
		mp.requestedPos = len(p.requestedPieces)
		p.requestedPieces = append(p.requestedPieces, mp)
	}
}

func (p *PiecePicker) removeRequestedPiece(mp *myPiece) {
	if mp.requestedPos == -1 {
		return
	}
	pos := mp.requestedPos
	last := p.requestedPieces[len(p.requestedPieces)-1]
	p.requestedPieces[pos] = last
	last.requestedPos = pos
	p.requestedPieces[len(p.requestedPieces)-1] = nil
	p.requestedPieces = p.requestedPieces[:len(p.requestedPieces)-1]
	mp.requestedPos = -1
}

func (p *PiecePicker) syncStalledPiece(mp *myPiece) {
	if mp.StalledDownloads() > 0 {
		if mp.stalledPos == -1 {
			mp.stalledPos = len(p.stalledPieces)
			p.stalledPieces = append(p.stalledPieces, mp)
		}
		return
	}
	if mp.stalledPos == -1 {
		return
	}
	pos := mp.stalledPos
	last := p.stalledPieces[len(p.stalledPieces)-1]
	p.stalledPieces[pos] = last
	last.stalledPos = pos
	p.stalledPieces[len(p.stalledPieces)-1] = nil
	p.stalledPieces = p.stalledPieces[:len(p.stalledPieces)-1]
	mp.stalledPos = -1
}

// PickFor selects the next piece for download from the peer.
func (p *PiecePicker) PickFor(pe *peer.Peer) (pp *piece.Piece, allowedFast bool) {
	pi, allowedFast := p.findPiece(pe)
	if pi == nil {
		return nil, false
	}
	pe.Snubbed = false
	if pi.Requested.Add(pe) {
		p.addRequestedPiece(pi)
	}
	return pi.Piece, allowedFast
}

func (p *PiecePicker) findPiece(pe *peer.Peer) (mp *myPiece, allowedFast bool) {
	// Peer is allowed to download only one piece at a time
	if pe.Downloading {
		return nil, false
	}
	if p.downloadingWebseed() {
		if pe.PeerChoking {
			return nil, false
		}
		mp = p.pickLastPieceOfSmallestGap(pe)
		if mp != nil {
			return mp, pe.ReceivedAllowedFast.Has(mp.Piece)
		}
		mp = p.peerStealsFromWebseed(pe)
		if mp != nil {
			return mp, pe.ReceivedAllowedFast.Has(mp.Piece)
		}
		return nil, false
	}
	// Pieces at file edges come before the allowed-fast pieces, which are spread over the
	// torrent. While choked they are the only pieces we can request, so this applies only
	// after the peer unchokes us.
	if p.sequential && !pe.PeerChoking {
		mp = p.pickFileEdge(pe)
		if mp != nil {
			return mp, false
		}
	}
	// Pick allowed fast piece
	pi := p.pickAllowedFast(pe)
	if pi != nil {
		return pi, true
	}
	// Must be unchoked to request a peer
	if pe.PeerChoking {
		return nil, false
	}
	// Short path for endgame mode.
	if p.endgame {
		return p.pickEndgame(pe), false
	}
	// Pick rarest piece
	if p.sequential {
		pi = p.pickSequential(pe)
	} else {
		pi = p.pickRarest(pe)
	}
	if pi != nil {
		return pi, false
	}
	// Check if endgame mode is activated
	if p.endgame {
		return p.pickEndgame(pe), false
	}
	// Re-request stalled downloads
	return p.pickStalled(pe), false
}

func (p *PiecePicker) pickAllowedFast(pe *peer.Peer) *myPiece {
	if pe.Bitfield == nil {
		return nil
	}
	var picked *myPiece
	for _, pi := range pe.ReceivedAllowedFast.Items {
		mp := &p.pieces[pi.Index]
		if mp.Done || mp.Writing {
			continue
		}
		if mp.Requested.Len() == 0 && peerHasPiece(pe, mp.Index) {
			if !p.sequential {
				return mp
			}
			// The allowed-fast set is unordered, so scan it all for the lowest index.
			if picked == nil || mp.Index < picked.Index {
				picked = mp
			}
		}
	}
	return picked
}

func (p *PiecePicker) pickRarest(pe *peer.Peer) *myPiece {
	if pe.Bitfield == nil {
		return nil
	}
	var hasUnrequested bool
	for avail := 1; avail < len(p.buckets); avail++ {
		for _, mp := range p.buckets[avail] {
			if mp.Done || mp.Writing || mp.Requested.Len() > 0 {
				continue
			}
			if peerHasPiece(pe, mp.Index) {
				return mp
			}
			hasUnrequested = true
		}
	}
	if !hasUnrequested && len(p.buckets) > 0 {
		for _, mp := range p.buckets[0] {
			if !mp.Done && !mp.Writing && mp.Requested.Len() == 0 {
				hasUnrequested = true
				break
			}
		}
	}
	if !hasUnrequested {
		p.endgame = true
	}
	return nil
}

// pickFileEdge returns a piece at either end of a file that the peer has and nobody else is
// downloading. Media files keep their index at one of the two ends, so these pieces come
// before the rest of the pieces. Players need the index before they can start playing.
func (p *PiecePicker) pickFileEdge(pe *peer.Peer) *myPiece {
	for i := range p.pieces {
		mp := &p.pieces[i]
		if (mp.FileHead || mp.FileTail) && mp.PickableBy(pe) {
			return mp
		}
	}
	return nil
}

// pickSequential returns the first piece in index order that the peer has and nobody else is
// downloading. It replaces pickRarest in sequential download mode. The pieces at file edges are
// already picked by pickFileEdge before this function runs.
func (p *PiecePicker) pickSequential(pe *peer.Peer) *myPiece {
	if pe.Bitfield == nil {
		return nil
	}
	var hasUnrequested bool
	for i := range p.pieces {
		mp := &p.pieces[i]
		if mp.Done || mp.Writing {
			continue
		}
		if mp.Requested.Len() > 0 {
			continue
		}
		if peerHasPiece(pe, mp.Index) {
			return mp
		}
		hasUnrequested = true
	}
	if !hasUnrequested {
		p.endgame = true
	}
	return nil
}

func (p *PiecePicker) pickEndgame(pe *peer.Peer) *myPiece {
	if pe.Bitfield == nil {
		return nil
	}
	var best *myPiece
	bestRunning := math.MaxInt
	for _, mp := range p.requestedPieces {
		if mp.Done || mp.Writing {
			continue
		}
		if mp.Requested.Len() >= p.maxDuplicateDownload || !peerHasPiece(pe, mp.Index) {
			continue
		}
		r := mp.RunningDownloads()
		if r < bestRunning {
			best = mp
			bestRunning = r
			if r == 0 {
				break
			}
		}
	}
	return best
}

func (p *PiecePicker) pickStalled(pe *peer.Peer) *myPiece {
	if pe.Bitfield == nil {
		return nil
	}
	var best *myPiece
	bestStalled := math.MaxInt
	for _, mp := range p.stalledPieces {
		if mp.Done || mp.Writing {
			continue
		}
		if mp.RunningDownloads() > 0 {
			continue
		}
		if mp.Requested.Len() >= p.maxDuplicateDownload || !peerHasPiece(pe, mp.Index) {
			continue
		}
		s := mp.StalledDownloads()
		if s < bestStalled {
			best = mp
			bestStalled = s
			if s == 1 {
				break
			}
		}
	}
	return best
}
