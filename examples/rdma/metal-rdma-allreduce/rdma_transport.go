//go:build darwin

package main

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"runtime"
	"time"

	"github.com/tmc/apple/rdma"
	xrdma "github.com/tmc/apple/x/rdma"
	"github.com/tmc/apple/x/unifiedtrace"
)

const (
	defaultRDMAFrameBytes = 512 << 10 // 512 KiB Apple TB RDMA sweet spot
	maxRDMAFrameBytes     = 1 << 20   // 1 MiB Apple TB RDMA single-WR ceiling
	rdmaPipelineDepth     = 4
	rdmaSendCredit        = rdmaPipelineDepth / 2 // 2
	maxPSN                = 1<<24 - 1

	wrKindSend = 1
	wrKindRecv = 2
)

// Compile-time causal credit invariant: 2*sendCredit <= pipelineDepth.
const _ = uint(rdmaPipelineDepth - 2*rdmaSendCredit)

// DeviceProbe summarizes one RDMA device discovered via librdma.
type DeviceProbe struct {
	Name          string
	PortState     int32
	PortStateName string
	LinkLayer     uint8
	LinkLayerName string
	ActiveMTU     int32
	MaxMTU        int32
	RouteGIDIndex int
	HasSafeRoute  bool
	Error         string
}

// MRProbeResult reports the outcome of probing RDMA devices and attempting
// ibv_reg_mr on the exact page-aligned MTLBuffer backing slab.
type MRProbeResult struct {
	LibRDMAAvailable bool
	Devices          []DeviceProbe
	SelectedDevice   string
	ActivePortFound  bool
	MRRegistered     bool
	MRHandle         uintptr
	MRLKey           uint32
	MRRKey           uint32
	MRAddr           uintptr
	MRLength         int
	MRError          string
}

// ProbeAndRegisterMetalMR inspects all local RDMA devices and attempts to
// register slab's exact page-aligned virtual address as an RDMA Memory Region.
// It always cleans up the MR, PD, context, and device list before returning.
func ProbeAndRegisterMetalMR(slab *MetalSlab, preferredDevice string) MRProbeResult {
	res := MRProbeResult{
		LibRDMAAvailable: rdma.Available(),
		MRAddr:           slab.Addr(),
		MRLength:         slab.AlignedBytes(),
	}
	if !res.LibRDMAAvailable {
		res.MRError = "librdma not available on this host"
		return res
	}

	dl, err := rdma.OpenDeviceList()
	if err != nil {
		res.MRError = fmt.Sprintf("ibv_get_device_list: %v", err)
		return res
	}
	defer func() { _ = dl.Close() }()

	devices := dl.Devices()
	if len(devices) == 0 {
		res.MRError = "no RDMA devices reported by librdma"
		return res
	}

	var chosen *rdma.Device
	var chosenActive bool
	for i := range devices {
		dev := devices[i]
		dp := probeSingleDevice(dev)
		res.Devices = append(res.Devices, dp)

		if preferredDevice != "" && dev.Name != preferredDevice {
			continue
		}
		if dp.PortState == rdma.IBV_PORT_ACTIVE && dp.HasSafeRoute {
			res.ActivePortFound = true
			if !chosenActive {
				d := dev
				chosen = &d
				chosenActive = true
			}
		} else if chosen == nil && dp.Error == "" {
			d := dev
			chosen = &d
		}
	}

	if chosen == nil {
		if preferredDevice != "" {
			res.MRError = fmt.Sprintf("preferred RDMA device %q not found or could not be opened", preferredDevice)
		} else {
			res.MRError = "no usable RDMA device could be opened"
		}
		return res
	}

	res.SelectedDevice = chosen.Name
	ctxHandle, err := chosen.Open()
	if err != nil {
		res.MRError = fmt.Sprintf("ibv_open_device(%s): %v", chosen.Name, err)
		return res
	}
	chain := &xrdma.QPChain{Context: ctxHandle}
	defer func() { _ = chain.Close() }()

	pd, err := rdma.IbvAllocPd(ctxHandle)
	if err != nil {
		res.MRError = fmt.Sprintf("ibv_alloc_pd(%s): %v", chosen.Name, err)
		return res
	}
	chain.PD = pd

	mr, err := rdma.IbvRegMr(pd, slab.Addr(), uintptr(slab.AlignedBytes()), rdma.IBV_ACCESS_LOCAL_WRITE)
	runtime.KeepAlive(slab)
	if err != nil {
		res.MRError = fmt.Sprintf("ibv_reg_mr(%s, addr=%#x, len=%d): %v", chosen.Name, slab.Addr(), slab.AlignedBytes(), err)
		return res
	}
	if mr == 0 {
		res.MRError = fmt.Sprintf("ibv_reg_mr(%s) returned zero MR handle", chosen.Name)
		return res
	}
	chain.MR = mr

	res.MRRegistered = true
	res.MRHandle = uintptr(mr)
	res.MRLKey = rdma.Ibv_mr_lkey(mr)
	res.MRRKey = rdma.Ibv_mr_rkey(mr)
	return res
}

