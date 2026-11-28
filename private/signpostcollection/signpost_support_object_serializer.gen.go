// Code generated from Apple documentation for signpostcollection. DO NOT EDIT.

package signpostcollection

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/signpostsupport"
)

// The class instance for the [SignpostSupportObjectSerializer] class.
var (
	_SignpostSupportObjectSerializerClass     SignpostSupportObjectSerializerClass
	_SignpostSupportObjectSerializerClassOnce sync.Once
)

func getSignpostSupportObjectSerializerClass() SignpostSupportObjectSerializerClass {
	_SignpostSupportObjectSerializerClassOnce.Do(func() {
		_SignpostSupportObjectSerializerClass = SignpostSupportObjectSerializerClass{class: objc.GetClass("SignpostSupportObjectSerializer")}
	})
	return _SignpostSupportObjectSerializerClass
}

// GetSignpostSupportObjectSerializerClass returns the class object for SignpostSupportObjectSerializer.
func GetSignpostSupportObjectSerializerClass() SignpostSupportObjectSerializerClass {
	return getSignpostSupportObjectSerializerClass()
}

type SignpostSupportObjectSerializerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportObjectSerializerClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportObjectSerializerClass) Alloc() SignpostSupportObjectSerializer {
	rv := objc.SendIfResponds[SignpostSupportObjectSerializer](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportObjectSerializer._dataArrayForSignpostSupportObjectArrayErrorOut]
//   - [SignpostSupportObjectSerializer._hasProcessingBlocks]
//   - [SignpostSupportObjectSerializer._sanityCheckParameters]
//   - [SignpostSupportObjectSerializer.Extractor]
//   - [SignpostSupportObjectSerializer.SetExtractor]
//   - [SignpostSupportObjectSerializer.FilterConfiguration]
//   - [SignpostSupportObjectSerializer.SetFilterConfiguration]
//   - [SignpostSupportObjectSerializer.MaxBatchSize]
//   - [SignpostSupportObjectSerializer.SetMaxBatchSize]
//   - [SignpostSupportObjectSerializer.MaxBytesSize]
//   - [SignpostSupportObjectSerializer.SetMaxBytesSize]
//   - [SignpostSupportObjectSerializer.OutstandingLogMessage]
//   - [SignpostSupportObjectSerializer.SetOutstandingLogMessage]
//   - [SignpostSupportObjectSerializer.OutstandingSignpostObjects]
//   - [SignpostSupportObjectSerializer.SetOutstandingSignpostObjects]
//   - [SignpostSupportObjectSerializer.RedactPrivacySensitiveData]
//   - [SignpostSupportObjectSerializer.SetRedactPrivacySensitiveData]
//   - [SignpostSupportObjectSerializer.SerializeLogArchiveWithPathStartDateEndDateErrorOut]
//   - [SignpostSupportObjectSerializer.SerializeNotificationsWithIntervalTimeoutInSecondsErrorOut]
//   - [SignpostSupportObjectSerializer.SetSerializedLogMessageBlock]
//   - [SignpostSupportObjectSerializer.SetSerializedSignpostEventBlock]
type SignpostSupportObjectSerializer struct {
	objectivec.Object
}

// SignpostSupportObjectSerializerFromID constructs a [SignpostSupportObjectSerializer] from an objc.ID.
func SignpostSupportObjectSerializerFromID(id objc.ID) SignpostSupportObjectSerializer {
	return SignpostSupportObjectSerializer{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportObjectSerializer implements ISignpostSupportObjectSerializer.
var _ ISignpostSupportObjectSerializer = SignpostSupportObjectSerializer{}

// An interface definition for the [SignpostSupportObjectSerializer] class.
//
// # Methods
//
//   - [ISignpostSupportObjectSerializer._dataArrayForSignpostSupportObjectArrayErrorOut]
//   - [ISignpostSupportObjectSerializer._hasProcessingBlocks]
//   - [ISignpostSupportObjectSerializer._sanityCheckParameters]
//   - [ISignpostSupportObjectSerializer.Extractor]
//   - [ISignpostSupportObjectSerializer.SetExtractor]
//   - [ISignpostSupportObjectSerializer.FilterConfiguration]
//   - [ISignpostSupportObjectSerializer.SetFilterConfiguration]
//   - [ISignpostSupportObjectSerializer.MaxBatchSize]
//   - [ISignpostSupportObjectSerializer.SetMaxBatchSize]
//   - [ISignpostSupportObjectSerializer.MaxBytesSize]
//   - [ISignpostSupportObjectSerializer.SetMaxBytesSize]
//   - [ISignpostSupportObjectSerializer.OutstandingLogMessage]
//   - [ISignpostSupportObjectSerializer.SetOutstandingLogMessage]
//   - [ISignpostSupportObjectSerializer.OutstandingSignpostObjects]
//   - [ISignpostSupportObjectSerializer.SetOutstandingSignpostObjects]
//   - [ISignpostSupportObjectSerializer.RedactPrivacySensitiveData]
//   - [ISignpostSupportObjectSerializer.SetRedactPrivacySensitiveData]
//   - [ISignpostSupportObjectSerializer.SerializeLogArchiveWithPathStartDateEndDateErrorOut]
//   - [ISignpostSupportObjectSerializer.SerializeNotificationsWithIntervalTimeoutInSecondsErrorOut]
//   - [ISignpostSupportObjectSerializer.SetSerializedLogMessageBlock]
//   - [ISignpostSupportObjectSerializer.SetSerializedSignpostEventBlock]
type ISignpostSupportObjectSerializer interface {
	objectivec.IObject

	// Topic: Methods

	_dataArrayForSignpostSupportObjectArrayErrorOut(array objectivec.IObject, out []objectivec.IObject) objectivec.IObject
	_hasProcessingBlocks() bool
	_sanityCheckParameters() objectivec.IObject
	Extractor() signpostsupport.SignpostSupportObjectExtractor
	SetExtractor(value signpostsupport.SignpostSupportObjectExtractor)
	FilterConfiguration() ISignpostSerializationFilterConfiguration
	SetFilterConfiguration(value ISignpostSerializationFilterConfiguration)
	MaxBatchSize() uint64
	SetMaxBatchSize(value uint64)
	MaxBytesSize() uint64
	SetMaxBytesSize(value uint64)
	OutstandingLogMessage() foundation.INSArray
	SetOutstandingLogMessage(value foundation.INSArray)
	OutstandingSignpostObjects() foundation.INSArray
	SetOutstandingSignpostObjects(value foundation.INSArray)
	RedactPrivacySensitiveData() bool
	SetRedactPrivacySensitiveData(value bool)
	SerializeLogArchiveWithPathStartDateEndDateErrorOut(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, out []objectivec.IObject) bool
	SerializeNotificationsWithIntervalTimeoutInSecondsErrorOut(seconds uint64, out []objectivec.IObject) bool
	SetSerializedLogMessageBlock(block VoidHandler)
	SetSerializedSignpostEventBlock(block VoidHandler)
}

// Init initializes the instance.
func (s SignpostSupportObjectSerializer) Init() SignpostSupportObjectSerializer {
	rv := objc.SendIfResponds[SignpostSupportObjectSerializer](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportObjectSerializer) Autorelease() SignpostSupportObjectSerializer {
	rv := objc.SendIfResponds[SignpostSupportObjectSerializer](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportObjectSerializer creates a new SignpostSupportObjectSerializer instance.
func NewSignpostSupportObjectSerializer() SignpostSupportObjectSerializer {
	class := getSignpostSupportObjectSerializerClass()
	rv := objc.SendIfResponds[SignpostSupportObjectSerializer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostSupportObjectSerializer) _dataArrayForSignpostSupportObjectArrayErrorOut(array objectivec.IObject, out []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dataArrayForSignpostSupportObjectArray:errorOut:"), array, objectivec.IObjectSliceToNSArray(out))
	return objectivec.Object{ID: rv}
}

// DataArrayForSignpostSupportObjectArrayErrorOut is an exported wrapper for the private method _dataArrayForSignpostSupportObjectArrayErrorOut.
func (s SignpostSupportObjectSerializer) DataArrayForSignpostSupportObjectArrayErrorOut(array objectivec.IObject, out []objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_dataArrayForSignpostSupportObjectArray:errorOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dataArrayForSignpostSupportObjectArray:errorOut:"}
		return nil, err
	}
	return s._dataArrayForSignpostSupportObjectArrayErrorOut(array, out), nil
}

// CanDataArrayForSignpostSupportObjectArrayErrorOut reports whether the receiver responds to the private selector _dataArrayForSignpostSupportObjectArray:errorOut:.
func (s SignpostSupportObjectSerializer) CanDataArrayForSignpostSupportObjectArrayErrorOut() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_dataArrayForSignpostSupportObjectArray:errorOut:"))
}
func (s SignpostSupportObjectSerializer) _hasProcessingBlocks() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasProcessingBlocks"))
	return rv
}

// HasProcessingBlocks is an exported wrapper for the private method _hasProcessingBlocks.
func (s SignpostSupportObjectSerializer) HasProcessingBlocks() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasProcessingBlocks")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasProcessingBlocks"}
		return false, err
	}
	return s._hasProcessingBlocks(), nil
}

// CanHasProcessingBlocks reports whether the receiver responds to the private selector _hasProcessingBlocks.
func (s SignpostSupportObjectSerializer) CanHasProcessingBlocks() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasProcessingBlocks"))
}
func (s SignpostSupportObjectSerializer) _sanityCheckParameters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_sanityCheckParameters"))
	return objectivec.Object{ID: rv}
}

