package tcellbackend

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/backend/conformance"
)

/*
inspectedBackendType is a class which allows you to give the conformance suite read access to what a tcell backend
has shown on its simulation screen.
*/
type inspectedBackendType struct {
	*BackendType
	screen tcell.SimulationScreen
}

/*
GetShownRune is a method which allows you to obtain the rune the simulation screen received from the last Show, and
whether the cell is inside the screen.

Example:

	character, isInside := display.GetShownRune(0, 0)
*/
func (shared inspectedBackendType) GetShownRune(column int, row int) (rune, bool) {
	cells, width, height := shared.screen.GetContents()
	if column < 0 || row < 0 || column >= width || row >= height {
		return 0, false
	}
	runes := cells[row*width+column].Runes
	if len(runes) == 0 {
		return 0, true
	}
	return runes[0], true
}

/*
TestTcellBackendConformance is a test which allows you to verify that the tcell backend, on a tcell simulation screen,
follows every backend rule the conformance suite checks.

Example:

	Expected inputs and outputs:
	    conformance.Run with a new tcell backend on an 80x25 simulation screen for each check -> every check passes
*/
func TestTcellBackendConformance(test *testing.T) {
	conformance.Run(test, func() backend.Backend {
		screen := tcell.NewSimulationScreen("UTF-8")
		return inspectedBackendType{BackendType: NewWithScreen(screen), screen: screen}
	})
}
