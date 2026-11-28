// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [WebView] class.
var (
	_WebViewClass     WebViewClass
	_WebViewClassOnce sync.Once
)

func getWebViewClass() WebViewClass {
	_WebViewClassOnce.Do(func() {
		_WebViewClass = WebViewClass{class: objc.GetClass("WebView")}
	})
	return _WebViewClass
}

// GetWebViewClass returns the class object for WebView.
func GetWebViewClass() WebViewClass {
	return getWebViewClass()
}

type WebViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (wc WebViewClass) Class() objc.Class {
	return wc.class
}

// Alloc allocates memory for a new instance of the class.
func (wc WebViewClass) Alloc() WebView {
	rv := objc.Send[WebView](objc.ID(wc.class), objc.Sel("alloc"))
	return rv
}

// [WebView] is the core view class in the WebKit framework that manages
// interactions between the [WebFrame] and [WebFrameView] classes. To embed
// web content in your application, you just create a [WebView] object, attach
// it to a window, and send a [load(_:)] message to its main frame.
//
// # Overview
//
// Behind the scenes, [WebFrame] objects encapsulate the content contained in
// a single frame element. A hierarchy of [WebFrame] objects is used to model
// an entire webpage where the root is called the main frame. There is a
// [WebFrameView] object per [WebFrame] object used to display the frame
// content. Therefore, there is a parallel hierarchy of [WebFrameView] objects
// used to render an entire page. The [WebView] object is also the parent view
// of this hierarchy. You do not need to create [WebFrame] and [WebFrameView]
// objects directly. These objects are automatically created when the page
// loads, either programmatically or by the user clicking a link.
//
// You customize your embedded web content by implementing [WebView] delegates
// to handle certain aspects of the process. [WebView] objects have multiple
// delegates because the process of loading a webpage is asynchronous and
// complicated if errors occur. All the [WebView] delegates use informal
// protocols so you only need to implement only the delegates and methods that
// define the behavior you wish to change—default implementations are
// already provided.
//
// For example, you might want to implement the frame load and resource load
// delegates to monitor the load progress and display status messages.
// Applications that use multiple windows may want to implement a user
// interface delegate. See the individual informal delegate protocols for more
// details: [WebFrameLoadDelegate], [WebPolicyDelegate],
// [WebResourceLoadDelegate], and [WebUIDelegate].
//
// Another way to monitor load progress with less control is to observe the
// [WebViewProgressEstimateChangedNotification],
// [WebViewProgressFinishedNotification], and
// [WebViewProgressStartedNotification] notifications. For example, you could
// observe these notifications to implement a simple progress indicator in
// your application. You update the progress indicator by invoking the
// [WebView.EstimatedProgress] method to get an estimate of the amount of
// content that is currently loaded.
//
// A [WebView] object is intended to support most features you would expect in
// a web browser except that it doesn’t implement the specific user
// interface for those features. You are responsible for implementing the user
// interface objects such as status bars, toolbars, buttons, and text fields.
// For example, a [WebView] object manages a back-forward list by default, and
// has [WebView.GoBack] and [WebView.GoForward] action methods. It is your
// responsibility to create the buttons that would send theses action
// messages. Note, there is some overhead in maintaining a back-forward list
// and page cache, so you should disable it if your application doesn’t use
// it.
//
// You use a [WebPreferences] object to encapsulate the preferences of a
// [WebView] object, such as the font, text encoding, and image settings. You
// can modify the preferences for individual [WebView] objects or specify a
// shared [WebPreferences] object using the [WebView.PreferencesIdentifier]
// method. Use the [WebPreferences.Autosaves] [WebPreferences] method to
// specify whether the preferences should be automatically saved to the user
// defaults database.
//
// You can also extend WebKit by implementing your own document view and
// representation classes for specific MIME types. Use the
// [registerClass(_:representationClass:forMIMEType:)] class method to
// register your custom classes with a [WebView] object.
//
// # Closing the View
//
//   - [WebView.ShouldCloseWithWindow]: A Boolean that indicates whether the web view should close when its window or host window closes.
//   - [WebView.SetShouldCloseWithWindow]
//
// # Getting the Main Frame
//
//   - [WebView.MainFrame]: The main frame, the root of the web frame hierarchy for this page.
//
// # Loading Content
//
//   - [WebView.StopLoading]: An action method that stops the loading of any web frame content managed by the receiver.
//   - [WebView.TakeStringURLFrom]: Sets the receiver’s current location by obtaining a URL string from the sender.
//   - [WebView.Reload]: An action method that reloads the current page.
//   - [WebView.ReloadFromOrigin]: Action method that performs an end-to-end revalidation using cache-validating conditionals if possible.
//   - [WebView.EstimatedProgress]: An estimate, as a percentage, of the amount of content that is currently loaded.
//
// # Drawing
//
//   - [WebView.DrawsBackground]: A Boolean that indicates whether the web view draws a background.
//   - [WebView.SetDrawsBackground]
//   - [WebView.ShouldUpdateWhileOffscreen]: A Boolean that inidicates whether the web view should update even when it is not in a window that is currently visible.
//   - [WebView.SetShouldUpdateWhileOffscreen]
//
// # Moving Back and Forward
//
//   - [WebView.BackForwardList]: The receiver’s back-forward list.
//   - [WebView.CanGoBack]: A Boolean that indicates whether the previous location can be loaded.
//   - [WebView.GoBack]: An action method that loads the previous location in the back-forward list.
//   - [WebView.CanGoForward]: A Boolean that indicates whether the next location can be loaded.
//   - [WebView.GoForward]: An action method that loads the next location in the back-forward list.
//
// # Changing the Text Size
//
//   - [WebView.CanMakeTextLarger]: A Boolean that indicates whether the text can be made larger.
//   - [WebView.MakeTextLarger]: Action method that increases the text size by one unit.
//   - [WebView.CanMakeTextSmaller]: A Boolean that indicates whether the text can be made smaller.
//   - [WebView.MakeTextSmaller]: Action method that reduces the text size by one unit.
//
// # Getting and Setting Delegates
//
//   - [WebView.DownloadDelegate]: The receiver’s download delegate.
//   - [WebView.SetDownloadDelegate]
//   - [WebView.FrameLoadDelegate]: The receiver’s frame load delegate.
//   - [WebView.SetFrameLoadDelegate]
//   - [WebView.PolicyDelegate]: The receiver’s policy delegate.
//   - [WebView.SetPolicyDelegate]
//   - [WebView.ResourceLoadDelegate]: The receiver’s resource load delegate.
//   - [WebView.SetResourceLoadDelegate]
//   - [WebView.UIDelegate]: The receiver’s user interface delegate.
//   - [WebView.SetUIDelegate]
//
// # Getting and Setting the Window
//
//   - [WebView.HostWindow]: The receiver’s host window.
//   - [WebView.SetHostWindow]
//
// # Getting and Setting Preferences
//
//   - [WebView.Preferences]: The receiver’s preferences.
//   - [WebView.SetPreferences]
//   - [WebView.PreferencesIdentifier]: The identifier of the receiver’s preferences.
//   - [WebView.SetPreferencesIdentifier]
//
// # Getting and Setting Frame Contents
//
//   - [WebView.IsLoading]: A Boolean that indicates whether the web view is loading content.
//   - [WebView.SelectedFrame]: The frame with the active selection.
//   - [WebView.MainFrameURL]: The URL that the main frame loads.
//   - [WebView.SetMainFrameURL]
//   - [WebView.MainFrameTitle]: The HTML title of the loaded page.
//   - [WebView.MainFrameIcon]: The site’s favicon.
//   - [WebView.MainFrameDocument]: The DOM document for the main frame.
//
// # Getting and Setting Content Information
//
//   - [WebView.SupportsTextEncoding]: A Boolean that indicates whether the document view supports different text encodings.
//   - [WebView.CustomTextEncodingName]: The custom text encoding name.
//   - [WebView.SetCustomTextEncodingName]
//   - [WebView.TextSizeMultiplier]: The font size multiplier for text displayed in web frame view objects managed by the receiver.
//   - [WebView.SetTextSizeMultiplier]
//
// # Getting and Setting the Group Name
//
//   - [WebView.GroupName]: The receiver’s group name.
//   - [WebView.SetGroupName]
//
// # Getting and Setting User-agent Strings
//
//   - [WebView.ApplicationNameForUserAgent]: The receiver’s application name that is used in the user-agent string.
//   - [WebView.SetApplicationNameForUserAgent]
//   - [WebView.CustomUserAgent]: The receiver’s custom user-agent string.
//   - [WebView.SetCustomUserAgent]
//
// # Using the Pasteboard
//
//   - [WebView.PasteboardTypesForSelection]: An array of pasteboard types that can be used for the current selection of the receiver.
//
// # Cut, Copy and Paste Action Methods
//
//   - [WebView.Copy]: Action method that copies the selected content to the general pasteboard.
//   - [WebView.CopyFont]: An action method that copies font information onto the font pasteboard.
//   - [WebView.Cut]: An action method that deletes selected content and puts it on the general pasteboard.
//   - [WebView.Delete]: An action method that deletes the selected content.
//   - [WebView.Paste]: An action method that pastes content from the pasteboard at the insertion point or over the selection.
//   - [WebView.PasteFont]: An action method that pastes font information from the font pasteboard.
//   - [WebView.PasteAsPlainText]: An action method that pastes pasteboard content as plain text.
//   - [WebView.PasteAsRichText]: An action method that pastes pasteboard content into the receiver as rich text, maintaining its attributes.
//
// # Content Alignment Action Methods
//
//   - [WebView.AlignCenter]: An action method that applies center alignment to selected content or all content if there’s no selection.
//   - [WebView.AlignJustified]: An action method that applies full justification to selected content or all content if there’s no selection.
//   - [WebView.AlignLeft]: An action method that applies left justification to selected content or all content if there’s no selection.
//   - [WebView.AlignRight]: An action method that applies right justification to selected content or all content if there is no selection.
//
// # Changing the Font, Color and Other Attributes When Editing
//
//   - [WebView.ChangeFont]: An action method that changes the font of the selection, or all content if there is no selection.
//   - [WebView.ChangeAttributes]: An action method that changes the attributes of the current selection.
//   - [WebView.ChangeDocumentBackgroundColor]: Sets the background color of the selected content.
//   - [WebView.ChangeColor]: Sets the color of the selected content.
//
// # Spell-checking Action Methods
//
//   - [WebView.CheckSpelling]: An action method that searches for a misspelled word in the receiver.
//   - [WebView.ShowGuessPanel]: An action method that shows a spelling correction panel.
//
// # Find Panel Action Method
//
//   - [WebView.PerformFindPanelAction]: An action method that opens the Find menu and Find panel.
//
// # Controlling Speakable Text
//
//   - [WebView.StartSpeaking]: An action method that starts speaking the selected text or all text if there’s no selection.
//   - [WebView.StopSpeaking]: An action method that stops speaking that is in progress.
//
// # Getting and Setting Document Editing Attributes
//
//   - [WebView.IsEditable]: A Boolean that indicates whether the user is allowed to edit the document.
//   - [WebView.SetEditable]
//   - [WebView.SmartInsertDeleteEnabled]: A Boolean that indicates whether smart-space insertion and deletion is enabled.
//   - [WebView.SetSmartInsertDeleteEnabled]
//   - [WebView.IsContinuousSpellCheckingEnabled]: A Boolean that indicates whether the web view has continuous spell-checking enabled.
//   - [WebView.SetContinuousSpellCheckingEnabled]
//   - [WebView.SpellCheckerDocumentTag]: The spell-checker document tag for this document.
//   - [WebView.EditingDelegate]: The receiver’s editing delegate.
//   - [WebView.SetEditingDelegate]
//   - [WebView.EditableDOMRangeForPoint]: Returns the editable DOM object located at a given point.
//
// # Editing Documents
//
//   - [WebView.ReplaceSelectionWithNode]: Replaces the receiver’s current selection with the specified DOM node.
//   - [WebView.ReplaceSelectionWithText]: Replaces the current selection with a string of text.
//   - [WebView.ReplaceSelectionWithMarkupString]: Replaces the current selection with mixed text and markup.
//   - [WebView.ReplaceSelectionWithArchive]: Replaces the current selection with an archive’s contents.
//   - [WebView.DeleteSelection]: Deletes the receiver’s current selection unless it’s collapsed.
//   - [WebView.MoveToBeginningOfSentence]: Moves the insertion point to the beginning of the current sentence.
//   - [WebView.MoveToBeginningOfSentenceAndModifySelection]: Moves the insertion point and extends the selection to the beginning of the current sentence.
//   - [WebView.MoveToEndOfSentence]: Moves the insertion point to the end of the current sentence.
//   - [WebView.MoveToEndOfSentenceAndModifySelection]: Moves the insertion point and extends the selection to the end of the current sentence.
//   - [WebView.SelectSentence]: Selects the entire sentence around the insertion point.
//   - [WebView.ToggleContinuousSpellChecking]: Toggles whether continuous spell checking is available.
//   - [WebView.ToggleSmartInsertDelete]: Toggles whether spaces around selected words are inserted or deleted to preserve proper spacing and punctuation.
//   - [WebView.CanMakeTextStandardSize]: A Boolean that indicates whether the current text size is a multiple of 1.
//   - [WebView.MakeTextStandardSize]: Resets the text size to a multiple of 1.
//   - [WebView.MaintainsInactiveSelection]: A Boolean that indicates whether the selection is maintained when focus is lost.
//
// # Selecting Content in the Document
//
//   - [WebView.SelectedDOMRange]: The range of the current selection.
//   - [WebView.SetSelectedDOMRangeAffinity]: Selects a range of nodes.
//   - [WebView.SelectionAffinity]: The current selection affinity.
//
// # Getting and Setting CSS Properties
//
//   - [WebView.ComputedStyleForElementPseudoElement]: Returns the computed style of an element and its pseudo element.
//   - [WebView.MediaStyle]: The receiver’s CSS media property.
//   - [WebView.SetMediaStyle]
//   - [WebView.TypingStyle]: The receiver’s CSS typing style.
//   - [WebView.SetTypingStyle]
//   - [WebView.StyleDeclarationWithText]: Returns the CSS style declaration for the specified text.
//   - [WebView.ApplyStyle]: Applies the CSS typing style to the current selection.
//
// # Using WebScript
//
//   - [WebView.WindowScriptObject]: The receiver’s window object from the scripting environment.
//
// # Instance Methods
//
//   - [WebView.OverWrite]
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class
//
// [load(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/load(_:)-47p2s
// [WebViewProgressEstimateChangedNotification]: https://developer.apple.com/documentation/WebKit/WebViewProgressEstimateChangedNotification
// [WebViewProgressFinishedNotification]: https://developer.apple.com/documentation/WebKit/WebViewProgressFinishedNotification
// [WebViewProgressStartedNotification]: https://developer.apple.com/documentation/WebKit/WebViewProgressStartedNotification
// [registerClass(_:representationClass:forMIMEType:)]: https://developer.apple.com/documentation/WebKit/WebView-swift.class/registerClass(_:representationClass:forMIMEType:)
type WebView struct {
	appkit.NSView
}

