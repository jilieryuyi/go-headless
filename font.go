package goheadless

import (
	fontengine "github.com/jilieryuyi/go-headless/font"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf16"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/language"
)

// FontTable describes a table in a single-face SFNT font.
type FontTable = fontengine.Table

// ParseFontContainer accepts single-face TrueType and OpenType fonts.
// Collections and compressed web fonts are not supported.
func ParseFontContainer(data []byte) (*FontContainer, error) {
	tables, err := fontengine.ParseSFNTDirectory(data)
	if err != nil {
		return nil, err
	}
	return &FontContainer{data: append([]byte(nil), data...), tables: tables}, nil
}

// FontContainer owns a copy of a TrueType or OpenType SFNT container.
// Inspection validates the directory, not the contents of individual tables.
type FontContainer struct {
	data   []byte
	tables map[string]FontTable
}

// Table returns a copy so callers cannot mutate the stored font.
func (f *FontContainer) Table(tag string) ([]byte, bool) {
	if f == nil {
		return nil, false
	}
	t, ok := f.tables[tag]
	if !ok {
		return nil, false
	}
	start := uint64(t.Offset)
	length := uint64(t.Length)
	dataLength := uint64(len(f.data))
	// Validate the range without adding offset+length, which could overflow.
	// Malformed table directories must not panic callers that inspect tables.
	if start > dataLength || length > dataLength-start {
		return nil, false
	}
	return append([]byte(nil), f.data[int(start):int(start+length)]...), true
}

// FontNames contains the typographic family and subfamily names from the
// SFNT name table. Empty fields mean the corresponding name was not supplied.
type FontNames = fontengine.FontNames

// Names reads the font's family, subfamily, and PostScript names.
func (f *FontContainer) Names() (FontNames, error) {
	table, ok := f.Table("name")
	if !ok {
		return FontNames{}, nil
	}
	names, err := fontengine.ParseNames(table)
	if err != nil {
		return FontNames{}, errors.New(strings.Replace(err.Error(), "font:", "goheadless:", 1))
	}
	return names, nil
}


// Names reads typographic family/subfamily names (name IDs 16/17), falling
// back to legacy IDs 1/2, and the PostScript name (ID 6). It validates all
// table offsets before decoding.

