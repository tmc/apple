package jaccl

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// strictUCTransport is an in-memory bidirectional UC wire pair that implements
// wireTransport with strict unreliable-connected semantics:
//   - A send arriving after the peer has entered the operation (posted its
//     first send in that op epoch, meaning its initial receive window was
//     armed) with no armed receive on the peer is silently dropped (counted in
//     peer.drops), matching real IB/RoCE UC hardware with no RNR.
//   - Completions are delivered in strict FIFO posting order per direction.
//   - Wire bytes sent are counted atomically for bandwidth/movement tests.
type strictUCTransport struct {
	peer     int
	slotSize int
	send     []byte
	recv     []byte

	mu           *sync.Mutex
	opEpoch      uint32
	sentInOp     uint32
	poison       error
	remote       *strictUCTransport
	armed        []strictUCWork
	pendingSends []strictUCSend
	cq           []wireCompletion
	cqNotify     chan struct{}
	scratch      [2 * nativeSlotDepth]wireCompletion

	// Test hooks for negative controls and spies.
	noGrace      bool
	injectStatus int32
	injectAfter  int
	sendCount    int
	onSend       func(id uint64, data []byte)
	bytesSent    atomic.Int64
	drops        atomic.Int64
}

type strictUCWork struct {
	slot   int
	length int
	id     uint64
}

type strictUCSend struct {
	opEpoch uint32
	id      uint64
	length  int
	data    []byte
}

func newStrictUCTransportPair(rankA, rankB, slotSize int) (*strictUCTransport, *strictUCTransport) {
	if slotSize <= 0 {
		slotSize = nativeSlotBytes
	}
	mu := &sync.Mutex{}
	a := &strictUCTransport{
		peer:     rankB,
		slotSize: slotSize,
		send:     make([]byte, nativeSlotDepth*slotSize),
		recv:     make([]byte, nativeSlotDepth*slotSize),
		mu:       mu,
		cqNotify: make(chan struct{}, 1),
	}
	b := &strictUCTransport{
		peer:     rankA,
		slotSize: slotSize,
		send:     make([]byte, nativeSlotDepth*slotSize),
		recv:     make([]byte, nativeSlotDepth*slotSize),
		mu:       mu,
		cqNotify: make(chan struct{}, 1),
	}
	a.remote = b
	b.remote = a
	return a, b
}

func (t *strictUCTransport) peerID() int     { return t.peer }
func (t *strictUCTransport) slotBytes() int  { return t.slotSize }
func (t *strictUCTransport) sendBuf() []byte                                 { return t.send }
func (t *strictUCTransport) recvBuf() []byte                                 { return t.recv }
func (t *strictUCTransport) hasDirectSend() bool                             { return false }
func (t *strictUCTransport) hasDirectRecv() bool                             { return false }
func (t *strictUCTransport) postDirectRecv(offset, length int, id uint64) error { return ErrUnsupported }
func (t *strictUCTransport) postDirectSend(offset, length int, id uint64) error { return ErrUnsupported }

func (t *strictUCTransport) beginOp() (uint32, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.poison != nil {
		return 0, fmt.Errorf("strict uc link to peer %d: %w: %w", t.peer, ErrPoisoned, t.poison)
	}
	t.opEpoch++
	if t.opEpoch == 0 {
		t.opEpoch = 1
	}
	return t.opEpoch, nil
}

func (t *strictUCTransport) failWire(err error) error {
	t.mu.Lock()
	if err != nil && t.poison == nil {
		t.poison = err
	}
	t.mu.Unlock()
	return err
}

func (t *strictUCTransport) postRecv(slot, length int, id uint64) error {
	if slot < 0 || slot >= nativeSlotDepth || length < 0 || length > t.slotSize {
		return fmt.Errorf("strict uc postRecv slot=%d len=%d: %w", slot, length, ErrProtocol)
	}
	t.mu.Lock()
	t.armed = append(t.armed, strictUCWork{slot: slot, length: length, id: id})
	t.remote.matchLocked()
	t.mu.Unlock()
	return nil
}

