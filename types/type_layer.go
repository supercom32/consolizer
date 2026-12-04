package types

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/klauspost/compress/zstd"
	"github.com/supercom32/consolizer/constants"
	"github.com/supercom32/consolizer/stringformat"
	"github.com/supercom32/filesystem"
	"io"
	"os"
)

const (
	LayerMagicHeader = "CONS"
	layerVersion     = 1
)

const (
	flagFgTransparent = 1 << 0
	flagBgTransparent = 1 << 1
)

/*
LayerEntryType is a structure which represents a layer entry.
*/
type LayerEntryType struct {
	Width                int
	Height               int
	ScreenXLocation      int
	ScreenYLocation      int
	CursorXLocation      int
	CursorYLocation      int
	ZOrder               int
	AlphaValue           float32
	TransitionProgress   float32
	TransitionStyle      TransitionStyleEntryType
	TransparencyStrategy constants.TransparencyStrategy
	IsTopmost            bool
	IsFocusable          bool
	IsVisible            bool
	LayerAlias           string
	ParentAlias          string
	IsParent             bool
	DefaultAttribute     AttributeEntryType
	CharacterMemory      [][]CharacterEntryType
}

/*
MarshalJSON is a method which serializes the layer entry to JSON.

Example:

	jsonData, err := instance.MarshalJSON()
*/
func (shared LayerEntryType) MarshalJSON() ([]byte, error) {
	j, err := json.Marshal(struct {
		Width                int
		Height               int
		ScreenXLocation      int
		ScreenYLocation      int
		CursorXLocation      int
		CursorYLocation      int
		ZOrder               int
		AlphaValue           float32
		TransitionProgress   float32
		TransitionStyle      TransitionStyleEntryType
		TransparencyStrategy constants.TransparencyStrategy
		IsTopmost            bool
		IsFocusable          bool
		IsVisible            bool
		LayerAlias           string
		ParentAlias          string
		IsParent             bool
		DefaultAttribute     AttributeEntryType
		CharacterMemory      [][]CharacterEntryType
	}{
		Width:                shared.Width,
		Height:               shared.Height,
		ScreenXLocation:      shared.ScreenXLocation,
		ScreenYLocation:      shared.ScreenYLocation,
		CursorXLocation:      shared.CursorXLocation,
		CursorYLocation:      shared.CursorYLocation,
		ZOrder:               shared.ZOrder,
		AlphaValue:           shared.AlphaValue,
		TransparencyStrategy: shared.TransparencyStrategy,
		IsTopmost:            shared.IsTopmost,
		IsFocusable:          shared.IsFocusable,
		IsVisible:            shared.IsVisible,
		LayerAlias:           shared.LayerAlias,
		ParentAlias:          shared.ParentAlias,
		IsParent:             shared.IsParent,
		DefaultAttribute:     shared.DefaultAttribute,
		CharacterMemory:      shared.CharacterMemory,
	})
	if err != nil {
		return nil, err
	}
	return j, nil
}

/*
GetBasicAnsiString is a method which returns a basic ANSI string representation of the layer.

Example:

	ansiString := instance.GetBasicAnsiString()
*/
func (shared LayerEntryType) GetBasicAnsiString() string {
	var ansiString string
	var currentForegroundColor constants.ColorType
	var currentBackgroundColor constants.ColorType
	for currentRow := 0; currentRow < shared.Height; currentRow++ {
		for currentCharacter := 0; currentCharacter < shared.Width; currentCharacter++ {
			if shared.CharacterMemory[currentRow][currentCharacter].AttributeEntry.ForegroundColor != currentForegroundColor {
				ansiString += shared.GetAnsiForegroundColorString(shared.CharacterMemory[currentRow][currentCharacter].AttributeEntry.ForegroundColor)
				currentForegroundColor = shared.CharacterMemory[currentRow][currentCharacter].AttributeEntry.ForegroundColor
			}
			if shared.CharacterMemory[currentRow][currentCharacter].AttributeEntry.BackgroundColor != currentBackgroundColor {
				ansiString += shared.GetAnsiBackgroundColorString(shared.CharacterMemory[currentRow][currentCharacter].AttributeEntry.BackgroundColor)
				currentBackgroundColor = shared.CharacterMemory[currentRow][currentCharacter].AttributeEntry.BackgroundColor
			}
			if shared.CharacterMemory[currentRow][currentCharacter].Character == constants.NullRune {
				ansiString += " "
			} else {
				ansiString += string(shared.CharacterMemory[currentRow][currentCharacter].Character)
			}
		}
		ansiString += shared.GetAnsiForegroundColorString(constants.AnsiColorByIndex[constants.ColorBlack])
		ansiString += shared.GetAnsiBackgroundColorString(constants.AnsiColorByIndex[constants.ColorBlack])
		currentForegroundColor = constants.AnsiColorByIndex[constants.ColorBlack]
		currentBackgroundColor = constants.AnsiColorByIndex[constants.ColorBlack]
		ansiString += "\n"
	}
	return ansiString
}

