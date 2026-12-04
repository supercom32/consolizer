package consolizer

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/stringformat"
	"github.com/supercom32/consolizer/types"
	"unicode"
)

/*
connectorEntryType is a structure which defines all the attributes that a connector should have.
*/
type connectorEntryType struct {
	connectorIndex    int
	isConnectedTop    bool
	isConnectedBottom bool
	isConnectedLeft   bool
	isConnectedRight  bool
}

/*
These constants represent the various types of connectors available.
*/
const (
	horizontalConnector = 0
	verticalConnector   = 1
	upperLeftConnector  = 2
	upperRightConnector = 3
	lowerLeftConnector  = 4
	lowerRightConnector = 5
	rightTConnector     = 6
	leftTConnector      = 7
	upTConnector        = 8
	downTConnector      = 9
	crossConnector      = 10
)

/*
connectorList is an array that contains definitions of what all connectors should look like. This is used for determining when a connector character is required and which character would be suitable to connect lines with.
*/
var connectorList = []connectorEntryType{
	{
		connectorIndex:    horizontalConnector,
		isConnectedTop:    false,
		isConnectedBottom: false,
		isConnectedLeft:   true,
		isConnectedRight:  true,
	},
	{
		connectorIndex:    verticalConnector,
		isConnectedTop:    true,
		isConnectedBottom: true,
		isConnectedLeft:   false,
		isConnectedRight:  false,
	},
	{
		connectorIndex:    upperLeftConnector,
		isConnectedTop:    false,
		isConnectedBottom: true,
		isConnectedLeft:   false,
		isConnectedRight:  true,
	},
	{
		connectorIndex:    upperRightConnector,
		isConnectedTop:    false,
		isConnectedBottom: true,
		isConnectedLeft:   true,
		isConnectedRight:  false,
	},
	{
		connectorIndex:    lowerLeftConnector,
		isConnectedTop:    true,
		isConnectedBottom: false,
		isConnectedLeft:   false,
		isConnectedRight:  true,
	},
	{
		connectorIndex:    lowerRightConnector,
		isConnectedTop:    true,
		isConnectedBottom: false,
		isConnectedLeft:   true,
		isConnectedRight:  false,
	},
	{
		connectorIndex:    rightTConnector,
		isConnectedTop:    true,
		isConnectedBottom: true,
		isConnectedLeft:   false,
		isConnectedRight:  true,
	},
	{
		connectorIndex:    leftTConnector,
		isConnectedTop:    true,
		isConnectedBottom: true,
		isConnectedLeft:   true,
		isConnectedRight:  false,
	},
	{
		connectorIndex:    upTConnector,
		isConnectedTop:    true,
		isConnectedBottom: false,
		isConnectedLeft:   true,
		isConnectedRight:  true,
	},
	{
		connectorIndex:    downTConnector,
		isConnectedTop:    false,
		isConnectedBottom: true,
		isConnectedLeft:   true,
		isConnectedRight:  true,
	},
	{
		connectorIndex:    crossConnector,
		isConnectedTop:    true,
		isConnectedBottom: true,
		isConnectedLeft:   true,
		isConnectedRight:  true,
	},
}

/*
getConnectorIndexByCharacter is a method which obtains a connector index ID based on the actual connector
rune provided. This is done by comparing the provided rune with the passed in TUI style entry and determining what type
of connector it is. In addition, the following should be noted:

- If the rune specified could not be found in your TUI style entry, then -1 will be returned instead.

Example:
    index := getConnectorIndexByCharacter('│', styleEntry)
*/
func getConnectorIndexByCharacter(sourceCharacter rune, styleEntry types.TuiStyleEntryType) int {
	connectorIndex := -1
	if sourceCharacter == styleEntry.Frame.HorizontalLine {
		connectorIndex = horizontalConnector
	}
	if sourceCharacter == styleEntry.Frame.VerticalLine {
		connectorIndex = verticalConnector
	}
	if sourceCharacter == styleEntry.Frame.UpperLeftCorner {
		connectorIndex = upperLeftConnector
	}
	if sourceCharacter == styleEntry.Frame.UpperRightCorner {
		connectorIndex = upperRightConnector
	}
	if sourceCharacter == styleEntry.Frame.LowerLeftCorner {
		connectorIndex = lowerLeftConnector
	}
	if sourceCharacter == styleEntry.Frame.LowerRightCorner {
		connectorIndex = lowerRightConnector
	}
	if sourceCharacter == styleEntry.Frame.RightSideTConnector {
		connectorIndex = rightTConnector
	}
	if sourceCharacter == styleEntry.Frame.LeftSideTConnector {
		connectorIndex = leftTConnector
	}
	if sourceCharacter == styleEntry.Frame.UpSideTConnector {
		connectorIndex = upTConnector
	}
	if sourceCharacter == styleEntry.Frame.DownSideTConnector {
		connectorIndex = downTConnector
	}
	if sourceCharacter == styleEntry.Frame.CrossConnector {
		connectorIndex = crossConnector
	}
	return connectorIndex
}

