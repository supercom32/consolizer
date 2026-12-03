package consolizer

import (
	"fmt"
	"github.com/atotto/clipboard"
	"github.com/supercom32/consolizer/memory"
	"github.com/supercom32/consolizer/stringformat"
	"strings"
	"unicode"

	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/types"
)

/*
TextboxInstanceType is a structure which contains the base control instance for a textbox.
*/
type TextboxInstanceType struct {
	BaseControlInstanceType
}

/*
textboxType is a structure which contains the methods for managing textboxes.
*/
type textboxType struct{}

var textbox textboxType
var textboxRegistry = memory.NewControlMemoryManager[types.TextboxEntryType]()

/*
getTextbox is a method which allows you to retrieve the entry holding a textbox's state by its layer and alias. If the
textbox does not exist, the program fails with a fatal error. The caller must hold uiStateMutex.

Example:

	textboxEntry := getTextbox("layer1", "textbox1")
*/
func getTextbox(layerAlias string, textboxAlias string) *types.TextboxEntryType {
	// Use the generic memory manager to retrieve the textbox entry
	textboxEntry, isFound := textboxRegistry.Lookup(layerAlias, textboxAlias)
	if !isFound {
		safeSttyPanic(fmt.Sprintf("The requested text with alias '%s' on layer '%s' could not be returned since it does not exist.", textboxAlias, layerAlias))
	}
	return textboxEntry
}

/*
IsTextboxExists is a method which allows you to check if a textbox exists on a layer.

Example:
    exists := IsTextboxExists("layer1", "textbox1")
*/
func IsTextboxExists(layerAlias string, textboxAlias string) bool {
	// Use the generic memory manager to check existence
	return textboxRegistry.IsExists(layerAlias, textboxAlias)
}

/*
GetTooltip is a method which allows you to retrieve the tooltip associated with this textbox. In addition, the
following should be noted:

- The tooltip is automatically created when the textbox is added.

- Use the returned instance to continue chaining method calls.

- Follow the same pattern as other controls for consistency.

Example:
    textbox.GetTooltip().SetText("This is a tooltip")
*/
func (shared *TextboxInstanceType) GetTooltip() *TextboxInstanceType {
	defer lockUIState()()
	// No need to retrieve the tooltip, just return self for chaining
	return shared
}

/*
SetTooltipText is a method which allows you to set the text for the tooltip associated with this textbox.

Example:
    textbox.SetTooltipText("This is a tooltip")
*/
func (shared *TextboxInstanceType) SetTooltipText(text string) *TextboxInstanceType {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		var tooltipInstance TooltipInstanceType
		tooltipInstance.layerAlias = shared.layerAlias
		tooltipInstance.controlAlias = textboxEntry.TooltipAlias
		tooltipInstance.setValue(text)
	}
	return shared
}

/*
EnableTooltip is a method which allows you to enable or disable the tooltip associated with this textbox.

Example:
    textbox.EnableTooltip(true)
*/
func (shared *TextboxInstanceType) EnableTooltip(enabled bool) *TextboxInstanceType {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		var tooltipInstance TooltipInstanceType
		tooltipInstance.layerAlias = shared.layerAlias
		tooltipInstance.controlAlias = textboxEntry.TooltipAlias
		tooltipInstance.setEnabled(enabled)
	}
	return shared
}

/*
SetText is a method which allows you to replace all of the text in a textbox. Lines are separated by newline
characters, and Windows style carriage return and newline pairs are treated as a single newline. The cursor, viewport
and any highlight are reset to the start of the text, and the scroll bars are updated to fit it. If the textbox
instance no longer exists, then no operation takes place. In addition, the following should be noted:

  - Each line is stored with a trailing blank sentinel rune, matching lines produced by typing, so the caret can
    rest past the last character and editing behaves the same on set and typed text. GetText leaves the sentinel
    out, so it returns the text given here, with any carriage return and newline pairs as single newlines.

Example:

	textbox.SetText("Hello\nWorld")
*/
func (shared *TextboxInstanceType) SetText(text string) *TextboxInstanceType {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
		textData := make([][]rune, 0, len(lines))
		for _, currentLine := range lines {
			textData = append(textData, append(stringformat.GetRunesFromString(currentLine), ' '))
		}
		textboxEntry.TextData = textData
		textboxEntry.CursorXLocation, textboxEntry.CursorYLocation = 0, 0
		textboxEntry.ViewportXLocation, textboxEntry.ViewportYLocation = 0, 0
		textboxEntry.HighlightStartX, textboxEntry.HighlightStartY = 0, 0
		textboxEntry.HighlightEndX, textboxEntry.HighlightEndY = 0, 0
		textboxEntry.IsHighlightActive = false
		textboxEntry.IsHighlightModeToggled = false
		textbox.setTextboxMaxScrollBarValues(shared.layerAlias, shared.controlAlias)
		textbox.updateScrollbarBasedOnTextboxViewport(shared.layerAlias, shared.controlAlias)
	}
	return shared
}

/*
GetText is a method which allows you to retrieve all of the text in a textbox, with its lines separated by newline
characters. The trailing blank sentinel rune each line is stored with is left out, so the text returned is exactly
what was typed or given to SetText. If the textbox instance no longer exists, then an empty string is returned.

Example:

	text := textbox.GetText()
*/
func (shared *TextboxInstanceType) GetText() string {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		var text strings.Builder
		for i, line := range textboxEntry.TextData {
			if lineLength := len(line); lineLength > 0 && line[lineLength-1] == ' ' {
				line = line[:lineLength-1]
			}
			text.WriteString(string(line))
			if i < len(textboxEntry.TextData)-1 {
				text.WriteString("\n")
			}
		}
		return text.String()
	}
	return ""
}

/*
SetViewport is a method which allows you to set the current viewport for a textbox. If the textbox instance no longer
exists, then no operation takes place.

Example:
    textbox.SetViewport(0, 0)
*/
func (shared *TextboxInstanceType) SetViewport(xLocation int, yLocation int) *TextboxInstanceType {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		textboxEntry.ViewportXLocation = xLocation
		textboxEntry.ViewportYLocation = yLocation
	}
	return shared
}

/*
SetWordWrap is a method which allows you to enable or disable word wrapping for a textbox. If the textbox instance no
longer exists, then no operation takes place. In addition, the following should be noted:

- When word wrapping is enabled, text will automatically wrap at word boundaries.

- The horizontal scrollbar will be hidden when word wrapping is enabled.

- Returns the textbox instance for method chaining.

Example:
    textbox.SetWordWrap(true)
*/
func (shared *TextboxInstanceType) SetWordWrap(enabled bool) *TextboxInstanceType {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		textboxEntry.IsWordWrapEnabled = enabled

		// Update scrollbar visibility
		if enabled {
			// Hide horizontal scrollbar when word wrap is enabled
			if hScrollBarEntry, isFound := scrollbarRegistry.Lookup(shared.layerAlias, textboxEntry.HorizontalScrollbarAlias); isFound {
				hScrollBarEntry.IsVisible = false
				hScrollBarEntry.IsEnabled = false
			}
		} else {
			// Show horizontal scrollbar when word wrap is disabled (if needed)
			textbox.setTextboxMaxScrollBarValues(shared.layerAlias, shared.controlAlias)
		}
	}
	return shared
}

/*
SetAutoIndent is a method which allows you to enable or disable auto-indentation for a textbox. If the textbox instance
no longer exists, then no operation takes place. In addition, the following should be noted:

- When auto-indent is enabled, new lines will inherit the indentation of the previous line.

- Returns the textbox instance for method chaining.

Example:
    textbox.SetAutoIndent(true)
*/
func (shared *TextboxInstanceType) SetAutoIndent(enabled bool) *TextboxInstanceType {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		textboxEntry.IsAutoIndentEnabled = enabled
	}
	return shared
}

/*
GetCursorPosition is a method which allows you to obtain where a textbox's cursor is, as the zero based index of the
character within its line and the zero based index of the line. The character index counts runes, not screen
columns, and may equal the length of the line, which places the cursor just after its last character. If the textbox
does not exist, zero and zero are returned.

Example:

	characterIndex, lineIndex := textbox.GetCursorPosition()
*/
func (shared *TextboxInstanceType) GetCursorPosition() (int, int) {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		return textboxEntry.CursorXLocation, textboxEntry.CursorYLocation
	}
	return 0, 0
}

/*
SetCursorPosition is a method which allows you to move a textbox's cursor to a character within a line, given as the
zero based index of the character within the line and the zero based index of the line, as returned by
GetCursorPosition. A line index outside the text is moved to the nearest line, and a character index outside its line
to the nearest position in it, which may be just after the line's last character. The textbox scrolls to show the
cursor, and its scroll bars follow. If the textbox does not exist, no operation occurs.

Example:

	textbox.SetCursorPosition(0, 2)
*/
func (shared *TextboxInstanceType) SetCursorPosition(characterIndex int, lineIndex int) {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		textbox.updateCursor(textboxEntry, getClampedIndex(characterIndex, 0, characterIndex), lineIndex)
		textbox.updateViewport(textboxEntry)
		textbox.updateScrollbarBasedOnTextboxViewport(shared.layerAlias, shared.controlAlias)
	}
}

/*
GetViewport is a method which allows you to obtain how far a textbox is scrolled, as the screen column offset of its
first visible column and the index of its first visible row. With word wrap enabled, rows are wrapped rows rather than
lines, and the column offset is always zero. If the textbox does not exist, zero and zero are returned.

Example:

	columnOffset, rowIndex := textbox.GetViewport()
*/
func (shared *TextboxInstanceType) GetViewport() (int, int) {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		return textboxEntry.ViewportXLocation, textboxEntry.ViewportYLocation
	}
	return 0, 0
}

/*
IsWordWrapEnabled is a method which allows you to check whether a textbox wraps long lines onto further rows, as set
with SetWordWrap. If the textbox does not exist, false is returned.

Example:

	isWrapped := textbox.IsWordWrapEnabled()
*/
func (shared *TextboxInstanceType) IsWordWrapEnabled() bool {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		return textboxEntry.IsWordWrapEnabled
	}
	return false
}

/*
IsAutoIndentEnabled is a method which allows you to check whether a new line in a textbox starts with the indentation
of the line before it, as set with SetAutoIndent. If the textbox does not exist, false is returned.

Example:

	isIndented := textbox.IsAutoIndentEnabled()
*/
func (shared *TextboxInstanceType) IsAutoIndentEnabled() bool {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		return textboxEntry.IsAutoIndentEnabled
	}
	return false
}

/*
GetSelectedText is a method which allows you to obtain the text currently selected in a textbox, whether the user
selected it or it was set with SetSelection. Lines are separated by newline characters, and the blank sentinel each
line is stored with is left out, so a selection that runs to the end of its last line does not end with a newline. If
nothing is selected, or the textbox does not exist, an empty string is returned.

Example:

	selectedText := textbox.GetSelectedText()
*/
func (shared *TextboxInstanceType) GetSelectedText() string {
	defer lockUIState()()
	textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias)
	if !isFound {
		return ""
	}
	return textbox.getSelectedText(textboxEntry)
}

/*
getSelectedText is a method which allows you to obtain the text selected in a textbox exactly as GetSelectedText
returns it, with lines separated by newline characters and each line's blank sentinel left out, for a caller that
already holds uiStateMutex. Copy and cut use it for the text they put on the clipboard. If nothing is selected, an
empty string is returned.

Example:

	selectedText := textbox.getSelectedText(textboxEntry)
*/
func (shared *textboxType) getSelectedText(textboxEntry *types.TextboxEntryType) string {
	if !textboxEntry.IsHighlightActive || len(textboxEntry.TextData) == 0 {
		return ""
	}
	startX, startY, endX, endY := shared.getSelectionBounds(textboxEntry)
	var selectedText strings.Builder
	for lineIndex := startY; lineIndex <= endY; lineIndex++ {
		line := textboxEntry.TextData[lineIndex]
		// The last rune of every line is its sentinel, which is never part of the text.
		lineEnd := len(line) - 1
		firstIndex, lastIndex := 0, lineEnd-1
		if lineIndex == startY {
			firstIndex = startX
		}
		if lineIndex == endY {
			lastIndex = getClampedIndex(endX, -1, lineEnd-1)
		}
		if firstIndex <= lastIndex {
			selectedText.WriteString(string(line[firstIndex : lastIndex+1]))
		}
		if lineIndex < endY {
			selectedText.WriteString("\n")
		}
	}
	return selectedText.String()
}

