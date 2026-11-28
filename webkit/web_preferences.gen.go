// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WebPreferences] class.
var (
	_WebPreferencesClass     WebPreferencesClass
	_WebPreferencesClassOnce sync.Once
)

func getWebPreferencesClass() WebPreferencesClass {
	_WebPreferencesClassOnce.Do(func() {
		_WebPreferencesClass = WebPreferencesClass{class: objc.GetClass("WebPreferences")}
	})
	return _WebPreferencesClass
}

// GetWebPreferencesClass returns the class object for WebPreferences.
func GetWebPreferencesClass() WebPreferencesClass {
	return getWebPreferencesClass()
}

type WebPreferencesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebPreferencesClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebPreferencesClass) Alloc() WebPreferences {
	rv := objc.Send[WebPreferences](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// WebPreferences encapsulates the preferences you can change per WebView
// object. These preferences include font, text encoding, and image settings.
// Normally a WebView object uses the standard preferences returned by the
// [standard()] class method. However, you can modify the preferences for
// individual WebView instances too. Use the [WebView.PreferencesIdentifier]
// WebView method to change a WebView object’s preferences, or to share
// preferences between WebView objects. Use the [WebPreferences.Autosaves]
// method to specify if the preferences object should be automatically saved
// to the user defaults database.
//
// # Overview
//
// WebPreferences also manages the font preferences for a web view. You can
// set custom font families for each of the primary web font styles (standard,
// serif, sans-serif, cursive, and fantasy) as well as their font sizes. The
// font size preferences alter the display font sizes in a certain way. If the
// HTML or CSS in the web view’s content specifies font sizes in a relative
// fashion (such as `font size=-1` in HTML or `font-medium` in CSS), the
// default font size settings (set by the font size methods prefaced with
// “default”) have an effect. They do not have an effect for font sizes
// specified absolutely. The values specified by the minimum font size
// settings (set by the font size methods prefaced with “minimum”)
// override all the HTML and CSS font size definitions, and so have an effect
// on the entirety of the content. The values specified by the minimum logical
// font size settings (set by the font size methods prefaced with
// “minimumLogical”) affect all relative font size declarations for HTML
// and CSS, but also override any CSS font size declarations in the content,
// whether they are relative or absolute.
//
// The font size for a web view is different than its logical font size. The
// minimum logical font size, for example, is the absolute minimum size at
// which the font will display onscreen. This is meant to be a functional
// boundary and not a style boundary. For example, the default value for a web
// view’s minimum logical font size is 9 points, because typical web content
// looks good in macOS at font sizes of 9 point and above. The constraint
// assures that web content will always look good in a web view. If you know
// that your content will look good only at 12 points or above, you should
// change the minimum font size to 12 points and leave the minimum logical
// font size alone. This will assure that your content will never display at
// sizes less than 12 points, but the functional font size boundary of the web
// view will remain at 9 points to prevent any chance of displaying
// unnecessarily small text.
//
// # Getting the Identifier
//
//   - [WebPreferences.Identifier]: The receiver’s identifier.
//
// # Saving Preferences to the User Defaults Database
//
//   - [WebPreferences.Autosaves]: A Boolean that indicates whether or not the receiver’s attributes are automatically stored in the user defaults database.
//   - [WebPreferences.SetAutosaves]
//
// # Enabling Java
//
//   - [WebPreferences.IsJavaEnabled]: A Boolean that indicates whether or not the web view allows Java.
//   - [WebPreferences.SetJavaEnabled]
//
// # Enabling JavaScript
//
//   - [WebPreferences.IsJavaScriptEnabled]: A Boolean that indicates whether or not the web view allows JavaScript.
//   - [WebPreferences.SetJavaScriptEnabled]
//   - [WebPreferences.JavaScriptCanOpenWindowsAutomatically]: A Boolean that indicates whether or not the web view allows JavaScript to open windows automatically.
//   - [WebPreferences.SetJavaScriptCanOpenWindowsAutomatically]
//
// # Enabling Plug-ins
//
//   - [WebPreferences.PlugInsEnabled]: A Boolean that indicates whether or not the web view allows plug-ins.
//   - [WebPreferences.SetPlugInsEnabled]
//
// # Enabling Style Sheets
//
//   - [WebPreferences.UserStyleSheetEnabled]: A Boolean that indicates whether or not user style sheets are enabled in the web view.
//   - [WebPreferences.SetUserStyleSheetEnabled]
//
// # Getting and Setting Fonts
//
//   - [WebPreferences.CursiveFontFamily]: The cursive font family of the web view.
//   - [WebPreferences.SetCursiveFontFamily]
//   - [WebPreferences.FantasyFontFamily]: The fantasy font family of the web view.
//   - [WebPreferences.SetFantasyFontFamily]
//   - [WebPreferences.FixedFontFamily]: The fixed font family of the web view.
//   - [WebPreferences.SetFixedFontFamily]
//   - [WebPreferences.SansSerifFontFamily]: The sans serif font family of the web view.
//   - [WebPreferences.SetSansSerifFontFamily]
//   - [WebPreferences.SerifFontFamily]: The serif font family of the web view.
//   - [WebPreferences.SetSerifFontFamily]
//   - [WebPreferences.StandardFontFamily]: The standard font family of the web view.
//   - [WebPreferences.SetStandardFontFamily]
//
// # Getting and Setting Font Sizes
//
//   - [WebPreferences.DefaultFixedFontSize]: The default fixed font size of the web view.
//   - [WebPreferences.SetDefaultFixedFontSize]
//   - [WebPreferences.DefaultFontSize]: The default font size of the web view.
//   - [WebPreferences.SetDefaultFontSize]
//   - [WebPreferences.MinimumFontSize]: The minimum font size of the web view.
//   - [WebPreferences.SetMinimumFontSize]
//   - [WebPreferences.MinimumLogicalFontSize]: The minimum logical font size of the web view.
//   - [WebPreferences.SetMinimumLogicalFontSize]
//
// # Getting and Setting Text Encoding
//
//   - [WebPreferences.DefaultTextEncodingName]: The default text encoding of the web view.
//   - [WebPreferences.SetDefaultTextEncodingName]
//
// # Getting and Setting Incremental Rendering
//
//   - [WebPreferences.SuppressesIncrementalRendering]: A Boolean that indicates whether incremental rendering should be suppressed.
//   - [WebPreferences.SetSuppressesIncrementalRendering]
//
// # Handling Images
//
//   - [WebPreferences.AllowsAnimatedImageLooping]: A Boolean that indicates whether or not the receiver allows animated images to loop.
//   - [WebPreferences.SetAllowsAnimatedImageLooping]
//   - [WebPreferences.AllowsAnimatedImages]: A Boolean that indicates whether or not the receiver allows animated images.
//   - [WebPreferences.SetAllowsAnimatedImages]
//   - [WebPreferences.LoadsImagesAutomatically]: A Boolean that indicates whether or not the web view allows images to be loaded automatically.
//   - [WebPreferences.SetLoadsImagesAutomatically]
//
// # Printing Backgrounds
//
//   - [WebPreferences.ShouldPrintBackgrounds]: A Boolean that indicates whether or not the web view should include backgrounds when printing.
//   - [WebPreferences.SetShouldPrintBackgrounds]
//
// # Enabling Private Browsing
//
//   - [WebPreferences.PrivateBrowsingEnabled]: A Boolean that indicates whether or not private browsing is enabled.
//   - [WebPreferences.SetPrivateBrowsingEnabled]
//
// # Controlling User Focus
//
//   - [WebPreferences.TabsToLinks]: A Boolean that indicates whether or not the tab key will focus links.
//   - [WebPreferences.SetTabsToLinks]
//
// # Caching
//
//   - [WebPreferences.UsesPageCache]: A Boolean that indicates whether the web views associated with the receiver should use the shared page cache.
//   - [WebPreferences.SetUsesPageCache]
//   - [WebPreferences.CacheModel]: The cache model for the web views associated with the receiver.
//   - [WebPreferences.SetCacheModel]
//
// # Instance Properties
//
//   - [WebPreferences.AllowsAirPlayForMediaPlayback]
//   - [WebPreferences.SetAllowsAirPlayForMediaPlayback]
//   - [WebPreferences.UserStyleSheetLocation]
//   - [WebPreferences.SetUserStyleSheetLocation]
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences
//
// [standard()]: https://developer.apple.com/documentation/WebKit/WebPreferences/standard()
type WebPreferences struct {
	objectivec.Object
}

// WebPreferencesFromID constructs a [WebPreferences] from an objc.ID.
//
// WebPreferences encapsulates the preferences you can change per WebView
// object. These preferences include font, text encoding, and image settings.
// Normally a WebView object uses the standard preferences returned by the
// [standard()] class method. However, you can modify the preferences for
// individual WebView instances too. Use the [WebView.PreferencesIdentifier]
// WebView method to change a WebView object’s preferences, or to share
// preferences between WebView objects. Use the [WebPreferences.Autosaves]
// method to specify if the preferences object should be automatically saved
// to the user defaults database.
//
// [standard()]: https://developer.apple.com/documentation/WebKit/WebPreferences/standard()
func WebPreferencesFromID(id objc.ID) WebPreferences {
	return WebPreferences{objectivec.Object{ID: id}}
}

// NOTE: WebPreferences adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebPreferences] class.
//
// # Getting the Identifier
//
//   - [IWebPreferences.Identifier]: The receiver’s identifier.
//
// # Saving Preferences to the User Defaults Database
//
//   - [IWebPreferences.Autosaves]: A Boolean that indicates whether or not the receiver’s attributes are automatically stored in the user defaults database.
//   - [IWebPreferences.SetAutosaves]
//
// # Enabling Java
//
//   - [IWebPreferences.IsJavaEnabled]: A Boolean that indicates whether or not the web view allows Java.
//   - [IWebPreferences.SetJavaEnabled]
//
// # Enabling JavaScript
//
//   - [IWebPreferences.IsJavaScriptEnabled]: A Boolean that indicates whether or not the web view allows JavaScript.
//   - [IWebPreferences.SetJavaScriptEnabled]
//   - [IWebPreferences.JavaScriptCanOpenWindowsAutomatically]: A Boolean that indicates whether or not the web view allows JavaScript to open windows automatically.
//   - [IWebPreferences.SetJavaScriptCanOpenWindowsAutomatically]
//
// # Enabling Plug-ins
//
//   - [IWebPreferences.PlugInsEnabled]: A Boolean that indicates whether or not the web view allows plug-ins.
//   - [IWebPreferences.SetPlugInsEnabled]
//
// # Enabling Style Sheets
//
//   - [IWebPreferences.UserStyleSheetEnabled]: A Boolean that indicates whether or not user style sheets are enabled in the web view.
//   - [IWebPreferences.SetUserStyleSheetEnabled]
//
// # Getting and Setting Fonts
//
//   - [IWebPreferences.CursiveFontFamily]: The cursive font family of the web view.
//   - [IWebPreferences.SetCursiveFontFamily]
//   - [IWebPreferences.FantasyFontFamily]: The fantasy font family of the web view.
//   - [IWebPreferences.SetFantasyFontFamily]
//   - [IWebPreferences.FixedFontFamily]: The fixed font family of the web view.
//   - [IWebPreferences.SetFixedFontFamily]
//   - [IWebPreferences.SansSerifFontFamily]: The sans serif font family of the web view.
//   - [IWebPreferences.SetSansSerifFontFamily]
//   - [IWebPreferences.SerifFontFamily]: The serif font family of the web view.
//   - [IWebPreferences.SetSerifFontFamily]
//   - [IWebPreferences.StandardFontFamily]: The standard font family of the web view.
//   - [IWebPreferences.SetStandardFontFamily]
//
// # Getting and Setting Font Sizes
//
//   - [IWebPreferences.DefaultFixedFontSize]: The default fixed font size of the web view.
//   - [IWebPreferences.SetDefaultFixedFontSize]
//   - [IWebPreferences.DefaultFontSize]: The default font size of the web view.
//   - [IWebPreferences.SetDefaultFontSize]
//   - [IWebPreferences.MinimumFontSize]: The minimum font size of the web view.
//   - [IWebPreferences.SetMinimumFontSize]
//   - [IWebPreferences.MinimumLogicalFontSize]: The minimum logical font size of the web view.
//   - [IWebPreferences.SetMinimumLogicalFontSize]
//
// # Getting and Setting Text Encoding
//
//   - [IWebPreferences.DefaultTextEncodingName]: The default text encoding of the web view.
//   - [IWebPreferences.SetDefaultTextEncodingName]
//
// # Getting and Setting Incremental Rendering
//
//   - [IWebPreferences.SuppressesIncrementalRendering]: A Boolean that indicates whether incremental rendering should be suppressed.
//   - [IWebPreferences.SetSuppressesIncrementalRendering]
//
// # Handling Images
//
//   - [IWebPreferences.AllowsAnimatedImageLooping]: A Boolean that indicates whether or not the receiver allows animated images to loop.
//   - [IWebPreferences.SetAllowsAnimatedImageLooping]
//   - [IWebPreferences.AllowsAnimatedImages]: A Boolean that indicates whether or not the receiver allows animated images.
//   - [IWebPreferences.SetAllowsAnimatedImages]
//   - [IWebPreferences.LoadsImagesAutomatically]: A Boolean that indicates whether or not the web view allows images to be loaded automatically.
//   - [IWebPreferences.SetLoadsImagesAutomatically]
//
// # Printing Backgrounds
//
//   - [IWebPreferences.ShouldPrintBackgrounds]: A Boolean that indicates whether or not the web view should include backgrounds when printing.
//   - [IWebPreferences.SetShouldPrintBackgrounds]
//
// # Enabling Private Browsing
//
//   - [IWebPreferences.PrivateBrowsingEnabled]: A Boolean that indicates whether or not private browsing is enabled.
//   - [IWebPreferences.SetPrivateBrowsingEnabled]
//
// # Controlling User Focus
//
//   - [IWebPreferences.TabsToLinks]: A Boolean that indicates whether or not the tab key will focus links.
//   - [IWebPreferences.SetTabsToLinks]
//
// # Caching
//
//   - [IWebPreferences.UsesPageCache]: A Boolean that indicates whether the web views associated with the receiver should use the shared page cache.
//   - [IWebPreferences.SetUsesPageCache]
//   - [IWebPreferences.CacheModel]: The cache model for the web views associated with the receiver.
//   - [IWebPreferences.SetCacheModel]
//
// # Instance Properties
//
//   - [IWebPreferences.AllowsAirPlayForMediaPlayback]
//   - [IWebPreferences.SetAllowsAirPlayForMediaPlayback]
//   - [IWebPreferences.UserStyleSheetLocation]
//   - [IWebPreferences.SetUserStyleSheetLocation]
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences
type IWebPreferences interface {
	objectivec.IObject

	// Topic: Getting the Identifier

	// The receiver’s identifier.
	Identifier() string

	// Topic: Saving Preferences to the User Defaults Database

	// A Boolean that indicates whether or not the receiver’s attributes are automatically stored in the user defaults database.
	Autosaves() bool
	SetAutosaves(value bool)

	// Topic: Enabling Java

	// A Boolean that indicates whether or not the web view allows Java.
	IsJavaEnabled() bool
	SetJavaEnabled(value bool)

	// Topic: Enabling JavaScript

	// A Boolean that indicates whether or not the web view allows JavaScript.
	IsJavaScriptEnabled() bool
	SetJavaScriptEnabled(value bool)
	// A Boolean that indicates whether or not the web view allows JavaScript to open windows automatically.
	JavaScriptCanOpenWindowsAutomatically() bool
	SetJavaScriptCanOpenWindowsAutomatically(value bool)

	// Topic: Enabling Plug-ins

	// A Boolean that indicates whether or not the web view allows plug-ins.
	PlugInsEnabled() bool
	SetPlugInsEnabled(value bool)

	// Topic: Enabling Style Sheets

	// A Boolean that indicates whether or not user style sheets are enabled in the web view.
	UserStyleSheetEnabled() bool
	SetUserStyleSheetEnabled(value bool)

	// Topic: Getting and Setting Fonts

	// The cursive font family of the web view.
	CursiveFontFamily() string
	SetCursiveFontFamily(value string)
	// The fantasy font family of the web view.
	FantasyFontFamily() string
	SetFantasyFontFamily(value string)
	// The fixed font family of the web view.
	FixedFontFamily() string
	SetFixedFontFamily(value string)
	// The sans serif font family of the web view.
	SansSerifFontFamily() string
	SetSansSerifFontFamily(value string)
	// The serif font family of the web view.
	SerifFontFamily() string
	SetSerifFontFamily(value string)
	// The standard font family of the web view.
	StandardFontFamily() string
	SetStandardFontFamily(value string)

	// Topic: Getting and Setting Font Sizes

	// The default fixed font size of the web view.
	DefaultFixedFontSize() int32
	SetDefaultFixedFontSize(value int32)
	// The default font size of the web view.
	DefaultFontSize() int32
	SetDefaultFontSize(value int32)
	// The minimum font size of the web view.
	MinimumFontSize() int32
	SetMinimumFontSize(value int32)
	// The minimum logical font size of the web view.
	MinimumLogicalFontSize() int32
	SetMinimumLogicalFontSize(value int32)

	// Topic: Getting and Setting Text Encoding

	// The default text encoding of the web view.
	DefaultTextEncodingName() string
	SetDefaultTextEncodingName(value string)

	// Topic: Getting and Setting Incremental Rendering

	// A Boolean that indicates whether incremental rendering should be suppressed.
	SuppressesIncrementalRendering() bool
	SetSuppressesIncrementalRendering(value bool)

	// Topic: Handling Images

	// A Boolean that indicates whether or not the receiver allows animated images to loop.
	AllowsAnimatedImageLooping() bool
	SetAllowsAnimatedImageLooping(value bool)
	// A Boolean that indicates whether or not the receiver allows animated images.
	AllowsAnimatedImages() bool
	SetAllowsAnimatedImages(value bool)
	// A Boolean that indicates whether or not the web view allows images to be loaded automatically.
	LoadsImagesAutomatically() bool
	SetLoadsImagesAutomatically(value bool)

	// Topic: Printing Backgrounds

	// A Boolean that indicates whether or not the web view should include backgrounds when printing.
	ShouldPrintBackgrounds() bool
	SetShouldPrintBackgrounds(value bool)

	// Topic: Enabling Private Browsing

	// A Boolean that indicates whether or not private browsing is enabled.
	PrivateBrowsingEnabled() bool
	SetPrivateBrowsingEnabled(value bool)

	// Topic: Controlling User Focus

	// A Boolean that indicates whether or not the tab key will focus links.
	TabsToLinks() bool
	SetTabsToLinks(value bool)

	// Topic: Caching

	// A Boolean that indicates whether the web views associated with the receiver should use the shared page cache.
	UsesPageCache() bool
	SetUsesPageCache(value bool)
	// The cache model for the web views associated with the receiver.
	CacheModel() WebCacheModel
	SetCacheModel(value WebCacheModel)

	// Topic: Instance Properties

	AllowsAirPlayForMediaPlayback() bool
	SetAllowsAirPlayForMediaPlayback(value bool)
	UserStyleSheetLocation() foundation.NSURL
	SetUserStyleSheetLocation(value foundation.NSURL)

	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (w WebPreferences) Init() WebPreferences {
	rv := objc.Send[WebPreferences](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebPreferences) Autorelease() WebPreferences {
	rv := objc.Send[WebPreferences](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebPreferences creates a new WebPreferences instance.
func NewWebPreferences() WebPreferences {
	class := getWebPreferencesClass()
	rv := objc.Send[WebPreferences](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/WebPreferences/init(coder:)
func NewWebPreferencesWithCoder(coder foundation.INSCoder) WebPreferences {
	instance := getWebPreferencesClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return WebPreferencesFromID(rv)
}

// Returns an initialized [WebPreferences] object, creating one if it does not
// exist.
//
// anIdentifier: A unique identifier for the [WebPreferences] object
//
// # Return Value
//
// A newly initialized [WebPreferences] object with the identifier; if an
// existing [WebPreferences] object with that identifier exists, it is
// returned instead.
//
// # Discussion
//
// The `anIdentifier` argument should be unique—it is prepended to the keys
// used to store the receiver’s attributes in the user defaults database.
// [WebView] objects can share a [WebPreferences] object by using the same
// preferences identifier.
//
// Typically, you do not invoke this method directly. Instead, you set the
// preferences identifier by sending a [WebView.PreferencesIdentifier] message
// to your WebView object. This method is the designated initializer for the
// WebPreferences class.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/init(identifier:)
func NewWebPreferencesWithIdentifier(anIdentifier string) WebPreferences {
	instance := getWebPreferencesClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithIdentifier:"), objc.String(anIdentifier))
	return WebPreferencesFromID(rv)
}

func (w WebPreferences) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](w.ID, objc.Sel("encodeWithCoder:"), coder)
}

// The receiver’s identifier.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/identifier
func (w WebPreferences) Identifier() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("identifier"))
	return foundation.NSStringFromID(rv).String()
}

// A Boolean that indicates whether or not the receiver’s attributes are
// automatically stored in the user defaults database.
//
// # Discussion
//
// true if the receiver’s attributes are automatically stored, false
// otherwise.
//
// The default value is false.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/autosaves
func (w WebPreferences) Autosaves() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("autosaves"))
	return rv
}
func (w WebPreferences) SetAutosaves(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setAutosaves:"), value)
}

// A Boolean that indicates whether or not the web view allows Java.
//
// # Discussion
//
// Set to true to indicate that the web view allows Java, otherwise false.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/isJavaEnabled
func (w WebPreferences) IsJavaEnabled() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("isJavaEnabled"))
	return rv
}
func (w WebPreferences) SetJavaEnabled(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setJavaEnabled:"), value)
}

