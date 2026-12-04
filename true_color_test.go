package consolizer

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

/*
trueColorScreenType is a structure which wraps a tcell simulation screen so that it reports 24-bit color, as a
terminal with 24-bit color does. The simulation screen itself always reports 256 colors.
*/
type trueColorScreenType struct {
	tcell.SimulationScreen
}

/*
Colors is a method which allows you to obtain the number of colors the wrapped screen reports, which is always the
24-bit color count.

Example:

	colorCount := screen.Colors()
*/
func (shared trueColorScreenType) Colors() int {
	return trueColorCount
}

/*
captureStandardError is a method which allows you to run an action and obtain everything it wrote to standard error.
Standard error is put back even if the action panics.

Example:

	output := captureStandardError(test, RestoreTerminalSettings)
*/
func captureStandardError(test *testing.T, action func()) string {
	test.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		test.Fatalf("could not create a pipe for standard error: %v", err)
	}
	defer reader.Close()
	originalStandardError := os.Stderr
	os.Stderr = writer
	func() {
		defer func() { os.Stderr = originalStandardError }()
		action()
	}()
	if err := writer.Close(); err != nil {
		test.Fatalf("could not close the standard error pipe: %v", err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		test.Fatalf("could not read the captured standard error: %v", err)
	}
	return string(output)
}

/*
setTrueColorEnvironment is a method which allows you to clear the environment variables that change tcell's colors,
NO_COLOR and TCELL_TRUECOLOR, for the length of the test, and to put the 24-bit color settings and the recorded
warning back to their defaults when it ends.

Example:

	setTrueColorEnvironment(test)
*/
func setTrueColorEnvironment(test *testing.T) {
	test.Helper()
	test.Setenv(noColorVariable, "")
	test.Setenv(trueColorOverrideVariable, "")
	test.Cleanup(func() {
		SetTrueColorForced(false)
		SetTrueColorWarningPrinted(true)
		recordTrueColorWarning(nil)
	})
}

/*
newInitializedSimulationScreen is a method which allows you to obtain an initialized tcell simulation screen, which
reports 256 colors, and have it finished when the test ends.

Example:

	screen := newInitializedSimulationScreen(test)
*/
func newInitializedSimulationScreen(test *testing.T) tcell.SimulationScreen {
	test.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		test.Fatalf("could not initialize the simulation screen: %v", err)
	}
	test.Cleanup(screen.Fini)
	return screen
}

/*
TestTrueColorWarningIsPrintedOnceWhenTheSessionEnds is a test which allows you to verify that a session on a screen
without 24-bit color records a warning, which is printed to standard error by the first RestoreTerminalSettings call
only, and which GetTrueColorWarning still returns after the session has ended.

Example:

	Expected inputs and outputs:
	    recordTrueColorWarning(simulation screen reporting 256 colors)
	        -> GetTrueColorWarning() mentions "256 colors" and "COLORTERM=truecolor"
	    first RestoreTerminalSettings -> standard error is the warning followed by a newline
	    second RestoreTerminalSettings -> standard error is empty
	    afterwards -> GetTrueColorWarning() still returns the warning
*/
func TestTrueColorWarningIsPrintedOnceWhenTheSessionEnds(test *testing.T) {
	setTrueColorEnvironment(test)
	recordTrueColorWarning(newInitializedSimulationScreen(test))
	warning := GetTrueColorWarning()
	if !strings.Contains(warning, "256 colors") || !strings.Contains(warning, "COLORTERM=truecolor") {
		test.Fatalf("GetTrueColorWarning returned %q, expected it to mention 256 colors and COLORTERM=truecolor",
			warning)
	}
	if output := captureStandardError(test, RestoreTerminalSettings); output != warning+"\n" {
		test.Errorf("the first RestoreTerminalSettings printed %q, expected %q", output, warning+"\n")
	}
	if output := captureStandardError(test, RestoreTerminalSettings); output != "" {
		test.Errorf("the second RestoreTerminalSettings printed %q, expected nothing", output)
	}
	if GetTrueColorWarning() != warning {
		test.Errorf("GetTrueColorWarning returned %q after the session ended, expected %q", GetTrueColorWarning(),
			warning)
	}
}

