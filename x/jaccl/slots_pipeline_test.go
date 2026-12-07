package jaccl

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"net"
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
	atomicEpoch  atomic.Uint32
	peerArrived  bool
	sentInOp     uint32
	poison       error
	remote       *strictUCTransport
	armed        []strictUCWork
	pendingSends []strictUCSend
	cq           []wireCompletion
	cqNotify     chan struct{}
	scratch      [2 * nativeSlotDepth]wireCompletion

	// Test hooks for negative controls and spies.
	noGrace        bool
	injectStatus   int32
	injectAfter    int
	dropSendAt     int // 1-based send index to start silently dropping on the wire (UC loss)
	dropCount      int // number of consecutive sends to drop starting at dropSendAt (defaults to 1 when dropSendAt > 0)
	sendCount      int
	onSend         func(id uint64, data []byte)
	closed         chan struct{}
	aborted        <-chan struct{}
	abortErr       func() error
	queryPeerEpoch func(ctx context.Context) (uint32, error)
	opTimeout      time.Duration
	bytesSent      atomic.Int64
	drops          atomic.Int64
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

func (t *strictUCTransport) peerID() int         { return t.peer }
func (t *strictUCTransport) slotBytes() int      { return t.slotSize }
func (t *strictUCTransport) sendBuf() []byte     { return t.send }
func (t *strictUCTransport) recvBuf() []byte     { return t.recv }
func (t *strictUCTransport) hasDirectSend() bool { return false }
func (t *strictUCTransport) hasDirectRecv() bool { return false }
func (t *strictUCTransport) postDirectRecv(offset, length int, id uint64) error {
	return ErrUnsupported
}
func (t *strictUCTransport) postDirectSend(offset, length int, id uint64) error {
	return ErrUnsupported
}

func (t *strictUCTransport) beginOp() (uint32, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.poison != nil {
		return 0, fmt.Errorf("strict uc link to peer %d: %w: %w", t.peer, ErrPoisoned, t.poison)
	}
	if t.aborted != nil {
		select {
		case <-t.aborted:
			err := t.peerAbortErr()
			if t.poison == nil {
				t.poison = err
			}
			return 0, err
		default:
		}
	}
	t.opEpoch++
	if t.opEpoch == 0 {
		t.opEpoch = 1
	}
	t.atomicEpoch.Store(t.opEpoch)
	t.peerArrived = false
	return t.opEpoch, nil
}

