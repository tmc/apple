//go:build darwin

package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tmc/apple/x/enclave"
	"github.com/tmc/apple/x/nwquic"
)

// rankMetrics captures timing, integrity, and transport telemetry for one rank.
type rankMetrics struct {
	Rank           int
	NodeID         string
	GPUName        string
	Attest         attestationResult
	FillElapsed    time.Duration
	ExchangeTime   time.Duration
	ReduceElapsed  time.Duration
	SyncDatagramRT time.Duration
	DoneDatagramRT time.Duration
	StreamIDs      []uint64
	ReducedDigest  [sha256.Size]byte
	PeerDigestHex  string
	Report         nwquic.TransferReport
}

type shardRange struct {
	Index  uint32
	Offset int
	Length int
}

// partitionShards splits totalBytes (a multiple of 4) into numStreams aligned
// float32 shards.
func partitionShards(totalBytes, numStreams int) []shardRange {
	totalElems := totalBytes / 4
	baseElems := totalElems / numStreams
	remElems := totalElems % numStreams

	shards := make([]shardRange, numStreams)
	offset := 0
	for i := 0; i < numStreams; i++ {
		elems := baseElems
		if i < remElems {
			elems++
		}
		nbytes := elems * 4
		shards[i] = shardRange{
			Index:  uint32(i),
			Offset: offset,
			Length: nbytes,
		}
		offset += nbytes
	}
	return shards
}

// runRankSession executes the full post-discovery protocol for either Rank 0
// (server/coordinator, isInitiator=false) or Rank 1 (client/worker,
// isInitiator=true):
//  1. Mutual x/enclave P-256 attestation over QUIC control stream.
//  2. RFC 9221 control datagram "sync:ready" barrier & RTT measurement.
//  3. x/metal4 GPU compute fill_tensor for this rank's local tensor slice.
//  4. Full-duplex bidirectional tensor shard exchange over numStreams
//     concurrent multiplexed QUIC streams (each stream sends local shard and
//     receives remote shard simultaneously).
//  5. x/metal4 GPU compute reduce_add (local + remote -> reduced).
//  6. Exact analytical verification + RFC 9221 control datagram digest parity
//     confirmation + NWDataTransferReport collection.
func runRankSession(
	ctx context.Context,
	conn *nwquic.Conn,
	isInitiator bool,
	cluster string,
	nodeID string,
	rank int,
	key *enclave.Key,
	expectedPeerPubHex string,
	numElems int,
	numStreams int,
) (rankMetrics, error) {
	gpu, err := newGPURank(rank, numElems)
	if err != nil {
		return rankMetrics{}, err
	}
	defer gpu.Close()

	// Step 1: Mutual x/enclave P-256 attestation over QUIC control stream.
	attestRes, err := performMutualAttestation(ctx, conn, isInitiator, cluster, nodeID, rank, key, expectedPeerPubHex)
	if err != nil {
		return rankMetrics{}, fmt.Errorf("rank %d: %w", rank, err)
	}

	// Step 2: Metal 4 GPU fill of local tensor slice.
	fillElapsed, err := gpu.Fill()
	if err != nil {
		return rankMetrics{}, fmt.Errorf("rank %d gpu fill: %w", rank, err)
	}

	localBytes := gpu.LocalBytes()
	remoteBytes := gpu.RemoteBytes()
	shards := partitionShards(len(localBytes), numStreams)

	// Step 3: Full-duplex multiplexed QUIC shard exchange.
	// Note: All bidirectional QUIC streams are opened before activating the
	// RFC 9221 datagram flow on the NWConnectionGroup.
	var (
		wg       sync.WaitGroup
		idMu     sync.Mutex
		idSet    = make(map[uint64]struct{}, numStreams)
		errCh    = make(chan error, numStreams*2)
		exchTime time.Duration
	)

	exchStart := time.Now()
	if isInitiator {
		for _, sh := range shards {
			wg.Add(1)
			go func(sRange shardRange) {
				defer wg.Done()
				s, err := conn.OpenStream(ctx)
				if err != nil {
					errCh <- fmt.Errorf("open stream shard %d: %w", sRange.Index, err)
					return
				}
				defer s.Close()

				idMu.Lock()
				idSet[s.StreamID()] = struct{}{}
				idMu.Unlock()

				if err := exchangeShardClient(ctx, s, localBytes[sRange.Offset:sRange.Offset+sRange.Length], remoteBytes[sRange.Offset:sRange.Offset+sRange.Length], sRange.Index); err != nil {
					errCh <- err
					return
				}
				if _, err := s.TransferReport(ctx); err != nil {
					errCh <- fmt.Errorf("stream %d transfer report: %w", s.StreamID(), err)
				}
			}(sh)
		}
	} else {
		for i := 0; i < numStreams; i++ {
			s, err := conn.AcceptStream(ctx)
			if err != nil {
				errCh <- fmt.Errorf("accept stream %d: %w", i, err)
				break
			}
			wg.Add(1)
			go func(stream *nwquic.Stream) {
				defer wg.Done()
				defer stream.Close()

				idMu.Lock()
				idSet[stream.StreamID()] = struct{}{}
				idMu.Unlock()

				if err := exchangeShardServer(ctx, stream, localBytes, remoteBytes, shards); err != nil {
					errCh <- err
					return
				}
				if _, err := stream.TransferReport(ctx); err != nil {
					errCh <- fmt.Errorf("stream %d transfer report: %w", stream.StreamID(), err)
				}
			}(s)
		}
	}
	wg.Wait()
	exchTime = time.Since(exchStart)

	close(errCh)
	for err := range errCh {
		return rankMetrics{}, fmt.Errorf("rank %d exchange: %w", rank, err)
	}

	if len(idSet) != numStreams {
		return rankMetrics{}, fmt.Errorf("rank %d: distinct stream IDs = %d, want %d", rank, len(idSet), numStreams)
	}
	streamIDs := make([]uint64, 0, len(idSet))
	for id := range idSet {
		streamIDs = append(streamIDs, id)
	}
	sort.Slice(streamIDs, func(i, j int) bool { return streamIDs[i] < streamIDs[j] })

	// Step 5: Metal 4 GPU reduce-add (local + remote -> reduced).
	reduceElapsed, err := gpu.ReduceAdd()
	if err != nil {
		return rankMetrics{}, fmt.Errorf("rank %d gpu reduce: %w", rank, err)
	}
	if err := gpu.VerifyReducedExact(); err != nil {
		return rankMetrics{}, fmt.Errorf("rank %d verify reduced: %w", rank, err)
	}
	digest := gpu.ReducedDigest()
	digestHex := hex.EncodeToString(digest[:])

	// Step 5: Exchange RFC 9221 control datagrams (barrier + reduced tensor digest parity).
	_, syncRTT, err := exchangeControlDatagram(ctx, conn, isInitiator, []byte("sync:reduced"))
	if err != nil {
		return rankMetrics{}, fmt.Errorf("rank %d sync datagram: %w", rank, err)
	}
	doneMsg := []byte("done:" + digestHex)
	gotDone, doneRTT, err := exchangeControlDatagram(ctx, conn, isInitiator, doneMsg)
	if err != nil {
		return rankMetrics{}, fmt.Errorf("rank %d done datagram: %w", rank, err)
	}
	peerDigestHex := strings.TrimPrefix(strings.TrimPrefix(string(gotDone), "ack:"), "done:")
	if peerDigestHex != digestHex {
		return rankMetrics{}, fmt.Errorf("rank %d: peer digest %s != local digest %s", rank, peerDigestHex, digestHex)
	}

	report, err := conn.TransferReport(ctx)
	if err != nil {
		return rankMetrics{}, fmt.Errorf("rank %d transfer report: %w", rank, err)
	}

	if !isInitiator {
		// Allow final datagram ack to flush before closing the server connection.
		time.Sleep(40 * time.Millisecond)
	}

	return rankMetrics{
		Rank:           rank,
		NodeID:         nodeID,
		GPUName:        gpu.caps.DeviceName,
		Attest:         attestRes,
		FillElapsed:    fillElapsed,
		ExchangeTime:   exchTime,
		ReduceElapsed:  reduceElapsed,
		SyncDatagramRT: syncRTT,
		DoneDatagramRT: doneRTT,
		StreamIDs:      streamIDs,
		ReducedDigest:  digest,
		PeerDigestHex:  peerDigestHex,
		Report:         report,
	}, nil
}

