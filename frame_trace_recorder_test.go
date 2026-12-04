package consolizer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/backend/memorybackend"
	"github.com/supercom32/consolizer/backend/tcellbackend"
)

/*
frameTraceDirectory is the directory, relative to the package, that holds the frame trace golden files recorded in
Phase 0 of the graphics backend plan.
*/
const frameTraceDirectory = "test_data/frame_traces"

/*
frameTraceUpdateVariable is the environment variable that, when set to "true", makes frame trace tests rewrite their
golden files instead of comparing against them.
*/
const frameTraceUpdateVariable = "UPDATE_FRAME_TRACES"

/*
traceRunType is a class which allows you to hold one run of consecutive cell writes that share a row and a style, so
that a trace stores a row of text as one line instead of one line per cell.
*/
type traceRunType struct {
	isActive     bool
	xLocation    int
	yLocation    int
	nextLocation int
	styleKey     string
	text         strings.Builder
}

/*
recordingScreenType is a class which allows you to record every call consolizer makes to the tcell screen that changes
what is drawn, in order, while passing each call on to a tcell simulation screen. It is the reference for the Phase 0
frame traces: the tcell backend introduced in Phase 1 calls the same screen methods, so recording through this type
before and after the refactor must give identical traces. In addition, the following should be noted:

  - Consecutive SetContent calls on the same row, at consecutive columns and with the same style, are stored as one
    run. Any change of row, column, or style, and every Show, Sync, Clear, or annotation, ends the current run, so
    the order of calls is preserved exactly.

  - Annotations added by scenarios are stored in the same stream, prefixed with "#", so a trace also records the
    keyboard buffer, focus, and widget values between frames.

  - Every method is guarded by a mutex because consolizer may draw from more than one goroutine.
*/
type recordingScreenType struct {
	tcell.SimulationScreen
	mutex      sync.Mutex
	lines      []string
	currentRun traceRunType
}

/*
newRecordingScreen is a constructor which allows you to create a recording screen over a new tcell simulation screen.
The screen is not initialized; install it with installSimulationBackend, whose backend initializes it and enables
mouse reporting as InitializeTerminal does on a real terminal.

Example:

	recordingScreen := newRecordingScreen()
*/
func newRecordingScreen() *recordingScreenType {
	return &recordingScreenType{SimulationScreen: tcell.NewSimulationScreen("")}
}

/*
SetContent is a method which allows you to record a cell write and pass it on to the simulation screen.

Example:

	recordingScreen.SetContent(0, 0, 'A', nil, tcell.StyleDefault)
*/
func (shared *recordingScreenType) SetContent(xLocation int, yLocation int, primaryRune rune, combiningRunes []rune,
	style tcell.Style) {
	shared.mutex.Lock()
	shared.recordCell(xLocation, yLocation, primaryRune, combiningRunes, style)
	shared.mutex.Unlock()
	shared.SimulationScreen.SetContent(xLocation, yLocation, primaryRune, combiningRunes, style)
}

/*
Show is a method which allows you to record a request to present the frame and pass it on to the simulation screen.

Example:

	recordingScreen.Show()
*/
func (shared *recordingScreenType) Show() {
	shared.recordEvent("SHOW")
	shared.SimulationScreen.Show()
}

/*
Sync is a method which allows you to record a request to fully redraw the frame and pass it on to the simulation
screen.

Example:

	recordingScreen.Sync()
*/
func (shared *recordingScreenType) Sync() {
	shared.recordEvent("SYNC")
	shared.SimulationScreen.Sync()
}

/*
Clear is a method which allows you to record a request to clear the screen and pass it on to the simulation screen.

Example:

	recordingScreen.Clear()
*/
func (shared *recordingScreenType) Clear() {
	shared.recordEvent("CLEAR")
	shared.SimulationScreen.Clear()
}

/*
annotate is a method which allows you to add a line describing the state between frames, such as the keyboard
buffer or the focused control, to the trace.

Example:

	recordingScreen.annotate("FOCUS button1")
*/
func (shared *recordingScreenType) annotate(text string) {
	shared.recordEvent("# " + text)
}