// SanityCheckParameters is an exported wrapper for the private method _sanityCheckParameters.
func (s SignpostSupportObjectSerializer) SanityCheckParameters() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_sanityCheckParameters")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sanityCheckParameters"}
		return nil, err
	}
	return s._sanityCheckParameters(), nil
}

// CanSanityCheckParameters reports whether the receiver responds to the private selector _sanityCheckParameters.
func (s SignpostSupportObjectSerializer) CanSanityCheckParameters() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_sanityCheckParameters"))
}
func (s SignpostSupportObjectSerializer) SerializeLogArchiveWithPathStartDateEndDateErrorOut(path objectivec.IObject, date objectivec.IObject, date2 objectivec.IObject, out []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("serializeLogArchiveWithPath:startDate:endDate:errorOut:"), path, date, date2, objectivec.IObjectSliceToNSArray(out))
	return rv
}
func (s SignpostSupportObjectSerializer) SerializeNotificationsWithIntervalTimeoutInSecondsErrorOut(seconds uint64, out []objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("serializeNotificationsWithIntervalTimeoutInSeconds:errorOut:"), seconds, objectivec.IObjectSliceToNSArray(out))
	return rv
}

var _signpostsupportobjectserializer_setserializedlogmessageblock_p0_key byte

func (s SignpostSupportObjectSerializer) SetSerializedLogMessageBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setSerializedLogMessageBlock:"), _block0)
}

