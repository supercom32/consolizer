package consolizer

import (
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/types"
)

/*
frameTraceScenarioType is a class which allows you to describe one frame trace scenario: its name, which is also the
name of its golden file, the logical terminal size, the size of the screen it is drawn on, and the steps it runs.
*/
type frameTraceScenarioType struct {
	name           string
	terminalWidth  int
	terminalHeight int
	screenWidth    int
	screenHeight   int
	run            func(session *traceSessionType)
}

/*
getFrameTraceScenarios is a method which allows you to obtain every Phase 0 frame trace scenario. Together they draw
every widget type in its visual states, overlapping and moving layers, alpha and z-order changes, CJK text including
wide runes at clipped edges, dead-zone blanking, and images in every image style, and they drive keyboard and mouse
input through the same event path a real terminal uses.

Example:

	for _, scenario := range getFrameTraceScenarios() {
		runFrameTraceScenario(test, scenario.name, ...)
	}
*/
func getFrameTraceScenarios() []frameTraceScenarioType {
	return []frameTraceScenarioType{
		{"layers_overlap_alpha_zorder", 40, 20, 40, 20, runLayersScenario},
		{"drawing_primitives", 40, 20, 40, 20, runDrawingPrimitivesScenario},
		{"dead_zone_blanking", 30, 10, 40, 14, runDeadZoneScenario},
		{"cjk_text_and_clipping", 30, 10, 30, 10, runCjkScenario},
		{"button_states", 40, 12, 40, 12, runButtonScenario},
		{"checkbox_and_radio", 40, 12, 40, 12, runCheckboxRadioScenario},
		{"text_field_editing", 40, 10, 40, 10, runTextFieldScenario},
		{"textbox_editing", 40, 14, 40, 14, runTextboxScenario},
		{"selector_navigation", 40, 14, 40, 14, runSelectorScenario},
		{"dropdown_selection", 40, 14, 40, 14, runDropdownScenario},
		{"scrollbar_interaction", 40, 14, 40, 14, runScrollbarScenario},
		{"progress_bars", 40, 14, 40, 14, runProgressBarScenario},
		{"viewport_output", 40, 14, 40, 14, runViewportScenario},
		{"label_and_tooltip", 40, 14, 40, 14, runLabelTooltipScenario},
		{"file_menu", 50, 16, 50, 16, runFileMenuScenario},
		{"window_drag", 40, 20, 40, 20, runWindowDragScenario},
		{"modal_default_buttons", 40, 14, 40, 14, runModalScenario},
		{"dialog_text", 40, 10, 40, 10, runDialogScenario},
		{"images_all_styles", 48, 30, 48, 30, runImageScenario},
		{"input_wheel_scrolling", 40, 14, 40, 14, runWheelScenario},
		{"input_tab_cycling", 40, 14, 40, 14, runTabCyclingScenario},
		{"input_ordered_keyboard", 40, 14, 40, 14, runOrderedKeyboardScenario},
	}
}

/*
TestFrameTraces is a test which allows you to verify that consolizer sends exactly the same sequence of screen calls,
and reaches exactly the same keyboard, focus, and widget states, as when the Phase 0 baseline was recorded. Each
scenario is a subtest compared with test_data/frame_traces/<name>.trace; run with UPDATE_FRAME_TRACES=true to record
the baseline again.

Example:

	Expected inputs and outputs:
	    Each scenario in getFrameTraceScenarios -> a trace identical to its golden file, for example
	    button_states -> "# STEP initial", "P 0 0 ...", "SHOW", "# KEY Tab", "# KEYS [] FOCUS main/ok/2", ...
*/
func TestFrameTraces(test *testing.T) {
	for _, scenario := range getFrameTraceScenarios() {
		test.Run(scenario.name, func(subTest *testing.T) {
			runFrameTraceScenario(subTest, scenario.name, scenario.terminalWidth, scenario.terminalHeight,
				scenario.screenWidth, scenario.screenHeight, scenario.run)
		})
	}
}

/*
TestFrameTraceGoldenFilesHaveScenarios is a test which allows you to verify that every golden trace on disk belongs to
a scenario that still exists, so a renamed or removed scenario cannot leave a stale golden file behind.

Example:

	Expected inputs and outputs:
	    test_data/frame_traces/*.trace names -> each one is the name of a scenario in getFrameTraceScenarios
*/
func TestFrameTraceGoldenFilesHaveScenarios(test *testing.T) {
	scenarioNames := map[string]bool{}
	for _, scenario := range getFrameTraceScenarios() {
		scenarioNames[scenario.name] = true
	}
	for _, goldenName := range getSortedTraceNames(test) {
		if !scenarioNames[goldenName] {
			test.Errorf("the golden trace %s.trace has no scenario; delete it or restore the scenario", goldenName)
		}
	}
}

