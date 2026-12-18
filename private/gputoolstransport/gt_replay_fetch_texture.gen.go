// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchTexture] class.
var (
	_GTReplayFetchTextureClass     GTReplayFetchTextureClass
	_GTReplayFetchTextureClassOnce sync.Once
)

func getGTReplayFetchTextureClass() GTReplayFetchTextureClass {
	_GTReplayFetchTextureClassOnce.Do(func() {
		_GTReplayFetchTextureClass = GTReplayFetchTextureClass{class: objc.GetClass("GTReplayFetchTexture")}
	})
	return _GTReplayFetchTextureClass
}

// GetGTReplayFetchTextureClass returns the class object for GTReplayFetchTexture.
func GetGTReplayFetchTextureClass() GTReplayFetchTextureClass {
	return getGTReplayFetchTextureClass()
}

type GTReplayFetchTextureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchTextureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchTextureClass) Alloc() GTReplayFetchTexture {
	rv := objc.SendIfResponds[GTReplayFetchTexture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchTexture.Depth]
//   - [GTReplayFetchTexture.SetDepth]
//   - [GTReplayFetchTexture.Level]
//   - [GTReplayFetchTexture.SetLevel]
//   - [GTReplayFetchTexture.Plane]
//   - [GTReplayFetchTexture.SetPlane]
//   - [GTReplayFetchTexture.Region]
//   - [GTReplayFetchTexture.SetRegion]
//   - [GTReplayFetchTexture.ResolveMultisampleTexture]
//   - [GTReplayFetchTexture.SetResolveMultisampleTexture]
//   - [GTReplayFetchTexture.Size]
//   - [GTReplayFetchTexture.SetSize]
//   - [GTReplayFetchTexture.Slice]
//   - [GTReplayFetchTexture.SetSlice]
//   - [GTReplayFetchTexture.StreamRef]
//   - [GTReplayFetchTexture.SetStreamRef]
type GTReplayFetchTexture struct {
	GTReplayRequest
}

// GTReplayFetchTextureFromID constructs a [GTReplayFetchTexture] from an objc.ID.
func GTReplayFetchTextureFromID(id objc.ID) GTReplayFetchTexture {
	return GTReplayFetchTexture{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchTexture implements IGTReplayFetchTexture.
var _ IGTReplayFetchTexture = GTReplayFetchTexture{}

// An interface definition for the [GTReplayFetchTexture] class.
//
// # Methods
//
//   - [IGTReplayFetchTexture.Depth]
//   - [IGTReplayFetchTexture.SetDepth]
//   - [IGTReplayFetchTexture.Level]
//   - [IGTReplayFetchTexture.SetLevel]
//   - [IGTReplayFetchTexture.Plane]
//   - [IGTReplayFetchTexture.SetPlane]
//   - [IGTReplayFetchTexture.Region]
//   - [IGTReplayFetchTexture.SetRegion]
//   - [IGTReplayFetchTexture.ResolveMultisampleTexture]
//   - [IGTReplayFetchTexture.SetResolveMultisampleTexture]
//   - [IGTReplayFetchTexture.Size]
//   - [IGTReplayFetchTexture.SetSize]
//   - [IGTReplayFetchTexture.Slice]
//   - [IGTReplayFetchTexture.SetSlice]
//   - [IGTReplayFetchTexture.StreamRef]
//   - [IGTReplayFetchTexture.SetStreamRef]
type IGTReplayFetchTexture interface {
	IGTReplayRequest

	// Topic: Methods

	Depth() uint32
	SetDepth(value uint32)
	Level() uint32
	SetLevel(value uint32)
	Plane() uint32
	SetPlane(value uint32)
	Region() GTRegion
	SetRegion(value GTRegion)
	ResolveMultisampleTexture() bool
	SetResolveMultisampleTexture(value bool)
	Size() GTSize
	SetSize(value GTSize)
	Slice() uint32
	SetSlice(value uint32)
	StreamRef() uint64
	SetStreamRef(value uint64)
}

// Init initializes the instance.
func (g GTReplayFetchTexture) Init() GTReplayFetchTexture {
	rv := objc.SendIfResponds[GTReplayFetchTexture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchTexture) Autorelease() GTReplayFetchTexture {
	rv := objc.SendIfResponds[GTReplayFetchTexture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchTexture creates a new GTReplayFetchTexture instance.
func NewGTReplayFetchTexture() GTReplayFetchTexture {
	class := getGTReplayFetchTextureClass()
	rv := objc.SendIfResponds[GTReplayFetchTexture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchTextureNoRequestID() GTReplayFetchTexture {
	instance := getGTReplayFetchTextureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchTexture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchTextureFromID(rv)
}

func NewGTReplayFetchTextureWithCoder(coder objectivec.IObject) GTReplayFetchTexture {
	instance := getGTReplayFetchTextureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchTexture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchTextureFromID(rv)
}

func (g GTReplayFetchTexture) Depth() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("depth"))
	return rv
}
func (g GTReplayFetchTexture) SetDepth(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepth:"), value)
}
func (g GTReplayFetchTexture) Level() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("level"))
	return rv
}
func (g GTReplayFetchTexture) SetLevel(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLevel:"), value)
}
func (g GTReplayFetchTexture) Plane() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("plane"))
	return rv
}
func (g GTReplayFetchTexture) SetPlane(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPlane:"), value)
}
func (g GTReplayFetchTexture) Region() GTRegion {
	rv := objc.SendIfResponds[GTRegion](g.ID, objc.Sel("region"))
	return GTRegion(rv)
}
func (g GTReplayFetchTexture) SetRegion(value GTRegion) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRegion:"), value)
}
func (g GTReplayFetchTexture) ResolveMultisampleTexture() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("resolveMultisampleTexture"))
	return rv
}
func (g GTReplayFetchTexture) SetResolveMultisampleTexture(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResolveMultisampleTexture:"), value)
}
func (g GTReplayFetchTexture) Size() GTSize {
	rv := objc.SendIfResponds[GTSize](g.ID, objc.Sel("size"))
	return GTSize(rv)
}
func (g GTReplayFetchTexture) SetSize(value GTSize) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSize:"), value)
}
func (g GTReplayFetchTexture) Slice() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("slice"))
	return rv
}
func (g GTReplayFetchTexture) SetSlice(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSlice:"), value)
}
func (g GTReplayFetchTexture) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayFetchTexture) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