func (t *strictUCTransport) peerAbortErr() error {
	if t != nil && t.abortErr != nil {
		if err := t.abortErr(); err != nil {
			return err
		}
	}
	return ErrPeerAborted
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
	if t.dropSendAt > 0 {
		cnt := t.dropCount
		if cnt <= 0 {
			cnt = 1
		}
		seq := t.sendCount + 1
		if seq >= t.dropSendAt && seq < t.dropSendAt+cnt {
			// Model silent UC packet loss in flight: sender sees normal local send
			// completion, while peer's armed receive is never satisfied.
			peer.drops.Add(1)
			t.completeSendLocked(id, length)
			return
		}
	}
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
	var timer *time.Timer
	var timerC <-chan time.Time
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		t.mu.Lock()
		if len(t.cq) > 0 {
			n := min(maxCompletions, len(t.cq))
			copy(t.scratch[:n], t.cq[:n])
			remaining := copy(t.cq, t.cq[n:])
			t.cq = t.cq[:remaining]
			for i := 0; i < n; i++ {
				if t.scratch[i].Kind == workRecv && t.scratch[i].Success {
					t.peerArrived = true
				}
			}
			if len(t.cq) > 0 {
				select {
				case t.cqNotify <- struct{}{}:
				default:
				}
			}
			t.mu.Unlock()
			return t.scratch[:n], nil
		}
		arrived := t.peerArrived
		t.mu.Unlock()

		if timer == nil && t.opTimeout > 0 {
			if _, ok := ctx.Deadline(); !ok {
				timer = time.NewTimer(t.opTimeout)
				timerC = timer.C
			}
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-t.aborted:
			return nil, t.peerAbortErr()
		case <-t.closed:
			return nil, ErrClosed
		case <-timerC:
			if arrived {
				return nil, context.DeadlineExceeded
			}
			if t.queryPeerEpoch != nil {
				peerEpoch, err := t.queryPeerEpoch(ctx)
				if err != nil {
					if errors.Is(err, ErrPeerAborted) || ctx.Err() != nil {
						return nil, err
					}
					return nil, fmt.Errorf("query peer %d epoch: %w", t.peer, err)
				}
				if epochAtOrPast(peerEpoch, t.atomicEpoch.Load()) {
					return nil, context.DeadlineExceeded
				}
			}
			timer.Reset(t.opTimeout)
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

type strictUCGroupBackend struct {
	cfg          Config
	rank         int
	wire         *strictUCTransport
	coordinator  *coordinator
	peer         *controlPeer
	disableAbort bool
	epoch        uint32
	closeOnce    sync.Once
	closed       chan struct{}
	closeErr     error
	aborted      chan struct{}
	abortOnce    sync.Once
	abortErr     atomic.Pointer[error]
	onPeerAbort  func(error)
}

func (b *strictUCGroupBackend) peerAbortErr() error {
	if err := b.abortErr.Load(); err != nil && *err != nil {
		return *err
	}
	return ErrPeerAborted
}

func (b *strictUCGroupBackend) signalPeerAbort(err error) {
	if err == nil {
		err = ErrPeerAborted
	}
	b.abortOnce.Do(func() {
		b.abortErr.Store(&err)
		if b.aborted != nil {
			close(b.aborted)
		}
		if b.onPeerAbort != nil {
			b.onPeerAbort(err)
		}
	})
}

func (b *strictUCGroupBackend) abortPeers(reason error) {
	if b.disableAbort {
		return
	}
	msg := ""
	if reason != nil {
		msg = reason.Error()
	}
	if b.coordinator != nil {
		_ = b.coordinator.broadcastAbort(b.cfg, b.cfg.Rank, msg)
		return
	}
	if b.peer != nil {
		_ = b.peer.sendAbort(b.cfg, b.cfg.Rank, msg)
	}
}

func newStrictUCGroupPairWithOpts(t *testing.T, slotSize int, opTimeout time.Duration, enableAbort bool) (*Group, *Group, *strictUCTransport, *strictUCTransport) {
	t.Helper()
	a, b := newStrictUCTransportPair(0, 1, slotSize)
	a.opTimeout = opTimeout
	b.opTimeout = opTimeout

	ba := &strictUCGroupBackend{rank: 0, wire: a, disableAbort: !enableAbort, closed: make(chan struct{}), aborted: make(chan struct{})}
	bb := &strictUCGroupBackend{rank: 1, wire: b, disableAbort: !enableAbort, closed: make(chan struct{}), aborted: make(chan struct{})}
	a.closed = ba.closed
	b.closed = bb.closed
	a.aborted = ba.aborted
	b.aborted = bb.aborted
	a.abortErr = ba.peerAbortErr
	b.abortErr = bb.peerAbortErr

	g0 := &Group{rank: 0, size: 2, backend: ba}
	g1 := &Group{rank: 1, size: 2, backend: bb}
	ba.onPeerAbort = g0.poisonFromPeer
	bb.onPeerAbort = g1.poisonFromPeer

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen tcp abort coordinator: %v", err)
	}
	addr := ln.Addr().String()
	cfg0 := Config{Rank: 0, Size: 2, GroupID: "strict-uc", Coordinator: addr, Port: 1, Topology: Mesh(2), OpTimeout: opTimeout}
	cfg1 := Config{Rank: 1, Size: 2, GroupID: "strict-uc", Coordinator: addr, Port: 1, Topology: Mesh(2), OpTimeout: opTimeout}
	ba.cfg = cfg0
	bb.cfg = cfg1

	type coordRes struct {
		c   *coordinator
		err error
	}
	resCh := make(chan coordRes, 1)
	go func() {
		c, err := listenRendezvousWithListener(context.Background(), cfg0, ln)
		resCh <- coordRes{c: c, err: err}
	}()
	peer, err := dialRendezvous(context.Background(), cfg1)
	if err != nil {
		_ = ln.Close()
		t.Fatalf("dialRendezvous: %v", err)
	}
	res := <-resCh
	if res.err != nil {
		_ = peer.close()
		t.Fatalf("listenRendezvousWithListener: %v", res.err)
	}
	ba.coordinator = res.c
	bb.peer = peer
	ba.coordinator.startControlReader(cfg0, func(origin int, reason string) {
		ba.signalPeerAbort(formatPeerAbort(origin, reason))
	}, func(int) uint32 {
		return a.atomicEpoch.Load()
	})
	bb.peer.startControlReader(cfg1, bb.peer.incarnation, func(origin int, reason string) {
		bb.signalPeerAbort(formatPeerAbort(origin, reason))
	}, func(int) uint32 {
		return b.atomicEpoch.Load()
	}, nil)
	a.queryPeerEpoch = func(ctx context.Context) (uint32, error) {
		return ba.coordinator.queryPeerEpoch(ctx, cfg0, 1)
	}
	b.queryPeerEpoch = func(ctx context.Context) (uint32, error) {
		return bb.peer.queryEpoch(ctx, cfg1, bb.peer.incarnation, 0)
	}
	return g0, g1, a, b
}

func (b *strictUCGroupBackend) beginClose() {
	b.closeOnce.Do(func() {
		close(b.closed)
		var errs []error
		if b.coordinator != nil {
			errs = append(errs, b.coordinator.close())
		}
		if b.peer != nil {
			errs = append(errs, b.peer.close())
		}
		b.closeErr = errors.Join(errs...)
	})
}

func (b *strictUCGroupBackend) close() error {
	b.beginClose()
	return b.closeErr
}

func (b *strictUCGroupBackend) send(ctx context.Context, peer int, src []byte) error {
	return wireSend(ctx, b.wire, src)
}

func (b *strictUCGroupBackend) recv(ctx context.Context, peer int, dst []byte) error {
	return wireRecv(ctx, b.wire, dst)
}

func (b *strictUCGroupBackend) barrier(ctx context.Context) error {
	select {
	case <-b.aborted:
		return b.peerAbortErr()
	case <-b.closed:
		return ErrClosed
	default:
	}
	b.epoch++
	op := operation{Name: "barrier"}
	var err error
	if b.coordinator != nil {
		err = b.coordinator.agree(ctx, b.cfg, b.epoch, op)
	} else {
		err = b.peer.agree(ctx, b.cfg, b.epoch, op)
	}
	if err != nil {
		select {
		case <-b.aborted:
			return b.peerAbortErr()
		case <-b.closed:
			return ErrClosed
		default:
		}
		return err
	}
	return nil
}

func (b *strictUCGroupBackend) allGather(ctx context.Context, dst, src []byte) error {
	n := len(src)
	copy(dst[b.rank*n:(b.rank+1)*n], src)
	peerRank := 1 - b.rank
	return wireExchangeInto(ctx, b.wire, src, dst[peerRank*n:(peerRank+1)*n], 0)
}

func (b *strictUCGroupBackend) allReduce(ctx context.Context, dst, src []byte, dtype DType, op ReduceOp) error {
	return driveWire(ctx, b.wire, reduceChunkConsumer{
		dst:   dst,
		src:   src,
		dtype: dtype,
		op:    op,
		rank:  b.rank,
		alias: len(dst) > 0 && len(src) > 0 && &dst[0] == &src[0],
	}, src, 0)
}

func TestStrictUCDropBehavior(t *testing.T) {
	const (
		slotSize = 256
		deadline = 60 * time.Millisecond
		maxWait  = 500 * time.Millisecond
	)

	// On IB/RoCE Unreliable Connected (UC) transport, a single lost packet leaves
	// the receiver stalled in poll() while the sender may finish the affected op
	// (because recvDone+credit >= chunks). With out-of-band TCP coordinator abort,
	// when the stalled rank times out (via caller ctx deadline or built-in
	// OpTimeout), it sends frameAbort over TCP; the peer's background reader
	// poisons its group and unblocks any in-flight poll() with ErrPeerAborted.
	cases := []struct {
		name         string
		kind         string // "sendrecv" or "allreduce"
		payloadBytes int
		dropRank     int // 0 or 1
		dropSendAt   int // 1-based send index to drop on wire
		dropCount    int
	}{
		{
			name:         "send_phase_1drop",
			kind:         "sendrecv",
			payloadBytes: 8 * slotSize,
			dropRank:     0,
			dropSendAt:   2,
			dropCount:    1,
		},
		{
			name:         "recv_ack_phase_1drop",
			kind:         "sendrecv",
			payloadBytes: 8 * slotSize,
			dropRank:     1,
			dropSendAt:   2,
			dropCount:    1,
		},
		{
			name:         "allreduce_pipelined_1drop",
			kind:         "allreduce",
			payloadBytes: 12 * slotSize,
			dropRank:     0,
			dropSendAt:   2,
			dropCount:    1,
		},
		{
			name:         "allreduce_single_chunk_1drop",
			kind:         "allreduce",
			payloadBytes: slotSize,
			dropRank:     0,
			dropSendAt:   1,
			dropCount:    1,
		},
		{
			name:         "allreduce_pipelined_over_credit_drop",
			kind:         "allreduce",
			payloadBytes: 12 * slotSize,
			dropRank:     0,
			dropSendAt:   2,
			dropCount:    nativeSendCredit + 1,
		},
	}

	assertTimeoutOrPeerAbort := func(t *testing.T, rank int, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("rank %d err = nil, want DeadlineExceeded or ErrPeerAborted", rank)
		}
		if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, ErrPeerAborted) {
			t.Fatalf("rank %d err = %v, want DeadlineExceeded or ErrPeerAborted", rank, err)
		}
	}

	assertPoisoned := func(t *testing.T, rank int, g *Group) {
		t.Helper()
		if err := g.Barrier(context.Background()); !errors.Is(err, ErrPoisoned) {
			t.Fatalf("rank %d follow-up op after failure = %v, want ErrPoisoned", rank, err)
		}
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g0, g1, a, b := newStrictUCGroupPairWithOpts(t, slotSize, 0, true)
			if tc.dropRank == 0 {
				a.dropSendAt = tc.dropSendAt
				a.dropCount = tc.dropCount
			} else {
				b.dropSendAt = tc.dropSendAt
				b.dropCount = tc.dropCount
			}

			src0 := make([]byte, tc.payloadBytes)
			src1 := make([]byte, tc.payloadBytes)
			dst0 := make([]byte, tc.payloadBytes)
			dst1 := make([]byte, tc.payloadBytes)

			// Give the stalled rank the short deadline and the peer a long
			// follow-up deadline so the peer can only fail promptly via the
			// out-of-band TCP abort channel (not its own timeout).
			ctx, cancel := context.WithTimeout(context.Background(), deadline)
			defer cancel()
			followCtx, followCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer followCancel()

			err0Ch := make(chan error, 1)
			err1Ch := make(chan error, 1)
			start := time.Now()
			switch tc.kind {
			case "sendrecv":
				go func() {
					err := g0.Send(ctx, 1, src0)
					if err == nil {
						err = g0.Barrier(followCtx)
					}
					err0Ch <- err
				}()
				go func() {
					err := g1.Recv(ctx, 0, dst1)
					if err == nil {
						err = g1.Barrier(followCtx)
					}
					err1Ch <- err
				}()
			case "allreduce":
				go func() {
					err := g0.AllReduce(ctx, dst0, src0, Float32, Sum)
					if err == nil {
						err = g0.Barrier(followCtx)
					}
					err0Ch <- err
				}()
				go func() {
					err := g1.AllReduce(ctx, dst1, src1, Float32, Sum)
					if err == nil {
						err = g1.Barrier(followCtx)
					}
					err1Ch <- err
				}()
			default:
				t.Fatalf("unknown kind %q", tc.kind)
			}

			var err0, err1 error
			select {
			case err0 = <-err0Ch:
			case <-time.After(maxWait):
				t.Fatalf("rank 0 hung past %v (deadline %v)", maxWait, deadline)
			}
			select {
			case err1 = <-err1Ch:
			case <-time.After(maxWait):
				t.Fatalf("rank 1 hung past %v (deadline %v)", maxWait, deadline)
			}
			elapsed := time.Since(start)

			assertTimeoutOrPeerAbort(t, 0, err0)
			assertTimeoutOrPeerAbort(t, 1, err1)
			if !errors.Is(err0, context.DeadlineExceeded) && !errors.Is(err1, context.DeadlineExceeded) {
				t.Fatalf("neither rank saw DeadlineExceeded: err0=%v err1=%v", err0, err1)
			}
			if tc.dropCount == 1 && !errors.Is(err0, ErrPeerAborted) && !errors.Is(err1, ErrPeerAborted) {
				t.Fatalf("neither rank saw ErrPeerAborted on 1-drop: err0=%v err1=%v", err0, err1)
			}
			if gotDrops := a.drops.Load() + b.drops.Load(); gotDrops != int64(tc.dropCount) {
				t.Fatalf("drops = %d, want %d", gotDrops, tc.dropCount)
			}

			assertPoisoned(t, 0, g0)
			assertPoisoned(t, 1, g1)

			if err := g0.Close(); err != nil {
				t.Fatalf("g0.Close: %v", err)
			}
			if err := g1.Close(); err != nil {
				t.Fatalf("g1.Close: %v", err)
			}
			t.Logf("elapsed=%v err0=%v err1=%v drops=%d",
				elapsed.Round(time.Millisecond), err0, err1, a.drops.Load()+b.drops.Load())
		})
	}

	// In-flight UC poll() unblock: when both ranks are stalled inside UC poll()
	// (over-credit drop) and rank 1 times out first, its TCP abort frame must
	// unblock rank 0's in-flight UC poll() immediately with ErrPeerAborted
	// rather than waiting for rank 0's 5s context deadline.
	t.Run("in_flight_uc_poll_unblocked_by_peer_abort", func(t *testing.T) {
		g0, g1, a, _ := newStrictUCGroupPairWithOpts(t, slotSize, 0, true)
		a.dropSendAt = 2
		a.dropCount = nativeSendCredit + 1

		src0 := make([]byte, 12*slotSize)
		src1 := make([]byte, 12*slotSize)
		dst0 := make([]byte, 12*slotSize)
		dst1 := make([]byte, 12*slotSize)

		ctx0, cancel0 := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel0()
		ctx1, cancel1 := context.WithTimeout(context.Background(), deadline)
		defer cancel1()

		err0Ch := make(chan error, 1)
		err1Ch := make(chan error, 1)
		start := time.Now()
		go func() { err0Ch <- g0.AllReduce(ctx0, dst0, src0, Float32, Sum) }()
		go func() { err1Ch <- g1.AllReduce(ctx1, dst1, src1, Float32, Sum) }()

		var err0, err1 error
		select {
		case err0 = <-err0Ch:
		case <-time.After(maxWait):
			t.Fatalf("rank 0 in-flight UC poll hung past %v", maxWait)
		}
		select {
		case err1 = <-err1Ch:
		case <-time.After(maxWait):
			t.Fatalf("rank 1 hung past %v", maxWait)
		}
		if !errors.Is(err1, context.DeadlineExceeded) {
			t.Fatalf("rank 1 err = %v, want context.DeadlineExceeded", err1)
		}
		if !errors.Is(err0, ErrPeerAborted) {
			t.Fatalf("rank 0 err = %v, want ErrPeerAborted", err0)
		}
		assertPoisoned(t, 0, g0)
		assertPoisoned(t, 1, g1)
		if err := g0.Close(); err != nil {
			t.Fatalf("g0.Close: %v", err)
		}
		if err := g1.Close(); err != nil {
			t.Fatalf("g1.Close: %v", err)
		}
		t.Logf("elapsed=%v err0=%v err1=%v", time.Since(start).Round(time.Millisecond), err0, err1)
	})

	// Built-in stall timeout: with context.Background() (no caller deadline) and
	// OpTimeout configured, a 1-drop collective times out on the victim rank and
	// aborts the peer over TCP so BOTH ranks fail closed.
	t.Run("builtin_op_timeout_no_ctx_deadline", func(t *testing.T) {
		g0, g1, a, _ := newStrictUCGroupPairWithOpts(t, slotSize, deadline, true)
		a.dropSendAt = 2
		a.dropCount = 1

		src0 := make([]byte, 12*slotSize)
		src1 := make([]byte, 12*slotSize)
		dst0 := make([]byte, 12*slotSize)
		dst1 := make([]byte, 12*slotSize)

		err0Ch := make(chan error, 1)
		err1Ch := make(chan error, 1)
		start := time.Now()
		go func() {
			err := g0.AllReduce(context.Background(), dst0, src0, Float32, Sum)
			if err == nil {
				err = g0.Barrier(context.Background())
			}
			err0Ch <- err
		}()
		go func() {
			err := g1.AllReduce(context.Background(), dst1, src1, Float32, Sum)
			if err == nil {
				err = g1.Barrier(context.Background())
			}
			err1Ch <- err
		}()

		var err0, err1 error
		select {
		case err0 = <-err0Ch:
		case <-time.After(maxWait):
			t.Fatalf("rank 0 hung past %v with built-in opTimeout %v", maxWait, deadline)
		}
		select {
		case err1 = <-err1Ch:
		case <-time.After(maxWait):
			t.Fatalf("rank 1 hung past %v with built-in opTimeout %v", maxWait, deadline)
		}
		if !errors.Is(err1, context.DeadlineExceeded) {
			t.Fatalf("rank 1 err = %v, want context.DeadlineExceeded", err1)
		}
		if !errors.Is(err0, ErrPeerAborted) {
			t.Fatalf("rank 0 err = %v, want ErrPeerAborted", err0)
		}
		assertPoisoned(t, 0, g0)
		assertPoisoned(t, 1, g1)
		if err := g0.Close(); err != nil {
			t.Fatalf("g0.Close: %v", err)
		}
		if err := g1.Close(); err != nil {
			t.Fatalf("g1.Close: %v", err)
		}
		t.Logf("elapsed=%v err0=%v err1=%v", time.Since(start).Round(time.Millisecond), err0, err1)
	})

	// Negative control: when the out-of-band TCP abort channel is disabled,
	// ONLY rank 1 errors on timeout; rank 0 stays blocked inside UC poll()
	// past 2*deadline (exact counterpart of in_flight_uc_poll_unblocked_by_peer_abort)
	// until Group.Close() tears it down.
	t.Run("control_abort_disabled_only_one_rank_errors", func(t *testing.T) {
		g0, g1, a, _ := newStrictUCGroupPairWithOpts(t, slotSize, 0, false)
		a.dropSendAt = 2
		a.dropCount = nativeSendCredit + 1

		src0 := make([]byte, 12*slotSize)
		src1 := make([]byte, 12*slotSize)
		dst0 := make([]byte, 12*slotSize)
		dst1 := make([]byte, 12*slotSize)

		ctx0, cancel0 := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel0()
		ctx1, cancel1 := context.WithTimeout(context.Background(), deadline)
		defer cancel1()

		err0Ch := make(chan error, 1)
		err1Ch := make(chan error, 1)
		go func() { err0Ch <- g0.AllReduce(ctx0, dst0, src0, Float32, Sum) }()
		go func() { err1Ch <- g1.AllReduce(ctx1, dst1, src1, Float32, Sum) }()

		select {
		case err1 := <-err1Ch:
			if !errors.Is(err1, context.DeadlineExceeded) {
				t.Fatalf("control: rank 1 err = %v, want context.DeadlineExceeded", err1)
			}
		case <-time.After(maxWait):
			t.Fatalf("control: rank 1 hung past %v", maxWait)
		}

		// Without the abort channel, rank 0 must NOT error within 2*deadline.
		select {
		case err0 := <-err0Ch:
			t.Fatalf("control: rank 0 errored without abort channel: %v", err0)
		case <-time.After(2 * deadline):
		}

		if err := g0.Close(); err != nil {
			t.Fatalf("g0.Close: %v", err)
		}
		if err := g1.Close(); err != nil {
			t.Fatalf("g1.Close: %v", err)
		}
		err0 := <-err0Ch
		if !errors.Is(err0, ErrClosed) {
			t.Fatalf("control: post-Close rank 0 err = %v, want ErrClosed", err0)
		}
		t.Logf("control passed: with abort disabled only rank 1 errored; rank 0 blocked in UC poll past %v until Close() (%v)", 2*deadline, err0)
	})

	// Negative control: with built-in timeout disabled (opTimeout=0) and
	// context.Background(), a dropped message blocks the affected rank
	// indefinitely until Group.Close() tears down the backend.
	t.Run("control_no_timeout_blocks_until_close", func(t *testing.T) {
		g0, g1, a, _ := newStrictUCGroupPairWithOpts(t, slotSize, 0, true)
		a.dropSendAt = 2
		a.dropCount = 1

		src0 := make([]byte, 12*slotSize)
		src1 := make([]byte, 12*slotSize)
		dst0 := make([]byte, 12*slotSize)
		dst1 := make([]byte, 12*slotSize)

		err0Ch := make(chan error, 1)
		err1Ch := make(chan error, 1)
		go func() { err0Ch <- g0.AllReduce(context.Background(), dst0, src0, Float32, Sum) }()
		go func() { err1Ch <- g1.AllReduce(context.Background(), dst1, src1, Float32, Sum) }()

		// Rank 0 returns nil (asymmetric 1-drop); rank 1 must remain blocked
		// past deadline because neither ctx nor opTimeout has a deadline.
		if err := <-err0Ch; err != nil {
			t.Fatalf("control: rank 0 err = %v, want nil", err)
		}
		select {
		case err := <-err1Ch:
			t.Fatalf("control: rank 1 returned early without timeout: %v", err)
		case <-time.After(deadline):
		}

		if err := g0.Close(); err != nil {
			t.Fatalf("g0.Close: %v", err)
		}
		if err := g1.Close(); err != nil {
			t.Fatalf("g1.Close: %v", err)
		}
		err1 := <-err1Ch
		if !errors.Is(err1, ErrClosed) {
			t.Fatalf("post-Close rank 1 err = %v, want ErrClosed", err1)
		}
		t.Logf("control passed: rank 1 blocked past %v without timeout, then unblocked on Close() with %v", deadline, err1)
	})

	// Arrival skew: rank 1 enters Barrier and AllReduce well after OpTimeout
	// (with context.Background(), no caller deadline). Because OpTimeout bounds
	// wire stalls after peer arrival and not arrival itself, both ranks must
	// succeed cleanly.
	t.Run("arrival_skew_succeeds", func(t *testing.T) {
		const skew = deadline + 40*time.Millisecond
		g0, g1, _, _ := newStrictUCGroupPairWithOpts(t, slotSize, deadline, true)
		defer g0.Close()
		defer g1.Close()

		// 1. Barrier arrival skew.
		err0Ch := make(chan error, 1)
		err1Ch := make(chan error, 1)
		go func() { err0Ch <- g0.Barrier(context.Background()) }()
		go func() {
			time.Sleep(skew)
			err1Ch <- g1.Barrier(context.Background())
		}()
		if err := <-err0Ch; err != nil {
			t.Fatalf("barrier arrival skew rank 0 err = %v, want nil", err)
		}
		if err := <-err1Ch; err != nil {
			t.Fatalf("barrier arrival skew rank 1 err = %v, want nil", err)
		}

		// 2. AllReduce arrival skew (both single-chunk and multi-chunk).
		for _, nbytes := range []int{slotSize, 8 * slotSize} {
			src0 := bytes.Repeat([]byte{0x00, 0x00, 0x80, 0x3f}, nbytes/4) // 1.0f
			src1 := bytes.Repeat([]byte{0x00, 0x00, 0x00, 0x40}, nbytes/4) // 2.0f
			want := bytes.Repeat([]byte{0x00, 0x00, 0x40, 0x40}, nbytes/4) // 3.0f
			dst0 := make([]byte, nbytes)
			dst1 := make([]byte, nbytes)

			go func() { err0Ch <- g0.AllReduce(context.Background(), dst0, src0, Float32, Sum) }()
			go func() {
				time.Sleep(skew)
				err1Ch <- g1.AllReduce(context.Background(), dst1, src1, Float32, Sum)
			}()
			if err := <-err0Ch; err != nil {
				t.Fatalf("allreduce(%dB) arrival skew rank 0 err = %v, want nil", nbytes, err)
			}
			if err := <-err1Ch; err != nil {
				t.Fatalf("allreduce(%dB) arrival skew rank 1 err = %v, want nil", nbytes, err)
			}
			if !bytes.Equal(dst0, want) || !bytes.Equal(dst1, want) {
				t.Fatalf("allreduce(%dB) arrival skew payload mismatch", nbytes)
			}
		}
	})

	// Long progressing op: total runtime (~180ms) exceeds OpTimeout (60ms), but
	// chunks complete every ~15ms throughout. Because OpTimeout resets on every
	// completion (no-progress timer), both ranks must succeed.
	t.Run("long_progressing_op_succeeds", func(t *testing.T) {
		g0, g1, a, _ := newStrictUCGroupPairWithOpts(t, slotSize, deadline, true)
		defer g0.Close()
		defer g1.Close()

		a.onSend = func(uint64, []byte) {
			time.Sleep(15 * time.Millisecond)
		}

		nbytes := 12 * slotSize
		src0 := bytes.Repeat([]byte{0x00, 0x00, 0x80, 0x3f}, nbytes/4) // 1.0f
		src1 := bytes.Repeat([]byte{0x00, 0x00, 0x00, 0x40}, nbytes/4) // 2.0f
		want := bytes.Repeat([]byte{0x00, 0x00, 0x40, 0x40}, nbytes/4) // 3.0f
		dst0 := make([]byte, nbytes)
		dst1 := make([]byte, nbytes)

		start := time.Now()
		err0Ch := make(chan error, 1)
		err1Ch := make(chan error, 1)
		go func() { err0Ch <- g0.AllReduce(context.Background(), dst0, src0, Float32, Sum) }()
		go func() { err1Ch <- g1.AllReduce(context.Background(), dst1, src1, Float32, Sum) }()

		if err := <-err0Ch; err != nil {
			t.Fatalf("long progressing op rank 0 err = %v, want nil", err)
		}
		if err := <-err1Ch; err != nil {
			t.Fatalf("long progressing op rank 1 err = %v, want nil", err)
		}
		elapsed := time.Since(start)
		if elapsed <= deadline {
			t.Fatalf("long progressing op finished in %v <= OpTimeout %v (test vacuous)", elapsed, deadline)
		}
		if !bytes.Equal(dst0, want) || !bytes.Equal(dst1, want) {
			t.Fatal("long progressing op payload mismatch")
		}
		t.Logf("long progressing op passed: elapsed=%v > OpTimeout=%v", elapsed.Round(time.Millisecond), deadline)
	})

	// Negative control: a whole-op timer (wrapping ctx before arrival/agree)
	// fails the exact same arrival-skew scenario with DeadlineExceeded +
	// ErrPeerAborted, proving arrival_skew_succeeds is non-vacuous.
	t.Run("control_whole_op_timer_fails_arrival_skew", func(t *testing.T) {
		const skew = deadline + 40*time.Millisecond
		g0, g1, _, _ := newStrictUCGroupPairWithOpts(t, slotSize, deadline, true)
		defer g0.Close()
		defer g1.Close()

		ctx0, cancel0 := context.WithTimeout(context.Background(), deadline)
		defer cancel0()
		err0Ch := make(chan error, 1)
		err1Ch := make(chan error, 1)
		go func() { err0Ch <- g0.Barrier(ctx0) }()
		go func() {
			time.Sleep(skew)
			err1Ch <- g1.Barrier(context.Background())
		}()
		err0 := <-err0Ch
		err1 := <-err1Ch
		if !errors.Is(err0, context.DeadlineExceeded) {
			t.Fatalf("whole-op control rank 0 err = %v, want context.DeadlineExceeded", err0)
		}
		if !errors.Is(err1, ErrPeerAborted) {
			t.Fatalf("whole-op control rank 1 err = %v, want ErrPeerAborted", err1)
		}
	})

	// Single-chunk (chunk-0) 1-drop with context.Background() (no caller
	// deadline): peerArrived stays false, so after OpTimeout the receiver
	// queries the peer's opEpoch over TCP, sees peerEpoch >= myEpoch, fails
	// with DeadlineExceeded, and aborts the peer with ErrPeerAborted within
	// ~2*OpTimeout.
	t.Run("single_chunk_1drop_background_ctx_via_epoch_query", func(t *testing.T) {
		g0, g1, a, _ := newStrictUCGroupPairWithOpts(t, slotSize, deadline, true)
		a.dropSendAt = 1
		a.dropCount = 1

		src0 := make([]byte, slotSize)
		src1 := make([]byte, slotSize)
		dst0 := make([]byte, slotSize)
		dst1 := make([]byte, slotSize)

		err0Ch := make(chan error, 1)
		err1Ch := make(chan error, 1)
		start := time.Now()
		go func() {
			err := g0.AllReduce(context.Background(), dst0, src0, Float32, Sum)
			if err == nil {
				err = g0.Barrier(context.Background())
			}
			err0Ch <- err
		}()
		go func() {
			err := g1.AllReduce(context.Background(), dst1, src1, Float32, Sum)
			if err == nil {
				err = g1.Barrier(context.Background())
			}
			err1Ch <- err
		}()

		var err0, err1 error
		limit := 2*deadline + 100*time.Millisecond
		select {
		case err0 = <-err0Ch:
		case <-time.After(limit):
			t.Fatalf("rank 0 hung past %v on single-chunk 1-drop", limit)
		}
		select {
		case err1 = <-err1Ch:
		case <-time.After(limit):
			t.Fatalf("rank 1 hung past %v on single-chunk 1-drop", limit)
		}
		elapsed := time.Since(start)
		if !errors.Is(err1, context.DeadlineExceeded) {
			t.Fatalf("rank 1 err = %v, want context.DeadlineExceeded", err1)
		}
		if !errors.Is(err0, ErrPeerAborted) {
			t.Fatalf("rank 0 err = %v, want ErrPeerAborted", err0)
		}
		assertPoisoned(t, 0, g0)
		assertPoisoned(t, 1, g1)
		if err := g0.Close(); err != nil {
			t.Fatalf("g0.Close: %v", err)
		}
		if err := g1.Close(); err != nil {
			t.Fatalf("g1.Close: %v", err)
		}
		t.Logf("single-chunk 1-drop via epoch query passed: elapsed=%v err0=%v err1=%v",
			elapsed.Round(time.Millisecond), err0, err1)
	})

	// Negative control: with the TCP epoch query disabled on a single-chunk
	// 1-drop under context.Background(), the receiver cannot distinguish loss
	// from arrival skew and blocks past 2*OpTimeout until Close().
	t.Run("control_epoch_query_disabled_single_chunk_blocks_until_close", func(t *testing.T) {
		g0, g1, a, b := newStrictUCGroupPairWithOpts(t, slotSize, deadline, true)
		a.dropSendAt = 1
		a.dropCount = 1
		a.queryPeerEpoch = nil
		b.queryPeerEpoch = nil

		src0 := make([]byte, slotSize)
		src1 := make([]byte, slotSize)
		dst0 := make([]byte, slotSize)
		dst1 := make([]byte, slotSize)

		err0Ch := make(chan error, 1)
		err1Ch := make(chan error, 1)
		go func() { err0Ch <- g0.AllReduce(context.Background(), dst0, src0, Float32, Sum) }()
		go func() { err1Ch <- g1.AllReduce(context.Background(), dst1, src1, Float32, Sum) }()

		if err := <-err0Ch; err != nil {
			t.Fatalf("control: rank 0 err = %v, want nil", err)
		}
		select {
		case err := <-err1Ch:
			t.Fatalf("control: rank 1 returned early with epoch query disabled: %v", err)
		case <-time.After(2 * deadline):
		}

		if err := g0.Close(); err != nil {
			t.Fatalf("g0.Close: %v", err)
		}
		if err := g1.Close(); err != nil {
			t.Fatalf("g1.Close: %v", err)
		}
		err1 := <-err1Ch
		if !errors.Is(err1, ErrClosed) {
			t.Fatalf("control: post-Close rank 1 err = %v, want ErrClosed", err1)
		}
		t.Logf("control passed: with epoch query disabled rank 1 blocked past %v until Close() (%v)", 2*deadline, err1)
	})
}

