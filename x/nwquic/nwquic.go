//go:build darwin

package nwquic

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/network"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/security"
)

const (
	// DefaultALPN is the application-layer protocol identifier used when
	// Config.ALPN is empty.
	DefaultALPN = "nwquic"

	defaultMaxBidiStreams       = 100
	defaultInitialMaxData       = 32 << 20 // 32 MiB
	defaultInitialMaxStreamData = 16 << 20 // 16 MiB
	defaultMaxDatagramFrameSize = 65535
	defaultWriteChunkSize       = 256 << 10 // 256 KiB
)

// ErrClosed is returned when operating on a closed listener, connection, or stream.
var ErrClosed = errors.New("nwquic: closed")

// ErrDatagramsDisabled is returned when sending or receiving datagrams on a
// connection whose Config did not enable datagrams.
var ErrDatagramsDisabled = errors.New("nwquic: datagrams disabled")

// Config configures a headless PSK-authenticated QUIC listener or client.
//
// Both PSK and Identity must be non-empty. The zero value is not usable.
type Config struct {
	// ALPN is the TLS application-layer protocol negotiation string.
	// If empty, DefaultALPN is used.
	ALPN string

	// PSK is the pre-shared key bytes shared between client and server.
	PSK []byte

	// Identity is the pre-shared key identity bytes.
	Identity []byte

	// MaxBidiStreams sets the initial maximum number of concurrent
	// bidirectional QUIC streams. Zero defaults to 100.
	MaxBidiStreams uint64

	// EnableDatagrams enables RFC 9221 QUIC datagram frames.
	EnableDatagrams bool
}

func (c Config) validate() error {
	if len(c.PSK) == 0 {
		return errors.New("nwquic: empty PSK")
	}
	if len(c.Identity) == 0 {
		return errors.New("nwquic: empty PSK identity")
	}
	return nil
}

func (c Config) alpn() string {
	if c.ALPN != "" {
		return c.ALPN
	}
	return DefaultALPN
}

func (c Config) maxBidiStreams() uint64 {
	if c.MaxBidiStreams > 0 {
		return c.MaxBidiStreams
	}
	return defaultMaxBidiStreams
}

// TransferReport holds transport statistics collected from Network.framework's
// NWDataTransferReport.
type TransferReport struct {
	Duration           time.Duration
	SentAppBytes       uint64
	ReceivedAppBytes   uint64
	SentWireBytes      uint64
	ReceivedWireBytes  uint64
	RetransmittedBytes uint64
	MinRTT             time.Duration
	SmoothedRTT        time.Duration
	RTTVariance        time.Duration
	PathCount          uint32
}

// Listener accepts incoming multiplexed QUIC connections.
type Listener struct {
	cfg         Config
	queue       dispatch.Queue
	listener    network.NWListener
	addr        *net.UDPAddr
	verifyBlock objc.Block

	acceptCh  chan *Conn
	closed    chan struct{}
	closeOnce sync.Once
}

// Listen starts a QUIC listener bound to addr (for example, "127.0.0.1:0").
func Listen(addr string, cfg Config) (*Listener, error) {
	return ListenContext(context.Background(), addr, cfg)
}

