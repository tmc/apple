//go:build darwin

// Command shm-tensor-ring demonstrates cross-process tensor descriptor
// streaming and wake-latency benchmarking over a shared mmap region using
// Darwin's os_sync_wait_on_address (OS_SYNC_WAIT_ON_ADDRESS_SHARED) via
// x/ossync, compared against a POSIX pipe baseline.
package main

import (
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/tmc/apple/x/ossync"
)

const (
	tensorDescSize = 64
	reqRingCap     = 256
	ackRingCap     = 64
	ringAlign      = 4096
)

// TensorDesc is a 64-byte fixed-size tensor metadata descriptor passed across
// processes without copying tensor payloads through the kernel.
type TensorDesc struct {
	Seq       uint64
	Timestamp int64
	SurfaceID uint32
	DType     uint32
	Offset    uint64
	NumBytes  uint64
	Shape     [4]uint32
	Checksum  uint64
}

func (d *TensorDesc) computeChecksum() uint64 {
	var h uint64 = 14695981039346656037
	mix := func(v uint64) {
		h ^= v
		h *= 1099511628211
	}
	mix(d.Seq)
	mix(uint64(d.Timestamp))
	mix(uint64(d.SurfaceID) | uint64(d.DType)<<32)
	mix(d.Offset)
	mix(d.NumBytes)
	mix(uint64(d.Shape[0]) | uint64(d.Shape[1])<<32)
	mix(uint64(d.Shape[2]) | uint64(d.Shape[3])<<32)
	return h
}

func (d *TensorDesc) encode(dst []byte) {
	d.Checksum = d.computeChecksum()
	binary.LittleEndian.PutUint64(dst[0:8], d.Seq)
	binary.LittleEndian.PutUint64(dst[8:16], uint64(d.Timestamp))
	binary.LittleEndian.PutUint32(dst[16:20], d.SurfaceID)
	binary.LittleEndian.PutUint32(dst[20:24], d.DType)
	binary.LittleEndian.PutUint64(dst[24:32], d.Offset)
	binary.LittleEndian.PutUint64(dst[32:40], d.NumBytes)
	binary.LittleEndian.PutUint32(dst[40:44], d.Shape[0])
	binary.LittleEndian.PutUint32(dst[44:48], d.Shape[1])
	binary.LittleEndian.PutUint32(dst[48:52], d.Shape[2])
	binary.LittleEndian.PutUint32(dst[52:56], d.Shape[3])
	binary.LittleEndian.PutUint64(dst[56:64], d.Checksum)
}

func decodeTensorDesc(src []byte) (TensorDesc, bool) {
	d := TensorDesc{
		Seq:       binary.LittleEndian.Uint64(src[0:8]),
		Timestamp: int64(binary.LittleEndian.Uint64(src[8:16])),
		SurfaceID: binary.LittleEndian.Uint32(src[16:20]),
		DType:     binary.LittleEndian.Uint32(src[20:24]),
		Offset:    binary.LittleEndian.Uint64(src[24:32]),
		NumBytes:  binary.LittleEndian.Uint64(src[32:40]),
		Shape: [4]uint32{
			binary.LittleEndian.Uint32(src[40:44]),
			binary.LittleEndian.Uint32(src[44:48]),
			binary.LittleEndian.Uint32(src[48:52]),
			binary.LittleEndian.Uint32(src[52:56]),
		},
		Checksum: binary.LittleEndian.Uint64(src[56:64]),
	}
	return d, d.Checksum == d.computeChecksum()
}

func alignUp(n, align int) int {
	return (n + align - 1) &^ (align - 1)
}

func shmLayout() (reqOff, ackOff, total int) {
	reqSize := alignUp(ossync.RingSize(reqRingCap, tensorDescSize), ringAlign)
	ackSize := alignUp(ossync.RingSize(ackRingCap, tensorDescSize), ringAlign)
	return 0, reqSize, reqSize + ackSize
}

