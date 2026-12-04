// Command showcase exercises consolizer the way a real application does: it sizes itself to the terminal and puts
// a file menu, text fields, checkboxes, radio buttons, a dropdown, buttons, tooltips, a progress bar, a
// scrollbar, a selector, a textbox, a scrolling log viewport, styled markup text, a block-character image, a
// draggable window, and a typewriter dialog on one screen. Every action is written to the log.
//
// Run it from the repository root:
//
//	go run ./examples/showcase
//
// Tab moves the focus, and the mouse works everywhere. Drag the About window by its top row. Esc, or File and then
// Quit, restores the terminal and exits. Your terminal must be at least 100 columns by 34 rows.
package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"

	"github.com/supercom32/consolizer"
	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/types"
)

const (
	minWidth   = 100
	minHeight  = 34
	logoAlias  = "showcase-logo"
	tickMillis = 33
)

/*
showcaseType is a class which allows the showcase to keep its screen's layers and controls, and the values it last
reported, so it logs each change once.
*/
type showcaseType struct {
	style          types.TuiStyleEntryType
	width          int
	height         int
	mainLayer      *consolizer.LayerInstanceType
	aboutLayer     *consolizer.LayerInstanceType
	dialogLayer    *consolizer.LayerInstanceType
	fileMenu       consolizer.FileMenuInstanceType
	nameField      consolizer.TextFieldInstanceType
	passwordField  consolizer.TextFieldInstanceType
	notifyCheckbox consolizer.CheckboxInstanceType
	saveCheckbox   consolizer.CheckboxInstanceType
	sizeRadios     []consolizer.RadioButtonInstanceType
	themeDropdown  consolizer.DropdownInstanceType
	runButton      consolizer.ButtonInstanceType
	dialogButton   consolizer.ButtonInstanceType
	aboutButton    consolizer.ButtonInstanceType
	closeButton    consolizer.ButtonInstanceType
	dialogOkButton consolizer.ButtonInstanceType
	progressBar    consolizer.ProgressBarInstanceType
	volumeBar      consolizer.ScrollbarInstanceType
	fileSelector   consolizer.SelectorInstanceType
	notesTextbox   consolizer.TextboxInstanceType
	logViewport    consolizer.ViewportInstanceType
	lastAction     string
	lastValues     map[string]string
	progress       int
	isTaskRunning  bool
}

/*
main is a method which allows you to run the showcase in the terminal: it sizes the screen to the terminal, refuses
one smaller than 100 by 34 cells, builds the screen, and handles input until the user quits.
*/
func main() {
	consolizer.InitializeTerminal(0, 0)
	terminalWidth, terminalHeight := consolizer.GetTerminalSize()
	if terminalWidth < minWidth || terminalHeight < minHeight {
		consolizer.RestoreTerminalSettings()
		fmt.Printf("Please resize the terminal to at least %dx%d (currently %dx%d) and run again.\n",
			minWidth, minHeight, terminalWidth, terminalHeight)
		return
	}
	showcase, err := newShowcase(terminalWidth, terminalHeight)
	if err != nil {
		consolizer.RestoreTerminalSettings()
		fmt.Printf("The showcase could not be built: %v\n", err)
		return
	}
	showcase.logf("Welcome. The screen is %dx%d cells.", terminalWidth, terminalHeight)
	consolizer.UpdateDisplay(true)
	for showcase.update() {
		consolizer.UpdateDisplay(false)
		consolizer.Sleep(tickMillis)
	}
	consolizer.RestoreTerminalSettings()
}

