package memorybackend

import (
	"reflect"
	"testing"
	"time"

	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/types"
)

/*
eventTimeout is how long a test waits for an event the backend should deliver at once.
*/
const eventTimeout = 2 * time.Second

/*
newInitializedBackend is a constructor which allows you to create and initialize a memory backend of the given size,
finishing it when the test ends.

Example:

	display := newInitializedBackend(test, 10, 3)
*/
func newInitializedBackend(test *testing.T, columns int, rows int) *BackendType {
	test.Helper()
	display := New(columns, rows)
	if err := display.Init(); err != nil {
		test.Fatalf("Init failed: %v", err)
	}
	test.Cleanup(display.Fini)
	return display
}

/*
pollEventWithTimeout is a method which allows you to call PollEvent on another goroutine and obtain its result,
failing the test if it does not return within eventTimeout.

Example:

	event := pollEventWithTimeout(test, display)
*/
func pollEventWithTimeout(test *testing.T, display *BackendType) backend.Event {
	test.Helper()
	events := make(chan backend.Event, 1)
	go func() { events <- display.PollEvent() }()
	select {
	case event := <-events:
		return event
	case <-time.After(eventTimeout):
		test.Fatalf("PollEvent did not return within %v", eventTimeout)
		return nil
	}
}

/*
TestMemoryBackendLifecycle is a test which allows you to verify the backend's size rules, that it can only be
initialized once, that Fini can be called more than once, and that before Init and after Fini every method is a
harmless no-op.

Example:

	Expected inputs and outputs:
	    New(0, 0) -> Size after Init (80, 25)
	    New(0, 5).Init() -> an error naming the size; New(-1, 3).Init() -> an error
	    before Init -> Size (0, 0), PollEvent InterruptEvent{}, Resize an error
	    Init twice -> nil then an error; Fini twice -> no panic; Init after Fini -> an error
	    after Fini -> Size (0, 0), PollEvent InterruptEvent{}, SetCell and Show ignored, GetFrame still readable
*/
func TestMemoryBackendLifecycle(test *testing.T) {
	defaultSized := newInitializedBackend(test, 0, 0)
	if columns, rows := defaultSized.Size(); columns != DefaultColumns || rows != DefaultRows {
		test.Errorf("New(0, 0) has size (%d, %d), expected (%d, %d)", columns, rows, DefaultColumns, DefaultRows)
	}
	for _, size := range [][2]int{{0, 5}, {5, 0}, {-1, 3}} {
		if err := New(size[0], size[1]).Init(); err == nil {
			test.Errorf("Init of a %d by %d backend should return an error", size[0], size[1])
		}
	}
	display := New(4, 2)
	if columns, rows := display.Size(); columns != 0 || rows != 0 {
		test.Errorf("before Init, Size returned (%d, %d)", columns, rows)
	}
	if event := pollEventWithTimeout(test, display); event != (backend.InterruptEvent{}) {
		test.Errorf("before Init, PollEvent returned %#v", event)
	}
	if err := display.Resize(5, 5); err == nil {
		test.Errorf("Resize before Init should return an error")
	}
	if err := display.Init(); err != nil {
		test.Fatalf("Init failed: %v", err)
	}
	if err := display.Init(); err == nil {
		test.Errorf("a second Init should return an error")
	}
	display.SetCell(0, 0, 'A', types.NewAttributeEntry())
	display.Show(false)
	display.Fini()
	display.Fini()
	if err := display.Init(); err == nil {
		test.Errorf("Init after Fini should return an error")
	}
	display.SetCell(1, 0, 'B', types.NewAttributeEntry())
	display.Show(true)
	display.InjectKey("a", backend.ModNone)
	if columns, rows := display.Size(); columns != 0 || rows != 0 {
		test.Errorf("after Fini, Size returned (%d, %d)", columns, rows)
	}
	if event := pollEventWithTimeout(test, display); event != (backend.InterruptEvent{}) {
		test.Errorf("after Fini, PollEvent returned %#v", event)
	}
	if rowText := display.GetFrame().GetRowText(0); rowText != "A   " {
		test.Errorf("after Fini, the last frame reads %q, expected \"A   \"", rowText)
	}
	if showCount, syncCount := display.GetShowCount(); showCount != 1 || syncCount != 0 {
		test.Errorf("after Fini, the show counts are (%d, %d), expected (1, 0)", showCount, syncCount)
	}
}

