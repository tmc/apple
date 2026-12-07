//go:build darwin && arm64

package jaccl

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/tmc/apple/rdma"
)

const (
	pollCheckInterval = 256
	pollSpinLimit     = 16384
	pollBackoffSleep  = 10 * time.Microsecond
)

// Compile-time guard (I7): pollWC must hold at least 2*nativeSlotDepth entries.
var _ [len(nativeLink{}.pollWC) - 2*nativeSlotDepth]struct{}

// nativeLink owns one UC QP and its persistent registered send and receive
// buffers. Descriptors are link fields because the provider may read them for
// the whole verbs call; they must not be per-operation stack values.
type nativeLink struct {
	device *nativeDevice
	peer   int

	pd     rdma.RDMAPD
	cq     rdma.RDMACQ
	qp     rdma.RDMAQP
	sendMR rdma.RDMAMR
	recvMR rdma.RDMAMR

	send []byte
	recv []byte

	sendBaseAddr uint64
	recvBaseAddr uint64
	sendLKey     uint32
	recvLKey     uint32
	poller       rdma.IbvCQPoller
	poster       rdma.IbvQPPoster

	sendSGE     rdma.IbvSGE
	sendWR      rdma.IbvSendWR
	sendBad     *rdma.IbvSendWR
	recvSGE     rdma.IbvSGE
	recvWR      rdma.IbvRecvWR
	recvBad     *rdma.IbvRecvWR
	pollWC      [2 * nativeSlotDepth]rdma.IbvWC
	pollScratch [2 * nativeSlotDepth]wireCompletion

	// Single-owner per-link datapath state, serialized by nativeBackend.operationMu
	// (one goroutine drives a given link at a time). opEpoch is atomic so the
	// background TCP control reader can answer frameEpochQuery without touching
	// the datapath; localEpoch mirrors opEpoch so beginOp avoids an atomic RMW.
	localEpoch     uint32
	opEpoch        atomic.Uint32
	peerArrived    bool
	poison         error
	closed         <-chan struct{}
	aborted        <-chan struct{}
	closedFlag     *atomic.Bool
	abortedFlag    *atomic.Bool
	abortErr       func() error
	queryPeerEpoch func(ctx context.Context) (uint32, error)
	opTimeout      time.Duration

	// Optional zero-copy direct MR bindings for the current operation, pinned in
	// nativeBackend.mrCache and released strictly after WR completion.
	directSendBase uint64
	directSendLen  uint64
	directSendLKey uint32
	directRecvBase uint64
	directRecvLen  uint64
	directRecvLKey uint32

	// Three-phase teardown: qpCleanup destroys the QP, resourceCleanup
	// deregisters MRs, unmaps backing memory, and destroys the CQ, and
	// pdCleanup deallocates this link's dedicated protection domain (after
	// mrCache closes and before the shared ibv_context closes).
	qpCleanup       closeStack
	resourceCleanup closeStack
	pdCleanup       closeStack
}

