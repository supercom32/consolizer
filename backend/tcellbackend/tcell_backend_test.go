package tcellbackend

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/types"
)

/*
eventTimeout is how long a test waits for an event the backend should deliver at once.
*/
const eventTimeout = 2 * time.Second

/*
newInitializedSimulationBackend is a constructor which allows you to create a tcell backend over an 80 by 25 tcell
simulation screen, initialize it, and finish it when the test ends.

Example:

	terminal, simulationScreen := newInitializedSimulationBackend(test)
*/
func newInitializedSimulationBackend(test *testing.T) (*BackendType, tcell.SimulationScreen) {
	test.Helper()
	simulationScreen := tcell.NewSimulationScreen("UTF-8")
	terminal := NewWithScreen(simulationScreen)
	if err := terminal.Init(); err != nil {
		test.Fatalf("could not initialize the tcell backend: %v", err)
	}
	simulationScreen.SetSize(80, 25)
	test.Cleanup(terminal.Fini)
	return terminal, simulationScreen
}

/*
pollEventWithTimeout is a method which allows you to call PollEvent on another goroutine and obtain its result,
failing the test if it does not return within eventTimeout.

Example:

	event := pollEventWithTimeout(test, terminal)
*/
func pollEventWithTimeout(test *testing.T, terminal *BackendType) backend.Event {
	test.Helper()
	events := make(chan backend.Event, 1)
	go func() { events <- terminal.PollEvent() }()
	select {
	case event := <-events:
		return event
	case <-time.After(eventTimeout):
		test.Fatalf("PollEvent did not return within %v", eventTimeout)
		return nil
	}
}

/*
TestTcellBackendLifecycle is a test which allows you to verify that the backend can only be initialized once, that
Fini can be called more than once, and that before Init and after Fini every method is a harmless no-op, with
PollEvent returning an InterruptEvent at once.

Example:

	Expected inputs and outputs:
	    before Init -> Size (0, 0), PollEvent InterruptEvent{}, SetCell, Show and PostInterrupt do nothing
	    Init -> nil, then a second Init -> an error
	    Fini twice -> no panic; then Init -> an error, Size (0, 0), PollEvent InterruptEvent{}
*/
func TestTcellBackendLifecycle(test *testing.T) {
	terminal := NewWithScreen(tcell.NewSimulationScreen("UTF-8"))
	assertInactiveBackend(test, terminal, "before Init")
	if err := terminal.Init(); err != nil {
		test.Fatalf("Init failed: %v", err)
	}
	if err := terminal.Init(); err == nil {
		test.Errorf("a second Init should return an error")
	}
	terminal.Fini()
	terminal.Fini()
	if err := terminal.Init(); err == nil {
		test.Errorf("Init after Fini should return an error")
	}
	assertInactiveBackend(test, terminal, "after Fini")
}

/*
assertInactiveBackend is a method which allows you to fail the test unless every method of a backend that is not
initialized, or has been finished, behaves as a harmless no-op.

Example:

	assertInactiveBackend(test, terminal, "after Fini")
*/
func assertInactiveBackend(test *testing.T, terminal *BackendType, description string) {
	test.Helper()
	if columns, rows := terminal.Size(); columns != 0 || rows != 0 {
		test.Errorf("%s: Size returned (%d, %d), expected (0, 0)", description, columns, rows)
	}
	terminal.SetCell(0, 0, 'A', types.NewAttributeEntry())
	terminal.Show(true)
	terminal.PostInterrupt()
	if event := pollEventWithTimeout(test, terminal); event != (backend.InterruptEvent{}) {
		test.Errorf("%s: PollEvent returned %#v, expected an InterruptEvent", description, event)
	}
	if capabilities := terminal.Capabilities(); capabilities.IsTrueColor {
		test.Errorf("%s: Capabilities reported true color", description)
	}
}