/*
TestMemoryBackendShowPublishesWholeFrame is a test which allows you to verify that cells written with SetCell appear
in the captured frame only after Show, with their attributes, that writes outside the size are ignored, and that a
captured frame is a copy that later writes do not change.

Example:

	Expected inputs and outputs:
	    SetCell(0, 0, 'H'), SetCell(1, 0, 'i') before Show -> frame row 0 reads "     "
	    after Show -> row 0 reads "Hi   ", cell (0, 0) has the given attribute; show counts (1, 0)
	    SetCell(-1, 0), (5, 0), (0, 2) -> ignored
	    SetCell(0, 0, 'X') after capturing the frame -> the captured frame still reads "Hi   "
	    Show(true) -> show counts (2, 1)
*/
func TestMemoryBackendShowPublishesWholeFrame(test *testing.T) {
	display := newInitializedBackend(test, 5, 2)
	attribute := types.NewAttributeEntry()
	attribute.ForegroundColor = constants.NewRGBColor(1, 2, 3)
	attribute.IsBold = true
	display.SetCell(0, 0, 'H', attribute)
	display.SetCell(1, 0, 'i', attribute)
	display.SetCell(-1, 0, 'Z', attribute)
	display.SetCell(5, 0, 'Z', attribute)
	display.SetCell(0, 2, 'Z', attribute)
	if rowText := display.GetFrame().GetRowText(0); rowText != "     " {
		test.Errorf("before Show, row 0 reads %q", rowText)
	}
	display.Show(false)
	frame := display.GetFrame()
	if rowText := frame.GetRowText(0); rowText != "Hi   " {
		test.Errorf("after Show, row 0 reads %q, expected \"Hi   \"", rowText)
	}
	if cell, isFound := frame.GetCell(0, 0); !isFound || !reflect.DeepEqual(cell.Attribute, attribute) {
		test.Errorf("cell (0, 0) is %#v (found %t), expected the attribute that was written", cell, isFound)
	}
	if _, isFound := frame.GetCell(5, 0); isFound {
		test.Errorf("GetCell(5, 0) should report a cell outside the frame")
	}
	display.SetCell(0, 0, 'X', attribute)
	display.Show(true)
	if rowText := frame.GetRowText(0); rowText != "Hi   " {
		test.Errorf("a captured frame changed after later writes: row 0 reads %q", rowText)
	}
	if showCount, syncCount := display.GetShowCount(); showCount != 2 || syncCount != 1 {
		test.Errorf("the show counts are (%d, %d), expected (2, 1)", showCount, syncCount)
	}
	if !display.WaitForShowCount(2, time.Millisecond) || display.WaitForShowCount(3, 10*time.Millisecond) {
		test.Errorf("WaitForShowCount does not match the number of frames shown")
	}
}

/*
TestMemoryBackendRowTextSkipsWidePlaceholders is a test which allows you to verify that a wide rune is read once, with
its placeholder cell skipped, as a terminal draws it once across two columns.

Example:

	Expected inputs and outputs:
	    cells 'a', '中', ' ' placeholder, 'b', never written -> GetRowText "a中b " and GetText "a中b \n     "
*/
func TestMemoryBackendRowTextSkipsWidePlaceholders(test *testing.T) {
	display := newInitializedBackend(test, 5, 2)
	attribute := types.NewAttributeEntry()
	for column, character := range []rune{'a', '中', ' ', 'b'} {
		display.SetCell(column, 0, character, attribute)
	}
	display.Show(false)
	frame := display.GetFrame()
	if rowText := frame.GetRowText(0); rowText != "a中b " {
		test.Errorf("row 0 reads %q, expected \"a中b \"", rowText)
	}
	if text := frame.GetText(); text != "a中b \n     " {
		test.Errorf("the frame reads %q", text)
	}
	if rowText := frame.GetRowText(5); rowText != "" {
		test.Errorf("a row outside the frame reads %q, expected an empty string", rowText)
	}
}

