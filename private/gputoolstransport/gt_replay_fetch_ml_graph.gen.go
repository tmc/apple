// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchMLGraph] class.
var (
	_GTReplayFetchMLGraphClass     GTReplayFetchMLGraphClass
	_GTReplayFetchMLGraphClassOnce sync.Once
)

func getGTReplayFetchMLGraphClass() GTReplayFetchMLGraphClass {
	_GTReplayFetchMLGraphClassOnce.Do(func() {
		_GTReplayFetchMLGraphClass = GTReplayFetchMLGraphClass{class: objc.GetClass("GTReplayFetchMLGraph")}
	})
	return _GTReplayFetchMLGraphClass
}

// GetGTReplayFetchMLGraphClass returns the class object for GTReplayFetchMLGraph.
func GetGTReplayFetchMLGraphClass() GTReplayFetchMLGraphClass {
	return getGTReplayFetchMLGraphClass()
}

type GTReplayFetchMLGraphClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchMLGraphClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchMLGraphClass) Alloc() GTReplayFetchMLGraph {
	rv := objc.SendIfResponds[GTReplayFetchMLGraph](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchMLGraph.PipelineRef]
//   - [GTReplayFetchMLGraph.SetPipelineRef]
type GTReplayFetchMLGraph struct {
	GTReplayRequest
}

// GTReplayFetchMLGraphFromID constructs a [GTReplayFetchMLGraph] from an objc.ID.
func GTReplayFetchMLGraphFromID(id objc.ID) GTReplayFetchMLGraph {
	return GTReplayFetchMLGraph{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchMLGraph implements IGTReplayFetchMLGraph.
var _ IGTReplayFetchMLGraph = GTReplayFetchMLGraph{}

// An interface definition for the [GTReplayFetchMLGraph] class.
//
// # Methods
//
//   - [IGTReplayFetchMLGraph.PipelineRef]
//   - [IGTReplayFetchMLGraph.SetPipelineRef]
type IGTReplayFetchMLGraph interface {
	IGTReplayRequest

	// Topic: Methods

	PipelineRef() uint64
	SetPipelineRef(value uint64)
}

// Init initializes the instance.
func (g GTReplayFetchMLGraph) Init() GTReplayFetchMLGraph {
	rv := objc.SendIfResponds[GTReplayFetchMLGraph](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchMLGraph) Autorelease() GTReplayFetchMLGraph {
	rv := objc.SendIfResponds[GTReplayFetchMLGraph](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchMLGraph creates a new GTReplayFetchMLGraph instance.
func NewGTReplayFetchMLGraph() GTReplayFetchMLGraph {
	class := getGTReplayFetchMLGraphClass()
	rv := objc.SendIfResponds[GTReplayFetchMLGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchMLGraphNoRequestID() GTReplayFetchMLGraph {
	instance := getGTReplayFetchMLGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchMLGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchMLGraphFromID(rv)
}

func NewGTReplayFetchMLGraphWithCoder(coder objectivec.IObject) GTReplayFetchMLGraph {
	instance := getGTReplayFetchMLGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchMLGraph{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchMLGraphFromID(rv)
}

func (g GTReplayFetchMLGraph) PipelineRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pipelineRef"))
	return rv
}
func (g GTReplayFetchMLGraph) SetPipelineRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPipelineRef:"), value)
}
