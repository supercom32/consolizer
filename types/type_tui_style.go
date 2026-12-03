package types

import (
	"encoding/json"
	"github.com/supercom32/consolizer/constants"
)

/*
FrameStyle is a structure which contains character definitions for UI elements.

Example:

	var frameStyle FrameStyle
*/
type FrameStyle struct {
	UpperLeftCorner     rune
	UpperRightCorner    rune
	HorizontalLine      rune
	LeftSideTConnector  rune
	RightSideTConnector rune
	UpSideTConnector    rune
	DownSideTConnector  rune
	VerticalLine        rune
	LowerRightCorner    rune
	LowerLeftCorner     rune
	CrossConnector      rune
	DesktopPattern      rune
	IsSquareFont        bool
	ForegroundColor     constants.ColorType
	BackgroundColor     constants.ColorType
}

/*
LabelStyle is a structure which contains styles for labels.

Example:

	var labelStyle LabelStyle
*/
type LabelStyle struct {
	ForegroundColor constants.ColorType
	BackgroundColor constants.ColorType
}

/*
CheckboxStyle is a structure which contains styles for checkboxes.

Example:

	var checkboxStyle CheckboxStyle
*/
type CheckboxStyle struct {
	ForegroundColor     constants.ColorType
	BackgroundColor     constants.ColorType
	SelectedCharacter   rune
	UnselectedCharacter rune
	// FocusedForegroundColor and FocusedBackgroundColor are drawn while the control has keyboard focus. A colour left
	// unset (zero) falls back to the normal colour, and if the result would look the same as the unfocused control,
	// the normal colours are swapped instead, so focus always stays visible.
	FocusedForegroundColor constants.ColorType
	FocusedBackgroundColor constants.ColorType
}

/*
RadioButtonStyle is a structure which contains styles for radio buttons.

Example:

	var radioButtonStyle RadioButtonStyle
*/
type RadioButtonStyle struct {
	ForegroundColor     constants.ColorType
	BackgroundColor     constants.ColorType
	SelectedCharacter   rune
	UnselectedCharacter rune
	// FocusedForegroundColor and FocusedBackgroundColor are drawn while the control has keyboard focus. A colour left
	// unset (zero) falls back to the normal colour, and if the result would look the same as the unfocused control,
	// the normal colours are swapped instead, so focus always stays visible.
	FocusedForegroundColor constants.ColorType
	FocusedBackgroundColor constants.ColorType
}

/*
ScrollbarStyle is a structure which contains styles for scrollbars.

Example:

	var scrollbarStyle ScrollbarStyle
*/
type ScrollbarStyle struct {
	TrackPattern    rune
	Handle          rune
	UpArrow         rune
	DownArrow       rune
	LeftArrow       rune
	RightArrow      rune
	ForegroundColor constants.ColorType
	BackgroundColor constants.ColorType
	HandleColor     constants.ColorType
}

/*
ProgressBarStyle is a structure which contains styles for progress bars.

Example:

	var progressBarStyle ProgressBarStyle
*/
type ProgressBarStyle struct {
	UnfilledPattern         rune
	FilledPattern           rune
	UnfilledForegroundColor constants.ColorType
	UnfilledBackgroundColor constants.ColorType
	FilledForegroundColor   constants.ColorType
	FilledBackgroundColor   constants.ColorType
	TextForegroundColor     constants.ColorType
	TextBackgroundColor     constants.ColorType
	IsHighResolution        bool
}

/*
TextFieldStyle is a structure which contains styles for text fields. FillCharacter is drawn in the cells the text
does not cover, and FillForegroundColor is the colour it is drawn in when IsFillForegroundColorSet is true. In
addition, the following should be noted:

  - IsFillForegroundColorSet is an explicit flag because a zero ColorType is a valid colour, so a style that never
    sets it draws its fill characters in ForegroundColor exactly as before.

Example:

	var textFieldStyle TextFieldStyle
	textFieldStyle.FillCharacter = '_'
	textFieldStyle.FillForegroundColor = GetRGBColor(128, 128, 128)
	textFieldStyle.IsFillForegroundColorSet = true
*/
type TextFieldStyle struct {
	ForegroundColor          constants.ColorType
	BackgroundColor          constants.ColorType
	HighlightForegroundColor constants.ColorType
	HighlightBackgroundColor constants.ColorType
	CursorForegroundColor    constants.ColorType
	CursorBackgroundColor    constants.ColorType
	FillCharacter            rune
	FillForegroundColor      constants.ColorType
	IsFillForegroundColorSet bool
}

