// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchIntoTexture] class.
var (
	_GTReplayFetchIntoTextureClass     GTReplayFetchIntoTextureClass
	_GTReplayFetchIntoTextureClassOnce sync.Once
)

func getGTReplayFetchIntoTextureClass() GTReplayFetchIntoTextureClass {
	_GTReplayFetchIntoTextureClassOnce.Do(func() {
		_GTReplayFetchIntoTextureClass = GTReplayFetchIntoTextureClass{class: objc.GetClass("GTReplayFetchIntoTexture")}
	})
	return _GTReplayFetchIntoTextureClass
}

// GetGTReplayFetchIntoTextureClass returns the class object for GTReplayFetchIntoTexture.
func GetGTReplayFetchIntoTextureClass() GTReplayFetchIntoTextureClass {
	return getGTReplayFetchIntoTextureClass()
}

type GTReplayFetchIntoTextureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchIntoTextureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchIntoTextureClass) Alloc() GTReplayFetchIntoTexture {
	rv := objc.SendIfResponds[GTReplayFetchIntoTexture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchIntoTexture.Depth]
//   - [GTReplayFetchIntoTexture.SetDepth]
//   - [GTReplayFetchIntoTexture.Level]
//   - [GTReplayFetchIntoTexture.SetLevel]
//   - [GTReplayFetchIntoTexture.Plane]
//   - [GTReplayFetchIntoTexture.SetPlane]
//   - [GTReplayFetchIntoTexture.ResolveMultisampleTexture]
//   - [GTReplayFetchIntoTexture.SetResolveMultisampleTexture]
//   - [GTReplayFetchIntoTexture.Slice]
//   - [GTReplayFetchIntoTexture.SetSlice]
//   - [GTReplayFetchIntoTexture.StreamRef]
//   - [GTReplayFetchIntoTexture.SetStreamRef]
type GTReplayFetchIntoTexture struct {
	GTReplayFetchInto
}

// GTReplayFetchIntoTextureFromID constructs a [GTReplayFetchIntoTexture] from an objc.ID.
func GTReplayFetchIntoTextureFromID(id objc.ID) GTReplayFetchIntoTexture {
	return GTReplayFetchIntoTexture{GTReplayFetchInto: GTReplayFetchIntoFromID(id)}
}

// Ensure GTReplayFetchIntoTexture implements IGTReplayFetchIntoTexture.
var _ IGTReplayFetchIntoTexture = GTReplayFetchIntoTexture{}

// An interface definition for the [GTReplayFetchIntoTexture] class.
//
// # Methods
//
//   - [IGTReplayFetchIntoTexture.Depth]
//   - [IGTReplayFetchIntoTexture.SetDepth]
//   - [IGTReplayFetchIntoTexture.Level]
//   - [IGTReplayFetchIntoTexture.SetLevel]
//   - [IGTReplayFetchIntoTexture.Plane]
//   - [IGTReplayFetchIntoTexture.SetPlane]
//   - [IGTReplayFetchIntoTexture.ResolveMultisampleTexture]
//   - [IGTReplayFetchIntoTexture.SetResolveMultisampleTexture]
//   - [IGTReplayFetchIntoTexture.Slice]
//   - [IGTReplayFetchIntoTexture.SetSlice]
//   - [IGTReplayFetchIntoTexture.StreamRef]
//   - [IGTReplayFetchIntoTexture.SetStreamRef]
type IGTReplayFetchIntoTexture interface {
	IGTReplayFetchInto

	// Topic: Methods

	Depth() uint32
	SetDepth(value uint32)
	Level() uint32
	SetLevel(value uint32)
	Plane() uint32
	SetPlane(value uint32)
	ResolveMultisampleTexture() bool
	SetResolveMultisampleTexture(value bool)
	Slice() uint32
	SetSlice(value uint32)
	StreamRef() uint64
	SetStreamRef(value uint64)
}

// Init initializes the instance.
func (g GTReplayFetchIntoTexture) Init() GTReplayFetchIntoTexture {
	rv := objc.SendIfResponds[GTReplayFetchIntoTexture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchIntoTexture) Autorelease() GTReplayFetchIntoTexture {
	rv := objc.SendIfResponds[GTReplayFetchIntoTexture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchIntoTexture creates a new GTReplayFetchIntoTexture instance.
func NewGTReplayFetchIntoTexture() GTReplayFetchIntoTexture {
	class := getGTReplayFetchIntoTextureClass()
	rv := objc.SendIfResponds[GTReplayFetchIntoTexture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchIntoTextureNoRequestID() GTReplayFetchIntoTexture {
	instance := getGTReplayFetchIntoTextureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchIntoTexture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchIntoTextureFromID(rv)
}

func NewGTReplayFetchIntoTextureWithCoder(coder objectivec.IObject) GTReplayFetchIntoTexture {
	instance := getGTReplayFetchIntoTextureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchIntoTexture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchIntoTextureFromID(rv)
}

func (g GTReplayFetchIntoTexture) Depth() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("depth"))
	return rv
}
func (g GTReplayFetchIntoTexture) SetDepth(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepth:"), value)
}
func (g GTReplayFetchIntoTexture) Level() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("level"))
	return rv
}
func (g GTReplayFetchIntoTexture) SetLevel(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLevel:"), value)
}
func (g GTReplayFetchIntoTexture) Plane() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("plane"))
	return rv
}
func (g GTReplayFetchIntoTexture) SetPlane(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPlane:"), value)
}
func (g GTReplayFetchIntoTexture) ResolveMultisampleTexture() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("resolveMultisampleTexture"))
	return rv
}
func (g GTReplayFetchIntoTexture) SetResolveMultisampleTexture(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResolveMultisampleTexture:"), value)
}
func (g GTReplayFetchIntoTexture) Slice() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("slice"))
	return rv
}
func (g GTReplayFetchIntoTexture) SetSlice(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSlice:"), value)
}
func (g GTReplayFetchIntoTexture) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayFetchIntoTexture) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
