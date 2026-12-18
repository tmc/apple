// Code generated from Apple documentation for texttospeech. DO NOT EDIT.

package texttospeech

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TextToSpeechCoreSynthesisVoiceShim] class.
var (
	_TextToSpeechCoreSynthesisVoiceShimClass     TextToSpeechCoreSynthesisVoiceShimClass
	_TextToSpeechCoreSynthesisVoiceShimClassOnce sync.Once
)

func getTextToSpeechCoreSynthesisVoiceShimClass() TextToSpeechCoreSynthesisVoiceShimClass {
	_TextToSpeechCoreSynthesisVoiceShimClassOnce.Do(func() {
		_TextToSpeechCoreSynthesisVoiceShimClass = TextToSpeechCoreSynthesisVoiceShimClass{class: objc.GetClass("TextToSpeech.CoreSynthesisVoiceShim")}
	})
	return _TextToSpeechCoreSynthesisVoiceShimClass
}

// GetTextToSpeechCoreSynthesisVoiceShimClass returns the class object for TextToSpeech.CoreSynthesisVoiceShim.
func GetTextToSpeechCoreSynthesisVoiceShimClass() TextToSpeechCoreSynthesisVoiceShimClass {
	return getTextToSpeechCoreSynthesisVoiceShimClass()
}

