package tcellbackend

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/gdamore/tcell/v2/terminfo"
	_ "github.com/gdamore/tcell/v2/terminfo/x/xterm"
)

/*
keyContractPath is the golden file holding the key-name contract recorded from tcell in Phase 0 of the graphics backend
plan. Every backend must produce the keystroke strings it lists.
*/
const keyContractPath = "test_data/key_contract/tcell_v2.13.10.txt"

/*
keyContractUpdateVariable is the environment variable that, when set to "true", makes the key contract test rewrite
the golden file instead of comparing against it.
*/
const keyContractUpdateVariable = "UPDATE_KEY_CONTRACT"

/*
keyContractSentinel is the byte sequence written after each input sequence. tcell reports it as Ctrl+Alt+Shift+F11,
which no input sequence in the contract produces, so seeing it means every event from the sequence before it has
arrived.
*/
const keyContractSentinel = "\x1b[23;8~"

/*
fakeTtyType is a class which allows you to give tcell's real terminal screen a terminal device made of a pipe, so a
test can write the exact bytes a terminal emulator sends and have tcell's own input parser turn them into events.
*/
type fakeTtyType struct {
	reader    *io.PipeReader
	writer    *io.PipeWriter
	closeOnce sync.Once
}

/*
newFakeTty is a constructor which allows you to create a fake terminal device whose input is fed through its writer.

Example:

	fakeTty := newFakeTty()
*/
func newFakeTty() *fakeTtyType {
	reader, writer := io.Pipe()
	return &fakeTtyType{reader: reader, writer: writer}
}

/*
Start is a method which allows you to start the fake terminal. It does nothing, because a pipe needs no set-up.

Example:

	err := fakeTty.Start()
*/
func (shared *fakeTtyType) Start() error { return nil }

/*
Stop is a method which allows you to stop the fake terminal. It does nothing, because a pipe needs no tear-down until
Close.

Example:

	err := fakeTty.Stop()
*/
func (shared *fakeTtyType) Stop() error { return nil }

/*
Drain is a method which allows you to discard pending input. It does nothing, because the test only writes input when
it is ready to read the resulting events.

Example:

	err := fakeTty.Drain()
*/
func (shared *fakeTtyType) Drain() error { return nil }

/*
NotifyResize is a method which allows you to register for size changes. The fake terminal never changes size, so the
callback is never called.

Example:

	fakeTty.NotifyResize(func() {})
*/
func (shared *fakeTtyType) NotifyResize(callback func()) {}

/*
WindowSize is a method which allows you to obtain the fake terminal's size, which is always 80 by 25 cells.

Example:

	windowSize, err := fakeTty.WindowSize()
*/
func (shared *fakeTtyType) WindowSize() (tcell.WindowSize, error) {
	return tcell.WindowSize{Width: 80, Height: 25}, nil
}

/*
Read is a method which allows you to read the bytes the test has written as terminal input. tcell calls it as its
terminal's input.

Example:

	count, err := fakeTty.Read(buffer)
*/
func (shared *fakeTtyType) Read(buffer []byte) (int, error) { return shared.reader.Read(buffer) }

/*
Write is a method which allows you to send output to the terminal. tcell calls it with its terminal output, which is
discarded.

Example:

	count, err := fakeTty.Write([]byte("\x1b[H"))
*/
func (shared *fakeTtyType) Write(buffer []byte) (int, error) { return len(buffer), nil }

/*
Close is a method which allows you to close the fake terminal, which ends tcell's reads with io.EOF. It is safe to call
more than once.

Example:

	err := fakeTty.Close()
*/
func (shared *fakeTtyType) Close() error {
	shared.closeOnce.Do(func() {
		_ = shared.writer.Close()
		_ = shared.reader.Close()
	})
	return nil
}

/*
keyContractInputType is a class which allows you to describe one input sequence of the contract: the bytes an xterm
compatible terminal sends and a description of the key or mouse action that produces them.
*/
type keyContractInputType struct {
	bytes       string
	description string
}

