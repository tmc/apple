// Code generated from Apple documentation for CoreText. DO NOT EDIT.

package coretext

import (
	"fmt"
)

// See: https://developer.apple.com/documentation/CoreText/CTCharacterCollection
type CTCharacterCollection uint16

const (
	KCTAdobeCNS1CharacterCollection   CTCharacterCollection = 1
	KCTAdobeGB1CharacterCollection    CTCharacterCollection = 2
	KCTAdobeJapan1CharacterCollection CTCharacterCollection = 3
	KCTAdobeJapan2CharacterCollection CTCharacterCollection = 4
	KCTAdobeKorea1CharacterCollection CTCharacterCollection = 5
	// KCTCharacterCollectionAdobeCNS1: The Adobe-CNS1 mapping.
	KCTCharacterCollectionAdobeCNS1 CTCharacterCollection = 1
	// KCTCharacterCollectionAdobeGB1: The Adobe-GB1 mapping.
	KCTCharacterCollectionAdobeGB1 CTCharacterCollection = 2
	// KCTCharacterCollectionAdobeJapan1: The Adobe-Japan1 mapping.
	KCTCharacterCollectionAdobeJapan1 CTCharacterCollection = 3
	// KCTCharacterCollectionAdobeJapan2: The Adobe-Japan2 mapping.
	KCTCharacterCollectionAdobeJapan2 CTCharacterCollection = 4
	// KCTCharacterCollectionAdobeKorea1: The Adobe-Korea1 mapping.
	KCTCharacterCollectionAdobeKorea1 CTCharacterCollection = 5
	// KCTCharacterCollectionIdentityMapping: The character identifier is equal to the glyph index.
	KCTCharacterCollectionIdentityMapping CTCharacterCollection = 0
	KCTIdentityMappingCharacterCollection CTCharacterCollection = 0
)

