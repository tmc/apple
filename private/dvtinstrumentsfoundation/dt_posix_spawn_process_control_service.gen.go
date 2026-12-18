// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTPosixSpawnProcessControlService] class.
var (
	_DTPosixSpawnProcessControlServiceClass     DTPosixSpawnProcessControlServiceClass
	_DTPosixSpawnProcessControlServiceClassOnce sync.Once
)

func getDTPosixSpawnProcessControlServiceClass() DTPosixSpawnProcessControlServiceClass {
	_DTPosixSpawnProcessControlServiceClassOnce.Do(func() {
		_DTPosixSpawnProcessControlServiceClass = DTPosixSpawnProcessControlServiceClass{class: objc.GetClass("DTPosixSpawnProcessControlService")}
	})
	return _DTPosixSpawnProcessControlServiceClass
}

// GetDTPosixSpawnProcessControlServiceClass returns the class object for DTPosixSpawnProcessControlService.
func GetDTPosixSpawnProcessControlServiceClass() DTPosixSpawnProcessControlServiceClass {
	return getDTPosixSpawnProcessControlServiceClass()
}

type DTPosixSpawnProcessControlServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTPosixSpawnProcessControlServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTPosixSpawnProcessControlServiceClass) Alloc() DTPosixSpawnProcessControlService {
	rv := objc.SendIfResponds[DTPosixSpawnProcessControlService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTPosixSpawnProcessControlService struct {
	DTProcessControlService
}

// DTPosixSpawnProcessControlServiceFromID constructs a [DTPosixSpawnProcessControlService] from an objc.ID.
func DTPosixSpawnProcessControlServiceFromID(id objc.ID) DTPosixSpawnProcessControlService {
	return DTPosixSpawnProcessControlService{DTProcessControlService: DTProcessControlServiceFromID(id)}
}

// Ensure DTPosixSpawnProcessControlService implements IDTPosixSpawnProcessControlService.
var _ IDTPosixSpawnProcessControlService = DTPosixSpawnProcessControlService{}

// An interface definition for the [DTPosixSpawnProcessControlService] class.
type IDTPosixSpawnProcessControlService interface {
	IDTProcessControlService
}

// Init initializes the instance.
func (d DTPosixSpawnProcessControlService) Init() DTPosixSpawnProcessControlService {
	rv := objc.SendIfResponds[DTPosixSpawnProcessControlService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTPosixSpawnProcessControlService) Autorelease() DTPosixSpawnProcessControlService {
	rv := objc.SendIfResponds[DTPosixSpawnProcessControlService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTPosixSpawnProcessControlService creates a new DTPosixSpawnProcessControlService instance.
func NewDTPosixSpawnProcessControlService() DTPosixSpawnProcessControlService {
	class := getDTPosixSpawnProcessControlServiceClass()
	rv := objc.SendIfResponds[DTPosixSpawnProcessControlService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTPosixSpawnProcessControlServiceWithChannel(channel objectivec.IObject) DTPosixSpawnProcessControlService {
	instance := getDTPosixSpawnProcessControlServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTPosixSpawnProcessControlService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTPosixSpawnProcessControlServiceFromID(rv)
}

func (_DTPosixSpawnProcessControlServiceClass DTPosixSpawnProcessControlServiceClass) PosixSpawnWithPathEnvironmentArgumentsOptionsFileDescriptorHandler(path objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject, handler VoidHandler) int32 {
	_block4, _cleanup4 := NewVoidBlock(handler)
	defer _cleanup4()
	rv := objc.SendIfResponds[int32](objc.ID(_DTPosixSpawnProcessControlServiceClass.class), objc.Sel("posixSpawnWithPath:environment:arguments:options:fileDescriptorHandler:"), path, environment, arguments, options, _block4)
	return rv
}

// PosixSpawnWithPathEnvironmentArgumentsOptionsFileDescriptorHandlerSync is a synchronous wrapper around [DTPosixSpawnProcessControlService.PosixSpawnWithPathEnvironmentArgumentsOptionsFileDescriptorHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (dc DTPosixSpawnProcessControlServiceClass) PosixSpawnWithPathEnvironmentArgumentsOptionsFileDescriptorHandlerSync(ctx context.Context, path objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	dc.PosixSpawnWithPathEnvironmentArgumentsOptionsFileDescriptorHandler(path, environment, arguments, options, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
