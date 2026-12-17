//go:build darwin

package xpctensor

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/zerocopy"
	"github.com/tmc/apple/xpc"
)

// ClientOptions configures a [Client].
type ClientOptions struct {
	// Pool is the SurfacePool used to wrap fetched IOSurfaces as zero-copy
	// Metal buffers. If nil, the client creates and owns a SurfacePool on the
	// default Metal device (or Device if provided).
	Pool *zerocopy.SurfacePool

	// Device is used when Pool is nil. If zero, the system default Metal
	// device is opened.
	Device metal.MTLDeviceObject

	// PeerRequirement, when non-nil, requires the remote broker to satisfy the
	// given XPC peer requirement.
	PeerRequirement *xpc.PeerRequirement

	// TargetQueue sets the dispatch queue for XPC client events.
	TargetQueue dispatch.Queue
}

// Client fetches zero-copy IOSurface-backed tensors from a [Broker].
//
// A zero Client is not usable; create one with [Connect] or [ConnectEndpoint].
type Client struct {
	mu        sync.Mutex
	conn      uintptr      // classic xpc_connection_t (when connected via Endpoint)
	inFlight  int          // active operations using conn; Close defers release until 0
	blk       *eventBlock
	token     uint64
	session   *xpc.Session // modern xpc.Session (when connected via Mach service)
	pool      *zerocopy.SurfacePool
	ownedPool bool
	closed    bool
}

// Connect dials a named Mach service broker via [xpc.DialMachService].
func Connect(serviceName string, opts ClientOptions) (*Client, error) {
	if err := initRaw(); err != nil {
		return nil, err
	}
	if serviceName == "" {
		return nil, errors.New("xpctensor: service name is empty")
	}
	pool, ownedPool, err := resolvePool(opts)
	if err != nil {
		return nil, err
	}

	sopts := xpc.SessionOptions{
		TargetQueue: opts.TargetQueue,
		Requirement: opts.PeerRequirement,
	}
	sess, err := xpc.DialMachService(serviceName, sopts)
	if err != nil {
		if ownedPool {
			_ = pool.Close()
		}
		return nil, fmt.Errorf("xpctensor: dial Mach service %q: %w", serviceName, err)
	}
	return &Client{
		session:   sess,
		pool:      pool,
		ownedPool: ownedPool,
	}, nil
}

// ConnectEndpoint connects to an anonymous [Broker] using its [xpc.Endpoint].
func ConnectEndpoint(endpoint xpc.Endpoint, opts ClientOptions) (*Client, error) {
	if err := initRaw(); err != nil {
		return nil, err
	}
	if endpoint.Handle() == 0 {
		return nil, errors.New("xpctensor: endpoint is zero")
	}
	pool, ownedPool, err := resolvePool(opts)
	if err != nil {
		return nil, err
	}

	conn := fnXPCConnectionCreateFromEndpoint(endpoint.Handle())
	if conn == 0 {
		if ownedPool {
			_ = pool.Close()
		}
		return nil, errors.New("xpctensor: xpc_connection_create_from_endpoint failed")
	}
	if opts.TargetQueue.Handle() != 0 {
		fnXPCConnectionSetTargetQueue(conn, queuePtr(opts.TargetQueue))
	}
	if opts.PeerRequirement != nil && fnXPCConnectionSetPeerRequirement != nil {
		if h := opts.PeerRequirement.Handle(); h != 0 {
			fnXPCConnectionSetPeerRequirement(conn, h)
		}
	}
	blk, token, err := newEventBlock(func(_ uintptr) {})
	if err != nil {
		fnXPCConnectionCancel(conn)
		fnXPCRelease(conn)
		if ownedPool {
			_ = pool.Close()
		}
		return nil, err
	}
	fnXPCConnectionSetEventHandler(conn, unsafe.Pointer(blk))
	fnXPCConnectionActivate(conn)

	return &Client{
		conn:      conn,
		blk:       blk,
		token:     token,
		pool:      pool,
		ownedPool: ownedPool,
	}, nil
}

func resolvePool(opts ClientOptions) (*zerocopy.SurfacePool, bool, error) {
	if opts.Pool != nil {
		return opts.Pool, false, nil
	}
	pool, err := zerocopy.NewSurfacePool(opts.Device)
	if err != nil {
		return nil, false, fmt.Errorf("xpctensor: create surface pool: %w", err)
	}
	return pool, true, nil
}

func (c *Client) acquireTransport() (uintptr, *xpc.Session, *zerocopy.SurfacePool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || (c.conn == 0 && c.session == nil) {
		return 0, nil, nil, ErrClosed
	}
	conn := c.conn
	if conn != 0 {
		c.inFlight++
	}
	return conn, c.session, c.pool, nil
}