// WebViewFromID constructs a [WebView] from an objc.ID.
//
// [WebView] is the core view class in the WebKit framework that manages
// interactions between the [WebFrame] and [WebFrameView] classes. To embed
// web content in your application, you just create a [WebView] object, attach
// it to a window, and send a [load(_:)] message to its main frame.
//
// [load(_:)]: https://developer.apple.com/documentation/WebKit/WebFrame/load(_:)-47p2s
func WebViewFromID(id objc.ID) WebView {
	return WebView{NSView: appkit.NSViewFromID(id)}
}

// NOTE: WebView adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [WebView] class.
//
// # Closing the View
//
//   - [IWebView.ShouldCloseWithWindow]: A Boolean that indicates whether the web view should close when its window or host window closes.
//   - [IWebView.SetShouldCloseWithWindow]
//
// # Getting the Main Frame
//
//   - [IWebView.MainFrame]: The main frame, the root of the web frame hierarchy for this page.
//
// # Loading Content
//
//   - [IWebView.StopLoading]: An action method that stops the loading of any web frame content managed by the receiver.
//   - [IWebView.TakeStringURLFrom]: Sets the receiver’s current location by obtaining a URL string from the sender.
//   - [IWebView.Reload]: An action method that reloads the current page.
//   - [IWebView.ReloadFromOrigin]: Action method that performs an end-to-end revalidation using cache-validating conditionals if possible.
//   - [IWebView.EstimatedProgress]: An estimate, as a percentage, of the amount of content that is currently loaded.
//
// # Drawing
//
//   - [IWebView.DrawsBackground]: A Boolean that indicates whether the web view draws a background.
//   - [IWebView.SetDrawsBackground]
//   - [IWebView.ShouldUpdateWhileOffscreen]: A Boolean that inidicates whether the web view should update even when it is not in a window that is currently visible.
//   - [IWebView.SetShouldUpdateWhileOffscreen]
//
// # Moving Back and Forward
//
//   - [IWebView.BackForwardList]: The receiver’s back-forward list.
//   - [IWebView.CanGoBack]: A Boolean that indicates whether the previous location can be loaded.
//   - [IWebView.GoBack]: An action method that loads the previous location in the back-forward list.
//   - [IWebView.CanGoForward]: A Boolean that indicates whether the next location can be loaded.
//   - [IWebView.GoForward]: An action method that loads the next location in the back-forward list.
//
// # Changing the Text Size
//
//   - [IWebView.CanMakeTextLarger]: A Boolean that indicates whether the text can be made larger.
//   - [IWebView.MakeTextLarger]: Action method that increases the text size by one unit.
//   - [IWebView.CanMakeTextSmaller]: A Boolean that indicates whether the text can be made smaller.
//   - [IWebView.MakeTextSmaller]: Action method that reduces the text size by one unit.
//
// # Getting and Setting Delegates
//
//   - [IWebView.DownloadDelegate]: The receiver’s download delegate.
//   - [IWebView.SetDownloadDelegate]
//   - [IWebView.FrameLoadDelegate]: The receiver’s frame load delegate.
//   - [IWebView.SetFrameLoadDelegate]
//   - [IWebView.PolicyDelegate]: The receiver’s policy delegate.
//   - [IWebView.SetPolicyDelegate]
//   - [IWebView.ResourceLoadDelegate]: The receiver’s resource load delegate.
//   - [IWebView.SetResourceLoadDelegate]
//   - [IWebView.UIDelegate]: The receiver’s user interface delegate.
//   - [IWebView.SetUIDelegate]
//
// # Getting and Setting the Window
//
//   - [IWebView.HostWindow]: The receiver’s host window.
//   - [IWebView.SetHostWindow]
//
// # Getting and Setting Preferences
//
//   - [IWebView.Preferences]: The receiver’s preferences.
//   - [IWebView.SetPreferences]
//   - [IWebView.PreferencesIdentifier]: The identifier of the receiver’s preferences.
//   - [IWebView.SetPreferencesIdentifier]
//
// # Getting and Setting Frame Contents
//
//   - [IWebView.IsLoading]: A Boolean that indicates whether the web view is loading content.
//   - [IWebView.SelectedFrame]: The frame with the active selection.
//   - [IWebView.MainFrameURL]: The URL that the main frame loads.
//   - [IWebView.SetMainFrameURL]
//   - [IWebView.MainFrameTitle]: The HTML title of the loaded page.
//   - [IWebView.MainFrameIcon]: The site’s favicon.
//   - [IWebView.MainFrameDocument]: The DOM document for the main frame.
//
// # Getting and Setting Content Information
//
//   - [IWebView.SupportsTextEncoding]: A Boolean that indicates whether the document view supports different text encodings.
//   - [IWebView.CustomTextEncodingName]: The custom text encoding name.
//   - [IWebView.SetCustomTextEncodingName]
//   - [IWebView.TextSizeMultiplier]: The font size multiplier for text displayed in web frame view objects managed by the receiver.
//   - [IWebView.SetTextSizeMultiplier]
//
// # Getting and Setting the Group Name
//
//   - [IWebView.GroupName]: The receiver’s group name.
//   - [IWebView.SetGroupName]
//
// # Getting and Setting User-agent Strings
//
//   - [IWebView.ApplicationNameForUserAgent]: The receiver’s application name that is used in the user-agent string.
//   - [IWebView.SetApplicationNameForUserAgent]
//   - [IWebView.CustomUserAgent]: The receiver’s custom user-agent string.
//   - [IWebView.SetCustomUserAgent]
//
// # Using the Pasteboard
//
//   - [IWebView.PasteboardTypesForSelection]: An array of pasteboard types that can be used for the current selection of the receiver.
//
// # Cut, Copy and Paste Action Methods
//
//   - [IWebView.Copy]: Action method that copies the selected content to the general pasteboard.
//   - [IWebView.CopyFont]: An action method that copies font information onto the font pasteboard.
//   - [IWebView.Cut]: An action method that deletes selected content and puts it on the general pasteboard.
//   - [IWebView.Delete]: An action method that deletes the selected content.
//   - [IWebView.Paste]: An action method that pastes content from the pasteboard at the insertion point or over the selection.
//   - [IWebView.PasteFont]: An action method that pastes font information from the font pasteboard.
//   - [IWebView.PasteAsPlainText]: An action method that pastes pasteboard content as plain text.
//   - [IWebView.PasteAsRichText]: An action method that pastes pasteboard content into the receiver as rich text, maintaining its attributes.
//
// # Content Alignment Action Methods
//
//   - [IWebView.AlignCenter]: An action method that applies center alignment to selected content or all content if there’s no selection.
//   - [IWebView.AlignJustified]: An action method that applies full justification to selected content or all content if there’s no selection.
//   - [IWebView.AlignLeft]: An action method that applies left justification to selected content or all content if there’s no selection.
//   - [IWebView.AlignRight]: An action method that applies right justification to selected content or all content if there is no selection.
//
// # Changing the Font, Color and Other Attributes When Editing
//
//   - [IWebView.ChangeFont]: An action method that changes the font of the selection, or all content if there is no selection.
//   - [IWebView.ChangeAttributes]: An action method that changes the attributes of the current selection.
//   - [IWebView.ChangeDocumentBackgroundColor]: Sets the background color of the selected content.
//   - [IWebView.ChangeColor]: Sets the color of the selected content.
//
// # Spell-checking Action Methods
//
//   - [IWebView.CheckSpelling]: An action method that searches for a misspelled word in the receiver.
//   - [IWebView.ShowGuessPanel]: An action method that shows a spelling correction panel.
//
// # Find Panel Action Method
//
//   - [IWebView.PerformFindPanelAction]: An action method that opens the Find menu and Find panel.
//
// # Controlling Speakable Text
//
//   - [IWebView.StartSpeaking]: An action method that starts speaking the selected text or all text if there’s no selection.
//   - [IWebView.StopSpeaking]: An action method that stops speaking that is in progress.
//
// # Getting and Setting Document Editing Attributes
//
//   - [IWebView.IsEditable]: A Boolean that indicates whether the user is allowed to edit the document.
//   - [IWebView.SetEditable]
//   - [IWebView.SmartInsertDeleteEnabled]: A Boolean that indicates whether smart-space insertion and deletion is enabled.
//   - [IWebView.SetSmartInsertDeleteEnabled]
//   - [IWebView.IsContinuousSpellCheckingEnabled]: A Boolean that indicates whether the web view has continuous spell-checking enabled.
//   - [IWebView.SetContinuousSpellCheckingEnabled]
//   - [IWebView.SpellCheckerDocumentTag]: The spell-checker document tag for this document.
//   - [IWebView.EditingDelegate]: The receiver’s editing delegate.
//   - [IWebView.SetEditingDelegate]
//   - [IWebView.EditableDOMRangeForPoint]: Returns the editable DOM object located at a given point.
//
// # Editing Documents
//
//   - [IWebView.ReplaceSelectionWithNode]: Replaces the receiver’s current selection with the specified DOM node.
//   - [IWebView.ReplaceSelectionWithText]: Replaces the current selection with a string of text.
//   - [IWebView.ReplaceSelectionWithMarkupString]: Replaces the current selection with mixed text and markup.
//   - [IWebView.ReplaceSelectionWithArchive]: Replaces the current selection with an archive’s contents.
//   - [IWebView.DeleteSelection]: Deletes the receiver’s current selection unless it’s collapsed.
//   - [IWebView.MoveToBeginningOfSentence]: Moves the insertion point to the beginning of the current sentence.
//   - [IWebView.MoveToBeginningOfSentenceAndModifySelection]: Moves the insertion point and extends the selection to the beginning of the current sentence.
//   - [IWebView.MoveToEndOfSentence]: Moves the insertion point to the end of the current sentence.
//   - [IWebView.MoveToEndOfSentenceAndModifySelection]: Moves the insertion point and extends the selection to the end of the current sentence.
//   - [IWebView.SelectSentence]: Selects the entire sentence around the insertion point.
//   - [IWebView.ToggleContinuousSpellChecking]: Toggles whether continuous spell checking is available.
//   - [IWebView.ToggleSmartInsertDelete]: Toggles whether spaces around selected words are inserted or deleted to preserve proper spacing and punctuation.
//   - [IWebView.CanMakeTextStandardSize]: A Boolean that indicates whether the current text size is a multiple of 1.
//   - [IWebView.MakeTextStandardSize]: Resets the text size to a multiple of 1.
//   - [IWebView.MaintainsInactiveSelection]: A Boolean that indicates whether the selection is maintained when focus is lost.
//
// # Selecting Content in the Document
//
//   - [IWebView.SelectedDOMRange]: The range of the current selection.
//   - [IWebView.SetSelectedDOMRangeAffinity]: Selects a range of nodes.
//   - [IWebView.SelectionAffinity]: The current selection affinity.
//
// # Getting and Setting CSS Properties
//
//   - [IWebView.ComputedStyleForElementPseudoElement]: Returns the computed style of an element and its pseudo element.
//   - [IWebView.MediaStyle]: The receiver’s CSS media property.
//   - [IWebView.SetMediaStyle]
//   - [IWebView.TypingStyle]: The receiver’s CSS typing style.
//   - [IWebView.SetTypingStyle]
//   - [IWebView.StyleDeclarationWithText]: Returns the CSS style declaration for the specified text.
//   - [IWebView.ApplyStyle]: Applies the CSS typing style to the current selection.
//
// # Using WebScript
//
//   - [IWebView.WindowScriptObject]: The receiver’s window object from the scripting environment.
//
// # Instance Methods
//
//   - [IWebView.OverWrite]
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class
type IWebView interface {
	appkit.INSView

	// Topic: Closing the View

	// A Boolean that indicates whether the web view should close when its window or host window closes.
	ShouldCloseWithWindow() bool
	SetShouldCloseWithWindow(value bool)

	// Topic: Getting the Main Frame

	// The main frame, the root of the web frame hierarchy for this page.
	MainFrame() IWebFrame

	// Topic: Loading Content

	// An action method that stops the loading of any web frame content managed by the receiver.
	StopLoading(sender objectivec.IObject)
	// Sets the receiver’s current location by obtaining a URL string from the sender.
	TakeStringURLFrom(sender objectivec.IObject)
	// An action method that reloads the current page.
	Reload(sender objectivec.IObject)
	// Action method that performs an end-to-end revalidation using cache-validating conditionals if possible.
	ReloadFromOrigin(sender objectivec.IObject)
	// An estimate, as a percentage, of the amount of content that is currently loaded.
	EstimatedProgress() float64

	// Topic: Drawing

	// A Boolean that indicates whether the web view draws a background.
	DrawsBackground() bool
	SetDrawsBackground(value bool)
	// A Boolean that inidicates whether the web view should update even when it is not in a window that is currently visible.
	ShouldUpdateWhileOffscreen() bool
	SetShouldUpdateWhileOffscreen(value bool)

	// Topic: Moving Back and Forward

	// The receiver’s back-forward list.
	BackForwardList() IWebBackForwardList
	// A Boolean that indicates whether the previous location can be loaded.
	CanGoBack() bool
	// An action method that loads the previous location in the back-forward list.
	GoBack(sender objectivec.IObject)
	// A Boolean that indicates whether the next location can be loaded.
	CanGoForward() bool
	// An action method that loads the next location in the back-forward list.
	GoForward(sender objectivec.IObject)

	// Topic: Changing the Text Size

	// A Boolean that indicates whether the text can be made larger.
	CanMakeTextLarger() bool
	// Action method that increases the text size by one unit.
	MakeTextLarger(sender objectivec.IObject)
	// A Boolean that indicates whether the text can be made smaller.
	CanMakeTextSmaller() bool
	// Action method that reduces the text size by one unit.
	MakeTextSmaller(sender objectivec.IObject)

	// Topic: Getting and Setting Delegates

	// The receiver’s download delegate.
	DownloadDelegate() WebDownloadDelegate
	SetDownloadDelegate(value WebDownloadDelegate)
	// The receiver’s frame load delegate.
	FrameLoadDelegate() WebFrameLoadDelegate
	SetFrameLoadDelegate(value WebFrameLoadDelegate)
	// The receiver’s policy delegate.
	PolicyDelegate() WebPolicyDelegate
	SetPolicyDelegate(value WebPolicyDelegate)
	// The receiver’s resource load delegate.
	ResourceLoadDelegate() WebResourceLoadDelegate
	SetResourceLoadDelegate(value WebResourceLoadDelegate)
	// The receiver’s user interface delegate.
	UIDelegate() WebUIDelegate
	SetUIDelegate(value WebUIDelegate)

	// Topic: Getting and Setting the Window

	// The receiver’s host window.
	HostWindow() appkit.NSWindow
	SetHostWindow(value appkit.NSWindow)

	// Topic: Getting and Setting Preferences

	// The receiver’s preferences.
	Preferences() IWebPreferences
	SetPreferences(value IWebPreferences)
	// The identifier of the receiver’s preferences.
	PreferencesIdentifier() string
	SetPreferencesIdentifier(value string)

	// Topic: Getting and Setting Frame Contents

	// A Boolean that indicates whether the web view is loading content.
	IsLoading() bool
	// The frame with the active selection.
	SelectedFrame() IWebFrame
	// The URL that the main frame loads.
	MainFrameURL() string
	SetMainFrameURL(value string)
	// The HTML title of the loaded page.
	MainFrameTitle() string
	// The site’s favicon.
	MainFrameIcon() appkit.NSImage
	// The DOM document for the main frame.
	MainFrameDocument() IDOMDocument

	// Topic: Getting and Setting Content Information

	// A Boolean that indicates whether the document view supports different text encodings.
	SupportsTextEncoding() bool
	// The custom text encoding name.
	CustomTextEncodingName() string
	SetCustomTextEncodingName(value string)
	// The font size multiplier for text displayed in web frame view objects managed by the receiver.
	TextSizeMultiplier() float32
	SetTextSizeMultiplier(value float32)

	// Topic: Getting and Setting the Group Name

	// The receiver’s group name.
	GroupName() string
	SetGroupName(value string)

	// Topic: Getting and Setting User-agent Strings

	// The receiver’s application name that is used in the user-agent string.
	ApplicationNameForUserAgent() string
	SetApplicationNameForUserAgent(value string)
	// The receiver’s custom user-agent string.
	CustomUserAgent() string
	SetCustomUserAgent(value string)

	// Topic: Using the Pasteboard

	// An array of pasteboard types that can be used for the current selection of the receiver.
	PasteboardTypesForSelection() foundation.INSArray

	// Topic: Cut, Copy and Paste Action Methods

	// Action method that copies the selected content to the general pasteboard.
	Copy(sender objectivec.IObject)
	// An action method that copies font information onto the font pasteboard.
	CopyFont(sender objectivec.IObject)
	// An action method that deletes selected content and puts it on the general pasteboard.
	Cut(sender objectivec.IObject)
	// An action method that deletes the selected content.
	Delete(sender objectivec.IObject)
	// An action method that pastes content from the pasteboard at the insertion point or over the selection.
	Paste(sender objectivec.IObject)
	// An action method that pastes font information from the font pasteboard.
	PasteFont(sender objectivec.IObject)
	// An action method that pastes pasteboard content as plain text.
	PasteAsPlainText(sender objectivec.IObject)
	// An action method that pastes pasteboard content into the receiver as rich text, maintaining its attributes.
	PasteAsRichText(sender objectivec.IObject)

	// Topic: Content Alignment Action Methods

	// An action method that applies center alignment to selected content or all content if there’s no selection.
	AlignCenter(sender objectivec.IObject)
	// An action method that applies full justification to selected content or all content if there’s no selection.
	AlignJustified(sender objectivec.IObject)
	// An action method that applies left justification to selected content or all content if there’s no selection.
	AlignLeft(sender objectivec.IObject)
	// An action method that applies right justification to selected content or all content if there is no selection.
	AlignRight(sender objectivec.IObject)

	// Topic: Changing the Font, Color and Other Attributes When Editing

	// An action method that changes the font of the selection, or all content if there is no selection.
	ChangeFont(sender objectivec.IObject)
	// An action method that changes the attributes of the current selection.
	ChangeAttributes(sender objectivec.IObject)
	// Sets the background color of the selected content.
	ChangeDocumentBackgroundColor(sender objectivec.IObject)
	// Sets the color of the selected content.
	ChangeColor(sender objectivec.IObject)

	// Topic: Spell-checking Action Methods

	// An action method that searches for a misspelled word in the receiver.
	CheckSpelling(sender objectivec.IObject)
	// An action method that shows a spelling correction panel.
	ShowGuessPanel(sender objectivec.IObject)

	// Topic: Find Panel Action Method

	// An action method that opens the Find menu and Find panel.
	PerformFindPanelAction(sender objectivec.IObject)

	// Topic: Controlling Speakable Text

	// An action method that starts speaking the selected text or all text if there’s no selection.
	StartSpeaking(sender objectivec.IObject)
	// An action method that stops speaking that is in progress.
	StopSpeaking(sender objectivec.IObject)

	// Topic: Getting and Setting Document Editing Attributes

	// A Boolean that indicates whether the user is allowed to edit the document.
	IsEditable() bool
	SetEditable(value bool)
	// A Boolean that indicates whether smart-space insertion and deletion is enabled.
	SmartInsertDeleteEnabled() bool
	SetSmartInsertDeleteEnabled(value bool)
	// A Boolean that indicates whether the web view has continuous spell-checking enabled.
	IsContinuousSpellCheckingEnabled() bool
	SetContinuousSpellCheckingEnabled(value bool)
	// The spell-checker document tag for this document.
	SpellCheckerDocumentTag() int
	// The receiver’s editing delegate.
	EditingDelegate() WebEditingDelegate
	SetEditingDelegate(value WebEditingDelegate)
	// Returns the editable DOM object located at a given point.
	EditableDOMRangeForPoint(point corefoundation.CGPoint) IDOMRange

	// Topic: Editing Documents

	// Replaces the receiver’s current selection with the specified DOM node.
	ReplaceSelectionWithNode(node IDOMNode)
	// Replaces the current selection with a string of text.
	ReplaceSelectionWithText(text string)
	// Replaces the current selection with mixed text and markup.
	ReplaceSelectionWithMarkupString(markupString string)
	// Replaces the current selection with an archive’s contents.
	ReplaceSelectionWithArchive(archive IWebArchive)
	// Deletes the receiver’s current selection unless it’s collapsed.
	DeleteSelection()
	// Moves the insertion point to the beginning of the current sentence.
	MoveToBeginningOfSentence(sender objectivec.IObject)
	// Moves the insertion point and extends the selection to the beginning of the current sentence.
	MoveToBeginningOfSentenceAndModifySelection(sender objectivec.IObject)
	// Moves the insertion point to the end of the current sentence.
	MoveToEndOfSentence(sender objectivec.IObject)
	// Moves the insertion point and extends the selection to the end of the current sentence.
	MoveToEndOfSentenceAndModifySelection(sender objectivec.IObject)
	// Selects the entire sentence around the insertion point.
	SelectSentence(sender objectivec.IObject)
	// Toggles whether continuous spell checking is available.
	ToggleContinuousSpellChecking(sender objectivec.IObject)
	// Toggles whether spaces around selected words are inserted or deleted to preserve proper spacing and punctuation.
	ToggleSmartInsertDelete(sender objectivec.IObject)
	// A Boolean that indicates whether the current text size is a multiple of 1.
	CanMakeTextStandardSize() bool
	// Resets the text size to a multiple of 1.
	MakeTextStandardSize(sender objectivec.IObject)
	// A Boolean that indicates whether the selection is maintained when focus is lost.
	MaintainsInactiveSelection() bool

	// Topic: Selecting Content in the Document

	// The range of the current selection.
	SelectedDOMRange() IDOMRange
	// Selects a range of nodes.
	SetSelectedDOMRangeAffinity(range_ IDOMRange, selectionAffinity appkit.NSSelectionAffinity)
	// The current selection affinity.
	SelectionAffinity() appkit.NSSelectionAffinity

	// Topic: Getting and Setting CSS Properties

	// Returns the computed style of an element and its pseudo element.
	ComputedStyleForElementPseudoElement(element IDOMElement, pseudoElement string) IDOMCSSStyleDeclaration
	// The receiver’s CSS media property.
	MediaStyle() string
	SetMediaStyle(value string)
	// The receiver’s CSS typing style.
	TypingStyle() IDOMCSSStyleDeclaration
	SetTypingStyle(value IDOMCSSStyleDeclaration)
	// Returns the CSS style declaration for the specified text.
	StyleDeclarationWithText(text string) IDOMCSSStyleDeclaration
	// Applies the CSS typing style to the current selection.
	ApplyStyle(style IDOMCSSStyleDeclaration)

	// Topic: Using WebScript

	// The receiver’s window object from the scripting environment.
	WindowScriptObject() IWebScriptObject

	// Topic: Instance Methods

	OverWrite(sender objectivec.IObject)
}