/*
TestKeyNameContract is a test which allows you to verify that the keystroke strings the tcell backend produces from
tcell input match the contract recorded in Phase 0. The contract has two parts. The first feeds real xterm byte
sequences through tcell's own terminal input parser, using a fake terminal device, and records every resulting event and
the keystroke and modifiers the backend derives from it. The second records the keystroke the backend derives from every
named tcell key with every combination of Shift, Ctrl, Alt, and Meta. Run with UPDATE_KEY_CONTRACT=true to record the
contract again.

Example:

	Expected inputs and outputs:
	    IN 01 "Ctrl+A" -> EVENT Ctrl+A ... | KEYSTROKE "ctrl+a" MODIFIERS 2
	    IN 1b5b313b3541 "Ctrl+Up" -> EVENT Ctrl+Up ... | KEYSTROKE "ctrl+up" MODIFIERS 2
	    IN 1b5b3c303b31303b354d "SGR left press" -> MOUSE 9,4 BUTTONS 0x1 MODIFIERS 0
	    NAMED Up MODIFIERS 3 -> KEYSTROKE "shift+ctrl+up"
	All lines must equal test_data/key_contract/tcell_v2.13.10.txt.
*/
func TestKeyNameContract(test *testing.T) {
	var contractLines []string
	contractLines = append(contractLines, "# Key-name contract recorded from tcell v2.13.10 (plan Section 4.3, D14).")
	contractLines = append(contractLines, "# Part 1: xterm input bytes through tcell's terminal parser.")
	contractLines = append(contractLines, recordTerminalInputContract(test)...)
	contractLines = append(contractLines, "# Part 2: every named tcell key with every modifier combination.")
	contractLines = append(contractLines, recordNamedKeyContract()...)
	obtainedContract := strings.Join(contractLines, "\n") + "\n"
	if os.Getenv(keyContractUpdateVariable) == "true" {
		if err := os.MkdirAll(filepath.Dir(keyContractPath), 0o755); err != nil {
			test.Fatalf("could not create the key contract directory: %v", err)
		}
		if err := os.WriteFile(keyContractPath, []byte(obtainedContract), 0o644); err != nil {
			test.Fatalf("could not write %s: %v", keyContractPath, err)
		}
		return
	}
	expectedBytes, err := os.ReadFile(keyContractPath)
	if err != nil {
		test.Fatalf("could not read %s (record it with %s=true): %v", keyContractPath, keyContractUpdateVariable, err)
	}
	expectedLines := strings.Split(strings.TrimSuffix(string(expectedBytes), "\n"), "\n")
	if len(expectedLines) != len(contractLines) {
		test.Errorf("the key contract has %d lines, but %d were recorded", len(expectedLines), len(contractLines))
	}
	for lineIndex := 0; lineIndex < len(expectedLines) && lineIndex < len(contractLines); lineIndex++ {
		if expectedLines[lineIndex] != contractLines[lineIndex] {
			test.Fatalf("the key contract differs at line %d:\n  expected: %s\n  obtained: %s", lineIndex+1,
				expectedLines[lineIndex], contractLines[lineIndex])
		}
	}
}

/*
recordTerminalInputContract is a method which allows you to feed every contract input sequence through tcell's real
terminal screen and record the events each one produces, as lines of the contract.

Example:

	lines := recordTerminalInputContract(test)
*/
func recordTerminalInputContract(test *testing.T) []string {
	test.Helper()
	fakeTty := newFakeTty()
	screen, err := tcell.NewTerminfoScreenFromTtyTerminfo(fakeTty, mustLookupXtermTerminfo(test))
	if err != nil {
		test.Fatalf("could not create the terminal screen: %v", err)
	}
	if err := screen.Init(); err != nil {
		test.Fatalf("could not initialize the terminal screen: %v", err)
	}
	screen.EnableMouse()
	events := make(chan tcell.Event, 256)
	go func() {
		for {
			event := screen.PollEvent()
			if event == nil {
				close(events)
				return
			}
			events <- event
		}
	}()
	defer func() {
		_ = fakeTty.Close()
		finished := make(chan struct{})
		go func() {
			screen.Fini()
			close(finished)
		}()
		select {
		case <-finished:
		case <-time.After(5 * time.Second):
			test.Errorf("the terminal screen did not shut down within 5 seconds")
		}
	}()
	var lines []string
	for _, input := range getKeyContractInputs() {
		eventLines := feedKeyContractInput(test, fakeTty, events, input)
		lines = append(lines, fmt.Sprintf("IN %x %q -> %s", input.bytes, input.description,
			strings.Join(eventLines, " ; ")))
	}
	return lines
}

