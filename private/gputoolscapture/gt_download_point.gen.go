// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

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
//   - [GTDownloadPoint.CreateContext]
//   - [GTDownloadPoint.DownloadContext]
//   - [GTDownloadPoint.DownloadValue]
//   - [GTDownloadPoint.SetDownloadValue]
//   - [GTDownloadPoint.DownloadEvent]
//   - [GTDownloadPoint.SetDownloadEvent]
//   - [GTDownloadPoint.DownloadQueue]
//   - [GTDownloadPoint.SetDownloadQueue]
//   - [GTDownloadPoint.WaitValue]
//   - [GTDownloadPoint.SetWaitValue]
//   - [GTDownloadPoint.WaitEvent]
//   - [GTDownloadPoint.SetWaitEvent]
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
//   - [IGTDownloadPoint.CreateContext]
//   - [IGTDownloadPoint.DownloadContext]
//   - [IGTDownloadPoint.DownloadValue]
//   - [IGTDownloadPoint.SetDownloadValue]
//   - [IGTDownloadPoint.DownloadEvent]
//   - [IGTDownloadPoint.SetDownloadEvent]
//   - [IGTDownloadPoint.DownloadQueue]
//   - [IGTDownloadPoint.SetDownloadQueue]
//   - [IGTDownloadPoint.WaitValue]
//   - [IGTDownloadPoint.SetWaitValue]
//   - [IGTDownloadPoint.WaitEvent]
//   - [IGTDownloadPoint.SetWaitEvent]
type IGTDownloadPoint interface {
	objectivec.IObject

	// Topic: Methods

	CreateContext(context *AprArrayHeader)
	DownloadContext() IGTDownloadContext
	DownloadValue() uint64
	SetDownloadValue(value uint64)
	DownloadEvent() objectivec.IObject
	SetDownloadEvent(value objectivec.IObject)
	DownloadQueue() objectivec.IObject
	SetDownloadQueue(value objectivec.IObject)
	WaitValue() uint64
	SetWaitValue(value uint64)
	WaitEvent() objectivec.IObject
	SetWaitEvent(value objectivec.IObject)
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

func (g GTDownloadPoint) CreateContext(context *AprArrayHeader) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("createContext:"), context)
}

func (g GTDownloadPoint) DownloadContext() IGTDownloadContext {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadContext"))
	return GTDownloadContextFromID(objc.ID(rv))
}
func (g GTDownloadPoint) DownloadValue() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("downloadValue"))
	return rv
}
func (g GTDownloadPoint) SetDownloadValue(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDownloadValue:"), value)
}
func (g GTDownloadPoint) DownloadEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadEvent"))
	return objectivec.Object{ID: rv}
}
func (g GTDownloadPoint) SetDownloadEvent(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDownloadEvent:"), value)
}
func (g GTDownloadPoint) DownloadQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("downloadQueue"))
	return objectivec.Object{ID: rv}
}
func (g GTDownloadPoint) SetDownloadQueue(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDownloadQueue:"), value)
}
func (g GTDownloadPoint) WaitValue() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("waitValue"))
	return rv
}
func (g GTDownloadPoint) SetWaitValue(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWaitValue:"), value)
}
func (g GTDownloadPoint) WaitEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("waitEvent"))
	return objectivec.Object{ID: rv}
}
func (g GTDownloadPoint) SetWaitEvent(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWaitEvent:"), value)
}
