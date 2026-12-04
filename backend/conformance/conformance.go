/*
Package conformance checks that a backend.Backend follows the rules every consolizer backend must follow. A backend
runs it from its own tests:

	func TestConformance(test *testing.T) {
		conformance.Run(test, func() backend.Backend { return mybackend.New() })
	}

The rules about input that depend on a real device, such as the key-name contract and the mouse bits, cannot be
produced from here; each backend tests them against its own input source.

A backend that implements backend.PixelTileBackend and reports IsPixelTileSupported is also checked against the
pixel tile rules; for any other backend that check is skipped.
*/
package conformance

import (
	"fmt"
	"image"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/types"
)

/*
WakeTimeout is how long the suite waits for PollEvent to return after something that must wake it, such as
PostInterrupt or Fini. A backend that takes longer fails the "promptly" part of the rules.
*/
const WakeTimeout = 2 * time.Second

/*
Inspector is an interface which a backend, or a test wrapper around one, may implement so the suite can read what the
last Show published. Without it, the rules about which cells are visible are skipped and only reported in the log.
*/
type Inspector interface {
	/*
		GetShownRune is a method which allows you to obtain the rune the last Show published at a cell, and whether
		the cell is inside the display.
	*/
	GetShownRune(column int, row int) (rune, bool)
}

/*
Run is a method which allows you to check every backend rule against the backend the factory returns. Each check runs
as a subtest on a new, uninitialized backend from the factory; the suite initializes it, and finishes it when the
subtest ends. In addition, the following should be noted:

  - The factory is called once for each subtest and must return a backend that has not been initialized.

  - Events the backend delivers on its own, such as the resize event a terminal reports at start, are read and
    skipped while the suite waits for the event it expects.

  - Run the suite with -race: one subtest draws, interrupts, and polls from three goroutines at once.

Example:

	conformance.Run(test, func() backend.Backend { return memorybackend.New(20, 5) })
*/
func Run(test *testing.T, factory func() backend.Backend) {
	test.Helper()
	if factory == nil {
		test.Fatal("conformance.Run needs a factory, but nil was given")
	}
	checks := []struct {
		name  string
		check func(*testing.T, backend.Backend)
	}{
		{"InitReportsSize", checkInitReportsSize},
		{"PostInterruptWakesWaitingPollEvent", checkPostInterruptWakesWaitingPollEvent},
		{"PostInterruptBeforePollEvent", checkPostInterruptBeforePollEvent},
		{"FiniWakesWaitingPollEvent", checkFiniWakesWaitingPollEvent},
		{"MethodsAfterFiniAreHarmless", checkMethodsAfterFiniAreHarmless},
		{"CellsAppearOnlyOnShow", checkCellsAppearOnlyOnShow},
		{"WritesOutsideSizeAreIgnored", checkWritesOutsideSizeAreIgnored},
		{"WideRuneKeepsItsCell", checkWideRuneKeepsItsCell},
		{"ConcurrentDrawingInterruptsAndPolling", checkConcurrentDrawingInterruptsAndPolling},
		{"PixelTilesAreHarmless", checkPixelTilesAreHarmless},
	}
	for _, currentCheck := range checks {
		test.Run(currentCheck.name, func(test *testing.T) {
			display := factory()
			if display == nil {
				test.Fatal("the factory returned nil")
			}
			if err := display.Init(); err != nil {
				test.Fatalf("Init failed: %v", err)
			}
			test.Cleanup(display.Fini)
			currentCheck.check(test, display)
		})
	}
}

/*
startPollingForInterrupt is a method which allows you to call PollEvent on another goroutine until it returns an
InterruptEvent, skipping any other event. The returned channel receives once, when the InterruptEvent arrives.

Example:

	interrupted := startPollingForInterrupt(display)
*/
func startPollingForInterrupt(display backend.Backend) <-chan struct{} {
	interrupted := make(chan struct{})
	go func() {
		for {
			if _, isInterrupt := display.PollEvent().(backend.InterruptEvent); isInterrupt {
				close(interrupted)
				return
			}
		}
	}()
	return interrupted
}