/*
newShowcase is a constructor which allows you to build the showcase's screen on a terminal of the given size: the
main layer with every control, the hidden About window, and the hidden dialog. It returns an error when a control
cannot be added to the tab order.

Example:

	showcase, err := newShowcase(100, 34)
*/
func newShowcase(width int, height int) (*showcaseType, error) {
	showcase := &showcaseType{style: consolizer.NewTuiStyleEntry(), width: width, height: height,
		lastValues: map[string]string{}}
	showcase.style.Window.LineDrawingTextLabelForegroundColor = consolizer.GetColor(0)
	addTextStyles()
	showcase.mainLayer = consolizer.AddLayer(0, 0, width, height, 1, nil)
	showcase.mainLayer.Color(15, 4)
	showcase.mainLayer.FillLayer(" ")
	showcase.buildMenu()
	if err := showcase.buildForm(); err != nil {
		return nil, err
	}
	if err := showcase.buildFilesAndNotes(); err != nil {
		return nil, err
	}
	showcase.buildLog()
	showcase.buildAboutWindow()
	showcase.buildDialog()
	return showcase, nil
}

/*
addTextStyles is a method which allows the showcase to register the text styles its markup uses. The title and hint
styles are for the main layer's blue background; ok, warn, error, bold, under, italic, and blink are for text inside
windows, whose background is black.

Example:

	addTextStyles()
*/
func addTextStyles() {
	const mainBackground, windowBackground = 4, 0
	styles := []struct {
		alias      string
		background int
		configure  func(*types.TextCellStyleEntryType)
	}{
		{"title", mainBackground, func(style *types.TextCellStyleEntryType) {
			style.ForegroundColor = consolizer.GetColor(14)
		}},
		{"hint", mainBackground, func(style *types.TextCellStyleEntryType) {
			style.ForegroundColor = consolizer.GetColor(7)
		}},
		{"ok", windowBackground, func(style *types.TextCellStyleEntryType) {
			style.ForegroundColor = consolizer.GetColor(10)
		}},
		{"warn", windowBackground, func(style *types.TextCellStyleEntryType) {
			style.ForegroundColor = consolizer.GetColor(11)
		}},
		{"error", windowBackground, func(style *types.TextCellStyleEntryType) {
			style.ForegroundColor = consolizer.GetColor(9)
		}},
		{"bold", windowBackground, func(style *types.TextCellStyleEntryType) { style.IsBold = true }},
		{"under", windowBackground, func(style *types.TextCellStyleEntryType) { style.IsUnderlined = true }},
		{"italic", windowBackground, func(style *types.TextCellStyleEntryType) { style.IsItalic = true }},
		{"blink", windowBackground, func(style *types.TextCellStyleEntryType) { style.IsBlinking = true }},
	}
	for _, current := range styles {
		style := consolizer.NewTextStyle()
		style.ForegroundColor = consolizer.GetColor(15)
		style.BackgroundColor = consolizer.GetColor(current.background)
		current.configure(&style)
		consolizer.AddTextStyle(current.alias, style)
	}
}

/*
buildMenu is a method which allows the showcase to add its file menu and title line.

Example:

	showcase.buildMenu()
*/
func (shared *showcaseType) buildMenu() {
	fileItems := consolizer.NewSelectionEntry()
	fileItems.Add("new", "New notes")
	fileItems.Add("quit", "Quit")
	viewItems := consolizer.NewSelectionEntry()
	viewItems.Add("about", "About window")
	viewItems.Add("dialog", "Dialog")
	helpItems := consolizer.NewSelectionEntry()
	helpItems.Add("keys", "Keys")
	shared.fileMenu = shared.mainLayer.AddFileMenu(shared.style, []string{"File", "View", "Help"},
		[]types.SelectionEntryType{fileItems, viewItems, helpItems}, 0, 0, true)
	shared.mainLayer.PrintMarkup(30, 0, 70, "{{title}}consolizer showcase{{}}  {{hint}}Tab moves focus, Esc quits{{}}")
}

