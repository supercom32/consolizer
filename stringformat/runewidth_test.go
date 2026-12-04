package stringformat

import (
	"os"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
)

/*
TestGetWidthOfRuneWhenPrintedClassification is a test which allows you to verify that GetWidthOfRuneWhenPrinted
reports the expected cell width for a representative set of runes: ASCII, CJK ideographs, kana, hangul, fullwidth
forms, narrow multibyte scripts, box drawing, block elements, and the runes whose width changed when tcell moved from
go-runewidth to uniseg. The expected widths assume the default setting, where ambiguous-width runes are one cell
wide, so the test is skipped when RUNEWIDTH_EASTASIAN is set; TestOracleMatchesTcellCellBufferEastAsian covers that
setting.

Example:

	Expected inputs and outputs:
	    'A' -> 1, ' ' -> 1, '中' -> 2, '漢' -> 2, 'あ' -> 2, 'カ' -> 2, '가' -> 2, 'Ａ' -> 2, U+3000 -> 2
	    'é' -> 1, 'Ж' -> 1, 'ก' -> 1, '─' -> 1, '█' -> 1, '❤' -> 1
	    U+0301 combining acute -> 1, U+200B zero-width space -> 1, U+0007 bell -> 1
	    U+1F1E6 regional indicator A -> 2, U+3030 wavy dash -> 1, U+302A tone mark -> 1
	    U+2E3A two-em dash -> 2 (tcell draws 3), U+2E3B three-em dash -> 2 (tcell draws 4)
*/
func TestGetWidthOfRuneWhenPrintedClassification(test *testing.T) {
	if os.Getenv("RUNEWIDTH_EASTASIAN") != "" {
		test.Skip("The expected widths assume the default ambiguous-width setting.")
	}
	tableOfCases := []struct {
		character     rune
		expectedWidth int
		description   string
	}{
		{'A', 1, "printable ASCII letter"},
		{' ', 1, "ASCII space"},
		{'中', 2, "CJK ideograph"},
		{'漢', 2, "CJK ideograph"},
		{'あ', 2, "hiragana"},
		{'カ', 2, "katakana"},
		{'가', 2, "hangul syllable"},
		{'Ａ', 2, "fullwidth Latin A"},
		{'　', 2, "ideographic space"},
		{'é', 1, "precomposed accented Latin"},
		{'Ж', 1, "Cyrillic"},
		{'ก', 1, "Thai"},
		{'─', 1, "box drawing"},
		{'█', 1, "block element"},
		{'❤', 1, "U+2764 heart"},
		{'́', 1, "combining mark, drawn by tcell as a one-cell cell"},
		{'​', 1, "zero-width space, drawn by tcell as a one-cell cell"},
		{'\u0007', 1, "control rune, drawn by tcell as a one-cell cell"},
		{'\U0001F1E6', 2, "regional indicator, wide under uniseg"},
		{'〰', 1, "wavy dash, narrow under uniseg"},
		{'〪', 1, "ideographic tone mark, zero width under uniseg"},
		{'⸺', 2, "two-em dash, clamped from 3 to the cell model maximum"},
		{'⸻', 2, "three-em dash, clamped from 4 to the cell model maximum"},
	}
	for _, currentCase := range tableOfCases {
		obtainedWidth := GetWidthOfRuneWhenPrinted(currentCase.character)
		assert.Equalf(test, currentCase.expectedWidth, obtainedWidth,
			"GetWidthOfRuneWhenPrinted(U+%04X) [%s] returned %d, expected %d.", currentCase.character,
			currentCase.description, obtainedWidth, currentCase.expectedWidth)
	}
}

