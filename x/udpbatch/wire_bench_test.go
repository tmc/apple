//go:build darwin

package udpbatch_test

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"testing"

	"github.com/tmc/apple/x/udpbatch"
)

// BenchmarkWireSend measures batched vs single-syscall UDP send throughput to a
// non-loopback peer to validate BatchSize over a real NIC and wire path.
//
// Set UDPBATCH_WIRE_PEER=host:port (non-loopback) to enable. Optional:
// UDPBATCH_WIRE_SIZE sets datagram payload bytes (default 1200).
//
// Example:
//
//	UDPBATCH_WIRE_PEER=192.0.2.10:9999 go test -bench=BenchmarkWireSend -benchtime=3s ./x/udpbatch
func BenchmarkWireSend(b *testing.B) {
	peer := os.Getenv("UDPBATCH_WIRE_PEER")
	if peer == "" {
		b.Skip("set UDPBATCH_WIRE_PEER=host:port (non-loopback) to run wire benchmark")
	}

	raddr, err := net.ResolveUDPAddr("udp", peer)
	if err != nil {
		b.Fatalf("resolve UDPBATCH_WIRE_PEER=%q: %v", peer, err)
	}
	if raddr.IP.IsLoopback() {
		b.Fatalf("UDPBATCH_WIRE_PEER=%q resolves to loopback; wire benchmark requires a non-loopback peer", peer)
	}

	payloadSize := 1200
	if rawSize := os.Getenv("UDPBATCH_WIRE_SIZE"); rawSize != "" {
		n, err := strconv.Atoi(rawSize)
		if err != nil || n <= 0 {
			b.Fatalf("invalid UDPBATCH_WIRE_SIZE=%q", rawSize)
		}
		payloadSize = n
	}

	conn, err := net.DialUDP("udp", nil, raddr)
	if err != nil {
		b.Fatalf("dial %v: %v", raddr, err)
	}
	defer conn.Close()

	raw, err := conn.SyscallConn()
	if err != nil {
		b.Fatalf("SyscallConn: %v", err)
	}

	for _, batchSize := range []int{1, 4, 8, 16, udpbatch.BatchSize, 64} {
		b.Run(fmt.Sprintf("batch=%d", batchSize), func(b *testing.B) {
			if batchSize > 1 && !udpbatch.Available() {
				b.Skipf("udpbatch unavailable: %v", udpbatch.SelfTestError())
			}

			payloads := make([][]byte, batchSize)
			for i := range payloads {
				payloads[i] = make([]byte, payloadSize)
			}

			b.SetBytes(int64(batchSize * payloadSize))
			b.ResetTimer()

			var sent int64
			for i := 0; i < b.N; i++ {
				if batchSize == 1 {
					if _, err := conn.Write(payloads[0]); err != nil {
						b.Fatalf("Write: %v", err)
					}
					sent++
					continue
				}
				rem := payloads
				for len(rem) > 0 {
					n, err := udpbatch.Send(raw, rem)
					if err != nil {
						b.Fatalf("Send: %v", err)
					}
					if n == 0 {
						b.Fatal("Send accepted 0 datagrams")
					}
					sent += int64(n)
					rem = rem[n:]
				}
			}

			b.StopTimer()
			if sec := b.Elapsed().Seconds(); sec > 0 {
				b.ReportMetric(float64(sent)/sec, "pkt/s")
			}
		})
	}
}
