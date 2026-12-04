package consolizer

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/backend/memorybackend"
	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/types"
)

/*
loadTestPixelImage is a method which allows you to load a gradient image of the given size in pixels under an alias,
unloading it when the test ends. Every pixel is opaque except those in the leftmost transparentColumns columns, which
are fully transparent.

Example:

	loadTestPixelImage(test, "gradient", 64, 64, 0)
*/
func loadTestPixelImage(test testing.TB, imageAlias string, width int, height int, transparentColumns int) {
	test.Helper()
	gradient := image.NewNRGBA(image.Rect(0, 0, width, height))
	for yLocation := 0; yLocation < height; yLocation++ {
		for xLocation := 0; xLocation < width; xLocation++ {
			alpha := uint8(255)
			if xLocation < transparentColumns {
				alpha = 0
			}
			gradient.SetNRGBA(xLocation, yLocation, color.NRGBA{R: uint8(xLocation * 255 / width),
				G: uint8(yLocation * 255 / height), B: 128, A: alpha})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, gradient); err != nil {
		test.Fatalf("could not encode the test image: %v", err)
	}
	if err := LoadBase64Image(base64.StdEncoding.EncodeToString(encoded.Bytes()), imageAlias); err != nil {
		test.Fatalf("could not load the test image: %v", err)
	}
	test.Cleanup(func() { UnloadImage(imageAlias) })
}

/*
startPixelTileSession is a method which allows you to start a test session on a memory backend that reports pixel
tiles as supported, or not, and obtain the backend.

Example:

	display := startPixelTileSession(test, 30, 12, true)
*/
func startPixelTileSession(test testing.TB, width int, height int, isTileSupported bool) *memorybackend.BackendType {
	test.Helper()
	display := initializeTestSession(test, width, height)
	display.SetCapabilities(backend.CapabilitiesType{IsTrueColor: true, IsBlinkSupported: true,
		IsItalicSupported: true, IsPixelTileSupported: isTileSupported})
	return display
}

/*
newTestPixelImageStyle is a method which allows you to obtain an image style with a fixed random seed, so that two
draws with it give the same picture.

Example:

	style := newTestPixelImageStyle(constants.ImageStyleHalfBlock)
*/
func newTestPixelImageStyle(drawingStyle constants.ImageStyle) types.ImageStyleEntryType {
	style := types.NewImageStyleEntry()
	style.DrawingStyle = drawingStyle
	style.RandomSeed = 1
	return style
}

/*
getShownTiles is a method which allows you to obtain, from the frame a memory backend last showed, every cell that
shows a piece of an image, keyed by its column and row.

Example:

	tiles := getShownTiles(display)
*/
func getShownTiles(display *memorybackend.BackendType) map[image.Point]types.ImageTileType {
	frame := display.GetFrame()
	tiles := map[image.Point]types.ImageTileType{}
	for row := range frame.Cells {
		for column, cell := range frame.Cells[row] {
			if cell.ImageTile.IsPresent() {
				tiles[image.Pt(column, row)] = cell.ImageTile
			}
		}
	}
	return tiles
}

/*
assertTilesCover is a method which allows you to check that exactly the cells of a rectangle of the screen show pieces
of an image, each showing the piece for its place: an image drawn with its top left corner at origin, in a grid of the
given size, gives the cell at origin plus column and row the piece at that column and row.

Example:

	assertTilesCover(test, "visible", display, image.Rect(2, 1, 10, 5), image.Pt(2, 1), 8, 4)
*/
func assertTilesCover(test *testing.T, context string, display *memorybackend.BackendType, covered image.Rectangle,
	origin image.Point, columns int, rows int) map[image.Point]types.ImageTileType {
	test.Helper()
	tiles := getShownTiles(display)
	for location, tile := range tiles {
		if !location.In(covered) {
			test.Errorf("%s: cell %v shows piece %d, %d, but only %v should show pieces", context, location,
				tile.Column, tile.Row, covered)
			continue
		}
		expected := location.Sub(origin)
		if tile.Column != expected.X || tile.Row != expected.Y || tile.Columns != columns || tile.Rows != rows {
			test.Errorf("%s: cell %v shows piece %d, %d of %dx%d, expected %d, %d of %dx%d", context, location,
				tile.Column, tile.Row, tile.Columns, tile.Rows, expected.X, expected.Y, columns, rows)
		}
	}
	for row := covered.Min.Y; row < covered.Max.Y; row++ {
		for column := covered.Min.X; column < covered.Max.X; column++ {
			if _, isShown := tiles[image.Pt(column, row)]; !isShown {
				test.Errorf("%s: cell %d, %d shows no piece of the image", context, column, row)
			}
		}
	}
	return tiles
}

/*
TestDrawPixelImageMatchesDrawImage is a test which allows you to verify the fallback: DrawPixelImage gives exactly the
characters and attributes DrawImage gives for the same image and style, on the memory backend with and without pixel
tile support and on the tcell backend, so a terminal shows the same screen.

Example:

	Expected inputs and outputs:
	    a 40x24 gradient drawn at 2, 1 as 12x6 cells in half block, full block, accurate and fast block elements,
	    characters and braille:
	        memory backend without tiles -> identical frames, and no cell shows a piece
	        memory backend with tiles -> identical characters and attributes, and every drawn cell shows its piece
	        tcell simulation screen -> identical screen contents
*/
func TestDrawPixelImageMatchesDrawImage(test *testing.T) {
	drawingStyles := map[string]constants.ImageStyle{"half block": constants.ImageStyleHalfBlock,
		"full block": constants.ImageStyleFullBlock, "accurate block elements": constants.ImageStyleBlockElementsAccurate,
		"fast block elements": constants.ImageStyleBlockElementsFast, "characters": constants.ImageStyleCharacters,
		"braille": constants.ImageStyleBraille}
	for styleName, drawingStyle := range drawingStyles {
		for _, isTileSupported := range []bool{false, true} {
			test.Run(styleName, func(test *testing.T) {
				display := startPixelTileSession(test, 30, 10, isTileSupported)
				loadTestPixelImage(test, "gradient", 40, 24, 0)
				style := newTestPixelImageStyle(drawingStyle)
				layer := AddLayer(0, 0, 30, 10, 1, nil)
				if err := layer.DrawImage("gradient", style, 2, 1, 12, 6, 0); err != nil {
					test.Fatalf("DrawImage failed: %v", err)
				}
				UpdateDisplay(true)
				expected := display.GetFrame()
				layer.Clear()
				if err := layer.DrawPixelImage("gradient", style, 2, 1, 12, 6, 0); err != nil {
					test.Fatalf("DrawPixelImage failed: %v", err)
				}
				UpdateDisplay(true)
				actual := display.GetFrame()
				for row := range expected.Cells {
					for column, expectedCell := range expected.Cells[row] {
						actualCell := actual.Cells[row][column]
						if actualCell.Character != expectedCell.Character ||
							actualCell.Attribute != expectedCell.Attribute {
							test.Fatalf("tiles %v: cell %d, %d differs: %q %+v, expected %q %+v", isTileSupported,
								column, row, actualCell.Character, actualCell.Attribute, expectedCell.Character,
								expectedCell.Attribute)
						}
					}
				}
				if tiles := getShownTiles(display); isTileSupported && len(tiles) == 0 {
					test.Error("no cell shows a piece of the image on a backend that draws pixel tiles")
				} else if !isTileSupported && len(tiles) != 0 {
					test.Errorf("%d cells show pieces on a backend that does not draw pixel tiles", len(tiles))
				}
			})
		}
		test.Run(styleName+" on tcell", func(test *testing.T) {
			initializeTestSession(test, 30, 10)
			stopEventGoroutines()
			simulationScreen := tcell.NewSimulationScreen("")
			installSimulationBackend(test, simulationScreen, 30, 10)
			loadTestPixelImage(test, "gradient", 40, 24, 0)
			style := newTestPixelImageStyle(drawingStyle)
			layer := AddLayer(0, 0, 30, 10, 1, nil)
			if err := layer.DrawImage("gradient", style, 2, 1, 12, 6, 0); err != nil {
				test.Fatalf("DrawImage failed: %v", err)
			}
			UpdateDisplay(true)
			expected, _, _ := simulationScreen.GetContents()
			expected = append([]tcell.SimCell(nil), expected...)
			layer.Clear()
			if err := layer.DrawPixelImage("gradient", style, 2, 1, 12, 6, 0); err != nil {
				test.Fatalf("DrawPixelImage failed: %v", err)
			}
			UpdateDisplay(true)
			actual, _, _ := simulationScreen.GetContents()
			for index := range expected {
				if !bytes.Equal(actual[index].Bytes, expected[index].Bytes) ||
					actual[index].Style != expected[index].Style {
					test.Fatalf("screen cell %d differs: %q %v, expected %q %v", index, actual[index].Bytes,
						actual[index].Style, expected[index].Bytes, expected[index].Style)
				}
			}
		})
	}
}

/*
TestDrawPixelImageErrors is a test which allows you to verify that DrawPixelImage refuses images it cannot draw in
pixels, and leaves the layer unchanged.

Example:

	Expected inputs and outputs:
	    a file that does not exist -> an error
	    an image loaded pre-rendered, with no pixel data -> an error naming the image, and no cell shows a piece
*/
func TestDrawPixelImageErrors(test *testing.T) {
	display := startPixelTileSession(test, 20, 6, true)
	layer := AddLayer(0, 0, 20, 6, 1, nil)
	style := newTestPixelImageStyle(constants.ImageStyleHalfBlock)
	if err := layer.DrawPixelImage("no-such-image.png", style, 0, 0, 4, 2, 0); err == nil {
		test.Error("DrawPixelImage of a missing file succeeded, expected an error")
	}
	addImage("pre-rendered", types.ImageEntryType{LayerEntry: types.NewLayerEntry("", "", 4, 2)})
	test.Cleanup(func() { UnloadImage("pre-rendered") })
	if err := layer.DrawPixelImage("pre-rendered", style, 0, 0, 4, 2, 0); err == nil {
		test.Error("DrawPixelImage of an image with no pixel data succeeded, expected an error")
	}
	UpdateDisplay(true)
	if tiles := getShownTiles(display); len(tiles) != 0 {
		test.Errorf("%d cells show pieces after the failed draws, expected none", len(tiles))
	}
}

/*
TestPixelImageTilesFollowCompositing is a test which allows you to verify that pieces of an image behave as the
characters of their cells do when layers are composed: covered, hidden, moved, clipped, faded, shaded and overwritten.

Example:

	Expected inputs and outputs (a 30x12 screen; a 64x64 image drawn as 8x4 cells at 2, 1 on a layer at 0, 0):
	    nothing over it -> cells 2..9, 1..4 show pieces 0..7, 0..3 of an 8x4 grid
	    a window layer over 6..11, 2..7 -> only the uncovered cells show pieces
	    a layer over the whole image, or the image's layer hidden -> no cell shows a piece
	    the image's 8x4 layer moved to -3, 10 -> cells 0..4, 10..11 show pieces 3..7, 0..1
	    drawn in a child layer that overhangs its parent -> only the cells inside the parent show pieces
	    text printed over cells 3..5, 2 -> those cells show no piece
	    text with a transparent background above cell 4, 3 -> the piece is kept, drawn under the text
	    the image's layer at alpha 0.5 over another -> pieces with transparency 0.5
	    a shadow at alpha 0.5 over cell 5, 2 -> the piece is kept and darkened, darkness between 0 and 1
	    an image whose left quarter is transparent -> those cells show no piece and keep what lay beneath
*/
func TestPixelImageTilesFollowCompositing(test *testing.T) {
	style := newTestPixelImageStyle(constants.ImageStyleHalfBlock)
	imageRectangle := image.Rect(2, 1, 10, 5)
	drawImage := func(test *testing.T, layer *LayerInstanceType, xLocation int, yLocation int) {
		test.Helper()
		if err := layer.DrawPixelImage("gradient", style, xLocation, yLocation, 8, 4, 0); err != nil {
			test.Fatalf("DrawPixelImage failed: %v", err)
		}
	}
	setUp := func(test *testing.T) (*memorybackend.BackendType, *LayerInstanceType) {
		display := startPixelTileSession(test, 30, 12, true)
		loadTestPixelImage(test, "gradient", 64, 64, 0)
		layer := AddLayer(0, 0, 30, 12, 1, nil)
		drawImage(test, layer, 2, 1)
		return display, layer
	}
	test.Run("visible", func(test *testing.T) {
		display, _ := setUp(test)
		UpdateDisplay(true)
		tiles := assertTilesCover(test, "visible", display, imageRectangle, image.Pt(2, 1), 8, 4)
		for _, tile := range tiles {
			if tile.Transparency != 0 || tile.Darkness != 0 || tile.IsUnderText || tile.Source.Alias != "gradient" {
				test.Fatalf("a piece is drawn with %+v, expected the gradient as it is", tile)
			}
		}
	})
	test.Run("partly covered by a window", func(test *testing.T) {
		display, _ := setUp(test)
		window := AddLayer(6, 2, 6, 6, 2, nil)
		window.FillLayer(" ")
		UpdateDisplay(true)
		tiles := getShownTiles(display)
		windowRectangle := image.Rect(6, 2, 12, 8)
		for row := imageRectangle.Min.Y; row < imageRectangle.Max.Y; row++ {
			for column := imageRectangle.Min.X; column < imageRectangle.Max.X; column++ {
				location := image.Pt(column, row)
				_, isShown := tiles[location]
				if isCovered := location.In(windowRectangle); isShown == isCovered {
					test.Errorf("cell %v: shows a piece %v, covered by the window %v", location, isShown, isCovered)
				}
			}
		}
	})
	test.Run("fully hidden", func(test *testing.T) {
		display, layer := setUp(test)
		cover := AddLayer(0, 0, 30, 12, 2, nil)
		cover.FillLayer(" ")
		UpdateDisplay(true)
		if tiles := getShownTiles(display); len(tiles) != 0 {
			test.Errorf("%d cells show pieces under a covering layer, expected none", len(tiles))
		}
		cover.Delete()
		layer.SetIsVisible(false)
		UpdateDisplay(true)
		if tiles := getShownTiles(display); len(tiles) != 0 {
			test.Errorf("%d cells show pieces of a hidden layer, expected none", len(tiles))
		}
	})
	test.Run("moved partly off-screen", func(test *testing.T) {
		display := startPixelTileSession(test, 30, 12, true)
		loadTestPixelImage(test, "gradient", 64, 64, 0)
		layer := AddLayer(0, 0, 8, 4, 1, nil)
		drawImage(test, layer, 0, 0)
		layer.MoveLayerByAbsoluteValue(-3, 10)
		UpdateDisplay(true)
		assertTilesCover(test, "moved", display, image.Rect(0, 10, 5, 12), image.Pt(-3, 10), 8, 4)
	})
	test.Run("clipped by its parent", func(test *testing.T) {
		display := startPixelTileSession(test, 30, 12, true)
		loadTestPixelImage(test, "gradient", 64, 64, 0)
		parent := AddLayer(5, 5, 10, 5, 1, nil)
		child := AddLayer(4, 2, 8, 4, 2, parent)
		drawImage(test, child, 0, 0)
		UpdateDisplay(true)
		tiles := getShownTiles(display)
		if len(tiles) == 0 {
			test.Fatal("no cell of the child layer shows a piece")
		}
		parentRectangle := image.Rect(5, 5, 15, 10)
		var origin image.Point
		for location, tile := range tiles {
			origin = location.Sub(image.Pt(tile.Column, tile.Row))
			break
		}
		childRectangle := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(8, 4))}
		expected := childRectangle.Intersect(parentRectangle)
		if expected == childRectangle {
			test.Fatalf("the child layer at %v does not overhang its parent %v, so nothing is clipped", origin,
				parentRectangle)
		}
		assertTilesCover(test, "clipped", display, expected, origin, 8, 4)
	})
	test.Run("text printed over it", func(test *testing.T) {
		display, layer := setUp(test)
		layer.Locate(3, 2)
		layer.Print("abc")
		UpdateDisplay(true)
		tiles := getShownTiles(display)
		for column := 3; column < 6; column++ {
			if tile, isShown := tiles[image.Pt(column, 2)]; isShown {
				test.Errorf("cell %d, 2 still shows piece %d, %d after text was printed over it", column, tile.Column,
					tile.Row)
			}
		}
		if _, isShown := tiles[image.Pt(6, 2)]; !isShown {
			test.Error("cell 6, 2, next to the text, lost its piece")
		}
	})
	test.Run("text with a transparent background above it", func(test *testing.T) {
		display, _ := setUp(test)
		label := AddLayer(0, 0, 30, 12, 2, nil)
		labelEntry := layerRegistry.Get(label.layerAlias)
		for row := range labelEntry.CharacterMemory {
			for column := range labelEntry.CharacterMemory[row] {
				labelEntry.CharacterMemory[row][column].Character = constants.NullRune
			}
		}
		attribute := types.NewAttributeEntry()
		attribute.ForegroundColor = GetRGBColor(255, 255, 255)
		attribute.IsBackgroundTransparent = true
		putRune(labelEntry.CharacterMemory, 4, 3, 'X', attribute, labelEntry.Width, labelEntry.Height)
		UpdateDisplay(true)
		tiles := getShownTiles(display)
		if tile, isShown := tiles[image.Pt(4, 3)]; !isShown || !tile.IsUnderText || tile.Column != 2 || tile.Row != 2 {
			test.Errorf("cell 4, 3 under the text shows %+v (shown %v), expected piece 2, 2 under the text", tile,
				isShown)
		}
		if character := display.GetFrame().Cells[3][4].Character; character != 'X' {
			test.Errorf("cell 4, 3 shows %q, expected the text X", character)
		}
		if tile := tiles[image.Pt(5, 3)]; tile.IsUnderText {
			test.Error("cell 5, 3, with no text over it, has its piece drawn under text")
		}
	})
	test.Run("faded", func(test *testing.T) {
		display := startPixelTileSession(test, 30, 12, true)
		loadTestPixelImage(test, "gradient", 64, 64, 0)
		base := AddLayer(0, 0, 30, 12, 1, nil)
		base.FillLayer(" ")
		layer := AddLayer(0, 0, 30, 12, 2, nil)
		drawImage(test, layer, 2, 1)
		layer.SetAlphaValue(0.5)
		UpdateDisplay(true)
		tiles := assertTilesCover(test, "faded", display, imageRectangle, image.Pt(2, 1), 8, 4)
		for location, tile := range tiles {
			if math.Abs(float64(tile.Transparency)-0.5) > 1e-6 {
				test.Fatalf("cell %v has transparency %v, expected 0.5", location, tile.Transparency)
			}
		}
	})
	test.Run("shaded", func(test *testing.T) {
		display, _ := setUp(test)
		shadowLayer := AddLayer(0, 0, 30, 12, 2, nil)
		shadowEntry := layerRegistry.Get(shadowLayer.layerAlias)
		for row := range shadowEntry.CharacterMemory {
			for column := range shadowEntry.CharacterMemory[row] {
				shadowEntry.CharacterMemory[row][column].Character = constants.NullRune
			}
		}
		shadowLayer.DrawShadow(5, 2, 1, 1, 0.5)
		UpdateDisplay(true)
		tiles := getShownTiles(display)
		tile, isShown := tiles[image.Pt(5, 2)]
		if !isShown || !(tile.Darkness > 0 && tile.Darkness < 1) {
			test.Errorf("cell 5, 2 under the shadow shows %+v (shown %v), expected a darkened piece", tile, isShown)
		}
		if neighbour := tiles[image.Pt(6, 2)]; neighbour.Darkness != 0 {
			test.Errorf("cell 6, 2, outside the shadow, has darkness %v", neighbour.Darkness)
		}
	})
	test.Run("transparent pixels", func(test *testing.T) {
		display := startPixelTileSession(test, 30, 12, true)
		loadTestPixelImage(test, "gradient", 64, 64, 16)
		layer := AddLayer(0, 0, 30, 12, 1, nil)
		layer.Locate(0, 1)
		layer.Print("abcdefghij")
		drawImage(test, layer, 0, 1)
		UpdateDisplay(true)
		tiles := getShownTiles(display)
		frame := display.GetFrame()
		for column := 0; column < 2; column++ {
			if _, isShown := tiles[image.Pt(column, 1)]; isShown {
				test.Errorf("cell %d, 1, under transparent pixels, shows a piece", column)
			}
			if character := frame.Cells[1][column].Character; character != rune('a'+column) {
				test.Errorf("cell %d, 1, under transparent pixels, shows %q, expected the text beneath", column,
					character)
			}
		}
		assertTilesCover(test, "transparent pixels", display, image.Rect(2, 1, 8, 5), image.Pt(0, 1), 8, 4)
	})
}