/*
TestGetWidthOfRuneWhenPrintedAsciiFastPath is a test which allows you to verify that every printable ASCII rune from
0x20 through 0x7E has width 1 through the fast path, and that the control runes 0x00 through 0x1F and 0x7F, which
bypass the fast path, match the width tcell gives them.

Example:

	Expected inputs and outputs:
	    0x41 -> 1 (fast path)
	    0x07 -> the width tcell's CellBuffer reports for a cell holding 0x07, which is 1
*/
func TestGetWidthOfRuneWhenPrintedAsciiFastPath(test *testing.T) {
	for currentRune := rune(0x20); currentRune <= 0x7E; currentRune++ {
		assert.Equalf(test, 1, GetWidthOfRuneWhenPrinted(currentRune), "Printable ASCII rune 0x%02X should have width 1.",
			currentRune)
	}
	cellBuffer := newSingleCellBuffer()
	for currentRune := rune(0x00); currentRune <= 0x1F; currentRune++ {
		assert.Equalf(test, getTcellCellWidth(cellBuffer, currentRune), GetWidthOfRuneWhenPrinted(currentRune),
			"Control rune 0x%02X should match the width tcell draws.", currentRune)
	}
	assert.Equalf(test, getTcellCellWidth(cellBuffer, 0x7F), GetWidthOfRuneWhenPrinted(0x7F),
		"The 0x7F delete rune should match the width tcell draws.")
}

/*
TestOracleMatchesTcellCellBuffer is a test which allows you to verify that GetWidthOfRuneWhenPrinted agrees with tcell
for every Unicode code point. For each rune, the reference is the width tcell's own CellBuffer reports after the rune
is put into a cell, which is the width tcell draws, limited to the two cells the consolizer cell model supports.

Example:

	Expected inputs and outputs:
	    For every rune r from U+0000 to U+10FFFF:
	        GetWidthOfRuneWhenPrinted(r) == min(width tcell's CellBuffer reports for r, 2)
*/
func TestOracleMatchesTcellCellBuffer(test *testing.T) {
	assertOracleMatchesTcellForEveryRune(test)
}

/*
TestOracleMatchesTcellCellBufferEastAsian is a test which allows you to verify the same agreement as
TestOracleMatchesTcellCellBuffer with RUNEWIDTH_EASTASIAN=1, where ambiguous-width runes are two cells wide. Both tcell
and this package read that variable once at start-up, so the test is skipped unless the variable is already set.

Example:

	RUNEWIDTH_EASTASIAN=1 go test -run TestOracleMatchesTcellCellBufferEastAsian ./stringformat/

	Expected inputs and outputs:
	    For every rune r: GetWidthOfRuneWhenPrinted(r) == min(width tcell's CellBuffer reports for r, 2)
	    U+00A7 section sign -> 2
*/
func TestOracleMatchesTcellCellBufferEastAsian(test *testing.T) {
	if os.Getenv("RUNEWIDTH_EASTASIAN") != "1" {
		test.Skip("RUNEWIDTH_EASTASIAN is not set to 1; run this test in a dedicated invocation with that variable set.")
	}
	assert.Equal(test, 2, GetWidthOfRuneWhenPrinted('§'), "An ambiguous-width rune should be two cells wide.")
	assertOracleMatchesTcellForEveryRune(test)
}

/*
TestGetWidthOfRuneWhenPrintedDoesNotAllocate is a test which allows you to verify that measuring a rune does not
allocate, since layout code calls GetWidthOfRuneWhenPrinted for every rune it places.

Example:

	Expected inputs and outputs:
	    GetWidthOfRuneWhenPrinted('中'), 'A', U+0301 and U+1F1E6 -> 0 allocations per call
*/
func TestGetWidthOfRuneWhenPrintedDoesNotAllocate(test *testing.T) {
	for _, currentRune := range []rune{'中', 'A', '́', '\U0001F1E6'} {
		allocations := testing.AllocsPerRun(100, func() {
			GetWidthOfRuneWhenPrinted(currentRune)
		})
		assert.Zerof(test, allocations, "Measuring U+%04X should not allocate.", currentRune)
	}
}

