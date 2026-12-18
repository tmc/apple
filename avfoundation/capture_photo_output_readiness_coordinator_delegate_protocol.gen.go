// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A delegate protocol to receive updates about a photo output’s capture readiness.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoOutputReadinessCoordinatorDelegate
type AVCapturePhotoOutputReadinessCoordinatorDelegate interface {
	objectivec.IObject
}

// AVCapturePhotoOutputReadinessCoordinatorDelegateObject wraps an existing Objective-C object that conforms to the AVCapturePhotoOutputReadinessCoordinatorDelegate protocol.
type AVCapturePhotoOutputReadinessCoordinatorDelegateObject struct {
	objectivec.Object
}

func (o AVCapturePhotoOutputReadinessCoordinatorDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// AVCapturePhotoOutputReadinessCoordinatorDelegateObjectFromID constructs a [AVCapturePhotoOutputReadinessCoordinatorDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func AVCapturePhotoOutputReadinessCoordinatorDelegateObjectFromID(id objc.ID) AVCapturePhotoOutputReadinessCoordinatorDelegateObject {
	return AVCapturePhotoOutputReadinessCoordinatorDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that the capture readiness state of a photo output
// changed.
//
// coordinator: The delegate’s coordinator object.
//
// captureReadiness: An updated capture readiness value.
//
// # Discussion
//
// The system always performs this call on the main queue, so you can use it
// to update your user interface’s shutter button availability and
// appearance.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVCapturePhotoOutputReadinessCoordinatorDelegate/readinessCoordinator(_:captureReadinessDidChange:)
func (o AVCapturePhotoOutputReadinessCoordinatorDelegateObject) ReadinessCoordinatorCaptureReadinessDidChange(coordinator IAVCapturePhotoOutputReadinessCoordinator, captureReadiness AVCapturePhotoOutputCaptureReadiness) {
	objc.Send[struct{}](o.ID, objc.Sel("readinessCoordinator:captureReadinessDidChange:"), coordinator, captureReadiness)
}

// AVCapturePhotoOutputReadinessCoordinatorDelegateConfig holds optional typed callbacks for [AVCapturePhotoOutputReadinessCoordinatorDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avcapturephotooutputreadinesscoordinatordelegate
type AVCapturePhotoOutputReadinessCoordinatorDelegateConfig struct {

	// Monitoring capture readiness
	// ReadinessCoordinatorCaptureReadinessDidChange — Tells the delegate that the capture readiness state of a photo output changed.
	ReadinessCoordinatorCaptureReadinessDidChange func(coordinator AVCapturePhotoOutputReadinessCoordinator, captureReadiness AVCapturePhotoOutputCaptureReadiness)
}

// NewAVCapturePhotoOutputReadinessCoordinatorDelegate creates an Objective-C object implementing the [AVCapturePhotoOutputReadinessCoordinatorDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [AVCapturePhotoOutputReadinessCoordinatorDelegateObject] satisfies the [AVCapturePhotoOutputReadinessCoordinatorDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/avfoundation/avcapturephotooutputreadinesscoordinatordelegate
func NewAVCapturePhotoOutputReadinessCoordinatorDelegate(config AVCapturePhotoOutputReadinessCoordinatorDelegateConfig) AVCapturePhotoOutputReadinessCoordinatorDelegateObject {
	instance, err := delegateClassAVCapturePhotoOutputReadinessCoordinatorDelegate.New(&config, []bool{
		config.ReadinessCoordinatorCaptureReadinessDidChange != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewAVCapturePhotoOutputReadinessCoordinatorDelegate: %v", err))
	}
	return AVCapturePhotoOutputReadinessCoordinatorDelegateObjectFromID(instance)
}

// delegateClassAVCapturePhotoOutputReadinessCoordinatorDelegate holds the Objective-C classes behind
// [NewAVCapturePhotoOutputReadinessCoordinatorDelegate]. Its methods are shared by every object and find the
// object's [AVCapturePhotoOutputReadinessCoordinatorDelegateConfig] with [objc.DelegateConfig].
var delegateClassAVCapturePhotoOutputReadinessCoordinatorDelegate = objc.NewDelegateClass("AVCapturePhotoOutputReadinessCoordinatorDelegate",
	objc.DelegateMethod{
		Selector: "readinessCoordinator:captureReadinessDidChange:",
		Fn: func(self objc.ID, _cmd objc.SEL, coordinatorID objc.ID, captureReadiness AVCapturePhotoOutputCaptureReadiness) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*AVCapturePhotoOutputReadinessCoordinatorDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ReadinessCoordinatorCaptureReadinessDidChange == nil {
				return
			}
			fn := _delegateConfig.ReadinessCoordinatorCaptureReadinessDidChange
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("AVCapturePhotoOutputReadinessCoordinatorDelegate", "readinessCoordinator:captureReadinessDidChange:")
				}
			}()
			coordinator := AVCapturePhotoOutputReadinessCoordinatorFromID(coordinatorID)
			fn(coordinator, captureReadiness)
			_delegateDone = true
		},
	},
)
