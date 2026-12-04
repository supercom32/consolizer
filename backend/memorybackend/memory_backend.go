/*
Package memorybackend implements a consolizer backend that keeps its frames in memory and takes its input from the
program itself. It displays nothing, needs no terminal, and is meant for tests, for running consolizer headless, and
for checking what a frame contains.
*/
package memorybackend

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/stringformat"
	"github.com/supercom32/consolizer/types"
)

/*
DefaultColumns and DefaultRows are the size used by New when no size is given, and DefaultCellWidth and
DefaultCellHeight are the size of one cell in pixels that GetCellPixelSize reports until SetCellPixelSize changes it.
*/
const (
	DefaultColumns    = 80
	DefaultRows       = 25
	DefaultCellWidth  = 8
	DefaultCellHeight = 16
)

/*
CellType is a class which allows you to read one cell of a captured frame: the rune drawn there, its attributes, and
the piece of an image it shows, which is set only while pixel tiles are reported as supported.
*/
type CellType struct {
	Character rune
	Attribute types.AttributeEntryType
	ImageTile types.ImageTileType
}

/*
FrameType is a class which allows you to read a frame captured from the memory backend. Cells are indexed by row and
then column.
*/
type FrameType struct {
	Columns int
	Rows    int
	Cells   [][]CellType
}

/*
BackendType is a class which allows you to run consolizer without a display. It implements backend.Backend: cells
written with SetCell are published to the captured frame by Show, and PollEvent returns the events the program injects.
In addition, the following should be noted:

  - Every method is safe to call from any goroutine at any time.

  - A BackendType is used for one session: once Fini has run, Init returns an error, PollEvent returns
    InterruptEvent at once, and the other methods do nothing.

  - The frame captured before Fini can still be read with GetFrame after it.
*/
type BackendType struct {
	mutex          sync.Mutex
	eventAvailable *sync.Cond
	columns        int
	rows           int
	workCells      [][]CellType
	frame          FrameType
	events         []backend.Event
	showCount      int
	syncCount      int
	capabilities   backend.CapabilitiesType
	cellWidth      int
	cellHeight     int
	isInitialized  bool
	isFinished     bool
}

/*
New is a constructor which allows you to create a memory backend of the given size in cells. A size of 0 by 0 gives
DefaultColumns by DefaultRows. Every capability except pixel tiles is reported as supported, which SetCapabilities can
change, and a cell is DefaultCellWidth by DefaultCellHeight pixels, which SetCellPixelSize can change.

Example:

	display := memorybackend.New(80, 25)
	if err := display.Init(); err != nil {
		return err
	}
*/
func New(columns int, rows int) *BackendType {
	if columns == 0 && rows == 0 {
		columns, rows = DefaultColumns, DefaultRows
	}
	memoryBackend := &BackendType{
		columns: columns,
		rows:    rows,
		capabilities: backend.CapabilitiesType{IsTrueColor: true, IsBlinkSupported: true,
			IsItalicSupported: true},
		cellWidth:  DefaultCellWidth,
		cellHeight: DefaultCellHeight,
	}
	memoryBackend.eventAvailable = sync.NewCond(&memoryBackend.mutex)
	return memoryBackend
}

/*
Init is a method which allows you to prepare the backend: its cells are created, blank, at its size. An error is
returned if the size is not at least 1 by 1, or if the backend was already initialized or finished.

Example:

	err := display.Init()
*/
func (shared *BackendType) Init() error {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	if shared.isFinished {
		return errors.New("the memory backend has already been finished; create a new one for a new session")
	}
	if shared.isInitialized {
		return errors.New("the memory backend is already initialized")
	}
	if shared.columns < 1 || shared.rows < 1 {
		return fmt.Errorf("the memory backend needs a size of at least 1 by 1, but %d by %d was given",
			shared.columns, shared.rows)
	}
	shared.workCells = newBlankCells(shared.columns, shared.rows)
	shared.frame = FrameType{Columns: shared.columns, Rows: shared.rows,
		Cells: newBlankCells(shared.columns, shared.rows)}
	shared.isInitialized = true
	return nil
}

/*
Fini is a method which allows you to finish the backend. A PollEvent call that is waiting returns InterruptEvent. It
can be called more than once.

Example:

	display.Fini()
*/
func (shared *BackendType) Fini() {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	shared.isFinished = true
	shared.events = nil
	shared.eventAvailable.Broadcast()
}

