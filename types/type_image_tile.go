package types

import (
	"fmt"
	"image"
	"math"
)

/*
ImageTileSourceType is a class which allows you to share one image between every cell that shows a piece of it. A
cell refers to its source through a pointer, so the image's pixels are never copied per cell, and a backend can use
the pointer to cache whatever it builds from the image. In addition, the following should be noted:

  - The image must not be changed after the source is created, since backends may cache what they build from it.
*/
type ImageTileSourceType struct {
	Alias string
	Image image.Image
}

/*
ImageTileType is a class which allows you to describe the piece of an image a cell shows. The image is divided into a
grid of Columns by Rows equal pieces, and the cell shows the piece at Column and Row. The zero value, with no Source,
means that the cell shows no image. In addition, the following should be noted:

  - Transparency and Darkness are 0 for a piece drawn as it is. Transparency 1 makes it invisible, and Darkness 1
    makes it black, so that compositing can fade and shade a piece as it does a character's colors.

  - When IsUnderText is true, the piece is drawn beneath the cell's character, as when text with a transparent
    background lies over an image. Otherwise it is drawn over the cell, whose character and colors are then the
    block-character picture of the same piece, shown where the image is transparent.
*/
type ImageTileType struct {
	Source       *ImageTileSourceType
	Column       int
	Row          int
	Columns      int
	Rows         int
	Transparency float32
	Darkness     float32
	IsUnderText  bool
}

/*
IsPresent is a method which allows you to find out whether a cell shows a piece of an image: it has a source whose
image is not empty, a grid of at least one piece, a column and row inside that grid, and is not fully transparent.

Example:

	if characterEntry.ImageTile.IsPresent() {
		drawTile(characterEntry.ImageTile)
	}
*/
func (shared ImageTileType) IsPresent() bool {
	return shared.Source != nil && shared.Source.Image != nil && !shared.Source.Image.Bounds().Empty() &&
		shared.Columns > 0 && shared.Rows > 0 &&
		shared.Column >= 0 && shared.Column < shared.Columns && shared.Row >= 0 && shared.Row < shared.Rows &&
		shared.Transparency < 1
}

/*
GetSourceRectangle is a method which allows you to obtain the region of the source image a piece covers, in the
image's own pixel coordinates. The edges are fractional, so pieces of an image whose size is not a multiple of the
grid still meet exactly. It returns the zero rectangle for a piece that is not present.

Example:

	minimumX, minimumY, maximumX, maximumY := tile.GetSourceRectangle()
*/
func (shared ImageTileType) GetSourceRectangle() (float64, float64, float64, float64) {
	if !shared.IsPresent() {
		return 0, 0, 0, 0
	}
	bounds := shared.Source.Image.Bounds()
	pieceWidth := float64(bounds.Dx()) / float64(shared.Columns)
	pieceHeight := float64(bounds.Dy()) / float64(shared.Rows)
	return float64(bounds.Min.X) + float64(shared.Column)*pieceWidth,
		float64(bounds.Min.Y) + float64(shared.Row)*pieceHeight,
		float64(bounds.Min.X) + float64(shared.Column+1)*pieceWidth,
		float64(bounds.Min.Y) + float64(shared.Row+1)*pieceHeight
}

/*
GetSourcePixel is a method which allows you to obtain the pixel of the source image under a point of the cell. The
point is given as fractions of the cell's width and height, from 0 at the left or top edge to 1 at the right or
bottom edge. It returns an error when the piece is not present or a fraction is outside 0 to 1 or not a number. In
addition, the following should be noted:

  - The pixel returned always lies inside the piece and the image, even for a point on the right or bottom edge.

Example:

	pixelX, pixelY, err := tile.GetSourcePixel(0.5, 0.5)
*/
func (shared ImageTileType) GetSourcePixel(fractionX float64, fractionY float64) (int, int, error) {
	if !shared.IsPresent() {
		return 0, 0, fmt.Errorf("the cell shows no piece of an image")
	}
	if !(fractionX >= 0 && fractionX <= 1 && fractionY >= 0 && fractionY <= 1) {
		return 0, 0, fmt.Errorf("the point %g, %g lies outside the cell, whose fractions run from 0 to 1",
			fractionX, fractionY)
	}
	minimumX, minimumY, maximumX, maximumY := shared.GetSourceRectangle()
	bounds := shared.Source.Image.Bounds()
	return getPixelInPiece(minimumX, maximumX, fractionX, bounds.Min.X, bounds.Max.X),
		getPixelInPiece(minimumY, maximumY, fractionY, bounds.Min.Y, bounds.Max.Y), nil
}

/*
getPixelInPiece is a method which allows you to obtain, along one axis, the pixel at a fraction of a piece that runs
from minimum to maximum. The pixel is one the piece touches, so the far edge, at fraction 1, gives the piece's own last
pixel rather than the next piece's first, and it always lies inside the image, which runs from imageMinimum up to but
not including imageMaximum.

Example:

	pixelX := getPixelInPiece(8, 16, 1, 0, 64)
*/
func getPixelInPiece(minimum float64, maximum float64, fraction float64, imageMinimum int, imageMaximum int) int {
	pixel := int(math.Floor(minimum + (maximum-minimum)*fraction))
	pixel = clampToRange(pixel, int(math.Floor(minimum)), int(math.Ceil(maximum))-1)
	return clampToRange(pixel, imageMinimum, imageMaximum-1)
}

/*
clampToRange is a method which allows you to limit a value to a range, both ends included.

Example:

	pixelX := clampToRange(pixelX, 0, width-1)
*/
func clampToRange(value int, minimum int, maximum int) int {
	if value > maximum {
		return maximum
	}
	if value < minimum {
		return minimum
	}
	return value
}
