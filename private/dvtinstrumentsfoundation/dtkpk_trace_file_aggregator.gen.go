// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPKTraceFileAggregator] class.
var (
	_DTKPKTraceFileAggregatorClass     DTKPKTraceFileAggregatorClass
	_DTKPKTraceFileAggregatorClassOnce sync.Once
)

func getDTKPKTraceFileAggregatorClass() DTKPKTraceFileAggregatorClass {
	_DTKPKTraceFileAggregatorClassOnce.Do(func() {
		_DTKPKTraceFileAggregatorClass = DTKPKTraceFileAggregatorClass{class: objc.GetClass("DTKPKTraceFileAggregator")}
	})
	return _DTKPKTraceFileAggregatorClass
}

// GetDTKPKTraceFileAggregatorClass returns the class object for DTKPKTraceFileAggregator.
func GetDTKPKTraceFileAggregatorClass() DTKPKTraceFileAggregatorClass {
	return getDTKPKTraceFileAggregatorClass()
}

type DTKPKTraceFileAggregatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPKTraceFileAggregatorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPKTraceFileAggregatorClass) Alloc() DTKPKTraceFileAggregator {
	rv := objc.SendIfResponds[DTKPKTraceFileAggregator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPKTraceFileAggregator.Pause]
//   - [DTKPKTraceFileAggregator.Resume]
//   - [DTKPKTraceFileAggregator.Start]
//   - [DTKPKTraceFileAggregator.StartKtraceSessionUseExistingOutputFileURL]
//   - [DTKPKTraceFileAggregator.Stop]
//   - [DTKPKTraceFileAggregator.StopKtraceSessionWithError]
//   - [DTKPKTraceFileAggregator.SwapOutCurrentDatastream]
//   - [DTKPKTraceFileAggregator.InitWithConfig]
//   - [DTKPKTraceFileAggregator.DebugDescription]
//   - [DTKPKTraceFileAggregator.Description]
//   - [DTKPKTraceFileAggregator.Hash]
//   - [DTKPKTraceFileAggregator.Superclass]
type DTKPKTraceFileAggregator struct {
	objectivec.Object
}

// DTKPKTraceFileAggregatorFromID constructs a [DTKPKTraceFileAggregator] from an objc.ID.
func DTKPKTraceFileAggregatorFromID(id objc.ID) DTKPKTraceFileAggregator {
	return DTKPKTraceFileAggregator{objectivec.Object{ID: id}}
}

// Ensure DTKPKTraceFileAggregator implements IDTKPKTraceFileAggregator.
var _ IDTKPKTraceFileAggregator = DTKPKTraceFileAggregator{}

// An interface definition for the [DTKPKTraceFileAggregator] class.
//
// # Methods
//
//   - [IDTKPKTraceFileAggregator.Pause]
//   - [IDTKPKTraceFileAggregator.Resume]
//   - [IDTKPKTraceFileAggregator.Start]
//   - [IDTKPKTraceFileAggregator.StartKtraceSessionUseExistingOutputFileURL]
//   - [IDTKPKTraceFileAggregator.Stop]
//   - [IDTKPKTraceFileAggregator.StopKtraceSessionWithError]
//   - [IDTKPKTraceFileAggregator.SwapOutCurrentDatastream]
//   - [IDTKPKTraceFileAggregator.InitWithConfig]
//   - [IDTKPKTraceFileAggregator.DebugDescription]
//   - [IDTKPKTraceFileAggregator.Description]
//   - [IDTKPKTraceFileAggregator.Hash]
//   - [IDTKPKTraceFileAggregator.Superclass]
type IDTKPKTraceFileAggregator interface {
	objectivec.IObject

	// Topic: Methods

	Pause() objectivec.IObject
	Resume() objectivec.IObject
	Start() objectivec.IObject
	StartKtraceSessionUseExistingOutputFileURL(session string, existing bool, url *objc.ID) int32
	Stop() objectivec.IObject
	StopKtraceSessionWithError() (bool, error)
	SwapOutCurrentDatastream(datastream *objc.ID) objectivec.IObject
	InitWithConfig(config objectivec.IObject) DTKPKTraceFileAggregator
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTKPKTraceFileAggregator) Init() DTKPKTraceFileAggregator {
	rv := objc.SendIfResponds[DTKPKTraceFileAggregator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPKTraceFileAggregator) Autorelease() DTKPKTraceFileAggregator {
	rv := objc.SendIfResponds[DTKPKTraceFileAggregator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPKTraceFileAggregator creates a new DTKPKTraceFileAggregator instance.
func NewDTKPKTraceFileAggregator() DTKPKTraceFileAggregator {
	class := getDTKPKTraceFileAggregatorClass()
	rv := objc.SendIfResponds[DTKPKTraceFileAggregator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPKTraceFileAggregatorWithConfig(config objectivec.IObject) DTKPKTraceFileAggregator {
	instance := getDTKPKTraceFileAggregatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPKTraceFileAggregator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return DTKPKTraceFileAggregatorFromID(rv)
}

func (d DTKPKTraceFileAggregator) Pause() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pause"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKTraceFileAggregator) Resume() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("resume"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKTraceFileAggregator) Start() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("start"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKTraceFileAggregator) StartKtraceSessionUseExistingOutputFileURL(session string, existing bool, url *objc.ID) int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("startKtraceSession:useExisting:outputFileURL:"), unsafe.Pointer(unsafe.StringData(session+"\x00")), existing, unsafe.Pointer(url))
	return rv
}
func (d DTKPKTraceFileAggregator) Stop() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("stop"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKTraceFileAggregator) StopKtraceSessionWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("stopKtraceSessionWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("stopKtraceSessionWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DTKPKTraceFileAggregator) SwapOutCurrentDatastream(datastream *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("swapOutCurrentDatastream:"), unsafe.Pointer(datastream))
	return objectivec.Object{ID: rv}
}
func (d DTKPKTraceFileAggregator) InitWithConfig(config objectivec.IObject) DTKPKTraceFileAggregator {
	rv := objc.SendIfResponds[DTKPKTraceFileAggregator](d.ID, objc.Sel("initWithConfig:"), config)
	return rv
}

func (d DTKPKTraceFileAggregator) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPKTraceFileAggregator) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPKTraceFileAggregator) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTKPKTraceFileAggregator) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
