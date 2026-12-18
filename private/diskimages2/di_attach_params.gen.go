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

// The class instance for the [DIAttachParams] class.
var (
	_DIAttachParamsClass     DIAttachParamsClass
	_DIAttachParamsClassOnce sync.Once
)

func getDIAttachParamsClass() DIAttachParamsClass {
	_DIAttachParamsClassOnce.Do(func() {
		_DIAttachParamsClass = DIAttachParamsClass{class: objc.GetClass("DIAttachParams")}
	})
	return _DIAttachParamsClass
}

// GetDIAttachParamsClass returns the class object for DIAttachParams.
func GetDIAttachParamsClass() DIAttachParamsClass {
	return getDIAttachParamsClass()
}

type DIAttachParamsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DIAttachParamsClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DIAttachParamsClass) Alloc() DIAttachParams {
	rv := objc.SendIfResponds[DIAttachParams](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DIAttachParams.AutoMount]
//   - [DIAttachParams.SetAutoMount]
//   - [DIAttachParams.FileMode]
//   - [DIAttachParams.SetFileMode]
//   - [DIAttachParams.EmulateExternalDisk]
//   - [DIAttachParams.SetEmulateExternalDisk]
//   - [DIAttachParams.OnDiskCache]
//   - [DIAttachParams.SetOnDiskCache]
//   - [DIAttachParams.UniqueDevice]
//   - [DIAttachParams.SetUniqueDevice]
//   - [DIAttachParams.HandleRefCount]
//   - [DIAttachParams.SetHandleRefCount]
//   - [DIAttachParams.SingleInstanceDaemon]
//   - [DIAttachParams.SetSingleInstanceDaemon]
//   - [DIAttachParams.SuppressSsdFlags]
//   - [DIAttachParams.SetSuppressSsdFlags]
//   - [DIAttachParams.ShouldValidateShadows]
//   - [DIAttachParams.SetShouldValidateShadows]
//   - [DIAttachParams.CommandSize]
//   - [DIAttachParams.SetCommandSize]
//   - [DIAttachParams.RegEntryID]
//   - [DIAttachParams.SetRegEntryID]
//   - [DIAttachParams.CustomCacheURL]
//   - [DIAttachParams.SetCustomCacheURL]
//   - [DIAttachParams.InputMountedFrom]
//   - [DIAttachParams.SetInputMountedFrom]
//   - [DIAttachParams.SetPassphraseError]
//   - [DIAttachParams.NewAttachWithError]
//   - [DIAttachParams.SetupDefaults]
//   - [DIAttachParams.InputStatFS]
//   - [DIAttachParams.SetInputStatFS]
//   - [DIAttachParams.IsDeviceHighThroughputWithRegistryEntryID]
//   - [DIAttachParams.IsDeviceSolidStateWithRegistryEntryID]
//   - [DIAttachParams.ReOpenIfWritableWithError]
//   - [DIAttachParams.ToDI1ParamsWithError]
//   - [DIAttachParams.UpdateStatFSWithError]
//   - [DIAttachParams.InitWithURLShadowURLsError]
//   - [DIAttachParams.InitWithExistingParamsError]
type DIAttachParams struct {
	DIBaseParams
}

// DIAttachParamsFromID constructs a [DIAttachParams] from an objc.ID.
func DIAttachParamsFromID(id objc.ID) DIAttachParams {
	return DIAttachParams{DIBaseParams: DIBaseParamsFromID(id)}
}

// Ensure DIAttachParams implements IDIAttachParams.
var _ IDIAttachParams = DIAttachParams{}

// An interface definition for the [DIAttachParams] class.
//
// # Methods
//
//   - [IDIAttachParams.AutoMount]
//   - [IDIAttachParams.SetAutoMount]
//   - [IDIAttachParams.FileMode]
//   - [IDIAttachParams.SetFileMode]
//   - [IDIAttachParams.EmulateExternalDisk]
//   - [IDIAttachParams.SetEmulateExternalDisk]
//   - [IDIAttachParams.OnDiskCache]
//   - [IDIAttachParams.SetOnDiskCache]
//   - [IDIAttachParams.UniqueDevice]
//   - [IDIAttachParams.SetUniqueDevice]
//   - [IDIAttachParams.HandleRefCount]
//   - [IDIAttachParams.SetHandleRefCount]
//   - [IDIAttachParams.SingleInstanceDaemon]
//   - [IDIAttachParams.SetSingleInstanceDaemon]
//   - [IDIAttachParams.SuppressSsdFlags]
//   - [IDIAttachParams.SetSuppressSsdFlags]
//   - [IDIAttachParams.ShouldValidateShadows]
//   - [IDIAttachParams.SetShouldValidateShadows]
//   - [IDIAttachParams.CommandSize]
//   - [IDIAttachParams.SetCommandSize]
//   - [IDIAttachParams.RegEntryID]
//   - [IDIAttachParams.SetRegEntryID]
//   - [IDIAttachParams.CustomCacheURL]
//   - [IDIAttachParams.SetCustomCacheURL]
//   - [IDIAttachParams.InputMountedFrom]
//   - [IDIAttachParams.SetInputMountedFrom]
//   - [IDIAttachParams.SetPassphraseError]
//   - [IDIAttachParams.NewAttachWithError]
//   - [IDIAttachParams.SetupDefaults]
//   - [IDIAttachParams.InputStatFS]
//   - [IDIAttachParams.SetInputStatFS]
//   - [IDIAttachParams.IsDeviceHighThroughputWithRegistryEntryID]
//   - [IDIAttachParams.IsDeviceSolidStateWithRegistryEntryID]
//   - [IDIAttachParams.ReOpenIfWritableWithError]
//   - [IDIAttachParams.ToDI1ParamsWithError]
//   - [IDIAttachParams.UpdateStatFSWithError]
//   - [IDIAttachParams.InitWithURLShadowURLsError]
//   - [IDIAttachParams.InitWithExistingParamsError]
type IDIAttachParams interface {
	IDIBaseParams

	// Topic: Methods

	AutoMount() bool
	SetAutoMount(value bool)
	FileMode() int64
	SetFileMode(value int64)
	EmulateExternalDisk() bool
	SetEmulateExternalDisk(value bool)
	OnDiskCache() bool
	SetOnDiskCache(value bool)
	UniqueDevice() bool
	SetUniqueDevice(value bool)
	HandleRefCount() bool
	SetHandleRefCount(value bool)
	SingleInstanceDaemon() bool
	SetSingleInstanceDaemon(value bool)
	SuppressSsdFlags() bool
	SetSuppressSsdFlags(value bool)
	ShouldValidateShadows() bool
	SetShouldValidateShadows(value bool)
	CommandSize() uint64
	SetCommandSize(value uint64)
	RegEntryID() uint64
	SetRegEntryID(value uint64)
	CustomCacheURL() foundation.NSURL
	SetCustomCacheURL(value foundation.NSURL)
	InputMountedFrom() string
	SetInputMountedFrom(value string)
	SetPassphraseError(passphrase string) (bool, error)
	NewAttachWithError() (IDIDeviceHandle, error)
	SetupDefaults()
	InputStatFS() IDIStatFS
	SetInputStatFS(value IDIStatFS)
	IsDeviceHighThroughputWithRegistryEntryID(id uint64) bool
	IsDeviceSolidStateWithRegistryEntryID(id uint64) bool
	ReOpenIfWritableWithError() (bool, error)
	ToDI1ParamsWithError() (objectivec.IObject, error)
	UpdateStatFSWithError() (bool, error)
	InitWithURLShadowURLsError(url foundation.NSURL, shadowURLs foundation.INSArray) (DIAttachParams, error)
	InitWithExistingParamsError(params IDIAttachParams) (DIAttachParams, error)
}

// Init initializes the instance.
func (d DIAttachParams) Init() DIAttachParams {
	rv := objc.SendIfResponds[DIAttachParams](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DIAttachParams) Autorelease() DIAttachParams {
	rv := objc.SendIfResponds[DIAttachParams](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDIAttachParams creates a new DIAttachParams instance.
func NewDIAttachParams() DIAttachParams {
	class := getDIAttachParamsClass()
	rv := objc.SendIfResponds[DIAttachParams](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDIAttachParamsWithCoder(coder objectivec.IObject) DIAttachParams {
	instance := getDIAttachParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIAttachParams{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DIAttachParamsFromID(rv)
}

func NewDIAttachParamsWithExistingParamsError(params IDIAttachParams) (DIAttachParams, error) {
	var errorPtr objc.ID
	instance := getDIAttachParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithExistingParams:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIAttachParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithExistingParams:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithExistingParams:error:"), params, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIAttachParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIAttachParams{}, objc.ErrInitFailed
	}
	return DIAttachParamsFromID(rv), nil
}

func NewDIAttachParamsWithURLError(url foundation.NSURL) (DIAttachParams, error) {
	var errorPtr objc.ID
	instance := getDIAttachParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIAttachParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIAttachParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIAttachParams{}, objc.ErrInitFailed
	}
	return DIAttachParamsFromID(rv), nil
}

func NewDIAttachParamsWithURLShadowURLsError(url foundation.NSURL, shadowURLs foundation.INSArray) (DIAttachParams, error) {
	var errorPtr objc.ID
	instance := getDIAttachParamsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:shadowURLs:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIAttachParams{}, &objc.UnrecognizedSelectorError{Selector: "initWithURL:shadowURLs:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:shadowURLs:error:"), url, shadowURLs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIAttachParams{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIAttachParams{}, objc.ErrInitFailed
	}
	return DIAttachParamsFromID(rv), nil
}

func (d DIAttachParams) SetPassphraseError(passphrase string) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("setPassphrase:error:"), unsafe.Pointer(unsafe.StringData(passphrase+"\x00")), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setPassphrase:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIAttachParams) NewAttachWithError() (IDIDeviceHandle, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("newAttachWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIDeviceHandle{}, foundation.NSErrorFrom(errorPtr)
	}
	return DIDeviceHandleFromID(rv), nil

}
func (d DIAttachParams) SetupDefaults() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setupDefaults"))
}
func (d DIAttachParams) IsDeviceHighThroughputWithRegistryEntryID(id uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDeviceHighThroughputWithRegistryEntryID:"), id)
	return rv
}
func (d DIAttachParams) IsDeviceSolidStateWithRegistryEntryID(id uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isDeviceSolidStateWithRegistryEntryID:"), id)
	return rv
}
func (d DIAttachParams) ReOpenIfWritableWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("reOpenIfWritableWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("reOpenIfWritableWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIAttachParams) ToDI1ParamsWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("toDI1ParamsWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DIAttachParams) UpdateStatFSWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("updateStatFSWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("updateStatFSWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIAttachParams) InitWithURLShadowURLsError(url foundation.NSURL, shadowURLs foundation.INSArray) (DIAttachParams, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithURL:shadowURLs:error:"), url, shadowURLs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIAttachParams{}, foundation.NSErrorFrom(errorPtr)
	}
	return DIAttachParamsFromID(rv), nil

}
func (d DIAttachParams) InitWithExistingParamsError(params IDIAttachParams) (DIAttachParams, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithExistingParams:error:"), params, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIAttachParams{}, foundation.NSErrorFrom(errorPtr)
	}
	return DIAttachParamsFromID(rv), nil

}

func (_DIAttachParamsClass DIAttachParamsClass) CopyWithURLOutURLStrMaxLenError(url foundation.NSURL, uRLStr string, len_ uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_DIAttachParamsClass.class), objc.Sel("copyWithURL:outURLStr:maxLen:error:"), url, unsafe.Pointer(unsafe.StringData(uRLStr+"\x00")), len_, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("copyWithURL:outURLStr:maxLen:error: returned NO with nil NSError")
	}
	return rv, nil

}