/*
waitForInterrupt is a method which allows you to fail the test unless the channel from startPollingForInterrupt
receives within WakeTimeout.

Example:

	waitForInterrupt(test, interrupted, "PostInterrupt")
*/
func waitForInterrupt(test *testing.T, interrupted <-chan struct{}, cause string) {
	test.Helper()
	select {
	case <-interrupted:
	case <-time.After(WakeTimeout):
		test.Fatalf("PollEvent did not return InterruptEvent within %v of %s", WakeTimeout, cause)
	}
}

/*
getInspector is a method which allows you to obtain the backend's Inspector, or skip the test with a reason when the
backend does not provide one.

Example:

	inspector := getInspector(test, display)
*/
func getInspector(test *testing.T, display backend.Backend) Inspector {
	test.Helper()
	inspector, isInspector := display.(Inspector)
	if !isInspector {
		test.Skip("the backend does not implement conformance.Inspector, so shown cells cannot be read")
	}
	return inspector
}

/*
requireSize is a method which allows you to obtain the backend's size, skipping the test when the display is smaller
than the given number of columns and rows.

Example:

	columns, rows := requireSize(test, display, 4, 2)
*/
func requireSize(test *testing.T, display backend.Backend, minimumColumns int, minimumRows int) (int, int) {
	test.Helper()
	columns, rows := display.Size()
	if columns < minimumColumns || rows < minimumRows {
		test.Skipf("the display is %dx%d, and this check needs at least %dx%d", columns, rows, minimumColumns,
			minimumRows)
	}
	return columns, rows
}

/*
checkInitReportsSize is a method which allows you to check that an initialized backend reports a size of at least one
cell in each direction.

Example:

	checkInitReportsSize(test, display)
*/
func checkInitReportsSize(test *testing.T, display backend.Backend) {
	if columns, rows := display.Size(); columns < 1 || rows < 1 {
		test.Errorf("after Init, Size returned (%d, %d), expected at least one column and one row", columns, rows)
	}
}

/*
checkPostInterruptWakesWaitingPollEvent is a method which allows you to check rule 1: PostInterrupt from another
goroutine wakes a PollEvent that is already waiting.

Example:

	checkPostInterruptWakesWaitingPollEvent(test, display)
*/
func checkPostInterruptWakesWaitingPollEvent(test *testing.T, display backend.Backend) {
	interrupted := startPollingForInterrupt(display)
	time.Sleep(50 * time.Millisecond)
	go display.PostInterrupt()
	waitForInterrupt(test, interrupted, "PostInterrupt from another goroutine")
}

/*
checkPostInterruptBeforePollEvent is a method which allows you to check rule 1 when PostInterrupt comes first: the
interrupt is kept and returned by a later PollEvent.

Example:

	checkPostInterruptBeforePollEvent(test, display)
*/
func checkPostInterruptBeforePollEvent(test *testing.T, display backend.Backend) {
	display.PostInterrupt()
	waitForInterrupt(test, startPollingForInterrupt(display), "a PostInterrupt made before PollEvent was called")
}

/*
checkFiniWakesWaitingPollEvent is a method which allows you to check rule 6: Fini wakes a PollEvent that is already
waiting, which then returns InterruptEvent.

Example:

	checkFiniWakesWaitingPollEvent(test, display)
*/
func checkFiniWakesWaitingPollEvent(test *testing.T, display backend.Backend) {
	interrupted := startPollingForInterrupt(display)
	time.Sleep(50 * time.Millisecond)
	go display.Fini()
	waitForInterrupt(test, interrupted, "Fini")
}

/*
checkMethodsAfterFiniAreHarmless is a method which allows you to check rule 6: Fini may be called again, every method
called after it returns without panicking, and PollEvent then returns InterruptEvent each time.

Example:

	checkMethodsAfterFiniAreHarmless(test, display)
*/
func checkMethodsAfterFiniAreHarmless(test *testing.T, display backend.Backend) {
	display.Fini()
	display.Fini()
	display.SetCell(0, 0, 'x', types.NewAttributeEntry())
	display.Show(false)
	display.Show(true)
	display.PostInterrupt()
	display.Size()
	display.Capabilities()
	for attempt := 1; attempt <= 3; attempt++ {
		waitForInterrupt(test, startPollingForInterrupt(display), fmt.Sprintf("Fini (call %d after Fini)", attempt))
	}
}

