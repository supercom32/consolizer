package consolizer

import (
	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/backend"
)

/*
IsModifierKeyPressed is a method which allows you to check whether any of the given modifier keys was held during the
most recent key event. It is kept so that existing applications keep compiling, and behaves exactly as
IsModifierPressed, because tcell's modifier bits have the same values as backend.ModifierMask.

Deprecated: Use IsModifierPressed, which takes a backend.ModifierMask and does not need tcell. This function will not
be removed before consolizer v1.0.0.

Example:

	isShiftPressed := IsModifierKeyPressed(tcell.ModShift)
*/
func IsModifierKeyPressed(modifier tcell.ModMask) bool {
	return IsModifierPressed(backend.ModifierMask(modifier))
}