func (t *strictUCTransport) pollOnce(maxCompletions int) ([]wireCompletion, error) {
	if maxCompletions <= 0 || maxCompletions > len(t.scratch) {
		maxCompletions = len(t.scratch)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.cq) == 0 {
		return nil, nil
	}
	n := min(maxCompletions, len(t.cq))
	copy(t.scratch[:n], t.cq[:n])
	remaining := copy(t.cq, t.cq[n:])
	t.cq = t.cq[:remaining]
	for i := 0; i < n; i++ {
		if t.scratch[i].Kind == workRecv && t.scratch[i].Success {
			t.peerArrived = true
		}
	}
	return t.scratch[:n], nil
}

func (t *strictUCTransport) checkStall(ctx context.Context, deadline time.Time, deadlineChecked bool) (time.Time, bool, error) {
	select {
	case <-ctx.Done():
		return deadline, deadlineChecked, ctx.Err()
	case <-t.aborted:
		return deadline, deadlineChecked, t.peerAbortErr()
	case <-t.closed:
		return deadline, deadlineChecked, ErrClosed
	default:
	}
	if t.opTimeout <= 0 {
		return deadline, deadlineChecked, nil
	}
	if !deadlineChecked {
		deadlineChecked = true
		if _, ok := ctx.Deadline(); !ok {
			deadline = time.Now().Add(t.opTimeout)
		}
		return deadline, deadlineChecked, nil
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		t.mu.Lock()
		arrived := t.peerArrived
		t.mu.Unlock()
		if arrived {
			return deadline, deadlineChecked, context.DeadlineExceeded
		}
		deadline = time.Now().Add(t.opTimeout)
	}
	return deadline, deadlineChecked, nil
}