/*
buildForm is a method which allows the showcase to add the window of form controls on the left: text fields,
checkboxes, radio buttons, a dropdown, buttons, a progress bar, a scrollbar, and styled text, with tooltips on the
name field and the progress label. It returns an error when a control cannot be added to the tab order.

Example:

	err := showcase.buildForm()
*/
func (shared *showcaseType) buildForm() error {
	layer := shared.mainLayer
	style := shared.style
	layer.DrawWindow(style, 1, 2, 48, 24, false)
	layer.DrawFrameLabel(style, " Form ", 3, 2)
	layer.AddLabel("Name:", style, 3, 4, 10)
	shared.nameField = layer.AddTextField(style, 14, 4, 30, 40, false, "Ada", true)
	shared.nameField.SetTooltipText("Type a name; the log shows each change.")
	shared.nameField.EnableTooltip(true)
	layer.AddLabel("Password:", style, 3, 6, 10)
	shared.passwordField = layer.AddTextField(style, 14, 6, 30, 40, true, "secret", true)
	shared.notifyCheckbox = layer.AddCheckbox("Notifications", style, 3, 8, true, true)
	shared.saveCheckbox = layer.AddCheckbox("Autosave", style, 22, 8, false, true)
	shared.sizeRadios = []consolizer.RadioButtonInstanceType{
		layer.AddRadioButton("Small", style, 3, 10, 1, true),
		layer.AddRadioButton("Medium", style, 13, 10, 1, false),
		layer.AddRadioButton("Large", style, 24, 10, 1, false),
	}
	layer.AddLabel("Theme:", style, 3, 12, 10)
	themes := consolizer.NewSelectionEntry()
	for _, theme := range []string{"Ocean", "Forest", "Desert", "Night", "Paper"} {
		themes.Add(strings.ToLower(theme), theme)
	}
	shared.themeDropdown = layer.AddDropdown(style, themes, 14, 12, 4, 14, 0)
	shared.runButton = layer.AddButton("Run task", style, 3, 14, 12, 3, true)
	shared.dialogButton = layer.AddButton("Dialog", style, 17, 14, 10, 3, true)
	shared.aboutButton = layer.AddButton("About", style, 29, 14, 9, 3, true)
	progressLabel := layer.AddLabel("Progress:", style, 3, 18, 10)
	progressLabel.SetTooltipText("Run task fills this bar over three seconds.")
	progressLabel.SetIsTooltipEnabled(true)
	shared.progressBar = layer.AddProgressBar("Idle", style, 14, 18, 32, 1, false, 0, 100, true)
	layer.AddLabel("Volume:", style, 3, 20, 10)
	shared.volumeBar = layer.AddScrollbar(style, 14, 20, 26, 100, 50, 5, true)
	layer.Color(15, 0)
	layer.PrintMarkup(3, 22, 44, "{{ok}}Ready{{}} {{warn}}Warning{{}} {{error}}Error{{}} {{bold}}Bold{{}} "+
		"{{under}}Underline{{}} {{italic}}Italic{{}} {{blink}}Blink{{}}")
	layer.Color(15, 4)
	for _, control := range []interface{ AddToTabIndex() error }{&shared.nameField, &shared.passwordField,
		&shared.notifyCheckbox, &shared.saveCheckbox, &shared.sizeRadios[0], &shared.sizeRadios[1],
		&shared.sizeRadios[2], &shared.themeDropdown, &shared.runButton, &shared.dialogButton, &shared.aboutButton} {
		if err := control.AddToTabIndex(); err != nil {
			return fmt.Errorf("could not add a form control to the tab order: %w", err)
		}
	}
	return nil
}