func newNativeLink(device *nativeDevice, peer int) (*nativeLink, error) {
	if device == nil || device.context == 0 {
		return nil, fmt.Errorf("create link to rank %d: %w", peer, ErrUnsupported)
	}
	if peer < 0 || peer > workIDPeerMax {
		return nil, fmt.Errorf("create link peer %d: %w", peer, ErrProtocol)
	}
	// Allocate a dedicated ibv_pd per link on the physical device's single
	// ibv_context. Opening two ibv_contexts on the same rdma_enX deadlocks
	// IOUserRDMA on macOS 26.6.2, while sharing one PD across ring QPs logs
	// IOConnectUnmapMemory kr=0xe00002c2 on teardown.
	pd, err := rdma.IbvAllocPd(device.context)
	if err != nil {
		return nil, fmt.Errorf("allocate protection domain: %w", err)
	}
	if pd == 0 {
		return nil, fmt.Errorf("allocate protection domain: %w", ErrUnsupported)
	}
	cq, err := rdma.IbvCreateCq(device.context, 2*nativeSlotDepth, 0, 0, 0)
	if err != nil {
		_ = nativeCloseLink(0, 0, 0, nil, nil, 0, pd)
		return nil, fmt.Errorf("create completion queue: %w", err)
	}
	if cq == 0 {
		_ = nativeCloseLink(0, 0, 0, nil, nil, 0, pd)
		return nil, fmt.Errorf("create completion queue: %w", ErrUnsupported)
	}
	init := rdma.IbvQPInitAttr{
		SendCQ: cq,
		RecvCQ: cq,
		Cap: rdma.IbvQPCap{
			MaxSendWR:  nativeSlotDepth,
			MaxRecvWR:  nativeSlotDepth,
			MaxSendSGE: 1,
			MaxRecvSGE: 1,
		},
		QPType:   rdma.IBV_QPT_UC,
		SQSigAll: 1,
	}
	qp, err := rdma.IbvCreateQpAttr(pd, &init)
	if err != nil {
		_ = nativeCloseLink(0, 0, 0, nil, nil, cq, pd)
		return nil, fmt.Errorf("create queue pair: %w", err)
	}
	if qp == 0 {
		_ = nativeCloseLink(0, 0, 0, nil, nil, cq, pd)
		return nil, fmt.Errorf("create queue pair: %w", ErrUnsupported)
	}

	send, err := newNativeMemory(nativeSlotDepth * nativeSlotBytes)
	if err != nil {
		_ = nativeCloseLink(qp, 0, 0, nil, nil, cq, pd)
		return nil, fmt.Errorf("allocate send memory: %w", err)
	}
	sendMR, err := registerNativeMemory(pd, send)
	if err != nil {
		_ = nativeCloseLink(qp, 0, 0, send, nil, cq, pd)
		return nil, fmt.Errorf("register send memory: %w", err)
	}
	recv, err := newNativeMemory(nativeSlotDepth * nativeSlotBytes)
	if err != nil {
		_ = nativeCloseLink(qp, sendMR, 0, send, nil, cq, pd)
		return nil, fmt.Errorf("allocate receive memory: %w", err)
	}
	recvMR, err := registerNativeMemory(pd, recv)
	if err != nil {
		_ = nativeCloseLink(qp, sendMR, 0, send, recv, cq, pd)
		return nil, fmt.Errorf("register receive memory: %w", err)
	}

	poller, err := rdma.NewIbvCQPoller(cq)
	if err != nil {
		_ = nativeCloseLink(qp, sendMR, recvMR, send, recv, cq, pd)
		return nil, fmt.Errorf("create completion poller: %w", err)
	}
	poster, err := rdma.NewIbvQPPoster(qp)
	if err != nil {
		_ = nativeCloseLink(qp, sendMR, recvMR, send, recv, cq, pd)
		return nil, fmt.Errorf("create queue-pair poster: %w", err)
	}
	var qpCleanup closeStack
	qpCleanup.add(func() error {
		rc, err := rdma.IbvDestroyQp(qp)
		return nativeProviderRC("ibv_destroy_qp", int(rc), err)
	})
	var resourceCleanup closeStack
	resourceCleanup.add(func() error {
		rc, err := rdma.IbvDestroyCq(cq)
		return nativeProviderRC("ibv_destroy_cq", int(rc), err)
	})
	resourceCleanup.add(releaseNativeMemory(send))
	resourceCleanup.add(nativeDeregister(sendMR))
	resourceCleanup.add(releaseNativeMemory(recv))
	resourceCleanup.add(nativeDeregister(recvMR))
	var pdCleanup closeStack
	pdCleanup.add(func() error {
		rc, err := rdma.IbvDeallocPd(pd)
		return nativeProviderRC("ibv_dealloc_pd", int(rc), err)
	})
	link := &nativeLink{
		device:          device,
		peer:            peer,
		pd:              pd,
		cq:              cq,
		qp:              qp,
		sendMR:          sendMR,
		recvMR:          recvMR,
		send:            send,
		recv:            recv,
		sendBaseAddr:    uint64(uintptr(unsafe.Pointer(unsafe.SliceData(send)))),
		recvBaseAddr:    uint64(uintptr(unsafe.Pointer(unsafe.SliceData(recv)))),
		sendLKey:        rdma.Ibv_mr_lkey(sendMR),
		recvLKey:        rdma.Ibv_mr_lkey(recvMR),
		poller:          poller,
		poster:          poster,
		qpCleanup:       qpCleanup,
		resourceCleanup: resourceCleanup,
		pdCleanup:       pdCleanup,
	}
	link.sendSGE.LKey = link.sendLKey
	link.sendWR = rdma.IbvSendWR{
		SGList:    &link.sendSGE,
		NumSGE:    1,
		Opcode:    rdma.IBV_WR_SEND,
		SendFlags: rdma.IBV_SEND_SIGNALED,
	}
	link.recvSGE.LKey = link.recvLKey
	link.recvWR = rdma.IbvRecvWR{
		SGList: &link.recvSGE,
		NumSGE: 1,
	}
	return link, nil
}