/*
getTrace is a method which allows you to obtain everything recorded so far as text, one call per line, ending with a
newline.

Example:

	trace := recordingScreen.getTrace()
*/
func (shared *recordingScreenType) getTrace() string {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	shared.flushRun()
	return strings.Join(shared.lines, "\n") + "\n"
}

/*
recordEvent is a method which allows you to end the current run of cells and record a line that is not a cell write.

Example:

	shared.recordEvent("SHOW")
*/
func (shared *recordingScreenType) recordEvent(line string) {
	shared.mutex.Lock()
	defer shared.mutex.Unlock()
	shared.flushRun()
	shared.lines = append(shared.lines, line)
}

/*
recordCell is a method which allows you to add one cell write to the current run, or to end the run and start a new
one when the write does not continue it. The caller must hold the mutex.

Example:

	shared.recordCell(0, 0, 'A', nil, tcell.StyleDefault)
*/
func (shared *recordingScreenType) recordCell(xLocation int, yLocation int, primaryRune rune, combiningRunes []rune,
	style tcell.Style) {
	styleKey := getTraceStyleKey(style)
	run := &shared.currentRun
	isContinuation := run.isActive && run.yLocation == yLocation && run.nextLocation == xLocation &&
		run.styleKey == styleKey && len(combiningRunes) == 0
	if !isContinuation {
		shared.flushRun()
		run.isActive = true
		run.xLocation = xLocation
		run.yLocation = yLocation
		run.styleKey = styleKey
		run.text.Reset()
	}
	run.text.WriteRune(primaryRune)
	for _, combiningRune := range combiningRunes {
		run.text.WriteRune(combiningRune)
	}
	run.nextLocation = xLocation + 1
	if len(combiningRunes) != 0 {
		shared.flushRun()
	}
}

/*
flushRun is a method which allows you to write the current run of cells to the trace as one line and clear it. The
caller must hold the mutex. A line has the form "P x y style text", where text is a Go quoted string.

Example:

	shared.flushRun()
*/
func (shared *recordingScreenType) flushRun() {
	run := &shared.currentRun
	if !run.isActive {
		return
	}
	shared.lines = append(shared.lines, fmt.Sprintf("P %d %d %s %s", run.xLocation, run.yLocation, run.styleKey,
		strconv.Quote(run.text.String())))
	run.isActive = false
}

/*
getTraceStyleKey is a method which allows you to describe a tcell style as compact text: the foreground and
background colors as hexadecimal tcell color values and the attribute mask, separated by colons.

Example:

	styleKey := getTraceStyleKey(tcell.StyleDefault)
	// styleKey is "0:0:0".
*/
func getTraceStyleKey(style tcell.Style) string {
	foregroundColor, backgroundColor, attributes := style.Decompose()
	return fmt.Sprintf("%x:%x:%x", uint64(foregroundColor), uint64(backgroundColor), uint64(attributes))
}

/*
traceSessionType is a class which allows you to drive one frame trace scenario: it owns the recording screen, gives
scenario-local names to layer and control aliases so that traces do not contain random identifiers, and records the
keyboard buffer and focus after every input step. When memoryDisplay is set, the session runs on that memory backend
instead: input is injected into it as the events the tcell backend would deliver, and the recording screen, which is
not installed, only collects annotations.
*/
type traceSessionType struct {
	test           *testing.T
	screen         *recordingScreenType
	memoryDisplay  *memorybackend.BackendType
	aliasNames     map[string]string
	terminalWidth  int
	terminalHeight int
}