/*
newTraceStyle is a constructor which allows you to obtain the TUI style every scenario uses, with fixed RGB window
colors so traces do not depend on palette lookups.

Example:

	styleEntry := newTraceStyle()
*/
func newTraceStyle() types.TuiStyleEntryType {
	styleEntry := types.NewTuiStyleEntry()
	styleEntry.Window.LineDrawingTextForegroundColor = GetRGBColor(255, 0, 255)
	styleEntry.Window.LineDrawingTextBackgroundColor = GetRGBColor(0, 0, 255)
	return styleEntry
}

/*
addTraceLayer is a method which allows you to add a layer and give it a scenario-local name.

Example:

	mainLayer := session.addTraceLayer("main", 0, 0, 40, 20, 1, nil)
*/
func (shared *traceSessionType) addTraceLayer(layerName string, xLocation int, yLocation int, width int, height int,
	zOrder int, parentLayer *LayerInstanceType) *LayerInstanceType {
	layer := AddLayer(xLocation, yLocation, width, height, zOrder, parentLayer)
	shared.name(layer.GetAlias(), layerName)
	return layer
}

/*
newTraceSelection is a constructor which allows you to build a selection entry whose aliases and values are the given
strings.

Example:

	selection := newTraceSelection("Apple", "Banana")
*/
func newTraceSelection(values ...string) types.SelectionEntryType {
	selection := NewSelectionEntry()
	for _, value := range values {
		selection.Add(value, value)
	}
	return selection
}

/*
runLayersScenario is a method which allows you to trace overlapping layers with different colors, alpha, z-order
changes, moves, hiding and showing, and a shadow.

Example:

	runLayersScenario(session)
*/
func runLayersScenario(session *traceSessionType) {
	baseLayer := session.addTraceLayer("base", 0, 0, 40, 20, 1, nil)
	middleLayer := session.addTraceLayer("middle", 5, 3, 20, 10, 2, nil)
	topLayer := session.addTraceLayer("top", 15, 8, 20, 10, 3, nil)
	baseLayer.Color(4, 6)
	baseLayer.FillLayer("a1a2a3a4a5")
	middleLayer.Color(11, 9)
	middleLayer.FillLayer("mid")
	topLayer.ColorRGB(255, 255, 0, 0, 0, 128)
	topLayer.FillLayer("#")
	session.render("three overlapping layers")
	topLayer.SetAlpha(0.5)
	session.render("top layer at half alpha")
	middleLayer.SetZOrder(4)
	session.render("middle layer raised above top")
	middleLayer.MoveLayerByAbsoluteValue(18, 9)
	session.render("middle layer moved")
	topLayer.MoveLayerByRelativeValue(-10, -5)
	session.render("top layer moved relatively")
	middleLayer.SetIsVisible(false)
	session.render("middle layer hidden")
	middleLayer.SetIsVisible(true)
	baseLayer.DrawShadow(2, 2, 10, 4, 0.5)
	session.render("middle layer shown and shadow drawn")
}

/*
runDrawingPrimitivesScenario is a method which allows you to trace borders, frames, windows, lines with connectors,
bars, filled areas, colored text, and text style markup.

Example:

	runDrawingPrimitivesScenario(session)
*/
func runDrawingPrimitivesScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 20, 1, nil)
	layer.DrawBorder(styleEntry, 0, 0, 12, 5, false)
	layer.DrawFrame(styleEntry, true, 13, 0, 12, 5, false)
	layer.DrawFrame(styleEntry, false, 26, 0, 12, 5, false)
	layer.DrawFrameLabel(styleEntry, "Label", 27, 0)
	layer.DrawWindow(styleEntry, 0, 6, 20, 6, false)
	layer.DrawHorizontalLine(styleEntry, 0, 8, 20, true)
	layer.DrawVerticalLine(styleEntry, 10, 6, 6, true)
	layer.DrawBar(styleEntry, 22, 6, 15, "=-")
	layer.FillArea("xy", 22, 8, 6, 3)
	layer.Color(14, 1)
	layer.Locate(0, 13)
	layer.Print("Palette colours 14 on 1")
	layer.ColorRGB(10, 200, 30, 40, 0, 60)
	layer.Locate(0, 14)
	layer.Print("RGB colours")
	warningStyle := NewTextStyle()
	warningStyle.ForegroundColor = GetRGBColor(255, 80, 0)
	warningStyle.IsBold = true
	warningStyle.IsUnderlined = true
	AddTextStyle("traceWarning", warningStyle)
	defer DeleteTextStyle("traceWarning")
	layer.Locate(0, 15)
	layer.Print("Plain {{traceWarning}}styled{{/}} plain")
	session.render("all primitives")
}

