package tcellbackend

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/supercom32/consolizer/constants"
)

/*
TestColorBitsMatchTcell is a test which allows you to verify that the color bits defined in constants have exactly the
values tcell uses, so that a constants.ColorType converts to a tcell color with a plain cast.

Example:

	Expected inputs and outputs:
	    constants.ColorDefault -> tcell.ColorDefault (0)
	    constants.ColorValid -> tcell.ColorValid (1 << 32)
	    constants.ColorIsRGB -> tcell.ColorIsRGB (1 << 33)
	    constants.ColorSpecial -> tcell.ColorSpecial (1 << 34)
*/
func TestColorBitsMatchTcell(test *testing.T) {
	assertSameColor(test, "ColorDefault", constants.ColorDefault, tcell.ColorDefault)
	assertSameColor(test, "ColorValid", constants.ColorValid, tcell.ColorValid)
	assertSameColor(test, "ColorIsRGB", constants.ColorIsRGB, tcell.ColorIsRGB)
	assertSameColor(test, "ColorSpecial", constants.ColorSpecial, tcell.ColorSpecial)
}

/*
TestNewRGBColorMatchesTcellForEveryTriple is a test which allows you to verify, for all 16,777,216 RGB triples, that
constants.NewRGBColor produces the same value as tcell.NewRGBColor and that constants.GetRGBComponents returns the
same components as tcell's Color.RGB.

Example:

	Expected inputs and outputs:
	    For every r, g, b from 0 to 255:
	        constants.NewRGBColor(r, g, b) == constants.ColorType(tcell.NewRGBColor(r, g, b))
	        constants.GetRGBComponents(that color) == (r, g, b) == tcell.Color.RGB(that color)
*/
func TestNewRGBColorMatchesTcellForEveryTriple(test *testing.T) {
	mismatchCount := 0
	for redComponent := int32(0); redComponent < 256; redComponent++ {
		for greenComponent := int32(0); greenComponent < 256; greenComponent++ {
			for blueComponent := int32(0); blueComponent < 256; blueComponent++ {
				obtainedColor := constants.NewRGBColor(redComponent, greenComponent, blueComponent)
				expectedColor := tcell.NewRGBColor(redComponent, greenComponent, blueComponent)
				obtainedRed, obtainedGreen, obtainedBlue := constants.GetRGBComponents(obtainedColor)
				if obtainedColor == constants.ColorType(expectedColor) && obtainedRed == redComponent &&
					obtainedGreen == greenComponent && obtainedBlue == blueComponent {
					continue
				}
				mismatchCount++
				if mismatchCount <= 10 {
					test.Errorf("RGB (%d, %d, %d): constants gave 0x%x with components (%d, %d, %d), tcell gave 0x%x",
						redComponent, greenComponent, blueComponent, uint64(obtainedColor), obtainedRed,
						obtainedGreen, obtainedBlue, uint64(expectedColor))
				}
			}
		}
	}
	if mismatchCount > 10 {
		test.Errorf("%d further RGB triples differ from tcell", mismatchCount-10)
	}
}

/*
TestNewRGBColorWrapsOutOfRangeComponentsLikeTcell is a test which allows you to verify that components outside 0 to
255 are reduced to their low 8 bits exactly as tcell reduces them.

Example:

	Expected inputs and outputs:
	    constants.NewRGBColor(-1, 256, 511) == constants.ColorType(tcell.NewRGBColor(-1, 256, 511)), which is RGB
	    (255, 0, 255)
*/
func TestNewRGBColorWrapsOutOfRangeComponentsLikeTcell(test *testing.T) {
	for _, components := range [][3]int32{{-1, 256, 511}, {-256, 1000, -129}, {2147483647, -2147483648, 0x1ff}} {
		assertSameColor(test, "NewRGBColor out of range",
			constants.NewRGBColor(components[0], components[1], components[2]),
			tcell.NewRGBColor(components[0], components[1], components[2]))
	}
}