/*
runFrameTraceScenario is a method which allows you to run one frame trace scenario twice, as the subtests "tcell" and
"memory". The tcell run compares its trace with the golden file of the same name, or rewrites the golden file when
UPDATE_FRAME_TRACES is "true". The memory run replays the scenario on a memory backend and compares its annotations,
which hold the keyboard buffer, focus, Inkey results, and widget values, with the annotation lines of the golden file,
so input must behave identically on both backends. The terminal is initialized at the given size and the display may
be larger, which exercises the dead zone outside the logical canvas. In addition, the following should be noted:

  - The background event goroutines are stopped before recording, so every frame comes from the scenario itself and
    traces do not depend on timing.

  - The session starts on a memory backend, which the recording screen then replaces through the tcell backend, so
    drawing takes the same path as on a real terminal. The memory backend is put back and the session restored when
    the test finishes.

  - On a mismatch the obtained trace is written next to the golden file with the suffix ".obtained", and the first
    differing line is reported.

Example:

	runFrameTraceScenario(test, "button_states", 40, 20, 40, 20, func(session *traceSessionType) {
		session.render("initial")
	})
*/
func runFrameTraceScenario(test *testing.T, scenarioName string, terminalWidth int, terminalHeight int,
	screenWidth int, screenHeight int, scenario func(session *traceSessionType)) {
	test.Helper()
	test.Run("tcell", func(test *testing.T) {
		runTcellFrameTraceScenario(test, scenarioName, terminalWidth, terminalHeight, screenWidth, screenHeight,
			scenario)
	})
	test.Run("memory", func(test *testing.T) {
		runMemoryInputTraceScenario(test, scenarioName, terminalWidth, terminalHeight, screenWidth, screenHeight,
			scenario)
	})
}

/*
runTcellFrameTraceScenario is a method which allows you to run a frame trace scenario through the tcell backend on a
recording screen and compare the whole trace with its golden file.

Example:

	runTcellFrameTraceScenario(test, "button_states", 40, 20, 40, 20, runButtonScenario)
*/
func runTcellFrameTraceScenario(test *testing.T, scenarioName string, terminalWidth int, terminalHeight int,
	screenWidth int, screenHeight int, scenario func(session *traceSessionType)) {
	test.Helper()
	resetInputState()
	test.Cleanup(resetInputState)
	initializeTestSession(test, terminalWidth, terminalHeight)
	stopEventGoroutines()
	recordingScreen := newRecordingScreen()
	installSimulationBackend(test, recordingScreen, screenWidth, screenHeight)
	session := &traceSessionType{
		test:           test,
		screen:         recordingScreen,
		aliasNames:     map[string]string{},
		terminalWidth:  terminalWidth,
		terminalHeight: terminalHeight,
	}
	scenario(session)
	compareWithFrameTraceGolden(test, scenarioName, recordingScreen.getTrace())
}

/*
runMemoryInputTraceScenario is a method which allows you to run a frame trace scenario on a memory backend the size of
the recording screen, with the logical canvas at the terminal size, and compare its annotations with the annotation
lines of the golden file. Nothing is compared when UPDATE_FRAME_TRACES is "true", since the golden file is being
rewritten by the tcell run. In addition, the following should be noted:

  - Stopping the event goroutines can leave their interrupt in the backend's queue, so the queue is cleared before
    the scenario starts. Otherwise the first input step would read the interrupt and every later step would be one
    event behind.

Example:

	runMemoryInputTraceScenario(test, "button_states", 40, 20, 40, 20, runButtonScenario)
*/
func runMemoryInputTraceScenario(test *testing.T, scenarioName string, terminalWidth int, terminalHeight int,
	screenWidth int, screenHeight int, scenario func(session *traceSessionType)) {
	test.Helper()
	if os.Getenv(frameTraceUpdateVariable) == "true" {
		test.Skip("the golden files are being rewritten")
	}
	goldenBytes, err := os.ReadFile(filepath.Join(frameTraceDirectory, scenarioName+".trace"))
	if err != nil {
		test.Fatalf("could not read the golden trace: %v", err)
	}
	resetInputState()
	test.Cleanup(resetInputState)
	display := memorybackend.New(screenWidth, screenHeight)
	if err := InitializeWithBackend(display, terminalWidth, terminalHeight); err != nil {
		test.Fatalf("InitializeWithBackend failed: %v", err)
	}
	test.Cleanup(RestoreTerminalSettings)
	stopEventGoroutines()
	display.ClearEvents()
	annotationScreen := newRecordingScreen()
	session := &traceSessionType{
		test:           test,
		screen:         annotationScreen,
		memoryDisplay:  display,
		aliasNames:     map[string]string{},
		terminalWidth:  terminalWidth,
		terminalHeight: terminalHeight,
	}
	scenario(session)
	expectedLines := getAnnotationLines(string(goldenBytes))
	obtainedLines := getAnnotationLines(annotationScreen.getTrace())
	for lineIndex := 0; lineIndex < len(expectedLines) || lineIndex < len(obtainedLines); lineIndex++ {
		expectedLine, obtainedLine := "<end of annotations>", "<end of annotations>"
		if lineIndex < len(expectedLines) {
			expectedLine = expectedLines[lineIndex]
		}
		if lineIndex < len(obtainedLines) {
			obtainedLine = obtainedLines[lineIndex]
		}
		if expectedLine != obtainedLine {
			test.Fatalf("on the memory backend, annotation %d of %s differs from the golden trace:\n  expected: %s\n"+
				"  obtained: %s", lineIndex+1, scenarioName, expectedLine, obtainedLine)
		}
	}
}