/*
buildFilesAndNotes is a method which allows the showcase to add, on the right, a selector of files, a block-character
image with a tooltip, and a word-wrapped notes textbox. Choosing a file puts its description in the notes. It returns an error when
the selector cannot be added to the tab order.

Example:

	err := showcase.buildFilesAndNotes()
*/
func (shared *showcaseType) buildFilesAndNotes() error {
	layer := shared.mainLayer
	style := shared.style
	layer.AddLabel("Files:", style, 51, 2, 10)
	files := consolizer.NewSelectionEntry()
	for _, name := range []string{"readme.txt", "notes.md", "budget.csv", "photo.png", "report.pdf", "todo.txt",
		"archive.zip"} {
		files.Add(name, name)
	}
	shared.fileSelector = layer.AddSelector(style, files, 51, 4, 5, 20, 1, 0, 0, false, true)
	if err := shared.fileSelector.AddToTabIndex(); err != nil {
		return fmt.Errorf("could not add the file selector to the tab order: %w", err)
	}
	if err := loadLogoImage(); err != nil {
		layer.AddLabel("The image could not be built: "+err.Error(), style, 74, 3, 25)
	} else if err := layer.DrawImage(logoAlias, getLogoStyle(), 75, 2, 22, 8, 0); err != nil {
		layer.AddLabel("The image could not be drawn: "+err.Error(), style, 74, 3, 25)
	} else {
		layer.AddTooltip("Drawn in code, shown with half blocks.", style, 75, 2, 22, 8, 60, 10, 38, 3, true, true, 400)
	}
	layer.AddLabel("Notes:", style, 51, 11, 10)
	shared.notesTextbox = layer.AddTextbox(style, 51, 13, 47, 5, true)
	shared.notesTextbox.SetWordWrap(true)
	shared.notesTextbox.SetText("Choose a file above, or type here. Word wrap is on, so long lines fold at the " +
		"textbox's edge, and the arrow keys move the caret one visible line at a time.")
	return nil
}

/*
buildLog is a method which allows the showcase to add the log viewport and the status line.

Example:

	showcase.buildLog()
*/
func (shared *showcaseType) buildLog() {
	shared.mainLayer.AddLabel("Log:", shared.style, 51, 20, 10)
	shared.logViewport = shared.mainLayer.AddViewport(shared.style, 51, 21, 47, 9, true, true, 200)
}

/*
buildAboutWindow is a method which allows the showcase to add the About window: a hidden layer above the main one,
drawn as an interactive window so it can be dragged by its top row, with a Close button.

Example:

	showcase.buildAboutWindow()
*/
func (shared *showcaseType) buildAboutWindow() {
	shared.aboutLayer = consolizer.AddLayer(56, 6, 36, 11, 3, nil)
	shared.aboutLayer.Color(15, 0)
	shared.aboutLayer.DrawWindow(shared.style, 0, 0, 36, 11, true)
	shared.aboutLayer.DrawFrameLabel(shared.style, " About (drag me) ", 2, 0)
	shared.aboutLayer.PrintMarkup(2, 2, 32, "{{bold}}consolizer{{}} draws text interfaces in a terminal, "+
		"and in a window through basicengine. Drag this window by its top row.")
	shared.closeButton = shared.aboutLayer.AddButton("Close", shared.style, 13, 7, 9, 3, true)
	shared.aboutLayer.SetIsVisible(false)
}

/*
buildDialog is a method which allows the showcase to add the dialog: a hidden layer above everything with an OK
button, whose text is typed out when it is shown.

Example:

	showcase.buildDialog()
*/
func (shared *showcaseType) buildDialog() {
	shared.dialogLayer = consolizer.AddLayer(20, 9, 60, 12, 4, nil)
	shared.dialogLayer.Color(15, 0)
	shared.dialogLayer.DrawWindow(shared.style, 0, 0, 60, 12, false)
	shared.dialogLayer.DrawFrameLabel(shared.style, " Dialog ", 2, 0)
	shared.dialogOkButton = shared.dialogLayer.AddButton("OK", shared.style, 25, 8, 9, 3, true)
	shared.dialogLayer.SetIsVisible(false)
}

/*
showDialog is a method which allows the showcase to show the dialog and type its text out, using the name from the
form. A key press or click finishes the typing at once.

Example:

	showcase.showDialog()
*/
func (shared *showcaseType) showDialog() {
	shared.dialogLayer.SetIsVisible(true)
	consolizer.SetTopmostLayer(shared.dialogLayer)
	shared.dialogLayer.PrintDialog(2, 2, 56, 15, true, fmt.Sprintf("Hello, {{bold}}%s{{}}. This text is typed "+
		"out one character at a time, with {{ok}}styles{{}} and word wrapping. Press a key or click to finish it "+
		"at once, then press OK.", shared.nameField.GetValue()))
	shared.logf("The dialog was shown.")
}

