// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTBatchedCounterManager] class.
var (
	_GTBatchedCounterManagerClass     GTBatchedCounterManagerClass
	_GTBatchedCounterManagerClassOnce sync.Once
)

func getGTBatchedCounterManagerClass() GTBatchedCounterManagerClass {
	_GTBatchedCounterManagerClassOnce.Do(func() {
		_GTBatchedCounterManagerClass = GTBatchedCounterManagerClass{class: objc.GetClass("GTBatchedCounterManager")}
	})
	return _GTBatchedCounterManagerClass
}

// GetGTBatchedCounterManagerClass returns the class object for GTBatchedCounterManager.
func GetGTBatchedCounterManagerClass() GTBatchedCounterManagerClass {
	return getGTBatchedCounterManagerClass()
}

type GTBatchedCounterManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBatchedCounterManagerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBatchedCounterManagerClass) Alloc() GTBatchedCounterManager {
	rv := objc.SendIfResponds[GTBatchedCounterManager](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBatchedCounterManager._addBatchAtEncoderIndexInEncoderArray]
//   - [GTBatchedCounterManager._clearData]
//   - [GTBatchedCounterManager._initializeData]
//   - [GTBatchedCounterManager.Cleanup]
//   - [GTBatchedCounterManager.NextPerEncoderBatchList]
//   - [GTBatchedCounterManager.NextPerEncoderBatchListForHighPriorityBatchesWithHighPriorityInfo]
//   - [GTBatchedCounterManager.Pause]
//   - [GTBatchedCounterManager.Resume]
//   - [GTBatchedCounterManager.InitWithEncoderBatchPriorityList]
type GTBatchedCounterManager struct {
	objectivec.Object
}

// GTBatchedCounterManagerFromID constructs a [GTBatchedCounterManager] from an objc.ID.
func GTBatchedCounterManagerFromID(id objc.ID) GTBatchedCounterManager {
	return GTBatchedCounterManager{objectivec.Object{ID: id}}
}

// Ensure GTBatchedCounterManager implements IGTBatchedCounterManager.
var _ IGTBatchedCounterManager = GTBatchedCounterManager{}

// An interface definition for the [GTBatchedCounterManager] class.
//
// # Methods
//
//   - [IGTBatchedCounterManager._addBatchAtEncoderIndexInEncoderArray]
//   - [IGTBatchedCounterManager._clearData]
//   - [IGTBatchedCounterManager._initializeData]
//   - [IGTBatchedCounterManager.Cleanup]
//   - [IGTBatchedCounterManager.NextPerEncoderBatchList]
//   - [IGTBatchedCounterManager.NextPerEncoderBatchListForHighPriorityBatchesWithHighPriorityInfo]
//   - [IGTBatchedCounterManager.Pause]
//   - [IGTBatchedCounterManager.Resume]
//   - [IGTBatchedCounterManager.InitWithEncoderBatchPriorityList]
type IGTBatchedCounterManager interface {
	objectivec.IObject

	// Topic: Methods

	_addBatchAtEncoderIndexInEncoderArray(index uint32, array objectivec.IObject) bool
	_clearData()
	_initializeData(data objectivec.IObject)
	Cleanup()
	NextPerEncoderBatchList(list objectivec.IObject) objectivec.IObject
	NextPerEncoderBatchListForHighPriorityBatchesWithHighPriorityInfo(batches objectivec.IObject, info objectivec.IObject) bool
	Pause()
	Resume()
	InitWithEncoderBatchPriorityList(list objectivec.IObject) GTBatchedCounterManager
}

// Init initializes the instance.
func (g GTBatchedCounterManager) Init() GTBatchedCounterManager {
	rv := objc.SendIfResponds[GTBatchedCounterManager](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBatchedCounterManager) Autorelease() GTBatchedCounterManager {
	rv := objc.SendIfResponds[GTBatchedCounterManager](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBatchedCounterManager creates a new GTBatchedCounterManager instance.
func NewGTBatchedCounterManager() GTBatchedCounterManager {
	class := getGTBatchedCounterManagerClass()
	rv := objc.SendIfResponds[GTBatchedCounterManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTBatchedCounterManagerWithEncoderBatchPriorityList(list objectivec.IObject) GTBatchedCounterManager {
	instance := getGTBatchedCounterManagerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEncoderBatchPriorityList:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTBatchedCounterManager{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEncoderBatchPriorityList:"), list)
	return GTBatchedCounterManagerFromID(rv)
}

func (g GTBatchedCounterManager) _addBatchAtEncoderIndexInEncoderArray(index uint32, array objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_addBatchAtEncoderIndex:inEncoderArray:"), index, array)
	return rv
}

// AddBatchAtEncoderIndexInEncoderArray is an exported wrapper for the private method _addBatchAtEncoderIndexInEncoderArray.
func (g GTBatchedCounterManager) AddBatchAtEncoderIndexInEncoderArray(index uint32, array objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_addBatchAtEncoderIndex:inEncoderArray:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addBatchAtEncoderIndex:inEncoderArray:"}
		return false, err
	}
	return g._addBatchAtEncoderIndexInEncoderArray(index, array), nil
}

// CanAddBatchAtEncoderIndexInEncoderArray reports whether the receiver responds to the private selector _addBatchAtEncoderIndex:inEncoderArray:.
func (g GTBatchedCounterManager) CanAddBatchAtEncoderIndexInEncoderArray() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_addBatchAtEncoderIndex:inEncoderArray:"))
}
func (g GTBatchedCounterManager) _clearData() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_clearData"))
}

// ClearData is an exported wrapper for the private method _clearData.
func (g GTBatchedCounterManager) ClearData() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_clearData")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_clearData"}
		return err
	}
	g._clearData()
	return nil
}

// CanClearData reports whether the receiver responds to the private selector _clearData.
func (g GTBatchedCounterManager) CanClearData() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_clearData"))
}
func (g GTBatchedCounterManager) _initializeData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_initializeData:"), data)
}

