package types

import (
	"image"
	"math"
	"testing"
)

/*
newTestTile is a method which allows you to obtain a tile of an empty RGBA image with the given bounds, divided into a
grid of the given size, at the given piece.

Example:

	tile := newTestTile(image.Rect(0, 0, 10, 7), 3, 2, 1, 0)
*/
func newTestTile(bounds image.Rectangle, columns int, rows int, column int, row int) ImageTileType {
	return ImageTileType{Source: &ImageTileSourceType{Alias: "test", Image: image.NewRGBA(bounds)}, Column: column,
		Row: row, Columns: columns, Rows: rows}
}

/*
TestImageTileIsPresent is a test which allows you to verify which tiles count as showing a piece of an image.

Example:

	Expected inputs and outputs:
	    a tile of a 10x7 image at piece 2, 1 of a 3x2 grid -> present
	    the zero tile, a nil image, an empty image, a 0x2 grid, piece 3 of 3 columns, row -1 -> not present
	    transparency 0.99 -> present; transparency 1 -> not present
*/
func TestImageTileIsPresent(test *testing.T) {
	bounds := image.Rect(0, 0, 10, 7)
	transparentTile := newTestTile(bounds, 3, 2, 0, 0)
	transparentTile.Transparency = 1
	almostTransparentTile := newTestTile(bounds, 3, 2, 0, 0)
	almostTransparentTile.Transparency = 0.99
	cases := []struct {
		name      string
		tile      ImageTileType
		isPresent bool
	}{
		{"the last piece", newTestTile(bounds, 3, 2, 2, 1), true},
		{"the zero tile", ImageTileType{}, false},
		{"a nil image", ImageTileType{Source: &ImageTileSourceType{}, Columns: 1, Rows: 1}, false},
		{"an empty image", newTestTile(image.Rect(0, 0, 0, 5), 1, 1, 0, 0), false},
		{"a grid with no columns", newTestTile(bounds, 0, 2, 0, 0), false},
		{"a column past the grid", newTestTile(bounds, 3, 2, 3, 0), false},
		{"a negative row", newTestTile(bounds, 3, 2, 0, -1), false},
		{"almost transparent", almostTransparentTile, true},
		{"fully transparent", transparentTile, false},
	}
	for _, currentCase := range cases {
		if isPresent := currentCase.tile.IsPresent(); isPresent != currentCase.isPresent {
			test.Errorf("%s: IsPresent is %v, expected %v", currentCase.name, isPresent, currentCase.isPresent)
		}
	}
}

/*
TestImageTileSourceRectangle is a test which allows you to verify that pieces divide an image evenly, with fractional
edges where the size is not a multiple of the grid, and that neighbouring pieces meet exactly.

Example:

	Expected inputs and outputs:
	    a 10x7 image at (5, 3), 3x2 grid, piece 1, 1 -> 8.333, 6.5 to 11.667, 10
	    every piece's right edge -> equal to the next piece's left edge; the last ends at the image's edge
	    a tile that is not present -> the zero rectangle
*/
func TestImageTileSourceRectangle(test *testing.T) {
	bounds := image.Rect(5, 3, 15, 10)
	minimumX, minimumY, maximumX, maximumY := newTestTile(bounds, 3, 2, 1, 1).GetSourceRectangle()
	expected := [4]float64{5 + 10.0/3, 3 + 3.5, 5 + 20.0/3, 10}
	for index, value := range [4]float64{minimumX, minimumY, maximumX, maximumY} {
		if math.Abs(value-expected[index]) > 1e-9 {
			test.Errorf("piece 1, 1 covers %v, %v to %v, %v, expected %v", minimumX, minimumY, maximumX, maximumY,
				expected)
			break
		}
	}
	for column := 0; column < 3; column++ {
		_, _, rightEdge, _ := newTestTile(bounds, 3, 2, column, 0).GetSourceRectangle()
		if column == 2 {
			if rightEdge != float64(bounds.Max.X) {
				test.Errorf("the last piece ends at %v, expected the image's edge %d", rightEdge, bounds.Max.X)
			}
			continue
		}
		nextLeftEdge, _, _, _ := newTestTile(bounds, 3, 2, column+1, 0).GetSourceRectangle()
		if rightEdge != nextLeftEdge {
			test.Errorf("piece %d ends at %v but piece %d starts at %v", column, rightEdge, column+1, nextLeftEdge)
		}
	}
	if minimumX, minimumY, maximumX, maximumY := (ImageTileType{}).GetSourceRectangle(); minimumX != 0 ||
		minimumY != 0 || maximumX != 0 || maximumY != 0 {
		test.Errorf("a tile that is not present covers %v, %v to %v, %v, expected nothing", minimumX, minimumY,
			maximumX, maximumY)
	}
}

/*
TestImageTileSourcePixel is a test which allows you to verify which source pixel lies under a point of a cell, that it
always lies inside the image, and that invalid points and absent tiles are refused.

Example:

	Expected inputs and outputs:
	    a 64x64 image, 8x4 grid, piece 1, 1 (pixels 8 to 15, 16 to 31):
	        fractions 0, 0 -> 8, 16; 0.5, 0.5 -> 12, 24; 1, 1 -> 15, 31
	    the last piece at fractions 1, 1 -> 63, 63, inside the image
	    a 2x2 image, 8x4 grid, piece 7, 3 at fractions 1, 1 -> 1, 1
	    fractions -0.1, 1.1 or NaN -> an error; a tile that is not present -> an error
*/
func TestImageTileSourcePixel(test *testing.T) {
	bounds := image.Rect(0, 0, 64, 64)
	cases := []struct {
		name                 string
		tile                 ImageTileType
		fractionX, fractionY float64
		pixelX, pixelY       int
	}{
		{"the top left corner", newTestTile(bounds, 8, 4, 1, 1), 0, 0, 8, 16},
		{"the centre", newTestTile(bounds, 8, 4, 1, 1), 0.5, 0.5, 12, 24},
		{"the bottom right corner", newTestTile(bounds, 8, 4, 1, 1), 1, 1, 15, 31},
		{"the image's last pixel", newTestTile(bounds, 8, 4, 7, 3), 1, 1, 63, 63},
		{"an image smaller than its grid", newTestTile(image.Rect(0, 0, 2, 2), 8, 4, 7, 3), 1, 1, 1, 1},
	}
	for _, currentCase := range cases {
		pixelX, pixelY, err := currentCase.tile.GetSourcePixel(currentCase.fractionX, currentCase.fractionY)
		if err != nil || pixelX != currentCase.pixelX || pixelY != currentCase.pixelY {
			test.Errorf("%s: got %d, %d (error %v), expected %d, %d", currentCase.name, pixelX, pixelY, err,
				currentCase.pixelX, currentCase.pixelY)
		}
	}
	tile := newTestTile(bounds, 8, 4, 1, 1)
	for _, fractions := range [][2]float64{{-0.1, 0.5}, {0.5, 1.1}, {math.NaN(), 0.5}, {0.5, math.Inf(1)}} {
		if _, _, err := tile.GetSourcePixel(fractions[0], fractions[1]); err == nil {
			test.Errorf("the point %v was accepted, expected an error", fractions)
		}
	}
	if _, _, err := (ImageTileType{}).GetSourcePixel(0.5, 0.5); err == nil {
		test.Error("a tile that is not present gave a pixel, expected an error")
	}
}
