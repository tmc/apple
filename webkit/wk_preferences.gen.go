// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WKPreferences] class.
var (
	_WKPreferencesClass     WKPreferencesClass
	_WKPreferencesClassOnce sync.Once
)

func getWKPreferencesClass() WKPreferencesClass {
	_WKPreferencesClassOnce.Do(func() {
		_WKPreferencesClass = WKPreferencesClass{class: objc.GetClass("WKPreferences")}
	})
	return _WKPreferencesClass
}

// GetWKPreferencesClass returns the class object for WKPreferences.
func GetWKPreferencesClass() WKPreferencesClass {
	return getWKPreferencesClass()
}

type WKPreferencesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WKPreferencesClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WKPreferencesClass) Alloc() WKPreferences {
	rv := objc.Send[WKPreferences](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// An object that encapsulates the standard behaviors to apply to websites.
//
// # Overview
//
// Use a [WKPreferences] object to specify the preferences for your website,
// including the minimum font size, the JavaScript behavior, and the behavior
// for handling fraudulent websites. Create this object and assign it to the
// [WKWebViewConfiguration.Preferences] property of the
// [WKWebViewConfiguration] object you use to create your web view.
//
// # Setting Rendering Preferences
//
//   - [WKPreferences.MinimumFontSize]: The minimum font size, in points.
//   - [WKPreferences.SetMinimumFontSize]
//   - [WKPreferences.ShouldPrintBackgrounds]: A Boolean value that indicates whether to include any background color or graphics when printing content.
//   - [WKPreferences.SetShouldPrintBackgrounds]
//
// # Setting Behavior Preferences
//
//   - [WKPreferences.TabFocusesLinks]: A Boolean value that indicates whether pressing the tab key changes the focus to links and form controls.
//   - [WKPreferences.SetTabFocusesLinks]
//   - [WKPreferences.IsTextInteractionEnabled]: A Boolean value that indicates whether to allow people to select or otherwise interact with text.
//   - [WKPreferences.SetTextInteractionEnabled]
//   - [WKPreferences.IsElementFullscreenEnabled]: A Boolean value that indicates whether a web view can display content full screen.
//   - [WKPreferences.SetElementFullscreenEnabled]
//   - [WKPreferences.InactiveSchedulingPolicy]: A policy you set to specify how a web view that’s not in a window handles tasks.
//   - [WKPreferences.SetInactiveSchedulingPolicy]
//
// # Setting Java and JavaScript Preferences
//
//   - [WKPreferences.JavaScriptCanOpenWindowsAutomatically]: A Boolean value that indicates whether JavaScript can open windows without user interaction.
//   - [WKPreferences.SetJavaScriptCanOpenWindowsAutomatically]
//   - [WKPreferences.IsSiteSpecificQuirksModeEnabled]: A Boolean that indicates whether to apply site-specific compatibility workarounds.
//   - [WKPreferences.SetSiteSpecificQuirksModeEnabled]
//
// # Setting Fraud Warning Preferences
//
//   - [WKPreferences.IsFraudulentWebsiteWarningEnabled]: A Boolean value that indicates whether the web view shows warnings for suspected fraudulent content, such as malware or phishing attemps.
//   - [WKPreferences.SetFraudulentWebsiteWarningEnabled]
//
// # Deprecated
//
//   - [WKPreferences.JavaEnabled]: A Boolean value that indicates whether Java is enabled.
//   - [WKPreferences.SetJavaEnabled]
//   - [WKPreferences.JavaScriptEnabled]: A Boolean value that indicates whether JavaScript is enabled.
//   - [WKPreferences.SetJavaScriptEnabled]
//   - [WKPreferences.PlugInsEnabled]: A Boolean value that indicates whether plug-ins are enabled.
//   - [WKPreferences.SetPlugInsEnabled]
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences
type WKPreferences struct {
	objectivec.Object
}

// WKPreferencesFromID constructs a [WKPreferences] from an objc.ID.
//
// An object that encapsulates the standard behaviors to apply to websites.
func WKPreferencesFromID(id objc.ID) WKPreferences {
	return WKPreferences{objectivec.Object{ID: id}}
}

// NOTE: WKPreferences adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WKPreferences] class.
//
// # Setting Rendering Preferences
//
//   - [IWKPreferences.MinimumFontSize]: The minimum font size, in points.
//   - [IWKPreferences.SetMinimumFontSize]
//   - [IWKPreferences.ShouldPrintBackgrounds]: A Boolean value that indicates whether to include any background color or graphics when printing content.
//   - [IWKPreferences.SetShouldPrintBackgrounds]
//
// # Setting Behavior Preferences
//
//   - [IWKPreferences.TabFocusesLinks]: A Boolean value that indicates whether pressing the tab key changes the focus to links and form controls.
//   - [IWKPreferences.SetTabFocusesLinks]
//   - [IWKPreferences.IsTextInteractionEnabled]: A Boolean value that indicates whether to allow people to select or otherwise interact with text.
//   - [IWKPreferences.SetTextInteractionEnabled]
//   - [IWKPreferences.IsElementFullscreenEnabled]: A Boolean value that indicates whether a web view can display content full screen.
//   - [IWKPreferences.SetElementFullscreenEnabled]
//   - [IWKPreferences.InactiveSchedulingPolicy]: A policy you set to specify how a web view that’s not in a window handles tasks.
//   - [IWKPreferences.SetInactiveSchedulingPolicy]
//
// # Setting Java and JavaScript Preferences
//
//   - [IWKPreferences.JavaScriptCanOpenWindowsAutomatically]: A Boolean value that indicates whether JavaScript can open windows without user interaction.
//   - [IWKPreferences.SetJavaScriptCanOpenWindowsAutomatically]
//   - [IWKPreferences.IsSiteSpecificQuirksModeEnabled]: A Boolean that indicates whether to apply site-specific compatibility workarounds.
//   - [IWKPreferences.SetSiteSpecificQuirksModeEnabled]
//
// # Setting Fraud Warning Preferences
//
//   - [IWKPreferences.IsFraudulentWebsiteWarningEnabled]: A Boolean value that indicates whether the web view shows warnings for suspected fraudulent content, such as malware or phishing attemps.
//   - [IWKPreferences.SetFraudulentWebsiteWarningEnabled]
//
// # Deprecated
//
//   - [IWKPreferences.JavaEnabled]: A Boolean value that indicates whether Java is enabled.
//   - [IWKPreferences.SetJavaEnabled]
//   - [IWKPreferences.JavaScriptEnabled]: A Boolean value that indicates whether JavaScript is enabled.
//   - [IWKPreferences.SetJavaScriptEnabled]
//   - [IWKPreferences.PlugInsEnabled]: A Boolean value that indicates whether plug-ins are enabled.
//   - [IWKPreferences.SetPlugInsEnabled]
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences
type IWKPreferences interface {
	objectivec.IObject

	// Topic: Setting Rendering Preferences

	// The minimum font size, in points.
	MinimumFontSize() float64
	SetMinimumFontSize(value float64)
	// A Boolean value that indicates whether to include any background color or graphics when printing content.
	ShouldPrintBackgrounds() bool
	SetShouldPrintBackgrounds(value bool)

	// Topic: Setting Behavior Preferences

	// A Boolean value that indicates whether pressing the tab key changes the focus to links and form controls.
	TabFocusesLinks() bool
	SetTabFocusesLinks(value bool)
	// A Boolean value that indicates whether to allow people to select or otherwise interact with text.
	IsTextInteractionEnabled() bool
	SetTextInteractionEnabled(value bool)
	// A Boolean value that indicates whether a web view can display content full screen.
	IsElementFullscreenEnabled() bool
	SetElementFullscreenEnabled(value bool)
	// A policy you set to specify how a web view that’s not in a window handles tasks.
	InactiveSchedulingPolicy() WKInactiveSchedulingPolicy
	SetInactiveSchedulingPolicy(value WKInactiveSchedulingPolicy)

	// Topic: Setting Java and JavaScript Preferences

	// A Boolean value that indicates whether JavaScript can open windows without user interaction.
	JavaScriptCanOpenWindowsAutomatically() bool
	SetJavaScriptCanOpenWindowsAutomatically(value bool)
	// A Boolean that indicates whether to apply site-specific compatibility workarounds.
	IsSiteSpecificQuirksModeEnabled() bool
	SetSiteSpecificQuirksModeEnabled(value bool)

	// Topic: Setting Fraud Warning Preferences

	// A Boolean value that indicates whether the web view shows warnings for suspected fraudulent content, such as malware or phishing attemps.
	IsFraudulentWebsiteWarningEnabled() bool
	SetFraudulentWebsiteWarningEnabled(value bool)

	// Topic: Deprecated

	// A Boolean value that indicates whether Java is enabled.
	JavaEnabled() bool
	SetJavaEnabled(value bool)
	// A Boolean value that indicates whether JavaScript is enabled.
	JavaScriptEnabled() bool
	SetJavaScriptEnabled(value bool)
	// A Boolean value that indicates whether plug-ins are enabled.
	PlugInsEnabled() bool
	SetPlugInsEnabled(value bool)

	InitWithCoder(coder foundation.INSCoder) WKPreferences
	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (p WKPreferences) Init() WKPreferences {
	rv := objc.Send[WKPreferences](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p WKPreferences) Autorelease() WKPreferences {
	rv := objc.Send[WKPreferences](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewWKPreferences creates a new WKPreferences instance.
func NewWKPreferences() WKPreferences {
	class := getWKPreferencesClass()
	rv := objc.Send[WKPreferences](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewWKPreferences] instead.
//
//go:fix inline
func NewPreferences() WKPreferences {
	return NewWKPreferences()
}

// See: https://developer.apple.com/documentation/WebKit/WKPreferences/init(coder:)
func NewWKPreferencesWithCoder(coder foundation.INSCoder) WKPreferences {
	instance := getWKPreferencesClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return WKPreferencesFromID(rv)
}

// Deprecated: Use [NewWKPreferencesWithCoder] instead.
//
//go:fix inline
func NewPreferencesWithCoder(coder foundation.INSCoder) WKPreferences {
	return NewWKPreferencesWithCoder(coder)
}

// See: https://developer.apple.com/documentation/WebKit/WKPreferences/init(coder:)
func (p WKPreferences) InitWithCoder(coder foundation.INSCoder) WKPreferences {
	rv := objc.Send[WKPreferences](p.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (p WKPreferences) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](p.ID, objc.Sel("encodeWithCoder:"), coder)
}

// The minimum font size, in points.
//
// # Discussion
//
// The default value is `0`.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/minimumFontSize
func (p WKPreferences) MinimumFontSize() float64 {
	rv := objc.Send[float64](p.ID, objc.Sel("minimumFontSize"))
	return rv
}
func (p WKPreferences) SetMinimumFontSize(value float64) {
	objc.Send[struct{}](p.ID, objc.Sel("setMinimumFontSize:"), value)
}

// A Boolean value that indicates whether to include any background color or
// graphics when printing content.
//
// # Discussion
//
// The default value for this preference is false.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/shouldPrintBackgrounds
func (p WKPreferences) ShouldPrintBackgrounds() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("shouldPrintBackgrounds"))
	return rv
}
func (p WKPreferences) SetShouldPrintBackgrounds(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setShouldPrintBackgrounds:"), value)
}

// A Boolean value that indicates whether pressing the tab key changes the
// focus to links and form controls.
//
// # Discussion
//
// When the value of this property is true, the web view includes links and
// form controls in the set of items that may receive focus. Pressing the
// Option key temporarily reverses this preference.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/tabFocusesLinks
func (p WKPreferences) TabFocusesLinks() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("tabFocusesLinks"))
	return rv
}
func (p WKPreferences) SetTabFocusesLinks(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setTabFocusesLinks:"), value)
}

// A Boolean value that indicates whether to allow people to select or
// otherwise interact with text.
//
// # Discussion
//
// The default value for this preference is true on macOS and iOS. On watchOS,
// the default value is false.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/isTextInteractionEnabled
func (p WKPreferences) IsTextInteractionEnabled() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("isTextInteractionEnabled"))
	return rv
}
func (p WKPreferences) SetTextInteractionEnabled(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setTextInteractionEnabled:"), value)
}

// A Boolean value that indicates whether a web view can display content full
// screen.
//
// # Discussion
//
// The default value for this preference is false.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/isElementFullscreenEnabled
func (p WKPreferences) IsElementFullscreenEnabled() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("isElementFullscreenEnabled"))
	return rv
}
func (p WKPreferences) SetElementFullscreenEnabled(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setElementFullscreenEnabled:"), value)
}

