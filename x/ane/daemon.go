//go:build darwin

package ane

import (
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
)

const defaultDaemonTimeout = 30 * time.Second

var (
	ErrDaemonClosed  = fmt.Errorf("ane: daemon client closed")
	ErrDaemonTimeout = fmt.Errorf("ane: daemon request timed out")
)

// DaemonClient wraps the ANE daemon XPC protocol for model compilation,
// loading, and cache management via the aned system service.
//
// All methods are synchronous — they block until the daemon's async
// reply fires or the configured timeout elapses.
type DaemonClient struct {
	conn objectivec.Object // _ANEDaemonConnection conforming to _ANEDaemonProtocol

	mu      sync.Mutex
	closed  bool
	timeout time.Duration
}

// DaemonOptions configures daemon requests.
type DaemonOptions struct {
	QoS     uint32        // scheduling priority (0 uses default of 21)
	Timeout time.Duration // per-call timeout (0 uses client timeout, default 30s)
}

func (o *DaemonOptions) qos() uint32 {
	if o == nil || o.QoS == 0 {
		return 21
	}
	return o.QoS
}

// SetTimeout sets the default per-RPC timeout for calls that do not specify
// [DaemonOptions.Timeout]. A non-positive duration restores the 30s default.
func (d *DaemonClient) SetTimeout(timeout time.Duration) {
	d.mu.Lock()
	d.timeout = timeout
	d.mu.Unlock()
}

func (d *DaemonClient) rpcTimeout(opts *DaemonOptions) time.Duration {
	if opts != nil && opts.Timeout > 0 {
		return opts.Timeout
	}
	d.mu.Lock()
	t := d.timeout
	d.mu.Unlock()
	if t > 0 {
		return t
	}
	return defaultDaemonTimeout
}

// ConnectDaemon establishes a connection to the ANE daemon (aned)
// via _ANEDaemonConnection.
func ConnectDaemon() (*DaemonClient, error) {
	if _, err := Probe(); err != nil {
		return nil, err
	}
	conn, err := acquireDaemonConnection()
	if err != nil {
		return nil, fmt.Errorf("ane daemon: %w", err)
	}
	c := &DaemonClient{
		conn: conn,
	}
	runtime.SetFinalizer(c, (*DaemonClient).Close)
	return c, nil
}

func acquireDaemonConnection() (objectivec.Object, error) {
	cls := appleneuralengine.GetANEDaemonConnectionClass()
	if cls.Class() == 0 {
		return objectivec.Object{}, fmt.Errorf("missing _ANEDaemonConnection class")
	}

	if obj := cls.UserDaemonConnection(); obj != nil && obj.GetID() != 0 {
		o := objectivec.ObjectFromID(obj.GetID())
		o.Retain()
		return o, nil
	}
	if id := objc.SendIfResponds[objc.ID](objc.ID(cls.Class()), objc.Sel("daemonConnection")); id != 0 {
		o := objectivec.ObjectFromID(id)
		o.Retain()
		return o, nil
	}
	if obj := cls.DaemonConnectionRestricted(); obj != nil && obj.GetID() != 0 {
		o := objectivec.ObjectFromID(obj.GetID())
		o.Retain()
		return o, nil
	}
	return objectivec.Object{}, fmt.Errorf("could not acquire _ANEDaemonConnection")
}

// acquireConn retains and returns the underlying _ANEDaemonConnection ID under
// d.mu so a concurrent Close cannot release it while an objc.Send is in flight.
func (d *DaemonClient) acquireConn() (objc.ID, func(), error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed || d.conn.ID == 0 {
		return 0, nil, ErrDaemonClosed
	}
	id := d.conn.ID
	objectivec.ObjectFromID(id).Retain()
	return id, func() {
		objectivec.ObjectFromID(id).Release()
	}, nil
}

func objcID(obj objectivec.IObject) objc.ID {
	if obj == nil {
		return 0
	}
	return obj.GetID()
}

func daemonNSError(op string, ok bool, errID objc.ID) error {
	if errID != 0 {
		nsErr := foundation.NSErrorFromID(errID)
		return &ANEError{Op: op, Err: fmt.Errorf("%s", nsErr.LocalizedDescription())}
	}
	if !ok {
		return &ANEError{Op: op, Err: fmt.Errorf("%s failed", op)}
	}
	return nil
}

