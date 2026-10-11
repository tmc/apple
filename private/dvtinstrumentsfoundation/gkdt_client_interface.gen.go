// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GKDTClientInterface] class.
var (
	_GKDTClientInterfaceClass     GKDTClientInterfaceClass
	_GKDTClientInterfaceClassOnce sync.Once
)

func getGKDTClientInterfaceClass() GKDTClientInterfaceClass {
	_GKDTClientInterfaceClassOnce.Do(func() {
		_GKDTClientInterfaceClass = GKDTClientInterfaceClass{class: objc.GetClass("GKDTClientInterface")}
	})
	return _GKDTClientInterfaceClass
}

// GetGKDTClientInterfaceClass returns the class object for GKDTClientInterface.
func GetGKDTClientInterfaceClass() GKDTClientInterfaceClass {
	return getGKDTClientInterfaceClass()
}

type GKDTClientInterfaceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GKDTClientInterfaceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GKDTClientInterfaceClass) Alloc() GKDTClientInterface {
	rv := objc.SendIfResponds[GKDTClientInterface](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GKDTClientInterface struct {
	foundation.NSXPCInterface
}

// GKDTClientInterfaceFromID constructs a [GKDTClientInterface] from an objc.ID.
func GKDTClientInterfaceFromID(id objc.ID) GKDTClientInterface {
	return GKDTClientInterface{NSXPCInterface: foundation.NSXPCInterfaceFromID(id)}
}

// Ensure GKDTClientInterface implements IGKDTClientInterface.
var _ IGKDTClientInterface = GKDTClientInterface{}

// An interface definition for the [GKDTClientInterface] class.
type IGKDTClientInterface interface {
	foundation.INSXPCInterface
}

// Init initializes the instance.
func (g GKDTClientInterface) Init() GKDTClientInterface {
	rv := objc.SendIfResponds[GKDTClientInterface](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GKDTClientInterface) Autorelease() GKDTClientInterface {
	rv := objc.SendIfResponds[GKDTClientInterface](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGKDTClientInterface creates a new GKDTClientInterface instance.
func NewGKDTClientInterface() GKDTClientInterface {
	class := getGKDTClientInterfaceClass()
	rv := objc.SendIfResponds[GKDTClientInterface](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GKDTClientInterfaceClass GKDTClientInterfaceClass) Interface() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GKDTClientInterfaceClass.class), objc.Sel("interface"))
	return objectivec.Object{ID: rv}
}