// A Boolean that indicates whether or not the web view allows JavaScript.
//
// # Discussion
//
// Set to true if the web view should allow JavaScript, otherwise false.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/isJavaScriptEnabled
func (w WebPreferences) IsJavaScriptEnabled() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("isJavaScriptEnabled"))
	return rv
}
func (w WebPreferences) SetJavaScriptEnabled(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setJavaScriptEnabled:"), value)
}

// A Boolean that indicates whether or not the web view allows JavaScript to
// open windows automatically.
//
// # Discussion
//
// Set to true if the web view should allow JavaScript to open windows
// automatically, otherwise false.
//
// Explicit calls to a JavaScript window opener that are activated by user
// action (such as a button click) are not affected by this setting.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/javaScriptCanOpenWindowsAutomatically
func (w WebPreferences) JavaScriptCanOpenWindowsAutomatically() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("javaScriptCanOpenWindowsAutomatically"))
	return rv
}
func (w WebPreferences) SetJavaScriptCanOpenWindowsAutomatically(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setJavaScriptCanOpenWindowsAutomatically:"), value)
}

// A Boolean that indicates whether or not the web view allows plug-ins.
//
// # Discussion
//
// Set to true if the web view should allow plug-ins, otherwise false.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/arePlugInsEnabled
func (w WebPreferences) PlugInsEnabled() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("arePlugInsEnabled"))
	return rv
}
func (w WebPreferences) SetPlugInsEnabled(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setPlugInsEnabled:"), value)
}