// Init initializes the instance.
func (w WebView) Init() WebView {
	rv := objc.Send[WebView](w.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (w WebView) Autorelease() WebView {
	rv := objc.Send[WebView](w.ID, objc.Sel("autorelease"))
	return rv
}

// NewWebView creates a new WebView instance.
func NewWebView() WebView {
	class := getWebViewClass()
	rv := objc.Send[WebView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Initializes the receiver with a frame rectangle, frame name, and group
// name.
//
// frame: The frame rectangle for the created view object.
//
// frameName: The web frame’s name. This should not be one of the predefined frame
// names (see the `WebFrame```WebFrame/findNamed(_:)“ method for a
// description of their meaning), but a custom name or a name used in HTML
// source. This parameter can be `nil`.
//
// groupName: An arbitrary identifier used to group related frames. For example,
// JavaScript running in a frame can access any other frame in the same group.
// It’s up to the application how it chooses to scope related frames. This
// parameter can be `nil`.
//
// # Return Value
//
// An initialized view object or `nil` if the object couldn’t be created.
//
// # Discussion
//
// This method is the designated initializer for the [WebView] class.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/init(frame:frameName:groupName:)
func NewWebViewWithFrameFrameNameGroupName(frame corefoundation.CGRect, frameName string, groupName string) WebView {
	instance := getWebViewClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrame:frameName:groupName:"), frame, objc.String(frameName), objc.String(groupName))
	return WebViewFromID(rv)
}

// An action method that stops the loading of any web frame content managed by
// the receiver.
//
// sender: The object that sent this message.
//
// # Discussion
//
// Stops any content in the process of being loaded by the main frame or any
// of its children frames. Does nothing if no content is being loaded.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/stopLoading(_:)
func (w WebView) StopLoading(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("stopLoading:"), sender)
}

// Sets the receiver’s current location by obtaining a URL string from the
// sender.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This method sets the receiver’s current location to the value obtained by
// sending a `stringValue` message to `sender`, then starts loading the URL
// returned by `sender`.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/takeStringURLFrom(_:)
func (w WebView) TakeStringURLFrom(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("takeStringURLFrom:"), sender)
}

// An action method that reloads the current page.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/reload(_:)
func (w WebView) Reload(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("reload:"), sender)
}

// Action method that performs an end-to-end revalidation using
// cache-validating conditionals if possible.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/reloadFromOrigin(_:)
func (w WebView) ReloadFromOrigin(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("reloadFromOrigin:"), sender)
}

