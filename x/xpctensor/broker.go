//go:build darwin

package xpctensor

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/xpc"
)

// BrokerOptions configures a [Broker].
type BrokerOptions struct {
	// ServiceName, when non-empty, binds the broker to a named Mach service
	// via xpc.NewServiceListener (ForceMach: true). When empty, the broker
	// creates an anonymous XPC listener whose endpoint is returned by
	// [Broker.Endpoint].
	ServiceName string

	// PeerRequirement, when non-nil, enforces an XPC peer code-signing or
	// entitlement requirement on incoming peers.
	PeerRequirement *xpc.PeerRequirement

	// TargetQueue sets the dispatch queue used for XPC listener and peer
	// callbacks. If zero, a private serial queue is created.
	TargetQueue dispatch.Queue

	// OnPeerDisconnect is called when a peer disconnects or crashes and its
	// leases have been reclaimed. It receives the peer ID and the names of
	// tensors whose leases were released.
	OnPeerDisconnect func(peerID uint64, released []string)
}

// Lease records an active tensor grant held by a connected peer.
type Lease struct {
	PeerID     uint64
	PeerPID    int32
	TensorName string
	AcquiredAt time.Time
}

type registeredTensor struct {
	desc    TensorDesc
	surface iosurface.IOSurfaceRef
}

type peerGrant struct {
	id      uint64
	lease   Lease
	surface iosurface.IOSurfaceRef
}

type peerState struct {
	id     uint64
	pid    int32
	conn   uintptr // classic xpc_connection_t (0 for xpc.Session peers)
	blk    *eventBlock
	token  uint64
	leases map[uint64]peerGrant
}

// Broker registers named IOSurface-backed tensors and serves zero-copy XPC
// surface descriptors to connected clients while tracking per-peer leases.
//
// When a peer disconnects or crashes (including SIGKILL), the kernel tears
// down its XPC connection and Broker automatically reclaims all leases held by
// that peer and decrements each IOSurface's use count.
//
// A zero Broker is not usable; create one with [NewBroker].
type Broker struct {
	opts BrokerOptions

	mu        sync.Mutex
	tensors   map[string]*registeredTensor
	peers     map[uint64]*peerState
	nextPeer  atomic.Uint64
	nextGrant atomic.Uint64
	closed    bool

	// Anonymous XPC listener state (when opts.ServiceName == "").
	anonConn     uintptr
	anonEndpoint xpc.Endpoint
	anonBlk      *eventBlock
	anonToken    uint64

	// Named Mach service listener state (when opts.ServiceName != "").
	serviceListener *xpc.Listener
}

// NewBroker creates and activates a Broker.
//
// If opts.ServiceName is empty, NewBroker starts an anonymous XPC listener
// whose endpoint can be retrieved via [Broker.Endpoint] and passed to
// [ConnectEndpoint]. If opts.ServiceName is non-empty, NewBroker starts a
// named Mach service listener via [xpc.NewServiceListener].
func NewBroker(opts BrokerOptions) (*Broker, error) {
	if err := initRaw(); err != nil {
		return nil, err
	}
	b := &Broker{
		opts:    opts,
		tensors: make(map[string]*registeredTensor),
		peers:   make(map[uint64]*peerState),
	}
	if opts.ServiceName != "" {
		if err := b.startMachService(); err != nil {
			return nil, err
		}
		return b, nil
	}
	if err := b.startAnonymous(); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *Broker) startAnonymous() error {
	q := b.opts.TargetQueue
	if q.Handle() == 0 {
		q = dispatch.QueueCreate("xpctensor.broker")
		if q.Handle() != 0 {
			defer q.Release()
		}
	}
	conn := fnXPCConnectionCreate(0, queuePtr(q))
	if conn == 0 {
		return errors.New("xpctensor: xpc_connection_create failed")
	}
	if b.opts.PeerRequirement != nil && fnXPCConnectionSetPeerRequirement != nil {
		if h := b.opts.PeerRequirement.Handle(); h != 0 {
			fnXPCConnectionSetPeerRequirement(conn, h)
		}
	}
	blk, token, err := newEventBlock(func(event uintptr) {
		b.handleListenerEvent(event)
	})
	if err != nil {
		fnXPCConnectionCancel(conn)
		fnXPCRelease(conn)
		return err
	}
	b.anonConn = conn
	b.anonBlk = blk
	b.anonToken = token

	fnXPCConnectionSetEventHandler(conn, unsafe.Pointer(blk))
	fnXPCConnectionActivate(conn)

	epRaw := fnXPCEndpointCreate(conn)
	if epRaw == 0 {
		_ = b.Close()
		return errors.New("xpctensor: xpc_endpoint_create failed")
	}
	b.anonEndpoint = xpc.EndpointFromHandle(epRaw)
	return nil
}