// A Boolean that indicates whether or not user style sheets are enabled in
// the web view.
//
// # Discussion
//
// Set to true if the user style sheets should be enabled in the web view,
// otherwise false.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/userStyleSheetEnabled
func (w WebPreferences) UserStyleSheetEnabled() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("userStyleSheetEnabled"))
	return rv
}
func (w WebPreferences) SetUserStyleSheetEnabled(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setUserStyleSheetEnabled:"), value)
}

// The cursive font family of the web view.
//
// # Discussion
//
// This preference affects text whose properties indicate that it should be
// displayed in a cursive font but do not specify a particular font.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/cursiveFontFamily
func (w WebPreferences) CursiveFontFamily() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("cursiveFontFamily"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebPreferences) SetCursiveFontFamily(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setCursiveFontFamily:"), objc.String(value))
}

// The fantasy font family of the web view.
//
// # Discussion
//
// This preference affects text whose properties indicate that it should be
// displayed in a fantasy font but do not specify a particular font.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/fantasyFontFamily
func (w WebPreferences) FantasyFontFamily() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("fantasyFontFamily"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebPreferences) SetFantasyFontFamily(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setFantasyFontFamily:"), objc.String(value))
}

// The fixed font family of the web view.
//
// # Discussion
//
// This preference affects text whose properties indicate that it should be
// displayed in a fixed font but do not specify a particular font.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/fixedFontFamily
func (w WebPreferences) FixedFontFamily() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("fixedFontFamily"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebPreferences) SetFixedFontFamily(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setFixedFontFamily:"), objc.String(value))
}