// An action method that loads the previous location in the back-forward list.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This method does nothing if it is unable to move backward.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/goBack(_:)
func (w WebView) GoBack(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("goBack:"), sender)
}

// An action method that loads the next location in the back-forward list.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This method does nothing if it is unable to move forward.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/goForward(_:)
func (w WebView) GoForward(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("goForward:"), sender)
}

// Action method that increases the text size by one unit.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/makeTextLarger(_:)
func (w WebView) MakeTextLarger(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("makeTextLarger:"), sender)
}

// Action method that reduces the text size by one unit.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/makeTextSmaller(_:)
func (w WebView) MakeTextSmaller(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("makeTextSmaller:"), sender)
}

// Action method that copies the selected content to the general pasteboard.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This action method copies the selected content onto the general pasteboard,
// in as many formats as the receiver supports. For example, a plain text
// object uses [NSStringPboardType] for plain text, and a rich text object
// also uses [NSRTFPboardType].
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/copy(_:)
func (w WebView) Copy(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("copy:"), sender)
}

// An action method that copies font information onto the font pasteboard.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This action method copies the font information for the first character of
// the selection (or for the insertion point) onto the font pasteboard as
// [NSFontPboardType].
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/copyFont(_:)
func (w WebView) CopyFont(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("copyFont:"), sender)
}

