// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreAIXPCModelRunnerConnectionManager] class.
var (
	_DTCoreAIXPCModelRunnerConnectionManagerClass     DTCoreAIXPCModelRunnerConnectionManagerClass
	_DTCoreAIXPCModelRunnerConnectionManagerClassOnce sync.Once
)

func getDTCoreAIXPCModelRunnerConnectionManagerClass() DTCoreAIXPCModelRunnerConnectionManagerClass {
	_DTCoreAIXPCModelRunnerConnectionManagerClassOnce.Do(func() {
		_DTCoreAIXPCModelRunnerConnectionManagerClass = DTCoreAIXPCModelRunnerConnectionManagerClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreAI31XPCModelRunnerConnectionManager")}
	})
	return _DTCoreAIXPCModelRunnerConnectionManagerClass
}

// GetDTCoreAIXPCModelRunnerConnectionManagerClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreAI31XPCModelRunnerConnectionManager.
func GetDTCoreAIXPCModelRunnerConnectionManagerClass() DTCoreAIXPCModelRunnerConnectionManagerClass {
	return getDTCoreAIXPCModelRunnerConnectionManagerClass()
}

type DTCoreAIXPCModelRunnerConnectionManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreAIXPCModelRunnerConnectionManagerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreAIXPCModelRunnerConnectionManagerClass) Alloc() DTCoreAIXPCModelRunnerConnectionManager {
	rv := objc.SendIfResponds[DTCoreAIXPCModelRunnerConnectionManager](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTCoreAIXPCModelRunnerConnectionManager struct {
	objectivec.Object
}

// DTCoreAIXPCModelRunnerConnectionManagerFromID constructs a [DTCoreAIXPCModelRunnerConnectionManager] from an objc.ID.
func DTCoreAIXPCModelRunnerConnectionManagerFromID(id objc.ID) DTCoreAIXPCModelRunnerConnectionManager {
	return DTCoreAIXPCModelRunnerConnectionManager{objectivec.Object{ID: id}}
}

// Ensure DTCoreAIXPCModelRunnerConnectionManager implements IDTCoreAIXPCModelRunnerConnectionManager.
var _ IDTCoreAIXPCModelRunnerConnectionManager = DTCoreAIXPCModelRunnerConnectionManager{}

// An interface definition for the [DTCoreAIXPCModelRunnerConnectionManager] class.
type IDTCoreAIXPCModelRunnerConnectionManager interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DTCoreAIXPCModelRunnerConnectionManager) Init() DTCoreAIXPCModelRunnerConnectionManager {
	rv := objc.SendIfResponds[DTCoreAIXPCModelRunnerConnectionManager](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreAIXPCModelRunnerConnectionManager) Autorelease() DTCoreAIXPCModelRunnerConnectionManager {
	rv := objc.SendIfResponds[DTCoreAIXPCModelRunnerConnectionManager](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTCoreAIXPCModelRunnerConnectionManager creates a new DTCoreAIXPCModelRunnerConnectionManager instance.
func NewDTCoreAIXPCModelRunnerConnectionManager() DTCoreAIXPCModelRunnerConnectionManager {
	class := getDTCoreAIXPCModelRunnerConnectionManagerClass()
	rv := objc.SendIfResponds[DTCoreAIXPCModelRunnerConnectionManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}
