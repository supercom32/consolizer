package consolizer

import (
	"os"
	"os/signal"
	"sync"
	"syscall"
)

/*
closeRequestedExitStatus is the exit status used when the user closes the display, such as a window, which is a normal
way to end a program.
*/
const closeRequestedExitStatus = 0

/*
signalExitStatus is the exit status used when the program is ended by a signal, as consolizer has always used.
*/
const signalExitStatus = 1

/*
closePolicyType is a class which allows you to hold the application's close handler and the signal watcher of the
current session. Every field is guarded by mutex.
*/
type closePolicyType struct {
	mutex         sync.Mutex
	handler       func() bool
	signalChannel chan os.Signal
	stopChannel   chan struct{}
}

/*
closePolicy is a variable which holds the close handler and signal watcher shared by every session in the process.
*/
var closePolicy closePolicyType

/*
exitProcess is a variable which holds the function that ends the process. It is os.Exit, and exists so the close
policy has one place where the process ends.
*/
var exitProcess = os.Exit

/*
SetCloseRequestedHandler is a method which allows you to decide what happens when the user asks to close the program:
by closing its window, or by sending it SIGINT, SIGTERM, SIGQUIT, or SIGHUP, as pressing Ctrl+C in a terminal does.
The handler is called once for each request. If it returns true the request is cancelled and the program keeps
running; if it returns false, or no handler is set, consolizer restores the display with RestoreTerminalSettings and
ends the program. In addition, the following should be noted:

  - Closing a window ends the program with status 0, since it is a normal action. A signal ends it with status 1,
    as consolizer has always done.

  - The program is ended with os.Exit, so deferred calls do not run. An application that must save its state on
    close does so in the handler, before returning false.

  - The handler is called on its own goroutine with no consolizer lock held, so it may call any consolizer function,
    including showing a dialog that asks the user to confirm.

  - Passing nil removes the handler. The handler stays set across sessions.

Example:

	SetCloseRequestedHandler(func() bool {
		saveDocument()
		return false
	})
*/
func SetCloseRequestedHandler(handler func() bool) {
	closePolicy.mutex.Lock()
	defer closePolicy.mutex.Unlock()
	closePolicy.handler = handler
}

/*
getCloseRequestedHandler is a method which allows you to obtain the close handler the application set, or nil.

Example:

	handler := getCloseRequestedHandler()
*/
func getCloseRequestedHandler() func() bool {
	closePolicy.mutex.Lock()
	defer closePolicy.mutex.Unlock()
	return closePolicy.handler
}

/*
applyClosePolicy is a method which allows you to handle one request to close the program: the application's handler is
asked first, and unless it cancels the request, the display is restored and the process ends with the given status. It
must not be called from the event goroutine, since RestoreTerminalSettings waits for that goroutine to stop.

Example:

	go applyClosePolicy(closeRequestedExitStatus)
*/
func applyClosePolicy(exitStatus int) {
	if handler := getCloseRequestedHandler(); handler != nil && handler() {
		return
	}
	RestoreTerminalSettings()
	exitProcess(exitStatus)
}

/*
startSignalWatcher is a method which allows you to start watching for SIGINT, SIGTERM, SIGQUIT, and SIGHUP for the
current session, applying the close policy with status 1 to each one. A watcher left from an earlier session is
stopped first. In addition, the following should be noted:

  - The signal channel is buffered, because signal.Notify drops a signal that cannot be delivered at once.

  - While the watcher runs, these signals no longer end the program by themselves; the close policy decides.

Example:

	startSignalWatcher()
*/
func startSignalWatcher() {
	stopSignalWatcher()
	signalChannel := make(chan os.Signal, 1)
	stopChannel := make(chan struct{})
	signal.Notify(signalChannel, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGHUP)
	closePolicy.mutex.Lock()
	closePolicy.signalChannel = signalChannel
	closePolicy.stopChannel = stopChannel
	closePolicy.mutex.Unlock()
	go func() {
		for {
			select {
			case <-stopChannel:
				return
			case <-signalChannel:
				applyClosePolicy(signalExitStatus)
			}
		}
	}()
}

/*
stopSignalWatcher is a method which allows you to stop the current session's signal watcher, so the signals end the
program by themselves again and the watcher's goroutine exits. It does not wait for the goroutine, because the
goroutine itself calls this through RestoreTerminalSettings when it handles a signal. It does nothing when no watcher
is running.

Example:

	stopSignalWatcher()
*/
func stopSignalWatcher() {
	closePolicy.mutex.Lock()
	defer closePolicy.mutex.Unlock()
	if closePolicy.signalChannel == nil {
		return
	}
	signal.Stop(closePolicy.signalChannel)
	close(closePolicy.stopChannel)
	closePolicy.signalChannel = nil
	closePolicy.stopChannel = nil
}