/*
TestTcellBackendSetCellDrawsCharacterAndStyle is a test which allows you to verify that SetCell writes the rune and
the style consolizer has always sent, that it reaches the screen only on Show, and that writes outside the screen are
ignored.

Example:

	Expected inputs and outputs:
	    SetCell(2, 1, 'X', fg RGB(255, 0, 0), bg palette 4, bold, underline) then Show
	        -> cell (2, 1) holds 'X' with foreground 0x3_00ff0000, background palette 4, bold and underline set
	    SetCell(-1, 0), SetCell(80, 0), SetCell(0, 25) -> ignored, no panic
	    SetCell(5, 5, 'Y') without Show -> cell (5, 5) of the shown frame is unchanged
*/
func TestTcellBackendSetCellDrawsCharacterAndStyle(test *testing.T) {
	terminal, simulationScreen := newInitializedSimulationBackend(test)
	attribute := types.NewAttributeEntry()
	attribute.ForegroundColor = constants.NewRGBColor(255, 0, 0)
	attribute.BackgroundColor = constants.PaletteColor(4)
	attribute.IsBold = true
	attribute.IsUnderlined = true
	terminal.SetCell(2, 1, 'X', attribute)
	terminal.SetCell(-1, 0, 'Z', attribute)
	terminal.SetCell(80, 0, 'Z', attribute)
	terminal.SetCell(0, 25, 'Z', attribute)
	terminal.Show(false)
	terminal.SetCell(5, 5, 'Y', attribute)
	cells, width, _ := simulationScreen.GetContents()
	drawnCell := cells[1*width+2]
	if string(drawnCell.Runes) != "X" {
		test.Fatalf("cell (2, 1) holds %q, expected \"X\"", string(drawnCell.Runes))
	}
	foregroundColor, backgroundColor, attributeMask := drawnCell.Style.Decompose()
	if uint64(foregroundColor) != uint64(attribute.ForegroundColor) ||
		uint64(backgroundColor) != uint64(attribute.BackgroundColor) {
		test.Errorf("cell (2, 1) has colors 0x%x and 0x%x, expected 0x%x and 0x%x", uint64(foregroundColor),
			uint64(backgroundColor), uint64(attribute.ForegroundColor), uint64(attribute.BackgroundColor))
	}
	if attributeMask&tcell.AttrBold == 0 || attributeMask&tcell.AttrUnderline == 0 ||
		attributeMask&(tcell.AttrBlink|tcell.AttrReverse) != 0 {
		test.Errorf("cell (2, 1) has attributes 0x%x, expected bold and underline only", attributeMask)
	}
	if expectedStyle := getCellStyle(attribute); drawnCell.Style != expectedStyle {
		test.Errorf("cell (2, 1) style %#v differs from getCellStyle's %#v", drawnCell.Style, expectedStyle)
	}
	if string(cells[5*width+5].Runes) == "Y" {
		test.Errorf("cell (5, 5) shows a write that was never published with Show")
	}
}

/*
TestTcellBackendSizeFollowsScreen is a test which allows you to verify that Size reports the screen's current size.

Example:

	Expected inputs and outputs:
	    simulation screen 80x25 -> (80, 25); after SetSize(132, 50) -> (132, 50)
*/
func TestTcellBackendSizeFollowsScreen(test *testing.T) {
	terminal, simulationScreen := newInitializedSimulationBackend(test)
	if columns, rows := terminal.Size(); columns != 80 || rows != 25 {
		test.Errorf("Size returned (%d, %d), expected (80, 25)", columns, rows)
	}
	simulationScreen.SetSize(132, 50)
	if columns, rows := terminal.Size(); columns != 132 || rows != 50 {
		test.Errorf("Size returned (%d, %d), expected (132, 50)", columns, rows)
	}
}