/*
getConnectorIndexByConnections is a method which obtains a connector index ID based on the connections
specified. This is useful for figuring out what connector rune should be used, since you only need to specify what
existing connections are present. In addition, the following should be noted:

- If the connector described could not be determined, then -1 will be returned instead.

Example:
    index := getConnectorIndexByConnections(true, true, false, false)
*/
func getConnectorIndexByConnections(isConnectedTop bool, isConnectedBottom bool, isConnectedLeft bool, isConnectedRight bool) int {
	connectorIndex := -1
	if isConnectedTop && isConnectedBottom && isConnectedLeft && isConnectedRight {
		connectorIndex = crossConnector
	} else if isConnectedTop && isConnectedBottom == false && isConnectedLeft && isConnectedRight {
		connectorIndex = upTConnector
	} else if isConnectedTop == false && isConnectedBottom && isConnectedLeft && isConnectedRight {
		connectorIndex = downTConnector
	} else if isConnectedTop && isConnectedBottom && isConnectedLeft == false && isConnectedRight {
		connectorIndex = rightTConnector
	} else if isConnectedTop && isConnectedBottom && isConnectedLeft && isConnectedRight == false {
		connectorIndex = leftTConnector
	} else if isConnectedTop == false && isConnectedBottom == false && isConnectedLeft && isConnectedRight {
		connectorIndex = horizontalConnector
	} else if isConnectedTop && isConnectedBottom && isConnectedLeft == false && isConnectedRight == false {
		connectorIndex = verticalConnector
	} else if isConnectedTop == false && isConnectedBottom && isConnectedLeft == false && isConnectedRight {
		connectorIndex = upperLeftConnector
	} else if isConnectedTop == false && isConnectedBottom && isConnectedLeft && isConnectedRight == false {
		connectorIndex = upperRightConnector
	} else if isConnectedTop && isConnectedBottom == false && isConnectedLeft == false && isConnectedRight {
		connectorIndex = lowerLeftConnector
	} else if isConnectedTop && isConnectedBottom == false && isConnectedLeft && isConnectedRight == false {
		connectorIndex = lowerRightConnector
	}
	return connectorIndex
	}

/*
getConnectorCharacterByIndex is a method which obtains a connector character based on the connector index
and the TUI style provided. In addition, the following should be noted:

- If the connector described could not be determined, then a NullRune will be returned instead.

Example:
    char := getConnectorCharacterByIndex(horizontalConnector, styleEntry)
*/
func getConnectorCharacterByIndex(connectorIndex int, styleEntry types.TuiStyleEntryType) rune {
	characterToReturn := constants.NullRune
	if connectorIndex == horizontalConnector {
		characterToReturn = styleEntry.Frame.HorizontalLine
	}
	if connectorIndex == verticalConnector {
		characterToReturn = styleEntry.Frame.VerticalLine
	}
	if connectorIndex == upperLeftConnector {
		characterToReturn = styleEntry.Frame.UpperLeftCorner
	}
	if connectorIndex == upperRightConnector {
		characterToReturn = styleEntry.Frame.UpperRightCorner
	}
	if connectorIndex == lowerLeftConnector {
		characterToReturn = styleEntry.Frame.LowerLeftCorner
	}
	if connectorIndex == lowerRightConnector {
		characterToReturn = styleEntry.Frame.LowerRightCorner
	}
	if connectorIndex == rightTConnector {
		characterToReturn = styleEntry.Frame.RightSideTConnector
	}
	if connectorIndex == leftTConnector {
		characterToReturn = styleEntry.Frame.LeftSideTConnector
	}
	if connectorIndex == downTConnector {
		characterToReturn = styleEntry.Frame.DownSideTConnector
	}
	if connectorIndex == upTConnector {
		characterToReturn = styleEntry.Frame.UpSideTConnector
	}
	if connectorIndex == crossConnector {
		characterToReturn = styleEntry.Frame.CrossConnector
	}
	return characterToReturn
}

