// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUClassPatternMatcher] class.
var (
	_DvtVMUClassPatternMatcherClass     DvtVMUClassPatternMatcherClass
	_DvtVMUClassPatternMatcherClassOnce sync.Once
)

func getDvtVMUClassPatternMatcherClass() DvtVMUClassPatternMatcherClass {
	_DvtVMUClassPatternMatcherClassOnce.Do(func() {
		_DvtVMUClassPatternMatcherClass = DvtVMUClassPatternMatcherClass{class: objc.GetClass("DVT_VMUClassPatternMatcher")}
	})
	return _DvtVMUClassPatternMatcherClass
}

// GetDvtVMUClassPatternMatcherClass returns the class object for DVT_VMUClassPatternMatcher.
func GetDvtVMUClassPatternMatcherClass() DvtVMUClassPatternMatcherClass {
	return getDvtVMUClassPatternMatcherClass()
}

type DvtVMUClassPatternMatcherClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUClassPatternMatcherClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUClassPatternMatcherClass) Alloc() DvtVMUClassPatternMatcher {
	rv := objc.SendIfResponds[DvtVMUClassPatternMatcher](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUClassPatternMatcher.IsMatchingKindOfClass]
//   - [DvtVMUClassPatternMatcher.Dealloc]
//   - [DvtVMUClassPatternMatcher.ResetCachedMatches]
//   - [DvtVMUClassPatternMatcher._parseMallocSizePatternError]
//   - [DvtVMUClassPatternMatcher._regexMatchesName]
//   - [DvtVMUClassPatternMatcher._matchesClassInfo]
//   - [DvtVMUClassPatternMatcher.MatchesNodeDetailsOrNodeDescription]
//   - [DvtVMUClassPatternMatcher.InitWithPatternForArgumentError]
//   - [DvtVMUClassPatternMatcher.MatchingKindOfClass]
//   - [DvtVMUClassPatternMatcher.SetMatchingKindOfClass]
type DvtVMUClassPatternMatcher struct {
	objectivec.Object
}

// DvtVMUClassPatternMatcherFromID constructs a [DvtVMUClassPatternMatcher] from an objc.ID.
func DvtVMUClassPatternMatcherFromID(id objc.ID) DvtVMUClassPatternMatcher {
	return DvtVMUClassPatternMatcher{objectivec.Object{ID: id}}
}

// DVT_VMUClassPatternMatcherFromID is an alias for [DvtVMUClassPatternMatcherFromID] for cross-framework compatibility.
func DVT_VMUClassPatternMatcherFromID(id objc.ID) DvtVMUClassPatternMatcher {
	return DvtVMUClassPatternMatcherFromID(id)
}

// Ensure DvtVMUClassPatternMatcher implements IDvtVMUClassPatternMatcher.
var _ IDvtVMUClassPatternMatcher = DvtVMUClassPatternMatcher{}

// An interface definition for the [DvtVMUClassPatternMatcher] class.
//
// # Methods
//
//   - [IDvtVMUClassPatternMatcher.IsMatchingKindOfClass]
//   - [IDvtVMUClassPatternMatcher.Dealloc]
//   - [IDvtVMUClassPatternMatcher.ResetCachedMatches]
//   - [IDvtVMUClassPatternMatcher._parseMallocSizePatternError]
//   - [IDvtVMUClassPatternMatcher._regexMatchesName]
//   - [IDvtVMUClassPatternMatcher._matchesClassInfo]
//   - [IDvtVMUClassPatternMatcher.MatchesNodeDetailsOrNodeDescription]
//   - [IDvtVMUClassPatternMatcher.InitWithPatternForArgumentError]
//   - [IDvtVMUClassPatternMatcher.MatchingKindOfClass]
//   - [IDvtVMUClassPatternMatcher.SetMatchingKindOfClass]
type IDvtVMUClassPatternMatcher interface {
	objectivec.IObject

	// Topic: Methods

	IsMatchingKindOfClass() bool
	Dealloc()
	ResetCachedMatches()
	_parseMallocSizePatternError(pattern objectivec.IObject) (bool, error)
	_regexMatchesName(_regex *kernel.ID, name objectivec.IObject) bool
	_matchesClassInfo(info objectivec.IObject) bool
	MatchesNodeDetailsOrNodeDescription(details unsafe.Pointer, description objectivec.IObject) bool
	InitWithPatternForArgumentError(pattern objectivec.IObject, argument objectivec.IObject) (DvtVMUClassPatternMatcher, error)
	MatchingKindOfClass() bool
	SetMatchingKindOfClass(value bool)
}

// Init initializes the instance.
func (d DvtVMUClassPatternMatcher) Init() DvtVMUClassPatternMatcher {
	rv := objc.SendIfResponds[DvtVMUClassPatternMatcher](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUClassPatternMatcher) Autorelease() DvtVMUClassPatternMatcher {
	rv := objc.SendIfResponds[DvtVMUClassPatternMatcher](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUClassPatternMatcher creates a new DvtVMUClassPatternMatcher instance.
func NewDvtVMUClassPatternMatcher() DvtVMUClassPatternMatcher {
	class := getDvtVMUClassPatternMatcherClass()
	rv := objc.SendIfResponds[DvtVMUClassPatternMatcher](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUClassPatternMatcherWithPatternForArgumentError(pattern objectivec.IObject, argument objectivec.IObject) (DvtVMUClassPatternMatcher, error) {
	var errorPtr objc.ID
	instance := getDvtVMUClassPatternMatcherClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPattern:forArgument:error:"), pattern, argument, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DvtVMUClassPatternMatcher{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DvtVMUClassPatternMatcher{}, objc.ErrInitFailed
	}
	return DvtVMUClassPatternMatcherFromID(rv), nil
}

func (d DvtVMUClassPatternMatcher) IsMatchingKindOfClass() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isMatchingKindOfClass"))
	return rv
}
func (d DvtVMUClassPatternMatcher) Dealloc() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("dealloc"))
}
func (d DvtVMUClassPatternMatcher) ResetCachedMatches() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("resetCachedMatches"))
}
func (d DvtVMUClassPatternMatcher) _parseMallocSizePatternError(pattern objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](d.ID, objc.Sel("_parseMallocSizePattern:error:"), pattern, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_parseMallocSizePattern:error: returned NO with nil NSError")
	}
	return rv, nil

}

