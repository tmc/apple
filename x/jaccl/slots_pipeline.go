package jaccl

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// wireCompletion is the transport-neutral view of a single RDMA work completion.
// Keeping it free of rdma package types lets the causal pipeline and its strict
// UC adjudication tests compile and run on every OS and architecture.
type wireCompletion struct {
	ID      uint64
	Kind    workKind
	Bytes   int
	Success bool
	Status  int32
}

// wireTransport is the per-link verbs surface driven by wirePipeline.
// Implementations are passed as a generic type parameter so the hot path
// stays monomorphized and allocation-free.
//
// Apple's IOUserRDMA provider enforces exact length matching between posted
// receive SGEs and incoming sends (failing mismatched receives with
// IBV_WC_LOC_LEN_ERR, status=1), so receives are posted per-chunk with the
// exact expected byte length.
type wireTransport interface {
	peerID() int
	slotBytes() int
	beginOp() (uint32, error)
	failWire(err error) error
	sendBuf() []byte
	recvBuf() []byte
	hasDirectSend() bool
	hasDirectRecv() bool
	postRecv(slot, length int, id uint64) error
	postSend(slot, length int, id uint64) error
	postDirectRecv(offset, length int, id uint64) error
	postDirectSend(offset, length int, id uint64) error
	poll(ctx context.Context, maxCompletions int) ([]wireCompletion, error)
}

// multiWireTransport extends wireTransport with non-blocking polling so a
// single locked OS thread can interleave multiple RDMA wires (for example dual
// Thunderbolt 5 cables) without goroutine wakeup or channel sync overhead.
type multiWireTransport interface {
	wireTransport
	pollOnce(maxCompletions int) ([]wireCompletion, error)
	checkStall(ctx context.Context, deadline time.Time, deadlineChecked bool) (time.Time, bool, error)
}

// chunkConsumer processes one completed receive chunk directly out of the
// transport's registered receive slot buffer before the slot is re-armed (I5).
type chunkConsumer interface {
	consumeChunk(offset int, data []byte) error
}

type copyConsumer struct {
	dst []byte
}

func (c copyConsumer) consumeChunk(offset int, data []byte) error {
	copy(c.dst[offset:offset+len(data)], data)
	return nil
}

type discardConsumer struct{}

func (discardConsumer) consumeChunk(int, []byte) error { return nil }

// reduceChunkConsumer fuses a 2-rank reduction straight out of the link's
// receive slot buffer in ascending rank order (rank 0 seeded, rank 1 folded).
type reduceChunkConsumer struct {
	dst   []byte
	src   []byte
	dtype DType
	op    ReduceOp
	rank  int
	alias bool
}

func (c reduceChunkConsumer) consumeChunk(offset int, data []byte) error {
	end := offset + len(data)
	dst := c.dst[offset:end]
	src := c.src[offset:end]
	// Fast 3-operand fused path when dst is disjoint from src or exact in-place
	// (same starting element). Preserves ascending rank order (rank 0 then rank 1)
	// while eliminating the extra copy on both ranks.
	if !c.alias || (len(dst) > 0 && &dst[0] == &src[0]) {
		a, b := src, data
		if c.rank != 0 {
			a, b = data, src
		}
		if handled, err := fuseReduce(dst, a, b, c.dtype, c.op); err != nil {
			return err
		} else if handled {
			return nil
		}
	}
	if c.rank == 0 {
		if !c.alias {
			copy(dst, src)
		}
		return reduce(dst, data, c.dtype, c.op)
	}
	// Rank 1: seed from rank 0 (data) and fold rank 1 (src). Reducing into
	// data (the link's receive slot, owned by us until consumeChunk returns)
	// before copying to dst is safe even when dst aliases src, with 0 allocs.
	if err := reduce(data, src, c.dtype, c.op); err != nil {
		return err
	}
	copy(dst, data)
	return nil
}

