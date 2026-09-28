// Code generated from Apple documentation. DO NOT EDIT.

package applicationservices

import (
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coreservices"
	"github.com/tmc/apple/kernel"
)

// See: https://developer.apple.com/documentation/applicationservices/atscubicclosepathprocptr
type ATSCubicClosePathProcPtr = func(unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/atscubicclosepathupp
type ATSCubicClosePathUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atscubiccurvetoprocptr
type ATSCubicCurveToProcPtr = func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/atscubiccurvetoupp
type ATSCubicCurveToUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atscubiclinetoprocptr
type ATSCubicLineToProcPtr = func(unsafe.Pointer, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/atscubiclinetoupp
type ATSCubicLineToUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atscubicmovetoprocptr
type ATSCubicMoveToProcPtr = func(unsafe.Pointer, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/atscubicmovetoupp
type ATSCubicMoveToUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atscurvetype
type ATSCurveType = uint16

// See: https://developer.apple.com/documentation/applicationservices/atsflatdatafontspecifertype
type ATSFlatDataFontSpeciferType = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsfontapplierfunction
type ATSFontApplierFunction = func(ATSFontRef, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/atsfontautoactivationsetting
type ATSFontAutoActivationSetting = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsfontcontainerref
type ATSFontContainerRef = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsfontcontext
type ATSFontContext = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsfontfamilyapplierfunction
type ATSFontFamilyApplierFunction = func(ATSFontFamilyRef, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/atsfontfamilyiterator
type ATSFontFamilyIterator = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atsfontfamilyref
type ATSFontFamilyRef = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsfontformat
type ATSFontFormat = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsfontiterator
type ATSFontIterator = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atsfontnotificationinforef
type ATSFontNotificationInfoRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/atsfontnotificationref
type ATSFontNotificationRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/atsfontquerycallback
type ATSFontQueryCallback = func(ATSFontQueryMessageID, corefoundation.CFPropertyListRef, unsafe.Pointer) corefoundation.CFPropertyListRef

// See: https://developer.apple.com/documentation/CoreText/ATSFontRef
type ATSFontRef = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsfontsize
type ATSFontSize = float64

// See: https://developer.apple.com/documentation/applicationservices/atsgeneration
type ATSGeneration = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsglyphinfoflags
type ATSGlyphInfoFlags = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsglyphref
type ATSGlyphRef = uint16

// See: https://developer.apple.com/documentation/applicationservices/atsjustprioritywidthdeltaoverrides
// ATSJustPriorityWidthDeltaOverrides is opaque storage with the size and alignment C gives ATSJustPriorityWidthDeltaOverrides:
// 80 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 80 into.
type ATSJustPriorityWidthDeltaOverrides [40]uint16

// See: https://developer.apple.com/documentation/applicationservices/atslinelayoutoptions
type ATSLineLayoutOptions = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsnotificationcallback
type ATSNotificationCallback = func(ATSFontNotificationInfoRef, unsafe.Pointer)

// See: https://developer.apple.com/documentation/applicationservices/atsoptionflags
type ATSOptionFlags = uint32

// See: https://developer.apple.com/documentation/applicationservices/atspoint
// ATSPoint is opaque storage with the size and alignment C gives ATSPoint:
// 16 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 16 into.
type ATSPoint [2]uint64

// See: https://developer.apple.com/documentation/applicationservices/atsquadraticclosepathprocptr
type ATSQuadraticClosePathProcPtr = func(unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/atsquadraticclosepathupp
type ATSQuadraticClosePathUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atsquadraticcurveprocptr
type ATSQuadraticCurveProcPtr = func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/atsquadraticcurveupp
type ATSQuadraticCurveUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atsquadraticlineprocptr
type ATSQuadraticLineProcPtr = func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/atsquadraticlineupp
type ATSQuadraticLineUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atsquadraticnewpathprocptr
type ATSQuadraticNewPathProcPtr = func(unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/atsquadraticnewpathupp
type ATSQuadraticNewPathUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atsstylerenderingoptions
type ATSStyleRenderingOptions = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsuattributetag
type ATSUAttributeTag = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsuattributevalueptr
type ATSUAttributeValuePtr = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atsubackgroundcolor
type ATSUBackgroundColor = ATSURGBAlphaColor

// See: https://developer.apple.com/documentation/applicationservices/atsubackgrounddatatype
type ATSUBackgroundDataType = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsucursormovementtype
type ATSUCursorMovementType = uint16

// See: https://developer.apple.com/documentation/applicationservices/atsudirectdataselector
type ATSUDirectDataSelector = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsuflattenstylerunoptions
type ATSUFlattenStyleRunOptions = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsuflatteneddatastreamformat
type ATSUFlattenedDataStreamFormat = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsufontfallbackmethod
type ATSUFontFallbackMethod = uint16

// See: https://developer.apple.com/documentation/applicationservices/atsufontfallbacks
type ATSUFontFallbacks = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atsufontfeatureselector
type ATSUFontFeatureSelector = uint16

// See: https://developer.apple.com/documentation/applicationservices/atsufontfeaturetype
type ATSUFontFeatureType = uint16

// See: https://developer.apple.com/documentation/applicationservices/atsufontid
type ATSUFontID = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsufontvariationaxis
type ATSUFontVariationAxis = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsufontvariationvalue
type ATSUFontVariationValue = int32

// See: https://developer.apple.com/documentation/applicationservices/atsuhighlightmethod
type ATSUHighlightMethod = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsulayoutoperationcallbackstatus
type ATSULayoutOperationCallbackStatus = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsulayoutoperationselector
type ATSULayoutOperationSelector = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsulinetruncation
type ATSULineTruncation = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsustyle
type ATSUStyle = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atsustylecomparison
type ATSUStyleComparison = uint16

// See: https://developer.apple.com/documentation/applicationservices/atsustylelinecounttype
type ATSUStyleLineCountType = uint16

// See: https://developer.apple.com/documentation/applicationservices/atsustylesettingref
type ATSUStyleSettingRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/atsutabtype
type ATSUTabType = uint16

// See: https://developer.apple.com/documentation/applicationservices/atsutextlayout
type ATSUTextLayout = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/atsutextmeasurement
type ATSUTextMeasurement = int32

// See: https://developer.apple.com/documentation/applicationservices/atsuunflattenstylerunoptions
type ATSUUnFlattenStyleRunOptions = uint32

// See: https://developer.apple.com/documentation/applicationservices/atsuverticalcharactertype
type ATSUVerticalCharacterType = uint16

// See: https://developer.apple.com/documentation/applicationservices/axobservercallback
type AXObserverCallback = func(observer AXObserverRef, element AXUIElementRef, notification corefoundation.CFStringRef, refcon unsafe.Pointer)

// See: https://developer.apple.com/documentation/applicationservices/axobservercallbackwithinfo
type AXObserverCallbackWithInfo = func(observer AXObserverRef, element AXUIElementRef, notification corefoundation.CFStringRef, info corefoundation.CFDictionaryRef, refcon unsafe.Pointer)

// See: https://developer.apple.com/documentation/applicationservices/axobserverref
type AXObserverRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/axtextmarkerrangeref
type AXTextMarkerRangeRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/axtextmarkerref
type AXTextMarkerRef uintptr

// AXUIElementRef is a structure used to refer to an accessibility object.
//
// See: https://developer.apple.com/documentation/applicationservices/axuielementref
type AXUIElementRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/axvalueref
type AXValueRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/appparametersptr
type AppParametersPtr = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/bitmaphandle
type BitMapHandle = *BitMapPtr

// See: https://developer.apple.com/documentation/applicationservices/bitmapptr
type BitMapPtr = *BitMap

// See: https://developer.apple.com/documentation/applicationservices/cgrafport
type CGrafPort = GrafPort

// CM2Header is contains information that supports the header format specified by the ICC format specification for version 2.x profiles.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cm2header
// CM2Header is opaque storage with the size and alignment C gives CM2Header:
// 128 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 128 into.
type CM2Header [64]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cm2profilehandle
type CM2ProfileHandle = uintptr

// See: https://developer.apple.com/documentation/applicationservices/cm2profileptr
type CM2ProfilePtr = *CM2Profile

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cm4header
// CM4Header is opaque storage with the size and alignment C gives CM4Header:
// 128 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 128 into.
type CM4Header [64]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmadaptationmatrixtype
// CMAdaptationMatrixType is opaque storage with the size and alignment C gives CMAdaptationMatrixType:
// 44 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 44 into.
type CMAdaptationMatrixType [22]uint16

// CMAppleProfileHeader is defines a data structure to provide access to both version 2.x and version 1.0 profiles, as specified by the International Color Consortium.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/1560290-cmappleprofileheader
// CMAppleProfileHeader is opaque storage with the size and alignment C gives CMAppleProfileHeader:
// 128 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 128 into.
type CMAppleProfileHeader [64]uint16

// CMBitmap is contains information that describes color bitmap images.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmbitmap
// CMBitmap is opaque storage with the size and alignment C gives CMBitmap:
// 56 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 56 into.
type CMBitmap [7]uint64

// CMBitmapCallBackUPP is defines a universal procedure pointer to a bitmap callback.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmbitmapcallbackupp
type CMBitmapCallBackUPP = unsafe.Pointer

// CMBitmapColorSpace is specifies bitmap spaces with a wide range of data formats appropriate for multiple platforms.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmbitmapcolorspace
type CMBitmapColorSpace = uint32

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmbufferlocation
// CMBufferLocation is opaque storage with the size and alignment C gives CMBufferLocation:
// 16 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 16 into.
type CMBufferLocation [2]uint64

// CMCMYColor is contains color values expressed in the CMY color space.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmcmycolor
// CMCMYColor is opaque storage with the size and alignment C gives CMCMYColor:
// 6 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 6 into.
type CMCMYColor [3]uint16

// CMCMYKColor is contains color values expressed in the CMYK color space.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmcmykcolor
// CMCMYKColor is opaque storage with the size and alignment C gives CMCMYKColor:
// 8 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 8 into.
type CMCMYKColor [4]uint16

// CMChromaticAdaptation is specify a transformation to use for chromaric adaptation.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmchromaticadaptation
type CMChromaticAdaptation = uint32

// CMColor is defines a union that can be used to specify a color value defined by one of the 15 data types supported by the union.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/1560453-cmcolor
// CMColor is opaque storage with the size and alignment C gives CMColor:
// 8 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 8 into.
type CMColor [2]uint32

// CMConcatCallBackUPP is defines a universal procedure pointer to a progress-monitoring function that the ColorSync Manager calls during lengthy color world processing.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmconcatcallbackupp
type CMConcatCallBackUPP = unsafe.Pointer

// CMConcatProfileSet is contains profile and other information needed to set up a color world.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmconcatprofileset
// CMConcatProfileSet is opaque storage with the size and alignment C gives CMConcatProfileSet:
// 16 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 16 into.
type CMConcatProfileSet [2]uint64

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmcurvetype
// CMCurveType is opaque storage with the size and alignment C gives CMCurveType:
// 14 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 14 into.
type CMCurveType [7]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdatatype
// CMDataType is opaque storage with the size and alignment C gives CMDataType:
// 14 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 14 into.
type CMDataType [7]uint16

// CMDateTime is contains data that specifies a date and time in year, month, day of the month, hours, minutes, and seconds.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdatetime
// CMDateTime is opaque storage with the size and alignment C gives CMDateTime:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type CMDateTime [6]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdatetimetype
// CMDateTimeType is opaque storage with the size and alignment C gives CMDateTimeType:
// 20 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 20 into.
type CMDateTimeType [10]uint16

// CMDeviceClass is define constants to represent a variety of input and output devices.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdeviceclass
type CMDeviceClass = uint32

// CMDeviceID is defines a data type for a CM device ID.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdeviceid
type CMDeviceID = uint32

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdeviceinfoptr
type CMDeviceInfoPtr = uintptr

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdeviceprofilearrayptr
type CMDeviceProfileArrayPtr = uintptr

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdeviceprofileid
type CMDeviceProfileID = uint32

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdeviceprofileinfo
// CMDeviceProfileInfo is opaque storage with the size and alignment C gives CMDeviceProfileInfo:
// 1056 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 1056 into.
type CMDeviceProfileInfo [132]uint64

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdeviceprofilescope
type CMDeviceProfileScope = CMDeviceScope

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdevicestate
type CMDeviceState = uint32

// CMDisplayIDType is defines a data type for a display ID type.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmdisplayidtype
type CMDisplayIDType = uint32

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmfixedxycolor
// CMFixedXYColor is opaque storage with the size and alignment C gives CMFixedXYColor:
// 8 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 8 into.
type CMFixedXYColor [4]uint16

// CMFixedXYZColor is contains data that specifies the profile illuminant in the profile header’s `white` field and other profile element values.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmfixedxyzcolor
// CMFixedXYZColor is opaque storage with the size and alignment C gives CMFixedXYZColor:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type CMFixedXYZColor [6]uint16

// CMFlattenProcPtr is defines a pointer to a data transfer callback function that transfers profile data from the format for embedded profiles to disk file format or vice versa.
//
// See: https://developer.apple.com/documentation/applicationservices/cmflattenprocptr
type CMFlattenProcPtr = func(command int32, size unsafe.Pointer, data unsafe.Pointer, refCon unsafe.Pointer) int16

// CMFlattenUPP is defines a universal procedure pointer to a data-flattening callback.
//
// See: https://developer.apple.com/documentation/applicationservices/cmflattenupp
type CMFlattenUPP = unsafe.Pointer

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmfloatbitmap
// CMFloatBitmap is opaque storage with the size and alignment C gives CMFloatBitmap:
// 176 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 176 into.
type CMFloatBitmap [22]uint64

// CMGrayColor is contains a color value expressed in the gray color space.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmgraycolor
// CMGrayColor is opaque storage with the size and alignment C gives CMGrayColor:
// 2 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 2 into.
type CMGrayColor [1]uint16

// CMHLSColor is contains a color value expressed in the HLS color space.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmhlscolor
// CMHLSColor is opaque storage with the size and alignment C gives CMHLSColor:
// 6 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 6 into.
type CMHLSColor [3]uint16

// CMHSVColor is contains a color value expressed in the HSV color space.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmhsvcolor
// CMHSVColor is opaque storage with the size and alignment C gives CMHSVColor:
// 6 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 6 into.
type CMHSVColor [3]uint16

// CMHandleLocation is contains a handle specification for a profile stored in relocatable memory.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmhandlelocation
// CMHandleLocation is opaque storage with the size and alignment C gives CMHandleLocation:
// 8 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 8 into.
type CMHandleLocation [1]uint64

// CMIntentCRDVMSize is defines the rendering intent and its maximum VM size.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmintentcrdvmsize
// CMIntentCRDVMSize is opaque storage with the size and alignment C gives CMIntentCRDVMSize:
// 8 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 8 into.
type CMIntentCRDVMSize [4]uint16

// CMLabColor is contains a color value expressed in the L*a*b* color space.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmlabcolor
// CMLabColor is opaque storage with the size and alignment C gives CMLabColor:
// 6 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 6 into.
type CMLabColor [3]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmlut16type
// CMLut16Type is opaque storage with the size and alignment C gives CMLut16Type:
// 54 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 54 into.
type CMLut16Type [27]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmlut8type
// CMLut8Type is opaque storage with the size and alignment C gives CMLut8Type:
// 50 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 50 into.
type CMLut8Type [25]uint16

// CMLuvColor is contains a color value expressed in the L*u*v* color space.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmluvcolor
// CMLuvColor is opaque storage with the size and alignment C gives CMLuvColor:
// 6 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 6 into.
type CMLuvColor [3]uint16

// CMMInfo is contains information pertaining to a color management module.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmminfo
// CMMInfo is opaque storage with the size and alignment C gives CMMInfo:
// 904 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 904 into.
type CMMInfo [113]uint64

// CMMIterateUPP is defines a universal procedure pointer to a CMM iteration callback.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmiterateupp
type CMMIterateUPP = unsafe.Pointer

// CMMakeAndModel is contains make and model information fro a device.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmakeandmodel
// CMMakeAndModel is opaque storage with the size and alignment C gives CMMakeAndModel:
// 32 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 32 into.
type CMMakeAndModel [16]uint16

// CMMakeAndModelType is contains make and model information along with a type descriptor.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmakeandmodeltype
// CMMakeAndModelType is opaque storage with the size and alignment C gives CMMakeAndModelType:
// 40 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 40 into.
type CMMakeAndModelType [20]uint16

// CMMeasurementType is contains measurement type information.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmeasurementtype
// CMMeasurementType is opaque storage with the size and alignment C gives CMMeasurementType:
// 36 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 36 into.
type CMMeasurementType [18]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmultifunctcluttype
// CMMultiFunctCLUTType is opaque storage with the size and alignment C gives CMMultiFunctCLUTType:
// 22 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 22 into.
type CMMultiFunctCLUTType [22]byte

// See: https://developer.apple.com/documentation/applicationservices/cmmultifunctluta2btype
type CMMultiFunctLutA2BType = CMMultiFunctLutType

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmultifunctlutb2atype
type CMMultiFunctLutB2AType = CMMultiFunctLutType

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmultilocalizedunicodeentryrec
// CMMultiLocalizedUniCodeEntryRec is opaque storage with the size and alignment C gives CMMultiLocalizedUniCodeEntryRec:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type CMMultiLocalizedUniCodeEntryRec [6]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmultilocalizedunicodetype
// CMMultiLocalizedUniCodeType is opaque storage with the size and alignment C gives CMMultiLocalizedUniCodeType:
// 16 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 16 into.
type CMMultiLocalizedUniCodeType [8]uint16

// CMMultichannel5Color is contains a color value expressed in the multichannel color space with 5 channels.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmultichannel5color
// CMMultichannel5Color is opaque storage with the size and alignment C gives CMMultichannel5Color:
// 5 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 5 into.
type CMMultichannel5Color [5]byte

// CMMultichannel6Color is contains a color expressed in the multichannel color space with 6 channels.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmultichannel6color
// CMMultichannel6Color is opaque storage with the size and alignment C gives CMMultichannel6Color:
// 6 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 6 into.
type CMMultichannel6Color [6]byte

// CMMultichannel7Color is contains a color value expressed in the multichannel color space with 7 channels.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmultichannel7color
// CMMultichannel7Color is opaque storage with the size and alignment C gives CMMultichannel7Color:
// 7 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 7 into.
type CMMultichannel7Color [7]byte

// CMMultichannel8Color is contains a color value expressed in the multichannel color space with 8 channels.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmmultichannel8color
// CMMultichannel8Color is opaque storage with the size and alignment C gives CMMultichannel8Color:
// 8 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 8 into.
type CMMultichannel8Color [8]byte

// CMNamedColor is contains a color value expressed in a named color space.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmnamedcolor
// CMNamedColor is opaque storage with the size and alignment C gives CMNamedColor:
// 4 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 4 into.
type CMNamedColor [1]uint32

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmnamedcolor2entrytype
// CMNamedColor2EntryType is opaque storage with the size and alignment C gives CMNamedColor2EntryType:
// 40 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 40 into.
type CMNamedColor2EntryType [20]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmnamedcolor2type
// CMNamedColor2Type is opaque storage with the size and alignment C gives CMNamedColor2Type:
// 86 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 86 into.
type CMNamedColor2Type [43]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmnamedcolortype
// CMNamedColorType is opaque storage with the size and alignment C gives CMNamedColorType:
// 18 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 18 into.
type CMNamedColorType [9]uint16

// CMNativeDisplayInfo is contains color information for a native display.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmnativedisplayinfo
// CMNativeDisplayInfo is opaque storage with the size and alignment C gives CMNativeDisplayInfo:
// 56 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 56 into.
type CMNativeDisplayInfo [28]uint16

// CMNativeDisplayInfoType is contains color information and a type descriptor for a native display.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmnativedisplayinfotype
// CMNativeDisplayInfoType is opaque storage with the size and alignment C gives CMNativeDisplayInfoType:
// 64 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 64 into.
type CMNativeDisplayInfoType [32]uint16

// CMPS2CRDVMSizeType is defines the Apple-defined `'psvm'` optional tag.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmps2crdvmsizetype
// CMPS2CRDVMSizeType is opaque storage with the size and alignment C gives CMPS2CRDVMSizeType:
// 20 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 20 into.
type CMPS2CRDVMSizeType [10]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmparametriccurvetype
// CMParametricCurveType is opaque storage with the size and alignment C gives CMParametricCurveType:
// 16 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 16 into.
type CMParametricCurveType [8]uint16

// CMPathLocation is contains path information.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmpathlocation
// CMPathLocation is opaque storage with the size and alignment C gives CMPathLocation:
// 1024 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 1024 into.
type CMPathLocation [1024]byte

// CMProfLoc is defines a union that identifies the location of a profile.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/1560460-cmprofloc
// CMProfLoc is opaque storage with the size and alignment C gives CMProfLoc:
// 1024 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 1024 into.
type CMProfLoc [128]uint64

// CMProfileIterateData is contains a callback routine with a description of a profile that is during an iteration through the available profiles.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmprofileiteratedata
// CMProfileIterateData is opaque storage with the size and alignment C gives CMProfileIterateData:
// 1464 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 1464 into.
type CMProfileIterateData [183]uint64

// CMProfileIterateUPP is defines a universal procedure pointer to a profile iteration callback.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmprofileiterateupp
type CMProfileIterateUPP = unsafe.Pointer

// CMProfileLocation is contains profile location information.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmprofilelocation
// CMProfileLocation is opaque storage with the size and alignment C gives CMProfileLocation:
// 1032 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 1032 into.
type CMProfileLocation [129]uint64

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmprofilemd5ptr
type CMProfileMD5Ptr = *uintptr

// CMProfileMD5 is defines a data type for an MD5 digest.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmprofilemd5
type CMProfileMD5 = byte

// CMProfileRef is defines a reference to an opaque data type that specifies profile information.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmprofileref
type CMProfileRef uintptr

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmprofilesequencedesctype
// CMProfileSequenceDescType is opaque storage with the size and alignment C gives CMProfileSequenceDescType:
// 14 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 14 into.
type CMProfileSequenceDescType [7]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cms15fixed16arraytype
// CMS15Fixed16ArrayType is opaque storage with the size and alignment C gives CMS15Fixed16ArrayType:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type CMS15Fixed16ArrayType [6]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmscreeningchannelrec
// CMScreeningChannelRec is opaque storage with the size and alignment C gives CMScreeningChannelRec:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type CMScreeningChannelRec [6]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmscreeningtype
// CMScreeningType is opaque storage with the size and alignment C gives CMScreeningType:
// 28 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 28 into.
type CMScreeningType [14]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmsignaturetype
// CMSignatureType is opaque storage with the size and alignment C gives CMSignatureType:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type CMSignatureType [6]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmtagelemtable
// CMTagElemTable is opaque storage with the size and alignment C gives CMTagElemTable:
// 16 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 16 into.
type CMTagElemTable [8]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmtagrecord
// CMTagRecord is opaque storage with the size and alignment C gives CMTagRecord:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type CMTagRecord [6]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmtextdescriptiontype
// CMTextDescriptionType is opaque storage with the size and alignment C gives CMTextDescriptionType:
// 14 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 14 into.
type CMTextDescriptionType [7]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmtexttype
// CMTextType is opaque storage with the size and alignment C gives CMTextType:
// 10 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 10 into.
type CMTextType [5]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmu16fixed16arraytype
// CMU16Fixed16ArrayType is opaque storage with the size and alignment C gives CMU16Fixed16ArrayType:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type CMU16Fixed16ArrayType [6]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmuint16arraytype
// CMUInt16ArrayType is opaque storage with the size and alignment C gives CMUInt16ArrayType:
// 10 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 10 into.
type CMUInt16ArrayType [5]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmuint32arraytype
// CMUInt32ArrayType is opaque storage with the size and alignment C gives CMUInt32ArrayType:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type CMUInt32ArrayType [6]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmuint64arraytype
// CMUInt64ArrayType is opaque storage with the size and alignment C gives CMUInt64ArrayType:
// 12 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 12 into.
type CMUInt64ArrayType [6]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmuint8arraytype
// CMUInt8ArrayType is opaque storage with the size and alignment C gives CMUInt8ArrayType:
// 10 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 10 into.
type CMUInt8ArrayType [5]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmucrbgtype
// CMUcrBgType is opaque storage with the size and alignment C gives CMUcrBgType:
// 14 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 14 into.
type CMUcrBgType [7]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmunicodetexttype
// CMUnicodeTextType is opaque storage with the size and alignment C gives CMUnicodeTextType:
// 10 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 10 into.
type CMUnicodeTextType [5]uint16

// CMVideoCardGamma is contains video gamma data to store with a video gamma profile tag.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmvideocardgamma
// CMVideoCardGamma is opaque storage with the size and alignment C gives CMVideoCardGamma:
// 40 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 40 into.
type CMVideoCardGamma [20]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmvideocardgammaformula
// CMVideoCardGammaFormula is opaque storage with the size and alignment C gives CMVideoCardGammaFormula:
// 36 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 36 into.
type CMVideoCardGammaFormula [18]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmvideocardgammatable
// CMVideoCardGammaTable is opaque storage with the size and alignment C gives CMVideoCardGammaTable:
// 8 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 8 into.
type CMVideoCardGammaTable [4]uint16

// CMVideoCardGammaType is specifies a video card gamma profile tag.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmvideocardgammatype
// CMVideoCardGammaType is opaque storage with the size and alignment C gives CMVideoCardGammaType:
// 48 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 48 into.
type CMVideoCardGammaType [24]uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmviewingconditionstype
// CMViewingConditionsType is opaque storage with the size and alignment C gives CMViewingConditionsType:
// 36 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 36 into.
type CMViewingConditionsType [18]uint16

// CMWorldRef is defines an opaque data type used for color-matching and color-checking sessions.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmworldref
type CMWorldRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/cmxyzcomponent
type CMXYZComponent = uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmxyztype
// CMXYZType is opaque storage with the size and alignment C gives CMXYZType:
// 20 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 20 into.
type CMXYZType [10]uint16

// CMYxyColor is contains values for a color expressed in the Yxy color space.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/cmyxycolor
// CMYxyColor is opaque storage with the size and alignment C gives CMYxyColor:
// 6 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 6 into.
type CMYxyColor [3]uint16

// See: https://developer.apple.com/documentation/applicationservices/cqdprocsptr
type CQDProcsPtr = *CQDProcs

// See: https://developer.apple.com/documentation/applicationservices/cspecarray
type CSpecArray = ColorSpec

// See: https://developer.apple.com/documentation/applicationservices/colorcomplementprocptr
type ColorComplementProcPtr = func(unsafe.Pointer) bool

// See: https://developer.apple.com/documentation/applicationservices/colorcomplementupp
type ColorComplementUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/colorsearchprocptr
type ColorSearchProcPtr = func(unsafe.Pointer, unsafe.Pointer) bool

// See: https://developer.apple.com/documentation/applicationservices/colorsearchupp
type ColorSearchUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/colorspecptr
type ColorSpecPtr = *ColorSpec

// See: https://developer.apple.com/documentation/applicationservices/constatsuattributevalueptr
type ConstATSUAttributeValuePtr = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/dragconstraint
type DragConstraint = uint16

// See: https://developer.apple.com/documentation/applicationservices/draggrayrgnprocptr
type DragGrayRgnProcPtr = func()

// See: https://developer.apple.com/documentation/applicationservices/draggrayrgnupp
type DragGrayRgnUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/fmfilterselector
type FMFilterSelector = uint32

// See: https://developer.apple.com/documentation/applicationservices/fmfont
type FMFont = uint32

// See: https://developer.apple.com/documentation/applicationservices/fmfontfamily
type FMFontFamily = int16

// See: https://developer.apple.com/documentation/applicationservices/fmfontsize
type FMFontSize = int16

// See: https://developer.apple.com/documentation/applicationservices/fmfontstyle
type FMFontStyle = int16

// See: https://developer.apple.com/documentation/applicationservices/fmgeneration
type FMGeneration = uint32

// See: https://developer.apple.com/documentation/applicationservices/fontrechdl
type FontRecHdl = *FontRecPtr

// See: https://developer.apple.com/documentation/applicationservices/fontrecptr
type FontRecPtr = *FontRec

// See: https://developer.apple.com/documentation/applicationservices/glyphcollection
type GlyphCollection = uint16

// See: https://developer.apple.com/documentation/applicationservices/glyphid
type GlyphID = uint16

// See: https://developer.apple.com/documentation/applicationservices/grafverb
type GrafVerb = int8

// See: https://developer.apple.com/documentation/applicationservices/himutableshaperef
type HIMutableShapeRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/hishapeenumerateprocptr
type HIShapeEnumerateProcPtr = func(int32, HIShapeRef, unsafe.Pointer, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/hishaperef
type HIShapeRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/icappspechandle
type ICAppSpecHandle = *ICAppSpecPtr

// See: https://developer.apple.com/documentation/applicationservices/icappspeclisthandle
type ICAppSpecListHandle = *ICAppSpecListPtr

// See: https://developer.apple.com/documentation/applicationservices/icappspeclistptr
type ICAppSpecListPtr = *ICAppSpecList

// See: https://developer.apple.com/documentation/applicationservices/icappspecptr
type ICAppSpecPtr = *ICAppSpec

// See: https://developer.apple.com/documentation/applicationservices/icchartablehandle
type ICCharTableHandle = *ICCharTablePtr

// See: https://developer.apple.com/documentation/applicationservices/icchartableptr
type ICCharTablePtr = *ICCharTable

// See: https://developer.apple.com/documentation/applicationservices/icfilespechandle
type ICFileSpecHandle = *ICFileSpecPtr

// See: https://developer.apple.com/documentation/applicationservices/icfilespecptr
type ICFileSpecPtr = *ICFileSpec

// See: https://developer.apple.com/documentation/applicationservices/icfixedlength
type ICFixedLength = int16

// See: https://developer.apple.com/documentation/applicationservices/icfontrecordhandle
type ICFontRecordHandle = *ICFontRecordPtr

// See: https://developer.apple.com/documentation/applicationservices/icfontrecordptr
type ICFontRecordPtr = *ICFontRecord

// See: https://developer.apple.com/documentation/applicationservices/icmapentryflags
type ICMapEntryFlags = int32

// See: https://developer.apple.com/documentation/applicationservices/icmapentryhandle
type ICMapEntryHandle = *ICMapEntryPtr

// See: https://developer.apple.com/documentation/applicationservices/icmapentryptr
type ICMapEntryPtr = *ICMapEntry

// See: https://developer.apple.com/documentation/applicationservices/icprofileidptr
type ICProfileIDPtr = *ICProfileID

// See: https://developer.apple.com/documentation/applicationservices/icserviceentryflags
type ICServiceEntryFlags = int16

// See: https://developer.apple.com/documentation/applicationservices/icserviceentryhandle
type ICServiceEntryHandle = *ICServiceEntryPtr

// See: https://developer.apple.com/documentation/applicationservices/icserviceentryptr
type ICServiceEntryPtr = *ICServiceEntry

// See: https://developer.apple.com/documentation/applicationservices/icserviceshandle
type ICServicesHandle = *ICServicesPtr

// See: https://developer.apple.com/documentation/applicationservices/icservicesptr
type ICServicesPtr = *ICServices

// See: https://developer.apple.com/documentation/applicationservices/iconactionprocptr
type IconActionProcPtr = func(uint32, unsafe.Pointer, unsafe.Pointer) int16

// See: https://developer.apple.com/documentation/applicationservices/iconactionupp
type IconActionUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/iconalignmenttype
type IconAlignmentType = int16

// See: https://developer.apple.com/documentation/applicationservices/icongetterprocptr
type IconGetterProcPtr = func(uint32, unsafe.Pointer) kernel.Handle

// See: https://developer.apple.com/documentation/applicationservices/icongetterupp
type IconGetterUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/iconselectorvalue
type IconSelectorValue = uint32

// See: https://developer.apple.com/documentation/applicationservices/icontransformtype
type IconTransformType = int16

// See: https://developer.apple.com/documentation/applicationservices/launchflags
type LaunchFlags = uint16

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/ncmconcatprofileset
// NCMConcatProfileSet is opaque storage with the size and alignment C gives NCMConcatProfileSet:
// 32 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 32 into.
type NCMConcatProfileSet [4]uint64

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/ncmconcatprofilespec
// NCMConcatProfileSpec is opaque storage with the size and alignment C gives NCMConcatProfileSpec:
// 16 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 16 into.
type NCMConcatProfileSpec [2]uint64

// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/applicationservices/ncmdeviceprofileinfo
// NCMDeviceProfileInfo is opaque storage with the size and alignment C gives NCMDeviceProfileInfo:
// 1072 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 1072 into.
type NCMDeviceProfileInfo [134]uint64

// See: https://developer.apple.com/documentation/applicationservices/pmbordertype
type PMBorderType = uint16

// See: https://developer.apple.com/documentation/applicationservices/pmcolorspacemodel
type PMColorSpaceModel = uint32

// PMDestinationType is constants that specify a destination for a print job.
//
// See: https://developer.apple.com/documentation/applicationservices/pmdestinationtype
type PMDestinationType = uint16

// PMDuplexMode is constants that specify duplex mode settings.
//
// See: https://developer.apple.com/documentation/applicationservices/pmduplexmode
type PMDuplexMode = uint32

// See: https://developer.apple.com/documentation/applicationservices/pmlayoutdirection
type PMLayoutDirection = uint16

// PMObject is the base type for all the opaque types used in Core Printing.
//
// See: https://developer.apple.com/documentation/applicationservices/pmobject
type PMObject = unsafe.Pointer

// PMOrientation is constants that specify page orientation.
//
// See: https://developer.apple.com/documentation/applicationservices/pmorientation
type PMOrientation = uint16

// PMPPDDomain is constants that specify the domains for PostScript printer description (PPD) files.
//
// See: https://developer.apple.com/documentation/applicationservices/pmppddomain
type PMPPDDomain = uint16

// PMPageFormat is an opaque type that stores the settings in the Page Setup dialog.
//
// See: https://developer.apple.com/documentation/applicationservices/pmpageformat
type PMPageFormat = uintptr

// PMPaper is an opaque type that stores information about the paper used in a print job.
//
// See: https://developer.apple.com/documentation/applicationservices/pmpaper
type PMPaper = uintptr

// PMPaperMargins is a data structure that specifies the unprintable area of a paper object.
//
// See: https://developer.apple.com/documentation/applicationservices/pmpapermargins
type PMPaperMargins = PMRect

// See: https://developer.apple.com/documentation/applicationservices/pmpapertype
type PMPaperType = uint32

// PMPreset is an opaque type that stores information about a named preset available for a print job.
//
// See: https://developer.apple.com/documentation/applicationservices/pmpreset
type PMPreset = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/pmprintdialogoptionflags
type PMPrintDialogOptionFlags = uint32

// PMPrintSession is an opaque type that stores information about a print job.
//
// See: https://developer.apple.com/documentation/applicationservices/pmprintsession
type PMPrintSession = unsafe.Pointer

// PMPrintSettings is an opaque type that stores the settings in the Print dialog.
//
// See: https://developer.apple.com/documentation/applicationservices/pmprintsettings
type PMPrintSettings = uintptr

// PMPrinter is an opaque type that represents a printer.
//
// See: https://developer.apple.com/documentation/applicationservices/pmprinter
type PMPrinter = uintptr

// PMPrinterState is constants that specify the current state of a print queue.
//
// See: https://developer.apple.com/documentation/applicationservices/pmprinterstate
type PMPrinterState = uint16

// PMQualityMode is constants that specify standard options for print quality.
//
// See: https://developer.apple.com/documentation/applicationservices/pmqualitymode
type PMQualityMode = uint32

// See: https://developer.apple.com/documentation/applicationservices/pmscalingalignment
type PMScalingAlignment = uint16

// PMServer is an opaque type that identifies a local or remote print server.
//
// See: https://developer.apple.com/documentation/applicationservices/pmserver
type PMServer = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/pasteboarditemid
type PasteboardItemID = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/pasteboardpromisekeeperprocptr
type PasteboardPromiseKeeperProcPtr = func(PasteboardRef, PasteboardItemID, corefoundation.CFStringRef, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/pathandle
type PatHandle = *PatPtr

// See: https://developer.apple.com/documentation/applicationservices/patptr
type PatPtr = *Pattern

// See: https://developer.apple.com/documentation/applicationservices/pixpathandle
type PixPatHandle = *PixPatPtr

// See: https://developer.apple.com/documentation/applicationservices/pixpatptr
type PixPatPtr = *PixPat

// See: https://developer.apple.com/documentation/applicationservices/ploticonrefflags
type PlotIconRefFlags = uint32

// See: https://developer.apple.com/documentation/applicationservices/polyhandle
type PolyHandle = *PolyPtr

// See: https://developer.apple.com/documentation/applicationservices/polyptr
type PolyPtr = *MacPolygon

// See: https://developer.apple.com/documentation/applicationservices/polygon
type Polygon = MacPolygon

// See: https://developer.apple.com/documentation/applicationservices/printerstatusopcode
type PrinterStatusOpcode = int32

// See: https://developer.apple.com/documentation/applicationservices/processapplicationtransformstate
type ProcessApplicationTransformState = uint32

// See: https://developer.apple.com/documentation/applicationservices/processinfoextendedrecptr
type ProcessInfoExtendedRecPtr = *ProcessInfoExtendedRec

// See: https://developer.apple.com/documentation/applicationservices/processinforecptr
type ProcessInfoRecPtr = *ProcessInfoRec

// See: https://developer.apple.com/documentation/applicationservices/qdarcprocptr
type QDArcProcPtr = func(GrafVerb, unsafe.Pointer, int16, int16)

// See: https://developer.apple.com/documentation/applicationservices/qdarcupp
type QDArcUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdbitsprocptr
type QDBitsProcPtr = func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer, int16, unsafe.Pointer)

// See: https://developer.apple.com/documentation/applicationservices/qdbitsupp
type QDBitsUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdcommentprocptr
type QDCommentProcPtr = func(int16, int16, kernel.Handle)

// See: https://developer.apple.com/documentation/applicationservices/qdcommentupp
type QDCommentUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qderr
type QDErr = int16

// See: https://developer.apple.com/documentation/applicationservices/qdgetpicprocptr
type QDGetPicProcPtr = func(unsafe.Pointer, int16)

// See: https://developer.apple.com/documentation/applicationservices/qdgetpicupp
type QDGetPicUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdjshieldcursorprocptr
type QDJShieldCursorProcPtr = func(int16, int16, int16, int16)

// See: https://developer.apple.com/documentation/applicationservices/qdlineprocptr
type QDLineProcPtr = func(Point)

// See: https://developer.apple.com/documentation/applicationservices/qdlineupp
type QDLineUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdopcodeprocptr
type QDOpcodeProcPtr = func(unsafe.Pointer, unsafe.Pointer, uint16, int16)

// See: https://developer.apple.com/documentation/applicationservices/qdopcodeupp
type QDOpcodeUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdovalprocptr
type QDOvalProcPtr = func(GrafVerb, unsafe.Pointer)

// See: https://developer.apple.com/documentation/applicationservices/qdovalupp
type QDOvalUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdpolyprocptr
type QDPolyProcPtr = func(GrafVerb, PolyHandle)

// See: https://developer.apple.com/documentation/applicationservices/qdpolyupp
type QDPolyUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdprinterstatusprocptr
type QDPrinterStatusProcPtr = func(PrinterStatusOpcode, unsafe.Pointer, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/qdprinterstatusupp
type QDPrinterStatusUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdputpicprocptr
type QDPutPicProcPtr = func(unsafe.Pointer, int16)

// See: https://developer.apple.com/documentation/applicationservices/qdputpicupp
type QDPutPicUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdrrectprocptr
type QDRRectProcPtr = func(GrafVerb, unsafe.Pointer, int16, int16)

// See: https://developer.apple.com/documentation/applicationservices/qdrrectupp
type QDRRectUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdrectprocptr
type QDRectProcPtr = func(GrafVerb, unsafe.Pointer)

// See: https://developer.apple.com/documentation/applicationservices/qdrectupp
type QDRectUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdregionparsedirection
type QDRegionParseDirection = int32

// See: https://developer.apple.com/documentation/applicationservices/qdrgnprocptr
type QDRgnProcPtr = func(GrafVerb, unsafe.Pointer)

// See: https://developer.apple.com/documentation/applicationservices/qdrgnupp
type QDRgnUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdstdglyphsprocptr
type QDStdGlyphsProcPtr = func(unsafe.Pointer, int32) int32

// See: https://developer.apple.com/documentation/applicationservices/qdstdglyphsupp
type QDStdGlyphsUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdtextprocptr
type QDTextProcPtr = func(int16, unsafe.Pointer, Point, Point)

// See: https://developer.apple.com/documentation/applicationservices/qdtextupp
type QDTextUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/qdtxmeasprocptr
type QDTxMeasProcPtr = func(int16, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) int16

// See: https://developer.apple.com/documentation/applicationservices/qdtxmeasupp
type QDTxMeasUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/redrawbackgroundprocptr
type RedrawBackgroundProcPtr = func(unsafe.Pointer, coreservices.UniCharArrayOffset, int32, unsafe.Pointer, int32) bool

// See: https://developer.apple.com/documentation/applicationservices/redrawbackgroundupp
type RedrawBackgroundUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/regiontorectsprocptr
type RegionToRectsProcPtr = func(uint16, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/applicationservices/regiontorectsupp
type RegionToRectsUPP = unsafe.Pointer

// See: https://developer.apple.com/documentation/applicationservices/sizeresourcerechandle
type SizeResourceRecHandle = *SizeResourceRecPtr

// See: https://developer.apple.com/documentation/applicationservices/sizeresourcerecptr
type SizeResourceRecPtr = *SizeResourceRec

// SpeechChannel is defines a pointer to a speech channel record.
//
// See: https://developer.apple.com/documentation/applicationservices/speechchannel
type SpeechChannel = *SpeechChannelRecord

// SpeechErrorCFProcPtr is defines a pointer to an error callback function that handles syntax errors within commands embedded in a [CFString] object being processed by the Speech Synthesis Manager.
//
// See: https://developer.apple.com/documentation/applicationservices/speecherrorcfprocptr
type SpeechErrorCFProcPtr = func(chan_ *SpeechChannelRecord, refCon uintptr, theError corefoundation.CFErrorRef)

// SpeechWordCFProcPtr is defines a pointer to a Core Foundation-based word callback function that is called by the Speech Synthesis Manager before it pronounces a word.
//
// See: https://developer.apple.com/documentation/applicationservices/speechwordcfprocptr
type SpeechWordCFProcPtr = func(chan_ *SpeechChannelRecord, refCon uintptr, aString corefoundation.CFStringRef, wordRange corefoundation.CFRange)

// See: https://developer.apple.com/documentation/applicationservices/translationflags
type TranslationFlags = uint32

// See: https://developer.apple.com/documentation/applicationservices/translationref
type TranslationRef uintptr

// See: https://developer.apple.com/documentation/applicationservices/trunccode
type TruncCode = int16

// UAZoomChangeFocusType is defines the Universal Access zoom change focus type.
//
// See: https://developer.apple.com/documentation/applicationservices/uazoomchangefocustype
type UAZoomChangeFocusType = uint32

// VDGamRecPtr is represents a type used by the Video Components API.
//
// See: https://developer.apple.com/documentation/applicationservices/vdgamrecptr
type VDGamRecPtr = *VDGammaRecord

// See: https://developer.apple.com/documentation/applicationservices/voicespecptr
type VoiceSpecPtr = *VoiceSpec