// The sans serif font family of the web view.
//
// # Discussion
//
// This preference affects text whose properties indicate that it should be
// displayed in a sans-serif font but do not specify a particular font.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/sansSerifFontFamily
func (w WebPreferences) SansSerifFontFamily() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("sansSerifFontFamily"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebPreferences) SetSansSerifFontFamily(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setSansSerifFontFamily:"), objc.String(value))
}

// The serif font family of the web view.
//
// # Discussion
//
// This preference affects text whose properties indicate that it should be
// displayed in a serif font but do not specify a particular font.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/serifFontFamily
func (w WebPreferences) SerifFontFamily() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("serifFontFamily"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebPreferences) SetSerifFontFamily(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setSerifFontFamily:"), objc.String(value))
}

// The standard font family of the web view.
//
// # Discussion
//
// This preference affects text whose properties do not indicate that they
// should be displayed in a particular font or class of fonts (such as
// sans-serif).
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/standardFontFamily
func (w WebPreferences) StandardFontFamily() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("standardFontFamily"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebPreferences) SetStandardFontFamily(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setStandardFontFamily:"), objc.String(value))
}

// The default fixed font size of the web view.
//
// # Discussion
//
// The default font size to use for content displayed in a fixed font if no
// font size is specified.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/defaultFixedFontSize
func (w WebPreferences) DefaultFixedFontSize() int32 {
	rv := objc.Send[int32](w.ID, objc.Sel("defaultFixedFontSize"))
	return rv
}
func (w WebPreferences) SetDefaultFixedFontSize(value int32) {
	objc.Send[struct{}](w.ID, objc.Sel("setDefaultFixedFontSize:"), value)
}