// An action method that deletes selected content and puts it on the general
// pasteboard.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This action method deletes the selected content and places it onto the
// general pasteboard, in as many formats as the receiver supports. For
// example, a plain text object uses [NSStringPboardType] for plain text, and
// a rich text object also uses [NSRTFPboardType].
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/cut(_:)
func (w WebView) Cut(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("cut:"), sender)
}

// An action method that deletes the selected content.
//
// sender: The object that sent this message.
//
// # Discussion
//
// The pasteboard is unaffected by invoking this method.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/delete(_:)
func (w WebView) Delete(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("delete:"), sender)
}

// An action method that pastes content from the pasteboard at the insertion
// point or over the selection.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/paste(_:)
func (w WebView) Paste(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("paste:"), sender)
}

// An action method that pastes font information from the font pasteboard.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This action method pastes font information from the font pasteboard onto
// the selected content or insertion point of a rich text object, or over all
// text of the receiver.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/pasteFont(_:)
func (w WebView) PasteFont(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("pasteFont:"), sender)
}

// An action method that pastes pasteboard content as plain text.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/pasteAsPlainText(_:)
func (w WebView) PasteAsPlainText(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("pasteAsPlainText:"), sender)
}

// An action method that pastes pasteboard content into the receiver as rich
// text, maintaining its attributes.
//
// sender: The object that sent this message.
//
// # Discussion
//
// The text is inserted at the insertion point if there is one; otherwise, it
// replaces the selection.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/pasteAsRichText(_:)
func (w WebView) PasteAsRichText(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("pasteAsRichText:"), sender)
}

// An action method that applies center alignment to selected content or all
// content if there’s no selection.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/alignCenter(_:)
func (w WebView) AlignCenter(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("alignCenter:"), sender)
}

// An action method that applies full justification to selected content or all
// content if there’s no selection.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This method behaves similar to the [alignJustified(_:)] method in
// [NSTextView].
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/alignJustified(_:)
//
// [NSTextView]: https://developer.apple.com/documentation/AppKit/NSTextView
// [alignJustified(_:)]: https://developer.apple.com/documentation/AppKit/NSTextView/alignJustified(_:)
func (w WebView) AlignJustified(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("alignJustified:"), sender)
}

// An action method that applies left justification to selected content or all
// content if there’s no selection.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/alignLeft(_:)
func (w WebView) AlignLeft(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("alignLeft:"), sender)
}

// An action method that applies right justification to selected content or
// all content if there is no selection.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/alignRight(_:)
func (w WebView) AlignRight(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("alignRight:"), sender)
}

// An action method that changes the font of the selection, or all content if
// there is no selection.
//
// sender: The object that sent this message.
//
// # Discussion
//
// If the receiver doesn’t use the Fonts panel, this method does nothing.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/changeFont(_:)
func (w WebView) ChangeFont(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("changeFont:"), sender)
}

// An action method that changes the attributes of the current selection.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This method behaves similar to the [changeAttributes(_:)] method in
// [NSTextView].
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/changeAttributes(_:)
//
// [NSTextView]: https://developer.apple.com/documentation/AppKit/NSTextView
// [changeAttributes(_:)]: https://developer.apple.com/documentation/AppKit/NSTextView/changeAttributes(_:)
func (w WebView) ChangeAttributes(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("changeAttributes:"), sender)
}

// Sets the background color of the selected content.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This method is invoked by the [NSColorPanel] sender and behaves similar to
// the [changeDocumentBackgroundColor(_:)] method in [NSTextView].
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/changeDocumentBackgroundColor(_:)
//
// [NSTextView]: https://developer.apple.com/documentation/AppKit/NSTextView
// [changeDocumentBackgroundColor(_:)]: https://developer.apple.com/documentation/AppKit/NSTextView/changeDocumentBackgroundColor(_:)
func (w WebView) ChangeDocumentBackgroundColor(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("changeDocumentBackgroundColor:"), sender)
}