/*
getConnectorCharacter is a method which selects a source and target rune which will then be combined into a
new connector rune. The new connector rune will have all lines joined together. For example, if a horizontal line is
combined with a vertical line, then a cross connector will be returned. In addition, the following should be noted:

- If the two runes could not be combined together, then the source rune will be returned instead.

Example:
    combinedChar := getConnectorCharacter('─', '│', styleEntry)
*/
func getConnectorCharacter(sourceCharacter rune, targetCharacter rune, styleEntry types.TuiStyleEntryType) rune {
	connectorCharacter := sourceCharacter
	sourceCharacterIndex := getConnectorIndexByCharacter(sourceCharacter, styleEntry)
	targetCharacterIndex := getConnectorIndexByCharacter(targetCharacter, styleEntry)
	if sourceCharacterIndex != -1 && targetCharacterIndex != -1 {
		sourceConnectorEntry := connectorList[sourceCharacterIndex]
		targetConnectorEntry := connectorList[targetCharacterIndex]
		if targetConnectorEntry.isConnectedTop {
			sourceConnectorEntry.isConnectedTop = true
		}
		if targetConnectorEntry.isConnectedBottom {
			sourceConnectorEntry.isConnectedBottom = true
		}
		if targetConnectorEntry.isConnectedLeft {
			sourceConnectorEntry.isConnectedLeft = true
		}
		if targetConnectorEntry.isConnectedRight {
			sourceConnectorEntry.isConnectedRight = true
		}
		newConnectorIndex := getConnectorIndexByConnections(sourceConnectorEntry.isConnectedTop, sourceConnectorEntry.isConnectedBottom, sourceConnectorEntry.isConnectedLeft, sourceConnectorEntry.isConnectedRight)
		connectorCharacter = getConnectorCharacterByIndex(newConnectorIndex, styleEntry)
	}
	return connectorCharacter
}

/*
drawVerticalLine is a method which draws a vertical line on a text layer. This method also has the ability
to draw connectors in case the line intersects with other lines that have already been drawn. In addition, the following
should be noted:

- If the line to be drawn falls outside the area of the text layer specified, then only the visible portion will be drawn.

Example:
    drawVerticalLine(layer, style, attr, 10, 5, 10, true)
*/
func drawVerticalLine(layerEntry *types.LayerEntryType, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, height int, isConnectorsDrawn bool) {
	localAttributeEntry := types.NewAttributeEntry(&attributeEntry)
	localAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingTextForegroundColor
	localAttributeEntry.BackgroundColor = styleEntry.Window.LineDrawingTextBackgroundColor
	for currentRow := 0; currentRow < height; currentRow++ {
		if yLocation+currentRow >= 0 && xLocation >= 0 && yLocation+currentRow < layerEntry.Height && xLocation < layerEntry.Width {
			characterToDraw := constants.NullRune
			if isConnectorsDrawn && currentRow == 0 {
				characterToDraw = styleEntry.Frame.DownSideTConnector
			} else if isConnectorsDrawn && currentRow == height-1 {
				characterToDraw = styleEntry.Frame.UpSideTConnector
			} else {
				characterToDraw = styleEntry.Frame.VerticalLine
			}
			runeOnLayer := getRuneOnLayer(layerEntry, xLocation, yLocation+currentRow)
			stringToPrint := string(getConnectorCharacter(characterToDraw, runeOnLayer, styleEntry))
			if !isConnectorsDrawn { // If connectors are not drawn, set the target to empty so automatic drawing connectors does not happen
				stringToPrint = string(characterToDraw)
			}
			arrayOfRunes := stringformat.GetRunesFromString(stringToPrint)
			layer.printLayer(layerEntry, localAttributeEntry, xLocation, yLocation+currentRow, arrayOfRunes)
		}
	}
}

