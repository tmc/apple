// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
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
//   - [CaptureICBSnapshot.AddRangeShapshot4EncodeRangeCopy]
//   - [CaptureICBSnapshot.AddRangeShapshotOffsetEncodeRangeCopy]
//   - [CaptureICBSnapshot.AllocateRangeSnapshot]
//   - [CaptureICBSnapshot.Arg]
//   - [CaptureICBSnapshot.FuncIndex]
//   - [CaptureICBSnapshot.RangeArg]
//   - [CaptureICBSnapshot.Serialize]
//   - [CaptureICBSnapshot.InitWithICBMapTraceEncoderEncodeCopy]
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
//   - [ICaptureICBSnapshot.AddRangeShapshot4EncodeRangeCopy]
//   - [ICaptureICBSnapshot.AddRangeShapshotOffsetEncodeRangeCopy]
//   - [ICaptureICBSnapshot.AllocateRangeSnapshot]
//   - [ICaptureICBSnapshot.Arg]
//   - [ICaptureICBSnapshot.FuncIndex]
//   - [ICaptureICBSnapshot.RangeArg]
//   - [ICaptureICBSnapshot.Serialize]
//   - [ICaptureICBSnapshot.InitWithICBMapTraceEncoderEncodeCopy]
type ICaptureICBSnapshot interface {
	objectivec.IObject

	// Topic: Methods

	AddRangeShapshot4EncodeRangeCopy(shapshot4 uint64, copy_ VoidHandler)
	AddRangeShapshotOffsetEncodeRangeCopy(shapshot objectivec.IObject, offset uint64, copy_ VoidHandler)
	AllocateRangeSnapshot()
	Arg() byte
	FuncIndex() uint64
	RangeArg() byte
	Serialize()
	InitWithICBMapTraceEncoderEncodeCopy(icb objectivec.IObject, map_ objectivec.IObject, encoder *GTTraceEncoder, copy_ VoidHandler) CaptureICBSnapshot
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

func (c CaptureICBSnapshot) AddRangeShapshot4EncodeRangeCopy(shapshot4 uint64, copy_ VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(copy_)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addRangeShapshot4:encodeRangeCopy:"), shapshot4, _block1)
}
func (c CaptureICBSnapshot) AddRangeShapshotOffsetEncodeRangeCopy(shapshot objectivec.IObject, offset uint64, copy_ VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(copy_)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addRangeShapshot:offset:encodeRangeCopy:"), shapshot, offset, _block2)
}
func (c CaptureICBSnapshot) AllocateRangeSnapshot() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("allocateRangeSnapshot"))
}
func (c CaptureICBSnapshot) Serialize() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("serialize"))
}
func (c CaptureICBSnapshot) InitWithICBMapTraceEncoderEncodeCopy(icb objectivec.IObject, map_ objectivec.IObject, encoder *GTTraceEncoder, copy_ VoidHandler) CaptureICBSnapshot {
	_block3, _cleanup3 := NewVoidBlock(copy_)
	defer _cleanup3()
	rv := objc.SendIfResponds[CaptureICBSnapshot](c.ID, objc.Sel("initWithICB:map:traceEncoder:encodeCopy:"), icb, map_, encoder, _block3)
	return rv
}

func (c CaptureICBSnapshot) Arg() byte {
	rv := objc.SendIfResponds[byte](c.ID, objc.Sel("arg"))
	return rv
}
func (c CaptureICBSnapshot) FuncIndex() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("funcIndex"))
	return rv
}
func (c CaptureICBSnapshot) RangeArg() byte {
	rv := objc.SendIfResponds[byte](c.ID, objc.Sel("rangeArg"))
	return rv
}

// AddRangeShapshot4EncodeRangeCopySync is a synchronous wrapper around [CaptureICBSnapshot.AddRangeShapshot4EncodeRangeCopy].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureICBSnapshot) AddRangeShapshot4EncodeRangeCopySync(ctx context.Context, shapshot4 uint64) error {
	done := objcresult.New(func(*struct{}) {})
	c.AddRangeShapshot4EncodeRangeCopy(shapshot4, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// AddRangeShapshotOffsetEncodeRangeCopySync is a synchronous wrapper around [CaptureICBSnapshot.AddRangeShapshotOffsetEncodeRangeCopy].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureICBSnapshot) AddRangeShapshotOffsetEncodeRangeCopySync(ctx context.Context, shapshot objectivec.IObject, offset uint64) error {
	done := objcresult.New(func(*struct{}) {})
	c.AddRangeShapshotOffsetEncodeRangeCopy(shapshot, offset, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