// Sets the color of the selected content.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This method is invoked by the [NSColorPanel] sender and behaves similar to
// the [changeColor(_:)] method in [NSTextView].
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/changeColor(_:)
//
// [NSTextView]: https://developer.apple.com/documentation/AppKit/NSTextView
// [changeColor(_:)]: https://developer.apple.com/documentation/AppKit/NSTextView/changeColor(_:)
func (w WebView) ChangeColor(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("changeColor:"), sender)
}

// An action method that searches for a misspelled word in the receiver.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This action method starts a search at the end of the selection and
// continues until it reaches a word suspected of being misspelled or the end
// of the content. If a word isn’t recognized by the spelling server, a
// [WebView.ShowGuessPanel] message is sent to the receiver which opens the
// Guess panel and allows the user to make a correction or add the word to the
// local dictionary.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/checkSpelling(_:)
func (w WebView) CheckSpelling(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("checkSpelling:"), sender)
}

// An action method that shows a spelling correction panel.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This action method opens the Spelling panel, allowing the user to make a
// correction during spell checking.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/showGuessPanel(_:)
func (w WebView) ShowGuessPanel(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("showGuessPanel:"), sender)
}

// An action method that opens the Find menu and Find panel.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This method behaves similar to the [performFindPanelAction(_:)] method in
// [NSTextView].
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/performFindPanelAction(_:)
//
// [NSTextView]: https://developer.apple.com/documentation/AppKit/NSTextView
// [performFindPanelAction(_:)]: https://developer.apple.com/documentation/AppKit/NSTextView/performFindPanelAction(_:)
func (w WebView) PerformFindPanelAction(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("performFindPanelAction:"), sender)
}

// An action method that starts speaking the selected text or all text if
// there’s no selection.
//
// sender: The object that sent this message.
//
// # Discussion
//
// Speech continues asynchronously until the end of the text or until
// terminated by invoking the [WebView.StopSpeaking] method. This method
// behaves similar to the [startSpeaking(_:)] method in [NSTextView].
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/startSpeaking(_:)
//
// [NSTextView]: https://developer.apple.com/documentation/AppKit/NSTextView
// [startSpeaking(_:)]: https://developer.apple.com/documentation/AppKit/NSTextView/startSpeaking(_:)
func (w WebView) StartSpeaking(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("startSpeaking:"), sender)
}

// An action method that stops speaking that is in progress.
//
// sender: The object that sent this message.
//
// # Discussion
//
// This action method stops speech that was previously started with
// [WebView.StartSpeaking]. This method behaves similar to the
// [stopSpeaking(_:)] method in [NSTextView].
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/stopSpeaking(_:)
//
// [NSTextView]: https://developer.apple.com/documentation/AppKit/NSTextView
// [stopSpeaking(_:)]: https://developer.apple.com/documentation/AppKit/NSTextView/stopSpeaking(_:)
func (w WebView) StopSpeaking(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("stopSpeaking:"), sender)
}

// Returns the editable DOM object located at a given point.
//
// point: The location of the editable DOM object.
//
// # Return Value
//
// A single range object of the editable DOM object located at `point` in the
// receiver’s coordinates.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/editableDOMRange(for:)
func (w WebView) EditableDOMRangeForPoint(point corefoundation.CGPoint) IDOMRange {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("editableDOMRangeForPoint:"), point)
	return DOMRangeFromID(rv)
}

// Replaces the receiver’s current selection with the specified DOM node.
//
// node: The node that replaces the current selection. If `nil`, a `NOT_FOUND_ERR`
// DOM error is thrown as an exception. Use the [WebView.DeleteSelection]
// method to delete the selection.
//
// # Discussion
//
// If the current selection is collapsed (a range is selected with the same
// nodes and offsets for the start and end) then no content is removed when
// inserting the node, and the selection is collapsed and moved to the end of
// the inserted content. If no content is selected, the node is not inserted.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/replaceSelection(with:)-5px9m
func (w WebView) ReplaceSelectionWithNode(node IDOMNode) {
	objc.Send[struct{}](w.ID, objc.Sel("replaceSelectionWithNode:"), node)
}

// Replaces the current selection with a string of text.
//
// text: The text that replaces the current selection.
//
// # Discussion
//
// If the current selection is collapsed (a range is selected with the same
// nodes and offsets for the start and end) then no content is removed when
// inserting the text, and the selection is collapsed and moved to the end of
// the inserted content. If no content is selected, the text is not inserted.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/replaceSelection(withText:)
func (w WebView) ReplaceSelectionWithText(text string) {
	objc.Send[struct{}](w.ID, objc.Sel("replaceSelectionWithText:"), objc.String(text))
}

// Replaces the current selection with mixed text and markup.
//
// markupString: The markup string that replaces the current selection.
//
// # Discussion
//
// If the current selection is collapsed (a range is selected with the same
// nodes and offsets for the start and end) then no content is removed when
// inserting the markup, and the selection is collapsed and moved to the end
// of the inserted content. If no content is selected, the markup is not
// inserted.
//
// See [HTML Clipboard Format] for a specification of the supported HTML
// markup.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/replaceSelection(withMarkupString:)
//
// [HTML Clipboard Format]: http://msdn.microsoft.com/en-us/library/aa767917.aspx
func (w WebView) ReplaceSelectionWithMarkupString(markupString string) {
	objc.Send[struct{}](w.ID, objc.Sel("replaceSelectionWithMarkupString:"), objc.String(markupString))
}

// Replaces the current selection with an archive’s contents.
//
// archive: The archive that replaces the current selection.
//
// # Discussion
//
// If the current selection is collapsed (a range is selected with the same
// nodes and offsets for the start and end) then no content is removed when
// inserting the archive, and the selection is collapsed and moved to the end
// of the inserted content. If no content is selected, the archive is not
// inserted.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/replaceSelection(with:)-3vj8l
func (w WebView) ReplaceSelectionWithArchive(archive IWebArchive) {
	objc.Send[struct{}](w.ID, objc.Sel("replaceSelectionWithArchive:"), archive)
}

// Deletes the receiver’s current selection unless it’s collapsed.
//
// # Discussion
//
// No content is removed if the current selection is collapsed (a range is
// selected with the same nodes and offsets for the start and end) or if there
// is no current selection.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/deleteSelection()
func (w WebView) DeleteSelection() {
	objc.Send[struct{}](w.ID, objc.Sel("deleteSelection"))
}

// Moves the insertion point to the beginning of the current sentence.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/moveToBeginningOfSentence(_:)
func (w WebView) MoveToBeginningOfSentence(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("moveToBeginningOfSentence:"), sender)
}

// Moves the insertion point and extends the selection to the beginning of the
// current sentence.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/moveToBeginningOfSentenceAndModifySelection(_:)
func (w WebView) MoveToBeginningOfSentenceAndModifySelection(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("moveToBeginningOfSentenceAndModifySelection:"), sender)
}

// Moves the insertion point to the end of the current sentence.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/moveToEndOfSentence(_:)
func (w WebView) MoveToEndOfSentence(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("moveToEndOfSentence:"), sender)
}

// Moves the insertion point and extends the selection to the end of the
// current sentence.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/moveToEndOfSentenceAndModifySelection(_:)
func (w WebView) MoveToEndOfSentenceAndModifySelection(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("moveToEndOfSentenceAndModifySelection:"), sender)
}

// Selects the entire sentence around the insertion point.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/selectSentence(_:)
func (w WebView) SelectSentence(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("selectSentence:"), sender)
}

// Toggles whether continuous spell checking is available.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/toggleContinuousSpellChecking(_:)
func (w WebView) ToggleContinuousSpellChecking(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("toggleContinuousSpellChecking:"), sender)
}

// Toggles whether spaces around selected words are inserted or deleted to
// preserve proper spacing and punctuation.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/toggleSmartInsertDelete(_:)
func (w WebView) ToggleSmartInsertDelete(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("toggleSmartInsertDelete:"), sender)
}

// Resets the text size to a multiple of 1.
//
// sender: The object that sent this message.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/makeTextStandardSize(_:)
func (w WebView) MakeTextStandardSize(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("makeTextStandardSize:"), sender)
}

// Selects a range of nodes.
//
// range: The range of nodes to select. If `range` is `nil`, the current selection is
// cleared. This method raises a [DOMRangeExcepton] if the range has been
// detached or refers to nodes not displayed by the receiver.
//
// selectionAffinity: See the [WebView.SelectionAffinity] property for information on selection
// affinity.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/setSelectedDOMRange(_:affinity:)
func (w WebView) SetSelectedDOMRangeAffinity(range_ IDOMRange, selectionAffinity appkit.NSSelectionAffinity) {
	objc.Send[struct{}](w.ID, objc.Sel("setSelectedDOMRange:affinity:"), range_, selectionAffinity)
}

