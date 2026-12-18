// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DIAttachedDeviceInfo] class.
var (
	_DIAttachedDeviceInfoClass     DIAttachedDeviceInfoClass
	_DIAttachedDeviceInfoClassOnce sync.Once
)

func getDIAttachedDeviceInfoClass() DIAttachedDeviceInfoClass {
	_DIAttachedDeviceInfoClassOnce.Do(func() {
		_DIAttachedDeviceInfoClass = DIAttachedDeviceInfoClass{class: objc.GetClass("DIAttachedDeviceInfo")}
	})
	return _DIAttachedDeviceInfoClass
}

// GetDIAttachedDeviceInfoClass returns the class object for DIAttachedDeviceInfo.
func GetDIAttachedDeviceInfoClass() DIAttachedDeviceInfoClass {
	return getDIAttachedDeviceInfoClass()
}

type DIAttachedDeviceInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DIAttachedDeviceInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DIAttachedDeviceInfoClass) Alloc() DIAttachedDeviceInfo {
	rv := objc.SendIfResponds[DIAttachedDeviceInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DIAttachedDeviceInfo.ToDictionary]
//   - [DIAttachedDeviceInfo.CopyEntitiesList]
//   - [DIAttachedDeviceInfo.BSDName]
//   - [DIAttachedDeviceInfo.BlockSize]
//   - [DIAttachedDeviceInfo.CacheURL]
//   - [DIAttachedDeviceInfo.FillDI1InfoWithDeviceError]
//   - [DIAttachedDeviceInfo.FillDI2InfoWithDeviceError]
//   - [DIAttachedDeviceInfo.FrameworkNum]
//   - [DIAttachedDeviceInfo.ImageURL]
//   - [DIAttachedDeviceInfo.InstanceId]
//   - [DIAttachedDeviceInfo.IoMedia]
//   - [DIAttachedDeviceInfo.SetIoMedia]
//   - [DIAttachedDeviceInfo.MediaSize]
//   - [DIAttachedDeviceInfo.Pid]
//   - [DIAttachedDeviceInfo.SetDI2PIDWithDeviceError]
//   - [DIAttachedDeviceInfo.ShadowURL]
//   - [DIAttachedDeviceInfo.InitWithBSDNameError]
//   - [DIAttachedDeviceInfo.InitWithDeviceError]
type DIAttachedDeviceInfo struct {
	objectivec.Object
}

// DIAttachedDeviceInfoFromID constructs a [DIAttachedDeviceInfo] from an objc.ID.
func DIAttachedDeviceInfoFromID(id objc.ID) DIAttachedDeviceInfo {
	return DIAttachedDeviceInfo{objectivec.Object{ID: id}}
}

// Ensure DIAttachedDeviceInfo implements IDIAttachedDeviceInfo.
var _ IDIAttachedDeviceInfo = DIAttachedDeviceInfo{}

// An interface definition for the [DIAttachedDeviceInfo] class.
//
// # Methods
//
//   - [IDIAttachedDeviceInfo.ToDictionary]
//   - [IDIAttachedDeviceInfo.CopyEntitiesList]
//   - [IDIAttachedDeviceInfo.BSDName]
//   - [IDIAttachedDeviceInfo.BlockSize]
//   - [IDIAttachedDeviceInfo.CacheURL]
//   - [IDIAttachedDeviceInfo.FillDI1InfoWithDeviceError]
//   - [IDIAttachedDeviceInfo.FillDI2InfoWithDeviceError]
//   - [IDIAttachedDeviceInfo.FrameworkNum]
//   - [IDIAttachedDeviceInfo.ImageURL]
//   - [IDIAttachedDeviceInfo.InstanceId]
//   - [IDIAttachedDeviceInfo.IoMedia]
//   - [IDIAttachedDeviceInfo.SetIoMedia]
//   - [IDIAttachedDeviceInfo.MediaSize]
//   - [IDIAttachedDeviceInfo.Pid]
//   - [IDIAttachedDeviceInfo.SetDI2PIDWithDeviceError]
//   - [IDIAttachedDeviceInfo.ShadowURL]
//   - [IDIAttachedDeviceInfo.InitWithBSDNameError]
//   - [IDIAttachedDeviceInfo.InitWithDeviceError]
type IDIAttachedDeviceInfo interface {
	objectivec.IObject

	// Topic: Methods

	ToDictionary() foundation.INSDictionary
	CopyEntitiesList() foundation.INSArray
	BSDName() string
	BlockSize() foundation.NSNumber
	CacheURL() foundation.NSURL
	FillDI1InfoWithDeviceError(device objectivec.IObject) (bool, error)
	FillDI2InfoWithDeviceError(device objectivec.IObject) (bool, error)
	FrameworkNum() int64
	ImageURL() foundation.NSURL
	InstanceId() string
	IoMedia() IDIIOMedia
	SetIoMedia(value IDIIOMedia)
	MediaSize() foundation.NSNumber
	Pid() foundation.NSNumber
	SetDI2PIDWithDeviceError(device objectivec.IObject) (bool, error)
	ShadowURL() foundation.NSURL
	InitWithBSDNameError(bsdName string) (DIAttachedDeviceInfo, error)
	InitWithDeviceError(device objectivec.IObject) (DIAttachedDeviceInfo, error)
}

// Init initializes the instance.
func (d DIAttachedDeviceInfo) Init() DIAttachedDeviceInfo {
	rv := objc.SendIfResponds[DIAttachedDeviceInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DIAttachedDeviceInfo) Autorelease() DIAttachedDeviceInfo {
	rv := objc.SendIfResponds[DIAttachedDeviceInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDIAttachedDeviceInfo creates a new DIAttachedDeviceInfo instance.
func NewDIAttachedDeviceInfo() DIAttachedDeviceInfo {
	class := getDIAttachedDeviceInfoClass()
	rv := objc.SendIfResponds[DIAttachedDeviceInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDIAttachedDeviceInfoWithBSDNameError(bsdName string) (DIAttachedDeviceInfo, error) {
	var errorPtr objc.ID
	instance := getDIAttachedDeviceInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBSDName:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIAttachedDeviceInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithBSDName:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBSDName:error:"), objc.String(bsdName), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIAttachedDeviceInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIAttachedDeviceInfo{}, objc.ErrInitFailed
	}
	return DIAttachedDeviceInfoFromID(rv), nil
}

func NewDIAttachedDeviceInfoWithDeviceError(device objectivec.IObject) (DIAttachedDeviceInfo, error) {
	var errorPtr objc.ID
	instance := getDIAttachedDeviceInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIAttachedDeviceInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithDevice:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:error:"), device, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIAttachedDeviceInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIAttachedDeviceInfo{}, objc.ErrInitFailed
	}
	return DIAttachedDeviceInfoFromID(rv), nil
}

func (d DIAttachedDeviceInfo) ToDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("toDictionary"))
	return foundation.NSDictionaryFromID(rv)
}
func (d DIAttachedDeviceInfo) CopyEntitiesList() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("copyEntitiesList"))
	return foundation.NSArrayFromID(rv)
}
func (d DIAttachedDeviceInfo) FillDI1InfoWithDeviceError(device objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("fillDI1InfoWithDevice:error:"), device, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("fillDI1InfoWithDevice:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIAttachedDeviceInfo) FillDI2InfoWithDeviceError(device objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("fillDI2InfoWithDevice:error:"), device, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("fillDI2InfoWithDevice:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIAttachedDeviceInfo) SetDI2PIDWithDeviceError(device objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("setDI2PIDWithDevice:error:"), device, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setDI2PIDWithDevice:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIAttachedDeviceInfo) InitWithBSDNameError(bsdName string) (DIAttachedDeviceInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithBSDName:error:"), objc.String(bsdName), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIAttachedDeviceInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	return DIAttachedDeviceInfoFromID(rv), nil

}
func (d DIAttachedDeviceInfo) InitWithDeviceError(device objectivec.IObject) (DIAttachedDeviceInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithDevice:error:"), device, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIAttachedDeviceInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	return DIAttachedDeviceInfoFromID(rv), nil

}

func (_DIAttachedDeviceInfoClass DIAttachedDeviceInfoClass) NewDevicesArrayWithError() ([]DIAttachedDeviceInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[[]objc.ID](objc.ID(_DIAttachedDeviceInfoClass.class), objc.Sel("newDevicesArrayWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objc.ConvertSlice(rv, func(id objc.ID) DIAttachedDeviceInfo {
		return DIAttachedDeviceInfoFromID(id)
	}), nil

}
func (_DIAttachedDeviceInfoClass DIAttachedDeviceInfoClass) NewDI1DevicesArrayWithError() ([]DIAttachedDeviceInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[[]objc.ID](objc.ID(_DIAttachedDeviceInfoClass.class), objc.Sel("newDI1DevicesArrayWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objc.ConvertSlice(rv, func(id objc.ID) DIAttachedDeviceInfo {
		return DIAttachedDeviceInfoFromID(id)
	}), nil

}
func (_DIAttachedDeviceInfoClass DIAttachedDeviceInfoClass) NewDI2DevicesArrayWithError() ([]DIAttachedDeviceInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[[]objc.ID](objc.ID(_DIAttachedDeviceInfoClass.class), objc.Sel("newDI2DevicesArrayWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objc.ConvertSlice(rv, func(id objc.ID) DIAttachedDeviceInfo {
		return DIAttachedDeviceInfoFromID(id)
	}), nil

}
func (_DIAttachedDeviceInfoClass DIAttachedDeviceInfoClass) DI1URLWithDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DIAttachedDeviceInfoClass.class), objc.Sel("DI1URLWithData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_DIAttachedDeviceInfoClass DIAttachedDeviceInfoClass) CopyAllMountPoints() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DIAttachedDeviceInfoClass.class), objc.Sel("copyAllMountPoints"))
	return objectivec.Object{ID: rv}
}
func (_DIAttachedDeviceInfoClass DIAttachedDeviceInfoClass) NewEntityDictWithIOMediaMountPoints(iOMedia objectivec.IObject, points objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DIAttachedDeviceInfoClass.class), objc.Sel("newEntityDictWithIOMedia:mountPoints:"), iOMedia, points)
	return objectivec.Object{ID: rv}
}

func (d DIAttachedDeviceInfo) BSDName() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("BSDName"))
	return foundation.NSStringFromID(rv).String()
}
func (d DIAttachedDeviceInfo) BlockSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("blockSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DIAttachedDeviceInfo) CacheURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("cacheURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (d DIAttachedDeviceInfo) FrameworkNum() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("frameworkNum"))
	return rv
}
func (d DIAttachedDeviceInfo) ImageURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("imageURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (d DIAttachedDeviceInfo) InstanceId() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("instanceId"))
	return foundation.NSStringFromID(rv).String()
}
func (d DIAttachedDeviceInfo) IoMedia() IDIIOMedia {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ioMedia"))
	return DIIOMediaFromID(objc.ID(rv))
}
func (d DIAttachedDeviceInfo) SetIoMedia(value IDIIOMedia) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIoMedia:"), value)
}
func (d DIAttachedDeviceInfo) MediaSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mediaSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DIAttachedDeviceInfo) Pid() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pid"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DIAttachedDeviceInfo) ShadowURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shadowURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