func main() {
	role := flag.String("role", "producer", "process role: producer, consumer, or pipe-consumer")
	shmPath := flag.String("shm", "", "shared memory file path (used by -role=consumer)")
	count := flag.Int("count", 10000, "number of tensor descriptors to stream")
	benchSamples := flag.Int("bench-samples", 1000, "number of ping-pong samples for wake latency benchmark")
	warmup := flag.Int("warmup", 100, "number of warmup ping-pong iterations")
	timeout := flag.Duration("timeout", 20*time.Millisecond, "timeout duration for ETIMEDOUT verification")
	flag.Parse()

	switch *role {
	case "producer":
		if err := runProducer(*count, *warmup, *benchSamples, *timeout); err != nil {
			log.Fatal(err)
		}
	case "consumer":
		if err := runConsumer(*shmPath, *count, *warmup, *benchSamples); err != nil {
			log.Fatal(err)
		}
	case "pipe-consumer":
		if err := runPipeConsumer(*warmup, *benchSamples); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unknown role %q", *role)
	}
}

func runProducer(count, warmup, benchSamples int, timeoutDur time.Duration) error {
	dir, err := os.MkdirTemp("", "shm-tensor-ring-*")
	if err != nil {
		return fmt.Errorf("mkdirtemp: %w", err)
	}
	defer os.RemoveAll(dir)

	shmPath := filepath.Join(dir, "tensors.shm")
	reqOff, ackOff, total := shmLayout()

	f, err := os.OpenFile(shmPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("create shm: %w", err)
	}
	defer f.Close()
	if err := f.Truncate(int64(total)); err != nil {
		return fmt.Errorf("truncate shm: %w", err)
	}

	mem, err := syscall.Mmap(int(f.Fd()), 0, total, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return fmt.Errorf("mmap shm: %w", err)
	}
	defer syscall.Munmap(mem)

	reqRing, err := ossync.InitRing(mem[reqOff:ackOff], reqRingCap, tensorDescSize, ossync.Shared)
	if err != nil {
		return fmt.Errorf("init req ring: %w", err)
	}
	ackRing, err := ossync.InitRing(mem[ackOff:total], ackRingCap, tensorDescSize, ossync.Shared)
	if err != nil {
		return fmt.Errorf("init ack ring: %w", err)
	}

	// Spawn consumer subprocess using os.Args[0] -role=consumer.
	cmd := exec.Command(os.Args[0],
		"-role=consumer",
		"-shm="+shmPath,
		fmt.Sprintf("-count=%d", count),
		fmt.Sprintf("-warmup=%d", warmup),
		fmt.Sprintf("-bench-samples=%d", benchSamples),
	)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start consumer: %w", err)
	}

	// Wait for consumer ready signal on ackRing.
	var ackBuf [tensorDescSize]byte
	if err := ackRing.PopTimeout(ackBuf[:], 5*time.Second); err != nil {
		_ = cmd.Process.Kill()
		return fmt.Errorf("wait consumer ready: %w", err)
	}

	// Phase 1: Stream count tensor descriptors with 0 drops.
	var slot [tensorDescSize]byte
	streamStart := time.Now()
	for i := range count {
		desc := TensorDesc{
			Seq:       uint64(i),
			Timestamp: time.Now().UnixNano(),
			SurfaceID: uint32(1000 + (i % 16)),
			DType:     1, // FP16
			Offset:    uint64(i%16) * (4 * 1024 * 1024),
			NumBytes:  4 * 1024 * 1024,
			Shape:     [4]uint32{1, 32, 128, 128},
		}
		desc.encode(slot[:])
		if err := reqRing.PushTimeout(slot[:], 5*time.Second); err != nil {
			_ = cmd.Process.Kill()
			return fmt.Errorf("stream push %d: %w", i, err)
		}
	}
	// Wait for consumer stream completion ack.
	if err := ackRing.PopTimeout(ackBuf[:], 5*time.Second); err != nil {
		_ = cmd.Process.Kill()
		return fmt.Errorf("wait stream ack: %w", err)
	}
	streamElapsed := time.Since(streamStart)
	summary, ok := decodeTensorDesc(ackBuf[:])
	if !ok {
		return errors.New("corrupt stream ack checksum")
	}
	received := int(summary.Seq)
	drops := count - received

	// Phase 2: Benchmark cross-process wake latency via ossync Shared ping-pong.
	shmLatencies := make([]time.Duration, benchSamples)
	for i := range warmup + benchSamples {
		desc := TensorDesc{
			Seq:       uint64(i),
			Timestamp: time.Now().UnixNano(),
			DType:     1,
		}
		desc.encode(slot[:])
		t0 := time.Now()
		if err := reqRing.Push(slot[:]); err != nil {
			_ = cmd.Process.Kill()
			return fmt.Errorf("bench push %d: %w", i, err)
		}
		if err := ackRing.Pop(ackBuf[:]); err != nil {
			_ = cmd.Process.Kill()
			return fmt.Errorf("bench pop %d: %w", i, err)
		}
		rtt := time.Since(t0)
		if i >= warmup {
			shmLatencies[i-warmup] = rtt / 2
		}
	}

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("consumer exit: %w", err)
	}

	// Phase 3: Verify exact ETIMEDOUT timeout wake on empty shared ring.
	toStart := time.Now()
	toErr := reqRing.PopTimeout(ackBuf[:], timeoutDur)
	toElapsed := time.Since(toStart)
	if !errors.Is(toErr, ossync.ErrTimeout) || !errors.Is(toErr, syscall.ETIMEDOUT) {
		return fmt.Errorf("timeout check: got %v, want ErrTimeout/ETIMEDOUT", toErr)
	}

	// Phase 4: Benchmark POSIX pipe baseline across processes.
	pipeLatencies, err := benchPipeBaseline(warmup, benchSamples)
	if err != nil {
		return fmt.Errorf("pipe baseline: %w", err)
	}

	shmP50, shmP95, shmP99 := percentiles(shmLatencies)
	pipeP50, pipeP95, pipeP99 := percentiles(pipeLatencies)

	fmt.Printf("shm-tensor-ring: count=%d slot=%dB cap=%d warmup=%d samples=%d\n",
		count, tensorDescSize, reqRingCap, warmup, benchSamples)
	fmt.Printf("stream: sent=%d received=%d drops=%d elapsed=%v throughput=%.1f desc/s\n",
		count, received, drops, streamElapsed.Round(time.Microsecond), float64(count)/streamElapsed.Seconds())
	fmt.Printf("timeout: requested=%v elapsed=%v err=%q (ETIMEDOUT=%v)\n",
		timeoutDur, toElapsed.Round(time.Microsecond), toErr, errors.Is(toErr, syscall.ETIMEDOUT))
	fmt.Println()
	fmt.Printf("%-26s %10s %10s %10s\n", "TRANSPORT (1-WAY WAKE)", "P50", "P95", "P99")
	fmt.Printf("%-26s %10v %10v %10v\n", "x/ossync Shared mmap", shmP50, shmP95, shmP99)
	fmt.Printf("%-26s %10v %10v %10v\n", "POSIX pipe baseline", pipeP50, pipeP95, pipeP99)
	if shmP50 > 0 {
		fmt.Printf("\nossync vs pipe p50 ratio: %.2fx\n", float64(pipeP50)/float64(shmP50))
	}
	return nil
}