/*
GetBasicAnsiStringAsBase64 is a method which returns a basic ANSI string representation of the layer as a base64 string.

Example:

	base64String := instance.GetBasicAnsiStringAsBase64()
*/
func (shared LayerEntryType) GetBasicAnsiStringAsBase64() string {
	ansiString := shared.GetBasicAnsiString()
	err := filesystem.WriteBytesToFile("/tmp/test_output/output.ans", []byte(ansiString), 0)
	if err != nil {
		panic(err)
	}
	return stringformat.GetStringAsBase64(ansiString)
}

/*
GetBasicAnsiStringAsBase642 is a method which returns a basic ANSI string representation of the layer as a base64 string.

Example:

	base64String := instance.GetBasicAnsiStringAsBase642()
*/
func (shared LayerEntryType) GetBasicAnsiStringAsBase642() string {
	ansiString := shared.GetBasicAnsiString()
	err := filesystem.WriteBytesToFile("/tmp/output.ans", []byte(ansiString), 0)
	if err != nil {
		panic(err)
	}
	return stringformat.GetStringAsBase64(ansiString)
}

/*
GetAnsiStringFromBase64 is a method which returns an ANSI string from a base64 string.

Example:

	ansiString := instance.GetAnsiStringFromBase64(base64String)
*/
func (shared LayerEntryType) GetAnsiStringFromBase64(base64String string) string {
	return stringformat.GetStringFromBase64(base64String)
}

/*
WriteAnsiStringFromBase64 is a method which decodes a base64 string to ANSI and writes it to the specified file. In
addition, the following should be noted:

- This is useful for comparing expected and actual values when tests fail.

Example:

	err := WriteAnsiStringFromBase64(base64String)
*/
func WriteAnsiStringFromBase64(base64String string) error {
	ansiString := stringformat.GetStringFromBase64(base64String)
	return filesystem.WriteBytesToFile("/tmp/test_output/expected.ans", []byte(ansiString), 0)
}

/*
GetAnsiForegroundColorString is a method which returns an ANSI foreground color string.

Example:

	ansiString := instance.GetAnsiForegroundColorString(color)
*/
func (shared LayerEntryType) GetAnsiForegroundColorString(color constants.ColorType) string {
	var ansiString string
	redIndex, greenIndex, blueIndex := shared.GetRGBColorComponents(color)
	ansiString = "\u001b[38;2;" + stringformat.GetIntAsString(redIndex) + ";" + stringformat.GetIntAsString(greenIndex) + ";" + stringformat.GetIntAsString(blueIndex) + "m"
	return ansiString
}

/*
GetAnsiBackgroundColorString is a method which returns an ANSI background color string.

Example:

	ansiString := instance.GetAnsiBackgroundColorString(color)
*/
func (shared LayerEntryType) GetAnsiBackgroundColorString(color constants.ColorType) string {
	var ansiString string
	redIndex, greenIndex, blueIndex := shared.GetRGBColorComponents(color)
	ansiString = "\u001b[48;2;" + stringformat.GetIntAsString(redIndex) + ";" + stringformat.GetIntAsString(greenIndex) + ";" + stringformat.GetIntAsString(blueIndex) + "m"
	return ansiString
}

/*
GetAnsiLocateString is a method which returns an ANSI string to locate the cursor at a specific position.

Example:

	ansiString := instance.GetAnsiLocateString(xLocation, yLocation)
*/
func (shared LayerEntryType) GetAnsiLocateString(xLocation int, yLocation int) string {
	var ansiString string
	ansiString += "\033[99999A"
	ansiString += "\033[99999D"
	if yLocation != 0 {
		ansiString += "\033[" + stringformat.GetIntAsString(yLocation) + "B"
	}
	if xLocation != 0 {
		ansiString += "\033[" + stringformat.GetIntAsString(xLocation) + "C"
	}
	return ansiString
}

/*
GetEntryAsJsonDump is a method which returns a JSON string representation of the layer entry.

Example:

	jsonString := instance.GetEntryAsJsonDump()
*/
func (shared LayerEntryType) GetEntryAsJsonDump() string {
	j, err := json.Marshal(shared)
	if err != nil {
		panic(err)
	}
	return string(j)
}

