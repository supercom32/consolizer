package consolizer

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/backend"
)

/*
TestIsModifierPressedAndDeprecatedShimAgree is a test which allows you to verify that IsModifierPressed reports the
modifier keys recorded for the most recent key event, that a combined mask is true when any of its modifiers was held,
and that the deprecated IsModifierKeyPressed, given the matching tcell modifier, always returns the same answer.

Example:

	Expected inputs and outputs:
	    recorded Shift+Ctrl -> IsModifierPressed(ModShift) true, (ModCtrl) true, (ModAlt) false,
	                           (ModAlt | ModShift) true, IsShiftPressed true, IsAltPressed false
	    recorded none -> every query false
	    for every recorded mask and every query, IsModifierKeyPressed(tcell.ModMask(q)) == IsModifierPressed(q)
*/
func TestIsModifierPressedAndDeprecatedShimAgree(test *testing.T) {
	test.Cleanup(func() { setModifierKeys(backend.ModNone) })
	setModifierKeys(backend.ModShift | backend.ModCtrl)
	expectedAnswers := map[backend.ModifierMask]bool{
		backend.ModShift:                  true,
		backend.ModCtrl:                   true,
		backend.ModAlt:                    false,
		backend.ModMeta:                   false,
		backend.ModAlt | backend.ModShift: true,
	}
	for modifier, expectedAnswer := range expectedAnswers {
		if obtainedAnswer := IsModifierPressed(modifier); obtainedAnswer != expectedAnswer {
			test.Errorf("IsModifierPressed(%d) with Shift+Ctrl held returned %t", modifier, obtainedAnswer)
		}
	}
	if !IsShiftPressed() || !IsCtrlPressed() || IsAltPressed() {
		test.Errorf("with Shift+Ctrl held, IsShiftPressed, IsCtrlPressed and IsAltPressed returned %t, %t and %t",
			IsShiftPressed(), IsCtrlPressed(), IsAltPressed())
	}
	for recordedMask := backend.ModifierMask(0); recordedMask < 16; recordedMask++ {
		setModifierKeys(recordedMask)
		for queriedMask := backend.ModifierMask(0); queriedMask < 16; queriedMask++ {
			if IsModifierKeyPressed(tcell.ModMask(queriedMask)) != IsModifierPressed(queriedMask) {
				test.Errorf("recorded %d, queried %d: the deprecated shim disagrees", recordedMask, queriedMask)
			}
		}
	}
	setModifierKeys(backend.ModNone)
	if IsModifierPressed(backend.ModShift | backend.ModCtrl | backend.ModAlt | backend.ModMeta) {
		test.Errorf("with no modifier held, IsModifierPressed returned true")
	}
}