func (b *Broker) startMachService() error {
	lopts := xpc.ListenerOptions{
		ForceMach:   true,
		Inactive:    true,
		Requirement: b.opts.PeerRequirement,
		TargetQueue: b.opts.TargetQueue,
	}
	l, err := xpc.NewServiceListener(b.opts.ServiceName, lopts, b.acceptSession)
	if err != nil {
		return fmt.Errorf("xpctensor: create Mach listener %q: %w", b.opts.ServiceName, err)
	}
	if err := l.Activate(); err != nil {
		l.Cancel()
		return fmt.Errorf("xpctensor: activate Mach listener %q: %w", b.opts.ServiceName, err)
	}
	b.serviceListener = l
	return nil
}

func (b *Broker) acceptSession(req xpc.IncomingSessionRequest) xpc.IncomingDecision {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return req.Reject("xpctensor: broker closed")
	}
	peerID := b.nextPeer.Add(1)
	if b.peers == nil {
		b.peers = make(map[uint64]*peerState)
	}
	b.peers[peerID] = &peerState{
		id:     peerID,
		leases: make(map[uint64]peerGrant),
	}
	b.mu.Unlock()

	var sess *xpc.Session
	decision, s := req.AcceptSession(
		func(msg xpc.ReceivedMessage) (any, error) {
			return b.handleSessionMessage(peerID, sess, msg)
		},
		func(_ xpc.RichError) {
			b.reclaimPeer(peerID)
		},
	)
	sess = s
	return decision
}

func (b *Broker) handleSessionMessage(peerID uint64, sess *xpc.Session, msg xpc.ReceivedMessage) (any, error) {
	rawReq := msg.Handle()
	if rawReq == 0 || sess == nil || sess.Handle() == 0 {
		return nil, errors.New("xpctensor: invalid session message")
	}
	reply := b.buildReply(peerID, 0, rawReq)
	if reply == 0 {
		return nil, nil
	}
	defer fnXPCRelease(reply)

	if fnXPCSessionSendMessage == nil {
		return nil, errors.New("xpctensor: xpc_session_send_message unavailable")
	}
	if richErr := fnXPCSessionSendMessage(sess.Handle(), reply); richErr != 0 {
		return nil, fmt.Errorf("xpctensor: send session reply: %s", richErrorString(richErr))
	}
	return nil, nil
}

func (b *Broker) handleListenerEvent(event uintptr) {
	if event == 0 {
		return
	}
	if fnXPCGetType(event) != xpcTypeConnection {
		return
	}
	peerID := b.nextPeer.Add(1)
	pid := fnXPCConnectionGetPID(event)
	// Retain peer so it remains valid until explicitly cancelled or invalidated.
	fnXPCRetain(event)

	ps := &peerState{
		id:     peerID,
		pid:    pid,
		conn:   event,
		leases: make(map[uint64]peerGrant),
	}
	blk, token, err := newEventBlock(func(peerEvent uintptr) {
		b.handlePeerEvent(peerID, peerEvent)
	})
	if err != nil {
		fnXPCConnectionCancel(event)
		fnXPCRelease(event)
		return
	}
	ps.blk = blk
	ps.token = token

	if b.opts.TargetQueue.Handle() != 0 && fnXPCConnectionSetTargetQueue != nil {
		fnXPCConnectionSetTargetQueue(event, queuePtr(b.opts.TargetQueue))
	}
	if b.opts.PeerRequirement != nil && fnXPCConnectionSetPeerRequirement != nil {
		if h := b.opts.PeerRequirement.Handle(); h != 0 {
			fnXPCConnectionSetPeerRequirement(event, h)
		}
	}
	fnXPCConnectionSetEventHandler(event, unsafe.Pointer(blk))

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		releaseEventBlock(token)
		fnXPCConnectionCancel(event)
		fnXPCRelease(event)
		return
	}
	if b.peers == nil {
		b.peers = make(map[uint64]*peerState)
	}
	b.peers[peerID] = ps
	fnXPCConnectionActivate(event)
	b.mu.Unlock()
}

func (b *Broker) handlePeerEvent(peerID uint64, event uintptr) {
	if event == 0 {
		return
	}
	typ := fnXPCGetType(event)
	if typ == xpcTypeError {
		b.reclaimPeer(peerID)
		return
	}
	if typ != xpcTypeDictionary {
		return
	}

	b.mu.Lock()
	ps := b.peers[peerID]
	var conn uintptr
	var pid int32
	if ps != nil {
		conn = ps.conn
		pid = ps.pid
	}
	b.mu.Unlock()
	if conn == 0 {
		return
	}

	reply := b.buildReply(peerID, pid, event)
	if reply == 0 {
		return
	}
	defer fnXPCRelease(reply)
	fnXPCConnectionSendMessage(conn, reply)
}