/*
TestIsRuneZeroWidth is a test which allows you to verify that IsRuneZeroWidth identifies runes with no width of their
own, while every printable ASCII rune and ordinary narrow and wide runes are reported as having width.

Example:

	Expected inputs and outputs:
	    U+0301 combining acute -> true, U+200B zero-width space -> true, U+0007 bell -> true, U+302A tone mark -> true
	    'A' -> false, '_' -> false, '中' -> false, '─' -> false, U+1F1E6 regional indicator -> false
	    every rune from 0x20 through 0x7E -> false
*/
func TestIsRuneZeroWidth(test *testing.T) {
	for _, currentRune := range []rune{'\u0301', '\u200B', '\u0007', '\u302A'} {
		assert.Truef(test, IsRuneZeroWidth(currentRune), "U+%04X should have no width of its own.", currentRune)
	}
	for _, currentRune := range []rune{'A', '_', '中', '─', '\U0001F1E6'} {
		assert.Falsef(test, IsRuneZeroWidth(currentRune), "U+%04X should have a width of its own.", currentRune)
	}
	for currentRune := rune(0x20); currentRune <= 0x7E; currentRune++ {
		assert.Falsef(test, IsRuneZeroWidth(currentRune), "Printable ASCII rune 0x%02X should have a width.", currentRune)
	}
}

/*
TestPrintedWidthMixed is a test which allows you to verify that GetWidthOfRunesWhenPrinted, which is built on
GetWidthOfRuneWhenPrinted, sums mixed narrow and wide runes in columns rather than in rune count.

Example:

	Expected inputs and outputs:
	    GetWidthOfRunesWhenPrinted([]rune("a中b文")) -> 6
	    GetWidthOfRunesWhenPrinted([]rune("café")) -> 4
	    GetWidthOfRunesWhenPrinted([]rune("中文字五个")) -> 10
*/
func TestPrintedWidthMixed(test *testing.T) {
	assert.Equal(test, 6, GetWidthOfRunesWhenPrinted([]rune("a中b文")), "Mixed ASCII and CJK width should be counted in columns.")
	assert.Equal(test, 4, GetWidthOfRunesWhenPrinted([]rune("café")), "Accented Latin must not be double counted.")
	assert.Equal(test, 10, GetWidthOfRunesWhenPrinted([]rune("中文字五个")), "Five CJK ideographs occupy ten columns.")
}

/*
assertOracleMatchesTcellForEveryRune is a method which allows you to assert that GetWidthOfRuneWhenPrinted equals the
width tcell's CellBuffer reports, limited to two cells, for every Unicode code point. Failures are counted and only the
first few are reported, so a systematic mismatch produces a short, readable failure.

Example:

	assertOracleMatchesTcellForEveryRune(test)
*/
func assertOracleMatchesTcellForEveryRune(test *testing.T) {
	const maximumReportedMismatches = 20
	cellBuffer := newSingleCellBuffer()
	mismatchCount := 0
	for currentRune := rune(0); currentRune <= 0x10FFFF; currentRune++ {
		expectedWidth := min(getTcellCellWidth(cellBuffer, currentRune), maximumCellWidth)
		obtainedWidth := GetWidthOfRuneWhenPrinted(currentRune)
		if obtainedWidth == expectedWidth {
			continue
		}
		mismatchCount++
		if mismatchCount <= maximumReportedMismatches {
			test.Errorf("GetWidthOfRuneWhenPrinted(U+%04X) returned %d, but tcell draws it %d cells wide.", currentRune,
				obtainedWidth, expectedWidth)
		}
	}
	if mismatchCount > maximumReportedMismatches {
		test.Errorf("%d further runes disagree with tcell.", mismatchCount-maximumReportedMismatches)
	}
}

/*
newSingleCellBuffer is a constructor which allows you to create a tcell CellBuffer holding one cell row wide enough
for any rune, used as the reference for the width tcell draws.

Example:

	cellBuffer := newSingleCellBuffer()
*/
func newSingleCellBuffer() *tcell.CellBuffer {
	cellBuffer := &tcell.CellBuffer{}
	cellBuffer.Resize(8, 1)
	return cellBuffer
}

/*
getTcellCellWidth is a method which allows you to obtain the width tcell gives a cell that holds only the given rune.
The rune is put into the first cell of the buffer with Put, which is what tcell's screen does when consolizer calls
SetContent, and the width is read back from the buffer.

Example:

	width := getTcellCellWidth(cellBuffer, '中')
	// width is 2.
*/
func getTcellCellWidth(cellBuffer *tcell.CellBuffer, character rune) int {
	cellBuffer.Put(0, 0, string(character), tcell.StyleDefault)
	_, _, width := cellBuffer.Get(0, 0)
	return width
}
