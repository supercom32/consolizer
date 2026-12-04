package consolizer

import (
	"sync"
)

/*
mouseMemoryType is a structure which holds information about the current mouse state including position, button status,
and wheel state.
*/
type mouseMemoryType struct {
	sync.Mutex
	xLocation     int
	yLocation     int
	buttonPressed uint
	wheelState    string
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
	mouseButtonsChanged.Broadcast()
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
