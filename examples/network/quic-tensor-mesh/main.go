//go:build darwin

// Command quic-tensor-mesh demonstrates headless PSK-authenticated multiplexed
// QUIC tensor shard transfer and RFC 9221 datagram round-trips over Apple's
// Network.framework using github.com/tmc/apple/x/nwquic.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/tmc/apple/x/nwquic"
)

type meshResult struct {
	Streams        int
	TotalBytes     int64
	Elapsed        time.Duration
	ThroughputMiBs float64
	StreamIDs      []uint64
	DatagramRTT    time.Duration
	Report         nwquic.TransferReport
}

func runMesh(ctx context.Context, numStreams int, totalBytes int64) (meshResult, error) {
	if numStreams < 1 {
		return meshResult{}, fmt.Errorf("streams must be >= 1, got %d", numStreams)
	}
	if totalBytes < int64(numStreams) {
		return meshResult{}, fmt.Errorf("totalBytes (%d) must be >= streams (%d)", totalBytes, numStreams)
	}

	cfg := nwquic.Config{
		ALPN:            "quic-tensor-mesh",
		PSK:             []byte("tensor-mesh-psk-0123456789abcdef"),
		Identity:        []byte("tensor-mesh-node"),
		MaxBidiStreams:  uint64(numStreams) + 8,
		EnableDatagrams: true,
	}

	ln, err := nwquic.ListenContext(ctx, "127.0.0.1:0", cfg)
	if err != nil {
		return meshResult{}, fmt.Errorf("listen: %w", err)
	}
	defer ln.Close()

	srvErrCh := make(chan error, 1)
	go func() {
		srvConn, err := ln.Accept(ctx)
		if err != nil {
			srvErrCh <- fmt.Errorf("accept: %w", err)
			return
		}
		defer srvConn.Close()

		var wg sync.WaitGroup
		errCh := make(chan error, numStreams)
		for i := 0; i < numStreams; i++ {
			s, err := srvConn.AcceptStream(ctx)
			if err != nil {
				errCh <- fmt.Errorf("accept stream %d: %w", i, err)
				break
			}
			wg.Add(1)
			go func(stream *nwquic.Stream) {
				defer wg.Done()
				defer stream.Close()
				h := sha256.New()
				if _, err := io.Copy(h, stream); err != nil {
					errCh <- fmt.Errorf("server stream %d read: %w", stream.StreamID(), err)
					return
				}
				sum := h.Sum(nil)
				if _, err := stream.Write(sum); err != nil {
					errCh <- fmt.Errorf("server stream %d write: %w", stream.StreamID(), err)
					return
				}
				if err := stream.CloseWrite(); err != nil {
					errCh <- fmt.Errorf("server stream %d close-write: %w", stream.StreamID(), err)
				}
			}(s)
		}
		wg.Wait()
		close(errCh)
		for err := range errCh {
			srvErrCh <- err
			return
		}

		// Echo one QUIC datagram for RTT and RFC 9221 verification.
		dg, err := srvConn.ReceiveDatagram(ctx)
		if err != nil {
			srvErrCh <- fmt.Errorf("server receive datagram: %w", err)
			return
		}
		reply := append([]byte("ack:"), dg...)
		if err := srvConn.SendDatagram(ctx, reply); err != nil {
			srvErrCh <- fmt.Errorf("server send datagram: %w", err)
			return
		}
		// Allow the reply datagram to flush before closing the server connection.
		time.Sleep(50 * time.Millisecond)
		srvErrCh <- nil
	}()

	cliConn, err := nwquic.Dial(ctx, ln.Addr().String(), cfg)
	if err != nil {
		return meshResult{}, fmt.Errorf("dial: %w", err)
	}
	defer cliConn.Close()

	// Partition totalBytes across numStreams synthetic float32-like tensor shards.
	baseShard := totalBytes / int64(numStreams)
	remainder := totalBytes % int64(numStreams)

	shards := make([][]byte, numStreams)
	wantSums := make([][sha256.Size]byte, numStreams)
	for i := 0; i < numStreams; i++ {
		sz := baseShard
		if int64(i) < remainder {
			sz++
		}
		buf := make([]byte, sz)
		fillTensorShard(buf, uint32(i))
		shards[i] = buf
		wantSums[i] = sha256.Sum256(buf)
	}

	var (
		wg       sync.WaitGroup
		idMu     sync.Mutex
		idSet    = make(map[uint64]struct{}, numStreams)
		cliErrCh = make(chan error, numStreams)
	)

	start := time.Now()
	for i := 0; i < numStreams; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			s, err := cliConn.OpenStream(ctx)
			if err != nil {
				cliErrCh <- fmt.Errorf("open stream %d: %w", idx, err)
				return
			}
			defer s.Close()

			idMu.Lock()
			idSet[s.StreamID()] = struct{}{}
			idMu.Unlock()

			if _, err := s.Write(shards[idx]); err != nil {
				cliErrCh <- fmt.Errorf("stream %d write: %w", s.StreamID(), err)
				return
			}
			if err := s.CloseWrite(); err != nil {
				cliErrCh <- fmt.Errorf("stream %d close-write: %w", s.StreamID(), err)
				return
			}
			gotSum, err := io.ReadAll(s)
			if err != nil {
				cliErrCh <- fmt.Errorf("stream %d read sha256: %w", s.StreamID(), err)
				return
			}
			if !bytes.Equal(gotSum, wantSums[idx][:]) {
				cliErrCh <- fmt.Errorf("stream %d sha256 mismatch: got %x want %x", s.StreamID(), gotSum, wantSums[idx])
				return
			}
			if _, err := s.TransferReport(ctx); err != nil {
				cliErrCh <- fmt.Errorf("stream %d transfer report: %w", s.StreamID(), err)
			}
		}(i)
	}
	wg.Wait()
	elapsed := time.Since(start)

	close(cliErrCh)
	for err := range cliErrCh {
		return meshResult{}, err
	}

	if len(idSet) != numStreams {
		return meshResult{}, fmt.Errorf("distinct stream IDs = %d, want %d", len(idSet), numStreams)
	}
	streamIDs := make([]uint64, 0, len(idSet))
	for id := range idSet {
		streamIDs = append(streamIDs, id)
	}
	sort.Slice(streamIDs, func(i, j int) bool { return streamIDs[i] < streamIDs[j] })

	// Measure QUIC datagram round-trip on the same multiplexed connection.
	ping := []byte("tensor-mesh-sync-ping")
	dgStart := time.Now()
	if err := cliConn.SendDatagram(ctx, ping); err != nil {
		return meshResult{}, fmt.Errorf("send datagram: %w", err)
	}
	pong, err := cliConn.ReceiveDatagram(ctx)
	if err != nil {
		return meshResult{}, fmt.Errorf("receive datagram: %w", err)
	}
	dgRTT := time.Since(dgStart)
	wantPong := append([]byte("ack:"), ping...)
	if !bytes.Equal(pong, wantPong) {
		return meshResult{}, fmt.Errorf("datagram reply = %q, want %q", pong, wantPong)
	}

	report, err := cliConn.TransferReport(ctx)
	if err != nil {
		return meshResult{}, fmt.Errorf("transfer report: %w", err)
	}

	if err := <-srvErrCh; err != nil {
		return meshResult{}, err
	}

	mib := float64(totalBytes) / (1024 * 1024)
	return meshResult{
		Streams:        numStreams,
		TotalBytes:     totalBytes,
		Elapsed:        elapsed,
		ThroughputMiBs: mib / elapsed.Seconds(),
		StreamIDs:      streamIDs,
		DatagramRTT:    dgRTT,
		Report:         report,
	}, nil
}