/*
Size is a method which allows you to obtain the backend's size in cells, or 0 by 0 when it is not initialized or has
been finished.

Example:

	columns, rows := display.Size()
*/
func (shared *BackendType) Size() (int, int) {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	if !shared.isActiveLocked() {
		return 0, 0
	}
	return shared.columns, shared.rows
}

/*
SetCell is a method which allows you to write one cell of the next frame. A write outside the backend's size is
ignored, as is any write when it is not initialized or has been finished.

Example:

	display.SetCell(0, 0, 'A', attributeEntry)
*/
func (shared *BackendType) SetCell(column int, row int, character rune, attribute types.AttributeEntryType) {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	if !shared.isActiveLocked() || column < 0 || row < 0 || column >= shared.columns || row >= shared.rows {
		return
	}
	shared.workCells[row][column] = CellType{Character: character, Attribute: attribute}
}

/*
SetCellImageTile is a method which allows you to set the piece of an image a cell of the next frame shows, as a backend
that draws pixel tiles does. A tile that is not present clears the cell's piece, and writes outside the backend's size,
or when it is not active, are ignored. SetCell clears the piece of the cell it writes.

Example:

	display.SetCellImageTile(0, 0, characterEntry.ImageTile)
*/
func (shared *BackendType) SetCellImageTile(column int, row int, tile types.ImageTileType) {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	if !shared.isActiveLocked() || column < 0 || row < 0 || column >= shared.columns || row >= shared.rows {
		return
	}
	if !tile.IsPresent() {
		tile = types.ImageTileType{}
	}
	shared.workCells[row][column].ImageTile = tile
}

/*
GetCellPixelSize is a method which allows you to obtain the size of one cell in pixels, the unit of the SubCellX and
SubCellY values a test injects.

Example:

	cellWidth, cellHeight := display.GetCellPixelSize()
*/
func (shared *BackendType) GetCellPixelSize() (int, int) {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	return shared.cellWidth, shared.cellHeight
}

/*
SetCellPixelSize is a method which allows you to change the size of one cell in pixels that GetCellPixelSize reports.
An error is returned, and nothing changes, if either size is less than 1.

Example:

	err := display.SetCellPixelSize(10, 20)
*/
func (shared *BackendType) SetCellPixelSize(width int, height int) error {
	if width < 1 || height < 1 {
		return fmt.Errorf("a cell needs a size of at least 1 by 1 pixels, but %d by %d was given", width, height)
	}
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	shared.cellWidth, shared.cellHeight = width, height
	return nil
}

/*
Show is a method which allows you to publish every cell written since the last Show as the captured frame, all at
once. The number of calls, and how many of them asked for a forced sync, are counted for tests.

Example:

	display.Show(false)
*/
func (shared *BackendType) Show(isForcedSync bool) {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	if !shared.isActiveLocked() {
		return
	}
	shared.frame = FrameType{Columns: shared.columns, Rows: shared.rows, Cells: copyCells(shared.workCells)}
	shared.showCount++
	if isForcedSync {
		shared.syncCount++
	}
}

/*
PollEvent is a method which allows you to wait for the next injected event and obtain it, in the order the events were
injected. InterruptEvent is returned at once when the backend is not initialized, and as soon as it is finished.

Example:

	event := display.PollEvent()
*/
func (shared *BackendType) PollEvent() backend.Event {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	for shared.isActiveLocked() && len(shared.events) == 0 {
		shared.eventAvailable.Wait()
	}
	if !shared.isActiveLocked() {
		return backend.InterruptEvent{}
	}
	event := shared.events[0]
	shared.events[0] = nil
	shared.events = shared.events[1:]
	return event
}

/*
PostInterrupt is a method which allows you to make a waiting PollEvent, or the next one, return an InterruptEvent.

Example:

	display.PostInterrupt()
*/
func (shared *BackendType) PostInterrupt() {
	shared.InjectEvent(backend.InterruptEvent{})
}

/*
Capabilities is a method which allows you to find out which optional features the backend reports as supported.

Example:

	capabilities := display.Capabilities()
*/
func (shared *BackendType) Capabilities() backend.CapabilitiesType {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	return shared.capabilities
}