/*
checkPixelTilesAreHarmless is a method which allows you to check the PixelTileBackend rules for a backend that draws
pixel tiles: its cells are at least 1 by 1 pixels, and setting a piece of an image inside the display, outside it,
clearing one, publishing them, and setting one after Fini all work without failing. A backend that does not draw
pixel tiles skips the check, which is reported in the log.

Example:

	checkPixelTilesAreHarmless(test, display)
*/
func checkPixelTilesAreHarmless(test *testing.T, display backend.Backend) {
	tileBackend, isSupported := backend.GetPixelTileBackend(display)
	if !isSupported {
		test.Skip("the backend does not draw pixel tiles")
	}
	cellWidth, cellHeight := tileBackend.GetCellPixelSize()
	if cellWidth < 1 || cellHeight < 1 {
		test.Fatalf("GetCellPixelSize reports %d by %d pixels, expected at least 1 by 1", cellWidth, cellHeight)
	}
	columns, rows := requireSize(test, display, 1, 1)
	tile := types.ImageTileType{Source: &types.ImageTileSourceType{Alias: "conformance",
		Image: image.NewRGBA(image.Rect(0, 0, 4, 4))}, Columns: 1, Rows: 1}
	display.SetCell(0, 0, 'x', types.NewAttributeEntry())
	tileBackend.SetCellImageTile(0, 0, tile)
	for _, location := range [][2]int{{-1, 0}, {0, -1}, {columns, 0}, {0, rows}} {
		tileBackend.SetCellImageTile(location[0], location[1], tile)
	}
	tileBackend.SetCellImageTile(columns-1, rows-1, types.ImageTileType{})
	display.Show(false)
	display.Fini()
	tileBackend.SetCellImageTile(0, 0, tile)
	tileBackend.GetCellPixelSize()
}

/*
checkCellsAppearOnlyOnShow is a method which allows you to check rule 3: a cell written with SetCell is not shown
until Show, and Show publishes every cell written before it.

Example:

	checkCellsAppearOnlyOnShow(test, display)
*/
func checkCellsAppearOnlyOnShow(test *testing.T, display backend.Backend) {
	inspector := getInspector(test, display)
	columns, rows := requireSize(test, display, 2, 2)
	attribute := types.NewAttributeEntry()
	lastColumn, lastRow := columns-1, rows-1
	display.SetCell(0, 0, 'A', attribute)
	display.SetCell(lastColumn, lastRow, 'Z', attribute)
	if shownRune, _ := inspector.GetShownRune(0, 0); shownRune == 'A' {
		test.Errorf("cell (0, 0) was shown before Show was called")
	}
	display.Show(false)
	for _, cell := range []struct {
		column   int
		row      int
		expected rune
	}{{0, 0, 'A'}, {lastColumn, lastRow, 'Z'}} {
		if shownRune, isInside := inspector.GetShownRune(cell.column, cell.row); !isInside ||
			shownRune != cell.expected {
			test.Errorf("after Show, cell (%d, %d) shows %q (inside: %t), expected %q", cell.column, cell.row,
				shownRune, isInside, cell.expected)
		}
	}
	display.SetCell(0, 0, 'B', attribute)
	display.Show(true)
	if shownRune, _ := inspector.GetShownRune(0, 0); shownRune != 'B' {
		test.Errorf("after a forced Show, cell (0, 0) shows %q, expected 'B'", shownRune)
	}
}