// wirePipeline drives one UC exchange over one wire, one completion at a time.
//
// Invariants enforced:
//   - I5: recvDone++ only after consumeChunk returns nil; armReceives always
//     runs before postSends on every pass.
//   - I6: sendPosted < sendDone+nativeSlotDepth && sendPosted < recvDone+credit.
//   - I2g: monotonic non-zero per-op epoch in workID, strict FIFO verification
//     of ID, Kind, ByteLen, and completion success.
//   - I7: poll requests at most 1 completion per step (never exceeding 2*depth).
const (
	midBandChunkBytes    = 256 << 10
	midBandMaxPayloadLen = 4 << 20
)

// pipelineChunkSize selects the chunk size within the transport's registered
// slot stride. For 512 KiB <= totalBytes <= 4 MiB, 256 KiB chunks increase
// pipeline overlap while reusing the same 512 KiB registered slots.
func pipelineChunkSize(slotStride, totalBytes int) int {
	if slotStride >= nativeSlotBytes && totalBytes >= slotStride && totalBytes <= midBandMaxPayloadLen {
		return midBandChunkBytes
	}
	return slotStride
}

type wirePipeline[T wireTransport, C chunkConsumer] struct {
	t       T
	consume C

	payload    []byte
	base       int
	epoch      uint32
	peer       int
	slotStride int
	chunkSize  int
	chunks     int
	split      bool
	recvBytes  int
	ready      <-chan struct{}
	ackSend    bool
	ackRecv    bool
	credit     int

	recvDone   int
	recvArmed  int
	sendDone   int
	sendPosted int
}

func chunkCountFor(n, slotSize int) int {
	if n <= 0 {
		return 0
	}
	return (n + slotSize - 1) / slotSize
}

func chunkLenFor(total, chunk, slotSize int) int {
	rem := total - chunk*slotSize
	if rem > slotSize {
		return slotSize
	}
	return rem
}

// driveWire exchanges src over t, feeding each received chunk to consume.
// Payloads that fit in one slot (<= 512 KiB) take the single-chunk fast path.
func driveWire[T wireTransport, C chunkConsumer](ctx context.Context, t T, consume C, src []byte, base int) error {
	if len(src) == 0 {
		return nil
	}
	if len(src) <= t.slotBytes() {
		return driveOneChunk(ctx, t, consume, src, base)
	}
	return drivePipeline(ctx, t, consume, src, base, false, false)
}

// driveOneChunk exchanges a single chunk (<= slotBytes): arm exact-length
// receive, stage and post send, reap both completions, consume.
func driveOneChunk[T wireTransport, C chunkConsumer](ctx context.Context, t T, consume C, src []byte, base int) error {
	return driveOneChunkMode(ctx, t, consume, src, base, false, false)
}

