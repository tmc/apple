// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTPMController] class.
var (
	_GTPMControllerClass     GTPMControllerClass
	_GTPMControllerClassOnce sync.Once
)

func getGTPMControllerClass() GTPMControllerClass {
	_GTPMControllerClassOnce.Do(func() {
		_GTPMControllerClass = GTPMControllerClass{class: objc.GetClass("GTPMController")}
	})
	return _GTPMControllerClass
}

// GetGTPMControllerClass returns the class object for GTPMController.
func GetGTPMControllerClass() GTPMControllerClass {
	return getGTPMControllerClass()
}

type GTPMControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTPMControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTPMControllerClass) Alloc() GTPMController {
	rv := objc.SendIfResponds[GTPMController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTPMController._initGTPM]
//   - [GTPMController.ClearStateOccupancy]
//   - [GTPMController.ConnectionToService]
//   - [GTPMController.SetConnectionToService]
//   - [GTPMController.GetStateOccupancy]
//   - [GTPMController.ServiceLaunched]
//   - [GTPMController.SetPerfState]
//   - [GTPMController.TearDown]
//   - [GTPMController.InitWithGPUFamily]
type GTPMController struct {
	objectivec.Object
}

// GTPMControllerFromID constructs a [GTPMController] from an objc.ID.
func GTPMControllerFromID(id objc.ID) GTPMController {
	return GTPMController{objectivec.Object{ID: id}}
}

// Ensure GTPMController implements IGTPMController.
var _ IGTPMController = GTPMController{}

// An interface definition for the [GTPMController] class.
//
// # Methods
//
//   - [IGTPMController._initGTPM]
//   - [IGTPMController.ClearStateOccupancy]
//   - [IGTPMController.ConnectionToService]
//   - [IGTPMController.SetConnectionToService]
//   - [IGTPMController.GetStateOccupancy]
//   - [IGTPMController.ServiceLaunched]
//   - [IGTPMController.SetPerfState]
//   - [IGTPMController.TearDown]
//   - [IGTPMController.InitWithGPUFamily]
type IGTPMController interface {
	objectivec.IObject

	// Topic: Methods

	_initGTPM()
	ClearStateOccupancy()
	ConnectionToService() foundation.NSXPCConnection
	SetConnectionToService(value foundation.NSXPCConnection)
	GetStateOccupancy() float64
	ServiceLaunched() bool
	SetPerfState(state objectivec.IObject)
	TearDown()
	InitWithGPUFamily(gPUFamily objectivec.IObject) GTPMController
}

// Init initializes the instance.
func (g GTPMController) Init() GTPMController {
	rv := objc.SendIfResponds[GTPMController](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTPMController) Autorelease() GTPMController {
	rv := objc.SendIfResponds[GTPMController](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTPMController creates a new GTPMController instance.
func NewGTPMController() GTPMController {
	class := getGTPMControllerClass()
	rv := objc.SendIfResponds[GTPMController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTPMControllerWithGPUFamily(gPUFamily objectivec.IObject) GTPMController {
	instance := getGTPMControllerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGPUFamily:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTPMController{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGPUFamily:"), gPUFamily)
	return GTPMControllerFromID(rv)
}

func (g GTPMController) _initGTPM() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_initGTPM"))
}

// InitGTPM is an exported wrapper for the private method _initGTPM.
func (g GTPMController) InitGTPM() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_initGTPM")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initGTPM"}
		return err
	}
	g._initGTPM()
	return nil
}

// CanInitGTPM reports whether the receiver responds to the private selector _initGTPM.
func (g GTPMController) CanInitGTPM() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_initGTPM"))
}
func (g GTPMController) ClearStateOccupancy() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("clearStateOccupancy"))
}
func (g GTPMController) GetStateOccupancy() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("getStateOccupancy"))
	return rv
}
func (g GTPMController) SetPerfState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPerfState:"), state)
}
func (g GTPMController) TearDown() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("tearDown"))
}
func (g GTPMController) InitWithGPUFamily(gPUFamily objectivec.IObject) GTPMController {
	rv := objc.SendIfResponds[GTPMController](g.ID, objc.Sel("initWithGPUFamily:"), gPUFamily)
	return rv
}

func (_GTPMControllerClass GTPMControllerClass) StateFromWeightedAverage(average float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTPMControllerClass.class), objc.Sel("stateFromWeightedAverage:"), average)
	return objectivec.Object{ID: rv}
}

func (g GTPMController) ConnectionToService() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("connectionToService"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (g GTPMController) SetConnectionToService(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setConnectionToService:"), value)
}
func (g GTPMController) ServiceLaunched() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("serviceLaunched"))
	return rv
}
