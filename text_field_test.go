package consolizer

import (
	"fmt"
	"github.com/atotto/clipboard"
	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/stringformat"
	"github.com/supercom32/consolizer/types"
	"strconv"
	"strings"
	"testing"
)

const TEXT_FIELD_TEST_SUITE_NAME = "text_field"

/*
TestTextFieldDefaultText is a test which verifies that a text field with default text is rendered correctly.

Example:
    Expected Inputs:
        A text field initialized with the default string "default".
    Expected Outputs:
        Screen content matches expected ANSI string (Base64 encoded) showing the default text.
*/
func TestTextFieldDefaultText(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 10, false, "default", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldDefaultText", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldDefaultText")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldPasswordText is a test which verifies that a text field in password mode masks its text.

Example:
    Expected Inputs:
        A text field with password protection enabled and default text "default".
    Expected Outputs:
        Screen content matches expected ANSI string (Base64 encoded) where "default" is replaced by masks.
*/
func TestTextFieldPasswordText(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 10, true, "default", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldPasswordText", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldPasswordText")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldLongText is a test which verifies that a text field handles scrolling for long text correctly.

Example:
    Expected Inputs:
        A text field containing text significantly longer than its 20-character display width.
    Expected Outputs:
        Screen content matches expected ANSI string (Base64 encoded) showing the scrolled viewport.
*/
func TestTextFieldLongText(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 10, false, "this is a long string of text which i know is long.", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	lockedTextFieldKeyboardEvent([]rune("end"))
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldLongText", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldLongText")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldLongTypedText is a test which verifies that a text field correctly displays text typed by the user.

Example:
    Expected Inputs:
        A text field where the sequence "abcdefghijklmnopqrstuvwxyz" is programmatically typed.
    Expected Outputs:
        Screen content matches expected ANSI string (Base64 encoded) showing the end portion of the typed alphabet.
*/
func TestTextFieldLongTypedText(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 30, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	TextField.updateKeyboardEventTextboxWithString("abcdefghijklmnopqrstuvwxyz")
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldLongTypedText", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldLongTypedText")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldHomeKey is a test which verifies that the Home key correctly moves the cursor to the beginning of the text field.

Example:
    Expected Inputs:
        A text field with full alphabet text followed by a "home" keystroke.
    Expected Outputs:
        The cursor is positioned at index 0 and the viewport scrolls back to the beginning.
*/
func TestTextFieldHomeKey(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 30, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	TextField.updateKeyboardEventTextboxWithString("abcdefghijklmnopqrstuvwxyz")
	lockedTextFieldKeyboardEvent([]rune("home"))
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldHomeKey", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldHomeKey")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldInsert is a test which verifies that text can be correctly inserted into an existing string.

Example:
    Expected Inputs:
        Alphabet string followed by moving cursor to index 5 and inserting "_INSERTED_".
    Expected Outputs:
        Screen content shows the merged string at the correct cursor position.
*/
func TestTextFieldInsert(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 50, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	TextField.updateKeyboardEventTextboxWithString("abcdefghijklmnopqrstuvwxyz")
	lockedTextFieldKeyboardEvent([]rune("home"))
	TextField.updateKeyboardEventTextboxWithCommands("right", "right", "right", "right", "right")
	TextField.updateKeyboardEventTextboxWithString("_INSERTED_")
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldInsert", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldInsert")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldBackspace is a test which verifies that the Backspace key correctly removes characters from the text field.

Example:
    Expected Inputs:
        Alphabet string followed by moving cursor to index 5 and performing 4 backspaces.
    Expected Outputs:
        The characters preceding index 5 are removed and the string is collapsed.
*/
func TestTextFieldBackspace(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 90, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	TextField.updateKeyboardEventTextboxWithString("abcdefghijklmnopqrstuvwxyz")
	lockedTextFieldKeyboardEvent([]rune("home"))
	TextField.updateKeyboardEventTextboxWithCommands("right", "right", "right", "right", "right", "backspace", "backspace", "backspace", "backspace")
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldBackspace", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldBackspace")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldDelete is a test which verifies that the Delete key correctly removes characters following the cursor.

Example:
    Expected Inputs:
        Alphabet string followed by moving cursor to index 5 and performing 4 deletes.
    Expected Outputs:
        The characters at and after index 5 are removed as expected.
*/
func TestTextFieldDelete(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 90, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	TextField.updateKeyboardEventTextboxWithString("abcdefghijklmnopqrstuvwxyz")
	lockedTextFieldKeyboardEvent([]rune("home"))
	TextField.updateKeyboardEventTextboxWithCommands("right", "right", "right", "right", "right", "delete", "delete", "delete", "delete")
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldDelete", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldDelete")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldDeleteAtEnd is a test which verifies that the Delete key behaves correctly at the end of the text.

Example:
    Expected Inputs:
        Alphabet string with cursor moved to the final character followed by multiple delete commands.
    Expected Outputs:
        Delete commands at the end of the string have no visual or data effect.
*/
func TestTextFieldDeleteAtEnd(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 90, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	TextField.updateKeyboardEventTextboxWithString("abcdefghijklmnopqrstuvwxyz")
	lockedTextFieldKeyboardEvent([]rune("end"))
	TextField.updateKeyboardEventTextboxWithCommands("left", "left", "left", "left", "delete", "delete", "delete", "delete", "delete", "delete")
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldDeleteAtEnd", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldDeleteAtEnd")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldMaxFieldLimit is a test which verifies that the text field respects the maximum character limit.

Example:
    Expected Inputs:
        A text field with a 10-character limit where the full 26-character alphabet is typed.
    Expected Outputs:
        The field only contains the first 10 characters "abcdefghij".
*/
func TestTextFieldMaxFieldLimit(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 10, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	TextField.updateKeyboardEventTextboxWithString("abcdefghijklmnopqrstuvwxyz")
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldMaxFieldLimit", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldMaxFieldLimit")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldBackspaceStop is a test which verifies that the Backspace key correctly stops at the beginning of the text field.

