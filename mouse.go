package consolizer

import (
	"math"
	"sync"

	"github.com/supercom32/consolizer/backend"
)

/*
mouseMemoryType is a structure which holds information about the current mouse state including position, button status,
and wheel state.
*/
type mouseMemoryType struct {
	sync.Mutex
	xLocation      int
	yLocation      int
	buttonPressed  uint
	wheelState     string
	subCellX       int
	subCellY       int
	isSubCellKnown bool
}

/*
MouseMemory is a variable which acts as the global instance for managing the current mouse state.
*/
var MouseMemory mouseMemoryType

/*
PreviousMouseMemory is a variable which acts as the global instance for managing the previous mouse state.
*/
var PreviousMouseMemory mouseMemoryType

/*
mouseButtonsChanged is a variable which wakes WaitForClickRelease whenever the pressed mouse buttons are set. It uses
the lock of MouseMemory, which guards the state it signals.
*/
var mouseButtonsChanged = sync.NewCond(&MouseMemory.Mutex)

/*
ClearMouseMemory is a method which resets both the current and previous mouse memory states to their default values. In
addition, the following should be noted:

- The default x and y locations are set to -1 (off-screen).

- The default button pressed state is 0 (no buttons pressed).

- The default wheel state is an empty string (no wheel movement).

Example:

	ClearMouseMemory()
*/
func ClearMouseMemory() {
	MouseMemory.Lock()
	defer func() {
		MouseMemory.Unlock()
	}()
	MouseMemory.xLocation = -1
	MouseMemory.yLocation = -1
	MouseMemory.buttonPressed = 0
	MouseMemory.wheelState = ""
	MouseMemory.isSubCellKnown = false
	mouseButtonsChanged.Broadcast()
	PreviousMouseMemory.Lock()
	defer func() {
		PreviousMouseMemory.Unlock()
	}()
	PreviousMouseMemory.xLocation = -1
	PreviousMouseMemory.yLocation = -1
	PreviousMouseMemory.buttonPressed = 0
	PreviousMouseMemory.wheelState = ""
}

/*
SetMouseStatus is a method which updates the current mouse status while preserving the previous state. In addition, the
following should be noted:

- The previous mouse state is updated with the current state before changing.

- The current mouse state is updated with the provided parameters.

- This method is thread-safe as it uses mutex locks to prevent race conditions.

Example:

	SetMouseStatus(10, 5, 1, "Up")
*/
func SetMouseStatus(xLocation int, yLocation int, buttonPressed uint, wheelState string) {
	setMouseStatusWithSubCell(xLocation, yLocation, -1, -1, buttonPressed, wheelState)
}

/*
setMouseStatusWithSubCell is a method which allows you to update the current mouse status, as SetMouseStatus does, and
also record where in its cell the pointer is, in the backend's pixels. A negative offset records that the position
within the cell is unknown, as in a terminal.

Example:

	setMouseStatusWithSubCell(10, 5, 3, 7, 1, "")
*/
func setMouseStatusWithSubCell(xLocation int, yLocation int, subCellX int, subCellY int, buttonPressed uint, wheelState string) {
	PreviousMouseMemory.Lock()
	defer func() {
		PreviousMouseMemory.Unlock()
	}()
	PreviousMouseMemory.xLocation = MouseMemory.xLocation
	PreviousMouseMemory.yLocation = MouseMemory.yLocation
	PreviousMouseMemory.buttonPressed = MouseMemory.buttonPressed
	PreviousMouseMemory.wheelState = MouseMemory.wheelState
	MouseMemory.Lock()
	defer func() {
		MouseMemory.Unlock()
	}()
	MouseMemory.xLocation = xLocation
	MouseMemory.yLocation = yLocation
	MouseMemory.buttonPressed = buttonPressed
	MouseMemory.wheelState = wheelState
	MouseMemory.isSubCellKnown = subCellX >= 0 && subCellY >= 0
	MouseMemory.subCellX, MouseMemory.subCellY = subCellX, subCellY
	mouseButtonsChanged.Broadcast()
}

/*
GetMouseSubCellLocation is a method which allows you to obtain where in its cell the pointer was at the latest mouse
event, as a pixel offset from the cell's top left corner in the backend's own pixels. It returns -1, -1 when the
backend cannot know it, as in a terminal, and before any mouse event.

Example:

	subCellX, subCellY := GetMouseSubCellLocation()
*/
func GetMouseSubCellLocation() (int, int) {
	MouseMemory.Lock()
	defer MouseMemory.Unlock()
	if !MouseMemory.isSubCellKnown {
		return -1, -1
	}
	return MouseMemory.subCellX, MouseMemory.subCellY
}

