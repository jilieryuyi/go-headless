package font

import (
	"encoding/binary"
	"testing"
)

func TestParseSFNTDirectory(t *testing.T) {
	data := make([]byte, 12+16+4)
	copy(data[:4], []byte{0, 1, 0, 0})
	binary.BigEndian.PutUint16(data[4:6], 1)
	copy(data[12:16], "head")
	binary.BigEndian.PutUint32(data[20:24], 28)
	binary.BigEndian.PutUint32(data[24:28], 4)

	tables, err := ParseSFNTDirectory(data)
	if err != nil {
		t.Fatalf("ParseSFNTDirectory() error = %v", err)
	}
	if got, want := tables["head"], (Table{Offset: 28, Length: 4}); got != want {
		t.Fatalf("head table = %#v, want %#v", got, want)
	}
}

func TestParseSFNTDirectoryRejectsOverlappingTables(t *testing.T) {
	data := make([]byte, 12+2*16+12)
	copy(data[:4], []byte{0, 1, 0, 0})
	binary.BigEndian.PutUint16(data[4:6], 2)
	copy(data[12:16], "head")
	binary.BigEndian.PutUint32(data[20:24], 44)
	binary.BigEndian.PutUint32(data[24:28], 8)
	copy(data[28:32], "maxp")
	binary.BigEndian.PutUint32(data[36:40], 48)
	binary.BigEndian.PutUint32(data[40:44], 8)

	if _, err := ParseSFNTDirectory(data); err == nil {
		t.Fatal("ParseSFNTDirectory() accepted overlapping tables")
	}
}

func TestParseVerticalOrigin(t *testing.T) {
	table := make([]byte, 12)
	binary.BigEndian.PutUint16(table[0:2], 1)
	binary.BigEndian.PutUint16(table[2:4], 0)
	binary.BigEndian.PutUint16(table[4:6], 0xff9c)
	binary.BigEndian.PutUint16(table[6:8], 1)
	binary.BigEndian.PutUint16(table[8:10], 2)
	binary.BigEndian.PutUint16(table[10:12], 750)

	if got, err := ParseVerticalOrigin(table, 1, 4); err != nil || got != -100 {
		t.Fatalf("default origin = %d, %v; want -100, nil", got, err)
	}
	if got, err := ParseVerticalOrigin(table, 2, 4); err != nil || got != 750 {
		t.Fatalf("glyph origin = %d, %v; want 750, nil", got, err)
	}
}

func TestParseVerticalOriginRejectsUnsortedRecords(t *testing.T) {
	table := make([]byte, 16)
	binary.BigEndian.PutUint16(table[0:2], 1)
	binary.BigEndian.PutUint16(table[6:8], 2)
	binary.BigEndian.PutUint16(table[8:10], 3)
	binary.BigEndian.PutUint16(table[12:14], 2)
	if _, err := ParseVerticalOrigin(table, 2, 4); err == nil {
		t.Fatal("ParseVerticalOrigin() accepted unsorted glyph records")
	}
}


func TestGlyphHorizontalMetrics(t *testing.T) {
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:36], 1)
	hmtx := make([]byte, 6)
	binary.BigEndian.PutUint16(hmtx[0:2], 600)
	binary.BigEndian.PutUint16(hmtx[2:4], 25)
	binary.BigEndian.PutUint16(hmtx[4:6], 40)

	advance, bearing, err := GlyphHorizontalMetrics(hhea, hmtx, 0, 2)
	if err != nil || advance != 600 || bearing != 25 {
		t.Fatalf("first glyph metrics = %d, %d, %v; want 600, 25, nil", advance, bearing, err)
	}
	advance, bearing, err = GlyphHorizontalMetrics(hhea, hmtx, 1, 2)
	if err != nil || advance != 600 || bearing != 40 {
		t.Fatalf("last glyph metrics = %d, %d, %v; want 600, 40, nil", advance, bearing, err)
	}
}

func TestGlyphHorizontalMetricsRejectsInvalidTables(t *testing.T) {
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:36], 1)
	if _, _, err := GlyphHorizontalMetrics(hhea, []byte{0, 1, 0, 2}, 0, 1); err == nil {
		t.Fatal("GlyphHorizontalMetrics() accepted truncated hmtx")
	}
	hhea[24] = 1
	if _, _, err := GlyphHorizontalMetrics(hhea, make([]byte, 4), 0, 1); err == nil {
		t.Fatal("GlyphHorizontalMetrics() accepted non-zero reserved hhea field")
	}
}