Example:
    Expected Inputs:
        Cursor moved to index 4 followed by 10 backspace commands.
    Expected Outputs:
        The cursor remains at index 0 and no data corruption occurs.
*/
func TestTextFieldBackspaceStop(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 20, 70, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	TextField.updateKeyboardEventTextboxWithString("abcdefghijklmnopqrstuvwxyz")
	lockedTextFieldKeyboardEvent([]rune("home"))
	TextField.updateKeyboardEventTextboxWithCommands("right", "right", "right", "right", "backspace", "backspace", "backspace", "backspace", "backspace", "backspace")
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldBackspaceStop", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldBackspaceStop")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTextFieldAsciiCharacterization is a test which pins the pre-existing ASCII editing behaviour of the text field
so the wide-rune reconciliation work cannot silently regress plain-text typing, cursor movement, or viewport
scrolling.

Example:
    Expected Inputs:
        A width 6 text field, max length 20, into which "abcdef" is typed, then "home", "right" x3, "end",
        "backspace".
    Expected Outputs:
        After "abcdef": CurrentValue "abcdef " (runes a b c d e f space), CursorPosition 6, ViewportPosition 1.
        After "home": CursorPosition 0, ViewportPosition 0.
        After "right" x3: CursorPosition 3, ViewportPosition 0.
        After "end": CursorPosition 6, ViewportPosition 1.
        After "backspace": CurrentValue "abcde ", CursorPosition 5, ViewportPosition 1, and the rendered screen
        matches the committed master image.
*/
func TestTextFieldAsciiCharacterization(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 20, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)

	TextField.updateKeyboardEventTextboxWithString("abcdef")
	assert.Equal(test, "abcdef ", string(textFieldEntry.CurrentValue))
	assert.Equal(test, 6, textFieldEntry.CursorPosition)
	assert.Equal(test, 1, textFieldEntry.ViewportPosition)

	lockedTextFieldKeyboardEvent([]rune("home"))
	assert.Equal(test, 0, textFieldEntry.CursorPosition)
	assert.Equal(test, 0, textFieldEntry.ViewportPosition)

	TextField.updateKeyboardEventTextboxWithCommands("right", "right", "right")
	assert.Equal(test, 3, textFieldEntry.CursorPosition)
	assert.Equal(test, 0, textFieldEntry.ViewportPosition)

	lockedTextFieldKeyboardEvent([]rune("end"))
	assert.Equal(test, 6, textFieldEntry.CursorPosition)
	assert.Equal(test, 1, textFieldEntry.ViewportPosition)

	lockedTextFieldKeyboardEvent([]rune("backspace"))
	assert.Equal(test, "abcde ", string(textFieldEntry.CurrentValue))
	assert.Equal(test, 5, textFieldEntry.CursorPosition)
	assert.Equal(test, 1, textFieldEntry.ViewportPosition)

	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldAsciiCharacterization", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldAsciiCharacterization")
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", layerEntry.GetAnsiStringFromBase64(expectedValue))
		fmt.Println("Obtained:\n", layerEntry.GetAnsiStringFromBase64(obtainedValue))
	}
}

/*
TestTextFieldCjkInsert is a test which verifies that typing wide CJK runes into a text field stores one rune per
ideograph and leaves the cursor on a rune boundary.

Example:
    Expected Inputs:
        A width 6 text field into which the string "中文" is typed.
    Expected Outputs:
        CurrentValue is the rune slice [中 文 space], CursorPosition 2, ViewportPosition 0, and the rendered
        screen matches the committed master image (the two ideographs occupy four columns plus the cursor cell).
*/
func TestTextFieldCjkInsert(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 20, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)

	TextField.updateKeyboardEventTextboxWithString("中文")
	assert.Equal(test, []rune("中文 "), textFieldEntry.CurrentValue)
	assert.Equal(test, 2, textFieldEntry.CursorPosition)
	assert.Equal(test, 0, textFieldEntry.ViewportPosition)

	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldCjkInsert", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldCjkInsert")
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", layerEntry.GetAnsiStringFromBase64(expectedValue))
		fmt.Println("Obtained:\n", layerEntry.GetAnsiStringFromBase64(obtainedValue))
	}
}

/*
TestTextFieldCjkBackspace is a test which verifies that backspacing across a wide CJK rune removes exactly one
rune and keeps the trailing sentinel blank.

Example:
    Expected Inputs:
        A width 6 text field where "中文" is typed and then one "backspace" is issued.
    Expected Outputs:
        CurrentValue is the rune slice [中 space], CursorPosition 1, ViewportPosition 0.
*/
func TestTextFieldCjkBackspace(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 20, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)

	TextField.updateKeyboardEventTextboxWithString("中文")
	lockedTextFieldKeyboardEvent([]rune("backspace"))
	assert.Equal(test, []rune("中 "), textFieldEntry.CurrentValue)
	assert.Equal(test, 1, textFieldEntry.CursorPosition)
	assert.Equal(test, 0, textFieldEntry.ViewportPosition)
	assert.Equal(test, ' ', textFieldEntry.CurrentValue[len(textFieldEntry.CurrentValue)-1])
}

/*
TestTextFieldCjkDeleteMidString is a test which verifies that a forward delete in the middle of a string mixing
wide and narrow runes removes only the targeted rune.

Example:
    Expected Inputs:
        A width 6 text field where "中A文" is typed, then "home", "right", "delete".
    Expected Outputs:
        The narrow 'A' at rune index 1 is removed, leaving CurrentValue [中 文 space] with CursorPosition 1.
*/
func TestTextFieldCjkDeleteMidString(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 20, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)

	TextField.updateKeyboardEventTextboxWithString("中A文")
	lockedTextFieldKeyboardEvent([]rune("home"))
	lockedTextFieldKeyboardEvent([]rune("right"))
	lockedTextFieldKeyboardEvent([]rune("delete"))
	assert.Equal(test, []rune("中文 "), textFieldEntry.CurrentValue)
	assert.Equal(test, 1, textFieldEntry.CursorPosition)
}

