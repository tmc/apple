// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayQueryResourceUsage] class.
var (
	_GTReplayQueryResourceUsageClass     GTReplayQueryResourceUsageClass
	_GTReplayQueryResourceUsageClassOnce sync.Once
)

func getGTReplayQueryResourceUsageClass() GTReplayQueryResourceUsageClass {
	_GTReplayQueryResourceUsageClassOnce.Do(func() {
		_GTReplayQueryResourceUsageClass = GTReplayQueryResourceUsageClass{class: objc.GetClass("GTReplayQueryResourceUsage")}
	})
	return _GTReplayQueryResourceUsageClass
}

// GetGTReplayQueryResourceUsageClass returns the class object for GTReplayQueryResourceUsage.
func GetGTReplayQueryResourceUsageClass() GTReplayQueryResourceUsageClass {
	return getGTReplayQueryResourceUsageClass()
}

type GTReplayQueryResourceUsageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayQueryResourceUsageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayQueryResourceUsageClass) Alloc() GTReplayQueryResourceUsage {
	rv := objc.SendIfResponds[GTReplayQueryResourceUsage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayQueryResourceUsage.DispatchUID]
//   - [GTReplayQueryResourceUsage.SetDispatchUID]
type GTReplayQueryResourceUsage struct {
	GTReplayRequest
}

// GTReplayQueryResourceUsageFromID constructs a [GTReplayQueryResourceUsage] from an objc.ID.
func GTReplayQueryResourceUsageFromID(id objc.ID) GTReplayQueryResourceUsage {
	return GTReplayQueryResourceUsage{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayQueryResourceUsage implements IGTReplayQueryResourceUsage.
var _ IGTReplayQueryResourceUsage = GTReplayQueryResourceUsage{}

// An interface definition for the [GTReplayQueryResourceUsage] class.
//
// # Methods
//
//   - [IGTReplayQueryResourceUsage.DispatchUID]
//   - [IGTReplayQueryResourceUsage.SetDispatchUID]
type IGTReplayQueryResourceUsage interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GTReplayQueryResourceUsage) Init() GTReplayQueryResourceUsage {
	rv := objc.SendIfResponds[GTReplayQueryResourceUsage](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayQueryResourceUsage) Autorelease() GTReplayQueryResourceUsage {
	rv := objc.SendIfResponds[GTReplayQueryResourceUsage](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayQueryResourceUsage creates a new GTReplayQueryResourceUsage instance.
func NewGTReplayQueryResourceUsage() GTReplayQueryResourceUsage {
	class := getGTReplayQueryResourceUsageClass()
	rv := objc.SendIfResponds[GTReplayQueryResourceUsage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayQueryResourceUsageNoRequestID() GTReplayQueryResourceUsage {
	instance := getGTReplayQueryResourceUsageClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayQueryResourceUsageFromID(rv)
}

func NewGTReplayQueryResourceUsageWithCoder(coder objectivec.IObject) GTReplayQueryResourceUsage {
	instance := getGTReplayQueryResourceUsageClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayQueryResourceUsageFromID(rv)
}

func (g GTReplayQueryResourceUsage) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayQueryResourceUsage) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