func runConsumer(shmPath string, count, warmup, benchSamples int) error {
	if shmPath == "" {
		return errors.New("consumer requires -shm path")
	}
	f, err := os.OpenFile(shmPath, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open shm: %w", err)
	}
	defer f.Close()

	reqOff, ackOff, total := shmLayout()
	mem, err := syscall.Mmap(int(f.Fd()), 0, total, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return fmt.Errorf("mmap shm: %w", err)
	}
	defer syscall.Munmap(mem)

	reqRing, err := ossync.OpenRing(mem[reqOff:ackOff])
	if err != nil {
		return fmt.Errorf("open req ring: %w", err)
	}
	ackRing, err := ossync.OpenRing(mem[ackOff:total])
	if err != nil {
		return fmt.Errorf("open ack ring: %w", err)
	}

	// Signal ready.
	var slot [tensorDescSize]byte
	ready := TensorDesc{Seq: 1}
	ready.encode(slot[:])
	if err := ackRing.Push(slot[:]); err != nil {
		return fmt.Errorf("push ready: %w", err)
	}

	// Phase 1: Receive and validate count tensor descriptors.
	received := 0
	for i := range count {
		if err := reqRing.PopTimeout(slot[:], 5*time.Second); err != nil {
			return fmt.Errorf("pop %d: %w", i, err)
		}
		desc, ok := decodeTensorDesc(slot[:])
		if !ok {
			return fmt.Errorf("checksum mismatch at seq %d", i)
		}
		if desc.Seq != uint64(i) {
			return fmt.Errorf("out-of-order seq: got %d, want %d", desc.Seq, i)
		}
		received++
	}

	done := TensorDesc{Seq: uint64(received)}
	done.encode(slot[:])
	if err := ackRing.Push(slot[:]); err != nil {
		return fmt.Errorf("push stream ack: %w", err)
	}

	// Phase 2: Echo ping-pong samples for wake latency measurement.
	for i := range warmup + benchSamples {
		if err := reqRing.Pop(slot[:]); err != nil {
			return fmt.Errorf("bench pop %d: %w", i, err)
		}
		if err := ackRing.Push(slot[:]); err != nil {
			return fmt.Errorf("bench push %d: %w", i, err)
		}
	}
	return nil
}