/*
TestTcellBackendTranslatesEvents is a test which allows you to verify that key, mouse, resize, and interrupt events
from tcell reach PollEvent translated into backend events, and that events consolizer does not use are skipped.

Example:

	Expected inputs and outputs:
	    tcell KeyRune 'a' with Alt -> KeyEvent{Keystroke: "a", Modifiers: ModAlt}
	    tcell KeyUp with Shift -> KeyEvent{Keystroke: "shift+up", Modifiers: ModShift}
	    tcell mouse (10, 4) Button1|WheelUp with Ctrl -> MouseEvent{10, 4, -1, -1, Button1, ModCtrl, "Up"}
	    tcell mouse (3, 2) WheelLeft -> MouseEvent{3, 2, -1, -1, ButtonNone, ModNone, "Left"}
	    tcell focus event (skipped), then resize 100x40 -> ResizeEvent{100, 40}
	    PostInterrupt -> InterruptEvent{}
*/
func TestTcellBackendTranslatesEvents(test *testing.T) {
	terminal, simulationScreen := newInitializedSimulationBackend(test)
	drainStartupEvents(test, terminal)
	expectations := []struct {
		inject   func()
		expected backend.Event
	}{
		{func() { simulationScreen.InjectKey(tcell.KeyRune, 'a', tcell.ModAlt) },
			backend.KeyEvent{Keystroke: []rune("a"), Modifiers: backend.ModAlt}},
		{func() { simulationScreen.InjectKey(tcell.KeyUp, 0, tcell.ModShift) },
			backend.KeyEvent{Keystroke: []rune("shift+up"), Modifiers: backend.ModShift}},
		{func() { simulationScreen.InjectMouse(10, 4, tcell.Button1|tcell.WheelUp, tcell.ModCtrl) },
			backend.MouseEvent{Column: 10, Row: 4, SubCellX: -1, SubCellY: -1, Buttons: backend.Button1,
				Modifiers: backend.ModCtrl, WheelState: backend.WheelUp}},
		{func() { simulationScreen.InjectMouse(3, 2, tcell.WheelLeft, tcell.ModNone) },
			backend.MouseEvent{Column: 3, Row: 2, SubCellX: -1, SubCellY: -1, Buttons: backend.ButtonNone,
				WheelState: backend.WheelLeft}},
		{func() {
			_ = simulationScreen.PostEvent(tcell.NewEventFocus(true))
			_ = simulationScreen.PostEvent(tcell.NewEventResize(100, 40))
		}, backend.ResizeEvent{Columns: 100, Rows: 40}},
		{terminal.PostInterrupt, backend.InterruptEvent{}},
	}
	for expectationIndex, expectation := range expectations {
		expectation.inject()
		if obtainedEvent := pollEventWithTimeout(test, terminal); !reflect.DeepEqual(obtainedEvent,
			expectation.expected) {
			test.Errorf("event %d: obtained %#v, expected %#v", expectationIndex, obtainedEvent, expectation.expected)
		}
	}
}

/*
drainStartupEvents is a method which allows you to discard the events a freshly initialized simulation screen posts
by itself, such as its initial resize, so a test sees only the events it injects. An interrupt is posted as a marker
and everything up to it is discarded.

Example:

	drainStartupEvents(test, terminal)
*/
func drainStartupEvents(test *testing.T, terminal *BackendType) {
	test.Helper()
	terminal.PostInterrupt()
	for {
		if _, isInterrupt := pollEventWithTimeout(test, terminal).(backend.InterruptEvent); isInterrupt {
			return
		}
	}
}