/*
getAnnotationLines is a method which allows you to obtain the annotation lines of a trace, the lines starting with
"# ", in order.

Example:

	annotations := getAnnotationLines(trace)
*/
func getAnnotationLines(trace string) []string {
	var annotations []string
	for _, line := range strings.Split(trace, "\n") {
		if strings.HasPrefix(line, "# ") {
			annotations = append(annotations, line)
		}
	}
	return annotations
}

/*
injectTraceEvent is a method which allows you to deliver a tcell event to the session's display: on the recording
screen it is posted as tcell input, and on a memory backend the event the tcell backend would deliver for it is
injected.

Example:

	session.injectTraceEvent(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
*/
func (shared *traceSessionType) injectTraceEvent(event tcell.Event) {
	shared.test.Helper()
	if shared.memoryDisplay == nil {
		if err := shared.screen.PostEvent(event); err != nil {
			shared.test.Fatalf("could not post %T to the recording screen: %v", event, err)
		}
		return
	}
	translatedEvent, isTranslated := tcellbackend.TranslateEvent(event)
	if !isTranslated {
		shared.test.Fatalf("the tcell backend does not deliver %T", event)
	}
	shared.memoryDisplay.InjectEvent(translatedEvent)
}

/*
compareWithFrameTraceGolden is a method which allows you to compare an obtained trace with its golden file, or to
write the golden file when UPDATE_FRAME_TRACES is "true".

Example:

	compareWithFrameTraceGolden(test, "button_states", trace)
*/
func compareWithFrameTraceGolden(test *testing.T, scenarioName string, obtainedTrace string) {
	test.Helper()
	goldenPath := filepath.Join(frameTraceDirectory, scenarioName+".trace")
	obtainedPath := goldenPath + ".obtained"
	if os.Getenv(frameTraceUpdateVariable) == "true" {
		if err := os.MkdirAll(frameTraceDirectory, 0o755); err != nil {
			test.Fatalf("could not create %s: %v", frameTraceDirectory, err)
		}
		if err := os.WriteFile(goldenPath, []byte(obtainedTrace), 0o644); err != nil {
			test.Fatalf("could not write %s: %v", goldenPath, err)
		}
		_ = os.Remove(obtainedPath)
		return
	}
	expectedBytes, err := os.ReadFile(goldenPath)
	if err != nil {
		test.Fatalf("could not read the golden trace %s (record it with %s=true): %v", goldenPath,
			frameTraceUpdateVariable, err)
	}
	expectedTrace := string(expectedBytes)
	if expectedTrace == obtainedTrace {
		_ = os.Remove(obtainedPath)
		return
	}
	_ = os.WriteFile(obtainedPath, []byte(obtainedTrace), 0o644)
	expectedLines := strings.Split(expectedTrace, "\n")
	obtainedLines := strings.Split(obtainedTrace, "\n")
	lineCount := len(expectedLines)
	if len(obtainedLines) > lineCount {
		lineCount = len(obtainedLines)
	}
	for lineIndex := 0; lineIndex < lineCount; lineIndex++ {
		expectedLine, obtainedLine := "<end of trace>", "<end of trace>"
		if lineIndex < len(expectedLines) {
			expectedLine = expectedLines[lineIndex]
		}
		if lineIndex < len(obtainedLines) {
			obtainedLine = obtainedLines[lineIndex]
		}
		if expectedLine != obtainedLine {
			test.Fatalf("frame trace %s differs at line %d:\n  expected: %s\n  obtained: %s\nThe full obtained trace "+
				"was written to %s.", scenarioName, lineIndex+1, expectedLine, obtainedLine, obtainedPath)
		}
	}
}