/*
SetSelection is a method which allows you to select text in a textbox, from one character to another, both included,
each given as the zero based index of the character within its line and the zero based index of the line, as for
SetCursorPosition. The ends may be given in either order. Positions outside the text are moved to the nearest valid
position. The cursor is placed at the second position given, the textbox scrolls to show it, and the selection is
drawn and then used by copy, cut, and deletion exactly as one the user made. If the textbox does not exist, no
operation occurs.

Example:

	textbox.SetSelection(0, 0, 4, 0)
*/
func (shared *TextboxInstanceType) SetSelection(startCharacterIndex int, startLineIndex int, endCharacterIndex int, endLineIndex int) {
	defer lockUIState()()
	textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias)
	if !isFound {
		return
	}
	textbox.updateCursor(textboxEntry, getClampedIndex(startCharacterIndex, 0, startCharacterIndex), startLineIndex)
	textboxEntry.HighlightStartX, textboxEntry.HighlightStartY = textboxEntry.CursorXLocation, textboxEntry.CursorYLocation
	textbox.updateCursor(textboxEntry, getClampedIndex(endCharacterIndex, 0, endCharacterIndex), endLineIndex)
	textboxEntry.HighlightEndX, textboxEntry.HighlightEndY = textboxEntry.CursorXLocation, textboxEntry.CursorYLocation
	textboxEntry.IsHighlightActive = true
	textboxEntry.IsHighlightModeToggled = false
	textbox.updateViewport(textboxEntry)
	textbox.updateScrollbarBasedOnTextboxViewport(shared.layerAlias, shared.controlAlias)
}

/*
ClearSelection is a method which allows you to clear any text selected in a textbox, leaving the text and the cursor
where they are. If the textbox does not exist, no operation occurs.

Example:

	textbox.ClearSelection()
*/
func (shared *TextboxInstanceType) ClearSelection() {
	defer lockUIState()()
	if textboxEntry, isFound := textboxRegistry.Lookup(shared.layerAlias, shared.controlAlias); isFound {
		textboxEntry.IsHighlightActive = false
		textboxEntry.IsHighlightModeToggled = false
	}
}

/*
getSelectionBounds is a method which allows you to obtain a textbox's selection as its earlier end and its later end,
each as a character index and a line index, with both ends brought inside the text. The selection runs between its
recorded start and the cursor, in whichever order they fall. The caller must hold uiStateMutex and the textbox must
hold at least one line.

Example:

	startX, startY, endX, endY := textbox.getSelectionBounds(textboxEntry)
*/
func (shared *textboxType) getSelectionBounds(textboxEntry *types.TextboxEntryType) (int, int, int, int) {
	startX, startY := textboxEntry.HighlightStartX, textboxEntry.HighlightStartY
	endX, endY := textboxEntry.CursorXLocation, textboxEntry.CursorYLocation
	if endY < startY || (endY == startY && endX < startX) {
		startX, startY, endX, endY = endX, endY, startX, startY
	}
	lastLineIndex := len(textboxEntry.TextData) - 1
	startY = getClampedIndex(startY, 0, lastLineIndex)
	endY = getClampedIndex(endY, 0, lastLineIndex)
	startX = getClampedIndex(startX, 0, len(textboxEntry.TextData[startY])-1)
	endX = getClampedIndex(endX, 0, len(textboxEntry.TextData[endY])-1)
	return startX, startY, endX, endY
}

/*
insertCharacterUsingAbsoluteCoordinates is a method which allows you to insert a character at a specific position in a
textbox. In addition, the following should be noted:

- The character is inserted at the specified x and y coordinates.

- The text after the insertion point is shifted right.

- The cursor position is updated to after the inserted character.

Example:
    textbox.insertCharacterUsingAbsoluteCoordinates(entry, 5, 0, 'A')
*/
func (shared *textboxType) insertCharacterUsingAbsoluteCoordinates(textboxEntry *types.TextboxEntryType, xLocation int, yLocation int, characterToInsert rune) {
	stringDataSuffixAfterInsert := textboxEntry.TextData[yLocation][xLocation:len(textboxEntry.TextData[yLocation])]
	textboxEntry.TextData[yLocation] = append([]rune{}, textboxEntry.TextData[yLocation][:xLocation]...)
	textboxEntry.TextData[yLocation] = append(textboxEntry.TextData[yLocation][:xLocation], characterToInsert)
	textboxEntry.TextData[yLocation] = append(textboxEntry.TextData[yLocation], stringDataSuffixAfterInsert...)
	textboxEntry.CursorXLocation++
}

/*
backspaceCharacterUsingRelativeCoordinates is a method which allows you to delete the character before the cursor.
In addition, the following should be noted:

- If at the beginning of a line, moves the cursor to the end of the previous line.

- If at the beginning of the first line, no action is taken.

- The cursor position is updated after the deletion.

Example:
    textbox.backspaceCharacterUsingRelativeCoordinates(entry)
*/
func (shared *textboxType) backspaceCharacterUsingRelativeCoordinates(textboxEntry *types.TextboxEntryType) {
	// If nothing left to backspace, do nothing.
	if textboxEntry.CursorXLocation == 0 && textboxEntry.CursorYLocation == 0 {
		return
	} else if textboxEntry.CursorXLocation == 0 {
		// If at the beginning of a line, move cursor the previous line ending.

		textboxEntry.CursorXLocation = len(textboxEntry.TextData[textboxEntry.CursorYLocation-1]) - 1
		shared.moveRemainingTextToPreviousLine(textboxEntry, textboxEntry.CursorYLocation)
		textboxEntry.CursorYLocation--
		return
	}

	// Otherwise, just backspace a single character.

	textboxEntry.CursorXLocation--
	shared.deleteCharacterUsingAbsoluteCoordinates(textboxEntry, textboxEntry.CursorXLocation, textboxEntry.CursorYLocation)
}

/*
deleteCharacterUsingAbsoluteCoordinates is a method which allows you to delete a character at a specific position. In
addition, the following should be noted:

- The character at the specified x and y coordinates is deleted.

- If at the end of a line, moves the next line up if possible.

- The cursor position is updated after the deletion.

Example:
    textbox.deleteCharacterUsingAbsoluteCoordinates(entry, 5, 0)
*/
func (shared *textboxType) deleteCharacterUsingAbsoluteCoordinates(textboxEntry *types.TextboxEntryType, xLocation int, yLocation int) {
	// If cursor yLocation is out of bounds, do nothing.
	if yLocation >= len(textboxEntry.TextData) {
		return
	}

	// If cursor xLocation is at/out of bounds, move previous line to current line and position.
	if xLocation >= len(textboxEntry.TextData[yLocation])-1 {
		if len(textboxEntry.TextData)-1 == yLocation && (len(textboxEntry.TextData[yLocation]) <= 1 || xLocation >= len(textboxEntry.TextData[yLocation])-1) {
			return
		}

		// This is a complex operation that joins lines

		textboxEntry.TextData[yLocation] = textboxEntry.TextData[yLocation][:len(textboxEntry.TextData[yLocation])-1]
		textboxEntry.TextData[yLocation] = append(textboxEntry.TextData[yLocation], textboxEntry.TextData[yLocation+1]...)
		copy(textboxEntry.TextData[yLocation+1:], textboxEntry.TextData[yLocation+2:])
		textboxEntry.TextData = textboxEntry.TextData[:len(textboxEntry.TextData)-1]
		return
	}

	// Record the character being deleted for undo

	// Remove the current character.
	stringDataSuffixAfterInsert := textboxEntry.TextData[yLocation][xLocation+1 : len(textboxEntry.TextData[yLocation])]
	textboxEntry.TextData[yLocation] = append([]rune{}, textboxEntry.TextData[yLocation][:xLocation]...)
	textboxEntry.TextData[yLocation] = append(textboxEntry.TextData[yLocation], stringDataSuffixAfterInsert...)
}

/*
moveRemainingTextToPreviousLine is a method which allows you to move text from the current line to the previous line.
In addition, the following should be noted:

- If the cursor is at the beginning of a line, the text after the cursor is moved to the previous line.

- The cursor position is updated to the end of the previous line.

- The current line is removed if it becomes empty after the move.

Example:
    textbox.moveRemainingTextToPreviousLine(entry, 1)
*/
func (shared *textboxType) moveRemainingTextToPreviousLine(textboxEntry *types.TextboxEntryType, yLocation int) {
	// If the only row of text or the cursor yLocation is out of bounds, then exit.
	if len(textboxEntry.TextData) == 1 || yLocation >= len(textboxEntry.TextData) {
		return
	}
	textboxEntry.TextData[yLocation-1] = textboxEntry.TextData[yLocation-1][:len(textboxEntry.TextData[yLocation-1])-1]
	textboxEntry.TextData[yLocation-1] = append(textboxEntry.TextData[yLocation-1], textboxEntry.TextData[yLocation]...)
	textboxEntry.TextData = shared.removeLine(textboxEntry.TextData, yLocation)
}

/*
removeLine is a method which allows you to remove a line from a textbox. In addition, the following should be noted:

- The line at the specified index is removed.

- The remaining lines are shifted up to fill the gap.

Example:
    textData = textbox.removeLine(textData, 1)
*/
func (shared *textboxType) removeLine(textData [][]rune, index int) [][]rune {
	return append(textData[:index], textData[index+1:]...)
}

/*
insertLine is a method which allows you to insert a new line into a textbox. In addition, the following should be noted:

- A new line is inserted at the specified index.

- If the index is out of bounds, the line is appended to the end.

Example:
    textData = textbox.insertLine(textData, rune{' '}, 1)
*/
func (shared *textboxType) insertLine(textData [][]rune, lineData []rune, index int) [][]rune {
	// If the index provided is inbounds, insert the line data accordingly.
	if index < len(textData) {
		textData = append(textData[:index+1], textData[index:]...)
		textData[index] = lineData
	} else {
		// Otherwise, append the line data to the end of the array.
		textData = append(textData, []rune{' '})
	}
	return textData
}