/*
TextboxStyle is a structure which contains styles for textboxes. FillCharacter is drawn in the cells the text
does not cover, and FillForegroundColor is the colour it is drawn in when IsFillForegroundColorSet is true. In
addition, the following should be noted:

  - IsFillForegroundColorSet is an explicit flag because a zero ColorType is a valid colour, so a style that never
    sets it draws its fill characters in ForegroundColor exactly as before.

Example:

	var textboxStyle TextboxStyle
	textboxStyle.FillCharacter = '_'
	textboxStyle.FillForegroundColor = GetRGBColor(128, 128, 128)
	textboxStyle.IsFillForegroundColorSet = true
*/
type TextboxStyle struct {
	ForegroundColor          constants.ColorType
	BackgroundColor          constants.ColorType
	HighlightForegroundColor constants.ColorType
	HighlightBackgroundColor constants.ColorType
	CursorForegroundColor    constants.ColorType
	CursorBackgroundColor    constants.ColorType
	FillCharacter            rune
	FillForegroundColor      constants.ColorType
	IsFillForegroundColorSet bool
}

/*
SelectorStyle is a structure which contains styles for selectors.

Example:

	var selectorStyle SelectorStyle
*/
type SelectorStyle struct {
	ForegroundColor          constants.ColorType
	BackgroundColor          constants.ColorType
	HighlightForegroundColor constants.ColorType
	HighlightBackgroundColor constants.ColorType
	TextAlignment            int
	IsSelectionCentered      bool
	IsShadowDrawn            bool
	// FocusedForegroundColor and FocusedBackgroundColor are drawn on the selector's border while it has keyboard
	// focus, with the same fallback rules as the other controls' focused colours. A selector without a border shows
	// focus through its highlighted item instead.
	FocusedForegroundColor constants.ColorType
	FocusedBackgroundColor constants.ColorType
}

/*
ButtonStyle is a structure which contains styles for buttons.

Example:

	var buttonStyle ButtonStyle
*/
type ButtonStyle struct {
	RaisedColor        constants.ColorType
	ForegroundColor    constants.ColorType
	BackgroundColor    constants.ColorType
	LabelDisabledColor constants.ColorType
	// StyleMode selects the rendering: constants.ButtonStyleBeveled (default, two-tone 3D frame),
	// constants.ButtonStyleFlat (single-colour frame, no bevel), or constants.ButtonStyleBorderless (no frame).
	StyleMode int
	// PressedForegroundColor and PressedBackgroundColor are used only by the flat and borderless modes, which
	// have no bevel to flip, to signal the pressed state.
	PressedForegroundColor constants.ColorType
	PressedBackgroundColor constants.ColorType
	// FocusedForegroundColor and FocusedBackgroundColor are drawn while the control has keyboard focus. A colour left
	// unset (zero) falls back to the normal colour, and if the result would look the same as the unfocused control,
	// the normal colours are swapped instead, so focus always stays visible.
	FocusedForegroundColor constants.ColorType
	FocusedBackgroundColor constants.ColorType
}

/*
TooltipStyle is a structure which contains styles for tooltips.

Example:

	var tooltipStyle TooltipStyle
*/
type TooltipStyle struct {
	ForegroundColor     constants.ColorType
	BackgroundColor     constants.ColorType
	TextForegroundColor constants.ColorType
	TextBackgroundColor constants.ColorType
	DrawWindow          bool
}

/*
WindowStyle is a structure which contains styles for windows.

Example:

	var windowStyle WindowStyle
*/
type WindowStyle struct {
	IsHeaderDrawn                       bool
	IsFooterDrawn                       bool
	LineDrawingTextForegroundColor      constants.ColorType
	LineDrawingTextBackgroundColor      constants.ColorType
	LineDrawingTextLabelColor           constants.ColorType
	LineDrawingSunkenColor              constants.ColorType
	LineDrawingRaisedColor              constants.ColorType
	LineDrawingTextLabelForegroundColor constants.ColorType
	LineDrawingTextLabelBackgroundColor constants.ColorType
}

