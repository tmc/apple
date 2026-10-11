// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUClassPatternMatcher] class.
var (
	_VMUClassPatternMatcherClass     VMUClassPatternMatcherClass
	_VMUClassPatternMatcherClassOnce sync.Once
)

func getVMUClassPatternMatcherClass() VMUClassPatternMatcherClass {
	_VMUClassPatternMatcherClassOnce.Do(func() {
		_VMUClassPatternMatcherClass = VMUClassPatternMatcherClass{class: objc.GetClass("VMUClassPatternMatcher")}
	})
	return _VMUClassPatternMatcherClass
}

// GetVMUClassPatternMatcherClass returns the class object for VMUClassPatternMatcher.
func GetVMUClassPatternMatcherClass() VMUClassPatternMatcherClass {
	return getVMUClassPatternMatcherClass()
}

type VMUClassPatternMatcherClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUClassPatternMatcherClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUClassPatternMatcherClass) Alloc() VMUClassPatternMatcher {
	rv := objc.SendIfResponds[VMUClassPatternMatcher](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUClassPatternMatcher.Dealloc]
//   - [VMUClassPatternMatcher._matchesClassInfo]
//   - [VMUClassPatternMatcher._parseMallocSizePatternError]
//   - [VMUClassPatternMatcher._regexMatchesName]
//   - [VMUClassPatternMatcher.IsMatchingKindOfClass]
//   - [VMUClassPatternMatcher.MatchesNodeDetailsOrNodeDescription]
//   - [VMUClassPatternMatcher.ResetCachedMatches]
//   - [VMUClassPatternMatcher.InitWithPatternForArgumentError]
//   - [VMUClassPatternMatcher.MatchingKindOfClass]
//   - [VMUClassPatternMatcher.SetMatchingKindOfClass]
type VMUClassPatternMatcher struct {
	objectivec.Object
}

// VMUClassPatternMatcherFromID constructs a [VMUClassPatternMatcher] from an objc.ID.
func VMUClassPatternMatcherFromID(id objc.ID) VMUClassPatternMatcher {
	return VMUClassPatternMatcher{objectivec.Object{ID: id}}
}

// Ensure VMUClassPatternMatcher implements IVMUClassPatternMatcher.
var _ IVMUClassPatternMatcher = VMUClassPatternMatcher{}

// An interface definition for the [VMUClassPatternMatcher] class.
//
// # Methods
//
//   - [IVMUClassPatternMatcher.Dealloc]
//   - [IVMUClassPatternMatcher._matchesClassInfo]
//   - [IVMUClassPatternMatcher._parseMallocSizePatternError]
//   - [IVMUClassPatternMatcher._regexMatchesName]
//   - [IVMUClassPatternMatcher.IsMatchingKindOfClass]
//   - [IVMUClassPatternMatcher.MatchesNodeDetailsOrNodeDescription]
//   - [IVMUClassPatternMatcher.ResetCachedMatches]
//   - [IVMUClassPatternMatcher.InitWithPatternForArgumentError]
//   - [IVMUClassPatternMatcher.MatchingKindOfClass]
//   - [IVMUClassPatternMatcher.SetMatchingKindOfClass]
type IVMUClassPatternMatcher interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	_matchesClassInfo(info objectivec.IObject) bool
	_parseMallocSizePatternError(pattern objectivec.IObject) (bool, error)
	_regexMatchesName(_regex *kernel.ID, name objectivec.IObject) bool
	IsMatchingKindOfClass() bool
	MatchesNodeDetailsOrNodeDescription(details unsafe.Pointer, description objectivec.IObject) bool
	ResetCachedMatches()
	InitWithPatternForArgumentError(pattern objectivec.IObject, argument objectivec.IObject) (VMUClassPatternMatcher, error)
	MatchingKindOfClass() bool
	SetMatchingKindOfClass(value bool)
}