func probeSingleDevice(dev rdma.Device) DeviceProbe {
	dp := DeviceProbe{
		Name:          dev.Name,
		RouteGIDIndex: -1,
	}
	ctxHandle, err := dev.Open()
	if err != nil {
		dp.Error = err.Error()
		return dp
	}
	defer func() { _, _ = rdma.IbvCloseDevice(ctxHandle) }()

	var port rdma.IbvPortAttr
	rc, err := rdma.IbvQueryPortAttr(ctxHandle, 1, &port)
	if err != nil || rc != 0 {
		dp.Error = fmt.Sprintf("ibv_query_port: rc=%d err=%v", rc, err)
		return dp
	}
	dp.PortState = port.State
	dp.PortStateName = portStateName(port.State)
	dp.LinkLayer = port.LinkLayer
	dp.LinkLayerName = linkLayerName(port.LinkLayer)
	dp.ActiveMTU = port.ActiveMTU
	dp.MaxMTU = port.MaxMTU

	limit := xrdma.RouteGIDScanLimit(int32(port.GIDTblLen))
	gids := make([]xrdma.RouteGID, 0, limit)
	for idx := 0; idx < limit; idx++ {
		var gid rdma.IbvGID
		if grc, gerr := rdma.IbvQueryGidInto(ctxHandle, 1, idx, &gid); gerr == nil && grc == 0 {
			gids = append(gids, xrdma.RouteGID{Index: idx, GID: gid})
		}
	}
	if route, ok := xrdma.SelectRouteGID(gids, -1, port.LinkLayer); ok {
		dp.RouteGIDIndex = route.Index
		dp.HasSafeRoute = true
	}
	return dp
}

func portStateName(state int32) string {
	switch state {
	case rdma.IBV_PORT_NOP:
		return "PORT_NOP"
	case rdma.IBV_PORT_DOWN:
		return "PORT_DOWN"
	case rdma.IBV_PORT_INIT:
		return "PORT_INIT"
	case rdma.IBV_PORT_ARMED:
		return "PORT_ARMED"
	case rdma.IBV_PORT_ACTIVE:
		return "PORT_ACTIVE"
	case rdma.IBV_PORT_ACTIVE_DEFER:
		return "PORT_ACTIVE_DEFER"
	default:
		return fmt.Sprintf("PORT_STATE(%d)", state)
	}
}

func linkLayerName(ll uint8) string {
	switch ll {
	case rdma.IBV_LINK_LAYER_INFINIBAND:
		return "InfiniBand"
	case rdma.IBV_LINK_LAYER_ETHERNET:
		return "Ethernet"
	case rdma.IBV_LINK_LAYER_THUNDERBOLT:
		return "Thunderbolt"
	default:
		return fmt.Sprintf("Unspecified(%d)", ll)
	}
}

