package stringformat

import (
	"os"
	"strings"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

/*
maximumCellWidth is the widest a single rune can be in the consolizer cell model: a wide rune occupies its own cell
and one placeholder cell.
*/
const maximumCellWidth = 2

/*
init is a method which allows you to align this package's East Asian ambiguous-width setting with the one tcell uses
at render time. It repeats the assignment tcell makes in its own eastasian.go, so GetWidthOfRuneWhenPrinted stays
correct in builds and unit tests that never import tcell. In addition, the following should be noted:

  - The assignment is idempotent and identical to tcell's, so the order in which this init and tcell's init run
    does not matter.

  - The RUNEWIDTH_EASTASIAN environment variable is honoured exactly as tcell honours it: "1", "true" or "yes", in
    any letter case, make ambiguous-width runes two cells wide, and any other value or no value makes them one cell
    wide.

Example:

	// Called automatically by the Go runtime.
*/
func init() {
	eastAsianSetting := strings.ToLower(os.Getenv("RUNEWIDTH_EASTASIAN"))
	if eastAsianSetting == "1" || eastAsianSetting == "true" || eastAsianSetting == "yes" {
		uniseg.EastAsianAmbiguousWidth = 2
	} else {
		uniseg.EastAsianAmbiguousWidth = 1
	}
}

/*
GetWidthOfRuneWhenPrinted is a method which allows you to obtain the number of terminal cells a single rune occupies
when printed: 1 for a narrow rune and 2 for a wide rune such as a CJK ideograph, kana, hangul, a fullwidth form, or a
regional indicator. It is defined as the width tcell gives a cell holding only this rune, so the cells consolizer
lays out always match the cells tcell draws. tcell measures the rune with uniseg, and this method uses the same
uniseg function with the same East Asian setting. In addition, the following should be noted:

  - A rune that uniseg measures as zero wide, such as a combining mark or a control rune, returns 1, because tcell
    draws a cell that holds only such a rune as one cell wide.

  - The two runes that uniseg measures as wider than two cells, U+2E3A TWO-EM DASH (3) and U+2E3B THREE-EM DASH
    (4), return 2, the widest the consolizer cell model can represent. tcell still draws them over 3 and 4 cells,
    so text after them on the same row is shifted in a terminal.

  - Printable ASCII (0x20 through 0x7E) takes a fast path that returns 1 without calling uniseg.

  - The rune is encoded into a fixed-size buffer on the stack, so the method does not allocate.

Example:

	width := GetWidthOfRuneWhenPrinted('中')
	// width is 2.
*/
func GetWidthOfRuneWhenPrinted(character rune) int {
	if character >= 0x20 && character < 0x7f {
		return 1
	}
	var encodedRune [utf8.UTFMax]byte
	encodedLength := utf8.EncodeRune(encodedRune[:], character)
	_, _, width, _ := uniseg.FirstGraphemeCluster(encodedRune[:encodedLength], -1)
	if width < 1 {
		return 1
	}
	if width > maximumCellWidth {
		return maximumCellWidth
	}
	return width
}

/*
IsRuneZeroWidth is a method which allows you to find out whether a rune has no width of its own, such as a combining
mark, a zero-width space, or a control rune. Such runes are meant to modify or sit between other characters, so they
make poor stand-alone characters even though tcell draws a cell holding one as one cell wide, which is the width
GetWidthOfRuneWhenPrinted reports for them. Printable ASCII takes the same fast path as GetWidthOfRuneWhenPrinted
and never allocates.

Example:

	isZeroWidth := IsRuneZeroWidth('\u0301')
	// isZeroWidth is true.
*/
func IsRuneZeroWidth(character rune) bool {
	if character >= 0x20 && character < 0x7f {
		return false
	}
	var encodedRune [utf8.UTFMax]byte
	encodedLength := utf8.EncodeRune(encodedRune[:], character)
	_, _, width, _ := uniseg.FirstGraphemeCluster(encodedRune[:encodedLength], -1)
	return width == 0
}
