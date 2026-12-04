/*
Package backend defines the boundary between consolizer and whatever displays its cells and supplies its input: a
terminal through tcell, an in-memory surface for tests, or a graphics window. consolizer composes its layers into
cells and hands them to a Backend, and reads input from the Backend as the events defined here. Nothing in this
package depends on tcell or on any graphics library.
*/
package backend

/*
ModifierMask is a type which represents the modifier keys held during a key or mouse event, as a set of bits. The bit
values are the same as tcell's ModMask, so the terminal backend converts between them with a plain cast.
*/
type ModifierMask uint16

/*
ModNone, ModShift, ModCtrl, ModAlt, and ModMeta are the modifier key bits. ModNone means no modifier key was held.
*/
const (
	ModNone  ModifierMask = 0
	ModShift ModifierMask = 1 << 0
	ModCtrl  ModifierMask = 1 << 1
	ModAlt   ModifierMask = 1 << 2
	ModMeta  ModifierMask = 1 << 3
)

/*
ButtonMask is a type which represents the mouse buttons held during a mouse event, as a set of bits. Button1 is the
primary button, Button2 the secondary button, and Button3 the middle button. The bit values are the same as tcell's
ButtonMask. Wheel movement is not part of the mask; it is reported in MouseEvent.WheelState.
*/
type ButtonMask uint16

/*
ButtonNone through Button8 are the mouse button bits. ButtonNone means no button was held.
*/
const (
	ButtonNone ButtonMask = 0
	Button1    ButtonMask = 1 << 0
	Button2    ButtonMask = 1 << 1
	Button3    ButtonMask = 1 << 2
	Button4    ButtonMask = 1 << 3
	Button5    ButtonMask = 1 << 4
	Button6    ButtonMask = 1 << 5
	Button7    ButtonMask = 1 << 6
	Button8    ButtonMask = 1 << 7
)

/*
WheelUp, WheelDown, WheelLeft, and WheelRight are the values of MouseEvent.WheelState for a wheel movement. A mouse
event with no wheel movement has an empty WheelState.
*/
const (
	WheelUp    = "Up"
	WheelDown  = "Down"
	WheelLeft  = "Left"
	WheelRight = "Right"
)

/*
Event is a type which represents anything a Backend reports through PollEvent: a KeyEvent, MouseEvent, ResizeEvent,
InterruptEvent, or CloseRequestedEvent. No other type can be an Event.
*/
type Event interface {
	isEvent()
}

/*
KeyEvent is a type which represents one keystroke. Keystroke is a single rune for a character key, and otherwise the
key's name in lower case, such as "enter", "ctrl+a", or "shift+up", exactly as the key-name contract records it.
Modifiers holds every modifier key that was held, including for character keys, whose Keystroke never names them.
*/
type KeyEvent struct {
	Keystroke []rune
	Modifiers ModifierMask
}

/*
MouseEvent is a type which represents the mouse moving, a button changing state, or the wheel moving. Column and Row
are the cell under the pointer. SubCellX and SubCellY are the pointer's offset in pixels inside that cell, or -1 when
the backend cannot know it, as a terminal cannot. Buttons holds every button that is down, and WheelState is one of
WheelUp, WheelDown, WheelLeft, and WheelRight, or empty when the wheel did not move.
*/
type MouseEvent struct {
	Column     int
	Row        int
	SubCellX   int
	SubCellY   int
	Buttons    ButtonMask
	Modifiers  ModifierMask
	WheelState string
}

/*
ResizeEvent is a type which represents the display changing size. Columns and Rows are the new size in cells.
*/
type ResizeEvent struct {
	Columns int
	Rows    int
}

/*
InterruptEvent is a type which represents a wake-up requested with PostInterrupt. It carries nothing; it only makes a
blocked PollEvent return. PollEvent also returns it after Fini.
*/
type InterruptEvent struct{}

/*
CloseRequestedEvent is a type which represents the user asking to close the display, such as by closing its window.
consolizer applies its close policy when it receives one.
*/
type CloseRequestedEvent struct{}

/*
isEvent is a method which allows you to mark KeyEvent as an Event. It does nothing.

Example:

	var event Event = KeyEvent{}
*/
func (KeyEvent) isEvent() {}

/*
isEvent is a method which allows you to mark MouseEvent as an Event. It does nothing.

Example:

	var event Event = MouseEvent{}
*/
func (MouseEvent) isEvent() {}

/*
isEvent is a method which allows you to mark ResizeEvent as an Event. It does nothing.

Example:

	var event Event = ResizeEvent{}
*/
func (ResizeEvent) isEvent() {}

/*
isEvent is a method which allows you to mark InterruptEvent as an Event. It does nothing.

Example:

	var event Event = InterruptEvent{}
*/
func (InterruptEvent) isEvent() {}

/*
isEvent is a method which allows you to mark CloseRequestedEvent as an Event. It does nothing.

Example:

	var event Event = CloseRequestedEvent{}
*/
func (CloseRequestedEvent) isEvent() {}
