// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTExpiredPidCacheService] class.
var (
	_DTExpiredPidCacheServiceClass     DTExpiredPidCacheServiceClass
	_DTExpiredPidCacheServiceClassOnce sync.Once
)

func getDTExpiredPidCacheServiceClass() DTExpiredPidCacheServiceClass {
	_DTExpiredPidCacheServiceClassOnce.Do(func() {
		_DTExpiredPidCacheServiceClass = DTExpiredPidCacheServiceClass{class: objc.GetClass("DTExpiredPidCacheService")}
	})
	return _DTExpiredPidCacheServiceClass
}

// GetDTExpiredPidCacheServiceClass returns the class object for DTExpiredPidCacheService.
func GetDTExpiredPidCacheServiceClass() DTExpiredPidCacheServiceClass {
	return getDTExpiredPidCacheServiceClass()
}

type DTExpiredPidCacheServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTExpiredPidCacheServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTExpiredPidCacheServiceClass) Alloc() DTExpiredPidCacheService {
	rv := objc.SendIfResponds[DTExpiredPidCacheService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTExpiredPidCacheService.AllExpiredSignatures]
//   - [DTExpiredPidCacheService.EnableCaching]
//   - [DTExpiredPidCacheService.SignatureForExpiredPid]
type DTExpiredPidCacheService struct {
	XRExpiredPidCacheServiceProtected
}

// DTExpiredPidCacheServiceFromID constructs a [DTExpiredPidCacheService] from an objc.ID.
func DTExpiredPidCacheServiceFromID(id objc.ID) DTExpiredPidCacheService {
	return DTExpiredPidCacheService{XRExpiredPidCacheServiceProtected: XRExpiredPidCacheServiceProtectedFromID(id)}
}

// Ensure DTExpiredPidCacheService implements IDTExpiredPidCacheService.
var _ IDTExpiredPidCacheService = DTExpiredPidCacheService{}

// An interface definition for the [DTExpiredPidCacheService] class.
//
// # Methods
//
//   - [IDTExpiredPidCacheService.AllExpiredSignatures]
//   - [IDTExpiredPidCacheService.EnableCaching]
//   - [IDTExpiredPidCacheService.SignatureForExpiredPid]
type IDTExpiredPidCacheService interface {
	IXRExpiredPidCacheServiceProtected

	// Topic: Methods

	AllExpiredSignatures() objectivec.IObject
	EnableCaching(caching bool)
	SignatureForExpiredPid(pid objectivec.IObject) objectivec.IObject
}

// Init initializes the instance.
func (d DTExpiredPidCacheService) Init() DTExpiredPidCacheService {
	rv := objc.SendIfResponds[DTExpiredPidCacheService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTExpiredPidCacheService) Autorelease() DTExpiredPidCacheService {
	rv := objc.SendIfResponds[DTExpiredPidCacheService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTExpiredPidCacheService creates a new DTExpiredPidCacheService instance.
func NewDTExpiredPidCacheService() DTExpiredPidCacheService {
	class := getDTExpiredPidCacheServiceClass()
	rv := objc.SendIfResponds[DTExpiredPidCacheService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTExpiredPidCacheService) AllExpiredSignatures() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allExpiredSignatures"))
	return objectivec.Object{ID: rv}
}
func (d DTExpiredPidCacheService) EnableCaching(caching bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enableCaching:"), caching)
}
func (d DTExpiredPidCacheService) SignatureForExpiredPid(pid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("signatureForExpiredPid:"), pid)
	return objectivec.Object{ID: rv}
}

func (_DTExpiredPidCacheServiceClass DTExpiredPidCacheServiceClass) DefaultCache() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTExpiredPidCacheServiceClass.class), objc.Sel("defaultCache"))
	return objectivec.Object{ID: rv}
}
func (_DTExpiredPidCacheServiceClass DTExpiredPidCacheServiceClass) DisableExpiredPidCaching() {
	objc.SendIfResponds[struct{}](objc.ID(_DTExpiredPidCacheServiceClass.class), objc.Sel("disableExpiredPidCaching"))
}
