package backend

import (
	"fmt"
	"image/color"

	"github.com/supercom32/consolizer/constants"
)

/*
PaletteSize is the number of entries in a color resolver's palette, the same as in the xterm 256-color palette.
*/
const PaletteSize = 256

/*
vgaPalette holds the 16 colors of the VGA text-mode palette, in ANSI order, used for palette indexes 0 to 15 by
default.
*/
var vgaPalette = [16]color.RGBA{
	{R: 0, G: 0, B: 0, A: 255},
	{R: 170, G: 0, B: 0, A: 255},
	{R: 0, G: 170, B: 0, A: 255},
	{R: 170, G: 85, B: 0, A: 255},
	{R: 0, G: 0, B: 170, A: 255},
	{R: 170, G: 0, B: 170, A: 255},
	{R: 0, G: 170, B: 170, A: 255},
	{R: 170, G: 170, B: 170, A: 255},
	{R: 85, G: 85, B: 85, A: 255},
	{R: 255, G: 85, B: 85, A: 255},
	{R: 85, G: 255, B: 85, A: 255},
	{R: 255, G: 255, B: 85, A: 255},
	{R: 85, G: 85, B: 255, A: 255},
	{R: 255, G: 85, B: 255, A: 255},
	{R: 85, G: 255, B: 255, A: 255},
	{R: 255, G: 255, B: 255, A: 255},
}

/*
DefaultForegroundColor is the color a new resolver gives ColorDefault in the foreground: the VGA light gray.
*/
var DefaultForegroundColor = color.RGBA{R: 170, G: 170, B: 170, A: 255}

/*
DefaultBackgroundColor is the color a new resolver gives ColorDefault in the background: black.
*/
var DefaultBackgroundColor = color.RGBA{R: 0, G: 0, B: 0, A: 255}

/*
ColorResolverType is a class which allows you to turn consolizer color values into the colors a graphics backend draws.
A terminal resolves palette indexes and the default colors itself; a graphics backend has to choose them, and this type
holds that choice. In addition, the following should be noted:

  - It is a value: copying it copies the palette, so a backend can keep its own copy that later changes to the
    original do not affect.

  - It is not safe to change while another goroutine resolves colors with it.
*/
type ColorResolverType struct {
	palette           [PaletteSize]color.RGBA
	defaultForeground color.RGBA
	defaultBackground color.RGBA
}

/*
NewColorResolver is a constructor which allows you to create a color resolver with the default palette and default
colors. Palette indexes 0 to 15 are the VGA text-mode colors, and 16 to 255 are the xterm 256-color palette's color cube
and gray ramp, the same values the terminal backend uses for them. ColorDefault resolves to DefaultForegroundColor or
DefaultBackgroundColor.

Example:

	resolver := backend.NewColorResolver()
*/
func NewColorResolver() ColorResolverType {
	var resolver ColorResolverType
	copy(resolver.palette[:], vgaPalette[:])
	for index := len(vgaPalette); index < PaletteSize; index++ {
		red, green, blue := constants.GetRGBComponents(constants.PaletteColor(index))
		resolver.palette[index] = color.RGBA{R: uint8(red), G: uint8(green), B: uint8(blue), A: 255}
	}
	resolver.defaultForeground = DefaultForegroundColor
	resolver.defaultBackground = DefaultBackgroundColor
	return resolver
}

/*
SetPaletteColor is a method which allows you to change the color a palette index resolves to. It returns an error when
the index is outside 0 to 255.

Example:

	if err := resolver.SetPaletteColor(1, color.RGBA{R: 205, A: 255}); err != nil {
		return err
	}
*/
func (shared *ColorResolverType) SetPaletteColor(index int, value color.RGBA) error {
	if index < 0 || index >= PaletteSize {
		return fmt.Errorf("the palette index %d is outside 0 to %d", index, PaletteSize-1)
	}
	shared.palette[index] = value
	return nil
}

/*
GetPaletteColor is a method which allows you to obtain the color a palette index resolves to. It returns an error when
the index is outside 0 to 255.

Example:

	red, err := resolver.GetPaletteColor(1)
*/
func (shared *ColorResolverType) GetPaletteColor(index int) (color.RGBA, error) {
	if index < 0 || index >= PaletteSize {
		return color.RGBA{}, fmt.Errorf("the palette index %d is outside 0 to %d", index, PaletteSize-1)
	}
	return shared.palette[index], nil
}

/*
SetDefaultColors is a method which allows you to change the colors ColorDefault resolves to in the foreground and in
the background.

Example:

	resolver.SetDefaultColors(color.RGBA{R: 255, G: 255, B: 255, A: 255}, color.RGBA{A: 255})
*/
func (shared *ColorResolverType) SetDefaultColors(foreground color.RGBA, background color.RGBA) {
	shared.defaultForeground = foreground
	shared.defaultBackground = background
}

/*
GetDefaultColors is a method which allows you to obtain the colors ColorDefault resolves to, the foreground first.

Example:

	foreground, background := resolver.GetDefaultColors()
*/
func (shared *ColorResolverType) GetDefaultColors() (color.RGBA, color.RGBA) {
	return shared.defaultForeground, shared.defaultBackground
}

/*
Resolve is a method which allows you to obtain the color to draw for a consolizer color value. An RGB color is used as
it is, a palette index goes through the palette, and every other value, including ColorDefault and special colors,
resolves to the default foreground or background color, chosen by isForeground. The result is always opaque unless
the palette or default color set for it is not.

Example:

	foreground := resolver.Resolve(attribute.ForegroundColor, true)
*/
func (shared *ColorResolverType) Resolve(value constants.ColorType, isForeground bool) color.RGBA {
	if value&constants.ColorValid != 0 && value&constants.ColorSpecial == 0 {
		if value&constants.ColorIsRGB != 0 {
			red, green, blue := constants.GetRGBComponents(value)
			return color.RGBA{R: uint8(red), G: uint8(green), B: uint8(blue), A: 255}
		}
		if paletteIndex := value &^ constants.ColorValid; paletteIndex < PaletteSize {
			return shared.palette[paletteIndex]
		}
	}
	if isForeground {
		return shared.defaultForeground
	}
	return shared.defaultBackground
}