func (b *Broker) buildReply(peerID uint64, peerPID int32, rawReq uintptr) uintptr {
	op := dictGetString(rawReq, "op")
	if op == "release" {
		grantID := fnXPCDictionaryGetUint64(rawReq, "grant_id")
		if grantID != 0 {
			b.releaseLease(peerID, grantID)
		}
		reply := fnXPCDictionaryCreateReply(rawReq)
		if reply != 0 {
			fnXPCDictionarySetString(reply, "status", "ok")
		}
		return reply
	}
	reply := fnXPCDictionaryCreateReply(rawReq)
	if reply == 0 {
		return 0
	}
	switch op {
	case "fetch":
		name := dictGetString(rawReq, "name")
		grantID, desc, surf, err := b.acquireLease(peerID, peerPID, name)
		if err != nil {
			fnXPCDictionarySetString(reply, "error", err.Error())
			return reply
		}
		xpcObj, err := EncodeSurface(surf)
		if err != nil {
			b.releaseLease(peerID, grantID)
			fnXPCDictionarySetString(reply, "error", err.Error())
			return reply
		}
		dictEncodeDesc(reply, desc)
		fnXPCDictionarySetUint64(reply, "grant_id", grantID)
		fnXPCDictionarySetValue(reply, "surface", uintptr(xpcObj.ID))
		// xpc_dictionary_set_value retains xpcObj, so release our reference.
		ReleaseXPCObject(xpcObj)
		return reply

	case "list":
		descs := b.List()
		arr := fnXPCArrayCreateEmpty()
		if arr != 0 {
			for _, d := range descs {
				item := fnXPCDictionaryCreateEmpty()
				if item != 0 {
					dictEncodeDesc(item, d)
					fnXPCArrayAppendValue(arr, item)
					fnXPCRelease(item)
				}
			}
			fnXPCDictionarySetValue(reply, "tensors", arr)
			fnXPCRelease(arr)
		}
		return reply

	default:
		fnXPCDictionarySetString(reply, "error", fmt.Sprintf("xpctensor: unknown op %q", op))
		return reply
	}
}

func (b *Broker) acquireLease(peerID uint64, peerPID int32, name string) (uint64, TensorDesc, iosurface.IOSurfaceRef, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return 0, TensorDesc{}, 0, ErrClosed
	}
	rt, ok := b.tensors[name]
	if !ok {
		return 0, TensorDesc{}, 0, ErrNotFound
	}
	ps := b.peers[peerID]
	if ps == nil {
		return 0, TensorDesc{}, 0, ErrClosed
	}
	grantID := b.nextGrant.Add(1)
	if ps.leases == nil {
		ps.leases = make(map[uint64]peerGrant)
	}
	iosurface.IOSurfaceIncrementUseCount(rt.surface)
	ps.leases[grantID] = peerGrant{
		id: grantID,
		lease: Lease{
			PeerID:     peerID,
			PeerPID:    peerPID,
			TensorName: name,
			AcquiredAt: time.Now(),
		},
		surface: rt.surface,
	}
	return grantID, cloneDesc(rt.desc), rt.surface, nil
}

func (b *Broker) releaseLease(peerID uint64, grantID uint64) {
	if grantID == 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	ps := b.peers[peerID]
	if ps == nil {
		return
	}
	grant, ok := ps.leases[grantID]
	if !ok {
		return
	}
	delete(ps.leases, grantID)
	if grant.surface != 0 {
		iosurface.IOSurfaceDecrementUseCount(grant.surface)
	}
}

func (b *Broker) reclaimPeer(peerID uint64) {
	b.mu.Lock()
	ps, ok := b.peers[peerID]
	if !ok {
		b.mu.Unlock()
		return
	}
	delete(b.peers, peerID)
	seen := make(map[string]struct{}, len(ps.leases))
	var released []string
	for _, g := range ps.leases {
		if _, dup := seen[g.lease.TensorName]; !dup {
			seen[g.lease.TensorName] = struct{}{}
			released = append(released, g.lease.TensorName)
		}
		if g.surface != 0 {
			iosurface.IOSurfaceDecrementUseCount(g.surface)
		}
	}
	conn := ps.conn
	token := ps.token
	onDisconnect := b.opts.OnPeerDisconnect
	b.mu.Unlock()

	if conn != 0 {
		fnXPCConnectionCancel(conn)
		fnXPCRelease(conn)
	}
	if token != 0 {
		releaseEventBlock(token)
	}
	sort.Strings(released)
	if onDisconnect != nil {
		onDisconnect(peerID, released)
	}
}

