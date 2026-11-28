// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMCSSStyleDeclaration] class.
var (
	_DOMCSSStyleDeclarationClass     DOMCSSStyleDeclarationClass
	_DOMCSSStyleDeclarationClassOnce sync.Once
)

func getDOMCSSStyleDeclarationClass() DOMCSSStyleDeclarationClass {
	_DOMCSSStyleDeclarationClassOnce.Do(func() {
		_DOMCSSStyleDeclarationClass = DOMCSSStyleDeclarationClass{class: objc.GetClass("DOMCSSStyleDeclaration")}
	})
	return _DOMCSSStyleDeclarationClass
}

// GetDOMCSSStyleDeclarationClass returns the class object for DOMCSSStyleDeclaration.
func GetDOMCSSStyleDeclarationClass() DOMCSSStyleDeclarationClass {
	return getDOMCSSStyleDeclarationClass()
}

type DOMCSSStyleDeclarationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMCSSStyleDeclarationClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMCSSStyleDeclarationClass) Alloc() DOMCSSStyleDeclaration {
	rv := objc.Send[DOMCSSStyleDeclaration](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMCSSStyleDeclaration.CssText]
//   - [DOMCSSStyleDeclaration.SetCssText]
//   - [DOMCSSStyleDeclaration.Length]
//   - [DOMCSSStyleDeclaration.ParentRule]
//
// # Instance Methods
//
//   - [DOMCSSStyleDeclaration.Azimuth]
//   - [DOMCSSStyleDeclaration.Background]
//   - [DOMCSSStyleDeclaration.BackgroundAttachment]
//   - [DOMCSSStyleDeclaration.BackgroundColor]
//   - [DOMCSSStyleDeclaration.BackgroundImage]
//   - [DOMCSSStyleDeclaration.BackgroundPosition]
//   - [DOMCSSStyleDeclaration.BackgroundRepeat]
//   - [DOMCSSStyleDeclaration.Border]
//   - [DOMCSSStyleDeclaration.BorderBottom]
//   - [DOMCSSStyleDeclaration.BorderBottomColor]
//   - [DOMCSSStyleDeclaration.BorderBottomStyle]
//   - [DOMCSSStyleDeclaration.BorderBottomWidth]
//   - [DOMCSSStyleDeclaration.BorderCollapse]
//   - [DOMCSSStyleDeclaration.BorderColor]
//   - [DOMCSSStyleDeclaration.BorderLeft]
//   - [DOMCSSStyleDeclaration.BorderLeftColor]
//   - [DOMCSSStyleDeclaration.BorderLeftStyle]
//   - [DOMCSSStyleDeclaration.BorderLeftWidth]
//   - [DOMCSSStyleDeclaration.BorderRight]
//   - [DOMCSSStyleDeclaration.BorderRightColor]
//   - [DOMCSSStyleDeclaration.BorderRightStyle]
//   - [DOMCSSStyleDeclaration.BorderRightWidth]
//   - [DOMCSSStyleDeclaration.BorderSpacing]
//   - [DOMCSSStyleDeclaration.BorderStyle]
//   - [DOMCSSStyleDeclaration.BorderTop]
//   - [DOMCSSStyleDeclaration.BorderTopColor]
//   - [DOMCSSStyleDeclaration.BorderTopStyle]
//   - [DOMCSSStyleDeclaration.BorderTopWidth]
//   - [DOMCSSStyleDeclaration.BorderWidth]
//   - [DOMCSSStyleDeclaration.Bottom]
//   - [DOMCSSStyleDeclaration.CaptionSide]
//   - [DOMCSSStyleDeclaration.Clear]
//   - [DOMCSSStyleDeclaration.Clip]
//   - [DOMCSSStyleDeclaration.Color]
//   - [DOMCSSStyleDeclaration.Content]
//   - [DOMCSSStyleDeclaration.CounterIncrement]
//   - [DOMCSSStyleDeclaration.CounterReset]
//   - [DOMCSSStyleDeclaration.CssFloat]
//   - [DOMCSSStyleDeclaration.Cue]
//   - [DOMCSSStyleDeclaration.CueAfter]
//   - [DOMCSSStyleDeclaration.CueBefore]
//   - [DOMCSSStyleDeclaration.Cursor]
//   - [DOMCSSStyleDeclaration.Direction]
//   - [DOMCSSStyleDeclaration.Display]
//   - [DOMCSSStyleDeclaration.Elevation]
//   - [DOMCSSStyleDeclaration.EmptyCells]
//   - [DOMCSSStyleDeclaration.Font]
//   - [DOMCSSStyleDeclaration.FontFamily]
//   - [DOMCSSStyleDeclaration.FontSize]
//   - [DOMCSSStyleDeclaration.FontSizeAdjust]
//   - [DOMCSSStyleDeclaration.FontStretch]
//   - [DOMCSSStyleDeclaration.FontStyle]
//   - [DOMCSSStyleDeclaration.FontVariant]
//   - [DOMCSSStyleDeclaration.FontWeight]
//   - [DOMCSSStyleDeclaration.Height]
//   - [DOMCSSStyleDeclaration.Left]
//   - [DOMCSSStyleDeclaration.LetterSpacing]
//   - [DOMCSSStyleDeclaration.LineHeight]
//   - [DOMCSSStyleDeclaration.ListStyle]
//   - [DOMCSSStyleDeclaration.ListStyleImage]
//   - [DOMCSSStyleDeclaration.ListStylePosition]
//   - [DOMCSSStyleDeclaration.ListStyleType]
//   - [DOMCSSStyleDeclaration.Margin]
//   - [DOMCSSStyleDeclaration.MarginBottom]
//   - [DOMCSSStyleDeclaration.MarginLeft]
//   - [DOMCSSStyleDeclaration.MarginRight]
//   - [DOMCSSStyleDeclaration.MarginTop]
//   - [DOMCSSStyleDeclaration.MarkerOffset]
//   - [DOMCSSStyleDeclaration.Marks]
//   - [DOMCSSStyleDeclaration.MaxHeight]
//   - [DOMCSSStyleDeclaration.MaxWidth]
//   - [DOMCSSStyleDeclaration.MinHeight]
//   - [DOMCSSStyleDeclaration.MinWidth]
//   - [DOMCSSStyleDeclaration.Orphans]
//   - [DOMCSSStyleDeclaration.Outline]
//   - [DOMCSSStyleDeclaration.OutlineColor]
//   - [DOMCSSStyleDeclaration.OutlineStyle]
//   - [DOMCSSStyleDeclaration.OutlineWidth]
//   - [DOMCSSStyleDeclaration.Overflow]
//   - [DOMCSSStyleDeclaration.Padding]
//   - [DOMCSSStyleDeclaration.PaddingBottom]
//   - [DOMCSSStyleDeclaration.PaddingLeft]
//   - [DOMCSSStyleDeclaration.PaddingRight]
//   - [DOMCSSStyleDeclaration.PaddingTop]
//   - [DOMCSSStyleDeclaration.Page]
//   - [DOMCSSStyleDeclaration.PageBreakAfter]
//   - [DOMCSSStyleDeclaration.PageBreakBefore]
//   - [DOMCSSStyleDeclaration.PageBreakInside]
//   - [DOMCSSStyleDeclaration.Pause]
//   - [DOMCSSStyleDeclaration.PauseAfter]
//   - [DOMCSSStyleDeclaration.PauseBefore]
//   - [DOMCSSStyleDeclaration.Pitch]
//   - [DOMCSSStyleDeclaration.PitchRange]
//   - [DOMCSSStyleDeclaration.PlayDuring]
//   - [DOMCSSStyleDeclaration.Position]
//   - [DOMCSSStyleDeclaration.Quotes]
//   - [DOMCSSStyleDeclaration.Richness]
//   - [DOMCSSStyleDeclaration.Right]
//   - [DOMCSSStyleDeclaration.SetAzimuth]
//   - [DOMCSSStyleDeclaration.SetBackground]
//   - [DOMCSSStyleDeclaration.SetBackgroundAttachment]
//   - [DOMCSSStyleDeclaration.SetBackgroundColor]
//   - [DOMCSSStyleDeclaration.SetBackgroundImage]
//   - [DOMCSSStyleDeclaration.SetBackgroundPosition]
//   - [DOMCSSStyleDeclaration.SetBackgroundRepeat]
//   - [DOMCSSStyleDeclaration.SetBorder]
//   - [DOMCSSStyleDeclaration.SetBorderBottom]
//   - [DOMCSSStyleDeclaration.SetBorderBottomColor]
//   - [DOMCSSStyleDeclaration.SetBorderBottomStyle]
//   - [DOMCSSStyleDeclaration.SetBorderBottomWidth]
//   - [DOMCSSStyleDeclaration.SetBorderCollapse]
//   - [DOMCSSStyleDeclaration.SetBorderColor]
//   - [DOMCSSStyleDeclaration.SetBorderLeft]
//   - [DOMCSSStyleDeclaration.SetBorderLeftColor]
//   - [DOMCSSStyleDeclaration.SetBorderLeftStyle]
//   - [DOMCSSStyleDeclaration.SetBorderLeftWidth]
//   - [DOMCSSStyleDeclaration.SetBorderRight]
//   - [DOMCSSStyleDeclaration.SetBorderRightColor]
//   - [DOMCSSStyleDeclaration.SetBorderRightStyle]
//   - [DOMCSSStyleDeclaration.SetBorderRightWidth]
//   - [DOMCSSStyleDeclaration.SetBorderSpacing]
//   - [DOMCSSStyleDeclaration.SetBorderStyle]
//   - [DOMCSSStyleDeclaration.SetBorderTop]
//   - [DOMCSSStyleDeclaration.SetBorderTopColor]
//   - [DOMCSSStyleDeclaration.SetBorderTopStyle]
//   - [DOMCSSStyleDeclaration.SetBorderTopWidth]
//   - [DOMCSSStyleDeclaration.SetBorderWidth]
//   - [DOMCSSStyleDeclaration.SetBottom]
//   - [DOMCSSStyleDeclaration.SetCaptionSide]
//   - [DOMCSSStyleDeclaration.SetClear]
//   - [DOMCSSStyleDeclaration.SetClip]
//   - [DOMCSSStyleDeclaration.SetColor]
//   - [DOMCSSStyleDeclaration.SetContent]
//   - [DOMCSSStyleDeclaration.SetCounterIncrement]
//   - [DOMCSSStyleDeclaration.SetCounterReset]
//   - [DOMCSSStyleDeclaration.SetCssFloat]
//   - [DOMCSSStyleDeclaration.SetCue]
//   - [DOMCSSStyleDeclaration.SetCueAfter]
//   - [DOMCSSStyleDeclaration.SetCueBefore]
//   - [DOMCSSStyleDeclaration.SetCursor]
//   - [DOMCSSStyleDeclaration.SetDirection]
//   - [DOMCSSStyleDeclaration.SetDisplay]
//   - [DOMCSSStyleDeclaration.SetElevation]
//   - [DOMCSSStyleDeclaration.SetEmptyCells]
//   - [DOMCSSStyleDeclaration.SetFont]
//   - [DOMCSSStyleDeclaration.SetFontFamily]
//   - [DOMCSSStyleDeclaration.SetFontSize]
//   - [DOMCSSStyleDeclaration.SetFontSizeAdjust]
//   - [DOMCSSStyleDeclaration.SetFontStretch]
//   - [DOMCSSStyleDeclaration.SetFontStyle]
//   - [DOMCSSStyleDeclaration.SetFontVariant]
//   - [DOMCSSStyleDeclaration.SetFontWeight]
//   - [DOMCSSStyleDeclaration.SetHeight]
//   - [DOMCSSStyleDeclaration.SetLeft]
//   - [DOMCSSStyleDeclaration.SetLetterSpacing]
//   - [DOMCSSStyleDeclaration.SetLineHeight]
//   - [DOMCSSStyleDeclaration.SetListStyle]
//   - [DOMCSSStyleDeclaration.SetListStyleImage]
//   - [DOMCSSStyleDeclaration.SetListStylePosition]
//   - [DOMCSSStyleDeclaration.SetListStyleType]
//   - [DOMCSSStyleDeclaration.SetMargin]
//   - [DOMCSSStyleDeclaration.SetMarginBottom]
//   - [DOMCSSStyleDeclaration.SetMarginLeft]
//   - [DOMCSSStyleDeclaration.SetMarginRight]
//   - [DOMCSSStyleDeclaration.SetMarginTop]
//   - [DOMCSSStyleDeclaration.SetMarkerOffset]
//   - [DOMCSSStyleDeclaration.SetMarks]
//   - [DOMCSSStyleDeclaration.SetMaxHeight]
//   - [DOMCSSStyleDeclaration.SetMaxWidth]
//   - [DOMCSSStyleDeclaration.SetMinHeight]
//   - [DOMCSSStyleDeclaration.SetMinWidth]
//   - [DOMCSSStyleDeclaration.SetOrphans]
//   - [DOMCSSStyleDeclaration.SetOutline]
//   - [DOMCSSStyleDeclaration.SetOutlineColor]
//   - [DOMCSSStyleDeclaration.SetOutlineStyle]
//   - [DOMCSSStyleDeclaration.SetOutlineWidth]
//   - [DOMCSSStyleDeclaration.SetOverflow]
//   - [DOMCSSStyleDeclaration.SetPadding]
//   - [DOMCSSStyleDeclaration.SetPaddingBottom]
//   - [DOMCSSStyleDeclaration.SetPaddingLeft]
//   - [DOMCSSStyleDeclaration.SetPaddingRight]
//   - [DOMCSSStyleDeclaration.SetPaddingTop]
//   - [DOMCSSStyleDeclaration.SetPage]
//   - [DOMCSSStyleDeclaration.SetPageBreakAfter]
//   - [DOMCSSStyleDeclaration.SetPageBreakBefore]
//   - [DOMCSSStyleDeclaration.SetPageBreakInside]
//   - [DOMCSSStyleDeclaration.SetPause]
//   - [DOMCSSStyleDeclaration.SetPauseAfter]
//   - [DOMCSSStyleDeclaration.SetPauseBefore]
//   - [DOMCSSStyleDeclaration.SetPitch]
//   - [DOMCSSStyleDeclaration.SetPitchRange]
//   - [DOMCSSStyleDeclaration.SetPlayDuring]
//   - [DOMCSSStyleDeclaration.SetPosition]
//   - [DOMCSSStyleDeclaration.SetQuotes]
//   - [DOMCSSStyleDeclaration.SetRichness]
//   - [DOMCSSStyleDeclaration.SetRight]
//   - [DOMCSSStyleDeclaration.SetSize]
//   - [DOMCSSStyleDeclaration.SetSpeak]
//   - [DOMCSSStyleDeclaration.SetSpeakHeader]
//   - [DOMCSSStyleDeclaration.SetSpeakNumeral]
//   - [DOMCSSStyleDeclaration.SetSpeakPunctuation]
//   - [DOMCSSStyleDeclaration.SetSpeechRate]
//   - [DOMCSSStyleDeclaration.SetStress]
//   - [DOMCSSStyleDeclaration.SetTableLayout]
//   - [DOMCSSStyleDeclaration.SetTextAlign]
//   - [DOMCSSStyleDeclaration.SetTextDecoration]
//   - [DOMCSSStyleDeclaration.SetTextIndent]
//   - [DOMCSSStyleDeclaration.SetTextShadow]
//   - [DOMCSSStyleDeclaration.SetTextTransform]
//   - [DOMCSSStyleDeclaration.SetTop]
//   - [DOMCSSStyleDeclaration.SetUnicodeBidi]
//   - [DOMCSSStyleDeclaration.SetVerticalAlign]
//   - [DOMCSSStyleDeclaration.SetVisibility]
//   - [DOMCSSStyleDeclaration.SetVoiceFamily]
//   - [DOMCSSStyleDeclaration.SetVolume]
//   - [DOMCSSStyleDeclaration.SetWhiteSpace]
//   - [DOMCSSStyleDeclaration.SetWidows]
//   - [DOMCSSStyleDeclaration.SetWidth]
//   - [DOMCSSStyleDeclaration.SetWordSpacing]
//   - [DOMCSSStyleDeclaration.SetZIndex]
//   - [DOMCSSStyleDeclaration.Size]
//   - [DOMCSSStyleDeclaration.Speak]
//   - [DOMCSSStyleDeclaration.SpeakHeader]
//   - [DOMCSSStyleDeclaration.SpeakNumeral]
//   - [DOMCSSStyleDeclaration.SpeakPunctuation]
//   - [DOMCSSStyleDeclaration.SpeechRate]
//   - [DOMCSSStyleDeclaration.Stress]
//   - [DOMCSSStyleDeclaration.TableLayout]
//   - [DOMCSSStyleDeclaration.TextAlign]
//   - [DOMCSSStyleDeclaration.TextDecoration]
//   - [DOMCSSStyleDeclaration.TextIndent]
//   - [DOMCSSStyleDeclaration.TextShadow]
//   - [DOMCSSStyleDeclaration.TextTransform]
//   - [DOMCSSStyleDeclaration.Top]
//   - [DOMCSSStyleDeclaration.UnicodeBidi]
//   - [DOMCSSStyleDeclaration.VerticalAlign]
//   - [DOMCSSStyleDeclaration.Visibility]
//   - [DOMCSSStyleDeclaration.VoiceFamily]
//   - [DOMCSSStyleDeclaration.Volume]
//   - [DOMCSSStyleDeclaration.WhiteSpace]
//   - [DOMCSSStyleDeclaration.Widows]
//   - [DOMCSSStyleDeclaration.Width]
//   - [DOMCSSStyleDeclaration.WordSpacing]
//   - [DOMCSSStyleDeclaration.ZIndex]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration
type DOMCSSStyleDeclaration struct {
	DOMObject
}

// DOMCSSStyleDeclarationFromID constructs a [DOMCSSStyleDeclaration] from an objc.ID.
func DOMCSSStyleDeclarationFromID(id objc.ID) DOMCSSStyleDeclaration {
	return DOMCSSStyleDeclaration{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMCSSStyleDeclaration adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMCSSStyleDeclaration] class.
//
// # Instance Properties
//
//   - [IDOMCSSStyleDeclaration.CssText]
//   - [IDOMCSSStyleDeclaration.SetCssText]
//   - [IDOMCSSStyleDeclaration.Length]
//   - [IDOMCSSStyleDeclaration.ParentRule]
//
// # Instance Methods
//
//   - [IDOMCSSStyleDeclaration.Azimuth]
//   - [IDOMCSSStyleDeclaration.Background]
//   - [IDOMCSSStyleDeclaration.BackgroundAttachment]
//   - [IDOMCSSStyleDeclaration.BackgroundColor]
//   - [IDOMCSSStyleDeclaration.BackgroundImage]
//   - [IDOMCSSStyleDeclaration.BackgroundPosition]
//   - [IDOMCSSStyleDeclaration.BackgroundRepeat]
//   - [IDOMCSSStyleDeclaration.Border]
//   - [IDOMCSSStyleDeclaration.BorderBottom]
//   - [IDOMCSSStyleDeclaration.BorderBottomColor]
//   - [IDOMCSSStyleDeclaration.BorderBottomStyle]
//   - [IDOMCSSStyleDeclaration.BorderBottomWidth]
//   - [IDOMCSSStyleDeclaration.BorderCollapse]
//   - [IDOMCSSStyleDeclaration.BorderColor]
//   - [IDOMCSSStyleDeclaration.BorderLeft]
//   - [IDOMCSSStyleDeclaration.BorderLeftColor]
//   - [IDOMCSSStyleDeclaration.BorderLeftStyle]
//   - [IDOMCSSStyleDeclaration.BorderLeftWidth]
//   - [IDOMCSSStyleDeclaration.BorderRight]
//   - [IDOMCSSStyleDeclaration.BorderRightColor]
//   - [IDOMCSSStyleDeclaration.BorderRightStyle]
//   - [IDOMCSSStyleDeclaration.BorderRightWidth]
//   - [IDOMCSSStyleDeclaration.BorderSpacing]
//   - [IDOMCSSStyleDeclaration.BorderStyle]
//   - [IDOMCSSStyleDeclaration.BorderTop]
//   - [IDOMCSSStyleDeclaration.BorderTopColor]
//   - [IDOMCSSStyleDeclaration.BorderTopStyle]
//   - [IDOMCSSStyleDeclaration.BorderTopWidth]
//   - [IDOMCSSStyleDeclaration.BorderWidth]
//   - [IDOMCSSStyleDeclaration.Bottom]
//   - [IDOMCSSStyleDeclaration.CaptionSide]
//   - [IDOMCSSStyleDeclaration.Clear]
//   - [IDOMCSSStyleDeclaration.Clip]
//   - [IDOMCSSStyleDeclaration.Color]
//   - [IDOMCSSStyleDeclaration.Content]
//   - [IDOMCSSStyleDeclaration.CounterIncrement]
//   - [IDOMCSSStyleDeclaration.CounterReset]
//   - [IDOMCSSStyleDeclaration.CssFloat]
//   - [IDOMCSSStyleDeclaration.Cue]
//   - [IDOMCSSStyleDeclaration.CueAfter]
//   - [IDOMCSSStyleDeclaration.CueBefore]
//   - [IDOMCSSStyleDeclaration.Cursor]
//   - [IDOMCSSStyleDeclaration.Direction]
//   - [IDOMCSSStyleDeclaration.Display]
//   - [IDOMCSSStyleDeclaration.Elevation]
//   - [IDOMCSSStyleDeclaration.EmptyCells]
//   - [IDOMCSSStyleDeclaration.Font]
//   - [IDOMCSSStyleDeclaration.FontFamily]
//   - [IDOMCSSStyleDeclaration.FontSize]
//   - [IDOMCSSStyleDeclaration.FontSizeAdjust]
//   - [IDOMCSSStyleDeclaration.FontStretch]
//   - [IDOMCSSStyleDeclaration.FontStyle]
//   - [IDOMCSSStyleDeclaration.FontVariant]
//   - [IDOMCSSStyleDeclaration.FontWeight]
//   - [IDOMCSSStyleDeclaration.Height]
//   - [IDOMCSSStyleDeclaration.Left]
//   - [IDOMCSSStyleDeclaration.LetterSpacing]
//   - [IDOMCSSStyleDeclaration.LineHeight]
//   - [IDOMCSSStyleDeclaration.ListStyle]
//   - [IDOMCSSStyleDeclaration.ListStyleImage]
//   - [IDOMCSSStyleDeclaration.ListStylePosition]
//   - [IDOMCSSStyleDeclaration.ListStyleType]
//   - [IDOMCSSStyleDeclaration.Margin]
//   - [IDOMCSSStyleDeclaration.MarginBottom]
//   - [IDOMCSSStyleDeclaration.MarginLeft]
//   - [IDOMCSSStyleDeclaration.MarginRight]
//   - [IDOMCSSStyleDeclaration.MarginTop]
//   - [IDOMCSSStyleDeclaration.MarkerOffset]
//   - [IDOMCSSStyleDeclaration.Marks]
//   - [IDOMCSSStyleDeclaration.MaxHeight]
//   - [IDOMCSSStyleDeclaration.MaxWidth]
//   - [IDOMCSSStyleDeclaration.MinHeight]
//   - [IDOMCSSStyleDeclaration.MinWidth]
//   - [IDOMCSSStyleDeclaration.Orphans]
//   - [IDOMCSSStyleDeclaration.Outline]
//   - [IDOMCSSStyleDeclaration.OutlineColor]
//   - [IDOMCSSStyleDeclaration.OutlineStyle]
//   - [IDOMCSSStyleDeclaration.OutlineWidth]
//   - [IDOMCSSStyleDeclaration.Overflow]
//   - [IDOMCSSStyleDeclaration.Padding]
//   - [IDOMCSSStyleDeclaration.PaddingBottom]
//   - [IDOMCSSStyleDeclaration.PaddingLeft]
//   - [IDOMCSSStyleDeclaration.PaddingRight]
//   - [IDOMCSSStyleDeclaration.PaddingTop]
//   - [IDOMCSSStyleDeclaration.Page]
//   - [IDOMCSSStyleDeclaration.PageBreakAfter]
//   - [IDOMCSSStyleDeclaration.PageBreakBefore]
//   - [IDOMCSSStyleDeclaration.PageBreakInside]
//   - [IDOMCSSStyleDeclaration.Pause]
//   - [IDOMCSSStyleDeclaration.PauseAfter]
//   - [IDOMCSSStyleDeclaration.PauseBefore]
//   - [IDOMCSSStyleDeclaration.Pitch]
//   - [IDOMCSSStyleDeclaration.PitchRange]
//   - [IDOMCSSStyleDeclaration.PlayDuring]
//   - [IDOMCSSStyleDeclaration.Position]
//   - [IDOMCSSStyleDeclaration.Quotes]
//   - [IDOMCSSStyleDeclaration.Richness]
//   - [IDOMCSSStyleDeclaration.Right]
//   - [IDOMCSSStyleDeclaration.SetAzimuth]
//   - [IDOMCSSStyleDeclaration.SetBackground]
//   - [IDOMCSSStyleDeclaration.SetBackgroundAttachment]
//   - [IDOMCSSStyleDeclaration.SetBackgroundColor]
//   - [IDOMCSSStyleDeclaration.SetBackgroundImage]
//   - [IDOMCSSStyleDeclaration.SetBackgroundPosition]
//   - [IDOMCSSStyleDeclaration.SetBackgroundRepeat]
//   - [IDOMCSSStyleDeclaration.SetBorder]
//   - [IDOMCSSStyleDeclaration.SetBorderBottom]
//   - [IDOMCSSStyleDeclaration.SetBorderBottomColor]
//   - [IDOMCSSStyleDeclaration.SetBorderBottomStyle]
//   - [IDOMCSSStyleDeclaration.SetBorderBottomWidth]
//   - [IDOMCSSStyleDeclaration.SetBorderCollapse]
//   - [IDOMCSSStyleDeclaration.SetBorderColor]
//   - [IDOMCSSStyleDeclaration.SetBorderLeft]
//   - [IDOMCSSStyleDeclaration.SetBorderLeftColor]
//   - [IDOMCSSStyleDeclaration.SetBorderLeftStyle]
//   - [IDOMCSSStyleDeclaration.SetBorderLeftWidth]
//   - [IDOMCSSStyleDeclaration.SetBorderRight]
//   - [IDOMCSSStyleDeclaration.SetBorderRightColor]
//   - [IDOMCSSStyleDeclaration.SetBorderRightStyle]
//   - [IDOMCSSStyleDeclaration.SetBorderRightWidth]
//   - [IDOMCSSStyleDeclaration.SetBorderSpacing]
//   - [IDOMCSSStyleDeclaration.SetBorderStyle]
//   - [IDOMCSSStyleDeclaration.SetBorderTop]
//   - [IDOMCSSStyleDeclaration.SetBorderTopColor]
//   - [IDOMCSSStyleDeclaration.SetBorderTopStyle]
//   - [IDOMCSSStyleDeclaration.SetBorderTopWidth]
//   - [IDOMCSSStyleDeclaration.SetBorderWidth]
//   - [IDOMCSSStyleDeclaration.SetBottom]
//   - [IDOMCSSStyleDeclaration.SetCaptionSide]
//   - [IDOMCSSStyleDeclaration.SetClear]
//   - [IDOMCSSStyleDeclaration.SetClip]
//   - [IDOMCSSStyleDeclaration.SetColor]
//   - [IDOMCSSStyleDeclaration.SetContent]
//   - [IDOMCSSStyleDeclaration.SetCounterIncrement]
//   - [IDOMCSSStyleDeclaration.SetCounterReset]
//   - [IDOMCSSStyleDeclaration.SetCssFloat]
//   - [IDOMCSSStyleDeclaration.SetCue]
//   - [IDOMCSSStyleDeclaration.SetCueAfter]
//   - [IDOMCSSStyleDeclaration.SetCueBefore]
//   - [IDOMCSSStyleDeclaration.SetCursor]
//   - [IDOMCSSStyleDeclaration.SetDirection]
//   - [IDOMCSSStyleDeclaration.SetDisplay]
//   - [IDOMCSSStyleDeclaration.SetElevation]
//   - [IDOMCSSStyleDeclaration.SetEmptyCells]
//   - [IDOMCSSStyleDeclaration.SetFont]
//   - [IDOMCSSStyleDeclaration.SetFontFamily]
//   - [IDOMCSSStyleDeclaration.SetFontSize]
//   - [IDOMCSSStyleDeclaration.SetFontSizeAdjust]
//   - [IDOMCSSStyleDeclaration.SetFontStretch]
//   - [IDOMCSSStyleDeclaration.SetFontStyle]
//   - [IDOMCSSStyleDeclaration.SetFontVariant]
//   - [IDOMCSSStyleDeclaration.SetFontWeight]
//   - [IDOMCSSStyleDeclaration.SetHeight]
//   - [IDOMCSSStyleDeclaration.SetLeft]
//   - [IDOMCSSStyleDeclaration.SetLetterSpacing]
//   - [IDOMCSSStyleDeclaration.SetLineHeight]
//   - [IDOMCSSStyleDeclaration.SetListStyle]
//   - [IDOMCSSStyleDeclaration.SetListStyleImage]
//   - [IDOMCSSStyleDeclaration.SetListStylePosition]
//   - [IDOMCSSStyleDeclaration.SetListStyleType]
//   - [IDOMCSSStyleDeclaration.SetMargin]
//   - [IDOMCSSStyleDeclaration.SetMarginBottom]
//   - [IDOMCSSStyleDeclaration.SetMarginLeft]
//   - [IDOMCSSStyleDeclaration.SetMarginRight]
//   - [IDOMCSSStyleDeclaration.SetMarginTop]
//   - [IDOMCSSStyleDeclaration.SetMarkerOffset]
//   - [IDOMCSSStyleDeclaration.SetMarks]
//   - [IDOMCSSStyleDeclaration.SetMaxHeight]
//   - [IDOMCSSStyleDeclaration.SetMaxWidth]
//   - [IDOMCSSStyleDeclaration.SetMinHeight]
//   - [IDOMCSSStyleDeclaration.SetMinWidth]
//   - [IDOMCSSStyleDeclaration.SetOrphans]
//   - [IDOMCSSStyleDeclaration.SetOutline]
//   - [IDOMCSSStyleDeclaration.SetOutlineColor]
//   - [IDOMCSSStyleDeclaration.SetOutlineStyle]
//   - [IDOMCSSStyleDeclaration.SetOutlineWidth]
//   - [IDOMCSSStyleDeclaration.SetOverflow]
//   - [IDOMCSSStyleDeclaration.SetPadding]
//   - [IDOMCSSStyleDeclaration.SetPaddingBottom]
//   - [IDOMCSSStyleDeclaration.SetPaddingLeft]
//   - [IDOMCSSStyleDeclaration.SetPaddingRight]
//   - [IDOMCSSStyleDeclaration.SetPaddingTop]
//   - [IDOMCSSStyleDeclaration.SetPage]
//   - [IDOMCSSStyleDeclaration.SetPageBreakAfter]
//   - [IDOMCSSStyleDeclaration.SetPageBreakBefore]
//   - [IDOMCSSStyleDeclaration.SetPageBreakInside]
//   - [IDOMCSSStyleDeclaration.SetPause]
//   - [IDOMCSSStyleDeclaration.SetPauseAfter]
//   - [IDOMCSSStyleDeclaration.SetPauseBefore]
//   - [IDOMCSSStyleDeclaration.SetPitch]
//   - [IDOMCSSStyleDeclaration.SetPitchRange]
//   - [IDOMCSSStyleDeclaration.SetPlayDuring]
//   - [IDOMCSSStyleDeclaration.SetPosition]
//   - [IDOMCSSStyleDeclaration.SetQuotes]
//   - [IDOMCSSStyleDeclaration.SetRichness]
//   - [IDOMCSSStyleDeclaration.SetRight]
//   - [IDOMCSSStyleDeclaration.SetSize]
//   - [IDOMCSSStyleDeclaration.SetSpeak]
//   - [IDOMCSSStyleDeclaration.SetSpeakHeader]
//   - [IDOMCSSStyleDeclaration.SetSpeakNumeral]
//   - [IDOMCSSStyleDeclaration.SetSpeakPunctuation]
//   - [IDOMCSSStyleDeclaration.SetSpeechRate]
//   - [IDOMCSSStyleDeclaration.SetStress]
//   - [IDOMCSSStyleDeclaration.SetTableLayout]
//   - [IDOMCSSStyleDeclaration.SetTextAlign]
//   - [IDOMCSSStyleDeclaration.SetTextDecoration]
//   - [IDOMCSSStyleDeclaration.SetTextIndent]
//   - [IDOMCSSStyleDeclaration.SetTextShadow]
//   - [IDOMCSSStyleDeclaration.SetTextTransform]
//   - [IDOMCSSStyleDeclaration.SetTop]
//   - [IDOMCSSStyleDeclaration.SetUnicodeBidi]
//   - [IDOMCSSStyleDeclaration.SetVerticalAlign]
//   - [IDOMCSSStyleDeclaration.SetVisibility]
//   - [IDOMCSSStyleDeclaration.SetVoiceFamily]
//   - [IDOMCSSStyleDeclaration.SetVolume]
//   - [IDOMCSSStyleDeclaration.SetWhiteSpace]
//   - [IDOMCSSStyleDeclaration.SetWidows]
//   - [IDOMCSSStyleDeclaration.SetWidth]
//   - [IDOMCSSStyleDeclaration.SetWordSpacing]
//   - [IDOMCSSStyleDeclaration.SetZIndex]
//   - [IDOMCSSStyleDeclaration.Size]
//   - [IDOMCSSStyleDeclaration.Speak]
//   - [IDOMCSSStyleDeclaration.SpeakHeader]
//   - [IDOMCSSStyleDeclaration.SpeakNumeral]
//   - [IDOMCSSStyleDeclaration.SpeakPunctuation]
//   - [IDOMCSSStyleDeclaration.SpeechRate]
//   - [IDOMCSSStyleDeclaration.Stress]
//   - [IDOMCSSStyleDeclaration.TableLayout]
//   - [IDOMCSSStyleDeclaration.TextAlign]
//   - [IDOMCSSStyleDeclaration.TextDecoration]
//   - [IDOMCSSStyleDeclaration.TextIndent]
//   - [IDOMCSSStyleDeclaration.TextShadow]
//   - [IDOMCSSStyleDeclaration.TextTransform]
//   - [IDOMCSSStyleDeclaration.Top]
//   - [IDOMCSSStyleDeclaration.UnicodeBidi]
//   - [IDOMCSSStyleDeclaration.VerticalAlign]
//   - [IDOMCSSStyleDeclaration.Visibility]
//   - [IDOMCSSStyleDeclaration.VoiceFamily]
//   - [IDOMCSSStyleDeclaration.Volume]
//   - [IDOMCSSStyleDeclaration.WhiteSpace]
//   - [IDOMCSSStyleDeclaration.Widows]
//   - [IDOMCSSStyleDeclaration.Width]
//   - [IDOMCSSStyleDeclaration.WordSpacing]
//   - [IDOMCSSStyleDeclaration.ZIndex]
//
// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration
type IDOMCSSStyleDeclaration interface {
	IDOMObject

	// Topic: Instance Properties

	CssText() string
	SetCssText(value string)
	Length() uint32
	ParentRule() IDOMCSSRule

	// Topic: Instance Methods

	Azimuth() string
	Background() string
	BackgroundAttachment() string
	BackgroundColor() string
	BackgroundImage() string
	BackgroundPosition() string
	BackgroundRepeat() string
	Border() string
	BorderBottom() string
	BorderBottomColor() string
	BorderBottomStyle() string
	BorderBottomWidth() string
	BorderCollapse() string
	BorderColor() string
	BorderLeft() string
	BorderLeftColor() string
	BorderLeftStyle() string
	BorderLeftWidth() string
	BorderRight() string
	BorderRightColor() string
	BorderRightStyle() string
	BorderRightWidth() string
	BorderSpacing() string
	BorderStyle() string
	BorderTop() string
	BorderTopColor() string
	BorderTopStyle() string
	BorderTopWidth() string
	BorderWidth() string
	Bottom() string
	CaptionSide() string
	Clear() string
	Clip() string
	Color() string
	Content() string
	CounterIncrement() string
	CounterReset() string
	CssFloat() string
	Cue() string
	CueAfter() string
	CueBefore() string
	Cursor() string
	Direction() string
	Display() string
	Elevation() string
	EmptyCells() string
	Font() string
	FontFamily() string
	FontSize() string
	FontSizeAdjust() string
	FontStretch() string
	FontStyle() string
	FontVariant() string
	FontWeight() string
	Height() string
	Left() string
	LetterSpacing() string
	LineHeight() string
	ListStyle() string
	ListStyleImage() string
	ListStylePosition() string
	ListStyleType() string
	Margin() string
	MarginBottom() string
	MarginLeft() string
	MarginRight() string
	MarginTop() string
	MarkerOffset() string
	Marks() string
	MaxHeight() string
	MaxWidth() string
	MinHeight() string
	MinWidth() string
	Orphans() string
	Outline() string
	OutlineColor() string
	OutlineStyle() string
	OutlineWidth() string
	Overflow() string
	Padding() string
	PaddingBottom() string
	PaddingLeft() string
	PaddingRight() string
	PaddingTop() string
	Page() string
	PageBreakAfter() string
	PageBreakBefore() string
	PageBreakInside() string
	Pause() string
	PauseAfter() string
	PauseBefore() string
	Pitch() string
	PitchRange() string
	PlayDuring() string
	Position() string
	Quotes() string
	Richness() string
	Right() string
	SetAzimuth(azimuth string)
	SetBackground(background string)
	SetBackgroundAttachment(backgroundAttachment string)
	SetBackgroundColor(backgroundColor string)
	SetBackgroundImage(backgroundImage string)
	SetBackgroundPosition(backgroundPosition string)
	SetBackgroundRepeat(backgroundRepeat string)
	SetBorder(border string)
	SetBorderBottom(borderBottom string)
	SetBorderBottomColor(borderBottomColor string)
	SetBorderBottomStyle(borderBottomStyle string)
	SetBorderBottomWidth(borderBottomWidth string)
	SetBorderCollapse(borderCollapse string)
	SetBorderColor(borderColor string)
	SetBorderLeft(borderLeft string)
	SetBorderLeftColor(borderLeftColor string)
	SetBorderLeftStyle(borderLeftStyle string)
	SetBorderLeftWidth(borderLeftWidth string)
	SetBorderRight(borderRight string)
	SetBorderRightColor(borderRightColor string)
	SetBorderRightStyle(borderRightStyle string)
	SetBorderRightWidth(borderRightWidth string)
	SetBorderSpacing(borderSpacing string)
	SetBorderStyle(borderStyle string)
	SetBorderTop(borderTop string)
	SetBorderTopColor(borderTopColor string)
	SetBorderTopStyle(borderTopStyle string)
	SetBorderTopWidth(borderTopWidth string)
	SetBorderWidth(borderWidth string)
	SetBottom(bottom string)
	SetCaptionSide(captionSide string)
	SetClear(clear string)
	SetClip(clip string)
	SetColor(color string)
	SetContent(content string)
	SetCounterIncrement(counterIncrement string)
	SetCounterReset(counterReset string)
	SetCssFloat(cssFloat string)
	SetCue(cue string)
	SetCueAfter(cueAfter string)
	SetCueBefore(cueBefore string)
	SetCursor(cursor string)
	SetDirection(direction string)
	SetDisplay(display string)
	SetElevation(elevation string)
	SetEmptyCells(emptyCells string)
	SetFont(font string)
	SetFontFamily(fontFamily string)
	SetFontSize(fontSize string)
	SetFontSizeAdjust(fontSizeAdjust string)
	SetFontStretch(fontStretch string)
	SetFontStyle(fontStyle string)
	SetFontVariant(fontVariant string)
	SetFontWeight(fontWeight string)
	SetHeight(height string)
	SetLeft(left string)
	SetLetterSpacing(letterSpacing string)
	SetLineHeight(lineHeight string)
	SetListStyle(listStyle string)
	SetListStyleImage(listStyleImage string)
	SetListStylePosition(listStylePosition string)
	SetListStyleType(listStyleType string)
	SetMargin(margin string)
	SetMarginBottom(marginBottom string)
	SetMarginLeft(marginLeft string)
	SetMarginRight(marginRight string)
	SetMarginTop(marginTop string)
	SetMarkerOffset(markerOffset string)
	SetMarks(marks string)
	SetMaxHeight(maxHeight string)
	SetMaxWidth(maxWidth string)
	SetMinHeight(minHeight string)
	SetMinWidth(minWidth string)
	SetOrphans(orphans string)
	SetOutline(outline string)
	SetOutlineColor(outlineColor string)
	SetOutlineStyle(outlineStyle string)
	SetOutlineWidth(outlineWidth string)
	SetOverflow(overflow string)
	SetPadding(padding string)
	SetPaddingBottom(paddingBottom string)
	SetPaddingLeft(paddingLeft string)
	SetPaddingRight(paddingRight string)
	SetPaddingTop(paddingTop string)
	SetPage(page string)
	SetPageBreakAfter(pageBreakAfter string)
	SetPageBreakBefore(pageBreakBefore string)
	SetPageBreakInside(pageBreakInside string)
	SetPause(pause string)
	SetPauseAfter(pauseAfter string)
	SetPauseBefore(pauseBefore string)
	SetPitch(pitch string)
	SetPitchRange(pitchRange string)
	SetPlayDuring(playDuring string)
	SetPosition(position string)
	SetQuotes(quotes string)
	SetRichness(richness string)
	SetRight(right string)
	SetSize(size string)
	SetSpeak(speak string)
	SetSpeakHeader(speakHeader string)
	SetSpeakNumeral(speakNumeral string)
	SetSpeakPunctuation(speakPunctuation string)
	SetSpeechRate(speechRate string)
	SetStress(stress string)
	SetTableLayout(tableLayout string)
	SetTextAlign(textAlign string)
	SetTextDecoration(textDecoration string)
	SetTextIndent(textIndent string)
	SetTextShadow(textShadow string)
	SetTextTransform(textTransform string)
	SetTop(top string)
	SetUnicodeBidi(unicodeBidi string)
	SetVerticalAlign(verticalAlign string)
	SetVisibility(visibility string)
	SetVoiceFamily(voiceFamily string)
	SetVolume(volume string)
	SetWhiteSpace(whiteSpace string)
	SetWidows(widows string)
	SetWidth(width string)
	SetWordSpacing(wordSpacing string)
	SetZIndex(zIndex string)
	Size() string
	Speak() string
	SpeakHeader() string
	SpeakNumeral() string
	SpeakPunctuation() string
	SpeechRate() string
	Stress() string
	TableLayout() string
	TextAlign() string
	TextDecoration() string
	TextIndent() string
	TextShadow() string
	TextTransform() string
	Top() string
	UnicodeBidi() string
	VerticalAlign() string
	Visibility() string
	VoiceFamily() string
	Volume() string
	WhiteSpace() string
	Widows() string
	Width() string
	WordSpacing() string
	ZIndex() string
}

// Init initializes the instance.
func (d DOMCSSStyleDeclaration) Init() DOMCSSStyleDeclaration {
	rv := objc.Send[DOMCSSStyleDeclaration](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMCSSStyleDeclaration) Autorelease() DOMCSSStyleDeclaration {
	rv := objc.Send[DOMCSSStyleDeclaration](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMCSSStyleDeclaration creates a new DOMCSSStyleDeclaration instance.
func NewDOMCSSStyleDeclaration() DOMCSSStyleDeclaration {
	class := getDOMCSSStyleDeclarationClass()
	rv := objc.Send[DOMCSSStyleDeclaration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/azimuth()
func (d DOMCSSStyleDeclaration) Azimuth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("azimuth"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/background()
func (d DOMCSSStyleDeclaration) Background() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("background"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/backgroundAttachment()
func (d DOMCSSStyleDeclaration) BackgroundAttachment() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("backgroundAttachment"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/backgroundColor()
func (d DOMCSSStyleDeclaration) BackgroundColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("backgroundColor"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/backgroundImage()
func (d DOMCSSStyleDeclaration) BackgroundImage() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("backgroundImage"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/backgroundPosition()
func (d DOMCSSStyleDeclaration) BackgroundPosition() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("backgroundPosition"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/backgroundRepeat()
func (d DOMCSSStyleDeclaration) BackgroundRepeat() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("backgroundRepeat"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/border()
func (d DOMCSSStyleDeclaration) Border() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("border"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderBottom()
func (d DOMCSSStyleDeclaration) BorderBottom() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderBottom"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderBottomColor()
func (d DOMCSSStyleDeclaration) BorderBottomColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderBottomColor"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderBottomStyle()
func (d DOMCSSStyleDeclaration) BorderBottomStyle() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderBottomStyle"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderBottomWidth()
func (d DOMCSSStyleDeclaration) BorderBottomWidth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderBottomWidth"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderCollapse()
func (d DOMCSSStyleDeclaration) BorderCollapse() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderCollapse"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderColor()
func (d DOMCSSStyleDeclaration) BorderColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderColor"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderLeft()
func (d DOMCSSStyleDeclaration) BorderLeft() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderLeft"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderLeftColor()
func (d DOMCSSStyleDeclaration) BorderLeftColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderLeftColor"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderLeftStyle()
func (d DOMCSSStyleDeclaration) BorderLeftStyle() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderLeftStyle"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderLeftWidth()
func (d DOMCSSStyleDeclaration) BorderLeftWidth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderLeftWidth"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderRight()
func (d DOMCSSStyleDeclaration) BorderRight() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderRight"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderRightColor()
func (d DOMCSSStyleDeclaration) BorderRightColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderRightColor"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderRightStyle()
func (d DOMCSSStyleDeclaration) BorderRightStyle() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderRightStyle"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderRightWidth()
func (d DOMCSSStyleDeclaration) BorderRightWidth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderRightWidth"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderSpacing()
func (d DOMCSSStyleDeclaration) BorderSpacing() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderSpacing"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderStyle()
func (d DOMCSSStyleDeclaration) BorderStyle() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderStyle"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderTop()
func (d DOMCSSStyleDeclaration) BorderTop() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderTop"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderTopColor()
func (d DOMCSSStyleDeclaration) BorderTopColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderTopColor"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderTopStyle()
func (d DOMCSSStyleDeclaration) BorderTopStyle() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderTopStyle"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderTopWidth()
func (d DOMCSSStyleDeclaration) BorderTopWidth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderTopWidth"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/borderWidth()
func (d DOMCSSStyleDeclaration) BorderWidth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("borderWidth"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/bottom()
func (d DOMCSSStyleDeclaration) Bottom() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("bottom"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/captionSide()
func (d DOMCSSStyleDeclaration) CaptionSide() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("captionSide"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/clear()
func (d DOMCSSStyleDeclaration) Clear() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("clear"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/clip()
func (d DOMCSSStyleDeclaration) Clip() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("clip"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/color()
func (d DOMCSSStyleDeclaration) Color() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("color"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/content()
func (d DOMCSSStyleDeclaration) Content() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("content"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/counterIncrement()
func (d DOMCSSStyleDeclaration) CounterIncrement() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("counterIncrement"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/counterReset()
func (d DOMCSSStyleDeclaration) CounterReset() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("counterReset"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/cssFloat()
func (d DOMCSSStyleDeclaration) CssFloat() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cssFloat"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/cue()
func (d DOMCSSStyleDeclaration) Cue() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cue"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/cueAfter()
func (d DOMCSSStyleDeclaration) CueAfter() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cueAfter"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/cueBefore()
func (d DOMCSSStyleDeclaration) CueBefore() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cueBefore"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/cursor()
func (d DOMCSSStyleDeclaration) Cursor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cursor"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/direction()
func (d DOMCSSStyleDeclaration) Direction() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("direction"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/display()
func (d DOMCSSStyleDeclaration) Display() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("display"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/elevation()
func (d DOMCSSStyleDeclaration) Elevation() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("elevation"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/emptyCells()
func (d DOMCSSStyleDeclaration) EmptyCells() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("emptyCells"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/font()
func (d DOMCSSStyleDeclaration) Font() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("font"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/fontFamily()
func (d DOMCSSStyleDeclaration) FontFamily() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("fontFamily"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/fontSize()
func (d DOMCSSStyleDeclaration) FontSize() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("fontSize"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/fontSizeAdjust()
func (d DOMCSSStyleDeclaration) FontSizeAdjust() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("fontSizeAdjust"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/fontStretch()
func (d DOMCSSStyleDeclaration) FontStretch() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("fontStretch"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/fontStyle()
func (d DOMCSSStyleDeclaration) FontStyle() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("fontStyle"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/fontVariant()
func (d DOMCSSStyleDeclaration) FontVariant() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("fontVariant"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/fontWeight()
func (d DOMCSSStyleDeclaration) FontWeight() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("fontWeight"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/height()
func (d DOMCSSStyleDeclaration) Height() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("height"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/left()
func (d DOMCSSStyleDeclaration) Left() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("left"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/letterSpacing()
func (d DOMCSSStyleDeclaration) LetterSpacing() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("letterSpacing"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/lineHeight()
func (d DOMCSSStyleDeclaration) LineHeight() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("lineHeight"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/listStyle()
func (d DOMCSSStyleDeclaration) ListStyle() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("listStyle"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/listStyleImage()
func (d DOMCSSStyleDeclaration) ListStyleImage() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("listStyleImage"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/listStylePosition()
func (d DOMCSSStyleDeclaration) ListStylePosition() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("listStylePosition"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/listStyleType()
func (d DOMCSSStyleDeclaration) ListStyleType() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("listStyleType"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/margin()
func (d DOMCSSStyleDeclaration) Margin() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("margin"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/marginBottom()
func (d DOMCSSStyleDeclaration) MarginBottom() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("marginBottom"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/marginLeft()
func (d DOMCSSStyleDeclaration) MarginLeft() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("marginLeft"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/marginRight()
func (d DOMCSSStyleDeclaration) MarginRight() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("marginRight"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/marginTop()
func (d DOMCSSStyleDeclaration) MarginTop() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("marginTop"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/markerOffset()
func (d DOMCSSStyleDeclaration) MarkerOffset() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("markerOffset"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/marks()
func (d DOMCSSStyleDeclaration) Marks() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("marks"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/maxHeight()
func (d DOMCSSStyleDeclaration) MaxHeight() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("maxHeight"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/maxWidth()
func (d DOMCSSStyleDeclaration) MaxWidth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("maxWidth"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/minHeight()
func (d DOMCSSStyleDeclaration) MinHeight() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("minHeight"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/minWidth()
func (d DOMCSSStyleDeclaration) MinWidth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("minWidth"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/orphans()
func (d DOMCSSStyleDeclaration) Orphans() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("orphans"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/outline()
func (d DOMCSSStyleDeclaration) Outline() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("outline"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/outlineColor()
func (d DOMCSSStyleDeclaration) OutlineColor() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("outlineColor"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/outlineStyle()
func (d DOMCSSStyleDeclaration) OutlineStyle() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("outlineStyle"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/outlineWidth()
func (d DOMCSSStyleDeclaration) OutlineWidth() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("outlineWidth"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/overflow()
func (d DOMCSSStyleDeclaration) Overflow() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("overflow"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/padding()
func (d DOMCSSStyleDeclaration) Padding() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("padding"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/paddingBottom()
func (d DOMCSSStyleDeclaration) PaddingBottom() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("paddingBottom"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/paddingLeft()
func (d DOMCSSStyleDeclaration) PaddingLeft() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("paddingLeft"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/paddingRight()
func (d DOMCSSStyleDeclaration) PaddingRight() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("paddingRight"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/paddingTop()
func (d DOMCSSStyleDeclaration) PaddingTop() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("paddingTop"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/page()
func (d DOMCSSStyleDeclaration) Page() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("page"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/pageBreakAfter()
func (d DOMCSSStyleDeclaration) PageBreakAfter() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("pageBreakAfter"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/pageBreakBefore()
func (d DOMCSSStyleDeclaration) PageBreakBefore() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("pageBreakBefore"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/pageBreakInside()
func (d DOMCSSStyleDeclaration) PageBreakInside() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("pageBreakInside"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/pause()
func (d DOMCSSStyleDeclaration) Pause() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("pause"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/pauseAfter()
func (d DOMCSSStyleDeclaration) PauseAfter() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("pauseAfter"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/pauseBefore()
func (d DOMCSSStyleDeclaration) PauseBefore() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("pauseBefore"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/pitch()
func (d DOMCSSStyleDeclaration) Pitch() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("pitch"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/pitchRange()
func (d DOMCSSStyleDeclaration) PitchRange() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("pitchRange"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/playDuring()
func (d DOMCSSStyleDeclaration) PlayDuring() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("playDuring"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/position()
func (d DOMCSSStyleDeclaration) Position() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("position"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/quotes()
func (d DOMCSSStyleDeclaration) Quotes() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("quotes"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/richness()
func (d DOMCSSStyleDeclaration) Richness() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("richness"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/right()
func (d DOMCSSStyleDeclaration) Right() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("right"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setAzimuth(_:)
func (d DOMCSSStyleDeclaration) SetAzimuth(azimuth string) {
	objc.Send[struct{}](d.ID, objc.Sel("setAzimuth:"), objc.String(azimuth))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBackground(_:)
func (d DOMCSSStyleDeclaration) SetBackground(background string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBackground:"), objc.String(background))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBackgroundAttachment(_:)
func (d DOMCSSStyleDeclaration) SetBackgroundAttachment(backgroundAttachment string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBackgroundAttachment:"), objc.String(backgroundAttachment))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBackgroundColor(_:)
func (d DOMCSSStyleDeclaration) SetBackgroundColor(backgroundColor string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBackgroundColor:"), objc.String(backgroundColor))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBackgroundImage(_:)
func (d DOMCSSStyleDeclaration) SetBackgroundImage(backgroundImage string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBackgroundImage:"), objc.String(backgroundImage))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBackgroundPosition(_:)
func (d DOMCSSStyleDeclaration) SetBackgroundPosition(backgroundPosition string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBackgroundPosition:"), objc.String(backgroundPosition))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBackgroundRepeat(_:)
func (d DOMCSSStyleDeclaration) SetBackgroundRepeat(backgroundRepeat string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBackgroundRepeat:"), objc.String(backgroundRepeat))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorder(_:)
func (d DOMCSSStyleDeclaration) SetBorder(border string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorder:"), objc.String(border))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderBottom(_:)
func (d DOMCSSStyleDeclaration) SetBorderBottom(borderBottom string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderBottom:"), objc.String(borderBottom))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderBottomColor(_:)
func (d DOMCSSStyleDeclaration) SetBorderBottomColor(borderBottomColor string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderBottomColor:"), objc.String(borderBottomColor))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderBottomStyle(_:)
func (d DOMCSSStyleDeclaration) SetBorderBottomStyle(borderBottomStyle string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderBottomStyle:"), objc.String(borderBottomStyle))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderBottomWidth(_:)
func (d DOMCSSStyleDeclaration) SetBorderBottomWidth(borderBottomWidth string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderBottomWidth:"), objc.String(borderBottomWidth))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderCollapse(_:)
func (d DOMCSSStyleDeclaration) SetBorderCollapse(borderCollapse string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderCollapse:"), objc.String(borderCollapse))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderColor(_:)
func (d DOMCSSStyleDeclaration) SetBorderColor(borderColor string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderColor:"), objc.String(borderColor))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderLeft(_:)
func (d DOMCSSStyleDeclaration) SetBorderLeft(borderLeft string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderLeft:"), objc.String(borderLeft))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderLeftColor(_:)
func (d DOMCSSStyleDeclaration) SetBorderLeftColor(borderLeftColor string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderLeftColor:"), objc.String(borderLeftColor))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderLeftStyle(_:)
func (d DOMCSSStyleDeclaration) SetBorderLeftStyle(borderLeftStyle string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderLeftStyle:"), objc.String(borderLeftStyle))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderLeftWidth(_:)
func (d DOMCSSStyleDeclaration) SetBorderLeftWidth(borderLeftWidth string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderLeftWidth:"), objc.String(borderLeftWidth))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderRight(_:)
func (d DOMCSSStyleDeclaration) SetBorderRight(borderRight string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderRight:"), objc.String(borderRight))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderRightColor(_:)
func (d DOMCSSStyleDeclaration) SetBorderRightColor(borderRightColor string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderRightColor:"), objc.String(borderRightColor))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderRightStyle(_:)
func (d DOMCSSStyleDeclaration) SetBorderRightStyle(borderRightStyle string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderRightStyle:"), objc.String(borderRightStyle))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderRightWidth(_:)
func (d DOMCSSStyleDeclaration) SetBorderRightWidth(borderRightWidth string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderRightWidth:"), objc.String(borderRightWidth))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderSpacing(_:)
func (d DOMCSSStyleDeclaration) SetBorderSpacing(borderSpacing string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderSpacing:"), objc.String(borderSpacing))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderStyle(_:)
func (d DOMCSSStyleDeclaration) SetBorderStyle(borderStyle string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderStyle:"), objc.String(borderStyle))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderTop(_:)
func (d DOMCSSStyleDeclaration) SetBorderTop(borderTop string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderTop:"), objc.String(borderTop))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderTopColor(_:)
func (d DOMCSSStyleDeclaration) SetBorderTopColor(borderTopColor string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderTopColor:"), objc.String(borderTopColor))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderTopStyle(_:)
func (d DOMCSSStyleDeclaration) SetBorderTopStyle(borderTopStyle string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderTopStyle:"), objc.String(borderTopStyle))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderTopWidth(_:)
func (d DOMCSSStyleDeclaration) SetBorderTopWidth(borderTopWidth string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderTopWidth:"), objc.String(borderTopWidth))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBorderWidth(_:)
func (d DOMCSSStyleDeclaration) SetBorderWidth(borderWidth string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBorderWidth:"), objc.String(borderWidth))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setBottom(_:)
func (d DOMCSSStyleDeclaration) SetBottom(bottom string) {
	objc.Send[struct{}](d.ID, objc.Sel("setBottom:"), objc.String(bottom))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setCaptionSide(_:)
func (d DOMCSSStyleDeclaration) SetCaptionSide(captionSide string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCaptionSide:"), objc.String(captionSide))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setClear(_:)
func (d DOMCSSStyleDeclaration) SetClear(clear string) {
	objc.Send[struct{}](d.ID, objc.Sel("setClear:"), objc.String(clear))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setClip(_:)
func (d DOMCSSStyleDeclaration) SetClip(clip string) {
	objc.Send[struct{}](d.ID, objc.Sel("setClip:"), objc.String(clip))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setColor(_:)
func (d DOMCSSStyleDeclaration) SetColor(color string) {
	objc.Send[struct{}](d.ID, objc.Sel("setColor:"), objc.String(color))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setContent(_:)
func (d DOMCSSStyleDeclaration) SetContent(content string) {
	objc.Send[struct{}](d.ID, objc.Sel("setContent:"), objc.String(content))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setCounterIncrement(_:)
func (d DOMCSSStyleDeclaration) SetCounterIncrement(counterIncrement string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCounterIncrement:"), objc.String(counterIncrement))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setCounterReset(_:)
func (d DOMCSSStyleDeclaration) SetCounterReset(counterReset string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCounterReset:"), objc.String(counterReset))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setCssFloat(_:)
func (d DOMCSSStyleDeclaration) SetCssFloat(cssFloat string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCssFloat:"), objc.String(cssFloat))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setCue(_:)
func (d DOMCSSStyleDeclaration) SetCue(cue string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCue:"), objc.String(cue))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setCueAfter(_:)
func (d DOMCSSStyleDeclaration) SetCueAfter(cueAfter string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCueAfter:"), objc.String(cueAfter))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setCueBefore(_:)
func (d DOMCSSStyleDeclaration) SetCueBefore(cueBefore string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCueBefore:"), objc.String(cueBefore))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setCursor(_:)
func (d DOMCSSStyleDeclaration) SetCursor(cursor string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCursor:"), objc.String(cursor))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setDirection(_:)
func (d DOMCSSStyleDeclaration) SetDirection(direction string) {
	objc.Send[struct{}](d.ID, objc.Sel("setDirection:"), objc.String(direction))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setDisplay(_:)
func (d DOMCSSStyleDeclaration) SetDisplay(display string) {
	objc.Send[struct{}](d.ID, objc.Sel("setDisplay:"), objc.String(display))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setElevation(_:)
func (d DOMCSSStyleDeclaration) SetElevation(elevation string) {
	objc.Send[struct{}](d.ID, objc.Sel("setElevation:"), objc.String(elevation))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setEmptyCells(_:)
func (d DOMCSSStyleDeclaration) SetEmptyCells(emptyCells string) {
	objc.Send[struct{}](d.ID, objc.Sel("setEmptyCells:"), objc.String(emptyCells))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setFont(_:)
func (d DOMCSSStyleDeclaration) SetFont(font string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFont:"), objc.String(font))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setFontFamily(_:)
func (d DOMCSSStyleDeclaration) SetFontFamily(fontFamily string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFontFamily:"), objc.String(fontFamily))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setFontSize(_:)
func (d DOMCSSStyleDeclaration) SetFontSize(fontSize string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFontSize:"), objc.String(fontSize))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setFontSizeAdjust(_:)
func (d DOMCSSStyleDeclaration) SetFontSizeAdjust(fontSizeAdjust string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFontSizeAdjust:"), objc.String(fontSizeAdjust))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setFontStretch(_:)
func (d DOMCSSStyleDeclaration) SetFontStretch(fontStretch string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFontStretch:"), objc.String(fontStretch))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setFontStyle(_:)
func (d DOMCSSStyleDeclaration) SetFontStyle(fontStyle string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFontStyle:"), objc.String(fontStyle))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setFontVariant(_:)
func (d DOMCSSStyleDeclaration) SetFontVariant(fontVariant string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFontVariant:"), objc.String(fontVariant))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setFontWeight(_:)
func (d DOMCSSStyleDeclaration) SetFontWeight(fontWeight string) {
	objc.Send[struct{}](d.ID, objc.Sel("setFontWeight:"), objc.String(fontWeight))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setHeight(_:)
func (d DOMCSSStyleDeclaration) SetHeight(height string) {
	objc.Send[struct{}](d.ID, objc.Sel("setHeight:"), objc.String(height))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setLeft(_:)
func (d DOMCSSStyleDeclaration) SetLeft(left string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLeft:"), objc.String(left))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setLetterSpacing(_:)
func (d DOMCSSStyleDeclaration) SetLetterSpacing(letterSpacing string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLetterSpacing:"), objc.String(letterSpacing))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setLineHeight(_:)
func (d DOMCSSStyleDeclaration) SetLineHeight(lineHeight string) {
	objc.Send[struct{}](d.ID, objc.Sel("setLineHeight:"), objc.String(lineHeight))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setListStyle(_:)
func (d DOMCSSStyleDeclaration) SetListStyle(listStyle string) {
	objc.Send[struct{}](d.ID, objc.Sel("setListStyle:"), objc.String(listStyle))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setListStyleImage(_:)
func (d DOMCSSStyleDeclaration) SetListStyleImage(listStyleImage string) {
	objc.Send[struct{}](d.ID, objc.Sel("setListStyleImage:"), objc.String(listStyleImage))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setListStylePosition(_:)
func (d DOMCSSStyleDeclaration) SetListStylePosition(listStylePosition string) {
	objc.Send[struct{}](d.ID, objc.Sel("setListStylePosition:"), objc.String(listStylePosition))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setListStyleType(_:)
func (d DOMCSSStyleDeclaration) SetListStyleType(listStyleType string) {
	objc.Send[struct{}](d.ID, objc.Sel("setListStyleType:"), objc.String(listStyleType))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMargin(_:)
func (d DOMCSSStyleDeclaration) SetMargin(margin string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMargin:"), objc.String(margin))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMarginBottom(_:)
func (d DOMCSSStyleDeclaration) SetMarginBottom(marginBottom string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMarginBottom:"), objc.String(marginBottom))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMarginLeft(_:)
func (d DOMCSSStyleDeclaration) SetMarginLeft(marginLeft string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMarginLeft:"), objc.String(marginLeft))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMarginRight(_:)
func (d DOMCSSStyleDeclaration) SetMarginRight(marginRight string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMarginRight:"), objc.String(marginRight))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMarginTop(_:)
func (d DOMCSSStyleDeclaration) SetMarginTop(marginTop string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMarginTop:"), objc.String(marginTop))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMarkerOffset(_:)
func (d DOMCSSStyleDeclaration) SetMarkerOffset(markerOffset string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMarkerOffset:"), objc.String(markerOffset))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMarks(_:)
func (d DOMCSSStyleDeclaration) SetMarks(marks string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMarks:"), objc.String(marks))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMaxHeight(_:)
func (d DOMCSSStyleDeclaration) SetMaxHeight(maxHeight string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMaxHeight:"), objc.String(maxHeight))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMaxWidth(_:)
func (d DOMCSSStyleDeclaration) SetMaxWidth(maxWidth string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMaxWidth:"), objc.String(maxWidth))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMinHeight(_:)
func (d DOMCSSStyleDeclaration) SetMinHeight(minHeight string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMinHeight:"), objc.String(minHeight))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setMinWidth(_:)
func (d DOMCSSStyleDeclaration) SetMinWidth(minWidth string) {
	objc.Send[struct{}](d.ID, objc.Sel("setMinWidth:"), objc.String(minWidth))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setOrphans(_:)
func (d DOMCSSStyleDeclaration) SetOrphans(orphans string) {
	objc.Send[struct{}](d.ID, objc.Sel("setOrphans:"), objc.String(orphans))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setOutline(_:)
func (d DOMCSSStyleDeclaration) SetOutline(outline string) {
	objc.Send[struct{}](d.ID, objc.Sel("setOutline:"), objc.String(outline))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setOutlineColor(_:)
func (d DOMCSSStyleDeclaration) SetOutlineColor(outlineColor string) {
	objc.Send[struct{}](d.ID, objc.Sel("setOutlineColor:"), objc.String(outlineColor))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setOutlineStyle(_:)
func (d DOMCSSStyleDeclaration) SetOutlineStyle(outlineStyle string) {
	objc.Send[struct{}](d.ID, objc.Sel("setOutlineStyle:"), objc.String(outlineStyle))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setOutlineWidth(_:)
func (d DOMCSSStyleDeclaration) SetOutlineWidth(outlineWidth string) {
	objc.Send[struct{}](d.ID, objc.Sel("setOutlineWidth:"), objc.String(outlineWidth))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setOverflow(_:)
func (d DOMCSSStyleDeclaration) SetOverflow(overflow string) {
	objc.Send[struct{}](d.ID, objc.Sel("setOverflow:"), objc.String(overflow))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPadding(_:)
func (d DOMCSSStyleDeclaration) SetPadding(padding string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPadding:"), objc.String(padding))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPaddingBottom(_:)
func (d DOMCSSStyleDeclaration) SetPaddingBottom(paddingBottom string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPaddingBottom:"), objc.String(paddingBottom))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPaddingLeft(_:)
func (d DOMCSSStyleDeclaration) SetPaddingLeft(paddingLeft string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPaddingLeft:"), objc.String(paddingLeft))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPaddingRight(_:)
func (d DOMCSSStyleDeclaration) SetPaddingRight(paddingRight string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPaddingRight:"), objc.String(paddingRight))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPaddingTop(_:)
func (d DOMCSSStyleDeclaration) SetPaddingTop(paddingTop string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPaddingTop:"), objc.String(paddingTop))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPage(_:)
func (d DOMCSSStyleDeclaration) SetPage(page string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPage:"), objc.String(page))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPageBreakAfter(_:)
func (d DOMCSSStyleDeclaration) SetPageBreakAfter(pageBreakAfter string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPageBreakAfter:"), objc.String(pageBreakAfter))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPageBreakBefore(_:)
func (d DOMCSSStyleDeclaration) SetPageBreakBefore(pageBreakBefore string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPageBreakBefore:"), objc.String(pageBreakBefore))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPageBreakInside(_:)
func (d DOMCSSStyleDeclaration) SetPageBreakInside(pageBreakInside string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPageBreakInside:"), objc.String(pageBreakInside))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPause(_:)
func (d DOMCSSStyleDeclaration) SetPause(pause string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPause:"), objc.String(pause))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPauseAfter(_:)
func (d DOMCSSStyleDeclaration) SetPauseAfter(pauseAfter string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPauseAfter:"), objc.String(pauseAfter))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPauseBefore(_:)
func (d DOMCSSStyleDeclaration) SetPauseBefore(pauseBefore string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPauseBefore:"), objc.String(pauseBefore))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPitch(_:)
func (d DOMCSSStyleDeclaration) SetPitch(pitch string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPitch:"), objc.String(pitch))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPitchRange(_:)
func (d DOMCSSStyleDeclaration) SetPitchRange(pitchRange string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPitchRange:"), objc.String(pitchRange))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPlayDuring(_:)
func (d DOMCSSStyleDeclaration) SetPlayDuring(playDuring string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPlayDuring:"), objc.String(playDuring))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setPosition(_:)
func (d DOMCSSStyleDeclaration) SetPosition(position string) {
	objc.Send[struct{}](d.ID, objc.Sel("setPosition:"), objc.String(position))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setQuotes(_:)
func (d DOMCSSStyleDeclaration) SetQuotes(quotes string) {
	objc.Send[struct{}](d.ID, objc.Sel("setQuotes:"), objc.String(quotes))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setRichness(_:)
func (d DOMCSSStyleDeclaration) SetRichness(richness string) {
	objc.Send[struct{}](d.ID, objc.Sel("setRichness:"), objc.String(richness))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setRight(_:)
func (d DOMCSSStyleDeclaration) SetRight(right string) {
	objc.Send[struct{}](d.ID, objc.Sel("setRight:"), objc.String(right))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setSize(_:)
func (d DOMCSSStyleDeclaration) SetSize(size string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSize:"), objc.String(size))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setSpeak(_:)
func (d DOMCSSStyleDeclaration) SetSpeak(speak string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSpeak:"), objc.String(speak))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setSpeakHeader(_:)
func (d DOMCSSStyleDeclaration) SetSpeakHeader(speakHeader string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSpeakHeader:"), objc.String(speakHeader))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setSpeakNumeral(_:)
func (d DOMCSSStyleDeclaration) SetSpeakNumeral(speakNumeral string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSpeakNumeral:"), objc.String(speakNumeral))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setSpeakPunctuation(_:)
func (d DOMCSSStyleDeclaration) SetSpeakPunctuation(speakPunctuation string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSpeakPunctuation:"), objc.String(speakPunctuation))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setSpeechRate(_:)
func (d DOMCSSStyleDeclaration) SetSpeechRate(speechRate string) {
	objc.Send[struct{}](d.ID, objc.Sel("setSpeechRate:"), objc.String(speechRate))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setStress(_:)
func (d DOMCSSStyleDeclaration) SetStress(stress string) {
	objc.Send[struct{}](d.ID, objc.Sel("setStress:"), objc.String(stress))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setTableLayout(_:)
func (d DOMCSSStyleDeclaration) SetTableLayout(tableLayout string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTableLayout:"), objc.String(tableLayout))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setTextAlign(_:)
func (d DOMCSSStyleDeclaration) SetTextAlign(textAlign string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTextAlign:"), objc.String(textAlign))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setTextDecoration(_:)
func (d DOMCSSStyleDeclaration) SetTextDecoration(textDecoration string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTextDecoration:"), objc.String(textDecoration))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setTextIndent(_:)
func (d DOMCSSStyleDeclaration) SetTextIndent(textIndent string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTextIndent:"), objc.String(textIndent))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setTextShadow(_:)
func (d DOMCSSStyleDeclaration) SetTextShadow(textShadow string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTextShadow:"), objc.String(textShadow))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setTextTransform(_:)
func (d DOMCSSStyleDeclaration) SetTextTransform(textTransform string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTextTransform:"), objc.String(textTransform))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setTop(_:)
func (d DOMCSSStyleDeclaration) SetTop(top string) {
	objc.Send[struct{}](d.ID, objc.Sel("setTop:"), objc.String(top))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setUnicodeBidi(_:)
func (d DOMCSSStyleDeclaration) SetUnicodeBidi(unicodeBidi string) {
	objc.Send[struct{}](d.ID, objc.Sel("setUnicodeBidi:"), objc.String(unicodeBidi))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setVerticalAlign(_:)
func (d DOMCSSStyleDeclaration) SetVerticalAlign(verticalAlign string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVerticalAlign:"), objc.String(verticalAlign))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setVisibility(_:)
func (d DOMCSSStyleDeclaration) SetVisibility(visibility string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVisibility:"), objc.String(visibility))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setVoiceFamily(_:)
func (d DOMCSSStyleDeclaration) SetVoiceFamily(voiceFamily string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVoiceFamily:"), objc.String(voiceFamily))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setVolume(_:)
func (d DOMCSSStyleDeclaration) SetVolume(volume string) {
	objc.Send[struct{}](d.ID, objc.Sel("setVolume:"), objc.String(volume))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setWhiteSpace(_:)
func (d DOMCSSStyleDeclaration) SetWhiteSpace(whiteSpace string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWhiteSpace:"), objc.String(whiteSpace))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setWidows(_:)
func (d DOMCSSStyleDeclaration) SetWidows(widows string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidows:"), objc.String(widows))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setWidth(_:)
func (d DOMCSSStyleDeclaration) SetWidth(width string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWidth:"), objc.String(width))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setWordSpacing(_:)
func (d DOMCSSStyleDeclaration) SetWordSpacing(wordSpacing string) {
	objc.Send[struct{}](d.ID, objc.Sel("setWordSpacing:"), objc.String(wordSpacing))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/setZIndex(_:)
func (d DOMCSSStyleDeclaration) SetZIndex(zIndex string) {
	objc.Send[struct{}](d.ID, objc.Sel("setZIndex:"), objc.String(zIndex))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/size()
func (d DOMCSSStyleDeclaration) Size() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("size"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/speak()
func (d DOMCSSStyleDeclaration) Speak() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("speak"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/speakHeader()
func (d DOMCSSStyleDeclaration) SpeakHeader() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("speakHeader"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/speakNumeral()
func (d DOMCSSStyleDeclaration) SpeakNumeral() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("speakNumeral"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/speakPunctuation()
func (d DOMCSSStyleDeclaration) SpeakPunctuation() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("speakPunctuation"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/speechRate()
func (d DOMCSSStyleDeclaration) SpeechRate() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("speechRate"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/stress()
func (d DOMCSSStyleDeclaration) Stress() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("stress"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/tableLayout()
func (d DOMCSSStyleDeclaration) TableLayout() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("tableLayout"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/textAlign()
func (d DOMCSSStyleDeclaration) TextAlign() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("textAlign"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/textDecoration()
func (d DOMCSSStyleDeclaration) TextDecoration() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("textDecoration"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/textIndent()
func (d DOMCSSStyleDeclaration) TextIndent() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("textIndent"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/textShadow()
func (d DOMCSSStyleDeclaration) TextShadow() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("textShadow"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/textTransform()
func (d DOMCSSStyleDeclaration) TextTransform() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("textTransform"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/top()
func (d DOMCSSStyleDeclaration) Top() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("top"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/unicodeBidi()
func (d DOMCSSStyleDeclaration) UnicodeBidi() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("unicodeBidi"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/verticalAlign()
func (d DOMCSSStyleDeclaration) VerticalAlign() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("verticalAlign"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/visibility()
func (d DOMCSSStyleDeclaration) Visibility() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("visibility"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/voiceFamily()
func (d DOMCSSStyleDeclaration) VoiceFamily() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("voiceFamily"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/volume()
func (d DOMCSSStyleDeclaration) Volume() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("volume"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/whiteSpace()
func (d DOMCSSStyleDeclaration) WhiteSpace() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("whiteSpace"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/widows()
func (d DOMCSSStyleDeclaration) Widows() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("widows"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/width()
func (d DOMCSSStyleDeclaration) Width() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("width"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/wordSpacing()
func (d DOMCSSStyleDeclaration) WordSpacing() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("wordSpacing"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/zIndex()
func (d DOMCSSStyleDeclaration) ZIndex() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("zIndex"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/cssText
func (d DOMCSSStyleDeclaration) CssText() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("cssText"))
	return foundation.NSStringFromID(rv).String()
}
func (d DOMCSSStyleDeclaration) SetCssText(value string) {
	objc.Send[struct{}](d.ID, objc.Sel("setCssText:"), objc.String(value))
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/length
func (d DOMCSSStyleDeclaration) Length() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("length"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMCSSStyleDeclaration/parentRule
func (d DOMCSSStyleDeclaration) ParentRule() IDOMCSSRule {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("parentRule"))
	return DOMCSSRuleFromID(objc.ID(rv))
}
