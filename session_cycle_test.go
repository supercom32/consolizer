package consolizer

import (
	"fmt"
	"testing"
	"time"

	"github.com/supercom32/consolizer/backend/memorybackend"
)

/*
TestInitializeAndRestoreCyclesStopEventGoroutines is a test which allows you to verify that 100 consecutive
InitializeWithBackend and RestoreTerminalSettings cycles, each on its own memory backend, all finish
promptly. The event goroutine waits in the backend's PollEvent, so this fails if a stop request can be lost, which
happened when the interrupt was posted before the stop channel was closed. goleak in TestMain then checks that no
goroutine was left running.

Example:

	Expected inputs and outputs:
	    100 x (InitializeWithBackend(memorybackend.New(40, 10), 40, 10), AddLayer, UpdateDisplay,
	    RestoreTerminalSettings) -> all complete within 60 seconds, and no goroutine is leaked
*/
func TestInitializeAndRestoreCyclesStopEventGoroutines(test *testing.T) {
	const cycleCount = 100
	test.Cleanup(RestoreTerminalSettings)
	finished := make(chan error, 1)
	go func() {
		for cycle := 0; cycle < cycleCount; cycle++ {
			if err := InitializeWithBackend(memorybackend.New(40, 10), 40, 10); err != nil {
				finished <- fmt.Errorf("cycle %d: %w", cycle, err)
				return
			}
			layer := AddLayer(0, 0, 40, 10, 1, nil)
			layer.Print("cycle")
			UpdateDisplay(false)
			RestoreTerminalSettings()
		}
		finished <- nil
	}()
	select {
	case err := <-finished:
		if err != nil {
			test.Fatalf("InitializeWithBackend failed: %v", err)
		}
	case <-time.After(60 * time.Second):
		test.Fatalf("%d initialize and restore cycles did not finish within 60 seconds", cycleCount)
	}
}
