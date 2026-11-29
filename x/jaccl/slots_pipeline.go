package jaccl

import (
	"context"
	"fmt"
	"strings"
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
// slot stride. For 512 KiB < totalBytes <= 4 MiB, 256 KiB chunks increase
// pipeline overlap while reusing the same 512 KiB registered slots.
func pipelineChunkSize(slotStride, totalBytes int) int {
	if slotStride >= nativeSlotBytes && totalBytes > slotStride && totalBytes <= midBandMaxPayloadLen {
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
	if chunkCountFor(len(src), t.slotBytes()) == 1 {
		return driveOneChunk(ctx, t, consume, src, base)
	}
	return drivePipeline(ctx, t, consume, src, base, false, false)
}

// driveOneChunk exchanges a single chunk (<= slotBytes): arm exact-length
// receive, stage and post send, reap both completions, consume.
func driveOneChunk[T wireTransport, C chunkConsumer](ctx context.Context, t T, consume C, src []byte, base int) error {
	epoch, err := t.beginOp()
	if err != nil {
		return err
	}
	peer := t.peerID()
	n := len(src)
	recvID, err := workID{Epoch: epoch, Peer: peer, Kind: workRecv, Slot: 0, Generation: 0}.encode()
	if err != nil {
		return t.failWire(err)
	}
	sendID, err := workID{Epoch: epoch, Peer: peer, Kind: workSend, Slot: 0, Generation: 0}.encode()
	if err != nil {
		return t.failWire(err)
	}
	sink := activeWireSpans
	var sp wireSpanSample
	var t0, t1 uint64
	if sink != nil {
		t0 = sink.nowNS()
	}
	if t.hasDirectRecv() {
		if err := t.postDirectRecv(0, n, recvID); err != nil {
			return t.failWire(fmt.Errorf("post direct recv chunk 0: %w", err))
		}
	} else {
		if err := t.postRecv(0, n, recvID); err != nil {
			return t.failWire(fmt.Errorf("post recv chunk 0 slot 0: %w", err))
		}
	}
	if sink != nil {
		t1 = sink.nowNS()
		sp.postRecvNS = t1 - t0
		t0 = t1
	}
	if t.hasDirectSend() {
		if err := t.postDirectSend(0, n, sendID); err != nil {
			return t.failWire(fmt.Errorf("post direct send chunk 0: %w", err))
		}
		if sink != nil {
			t1 = sink.nowNS()
			sp.postSendNS = t1 - t0
			t0 = t1
		}
	} else {
		copy(t.sendBuf()[:n], src)
		if sink != nil {
			t1 = sink.nowNS()
			sp.stageCopyNS = t1 - t0
			t0 = t1
		}
		if err := t.postSend(0, n, sendID); err != nil {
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
	consumed := t.hasDirectRecv()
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
				n, seenSend, seenRecv, t.hasDirectSend(), t.hasDirectRecv(), err))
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
				if wr.Bytes != n {
					return t.failWire(fmt.Errorf("rdma recv id=%#x delivered %d bytes, want %d: %w", wr.ID, wr.Bytes, n, ErrProtocol))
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
			if err := consume.consumeChunk(base, t.recvBuf()[:n]); err != nil {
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
	return drivePipeline(ctx, t, discardConsumer{}, src, 0, false, true)
}

func wireRecv[T wireTransport](ctx context.Context, t T, dst []byte) error {
	if len(dst) == 0 {
		return nil
	}
	return drivePipeline(ctx, t, copyConsumer{dst: dst}, dst, 0, true, false)
}
