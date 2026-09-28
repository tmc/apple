// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of optional methods that you can use to respond to drawing failures and manage incremental loads.
//
// See: https://developer.apple.com/documentation/AppKit/NSImageDelegate
type NSImageDelegate interface {
	objectivec.IObject

	// Tells the delegate that part of the incrementally loaded image data is available.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSImageDelegate/image:didLoadPartOfRepresentation:withValidRows:
	ImageDidLoadPartOfRepresentationWithValidRows(image INSImage, rep INSImageRep, rows int)

	// Tells the delegate that enough data has been read to determine the size of the image.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSImageDelegate/image:didLoadRepresentationHeader:
	ImageDidLoadRepresentationHeader(image INSImage, rep INSImageRep)

	// Tells the delegate that an incrementally loaded image has been loaded and decompressed as completely as is possible.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSImageDelegate/image:didLoadRepresentation:withStatus:
	ImageDidLoadRepresentationWithStatus(image INSImage, rep INSImageRep, status NSImageLoadStatus)

	// Tells the delegate that the image object is about to access its underlying bitmap data.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSImageDelegate/image:willLoadRepresentation:
	ImageWillLoadRepresentation(image INSImage, rep INSImageRep)
}

// NSImageDelegateObject wraps an existing Objective-C object that conforms to the NSImageDelegate protocol.
type NSImageDelegateObject struct {
	objectivec.Object
}