// A policy you set to specify how a web view that’s not in a window handles
// tasks.
//
// # Discussion
//
// Set this to indicate how a web view that’s not in a window handles tasks;
// for example, when the web view is in a background tab in a browser. The
// default value is [WKInactiveSchedulingPolicySuspend].
//
// A web view that’s not in a window is exempted from this policy if it is
// playing media, performing media capture, or performing another
// user-interactive activity.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/inactiveSchedulingPolicy-swift.property
func (p WKPreferences) InactiveSchedulingPolicy() WKInactiveSchedulingPolicy {
	rv := objc.Send[WKInactiveSchedulingPolicy](p.ID, objc.Sel("inactiveSchedulingPolicy"))
	return WKInactiveSchedulingPolicy(rv)
}
func (p WKPreferences) SetInactiveSchedulingPolicy(value WKInactiveSchedulingPolicy) {
	objc.Send[struct{}](p.ID, objc.Sel("setInactiveSchedulingPolicy:"), value)
}

// A Boolean value that indicates whether JavaScript can open windows without
// user interaction.
//
// # Discussion
//
// The default value is false in iOS and true in macOS.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/javaScriptCanOpenWindowsAutomatically
func (p WKPreferences) JavaScriptCanOpenWindowsAutomatically() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("javaScriptCanOpenWindowsAutomatically"))
	return rv
}
func (p WKPreferences) SetJavaScriptCanOpenWindowsAutomatically(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setJavaScriptCanOpenWindowsAutomatically:"), value)
}