/*
moveTextAfterCursorToNextLine is a method which allows you to move text after your cursor to a new line underneath it.
In addition, the following should be noted:

- Creates a new line with a default space character.

- Copies all text after the cursor position to the new line.

- Truncates the current line at the cursor position.

- Updates the cursor position to the start of the new line.

- Maintains proper text formatting and cursor visibility.

Example:
    textbox.moveTextAfterCursorToNextLine(entry, 0)
*/
func (shared *textboxType) moveTextAfterCursorToNextLine(textboxEntry *types.TextboxEntryType, yLocation int) {
	// Record operation for undo - this is a complex operation that splits a line
	lineText := make([]rune, len(textboxEntry.TextData[yLocation]))
	copy(lineText, textboxEntry.TextData[yLocation])

	// Create a new line with our default ' ' rune.
	textboxEntry.TextData = shared.insertLine(textboxEntry.TextData, []rune{' '}, yLocation+1)

	// Copy everything past our cursor on the current line.
	charactersToCopy := textboxEntry.TextData[textboxEntry.CursorYLocation][textboxEntry.CursorXLocation:]
	copyOfCharacters := make([]rune, len(textboxEntry.TextData[textboxEntry.CursorYLocation][textboxEntry.CursorXLocation:]))
	copy(copyOfCharacters, charactersToCopy)

	// Make our current line = everything up to our cursor + ' ' ending.
	textboxEntry.TextData[textboxEntry.CursorYLocation] = append(textboxEntry.TextData[textboxEntry.CursorYLocation][:textboxEntry.CursorXLocation], ' ')

	// Move to the next line
	textboxEntry.CursorYLocation++
	textboxEntry.CursorXLocation = 0

	// Apply auto-indentation if enabled
	if textboxEntry.IsAutoIndentEnabled {
		// Get the indentation from the previous line
		indentation := []rune{}
		for _, char := range textboxEntry.TextData[textboxEntry.CursorYLocation-1] {
			if unicode.IsSpace(char) {
				indentation = append(indentation, char)
			} else {
				break
			}
		}

		// Apply the indentation to the new line
		if len(indentation) > 0 {
			// Create a new line with indentation + copied text
			newLine := make([]rune, len(indentation)+len(copyOfCharacters))
			copy(newLine, indentation)
			copy(newLine[len(indentation):], copyOfCharacters)
			textboxEntry.TextData[textboxEntry.CursorYLocation] = newLine
			textboxEntry.CursorXLocation = len(indentation)
		} else {
			// No indentation, just use the copied text
			textboxEntry.TextData[textboxEntry.CursorYLocation] = make([]rune, len(copyOfCharacters))
			copy(textboxEntry.TextData[textboxEntry.CursorYLocation], copyOfCharacters)
		}
	} else {
		// No auto-indent, just paste the copied text
		textboxEntry.TextData[textboxEntry.CursorYLocation] = make([]rune, len(copyOfCharacters))
		copy(textboxEntry.TextData[textboxEntry.CursorYLocation], copyOfCharacters)
	}
}

/*
updateScrollbarBasedOnTextboxViewport is a method which allows you to update the scrollbar positions based on the
current viewport position of a textbox. In addition, the following should be noted:

- Updates both horizontal and vertical scrollbars if they exist.

- Adjusts the scrollbar handle positions to match the viewport position.

- Ensures the scrollbars accurately reflect the current view of the textbox.

Example:
    textbox.updateScrollbarBasedOnTextboxViewport("layer1", "textbox1")
*/
func (shared *textboxType) updateScrollbarBasedOnTextboxViewport(layerAlias string, textboxAlias string) {
	textboxEntry, isFound := textboxRegistry.Lookup(layerAlias, textboxAlias)
	if !isFound {
		return
	}

	// Update horizontal scrollbar if it exists
	if horizontalScrollbarEntry, isFound := scrollbarRegistry.Lookup(layerAlias, textboxEntry.HorizontalScrollbarAlias); isFound {
		horizontalScrollbarEntry.ScrollValue = textboxEntry.ViewportXLocation
		scrollbar.computeHandlePositionByScrollValue(layerAlias, textboxEntry.HorizontalScrollbarAlias)
	}

	// Update vertical scrollbar if it exists
	if verticalScrollbarEntry, isFound := scrollbarRegistry.Lookup(layerAlias, textboxEntry.VerticalScrollbarAlias); isFound {
		verticalScrollbarEntry.ScrollValue = textboxEntry.ViewportYLocation
		scrollbar.computeHandlePositionByScrollValue(layerAlias, textboxEntry.VerticalScrollbarAlias)
	}
}

/*
getMaxHorizontalTextValue is a method which allows you to retrieve the widest line in a textbox measured in printed
columns. Wide runes count as two columns, so the value is the exact number of terminal cells the longest line
occupies and is used directly as the ceiling for the horizontal scrollbar.

Example:
    maxWidth := textbox.getMaxHorizontalTextValue("layer1", "textbox1")
*/
func (shared *textboxType) getMaxHorizontalTextValue(layerAlias string, textboxAlias string) int {
	textboxEntry, isFound := textboxRegistry.Lookup(layerAlias, textboxAlias)
	if !isFound {
		return 0
	}

	// Ensure TextData is initialized
	if len(textboxEntry.TextData) == 0 {
		return 0
	}

	maxHorizontalValue := 0
	for _, currentLine := range textboxEntry.TextData {
		lengthOfLine := stringformat.GetWidthOfRunesWhenPrinted(currentLine)
		if lengthOfLine > maxHorizontalValue {
			maxHorizontalValue = lengthOfLine
		}
	}
	return maxHorizontalValue
}

/*
setTextboxMaxScrollBarValues is a method which allows you to update the scrollbar limits based on text content. In
addition, the following should be noted:

- Updates both horizontal and vertical scrollbar maximum values.

- Disables scrollbars if the content fits within the viewport.

- Ensures scrollbars accurately reflect the text dimensions.

Example:
    textbox.setTextboxMaxScrollBarValues("layer1", "textbox1")
*/
func (shared *textboxType) setTextboxMaxScrollBarValues(layerAlias string, textboxAlias string) {
	textboxEntry, isFound := textboxRegistry.Lookup(layerAlias, textboxAlias)
	if !isFound {
		return
	}

	// Ensure TextData is initialized
	if len(textboxEntry.TextData) == 0 {
		textboxEntry.TextData = [][]rune{[]rune{' '}}
	}

	// Scrollbar values live in the same DISPLAY space the viewport does: the vertical ceiling is the wrapped-row
	// count and the horizontal ceiling is the widest row's printed column count. Word wrap removes horizontal
	// scrolling entirely.
	wrappedRows := shared.getWrappedRows(textboxEntry.TextData, textboxEntry.Width, textboxEntry.IsWordWrapEnabled)
	maxVerticalValue := len(wrappedRows)
	maxHorizontalValue := 0
	if !textboxEntry.IsWordWrapEnabled {
		maxHorizontalValue = shared.getMaxHorizontalTextValue(layerAlias, textboxAlias)
	}

	// Check if horizontal and vertical scrollbars exist
	hScrollBarEntry, isFound := scrollbarRegistry.Lookup(layerAlias, textboxEntry.HorizontalScrollbarAlias)
	if !isFound {
		return
	}
	vScrollBarEntry, isFound := scrollbarRegistry.Lookup(layerAlias, textboxEntry.VerticalScrollbarAlias)
	if !isFound {
		return
	}

	maxHorizontalValue = maxHorizontalValue - textboxEntry.Width
	// If the max horizontal width is smaller than the textbox width, disable scrolling.
	if maxHorizontalValue <= 0 {
		maxHorizontalValue = 0
		hScrollBarEntry.IsEnabled = false
		hScrollBarEntry.IsVisible = false
	} else {
		hScrollBarEntry.IsEnabled = true
		hScrollBarEntry.IsVisible = true
	}

	maxVerticalValue = maxVerticalValue - textboxEntry.Height
	// If the max vertical height is smaller than the textbox height, disable scrolling.
	if maxVerticalValue <= 0 {
		maxVerticalValue = 0
		vScrollBarEntry.IsEnabled = false
		vScrollBarEntry.IsVisible = false
	} else {
		vScrollBarEntry.IsEnabled = true
		vScrollBarEntry.IsVisible = true
	}

	hScrollBarEntry.MaxScrollValue = maxHorizontalValue
	vScrollBarEntry.MaxScrollValue = maxVerticalValue
}

/*
getScrollbarGeometry is a method which allows you to obtain where a textbox's two scroll bars belong, as the column,
row and length of the horizontal scroll bar followed by the column, row and length of the vertical one. Without a
border, the horizontal scroll bar runs along the row below the text area and the vertical one down the column to its
right, each as long as the text area. With a border, both move one cell further out and lengthen by two cells so
they run along the outside of the border.

Example:

	hXLocation, hYLocation, hLength, vXLocation, vYLocation, vLength := textbox.getScrollbarGeometry(textboxEntry)
*/
func (shared *textboxType) getScrollbarGeometry(textboxEntry *types.TextboxEntryType) (int, int, int, int, int, int) {
	hScrollbarXLocation := textboxEntry.XLocation
	hScrollbarYLocation := textboxEntry.YLocation + textboxEntry.Height
	hScrollbarLength := textboxEntry.Width
	vScrollbarXLocation := textboxEntry.XLocation + textboxEntry.Width
	vScrollbarYLocation := textboxEntry.YLocation
	vScrollbarLength := textboxEntry.Height
	if textboxEntry.IsBorderDrawn {
		hScrollbarXLocation--
		hScrollbarYLocation++
		hScrollbarLength += 2
		vScrollbarXLocation++
		vScrollbarYLocation--
		vScrollbarLength += 2
	}
	return hScrollbarXLocation, hScrollbarYLocation, hScrollbarLength, vScrollbarXLocation, vScrollbarYLocation, vScrollbarLength
}

/*
updateLayout is a method which allows you to bring everything derived from a textbox's position, size and border back
in line with them, and is called whenever any of those change after the textbox is added. Its scroll bars and tooltip
are moved and resized to match, the scroll bar ranges are recomputed for the new text area, the viewport is pulled
back so it never scrolls past the end of the text, and the scroll bar handles are moved to match the viewport. In
addition, the following should be noted:

  - The viewport is only pulled back into range, not moved to the cursor, so a textbox that is moved or resized
    keeps showing the same text wherever that still fits.

Example:

	textbox.updateLayout("layer1", textboxEntry)
*/
func (shared *textboxType) updateLayout(layerAlias string, textboxEntry *types.TextboxEntryType) {
	hScrollbarXLocation, hScrollbarYLocation, hScrollbarLength, vScrollbarXLocation, vScrollbarYLocation, vScrollbarLength := shared.getScrollbarGeometry(textboxEntry)
	hScrollBarEntry, isHorizontalFound := scrollbarRegistry.Lookup(layerAlias, textboxEntry.HorizontalScrollbarAlias)
	if isHorizontalFound {
		hScrollBarEntry.XLocation, hScrollBarEntry.YLocation, hScrollBarEntry.Length = hScrollbarXLocation, hScrollbarYLocation, hScrollbarLength
	}
	vScrollBarEntry, isVerticalFound := scrollbarRegistry.Lookup(layerAlias, textboxEntry.VerticalScrollbarAlias)
	if isVerticalFound {
		vScrollBarEntry.XLocation, vScrollBarEntry.YLocation, vScrollBarEntry.Length = vScrollbarXLocation, vScrollbarYLocation, vScrollbarLength
	}
	if tooltipEntry, isFound := tooltipRegistry.Lookup(layerAlias, textboxEntry.TooltipAlias); isFound {
		tooltipEntry.HotspotXLocation, tooltipEntry.HotspotYLocation = textboxEntry.XLocation, textboxEntry.YLocation
		tooltipEntry.HotspotWidth, tooltipEntry.HotspotHeight = textboxEntry.Width, textboxEntry.Height
		tooltipEntry.TooltipXLocation, tooltipEntry.TooltipYLocation = textboxEntry.XLocation, textboxEntry.YLocation+1
		tooltipEntry.TooltipWidth, tooltipEntry.TooltipHeight = textboxEntry.Width, textboxEntry.Height
	}
	shared.setTextboxMaxScrollBarValues(layerAlias, textboxEntry.Alias)
	if isVerticalFound {
		textboxEntry.ViewportYLocation = getClampedIndex(textboxEntry.ViewportYLocation, 0, vScrollBarEntry.MaxScrollValue)
	}
	if textboxEntry.IsWordWrapEnabled {
		textboxEntry.ViewportXLocation = 0
	} else if isHorizontalFound {
		textboxEntry.ViewportXLocation = getClampedIndex(textboxEntry.ViewportXLocation, 0, hScrollBarEntry.MaxScrollValue)
	}
	shared.updateScrollbarBasedOnTextboxViewport(layerAlias, textboxEntry.Alias)
}