/*
mustLookupXtermTerminfo is a method which allows you to obtain tcell's built-in terminfo entry for xterm-256color, the
reference terminal of the contract, failing the test if it is not available. Only tcell's compiled-in entries are
searched, never the machine's terminfo database, so the contract does not depend on the machine it is recorded on.

Example:

	terminfoEntry := mustLookupXtermTerminfo(test)
*/
func mustLookupXtermTerminfo(test *testing.T) *terminfo.Terminfo {
	test.Helper()
	terminfoEntry, err := terminfo.LookupTerminfo("xterm-256color")
	if err != nil {
		test.Fatalf("tcell has no terminfo entry for xterm-256color: %v", err)
	}
	return terminfoEntry
}

/*
feedKeyContractInput is a method which allows you to write one input sequence to the fake terminal and collect the
events tcell produces for it, described as contract text. A sequence that leaves tcell waiting for more bytes, which is
only a lone Esc, is collected by waiting for tcell's escape timeout instead of by the sentinel.

Example:

	eventLines := feedKeyContractInput(test, fakeTty, events, input)
*/
func feedKeyContractInput(test *testing.T, fakeTty *fakeTtyType, events <-chan tcell.Event,
	input keyContractInputType) []string {
	test.Helper()
	isLoneEscape := input.bytes == "\x1b"
	payload := input.bytes
	if !isLoneEscape {
		payload += keyContractSentinel
	}
	if _, err := fakeTty.writer.Write([]byte(payload)); err != nil {
		test.Fatalf("could not write %q to the fake terminal: %v", input.bytes, err)
	}
	var eventLines []string
	deadline := time.After(2 * time.Second)
	for {
		var event tcell.Event
		select {
		case event = <-events:
		case <-time.After(300 * time.Millisecond):
			if isLoneEscape {
				return eventLines
			}
			continue
		case <-deadline:
			test.Fatalf("timed out waiting for the events of %q (%s)", input.bytes, input.description)
		}
		if keyEvent, isKey := event.(*tcell.EventKey); isKey && isKeyContractSentinel(keyEvent) {
			return eventLines
		}
		if eventLine, isRelevant := describeContractEvent(event); isRelevant {
			eventLines = append(eventLines, eventLine)
		}
	}
}

/*
isKeyContractSentinel is a method which allows you to find out whether a key event is the sentinel written after each
input sequence.

Example:

	if isKeyContractSentinel(keyEvent) {
		return
	}
*/
func isKeyContractSentinel(keyEvent *tcell.EventKey) bool {
	return keyEvent.Key() == tcell.KeyF11 && keyEvent.Modifiers() == tcell.ModShift|tcell.ModAlt|tcell.ModCtrl
}