/*
BarStyle is a structure which represents styles for bars.

Example:

	var barStyle BarStyle
*/
type BarStyle struct {
	ForegroundColor constants.ColorType
	BackgroundColor constants.ColorType
}

/*
FileMenuStyle is a structure which contains styles for file menus.

Example:

	var fileMenuStyle FileMenuStyle
*/
type FileMenuStyle struct {
	ForegroundColor          constants.ColorType
	BackgroundColor          constants.ColorType
	HighlightForegroundColor constants.ColorType
	HighlightBackgroundColor constants.ColorType
}

/*
DropdownStyle is a structure which contains styles for dropdowns.

Example:

	var dropdownStyle DropdownStyle
*/
type DropdownStyle struct {
	ForegroundColor constants.ColorType
	BackgroundColor constants.ColorType
	TextAlignment   int
	// FocusedForegroundColor and FocusedBackgroundColor are drawn while the control has keyboard focus. A colour left
	// unset (zero) falls back to the normal colour, and if the result would look the same as the unfocused control,
	// the normal colours are swapped instead, so focus always stays visible.
	FocusedForegroundColor constants.ColorType
	FocusedBackgroundColor constants.ColorType
}

/*
TextStyle is a structure which represents styles for text.

Example:

	var textStyle TextStyle
*/
type TextStyle struct {
	ForegroundColor constants.ColorType
	BackgroundColor constants.ColorType
}

/*
TuiStyleEntryType is a structure which contains all UI style definitions.

Example:

	var tuiStyle TuiStyleEntryType
*/
type TuiStyleEntryType struct {
	Text        TextStyle
	Frame       FrameStyle
	Label       LabelStyle
	Checkbox    CheckboxStyle
	RadioButton RadioButtonStyle
	Scrollbar   ScrollbarStyle
	ProgressBar ProgressBarStyle
	TextField   TextFieldStyle
	Textbox     TextboxStyle
	Selector    SelectorStyle
	Button      ButtonStyle
	Tooltip     TooltipStyle
	Window      WindowStyle
	Bar         BarStyle
	FileMenu    FileMenuStyle
	Dropdown    DropdownStyle
}

/*
GetEntryAsJsonDump is a method which allows you to get a JSON string representation of the TUI style entry.

Example:

	instance.GetEntryAsJsonDump()
*/
func (shared TuiStyleEntryType) GetEntryAsJsonDump() string {
	j, err := json.Marshal(shared)
	if err != nil {
		panic(err)
	}
	return string(j)
}

