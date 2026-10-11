// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportMetadataSegment] class.
var (
	_SignpostSupportMetadataSegmentClass     SignpostSupportMetadataSegmentClass
	_SignpostSupportMetadataSegmentClassOnce sync.Once
)

func getSignpostSupportMetadataSegmentClass() SignpostSupportMetadataSegmentClass {
	_SignpostSupportMetadataSegmentClassOnce.Do(func() {
		_SignpostSupportMetadataSegmentClass = SignpostSupportMetadataSegmentClass{class: objc.GetClass("SignpostSupportMetadataSegment")}
	})
	return _SignpostSupportMetadataSegmentClass
}

// GetSignpostSupportMetadataSegmentClass returns the class object for SignpostSupportMetadataSegment.
func GetSignpostSupportMetadataSegmentClass() SignpostSupportMetadataSegmentClass {
	return getSignpostSupportMetadataSegmentClass()
}

type SignpostSupportMetadataSegmentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportMetadataSegmentClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportMetadataSegmentClass) Alloc() SignpostSupportMetadataSegment {
	rv := objc.SendIfResponds[SignpostSupportMetadataSegment](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportMetadataSegment.MatchesPlaceholderTokenKeyValue]
//   - [SignpostSupportMetadataSegment._scalarTypeForArgumentObjectScalarTypeNumber]
//   - [SignpostSupportMetadataSegment.PlaceholderTokensForKey]
//   - [SignpostSupportMetadataSegment.HasPlaceholderToken]
//   - [SignpostSupportMetadataSegment._dictionaryRepresentationWithIsHumanReadableShouldRedactDidRedactOut]
//   - [SignpostSupportMetadataSegment.InitWithDictionary]
//   - [SignpostSupportMetadataSegment.InitWithArgumentObjectScalarTypeTypeNamespaceTypeTokensStringPrefixPrivacy]
//   - [SignpostSupportMetadataSegment.IsGenerator]
//   - [SignpostSupportMetadataSegment.ScalarType]
//   - [SignpostSupportMetadataSegment.TypeNamespace]
//   - [SignpostSupportMetadataSegment.Type]
//   - [SignpostSupportMetadataSegment.PlaceholderTokens]
//   - [SignpostSupportMetadataSegment.StringPrefix]
//   - [SignpostSupportMetadataSegment.Argument]
type SignpostSupportMetadataSegment struct {
	objectivec.Object
}

// SignpostSupportMetadataSegmentFromID constructs a [SignpostSupportMetadataSegment] from an objc.ID.
func SignpostSupportMetadataSegmentFromID(id objc.ID) SignpostSupportMetadataSegment {
	return SignpostSupportMetadataSegment{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportMetadataSegment implements ISignpostSupportMetadataSegment.
var _ ISignpostSupportMetadataSegment = SignpostSupportMetadataSegment{}

// An interface definition for the [SignpostSupportMetadataSegment] class.
//
// # Methods
//
//   - [ISignpostSupportMetadataSegment.MatchesPlaceholderTokenKeyValue]
//   - [ISignpostSupportMetadataSegment._scalarTypeForArgumentObjectScalarTypeNumber]
//   - [ISignpostSupportMetadataSegment.PlaceholderTokensForKey]
//   - [ISignpostSupportMetadataSegment.HasPlaceholderToken]
//   - [ISignpostSupportMetadataSegment._dictionaryRepresentationWithIsHumanReadableShouldRedactDidRedactOut]
//   - [ISignpostSupportMetadataSegment.InitWithDictionary]
//   - [ISignpostSupportMetadataSegment.InitWithArgumentObjectScalarTypeTypeNamespaceTypeTokensStringPrefixPrivacy]
//   - [ISignpostSupportMetadataSegment.IsGenerator]
//   - [ISignpostSupportMetadataSegment.ScalarType]
//   - [ISignpostSupportMetadataSegment.TypeNamespace]
//   - [ISignpostSupportMetadataSegment.Type]
//   - [ISignpostSupportMetadataSegment.PlaceholderTokens]
//   - [ISignpostSupportMetadataSegment.StringPrefix]
//   - [ISignpostSupportMetadataSegment.Argument]
type ISignpostSupportMetadataSegment interface {
	objectivec.IObject

	// Topic: Methods

	MatchesPlaceholderTokenKeyValue(key objectivec.IObject, value objectivec.IObject) bool
	_scalarTypeForArgumentObjectScalarTypeNumber(object objectivec.IObject, number objectivec.IObject) uint64
	PlaceholderTokensForKey(key objectivec.IObject) objectivec.IObject
	HasPlaceholderToken(token objectivec.IObject) bool
	_dictionaryRepresentationWithIsHumanReadableShouldRedactDidRedactOut(readable bool, redact bool, out *bool) objectivec.IObject
	InitWithDictionary(dictionary objectivec.IObject) SignpostSupportMetadataSegment
	InitWithArgumentObjectScalarTypeTypeNamespaceTypeTokensStringPrefixPrivacy(object objectivec.IObject, type_ uint64, _namespace objectivec.IObject, type_2 objectivec.IObject, tokens objectivec.IObject, prefix objectivec.IObject, privacy objectivec.IObject) SignpostSupportMetadataSegment
	IsGenerator() bool
	ScalarType() uint64
	TypeNamespace() string
	Type() string
	PlaceholderTokens() foundation.INSArray
	StringPrefix() string
	Argument() ISignpostSupportMessageArgument
}

// Init initializes the instance.
func (s SignpostSupportMetadataSegment) Init() SignpostSupportMetadataSegment {
	rv := objc.SendIfResponds[SignpostSupportMetadataSegment](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportMetadataSegment) Autorelease() SignpostSupportMetadataSegment {
	rv := objc.SendIfResponds[SignpostSupportMetadataSegment](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportMetadataSegment creates a new SignpostSupportMetadataSegment instance.
func NewSignpostSupportMetadataSegment() SignpostSupportMetadataSegment {
	class := getSignpostSupportMetadataSegmentClass()
	rv := objc.SendIfResponds[SignpostSupportMetadataSegment](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportMetadataSegmentWithArgumentObjectScalarTypeTypeNamespaceTypeTokensStringPrefixPrivacy(object objectivec.IObject, type_ uint64, _namespace objectivec.IObject, type_2 objectivec.IObject, tokens objectivec.IObject, prefix objectivec.IObject, privacy objectivec.IObject) SignpostSupportMetadataSegment {
	instance := getSignpostSupportMetadataSegmentClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArgumentObject:scalarType:typeNamespace:type:tokens:stringPrefix:privacy:"), object, type_, _namespace, type_2, tokens, prefix, privacy)
	return SignpostSupportMetadataSegmentFromID(rv)
}

func NewSignpostSupportMetadataSegmentWithDictionary(dictionary objectivec.IObject) SignpostSupportMetadataSegment {
	instance := getSignpostSupportMetadataSegmentClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostSupportMetadataSegmentFromID(rv)
}

func (s SignpostSupportMetadataSegment) MatchesPlaceholderTokenKeyValue(key objectivec.IObject, value objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("matchesPlaceholderTokenKey:value:"), key, value)
	return rv
}
func (s SignpostSupportMetadataSegment) _scalarTypeForArgumentObjectScalarTypeNumber(object objectivec.IObject, number objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_scalarTypeForArgumentObject:scalarTypeNumber:"), object, number)
	return rv
}

// ScalarTypeForArgumentObjectScalarTypeNumber is an exported wrapper for the private method _scalarTypeForArgumentObjectScalarTypeNumber.
func (s SignpostSupportMetadataSegment) ScalarTypeForArgumentObjectScalarTypeNumber(object objectivec.IObject, number objectivec.IObject) (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_scalarTypeForArgumentObject:scalarTypeNumber:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_scalarTypeForArgumentObject:scalarTypeNumber:"}
		return 0, err
	}
	return s._scalarTypeForArgumentObjectScalarTypeNumber(object, number), nil
}

// CanScalarTypeForArgumentObjectScalarTypeNumber reports whether the receiver responds to the private selector _scalarTypeForArgumentObject:scalarTypeNumber:.
func (s SignpostSupportMetadataSegment) CanScalarTypeForArgumentObjectScalarTypeNumber() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_scalarTypeForArgumentObject:scalarTypeNumber:"))
}
func (s SignpostSupportMetadataSegment) PlaceholderTokensForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("placeholderTokensForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportMetadataSegment) HasPlaceholderToken(token objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hasPlaceholderToken:"), token)
	return rv
}
func (s SignpostSupportMetadataSegment) _dictionaryRepresentationWithIsHumanReadableShouldRedactDidRedactOut(readable bool, redact bool, out *bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dictionaryRepresentationWithIsHumanReadable:shouldRedact:didRedactOut:"), readable, redact, out)
	return objectivec.Object{ID: rv}
}

// DictionaryRepresentationWithIsHumanReadableShouldRedactDidRedactOut is an exported wrapper for the private method _dictionaryRepresentationWithIsHumanReadableShouldRedactDidRedactOut.
func (s SignpostSupportMetadataSegment) DictionaryRepresentationWithIsHumanReadableShouldRedactDidRedactOut(readable bool, redact bool, out *bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_dictionaryRepresentationWithIsHumanReadable:shouldRedact:didRedactOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dictionaryRepresentationWithIsHumanReadable:shouldRedact:didRedactOut:"}
		return nil, err
	}
	return s._dictionaryRepresentationWithIsHumanReadableShouldRedactDidRedactOut(readable, redact, out), nil
}

// CanDictionaryRepresentationWithIsHumanReadableShouldRedactDidRedactOut reports whether the receiver responds to the private selector _dictionaryRepresentationWithIsHumanReadable:shouldRedact:didRedactOut:.
func (s SignpostSupportMetadataSegment) CanDictionaryRepresentationWithIsHumanReadableShouldRedactDidRedactOut() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_dictionaryRepresentationWithIsHumanReadable:shouldRedact:didRedactOut:"))
}
func (s SignpostSupportMetadataSegment) InitWithDictionary(dictionary objectivec.IObject) SignpostSupportMetadataSegment {
	rv := objc.SendIfResponds[SignpostSupportMetadataSegment](s.ID, objc.Sel("initWithDictionary:"), dictionary)
	return rv
}
func (s SignpostSupportMetadataSegment) InitWithArgumentObjectScalarTypeTypeNamespaceTypeTokensStringPrefixPrivacy(object objectivec.IObject, type_ uint64, _namespace objectivec.IObject, type_2 objectivec.IObject, tokens objectivec.IObject, prefix objectivec.IObject, privacy objectivec.IObject) SignpostSupportMetadataSegment {
	rv := objc.SendIfResponds[SignpostSupportMetadataSegment](s.ID, objc.Sel("initWithArgumentObject:scalarType:typeNamespace:type:tokens:stringPrefix:privacy:"), object, type_, _namespace, type_2, tokens, prefix, privacy)
	return rv
}

func (s SignpostSupportMetadataSegment) IsGenerator() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isGenerator"))
	return rv
}
func (s SignpostSupportMetadataSegment) ScalarType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("scalarType"))
	return rv
}
func (s SignpostSupportMetadataSegment) TypeNamespace() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("typeNamespace"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportMetadataSegment) Type() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportMetadataSegment) PlaceholderTokens() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("placeholderTokens"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostSupportMetadataSegment) StringPrefix() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stringPrefix"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostSupportMetadataSegment) Argument() ISignpostSupportMessageArgument {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("argument"))
	return SignpostSupportMessageArgumentFromID(objc.ID(rv))
}
