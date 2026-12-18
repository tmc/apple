// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDownloadPoint] class.
var (
	_GTDownloadPointClass     GTDownloadPointClass
	_GTDownloadPointClassOnce sync.Once
)

func getGTDownloadPointClass() GTDownloadPointClass {
	_GTDownloadPointClassOnce.Do(func() {
		_GTDownloadPointClass = GTDownloadPointClass{class: objc.GetClass("GTDownloadPoint")}
	})
	return _GTDownloadPointClass
}

// GetGTDownloadPointClass returns the class object for GTDownloadPoint.
func GetGTDownloadPointClass() GTDownloadPointClass {
	return getGTDownloadPointClass()
}

type GTDownloadPointClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDownloadPointClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDownloadPointClass) Alloc() GTDownloadPoint {
	rv := objc.SendIfResponds[GTDownloadPoint](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDownloadPoint.CreateContextDownloadCallback]
//   - [GTDownloadPoint.DownloadContext]
//   - [GTDownloadPoint.DownloadEvent]
//   - [GTDownloadPoint.SetDownloadEvent]
//   - [GTDownloadPoint.DownloadQueue]
//   - [GTDownloadPoint.SetDownloadQueue]
//   - [GTDownloadPoint.DownloadValue]
//   - [GTDownloadPoint.SetDownloadValue]
//   - [GTDownloadPoint.WaitEvent]
//   - [GTDownloadPoint.SetWaitEvent]
//   - [GTDownloadPoint.WaitValue]
//   - [GTDownloadPoint.SetWaitValue]
type GTDownloadPoint struct {
	objectivec.Object
}

// GTDownloadPointFromID constructs a [GTDownloadPoint] from an objc.ID.
func GTDownloadPointFromID(id objc.ID) GTDownloadPoint {
	return GTDownloadPoint{objectivec.Object{ID: id}}
}

// Ensure GTDownloadPoint implements IGTDownloadPoint.
var _ IGTDownloadPoint = GTDownloadPoint{}

// An interface definition for the [GTDownloadPoint] class.
//
// # Methods
//
//   - [IGTDownloadPoint.CreateContextDownloadCallback]
//   - [IGTDownloadPoint.DownloadContext]
//   - [IGTDownloadPoint.DownloadEvent]
//   - [IGTDownloadPoint.SetDownloadEvent]
//   - [IGTDownloadPoint.DownloadQueue]
//   - [IGTDownloadPoint.SetDownloadQueue]
//   - [IGTDownloadPoint.DownloadValue]
//   - [IGTDownloadPoint.SetDownloadValue]
//   - [IGTDownloadPoint.WaitEvent]
//   - [IGTDownloadPoint.SetWaitEvent]
//   - [IGTDownloadPoint.WaitValue]
//   - [IGTDownloadPoint.SetWaitValue]
type IGTDownloadPoint interface {
	objectivec.IObject

	// Topic: Methods

	CreateContextDownloadCallback(context *AprArrayHeader, callback VoidHandler)
	DownloadContext() IGTDownloadContext
	DownloadEvent() unsafe.Pointer
	SetDownloadEvent(value unsafe.Pointer)
	DownloadQueue() unsafe.Pointer
	SetDownloadQueue(value unsafe.Pointer)
	DownloadValue() uint64
	SetDownloadValue(value uint64)
	WaitEvent() unsafe.Pointer
	SetWaitEvent(value unsafe.Pointer)
	WaitValue() uint64
	SetWaitValue(value uint64)
}

// Init initializes the instance.
func (g GTDownloadPoint) Init() GTDownloadPoint {
	rv := objc.SendIfResponds[GTDownloadPoint](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDownloadPoint) Autorelease() GTDownloadPoint {
	rv := objc.SendIfResponds[GTDownloadPoint](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDownloadPoint creates a new GTDownloadPoint instance.
func NewGTDownloadPoint() GTDownloadPoint {
	class := getGTDownloadPointClass()
	rv := objc.SendIfResponds[GTDownloadPoint](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTDownloadPoint) CreateContextDownloadCallback(context *AprArrayHeader, callback VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(callback)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("createContext:downloadCallback:"), context, _block1)
}

func (g GTDownloadPoint) DownloadContext() IGTDownloadContext {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadContext"))
	return GTDownloadContextFromID(objc.ID(rv))
}
func (g GTDownloadPoint) DownloadEvent() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("downloadEvent"))
	return rv
}
func (g GTDownloadPoint) SetDownloadEvent(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDownloadEvent:"), value)
}
func (g GTDownloadPoint) DownloadQueue() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("downloadQueue"))
	return rv
}
func (g GTDownloadPoint) SetDownloadQueue(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDownloadQueue:"), value)
}
func (g GTDownloadPoint) DownloadValue() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("downloadValue"))
	return rv
}
func (g GTDownloadPoint) SetDownloadValue(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDownloadValue:"), value)
}
func (g GTDownloadPoint) WaitEvent() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("waitEvent"))
	return rv
}
func (g GTDownloadPoint) SetWaitEvent(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWaitEvent:"), value)
}
func (g GTDownloadPoint) WaitValue() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("waitValue"))
	return rv
}
func (g GTDownloadPoint) SetWaitValue(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWaitValue:"), value)
}

// CreateContextDownloadCallbackSync is a synchronous wrapper around [GTDownloadPoint.CreateContextDownloadCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTDownloadPoint) CreateContextDownloadCallbackSync(ctx context.Context, context *AprArrayHeader) error {
	done := objcresult.New(func(*struct{}) {})
	g.CreateContextDownloadCallback(context, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
