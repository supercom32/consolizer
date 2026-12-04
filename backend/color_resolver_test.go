package backend

import (
	"image/color"
	"testing"

	"github.com/supercom32/consolizer/constants"
)

/*
TestColorResolverDefaultPalette is a test which allows you to verify the default palette: the VGA colors for indexes 0
to 15 and the xterm palette for 16 to 255, all opaque.

Example:

	Expected inputs and outputs:
	    index 1 -> {170, 0, 0, 255}; index 7 -> {170, 170, 170, 255}; index 15 -> {255, 255, 255, 255}
	    index 16 -> {0, 0, 0, 255}; index 196 -> {255, 0, 0, 255}; index 255 -> {238, 238, 238, 255}
	    every index 16 to 255 -> constants.GetRGBComponents(constants.PaletteColor(index)), with alpha 255
*/
func TestColorResolverDefaultPalette(test *testing.T) {
	resolver := NewColorResolver()
	expectedColors := map[int]color.RGBA{
		1:   {R: 170, A: 255},
		7:   {R: 170, G: 170, B: 170, A: 255},
		15:  {R: 255, G: 255, B: 255, A: 255},
		16:  {A: 255},
		196: {R: 255, A: 255},
		255: {R: 238, G: 238, B: 238, A: 255},
	}
	for index, expectedColor := range expectedColors {
		if obtainedColor := resolver.Resolve(constants.PaletteColor(index), true); obtainedColor != expectedColor {
			test.Errorf("palette index %d resolved to %v, expected %v", index, obtainedColor, expectedColor)
		}
	}
	for index := 16; index < PaletteSize; index++ {
		red, green, blue := constants.GetRGBComponents(constants.PaletteColor(index))
		expectedColor := color.RGBA{R: uint8(red), G: uint8(green), B: uint8(blue), A: 255}
		if obtainedColor, _ := resolver.GetPaletteColor(index); obtainedColor != expectedColor {
			test.Errorf("palette index %d is %v, expected the xterm value %v", index, obtainedColor, expectedColor)
		}
	}
}

/*
TestColorResolverResolvesEveryKindOfValue is a test which allows you to verify how each kind of color value resolves:
RGB as it is, palette indexes through the palette, and ColorDefault, special colors, invalid values, and indexes past
255 to the default foreground or background color.

Example:

	Expected inputs and outputs:
	    NewRGBColor(1, 2, 3), either side -> {1, 2, 3, 255}
	    PaletteColor(4), either side -> {0, 0, 170, 255}
	    ColorDefault, ColorValid|ColorSpecial, 7 (no ColorValid), PaletteColor(256) -> foreground {170, 170, 170, 255},
	        background {0, 0, 0, 255}
*/
func TestColorResolverResolvesEveryKindOfValue(test *testing.T) {
	resolver := NewColorResolver()
	for _, isForeground := range []bool{true, false} {
		if obtainedColor := resolver.Resolve(constants.NewRGBColor(1, 2, 3), isForeground); obtainedColor !=
			(color.RGBA{R: 1, G: 2, B: 3, A: 255}) {
			test.Errorf("an RGB color resolved to %v", obtainedColor)
		}
		if obtainedColor := resolver.Resolve(constants.PaletteColor(4), isForeground); obtainedColor !=
			(color.RGBA{B: 170, A: 255}) {
			test.Errorf("palette index 4 resolved to %v", obtainedColor)
		}
		expectedDefault := DefaultBackgroundColor
		if isForeground {
			expectedDefault = DefaultForegroundColor
		}
		for _, value := range []constants.ColorType{constants.ColorDefault, constants.ColorValid | constants.ColorSpecial,
			7, constants.PaletteColor(256)} {
			if obtainedColor := resolver.Resolve(value, isForeground); obtainedColor != expectedDefault {
				test.Errorf("value %#x (foreground %t) resolved to %v, expected the default %v", uint64(value),
					isForeground, obtainedColor, expectedDefault)
			}
		}
	}
}

/*
TestColorResolverCanBeConfigured is a test which allows you to verify that palette entries and default colors can be
changed, that invalid indexes are rejected, and that a copy of a resolver is not affected by later changes.

Example:

	Expected inputs and outputs:
	    SetPaletteColor(1, {1, 1, 1, 255}) -> PaletteColor(1) resolves to {1, 1, 1, 255}; a copy taken before still
	        resolves it to {170, 0, 0, 255}
	    SetPaletteColor(-1, ...) and SetPaletteColor(256, ...) -> errors; GetPaletteColor(256) -> an error
	    SetDefaultColors({9, 9, 9, 255}, {8, 8, 8, 128}) -> ColorDefault resolves to those, and GetDefaultColors
	        returns them
*/
func TestColorResolverCanBeConfigured(test *testing.T) {
	resolver := NewColorResolver()
	copiedResolver := resolver
	if err := resolver.SetPaletteColor(1, color.RGBA{R: 1, G: 1, B: 1, A: 255}); err != nil {
		test.Fatalf("SetPaletteColor failed: %v", err)
	}
	if obtainedColor := resolver.Resolve(constants.PaletteColor(1), true); obtainedColor !=
		(color.RGBA{R: 1, G: 1, B: 1, A: 255}) {
		test.Errorf("after SetPaletteColor, index 1 resolved to %v", obtainedColor)
	}
	if obtainedColor := copiedResolver.Resolve(constants.PaletteColor(1), true); obtainedColor !=
		(color.RGBA{R: 170, A: 255}) {
		test.Errorf("a copy taken earlier changed: index 1 resolved to %v", obtainedColor)
	}
	for _, index := range []int{-1, PaletteSize} {
		if err := resolver.SetPaletteColor(index, color.RGBA{}); err == nil {
			test.Errorf("SetPaletteColor(%d) should return an error", index)
		}
		if _, err := resolver.GetPaletteColor(index); err == nil {
			test.Errorf("GetPaletteColor(%d) should return an error", index)
		}
	}
	foreground, background := color.RGBA{R: 9, G: 9, B: 9, A: 255}, color.RGBA{R: 8, G: 8, B: 8, A: 128}
	resolver.SetDefaultColors(foreground, background)
	if obtainedForeground, obtainedBackground := resolver.GetDefaultColors(); obtainedForeground != foreground ||
		obtainedBackground != background {
		test.Errorf("GetDefaultColors returned %v and %v", obtainedForeground, obtainedBackground)
	}
	if resolver.Resolve(constants.ColorDefault, true) != foreground ||
		resolver.Resolve(constants.ColorDefault, false) != background {
		test.Errorf("ColorDefault does not resolve to the configured default colors")
	}
}
