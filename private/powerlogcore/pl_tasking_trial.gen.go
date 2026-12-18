// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLTaskingTrial] class.
var (
	_PLTaskingTrialClass     PLTaskingTrialClass
	_PLTaskingTrialClassOnce sync.Once
)

func getPLTaskingTrialClass() PLTaskingTrialClass {
	_PLTaskingTrialClassOnce.Do(func() {
		_PLTaskingTrialClass = PLTaskingTrialClass{class: objc.GetClass("PLTaskingTrial")}
	})
	return _PLTaskingTrialClass
}

// GetPLTaskingTrialClass returns the class object for PLTaskingTrial.
func GetPLTaskingTrialClass() PLTaskingTrialClass {
	return getPLTaskingTrialClass()
}

type PLTaskingTrialClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLTaskingTrialClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLTaskingTrialClass) Alloc() PLTaskingTrial {
	rv := objc.SendIfResponds[PLTaskingTrial](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLTaskingTrial.DeploymentId]
//   - [PLTaskingTrial.SetDeploymentId]
//   - [PLTaskingTrial.DictionaryRepresentation]
//   - [PLTaskingTrial.ExperimentId]
//   - [PLTaskingTrial.SetExperimentId]
type PLTaskingTrial struct {
	objectivec.Object
}

// PLTaskingTrialFromID constructs a [PLTaskingTrial] from an objc.ID.
func PLTaskingTrialFromID(id objc.ID) PLTaskingTrial {
	return PLTaskingTrial{objectivec.Object{ID: id}}
}

// Ensure PLTaskingTrial implements IPLTaskingTrial.
var _ IPLTaskingTrial = PLTaskingTrial{}

// An interface definition for the [PLTaskingTrial] class.
//
// # Methods
//
//   - [IPLTaskingTrial.DeploymentId]
//   - [IPLTaskingTrial.SetDeploymentId]
//   - [IPLTaskingTrial.DictionaryRepresentation]
//   - [IPLTaskingTrial.ExperimentId]
//   - [IPLTaskingTrial.SetExperimentId]
type IPLTaskingTrial interface {
	objectivec.IObject

	// Topic: Methods

	DeploymentId() foundation.NSNumber
	SetDeploymentId(value foundation.NSNumber)
	DictionaryRepresentation() objectivec.IObject
	ExperimentId() string
	SetExperimentId(value string)
}

// Init initializes the instance.
func (p PLTaskingTrial) Init() PLTaskingTrial {
	rv := objc.SendIfResponds[PLTaskingTrial](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLTaskingTrial) Autorelease() PLTaskingTrial {
	rv := objc.SendIfResponds[PLTaskingTrial](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLTaskingTrial creates a new PLTaskingTrial instance.
func NewPLTaskingTrial() PLTaskingTrial {
	class := getPLTaskingTrialClass()
	rv := objc.SendIfResponds[PLTaskingTrial](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLTaskingTrial) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}

func (p PLTaskingTrial) DeploymentId() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("deploymentId"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PLTaskingTrial) SetDeploymentId(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDeploymentId:"), value)
}
func (p PLTaskingTrial) ExperimentId() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("experimentId"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLTaskingTrial) SetExperimentId(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setExperimentId:"), objc.String(value))
}
