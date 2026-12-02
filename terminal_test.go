package consolizer

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/recast"
	"github.com/supercom32/consolizer/stringformat"
	"github.com/supercom32/consolizer/types"
	_ "math/rand"
	_ "strconv"
	"sync"
	"testing"
	"time"
)

const TERMINAL_TEST_SUITE_NAME = "terminal"

/*
TestTerminalAddLayer is a test which verifies that layers can be correctly added to the terminal system,
including nested parent-child relationships.

Example:
    Expected Inputs:
        Multiple layers added with and without parent aliases.
    Expected Outputs:
        All layers are correctly retrieved and their aliases match the input parameters.
*/
func TestTerminalAddLayer(test *testing.T) {
	commonResource.isDebugEnabled = true
	InitializeTerminal(20, 20)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, 20, 20, 1, nil)
	layer2 := AddLayer(0, 0, 20, 20, 2, layer1)
	layer3 := AddLayer(0, 0, 20, 20, 3, nil)
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	assert.Equalf(test, layer1.layerAlias, layerEntry.LayerAlias, "Failed to get layer entry!")
	layerEntry = layerRegistry.Get(layer2.layerAlias)
	assert.Equalf(test, layer2.layerAlias, layerEntry.LayerAlias, "Failed to get layer entry!")
	layerEntry = layerRegistry.Get(layer3.layerAlias)
	assert.Equalf(test, layer3.layerAlias, layerEntry.LayerAlias, "Failed to get layer entry!")
}

/*
TestTerminalSetAlpha is a test which verifies that the alpha transparency value for a layer can be correctly
set and retrieved from its default attributes.

Example:
    Expected Inputs:
        A layer instance where SetAlpha is called with a value of 50.0.
    Expected Outputs:
        Both foreground and background alpha values in the layer's default attributes are exactly 50.
*/
func TestTerminalSetAlpha(test *testing.T) {
	commonResource.isDebugEnabled = true
	InitializeTerminal(20, 20)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, 20, 20, 1, nil)
	layer1.SetAlpha(50.0)
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	alphaValue := layerEntry.DefaultAttribute.ForegroundAlphaValue
	assert.Equalf(test, float32(50), alphaValue, "Setting the foreground alpha value for a layer failed.")
	alphaValue = layerEntry.DefaultAttribute.BackgroundAlphaValue
	assert.Equalf(test, float32(50), alphaValue, "Setting the background alpha value for a layer failed.")
}

/*
TestTerminalGetColor is a test which verifies that GetColor correctly retrieves ANSI color values from the
predefined color palette.

Example:
    Expected Inputs:
        Iterating through all valid ANSI color indices (0-15).
    Expected Outputs:
        The color values returned match those stored in the constants.AnsiColorByIndex palette.
*/
func TestTerminalGetColor(test *testing.T) {
	for currentColorIndex := 0; currentColorIndex < len(constants.AnsiColorByIndex); currentColorIndex++ {
		colorValue := GetColor(currentColorIndex)
		assert.Equalf(test, constants.AnsiColorByIndex[currentColorIndex], colorValue, "The color returned did not match the color at index '%d'.", currentColorIndex)
	}
}

/*
TestTerminalGetRGBColor is a test which verifies that GetRGBColor correctly constructs 24-bit color values
and that GetRGBColorComponents can successfully deconstruct them.

Example:
    Expected Inputs:
        Specific RGB component triplets (e.g., 0,0,0 and 20,50,75).
    Expected Outputs:
        Correct ColorType values are created and deconstructed back into their original red, green, and blue components.
*/
func TestTerminalGetRGBColor(test *testing.T) {
	commonResource.isDebugEnabled = true
	InitializeTerminal(20, 20)
	defer RestoreTerminalSettings()
	inputRedIndex := int32(0)
	inputGreenIndex := int32(0)
	inputBlueIndex := int32(0)
	color := GetRGBColor(inputRedIndex, inputGreenIndex, inputBlueIndex)
	assert.Equalf(test, constants.ColorType(0x300000000), color, "The color returned for '%d, %d, %d' was not correct. ", inputRedIndex, inputGreenIndex, inputBlueIndex)

	redIndex, greenIndex, blueIndex := GetRGBColorComponents(color)
	expectedValues := recast.GetArrayOfInterfaces(inputRedIndex, inputGreenIndex, inputBlueIndex)
	obtainedValues := recast.GetArrayOfInterfaces(redIndex, greenIndex, blueIndex)
	assert.Equalf(test, expectedValues, obtainedValues, "The color components returned for '16777216' was not correct. ")

	inputRedIndex = int32(20)
	inputGreenIndex = int32(50)
	inputBlueIndex = int32(75)
	color = GetRGBColor(inputRedIndex, inputGreenIndex, inputBlueIndex)
	assert.Equalf(test, constants.ColorType(0x30014324b), color, "The color returned for '%d, %d, %d' was not correct. ", inputRedIndex, inputGreenIndex, inputBlueIndex)

	redIndex, greenIndex, blueIndex = GetRGBColorComponents(color)
	expectedValues = recast.GetArrayOfInterfaces(inputRedIndex, inputGreenIndex, inputBlueIndex)
	obtainedValues = recast.GetArrayOfInterfaces(redIndex, greenIndex, blueIndex)
	assert.Equalf(test, expectedValues, obtainedValues, "The color components returned for '18100811' was not correct. ")
}

/*
TestTerminalColor is a test which verifies that setting a layer's default colors using ANSI indices correctly
updates the layer's default attributes.

Example:
    Expected Inputs:
        A layer where Color(3, 12) is called.
    Expected Outputs:
        The layer's default foreground and background colors match ANSI indices 3 and 12 respectively.
*/
func TestTerminalColor(test *testing.T) {
	commonResource.isDebugEnabled = true
	InitializeTerminal(20, 20)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, 20, 20, 1, nil)
	layer1.Color(3, 12)
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	expectedValues := recast.GetArrayOfInterfaces(constants.AnsiColorByIndex[3], constants.AnsiColorByIndex[12])
	obtainedValues := recast.GetArrayOfInterfaces(layerEntry.DefaultAttribute.ForegroundColor, layerEntry.DefaultAttribute.BackgroundColor)
	assert.Equalf(test, expectedValues, obtainedValues, "The default specified layer color does not match what was set.")
}