// LoopbackTCPExchange exchanges send0 -> recv1 and send1 -> recv0 over a local
// TCP loopback connection directly reading from and writing into the
// page-aligned MetalSlab backing slices.
func LoopbackTCPExchange(send0, recv0, send1, recv1 *MetalSlab) (time.Duration, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("loopback listen: %w", err)
	}
	defer ln.Close()

	type acceptRes struct {
		conn net.Conn
		err  error
	}
	acceptCh := make(chan acceptRes, 1)
	go func() {
		c, e := ln.Accept()
		acceptCh <- acceptRes{conn: c, err: e}
	}()

	c0, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		return 0, fmt.Errorf("loopback dial: %w", err)
	}
	defer c0.Close()

	ar := <-acceptCh
	if ar.err != nil {
		return 0, fmt.Errorf("loopback accept: %w", ar.err)
	}
	c1 := ar.conn
	defer c1.Close()

	start := time.Now()
	errCh := make(chan error, 4)
	go func() { errCh <- writeFull(c0, send0.PayloadBytes()) }()
	go func() { errCh <- writeFull(c1, send1.PayloadBytes()) }()
	go func() { errCh <- readFull(c0, recv0.PayloadBytes()) }()
	go func() { errCh <- readFull(c1, recv1.PayloadBytes()) }()

	var errs []error
	for range 4 {
		if e := <-errCh; e != nil {
			errs = append(errs, e)
		}
	}
	return time.Since(start), errors.Join(errs...)
}

func writeFull(w io.Writer, buf []byte) error {
	for len(buf) > 0 {
		n, err := w.Write(buf)
		if err != nil {
			return err
		}
		buf = buf[n:]
	}
	return nil
}

func readFull(r io.Reader, buf []byte) error {
	_, err := io.ReadFull(r, buf)
	return err
}

// QPHandshake is the OOB TCP control message exchanged between two nodes to
// bring up a UC queue pair and agree on tensor dimensions.
type QPHandshake struct {
	Rank      uint32      `json:"rank"`
	Elems     int         `json:"elems"`
	FrameSize int         `json:"frame_size"`
	QPN       uint32      `json:"qpn"`
	PSN       uint32      `json:"psn"`
	LID       uint16      `json:"lid"`
	GIDIndex  int         `json:"gid_index"`
	GID       rdma.IbvGID `json:"gid"`
	ActiveMTU int32       `json:"active_mtu"`
	LinkLayer uint8       `json:"link_layer"`
}

func encodeHandshake(h QPHandshake) ([]byte, error) {
	b, err := json.Marshal(h)
	if err != nil {
		return nil, fmt.Errorf("marshal handshake: %w", err)
	}
	return append(b, '\n'), nil
}

func decodeHandshake(r io.Reader) (QPHandshake, error) {
	var h QPHandshake
	dec := json.NewDecoder(r)
	if err := dec.Decode(&h); err != nil {
		return QPHandshake{}, fmt.Errorf("decode handshake: %w", err)
	}
	if h.QPN == 0 {
		return QPHandshake{}, fmt.Errorf("remote handshake has zero QPN")
	}
	if h.Elems <= 0 || h.FrameSize <= 0 {
		return QPHandshake{}, fmt.Errorf("remote handshake has invalid elems=%d frame=%d", h.Elems, h.FrameSize)
	}
	return h, nil
}

func randomPSN() (uint32, error) {
	var b [4]byte
	if _, err := cryptorand.Read(b[:]); err != nil {
		return 0, fmt.Errorf("generate PSN: %w", err)
	}
	psn := binary.LittleEndian.Uint32(b[:]) & maxPSN
	if psn == 0 {
		psn = 1
	}
	return psn, nil
}

// TwoNodeConfig configures a live two-node Metal-RDMA allreduce run.
type TwoNodeConfig struct {
	Role      string // "server" (rank 0) or "client" (rank 1)
	Addr      string // TCP OOB handshake address
	Device    string // optional RDMA device name
	Elems     int
	FrameSize int
	AllowRTR  bool
	Timeout   time.Duration
	Recorder  *unifiedtrace.Recorder
}

// TwoNodeResult captures metrics from a two-node Metal-RDMA allreduce run.
type TwoNodeResult struct {
	Rank         uint32
	DeviceName   string
	LocalQPN     uint32
	RemoteQPN    uint32
	SendLKey     uint32
	RecvLKey     uint32
	PayloadBytes int
	ExchangeTime time.Duration
	ReduceTime   time.Duration
	TensorSum    float64
	HardwareRDMA bool
}