// fillTensorShard populates buf with deterministic non-zero words representing a tensor shard.
func fillTensorShard(buf []byte, shard uint32) {
	var state uint32 = 0x9e3779b9 ^ (shard+1)*0x85ebca6b
	i := 0
	for ; i+4 <= len(buf); i += 4 {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5
		binary.LittleEndian.PutUint32(buf[i:], state)
	}
	for ; i < len(buf); i++ {
		buf[i] = byte(state >> uint((i%4)*8))
	}
}

func main() {
	streams := flag.Int("streams", 4, "number of concurrent bidirectional QUIC streams")
	totalMiB := flag.Int("mib", 16, "total tensor payload size in MiB")
	timeout := flag.Duration("timeout", 25*time.Second, "overall operation timeout")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	res, err := runMesh(ctx, *streams, int64(*totalMiB)<<20)
	if err != nil {
		log.Fatalf("quic-tensor-mesh: %v", err)
	}

	fmt.Printf("QUIC tensor mesh complete (headless PSK loopback)\n")
	fmt.Printf("  streams:        %d (distinct IDs: %v)\n", res.Streams, res.StreamIDs)
	fmt.Printf("  payload:        %.2f MiB (%d bytes), SHA-256 parity OK on all streams\n", float64(res.TotalBytes)/(1024*1024), res.TotalBytes)
	fmt.Printf("  elapsed:        %v\n", res.Elapsed.Round(time.Microsecond))
	fmt.Printf("  throughput:     %.2f MiB/s\n", res.ThroughputMiBs)
	fmt.Printf("  datagram RTT:   %v (RFC 9221 QUIC DATAGRAM round-trip OK)\n", res.DatagramRTT.Round(time.Microsecond))
	fmt.Printf("  transfer report: sentApp=%d recvApp=%d sentWire=%d recvWire=%d retrans=%d minRTT=%v smoothedRTT=%v paths=%d\n",
		res.Report.SentAppBytes,
		res.Report.ReceivedAppBytes,
		res.Report.SentWireBytes,
		res.Report.ReceivedWireBytes,
		res.Report.RetransmittedBytes,
		res.Report.MinRTT,
		res.Report.SmoothedRTT,
		res.Report.PathCount,
	)
}