// ParseMallocSizePatternError is an exported wrapper for the private method _parseMallocSizePatternError.
func (d DvtVMUClassPatternMatcher) ParseMallocSizePatternError(pattern objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_parseMallocSizePattern:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_parseMallocSizePattern:error:"}
		return false, err
	}
	return d._parseMallocSizePatternError(pattern)
}

// CanParseMallocSizePatternError reports whether the receiver responds to the private selector _parseMallocSizePattern:error:.
func (d DvtVMUClassPatternMatcher) CanParseMallocSizePatternError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_parseMallocSizePattern:error:"))
}
func (d DvtVMUClassPatternMatcher) _regexMatchesName(_regex *kernel.ID, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_regex:matchesName:"), unsafe.Pointer(_regex), name)
	return rv
}

// RegexMatchesName is an exported wrapper for the private method _regexMatchesName.
func (d DvtVMUClassPatternMatcher) RegexMatchesName(_regex *kernel.ID, name objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_regex:matchesName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_regex:matchesName:"}
		return false, err
	}
	return d._regexMatchesName(_regex, name), nil
}

// CanRegexMatchesName reports whether the receiver responds to the private selector _regex:matchesName:.
func (d DvtVMUClassPatternMatcher) CanRegexMatchesName() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_regex:matchesName:"))
}
func (d DvtVMUClassPatternMatcher) _matchesClassInfo(info objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_matchesClassInfo:"), info)
	return rv
}

// MatchesClassInfo is an exported wrapper for the private method _matchesClassInfo.
func (d DvtVMUClassPatternMatcher) MatchesClassInfo(info objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_matchesClassInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_matchesClassInfo:"}
		return false, err
	}
	return d._matchesClassInfo(info), nil
}

// CanMatchesClassInfo reports whether the receiver responds to the private selector _matchesClassInfo:.
func (d DvtVMUClassPatternMatcher) CanMatchesClassInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_matchesClassInfo:"))
}
func (d DvtVMUClassPatternMatcher) MatchesNodeDetailsOrNodeDescription(details unsafe.Pointer, description objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("matchesNodeDetails:orNodeDescription:"), details, description)
	return rv
}
func (d DvtVMUClassPatternMatcher) InitWithPatternForArgumentError(pattern objectivec.IObject, argument objectivec.IObject) (DvtVMUClassPatternMatcher, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](d.ID, objc.Sel("initWithPattern:forArgument:error:"), pattern, argument, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(DvtVMUClassPatternMatcher), foundation.NSErrorFrom(errorPtr)
	}
	return DvtVMUClassPatternMatcherFromID(rv), nil

}

func (d DvtVMUClassPatternMatcher) MatchingKindOfClass() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("matchingKindOfClass"))
	return rv
}
func (d DvtVMUClassPatternMatcher) SetMatchingKindOfClass(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMatchingKindOfClass:"), value)
}