// driveOneChunkMode exchanges a single chunk (<= slotBytes) in bidirectional,
// send-only (ackRecv), or recv-only (ackSend) mode.
func driveOneChunkMode[T wireTransport, C chunkConsumer](ctx context.Context, t T, consume C, src []byte, base int, ackSend, ackRecv bool) error {
	epoch, err := t.beginOp()
	if err != nil {
		return err
	}
	peer := t.peerID()
	if peer < 0 || peer > workIDPeerMax {
		return t.failWire(fmt.Errorf("work peer %d: %w", peer, ErrProtocol))
	}
	n := len(src)
	recvLen := n
	if ackRecv {
		recvLen = creditAckBytes
	}
	sendLen := n
	if ackSend {
		sendLen = creditAckBytes
	}
	// Slot=0, Generation=0 are fixed on the single-chunk path.
	idBase := uint64(epoch)<<32 | uint64(peer)<<20
	recvID := idBase | uint64(workRecv)<<18
	sendID := idBase | uint64(workSend)<<18
	directRecv := !ackRecv && t.hasDirectRecv()
	directSend := !ackSend && t.hasDirectSend()
	sink := activeWireSpans
	var sp wireSpanSample
	var t0, t1 uint64
	if sink != nil {
		t0 = sink.nowNS()
	}
	if directRecv {
		if err := t.postDirectRecv(0, recvLen, recvID); err != nil {
			return t.failWire(fmt.Errorf("post direct recv chunk 0: %w", err))
		}
	} else {
		if err := t.postRecv(0, recvLen, recvID); err != nil {
			return t.failWire(fmt.Errorf("post recv chunk 0 slot 0: %w", err))
		}
	}
	if sink != nil {
		t1 = sink.nowNS()
		sp.postRecvNS = t1 - t0
		t0 = t1
	}
	if directSend {
		if err := t.postDirectSend(0, sendLen, sendID); err != nil {
			return t.failWire(fmt.Errorf("post direct send chunk 0: %w", err))
		}
		if sink != nil {
			t1 = sink.nowNS()
			sp.postSendNS = t1 - t0
			t0 = t1
		}
	} else {
		if ackSend {
			t.sendBuf()[0] = 0
		} else {
			copy(t.sendBuf()[:n], src)
		}
		if sink != nil {
			t1 = sink.nowNS()
			sp.stageCopyNS = t1 - t0
			t0 = t1
		}
		if err := t.postSend(0, sendLen, sendID); err != nil {
			return t.failWire(fmt.Errorf("post send chunk 0 slot 0: %w", err))
		}
		if sink != nil {
			t1 = sink.nowNS()
			sp.postSendNS = t1 - t0
			t0 = t1
		}
	}
	seenSend := false
	seenRecv := false
	consumed := directRecv || ackRecv
	for !seenSend || !seenRecv {
		need := 2
		if seenSend || seenRecv {
			need = 1
		}
		if sink != nil {
			t0 = sink.nowNS()
		}
		wrs, err := t.poll(ctx, need)
		if err != nil {
			return t.failWire(fmt.Errorf("poll single chunk (n=%d seenSend=%v seenRecv=%v directSend=%v directRecv=%v): %w",
				n, seenSend, seenRecv, directSend, directRecv, err))
		}
		if sink != nil {
			sp.pollWaitNS += sink.nowNS() - t0
		}
		for _, wr := range wrs {
			if !wr.Success {
				return t.failWire(fmt.Errorf("rdma completion id=%#x status=%d: %w", wr.ID, wr.Status, ErrProtocol))
			}
			switch wr.ID {
			case sendID:
				if seenSend || wr.Kind != workSend {
					return t.failWire(fmt.Errorf("unexpected send completion id=%#x kind=%d: %w", wr.ID, wr.Kind, ErrProtocol))
				}
				seenSend = true
			case recvID:
				if seenRecv || wr.Kind != workRecv {
					return t.failWire(fmt.Errorf("unexpected recv completion id=%#x kind=%d: %w", wr.ID, wr.Kind, ErrProtocol))
				}
				if wr.Bytes != recvLen {
					return t.failWire(fmt.Errorf("rdma recv id=%#x delivered %d bytes, want %d: %w", wr.ID, wr.Bytes, recvLen, ErrProtocol))
				}
				seenRecv = true
			default:
				return t.failWire(fmt.Errorf("unexpected completion id=%#x kind=%d: %w", wr.ID, wr.Kind, ErrProtocol))
			}
		}
		if seenRecv && !consumed {
			if sink != nil {
				t0 = sink.nowNS()
			}
			if err := consume.consumeChunk(base, t.recvBuf()[:recvLen]); err != nil {
				return t.failWire(fmt.Errorf("consume chunk 0 slot 0: %w", err))
			}
			if sink != nil {
				sp.reduceNS += sink.nowNS() - t0
			}
			consumed = true
		}
	}
	if sink != nil {
		sink.record(sp)
	}
	return nil
}