// ListenContext starts a QUIC listener bound to addr, respecting ctx for startup.
func ListenContext(ctx context.Context, addr string, cfg Config) (*Listener, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("nwquic: resolve listen addr %q: %w", addr, err)
	}

	queue := dispatch.QueueCreate("com.github.tmc.apple.x.nwquic.listener")
	params, verifyBlk, err := newQUICParameters(cfg, udpAddr, queue, true)
	if err != nil {
		return nil, err
	}
	defer params.Release()

	nwListener := network.NWListenerCreate(params)
	if nwListener.ID == 0 {
		if verifyBlk != 0 {
			verifyBlk.Release()
		}
		return nil, errors.New("nwquic: nw_listener_create returned nil")
	}

	l := &Listener{
		cfg:         cfg,
		queue:       queue,
		listener:    nwListener,
		addr:        copyUDPAddr(udpAddr),
		verifyBlock: verifyBlk,
		acceptCh:    make(chan *Conn, 64),
		closed:      make(chan struct{}),
	}

	ready := make(chan error, 1)
	network.NWListenerSetQueue(nwListener, l.queue)
	network.NWListenerSetStateChangedHandler(nwListener, func(state network.NWListenerState, nwErr network.NWError) {
		switch state {
		case network.NWListenerStateReady:
			select {
			case ready <- nil:
			default:
			}
		case network.NWListenerStateFailed, network.NWListenerStateCancelled:
			err := fmt.Errorf("nwquic: listener %s", state)
			if !nwErr.IsZero() {
				err = fmt.Errorf("%s: %w", err, nwErr)
			}
			select {
			case ready <- err:
			default:
			}
		}
	})
	network.NWListenerSetNewConnectionGroupHandler(nwListener, func(group network.NWConnectionGroup) {
		if group.ID == 0 {
			return
		}
		select {
		case <-l.closed:
			network.NWConnectionGroupCancel(group)
			return
		default:
		}
		group.Retain()
		conn := newConn(group, cfg, dispatch.QueueCreate("com.github.tmc.apple.x.nwquic.server"), 0)
		go func() {
			waitCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if err := conn.waitReady(waitCtx); err != nil {
				_ = conn.Close()
				return
			}
			select {
			case l.acceptCh <- conn:
			case <-l.closed:
				_ = conn.Close()
			}
		}()
	})
	network.NWListenerStart(nwListener)

	select {
	case err := <-ready:
		if err != nil {
			_ = l.Close()
			return nil, err
		}
	case <-ctx.Done():
		_ = l.Close()
		return nil, ctx.Err()
	case <-time.After(10 * time.Second):
		_ = l.Close()
		return nil, errors.New("nwquic: timed out waiting for listener readiness")
	}

	if port := network.NWListenerGetPort(nwListener); port != 0 {
		l.addr.Port = int(port)
	}
	if l.addr.Port == 0 {
		_ = l.Close()
		return nil, errors.New("nwquic: listener bound port 0")
	}
	return l, nil
}

// Addr returns the listener's local UDP address, including the assigned port
// when bound with port 0.
func (l *Listener) Addr() net.Addr {
	return copyUDPAddr(l.addr)
}