// A Boolean that indicates whether to apply site-specific compatibility
// workarounds.
//
// # Discussion
//
// The default value for this preference is true.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/isSiteSpecificQuirksModeEnabled
func (p WKPreferences) IsSiteSpecificQuirksModeEnabled() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("isSiteSpecificQuirksModeEnabled"))
	return rv
}
func (p WKPreferences) SetSiteSpecificQuirksModeEnabled(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setSiteSpecificQuirksModeEnabled:"), value)
}

// A Boolean value that indicates whether the web view shows warnings for
// suspected fraudulent content, such as malware or phishing attemps.
//
// # Discussion
//
// The default value of this property is true.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/isFraudulentWebsiteWarningEnabled
func (p WKPreferences) IsFraudulentWebsiteWarningEnabled() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("isFraudulentWebsiteWarningEnabled"))
	return rv
}
func (p WKPreferences) SetFraudulentWebsiteWarningEnabled(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setFraudulentWebsiteWarningEnabled:"), value)
}

// A Boolean value that indicates whether Java is enabled.
//
// # Discussion
//
// The default value is false.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/javaEnabled
func (p WKPreferences) JavaEnabled() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("javaEnabled"))
	return rv
}
func (p WKPreferences) SetJavaEnabled(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setJavaEnabled:"), value)
}

// A Boolean value that indicates whether JavaScript is enabled.
//
// # Discussion
//
// The default value is true. Setting this property to false disables
// JavaScripts that are loaded or executed by the webpage. This setting does
// not affect user scripts. See [WKUserContentController].
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/javaScriptEnabled
func (p WKPreferences) JavaScriptEnabled() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("javaScriptEnabled"))
	return rv
}
func (p WKPreferences) SetJavaScriptEnabled(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setJavaScriptEnabled:"), value)
}

// A Boolean value that indicates whether plug-ins are enabled.
//
// # Discussion
//
// The default value is false.
//
// See: https://developer.apple.com/documentation/WebKit/WKPreferences/plugInsEnabled
func (p WKPreferences) PlugInsEnabled() bool {
	rv := objc.Send[bool](p.ID, objc.Sel("plugInsEnabled"))
	return rv
}
func (p WKPreferences) SetPlugInsEnabled(value bool) {
	objc.Send[struct{}](p.ID, objc.Sel("setPlugInsEnabled:"), value)
}
