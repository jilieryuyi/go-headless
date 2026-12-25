package file

import (
	"testing"

	"github.com/go-sourcemap/sourcemap"
)

func TestPosition(t *testing.T) {
	const SRC = `line1
line2
line3`
	f := NewFile("", SRC, 0)

	tests := []struct {
		offset int
		line   int
		col    int
	}{
		{0, 1, 1},
		{2, 1, 3},
		{2, 1, 3},
		{6, 2, 1},
		{7, 2, 2},
		{12, 3, 1},
		{12, 3, 1},
		{13, 3, 2},
		{13, 3, 2},
		{16, 3, 5},
		{17, 3, 6},
	}

	for i, test := range tests {
		if p := f.Position(test.offset); p.Line != test.line || p.Column != test.col {
			t.Fatalf("%d. Line: %d, col: %d", i, p.Line, p.Column)
		}
	}
}


func TestPositionUsesUTF16CodeUnits(t *testing.T) {
	const src = "a界😀\tb"
	f := NewFile("unicode.js", src, 0)
	tests := []struct {
		offset int
		column int
	}{
		{0, 1},  // start of line
		{1, 2},  // after ASCII
		{4, 3},  // after a BMP character
		{8, 5},  // after a supplementary-plane character (two UTF-16 units)
		{9, 6},  // after a tab (one source column)
		{10, 7}, // after the final ASCII character
	}
	for _, test := range tests {
		if got := f.Position(test.offset).Column; got != test.column {
			t.Errorf("Position(%d).Column = %d, want %d", test.offset, got, test.column)
		}
	}
}


func TestPositionUsesUTF16ColumnsAcrossLineTerminators(t *testing.T) {
	const src = "a😀\r\nb界\nc\u2028d\u2029e"
	f := NewFile("lines.js", src, 0)
	tests := []struct {
		offset int
		line   int
		column int
	}{
		{0, 1, 1},   // first line start
		{5, 1, 4},   // after the supplementary character
		{7, 2, 1},   // after CRLF
		{8, 2, 2},   // before the BMP character
		{11, 2, 3},  // after the BMP character
		{12, 3, 1},  // after LF
		{16, 4, 1},  // after U+2028
		{20, 5, 1},  // after U+2029
	}
	for _, test := range tests {
		position := f.Position(test.offset)
		if position.Line != test.line || position.Column != test.column {
			t.Errorf("Position(%d) = %d:%d, want %d:%d",
				test.offset, position.Line, position.Column, test.line, test.column)
		}
	}
}


func TestPositionTranslatesSourceMapColumns(t *testing.T) {
	tests := []struct {
		name          string
		source        string
		offset        int
		mappings      string
		wantColumn    int
	}{
		{
			name:       "ASCII character",
			source:     "abz",
			offset:     1, // after ASCII: generated UTF-16 column 1 (zero-based)
			mappings:   "AAAA,CAAU,CAAU", // generated columns 1 and 2 distinguish zero-based lookup
			wantColumn: 11,
		},
		{
			name:       "BMP character",
			source:     "a界z",
			offset:     4, // after the BMP character: generated UTF-16 column 2 (zero-based)
			mappings:   "AAAA,EAAU,CAAU", // generated columns 1 and 2 distinguish zero-based lookup
			wantColumn: 11,
		},
		{
			name:       "supplementary character",
			source:     "a😀z",
			offset:     5, // after the supplementary character: generated UTF-16 column 3 (zero-based)
			mappings:   "AAAA,GAAU,CAAU", // generated columns 1 and 2 distinguish zero-based lookup
			wantColumn: 11,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mappingJSON := []byte(`{"version":3,"sources":["original.js"],"mappings":"` + test.mappings + `"}`)
			sourceMap, err := sourcemap.Parse("", mappingJSON)
			if err != nil {
				t.Fatalf("parse source map: %v", err)
			}
			file := NewFile("generated.js", test.source, 0)
			file.SetSourceMap(sourceMap)
			position := file.Position(test.offset)
			if position.Filename != "original.js" {
				t.Errorf("Position(%d).Filename = %q, want %q", test.offset, position.Filename, "original.js")
			}
			if position.Column != test.wantColumn {
				t.Errorf("Position(%d).Column = %d, want %d", test.offset, position.Column, test.wantColumn)
			}
		})
	}
}

func TestFileConcurrency(t *testing.T) {
	const SRC = `line1
line2
line3`
	f := NewFile("", SRC, 0)
	go func() {
		f.Position(12)
	}()
	f.Position(6)
}

func TestGetSourceFilename(t *testing.T) {
	tests := []struct {
		source, basename, result string
	}{
		{"test.js", "base.js", "test.js"},
		{"test.js", "../base.js", "../test.js"},
		{"test.js", "/somewhere/base.js", "/somewhere/test.js"},
		{"/test.js", "/somewhere/base.js", "/test.js"},
		{"/test.js", "file:///somewhere/base.js", "file:///test.js"},
		{"file:///test.js", "base.js", "file:///test.js"},
		{"file:///test.js", "/somwehere/base.js", "file:///test.js"},
		{"file:///test.js", "file:///somewhere/base.js", "file:///test.js"},
		{"../test.js", "/somewhere/else/base.js", "/somewhere/test.js"},
		{"../test.js", "file:///somewhere/else/base.js", "file:///somewhere/test.js"},
		{"../test.js", "https://example.com/somewhere/else/base.js", "https://example.com/somewhere/test.js"},
		{"\ntest.js", "base123.js", "test.js"},
		{"\rtest2.js\t\n  ", "base123.js", "test2.js"},
		{"z:/file.map", "a.js", "z:/file.map"},
		// TODO find something that won't parse
	}
	for _, test := range tests {
		resultURL := ResolveSourcemapURL(test.basename, test.source)
		result := resultURL.String()
		if result != test.result {
			t.Fatalf("source: %q, basename %q produced %q instead of %q", test.source, test.basename, result, test.result)
		}
	}
}


func TestPositionTranslatesSourceMapLines(t *testing.T) {
	mappingJSON := []byte(`{"version":3,"sources":["original.js"],"mappings":"AAAA;AAAC,GAAK"}`)
	sourceMap, err := sourcemap.Parse("", mappingJSON)
	if err != nil {
		t.Fatalf("parse source map: %v", err)
	}

	file := NewFile("generated.js", "a\n😀b", 0)
	file.SetSourceMap(sourceMap)

	position := file.Position(6)
	if position.Filename != "original.js" {
		t.Errorf("Position(6).Filename = %q, want %q", position.Filename, "original.js")
	}
	if position.Line != 2 {
		t.Errorf("Position(6).Line = %d, want 2", position.Line)
	}
	if position.Column != 6 {
		t.Errorf("Position(6).Column = %d, want 6", position.Column)
	}
}