func nativeCloseLink(qp rdma.RDMAQP, sendMR, recvMR rdma.RDMAMR, send, recv []byte, cq rdma.RDMACQ, pd rdma.RDMAPD) error {
	var errs []error
	if qp != 0 {
		rc, err := rdma.IbvDestroyQp(qp)
		errs = append(errs, nativeProviderRC("ibv_destroy_qp", int(rc), err))
	}
	if recvMR != 0 {
		errs = append(errs, nativeDeregister(recvMR)())
	}
	if recv != nil {
		errs = append(errs, releaseNativeMemory(recv)())
	}
	if sendMR != 0 {
		errs = append(errs, nativeDeregister(sendMR)())
	}
	if send != nil {
		errs = append(errs, releaseNativeMemory(send)())
	}
	if cq != 0 {
		rc, err := rdma.IbvDestroyCq(cq)
		errs = append(errs, nativeProviderRC("ibv_destroy_cq", int(rc), err))
	}
	if pd != 0 {
		rc, err := rdma.IbvDeallocPd(pd)
		errs = append(errs, nativeProviderRC("ibv_dealloc_pd", int(rc), err))
	}
	return errors.Join(errs...)
}

// newNativeMemory allocates a page-backed buffer acceptable to the Apple RDMA
// provider. It must be released after its registered memory region is closed.
func newNativeMemory(length int) ([]byte, error) {
	if length <= 0 {
		return nil, fmt.Errorf("allocate memory length %d: %w", length, ErrProtocol)
	}
	buffer, err := syscall.Mmap(-1, 0, length, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		return nil, fmt.Errorf("mmap %d bytes: %w", length, err)
	}
	return buffer, nil
}

func releaseNativeMemory(buffer []byte) func() error {
	return func() error {
		if len(buffer) == 0 {
			return nil
		}
		if err := syscall.Munmap(buffer); err != nil {
			return fmt.Errorf("munmap %d bytes: %w", len(buffer), err)
		}
		return nil
	}
}

func registerNativeMemory(pd rdma.RDMAPD, buffer []byte) (rdma.RDMAMR, error) {
	if len(buffer) == 0 {
		return 0, fmt.Errorf("register zero-length memory: %w", ErrProtocol)
	}
	mr, err := rdma.IbvRegMr(pd, uintptr(unsafe.Pointer(unsafe.SliceData(buffer))), uintptr(len(buffer)), rdma.IBV_ACCESS_LOCAL_WRITE)
	runtime.KeepAlive(buffer)
	if err != nil {
		return 0, err
	}
	if mr == 0 {
		return 0, fmt.Errorf("provider returned zero memory region: %w", ErrUnsupported)
	}
	return mr, nil
}

func nativeDeregister(mr rdma.RDMAMR) func() error {
	return func() error {
		rc, err := rdma.IbvDeregMr(mr)
		return nativeProviderRC("ibv_dereg_mr", int(rc), err)
	}
}

// destroyQP destroys only the queue pair for this link. It is safe to call
// more than once.
func (l *nativeLink) destroyQP() error {
	if l == nil {
		return nil
	}
	err := l.qpCleanup.close()
	l.qp = 0
	l.poster = rdma.IbvQPPoster{}
	l.sendBad = nil
	l.recvBad = nil
	return err
}

