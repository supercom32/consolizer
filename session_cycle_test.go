package consolizer

import (
	"testing"
	"time"
)

/*
TestInitializeAndRestoreCyclesStopEventGoroutines is a test which allows you to verify that 100 consecutive
InitializeTerminal and RestoreTerminalSettings cycles in debug mode, each on its own memory backend, all finish
promptly. The event goroutine waits in the backend's PollEvent, so this fails if a stop request can be lost, which
happened when the interrupt was posted before the stop channel was closed. goleak in TestMain then checks that no
goroutine was left running.

Example:

	Expected inputs and outputs:
	    100 x (InitializeTerminal(40, 10), AddLayer, UpdateDisplay, RestoreTerminalSettings) -> all complete within
	    60 seconds, and no goroutine is leaked
*/
func TestInitializeAndRestoreCyclesStopEventGoroutines(test *testing.T) {
	const cycleCount = 100
	previousDebugSetting := commonResource.isDebugEnabled
	test.Cleanup(func() { commonResource.isDebugEnabled = previousDebugSetting })
	commonResource.isDebugEnabled = true
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		for cycle := 0; cycle < cycleCount; cycle++ {
			InitializeTerminal(40, 10)
			layer := AddLayer(0, 0, 40, 10, 1, nil)
			layer.Print("cycle")
			UpdateDisplay(false)
			RestoreTerminalSettings()
		}
	}()
	select {
	case <-finished:
	case <-time.After(60 * time.Second):
		test.Fatalf("%d initialize and restore cycles did not finish within 60 seconds", cycleCount)
	}
}