func (t *strictUCTransport) postSend(slot, length int, id uint64) error {
	if slot < 0 || slot >= nativeSlotDepth || length < 0 || length > t.slotSize {
		return fmt.Errorf("strict uc postSend slot=%d len=%d: %w", slot, length, ErrProtocol)
	}
	t.bytesSent.Add(int64(length))

	so := slot * t.slotSize
	if t.onSend != nil {
		t.onSend(id, t.send[so:so+length])
	}
	// Fast path when remote already has a receive armed: avoid allocating a
	// staging copy so zero-alloc steady-state tests stay at 0 allocs/op.
	t.mu.Lock()
	ep := decodeWorkID(id).Epoch
	if ep > t.sentInOp {
		t.sentInOp = ep
	}
	peer := t.remote
	if len(t.pendingSends) == 0 && len(peer.armed) > 0 {
		t.deliverLocked(id, length, t.send[so:so+length])
	} else {
		cp := make([]byte, length)
		copy(cp, t.send[so:so+length])
		t.pendingSends = append(t.pendingSends, strictUCSend{
			opEpoch: ep,
			id:      id,
			length:  length,
			data:    cp,
		})
		t.matchLocked()
	}
	// Posting a send means this side has finished arming its initial window
	// for ep, so any pending prefix sends from the peer can now be matched.
	peer.matchLocked()
	t.mu.Unlock()
	return nil
}

func (t *strictUCTransport) deliverLocked(id uint64, length int, data []byte) {
	peer := t.remote
	w := peer.armed[0]
	n := copy(peer.armed, peer.armed[1:])
	peer.armed = peer.armed[:n]
	// Model Apple IOUserRDMA exact receive-length check: any mismatch between
	// incoming send length and posted recv SGE length fails with
	// IBV_WC_LOC_LEN_ERR (status=1).
	if length != w.length {
		peer.enqueueCQLocked(wireCompletion{ID: w.id, Kind: workRecv, Bytes: length, Success: false, Status: 1})
	} else {
		ro := w.slot * peer.slotSize
		copy(peer.recv[ro:ro+length], data)
		peer.enqueueCQLocked(wireCompletion{ID: w.id, Kind: workRecv, Bytes: length, Success: true})
	}
	t.completeSendLocked(id, length)
}

func (t *strictUCTransport) completeSendLocked(id uint64, length int) {
	t.sendCount++
	ok := true
	status := int32(0)
	if t.injectStatus != 0 && t.sendCount > t.injectAfter {
		ok = false
		status = t.injectStatus
	}
	t.enqueueCQLocked(wireCompletion{ID: id, Kind: workSend, Bytes: length, Success: ok, Status: status})
}

func (t *strictUCTransport) matchLocked() {
	peer := t.remote
	for len(t.pendingSends) > 0 {
		s := t.pendingSends[0]
		if len(peer.armed) > 0 {
			t.pendingSends = t.pendingSends[1:]
			t.deliverLocked(s.id, s.length, s.data)
			continue
		}
		// Operation-boundary grace: hold the initial un-ordered prefix until
		// the peer has entered this op (posted its first send in s.opEpoch).
		if !t.noGrace && peer.sentInOp < s.opEpoch {
			return
		}
		// Strict UC: peer has entered this op and has no receive armed -> drop!
		t.pendingSends = t.pendingSends[1:]
		peer.drops.Add(1)
		t.completeSendLocked(s.id, s.length)
	}
}

func (t *strictUCTransport) enqueueCQLocked(wc wireCompletion) {
	t.cq = append(t.cq, wc)
	select {
	case t.cqNotify <- struct{}{}:
	default:
	}
}

