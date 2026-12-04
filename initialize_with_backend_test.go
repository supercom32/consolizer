package consolizer

import (
	"strings"
	"testing"
	"time"

	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/backend/memorybackend"
)

/*
zeroSizedBackendType is a class which allows you to test a backend that initializes successfully but reports a size of
zero, and to see whether it was finished again.
*/
type zeroSizedBackendType struct {
	*memorybackend.BackendType
	isFinished bool
}

/*
Size is a method which allows you to report a size of zero, as a display whose size cannot be detected would.

Example:

	columns, rows := display.Size()
*/
func (shared *zeroSizedBackendType) Size() (int, int) {
	return 0, 0
}

/*
Fini is a method which allows you to record that the backend was finished and then finish it.

Example:

	display.Fini()
*/
func (shared *zeroSizedBackendType) Fini() {
	shared.isFinished = true
	shared.BackendType.Fini()
}

/*
TestInitializeWithBackendRejectsInvalidArguments is a test which allows you to verify that InitializeWithBackend
returns an error, and starts no session, for a nil backend, a negative size, a backend that cannot be initialized, and
a size of zero on a backend that reports a size of zero, and that it finishes a backend it initialized before failing.

Example:

	Expected inputs and outputs:
	    (nil, 80, 25) -> error mentioning "nil"
	    (memorybackend.New(80, 25), -1, 25) -> error mentioning "-1, 25"
	    (memorybackend.New(0, 5), 0, 5) -> error mentioning "could not initialize the display"
	    (a backend whose Size is (0, 0), 0, 0) -> error mentioning "0, 0", and the backend was finished
	    in every case -> commonResource.backend is not the backend that was passed in
*/
func TestInitializeWithBackendRejectsInvalidArguments(test *testing.T) {
	test.Cleanup(RestoreTerminalSettings)
	zeroSized := &zeroSizedBackendType{BackendType: memorybackend.New(10, 10)}
	cases := []struct {
		display         backend.Backend
		width           int
		height          int
		expectedMessage string
	}{
		{nil, 80, 25, "nil"},
		{memorybackend.New(80, 25), -1, 25, "-1, 25"},
		{memorybackend.New(0, 5), 0, 5, "could not initialize the display"},
		{zeroSized, 0, 0, "0, 0"},
	}
	for caseIndex, currentCase := range cases {
		err := InitializeWithBackend(currentCase.display, currentCase.width, currentCase.height)
		if err == nil || !strings.Contains(err.Error(), currentCase.expectedMessage) {
			test.Errorf("case %d: InitializeWithBackend returned %v, expected an error mentioning %q", caseIndex,
				err, currentCase.expectedMessage)
		}
		if currentCase.display != nil && commonResource.backend == currentCase.display {
			test.Errorf("case %d: a failed InitializeWithBackend installed its backend", caseIndex)
		}
	}
	if !zeroSized.isFinished {
		test.Errorf("a backend that was initialized and then rejected was not finished")
	}
}

/*
TestInitializeWithBackendRunsSessionOnMemoryBackend is a test which allows you to verify that a session started with
InitializeWithBackend draws on the given backend, reads its input, and finishes it on RestoreTerminalSettings, and that
a finished backend cannot start a second session.

Example:

	Expected inputs and outputs:
	    InitializeWithBackend(memorybackend.New(20, 4), 20, 4), Print "Hello" at (1, 1), UpdateDisplay
	        -> frame row 1 reads " Hello" followed by spaces
	    InjectKey("x") -> Inkey returns "x" within 2 seconds
	    RestoreTerminalSettings -> the backend's Size is (0, 0)
	    InitializeWithBackend with the same backend again -> an error
*/
func TestInitializeWithBackendRunsSessionOnMemoryBackend(test *testing.T) {
	test.Cleanup(RestoreTerminalSettings)
	display := memorybackend.New(20, 4)
	if err := InitializeWithBackend(display, 20, 4); err != nil {
		test.Fatalf("InitializeWithBackend failed: %v", err)
	}
	layer := AddLayer(0, 0, 20, 4, 1, nil)
	layer.Locate(1, 1)
	layer.Print("Hello")
	UpdateDisplay(false)
	if rowText := display.GetFrame().GetRowText(1); !strings.HasPrefix(rowText, " Hello") {
		test.Errorf("row 1 reads %q, expected it to start with \" Hello\"", rowText)
	}
	display.InjectKey("x", backend.ModNone)
	deadline := time.Now().Add(2 * time.Second)
	var keystroke []rune
	for keystroke == nil && time.Now().Before(deadline) {
		keystroke = Inkey()
		time.Sleep(time.Millisecond)
	}
	if string(keystroke) != "x" {
		test.Errorf("Inkey returned %q, expected \"x\"", string(keystroke))
	}
	RestoreTerminalSettings()
	if columns, rows := display.Size(); columns != 0 || rows != 0 {
		test.Errorf("after RestoreTerminalSettings the backend still reports size (%d, %d)", columns, rows)
	}
	if err := InitializeWithBackend(display, 20, 4); err == nil {
		test.Errorf("a finished backend should not start a second session")
	}
}

/*
TestInitializeWithBackendAutoSizeFollowsResize is a test which allows you to verify that a session started with a
size of zero takes the backend's size and follows a resize the backend reports, after the resize debounce delay.

Example:

	Expected inputs and outputs:
	    InitializeWithBackend(memorybackend.New(30, 8), 0, 0) -> logical size 30x8
	    display.Resize(50, 12) -> logical size 50x12 within 2 seconds
*/
func TestInitializeWithBackendAutoSizeFollowsResize(test *testing.T) {
	test.Cleanup(RestoreTerminalSettings)
	display := memorybackend.New(30, 8)
	if err := InitializeWithBackend(display, 0, 0); err != nil {
		test.Fatalf("InitializeWithBackend failed: %v", err)
	}
	if width, height := getLogicalSizeForTest(); width != 30 || height != 8 {
		test.Fatalf("the logical size is %dx%d, expected 30x8", width, height)
	}
	if err := display.Resize(50, 12); err != nil {
		test.Fatalf("Resize failed: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if width, height := getLogicalSizeForTest(); width == 50 && height == 12 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	width, height := getLogicalSizeForTest()
	test.Errorf("the logical size is %dx%d two seconds after the resize, expected 50x12", width, height)
}

/*
getLogicalSizeForTest is a method which allows you to read the logical drawing size under the UI lock, which is the
lock the resize handling changes it under.

Example:

	width, height := getLogicalSizeForTest()
*/
func getLogicalSizeForTest() (int, int) {
	defer lockUIState()()
	return commonResource.terminalWidth, commonResource.terminalHeight
}