/*
TestTerminalColorRGB is a test which verifies that setting a layer's default colors using RGB component
indices correctly updates the layer's default attributes.

Example:
    Expected Inputs:
        A layer where ColorRGB is called with specific 24-bit component values.
    Expected Outputs:
        The layer's default foreground and background colors match the constructed 24-bit ColorType values.
*/
func TestTerminalColorRGB(test *testing.T) {
	commonResource.isDebugEnabled = true
	InitializeTerminal(20, 20)
	defer RestoreTerminalSettings()
	foregroundRedIndex := int32(75)
	foregroundGreenIndex := int32(101)
	foregroundBlueIndex := int32(249)
	backgroundRedIndex := int32(123)
	backgroundGreenIndex := int32(145)
	backgroundBlueIndex := int32(192)
	layer1 := AddLayer(0, 0, 20, 20, 1, nil)
	layer1.ColorRGB(foregroundRedIndex, foregroundGreenIndex, foregroundBlueIndex, backgroundRedIndex, backgroundGreenIndex, backgroundBlueIndex)
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	expectedValues := recast.GetArrayOfInterfaces(constants.ColorType(0x3004b65f9), constants.ColorType(0x3007b91c0))
	obtainedValues := recast.GetArrayOfInterfaces(layerEntry.DefaultAttribute.ForegroundColor, layerEntry.DefaultAttribute.BackgroundColor)
	assert.Equalf(test, expectedValues, obtainedValues, "The default specified layer color does not match what was set.")
}

/*
TestTerminalMoveLayerByAbsoluteValue is a test which verifies that a layer can be moved to an absolute screen
position, including negative coordinates.

Example:
    Expected Inputs:
        A layer moved to (9, 8) and then to (-10, -13).
    Expected Outputs:
        The layer's screen coordinates match the specified absolute positions after each move.
*/
func TestTerminalMoveLayerByAbsoluteValue(test *testing.T) {
	commonResource.isDebugEnabled = true
	InitializeTerminal(20, 20)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, 20, 20, 1, nil)
	xLocation := 9
	yLocation := 8
	layer1.MoveLayerByAbsoluteValue(xLocation, yLocation)
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	expectedValues := recast.GetArrayOfInterfaces(xLocation, yLocation)
	obtainedValues := recast.GetArrayOfInterfaces(layerEntry.ScreenXLocation, layerEntry.ScreenYLocation)
	assert.Equalf(test, expectedValues, obtainedValues, "The layer did not move by the absolute value specified.")
	xLocation = -10
	yLocation = -13
	layer1.MoveLayerByAbsoluteValue(xLocation, yLocation)
	expectedValues = recast.GetArrayOfInterfaces(xLocation, yLocation)
	obtainedValues = recast.GetArrayOfInterfaces(layerEntry.ScreenXLocation, layerEntry.ScreenYLocation)
	assert.Equalf(test, expectedValues, obtainedValues, "The layer did not move by the absolute value specified.")
}

/*
TestTerminalMoveLayerByRelativeValue is a test which verifies that a layer can be moved relative to its current
position using specified offsets.

Example:
    Expected Inputs:
        A layer at (0, 0) moved by (9, -8) and then further by (10, -13).
    Expected Outputs:
        The final screen coordinates (19, -21) correctly reflect the sum of all relative movements.
*/
func TestTerminalMoveLayerByRelativeValue(test *testing.T) {
	commonResource.isDebugEnabled = true
	InitializeTerminal(20, 20)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, 20, 20, 1, nil)
	xLocation := 9
	yLocation := -8
	layer1.MoveLayerByRelativeValue(xLocation, yLocation)
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	expectedValues := recast.GetArrayOfInterfaces(xLocation, yLocation)
	obtainedValues := recast.GetArrayOfInterfaces(layerEntry.ScreenXLocation, layerEntry.ScreenYLocation)
	assert.Equalf(test, expectedValues, obtainedValues, "The layer did not move by the relative value specified.")
	xLocation = +10
	yLocation = -13
	layer1.MoveLayerByRelativeValue(xLocation, yLocation)
	expectedValues = recast.GetArrayOfInterfaces(9+xLocation, (-8)+yLocation)
	obtainedValues = recast.GetArrayOfInterfaces(layerEntry.ScreenXLocation, layerEntry.ScreenYLocation)
	assert.Equalf(test, expectedValues, obtainedValues, "The layer did not move by the relative value specified.")
}

/*
TestTerminalLocate is a test which verifies that the layer's internal cursor position can be correctly set
to absolute coordinates.

Example:
    Expected Inputs:
        A layer instance where Locate(9, 10) and then Locate(15, 15) are called.
    Expected Outputs:
        The layer's CursorXLocation and CursorYLocation match the specified coordinates after each call.
*/
func TestTerminalLocate(test *testing.T) {
	commonResource.isDebugEnabled = true
	xLocation := 9
	yLocation := 10
	InitializeTerminal(20, 20)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, 20, 20, 1, nil)
	layer1.Locate(xLocation, yLocation)
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	expectedValues := recast.GetArrayOfInterfaces(xLocation, yLocation)
	obtainedValues := recast.GetArrayOfInterfaces(layerEntry.CursorXLocation, layerEntry.CursorYLocation)
	assert.Equalf(test, expectedValues, obtainedValues, "The cursor position did not move to the location specified.")
	xLocation = 15
	yLocation = 15
	layer1.Locate(xLocation, yLocation)
	expectedValues = recast.GetArrayOfInterfaces(xLocation, yLocation)
	obtainedValues = recast.GetArrayOfInterfaces(layerEntry.CursorXLocation, layerEntry.CursorYLocation)
	assert.Equalf(test, expectedValues, obtainedValues, "The cursor position did not move to the location specified.")
}