/*
runDeadZoneScenario is a method which allows you to trace a logical terminal smaller than the physical screen, so the
cells outside the canvas are blanked on every display update.

Example:

	runDeadZoneScenario(session)
*/
func runDeadZoneScenario(session *traceSessionType) {
	layer := session.addTraceLayer("main", 0, 0, 30, 10, 1, nil)
	layer.Color(15, 4)
	layer.FillLayer("dead zone ")
	session.render("canvas smaller than screen")
	session.render("second update")
}

/*
runCjkScenario is a method which allows you to trace CJK text: wide runes mixed with narrow ones, a wide rune in the
last column where it cannot fit, and a wide rune whose placeholder cell is covered by a layer above it.

Example:

	runCjkScenario(session)
*/
func runCjkScenario(session *traceSessionType) {
	baseLayer := session.addTraceLayer("base", 0, 0, 30, 10, 1, nil)
	coverLayer := session.addTraceLayer("cover", 5, 3, 3, 1, 2, nil)
	baseLayer.Color(15, 0)
	baseLayer.Locate(0, 0)
	baseLayer.Print("ASCII 中文字 かな 한글 Ｆｕｌｌ")
	baseLayer.Locate(29, 1)
	baseLayer.Print("中")
	baseLayer.Locate(0, 3)
	baseLayer.Print("abcd中文字")
	coverLayer.Color(0, 14)
	coverLayer.FillLayer("#")
	session.render("CJK text with clipping and covering")
	coverLayer.MoveLayerByAbsoluteValue(4, 3)
	session.render("cover moved onto the wide rune itself")
}

/*
runButtonScenario is a method which allows you to trace buttons in their normal, disabled, focused, and pressed
states, driven by Tab, mouse presses, and Enter. Every button, including the disabled one, is added to the tab order,
so the trace shows Tab skipping the disabled button.

Example:

	runButtonScenario(session)
*/
func runButtonScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 12, 1, nil)
	okButton := layer.AddButton("OK", styleEntry, 1, 1, 10, 3, true)
	cancelButton := layer.AddButton("Cancel", styleEntry, 13, 1, 10, 3, true)
	disabledButton := layer.AddButton("Off", styleEntry, 25, 1, 10, 3, false)
	wideButton := layer.AddButton("確認", styleEntry, 1, 6, 12, 3, true)
	session.name(okButton.GetAlias(), "ok")
	session.name(cancelButton.GetAlias(), "cancel")
	session.name(disabledButton.GetAlias(), "disabled")
	session.name(wideButton.GetAlias(), "wide")
	session.addTabStops(&okButton, &cancelButton, &disabledButton, &wideButton)
	session.render("initial")
	session.key(tcell.KeyTab, 0, tcell.ModNone)
	session.key(tcell.KeyTab, 0, tcell.ModNone)
	session.key(tcell.KeyBacktab, 0, tcell.ModShift)
	session.render("after tab navigation")
	session.mouse(4, 2, tcell.Button1)
	session.render("ok held down")
	session.mouse(4, 2, tcell.ButtonNone)
	session.note("PRESSED ok=%t cancel=%t", okButton.IsPressed(), cancelButton.IsPressed())
	session.mouse(15, 2, tcell.Button1)
	session.mouse(30, 10, tcell.Button1)
	session.mouse(30, 10, tcell.ButtonNone)
	session.note("PRESSED cancel after release elsewhere=%t", cancelButton.IsPressed())
	session.click(28, 2)
	session.note("PRESSED disabled=%t", disabledButton.IsPressed())
	session.key(tcell.KeyEnter, 0, tcell.ModNone)
	session.render("after enter")
}