// closeResources deregisters MRs, unmaps staging buffers, and destroys the CQ.
// All QPs sharing this link's PD must already be destroyed before calling this.
func (l *nativeLink) closeResources() error {
	if l == nil {
		return nil
	}
	err := l.resourceCleanup.close()
	l.cq = 0
	l.sendMR = 0
	l.recvMR = 0
	l.send = nil
	l.recv = nil
	l.sendLKey = 0
	l.recvLKey = 0
	l.poller = rdma.IbvCQPoller{}
	l.device = nil
	return err
}

// deallocPD deallocates this link's dedicated protection domain. All QPs, MRs
// (including mrCache entries), and CQs on this PD must already be closed.
func (l *nativeLink) deallocPD() error {
	if l == nil {
		return nil
	}
	err := l.pdCleanup.close()
	l.pd = 0
	return err
}

// Close destroys the QP before either MR, then its CQ, then its dedicated PD.
// The shared context belongs to nativeDevice and closes after all links close.
func (l *nativeLink) Close() error {
	if l == nil {
		return nil
	}
	return errors.Join(l.destroyQP(), l.closeResources(), l.deallocPD())
}

// closeNativeLinks tears down all links' QPs, MRs, and CQs in two phases: every
// QP is destroyed before any MR is deregistered or CQ is destroyed. Call
// deallocNativeLinkPDs after mrCache.Close() to release per-link PDs.
func closeNativeLinks(links map[linkKey]*nativeLink) error {
	keys := sortedLinkKeys(links)
	var errs []error
	for _, key := range keys {
		if link := links[key]; link != nil {
			errs = append(errs, link.destroyQP())
		}
	}
	for _, key := range keys {
		if link := links[key]; link != nil {
			errs = append(errs, link.closeResources())
		}
	}
	return errors.Join(errs...)
}

// deallocNativeLinkPDs deallocates every link's dedicated ibv_pd and clears the
// link map. Must run after closeNativeLinks and mrCache.Close(), and before
// nativeDevice.Close().
func deallocNativeLinkPDs(links map[linkKey]*nativeLink) error {
	keys := sortedLinkKeys(links)
	var errs []error
	for _, key := range keys {
		if link := links[key]; link != nil {
			errs = append(errs, link.deallocPD())
			links[key] = nil
		}
	}
	return errors.Join(errs...)
}

// wireTransport implementation for *nativeLink.

func (l *nativeLink) peerID() int    { return l.peer }
func (l *nativeLink) slotBytes() int { return nativeSlotBytes }
func (l *nativeLink) sendBuf() []byte {
	return l.send
}
func (l *nativeLink) recvBuf() []byte {
	return l.recv
}
func (l *nativeLink) hasDirectSend() bool {
	return l.directSendLKey != 0
}
func (l *nativeLink) hasDirectRecv() bool {
	return l.directRecvLKey != 0
}

func (l *nativeLink) postDirectRecv(offset, length int, id uint64) error {
	if l == nil || l.directRecvLKey == 0 || offset < 0 || length < 0 || length > nativeSlotBytes || uint64(offset)+uint64(length) > l.directRecvLen {
		return fmt.Errorf("post direct receive offset=%d length=%d: %w", offset, length, ErrProtocol)
	}
	l.recvSGE.Addr = l.directRecvBase + uint64(offset)
	l.recvSGE.Length = uint32(length)
	l.recvSGE.LKey = l.directRecvLKey
	l.recvWR.WRID = id
	l.recvBad = nil
	rc := l.poster.PostRecv(&l.recvWR, &l.recvBad)
	runtime.KeepAlive(l)
	if rc != 0 {
		return fmt.Errorf("ibv_post_recv: rc=%d", rc)
	}
	return nil
}