/*
TestTcellBackendPostInterruptWakesPollEventFromAnotherGoroutine is a test which allows you to verify that a PollEvent
call that is already waiting returns an InterruptEvent when another goroutine calls PostInterrupt, and that a waiting
PollEvent also returns an InterruptEvent when the backend is finished.

Example:

	Expected inputs and outputs:
	    PollEvent waiting, then PostInterrupt from another goroutine -> InterruptEvent{}
	    PollEvent waiting, then Fini -> InterruptEvent{}
*/
func TestTcellBackendPostInterruptWakesPollEventFromAnotherGoroutine(test *testing.T) {
	terminal, _ := newInitializedSimulationBackend(test)
	drainStartupEvents(test, terminal)
	for _, wake := range []func(){terminal.PostInterrupt, terminal.Fini} {
		events := make(chan backend.Event, 1)
		go func() { events <- terminal.PollEvent() }()
		time.Sleep(20 * time.Millisecond)
		go wake()
		select {
		case event := <-events:
			if event != (backend.InterruptEvent{}) {
				test.Errorf("a waiting PollEvent returned %#v, expected an InterruptEvent", event)
			}
		case <-time.After(eventTimeout):
			test.Fatalf("a waiting PollEvent was not woken within %v", eventTimeout)
		}
	}
}

/*
TestTcellBackendCapabilities is a test which allows you to verify that the terminal backend reports true color only
when tcell reports 24-bit color, always attempts blinking, and never draws italic or pixel tiles.

Example:

	Expected inputs and outputs:
	    simulation screen (256 colors) -> {IsTrueColor: false, IsBlinkSupported: true, IsItalicSupported: false,
	                                       IsPixelTileSupported: false}
*/
func TestTcellBackendCapabilities(test *testing.T) {
	terminal, _ := newInitializedSimulationBackend(test)
	expectedCapabilities := backend.CapabilitiesType{IsBlinkSupported: true}
	if obtainedCapabilities := terminal.Capabilities(); obtainedCapabilities != expectedCapabilities {
		test.Errorf("Capabilities returned %#v, expected %#v", obtainedCapabilities, expectedCapabilities)
	}
}

/*
TestTcellBackendImplementsBackend is a test which allows you to verify at compile time that BackendType implements
backend.Backend.

Example:

	Expected inputs and outputs:
	    var _ backend.Backend = New() -> compiles
*/
func TestTcellBackendImplementsBackend(test *testing.T) {
	var _ backend.Backend = New()
}

/*
TestSetTrueColorForcedOnlyBeforeInit is a test which allows you to verify that true color can be forced before Init,
and that an error is returned once the backend is initialized or finished.

Example:

	Expected inputs and outputs:
	    before Init -> SetTrueColorForced(true) returns nil
	    after Init -> SetTrueColorForced(true) returns an error
	    after Fini -> SetTrueColorForced(false) returns an error
*/
func TestSetTrueColorForcedOnlyBeforeInit(test *testing.T) {
	terminal := NewWithScreen(tcell.NewSimulationScreen("UTF-8"))
	if err := terminal.SetTrueColorForced(true); err != nil {
		test.Errorf("SetTrueColorForced before Init returned %v, expected nil", err)
	}
	if err := terminal.Init(); err != nil {
		test.Fatalf("Init failed: %v", err)
	}
	if err := terminal.SetTrueColorForced(true); err == nil {
		test.Errorf("SetTrueColorForced after Init returned nil, expected an error")
	}
	terminal.Fini()
	if err := terminal.SetTrueColorForced(false); err == nil {
		test.Errorf("SetTrueColorForced after Fini returned nil, expected an error")
	}
}