/*
TestTextFieldCjkViewportScrollRight is a test which verifies that typing past the visible width with wide runes
scrolls the viewport in columns so the caret stays visible and no wide rune is split at either edge.

Example:
    Expected Inputs:
        A width 6 text field into which "中文中文中" (ten printed columns) is typed.
    Expected Outputs:
        CurrentValue [中 文 中 文 中 space], CursorPosition 5, ViewportPosition 3. The visible prefix printed
        width is at most 6 columns and the caret column relative to the viewport is strictly less than 6.
*/
func TestTextFieldCjkViewportScrollRight(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 20, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)

	TextField.updateKeyboardEventTextboxWithString("中文中文中")
	assert.Equal(test, []rune("中文中文中 "), textFieldEntry.CurrentValue)
	assert.Equal(test, 5, textFieldEntry.CursorPosition)
	assert.Equal(test, 3, textFieldEntry.ViewportPosition)

	visibleRunes := textFieldEntry.CurrentValue[textFieldEntry.ViewportPosition:]
	visiblePrefix, _ := stringformat.GetRunesThatFitInColumnCountFromStart(visibleRunes, textFieldEntry.Width)
	assert.LessOrEqual(test, stringformat.GetWidthOfRunesWhenPrinted(visiblePrefix), textFieldEntry.Width)
	caretColumn := stringformat.GetColumnIndexBasedOnRuneIndex(visibleRunes, textFieldEntry.CursorPosition-textFieldEntry.ViewportPosition)
	assert.Less(test, caretColumn, textFieldEntry.Width)
}

/*
TestTextFieldCjkViewportScrollLeftHome is a test which verifies that pressing Home from a horizontally scrolled
state snaps the viewport back to the first rune and renders the first wide rune at the left edge.

Example:
    Expected Inputs:
        A width 6 text field scrolled by typing "中文中文中", then a "home" keystroke.
    Expected Outputs:
        CursorPosition 0, ViewportPosition 0. On screen the first ideograph occupies columns 0 and 1 (the lead
        cell holds 中 and the placeholder cell holds a blank).
*/
func TestTextFieldCjkViewportScrollLeftHome(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 20, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)

	TextField.updateKeyboardEventTextboxWithString("中文中文中")
	lockedTextFieldKeyboardEvent([]rune("home"))
	assert.Equal(test, 0, textFieldEntry.CursorPosition)
	assert.Equal(test, 0, textFieldEntry.ViewportPosition)

	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	assert.Equal(test, '中', layerEntry.CharacterMemory[2][2].Character)
	assert.Equal(test, ' ', layerEntry.CharacterMemory[2][3].Character)
}

/*
TestTextFieldCjkClickRightHalf is a test which verifies that both cells of a wide rune carry the lead rune's
CellControlId so a click on either half resolves to the same cursor position.

Example:
    Expected Inputs:
        A width 6 focused text field with default value "中文" rendered to the screen; a simulated click on the
        trailing-half column of each ideograph.
    Expected Outputs:
        Screen cells for 中 (columns 2 and 3) both report CellControlId 0; cells for 文 (columns 4 and 5) both
        report CellControlId 1. A click at column 3 sets CursorPosition 0; a click at column 5 sets
        CursorPosition 1.
*/
func TestTextFieldCjkClickRightHalf(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 20, false, "中文", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer

	assert.Equal(test, 0, layerEntry.CharacterMemory[2][2].AttributeEntry.CellControlId)
	assert.Equal(test, 0, layerEntry.CharacterMemory[2][3].AttributeEntry.CellControlId)
	assert.Equal(test, 1, layerEntry.CharacterMemory[2][4].AttributeEntry.CellControlId)
	assert.Equal(test, 1, layerEntry.CharacterMemory[2][5].AttributeEntry.CellControlId)

	setEventStateId(0)
	SetMouseStatus(3, 2, 1, "")
	TextField.updateMouseEvent()
	assert.Equal(test, 0, textFieldEntry.CursorPosition)

	setEventStateId(0)
	SetMouseStatus(5, 2, 1, "")
	TextField.updateMouseEvent()
	assert.Equal(test, 1, textFieldEntry.CursorPosition)
}

/*
TestTextFieldCjkHighlightDrag is a test which verifies that dragging a selection across wide runes records
highlight bounds as rune indices.

Example:
    Expected Inputs:
        A width 6 focused text field with default value "中文"; a click on the first ideograph followed by a
        drag whose mouse position lands on the trailing half of the second ideograph.
    Expected Outputs:
        HighlightStart 0, HighlightEnd 1, IsHighlightActive true.
*/
func TestTextFieldCjkHighlightDrag(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 20, false, "中文", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)
	UpdateDisplay(false)

	setEventStateId(0)
	SetMouseStatus(2, 2, 1, "")
	TextField.updateMouseEvent()

	setEventStateId(constants.EventStateDragAndDrop)
	SetMouseStatus(5, 2, 1, "")
	TextField.updateMouseEvent()
	setEventStateId(0)

	assert.True(test, textFieldEntry.IsHighlightActive)
	assert.Equal(test, 0, textFieldEntry.HighlightStart)
	assert.Equal(test, 1, textFieldEntry.HighlightEnd)
}

/*
TestTextFieldCjkPasswordAlignment is a test which verifies that a password field masks each wide source rune
with a single asterisk plus a blank pad cell so the masked field keeps the same column layout as the unmasked
one.

Example:
    Expected Inputs:
        A width 6 password protected text field with default value "中文" rendered to the screen.
    Expected Outputs:
        Screen columns 2 and 4 hold '*'; columns 3 and 5 hold a blank pad; the rendered screen matches the
        committed master image.
*/
func TestTextFieldCjkPasswordAlignment(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 20, true, "中文", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer

	assert.Equal(test, '*', layerEntry.CharacterMemory[2][2].Character)
	assert.Equal(test, ' ', layerEntry.CharacterMemory[2][3].Character)
	assert.Equal(test, '*', layerEntry.CharacterMemory[2][4].Character)
	assert.Equal(test, ' ', layerEntry.CharacterMemory[2][5].Character)

	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldCjkPasswordAlignment", obtainedValue)
	expectedValue := LoadMasterImage(TEXT_FIELD_TEST_SUITE_NAME, "TestTextFieldCjkPasswordAlignment")
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", layerEntry.GetAnsiStringFromBase64(expectedValue))
		fmt.Println("Obtained:\n", layerEntry.GetAnsiStringFromBase64(obtainedValue))
	}
}