// InitializeData is an exported wrapper for the private method _initializeData.
func (g GTBatchedCounterManager) InitializeData(data objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_initializeData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initializeData:"}
		return err
	}
	g._initializeData(data)
	return nil
}

// CanInitializeData reports whether the receiver responds to the private selector _initializeData:.
func (g GTBatchedCounterManager) CanInitializeData() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_initializeData:"))
}
func (g GTBatchedCounterManager) Cleanup() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cleanup"))
}
func (g GTBatchedCounterManager) NextPerEncoderBatchList(list objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("nextPerEncoderBatchList:"), list)
	return objectivec.Object{ID: rv}
}
func (g GTBatchedCounterManager) NextPerEncoderBatchListForHighPriorityBatchesWithHighPriorityInfo(batches objectivec.IObject, info objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("nextPerEncoderBatchListForHighPriorityBatches:withHighPriorityInfo:"), batches, info)
	return rv
}
func (g GTBatchedCounterManager) Pause() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("pause"))
}
func (g GTBatchedCounterManager) Resume() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("resume"))
}
func (g GTBatchedCounterManager) InitWithEncoderBatchPriorityList(list objectivec.IObject) GTBatchedCounterManager {
	rv := objc.SendIfResponds[GTBatchedCounterManager](g.ID, objc.Sel("initWithEncoderBatchPriorityList:"), list)
	return rv
}

func (_GTBatchedCounterManagerClass GTBatchedCounterManagerClass) IsInitialized() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTBatchedCounterManagerClass.class), objc.Sel("isInitialized"))
	return rv
}
func (_GTBatchedCounterManagerClass GTBatchedCounterManagerClass) Semaphore() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTBatchedCounterManagerClass.class), objc.Sel("semaphore"))
	return objectivec.Object{ID: rv}
}
func (_GTBatchedCounterManagerClass GTBatchedCounterManagerClass) SemaphoreRequests() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTBatchedCounterManagerClass.class), objc.Sel("semaphoreRequests"))
	return objectivec.Object{ID: rv}
}