func exchangeShardClient(ctx context.Context, s *nwquic.Stream, sendBuf, recvBuf []byte, shardIdx uint32) error {
	var hdr [8]byte
	binary.BigEndian.PutUint32(hdr[0:4], shardIdx)
	binary.BigEndian.PutUint32(hdr[4:8], uint32(len(sendBuf)))

	writeErrCh := make(chan error, 1)
	go func() {
		if _, err := s.Write(hdr[:]); err != nil {
			writeErrCh <- fmt.Errorf("stream %d write header: %w", s.StreamID(), err)
			return
		}
		if _, err := s.Write(sendBuf); err != nil {
			writeErrCh <- fmt.Errorf("stream %d write shard %d: %w", s.StreamID(), shardIdx, err)
			return
		}
		if err := s.CloseWrite(); err != nil {
			writeErrCh <- fmt.Errorf("stream %d close-write: %w", s.StreamID(), err)
			return
		}
		writeErrCh <- nil
	}()

	if _, err := io.ReadFull(s, recvBuf); err != nil {
		return fmt.Errorf("stream %d read shard %d: %w", s.StreamID(), shardIdx, err)
	}
	select {
	case err := <-writeErrCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func exchangeShardServer(ctx context.Context, s *nwquic.Stream, localBytes, remoteBytes []byte, shards []shardRange) error {
	var hdr [8]byte
	if _, err := io.ReadFull(s, hdr[:]); err != nil {
		return fmt.Errorf("stream %d read header: %w", s.StreamID(), err)
	}
	shardIdx := binary.BigEndian.Uint32(hdr[0:4])
	shardLen := int(binary.BigEndian.Uint32(hdr[4:8]))
	if int(shardIdx) >= len(shards) {
		return fmt.Errorf("stream %d invalid shard index %d", s.StreamID(), shardIdx)
	}
	sh := shards[shardIdx]
	if shardLen != sh.Length {
		return fmt.Errorf("stream %d shard %d length %d != expected %d", s.StreamID(), shardIdx, shardLen, sh.Length)
	}

	sendBuf := localBytes[sh.Offset : sh.Offset+sh.Length]
	recvBuf := remoteBytes[sh.Offset : sh.Offset+sh.Length]

	writeErrCh := make(chan error, 1)
	go func() {
		if _, err := s.Write(sendBuf); err != nil {
			writeErrCh <- fmt.Errorf("stream %d write shard %d: %w", s.StreamID(), shardIdx, err)
			return
		}
		if err := s.CloseWrite(); err != nil {
			writeErrCh <- fmt.Errorf("stream %d close-write: %w", s.StreamID(), err)
			return
		}
		writeErrCh <- nil
	}()

	if _, err := io.ReadFull(s, recvBuf); err != nil {
		return fmt.Errorf("stream %d read shard %d: %w", s.StreamID(), shardIdx, err)
	}
	select {
	case err := <-writeErrCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