/*
TestPaletteColorMatchesTcell is a test which allows you to verify that constants.PaletteColor builds the same value as
tcell.PaletteColor, and that constants.GetRGBComponents returns tcell's RGB for it, for every palette index and for
indexes just outside the palette, which have no RGB value.

Example:

	Expected inputs and outputs:
	    For every index from -2 to 300:
	        constants.PaletteColor(index) == constants.ColorType(tcell.PaletteColor(index))
	        constants.GetRGBComponents(that color) == tcell.Color.RGB(that color)
	    constants.GetRGBComponents(constants.PaletteColor(1)) -> (128, 0, 0)
	    constants.GetRGBComponents(constants.PaletteColor(256)) -> (-1, -1, -1)
*/
func TestPaletteColorMatchesTcell(test *testing.T) {
	for paletteIndex := -2; paletteIndex <= 300; paletteIndex++ {
		obtainedColor := constants.PaletteColor(paletteIndex)
		assertSameColor(test, "PaletteColor", obtainedColor, tcell.PaletteColor(paletteIndex))
		assertSameComponents(test, obtainedColor)
	}
}

/*
TestSpecialAndNamedColorsMatchTcell is a test which allows you to verify that constants.GetRGBComponents agrees with
tcell for the default color, tcell's special colors, and every W3C color name tcell knows.

Example:

	Expected inputs and outputs:
	    ColorDefault, tcell.ColorReset, tcell.ColorNone -> (-1, -1, -1), as tcell returns
	    every tcell.ColorNames value, such as "orange" -> the same components tcell returns
*/
func TestSpecialAndNamedColorsMatchTcell(test *testing.T) {
	for _, color := range []tcell.Color{tcell.ColorDefault, tcell.ColorReset, tcell.ColorNone} {
		assertSameComponents(test, constants.ColorType(color))
	}
	for _, color := range tcell.ColorNames {
		assertSameComponents(test, constants.ColorType(color))
	}
}

/*
TestConstantsColorTablesMatchTcell is a test which allows you to verify that consolizer's predefined color tables hold
exactly the values they held when they were built with tcell: the 16 ANSI colors from tcell's color names, and the TDF
palette from tcell's NewRGBColor.

Example:

	Expected inputs and outputs:
	    constants.AnsiColorByIndex[constants.ColorRed] == tcell.GetColor("maroon")
	    constants.AnsiColorByIndex[constants.ColorBlack] == tcell.NewRGBColor(0, 0, 0)
	    constants.TdfToRgbMap[6] == tcell.NewRGBColor(170, 85, 0)
*/
func TestConstantsColorTablesMatchTcell(test *testing.T) {
	expectedAnsiColors := map[int]tcell.Color{
		constants.ColorBlack:         tcell.NewRGBColor(0, 0, 0),
		constants.ColorRed:           tcell.GetColor("maroon"),
		constants.ColorGreen:         tcell.GetColor("green"),
		constants.ColorYellow:        tcell.GetColor("olive"),
		constants.ColorBlue:          tcell.GetColor("navy"),
		constants.ColorMagenta:       tcell.GetColor("purple"),
		constants.ColorCyan:          tcell.GetColor("teal"),
		constants.ColorWhite:         tcell.GetColor("silver"),
		constants.ColorBrightBlack:   tcell.GetColor("gray"),
		constants.ColorBrightRed:     tcell.GetColor("red"),
		constants.ColorBrightGreen:   tcell.GetColor("lime"),
		constants.ColorBrightYellow:  tcell.GetColor("yellow"),
		constants.ColorBrightBlue:    tcell.GetColor("blue"),
		constants.ColorBrightMagenta: tcell.GetColor("fuchsia"),
		constants.ColorBrightCyan:    tcell.GetColor("aqua"),
		constants.ColorBrightWhite:   tcell.GetColor("white"),
	}
	if len(constants.AnsiColorByIndex) != len(expectedAnsiColors) {
		test.Errorf("AnsiColorByIndex has %d entries, expected %d", len(constants.AnsiColorByIndex),
			len(expectedAnsiColors))
	}
	for colorIndex, expectedColor := range expectedAnsiColors {
		assertSameColor(test, "AnsiColorByIndex", constants.AnsiColorByIndex[colorIndex], expectedColor)
	}
	expectedTdfColors := [][3]int32{{0, 0, 0}, {0, 0, 170}, {0, 170, 0}, {0, 170, 170}, {170, 0, 0}, {170, 0, 170},
		{170, 85, 0}, {170, 170, 170}, {85, 85, 85}, {85, 85, 255}, {85, 255, 85}, {85, 255, 255}, {255, 85, 85},
		{255, 85, 255}, {255, 255, 85}, {255, 255, 255}}
	if len(constants.TdfToRgbMap) != len(expectedTdfColors) {
		test.Fatalf("TdfToRgbMap has %d entries, expected %d", len(constants.TdfToRgbMap), len(expectedTdfColors))
	}
	for tdfIndex, components := range expectedTdfColors {
		assertSameColor(test, "TdfToRgbMap", constants.TdfToRgbMap[tdfIndex],
			tcell.NewRGBColor(components[0], components[1], components[2]))
	}
}

