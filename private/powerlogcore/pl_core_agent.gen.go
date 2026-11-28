// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [PLCoreAgent] class.
var (
	_PLCoreAgentClass     PLCoreAgentClass
	_PLCoreAgentClassOnce sync.Once
)

func getPLCoreAgentClass() PLCoreAgentClass {
	_PLCoreAgentClassOnce.Do(func() {
		_PLCoreAgentClass = PLCoreAgentClass{class: objc.GetClass("PLCoreAgent")}
	})
	return _PLCoreAgentClass
}

// GetPLCoreAgentClass returns the class object for PLCoreAgent.
func GetPLCoreAgentClass() PLCoreAgentClass {
	return getPLCoreAgentClass()
}

type PLCoreAgentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLCoreAgentClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLCoreAgentClass) Alloc() PLCoreAgent {
	rv := objc.SendIfResponds[PLCoreAgent](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLCoreAgent.StartAgents]
//   - [PLCoreAgent.StopAgents]
type PLCoreAgent struct {
	PLCoreOperator
}

// PLCoreAgentFromID constructs a [PLCoreAgent] from an objc.ID.
func PLCoreAgentFromID(id objc.ID) PLCoreAgent {
	return PLCoreAgent{PLCoreOperator: PLCoreOperatorFromID(id)}
}

// Ensure PLCoreAgent implements IPLCoreAgent.
var _ IPLCoreAgent = PLCoreAgent{}

// An interface definition for the [PLCoreAgent] class.
//
// # Methods
//
//   - [IPLCoreAgent.StartAgents]
//   - [IPLCoreAgent.StopAgents]
type IPLCoreAgent interface {
	IPLCoreOperator

	// Topic: Methods

	StartAgents()
	StopAgents()
}

// Init initializes the instance.
func (p PLCoreAgent) Init() PLCoreAgent {
	rv := objc.SendIfResponds[PLCoreAgent](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLCoreAgent) Autorelease() PLCoreAgent {
	rv := objc.SendIfResponds[PLCoreAgent](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLCoreAgent creates a new PLCoreAgent instance.
func NewPLCoreAgent() PLCoreAgent {
	class := getPLCoreAgentClass()
	rv := objc.SendIfResponds[PLCoreAgent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLCoreAgent) StartAgents() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startAgents"))
}
func (p PLCoreAgent) StopAgents() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("stopAgents"))
}