/*
TestTerminalPrint is a test which verifies that text printing correctly updates the character memory and
handles scrolling when text exceeds the layer height.

Example:
    Expected Inputs:
        A sequence of Print commands with different colors and coordinates.
    Expected Outputs:
        Screen content matches expected ANSI string (Base64 encoded) reflecting the final state of the layer memory.
*/
func TestTerminalPrint(test *testing.T) {
	commonResource.isDebugEnabled = true
	layerWidth := 20
	layerHeight := 8
	InitializeTerminal(layerWidth, layerHeight)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, layerWidth, layerHeight, 1, nil)
	layer1.Color(10, 7)
	layer1.Print("This is a test print on the first line!") // This line will be intentionally scrolled off
	layer1.Color(3, 5)
	layer1.Print("This is a test print on the second line!") // This line will be intentionally cut at 'print'.
	layer1.Locate(7, 7)
	layer1.Color(13, 14)
	layer1.Print("This is a test print on an arbitrary location!") // This line will be intentionally shifted.
	layer1.Color(3, 15)
	layer1.Print("This is a test print after printing on an arbitrary location!") // This line will force scroll by 1 line.
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TERMINAL_TEST_SUITE_NAME, "TestTerminalPrint", obtainedValue)
	expectedValue := LoadMasterImage(TERMINAL_TEST_SUITE_NAME, "TestTerminalPrint")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The printed screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTerminalClear is a test which verifies that the Clear method successfully resets all characters and
attributes in a layer back to their default state.

Example:
    Expected Inputs:
        A layer filled with text and then cleared.
    Expected Outputs:
        Screen content matches the master ANSI string for a filled layer (before) and a blank layer (after).
*/
func TestTerminalClear(test *testing.T) {
	commonResource.isDebugEnabled = true
	layerWidth := 14
	layerHeight := 8
	InitializeTerminal(layerWidth, layerHeight)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, layerWidth, layerHeight, 1, nil)
	layer1.Color(13, 14)
	layer1.FillLayer("0123456789")
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TERMINAL_TEST_SUITE_NAME, "TestTerminalClear_Before", obtainedValue)
	expectedValue := LoadMasterImage(TERMINAL_TEST_SUITE_NAME, "TestTerminalClear_Before")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The filled layer does not match the expected result") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
	layer1.Clear()
	obtainedValue = layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TERMINAL_TEST_SUITE_NAME, "TestTerminalClear_After", obtainedValue)
	expectedValue = LoadMasterImage(TERMINAL_TEST_SUITE_NAME, "TestTerminalClear_After")

	obtainedValueBase64 = layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 = layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The filled layer does not match the expected result") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTerminalScrollCharacterMemory is a test which verifies that character memory correctly scrolls when the
number of lines printed exceeds the layer height.

Example:
    Expected Inputs:
        13 lines of text printed to a layer with a height of 8.
    Expected Outputs:
        The final screen content matches the master ANSI string showing only the last few lines printed.
*/
func TestTerminalScrollCharacterMemory(test *testing.T) {
	commonResource.isDebugEnabled = true
	layerWidth := 40
	layerHeight := 8
	InitializeTerminal(layerWidth, layerHeight)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, layerWidth, layerHeight, 1, nil)
	layer1.Color(10, 7)
	for lineIndex := 0; lineIndex < 13; lineIndex++ {
		layer1.Print(fmt.Sprintf("This is the '%d' line of text printed!", lineIndex))
	}
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TERMINAL_TEST_SUITE_NAME, "TestTerminalScrollCharacterMemory", obtainedValue)
	expectedValue := LoadMasterImage(TERMINAL_TEST_SUITE_NAME, "TestTerminalScrollCharacterMemory")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The printed screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTerminalGetRuneOnLayer is a test which verifies that individual cell IDs and character information can
be accurately retrieved from specific layer locations.

Example:
    Expected Inputs:
        Retrieve cell ID from (3, 7) on a layer where a character with ID 999 was printed.
    Expected Outputs:
        Correct cell ID (999) and NullCellId for adjacent unprinted locations.
*/
func TestTerminalGetRuneOnLayer(test *testing.T) {
	commonResource.isDebugEnabled = true
	layerWidth := 40
	layerHeight := 8
	InitializeTerminal(layerWidth, layerHeight)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, layerWidth, layerHeight, 1, nil)
	layer1.Color(10, 7)
	layerEntry := layerRegistry.Get(layer1.layerAlias)
	attributeEntry := types.NewAttributeEntry()
	attributeEntry.CellUserId = 999
	arrayOfRunes := stringformat.GetRunesFromString("T")
	layer.printLayer(layerEntry, attributeEntry, 3, 7, arrayOfRunes)
	obtainedValue := getCellIdByLayerAlias(layer1.layerAlias, 3, 7)
	expectedValue := 999
	assert.Equalf(test, expectedValue, obtainedValue, "The expected cell ID was not found at the specified location!")
	obtainedValue = getCellIdByLayerAlias(layer1.layerAlias, 2, 7)
	expectedValue = constants.NullCellId
	assert.Equalf(test, expectedValue, obtainedValue, "The expected cell ID was not found at the specified location!")
	obtainedValue = getCellIdByLayerAlias(layer1.layerAlias, 4, 7)
	expectedValue = constants.NullCellId
	assert.Equalf(test, expectedValue, obtainedValue, "The expected cell ID was not found at the specified location!")
}

/*
TestGetCharacterOnScreenIndexing is a test which verifies that GetCharacterOnScreen reads the character at the
given (x, y) location using row-major indexing, matching every other reader of CharacterMemory, instead of
transposing the two coordinates.

Example:

	Expected Inputs:
	    A 5x3 terminal with a single 'Z' printed at column 1, row 2, a location where the row and column indices
	    differ so a transposed read would return the wrong character.
	Expected Outputs:
	    GetCharacterOnScreen(1, 2) returns 'Z', and GetCharacterOnScreen(2, 1) returns a blank space.
*/
func TestGetCharacterOnScreenIndexing(test *testing.T) {
	commonResource.isDebugEnabled = true
	InitializeTerminal(5, 3)
	defer RestoreTerminalSettings()

	sourceLayer := AddLayer(0, 0, 5, 3, 1, nil)
	sourceLayer.FillLayer(" ")
	sourceLayer.Locate(1, 2)
	sourceLayer.Print("Z")
	UpdateDisplay(false)

	assert.Equal(test, rune('Z'), GetCharacterOnScreen(1, 2), "GetCharacterOnScreen must read the character at column 1, row 2.")
	assert.Equal(test, rune(' '), GetCharacterOnScreen(2, 1), "GetCharacterOnScreen must not transpose row and column.")
}

