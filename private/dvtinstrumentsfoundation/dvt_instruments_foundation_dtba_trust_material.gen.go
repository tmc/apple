// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/security"
)

// The class instance for the [DVTInstrumentsFoundationDTBATrustMaterial] class.
var (
	_DVTInstrumentsFoundationDTBATrustMaterialClass     DVTInstrumentsFoundationDTBATrustMaterialClass
	_DVTInstrumentsFoundationDTBATrustMaterialClassOnce sync.Once
)

func getDVTInstrumentsFoundationDTBATrustMaterialClass() DVTInstrumentsFoundationDTBATrustMaterialClass {
	_DVTInstrumentsFoundationDTBATrustMaterialClassOnce.Do(func() {
		_DVTInstrumentsFoundationDTBATrustMaterialClass = DVTInstrumentsFoundationDTBATrustMaterialClass{class: objc.GetClass("DVTInstrumentsFoundation.DTBATrustMaterial")}
	})
	return _DVTInstrumentsFoundationDTBATrustMaterialClass
}

// GetDVTInstrumentsFoundationDTBATrustMaterialClass returns the class object for DVTInstrumentsFoundation.DTBATrustMaterial.
func GetDVTInstrumentsFoundationDTBATrustMaterialClass() DVTInstrumentsFoundationDTBATrustMaterialClass {
	return getDVTInstrumentsFoundationDTBATrustMaterialClass()
}

type DVTInstrumentsFoundationDTBATrustMaterialClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTInstrumentsFoundationDTBATrustMaterialClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTInstrumentsFoundationDTBATrustMaterialClass) Alloc() DVTInstrumentsFoundationDTBATrustMaterial {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTBATrustMaterial](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTInstrumentsFoundationDTBATrustMaterial.CaCertificate]
//   - [DVTInstrumentsFoundationDTBATrustMaterial.ServerIdentity]
type DVTInstrumentsFoundationDTBATrustMaterial struct {
	objectivec.Object
}

// DVTInstrumentsFoundationDTBATrustMaterialFromID constructs a [DVTInstrumentsFoundationDTBATrustMaterial] from an objc.ID.
func DVTInstrumentsFoundationDTBATrustMaterialFromID(id objc.ID) DVTInstrumentsFoundationDTBATrustMaterial {
	return DVTInstrumentsFoundationDTBATrustMaterial{objectivec.Object{ID: id}}
}

// Ensure DVTInstrumentsFoundationDTBATrustMaterial implements IDVTInstrumentsFoundationDTBATrustMaterial.
var _ IDVTInstrumentsFoundationDTBATrustMaterial = DVTInstrumentsFoundationDTBATrustMaterial{}

// An interface definition for the [DVTInstrumentsFoundationDTBATrustMaterial] class.
//
// # Methods
//
//   - [IDVTInstrumentsFoundationDTBATrustMaterial.CaCertificate]
//   - [IDVTInstrumentsFoundationDTBATrustMaterial.ServerIdentity]
type IDVTInstrumentsFoundationDTBATrustMaterial interface {
	objectivec.IObject

	// Topic: Methods

	CaCertificate() security.SecCertificateRef
	ServerIdentity() security.SecIdentityRef
}

// Init initializes the instance.
func (d DVTInstrumentsFoundationDTBATrustMaterial) Init() DVTInstrumentsFoundationDTBATrustMaterial {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTBATrustMaterial](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTInstrumentsFoundationDTBATrustMaterial) Autorelease() DVTInstrumentsFoundationDTBATrustMaterial {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTBATrustMaterial](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTInstrumentsFoundationDTBATrustMaterial creates a new DVTInstrumentsFoundationDTBATrustMaterial instance.
func NewDVTInstrumentsFoundationDTBATrustMaterial() DVTInstrumentsFoundationDTBATrustMaterial {
	class := getDVTInstrumentsFoundationDTBATrustMaterialClass()
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTBATrustMaterial](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_DVTInstrumentsFoundationDTBATrustMaterialClass DVTInstrumentsFoundationDTBATrustMaterialClass) MaterializeAndReturnError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DVTInstrumentsFoundationDTBATrustMaterialClass.class), objc.Sel("materializeAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (d DVTInstrumentsFoundationDTBATrustMaterial) CaCertificate() security.SecCertificateRef {
	rv := objc.SendIfResponds[security.SecCertificateRef](d.ID, objc.Sel("caCertificate"))
	return security.SecCertificateRef(rv)
}
func (d DVTInstrumentsFoundationDTBATrustMaterial) ServerIdentity() security.SecIdentityRef {
	rv := objc.SendIfResponds[security.SecIdentityRef](d.ID, objc.Sel("serverIdentity"))
	return security.SecIdentityRef(rv)
}
