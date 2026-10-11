// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureICBSnapshot] class.
var (
	_CaptureICBSnapshotClass     CaptureICBSnapshotClass
	_CaptureICBSnapshotClassOnce sync.Once
)

func getCaptureICBSnapshotClass() CaptureICBSnapshotClass {
	_CaptureICBSnapshotClassOnce.Do(func() {
		_CaptureICBSnapshotClass = CaptureICBSnapshotClass{class: objc.GetClass("CaptureICBSnapshot")}
	})
	return _CaptureICBSnapshotClass
}

// GetCaptureICBSnapshotClass returns the class object for CaptureICBSnapshot.
func GetCaptureICBSnapshotClass() CaptureICBSnapshotClass {
	return getCaptureICBSnapshotClass()
}

type CaptureICBSnapshotClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureICBSnapshotClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureICBSnapshotClass) Alloc() CaptureICBSnapshot {
	rv := objc.SendIfResponds[CaptureICBSnapshot](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureICBSnapshot.AllocateRangeSnapshot]
//   - [CaptureICBSnapshot.Serialize]
//   - [CaptureICBSnapshot.Arg]
//   - [CaptureICBSnapshot.RangeArg]
//   - [CaptureICBSnapshot.FuncIndex]
type CaptureICBSnapshot struct {
	objectivec.Object
}

// CaptureICBSnapshotFromID constructs a [CaptureICBSnapshot] from an objc.ID.
func CaptureICBSnapshotFromID(id objc.ID) CaptureICBSnapshot {
	return CaptureICBSnapshot{objectivec.Object{ID: id}}
}

// Ensure CaptureICBSnapshot implements ICaptureICBSnapshot.
var _ ICaptureICBSnapshot = CaptureICBSnapshot{}

// An interface definition for the [CaptureICBSnapshot] class.
//
// # Methods
//
//   - [ICaptureICBSnapshot.AllocateRangeSnapshot]
//   - [ICaptureICBSnapshot.Serialize]
//   - [ICaptureICBSnapshot.Arg]
//   - [ICaptureICBSnapshot.RangeArg]
//   - [ICaptureICBSnapshot.FuncIndex]
type ICaptureICBSnapshot interface {
	objectivec.IObject

	// Topic: Methods

	AllocateRangeSnapshot()
	Serialize()
	Arg() byte
	RangeArg() byte
	FuncIndex() uint64
}

// Init initializes the instance.
func (c CaptureICBSnapshot) Init() CaptureICBSnapshot {
	rv := objc.SendIfResponds[CaptureICBSnapshot](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureICBSnapshot) Autorelease() CaptureICBSnapshot {
	rv := objc.SendIfResponds[CaptureICBSnapshot](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureICBSnapshot creates a new CaptureICBSnapshot instance.
func NewCaptureICBSnapshot() CaptureICBSnapshot {
	class := getCaptureICBSnapshotClass()
	rv := objc.SendIfResponds[CaptureICBSnapshot](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (c CaptureICBSnapshot) AllocateRangeSnapshot() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("allocateRangeSnapshot"))
}
func (c CaptureICBSnapshot) Serialize() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("serialize"))
}

func (c CaptureICBSnapshot) Arg() byte {
	rv := objc.SendIfResponds[byte](c.ID, objc.Sel("arg"))
	return rv
}
func (c CaptureICBSnapshot) RangeArg() byte {
	rv := objc.SendIfResponds[byte](c.ID, objc.Sel("rangeArg"))
	return rv
}
func (c CaptureICBSnapshot) FuncIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("funcIndex"))
	return rv
}