/*
TestTerminalUpdateDisplay is a test which verifies that multiple layers with different priorities and fills
are correctly composited onto the final screen buffer.

Example:
    Expected Inputs:
        Three layers with unique background colors and overlapping positions.
    Expected Outputs:
        Screen content matches the master ANSI string showing correctly layered and overlapping content.
*/
func TestTerminalUpdateDisplay(test *testing.T) {
	commonResource.isDebugEnabled = true
	layerWidth := 40
	layerHeight := 8
	InitializeTerminal(layerWidth, layerHeight)
	defer RestoreTerminalSettings()
	layer1 := AddLayer(0, 0, layerWidth, layerHeight, 1, nil)
	layer2 := AddLayer(3, 2, layerWidth, layerHeight, 2, nil)
	layer3 := AddLayer(6, 4, layerWidth, layerHeight, 3, nil)
	layer1.Color(4, 6)
	layer1.FillLayer("a1a2a3a4a5")
	layer2.Color(3, 11)
	layer2.FillLayer("b1b2b3b4b5")
	layer3.Color(12, 13)
	layer3.FillLayer("c1c2c3c4c5")

	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TERMINAL_TEST_SUITE_NAME, "TestTerminalUpdateDisplay", obtainedValue)
	expectedValue := LoadMasterImage(TERMINAL_TEST_SUITE_NAME, "TestTerminalUpdateDisplay")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestTerminalRenderParentLayer is a test which verifies the rendering of deep layer hierarchies involving multiple
levels of nesting and offsets.

Example:
    Expected Inputs:
        Two distinct sets of nested layers (up to 5 levels deep) with unique fill patterns.
    Expected Outputs:
        Screen content matches the master ANSI string with all parent-child relationships correctly rendered.
*/
func TestTerminalRenderParentLayer(test *testing.T) {
	commonResource.isDebugEnabled = true
	layerWidth := 80
	layerHeight := 20
	InitializeTerminal(layerWidth, layerHeight)
	defer RestoreTerminalSettings()
	// First set of nested text layers.
	layer1 := AddLayer(0, 0, layerWidth, layerHeight, 1, nil)
	layer2 := AddLayer(3, 2, 15, 15, 2, layer1)
	layer3 := AddLayer(6, 4, 20, 20, 3, layer2)
	layer4 := AddLayer(-6, -4, 10, 10, 3, layer3)
	// Second set of nested text layers, on top of first root parent.
	layer5 := AddLayer(15, 0, 40, 20, 2, nil)
	layer6 := AddLayer(3, 2, 15, 15, 3, layer5)
	layer7 := AddLayer(6, 4, 20, 20, 4, layer6)
	layer8 := AddLayer(0, -4, 10, 10, 5, layer7)
	layer9 := AddLayer(20, 3, 10, 10, 3, layer5)
	layer10 := AddLayer(50, 3, 10, 10, 3, layer1)

	layer1.Color(4, 6)
	layer1.FillLayer("a1a2a3a4a5")
	layer2.Color(3, 11)
	layer2.FillLayer("b1b2b3b4b5")
	layer3.Color(12, 13)
	layer3.FillLayer("c1c2c3c4c5")
	layer4.Color(1, 2)
	layer4.FillLayer("c1c2c3c4c5")
	layer5.Color(6, 7)
	layer5.FillLayer("a1a2a3a4a5")
	layer6.Color(4, 12)
	layer6.FillLayer("b1b2b3b4b5")
	layer7.Color(13, 14)
	layer7.FillLayer("c1c2c3c4c5")
	layer8.Color(2, 3)
	layer8.FillLayer("c1c2c3c4c5")
	layer9.Color(7, 4)
	layer9.FillLayer("c1c2c3c4c5")
	layer10.Color(9, 12)
	layer10.FillLayer("c1c2c3c4c5")

	UpdateDisplay(false)
	layerEntry := commonResource.screenLayer
	obtainedValue := layerEntry.GetBasicAnsiStringAsBase64()
	UpdateMasterImages(false, TERMINAL_TEST_SUITE_NAME, "TestTerminalRenderParentLayer", obtainedValue)
	expectedValue := LoadMasterImage(TERMINAL_TEST_SUITE_NAME, "TestTerminalRenderParentLayer")
	obtainedValueBase64 := layerEntry.GetAnsiStringFromBase64(obtainedValue)
	expectedValueBase64 := layerEntry.GetAnsiStringFromBase64(expectedValue)
	if !assert.Equalf(test, expectedValue, obtainedValue, "The updated screen does not match the master original!") {
		fmt.Println("Expected:\n", expectedValueBase64)
		fmt.Println("Obtained:\n", obtainedValueBase64)
	}
}

/*
TestDeleteLayer is a test which verifies that deleting a parent layer correctly removes all its descendants
from the layer system.

Example:
    Expected Inputs:
        A hierarchy of 12 layers where three primary branches are selectively deleted.
    Expected Outputs:
        The total number of active layers in the system decreases correctly after each branch deletion.
*/
func TestDeleteLayer(test *testing.T) {
	commonResource.isDebugEnabled = true
	layerWidth := 20
	layerHeight := 20
	InitializeTerminal(layerWidth, layerHeight)
	defer RestoreTerminalSettings()
	p1 := AddLayer(0, 0, layerWidth, layerHeight, 1, nil)
	AddLayer(0, 0, layerWidth, layerHeight, 1, nil)
	p3 := AddLayer(0, 0, layerWidth, layerHeight, 1, nil)
	p4 := AddLayer(0, 0, layerWidth, layerHeight, 1, nil)
	p1c1 := AddLayer(0, 0, layerWidth, layerHeight, 1, p1)
	p1c2 := AddLayer(0, 0, layerWidth, layerHeight, 1, p1c1)
	p1c3 := AddLayer(0, 0, layerWidth, layerHeight, 1, p1c2)
	AddLayer(0, 0, layerWidth, layerHeight, 1, p1c3)
	p3c1 := AddLayer(0, 0, layerWidth, layerHeight, 1, p3)
	p3c2 := AddLayer(0, 0, layerWidth, layerHeight, 1, p3c1)
	p3c3 := AddLayer(0, 0, layerWidth, layerHeight, 1, p3c2)
	AddLayer(0, 0, layerWidth, layerHeight, 1, p3c3)
	sortedLayerAliasSlice := layer.GetSortedLayerMemoryAliasSlice()
	obtainedValue := len(sortedLayerAliasSlice)
	expectedValue := 12
	assert.Equalf(test, expectedValue, obtainedValue, "The number of layers created does not match!")

	p3.Delete()
	sortedLayerAliasSlice = layer.GetSortedLayerMemoryAliasSlice()
	obtainedValue = len(sortedLayerAliasSlice)
	expectedValue = 7
	assert.Equalf(test, expectedValue, obtainedValue, "The number of layers created does not match!")

	p4.Delete()
	sortedLayerAliasSlice = layer.GetSortedLayerMemoryAliasSlice()
	obtainedValue = len(sortedLayerAliasSlice)
	expectedValue = 6
	assert.Equalf(test, expectedValue, obtainedValue, "The number of layers created does not match!")

	p1.Delete()
	sortedLayerAliasSlice = layer.GetSortedLayerMemoryAliasSlice()
	obtainedValue = len(sortedLayerAliasSlice)
	expectedValue = 1
	assert.Equalf(test, expectedValue, obtainedValue, "The number of layers created does not match!")
}