/*
TestTextFieldMaxLengthIsRunes is a test which pins the contract that the text field maximum length counts RUNES,
not printed columns, so a limit of three admits three wide ideographs even though they print as six columns.

Example:
    Expected Inputs:
        A width 10 text field with max length 3 into which "中文字字" is typed.
    Expected Outputs:
        Only the first three ideographs are stored: CurrentValue is the rune slice [中 文 字 space] of length 4.
*/
func TestTextFieldMaxLengthIsRunes(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 10, 3, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)

	TextField.updateKeyboardEventTextboxWithString("中文字字")
	assert.Equal(test, []rune("中文字 "), textFieldEntry.CurrentValue)
	assert.Equal(test, 4, len(textFieldEntry.CurrentValue))
}

/*
TestTextFieldSentinelPreserved is a test which verifies that the trailing sentinel blank in CurrentValue survives
an arbitrary mix of insert, delete, backspace, and navigation edits over wide and narrow runes.

Example:
    Expected Inputs:
        A width 6 text field driven through: type "中a文b", home, "delete", end, "backspace", type "字".
    Expected Outputs:
        The last rune of CurrentValue is always a blank space after every edit.
*/
func TestTextFieldSentinelPreserved(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 20, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)
	lastRuneIsBlank := func() bool {
		return textFieldEntry.CurrentValue[len(textFieldEntry.CurrentValue)-1] == ' '
	}

	TextField.updateKeyboardEventTextboxWithString("中a文b")
	assert.True(test, lastRuneIsBlank())
	lockedTextFieldKeyboardEvent([]rune("home"))
	lockedTextFieldKeyboardEvent([]rune("delete"))
	assert.True(test, lastRuneIsBlank())
	lockedTextFieldKeyboardEvent([]rune("end"))
	lockedTextFieldKeyboardEvent([]rune("backspace"))
	assert.True(test, lastRuneIsBlank())
	TextField.updateKeyboardEventTextboxWithString("字")
	assert.True(test, lastRuneIsBlank())
}

/*
digitsOnlyClampedTo is a method which allows you to build an OnValueChanged hook that strips every non-digit rune
from a text field's value and clamps the remaining number down to a maximum, mirroring the sanitize-then-clamp
logic a caller such as a gold-to-spend prompt would run on every keystroke.

Example:

	textField.SetOnValueChanged(digitsOnlyClampedTo(100))
*/
func digitsOnlyClampedTo(maxValue int) func(string) string {
	return func(current string) string {
		var digitsOnly strings.Builder
		for _, currentRune := range current {
			if currentRune >= '0' && currentRune <= '9' {
				digitsOnly.WriteRune(currentRune)
			}
		}
		sanitizedValue := digitsOnly.String()
		if sanitizedValue == "" {
			return sanitizedValue
		}
		numericValue, err := strconv.Atoi(sanitizedValue)
		if err != nil || numericValue <= maxValue {
			return sanitizedValue
		}
		return strconv.Itoa(maxValue)
	}
}

/*
TestTextFieldOnValueChangedClampsExcessDigit is a test which verifies that typing a digit which would push a text
field's numeric value past a caller-defined ceiling is clamped back down to that ceiling within the same keystroke
update, so CurrentValue never holds the raw, over-ceiling digit even for a single frame.

Example:
    Expected Inputs:
        A text field with an OnValueChanged hook clamping to 100, into which "9", then "9", then "9" are typed one
        keystroke at a time.
    Expected Outputs:
        After the first two keystrokes CurrentValue is "9 " then "99 ". After the third keystroke, which would
        otherwise produce "999", CurrentValue is clamped to "100 " with CursorPosition 3.
*/
func TestTextFieldOnValueChangedClampsExcessDigit(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 10, 10, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)
	textFieldInstance.SetOnValueChanged(digitsOnlyClampedTo(100))

	lockedTextFieldKeyboardEvent([]rune("9"))
	assert.Equal(test, "9 ", string(textFieldEntry.CurrentValue))

	lockedTextFieldKeyboardEvent([]rune("9"))
	assert.Equal(test, "99 ", string(textFieldEntry.CurrentValue))

	lockedTextFieldKeyboardEvent([]rune("9"))
	assert.Equal(test, "100 ", string(textFieldEntry.CurrentValue))
	assert.Equal(test, 3, textFieldEntry.CursorPosition)
}

/*
TestTextFieldOnValueChangedStripsNonDigit is a test which verifies that typing a non-digit character into a
digits-only text field is stripped out within the same keystroke update, so CurrentValue never holds the raw
non-digit character even for a single frame.

Example:
    Expected Inputs:
        A text field with an OnValueChanged hook clamping to 1000, into which "1", "2", "a" are typed one keystroke
        at a time.
    Expected Outputs:
        After "1" and "2", CurrentValue is "1 " then "12 ". After "a", the non-digit is stripped so CurrentValue
        remains "12 " with CursorPosition re-clamped to 2.
*/
func TestTextFieldOnValueChangedStripsNonDigit(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 10, 10, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)
	textFieldInstance.SetOnValueChanged(digitsOnlyClampedTo(1000))

	lockedTextFieldKeyboardEvent([]rune("1"))
	assert.Equal(test, "1 ", string(textFieldEntry.CurrentValue))

	lockedTextFieldKeyboardEvent([]rune("2"))
	assert.Equal(test, "12 ", string(textFieldEntry.CurrentValue))

	lockedTextFieldKeyboardEvent([]rune("a"))
	assert.Equal(test, "12 ", string(textFieldEntry.CurrentValue))
	assert.Equal(test, 2, textFieldEntry.CursorPosition)
}

