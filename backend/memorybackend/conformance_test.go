package memorybackend

import (
	"testing"

	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/backend/conformance"
)

/*
inspectedBackendType is a class which allows you to give the conformance suite read access to the frames a memory
backend shows.
*/
type inspectedBackendType struct {
	*BackendType
}

/*
GetShownRune is a method which allows you to obtain the rune the last Show published at a cell, and whether the cell
is inside the display.

Example:

	character, isInside := display.GetShownRune(0, 0)
*/
func (shared inspectedBackendType) GetShownRune(column int, row int) (rune, bool) {
	cell, isInside := shared.GetFrame().GetCell(column, row)
	return cell.Character, isInside
}

/*
TestMemoryBackendConformance is a test which allows you to verify that the memory backend follows every backend rule
the conformance suite checks.

Example:

	Expected inputs and outputs:
	    conformance.Run with a new 20x5 memory backend for each check -> every check passes
*/
func TestMemoryBackendConformance(test *testing.T) {
	conformance.Run(test, func() backend.Backend { return inspectedBackendType{BackendType: New(20, 5)} })
}