/*
SetCapabilities is a method which allows you to choose the capabilities the backend reports, so a test can check how
consolizer behaves on a display without a feature.

Example:

	display.SetCapabilities(backend.CapabilitiesType{IsTrueColor: false})
*/
func (shared *BackendType) SetCapabilities(capabilities backend.CapabilitiesType) {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	shared.capabilities = capabilities
}

/*
InjectEvent is a method which allows you to add an event to the end of the input queue, for PollEvent to return. It
does nothing when the backend is not initialized or has been finished.

Example:

	display.InjectEvent(backend.CloseRequestedEvent{})
*/
func (shared *BackendType) InjectEvent(event backend.Event) {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	if !shared.isActiveLocked() {
		return
	}
	shared.events = append(shared.events, event)
	shared.eventAvailable.Signal()
}

/*
ClearEvents is a method which allows you to discard every event waiting in the input queue, including interrupts,
and obtain how many were discarded. A test that reads events itself uses it to start from an empty queue, for example
after stopping consolizer's event goroutine, whose stop request may leave an interrupt behind.

Example:

	discardedCount := display.ClearEvents()
*/
func (shared *BackendType) ClearEvents() int {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	discardedCount := len(shared.events)
	clear(shared.events)
	shared.events = shared.events[:0]
	return discardedCount
}

/*
InjectKey is a method which allows you to inject one keystroke, named as the key-name contract names it: a single
character such as "a", or a key name such as "enter", "esc", or "shift+up".

Example:

	display.InjectKey("enter", backend.ModNone)
*/
func (shared *BackendType) InjectKey(keystroke string, modifiers backend.ModifierMask) {
	shared.InjectEvent(backend.KeyEvent{Keystroke: []rune(keystroke), Modifiers: modifiers})
}

/*
InjectText is a method which allows you to inject one key event for each rune of the text, as if it were typed.

Example:

	display.InjectText("Hello 世界")
*/
func (shared *BackendType) InjectText(text string) {
	for _, character := range text {
		shared.InjectEvent(backend.KeyEvent{Keystroke: []rune{character}, Modifiers: backend.ModNone})
	}
}

/*
InjectMouse is a method which allows you to inject the mouse at a cell with the given buttons held. The position inside
the cell is unknown, as in a terminal.

Example:

	display.InjectMouse(10, 4, backend.Button1, backend.ModNone)
*/
func (shared *BackendType) InjectMouse(column int, row int, buttons backend.ButtonMask,
	modifiers backend.ModifierMask) {
	shared.InjectEvent(backend.MouseEvent{Column: column, Row: row, SubCellX: -1, SubCellY: -1, Buttons: buttons,
		Modifiers: modifiers})
}

/*
InjectClick is a method which allows you to inject a press of the primary button at a cell, followed by its release.

Example:

	display.InjectClick(10, 4)
*/
func (shared *BackendType) InjectClick(column int, row int) {
	shared.InjectMouse(column, row, backend.Button1, backend.ModNone)
	shared.InjectMouse(column, row, backend.ButtonNone, backend.ModNone)
}

/*
InjectWheel is a method which allows you to inject one movement of the mouse wheel over a cell. The direction is one of
backend.WheelUp, backend.WheelDown, backend.WheelLeft, and backend.WheelRight.

Example:

	display.InjectWheel(10, 4, backend.WheelDown)
*/
func (shared *BackendType) InjectWheel(column int, row int, direction string) {
	shared.InjectEvent(backend.MouseEvent{Column: column, Row: row, SubCellX: -1, SubCellY: -1,
		WheelState: direction})
}

/*
Resize is a method which allows you to change the backend's size, as a terminal window being resized would, and inject
the matching ResizeEvent. Cells that are still inside the new size keep their content in the next frame, and new
cells are blank. An error is returned, and nothing changes, if the size is not at least 1 by 1 or the backend is not
active.

Example:

	err := display.Resize(132, 50)
*/
func (shared *BackendType) Resize(columns int, rows int) error {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	if !shared.isActiveLocked() {
		return errors.New("the memory backend is not initialized, or has been finished")
	}
	if columns < 1 || rows < 1 {
		return fmt.Errorf("the memory backend needs a size of at least 1 by 1, but %d by %d was given", columns, rows)
	}
	resizedCells := newBlankCells(columns, rows)
	for row := 0; row < rows && row < shared.rows; row++ {
		copy(resizedCells[row], shared.workCells[row])
	}
	shared.columns, shared.rows = columns, rows
	shared.workCells = resizedCells
	shared.events = append(shared.events, backend.ResizeEvent{Columns: columns, Rows: rows})
	shared.eventAvailable.Signal()
	return nil
}