/*
name is a method which allows you to give a layer or control alias a stable, scenario-local name, so that traces show
"button1" instead of a random identifier.

Example:

	session.name(button.GetAlias(), "button1")
*/
func (shared *traceSessionType) name(alias string, scenarioName string) {
	shared.aliasNames[alias] = scenarioName
}

/*
getName is a method which allows you to obtain the scenario-local name of an alias, "none" for an empty alias, or
"unnamed" for an alias the scenario did not name.

Example:

	controlName := session.getName(controlAlias)
*/
func (shared *traceSessionType) getName(alias string) string {
	if alias == "" {
		return "none"
	}
	if scenarioName, isFound := shared.aliasNames[alias]; isFound {
		return scenarioName
	}
	return "unnamed"
}

/*
note is a method which allows you to add a formatted annotation to the trace.

Example:

	session.note("VALUE field=%q", field.GetValue())
*/
func (shared *traceSessionType) note(format string, arguments ...any) {
	shared.screen.annotate(fmt.Sprintf(format, arguments...))
}

/*
render is a method which allows you to mark the start of a scenario step in the trace and redraw the display, as an
application calls UpdateDisplay after changing its layers.

Example:

	session.render("after adding the button")
*/
func (shared *traceSessionType) render(stepName string) {
	shared.note("STEP %s", stepName)
	UpdateDisplay(false)
}

/*
key is a method which allows you to inject one key event, process it exactly as the event goroutine would, and then
record the keyboard buffer and focus.

Example:

	session.key(tcell.KeyTab, 0, tcell.ModNone)
*/
func (shared *traceSessionType) key(key tcell.Key, character rune, modifiers tcell.ModMask) {
	shared.note("KEY %s", tcell.NewEventKey(key, character, modifiers).Name())
	shared.injectTraceEvent(tcell.NewEventKey(key, character, modifiers))
	UpdateEventQueues()
	shared.recordInputState()
}

/*
typeText is a method which allows you to inject every rune of a string as a separate key event.

Example:

	session.typeText("hello")
*/
func (shared *traceSessionType) typeText(text string) {
	for _, character := range text {
		shared.key(tcell.KeyRune, character, tcell.ModNone)
	}
}

/*
mouse is a method which allows you to inject one mouse event, process it, and record the keyboard buffer and focus.
The movement throttle is reset first, so every injected event is processed regardless of how quickly the scenario
runs, which keeps traces independent of timing.

Example:

	session.mouse(4, 3, tcell.Button1)
*/
func (shared *traceSessionType) mouse(xLocation int, yLocation int, buttons tcell.ButtonMask) {
	shared.note("MOUSE %d %d %d", xLocation, yLocation, buttons)
	lastMouseMoveTime = time.Time{}
	shared.injectTraceEvent(tcell.NewEventMouse(xLocation, yLocation, buttons, tcell.ModNone))
	UpdateEventQueues()
	shared.recordInputState()
}

/*
periodic is a method which allows you to run the periodic update, which shows tooltips and releases held key events,
exactly once and immediately. Its 500 millisecond rate limit is reset first, so the trace does not depend on how long
the scenario took to reach this step.

Example:

	session.periodic()
*/
func (shared *traceSessionType) periodic() {
	shared.note("PERIODIC")
	eventIntervalTime = time.Time{}
	UpdatePeriodicEvents()
}

/*
inkey is a method which allows you to call Inkey the given number of times, as an application's input loop does, and
record each keystroke it returns, or nil. Afterwards the time of the last Inkey call is moved an hour ahead, so ordered
keyboard mode keeps holding key events however long the scenario takes to reach its next step.

Example:

	session.inkey(3)
*/
func (shared *traceSessionType) inkey(callCount int) {
	for callIndex := 0; callIndex < callCount; callIndex++ {
		if keystroke := Inkey(); keystroke != nil {
			shared.note("INKEY %q", string(keystroke))
		} else {
			shared.note("INKEY nil")
		}
	}
	setLastInkeyTimeForTrace(time.Now().Add(time.Hour))
}