func drivePipeline[T wireTransport, C chunkConsumer](ctx context.Context, t T, consume C, payload []byte, base int, ackSend, ackRecv bool) error {
	return runWire(ctx, t, wirePipeline[T, C]{
		t:       t,
		consume: consume,
		payload: payload,
		base:    base,
		ackSend: ackSend,
		ackRecv: ackRecv,
		credit:  nativeSendCredit,
	})
}

func driveSplitPipeline[T wireTransport, C chunkConsumer](ctx context.Context, t T, consume C, payload []byte, recvBytes, base int, ready <-chan struct{}) error {
	return runWire(ctx, t, wirePipeline[T, C]{
		t:         t,
		consume:   consume,
		payload:   payload,
		base:      base,
		split:     true,
		recvBytes: recvBytes,
		ready:     ready,
		credit:    nativeSendCredit,
	})
}

func runWire[T wireTransport, C chunkConsumer](ctx context.Context, t T, p wirePipeline[T, C]) error {
	slotStride := t.slotBytes()
	maxBytes := len(p.payload)
	if p.split && p.recvBytes > maxBytes {
		maxBytes = p.recvBytes
	}
	chunkSize := pipelineChunkSize(slotStride, maxBytes)
	chunks := chunkCountFor(maxBytes, chunkSize)
	if chunks == 0 {
		return nil
	}
	if chunks > workIDGenerationMax+1 {
		return fmt.Errorf("payload needs %d chunks (max %d): %w", chunks, workIDGenerationMax+1, ErrProtocol)
	}
	epoch, err := t.beginOp()
	if err != nil {
		return err
	}
	p.epoch = epoch
	p.peer = t.peerID()
	p.slotStride = slotStride
	p.chunkSize = chunkSize
	p.chunks = chunks
	if err := p.run(ctx); err != nil {
		return t.failWire(err)
	}
	return nil
}

func (p *wirePipeline[T, C]) run(ctx context.Context) error {
	if err := p.advance(ctx); err != nil {
		return err
	}
	if p.ready != nil && p.sendPosted < p.chunks {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("send gate: %w (%s)", err, p.describeOutstanding())
		}
		select {
		case <-p.ready:
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("send gate: %w (%s)", err, p.describeOutstanding())
			}
			p.ready = nil
		case <-ctx.Done():
			return fmt.Errorf("send gate: %w (%s)", ctx.Err(), p.describeOutstanding())
		}
		if err := p.advance(ctx); err != nil {
			return err
		}
	}
	for inflight := p.inFlight(); inflight > 0; inflight = p.inFlight() {
		batch := min(inflight, 2*nativeSlotDepth)
		wrs, err := p.t.poll(ctx, batch)
		if err != nil {
			return fmt.Errorf("poll: %w (%s)", err, p.describeOutstanding())
		}
		for _, wr := range wrs {
			if err := p.apply(wr); err != nil {
				return err
			}
		}
		if err := p.advance(ctx); err != nil {
			return err
		}
	}
	if p.recvDone != p.chunks || p.sendDone != p.chunks {
		return fmt.Errorf("exchange ended unfinished: %s: %w", p.describeOutstanding(), ErrProtocol)
	}
	return nil
}

// advance arms receives before posting sends (I5).
func (p *wirePipeline[T, C]) advance(ctx context.Context) error {
	if err := p.armReceives(); err != nil {
		return err
	}
	return p.postSends(ctx)
}

func (p *wirePipeline[T, C]) sendsPayload(chunk int) bool {
	return !p.ackSend && (!p.split || chunk < chunkCountFor(len(p.payload), p.chunkSize))
}

func (p *wirePipeline[T, C]) recvsPayload(chunk int) bool {
	return !p.ackRecv && (!p.split || chunk < chunkCountFor(p.recvBytes, p.chunkSize))
}

func (p *wirePipeline[T, C]) sendLen(chunk int) int {
	if !p.sendsPayload(chunk) {
		return creditAckBytes
	}
	return chunkLenFor(len(p.payload), chunk, p.chunkSize)
}