/*
drawHorizontalLine is a method which draws a horizontal line on a text layer. This method also has the
ability to draw connectors in case the line intersects with other lines that have already been drawn. In addition, the
following should be noted:

- If the line to be drawn falls outside the area of the text layer specified, then only the visible portion will be drawn.

Example:
    drawHorizontalLine(layer, style, attr, 10, 5, 20, true)
*/
func drawHorizontalLine(layerEntry *types.LayerEntryType, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, width int, isConnectorsDrawn bool) {
	localAttributeEntry := types.NewAttributeEntry(&attributeEntry)
	localAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingTextForegroundColor
	localAttributeEntry.BackgroundColor = styleEntry.Window.LineDrawingTextBackgroundColor
	for currentCharacter := 0; currentCharacter < width; currentCharacter++ {
		if yLocation < layerEntry.Height && xLocation+currentCharacter < layerEntry.Width {
			if yLocation < 0 || xLocation+currentCharacter < 0 || yLocation > layerEntry.Height || xLocation+currentCharacter > layerEntry.Width {
				continue
			}
			characterToDraw := constants.NullRune
			if isConnectorsDrawn && currentCharacter == 0 {
				characterToDraw = styleEntry.Frame.RightSideTConnector
			} else if isConnectorsDrawn && currentCharacter == width-1 {
				characterToDraw = styleEntry.Frame.LeftSideTConnector
			} else {
				characterToDraw = styleEntry.Frame.HorizontalLine
			}
			runeOnLayer := getRuneOnLayer(layerEntry, xLocation+currentCharacter, yLocation)
			stringToPrint := string(getConnectorCharacter(characterToDraw, runeOnLayer, styleEntry))
			if !isConnectorsDrawn {
				stringToPrint = string(characterToDraw)
			}
			arrayOfRunes := stringformat.GetRunesFromString(stringToPrint)
			layer.printLayer(layerEntry, localAttributeEntry, xLocation+currentCharacter, yLocation, arrayOfRunes)
		}
	}
}

/*
drawBorder is a method which draws a border on a given text layer. Borders differ from frames since they
are flat shaded and do not have a raised or sunken look to them. In addition, the following should be noted:

- If the border to be drawn falls outside the range of the specified layer, then only the visible portion will be drawn.

- The isInteractive option allows you to specify if the window should interact with the layer being drawn on.

Example:
    drawBorder(layer, style, attr, 5, 5, 40, 15, true)
*/
func drawBorder(layerEntry *types.LayerEntryType, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, width int, height int, isInteractive bool) {
	localAttributeEntry := types.NewAttributeEntry(&attributeEntry)
	drawFrame(layerEntry, styleEntry, localAttributeEntry, constants.FrameStyleNormal, xLocation, yLocation, width, height, isInteractive)
}

/*
drawFrameLabel is a method which draws a label for a frame. The label will be automatically enclosed by characters to
blend in with a border of a frame. In addition, the following should be noted:

- If the frame label to be drawn falls outside the range of the specified layer, then only the visible portion will be
  drawn.

Example:
    drawFrameLabel(layer, style, "System Status", 10, 5)
*/
func drawFrameLabel(layerEntry *types.LayerEntryType, styleEntry types.TuiStyleEntryType, label string, xLocation int, yLocation int) {
	attributeEntry := types.NewAttributeEntry()
	attributeEntry.ForegroundColor = styleEntry.Window.LineDrawingTextForegroundColor
	attributeEntry.BackgroundColor = styleEntry.Window.LineDrawingTextBackgroundColor
	arrayOfRunes := stringformat.GetRunesFromString(label)
	labelWidth := stringformat.GetWidthOfRunesWhenPrinted(arrayOfRunes)
	layer.printLayer(layerEntry, attributeEntry, xLocation, yLocation, []rune("[ "))
	layer.printLayer(layerEntry, attributeEntry, xLocation+2+labelWidth, yLocation, []rune(" ]"))
	attributeEntry.ForegroundColor = styleEntry.Window.LineDrawingTextLabelForegroundColor
	attributeEntry.BackgroundColor = styleEntry.Window.LineDrawingTextLabelBackgroundColor
	layer.printLayer(layerEntry, attributeEntry, xLocation+2, yLocation, arrayOfRunes)
}

