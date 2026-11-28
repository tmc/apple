// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPCReportingReadResult] class.
var (
	_CLPCReportingReadResultClass     CLPCReportingReadResultClass
	_CLPCReportingReadResultClassOnce sync.Once
)

func getCLPCReportingReadResultClass() CLPCReportingReadResultClass {
	_CLPCReportingReadResultClassOnce.Do(func() {
		_CLPCReportingReadResultClass = CLPCReportingReadResultClass{class: objc.GetClass("CLPCReportingReadResult")}
	})
	return _CLPCReportingReadResultClass
}

// GetCLPCReportingReadResultClass returns the class object for CLPCReportingReadResult.
func GetCLPCReportingReadResultClass() CLPCReportingReadResultClass {
	return getCLPCReportingReadResultClass()
}

type CLPCReportingReadResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCReportingReadResultClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCReportingReadResultClass) Alloc() CLPCReportingReadResult {
	rv := objc.SendIfResponds[CLPCReportingReadResult](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CLPCReportingReadResult.Enumerate]
//   - [CLPCReportingReadResult.HasRowsForSchemaIDError]
//   - [CLPCReportingReadResult.RowsForSchemaIDError]
type CLPCReportingReadResult struct {
	objectivec.Object
}

// CLPCReportingReadResultFromID constructs a [CLPCReportingReadResult] from an objc.ID.
func CLPCReportingReadResultFromID(id objc.ID) CLPCReportingReadResult {
	return CLPCReportingReadResult{objectivec.Object{ID: id}}
}

// Ensure CLPCReportingReadResult implements ICLPCReportingReadResult.
var _ ICLPCReportingReadResult = CLPCReportingReadResult{}

// An interface definition for the [CLPCReportingReadResult] class.
//
// # Methods
//
//   - [ICLPCReportingReadResult.Enumerate]
//   - [ICLPCReportingReadResult.HasRowsForSchemaIDError]
//   - [ICLPCReportingReadResult.RowsForSchemaIDError]
type ICLPCReportingReadResult interface {
	objectivec.IObject

	// Topic: Methods

	Enumerate(enumerate VoidHandler)
	HasRowsForSchemaIDError(id uint64) (uint64, error)
	RowsForSchemaIDError(id uint64) (objectivec.IObject, error)
}

// Init initializes the instance.
func (c CLPCReportingReadResult) Init() CLPCReportingReadResult {
	rv := objc.SendIfResponds[CLPCReportingReadResult](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCReportingReadResult) Autorelease() CLPCReportingReadResult {
	rv := objc.SendIfResponds[CLPCReportingReadResult](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCReportingReadResult creates a new CLPCReportingReadResult instance.
func NewCLPCReportingReadResult() CLPCReportingReadResult {
	class := getCLPCReportingReadResultClass()
	rv := objc.SendIfResponds[CLPCReportingReadResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (c CLPCReportingReadResult) Enumerate(enumerate VoidHandler) {
	_block0, _ := NewVoidBlock(enumerate)
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("enumerate:"), _block0)
}
func (c CLPCReportingReadResult) HasRowsForSchemaIDError(id uint64) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hasRowsForSchemaID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (c CLPCReportingReadResult) RowsForSchemaIDError(id uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("rowsForSchemaID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// EnumerateSync is a synchronous wrapper around [CLPCReportingReadResult.Enumerate].
// It blocks until the completion handler fires or the context is cancelled.
func (c CLPCReportingReadResult) EnumerateSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	c.Enumerate(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