type TextToSpeechCoreSynthesisVoiceShimClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TextToSpeechCoreSynthesisVoiceShimClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TextToSpeechCoreSynthesisVoiceShimClass) Alloc() TextToSpeechCoreSynthesisVoiceShim {
	rv := objc.SendIfResponds[TextToSpeechCoreSynthesisVoiceShim](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [TextToSpeechCoreSynthesisVoiceShim.CoreVoiceWithLanguageCode]
//   - [TextToSpeechCoreSynthesisVoiceShim.CoreVoiceWithLanguageCodeCompletionHandler]
//   - [TextToSpeechCoreSynthesisVoiceShim.InternalVoiceWithIdentifier]
//   - [TextToSpeechCoreSynthesisVoiceShim.InternalVoiceWithIdentifierCompletionHandler]
//   - [TextToSpeechCoreSynthesisVoiceShim.InternalVoicesIncludingSiri]
//   - [TextToSpeechCoreSynthesisVoiceShim.InternalVoicesIncludingSiriCompletionHandler]
//   - [TextToSpeechCoreSynthesisVoiceShim.PublicVoices]
//   - [TextToSpeechCoreSynthesisVoiceShim.PublicVoicesWithCompletionHandler]
//   - [TextToSpeechCoreSynthesisVoiceShim.ReloadPublicResolver]
//   - [TextToSpeechCoreSynthesisVoiceShim.ResourceVoiceWithIdentifier]
//   - [TextToSpeechCoreSynthesisVoiceShim.ResourceVoiceWithIdentifierCompletionHandler]
//   - [TextToSpeechCoreSynthesisVoiceShim.ResourceVoicesWithOnlyInstalled]
//   - [TextToSpeechCoreSynthesisVoiceShim.ResourceVoicesWithOnlyInstalledCompletionHandler]
//   - [TextToSpeechCoreSynthesisVoiceShim.ResourcesWithLanguageCode]
//   - [TextToSpeechCoreSynthesisVoiceShim.ResourcesWithLanguageCodeCompletionHandler]
//   - [TextToSpeechCoreSynthesisVoiceShim.VoiceWithIdentifier]
//   - [TextToSpeechCoreSynthesisVoiceShim.VoiceWithIdentifierCompletionHandler]
//   - [TextToSpeechCoreSynthesisVoiceShim.VoiceWithLanguageCode]
//   - [TextToSpeechCoreSynthesisVoiceShim.VoiceWithLanguageCodeCompletionHandler]
type TextToSpeechCoreSynthesisVoiceShim struct {
	objectivec.Object
}

// TextToSpeechCoreSynthesisVoiceShimFromID constructs a [TextToSpeechCoreSynthesisVoiceShim] from an objc.ID.
func TextToSpeechCoreSynthesisVoiceShimFromID(id objc.ID) TextToSpeechCoreSynthesisVoiceShim {
	return TextToSpeechCoreSynthesisVoiceShim{objectivec.Object{ID: id}}
}

// Ensure TextToSpeechCoreSynthesisVoiceShim implements ITextToSpeechCoreSynthesisVoiceShim.
var _ ITextToSpeechCoreSynthesisVoiceShim = TextToSpeechCoreSynthesisVoiceShim{}

// An interface definition for the [TextToSpeechCoreSynthesisVoiceShim] class.
//
// # Methods
//
//   - [ITextToSpeechCoreSynthesisVoiceShim.CoreVoiceWithLanguageCode]
//   - [ITextToSpeechCoreSynthesisVoiceShim.CoreVoiceWithLanguageCodeCompletionHandler]
//   - [ITextToSpeechCoreSynthesisVoiceShim.InternalVoiceWithIdentifier]
//   - [ITextToSpeechCoreSynthesisVoiceShim.InternalVoiceWithIdentifierCompletionHandler]
//   - [ITextToSpeechCoreSynthesisVoiceShim.InternalVoicesIncludingSiri]
//   - [ITextToSpeechCoreSynthesisVoiceShim.InternalVoicesIncludingSiriCompletionHandler]
//   - [ITextToSpeechCoreSynthesisVoiceShim.PublicVoices]
//   - [ITextToSpeechCoreSynthesisVoiceShim.PublicVoicesWithCompletionHandler]
//   - [ITextToSpeechCoreSynthesisVoiceShim.ReloadPublicResolver]
//   - [ITextToSpeechCoreSynthesisVoiceShim.ResourceVoiceWithIdentifier]
//   - [ITextToSpeechCoreSynthesisVoiceShim.ResourceVoiceWithIdentifierCompletionHandler]
//   - [ITextToSpeechCoreSynthesisVoiceShim.ResourceVoicesWithOnlyInstalled]
//   - [ITextToSpeechCoreSynthesisVoiceShim.ResourceVoicesWithOnlyInstalledCompletionHandler]
//   - [ITextToSpeechCoreSynthesisVoiceShim.ResourcesWithLanguageCode]
//   - [ITextToSpeechCoreSynthesisVoiceShim.ResourcesWithLanguageCodeCompletionHandler]
//   - [ITextToSpeechCoreSynthesisVoiceShim.VoiceWithIdentifier]
//   - [ITextToSpeechCoreSynthesisVoiceShim.VoiceWithIdentifierCompletionHandler]
//   - [ITextToSpeechCoreSynthesisVoiceShim.VoiceWithLanguageCode]
//   - [ITextToSpeechCoreSynthesisVoiceShim.VoiceWithLanguageCodeCompletionHandler]
type ITextToSpeechCoreSynthesisVoiceShim interface {
	objectivec.IObject

	// Topic: Methods

	CoreVoiceWithLanguageCode(code objectivec.IObject) objectivec.IObject
	CoreVoiceWithLanguageCodeCompletionHandler(code string, handler ErrorHandler)
	InternalVoiceWithIdentifier(identifier objectivec.IObject) objectivec.IObject
	InternalVoiceWithIdentifierCompletionHandler(identifier string, handler ErrorHandler)
	InternalVoicesIncludingSiri(siri bool) objectivec.IObject
	InternalVoicesIncludingSiriCompletionHandler(siri bool, handler ErrorHandler)
	PublicVoices() objectivec.IObject
	PublicVoicesWithCompletionHandler(handler ErrorHandler)
	ReloadPublicResolver()
	ResourceVoiceWithIdentifier(identifier objectivec.IObject) objectivec.IObject
	ResourceVoiceWithIdentifierCompletionHandler(identifier string, handler ErrorHandler)
	ResourceVoicesWithOnlyInstalled(installed bool) objectivec.IObject
	ResourceVoicesWithOnlyInstalledCompletionHandler(installed bool, handler ErrorHandler)
	ResourcesWithLanguageCode(code objectivec.IObject) objectivec.IObject
	ResourcesWithLanguageCodeCompletionHandler(code string, handler ErrorHandler)
	VoiceWithIdentifier(identifier objectivec.IObject) objectivec.IObject
	VoiceWithIdentifierCompletionHandler(identifier string, handler ErrorHandler)
	VoiceWithLanguageCode(code objectivec.IObject) objectivec.IObject
	VoiceWithLanguageCodeCompletionHandler(code string, handler ErrorHandler)
}

// Init initializes the instance.
func (t TextToSpeechCoreSynthesisVoiceShim) Init() TextToSpeechCoreSynthesisVoiceShim {
	rv := objc.SendIfResponds[TextToSpeechCoreSynthesisVoiceShim](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TextToSpeechCoreSynthesisVoiceShim) Autorelease() TextToSpeechCoreSynthesisVoiceShim {
	rv := objc.SendIfResponds[TextToSpeechCoreSynthesisVoiceShim](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewTextToSpeechCoreSynthesisVoiceShim creates a new TextToSpeechCoreSynthesisVoiceShim instance.
func NewTextToSpeechCoreSynthesisVoiceShim() TextToSpeechCoreSynthesisVoiceShim {
	class := getTextToSpeechCoreSynthesisVoiceShimClass()
	rv := objc.SendIfResponds[TextToSpeechCoreSynthesisVoiceShim](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (t TextToSpeechCoreSynthesisVoiceShim) CoreVoiceWithLanguageCode(code objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("coreVoiceWithLanguageCode:"), code)
	return objectivec.Object{ID: rv}
}
func (t TextToSpeechCoreSynthesisVoiceShim) CoreVoiceWithLanguageCodeCompletionHandler(code string, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("coreVoiceWithLanguageCode:completionHandler:"), objc.String(code), _block1)
}
func (t TextToSpeechCoreSynthesisVoiceShim) InternalVoiceWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("internalVoiceWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}
func (t TextToSpeechCoreSynthesisVoiceShim) InternalVoiceWithIdentifierCompletionHandler(identifier string, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("internalVoiceWithIdentifier:completionHandler:"), objc.String(identifier), _block1)
}
func (t TextToSpeechCoreSynthesisVoiceShim) InternalVoicesIncludingSiri(siri bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("internalVoicesIncludingSiri:"), siri)
	return objectivec.Object{ID: rv}
}
func (t TextToSpeechCoreSynthesisVoiceShim) InternalVoicesIncludingSiriCompletionHandler(siri bool, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("internalVoicesIncludingSiri:completionHandler:"), siri, _block1)
}
func (t TextToSpeechCoreSynthesisVoiceShim) PublicVoices() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("publicVoices"))
	return objectivec.Object{ID: rv}
}
func (t TextToSpeechCoreSynthesisVoiceShim) PublicVoicesWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("publicVoicesWithCompletionHandler:"), _block0)
}
func (t TextToSpeechCoreSynthesisVoiceShim) ReloadPublicResolver() {
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("reloadPublicResolver"))
}
func (t TextToSpeechCoreSynthesisVoiceShim) ResourceVoiceWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("resourceVoiceWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}
func (t TextToSpeechCoreSynthesisVoiceShim) ResourceVoiceWithIdentifierCompletionHandler(identifier string, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("resourceVoiceWithIdentifier:completionHandler:"), objc.String(identifier), _block1)
}
func (t TextToSpeechCoreSynthesisVoiceShim) ResourceVoicesWithOnlyInstalled(installed bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("resourceVoicesWithOnlyInstalled:"), installed)
	return objectivec.Object{ID: rv}
}
func (t TextToSpeechCoreSynthesisVoiceShim) ResourceVoicesWithOnlyInstalledCompletionHandler(installed bool, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("resourceVoicesWithOnlyInstalled:completionHandler:"), installed, _block1)
}
func (t TextToSpeechCoreSynthesisVoiceShim) ResourcesWithLanguageCode(code objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("resourcesWithLanguageCode:"), code)
	return objectivec.Object{ID: rv}
}
func (t TextToSpeechCoreSynthesisVoiceShim) ResourcesWithLanguageCodeCompletionHandler(code string, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("resourcesWithLanguageCode:completionHandler:"), objc.String(code), _block1)
}
func (t TextToSpeechCoreSynthesisVoiceShim) VoiceWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("voiceWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}
func (t TextToSpeechCoreSynthesisVoiceShim) VoiceWithIdentifierCompletionHandler(identifier string, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("voiceWithIdentifier:completionHandler:"), objc.String(identifier), _block1)
}
func (t TextToSpeechCoreSynthesisVoiceShim) VoiceWithLanguageCode(code objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](t.ID, objc.Sel("voiceWithLanguageCode:"), code)
	return objectivec.Object{ID: rv}
}
func (t TextToSpeechCoreSynthesisVoiceShim) VoiceWithLanguageCodeCompletionHandler(code string, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](t.ID, objc.Sel("voiceWithLanguageCode:completionHandler:"), objc.String(code), _block1)
}