// Accept waits for and returns the next incoming QUIC connection.
func (l *Listener) Accept(ctx context.Context) (*Conn, error) {
	select {
	case conn := <-l.acceptCh:
		return conn, nil
	case <-l.closed:
		return nil, ErrClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Close stops the listener and rejects future Accept calls.
func (l *Listener) Close() error {
	l.closeOnce.Do(func() {
		close(l.closed)
		network.NWListenerCancel(l.listener)
		l.listener.Release()
		if l.verifyBlock != 0 {
			l.verifyBlock.Release()
			l.verifyBlock = 0
		}
		for {
			select {
			case conn := <-l.acceptCh:
				_ = conn.Close()
			default:
				return
			}
		}
	})
	return nil
}

// Conn represents a multiplexed QUIC connection backed by an
// [network.NWConnectionGroup].
type Conn struct {
	cfg         Config
	queue       dispatch.Queue
	group       network.NWConnectionGroup
	verifyBlock objc.Block

	ready     chan error
	readyOnce sync.Once

	incomingStreams chan *Stream
	closed          chan struct{}
	closeOnce       sync.Once

	mu      sync.Mutex
	streams []*Stream

	dgMu     sync.Mutex
	dgConn   *datagramFlow
	dgExtra  []*datagramFlow
	dgRecvCh chan []byte
}

// Dial establishes a multiplexed QUIC connection to addr using cfg.
func Dial(ctx context.Context, addr string, cfg Config) (*Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("nwquic: split dial addr %q: %w", addr, err)
	}
	if host == "" {
		host = "127.0.0.1"
	}

	queue := dispatch.QueueCreate("com.github.tmc.apple.x.nwquic.client")
	params, verifyBlk, err := newQUICParameters(cfg, nil, queue, false)
	if err != nil {
		return nil, err
	}
	defer params.Release()

	endpoint := network.NWEndpointCreateHost(host, port)
	if endpoint.ID == 0 {
		if verifyBlk != 0 {
			verifyBlk.Release()
		}
		return nil, fmt.Errorf("nwquic: nw_endpoint_create_host(%q, %q) returned nil", host, port)
	}
	defer endpoint.Release()

	descriptor := network.NWGroupDescriptorCreateMultiplex(endpoint)
	if descriptor.ID == 0 {
		if verifyBlk != 0 {
			verifyBlk.Release()
		}
		return nil, errors.New("nwquic: nw_group_descriptor_create_multiplex returned nil")
	}
	defer descriptor.Release()

	group := network.NWConnectionGroupCreate(descriptor, params)
	if group.ID == 0 {
		if verifyBlk != 0 {
			verifyBlk.Release()
		}
		return nil, errors.New("nwquic: nw_connection_group_create returned nil")
	}

	c := newConn(group, cfg, queue, verifyBlk)
	if err := c.waitReady(ctx); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

func newConn(group network.NWConnectionGroup, cfg Config, queue dispatch.Queue, verifyBlk objc.Block) *Conn {
	c := &Conn{
		cfg:             cfg,
		queue:           queue,
		group:           group,
		verifyBlock:     verifyBlk,
		ready:           make(chan error, 1),
		incomingStreams: make(chan *Stream, 256),
		closed:          make(chan struct{}),
		dgRecvCh:        make(chan []byte, 256),
	}

	network.NWConnectionGroupSetQueue(group, c.queue)
	network.NWConnectionGroupSetStateChangedHandler(group, func(state network.NWConnectionGroupState, nwErr network.NWError) {
		switch state {
		case network.NWConnectionGroupStateReady:
			c.markReady(nil)
		case network.NWConnectionGroupStateWaiting:
			if !nwErr.IsZero() && network.NWErrorGetErrorDomain(nwErr) == network.NWErrorDomainTLS {
				c.markReady(fmt.Errorf("nwquic: handshake failed: %w", nwErr))
			}
		case network.NWConnectionGroupStateFailed, network.NWConnectionGroupStateCancelled:
			err := fmt.Errorf("nwquic: connection group %s", state)
			if !nwErr.IsZero() {
				err = fmt.Errorf("%s: %w", err, nwErr)
			}
			c.markReady(err)
		}
	})
	network.NWConnectionGroupSetNewConnectionHandler(group, func(nwConn network.NWConnection) {
		if nwConn.ID == 0 {
			return
		}
		select {
		case <-c.closed:
			network.NWConnectionCancel(nwConn)
			return
		default:
		}
		nwConn.Retain()
		c.handleIncomingConnection(nwConn)
	})
	network.NWConnectionGroupStart(group)
	return c
}

func (c *Conn) markReady(err error) {
	c.readyOnce.Do(func() {
		c.ready <- err
		close(c.ready)
	})
}

func (c *Conn) waitReady(ctx context.Context) error {
	select {
	case err := <-c.ready:
		return err
	case <-c.closed:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Conn) handleIncomingConnection(nwConn network.NWConnection) {
	readyCh := make(chan error, 1)
	var readyOnce sync.Once
	signalReady := func(err error) {
		readyOnce.Do(func() {
			readyCh <- err
			close(readyCh)
		})
	}

	network.NWConnectionSetQueue(nwConn, c.queue)
	network.NWConnectionSetStateChangedHandler(nwConn, func(state network.NWConnectionState, nwErr network.NWError) {
		switch state {
		case network.NWConnectionStateReady:
			signalReady(nil)
		case network.NWConnectionStateFailed, network.NWConnectionStateCancelled:
			err := fmt.Errorf("nwquic: incoming stream %s", state)
			if !nwErr.IsZero() {
				err = fmt.Errorf("%s: %w", err, nwErr)
			}
			signalReady(err)
		}
	})
	network.NWConnectionStart(nwConn)

	go func() {
		select {
		case err := <-readyCh:
			if err != nil {
				network.NWConnectionCancel(nwConn)
				nwConn.Release()
				return
			}
		case <-c.closed:
			network.NWConnectionCancel(nwConn)
			nwConn.Release()
			return
		}

		streamType, streamID := inspectQUICStream(nwConn)
		if streamType == network.NWQuicStreamTypeDatagram {
			c.adoptDatagramFlow(nwConn)
			return
		}

		s := newStream(c, nwConn, streamID)
		c.trackStream(s)
		select {
		case c.incomingStreams <- s:
		case <-c.closed:
			_ = s.Close()
		}
	}()
}

// OpenStream opens a new bidirectional QUIC stream on the connection.
func (c *Conn) OpenStream(ctx context.Context) (*Stream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case <-c.closed:
		return nil, ErrClosed
	default:
	}

	nwConn := network.NWConnectionGroupExtractConnection(c.group, network.NWEndpoint{}, network.NWProtocolOptions{})
	if nwConn.ID == 0 {
		return nil, errors.New("nwquic: nw_connection_group_extract_connection returned nil")
	}

	readyCh := make(chan error, 1)
	var readyOnce sync.Once
	signalReady := func(err error) {
		readyOnce.Do(func() {
			readyCh <- err
			close(readyCh)
		})
	}

	network.NWConnectionSetQueue(nwConn, c.queue)
	network.NWConnectionSetStateChangedHandler(nwConn, func(state network.NWConnectionState, nwErr network.NWError) {
		switch state {
		case network.NWConnectionStateReady:
			signalReady(nil)
		case network.NWConnectionStateFailed, network.NWConnectionStateCancelled:
			err := fmt.Errorf("nwquic: stream %s", state)
			if !nwErr.IsZero() {
				err = fmt.Errorf("%s: %w", err, nwErr)
			}
			signalReady(err)
		}
	})
	network.NWConnectionStart(nwConn)

	select {
	case err := <-readyCh:
		if err != nil {
			network.NWConnectionCancel(nwConn)
			nwConn.Release()
			return nil, err
		}
	case <-c.closed:
		network.NWConnectionCancel(nwConn)
		nwConn.Release()
		return nil, ErrClosed
	case <-ctx.Done():
		network.NWConnectionCancel(nwConn)
		nwConn.Release()
		return nil, ctx.Err()
	}

	_, streamID := inspectQUICStream(nwConn)
	s := newStream(c, nwConn, streamID)
	c.trackStream(s)
	return s, nil
}

// AcceptStream waits for and returns the next peer-initiated QUIC stream.
func (c *Conn) AcceptStream(ctx context.Context) (*Stream, error) {
	select {
	case s := <-c.incomingStreams:
		return s, nil
	case <-c.closed:
		return nil, ErrClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// SendDatagram sends an unreliable QUIC DATAGRAM frame on the connection.
func (c *Conn) SendDatagram(ctx context.Context, data []byte) error {
	if !c.cfg.EnableDatagrams {
		return ErrDatagramsDisabled
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	flow, err := c.ensureDatagramFlow(ctx)
	if err != nil {
		return err
	}
	return flow.send(ctx, data)
}

// ReceiveDatagram waits for the next inbound QUIC DATAGRAM frame.
func (c *Conn) ReceiveDatagram(ctx context.Context) ([]byte, error) {
	if !c.cfg.EnableDatagrams {
		return nil, ErrDatagramsDisabled
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case msg := <-c.dgRecvCh:
		return msg, nil
	case <-c.closed:
		return nil, ErrClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// TransferReport collects and aggregates NWDataTransferReport metrics across
// the connection's streams.
func (c *Conn) TransferReport(ctx context.Context) (TransferReport, error) {
	if err := ctx.Err(); err != nil {
		return TransferReport{}, err
	}
	c.mu.Lock()
	streams := make([]*Stream, len(c.streams))
	copy(streams, c.streams)
	c.mu.Unlock()

	var agg TransferReport
	for _, s := range streams {
		r, err := s.TransferReport(ctx)
		if err != nil {
			continue
		}
		mergeReport(&agg, r)
	}
	return agg, nil
}

// Close closes the connection group and all associated streams and datagram flows.
func (c *Conn) Close() error {
	c.closeOnce.Do(func() {
		close(c.closed)

		c.dgMu.Lock()
		dg := c.dgConn
		c.dgConn = nil
		extra := c.dgExtra
		c.dgExtra = nil
		c.dgMu.Unlock()
		if dg != nil {
			dg.close()
		}
		for _, f := range extra {
			f.close()
		}

		c.mu.Lock()
		streams := c.streams
		c.streams = nil
		c.mu.Unlock()
		for _, s := range streams {
			_ = s.Close()
		}

		network.NWConnectionGroupCancel(c.group)
		c.group.Release()
		if c.verifyBlock != 0 {
			c.verifyBlock.Release()
			c.verifyBlock = 0
		}
	})
	return nil
}

func (c *Conn) trackStream(s *Stream) {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-c.closed:
		return
	default:
	}
	c.streams = append(c.streams, s)
}

type datagramFlow struct {
	conn      network.NWConnection
	queue     dispatch.Queue
	ctx       network.NWContentContext
	ready     chan error
	readyOnce sync.Once
	closed    chan struct{}
	closeOnce sync.Once
	recvCh    chan []byte
}

func (c *Conn) adoptDatagramFlow(nwConn network.NWConnection) {
	flow := &datagramFlow{
		conn:   nwConn,
		queue:  c.queue,
		ctx:    network.NWContentContextCreate("nwquic.datagram"),
		ready:  make(chan error, 1),
		closed: make(chan struct{}),
		recvCh: c.dgRecvCh,
	}
	flow.markReady(nil)

	c.dgMu.Lock()
	select {
	case <-c.closed:
		c.dgMu.Unlock()
		flow.close()
		return
	default:
	}
	if c.dgConn == nil {
		c.dgConn = flow
	} else {
		c.dgExtra = append(c.dgExtra, flow)
	}
	c.dgMu.Unlock()
	flow.startReceiveLoop()
}

func (c *Conn) ensureDatagramFlow(ctx context.Context) (*datagramFlow, error) {
	select {
	case <-c.closed:
		return nil, ErrClosed
	default:
	}

	c.dgMu.Lock()
	if c.dgConn != nil {
		flow := c.dgConn
		c.dgMu.Unlock()
		if err := flow.waitReady(ctx, c.closed); err != nil {
			return nil, err
		}
		return flow, nil
	}

	params := network.NWConnectionGroupCopyParameters(c.group)
	if params.ID == 0 {
		c.dgMu.Unlock()
		return nil, errors.New("nwquic: nw_connection_group_copy_parameters returned nil")
	}
	stack := network.NWParametersCopyDefaultProtocolStack(params)
	params.Release()
	if stack.ID == 0 {
		c.dgMu.Unlock()
		return nil, errors.New("nwquic: nw_parameters_copy_default_protocol_stack returned nil")
	}
	opts := network.NWProtocolStackCopyTransportProtocol(stack)
	stack.Release()
	if opts.ID == 0 {
		c.dgMu.Unlock()
		return nil, errors.New("nwquic: nw_protocol_stack_copy_transport_protocol returned nil")
	}
	network.NWQuicSetStreamIsDatagram(opts, true)
	nwConn := network.NWConnectionGroupExtractConnection(c.group, network.NWEndpoint{}, opts)
	opts.Release()
	if nwConn.ID == 0 {
		c.dgMu.Unlock()
		return nil, errors.New("nwquic: extract datagram flow returned nil")
	}

	flow := &datagramFlow{
		conn:   nwConn,
		queue:  c.queue,
		ctx:    network.NWContentContextCreate("nwquic.datagram"),
		ready:  make(chan error, 1),
		closed: make(chan struct{}),
		recvCh: c.dgRecvCh,
	}
	c.dgConn = flow
	c.dgMu.Unlock()

	network.NWConnectionSetQueue(nwConn, c.queue)
	network.NWConnectionSetStateChangedHandler(nwConn, func(state network.NWConnectionState, nwErr network.NWError) {
		switch state {
		case network.NWConnectionStateReady:
			flow.markReady(nil)
		case network.NWConnectionStateFailed, network.NWConnectionStateCancelled:
			err := fmt.Errorf("nwquic: datagram flow %s", state)
			if !nwErr.IsZero() {
				err = fmt.Errorf("%s: %w", err, nwErr)
			}
			flow.markReady(err)
		}
	})
	network.NWConnectionStart(nwConn)
	flow.startReceiveLoop()

	if err := flow.waitReady(ctx, c.closed); err != nil {
		return nil, err
	}
	return flow, nil
}

func (f *datagramFlow) markReady(err error) {
	f.readyOnce.Do(func() {
		f.ready <- err
		close(f.ready)
	})
}

func (f *datagramFlow) waitReady(ctx context.Context, connClosed <-chan struct{}) error {
	select {
	case err := <-f.ready:
		return err
	case <-f.closed:
		return ErrClosed
	case <-connClosed:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (f *datagramFlow) startReceiveLoop() {
	var recv func()
	recv = func() {
		select {
		case <-f.closed:
			return
		default:
		}
		network.NWConnectionReceiveMessage(f.conn, func(content objectivec.Object, _ network.NWContentContext, _ bool, nwErr network.NWError) {
			if !nwErr.IsZero() {
				return
			}
			if content.ID != 0 {
				data := dispatch.DataFromHandle(uintptr(content.ID)).Bytes()
				select {
				case f.recvCh <- data:
				case <-f.closed:
					return
				default:
				}
			}
			recv()
		})
	}
	recv()
}

func (f *datagramFlow) send(ctx context.Context, p []byte) error {
	data := dispatch.DataCreate(p)
	done := make(chan error, 1)
	network.NWConnectionSend(f.conn, data, f.ctx, true, func(nwErr network.NWError) {
		data.Release()
		if nwErr.IsZero() {
			done <- nil
			return
		}
		done <- nwErr
	})
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("nwquic: send datagram: %w", err)
		}
		return nil
	case <-f.closed:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (f *datagramFlow) close() {
	f.closeOnce.Do(func() {
		close(f.closed)
		network.NWConnectionCancel(f.conn)
		f.conn.Release()
		if f.ctx.ID != 0 {
			f.ctx.Release()
		}
	})
}

// Stream is a bidirectional QUIC stream multiplexed over a [Conn].
type Stream struct {
	parent   *Conn
	conn     network.NWConnection
	queue    dispatch.Queue
	streamID uint64

	sendCtx  network.NWContentContext
	finalCtx network.NWContentContext

	readMu  sync.Mutex
	readBuf []byte
	readEOF bool

	writeMu     sync.Mutex
	writeClosed bool

	reportMu sync.Mutex
	report   network.NWDataTransferReport
	accum    TransferReport

	closed    chan struct{}
	closeOnce sync.Once
	isClosed  atomic.Bool
}

func newStream(parent *Conn, nwConn network.NWConnection, streamID uint64) *Stream {
	finalCtx := network.NWContentContextCreate("nwquic.stream.final")
	network.NWContentContextSetIsFinal(finalCtx, true)

	report := network.NWConnectionCreateNewDataTransferReport(nwConn)

	return &Stream{
		parent:   parent,
		conn:     nwConn,
		queue:    parent.queue,
		streamID: streamID,
		sendCtx:  network.NWContentContextCreate("nwquic.stream"),
		finalCtx: finalCtx,
		report:   report,
		closed:   make(chan struct{}),
	}
}

// StreamID returns the QUIC stream identifier reported by NWQuicGetStreamID.
func (s *Stream) StreamID() uint64 {
	return s.streamID
}

// Read reads data from the QUIC stream, implementing [io.Reader].
func (s *Stream) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.readMu.Lock()
	defer s.readMu.Unlock()

	if len(s.readBuf) > 0 {
		n := copy(p, s.readBuf)
		s.readBuf = s.readBuf[n:]
		return n, nil
	}
	if s.readEOF {
		return 0, io.EOF
	}
	if s.isClosed.Load() {
		return 0, ErrClosed
	}

	type recvResult struct {
		data       []byte
		isComplete bool
		err        error
	}
	resCh := make(chan recvResult, 1)
	maxLen := uint32(len(p))
	if maxLen > 1<<20 {
		maxLen = 1 << 20
	}
	network.NWConnectionReceive(s.conn, 1, maxLen, func(content objectivec.Object, _ network.NWContentContext, isComplete bool, nwErr network.NWError) {
		var r recvResult
		r.isComplete = isComplete
		if content.ID != 0 {
			r.data = dispatch.DataFromHandle(uintptr(content.ID)).Bytes()
		}
		if !nwErr.IsZero() {
			r.err = nwErr
		}
		resCh <- r
	})

	select {
	case res := <-resCh:
		if res.isComplete {
			s.readEOF = true
		}
		if len(res.data) > 0 {
			n := copy(p, res.data)
			if n < len(res.data) {
				s.readBuf = append(s.readBuf[:0], res.data[n:]...)
			}
			return n, nil
		}
		if res.isComplete {
			return 0, io.EOF
		}
		if res.err != nil {
			if s.isClosed.Load() {
				return 0, ErrClosed
			}
			return 0, fmt.Errorf("nwquic: stream %d read: %w", s.streamID, res.err)
		}
		return 0, io.EOF
	case <-s.closed:
		return 0, ErrClosed
	}
}

// Write writes data to the QUIC stream, implementing [io.Writer].
func (s *Stream) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if s.writeClosed || s.isClosed.Load() {
		return 0, ErrClosed
	}

	written := 0
	for written < len(p) {
		end := written + defaultWriteChunkSize
		if end > len(p) {
			end = len(p)
		}
		chunk := p[written:end]
		if err := s.sendChunk(chunk, s.sendCtx); err != nil {
			return written, err
		}
		written = end
	}
	return written, nil
}

func (s *Stream) sendChunk(chunk []byte, contentCtx network.NWContentContext) error {
	var data dispatch.Data
	if len(chunk) > 0 {
		data = dispatch.DataCreate(chunk)
	}
	done := make(chan error, 1)
	network.NWConnectionSend(s.conn, data, contentCtx, true, func(nwErr network.NWError) {
		if data.Handle() != 0 {
			data.Release()
		}
		if nwErr.IsZero() {
			done <- nil
			return
		}
		done <- nwErr
	})
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("nwquic: stream %d write: %w", s.streamID, err)
		}
		return nil
	case <-s.closed:
		return ErrClosed
	}
}

// CloseWrite sends a QUIC stream FIN so the peer observes io.EOF on Read while
// allowing this side to continue reading until the peer also finishes.
func (s *Stream) CloseWrite() error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if s.writeClosed || s.isClosed.Load() {
		return nil
	}
	s.writeClosed = true
	return s.sendChunk(nil, s.finalCtx)
}

// TransferReport collects transport statistics for this stream via
// [network.NWDataTransferReportCollect].
func (s *Stream) TransferReport(ctx context.Context) (TransferReport, error) {
	if err := ctx.Err(); err != nil {
		return TransferReport{}, err
	}
	s.reportMu.Lock()
	defer s.reportMu.Unlock()

	if s.report.ID == 0 {
		return s.accum, nil
	}

	rep := s.report
	s.report = network.NWDataTransferReport{}
	if !s.isClosed.Load() {
		s.report = network.NWConnectionCreateNewDataTransferReport(s.conn)
	}

	gotCh := make(chan TransferReport, 1)
	network.NWDataTransferReportCollect(rep, s.queue, func(collected network.NWDataTransferReport) {
		gotCh <- extractTransferReport(collected)
	})

	select {
	case r := <-gotCh:
		rep.Release()
		mergeReport(&s.accum, r)
		return s.accum, nil
	case <-ctx.Done():
		return s.accum, ctx.Err()
	}
}

// Close cancels the stream and releases its underlying Network.framework resources.
func (s *Stream) Close() error {
	s.closeOnce.Do(func() {
		s.isClosed.Store(true)
		close(s.closed)

		s.reportMu.Lock()
		rep := s.report
		s.report = network.NWDataTransferReport{}
		s.reportMu.Unlock()
		if rep.ID != 0 {
			rep.Release()
		}

		network.NWConnectionCancel(s.conn)
		s.conn.Release()
		if s.sendCtx.ID != 0 {
			s.sendCtx.Release()
		}
		if s.finalCtx.ID != 0 {
			s.finalCtx.Release()
		}
	})
	return nil
}

func newQUICParameters(cfg Config, localAddr *net.UDPAddr, verifyQueue dispatch.Queue, isServer bool) (params network.NWParameters, verifyBlk objc.Block, err error) {
	defer func() {
		if r := recover(); r != nil {
			if verifyBlk != 0 {
				verifyBlk.Release()
				verifyBlk = 0
			}
			err = fmt.Errorf("nwquic: configure parameters: %v", r)
		}
	}()

	secIdent, err := newInMemoryPSKIdentity(cfg.PSK, cfg.Identity)
	if err != nil {
		return network.NWParameters{}, 0, err
	}
	defer secIdent.Release()

	verifyBlk, err = newPSKVerifyBlock(cfg.PSK, cfg.Identity)
	if err != nil {
		return network.NWParameters{}, 0, err
	}

	alpn := cfg.alpn()
	maxBidi := cfg.maxBidiStreams()

	params = network.NWParametersCreateQuic(func(options network.NWProtocolOptions) {
		network.NWQuicSetInitialMaxStreamsBidirectional(options, maxBidi)
		network.NWQuicSetInitialMaxStreamsUnidirectional(options, maxBidi)
		network.NWQuicSetInitialMaxData(options, defaultInitialMaxData)
		network.NWQuicSetInitialMaxStreamDataBidirectionalLocal(options, defaultInitialMaxStreamData)
		network.NWQuicSetInitialMaxStreamDataBidirectionalRemote(options, defaultInitialMaxStreamData)
		if cfg.EnableDatagrams {
			network.NWQuicSetMaxDatagramFrameSize(options, defaultMaxDatagramFrameSize)
		}

		secOpts := network.NWQuicCopySecProtocolOptions(options)
		if secOpts.ID != 0 {
			defer secOpts.Release()
			security.Sec_protocol_options_add_tls_application_protocol(secOpts, alpn)
			security.Sec_protocol_options_set_local_identity(secOpts, secIdent)
			if isServer {
				security.Sec_protocol_options_set_peer_authentication_required(secOpts, true)
			}
			attachPSKVerifyBlock(secOpts, verifyBlk, verifyQueue)
		}
	})
	if params.ID == 0 {
		verifyBlk.Release()
		return network.NWParameters{}, 0, errors.New("nwquic: nw_parameters_create_quic returned nil")
	}

	if localAddr != nil {
		network.NWParametersSetReuseLocalAddress(params, true)
		host := "127.0.0.1"
		if localAddr.IP != nil && !localAddr.IP.IsUnspecified() {
			host = localAddr.IP.String()
		} else if localAddr.IP != nil && localAddr.IP.To4() == nil {
			host = "::"
		}
		ep := network.NWEndpointCreateHost(host, strconv.Itoa(localAddr.Port))
		if ep.ID != 0 {
			network.NWParametersSetLocalEndpoint(params, ep)
			ep.Release()
		}
	}
	return params, verifyBlk, nil
}

func inspectQUICStream(nwConn network.NWConnection) (network.NWQuicStreamType, uint64) {
	quicDef := network.NWProtocolCopyQuicDefinition()
	if quicDef.ID == 0 {
		return network.NWQuicStreamTypeUnknown, 0
	}
	defer quicDef.Release()

	meta := network.NWConnectionCopyProtocolMetadata(nwConn, quicDef)
	if meta.ID == 0 {
		return network.NWQuicStreamTypeUnknown, 0
	}
	defer meta.Release()

	streamType := network.NWQuicStreamType(network.NWQuicGetStreamType(meta))
	streamID := network.NWQuicGetStreamID(meta)
	return streamType, streamID
}

func extractTransferReport(rep network.NWDataTransferReport) TransferReport {
	if rep.ID == 0 {
		return TransferReport{}
	}
	out := TransferReport{
		Duration:  time.Duration(network.NWDataTransferReportGetDurationMilliseconds(rep)) * time.Millisecond,
		PathCount: network.NWDataTransferReportGetPathCount(rep),
	}
	paths := out.PathCount
	if paths == 0 {
		// Fall back to NW_ALL_PATHS (0xffffffff) if no per-path breakdown is populated.
		const allPaths = ^uint32(0)
		out.SentAppBytes = network.NWDataTransferReportGetSentApplicationByteCount(rep, allPaths)
		out.ReceivedAppBytes = network.NWDataTransferReportGetReceivedApplicationByteCount(rep, allPaths)
		out.SentWireBytes = network.NWDataTransferReportGetSentTransportByteCount(rep, allPaths)
		out.ReceivedWireBytes = network.NWDataTransferReportGetReceivedTransportByteCount(rep, allPaths)
		out.RetransmittedBytes = network.NWDataTransferReportGetSentTransportRetransmittedByteCount(rep, allPaths)
		out.MinRTT = time.Duration(network.NWDataTransferReportGetTransportMinimumRttMilliseconds(rep, allPaths)) * time.Millisecond
		out.SmoothedRTT = time.Duration(network.NWDataTransferReportGetTransportSmoothedRttMilliseconds(rep, allPaths)) * time.Millisecond
		out.RTTVariance = time.Duration(network.NWDataTransferReportGetTransportRttVariance(rep, allPaths)) * time.Millisecond
		return out
	}
	for i := uint32(0); i < paths; i++ {
		out.SentAppBytes += network.NWDataTransferReportGetSentApplicationByteCount(rep, i)
		out.ReceivedAppBytes += network.NWDataTransferReportGetReceivedApplicationByteCount(rep, i)
		out.SentWireBytes += network.NWDataTransferReportGetSentTransportByteCount(rep, i)
		out.ReceivedWireBytes += network.NWDataTransferReportGetReceivedTransportByteCount(rep, i)
		out.RetransmittedBytes += network.NWDataTransferReportGetSentTransportRetransmittedByteCount(rep, i)

		minRTT := time.Duration(network.NWDataTransferReportGetTransportMinimumRttMilliseconds(rep, i)) * time.Millisecond
		if minRTT > 0 && (out.MinRTT == 0 || minRTT < out.MinRTT) {
			out.MinRTT = minRTT
		}
		smoothed := time.Duration(network.NWDataTransferReportGetTransportSmoothedRttMilliseconds(rep, i)) * time.Millisecond
		if smoothed > out.SmoothedRTT {
			out.SmoothedRTT = smoothed
		}
		variance := time.Duration(network.NWDataTransferReportGetTransportRttVariance(rep, i)) * time.Millisecond
		if variance > out.RTTVariance {
			out.RTTVariance = variance
		}
	}
	return out
}

func mergeReport(dst *TransferReport, src TransferReport) {
	if src.Duration > dst.Duration {
		dst.Duration = src.Duration
	}
	dst.SentAppBytes += src.SentAppBytes
	dst.ReceivedAppBytes += src.ReceivedAppBytes
	dst.SentWireBytes += src.SentWireBytes
	dst.ReceivedWireBytes += src.ReceivedWireBytes
	dst.RetransmittedBytes += src.RetransmittedBytes
	if src.MinRTT > 0 && (dst.MinRTT == 0 || src.MinRTT < dst.MinRTT) {
		dst.MinRTT = src.MinRTT
	}
	if src.SmoothedRTT > dst.SmoothedRTT {
		dst.SmoothedRTT = src.SmoothedRTT
	}
	if src.RTTVariance > dst.RTTVariance {
		dst.RTTVariance = src.RTTVariance
	}
	if src.PathCount > dst.PathCount {
		dst.PathCount = src.PathCount
	}
}

func copyUDPAddr(addr *net.UDPAddr) *net.UDPAddr {
	if addr == nil {
		return nil
	}
	cp := *addr
	if addr.IP != nil {
		cp.IP = append(net.IP(nil), addr.IP...)
	}
	return &cp
}