func (o NSImageDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSImageDelegateObjectFromID constructs a [NSImageDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSImageDelegateObjectFromID(id objc.ID) NSImageDelegateObject {
	return NSImageDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that part of the incrementally loaded image data is
// available.
//
// image: The image object whose contents are being loaded.
//
// rep: The image representation object that is receiving and processing the image
// data.
//
// rows: The number of rows of data that have been decompressed.
//
// # Discussion
//
// This method is optional; incremental loading will continue if the delegate
// does not implement it.
//
// See: https://developer.apple.com/documentation/AppKit/NSImageDelegate/image:didLoadPartOfRepresentation:withValidRows:
func (o NSImageDelegateObject) ImageDidLoadPartOfRepresentationWithValidRows(image INSImage, rep INSImageRep, rows int) {
	objc.Send[struct{}](o.ID, objc.Sel("image:didLoadPartOfRepresentation:withValidRows:"), image, rep, rows)
}

// Tells the delegate that enough data has been read to determine the size of
// the image.
//
// image: The image object whose contents are being loaded.
//
// rep: The image representation object that is receiving and processing the image
// data.
//
// # Discussion
//
// By the time this method is called, the [NSBitmapImageRep] object specified
// in the `rep` parameter is valid and has allocated the memory needed to
// store the bitmap. The bitmap itself is filled with the image’s background
// color. This method is optional; incremental loading will continue if the
// delegate does not implement it.
//
// See: https://developer.apple.com/documentation/AppKit/NSImageDelegate/image:didLoadRepresentationHeader:
func (o NSImageDelegateObject) ImageDidLoadRepresentationHeader(image INSImage, rep INSImageRep) {
	objc.Send[struct{}](o.ID, objc.Sel("image:didLoadRepresentationHeader:"), image, rep)
}

// Tells the delegate that an incrementally loaded image has been loaded and
// decompressed as completely as is possible.
//
// image: The image object whose contents are being loaded.
//
// rep: The image representation object that loaded the image data.
//
// status: The status of the load operation. For a list of possible values, see
// [NSImage.LoadStatus] in [NSImage].
//
// # Discussion
//
// The delegate must implement this method if it wants to support the
// incremental loading of images. In that case, you must also set up the image
// object to be loaded lazily, by initializing it using the
// [NSImage.InitByReferencingFile] or [NSImage.InitByReferencingURL] method.
//
// If an error occurs during downloading or decompression, the `status`
// parameter is set to [NSImageLoadStatusInvalidData],
// [NSImageLoadStatusUnexpectedEOF], or [NSImageLoadStatusReadError]. If the
// download was cancelled, the `status` parameter is set to
// [NSImageLoadStatusCancelled].
//
// See: https://developer.apple.com/documentation/AppKit/NSImageDelegate/image:didLoadRepresentation:withStatus:
//
// [NSImage.LoadStatus]: https://developer.apple.com/documentation/AppKit/NSImage/LoadStatus
func (o NSImageDelegateObject) ImageDidLoadRepresentationWithStatus(image INSImage, rep INSImageRep, status NSImageLoadStatus) {
	objc.Send[struct{}](o.ID, objc.Sel("image:didLoadRepresentation:withStatus:"), image, rep, status)
}

// Tells the delegate that the image object is about to access its underlying
// bitmap data.
//
// image: The image object whose contents need to be loaded.
//
// rep: The image representation object that was accessed.
//
// # Discussion
//
// For incremental loading, this method is called when you first attempt to
// draw the image or otherwise access the bitmap data. Downloading of the
// image begins immediately after this method returns. This method is
// optional; incremental loading will continue if the delegate does not
// implement it.
//
// See: https://developer.apple.com/documentation/AppKit/NSImageDelegate/image:willLoadRepresentation:
func (o NSImageDelegateObject) ImageWillLoadRepresentation(image INSImage, rep INSImageRep) {
	objc.Send[struct{}](o.ID, objc.Sel("image:willLoadRepresentation:"), image, rep)
}

// Tells the delegate that the image object is unable, for whatever reason, to
// lock focus on its image or draw in the specified rectangle.
//
// sender: The [NSImage] object that encountered the problem.
//
// rect: The rectangle that the image object was attempting to draw.
//
// # Return Value
//
// An [NSImage] to draw in place of the one in `sender`, or `nil` if the
// delegate wants to draw the image itself.
//
// # Discussion
//
// The delegate can do one of the following:
//
// - Return another [NSImage] object to draw in the sender’s place. - Draw
// the image itself and return `nil`. - Simply return `nil` to indicate that
// `sender` should give up on the attempt at drawing the image.
//
// See: https://developer.apple.com/documentation/AppKit/NSImageDelegate/imageDidNotDraw(_:in:)
func (o NSImageDelegateObject) ImageDidNotDrawInRect(sender INSImage, rect corefoundation.CGRect) INSImage {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("imageDidNotDraw:inRect:"), sender, rect)
	return NSImageFromID(rv)
}

// NSImageDelegateConfig holds optional typed callbacks for [NSImageDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsimagedelegate
type NSImageDelegateConfig struct {

	// Other Methods
	// ImageDidLoadPartOfRepresentationWithValidRows — Tells the delegate that part of the incrementally loaded image data is available.
	ImageDidLoadPartOfRepresentationWithValidRows func(image NSImage, rep NSImageRep, rows int)
	// ImageDidLoadRepresentationHeader — Tells the delegate that enough data has been read to determine the size of the image.
	ImageDidLoadRepresentationHeader func(image NSImage, rep NSImageRep)
	// ImageDidLoadRepresentationWithStatus — Tells the delegate that an incrementally loaded image has been loaded and decompressed as completely as is possible.
	ImageDidLoadRepresentationWithStatus func(image NSImage, rep NSImageRep, status NSImageLoadStatus)
	// ImageWillLoadRepresentation — Tells the delegate that the image object is about to access its underlying bitmap data.
	ImageWillLoadRepresentation func(image NSImage, rep NSImageRep)
}

// NewNSImageDelegate creates an Objective-C object implementing the [NSImageDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSImageDelegateObject] satisfies the [NSImageDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nsimagedelegate
func NewNSImageDelegate(config NSImageDelegateConfig) NSImageDelegateObject {
	instance, err := delegateClassNSImageDelegate.New(&config, []bool{
		config.ImageDidLoadPartOfRepresentationWithValidRows != nil,
		config.ImageDidLoadRepresentationHeader != nil,
		config.ImageDidLoadRepresentationWithStatus != nil,
		config.ImageWillLoadRepresentation != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSImageDelegate: %v", err))
	}
	return NSImageDelegateObjectFromID(instance)
}

// delegateClassNSImageDelegate holds the Objective-C classes behind
// [NewNSImageDelegate]. Its methods are shared by every object and find the
// object's [NSImageDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSImageDelegate = objc.NewDelegateClass("NSImageDelegate",
	objc.DelegateMethod{
		Selector: "image:didLoadPartOfRepresentation:withValidRows:",
		Fn: func(self objc.ID, _cmd objc.SEL, imageID objc.ID, repID objc.ID, rows int) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSImageDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ImageDidLoadPartOfRepresentationWithValidRows == nil {
				return
			}
			fn := _delegateConfig.ImageDidLoadPartOfRepresentationWithValidRows
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSImageDelegate", "image:didLoadPartOfRepresentation:withValidRows:")
				}
			}()
			image := NSImageFromID(imageID)
			rep := NSImageRepFromID(repID)
			fn(image, rep, rows)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "image:didLoadRepresentationHeader:",
		Fn: func(self objc.ID, _cmd objc.SEL, imageID objc.ID, repID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSImageDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ImageDidLoadRepresentationHeader == nil {
				return
			}
			fn := _delegateConfig.ImageDidLoadRepresentationHeader
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSImageDelegate", "image:didLoadRepresentationHeader:")
				}
			}()
			image := NSImageFromID(imageID)
			rep := NSImageRepFromID(repID)
			fn(image, rep)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "image:didLoadRepresentation:withStatus:",
		Fn: func(self objc.ID, _cmd objc.SEL, imageID objc.ID, repID objc.ID, status NSImageLoadStatus) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSImageDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ImageDidLoadRepresentationWithStatus == nil {
				return
			}
			fn := _delegateConfig.ImageDidLoadRepresentationWithStatus
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSImageDelegate", "image:didLoadRepresentation:withStatus:")
				}
			}()
			image := NSImageFromID(imageID)
			rep := NSImageRepFromID(repID)
			fn(image, rep, status)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "image:willLoadRepresentation:",
		Fn: func(self objc.ID, _cmd objc.SEL, imageID objc.ID, repID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSImageDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ImageWillLoadRepresentation == nil {
				return
			}
			fn := _delegateConfig.ImageWillLoadRepresentation
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSImageDelegate", "image:willLoadRepresentation:")
				}
			}()
			image := NSImageFromID(imageID)
			rep := NSImageRepFromID(repID)
			fn(image, rep)
			_delegateDone = true
		},
	},
)