/*
TestTextFieldOnValueChangedPasteClamped is a test which verifies that pasting a numeric string past a
caller-defined ceiling is clamped within the same paste keystroke update, proving the OnValueChanged hook covers
the paste code path through the same call site used for typed characters rather than needing a second hook call
site. In addition, the following should be noted:

  - The test skips itself when no system clipboard utility is available to back the paste, which is the case in
    this sandbox, rather than failing on an environment limitation unrelated to the hook's correctness.

Example:
    Expected Inputs:
        A text field with an OnValueChanged hook clamping to 100, with clipboard content "9999" pasted via
        "ctrl+v".
    Expected Outputs:
        CurrentValue is clamped to "100 " with CursorPosition 3.
*/
func TestTextFieldOnValueChangedPasteClamped(test *testing.T) {
	if err := clipboard.WriteAll("9999"); err != nil {
		test.Skipf("skipping paste test: no system clipboard utility is available in this environment: %v", err)
	}
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 10, 10, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)
	textFieldInstance.SetOnValueChanged(digitsOnlyClampedTo(100))

	lockedTextFieldKeyboardEvent([]rune("ctrl+v"))
	assert.Equal(test, "100 ", string(textFieldEntry.CurrentValue))
	assert.Equal(test, 3, textFieldEntry.CursorPosition)
}

/*
TestTextFieldOnValueChangedUnsetPreservesPriorBehavior is a test which verifies that a text field with no
OnValueChanged hook configured behaves exactly as it did before the hook existed, accepting digits past what a
hook would otherwise clamp to and never stripping non-digit characters.

Example:
    Expected Inputs:
        A text field with no OnValueChanged hook, into which "9", "9", "9", "a" are typed one keystroke at a time.
    Expected Outputs:
        CurrentValue accumulates every typed character unmodified, ending as "999a ".
*/
func TestTextFieldOnValueChangedUnsetPreservesPriorBehavior(test *testing.T) {
	layer1, _, _, styleEntry := CommonTestSetup(test)
	textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 10, 10, false, "", true)
	setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
	textFieldEntry := textFieldRegistry.Get(textFieldInstance.layerAlias, textFieldInstance.controlAlias)

	TextField.updateKeyboardEventTextboxWithString("999a")
	assert.Equal(test, "999a ", string(textFieldEntry.CurrentValue))
	assert.Nil(test, textFieldEntry.OnValueChanged)
}

/*
TestSetOnValueChangedHookRunsInsideEventHandling is a test which allows you to verify that a text field's OnValueChanged
hook is called synchronously from the keyboard event handling, by observing that the value it receives already
includes the keystroke being processed.

Example:

	Expected Inputs:
		Focused, empty text field with a hook that records the value it is given, then the key "x".

	Expected Outputs:
		The hook is called with "x" before UpdateEventQueues returns.
*/
func TestSetOnValueChangedHookRunsInsideEventHandling(test *testing.T) {
	layerAlias, styleEntry := setupInputTest(test)
	textField := TextField.Add(layerAlias, "field", styleEntry, 2, 2, 10, 20, false, "", true)
	var receivedValues []string
	textField.SetOnValueChanged(func(current string) string {
		receivedValues = append(receivedValues, current)
		return current
	})
	textField.GetFocus()
	simScreen := startInputSimulation(test)

	pressKey(simScreen, tcell.KeyRune, 'x', tcell.ModNone)

	if len(receivedValues) != 1 || receivedValues[0] != "x" {
		test.Fatalf("expected the hook to be called once with %q, got %q", "x", receivedValues)
	}
}

/*
TestTextFieldSetValueWithWideRunes is a test which allows you to verify that SetValue places the cursor after the last
rune rather than at the value's length in bytes, which for a value of multi byte runes was past the end and made
SetValue itself panic while scrolling the cursor into view.

Example:

	Expected Inputs:
		A text field given the three rune value "日本語" with SetValue, then the screen is updated.

	Expected Outputs:
		No panic, the cursor is at rune index 3, the trailing blank, and GetValue returns "日本語".
*/
func TestTextFieldSetValueWithWideRunes(test *testing.T) {
	layerAlias, styleEntry := setupInputTest(test)
	textField := TextField.Add(layerAlias, "field", styleEntry, 2, 2, 10, 20, false, "", true)
	textField.SetValue("日本語")
	UpdateDisplay(false)
	if cursorPosition := textFieldRegistry.Get(layerAlias, "field").CursorPosition; cursorPosition != 3 {
		test.Fatalf("expected the cursor at rune index 3, got %d", cursorPosition)
	}
	if value := textField.GetValue(); value != "日本語" {
		test.Fatalf("expected value %q, got %q", "日本語", value)
	}
}

