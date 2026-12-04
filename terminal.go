package consolizer

import (
	"errors"
	"fmt"
	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/backend/tcellbackend"
	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/stringformat"
	"github.com/supercom32/consolizer/types"
	"math/rand"
	"os"
	"runtime"
	"sync"
	"time"
)

const (
	OS_WINDOWS = 1
	OS_LINUX   = 2
	OS_MAC     = 3
	OS_OTHER   = 4
)

/*
defaultValueType is a structure which holds common information about the current terminal session that needs to be
shared.
*/
type defaultValueType struct {
	// backend draws the composed cells and supplies input. It is nil when no session is running.
	backend           backend.Backend
	terminalWidth     int
	terminalHeight    int
	isAutoSizeEnabled bool
	// screenLayer is the last composited frame. It is only ever replaced, under displayUpdate, and its character
	// memory is never modified in place once published. Readers rely on this: they copy screenLayer under a read
	// lock and then read its cells without the lock, which is only safe because those cells can never change.
	screenLayer             types.LayerEntryType
	debugDirectory          string
	displayUpdate           sync.RWMutex
	updateDisplayChannel    chan bool
	eventGoroutines         sync.WaitGroup
	eventGoroutinesStopOnce sync.Once
	// eventGoroutinesSignalOnce guards the single close of updateDisplayChannel, which can come from
	// stopEventGoroutines or from restoreTerminalAfterFatalError, so that a second signal never closes it twice.
	eventGoroutinesSignalOnce sync.Once
	// isTerminated is set once RestoreTerminalSettings has torn the screen down, and is only ever read or written
	// while holding displayUpdate. Every function that touches the screen checks it first so that a caller who
	// keeps drawing after shutdown (or from a goroutine RestoreTerminalSettings has no way to know about) gets a
	// harmless no-op instead of racing tcell's own teardown, which frees its internal buffers without a lock.
	isTerminated bool
}

/*
commonResource is a variable which holds shared data that is accessed by this package.
*/
var commonResource defaultValueType

/*
GetVersion is a method which allows you to obtain the current version of the consolizer library.

Example:

	version := GetVersion()
*/
func GetVersion() string {
	return "1"
}

