// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLService] class.
var (
	_PLServiceClass     PLServiceClass
	_PLServiceClassOnce sync.Once
)

func getPLServiceClass() PLServiceClass {
	_PLServiceClassOnce.Do(func() {
		_PLServiceClass = PLServiceClass{class: objc.GetClass("PLService")}
	})
	return _PLServiceClass
}

// GetPLServiceClass returns the class object for PLService.
func GetPLServiceClass() PLServiceClass {
	return getPLServiceClass()
}

type PLServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLServiceClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLServiceClass) Alloc() PLService {
	rv := objc.SendIfResponds[PLService](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLService struct {
	PLOperator
}

// PLServiceFromID constructs a [PLService] from an objc.ID.
func PLServiceFromID(id objc.ID) PLService {
	return PLService{PLOperator: PLOperatorFromID(id)}
}

// Ensure PLService implements IPLService.
var _ IPLService = PLService{}

// An interface definition for the [PLService] class.
type IPLService interface {
	IPLOperator
}

// Init initializes the instance.
func (p PLService) Init() PLService {
	rv := objc.SendIfResponds[PLService](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLService) Autorelease() PLService {
	rv := objc.SendIfResponds[PLService](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLService creates a new PLService instance.
func NewPLService() PLService {
	class := getPLServiceClass()
	rv := objc.SendIfResponds[PLService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLServiceForTest() PLService {
	instance := getPLServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForTest")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForTest"))
	return PLServiceFromID(rv)
}

func (_PLServiceClass PLServiceClass) InitServices() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLServiceClass.class), objc.Sel("initServices"))
	return objectivec.Object{ID: rv}
}
func (_PLServiceClass PLServiceClass) StartServices() {
	objc.SendIfResponds[struct{}](objc.ID(_PLServiceClass.class), objc.Sel("startServices"))
}
func (_PLServiceClass PLServiceClass) StopServices() {
	objc.SendIfResponds[struct{}](objc.ID(_PLServiceClass.class), objc.Sel("stopServices"))
}