func (_TextToSpeechCoreSynthesisVoiceShimClass TextToSpeechCoreSynthesisVoiceShimClass) SetShared(shared objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_TextToSpeechCoreSynthesisVoiceShimClass.class), objc.Sel("setShared:"), shared)
}

// CoreVoiceWithLanguageCodeSync is a synchronous wrapper around [TextToSpeechCoreSynthesisVoiceShim.CoreVoiceWithLanguageCodeCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t TextToSpeechCoreSynthesisVoiceShim) CoreVoiceWithLanguageCodeSync(ctx context.Context, code string) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	t.CoreVoiceWithLanguageCodeCompletionHandler(code, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// InternalVoiceWithIdentifierSync is a synchronous wrapper around [TextToSpeechCoreSynthesisVoiceShim.InternalVoiceWithIdentifierCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t TextToSpeechCoreSynthesisVoiceShim) InternalVoiceWithIdentifierSync(ctx context.Context, identifier string) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	t.InternalVoiceWithIdentifierCompletionHandler(identifier, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// InternalVoicesIncludingSiriSync is a synchronous wrapper around [TextToSpeechCoreSynthesisVoiceShim.InternalVoicesIncludingSiriCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t TextToSpeechCoreSynthesisVoiceShim) InternalVoicesIncludingSiriSync(ctx context.Context, siri bool) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	t.InternalVoicesIncludingSiriCompletionHandler(siri, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// PublicVoicesSync is a synchronous wrapper around [TextToSpeechCoreSynthesisVoiceShim.PublicVoicesWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t TextToSpeechCoreSynthesisVoiceShim) PublicVoicesSync(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	t.PublicVoicesWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// ResourceVoiceWithIdentifierSync is a synchronous wrapper around [TextToSpeechCoreSynthesisVoiceShim.ResourceVoiceWithIdentifierCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t TextToSpeechCoreSynthesisVoiceShim) ResourceVoiceWithIdentifierSync(ctx context.Context, identifier string) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	t.ResourceVoiceWithIdentifierCompletionHandler(identifier, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// ResourceVoicesWithOnlyInstalledSync is a synchronous wrapper around [TextToSpeechCoreSynthesisVoiceShim.ResourceVoicesWithOnlyInstalledCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t TextToSpeechCoreSynthesisVoiceShim) ResourceVoicesWithOnlyInstalledSync(ctx context.Context, installed bool) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	t.ResourceVoicesWithOnlyInstalledCompletionHandler(installed, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// ResourcesWithLanguageCodeSync is a synchronous wrapper around [TextToSpeechCoreSynthesisVoiceShim.ResourcesWithLanguageCodeCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t TextToSpeechCoreSynthesisVoiceShim) ResourcesWithLanguageCodeSync(ctx context.Context, code string) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	t.ResourcesWithLanguageCodeCompletionHandler(code, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// VoiceWithIdentifierSync is a synchronous wrapper around [TextToSpeechCoreSynthesisVoiceShim.VoiceWithIdentifierCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t TextToSpeechCoreSynthesisVoiceShim) VoiceWithIdentifierSync(ctx context.Context, identifier string) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	t.VoiceWithIdentifierCompletionHandler(identifier, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// VoiceWithLanguageCodeSync is a synchronous wrapper around [TextToSpeechCoreSynthesisVoiceShim.VoiceWithLanguageCodeCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (t TextToSpeechCoreSynthesisVoiceShim) VoiceWithLanguageCodeSync(ctx context.Context, code string) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	t.VoiceWithLanguageCodeCompletionHandler(code, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
