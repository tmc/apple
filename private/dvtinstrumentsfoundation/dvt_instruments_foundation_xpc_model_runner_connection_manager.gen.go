// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTInstrumentsFoundationXPCModelRunnerConnectionManager] class.
var (
	_DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass     DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass
	_DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClassOnce sync.Once
)

func getDVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass() DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass {
	_DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClassOnce.Do(func() {
		_DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass = DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass{class: objc.GetClass("DVTInstrumentsFoundation.XPCModelRunnerConnectionManager")}
	})
	return _DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass
}

// GetDVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass returns the class object for DVTInstrumentsFoundation.XPCModelRunnerConnectionManager.
func GetDVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass() DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass {
	return getDVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass()
}

type DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass) Alloc() DVTInstrumentsFoundationXPCModelRunnerConnectionManager {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationXPCModelRunnerConnectionManager](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DVTInstrumentsFoundationXPCModelRunnerConnectionManager struct {
	objectivec.Object
}

// DVTInstrumentsFoundationXPCModelRunnerConnectionManagerFromID constructs a [DVTInstrumentsFoundationXPCModelRunnerConnectionManager] from an objc.ID.
func DVTInstrumentsFoundationXPCModelRunnerConnectionManagerFromID(id objc.ID) DVTInstrumentsFoundationXPCModelRunnerConnectionManager {
	return DVTInstrumentsFoundationXPCModelRunnerConnectionManager{objectivec.Object{ID: id}}
}

// Ensure DVTInstrumentsFoundationXPCModelRunnerConnectionManager implements IDVTInstrumentsFoundationXPCModelRunnerConnectionManager.
var _ IDVTInstrumentsFoundationXPCModelRunnerConnectionManager = DVTInstrumentsFoundationXPCModelRunnerConnectionManager{}

// An interface definition for the [DVTInstrumentsFoundationXPCModelRunnerConnectionManager] class.
type IDVTInstrumentsFoundationXPCModelRunnerConnectionManager interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DVTInstrumentsFoundationXPCModelRunnerConnectionManager) Init() DVTInstrumentsFoundationXPCModelRunnerConnectionManager {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationXPCModelRunnerConnectionManager](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTInstrumentsFoundationXPCModelRunnerConnectionManager) Autorelease() DVTInstrumentsFoundationXPCModelRunnerConnectionManager {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationXPCModelRunnerConnectionManager](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTInstrumentsFoundationXPCModelRunnerConnectionManager creates a new DVTInstrumentsFoundationXPCModelRunnerConnectionManager instance.
func NewDVTInstrumentsFoundationXPCModelRunnerConnectionManager() DVTInstrumentsFoundationXPCModelRunnerConnectionManager {
	class := getDVTInstrumentsFoundationXPCModelRunnerConnectionManagerClass()
	rv := objc.SendIfResponds[DVTInstrumentsFoundationXPCModelRunnerConnectionManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}