/*
TestTextFieldStaleIndexesAreClamped is a test which allows you to verify that a text field cannot index outside its
value through a cursor, viewport or highlight position left behind by a shorter value or set directly, each of which
used to panic on the next keystroke or screen update.

Example:

	Expected Inputs:
		Each case starts from a text field holding "abcdef" and applies its steps: Ctrl+A then SetValue("a") then
		Delete; SetCursorPosition(50) then "x"; SetCursorPosition(-3) then "x"; SetViewportPosition(99) then a screen
		update; SetViewportPosition(-1) then a screen update; and with Shift held, Shift+Right then Shift+Left,
		which leaves the highlight ending at minus one, then Delete with Shift released.

	Expected Outputs:
		No case panics and each ends with the value expected: "a" with the highlight cleared, "abcdefx", "xabcdef",
		"abcdef", "abcdef", and "bcdef".
*/
func TestTextFieldStaleIndexesAreClamped(test *testing.T) {
	testCases := []struct {
		name          string
		applySteps    func(textField TextFieldInstanceType, layerAlias string)
		expectedValue string
	}{
		{"highlight from a longer value", func(textField TextFieldInstanceType, layerAlias string) {
			TextField.updateKeyboardEventManually(layerAlias, "field", []rune("ctrl+a"))
			textField.SetValue("a")
			TextField.updateKeyboardEventManually(layerAlias, "field", []rune("delete"))
		}, "a"},
		{"cursor past end", func(textField TextFieldInstanceType, layerAlias string) {
			textField.SetCursorPosition(50)
			TextField.updateKeyboardEventManually(layerAlias, "field", []rune("x"))
		}, "abcdefx"},
		{"negative cursor", func(textField TextFieldInstanceType, layerAlias string) {
			textField.SetCursorPosition(-3)
			TextField.updateKeyboardEventManually(layerAlias, "field", []rune("x"))
		}, "xabcdef"},
		{"viewport past end", func(textField TextFieldInstanceType, layerAlias string) {
			textField.SetViewportPosition(99)
			UpdateDisplay(false)
		}, "abcdef"},
		{"negative viewport", func(textField TextFieldInstanceType, layerAlias string) {
			textField.SetViewportPosition(-1)
			UpdateDisplay(false)
		}, "abcdef"},
		{"highlight ending before the start", func(textField TextFieldInstanceType, layerAlias string) {
			textField.SetCursorPosition(0)
			setModifierKeys(tcell.ModShift)
			TextField.updateKeyboardEventManually(layerAlias, "field", []rune("shift+right"))
			TextField.updateKeyboardEventManually(layerAlias, "field", []rune("shift+left"))
			setModifierKeys(tcell.ModNone)
			TextField.updateKeyboardEventManually(layerAlias, "field", []rune("delete"))
		}, "bcdef"},
	}
	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			layerAlias, styleEntry := setupInputTest(test)
			textField := TextField.Add(layerAlias, "field", styleEntry, 2, 2, 10, 20, false, "", true)
			textField.SetValue("abcdef")
			testCase.applySteps(textField, layerAlias)
			UpdateDisplay(false)
			if value := textField.GetValue(); value != testCase.expectedValue {
				test.Fatalf("%s: expected value %q, got %q", testCase.name, testCase.expectedValue, value)
			}
			textFieldEntry := textFieldRegistry.Get(layerAlias, "field")
			lastRuneIndex := len(textFieldEntry.CurrentValue) - 1
			if textFieldEntry.CursorPosition < 0 || textFieldEntry.CursorPosition > lastRuneIndex ||
				textFieldEntry.ViewportPosition < 0 || textFieldEntry.ViewportPosition > lastRuneIndex {
				test.Fatalf("%s: cursor %d or viewport %d is outside 0 to %d", testCase.name, textFieldEntry.CursorPosition, textFieldEntry.ViewportPosition, lastRuneIndex)
			}
		})
	}
}

/*
TestTextFieldGettersAndSelection is a test which allows you to verify that a text field's cursor, scroll position,
maximum length, default value, password setting and selection can be read and set through its methods, with
positions clamped to the value, and that a deleted text field is ignored.

Example:

	Expected Inputs:
		A text field 10 wide with a maximum length of 20 and the default value "hello". SetCursorPosition(3),
		SetPasswordProtected(true). SetSelection with (1, 3), (3, 1) and (0, 99), then ClearSelection. Then Delete and
		every getter again.

	Expected Outputs:
		The default value is "hello", the maximum length 20, the viewport 0, and the cursor 3 once set. Password
		protection reads false, then true. The selected text is "ell" with the cursor at 3, "ell" with the cursor at
		1, and "hello", then "" after ClearSelection. A deleted text field reads 0, 0, 0, "", false and "".
*/
func TestTextFieldGettersAndSelection(test *testing.T) {
	layerAlias, styleEntry := setupInputTest(test)
	textField := TextField.Add(layerAlias, "field", styleEntry, 2, 2, 10, 20, false, "hello", true)
	if defaultValue, maxLength := textField.GetDefaultValue(), textField.GetMaxLength(); defaultValue != "hello" || maxLength != 20 {
		test.Fatalf("expected the default value %q and maximum length 20, got %q and %d", "hello", defaultValue, maxLength)
	}
	textField.SetCursorPosition(3)
	if cursorPosition, viewportPosition := textField.GetCursorPosition(), textField.GetViewportPosition(); cursorPosition != 3 || viewportPosition != 0 {
		test.Fatalf("expected the cursor at 3 and the viewport at 0, got %d and %d", cursorPosition, viewportPosition)
	}
	if textField.IsPasswordProtected() {
		test.Fatalf("expected password protection to start off")
	}
	textField.SetPasswordProtected(true)
	if !textField.IsPasswordProtected() {
		test.Fatalf("expected password protection to read true once set")
	}
	for _, step := range []struct {
		startPosition, endPosition int
		expectedText               string
		expectedCursorPosition     int
	}{
		{1, 3, "ell", 3}, {3, 1, "ell", 1}, {0, 99, "hello", 5},
	} {
		textField.SetSelection(step.startPosition, step.endPosition)
		if selectedText := textField.GetSelectedText(); selectedText != step.expectedText {
			test.Fatalf("SetSelection(%d, %d): expected %q, got %q", step.startPosition, step.endPosition, step.expectedText, selectedText)
		}
		if cursorPosition := textField.GetCursorPosition(); cursorPosition != step.expectedCursorPosition {
			test.Fatalf("SetSelection(%d, %d): expected the cursor at %d, got %d", step.startPosition, step.endPosition, step.expectedCursorPosition, cursorPosition)
		}
	}
	textField.ClearSelection()
	if selectedText := textField.GetSelectedText(); selectedText != "" {
		test.Fatalf("expected no selected text after ClearSelection, got %q", selectedText)
	}

	TextField.Delete(layerAlias, "field")
	textField.SetSelection(0, 1)
	textField.ClearSelection()
	if textField.GetCursorPosition() != 0 || textField.GetViewportPosition() != 0 || textField.GetMaxLength() != 0 ||
		textField.GetDefaultValue() != "" || textField.IsPasswordProtected() || textField.GetSelectedText() != "" {
		test.Fatalf("expected a deleted text field to read zeros, false and empty strings")
	}
}