// Returns the computed style of an element and its pseudo element.
//
// element: The element whose computed style is returned.
//
// pseudoElement: The pseudo element for `element`.
//
// # Return Value
//
// An immutable object describing the computed style of `element` and
// `pseudoElement` according to the Cascading Style Sheets Specification at
// `http://www.w3.org/TR/CSS21`. Returns `nil` if the receiver doesn’t
// display `element`.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/computedStyle(for:pseudoElement:)
func (w WebView) ComputedStyleForElementPseudoElement(element IDOMElement, pseudoElement string) IDOMCSSStyleDeclaration {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("computedStyleForElement:pseudoElement:"), element, objc.String(pseudoElement))
	return DOMCSSStyleDeclarationFromID(rv)
}

// Returns the CSS style declaration for the specified text.
//
// text: The text whose style declaration is returned.
//
// # Return Value
//
// The style declaration for `text`.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/styleDeclaration(withText:)
func (w WebView) StyleDeclarationWithText(text string) IDOMCSSStyleDeclaration {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("styleDeclarationWithText:"), objc.String(text))
	return DOMCSSStyleDeclarationFromID(rv)
}

// Applies the CSS typing style to the current selection.
//
// style: The style to apply to the current selection.
//
// # Discussion
//
// This method does nothing if there is no current selection or if the current
// selection is collapsed.
//
// This method hides the complexities of applying styles to elements. If
// necessary, this method will make multiple passes over the range of the
// current selection to ensure that the requested style is applied to the
// elements in that range, and takes into account the complexities of CSS
// style application rules. This method also simplifies styling attributes so
// that the minimum number of styling directives are used to yield a given
// computed style.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/applyStyle(_:)
func (w WebView) ApplyStyle(style IDOMCSSStyleDeclaration) {
	objc.Send[struct{}](w.ID, objc.Sel("applyStyle:"), style)
}

// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/overWrite(_:)
func (w WebView) OverWrite(sender objectivec.IObject) {
	objc.Send[struct{}](w.ID, objc.Sel("overWrite:"), sender)
}

// A Boolean that indicates whether the web view should close when its window
// or host window closes.
//
// # Discussion
//
// If true, the web view should close; otherwise, it should not.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/shouldCloseWithWindow
func (w WebView) ShouldCloseWithWindow() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("shouldCloseWithWindow"))
	return rv
}
func (w WebView) SetShouldCloseWithWindow(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setShouldCloseWithWindow:"), value)
}

// The main frame, the root of the web frame hierarchy for this page.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/mainFrame
func (w WebView) MainFrame() IWebFrame {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("mainFrame"))
	return WebFrameFromID(objc.ID(rv))
}

// An estimate, as a percentage, of the amount of content that is currently
// loaded.
//
// # Discussion
//
// A number ranging from `0` to `1.0` and, once a load completes, `1.0` until
// a new load starts, at which point it resets to `0`.
//
// The value is an estimate based on the total number of bytes expected to be
// received for a document, including all its possible subresources. For more
// accurate load progress information, implement delegates conforming to the
// WebFrameLoadDelegate and WebResourceLoadDelegate informal protocols.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/estimatedProgress
func (w WebView) EstimatedProgress() float64 {
	rv := objc.Send[float64](w.ID, objc.Sel("estimatedProgress"))
	return rv
}

// A Boolean that indicates whether the web view draws a background.
//
// # Discussion
//
// If true, a default background is drawn; if false, it is not.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/drawsBackground
func (w WebView) DrawsBackground() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("drawsBackground"))
	return rv
}
func (w WebView) SetDrawsBackground(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setDrawsBackground:"), value)
}

// A Boolean that inidicates whether the web view should update even when it
// is not in a window that is currently visible.
//
// # Discussion
//
// If true, the web view updates regardless if it is visible. If false, it
// updates only if it is visible, possibly improving performance, and then
// updates automatically when it becomes visible. The default value is true.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/shouldUpdateWhileOffscreen
func (w WebView) ShouldUpdateWhileOffscreen() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("shouldUpdateWhileOffscreen"))
	return rv
}
func (w WebView) SetShouldUpdateWhileOffscreen(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setShouldUpdateWhileOffscreen:"), value)
}

// The receiver’s back-forward list.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/backForwardList
func (w WebView) BackForwardList() IWebBackForwardList {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("backForwardList"))
	return WebBackForwardListFromID(objc.ID(rv))
}

// A Boolean that indicates whether the previous location can be loaded.
//
// # Discussion
//
// true if able to move backward; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/canGoBack
func (w WebView) CanGoBack() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("canGoBack"))
	return rv
}

// A Boolean that indicates whether the next location can be loaded.
//
// # Discussion
//
// true if able to move forward; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/canGoForward
func (w WebView) CanGoForward() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("canGoForward"))
	return rv
}

// A Boolean that indicates whether the text can be made larger.
//
// # Discussion
//
// true if able to make the text larger; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/canMakeTextLarger
func (w WebView) CanMakeTextLarger() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("canMakeTextLarger"))
	return rv
}

// A Boolean that indicates whether the text can be made smaller.
//
// # Discussion
//
// true if able to make the text smaller; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/canMakeTextSmaller
func (w WebView) CanMakeTextSmaller() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("canMakeTextSmaller"))
	return rv
}

// The receiver’s download delegate.
//
// # Discussion
//
// Implements the [WebDownload] protocol.
//
// WebKit may create [WebDownload] objects automatically to handle downloads
// that start with a webpage or link.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/downloadDelegate
func (w WebView) DownloadDelegate() WebDownloadDelegate {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("downloadDelegate"))
	return WebDownloadDelegateObjectFromID(rv)
}
func (w WebView) SetDownloadDelegate(value WebDownloadDelegate) {
	objc.Send[struct{}](w.ID, objc.Sel("setDownloadDelegate:"), value)
}

// The receiver’s frame load delegate.
//
// # Discussion
//
// Conforms to the WebFrameLoadDelegate protocol.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/frameLoadDelegate
func (w WebView) FrameLoadDelegate() WebFrameLoadDelegate {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("frameLoadDelegate"))
	return WebFrameLoadDelegateObjectFromID(rv)
}
func (w WebView) SetFrameLoadDelegate(value WebFrameLoadDelegate) {
	objc.Send[struct{}](w.ID, objc.Sel("setFrameLoadDelegate:"), value)
}

// The receiver’s policy delegate.
//
// # Discussion
//
// Conforms to the WebPolicyDelegate protocol.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/policyDelegate
func (w WebView) PolicyDelegate() WebPolicyDelegate {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("policyDelegate"))
	return WebPolicyDelegateObjectFromID(rv)
}
func (w WebView) SetPolicyDelegate(value WebPolicyDelegate) {
	objc.Send[struct{}](w.ID, objc.Sel("setPolicyDelegate:"), value)
}

// The receiver’s resource load delegate.
//
// # Discussion
//
// Conforms to the WebResourceLoadDelegate protocol.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/resourceLoadDelegate
func (w WebView) ResourceLoadDelegate() WebResourceLoadDelegate {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("resourceLoadDelegate"))
	return WebResourceLoadDelegateObjectFromID(rv)
}
func (w WebView) SetResourceLoadDelegate(value WebResourceLoadDelegate) {
	objc.Send[struct{}](w.ID, objc.Sel("setResourceLoadDelegate:"), value)
}

// The receiver’s user interface delegate.
//
// # Discussion
//
// A user interface delegate that conforms to the WebUIDelegate protocol.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/uiDelegate
func (w WebView) UIDelegate() WebUIDelegate {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("UIDelegate"))
	return WebUIDelegateObjectFromID(rv)
}
func (w WebView) SetUIDelegate(value WebUIDelegate) {
	objc.Send[struct{}](w.ID, objc.Sel("setUIDelegate:"), value)
}

// The receiver’s host window.
//
// # Discussion
//
// Your application should only use this if a web view is going to be removed
// from its window temporarily, and you want the web view to continue
// operating (for example, you don’t want to interrupt a load in progress).
// Since the receiver maintains a copy of `hostWindow`, it is your
// responsibility to set the host window to `nil` before closing the window to
// avoid consuming excess memory.
//
// For example, you might use this property if you attach a web view to an
// [NSTabView] object (as in a tabbed browser implementation). The [NSTabView]
// object takes views out of the window when they are not in the active tab,
// so you need to use this before the web view is removed from its window. If
// you don’t invoke this property, plug-ins will stop operating when the web
// view is removed from its window.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/hostWindow
func (w WebView) HostWindow() appkit.NSWindow {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("hostWindow"))
	return appkit.NSWindowFromID(objc.ID(rv))
}
func (w WebView) SetHostWindow(value appkit.NSWindow) {
	objc.Send[struct{}](w.ID, objc.Sel("setHostWindow:"), value)
}

// The receiver’s preferences.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/preferences
func (w WebView) Preferences() IWebPreferences {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("preferences"))
	return WebPreferencesFromID(objc.ID(rv))
}
func (w WebView) SetPreferences(value IWebPreferences) {
	objc.Send[struct{}](w.ID, objc.Sel("setPreferences:"), value)
}

// The identifier of the receiver’s preferences.
//
// # Discussion
//
// It is fixed to the keys used to store the receiver’s preferences in the
// user defaults database. [WebView] objects can share instances of the
// [WebPreferences] class by using the same preferences identifier.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/preferencesIdentifier
func (w WebView) PreferencesIdentifier() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("preferencesIdentifier"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebView) SetPreferencesIdentifier(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setPreferencesIdentifier:"), objc.String(value))
}