type daemonBoolResult struct {
	ok  bool
	err error
}

func daemonBoolReply(op string, ok bool, errID objc.ID) daemonBoolResult {
	if errID != 0 {
		nsErr := foundation.NSErrorFromID(errID)
		return daemonBoolResult{err: &ANEError{Op: op, Err: fmt.Errorf("%s", nsErr.LocalizedDescription())}}
	}
	return daemonBoolResult{ok: ok}
}

func waitDaemonError(op string, timeout time.Duration, done <-chan error) error {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-done:
		return err
	case <-timer.C:
		return &ANEError{Op: op, Err: ErrDaemonTimeout}
	}
}

func waitDaemonBool(op string, timeout time.Duration, done <-chan daemonBoolResult) (bool, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case res := <-done:
		return res.ok, res.err
	case <-timer.C:
		return false, &ANEError{Op: op, Err: ErrDaemonTimeout}
	}
}

func checkDaemonSelector(connID objc.ID, op, selName string) (objc.SEL, error) {
	sel := objc.Sel(selName)
	if !objc.RespondsToSelector(connID, sel) {
		return 0, &ANEError{Op: op, Err: fmt.Errorf("selector %q not supported on this macOS version", selName)}
	}
	return sel, nil
}

// CompileModel requests the daemon to compile a model descriptor.
func (d *DaemonClient) CompileModel(model objectivec.IObject, opts *DaemonOptions) error {
	connID, releaseConn, err := d.acquireConn()
	if err != nil {
		return err
	}
	defer releaseConn()
	sel, err := checkDaemonSelector(connID, "daemon-compile", "compileModel:sandboxExtension:options:qos:withReply:")
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, _ objc.ID, _ objc.ID, errID objc.ID) {
		done <- daemonNSError("daemon-compile", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](connID, sel,
		objcID(model), objc.ID(0), objc.ID(0), opts.qos(), objc.ID(block))
	runtime.KeepAlive(d)
	return waitDaemonError("daemon-compile", d.rpcTimeout(opts), done)
}

// LoadModel requests the daemon to load a compiled model.
func (d *DaemonClient) LoadModel(model objectivec.IObject, opts *DaemonOptions) error {
	connID, releaseConn, err := d.acquireConn()
	if err != nil {
		return err
	}
	defer releaseConn()
	sel, err := checkDaemonSelector(connID, "daemon-load", "loadModel:sandboxExtension:options:qos:withReply:")
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, _ objc.ID, _ uint64, _ uint64, _ int8, _ objc.ID, errID objc.ID) {
		done <- daemonNSError("daemon-load", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](connID, sel,
		objcID(model), objc.ID(0), objc.ID(0), opts.qos(), objc.ID(block))
	runtime.KeepAlive(d)
	return waitDaemonError("daemon-load", d.rpcTimeout(opts), done)
}

// CompiledModelExists checks whether a compiled model exists in the daemon cache.
// It returns (false, nil) when the model is absent and a non-nil error if the
// RPC itself fails or times out.
func (d *DaemonClient) CompiledModelExists(identifier objectivec.IObject) (bool, error) {
	connID, releaseConn, err := d.acquireConn()
	if err != nil {
		return false, err
	}
	defer releaseConn()
	sel, err := checkDaemonSelector(connID, "daemon-exists", "compiledModelExistsFor:withReply:")
	if err != nil {
		return false, err
	}
	done := make(chan daemonBoolResult, 1)
	block := objc.NewBlock(func(_ objc.Block, exists bool, _ objc.ID, errID objc.ID) {
		done <- daemonBoolReply("daemon-exists", exists, errID)
	})
	defer block.Release()
	objc.Send[struct{}](connID, sel,
		objcID(identifier), objc.ID(block))
	runtime.KeepAlive(d)
	return waitDaemonBool("daemon-exists", d.rpcTimeout(nil), done)
}

