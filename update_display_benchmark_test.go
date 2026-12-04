package consolizer

import (
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v2"
)

/*
BenchmarkUpdateDisplay is a test which allows you to measure one full UpdateDisplay of a typical screen at 80x25,
132x50, and 200x60 cells, the performance baseline of Phase 0 of the graphics backend plan. Each size draws the same
scene, scaled to the screen: a filled background layer, an overlapping half-transparent layer, a window with buttons, a
checkbox, a text field, a selector, and a progress bar, and lines of mixed ASCII and CJK text. The screen is a tcell
simulation screen, so the measurement covers consolizer's layer composition and the cells it sends to tcell, not a
real terminal's output.

Example:

	go test -run '^$' -bench BenchmarkUpdateDisplay -count 10 . > new.txt
	benchstat test_data/benchmarks/update_display_baseline.txt new.txt

	Expected inputs and outputs:
	    sizes 80x25, 132x50, 200x60 -> one result each, named BenchmarkUpdateDisplay/80x25 and so on
*/
func BenchmarkUpdateDisplay(benchmark *testing.B) {
	for _, size := range []struct{ width, height int }{{80, 25}, {132, 50}, {200, 60}} {
		benchmark.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(subBenchmark *testing.B) {
			setUpBenchmarkScreen(subBenchmark, size.width, size.height)
			buildBenchmarkScene(size.width, size.height)
			UpdateDisplay(false)
			subBenchmark.ReportAllocs()
			subBenchmark.ResetTimer()
			for iteration := 0; iteration < subBenchmark.N; iteration++ {
				UpdateDisplay(false)
			}
		})
	}
}

/*
setUpBenchmarkScreen is a method which allows you to initialize consolizer on a tcell simulation screen of the given
size for a benchmark, with the event goroutines stopped so they do not compete with the measurement. Everything is
restored when the benchmark ends.

Example:

	setUpBenchmarkScreen(benchmark, 80, 25)
*/
func setUpBenchmarkScreen(benchmark *testing.B, width int, height int) {
	benchmark.Helper()
	resetInputState()
	commonResource.isDebugEnabled = true
	InitializeTerminal(width, height)
	benchmark.Cleanup(RestoreTerminalSettings)
	stopEventGoroutines()
	simulationScreen := tcell.NewSimulationScreen("UTF-8")
	if err := simulationScreen.Init(); err != nil {
		benchmark.Fatalf("could not initialize the simulation screen: %v", err)
	}
	simulationScreen.SetSize(width, height)
	commonResource.displayUpdate.Lock()
	commonResource.screen = simulationScreen
	commonResource.isDebugEnabled = false
	commonResource.displayUpdate.Unlock()
	benchmark.Cleanup(func() {
		commonResource.displayUpdate.Lock()
		commonResource.isDebugEnabled = true
		commonResource.screen = nil
		commonResource.displayUpdate.Unlock()
		simulationScreen.Fini()
	})
}

/*
buildBenchmarkScene is a method which allows you to build the benchmark scene, sized to fit the given screen.

Example:

	buildBenchmarkScene(80, 25)
*/
func buildBenchmarkScene(width int, height int) {
	styleEntry := newTraceStyle()
	backgroundLayer := AddLayer(0, 0, width, height, 1, nil)
	backgroundLayer.Color(7, 4)
	backgroundLayer.FillLayer("background ")
	for row := 1; row < height-1; row += 3 {
		backgroundLayer.Locate(1, row)
		backgroundLayer.Print("Mixed text 混合テキスト 한글 line")
	}
	overlayLayer := AddLayer(width/4, height/4, width/2, height/2, 2, nil)
	overlayLayer.ColorRGB(255, 255, 255, 0, 0, 128)
	overlayLayer.FillLayer("░")
	overlayLayer.SetAlpha(0.5)
	windowLayer := AddLayer(2, 2, 60, 20, 3, nil)
	windowLayer.DrawWindow(styleEntry, 0, 0, 60, 20, false)
	windowLayer.AddButton("OK", styleEntry, 2, 15, 10, 3, true)
	windowLayer.AddButton("Cancel", styleEntry, 14, 15, 10, 3, true)
	windowLayer.AddCheckbox("Remember", styleEntry, 2, 2, true, true)
	windowLayer.AddTextField(styleEntry, 2, 4, 30, 60, false, "Some text 文字", true)
	windowLayer.AddSelector(styleEntry, newTraceSelection("One", "Two", "Three", "Four", "Five", "Six"), 36, 2, 5, 18,
		1, 0, 0, false, true)
	windowLayer.AddProgressBar("Progress", styleEntry, 2, 10, 40, 3, false, 60, 100, false)
}