func (t *strictUCTransport) poll(ctx context.Context, maxCompletions int) ([]wireCompletion, error) {
	if maxCompletions <= 0 || maxCompletions > len(t.scratch) {
		maxCompletions = len(t.scratch)
	}
	for {
		t.mu.Lock()
		if len(t.cq) > 0 {
			n := min(maxCompletions, len(t.cq))
			copy(t.scratch[:n], t.cq[:n])
			remaining := copy(t.cq, t.cq[n:])
			t.cq = t.cq[:remaining]
			if len(t.cq) > 0 {
				select {
				case t.cqNotify <- struct{}{}:
				default:
				}
			}
			t.mu.Unlock()
			return t.scratch[:n], nil
		}
		t.mu.Unlock()

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-t.cqNotify:
		}
	}
}

func TestStrictUCDepth4CausalPipeline(t *testing.T) {
	// Use a small slotSize (1024) so a 12 KiB payload exercises 12 pipelined
	// chunks (3 full depth=4 rotations), plus a 512 B payload for the 1-chunk
	// fast path.
	const slotSize = 1024
	for _, size := range []int{512, 1024, 1025, 12*1024 + 37} {
		t.Run(fmt.Sprintf("bytes=%d", size), func(t *testing.T) {
			a, b := newStrictUCTransportPair(0, 1, slotSize)
			srcA := make([]byte, size)
			srcB := make([]byte, size)
			dstA := make([]byte, size)
			dstB := make([]byte, size)
			for i := range srcA {
				srcA[i] = byte(i*3 + 1)
				srcB[i] = byte(i*7 + 5)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			errCh := make(chan error, 2)
			go func() { errCh <- wireExchangeInto(ctx, a, srcA, dstA, 0) }()
			go func() { errCh <- wireExchangeInto(ctx, b, srcB, dstB, 0) }()
			for range 2 {
				if err := <-errCh; err != nil {
					t.Fatal(err)
				}
			}
			if !bytes.Equal(dstA, srcB) || !bytes.Equal(dstB, srcA) {
				t.Fatal("bidirectional exchange payload mismatch")
			}
			if a.drops.Load() != 0 || b.drops.Load() != 0 {
				t.Fatalf("strict UC drops a=%d b=%d, want 0", a.drops.Load(), b.drops.Load())
			}

			// Also verify unidirectional wireSend / wireRecv with 1-byte credit acks.
			recvB := make([]byte, size)
			go func() { errCh <- wireSend(ctx, a, srcA) }()
			go func() { errCh <- wireRecv(ctx, b, recvB) }()
			for range 2 {
				if err := <-errCh; err != nil {
					t.Fatal(err)
				}
			}
			if !bytes.Equal(recvB, srcA) {
				t.Fatal("unidirectional send/recv payload mismatch")
			}
			if a.drops.Load() != 0 || b.drops.Load() != 0 {
				t.Fatalf("strict UC send/recv drops a=%d b=%d, want 0", a.drops.Load(), b.drops.Load())
			}
		})
	}
}

func TestStrictUCDepth4RejectsCreditFreeDriver(t *testing.T) {
	// Negative control (I6): a pipeline with credit > nativeSlotDepth sends
	// chunks before the receiver can re-arm slots, causing strictUCTransport to
	// drop sends.
	const slotSize = 256
	a, b := newStrictUCTransportPair(0, 1, slotSize)
	a.noGrace = true
	payload := make([]byte, 16*slotSize)
	dst := make([]byte, len(payload))

	broken := wirePipeline[*strictUCTransport, copyConsumer]{
		t:          a,
		consume:    copyConsumer{dst: dst},
		payload:    payload,
		epoch:      1,
		peer:       1,
		slotStride: slotSize,
		chunkSize:  slotSize,
		chunks:     16,
		credit:     16,
	}
	if err := broken.advance(context.Background()); err != nil {
		t.Fatal(err)
	}
	if b.drops.Load() == 0 {
		t.Fatal("credit-free driver caused 0 drops; strict UC depth=4 adjudication is vacuous")
	}
}

func TestStrictUCDepth4MidChunkPoisonFailsClosed(t *testing.T) {
	const slotSize = 512
	a, b := newStrictUCTransportPair(0, 1, slotSize)
	a.injectStatus = 4 // IBV_WC_LOC_PROT_ERR after 2 sends
	a.injectAfter = 2

	payload := make([]byte, 8*slotSize)
	dstA := make([]byte, len(payload))
	dstB := make([]byte, len(payload))

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	errA := make(chan error, 1)
	errB := make(chan error, 1)
	go func() { errA <- wireExchangeInto(ctx, a, payload, dstA, 0) }()
	go func() { errB <- wireExchangeInto(ctx, b, payload, dstB, 0) }()

	firstErr := <-errA
	if !errors.Is(firstErr, ErrProtocol) {
		t.Fatalf("mid-chunk failure error = %v, want ErrProtocol", firstErr)
	}
	// Subsequent operation on poisoned link must fail closed immediately with ErrPoisoned.
	secondErr := wireExchangeInto(context.Background(), a, payload[:slotSize], dstA[:slotSize], 0)
	if !errors.Is(secondErr, ErrPoisoned) {
		t.Fatalf("post-failure op error = %v, want ErrPoisoned", secondErr)
	}
	<-errB
}

func TestStrictUCDepth4StaleGenerationRejected(t *testing.T) {
	const slotSize = 256
	a, _ := newStrictUCTransportPair(0, 1, slotSize)
	staleID, err := workID{Epoch: 99, Peer: 1, Kind: workRecv, Slot: 0, Generation: 0}.encode()
	if err != nil {
		t.Fatal(err)
	}
	p := wirePipeline[*strictUCTransport, discardConsumer]{
		t:          a,
		consume:    discardConsumer{},
		payload:    make([]byte, slotSize),
		epoch:      1,
		peer:       1,
		slotStride: slotSize,
		chunkSize:  slotSize,
		chunks:     1,
		credit:     nativeSendCredit,
		recvArmed:  1,
	}
	err = p.apply(wireCompletion{ID: staleID, Kind: workRecv, Bytes: slotSize, Success: true})
	if !errors.Is(err, ErrProtocol) {
		t.Fatalf("stale generation error = %v, want ErrProtocol", err)
	}
}

func TestStrictUCDepth4Fused2RankAllReduceZeroAllocs(t *testing.T) {
	const nbytes = 16384
	a, b := newStrictUCTransportPair(0, 1, nativeSlotBytes)
	src0 := make([]byte, nbytes)
	src1 := make([]byte, nbytes)
	dst0 := make([]byte, nbytes)
	dst1 := make([]byte, nbytes)
	for i := 0; i < nbytes/4; i++ {
		binary.LittleEndian.PutUint32(src0[4*i:], math.Float32bits(float32(i)*0.25+1.5))
		binary.LittleEndian.PutUint32(src1[4*i:], math.Float32bits(float32(i)*0.5-0.25))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	errCh := make(chan error, 2)
	go func() {
		errCh <- driveWire(ctx, a, reduceChunkConsumer{dst: dst0, src: src0, dtype: Float32, op: Sum, rank: 0}, src0, 0)
	}()
	go func() {
		errCh <- driveWire(ctx, b, reduceChunkConsumer{dst: dst1, src: src1, dtype: Float32, op: Sum, rank: 1}, src1, 0)
	}()
	for range 2 {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(dst0, dst1) {
		t.Fatal("rank 0 and rank 1 fused 2-rank allReduce outputs differ")
	}
	// Verify zero allocations on a self-loopback strictUCTransport.
	loop, _ := newStrictUCTransportPair(0, 0, nativeSlotBytes)
	loop.remote = loop
	c := reduceChunkConsumer{dst: dst0, src: src0, dtype: Float32, op: Sum, rank: 0}
	if err := driveWire(ctx, loop, c, src0, 0); err != nil {
		t.Fatal(err)
	}
	allocs := testing.AllocsPerRun(100, func() {
		if err := driveWire(ctx, loop, c, src0, 0); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("fused 2-rank driveWire steady-state allocs = %v, want 0", allocs)
	}
}

func TestStrictUCDepth4BackToBackSkewedExactLength(t *testing.T) {
	// Apple IOUserRDMA enforces exact SGE length matching on recv WRs
	// (mismatched recv length fails with IBV_WC_LOC_LEN_ERR, status=1), so
	// receives are posted per-op with exact chunk lengths while link-level
	// flow control absorbs op-boundary skew. Verify back-to-back skewed ops
	// across varying sizes complete with 0 drops and exact length parity.
	const slotSize = 512
	sizes := []int{31, 256, 6*slotSize + 17, 1, 4 * slotSize}
	a, b := newStrictUCTransportPair(0, 1, slotSize)

	srcsA := make([][]byte, len(sizes))
	srcsB := make([][]byte, len(sizes))
	dstsA := make([][]byte, len(sizes))
	dstsB := make([][]byte, len(sizes))
	for op, size := range sizes {
		srcsA[op] = make([]byte, size)
		srcsB[op] = make([]byte, size)
		dstsA[op] = make([]byte, size)
		dstsB[op] = make([]byte, size)
		for i := range size {
			srcsA[op][i] = byte(op*13 + i*3 + 1)
			srcsB[op][i] = byte(op*17 + i*5 + 2)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	errCh := make(chan error, 2)
	go func() {
		for op := range sizes {
			if err := wireExchangeInto(ctx, a, srcsA[op], dstsA[op], 0); err != nil {
				errCh <- fmt.Errorf("rank 0 op %d: %w", op, err)
				return
			}
		}
		errCh <- nil
	}()
	go func() {
		for op := range sizes {
			if op > 0 {
				time.Sleep(100 * time.Microsecond)
			}
			if err := wireExchangeInto(ctx, b, srcsB[op], dstsB[op], 0); err != nil {
				errCh <- fmt.Errorf("rank 1 op %d: %w", op, err)
				return
			}
		}
		errCh <- nil
	}()
	for range 2 {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
	if a.drops.Load() != 0 || b.drops.Load() != 0 {
		t.Fatalf("skewed back-to-back drops a=%d b=%d, want 0", a.drops.Load(), b.drops.Load())
	}
	for op := range sizes {
		if !bytes.Equal(dstsA[op], srcsB[op]) || !bytes.Equal(dstsB[op], srcsA[op]) {
			t.Fatalf("op %d payload mismatch", op)
		}
	}
}

func TestStrictUCExactLengthMismatchProducesLocLenErr(t *testing.T) {
	// Negative control modeling Apple IOUserRDMA: posting a 512 KiB recv SGE
	// and receiving a 31-byte send fails with IBV_WC_LOC_LEN_ERR (status=1).
	a, b := newStrictUCTransportPair(0, 1, nativeSlotBytes)
	recvID, err := workID{Epoch: 1, Peer: 0, Kind: workRecv, Slot: 0, Generation: 0}.encode()
	if err != nil {
		t.Fatal(err)
	}
	sendID, err := workID{Epoch: 1, Peer: 1, Kind: workSend, Slot: 0, Generation: 0}.encode()
	if err != nil {
		t.Fatal(err)
	}
	if err := b.postRecv(0, nativeSlotBytes, recvID); err != nil {
		t.Fatal(err)
	}
	if err := a.postSend(0, 31, sendID); err != nil {
		t.Fatal(err)
	}
	wrs, err := b.poll(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(wrs) != 1 || wrs[0].Success || wrs[0].Status != 1 {
		t.Fatalf("mismatched recv completion = %+v, want Success=false Status=1 (IBV_WC_LOC_LEN_ERR)", wrs)
	}
}

func TestStrictUCDepth4OpEpochWrapAround(t *testing.T) {
	// H5: opEpoch must wrap ^uint32(0) -> 1 (skipping 0) cleanly.
	const slotSize = 256
	a, b := newStrictUCTransportPair(0, 1, slotSize)
	a.opEpoch = ^uint32(0)
	b.opEpoch = ^uint32(0)

	srcA := bytes.Repeat([]byte{0x11}, 3*slotSize)
	srcB := bytes.Repeat([]byte{0x22}, 3*slotSize)
	dstA := make([]byte, len(srcA))
	dstB := make([]byte, len(srcB))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	errCh := make(chan error, 2)
	go func() { errCh <- wireExchangeInto(ctx, a, srcA, dstA, 0) }()
	go func() { errCh <- wireExchangeInto(ctx, b, srcB, dstB, 0) }()
	for range 2 {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
	if a.opEpoch != 1 || b.opEpoch != 1 {
		t.Fatalf("opEpoch after wrap = (%d, %d), want (1, 1)", a.opEpoch, b.opEpoch)
	}
	if !bytes.Equal(dstA, srcB) || !bytes.Equal(dstB, srcA) {
		t.Fatal("payload mismatch after opEpoch wrap")
	}
	if a.drops.Load() != 0 || b.drops.Load() != 0 {
		t.Fatalf("drops = (%d, %d), want (0, 0)", a.drops.Load(), b.drops.Load())
	}
}

func TestStrictUCDepth4ChunkLimitBoundary(t *testing.T) {
	// H5: chunks == workIDGenerationMax+1 (65536) is accepted; 65537 is rejected
	// with ErrProtocol before touching the wire.
	const slotSize = 1
	const maxChunks = workIDGenerationMax + 1

	a, b := newStrictUCTransportPair(0, 1, slotSize)

	tooBig := make([]byte, maxChunks+1)
	if err := wireExchangeInto(context.Background(), a, tooBig, make([]byte, len(tooBig)), 0); !errors.Is(err, ErrProtocol) {
		t.Fatalf("chunks=%d error = %v, want ErrProtocol", maxChunks+1, err)
	}
	// Rejection happens before beginOp, so link must not be poisoned.
	if a.poison != nil {
		t.Fatalf("chunk-limit rejection poisoned link: %v", a.poison)
	}

	// Exact maxChunks = 65536 succeeds end-to-end with 0 drops.
	srcA := make([]byte, maxChunks)
	srcB := make([]byte, maxChunks)
	for i := range srcA {
		srcA[i] = byte(i)
		srcB[i] = byte(i ^ 0x5a)
	}
	dstA := make([]byte, maxChunks)
	dstB := make([]byte, maxChunks)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	errCh := make(chan error, 2)
	go func() { errCh <- wireExchangeInto(ctx, a, srcA, dstA, 0) }()
	go func() { errCh <- wireExchangeInto(ctx, b, srcB, dstB, 0) }()
	for range 2 {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(dstA, srcB) || !bytes.Equal(dstB, srcA) {
		t.Fatal("max-chunk exchange payload mismatch")
	}
	if a.drops.Load() != 0 || b.drops.Load() != 0 {
		t.Fatalf("max-chunk drops = (%d, %d), want (0, 0)", a.drops.Load(), b.drops.Load())
	}
}

func TestStrictUCDepth4CreditAckByteZeroed(t *testing.T) {
	// H5: 1-byte credit acks must zero sendBuf[so] instead of leaking stale
	// payload bytes from prior operations.
	const slotSize = 256
	a, b := newStrictUCTransportPair(0, 1, slotSize)

	// Poison receiver's sendBuf with non-zero stale bytes.
	for i := range b.send {
		b.send[i] = 0xAA
	}
	var nonZeroAck atomic.Int64
	b.onSend = func(_ uint64, data []byte) {
		if len(data) != creditAckBytes || data[0] != 0 {
			nonZeroAck.Add(1)
		}
	}

	src := bytes.Repeat([]byte{0x55}, 6*slotSize)
	dst := make([]byte, len(src))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	errCh := make(chan error, 2)
	go func() { errCh <- wireSend(ctx, a, src) }()
	go func() { errCh <- wireRecv(ctx, b, dst) }()
	for range 2 {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(dst, src) {
		t.Fatal("wireSend/wireRecv payload mismatch")
	}
	if got := nonZeroAck.Load(); got != 0 {
		t.Fatalf("observed %d non-zero credit ack sends, want 0", got)
	}
}