var _signpostsupportobjectserializer_setserializedsignposteventblock_p0_key byte

func (s SignpostSupportObjectSerializer) SetSerializedSignpostEventBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("setSerializedSignpostEventBlock:"), _block0)
}

func (s SignpostSupportObjectSerializer) Extractor() signpostsupport.SignpostSupportObjectExtractor {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("extractor"))
	return signpostsupport.SignpostSupportObjectExtractorFromID(objc.ID(rv))
}
func (s SignpostSupportObjectSerializer) SetExtractor(value signpostsupport.SignpostSupportObjectExtractor) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setExtractor:"), value)
}
func (s SignpostSupportObjectSerializer) FilterConfiguration() ISignpostSerializationFilterConfiguration {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("filterConfiguration"))
	return SignpostSerializationFilterConfigurationFromID(objc.ID(rv))
}
func (s SignpostSupportObjectSerializer) SetFilterConfiguration(value ISignpostSerializationFilterConfiguration) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFilterConfiguration:"), value)
}
func (s SignpostSupportObjectSerializer) MaxBatchSize() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("maxBatchSize"))
	return rv
}
func (s SignpostSupportObjectSerializer) SetMaxBatchSize(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMaxBatchSize:"), value)
}
func (s SignpostSupportObjectSerializer) MaxBytesSize() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("maxBytesSize"))
	return rv
}
func (s SignpostSupportObjectSerializer) SetMaxBytesSize(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMaxBytesSize:"), value)
}
func (s SignpostSupportObjectSerializer) OutstandingLogMessage() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("outstandingLogMessage"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostSupportObjectSerializer) SetOutstandingLogMessage(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOutstandingLogMessage:"), value)
}
func (s SignpostSupportObjectSerializer) OutstandingSignpostObjects() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("outstandingSignpostObjects"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostSupportObjectSerializer) SetOutstandingSignpostObjects(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOutstandingSignpostObjects:"), value)
}
func (s SignpostSupportObjectSerializer) RedactPrivacySensitiveData() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("redactPrivacySensitiveData"))
	return rv
}
func (s SignpostSupportObjectSerializer) SetRedactPrivacySensitiveData(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRedactPrivacySensitiveData:"), value)
}

// SetSerializedLogMessageBlockSync is a synchronous wrapper around [SignpostSupportObjectSerializer.SetSerializedLogMessageBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectSerializer) SetSerializedLogMessageBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetSerializedLogMessageBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SetSerializedSignpostEventBlockSync is a synchronous wrapper around [SignpostSupportObjectSerializer.SetSerializedSignpostEventBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectSerializer) SetSerializedSignpostEventBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.SetSerializedSignpostEventBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