/*
TestTextFieldCopiedTextHasNoSentinel is a test which allows you to verify that the text copy and cut take from a text
field, the same text GetSelectedText returns, never includes the blank sentinel its value is stored with, which Ctrl+A
selects along with the value.

Example:

	Expected Inputs:
		A focused text field holding "hello". Ctrl+A, then SetSelection(1, 3).

	Expected Outputs:
		The text taken is "hello" after Ctrl+A, with no trailing space, and "ell" after SetSelection.
*/
func TestTextFieldCopiedTextHasNoSentinel(test *testing.T) {
	layerAlias, styleEntry := setupInputTest(test)
	textField := TextField.Add(layerAlias, "field", styleEntry, 2, 2, 10, 20, false, "hello", true)
	setFocusedControl(layerAlias, "field", constants.CellTypeTextField)
	getCopiedText := func() string {
		defer lockUIState()()
		return TextField.getSelectedText(textFieldRegistry.Get(layerAlias, "field"))
	}
	lockedTextFieldKeyboardEvent([]rune("ctrl+a"))
	if copiedText := getCopiedText(); copiedText != "hello" {
		test.Fatalf("after Ctrl+A: expected the copied text %q, got %q", "hello", copiedText)
	}
	textField.SetSelection(1, 3)
	if copiedText := getCopiedText(); copiedText != "ell" {
		test.Fatalf("after SetSelection(1, 3): expected the copied text %q, got %q", "ell", copiedText)
	}
}

/*
TestTextFieldCopyAndCutPutCleanTextOnClipboard is a test which allows you to verify that Ctrl+C and Ctrl+X after
Ctrl+A put a text field's value on the system clipboard without its trailing blank sentinel, and that cut also
removes the value. In addition, the following should be noted:

  - The test skips itself when no system clipboard utility is available, since the clipboard cannot be written or
    read back then.

Example:

	Expected Inputs:
		A focused text field holding "hello". Ctrl+A and Ctrl+C, then Ctrl+A and Ctrl+X.

	Expected Outputs:
		The clipboard holds "hello" after each, and after the cut the field's value is empty.
*/
func TestTextFieldCopyAndCutPutCleanTextOnClipboard(test *testing.T) {
	if err := clipboard.WriteAll(""); err != nil {
		test.Skipf("skipping clipboard test: no system clipboard utility is available in this environment: %v", err)
	}
	layerAlias, styleEntry := setupInputTest(test)
	textField := TextField.Add(layerAlias, "field", styleEntry, 2, 2, 10, 20, false, "hello", true)
	setFocusedControl(layerAlias, "field", constants.CellTypeTextField)
	for _, key := range []string{"ctrl+c", "ctrl+x"} {
		lockedTextFieldKeyboardEvent([]rune("ctrl+a"))
		lockedTextFieldKeyboardEvent([]rune(key))
		if clipboardText, err := clipboard.ReadAll(); err != nil || clipboardText != "hello" {
			test.Fatalf("%s: expected the clipboard to hold %q, got %q (%v)", key, "hello", clipboardText, err)
		}
	}
	if value := textField.GetValue(); value != "" {
		test.Fatalf("expected the cut to leave the field empty, got %q", value)
	}
}

/*
TestTextFieldFillCharacter is a test which verifies that a text field draws its empty cells with the style's fill
character in the field's normal colours, that the cursor, a selection and password masking still draw over the fill,
and that a fill character of 0 keeps filling with spaces.

Example:

	Expected Inputs:
	    A text field at (2, 2), six columns wide, holding "ab", drawn once for each case:
	    fill '_' unfocused, fill '_' focused with the cursor at position 2 (just after "ab"), fill '_' focused with the
	    cursor at position 0, fill '_' focused with "ab" selected by SetSelection(0, 1), which leaves the cursor on
	    "b", fill '_' in password mode, and fill 0 unfocused.
	Expected Outputs:
	    Row 2 from column 2 shows "ab____", "ab ___", "ab____", "ab____", "**____" and "ab    " respectively. Fill
	    cells use the text field's foreground and background colours, the cursor cell (column 4, 2 and 3 in the
	    cursor and selection cases) uses the cursor colours, the other selected cell uses the highlight colours, and
	    column 8, just past the field, never shows the fill character.
*/
func TestTextFieldFillCharacter(test *testing.T) {
	testCases := []struct {
		name                string
		fillCharacter       rune
		isFocused           bool
		cursorPosition      int
		isSelected          bool
		isPasswordProtected bool
		expectedText        string
		cursorColumn        int
	}{
		{"unfocused", '_', false, 0, false, false, "ab____", -1},
		{"cursor after the value", '_', true, 2, false, false, "ab ___", 4},
		{"cursor on the first character", '_', true, 0, false, false, "ab____", 2},
		{"selection", '_', true, 2, true, false, "ab____", 3},
		{"password", '_', false, 0, false, true, "**____", -1},
		{"no fill character", 0, false, 0, false, false, "ab    ", -1},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			resetInputState()
			test.Cleanup(resetInputState)
			layer1, _, _, styleEntry := CommonTestSetup(test)
			styleEntry.TextField.ForegroundColor = GetRGBColor(10, 20, 30)
			styleEntry.TextField.BackgroundColor = GetRGBColor(40, 50, 60)
			styleEntry.TextField.CursorForegroundColor = GetRGBColor(70, 80, 90)
			styleEntry.TextField.CursorBackgroundColor = GetRGBColor(100, 110, 120)
			styleEntry.TextField.HighlightForegroundColor = GetRGBColor(130, 140, 150)
			styleEntry.TextField.HighlightBackgroundColor = GetRGBColor(160, 170, 180)
			styleEntry.TextField.FillCharacter = testCase.fillCharacter
			textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 10, testCase.isPasswordProtected, "ab", true)
			if testCase.isFocused {
				setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
			}
			textFieldInstance.SetCursorPosition(testCase.cursorPosition)
			if testCase.isSelected {
				textFieldInstance.SetSelection(0, 1)
			}
			UpdateDisplay(false)

			getCell := func(column int) types.CharacterEntryType { return getCellInformationUnderMouseCursor(column, 2) }
			assertCellsShowText(test, testCase.name, getCell, 2, testCase.expectedText)
			assert.NotEqual(test, '_', getCell(8).Character, "the fill must stay inside the field")
			for column := 2; column < 8; column++ {
				attributeEntry := getCell(column).AttributeEntry
				expectedForegroundColor := styleEntry.TextField.ForegroundColor
				expectedBackgroundColor := styleEntry.TextField.BackgroundColor
				if column == testCase.cursorColumn {
					expectedForegroundColor = styleEntry.TextField.CursorForegroundColor
					expectedBackgroundColor = styleEntry.TextField.CursorBackgroundColor
				} else if testCase.isSelected && column < 4 {
					expectedForegroundColor = styleEntry.TextField.HighlightForegroundColor
					expectedBackgroundColor = styleEntry.TextField.HighlightBackgroundColor
				}
				assert.Equal(test, expectedForegroundColor, attributeEntry.ForegroundColor, fmt.Sprintf("wrong foreground colour at column %d", column))
				assert.Equal(test, expectedBackgroundColor, attributeEntry.BackgroundColor, fmt.Sprintf("wrong background colour at column %d", column))
				assert.Equal(test, constants.CellTypeTextField, attributeEntry.CellType, fmt.Sprintf("wrong cell type at column %d", column))
			}
		})
	}
}