func TestDriveMultiWireAllReduceParityAndZeroAllocs(t *testing.T) {
	const slotSize = 4096
	for _, wires := range []int{2, 4} {
		t.Run(fmt.Sprintf("wires=%d", wires), func(t *testing.T) {
			r0Wires := make([]*strictUCTransport, wires)
			r1Wires := make([]*strictUCTransport, wires)
			for w := range wires {
				a, b := newStrictUCTransportPair(0, 1, slotSize)
				r0Wires[w], r1Wires[w] = a, b
			}
			const total = 16 * slotSize // 4 chunks per wire at wires=4, 8 chunks per wire at wires=2
			src0 := make([]byte, total)
			src1 := make([]byte, total)
			dst0 := make([]byte, total)
			dst1 := make([]byte, total)
			want := make([]byte, total)
			for i := 0; i < total/4; i++ {
				a := float32(i%97) * 0.5
				b := float32((i+13)%89) * 0.25
				binary.LittleEndian.PutUint32(src0[i*4:], math.Float32bits(a))
				binary.LittleEndian.PutUint32(src1[i*4:], math.Float32bits(b))
				binary.LittleEndian.PutUint32(want[i*4:], math.Float32bits(a+b))
			}

			runOnce := func() error {
				c0 := make([]reduceChunkConsumer, wires)
				c1 := make([]reduceChunkConsumer, wires)
				s0 := make([][]byte, wires)
				s1 := make([][]byte, wires)
				for w := range wires {
					lo, hi := stripeRange(total, 4, wires, w)
					s0[w] = src0[lo:hi]
					s1[w] = src1[lo:hi]
					c0[w] = reduceChunkConsumer{dst: dst0[lo:hi], src: s0[w], dtype: Float32, op: Sum, rank: 0}
					c1[w] = reduceChunkConsumer{dst: dst1[lo:hi], src: s1[w], dtype: Float32, op: Sum, rank: 1}
				}
				errCh := make(chan error, 1)
				go func() { errCh <- driveMultiWire(context.Background(), r1Wires, c1, s1) }()
				if err := driveMultiWire(context.Background(), r0Wires, c0, s0); err != nil {
					<-errCh
					return err
				}
				return <-errCh
			}

			if err := runOnce(); err != nil {
				t.Fatalf("driveMultiWire: %v", err)
			}
			if !bytes.Equal(dst0, want) {
				t.Fatalf("rank 0 dst mismatch")
			}
			if !bytes.Equal(dst1, want) {
				t.Fatalf("rank 1 dst mismatch")
			}

			if raceEnabled {
				return
			}
			// Verify 0 allocs/op on self-loopback multi-wire steady state.
			var loopWires [jacclMeshMaxWires]*strictUCTransport
			var loopConsumers [jacclMeshMaxWires]reduceChunkConsumer
			var loopSrcs [jacclMeshMaxWires][]byte
			for w := range wires {
				lw, _ := newStrictUCTransportPair(0, 0, slotSize)
				lw.remote = lw
				loopWires[w] = lw
				lo, hi := stripeRange(total, 4, wires, w)
				loopSrcs[w] = src0[lo:hi]
				loopConsumers[w] = reduceChunkConsumer{dst: dst0[lo:hi], src: loopSrcs[w], dtype: Float32, op: Sum, rank: 0}
			}
			if err := driveMultiWire(context.Background(), loopWires[:wires], loopConsumers[:wires], loopSrcs[:wires]); err != nil {
				t.Fatalf("loopback warmup: %v", err)
			}
			allocs := testing.AllocsPerRun(20, func() {
				if err := driveMultiWire(context.Background(), loopWires[:wires], loopConsumers[:wires], loopSrcs[:wires]); err != nil {
					t.Errorf("loopback: %v", err)
				}
			})
			if allocs != 0 {
				t.Fatalf("driveMultiWire allocs/op = %.2f, want 0", allocs)
			}
		})
	}
}

