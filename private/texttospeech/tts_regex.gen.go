// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TTSRegex] class.
var (
	_TTSRegexClass     TTSRegexClass
	_TTSRegexClassOnce sync.Once
)

func getTTSRegexClass() TTSRegexClass {
	_TTSRegexClassOnce.Do(func() {
		_TTSRegexClass = TTSRegexClass{class: objc.GetClass("TTSRegex")}
	})
	return _TTSRegexClass
}

// GetTTSRegexClass returns the class object for TTSRegex.
func GetTTSRegexClass() TTSRegexClass {
	return getTTSRegexClass()
}

type TTSRegexClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TTSRegexClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TTSRegexClass) Alloc() TTSRegex {
	rv := objc.SendIfResponds[TTSRegex](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [TTSRegex._matchFromOvectorMatchesStringLength]
//   - [TTSRegex.CompiledPCRERegex]
//   - [TTSRegex.SetCompiledPCRERegex]
//   - [TTSRegex.EnumerateMatchesInCStringLengthUsingBlock]
//   - [TTSRegex.EnumerateMatchesInCStringRangesUsingBlock]
//   - [TTSRegex.EnumerateMatchesInCStringStartOffsetLengthUsingBlock]
//   - [TTSRegex.MatchesInCStringLength]
//   - [TTSRegex.InitWithCStringPattern]
//   - [TTSRegex.InitWithCStringPatternOptions]
//   - [TTSRegex.InitWithPattern]
//   - [TTSRegex.InitWithPatternOptions]
//   - [TTSRegex.InitWithPerlPattern]
type TTSRegex struct {
	objectivec.Object
}

// TTSRegexFromID constructs a [TTSRegex] from an objc.ID.
func TTSRegexFromID(id objc.ID) TTSRegex {
	return TTSRegex{objectivec.Object{ID: id}}
}

// Ensure TTSRegex implements ITTSRegex.
var _ ITTSRegex = TTSRegex{}

// An interface definition for the [TTSRegex] class.
//
// # Methods
//
//   - [ITTSRegex._matchFromOvectorMatchesStringLength]
//   - [ITTSRegex.CompiledPCRERegex]
//   - [ITTSRegex.SetCompiledPCRERegex]
//   - [ITTSRegex.EnumerateMatchesInCStringLengthUsingBlock]
//   - [ITTSRegex.EnumerateMatchesInCStringRangesUsingBlock]
//   - [ITTSRegex.EnumerateMatchesInCStringStartOffsetLengthUsingBlock]
//   - [ITTSRegex.MatchesInCStringLength]
//   - [ITTSRegex.InitWithCStringPattern]
//   - [ITTSRegex.InitWithCStringPatternOptions]
//   - [ITTSRegex.InitWithPattern]
//   - [ITTSRegex.InitWithPatternOptions]
//   - [ITTSRegex.InitWithPerlPattern]
type ITTSRegex interface {
	objectivec.IObject

	// Topic: Methods

	_matchFromOvectorMatchesStringLength(ovector *uint64, matches int32, string_ string, length uint64) objectivec.IObject
	CompiledPCRERegex() Pcre2RealCode8Ref
	SetCompiledPCRERegex(value Pcre2RealCode8Ref)
	EnumerateMatchesInCStringLengthUsingBlock(cString string, length uint64, block VoidHandler)
	EnumerateMatchesInCStringRangesUsingBlock(cString string, ranges objectivec.IObject, block VoidHandler)
	EnumerateMatchesInCStringStartOffsetLengthUsingBlock(cString string, offset uint64, length uint64, block VoidHandler)
	MatchesInCStringLength(cString string, length uint64) objectivec.IObject
	InitWithCStringPattern(pattern string) TTSRegex
	InitWithCStringPatternOptions(pattern string, options uint64) TTSRegex
	InitWithPattern(pattern objectivec.IObject) TTSRegex
	InitWithPatternOptions(pattern objectivec.IObject, options uint64) TTSRegex
	InitWithPerlPattern(pattern objectivec.IObject) TTSRegex
}

// Init initializes the instance.
func (t TTSRegex) Init() TTSRegex {
	rv := objc.SendIfResponds[TTSRegex](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TTSRegex) Autorelease() TTSRegex {
	rv := objc.SendIfResponds[TTSRegex](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewTTSRegex creates a new TTSRegex instance.
func NewTTSRegex() TTSRegex {
	class := getTTSRegexClass()
	rv := objc.SendIfResponds[TTSRegex](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTTSRegexWithCStringPattern(pattern string) TTSRegex {
	instance := getTTSRegexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCStringPattern:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return TTSRegex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCStringPattern:"), unsafe.Pointer(unsafe.StringData(pattern+"\x00")))
	return TTSRegexFromID(rv)
}

func NewTTSRegexWithCStringPatternOptions(pattern string, options uint64) TTSRegex {
	instance := getTTSRegexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCStringPattern:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return TTSRegex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCStringPattern:options:"), unsafe.Pointer(unsafe.StringData(pattern+"\x00")), options)
	return TTSRegexFromID(rv)
}

func NewTTSRegexWithPattern(pattern objectivec.IObject) TTSRegex {
	instance := getTTSRegexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPattern:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return TTSRegex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPattern:"), pattern)
	return TTSRegexFromID(rv)
}

func NewTTSRegexWithPatternOptions(pattern objectivec.IObject, options uint64) TTSRegex {
	instance := getTTSRegexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPattern:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return TTSRegex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPattern:options:"), pattern, options)
	return TTSRegexFromID(rv)
}

func NewTTSRegexWithPerlPattern(pattern objectivec.IObject) TTSRegex {
	instance := getTTSRegexClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPerlPattern:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return TTSRegex{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPerlPattern:"), pattern)
	return TTSRegexFromID(rv)
}

func (t TTSRegex) _matchFromOvectorMatchesStringLength(ovector *uint64, matches int32, string_ string, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("_matchFromOvector:matches:string:length:"), unsafe.Pointer(ovector), matches, unsafe.Pointer(unsafe.StringData(string_+"\x00")), length)
	return objectivec.Object{ID: rv}
}

// MatchFromOvectorMatchesStringLength is an exported wrapper for the private method _matchFromOvectorMatchesStringLength.
func (t TTSRegex) MatchFromOvectorMatchesStringLength(ovector *uint64, matches int32, string_ string, length uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(t.ID, objc.Sel("_matchFromOvector:matches:string:length:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_matchFromOvector:matches:string:length:"}
		return nil, err
	}
	return t._matchFromOvectorMatchesStringLength(ovector, matches, string_, length), nil
}

// CanMatchFromOvectorMatchesStringLength reports whether the receiver responds to the private selector _matchFromOvector:matches:string:length:.
func (t TTSRegex) CanMatchFromOvectorMatchesStringLength() bool {
	return objc.RespondsToSelector(t.ID, objc.Sel("_matchFromOvector:matches:string:length:"))
}
func (t TTSRegex) EnumerateMatchesInCStringLengthUsingBlock(cString string, length uint64, block VoidHandler) {
	_block2, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("enumerateMatchesInCString:length:usingBlock:"), unsafe.Pointer(unsafe.StringData(cString+"\x00")), length, _block2)
}
func (t TTSRegex) EnumerateMatchesInCStringRangesUsingBlock(cString string, ranges objectivec.IObject, block VoidHandler) {
	_block2, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("enumerateMatchesInCString:ranges:usingBlock:"), unsafe.Pointer(unsafe.StringData(cString+"\x00")), ranges, _block2)
}
func (t TTSRegex) EnumerateMatchesInCStringStartOffsetLengthUsingBlock(cString string, offset uint64, length uint64, block VoidHandler) {
	_block3, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("enumerateMatchesInCString:startOffset:length:usingBlock:"), unsafe.Pointer(unsafe.StringData(cString+"\x00")), offset, length, _block3)
}
func (t TTSRegex) MatchesInCStringLength(cString string, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("matchesInCString:length:"), unsafe.Pointer(unsafe.StringData(cString+"\x00")), length)
	return objectivec.Object{ID: rv}
}
func (t TTSRegex) InitWithCStringPattern(pattern string) TTSRegex {
	rv := objc.SendIfResponds[TTSRegex](t.ID, objc.Sel("initWithCStringPattern:"), unsafe.Pointer(unsafe.StringData(pattern+"\x00")))
	return rv
}
func (t TTSRegex) InitWithCStringPatternOptions(pattern string, options uint64) TTSRegex {
	rv := objc.SendIfResponds[TTSRegex](t.ID, objc.Sel("initWithCStringPattern:options:"), unsafe.Pointer(unsafe.StringData(pattern+"\x00")), options)
	return rv
}
func (t TTSRegex) InitWithPattern(pattern objectivec.IObject) TTSRegex {
	rv := objc.SendIfResponds[TTSRegex](t.ID, objc.Sel("initWithPattern:"), pattern)
	return rv
}
func (t TTSRegex) InitWithPatternOptions(pattern objectivec.IObject, options uint64) TTSRegex {
	rv := objc.SendIfResponds[TTSRegex](t.ID, objc.Sel("initWithPattern:options:"), pattern, options)
	return rv
}
func (t TTSRegex) InitWithPerlPattern(pattern objectivec.IObject) TTSRegex {
	rv := objc.SendIfResponds[TTSRegex](t.ID, objc.Sel("initWithPerlPattern:"), pattern)
	return rv
}

func (t TTSRegex) CompiledPCRERegex() Pcre2RealCode8Ref {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("compiledPCRERegex"))
	return Pcre2RealCode8Ref(rv)
}
func (t TTSRegex) SetCompiledPCRERegex(value Pcre2RealCode8Ref) {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("setCompiledPCRERegex:"), value)
}

// EnumerateMatchesInCStringLengthUsingBlockSync is a synchronous wrapper around [TTSRegex.EnumerateMatchesInCStringLengthUsingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (t TTSRegex) EnumerateMatchesInCStringLengthUsingBlockSync(ctx context.Context, cString string, length uint64) error {
	done := make(chan struct{}, 1)
	t.EnumerateMatchesInCStringLengthUsingBlock(cString, length, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateMatchesInCStringRangesUsingBlockSync is a synchronous wrapper around [TTSRegex.EnumerateMatchesInCStringRangesUsingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (t TTSRegex) EnumerateMatchesInCStringRangesUsingBlockSync(ctx context.Context, cString string, ranges objectivec.IObject) error {
	done := make(chan struct{}, 1)
	t.EnumerateMatchesInCStringRangesUsingBlock(cString, ranges, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// EnumerateMatchesInCStringStartOffsetLengthUsingBlockSync is a synchronous wrapper around [TTSRegex.EnumerateMatchesInCStringStartOffsetLengthUsingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (t TTSRegex) EnumerateMatchesInCStringStartOffsetLengthUsingBlockSync(ctx context.Context, cString string, offset uint64, length uint64) error {
	done := make(chan struct{}, 1)
	t.EnumerateMatchesInCStringStartOffsetLengthUsingBlock(cString, offset, length, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