/*
setSize is a method which allows you to resize a textbox's text area, not counting its border, to a given width and
height in cells, and then brings its scroll bars, tooltip and viewport in line with the new size. A width or height
below one, or a textbox that does not exist, leaves everything unchanged.

Example:

	textbox.setSize("layer1", "textbox1", 40, 10)
*/
func (shared *textboxType) setSize(layerAlias string, textboxAlias string, width int, height int) {
	textboxEntry, isFound := textboxRegistry.Lookup(layerAlias, textboxAlias)
	if !isFound || width < 1 || height < 1 {
		return
	}
	textboxEntry.Width = width
	textboxEntry.Height = height
	shared.updateLayout(layerAlias, textboxEntry)
}

/*
Add is a method which allows you to add a text box to a text layer. Once called, an instance of your control is
returned which will allow you to read or manipulate the properties for it. The Style of the text box will be determined
by the style entry passed in. If you wish to remove a text box from a text layer, simply call 'DeleteTextBox'. In addition, the following should be noted:

- Text boxes are not drawn physically to the text layer provided. Instead they are rendered to the terminal at the same
  time when the text layer is rendered. This allows you to create text boxes without actually overwriting the text layer
  data under it.

- If the text box to be drawn falls outside the range of the provided layer, then only the visible portion of the text
  box will be drawn.

Example:
    instance := textbox.Add("layer1", "textbox1", style, 10, 10, 20, 5, true)
*/
func (shared *textboxType) Add(layerAlias string, textboxAlias string, styleEntry types.TuiStyleEntryType, xLocation int, yLocation int, width int, height int, isBorderDrawn bool) TextboxInstanceType {
	newTextboxEntry := types.NewTexboxEntry()
	newTextboxEntry.Alias = textboxAlias
	newTextboxEntry.StyleEntry = styleEntry
	newTextboxEntry.XLocation = xLocation
	newTextboxEntry.YLocation = yLocation
	newTextboxEntry.Width = width
	newTextboxEntry.Height = height
	newTextboxEntry.IsBorderDrawn = isBorderDrawn
	newTextboxEntry.TooltipAlias = stringformat.GetLastSortedUUID()

	tooltipInstance := Tooltip.add(layerAlias, newTextboxEntry.TooltipAlias, "", styleEntry,
		newTextboxEntry.XLocation, newTextboxEntry.YLocation,
		newTextboxEntry.Width, newTextboxEntry.Height,
		newTextboxEntry.XLocation, newTextboxEntry.YLocation+1,
		newTextboxEntry.Width, newTextboxEntry.Height,
		false, true, constants.DefaultTooltipHoverTime)
	tooltipInstance.setEnabled(false)
	tooltipInstance.setParentControlAlias(textboxAlias)
	// Use the generic memory manager to add the textbox entry
	textboxRegistry.Add(layerAlias, textboxAlias, &newTextboxEntry)
	textboxEntry := textboxRegistry.Get(layerAlias, textboxAlias)
	textboxEntry.TextData = append(textboxEntry.TextData, stringformat.GetRunesFromString(" "))
	textboxEntry.HorizontalScrollbarAlias = stringformat.GetLastSortedUUID()
	textboxEntry.VerticalScrollbarAlias = stringformat.GetLastSortedUUID()
	hScrollbarXLocation, hScrollbarYLocation, hScrollbarWidth, vScrollbarXLocation, vScrollbarYLocation, vScrollbarHeight := shared.getScrollbarGeometry(textboxEntry)
	scrollbar.Add(layerAlias, textboxEntry.HorizontalScrollbarAlias, styleEntry, hScrollbarXLocation, hScrollbarYLocation, hScrollbarWidth, 0, 0, 1, true)
	scrollbar.Add(layerAlias, textboxEntry.VerticalScrollbarAlias, styleEntry, vScrollbarXLocation, vScrollbarYLocation, vScrollbarHeight, 0, 0, 1, false)

	// Set parent control information for scrollbars
	hScrollbarEntry := scrollbarRegistry.Get(layerAlias, textboxEntry.HorizontalScrollbarAlias)
	if hScrollbarEntry != nil {
		hScrollbarEntry.ParentControlAlias = textboxAlias
		hScrollbarEntry.ParentControlType = constants.CellTypeTextbox
	}

	vScrollbarEntry := scrollbarRegistry.Get(layerAlias, textboxEntry.VerticalScrollbarAlias)
	if vScrollbarEntry != nil {
		vScrollbarEntry.ParentControlAlias = textboxAlias
		vScrollbarEntry.ParentControlType = constants.CellTypeTextbox
	}

	shared.setTextboxMaxScrollBarValues(layerAlias, textboxAlias)
	var textboxInstance TextboxInstanceType
	textboxInstance.layerAlias = layerAlias
	textboxInstance.controlAlias = textboxAlias
	textboxInstance.controlType = constants.TYPE_TEXTBOX
	return textboxInstance
}

/*
Delete is a method which allows you to remove a text box from a text layer. In addition, the following should be noted:

- If you attempt to delete a text box which does not exist, then the request will simply be ignored.

Example:
    textbox.Delete("layer1", "textbox1")
*/
func (shared *textboxType) Delete(layerAlias string, textboxAlias string) {
	textboxRegistry.Remove(layerAlias, textboxAlias)
	clearStaleControlReferences(layerAlias, textboxAlias, constants.CellTypeTextbox)
}

/*
DeleteAll is a method which allows you to delete all textboxes on a given layer. In addition, the following should be
noted:

- All textboxes on the specified layer will be removed.

- All memory associated with the textboxes will be freed.

- The textboxes will be removed from the tab index if they were added.

Example:
    textbox.DeleteAll("layer1")
*/
func (shared *textboxType) DeleteAll(layerAlias string) {
	removeAllControlsAndClearCells(textboxRegistry, layerAlias, constants.CellTypeTextbox, func(entry *types.TextboxEntryType) string { return entry.Alias })
}

/*
drawOnLayer is a method which allows you to draw all textboxes on a layer. In addition, the following should be noted:

- Iterates through all textboxes on the specified layer.

- Draws each textbox with its current content and style.

- Handles cursor and highlight rendering.

Example:
    textbox.drawOnLayer(layerEntry)
*/
func (shared *textboxType) drawOnLayer(layerEntry types.LayerEntryType) {
	layerAlias := layerEntry.LayerAlias
	for _, currentTextBoxEntry := range textboxRegistry.GetAllEntries(layerAlias) {
		shared.draw(&layerEntry, currentTextBoxEntry.Alias)
	}
}

/*
wrappedRowEntryType is a class which describes one visible row of a textbox after word wrap has been applied. It
records which logical TextData line the row came from and the rune offset within that logical line at which the
row's first shown rune sits, so a display coordinate can always be mapped back to a logical one and the other way
round.
*/
type wrappedRowEntryType struct {
	logicalLineIndex int
	startRuneIndex   int
	runes            []rune
}

/*
getWrappedRows is a method which allows you to expand a textbox's logical lines into the visible rows that will
actually be drawn, together with the mapping back to logical coordinates. When word wrap is disabled it returns
one row per logical line unchanged. When word wrap is enabled each logical line is split into rune-boundary
segments no wider than the column budget, a wide rune is never split across two rows, a break is preferred just
after a space that falls within the last quarter of the budget, and the spaces consumed at a break are dropped
from the start of the following row. In addition, the following should be noted:

  - Each returned row's runes slice aliases the logical line; callers must treat it as read only.

  - An empty text set yields a single empty row so callers never index an empty result.

Example:

	rows := textbox.getWrappedRows(textboxEntry.TextData, textboxEntry.Width, textboxEntry.IsWordWrapEnabled)
*/
func (shared *textboxType) getWrappedRows(text [][]rune, width int, isWordWrapEnabled bool) []wrappedRowEntryType {
	wrappedRows := make([]wrappedRowEntryType, 0, len(text))
	if len(text) == 0 {
		return []wrappedRowEntryType{{logicalLineIndex: 0, startRuneIndex: 0, runes: []rune{}}}
	}
	for logicalLineIndex, line := range text {
		if !isWordWrapEnabled || width <= 0 || stringformat.GetWidthOfRunesWhenPrinted(line) <= width {
			wrappedRows = append(wrappedRows, wrappedRowEntryType{logicalLineIndex: logicalLineIndex, startRuneIndex: 0, runes: line})
			continue
		}
		currentPos := 0
		for currentPos < len(line) {
			// Widest rune-boundary prefix of the remaining text that fits the column budget.
			prefix, _ := stringformat.GetRunesThatFitInColumnCountFromStart(line[currentPos:], width)
			endPos := currentPos + len(prefix)
			if endPos <= currentPos {
				// A single wide rune wider than the whole budget still has to advance by one rune.
				endPos = currentPos + 1
			}
			if endPos < len(line) && !unicode.IsSpace(line[endPos-1]) && !unicode.IsSpace(line[endPos]) {
				// Search backwards for a space to break after, but do not give back more than a
				// quarter of the budget doing so.
				columnFloor := width - width/4
				for searchIndex := endPos - 1; searchIndex > currentPos; searchIndex-- {
					if unicode.IsSpace(line[searchIndex]) {
						if stringformat.GetWidthOfRunesWhenPrinted(line[currentPos:searchIndex+1]) >= columnFloor {
							endPos = searchIndex + 1
						}
						break
					}
				}
			}
			wrappedRows = append(wrappedRows, wrappedRowEntryType{
				logicalLineIndex: logicalLineIndex,
				startRuneIndex:   currentPos,
				runes:            line[currentPos:endPos],
			})
			// Move to the next segment, skipping spaces at the beginning.
			currentPos = endPos
			for currentPos < len(line) && unicode.IsSpace(line[currentPos]) {
				currentPos++
			}
		}
	}
	return wrappedRows
}

/*
wrapTextToWidth is a method which allows you to wrap text so every produced line fits within a column budget. The
budget is measured in printed columns, so a line of wide runes wraps as soon as it would occupy more than width
cells rather than more than width runes, and a wide rune is never split across two wrapped lines. Leading spaces
on a continuation segment are dropped. This is a thin view over getWrappedRows kept for callers that only need the
rune slices.

Example:

	wrappedText := textbox.wrapTextToWidth(text, 20)
*/
func (shared *textboxType) wrapTextToWidth(text [][]rune, width int) [][]rune {
	if width <= 0 {
		return text
	}
	wrappedRows := shared.getWrappedRows(text, width, true)
	result := make([][]rune, len(wrappedRows))
	for currentIndex, wrappedRow := range wrappedRows {
		result[currentIndex] = wrappedRow.runes
	}
	return result
}

/*
getCursorDisplayCoordinates is a method which allows you to convert a logical cursor position, a TextData line
index and a rune index within it, into the display row and printed column where that position is drawn once word
wrap has been applied. A rune index sitting on a space that word wrap consumed at a break resolves to the end of
the row that precedes the gap.

Example:

	displayRow, displayColumn := textbox.getCursorDisplayCoordinates(wrappedRows, cursorYLocation, cursorXLocation)
*/
func (shared *textboxType) getCursorDisplayCoordinates(wrappedRows []wrappedRowEntryType, logicalLineIndex int, runeIndex int) (int, int) {
	displayRow := 0
	for currentRow := range wrappedRows {
		if wrappedRows[currentRow].logicalLineIndex != logicalLineIndex {
			continue
		}
		if runeIndex >= wrappedRows[currentRow].startRuneIndex {
			displayRow = currentRow
		}
	}
	offsetWithinRow := runeIndex - wrappedRows[displayRow].startRuneIndex
	if offsetWithinRow < 0 {
		offsetWithinRow = 0
	}
	if offsetWithinRow > len(wrappedRows[displayRow].runes) {
		offsetWithinRow = len(wrappedRows[displayRow].runes)
	}
	return displayRow, stringformat.GetWidthOfRunesWhenPrinted(wrappedRows[displayRow].runes[:offsetWithinRow])
}