/*
GetFrame is a method which allows you to obtain a copy of the frame most recently published by Show. Before the first
Show, every cell of the frame is blank.

Example:

	frame := display.GetFrame()
	firstRow := frame.GetRowText(0)
*/
func (shared *BackendType) GetFrame() FrameType {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	return FrameType{Columns: shared.frame.Columns, Rows: shared.frame.Rows, Cells: copyCells(shared.frame.Cells)}
}

/*
GetShowCount is a method which allows you to obtain how many times Show has published a frame, and how many of those
calls asked for a forced sync.

Example:

	showCount, syncCount := display.GetShowCount()
*/
func (shared *BackendType) GetShowCount() (int, int) {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	return shared.showCount, shared.syncCount
}

/*
WaitForShowCount is a method which allows you to wait until Show has published at least the given number of frames,
for a test whose drawing happens on another goroutine. It returns false if that has not happened within the timeout.

Example:

	isShown := display.WaitForShowCount(3, time.Second)
*/
func (shared *BackendType) WaitForShowCount(showCount int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if currentShowCount, _ := shared.GetShowCount(); currentShowCount >= showCount {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
}

/*
GetCell is a method which allows you to obtain one cell of the frame. The second return value is false if the cell is
outside the frame.

Example:

	cell, isFound := frame.GetCell(0, 0)
*/
func (shared FrameType) GetCell(column int, row int) (CellType, bool) {
	if row < 0 || row >= len(shared.Cells) || column < 0 || column >= len(shared.Cells[row]) {
		return CellType{}, false
	}
	return shared.Cells[row][column], true
}

/*
GetRowText is a method which allows you to obtain the text of one row of the frame, as a terminal would show it. A wide
rune is drawn once across two columns, so the placeholder cell after it is skipped, and a cell that was never written
reads as a space. An empty string is returned for a row outside the frame.

Example:

	text := frame.GetRowText(0)
*/
func (shared FrameType) GetRowText(row int) string {
	if row < 0 || row >= len(shared.Cells) {
		return ""
	}
	var rowText strings.Builder
	cells := shared.Cells[row]
	for column := 0; column < len(cells); column++ {
		character := cells[column].Character
		if character == 0 {
			character = ' '
		}
		rowText.WriteRune(character)
		if stringformat.GetWidthOfRuneWhenPrinted(character) == 2 {
			column++
		}
	}
	return rowText.String()
}

/*
GetText is a method which allows you to obtain the text of every row of the frame, one line per row, as GetRowText
reads it.

Example:

	text := frame.GetText()
*/
func (shared FrameType) GetText() string {
	rowTexts := make([]string, len(shared.Cells))
	for row := range shared.Cells {
		rowTexts[row] = shared.GetRowText(row)
	}
	return strings.Join(rowTexts, "\n")
}

/*
isActiveLocked is a method which allows you to find out whether the backend is initialized and not yet finished. The
caller must hold the mutex.

Example:

	if !shared.isActiveLocked() {
		return
	}
*/
func (shared *BackendType) isActiveLocked() bool {
	return shared.isInitialized && !shared.isFinished
}

/*
newBlankCells is a constructor which allows you to create a grid of blank cells of the given size, indexed by row and
then column.

Example:

	cells := newBlankCells(80, 25)
*/
func newBlankCells(columns int, rows int) [][]CellType {
	cells := make([][]CellType, rows)
	for row := range cells {
		cells[row] = make([]CellType, columns)
	}
	return cells
}

/*
copyCells is a method which allows you to obtain a deep copy of a grid of cells, so the copy can be read while the
original keeps changing.

Example:

	frameCells := copyCells(workCells)
*/
func copyCells(cells [][]CellType) [][]CellType {
	copiedCells := make([][]CellType, len(cells))
	for row := range cells {
		copiedCells[row] = append([]CellType(nil), cells[row]...)
	}
	return copiedCells
}

var _ backend.PixelTileBackend = (*BackendType)(nil)