// A Boolean that indicates whether the web view is loading content.
//
// # Discussion
//
// true if the web view is currently loading any resources; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/isLoading
func (w WebView) IsLoading() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("isLoading"))
	return rv
}

// The frame with the active selection.
//
// # Discussion
//
// If it doesn’t exist, the frame that contains a non-zero-length selection;
// otherwise, `nil`.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/selectedFrame
func (w WebView) SelectedFrame() IWebFrame {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("selectedFrame"))
	return WebFrameFromID(objc.ID(rv))
}

// The URL that the main frame loads.
//
// # Discussion
//
// Functionally equivalent to invoking `[[webView mainFrame] [NSURLRequest
// [NSURL URLWithString:URLString]]]`.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/mainFrameURL
func (w WebView) MainFrameURL() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("mainFrameURL"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebView) SetMainFrameURL(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setMainFrameURL:"), objc.String(value))
}

// The HTML title of the loaded page.
//
// # Discussion
//
// The HTML title of the loaded page. Returns `@""` if the loaded document is
// not HTML.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/mainFrameTitle
func (w WebView) MainFrameTitle() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("mainFrameTitle"))
	return foundation.NSStringFromID(rv).String()
}

// The site’s favicon.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/mainFrameIcon
func (w WebView) MainFrameIcon() appkit.NSImage {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("mainFrameIcon"))
	return appkit.NSImageFromID(objc.ID(rv))
}

// The DOM document for the main frame.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/mainFrameDocument
func (w WebView) MainFrameDocument() IDOMDocument {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("mainFrameDocument"))
	return DOMDocumentFromID(objc.ID(rv))
}

// A Boolean that indicates whether the document view supports different text
// encodings.
//
// # Discussion
//
// true if the receiver’s document view can support different text
// encodings; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/supportsTextEncoding
func (w WebView) SupportsTextEncoding() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("supportsTextEncoding"))
	return rv
}

// The custom text encoding name.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/customTextEncodingName
func (w WebView) CustomTextEncodingName() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("customTextEncodingName"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebView) SetCustomTextEncodingName(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setCustomTextEncodingName:"), objc.String(value))
}

// The font size multiplier for text displayed in web frame view objects
// managed by the receiver.
//
// # Discussion
//
// Measured as a fractional percentage value where `1.0` denotes 100%.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/textSizeMultiplier
func (w WebView) TextSizeMultiplier() float32 {
	rv := objc.Send[float32](w.ID, objc.Sel("textSizeMultiplier"))
	return rv
}
func (w WebView) SetTextSizeMultiplier(value float32) {
	objc.Send[struct{}](w.ID, objc.Sel("setTextSizeMultiplier:"), value)
}

// The receiver’s group name.
//
// # Discussion
//
// You might use this to set the group name of a [WebView] object after it is
// loaded from a nib file.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/groupName
func (w WebView) GroupName() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("groupName"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebView) SetGroupName(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setGroupName:"), objc.String(value))
}

// The receiver’s application name that is used in the user-agent string.
//
// # Discussion
//
// The user-agent is used by websites to identify the client browser.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/applicationNameForUserAgent
func (w WebView) ApplicationNameForUserAgent() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("applicationNameForUserAgent"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebView) SetApplicationNameForUserAgent(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setApplicationNameForUserAgent:"), objc.String(value))
}

// The receiver’s custom user-agent string.
//
// # Discussion
//
// The custom user-agent string is used for all URLs. If `nil`, then the
// receiver constructs a user-agent string that produces the best rendering
// results for each URL.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/customUserAgent
func (w WebView) CustomUserAgent() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("customUserAgent"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebView) SetCustomUserAgent(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setCustomUserAgent:"), objc.String(value))
}

// An array of pasteboard types that can be used for the current selection of
// the receiver.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/pasteboardTypesForSelection
func (w WebView) PasteboardTypesForSelection() foundation.INSArray {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("pasteboardTypesForSelection"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// A Boolean that indicates whether the user is allowed to edit the document.
//
// # Discussion
//
// true if the receiver allows the user to edit the HTML document, false if it
// doesn’t.
//
// You can change the receiver’s document programmatically regardless of
// this setting.
//
// Normally, an HTML document is not editable unless the elements within the
// document are editable. This property provides a low-level way to make the
// contents of a [WebView] object editable without altering the document or
// DOM structure.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/isEditable
func (w WebView) IsEditable() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("isEditable"))
	return rv
}
func (w WebView) SetEditable(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setEditable:"), value)
}

// A Boolean that indicates whether smart-space insertion and deletion is
// enabled.
//
// # Discussion
//
// true if the receiver inserts or deletes space around selected words so as
// to preserve proper spacing and punctuation. false if it inserts and deletes
// exactly what’s selected.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/smartInsertDeleteEnabled
func (w WebView) SmartInsertDeleteEnabled() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("smartInsertDeleteEnabled"))
	return rv
}
func (w WebView) SetSmartInsertDeleteEnabled(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setSmartInsertDeleteEnabled:"), value)
}

// A Boolean that indicates whether the web view has continuous spell-checking
// enabled.
//
// # Discussion
//
// true if the object has continuous spell-checking enabled; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/isContinuousSpellCheckingEnabled
func (w WebView) IsContinuousSpellCheckingEnabled() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("isContinuousSpellCheckingEnabled"))
	return rv
}
func (w WebView) SetContinuousSpellCheckingEnabled(value bool) {
	objc.Send[struct{}](w.ID, objc.Sel("setContinuousSpellCheckingEnabled:"), value)
}

// The spell-checker document tag for this document.
//
// # Discussion
//
// A tag identifying the receiver’s text as a document for the spell-checker
// server. See the [NSSpellChecker] and NSSpellServer class specifications for
// more information on how this tag is used.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/spellCheckerDocumentTag
//
// [NSSpellChecker]: https://developer.apple.com/documentation/AppKit/NSSpellChecker
func (w WebView) SpellCheckerDocumentTag() int {
	rv := objc.Send[int](w.ID, objc.Sel("spellCheckerDocumentTag"))
	return rv
}

// The receiver’s editing delegate.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/editingDelegate
func (w WebView) EditingDelegate() WebEditingDelegate {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("editingDelegate"))
	return WebEditingDelegateObjectFromID(rv)
}
func (w WebView) SetEditingDelegate(value WebEditingDelegate) {
	objc.Send[struct{}](w.ID, objc.Sel("setEditingDelegate:"), value)
}

// A Boolean that indicates whether the current text size is a multiple of 1.
//
// # Discussion
//
// true if the current text size is a multiple of 1; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/canMakeTextStandardSize
func (w WebView) CanMakeTextStandardSize() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("canMakeTextStandardSize"))
	return rv
}

// A Boolean that indicates whether the selection is maintained when focus is
// lost.
//
// # Discussion
//
// true if the selection is maintained when focus is lost; otherwise, false.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/maintainsInactiveSelection
func (w WebView) MaintainsInactiveSelection() bool {
	rv := objc.Send[bool](w.ID, objc.Sel("maintainsInactiveSelection"))
	return rv
}

// The range of the current selection.
//
// # Discussion
//
// `nil` if nothing is selected.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/selectedDOMRange
func (w WebView) SelectedDOMRange() IDOMRange {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("selectedDOMRange"))
	return DOMRangeFromID(objc.ID(rv))
}

// The current selection affinity.
//
// # Discussion
//
// For example, if text wraps across line boundaries, the value of this
// property indicates whether or not the insertion point appears after the
// last charactrer of the first line or before the first character of the
// following line.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/selectionAffinity
func (w WebView) SelectionAffinity() appkit.NSSelectionAffinity {
	rv := objc.Send[appkit.NSSelectionAffinity](w.ID, objc.Sel("selectionAffinity"))
	return appkit.NSSelectionAffinity(rv)
}

// The receiver’s CSS media property.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/mediaStyle
func (w WebView) MediaStyle() string {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("mediaStyle"))
	return foundation.NSStringFromID(rv).String()
}
func (w WebView) SetMediaStyle(value string) {
	objc.Send[struct{}](w.ID, objc.Sel("setMediaStyle:"), objc.String(value))
}

// The receiver’s CSS typing style.
//
// # Discussion
//
// The typing style is reset automatically when the receiver’s selection
// changes.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/typingStyle
func (w WebView) TypingStyle() IDOMCSSStyleDeclaration {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("typingStyle"))
	return DOMCSSStyleDeclarationFromID(objc.ID(rv))
}
func (w WebView) SetTypingStyle(value IDOMCSSStyleDeclaration) {
	objc.Send[struct{}](w.ID, objc.Sel("setTypingStyle:"), value)
}

// The receiver’s window object from the scripting environment.
//
// See: https://developer.apple.com/documentation/WebKit/WebView-swift.class/windowScriptObject
func (w WebView) WindowScriptObject() IWebScriptObject {
	rv := objc.Send[objc.ID](w.ID, objc.Sel("windowScriptObject"))
	return WebScriptObjectFromID(objc.ID(rv))
}
