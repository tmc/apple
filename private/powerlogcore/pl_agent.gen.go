// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [PLAgent] class.
var (
	_PLAgentClass     PLAgentClass
	_PLAgentClassOnce sync.Once
)

func getPLAgentClass() PLAgentClass {
	_PLAgentClassOnce.Do(func() {
		_PLAgentClass = PLAgentClass{class: objc.GetClass("PLAgent")}
	})
	return _PLAgentClass
}

// GetPLAgentClass returns the class object for PLAgent.
func GetPLAgentClass() PLAgentClass {
	return getPLAgentClass()
}

type PLAgentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLAgentClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLAgentClass) Alloc() PLAgent {
	rv := objc.SendIfResponds[PLAgent](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLAgent struct {
	PLOperator
}

// PLAgentFromID constructs a [PLAgent] from an objc.ID.
func PLAgentFromID(id objc.ID) PLAgent {
	return PLAgent{PLOperator: PLOperatorFromID(id)}
}

// Ensure PLAgent implements IPLAgent.
var _ IPLAgent = PLAgent{}

// An interface definition for the [PLAgent] class.
type IPLAgent interface {
	IPLOperator
}

// Init initializes the instance.
func (p PLAgent) Init() PLAgent {
	rv := objc.SendIfResponds[PLAgent](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLAgent) Autorelease() PLAgent {
	rv := objc.SendIfResponds[PLAgent](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLAgent creates a new PLAgent instance.
func NewPLAgent() PLAgent {
	class := getPLAgentClass()
	rv := objc.SendIfResponds[PLAgent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLAgentForTest() PLAgent {
	instance := getPLAgentClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForTest")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLAgent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForTest"))
	return PLAgentFromID(rv)
}