/*
FuzzGetRGBComponentsMatchesTcell is a test which allows you to verify that constants.GetRGBComponents agrees with
tcell's Color.RGB for arbitrary 64-bit color values, including values with unrelated high bits set.

Example:

	go test -fuzz FuzzGetRGBComponentsMatchesTcell ./backend/tcellbackend/

	Expected inputs and outputs:
	    any uint64 v -> constants.GetRGBComponents(constants.ColorType(v)) == tcell.Color(v).RGB()
*/
func FuzzGetRGBComponentsMatchesTcell(fuzz *testing.F) {
	for _, seed := range []uint64{0, 1 << 32, (1 << 32) | 255, (1 << 32) | 256, 3 << 32, (3 << 32) | 0xabcdef,
		1 << 34, (1 << 34) | (1 << 32) | 7, ^uint64(0), (1 << 40) | (1 << 32) | 1} {
		fuzz.Add(seed)
	}
	fuzz.Fuzz(func(test *testing.T, value uint64) {
		assertSameComponents(test, constants.ColorType(value))
	})
}

/*
assertSameColor is a method which allows you to fail the test unless a constants color value equals a tcell color
value bit for bit.

Example:

	assertSameColor(test, "ColorValid", constants.ColorValid, tcell.ColorValid)
*/
func assertSameColor(test *testing.T, description string, obtainedColor constants.ColorType,
	expectedColor tcell.Color) {
	test.Helper()
	if uint64(obtainedColor) != uint64(expectedColor) {
		test.Errorf("%s: constants gave 0x%x, tcell gave 0x%x", description, uint64(obtainedColor),
			uint64(expectedColor))
	}
}

/*
assertSameComponents is a method which allows you to fail the test unless constants.GetRGBComponents returns the same
components as tcell's Color.RGB for the same value.

Example:

	assertSameComponents(test, constants.PaletteColor(1))
*/
func assertSameComponents(test *testing.T, color constants.ColorType) {
	test.Helper()
	obtainedRed, obtainedGreen, obtainedBlue := constants.GetRGBComponents(color)
	expectedRed, expectedGreen, expectedBlue := tcell.Color(color).RGB()
	if obtainedRed != expectedRed || obtainedGreen != expectedGreen || obtainedBlue != expectedBlue {
		test.Errorf("color 0x%x: constants gave (%d, %d, %d), tcell gave (%d, %d, %d)", uint64(color), obtainedRed,
			obtainedGreen, obtainedBlue, expectedRed, expectedGreen, expectedBlue)
	}
}
