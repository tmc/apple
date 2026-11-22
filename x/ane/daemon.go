//go:build darwin

package ane

import (
	"fmt"
	"runtime"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
)

var ErrDaemonClosed = fmt.Errorf("ane: daemon client closed")

// DaemonClient wraps the ANE daemon XPC protocol for model compilation,
// loading, and cache management via the aned system service.
//
// All methods are synchronous — they block until the daemon's async
// reply fires.
type DaemonClient struct {
	conn objectivec.Object // _ANEDaemonConnection conforming to _ANEDaemonProtocol

	mu     sync.Mutex
	closed bool
}

// DaemonOptions configures daemon requests.
type DaemonOptions struct {
	QoS uint32 // scheduling priority (0 uses default of 21)
}

func (o *DaemonOptions) qos() uint32 {
	if o == nil || o.QoS == 0 {
		return 21
	}
	return o.QoS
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

func (d *DaemonClient) checkClosed() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return ErrDaemonClosed
	}
	return nil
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

// CompileModel requests the daemon to compile a model descriptor.
func (d *DaemonClient) CompileModel(model objectivec.IObject, opts *DaemonOptions) error {
	if err := d.checkClosed(); err != nil {
		return err
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, _ objc.ID, _ objc.ID, errID objc.ID) {
		done <- daemonNSError("daemon-compile", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](d.conn.ID, objc.Sel("compileModel:sandboxExtension:options:qos:withReply:"),
		objcID(model), objc.ID(0), objc.ID(0), opts.qos(), objc.ID(block))
	return <-done
}

// LoadModel requests the daemon to load a compiled model.
func (d *DaemonClient) LoadModel(model objectivec.IObject, opts *DaemonOptions) error {
	if err := d.checkClosed(); err != nil {
		return err
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, _ objc.ID, _ uint64, _ uint64, _ int8, _ objc.ID, errID objc.ID) {
		done <- daemonNSError("daemon-load", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](d.conn.ID, objc.Sel("loadModel:sandboxExtension:options:qos:withReply:"),
		objcID(model), objc.ID(0), objc.ID(0), opts.qos(), objc.ID(block))
	return <-done
}

// CompiledModelExists checks whether a compiled model exists in the daemon cache.
func (d *DaemonClient) CompiledModelExists(identifier objectivec.IObject) error {
	if err := d.checkClosed(); err != nil {
		return err
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, exists bool, _ objc.ID, errID objc.ID) {
		done <- daemonNSError("daemon-exists", exists, errID)
	})
	defer block.Release()
	objc.Send[struct{}](d.conn.ID, objc.Sel("compiledModelExistsFor:withReply:"),
		objcID(identifier), objc.ID(block))
	return <-done
}

// CompiledModelExistsHash checks the cache by content hash string.
func (d *DaemonClient) CompiledModelExistsHash(hash string) error {
	if err := d.checkClosed(); err != nil {
		return err
	}
	nsHash := objc.String(hash)
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, exists bool, errID objc.ID) {
		done <- daemonNSError("daemon-exists-hash", exists, errID)
	})
	defer block.Release()
	objc.Send[struct{}](d.conn.ID, objc.Sel("compiledModelExistsMatchingHash:withReply:"),
		nsHash, objc.ID(block))
	return <-done
}

// PurgeModel removes a compiled model from the daemon cache.
func (d *DaemonClient) PurgeModel(model objectivec.IObject) error {
	if err := d.checkClosed(); err != nil {
		return err
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, errID objc.ID) {
		done <- daemonNSError("daemon-purge", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](d.conn.ID, objc.Sel("purgeCompiledModel:withReply:"),
		objcID(model), objc.ID(block))
	return <-done
}

// PurgeModelHash removes a compiled model by content hash.
func (d *DaemonClient) PurgeModelHash(hash string) error {
	if err := d.checkClosed(); err != nil {
		return err
	}
	nsHash := objc.String(hash)
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, errID objc.ID) {
		done <- daemonNSError("daemon-purge-hash", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](d.conn.ID, objc.Sel("purgeCompiledModelMatchingHash:withReply:"),
		nsHash, objc.ID(block))
	return <-done
}

// UnloadModel requests the daemon to unload a model from memory.
func (d *DaemonClient) UnloadModel(model objectivec.IObject, opts *DaemonOptions) error {
	if err := d.checkClosed(); err != nil {
		return err
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, errID objc.ID) {
		done <- daemonNSError("daemon-unload", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](d.conn.ID, objc.Sel("unloadModel:options:qos:withReply:"),
		objcID(model), objc.ID(0), opts.qos(), objc.ID(block))
	return <-done
}

// PrepareChainingReq sets up IOSurface chaining between models for
// zero-copy pipeline execution on the ANE.
func (d *DaemonClient) PrepareChainingReq(model, chainingReq objectivec.IObject, opts *DaemonOptions) error {
	if err := d.checkClosed(); err != nil {
		return err
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, ok bool, errID objc.ID) {
		done <- daemonNSError("daemon-prepare-chaining", ok, errID)
	})
	defer block.Release()
	objc.Send[struct{}](d.conn.ID, objc.Sel("prepareChainingWithModel:options:chainingReq:qos:withReply:"),
		objcID(model), objc.ID(0), objcID(chainingReq), opts.qos(), objc.ID(block))
	return <-done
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