/*
runCheckboxRadioScenario is a method which allows you to trace checkboxes and a radio button group changed by mouse
clicks and the keyboard.

Example:

	runCheckboxRadioScenario(session)
*/
func runCheckboxRadioScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 12, 1, nil)
	firstCheckbox := layer.AddCheckbox("First", styleEntry, 1, 1, false, true)
	secondCheckbox := layer.AddCheckbox("Second", styleEntry, 1, 2, true, true)
	disabledCheckbox := layer.AddCheckbox("Disabled", styleEntry, 1, 3, false, false)
	firstRadio := layer.AddRadioButton("Red", styleEntry, 20, 1, 1, true)
	secondRadio := layer.AddRadioButton("Green", styleEntry, 20, 2, 1, false)
	thirdRadio := layer.AddRadioButton("Blue", styleEntry, 20, 3, 1, false)
	session.name(firstCheckbox.GetAlias(), "first")
	session.name(secondCheckbox.GetAlias(), "second")
	session.name(disabledCheckbox.GetAlias(), "disabledCheckbox")
	session.name(firstRadio.GetAlias(), "red")
	session.name(secondRadio.GetAlias(), "green")
	session.name(thirdRadio.GetAlias(), "blue")
	session.addTabStops(&firstCheckbox, &secondCheckbox, &disabledCheckbox, &firstRadio, &secondRadio, &thirdRadio)
	session.render("initial")
	session.click(1, 1)
	session.click(1, 2)
	session.click(1, 3)
	session.click(2, 1)
	session.render("after checkbox clicks, the last one on the unlabelled gap cell")
	session.note("VALUE first=%t second=%t disabled=%t", firstCheckbox.IsSelected(), secondCheckbox.IsSelected(),
		disabledCheckbox.IsSelected())
	session.click(21, 2)
	session.render("green chosen by mouse")
	session.key(tcell.KeyTab, 0, tcell.ModNone)
	session.key(tcell.KeyRune, ' ', tcell.ModNone)
	session.render("after keyboard toggle")
	session.note("VALUE first=%t red=%t green=%t blue=%t", firstCheckbox.IsSelected(), firstRadio.IsSelected(),
		secondRadio.IsSelected(), thirdRadio.IsSelected())
}

/*
runTextFieldScenario is a method which allows you to trace text field editing: typing ASCII and CJK text, cursor
movement, deletion, selection with Shift, a password field, and a field scrolled past its width.

Example:

	runTextFieldScenario(session)
*/
func runTextFieldScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 10, 1, nil)
	nameField := layer.AddTextField(styleEntry, 1, 1, 15, 40, false, "", true)
	passwordField := layer.AddTextField(styleEntry, 1, 3, 15, 20, true, "", true)
	presetField := layer.AddTextField(styleEntry, 1, 5, 10, 30, false, "preset value", true)
	session.name(nameField.GetAlias(), "name")
	session.name(passwordField.GetAlias(), "password")
	session.name(presetField.GetAlias(), "preset")
	session.addTabStops(&nameField, &passwordField, &presetField)
	session.render("initial")
	session.click(2, 1)
	session.typeText("Hello 世界 and more text")
	session.render("typed past the field width")
	session.key(tcell.KeyHome, 0, tcell.ModNone)
	session.key(tcell.KeyRight, 0, tcell.ModNone)
	session.key(tcell.KeyRight, 0, tcell.ModShift)
	session.key(tcell.KeyRight, 0, tcell.ModShift)
	session.render("two characters selected")
	session.key(tcell.KeyBackspace2, 0, tcell.ModNone)
	session.key(tcell.KeyEnd, 0, tcell.ModNone)
	session.key(tcell.KeyBackspace2, 0, tcell.ModNone)
	session.key(tcell.KeyLeft, 0, tcell.ModNone)
	session.key(tcell.KeyDelete, 0, tcell.ModNone)
	session.note("VALUE name=%q cursor=%d", nameField.GetValue(), nameField.GetCursorPosition())
	session.key(tcell.KeyTab, 0, tcell.ModNone)
	session.typeText("secret")
	session.note("VALUE password=%q", passwordField.GetValue())
	session.render("password typed")
	session.click(3, 5)
	session.key(tcell.KeyEnd, 0, tcell.ModNone)
	session.render("preset scrolled to the end")
}

/*
runTextboxScenario is a method which allows you to trace a multi-line textbox: typing several lines including CJK
text, moving the cursor, and scrolling past its height.

Example:

	runTextboxScenario(session)
*/
func runTextboxScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 14, 1, nil)
	textbox := layer.AddTextbox(styleEntry, 1, 1, 20, 6, true)
	session.name(textbox.GetAlias(), "textbox")
	textbox.SetText("first line\nsecond line\n中文 line")
	session.render("initial text")
	session.click(3, 2)
	session.key(tcell.KeyEnd, 0, tcell.ModNone)
	session.typeText(" more")
	for lineNumber := 0; lineNumber < 8; lineNumber++ {
		session.key(tcell.KeyEnter, 0, tcell.ModNone)
		session.typeText("line")
	}
	session.render("scrolled down after many lines")
	session.key(tcell.KeyUp, 0, tcell.ModNone)
	session.key(tcell.KeyUp, 0, tcell.ModNone)
	session.key(tcell.KeyPgUp, 0, tcell.ModNone)
	session.render("after moving up")
	cursorX, cursorY := textbox.GetCursorPosition()
	session.note("VALUE text=%q cursor=%d,%d", textbox.GetText(), cursorX, cursorY)
}