func TestDriveMultiWireCancelPoisonsAllWires(t *testing.T) {
	const slotSize = 4096
	a0, _ := newStrictUCTransportPair(0, 1, slotSize)
	a1, _ := newStrictUCTransportPair(0, 1, slotSize)
	wires := []*strictUCTransport{a0, a1}
	src := make([]byte, 2*slotSize)
	dst := make([]byte, 2*slotSize)
	srcs := [][]byte{src[:slotSize], src[slotSize:]}
	consumers := []reduceChunkConsumer{
		{dst: dst[:slotSize], src: srcs[0], dtype: Float32, op: Sum, rank: 0},
		{dst: dst[slotSize:], src: srcs[1], dtype: Float32, op: Sum, rank: 0},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := driveMultiWire(ctx, wires, consumers, srcs)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("driveMultiWire timeout err = %v, want context.DeadlineExceeded", err)
	}
	if a0.poison == nil || a1.poison == nil {
		t.Fatalf("expected both wires poisoned on failure, got a0=%v a1=%v", a0.poison, a1.poison)
	}
}

func TestDriveMultiWirePointToPointAndAllGatherZeroAllocs(t *testing.T) {
	const slotSize = 4096
	for _, wires := range []int{2, 4} {
		t.Run(fmt.Sprintf("wires=%d", wires), func(t *testing.T) {
			sendWires := make([]*strictUCTransport, wires)
			recvWires := make([]*strictUCTransport, wires)
			for w := range wires {
				a, b := newStrictUCTransportPair(0, 1, slotSize)
				sendWires[w], recvWires[w] = a, b
			}
			const total = 16 * slotSize
			src := make([]byte, total)
			dst := make([]byte, total)
			for i := range src {
				src[i] = byte((i*31 + 7) & 0xff)
			}
			sendSrcs := make([][]byte, wires)
			recvDsts := make([][]byte, wires)
			sendConsumers := make([]discardConsumer, wires)
			recvConsumers := make([]copyConsumer, wires)
			for w := range wires {
				lo, hi := stripeRange(total, 1, wires, w)
				sendSrcs[w] = src[lo:hi]
				recvDsts[w] = dst[lo:hi]
				recvConsumers[w] = copyConsumer{dst: dst[lo:hi]}
			}
			errCh := make(chan error, 1)
			go func() {
				errCh <- driveMultiWireMode(context.Background(), recvWires, recvConsumers, recvDsts, true, false)
			}()
			if err := driveMultiWireMode(context.Background(), sendWires, sendConsumers, sendSrcs, false, true); err != nil {
				<-errCh
				t.Fatalf("driveMultiWireMode send: %v", err)
			}
			if err := <-errCh; err != nil {
				t.Fatalf("driveMultiWireMode recv: %v", err)
			}
			if !bytes.Equal(dst, src) {
				t.Fatalf("point-to-point multi-wire payload mismatch")
			}

			// Verify multi-wire AllGather exchange (copyConsumer).
			agDst0 := make([]byte, total)
			agDst1 := make([]byte, total)
			src1 := make([]byte, total)
			for i := range src1 {
				src1[i] = byte((i*17 + 3) & 0xff)
			}
			c0 := make([]copyConsumer, wires)
			c1 := make([]copyConsumer, wires)
			s1 := make([][]byte, wires)
			for w := range wires {
				lo, hi := stripeRange(total, 1, wires, w)
				s1[w] = src1[lo:hi]
				c0[w] = copyConsumer{dst: agDst0[lo:hi]}
				c1[w] = copyConsumer{dst: agDst1[lo:hi]}
			}
			go func() {
				errCh <- driveMultiWire(context.Background(), recvWires, c1, s1)
			}()
			if err := driveMultiWire(context.Background(), sendWires, c0, sendSrcs); err != nil {
				<-errCh
				t.Fatalf("driveMultiWire allgather r0: %v", err)
			}
			if err := <-errCh; err != nil {
				t.Fatalf("driveMultiWire allgather r1: %v", err)
			}
			if !bytes.Equal(agDst0, src1) || !bytes.Equal(agDst1, src) {
				t.Fatalf("allgather multi-wire payload mismatch")
			}
			if raceEnabled {
				return
			}
			var loopWires [jacclMeshMaxWires]*strictUCTransport
			var loopConsumers [jacclMeshMaxWires]copyConsumer
			var loopSrcs [jacclMeshMaxWires][]byte
			for w := range wires {
				lw, _ := newStrictUCTransportPair(0, 0, slotSize)
				lw.remote = lw
				loopWires[w] = lw
				lo, hi := stripeRange(total, 1, wires, w)
				loopSrcs[w] = src[lo:hi]
				loopConsumers[w] = copyConsumer{dst: agDst0[lo:hi]}
			}
			if err := driveMultiWire(context.Background(), loopWires[:wires], loopConsumers[:wires], loopSrcs[:wires]); err != nil {
				t.Fatalf("allgather loopback warmup: %v", err)
			}
			allocs := testing.AllocsPerRun(20, func() {
				if err := driveMultiWire(context.Background(), loopWires[:wires], loopConsumers[:wires], loopSrcs[:wires]); err != nil {
					t.Errorf("allgather loopback: %v", err)
				}
			})
			if allocs != 0 {
				t.Fatalf("driveMultiWire allgather allocs/op = %.2f, want 0", allocs)
			}
		})
	}
}