// Init initializes the instance.
func (v VMUClassPatternMatcher) Init() VMUClassPatternMatcher {
	rv := objc.SendIfResponds[VMUClassPatternMatcher](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUClassPatternMatcher) Autorelease() VMUClassPatternMatcher {
	rv := objc.SendIfResponds[VMUClassPatternMatcher](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUClassPatternMatcher creates a new VMUClassPatternMatcher instance.
func NewVMUClassPatternMatcher() VMUClassPatternMatcher {
	class := getVMUClassPatternMatcherClass()
	rv := objc.SendIfResponds[VMUClassPatternMatcher](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUClassPatternMatcherWithPatternForArgumentError(pattern objectivec.IObject, argument objectivec.IObject) (VMUClassPatternMatcher, error) {
	var errorPtr objc.ID
	instance := getVMUClassPatternMatcherClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPattern:forArgument:error:"), pattern, argument, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUClassPatternMatcher{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VMUClassPatternMatcher{}, objc.ErrInitFailed
	}
	return VMUClassPatternMatcherFromID(rv), nil
}

func (v VMUClassPatternMatcher) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUClassPatternMatcher) _matchesClassInfo(info objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_matchesClassInfo:"), info)
	return rv
}

// MatchesClassInfo is an exported wrapper for the private method _matchesClassInfo.
func (v VMUClassPatternMatcher) MatchesClassInfo(info objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_matchesClassInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_matchesClassInfo:"}
		return false, err
	}
	return v._matchesClassInfo(info), nil
}

// CanMatchesClassInfo reports whether the receiver responds to the private selector _matchesClassInfo:.
func (v VMUClassPatternMatcher) CanMatchesClassInfo() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_matchesClassInfo:"))
}
func (v VMUClassPatternMatcher) _parseMallocSizePatternError(pattern objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](v.ID, objc.Sel("_parseMallocSizePattern:error:"), pattern, unsafe.Pointer(&errorPtr))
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
func (v VMUClassPatternMatcher) ParseMallocSizePatternError(pattern objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_parseMallocSizePattern:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_parseMallocSizePattern:error:"}
		return false, err
	}
	return v._parseMallocSizePatternError(pattern)
}

// CanParseMallocSizePatternError reports whether the receiver responds to the private selector _parseMallocSizePattern:error:.
func (v VMUClassPatternMatcher) CanParseMallocSizePatternError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_parseMallocSizePattern:error:"))
}
func (v VMUClassPatternMatcher) _regexMatchesName(_regex *kernel.ID, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_regex:matchesName:"), unsafe.Pointer(_regex), name)
	return rv
}

// RegexMatchesName is an exported wrapper for the private method _regexMatchesName.
func (v VMUClassPatternMatcher) RegexMatchesName(_regex *kernel.ID, name objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_regex:matchesName:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_regex:matchesName:"}
		return false, err
	}
	return v._regexMatchesName(_regex, name), nil
}

// CanRegexMatchesName reports whether the receiver responds to the private selector _regex:matchesName:.
func (v VMUClassPatternMatcher) CanRegexMatchesName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_regex:matchesName:"))
}
func (v VMUClassPatternMatcher) IsMatchingKindOfClass() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isMatchingKindOfClass"))
	return rv
}
func (v VMUClassPatternMatcher) MatchesNodeDetailsOrNodeDescription(details unsafe.Pointer, description objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("matchesNodeDetails:orNodeDescription:"), details, description)
	return rv
}
func (v VMUClassPatternMatcher) ResetCachedMatches() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("resetCachedMatches"))
}
func (v VMUClassPatternMatcher) InitWithPatternForArgumentError(pattern objectivec.IObject, argument objectivec.IObject) (VMUClassPatternMatcher, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](v.ID, objc.Sel("initWithPattern:forArgument:error:"), pattern, argument, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return VMUClassPatternMatcher{}, foundation.NSErrorFrom(errorPtr)
	}
	return VMUClassPatternMatcherFromID(rv), nil

}

func (v VMUClassPatternMatcher) MatchingKindOfClass() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("matchingKindOfClass"))
	return rv
}
func (v VMUClassPatternMatcher) SetMatchingKindOfClass(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMatchingKindOfClass:"), value)
}