func (d DIAttachParams) AutoMount() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("autoMount"))
	return rv
}
func (d DIAttachParams) SetAutoMount(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAutoMount:"), value)
}
func (d DIAttachParams) CommandSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("commandSize"))
	return rv
}
func (d DIAttachParams) SetCommandSize(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCommandSize:"), value)
}
func (d DIAttachParams) CustomCacheURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("customCacheURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (d DIAttachParams) SetCustomCacheURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCustomCacheURL:"), value)
}
func (d DIAttachParams) EmulateExternalDisk() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("emulateExternalDisk"))
	return rv
}
func (d DIAttachParams) SetEmulateExternalDisk(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEmulateExternalDisk:"), value)
}
func (d DIAttachParams) FileMode() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("fileMode"))
	return rv
}
func (d DIAttachParams) SetFileMode(value int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFileMode:"), value)
}
func (d DIAttachParams) HandleRefCount() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("handleRefCount"))
	return rv
}
func (d DIAttachParams) SetHandleRefCount(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHandleRefCount:"), value)
}
func (d DIAttachParams) InputMountedFrom() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("inputMountedFrom"))
	return foundation.NSStringFromID(rv).String()
}
func (d DIAttachParams) SetInputMountedFrom(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInputMountedFrom:"), objc.String(value))
}
func (d DIAttachParams) OnDiskCache() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("onDiskCache"))
	return rv
}
func (d DIAttachParams) SetOnDiskCache(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setOnDiskCache:"), value)
}
func (d DIAttachParams) RegEntryID() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("regEntryID"))
	return rv
}
func (d DIAttachParams) SetRegEntryID(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRegEntryID:"), value)
}
func (d DIAttachParams) ShouldValidateShadows() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("shouldValidateShadows"))
	return rv
}
func (d DIAttachParams) SetShouldValidateShadows(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShouldValidateShadows:"), value)
}
func (d DIAttachParams) SingleInstanceDaemon() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("singleInstanceDaemon"))
	return rv
}
func (d DIAttachParams) SetSingleInstanceDaemon(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSingleInstanceDaemon:"), value)
}
func (d DIAttachParams) SuppressSsdFlags() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("suppressSsdFlags"))
	return rv
}
func (d DIAttachParams) SetSuppressSsdFlags(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSuppressSsdFlags:"), value)
}
func (d DIAttachParams) UniqueDevice() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("uniqueDevice"))
	return rv
}
func (d DIAttachParams) SetUniqueDevice(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setUniqueDevice:"), value)
}
func (d DIAttachParams) InputStatFS() IDIStatFS {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("inputStatFS"))
	return DIStatFSFromID(objc.ID(rv))
}
func (d DIAttachParams) SetInputStatFS(value IDIStatFS) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInputStatFS:"), value)
}