/*
TestNewAssetList is a test which verifies that asset lists correctly store and clear image asset metadata.

Example:
    Expected Inputs:
        An asset list where one image metadata entry is added and then cleared.
    Expected Outputs:
        The metadata entry correctly reflects the input parameters, and the list becomes empty after clearing.
*/
func TestNewAssetList(test *testing.T) {
	imageFileList := NewAssetList()
	imageStyle := NewImageStyle()
	imageFileList.AddPreloadedImage("fileName1", imageStyle, 10, 11, 0.6)
	obtainedValue := recast.GetArrayOfInterfaces(imageFileList.PreloadedImageList[0].FileName, imageFileList.PreloadedImageList[0].FileAlias, imageFileList.PreloadedImageList[0].WidthInCharacters, imageFileList.PreloadedImageList[0].HeightInCharacters, imageFileList.PreloadedImageList[0].BlurSigma)
	expectedValue := recast.GetArrayOfInterfaces("fileName1", "fileName1", 10, 11, 0.6)
	assert.Equalf(test, expectedValue, obtainedValue, "The file entry obtained does not match what was set!")
	imageFileList.Clear()
	obtainedValue = recast.GetArrayOfInterfaces(len(imageFileList.PreloadedImageList))
	expectedValue = recast.GetArrayOfInterfaces(0)
	assert.Equalf(test, expectedValue, obtainedValue, "The number of file entries does not what was expected!")
}

/*
TestRestoreTerminalSettingsDoesNotHangWithNilUpdateDisplayChannel is a test which verifies that RestoreTerminalSettings
returns promptly instead of hanging forever when commonResource.updateDisplayChannel is nil. InitializeTerminal is now
the only place that assigns updateDisplayChannel, and it does so unconditionally, so the only way to see a nil channel
here is to force one directly, representing RestoreTerminalSettings being called without any prior InitializeTerminal
call in this process. A send on a nil channel blocks forever, which is why this test calls RestoreTerminalSettings on
a background goroutine and races it against a short timeout rather than calling it directly. In addition, the
following should be noted:

- eventGoroutinesStopOnce is also forced to a fresh sync.Once here, since a prior test's Initialize/Restore cycle in
  this same process would otherwise have already fired it, which would skip stopEventGoroutines's body, including the
  nil check under test, entirely.

Example:
    Expected Inputs:
        commonResource.updateDisplayChannel and eventGoroutinesStopOnce forced to their zero values directly, with no
        prior InitializeTerminal call establishing them in this process.
    Expected Outputs:
        RestoreTerminalSettings returns within the timeout rather than hanging.
*/
func TestRestoreTerminalSettingsDoesNotHangWithNilUpdateDisplayChannel(test *testing.T) {
	commonResource.updateDisplayChannel = nil
	commonResource.eventGoroutinesStopOnce = sync.Once{}

	finished := make(chan bool, 1)
	go func() {
		RestoreTerminalSettings()
		finished <- true
	}()

	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		test.Fatal("RestoreTerminalSettings did not return within the timeout, indicating it hung on a nil channel send!")
	}
}

/*
TestRestoreTerminalSettingsStopsGoroutinesInDebugMode is a test which verifies that InitializeTerminal creates
updateDisplayChannel in debug mode too, and that RestoreTerminalSettings actually stops setupEventUpdater and
setupPeriodicEventUpdater instead of leaking them, by waiting on the same eventGoroutines WaitGroup those goroutines
call Done on. In addition, the following should be noted:

- Without this, a debug-mode session left un-restored keeps its two background goroutines running into whatever
  test or code runs next in the same process, which is exactly the cross-test race this test guards against.

Example:
    Expected Inputs:
        commonResource.isDebugEnabled true, InitializeTerminal already called.
    Expected Outputs:
        updateDisplayChannel is non-nil, and RestoreTerminalSettings returns only once eventGoroutines.Wait would
        return immediately, confirming both background goroutines have already exited.
*/
func TestRestoreTerminalSettingsStopsGoroutinesInDebugMode(test *testing.T) {
	commonResource.isDebugEnabled = true
	InitializeTerminal(20, 20)
	assert.NotNil(test, commonResource.updateDisplayChannel, "Expected updateDisplayChannel to be created in debug mode!")

	finished := make(chan bool, 1)
	go func() {
		RestoreTerminalSettings()
		finished <- true
	}()

	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		test.Fatal("RestoreTerminalSettings did not return within the timeout!")
	}

	waited := make(chan bool, 1)
	go func() {
		commonResource.eventGoroutines.Wait()
		waited <- true
	}()
	select {
	case <-waited:
	case <-time.After(2 * time.Second):
		test.Fatal("setupEventUpdater and setupPeriodicEventUpdater had not both exited after RestoreTerminalSettings returned!")
	}
}