/*
drawFrame is a method which draws a frame on a given text layer. Frames differ from borders since borders
are flat shaded and do not have a raised or sunken look to them. In addition, the following should be noted:

- If the frame to be drawn falls outside the range of the specified layer, then only the visible portion will be drawn.

- The isInteractive option allows you to specify if the window should interact with the layer being drawn on.

Example:
    drawFrame(layer, style, attr, constants.FrameStyleRaised, 5, 5, 40, 15, true)
*/
func drawFrame(layerEntry *types.LayerEntryType, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, frameStyle int, xLocation int, yLocation int, width int, height int, isInteractive bool) {
	localAttributeEntry := types.NewAttributeEntry(&attributeEntry)
	localAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingTextForegroundColor
	localAttributeEntry.BackgroundColor = styleEntry.Window.LineDrawingTextBackgroundColor
	for currentRow := 0; currentRow < height; currentRow++ {
		for currentCharacter := 0; currentCharacter < width; currentCharacter++ {
			if yLocation+currentRow >= 0 || xLocation+currentCharacter >= 0 ||
				yLocation+currentRow < layerEntry.Height && xLocation+currentCharacter < layerEntry.Width {
				currentAttributeEntry := types.NewAttributeEntry(&localAttributeEntry)
				characterToDraw := constants.NullRune
				if currentRow == 0 {
					if isInteractive {
						// Set cell type so the frame can be tied to mouse dragging and layer interactivity.
						currentAttributeEntry.CellType = constants.CellTypeFrameTop
					}
					if currentCharacter == 0 {
						characterToDraw = styleEntry.Frame.UpperLeftCorner
						if frameStyle == constants.FrameStyleSunken {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingSunkenColor
						} else if frameStyle == constants.FrameStyleRaised {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingRaisedColor
						}
					} else if currentCharacter == width-1 {
						characterToDraw = styleEntry.Frame.UpperRightCorner
						if frameStyle == constants.FrameStyleSunken {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingRaisedColor
						} else if frameStyle == constants.FrameStyleRaised {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingSunkenColor
						}
					} else {
						characterToDraw = styleEntry.Frame.HorizontalLine
						if frameStyle == constants.FrameStyleSunken {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingSunkenColor
						} else if frameStyle == constants.FrameStyleRaised {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingRaisedColor
						}
					}
				} else if currentRow == height-1 {
					if isInteractive {
						// Reset cell attribute if it was set to something layer interactive.
						currentAttributeEntry.CellType = 0
					}
					if currentCharacter == 0 {
						characterToDraw = styleEntry.Frame.LowerLeftCorner
						if frameStyle == constants.FrameStyleSunken {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingSunkenColor
						} else if frameStyle == constants.FrameStyleRaised {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingRaisedColor
						}
					} else if currentCharacter == width-1 {
						characterToDraw = styleEntry.Frame.LowerRightCorner
						if frameStyle == constants.FrameStyleSunken {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingRaisedColor
						} else if frameStyle == constants.FrameStyleRaised {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingSunkenColor
						}
					} else {
						characterToDraw = styleEntry.Frame.HorizontalLine
						if frameStyle == constants.FrameStyleSunken {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingRaisedColor
						} else if frameStyle == constants.FrameStyleRaised {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingSunkenColor
						}
					}
				} else {
					if currentCharacter == 0 {
						characterToDraw = styleEntry.Frame.VerticalLine
						if frameStyle == constants.FrameStyleSunken {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingSunkenColor
						} else if frameStyle == constants.FrameStyleRaised {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingRaisedColor
						}
					}
					if currentCharacter == width-1 {
						characterToDraw = styleEntry.Frame.VerticalLine
						if frameStyle == constants.FrameStyleSunken {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingRaisedColor
						} else if frameStyle == constants.FrameStyleRaised {
							currentAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingSunkenColor
						}
					}
				}
				if characterToDraw != constants.NullRune {
					runeOnLayer := getRuneOnLayer(layerEntry, xLocation+currentCharacter, yLocation+currentRow)
					stringToPrint := string(getConnectorCharacter(characterToDraw, runeOnLayer, styleEntry))
					arrayOfRunes := stringformat.GetRunesFromString(stringToPrint)
					printLayer(layerEntry, currentAttributeEntry, xLocation+currentCharacter, yLocation+currentRow, arrayOfRunes)
				}
			}
		}
	}
}

