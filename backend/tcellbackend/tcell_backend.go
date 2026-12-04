package tcellbackend

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/types"
)

/*
trueColorCount is the number of colors tcell reports for a terminal that can show any 24-bit RGB color.
*/
const trueColorCount = 1 << 24

/*
trueColorOverrideVariable is the environment variable tcell reads when it opens a terminal: "disable" turns 24-bit
color off, and any other value that is not empty turns it on, whatever the terminal's description says.
*/
const trueColorOverrideVariable = "TCELL_TRUECOLOR"

/*
noColorVariable is the environment variable that, when it is not empty, asks programs to draw without color. tcell
honors it by reporting no colors at all.
*/
const noColorVariable = "NO_COLOR"

/*
buttonBits holds every tcell mouse button bit, Button1 through Button8. tcell reports wheel movement in higher bits,
which are not buttons.
*/
const buttonBits = tcell.Button1 | tcell.Button2 | tcell.Button3 | tcell.Button4 | tcell.Button5 | tcell.Button6 |
	tcell.Button7 | tcell.Button8

/*
BackendType is a class which allows you to draw consolizer's cells in a terminal, and read the terminal's input,
through tcell. It implements backend.Backend. In addition, the following should be noted:

  - A BackendType is used for one session: once Fini has run, Init returns an error and every other method does
    nothing. Create a new one for a new session.

  - SetCell, Show, and Fini must not be called at the same time as one another, as backend.Backend requires.
    PollEvent and PostInterrupt may be called at any time, including during Fini.
*/
type BackendType struct {
	mutex             sync.Mutex
	screen            tcell.Screen
	isInitialized     bool
	isFinished        bool
	isTrueColorForced bool
}

/*
New is a constructor which allows you to create a backend for the terminal the program is running in. The terminal is
opened by Init, not here.

Example:

	terminal := tcellbackend.New()
	if err := terminal.Init(); err != nil {
		return err
	}
*/
func New() *BackendType {
	return &BackendType{}
}

/*
NewWithScreen is a constructor which allows you to create a backend that draws on a tcell screen you supply, such as
tcell's simulation screen in a test. Init calls the screen's own Init, so pass a screen that has not been initialized.

Example:

	simulationScreen := tcell.NewSimulationScreen("UTF-8")
	terminal := tcellbackend.NewWithScreen(simulationScreen)
*/
func NewWithScreen(screen tcell.Screen) *BackendType {
	return &BackendType{screen: screen}
}

/*
Init is a method which allows you to open the terminal, or initialize the supplied screen, and turn on mouse
reporting. An error is returned if the backend was already initialized or finished, or if tcell cannot open the
terminal, in which case nothing needs to be cleaned up.

Example:

	if err := terminal.Init(); err != nil {
		return err
	}
*/
func (shared *BackendType) Init() error {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	if shared.isFinished {
		return errors.New("the tcell backend has already been finished; create a new one for a new session")
	}
	if shared.isInitialized {
		return errors.New("the tcell backend is already initialized")
	}
	screen := shared.screen
	if screen == nil {
		restoreEnvironment := applyTrueColorOverride(shared.isTrueColorForced)
		defer restoreEnvironment()
		newScreen, err := tcell.NewScreen()
		if err != nil {
			return err
		}
		screen = newScreen
	}
	if err := screen.Init(); err != nil {
		return err
	}
	screen.EnableMouse()
	shared.screen = screen
	shared.isInitialized = true
	return nil
}

/*
SetTrueColorForced is a method which allows you to make Init use 24-bit color even when the terminal does not say it
supports it, as often happens over SSH, where the COLORTERM variable that announces 24-bit color is not passed on.
Without it, such a terminal is quietly limited to the colors its description lists, usually 256. An error is returned
if the backend has already been initialized or finished. In addition, the following should be noted:

  - Forcing works by setting TCELL_TRUECOLOR to "enable" while Init opens the terminal, and putting the variable back
    afterwards, so programs started later do not inherit it.

  - A TCELL_TRUECOLOR value the user has set is left alone, so a user can still turn 24-bit color off with
    TCELL_TRUECOLOR=disable.

  - A terminal that cannot show 24-bit color shows wrong colors, or none, when it is forced, so only force it when
    the program's users are known to have terminals that can.

  - It has no effect on a backend created with NewWithScreen, since that screen has already read its terminal
    description.

Example:

	terminal := tcellbackend.New()
	if err := terminal.SetTrueColorForced(true); err != nil {
		return err
	}
*/
func (shared *BackendType) SetTrueColorForced(isForced bool) error {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	if shared.isInitialized || shared.isFinished {
		return errors.New("true color can only be forced before the tcell backend is initialized")
	}
	shared.isTrueColorForced = isForced
	return nil
}