/*
checkWritesOutsideSizeAreIgnored is a method which allows you to check rule 5: SetCell outside the size does not
panic and changes no cell inside it.

Example:

	checkWritesOutsideSizeAreIgnored(test, display)
*/
func checkWritesOutsideSizeAreIgnored(test *testing.T, display backend.Backend) {
	columns, rows := display.Size()
	attribute := types.NewAttributeEntry()
	display.SetCell(0, 0, 'K', attribute)
	display.Show(false)
	outsideCells := [][2]int{{-1, 0}, {0, -1}, {columns, 0}, {0, rows}, {columns, rows}, {-1 << 30, 1 << 30},
		{1 << 30, -1 << 30}}
	for _, cell := range outsideCells {
		display.SetCell(cell[0], cell[1], 'X', attribute)
	}
	display.Show(false)
	inspector, isInspector := display.(Inspector)
	if !isInspector {
		test.Log("the backend does not implement conformance.Inspector, so only the absence of a panic was checked")
		return
	}
	for row := 0; row < rows; row++ {
		for column := 0; column < columns; column++ {
			if shownRune, _ := inspector.GetShownRune(column, row); shownRune == 'X' {
				test.Fatalf("a write outside the %dx%d display appeared at (%d, %d)", columns, rows, column, row)
			}
		}
	}
	if shownRune, _ := inspector.GetShownRune(0, 0); shownRune != 'K' {
		test.Errorf("writes outside the display changed cell (0, 0) to %q", shownRune)
	}
	for _, cell := range outsideCells {
		if _, isInside := inspector.GetShownRune(cell[0], cell[1]); isInside {
			test.Errorf("GetShownRune reports cell (%d, %d) as inside a %dx%d display", cell[0], cell[1], columns,
				rows)
		}
	}
}

/*
checkWideRuneKeepsItsCell is a method which allows you to check rule 5 for wide runes: a wide rune followed by the
blank placeholder cell consolizer writes after it is still shown in its own cell, and the cell after the placeholder
is unaffected.

Example:

	checkWideRuneKeepsItsCell(test, display)
*/
func checkWideRuneKeepsItsCell(test *testing.T, display backend.Backend) {
	inspector := getInspector(test, display)
	requireSize(test, display, 4, 1)
	attribute := types.NewAttributeEntry()
	for column, character := range []rune{'a', '中', ' ', 'b'} {
		display.SetCell(column, 0, character, attribute)
	}
	display.Show(false)
	for _, cell := range []struct {
		column   int
		expected rune
	}{{0, 'a'}, {1, '中'}, {3, 'b'}} {
		if shownRune, _ := inspector.GetShownRune(cell.column, 0); shownRune != cell.expected {
			test.Errorf("cell (%d, 0) shows %q, expected %q", cell.column, shownRune, cell.expected)
		}
	}
}

/*
checkConcurrentDrawingInterruptsAndPolling is a method which allows you to check rules 1 and 2 together: while one
goroutine draws, as consolizer does under its display lock, another posts interrupts and a third polls. Nothing may
panic or deadlock, and under -race no data race may be reported. Fini then ends the polling goroutine.

Example:

	checkConcurrentDrawingInterruptsAndPolling(test, display)
*/
func checkConcurrentDrawingInterruptsAndPolling(test *testing.T, display backend.Backend) {
	const iterationCount = 200
	columns, rows := display.Size()
	attribute := types.NewAttributeEntry()
	var workers sync.WaitGroup
	workers.Add(2)
	go func() {
		defer workers.Done()
		for iteration := 0; iteration < iterationCount; iteration++ {
			display.SetCell(iteration%columns, iteration%rows, rune('a'+iteration%26), attribute)
			display.Show(iteration%50 == 0)
		}
	}()
	go func() {
		defer workers.Done()
		for iteration := 0; iteration < iterationCount; iteration++ {
			display.PostInterrupt()
		}
	}()
	var isStopping atomic.Bool
	pollingStopped := make(chan struct{})
	go func() {
		defer close(pollingStopped)
		for !isStopping.Load() {
			display.PollEvent()
		}
	}()
	workersDone := make(chan struct{})
	go func() {
		workers.Wait()
		close(workersDone)
	}()
	select {
	case <-workersDone:
	case <-time.After(10 * WakeTimeout):
		test.Fatalf("drawing and posting interrupts did not finish within %v", 10*WakeTimeout)
	}
	isStopping.Store(true)
	display.Fini()
	select {
	case <-pollingStopped:
	case <-time.After(WakeTimeout):
		test.Fatalf("the polling goroutine was not released within %v of Fini", WakeTimeout)
	}
}