/*
injectPointer is a method which allows you to give consolizer a left button press and release at a cell, with the
given position inside the cell, and wait until it has handled them.

Example:

	injectPointer(test, display, 3, 2, 5, 9)
*/
func injectPointer(test *testing.T, display *memorybackend.BackendType, column int, row int, subCellX int,
	subCellY int) {
	test.Helper()
	for _, buttons := range []backend.ButtonMask{backend.Button1, backend.ButtonNone} {
		display.InjectEvent(backend.MouseEvent{Column: column, Row: row, SubCellX: subCellX, SubCellY: subCellY,
			Buttons: buttons})
	}
	expectedX, expectedY := subCellX, subCellY
	if subCellX < 0 || subCellY < 0 {
		expectedX, expectedY = -1, -1
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		xLocation, yLocation, button, _ := GetMouseStatus()
		currentX, currentY := GetMouseSubCellLocation()
		if xLocation == column && yLocation == row && button == 0 && currentX == expectedX && currentY == expectedY {
			return
		}
		if time.Now().After(deadline) {
			test.Fatalf("the pointer at %d, %d (inside %d, %d) was not handled", column, row, subCellX, subCellY)
		}
		time.Sleep(time.Millisecond)
	}
}

/*
TestGetImagePixelUnderMouse is a test which allows you to verify which source pixel lies under the pointer, with and
without the position inside the cell, after the image moves, and where nothing or something else covers it.

Example:

	Expected inputs and outputs (a 64x64 image drawn as 8x4 cells at 2, 1, so a cell covers 8x16 pixels):
	    pointer at cell 3, 2, at 5, 9 in an 8x16 cell -> "gradient", 13, 25
	    the same with no position inside the cell -> the centre, 12, 24
	    the same with pixel tiles unsupported -> the centre, 12, 24
	    a click on cell 3, 2 through the tcell backend -> no position inside the cell, and the centre, 12, 24
	    cells of 16x32 pixels, pointer at 15, 31 in cell 3, 2 -> 15, 31
	    the layer moved 3 cells right, pointer at cell 6, 2, at 5, 9 -> 13, 25
	    pointer at cell 20, 2, off the image -> nothing; a window over cell 6, 2 -> nothing
	    before any mouse event -> GetMouseSubCellLocation gives -1, -1
*/
func TestGetImagePixelUnderMouse(test *testing.T) {
	setUp := func(test *testing.T, isTileSupported bool) (*memorybackend.BackendType, *LayerInstanceType) {
		display := startPixelTileSession(test, 30, 12, isTileSupported)
		loadTestPixelImage(test, "gradient", 64, 64, 0)
		layer := AddLayer(0, 0, 30, 12, 1, nil)
		if err := layer.DrawPixelImage("gradient", newTestPixelImageStyle(constants.ImageStyleHalfBlock), 2, 1, 8, 4,
			0); err != nil {
			test.Fatalf("DrawPixelImage failed: %v", err)
		}
		UpdateDisplay(true)
		return display, layer
	}
	assertPixel := func(test *testing.T, context string, expectedX int, expectedY int) {
		test.Helper()
		imageAlias, pixelX, pixelY, isFound := GetImagePixelUnderMouse()
		if !isFound || imageAlias != "gradient" || pixelX != expectedX || pixelY != expectedY {
			test.Errorf("%s: got %q %d, %d (found %v), expected \"gradient\" %d, %d", context, imageAlias, pixelX,
				pixelY, isFound, expectedX, expectedY)
		}
	}
	assertNothing := func(test *testing.T, context string) {
		test.Helper()
		if imageAlias, pixelX, pixelY, isFound := GetImagePixelUnderMouse(); isFound {
			test.Errorf("%s: got %q %d, %d, expected no image", context, imageAlias, pixelX, pixelY)
		}
	}
	test.Run("with tiles", func(test *testing.T) {
		display, layer := setUp(test, true)
		if subCellX, subCellY := GetMouseSubCellLocation(); subCellX != -1 || subCellY != -1 {
			test.Errorf("before any mouse event the position in the cell is %d, %d, expected -1, -1", subCellX,
				subCellY)
		}
		injectPointer(test, display, 3, 2, 5, 9)
		assertPixel(test, "inside the cell", 13, 25)
		injectPointer(test, display, 3, 2, -1, -1)
		assertPixel(test, "with no position inside the cell", 12, 24)
		if err := display.SetCellPixelSize(16, 32); err != nil {
			test.Fatalf("SetCellPixelSize failed: %v", err)
		}
		injectPointer(test, display, 3, 2, 15, 31)
		assertPixel(test, "at the far corner of a 16x32 cell", 15, 31)
		if err := display.SetCellPixelSize(8, 16); err != nil {
			test.Fatalf("SetCellPixelSize failed: %v", err)
		}
		injectPointer(test, display, 20, 2, 5, 9)
		assertNothing(test, "off the image")
		layer.MoveLayerByAbsoluteValue(3, 0)
		UpdateDisplay(true)
		injectPointer(test, display, 6, 2, 5, 9)
		assertPixel(test, "after moving the layer", 13, 25)
		window := AddLayer(5, 1, 4, 3, 2, nil)
		window.FillLayer(" ")
		UpdateDisplay(true)
		injectPointer(test, display, 6, 2, 5, 9)
		assertNothing(test, "under a window")
	})
	test.Run("without tiles", func(test *testing.T) {
		display, _ := setUp(test, false)
		injectPointer(test, display, 3, 2, 5, 9)
		assertPixel(test, "a backend that does not draw tiles", 12, 24)
	})
	test.Run("on tcell", func(test *testing.T) {
		setUp(test, false)
		simulationScreen := startInputSimulation(test)
		if _, isSupported := backend.GetPixelTileBackend(commonResource.backend); isSupported {
			test.Fatal("the tcell backend reports that it draws pixel tiles")
		}
		clickAt(simulationScreen, 3, 2)
		if subCellX, subCellY := GetMouseSubCellLocation(); subCellX != -1 || subCellY != -1 {
			test.Errorf("tcell reported the position %d, %d inside the cell, expected -1, -1", subCellX, subCellY)
		}
		assertPixel(test, "the tcell backend", 12, 24)
	})
}