/*
GetTrueColorWarning is a method which allows you to obtain a message telling the user that the terminal is not using
24-bit color and how to turn it on, or an empty string when there is nothing to warn about. There is nothing to warn
about when the terminal uses 24-bit color, when the backend is not initialized or has been finished, or when the user
asked for fewer colors by setting NO_COLOR, or TCELL_TRUECOLOR to "disable".

Example:

	if warning := terminal.GetTrueColorWarning(); warning != "" {
		fmt.Fprintln(os.Stderr, warning)
	}
*/
func (shared *BackendType) GetTrueColorWarning() string {
	screen, isActive := shared.getActiveScreen()
	if !isActive || os.Getenv(noColorVariable) != "" || os.Getenv(trueColorOverrideVariable) == "disable" {
		return ""
	}
	colorCount := screen.Colors()
	if colorCount >= trueColorCount {
		return ""
	}
	return fmt.Sprintf("24-bit color was not detected for this terminal (TERM=%q), so only %d colors were used. "+
		"If the terminal supports 24-bit color, as most modern terminals do, set COLORTERM=truecolor before "+
		"starting the program; over SSH this variable is usually not passed on.", os.Getenv("TERM"), colorCount)
}

/*
Fini is a method which allows you to restore the terminal: mouse reporting is turned off, the screen is cleared, and
the terminal is returned to the state it was in before Init. It does nothing if the backend was never initialized or
has already been finished.

Example:

	terminal.Fini()
*/
func (shared *BackendType) Fini() {
	shared.mutex.Lock()
	screen := shared.screen
	isActive := shared.isInitialized && !shared.isFinished
	shared.isFinished = true
	shared.mutex.Unlock()
	if !isActive {
		return
	}
	screen.DisableMouse()
	screen.Clear()
	screen.Sync()
	_ = screen.Suspend()
	screen.Fini()
}

/*
Size is a method which allows you to obtain the terminal's current size in cells, or 0 by 0 if the backend is not
initialized or has been finished.

Example:

	columns, rows := terminal.Size()
*/
func (shared *BackendType) Size() (int, int) {
	screen, isActive := shared.getActiveScreen()
	if !isActive {
		return 0, 0
	}
	return screen.Size()
}

/*
SetCell is a method which allows you to write one cell of the next frame with its foreground and background colors,
and its blink, bold, reverse, and underline styles. A write outside the terminal is ignored, as is any write when the
backend is not initialized or has been finished. In addition, the following should be noted:

  - Colors are passed to tcell with a plain cast, since constants.ColorType has tcell's bit layout.

  - Italic and the transparency attributes are not sent to the terminal, as consolizer has never sent them;
    Capabilities reports italic as unsupported.

Example:

	terminal.SetCell(0, 0, 'A', attributeEntry)
*/
func (shared *BackendType) SetCell(column int, row int, character rune, attribute types.AttributeEntryType) {
	screen, isActive := shared.getActiveScreen()
	if !isActive {
		return
	}
	screen.SetContent(column, row, character, nil, getCellStyle(attribute))
}

/*
Show is a method which allows you to send every cell written since the last Show to the terminal. When isForcedSync is
true, the whole terminal is redrawn first, which repairs anything another program wrote over it.

Example:

	terminal.Show(false)
*/
func (shared *BackendType) Show(isForcedSync bool) {
	screen, isActive := shared.getActiveScreen()
	if !isActive {
		return
	}
	if isForcedSync {
		screen.Sync()
	}
	screen.Show()
}

/*
PollEvent is a method which allows you to wait for the next key, mouse, resize, or interrupt event from the terminal,
translated into a backend event. Terminal events consolizer does not use, such as focus or paste events, are skipped.
An InterruptEvent is returned at once if the backend is not initialized, and as soon as it is finished.

Example:

	event := terminal.PollEvent()
*/
func (shared *BackendType) PollEvent() backend.Event {
	for {
		screen, isActive := shared.getActiveScreen()
		if !isActive {
			return backend.InterruptEvent{}
		}
		event := screen.PollEvent()
		if event == nil {
			return backend.InterruptEvent{}
		}
		if translatedEvent, isTranslated := translateEvent(event); isTranslated {
			return translatedEvent
		}
	}
}

/*
PostInterrupt is a method which allows you to make a waiting PollEvent, or the next one, return an InterruptEvent. It
can be called from any goroutine, and does nothing if the backend is not initialized or has been finished.

Example:

	terminal.PostInterrupt()
*/
func (shared *BackendType) PostInterrupt() {
	screen, isActive := shared.getActiveScreen()
	if !isActive {
		return
	}
	_ = screen.PostEvent(tcell.NewEventInterrupt(nil))
}

/*
Capabilities is a method which allows you to find out which optional features the terminal backend draws. True color
is reported when the terminal can show 24-bit color, blinking is always attempted, and italic and pixel tiles are
never drawn.

Example:

	capabilities := terminal.Capabilities()
*/
func (shared *BackendType) Capabilities() backend.CapabilitiesType {
	capabilities := backend.CapabilitiesType{IsBlinkSupported: true}
	if screen, isActive := shared.getActiveScreen(); isActive {
		capabilities.IsTrueColor = screen.Colors() >= trueColorCount
	}
	return capabilities
}