func (l *nativeLink) postDirectSend(offset, length int, id uint64) error {
	if l == nil || l.directSendLKey == 0 || offset < 0 || length < 0 || length > nativeSlotBytes || uint64(offset)+uint64(length) > l.directSendLen {
		return fmt.Errorf("post direct send offset=%d length=%d: %w", offset, length, ErrProtocol)
	}
	l.sendSGE.Addr = l.directSendBase + uint64(offset)
	l.sendSGE.Length = uint32(length)
	l.sendSGE.LKey = l.directSendLKey
	l.sendWR.WRID = id
	l.sendBad = nil
	rc := l.poster.PostSend(&l.sendWR, &l.sendBad)
	runtime.KeepAlive(l)
	if rc != 0 {
		return fmt.Errorf("ibv_post_send: rc=%d", rc)
	}
	return nil
}

func (l *nativeLink) beginOp() (uint32, error) {
	if l == nil {
		return 0, ErrClosed
	}
	if l.poison != nil {
		return 0, fmt.Errorf("link to rank %d: %w: %w", l.peer, ErrPoisoned, l.poison)
	}
	if l.abortedFlag != nil {
		if l.abortedFlag.Load() {
			err := l.peerAbortErr()
			l.failWire(err)
			return 0, err
		}
	} else if l.aborted != nil {
		select {
		case <-l.aborted:
			err := l.peerAbortErr()
			l.failWire(err)
			return 0, err
		default:
		}
	}
	next := l.localEpoch + 1
	if next == 0 {
		next = 1
	}
	l.localEpoch = next
	l.opEpoch.Store(next)
	l.peerArrived = false
	return next, nil
}

func (l *nativeLink) peerAbortErr() error {
	if l != nil && l.abortErr != nil {
		if err := l.abortErr(); err != nil {
			return err
		}
	}
	return ErrPeerAborted
}

func (l *nativeLink) failWire(err error) error {
	if l != nil && err != nil && l.poison == nil {
		l.poison = err
	}
	return err
}

func (l *nativeLink) postRecv(slot, length int, id uint64) error {
	if err := l.slotRange(slot, length); err != nil {
		return fmt.Errorf("post receive: %w", err)
	}
	l.recvSGE.Addr = l.recvBaseAddr + uint64(slot*nativeSlotBytes)
	l.recvSGE.Length = uint32(length)
	l.recvSGE.LKey = l.recvLKey
	l.recvWR.WRID = id
	l.recvBad = nil
	rc := l.poster.PostRecv(&l.recvWR, &l.recvBad)
	runtime.KeepAlive(l)
	if rc != 0 {
		return fmt.Errorf("ibv_post_recv: rc=%d", rc)
	}
	return nil
}

func (l *nativeLink) postSend(slot, length int, id uint64) error {
	if err := l.slotRange(slot, length); err != nil {
		return fmt.Errorf("post send: %w", err)
	}
	l.sendSGE.Addr = l.sendBaseAddr + uint64(slot*nativeSlotBytes)
	l.sendSGE.Length = uint32(length)
	l.sendSGE.LKey = l.sendLKey
	l.sendWR.WRID = id
	l.sendBad = nil
	rc := l.poster.PostSend(&l.sendWR, &l.sendBad)
	runtime.KeepAlive(l)
	if rc != 0 {
		return fmt.Errorf("ibv_post_send: rc=%d", rc)
	}
	return nil
}

func (l *nativeLink) pollOnce(maxCompletions int) ([]wireCompletion, error) {
	if l == nil || l.poller == (rdma.IbvCQPoller{}) {
		return nil, fmt.Errorf("poll completion: %w", ErrProtocol)
	}
	if maxCompletions <= 0 || maxCompletions > len(l.pollWC) {
		maxCompletions = len(l.pollWC)
	}
	n := l.poller.Poll(maxCompletions, &l.pollWC[0])
	if n < 0 {
		return nil, fmt.Errorf("ibv_poll_cq: rc=%d", n)
	}
	if n > maxCompletions {
		return nil, fmt.Errorf("ibv_poll_cq: returned %d for capacity %d: %w", n, maxCompletions, ErrProtocol)
	}
	if n == 0 {
		return nil, nil
	}
	for i := 0; i < n; i++ {
		wc := &l.pollWC[i]
		var kind workKind
		switch wc.Opcode {
		case rdma.IBV_WC_SEND:
			kind = workSend
		case rdma.IBV_WC_RECV:
			kind = workRecv
			if wc.Status == rdma.IBV_WC_SUCCESS {
				l.peerArrived = true
			}
		}
		l.pollScratch[i] = wireCompletion{
			ID:      wc.WRID,
			Kind:    kind,
			Bytes:   int(wc.ByteLen),
			Success: wc.Status == rdma.IBV_WC_SUCCESS,
			Status:  wc.Status,
		}
	}
	return l.pollScratch[:n], nil
}