/*
getLogicalCoordinatesFromDisplay is a method which allows you to convert a display row and printed column, such as
the cell a mouse click landed on, back into a logical TextData line index and rune index. A column past the end of
the row's text resolves to the last rune of that row, and a display row past the end of the wrapped text resolves
to the end of the final logical line.

Example:

	logicalLine, logicalRune := textbox.getLogicalCoordinatesFromDisplay(wrappedRows, displayRow, displayColumn)
*/
func (shared *textboxType) getLogicalCoordinatesFromDisplay(wrappedRows []wrappedRowEntryType, displayRow int, displayColumn int) (int, int) {
	if displayRow < 0 {
		displayRow = 0
	}
	if displayRow >= len(wrappedRows) {
		lastRow := wrappedRows[len(wrappedRows)-1]
		return lastRow.logicalLineIndex, lastRow.startRuneIndex + len(lastRow.runes)
	}
	targetRow := wrappedRows[displayRow]
	runeOffset := stringformat.GetRuneIndexBasedOnColumnIndex(targetRow.runes, displayColumn)
	if runeOffset >= len(targetRow.runes) && len(targetRow.runes) > 0 {
		runeOffset = len(targetRow.runes) - 1
	}
	return targetRow.logicalLineIndex, targetRow.startRuneIndex + runeOffset
}

/*
moveCursorByDisplayRows is a method which allows you to move the textbox cursor up or down by a number of VISIBLE
rows, so it steps through the continuation rows of a word-wrapped line rather than jumping a whole logical line
at a time. The cursor keeps its printed column where the destination row is long enough and otherwise lands on
that row's last rune. When word wrap is off a visible row is exactly a logical line, so a delta of minus one or
plus one behaves identically to the previous CursorYLocation decrement or increment.

Example:

	textbox.moveCursorByDisplayRows(textboxEntry, -1)
*/
func (shared *textboxType) moveCursorByDisplayRows(textboxEntry *types.TextboxEntryType, rowDelta int) {
	wrappedRows := shared.getWrappedRows(textboxEntry.TextData, textboxEntry.Width, textboxEntry.IsWordWrapEnabled)
	currentDisplayRow, currentDisplayColumn := shared.getCursorDisplayCoordinates(wrappedRows, textboxEntry.CursorYLocation, textboxEntry.CursorXLocation)
	targetDisplayRow := currentDisplayRow + rowDelta
	if targetDisplayRow < 0 {
		targetDisplayRow = 0
	}
	if targetDisplayRow > len(wrappedRows)-1 {
		targetDisplayRow = len(wrappedRows) - 1
	}
	textboxEntry.CursorYLocation, textboxEntry.CursorXLocation = shared.getLogicalCoordinatesFromDisplay(wrappedRows, targetDisplayRow, currentDisplayColumn)
}

/*
draw is a method which allows you to draw a textbox on a given text layer. In addition, the following should be noted:

- Draws the textbox with its current content and style.

- Handles border drawing if enabled.

- Manages cursor and highlight rendering.

- Adjusts the viewport to show the correct portion of text.

Example:
    textbox.draw(&layerEntry, "textbox1")
*/
func (shared *textboxType) draw(layerEntry *types.LayerEntryType, textboxAlias string) {
	textboxEntry := textboxRegistry.Get(layerEntry.LayerAlias, textboxAlias)
	attributeEntry := types.NewAttributeEntry()
	attributeEntry.ForegroundColor = textboxEntry.StyleEntry.Textbox.ForegroundColor
	attributeEntry.BackgroundColor = textboxEntry.StyleEntry.Textbox.BackgroundColor
	attributeEntry.CellControlAlias = textboxAlias
	if textboxEntry.IsBorderDrawn {
		drawBorder(layerEntry, textboxEntry.StyleEntry, attributeEntry, textboxEntry.XLocation-1, textboxEntry.YLocation-1, textboxEntry.Width+2, textboxEntry.Height+2, false)
	}
	attributeEntry.CellType = constants.CellTypeTextbox
	fillCharacter := getControlFillCharacter(textboxEntry.StyleEntry.Textbox.FillCharacter)
	fillAttributeEntry := attributeEntry
	fillAttributeEntry.ForegroundColor = getControlFillForegroundColor(textboxEntry.StyleEntry.Textbox.ForegroundColor, textboxEntry.StyleEntry.Textbox.FillForegroundColor, textboxEntry.StyleEntry.Textbox.IsFillForegroundColorSet)
	fillArea(layerEntry, fillAttributeEntry, string(fillCharacter), textboxEntry.XLocation, textboxEntry.YLocation, textboxEntry.Width, textboxEntry.Height, textboxEntry.ViewportYLocation)
	attributeEntry.CellControlAlias = textboxAlias

	// The textbox draws in DISPLAY coordinates: ViewportYLocation is an index into the wrapped rows and
	// ViewportXLocation is a printed-column offset. Both cursor coordinates stay LOGICAL (TextData line, rune
	// index); getWrappedRows carries the mapping between the two spaces.
	wrappedRows := shared.getWrappedRows(textboxEntry.TextData, textboxEntry.Width, textboxEntry.IsWordWrapEnabled)
	horizontalColumnOffset := textboxEntry.ViewportXLocation
	if textboxEntry.IsWordWrapEnabled || horizontalColumnOffset < 0 {
		horizontalColumnOffset = 0
	}

	for currentRow := 0; currentRow < textboxEntry.Height; currentRow++ {
		displayRowIndex := textboxEntry.ViewportYLocation + currentRow
		if displayRowIndex < 0 || displayRowIndex >= len(wrappedRows) {
			shared.printControlText(layerEntry, textboxAlias, textboxEntry.StyleEntry, attributeEntry, textboxEntry.XLocation, textboxEntry.YLocation+currentRow, nil, -1, 0, textboxEntry.CursorXLocation, textboxEntry.CursorYLocation)
			continue
		}
		currentWrappedRow := wrappedRows[displayRowIndex]
		windowStartRuneIndex := stringformat.GetRuneIndexBasedOnColumnIndex(currentWrappedRow.runes, horizontalColumnOffset)
		// A column offset that lands on the trailing half of a wide rune advances to the next whole rune rather
		// than clipping it, so the window always begins on a rune boundary.
		if stringformat.GetColumnIndexBasedOnRuneIndex(currentWrappedRow.runes, windowStartRuneIndex) < horizontalColumnOffset {
			windowStartRuneIndex++
		}
		if windowStartRuneIndex > len(currentWrappedRow.runes) {
			windowStartRuneIndex = len(currentWrappedRow.runes)
		}
		visibleRunes, _ := stringformat.GetRunesThatFitInColumnCountFromStart(currentWrappedRow.runes[windowStartRuneIndex:], textboxEntry.Width)
		logicalStartRuneIndex := currentWrappedRow.startRuneIndex + windowStartRuneIndex
		shared.printControlText(layerEntry, textboxAlias, textboxEntry.StyleEntry, attributeEntry, textboxEntry.XLocation, textboxEntry.YLocation+currentRow, visibleRunes, currentWrappedRow.logicalLineIndex, logicalStartRuneIndex, textboxEntry.CursorXLocation, textboxEntry.CursorYLocation)
	}
	scrollbar.drawOnLayerByAlias(layerEntry, textboxEntry.HorizontalScrollbarAlias)
	scrollbar.drawOnLayerByAlias(layerEntry, textboxEntry.VerticalScrollbarAlias)
}

/*
drawBorder is a method which allows you to draw a border around a textbox. In addition, the following should be noted:

- Draws a border using the specified style and attributes.

- Handles both single and double line borders.

- Adjusts the border position based on the textbox dimensions.

Example:
    textbox.drawBorder(layerEntry, style, attribute, 10, 10, 20, 5, false)
*/
func (shared *textboxType) drawBorder(layerEntry *types.LayerEntryType, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, width int, height int, isDoubleLine bool) {
	// Implementation of drawBorder method
}

/*
drawContent is a method which allows you to draw the content of a textbox. In addition, the following should be noted:

- Draws the text content with proper formatting and alignment.

- Handles wide characters and line wrapping.

- Manages cursor and highlight rendering.

Example:
    textbox.drawContent(layerEntry, "textbox1", style, attribute, 10, 10, 20, 5)
*/
func (shared *textboxType) drawContent(layerEntry *types.LayerEntryType, textboxAlias string, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, width int, height int) {
	// Implementation of drawTextboxContent method
}

/*
drawCursor is a method which allows you to draw the cursor in a textbox. In addition, the following should be noted:

- Draws the cursor at the current position.

- Uses the specified cursor style and attributes.

- Handles cursor visibility and blinking.

Example:
    textbox.drawCursor(layerEntry, "textbox1", style, attribute, 10, 10)
*/
func (shared *textboxType) drawCursor(layerEntry *types.LayerEntryType, textboxAlias string, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int) {
	// Implementation of drawTextboxCursor method
}

/*
drawHighlight is a method which allows you to draw highlighted text in a textbox. In addition, the following should be
noted:

- Draws the highlighted text with inverted colors.

- Handles both single-line and multi-line highlights.

- Manages highlight start and end positions.

Example:
    textbox.drawHighlight(layerEntry, "textbox1", style, attribute, 10, 10, 5, 1)
*/
func (shared *textboxType) drawHighlight(layerEntry *types.LayerEntryType, textboxAlias string, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, width int, height int) {
	// Implementation of drawTextboxHighlight method
}

/*
drawScrollbars is a method which allows you to draw the scrollbars for a textbox. In addition, the following should be
noted:

- Draws both horizontal and vertical scrollbars if enabled.

- Updates scrollbar positions based on viewport position.

- Handles scrollbar visibility and interaction.

Example:
    textbox.drawScrollbars(layerEntry, "textbox1", style, attribute, 10, 10, 20, 5)
*/
func (shared *textboxType) drawScrollbars(layerEntry *types.LayerEntryType, textboxAlias string, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, width int, height int) {
	// Implementation of drawTextboxScrollbars method
}

/*
drawScrollbar is a method which allows you to draw a single scrollbar for a textbox. In addition, the following should
be noted:

- Draws either a horizontal or vertical scrollbar.

- Updates the scrollbar handle position based on the current scroll value.

- Handles scrollbar interaction and updates.

Example:
    textbox.drawScrollbar(layerEntry, "textbox1", style, attribute, 10, 10, 20, true)
*/
func (shared *textboxType) drawScrollbar(layerEntry *types.LayerEntryType, textboxAlias string, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, length int, isHorizontal bool) {
	// Implementation of drawTextboxScrollbar method
}

/*
drawScrollbarHandle is a method which allows you to draw the handle of a scrollbar. In addition, the following should be
noted:

- Draws the scrollbar handle at the current position.

- Updates the handle position based on the scroll value.

- Handles handle interaction and updates.

Example:
    textbox.drawScrollbarHandle(layerEntry, "textbox1", style, attribute, 10, 10, 20, true)
*/
func (shared *textboxType) drawScrollbarHandle(layerEntry *types.LayerEntryType, textboxAlias string, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, length int, isHorizontal bool) {
	// Implementation of drawTextboxScrollbarHandle method
}

/*
drawScrollbarTrack is a method which allows you to draw the track of a scrollbar. In addition, the following should be
noted:

- Draws the scrollbar track with the specified style.

- Handles both horizontal and vertical tracks.

- Updates the track appearance based on scrollbar state.

Example:
    textbox.drawScrollbarTrack(layerEntry, "textbox1", style, attribute, 10, 10, 20, true)
*/
func (shared *textboxType) drawScrollbarTrack(layerEntry *types.LayerEntryType, textboxAlias string, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, length int, isHorizontal bool) {
	// Implementation of drawTextboxScrollbarTrack method
}

/*
drawScrollbarArrows is a method which allows you to draw the arrows of a scrollbar. In addition, the following should be
noted:

- Draws both up/down or left/right arrows for the scrollbar.

- Handles arrow interaction and updates.

- Updates arrow appearance based on scrollbar state.

Example:
    textbox.drawScrollbarArrows(layerEntry, "textbox1", style, attribute, 10, 10, 20, true)
*/
func (shared *textboxType) drawScrollbarArrows(layerEntry *types.LayerEntryType, textboxAlias string, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, length int, isHorizontal bool) {
	// Implementation of drawTextboxScrollbarArrows method
}