/*
GetRGBColorComponents is a method which returns the RGB color components of a given color.

Example:

	r, g, b := instance.GetRGBColorComponents(color)
*/
func (shared LayerEntryType) GetRGBColorComponents(color constants.ColorType) (int32, int32, int32) {
	return constants.GetRGBComponents(color)
}

/*
NewLayerEntry is a constructor which creates a new layer entry instance.

Example:

	layerEntry := NewLayerEntry(layerAlias, parentAlias, width, height, existingLayerEntry)
*/
func NewLayerEntry(layerAlias string, parentAlias string, width int, height int, existingLayerEntry ...*LayerEntryType) LayerEntryType {
	var layerEntry LayerEntryType
	if existingLayerEntry != nil {
		layerEntry.CopyFrom(existingLayerEntry[0])
	} else {
		layerEntry.Width = width
		layerEntry.Height = height
		layerEntry.IsVisible = true
		layerEntry.AlphaValue = 1.0
		layerEntry.TransitionProgress = 1.0
		layerEntry.TransitionStyle = NewTransitionStyleEntry()
		layerEntry.TransparencyStrategy = constants.TransparencyStrategyNone
		layerEntry.DefaultAttribute = NewAttributeEntry()
		for currentRow := 0; currentRow < height; currentRow++ {
			var characterObjectArray = make([]CharacterEntryType, width)
			for currentCharacter := 0; currentCharacter < width; currentCharacter++ {
				characterObjectArray[currentCharacter] = NewCharacterEntry()
				characterObjectArray[currentCharacter].LayerAlias = layerAlias
				characterObjectArray[currentCharacter].ParentAlias = parentAlias
			}
			layerEntry.CharacterMemory = append(layerEntry.CharacterMemory, characterObjectArray)
		}
	}
	return layerEntry
}

/*
CopyFrom is a method which allows you to make this layer entry an independent copy of another, exactly as
NewLayerEntry does when given an existing entry, while reusing this entry's character memory when it is large enough.
This lets a renderer that copies the same layers every frame avoid allocating new character memory each time. In
addition, the following should be noted:

  - Each row holds exactly the source's width. Where a source row is shorter, the rest of the row is left as zero
    entries, as a new copy would be.

  - The source must not share character memory with this entry.

Example:

	scratchLayerEntry.CopyFrom(&layerEntry)
*/
func (shared *LayerEntryType) CopyFrom(source *LayerEntryType) {
	reusableRows := shared.CharacterMemory
	*shared = LayerEntryType{}
	shared.Width = source.Width
	shared.Height = source.Height
	shared.LayerAlias = source.LayerAlias
	shared.ScreenXLocation = source.ScreenXLocation
	shared.ScreenYLocation = source.ScreenYLocation
	shared.CursorXLocation = source.CursorXLocation
	shared.CursorYLocation = source.CursorYLocation
	shared.ZOrder = source.ZOrder
	shared.AlphaValue = source.AlphaValue
	shared.TransitionProgress = source.TransitionProgress
	shared.TransitionStyle = source.TransitionStyle
	shared.TransparencyStrategy = source.TransparencyStrategy
	shared.IsVisible = source.IsVisible
	shared.IsTopmost = source.IsTopmost
	shared.IsFocusable = source.IsFocusable
	shared.ParentAlias = source.ParentAlias
	shared.IsParent = source.IsParent
	shared.DefaultAttribute = source.DefaultAttribute
	if source.Height <= 0 {
		return
	}
	characterMemory := reusableRows[:0]
	if cap(characterMemory) < source.Height {
		characterMemory = make([][]CharacterEntryType, 0, source.Height)
	}
	for currentRow := 0; currentRow < source.Height; currentRow++ {
		var row []CharacterEntryType
		if currentRow < len(reusableRows) && cap(reusableRows[currentRow]) >= source.Width {
			row = reusableRows[currentRow][:source.Width]
		} else {
			row = make([]CharacterEntryType, source.Width)
		}
		copiedCount := copy(row, source.CharacterMemory[currentRow])
		clear(row[copiedCount:])
		characterMemory = append(characterMemory, row)
	}
	shared.CharacterMemory = characterMemory
}

