// Code generated from Apple documentation for performancecontrolkit. DO NOT EDIT.

package performancecontrolkit

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CLPCReportingStatSelection] class.
var (
	_CLPCReportingStatSelectionClass     CLPCReportingStatSelectionClass
	_CLPCReportingStatSelectionClassOnce sync.Once
)

func getCLPCReportingStatSelectionClass() CLPCReportingStatSelectionClass {
	_CLPCReportingStatSelectionClassOnce.Do(func() {
		_CLPCReportingStatSelectionClass = CLPCReportingStatSelectionClass{class: objc.GetClass("CLPCReportingStatSelection")}
	})
	return _CLPCReportingStatSelectionClass
}

// GetCLPCReportingStatSelectionClass returns the class object for CLPCReportingStatSelection.
func GetCLPCReportingStatSelectionClass() CLPCReportingStatSelectionClass {
	return getCLPCReportingStatSelectionClass()
}

type CLPCReportingStatSelectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CLPCReportingStatSelectionClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CLPCReportingStatSelectionClass) Alloc() CLPCReportingStatSelection {
	rv := objc.SendIfResponds[CLPCReportingStatSelection](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CLPCReportingStatSelection.DeselectAll]
//   - [CLPCReportingStatSelection.DeselectStatError]
//   - [CLPCReportingStatSelection.DeselectStatsOfSchemaError]
//   - [CLPCReportingStatSelection.Enumerate]
//   - [CLPCReportingStatSelection.IsSelectedError]
//   - [CLPCReportingStatSelection.SelectAll]
//   - [CLPCReportingStatSelection.SelectStatError]
//   - [CLPCReportingStatSelection.SelectStatsOfSchemaError]
type CLPCReportingStatSelection struct {
	objectivec.Object
}

// CLPCReportingStatSelectionFromID constructs a [CLPCReportingStatSelection] from an objc.ID.
func CLPCReportingStatSelectionFromID(id objc.ID) CLPCReportingStatSelection {
	return CLPCReportingStatSelection{objectivec.Object{ID: id}}
}

// Ensure CLPCReportingStatSelection implements ICLPCReportingStatSelection.
var _ ICLPCReportingStatSelection = CLPCReportingStatSelection{}

// An interface definition for the [CLPCReportingStatSelection] class.
//
// # Methods
//
//   - [ICLPCReportingStatSelection.DeselectAll]
//   - [ICLPCReportingStatSelection.DeselectStatError]
//   - [ICLPCReportingStatSelection.DeselectStatsOfSchemaError]
//   - [ICLPCReportingStatSelection.Enumerate]
//   - [ICLPCReportingStatSelection.IsSelectedError]
//   - [ICLPCReportingStatSelection.SelectAll]
//   - [ICLPCReportingStatSelection.SelectStatError]
//   - [ICLPCReportingStatSelection.SelectStatsOfSchemaError]
type ICLPCReportingStatSelection interface {
	objectivec.IObject

	// Topic: Methods

	DeselectAll()
	DeselectStatError(stat uint64) (bool, error)
	DeselectStatsOfSchemaError(schema uint64) (bool, error)
	Enumerate(enumerate VoidHandler)
	IsSelectedError(selected uint64) (uint64, error)
	SelectAll()
	SelectStatError(stat uint64) (bool, error)
	SelectStatsOfSchemaError(schema uint64) (bool, error)
}

// Init initializes the instance.
func (c CLPCReportingStatSelection) Init() CLPCReportingStatSelection {
	rv := objc.SendIfResponds[CLPCReportingStatSelection](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CLPCReportingStatSelection) Autorelease() CLPCReportingStatSelection {
	rv := objc.SendIfResponds[CLPCReportingStatSelection](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCLPCReportingStatSelection creates a new CLPCReportingStatSelection instance.
func NewCLPCReportingStatSelection() CLPCReportingStatSelection {
	class := getCLPCReportingStatSelectionClass()
	rv := objc.SendIfResponds[CLPCReportingStatSelection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (c CLPCReportingStatSelection) DeselectAll() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deselectAll"))
}
func (c CLPCReportingStatSelection) DeselectStatError(stat uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("deselectStat:error:"), stat, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("deselectStat:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCReportingStatSelection) DeselectStatsOfSchemaError(schema uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("deselectStatsOfSchema:error:"), schema, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("deselectStatsOfSchema:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCReportingStatSelection) Enumerate(enumerate VoidHandler) {
	_block0, _ := NewVoidBlock(enumerate)
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("enumerate:"), _block0)
}
func (c CLPCReportingStatSelection) IsSelectedError(selected uint64) (uint64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("isSelected:error:"), selected, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (c CLPCReportingStatSelection) SelectAll() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("selectAll"))
}
func (c CLPCReportingStatSelection) SelectStatError(stat uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("selectStat:error:"), stat, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("selectStat:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CLPCReportingStatSelection) SelectStatsOfSchemaError(schema uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("selectStatsOfSchema:error:"), schema, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("selectStatsOfSchema:error: returned NO with nil NSError")
	}
	return rv, nil

}

// EnumerateSync is a synchronous wrapper around [CLPCReportingStatSelection.Enumerate].
// It blocks until the completion handler fires or the context is cancelled.
func (c CLPCReportingStatSelection) EnumerateSync(ctx context.Context) error {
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