/*
TestMemoryBackendDeliversInjectedEventsInOrder is a test which allows you to verify that injected events reach
PollEvent in the order they were injected, through each injection helper.

Example:

	Expected inputs and outputs:
	    InjectKey("enter", ModCtrl) -> KeyEvent{"enter", ModCtrl}
	    InjectText("a中") -> KeyEvent{"a"}, KeyEvent{"中"}
	    InjectClick(3, 1) -> MouseEvent{3, 1, -1, -1, Button1}, then MouseEvent{3, 1, -1, -1, ButtonNone}
	    InjectWheel(2, 0, WheelDown) -> MouseEvent{2, 0, -1, -1, ButtonNone, WheelState "Down"}
	    InjectEvent(CloseRequestedEvent{}) -> CloseRequestedEvent{}; PostInterrupt -> InterruptEvent{}
*/
func TestMemoryBackendDeliversInjectedEventsInOrder(test *testing.T) {
	display := newInitializedBackend(test, 10, 3)
	display.InjectKey("enter", backend.ModCtrl)
	display.InjectText("a中")
	display.InjectClick(3, 1)
	display.InjectWheel(2, 0, backend.WheelDown)
	display.InjectEvent(backend.CloseRequestedEvent{})
	display.PostInterrupt()
	expectedEvents := []backend.Event{
		backend.KeyEvent{Keystroke: []rune("enter"), Modifiers: backend.ModCtrl},
		backend.KeyEvent{Keystroke: []rune("a")},
		backend.KeyEvent{Keystroke: []rune("中")},
		backend.MouseEvent{Column: 3, Row: 1, SubCellX: -1, SubCellY: -1, Buttons: backend.Button1},
		backend.MouseEvent{Column: 3, Row: 1, SubCellX: -1, SubCellY: -1, Buttons: backend.ButtonNone},
		backend.MouseEvent{Column: 2, Row: 0, SubCellX: -1, SubCellY: -1, WheelState: backend.WheelDown},
		backend.CloseRequestedEvent{},
		backend.InterruptEvent{},
	}
	for eventIndex, expectedEvent := range expectedEvents {
		if obtainedEvent := pollEventWithTimeout(test, display); !reflect.DeepEqual(obtainedEvent, expectedEvent) {
			test.Errorf("event %d: obtained %#v, expected %#v", eventIndex, obtainedEvent, expectedEvent)
		}
	}
}

/*
TestMemoryBackendWakesWaitingPollEvent is a test which allows you to verify that a PollEvent call already waiting
returns when another goroutine injects an event, posts an interrupt, or finishes the backend.

Example:

	Expected inputs and outputs:
	    PollEvent waiting, then InjectKey("x") from another goroutine -> KeyEvent{"x"}
	    PollEvent waiting, then PostInterrupt -> InterruptEvent{}
	    PollEvent waiting, then Fini -> InterruptEvent{}
*/
func TestMemoryBackendWakesWaitingPollEvent(test *testing.T) {
	display := newInitializedBackend(test, 10, 3)
	wakers := []struct {
		wake     func()
		expected backend.Event
	}{
		{func() { display.InjectKey("x", backend.ModNone) }, backend.KeyEvent{Keystroke: []rune("x")}},
		{display.PostInterrupt, backend.InterruptEvent{}},
		{display.Fini, backend.InterruptEvent{}},
	}
	for wakerIndex, waker := range wakers {
		events := make(chan backend.Event, 1)
		go func() { events <- display.PollEvent() }()
		time.Sleep(20 * time.Millisecond)
		go waker.wake()
		select {
		case event := <-events:
			if !reflect.DeepEqual(event, waker.expected) {
				test.Errorf("waker %d: a waiting PollEvent returned %#v, expected %#v", wakerIndex, event,
					waker.expected)
			}
		case <-time.After(eventTimeout):
			test.Fatalf("waker %d: a waiting PollEvent was not woken within %v", wakerIndex, eventTimeout)
		}
	}
}