/*
InitializeCharacterMemory is a method which initializes the character memory for a layer.

Example:

	InitializeCharacterMemory(layerEntry)
*/
func InitializeCharacterMemory(layerEntry *LayerEntryType) {
	// This is used exclusively for clearing layer data.
	layerEntry.CharacterMemory = [][]CharacterEntryType{}
	for currentRow := 0; currentRow < layerEntry.Height; currentRow++ {
		var characterObjectArray = make([]CharacterEntryType, layerEntry.Width)
		for currentCharacter := 0; currentCharacter < layerEntry.Width; currentCharacter++ {
			characterObjectArray[currentCharacter] = NewCharacterEntry()
			characterObjectArray[currentCharacter].LayerAlias = layerEntry.LayerAlias
			characterObjectArray[currentCharacter].ParentAlias = layerEntry.ParentAlias
		}
		layerEntry.CharacterMemory = append(layerEntry.CharacterMemory, characterObjectArray)
	}
}

/*
SaveLayer is a method which writes the layer to a file with zstd compression.

Example:

	err := instance.SaveLayer(path)
*/
func (shared *LayerEntryType) SaveLayer(path string) error {
	// Open file
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Create zstd writer
	zstdWriter, err := zstd.NewWriter(file)
	if err != nil {
		return fmt.Errorf("failed to create zstd writer: %w", err)
	}
	defer zstdWriter.Close()

	// Buffered writer
	writer := bufio.NewWriter(zstdWriter)

	// --- Header ---
	if _, err := writer.Write([]byte(LayerMagicHeader)); err != nil {
		return fmt.Errorf("failed to write magic header: %w", err)
	}
	if err := binary.Write(writer, binary.LittleEndian, uint16(layerVersion)); err != nil {
		return fmt.Errorf("failed to write version: %w", err)
	}

	height := uint16(len(shared.CharacterMemory))
	var width uint16
	if height > 0 {
		width = uint16(len(shared.CharacterMemory[0]))
	}
	if err := binary.Write(writer, binary.LittleEndian, width); err != nil {
		return fmt.Errorf("failed to write width: %w", err)
	}
	if err := binary.Write(writer, binary.LittleEndian, height); err != nil {
		return fmt.Errorf("failed to write height: %w", err)
	}
	if err := binary.Write(writer, binary.LittleEndian, shared.AlphaValue); err != nil {
		return fmt.Errorf("failed to write alpha value: %w", err)
	}
	if err := binary.Write(writer, binary.LittleEndian, shared.TransitionProgress); err != nil {
		return fmt.Errorf("failed to write transition progress: %w", err)
	}
	if err := binary.Write(writer, binary.LittleEndian, int32(shared.TransitionStyle.TransitionType)); err != nil {
		return fmt.Errorf("failed to write transition type: %w", err)
	}
	if err := binary.Write(writer, binary.LittleEndian, int32(shared.TransitionStyle.Direction)); err != nil {
		return fmt.Errorf("failed to write transition direction: %w", err)
	}
	if err := binary.Write(writer, binary.LittleEndian, shared.TransitionStyle.SoftEdgeWidth); err != nil {
		return fmt.Errorf("failed to write transition soft edge: %w", err)
	}
	if err := binary.Write(writer, binary.LittleEndian, int32(shared.TransparencyStrategy)); err != nil {
		return fmt.Errorf("failed to write transparency strategy: %w", err)
	}

	// --- Layer Data ---
	for y := 0; y < int(height); y++ {
		for x := 0; x < int(width); x++ {
			entry := shared.CharacterMemory[y][x]

			// Rune
			if err := binary.Write(writer, binary.LittleEndian, int32(entry.Character)); err != nil {
				return fmt.Errorf("failed to write character at (%d,%d): %w", x, y, err)
			}

			// Colors (write full uint64 exactly)
			if err := binary.Write(writer, binary.LittleEndian, entry.AttributeEntry.ForegroundColor); err != nil {
				return fmt.Errorf("failed to write foreground color at (%d,%d): %w", x, y, err)
			}
			if err := binary.Write(writer, binary.LittleEndian, entry.AttributeEntry.BackgroundColor); err != nil {
				return fmt.Errorf("failed to write background color at (%d,%d): %w", x, y, err)
			}

			// Flags
			var flags byte
			if entry.AttributeEntry.IsForegroundTransparent {
				flags |= flagFgTransparent
			}
			if entry.AttributeEntry.IsBackgroundTransparent {
				flags |= flagBgTransparent
			}
			if err := writer.WriteByte(flags); err != nil {
				return fmt.Errorf("failed to write flags at (%d,%d): %w", x, y, err)
			}
		}
	}

	// Flush before closing zstd
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush writer: %w", err)
	}

	return nil
}

/*
LoadLayer is a method which reads a layer from a file.

Example:

	err := instance.LoadLayer(path)
*/
func (shared *LayerEntryType) LoadLayer(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}
	return shared.LoadLayerFromBytes(data)
}