/*
TestApplyTrueColorOverride is a test which allows you to verify that applyTrueColorOverride sets TCELL_TRUECOLOR to
"enable" only when forcing is asked for and the variable has no value, and that the returned function puts the
variable back exactly as it was.

Example:

	Expected inputs and outputs:
	    isForced false, variable unset -> unset while applied, unset after restoring
	    isForced true, variable unset -> "enable" while applied, unset after restoring
	    isForced true, variable set to "" -> "enable" while applied, set to "" after restoring
	    isForced true, variable "disable" -> "disable" while applied, "disable" after restoring
*/
func TestApplyTrueColorOverride(test *testing.T) {
	cases := []struct {
		name                 string
		isForced             bool
		originalValue        string
		isOriginallySet      bool
		expectedAppliedValue string
		isExpectedAppliedSet bool
	}{
		{"not forced", false, "", false, "", false},
		{"forced and unset", true, "", false, "enable", true},
		{"forced and empty", true, "", true, "enable", true},
		{"forced and disabled", true, "disable", true, "disable", true},
	}
	for _, currentCase := range cases {
		test.Run(currentCase.name, func(test *testing.T) {
			test.Setenv(trueColorOverrideVariable, currentCase.originalValue)
			if !currentCase.isOriginallySet {
				if err := os.Unsetenv(trueColorOverrideVariable); err != nil {
					test.Fatalf("could not unset %s: %v", trueColorOverrideVariable, err)
				}
			}
			restoreEnvironment := applyTrueColorOverride(currentCase.isForced)
			value, isSet := os.LookupEnv(trueColorOverrideVariable)
			if value != currentCase.expectedAppliedValue || isSet != currentCase.isExpectedAppliedSet {
				test.Errorf("while applied, %s is (%q, set %v), expected (%q, set %v)", trueColorOverrideVariable,
					value, isSet, currentCase.expectedAppliedValue, currentCase.isExpectedAppliedSet)
			}
			restoreEnvironment()
			value, isSet = os.LookupEnv(trueColorOverrideVariable)
			if value != currentCase.originalValue || isSet != currentCase.isOriginallySet {
				test.Errorf("after restoring, %s is (%q, set %v), expected (%q, set %v)", trueColorOverrideVariable,
					value, isSet, currentCase.originalValue, currentCase.isOriginallySet)
			}
		})
	}
}

/*
TestGetTrueColorWarning is a test which allows you to verify that the backend warns about a terminal without 24-bit
color only while it is initialized, and not when the user asked for fewer colors.

Example:

	Expected inputs and outputs:
	    before Init -> ""
	    initialized simulation screen reporting 256 colors, TERM "xterm-256color"
	        -> mentions "TERM=\"xterm-256color\"", "256 colors", and "COLORTERM=truecolor"
	    the same with NO_COLOR "1" -> ""
	    the same with TCELL_TRUECOLOR "disable" -> ""
	    after Fini -> ""
*/
func TestGetTrueColorWarning(test *testing.T) {
	test.Setenv("TERM", "xterm-256color")
	test.Setenv(noColorVariable, "")
	test.Setenv(trueColorOverrideVariable, "")
	terminal := NewWithScreen(tcell.NewSimulationScreen("UTF-8"))
	if warning := terminal.GetTrueColorWarning(); warning != "" {
		test.Errorf("before Init, GetTrueColorWarning returned %q, expected nothing", warning)
	}
	if err := terminal.Init(); err != nil {
		test.Fatalf("Init failed: %v", err)
	}
	warning := terminal.GetTrueColorWarning()
	for _, expectedText := range []string{`TERM="xterm-256color"`, "256 colors", "COLORTERM=truecolor"} {
		if !strings.Contains(warning, expectedText) {
			test.Errorf("GetTrueColorWarning returned %q, expected it to mention %q", warning, expectedText)
		}
	}
	test.Setenv(noColorVariable, "1")
	if warning := terminal.GetTrueColorWarning(); warning != "" {
		test.Errorf("with NO_COLOR set, GetTrueColorWarning returned %q, expected nothing", warning)
	}
	test.Setenv(noColorVariable, "")
	test.Setenv(trueColorOverrideVariable, "disable")
	if warning := terminal.GetTrueColorWarning(); warning != "" {
		test.Errorf("with TCELL_TRUECOLOR=disable, GetTrueColorWarning returned %q, expected nothing", warning)
	}
	test.Setenv(trueColorOverrideVariable, "")
	terminal.Fini()
	if warning := terminal.GetTrueColorWarning(); warning != "" {
		test.Errorf("after Fini, GetTrueColorWarning returned %q, expected nothing", warning)
	}
}
