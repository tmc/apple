// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [EspressoNetwork] class.
var (
	_EspressoNetworkClass     EspressoNetworkClass
	_EspressoNetworkClassOnce sync.Once
)

func getEspressoNetworkClass() EspressoNetworkClass {
	_EspressoNetworkClassOnce.Do(func() {
		_EspressoNetworkClass = EspressoNetworkClass{class: objc.GetClass("EspressoNetwork")}
	})
	return _EspressoNetworkClass
}

// GetEspressoNetworkClass returns the class object for EspressoNetwork.
func GetEspressoNetworkClass() EspressoNetworkClass {
	return getEspressoNetworkClass()
}

type EspressoNetworkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec EspressoNetworkClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec EspressoNetworkClass) Alloc() EspressoNetwork {
	rv := objc.SendIfResponds[EspressoNetwork](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [EspressoNetwork.Ctx]
//   - [EspressoNetwork.Layers_size]
//   - [EspressoNetwork.Wipe_layers_blobs]
//   - [EspressoNetwork.InitWithJSFileBinSerializerIdContextComputePath]
//   - [EspressoNetwork.InitWithJSFileContextComputePath]
type EspressoNetwork struct {
	objectivec.Object
}

// EspressoNetworkFromID constructs a [EspressoNetwork] from an objc.ID.
func EspressoNetworkFromID(id objc.ID) EspressoNetwork {
	return EspressoNetwork{objectivec.Object{ID: id}}
}

// Ensure EspressoNetwork implements IEspressoNetwork.
var _ IEspressoNetwork = EspressoNetwork{}

// An interface definition for the [EspressoNetwork] class.
//
// # Methods
//
//   - [IEspressoNetwork.Ctx]
//   - [IEspressoNetwork.Layers_size]
//   - [IEspressoNetwork.Wipe_layers_blobs]
//   - [IEspressoNetwork.InitWithJSFileBinSerializerIdContextComputePath]
//   - [IEspressoNetwork.InitWithJSFileContextComputePath]
type IEspressoNetwork interface {
	objectivec.IObject

	// Topic: Methods

	Ctx() IEspressoContext
	Layers_size() uint64
	Wipe_layers_blobs()
	InitWithJSFileBinSerializerIdContextComputePath(jSFile string, id string, context objectivec.IObject, path int32) EspressoNetwork
	InitWithJSFileContextComputePath(jSFile string, context objectivec.IObject, path int32) EspressoNetwork
}

// Init initializes the instance.
func (e EspressoNetwork) Init() EspressoNetwork {
	rv := objc.SendIfResponds[EspressoNetwork](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e EspressoNetwork) Autorelease() EspressoNetwork {
	rv := objc.SendIfResponds[EspressoNetwork](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewEspressoNetwork creates a new EspressoNetwork instance.
func NewEspressoNetwork() EspressoNetwork {
	class := getEspressoNetworkClass()
	rv := objc.SendIfResponds[EspressoNetwork](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewEspressoNetworkWithJSFileBinSerializerIdContextComputePath(jSFile string, id string, context objectivec.IObject, path int32) EspressoNetwork {
	instance := getEspressoNetworkClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithJSFile:binSerializerId:context:computePath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return EspressoNetwork{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithJSFile:binSerializerId:context:computePath:"), unsafe.Pointer(unsafe.StringData(jSFile+"\x00")), unsafe.Pointer(unsafe.StringData(id+"\x00")), context, path)
	return EspressoNetworkFromID(rv)
}

func NewEspressoNetworkWithJSFileContextComputePath(jSFile string, context objectivec.IObject, path int32) EspressoNetwork {
	instance := getEspressoNetworkClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithJSFile:context:computePath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return EspressoNetwork{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithJSFile:context:computePath:"), unsafe.Pointer(unsafe.StringData(jSFile+"\x00")), context, path)
	return EspressoNetworkFromID(rv)
}

func (e EspressoNetwork) Wipe_layers_blobs() {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("wipe_layers_blobs"))
}
func (e EspressoNetwork) InitWithJSFileBinSerializerIdContextComputePath(jSFile string, id string, context objectivec.IObject, path int32) EspressoNetwork {
	rv := objc.SendIfResponds[EspressoNetwork](e.ID, objc.Sel("initWithJSFile:binSerializerId:context:computePath:"), unsafe.Pointer(unsafe.StringData(jSFile+"\x00")), unsafe.Pointer(unsafe.StringData(id+"\x00")), context, path)
	return rv
}
func (e EspressoNetwork) InitWithJSFileContextComputePath(jSFile string, context objectivec.IObject, path int32) EspressoNetwork {
	rv := objc.SendIfResponds[EspressoNetwork](e.ID, objc.Sel("initWithJSFile:context:computePath:"), unsafe.Pointer(unsafe.StringData(jSFile+"\x00")), context, path)
	return rv
}

func (e EspressoNetwork) Ctx() IEspressoContext {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("ctx"))
	return EspressoContextFromID(objc.ID(rv))
}
func (e EspressoNetwork) Layers_size() uint64 {
	rv := objc.SendIfResponds[uint64](e.ID, objc.Sel("layers_size"))
	return rv
}
