package consolizer

import (
	"fmt"
	"os"
	"sync"

	"github.com/supercom32/consolizer/backend"
)

/*
trueColorStateType is a structure which holds the 24-bit color settings, and the warning about the current or last
session's colors. Every field is guarded by mutex, which is never held while another lock is taken.
*/
type trueColorStateType struct {
	mutex               sync.Mutex
	isForced            bool
	isWarningSuppressed bool
	warning             string
	isWarningPending    bool
}

/*
trueColorState is a variable which holds the 24-bit color settings and warning shared by this package.
*/
var trueColorState trueColorStateType

/*
trueColorWarningSource is a type which represents a backend that can explain why it is not drawing in 24-bit color,
such as the tcell backend.
*/
type trueColorWarningSource interface {
	GetTrueColorWarning() string
}

/*
SetTrueColorForced is a method which allows you to make InitializeTerminal use 24-bit color even when the terminal
does not say it supports it, as often happens over SSH. It is off by default, and takes effect at the next
InitializeTerminal call, not in a session that is already running. In addition, the following should be noted:

  - A terminal that cannot show 24-bit color shows wrong colors, or none, when it is forced, so only force it when
    your users are known to have terminals that can.

  - A user can still turn 24-bit color off by setting TCELL_TRUECOLOR=disable.

  - It does not apply to InitializeWithBackend. For a tcell backend you create yourself, call its own
    SetTrueColorForced method before passing it in.

Example:

	SetTrueColorForced(true)
	InitializeTerminal(0, 0)
*/
func SetTrueColorForced(isForced bool) {
	trueColorState.mutex.Lock()
	defer trueColorState.mutex.Unlock()
	trueColorState.isForced = isForced
}

/*
SetTrueColorWarningPrinted is a method which allows you to choose whether the warning that the terminal is not using
24-bit color, as GetTrueColorWarning returns it, is printed to standard error when RestoreTerminalSettings ends the
session. It is printed by default. The warning cannot be printed while the session is running, since that would
corrupt the display.

Example:

	SetTrueColorWarningPrinted(false)
*/
func SetTrueColorWarningPrinted(isPrinted bool) {
	trueColorState.mutex.Lock()
	defer trueColorState.mutex.Unlock()
	trueColorState.isWarningSuppressed = !isPrinted
}

/*
IsTrueColorEnabled is a method which allows you to find out whether the running session draws in 24-bit color. It
returns false when no session is running.

Example:

	if !IsTrueColorEnabled() {
		useBasicPalette()
	}
*/
func IsTrueColorEnabled() bool {
	commonResource.displayUpdate.RLock()
	defer commonResource.displayUpdate.RUnlock()
	if commonResource.isTerminated || commonResource.backend == nil {
		return false
	}
	return commonResource.backend.Capabilities().IsTrueColor
}

/*
GetTrueColorWarning is a method which allows you to obtain the message telling the user that the terminal is not
using 24-bit color and how to turn it on, for the running session, or for the last one after it has ended. An empty
string is returned when there is nothing to warn about, including when the backend cannot explain its colors, as
with InitializeWithBackend on a backend other than the tcell backend. It is useful for showing the warning inside your
program, for example in a status bar, instead of, or as well as, on standard error.

Example:

	if warning := GetTrueColorWarning(); warning != "" {
		statusLayer.Print(warning)
	}
*/
func GetTrueColorWarning() string {
	trueColorState.mutex.Lock()
	defer trueColorState.mutex.Unlock()
	return trueColorState.warning
}

/*
isTrueColorForced is a method which allows you to obtain whether SetTrueColorForced asked for 24-bit color.

Example:

	isForced := isTrueColorForced()
*/
func isTrueColorForced() bool {
	trueColorState.mutex.Lock()
	defer trueColorState.mutex.Unlock()
	return trueColorState.isForced
}

/*
recordTrueColorWarning is a method which allows you to store the warning a new session's backend gives about its
colors, so GetTrueColorWarning returns it and RestoreTerminalSettings prints it once. A nil backend, or one that cannot
explain its colors, clears the warning.

Example:

	recordTrueColorWarning(display)
*/
func recordTrueColorWarning(display backend.Backend) {
	warning := ""
	if source, isSource := display.(trueColorWarningSource); isSource {
		warning = source.GetTrueColorWarning()
	}
	trueColorState.mutex.Lock()
	defer trueColorState.mutex.Unlock()
	trueColorState.warning = warning
	trueColorState.isWarningPending = warning != ""
}

/*
printPendingTrueColorWarning is a method which allows you to print the session's warning about its colors to standard
error, once per session, unless SetTrueColorWarningPrinted turned printing off. It must only be called once the
display has been released, so the message lands in the user's normal terminal.

Example:

	printPendingTrueColorWarning()
*/
func printPendingTrueColorWarning() {
	trueColorState.mutex.Lock()
	warning := trueColorState.warning
	isPrinted := trueColorState.isWarningPending && !trueColorState.isWarningSuppressed
	trueColorState.isWarningPending = false
	trueColorState.mutex.Unlock()
	if isPrinted {
		fmt.Fprintln(os.Stderr, warning)
	}
}