// The default font size of the web view.
//
// # Discussion
//
// The default font size to use for content displayed in a fixed font if no
// font size or font family is specified.
//
// The font size specified by `size` should always be greater than zero.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/defaultFontSize
func (w WebPreferences) DefaultFontSize() int32 {
	rv := objc.Send[int32](w.ID, objc.Sel("defaultFontSize"))
	return rv
}
func (w WebPreferences) SetDefaultFontSize(value int32) {
	objc.Send[struct{}](w.ID, objc.Sel("setDefaultFontSize:"), value)
}

// The minimum font size of the web view.
//
// # Discussion
//
// This sets the minimum display font size for the web view, overriding all
// content-specified styles, including explicitly specified font sizes.
//
// The font size specified by `size` should always be greater than zero.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/minimumFontSize
func (w WebPreferences) MinimumFontSize() int32 {
	rv := objc.Send[int32](w.ID, objc.Sel("minimumFontSize"))
	return rv
}
func (w WebPreferences) SetMinimumFontSize(value int32) {
	objc.Send[struct{}](w.ID, objc.Sel("setMinimumFontSize:"), value)
}

// The minimum logical font size of the web view.
//
// # Discussion
//
// The minimum logical font size is the smallest font size that will display
// in a web view when the content’s font size is imprecisely specified. This
// includes content with logical sizes (such as `small`) or with a font size
// specified as a percentage of the default.
//
// Most clients will not want to use this ; rather, explicitly set the minimum
// display font size using the [WebPreferences.MinimumFontSize] property.
//
// The font size specified by `size` should always be greater than zero.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/minimumLogicalFontSize
func (w WebPreferences) MinimumLogicalFontSize() int32 {
	rv := objc.Send[int32](w.ID, objc.Sel("minimumLogicalFontSize"))
	return rv
}
func (w WebPreferences) SetMinimumLogicalFontSize(value int32) {
	objc.Send[struct{}](w.ID, objc.Sel("setMinimumLogicalFontSize:"), value)
}