// CompiledModelExistsHash checks the cache by content hash string.
// It returns (false, nil) when no matching model is cached and a non-nil error
// if the RPC itself fails or times out.
func (d *DaemonClient) CompiledModelExistsHash(hash string) (bool, error) {
	connID, releaseConn, err := d.acquireConn()
	if err != nil {
		return false, err
	}
	defer releaseConn()
	sel, err := checkDaemonSelector(connID, "daemon-exists-hash", "compiledModelExistsMatchingHash:withReply:")
	if err != nil {
		return false, err
	}
	nsHash := objc.String(hash)
	done := make(chan daemonBoolResult, 1)
	block := objc.NewBlock(func(_ objc.Block, exists bool, errID objc.ID) {
		done <- daemonBoolReply("daemon-exists-hash", exists, errID)
	})
	defer block.Release()
	objc.Send[struct{}](connID, sel,
		nsHash, objc.ID(block))
	runtime.KeepAlive(d)
	return waitDaemonBool("daemon-exists-hash", d.rpcTimeout(nil), done)
}

// PurgeModel removes a compiled model from the daemon cache.
// It reports whether a matching entry was purged; an absent model returns
// (false, nil) while an RPC failure or timeout returns a non-nil error.
func (d *DaemonClient) PurgeModel(model objectivec.IObject) (bool, error) {
	connID, releaseConn, err := d.acquireConn()
	if err != nil {
		return false, err
	}
	defer releaseConn()
	sel, err := checkDaemonSelector(connID, "daemon-purge", "purgeCompiledModel:withReply:")
	if err != nil {
		return false, err
	}
	done := make(chan daemonBoolResult, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, errID objc.ID) {
		done <- daemonBoolReply("daemon-purge", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](connID, sel,
		objcID(model), objc.ID(block))
	runtime.KeepAlive(d)
	return waitDaemonBool("daemon-purge", d.rpcTimeout(nil), done)
}

// PurgeModelHash removes a compiled model by content hash.
// It reports whether a matching entry was purged; an absent hash returns
// (false, nil) while an RPC failure or timeout returns a non-nil error.
func (d *DaemonClient) PurgeModelHash(hash string) (bool, error) {
	connID, releaseConn, err := d.acquireConn()
	if err != nil {
		return false, err
	}
	defer releaseConn()
	sel, err := checkDaemonSelector(connID, "daemon-purge-hash", "purgeCompiledModelMatchingHash:withReply:")
	if err != nil {
		return false, err
	}
	nsHash := objc.String(hash)
	done := make(chan daemonBoolResult, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, errID objc.ID) {
		done <- daemonBoolReply("daemon-purge-hash", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](connID, sel,
		nsHash, objc.ID(block))
	runtime.KeepAlive(d)
	return waitDaemonBool("daemon-purge-hash", d.rpcTimeout(nil), done)
}

// UnloadModel requests the daemon to unload a model from memory.
func (d *DaemonClient) UnloadModel(model objectivec.IObject, opts *DaemonOptions) error {
	connID, releaseConn, err := d.acquireConn()
	if err != nil {
		return err
	}
	defer releaseConn()
	sel, err := checkDaemonSelector(connID, "daemon-unload", "unloadModel:options:qos:withReply:")
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, errID objc.ID) {
		done <- daemonNSError("daemon-unload", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](connID, sel,
		objcID(model), objc.ID(0), opts.qos(), objc.ID(block))
	runtime.KeepAlive(d)
	return waitDaemonError("daemon-unload", d.rpcTimeout(opts), done)
}

// PrepareChainingReq sets up IOSurface chaining between models for
// zero-copy pipeline execution on the ANE.
func (d *DaemonClient) PrepareChainingReq(model, chainingReq objectivec.IObject, opts *DaemonOptions) error {
	connID, releaseConn, err := d.acquireConn()
	if err != nil {
		return err
	}
	defer releaseConn()
	sel, err := checkDaemonSelector(connID, "daemon-prepare-chaining", "prepareChainingWithModel:options:chainingReq:qos:withReply:")
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, errID objc.ID) {
		done <- daemonNSError("daemon-prepare-chaining", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](connID, sel,
		objcID(model), objc.ID(0), objcID(chainingReq), opts.qos(), objc.ID(block))
	runtime.KeepAlive(d)
	return waitDaemonError("daemon-prepare-chaining", d.rpcTimeout(opts), done)
}

// Close disconnects from the daemon.
func (d *DaemonClient) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil
	}
	d.closed = true
	runtime.SetFinalizer(d, nil)
	if d.conn.ID != 0 {
		d.conn.Release()
		d.conn = objectivec.Object{}
	}
	return nil
}
