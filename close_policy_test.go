package consolizer

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/backend/memorybackend"
)

/*
closePolicyChildVariable is the environment variable that makes TestClosePolicyChildProcess act as the child process
of a close policy test, naming the scenario it runs.
*/
const closePolicyChildVariable = "CONSOLIZER_CLOSE_POLICY_CHILD"

/*
childFiniMarker is printed by the child's backend when it is finished, so the parent can tell that the display was
restored before the process ended.
*/
const childFiniMarker = "BACKEND FINISHED"

/*
reportingBackendType is a class which allows you to see, from outside the process, that a memory backend was
finished: its Fini prints childFiniMarker.
*/
type reportingBackendType struct {
	*memorybackend.BackendType
}

/*
Fini is a method which allows you to report that the backend is being finished and then finish it.

Example:

	display.Fini()
*/
func (shared reportingBackendType) Fini() {
	fmt.Println(childFiniMarker)
	shared.BackendType.Fini()
}

/*
TestClosePolicyChildProcess is a test which allows you to run one close policy scenario inside a child process started
by TestClosePolicyExitStatuses. It does nothing unless CONSOLIZER_CLOSE_POLICY_CHILD names the scenario: "close"
injects a close request, and "signal" sends the process SIGTERM. Either way the process should end on its own.

Example:

	Expected inputs and outputs:
	    CONSOLIZER_CLOSE_POLICY_CHILD=close -> "BACKEND FINISHED" printed, then exit status 0
	    CONSOLIZER_CLOSE_POLICY_CHILD=signal -> "BACKEND FINISHED" printed, then exit status 1
	    the variable unset -> the test returns at once
*/
func TestClosePolicyChildProcess(test *testing.T) {
	scenario := os.Getenv(closePolicyChildVariable)
	if scenario == "" {
		return
	}
	display := reportingBackendType{BackendType: memorybackend.New(20, 5)}
	if err := InitializeWithBackend(display, 20, 5); err != nil {
		fmt.Println("INITIALIZE FAILED:", err)
		os.Exit(2)
	}
	switch scenario {
	case "close":
		display.InjectEvent(backend.CloseRequestedEvent{})
	case "signal":
		if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
			fmt.Println("KILL FAILED:", err)
			os.Exit(2)
		}
	default:
		fmt.Println("UNKNOWN SCENARIO:", scenario)
		os.Exit(2)
	}
	time.Sleep(10 * time.Second)
	fmt.Println("STILL RUNNING")
	os.Exit(3)
}

/*
TestClosePolicyExitStatuses is a test which allows you to verify, in child processes, that with no close handler a
close request restores the display and ends the process with status 0, and SIGTERM restores it and ends the process
with status 1.

Example:

	Expected inputs and outputs:
	    child "close" -> output contains "BACKEND FINISHED", exit status 0
	    child "signal" -> output contains "BACKEND FINISHED", exit status 1
*/
func TestClosePolicyExitStatuses(test *testing.T) {
	if os.Getenv(closePolicyChildVariable) != "" {
		return
	}
	for _, scenario := range []struct {
		name               string
		expectedExitStatus int
	}{{"close", 0}, {"signal", 1}} {
		command := exec.Command(os.Args[0], "-test.run=^TestClosePolicyChildProcess$", "-test.count=1")
		command.Env = append(os.Environ(), closePolicyChildVariable+"="+scenario.name)
		output, err := command.CombinedOutput()
		exitStatus := 0
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			exitStatus = exitError.ExitCode()
		} else if err != nil {
			test.Fatalf("%s: could not run the child process: %v", scenario.name, err)
		}
		if exitStatus != scenario.expectedExitStatus {
			test.Errorf("%s: the child exited with status %d, expected %d; output:\n%s", scenario.name, exitStatus,
				scenario.expectedExitStatus, output)
		}
		if !strings.Contains(string(output), childFiniMarker) {
			test.Errorf("%s: the display was not restored before the child exited; output:\n%s", scenario.name,
				output)
		}
	}
}

/*
TestCloseRequestedHandlerCanCancel is a test which allows you to verify that a close handler returning true keeps the
program and the session running, that it is called exactly once for each request, and that it may call consolizer
functions while it runs.

Example:

	Expected inputs and outputs:
	    handler returning true, two CloseRequestedEvents injected -> handler called exactly twice
	    each call -> UpdateDisplay succeeds inside the handler
	    afterwards -> the session still draws: "alive" appears in the frame
*/
func TestCloseRequestedHandlerCanCancel(test *testing.T) {
	test.Cleanup(func() { SetCloseRequestedHandler(nil) })
	test.Cleanup(RestoreTerminalSettings)
	display := memorybackend.New(20, 3)
	if err := InitializeWithBackend(display, 20, 3); err != nil {
		test.Fatalf("InitializeWithBackend failed: %v", err)
	}
	var callCount atomic.Int32
	SetCloseRequestedHandler(func() bool {
		UpdateDisplay(false)
		callCount.Add(1)
		return true
	})
	display.InjectEvent(backend.CloseRequestedEvent{})
	display.InjectEvent(backend.CloseRequestedEvent{})
	deadline := time.Now().Add(2 * time.Second)
	for callCount.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	if obtainedCount := callCount.Load(); obtainedCount != 2 {
		test.Fatalf("the close handler was called %d times for two requests", obtainedCount)
	}
	layer := AddLayer(0, 0, 20, 3, 1, nil)
	layer.Print("alive")
	UpdateDisplay(false)
	if rowText := display.GetFrame().GetRowText(0); !strings.HasPrefix(rowText, "alive") {
		test.Errorf("after the cancelled requests the session drew %q, expected it to start with \"alive\"", rowText)
	}
}

/*
TestSignalWatcherStopsWithSession is a test which allows you to verify that RestoreTerminalSettings stops the session's
signal watcher, so no watcher goroutine outlives the session, and that a second session starts a new one.

Example:

	Expected inputs and outputs:
	    InitializeWithBackend -> a signal watcher is registered
	    RestoreTerminalSettings -> no signal watcher is registered
	    InitializeWithBackend again, then RestoreTerminalSettings -> registered, then not registered
*/
func TestSignalWatcherStopsWithSession(test *testing.T) {
	test.Cleanup(RestoreTerminalSettings)
	for session := 0; session < 2; session++ {
		if err := InitializeWithBackend(memorybackend.New(10, 2), 10, 2); err != nil {
			test.Fatalf("InitializeWithBackend failed: %v", err)
		}
		if !isSignalWatcherRunning() {
			test.Errorf("session %d: no signal watcher is running", session)
		}
		RestoreTerminalSettings()
		if isSignalWatcherRunning() {
			test.Errorf("session %d: the signal watcher is still running after RestoreTerminalSettings", session)
		}
	}
}

/*
isSignalWatcherRunning is a method which allows you to find out whether a signal watcher is registered.

Example:

	isRunning := isSignalWatcherRunning()
*/
func isSignalWatcherRunning() bool {
	closePolicy.mutex.Lock()
	defer closePolicy.mutex.Unlock()
	return closePolicy.signalChannel != nil
}