/*
LoadLayerFromBytes is a method which reads a layer from a byte slice.

Example:

	err := instance.LoadLayerFromBytes(data)
*/
func (shared *LayerEntryType) LoadLayerFromBytes(data []byte) error {
	reader := bytes.NewReader(data)

	// Create zstd reader
	zstdReader, err := zstd.NewReader(reader)
	if err != nil {
		return fmt.Errorf("failed to create zstd reader: %w", err)
	}
	defer zstdReader.Close()

	buffReader := bufio.NewReader(zstdReader)

	// --- Header ---
	magicHeader := make([]byte, len(LayerMagicHeader))
	if _, err := io.ReadFull(buffReader, magicHeader); err != nil {
		return fmt.Errorf("failed to read magic header: %w", err)
	}
	if string(magicHeader) != LayerMagicHeader {
		return fmt.Errorf("not a valid layer file")
	}

	var fileVersion uint16
	if err := binary.Read(buffReader, binary.LittleEndian, &fileVersion); err != nil {
		return fmt.Errorf("failed to read version: %w", err)
	}
	if fileVersion != layerVersion {
		return fmt.Errorf("unsupported version %d", fileVersion)
	}

	var width, height uint16
	if err := binary.Read(buffReader, binary.LittleEndian, &width); err != nil {
		return fmt.Errorf("failed to read width: %w", err)
	}
	if err := binary.Read(buffReader, binary.LittleEndian, &height); err != nil {
		return fmt.Errorf("failed to read height: %w", err)
	}

	if err := binary.Read(buffReader, binary.LittleEndian, &shared.AlphaValue); err != nil {
		return fmt.Errorf("failed to read alpha value: %w", err)
	}

	if err := binary.Read(buffReader, binary.LittleEndian, &shared.TransitionProgress); err != nil {
		return fmt.Errorf("failed to read transition progress: %w", err)
	}
	var transType, transDir int32
	if err := binary.Read(buffReader, binary.LittleEndian, &transType); err != nil {
		return fmt.Errorf("failed to read transition type: %w", err)
	}
	if err := binary.Read(buffReader, binary.LittleEndian, &transDir); err != nil {
		return fmt.Errorf("failed to read transition direction: %w", err)
	}
	var softEdge float32
	if err := binary.Read(buffReader, binary.LittleEndian, &softEdge); err != nil {
		return fmt.Errorf("failed to read transition soft edge: %w", err)
	}
	shared.TransitionStyle = TransitionStyleEntryType{
		TransitionType: constants.TransitionType(transType),
		Direction:      constants.TransitionDirection(transDir),
		SoftEdgeWidth:  softEdge,
	}

	var strategy int32
	if err := binary.Read(buffReader, binary.LittleEndian, &strategy); err != nil {
		return fmt.Errorf("failed to read transparency strategy: %w", err)
	}
	shared.TransparencyStrategy = constants.TransparencyStrategy(strategy)

	shared.Width = int(width)
	shared.Height = int(height)
	characterMemory := make([][]CharacterEntryType, height)

	// --- Layer Data ---
	for y := 0; y < int(height); y++ {
		characterMemory[y] = make([]CharacterEntryType, width)
		for x := 0; x < int(width); x++ {
			var char int32
			if err := binary.Read(buffReader, binary.LittleEndian, &char); err != nil {
				return fmt.Errorf("failed to read character at (%d,%d): %w", x, y, err)
			}

			var fgColor, bgColor uint64
			if err := binary.Read(buffReader, binary.LittleEndian, &fgColor); err != nil {
				return fmt.Errorf("failed to read foreground color at (%d,%d): %w", x, y, err)
			}
			if err := binary.Read(buffReader, binary.LittleEndian, &bgColor); err != nil {
				return fmt.Errorf("failed to read background color at (%d,%d): %w", x, y, err)
			}

			flags, err := buffReader.ReadByte()
			if err != nil {
				return fmt.Errorf("failed to read flags at (%d,%d): %w", x, y, err)
			}

			attributeEntry := NewAttributeEntry()
			attributeEntry.ForegroundColor = constants.ColorType(fgColor)
			attributeEntry.BackgroundColor = constants.ColorType(bgColor)
			attributeEntry.IsForegroundTransparent = flags&flagFgTransparent != 0
			attributeEntry.IsBackgroundTransparent = flags&flagBgTransparent != 0
			characterMemory[y][x] = CharacterEntryType{
				Character:      char,
				AttributeEntry: attributeEntry,
			}
		}
	}

	shared.CharacterMemory = characterMemory
	return nil
}