func benchPipeBaseline(warmup, samples int) ([]time.Duration, error) {
	reqR, reqW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer reqR.Close()
	defer reqW.Close()

	ackR, ackW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer ackR.Close()
	defer ackW.Close()

	cmd := exec.Command(os.Args[0],
		"-role=pipe-consumer",
		fmt.Sprintf("-warmup=%d", warmup),
		fmt.Sprintf("-bench-samples=%d", samples),
	)
	cmd.Stdin = reqR
	cmd.Stdout = ackW
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start pipe consumer: %w", err)
	}
	// Close child ends in parent.
	reqR.Close()
	ackW.Close()

	var tx, rx [tensorDescSize]byte
	// Wait for consumer ready byte.
	if _, err := io.ReadFull(ackR, rx[:]); err != nil {
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("pipe ready: %w", err)
	}

	latencies := make([]time.Duration, samples)
	for i := range warmup + samples {
		binary.LittleEndian.PutUint64(tx[0:8], uint64(i))
		t0 := time.Now()
		if _, err := reqW.Write(tx[:]); err != nil {
			_ = cmd.Process.Kill()
			return nil, fmt.Errorf("pipe write %d: %w", i, err)
		}
		if _, err := io.ReadFull(ackR, rx[:]); err != nil {
			_ = cmd.Process.Kill()
			return nil, fmt.Errorf("pipe read %d: %w", i, err)
		}
		rtt := time.Since(t0)
		if i >= warmup {
			latencies[i-warmup] = rtt / 2
		}
	}

	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("pipe consumer exit: %w", err)
	}
	return latencies, nil
}

func runPipeConsumer(warmup, samples int) error {
	var buf [tensorDescSize]byte
	if _, err := os.Stdout.Write(buf[:]); err != nil {
		return err
	}
	for range warmup + samples {
		if _, err := io.ReadFull(os.Stdin, buf[:]); err != nil {
			return err
		}
		if _, err := os.Stdout.Write(buf[:]); err != nil {
			return err
		}
	}
	return nil
}

func percentiles(samples []time.Duration) (p50, p95, p99 time.Duration) {
	if len(samples) == 0 {
		return 0, 0, 0
	}
	sorted := slices.Clone(samples)
	slices.Sort(sorted)
	at := func(p float64) time.Duration {
		idx := int(float64(len(sorted)-1) * p)
		return sorted[idx]
	}
	return at(0.50), at(0.95), at(0.99)
}