/*
TestTextFieldFillForegroundColor is a test which verifies that a text field draws its fill characters, including the
trailing sentinel blank, in the style's fill foreground colour once IsFillForegroundColorSet is true, while typed
text, password masks, the cursor cell and highlighted cells keep their own colours, and that a style which leaves the
flag false draws its fill exactly as before, in the normal foreground colour.

Example:

	Expected Inputs:
	    A text field at (2, 2), six columns wide, fill character '_', normal colours T, cursor colours C,
	    highlight colours H and fill foreground colour F over the normal background, drawn once for each case:
	    empty value, "a_b" unfocused, "ab" focused with the cursor at 2, "ab" focused with the cursor at 0,
	    "ab" unfocused with SetSelection(0, 1), "ab" unfocused with SetSelection(0, 2) covering the sentinel,
	    "ab" in password mode, "ab" with the flag left false (the unchanged default style), "ab" with a fill
	    colour set but the flag false, and "ab" with the flag true and a fill colour of ColorType 0.
	Expected Outputs:
	    Row 2 from column 2 shows, with its colour pattern:
	    "______" FFFFFF, "a_b___" TTTFFF, "ab ___" TTCFFF, "ab____" CTFFFF, "ab____" HHFFFF, "ab ___" HHHFFF,
	    "**____" TTFFFF, "ab____" TTTTTT, "ab____" TTTTTT and "ab____" TTZZZZ, where Z is ColorType 0 over
	    the normal background.
*/
func TestTextFieldFillForegroundColor(test *testing.T) {
	textColour := GetRGBColor(10, 20, 30)
	backgroundColour := GetRGBColor(40, 50, 60)
	cursorForegroundColour := GetRGBColor(70, 80, 90)
	cursorBackgroundColour := GetRGBColor(100, 110, 120)
	highlightForegroundColour := GetRGBColor(130, 140, 150)
	highlightBackgroundColour := GetRGBColor(160, 170, 180)
	fillColour := GetRGBColor(200, 210, 220)
	colours := map[rune][2]constants.ColorType{
		'T': {textColour, backgroundColour},
		'C': {cursorForegroundColour, cursorBackgroundColour},
		'H': {highlightForegroundColour, highlightBackgroundColour},
		'F': {fillColour, backgroundColour},
		'Z': {constants.ColorType(0), backgroundColour},
	}
	testCases := []struct {
		name                     string
		value                    string
		fillForegroundColour     constants.ColorType
		isFillForegroundColorSet bool
		isFocused                bool
		cursorPosition           int
		selectionEnd             int
		isPasswordProtected      bool
		expectedText             string
		expectedColours          string
	}{
		{"empty field", "", fillColour, true, false, 0, -1, false, "______", "FFFFFF"},
		{"typed underscore stays text coloured", "a_b", fillColour, true, false, 0, -1, false, "a_b___", "TTTFFF"},
		{"cursor on the sentinel", "ab", fillColour, true, true, 2, -1, false, "ab ___", "TTCFFF"},
		{"cursor on the first character", "ab", fillColour, true, true, 0, -1, false, "ab____", "CTFFFF"},
		{"selection inside the value", "ab", fillColour, true, false, 0, 1, false, "ab____", "HHFFFF"},
		{"selection covering the sentinel", "ab", fillColour, true, false, 0, 2, false, "ab ___", "HHHFFF"},
		{"password", "ab", fillColour, true, false, 0, -1, true, "**____", "TTFFFF"},
		{"unchanged default style", "ab", 0, false, false, 0, -1, false, "ab____", "TTTTTT"},
		{"colour without the flag", "ab", fillColour, false, false, 0, -1, false, "ab____", "TTTTTT"},
		{"zero colour with the flag", "ab", constants.ColorType(0), true, false, 0, -1, false, "ab____", "TTZZZZ"},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			resetInputState()
			test.Cleanup(resetInputState)
			layer1, _, _, styleEntry := CommonTestSetup(test)
			styleEntry.TextField.ForegroundColor = textColour
			styleEntry.TextField.BackgroundColor = backgroundColour
			styleEntry.TextField.CursorForegroundColor = cursorForegroundColour
			styleEntry.TextField.CursorBackgroundColor = cursorBackgroundColour
			styleEntry.TextField.HighlightForegroundColor = highlightForegroundColour
			styleEntry.TextField.HighlightBackgroundColor = highlightBackgroundColour
			styleEntry.TextField.FillCharacter = '_'
			if testCase.isFillForegroundColorSet || testCase.fillForegroundColour != 0 {
				styleEntry.TextField.FillForegroundColor = testCase.fillForegroundColour
				styleEntry.TextField.IsFillForegroundColorSet = testCase.isFillForegroundColorSet
			}
			textFieldInstance := layer1.AddTextField(styleEntry, 2, 2, 6, 10, testCase.isPasswordProtected, testCase.value, true)
			if testCase.isFocused {
				setFocusedControl(layer1.layerAlias, textFieldInstance.controlAlias, constants.CellTypeTextField)
			}
			textFieldInstance.SetCursorPosition(testCase.cursorPosition)
			if testCase.selectionEnd >= 0 {
				textFieldInstance.SetSelection(0, testCase.selectionEnd)
			}
			UpdateDisplay(false)

			getCell := func(column int) types.CharacterEntryType { return getCellInformationUnderMouseCursor(column, 2) }
			assertCellsShowText(test, testCase.name, getCell, 2, testCase.expectedText)
			assertCellColours(test, testCase.name, getCell, 2, testCase.expectedColours, colours)
		})
	}
}
