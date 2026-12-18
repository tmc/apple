// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SparseBundleBackendXPC] class.
var (
	_SparseBundleBackendXPCClass     SparseBundleBackendXPCClass
	_SparseBundleBackendXPCClassOnce sync.Once
)

func getSparseBundleBackendXPCClass() SparseBundleBackendXPCClass {
	_SparseBundleBackendXPCClassOnce.Do(func() {
		_SparseBundleBackendXPCClass = SparseBundleBackendXPCClass{class: objc.GetClass("SparseBundleBackendXPC")}
	})
	return _SparseBundleBackendXPCClass
}

// GetSparseBundleBackendXPCClass returns the class object for SparseBundleBackendXPC.
func GetSparseBundleBackendXPCClass() SparseBundleBackendXPCClass {
	return getSparseBundleBackendXPCClass()
}

type SparseBundleBackendXPCClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SparseBundleBackendXPCClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SparseBundleBackendXPCClass) Alloc() SparseBundleBackendXPC {
	rv := objc.SendIfResponds[SparseBundleBackendXPC](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SparseBundleBackendXPC.InitWithURLFileOpenFlags]
//   - [SparseBundleBackendXPC.InitWithURLFileOpenFlagsBandSize]
type SparseBundleBackendXPC struct {
	BackendXPC
}

// SparseBundleBackendXPCFromID constructs a [SparseBundleBackendXPC] from an objc.ID.
func SparseBundleBackendXPCFromID(id objc.ID) SparseBundleBackendXPC {
	return SparseBundleBackendXPC{BackendXPC: BackendXPCFromID(id)}
}

// Ensure SparseBundleBackendXPC implements ISparseBundleBackendXPC.
var _ ISparseBundleBackendXPC = SparseBundleBackendXPC{}

// An interface definition for the [SparseBundleBackendXPC] class.
//
// # Methods
//
//   - [ISparseBundleBackendXPC.InitWithURLFileOpenFlags]
//   - [ISparseBundleBackendXPC.InitWithURLFileOpenFlagsBandSize]
type ISparseBundleBackendXPC interface {
	IBackendXPC

	// Topic: Methods

	InitWithURLFileOpenFlags(url foundation.NSURL, flags int32) SparseBundleBackendXPC
	InitWithURLFileOpenFlagsBandSize(url foundation.NSURL, flags int32, size uint64) SparseBundleBackendXPC
}

// Init initializes the instance.
func (s SparseBundleBackendXPC) Init() SparseBundleBackendXPC {
	rv := objc.SendIfResponds[SparseBundleBackendXPC](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SparseBundleBackendXPC) Autorelease() SparseBundleBackendXPC {
	rv := objc.SendIfResponds[SparseBundleBackendXPC](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSparseBundleBackendXPC creates a new SparseBundleBackendXPC instance.
func NewSparseBundleBackendXPC() SparseBundleBackendXPC {
	class := getSparseBundleBackendXPCClass()
	rv := objc.SendIfResponds[SparseBundleBackendXPC](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSparseBundleBackendXPCWithCoder(coder objectivec.IObject) SparseBundleBackendXPC {
	instance := getSparseBundleBackendXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SparseBundleBackendXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SparseBundleBackendXPCFromID(rv)
}

func NewSparseBundleBackendXPCWithURLFileOpenFlags(url foundation.NSURL, flags int32) SparseBundleBackendXPC {
	instance := getSparseBundleBackendXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:fileOpenFlags:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SparseBundleBackendXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:fileOpenFlags:"), url, flags)
	return SparseBundleBackendXPCFromID(rv)
}

func NewSparseBundleBackendXPCWithURLFileOpenFlagsBandSize(url foundation.NSURL, flags int32, size uint64) SparseBundleBackendXPC {
	instance := getSparseBundleBackendXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:fileOpenFlags:bandSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SparseBundleBackendXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:fileOpenFlags:bandSize:"), url, flags, size)
	return SparseBundleBackendXPCFromID(rv)
}

func (s SparseBundleBackendXPC) InitWithURLFileOpenFlags(url foundation.NSURL, flags int32) SparseBundleBackendXPC {
	rv := objc.SendIfResponds[SparseBundleBackendXPC](s.ID, objc.Sel("initWithURL:fileOpenFlags:"), url, flags)
	return rv
}
func (s SparseBundleBackendXPC) InitWithURLFileOpenFlagsBandSize(url foundation.NSURL, flags int32, size uint64) SparseBundleBackendXPC {
	rv := objc.SendIfResponds[SparseBundleBackendXPC](s.ID, objc.Sel("initWithURL:fileOpenFlags:bandSize:"), url, flags, size)
	return rv
}

func (_SparseBundleBackendXPCClass SparseBundleBackendXPCClass) IsSparseBundleWithURL(url foundation.NSURL) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SparseBundleBackendXPCClass.class), objc.Sel("isSparseBundleWithURL:"), url)
	return rv
}