func (l *nativeLink) checkStall(ctx context.Context, deadline time.Time, deadlineChecked bool) (time.Time, bool, error) {
	select {
	case <-ctx.Done():
		return deadline, deadlineChecked, ctx.Err()
	case <-l.aborted:
		return deadline, deadlineChecked, l.peerAbortErr()
	case <-l.closed:
		return deadline, deadlineChecked, ErrClosed
	default:
	}
	if l.opTimeout <= 0 {
		return deadline, deadlineChecked, nil
	}
	if !deadlineChecked {
		deadlineChecked = true
		if _, ok := ctx.Deadline(); !ok {
			deadline = time.Now().Add(l.opTimeout)
		}
		return deadline, deadlineChecked, nil
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		if l.peerArrived {
			return deadline, deadlineChecked, context.DeadlineExceeded
		}
		if l.queryPeerEpoch != nil {
			peerEpoch, err := l.queryPeerEpoch(ctx)
			if err != nil {
				if errors.Is(err, ErrPeerAborted) || ctx.Err() != nil {
					return deadline, deadlineChecked, err
				}
				return deadline, deadlineChecked, fmt.Errorf("query peer %d epoch: %w", l.peer, err)
			}
			if epochAtOrPast(peerEpoch, l.localEpoch) {
				return deadline, deadlineChecked, context.DeadlineExceeded
			}
		}
		// Peer has not entered this op yet (arrival skew); wait another OpTimeout.
		deadline = time.Now().Add(l.opTimeout)
	}
	return deadline, deadlineChecked, nil
}

func (l *nativeLink) poll(ctx context.Context, maxCompletions int) ([]wireCompletion, error) {
	if l == nil || l.poller == (rdma.IbvCQPoller{}) {
		return nil, fmt.Errorf("poll completion: %w", ErrProtocol)
	}
	var deadline time.Time
	var deadlineChecked bool
	for spins := 0; ; {
		wcs, err := l.pollOnce(maxCompletions)
		if err != nil || len(wcs) > 0 {
			return wcs, err
		}
		spins++
		if spins&(pollCheckInterval-1) != 0 {
			continue
		}
		var errStall error
		deadline, deadlineChecked, errStall = l.checkStall(ctx, deadline, deadlineChecked)
		if errStall != nil {
			return nil, errStall
		}
		if spins >= pollSpinLimit {
			time.Sleep(pollBackoffSleep)
		}
	}
}

func validateCompletion(completion rdma.IbvWC, want uint64, opcode int32, length int) error {
	if completion.WRID != want || completion.Opcode != opcode || completion.Status != rdma.IBV_WC_SUCCESS {
		return fmt.Errorf("completion id=%#x opcode=%d status=%d, want id=%#x opcode=%d success: %w", completion.WRID, completion.Opcode, completion.Status, want, opcode, ErrProtocol)
	}
	if opcode == rdma.IBV_WC_RECV && int(completion.ByteLen) != length {
		return fmt.Errorf("receive completion length %d, want %d: %w", completion.ByteLen, length, ErrProtocol)
	}
	return nil
}

func (l *nativeLink) slotRange(slot, length int) error {
	if l == nil || slot < 0 || slot >= nativeSlotDepth || length < 0 || length > nativeSlotBytes {
		return fmt.Errorf("slot=%d length=%d: %w", slot, length, ErrProtocol)
	}
	return nil
}