/*
describeContractEvent is a method which allows you to describe a key or mouse event as contract text. Key events record
tcell's key, rune, modifiers, and name, and then the keystroke and modifiers the backend derives from them. Mouse events
record the position, buttons, and modifiers. Other events, such as the initial resize, are not part of the contract.

Example:

	eventLine, isRelevant := describeContractEvent(event)
*/
func describeContractEvent(event tcell.Event) (string, bool) {
	switch typedEvent := event.(type) {
	case *tcell.EventKey:
		keyEvent := translateKeyEvent(typedEvent)
		return fmt.Sprintf("EVENT %s KEY %d RUNE %q MODIFIERS %d | KEYSTROKE %q MODIFIERS %d", typedEvent.Name(),
			typedEvent.Key(), typedEvent.Rune(), typedEvent.Modifiers(), string(keyEvent.Keystroke),
			keyEvent.Modifiers), true
	case *tcell.EventMouse:
		xLocation, yLocation := typedEvent.Position()
		return fmt.Sprintf("MOUSE %d,%d BUTTONS 0x%x MODIFIERS %d", xLocation, yLocation, typedEvent.Buttons(),
			typedEvent.Modifiers()), true
	default:
		return "", false
	}
}

/*
recordNamedKeyContract is a method which allows you to record the keystroke and modifiers the backend derives from every
named tcell key, and from a few rune keys, with every combination of Shift, Ctrl, Alt, and Meta. Keys are listed in
order of their tcell key value so the contract is stable.

Example:

	lines := recordNamedKeyContract()
*/
func recordNamedKeyContract() []string {
	keys := make([]tcell.Key, 0, len(tcell.KeyNames))
	for key := range tcell.KeyNames {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(first int, second int) bool { return keys[first] < keys[second] })
	var lines []string
	allModifiers := tcell.ModShift | tcell.ModCtrl | tcell.ModAlt | tcell.ModMeta
	for modifiers := tcell.ModMask(0); modifiers <= allModifiers; modifiers++ {
		for _, key := range keys {
			keyEvent := translateKeyEvent(tcell.NewEventKey(key, 0, modifiers))
			lines = append(lines, fmt.Sprintf("NAMED %s MODIFIERS %d -> KEYSTROKE %q MODIFIERS %d", tcell.KeyNames[key],
				modifiers, string(keyEvent.Keystroke), keyEvent.Modifiers))
		}
		for _, character := range []rune{'a', 'A', ' ', '中'} {
			keyEvent := translateKeyEvent(tcell.NewEventKey(tcell.KeyRune, character, modifiers))
			lines = append(lines, fmt.Sprintf("RUNE %q MODIFIERS %d -> KEYSTROKE %q MODIFIERS %d", character, modifiers,
				string(keyEvent.Keystroke), keyEvent.Modifiers))
		}
	}
	return lines
}

