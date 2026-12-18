// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// DTOSLogLoaderDelegate protocol.
type DTOSLogLoaderDelegate interface {
	objectivec.IObject

	// LogLoaderNeedsFetchNow protocol.
	LogLoaderNeedsFetchNow(now objectivec.IObject)
}

// DTOSLogLoaderDelegateObject wraps an existing Objective-C object that conforms to the DTOSLogLoaderDelegate protocol.
type DTOSLogLoaderDelegateObject struct {
	objectivec.Object
}

func (o DTOSLogLoaderDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTOSLogLoaderDelegateObjectFromID constructs a [DTOSLogLoaderDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTOSLogLoaderDelegateObjectFromID(id objc.ID) DTOSLogLoaderDelegateObject {
	return DTOSLogLoaderDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTOSLogLoaderDelegateObject) LogLoaderNeedsFetchNow(now objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("logLoaderNeedsFetchNow:"), now)
}

// DTOSLogLoaderDelegateConfig holds optional typed callbacks for [DTOSLogLoaderDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type DTOSLogLoaderDelegateConfig struct {

	// Other Methods
	LogLoaderNeedsFetchNow func(now objectivec.IObject)
}

// NewDTOSLogLoaderDelegate creates an Objective-C object implementing the [DTOSLogLoaderDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [DTOSLogLoaderDelegateObject] satisfies the [DTOSLogLoaderDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewDTOSLogLoaderDelegate(config DTOSLogLoaderDelegateConfig) DTOSLogLoaderDelegateObject {
	instance, err := delegateClassDTOSLogLoaderDelegate.New(&config, []bool{
		config.LogLoaderNeedsFetchNow != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewDTOSLogLoaderDelegate: %v", err))
	}
	return DTOSLogLoaderDelegateObjectFromID(instance)
}

// delegateClassDTOSLogLoaderDelegate holds the Objective-C classes behind
// [NewDTOSLogLoaderDelegate]. Its methods are shared by every object and find the
// object's [DTOSLogLoaderDelegateConfig] with [objc.DelegateConfig].
var delegateClassDTOSLogLoaderDelegate = objc.NewDelegateClass("DTOSLogLoaderDelegate",
	objc.DelegateMethod{
		Selector: "logLoaderNeedsFetchNow:",
		Fn: func(self objc.ID, _cmd objc.SEL, nowID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*DTOSLogLoaderDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.LogLoaderNeedsFetchNow == nil {
				return
			}
			fn := _delegateConfig.LogLoaderNeedsFetchNow
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("DTOSLogLoaderDelegate", "logLoaderNeedsFetchNow:")
				}
			}()
			now := objectivec.ObjectFromID(nowID)
			fn(now)
			_delegateDone = true
		},
	},
)