func (p *wirePipeline[T, C]) recvLen(chunk int) int {
	if !p.recvsPayload(chunk) {
		return creditAckBytes
	}
	if p.split {
		return chunkLenFor(p.recvBytes, chunk, p.chunkSize)
	}
	return chunkLenFor(len(p.payload), chunk, p.chunkSize)
}

func (p *wirePipeline[T, C]) armReceives() error {
	for p.recvArmed < p.chunks && p.recvArmed < p.recvDone+nativeSlotDepth {
		chunk := p.recvArmed
		slot := chunk % nativeSlotDepth
		n := p.recvLen(chunk)
		id, err := workID{Epoch: p.epoch, Peer: p.peer, Kind: workRecv, Slot: slot, Generation: uint16(chunk)}.encode()
		if err != nil {
			return err
		}
		if p.recvsPayload(chunk) && p.t.hasDirectRecv() {
			if err := p.t.postDirectRecv(chunk*p.chunkSize, n, id); err != nil {
				return fmt.Errorf("post direct recv chunk %d: %w", chunk, err)
			}
		} else if err := p.t.postRecv(slot, n, id); err != nil {
			return fmt.Errorf("post recv chunk %d slot %d: %w", chunk, slot, err)
		}
		p.recvArmed++
	}
	return nil
}

func (p *wirePipeline[T, C]) postSends(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("post send: %w (%s)", err, p.describeOutstanding())
	}
	if p.ready != nil {
		select {
		case <-p.ready:
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("send gate: %w (%s)", err, p.describeOutstanding())
			}
			p.ready = nil
		default:
			return nil
		}
	}
	for p.sendPosted < p.chunks &&
		p.sendPosted < p.sendDone+nativeSlotDepth &&
		p.sendPosted < p.recvDone+p.credit {
		chunk := p.sendPosted
		slot := chunk % nativeSlotDepth
		n := p.sendLen(chunk)
		id, err := workID{Epoch: p.epoch, Peer: p.peer, Kind: workSend, Slot: slot, Generation: uint16(chunk)}.encode()
		if err != nil {
			return err
		}
		if p.sendsPayload(chunk) && p.t.hasDirectSend() {
			if err := p.t.postDirectSend(chunk*p.chunkSize, n, id); err != nil {
				return fmt.Errorf("post direct send chunk %d: %w", chunk, err)
			}
		} else {
			so := slot * p.slotStride
			if p.sendsPayload(chunk) {
				off := chunk * p.chunkSize
				copy(p.t.sendBuf()[so:so+n], p.payload[off:off+n])
			} else {
				p.t.sendBuf()[so] = 0
			}
			if err := p.t.postSend(slot, n, id); err != nil {
				return fmt.Errorf("post send chunk %d slot %d: %w", chunk, slot, err)
			}
		}
		p.sendPosted++
	}
	return nil
}