// The default text encoding of the web view.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/defaultTextEncodingName
func (w WebPreferences) DefaultTextEncodingName() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("defaultTextEncodingName"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebPreferences) SetDefaultTextEncodingName(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setDefaultTextEncodingName:"), objc.String(value))
}

// A Boolean that indicates whether incremental rendering should be
// suppressed.
//
// # Discussion
//
// Pass true to suppress incremental rendering, or false otherwise.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/suppressesIncrementalRendering
func (w WebPreferences) SuppressesIncrementalRendering() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("suppressesIncrementalRendering"))
	return rv
}
func (w WebPreferences) SetSuppressesIncrementalRendering(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setSuppressesIncrementalRendering:"), value)
}

// A Boolean that indicates whether or not the receiver allows animated images
// to loop.
//
// # Discussion
//
// true if the web view should loop animated images, false otherwise.
//
// If image looping is disabled, the web view displays it as a static image.
// The number of times that an image loops is determined by parameters of the
// image file itself and cannot be set in the web view.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/allowsAnimatedImageLooping
func (w WebPreferences) AllowsAnimatedImageLooping() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("allowsAnimatedImageLooping"))
	return rv
}
func (w WebPreferences) SetAllowsAnimatedImageLooping(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setAllowsAnimatedImageLooping:"), value)
}