/*
drawWindow is a method which draws a window on a given text layer. Windows differ from borders since the
entire area the window surrounds gets filled with a solid background color. In addition, the following should be noted:

- If the window to be drawn falls outside the range of the specified layer, then only the visible portion will be drawn.

- The isInteractive option allows you to specify if the window should interact with the layer being drawn on.

Example:
    drawWindow(layer, style, attr, 10, 5, 50, 20, true)
*/
func drawWindow(layerEntry *types.LayerEntryType, styleEntry types.TuiStyleEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, width int, height int, isInteractive bool) {
	localAttributeEntry := types.NewAttributeEntry(&attributeEntry)
	localAttributeEntry.ForegroundColor = styleEntry.Window.LineDrawingTextForegroundColor
	localAttributeEntry.BackgroundColor = styleEntry.Window.LineDrawingTextBackgroundColor
	if styleEntry.Frame.IsSquareFont {
		drawShadow(layerEntry, localAttributeEntry, xLocation+1, yLocation+1, width, height, 0.5)
	} else {
		drawShadow(layerEntry, localAttributeEntry, xLocation+2, yLocation+1, width, height, 0.5)
	}
	fillArea(layerEntry, localAttributeEntry, " ", xLocation, yLocation, width, height, constants.NullCellControlLocation)
	drawBorder(layerEntry, styleEntry, localAttributeEntry, xLocation, yLocation, width, height, isInteractive)
	if styleEntry.Window.IsHeaderDrawn {
		drawHorizontalLine(layerEntry, styleEntry, localAttributeEntry, xLocation, yLocation+2, width, true)
	}
	if styleEntry.Window.IsFooterDrawn {
		drawHorizontalLine(layerEntry, styleEntry, localAttributeEntry, xLocation, yLocation+height-3, width, true)
	}
}

/*
drawShadow is a method which draws shadows on a given text layer. Shadows are simply transparent areas
which darken whatever text layers are underneath it by a specified degree. In addition, the following should be noted:

- The alpha value can range from 0.0 (no shadow) to 1.0 (totally black).

- If the shadow is drawn over a non-null (non-empty) character, it applies an in-layer shadow effect (i.e., darkens the
  existing character).

- If the shadow is drawn over an empty area, it keeps the current behavior (drawing the solid shadow color).

Example:
    drawShadow(layer, attr, 12, 6, 50, 20, 0.5)
*/
func drawShadow(layerEntry *types.LayerEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, width int, height int, alphaValue float32) {
	localAttributeEntry := types.NewAttributeEntry(&attributeEntry)
	localAttributeEntry.ForegroundAlphaValue = alphaValue
	localAttributeEntry.BackgroundAlphaValue = alphaValue
	localAttributeEntry.CellType = constants.CellTypeShadow
	// For empty areas, use the current behavior (null runes with transform values)
	// For non-empty cells, darken the existing content
	for currentRow := 0; currentRow < height; currentRow++ {
		for currentColumn := 0; currentColumn < width; currentColumn++ {
			x := xLocation + currentColumn
			y := yLocation + currentRow

			// Check if coordinates are within layer bounds
			if y >= 0 && y < layerEntry.Height && x >= 0 && x < layerEntry.Width {
				// Get the current cell
				cell := &layerEntry.CharacterMemory[y][x]

				// If the cell contains a non-null character, darken it instead of replacing
				if cell.Character != 0 && cell.Character != constants.NullRune {
					// Create a copy of the current cell's attributes
					cellAttr := types.NewAttributeEntry(&cell.AttributeEntry)

					// Darken the foreground and background colors
					cellAttr.ForegroundColor = GetDarkenedColor(cellAttr.ForegroundColor, alphaValue)
					cellAttr.BackgroundColor = GetDarkenedColor(cellAttr.BackgroundColor, alphaValue)
					cellAttr.CellType = constants.CellTypeShadow
					// Update the cell with darkened colors but keep the original character
					cell.AttributeEntry = cellAttr
				} else {
					// For empty cells, use the standard shadow approach (null rune with transform values)
					shadowAttr := types.NewAttributeEntry(&localAttributeEntry)
					layer.printLayer(layerEntry, shadowAttr, x, y, []rune{0})
				}
			}
		}
	}
}

