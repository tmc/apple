// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// PPSSignpostServiceDelegate protocol.
type PPSSignpostServiceDelegate interface {
	objectivec.IObject

	// NotifyExpired protocol.
	NotifyExpired()

	// ProcessWithReply protocol.
	ProcessWithReply(process objectivec.IObject, reply unsafe.Pointer)
}

// PPSSignpostServiceDelegateObject wraps an existing Objective-C object that conforms to the PPSSignpostServiceDelegate protocol.
type PPSSignpostServiceDelegateObject struct {
	objectivec.Object
}

func (o PPSSignpostServiceDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// PPSSignpostServiceDelegateObjectFromID constructs a [PPSSignpostServiceDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func PPSSignpostServiceDelegateObjectFromID(id objc.ID) PPSSignpostServiceDelegateObject {
	return PPSSignpostServiceDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o PPSSignpostServiceDelegateObject) NotifyExpired() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyExpired"))
}
func (o PPSSignpostServiceDelegateObject) ProcessWithReply(process objectivec.IObject, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("process:withReply:"), process, reply)
}

// PPSSignpostServiceDelegateConfig holds optional typed callbacks for [PPSSignpostServiceDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type PPSSignpostServiceDelegateConfig struct {

	// Other Methods
	NotifyExpired func()
}

// NewPPSSignpostServiceDelegate creates an Objective-C object implementing the [PPSSignpostServiceDelegate] protocol.
//
// Each call registers a unique Objective-C class containing only the methods
// set in config. This means [NSObject.RespondsToSelector] works correctly
// for optional delegate methods — only non-nil callbacks are registered.
//
// The returned [PPSSignpostServiceDelegateObject] satisfies the [PPSSignpostServiceDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewPPSSignpostServiceDelegate(config PPSSignpostServiceDelegateConfig) PPSSignpostServiceDelegateObject {
	n := delegateClassCounter.Add(1)
	className := fmt.Sprintf("GoPPSSignpostServiceDelegate_%d", n)

	var methods []objc.MethodDef

	if config.NotifyExpired != nil {
		fn := config.NotifyExpired
		methods = append(methods, objc.MethodDef{
			Cmd: objc.RegisterName("notifyExpired"),
			Fn: func(self objc.ID, _cmd objc.SEL) {
				// Names which delegate was running if a panic unwinds out of
				// it. The frames between here and the Objective-C caller are
				// runtime and purego dispatch, so without this the traceback
				// never says which selector dispatched. Deliberately no
				// recover: see [objc.NoteDelegatePanic].
				_delegateDone := false
				defer func() {
					if !_delegateDone {
						objc.NoteDelegatePanic("PPSSignpostServiceDelegate", "notifyExpired")
					}
				}()
				fn()
				_delegateDone = true
			},
		})
	}

	nsObjectClass := objc.GetClass("NSObject")
	proto := objc.GetProtocol("PPSSignpostServiceDelegate")

	var protocols []*objc.Protocol
	if proto != nil {
		protocols = append(protocols, proto)
	}

	cls, err := objc.RegisterClass(className, nsObjectClass, protocols, nil, methods)
	if err != nil {
		panic(fmt.Sprintf("NewPPSSignpostServiceDelegate: RegisterClass %s: %v", className, err))
	}

	instance := objc.ID(cls).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("init"))
	return PPSSignpostServiceDelegateObjectFromID(instance)
}