/*
GetImagePixelUnderMouse is a method which allows you to obtain the alias of the image drawn in pixels under the
pointer, and the pixel of that image under it, for things like clickable maps. It returns false when the cell under
the pointer shows no piece of an image drawn with DrawPixelImage. In addition, the following should be noted:

  - With a backend that reports where in a cell the pointer is and draws pixel tiles, the pixel is the one drawn
    under the pointer. Otherwise, as in a terminal, it is the pixel at the centre of the cell.

  - The cell is looked up on the latest composed screen, so the image must be visible there: a window covering it
    makes the cell the window's.

Example:

	imageAlias, pixelX, pixelY, isFound := GetImagePixelUnderMouse()
*/
func GetImagePixelUnderMouse() (string, int, int, bool) {
	xLocation, yLocation, _, _ := GetMouseStatus()
	subCellX, subCellY := GetMouseSubCellLocation()
	commonResource.displayUpdate.RLock()
	display := commonResource.backend
	commonResource.displayUpdate.RUnlock()
	tile := getCellInformationUnderMouseCursor(xLocation, yLocation).ImageTile
	if !tile.IsPresent() {
		return "", 0, 0, false
	}
	fractionX, fractionY := 0.5, 0.5
	if tileBackend, isSupported := backend.GetPixelTileBackend(display); isSupported && subCellX >= 0 {
		if cellWidth, cellHeight := tileBackend.GetCellPixelSize(); cellWidth > 0 && cellHeight > 0 {
			fractionX = math.Min(1, (float64(subCellX)+0.5)/float64(cellWidth))
			fractionY = math.Min(1, (float64(subCellY)+0.5)/float64(cellHeight))
		}
	}
	pixelX, pixelY, err := tile.GetSourcePixel(fractionX, fractionY)
	if err != nil {
		return "", 0, 0, false
	}
	return tile.Source.Alias, pixelX, pixelY, true
}

/*
GetMouseStatus is a method which retrieves the current mouse status including position, button state, and wheel state.
In addition, the following should be noted:

- This method is thread-safe as it uses mutex locks to prevent race conditions.

Example:

	mouseX, mouseY, button, wheel := GetMouseStatus()
*/
func GetMouseStatus() (int, int, uint, string) {
	MouseMemory.Lock()
	defer func() {
		MouseMemory.Unlock()
	}()
	return MouseMemory.xLocation, MouseMemory.yLocation, MouseMemory.buttonPressed,
		MouseMemory.wheelState
}

/*
GetPreviousMouseStatus is a method which retrieves the previous mouse status before the most recent update. In
addition, the following should be noted:

- This method is thread-safe as it uses mutex locks to prevent race conditions.

Example:

	oldX, oldY, oldButton, oldWheel := GetPreviousMouseStatus()
*/
func GetPreviousMouseStatus() (int, int, uint, string) {
	MouseMemory.Lock()
	defer func() {
		MouseMemory.Unlock()
	}()
	return PreviousMouseMemory.xLocation, PreviousMouseMemory.yLocation,
		PreviousMouseMemory.buttonPressed, PreviousMouseMemory.wheelState
}

/*
WaitForClickRelease is a method which allows you to pause execution until the user releases every mouse button. It
returns at once when no button is pressed, and otherwise sleeps until the mouse state reports that none is. This is
useful for drag and drop operations. In addition, the following should be noted:

  - It must not be called on consolizer's event goroutine, such as from a callback run while an event is handled,
    because that goroutine is the one that records the release.

  - A call waiting when the session ends keeps waiting until ClearMouseMemory or SetMouseStatus reports that no
    button is pressed.

Example:

	WaitForClickRelease()
*/
func WaitForClickRelease() {
	MouseMemory.Lock()
	defer MouseMemory.Unlock()
	for MouseMemory.buttonPressed != 0 {
		mouseButtonsChanged.Wait()
	}
}

/*
IsMouseInBoundingBox is a method which checks if the current mouse position is within a specified rectangular area. In
addition, the following should be noted:

- The bounding box is defined by its top-left corner (xLocation, yLocation) and its dimensions (width, height).

- This is useful for detecting mouse hover or click events on UI elements.

Example:

	if IsMouseInBoundingBox(0, 0, 10, 10) {
	    fmt.Println("Mouse is in box")
	}
*/
func IsMouseInBoundingBox(xLocation int, yLocation int, width int, height int) bool {
	mouseXLocation, mouseYLocation, _, _ := GetMouseStatus()
	if mouseXLocation >= xLocation && mouseXLocation <= xLocation+width {
		if mouseYLocation >= yLocation && mouseYLocation <= yLocation+height {
			return true
		}
	}
	return false
}

/*
GetLayerUnderMouseCursor is a method which retrieves the instance of the layer under the current mouse cursor position.
In addition, the following should be noted:

  - We create a new instance of the layer so the user can interact with it.

  - This is a new instance, so any changes to the instance itself will not be reflected in the original layer system.

  - Methods called on this instance will affect the original layer.

  - The shared screen snapshot is copied out under a read lock before use, so a concurrent UpdateDisplay call on
    another goroutine can never be observed mid-write.

Example:

	layer := GetLayerUnderMouseCursor()
*/
func GetLayerUnderMouseCursor() *LayerInstanceType {
	defer lockUIState()()
	mouseX, mouseY, _, _ := GetMouseStatus()
	if mouseX < 0 || mouseX >= commonResource.terminalWidth || mouseY < 0 || mouseY >= commonResource.terminalHeight {
		return nil
	}
	commonResource.displayUpdate.RLock()
	screenLayerEntry := commonResource.screenLayer
	commonResource.displayUpdate.RUnlock()
	layerAlias := screenLayerEntry.CharacterMemory[mouseY][mouseX].LayerAlias
	if layerAlias == "" {
		return nil
	}
	layerEntry, isFound := layerRegistry.Lookup(layerAlias)
	if !isFound {
		return nil
	}
	// We create a new instance of the layer so the user can interact with it.
	// Note that this is a new instance, so any changes to the instance itself
	// will not be reflected in the original layer system. However, methods
	// called on this instance will affect the original layer.
	layerInstance := &LayerInstanceType{
		layerAlias:  layerEntry.LayerAlias,
		parentAlias: layerEntry.ParentAlias,
	}
	return layerInstance
}