func (p *wirePipeline[T, C]) apply(wr wireCompletion) error {
	if !wr.Success {
		return fmt.Errorf("rdma completion id=%#x status=%d (%s): %w", wr.ID, wr.Status, p.describeOutstanding(), ErrProtocol)
	}
	switch wr.Kind {
	case workRecv:
		if p.recvDone == p.recvArmed {
			return fmt.Errorf("rdma recv completion id=%#x with no receive outstanding (%s): %w", wr.ID, p.describeOutstanding(), ErrProtocol)
		}
		chunk := p.recvDone
		slot := chunk % nativeSlotDepth
		want, err := workID{Epoch: p.epoch, Peer: p.peer, Kind: workRecv, Slot: slot, Generation: uint16(chunk)}.encode()
		if err != nil {
			return err
		}
		if wr.ID != want {
			return fmt.Errorf("rdma recv completion id=%#x, want chunk %d id=%#x: %w", wr.ID, chunk, want, ErrProtocol)
		}
		n := p.recvLen(chunk)
		if wr.Bytes != n {
			return fmt.Errorf("rdma recv id=%#x delivered %d bytes, want %d: %w", wr.ID, wr.Bytes, n, ErrProtocol)
		}
		if p.recvsPayload(chunk) && !p.t.hasDirectRecv() {
			so := slot * p.slotStride
			if err := p.consume.consumeChunk(p.base+chunk*p.chunkSize, p.t.recvBuf()[so:so+n]); err != nil {
				return fmt.Errorf("consume chunk %d slot %d: %w", chunk, slot, err)
			}
		}
		// I5: advance recvDone only after consumeChunk finishes.
		p.recvDone++
	case workSend:
		if p.sendDone == p.sendPosted {
			return fmt.Errorf("rdma send completion id=%#x with no send outstanding (%s): %w", wr.ID, p.describeOutstanding(), ErrProtocol)
		}
		chunk := p.sendDone
		slot := chunk % nativeSlotDepth
		want, err := workID{Epoch: p.epoch, Peer: p.peer, Kind: workSend, Slot: slot, Generation: uint16(chunk)}.encode()
		if err != nil {
			return err
		}
		if wr.ID != want {
			return fmt.Errorf("rdma send completion id=%#x, want chunk %d id=%#x: %w", wr.ID, chunk, want, ErrProtocol)
		}
		p.sendDone++
	default:
		return fmt.Errorf("rdma completion id=%#x has unknown kind %d (%s): %w", wr.ID, wr.Kind, p.describeOutstanding(), ErrProtocol)
	}
	return nil
}

func (p *wirePipeline[T, C]) inFlight() int {
	return p.recvArmed - p.recvDone + p.sendPosted - p.sendDone
}

func (p *wirePipeline[T, C]) describeOutstanding() string {
	var b strings.Builder
	fmt.Fprintf(&b, "epoch=%d peer=%d recv %d/%d (%d armed); send %d/%d (%d posted)",
		p.epoch, p.peer, p.recvDone, p.chunks, p.recvArmed, p.sendDone, p.chunks, p.sendPosted)
	return b.String()
}

func wireExchangeInto[T wireTransport](ctx context.Context, t T, src, dst []byte, base int) error {
	return driveWire(ctx, t, copyConsumer{dst: dst}, src, base)
}

func wireSend[T wireTransport](ctx context.Context, t T, src []byte) error {
	if len(src) == 0 {
		return nil
	}
	if len(src) <= t.slotBytes() {
		return driveOneChunkMode(ctx, t, discardConsumer{}, src, 0, false, true)
	}
	return drivePipeline(ctx, t, discardConsumer{}, src, 0, false, true)
}

func wireRecv[T wireTransport](ctx context.Context, t T, dst []byte) error {
	if len(dst) == 0 {
		return nil
	}
	if len(dst) <= t.slotBytes() {
		return driveOneChunkMode(ctx, t, copyConsumer{dst: dst}, dst, 0, true, false)
	}
	return drivePipeline(ctx, t, copyConsumer{dst: dst}, dst, 0, true, false)
}

const (
	multiWirePollCheckInterval = 256
	multiWirePollSpinLimit     = 1 << 16
	multiWirePollBackoffSleep  = 10 * time.Microsecond
)

// driveMultiWire exchanges striped payloads across up to jacclMeshMaxWires
// links concurrently from a single caller thread. Receives are armed across
// every active wire before any sends are posted, and completions are polled in
// one tight round-robin loop with zero heap allocations.
func driveMultiWire[T multiWireTransport, C chunkConsumer](ctx context.Context, wires []T, consumers []C, srcs [][]byte) error {
	return driveMultiWireMode(ctx, wires, consumers, srcs, false, false)
}