/*
printControlText is a method which allows you to print one visible textbox row and stamp every cell it writes
with the LOGICAL coordinate it represents, so a later mouse click on that cell resolves straight back to a
TextData line and rune index. In addition, the following should be noted:

  - currentControlId starts at logicalStartRuneIndex and advances one per rune, so it is the rune index within
    logicalLineIndex regardless of horizontal scroll or word wrap.

  - The wide-rune placeholder written by putRune inherits the lead cell's attributes, so a click on either half
    of a wide rune resolves to the same logical coordinate.

  - The cursor and highlight are painted by comparing these logical cell coordinates against the textbox's
    logical cursor and highlight bounds.

  - The line's trailing sentinel blank is drawn as the style's fill character in the style's fill foreground
    colour, except where the cursor or a highlight is drawn on it, so the fill runs on directly from the last
    character of the line. The fill foreground colour is FillForegroundColor when IsFillForegroundColorSet is true
    and the normal foreground colour otherwise; typed text never uses it.

Example:

	textbox.printControlText(layerEntry, "textbox1", style, attribute, 10, 10, runes, 0, 0, 0, 0)
*/
func (shared *textboxType) printControlText(layerEntry *types.LayerEntryType, textboxAlias string, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, arrayOfRunes []rune, logicalLineIndex int, logicalStartRuneIndex int, cursorXLocation int, cursorYLocation int) {
	currentControlId := logicalStartRuneIndex
	currentXOffset := 0
	textboxEntry := textboxRegistry.Get(layerEntry.LayerAlias, textboxAlias)
	sentinelRuneIndex := -1
	if logicalLineIndex >= 0 && logicalLineIndex < len(textboxEntry.TextData) {
		sentinelRuneIndex = len(textboxEntry.TextData[logicalLineIndex]) - 1
	}
	fillCharacter := getControlFillCharacter(styleEntry.Textbox.FillCharacter)
	fillForegroundColor := getControlFillForegroundColor(styleEntry.Textbox.ForegroundColor, styleEntry.Textbox.FillForegroundColor, styleEntry.Textbox.IsFillForegroundColorSet)
	for _, currentCharacter := range arrayOfRunes {
		attributeEntry.CellControlId = currentControlId
		attributeEntry.CellControlLocation = logicalLineIndex
		isPlainCell := true
		// If the textbox being drawn is focused, render the cursor as well.
		if isControlCurrentlyFocused(layerEntry.LayerAlias, textboxAlias, constants.CellTypeTextbox) {
			if textboxEntry.IsHighlightActive {
				// Check if current position is within highlight range
				isHighlighted := false

				// Determine the correct start and end positions for highlighting
				var highlightStartX, highlightEndX, highlightStartY, highlightEndY int

				// If cursor is to the left of the start position
				if textboxEntry.CursorYLocation < textboxEntry.HighlightStartY ||
					(textboxEntry.CursorYLocation == textboxEntry.HighlightStartY &&
						textboxEntry.CursorXLocation < textboxEntry.HighlightStartX) {
					// Cursor is before the highlight start, so swap the positions
					highlightStartX = textboxEntry.CursorXLocation
					highlightStartY = textboxEntry.CursorYLocation
					highlightEndX = textboxEntry.HighlightStartX
					highlightEndY = textboxEntry.HighlightStartY
				} else {
					// Cursor is after or at the highlight start
					highlightStartX = textboxEntry.HighlightStartX
					highlightStartY = textboxEntry.HighlightStartY
					highlightEndX = textboxEntry.CursorXLocation
					highlightEndY = textboxEntry.CursorYLocation
				}

				// Check if the current position is within the highlight range
				if logicalLineIndex >= highlightStartY && logicalLineIndex <= highlightEndY {
					if logicalLineIndex == highlightStartY && logicalLineIndex == highlightEndY {
						// Same line highlight
						isHighlighted = currentControlId >= highlightStartX && currentControlId <= highlightEndX
					} else if logicalLineIndex == highlightStartY {
						// First line of multi-line highlight
						isHighlighted = currentControlId >= highlightStartX
					} else if logicalLineIndex == highlightEndY {
						// Last line of multi-line highlight
						isHighlighted = currentControlId <= highlightEndX
					} else {
						// Middle line of multi-line highlight
						isHighlighted = true
					}
				}

				if isHighlighted {
					attributeEntry.ForegroundColor = styleEntry.Textbox.HighlightForegroundColor
					attributeEntry.BackgroundColor = styleEntry.Textbox.HighlightBackgroundColor
					isPlainCell = false
				} else if cursorXLocation == currentControlId && cursorYLocation == logicalLineIndex {
					attributeEntry.ForegroundColor = styleEntry.Textbox.CursorForegroundColor
					attributeEntry.BackgroundColor = styleEntry.Textbox.CursorBackgroundColor
					isPlainCell = false
				} else {
					attributeEntry.ForegroundColor = styleEntry.Textbox.ForegroundColor
					attributeEntry.BackgroundColor = styleEntry.Textbox.BackgroundColor
				}
			} else if cursorXLocation == currentControlId && cursorYLocation == logicalLineIndex {
				attributeEntry.ForegroundColor = styleEntry.Textbox.CursorForegroundColor
				attributeEntry.BackgroundColor = styleEntry.Textbox.CursorBackgroundColor
				isPlainCell = false
			} else {
				attributeEntry.ForegroundColor = styleEntry.Textbox.ForegroundColor
				attributeEntry.BackgroundColor = styleEntry.Textbox.BackgroundColor
			}
		}
		// putRune writes the wide-rune placeholder itself, with the same attributes (and therefore the same
		// CellControlId) as the lead cell, so a click on either half of a wide rune resolves to this id.
		characterToDraw := currentCharacter
		cellAttributeEntry := attributeEntry
		if isPlainCell && currentControlId == sentinelRuneIndex && currentCharacter == ' ' {
			characterToDraw = fillCharacter
			cellAttributeEntry.ForegroundColor = fillForegroundColor
		}
		putRune(layerEntry.CharacterMemory, xLocation+currentXOffset, yLocation, characterToDraw, cellAttributeEntry, layerEntry.Width, layerEntry.Height)
		if stringformat.IsRuneCharacterWide(currentCharacter) {
			currentXOffset += 2
		} else {
			currentXOffset++
		}
		currentControlId++
	}
}

/*
updateCursor is a method which allows you to update the cursor position in a textbox. In addition, the following should
be noted:

- Ensures the cursor stays within valid bounds.

- Handles cases where the cursor moves outside the text.

- Updates the cursor position in the textbox entry.

Example:
    textbox.updateCursor(entry, 0, 0)
*/
func (shared *textboxType) updateCursor(textboxEntry *types.TextboxEntryType, xLocation int, yLocation int) {
	// Ensure TextData is initialized
	if len(textboxEntry.TextData) == 0 {
		textboxEntry.TextData = [][]rune{[]rune{' '}}
	}

	textboxEntry.CursorXLocation = xLocation
	textboxEntry.CursorYLocation = yLocation
	// If yLocation is less than text data bounds.
	if textboxEntry.CursorYLocation < 0 {
		textboxEntry.CursorYLocation = 0
	}
	// If yLocation is greater than column data bounds.
	if textboxEntry.CursorYLocation > len(textboxEntry.TextData)-1 {
		textboxEntry.CursorYLocation = len(textboxEntry.TextData) - 1
	}

	// Ensure the current line has at least one character
	if len(textboxEntry.TextData[textboxEntry.CursorYLocation]) == 0 {
		textboxEntry.TextData[textboxEntry.CursorYLocation] = []rune{' '}
	}

	// If our cursor xLocation was jumped (due to NullCellControlId) or placed in an invalid xLocation spot greater than the length of our text line.
	// Move it to the end of the line.
	if textboxEntry.CursorXLocation == constants.NullCellControlId || textboxEntry.CursorXLocation > len(textboxEntry.TextData[textboxEntry.CursorYLocation])-1 {
		textboxEntry.CursorXLocation = len(textboxEntry.TextData[textboxEntry.CursorYLocation]) - 1
	} else if textboxEntry.CursorXLocation < 0 {
		// If the cursor xLocation was scrolled to be out of lower bounds, just set the location to 0.
		textboxEntry.CursorXLocation = 0
	}
}

/*
updateViewport is a method which allows you to update the visible portion of a textbox. In addition, the following should
be noted:

- Adjusts the viewport to keep the cursor visible.

- Handles cases where the cursor moves outside the viewport.

- Updates the viewport position in the textbox entry.

Example:
    textbox.updateViewport(entry)
*/
func (shared *textboxType) updateViewport(textboxEntry *types.TextboxEntryType) {
	// Ensure TextData is initialized
	if len(textboxEntry.TextData) == 0 {
		textboxEntry.TextData = [][]rune{[]rune{' '}}
		textboxEntry.CursorYLocation = 0
		textboxEntry.CursorXLocation = 0
	}

	// Keep the logical cursor in bounds before it is mapped into display space.
	if textboxEntry.CursorYLocation < 0 {
		textboxEntry.CursorYLocation = 0
	}
	if textboxEntry.CursorYLocation > len(textboxEntry.TextData)-1 {
		textboxEntry.CursorYLocation = len(textboxEntry.TextData) - 1
	}
	if len(textboxEntry.TextData[textboxEntry.CursorYLocation]) == 0 {
		textboxEntry.TextData[textboxEntry.CursorYLocation] = []rune{' '}
	}
	if textboxEntry.CursorXLocation < 0 {
		textboxEntry.CursorXLocation = 0
	}
	if textboxEntry.CursorXLocation > len(textboxEntry.TextData[textboxEntry.CursorYLocation])-1 {
		textboxEntry.CursorXLocation = len(textboxEntry.TextData[textboxEntry.CursorYLocation]) - 1
	}

	// ViewportYLocation is a wrapped-row index and ViewportXLocation a printed-column offset. Map the logical
	// cursor into the same display space, then scroll each axis the minimum amount that keeps the cursor's own
	// cell fully inside the window.
	wrappedRows := shared.getWrappedRows(textboxEntry.TextData, textboxEntry.Width, textboxEntry.IsWordWrapEnabled)
	cursorDisplayRow, cursorDisplayColumn := shared.getCursorDisplayCoordinates(wrappedRows, textboxEntry.CursorYLocation, textboxEntry.CursorXLocation)

	cursorRuneWidth := 1
	if textboxEntry.CursorXLocation < len(textboxEntry.TextData[textboxEntry.CursorYLocation]) {
		cursorRuneWidth = stringformat.GetWidthOfRuneWhenPrinted(textboxEntry.TextData[textboxEntry.CursorYLocation][textboxEntry.CursorXLocation])
	}

	if cursorDisplayRow < textboxEntry.ViewportYLocation {
		textboxEntry.ViewportYLocation = cursorDisplayRow
	}
	if cursorDisplayRow >= textboxEntry.ViewportYLocation+textboxEntry.Height {
		textboxEntry.ViewportYLocation = cursorDisplayRow - textboxEntry.Height + 1
	}
	maximumViewportRow := len(wrappedRows) - textboxEntry.Height
	if maximumViewportRow < 0 {
		maximumViewportRow = 0
	}
	if textboxEntry.ViewportYLocation > maximumViewportRow {
		textboxEntry.ViewportYLocation = maximumViewportRow
	}
	if textboxEntry.ViewportYLocation < 0 {
		textboxEntry.ViewportYLocation = 0
	}

	if textboxEntry.IsWordWrapEnabled {
		// Word wrap has no horizontal scroll; every row already fits the width.
		textboxEntry.ViewportXLocation = 0
		return
	}

	if cursorDisplayColumn < textboxEntry.ViewportXLocation {
		textboxEntry.ViewportXLocation = cursorDisplayColumn
	}
	if cursorDisplayColumn+cursorRuneWidth > textboxEntry.ViewportXLocation+textboxEntry.Width {
		textboxEntry.ViewportXLocation = cursorDisplayColumn + cursorRuneWidth - textboxEntry.Width
	}
	// The viewport may sit anywhere up to the last content column (so shrinking a line by editing does not snap
	// the view back), but never past it.
	maximumViewportColumn := stringformat.GetWidthOfRunesWhenPrinted(wrappedRows[cursorDisplayRow].runes) - 1
	if maximumViewportColumn < 0 {
		maximumViewportColumn = 0
	}
	if textboxEntry.ViewportXLocation > maximumViewportColumn {
		textboxEntry.ViewportXLocation = maximumViewportColumn
	}
	if textboxEntry.ViewportXLocation < 0 {
		textboxEntry.ViewportXLocation = 0
	}
}