/*
runSelectorScenario is a method which allows you to trace a selector with more items than it can show, navigated by
mouse clicks and the arrow keys until it scrolls.

Example:

	runSelectorScenario(session)
*/
func runSelectorScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 14, 1, nil)
	selection := newTraceSelection("Apple", "Banana", "Cherry", "Date", "Elderberry", "Fig", "Grape", "林檎")
	selector := layer.AddSelector(styleEntry, selection, 1, 1, 4, 12, 1, 0, 0, false, true)
	session.name(selector.GetAlias(), "selector")
	session.render("initial")
	session.click(3, 3)
	session.render("second item clicked")
	for step := 0; step < 6; step++ {
		session.key(tcell.KeyDown, 0, tcell.ModNone)
	}
	session.render("scrolled by keyboard")
	selectedValue, selectedIndex := selector.GetSelected()
	session.note("VALUE selected=%q index=%d", selectedValue, selectedIndex)
}

/*
runDropdownScenario is a method which allows you to trace a dropdown opened by the mouse, navigated with the keyboard,
and closed by choosing an item.

Example:

	runDropdownScenario(session)
*/
func runDropdownScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 14, 1, nil)
	selection := newTraceSelection("Small", "Medium", "Large", "Huge", "Gigantic", "巨大")
	dropdown := layer.AddDropdown(styleEntry, selection, 1, 1, 4, 12, 0)
	session.name(dropdown.GetAlias(), "dropdown")
	session.render("closed")
	session.click(5, 1)
	session.render("opened by click")
	session.note("VALUE open=%t", dropdown.IsOpen())
	session.key(tcell.KeyDown, 0, tcell.ModNone)
	session.key(tcell.KeyDown, 0, tcell.ModNone)
	session.key(tcell.KeyEnter, 0, tcell.ModNone)
	session.render("after keyboard choice")
	session.note("VALUE value=%q open=%t", dropdown.GetValue(), dropdown.IsOpen())
}

/*
runScrollbarScenario is a method which allows you to trace vertical and horizontal scrollbars moved by clicking their
arrows and by dragging the vertical handle.

Example:

	runScrollbarScenario(session)
*/
func runScrollbarScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 14, 1, nil)
	verticalScrollbar := layer.AddScrollbar(styleEntry, 2, 1, 10, 100, 0, 5, false)
	horizontalScrollbar := layer.AddScrollbar(styleEntry, 5, 12, 20, 50, 10, 1, true)
	session.name(verticalScrollbar.GetAlias(), "vertical")
	session.name(horizontalScrollbar.GetAlias(), "horizontal")
	session.render("initial")
	session.click(2, 10)
	session.click(2, 10)
	session.click(24, 12)
	session.render("after arrow clicks")
	session.note("VALUE vertical=%d horizontal=%d", verticalScrollbar.GetValue(), horizontalScrollbar.GetValue())
	session.render("before dragging the handle")
	handleX, handleY := findScrollbarHandle(session.test, 2, 1, 10)
	session.note("HANDLE %d,%d", handleX, handleY)
	session.drag(handleX, handleY, handleX, handleY+3)
	session.render("after dragging the handle")
	session.note("VALUE vertical=%d", verticalScrollbar.GetValue())
}

/*
runProgressBarScenario is a method which allows you to trace horizontal and vertical progress bars as their values
change.

Example:

	runProgressBarScenario(session)
*/
func runProgressBarScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 14, 1, nil)
	horizontalBar := layer.AddProgressBar("Loading", styleEntry, 1, 1, 30, 3, false, 0, 100, false)
	verticalBar := layer.AddProgressBar("V", styleEntry, 34, 1, 3, 10, true, 25, 100, true)
	session.render("initial")
	for _, value := range []int{33, 66, 100} {
		horizontalBar.SetValue(value)
		verticalBar.SetValue(value)
		session.render("value set")
		session.note("VALUE horizontal=%s vertical=%s", horizontalBar.GetValueAsPercent(), verticalBar.GetValueAsRatio())
	}
}

