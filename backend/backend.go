package backend

import "github.com/supercom32/consolizer/types"

/*
Backend is a type which represents a display and input source for consolizer. consolizer composes its layers into
cells, writes them with SetCell, publishes them with Show, and reads input with PollEvent. Every implementation must
follow these rules, which the conformance suite in backend/conformance checks:

  - PollEvent blocks until an event is available, and returns an InterruptEvent promptly after PostInterrupt is
    called from any goroutine.

  - SetCell, Show, and Fini may be called from any goroutine, but never at the same time as one another; consolizer
    serializes them. PollEvent and PostInterrupt may be called at any time, including during Fini.

  - Cells written by SetCell become visible only on Show, and Show publishes the whole frame at once.

  - A backend never calls back into consolizer.

  - Writes outside Size are ignored. A wide rune followed by its placeholder cell is drawn once, across two columns.

  - Fini can be called more than once, and every method after it is a harmless no-op. PollEvent then returns an
    InterruptEvent.

  - KeyEvent keystrokes follow the key-name contract recorded from tcell.

  - MouseEvent SubCellX and SubCellY are the pointer's pixel offset inside the cell, or -1 when the backend cannot
    know it.
*/
type Backend interface {
	/*
	   Init is a method which allows you to prepare the backend for drawing and input, such as opening the terminal or
	   the window. An error is returned, and nothing is left to clean up, if the display cannot be opened.

	   Example:

	   	err := display.Init()
	*/
	Init() error

	/*
	   Fini is a method which allows you to release the display and restore whatever state the backend changed, such as
	   the terminal's modes. It can be called more than once, and every later call to any method does nothing.

	   Example:

	   	display.Fini()
	*/
	Fini()

	/*
	   Size is a method which allows you to obtain the current size of the display in cells. It can be larger than the
	   area consolizer draws, in which case consolizer blanks the rest.

	   Example:

	   	columns, rows := display.Size()
	*/
	Size() (columns int, rows int)

	/*
	   SetCell is a method which allows you to write one cell of the next frame: the rune to draw, and its colors and
	   styles. A write outside Size is ignored.

	   Example:

	   	display.SetCell(0, 0, 'A', attributeEntry)
	*/
	SetCell(column int, row int, character rune, attribute types.AttributeEntryType)

	/*
	   Show is a method which allows you to publish every cell written since the last Show, all at once. When
	   isForcedSync is true, the whole display is redrawn even if the backend believes it is already up to date.

	   Example:

	   	display.Show(false)
	*/
	Show(isForcedSync bool)

	/*
	   PollEvent is a method which allows you to wait for and obtain the next input event. After Fini it returns an
	   InterruptEvent at once.

	   Example:

	   	event := display.PollEvent()
	*/
	PollEvent() Event

	/*
	   PostInterrupt is a method which allows you to make a PollEvent call that is waiting, or the next one if none is,
	   return an InterruptEvent. It can be called from any goroutine.

	   Example:

	   	display.PostInterrupt()
	*/
	PostInterrupt()

	/*
	   Capabilities is a method which allows you to find out which optional features the backend draws.

	   Example:

	   	capabilities := display.Capabilities()
	*/
	Capabilities() CapabilitiesType
}

/*
CapabilitiesType is a type which represents the optional features a backend draws. A feature that is not supported is
ignored, not emulated: for example, a cell marked as blinking is drawn without blinking.
*/
type CapabilitiesType struct {
	IsTrueColor          bool
	IsBlinkSupported     bool
	IsItalicSupported    bool
	IsPixelTileSupported bool
}

/*
PixelTileBackend is a type which represents a backend that can draw pieces of images in cells, in pixels. consolizer
uses it only when the backend also reports IsPixelTileSupported; every other backend draws the block-character
picture consolizer composes for the same cells. Its implementations must follow these rules:

  - SetCell clears the cell's piece, and SetCellImageTile, called after SetCell for the same cell, sets one. Like
    SetCell, it is ignored outside Size, takes effect at the next Show, and is never called at the same time as
    SetCell or Show.

  - A tile that is not present, as types.ImageTileType.IsPresent reports, clears the cell's piece.

  - The image a tile's source holds is never changed, so a backend may cache what it builds from it, keyed by the
    source's pointer.
*/
type PixelTileBackend interface {
	Backend

	/*
	   SetCellImageTile is a method which allows you to set the piece of an image a cell of the next frame shows.

	   Example:

	   	display.SetCellImageTile(0, 0, characterEntry.ImageTile)
	*/
	SetCellImageTile(column int, row int, tile types.ImageTileType)

	/*
	   GetCellPixelSize is a method which allows you to obtain the size of one cell in the backend's own pixels, the
	   unit of MouseEvent's SubCellX and SubCellY.

	   Example:

	   	cellWidth, cellHeight := display.GetCellPixelSize()
	*/
	GetCellPixelSize() (width int, height int)
}

/*
GetPixelTileBackend is a method which allows you to obtain a backend as a PixelTileBackend, and whether it draws
pixel tiles: it implements the interface and reports IsPixelTileSupported.

Example:

	if tileBackend, isSupported := backend.GetPixelTileBackend(display); isSupported {
		tileBackend.SetCellImageTile(0, 0, tile)
	}
*/
func GetPixelTileBackend(display Backend) (PixelTileBackend, bool) {
	if display == nil {
		return nil, false
	}
	tileBackend, isImplemented := display.(PixelTileBackend)
	if !isImplemented || !display.Capabilities().IsPixelTileSupported {
		return nil, false
	}
	return tileBackend, true
}
