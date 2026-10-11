// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"unsafe"

	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// KTDataProvider protocol.
type KTDataProvider interface {
	objectivec.IObject

	// ShouldInitializeWithLoggerMachineOptionsError protocol.
	ShouldInitializeWithLoggerMachineOptionsError(logger objectivec.IObject, machine *kernel.ID, options objectivec.IObject) (bool, error)

	// ShouldStartTracingWithConfigurationError protocol.
	ShouldStartTracingWithConfigurationError(configuration *kernel.ID) (bool, error)

	// WillFinishWithCatalogFile protocol.
	WillFinishWithCatalogFile(catalog unsafe.Pointer, file *kernel.ID)

	// PostprocessingCompleteWithFile protocol.
	PostprocessingCompleteWithFile(file *kernel.ID)

	// ConfigurePostprocessingWithSession protocol.
	ConfigurePostprocessingWithSession(session *kernel.ID)

	// ConfigureWithSession protocol.
	ConfigureWithSession(session *kernel.ID)

	// DescribeChunk protocol.
	DescribeChunk(chunk unsafe.Pointer) objectivec.IObject

	// DidStartTracingToFile protocol.
	DidStartTracingToFile(file *kernel.ID)

	// DidStopTracingToFile protocol.
	DidStopTracingToFile(file *kernel.ID)

	// ShouldAmendWithFileError protocol.
	ShouldAmendWithFileError(file *kernel.ID) (bool, error)

	// ShouldTargetProcessError protocol.
	ShouldTargetProcessError(process unsafe.Pointer) (bool, error)

	// WillEndTracing protocol.
	WillEndTracing()

	// WillEndTracingToFile protocol.
	WillEndTracingToFile(file *kernel.ID)

	// WillStartTracingToFile protocol.
	WillStartTracingToFile(file *kernel.ID)
}

// KTDataProviderObject wraps an existing Objective-C object that conforms to the KTDataProvider protocol.
type KTDataProviderObject struct {
	objectivec.Object
}

func (o KTDataProviderObject) BaseObject() objectivec.Object {
	return o.Object
}

// KTDataProviderObjectFromID constructs a [KTDataProviderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func KTDataProviderObjectFromID(id objc.ID) KTDataProviderObject {
	return KTDataProviderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o KTDataProviderObject) ShouldInitializeWithLoggerMachineOptionsError(logger objectivec.IObject, machine *kernel.ID, options objectivec.IObject) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("shouldInitializeWithLogger:machine:options:error:"), logger, unsafe.Pointer(machine), options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o KTDataProviderObject) ShouldStartTracingWithConfigurationError(configuration *kernel.ID) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("shouldStartTracingWithConfiguration:error:"), unsafe.Pointer(configuration))
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o KTDataProviderObject) WillFinishWithCatalogFile(catalog unsafe.Pointer, file *kernel.ID) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("willFinishWithCatalog:file:"), catalog, unsafe.Pointer(file))
}
func (o KTDataProviderObject) PostprocessingCompleteWithFile(file *kernel.ID) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("postprocessingCompleteWithFile:"), unsafe.Pointer(file))
}
func (o KTDataProviderObject) ConfigurePostprocessingWithSession(session *kernel.ID) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("configurePostprocessingWithSession:"), unsafe.Pointer(session))
}
func (o KTDataProviderObject) ConfigureWithSession(session *kernel.ID) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("configureWithSession:"), unsafe.Pointer(session))
}
func (o KTDataProviderObject) DescribeChunk(chunk unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("describeChunk:"), chunk)
	return objectivec.Object{ID: rv}
}
func (o KTDataProviderObject) DidStartTracingToFile(file *kernel.ID) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("didStartTracingToFile:"), unsafe.Pointer(file))
}
func (o KTDataProviderObject) DidStopTracingToFile(file *kernel.ID) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("didStopTracingToFile:"), unsafe.Pointer(file))
}
func (o KTDataProviderObject) ShouldAmendWithFileError(file *kernel.ID) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("shouldAmendWithFile:error:"), unsafe.Pointer(file))
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o KTDataProviderObject) ShouldTargetProcessError(process unsafe.Pointer) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("shouldTargetProcess:error:"), process)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o KTDataProviderObject) WillEndTracing() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("willEndTracing"))
}
func (o KTDataProviderObject) WillEndTracingToFile(file *kernel.ID) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("willEndTracingToFile:"), unsafe.Pointer(file))
}
func (o KTDataProviderObject) WillStartTracingToFile(file *kernel.ID) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("willStartTracingToFile:"), unsafe.Pointer(file))
}