/*
TestMemoryBackendResizeKeepsContentAndPostsEvent is a test which allows you to verify that Resize changes the size,
keeps cells that are still inside it, blanks new cells, posts a ResizeEvent, and rejects sizes below 1 by 1.

Example:

	Expected inputs and outputs:
	    3x2 with "abc" on row 0, Resize(5, 3), Show -> size (5, 3), row 0 "abc  ", row 2 "     ",
	                                                   PollEvent ResizeEvent{5, 3}
	    Resize(2, 1), Show -> row 0 "ab"; Resize(0, 4) -> an error and no change
*/
func TestMemoryBackendResizeKeepsContentAndPostsEvent(test *testing.T) {
	display := newInitializedBackend(test, 3, 2)
	for column, character := range "abc" {
		display.SetCell(column, 0, character, types.NewAttributeEntry())
	}
	if err := display.Resize(5, 3); err != nil {
		test.Fatalf("Resize failed: %v", err)
	}
	display.Show(false)
	if columns, rows := display.Size(); columns != 5 || rows != 3 {
		test.Errorf("after Resize, Size returned (%d, %d), expected (5, 3)", columns, rows)
	}
	frame := display.GetFrame()
	if frame.GetRowText(0) != "abc  " || frame.GetRowText(2) != "     " {
		test.Errorf("after Resize, the frame reads %q", frame.GetText())
	}
	if event := pollEventWithTimeout(test, display); event != (backend.ResizeEvent{Columns: 5, Rows: 3}) {
		test.Errorf("Resize posted %#v, expected ResizeEvent{5, 3}", event)
	}
	if err := display.Resize(2, 1); err != nil {
		test.Fatalf("Resize failed: %v", err)
	}
	display.Show(false)
	if rowText := display.GetFrame().GetRowText(0); rowText != "ab" {
		test.Errorf("after shrinking, row 0 reads %q, expected \"ab\"", rowText)
	}
	if err := display.Resize(0, 4); err == nil {
		test.Errorf("Resize to 0 by 4 should return an error")
	}
	if columns, rows := display.Size(); columns != 2 || rows != 1 {
		test.Errorf("a rejected Resize changed the size to (%d, %d)", columns, rows)
	}
}

/*
TestMemoryBackendCapabilities is a test which allows you to verify the capabilities a new memory backend reports and
that SetCapabilities changes them.

Example:

	Expected inputs and outputs:
	    New -> {IsTrueColor: true, IsBlinkSupported: true, IsItalicSupported: true, IsPixelTileSupported: false}
	    SetCapabilities({IsPixelTileSupported: true}) -> exactly that
*/
func TestMemoryBackendCapabilities(test *testing.T) {
	display := newInitializedBackend(test, 2, 2)
	expectedCapabilities := backend.CapabilitiesType{IsTrueColor: true, IsBlinkSupported: true,
		IsItalicSupported: true}
	if capabilities := display.Capabilities(); capabilities != expectedCapabilities {
		test.Errorf("Capabilities returned %#v, expected %#v", capabilities, expectedCapabilities)
	}
	changedCapabilities := backend.CapabilitiesType{IsPixelTileSupported: true}
	display.SetCapabilities(changedCapabilities)
	if capabilities := display.Capabilities(); capabilities != changedCapabilities {
		test.Errorf("after SetCapabilities, Capabilities returned %#v", capabilities)
	}
}

/*
TestMemoryBackendImplementsBackend is a test which allows you to verify at compile time that BackendType implements
backend.Backend.

Example:

	Expected inputs and outputs:
	    var _ backend.Backend = New(80, 25) -> compiles
*/
func TestMemoryBackendImplementsBackend(test *testing.T) {
	var _ backend.Backend = New(80, 25)
}

/*
TestMemoryBackendClearEventsEmptiesQueue is a test which allows you to verify that ClearEvents discards every waiting
event, interrupts included, reports how many it discarded, and leaves later events to be delivered normally.

Example:

	Expected inputs and outputs:
	    InjectKey("a"), PostInterrupt, ClearEvents -> 2
	    ClearEvents again -> 0
	    InjectKey("b") -> PollEvent returns KeyEvent{"b"}
*/
func TestMemoryBackendClearEventsEmptiesQueue(test *testing.T) {
	display := newInitializedBackend(test, 4, 2)
	display.InjectKey("a", backend.ModNone)
	display.PostInterrupt()
	if discardedCount := display.ClearEvents(); discardedCount != 2 {
		test.Errorf("ClearEvents discarded %d events, expected 2", discardedCount)
	}
	if discardedCount := display.ClearEvents(); discardedCount != 0 {
		test.Errorf("a second ClearEvents discarded %d events, expected 0", discardedCount)
	}
	display.InjectKey("b", backend.ModNone)
	expectedEvent := backend.KeyEvent{Keystroke: []rune("b")}
	if event := pollEventWithTimeout(test, display); !reflect.DeepEqual(event, expectedEvent) {
		test.Errorf("after ClearEvents, PollEvent returned %#v, expected %#v", event, expectedEvent)
	}
}