/*
TestTrueColorWarningIsNotPrintedWhenPrintingIsTurnedOff is a test which allows you to verify that
SetTrueColorWarningPrinted(false) stops RestoreTerminalSettings printing the warning, while GetTrueColorWarning still
returns it.

Example:

	Expected inputs and outputs:
	    SetTrueColorWarningPrinted(false), recordTrueColorWarning(simulation screen reporting 256 colors)
	        -> RestoreTerminalSettings prints nothing, GetTrueColorWarning() is not empty
*/
func TestTrueColorWarningIsNotPrintedWhenPrintingIsTurnedOff(test *testing.T) {
	setTrueColorEnvironment(test)
	SetTrueColorWarningPrinted(false)
	recordTrueColorWarning(newInitializedSimulationScreen(test))
	if output := captureStandardError(test, RestoreTerminalSettings); output != "" {
		test.Errorf("RestoreTerminalSettings printed %q with printing turned off, expected nothing", output)
	}
	if GetTrueColorWarning() == "" {
		test.Errorf("GetTrueColorWarning returned nothing, expected the warning to be kept")
	}
}

/*
TestTrueColorWarningIsClearedWithoutAScreen is a test which allows you to verify that a session without a screen, as
in debug mode, clears the last session's warning and prints nothing.

Example:

	Expected inputs and outputs:
	    recordTrueColorWarning(simulation screen reporting 256 colors), then recordTrueColorWarning(nil)
	        -> GetTrueColorWarning() is "", RestoreTerminalSettings prints nothing
*/
func TestTrueColorWarningIsClearedWithoutAScreen(test *testing.T) {
	setTrueColorEnvironment(test)
	recordTrueColorWarning(newInitializedSimulationScreen(test))
	recordTrueColorWarning(nil)
	if warning := GetTrueColorWarning(); warning != "" {
		test.Errorf("GetTrueColorWarning returned %q without a screen, expected nothing", warning)
	}
	if output := captureStandardError(test, RestoreTerminalSettings); output != "" {
		test.Errorf("RestoreTerminalSettings printed %q without a screen, expected nothing", output)
	}
}

/*
TestSetTrueColorForcedIsRemembered is a test which allows you to verify that SetTrueColorForced stores the setting
InitializeTerminal uses when it opens the terminal, and that it is off by default.

Example:

	Expected inputs and outputs:
	    by default -> isTrueColorForced() false
	    SetTrueColorForced(true) -> isTrueColorForced() true
	    SetTrueColorForced(false) -> isTrueColorForced() false
*/
func TestSetTrueColorForcedIsRemembered(test *testing.T) {
	setTrueColorEnvironment(test)
	if isTrueColorForced() {
		test.Errorf("true color is forced by default, expected it to be off")
	}
	SetTrueColorForced(true)
	if !isTrueColorForced() {
		test.Errorf("SetTrueColorForced(true) was not remembered")
	}
	SetTrueColorForced(false)
	if isTrueColorForced() {
		test.Errorf("SetTrueColorForced(false) was not remembered")
	}
}

/*
TestApplyTrueColorOverride is a test which allows you to verify that applyTrueColorOverride sets TCELL_TRUECOLOR to
"enable" only when forcing is asked for and the variable has no value, and that the returned function puts the
variable back exactly as it was.

Example:

	Expected inputs and outputs:
	    isForced false, variable unset -> unset while applied, unset after restoring
	    isForced true, variable unset -> "enable" while applied, unset after restoring
	    isForced true, variable set to "" -> "enable" while applied, set to "" after restoring
	    isForced true, variable "disable" -> "disable" while applied, "disable" after restoring
*/
func TestApplyTrueColorOverride(test *testing.T) {
	cases := []struct {
		name                 string
		isForced             bool
		originalValue        string
		isOriginallySet      bool
		expectedAppliedValue string
		isExpectedAppliedSet bool
	}{
		{"not forced", false, "", false, "", false},
		{"forced and unset", true, "", false, "enable", true},
		{"forced and empty", true, "", true, "enable", true},
		{"forced and disabled", true, "disable", true, "disable", true},
	}
	for _, currentCase := range cases {
		test.Run(currentCase.name, func(test *testing.T) {
			test.Setenv(trueColorOverrideVariable, currentCase.originalValue)
			if !currentCase.isOriginallySet {
				if err := os.Unsetenv(trueColorOverrideVariable); err != nil {
					test.Fatalf("could not unset %s: %v", trueColorOverrideVariable, err)
				}
			}
			restoreEnvironment := applyTrueColorOverride(currentCase.isForced)
			value, isSet := os.LookupEnv(trueColorOverrideVariable)
			if value != currentCase.expectedAppliedValue || isSet != currentCase.isExpectedAppliedSet {
				test.Errorf("while applied, %s is (%q, set %v), expected (%q, set %v)", trueColorOverrideVariable,
					value, isSet, currentCase.expectedAppliedValue, currentCase.isExpectedAppliedSet)
			}
			restoreEnvironment()
			value, isSet = os.LookupEnv(trueColorOverrideVariable)
			if value != currentCase.originalValue || isSet != currentCase.isOriginallySet {
				test.Errorf("after restoring, %s is (%q, set %v), expected (%q, set %v)", trueColorOverrideVariable,
					value, isSet, currentCase.originalValue, currentCase.isOriginallySet)
			}
		})
	}
}