/*
update is a method which allows the showcase to handle one tick: keys, the menu, buttons, the task's progress, and
changed control values. It returns false when the user asked to quit.

Example:

	for showcase.update() {
		consolizer.UpdateDisplay(false)
	}
*/
func (shared *showcaseType) update() bool {
	for {
		keystroke := consolizer.Inkey()
		if len(keystroke) == 0 {
			break
		}
		if name := string(keystroke); name == "esc" || name == "escape" {
			return false
		}
	}
	if !shared.handleMenu() {
		return false
	}
	shared.handleButtons()
	shared.advanceTask()
	shared.logChangedValues()
	shared.drawStatusLine()
	return true
}

/*
handleMenu is a method which allows the showcase to act on a file menu choice. It returns false when Quit was
chosen.

Example:

	if !showcase.handleMenu() {
		return false
	}
*/
func (shared *showcaseType) handleMenu() bool {
	_, _, alias, value := shared.fileMenu.GetSelectedItem()
	if alias == "" {
		return true
	}
	shared.fileMenu.Unselect()
	shared.logf("Menu: %s.", value)
	switch alias {
	case "quit":
		return false
	case "new":
		shared.notesTextbox.SetText("")
	case "about":
		shared.showAbout()
	case "dialog":
		shared.showDialog()
	case "keys":
		shared.logf("Tab and Shift+Tab move the focus, Space toggles, Enter presses, Esc quits.")
	}
	return true
}

/*
showAbout is a method which allows the showcase to show the About window on top.

Example:

	showcase.showAbout()
*/
func (shared *showcaseType) showAbout() {
	shared.aboutLayer.SetIsVisible(true)
	consolizer.SetTopmostLayer(shared.aboutLayer)
}

/*
handleButtons is a method which allows the showcase to act on the button pressed since the last tick, if any.

Example:

	showcase.handleButtons()
*/
func (shared *showcaseType) handleButtons() {
	_, pressedAlias := shared.runButton.GetPressed()
	switch pressedAlias {
	case "":
		return
	case shared.runButton.GetAlias():
		shared.lastAction = "Run task"
		if !shared.isTaskRunning {
			shared.isTaskRunning, shared.progress = true, 0
			shared.logf("The task started.")
		}
	case shared.dialogButton.GetAlias():
		shared.lastAction = "Dialog"
		shared.showDialog()
	case shared.aboutButton.GetAlias():
		shared.lastAction = "About"
		shared.showAbout()
	case shared.closeButton.GetAlias():
		shared.lastAction = "Close"
		shared.aboutLayer.SetIsVisible(false)
		shared.logf("The About window was closed.")
	case shared.dialogOkButton.GetAlias():
		shared.lastAction = "OK"
		shared.dialogLayer.SetIsVisible(false)
		shared.logf("The dialog was closed.")
	}
}

/*
advanceTask is a method which allows the showcase to move the running task's progress on by one tick, finishing it
after about three seconds.

Example:

	showcase.advanceTask()
*/
func (shared *showcaseType) advanceTask() {
	if !shared.isTaskRunning {
		return
	}
	shared.progress = min(shared.progress+1, 100)
	shared.progressBar.SetValue(shared.progress)
	shared.progressBar.SetLabel(fmt.Sprintf("Working %d%%", shared.progress))
	if shared.progress == 100 {
		shared.isTaskRunning = false
		shared.progressBar.SetLabel("Done")
		shared.logf("{{ok}}The task finished.{{}}")
	}
}