func (e CTCharacterCollection) String() string {
	switch e {
	case KCTAdobeCNS1CharacterCollection:
		return "KCTAdobeCNS1CharacterCollection"
	case KCTAdobeGB1CharacterCollection:
		return "KCTAdobeGB1CharacterCollection"
	case KCTAdobeJapan1CharacterCollection:
		return "KCTAdobeJapan1CharacterCollection"
	case KCTAdobeJapan2CharacterCollection:
		return "KCTAdobeJapan2CharacterCollection"
	case KCTAdobeKorea1CharacterCollection:
		return "KCTAdobeKorea1CharacterCollection"
	case KCTCharacterCollectionIdentityMapping:
		return "KCTCharacterCollectionIdentityMapping"
	default:
		return fmt.Sprintf("CTCharacterCollection(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontCollectionCopyOptions
type CTFontCollectionCopyOptions uint32

const (
	// KCTFontCollectionCopyDefaultOptions: Passing this option indicates that defaults are to be used.
	KCTFontCollectionCopyDefaultOptions CTFontCollectionCopyOptions = 0
	// KCTFontCollectionCopyStandardSort: Passing this option indicates that the return values should be sorted in standard UI order, suitable for display to the user.
	KCTFontCollectionCopyStandardSort CTFontCollectionCopyOptions = 2
	// KCTFontCollectionCopyUnique: Passing this option indicates that duplicate values should be removed from the results.
	KCTFontCollectionCopyUnique CTFontCollectionCopyOptions = 1
)

func (e CTFontCollectionCopyOptions) String() string {
	switch e {
	case KCTFontCollectionCopyDefaultOptions:
		return "KCTFontCollectionCopyDefaultOptions"
	case KCTFontCollectionCopyStandardSort:
		return "KCTFontCollectionCopyStandardSort"
	case KCTFontCollectionCopyUnique:
		return "KCTFontCollectionCopyUnique"
	default:
		return fmt.Sprintf("CTFontCollectionCopyOptions(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontDescriptorMatchingState
type CTFontDescriptorMatchingState uint32

const (
	// KCTFontDescriptorMatchingDidBegin: A state that indicates matching is about to begin.
	KCTFontDescriptorMatchingDidBegin CTFontDescriptorMatchingState = 0
	// KCTFontDescriptorMatchingDidFailWithError: A state that indicates an error.
	KCTFontDescriptorMatchingDidFailWithError CTFontDescriptorMatchingState = 8
	// KCTFontDescriptorMatchingDidFinish: A state that indicates matching is done.
	KCTFontDescriptorMatchingDidFinish CTFontDescriptorMatchingState = 1
	// KCTFontDescriptorMatchingDidFinishDownloading: A state that indicates downloading is done.
	KCTFontDescriptorMatchingDidFinishDownloading CTFontDescriptorMatchingState = 6
	// KCTFontDescriptorMatchingDidMatch: A state that indicates the font descriptor match is successful.
	KCTFontDescriptorMatchingDidMatch CTFontDescriptorMatchingState = 7
	// KCTFontDescriptorMatchingDownloading: A state that indicates downloading is in progress.
	KCTFontDescriptorMatchingDownloading CTFontDescriptorMatchingState = 5
	// KCTFontDescriptorMatchingStalled: A state that indicates that matching is stalled, such as while waiting for a server response.
	KCTFontDescriptorMatchingStalled CTFontDescriptorMatchingState = 3
	// KCTFontDescriptorMatchingWillBeginDownloading: A state that indicates downloading is about to begin.
	KCTFontDescriptorMatchingWillBeginDownloading CTFontDescriptorMatchingState = 4
	// KCTFontDescriptorMatchingWillBeginQuerying: A state that indicates communication with the server is about to begin.
	KCTFontDescriptorMatchingWillBeginQuerying CTFontDescriptorMatchingState = 2
)

func (e CTFontDescriptorMatchingState) String() string {
	switch e {
	case KCTFontDescriptorMatchingDidBegin:
		return "KCTFontDescriptorMatchingDidBegin"
	case KCTFontDescriptorMatchingDidFailWithError:
		return "KCTFontDescriptorMatchingDidFailWithError"
	case KCTFontDescriptorMatchingDidFinish:
		return "KCTFontDescriptorMatchingDidFinish"
	case KCTFontDescriptorMatchingDidFinishDownloading:
		return "KCTFontDescriptorMatchingDidFinishDownloading"
	case KCTFontDescriptorMatchingDidMatch:
		return "KCTFontDescriptorMatchingDidMatch"
	case KCTFontDescriptorMatchingDownloading:
		return "KCTFontDescriptorMatchingDownloading"
	case KCTFontDescriptorMatchingStalled:
		return "KCTFontDescriptorMatchingStalled"
	case KCTFontDescriptorMatchingWillBeginDownloading:
		return "KCTFontDescriptorMatchingWillBeginDownloading"
	case KCTFontDescriptorMatchingWillBeginQuerying:
		return "KCTFontDescriptorMatchingWillBeginQuerying"
	default:
		return fmt.Sprintf("CTFontDescriptorMatchingState(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontFormat
type CTFontFormat uint32

const (
	// KCTFontFormatBitmap: The font is a bitmap-only format.
	KCTFontFormatBitmap CTFontFormat = 5
	// KCTFontFormatOpenTypePostScript: The font is an OpenType format containing PostScript data.
	KCTFontFormatOpenTypePostScript CTFontFormat = 1
	// KCTFontFormatOpenTypeTrueType: The font is an OpenType format containing TrueType data.
	KCTFontFormatOpenTypeTrueType CTFontFormat = 2
	// KCTFontFormatPostScript: The font is a recognized PostScript format.
	KCTFontFormatPostScript CTFontFormat = 4
	// KCTFontFormatTrueType: The font is a recognized TrueType format.
	KCTFontFormatTrueType CTFontFormat = 3
	// KCTFontFormatUnrecognized: The font is not a recognized format.
	KCTFontFormatUnrecognized CTFontFormat = 0
)

func (e CTFontFormat) String() string {
	switch e {
	case KCTFontFormatBitmap:
		return "KCTFontFormatBitmap"
	case KCTFontFormatOpenTypePostScript:
		return "KCTFontFormatOpenTypePostScript"
	case KCTFontFormatOpenTypeTrueType:
		return "KCTFontFormatOpenTypeTrueType"
	case KCTFontFormatPostScript:
		return "KCTFontFormatPostScript"
	case KCTFontFormatTrueType:
		return "KCTFontFormatTrueType"
	case KCTFontFormatUnrecognized:
		return "KCTFontFormatUnrecognized"
	default:
		return fmt.Sprintf("CTFontFormat(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontManagerAutoActivationSetting
type CTFontManagerAutoActivationSetting uint32

const ()

// See: https://developer.apple.com/documentation/CoreText/CTFontManagerError
type CTFontManagerError int

const (
	// KCTFontManagerErrorAlreadyRegistered: An error that indicates the file is already registered in the specified scope.
	KCTFontManagerErrorAlreadyRegistered CTFontManagerError = 105
	// KCTFontManagerErrorAssetNotFound: An error that indicates the asset isn’t found.
	KCTFontManagerErrorAssetNotFound CTFontManagerError = 107
	// KCTFontManagerErrorCancelledByUser: An error that indicates the user cancelled the operation.
	KCTFontManagerErrorCancelledByUser CTFontManagerError = 304
	// KCTFontManagerErrorDuplicatedName: An error that indicates the file can’t register because of a duplicate font name.
	KCTFontManagerErrorDuplicatedName CTFontManagerError = 305
	// KCTFontManagerErrorExceededResourceLimit: An error that indicates an operation failure due to a system limitation.
	KCTFontManagerErrorExceededResourceLimit CTFontManagerError = 106
	// KCTFontManagerErrorFileNotFound: An error that indicates the file doesn’t exist at the specified URL.
	KCTFontManagerErrorFileNotFound CTFontManagerError = 101
	// KCTFontManagerErrorInUse: An error that indicates the font file is actively in use and can’t be unregistered.
	KCTFontManagerErrorInUse CTFontManagerError = 202
	// KCTFontManagerErrorInsufficientInfo: An error that indicates the font descriptor doesn’t have the necessary information to specify a font file.
	KCTFontManagerErrorInsufficientInfo CTFontManagerError = 303
	// KCTFontManagerErrorInsufficientPermissions: An error that indicates insufficient permissions to access the file.
	KCTFontManagerErrorInsufficientPermissions CTFontManagerError = 102
	// KCTFontManagerErrorInvalidFilePath: An error that indicates the file isn’t in an allowed location, which must be either in the app’s bundle or an on-demand resource.
	KCTFontManagerErrorInvalidFilePath CTFontManagerError = 306
	// KCTFontManagerErrorInvalidFontData: An error that indicates the file contains invalid font data that could cause system problems.
	KCTFontManagerErrorInvalidFontData CTFontManagerError = 104
	// KCTFontManagerErrorMissingEntitlement: An error that indicates the file can’t be processed because the provider doesn’t have a necessary entitlement.
	KCTFontManagerErrorMissingEntitlement CTFontManagerError = 302
	// KCTFontManagerErrorNotRegistered: An error that indicates the file isn’t registered in the specified scope.
	KCTFontManagerErrorNotRegistered CTFontManagerError = 201
	// KCTFontManagerErrorRegistrationFailed: An error that indicates the file can’t be processed due to an unexpected FontProvider error.
	KCTFontManagerErrorRegistrationFailed CTFontManagerError = 301
	// KCTFontManagerErrorSystemRequired: An error that indicates the file is required by the system and can’t be unregistered.
	KCTFontManagerErrorSystemRequired CTFontManagerError = 203
	// KCTFontManagerErrorUnrecognizedFormat: An error that indicates the file’s format is unrecognized or unsupported.
	KCTFontManagerErrorUnrecognizedFormat CTFontManagerError = 103
	// KCTFontManagerErrorUnsupportedScope: An error that indicates the specified scope isn’t supported.
	KCTFontManagerErrorUnsupportedScope CTFontManagerError = 307
)

func (e CTFontManagerError) String() string {
	switch e {
	case KCTFontManagerErrorAlreadyRegistered:
		return "KCTFontManagerErrorAlreadyRegistered"
	case KCTFontManagerErrorAssetNotFound:
		return "KCTFontManagerErrorAssetNotFound"
	case KCTFontManagerErrorCancelledByUser:
		return "KCTFontManagerErrorCancelledByUser"
	case KCTFontManagerErrorDuplicatedName:
		return "KCTFontManagerErrorDuplicatedName"
	case KCTFontManagerErrorExceededResourceLimit:
		return "KCTFontManagerErrorExceededResourceLimit"
	case KCTFontManagerErrorFileNotFound:
		return "KCTFontManagerErrorFileNotFound"
	case KCTFontManagerErrorInUse:
		return "KCTFontManagerErrorInUse"
	case KCTFontManagerErrorInsufficientInfo:
		return "KCTFontManagerErrorInsufficientInfo"
	case KCTFontManagerErrorInsufficientPermissions:
		return "KCTFontManagerErrorInsufficientPermissions"
	case KCTFontManagerErrorInvalidFilePath:
		return "KCTFontManagerErrorInvalidFilePath"
	case KCTFontManagerErrorInvalidFontData:
		return "KCTFontManagerErrorInvalidFontData"
	case KCTFontManagerErrorMissingEntitlement:
		return "KCTFontManagerErrorMissingEntitlement"
	case KCTFontManagerErrorNotRegistered:
		return "KCTFontManagerErrorNotRegistered"
	case KCTFontManagerErrorRegistrationFailed:
		return "KCTFontManagerErrorRegistrationFailed"
	case KCTFontManagerErrorSystemRequired:
		return "KCTFontManagerErrorSystemRequired"
	case KCTFontManagerErrorUnrecognizedFormat:
		return "KCTFontManagerErrorUnrecognizedFormat"
	case KCTFontManagerErrorUnsupportedScope:
		return "KCTFontManagerErrorUnsupportedScope"
	default:
		return fmt.Sprintf("CTFontManagerError(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontManagerScope
type CTFontManagerScope uint32

const (
	// KCTFontManagerScopeNone: No scope is defined.
	KCTFontManagerScopeNone CTFontManagerScope = 0
	// KCTFontManagerScopePersistent: The font is available to all processes for the current user session and will be available in subsequent sessions unless unregistered.
	KCTFontManagerScopePersistent CTFontManagerScope = 2
	// KCTFontManagerScopeProcess: The font is available to the current process for the duration of the process unless directly unregistered.
	KCTFontManagerScopeProcess CTFontManagerScope = 1
	// KCTFontManagerScopeSession: The font is available to the current user session but won’t be available in subsequent sessions.
	KCTFontManagerScopeSession CTFontManagerScope = 3
	KCTFontManagerScopeUser    CTFontManagerScope = 2
)

func (e CTFontManagerScope) String() string {
	switch e {
	case KCTFontManagerScopeNone:
		return "KCTFontManagerScopeNone"
	case KCTFontManagerScopePersistent:
		return "KCTFontManagerScopePersistent"
	case KCTFontManagerScopeProcess:
		return "KCTFontManagerScopeProcess"
	case KCTFontManagerScopeSession:
		return "KCTFontManagerScopeSession"
	default:
		return fmt.Sprintf("CTFontManagerScope(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontOptions
type CTFontOptions uint

const (
	// KCTFontOptionsDefault: Default options are used.
	KCTFontOptionsDefault CTFontOptions = 0
	// KCTFontOptionsPreferSystemFont: Font matching prefers to match Apple system fonts.
	KCTFontOptionsPreferSystemFont CTFontOptions = 4
	// KCTFontOptionsPreventAutoActivation: Prevents automatic font activation.
	KCTFontOptionsPreventAutoActivation CTFontOptions = 1
	KCTFontOptionsPreventAutoDownload   CTFontOptions = 2
)

func (e CTFontOptions) String() string {
	switch e {
	case KCTFontOptionsDefault:
		return "KCTFontOptionsDefault"
	case KCTFontOptionsPreferSystemFont:
		return "KCTFontOptionsPreferSystemFont"
	case KCTFontOptionsPreventAutoActivation:
		return "KCTFontOptionsPreventAutoActivation"
	case KCTFontOptionsPreventAutoDownload:
		return "KCTFontOptionsPreventAutoDownload"
	default:
		return fmt.Sprintf("CTFontOptions(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontOrientation
type CTFontOrientation uint32

const (
	KCTFontDefaultOrientation    CTFontOrientation = 0
	KCTFontHorizontalOrientation CTFontOrientation = 1
	// KCTFontOrientationDefault: The native orientation of the font.
	KCTFontOrientationDefault CTFontOrientation = 0
	// KCTFontOrientationHorizontal: The horizontal orientation.
	KCTFontOrientationHorizontal CTFontOrientation = 1
	// KCTFontOrientationVertical: The vertical orientation.
	KCTFontOrientationVertical CTFontOrientation = 2
	KCTFontVerticalOrientation CTFontOrientation = 2
)

func (e CTFontOrientation) String() string {
	switch e {
	case KCTFontDefaultOrientation:
		return "KCTFontDefaultOrientation"
	case KCTFontHorizontalOrientation:
		return "KCTFontHorizontalOrientation"
	case KCTFontOrientationVertical:
		return "KCTFontOrientationVertical"
	default:
		return fmt.Sprintf("CTFontOrientation(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontStylisticClass
type CTFontStylisticClass uint32

const (
	// KCTFontClarendonSerifsClass: The font’s style is a variation of the Oldstyle Serifs and the Transitional Serifs.
	KCTFontClarendonSerifsClass CTFontStylisticClass = 1073741824
	// KCTFontClassClarendonSerifs: A font style variation of the Oldstyle Serifs and the Transitional Serifs.
	KCTFontClassClarendonSerifs CTFontStylisticClass = 1073741824
	// KCTFontClassFreeformSerifs: A font style that includes serifs but expresses a design freedom that doesn’t generally fit within the other serif design classifications.
	KCTFontClassFreeformSerifs CTFontStylisticClass = 1879048192
	// KCTFontClassModernSerifs: A font style based on the Latin printing style of the 20th century.
	KCTFontClassModernSerifs CTFontStylisticClass = 805306368
	// KCTFontClassOldStyleSerifs: A font style based on the Latin printing style of the 15th to 17th century.
	KCTFontClassOldStyleSerifs CTFontStylisticClass = 268435456
	// KCTFontClassOrnamentals: A font style that includes highly decorated or stylized character shapes such as those typically used in headlines.
	KCTFontClassOrnamentals CTFontStylisticClass = 2415919104
	// KCTFontClassSansSerif: A font style that includes most basic letter forms (excluding Scripts and Ornamentals) that do not have serifs on the strokes.
	KCTFontClassSansSerif CTFontStylisticClass = 2147483648
	// KCTFontClassScripts: A font style among those typefaces designed to simulate handwriting.
	KCTFontClassScripts CTFontStylisticClass = 2684354560
	// KCTFontClassSlabSerifs: A font style characterized by serifs with a square transition between the strokes and the serifs (no brackets).
	KCTFontClassSlabSerifs CTFontStylisticClass = 1342177280
	// KCTFontClassSymbolic: A generally design-independent font style.
	KCTFontClassSymbolic CTFontStylisticClass = 3221225472
	// KCTFontClassTransitionalSerifs: A font style based on the Latin printing style of the 18th to 19th century.
	KCTFontClassTransitionalSerifs CTFontStylisticClass = 536870912
	// KCTFontClassUnknown: The font has no design classification.
	KCTFontClassUnknown CTFontStylisticClass = 0
	// KCTFontFreeformSerifsClass: The font’s style includes serifs but expresses a design freedom that doesn’t generally fit within the other serif design classifications.
	KCTFontFreeformSerifsClass CTFontStylisticClass = 1879048192
	// KCTFontModernSerifsClass: The font’s style is based on the Latin printing style of the 20th century.
	KCTFontModernSerifsClass CTFontStylisticClass = 805306368
	// KCTFontOldStyleSerifsClass: The font’s style is based on the Latin printing style of the 15th to 17th century.
	KCTFontOldStyleSerifsClass CTFontStylisticClass = 268435456
	// KCTFontOrnamentalsClass: The font’s style includes highly decorated or stylized character shapes such as those typically used in headlines.
	KCTFontOrnamentalsClass CTFontStylisticClass = 2415919104
	// KCTFontSansSerifClass: The font’s style includes most basic letter forms (excluding Scripts and Ornamentals) that do not have serifs on the strokes.
	KCTFontSansSerifClass CTFontStylisticClass = 2147483648
	// KCTFontScriptsClass: The font’s style is among those typefaces designed to simulate handwriting.
	KCTFontScriptsClass CTFontStylisticClass = 2684354560
	// KCTFontSlabSerifsClass: The font’s style is characterized by serifs with a square transition between the strokes and the serifs (no brackets).
	KCTFontSlabSerifsClass CTFontStylisticClass = 1342177280
	// KCTFontSymbolicClass: The font’s style is generally design independent.
	KCTFontSymbolicClass CTFontStylisticClass = 3221225472
	// KCTFontTransitionalSerifsClass: The font’s style is based on the Latin printing style of the 18th to 19th century.
	KCTFontTransitionalSerifsClass CTFontStylisticClass = 536870912
	// KCTFontUnknownClass: The font has no design classification.
	KCTFontUnknownClass CTFontStylisticClass = 0
)

func (e CTFontStylisticClass) String() string {
	switch e {
	case KCTFontClarendonSerifsClass:
		return "KCTFontClarendonSerifsClass"
	case KCTFontClassFreeformSerifs:
		return "KCTFontClassFreeformSerifs"
	case KCTFontClassModernSerifs:
		return "KCTFontClassModernSerifs"
	case KCTFontClassOldStyleSerifs:
		return "KCTFontClassOldStyleSerifs"
	case KCTFontClassOrnamentals:
		return "KCTFontClassOrnamentals"
	case KCTFontClassSansSerif:
		return "KCTFontClassSansSerif"
	case KCTFontClassScripts:
		return "KCTFontClassScripts"
	case KCTFontClassSlabSerifs:
		return "KCTFontClassSlabSerifs"
	case KCTFontClassSymbolic:
		return "KCTFontClassSymbolic"
	case KCTFontClassTransitionalSerifs:
		return "KCTFontClassTransitionalSerifs"
	case KCTFontClassUnknown:
		return "KCTFontClassUnknown"
	default:
		return fmt.Sprintf("CTFontStylisticClass(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontSymbolicTraits
type CTFontSymbolicTraits uint32

const (
	// KCTFontBoldTrait: The font typestyle is boldface.
	KCTFontBoldTrait CTFontSymbolicTraits = 2
	// KCTFontClassMaskTrait: Mask for the font class.
	KCTFontClassMaskTrait CTFontSymbolicTraits = 4026531840
	// KCTFontColorGlyphsTrait: The font contains color glyphs.
	KCTFontColorGlyphsTrait CTFontSymbolicTraits = 8192
	// KCTFontCompositeTrait: The font is in Composite Font Reference format.
	KCTFontCompositeTrait CTFontSymbolicTraits = 16384
	// KCTFontCondensedTrait: The font typestyle is condensed.
	KCTFontCondensedTrait CTFontSymbolicTraits = 64
	// KCTFontExpandedTrait: The font typestyle is expanded.
	KCTFontExpandedTrait CTFontSymbolicTraits = 32
	// KCTFontItalicTrait: The font typestyle is italic.
	KCTFontItalicTrait CTFontSymbolicTraits = 1
	// KCTFontMonoSpaceTrait: The font uses fixed-pitch glyphs if available.
	KCTFontMonoSpaceTrait CTFontSymbolicTraits = 1024
	// KCTFontTraitBold: The font typestyle is boldface.
	KCTFontTraitBold CTFontSymbolicTraits = 2
	// KCTFontTraitClassMask: Mask for the font class.
	KCTFontTraitClassMask CTFontSymbolicTraits = 4026531840
	// KCTFontTraitColorGlyphs: The font contains color glyphs.
	KCTFontTraitColorGlyphs CTFontSymbolicTraits = 8192
	// KCTFontTraitComposite: The font is in Composite Font Reference format.
	KCTFontTraitComposite CTFontSymbolicTraits = 16384
	// KCTFontTraitCondensed: The font typestyle is condensed.
	KCTFontTraitCondensed CTFontSymbolicTraits = 64
	// KCTFontTraitExpanded: The font typestyle is expanded.
	KCTFontTraitExpanded CTFontSymbolicTraits = 32
	// KCTFontTraitItalic: The font typestyle is italic.
	KCTFontTraitItalic CTFontSymbolicTraits = 1
	// KCTFontTraitMonoSpace: The font uses fixed-pitch glyphs if available.
	KCTFontTraitMonoSpace CTFontSymbolicTraits = 1024
	// KCTFontTraitUIOptimized: The font synthesizes appropriate attributes for user interface rendering, such as control titles, if necessary.
	KCTFontTraitUIOptimized CTFontSymbolicTraits = 4096
	// KCTFontTraitVertical: The font uses vertical glyph variants and metrics.
	KCTFontTraitVertical CTFontSymbolicTraits = 2048
	// KCTFontUIOptimizedTrait: The font synthesizes appropriate attributes for user interface rendering, such as control titles, if necessary.
	KCTFontUIOptimizedTrait CTFontSymbolicTraits = 4096
	// KCTFontVerticalTrait: The font uses vertical glyph variants and metrics.
	KCTFontVerticalTrait CTFontSymbolicTraits = 2048
)

func (e CTFontSymbolicTraits) String() string {
	switch e {
	case KCTFontBoldTrait:
		return "KCTFontBoldTrait"
	case KCTFontClassMaskTrait:
		return "KCTFontClassMaskTrait"
	case KCTFontColorGlyphsTrait:
		return "KCTFontColorGlyphsTrait"
	case KCTFontCompositeTrait:
		return "KCTFontCompositeTrait"
	case KCTFontCondensedTrait:
		return "KCTFontCondensedTrait"
	case KCTFontExpandedTrait:
		return "KCTFontExpandedTrait"
	case KCTFontItalicTrait:
		return "KCTFontItalicTrait"
	case KCTFontMonoSpaceTrait:
		return "KCTFontMonoSpaceTrait"
	case KCTFontTraitUIOptimized:
		return "KCTFontTraitUIOptimized"
	case KCTFontTraitVertical:
		return "KCTFontTraitVertical"
	default:
		return fmt.Sprintf("CTFontSymbolicTraits(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontTableOptions
type CTFontTableOptions uint32

const (
	// KCTFontTableOptionNoOptions: No font table options are specified.
	KCTFontTableOptionNoOptions CTFontTableOptions = 0
	// Deprecated.
	KCTFontTableOptionExcludeSynthetic CTFontTableOptions = 1
)

func (e CTFontTableOptions) String() string {
	switch e {
	case KCTFontTableOptionNoOptions:
		return "KCTFontTableOptionNoOptions"
	case KCTFontTableOptionExcludeSynthetic:
		return "KCTFontTableOptionExcludeSynthetic"
	default:
		return fmt.Sprintf("CTFontTableOptions(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFontUIFontType
type CTFontUIFontType uint32

const (
	KCTFontAlertHeaderFontType            CTFontUIFontType = 18
	KCTFontApplicationFontType            CTFontUIFontType = 9
	KCTFontControlContentFontType         CTFontUIFontType = 26
	KCTFontEmphasizedSystemDetailFontType CTFontUIFontType = 20
	KCTFontEmphasizedSystemFontType       CTFontUIFontType = 3
	KCTFontLabelFontType                  CTFontUIFontType = 10
	KCTFontMenuItemCmdKeyFontType         CTFontUIFontType = 14
	KCTFontMenuItemFontType               CTFontUIFontType = 12
	KCTFontMenuItemMarkFontType           CTFontUIFontType = 13
	KCTFontMenuTitleFontType              CTFontUIFontType = 11
	KCTFontMessageFontType                CTFontUIFontType = 23
	KCTFontMiniEmphasizedSystemFontType   CTFontUIFontType = 7
	KCTFontMiniSystemFontType             CTFontUIFontType = 6
	KCTFontNoFontType                     CTFontUIFontType = 4294967295
	KCTFontPaletteFontType                CTFontUIFontType = 24
	KCTFontPushButtonFontType             CTFontUIFontType = 16
	KCTFontSmallEmphasizedSystemFontType  CTFontUIFontType = 5
	KCTFontSmallSystemFontType            CTFontUIFontType = 4
	KCTFontSmallToolbarFontType           CTFontUIFontType = 22
	KCTFontSystemDetailFontType           CTFontUIFontType = 19
	KCTFontSystemFontType                 CTFontUIFontType = 2
	KCTFontToolTipFontType                CTFontUIFontType = 25
	KCTFontToolbarFontType                CTFontUIFontType = 21
	// KCTFontUIFontAlertHeader: The font for alert headers.
	KCTFontUIFontAlertHeader CTFontUIFontType = 18
	// KCTFontUIFontApplication: The default font for text documents.
	KCTFontUIFontApplication CTFontUIFontType = 9
	// KCTFontUIFontControlContent: The font for contents of user-interface controls.
	KCTFontUIFontControlContent CTFontUIFontType = 26
	// KCTFontUIFontEmphasizedSystem: The system font for emphasis in alerts.
	KCTFontUIFontEmphasizedSystem CTFontUIFontType = 3
	// KCTFontUIFontEmphasizedSystemDetail: The system font for emphasis in details.
	KCTFontUIFontEmphasizedSystemDetail CTFontUIFontType = 20
	// KCTFontUIFontLabel: The font for labels and tick marks on full-size sliders.
	KCTFontUIFontLabel CTFontUIFontType = 10
	// KCTFontUIFontMenuItem: The font for menu items.
	KCTFontUIFontMenuItem CTFontUIFontType = 12
	// KCTFontUIFontMenuItemCmdKey: The font for menu-item command-key equivalents.
	KCTFontUIFontMenuItemCmdKey CTFontUIFontType = 14
	// KCTFontUIFontMenuItemMark: The font to draw menu-item marks.
	KCTFontUIFontMenuItemMark CTFontUIFontType = 13
	// KCTFontUIFontMenuTitle: The font for menu titles.
	KCTFontUIFontMenuTitle CTFontUIFontType = 11
	// KCTFontUIFontMessage: The font for standard interface items, such as button labels and menu items.
	KCTFontUIFontMessage CTFontUIFontType = 23
	// KCTFontUIFontMiniEmphasizedSystem: The miniature system font for emphasis.
	KCTFontUIFontMiniEmphasizedSystem CTFontUIFontType = 7
	// KCTFontUIFontMiniSystem: The standard miniature system font for mini controls and utility window labels and text.
	KCTFontUIFontMiniSystem CTFontUIFontType = 6
	// KCTFontUIFontNone: The user-interface font type isn’t specified.
	KCTFontUIFontNone CTFontUIFontType = 4294967295
	// KCTFontUIFontPalette: The font in tool palettes.
	KCTFontUIFontPalette CTFontUIFontType = 24
	// KCTFontUIFontPushButton: The font for a push button, a rounded rectangular button with a text label on it.
	KCTFontUIFontPushButton CTFontUIFontType = 16
	// KCTFontUIFontSmallEmphasizedSystem: The small system font for emphasis.
	KCTFontUIFontSmallEmphasizedSystem CTFontUIFontType = 5
	// KCTFontUIFontSmallSystem: The standard small system font for informative text in alerts, column headings in lists, help tags, and small controls.
	KCTFontUIFontSmallSystem CTFontUIFontType = 4
	// KCTFontUIFontSmallToolbar: The small font for labels of toolbar items.
	KCTFontUIFontSmallToolbar CTFontUIFontType = 22
	// KCTFontUIFontSystem: The system font for standard user-interface items, such as button labels and menu items.
	KCTFontUIFontSystem CTFontUIFontType = 2
	// KCTFontUIFontSystemDetail: The standard system font for details.
	KCTFontUIFontSystemDetail CTFontUIFontType = 19
	// KCTFontUIFontToolTip: The font for tool tips.
	KCTFontUIFontToolTip CTFontUIFontType = 25
	// KCTFontUIFontToolbar: The font used for labels of toolbar items.
	KCTFontUIFontToolbar CTFontUIFontType = 21
	// KCTFontUIFontUser: The default font for documents and other text whose font the user can typically change.
	KCTFontUIFontUser CTFontUIFontType = 0
	// KCTFontUIFontUserFixedPitch: The default font for documents and other text under the user’s control when that font is fixed-pitch.
	KCTFontUIFontUserFixedPitch CTFontUIFontType = 1
	// KCTFontUIFontUtilityWindowTitle: The font for utility window titles.
	KCTFontUIFontUtilityWindowTitle CTFontUIFontType = 17
	// KCTFontUIFontViews: The default view font for text in lists and tables.
	KCTFontUIFontViews CTFontUIFontType = 8
	// KCTFontUIFontWindowTitle: The font for window titles.
	KCTFontUIFontWindowTitle          CTFontUIFontType = 15
	KCTFontUserFixedPitchFontType     CTFontUIFontType = 1
	KCTFontUserFontType               CTFontUIFontType = 0
	KCTFontUtilityWindowTitleFontType CTFontUIFontType = 17
	KCTFontViewsFontType              CTFontUIFontType = 8
	KCTFontWindowTitleFontType        CTFontUIFontType = 15
)

func (e CTFontUIFontType) String() string {
	switch e {
	case KCTFontAlertHeaderFontType:
		return "KCTFontAlertHeaderFontType"
	case KCTFontApplicationFontType:
		return "KCTFontApplicationFontType"
	case KCTFontControlContentFontType:
		return "KCTFontControlContentFontType"
	case KCTFontEmphasizedSystemDetailFontType:
		return "KCTFontEmphasizedSystemDetailFontType"
	case KCTFontEmphasizedSystemFontType:
		return "KCTFontEmphasizedSystemFontType"
	case KCTFontLabelFontType:
		return "KCTFontLabelFontType"
	case KCTFontMenuItemCmdKeyFontType:
		return "KCTFontMenuItemCmdKeyFontType"
	case KCTFontMenuItemFontType:
		return "KCTFontMenuItemFontType"
	case KCTFontMenuItemMarkFontType:
		return "KCTFontMenuItemMarkFontType"
	case KCTFontMenuTitleFontType:
		return "KCTFontMenuTitleFontType"
	case KCTFontMessageFontType:
		return "KCTFontMessageFontType"
	case KCTFontMiniEmphasizedSystemFontType:
		return "KCTFontMiniEmphasizedSystemFontType"
	case KCTFontMiniSystemFontType:
		return "KCTFontMiniSystemFontType"
	case KCTFontNoFontType:
		return "KCTFontNoFontType"
	case KCTFontPaletteFontType:
		return "KCTFontPaletteFontType"
	case KCTFontPushButtonFontType:
		return "KCTFontPushButtonFontType"
	case KCTFontSmallEmphasizedSystemFontType:
		return "KCTFontSmallEmphasizedSystemFontType"
	case KCTFontSmallSystemFontType:
		return "KCTFontSmallSystemFontType"
	case KCTFontSmallToolbarFontType:
		return "KCTFontSmallToolbarFontType"
	case KCTFontSystemDetailFontType:
		return "KCTFontSystemDetailFontType"
	case KCTFontSystemFontType:
		return "KCTFontSystemFontType"
	case KCTFontToolTipFontType:
		return "KCTFontToolTipFontType"
	case KCTFontToolbarFontType:
		return "KCTFontToolbarFontType"
	case KCTFontUIFontUser:
		return "KCTFontUIFontUser"
	case KCTFontUIFontUserFixedPitch:
		return "KCTFontUIFontUserFixedPitch"
	case KCTFontUIFontUtilityWindowTitle:
		return "KCTFontUIFontUtilityWindowTitle"
	case KCTFontUIFontViews:
		return "KCTFontUIFontViews"
	case KCTFontUIFontWindowTitle:
		return "KCTFontUIFontWindowTitle"
	default:
		return fmt.Sprintf("CTFontUIFontType(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFramePathFillRule
type CTFramePathFillRule uint32

const (
	// KCTFramePathFillEvenOdd: Paints the area using the even-odd fill rule.
	KCTFramePathFillEvenOdd CTFramePathFillRule = 0
	// KCTFramePathFillWindingNumber: Paints the area using the nonzero winding number rule.
	KCTFramePathFillWindingNumber CTFramePathFillRule = 1
)

func (e CTFramePathFillRule) String() string {
	switch e {
	case KCTFramePathFillEvenOdd:
		return "KCTFramePathFillEvenOdd"
	case KCTFramePathFillWindingNumber:
		return "KCTFramePathFillWindingNumber"
	default:
		return fmt.Sprintf("CTFramePathFillRule(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTFrameProgression
type CTFrameProgression uint32

const (
	// KCTFrameProgressionLeftToRight: Lines stack left to right for vertical text.
	KCTFrameProgressionLeftToRight CTFrameProgression = 2
	// KCTFrameProgressionRightToLeft: Lines stack right to left for vertical text.
	KCTFrameProgressionRightToLeft CTFrameProgression = 1
	// KCTFrameProgressionTopToBottom: Lines stack top to bottom for horizontal text.
	KCTFrameProgressionTopToBottom CTFrameProgression = 0
)

func (e CTFrameProgression) String() string {
	switch e {
	case KCTFrameProgressionLeftToRight:
		return "KCTFrameProgressionLeftToRight"
	case KCTFrameProgressionRightToLeft:
		return "KCTFrameProgressionRightToLeft"
	case KCTFrameProgressionTopToBottom:
		return "KCTFrameProgressionTopToBottom"
	default:
		return fmt.Sprintf("CTFrameProgression(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTLineBoundsOptions
type CTLineBoundsOptions uint

const (
	// KCTLineBoundsExcludeTypographicLeading: An option to exclude typographic leading.
	KCTLineBoundsExcludeTypographicLeading CTLineBoundsOptions = 1
	// KCTLineBoundsExcludeTypographicShifts: An option to ignore cross-stream shifts due to positioning, such as kerning or baseline alignment.
	KCTLineBoundsExcludeTypographicShifts CTLineBoundsOptions = 2
	// KCTLineBoundsIncludeLanguageExtents: An option to include additional space based on common glyph sequences for various languages.
	KCTLineBoundsIncludeLanguageExtents CTLineBoundsOptions = 32
	// KCTLineBoundsUseGlyphPathBounds: An option to use glyph path bounds rather than the default typographic bounds.
	KCTLineBoundsUseGlyphPathBounds CTLineBoundsOptions = 8
	// KCTLineBoundsUseHangingPunctuation: An option to enable hanging punctuation.
	KCTLineBoundsUseHangingPunctuation CTLineBoundsOptions = 4
	// KCTLineBoundsUseOpticalBounds: An option to use optical bounds.
	KCTLineBoundsUseOpticalBounds CTLineBoundsOptions = 16
)

func (e CTLineBoundsOptions) String() string {
	switch e {
	case KCTLineBoundsExcludeTypographicLeading:
		return "KCTLineBoundsExcludeTypographicLeading"
	case KCTLineBoundsExcludeTypographicShifts:
		return "KCTLineBoundsExcludeTypographicShifts"
	case KCTLineBoundsIncludeLanguageExtents:
		return "KCTLineBoundsIncludeLanguageExtents"
	case KCTLineBoundsUseGlyphPathBounds:
		return "KCTLineBoundsUseGlyphPathBounds"
	case KCTLineBoundsUseHangingPunctuation:
		return "KCTLineBoundsUseHangingPunctuation"
	case KCTLineBoundsUseOpticalBounds:
		return "KCTLineBoundsUseOpticalBounds"
	default:
		return fmt.Sprintf("CTLineBoundsOptions(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTLineBreakMode
type CTLineBreakMode uint8

const ()

// See: https://developer.apple.com/documentation/CoreText/CTLineTruncationType
type CTLineTruncationType uint32

const ()

// See: https://developer.apple.com/documentation/CoreText/CTParagraphStyleSpecifier
type CTParagraphStyleSpecifier uint32

const (
	// KCTParagraphStyleSpecifierAlignment: The text alignment.
	KCTParagraphStyleSpecifierAlignment CTParagraphStyleSpecifier = 0
	// KCTParagraphStyleSpecifierBaseWritingDirection: The base writing direction of the lines.
	KCTParagraphStyleSpecifierBaseWritingDirection CTParagraphStyleSpecifier = 13
	// KCTParagraphStyleSpecifierCount: The number of style specifiers.
	KCTParagraphStyleSpecifierCount CTParagraphStyleSpecifier = 18
	// KCTParagraphStyleSpecifierDefaultTabInterval: The document-wide default tab interval.
	KCTParagraphStyleSpecifierDefaultTabInterval CTParagraphStyleSpecifier = 5
	// KCTParagraphStyleSpecifierFirstLineHeadIndent: The distance, in points, from the leading margin of a frame to the beginning of the paragraph’s first line.
	KCTParagraphStyleSpecifierFirstLineHeadIndent CTParagraphStyleSpecifier = 1
	// KCTParagraphStyleSpecifierHeadIndent: The distance, in points, from the leading margin of a text container to the beginning of lines other than the first.
	KCTParagraphStyleSpecifierHeadIndent CTParagraphStyleSpecifier = 2
	// KCTParagraphStyleSpecifierLineBoundsOptions: Options that control the alignment of the line edges with the leading and trailing margins.
	KCTParagraphStyleSpecifierLineBoundsOptions CTParagraphStyleSpecifier = 17
	// KCTParagraphStyleSpecifierLineBreakMode: The mode that should be used to break lines when laying out the paragraph’s text.
	KCTParagraphStyleSpecifierLineBreakMode CTParagraphStyleSpecifier = 6
	// KCTParagraphStyleSpecifierLineHeightMultiple: The line height multiple.
	KCTParagraphStyleSpecifierLineHeightMultiple CTParagraphStyleSpecifier = 7
	// KCTParagraphStyleSpecifierLineSpacing: The space in points added between lines within the paragraph (commonly known as leading).
	KCTParagraphStyleSpecifierLineSpacing CTParagraphStyleSpecifier = 10
	// KCTParagraphStyleSpecifierLineSpacingAdjustment: The space in points added between lines within the paragraph (commonly known as leading).
	KCTParagraphStyleSpecifierLineSpacingAdjustment CTParagraphStyleSpecifier = 16
	// KCTParagraphStyleSpecifierMaximumLineHeight: The maximum height that any line in the frame will occupy, regardless of the font size or size of any attached graphic.
	KCTParagraphStyleSpecifierMaximumLineHeight CTParagraphStyleSpecifier = 8
	// KCTParagraphStyleSpecifierMaximumLineSpacing: The maximum space in points between lines within the paragraph (commonly known as leading).
	KCTParagraphStyleSpecifierMaximumLineSpacing CTParagraphStyleSpecifier = 14
	// KCTParagraphStyleSpecifierMinimumLineHeight: The minimum height that any line in the frame will occupy, regardless of the font size or size of any attached graphic.
	KCTParagraphStyleSpecifierMinimumLineHeight CTParagraphStyleSpecifier = 9
	// KCTParagraphStyleSpecifierMinimumLineSpacing: The minimum space in points between lines within the paragraph (commonly known as leading).
	KCTParagraphStyleSpecifierMinimumLineSpacing CTParagraphStyleSpecifier = 15
	// KCTParagraphStyleSpecifierParagraphSpacing: The space added at the end of the paragraph to separate it from the following paragraph.
	KCTParagraphStyleSpecifierParagraphSpacing CTParagraphStyleSpecifier = 11
	// KCTParagraphStyleSpecifierParagraphSpacingBefore: The distance between the paragraph’s top and the beginning of its text content.
	KCTParagraphStyleSpecifierParagraphSpacingBefore CTParagraphStyleSpecifier = 12
	// KCTParagraphStyleSpecifierTabStops: The text tab objects, sorted by location, that define the tab stops for the paragraph style.
	KCTParagraphStyleSpecifierTabStops CTParagraphStyleSpecifier = 4
	// KCTParagraphStyleSpecifierTailIndent: The distance, in points, from the margin of a frame to the end of lines.
	KCTParagraphStyleSpecifierTailIndent CTParagraphStyleSpecifier = 3
)

func (e CTParagraphStyleSpecifier) String() string {
	switch e {
	case KCTParagraphStyleSpecifierAlignment:
		return "KCTParagraphStyleSpecifierAlignment"
	case KCTParagraphStyleSpecifierBaseWritingDirection:
		return "KCTParagraphStyleSpecifierBaseWritingDirection"
	case KCTParagraphStyleSpecifierCount:
		return "KCTParagraphStyleSpecifierCount"
	case KCTParagraphStyleSpecifierDefaultTabInterval:
		return "KCTParagraphStyleSpecifierDefaultTabInterval"
	case KCTParagraphStyleSpecifierFirstLineHeadIndent:
		return "KCTParagraphStyleSpecifierFirstLineHeadIndent"
	case KCTParagraphStyleSpecifierHeadIndent:
		return "KCTParagraphStyleSpecifierHeadIndent"
	case KCTParagraphStyleSpecifierLineBoundsOptions:
		return "KCTParagraphStyleSpecifierLineBoundsOptions"
	case KCTParagraphStyleSpecifierLineBreakMode:
		return "KCTParagraphStyleSpecifierLineBreakMode"
	case KCTParagraphStyleSpecifierLineHeightMultiple:
		return "KCTParagraphStyleSpecifierLineHeightMultiple"
	case KCTParagraphStyleSpecifierLineSpacing:
		return "KCTParagraphStyleSpecifierLineSpacing"
	case KCTParagraphStyleSpecifierLineSpacingAdjustment:
		return "KCTParagraphStyleSpecifierLineSpacingAdjustment"
	case KCTParagraphStyleSpecifierMaximumLineHeight:
		return "KCTParagraphStyleSpecifierMaximumLineHeight"
	case KCTParagraphStyleSpecifierMaximumLineSpacing:
		return "KCTParagraphStyleSpecifierMaximumLineSpacing"
	case KCTParagraphStyleSpecifierMinimumLineHeight:
		return "KCTParagraphStyleSpecifierMinimumLineHeight"
	case KCTParagraphStyleSpecifierMinimumLineSpacing:
		return "KCTParagraphStyleSpecifierMinimumLineSpacing"
	case KCTParagraphStyleSpecifierParagraphSpacing:
		return "KCTParagraphStyleSpecifierParagraphSpacing"
	case KCTParagraphStyleSpecifierParagraphSpacingBefore:
		return "KCTParagraphStyleSpecifierParagraphSpacingBefore"
	case KCTParagraphStyleSpecifierTabStops:
		return "KCTParagraphStyleSpecifierTabStops"
	case KCTParagraphStyleSpecifierTailIndent:
		return "KCTParagraphStyleSpecifierTailIndent"
	default:
		return fmt.Sprintf("CTParagraphStyleSpecifier(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTRubyAlignment
type CTRubyAlignment uint8

const (
	// KCTRubyAlignmentAuto: Core Text automatically determines the alignment.
	KCTRubyAlignmentAuto CTRubyAlignment = 0
	// KCTRubyAlignmentCenter: Centers the ruby text within the width of the base text.
	KCTRubyAlignmentCenter CTRubyAlignment = 2
	// KCTRubyAlignmentDistributeLetter: Distributes the ruby text evenly over the width of the base text, aligning the first and last characters of the ruby text with the first and last characters of the base text.
	KCTRubyAlignmentDistributeLetter CTRubyAlignment = 4
	// KCTRubyAlignmentDistributeSpace: Distributes the ruby text evenly over the width of the base text, adding space before the first and after the last character.
	KCTRubyAlignmentDistributeSpace CTRubyAlignment = 5
	// KCTRubyAlignmentEnd: Aligns the ruby text with the ending edge of the base text.
	KCTRubyAlignmentEnd CTRubyAlignment = 3
	// KCTRubyAlignmentInvalid: The alignment is invalid.
	KCTRubyAlignmentInvalid CTRubyAlignment = 255
	// KCTRubyAlignmentLineEdge: Aligns the ruby text to an adjacent line edge.
	KCTRubyAlignmentLineEdge CTRubyAlignment = 6
	// KCTRubyAlignmentStart: Aligns the ruby text with the starting edge of the base text.
	KCTRubyAlignmentStart CTRubyAlignment = 1
)

func (e CTRubyAlignment) String() string {
	switch e {
	case KCTRubyAlignmentAuto:
		return "KCTRubyAlignmentAuto"
	case KCTRubyAlignmentCenter:
		return "KCTRubyAlignmentCenter"
	case KCTRubyAlignmentDistributeLetter:
		return "KCTRubyAlignmentDistributeLetter"
	case KCTRubyAlignmentDistributeSpace:
		return "KCTRubyAlignmentDistributeSpace"
	case KCTRubyAlignmentEnd:
		return "KCTRubyAlignmentEnd"
	case KCTRubyAlignmentInvalid:
		return "KCTRubyAlignmentInvalid"
	case KCTRubyAlignmentLineEdge:
		return "KCTRubyAlignmentLineEdge"
	case KCTRubyAlignmentStart:
		return "KCTRubyAlignmentStart"
	default:
		return fmt.Sprintf("CTRubyAlignment(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTRubyOverhang
type CTRubyOverhang uint8

const (
	// KCTRubyOverhangAuto: The ruby text can overhang adjacent text on both sides.
	KCTRubyOverhangAuto CTRubyOverhang = 0
	// KCTRubyOverhangEnd: The ruby text can overhang the text that follows it.
	KCTRubyOverhangEnd CTRubyOverhang = 2
	// KCTRubyOverhangInvalid: The overhang specification is invalid.
	KCTRubyOverhangInvalid CTRubyOverhang = 255
	// KCTRubyOverhangNone: The ruby text can’t overhang the preceding or following text.
	KCTRubyOverhangNone CTRubyOverhang = 3
	// KCTRubyOverhangStart: The ruby text can overhang the text that precedes it.
	KCTRubyOverhangStart CTRubyOverhang = 1
)

func (e CTRubyOverhang) String() string {
	switch e {
	case KCTRubyOverhangAuto:
		return "KCTRubyOverhangAuto"
	case KCTRubyOverhangEnd:
		return "KCTRubyOverhangEnd"
	case KCTRubyOverhangInvalid:
		return "KCTRubyOverhangInvalid"
	case KCTRubyOverhangNone:
		return "KCTRubyOverhangNone"
	case KCTRubyOverhangStart:
		return "KCTRubyOverhangStart"
	default:
		return fmt.Sprintf("CTRubyOverhang(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTRubyPosition
type CTRubyPosition uint8

const (
	// KCTRubyPositionAfter: The ruby text is positioned after the base text, appearing below horizontal text and to the left of vertical text.
	KCTRubyPositionAfter CTRubyPosition = 1
	// KCTRubyPositionBefore: The ruby text is positioned before the base text, appearing above horizontal text and to the right of vertical text.
	KCTRubyPositionBefore CTRubyPosition = 0
	// KCTRubyPositionCount: A constant that accounts for all ruby positions during ruby annotation creation.
	KCTRubyPositionCount CTRubyPosition = 4
	// KCTRubyPositionInline: The ruby text follows the base text with no special styling.
	KCTRubyPositionInline CTRubyPosition = 3
	// KCTRubyPositionInterCharacter: The ruby text is positioned to the right of the base text, regardless of whether it’s horizontal or vertical.
	KCTRubyPositionInterCharacter CTRubyPosition = 2
)

func (e CTRubyPosition) String() string {
	switch e {
	case KCTRubyPositionAfter:
		return "KCTRubyPositionAfter"
	case KCTRubyPositionBefore:
		return "KCTRubyPositionBefore"
	case KCTRubyPositionCount:
		return "KCTRubyPositionCount"
	case KCTRubyPositionInline:
		return "KCTRubyPositionInline"
	case KCTRubyPositionInterCharacter:
		return "KCTRubyPositionInterCharacter"
	default:
		return fmt.Sprintf("CTRubyPosition(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTRunStatus
type CTRunStatus uint32

const (
	// KCTRunStatusHasNonIdentityMatrix: The run requires a specific text matrix to be set in the current Core Graphics context for proper drawing.
	KCTRunStatusHasNonIdentityMatrix CTRunStatus = 4
	// KCTRunStatusNoStatus: The run has no special attributes.
	KCTRunStatusNoStatus CTRunStatus = 0
	// KCTRunStatusNonMonotonic: The run isn’t in strictly increasing or decreasing order.
	KCTRunStatusNonMonotonic CTRunStatus = 2
	// KCTRunStatusRightToLeft: The run proceeds from right to left.
	KCTRunStatusRightToLeft CTRunStatus = 1
)

func (e CTRunStatus) String() string {
	switch e {
	case KCTRunStatusHasNonIdentityMatrix:
		return "KCTRunStatusHasNonIdentityMatrix"
	case KCTRunStatusNoStatus:
		return "KCTRunStatusNoStatus"
	case KCTRunStatusNonMonotonic:
		return "KCTRunStatusNonMonotonic"
	case KCTRunStatusRightToLeft:
		return "KCTRunStatusRightToLeft"
	default:
		return fmt.Sprintf("CTRunStatus(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTTextAlignment
type CTTextAlignment uint8

const (
	KCTCenterTextAlignment    CTTextAlignment = 2
	KCTJustifiedTextAlignment CTTextAlignment = 3
	KCTLeftTextAlignment      CTTextAlignment = 0
	KCTNaturalTextAlignment   CTTextAlignment = 4
	KCTRightTextAlignment     CTTextAlignment = 1
	// KCTTextAlignmentCenter: Text is visually center-aligned.
	KCTTextAlignmentCenter CTTextAlignment = 2
	// KCTTextAlignmentJustified: Text is fully justified.
	KCTTextAlignmentJustified CTTextAlignment = 3
	// KCTTextAlignmentLeft: Text is visually left-aligned.
	KCTTextAlignmentLeft CTTextAlignment = 0
	// KCTTextAlignmentNatural: Text uses the natural alignment of the text’s script.
	KCTTextAlignmentNatural CTTextAlignment = 4
	// KCTTextAlignmentRight: Text is visually right-aligned.
	KCTTextAlignmentRight CTTextAlignment = 1
)

func (e CTTextAlignment) String() string {
	switch e {
	case KCTCenterTextAlignment:
		return "KCTCenterTextAlignment"
	case KCTJustifiedTextAlignment:
		return "KCTJustifiedTextAlignment"
	case KCTLeftTextAlignment:
		return "KCTLeftTextAlignment"
	case KCTNaturalTextAlignment:
		return "KCTNaturalTextAlignment"
	case KCTRightTextAlignment:
		return "KCTRightTextAlignment"
	default:
		return fmt.Sprintf("CTTextAlignment(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTUnderlineStyle
type CTUnderlineStyle int32

const (
	// KCTUnderlineStyleDouble: A specifier that indicates to draw an underline consisting of a double line.
	KCTUnderlineStyleDouble CTUnderlineStyle = 0x9
	// KCTUnderlineStyleNone: A specifier that indicates not to draw an underline.
	KCTUnderlineStyleNone CTUnderlineStyle = 0
	// KCTUnderlineStyleSingle: A specifier that indicates to draw an underline consisting of a single line.
	KCTUnderlineStyleSingle CTUnderlineStyle = 0x1
	// KCTUnderlineStyleThick: A specifier that indicates to draw an underline consisting of a thick line.
	KCTUnderlineStyleThick CTUnderlineStyle = 0x2
)

func (e CTUnderlineStyle) String() string {
	switch e {
	case KCTUnderlineStyleDouble:
		return "KCTUnderlineStyleDouble"
	case KCTUnderlineStyleNone:
		return "KCTUnderlineStyleNone"
	case KCTUnderlineStyleSingle:
		return "KCTUnderlineStyleSingle"
	case KCTUnderlineStyleThick:
		return "KCTUnderlineStyleThick"
	default:
		return fmt.Sprintf("CTUnderlineStyle(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTUnderlineStyleModifiers
type CTUnderlineStyleModifiers int32

const (
	// KCTUnderlinePatternDash: A modifier that indicates to draw an underline using a pattern of dashes.
	KCTUnderlinePatternDash CTUnderlineStyleModifiers = 0x200
	// KCTUnderlinePatternDashDot: A modifier that indicates to draw an underline using a pattern of alternating dashes and dots.
	KCTUnderlinePatternDashDot CTUnderlineStyleModifiers = 0x300
	// KCTUnderlinePatternDashDotDot: A modifier that indicates to draw an underline using a pattern of a dash followed by two dots.
	KCTUnderlinePatternDashDotDot CTUnderlineStyleModifiers = 0x400
	// KCTUnderlinePatternDot: A modifier that indicates to draw an underline using a pattern of dots.
	KCTUnderlinePatternDot CTUnderlineStyleModifiers = 0x100
	// KCTUnderlinePatternSolid: A modifier that indicates to draw a solid underline.
	KCTUnderlinePatternSolid CTUnderlineStyleModifiers = 0
)

func (e CTUnderlineStyleModifiers) String() string {
	switch e {
	case KCTUnderlinePatternDash:
		return "KCTUnderlinePatternDash"
	case KCTUnderlinePatternDashDot:
		return "KCTUnderlinePatternDashDot"
	case KCTUnderlinePatternDashDotDot:
		return "KCTUnderlinePatternDashDotDot"
	case KCTUnderlinePatternDot:
		return "KCTUnderlinePatternDot"
	case KCTUnderlinePatternSolid:
		return "KCTUnderlinePatternSolid"
	default:
		return fmt.Sprintf("CTUnderlineStyleModifiers(%d)", e)
	}
}

// See: https://developer.apple.com/documentation/CoreText/CTWritingDirection
type CTWritingDirection int8

const ()

type CmapFontTableTagConstants uint32

const (
	CmapFontTableTag CmapFontTableTagConstants = 0x636d6170
)

func (e CmapFontTableTagConstants) String() string {
	switch e {
	case CmapFontTableTag:
		return "CmapFontTableTag"
	default:
		return fmt.Sprintf("CmapFontTableTagConstants(%d)", e)
	}
}

type DescriptorFontTableTagConstants uint32

const (
	DescriptorFontTableTag DescriptorFontTableTagConstants = 0x66647363
)

func (e DescriptorFontTableTagConstants) String() string {
	switch e {
	case DescriptorFontTableTag:
		return "DescriptorFontTableTag"
	default:
		return fmt.Sprintf("DescriptorFontTableTagConstants(%d)", e)
	}
}

type FeatureFontTableTagConstants uint32

const (
	FeatureFontTableTag FeatureFontTableTagConstants = 0x66656174
)

func (e FeatureFontTableTagConstants) String() string {
	switch e {
	case FeatureFontTableTag:
		return "FeatureFontTableTag"
	default:
		return fmt.Sprintf("FeatureFontTableTagConstants(%d)", e)
	}
}

type KANKRCurrentVersionConstants uint32

const (
	KANKRCurrentVersion KANKRCurrentVersionConstants = 0
)

func (e KANKRCurrentVersionConstants) String() string {
	switch e {
	case KANKRCurrentVersion:
		return "KANKRCurrentVersion"
	default:
		return fmt.Sprintf("KANKRCurrentVersionConstants(%d)", e)
	}
}

type KAllTypeFeatures uint32

const (
	KAllTypeFeaturesOffSelector KAllTypeFeatures = 1
	KAllTypeFeaturesOnSelector  KAllTypeFeatures = 0
)

func (e KAllTypeFeatures) String() string {
	switch e {
	case KAllTypeFeaturesOffSelector:
		return "KAllTypeFeaturesOffSelector"
	case KAllTypeFeaturesOnSelector:
		return "KAllTypeFeaturesOnSelector"
	default:
		return fmt.Sprintf("KAllTypeFeatures(%d)", e)
	}
}

type KAllTypographicFeaturesTypeConstants int32

const (
	KAllTypographicFeaturesType    KAllTypographicFeaturesTypeConstants = 0
	KAlternateKanaType             KAllTypographicFeaturesTypeConstants = 34
	KAnnotationType                KAllTypographicFeaturesTypeConstants = 24
	KCJKRomanSpacingType           KAllTypographicFeaturesTypeConstants = 103
	KCJKSymbolAlternativesType     KAllTypographicFeaturesTypeConstants = 29
	KCJKVerticalRomanPlacementType KAllTypographicFeaturesTypeConstants = 31
	KCaseSensitiveLayoutType       KAllTypographicFeaturesTypeConstants = 33
	KCharacterAlternativesType     KAllTypographicFeaturesTypeConstants = 17
	KCharacterShapeType            KAllTypographicFeaturesTypeConstants = 20
	KContextualAlternatesType      KAllTypographicFeaturesTypeConstants = 36
	KCursiveConnectionType         KAllTypographicFeaturesTypeConstants = 2
	KDesignComplexityType          KAllTypographicFeaturesTypeConstants = 18
	KDiacriticsType                KAllTypographicFeaturesTypeConstants = 9
	KFractionsType                 KAllTypographicFeaturesTypeConstants = 11
	KIdeographicAlternativesType   KAllTypographicFeaturesTypeConstants = 30
	KIdeographicSpacingType        KAllTypographicFeaturesTypeConstants = 26
	KItalicCJKRomanType            KAllTypographicFeaturesTypeConstants = 32
	KKanaSpacingType               KAllTypographicFeaturesTypeConstants = 25
	KLanguageTagType               KAllTypographicFeaturesTypeConstants = 39
	KLastFeatureType               KAllTypographicFeaturesTypeConstants = -1
	KLetterCaseType                KAllTypographicFeaturesTypeConstants = 3
	KLigaturesType                 KAllTypographicFeaturesTypeConstants = 1
	KLinguisticRearrangementType   KAllTypographicFeaturesTypeConstants = 5
	KLowerCaseType                 KAllTypographicFeaturesTypeConstants = 37
	KMathematicalExtrasType        KAllTypographicFeaturesTypeConstants = 15
	KNumberCaseType                KAllTypographicFeaturesTypeConstants = 21
	KNumberSpacingType             KAllTypographicFeaturesTypeConstants = 6
	KOrnamentSetsType              KAllTypographicFeaturesTypeConstants = 16
	KOverlappingCharactersType     KAllTypographicFeaturesTypeConstants = 13
	KRubyKanaType                  KAllTypographicFeaturesTypeConstants = 28
	KSmartSwashType                KAllTypographicFeaturesTypeConstants = 8
	KStyleOptionsType              KAllTypographicFeaturesTypeConstants = 19
	KStylisticAlternativesType     KAllTypographicFeaturesTypeConstants = 35
	KTextSpacingType               KAllTypographicFeaturesTypeConstants = 22
	KTransliterationType           KAllTypographicFeaturesTypeConstants = 23
	KTypographicExtrasType         KAllTypographicFeaturesTypeConstants = 14
	KUnicodeDecompositionType      KAllTypographicFeaturesTypeConstants = 27
	KUpperCaseType                 KAllTypographicFeaturesTypeConstants = 38
	KVerticalPositionType          KAllTypographicFeaturesTypeConstants = 10
	KVerticalSubstitutionType      KAllTypographicFeaturesTypeConstants = 4
)

func (e KAllTypographicFeaturesTypeConstants) String() string {
	switch e {
	case KAllTypographicFeaturesType:
		return "KAllTypographicFeaturesType"
	case KAlternateKanaType:
		return "KAlternateKanaType"
	case KAnnotationType:
		return "KAnnotationType"
	case KCJKRomanSpacingType:
		return "KCJKRomanSpacingType"
	case KCJKSymbolAlternativesType:
		return "KCJKSymbolAlternativesType"
	case KCJKVerticalRomanPlacementType:
		return "KCJKVerticalRomanPlacementType"
	case KCaseSensitiveLayoutType:
		return "KCaseSensitiveLayoutType"
	case KCharacterAlternativesType:
		return "KCharacterAlternativesType"
	case KCharacterShapeType:
		return "KCharacterShapeType"
	case KContextualAlternatesType:
		return "KContextualAlternatesType"
	case KCursiveConnectionType:
		return "KCursiveConnectionType"
	case KDesignComplexityType:
		return "KDesignComplexityType"
	case KDiacriticsType:
		return "KDiacriticsType"
	case KFractionsType:
		return "KFractionsType"
	case KIdeographicAlternativesType:
		return "KIdeographicAlternativesType"
	case KIdeographicSpacingType:
		return "KIdeographicSpacingType"
	case KItalicCJKRomanType:
		return "KItalicCJKRomanType"
	case KKanaSpacingType:
		return "KKanaSpacingType"
	case KLanguageTagType:
		return "KLanguageTagType"
	case KLastFeatureType:
		return "KLastFeatureType"
	case KLetterCaseType:
		return "KLetterCaseType"
	case KLigaturesType:
		return "KLigaturesType"
	case KLinguisticRearrangementType:
		return "KLinguisticRearrangementType"
	case KLowerCaseType:
		return "KLowerCaseType"
	case KMathematicalExtrasType:
		return "KMathematicalExtrasType"
	case KNumberCaseType:
		return "KNumberCaseType"
	case KNumberSpacingType:
		return "KNumberSpacingType"
	case KOrnamentSetsType:
		return "KOrnamentSetsType"
	case KOverlappingCharactersType:
		return "KOverlappingCharactersType"
	case KRubyKanaType:
		return "KRubyKanaType"
	case KSmartSwashType:
		return "KSmartSwashType"
	case KStyleOptionsType:
		return "KStyleOptionsType"
	case KStylisticAlternativesType:
		return "KStylisticAlternativesType"
	case KTextSpacingType:
		return "KTextSpacingType"
	case KTransliterationType:
		return "KTransliterationType"
	case KTypographicExtrasType:
		return "KTypographicExtrasType"
	case KUnicodeDecompositionType:
		return "KUnicodeDecompositionType"
	case KUpperCaseType:
		return "KUpperCaseType"
	case KVerticalPositionType:
		return "KVerticalPositionType"
	case KVerticalSubstitutionType:
		return "KVerticalSubstitutionType"
	default:
		return fmt.Sprintf("KAllTypographicFeaturesTypeConstants(%d)", e)
	}
}

type KAlternate uint32

const (
	KAlternateHorizKanaOffSelector KAlternate = 1
	KAlternateHorizKanaOnSelector  KAlternate = 0
	KAlternateVertKanaOffSelector  KAlternate = 3
	KAlternateVertKanaOnSelector   KAlternate = 2
)

func (e KAlternate) String() string {
	switch e {
	case KAlternateHorizKanaOffSelector:
		return "KAlternateHorizKanaOffSelector"
	case KAlternateHorizKanaOnSelector:
		return "KAlternateHorizKanaOnSelector"
	case KAlternateVertKanaOffSelector:
		return "KAlternateVertKanaOffSelector"
	case KAlternateVertKanaOnSelector:
		return "KAlternateVertKanaOnSelector"
	default:
		return fmt.Sprintf("KAlternate(%d)", e)
	}
}

type KBSLNRomanBaselineConstants uint32

const (
	KBSLNHangingBaseline           KBSLNRomanBaselineConstants = 3
	KBSLNIdeographicCenterBaseline KBSLNRomanBaselineConstants = 1
	KBSLNIdeographicHighBaseline   KBSLNRomanBaselineConstants = 5
	KBSLNIdeographicLowBaseline    KBSLNRomanBaselineConstants = 2
	KBSLNLastBaseline              KBSLNRomanBaselineConstants = 31
	KBSLNMathBaseline              KBSLNRomanBaselineConstants = 4
	KBSLNNoBaseline                KBSLNRomanBaselineConstants = 255
	KBSLNNoBaselineOverride        KBSLNRomanBaselineConstants = 255
	KBSLNNumBaselineClasses        KBSLNRomanBaselineConstants = 32
	KBSLNRomanBaseline             KBSLNRomanBaselineConstants = 0
)

func (e KBSLNRomanBaselineConstants) String() string {
	switch e {
	case KBSLNHangingBaseline:
		return "KBSLNHangingBaseline"
	case KBSLNIdeographicCenterBaseline:
		return "KBSLNIdeographicCenterBaseline"
	case KBSLNIdeographicHighBaseline:
		return "KBSLNIdeographicHighBaseline"
	case KBSLNIdeographicLowBaseline:
		return "KBSLNIdeographicLowBaseline"
	case KBSLNLastBaseline:
		return "KBSLNLastBaseline"
	case KBSLNMathBaseline:
		return "KBSLNMathBaseline"
	case KBSLNNoBaseline:
		return "KBSLNNoBaseline"
	case KBSLNNumBaselineClasses:
		return "KBSLNNumBaselineClasses"
	case KBSLNRomanBaseline:
		return "KBSLNRomanBaseline"
	default:
		return fmt.Sprintf("KBSLNRomanBaselineConstants(%d)", e)
	}
}

type KBSLNTagConstants uint32

const (
	KBSLNControlPointFormatNoMap   KBSLNTagConstants = 2
	KBSLNControlPointFormatWithMap KBSLNTagConstants = 3
	KBSLNCurrentVersion            KBSLNTagConstants = 0x10000
	KBSLNDistanceFormatNoMap       KBSLNTagConstants = 0
	KBSLNDistanceFormatWithMap     KBSLNTagConstants = 1
	KBSLNTag                       KBSLNTagConstants = 0x62736c6e
)

func (e KBSLNTagConstants) String() string {
	switch e {
	case KBSLNControlPointFormatNoMap:
		return "KBSLNControlPointFormatNoMap"
	case KBSLNControlPointFormatWithMap:
		return "KBSLNControlPointFormatWithMap"
	case KBSLNCurrentVersion:
		return "KBSLNCurrentVersion"
	case KBSLNDistanceFormatNoMap:
		return "KBSLNDistanceFormatNoMap"
	case KBSLNDistanceFormatWithMap:
		return "KBSLNDistanceFormatWithMap"
	case KBSLNTag:
		return "KBSLNTag"
	default:
		return fmt.Sprintf("KBSLNTagConstants(%d)", e)
	}
}

type KCJKVerticalRoman uint32

const (
	KCJKVerticalRomanCenteredSelector  KCJKVerticalRoman = 0
	KCJKVerticalRomanHBaselineSelector KCJKVerticalRoman = 1
)

func (e KCJKVerticalRoman) String() string {
	switch e {
	case KCJKVerticalRomanCenteredSelector:
		return "KCJKVerticalRomanCenteredSelector"
	case KCJKVerticalRomanHBaselineSelector:
		return "KCJKVerticalRomanHBaselineSelector"
	default:
		return fmt.Sprintf("KCJKVerticalRoman(%d)", e)
	}
}

type KCTFontClassMaskShiftConstants uint32

const (
	// KCTFontClassMaskShift: Value used to shift the font class to the uppermost four bits of the symbolic traits.
	KCTFontClassMaskShift KCTFontClassMaskShiftConstants = 28
)

func (e KCTFontClassMaskShiftConstants) String() string {
	switch e {
	case KCTFontClassMaskShift:
		return "KCTFontClassMaskShift"
	default:
		return fmt.Sprintf("KCTFontClassMaskShiftConstants(%d)", e)
	}
}

type KCTFontPriority uint32

const (
	// KCTFontPriorityComputer: Priority of computer local fonts.
	KCTFontPriorityComputer KCTFontPriority = 30000
	// KCTFontPriorityDynamic: Priority of fonts registered dynamically, not located in a standard location.
	KCTFontPriorityDynamic KCTFontPriority = 50000
	// KCTFontPriorityNetwork: Priority of network fonts.
	KCTFontPriorityNetwork KCTFontPriority = 20000
	// KCTFontPriorityProcess: Priority of fonts registered for the process.
	KCTFontPriorityProcess KCTFontPriority = 60000
	// KCTFontPrioritySystem: Priority of system fonts.
	KCTFontPrioritySystem KCTFontPriority = 10000
	// KCTFontPriorityUser: Priority of local fonts.
	KCTFontPriorityUser KCTFontPriority = 40000
)

func (e KCTFontPriority) String() string {
	switch e {
	case KCTFontPriorityComputer:
		return "KCTFontPriorityComputer"
	case KCTFontPriorityDynamic:
		return "KCTFontPriorityDynamic"
	case KCTFontPriorityNetwork:
		return "KCTFontPriorityNetwork"
	case KCTFontPriorityProcess:
		return "KCTFontPriorityProcess"
	case KCTFontPrioritySystem:
		return "KCTFontPrioritySystem"
	case KCTFontPriorityUser:
		return "KCTFontPriorityUser"
	default:
		return fmt.Sprintf("KCTFontPriority(%d)", e)
	}
}

type KCTFontTable uint32

const (
	// KCTFontTableAcnt: # Discussion
	KCTFontTableAcnt KCTFontTable = 'a'<<24 | 'c'<<16 | 'n'<<8 | 't' // 'acnt'
	KCTFontTableAnkr KCTFontTable = 'a'<<24 | 'n'<<16 | 'k'<<8 | 'r' // 'ankr'
	// KCTFontTableAvar: # Discussion
	KCTFontTableAvar KCTFontTable = 'a'<<24 | 'v'<<16 | 'a'<<8 | 'r' // 'avar'
	// KCTFontTableBASE: # Discussion
	KCTFontTableBASE KCTFontTable = 'B'<<24 | 'A'<<16 | 'S'<<8 | 'E' // 'BASE'
	// KCTFontTableBdat: # Discussion
	KCTFontTableBdat KCTFontTable = 'b'<<24 | 'd'<<16 | 'a'<<8 | 't' // 'bdat'
	// KCTFontTableBhed: # Discussion
	KCTFontTableBhed KCTFontTable = 'b'<<24 | 'h'<<16 | 'e'<<8 | 'd' // 'bhed'
	// KCTFontTableBloc: # Discussion
	KCTFontTableBloc KCTFontTable = 'b'<<24 | 'l'<<16 | 'o'<<8 | 'c' // 'bloc'
	// KCTFontTableBsln: # Discussion
	KCTFontTableBsln KCTFontTable = 'b'<<24 | 's'<<16 | 'l'<<8 | 'n' // 'bsln'
	KCTFontTableCBDT KCTFontTable = 'C'<<24 | 'B'<<16 | 'D'<<8 | 'T' // 'CBDT'
	KCTFontTableCBLC KCTFontTable = 'C'<<24 | 'B'<<16 | 'L'<<8 | 'C' // 'CBLC'
	// KCTFontTableCFF: # Discussion
	KCTFontTableCFF  KCTFontTable = 'C'<<24 | 'F'<<16 | 'F'<<8 | ' ' // 'CFF '
	KCTFontTableCFF2 KCTFontTable = 'C'<<24 | 'F'<<16 | 'F'<<8 | '2' // 'CFF2'
	KCTFontTableCOLR KCTFontTable = 'C'<<24 | 'O'<<16 | 'L'<<8 | 'R' // 'COLR'
	KCTFontTableCPAL KCTFontTable = 'C'<<24 | 'P'<<16 | 'A'<<8 | 'L' // 'CPAL'
	KCTFontTableCidg KCTFontTable = 'c'<<24 | 'i'<<16 | 'd'<<8 | 'g' // 'cidg'
	// KCTFontTableCmap: # Discussion
	KCTFontTableCmap KCTFontTable = 'c'<<24 | 'm'<<16 | 'a'<<8 | 'p' // 'cmap'
	// KCTFontTableCvar: # Discussion
	KCTFontTableCvar KCTFontTable = 'c'<<24 | 'v'<<16 | 'a'<<8 | 'r' // 'cvar'
	// KCTFontTableCvt: # Discussion
	KCTFontTableCvt KCTFontTable = 'c'<<24 | 'v'<<16 | 't'<<8 | ' ' // 'cvt '
	// KCTFontTableDSIG: # Discussion
	KCTFontTableDSIG KCTFontTable = 'D'<<24 | 'S'<<16 | 'I'<<8 | 'G' // 'DSIG'
	// KCTFontTableEBDT: # Discussion
	KCTFontTableEBDT KCTFontTable = 'E'<<24 | 'B'<<16 | 'D'<<8 | 'T' // 'EBDT'
	// KCTFontTableEBLC: # Discussion
	KCTFontTableEBLC KCTFontTable = 'E'<<24 | 'B'<<16 | 'L'<<8 | 'C' // 'EBLC'
	// KCTFontTableEBSC: # Discussion
	KCTFontTableEBSC KCTFontTable = 'E'<<24 | 'B'<<16 | 'S'<<8 | 'C' // 'EBSC'
	// KCTFontTableFdsc: # Discussion
	KCTFontTableFdsc KCTFontTable = 'f'<<24 | 'd'<<16 | 's'<<8 | 'c' // 'fdsc'
	// KCTFontTableFeat: # Discussion
	KCTFontTableFeat KCTFontTable = 'f'<<24 | 'e'<<16 | 'a'<<8 | 't' // 'feat'
	// KCTFontTableFmtx: # Discussion
	KCTFontTableFmtx KCTFontTable = 'f'<<24 | 'm'<<16 | 't'<<8 | 'x' // 'fmtx'
	KCTFontTableFond KCTFontTable = 'f'<<24 | 'o'<<16 | 'n'<<8 | 'd' // 'fond'
	// KCTFontTableFpgm: # Discussion
	KCTFontTableFpgm KCTFontTable = 'f'<<24 | 'p'<<16 | 'g'<<8 | 'm' // 'fpgm'
	// KCTFontTableFvar: # Discussion
	KCTFontTableFvar KCTFontTable = 'f'<<24 | 'v'<<16 | 'a'<<8 | 'r' // 'fvar'
	// KCTFontTableGDEF: # Discussion
	KCTFontTableGDEF KCTFontTable = 'G'<<24 | 'D'<<16 | 'E'<<8 | 'F' // 'GDEF'
	// KCTFontTableGPOS: # Discussion
	KCTFontTableGPOS KCTFontTable = 'G'<<24 | 'P'<<16 | 'O'<<8 | 'S' // 'GPOS'
	// KCTFontTableGSUB: # Discussion
	KCTFontTableGSUB KCTFontTable = 'G'<<24 | 'S'<<16 | 'U'<<8 | 'B' // 'GSUB'
	// KCTFontTableGasp: # Discussion
	KCTFontTableGasp KCTFontTable = 'g'<<24 | 'a'<<16 | 's'<<8 | 'p' // 'gasp'
	// KCTFontTableGlyf: # Discussion
	KCTFontTableGlyf KCTFontTable = 'g'<<24 | 'l'<<16 | 'y'<<8 | 'f' // 'glyf'
	// KCTFontTableGvar: # Discussion
	KCTFontTableGvar KCTFontTable = 'g'<<24 | 'v'<<16 | 'a'<<8 | 'r' // 'gvar'
	KCTFontTableHVAR KCTFontTable = 'H'<<24 | 'V'<<16 | 'A'<<8 | 'R' // 'HVAR'
	// KCTFontTableHdmx: # Discussion
	KCTFontTableHdmx KCTFontTable = 'h'<<24 | 'd'<<16 | 'm'<<8 | 'x' // 'hdmx'
	// KCTFontTableHead: # Discussion
	KCTFontTableHead KCTFontTable = 'h'<<24 | 'e'<<16 | 'a'<<8 | 'd' // 'head'
	// KCTFontTableHhea: # Discussion
	KCTFontTableHhea KCTFontTable = 'h'<<24 | 'h'<<16 | 'e'<<8 | 'a' // 'hhea'
	// KCTFontTableHmtx: # Discussion
	KCTFontTableHmtx KCTFontTable = 'h'<<24 | 'm'<<16 | 't'<<8 | 'x' // 'hmtx'
	// KCTFontTableHsty: # Discussion
	KCTFontTableHsty KCTFontTable = 'h'<<24 | 's'<<16 | 't'<<8 | 'y' // 'hsty'
	// KCTFontTableJSTF: # Discussion
	KCTFontTableJSTF KCTFontTable = 'J'<<24 | 'S'<<16 | 'T'<<8 | 'F' // 'JSTF'
	// KCTFontTableJust: # Discussion
	KCTFontTableJust KCTFontTable = 'j'<<24 | 'u'<<16 | 's'<<8 | 't' // 'just'
	// KCTFontTableKern: # Discussion
	KCTFontTableKern KCTFontTable = 'k'<<24 | 'e'<<16 | 'r'<<8 | 'n' // 'kern'
	// KCTFontTableKerx: # Discussion
	KCTFontTableKerx KCTFontTable = 'k'<<24 | 'e'<<16 | 'r'<<8 | 'x' // 'kerx'
	// KCTFontTableLTSH: # Discussion
	KCTFontTableLTSH KCTFontTable = 'L'<<24 | 'T'<<16 | 'S'<<8 | 'H' // 'LTSH'
	// KCTFontTableLcar: # Discussion
	KCTFontTableLcar KCTFontTable = 'l'<<24 | 'c'<<16 | 'a'<<8 | 'r' // 'lcar'
	// KCTFontTableLoca: # Discussion
	KCTFontTableLoca KCTFontTable = 'l'<<24 | 'o'<<16 | 'c'<<8 | 'a' // 'loca'
	KCTFontTableLtag KCTFontTable = 'l'<<24 | 't'<<16 | 'a'<<8 | 'g' // 'ltag'
	KCTFontTableMATH KCTFontTable = 'M'<<24 | 'A'<<16 | 'T'<<8 | 'H' // 'MATH'
	KCTFontTableMERG KCTFontTable = 'M'<<24 | 'E'<<16 | 'R'<<8 | 'G' // 'MERG'
	KCTFontTableMVAR KCTFontTable = 'M'<<24 | 'V'<<16 | 'A'<<8 | 'R' // 'MVAR'
	// KCTFontTableMaxp: # Discussion
	KCTFontTableMaxp KCTFontTable = 'm'<<24 | 'a'<<16 | 'x'<<8 | 'p' // 'maxp'
	KCTFontTableMeta KCTFontTable = 'm'<<24 | 'e'<<16 | 't'<<8 | 'a' // 'meta'
	// KCTFontTableMort: # Discussion
	KCTFontTableMort KCTFontTable = 'm'<<24 | 'o'<<16 | 'r'<<8 | 't' // 'mort'
	// KCTFontTableMorx: # Discussion
	KCTFontTableMorx KCTFontTable = 'm'<<24 | 'o'<<16 | 'r'<<8 | 'x' // 'morx'
	// KCTFontTableName: # Discussion
	KCTFontTableName KCTFontTable = 'n'<<24 | 'a'<<16 | 'm'<<8 | 'e' // 'name'
	// KCTFontTableOS2: # Discussion
	KCTFontTableOS2 KCTFontTable = 'O'<<24 | 'S'<<16 | '/'<<8 | '2' // 'OS/2'
	// KCTFontTableOpbd: # Discussion
	KCTFontTableOpbd KCTFontTable = 'o'<<24 | 'p'<<16 | 'b'<<8 | 'd' // 'opbd'
	// KCTFontTablePCLT: # Discussion
	KCTFontTablePCLT KCTFontTable = 'P'<<24 | 'C'<<16 | 'L'<<8 | 'T' // 'PCLT'
	// KCTFontTablePost: # Discussion
	KCTFontTablePost KCTFontTable = 'p'<<24 | 'o'<<16 | 's'<<8 | 't' // 'post'
	// KCTFontTablePrep: # Discussion
	KCTFontTablePrep KCTFontTable = 'p'<<24 | 'r'<<16 | 'e'<<8 | 'p' // 'prep'
	// KCTFontTableProp: # Discussion
	KCTFontTableProp KCTFontTable = 'p'<<24 | 'r'<<16 | 'o'<<8 | 'p' // 'prop'
	KCTFontTableSTAT KCTFontTable = 'S'<<24 | 'T'<<16 | 'A'<<8 | 'T' // 'STAT'
	KCTFontTableSVG  KCTFontTable = 'S'<<24 | 'V'<<16 | 'G'<<8 | ' ' // 'SVG '
	// KCTFontTableSbit: Font table tag for bitmap data.
	KCTFontTableSbit KCTFontTable = 's'<<24 | 'b'<<16 | 'i'<<8 | 't' // 'sbit'
	// KCTFontTableSbix: Font table tag for extended bitmap data.
	KCTFontTableSbix KCTFontTable = 's'<<24 | 'b'<<16 | 'i'<<8 | 'x' // 'sbix'
	// KCTFontTableTrak: # Discussion
	KCTFontTableTrak KCTFontTable = 't'<<24 | 'r'<<16 | 'a'<<8 | 'k' // 'trak'
	// KCTFontTableVDMX: # Discussion
	KCTFontTableVDMX KCTFontTable = 'V'<<24 | 'D'<<16 | 'M'<<8 | 'X' // 'VDMX'
	// KCTFontTableVORG: # Discussion
	KCTFontTableVORG KCTFontTable = 'V'<<24 | 'O'<<16 | 'R'<<8 | 'G' // 'VORG'
	KCTFontTableVVAR KCTFontTable = 'V'<<24 | 'V'<<16 | 'A'<<8 | 'R' // 'VVAR'
	// KCTFontTableVhea: # Discussion
	KCTFontTableVhea KCTFontTable = 'v'<<24 | 'h'<<16 | 'e'<<8 | 'a' // 'vhea'
	// KCTFontTableVmtx: # Discussion
	KCTFontTableVmtx KCTFontTable = 'v'<<24 | 'm'<<16 | 't'<<8 | 'x' // 'vmtx'
	KCTFontTableXref KCTFontTable = 'x'<<24 | 'r'<<16 | 'e'<<8 | 'f' // 'xref'
	// KCTFontTableZapf: # Discussion
	KCTFontTableZapf KCTFontTable = 'Z'<<24 | 'a'<<16 | 'p'<<8 | 'f' // 'Zapf'
)

func (e KCTFontTable) String() string {
	switch e {
	case KCTFontTableAcnt:
		return "KCTFontTableAcnt"
	case KCTFontTableAnkr:
		return "KCTFontTableAnkr"
	case KCTFontTableAvar:
		return "KCTFontTableAvar"
	case KCTFontTableBASE:
		return "KCTFontTableBASE"
	case KCTFontTableBdat:
		return "KCTFontTableBdat"
	case KCTFontTableBhed:
		return "KCTFontTableBhed"
	case KCTFontTableBloc:
		return "KCTFontTableBloc"
	case KCTFontTableBsln:
		return "KCTFontTableBsln"
	case KCTFontTableCBDT:
		return "KCTFontTableCBDT"
	case KCTFontTableCBLC:
		return "KCTFontTableCBLC"
	case KCTFontTableCFF:
		return "KCTFontTableCFF"
	case KCTFontTableCFF2:
		return "KCTFontTableCFF2"
	case KCTFontTableCOLR:
		return "KCTFontTableCOLR"
	case KCTFontTableCPAL:
		return "KCTFontTableCPAL"
	case KCTFontTableCidg:
		return "KCTFontTableCidg"
	case KCTFontTableCmap:
		return "KCTFontTableCmap"
	case KCTFontTableCvar:
		return "KCTFontTableCvar"
	case KCTFontTableCvt:
		return "KCTFontTableCvt"
	case KCTFontTableDSIG:
		return "KCTFontTableDSIG"
	case KCTFontTableEBDT:
		return "KCTFontTableEBDT"
	case KCTFontTableEBLC:
		return "KCTFontTableEBLC"
	case KCTFontTableEBSC:
		return "KCTFontTableEBSC"
	case KCTFontTableFdsc:
		return "KCTFontTableFdsc"
	case KCTFontTableFeat:
		return "KCTFontTableFeat"
	case KCTFontTableFmtx:
		return "KCTFontTableFmtx"
	case KCTFontTableFond:
		return "KCTFontTableFond"
	case KCTFontTableFpgm:
		return "KCTFontTableFpgm"
	case KCTFontTableFvar:
		return "KCTFontTableFvar"
	case KCTFontTableGDEF:
		return "KCTFontTableGDEF"
	case KCTFontTableGPOS:
		return "KCTFontTableGPOS"
	case KCTFontTableGSUB:
		return "KCTFontTableGSUB"
	case KCTFontTableGasp:
		return "KCTFontTableGasp"
	case KCTFontTableGlyf:
		return "KCTFontTableGlyf"
	case KCTFontTableGvar:
		return "KCTFontTableGvar"
	case KCTFontTableHVAR:
		return "KCTFontTableHVAR"
	case KCTFontTableHdmx:
		return "KCTFontTableHdmx"
	case KCTFontTableHead:
		return "KCTFontTableHead"
	case KCTFontTableHhea:
		return "KCTFontTableHhea"
	case KCTFontTableHmtx:
		return "KCTFontTableHmtx"
	case KCTFontTableHsty:
		return "KCTFontTableHsty"
	case KCTFontTableJSTF:
		return "KCTFontTableJSTF"
	case KCTFontTableJust:
		return "KCTFontTableJust"
	case KCTFontTableKern:
		return "KCTFontTableKern"
	case KCTFontTableKerx:
		return "KCTFontTableKerx"
	case KCTFontTableLTSH:
		return "KCTFontTableLTSH"
	case KCTFontTableLcar:
		return "KCTFontTableLcar"
	case KCTFontTableLoca:
		return "KCTFontTableLoca"
	case KCTFontTableLtag:
		return "KCTFontTableLtag"
	case KCTFontTableMATH:
		return "KCTFontTableMATH"
	case KCTFontTableMERG:
		return "KCTFontTableMERG"
	case KCTFontTableMVAR:
		return "KCTFontTableMVAR"
	case KCTFontTableMaxp:
		return "KCTFontTableMaxp"
	case KCTFontTableMeta:
		return "KCTFontTableMeta"
	case KCTFontTableMort:
		return "KCTFontTableMort"
	case KCTFontTableMorx:
		return "KCTFontTableMorx"
	case KCTFontTableName:
		return "KCTFontTableName"
	case KCTFontTableOS2:
		return "KCTFontTableOS2"
	case KCTFontTableOpbd:
		return "KCTFontTableOpbd"
	case KCTFontTablePCLT:
		return "KCTFontTablePCLT"
	case KCTFontTablePost:
		return "KCTFontTablePost"
	case KCTFontTablePrep:
		return "KCTFontTablePrep"
	case KCTFontTableProp:
		return "KCTFontTableProp"
	case KCTFontTableSTAT:
		return "KCTFontTableSTAT"
	case KCTFontTableSVG:
		return "KCTFontTableSVG"
	case KCTFontTableSbit:
		return "KCTFontTableSbit"
	case KCTFontTableSbix:
		return "KCTFontTableSbix"
	case KCTFontTableTrak:
		return "KCTFontTableTrak"
	case KCTFontTableVDMX:
		return "KCTFontTableVDMX"
	case KCTFontTableVORG:
		return "KCTFontTableVORG"
	case KCTFontTableVVAR:
		return "KCTFontTableVVAR"
	case KCTFontTableVhea:
		return "KCTFontTableVhea"
	case KCTFontTableVmtx:
		return "KCTFontTableVmtx"
	case KCTFontTableXref:
		return "KCTFontTableXref"
	case KCTFontTableZapf:
		return "KCTFontTableZapf"
	default:
		return fmt.Sprintf("KCTFontTable(%d)", e)
	}
}

type KCTRunDelegate uint32

const (
	// KCTRunDelegateCurrentVersion: The current version of the run delegate.
	KCTRunDelegateCurrentVersion KCTRunDelegate = 1
	// KCTRunDelegateVersion1: Version 1 of the run delegate.
	KCTRunDelegateVersion1 KCTRunDelegate = 1
)

func (e KCTRunDelegate) String() string {
	switch e {
	case KCTRunDelegateCurrentVersion:
		return "KCTRunDelegateCurrentVersion"
	default:
		return fmt.Sprintf("KCTRunDelegate(%d)", e)
	}
}

type KCTWritingDirection uint32

const (
	KCTWritingDirectionEmbedding KCTWritingDirection = 0
	KCTWritingDirectionOverride  KCTWritingDirection = 2
)

func (e KCTWritingDirection) String() string {
	switch e {
	case KCTWritingDirectionEmbedding:
		return "KCTWritingDirectionEmbedding"
	case KCTWritingDirectionOverride:
		return "KCTWritingDirectionOverride"
	default:
		return fmt.Sprintf("KCTWritingDirection(%d)", e)
	}
}

type KCanonicalCompositionOnSelectorConstants uint32

const (
	KCanonicalCompositionOffSelector     KCanonicalCompositionOnSelectorConstants = 1
	KCanonicalCompositionOnSelector      KCanonicalCompositionOnSelectorConstants = 0
	KCompatibilityCompositionOffSelector KCanonicalCompositionOnSelectorConstants = 3
	KCompatibilityCompositionOnSelector  KCanonicalCompositionOnSelectorConstants = 2
	KTranscodingCompositionOffSelector   KCanonicalCompositionOnSelectorConstants = 5
	KTranscodingCompositionOnSelector    KCanonicalCompositionOnSelectorConstants = 4
)

func (e KCanonicalCompositionOnSelectorConstants) String() string {
	switch e {
	case KCanonicalCompositionOffSelector:
		return "KCanonicalCompositionOffSelector"
	case KCanonicalCompositionOnSelector:
		return "KCanonicalCompositionOnSelector"
	case KCompatibilityCompositionOffSelector:
		return "KCompatibilityCompositionOffSelector"
	case KCompatibilityCompositionOnSelector:
		return "KCompatibilityCompositionOnSelector"
	case KTranscodingCompositionOffSelector:
		return "KTranscodingCompositionOffSelector"
	case KTranscodingCompositionOnSelector:
		return "KTranscodingCompositionOnSelector"
	default:
		return fmt.Sprintf("KCanonicalCompositionOnSelectorConstants(%d)", e)
	}
}

type KCaseSensitive uint32

const (
	KCaseSensitiveLayoutOffSelector  KCaseSensitive = 1
	KCaseSensitiveLayoutOnSelector   KCaseSensitive = 0
	KCaseSensitiveSpacingOffSelector KCaseSensitive = 3
	KCaseSensitiveSpacingOnSelector  KCaseSensitive = 2
)

func (e KCaseSensitive) String() string {
	switch e {
	case KCaseSensitiveLayoutOffSelector:
		return "KCaseSensitiveLayoutOffSelector"
	case KCaseSensitiveLayoutOnSelector:
		return "KCaseSensitiveLayoutOnSelector"
	case KCaseSensitiveSpacingOffSelector:
		return "KCaseSensitiveSpacingOffSelector"
	case KCaseSensitiveSpacingOnSelector:
		return "KCaseSensitiveSpacingOnSelector"
	default:
		return fmt.Sprintf("KCaseSensitive(%d)", e)
	}
}

type KContextualAlternatesOnSelectorConstants uint32

const (
	KContextualAlternatesOffSelector      KContextualAlternatesOnSelectorConstants = 1
	KContextualAlternatesOnSelector       KContextualAlternatesOnSelectorConstants = 0
	KContextualSwashAlternatesOffSelector KContextualAlternatesOnSelectorConstants = 5
	KContextualSwashAlternatesOnSelector  KContextualAlternatesOnSelectorConstants = 4
	KSwashAlternatesOffSelector           KContextualAlternatesOnSelectorConstants = 3
	KSwashAlternatesOnSelector            KContextualAlternatesOnSelectorConstants = 2
)

func (e KContextualAlternatesOnSelectorConstants) String() string {
	switch e {
	case KContextualAlternatesOffSelector:
		return "KContextualAlternatesOffSelector"
	case KContextualAlternatesOnSelector:
		return "KContextualAlternatesOnSelector"
	case KContextualSwashAlternatesOffSelector:
		return "KContextualSwashAlternatesOffSelector"
	case KContextualSwashAlternatesOnSelector:
		return "KContextualSwashAlternatesOnSelector"
	case KSwashAlternatesOffSelector:
		return "KSwashAlternatesOffSelector"
	case KSwashAlternatesOnSelector:
		return "KSwashAlternatesOnSelector"
	default:
		return fmt.Sprintf("KContextualAlternatesOnSelectorConstants(%d)", e)
	}
}

type KDefaultLowerCaseSelectorConstants uint32

const (
	KDefaultLowerCaseSelector    KDefaultLowerCaseSelectorConstants = 0
	KLowerCasePetiteCapsSelector KDefaultLowerCaseSelectorConstants = 2
	KLowerCaseSmallCapsSelector  KDefaultLowerCaseSelectorConstants = 1
)

func (e KDefaultLowerCaseSelectorConstants) String() string {
	switch e {
	case KDefaultLowerCaseSelector:
		return "KDefaultLowerCaseSelector"
	case KLowerCasePetiteCapsSelector:
		return "KLowerCasePetiteCapsSelector"
	case KLowerCaseSmallCapsSelector:
		return "KLowerCaseSmallCapsSelector"
	default:
		return fmt.Sprintf("KDefaultLowerCaseSelectorConstants(%d)", e)
	}
}

type KDefaultUpperCaseSelectorConstants uint32

const (
	KDefaultUpperCaseSelector    KDefaultUpperCaseSelectorConstants = 0
	KUpperCasePetiteCapsSelector KDefaultUpperCaseSelectorConstants = 2
	KUpperCaseSmallCapsSelector  KDefaultUpperCaseSelectorConstants = 1
)

func (e KDefaultUpperCaseSelectorConstants) String() string {
	switch e {
	case KDefaultUpperCaseSelector:
		return "KDefaultUpperCaseSelector"
	case KUpperCasePetiteCapsSelector:
		return "KUpperCasePetiteCapsSelector"
	case KUpperCaseSmallCapsSelector:
		return "KUpperCaseSmallCapsSelector"
	default:
		return fmt.Sprintf("KDefaultUpperCaseSelectorConstants(%d)", e)
	}
}

type KDesign uint32

const (
	KDesignLevel1Selector KDesign = 0
	KDesignLevel2Selector KDesign = 1
	KDesignLevel3Selector KDesign = 2
	KDesignLevel4Selector KDesign = 3
	KDesignLevel5Selector KDesign = 4
)

func (e KDesign) String() string {
	switch e {
	case KDesignLevel1Selector:
		return "KDesignLevel1Selector"
	case KDesignLevel2Selector:
		return "KDesignLevel2Selector"
	case KDesignLevel3Selector:
		return "KDesignLevel3Selector"
	case KDesignLevel4Selector:
		return "KDesignLevel4Selector"
	case KDesignLevel5Selector:
		return "KDesignLevel5Selector"
	default:
		return fmt.Sprintf("KDesign(%d)", e)
	}
}

type KFontCopyrightNameConstants uint32

const (
	KFontCopyrightName          KFontCopyrightNameConstants = 0
	KFontDescriptionName        KFontCopyrightNameConstants = 10
	KFontDesignerName           KFontCopyrightNameConstants = 9
	KFontDesignerURLName        KFontCopyrightNameConstants = 12
	KFontFamilyName             KFontCopyrightNameConstants = 1
	KFontFullName               KFontCopyrightNameConstants = 4
	KFontLastReservedName       KFontCopyrightNameConstants = 255
	KFontLicenseDescriptionName KFontCopyrightNameConstants = 13
	KFontLicenseInfoURLName     KFontCopyrightNameConstants = 14
	KFontMacCompatibleFullName  KFontCopyrightNameConstants = 18
	KFontManufacturerName       KFontCopyrightNameConstants = 8
	KFontPostScriptCIDName      KFontCopyrightNameConstants = 20
	KFontPostscriptName         KFontCopyrightNameConstants = 6
	KFontPreferredFamilyName    KFontCopyrightNameConstants = 16
	KFontPreferredSubfamilyName KFontCopyrightNameConstants = 17
	KFontSampleTextName         KFontCopyrightNameConstants = 19
	KFontStyleName              KFontCopyrightNameConstants = 2
	KFontTrademarkName          KFontCopyrightNameConstants = 7
	KFontUniqueName             KFontCopyrightNameConstants = 3
	KFontVendorURLName          KFontCopyrightNameConstants = 11
	KFontVersionName            KFontCopyrightNameConstants = 5
)

func (e KFontCopyrightNameConstants) String() string {
	switch e {
	case KFontCopyrightName:
		return "KFontCopyrightName"
	case KFontDescriptionName:
		return "KFontDescriptionName"
	case KFontDesignerName:
		return "KFontDesignerName"
	case KFontDesignerURLName:
		return "KFontDesignerURLName"
	case KFontFamilyName:
		return "KFontFamilyName"
	case KFontFullName:
		return "KFontFullName"
	case KFontLastReservedName:
		return "KFontLastReservedName"
	case KFontLicenseDescriptionName:
		return "KFontLicenseDescriptionName"
	case KFontLicenseInfoURLName:
		return "KFontLicenseInfoURLName"
	case KFontMacCompatibleFullName:
		return "KFontMacCompatibleFullName"
	case KFontManufacturerName:
		return "KFontManufacturerName"
	case KFontPostScriptCIDName:
		return "KFontPostScriptCIDName"
	case KFontPostscriptName:
		return "KFontPostscriptName"
	case KFontPreferredFamilyName:
		return "KFontPreferredFamilyName"
	case KFontPreferredSubfamilyName:
		return "KFontPreferredSubfamilyName"
	case KFontSampleTextName:
		return "KFontSampleTextName"
	case KFontStyleName:
		return "KFontStyleName"
	case KFontTrademarkName:
		return "KFontTrademarkName"
	case KFontUniqueName:
		return "KFontUniqueName"
	case KFontVendorURLName:
		return "KFontVendorURLName"
	case KFontVersionName:
		return "KFontVersionName"
	default:
		return fmt.Sprintf("KFontCopyrightNameConstants(%d)", e)
	}
}

type KFontCustom8BitScriptConstants uint32

const (
	KFontCustom16BitScript  KFontCustom8BitScriptConstants = 2
	KFontCustom816BitScript KFontCustom8BitScriptConstants = 1
	KFontCustom8BitScript   KFontCustom8BitScriptConstants = 0
)

func (e KFontCustom8BitScriptConstants) String() string {
	switch e {
	case KFontCustom16BitScript:
		return "KFontCustom16BitScript"
	case KFontCustom816BitScript:
		return "KFontCustom816BitScript"
	case KFontCustom8BitScript:
		return "KFontCustom8BitScript"
	default:
		return fmt.Sprintf("KFontCustom8BitScriptConstants(%d)", e)
	}
}

type KFontEnglishLanguageConstants uint32

const (
	KFontAlbanianLanguage     KFontEnglishLanguageConstants = 36
	KFontAmharicLanguage      KFontEnglishLanguageConstants = 85
	KFontArabicLanguage       KFontEnglishLanguageConstants = 12
	KFontArmenianLanguage     KFontEnglishLanguageConstants = 51
	KFontAssameseLanguage     KFontEnglishLanguageConstants = 68
	KFontAymaraLanguage       KFontEnglishLanguageConstants = 134
	KFontAzerbaijanArLanguage KFontEnglishLanguageConstants = 50
	KFontAzerbaijaniLanguage  KFontEnglishLanguageConstants = 49
	KFontBasqueLanguage       KFontEnglishLanguageConstants = 129
	KFontBengaliLanguage      KFontEnglishLanguageConstants = 67
	KFontBulgarianLanguage    KFontEnglishLanguageConstants = 44
	KFontBurmeseLanguage      KFontEnglishLanguageConstants = 77
	KFontByelorussianLanguage KFontEnglishLanguageConstants = 46
	KFontCatalanLanguage      KFontEnglishLanguageConstants = 130
	KFontChewaLanguage        KFontEnglishLanguageConstants = 92
	KFontCroatianLanguage     KFontEnglishLanguageConstants = 18
	KFontCzechLanguage        KFontEnglishLanguageConstants = 38
	KFontDanishLanguage       KFontEnglishLanguageConstants = 7
	KFontDutchLanguage        KFontEnglishLanguageConstants = 4
	KFontDzongkhaLanguage     KFontEnglishLanguageConstants = 137
	KFontEnglishLanguage      KFontEnglishLanguageConstants = 0
	KFontEsperantoLanguage    KFontEnglishLanguageConstants = 94
	KFontEstonianLanguage     KFontEnglishLanguageConstants = 27
	KFontFaeroeseLanguage     KFontEnglishLanguageConstants = 30
	KFontFarsiLanguage        KFontEnglishLanguageConstants = 31
	KFontFinnishLanguage      KFontEnglishLanguageConstants = 13
	KFontFlemishLanguage      KFontEnglishLanguageConstants = 34
	KFontFrenchLanguage       KFontEnglishLanguageConstants = 1
	KFontGallaLanguage        KFontEnglishLanguageConstants = 87
	KFontGeorgianLanguage     KFontEnglishLanguageConstants = 52
	KFontGermanLanguage       KFontEnglishLanguageConstants = 2
	KFontGreekLanguage        KFontEnglishLanguageConstants = 14
	KFontGuaraniLanguage      KFontEnglishLanguageConstants = 133
	KFontGujaratiLanguage     KFontEnglishLanguageConstants = 69
	KFontHebrewLanguage       KFontEnglishLanguageConstants = 10
	KFontHindiLanguage        KFontEnglishLanguageConstants = 21
	KFontHungarianLanguage    KFontEnglishLanguageConstants = 26
	KFontIcelandicLanguage    KFontEnglishLanguageConstants = 15
	KFontIndonesianLanguage   KFontEnglishLanguageConstants = 81
	KFontIrishLanguage        KFontEnglishLanguageConstants = 35
	KFontItalianLanguage      KFontEnglishLanguageConstants = 3
	KFontJapaneseLanguage     KFontEnglishLanguageConstants = 11
	KFontJavaneseRomLanguage  KFontEnglishLanguageConstants = 138
	KFontKannadaLanguage      KFontEnglishLanguageConstants = 73
	KFontKashmiriLanguage     KFontEnglishLanguageConstants = 61
	KFontKazakhLanguage       KFontEnglishLanguageConstants = 48
	KFontKhmerLanguage        KFontEnglishLanguageConstants = 78
	KFontKirghizLanguage      KFontEnglishLanguageConstants = 54
	KFontKoreanLanguage       KFontEnglishLanguageConstants = 23
	KFontKurdishLanguage      KFontEnglishLanguageConstants = 60
	KFontLaoLanguage          KFontEnglishLanguageConstants = 79
	KFontLappishLanguage      KFontEnglishLanguageConstants = 29
	KFontLatinLanguage        KFontEnglishLanguageConstants = 131
	KFontLatvianLanguage      KFontEnglishLanguageConstants = 28
	KFontLettishLanguage      KFontEnglishLanguageConstants = 28
	KFontLithuanianLanguage   KFontEnglishLanguageConstants = 24
	KFontMacedonianLanguage   KFontEnglishLanguageConstants = 43
	KFontMalagasyLanguage     KFontEnglishLanguageConstants = 93
	KFontMalayArabicLanguage  KFontEnglishLanguageConstants = 84
	KFontMalayRomanLanguage   KFontEnglishLanguageConstants = 83
	KFontMalayalamLanguage    KFontEnglishLanguageConstants = 72
	KFontMalteseLanguage      KFontEnglishLanguageConstants = 16
	KFontMarathiLanguage      KFontEnglishLanguageConstants = 66
	KFontMoldavianLanguage    KFontEnglishLanguageConstants = 53
	KFontMongolianCyrLanguage KFontEnglishLanguageConstants = 58
	KFontMongolianLanguage    KFontEnglishLanguageConstants = 57
	KFontNepaliLanguage       KFontEnglishLanguageConstants = 64
	KFontNorwegianLanguage    KFontEnglishLanguageConstants = 9
	KFontOriyaLanguage        KFontEnglishLanguageConstants = 71
	KFontOromoLanguage        KFontEnglishLanguageConstants = 87
	KFontPashtoLanguage       KFontEnglishLanguageConstants = 59
	KFontPersianLanguage      KFontEnglishLanguageConstants = 31
	KFontPolishLanguage       KFontEnglishLanguageConstants = 25
	KFontPortugueseLanguage   KFontEnglishLanguageConstants = 8
	KFontPunjabiLanguage      KFontEnglishLanguageConstants = 70
	KFontQuechuaLanguage      KFontEnglishLanguageConstants = 132
	KFontRomanianLanguage     KFontEnglishLanguageConstants = 37
	KFontRuandaLanguage       KFontEnglishLanguageConstants = 90
	KFontRundiLanguage        KFontEnglishLanguageConstants = 91
	KFontRussianLanguage      KFontEnglishLanguageConstants = 32
	KFontSaamiskLanguage      KFontEnglishLanguageConstants = 29
	KFontSanskritLanguage     KFontEnglishLanguageConstants = 65
	KFontSerbianLanguage      KFontEnglishLanguageConstants = 42
	KFontSimpChineseLanguage  KFontEnglishLanguageConstants = 33
	KFontSindhiLanguage       KFontEnglishLanguageConstants = 62
	KFontSinhaleseLanguage    KFontEnglishLanguageConstants = 76
	KFontSlovakLanguage       KFontEnglishLanguageConstants = 39
	KFontSlovenianLanguage    KFontEnglishLanguageConstants = 40
	KFontSomaliLanguage       KFontEnglishLanguageConstants = 88
	KFontSpanishLanguage      KFontEnglishLanguageConstants = 6
	KFontSundaneseRomLanguage KFontEnglishLanguageConstants = 139
	KFontSwahiliLanguage      KFontEnglishLanguageConstants = 89
	KFontSwedishLanguage      KFontEnglishLanguageConstants = 5
	KFontTagalogLanguage      KFontEnglishLanguageConstants = 82
	KFontTajikiLanguage       KFontEnglishLanguageConstants = 55
	KFontTamilLanguage        KFontEnglishLanguageConstants = 74
	KFontTatarLanguage        KFontEnglishLanguageConstants = 135
	KFontTeluguLanguage       KFontEnglishLanguageConstants = 75
	KFontThaiLanguage         KFontEnglishLanguageConstants = 22
	KFontTibetanLanguage      KFontEnglishLanguageConstants = 63
	KFontTigrinyaLanguage     KFontEnglishLanguageConstants = 86
	KFontTradChineseLanguage  KFontEnglishLanguageConstants = 19
	KFontTurkishLanguage      KFontEnglishLanguageConstants = 17
	KFontTurkmenLanguage      KFontEnglishLanguageConstants = 56
	KFontUighurLanguage       KFontEnglishLanguageConstants = 136
	KFontUkrainianLanguage    KFontEnglishLanguageConstants = 45
	KFontUrduLanguage         KFontEnglishLanguageConstants = 20
	KFontUzbekLanguage        KFontEnglishLanguageConstants = 47
	KFontVietnameseLanguage   KFontEnglishLanguageConstants = 80
	KFontWelshLanguage        KFontEnglishLanguageConstants = 128
	KFontYiddishLanguage      KFontEnglishLanguageConstants = 41
)

func (e KFontEnglishLanguageConstants) String() string {
	switch e {
	case KFontAlbanianLanguage:
		return "KFontAlbanianLanguage"
	case KFontAmharicLanguage:
		return "KFontAmharicLanguage"
	case KFontArabicLanguage:
		return "KFontArabicLanguage"
	case KFontArmenianLanguage:
		return "KFontArmenianLanguage"
	case KFontAssameseLanguage:
		return "KFontAssameseLanguage"
	case KFontAymaraLanguage:
		return "KFontAymaraLanguage"
	case KFontAzerbaijanArLanguage:
		return "KFontAzerbaijanArLanguage"
	case KFontAzerbaijaniLanguage:
		return "KFontAzerbaijaniLanguage"
	case KFontBasqueLanguage:
		return "KFontBasqueLanguage"
	case KFontBengaliLanguage:
		return "KFontBengaliLanguage"
	case KFontBulgarianLanguage:
		return "KFontBulgarianLanguage"
	case KFontBurmeseLanguage:
		return "KFontBurmeseLanguage"
	case KFontByelorussianLanguage:
		return "KFontByelorussianLanguage"
	case KFontCatalanLanguage:
		return "KFontCatalanLanguage"
	case KFontChewaLanguage:
		return "KFontChewaLanguage"
	case KFontCroatianLanguage:
		return "KFontCroatianLanguage"
	case KFontCzechLanguage:
		return "KFontCzechLanguage"
	case KFontDanishLanguage:
		return "KFontDanishLanguage"
	case KFontDutchLanguage:
		return "KFontDutchLanguage"
	case KFontDzongkhaLanguage:
		return "KFontDzongkhaLanguage"
	case KFontEnglishLanguage:
		return "KFontEnglishLanguage"
	case KFontEsperantoLanguage:
		return "KFontEsperantoLanguage"
	case KFontEstonianLanguage:
		return "KFontEstonianLanguage"
	case KFontFaeroeseLanguage:
		return "KFontFaeroeseLanguage"
	case KFontFarsiLanguage:
		return "KFontFarsiLanguage"
	case KFontFinnishLanguage:
		return "KFontFinnishLanguage"
	case KFontFlemishLanguage:
		return "KFontFlemishLanguage"
	case KFontFrenchLanguage:
		return "KFontFrenchLanguage"
	case KFontGallaLanguage:
		return "KFontGallaLanguage"
	case KFontGeorgianLanguage:
		return "KFontGeorgianLanguage"
	case KFontGermanLanguage:
		return "KFontGermanLanguage"
	case KFontGreekLanguage:
		return "KFontGreekLanguage"
	case KFontGuaraniLanguage:
		return "KFontGuaraniLanguage"
	case KFontGujaratiLanguage:
		return "KFontGujaratiLanguage"
	case KFontHebrewLanguage:
		return "KFontHebrewLanguage"
	case KFontHindiLanguage:
		return "KFontHindiLanguage"
	case KFontHungarianLanguage:
		return "KFontHungarianLanguage"
	case KFontIcelandicLanguage:
		return "KFontIcelandicLanguage"
	case KFontIndonesianLanguage:
		return "KFontIndonesianLanguage"
	case KFontIrishLanguage:
		return "KFontIrishLanguage"
	case KFontItalianLanguage:
		return "KFontItalianLanguage"
	case KFontJapaneseLanguage:
		return "KFontJapaneseLanguage"
	case KFontJavaneseRomLanguage:
		return "KFontJavaneseRomLanguage"
	case KFontKannadaLanguage:
		return "KFontKannadaLanguage"
	case KFontKashmiriLanguage:
		return "KFontKashmiriLanguage"
	case KFontKazakhLanguage:
		return "KFontKazakhLanguage"
	case KFontKhmerLanguage:
		return "KFontKhmerLanguage"
	case KFontKirghizLanguage:
		return "KFontKirghizLanguage"
	case KFontKoreanLanguage:
		return "KFontKoreanLanguage"
	case KFontKurdishLanguage:
		return "KFontKurdishLanguage"
	case KFontLaoLanguage:
		return "KFontLaoLanguage"
	case KFontLappishLanguage:
		return "KFontLappishLanguage"
	case KFontLatinLanguage:
		return "KFontLatinLanguage"
	case KFontLatvianLanguage:
		return "KFontLatvianLanguage"
	case KFontLithuanianLanguage:
		return "KFontLithuanianLanguage"
	case KFontMacedonianLanguage:
		return "KFontMacedonianLanguage"
	case KFontMalagasyLanguage:
		return "KFontMalagasyLanguage"
	case KFontMalayArabicLanguage:
		return "KFontMalayArabicLanguage"
	case KFontMalayRomanLanguage:
		return "KFontMalayRomanLanguage"
	case KFontMalayalamLanguage:
		return "KFontMalayalamLanguage"
	case KFontMalteseLanguage:
		return "KFontMalteseLanguage"
	case KFontMarathiLanguage:
		return "KFontMarathiLanguage"
	case KFontMoldavianLanguage:
		return "KFontMoldavianLanguage"
	case KFontMongolianCyrLanguage:
		return "KFontMongolianCyrLanguage"
	case KFontMongolianLanguage:
		return "KFontMongolianLanguage"
	case KFontNepaliLanguage:
		return "KFontNepaliLanguage"
	case KFontNorwegianLanguage:
		return "KFontNorwegianLanguage"
	case KFontOriyaLanguage:
		return "KFontOriyaLanguage"
	case KFontPashtoLanguage:
		return "KFontPashtoLanguage"
	case KFontPolishLanguage:
		return "KFontPolishLanguage"
	case KFontPortugueseLanguage:
		return "KFontPortugueseLanguage"
	case KFontPunjabiLanguage:
		return "KFontPunjabiLanguage"
	case KFontQuechuaLanguage:
		return "KFontQuechuaLanguage"
	case KFontRomanianLanguage:
		return "KFontRomanianLanguage"
	case KFontRuandaLanguage:
		return "KFontRuandaLanguage"
	case KFontRundiLanguage:
		return "KFontRundiLanguage"
	case KFontRussianLanguage:
		return "KFontRussianLanguage"
	case KFontSanskritLanguage:
		return "KFontSanskritLanguage"
	case KFontSerbianLanguage:
		return "KFontSerbianLanguage"
	case KFontSimpChineseLanguage:
		return "KFontSimpChineseLanguage"
	case KFontSindhiLanguage:
		return "KFontSindhiLanguage"
	case KFontSinhaleseLanguage:
		return "KFontSinhaleseLanguage"
	case KFontSlovakLanguage:
		return "KFontSlovakLanguage"
	case KFontSlovenianLanguage:
		return "KFontSlovenianLanguage"
	case KFontSomaliLanguage:
		return "KFontSomaliLanguage"
	case KFontSpanishLanguage:
		return "KFontSpanishLanguage"
	case KFontSundaneseRomLanguage:
		return "KFontSundaneseRomLanguage"
	case KFontSwahiliLanguage:
		return "KFontSwahiliLanguage"
	case KFontSwedishLanguage:
		return "KFontSwedishLanguage"
	case KFontTagalogLanguage:
		return "KFontTagalogLanguage"
	case KFontTajikiLanguage:
		return "KFontTajikiLanguage"
	case KFontTamilLanguage:
		return "KFontTamilLanguage"
	case KFontTatarLanguage:
		return "KFontTatarLanguage"
	case KFontTeluguLanguage:
		return "KFontTeluguLanguage"
	case KFontThaiLanguage:
		return "KFontThaiLanguage"
	case KFontTibetanLanguage:
		return "KFontTibetanLanguage"
	case KFontTigrinyaLanguage:
		return "KFontTigrinyaLanguage"
	case KFontTradChineseLanguage:
		return "KFontTradChineseLanguage"
	case KFontTurkishLanguage:
		return "KFontTurkishLanguage"
	case KFontTurkmenLanguage:
		return "KFontTurkmenLanguage"
	case KFontUighurLanguage:
		return "KFontUighurLanguage"
	case KFontUkrainianLanguage:
		return "KFontUkrainianLanguage"
	case KFontUrduLanguage:
		return "KFontUrduLanguage"
	case KFontUzbekLanguage:
		return "KFontUzbekLanguage"
	case KFontVietnameseLanguage:
		return "KFontVietnameseLanguage"
	case KFontWelshLanguage:
		return "KFontWelshLanguage"
	case KFontYiddishLanguage:
		return "KFontYiddishLanguage"
	default:
		return fmt.Sprintf("KFontEnglishLanguageConstants(%d)", e)
	}
}

type KFontMicrosoft uint32

const (
	KFontMicrosoftStandardScript KFontMicrosoft = 1
	KFontMicrosoftSymbolScript   KFontMicrosoft = 0
	KFontMicrosoftUCS4Script     KFontMicrosoft = 10
)

func (e KFontMicrosoft) String() string {
	switch e {
	case KFontMicrosoftStandardScript:
		return "KFontMicrosoftStandardScript"
	case KFontMicrosoftSymbolScript:
		return "KFontMicrosoftSymbolScript"
	case KFontMicrosoftUCS4Script:
		return "KFontMicrosoftUCS4Script"
	default:
		return fmt.Sprintf("KFontMicrosoft(%d)", e)
	}
}

type KFontNo uint32

const (
	KFontNoLanguageCode KFontNo = 4294967295
	KFontNoPlatformCode KFontNo = 4294967295
	KFontNoScriptCode   KFontNo = 4294967295
)

func (e KFontNo) String() string {
	switch e {
	case KFontNoLanguageCode:
		return "KFontNoLanguageCode"
	default:
		return fmt.Sprintf("KFontNo(%d)", e)
	}
}

type KFontNoNameCodeConstants uint32

const (
	KFontNoNameCode KFontNoNameCodeConstants = 4294967295
)

func (e KFontNoNameCodeConstants) String() string {
	switch e {
	case KFontNoNameCode:
		return "KFontNoNameCode"
	default:
		return fmt.Sprintf("KFontNoNameCodeConstants(%d)", e)
	}
}

type KFontRomanScriptConstants uint32

const (
	KFontAmharicScript            KFontRomanScriptConstants = 28
	KFontArabicScript             KFontRomanScriptConstants = 4
	KFontArmenianScript           KFontRomanScriptConstants = 24
	KFontBengaliScript            KFontRomanScriptConstants = 13
	KFontBurmeseScript            KFontRomanScriptConstants = 19
	KFontChineseScript            KFontRomanScriptConstants = 2
	KFontCyrillicScript           KFontRomanScriptConstants = 7
	KFontDevanagariScript         KFontRomanScriptConstants = 9
	KFontEastEuropeanRomanScript  KFontRomanScriptConstants = 29
	KFontEthiopicScript           KFontRomanScriptConstants = 28
	KFontExtendedArabicScript     KFontRomanScriptConstants = 31
	KFontGeezScript               KFontRomanScriptConstants = 28
	KFontGeorgianScript           KFontRomanScriptConstants = 23
	KFontGreekScript              KFontRomanScriptConstants = 6
	KFontGujaratiScript           KFontRomanScriptConstants = 11
	KFontGurmukhiScript           KFontRomanScriptConstants = 10
	KFontHebrewScript             KFontRomanScriptConstants = 5
	KFontJapaneseScript           KFontRomanScriptConstants = 1
	KFontKannadaScript            KFontRomanScriptConstants = 16
	KFontKhmerScript              KFontRomanScriptConstants = 20
	KFontKoreanScript             KFontRomanScriptConstants = 3
	KFontLaotianScript            KFontRomanScriptConstants = 22
	KFontMalayalamScript          KFontRomanScriptConstants = 17
	KFontMongolianScript          KFontRomanScriptConstants = 27
	KFontOriyaScript              KFontRomanScriptConstants = 12
	KFontRSymbolScript            KFontRomanScriptConstants = 8
	KFontRomanScript              KFontRomanScriptConstants = 0
	KFontRussian                  KFontRomanScriptConstants = 7
	KFontSimpleChineseScript      KFontRomanScriptConstants = 25
	KFontSindhiScript             KFontRomanScriptConstants = 31
	KFontSinhaleseScript          KFontRomanScriptConstants = 18
	KFontSlavicScript             KFontRomanScriptConstants = 29
	KFontTamilScript              KFontRomanScriptConstants = 14
	KFontTeluguScript             KFontRomanScriptConstants = 15
	KFontThaiScript               KFontRomanScriptConstants = 21
	KFontTibetanScript            KFontRomanScriptConstants = 26
	KFontTraditionalChineseScript KFontRomanScriptConstants = 2
	KFontUninterpretedScript      KFontRomanScriptConstants = 32
	KFontVietnameseScript         KFontRomanScriptConstants = 30
)

func (e KFontRomanScriptConstants) String() string {
	switch e {
	case KFontAmharicScript:
		return "KFontAmharicScript"
	case KFontArabicScript:
		return "KFontArabicScript"
	case KFontArmenianScript:
		return "KFontArmenianScript"
	case KFontBengaliScript:
		return "KFontBengaliScript"
	case KFontBurmeseScript:
		return "KFontBurmeseScript"
	case KFontChineseScript:
		return "KFontChineseScript"
	case KFontCyrillicScript:
		return "KFontCyrillicScript"
	case KFontDevanagariScript:
		return "KFontDevanagariScript"
	case KFontEastEuropeanRomanScript:
		return "KFontEastEuropeanRomanScript"
	case KFontExtendedArabicScript:
		return "KFontExtendedArabicScript"
	case KFontGeorgianScript:
		return "KFontGeorgianScript"
	case KFontGreekScript:
		return "KFontGreekScript"
	case KFontGujaratiScript:
		return "KFontGujaratiScript"
	case KFontGurmukhiScript:
		return "KFontGurmukhiScript"
	case KFontHebrewScript:
		return "KFontHebrewScript"
	case KFontJapaneseScript:
		return "KFontJapaneseScript"
	case KFontKannadaScript:
		return "KFontKannadaScript"
	case KFontKhmerScript:
		return "KFontKhmerScript"
	case KFontKoreanScript:
		return "KFontKoreanScript"
	case KFontLaotianScript:
		return "KFontLaotianScript"
	case KFontMalayalamScript:
		return "KFontMalayalamScript"
	case KFontMongolianScript:
		return "KFontMongolianScript"
	case KFontOriyaScript:
		return "KFontOriyaScript"
	case KFontRSymbolScript:
		return "KFontRSymbolScript"
	case KFontRomanScript:
		return "KFontRomanScript"
	case KFontSimpleChineseScript:
		return "KFontSimpleChineseScript"
	case KFontSinhaleseScript:
		return "KFontSinhaleseScript"
	case KFontTamilScript:
		return "KFontTamilScript"
	case KFontTeluguScript:
		return "KFontTeluguScript"
	case KFontThaiScript:
		return "KFontThaiScript"
	case KFontTibetanScript:
		return "KFontTibetanScript"
	case KFontUninterpretedScript:
		return "KFontUninterpretedScript"
	case KFontVietnameseScript:
		return "KFontVietnameseScript"
	default:
		return fmt.Sprintf("KFontRomanScriptConstants(%d)", e)
	}
}

type KFontUnicodeDefaultSemanticsConstants uint32

const (
	KFontISO10646_1993Semantics                KFontUnicodeDefaultSemanticsConstants = 2
	KFontUnicodeDefaultSemantics               KFontUnicodeDefaultSemanticsConstants = 0
	KFontUnicodeV1_1Semantics                  KFontUnicodeDefaultSemanticsConstants = 1
	KFontUnicodeV2_0BMPOnlySemantics           KFontUnicodeDefaultSemanticsConstants = 3
	KFontUnicodeV2_0FullCoverageSemantics      KFontUnicodeDefaultSemanticsConstants = 4
	KFontUnicodeV4_0VariationSequenceSemantics KFontUnicodeDefaultSemanticsConstants = 5
	KFontUnicode_FullRepertoire                KFontUnicodeDefaultSemanticsConstants = 6
)

func (e KFontUnicodeDefaultSemanticsConstants) String() string {
	switch e {
	case KFontISO10646_1993Semantics:
		return "KFontISO10646_1993Semantics"
	case KFontUnicodeDefaultSemantics:
		return "KFontUnicodeDefaultSemantics"
	case KFontUnicodeV1_1Semantics:
		return "KFontUnicodeV1_1Semantics"
	case KFontUnicodeV2_0BMPOnlySemantics:
		return "KFontUnicodeV2_0BMPOnlySemantics"
	case KFontUnicodeV2_0FullCoverageSemantics:
		return "KFontUnicodeV2_0FullCoverageSemantics"
	case KFontUnicodeV4_0VariationSequenceSemantics:
		return "KFontUnicodeV4_0VariationSequenceSemantics"
	case KFontUnicode_FullRepertoire:
		return "KFontUnicode_FullRepertoire"
	default:
		return fmt.Sprintf("KFontUnicodeDefaultSemanticsConstants(%d)", e)
	}
}

type KFontUnicodePlatformConstants uint32

const (
	KFontCustomPlatform    KFontUnicodePlatformConstants = 4
	KFontMacintoshPlatform KFontUnicodePlatformConstants = 1
	KFontMicrosoftPlatform KFontUnicodePlatformConstants = 3
	KFontReservedPlatform  KFontUnicodePlatformConstants = 2
	KFontUnicodePlatform   KFontUnicodePlatformConstants = 0
)

func (e KFontUnicodePlatformConstants) String() string {
	switch e {
	case KFontCustomPlatform:
		return "KFontCustomPlatform"
	case KFontMacintoshPlatform:
		return "KFontMacintoshPlatform"
	case KFontMicrosoftPlatform:
		return "KFontMicrosoftPlatform"
	case KFontReservedPlatform:
		return "KFontReservedPlatform"
	case KFontUnicodePlatform:
		return "KFontUnicodePlatform"
	default:
		return fmt.Sprintf("KFontUnicodePlatformConstants(%d)", e)
	}
}

type KFullWidthIdeographsSelectorConstants uint32

const (
	KFullWidthIdeographsSelector    KFullWidthIdeographsSelectorConstants = 0
	KHalfWidthIdeographsSelector    KFullWidthIdeographsSelectorConstants = 2
	KProportionalIdeographsSelector KFullWidthIdeographsSelectorConstants = 1
)

func (e KFullWidthIdeographsSelectorConstants) String() string {
	switch e {
	case KFullWidthIdeographsSelector:
		return "KFullWidthIdeographsSelector"
	case KHalfWidthIdeographsSelector:
		return "KHalfWidthIdeographsSelector"
	case KProportionalIdeographsSelector:
		return "KProportionalIdeographsSelector"
	default:
		return fmt.Sprintf("KFullWidthIdeographsSelectorConstants(%d)", e)
	}
}

type KFullWidthKanaSelectorConstants uint32

const (
	KFullWidthKanaSelector    KFullWidthKanaSelectorConstants = 0
	KProportionalKanaSelector KFullWidthKanaSelectorConstants = 1
)

func (e KFullWidthKanaSelectorConstants) String() string {
	switch e {
	case KFullWidthKanaSelector:
		return "KFullWidthKanaSelector"
	case KProportionalKanaSelector:
		return "KProportionalKanaSelector"
	default:
		return fmt.Sprintf("KFullWidthKanaSelectorConstants(%d)", e)
	}
}

type KHalfWidthCJKRomanSelectorConstants uint32

const (
	KDefaultCJKRomanSelector      KHalfWidthCJKRomanSelectorConstants = 2
	KFullWidthCJKRomanSelector    KHalfWidthCJKRomanSelectorConstants = 3
	KHalfWidthCJKRomanSelector    KHalfWidthCJKRomanSelectorConstants = 0
	KProportionalCJKRomanSelector KHalfWidthCJKRomanSelectorConstants = 1
)

func (e KHalfWidthCJKRomanSelectorConstants) String() string {
	switch e {
	case KDefaultCJKRomanSelector:
		return "KDefaultCJKRomanSelector"
	case KFullWidthCJKRomanSelector:
		return "KFullWidthCJKRomanSelector"
	case KHalfWidthCJKRomanSelector:
		return "KHalfWidthCJKRomanSelector"
	case KProportionalCJKRomanSelector:
		return "KProportionalCJKRomanSelector"
	default:
		return fmt.Sprintf("KHalfWidthCJKRomanSelectorConstants(%d)", e)
	}
}

type KHyphenToMinusOnSelectorConstants uint32

const (
	KAsteriskToMultiplyOffSelector  KHyphenToMinusOnSelectorConstants = 3
	KAsteriskToMultiplyOnSelector   KHyphenToMinusOnSelectorConstants = 2
	KExponentsOffSelector           KHyphenToMinusOnSelectorConstants = 9
	KExponentsOnSelector            KHyphenToMinusOnSelectorConstants = 8
	KHyphenToMinusOffSelector       KHyphenToMinusOnSelectorConstants = 1
	KHyphenToMinusOnSelector        KHyphenToMinusOnSelectorConstants = 0
	KInequalityLigaturesOffSelector KHyphenToMinusOnSelectorConstants = 7
	KInequalityLigaturesOnSelector  KHyphenToMinusOnSelectorConstants = 6
	KMathematicalGreekOffSelector   KHyphenToMinusOnSelectorConstants = 11
	KMathematicalGreekOnSelector    KHyphenToMinusOnSelectorConstants = 10
	KSlashToDivideOffSelector       KHyphenToMinusOnSelectorConstants = 5
	KSlashToDivideOnSelector        KHyphenToMinusOnSelectorConstants = 4
)

func (e KHyphenToMinusOnSelectorConstants) String() string {
	switch e {
	case KAsteriskToMultiplyOffSelector:
		return "KAsteriskToMultiplyOffSelector"
	case KAsteriskToMultiplyOnSelector:
		return "KAsteriskToMultiplyOnSelector"
	case KExponentsOffSelector:
		return "KExponentsOffSelector"
	case KExponentsOnSelector:
		return "KExponentsOnSelector"
	case KHyphenToMinusOffSelector:
		return "KHyphenToMinusOffSelector"
	case KHyphenToMinusOnSelector:
		return "KHyphenToMinusOnSelector"
	case KInequalityLigaturesOffSelector:
		return "KInequalityLigaturesOffSelector"
	case KInequalityLigaturesOnSelector:
		return "KInequalityLigaturesOnSelector"
	case KMathematicalGreekOffSelector:
		return "KMathematicalGreekOffSelector"
	case KMathematicalGreekOnSelector:
		return "KMathematicalGreekOnSelector"
	case KSlashToDivideOffSelector:
		return "KSlashToDivideOffSelector"
	case KSlashToDivideOnSelector:
		return "KSlashToDivideOnSelector"
	default:
		return fmt.Sprintf("KHyphenToMinusOnSelectorConstants(%d)", e)
	}
}

type KHyphensToEmDashOnSelectorConstants uint32

const (
	KFormInterrobangOffSelector   KHyphensToEmDashOnSelectorConstants = 7
	KFormInterrobangOnSelector    KHyphensToEmDashOnSelectorConstants = 6
	KHyphenToEnDashOffSelector    KHyphensToEmDashOnSelectorConstants = 3
	KHyphenToEnDashOnSelector     KHyphensToEmDashOnSelectorConstants = 2
	KHyphensToEmDashOffSelector   KHyphensToEmDashOnSelectorConstants = 1
	KHyphensToEmDashOnSelector    KHyphensToEmDashOnSelectorConstants = 0
	KPeriodsToEllipsisOffSelector KHyphensToEmDashOnSelectorConstants = 11
	KPeriodsToEllipsisOnSelector  KHyphensToEmDashOnSelectorConstants = 10
	KSlashedZeroOffSelector       KHyphensToEmDashOnSelectorConstants = 5
	KSlashedZeroOnSelector        KHyphensToEmDashOnSelectorConstants = 4
	KSmartQuotesOffSelector       KHyphensToEmDashOnSelectorConstants = 9
	KSmartQuotesOnSelector        KHyphensToEmDashOnSelectorConstants = 8
)

func (e KHyphensToEmDashOnSelectorConstants) String() string {
	switch e {
	case KFormInterrobangOffSelector:
		return "KFormInterrobangOffSelector"
	case KFormInterrobangOnSelector:
		return "KFormInterrobangOnSelector"
	case KHyphenToEnDashOffSelector:
		return "KHyphenToEnDashOffSelector"
	case KHyphenToEnDashOnSelector:
		return "KHyphenToEnDashOnSelector"
	case KHyphensToEmDashOffSelector:
		return "KHyphensToEmDashOffSelector"
	case KHyphensToEmDashOnSelector:
		return "KHyphensToEmDashOnSelector"
	case KPeriodsToEllipsisOffSelector:
		return "KPeriodsToEllipsisOffSelector"
	case KPeriodsToEllipsisOnSelector:
		return "KPeriodsToEllipsisOnSelector"
	case KSlashedZeroOffSelector:
		return "KSlashedZeroOffSelector"
	case KSlashedZeroOnSelector:
		return "KSlashedZeroOnSelector"
	case KSmartQuotesOffSelector:
		return "KSmartQuotesOffSelector"
	case KSmartQuotesOnSelector:
		return "KSmartQuotesOnSelector"
	default:
		return fmt.Sprintf("KHyphensToEmDashOnSelectorConstants(%d)", e)
	}
}

type KJUSTKashidaPriorityConstants uint32

const (
	KJUSTKashidaPriority KJUSTKashidaPriorityConstants = 0
	KJUSTLetterPriority  KJUSTKashidaPriorityConstants = 2
	KJUSTNullPriority    KJUSTKashidaPriorityConstants = 3
	KJUSTPriorityCount   KJUSTKashidaPriorityConstants = 4
	KJUSTSpacePriority   KJUSTKashidaPriorityConstants = 1
)

func (e KJUSTKashidaPriorityConstants) String() string {
	switch e {
	case KJUSTKashidaPriority:
		return "KJUSTKashidaPriority"
	case KJUSTLetterPriority:
		return "KJUSTLetterPriority"
	case KJUSTNullPriority:
		return "KJUSTNullPriority"
	case KJUSTPriorityCount:
		return "KJUSTPriorityCount"
	case KJUSTSpacePriority:
		return "KJUSTSpacePriority"
	default:
		return fmt.Sprintf("KJUSTKashidaPriorityConstants(%d)", e)
	}
}

type KJUSTOverridePriorityConstants uint32

const (
	KJUSTOverrideLimits    KJUSTOverridePriorityConstants = 0x4000
	KJUSTOverridePriority  KJUSTOverridePriorityConstants = 0x8000
	KJUSTOverrideUnlimited KJUSTOverridePriorityConstants = 0x2000
	KJUSTPriorityMask      KJUSTOverridePriorityConstants = 0x3
	KJUSTUnlimited         KJUSTOverridePriorityConstants = 0x1000
)

func (e KJUSTOverridePriorityConstants) String() string {
	switch e {
	case KJUSTOverrideLimits:
		return "KJUSTOverrideLimits"
	case KJUSTOverridePriority:
		return "KJUSTOverridePriority"
	case KJUSTOverrideUnlimited:
		return "KJUSTOverrideUnlimited"
	case KJUSTPriorityMask:
		return "KJUSTPriorityMask"
	case KJUSTUnlimited:
		return "KJUSTUnlimited"
	default:
		return fmt.Sprintf("KJUSTOverridePriorityConstants(%d)", e)
	}
}

type KJUSTTagConstants uint32

const (
	KJUSTCurrentVersion           KJUSTTagConstants = 0x10000
	KJUSTStandardFormat           KJUSTTagConstants = 0
	KJUSTTag                      KJUSTTagConstants = 0x6a757374
	KJUSTnoGlyphcode              KJUSTTagConstants = 0xffff
	KJUSTpcConditionalAddAction   KJUSTTagConstants = 2
	KJUSTpcDecompositionAction    KJUSTTagConstants = 0
	KJUSTpcDuctilityAction        KJUSTTagConstants = 4
	KJUSTpcGlyphRepeatAddAction   KJUSTTagConstants = 5
	KJUSTpcGlyphStretchAction     KJUSTTagConstants = 3
	KJUSTpcUnconditionalAddAction KJUSTTagConstants = 1
)

func (e KJUSTTagConstants) String() string {
	switch e {
	case KJUSTCurrentVersion:
		return "KJUSTCurrentVersion"
	case KJUSTStandardFormat:
		return "KJUSTStandardFormat"
	case KJUSTTag:
		return "KJUSTTag"
	case KJUSTnoGlyphcode:
		return "KJUSTnoGlyphcode"
	case KJUSTpcConditionalAddAction:
		return "KJUSTpcConditionalAddAction"
	case KJUSTpcDuctilityAction:
		return "KJUSTpcDuctilityAction"
	case KJUSTpcGlyphRepeatAddAction:
		return "KJUSTpcGlyphRepeatAddAction"
	case KJUSTpcGlyphStretchAction:
		return "KJUSTpcGlyphStretchAction"
	case KJUSTpcUnconditionalAddAction:
		return "KJUSTpcUnconditionalAddAction"
	default:
		return fmt.Sprintf("KJUSTTagConstants(%d)", e)
	}
}

type KKERNLineStartConstants uint32

const (
	KKERNCrossStreamResetNote KKERNLineStartConstants = 2
	KKERNLineEndKerning       KKERNLineStartConstants = 0x2
	KKERNLineStart            KKERNLineStartConstants = 0x1
	KKERNNoCrossKerning       KKERNLineStartConstants = 0x4
	KKERNNoStakeNote          KKERNLineStartConstants = 1
	KKERNNotApplied           KKERNLineStartConstants = 0x1
	KKERNNotesRequested       KKERNLineStartConstants = 0x8
)

func (e KKERNLineStartConstants) String() string {
	switch e {
	case KKERNCrossStreamResetNote:
		return "KKERNCrossStreamResetNote"
	case KKERNLineStart:
		return "KKERNLineStart"
	case KKERNNoCrossKerning:
		return "KKERNNoCrossKerning"
	case KKERNNotesRequested:
		return "KKERNNotesRequested"
	default:
		return fmt.Sprintf("KKERNLineStartConstants(%d)", e)
	}
}

type KKERNOrderedListConstants uint32

const (
	KKERNIndexArray  KKERNOrderedListConstants = 3
	KKERNOrderedList KKERNOrderedListConstants = 0
	KKERNSimpleArray KKERNOrderedListConstants = 2
	KKERNStateTable  KKERNOrderedListConstants = 1
)

func (e KKERNOrderedListConstants) String() string {
	switch e {
	case KKERNIndexArray:
		return "KKERNIndexArray"
	case KKERNOrderedList:
		return "KKERNOrderedList"
	case KKERNSimpleArray:
		return "KKERNSimpleArray"
	case KKERNStateTable:
		return "KKERNStateTable"
	default:
		return fmt.Sprintf("KKERNOrderedListConstants(%d)", e)
	}
}

type KKERNTagConstants uint32

const (
	KKERNCrossStream      KKERNTagConstants = 0x4000
	KKERNCurrentVersion   KKERNTagConstants = 0x10000
	KKERNFormatMask       KKERNTagConstants = 0xff
	KKERNResetCrossStream KKERNTagConstants = 0x8000
	KKERNTag              KKERNTagConstants = 0x6b65726e
	KKERNUnusedBits       KKERNTagConstants = 0x1f00
	KKERNVariation        KKERNTagConstants = 0x2000
	KKERNVertical         KKERNTagConstants = 0x8000
)

func (e KKERNTagConstants) String() string {
	switch e {
	case KKERNCrossStream:
		return "KKERNCrossStream"
	case KKERNCurrentVersion:
		return "KKERNCurrentVersion"
	case KKERNFormatMask:
		return "KKERNFormatMask"
	case KKERNResetCrossStream:
		return "KKERNResetCrossStream"
	case KKERNTag:
		return "KKERNTag"
	case KKERNUnusedBits:
		return "KKERNUnusedBits"
	case KKERNVariation:
		return "KKERNVariation"
	default:
		return fmt.Sprintf("KKERNTagConstants(%d)", e)
	}
}

type KKERXActionTypeMaskConstants uint32

const (
	KKERXActionOffsetMask        KKERXActionTypeMaskConstants = 0xffffff
	KKERXActionTypeAnchorPoints  KKERXActionTypeMaskConstants = 1073741824
	KKERXActionTypeControlPoints KKERXActionTypeMaskConstants = 0
	KKERXActionTypeCoordinates   KKERXActionTypeMaskConstants = 2147483648
	KKERXActionTypeMask          KKERXActionTypeMaskConstants = 3221225472
	KKERXUnusedFlags             KKERXActionTypeMaskConstants = 0x3f000000
)

func (e KKERXActionTypeMaskConstants) String() string {
	switch e {
	case KKERXActionOffsetMask:
		return "KKERXActionOffsetMask"
	case KKERXActionTypeAnchorPoints:
		return "KKERXActionTypeAnchorPoints"
	case KKERXActionTypeControlPoints:
		return "KKERXActionTypeControlPoints"
	case KKERXActionTypeCoordinates:
		return "KKERXActionTypeCoordinates"
	case KKERXActionTypeMask:
		return "KKERXActionTypeMask"
	case KKERXUnusedFlags:
		return "KKERXUnusedFlags"
	default:
		return fmt.Sprintf("KKERXActionTypeMaskConstants(%d)", e)
	}
}

type KKERXLineStartConstants uint32

const (
	KKERXCrossStreamResetNote KKERXLineStartConstants = 2
	KKERXLineEndKerning       KKERXLineStartConstants = 0x2
	KKERXLineStart            KKERXLineStartConstants = 0x1
	KKERXNoCrossKerning       KKERXLineStartConstants = 0x4
	KKERXNoStakeNote          KKERXLineStartConstants = 1
	KKERXNotApplied           KKERXLineStartConstants = 0x1
	KKERXNotesRequested       KKERXLineStartConstants = 0x8
)

func (e KKERXLineStartConstants) String() string {
	switch e {
	case KKERXCrossStreamResetNote:
		return "KKERXCrossStreamResetNote"
	case KKERXLineStart:
		return "KKERXLineStart"
	case KKERXNoCrossKerning:
		return "KKERXNoCrossKerning"
	case KKERXNotesRequested:
		return "KKERXNotesRequested"
	default:
		return fmt.Sprintf("KKERXLineStartConstants(%d)", e)
	}
}

type KKERXOrderedListConstants uint32

const (
	KKERXControlPoint KKERXOrderedListConstants = 4
	KKERXIndexArray   KKERXOrderedListConstants = 6
	KKERXOrderedList  KKERXOrderedListConstants = 0
	KKERXSimpleArray  KKERXOrderedListConstants = 2
	KKERXStateTable   KKERXOrderedListConstants = 1
)

func (e KKERXOrderedListConstants) String() string {
	switch e {
	case KKERXControlPoint:
		return "KKERXControlPoint"
	case KKERXIndexArray:
		return "KKERXIndexArray"
	case KKERXOrderedList:
		return "KKERXOrderedList"
	case KKERXSimpleArray:
		return "KKERXSimpleArray"
	case KKERXStateTable:
		return "KKERXStateTable"
	default:
		return fmt.Sprintf("KKERXOrderedListConstants(%d)", e)
	}
}

type KKERXTagConstants int32

const (
	KKERXCrossStream      KKERXTagConstants = 0x40000000
	KKERXCurrentVersion   KKERXTagConstants = 0x20000
	KKERXDescending       KKERXTagConstants = 0x10000000
	KKERXFormatMask       KKERXTagConstants = 0xff
	KKERXResetCrossStream KKERXTagConstants = 0x8000
	KKERXTag              KKERXTagConstants = 0x6b657278
	KKERXUnusedBits       KKERXTagConstants = 0xfffff00
	KKERXVariation        KKERXTagConstants = 0x20000000
	KKERXVertical         KKERXTagConstants = -2147483648
)

func (e KKERXTagConstants) String() string {
	switch e {
	case KKERXCrossStream:
		return "KKERXCrossStream"
	case KKERXCurrentVersion:
		return "KKERXCurrentVersion"
	case KKERXDescending:
		return "KKERXDescending"
	case KKERXFormatMask:
		return "KKERXFormatMask"
	case KKERXResetCrossStream:
		return "KKERXResetCrossStream"
	case KKERXTag:
		return "KKERXTag"
	case KKERXUnusedBits:
		return "KKERXUnusedBits"
	case KKERXVariation:
		return "KKERXVariation"
	case KKERXVertical:
		return "KKERXVertical"
	default:
		return fmt.Sprintf("KKERXTagConstants(%d)", e)
	}
}

type KKERXValuesAreLongConstants uint32

const (
	KKERXValuesAreLong KKERXValuesAreLongConstants = 0x1
)

func (e KKERXValuesAreLongConstants) String() string {
	switch e {
	case KKERXValuesAreLong:
		return "KKERXValuesAreLong"
	default:
		return fmt.Sprintf("KKERXValuesAreLongConstants(%d)", e)
	}
}

type KLCAR uint32

const (
	KLCARCtlPointFormat KLCAR = 1
	KLCARCurrentVersion KLCAR = 0x10000
	KLCARLinearFormat   KLCAR = 0
	KLCARTag            KLCAR = 0x6c636172
)

func (e KLCAR) String() string {
	switch e {
	case KLCARCtlPointFormat:
		return "KLCARCtlPointFormat"
	case KLCARCurrentVersion:
		return "KLCARCurrentVersion"
	case KLCARLinearFormat:
		return "KLCARLinearFormat"
	case KLCARTag:
		return "KLCARTag"
	default:
		return fmt.Sprintf("KLCAR(%d)", e)
	}
}

type KLTAGCurrentVersionConstants uint32

const (
	KLTAGCurrentVersion KLTAGCurrentVersionConstants = 1
)

func (e KLTAGCurrentVersionConstants) String() string {
	switch e {
	case KLTAGCurrentVersion:
		return "KLTAGCurrentVersion"
	default:
		return fmt.Sprintf("KLTAGCurrentVersionConstants(%d)", e)
	}
}

type KLinguisticRearrangement uint32

const (
	KLinguisticRearrangementOffSelector KLinguisticRearrangement = 1
	KLinguisticRearrangementOnSelector  KLinguisticRearrangement = 0
)

func (e KLinguisticRearrangement) String() string {
	switch e {
	case KLinguisticRearrangementOffSelector:
		return "KLinguisticRearrangementOffSelector"
	case KLinguisticRearrangementOnSelector:
		return "KLinguisticRearrangementOnSelector"
	default:
		return fmt.Sprintf("KLinguisticRearrangement(%d)", e)
	}
}

type KLowerCaseNumbersSelectorConstants uint32

const (
	KLowerCaseNumbersSelector KLowerCaseNumbersSelectorConstants = 0
	KUpperCaseNumbersSelector KLowerCaseNumbersSelectorConstants = 1
)

func (e KLowerCaseNumbersSelectorConstants) String() string {
	switch e {
	case KLowerCaseNumbersSelector:
		return "KLowerCaseNumbersSelector"
	case KUpperCaseNumbersSelector:
		return "KUpperCaseNumbersSelector"
	default:
		return fmt.Sprintf("KLowerCaseNumbersSelectorConstants(%d)", e)
	}
}

type KMORTTagConstants int32

const (
	KMORTContextualType          KMORTTagConstants = 1
	KMORTCoverDescending         KMORTTagConstants = 0x4000
	KMORTCoverIgnoreVertical     KMORTTagConstants = 0x2000
	KMORTCoverTypeMask           KMORTTagConstants = 0xf
	KMORTCoverVertical           KMORTTagConstants = 0x8000
	KMORTCurrInsertBefore        KMORTTagConstants = 0x800
	KMORTCurrInsertCountMask     KMORTTagConstants = 0x3e0
	KMORTCurrInsertCountShift    KMORTTagConstants = 5
	KMORTCurrInsertKashidaLike   KMORTTagConstants = 0x2000
	KMORTCurrJustTableCountMask  KMORTTagConstants = 0x7f
	KMORTCurrJustTableCountShift KMORTTagConstants = 0
	KMORTCurrentVersion          KMORTTagConstants = 0x10000
	KMORTDoInsertionsBefore      KMORTTagConstants = 0x80
	KMORTInsertionType           KMORTTagConstants = 5
	KMORTInsertionsCountMask     KMORTTagConstants = 0x3f
	KMORTIsSplitVowelPiece       KMORTTagConstants = 0x40
	KMORTLigFormOffsetMask       KMORTTagConstants = 0x3fffffff
	KMORTLigFormOffsetShift      KMORTTagConstants = 2
	KMORTLigLastAction           KMORTTagConstants = -2147483648
	KMORTLigStoreLigature        KMORTTagConstants = 0x40000000
	KMORTLigatureType            KMORTTagConstants = 2
	KMORTMarkInsertBefore        KMORTTagConstants = 0x400
	KMORTMarkInsertCountMask     KMORTTagConstants = 0x1f
	KMORTMarkInsertCountShift    KMORTTagConstants = 0
	KMORTMarkInsertKashidaLike   KMORTTagConstants = 0x1000
	KMORTMarkJustTableCountMask  KMORTTagConstants = 0x3f80
	KMORTMarkJustTableCountShift KMORTTagConstants = 7
	KMORTRearrangementType       KMORTTagConstants = 0
	KMORTSwashType               KMORTTagConstants = 4
	KMORTTag                     KMORTTagConstants = 0x6d6f7274
	KMORTraCDx                   KMORTTagConstants = 6
	KMORTraCDxA                  KMORTTagConstants = 8
	KMORTraCDxAB                 KMORTTagConstants = 12
	KMORTraCDxBA                 KMORTTagConstants = 13
	KMORTraDCx                   KMORTTagConstants = 7
	KMORTraDCxA                  KMORTTagConstants = 9
	KMORTraDCxAB                 KMORTTagConstants = 14
	KMORTraDCxBA                 KMORTTagConstants = 15
	KMORTraDx                    KMORTTagConstants = 2
	KMORTraDxA                   KMORTTagConstants = 3
	KMORTraDxAB                  KMORTTagConstants = 10
	KMORTraDxBA                  KMORTTagConstants = 11
	KMORTraNoAction              KMORTTagConstants = 0
	KMORTraxA                    KMORTTagConstants = 1
	KMORTraxAB                   KMORTTagConstants = 4
	KMORTraxBA                   KMORTTagConstants = 5
)

func (e KMORTTagConstants) String() string {
	switch e {
	case KMORTContextualType:
		return "KMORTContextualType"
	case KMORTCoverDescending:
		return "KMORTCoverDescending"
	case KMORTCoverIgnoreVertical:
		return "KMORTCoverIgnoreVertical"
	case KMORTCoverTypeMask:
		return "KMORTCoverTypeMask"
	case KMORTCoverVertical:
		return "KMORTCoverVertical"
	case KMORTCurrInsertBefore:
		return "KMORTCurrInsertBefore"
	case KMORTCurrInsertCountMask:
		return "KMORTCurrInsertCountMask"
	case KMORTCurrInsertCountShift:
		return "KMORTCurrInsertCountShift"
	case KMORTCurrJustTableCountMask:
		return "KMORTCurrJustTableCountMask"
	case KMORTCurrJustTableCountShift:
		return "KMORTCurrJustTableCountShift"
	case KMORTCurrentVersion:
		return "KMORTCurrentVersion"
	case KMORTDoInsertionsBefore:
		return "KMORTDoInsertionsBefore"
	case KMORTInsertionsCountMask:
		return "KMORTInsertionsCountMask"
	case KMORTIsSplitVowelPiece:
		return "KMORTIsSplitVowelPiece"
	case KMORTLigFormOffsetMask:
		return "KMORTLigFormOffsetMask"
	case KMORTLigFormOffsetShift:
		return "KMORTLigFormOffsetShift"
	case KMORTLigLastAction:
		return "KMORTLigLastAction"
	case KMORTLigStoreLigature:
		return "KMORTLigStoreLigature"
	case KMORTMarkInsertBefore:
		return "KMORTMarkInsertBefore"
	case KMORTMarkInsertCountMask:
		return "KMORTMarkInsertCountMask"
	case KMORTMarkInsertKashidaLike:
		return "KMORTMarkInsertKashidaLike"
	case KMORTMarkJustTableCountMask:
		return "KMORTMarkJustTableCountMask"
	case KMORTMarkJustTableCountShift:
		return "KMORTMarkJustTableCountShift"
	case KMORTSwashType:
		return "KMORTSwashType"
	case KMORTTag:
		return "KMORTTag"
	case KMORTraCDx:
		return "KMORTraCDx"
	case KMORTraCDxA:
		return "KMORTraCDxA"
	case KMORTraCDxAB:
		return "KMORTraCDxAB"
	case KMORTraCDxBA:
		return "KMORTraCDxBA"
	case KMORTraDCxA:
		return "KMORTraDCxA"
	case KMORTraDCxAB:
		return "KMORTraDCxAB"
	case KMORTraDxA:
		return "KMORTraDxA"
	case KMORTraDxAB:
		return "KMORTraDxAB"
	case KMORTraDxBA:
		return "KMORTraDxBA"
	default:
		return fmt.Sprintf("KMORTTagConstants(%d)", e)
	}
}

type KMORX int32

const (
	KMORXCoverDescending     KMORX = 0x40000000
	KMORXCoverIgnoreVertical KMORX = 0x20000000
	KMORXCoverLogicalOrder   KMORX = 0x10000000
	KMORXCoverTypeMask       KMORX = 0xff
	KMORXCoverVertical       KMORX = -2147483648
	KMORXCurrentVersion      KMORX = 0x20000
	KMORXTag                 KMORX = 0x6d6f7278
)

func (e KMORX) String() string {
	switch e {
	case KMORXCoverDescending:
		return "KMORXCoverDescending"
	case KMORXCoverIgnoreVertical:
		return "KMORXCoverIgnoreVertical"
	case KMORXCoverLogicalOrder:
		return "KMORXCoverLogicalOrder"
	case KMORXCoverTypeMask:
		return "KMORXCoverTypeMask"
	case KMORXCoverVertical:
		return "KMORXCoverVertical"
	case KMORXCurrentVersion:
		return "KMORXCurrentVersion"
	case KMORXTag:
		return "KMORXTag"
	default:
		return fmt.Sprintf("KMORX(%d)", e)
	}
}

type KMonospacedNumbersSelectorConstants uint32

const (
	KMonospacedNumbersSelector   KMonospacedNumbersSelectorConstants = 0
	KProportionalNumbersSelector KMonospacedNumbersSelectorConstants = 1
	KQuarterWidthNumbersSelector KMonospacedNumbersSelectorConstants = 3
	KThirdWidthNumbersSelector   KMonospacedNumbersSelectorConstants = 2
)

func (e KMonospacedNumbersSelectorConstants) String() string {
	switch e {
	case KMonospacedNumbersSelector:
		return "KMonospacedNumbersSelector"
	case KProportionalNumbersSelector:
		return "KProportionalNumbersSelector"
	case KQuarterWidthNumbersSelector:
		return "KQuarterWidthNumbersSelector"
	case KThirdWidthNumbersSelector:
		return "KThirdWidthNumbersSelector"
	default:
		return fmt.Sprintf("KMonospacedNumbersSelectorConstants(%d)", e)
	}
}

type KNoAlternatesSelectorConstants uint32

const (
	KNoAlternatesSelector KNoAlternatesSelectorConstants = 0
)

func (e KNoAlternatesSelectorConstants) String() string {
	switch e {
	case KNoAlternatesSelector:
		return "KNoAlternatesSelector"
	default:
		return fmt.Sprintf("KNoAlternatesSelectorConstants(%d)", e)
	}
}

type KNoAnnotationSelectorConstants uint32

const (
	KBoxAnnotationSelector                KNoAnnotationSelectorConstants = 1
	KCircleAnnotationSelector             KNoAnnotationSelectorConstants = 3
	KDiamondAnnotationSelector            KNoAnnotationSelectorConstants = 8
	KInvertedBoxAnnotationSelector        KNoAnnotationSelectorConstants = 9
	KInvertedCircleAnnotationSelector     KNoAnnotationSelectorConstants = 4
	KInvertedRoundedBoxAnnotationSelector KNoAnnotationSelectorConstants = 10
	KNoAnnotationSelector                 KNoAnnotationSelectorConstants = 0
	KParenthesisAnnotationSelector        KNoAnnotationSelectorConstants = 5
	KPeriodAnnotationSelector             KNoAnnotationSelectorConstants = 6
	KRomanNumeralAnnotationSelector       KNoAnnotationSelectorConstants = 7
	KRoundedBoxAnnotationSelector         KNoAnnotationSelectorConstants = 2
)

func (e KNoAnnotationSelectorConstants) String() string {
	switch e {
	case KBoxAnnotationSelector:
		return "KBoxAnnotationSelector"
	case KCircleAnnotationSelector:
		return "KCircleAnnotationSelector"
	case KDiamondAnnotationSelector:
		return "KDiamondAnnotationSelector"
	case KInvertedBoxAnnotationSelector:
		return "KInvertedBoxAnnotationSelector"
	case KInvertedCircleAnnotationSelector:
		return "KInvertedCircleAnnotationSelector"
	case KInvertedRoundedBoxAnnotationSelector:
		return "KInvertedRoundedBoxAnnotationSelector"
	case KNoAnnotationSelector:
		return "KNoAnnotationSelector"
	case KParenthesisAnnotationSelector:
		return "KParenthesisAnnotationSelector"
	case KPeriodAnnotationSelector:
		return "KPeriodAnnotationSelector"
	case KRomanNumeralAnnotationSelector:
		return "KRomanNumeralAnnotationSelector"
	case KRoundedBoxAnnotationSelector:
		return "KRoundedBoxAnnotationSelector"
	default:
		return fmt.Sprintf("KNoAnnotationSelectorConstants(%d)", e)
	}
}

type KNoCJKItalicRomanSelectorConstants uint32

const (
	KCJKItalicRomanOffSelector KNoCJKItalicRomanSelectorConstants = 3
	KCJKItalicRomanOnSelector  KNoCJKItalicRomanSelectorConstants = 2
	KCJKItalicRomanSelector    KNoCJKItalicRomanSelectorConstants = 1
	KNoCJKItalicRomanSelector  KNoCJKItalicRomanSelectorConstants = 0
)

func (e KNoCJKItalicRomanSelectorConstants) String() string {
	switch e {
	case KCJKItalicRomanOffSelector:
		return "KCJKItalicRomanOffSelector"
	case KCJKItalicRomanOnSelector:
		return "KCJKItalicRomanOnSelector"
	case KCJKItalicRomanSelector:
		return "KCJKItalicRomanSelector"
	case KNoCJKItalicRomanSelector:
		return "KNoCJKItalicRomanSelector"
	default:
		return fmt.Sprintf("KNoCJKItalicRomanSelectorConstants(%d)", e)
	}
}

type KNoCJKSymbolAlternativesSelectorConstants uint32

const (
	KCJKSymbolAltFiveSelector        KNoCJKSymbolAlternativesSelectorConstants = 5
	KCJKSymbolAltFourSelector        KNoCJKSymbolAlternativesSelectorConstants = 4
	KCJKSymbolAltOneSelector         KNoCJKSymbolAlternativesSelectorConstants = 1
	KCJKSymbolAltThreeSelector       KNoCJKSymbolAlternativesSelectorConstants = 3
	KCJKSymbolAltTwoSelector         KNoCJKSymbolAlternativesSelectorConstants = 2
	KNoCJKSymbolAlternativesSelector KNoCJKSymbolAlternativesSelectorConstants = 0
)

func (e KNoCJKSymbolAlternativesSelectorConstants) String() string {
	switch e {
	case KCJKSymbolAltFiveSelector:
		return "KCJKSymbolAltFiveSelector"
	case KCJKSymbolAltFourSelector:
		return "KCJKSymbolAltFourSelector"
	case KCJKSymbolAltOneSelector:
		return "KCJKSymbolAltOneSelector"
	case KCJKSymbolAltThreeSelector:
		return "KCJKSymbolAltThreeSelector"
	case KCJKSymbolAltTwoSelector:
		return "KCJKSymbolAltTwoSelector"
	case KNoCJKSymbolAlternativesSelector:
		return "KNoCJKSymbolAlternativesSelector"
	default:
		return fmt.Sprintf("KNoCJKSymbolAlternativesSelectorConstants(%d)", e)
	}
}

type KNoFractionsSelectorConstants uint32

const (
	KDiagonalFractionsSelector KNoFractionsSelectorConstants = 2
	KNoFractionsSelector       KNoFractionsSelectorConstants = 0
	KVerticalFractionsSelector KNoFractionsSelectorConstants = 1
)

func (e KNoFractionsSelectorConstants) String() string {
	switch e {
	case KDiagonalFractionsSelector:
		return "KDiagonalFractionsSelector"
	case KNoFractionsSelector:
		return "KNoFractionsSelector"
	case KVerticalFractionsSelector:
		return "KVerticalFractionsSelector"
	default:
		return fmt.Sprintf("KNoFractionsSelectorConstants(%d)", e)
	}
}

type KNoIdeographicAlternativesSelectorConstants uint32

const (
	KIdeographicAltFiveSelector        KNoIdeographicAlternativesSelectorConstants = 5
	KIdeographicAltFourSelector        KNoIdeographicAlternativesSelectorConstants = 4
	KIdeographicAltOneSelector         KNoIdeographicAlternativesSelectorConstants = 1
	KIdeographicAltThreeSelector       KNoIdeographicAlternativesSelectorConstants = 3
	KIdeographicAltTwoSelector         KNoIdeographicAlternativesSelectorConstants = 2
	KNoIdeographicAlternativesSelector KNoIdeographicAlternativesSelectorConstants = 0
)

func (e KNoIdeographicAlternativesSelectorConstants) String() string {
	switch e {
	case KIdeographicAltFiveSelector:
		return "KIdeographicAltFiveSelector"
	case KIdeographicAltFourSelector:
		return "KIdeographicAltFourSelector"
	case KIdeographicAltOneSelector:
		return "KIdeographicAltOneSelector"
	case KIdeographicAltThreeSelector:
		return "KIdeographicAltThreeSelector"
	case KIdeographicAltTwoSelector:
		return "KIdeographicAltTwoSelector"
	case KNoIdeographicAlternativesSelector:
		return "KNoIdeographicAlternativesSelector"
	default:
		return fmt.Sprintf("KNoIdeographicAlternativesSelectorConstants(%d)", e)
	}
}

type KNoOrnamentsSelectorConstants uint32

const (
	KDecorativeBordersSelector    KNoOrnamentsSelectorConstants = 4
	KDingbatsSelector             KNoOrnamentsSelectorConstants = 1
	KFleuronsSelector             KNoOrnamentsSelectorConstants = 3
	KInternationalSymbolsSelector KNoOrnamentsSelectorConstants = 5
	KMathSymbolsSelector          KNoOrnamentsSelectorConstants = 6
	KNoOrnamentsSelector          KNoOrnamentsSelectorConstants = 0
	KPiCharactersSelector         KNoOrnamentsSelectorConstants = 2
)

func (e KNoOrnamentsSelectorConstants) String() string {
	switch e {
	case KDecorativeBordersSelector:
		return "KDecorativeBordersSelector"
	case KDingbatsSelector:
		return "KDingbatsSelector"
	case KFleuronsSelector:
		return "KFleuronsSelector"
	case KInternationalSymbolsSelector:
		return "KInternationalSymbolsSelector"
	case KMathSymbolsSelector:
		return "KMathSymbolsSelector"
	case KNoOrnamentsSelector:
		return "KNoOrnamentsSelector"
	case KPiCharactersSelector:
		return "KPiCharactersSelector"
	default:
		return fmt.Sprintf("KNoOrnamentsSelectorConstants(%d)", e)
	}
}

type KNoRubyKanaSelectorConstants uint32

const (
	KNoRubyKanaSelector  KNoRubyKanaSelectorConstants = 0
	KRubyKanaOffSelector KNoRubyKanaSelectorConstants = 3
	KRubyKanaOnSelector  KNoRubyKanaSelectorConstants = 2
	KRubyKanaSelector    KNoRubyKanaSelectorConstants = 1
)

func (e KNoRubyKanaSelectorConstants) String() string {
	switch e {
	case KNoRubyKanaSelector:
		return "KNoRubyKanaSelector"
	case KRubyKanaOffSelector:
		return "KRubyKanaOffSelector"
	case KRubyKanaOnSelector:
		return "KRubyKanaOnSelector"
	case KRubyKanaSelector:
		return "KRubyKanaSelector"
	default:
		return fmt.Sprintf("KNoRubyKanaSelectorConstants(%d)", e)
	}
}

type KNoStyleOptionsSelectorConstants uint32

const (
	KDisplayTextSelector     KNoStyleOptionsSelectorConstants = 1
	KEngravedTextSelector    KNoStyleOptionsSelectorConstants = 2
	KIlluminatedCapsSelector KNoStyleOptionsSelectorConstants = 3
	KNoStyleOptionsSelector  KNoStyleOptionsSelectorConstants = 0
	KTallCapsSelector        KNoStyleOptionsSelectorConstants = 5
	KTitlingCapsSelector     KNoStyleOptionsSelectorConstants = 4
)

func (e KNoStyleOptionsSelectorConstants) String() string {
	switch e {
	case KDisplayTextSelector:
		return "KDisplayTextSelector"
	case KEngravedTextSelector:
		return "KEngravedTextSelector"
	case KIlluminatedCapsSelector:
		return "KIlluminatedCapsSelector"
	case KNoStyleOptionsSelector:
		return "KNoStyleOptionsSelector"
	case KTallCapsSelector:
		return "KTallCapsSelector"
	case KTitlingCapsSelector:
		return "KTitlingCapsSelector"
	default:
		return fmt.Sprintf("KNoStyleOptionsSelectorConstants(%d)", e)
	}
}

type KNoStylisticAlternatesSelectorConstants uint32

const (
	KNoStylisticAlternatesSelector    KNoStylisticAlternatesSelectorConstants = 0
	KStylisticAltEightOffSelector     KNoStylisticAlternatesSelectorConstants = 17
	KStylisticAltEightOnSelector      KNoStylisticAlternatesSelectorConstants = 16
	KStylisticAltEighteenOffSelector  KNoStylisticAlternatesSelectorConstants = 37
	KStylisticAltEighteenOnSelector   KNoStylisticAlternatesSelectorConstants = 36
	KStylisticAltElevenOffSelector    KNoStylisticAlternatesSelectorConstants = 23
	KStylisticAltElevenOnSelector     KNoStylisticAlternatesSelectorConstants = 22
	KStylisticAltFifteenOffSelector   KNoStylisticAlternatesSelectorConstants = 31
	KStylisticAltFifteenOnSelector    KNoStylisticAlternatesSelectorConstants = 30
	KStylisticAltFiveOffSelector      KNoStylisticAlternatesSelectorConstants = 11
	KStylisticAltFiveOnSelector       KNoStylisticAlternatesSelectorConstants = 10
	KStylisticAltFourOffSelector      KNoStylisticAlternatesSelectorConstants = 9
	KStylisticAltFourOnSelector       KNoStylisticAlternatesSelectorConstants = 8
	KStylisticAltFourteenOffSelector  KNoStylisticAlternatesSelectorConstants = 29
	KStylisticAltFourteenOnSelector   KNoStylisticAlternatesSelectorConstants = 28
	KStylisticAltNineOffSelector      KNoStylisticAlternatesSelectorConstants = 19
	KStylisticAltNineOnSelector       KNoStylisticAlternatesSelectorConstants = 18
	KStylisticAltNineteenOffSelector  KNoStylisticAlternatesSelectorConstants = 39
	KStylisticAltNineteenOnSelector   KNoStylisticAlternatesSelectorConstants = 38
	KStylisticAltOneOffSelector       KNoStylisticAlternatesSelectorConstants = 3
	KStylisticAltOneOnSelector        KNoStylisticAlternatesSelectorConstants = 2
	KStylisticAltSevenOffSelector     KNoStylisticAlternatesSelectorConstants = 15
	KStylisticAltSevenOnSelector      KNoStylisticAlternatesSelectorConstants = 14
	KStylisticAltSeventeenOffSelector KNoStylisticAlternatesSelectorConstants = 35
	KStylisticAltSeventeenOnSelector  KNoStylisticAlternatesSelectorConstants = 34
	KStylisticAltSixOffSelector       KNoStylisticAlternatesSelectorConstants = 13
	KStylisticAltSixOnSelector        KNoStylisticAlternatesSelectorConstants = 12
	KStylisticAltSixteenOffSelector   KNoStylisticAlternatesSelectorConstants = 33
	KStylisticAltSixteenOnSelector    KNoStylisticAlternatesSelectorConstants = 32
	KStylisticAltTenOffSelector       KNoStylisticAlternatesSelectorConstants = 21
	KStylisticAltTenOnSelector        KNoStylisticAlternatesSelectorConstants = 20
	KStylisticAltThirteenOffSelector  KNoStylisticAlternatesSelectorConstants = 27
	KStylisticAltThirteenOnSelector   KNoStylisticAlternatesSelectorConstants = 26
	KStylisticAltThreeOffSelector     KNoStylisticAlternatesSelectorConstants = 7
	KStylisticAltThreeOnSelector      KNoStylisticAlternatesSelectorConstants = 6
	KStylisticAltTwelveOffSelector    KNoStylisticAlternatesSelectorConstants = 25
	KStylisticAltTwelveOnSelector     KNoStylisticAlternatesSelectorConstants = 24
	KStylisticAltTwentyOffSelector    KNoStylisticAlternatesSelectorConstants = 41
	KStylisticAltTwentyOnSelector     KNoStylisticAlternatesSelectorConstants = 40
	KStylisticAltTwoOffSelector       KNoStylisticAlternatesSelectorConstants = 5
	KStylisticAltTwoOnSelector        KNoStylisticAlternatesSelectorConstants = 4
)

func (e KNoStylisticAlternatesSelectorConstants) String() string {
	switch e {
	case KNoStylisticAlternatesSelector:
		return "KNoStylisticAlternatesSelector"
	case KStylisticAltEightOffSelector:
		return "KStylisticAltEightOffSelector"
	case KStylisticAltEightOnSelector:
		return "KStylisticAltEightOnSelector"
	case KStylisticAltEighteenOffSelector:
		return "KStylisticAltEighteenOffSelector"
	case KStylisticAltEighteenOnSelector:
		return "KStylisticAltEighteenOnSelector"
	case KStylisticAltElevenOffSelector:
		return "KStylisticAltElevenOffSelector"
	case KStylisticAltElevenOnSelector:
		return "KStylisticAltElevenOnSelector"
	case KStylisticAltFifteenOffSelector:
		return "KStylisticAltFifteenOffSelector"
	case KStylisticAltFifteenOnSelector:
		return "KStylisticAltFifteenOnSelector"
	case KStylisticAltFiveOffSelector:
		return "KStylisticAltFiveOffSelector"
	case KStylisticAltFiveOnSelector:
		return "KStylisticAltFiveOnSelector"
	case KStylisticAltFourOffSelector:
		return "KStylisticAltFourOffSelector"
	case KStylisticAltFourOnSelector:
		return "KStylisticAltFourOnSelector"
	case KStylisticAltFourteenOffSelector:
		return "KStylisticAltFourteenOffSelector"
	case KStylisticAltFourteenOnSelector:
		return "KStylisticAltFourteenOnSelector"
	case KStylisticAltNineOffSelector:
		return "KStylisticAltNineOffSelector"
	case KStylisticAltNineOnSelector:
		return "KStylisticAltNineOnSelector"
	case KStylisticAltNineteenOffSelector:
		return "KStylisticAltNineteenOffSelector"
	case KStylisticAltNineteenOnSelector:
		return "KStylisticAltNineteenOnSelector"
	case KStylisticAltOneOffSelector:
		return "KStylisticAltOneOffSelector"
	case KStylisticAltOneOnSelector:
		return "KStylisticAltOneOnSelector"
	case KStylisticAltSevenOffSelector:
		return "KStylisticAltSevenOffSelector"
	case KStylisticAltSevenOnSelector:
		return "KStylisticAltSevenOnSelector"
	case KStylisticAltSeventeenOffSelector:
		return "KStylisticAltSeventeenOffSelector"
	case KStylisticAltSeventeenOnSelector:
		return "KStylisticAltSeventeenOnSelector"
	case KStylisticAltSixOffSelector:
		return "KStylisticAltSixOffSelector"
	case KStylisticAltSixOnSelector:
		return "KStylisticAltSixOnSelector"
	case KStylisticAltSixteenOffSelector:
		return "KStylisticAltSixteenOffSelector"
	case KStylisticAltSixteenOnSelector:
		return "KStylisticAltSixteenOnSelector"
	case KStylisticAltTenOffSelector:
		return "KStylisticAltTenOffSelector"
	case KStylisticAltTenOnSelector:
		return "KStylisticAltTenOnSelector"
	case KStylisticAltThirteenOffSelector:
		return "KStylisticAltThirteenOffSelector"
	case KStylisticAltThirteenOnSelector:
		return "KStylisticAltThirteenOnSelector"
	case KStylisticAltThreeOffSelector:
		return "KStylisticAltThreeOffSelector"
	case KStylisticAltThreeOnSelector:
		return "KStylisticAltThreeOnSelector"
	case KStylisticAltTwelveOffSelector:
		return "KStylisticAltTwelveOffSelector"
	case KStylisticAltTwelveOnSelector:
		return "KStylisticAltTwelveOnSelector"
	case KStylisticAltTwentyOffSelector:
		return "KStylisticAltTwentyOffSelector"
	case KStylisticAltTwentyOnSelector:
		return "KStylisticAltTwentyOnSelector"
	case KStylisticAltTwoOffSelector:
		return "KStylisticAltTwoOffSelector"
	case KStylisticAltTwoOnSelector:
		return "KStylisticAltTwoOnSelector"
	default:
		return fmt.Sprintf("KNoStylisticAlternatesSelectorConstants(%d)", e)
	}
}

type KNoTransliterationSelectorConstants uint32

const (
	KHanjaToHangulAltOneSelector    KNoTransliterationSelectorConstants = 7
	KHanjaToHangulAltThreeSelector  KNoTransliterationSelectorConstants = 9
	KHanjaToHangulAltTwoSelector    KNoTransliterationSelectorConstants = 8
	KHanjaToHangulSelector          KNoTransliterationSelectorConstants = 1
	KHiraganaToKatakanaSelector     KNoTransliterationSelectorConstants = 2
	KKanaToRomanizationSelector     KNoTransliterationSelectorConstants = 4
	KKatakanaToHiraganaSelector     KNoTransliterationSelectorConstants = 3
	KNoTransliterationSelector      KNoTransliterationSelectorConstants = 0
	KRomanizationToHiraganaSelector KNoTransliterationSelectorConstants = 5
	KRomanizationToKatakanaSelector KNoTransliterationSelectorConstants = 6
)

func (e KNoTransliterationSelectorConstants) String() string {
	switch e {
	case KHanjaToHangulAltOneSelector:
		return "KHanjaToHangulAltOneSelector"
	case KHanjaToHangulAltThreeSelector:
		return "KHanjaToHangulAltThreeSelector"
	case KHanjaToHangulAltTwoSelector:
		return "KHanjaToHangulAltTwoSelector"
	case KHanjaToHangulSelector:
		return "KHanjaToHangulSelector"
	case KHiraganaToKatakanaSelector:
		return "KHiraganaToKatakanaSelector"
	case KKanaToRomanizationSelector:
		return "KKanaToRomanizationSelector"
	case KKatakanaToHiraganaSelector:
		return "KKatakanaToHiraganaSelector"
	case KNoTransliterationSelector:
		return "KNoTransliterationSelector"
	case KRomanizationToHiraganaSelector:
		return "KRomanizationToHiraganaSelector"
	case KRomanizationToKatakanaSelector:
		return "KRomanizationToKatakanaSelector"
	default:
		return fmt.Sprintf("KNoTransliterationSelectorConstants(%d)", e)
	}
}

type KNormalPositionSelectorConstants uint32

const (
	KInferiorsSelector           KNormalPositionSelectorConstants = 2
	KNormalPositionSelector      KNormalPositionSelectorConstants = 0
	KOrdinalsSelector            KNormalPositionSelectorConstants = 3
	KScientificInferiorsSelector KNormalPositionSelectorConstants = 4
	KSuperiorsSelector           KNormalPositionSelectorConstants = 1
)

func (e KNormalPositionSelectorConstants) String() string {
	switch e {
	case KInferiorsSelector:
		return "KInferiorsSelector"
	case KNormalPositionSelector:
		return "KNormalPositionSelector"
	case KOrdinalsSelector:
		return "KOrdinalsSelector"
	case KScientificInferiorsSelector:
		return "KScientificInferiorsSelector"
	case KSuperiorsSelector:
		return "KSuperiorsSelector"
	default:
		return fmt.Sprintf("KNormalPositionSelectorConstants(%d)", e)
	}
}

type KOPBD uint32

const (
	KOPBDControlPointFormat KOPBD = 1
	KOPBDCurrentVersion     KOPBD = 0x10000
	KOPBDDistanceFormat     KOPBD = 0
	KOPBDTag                KOPBD = 0x6f706264
)

func (e KOPBD) String() string {
	switch e {
	case KOPBDControlPointFormat:
		return "KOPBDControlPointFormat"
	case KOPBDCurrentVersion:
		return "KOPBDCurrentVersion"
	case KOPBDDistanceFormat:
		return "KOPBDDistanceFormat"
	case KOPBDTag:
		return "KOPBDTag"
	default:
		return fmt.Sprintf("KOPBD(%d)", e)
	}
}

type KPROPLDirectionClassConstants uint32

const (
	KPROPALDirectionClass    KPROPLDirectionClassConstants = 2
	KPROPANDirectionClass    KPROPLDirectionClassConstants = 6
	KPROPBNDirectionClass    KPROPLDirectionClassConstants = 19
	KPROPCSDirectionClass    KPROPLDirectionClassConstants = 7
	KPROPENDirectionClass    KPROPLDirectionClassConstants = 3
	KPROPESDirectionClass    KPROPLDirectionClassConstants = 4
	KPROPETDirectionClass    KPROPLDirectionClassConstants = 5
	KPROPLDirectionClass     KPROPLDirectionClassConstants = 0
	KPROPLREDirectionClass   KPROPLDirectionClassConstants = 13
	KPROPLRODirectionClass   KPROPLDirectionClassConstants = 14
	KPROPNSMDirectionClass   KPROPLDirectionClassConstants = 18
	KPROPNumDirectionClasses KPROPLDirectionClassConstants = 20
	KPROPONDirectionClass    KPROPLDirectionClassConstants = 11
	KPROPPDFDirectionClass   KPROPLDirectionClassConstants = 17
	KPROPPSDirectionClass    KPROPLDirectionClassConstants = 8
	KPROPRDirectionClass     KPROPLDirectionClassConstants = 1
	KPROPRLEDirectionClass   KPROPLDirectionClassConstants = 15
	KPROPRLODirectionClass   KPROPLDirectionClassConstants = 16
	KPROPSDirectionClass     KPROPLDirectionClassConstants = 9
	KPROPSENDirectionClass   KPROPLDirectionClassConstants = 12
	KPROPWSDirectionClass    KPROPLDirectionClassConstants = 10
)

func (e KPROPLDirectionClassConstants) String() string {
	switch e {
	case KPROPALDirectionClass:
		return "KPROPALDirectionClass"
	case KPROPANDirectionClass:
		return "KPROPANDirectionClass"
	case KPROPBNDirectionClass:
		return "KPROPBNDirectionClass"
	case KPROPCSDirectionClass:
		return "KPROPCSDirectionClass"
	case KPROPENDirectionClass:
		return "KPROPENDirectionClass"
	case KPROPESDirectionClass:
		return "KPROPESDirectionClass"
	case KPROPETDirectionClass:
		return "KPROPETDirectionClass"
	case KPROPLDirectionClass:
		return "KPROPLDirectionClass"
	case KPROPLREDirectionClass:
		return "KPROPLREDirectionClass"
	case KPROPLRODirectionClass:
		return "KPROPLRODirectionClass"
	case KPROPNSMDirectionClass:
		return "KPROPNSMDirectionClass"
	case KPROPNumDirectionClasses:
		return "KPROPNumDirectionClasses"
	case KPROPONDirectionClass:
		return "KPROPONDirectionClass"
	case KPROPPDFDirectionClass:
		return "KPROPPDFDirectionClass"
	case KPROPPSDirectionClass:
		return "KPROPPSDirectionClass"
	case KPROPRDirectionClass:
		return "KPROPRDirectionClass"
	case KPROPRLEDirectionClass:
		return "KPROPRLEDirectionClass"
	case KPROPRLODirectionClass:
		return "KPROPRLODirectionClass"
	case KPROPSDirectionClass:
		return "KPROPSDirectionClass"
	case KPROPSENDirectionClass:
		return "KPROPSENDirectionClass"
	case KPROPWSDirectionClass:
		return "KPROPWSDirectionClass"
	default:
		return fmt.Sprintf("KPROPLDirectionClassConstants(%d)", e)
	}
}

type KPROPTagConstants uint32

const (
	KPROPCanHangLTMask    KPROPTagConstants = 0x4000
	KPROPCanHangRBMask    KPROPTagConstants = 0x2000
	KPROPCurrentVersion   KPROPTagConstants = 0x30000
	KPROPDirectionMask    KPROPTagConstants = 0x1f
	KPROPIsFloaterMask    KPROPTagConstants = 0x8000
	KPROPPairOffsetMask   KPROPTagConstants = 0xf00
	KPROPPairOffsetShift  KPROPTagConstants = 8
	KPROPPairOffsetSign   KPROPTagConstants = 7
	KPROPRightConnectMask KPROPTagConstants = 0x80
	KPROPTag              KPROPTagConstants = 0x70726f70
	KPROPUseRLPairMask    KPROPTagConstants = 0x1000
	KPROPZeroReserved     KPROPTagConstants = 0x60
)

func (e KPROPTagConstants) String() string {
	switch e {
	case KPROPCanHangLTMask:
		return "KPROPCanHangLTMask"
	case KPROPCanHangRBMask:
		return "KPROPCanHangRBMask"
	case KPROPCurrentVersion:
		return "KPROPCurrentVersion"
	case KPROPDirectionMask:
		return "KPROPDirectionMask"
	case KPROPIsFloaterMask:
		return "KPROPIsFloaterMask"
	case KPROPPairOffsetMask:
		return "KPROPPairOffsetMask"
	case KPROPPairOffsetShift:
		return "KPROPPairOffsetShift"
	case KPROPPairOffsetSign:
		return "KPROPPairOffsetSign"
	case KPROPRightConnectMask:
		return "KPROPRightConnectMask"
	case KPROPTag:
		return "KPROPTag"
	case KPROPUseRLPairMask:
		return "KPROPUseRLPairMask"
	case KPROPZeroReserved:
		return "KPROPZeroReserved"
	default:
		return fmt.Sprintf("KPROPTagConstants(%d)", e)
	}
}

type KPreventOverlap uint32

const (
	KPreventOverlapOffSelector KPreventOverlap = 1
	KPreventOverlapOnSelector  KPreventOverlap = 0
)

func (e KPreventOverlap) String() string {
	switch e {
	case KPreventOverlapOffSelector:
		return "KPreventOverlapOffSelector"
	case KPreventOverlapOnSelector:
		return "KPreventOverlapOnSelector"
	default:
		return fmt.Sprintf("KPreventOverlap(%d)", e)
	}
}

type KProportionalTextSelectorConstants uint32

const (
	KAltHalfWidthTextSelector    KProportionalTextSelectorConstants = 6
	KAltProportionalTextSelector KProportionalTextSelectorConstants = 5
	KHalfWidthTextSelector       KProportionalTextSelectorConstants = 2
	KMonospacedTextSelector      KProportionalTextSelectorConstants = 1
	KProportionalTextSelector    KProportionalTextSelectorConstants = 0
	KQuarterWidthTextSelector    KProportionalTextSelectorConstants = 4
	KThirdWidthTextSelector      KProportionalTextSelectorConstants = 3
)

func (e KProportionalTextSelectorConstants) String() string {
	switch e {
	case KAltHalfWidthTextSelector:
		return "KAltHalfWidthTextSelector"
	case KAltProportionalTextSelector:
		return "KAltProportionalTextSelector"
	case KHalfWidthTextSelector:
		return "KHalfWidthTextSelector"
	case KMonospacedTextSelector:
		return "KMonospacedTextSelector"
	case KProportionalTextSelector:
		return "KProportionalTextSelector"
	case KQuarterWidthTextSelector:
		return "KQuarterWidthTextSelector"
	case KThirdWidthTextSelector:
		return "KThirdWidthTextSelector"
	default:
		return fmt.Sprintf("KProportionalTextSelectorConstants(%d)", e)
	}
}

type KRequiredLigaturesOnSelectorConstants uint32

const (
	KAbbrevSquaredLigaturesOffSelector KRequiredLigaturesOnSelectorConstants = 15
	KAbbrevSquaredLigaturesOnSelector  KRequiredLigaturesOnSelectorConstants = 14
	KCommonLigaturesOffSelector        KRequiredLigaturesOnSelectorConstants = 3
	KCommonLigaturesOnSelector         KRequiredLigaturesOnSelectorConstants = 2
	KContextualLigaturesOffSelector    KRequiredLigaturesOnSelectorConstants = 19
	KContextualLigaturesOnSelector     KRequiredLigaturesOnSelectorConstants = 18
	KDiphthongLigaturesOffSelector     KRequiredLigaturesOnSelectorConstants = 11
	KDiphthongLigaturesOnSelector      KRequiredLigaturesOnSelectorConstants = 10
	KHistoricalLigaturesOffSelector    KRequiredLigaturesOnSelectorConstants = 21
	KHistoricalLigaturesOnSelector     KRequiredLigaturesOnSelectorConstants = 20
	KLogosOffSelector                  KRequiredLigaturesOnSelectorConstants = 7
	KLogosOnSelector                   KRequiredLigaturesOnSelectorConstants = 6
	KRareLigaturesOffSelector          KRequiredLigaturesOnSelectorConstants = 5
	KRareLigaturesOnSelector           KRequiredLigaturesOnSelectorConstants = 4
	KRebusPicturesOffSelector          KRequiredLigaturesOnSelectorConstants = 9
	KRebusPicturesOnSelector           KRequiredLigaturesOnSelectorConstants = 8
	KRequiredLigaturesOffSelector      KRequiredLigaturesOnSelectorConstants = 1
	KRequiredLigaturesOnSelector       KRequiredLigaturesOnSelectorConstants = 0
	KSquaredLigaturesOffSelector       KRequiredLigaturesOnSelectorConstants = 13
	KSquaredLigaturesOnSelector        KRequiredLigaturesOnSelectorConstants = 12
	KSymbolLigaturesOffSelector        KRequiredLigaturesOnSelectorConstants = 17
	KSymbolLigaturesOnSelector         KRequiredLigaturesOnSelectorConstants = 16
)

func (e KRequiredLigaturesOnSelectorConstants) String() string {
	switch e {
	case KAbbrevSquaredLigaturesOffSelector:
		return "KAbbrevSquaredLigaturesOffSelector"
	case KAbbrevSquaredLigaturesOnSelector:
		return "KAbbrevSquaredLigaturesOnSelector"
	case KCommonLigaturesOffSelector:
		return "KCommonLigaturesOffSelector"
	case KCommonLigaturesOnSelector:
		return "KCommonLigaturesOnSelector"
	case KContextualLigaturesOffSelector:
		return "KContextualLigaturesOffSelector"
	case KContextualLigaturesOnSelector:
		return "KContextualLigaturesOnSelector"
	case KDiphthongLigaturesOffSelector:
		return "KDiphthongLigaturesOffSelector"
	case KDiphthongLigaturesOnSelector:
		return "KDiphthongLigaturesOnSelector"
	case KHistoricalLigaturesOffSelector:
		return "KHistoricalLigaturesOffSelector"
	case KHistoricalLigaturesOnSelector:
		return "KHistoricalLigaturesOnSelector"
	case KLogosOffSelector:
		return "KLogosOffSelector"
	case KLogosOnSelector:
		return "KLogosOnSelector"
	case KRareLigaturesOffSelector:
		return "KRareLigaturesOffSelector"
	case KRareLigaturesOnSelector:
		return "KRareLigaturesOnSelector"
	case KRebusPicturesOffSelector:
		return "KRebusPicturesOffSelector"
	case KRebusPicturesOnSelector:
		return "KRebusPicturesOnSelector"
	case KRequiredLigaturesOffSelector:
		return "KRequiredLigaturesOffSelector"
	case KRequiredLigaturesOnSelector:
		return "KRequiredLigaturesOnSelector"
	case KSquaredLigaturesOffSelector:
		return "KSquaredLigaturesOffSelector"
	case KSquaredLigaturesOnSelector:
		return "KSquaredLigaturesOnSelector"
	case KSymbolLigaturesOffSelector:
		return "KSymbolLigaturesOffSelector"
	case KSymbolLigaturesOnSelector:
		return "KSymbolLigaturesOnSelector"
	default:
		return fmt.Sprintf("KRequiredLigaturesOnSelectorConstants(%d)", e)
	}
}

type KSFNTLookup uint32

const (
	KSFNTLookupSegmentArray  KSFNTLookup = 4
	KSFNTLookupSegmentSingle KSFNTLookup = 2
	KSFNTLookupSimpleArray   KSFNTLookup = 0
	KSFNTLookupSingleTable   KSFNTLookup = 6
	KSFNTLookupTrimmedArray  KSFNTLookup = 8
	KSFNTLookupVector        KSFNTLookup = 10
)

func (e KSFNTLookup) String() string {
	switch e {
	case KSFNTLookupSegmentArray:
		return "KSFNTLookupSegmentArray"
	case KSFNTLookupSegmentSingle:
		return "KSFNTLookupSegmentSingle"
	case KSFNTLookupSimpleArray:
		return "KSFNTLookupSimpleArray"
	case KSFNTLookupSingleTable:
		return "KSFNTLookupSingleTable"
	case KSFNTLookupTrimmedArray:
		return "KSFNTLookupTrimmedArray"
	case KSFNTLookupVector:
		return "KSFNTLookupVector"
	default:
		return fmt.Sprintf("KSFNTLookup(%d)", e)
	}
}

type KST uint32

const (
	KSTClassDeletedGlyph KST = 2
	KSTClassEndOfLine    KST = 3
	KSTClassEndOfText    KST = 0
	KSTClassOutOfBounds  KST = 1
	KSTLigActionMask     KST = 0x3fff
	KSTMarkEnd           KST = 0x2000
	KSTNoAdvance         KST = 0x4000
	KSTRearrVerbMask     KST = 0xf
	KSTSetMark           KST = 0x8000
)

func (e KST) String() string {
	switch e {
	case KSTClassDeletedGlyph:
		return "KSTClassDeletedGlyph"
	case KSTClassEndOfLine:
		return "KSTClassEndOfLine"
	case KSTClassEndOfText:
		return "KSTClassEndOfText"
	case KSTClassOutOfBounds:
		return "KSTClassOutOfBounds"
	case KSTLigActionMask:
		return "KSTLigActionMask"
	case KSTMarkEnd:
		return "KSTMarkEnd"
	case KSTNoAdvance:
		return "KSTNoAdvance"
	case KSTRearrVerbMask:
		return "KSTRearrVerbMask"
	case KSTSetMark:
		return "KSTSetMark"
	default:
		return fmt.Sprintf("KST(%d)", e)
	}
}

type KSTKCrossStreamResetConstants uint32

const (
	KSTKCrossStreamReset KSTKCrossStreamResetConstants = 0x2000
)

func (e KSTKCrossStreamResetConstants) String() string {
	switch e {
	case KSTKCrossStreamReset:
		return "KSTKCrossStreamReset"
	default:
		return fmt.Sprintf("KSTKCrossStreamResetConstants(%d)", e)
	}
}

type KSTXHasLigActionConstants uint32

const (
	KSTXHasLigAction KSTXHasLigActionConstants = 0x2000
)

func (e KSTXHasLigActionConstants) String() string {
	switch e {
	case KSTXHasLigAction:
		return "KSTXHasLigAction"
	default:
		return fmt.Sprintf("KSTXHasLigActionConstants(%d)", e)
	}
}

type KShowDiacriticsSelectorConstants uint32

const (
	KDecomposeDiacriticsSelector KShowDiacriticsSelectorConstants = 2
	KHideDiacriticsSelector      KShowDiacriticsSelectorConstants = 1
	KShowDiacriticsSelector      KShowDiacriticsSelectorConstants = 0
)

func (e KShowDiacriticsSelectorConstants) String() string {
	switch e {
	case KDecomposeDiacriticsSelector:
		return "KDecomposeDiacriticsSelector"
	case KHideDiacriticsSelector:
		return "KHideDiacriticsSelector"
	case KShowDiacriticsSelector:
		return "KShowDiacriticsSelector"
	default:
		return fmt.Sprintf("KShowDiacriticsSelectorConstants(%d)", e)
	}
}

type KSubstituteVerticalForms uint32

const (
	KSubstituteVerticalFormsOffSelector KSubstituteVerticalForms = 1
	KSubstituteVerticalFormsOnSelector  KSubstituteVerticalForms = 0
)

func (e KSubstituteVerticalForms) String() string {
	switch e {
	case KSubstituteVerticalFormsOffSelector:
		return "KSubstituteVerticalFormsOffSelector"
	case KSubstituteVerticalFormsOnSelector:
		return "KSubstituteVerticalFormsOnSelector"
	default:
		return fmt.Sprintf("KSubstituteVerticalForms(%d)", e)
	}
}

type KTRAK uint32

const (
	KTRAKCurrentVersion KTRAK = 0x10000
	KTRAKTag            KTRAK = 0x7472616b
	KTRAKUniformFormat  KTRAK = 0
)

func (e KTRAK) String() string {
	switch e {
	case KTRAKCurrentVersion:
		return "KTRAKCurrentVersion"
	case KTRAKTag:
		return "KTRAKTag"
	case KTRAKUniformFormat:
		return "KTRAKUniformFormat"
	default:
		return fmt.Sprintf("KTRAK(%d)", e)
	}
}

type KTraditionalCharactersSelectorConstants uint32

const (
	KExpertCharactersSelector           KTraditionalCharactersSelectorConstants = 10
	KHojoCharactersSelector             KTraditionalCharactersSelectorConstants = 12
	KJIS1978CharactersSelector          KTraditionalCharactersSelectorConstants = 2
	KJIS1983CharactersSelector          KTraditionalCharactersSelectorConstants = 3
	KJIS1990CharactersSelector          KTraditionalCharactersSelectorConstants = 4
	KJIS2004CharactersSelector          KTraditionalCharactersSelectorConstants = 11
	KNLCCharactersSelector              KTraditionalCharactersSelectorConstants = 13
	KSimplifiedCharactersSelector       KTraditionalCharactersSelectorConstants = 1
	KTraditionalAltFiveSelector         KTraditionalCharactersSelectorConstants = 9
	KTraditionalAltFourSelector         KTraditionalCharactersSelectorConstants = 8
	KTraditionalAltOneSelector          KTraditionalCharactersSelectorConstants = 5
	KTraditionalAltThreeSelector        KTraditionalCharactersSelectorConstants = 7
	KTraditionalAltTwoSelector          KTraditionalCharactersSelectorConstants = 6
	KTraditionalCharactersSelector      KTraditionalCharactersSelectorConstants = 0
	KTraditionalNamesCharactersSelector KTraditionalCharactersSelectorConstants = 14
)

func (e KTraditionalCharactersSelectorConstants) String() string {
	switch e {
	case KExpertCharactersSelector:
		return "KExpertCharactersSelector"
	case KHojoCharactersSelector:
		return "KHojoCharactersSelector"
	case KJIS1978CharactersSelector:
		return "KJIS1978CharactersSelector"
	case KJIS1983CharactersSelector:
		return "KJIS1983CharactersSelector"
	case KJIS1990CharactersSelector:
		return "KJIS1990CharactersSelector"
	case KJIS2004CharactersSelector:
		return "KJIS2004CharactersSelector"
	case KNLCCharactersSelector:
		return "KNLCCharactersSelector"
	case KSimplifiedCharactersSelector:
		return "KSimplifiedCharactersSelector"
	case KTraditionalAltFiveSelector:
		return "KTraditionalAltFiveSelector"
	case KTraditionalAltFourSelector:
		return "KTraditionalAltFourSelector"
	case KTraditionalAltOneSelector:
		return "KTraditionalAltOneSelector"
	case KTraditionalAltThreeSelector:
		return "KTraditionalAltThreeSelector"
	case KTraditionalAltTwoSelector:
		return "KTraditionalAltTwoSelector"
	case KTraditionalCharactersSelector:
		return "KTraditionalCharactersSelector"
	case KTraditionalNamesCharactersSelector:
		return "KTraditionalNamesCharactersSelector"
	default:
		return fmt.Sprintf("KTraditionalCharactersSelectorConstants(%d)", e)
	}
}

type KUnconnectedSelectorConstants uint32

const (
	KCursiveSelector            KUnconnectedSelectorConstants = 2
	KPartiallyConnectedSelector KUnconnectedSelectorConstants = 1
	KUnconnectedSelector        KUnconnectedSelectorConstants = 0
)

func (e KUnconnectedSelectorConstants) String() string {
	switch e {
	case KCursiveSelector:
		return "KCursiveSelector"
	case KPartiallyConnectedSelector:
		return "KPartiallyConnectedSelector"
	case KUnconnectedSelector:
		return "KUnconnectedSelector"
	default:
		return fmt.Sprintf("KUnconnectedSelectorConstants(%d)", e)
	}
}

type KUpperAndLowerCaseSelectorConstants uint32

const (
	KAllCapsSelector                 KUpperAndLowerCaseSelectorConstants = 1
	KAllLowerCaseSelector            KUpperAndLowerCaseSelectorConstants = 2
	KInitialCapsAndSmallCapsSelector KUpperAndLowerCaseSelectorConstants = 5
	KInitialCapsSelector             KUpperAndLowerCaseSelectorConstants = 4
	KSmallCapsSelector               KUpperAndLowerCaseSelectorConstants = 3
	KUpperAndLowerCaseSelector       KUpperAndLowerCaseSelectorConstants = 0
)

func (e KUpperAndLowerCaseSelectorConstants) String() string {
	switch e {
	case KAllCapsSelector:
		return "KAllCapsSelector"
	case KAllLowerCaseSelector:
		return "KAllLowerCaseSelector"
	case KInitialCapsAndSmallCapsSelector:
		return "KInitialCapsAndSmallCapsSelector"
	case KInitialCapsSelector:
		return "KInitialCapsSelector"
	case KSmallCapsSelector:
		return "KSmallCapsSelector"
	case KUpperAndLowerCaseSelector:
		return "KUpperAndLowerCaseSelector"
	default:
		return fmt.Sprintf("KUpperAndLowerCaseSelectorConstants(%d)", e)
	}
}

type KWordInitialSwashesOnSelectorConstants uint32

const (
	KLineFinalSwashesOffSelector   KWordInitialSwashesOnSelectorConstants = 7
	KLineFinalSwashesOnSelector    KWordInitialSwashesOnSelectorConstants = 6
	KLineInitialSwashesOffSelector KWordInitialSwashesOnSelectorConstants = 5
	KLineInitialSwashesOnSelector  KWordInitialSwashesOnSelectorConstants = 4
	KNonFinalSwashesOffSelector    KWordInitialSwashesOnSelectorConstants = 9
	KNonFinalSwashesOnSelector     KWordInitialSwashesOnSelectorConstants = 8
	KWordFinalSwashesOffSelector   KWordInitialSwashesOnSelectorConstants = 3
	KWordFinalSwashesOnSelector    KWordInitialSwashesOnSelectorConstants = 2
	KWordInitialSwashesOffSelector KWordInitialSwashesOnSelectorConstants = 1
	KWordInitialSwashesOnSelector  KWordInitialSwashesOnSelectorConstants = 0
)

func (e KWordInitialSwashesOnSelectorConstants) String() string {
	switch e {
	case KLineFinalSwashesOffSelector:
		return "KLineFinalSwashesOffSelector"
	case KLineFinalSwashesOnSelector:
		return "KLineFinalSwashesOnSelector"
	case KLineInitialSwashesOffSelector:
		return "KLineInitialSwashesOffSelector"
	case KLineInitialSwashesOnSelector:
		return "KLineInitialSwashesOnSelector"
	case KNonFinalSwashesOffSelector:
		return "KNonFinalSwashesOffSelector"
	case KNonFinalSwashesOnSelector:
		return "KNonFinalSwashesOnSelector"
	case KWordFinalSwashesOffSelector:
		return "KWordFinalSwashesOffSelector"
	case KWordFinalSwashesOnSelector:
		return "KWordFinalSwashesOnSelector"
	case KWordInitialSwashesOffSelector:
		return "KWordInitialSwashesOffSelector"
	case KWordInitialSwashesOnSelector:
		return "KWordInitialSwashesOnSelector"
	default:
		return fmt.Sprintf("KWordInitialSwashesOnSelectorConstants(%d)", e)
	}
}

type NameFontTableTagConstants uint32

const (
	NameFontTableTag NameFontTableTagConstants = 0x6e616d65
)

func (e NameFontTableTagConstants) String() string {
	switch e {
	case NameFontTableTag:
		return "NameFontTableTag"
	default:
		return fmt.Sprintf("NameFontTableTagConstants(%d)", e)
	}
}

type NonGlyphIDConstants uint32

const (
	NonGlyphID NonGlyphIDConstants = 65535
)

func (e NonGlyphIDConstants) String() string {
	switch e {
	case NonGlyphID:
		return "NonGlyphID"
	default:
		return fmt.Sprintf("NonGlyphIDConstants(%d)", e)
	}
}

type Os2FontTableTagConstants uint32

const (
	Os2FontTableTag Os2FontTableTagConstants = 0x4f532f32
)

func (e Os2FontTableTagConstants) String() string {
	switch e {
	case Os2FontTableTag:
		return "Os2FontTableTag"
	default:
		return fmt.Sprintf("Os2FontTableTagConstants(%d)", e)
	}
}

type SizeofSfntcmapencoding uint32

const (
	Sizeof_sfntCMapEncoding SizeofSfntcmapencoding = 8
)

func (e SizeofSfntcmapencoding) String() string {
	switch e {
	case Sizeof_sfntCMapEncoding:
		return "Sizeof_sfntCMapEncoding"
	default:
		return fmt.Sprintf("SizeofSfntcmapencoding(%d)", e)
	}
}

type SizeofSfntcmapextendedsubheader uint32

const (
	Sizeof_sfntCMapExtendedSubHeader SizeofSfntcmapextendedsubheader = 12
)

func (e SizeofSfntcmapextendedsubheader) String() string {
	switch e {
	case Sizeof_sfntCMapExtendedSubHeader:
		return "Sizeof_sfntCMapExtendedSubHeader"
	default:
		return fmt.Sprintf("SizeofSfntcmapextendedsubheader(%d)", e)
	}
}

type SizeofSfntcmapheader uint32

const (
	Sizeof_sfntCMapHeader SizeofSfntcmapheader = 4
)

func (e SizeofSfntcmapheader) String() string {
	switch e {
	case Sizeof_sfntCMapHeader:
		return "Sizeof_sfntCMapHeader"
	default:
		return fmt.Sprintf("SizeofSfntcmapheader(%d)", e)
	}
}

type SizeofSfntcmapsubheader uint32

const (
	Sizeof_sfntCMapSubHeader SizeofSfntcmapsubheader = 6
)

func (e SizeofSfntcmapsubheader) String() string {
	switch e {
	case Sizeof_sfntCMapSubHeader:
		return "Sizeof_sfntCMapSubHeader"
	default:
		return fmt.Sprintf("SizeofSfntcmapsubheader(%d)", e)
	}
}

type SizeofSfntdescriptorheader uint32

const (
	Sizeof_sfntDescriptorHeader SizeofSfntdescriptorheader = 8
)

func (e SizeofSfntdescriptorheader) String() string {
	switch e {
	case Sizeof_sfntDescriptorHeader:
		return "Sizeof_sfntDescriptorHeader"
	default:
		return fmt.Sprintf("SizeofSfntdescriptorheader(%d)", e)
	}
}

type SizeofSfntdirectory uint32

const (
	Sizeof_sfntDirectory SizeofSfntdirectory = 12
)

func (e SizeofSfntdirectory) String() string {
	switch e {
	case Sizeof_sfntDirectory:
		return "Sizeof_sfntDirectory"
	default:
		return fmt.Sprintf("SizeofSfntdirectory(%d)", e)
	}
}

type SizeofSfntinstance uint32

const (
	Sizeof_sfntInstance SizeofSfntinstance = 4
)

func (e SizeofSfntinstance) String() string {
	switch e {
	case Sizeof_sfntInstance:
		return "Sizeof_sfntInstance"
	default:
		return fmt.Sprintf("SizeofSfntinstance(%d)", e)
	}
}

type SizeofSfntnameheader uint32

const (
	Sizeof_sfntNameHeader SizeofSfntnameheader = 6
)

func (e SizeofSfntnameheader) String() string {
	switch e {
	case Sizeof_sfntNameHeader:
		return "Sizeof_sfntNameHeader"
	default:
		return fmt.Sprintf("SizeofSfntnameheader(%d)", e)
	}
}

type SizeofSfntnamerecord uint32

const (
	Sizeof_sfntNameRecord SizeofSfntnamerecord = 12
)

func (e SizeofSfntnamerecord) String() string {
	switch e {
	case Sizeof_sfntNameRecord:
		return "Sizeof_sfntNameRecord"
	default:
		return fmt.Sprintf("SizeofSfntnamerecord(%d)", e)
	}
}

type SizeofSfntvariationaxis uint32

const (
	Sizeof_sfntVariationAxis SizeofSfntvariationaxis = 20
)

func (e SizeofSfntvariationaxis) String() string {
	switch e {
	case Sizeof_sfntVariationAxis:
		return "Sizeof_sfntVariationAxis"
	default:
		return fmt.Sprintf("SizeofSfntvariationaxis(%d)", e)
	}
}

type SizeofSfntvariationheader uint32

const (
	Sizeof_sfntVariationHeader SizeofSfntvariationheader = 16
)

func (e SizeofSfntvariationheader) String() string {
	switch e {
	case Sizeof_sfntVariationHeader:
		return "Sizeof_sfntVariationHeader"
	default:
		return fmt.Sprintf("SizeofSfntvariationheader(%d)", e)
	}
}

type VariationFontTableTagConstants uint32

const (
	VariationFontTableTag VariationFontTableTagConstants = 0x66766172
)

func (e VariationFontTableTagConstants) String() string {
	switch e {
	case VariationFontTableTag:
		return "VariationFontTableTag"
	default:
		return fmt.Sprintf("VariationFontTableTagConstants(%d)", e)
	}
}
