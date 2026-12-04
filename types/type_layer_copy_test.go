package types

import (
	"reflect"
	"testing"
)

/*
newFilledLayerEntry is a constructor which allows you to create a layer entry of the given size whose cells hold
consecutive runes starting at firstCharacter, with some non-default fields set.

Example:

	layerEntry := newFilledLayerEntry("source", 4, 2, 'a')
*/
func newFilledLayerEntry(layerAlias string, width int, height int, firstCharacter rune) LayerEntryType {
	layerEntry := NewLayerEntry(layerAlias, "parent", width, height)
	layerEntry.LayerAlias = layerAlias
	layerEntry.ParentAlias = "parent"
	layerEntry.ScreenXLocation = 3
	layerEntry.ZOrder = 7
	layerEntry.IsParent = true
	character := firstCharacter
	for row := range layerEntry.CharacterMemory {
		for column := range layerEntry.CharacterMemory[row] {
			layerEntry.CharacterMemory[row][column].Character = character
			character++
		}
	}
	return layerEntry
}

/*
TestCopyFromMatchesNewLayerEntryCopy is a test which allows you to verify that CopyFrom gives the same result as
NewLayerEntry copying an existing entry, whatever the destination held before, and that the copy does not share
character memory with the source.

Example:

	Expected inputs and outputs:
	    source 4x2 "abcd"/"efgh" into an empty entry, a 6x3 entry, a 2x1 entry, and itself copied before
	        -> each result deep-equals NewLayerEntry("", "", 0, 0, &source)
	    changing a source cell afterwards -> the copy is unchanged
*/
func TestCopyFromMatchesNewLayerEntryCopy(test *testing.T) {
	source := newFilledLayerEntry("source", 4, 2, 'a')
	expected := NewLayerEntry("", "", 0, 0, &source)
	destinations := map[string]LayerEntryType{
		"empty":   {},
		"larger":  newFilledLayerEntry("larger", 6, 3, 'A'),
		"smaller": newFilledLayerEntry("smaller", 2, 1, 'Z'),
		"same":    NewLayerEntry("", "", 0, 0, &source),
	}
	for name, destination := range destinations {
		destination.CopyFrom(&source)
		if !reflect.DeepEqual(destination, expected) {
			test.Errorf("%s: CopyFrom gave %+v, expected %+v", name, destination, expected)
		}
		source.CharacterMemory[0][0].Character = '!'
		if destination.CharacterMemory[0][0].Character != 'a' {
			test.Errorf("%s: the copy shares character memory with the source", name)
		}
		source.CharacterMemory[0][0].Character = 'a'
	}
}

/*
TestCopyFromReusesRowsAndClearsShortRows is a test which allows you to verify that CopyFrom keeps the destination's
row storage when it is large enough, and leaves zero entries, not stale ones, where a source row is shorter than the
source's width.

Example:

	Expected inputs and outputs:
	    6x3 destination, 4x2 source -> row 0 of the result uses the destination's original row storage
	    source row 1 cut to 2 cells -> cells 2 and 3 of row 1 are zero entries
*/
func TestCopyFromReusesRowsAndClearsShortRows(test *testing.T) {
	destination := newFilledLayerEntry("destination", 6, 3, 'A')
	originalFirstRow := &destination.CharacterMemory[0][0]
	source := newFilledLayerEntry("source", 4, 2, 'a')
	source.CharacterMemory[1] = source.CharacterMemory[1][:2]
	destination.CopyFrom(&source)
	if &destination.CharacterMemory[0][0] != originalFirstRow {
		test.Errorf("CopyFrom allocated a new row instead of reusing the destination's")
	}
	if len(destination.CharacterMemory) != 2 || len(destination.CharacterMemory[1]) != 4 {
		test.Fatalf("the copy has %d rows of %d cells, expected 2 rows of 4", len(destination.CharacterMemory),
			len(destination.CharacterMemory[1]))
	}
	for column := 2; column < 4; column++ {
		if cell := destination.CharacterMemory[1][column]; !reflect.DeepEqual(cell, CharacterEntryType{}) {
			test.Errorf("cell (%d, 1) holds %+v, expected a zero entry", column, cell)
		}
	}
}