/*
getKeyContractInputs is a method which allows you to obtain every input sequence of the contract: printable and
multibyte runes, every C0 control byte and Delete, Esc alone and as an Alt prefix, cursor and editing keys in their
CSI and SS3 forms with every xterm modifier parameter, function keys F1 to F12 with every modifier, Shift+Tab, and SGR
mouse reports for each button, the wheel, motion, dragging, and modifiers.

Example:

	inputs := getKeyContractInputs()
*/
func getKeyContractInputs() []keyContractInputType {
	modifierNames := map[int]string{2: "Shift", 3: "Alt", 4: "Shift+Alt", 5: "Ctrl", 6: "Shift+Ctrl", 7: "Alt+Ctrl",
		8: "Shift+Alt+Ctrl"}
	var inputs []keyContractInputType
	for _, text := range []string{"a", "A", "z", "0", " ", "~", "é", "中", "한"} {
		inputs = append(inputs, keyContractInputType{text, "typed " + text})
	}
	for controlByte := 0; controlByte < 0x20; controlByte++ {
		inputs = append(inputs, keyContractInputType{string(rune(controlByte)), fmt.Sprintf("control byte 0x%02x",
			controlByte)})
	}
	inputs = append(inputs,
		keyContractInputType{"\x7f", "Delete byte (Backspace on most terminals)"},
		keyContractInputType{"\x1b", "Esc alone"},
		keyContractInputType{"\x1ba", "Alt+a"},
		keyContractInputType{"\x1bA", "Alt+Shift+a"},
		keyContractInputType{"\x1b\x01", "Alt+Ctrl+a"},
		keyContractInputType{"\x1b\x7f", "Alt+Backspace"},
		keyContractInputType{"\x1b[Z", "Shift+Tab"},
	)
	cursorKeys := []struct {
		final string
		name  string
	}{{"A", "Up"}, {"B", "Down"}, {"C", "Right"}, {"D", "Left"}, {"H", "Home"}, {"F", "End"}}
	for _, cursorKey := range cursorKeys {
		inputs = append(inputs,
			keyContractInputType{"\x1b[" + cursorKey.final, cursorKey.name + " (CSI)"},
			keyContractInputType{"\x1bO" + cursorKey.final, cursorKey.name + " (SS3)"})
		for modifier := 2; modifier <= 8; modifier++ {
			inputs = append(inputs, keyContractInputType{fmt.Sprintf("\x1b[1;%d%s", modifier, cursorKey.final),
				modifierNames[modifier] + "+" + cursorKey.name})
		}
	}
	functionKeys := []struct {
		ss3Final string
		name     string
	}{{"P", "F1"}, {"Q", "F2"}, {"R", "F3"}, {"S", "F4"}}
	for _, functionKey := range functionKeys {
		inputs = append(inputs, keyContractInputType{"\x1bO" + functionKey.ss3Final, functionKey.name})
		for modifier := 2; modifier <= 8; modifier++ {
			inputs = append(inputs, keyContractInputType{fmt.Sprintf("\x1b[1;%d%s", modifier, functionKey.ss3Final),
				modifierNames[modifier] + "+" + functionKey.name})
		}
	}
	tildeKeys := []struct {
		code int
		name string
	}{{1, "Home (tilde)"}, {2, "Insert"}, {3, "Delete"}, {4, "End (tilde)"}, {5, "PageUp"}, {6, "PageDown"},
		{15, "F5"}, {17, "F6"}, {18, "F7"}, {19, "F8"}, {20, "F9"}, {21, "F10"}, {23, "F11"}, {24, "F12"}}
	for _, tildeKey := range tildeKeys {
		inputs = append(inputs, keyContractInputType{fmt.Sprintf("\x1b[%d~", tildeKey.code), tildeKey.name})
		for modifier := 2; modifier <= 8; modifier++ {
			if tildeKey.code == 23 && modifier == 8 {
				continue
			}
			inputs = append(inputs, keyContractInputType{fmt.Sprintf("\x1b[%d;%d~", tildeKey.code, modifier),
				modifierNames[modifier] + "+" + tildeKey.name})
		}
	}
	mouseReports := []struct {
		report string
		name   string
	}{
		{"\x1b[<0;10;5M", "SGR left press"}, {"\x1b[<0;10;5m", "SGR left release"},
		{"\x1b[<1;10;5M", "SGR middle press"}, {"\x1b[<1;10;5m", "SGR middle release"},
		{"\x1b[<2;10;5M", "SGR right press"}, {"\x1b[<2;10;5m", "SGR right release"},
		{"\x1b[<64;10;5M", "SGR wheel up"}, {"\x1b[<65;10;5M", "SGR wheel down"},
		{"\x1b[<66;10;5M", "SGR wheel left"}, {"\x1b[<67;10;5M", "SGR wheel right"},
		{"\x1b[<32;11;5M", "SGR drag with left button"}, {"\x1b[<35;12;6M", "SGR motion with no button"},
		{"\x1b[<4;10;5M", "SGR Shift+left press"}, {"\x1b[<8;10;5M", "SGR Alt+left press"},
		{"\x1b[<16;10;5M", "SGR Ctrl+left press"}, {"\x1b[<0;10;5m", "SGR release after modifiers"},
		{"\x1b[<0;1;1M", "SGR left press at the origin"}, {"\x1b[<0;1;1m", "SGR left release at the origin"},
	}
	for _, mouseReport := range mouseReports {
		inputs = append(inputs, keyContractInputType{mouseReport.report, mouseReport.name})
	}
	return inputs
}