/*
getActiveScreen is a method which allows you to obtain the tcell screen, and whether the backend is initialized and
not yet finished.

Example:

	screen, isActive := shared.getActiveScreen()
*/
func (shared *BackendType) getActiveScreen() (tcell.Screen, bool) {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	return shared.screen, shared.isInitialized && !shared.isFinished
}

/*
applyTrueColorOverride is a method which allows you to set TCELL_TRUECOLOR to "enable", so that tcell opens the
terminal with 24-bit color, and obtain a function that puts the variable back as it was. Nothing is changed, and the
returned function does nothing, when isForced is false or the variable already has a value.

Example:

	restoreEnvironment := applyTrueColorOverride(true)
	defer restoreEnvironment()
*/
func applyTrueColorOverride(isForced bool) func() {
	originalValue, isOriginallySet := os.LookupEnv(trueColorOverrideVariable)
	if !isForced || originalValue != "" {
		return func() {}
	}
	if err := os.Setenv(trueColorOverrideVariable, "enable"); err != nil {
		return func() {}
	}
	return func() {
		if isOriginallySet {
			_ = os.Setenv(trueColorOverrideVariable, originalValue)
		} else {
			_ = os.Unsetenv(trueColorOverrideVariable)
		}
	}
}

/*
getCellStyle is a method which allows you to build the tcell style for a cell's attributes, exactly as consolizer has
always built it.

Example:

	style := getCellStyle(attributeEntry)
*/
func getCellStyle(attribute types.AttributeEntryType) tcell.Style {
	style := tcell.StyleDefault
	style = style.Foreground(tcell.Color(attribute.ForegroundColor))
	style = style.Background(tcell.Color(attribute.BackgroundColor))
	style = style.Blink(attribute.IsBlinking)
	style = style.Bold(attribute.IsBold)
	style = style.Reverse(attribute.IsReversed)
	style = style.Underline(attribute.IsUnderlined)
	return style
}

/*
TranslateEvent is a method which allows you to obtain the backend event the tcell backend delivers for a tcell event,
such as the key name it gives a key press. It is useful for feeding the same input to another backend, for example a
memory backend in a test. The second return value is false for an event the backend does not deliver.

Example:

	translatedEvent, isTranslated := tcellbackend.TranslateEvent(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
*/
func TranslateEvent(event tcell.Event) (backend.Event, bool) {
	return translateEvent(event)
}

/*
translateEvent is a method which allows you to translate a tcell event into a backend event. The second return value
is false for an event consolizer does not use.

Example:

	translatedEvent, isTranslated := translateEvent(event)
*/
func translateEvent(event tcell.Event) (backend.Event, bool) {
	switch typedEvent := event.(type) {
	case *tcell.EventKey:
		return translateKeyEvent(typedEvent), true
	case *tcell.EventMouse:
		return translateMouseEvent(typedEvent), true
	case *tcell.EventResize:
		columns, rows := typedEvent.Size()
		return backend.ResizeEvent{Columns: columns, Rows: rows}, true
	case *tcell.EventInterrupt:
		return backend.InterruptEvent{}, true
	default:
		return nil, false
	}
}

/*
translateKeyEvent is a method which allows you to translate a tcell key event into a backend key event. A character
key becomes that single rune, and any other key becomes tcell's name for it in lower case, such as "enter" or
"shift+up". This is the translation the key-name contract records.

Example:

	keyEvent := translateKeyEvent(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone))
	// keyEvent.Keystroke is "down".
*/
func translateKeyEvent(event *tcell.EventKey) backend.KeyEvent {
	keyEvent := backend.KeyEvent{Modifiers: backend.ModifierMask(event.Modifiers())}
	if strings.Contains(event.Name(), "Rune") {
		keyEvent.Keystroke = []rune{event.Rune()}
	} else {
		keyEvent.Keystroke = []rune(strings.ToLower(event.Name()))
	}
	return keyEvent
}

/*
translateMouseEvent is a method which allows you to translate a tcell mouse event into a backend mouse event. Only the
button bits are kept in Buttons, and wheel movement is reported in WheelState, with up taking precedence over down,
left, and right if tcell reports more than one. A terminal cannot report where in a cell the pointer is, so SubCellX
and SubCellY are -1.

Example:

	mouseEvent := translateMouseEvent(tcell.NewEventMouse(10, 4, tcell.Button1, tcell.ModNone))
*/
func translateMouseEvent(event *tcell.EventMouse) backend.MouseEvent {
	column, row := event.Position()
	buttons := event.Buttons()
	wheelState := ""
	switch {
	case buttons&tcell.WheelUp != 0:
		wheelState = backend.WheelUp
	case buttons&tcell.WheelDown != 0:
		wheelState = backend.WheelDown
	case buttons&tcell.WheelLeft != 0:
		wheelState = backend.WheelLeft
	case buttons&tcell.WheelRight != 0:
		wheelState = backend.WheelRight
	}
	return backend.MouseEvent{
		Column:     column,
		Row:        row,
		SubCellX:   -1,
		SubCellY:   -1,
		Buttons:    backend.ButtonMask(buttons & buttonBits),
		Modifiers:  backend.ModifierMask(event.Modifiers()),
		WheelState: wheelState,
	}
}