func driveMultiWireMode[T multiWireTransport, C chunkConsumer](ctx context.Context, wires []T, consumers []C, srcs [][]byte, ackSend, ackRecv bool) error {
	if len(wires) == 0 {
		return nil
	}
	if len(wires) > jacclMeshMaxWires || len(consumers) != len(wires) || len(srcs) != len(wires) {
		return fmt.Errorf("multi-wire dispatch: wires=%d consumers=%d srcs=%d: %w", len(wires), len(consumers), len(srcs), ErrProtocol)
	}
	var pipes [jacclMeshMaxWires]wirePipeline[T, C]
	var deadlines [jacclMeshMaxWires]time.Time
	var deadlineChecked [jacclMeshMaxWires]bool
	active := 0
	for i := range wires {
		if len(srcs[i]) == 0 {
			continue
		}
		t := wires[i]
		slotStride := t.slotBytes()
		chunkSize := pipelineChunkSize(slotStride, len(srcs[i]))
		chunks := chunkCountFor(len(srcs[i]), chunkSize)
		if chunks > workIDGenerationMax+1 {
			return fmt.Errorf("wire %d payload needs %d chunks (max %d): %w", i, chunks, workIDGenerationMax+1, ErrProtocol)
		}
		pipes[active] = wirePipeline[T, C]{
			t:          t,
			consume:    consumers[i],
			payload:    srcs[i],
			slotStride: slotStride,
			chunkSize:  chunkSize,
			chunks:     chunks,
			ackSend:    ackSend,
			ackRecv:    ackRecv,
			credit:     nativeSendCredit,
		}
		active++
	}
	if active == 0 {
		return nil
	}
	failAll := func(err error) error {
		for w := range active {
			pipes[w].t.failWire(err)
		}
		return err
	}
	for w := range active {
		epoch, err := pipes[w].t.beginOp()
		if err != nil {
			return failAll(err)
		}
		pipes[w].epoch = epoch
		pipes[w].peer = pipes[w].t.peerID()
	}
	// Arm receives across every wire before posting any sends (I5).
	for w := range active {
		if err := pipes[w].armReceives(); err != nil {
			return failAll(err)
		}
	}
	for w := range active {
		if err := pipes[w].postSends(ctx); err != nil {
			return failAll(err)
		}
	}
	remaining := active
	for spins := 0; remaining > 0; {
		progressed := false
		for w := range active {
			p := &pipes[w]
			inflight := p.inFlight()
			if inflight == 0 {
				continue
			}
			batch := min(inflight, 2*nativeSlotDepth)
			wrs, err := p.t.pollOnce(batch)
			if err != nil {
				return failAll(fmt.Errorf("wire %d poll: %w (%s)", w, err, p.describeOutstanding()))
			}
			if len(wrs) == 0 {
				continue
			}
			progressed = true
			deadlineChecked[w] = false
			deadlines[w] = time.Time{}
			for _, wr := range wrs {
				if err := p.apply(wr); err != nil {
					return failAll(fmt.Errorf("wire %d: %w", w, err))
				}
			}
			if err := p.advance(ctx); err != nil {
				return failAll(fmt.Errorf("wire %d: %w", w, err))
			}
			if p.inFlight() == 0 {
				if p.recvDone != p.chunks || p.sendDone != p.chunks {
					return failAll(fmt.Errorf("wire %d exchange ended unfinished: %s: %w", w, p.describeOutstanding(), ErrProtocol))
				}
				remaining--
			}
		}
		if progressed {
			spins = 0
			continue
		}
		spins++
		if spins&(multiWirePollCheckInterval-1) != 0 {
			continue
		}
		for w := range active {
			if pipes[w].inFlight() == 0 {
				continue
			}
			var err error
			deadlines[w], deadlineChecked[w], err = pipes[w].t.checkStall(ctx, deadlines[w], deadlineChecked[w])
			if err != nil {
				return failAll(fmt.Errorf("wire %d poll: %w (%s)", w, err, pipes[w].describeOutstanding()))
			}
		}
		if spins >= multiWirePollSpinLimit {
			time.Sleep(multiWirePollBackoffSleep)
		}
	}
	return nil
}
