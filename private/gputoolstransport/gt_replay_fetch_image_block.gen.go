// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchImageBlock] class.
var (
	_GTReplayFetchImageBlockClass     GTReplayFetchImageBlockClass
	_GTReplayFetchImageBlockClassOnce sync.Once
)

func getGTReplayFetchImageBlockClass() GTReplayFetchImageBlockClass {
	_GTReplayFetchImageBlockClassOnce.Do(func() {
		_GTReplayFetchImageBlockClass = GTReplayFetchImageBlockClass{class: objc.GetClass("GTReplayFetchImageBlock")}
	})
	return _GTReplayFetchImageBlockClass
}

// GetGTReplayFetchImageBlockClass returns the class object for GTReplayFetchImageBlock.
func GetGTReplayFetchImageBlockClass() GTReplayFetchImageBlockClass {
	return getGTReplayFetchImageBlockClass()
}

type GTReplayFetchImageBlockClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchImageBlockClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchImageBlockClass) Alloc() GTReplayFetchImageBlock {
	rv := objc.SendIfResponds[GTReplayFetchImageBlock](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchImageBlock.DispatchUID]
//   - [GTReplayFetchImageBlock.SetDispatchUID]
//   - [GTReplayFetchImageBlock.Index]
//   - [GTReplayFetchImageBlock.SetIndex]
type GTReplayFetchImageBlock struct {
	GTReplayRequest
}

// GTReplayFetchImageBlockFromID constructs a [GTReplayFetchImageBlock] from an objc.ID.
func GTReplayFetchImageBlockFromID(id objc.ID) GTReplayFetchImageBlock {
	return GTReplayFetchImageBlock{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchImageBlock implements IGTReplayFetchImageBlock.
var _ IGTReplayFetchImageBlock = GTReplayFetchImageBlock{}

// An interface definition for the [GTReplayFetchImageBlock] class.
//
// # Methods
//
//   - [IGTReplayFetchImageBlock.DispatchUID]
//   - [IGTReplayFetchImageBlock.SetDispatchUID]
//   - [IGTReplayFetchImageBlock.Index]
//   - [IGTReplayFetchImageBlock.SetIndex]
type IGTReplayFetchImageBlock interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	Index() uint32
	SetIndex(value uint32)
}

// Init initializes the instance.
func (g GTReplayFetchImageBlock) Init() GTReplayFetchImageBlock {
	rv := objc.SendIfResponds[GTReplayFetchImageBlock](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchImageBlock) Autorelease() GTReplayFetchImageBlock {
	rv := objc.SendIfResponds[GTReplayFetchImageBlock](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchImageBlock creates a new GTReplayFetchImageBlock instance.
func NewGTReplayFetchImageBlock() GTReplayFetchImageBlock {
	class := getGTReplayFetchImageBlockClass()
	rv := objc.SendIfResponds[GTReplayFetchImageBlock](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchImageBlockNoRequestID() GTReplayFetchImageBlock {
	instance := getGTReplayFetchImageBlockClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchImageBlockFromID(rv)
}

func NewGTReplayFetchImageBlockWithCoder(coder objectivec.IObject) GTReplayFetchImageBlock {
	instance := getGTReplayFetchImageBlockClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchImageBlockFromID(rv)
}

func (g GTReplayFetchImageBlock) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayFetchImageBlock) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayFetchImageBlock) Index() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("index"))
	return rv
}
func (g GTReplayFetchImageBlock) SetIndex(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndex:"), value)
}