/*
setupPinnedCanvasOnLargerSimulationScreen is a method which allows you to initialize a terminal session whose logical
canvas is pinned smaller than a real tcell.SimulationScreen behind it, so that UpdateDisplay's reconciliation between
the two sizes can be exercised without a real terminal attached. In addition, the following should be noted:

  - commonResource.isDebugEnabled is switched off for the duration of the returned session, since that flag is what
    normally makes drawLayerToScreen and blankDeadZoneCells treat the terminal as virtual and skip the real screen
    entirely. Test cleanup switches it back on and tears the simulation screen down, so later tests in this file keep
    running against the virtual terminal the rest of the suite assumes.

Example:

	simulationScreen, layerInstance := setupPinnedCanvasOnLargerSimulationScreen(test, 10, 5, 20, 8)
*/
func setupPinnedCanvasOnLargerSimulationScreen(test *testing.T, canvasWidth int, canvasHeight int, realWidth int,
	realHeight int) (tcell.SimulationScreen, *LayerInstanceType) {
	test.Helper()
	simulationScreen := tcell.NewSimulationScreen("")
	if err := simulationScreen.Init(); err != nil {
		test.Fatalf("Failed to initialize the simulation screen: %v", err)
	}
	simulationScreen.SetSize(realWidth, realHeight)
	DeleteAllLayers()
	commonResource.screen = simulationScreen
	commonResource.isDebugEnabled = false
	commonResource.isTerminated = false
	commonResource.terminalWidth = canvasWidth
	commonResource.terminalHeight = canvasHeight
	commonResource.isAutoSizeEnabled = false
	layerInstance := AddLayer(0, 0, canvasWidth, canvasHeight, 1, nil)
	test.Cleanup(func() {
		commonResource.isTerminated = true
		simulationScreen.Fini()
		commonResource.screen = nil
		commonResource.isDebugEnabled = true
		DeleteAllLayers()
	})
	return simulationScreen, layerInstance
}

/*
TestUpdateDisplayBlanksDeadZoneCells is a test which verifies that UpdateDisplay explicitly blanks every physical
screen cell lying outside a logical canvas pinned smaller than the real terminal, instead of leaving it as an
unmanaged cell that can be left showing stale content forever. In addition, the following should be noted:

  - The first frame writes a double width CJK rune to the pinned canvas's last column, where it has no placeholder
    column. drawLayerToScreen sends such a rune to tcell as a blank, as decided by getCharacterToDraw, so tcell never
    treats the dead zone column to its right as covered by the rune, and that dead zone cell must still be blanked.
    The second frame replaces the rune with a single width rune, the sequence that once let stale content in that
    column reach the screen while a wide rune was really drawn there, so the test keeps guarding that path.

  - The physical cell adjacent to the wide rune, a cell in the horizontal dead zone below the canvas, and the far
    corner shared by both dead zones are each poisoned directly through the simulation screen before the first frame,
    standing in for stray leftover content, since a freshly sized simulation screen otherwise starts blank and would
    not distinguish a fixed reconciliation from one that never ran.

  - A cell still inside the pinned canvas is checked too, confirming the fix does not blank legitimate content along
    with the dead zone.

Example:

	Expected Inputs:
	    A 10x5 logical canvas pinned on a 20x8 simulation screen. Physical cells (10, 2), (3, 5), and (19, 7) are
	    pre-poisoned with a distinct rune and style. A '中' rune is written to canvas cell (9, 2) and UpdateDisplay
	    runs once, then canvas cell (9, 2) is overwritten with 'A' and UpdateDisplay runs again.
	Expected Outputs:
	    After the second UpdateDisplay call, physical cells (10, 2), (3, 5), and (19, 7) each read a blank space
	    with an explicit default style, while canvas cell (9, 2) reads 'A'.
*/
func TestUpdateDisplayBlanksDeadZoneCells(test *testing.T) {
	canvasWidth := 10
	canvasHeight := 5
	realWidth := 20
	realHeight := 8
	simulationScreen, layerInstance := setupPinnedCanvasOnLargerSimulationScreen(test, canvasWidth, canvasHeight,
		realWidth, realHeight)

	wideRuneRow := 2
	layerEntry := layerRegistry.Get(layerInstance.GetAlias())

	poisonStyle := tcell.StyleDefault.Foreground(tcell.ColorRed).Background(tcell.ColorYellow)
	type poisonedCell struct {
		x int
		y int
	}
	poisonedCells := []poisonedCell{
		{canvasWidth, wideRuneRow},       // Vertical dead zone, immediately to the right of the wide rune's column.
		{3, canvasHeight},                // Horizontal dead zone, below the pinned canvas.
		{realWidth - 1, realHeight - 1}, // Far corner of both dead zones at once.
	}
	for _, cell := range poisonedCells {
		simulationScreen.SetContent(cell.x, cell.y, 'Z', nil, poisonStyle)
	}

	putRune(layerEntry.CharacterMemory, canvasWidth-1, wideRuneRow, '中', types.NewAttributeEntry(), layerEntry.Width,
		layerEntry.Height)
	UpdateDisplay(true)

	putRune(layerEntry.CharacterMemory, canvasWidth-1, wideRuneRow, 'A', types.NewAttributeEntry(), layerEntry.Width,
		layerEntry.Height)
	UpdateDisplay(true)

	frontCells, frontWidth, _ := simulationScreen.GetContents()
	for _, cell := range poisonedCells {
		simCell := frontCells[(cell.y*frontWidth)+cell.x]
		obtainedRune := rune(0)
		if len(simCell.Runes) > 0 {
			obtainedRune = simCell.Runes[0]
		}
		assert.Equalf(test, ' ', obtainedRune, "Expected dead zone cell (%d, %d) to be blanked, but it still holds %q!",
			cell.x, cell.y, obtainedRune)
		obtainedForeground, obtainedBackground, _ := simCell.Style.Decompose()
		assert.Equalf(test, tcell.ColorDefault, obtainedForeground,
			"Expected dead zone cell (%d, %d) to carry an explicit default foreground color!", cell.x, cell.y)
		assert.Equalf(test, tcell.ColorDefault, obtainedBackground,
			"Expected dead zone cell (%d, %d) to carry an explicit default background color!", cell.x, cell.y)
	}

	canvasCell := frontCells[(wideRuneRow*frontWidth)+(canvasWidth-1)]
	obtainedCanvasRune := rune(0)
	if len(canvasCell.Runes) > 0 {
		obtainedCanvasRune = canvasCell.Runes[0]
	}
	assert.Equalf(test, 'A', obtainedCanvasRune,
		"Expected the pinned canvas's last column to keep showing its own legitimate content after the dead zone reconciliation!")
}

/*
getSimulationScreenRune is a method which allows you to obtain the rune and background colour that a
tcell.SimulationScreen holds in its front buffer at the given cell, as the terminal would actually display it. A cell
holding no rune at all is reported as rune zero.

Example:

	obtainedRune, obtainedBackground := getSimulationScreenRune(simulationScreen, 3, 1)
*/
func getSimulationScreenRune(simulationScreen tcell.SimulationScreen, xLocation int,
	yLocation int) (rune, tcell.Color) {
	frontCells, frontWidth, _ := simulationScreen.GetContents()
	simCell := frontCells[(yLocation*frontWidth)+xLocation]
	obtainedRune := rune(0)
	if len(simCell.Runes) > 0 {
		obtainedRune = simCell.Runes[0]
	}
	_, obtainedBackground, _ := simCell.Style.Decompose()
	return obtainedRune, obtainedBackground
}

