package consolizer

import (
	"testing"
	"time"

	"github.com/supercom32/consolizer/backend"
)

/*
startWaitingForClickRelease is a method which allows you to call WaitForClickRelease on another goroutine. The returned
channel is closed when it returns.

Example:

	released := startWaitingForClickRelease()
*/
func startWaitingForClickRelease() <-chan struct{} {
	released := make(chan struct{})
	go func() {
		WaitForClickRelease()
		close(released)
	}()
	return released
}

/*
TestWaitForClickReleaseWaitsForRelease is a test which allows you to verify that WaitForClickRelease returns at once
when no button is pressed, keeps waiting while one is, and returns once SetMouseStatus records that none is. It
replaces a busy loop that read the mouse state without its lock.

Example:

	Expected inputs and outputs:
	    no button pressed -> returns within 2 seconds
	    SetMouseStatus(1, 1, 1, "") -> still waiting after 100 milliseconds
	    SetMouseStatus(1, 1, 2, "") -> still waiting after 100 milliseconds
	    SetMouseStatus(1, 1, 0, "") -> returns within 2 seconds
*/
func TestWaitForClickReleaseWaitsForRelease(test *testing.T) {
	ClearMouseMemory()
	test.Cleanup(ClearMouseMemory)
	select {
	case <-startWaitingForClickRelease():
	case <-time.After(2 * time.Second):
		test.Fatal("WaitForClickRelease did not return with no button pressed")
	}
	SetMouseStatus(1, 1, 1, "")
	released := startWaitingForClickRelease()
	for _, buttonPressed := range []uint{1, 2} {
		SetMouseStatus(1, 1, buttonPressed, "")
		select {
		case <-released:
			test.Fatalf("WaitForClickRelease returned while button %d was pressed", buttonPressed)
		case <-time.After(100 * time.Millisecond):
		}
	}
	SetMouseStatus(1, 1, 0, "")
	select {
	case <-released:
	case <-time.After(2 * time.Second):
		test.Fatal("WaitForClickRelease did not return after the button was released")
	}
}

/*
TestWaitForClickReleaseReturnsOnBackendRelease is a test which allows you to verify, through a session on the memory
backend, that WaitForClickRelease waits while a press reported by the backend is held and returns when the backend
reports the release.

Example:

	Expected inputs and outputs:
	    InjectMouse(2, 1, Button1) -> the button is recorded as pressed; WaitForClickRelease still waiting
	    InjectMouse(2, 1, ButtonNone) -> WaitForClickRelease returns within 2 seconds
*/
func TestWaitForClickReleaseReturnsOnBackendRelease(test *testing.T) {
	resetInputState()
	test.Cleanup(resetInputState)
	display := initializeTestSession(test, 10, 3)
	AddLayer(0, 0, 10, 3, 1, nil)
	UpdateDisplay(false)
	display.InjectMouse(2, 1, backend.Button1, backend.ModNone)
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, _, buttonPressed, _ := GetMouseStatus(); buttonPressed != 0 {
			break
		}
		if time.Now().After(deadline) {
			test.Fatal("the injected press was not recorded within 2 seconds")
		}
		time.Sleep(time.Millisecond)
	}
	released := startWaitingForClickRelease()
	select {
	case <-released:
		test.Fatal("WaitForClickRelease returned while the button was held")
	case <-time.After(100 * time.Millisecond):
	}
	display.InjectMouse(2, 1, backend.ButtonNone, backend.ModNone)
	select {
	case <-released:
	case <-time.After(2 * time.Second):
		test.Fatal("WaitForClickRelease did not return after the backend reported the release")
	}
}
