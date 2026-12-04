package consolizer

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/backend/memorybackend"
	"github.com/supercom32/consolizer/backend/tcellbackend"
)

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
setTrueColorEnvironment is a method which allows you to clear the environment variables that change the tcell
backend's colors, NO_COLOR and TCELL_TRUECOLOR, for the length of the test, and to put the 24-bit color settings back
to their defaults when it ends.

Example:

	setTrueColorEnvironment(test)
*/
func setTrueColorEnvironment(test *testing.T) {
	test.Helper()
	test.Setenv("NO_COLOR", "")
	test.Setenv("TCELL_TRUECOLOR", "")
	test.Cleanup(func() {
		SetTrueColorForced(false)
		SetTrueColorWarningPrinted(true)
	})
}

/*
TestTrueColorWarningIsPrintedOnceWhenTheSessionEnds is a test which allows you to verify that a session on a tcell
screen without 24-bit color records a warning, which is printed to standard error by the first RestoreTerminalSettings
call only, and which GetTrueColorWarning still returns after the session has ended.

Example:

	Expected inputs and outputs:
	    InitializeWithBackend(tcell simulation screen reporting 256 colors, 40, 10)
	        -> IsTrueColorEnabled() false
	        -> GetTrueColorWarning() mentions "256 colors" and "COLORTERM=truecolor"
	    first RestoreTerminalSettings -> standard error is the warning followed by a newline
	    second RestoreTerminalSettings -> standard error is empty
	    afterwards -> GetTrueColorWarning() still returns the warning, IsTrueColorEnabled() false
*/
func TestTrueColorWarningIsPrintedOnceWhenTheSessionEnds(test *testing.T) {
	setTrueColorEnvironment(test)
	test.Cleanup(RestoreTerminalSettings)
	if err := InitializeWithBackend(tcellbackend.NewWithScreen(tcell.NewSimulationScreen("")), 40, 10); err != nil {
		test.Fatalf("InitializeWithBackend failed: %v", err)
	}
	if IsTrueColorEnabled() {
		test.Errorf("IsTrueColorEnabled returned true for a screen reporting 256 colors")
	}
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
	if IsTrueColorEnabled() {
		test.Errorf("IsTrueColorEnabled returned true with no session running")
	}
}

/*
TestTrueColorWarningIsNotPrintedWhenPrintingIsTurnedOff is a test which allows you to verify that
SetTrueColorWarningPrinted(false) stops RestoreTerminalSettings from printing the warning, while GetTrueColorWarning
still returns it.

Example:

	Expected inputs and outputs:
	    SetTrueColorWarningPrinted(false), InitializeWithBackend(tcell simulation screen, 40, 10)
	        -> GetTrueColorWarning() is not empty
	    RestoreTerminalSettings -> standard error is empty
*/
func TestTrueColorWarningIsNotPrintedWhenPrintingIsTurnedOff(test *testing.T) {
	setTrueColorEnvironment(test)
	test.Cleanup(RestoreTerminalSettings)
	SetTrueColorWarningPrinted(false)
	if err := InitializeWithBackend(tcellbackend.NewWithScreen(tcell.NewSimulationScreen("")), 40, 10); err != nil {
		test.Fatalf("InitializeWithBackend failed: %v", err)
	}
	if GetTrueColorWarning() == "" {
		test.Errorf("GetTrueColorWarning returned nothing for a screen reporting 256 colors")
	}
	if output := captureStandardError(test, RestoreTerminalSettings); output != "" {
		test.Errorf("RestoreTerminalSettings printed %q with printing turned off, expected nothing", output)
	}
}

/*
TestTrueColorWarningIsClearedByABackendThatCannotExplainItsColors is a test which allows you to verify that a new
session on a backend without GetTrueColorWarning, such as the memory backend, clears the last session's warning,
prints nothing, and reports 24-bit color as the backend's capabilities say.

Example:

	Expected inputs and outputs:
	    a tcell simulation session, restored with printing turned off -> GetTrueColorWarning() is not empty
	    InitializeWithBackend(memorybackend.New(40, 10), 40, 10)
	        -> GetTrueColorWarning() is "", IsTrueColorEnabled() is the memory backend's IsTrueColor capability
	    RestoreTerminalSettings -> standard error is empty
*/
func TestTrueColorWarningIsClearedByABackendThatCannotExplainItsColors(test *testing.T) {
	setTrueColorEnvironment(test)
	test.Cleanup(RestoreTerminalSettings)
	SetTrueColorWarningPrinted(false)
	if err := InitializeWithBackend(tcellbackend.NewWithScreen(tcell.NewSimulationScreen("")), 40, 10); err != nil {
		test.Fatalf("InitializeWithBackend on the tcell backend failed: %v", err)
	}
	RestoreTerminalSettings()
	if GetTrueColorWarning() == "" {
		test.Fatalf("GetTrueColorWarning returned nothing for a screen reporting 256 colors")
	}
	SetTrueColorWarningPrinted(true)
	display := memorybackend.New(40, 10)
	if err := InitializeWithBackend(display, 40, 10); err != nil {
		test.Fatalf("InitializeWithBackend on the memory backend failed: %v", err)
	}
	if warning := GetTrueColorWarning(); warning != "" {
		test.Errorf("GetTrueColorWarning returned %q on the memory backend, expected nothing", warning)
	}
	if IsTrueColorEnabled() != display.Capabilities().IsTrueColor {
		test.Errorf("IsTrueColorEnabled returned %v, expected the memory backend's %v", IsTrueColorEnabled(),
			display.Capabilities().IsTrueColor)
	}
	if output := captureStandardError(test, RestoreTerminalSettings); output != "" {
		test.Errorf("RestoreTerminalSettings printed %q for the memory backend, expected nothing", output)
	}
}

/*
TestSetTrueColorForcedIsRemembered is a test which allows you to verify that SetTrueColorForced stores the setting
InitializeTerminal passes to the tcell backend, and that it is off by default.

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