// A Boolean that indicates whether or not the receiver allows animated
// images.
//
// # Discussion
//
// Set to true if the web view should allow animated images, otherwise false.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/allowsAnimatedImages
func (w WebPreferences) AllowsAnimatedImages() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("allowsAnimatedImages"))
	return rv
}
func (w WebPreferences) SetAllowsAnimatedImages(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setAllowsAnimatedImages:"), value)
}

// A Boolean that indicates whether or not the web view allows images to be
// loaded automatically.
//
// # Discussion
//
// true if the web view should allow images to be loaded automatically,
// otherwise false.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/loadsImagesAutomatically
func (w WebPreferences) LoadsImagesAutomatically() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("loadsImagesAutomatically"))
	return rv
}
func (w WebPreferences) SetLoadsImagesAutomatically(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setLoadsImagesAutomatically:"), value)
}

// A Boolean that indicates whether or not the web view should include
// backgrounds when printing.
//
// # Discussion
//
// Set to true if the web view should print backgrounds, otherwise false.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/shouldPrintBackgrounds
func (w WebPreferences) ShouldPrintBackgrounds() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("shouldPrintBackgrounds"))
	return rv
}
func (w WebPreferences) SetShouldPrintBackgrounds(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setShouldPrintBackgrounds:"), value)
}