/*
InitializeTerminal is a method which allows you to initialize consolizer for the first time, drawing in the terminal
the program is running in. This method must be called first before any operations take place. The parameters width
and height represent the display size of the terminal instance you wish to create. It is InitializeWithBackend with
the tcell backend. In addition, the following should be noted:

  - If you pass in a negative value for either width or height, or a value of zero while the physical terminal size
    cannot be detected, a panic will be generated to fail as fast as possible.

  - If the terminal cannot be opened, the error is printed and the program exits with status 1.

  - Passing zero for both width and height enables auto size mode, where the logical drawing area starts at the
    detected physical terminal size and is re-synchronized to match it on every later resize.

  - Passing explicit nonzero values pins the logical drawing area to that fixed size for the life of the session, so
    later physical terminal resizes are ignored for drawing, mouse hit testing, and layer bounds purposes.

  - If a previous session is still running because RestoreTerminalSettings was never called, it is torn down first,
    exactly as RestoreTerminalSettings would. Its background goroutines are stopped and waited for, and its screen is
    released, before any shared state is replaced. Without this, those goroutines would keep running against the new
    session and race its setup. When there is no previous session, or it was already restored, this step does
    nothing.

  - 24-bit color is used when the terminal says it supports it, or when SetTrueColorForced asked for it. Otherwise,
    the warning GetTrueColorWarning returns is printed to standard error when RestoreTerminalSettings ends the
    session, unless SetTrueColorWarningPrinted turned that off.

Example:

	InitializeTerminal(80, 25)
*/
func InitializeTerminal(width int, height int) {
	display := tcellbackend.New()
	err := display.SetTrueColorForced(isTrueColorForced())
	if err == nil {
		err = initializeSession(display, width, height, true)
	}
	var sizeError *invalidSizeError
	if errors.As(err, &sizeError) {
		safeSttyPanic(sizeError.Error())
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

/*
InitializeWithBackend is a method which allows you to initialize consolizer on a backend you choose, such as a graphics
window or a memory backend, instead of the terminal. It initializes the backend, which must not have been initialized
yet, and then behaves exactly as InitializeTerminal, except that problems are returned as errors and the program is
never ended. In addition, the following should be noted:

  - Width and height are the logical drawing area. Passing zero for both uses the backend's own size and follows it
    when the backend reports a resize; passing explicit values pins the drawing area to that size.

  - An error is returned if the backend is nil, either size is negative, the backend cannot be initialized, or a size
    of zero is given while the backend reports a size of zero. A backend that was initialized is finished again
    before the error is returned, so nothing is left to clean up.

  - A previous session is torn down first, exactly as InitializeTerminal does, even when an error is then returned.

  - SIGINT, SIGTERM, SIGQUIT, and SIGHUP, and the user closing the display, are handled by the close policy
    described for SetCloseRequestedHandler, as they are for InitializeTerminal.

  - SetTrueColorForced does not apply, since the backend is already created; call the tcell backend's own
    SetTrueColorForced instead. The tcell backend's warning about 24-bit color is recorded and printed as it is for
    InitializeTerminal.

Example:

	display := memorybackend.New(80, 25)
	if err := InitializeWithBackend(display, 80, 25); err != nil {
		return err
	}
	defer RestoreTerminalSettings()
*/
func InitializeWithBackend(display backend.Backend, width int, height int) error {
	if display == nil {
		return errors.New("InitializeWithBackend needs a backend, but nil was given")
	}
	return initializeSession(display, width, height, true)
}

/*
invalidSizeError is a class which allows you to tell a session size problem apart from a backend failure, so that
InitializeTerminal can keep panicking on an invalid size, as it always has, while still exiting on a terminal failure.
*/
type invalidSizeError struct {
	width  int
	height int
}

/*
Error is a method which allows you to obtain the message of an invalid size error.

Example:

	message := sizeError.Error()
*/
func (shared *invalidSizeError) Error() string {
	return fmt.Sprintf("The specified terminal width and height of '%d, %d' is invalid!", shared.width, shared.height)
}

/*
initializeSession is a method which allows you to start a session on a backend that has not been initialized: the
previous session is torn down, the backend is initialized, the logical size is resolved, and the background event
goroutines are started. On error, nothing of the new session is left running. In addition, the following should be
noted:

  - When isSignalHandled is true, SIGINT, SIGTERM, SIGQUIT, and SIGHUP are handled by the close policy, as
    described for SetCloseRequestedHandler, until the session is restored.

Example:

	err := initializeSession(display, 80, 25, false)
*/
func initializeSession(display backend.Backend, width int, height int, isSignalHandled bool) error {
	RestoreTerminalSettings()
	recordTrueColorWarning(nil)
	if width < 0 || height < 0 {
		return &invalidSizeError{width: width, height: height}
	}
	if err := display.Init(); err != nil {
		return fmt.Errorf("could not initialize the display: %w", err)
	}
	detectedWidth, detectedHeight := display.Size()
	resolvedWidth := width
	if resolvedWidth == 0 {
		resolvedWidth = detectedWidth
	}
	resolvedHeight := height
	if resolvedHeight == 0 {
		resolvedHeight = detectedHeight
	}
	if resolvedWidth <= 0 || resolvedHeight <= 0 {
		display.Fini()
		return &invalidSizeError{width: resolvedWidth, height: resolvedHeight}
	}
	recordTrueColorWarning(display)
	InitializeTimerMemory()
	// Reset in case a prior session was torn down by RestoreTerminalSettings: without this, every screen-touching
	// function would keep treating the new session as already terminated and silently refuse to draw.
	commonResource.isTerminated = false
	// eventGoroutinesStopOnce must also be reset here, not just isTerminated: sync.Once only ever runs its
	// function once for the life of the value, so without a fresh Once, a second stopEventGoroutines call in this
	// same process (for example a later RestoreTerminalSettings call after a prior Initialize/Restore cycle) would
	// silently skip waiting for this session's own setupEventUpdater and setupPeriodicEventUpdater, leaving them
	// to keep running against whatever backend and channel this call is about to install.
	commonResource.eventGoroutinesStopOnce = sync.Once{}
	commonResource.eventGoroutinesSignalOnce = sync.Once{}
	// Set the mouse location off screen so it won't trigger events at 0,0 which the user never moved to.
	SetMouseStatus(-1, -1, 0, "")
	// This channel is the only signal stopEventGoroutines has to stop the two background goroutines started below.
	commonResource.updateDisplayChannel = make(chan bool)
	commonResource.displayUpdate.Lock()
	commonResource.backend = display
	commonResource.displayUpdate.Unlock()
	if isSignalHandled {
		startSignalWatcher()
	}
	commonResource.terminalWidth = resolvedWidth
	commonResource.terminalHeight = resolvedHeight
	commonResource.isAutoSizeEnabled = width == 0 && height == 0
	commonResource.debugDirectory = "/tmp/"
	DeleteAllLayers()
	commonResource.eventGoroutines.Add(2)
	go setupEventUpdater()
	go setupPeriodicEventUpdater()
	return nil
}

/*
setupPeriodicEventUpdater is a method which is a background method that updates periodic events.

Example:

	go setupPeriodicEventUpdater()
*/
func setupPeriodicEventUpdater() {
	defer commonResource.eventGoroutines.Done()
	for {
		select {
		case <-commonResource.updateDisplayChannel:
			return
		default:
			UpdatePeriodicEvents()
			time.Sleep(10 * time.Millisecond)
		}
	}
}

/*
setupEventUpdater is a method which is a background method that monitors all events coming into the terminal session.
When an event is detected, it is recorded and monitoring continues.

Example:

	go setupEventUpdater()
*/
func setupEventUpdater() {
	defer commonResource.eventGoroutines.Done()
	for {
		select {
		case <-commonResource.updateDisplayChannel:
			return
		default:
			UpdateEventQueues()
		}
	}
}

/*
stopEventGoroutines is a method which allows you to signal the background goroutines started by InitializeTerminal
to stop, and blocks until both have actually exited. This must be called before the screen is torn down via Fini,
since setupEventUpdater and setupPeriodicEventUpdater call into the screen (SetContent, Show) on every key, mouse,
and periodic tick, and Fini frees the screen's internal buffers without their knowledge, so a still-running redraw
racing that teardown can crash inside tcell with an out-of-range index. In addition, the following should be noted:

  - This does real work on every backend, not just the terminal: every session creates updateDisplayChannel and
    spawns both background goroutines, so a headless session left un-restored would otherwise leak them into
    whatever runs next in the same process.

  - Safe to call more than once, for example once from RestoreTerminalSettings and once from the signal handler
    started by startSignalWatcher: later callers simply block until the first call's shutdown has completed.

Example:

	stopEventGoroutines()
*/
func stopEventGoroutines() {
	commonResource.eventGoroutinesStopOnce.Do(func() {
		signalEventGoroutinesToStop()
		if commonResource.updateDisplayChannel == nil {
			return
		}
		commonResource.eventGoroutines.Wait()
	})
}

/*
signalEventGoroutinesToStop is a method which allows you to tell the background goroutines started by
InitializeTerminal to stop, without waiting for them to do so. It wakes the event goroutine if it is waiting for a
terminal event and closes the channel both goroutines watch. Only the first call in a session has any effect, so it
is safe to call from both stopEventGoroutines and restoreTerminalAfterFatalError. In addition, the following should be
noted:

  - updateDisplayChannel is nil only when this runs without a prior InitializeTerminal call in this process, since
    InitializeTerminal is the sole place that assigns it. Closing a nil channel panics, so it is skipped then.

  - Closing rather than sending a single value is what lets both goroutines stop reliably: a single send on an
    unbuffered channel only wakes whichever of them happens to be selecting on it at that instant, while a close is
    observed by every current and future receiver.

  - The channel is closed before the interrupt is posted. Posted first, the interrupt could be consumed by an
    event goroutine that then still finds the channel open and waits in PollEvent again, with nothing left to
    wake it.

Example:

	signalEventGoroutinesToStop()
*/
func signalEventGoroutinesToStop() {
	commonResource.eventGoroutinesSignalOnce.Do(func() {
		if commonResource.updateDisplayChannel != nil {
			close(commonResource.updateDisplayChannel)
		}
		if commonResource.backend != nil {
			commonResource.backend.PostInterrupt()
		}
	})
}

/*
RestoreTerminalSettings is a method which allows the user to gracefully return the terminal back to its normal settings.
This should be called once your application is finished using consolizer so that the users terminal environment is not
left in a bad state. In addition, the following should be noted:

  - Safe to call more than once, and safe to call concurrently with itself, with the signal handler installed by
    startSignalWatcher, or with any other goroutine still calling UpdateDisplay, RefreshDisplay, or DrawLayerToScreen: the
    teardown below runs under displayUpdate, the same lock those methods take, and marks the session terminated before
    releasing it, so only the first caller ever reaches Fini and every screen-touching call after it becomes a no-op
    instead of racing tcell's teardown.

  - Once the display is released, the session's warning that the terminal is not using 24-bit color, if there is one,
    is printed to standard error, once, unless SetTrueColorWarningPrinted turned that off.

Example:

	RestoreTerminalSettings()
*/
func RestoreTerminalSettings() {
	defer printPendingTrueColorWarning()
	stopSignalWatcher()
	stopEventGoroutines()
	DeleteAllLayers()
	commonResource.displayUpdate.Lock()
	defer commonResource.displayUpdate.Unlock()
	if commonResource.isTerminated || commonResource.backend == nil {
		return
	}
	commonResource.isTerminated = true
	commonResource.backend.Fini()
	if getOsType() == OS_WINDOWS {
		fmt.Println("")
	}
}

/*
getOsType is a method which allows you to obtain the type of operating system currently running.

Example:

	osType := getOsType()
*/
func getOsType() int {
	os := runtime.GOOS
	switch os {
	case "windows":
		return OS_WINDOWS
	case "darwin":
		return OS_MAC
	case "linux":
		return OS_LINUX
	default:
		return OS_WINDOWS
	}
}

/*
GetTerminalSize is a method which allows you to obtain the width and height of the display in characters, which can be
larger than the area consolizer draws. It returns 0 by 0 when no session is running.

Example:

	width, height := GetTerminalSize()
*/
func GetTerminalSize() (int, int) {
	if commonResource.backend == nil {
		return 0, 0
	}
	return commonResource.backend.Size()
}

/*
Inkey is a method which allows you to read keyboard input from the user's terminal. This method returns the character
pressed or a keyword representing the special key pressed (for example: 'a', 'A', 'esc', 'f10', etc.), or nil if no
key is waiting. In addition, the following should be noted:

  - If more than one keystroke is recorded, it is stored sequentially in the input buffer and this method needs to be
    called repeatedly in order to read them.

  - While ordered keyboard mode is on, as described for SetOrderedKeyboard, each call also hands the oldest key event
    held back for it to the controls. If a control uses that key, this returns nil even though more keys may be
    waiting, so a loop that stops at the first nil reads the remaining keys on its next pass.

  - Keys already in the input buffer were typed before any key still held back, so they are returned first.

Example:

	keystroke := Inkey()
*/
func Inkey() []rune {
	orderedKeyboard.recordInkeyCall()
	if keystroke := KeyboardMemory.GetFromBuffer(); keystroke != nil {
		return keystroke
	}
	if !orderedKeyboard.hasPendingKeyEvents() {
		return nil
	}
	defer lockUIState()()
	keyEvent, isFound := orderedKeyboard.popPendingKeyEvent()
	if !isFound {
		return nil
	}
	keystroke, isScreenUpdateRequired := handleKeyEvent(keyEvent)
	if isScreenUpdateRequired {
		updateDisplayLocked(false)
	}
	return keystroke
}

/*
AddTextStyle is a method which allows you to add a new printing style which can be used for writing dialog text with.
Dialog text printing differs from regular printing, since it allows for typewriter drawing effects as well as changing
text attributes on the fly (color, bold, etc). In addition, the following should be noted:

- This method expects you to pass in a textStyleEntry type obtained by calling consolizer.NewTextStyle.

Example:

	AddTextStyle("MyStyle", myStyleEntry)
*/
func AddTextStyle(textStyleAlias string, textStyleEntry types.TextCellStyleEntryType) {
	textStyleRegistry.Add(textStyleAlias, &textStyleEntry)
}

/*
DeleteTextStyle is a method which allows you to remove a text style that was added previously. In addition, the
following should be noted:

- If you attempt to delete an entry that does not exist, then no operation will be performed.

Example:

	DeleteTextStyle("MyStyle")
*/
func DeleteTextStyle(textStyleAlias string) {
	validateTextStyleExists(textStyleAlias)
	textStyleRegistry.Remove(textStyleAlias)
}

/*
NewTextStyle is a constructor which allows you to obtain a new text style entry which can be used when printing dialog
text. By configuring attributes for your text style entry and adding your entry to consolizer, simple markup commands
can be used to switch between dialog printing styles automatically.

Example:

	myTextStyleEntry := consolizer.NewTextStyle()
*/
func NewTextStyle() types.TextCellStyleEntryType {
	return types.NewTextCellStyleEntry()
}

/*
NewImageStyle is a constructor which allows you to obtain a new image style entry.

Example:

	myImageStyle := NewImageStyle()
*/
func NewImageStyle() types.ImageStyleEntryType {
	return types.NewImageStyleEntry()
}

/*
NewTransitionStyle is a constructor which allows you to obtain a new transition style entry.

Example:

	myTransitionStyle := NewTransitionStyle()
*/
func NewTransitionStyle() types.TransitionStyleEntryType {
	return types.NewTransitionStyleEntry()
}

/*
NewTuiStyleEntry is a constructor which allows you to obtain a new style entry which can be used for specifying how TUI
controls and other TUI drawing operations should occur.

Example:

	myTuiStyleEntry := consolizer.NewTuiStyleEntry()
*/
func NewTuiStyleEntry() types.TuiStyleEntryType {
	return types.NewTuiStyleEntry()
}

/*
NewSelectionEntry is a constructor which allows you to obtain an entry used for specifying what options you want to make
available for a given menu prompt.

Example:

	selectionEntry := consolizer.NewSelectionEntry()
*/
func NewSelectionEntry() types.SelectionEntryType {
	return types.NewSelectionEntry()
}

/*
NewAssetList is a constructor which allows you to obtain a list for storing asset information with. This is useful for
loading assets in bulk since you can specify asset information as a collection instead of each one individually. In
addition, the following should be noted:

- An asset list can contain multiple asset types.

Example:

	assetList := consolizer.NewAssetList()
*/
func NewAssetList() types.AssetListType {
	return types.NewAssetList()
}

/*
setLayerZOrderInstance is a method which allows you to set the z-order value for a given layer. In addition, the following
should be noted:

- The z-order priority controls which text layer should be drawn first and which text layer should be drawn last.

- Layers that have a higher priority will be drawn on top of layers that have a lower priority.

- In the event that two layers have the same priority, they will be drawn in random order.

Example:

	setLayerZOrderInstance(myLayer, 10)
*/
func setLayerZOrderInstance(layerInstance *LayerInstanceType, zOrder int) {
	layerEntry := layerRegistry.Get(layerInstance.layerAlias)
	layerEntry.ZOrder = zOrder
}

/*
setLayerAlphaInstance is a method which allows you to set the alpha value for a given text layer. This lets you perform pseudo
transparencies by making the layer foreground and background colors blend with the layers underneath it to the degree
specified. In addition, the following should be noted:

- An alpha value of 1.0 is equal to 100% visible, while an alpha value of 0.0 is 0% visible.

- If the percent change specified is outside of the RGB color range, then the color will simply bottom or max out.

Example:

	setLayerAlphaInstance(myLayer, 0.5)
*/
func setLayerAlphaInstance(layerInstance *LayerInstanceType, alphaValue float32) {
	layerEntry := layerRegistry.Get(layerInstance.layerAlias)
	layerEntry.DefaultAttribute.ForegroundAlphaValue = alphaValue
	layerEntry.DefaultAttribute.BackgroundAlphaValue = alphaValue
}

/*
GetColor is a method which allows you to obtain an RGB color from a predefined color palette list. This list corresponds
to the 16 color ANSI standard, where color 0 is Black and 15 is Bright White. In addition, the following should be
noted:

- If you specify a color index less than 0 or greater than 15 a panic will be generated to fail as fast as possible.

Example:

	color := GetColor(1)
*/
func GetColor(colorIndex int) constants.ColorType {
	validateColorIndex(colorIndex)
	return constants.AnsiColorByIndex[colorIndex]
}

/*
GetRGBColor is a method which allows you to obtain a specific RGB color based on the red, green, and blue index values
provided. In addition, the following should be noted:

  - If you specify a color channel index less than 0 or greater than 255 a panic will be generated to fail as fast as
    possible.

Example:

	color := GetRGBColor(255, 128, 0)
*/
func GetRGBColor(redColorIndex int32, greenColorIndex int32, blueColorIndex int32) constants.ColorType {
	validateRGBColorIndex(redColorIndex, greenColorIndex, blueColorIndex)
	return constants.NewRGBColor(redColorIndex, greenColorIndex, blueColorIndex)
}

/*
colorLayerInstance is a method which allows you to set default colors on your specified text layer for printing with. The color
index specified corresponds to the 16 color ANSI standard, where color 0 is Black and 15 is Bright White.

Example:

	colorLayerInstance(myLayer, 15, 0)
*/
func colorLayerInstance(layerInstance *LayerInstanceType, foregroundColorIndex int, backgroundColorIndex int) {
	validateColorIndex(foregroundColorIndex)
	validateColorIndex(backgroundColorIndex)
	layerEntry := layerRegistry.Get(layerInstance.layerAlias)
	layerEntry.DefaultAttribute.ForegroundColor = constants.AnsiColorByIndex[foregroundColorIndex]
	layerEntry.DefaultAttribute.BackgroundColor = constants.AnsiColorByIndex[backgroundColorIndex]
}

/*
colorLayerRGBInstance is a method which allows you to set default colors on your specified text layer for printing with using
RGB values. This method allows you to specify colors using RGB color index values within the range of 0 to 255.

Example:

	colorLayerRGBInstance(myLayer, 255, 255, 255, 0, 0, 0)
*/
func colorLayerRGBInstance(layerInstance *LayerInstanceType, foregroundRed int32, foregroundGreen int32, foregroundBlue int32, backgroundRed int32, backgroundGreen int32, backgroundBlue int32) {
	foregroundColor := GetRGBColor(foregroundRed, foregroundGreen, foregroundBlue)
	backgroundColor := GetRGBColor(backgroundRed, backgroundGreen, backgroundBlue)
	colorLayer24BitInstance(layerInstance, foregroundColor, backgroundColor)
}

/*
colorLayer24BitInstance is a method which allows you to color a specified layer using a 24-bit color expressed as an int32.

Example:

	colorLayer24BitInstance(myLayer, fgColor, bgColor)
*/
func colorLayer24BitInstance(layerInstance *LayerInstanceType, foregroundColor constants.ColorType, backgroundColor constants.ColorType) {
	layerEntry := layerRegistry.Get(layerInstance.layerAlias)
	layerEntry.DefaultAttribute.ForegroundColor = foregroundColor
	layerEntry.DefaultAttribute.BackgroundColor = backgroundColor
}

/*
locateLayerInstance is a method which allows you to set the default cursor location on your specified text layer for printing
with. In addition, the following should be noted:

  - If you pass in a location value that falls outside the dimensions of the specified text layer, a panic will be
    generated.

Example:

	locateLayerInstance(myLayer, 10, 5)
*/
func locateLayerInstance(layerInstance *LayerInstanceType, xLocation int, yLocation int) {
	validateLayer(layerInstance.layerAlias)
	layerEntry := layerRegistry.Get(layerInstance.layerAlias)
	validateLayerLocationByLayerEntry(layerEntry, xLocation, yLocation)
	layerEntry.CursorXLocation = xLocation
	layerEntry.CursorYLocation = yLocation
}

/*
printLayerInstance is a method which allows you to write text to a specified text layer. In addition, the following should be
noted:

- When text is written to the text layer, the cursor position is also updated to reflect its new location.

  - If the string to print ends up being too long to fit at its current location, then only the visible portion of your
    text will be printed.

Example:

	printLayerInstance(myLayer, "Hello World")
*/
func printLayerInstance(layerInstance *LayerInstanceType, textToPrint string) {
	layerEntry := layerRegistry.Get(layerInstance.layerAlias)
	if layerEntry.CursorYLocation >= layerEntry.Height {
		layerEntry.CursorYLocation = layerEntry.Height - 1
		layerEntry.CharacterMemory = scrollCharacterMemory(layerEntry)
	}
	arrayOfRunes := stringformat.GetRunesFromString(textToPrint)
	printLayer(layerEntry, layerEntry.DefaultAttribute, layerEntry.CursorXLocation, layerEntry.CursorYLocation, arrayOfRunes)
	layerEntry.CursorXLocation = 0
	layerEntry.CursorYLocation = layerEntry.CursorYLocation + 1
}

/*
printLayer is a method which allows you to write text to a text layer directly. This is useful for internal methods that
want to write text to a text layer directly, without affecting user settings. In addition, the following should be
noted:

  - If the location to print falls outside the range of the text layer, then only the visible portion of your text will
    be rendered.

Example:

	printLayer(layerEntry, attr, 0, 0, runes)
*/
func printLayer(layerEntry *types.LayerEntryType, attributeEntry types.AttributeEntryType, xLocation int, yLocation int, textToPrint []rune) int {
	layerWidth := layerEntry.Width
	layerHeight := layerEntry.Height
	cursorXLocation := xLocation
	cursorYLocation := yLocation
	characterMemory := layerEntry.CharacterMemory
	for _, currentCharacter := range textToPrint {
		if cursorXLocation >= 0 && cursorXLocation < layerWidth && cursorYLocation >= 0 && cursorYLocation < layerHeight {
			columnsConsumed := putRune(characterMemory, cursorXLocation, cursorYLocation, currentCharacter, attributeEntry, layerWidth, layerHeight)
			if columnsConsumed == 1 && stringformat.IsRuneCharacterWide(currentCharacter) {
				// A wide rune whose placeholder would fall past the right edge: advance onto the clipped
				// column and stop, exactly as the previous inline writer did.
				cursorXLocation++
				return cursorXLocation - xLocation
			}
			cursorXLocation += columnsConsumed
		} else {
			cursorXLocation++
		}
		if cursorXLocation >= layerWidth {
			return cursorXLocation - xLocation
		}
	}
	return cursorXLocation - xLocation
}

/*
clearLayer is a method which allows you to empty the specified text layer of all its contents.

Example:

	clearLayer(layerEntry)
*/
func clearLayer(layerEntry *types.LayerEntryType) {
	types.InitializeCharacterMemory(layerEntry)
}

/*
GetCharacterOnScreen is a method which allows you to obtain the character currently being displayed on the screen at a
specific location. In addition, the following should be noted:

  - The shared screen snapshot is copied out under a read lock before use, so a concurrent UpdateDisplay call on
    another goroutine can never be observed mid-write.

Example:

	char := GetCharacterOnScreen(10, 5)
*/
func GetCharacterOnScreen(xLocation int, yLocation int) rune {
	commonResource.displayUpdate.RLock()
	layerEntry := commonResource.screenLayer
	commonResource.displayUpdate.RUnlock()
	validateLayerLocationByLayerEntry(&layerEntry, xLocation, yLocation)
	return layerEntry.CharacterMemory[yLocation][xLocation].Character
}

/*
clearStaleControlReferences is a method which allows you to reset the mouse and keyboard hit-testing metadata for any
cell on the final composited screen buffer that still references a control that was just deleted. In addition, the
following should be noted:

  - A cell is only reset when its layer alias, cell type, and control alias all match what is passed in, so a
    different, still-existing control drawn on top of the deleted control's former screen position (for example a
    higher layer overlapping it) is left untouched.

  - Without this, a cell can keep pointing at a deleted control's alias until the next full UpdateDisplay redraw. If
    the application reuses that same alias for a new control of the same type on the same layer before that redraw
    happens, the stale cell would resolve to the new control's entry instead of correctly resolving to nothing, and
    could apply a stale CellControlId to a control it no longer describes.

  - This is a no-op once RestoreTerminalSettings has torn the screen down, matching every other function that touches
    commonResource.screenLayer.

  - Focus state is updated first, through handleControlDeleted, so a deleted control that had focus passes it to the
    next stop in its layer's tab order and its tab stop is removed. That happens before commonResource.displayUpdate
    is taken, since the focus manager lock must never be held while waiting on it.

  - The published frame is never modified in place. A new row table is built, only the rows containing a matching
    cell are cloned and changed, and the result replaces commonResource.screenLayer. Readers that copied the frame
    under a read lock and are still reading its cells after releasing it therefore keep seeing the old, unchanged
    cells instead of racing this write. Unchanged rows are shared between the old and new frames, which is safe since
    neither ever modifies them.

Example:

	clearStaleControlReferences("main", "back", constants.CellTypeButton)
*/
func clearStaleControlReferences(layerAlias string, controlAlias string, cellType int) {
	if controlAlias == "" {
		return
	}
	handleControlDeleted(layerAlias, controlAlias, cellType)
	commonResource.displayUpdate.Lock()
	defer commonResource.displayUpdate.Unlock()
	if commonResource.isTerminated {
		return
	}
	publishedMemory := commonResource.screenLayer.CharacterMemory
	var updatedMemory [][]types.CharacterEntryType
	for rowIndex, publishedRow := range publishedMemory {
		var updatedRow []types.CharacterEntryType
		for columnIndex := range publishedRow {
			cell := &publishedRow[columnIndex]
			if cell.LayerAlias != layerAlias || cell.AttributeEntry.CellType != cellType || cell.AttributeEntry.CellControlAlias != controlAlias {
				continue
			}
			if updatedRow == nil {
				updatedRow = append([]types.CharacterEntryType(nil), publishedRow...)
			}
			attributeEntry := &updatedRow[columnIndex].AttributeEntry
			attributeEntry.CellControlAlias = ""
			attributeEntry.CellType = constants.NullCellType
			attributeEntry.CellControlId = constants.NullCellControlId
			attributeEntry.CellControlLocation = constants.NullCellControlLocation
		}
		if updatedRow == nil {
			continue
		}
		if updatedMemory == nil {
			updatedMemory = append([][]types.CharacterEntryType(nil), publishedMemory...)
		}
		updatedMemory[rowIndex] = updatedRow
	}
	if updatedMemory != nil {
		commonResource.screenLayer.CharacterMemory = updatedMemory
	}
}

/*
scrollCharacterMemory is a method which allows you to advance the specified text layer up by one row. In addition, the
following should be noted:

- The first row is discarded and all subsequent rows are moved up by one position.

- The new row created at the bottom of the text layer will be filled with spaces.

Example:

	scrollCharacterMemory(layerEntry)
*/
func scrollCharacterMemory(layerEntry *types.LayerEntryType) [][]types.CharacterEntryType {
	layerWidth := layerEntry.Width
	characterMemory := layerEntry.CharacterMemory
	characterMemory = characterMemory[1:]
	characterObjectArray := make([]types.CharacterEntryType, layerWidth)
	for currentCharacterCell := 0; currentCharacterCell < layerWidth; currentCharacterCell++ {
		characterEntry := types.NewCharacterEntry()
		characterEntry.AttributeEntry = types.NewAttributeEntry(&layerEntry.DefaultAttribute)
		characterEntry.Character = ' '
		characterObjectArray[currentCharacterCell] = characterEntry
	}
	characterMemory = append(characterMemory, characterObjectArray)
	layerEntry.CharacterMemory = characterMemory
	return characterMemory
}

/*
getRuneOnLayer is a method which allows you to obtain a specific rune at the location specified on the given text layer.
In addition, the following should be noted:

- If the location specified is outside the valid range, 0 is returned.

Example:

	char := getRuneOnLayer(layerEntry, 10, 5)
*/
func getRuneOnLayer(layerEntry *types.LayerEntryType, xLocation int, yLocation int) rune {
	// validateLayerLocationByLayerEntry(layerEntry, xLocation, yLocation)
	// We don't do validation here because if we draw outside the layer intentionally, we don't want to panic.
	// For example, if rendering a control that pops off-screen.
	if xLocation < 0 || yLocation < 0 ||
		xLocation >= layerEntry.Width || yLocation >= layerEntry.Height {
		return 0
	}
	characterMemory := layerEntry.CharacterMemory
	return characterMemory[yLocation][xLocation].Character
}

/*
GetCellIdUnderMouseLocation is a method which allows you to obtain the cell ID for the text directly under your mouse
cursor. In addition, the following should be noted:

  - If multiple text layers are being displayed, the cell ID returned will be from the top-most visible text cell.

  - The cell ID returned will only reflect what is currently being displayed on the terminal display.

  - The shared screen snapshot is copied out under a read lock before use, so a concurrent UpdateDisplay call on
    another goroutine can never be observed mid-write.

Example:

	cellId := GetCellIdUnderMouseLocation()
*/
func GetCellIdUnderMouseLocation() int {
	mouseXLocation, mouseYLocation, _, _ := GetMouseStatus()
	commonResource.displayUpdate.RLock()
	layerEntry := commonResource.screenLayer
	commonResource.displayUpdate.RUnlock()
	return getCellIdByLayerEntry(&layerEntry, mouseXLocation, mouseYLocation)
}

/*
getCellIdByLayerAlias is a method which allows you to obtain a cell ID from a given text layer by layer alias.

Example:

	cellId := getCellIdByLayerAlias("MyLayer", 10, 5)
*/
func getCellIdByLayerAlias(layerAlias string, mouseXLocation int, mouseYLocation int) int {
	validateLayer(layerAlias)
	layerEntry := layerRegistry.Get(layerAlias)
	return getCellIdByLayerEntry(layerEntry, mouseXLocation, mouseYLocation)
}

/*
getCellIdByLayerEntry is a method which allows you to obtain a cell ID from a given text layer by layer entry. In
addition, the following should be noted:

- If the location specified is outside the valid range of the text layer, then a value of -1 is returned.

Example:

	cellId := getCellIdByLayerEntry(layerEntry, 10, 5)
*/
func getCellIdByLayerEntry(layerEntry *types.LayerEntryType, xLocation int, yLocation int) int {
	returnValue := -1
	if xLocation < 0 || xLocation >= layerEntry.Width || yLocation < 0 || yLocation >= layerEntry.Height {
		return returnValue
	}
	if yLocation-layerEntry.ScreenYLocation >= 0 && xLocation-layerEntry.ScreenXLocation >= 0 &&
		yLocation-layerEntry.ScreenYLocation < len(layerEntry.CharacterMemory) && xLocation-layerEntry.ScreenXLocation < len(layerEntry.CharacterMemory[0]) {
		characterEntry := layerEntry.CharacterMemory[yLocation-layerEntry.ScreenYLocation][xLocation-layerEntry.ScreenXLocation]
		returnValue = characterEntry.AttributeEntry.CellUserId
	}
	return returnValue
}

/*
UpdateDisplay is a method which allows you to synchronize the terminal's visible display area with your current changes.
In addition, the following should be noted:

  - All text layers are sorted from lowest to highest z-order priority level.

  - Layers with the same z-order priority will appear in random display order.

  - Once RestoreTerminalSettings has torn the screen down, this becomes a silent no-op instead of touching the freed
    screen, so it remains safe to call from a goroutine that outlives shutdown.

  - It is safe to call from any goroutine. The whole redraw runs under the UI lock, so it never draws a layer or
    control that another goroutine is half way through changing.

Example:

	UpdateDisplay(false)
*/
func UpdateDisplay(isRefreshForced bool) {
	defer lockUIState()()
	updateDisplayLocked(isRefreshForced)
}

/*
updateDisplayLocked is a method which allows you to redraw the terminal exactly as UpdateDisplay does, for a caller
that already holds uiStateMutex, such as the event goroutine redrawing after it has handled an event.

Example:

	updateDisplayLocked(false)
*/
func updateDisplayLocked(isRefreshForced bool) {
	// Taken before the display lock, since the focus manager lock must never be held while waiting on it.
	reconcileFocus()
	commonResource.displayUpdate.Lock()
	defer func() {
		commonResource.displayUpdate.Unlock()
	}()
	if commonResource.isTerminated {
		return
	}
	sortedLayerAliasSlice := layer.GetSortedLayerMemoryAliasSlice()
	baseLayerEntry := types.NewLayerEntry("", "", commonResource.terminalWidth, commonResource.terminalHeight)
	baseLayerEntry = renderLayers(&baseLayerEntry, sortedLayerAliasSlice, true)
	Tooltip.renderAll(baseLayerEntry)
	drawLayerToScreen(&baseLayerEntry, isRefreshForced)
	blankDeadZoneCells(&baseLayerEntry)
	commonResource.screenLayer = baseLayerEntry
}

/*
blankDeadZoneCells is a method which allows you to explicitly clear every physical screen cell that lies outside the
pinned logical drawing canvas of the given base layer. Passing explicit nonzero width and height to
InitializeTerminal pins the logical canvas to that fixed size for the life of the session, but the real
display underneath it can still be physically larger, since consolizer never resizes the real display to match.
In addition, the following should be noted:

  - tcell marks the physical column immediately to the right of a double-wide rune dirty on its own initiative,
    even when nothing ever asks it to draw that column. If that column falls outside baseLayerEntry.Width, it
    becomes a cell consolizer's own model has no concept of and can never revisit or correct again, so it must be
    blanked here instead.

  - Every physical column at or beyond baseLayerEntry.Width, across every physical row, and every physical row at
    or beyond baseLayerEntry.Height, across every physical column, is reset to a blank space with an explicit
    default style so that no cell in the dead zone is ever left holding stale or unmanaged content.

  - This must run every frame after the base layer has been blitted, since even a single skipped frame is enough
    to let a stray dirty cell persist forever in a region drawLayerToScreen never touches. It is safe to call every
    frame regardless of whether a dead zone actually exists, since re-sending unchanged content to an already
    blank cell costs tcell nothing beyond a dirty-flag check.

  - When commonResource.isAutoSizeEnabled is true, the logical canvas already tracks the real physical screen size
    on every resize, so the loops below normally have nothing to do and iterate zero times.

  - The screen is explicitly shown again at the end so any cell blanked here reaches the terminal in the same
    frame, rather than waiting for drawLayerToScreen's earlier Show call on the next pass.

Example:

	blankDeadZoneCells(&baseLayerEntry)
*/
func blankDeadZoneCells(baseLayerEntry *types.LayerEntryType) {
	if commonResource.backend == nil {
		return
	}
	realWidth, realHeight := commonResource.backend.Size()
	var blankAttribute types.AttributeEntryType
	for currentRow := 0; currentRow < realHeight; currentRow++ {
		for currentColumn := baseLayerEntry.Width; currentColumn < realWidth; currentColumn++ {
			commonResource.backend.SetCell(currentColumn, currentRow, ' ', blankAttribute)
		}
	}
	for currentRow := baseLayerEntry.Height; currentRow < realHeight; currentRow++ {
		for currentColumn := 0; currentColumn < realWidth; currentColumn++ {
			commonResource.backend.SetCell(currentColumn, currentRow, ' ', blankAttribute)
		}
	}
	commonResource.backend.Show(false)
}

/*
RefreshDisplay is a method which allows you to redraw the whole display, which repairs anything another program wrote
over the terminal. In addition, the following should be noted:

  - Once RestoreTerminalSettings has torn the screen down, this becomes a silent no-op instead of touching the freed
    screen, so it remains safe to call from a goroutine that outlives shutdown.

Example:

	RefreshDisplay()
*/
func RefreshDisplay() {
	commonResource.displayUpdate.Lock()
	defer commonResource.displayUpdate.Unlock()
	if commonResource.isTerminated || commonResource.backend == nil {
		return
	}
	commonResource.backend.Show(true)
}

/*
renderLayers is a method which allows you to render a list of text layers to the specified root text layer. In addition,
the following should be noted:

- If a text layer being rendered is a parent, then all child text layers will be rendered recursively.

- Any text layer which is marked as not visible will be ignored.

  - The isFinalComposite flag should only be set when rendering to the final display, since it permits sub-cell block
    element transparency resolution which consumes transparency flags. Recursive calls for child layers always render
    intermediate results and therefore never mark themselves as final.

  - The root layer is drawn on in place, and the returned layer shares its character memory, so the root must be a
    layer made for this frame, never a registered layer.

  - Each layer is copied into a working buffer from renderScratchLayers, which must only be used under the display
    lock. A buffer is returned once its layer has been composited, so a nested call for a child layer takes a
    different one, and the buffers are reused on later frames instead of being allocated each time.

Example:

	renderLayers(&rootLayer, aliases, true)
*/
func renderLayers(rootLayerEntry *types.LayerEntryType, sortedLayerAliasSlice LayerAliasZOrderPairList, isFinalComposite bool) types.LayerEntryType {
	baseLayerEntry := *rootLayerEntry
	isOpaque := true
	for currentListIndex := 0; currentListIndex < len(sortedLayerAliasSlice); currentListIndex++ {
		layerEntry, isFound := layerRegistry.Lookup(sortedLayerAliasSlice[currentListIndex].Key)
		if !isFound {
			continue
		}
		if !layerEntry.IsVisible {
			isOpaque = false
			continue
		}
		scratchLayerEntry := acquireRenderScratchLayer()
		scratchLayerEntry.CopyFrom(layerEntry)
		currentLayerEntry := *scratchLayerEntry
		renderControls(currentLayerEntry)
		if currentLayerEntry.IsParent && (currentLayerEntry.LayerAlias != baseLayerEntry.LayerAlias && currentLayerEntry.ParentAlias == baseLayerEntry.LayerAlias) {
			renderedLayer := renderLayers(&currentLayerEntry, sortedLayerAliasSlice, false)
			overlayLayers(&renderedLayer, &baseLayerEntry, isOpaque, isFinalComposite)
		} else if currentLayerEntry.ParentAlias == baseLayerEntry.LayerAlias {
			overlayLayers(&currentLayerEntry, &baseLayerEntry, isOpaque, isFinalComposite)
		}
		releaseRenderScratchLayer(scratchLayerEntry)
		// After the first layer is rendered to the base, allow for transparencies.
		isOpaque = false
	}
	return baseLayerEntry
}

/*
renderScratchLayers is a variable which holds the working layer buffers renderLayers is not using at the moment, so
they can be reused on the next frame. It is guarded by commonResource.displayUpdate.
*/
var renderScratchLayers []*types.LayerEntryType

/*
acquireRenderScratchLayer is a method which allows you to take a working layer buffer for renderLayers, reusing one
returned earlier when there is one. It must be called with the display lock held.

Example:

	scratchLayerEntry := acquireRenderScratchLayer()
*/
func acquireRenderScratchLayer() *types.LayerEntryType {
	lastIndex := len(renderScratchLayers) - 1
	if lastIndex < 0 {
		return &types.LayerEntryType{}
	}
	scratchLayerEntry := renderScratchLayers[lastIndex]
	renderScratchLayers[lastIndex] = nil
	renderScratchLayers = renderScratchLayers[:lastIndex]
	return scratchLayerEntry
}

/*
releaseRenderScratchLayer is a method which allows you to give a working layer buffer back once renderLayers has
finished with it. It must be called with the display lock held.

Example:

	releaseRenderScratchLayer(scratchLayerEntry)
*/
func releaseRenderScratchLayer(scratchLayerEntry *types.LayerEntryType) {
	renderScratchLayers = append(renderScratchLayers, scratchLayerEntry)
}

/*
renderControls is a method which allows you to draw various control elements on the specified layer. The order of
drawing matters, as complex controls are drawn first above basic controls. In addition, the following should be noted:

- Tooltip hotspot zones must be drawn before FileMenu to prevent them from capturing clicks intended for file menu.

Example:

	renderControls(layerEntry)
*/
func renderControls(currentLayerEntry types.LayerEntryType) {
	Button.drawOnLayer(currentLayerEntry)
	TextField.drawOnLayer(currentLayerEntry)
	Checkbox.drawOnLayer(currentLayerEntry)
	radioButton.drawOnLayer(currentLayerEntry)
	ProgressBar.drawOnLayer(currentLayerEntry)
	Label.drawOnLayer(currentLayerEntry)
	scrollbar.drawOnLayer(currentLayerEntry)

	textbox.drawOnLayer(currentLayerEntry)
	Tooltip.drawHotspotZonesOnLayer(currentLayerEntry)
	viewport.drawOnLayer(currentLayerEntry)
	FileMenu.drawOnLayer(currentLayerEntry) // File menu must appear before selector or selectors won't render when menu is open.
	Dropdown.drawOnLayer(currentLayerEntry) // Dropdowns must come before selectors, or it won't show on top.
	Selector.drawSelectorsOnLayer(currentLayerEntry)

}

/*
overlayLayersByLayerAlias is a method which allows you to overlay a text layer by its layer alias. In addition, the
following should be noted:

- This is useful when you do not have actual layer data and only know the alias.

Example:

	overlayLayersByLayerAlias("SrcLayer", &targetLayer)
*/
func overlayLayersByLayerAlias(sourceLayerAlias string, targetLayerEntry *types.LayerEntryType) {
	validateLayer(sourceLayerAlias)
	layerEntry := layerRegistry.Get(sourceLayerAlias)
	overlayLayers(layerEntry, targetLayerEntry, false, false)
}

/*
copyCharacterMemory is a method which allows you to copy a portion of a source character memory to a target character
memory. In addition, the following should be noted:

- If the source character memory to be drawn is outside the target, then only the visible portion will be rendered.

Example:

	copyCharacterMemory(srcMem, targetMem, 0, 0, 10, 10)
*/
func copyCharacterMemory(sourceCharacterMemory [][]types.CharacterEntryType, targetCharacterMemory [][]types.CharacterEntryType, xLocation, yLocation, width, height int) {
	sourceHeight := len(sourceCharacterMemory)
	if sourceHeight == 0 {
		return
	}
	sourceWidth := len(sourceCharacterMemory[0])
	if sourceWidth == 0 {
		return
	}
	targetHeight := len(targetCharacterMemory)
	if targetHeight == 0 {
		return
	}
	targetWidth := len(targetCharacterMemory[0])
	if targetWidth == 0 {
		return
	}
	for currentRow := 0; currentRow < height; currentRow++ {
		for currentColumn := 0; currentColumn < width; currentColumn++ {
			targetColumn := xLocation + currentColumn
			targetRow := yLocation + currentRow
			if currentColumn < sourceWidth && currentRow < sourceHeight && targetColumn < targetWidth && targetRow < targetHeight {
				targetCharacterMemory[targetRow][targetColumn] = sourceCharacterMemory[currentRow][currentColumn]
			}
		}
	}
}

/*
getEffectiveAlpha is a method which calculates the final transparency value of a cell by multiplying the layer's
global alpha with the cell-specific or default attribute alpha. It ensures that transparency is applied
hierarchically so that a semi-transparent layer correctly attenuates the opacity of its individual character cells.

Example:

	alpha := getEffectiveAlpha(0.5, 1.0, 0.8)
*/
func getEffectiveAlpha(layerAlpha float32, defaultAlpha float32, cellAlpha float32) float32 {
	effectiveAlpha := layerAlpha
	if cellAlpha < 1 {
		effectiveAlpha *= cellAlpha
	} else if defaultAlpha < 1 {
		effectiveAlpha *= defaultAlpha
	}
	return effectiveAlpha
}

/*
shouldShowSource is a method which determines if a character from the source layer should be drawn over the target
layer based on its alpha value and a dithering strategy. It compares the effective alpha against either a random float
for stochastic transparency or a pre-defined threshold from a Bayer matrix for patterned dithering, returning true if
the character is visible. In addition, the following should be noted:

- The stochastic strategy relies on the global random number generator which can affect reproducibility if not seeded.

Example:

	show := shouldShowSource(0.5, constants.TransparencyStrategyStochastic, 10, 5)
*/
func shouldShowSource(effectiveAlpha float32, strategy constants.TransparencyStrategy, x, y int) bool {
	if effectiveAlpha >= 1 {
		return true
	}
	// Add a small epsilon to ensure that values very close to 0 are treated as 0
	if effectiveAlpha <= 0.0001 {
		return false
	}
	switch strategy {
	case constants.TransparencyStrategyStochastic:
		return rand.Float32() < effectiveAlpha
	case constants.TransparencyStrategy2x2Bayer:
		return effectiveAlpha > constants.BayerMatrix2x2[y%2][x%2]
	case constants.TransparencyStrategy4x4Bayer:
		return effectiveAlpha > constants.BayerMatrix4x4[y%4][x%4]
	case constants.TransparencyStrategy8x8Bayer:
		return effectiveAlpha > constants.BayerMatrix8x8[y%8][x%8]
	case constants.TransparencyStrategyDissolve:
		return true
	default:
		return true
	}
}

/*
compositeCell is a method which blends the contents and attributes of a source cell with a target cell to produce a
single rendered character entry. It calculates color transitions for foregrounds and backgrounds, handles special cell
types like shadows and tooltips, and processes transparency flags to ensure layers are combined with visual accuracy.
In addition, the following should be noted:

  - When isFinalComposite is set and a partially transparent block element cell is composited at full opacity, the
    transparent portion is resolved with sub-cell accuracy so the true visual content of the underlying cell shows
    through, rather than substituting the underlying cell's background color for the whole region. This resolution
    consumes the cell's transparency flags because the revealed content is baked into the resulting glyph and colors.

  - Intermediate composites never resolve sub-cell transparency, since re-encoding a glyph while keeping its
    transparency flags would break the correspondence between each flag and the pixel region it marks.

Example:

	result := compositeCell(&source, &target, 0.5, 0.5, 1.0, 1.0, false, false)
*/
func compositeCell(sourceEntry *types.CharacterEntryType, targetEntry *types.CharacterEntryType, effectiveAlpha float32, backgroundEffectiveAlpha float32, isOpaque bool, isBinaryAlpha bool, strategy constants.TransparencyStrategy, isFinalComposite bool) types.CharacterEntryType {
	sourceAttributeEntry := sourceEntry.AttributeEntry
	targetAttributeEntry := targetEntry.AttributeEntry

	// For dithering strategies, we treat the layer as fully opaque if it's shown at all
	blendAlpha := effectiveAlpha
	if isBinaryAlpha {
		blendAlpha = 1.0
	}

	// Handle NullRune (transparent) cells
	if sourceEntry.Character == constants.NullRune {
		resultEntry := *targetEntry
		if sourceAttributeEntry.CellType == constants.CellTypeShadow {
			// The cell's alpha value is already folded into blendAlpha/backgroundBlendAlpha once by getEffectiveAlpha,
			// so it must not be multiplied in a second time. Binary alpha strategies force blendAlpha to 1 and
			// express layer visibility by dropping cells instead, so the cell's own alpha value is the darkening
			// factor there. Foreground and background alpha are tracked independently so a shadow cell can darken
			// each channel by a different amount.
			shadowAlpha := blendAlpha
			backgroundShadowAlpha := backgroundEffectiveAlpha
			if isBinaryAlpha {
				shadowAlpha = sourceAttributeEntry.ForegroundAlphaValue
				backgroundShadowAlpha = sourceAttributeEntry.BackgroundAlphaValue
			}
			if sourceAttributeEntry.ForegroundAlphaValue < 1 {
				resultEntry.AttributeEntry.ForegroundColor = GetTransitionedColor(targetAttributeEntry.ForegroundColor, GetRGBColor(0, 0, 0), shadowAlpha)
			}
			if sourceAttributeEntry.BackgroundAlphaValue < 1 {
				resultEntry.AttributeEntry.BackgroundColor = GetTransitionedColor(targetAttributeEntry.BackgroundColor, GetRGBColor(0, 0, 0), backgroundShadowAlpha)
				if resultEntry.ImageTile.IsPresent() {
					resultEntry.ImageTile.Darkness = 1 - (1-resultEntry.ImageTile.Darkness)*(1-backgroundShadowAlpha)
				}
			}
			resultEntry.AttributeEntry.CellType = constants.CellTypeShadow
		}
		if sourceAttributeEntry.CellType == constants.CellTypeTooltip {
			resultEntry.AttributeEntry.CellType = constants.CellTypeTooltip
			resultEntry.AttributeEntry.CellControlAlias = sourceAttributeEntry.CellControlAlias
			resultEntry.LayerAlias = sourceEntry.LayerAlias
		}
		return resultEntry
	}

	resultEntry := *sourceEntry
	newAttributeEntry := types.NewAttributeEntry(&sourceAttributeEntry)

	// Copy layer and parent aliases if they exist
	if sourceEntry.LayerAlias != "" {
		resultEntry.LayerAlias = sourceEntry.LayerAlias
	} else {
		resultEntry.LayerAlias = targetEntry.LayerAlias
	}
	if sourceEntry.ParentAlias != "" {
		resultEntry.ParentAlias = sourceEntry.ParentAlias
	} else {
		resultEntry.ParentAlias = targetEntry.ParentAlias
	}

	// --- Efficient transparency handling ---
	if !isOpaque {
		isSubCellResolved := false
		if isFinalComposite && blendAlpha >= 1 && strategy != constants.TransparencyStrategyDissolve &&
			(sourceAttributeEntry.IsForegroundTransparent || sourceAttributeEntry.IsBackgroundTransparent) {
			if character, foregroundColor, backgroundColor, isComposited := compositeBlockElementCells(sourceEntry, targetEntry); isComposited {
				resultEntry.Character = character
				newAttributeEntry.ForegroundColor = foregroundColor
				newAttributeEntry.BackgroundColor = backgroundColor
				newAttributeEntry.IsForegroundTransparent = false
				newAttributeEntry.IsBackgroundTransparent = false
				isSubCellResolved = true
			}
		}
		if !isSubCellResolved {
			if sourceAttributeEntry.IsForegroundTransparent {
				newAttributeEntry.ForegroundColor = targetAttributeEntry.ForegroundColor
				newAttributeEntry.IsForegroundTransparent = true
			}
			if sourceAttributeEntry.IsBackgroundTransparent {
				newAttributeEntry.BackgroundColor = targetAttributeEntry.BackgroundColor
				newAttributeEntry.IsBackgroundTransparent = true
			}
		}
	}

	// Apply color transformations
	if strategy == constants.TransparencyStrategyDissolve {
		// For Dissolve, background always transitions smoothly
		newAttributeEntry.BackgroundColor = GetTransitionedColor(targetAttributeEntry.BackgroundColor, sourceAttributeEntry.BackgroundColor, blendAlpha)
		blendedBG := newAttributeEntry.BackgroundColor

		if blendAlpha > 0.5 {
			// Alpha 1.0 -> 0.5: Transition from source FG to blended BG
			normalizedAlpha := (blendAlpha - 0.5) * 2
			newAttributeEntry.ForegroundColor = GetTransitionedColor(blendedBG, sourceAttributeEntry.ForegroundColor, normalizedAlpha)
			resultEntry.Character = sourceEntry.Character
		} else {
			// Alpha 0.5 -> 0.0: Transition from blended BG to target FG
			normalizedAlpha := blendAlpha * 2
			newAttributeEntry.ForegroundColor = GetTransitionedColor(targetAttributeEntry.ForegroundColor, blendedBG, normalizedAlpha)
			resultEntry.Character = targetEntry.Character
		}
	} else {
		if blendAlpha < 1 {
			newAttributeEntry.ForegroundColor = GetTransitionedColor(targetAttributeEntry.ForegroundColor, sourceAttributeEntry.ForegroundColor, blendAlpha)
		}
		if blendAlpha < 1 {
			newAttributeEntry.BackgroundColor = GetTransitionedColor(targetAttributeEntry.BackgroundColor, sourceAttributeEntry.BackgroundColor, blendAlpha)
		}
	}

	resultEntry.AttributeEntry = newAttributeEntry
	resultEntry.ImageTile = getCompositedImageTile(sourceEntry, targetEntry, blendAlpha, strategy)
	return resultEntry
}

/*
getCompositedImageTile is a method which allows you to obtain the piece of an image a composited cell shows, from the
source cell drawn over the target cell. A piece follows its cell as a character does, so it is hidden, clipped and
moved with it. In addition, the following should be noted:

  - Where Dissolve shows the target's character, the target's piece is kept.

  - A source piece drawn at partial alpha becomes as transparent as its colors are faded.

  - A source cell with no piece hides the target's piece, unless the source's background is transparent or the
    source is drawn at partial alpha. Then the target's piece is drawn beneath the source's character, as its
    background is, and faded as much as the source is opaque.

Example:

	resultEntry.ImageTile = getCompositedImageTile(sourceEntry, targetEntry, blendAlpha, strategy)
*/
func getCompositedImageTile(sourceEntry *types.CharacterEntryType, targetEntry *types.CharacterEntryType, blendAlpha float32, strategy constants.TransparencyStrategy) types.ImageTileType {
	isDissolve := strategy == constants.TransparencyStrategyDissolve
	if isDissolve && blendAlpha <= 0.5 {
		return targetEntry.ImageTile
	}
	isFaded := blendAlpha < 1 && !isDissolve
	if sourceEntry.ImageTile.IsPresent() {
		tile := sourceEntry.ImageTile
		if isFaded {
			tile.Transparency = 1 - (1-tile.Transparency)*blendAlpha
		}
		return tile
	}
	if !targetEntry.ImageTile.IsPresent() {
		return types.ImageTileType{}
	}
	tile := targetEntry.ImageTile
	switch {
	case sourceEntry.AttributeEntry.IsBackgroundTransparent:
		tile.IsUnderText = true
	case isFaded:
		tile.IsUnderText = true
		tile.Transparency = 1 - (1-tile.Transparency)*(1-blendAlpha)
	default:
		return types.ImageTileType{}
	}
	return tile
}

/*
overlayLayers is a method which allows you to overlay one text layer on top of another text layer. In addition, the
following should be noted:

- If the source rune to be drawn is null, then it will be considered transparent.

- If a transparent rune has a foreground or background alpha value set, then it will be drawn as a shadow.

  - The isFinalComposite flag marks whether the target layer represents the final assembled display. Only final
    composites are allowed to resolve block element transparency with sub-cell accuracy, since intermediate composites
    must keep transparency flags and glyphs intact for later compositing passes.

Example:

	overlayLayers(&srcLayer, &targetLayer, false, false)
*/
func overlayLayers(sourceLayerEntry *types.LayerEntryType, targetLayerEntry *types.LayerEntryType, isOpaque bool, isFinalComposite bool) {
	// 1. Simplified Clipping Logic (Integer Math)
	sourceStartX := 0
	if sourceLayerEntry.ScreenXLocation < 0 {
		sourceStartX = -sourceLayerEntry.ScreenXLocation
	}

	sourceStartY := 0
	if sourceLayerEntry.ScreenYLocation < 0 {
		sourceStartY = -sourceLayerEntry.ScreenYLocation
	}

	targetStartX := 0
	if sourceLayerEntry.ScreenXLocation > 0 {
		targetStartX = sourceLayerEntry.ScreenXLocation
	}

	targetStartY := 0
	if sourceLayerEntry.ScreenYLocation > 0 {
		targetStartY = sourceLayerEntry.ScreenYLocation
	}

	// Calculate the width of the overlapping area.
	widthToCopy := sourceLayerEntry.Width - sourceStartX
	if targetLayerEntry.Width-targetStartX < widthToCopy {
		widthToCopy = targetLayerEntry.Width - targetStartX
	}

	// Calculate the height of the overlapping area.
	heightToCopy := sourceLayerEntry.Height - sourceStartY
	if targetLayerEntry.Height-targetStartY < heightToCopy {
		heightToCopy = targetLayerEntry.Height - targetStartY
	}

	// If there's no overlapping area, we have nothing to do.
	if widthToCopy <= 0 || heightToCopy <= 0 {
		return
	}

	// 2. Cache Lookups
	sourceCharacterMemory := sourceLayerEntry.CharacterMemory
	targetCharacterMemory := targetLayerEntry.CharacterMemory
	defaultFgAlpha := sourceLayerEntry.DefaultAttribute.ForegroundAlphaValue
	defaultBgAlpha := sourceLayerEntry.DefaultAttribute.BackgroundAlphaValue
	layerAlpha := sourceLayerEntry.AlphaValue
	transitionProgress := sourceLayerEntry.TransitionProgress
	transitionStyle := sourceLayerEntry.TransitionStyle
	strategy := sourceLayerEntry.TransparencyStrategy
	isBinaryAlpha := strategy != constants.TransparencyStrategyNone && strategy != constants.TransparencyStrategyDissolve
	sourceWidth := sourceLayerEntry.Width
	sourceHeight := sourceLayerEntry.Height

	// 3. Parallel Processing with Goroutines
	var wg sync.WaitGroup
	wg.Add(heightToCopy)

	for currentRow := 0; currentRow < heightToCopy; currentRow++ {
		go func(row int) {
			defer wg.Done()
			sourceRow := row + sourceStartY
			targetRow := row + targetStartY

			for currentColumn := 0; currentColumn < widthToCopy; currentColumn++ {
				targetCol := currentColumn + targetStartX
				sourceCol := currentColumn + sourceStartX

				sourceEntry := &sourceCharacterMemory[sourceRow][sourceCol]
				targetEntry := &targetCharacterMemory[targetRow][targetCol]

				// 1. Calculate Spatial Multiplier from Transition
				spatialMultiplier := float32(1.0)
				if transitionStyle.TransitionType == constants.TransitionTypeFade {
					// Fade applies uniformly to every cell, so position and direction play no part.
					spatialMultiplier = transitionProgress
				} else if transitionStyle.TransitionType != constants.TransitionTypeNone {
					softEdgeWidth := transitionStyle.SoftEdgeWidth
					if softEdgeWidth <= 0.001 {
						softEdgeWidth = 0.001 // Prevent division by zero
					}
					normalizedPos := float32(0.0)

					// Use (N-1) as denominator to ensure pos reaches exactly 1.0 for discrete cells.
					// Guard against division by zero for layers with width/height of 1.
					safeWidth := float32(sourceWidth - 1)
					if safeWidth <= 0 {
						safeWidth = 1.0
					}
					safeHeight := float32(sourceHeight - 1)
					if safeHeight <= 0 {
						safeHeight = 1.0
					}

					// First, calculate a "forward" normalized position (0.0 to 1.0)
					switch transitionStyle.Direction {
					case constants.TransitionDirectionLeftToRight, constants.TransitionDirectionRightToLeft:
						normalizedPos = float32(sourceCol) / safeWidth
					case constants.TransitionDirectionTopToBottom, constants.TransitionDirectionBottomToTop:
						normalizedPos = float32(sourceRow) / safeHeight
					case constants.TransitionDirectionTopLeftToBottomRight, constants.TransitionDirectionBottomRightToTopLeft:
						normalizedPos = (float32(sourceCol) + float32(sourceRow)) / (safeWidth + safeHeight)
					case constants.TransitionDirectionTopRightToBottomLeft, constants.TransitionDirectionBottomLeftToTopRight:
						normalizedPos = (float32(sourceWidth-1-sourceCol) + float32(sourceRow)) / (safeWidth + safeHeight)
					}

					// Apply Blinds effect if active (turning the 0-1 range into a sawtooth 0-1 repeating pattern)
					if transitionStyle.TransitionType == constants.TransitionTypeBlinds {
						blindCount := float32(transitionStyle.BlindCount)
						if blindCount <= 0 {
							blindCount = 6
						}
						scaledPos := normalizedPos * blindCount
						blindIndex := int(scaledPos)
						if blindIndex >= int(blindCount) {
							blindIndex = int(blindCount) - 1
						}
						normalizedPos = scaledPos - float32(blindIndex)
					}

					// Apply Interlaced effect if active
					if transitionStyle.TransitionType == constants.TransitionTypeInterlaced {
						isEvenLine := false
						switch transitionStyle.Direction {
						case constants.TransitionDirectionTopToBottom, constants.TransitionDirectionBottomToTop:
							isEvenLine = sourceCol%2 == 0
						default:
							isEvenLine = sourceRow%2 == 0
						}
						if !isEvenLine {
							normalizedPos = 1.0 - normalizedPos
						}
					}

					// Now apply direction inversion for reverse directions
					switch transitionStyle.Direction {
					case constants.TransitionDirectionRightToLeft,
						constants.TransitionDirectionBottomToTop,
						constants.TransitionDirectionBottomRightToTopLeft,
						constants.TransitionDirectionBottomLeftToTopRight:
						normalizedPos = 1.0 - normalizedPos
					}

					// Clamp normalizedPos to [0, 1] to prevent overflow artifacts
					if normalizedPos < 0 {
						normalizedPos = 0
					}
					if normalizedPos > 1 {
						normalizedPos = 1
					}

					spatialAlpha := (1.0 - transitionProgress) * (1.0 + softEdgeWidth)
					if normalizedPos < spatialAlpha-softEdgeWidth {
						spatialMultiplier = 0.0
					} else if normalizedPos < spatialAlpha {
						spatialMultiplier = (normalizedPos - (spatialAlpha - softEdgeWidth)) / softEdgeWidth
					}
				}

				// 2. Calculate Final Effective Alpha for this cell
				// Final Alpha = Global Alpha * Spatial Multiplier * Local Cell Alpha
				effectiveAlpha := getEffectiveAlpha(layerAlpha, defaultFgAlpha, sourceEntry.AttributeEntry.ForegroundAlphaValue)
				effectiveAlpha *= spatialMultiplier
				backgroundEffectiveAlpha := getEffectiveAlpha(layerAlpha, defaultBgAlpha, sourceEntry.AttributeEntry.BackgroundAlphaValue)
				backgroundEffectiveAlpha *= spatialMultiplier

				if !shouldShowSource(effectiveAlpha, strategy, targetCol, targetRow) {
					targetCharacterMemory[targetRow][targetCol] = *targetEntry
					continue
				}

				targetCharacterMemory[targetRow][targetCol] = compositeCell(sourceEntry, targetEntry, effectiveAlpha, backgroundEffectiveAlpha, isOpaque, isBinaryAlpha, strategy, isFinalComposite)
			}
		}(currentRow)
	}
	wg.Wait()
}

/*
DrawLayerToScreen is a method which allows you to render a text layer to the visible terminal screen. In addition, the
following should be noted:

- If debug is enabled, this method does nothing since the terminal is virtual.

  - Once RestoreTerminalSettings has torn the screen down, this becomes a silent no-op instead of touching the freed
    screen, so it remains safe to call directly from a goroutine that outlives shutdown.

Example:

	DrawLayerToScreen(layerEntry, false)
*/
func DrawLayerToScreen(layerEntry *types.LayerEntryType, isForcedRefreshRequired bool) {
	// The layer may be one of the package's own, which other goroutines change under the UI lock.
	defer lockUIState()()
	commonResource.displayUpdate.Lock()
	defer commonResource.displayUpdate.Unlock()
	if commonResource.isTerminated {
		return
	}
	drawLayerToScreen(layerEntry, isForcedRefreshRequired)
}

/*
getCharacterToDraw is a method which allows you to obtain the rune that should be sent to the terminal for one cell of
a fully composited frame. Every narrow rune is returned unchanged, as is a double width rune whose right hand
neighbour is still its own placeholder. A double width rune whose placeholder has been lost is returned as a space
instead, so it can never be drawn across a neighbouring cell that now belongs to something else. In addition, the
following should be noted:

  - The placeholder is lost when the rune sits in the row's last column, so there is no cell to its right, or when
    the cell to its right no longer holds a space whose background colour matches the rune's, as happens when a
    higher layer such as a dialog covers only that second cell during compositing.

  - The check is needed because tcell always paints a double width rune across two columns and then skips the
    second one, so a dialog border composited into that second cell would otherwise never reach the screen and the
    glyph would appear on top of the dialog.

  - The row is only read, never modified, so the stored layers keep their wide runes and the row draws correctly
    again once whatever covered the placeholder is removed.

Example:

	character := getCharacterToDraw(layerEntry.CharacterMemory[row], column)
*/
func getCharacterToDraw(characterRow []types.CharacterEntryType, xLocation int) rune {
	character := characterRow[xLocation].Character
	if stringformat.GetWidthOfRuneWhenPrinted(character) != 2 {
		return character
	}
	placeholderXLocation := xLocation + 1
	if placeholderXLocation >= len(characterRow) {
		return ' '
	}
	placeholderEntry := characterRow[placeholderXLocation]
	if placeholderEntry.Character != ' ' ||
		placeholderEntry.AttributeEntry.BackgroundColor != characterRow[xLocation].AttributeEntry.BackgroundColor {
		return ' '
	}
	return character
}

/*
drawLayerToScreen is a method which allows you to render a text layer to the visible terminal screen without acquiring
displayUpdate itself. Each cell is sent to tcell with the colours and styles stored for it, and the layer passed in is
never modified. In addition, the following should be noted:

  - Callers must already hold commonResource.displayUpdate and must have already confirmed
    commonResource.isTerminated is false, since this method assumes both and performs neither check itself. It exists
    only so that UpdateDisplay, which already holds the lock for the duration of a full render pass, and the exported
    DrawLayerToScreen, which acquires it fresh for direct callers, can share one implementation without one of them
    deadlocking on a re-entrant Lock call.

  - A double width rune whose placeholder cell was covered by something else is drawn as a space with the rune's own
    attributes, as decided by getCharacterToDraw, so it cannot paint over the content that covered it.

  - If there is no backend, this method does nothing.

  - A backend that draws pixel tiles also receives the piece of an image each cell shows, after the cell itself.
    Every other backend receives only the cells, whose block-character picture stands in for the image.

Example:

	drawLayerToScreen(layerEntry, false)
*/
func drawLayerToScreen(layerEntry *types.LayerEntryType, isForcedRefreshRequired bool) {
	if commonResource.backend != nil {
		tileBackend, isTileSupported := backend.GetPixelTileBackend(commonResource.backend)
		width := layerEntry.Width
		height := layerEntry.Height
		// Every cell is blitted, including the blank placeholder cell that putRune writes after a wide rune.
		// tcell dirty-tracks per column, so the placeholder must still reach SetContent or the column it
		// occupies can be left showing stale content. Do not skip placeholder cells here.
		for currentRow := 0; currentRow < height; currentRow++ {
			characterRow := layerEntry.CharacterMemory[currentRow][:width]
			for currentCharacter := 0; currentCharacter < width; currentCharacter++ {
				character := getCharacterToDraw(characterRow, currentCharacter)
				commonResource.backend.SetCell(currentCharacter, currentRow, character,
					characterRow[currentCharacter].AttributeEntry)
				if isTileSupported && characterRow[currentCharacter].ImageTile.IsPresent() {
					tileBackend.SetCellImageTile(currentCharacter, currentRow, characterRow[currentCharacter].ImageTile)
				}
			}
		}
		commonResource.backend.Show(isForcedRefreshRequired)
	}
}

/*
GetOs is a method which allows you to obtain the name of the operating system currently running.

Example:

	osName := GetOs()
*/
func GetOs() string {
	switch runtime.GOOS {
	case "windows":
		return constants.OS_WINDOWS
	case "linux":
		return constants.OS_LINUX
	case "darwin":
		return constants.OS_MAC
	default:
		return constants.OS_OTHER
	}
}