/*
TestDrawPixelImageSharesPixels is a test which allows you to verify that pieces refer to the loaded image instead of
copying it: every cell shares the image entry's one source, which holds the loaded pixels, and drawing an image in
pixels allocates no more than drawing it as characters, at any size.

Example:

	Expected inputs and outputs:
	    a 64x64 image drawn as 8x4 cells -> all 32 cells' sources are the image entry's TileSource, whose Image is the
	        entry's ImageData
	    allocations per DrawPixelImage at 8x4 and 24x12 cells -> no more than per DrawImage at the same size
*/
func TestDrawPixelImageSharesPixels(test *testing.T) {
	display := startPixelTileSession(test, 30, 12, true)
	loadTestPixelImage(test, "gradient", 64, 64, 0)
	layer := AddLayer(0, 0, 30, 12, 1, nil)
	style := newTestPixelImageStyle(constants.ImageStyleHalfBlock)
	if err := layer.DrawPixelImage("gradient", style, 0, 0, 8, 4, 0); err != nil {
		test.Fatalf("DrawPixelImage failed: %v", err)
	}
	UpdateDisplay(true)
	imageEntry := getImage("gradient")
	tiles := getShownTiles(display)
	if len(tiles) != 32 {
		test.Fatalf("%d cells show pieces, expected 32", len(tiles))
	}
	for location, tile := range tiles {
		if tile.Source != imageEntry.TileSource || tile.Source.Image != imageEntry.ImageData {
			test.Fatalf("cell %v refers to a source other than the loaded image's", location)
		}
	}
	for _, size := range []image.Point{{8, 4}, {24, 12}} {
		drawCharacters := func() {
			if err := layer.DrawImage("gradient", style, 0, 0, size.X, size.Y, 0); err != nil {
				test.Fatalf("DrawImage failed: %v", err)
			}
		}
		drawPixels := func() {
			if err := layer.DrawPixelImage("gradient", style, 0, 0, size.X, size.Y, 0); err != nil {
				test.Fatalf("DrawPixelImage failed: %v", err)
			}
		}
		drawCharacters()
		drawPixels()
		characterAllocations := testing.AllocsPerRun(20, drawCharacters)
		pixelAllocations := testing.AllocsPerRun(20, drawPixels)
		test.Logf("%dx%d cells: DrawImage %.0f allocations, DrawPixelImage %.0f", size.X, size.Y,
			characterAllocations, pixelAllocations)
		if pixelAllocations > characterAllocations {
			test.Errorf("%dx%d cells: DrawPixelImage made %.0f allocations, more than DrawImage's %.0f", size.X,
				size.Y, pixelAllocations, characterAllocations)
		}
	}
}

/*
BenchmarkDrawPixelImage is a test which allows you to measure drawing a loaded 64x64 image as 24x12 cells in
pixels, reporting its allocations.

Example:

	go test -run '^$' -bench BenchmarkDrawPixelImage -benchmem
*/
func BenchmarkDrawPixelImage(benchmark *testing.B) {
	startPixelTileSession(benchmark, 30, 12, true)
	loadTestPixelImage(benchmark, "gradient", 64, 64, 0)
	layer := AddLayer(0, 0, 30, 12, 1, nil)
	style := newTestPixelImageStyle(constants.ImageStyleHalfBlock)
	benchmark.ReportAllocs()
	benchmark.ResetTimer()
	for iteration := 0; iteration < benchmark.N; iteration++ {
		if err := layer.DrawPixelImage("gradient", style, 0, 0, 24, 12, 0); err != nil {
			benchmark.Fatalf("DrawPixelImage failed: %v", err)
		}
	}
}
