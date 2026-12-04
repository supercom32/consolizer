package memorybackend

import (
	"testing"

	"go.uber.org/goleak"
)

/*
TestMain is a test which allows you to run the package's tests and then fail the run if any goroutine started by them
is still running, which catches event loops, timers, and workers that are never stopped.

Example:

	Expected inputs and outputs:
	    go test ./... -> every test passes and no goroutine other than the test runner's own is left behind
*/
func TestMain(main *testing.M) {
	goleak.VerifyTestMain(main)
}
