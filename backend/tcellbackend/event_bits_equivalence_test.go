package tcellbackend

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/backend"
)

/*
TestModifierBitsMatchTcell is a test which allows you to verify that every backend.ModifierMask bit has the value of
the matching tcell.ModMask bit, so the terminal backend converts modifiers with a plain cast.

Example:

	Expected inputs and outputs:
	    backend.ModNone -> tcell.ModNone (0), backend.ModShift -> tcell.ModShift (1)
	    backend.ModCtrl -> tcell.ModCtrl (2), backend.ModAlt -> tcell.ModAlt (4), backend.ModMeta -> tcell.ModMeta (8)
*/
func TestModifierBitsMatchTcell(test *testing.T) {
	expectedBits := map[backend.ModifierMask]tcell.ModMask{
		backend.ModNone:  tcell.ModNone,
		backend.ModShift: tcell.ModShift,
		backend.ModCtrl:  tcell.ModCtrl,
		backend.ModAlt:   tcell.ModAlt,
		backend.ModMeta:  tcell.ModMeta,
	}
	for obtainedBit, expectedBit := range expectedBits {
		if uint64(obtainedBit) != uint64(expectedBit) {
			test.Errorf("modifier bit 0x%x should equal tcell's 0x%x", uint64(obtainedBit), uint64(expectedBit))
		}
	}
}

/*
TestButtonBitsMatchTcell is a test which allows you to verify that every backend.ButtonMask bit has the value of the
matching tcell.ButtonMask bit, and that the wheel bits tcell reports lie above every button bit, so masking a tcell
button mask with the button bits leaves exactly the held buttons.

Example:

	Expected inputs and outputs:
	    backend.Button1 .. backend.Button8 -> tcell.Button1 .. tcell.Button8 (1 << 0 .. 1 << 7)
	    tcell.WheelUp, WheelDown, WheelLeft, WheelRight -> each has no bit in common with Button1 .. Button8
*/
func TestButtonBitsMatchTcell(test *testing.T) {
	obtainedButtons := []backend.ButtonMask{backend.ButtonNone, backend.Button1, backend.Button2, backend.Button3,
		backend.Button4, backend.Button5, backend.Button6, backend.Button7, backend.Button8}
	expectedButtons := []tcell.ButtonMask{tcell.ButtonNone, tcell.Button1, tcell.Button2, tcell.Button3, tcell.Button4,
		tcell.Button5, tcell.Button6, tcell.Button7, tcell.Button8}
	allButtons := tcell.ButtonMask(0)
	for buttonIndex, expectedButton := range expectedButtons {
		allButtons |= expectedButton
		if uint64(obtainedButtons[buttonIndex]) != uint64(expectedButton) {
			test.Errorf("button %d is 0x%x, tcell's is 0x%x", buttonIndex, uint64(obtainedButtons[buttonIndex]),
				uint64(expectedButton))
		}
	}
	for _, wheelBit := range []tcell.ButtonMask{tcell.WheelUp, tcell.WheelDown, tcell.WheelLeft, tcell.WheelRight} {
		if wheelBit&allButtons != 0 {
			test.Errorf("tcell's wheel bit 0x%x overlaps the button bits 0x%x", uint64(wheelBit), uint64(allButtons))
		}
	}
}