// RunTwoNodeRDMAAllReduce runs a real 2-node zero-copy Metal-buffer RDMA
// exchange + GPU reduce_add allreduce.
func RunTwoNodeRDMAAllReduce(ctx context.Context, gpu *GPUContext, cfg TwoNodeConfig) (*TwoNodeResult, error) {
	if err := xrdma.RequireRTRAttemptAllowed(cfg.AllowRTR); err != nil {
		return nil, err
	}
	if !rdma.Available() {
		return nil, fmt.Errorf("librdma is not available on this host")
	}
	if cfg.FrameSize <= 0 {
		cfg.FrameSize = defaultRDMAFrameBytes
	}
	if cfg.FrameSize > maxRDMAFrameBytes {
		return nil, fmt.Errorf("frame size %d exceeds Apple RDMA single-WR limit %d (1 MiB)", cfg.FrameSize, maxRDMAFrameBytes)
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}

	var rank uint32
	switch cfg.Role {
	case "server":
		rank = 0
	case "client":
		rank = 1
	default:
		return nil, fmt.Errorf("invalid -role %q (want server or client)", cfg.Role)
	}

	// 1. Allocate page-aligned Metal zero-copy slabs for send (local) and recv (remote).
	sendSlab, err := NewMetalSlab(gpu.Device, cfg.Elems)
	if err != nil {
		return nil, fmt.Errorf("allocate send MetalSlab: %w", err)
	}
	defer func() { _ = sendSlab.Close() }()

	recvSlab, err := NewMetalSlab(gpu.Device, cfg.Elems)
	if err != nil {
		return nil, fmt.Errorf("allocate recv MetalSlab: %w", err)
	}
	defer func() { _ = recvSlab.Close() }()

	// 2. Populate local tensor on the GPU directly in sendSlab.
	if err := gpu.FillTensor(sendSlab, rank); err != nil {
		return nil, fmt.Errorf("GPU fill_tensor: %w", err)
	}

	// 3. Open an active RDMA device with a safe route GID.
	dl, err := rdma.OpenDeviceList()
	if err != nil {
		return nil, fmt.Errorf("ibv_get_device_list: %w", err)
	}
	defer func() { _ = dl.Close() }()

	var selectedDev *rdma.Device
	var selectedProbe DeviceProbe
	for _, dev := range dl.Devices() {
		if cfg.Device != "" && dev.Name != cfg.Device {
			continue
		}
		dp := probeSingleDevice(dev)
		if dp.PortState == rdma.IBV_PORT_ACTIVE && dp.HasSafeRoute {
			d := dev
			selectedDev = &d
			selectedProbe = dp
			break
		}
	}
	if selectedDev == nil {
		return nil, fmt.Errorf("no PORT_ACTIVE RDMA device with a safe route GID found (run -mode=loopback on single-host machines)")
	}

	devCtx, err := selectedDev.Open()
	if err != nil {
		return nil, fmt.Errorf("ibv_open_device(%s): %w", selectedDev.Name, err)
	}
	defer func() { _, _ = rdma.IbvCloseDevice(devCtx) }()

	var portAttr rdma.IbvPortAttr
	if rc, err := rdma.IbvQueryPortAttr(devCtx, 1, &portAttr); err != nil || rc != 0 {
		return nil, fmt.Errorf("ibv_query_port: rc=%d err=%w", rc, err)
	}
	var localGID rdma.IbvGID
	if rc, err := rdma.IbvQueryGidInto(devCtx, 1, selectedProbe.RouteGIDIndex, &localGID); err != nil || rc != 0 {
		return nil, fmt.Errorf("ibv_query_gid[%d]: rc=%d err=%w", selectedProbe.RouteGIDIndex, rc, err)
	}

	pd, err := rdma.IbvAllocPd(devCtx)
	if err != nil {
		return nil, fmt.Errorf("ibv_alloc_pd: %w", err)
	}
	defer func() { _, _ = rdma.IbvDeallocPd(pd) }()

	cq, err := rdma.IbvCreateCq(devCtx, 64, 0, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("ibv_create_cq: %w", err)
	}
	defer func() { _, _ = rdma.IbvDestroyCq(cq) }()

	// Register the exact MTLBuffer backing slabs as RDMA MRs (zero copy).
	mrSpan := beginSpan(cfg.Recorder, "rdma.mr_register", map[string]any{"bytes": sendSlab.AlignedBytes()})
	sendMR, err := rdma.IbvRegMr(pd, sendSlab.Addr(), uintptr(sendSlab.AlignedBytes()), rdma.IBV_ACCESS_LOCAL_WRITE)
	if err != nil {
		mrSpan.end()
		return nil, fmt.Errorf("ibv_reg_mr(send MetalSlab): %w", err)
	}
	defer func() { _, _ = rdma.IbvDeregMr(sendMR) }()

	recvMR, err := rdma.IbvRegMr(pd, recvSlab.Addr(), uintptr(recvSlab.AlignedBytes()), rdma.IBV_ACCESS_LOCAL_WRITE)
	if err != nil {
		mrSpan.end()
		return nil, fmt.Errorf("ibv_reg_mr(recv MetalSlab): %w", err)
	}
	defer func() { _, _ = rdma.IbvDeregMr(recvMR) }()
	mrSpan.end()

	qpInit := rdma.IbvQPInitAttr{
		SendCQ: cq,
		RecvCQ: cq,
		Cap: rdma.IbvQPCap{
			MaxSendWR:  16,
			MaxRecvWR:  16,
			MaxSendSGE: 1,
			MaxRecvSGE: 1,
		},
		QPType:   rdma.IBV_QPT_UC,
		SQSigAll: 1,
	}
	qp, err := rdma.IbvCreateQpAttr(pd, &qpInit)
	if err != nil {
		return nil, fmt.Errorf("ibv_create_qp: %w", err)
	}
	defer func() {
		_, _ = rdma.IbvDestroyQp(qp)
	}()

	// Transition QP: RESET -> INIT.
	initAttr := rdma.IbvQPAttr{
		QPState:       rdma.IBV_QPS_INIT,
		PortNum:       1,
		PKeyIndex:     0,
		QPAccessFlags: rdma.IBV_ACCESS_LOCAL_WRITE,
	}
	initMask := rdma.IBV_QP_STATE | rdma.IBV_QP_PKEY_INDEX | rdma.IBV_QP_PORT | rdma.IBV_QP_ACCESS_FLAGS
	if rc, err := rdma.IbvModifyQpAttr(qp, &initAttr, initMask); err != nil || rc != 0 {
		return nil, fmt.Errorf("modify QP to INIT: rc=%d err=%w", rc, err)
	}

	psn, err := randomPSN()
	if err != nil {
		return nil, err
	}
	localHS := QPHandshake{
		Rank:      rank,
		Elems:     cfg.Elems,
		FrameSize: cfg.FrameSize,
		QPN:       rdma.Ibv_qp_num(qp),
		PSN:       psn,
		LID:       portAttr.LID,
		GIDIndex:  selectedProbe.RouteGIDIndex,
		GID:       localGID,
		ActiveMTU: portAttr.ActiveMTU,
		LinkLayer: portAttr.LinkLayer,
	}

	// 4. TCP OOB handshake to exchange QP metadata.
	conn, err := dialOrAcceptOOB(cfg.Role, cfg.Addr, cfg.Timeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	remoteHS, err := exchangeHandshake(conn, localHS)
	if err != nil {
		return nil, err
	}
	if remoteHS.Elems != cfg.Elems {
		return nil, fmt.Errorf("element count mismatch: local=%d remote=%d", cfg.Elems, remoteHS.Elems)
	}
	frameSize := min(cfg.FrameSize, remoteHS.FrameSize)

	// 5. Transition QP: INIT -> RTR -> RTS using x/rdma policy (MTU capped at 1024 for TB RDMA).
	rtrAttr, rtrMask, err := xrdma.RTRAttr(
		xrdma.LocalQP{
			PortNum:   1,
			GIDIndex:  localHS.GIDIndex,
			ActiveMTU: localHS.ActiveMTU,
			LinkLayer: localHS.LinkLayer,
		},
		xrdma.RemoteQP{
			LID:       remoteHS.LID,
			QPN:       remoteHS.QPN,
			PSN:       remoteHS.PSN,
			GIDIndex:  remoteHS.GIDIndex,
			GID:       remoteHS.GID,
			UseGlobal: !xrdma.IsZeroGID(remoteHS.GID),
			ActiveMTU: remoteHS.ActiveMTU,
		},
		xrdma.RTRPolicy{MaxPathMTU: rdma.IBV_MTU_1024},
	)
	if err != nil {
		return nil, fmt.Errorf("build RTR attr: %w", err)
	}
	if rc, err := rdma.IbvModifyQpAttr(qp, &rtrAttr, rtrMask); err != nil || rc != 0 {
		return nil, fmt.Errorf("modify QP to RTR: rc=%d err=%w", rc, err)
	}

	rtsAttr := rdma.IbvQPAttr{QPState: rdma.IBV_QPS_RTS, SQPSN: localHS.PSN}
	if rc, err := rdma.IbvModifyQpAttr(qp, &rtsAttr, rdma.IBV_QP_STATE|rdma.IBV_QP_SQ_PSN); err != nil || rc != 0 {
		return nil, fmt.Errorf("modify QP to RTS: rc=%d err=%w", rc, err)
	}

	// 6. Zero-copy pipelined RDMA SEND/RECV directly from sendSlab MR into recvSlab MR.
	poster, err := rdma.NewIbvQPPoster(qp)
	if err != nil {
		return nil, err
	}
	poller, err := rdma.NewIbvCQPoller(cq)
	if err != nil {
		return nil, err
	}

	sendLKey := rdma.Ibv_mr_lkey(sendMR)
	recvLKey := rdma.Ibv_mr_lkey(recvMR)
	payloadLen := len(sendSlab.PayloadBytes())

	dp := liveRDMADatapath{poster: poster, poller: poller}
	pipe := newRDMAPipeline(dp, uint64(sendSlab.Addr()), sendLKey, uint64(recvSlab.Addr()), recvLKey, payloadLen, frameSize)

	// Pre-arm initial receives before the pre-transfer barrier so both peers
	// have depth receives posted in hardware before either posts a UC send.
	if err := pipe.armReceives(); err != nil {
		return nil, err
	}

	// Barrier over TCP so both QPs are in RTS with initial receives armed.
	if err := oobBarrier(conn); err != nil {
		return nil, fmt.Errorf("OOB pre-transfer barrier: %w", err)
	}

	exchangeSpan := beginSpan(cfg.Recorder, "rdma.exchange", map[string]any{
		"payload_bytes":  payloadLen,
		"frame_size":     frameSize,
		"pipeline_depth": rdmaPipelineDepth,
		"send_credit":    rdmaSendCredit,
		"rank":           rank,
	})
	exchangeStart := time.Now()
	if err := pipe.run(ctx); err != nil {
		exchangeSpan.end()
		return nil, err
	}
	exchangeDur := time.Since(exchangeStart)
	exchangeSpan.end()
	runtime.KeepAlive(sendSlab)
	runtime.KeepAlive(recvSlab)

	// Final barrier outside the hot chunk loop so neither rank tears down its
	// QP while the peer is still draining its last completion.
	if err := oobBarrier(conn); err != nil {
		return nil, fmt.Errorf("OOB post-transfer barrier: %w", err)
	}

	// 7. Reduce in-place on GPU: sendSlab[i] += recvSlab[i].
	reduceSpan := beginSpan(cfg.Recorder, "gpu.reduce_add", map[string]any{"elems": cfg.Elems})
	reduceStart := time.Now()
	if err := gpu.ReduceAdd(sendSlab, recvSlab); err != nil {
		reduceSpan.end()
		return nil, fmt.Errorf("GPU reduce_add: %w", err)
	}
	reduceDur := time.Since(reduceStart)
	reduceSpan.end()

	// 8. Verify numerical correctness of the 2-rank sum.
	sum, err := VerifyTensor(sendSlab.Float32s(), func(i int) float32 {
		return ExpectedRankValue(0, i) + ExpectedRankValue(1, i)
	})
	if err != nil {
		return nil, fmt.Errorf("allreduce verification failed: %w", err)
	}

	return &TwoNodeResult{
		Rank:         rank,
		DeviceName:   selectedDev.Name,
		LocalQPN:     localHS.QPN,
		RemoteQPN:    remoteHS.QPN,
		SendLKey:     sendLKey,
		RecvLKey:     recvLKey,
		PayloadBytes: payloadLen,
		ExchangeTime: exchangeDur,
		ReduceTime:   reduceDur,
		TensorSum:    sum,
		HardwareRDMA: true,
	}, nil
}

type rdmaDatapath interface {
	PostRecv(wr *rdma.IbvRecvWR, bad **rdma.IbvRecvWR) int
	PostSend(wr *rdma.IbvSendWR, bad **rdma.IbvSendWR) int
	Poll(numEntries int, wc *rdma.IbvWC) int
}

type liveRDMADatapath struct {
	poster rdma.IbvQPPoster
	poller rdma.IbvCQPoller
}

func (d liveRDMADatapath) PostRecv(wr *rdma.IbvRecvWR, bad **rdma.IbvRecvWR) int {
	return d.poster.PostRecv(wr, bad)
}

func (d liveRDMADatapath) PostSend(wr *rdma.IbvSendWR, bad **rdma.IbvSendWR) int {
	return d.poster.PostSend(wr, bad)
}

func (d liveRDMADatapath) Poll(numEntries int, wc *rdma.IbvWC) int {
	return d.poller.Poll(numEntries, wc)
}

// rdmaPipeline drives a causal depth=4, sendCredit=2 UC SEND/RECV exchange
// directly over the registered send and receive MetalSlab MRs with zero
// per-chunk TCP barriers.
type rdmaPipeline struct {
	dp         rdmaDatapath
	sendAddr   uint64
	sendLKey   uint32
	recvAddr   uint64
	recvLKey   uint32
	payloadLen int
	frameSize  int
	numChunks  int

	recvArmed  int
	recvDone   int
	sendPosted int
	sendDone   int

	recvSGEs [rdmaPipelineDepth]rdma.IbvSGE
	recvWRs  [rdmaPipelineDepth]rdma.IbvRecvWR
	sendSGEs [rdmaPipelineDepth]rdma.IbvSGE
	sendWRs  [rdmaPipelineDepth]rdma.IbvSendWR
	wcs      [2 * rdmaPipelineDepth]rdma.IbvWC
}

func newRDMAPipeline(dp rdmaDatapath, sendAddr uint64, sendLKey uint32, recvAddr uint64, recvLKey uint32, payloadLen, frameSize int) *rdmaPipeline {
	numChunks := 0
	if payloadLen > 0 {
		numChunks = (payloadLen + frameSize - 1) / frameSize
	}
	return &rdmaPipeline{
		dp:         dp,
		sendAddr:   sendAddr,
		sendLKey:   sendLKey,
		recvAddr:   recvAddr,
		recvLKey:   recvLKey,
		payloadLen: payloadLen,
		frameSize:  frameSize,
		numChunks:  numChunks,
	}
}

func encodeWRID(kind uint64, chunk int) uint64 {
	return (kind << 56) | uint64(chunk)
}

func (p *rdmaPipeline) chunkOffsetAndLen(chunk int) (int, int) {
	off := chunk * p.frameSize
	return off, min(p.frameSize, p.payloadLen-off)
}

func (p *rdmaPipeline) armReceives() error {
	for p.recvArmed < p.numChunks && p.recvArmed < p.recvDone+rdmaPipelineDepth {
		c := p.recvArmed
		slot := c % rdmaPipelineDepth
		off, n := p.chunkOffsetAndLen(c)
		p.recvSGEs[slot] = rdma.IbvSGE{
			Addr:   p.recvAddr + uint64(off),
			Length: uint32(n),
			LKey:   p.recvLKey,
		}
		p.recvWRs[slot] = rdma.IbvRecvWR{
			WRID:   encodeWRID(wrKindRecv, c),
			SGList: &p.recvSGEs[slot],
			NumSGE: 1,
		}
		var bad *rdma.IbvRecvWR
		if rc := p.dp.PostRecv(&p.recvWRs[slot], &bad); rc != 0 {
			return fmt.Errorf("ibv_post_recv(chunk=%d off=%d len=%d): %s", c, off, n, rdma.ErrnoText(int(int32(rc))))
		}
		p.recvArmed++
	}
	return nil
}

func (p *rdmaPipeline) postSends() error {
	for p.sendPosted < p.numChunks &&
		p.sendPosted < p.sendDone+rdmaPipelineDepth &&
		p.sendPosted < p.recvDone+rdmaSendCredit {
		c := p.sendPosted
		slot := c % rdmaPipelineDepth
		off, n := p.chunkOffsetAndLen(c)
		p.sendSGEs[slot] = rdma.IbvSGE{
			Addr:   p.sendAddr + uint64(off),
			Length: uint32(n),
			LKey:   p.sendLKey,
		}
		p.sendWRs[slot] = rdma.IbvSendWR{
			WRID:      encodeWRID(wrKindSend, c),
			SGList:    &p.sendSGEs[slot],
			NumSGE:    1,
			Opcode:    rdma.IBV_WR_SEND,
			SendFlags: rdma.IBV_SEND_SIGNALED,
		}
		var bad *rdma.IbvSendWR
		if rc := p.dp.PostSend(&p.sendWRs[slot], &bad); rc != 0 {
			return fmt.Errorf("ibv_post_send(chunk=%d off=%d len=%d): %s", c, off, n, rdma.ErrnoText(int(int32(rc))))
		}
		p.sendPosted++
	}
	return nil
}

func (p *rdmaPipeline) run(ctx context.Context) error {
	for p.recvDone < p.numChunks || p.sendDone < p.numChunks {
		// Always arm receives before posting sends so the causal credit chain
		// guarantees a slot is re-armed before the peer can target it again.
		if err := p.armReceives(); err != nil {
			return err
		}
		if err := p.postSends(); err != nil {
			return err
		}
		n := p.dp.Poll(len(p.wcs), &p.wcs[0])
		if n < 0 {
			return fmt.Errorf("ibv_poll_cq: %s", rdma.ErrnoText(int(int32(n))))
		}
		if n == 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
				runtime.Gosched()
			}
			continue
		}
		for _, wc := range p.wcs[:n] {
			if wc.Status != rdma.IBV_WC_SUCCESS {
				return fmt.Errorf("completion error: wr_id=%#x status=%d (%s) vendor_err=%#x",
					wc.WRID, wc.Status, rdma.ClassifyCompletionStatus(wc.Status), wc.VendorErr)
			}
			kind := wc.WRID >> 56
			switch kind {
			case wrKindSend:
				wantID := encodeWRID(wrKindSend, p.sendDone)
				if wc.WRID != wantID {
					return fmt.Errorf("out-of-order send completion: got wr_id=%#x, want %#x", wc.WRID, wantID)
				}
				p.sendDone++
			case wrKindRecv:
				wantID := encodeWRID(wrKindRecv, p.recvDone)
				if wc.WRID != wantID {
					return fmt.Errorf("out-of-order recv completion: got wr_id=%#x, want %#x", wc.WRID, wantID)
				}
				_, wantLen := p.chunkOffsetAndLen(p.recvDone)
				if int(wc.ByteLen) != wantLen {
					return fmt.Errorf("recv length mismatch on chunk %d: got %d, want %d", p.recvDone, wc.ByteLen, wantLen)
				}
				p.recvDone++
			default:
				return fmt.Errorf("unexpected completion wr_id=%#x", wc.WRID)
			}
		}
	}
	return nil
}