func (c *Client) releaseConn(conn uintptr) {
	if conn == 0 {
		return
	}
	c.mu.Lock()
	c.inFlight--
	var toRelease uintptr
	if c.inFlight == 0 && c.closed && c.conn == conn {
		toRelease = c.conn
		c.conn = 0
	}
	c.mu.Unlock()
	if toRelease != 0 {
		fnXPCRelease(toRelease)
	}
}

func (c *Client) callAnonymous(ctx context.Context, conn uintptr, req uintptr, onAbandoned func(reply uintptr)) (uintptr, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if ctx.Done() == nil {
		reply := fnXPCConnectionSendMessageReplySync(conn, req)
		if reply == 0 {
			return 0, errors.New("xpctensor: empty XPC reply")
		}
		if fnXPCGetType(reply) == xpcTypeError {
			fnXPCRelease(reply)
			return 0, errors.New("xpctensor: XPC connection error")
		}
		return reply, nil
	}
	var (
		mu        sync.Mutex
		abandoned bool
		completed bool
	)
	done := make(chan uintptr, 1)
	blk, err := newReplyBlock(func(reply uintptr) {
		mu.Lock()
		if abandoned {
			mu.Unlock()
			if onAbandoned != nil && reply != 0 && fnXPCGetType(reply) == xpcTypeDictionary {
				onAbandoned(reply)
			}
			return
		}
		if reply != 0 {
			fnXPCRetain(reply)
		}
		completed = true
		mu.Unlock()
		done <- reply
	})
	if err != nil {
		return 0, err
	}
	fnXPCConnectionSendMessageWithReply(conn, req, 0, unsafe.Pointer(blk))
	runtime.KeepAlive(blk)
	select {
	case reply := <-done:
		if reply == 0 {
			return 0, errors.New("xpctensor: empty XPC reply")
		}
		if fnXPCGetType(reply) == xpcTypeError {
			fnXPCRelease(reply)
			return 0, errors.New("xpctensor: XPC connection error")
		}
		return reply, nil
	case <-ctx.Done():
		mu.Lock()
		if completed {
			mu.Unlock()
			reply := <-done
			if reply != 0 {
				if onAbandoned != nil && fnXPCGetType(reply) == xpcTypeDictionary {
					onAbandoned(reply)
				}
				fnXPCRelease(reply)
			}
			return 0, ctx.Err()
		}
		abandoned = true
		mu.Unlock()
		return 0, ctx.Err()
	}
}