/*
addWideRuneTestDialog is a method which allows you to add a filled dialog layer above every other layer, with a
vertical border rune down its left hand column and blank cells elsewhere, all drawn on the given background colour.
It stands in for a modal dialog so tests can control exactly which screen cells it covers.

Example:

	dialogInstance := addWideRuneTestDialog(4, 0, 4, 3, GetRGBColor(0, 0, 255))
*/
func addWideRuneTestDialog(xLocation int, yLocation int, width int, height int,
	backgroundColor constants.ColorType) *LayerInstanceType {
	dialogInstance := AddLayer(xLocation, yLocation, width, height, 2, nil)
	dialogEntry := layerRegistry.Get(dialogInstance.GetAlias())
	dialogAttribute := types.NewAttributeEntry()
	dialogAttribute.BackgroundColor = backgroundColor
	for currentRow := 0; currentRow < height; currentRow++ {
		for currentColumn := 0; currentColumn < width; currentColumn++ {
			character := ' '
			if currentColumn == 0 {
				character = '│'
			}
			putRune(dialogEntry.CharacterMemory, currentColumn, currentRow, character, dialogAttribute, width, height)
		}
	}
	return dialogInstance
}

/*
TestGetCharacterToDraw is a test which verifies that getCharacterToDraw only replaces a double width rune with a
space when that rune's placeholder cell has been lost, and leaves every other cell's rune as it is.

Example:

	Expected Inputs:
	    Rows built from putRune with a black background:
	    "A" + '便' at column 1 with its own placeholder at column 2, in a 4 column row.
	    '便' at column 3 of a 4 column row, so it has no placeholder column.
	    '便' at column 0 whose placeholder at column 1 was overwritten with '│'.
	    '便' at column 0 whose placeholder at column 1 is still ' ' but now has a blue background.
	Expected Outputs:
	    'A' at column 0 and '便' at column 1 for the intact row, ' ' at the placeholder column 2.
	    ' ' for each of the three wide runes that lost their placeholder.
	    None of the rows passed in are modified.
*/
func TestGetCharacterToDraw(test *testing.T) {
	newRow := func() []types.CharacterEntryType {
		row := make([]types.CharacterEntryType, 4)
		for currentColumn := range row {
			row[currentColumn] = types.CharacterEntryType{Character: ' ', AttributeEntry: types.NewAttributeEntry()}
		}
		return row
	}
	attributeEntry := types.NewAttributeEntry()

	intactRow := newRow()
	putRune([][]types.CharacterEntryType{intactRow}, 0, 0, 'A', attributeEntry, 4, 1)
	putRune([][]types.CharacterEntryType{intactRow}, 1, 0, '便', attributeEntry, 4, 1)
	assert.Equal(test, 'A', getCharacterToDraw(intactRow, 0), "Expected a narrow rune to be drawn unchanged!")
	assert.Equal(test, '便', getCharacterToDraw(intactRow, 1),
		"Expected a wide rune with its own placeholder to be drawn unchanged!")
	assert.Equal(test, ' ', getCharacterToDraw(intactRow, 2), "Expected the placeholder to be drawn as a space!")

	lastColumnRow := newRow()
	putRune([][]types.CharacterEntryType{lastColumnRow}, 3, 0, '便', attributeEntry, 4, 1)
	assert.Equal(test, ' ', getCharacterToDraw(lastColumnRow, 3),
		"Expected a wide rune in the row's last column to be drawn as a space!")
	assert.Equal(test, '便', lastColumnRow[3].Character, "Expected the row passed in to be left unmodified!")

	coveredRow := newRow()
	putRune([][]types.CharacterEntryType{coveredRow}, 0, 0, '便', attributeEntry, 4, 1)
	coveredRow[1].Character = '│'
	assert.Equal(test, ' ', getCharacterToDraw(coveredRow, 0),
		"Expected a wide rune whose placeholder holds another rune to be drawn as a space!")
	assert.Equal(test, '便', coveredRow[0].Character, "Expected the row passed in to be left unmodified!")

	recolouredRow := newRow()
	putRune([][]types.CharacterEntryType{recolouredRow}, 0, 0, '便', attributeEntry, 4, 1)
	recolouredRow[1].AttributeEntry.BackgroundColor = GetRGBColor(0, 0, 255)
	assert.Equal(test, ' ', getCharacterToDraw(recolouredRow, 0),
		"Expected a wide rune whose placeholder has a different background colour to be drawn as a space!")
}

