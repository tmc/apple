// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GKDTDaemonInterface] class.
var (
	_GKDTDaemonInterfaceClass     GKDTDaemonInterfaceClass
	_GKDTDaemonInterfaceClassOnce sync.Once
)

func getGKDTDaemonInterfaceClass() GKDTDaemonInterfaceClass {
	_GKDTDaemonInterfaceClassOnce.Do(func() {
		_GKDTDaemonInterfaceClass = GKDTDaemonInterfaceClass{class: objc.GetClass("GKDTDaemonInterface")}
	})
	return _GKDTDaemonInterfaceClass
}

// GetGKDTDaemonInterfaceClass returns the class object for GKDTDaemonInterface.
func GetGKDTDaemonInterfaceClass() GKDTDaemonInterfaceClass {
	return getGKDTDaemonInterfaceClass()
}

type GKDTDaemonInterfaceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GKDTDaemonInterfaceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GKDTDaemonInterfaceClass) Alloc() GKDTDaemonInterface {
	rv := objc.SendIfResponds[GKDTDaemonInterface](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GKDTDaemonInterface struct {
	foundation.NSXPCInterface
}

// GKDTDaemonInterfaceFromID constructs a [GKDTDaemonInterface] from an objc.ID.
func GKDTDaemonInterfaceFromID(id objc.ID) GKDTDaemonInterface {
	return GKDTDaemonInterface{NSXPCInterface: foundation.NSXPCInterfaceFromID(id)}
}

// Ensure GKDTDaemonInterface implements IGKDTDaemonInterface.
var _ IGKDTDaemonInterface = GKDTDaemonInterface{}

// An interface definition for the [GKDTDaemonInterface] class.
type IGKDTDaemonInterface interface {
	foundation.INSXPCInterface
}

// Init initializes the instance.
func (g GKDTDaemonInterface) Init() GKDTDaemonInterface {
	rv := objc.SendIfResponds[GKDTDaemonInterface](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GKDTDaemonInterface) Autorelease() GKDTDaemonInterface {
	rv := objc.SendIfResponds[GKDTDaemonInterface](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGKDTDaemonInterface creates a new GKDTDaemonInterface instance.
func NewGKDTDaemonInterface() GKDTDaemonInterface {
	class := getGKDTDaemonInterfaceClass()
	rv := objc.SendIfResponds[GKDTDaemonInterface](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GKDTDaemonInterfaceClass GKDTDaemonInterfaceClass) Interface() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GKDTDaemonInterfaceClass.class), objc.Sel("interface"))
	return objectivec.Object{ID: rv}
}
