// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreMLXPCModelRunnerConnectionManager] class.
var (
	_DTCoreMLXPCModelRunnerConnectionManagerClass     DTCoreMLXPCModelRunnerConnectionManagerClass
	_DTCoreMLXPCModelRunnerConnectionManagerClassOnce sync.Once
)

func getDTCoreMLXPCModelRunnerConnectionManagerClass() DTCoreMLXPCModelRunnerConnectionManagerClass {
	_DTCoreMLXPCModelRunnerConnectionManagerClassOnce.Do(func() {
		_DTCoreMLXPCModelRunnerConnectionManagerClass = DTCoreMLXPCModelRunnerConnectionManagerClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreML31XPCModelRunnerConnectionManager")}
	})
	return _DTCoreMLXPCModelRunnerConnectionManagerClass
}

// GetDTCoreMLXPCModelRunnerConnectionManagerClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreML31XPCModelRunnerConnectionManager.
func GetDTCoreMLXPCModelRunnerConnectionManagerClass() DTCoreMLXPCModelRunnerConnectionManagerClass {
	return getDTCoreMLXPCModelRunnerConnectionManagerClass()
}

type DTCoreMLXPCModelRunnerConnectionManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreMLXPCModelRunnerConnectionManagerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreMLXPCModelRunnerConnectionManagerClass) Alloc() DTCoreMLXPCModelRunnerConnectionManager {
	rv := objc.SendIfResponds[DTCoreMLXPCModelRunnerConnectionManager](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTCoreMLXPCModelRunnerConnectionManager struct {
	objectivec.Object
}

// DTCoreMLXPCModelRunnerConnectionManagerFromID constructs a [DTCoreMLXPCModelRunnerConnectionManager] from an objc.ID.
func DTCoreMLXPCModelRunnerConnectionManagerFromID(id objc.ID) DTCoreMLXPCModelRunnerConnectionManager {
	return DTCoreMLXPCModelRunnerConnectionManager{objectivec.Object{ID: id}}
}

// Ensure DTCoreMLXPCModelRunnerConnectionManager implements IDTCoreMLXPCModelRunnerConnectionManager.
var _ IDTCoreMLXPCModelRunnerConnectionManager = DTCoreMLXPCModelRunnerConnectionManager{}

// An interface definition for the [DTCoreMLXPCModelRunnerConnectionManager] class.
type IDTCoreMLXPCModelRunnerConnectionManager interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DTCoreMLXPCModelRunnerConnectionManager) Init() DTCoreMLXPCModelRunnerConnectionManager {
	rv := objc.SendIfResponds[DTCoreMLXPCModelRunnerConnectionManager](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreMLXPCModelRunnerConnectionManager) Autorelease() DTCoreMLXPCModelRunnerConnectionManager {
	rv := objc.SendIfResponds[DTCoreMLXPCModelRunnerConnectionManager](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTCoreMLXPCModelRunnerConnectionManager creates a new DTCoreMLXPCModelRunnerConnectionManager instance.
func NewDTCoreMLXPCModelRunnerConnectionManager() DTCoreMLXPCModelRunnerConnectionManager {
	class := getDTCoreMLXPCModelRunnerConnectionManagerClass()
	rv := objc.SendIfResponds[DTCoreMLXPCModelRunnerConnectionManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}
