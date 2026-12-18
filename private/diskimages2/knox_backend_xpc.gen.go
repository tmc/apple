// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KNOXBackendXPC] class.
var (
	_KNOXBackendXPCClass     KNOXBackendXPCClass
	_KNOXBackendXPCClassOnce sync.Once
)

func getKNOXBackendXPCClass() KNOXBackendXPCClass {
	_KNOXBackendXPCClassOnce.Do(func() {
		_KNOXBackendXPCClass = KNOXBackendXPCClass{class: objc.GetClass("KNOXBackendXPC")}
	})
	return _KNOXBackendXPCClass
}

// GetKNOXBackendXPCClass returns the class object for KNOXBackendXPC.
func GetKNOXBackendXPCClass() KNOXBackendXPCClass {
	return getKNOXBackendXPCClass()
}

type KNOXBackendXPCClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KNOXBackendXPCClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KNOXBackendXPCClass) Alloc() KNOXBackendXPC {
	rv := objc.SendIfResponds[KNOXBackendXPC](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [KNOXBackendXPC.URL]
//   - [KNOXBackendXPC.SetURL]
//   - [KNOXBackendXPC.InitWithURLKey]
type KNOXBackendXPC struct {
	BackendXPC
}

// KNOXBackendXPCFromID constructs a [KNOXBackendXPC] from an objc.ID.
func KNOXBackendXPCFromID(id objc.ID) KNOXBackendXPC {
	return KNOXBackendXPC{BackendXPC: BackendXPCFromID(id)}
}

// Ensure KNOXBackendXPC implements IKNOXBackendXPC.
var _ IKNOXBackendXPC = KNOXBackendXPC{}

// An interface definition for the [KNOXBackendXPC] class.
//
// # Methods
//
//   - [IKNOXBackendXPC.URL]
//   - [IKNOXBackendXPC.SetURL]
//   - [IKNOXBackendXPC.InitWithURLKey]
type IKNOXBackendXPC interface {
	IBackendXPC

	// Topic: Methods

	URL() IDIURL
	SetURL(value IDIURL)
	InitWithURLKey(url foundation.NSURL, key unsafe.Pointer) KNOXBackendXPC
}

// Init initializes the instance.
func (k KNOXBackendXPC) Init() KNOXBackendXPC {
	rv := objc.SendIfResponds[KNOXBackendXPC](k.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KNOXBackendXPC) Autorelease() KNOXBackendXPC {
	rv := objc.SendIfResponds[KNOXBackendXPC](k.ID, objc.Sel("autorelease"))
	return rv
}

// NewKNOXBackendXPC creates a new KNOXBackendXPC instance.
func NewKNOXBackendXPC() KNOXBackendXPC {
	class := getKNOXBackendXPCClass()
	rv := objc.SendIfResponds[KNOXBackendXPC](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewKNOXBackendXPCWithCoder(coder objectivec.IObject) KNOXBackendXPC {
	instance := getKNOXBackendXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return KNOXBackendXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return KNOXBackendXPCFromID(rv)
}

func NewKNOXBackendXPCWithURLKey(url foundation.NSURL, key unsafe.Pointer) KNOXBackendXPC {
	instance := getKNOXBackendXPCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:key:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return KNOXBackendXPC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:key:"), url, key)
	return KNOXBackendXPCFromID(rv)
}

func (k KNOXBackendXPC) InitWithURLKey(url foundation.NSURL, key unsafe.Pointer) KNOXBackendXPC {
	rv := objc.SendIfResponds[KNOXBackendXPC](k.ID, objc.Sel("initWithURL:key:"), url, key)
	return rv
}

func (k KNOXBackendXPC) URL() IDIURL {
	rv := objc.SendIfResponds[objc.ID](k.ID, objc.Sel("URL"))
	return DIURLFromID(objc.ID(rv))
}
func (k KNOXBackendXPC) SetURL(value IDIURL) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("setURL:"), value)
}