/*
TestUpdateDisplayDialogCoveringWideRunePlaceholder is a test which verifies that a dialog whose left edge covers only
the second cell of a double width rune still shows its border, with the rune's first cell drawn as a blank, and that
the rune reappears once the dialog is removed because the stored layer was never changed. In addition, the following
should be noted:

  - tcell paints a double width rune across two columns and skips the second, so before the fix the border cell was
    never drawn and the glyph appeared on top of the dialog.

Example:

	Expected Inputs:
	    A 10x3 canvas on a 10x3 simulation screen. '便' is written to the base layer at cell (3, 1), so its
	    placeholder is cell (4, 1). A 4x3 dialog at screen location (4, 0) with a blue background and a '│' border
	    down its left hand column is added above it, and UpdateDisplay runs. The dialog is then deleted and
	    UpdateDisplay runs again.
	Expected Outputs:
	    With the dialog shown, screen cell (3, 1) reads ' ' on the base layer's black background and screen cell
	    (4, 1) reads '│' on blue. The base layer still holds '便' at (3, 1). After the dialog is deleted, screen cell
	    (3, 1) reads '便' again.
*/
func TestUpdateDisplayDialogCoveringWideRunePlaceholder(test *testing.T) {
	simulationScreen, layerInstance := setupPinnedCanvasOnLargerSimulationScreen(test, 10, 3, 10, 3)
	layerEntry := layerRegistry.Get(layerInstance.GetAlias())
	baseAttribute := types.NewAttributeEntry()
	putRune(layerEntry.CharacterMemory, 3, 1, '便', baseAttribute, layerEntry.Width, layerEntry.Height)

	dialogBackground := GetRGBColor(0, 0, 255)
	dialogInstance := addWideRuneTestDialog(4, 0, 4, 3, dialogBackground)
	UpdateDisplay(true)

	obtainedLeadRune, obtainedLeadBackground := getSimulationScreenRune(simulationScreen, 3, 1)
	assert.Equal(test, ' ', obtainedLeadRune,
		"Expected the wide rune's first cell to be drawn as a blank while the dialog covers its second cell!")
	assert.Equal(test, tcell.Color(baseAttribute.BackgroundColor), obtainedLeadBackground,
		"Expected the blank to keep the wide rune's own background colour!")
	obtainedBorderRune, obtainedBorderBackground := getSimulationScreenRune(simulationScreen, 4, 1)
	assert.Equal(test, '│', obtainedBorderRune, "Expected the dialog's border to be drawn over the placeholder cell!")
	assert.Equal(test, tcell.Color(dialogBackground), obtainedBorderBackground,
		"Expected the dialog's border to carry the dialog's background colour!")
	assert.Equal(test, '便', layerEntry.CharacterMemory[1][3].Character,
		"Expected the stored layer to keep its wide rune while the dialog covers it!")

	dialogInstance.Delete()
	UpdateDisplay(true)

	obtainedRestoredRune, _ := getSimulationScreenRune(simulationScreen, 3, 1)
	assert.Equal(test, '便', obtainedRestoredRune, "Expected the wide rune to be drawn again once the dialog closes!")
}

/*
TestUpdateDisplayUncoveredWideRuneUnchanged is a test which verifies that a double width rune with nothing covering
either of its cells is drawn exactly as before, with its placeholder cell left to the rune.

Example:

	Expected Inputs:
	    A 10x3 canvas on a 10x3 simulation screen. '便' is written to the base layer at cell (3, 1) and
	    UpdateDisplay runs with no other layer present.
	Expected Outputs:
	    Screen cell (3, 1) reads '便'.
*/
func TestUpdateDisplayUncoveredWideRuneUnchanged(test *testing.T) {
	simulationScreen, layerInstance := setupPinnedCanvasOnLargerSimulationScreen(test, 10, 3, 10, 3)
	layerEntry := layerRegistry.Get(layerInstance.GetAlias())
	putRune(layerEntry.CharacterMemory, 3, 1, '便', types.NewAttributeEntry(), layerEntry.Width, layerEntry.Height)
	UpdateDisplay(true)

	obtainedRune, _ := getSimulationScreenRune(simulationScreen, 3, 1)
	assert.Equal(test, '便', obtainedRune, "Expected an uncovered wide rune to be drawn unchanged!")
}

/*
TestUpdateDisplayWideRuneInLayerLastColumn is a test which verifies that a double width rune written to a layer's last
column, where putRune has no room for its placeholder, is drawn as a blank instead of spilling past the layer. Both a
layer that spans the whole canvas and a narrower layer sitting over a differently coloured layer are checked.

Example:

	Expected Inputs:
	    A 10x3 canvas on a 10x3 simulation screen. '便' is written to the full width base layer at cell (9, 0). A
	    5x1 layer at screen location (0, 2), drawn on a blue background, gets '便' at its last column, cell (4, 0),
	    which is screen cell (4, 2). The base layer beneath screen cell (5, 2) keeps its black background.
	    UpdateDisplay then runs.
	Expected Outputs:
	    Screen cell (9, 0) reads ' '. Screen cell (4, 2) reads ' ' on blue. Screen cell (5, 2) reads ' ' on black.
	    Both layers still hold '便' at the cells it was written to.
*/
func TestUpdateDisplayWideRuneInLayerLastColumn(test *testing.T) {
	simulationScreen, layerInstance := setupPinnedCanvasOnLargerSimulationScreen(test, 10, 3, 10, 3)
	layerEntry := layerRegistry.Get(layerInstance.GetAlias())
	baseAttribute := types.NewAttributeEntry()
	putRune(layerEntry.CharacterMemory, 9, 0, '便', baseAttribute, layerEntry.Width, layerEntry.Height)

	narrowBackground := GetRGBColor(0, 0, 255)
	narrowInstance := AddLayer(0, 2, 5, 1, 2, nil)
	narrowEntry := layerRegistry.Get(narrowInstance.GetAlias())
	narrowAttribute := types.NewAttributeEntry()
	narrowAttribute.BackgroundColor = narrowBackground
	for currentColumn := 0; currentColumn < narrowEntry.Width; currentColumn++ {
		putRune(narrowEntry.CharacterMemory, currentColumn, 0, ' ', narrowAttribute, narrowEntry.Width,
			narrowEntry.Height)
	}
	putRune(narrowEntry.CharacterMemory, 4, 0, '便', narrowAttribute, narrowEntry.Width, narrowEntry.Height)
	UpdateDisplay(true)

	obtainedEdgeRune, _ := getSimulationScreenRune(simulationScreen, 9, 0)
	assert.Equal(test, ' ', obtainedEdgeRune,
		"Expected a wide rune in the canvas's last column to be drawn as a blank!")
	obtainedNarrowRune, obtainedNarrowBackground := getSimulationScreenRune(simulationScreen, 4, 2)
	assert.Equal(test, ' ', obtainedNarrowRune,
		"Expected a wide rune in a narrower layer's last column to be drawn as a blank!")
	assert.Equal(test, tcell.Color(narrowBackground), obtainedNarrowBackground,
		"Expected the blank to keep the wide rune's own background colour!")
	obtainedBeyondRune, obtainedBeyondBackground := getSimulationScreenRune(simulationScreen, 5, 2)
	assert.Equal(test, ' ', obtainedBeyondRune, "Expected the cell past the narrower layer to keep its own content!")
	assert.Equal(test, tcell.Color(baseAttribute.BackgroundColor), obtainedBeyondBackground,
		"Expected the cell past the narrower layer to keep the base layer's background colour!")
	assert.Equal(test, '便', layerEntry.CharacterMemory[0][9].Character,
		"Expected the base layer to keep its wide rune!")
	assert.Equal(test, '便', narrowEntry.CharacterMemory[0][4].Character,
		"Expected the narrower layer to keep its wide rune!")
}