func TestDriveMultiWireUCDropStallAndPeerAbort(t *testing.T) {
	const slotSize = 4096
	const total = 16 * slotSize // 8 chunks per wire on 2 wires
	const opTimeout = 40 * time.Millisecond

	t.Run("uc_drop_stalls_and_poisons_all_wires", func(t *testing.T) {
		a0, b0 := newStrictUCTransportPair(0, 1, slotSize)
		a1, b1 := newStrictUCTransportPair(0, 1, slotSize)
		for _, tr := range []*strictUCTransport{a0, a1, b0, b1} {
			tr.opTimeout = opTimeout
		}
		// Drop a mid-transfer UC packet on wire 1 from rank 0 -> rank 1.
		a1.dropSendAt = 2
		a1.dropCount = 1

		src0 := make([]byte, total)
		src1 := make([]byte, total)
		dst0 := make([]byte, total)
		dst1 := make([]byte, total)

		r0Wires := []*strictUCTransport{a0, a1}
		r1Wires := []*strictUCTransport{b0, b1}
		s0 := [][]byte{src0[:total/2], src0[total/2:]}
		s1 := [][]byte{src1[:total/2], src1[total/2:]}
		c0 := []reduceChunkConsumer{
			{dst: dst0[:total/2], src: s0[0], dtype: Float32, op: Sum, rank: 0},
			{dst: dst0[total/2:], src: s0[1], dtype: Float32, op: Sum, rank: 0},
		}
		c1 := []reduceChunkConsumer{
			{dst: dst1[:total/2], src: s1[0], dtype: Float32, op: Sum, rank: 1},
			{dst: dst1[total/2:], src: s1[1], dtype: Float32, op: Sum, rank: 1},
		}

		err0Ch := make(chan error, 1)
		err1Ch := make(chan error, 1)
		go func() { err0Ch <- driveMultiWire(context.Background(), r0Wires, c0, s0) }()
		go func() { err1Ch <- driveMultiWire(context.Background(), r1Wires, c1, s1) }()

		select {
		case <-err0Ch:
		case <-time.After(2 * time.Second):
			t.Fatal("rank 0 hung on 2-wire UC drop")
		}
		var err1 error
		select {
		case err1 = <-err1Ch:
		case <-time.After(2 * time.Second):
			t.Fatal("rank 1 hung on 2-wire UC drop")
		}
		if !errors.Is(err1, context.DeadlineExceeded) {
			t.Fatalf("rank 1 err = %v, want context.DeadlineExceeded", err1)
		}
		if b0.poison == nil || b1.poison == nil {
			t.Fatalf("expected both rank 1 wires poisoned after UC drop, got b0=%v b1=%v", b0.poison, b1.poison)
		}
		if nextErr := driveMultiWire(context.Background(), r1Wires, c1, s1); !errors.Is(nextErr, ErrPoisoned) {
			t.Fatalf("post-drop driveMultiWire err = %v, want ErrPoisoned", nextErr)
		}
	})

	t.Run("peer_abort_unblocks_and_poisons_all_wires", func(t *testing.T) {
		_, b0 := newStrictUCTransportPair(0, 1, slotSize)
		_, b1 := newStrictUCTransportPair(0, 1, slotSize)
		aborted := make(chan struct{})
		for _, tr := range []*strictUCTransport{b0, b1} {
			tr.opTimeout = 5 * time.Second
			tr.aborted = aborted
		}
		src := make([]byte, total)
		dst := make([]byte, total)
		wires := []*strictUCTransport{b0, b1}
		srcs := [][]byte{src[:total/2], src[total/2:]}
		consumers := []reduceChunkConsumer{
			{dst: dst[:total/2], src: srcs[0], dtype: Float32, op: Sum, rank: 1},
			{dst: dst[total/2:], src: srcs[1], dtype: Float32, op: Sum, rank: 1},
		}
		errCh := make(chan error, 1)
		go func() { errCh <- driveMultiWire(context.Background(), wires, consumers, srcs) }()
		time.Sleep(15 * time.Millisecond)
		close(aborted)
		select {
		case err := <-errCh:
			if !errors.Is(err, ErrPeerAborted) {
				t.Fatalf("peer abort err = %v, want ErrPeerAborted", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("driveMultiWire hung after peer abort")
		}
		if b0.poison == nil || b1.poison == nil {
			t.Fatalf("expected both wires poisoned after peer abort, got b0=%v b1=%v", b0.poison, b1.poison)
		}
	})
}

func TestStrictUCPipelineChunkSize(t *testing.T) {
	tests := []struct {
		name       string
		slotStride int
		totalBytes int
		want       int
	}{
		{
			name:       "512KiB_exact_splits_to_256KiB",
			slotStride: nativeSlotBytes,
			totalBytes: nativeSlotBytes,
			want:       midBandChunkBytes,
		},
		{
			name:       "below_512KiB_keeps_slot_stride",
			slotStride: nativeSlotBytes,
			totalBytes: nativeSlotBytes - 1,
			want:       nativeSlotBytes,
		},
		{
			name:       "4MiB_exact_splits_to_256KiB",
			slotStride: nativeSlotBytes,
			totalBytes: midBandMaxPayloadLen,
			want:       midBandChunkBytes,
		},
		{
			name:       "above_4MiB_keeps_slot_stride",
			slotStride: nativeSlotBytes,
			totalBytes: midBandMaxPayloadLen + 1,
			want:       nativeSlotBytes,
		},
		{
			name:       "small_slot_stride_unchanged",
			slotStride: 4096,
			totalBytes: 4096,
			want:       4096,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := pipelineChunkSize(tc.slotStride, tc.totalBytes); got != tc.want {
				t.Fatalf("pipelineChunkSize(%d, %d) = %d, want %d", tc.slotStride, tc.totalBytes, got, tc.want)
			}
		})
	}
}

// oneChunkMockTransport is a synchronous, allocation-free wireTransport used
// to verify single-chunk wireSend/wireRecv protocol invariants, direct-MR
// routing, error poisoning, and 0 allocs/op.
type oneChunkMockTransport struct {
	peer       int
	slotSize   int
	epoch      uint32
	poison     error
	send       []byte
	recv       []byte
	directSend bool
	directRecv bool

	postRecvCalls       int
	postSendCalls       int
	postDirectRecvCalls int
	postDirectSendCalls int
	lastRecvLen         int
	lastSendLen         int
	lastRecvID          uint64
	lastSendID          uint64

	overrideRecvBytes int
	failRecvStatus    int32
	failSendStatus    int32

	wrs [2]wireCompletion
	nwr int
}

func newOneChunkMockTransport(peer, slotSize int, directSend, directRecv bool) *oneChunkMockTransport {
	return &oneChunkMockTransport{
		peer:       peer,
		slotSize:   slotSize,
		send:       make([]byte, slotSize),
		recv:       make([]byte, slotSize),
		directSend: directSend,
		directRecv: directRecv,
	}
}

func (m *oneChunkMockTransport) peerID() int     { return m.peer }
func (m *oneChunkMockTransport) slotBytes() int  { return m.slotSize }
func (m *oneChunkMockTransport) sendBuf() []byte { return m.send }
func (m *oneChunkMockTransport) recvBuf() []byte { return m.recv }
func (m *oneChunkMockTransport) hasDirectSend() bool {
	return m.directSend
}
func (m *oneChunkMockTransport) hasDirectRecv() bool {
	return m.directRecv
}

func (m *oneChunkMockTransport) beginOp() (uint32, error) {
	if m.poison != nil {
		return 0, fmt.Errorf("mock link to peer %d: %w: %w", m.peer, ErrPoisoned, m.poison)
	}
	m.epoch++
	if m.epoch == 0 {
		m.epoch = 1
	}
	m.nwr = 0
	return m.epoch, nil
}

func (m *oneChunkMockTransport) failWire(err error) error {
	if err != nil && m.poison == nil {
		m.poison = err
	}
	return err
}

func (m *oneChunkMockTransport) enqueue(kind workKind, length int, id uint64) {
	bytes := length
	ok := true
	var status int32
	if kind == workRecv {
		if m.overrideRecvBytes > 0 {
			bytes = m.overrideRecvBytes
		}
		if m.failRecvStatus != 0 {
			ok = false
			status = m.failRecvStatus
		}
	} else if m.failSendStatus != 0 {
		ok = false
		status = m.failSendStatus
	}
	m.wrs[m.nwr] = wireCompletion{ID: id, Kind: kind, Bytes: bytes, Success: ok, Status: status}
	m.nwr++
}

func (m *oneChunkMockTransport) postRecv(slot, length int, id uint64) error {
	m.postRecvCalls++
	m.lastRecvLen = length
	m.lastRecvID = id
	m.enqueue(workRecv, length, id)
	return nil
}

func (m *oneChunkMockTransport) postSend(slot, length int, id uint64) error {
	m.postSendCalls++
	m.lastSendLen = length
	m.lastSendID = id
	m.enqueue(workSend, length, id)
	return nil
}

func (m *oneChunkMockTransport) postDirectRecv(offset, length int, id uint64) error {
	m.postDirectRecvCalls++
	m.lastRecvLen = length
	m.lastRecvID = id
	m.enqueue(workRecv, length, id)
	return nil
}

func (m *oneChunkMockTransport) postDirectSend(offset, length int, id uint64) error {
	m.postDirectSendCalls++
	m.lastSendLen = length
	m.lastSendID = id
	m.enqueue(workSend, length, id)
	return nil
}

func (m *oneChunkMockTransport) poll(_ context.Context, maxCompletions int) ([]wireCompletion, error) {
	n := min(maxCompletions, m.nwr)
	out := m.wrs[:n]
	if n < m.nwr {
		m.wrs[0] = m.wrs[n]
	}
	m.nwr -= n
	return out, nil
}

func TestStrictUCOneChunkWireSendRecvZeroAllocs(t *testing.T) {
	t.Run("credit_ack_zeroed_single_chunk", func(t *testing.T) {
		const slotSize = 8192
		for _, size := range []int{1, 4096, slotSize} {
			a, b := newStrictUCTransportPair(0, 1, slotSize)
			for i := range b.send {
				b.send[i] = 0xAA
			}
			var badAck atomic.Int64
			b.onSend = func(_ uint64, data []byte) {
				if len(data) != creditAckBytes || data[0] != 0 {
					badAck.Add(1)
				}
			}
			src := make([]byte, size)
			dst := make([]byte, size)
			for i := range src {
				src[i] = byte(i*13 + 7)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			errCh := make(chan error, 2)
			go func() { errCh <- wireSend(ctx, a, src) }()
			go func() { errCh <- wireRecv(ctx, b, dst) }()
			for range 2 {
				if err := <-errCh; err != nil {
					cancel()
					t.Fatalf("size=%d: %v", size, err)
				}
			}
			cancel()
			if !bytes.Equal(dst, src) {
				t.Fatalf("size=%d: payload mismatch", size)
			}
			if a.drops.Load() != 0 || b.drops.Load() != 0 {
				t.Fatalf("size=%d: drops a=%d b=%d, want 0", size, a.drops.Load(), b.drops.Load())
			}
			if got := badAck.Load(); got != 0 {
				t.Fatalf("size=%d: observed %d non-zero or wrong-length credit acks", size, got)
			}
		}
	})

	t.Run("direct_mr_send_recv", func(t *testing.T) {
		const slotSize = nativeSlotBytes
		const n = 4096
		ctx := context.Background()

		// wireSend with directSend=true, directRecv=true: must use postDirectSend
		// for payload and buffered postRecv(creditAckBytes) for credit ack.
		sendMock := newOneChunkMockTransport(1, slotSize, true, true)
		for i := range sendMock.send[:n] {
			sendMock.send[i] = 0xCC
		}
		src := bytes.Repeat([]byte{0x42}, n)
		if err := wireSend(ctx, sendMock, src); err != nil {
			t.Fatalf("wireSend direct-MR: %v", err)
		}
		if sendMock.postDirectSendCalls != 1 || sendMock.postSendCalls != 0 {
			t.Fatalf("wireSend send calls: direct=%d buffered=%d, want 1/0", sendMock.postDirectSendCalls, sendMock.postSendCalls)
		}
		if sendMock.postRecvCalls != 1 || sendMock.postDirectRecvCalls != 0 {
			t.Fatalf("wireSend recv calls: buffered=%d direct=%d, want 1/0", sendMock.postRecvCalls, sendMock.postDirectRecvCalls)
		}
		if sendMock.lastSendLen != n || sendMock.lastRecvLen != creditAckBytes {
			t.Fatalf("wireSend lengths: send=%d recv=%d, want %d/%d", sendMock.lastSendLen, sendMock.lastRecvLen, n, creditAckBytes)
		}
		if sendMock.send[0] != 0xCC {
			t.Fatalf("wireSend direct-MR unexpectedly staged into sendBuf")
		}
		wantSendID, _ := workID{Epoch: 1, Peer: 1, Kind: workSend, Slot: 0, Generation: 0}.encode()
		wantRecvID, _ := workID{Epoch: 1, Peer: 1, Kind: workRecv, Slot: 0, Generation: 0}.encode()
		if sendMock.lastSendID != wantSendID || sendMock.lastRecvID != wantRecvID {
			t.Fatalf("wireSend workIDs: send=%#x recv=%#x, want %#x/%#x", sendMock.lastSendID, sendMock.lastRecvID, wantSendID, wantRecvID)
		}

		// wireRecv with directSend=true, directRecv=true: must use postDirectRecv
		// for payload, zero sendBuf[0], and use buffered postSend(creditAckBytes)
		// for credit ack without calling consumeChunk.
		recvMock := newOneChunkMockTransport(0, slotSize, true, true)
		recvMock.send[0] = 0xAA
		for i := range recvMock.recv[:n] {
			recvMock.recv[i] = 0xEE
		}
		dst := bytes.Repeat([]byte{0x11}, n)
		if err := wireRecv(ctx, recvMock, dst); err != nil {
			t.Fatalf("wireRecv direct-MR: %v", err)
		}
		if recvMock.postDirectRecvCalls != 1 || recvMock.postRecvCalls != 0 {
			t.Fatalf("wireRecv recv calls: direct=%d buffered=%d, want 1/0", recvMock.postDirectRecvCalls, recvMock.postRecvCalls)
		}
		if recvMock.postSendCalls != 1 || recvMock.postDirectSendCalls != 0 {
			t.Fatalf("wireRecv send calls: buffered=%d direct=%d, want 1/0", recvMock.postSendCalls, recvMock.postDirectSendCalls)
		}
		if recvMock.lastRecvLen != n || recvMock.lastSendLen != creditAckBytes {
			t.Fatalf("wireRecv lengths: recv=%d send=%d, want %d/%d", recvMock.lastRecvLen, recvMock.lastSendLen, n, creditAckBytes)
		}
		if recvMock.send[0] != 0 {
			t.Fatalf("wireRecv credit ack byte = %#x, want 0", recvMock.send[0])
		}
		if dst[0] != 0x11 {
			t.Fatalf("wireRecv direct-MR unexpectedly invoked consumeChunk")
		}
	})

	t.Run("error_and_poisoning", func(t *testing.T) {
		const slotSize = nativeSlotBytes
		const n = 4096
		ctx := context.Background()
		buf := make([]byte, n)

		// Wrong ack length on wireSend poisons the wire.
		mSend := newOneChunkMockTransport(1, slotSize, false, false)
		mSend.overrideRecvBytes = 4
		if err := wireSend(ctx, mSend, buf); !errors.Is(err, ErrProtocol) {
			t.Fatalf("wireSend bad ack len err = %v, want ErrProtocol", err)
		}
		if err := wireSend(ctx, mSend, buf); !errors.Is(err, ErrPoisoned) {
			t.Fatalf("wireSend post-error err = %v, want ErrPoisoned", err)
		}

		// Wrong payload length on wireRecv poisons the wire.
		mRecv := newOneChunkMockTransport(0, slotSize, false, false)
		mRecv.overrideRecvBytes = n - 1
		if err := wireRecv(ctx, mRecv, buf); !errors.Is(err, ErrProtocol) {
			t.Fatalf("wireRecv bad recv len err = %v, want ErrProtocol", err)
		}
		if err := wireRecv(ctx, mRecv, buf); !errors.Is(err, ErrPoisoned) {
			t.Fatalf("wireRecv post-error err = %v, want ErrPoisoned", err)
		}

		// Failed send completion on wireSend poisons the wire.
		mFail := newOneChunkMockTransport(1, slotSize, false, false)
		mFail.failSendStatus = 4
		if err := wireSend(ctx, mFail, buf); !errors.Is(err, ErrProtocol) {
			t.Fatalf("wireSend failed completion err = %v, want ErrProtocol", err)
		}
		if err := wireSend(ctx, mFail, buf); !errors.Is(err, ErrPoisoned) {
			t.Fatalf("wireSend post-completion-error err = %v, want ErrPoisoned", err)
		}
	})

	t.Run("zero_allocs", func(t *testing.T) {
		if raceEnabled {
			return
		}
		const n = 4096
		ctx := context.Background()
		src := make([]byte, n)
		dst := make([]byte, n)

		for _, tc := range []struct {
			name   string
			direct bool
			isSend bool
		}{
			{name: "wireSend_buffered", direct: false, isSend: true},
			{name: "wireRecv_buffered", direct: false, isSend: false},
			{name: "wireSend_direct", direct: true, isSend: true},
			{name: "wireRecv_direct", direct: true, isSend: false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				m := newOneChunkMockTransport(1, nativeSlotBytes, tc.direct, tc.direct)
				run := func() error {
					if tc.isSend {
						return wireSend(ctx, m, src)
					}
					return wireRecv(ctx, m, dst)
				}
				if err := run(); err != nil {
					t.Fatalf("warmup: %v", err)
				}
				allocs := testing.AllocsPerRun(100, func() {
					if err := run(); err != nil {
						t.Fatal(err)
					}
				})
				if allocs != 0 {
					t.Fatalf("%s allocs/op = %.2f, want 0", tc.name, allocs)
				}
			})
		}
	})
}