/*
runViewportScenario is a method which allows you to trace a wrapping viewport receiving printed lines, including
markup and CJK text, until it scrolls.

Example:

	runViewportScenario(session)
*/
func runViewportScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 14, 1, nil)
	viewport := layer.AddViewport(styleEntry, 1, 1, 24, 6, true, true, 100)
	session.name(viewport.GetAlias(), "viewport")
	noticeStyle := NewTextStyle()
	noticeStyle.ForegroundColor = GetRGBColor(0, 255, 0)
	AddTextStyle("traceNotice", noticeStyle)
	defer DeleteTextStyle("traceNotice")
	viewport.Println("First line of output")
	viewport.Println("{{traceNotice}}Notice{{/}} with markup")
	viewport.Println("A long line that must wrap across more than one row of the viewport")
	session.render("three lines")
	for lineNumber := 0; lineNumber < 6; lineNumber++ {
		viewport.Println("行 line")
	}
	session.render("scrolled after more lines")
}

/*
runLabelTooltipScenario is a method which allows you to trace a label and a tooltip that appears when the mouse rests
on its hotspot. The tooltip has no hover delay and the periodic update is run by the scenario itself with its rate
limit reset, so the trace does not depend on timing.

Example:

	runLabelTooltipScenario(session)
*/
func runLabelTooltipScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 14, 1, nil)
	layer.AddLabel("Name:", styleEntry, 1, 1, 10)
	layer.AddLabel("A label that is cut", styleEntry, 1, 2, 10)
	tooltip := layer.AddTooltip("Helpful tip text", styleEntry, 1, 4, 10, 1, 5, 6, 20, 3, false, true, 0)
	session.name(tooltip.GetAlias(), "tooltip")
	session.render("labels")
	session.mouse(3, 4, tcell.ButtonNone)
	session.periodic()
	session.render("mouse over the tooltip hotspot")
	session.mouse(30, 12, tcell.ButtonNone)
	session.periodic()
	session.render("mouse moved away")
}

/*
runFileMenuScenario is a method which allows you to trace a file menu bar: opening a menu by clicking its heading,
hovering over and clicking an item, switching headings, and closing with Esc. File menus take only Esc from the
keyboard, so the arrow key in this scenario reaches the application unconsumed.

Example:

	runFileMenuScenario(session)
*/
func runFileMenuScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 50, 16, 1, nil)
	fileMenu := layer.AddFileMenu(styleEntry, []string{"File", "Edit", "Help"}, []types.SelectionEntryType{
		newTraceSelection("New", "Open", "Save", "Quit"),
		newTraceSelection("Cut", "Copy", "Paste"),
		newTraceSelection("About"),
	}, 0, 0, true)
	session.name(fileMenu.GetAlias(), "menu")
	session.render("menu bar")
	session.click(1, 0)
	session.render("file menu open")
	session.mouse(3, 3, tcell.ButtonNone)
	session.render("hovering over Open")
	session.click(3, 4)
	session.render("Save chosen")
	headingIndex, itemIndex, itemAlias, itemValue := fileMenu.GetSelectedItem()
	session.note("VALUE heading=%d item=%d alias=%q value=%q open=%t", headingIndex, itemIndex, itemAlias, itemValue,
		fileMenu.IsOpen())
	session.click(1, 0)
	session.click(8, 0)
	session.render("switched to the edit menu")
	session.key(tcell.KeyDown, 0, tcell.ModNone)
	session.key(tcell.KeyEscape, 0, tcell.ModNone)
	session.render("closed with escape")
	session.note("VALUE open=%t", fileMenu.IsOpen())
}

/*
runWindowDragScenario is a method which allows you to trace a window layer dragged by its title bar across another
layer, including past the edge of the screen.

Example:

	runWindowDragScenario(session)
*/
func runWindowDragScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	baseLayer := session.addTraceLayer("base", 0, 0, 40, 20, 1, nil)
	windowLayer := session.addTraceLayer("window", 4, 3, 16, 7, 2, nil)
	baseLayer.Color(7, 0)
	baseLayer.FillLayer("background ")
	windowLayer.DrawWindow(styleEntry, 0, 0, 16, 7, true)
	windowLayer.Locate(2, 2)
	windowLayer.Print("Drag me")
	session.render("window placed")
	session.drag(8, 3, 14, 8)
	session.render("window dragged")
	x, y := windowLayer.GetLocation()
	session.note("VALUE window=%d,%d", x, y)
	session.drag(14, 8, 38, 18)
	session.render("window dragged toward the corner")
	x, y = windowLayer.GetLocation()
	session.note("VALUE window=%d,%d", x, y)
}