/*
UpdateKeyboardEventTextboxWithString is a method which allows you to process a string of characters as keyboard input.
In addition, the following should be noted:

- Processes each character in the string as a separate keystroke.

- Maintains all textbox functionality like highlighting and cursor movement.

Example:
    textbox.UpdateKeyboardEventTextboxWithString("Hello World")
*/
func (shared *textboxType) UpdateKeyboardEventTextboxWithString(keystroke string) {
	for _, currentCharacter := range keystroke {
		shared.UpdateKeyboardEvent([]rune{currentCharacter})
	}
}

/*
UpdateKeyboardEventTextboxWithCommands is a method which allows you to process a list of command strings. In addition,
the following should be noted:

- Processes each command string as a separate keystroke.

- Useful for programmatically inserting text or executing commands.

Example:
    textbox.UpdateKeyboardEventTextboxWithCommands("ctrl+a", "backspace")
*/
func (shared *textboxType) UpdateKeyboardEventTextboxWithCommands(keystroke ...string) {
	for _, currentCommand := range keystroke {
		shared.UpdateKeyboardEvent([]rune(currentCommand))
	}
}

/*
UpdateKeyboardEventManually is a method which allows you to process a keystroke for a specific textbox, handling
cursor movement, text editing, highlighting and clipboard operations. It returns whether the screen needs updating and
whether the keystroke was consumed. In addition, the following should be noted:

  - The cursor is clamped to the text before the keystroke is applied, so a cursor set out of range through the
    exported entry cannot be used to index outside the text.

Example:

	isUpdateRequired, isConsumed := textbox.UpdateKeyboardEventManually("layer1", "textbox1", []rune("A"))
*/
func (shared *textboxType) UpdateKeyboardEventManually(layerAlias string, textboxAlias string, keystroke []rune) (bool, bool) {
	isScreenUpdateRequired := false
	isKeystrokeConsumed := false
	keystrokeAsString := string(keystroke)
	textboxEntry, isFound := textboxRegistry.Lookup(layerAlias, textboxAlias)
	if !isFound {
		return isScreenUpdateRequired, isKeystrokeConsumed
	}
	// The cursor is clamped first, since every case below indexes TextData with it.
	shared.updateCursor(textboxEntry, textboxEntry.CursorXLocation, textboxEntry.CursorYLocation)

	// Store old cursor position for highlight updates
	oldCursorX := textboxEntry.CursorXLocation
	oldCursorY := textboxEntry.CursorYLocation

	if IsShiftPressed() && len(keystroke) != 1 {
		if !textboxEntry.IsHighlightModeToggled {
			// Start new highlight when toggling on
			textboxEntry.IsHighlightModeToggled = true
			textboxEntry.IsHighlightActive = true
			textboxEntry.HighlightStartX = oldCursorX
			textboxEntry.HighlightStartY = oldCursorY

		}
	} else {
		textboxEntry.IsHighlightModeToggled = false
	}

	// Handle cursor movement and text modification
	switch keystrokeAsString {
	// Clipboard operations
	case "ctrl+c", "ctrl+insert": // Copy
		if textboxEntry.IsHighlightActive {
			// Get highlighted text and copy to clipboard
			clipboardText := shared.getSelectedText(textboxEntry)
			err := clipboard.WriteAll(clipboardText)
			if err != nil {
				// safeSttyPanic restores the terminal itself. RestoreTerminalSettings must not be called here, since it
				// waits for the event goroutine to stop and this runs on that goroutine.
				safeSttyPanic(fmt.Errorf("clipboard write error: %w", err))
			}
		}
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "ctrl+x": // Cut
		if textboxEntry.IsHighlightActive {
			// Get highlighted text, copy to clipboard, then delete
			clipboardText := shared.getSelectedText(textboxEntry)
			err := clipboard.WriteAll(clipboardText)
			if err != nil {
				// Handle clipboard write error (could log it)
				// fmt.Println("Clipboard write error:", err)
			}
			shared.deleteHighlightedText(textboxEntry)
			textboxEntry.IsHighlightActive = false
		}
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "ctrl+v", "shift+insert": // Paste
		if textboxEntry.IsHighlightActive {
			shared.deleteHighlightedText(textboxEntry)
			textboxEntry.IsHighlightActive = false
		}
		clipboardText, err := clipboard.ReadAll()
		if err != nil {
			// Handle clipboard read error (could log it)
			// fmt.Println("Clipboard read error:", err)
		} else {
			for _, char := range clipboardText {
				if char == '\n' {
					shared.moveTextAfterCursorToNextLine(textboxEntry, textboxEntry.CursorYLocation)
				} else {
					shared.insertCharacterUsingAbsoluteCoordinates(textboxEntry, textboxEntry.CursorXLocation, textboxEntry.CursorYLocation, char)
				}
			}
		}
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "ctrl+left", "ctrl+shift+left": // Word-based navigation left
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		// Move cursor to beginning of current/previous word
		if textboxEntry.CursorYLocation < len(textboxEntry.TextData) {
			currentLine := textboxEntry.TextData[textboxEntry.CursorYLocation]
			pos := textboxEntry.CursorXLocation

			// If at the beginning of the line and not the first line, move to end of previous line
			if pos == 0 && textboxEntry.CursorYLocation > 0 {
				textboxEntry.CursorYLocation--
				textboxEntry.CursorXLocation = len(textboxEntry.TextData[textboxEntry.CursorYLocation]) - 1
				isScreenUpdateRequired = true
				isKeystrokeConsumed = true
				break
			}

			// Skip spaces backward
			for pos > 0 && unicode.IsSpace(currentLine[pos-1]) {
				pos--
			}

			// Skip word backward
			for pos > 0 && !unicode.IsSpace(currentLine[pos-1]) {
				pos--
			}

			textboxEntry.CursorXLocation = pos
		}
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "left", "shift+left":
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		textboxEntry.CursorXLocation--
		if textboxEntry.CursorXLocation < 0 {
			if textboxEntry.CursorYLocation > 0 {
				textboxEntry.CursorYLocation--
				textboxEntry.CursorXLocation = len(textboxEntry.TextData[textboxEntry.CursorYLocation]) - 1
			} else {
				textboxEntry.CursorXLocation = 0
			}
		}
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "ctrl+right", "ctrl+shift+right": // Word-based navigation right
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		// Move cursor to end of current/next word
		if textboxEntry.CursorYLocation < len(textboxEntry.TextData) {
			currentLine := textboxEntry.TextData[textboxEntry.CursorYLocation]
			pos := textboxEntry.CursorXLocation
			lineLen := len(currentLine)

			// If at the end of the line and not the last line, move to beginning of next line
			if pos >= lineLen-1 && textboxEntry.CursorYLocation < len(textboxEntry.TextData)-1 {
				textboxEntry.CursorYLocation++
				textboxEntry.CursorXLocation = 0
				isScreenUpdateRequired = true
				isKeystrokeConsumed = true
				break
			}

			// Skip current word
			for pos < lineLen-1 && !unicode.IsSpace(currentLine[pos]) {
				pos++
			}

			// Skip spaces forward
			for pos < lineLen-1 && unicode.IsSpace(currentLine[pos]) {
				pos++
			}

			textboxEntry.CursorXLocation = pos
		}
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "right", "shift+right":
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		textboxEntry.CursorXLocation++
		if textboxEntry.CursorXLocation >= len(textboxEntry.TextData[textboxEntry.CursorYLocation]) {
			if textboxEntry.CursorYLocation < len(textboxEntry.TextData)-1 {
				textboxEntry.CursorYLocation++
				textboxEntry.CursorXLocation = 0
			} else {
				textboxEntry.CursorXLocation = len(textboxEntry.TextData[textboxEntry.CursorYLocation]) - 1
			}
		}
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "up", "shift+up":
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		shared.moveCursorByDisplayRows(textboxEntry, -1)
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "down", "shift+down":
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		shared.moveCursorByDisplayRows(textboxEntry, 1)
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "ctrl+w": // Toggle word wrap
		textboxEntry.IsWordWrapEnabled = !textboxEntry.IsWordWrapEnabled

		// Update scrollbar visibility
		if textboxEntry.IsWordWrapEnabled {
			// Hide horizontal scrollbar when word wrap is enabled
			hScrollBarEntry := scrollbarRegistry.Get(layerAlias, textboxEntry.HorizontalScrollbarAlias)
			if hScrollBarEntry != nil {
				hScrollBarEntry.IsVisible = false
				hScrollBarEntry.IsEnabled = false
			}
		} else {
			// Show horizontal scrollbar when word wrap is disabled (if needed)
			shared.setTextboxMaxScrollBarValues(layerAlias, textboxAlias)
		}
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "ctrl+i": // Toggle auto-indent
		textboxEntry.IsAutoIndentEnabled = !textboxEntry.IsAutoIndentEnabled
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "ctrl+home", "ctrl+shift+home": // Move to beginning of document
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		textboxEntry.CursorYLocation = 0
		textboxEntry.CursorXLocation = 0
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "ctrl+end", "ctrl+shift+end": // Move to end of document
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		textboxEntry.CursorYLocation = len(textboxEntry.TextData) - 1
		textboxEntry.CursorXLocation = len(textboxEntry.TextData[textboxEntry.CursorYLocation]) - 1
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "home", "shift+home": // Move to beginning of line
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		textboxEntry.CursorXLocation = 0
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "end", "shift+end": // Move to end of line
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		textboxEntry.CursorXLocation = len(textboxEntry.TextData[textboxEntry.CursorYLocation]) - 1
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "pgup", "shift+pgup":
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		shared.moveCursorByDisplayRows(textboxEntry, -textboxEntry.Height)
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "pgdn", "shift+pgdn":
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		shared.moveCursorByDisplayRows(textboxEntry, textboxEntry.Height)
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "delete", "shift+delete":
		if textboxEntry.IsHighlightActive {
			// Delete all highlighted text
			shared.deleteHighlightedText(textboxEntry)
			textboxEntry.IsHighlightActive = false
		} else {
			// Normal delete behavior
			shared.deleteCharacterUsingAbsoluteCoordinates(textboxEntry, textboxEntry.CursorXLocation, textboxEntry.CursorYLocation)
		}
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	case "backspace", "backspace2", "shift+backspace", "shift+backspace2":
		if textboxEntry.IsHighlightActive {
			// Delete all highlighted text
			shared.deleteHighlightedText(textboxEntry)
			textboxEntry.IsHighlightActive = false
		} else {
			// Normal backspace behavior
			shared.backspaceCharacterUsingRelativeCoordinates(textboxEntry)
		}
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true
	case "enter":
		if textboxEntry.IsHighlightModeToggled == false {
			textboxEntry.IsHighlightActive = false
		}
		shared.moveTextAfterCursorToNextLine(textboxEntry, textboxEntry.CursorYLocation)
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true

	default:
		if len(keystroke) == 1 { // If a regular char is entered
			if textboxEntry.IsHighlightActive {
				shared.deleteHighlightedText(textboxEntry)
				textboxEntry.IsHighlightActive = false
				shared.updateCursor(textboxEntry, textboxEntry.CursorXLocation, textboxEntry.CursorYLocation)
			}
			shared.insertCharacterUsingAbsoluteCoordinates(textboxEntry, textboxEntry.CursorXLocation, textboxEntry.CursorYLocation, []rune(keystrokeAsString)[0])
			isScreenUpdateRequired = true
			isKeystrokeConsumed = true
		}
	}

	// Update the highlight end position if highlight mode is toggled on
	if textboxEntry.IsHighlightActive {
		textboxEntry.HighlightEndX = textboxEntry.CursorXLocation
		textboxEntry.HighlightEndY = textboxEntry.CursorYLocation
		isScreenUpdateRequired = true
		isKeystrokeConsumed = true
	}
	// Update cursor position and viewport
	shared.updateCursor(textboxEntry, textboxEntry.CursorXLocation, textboxEntry.CursorYLocation)
	shared.updateViewport(textboxEntry)
	shared.setTextboxMaxScrollBarValues(layerAlias, textboxAlias)
	shared.updateScrollbarBasedOnTextboxViewport(layerAlias, textboxAlias)
	return isScreenUpdateRequired, isKeystrokeConsumed
}