// Endpoint returns the anonymous XPC listener's endpoint for passing to
// [ConnectEndpoint]. It returns an error if the broker was created for a named
// Mach service or has been closed.
func (b *Broker) Endpoint() (xpc.Endpoint, error) {
	if b == nil {
		return xpc.Endpoint{}, ErrClosed
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return xpc.Endpoint{}, ErrClosed
	}
	if b.anonEndpoint.Handle() == 0 {
		return xpc.Endpoint{}, errors.New("xpctensor: broker has no anonymous endpoint")
	}
	return b.anonEndpoint, nil
}

// Register publishes surf under desc.Name. The caller retains ownership of
// surf and must keep it valid until Unregister or Close is called.
func (b *Broker) Register(desc TensorDesc, surf iosurface.IOSurfaceRef) error {
	if b == nil {
		return ErrClosed
	}
	if err := desc.Validate(); err != nil {
		return err
	}
	if surf == 0 {
		return errors.New("xpctensor: IOSurfaceRef is zero")
	}
	alloc := int64(iosurface.IOSurfaceGetAllocSize(surf))
	if alloc > 0 && desc.ByteLength > alloc {
		return fmt.Errorf("xpctensor: tensor %q byte length %d exceeds IOSurface alloc size %d", desc.Name, desc.ByteLength, alloc)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return ErrClosed
	}
	b.tensors[desc.Name] = &registeredTensor{
		desc:    cloneDesc(desc),
		surface: surf,
	}
	return nil
}

// Unregister removes the named tensor from the broker. Any active leases for
// name are removed and their IOSurface use counts are decremented.
func (b *Broker) Unregister(name string) bool {
	if b == nil {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	rt, ok := b.tensors[name]
	if !ok {
		return false
	}
	for _, ps := range b.peers {
		for grantID, g := range ps.leases {
			if g.lease.TensorName != name {
				continue
			}
			delete(ps.leases, grantID)
			if g.surface != 0 {
				iosurface.IOSurfaceDecrementUseCount(g.surface)
			}
		}
	}
	_ = rt
	delete(b.tensors, name)
	return true
}

// List returns the descriptors of all currently registered tensors, sorted by
// name.
func (b *Broker) List() []TensorDesc {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]TensorDesc, 0, len(b.tensors))
	for _, rt := range b.tensors {
		out = append(out, cloneDesc(rt.desc))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ActiveLeases returns a snapshot of all currently held client leases.
func (b *Broker) ActiveLeases() []Lease {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []Lease
	for _, ps := range b.peers {
		for _, g := range ps.leases {
			out = append(out, g.lease)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].PeerID != out[j].PeerID {
			return out[i].PeerID < out[j].PeerID
		}
		if out[i].TensorName != out[j].TensorName {
			return out[i].TensorName < out[j].TensorName
		}
		return out[i].AcquiredAt.Before(out[j].AcquiredAt)
	})
	return out
}

// LeaseCount returns the number of active leases for the named tensor.
func (b *Broker) LeaseCount(name string) int {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	var n int
	for _, ps := range b.peers {
		for _, g := range ps.leases {
			if g.lease.TensorName == name {
				n++
			}
		}
	}
	return n
}

// Close stops accepting new connections, cancels all active peer connections,
// and reclaims all leases. Calling Close multiple times is safe.
func (b *Broker) Close() error {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	peers := b.peers
	b.peers = make(map[uint64]*peerState)
	b.tensors = make(map[string]*registeredTensor)
	anonConn := b.anonConn
	b.anonConn = 0
	anonEP := b.anonEndpoint.Handle()
	b.anonEndpoint = xpc.Endpoint{}
	anonToken := b.anonToken
	b.anonToken = 0
	svc := b.serviceListener
	b.serviceListener = nil
	b.mu.Unlock()

	for _, ps := range peers {
		for _, g := range ps.leases {
			if g.surface != 0 {
				iosurface.IOSurfaceDecrementUseCount(g.surface)
			}
		}
		if ps.conn != 0 {
			fnXPCConnectionCancel(ps.conn)
			fnXPCRelease(ps.conn)
		}
		if ps.token != 0 {
			releaseEventBlock(ps.token)
		}
	}
	if anonEP != 0 {
		fnXPCRelease(anonEP)
	}
	if anonConn != 0 {
		fnXPCConnectionCancel(anonConn)
		fnXPCRelease(anonConn)
	}
	if anonToken != 0 {
		releaseEventBlock(anonToken)
	}
	if svc != nil {
		svc.Cancel()
	}
	return nil
}
