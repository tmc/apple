// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTDSCSymbolicatorCache] class.
var (
	_DTDSCSymbolicatorCacheClass     DTDSCSymbolicatorCacheClass
	_DTDSCSymbolicatorCacheClassOnce sync.Once
)

func getDTDSCSymbolicatorCacheClass() DTDSCSymbolicatorCacheClass {
	_DTDSCSymbolicatorCacheClassOnce.Do(func() {
		_DTDSCSymbolicatorCacheClass = DTDSCSymbolicatorCacheClass{class: objc.GetClass("DTDSCSymbolicatorCache")}
	})
	return _DTDSCSymbolicatorCacheClass
}

// GetDTDSCSymbolicatorCacheClass returns the class object for DTDSCSymbolicatorCache.
func GetDTDSCSymbolicatorCacheClass() DTDSCSymbolicatorCacheClass {
	return getDTDSCSymbolicatorCacheClass()
}

type DTDSCSymbolicatorCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTDSCSymbolicatorCacheClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTDSCSymbolicatorCacheClass) Alloc() DTDSCSymbolicatorCache {
	rv := objc.SendIfResponds[DTDSCSymbolicatorCache](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTDSCSymbolicatorCache.SymbolicatorForSharedCacheUUID]
type DTDSCSymbolicatorCache struct {
	objectivec.Object
}

// DTDSCSymbolicatorCacheFromID constructs a [DTDSCSymbolicatorCache] from an objc.ID.
func DTDSCSymbolicatorCacheFromID(id objc.ID) DTDSCSymbolicatorCache {
	return DTDSCSymbolicatorCache{objectivec.Object{ID: id}}
}

// Ensure DTDSCSymbolicatorCache implements IDTDSCSymbolicatorCache.
var _ IDTDSCSymbolicatorCache = DTDSCSymbolicatorCache{}

// An interface definition for the [DTDSCSymbolicatorCache] class.
//
// # Methods
//
//   - [IDTDSCSymbolicatorCache.SymbolicatorForSharedCacheUUID]
type IDTDSCSymbolicatorCache interface {
	objectivec.IObject

	// Topic: Methods

	SymbolicatorForSharedCacheUUID(uuid objectivec.IObject) CSTypeRef
}

// Init initializes the instance.
func (d DTDSCSymbolicatorCache) Init() DTDSCSymbolicatorCache {
	rv := objc.SendIfResponds[DTDSCSymbolicatorCache](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTDSCSymbolicatorCache) Autorelease() DTDSCSymbolicatorCache {
	rv := objc.SendIfResponds[DTDSCSymbolicatorCache](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTDSCSymbolicatorCache creates a new DTDSCSymbolicatorCache instance.
func NewDTDSCSymbolicatorCache() DTDSCSymbolicatorCache {
	class := getDTDSCSymbolicatorCacheClass()
	rv := objc.SendIfResponds[DTDSCSymbolicatorCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTDSCSymbolicatorCache) SymbolicatorForSharedCacheUUID(uuid objectivec.IObject) CSTypeRef {
	rv := objc.SendIfResponds[CSTypeRef](d.ID, objc.Sel("symbolicatorForSharedCacheUUID:"), uuid)
	return CSTypeRef(rv)
}
