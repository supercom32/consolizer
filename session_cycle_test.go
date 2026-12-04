package consolizer

import (
	"fmt"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/backend"
	"github.com/supercom32/consolizer/backend/memorybackend"
	"github.com/supercom32/consolizer/backend/tcellbackend"
)

/*
TestInitializeAndRestoreCyclesStopEventGoroutines is a test which allows you to verify, for the memory backend and for
the tcell backend on a simulation screen, that 100 consecutive InitializeWithBackend and RestoreTerminalSettings
cycles, each on a new backend, all finish promptly. The event goroutine waits in the backend's PollEvent, so this
fails if a stop request can be lost, which happened when the interrupt was posted before the stop channel was closed.
goleak in TestMain then checks that no goroutine was left running.

Example:

	Expected inputs and outputs:
	    "memory": 100 x (InitializeWithBackend(memorybackend.New(40, 10), 40, 10), AddLayer, UpdateDisplay,
	        RestoreTerminalSettings) -> all complete within 60 seconds
	    "tcell": the same with tcellbackend.NewWithScreen(tcell.NewSimulationScreen("")) -> all complete within
	        60 seconds
	    afterwards -> no goroutine is leaked
*/
func TestInitializeAndRestoreCyclesStopEventGoroutines(test *testing.T) {
	factories := []struct {
		name    string
		factory func() backend.Backend
	}{
		{"memory", func() backend.Backend { return memorybackend.New(40, 10) }},
		{"tcell", func() backend.Backend { return tcellbackend.NewWithScreen(tcell.NewSimulationScreen("")) }},
	}
	for _, currentFactory := range factories {
		test.Run(currentFactory.name, func(test *testing.T) {
			runInitializeAndRestoreCycles(test, currentFactory.factory)
		})
	}
}

/*
runInitializeAndRestoreCycles is a method which allows you to run 100 session cycles on new backends from the factory,
failing the test if a cycle cannot start or if all of them do not finish within 60 seconds.

Example:

	runInitializeAndRestoreCycles(test, func() backend.Backend { return memorybackend.New(40, 10) })
*/
func runInitializeAndRestoreCycles(test *testing.T, factory func() backend.Backend) {
	const cycleCount = 100
	test.Cleanup(RestoreTerminalSettings)
	finished := make(chan error, 1)
	go func() {
		for cycle := 0; cycle < cycleCount; cycle++ {
			if err := InitializeWithBackend(factory(), 40, 10); err != nil {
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