/*
TestGetTrueColorWarningForScreen is a test which allows you to verify that a screen without 24-bit color produces a
warning naming the terminal and its color count, and that nothing is produced without a screen, for a screen with
24-bit color, or when the user asked for fewer colors.

Example:

	Expected inputs and outputs:
	    nil screen -> ""
	    simulation screen reporting 256 colors, TERM "xterm-256color"
	        -> mentions "TERM=\"xterm-256color\"", "256 colors", and "COLORTERM=truecolor"
	    screen reporting 24-bit color -> ""
	    the 256 color screen with NO_COLOR "1" -> ""
	    the 256 color screen with TCELL_TRUECOLOR "disable" -> ""
*/
func TestGetTrueColorWarningForScreen(test *testing.T) {
	setTrueColorEnvironment(test)
	test.Setenv("TERM", "xterm-256color")
	if warning := getTrueColorWarningForScreen(nil); warning != "" {
		test.Errorf("a nil screen gave %q, expected nothing", warning)
	}
	screen := newInitializedSimulationScreen(test)
	warning := getTrueColorWarningForScreen(screen)
	for _, expectedText := range []string{`TERM="xterm-256color"`, "256 colors", "COLORTERM=truecolor"} {
		if !strings.Contains(warning, expectedText) {
			test.Errorf("the warning %q does not mention %s", warning, expectedText)
		}
	}
	if warning := getTrueColorWarningForScreen(trueColorScreenType{screen}); warning != "" {
		test.Errorf("a 24-bit color screen gave %q, expected nothing", warning)
	}
	test.Setenv(noColorVariable, "1")
	if warning := getTrueColorWarningForScreen(screen); warning != "" {
		test.Errorf("NO_COLOR gave %q, expected nothing", warning)
	}
	test.Setenv(noColorVariable, "")
	test.Setenv(trueColorOverrideVariable, "disable")
	if warning := getTrueColorWarningForScreen(screen); warning != "" {
		test.Errorf("TCELL_TRUECOLOR=disable gave %q, expected nothing", warning)
	}
}

/*
TestIsTrueColorEnabled is a test which allows you to verify that IsTrueColorEnabled reports the running session's
screen colors, and false when there is no running session.

Example:

	Expected inputs and outputs:
	    no screen -> false
	    screen reporting 256 colors -> false
	    screen reporting 24-bit color -> true
	    screen reporting 24-bit color after the session is terminated -> false
*/
func TestIsTrueColorEnabled(test *testing.T) {
	originalScreen := commonResource.screen
	originalIsTerminated := commonResource.isTerminated
	test.Cleanup(func() {
		commonResource.displayUpdate.Lock()
		commonResource.screen = originalScreen
		commonResource.isTerminated = originalIsTerminated
		commonResource.displayUpdate.Unlock()
	})
	setScreen := func(screen tcell.Screen, isTerminated bool) {
		commonResource.displayUpdate.Lock()
		commonResource.screen = screen
		commonResource.isTerminated = isTerminated
		commonResource.displayUpdate.Unlock()
	}
	screen := newInitializedSimulationScreen(test)
	cases := []struct {
		name         string
		screen       tcell.Screen
		isTerminated bool
		expected     bool
	}{
		{"no screen", nil, false, false},
		{"256 colors", screen, false, false},
		{"24-bit color", trueColorScreenType{screen}, false, true},
		{"terminated", trueColorScreenType{screen}, true, false},
	}
	for _, currentCase := range cases {
		setScreen(currentCase.screen, currentCase.isTerminated)
		if isEnabled := IsTrueColorEnabled(); isEnabled != currentCase.expected {
			test.Errorf("%s: IsTrueColorEnabled returned %v, expected %v", currentCase.name, isEnabled,
				currentCase.expected)
		}
	}
}