/*
getControlFillCharacter is a method which allows you to resolve the character a control's style asks to fill its empty
cells with. A printable rune that occupies a single column is returned as is, while 0 and any other rune, such as a
control character, a rune with no width of its own such as a combining mark, or a wide rune that could not fit in a
single empty cell, resolves to a space.

Example:

	fillCharacter := getControlFillCharacter(styleEntry.TextField.FillCharacter)
*/
func getControlFillCharacter(fillCharacter rune) rune {
	if fillCharacter != 0 && unicode.IsPrint(fillCharacter) && !stringformat.IsRuneZeroWidth(fillCharacter) &&
		stringformat.GetWidthOfRuneWhenPrinted(fillCharacter) == 1 {
		return fillCharacter
	}
	return ' '
}

/*
getControlFillForegroundColor is a method which allows you to resolve the foreground colour a control's fill characters
are drawn in. The style's fill foreground colour is returned when its flag says it was set, and the control's normal
foreground colour is returned otherwise, so a style that never sets a fill colour draws its fill exactly as its text.

Example:

	color := getControlFillForegroundColor(s.ForegroundColor, s.FillForegroundColor, s.IsFillForegroundColorSet)
*/
func getControlFillForegroundColor(foregroundColor constants.ColorType, fillForegroundColor constants.ColorType, isFillForegroundColorSet bool) constants.ColorType {
	if isFillForegroundColorSet {
		return fillForegroundColor
	}
	return foregroundColor
}

/*
fillArea is a method which fills an area of a given text layer with characters of your choice. If you wish
to fill the area with repeating text, simply provide the string you wish to repeat. In addition, the following should be
noted:

- If the area to fill falls outside the range of the specified layer, then only the visible portion will be filled.

Example:
    fillArea(layer, attr, "*", 0, 0, 80, 24, 0)
*/
func fillArea(layerEntry *types.LayerEntryType, attributeEntry types.AttributeEntryType, fillCharacters string, xLocation int, yLocation int, width int, height int, startingControlLocation int) {
	currentFillCharacterIndex := 0
	arrayOfRunes := stringformat.GetRunesFromString(fillCharacters)
	for currentRow := 0; currentRow < height; currentRow++ {
		// We make the cell location equal to the current location being printed.
		attributeEntry.CellControlLocation = startingControlLocation + currentRow
		for currentCharacter := 0; currentCharacter < width; currentCharacter++ {
			if yLocation >= 0 && yLocation < layerEntry.Height && xLocation+currentCharacter >= 0 && xLocation+currentCharacter < layerEntry.Width {
				if len(arrayOfRunes) == 0 {
					putRune(layerEntry.CharacterMemory, xLocation+currentCharacter, yLocation+currentRow, 0, attributeEntry, layerEntry.Width, layerEntry.Height)
				} else {
					putRune(layerEntry.CharacterMemory, xLocation+currentCharacter, yLocation+currentRow, arrayOfRunes[currentFillCharacterIndex], attributeEntry, layerEntry.Width, layerEntry.Height)
					// Double HotspotWidth characters advance by 2 spaces. But what happens to characters between? GetLayer lost?
					if stringformat.IsRuneCharacterWide(arrayOfRunes[currentFillCharacterIndex]) {
						currentCharacter++
					}
				}
				currentFillCharacterIndex++
				if currentFillCharacterIndex >= len(arrayOfRunes) {
					currentFillCharacterIndex = 0
				}
			}
		}
	}
}

