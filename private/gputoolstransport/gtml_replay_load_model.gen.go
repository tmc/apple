// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayLoadModel] class.
var (
	_GTMLReplayLoadModelClass     GTMLReplayLoadModelClass
	_GTMLReplayLoadModelClassOnce sync.Once
)

func getGTMLReplayLoadModelClass() GTMLReplayLoadModelClass {
	_GTMLReplayLoadModelClassOnce.Do(func() {
		_GTMLReplayLoadModelClass = GTMLReplayLoadModelClass{class: objc.GetClass("GTMLReplayLoadModel")}
	})
	return _GTMLReplayLoadModelClass
}

// GetGTMLReplayLoadModelClass returns the class object for GTMLReplayLoadModel.
func GetGTMLReplayLoadModelClass() GTMLReplayLoadModelClass {
	return getGTMLReplayLoadModelClass()
}

type GTMLReplayLoadModelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayLoadModelClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayLoadModelClass) Alloc() GTMLReplayLoadModel {
	rv := objc.SendIfResponds[GTMLReplayLoadModel](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayLoadModel.AllowedUnitKinds]
//   - [GTMLReplayLoadModel.SetAllowedUnitKinds]
//   - [GTMLReplayLoadModel.AssetURL]
//   - [GTMLReplayLoadModel.SetAssetURL]
//   - [GTMLReplayLoadModel.DelegateType]
//   - [GTMLReplayLoadModel.SetDelegateType]
//   - [GTMLReplayLoadModel.PreferredUnitKind]
//   - [GTMLReplayLoadModel.SetPreferredUnitKind]
//   - [GTMLReplayLoadModel.SetCompletionHandler]
type GTMLReplayLoadModel struct {
	GTMLReplayRequest
}

// GTMLReplayLoadModelFromID constructs a [GTMLReplayLoadModel] from an objc.ID.
func GTMLReplayLoadModelFromID(id objc.ID) GTMLReplayLoadModel {
	return GTMLReplayLoadModel{GTMLReplayRequest: GTMLReplayRequestFromID(id)}
}

// Ensure GTMLReplayLoadModel implements IGTMLReplayLoadModel.
var _ IGTMLReplayLoadModel = GTMLReplayLoadModel{}

// An interface definition for the [GTMLReplayLoadModel] class.
//
// # Methods
//
//   - [IGTMLReplayLoadModel.AllowedUnitKinds]
//   - [IGTMLReplayLoadModel.SetAllowedUnitKinds]
//   - [IGTMLReplayLoadModel.AssetURL]
//   - [IGTMLReplayLoadModel.SetAssetURL]
//   - [IGTMLReplayLoadModel.DelegateType]
//   - [IGTMLReplayLoadModel.SetDelegateType]
//   - [IGTMLReplayLoadModel.PreferredUnitKind]
//   - [IGTMLReplayLoadModel.SetPreferredUnitKind]
//   - [IGTMLReplayLoadModel.SetCompletionHandler]
type IGTMLReplayLoadModel interface {
	IGTMLReplayRequest

	// Topic: Methods

	AllowedUnitKinds() uint64
	SetAllowedUnitKinds(value uint64)
	AssetURL() foundation.NSURL
	SetAssetURL(value foundation.NSURL)
	DelegateType() int64
	SetDelegateType(value int64)
	PreferredUnitKind() uint64
	SetPreferredUnitKind(value uint64)
	SetCompletionHandler(handler ErrorHandler)
}

// Init initializes the instance.
func (g GTMLReplayLoadModel) Init() GTMLReplayLoadModel {
	rv := objc.SendIfResponds[GTMLReplayLoadModel](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayLoadModel) Autorelease() GTMLReplayLoadModel {
	rv := objc.SendIfResponds[GTMLReplayLoadModel](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayLoadModel creates a new GTMLReplayLoadModel instance.
func NewGTMLReplayLoadModel() GTMLReplayLoadModel {
	class := getGTMLReplayLoadModelClass()
	rv := objc.SendIfResponds[GTMLReplayLoadModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayLoadModelWithCoder(coder objectivec.IObject) GTMLReplayLoadModel {
	instance := getGTMLReplayLoadModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayLoadModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayLoadModelFromID(rv)
}

func (g GTMLReplayLoadModel) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}

func (g GTMLReplayLoadModel) AllowedUnitKinds() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("allowedUnitKinds"))
	return rv
}
func (g GTMLReplayLoadModel) SetAllowedUnitKinds(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAllowedUnitKinds:"), value)
}
func (g GTMLReplayLoadModel) AssetURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("assetURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTMLReplayLoadModel) SetAssetURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAssetURL:"), value)
}
func (g GTMLReplayLoadModel) DelegateType() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("delegateType"))
	return rv
}
func (g GTMLReplayLoadModel) SetDelegateType(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDelegateType:"), value)
}
func (g GTMLReplayLoadModel) PreferredUnitKind() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("preferredUnitKind"))
	return rv
}
func (g GTMLReplayLoadModel) SetPreferredUnitKind(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreferredUnitKind:"), value)
}

// Set is a synchronous wrapper around [GTMLReplayLoadModel.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayLoadModel) Set(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.SetCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