/*
runModalScenario is a method which allows you to trace a modal dialog layer with default and cancel buttons, pressed
through Enter and Esc, above a layer whose controls must not receive input while the dialog is modal.

Example:

	runModalScenario(session)
*/
func runModalScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	baseLayer := session.addTraceLayer("base", 0, 0, 40, 14, 1, nil)
	dialogLayer := session.addTraceLayer("dialog", 8, 3, 24, 8, 2, nil)
	backgroundButton := baseLayer.AddButton("Behind", styleEntry, 1, 11, 10, 3, true)
	dialogLayer.DrawWindow(styleEntry, 0, 0, 24, 8, false)
	yesButton := dialogLayer.AddButton("Yes", styleEntry, 2, 4, 8, 3, true)
	noButton := dialogLayer.AddButton("No", styleEntry, 13, 4, 8, 3, true)
	session.name(backgroundButton.GetAlias(), "behind")
	session.name(yesButton.GetAlias(), "yes")
	session.name(noButton.GetAlias(), "no")
	dialogLayer.SetModal(true)
	if err := dialogLayer.SetDefaultButton(&yesButton); err != nil {
		session.test.Fatalf("could not set the default button: %v", err)
	}
	if err := dialogLayer.SetCancelButton(&noButton); err != nil {
		session.test.Fatalf("could not set the cancel button: %v", err)
	}
	session.render("modal dialog")
	session.click(3, 12)
	session.note("PRESSED behind=%t", backgroundButton.IsPressed())
	session.key(tcell.KeyEnter, 0, tcell.ModNone)
	session.note("PRESSED yes=%t", yesButton.IsPressed())
	session.key(tcell.KeyEscape, 0, tcell.ModNone)
	session.note("PRESSED no=%t", noButton.IsPressed())
	session.render("after enter and escape")
}

/*
runDialogScenario is a method which allows you to trace dialog text printed with word wrapping and markup, with no
typewriter delay so the trace does not depend on timing.

Example:

	runDialogScenario(session)
*/
func runDialogScenario(session *traceSessionType) {
	layer := session.addTraceLayer("main", 0, 0, 40, 10, 1, nil)
	emphasisStyle := NewTextStyle()
	emphasisStyle.ForegroundColor = GetRGBColor(255, 255, 0)
	AddTextStyle("traceEmphasis", emphasisStyle)
	defer DeleteTextStyle("traceEmphasis")
	layer.PrintDialog(1, 1, 30, 0, false, "This dialog text wraps across lines and has "+
		"{{traceEmphasis}}emphasis{{/}} in the middle, then 中文 at the end.")
	session.render("dialog printed")
}

/*
runImageScenario is a method which allows you to trace one image drawn in every image style consolizer supports. The
random seed is fixed, because the characters style picks characters at random and a new style seeds from the clock.

Example:

	runImageScenario(session)
*/
func runImageScenario(session *traceSessionType) {
	const imagePath = "./test_data/image/transparency_circle2.png"
	layer := session.addTraceLayer("main", 0, 0, 48, 30, 1, nil)
	imageStyles := []constants.ImageStyle{
		constants.ImageStyleHalfBlock,
		constants.ImageStyleBraille,
		constants.ImageStyleCharacters,
		constants.ImageStyleBlockElementsAccurate,
		constants.ImageStyleBlockElementsFast,
		constants.ImageStyleFullBlock,
	}
	if err := LoadImage(imagePath); err != nil {
		session.test.Fatalf("could not load %s: %v", imagePath, err)
	}
	for index, imageStyle := range imageStyles {
		drawingStyle := NewImageStyle()
		drawingStyle.DrawingStyle = imageStyle
		drawingStyle.RandomSeed = 1
		if err := layer.DrawImage(imagePath, drawingStyle, (index%3)*16, (index/3)*15, 16, 15, 0); err != nil {
			session.test.Fatalf("could not draw image style %d: %v", imageStyle, err)
		}
	}
	session.render("every image style")
}