func dialOrAcceptOOB(role, addr string, timeout time.Duration) (net.Conn, error) {
	if role == "server" {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return nil, fmt.Errorf("OOB listen %s: %w", addr, err)
		}
		defer ln.Close()
		if tl, ok := ln.(*net.TCPListener); ok {
			_ = tl.SetDeadline(time.Now().Add(timeout))
		}
		conn, err := ln.Accept()
		if err != nil {
			return nil, fmt.Errorf("OOB accept %s: %w", addr, err)
		}
		return conn, nil
	}
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, fmt.Errorf("OOB dial %s: %w", addr, err)
	}
	return conn, nil
}

func exchangeHandshake(conn net.Conn, local QPHandshake) (QPHandshake, error) {
	wire, err := encodeHandshake(local)
	if err != nil {
		return QPHandshake{}, err
	}
	writeErr := make(chan error, 1)
	go func() {
		writeErr <- writeFull(conn, wire)
	}()
	remote, readErr := decodeHandshake(conn)
	if err := <-writeErr; err != nil {
		return QPHandshake{}, fmt.Errorf("send handshake: %w", err)
	}
	if readErr != nil {
		return QPHandshake{}, readErr
	}
	return remote, nil
}

func oobBarrier(conn net.Conn) error {
	var tx [1]byte
	var rx [1]byte
	tx[0] = 0x5a
	errCh := make(chan error, 1)
	go func() { errCh <- writeFull(conn, tx[:]) }()
	if err := readFull(conn, rx[:]); err != nil {
		return err
	}
	if err := <-errCh; err != nil {
		return err
	}
	if rx[0] != 0x5a {
		return fmt.Errorf("unexpected barrier byte %#x", rx[0])
	}
	return nil
}