// Fetch requests the named tensor from the broker, decodes its IOSurface XPC
// object via [DecodeSurface], and wraps it as a zero-copy Metal buffer.
func (c *Client) Fetch(ctx context.Context, name string) (*Tensor, error) {
	if c == nil {
		return nil, ErrClosed
	}
	if name == "" {
		return nil, errors.New("xpctensor: tensor name is empty")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	conn, sess, pool, err := c.acquireTransport()
	if err != nil {
		return nil, err
	}
	defer c.releaseConn(conn)

	var (
		replyRaw  uintptr
		needFree  bool
		replyHeld xpc.ReceivedMessage
	)

	if conn != 0 {
		req := fnXPCDictionaryCreateEmpty()
		if req == 0 {
			return nil, errors.New("xpctensor: failed to create request dictionary")
		}
		fnXPCDictionarySetString(req, "op", "fetch")
		fnXPCDictionarySetString(req, "name", name)
		onAbandoned := func(reply uintptr) {
			if grantID := fnXPCDictionaryGetUint64(reply, "grant_id"); grantID != 0 {
				go c.notifyRelease(name, grantID)
			}
		}
		reply, err := c.callAnonymous(ctx, conn, req, onAbandoned)
		fnXPCRelease(req)
		if err != nil {
			return nil, err
		}
		replyRaw = reply
		needFree = true
	} else if sess != nil {
		msg, err := sess.CallDictionary(ctx, xpc.Dictionary{
			"op":   "fetch",
			"name": name,
		})
		if err != nil {
			return nil, fmt.Errorf("xpctensor: fetch %q: %w", name, err)
		}
		defer msg.Close()
		replyHeld = msg
		replyRaw = msg.Handle()
	} else {
		return nil, ErrClosed
	}
	if needFree {
		defer fnXPCRelease(replyRaw)
	}
	_ = replyHeld

	if err := dictGetError(replyRaw); err != nil {
		return nil, err
	}
	grantID := fnXPCDictionaryGetUint64(replyRaw, "grant_id")
	releaseGrant := func() {
		if grantID != 0 {
			c.notifyRelease(name, grantID)
		}
	}
	surfObjRaw := fnXPCDictionaryGetValue(replyRaw, "surface")
	if surfObjRaw == 0 {
		releaseGrant()
		return nil, fmt.Errorf("xpctensor: reply for %q missing surface object", name)
	}
	surf, err := DecodeSurface(objectivec.ObjectFromID(objc.ID(surfObjRaw)))
	if err != nil {
		releaseGrant()
		return nil, fmt.Errorf("xpctensor: decode surface %q: %w", name, err)
	}
	slab, err := pool.Wrap(surf)
	if err != nil {
		ReleaseSurface(surf)
		releaseGrant()
		return nil, fmt.Errorf("xpctensor: wrap surface %q as Metal buffer: %w", name, err)
	}
	desc := dictDecodeDesc(replyRaw)
	if desc.Name == "" {
		desc.Name = name
	}

	return &Tensor{
		Desc:        desc,
		Surface:     surf,
		MetalBuffer: slab.Buffer(),
		slab:        slab,
		onClose: func() {
			if grantID != 0 {
				c.notifyRelease(name, grantID)
			}
		},
	}, nil
}

// List returns the descriptors of all tensors currently registered with the
// broker.
func (c *Client) List(ctx context.Context) ([]TensorDesc, error) {
	if c == nil {
		return nil, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	conn, sess, _, err := c.acquireTransport()
	if err != nil {
		return nil, err
	}
	defer c.releaseConn(conn)

	var (
		replyRaw uintptr
		needFree bool
	)
	if conn != 0 {
		req := fnXPCDictionaryCreateEmpty()
		if req == 0 {
			return nil, errors.New("xpctensor: failed to create list request")
		}
		fnXPCDictionarySetString(req, "op", "list")
		reply, err := c.callAnonymous(ctx, conn, req, nil)
		fnXPCRelease(req)
		if err != nil {
			return nil, err
		}
		replyRaw = reply
		needFree = true
	} else if sess != nil {
		msg, err := sess.CallDictionary(ctx, xpc.Dictionary{"op": "list"})
		if err != nil {
			return nil, fmt.Errorf("xpctensor: list: %w", err)
		}
		defer msg.Close()
		replyRaw = msg.Handle()
	} else {
		return nil, ErrClosed
	}
	if needFree {
		defer fnXPCRelease(replyRaw)
	}

	if err := dictGetError(replyRaw); err != nil {
		return nil, err
	}
	arr := fnXPCDictionaryGetValue(replyRaw, "tensors")
	if arr == 0 || fnXPCGetType(arr) != xpcTypeArray {
		return nil, nil
	}
	n := int(fnXPCArrayGetCount(arr))
	out := make([]TensorDesc, 0, n)
	for i := 0; i < n; i++ {
		item := fnXPCArrayGetValue(arr, uintptr(i))
		if item != 0 && fnXPCGetType(item) == xpcTypeDictionary {
			out = append(out, dictDecodeDesc(item))
		}
	}
	return out, nil
}

func (c *Client) notifyRelease(name string, grantID uint64) {
	if grantID == 0 {
		return
	}
	conn, sess, _, err := c.acquireTransport()
	if err != nil {
		return
	}
	defer c.releaseConn(conn)

	if conn != 0 {
		req := fnXPCDictionaryCreateEmpty()
		if req == 0 {
			return
		}
		fnXPCDictionarySetString(req, "op", "release")
		fnXPCDictionarySetString(req, "name", name)
		fnXPCDictionarySetUint64(req, "grant_id", grantID)
		reply := fnXPCConnectionSendMessageReplySync(conn, req)
		fnXPCRelease(req)
		if reply != 0 {
			fnXPCRelease(reply)
		}
	} else if sess != nil {
		_, _ = sess.CallDictionary(context.Background(), xpc.Dictionary{
			"op":       "release",
			"name":     name,
			"grant_id": grantID,
		})
	}
}

// Close cancels the underlying XPC connection or session and closes the
// client's SurfacePool if it was created by the client. Calling Close multiple
// times is safe.
func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	conn := c.conn
	var releaseConn uintptr
	if c.inFlight == 0 {
		releaseConn = conn
		c.conn = 0
	}
	token := c.token
	c.token = 0
	sess := c.session
	c.session = nil
	pool := c.pool
	ownedPool := c.ownedPool
	c.pool = nil
	c.mu.Unlock()

	if conn != 0 {
		fnXPCConnectionCancel(conn)
	}
	if releaseConn != 0 {
		fnXPCRelease(releaseConn)
	}
	if token != 0 {
		releaseEventBlock(token)
	}
	if sess != nil {
		sess.Cancel()
	}
	if ownedPool && pool != nil {
		_ = pool.Close()
	}
	return nil
}