/*
fillAreaWithControlAlias is a method which allows you to mark an area of a given text layer, starting at the given
column and row and spanning the given width and height, with a control alias and cell type, so that the area responds
to the mouse as that control without any characters being drawn. Cells of the area that fall outside the layer are
skipped.

Example:

	fillAreaWithControlAlias(layer, constants.CellTypeButton, "btnSubmit", 10, 5, 10, 1, 0)
*/
func fillAreaWithControlAlias(layerEntry *types.LayerEntryType, cellType int, cellControlAlias string, xLocation int, yLocation int, width int, height int, startingControlLocation int) {
	characterMemory := layerEntry.CharacterMemory
	for currentRow := 0; currentRow < height; currentRow++ {
		cellYLocation := yLocation + currentRow
		for currentColumn := 0; currentColumn < width; currentColumn++ {
			cellXLocation := xLocation + currentColumn
			if cellYLocation >= 0 && cellYLocation < layerEntry.Height && cellXLocation >= 0 && cellXLocation < layerEntry.Width {
				characterMemory[cellYLocation][cellXLocation].AttributeEntry.CellType = cellType
				characterMemory[cellYLocation][cellXLocation].AttributeEntry.CellControlAlias = cellControlAlias
			}
		}
	}
}

/*
fillLayer is a method which fills an entire layer with characters of your choice. If you wish to fill the
layer with repeating text, simply provide the string you wish to repeat.

Example:
    fillLayer(layer, attr, " ")
*/
func fillLayer(layerEntry *types.LayerEntryType, attributeEntry types.AttributeEntryType, fillCharacters string) {
	fillArea(layerEntry, attributeEntry, fillCharacters, 0, 0, layerEntry.Width, layerEntry.Height, constants.NullCellControlLocation)
}

/*
GetDarkenedCharacterEntry is a method which obtains a character entry that has been darkened uniformly by a specific
alpha value. This is useful for applying shadow effects to existing character data. In addition, the following should be
noted:

- The alpha value can range from 0.0 (totally dark) to 1.0 (no difference).

Example:
    darkEntry := GetDarkenedCharacterEntry(entry, 0.5)
*/
func GetDarkenedCharacterEntry(characterEntry *types.CharacterEntryType, alphaValue float32) types.CharacterEntryType {
	var newCharacterEntry = types.NewCharacterEntry(characterEntry)
	foregroundColor := newCharacterEntry.AttributeEntry.ForegroundColor
	backgroundColor := newCharacterEntry.AttributeEntry.BackgroundColor
	newCharacterEntry.AttributeEntry.ForegroundColor = GetDarkenedColor(foregroundColor, alphaValue)
	newCharacterEntry.AttributeEntry.BackgroundColor = GetDarkenedColor(backgroundColor, alphaValue)
	return newCharacterEntry
}

/*
GetDarkenedColor is a method which obtains a color that has been darkened uniformly by a specific amount. In addition,
the following should be noted:

- The percent change can range from 0.0 (totally dark) to 1.0 (no difference).

- If you pass in a percent change of less than 0.0 or greater than 1.0, a panic will be generated to fail as fast as
  possible.

Example:
    darkColor := GetDarkenedColor(constants.ColorWhite, 0.5)
*/
func GetDarkenedColor(color constants.ColorType, percentChange float32) constants.ColorType {
	var redColorIndex int32
	var greenColorIndex int32
	var blueColorIndex int32
	if percentChange < 0 || percentChange > 1 {
		safeSttyPanic(fmt.Sprintf("The specified brightness percent value of '%f' is invalid!", percentChange))
	}
	redColorIndex, greenColorIndex, blueColorIndex = GetRGBColorComponents(color)
	redColorIndex = int32(float32(redColorIndex) * percentChange)
	greenColorIndex = int32(float32(greenColorIndex) * percentChange)
	blueColorIndex = int32(float32(blueColorIndex) * percentChange)
	newColor := tcell.NewRGBColor(redColorIndex, greenColorIndex, blueColorIndex)
	return constants.ColorType(newColor)
}
