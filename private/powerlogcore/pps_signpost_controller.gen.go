// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSSignpostController] class.
var (
	_PPSSignpostControllerClass     PPSSignpostControllerClass
	_PPSSignpostControllerClassOnce sync.Once
)

func getPPSSignpostControllerClass() PPSSignpostControllerClass {
	_PPSSignpostControllerClassOnce.Do(func() {
		_PPSSignpostControllerClass = PPSSignpostControllerClass{class: objc.GetClass("PPSSignpostController")}
	})
	return _PPSSignpostControllerClass
}

// GetPPSSignpostControllerClass returns the class object for PPSSignpostController.
func GetPPSSignpostControllerClass() PPSSignpostControllerClass {
	return getPPSSignpostControllerClass()
}

type PPSSignpostControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSSignpostControllerClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSSignpostControllerClass) Alloc() PPSSignpostController {
	rv := objc.SendIfResponds[PPSSignpostController](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PPSSignpostController._clearState]
//   - [PPSSignpostController._handleTask]
//   - [PPSSignpostController._lastCollectionDate]
//   - [PPSSignpostController._performWithStartDateEndDate]
//   - [PPSSignpostController.Connection]
//   - [PPSSignpostController.SetConnection]
//   - [PPSSignpostController.GenerateForTimeRange]
type PPSSignpostController struct {
	objectivec.Object
}

// PPSSignpostControllerFromID constructs a [PPSSignpostController] from an objc.ID.
func PPSSignpostControllerFromID(id objc.ID) PPSSignpostController {
	return PPSSignpostController{objectivec.Object{ID: id}}
}

// Ensure PPSSignpostController implements IPPSSignpostController.
var _ IPPSSignpostController = PPSSignpostController{}

// An interface definition for the [PPSSignpostController] class.
//
// # Methods
//
//   - [IPPSSignpostController._clearState]
//   - [IPPSSignpostController._handleTask]
//   - [IPPSSignpostController._lastCollectionDate]
//   - [IPPSSignpostController._performWithStartDateEndDate]
//   - [IPPSSignpostController.Connection]
//   - [IPPSSignpostController.SetConnection]
//   - [IPPSSignpostController.GenerateForTimeRange]
type IPPSSignpostController interface {
	objectivec.IObject

	// Topic: Methods

	_clearState()
	_handleTask(task objectivec.IObject) bool
	_lastCollectionDate() objectivec.IObject
	_performWithStartDateEndDate(date objectivec.IObject, date2 objectivec.IObject) bool
	Connection() IPPSSignpostServiceConnection
	SetConnection(value IPPSSignpostServiceConnection)
	GenerateForTimeRange(range_ objectivec.IObject) objectivec.IObject
}

// Init initializes the instance.
func (p PPSSignpostController) Init() PPSSignpostController {
	rv := objc.SendIfResponds[PPSSignpostController](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSSignpostController) Autorelease() PPSSignpostController {
	rv := objc.SendIfResponds[PPSSignpostController](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSSignpostController creates a new PPSSignpostController instance.
func NewPPSSignpostController() PPSSignpostController {
	class := getPPSSignpostControllerClass()
	rv := objc.SendIfResponds[PPSSignpostController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PPSSignpostController) _clearState() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("_clearState"))
}

// ClearState is an exported wrapper for the private method _clearState.
func (p PPSSignpostController) ClearState() error {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_clearState")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clearState"}
		return err
	}
	p._clearState()
	return nil
}

// CanClearState reports whether the receiver responds to the private selector _clearState.
func (p PPSSignpostController) CanClearState() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_clearState"))
}
func (p PPSSignpostController) _handleTask(task objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("_handleTask:"), task)
	return rv
}

// HandleTask is an exported wrapper for the private method _handleTask.
func (p PPSSignpostController) HandleTask(task objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_handleTask:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleTask:"}
		return false, err
	}
	return p._handleTask(task), nil
}

// CanHandleTask reports whether the receiver responds to the private selector _handleTask:.
func (p PPSSignpostController) CanHandleTask() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_handleTask:"))
}
func (p PPSSignpostController) _lastCollectionDate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_lastCollectionDate"))
	return objectivec.Object{ID: rv}
}

// LastCollectionDate is an exported wrapper for the private method _lastCollectionDate.
func (p PPSSignpostController) LastCollectionDate() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_lastCollectionDate")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_lastCollectionDate"}
		return nil, err
	}
	return p._lastCollectionDate(), nil
}

// CanLastCollectionDate reports whether the receiver responds to the private selector _lastCollectionDate.
func (p PPSSignpostController) CanLastCollectionDate() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_lastCollectionDate"))
}
func (p PPSSignpostController) _performWithStartDateEndDate(date objectivec.IObject, date2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("_performWithStartDate:endDate:"), date, date2)
	return rv
}

// PerformWithStartDateEndDate is an exported wrapper for the private method _performWithStartDateEndDate.
func (p PPSSignpostController) PerformWithStartDateEndDate(date objectivec.IObject, date2 objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_performWithStartDate:endDate:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_performWithStartDate:endDate:"}
		return false, err
	}
	return p._performWithStartDateEndDate(date, date2), nil
}

// CanPerformWithStartDateEndDate reports whether the receiver responds to the private selector _performWithStartDate:endDate:.
func (p PPSSignpostController) CanPerformWithStartDateEndDate() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_performWithStartDate:endDate:"))
}
func (p PPSSignpostController) GenerateForTimeRange(range_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("generateForTimeRange:"), range_)
	return objectivec.Object{ID: rv}
}

func (_PPSSignpostControllerClass PPSSignpostControllerClass) _workQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PPSSignpostControllerClass.class), objc.Sel("_workQueue"))
	return objectivec.Object{ID: rv}
}

// WorkQueue is an exported wrapper for the private method _workQueue.
func (_PPSSignpostControllerClass PPSSignpostControllerClass) WorkQueue() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_PPSSignpostControllerClass.class), objc.Sel("_workQueue")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_workQueue"}
		return nil, err
	}
	return _PPSSignpostControllerClass._workQueue(), nil
}

// CanWorkQueue reports whether the receiver responds to the private selector _workQueue.
func (_PPSSignpostControllerClass PPSSignpostControllerClass) CanWorkQueue() bool {
	return objc.RespondsToSelector(objc.ID(_PPSSignpostControllerClass.class), objc.Sel("_workQueue"))
}
func (_PPSSignpostControllerClass PPSSignpostControllerClass) RegisterDataCollectionActivity() {
	objc.SendIfResponds[struct{}](objc.ID(_PPSSignpostControllerClass.class), objc.Sel("registerDataCollectionActivity"))
}
func (_PPSSignpostControllerClass PPSSignpostControllerClass) UnregisterDataCollectionActivity() {
	objc.SendIfResponds[struct{}](objc.ID(_PPSSignpostControllerClass.class), objc.Sel("unregisterDataCollectionActivity"))
}

func (p PPSSignpostController) Connection() IPPSSignpostServiceConnection {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connection"))
	return PPSSignpostServiceConnectionFromID(objc.ID(rv))
}
func (p PPSSignpostController) SetConnection(value IPPSSignpostServiceConnection) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnection:"), value)
}