/*
expireInkey is a method which allows you to make ordered keyboard mode behave as if the application had stopped
calling Inkey 250 milliseconds ago or more, and then run the periodic update that hands the held key events to the
controls. The last Inkey time is moved an hour back instead of waiting, so the trace does not depend on timing.

Example:

	session.expireInkey()
*/
func (shared *traceSessionType) expireInkey() {
	shared.note("INKEY EXPIRED")
	setLastInkeyTimeForTrace(time.Now().Add(-time.Hour))
	shared.periodic()
	shared.recordInputState()
}

/*
setLastInkeyTimeForTrace is a method which allows you to set the time ordered keyboard mode treats as the application's
last Inkey call.

Example:

	setLastInkeyTimeForTrace(time.Now().Add(time.Hour))
*/
func setLastInkeyTimeForTrace(lastInkeyTime time.Time) {
	orderedKeyboard.mutex.Lock()
	defer orderedKeyboard.mutex.Unlock()
	orderedKeyboard.lastInkeyTime = lastInkeyTime
}

/*
tabStopType is a class which allows you to accept any control that can be added to its layer's tab order.
*/
type tabStopType interface {
	AddToTabIndex() error
}

/*
addTabStops is a method which allows you to add controls to their layer's tab order in the order given, failing the
test if any of them cannot take part in it. Tab and Shift+Tab only move between controls added this way.

Example:

	session.addTabStops(okButton, cancelButton)
*/
func (shared *traceSessionType) addTabStops(controls ...tabStopType) {
	shared.test.Helper()
	for controlIndex, control := range controls {
		if err := control.AddToTabIndex(); err != nil {
			shared.test.Fatalf("could not add control %d to the tab order: %v", controlIndex, err)
		}
	}
}

/*
click is a method which allows you to inject a left button press and release at the same location.

Example:

	session.click(4, 3)
*/
func (shared *traceSessionType) click(xLocation int, yLocation int) {
	shared.mouse(xLocation, yLocation, tcell.Button1)
	shared.mouse(xLocation, yLocation, tcell.ButtonNone)
}

/*
drag is a method which allows you to press the left button at one location, move to another one column or row at a
time, and release there.

Example:

	session.drag(1, 0, 6, 3)
*/
func (shared *traceSessionType) drag(startX int, startY int, endX int, endY int) {
	shared.mouse(startX, startY, tcell.Button1)
	currentX, currentY := startX, startY
	for currentX != endX || currentY != endY {
		currentX += getStepToward(currentX, endX)
		currentY += getStepToward(currentY, endY)
		shared.mouse(currentX, currentY, tcell.Button1)
	}
	shared.mouse(endX, endY, tcell.ButtonNone)
}

/*
getStepToward is a method which allows you to obtain the single step, -1, 0, or 1, that moves a value toward a target.

Example:

	step := getStepToward(3, 7)
	// step is 1.
*/
func getStepToward(value int, target int) int {
	switch {
	case value < target:
		return 1
	case value > target:
		return -1
	default:
		return 0
	}
}

/*
recordInputState is a method which allows you to record the keyboard buffer, drained in order, and the focused
control after an input step.

Example:

	session.recordInputState()
*/
func (shared *traceSessionType) recordInputState() {
	keystrokes := readKeyboardBuffer()
	quotedKeystrokes := make([]string, len(keystrokes))
	for index, keystroke := range keystrokes {
		quotedKeystrokes[index] = strconv.Quote(keystroke)
	}
	layerAlias, controlAlias, controlType := GetFocusedControl()
	shared.note("KEYS [%s] FOCUS %s/%s/%d", strings.Join(quotedKeystrokes, " "), shared.getName(layerAlias),
		shared.getName(controlAlias), controlType)
}

/*
getSortedTraceNames is a method which allows you to list the golden trace files present on disk, without their
extension, in sorted order. It is used to make sure every golden file belongs to a scenario that still exists.

Example:

	names := getSortedTraceNames(test)
*/
func getSortedTraceNames(test *testing.T) []string {
	test.Helper()
	entries, err := os.ReadDir(frameTraceDirectory)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		test.Fatalf("could not list %s: %v", frameTraceDirectory, err)
	}
	var names []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".trace") {
			names = append(names, strings.TrimSuffix(entry.Name(), ".trace"))
		}
	}
	sort.Strings(names)
	return names
}
