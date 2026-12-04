package consolizer

import (
	"fmt"
	"os"
	"sync"

	"github.com/gdamore/tcell/v2"
)

/*
trueColorCount is the number of colors tcell reports for a terminal that can show any 24-bit RGB color.
*/
const trueColorCount = 1 << 24

/*
trueColorOverrideVariable is the environment variable tcell reads when it opens a terminal: "disable" turns 24-bit
color off, and any other value that is not empty turns it on, whatever the terminal's description says.
*/
const trueColorOverrideVariable = "TCELL_TRUECOLOR"

/*
noColorVariable is the environment variable that, when it is not empty, asks programs to draw without color. tcell
honors it by reporting no colors at all.
*/
const noColorVariable = "NO_COLOR"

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
SetTrueColorForced is a method which allows you to make InitializeTerminal use 24-bit color even when the terminal
does not say it supports it, as often happens over SSH, where the COLORTERM variable that announces 24-bit color is
not passed on. Without it, such a terminal is quietly limited to the colors its description lists, usually 256. It is
off by default, and takes effect at the next InitializeTerminal call, not in a session that is already running. In
addition, the following should be noted:

  - Forcing works by setting TCELL_TRUECOLOR to "enable" while InitializeTerminal opens the terminal, and putting the
    variable back afterwards, so programs started later do not inherit it.

  - A TCELL_TRUECOLOR value the user has set is left alone, so a user can still turn 24-bit color off with
    TCELL_TRUECOLOR=disable.

  - A terminal that cannot show 24-bit color shows wrong colors, or none, when it is forced, so only force it when
    your users are known to have terminals that can.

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
returns false when no session is running, including in debug mode, where there is no terminal.

Example:

	if !IsTrueColorEnabled() {
		useBasicPalette()
	}
*/
func IsTrueColorEnabled() bool {
	commonResource.displayUpdate.RLock()
	defer commonResource.displayUpdate.RUnlock()
	if commonResource.isTerminated || commonResource.screen == nil {
		return false
	}
	return commonResource.screen.Colors() >= trueColorCount
}

/*
GetTrueColorWarning is a method which allows you to obtain the message telling the user that the terminal is not
using 24-bit color and how to turn it on, for the running session, or for the last one after it has ended. An empty
string is returned when there is nothing to warn about. It is useful for showing the warning inside your program, for
example in a status bar, instead of, or as well as, on standard error.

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
applyTrueColorOverride is a method which allows you to set TCELL_TRUECOLOR to "enable", so that tcell opens the
terminal with 24-bit color, and obtain a function that puts the variable back as it was. Nothing is changed, and the
returned function does nothing, when isForced is false or the variable already has a value.

Example:

	restoreEnvironment := applyTrueColorOverride(true)
	defer restoreEnvironment()
*/
func applyTrueColorOverride(isForced bool) func() {
	originalValue, isOriginallySet := os.LookupEnv(trueColorOverrideVariable)
	if !isForced || originalValue != "" {
		return func() {}
	}
	if err := os.Setenv(trueColorOverrideVariable, "enable"); err != nil {
		return func() {}
	}
	return func() {
		if isOriginallySet {
			_ = os.Setenv(trueColorOverrideVariable, originalValue)
		} else {
			_ = os.Unsetenv(trueColorOverrideVariable)
		}
	}
}

/*
getTrueColorWarningForScreen is a method which allows you to obtain a message telling the user that the given screen
is not using 24-bit color and how to turn it on, or an empty string when there is nothing to warn about. There is
nothing to warn about when the screen is nil, when it uses 24-bit color, or when the user asked for fewer colors by
setting NO_COLOR, or TCELL_TRUECOLOR to "disable".

Example:

	warning := getTrueColorWarningForScreen(commonResource.screen)
*/
func getTrueColorWarningForScreen(screen tcell.Screen) string {
	if screen == nil || os.Getenv(noColorVariable) != "" || os.Getenv(trueColorOverrideVariable) == "disable" {
		return ""
	}
	colorCount := screen.Colors()
	if colorCount >= trueColorCount {
		return ""
	}
	return fmt.Sprintf("24-bit color was not detected for this terminal (TERM=%q), so only %d colors were used. "+
		"If the terminal supports 24-bit color, as most modern terminals do, set COLORTERM=truecolor before "+
		"starting the program; over SSH this variable is usually not passed on.", os.Getenv("TERM"), colorCount)
}

/*
recordTrueColorWarning is a method which allows you to store the warning about a new session's screen colors, so
GetTrueColorWarning returns it and RestoreTerminalSettings prints it once. A nil screen, as in debug mode, clears the
warning.

Example:

	recordTrueColorWarning(commonResource.screen)
*/
func recordTrueColorWarning(screen tcell.Screen) {
	warning := getTrueColorWarningForScreen(screen)
	trueColorState.mutex.Lock()
	defer trueColorState.mutex.Unlock()
	trueColorState.warning = warning
	trueColorState.isWarningPending = warning != ""
}

/*
printPendingTrueColorWarning is a method which allows you to print the session's warning about its colors to standard
error, once per session, unless SetTrueColorWarningPrinted turned printing off. It must only be called once the
screen has been released, so the message lands in the user's normal terminal.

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