/*
NewTuiStyleEntry is a constructor which allows you to create a new TuiStyleEntryType with default values or copy from an
existing one.

Example:

	NewTuiStyleEntry(existingStyleEntry)
*/
func NewTuiStyleEntry(existingStyleEntry ...*TuiStyleEntryType) TuiStyleEntryType {
	var styleEntry TuiStyleEntryType
	if existingStyleEntry != nil {
		styleEntry = *existingStyleEntry[0]
	} else {
		styleEntry.Text.BackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Text.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Frame.UpperLeftCorner = constants.CharULCorner
		styleEntry.Frame.UpperRightCorner = constants.CharURCorner
		styleEntry.Frame.HorizontalLine = constants.CharHLine
		styleEntry.Frame.LeftSideTConnector = constants.CharSingleLineTLeft
		styleEntry.Frame.RightSideTConnector = constants.CharSingleLineTRight
		styleEntry.Frame.UpSideTConnector = constants.CharSingleLineTUp
		styleEntry.Frame.DownSideTConnector = constants.CharSingleLineTDown
		styleEntry.Frame.VerticalLine = constants.CharSingleLineVertical
		styleEntry.Frame.LowerRightCorner = constants.CharSingleLineLowerRightCorner
		styleEntry.Frame.LowerLeftCorner = constants.CharSingleLineLowerLeftCorner
		styleEntry.Frame.CrossConnector = constants.CharSingleLineCross
		styleEntry.Frame.DesktopPattern = constants.CharBlockSparce
		styleEntry.Frame.ForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Frame.BackgroundColor = constants.AnsiColorByIndex[15]

		styleEntry.Label.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Label.BackgroundColor = constants.AnsiColorByIndex[0]

		styleEntry.Checkbox.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Checkbox.BackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Checkbox.SelectedCharacter = constants.CharCheckedBox
		styleEntry.Checkbox.UnselectedCharacter = constants.CharUncheckedBox
		styleEntry.Checkbox.FocusedForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Checkbox.FocusedBackgroundColor = constants.AnsiColorByIndex[15]

		styleEntry.RadioButton.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.RadioButton.BackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.RadioButton.SelectedCharacter = constants.CharUncheckedRadioButton
		styleEntry.RadioButton.UnselectedCharacter = constants.CharCheckedRadioButton
		styleEntry.RadioButton.FocusedForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.RadioButton.FocusedBackgroundColor = constants.AnsiColorByIndex[15]

		styleEntry.Scrollbar.TrackPattern = constants.CharBlockSparce
		styleEntry.Scrollbar.Handle = constants.CharBlockSolid
		styleEntry.Scrollbar.UpArrow = constants.CharTriangleUp
		styleEntry.Scrollbar.DownArrow = constants.CharTriangleDown
		styleEntry.Scrollbar.LeftArrow = constants.CharTriangleLeft
		styleEntry.Scrollbar.RightArrow = constants.CharTriangleRight
		styleEntry.Scrollbar.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Scrollbar.BackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Scrollbar.HandleColor = constants.AnsiColorByIndex[15]

		styleEntry.ProgressBar.UnfilledPattern = ' '
		styleEntry.ProgressBar.FilledPattern = constants.CharBlockSolid
		styleEntry.ProgressBar.UnfilledForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.ProgressBar.UnfilledBackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.ProgressBar.FilledForegroundColor = constants.AnsiColorByIndex[3]
		styleEntry.ProgressBar.FilledBackgroundColor = constants.AnsiColorByIndex[3]
		styleEntry.ProgressBar.TextForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.ProgressBar.TextBackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.ProgressBar.IsHighResolution = true

		styleEntry.TextField.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.TextField.BackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.TextField.CursorForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.TextField.CursorBackgroundColor = constants.AnsiColorByIndex[15]

		styleEntry.Textbox.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Textbox.BackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Textbox.CursorForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Textbox.CursorBackgroundColor = constants.AnsiColorByIndex[15]

		styleEntry.Selector.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Selector.BackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Selector.HighlightForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Selector.HighlightBackgroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Selector.TextAlignment = constants.AlignmentLeft
		styleEntry.Selector.IsShadowDrawn = false
		styleEntry.Selector.FocusedForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Selector.FocusedBackgroundColor = constants.AnsiColorByIndex[15]

		styleEntry.Button.RaisedColor = constants.AnsiColorByIndex[15]
		styleEntry.Button.ForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Button.BackgroundColor = constants.AnsiColorByIndex[7]
		styleEntry.Button.LabelDisabledColor = constants.AnsiColorByIndex[15]
		styleEntry.Button.StyleMode = constants.ButtonStyleBeveled
		styleEntry.Button.PressedForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Button.PressedBackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Button.FocusedForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Button.FocusedBackgroundColor = constants.AnsiColorByIndex[4]

		styleEntry.Tooltip.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Tooltip.BackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Tooltip.TextForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Tooltip.TextBackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Tooltip.DrawWindow = false

		styleEntry.Window.IsHeaderDrawn = false
		styleEntry.Window.IsFooterDrawn = false
		styleEntry.Window.LineDrawingTextForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Window.LineDrawingTextBackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Window.LineDrawingTextLabelForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Window.LineDrawingTextLabelBackgroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Window.LineDrawingTextLabelColor = constants.AnsiColorByIndex[15]
		styleEntry.Window.LineDrawingRaisedColor = constants.AnsiColorByIndex[15]
		styleEntry.Window.LineDrawingSunkenColor = constants.AnsiColorByIndex[0]
		styleEntry.Frame.IsSquareFont = false

		styleEntry.FileMenu.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.FileMenu.BackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.FileMenu.HighlightForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.FileMenu.HighlightBackgroundColor = constants.AnsiColorByIndex[15]

		styleEntry.Dropdown.ForegroundColor = constants.AnsiColorByIndex[15]
		styleEntry.Dropdown.BackgroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Dropdown.TextAlignment = constants.AlignmentLeft
		styleEntry.Dropdown.FocusedForegroundColor = constants.AnsiColorByIndex[0]
		styleEntry.Dropdown.FocusedBackgroundColor = constants.AnsiColorByIndex[15]
	}

	return styleEntry
}