/*
UpdateKeyboardEvent is a method which allows you to process keyboard input for the currently focused textbox. In
addition, the following should be noted:

- Handles all keyboard events including cursor movement and text editing.

- Manages text highlighting and selection.

Example:
    update, consumed := textbox.UpdateKeyboardEvent(rune("A"))
*/
func (shared *textboxType) UpdateKeyboardEvent(keystroke []rune) (bool, bool) {
	focusedControl := getFocusedControl()
	focusedLayerAlias := focusedControl.layerAlias
	focusedControlAlias := focusedControl.controlAlias
	focusedControlType := focusedControl.controlType
	if focusedControlType != constants.CellTypeTextbox || !textboxRegistry.IsExists(focusedLayerAlias, focusedControlAlias) {
		return false, false
	}
	return shared.UpdateKeyboardEventManually(focusedLayerAlias, focusedControlAlias, keystroke)
}

/*
deleteHighlightedText is a method which allows you to delete the highlighted text of a textbox, on one line or across
several, and move the cursor to where the deleted text began. The highlight runs from its earlier end to its later end,
both included. When it spans several lines, the text before it on the first line and the text after it on the last
line are joined into one line, and every line in between is removed, as in a typical text editor. Highlight positions
outside the text are clamped into it first. In addition, the following should be noted:

  - Deleting a whole line, its trailing blank sentinel included, leaves that line empty, so the sentinel is restored
    and the cursor is clamped to the line, never left at minus one. The line break after the last highlighted line
    is not deleted, so the line after the highlight stays a separate line.

  - A sentinel is added back only to a line whose sentinel the deletion removed. Whether a line already ends in a
    space is never used to decide, since a real trailing space would then be taken for the sentinel and lost.

Example:

	textbox.deleteHighlightedText(entry)
*/
func (shared *textboxType) deleteHighlightedText(textboxEntry *types.TextboxEntryType) {
	// Determine the correct start and end positions for highlighting
	var highlightStartX, highlightEndX, highlightStartY, highlightEndY int

	// If cursor is to the left of the start position
	if textboxEntry.CursorYLocation < textboxEntry.HighlightStartY ||
		(textboxEntry.CursorYLocation == textboxEntry.HighlightStartY &&
			textboxEntry.CursorXLocation < textboxEntry.HighlightStartX) {
		// Cursor is ambassador the highlight start, so swap the positions
		highlightStartX = textboxEntry.CursorXLocation
		highlightStartY = textboxEntry.CursorYLocation
		highlightEndX = textboxEntry.HighlightStartX
		highlightEndY = textboxEntry.HighlightStartY
	} else {
		// Cursor is after or at the highlight start
		highlightStartX = textboxEntry.HighlightStartX
		highlightStartY = textboxEntry.HighlightStartY
		highlightEndX = textboxEntry.CursorXLocation
		highlightEndY = textboxEntry.CursorYLocation
	}

	// Ensure we don't exceed array bounds
	if len(textboxEntry.TextData) == 0 {
		textboxEntry.TextData = [][]rune{{' '}}
	}
	highlightStartY = getClampedIndex(highlightStartY, 0, len(textboxEntry.TextData)-1)
	highlightEndY = getClampedIndex(highlightEndY, 0, len(textboxEntry.TextData)-1)
	for _, lineIndex := range []int{highlightStartY, highlightEndY} {
		if len(textboxEntry.TextData[lineIndex]) == 0 {
			textboxEntry.TextData[lineIndex] = []rune{' '}
		}
	}
	highlightStartX = getClampedIndex(highlightStartX, 0, len(textboxEntry.TextData[highlightStartY])-1)
	highlightEndX = getClampedIndex(highlightEndX, 0, len(textboxEntry.TextData[highlightEndY])-1)

	// If the highlight is on a single line
	if highlightStartY == highlightEndY {
		// Delete the highlighted portion of the line. A highlight reaching the last rune deletes the sentinel, so it
		// is put back, which keeps a real trailing space from being mistaken for it.
		line := textboxEntry.TextData[highlightStartY]
		if highlightEndX+1 < len(line) {
			textboxEntry.TextData[highlightStartY] = append(line[:highlightStartX], line[highlightEndX+1:]...)
		} else {
			textboxEntry.TextData[highlightStartY] = append(append([]rune{}, line[:highlightStartX]...), ' ')
		}
	} else {
		// Multi-line highlight: the first line up to the highlight is joined to the rest of the last line after it,
		// and the lines in between are removed. The rest of the last line carries that line's sentinel, unless the
		// highlight reached it, in which case a sentinel is added back.
		startLine := textboxEntry.TextData[highlightStartY]
		endLine := textboxEntry.TextData[highlightEndY]
		joinedLine := append([]rune{}, startLine[:highlightStartX]...)
		if highlightEndX+1 < len(endLine) {
			joinedLine = append(joinedLine, endLine[highlightEndX+1:]...)
		} else {
			joinedLine = append(joinedLine, ' ')
		}
		newTextData := make([][]rune, 0, len(textboxEntry.TextData)-(highlightEndY-highlightStartY))
		newTextData = append(newTextData, textboxEntry.TextData[:highlightStartY]...)
		newTextData = append(newTextData, joinedLine)
		newTextData = append(newTextData, textboxEntry.TextData[highlightEndY+1:]...)
		textboxEntry.TextData = newTextData
	}

	// Move cursor to the start of the deleted text
	textboxEntry.CursorXLocation = highlightStartX
	textboxEntry.CursorYLocation = highlightStartY

	// Ensure we have at least one line with a space character
	if len(textboxEntry.TextData) == 0 {
		textboxEntry.TextData = append(textboxEntry.TextData, []rune{' '})
	}

	// Ensure the cursor position is valid. Deleting a whole line, sentinel included, can leave it empty, so the
	// sentinel is restored before the cursor is clamped to the line.
	textboxEntry.CursorYLocation = getClampedIndex(textboxEntry.CursorYLocation, 0, len(textboxEntry.TextData)-1)
	if len(textboxEntry.TextData[textboxEntry.CursorYLocation]) == 0 {
		textboxEntry.TextData[textboxEntry.CursorYLocation] = []rune{' '}
	}
	textboxEntry.CursorXLocation = getClampedIndex(textboxEntry.CursorXLocation, 0, len(textboxEntry.TextData[textboxEntry.CursorYLocation])-1)

	// Turn off highlighting mode
	textboxEntry.IsHighlightActive = false
}

/*
updateMouseEvent is a method which allows you to process mouse events for a textbox. In addition, the following should be
noted:

- Handles mouse clicks for cursor positioning.

- Manages text selection with mouse drag.

Example:
    update := textbox.updateMouseEvent()
*/
func (shared *textboxType) updateMouseEvent() bool {
	isUpdateRequired := false
	mouseXLocation, mouseYLocation, buttonPressed, _ := GetMouseStatus()
	characterEntry := getCellInformationUnderMouseCursor(mouseXLocation, mouseYLocation)
	layerAlias := characterEntry.LayerAlias
	// If your clicking on a text box and not in the drag and drop event state.
	if textboxEntry, isFound := textboxRegistry.Lookup(layerAlias, characterEntry.AttributeEntry.CellControlAlias); buttonPressed != 0 &&
		characterEntry.AttributeEntry.CellType == constants.CellTypeTextbox &&
		getEventStateId() != constants.EventStateDragAndDropScrollbar &&
		getEventStateId() != constants.EventStateDragAndDrop && // Add check for layer drag and drop
		isFound {

		// Ensure TextData is initialized before updating cursor
		if len(textboxEntry.TextData) == 0 {
			textboxEntry.TextData = [][]rune{[]rune{' '}}
		}

		// A text cell carries its logical (line, rune) coordinate directly. A blank fill cell past the end of a
		// row carries only its display row, so resolve it to the end of that row through the wrap map.
		clickedLogicalLine := characterEntry.AttributeEntry.CellControlLocation
		clickedLogicalRune := characterEntry.AttributeEntry.CellControlId
		if clickedLogicalRune == constants.NullCellControlId {
			wrappedRows := shared.getWrappedRows(textboxEntry.TextData, textboxEntry.Width, textboxEntry.IsWordWrapEnabled)
			endOfRowColumn := 1 << 30
			clickedLogicalLine, clickedLogicalRune = shared.getLogicalCoordinatesFromDisplay(wrappedRows, characterEntry.AttributeEntry.CellControlLocation, endOfRowColumn)
		}
		shared.updateCursor(textboxEntry, clickedLogicalRune, clickedLogicalLine)
		shared.updateViewport(textboxEntry)
		shared.setTextboxMaxScrollBarValues(layerAlias, characterEntry.AttributeEntry.CellControlAlias)
		shared.updateScrollbarBasedOnTextboxViewport(layerAlias, characterEntry.AttributeEntry.CellControlAlias)
		// Focus itself is given by the press, through focusControlFromClick, which also refuses a disabled textbox.
		isUpdateRequired = true
		return isUpdateRequired
	}
	// If you are dragging and dropping, then update the scroll bars as needed.
	if buttonPressed != 0 && (getEventStateId() == constants.EventStateDragAndDropScrollbar ||
		characterEntry.AttributeEntry.CellType == constants.CellTypeScrollbar) {
		isMatchFound := false
		for _, currentTextBoxEntry := range textboxRegistry.GetAllEntries(layerAlias) {
			textboxEntry := currentTextBoxEntry

			// Skip if horizontal or vertical scrollbar doesn't exist
			hScrollBarEntry, isFound := scrollbarRegistry.Lookup(layerAlias, textboxEntry.HorizontalScrollbarAlias)
			if !isFound {
				continue
			}
			vScrollBarEntry, isFound := scrollbarRegistry.Lookup(layerAlias, textboxEntry.VerticalScrollbarAlias)
			if !isFound {
				continue
			}

			if textboxEntry.ViewportXLocation != hScrollBarEntry.ScrollValue {
				textboxEntry.ViewportXLocation = hScrollBarEntry.ScrollValue
				isUpdateRequired = true
			}
			if textboxEntry.ViewportYLocation != vScrollBarEntry.ScrollValue {
				textboxEntry.ViewportYLocation = vScrollBarEntry.ScrollValue
				isUpdateRequired = true
			}
			if isControlCurrentlyFocused(layerAlias, textboxEntry.HorizontalScrollbarAlias, constants.CellTypeScrollbar) ||
				isControlCurrentlyFocused(layerAlias, textboxEntry.VerticalScrollbarAlias, constants.CellTypeScrollbar) {
				isMatchFound = true
				break // If the current scrollbar being dragged and dropped matches, don't process more dropdowns.
			}
		}
		if isMatchFound {
			return isUpdateRequired
		}
	}
	return false
}