// A Boolean that indicates whether or not private browsing is enabled.
//
// # Discussion
//
// Private browsing prevents the web view from maintaining any history, cache,
// or AutoFill information for the pages being visited.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/privateBrowsingEnabled
func (w WebPreferences) PrivateBrowsingEnabled() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("privateBrowsingEnabled"))
	return rv
}
func (w WebPreferences) SetPrivateBrowsingEnabled(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setPrivateBrowsingEnabled:"), value)
}

// A Boolean that indicates whether or not the tab key will focus links.
//
// # Discussion
//
// true if the user should be able to navigate to links by pressing the tab
// key, false otherwise.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/tabsToLinks
func (w WebPreferences) TabsToLinks() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("tabsToLinks"))
	return rv
}
func (w WebPreferences) SetTabsToLinks(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setTabsToLinks:"), value)
}

// A Boolean that indicates whether the web views associated with the receiver
// should use the shared page cache.
//
// # Discussion
//
// true if the web views should use a page cache; otherwise, false.
//
// Pages are cached when they are added to a back-forward list, and removed
// from the cache when they are removed from a back-forward list. Because the
// page cache is global, caching a page in one back-forward list may cause a
// page in another back-forward list to be removed from the cache.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/usesPageCache
func (w WebPreferences) UsesPageCache() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("usesPageCache"))
	return rv
}
func (w WebPreferences) SetUsesPageCache(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setUsesPageCache:"), value)
}

// The cache model for the web views associated with the receiver.
//
// # Discussion
//
// Possible values are described in [WebCacheModel].
//
// Set this property to optimize WebKit’s cache footprint (on disk and in
// memory) to best fit the use of the web view. If a web view is used only for
// a single webpage, use the [WebCacheModelDocumentViewer] constant instead.
//
// See: https://developer.apple.com/documentation/WebKit/WebPreferences/cacheModel
//
// [WebCacheModel]: https://developer.apple.com/documentation/WebKit/WebCacheModel
func (w WebPreferences) CacheModel() WebCacheModel {
	rv := objc.Send[WebCacheModel](w.ID, objc.Sel("cacheModel"))
	return WebCacheModel(rv)
}
func (w WebPreferences) SetCacheModel(value WebCacheModel) {
	objc.Send[struct{}](w.ID, objc.Sel("setCacheModel:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/WebPreferences/allowsAirPlayForMediaPlayback
func (w WebPreferences) AllowsAirPlayForMediaPlayback() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("allowsAirPlayForMediaPlayback"))
	return rv
}
func (w WebPreferences) SetAllowsAirPlayForMediaPlayback(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setAllowsAirPlayForMediaPlayback:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/WebPreferences/userStyleSheetLocation
func (w WebPreferences) UserStyleSheetLocation() foundation.NSURL {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("userStyleSheetLocation"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (w WebPreferences) SetUserStyleSheetLocation(value foundation.NSURL) {
	objc.Send[struct{}](w.ID, objc.Sel("setUserStyleSheetLocation:"), value)
}