/*
runWheelScenario is a method which allows you to trace the mouse wheel scrolling a selector and a viewport, and a
wheel event over a cell that does not use it.

Example:

	runWheelScenario(session)
*/
func runWheelScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 14, 1, nil)
	selection := newTraceSelection("One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine")
	selector := layer.AddSelector(styleEntry, selection, 1, 1, 4, 10, 1, 0, 0, false, true)
	viewport := layer.AddViewport(styleEntry, 16, 1, 20, 6, true, true, 100)
	session.name(selector.GetAlias(), "selector")
	session.name(viewport.GetAlias(), "viewport")
	for lineNumber := 1; lineNumber <= 12; lineNumber++ {
		viewport.Println(fmt.Sprintf("Viewport line %d", lineNumber))
	}
	session.render("initial")
	for step := 0; step < 3; step++ {
		session.mouse(3, 2, tcell.WheelDown)
	}
	session.mouse(3, 2, tcell.ButtonNone)
	session.render("selector scrolled down")
	session.mouse(3, 2, tcell.WheelUp)
	session.mouse(3, 2, tcell.ButtonNone)
	session.render("selector scrolled up")
	for step := 0; step < 3; step++ {
		session.mouse(20, 3, tcell.WheelUp)
	}
	session.mouse(20, 3, tcell.ButtonNone)
	session.render("viewport scrolled up")
	session.mouse(30, 12, tcell.WheelDown)
	session.mouse(30, 12, tcell.ButtonNone)
	session.render("wheel over an empty cell")
}

/*
runTabCyclingScenario is a method which allows you to trace Tab and Shift+Tab moving focus through every focusable
control type on a layer, wrapping around at both ends and skipping disabled controls.

Example:

	runTabCyclingScenario(session)
*/
func runTabCyclingScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 14, 1, nil)
	button := layer.AddButton("Go", styleEntry, 1, 1, 8, 3, true)
	disabledButton := layer.AddButton("Off", styleEntry, 10, 1, 8, 3, false)
	checkbox := layer.AddCheckbox("Check", styleEntry, 20, 2, false, true)
	textField := layer.AddTextField(styleEntry, 1, 5, 12, 20, false, "", true)
	selector := layer.AddSelector(styleEntry, newTraceSelection("A", "B"), 20, 5, 2, 8, 1, 0, 0, false, true)
	dropdown := layer.AddDropdown(styleEntry, newTraceSelection("X", "Y"), 1, 9, 2, 8, 0)
	session.name(button.GetAlias(), "button")
	session.name(disabledButton.GetAlias(), "disabled")
	session.name(checkbox.GetAlias(), "checkbox")
	session.name(textField.GetAlias(), "textField")
	session.name(selector.GetAlias(), "selector")
	session.name(dropdown.GetAlias(), "dropdown")
	session.addTabStops(&button, &disabledButton, &checkbox, &textField, &selector, &dropdown)
	session.render("initial")
	for step := 0; step < 7; step++ {
		session.key(tcell.KeyTab, 0, tcell.ModNone)
	}
	session.render("after a full forward cycle")
	for step := 0; step < 7; step++ {
		session.key(tcell.KeyBacktab, 0, tcell.ModShift)
	}
	session.render("after a full backward cycle")
}

/*
runOrderedKeyboardScenario is a method which allows you to trace ordered keyboard mode: keys typed while the
application is calling Inkey are held and handed out one per Inkey call, a key the focused selector uses is consumed
by it instead of being returned, and keys still held when the application stops calling Inkey are handed to the
controls in the order typed. Normal mode is traced first for comparison.

Example:

	runOrderedKeyboardScenario(session)
*/
func runOrderedKeyboardScenario(session *traceSessionType) {
	styleEntry := newTraceStyle()
	layer := session.addTraceLayer("main", 0, 0, 40, 14, 1, nil)
	selector := layer.AddSelector(styleEntry, newTraceSelection("One", "Two", "Three", "Four", "Five"), 1, 1, 5, 10, 1,
		0, 0, false, true)
	session.name(selector.GetAlias(), "selector")
	session.render("initial")
	session.click(3, 2)
	session.note("MODE normal")
	session.typeText("a")
	session.key(tcell.KeyDown, 0, tcell.ModNone)
	session.typeText("b")
	session.render("normal mode keys")
	SetOrderedKeyboard(true)
	defer SetOrderedKeyboard(false)
	session.note("MODE ordered")
	session.inkey(1)
	session.typeText("c")
	session.key(tcell.KeyDown, 0, tcell.ModNone)
	session.typeText("d")
	session.inkey(4)
	session.render("ordered keys read by Inkey")
	session.typeText("e")
	session.key(tcell.KeyDown, 0, tcell.ModNone)
	session.expireInkey()
	session.render("held keys released after Inkey stopped")
	selectedValue, selectedIndex := selector.GetSelected()
	session.note("VALUE selected=%q index=%d", selectedValue, selectedIndex)
}