/*
logChangedValues is a method which allows the showcase to write each control value that changed since the last tick
to the log, and to put a chosen file's description in the notes.

Example:

	showcase.logChangedValues()
*/
func (shared *showcaseType) logChangedValues() {
	fileName := ""
	if _, index := shared.fileSelector.GetSelected(); index >= 0 {
		if _, values := shared.fileSelector.GetAllItems(); index < len(values) {
			fileName = values[index]
		}
	}
	values := []struct{ name, value string }{
		{"Name", shared.nameField.GetValue()},
		{"Password length", fmt.Sprint(len([]rune(shared.passwordField.GetValue())))},
		{"Notifications", fmt.Sprint(shared.notifyCheckbox.IsSelected())},
		{"Autosave", fmt.Sprint(shared.saveCheckbox.IsSelected())},
		{"Size", shared.getSizeName()},
		{"Theme", shared.themeDropdown.GetValue()},
		{"Volume", fmt.Sprint(shared.volumeBar.GetValue())},
		{"File", fileName},
	}
	for _, current := range values {
		previous, isKnown := shared.lastValues[current.name]
		if isKnown && previous != current.value {
			shared.logf("%s: %s.", current.name, current.value)
			if current.name == "File" && current.value != "" {
				shared.notesTextbox.SetText(fmt.Sprintf("%s was chosen. A real application would open it here.",
					current.value))
			}
		}
		shared.lastValues[current.name] = current.value
	}
}

/*
getSizeName is a method which allows the showcase to obtain the label of the selected size radio button.

Example:

	size := showcase.getSizeName()
*/
func (shared *showcaseType) getSizeName() string {
	for index, name := range []string{"Small", "Medium", "Large"} {
		if shared.sizeRadios[index].IsSelected() {
			return name
		}
	}
	return "(none)"
}

/*
drawStatusLine is a method which allows the showcase to draw the status line at the bottom of the screen: the name,
size, theme, and volume chosen, and the last button pressed.

Example:

	showcase.drawStatusLine()
*/
func (shared *showcaseType) drawStatusLine() {
	lastAction := shared.lastAction
	if lastAction == "" {
		lastAction = "(none)"
	}
	text := []rune(fmt.Sprintf(" Name: %s   Size: %s   Theme: %s   Volume: %d   Last button: %s",
		shared.nameField.GetValue(), shared.getSizeName(), shared.themeDropdown.GetValue(), shared.volumeBar.GetValue(),
		lastAction))
	columns := shared.width - 2
	if len(text) > columns {
		text = text[:columns]
	}
	shared.mainLayer.Locate(1, shared.height-2)
	shared.mainLayer.Print(string(text) + strings.Repeat(" ", columns-len(text)))
}

/*
logf is a method which allows the showcase to write a formatted line to the log and keep the newest line in view.

Example:

	showcase.logf("Theme: %s.", theme)
*/
func (shared *showcaseType) logf(format string, arguments ...any) {
	shared.logViewport.Println(fmt.Sprintf(format, arguments...))
	shared.logViewport.ScrollToBottom()
}

/*
loadLogoImage is a method which allows the showcase to build its image in code, a shaded sphere over a gradient,
and load it under logoAlias, so the showcase needs no image file.

Example:

	err := loadLogoImage()
*/
func loadLogoImage() error {
	const size = 64
	picture := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx, dy := float64(x-size/2)/float64(size/2), float64(y-size/2)/float64(size/2)
			distance := math.Hypot(dx, dy)
			pixel := color.RGBA{R: uint8(20 + 2*y), G: uint8(40 + y), B: uint8(120 + 2*x/3), A: 255}
			if distance < 0.8 {
				light := math.Max(0, 1-math.Hypot(dx+0.3, dy+0.3)/1.1)
				pixel = color.RGBA{R: uint8(200*light + 40), G: uint8(120*light + 20), B: uint8(40 * light), A: 255}
			}
			picture.SetRGBA(x, y, pixel)
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		return err
	}
	return consolizer.LoadBase64Image(base64.StdEncoding.EncodeToString(encoded.Bytes()), logoAlias)
}

/*
getLogoStyle is a method which allows the showcase to obtain the style its image is drawn in: half blocks, which
give two pixels per cell.

Example:

	style := getLogoStyle()
*/
func getLogoStyle() types.ImageStyleEntryType {
	style := consolizer.NewImageStyle()
	style.DrawingStyle = constants.ImageStyleHalfBlock
	return style
}
