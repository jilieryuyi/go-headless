package goheadless

import (
	"encoding/binary"
	"math"
	"reflect"
	"strings"
	"testing"
)

// TestSFNTShaperAppliesGSUBMarkAttachmentTypeFromGDEF exercises the
// MarkAttachmentType lookup flag through the parsed GSUB/GDEF table path.
func TestSFNTShaperAppliesGSUBMarkAttachmentTypeFromGDEF(t *testing.T) {
	// Minimal GSUB 1.0 table: ContextSubst format 3 matches glyphs 0 and 1,
	// then invokes a nested SingleSubst that changes glyph 1 to glyph 4.
	gsub := make([]byte, 110)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	binary.BigEndian.PutUint16(gsub[4:], 10)
	binary.BigEndian.PutUint16(gsub[6:], 30)
	binary.BigEndian.PutUint16(gsub[8:], 44)
	binary.BigEndian.PutUint16(gsub[10:], 1)
	copy(gsub[12:16], "DFLT")
	binary.BigEndian.PutUint16(gsub[16:], 8)
	binary.BigEndian.PutUint16(gsub[18:], 4)
	binary.BigEndian.PutUint16(gsub[24:], 0xffff)
	binary.BigEndian.PutUint16(gsub[26:], 1)
	binary.BigEndian.PutUint16(gsub[30:], 1)
	copy(gsub[32:36], "rlig")
	binary.BigEndian.PutUint16(gsub[36:], 8)
	binary.BigEndian.PutUint16(gsub[40:], 1)
	binary.BigEndian.PutUint16(gsub[44:], 2)
	binary.BigEndian.PutUint16(gsub[46:], 6)
	binary.BigEndian.PutUint16(gsub[48:], 40)
	binary.BigEndian.PutUint16(gsub[50:], 5)
	binary.BigEndian.PutUint16(gsub[52:], 0x0100) // MarkAttachmentType = 1.
	binary.BigEndian.PutUint16(gsub[54:], 1)
	binary.BigEndian.PutUint16(gsub[56:], 8)
	binary.BigEndian.PutUint16(gsub[58:], 3)
	binary.BigEndian.PutUint16(gsub[60:], 2)
	binary.BigEndian.PutUint16(gsub[62:], 1)
	binary.BigEndian.PutUint16(gsub[64:], 14)
	binary.BigEndian.PutUint16(gsub[66:], 20)
	binary.BigEndian.PutUint16(gsub[68:], 1)
	binary.BigEndian.PutUint16(gsub[70:], 1)
	binary.BigEndian.PutUint16(gsub[72:], 1)
	binary.BigEndian.PutUint16(gsub[74:], 1)
	binary.BigEndian.PutUint16(gsub[76:], 0)
	binary.BigEndian.PutUint16(gsub[78:], 1)
	binary.BigEndian.PutUint16(gsub[80:], 1)
	binary.BigEndian.PutUint16(gsub[82:], 1)
	binary.BigEndian.PutUint16(gsub[84:], 1)
	binary.BigEndian.PutUint16(gsub[86:], 0)
	binary.BigEndian.PutUint16(gsub[88:], 1)
	binary.BigEndian.PutUint16(gsub[90:], 8)
	binary.BigEndian.PutUint16(gsub[92:], 2)
	binary.BigEndian.PutUint16(gsub[94:], 8)
	binary.BigEndian.PutUint16(gsub[96:], 1)
	binary.BigEndian.PutUint16(gsub[98:], 4)
	binary.BigEndian.PutUint16(gsub[100:], 1)
	binary.BigEndian.PutUint16(gsub[102:], 1)
	binary.BigEndian.PutUint16(gsub[104:], 1)

	// GDEF 1.0: glyph 2 is a mark with attachment class 2, so lookup
	// attachment type 1 must skip it. Glyph 3 has attachment class 1.
	gdef := make([]byte, 44)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	binary.BigEndian.PutUint16(gdef[4:], 12)  // GlyphClassDef.
	binary.BigEndian.PutUint16(gdef[10:], 28) // MarkAttachClassDef.
	binary.BigEndian.PutUint16(gdef[12:], 2)
	binary.BigEndian.PutUint16(gdef[14:], 2)
	binary.BigEndian.PutUint16(gdef[16:], 0)
	binary.BigEndian.PutUint16(gdef[18:], 1)
	binary.BigEndian.PutUint16(gdef[20:], 1)
	binary.BigEndian.PutUint16(gdef[22:], 2)
	binary.BigEndian.PutUint16(gdef[24:], 2)
	binary.BigEndian.PutUint16(gdef[26:], 3)
	binary.BigEndian.PutUint16(gdef[28:], 2)
	binary.BigEndian.PutUint16(gdef[30:], 2)
	binary.BigEndian.PutUint16(gdef[32:], 2)
	binary.BigEndian.PutUint16(gdef[34:], 2)
	binary.BigEndian.PutUint16(gdef[36:], 2)
	binary.BigEndian.PutUint16(gdef[38:], 3)
	binary.BigEndian.PutUint16(gdef[40:], 3)
	binary.BigEndian.PutUint16(gdef[42:], 1)

	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:], 5)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 5)
	hmtx := make([]byte, 20)
	for i := 0; i < 5; i++ {
		binary.BigEndian.PutUint16(hmtx[i*4:], 500)
	}

	data := make([]byte, 0, len(gsub)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "other-attachment-mark", HasGlyph: true},
		{GlyphID: 1, Text: "b", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: &FontContainer{data: data, tables: tables}}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GSUB MarkAttachmentType with parsed GDEF: %v", err)
	}
	if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 0 ||
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "other-attachment-mark" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("GDEF MarkAttachmentType result = %#v, want [0 2 4] with filtered mark preserved", shaped.Clusters)
	}
}

// TestSFNTShaperAppliesGSUBChainContextMarkAttachmentTypeFromGDEF exercises
// MarkAttachmentType on a real parsed ChainContextSubst Lookup.
func TestSFNTShaperAppliesGSUBChainContextMarkAttachmentTypeFromGDEF(t *testing.T) {
	// Two GSUB lookups: ChainContextSubst format 3 matches glyphs 0 and 1
	// across an ignored mark, then invokes SingleSubst on the second input.
	gsub := make([]byte, 110)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	binary.BigEndian.PutUint16(gsub[4:], 10)
	binary.BigEndian.PutUint16(gsub[6:], 30)
	binary.BigEndian.PutUint16(gsub[8:], 44)
	binary.BigEndian.PutUint16(gsub[10:], 1)
	copy(gsub[12:16], "DFLT")
	binary.BigEndian.PutUint16(gsub[16:], 8)
	binary.BigEndian.PutUint16(gsub[18:], 4)
	binary.BigEndian.PutUint16(gsub[24:], 0xffff)
	binary.BigEndian.PutUint16(gsub[26:], 1)
	binary.BigEndian.PutUint16(gsub[30:], 1)
	copy(gsub[32:36], "rlig")
	binary.BigEndian.PutUint16(gsub[36:], 8)
	binary.BigEndian.PutUint16(gsub[40:], 1)
	binary.BigEndian.PutUint16(gsub[44:], 2)
	binary.BigEndian.PutUint16(gsub[46:], 6)
	binary.BigEndian.PutUint16(gsub[48:], 44)
	binary.BigEndian.PutUint16(gsub[50:], 6)      // ChainContextSubst.
	binary.BigEndian.PutUint16(gsub[52:], 0x0100) // MarkAttachmentType = 1.
	binary.BigEndian.PutUint16(gsub[54:], 1)
	binary.BigEndian.PutUint16(gsub[56:], 8)
	binary.BigEndian.PutUint16(gsub[58:], 3) // ChainContextSubst format 3.
	binary.BigEndian.PutUint16(gsub[60:], 0) // No backtrack glyphs.
	binary.BigEndian.PutUint16(gsub[62:], 2) // Two input glyphs.
	binary.BigEndian.PutUint16(gsub[64:], 18)
	binary.BigEndian.PutUint16(gsub[66:], 24)
	binary.BigEndian.PutUint16(gsub[68:], 0) // No lookahead glyphs.
	binary.BigEndian.PutUint16(gsub[70:], 1) // One nested substitution.
	binary.BigEndian.PutUint16(gsub[72:], 1) // Apply to second input glyph.
	binary.BigEndian.PutUint16(gsub[74:], 1) // Nested lookup 1.
	binary.BigEndian.PutUint16(gsub[76:], 1) // First Coverage: glyph 0.
	binary.BigEndian.PutUint16(gsub[78:], 1)
	binary.BigEndian.PutUint16(gsub[80:], 0)
	binary.BigEndian.PutUint16(gsub[82:], 1) // Second Coverage: glyph 1.
	binary.BigEndian.PutUint16(gsub[84:], 1)
	binary.BigEndian.PutUint16(gsub[86:], 1)
	// The nested Lookup starts at byte 88, immediately after the Chain
	// Context Lookup. Its SingleSubst Coverage is relative to byte 96.
	nested := make([]byte, 22)
	binary.BigEndian.PutUint16(nested[0:], 1) // SingleSubst lookup type.
	binary.BigEndian.PutUint16(nested[2:], 0)
	binary.BigEndian.PutUint16(nested[4:], 1)
	binary.BigEndian.PutUint16(nested[6:], 8)
	binary.BigEndian.PutUint16(nested[8:], 2) // SingleSubst format 2.
	binary.BigEndian.PutUint16(nested[10:], 8)
	binary.BigEndian.PutUint16(nested[12:], 1)
	binary.BigEndian.PutUint16(nested[14:], 4)
	binary.BigEndian.PutUint16(nested[16:], 1) // Coverage format 1.
	binary.BigEndian.PutUint16(nested[18:], 1)
	binary.BigEndian.PutUint16(nested[20:], 1)
	copy(gsub[88:], nested)

	// GDEF 1.0 GlyphClassDef and MarkAttachClassDef. The intervening glyph
	// has attachment class 2 and is ignored by attachment type 1.
	gdef := make([]byte, 44)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	binary.BigEndian.PutUint16(gdef[4:], 12)
	binary.BigEndian.PutUint16(gdef[10:], 28)
	binary.BigEndian.PutUint16(gdef[12:], 2)
	binary.BigEndian.PutUint16(gdef[14:], 2)
	binary.BigEndian.PutUint16(gdef[16:], 0)
	binary.BigEndian.PutUint16(gdef[18:], 1)
	binary.BigEndian.PutUint16(gdef[20:], 1)
	binary.BigEndian.PutUint16(gdef[22:], 2)
	binary.BigEndian.PutUint16(gdef[24:], 2)
	binary.BigEndian.PutUint16(gdef[26:], 3)
	binary.BigEndian.PutUint16(gdef[28:], 2)
	binary.BigEndian.PutUint16(gdef[30:], 2)
	binary.BigEndian.PutUint16(gdef[32:], 2)
	binary.BigEndian.PutUint16(gdef[34:], 2)
	binary.BigEndian.PutUint16(gdef[36:], 2)
	binary.BigEndian.PutUint16(gdef[38:], 3)
	binary.BigEndian.PutUint16(gdef[40:], 3)
	binary.BigEndian.PutUint16(gdef[42:], 1)

	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:], 5)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 5)
	hmtx := make([]byte, 20)
	for i := 0; i < 5; i++ {
		binary.BigEndian.PutUint16(hmtx[i*4:], 500)
	}

	data := make([]byte, 0, len(gsub)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "other-attachment-mark", HasGlyph: true},
		{GlyphID: 1, Text: "b", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: &FontContainer{data: data, tables: tables}}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GSUB ChainContextSubst MarkAttachmentType with parsed GDEF: %v", err)
	}
	if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 0 ||
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "other-attachment-mark" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("GDEF ChainContextSubst MarkAttachmentType result = %#v, want [0 2 4] with filtered mark preserved", shaped.Clusters)
	}
}

// TestGDEFMarkGlyphSetsDefRejectsMalformedCoverageOffsets exercises the
// MarkGlyphSetsDef header and its 32-bit Coverage offset boundaries directly.
func TestGDEFMarkGlyphSetsDefRejectsMalformedCoverageOffsets(t *testing.T) {
	newTable := func(count int) []byte {
		data := make([]byte, 4+count*4)
		binary.BigEndian.PutUint16(data[0:], 1) // MarkGlyphSetsDef format 1.
		binary.BigEndian.PutUint16(data[2:], uint16(count))
		return data
	}
	format2Coverage := func(records ...uint16) []byte {
		if len(records)%3 != 0 {
			t.Fatalf("invalid test Coverage record fixture: %v", records)
		}
		data := newTable(1)
		binary.BigEndian.PutUint32(data[4:], 8)
		data = append(data, 0, 2, 0, byte(len(records)/3))
		for _, value := range records {
			var encoded [2]byte
			binary.BigEndian.PutUint16(encoded[:], value)
			data = append(data, encoded[:]...)
		}
		return data
	}
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{name: "unsupported format", data: []byte{0, 2, 0, 0}, want: "unsupported or truncated GDEF MarkGlyphSetsDef"},
		{name: "truncated offset array", data: []byte{0, 1, 0, 1, 0, 0}, want: "truncated GDEF MarkGlyphSetsDef offsets"},
		{name: "maximum set count with truncated offset directory", data: func() []byte {
			b := make([]byte, 4)
			binary.BigEndian.PutUint16(b[0:], 1)
			binary.BigEndian.PutUint16(b[2:], ^uint16(0))
			return b
		}(), want: "truncated GDEF MarkGlyphSetsDef offsets"},
		{name: "coverage offset points into header", data: func() []byte {
			b := newTable(1)
			binary.BigEndian.PutUint32(b[4:], 4)
			return b
		}(), want: "GDEF MarkGlyphSet Coverage offset out of bounds"},
		{name: "coverage offset exceeds table", data: func() []byte {
			b := newTable(1)
			binary.BigEndian.PutUint32(b[4:], 8)
			return b
		}(), want: "GDEF MarkGlyphSet Coverage offset out of bounds"},
		{name: "32-bit coverage offset cannot wrap", data: func() []byte {
			b := newTable(1)
			binary.BigEndian.PutUint32(b[4:], ^uint32(0))
			return b
		}(), want: "GDEF MarkGlyphSet Coverage offset out of bounds"},
		{name: "duplicate coverage offsets", data: func() []byte {
			b := newTable(2)
			binary.BigEndian.PutUint32(b[4:], 12)
			binary.BigEndian.PutUint32(b[8:], 12)
			return append(b, 0, 1, 0, 0) // Empty Coverage format 1.
		}(), want: "duplicate GDEF MarkGlyphSet Coverage offset shared by sets 0 and 1"},
		{name: "truncated referenced coverage", data: func() []byte {
			b := newTable(1)
			binary.BigEndian.PutUint32(b[4:], 8)
			// Keep the offset itself in bounds, but truncate the Coverage
			// format-1 glyph array after its count field.
			return append(b, 0, 1, 0, 1)
		}(), want: "invalid GDEF MarkGlyphSet 0 Coverage"},
		{name: "invalid coverage glyph range", data: func() []byte {
			b := newTable(1)
			binary.BigEndian.PutUint32(b[4:], 8)
			return append(b, 0, 1, 0, 1, 0, 9)
		}(), want: "invalid GDEF MarkGlyphSet 0 Coverage"},
		{name: "truncated format 2 range records", data: func() []byte {
			b := newTable(1)
			binary.BigEndian.PutUint32(b[4:], 8)
			return append(b, 0, 2, 0, 1, 0, 2, 0, 3)
		}(), want: "invalid GDEF MarkGlyphSet 0 Coverage"},
		{name: "format 2 range start exceeds end", data: format2Coverage(5, 4, 0), want: "invalid GDEF MarkGlyphSet 0 Coverage"},
		{name: "format 2 range exceeds glyph count", data: format2Coverage(2, 8, 0), want: "invalid GDEF MarkGlyphSet 0 Coverage"},
		{name: "format 2 coverage index mismatch", data: format2Coverage(2, 3, 1), want: "invalid GDEF MarkGlyphSet 0 Coverage"},
		{name: "format 2 ranges overlap", data: format2Coverage(2, 3, 0, 3, 4, 2), want: "invalid GDEF MarkGlyphSet 0 Coverage"},
		{name: "format 2 ranges out of glyph order", data: format2Coverage(5, 6, 0, 2, 3, 2), want: "invalid GDEF MarkGlyphSet 0 Coverage"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseOpenTypeGDEFMarkGlyphSets(tt.data, 8)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("parse MarkGlyphSetsDef error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestGDEFMarkGlyphSetsDefPreservesSetIndexWithUnorderedCoverageOffsets(t *testing.T) {
	// The second set's Coverage precedes the first set's Coverage in memory.
	data := make([]byte, 24)
	binary.BigEndian.PutUint16(data[0:], 1) // MarkGlyphSetsDef format 1.
	binary.BigEndian.PutUint16(data[2:], 2)
	binary.BigEndian.PutUint32(data[4:], 18) // Set 0 -> glyph 2 at offset 18.
	binary.BigEndian.PutUint32(data[8:], 12) // Set 1 -> glyph 4 at offset 12.
	binary.BigEndian.PutUint16(data[12:], 1) // Coverage format 1.
	binary.BigEndian.PutUint16(data[14:], 1)
	binary.BigEndian.PutUint16(data[16:], 4)
	binary.BigEndian.PutUint16(data[18:], 1)
	binary.BigEndian.PutUint16(data[20:], 1)
	binary.BigEndian.PutUint16(data[22:], 2)

	sets, err := parseOpenTypeGDEFMarkGlyphSets(data, 5)
	if err != nil {
		t.Fatalf("parse MarkGlyphSetsDef with unordered Coverage offsets: %v", err)
	}
	if len(sets) != 2 || !reflect.DeepEqual(sets[0], []uint16{2}) || !reflect.DeepEqual(sets[1], []uint16{4}) {
		t.Fatalf("MarkGlyphSetsDef sets = %#v, want [[2] [4]] in original set-index order", sets)
	}
}

func TestGDEFMarkGlyphSetsDefAcceptsEmptySetList(t *testing.T) {
	sets, err := parseOpenTypeGDEFMarkGlyphSets([]byte{0, 1, 0, 0}, 0)
	if err != nil {
		t.Fatalf("parse empty MarkGlyphSetsDef: %v", err)
	}
	if len(sets) != 0 {
		t.Fatalf("empty MarkGlyphSetsDef returned %d sets, want 0", len(sets))
	}
}

func TestGDEFMarkGlyphSetsDefAcceptsEmptyAndFormat2CoverageSets(t *testing.T) {
	// Set 0 points to an empty Format 1 Coverage at the end of the table.
	// Set 1 points backward to a Format 2 Coverage containing glyphs 5 and 6.
	data := make([]byte, 26)
	binary.BigEndian.PutUint16(data[0:], 1)
	binary.BigEndian.PutUint16(data[2:], 2)
	binary.BigEndian.PutUint32(data[4:], 22)
	binary.BigEndian.PutUint32(data[8:], 12)
	binary.BigEndian.PutUint16(data[12:], 2)
	binary.BigEndian.PutUint16(data[14:], 1)
	binary.BigEndian.PutUint16(data[16:], 5)
	binary.BigEndian.PutUint16(data[18:], 6)
	binary.BigEndian.PutUint16(data[20:], 0)
	binary.BigEndian.PutUint16(data[22:], 1)
	binary.BigEndian.PutUint16(data[24:], 0)

	sets, err := parseOpenTypeGDEFMarkGlyphSets(data, 8)
	if err != nil {
		t.Fatalf("parse mixed empty/Format 2 MarkGlyphSets: %v", err)
	}
	if len(sets) != 2 || len(sets[0]) != 0 || !reflect.DeepEqual(sets[1], []uint16{5, 6}) {
		t.Fatalf("MarkGlyphSets = %#v, want [[], [5 6]]", sets)
	}
}

// TestGDEFMarkGlyphSetsDefAcceptsMaximumSetCount verifies the largest count
// representable by MarkGlyphSetsDef and all corresponding 32-bit offsets.
// TestGDEFMarkGlyphSetsDefExpandsAdjacentCoverageRanges verifies Format 2
// Coverage keeps contiguous glyph ranges in one continuous Coverage index space.
func TestGDEFMarkGlyphSetsDefExpandsAdjacentCoverageRanges(t *testing.T) {
	data := make([]byte, 4+4+4+12)
	binary.BigEndian.PutUint16(data[0:], 1)  // MarkGlyphSetsDef format 1.
	binary.BigEndian.PutUint16(data[2:], 1)  // One mark glyph set.
	binary.BigEndian.PutUint32(data[4:], 8)  // Coverage begins after the offset array.
	binary.BigEndian.PutUint16(data[8:], 2)  // Coverage format 2.
	binary.BigEndian.PutUint16(data[10:], 2) // Two adjacent ranges.
	// [1,2] starts at Coverage index 0; [3,4] starts at index 2.
	binary.BigEndian.PutUint16(data[12:], 1)
	binary.BigEndian.PutUint16(data[14:], 2)
	binary.BigEndian.PutUint16(data[16:], 0)
	binary.BigEndian.PutUint16(data[18:], 3)
	binary.BigEndian.PutUint16(data[20:], 4)
	binary.BigEndian.PutUint16(data[22:], 2)

	sets, err := parseOpenTypeGDEFMarkGlyphSets(data, 6)
	if err != nil {
		t.Fatalf("parse MarkGlyphSetsDef with adjacent Coverage ranges: %v", err)
	}
	want := [][]uint16{{1, 2, 3, 4}}
	if !reflect.DeepEqual(sets, want) {
		t.Fatalf("MarkGlyphSets = %v, want %v", sets, want)
	}
}

func TestGDEFMarkGlyphSetsDefAcceptsMaximumSetCount(t *testing.T) {
	const setCount = int(^uint16(0))
	headerEnd := 4 + setCount*4
	data := make([]byte, headerEnd+setCount*4)
	binary.BigEndian.PutUint16(data[0:], 1)
	binary.BigEndian.PutUint16(data[2:], uint16(setCount))
	for set := 0; set < setCount; set++ {
		offset := headerEnd + set*4
		binary.BigEndian.PutUint32(data[4+set*4:], uint32(offset))
		binary.BigEndian.PutUint16(data[offset:], 1) // Empty Coverage Format 1.
	}

	sets, err := parseOpenTypeGDEFMarkGlyphSets(data, 0)
	if err != nil {
		t.Fatalf("parse maximum-count MarkGlyphSetsDef: %v", err)
	}
	if len(sets) != setCount {
		t.Fatalf("decoded %d MarkGlyphSets, want %d", len(sets), setCount)
	}
	for i, glyphs := range sets {
		if len(glyphs) != 0 {
			t.Fatalf("MarkGlyphSet %d = %v, want empty Coverage", i, glyphs)
		}
	}
}

// TestGDEFMaximumMarkGlyphSetFilteringIndexBoundary verifies the largest
// valid 16-bit MarkFilteringSet index and the first out-of-range index.
func TestGDEFMaximumMarkGlyphSetFilteringIndexBoundary(t *testing.T) {
	gdef := &gposGlyphDefinition{markGlyphSets: make([][]uint16, int(^uint16(0)))}
	validIndex := uint16(^uint16(0) - 1)
	invalidIndex := ^uint16(0)

	for _, tag := range []string{"GSUB", "GPOS"} {
		t.Run(tag+"/maximum_valid_index", func(t *testing.T) {
			if err := validateOpenTypeLookupFlag(tag, 0x0010, validIndex, gdef); err != nil {
				t.Fatalf("validate %s MarkFilteringSet index %d: %v", tag, validIndex, err)
			}
		})
		t.Run(tag+"/first_out_of_range_index", func(t *testing.T) {
			err := validateOpenTypeLookupFlag(tag, 0x0010, invalidIndex, gdef)
			if err == nil || !strings.Contains(err.Error(), "MarkFilteringSet index 65535 out of range") {
				t.Fatalf("validate %s MarkFilteringSet index %d error = %v, want out-of-range rejection", tag, invalidIndex, err)
			}
		})
	}
}

// TestGDEFMarkGlyphSetContainsMaximumIndex verifies runtime membership at
// the final representable MarkGlyphSet index and glyph ID.
func TestGDEFMarkGlyphSetContainsMaximumIndex(t *testing.T) {
	const setCount = int(^uint16(0))
	const validSetIndex = setCount - 1
	const maximumGlyphID = ^uint16(0) - 1
	gdef := &gposGlyphDefinition{markGlyphSets: make([][]uint16, setCount)}
	gdef.markGlyphSets[validSetIndex] = []uint16{0, maximumGlyphID}

	tests := []struct {
		name     string
		setIndex int
		glyph    uint16
		want     bool
	}{
		{name: "maximum set and glyph", setIndex: validSetIndex, glyph: maximumGlyphID, want: true},
		{name: "first glyph absent below maximum", setIndex: validSetIndex, glyph: maximumGlyphID - 1, want: false},
		{name: "zero glyph remains present", setIndex: validSetIndex, glyph: 0, want: true},
		{name: "maximum set does not match absent glyph", setIndex: validSetIndex, glyph: ^uint16(0), want: false},
		{name: "negative set index", setIndex: -1, glyph: maximumGlyphID, want: false},
		{name: "first out of range set index", setIndex: setCount, glyph: maximumGlyphID, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gdefMarkGlyphSetContains(gdef, tt.setIndex, tt.glyph); got != tt.want {
				t.Fatalf("gdefMarkGlyphSetContains(set=%d, glyph=%d) = %t, want %t", tt.setIndex, tt.glyph, got, tt.want)
			}
		})
	}
}

func TestGDEFMarkGlyphSetsDefHandlesManyReverseOrderedCoverageOffsets(t *testing.T) {
	const setCount = 4096
	headerEnd := 4 + setCount*4
	data := make([]byte, headerEnd+setCount*4)
	binary.BigEndian.PutUint16(data[0:], 1)
	binary.BigEndian.PutUint16(data[2:], setCount)
	for set := 0; set < setCount; set++ {
		offset := headerEnd + (setCount-1-set)*4
		binary.BigEndian.PutUint32(data[4+set*4:], uint32(offset))
		binary.BigEndian.PutUint16(data[offset:], 1) // Empty Coverage Format 1.
	}

	sets, err := parseOpenTypeGDEFMarkGlyphSets(data, 0)
	if err != nil {
		t.Fatalf("parse %d reverse-ordered empty MarkGlyphSets: %v", setCount, err)
	}
	if len(sets) != setCount {
		t.Fatalf("decoded %d MarkGlyphSets, want %d", len(sets), setCount)
	}
	for i, glyphs := range sets {
		if len(glyphs) != 0 {
			t.Fatalf("MarkGlyphSet %d = %v, want empty Coverage", i, glyphs)
		}
	}
}

func TestSFNTShaperAppliesGSUBChainContextMarkFilteringSetFromGDEF(t *testing.T) {
	// Two GSUB lookups: ChainContextSubst format 3 matches glyphs 0 and 1
	// across an ignored mark, then invokes SingleSubst on the second input.
	gsub := make([]byte, 112)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	binary.BigEndian.PutUint16(gsub[4:], 10)
	binary.BigEndian.PutUint16(gsub[6:], 30)
	binary.BigEndian.PutUint16(gsub[8:], 44)
	binary.BigEndian.PutUint16(gsub[10:], 1)
	copy(gsub[12:16], "DFLT")
	binary.BigEndian.PutUint16(gsub[16:], 8)
	binary.BigEndian.PutUint16(gsub[18:], 4)
	binary.BigEndian.PutUint16(gsub[24:], 0xffff)
	binary.BigEndian.PutUint16(gsub[26:], 1)
	binary.BigEndian.PutUint16(gsub[30:], 1)
	copy(gsub[32:36], "rlig")
	binary.BigEndian.PutUint16(gsub[36:], 8)
	binary.BigEndian.PutUint16(gsub[40:], 1)
	binary.BigEndian.PutUint16(gsub[44:], 2)
	binary.BigEndian.PutUint16(gsub[46:], 6)
	binary.BigEndian.PutUint16(gsub[48:], 46)
	binary.BigEndian.PutUint16(gsub[50:], 6)      // ChainContextSubst.
	binary.BigEndian.PutUint16(gsub[52:], 0x0010) // UseMarkFilteringSet.
	binary.BigEndian.PutUint16(gsub[54:], 1)
	binary.BigEndian.PutUint16(gsub[56:], 10)
	binary.BigEndian.PutUint16(gsub[58:], 0) // MarkFilteringSet index 0.
	binary.BigEndian.PutUint16(gsub[60:], 3) // ChainContextSubst format 3.
	binary.BigEndian.PutUint16(gsub[62:], 0) // No backtrack glyphs.
	binary.BigEndian.PutUint16(gsub[64:], 2) // Two input glyphs.
	binary.BigEndian.PutUint16(gsub[66:], 18)
	binary.BigEndian.PutUint16(gsub[68:], 24)
	binary.BigEndian.PutUint16(gsub[70:], 0) // No lookahead glyphs.
	binary.BigEndian.PutUint16(gsub[72:], 1) // One nested substitution.
	binary.BigEndian.PutUint16(gsub[74:], 1) // Apply to second input glyph.
	binary.BigEndian.PutUint16(gsub[76:], 1) // Nested lookup 1.
	binary.BigEndian.PutUint16(gsub[78:], 1) // First Coverage: glyph 0.
	binary.BigEndian.PutUint16(gsub[80:], 1)
	binary.BigEndian.PutUint16(gsub[82:], 0)
	binary.BigEndian.PutUint16(gsub[84:], 1) // Second Coverage: glyph 1.
	binary.BigEndian.PutUint16(gsub[86:], 1)
	binary.BigEndian.PutUint16(gsub[88:], 1)
	// The nested Lookup starts at byte 90, immediately after the Chain
	// Context Lookup. Its SingleSubst Coverage is relative to byte 98.
	nested := make([]byte, 22)
	binary.BigEndian.PutUint16(nested[0:], 1) // SingleSubst lookup type.
	binary.BigEndian.PutUint16(nested[2:], 0)
	binary.BigEndian.PutUint16(nested[4:], 1)
	binary.BigEndian.PutUint16(nested[6:], 8)
	binary.BigEndian.PutUint16(nested[8:], 2) // SingleSubst format 2.
	binary.BigEndian.PutUint16(nested[10:], 8)
	binary.BigEndian.PutUint16(nested[12:], 1)
	binary.BigEndian.PutUint16(nested[14:], 4)
	binary.BigEndian.PutUint16(nested[16:], 1) // Coverage format 1.
	binary.BigEndian.PutUint16(nested[18:], 1)
	binary.BigEndian.PutUint16(nested[20:], 1)
	copy(gsub[90:], nested)

	// GDEF 1.2 GlyphClassDef and MarkGlyphSetsDef. Glyph 2 is a mark
	// outside set 0 (which contains glyph 3), so it is skipped by the lookup.
	gdef := make([]byte, 46)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010002)
	binary.BigEndian.PutUint16(gdef[4:], 18)  // GlyphClassDef.
	binary.BigEndian.PutUint16(gdef[12:], 32) // MarkGlyphSetsDef.
	binary.BigEndian.PutUint16(gdef[18:], 2)  // GlyphClassDef format 2.
	binary.BigEndian.PutUint16(gdef[20:], 1)  // One glyph range.
	binary.BigEndian.PutUint16(gdef[22:], 2)
	binary.BigEndian.PutUint16(gdef[24:], 2)
	binary.BigEndian.PutUint16(gdef[26:], 3) // Mark glyph class.
	binary.BigEndian.PutUint16(gdef[32:], 1) // MarkGlyphSetsDef format 1.
	binary.BigEndian.PutUint16(gdef[34:], 1) // One mark glyph set.
	binary.BigEndian.PutUint32(gdef[36:], 8) // Coverage offset from MarkGlyphSetsDef.
	binary.BigEndian.PutUint16(gdef[40:], 1) // Coverage format 1.
	binary.BigEndian.PutUint16(gdef[42:], 1)
	binary.BigEndian.PutUint16(gdef[44:], 3) // Set 0 contains glyph 3.
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:], 5)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 5)
	hmtx := make([]byte, 20)
	for i := 0; i < 5; i++ {
		binary.BigEndian.PutUint16(hmtx[i*4:], 500)
	}

	data := make([]byte, 0, len(gsub)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "mark-outside-filtering-set", HasGlyph: true},
		{GlyphID: 1, Text: "b", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: &FontContainer{data: data, tables: tables}}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GSUB ChainContextSubst UseMarkFilteringSet with parsed GDEF: %v", err)
	}
	if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 0 ||
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "mark-outside-filtering-set" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("GDEF ChainContextSubst UseMarkFilteringSet result = %#v, want [0 2 4] with mark-filtered cluster preserved", shaped.Clusters)
	}
}

// TestSFNTShaperAppliesGPOSAfterChainContextMarkFilteringSetFromGDEF verifies
// that GPOS consumes the glyph produced by a GDEF-filtered ChainContextSubst
// while preserving the mark cluster skipped by the GSUB lookup.
func TestSFNTShaperAppliesGPOSAfterChainContextMarkFilteringSetFromGDEF(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}

	// GSUB Lookup 0 is ChainContextSubst Format 3 with UseMarkFilteringSet
	// index 0. It matches glyphs 0 and 1 across mark glyph 2 and invokes
	// nested Lookup 1 to substitute glyph 1 -> glyph 4.
	gsub := make([]byte, 112)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 44)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 44, 2)
	put16(gsub, 46, 6)
	put16(gsub, 48, 46)
	put16(gsub, 50, 6)
	put16(gsub, 52, 0x0010)
	put16(gsub, 54, 1)
	put16(gsub, 56, 10)
	put16(gsub, 58, 0)
	put16(gsub, 60, 3)
	put16(gsub, 62, 0)
	put16(gsub, 64, 2)
	put16(gsub, 66, 18)
	put16(gsub, 68, 24)
	put16(gsub, 70, 0)
	put16(gsub, 72, 1)
	put16(gsub, 74, 1)
	put16(gsub, 76, 1)
	put16(gsub, 78, 1)
	put16(gsub, 80, 1)
	put16(gsub, 82, 0)
	put16(gsub, 84, 1)
	put16(gsub, 86, 1)
	put16(gsub, 88, 1)
	nested := make([]byte, 22)
	put16(nested, 0, 1)
	put16(nested, 4, 1)
	put16(nested, 6, 8)
	put16(nested, 8, 2)
	put16(nested, 10, 8)
	put16(nested, 12, 1)
	put16(nested, 14, 4)
	put16(nested, 16, 1)
	put16(nested, 18, 1)
	put16(nested, 20, 1)
	copy(gsub[90:], nested)

	// GDEF 1.2: glyph 2 is a Mark outside set 0; set 0 contains glyph 3.
	gdef := make([]byte, 46)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010002)
	put16(gdef, 4, 18)
	put16(gdef, 12, 32)
	put16(gdef, 18, 2)
	put16(gdef, 20, 1)
	put16(gdef, 22, 2)
	put16(gdef, 24, 2)
	put16(gdef, 26, 3)
	put16(gdef, 32, 1)
	put16(gdef, 34, 1)
	binary.BigEndian.PutUint32(gdef[36:], 8)
	put16(gdef, 40, 1)
	put16(gdef, 42, 1)
	put16(gdef, 44, 3)

	// GPOS SinglePos Format 1 applies XAdvance +25 to glyph 4 only.
	gposSubtable := make([]byte, 14)
	put16(gposSubtable, 0, 1)
	put16(gposSubtable, 2, 8)
	put16(gposSubtable, 4, 4)
	put16(gposSubtable, 6, 25)
	put16(gposSubtable, 8, 1)
	put16(gposSubtable, 10, 1)
	put16(gposSubtable, 12, 4)
	gpos := make([]byte, 72+len(gposSubtable))
	put16(gpos, 0, 1)
	put16(gpos, 4, 10)
	put16(gpos, 6, 32)
	put16(gpos, 8, 50)
	put16(gpos, 10, 1)
	copy(gpos[12:16], "DFLT")
	put16(gpos, 16, 8)
	put16(gpos, 18, 4)
	put16(gpos, 24, 0xffff)
	put16(gpos, 26, 1)
	put16(gpos, 30, 1)
	put16(gpos, 32, 1)
	copy(gpos[34:38], "kern")
	put16(gpos, 38, 10)
	put16(gpos, 44, 1)
	put16(gpos, 46, 0)
	put16(gpos, 50, 1)
	put16(gpos, 52, 4)
	put16(gpos, 54, 1)
	put16(gpos, 58, 1)
	put16(gpos, 60, 8)
	copy(gpos[62:], gposSubtable)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 5)
	maxp := make([]byte, 6)
	put16(maxp, 4, 5)
	hmtx := make([]byte, 20)
	for glyph := 0; glyph < 5; glyph++ {
		put16(hmtx, glyph*4, 500)
	}

	data := make([]byte, 0, len(gsub)+len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaper := SFNTShaper{Font: &FontContainer{data: data, tables: tables}}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true, Advance: 100},
		{GlyphID: 2, Text: "mark-outside-filtering-set", HasGlyph: true, Advance: 100},
		{GlyphID: 1, Text: "b", HasGlyph: true, Advance: 100},
	}}
	if err := shaper.applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GDEF-filtered ChainContextSubst: %v", err)
	}
	if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 0 ||
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "mark-outside-filtering-set" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("post-GSUB clusters = %#v, want [0 2 4] with preserved mark", shaped.Clusters)
	}
	if err := shaper.applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply GPOS after GDEF-filtered ChainContextSubst: %v", err)
	}
	if got := shaped.Clusters[2].Advance; got != 525 {
		t.Fatalf("positioned substituted glyph advance = %v, want 525 (500 metric + 25 GPOS)", got)
	}
	if got := shaped.Clusters[1].Advance; got != 500 {
		t.Fatalf("filtered mark advance = %v, want unchanged 500; cluster=%+v", got, shaped.Clusters[1])
	}
	if shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "mark-outside-filtering-set" {
		t.Fatalf("GPOS changed filtered mark cluster: %+v", shaped.Clusters[1])
	}
}

func TestSFNTShaperAppliesGPOSAfterChainContextMarkAttachmentTypeFromGDEF(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}

	// GSUB Lookup 0 is ChainContextSubst Format 3 with MarkAttachmentType
	// value 1. It matches glyphs 0 and 1 across mark glyph 2 and invokes
	// nested Lookup 1 to substitute glyph 1 -> glyph 4.
	gsub := make([]byte, 110)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 44)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 44, 2)
	put16(gsub, 46, 6)
	put16(gsub, 48, 44)
	put16(gsub, 50, 6)
	put16(gsub, 52, 0x0100)
	put16(gsub, 54, 1)
	put16(gsub, 56, 8)
	put16(gsub, 58, 3)
	put16(gsub, 60, 0)
	put16(gsub, 62, 2)
	put16(gsub, 64, 18)
	put16(gsub, 66, 24)
	put16(gsub, 68, 0)
	put16(gsub, 70, 1)
	put16(gsub, 72, 1)
	put16(gsub, 74, 1)
	put16(gsub, 76, 1)
	put16(gsub, 78, 1)
	put16(gsub, 80, 0)
	put16(gsub, 82, 1)
	put16(gsub, 84, 1)
	put16(gsub, 86, 1)
	nested := make([]byte, 22)
	put16(nested, 0, 1)
	put16(nested, 4, 1)
	put16(nested, 6, 8)
	put16(nested, 8, 2)
	put16(nested, 10, 8)
	put16(nested, 12, 1)
	put16(nested, 14, 4)
	put16(nested, 16, 1)
	put16(nested, 18, 1)
	put16(nested, 20, 1)
	copy(gsub[88:], nested)

	// GDEF 1.0: glyph 2 is a Mark with attachment class 2. Lookup
	// MarkAttachmentType 1 therefore skips it during chain matching.
	gdef := make([]byte, 44)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	put16(gdef, 4, 12)
	put16(gdef, 10, 28)
	put16(gdef, 12, 2)
	put16(gdef, 14, 2)
	put16(gdef, 16, 0)
	put16(gdef, 18, 1)
	put16(gdef, 20, 1)
	put16(gdef, 22, 2)
	put16(gdef, 24, 2)
	put16(gdef, 26, 3)
	put16(gdef, 28, 2)
	put16(gdef, 30, 2)
	put16(gdef, 32, 2)
	put16(gdef, 34, 2)
	put16(gdef, 36, 2)
	put16(gdef, 38, 3)
	put16(gdef, 40, 3)
	put16(gdef, 42, 1)

	// GPOS SinglePos Format 1 applies XAdvance +25 to glyph 4 only.
	gposSubtable := make([]byte, 14)
	put16(gposSubtable, 0, 1)
	put16(gposSubtable, 2, 8)
	put16(gposSubtable, 4, 4)
	put16(gposSubtable, 6, 25)
	put16(gposSubtable, 8, 1)
	put16(gposSubtable, 10, 1)
	put16(gposSubtable, 12, 4)
	gpos := make([]byte, 72+len(gposSubtable))
	put16(gpos, 0, 1)
	put16(gpos, 4, 10)
	put16(gpos, 6, 32)
	put16(gpos, 8, 50)
	put16(gpos, 10, 1)
	copy(gpos[12:16], "DFLT")
	put16(gpos, 16, 8)
	put16(gpos, 18, 4)
	put16(gpos, 24, 0xffff)
	put16(gpos, 26, 1)
	put16(gpos, 30, 1)
	put16(gpos, 32, 1)
	copy(gpos[34:38], "kern")
	put16(gpos, 38, 10)
	put16(gpos, 44, 1)
	put16(gpos, 46, 0)
	put16(gpos, 50, 1)
	put16(gpos, 52, 4)
	put16(gpos, 54, 1)
	put16(gpos, 58, 1)
	put16(gpos, 60, 8)
	copy(gpos[62:], gposSubtable)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 5)
	maxp := make([]byte, 6)
	put16(maxp, 4, 5)
	hmtx := make([]byte, 20)
	for glyph := 0; glyph < 5; glyph++ {
		put16(hmtx, glyph*4, 500)
	}

	data := make([]byte, 0, len(gsub)+len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaper := SFNTShaper{Font: &FontContainer{data: data, tables: tables}}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true, Advance: 100},
		{GlyphID: 2, Text: "other-attachment-mark", HasGlyph: true, Advance: 100},
		{GlyphID: 1, Text: "b", HasGlyph: true, Advance: 100},
	}}
	if err := shaper.applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GDEF MarkAttachmentType ChainContextSubst: %v", err)
	}
	if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 0 ||
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "other-attachment-mark" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("post-GSUB clusters = %#v, want [0 2 4] with preserved mark", shaped.Clusters)
	}
	if err := shaper.applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply GPOS after GDEF MarkAttachmentType ChainContextSubst: %v", err)
	}
	if got := shaped.Clusters[2].Advance; got != 525 {
		t.Fatalf("positioned substituted glyph advance = %v, want 525 (500 metric + 25 GPOS)", got)
	}
	if got := shaped.Clusters[1].Advance; got != 500 {
		t.Fatalf("filtered mark advance = %v, want unchanged 500; cluster=%+v", got, shaped.Clusters[1])
	}
	if shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "other-attachment-mark" {
		t.Fatalf("GPOS changed filtered mark cluster: %+v", shaped.Clusters[1])
	}
}

func TestSFNTShaperGPOSIgnoreMarksAfterGSUBChainContextFromGDEF(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}

	// GSUB Lookup 0 is ChainContextSubst Format 3 with MarkAttachmentType
	// value 1. It matches glyphs 0 and 1 across mark glyph 2 and invokes
	// nested Lookup 1 to substitute glyph 1 -> glyph 4.
	gsub := make([]byte, 110)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 44)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 44, 2)
	put16(gsub, 46, 6)
	put16(gsub, 48, 44)
	put16(gsub, 50, 6)
	put16(gsub, 52, 0x0100)
	put16(gsub, 54, 1)
	put16(gsub, 56, 8)
	put16(gsub, 58, 3)
	put16(gsub, 60, 0)
	put16(gsub, 62, 2)
	put16(gsub, 64, 18)
	put16(gsub, 66, 24)
	put16(gsub, 68, 0)
	put16(gsub, 70, 1)
	put16(gsub, 72, 1)
	put16(gsub, 74, 1)
	put16(gsub, 76, 1)
	put16(gsub, 78, 1)
	put16(gsub, 80, 0)
	put16(gsub, 82, 1)
	put16(gsub, 84, 1)
	put16(gsub, 86, 1)
	nested := make([]byte, 22)
	put16(nested, 0, 1)
	put16(nested, 4, 1)
	put16(nested, 6, 8)
	put16(nested, 8, 2)
	put16(nested, 10, 8)
	put16(nested, 12, 1)
	put16(nested, 14, 4)
	put16(nested, 16, 1)
	put16(nested, 18, 1)
	put16(nested, 20, 1)
	copy(gsub[88:], nested)

	// GDEF 1.0: glyph 2 is a Mark with attachment class 2. Lookup
	// MarkAttachmentType 1 therefore skips it during chain matching.
	gdef := make([]byte, 44)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	put16(gdef, 4, 12)
	put16(gdef, 10, 28)
	put16(gdef, 12, 2)
	put16(gdef, 14, 2)
	put16(gdef, 16, 0)
	put16(gdef, 18, 1)
	put16(gdef, 20, 1)
	put16(gdef, 22, 2)
	put16(gdef, 24, 2)
	put16(gdef, 26, 3)
	put16(gdef, 28, 2)
	put16(gdef, 30, 2)
	put16(gdef, 32, 2)
	put16(gdef, 34, 2)
	put16(gdef, 36, 2)
	put16(gdef, 38, 3)
	put16(gdef, 40, 3)
	put16(gdef, 42, 1)

	// GPOS SinglePos Format 1 covers mark glyph 2 and substituted glyph 4.
	// IgnoreMarks must leave glyph 2 untouched while positioning glyph 4.
	gposSubtable := make([]byte, 16)
	put16(gposSubtable, 0, 1)
	put16(gposSubtable, 2, 8)
	put16(gposSubtable, 4, 4)
	put16(gposSubtable, 6, 25)
	put16(gposSubtable, 8, 1)
	put16(gposSubtable, 10, 2)
	put16(gposSubtable, 12, 2)
	put16(gposSubtable, 14, 4)
	gpos := make([]byte, 72+len(gposSubtable))
	put16(gpos, 0, 1)
	put16(gpos, 4, 10)
	put16(gpos, 6, 32)
	put16(gpos, 8, 50)
	put16(gpos, 10, 1)
	copy(gpos[12:16], "DFLT")
	put16(gpos, 16, 8)
	put16(gpos, 18, 4)
	put16(gpos, 24, 0xffff)
	put16(gpos, 26, 1)
	put16(gpos, 30, 1)
	put16(gpos, 32, 1)
	copy(gpos[34:38], "kern")
	put16(gpos, 38, 10)
	put16(gpos, 44, 1)
	put16(gpos, 46, 0)
	put16(gpos, 50, 1)
	put16(gpos, 52, 4)
	put16(gpos, 56, 0x0008) // IgnoreMarks.
	put16(gpos, 54, 1)
	put16(gpos, 58, 1)
	put16(gpos, 60, 8)
	copy(gpos[62:], gposSubtable)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 5)
	maxp := make([]byte, 6)
	put16(maxp, 4, 5)
	hmtx := make([]byte, 20)
	for glyph := 0; glyph < 5; glyph++ {
		put16(hmtx, glyph*4, 500)
	}

	data := make([]byte, 0, len(gsub)+len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaper := SFNTShaper{Font: &FontContainer{data: data, tables: tables}}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true, Advance: 100},
		{GlyphID: 2, Text: "other-attachment-mark", HasGlyph: true, Advance: 100},
		{GlyphID: 1, Text: "b", HasGlyph: true, Advance: 100},
	}}
	if err := shaper.applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GDEF ChainContextSubst before GPOS IgnoreMarks: %v", err)
	}
	if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 0 ||
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "other-attachment-mark" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("post-GSUB clusters = %#v, want [0 2 4] with preserved mark", shaped.Clusters)
	}
	if err := shaper.applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply GPOS IgnoreMarks after GDEF ChainContextSubst: %v", err)
	}
	if got := shaped.Clusters[2].Advance; got != 525 {
		t.Fatalf("positioned substituted glyph advance = %v, want 525 (500 metric + 25 GPOS)", got)
	}
	if got := shaped.Clusters[1].Advance; got != 500 {
		t.Fatalf("ignored mark advance = %v, want unchanged 500; cluster=%+v", got, shaped.Clusters[1])
	}
	if shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "other-attachment-mark" {
		t.Fatalf("GPOS changed ignored mark cluster: %+v", shaped.Clusters[1])
	}
}

func TestSFNTShaperGPOSUseMarkFilteringSetAfterGSUBChainContextFromGDEF(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}

	// GSUB Lookup 0 is ChainContextSubst Format 3 with UseMarkFilteringSet
	// index 0. It matches glyphs 0 and 1 across mark glyph 2 and invokes
	// nested Lookup 1 to substitute glyph 1 -> glyph 4.
	gsub := make([]byte, 112)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 44)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 44, 2)
	put16(gsub, 46, 6)
	put16(gsub, 48, 46)
	put16(gsub, 50, 6)
	put16(gsub, 52, 0x0010)
	put16(gsub, 54, 1)
	put16(gsub, 56, 10)
	put16(gsub, 58, 0)
	put16(gsub, 60, 3)
	put16(gsub, 62, 0)
	put16(gsub, 64, 2)
	put16(gsub, 66, 18)
	put16(gsub, 68, 24)
	put16(gsub, 70, 0)
	put16(gsub, 72, 1)
	put16(gsub, 74, 1)
	put16(gsub, 76, 1)
	put16(gsub, 78, 1)
	put16(gsub, 80, 1)
	put16(gsub, 82, 0)
	put16(gsub, 84, 1)
	put16(gsub, 86, 1)
	put16(gsub, 88, 1)
	nested := make([]byte, 22)
	put16(nested, 0, 1)
	put16(nested, 4, 1)
	put16(nested, 6, 8)
	put16(nested, 8, 2)
	put16(nested, 10, 8)
	put16(nested, 12, 1)
	put16(nested, 14, 4)
	put16(nested, 16, 1)
	put16(nested, 18, 1)
	put16(nested, 20, 1)
	copy(gsub[90:], nested)

	// GDEF 1.2: glyph 2 is a Mark outside set 0; set 0 contains glyph 3.
	gdef := make([]byte, 46)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010002)
	put16(gdef, 4, 18)
	put16(gdef, 12, 32)
	put16(gdef, 18, 2)
	put16(gdef, 20, 1)
	put16(gdef, 22, 2)
	put16(gdef, 24, 2)
	put16(gdef, 26, 3)
	put16(gdef, 32, 1)
	put16(gdef, 34, 1)
	binary.BigEndian.PutUint32(gdef[36:], 8)
	put16(gdef, 40, 1)
	put16(gdef, 42, 1)
	put16(gdef, 44, 3)

	// GPOS SinglePos Format 1 covers the ignored mark glyph 2 and glyph 4.
	// UseMarkFilteringSet must skip glyph 2 because it is outside GDEF set 0.
	gposSubtable := make([]byte, 16)
	put16(gposSubtable, 0, 1)
	put16(gposSubtable, 2, 8)
	put16(gposSubtable, 4, 4)
	put16(gposSubtable, 6, 25)
	put16(gposSubtable, 8, 1)
	put16(gposSubtable, 10, 2)
	put16(gposSubtable, 12, 2)
	put16(gposSubtable, 14, 4)
	gpos := make([]byte, 74+len(gposSubtable))
	put16(gpos, 0, 1)
	put16(gpos, 4, 10)
	put16(gpos, 6, 32)
	put16(gpos, 8, 50)
	put16(gpos, 10, 1)
	copy(gpos[12:16], "DFLT")
	put16(gpos, 16, 8)
	put16(gpos, 18, 4)
	put16(gpos, 24, 0xffff)
	put16(gpos, 26, 1)
	put16(gpos, 30, 1)
	put16(gpos, 32, 1)
	copy(gpos[34:38], "kern")
	put16(gpos, 38, 10)
	put16(gpos, 44, 1)
	put16(gpos, 46, 0)
	put16(gpos, 50, 1)
	put16(gpos, 52, 4)
	put16(gpos, 54, 1)      // SinglePos lookup.
	put16(gpos, 56, 0x0010) // UseMarkFilteringSet.
	put16(gpos, 58, 1)
	put16(gpos, 60, 10)
	put16(gpos, 62, 0)
	copy(gpos[64:], gposSubtable)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 5)
	maxp := make([]byte, 6)
	put16(maxp, 4, 5)
	hmtx := make([]byte, 20)
	for glyph := 0; glyph < 5; glyph++ {
		put16(hmtx, glyph*4, 500)
	}

	data := make([]byte, 0, len(gsub)+len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaper := SFNTShaper{Font: &FontContainer{data: data, tables: tables}}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true, Advance: 100},
		{GlyphID: 2, Text: "mark-outside-filtering-set", HasGlyph: true, Advance: 100},
		{GlyphID: 1, Text: "b", HasGlyph: true, Advance: 100},
	}}
	if err := shaper.applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GDEF-filtered ChainContextSubst: %v", err)
	}
	if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 0 ||
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "mark-outside-filtering-set" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("post-GSUB clusters = %#v, want [0 2 4] with preserved mark", shaped.Clusters)
	}
	if err := shaper.applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply GPOS UseMarkFilteringSet after GDEF ChainContextSubst: %v", err)
	}
	if got := shaped.Clusters[2].Advance; got != 525 {
		t.Fatalf("positioned substituted glyph advance = %v, want 525 (500 metric + 25 GPOS)", got)
	}
	if got := shaped.Clusters[1].Advance; got != 500 {
		t.Fatalf("filtered GPOS mark advance = %v, want unchanged 500; cluster=%+v", got, shaped.Clusters[1])
	}
	if shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "mark-outside-filtering-set" {
		t.Fatalf("GPOS changed filtered mark cluster: %+v", shaped.Clusters[1])
	}
}

func TestSFNTShaperGPOSMarkAttachmentTypeAfterGSUBChainContextFromGDEF(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}

	// GSUB Lookup 0 is ChainContextSubst Format 3 with MarkAttachmentType
	// value 1. It matches glyphs 0 and 1 across mark glyph 2 and invokes
	// nested Lookup 1 to substitute glyph 1 -> glyph 4.
	gsub := make([]byte, 110)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 44)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 44, 2)
	put16(gsub, 46, 6)
	put16(gsub, 48, 44)
	put16(gsub, 50, 6)
	put16(gsub, 52, 0x0100)
	put16(gsub, 54, 1)
	put16(gsub, 56, 8)
	put16(gsub, 58, 3)
	put16(gsub, 60, 0)
	put16(gsub, 62, 2)
	put16(gsub, 64, 18)
	put16(gsub, 66, 24)
	put16(gsub, 68, 0)
	put16(gsub, 70, 1)
	put16(gsub, 72, 1)
	put16(gsub, 74, 1)
	put16(gsub, 76, 1)
	put16(gsub, 78, 1)
	put16(gsub, 80, 0)
	put16(gsub, 82, 1)
	put16(gsub, 84, 1)
	put16(gsub, 86, 1)
	nested := make([]byte, 22)
	put16(nested, 0, 1)
	put16(nested, 4, 1)
	put16(nested, 6, 8)
	put16(nested, 8, 2)
	put16(nested, 10, 8)
	put16(nested, 12, 1)
	put16(nested, 14, 4)
	put16(nested, 16, 1)
	put16(nested, 18, 1)
	put16(nested, 20, 1)
	copy(gsub[88:], nested)

	// GDEF 1.0: glyph 2 is a Mark with attachment class 2. Lookup
	// MarkAttachmentType 1 therefore skips it during chain matching.
	gdef := make([]byte, 44)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	put16(gdef, 4, 12)
	put16(gdef, 10, 28)
	put16(gdef, 12, 2)
	put16(gdef, 14, 2)
	put16(gdef, 16, 0)
	put16(gdef, 18, 1)
	put16(gdef, 20, 1)
	put16(gdef, 22, 2)
	put16(gdef, 24, 2)
	put16(gdef, 26, 3)
	put16(gdef, 28, 2)
	put16(gdef, 30, 2)
	put16(gdef, 32, 2)
	put16(gdef, 34, 2)
	put16(gdef, 36, 2)
	put16(gdef, 38, 3)
	put16(gdef, 40, 3)
	put16(gdef, 42, 1)

	// GPOS SinglePos Format 1 covers both the intervening Mark glyph 2 and glyph 4.
	// MarkAttachmentType 1 filters out glyph 2 (attachment class 2).
	gposSubtable := make([]byte, 16)
	put16(gposSubtable, 0, 1)
	put16(gposSubtable, 2, 8)
	put16(gposSubtable, 4, 4)
	put16(gposSubtable, 6, 25)
	put16(gposSubtable, 8, 1)
	put16(gposSubtable, 10, 2)
	put16(gposSubtable, 12, 2)
	put16(gposSubtable, 14, 4)
	gpos := make([]byte, 72+len(gposSubtable))
	put16(gpos, 0, 1)
	put16(gpos, 4, 10)
	put16(gpos, 6, 32)
	put16(gpos, 8, 50)
	put16(gpos, 10, 1)
	copy(gpos[12:16], "DFLT")
	put16(gpos, 16, 8)
	put16(gpos, 18, 4)
	put16(gpos, 24, 0xffff)
	put16(gpos, 26, 1)
	put16(gpos, 30, 1)
	put16(gpos, 32, 1)
	copy(gpos[34:38], "kern")
	put16(gpos, 38, 10)
	put16(gpos, 44, 1)
	put16(gpos, 46, 0)
	put16(gpos, 50, 1)
	put16(gpos, 52, 4)
	put16(gpos, 54, 1)      // SinglePos lookup.
	put16(gpos, 56, 0x0100) // MarkAttachmentType = 1.
	put16(gpos, 58, 1)
	put16(gpos, 60, 8)
	copy(gpos[62:], gposSubtable)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 5)
	maxp := make([]byte, 6)
	put16(maxp, 4, 5)
	hmtx := make([]byte, 20)
	for glyph := 0; glyph < 5; glyph++ {
		put16(hmtx, glyph*4, 500)
	}

	data := make([]byte, 0, len(gsub)+len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaper := SFNTShaper{Font: &FontContainer{data: data, tables: tables}}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true, Advance: 100},
		{GlyphID: 2, Text: "other-attachment-mark", HasGlyph: true, Advance: 100},
		{GlyphID: 1, Text: "b", HasGlyph: true, Advance: 100},
	}}
	if err := shaper.applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GDEF MarkAttachmentType ChainContextSubst: %v", err)
	}
	if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 0 ||
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "other-attachment-mark" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("post-GSUB clusters = %#v, want [0 2 4] with preserved mark", shaped.Clusters)
	}
	if err := shaper.applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply GPOS MarkAttachmentType after GSUB ChainContextSubst: %v", err)
	}
	if got := shaped.Clusters[2].Advance; got != 525 {
		t.Fatalf("positioned substituted glyph advance = %v, want 525 (500 metric + 25 GPOS)", got)
	}
	if got := shaped.Clusters[1].Advance; got != 500 {
		t.Fatalf("filtered GPOS mark advance = %v, want unchanged 500; cluster=%+v", got, shaped.Clusters[1])
	}
	if shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "other-attachment-mark" {
		t.Fatalf("GPOS changed filtered GPOS mark cluster: %+v", shaped.Clusters[1])
	}
}

// TestGPOSMarkAttachmentTypeFiltersMarkAttachmentTraversal covers the
// execution-time LookupFlag behavior for all three mark attachment lookup
// types. The filtered mark remains in the cluster stream but cannot become an
// attachment candidate or interrupt the search for an eligible parent.
func TestGPOSMarkAttachmentTypeFiltersMarkAttachmentTraversal(t *testing.T) {
	anchor := &gposMarkBaseAnchor{X: 30, Y: 40}
	markRecord := func() gposMarkBaseRecord {
		return gposMarkBaseRecord{Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}}
	}
	newFlags := func() gposPairLookup {
		glyphClasses := make([]uint16, 6)
		glyphClasses[1] = 1 // Base.
		glyphClasses[2] = 3 // Mark with a nonmatching attachment class.
		glyphClasses[3] = 3 // Eligible mark.
		glyphClasses[4] = 3 // Eligible mark.
		markAttachClasses := make([]uint16, 6)
		markAttachClasses[2] = 2
		markAttachClasses[3] = 1
		markAttachClasses[4] = 1
		return gposPairLookup{
			lookupFlag: 0x0100, // MarkAttachmentType = 1.
			glyphDefinition: &gposGlyphDefinition{
				glyphClasses:          glyphClasses,
				markAttachClasses:     markAttachClasses,
				hasGlyphClassDef:      true,
				hasMarkAttachClassDef: true,
			},
		}
	}
	newClusters := func() []ShapedCluster {
		return []ShapedCluster{
			{GlyphID: 1, Text: "base-or-ligature", HasGlyph: true, Advance: 500, LigatureComponents: []string{"a"}},
			{GlyphID: 2, Text: "filtered-mark", HasGlyph: true, Advance: 0, XOffset: 7, YOffset: 8},
			{GlyphID: 3, Text: "eligible-mark-one", HasGlyph: true, Advance: 0},
			{GlyphID: 4, Text: "eligible-mark-two", HasGlyph: true, Advance: 0},
		}
	}
	assertFiltered := func(t *testing.T, clusters []ShapedCluster) {
		t.Helper()
		if len(clusters) != 4 || clusters[1].GlyphID != 2 ||
			clusters[1].Text != "filtered-mark" || clusters[1].XOffset != 7 ||
			clusters[1].YOffset != 8 || clusters[1].Advance != 0 {
			t.Fatalf("filtered mark was changed or consumed: %#v", clusters)
		}
	}

	t.Run("MarkToBase skips filtered mark and attaches eligible marks", func(t *testing.T) {
		shaped := ShapedText{Clusters: newClusters()}
		lookup := &gposMarkBaseLookup{
			marks:      map[uint16]gposMarkBaseRecord{2: markRecord(), 3: markRecord(), 4: markRecord()},
			bases:      map[uint16][]*gposMarkBaseAnchor{1: {anchor}},
			classCount: 1,
		}
		flags := newFlags()
		if err := applyOpenTypeMarkToBaseWithLookup(&shaped, lookup, &flags, 1); err != nil {
			t.Fatalf("apply MarkToBase with MarkAttachmentType: %v", err)
		}
		assertFiltered(t, shaped.Clusters)
		for _, index := range []int{2, 3} {
			if shaped.Clusters[index].XOffset != -475 || shaped.Clusters[index].YOffset != 34 {
				t.Errorf("eligible mark %d offset = (%v,%v), want (-475,34)", index, shaped.Clusters[index].XOffset, shaped.Clusters[index].YOffset)
			}
		}
	})

	t.Run("MarkToLigature skips filtered mark and attaches eligible marks", func(t *testing.T) {
		shaped := ShapedText{Clusters: newClusters()}
		lookup := &gposMarkLigatureLookup{
			marks: map[uint16]gposMarkBaseRecord{2: markRecord(), 3: markRecord(), 4: markRecord()},
			ligatures: map[uint16]gposMarkLigatureAttach{
				1: {Components: [][]*gposMarkBaseAnchor{{anchor}}},
			},
			classCount: 1,
		}
		flags := newFlags()
		if err := applyOpenTypeMarkToLigatureWithLookup(&shaped, lookup, &flags, 1); err != nil {
			t.Fatalf("apply MarkToLigature with MarkAttachmentType: %v", err)
		}
		assertFiltered(t, shaped.Clusters)
		for _, index := range []int{2, 3} {
			if shaped.Clusters[index].XOffset != -475 || shaped.Clusters[index].YOffset != 34 {
				t.Errorf("eligible mark %d offset = (%v,%v), want (-475,34)", index, shaped.Clusters[index].XOffset, shaped.Clusters[index].YOffset)
			}
		}
	})

	t.Run("MarkToMark skips filtered intermediate mark when finding parent", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 4, Text: "parent-mark", HasGlyph: true, Advance: 0, XOffset: 10, YOffset: 20},
			{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, Advance: 0, XOffset: 7, YOffset: 8},
			{GlyphID: 3, Text: "child-mark", HasGlyph: true, Advance: 0, XOffset: 1, YOffset: 2},
		}}
		lookup := &gposMarkMarkLookup{
			marks:      map[uint16]gposMarkBaseRecord{2: markRecord(), 3: markRecord(), 4: markRecord()},
			mark2:      map[uint16][]*gposMarkBaseAnchor{4: {anchor}},
			classCount: 1,
		}
		flags := newFlags()
		if err := applyOpenTypeMarkToMarkWithLookup(&shaped, lookup, &flags, 1); err != nil {
			t.Fatalf("apply MarkToMark with MarkAttachmentType: %v", err)
		}
		filtered := shaped.Clusters[1]
		if filtered.GlyphID != 2 || filtered.Text != "filtered-intermediate-mark" ||
			filtered.XOffset != 7 || filtered.YOffset != 8 || filtered.Advance != 0 {
			t.Fatalf("filtered intermediate mark was changed or consumed: %+v", filtered)
		}
		child := shaped.Clusters[2]
		// MarkToMark replaces the child's initial placement with the resolved
		// parent-origin plus anchor displacement.
		if child.XOffset != 35 || child.YOffset != 54 {
			t.Fatalf("child mark offset = (%v,%v), want (35,54)", child.XOffset, child.YOffset)
		}
	})
}

// TestSFNTShaperGPOSMarkToMarkMarkAttachmentTypeFromGDEF exercises parsed
// GDEF attachment classes during the complete GPOS MarkToMark lookup path.
func TestSFNTShaperGPOSMarkToMarkMarkAttachmentTypeFromGDEF(t *testing.T) {
	gpos := make([]byte, 106)
	binary.BigEndian.PutUint16(gpos[0:], 1)
	binary.BigEndian.PutUint16(gpos[4:], 10)
	binary.BigEndian.PutUint16(gpos[6:], 30)
	binary.BigEndian.PutUint16(gpos[8:], 44)
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 1)
	binary.BigEndian.PutUint16(gpos[28:], 0)
	binary.BigEndian.PutUint16(gpos[30:], 1)
	copy(gpos[32:36], "mark")
	binary.BigEndian.PutUint16(gpos[36:], 8)
	binary.BigEndian.PutUint16(gpos[40:], 1)
	binary.BigEndian.PutUint16(gpos[42:], 0)
	binary.BigEndian.PutUint16(gpos[44:], 1)
	binary.BigEndian.PutUint16(gpos[46:], 4)
	binary.BigEndian.PutUint16(gpos[48:], 6)      // MarkToMark lookup.
	binary.BigEndian.PutUint16(gpos[50:], 0x0100) // MarkAttachmentType = 1.
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 8)
	sub := gpos[56:]
	binary.BigEndian.PutUint16(sub[0:], 1)
	binary.BigEndian.PutUint16(sub[2:], 12)
	binary.BigEndian.PutUint16(sub[4:], 20)
	binary.BigEndian.PutUint16(sub[6:], 1)
	binary.BigEndian.PutUint16(sub[8:], 28)
	binary.BigEndian.PutUint16(sub[10:], 40)
	binary.BigEndian.PutUint16(sub[12:], 1)
	binary.BigEndian.PutUint16(sub[14:], 1)
	binary.BigEndian.PutUint16(sub[16:], 3) // Child mark glyph.
	binary.BigEndian.PutUint16(sub[20:], 1)
	binary.BigEndian.PutUint16(sub[22:], 1)
	binary.BigEndian.PutUint16(sub[24:], 4) // Eligible parent mark glyph.
	binary.BigEndian.PutUint16(sub[28:], 1)
	binary.BigEndian.PutUint16(sub[30:], 0)
	binary.BigEndian.PutUint16(sub[32:], 6)
	binary.BigEndian.PutUint16(sub[34:], 1)
	binary.BigEndian.PutUint16(sub[36:], 3)
	binary.BigEndian.PutUint16(sub[38:], 4)
	binary.BigEndian.PutUint16(sub[40:], 1)
	binary.BigEndian.PutUint16(sub[42:], 4)
	binary.BigEndian.PutUint16(sub[44:], 1)
	binary.BigEndian.PutUint16(sub[46:], 10)
	binary.BigEndian.PutUint16(sub[48:], 20)

	// GDEF 1.0: glyphs 2, 3, and 4 are marks. Glyph 2 has
	// attachment class 2 and must be skipped; glyphs 3 and 4 use class 1.
	gdef := make([]byte, 38)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	binary.BigEndian.PutUint16(gdef[4:], 12)  // GlyphClassDef.
	binary.BigEndian.PutUint16(gdef[10:], 26) // MarkAttachClassDef.
	binary.BigEndian.PutUint16(gdef[12:], 1)  // GlyphClassDef format 1.
	binary.BigEndian.PutUint16(gdef[14:], 1)  // First glyph.
	binary.BigEndian.PutUint16(gdef[16:], 4)  // Four glyphs.
	binary.BigEndian.PutUint16(gdef[18:], 1)  // Glyph 1: base.
	binary.BigEndian.PutUint16(gdef[20:], 3)  // Glyph 2: mark.
	binary.BigEndian.PutUint16(gdef[22:], 3)  // Glyph 3: mark.
	binary.BigEndian.PutUint16(gdef[24:], 3)  // Glyph 4: mark.
	binary.BigEndian.PutUint16(gdef[26:], 1)  // MarkAttachClassDef format 1.
	binary.BigEndian.PutUint16(gdef[28:], 2)  // First mark glyph.
	binary.BigEndian.PutUint16(gdef[30:], 3)  // Three glyphs.
	binary.BigEndian.PutUint16(gdef[32:], 2)  // Glyph 2: filtered class.
	binary.BigEndian.PutUint16(gdef[34:], 1)  // Glyph 3: eligible class.
	binary.BigEndian.PutUint16(gdef[36:], 1)  // Glyph 4: eligible class.

	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:], 5)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 5)
	hmtx := make([]byte, 20)
	for i := 0; i < 5; i++ {
		binary.BigEndian.PutUint16(hmtx[i*4:], 500)
	}

	data := make([]byte, 0, len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, Text: "parent-mark", HasGlyph: true, Advance: 0, XOffset: 10, YOffset: 20},
		{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, Advance: 0, XOffset: 7, YOffset: 8},
		{GlyphID: 3, Text: "child-mark", HasGlyph: true, Advance: 0, XOffset: 1, YOffset: 2},
	}}
	if err := (SFNTShaper{Font: &FontContainer{data: data, tables: tables}}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply parsed GPOS MarkToMark with GDEF MarkAttachmentType: %v", err)
	}
	filtered := shaped.Clusters[1]
	if filtered.GlyphID != 2 || filtered.Text != "filtered-intermediate-mark" ||
		filtered.XOffset != 7 || filtered.YOffset != 8 || filtered.Advance != 0 {
		t.Fatalf("parsed GDEF filtered mark changed: %+v", filtered)
	}
	child := shaped.Clusters[2]
	if child.XOffset != 17 || child.YOffset != 36 || child.Advance != 0 {
		t.Fatalf("parsed GDEF child mark = %+v, want offsets (17,36) from parent-origin anchor replacement and unchanged advance", child)
	}
}

// TestSFNTShaperGPOSMarkToBaseAndLigatureMarkAttachmentTypeFromGDEF verifies
// parsed GDEF attachment filtering through the complete SFNT GPOS lookup path.
func TestSFNTShaperGPOSMarkToBaseAndLigatureMarkAttachmentTypeFromGDEF(t *testing.T) {
	newGDEF := func() []byte {
		gdef := make([]byte, 38)
		binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
		binary.BigEndian.PutUint16(gdef[4:], 12)
		binary.BigEndian.PutUint16(gdef[10:], 26)
		binary.BigEndian.PutUint16(gdef[12:], 1)
		binary.BigEndian.PutUint16(gdef[14:], 1)
		binary.BigEndian.PutUint16(gdef[16:], 4)
		binary.BigEndian.PutUint16(gdef[18:], 1)
		binary.BigEndian.PutUint16(gdef[20:], 3)
		binary.BigEndian.PutUint16(gdef[22:], 3)
		binary.BigEndian.PutUint16(gdef[24:], 3)
		binary.BigEndian.PutUint16(gdef[26:], 1)
		binary.BigEndian.PutUint16(gdef[28:], 2)
		binary.BigEndian.PutUint16(gdef[30:], 3)
		binary.BigEndian.PutUint16(gdef[32:], 2)
		binary.BigEndian.PutUint16(gdef[34:], 1)
		binary.BigEndian.PutUint16(gdef[36:], 1)
		return gdef
	}
	newFont := func(gpos []byte) *FontContainer {
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		hhea := make([]byte, 36)
		binary.BigEndian.PutUint16(hhea[34:], 5)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 5)
		hmtx := make([]byte, 20)
		for i := 0; i < 5; i++ {
			binary.BigEndian.PutUint16(hmtx[i*4:], 500)
		}
		data := make([]byte, 0, len(gpos)+38+len(head)+len(hhea)+len(maxp)+len(hmtx))
		tables := make(map[string]FontTable)
		appendTable := func(tag string, table []byte) {
			offset := uint32(len(data))
			data = append(data, table...)
			tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
		}
		appendTable("GPOS", gpos)
		appendTable("GDEF", newGDEF())
		appendTable("head", head)
		appendTable("hhea", hhea)
		appendTable("maxp", maxp)
		appendTable("hmtx", hmtx)
		return &FontContainer{data: data, tables: tables}
	}

	t.Run("MarkToBase skips filtered mark", func(t *testing.T) {
		gpos := make([]byte, 106)
		binary.BigEndian.PutUint16(gpos[0:], 1)
		binary.BigEndian.PutUint16(gpos[4:], 10)
		binary.BigEndian.PutUint16(gpos[6:], 30)
		binary.BigEndian.PutUint16(gpos[8:], 44)
		binary.BigEndian.PutUint16(gpos[10:], 1)
		copy(gpos[12:16], "DFLT")
		binary.BigEndian.PutUint16(gpos[16:], 8)
		binary.BigEndian.PutUint16(gpos[18:], 4)
		binary.BigEndian.PutUint16(gpos[24:], 0xffff)
		binary.BigEndian.PutUint16(gpos[26:], 1)
		binary.BigEndian.PutUint16(gpos[30:], 1)
		copy(gpos[32:36], "mark")
		binary.BigEndian.PutUint16(gpos[36:], 8)
		binary.BigEndian.PutUint16(gpos[40:], 1)
		binary.BigEndian.PutUint16(gpos[44:], 1)
		binary.BigEndian.PutUint16(gpos[46:], 4)
		binary.BigEndian.PutUint16(gpos[48:], 4)
		binary.BigEndian.PutUint16(gpos[50:], 0x0100)
		binary.BigEndian.PutUint16(gpos[52:], 1)
		binary.BigEndian.PutUint16(gpos[54:], 8)
		sub := gpos[56:]
		binary.BigEndian.PutUint16(sub[0:], 1)
		binary.BigEndian.PutUint16(sub[2:], 12)
		binary.BigEndian.PutUint16(sub[4:], 20)
		binary.BigEndian.PutUint16(sub[6:], 1)
		binary.BigEndian.PutUint16(sub[8:], 28)
		binary.BigEndian.PutUint16(sub[10:], 40)
		binary.BigEndian.PutUint16(sub[12:], 1)
		binary.BigEndian.PutUint16(sub[14:], 1)
		binary.BigEndian.PutUint16(sub[16:], 3) // Eligible mark glyph.
		binary.BigEndian.PutUint16(sub[20:], 1)
		binary.BigEndian.PutUint16(sub[22:], 1)
		binary.BigEndian.PutUint16(sub[24:], 1) // Base glyph.
		binary.BigEndian.PutUint16(sub[28:], 1)
		binary.BigEndian.PutUint16(sub[30:], 0)
		binary.BigEndian.PutUint16(sub[32:], 6)
		binary.BigEndian.PutUint16(sub[34:], 1)
		binary.BigEndian.PutUint16(sub[36:], 5)
		binary.BigEndian.PutUint16(sub[38:], 6)
		binary.BigEndian.PutUint16(sub[40:], 1)
		binary.BigEndian.PutUint16(sub[42:], 4)
		binary.BigEndian.PutUint16(sub[44:], 1)
		binary.BigEndian.PutUint16(sub[46:], 30)
		binary.BigEndian.PutUint16(sub[48:], 40)

		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, Text: "base", HasGlyph: true, Advance: 500},
			{GlyphID: 2, Text: "filtered-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
			{GlyphID: 3, Text: "eligible-mark", HasGlyph: true},
		}}
		if err := (SFNTShaper{Font: newFont(gpos)}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
			t.Fatalf("apply parsed MarkToBase: %v", err)
		}
		filtered, mark := shaped.Clusters[1], shaped.Clusters[2]
		if filtered.GlyphID != 2 || filtered.Text != "filtered-mark" || filtered.XOffset != 7 || filtered.YOffset != 8 {
			t.Fatalf("filtered mark changed: %+v", filtered)
		}
		if mark.XOffset != -475 || mark.YOffset != 34 || mark.Advance != 0 {
			t.Fatalf("eligible mark = %+v, want offsets (-475,34) and unchanged advance", mark)
		}
	})

	t.Run("MarkToLigature skips filtered mark", func(t *testing.T) {
		gpos := make([]byte, 118)
		binary.BigEndian.PutUint16(gpos[0:], 1)
		binary.BigEndian.PutUint16(gpos[4:], 10)
		binary.BigEndian.PutUint16(gpos[6:], 30)
		binary.BigEndian.PutUint16(gpos[8:], 44)
		binary.BigEndian.PutUint16(gpos[10:], 1)
		copy(gpos[12:16], "DFLT")
		binary.BigEndian.PutUint16(gpos[16:], 8)
		binary.BigEndian.PutUint16(gpos[18:], 4)
		binary.BigEndian.PutUint16(gpos[24:], 0xffff)
		binary.BigEndian.PutUint16(gpos[26:], 1)
		binary.BigEndian.PutUint16(gpos[30:], 1)
		copy(gpos[32:36], "mark")
		binary.BigEndian.PutUint16(gpos[36:], 8)
		binary.BigEndian.PutUint16(gpos[40:], 1)
		binary.BigEndian.PutUint16(gpos[44:], 1)
		binary.BigEndian.PutUint16(gpos[46:], 4)
		binary.BigEndian.PutUint16(gpos[48:], 5)
		binary.BigEndian.PutUint16(gpos[50:], 0x0100)
		binary.BigEndian.PutUint16(gpos[52:], 1)
		binary.BigEndian.PutUint16(gpos[54:], 8)
		sub := gpos[56:]
		binary.BigEndian.PutUint16(sub[0:], 1)
		binary.BigEndian.PutUint16(sub[2:], 12)
		binary.BigEndian.PutUint16(sub[4:], 20)
		binary.BigEndian.PutUint16(sub[6:], 1)
		binary.BigEndian.PutUint16(sub[8:], 28)
		binary.BigEndian.PutUint16(sub[10:], 40)
		binary.BigEndian.PutUint16(sub[12:], 1)
		binary.BigEndian.PutUint16(sub[14:], 1)
		binary.BigEndian.PutUint16(sub[16:], 3)
		binary.BigEndian.PutUint16(sub[20:], 1)
		binary.BigEndian.PutUint16(sub[22:], 1)
		binary.BigEndian.PutUint16(sub[24:], 1)
		binary.BigEndian.PutUint16(sub[28:], 1)
		binary.BigEndian.PutUint16(sub[30:], 0)
		binary.BigEndian.PutUint16(sub[32:], 6)
		binary.BigEndian.PutUint16(sub[34:], 1)
		binary.BigEndian.PutUint16(sub[36:], 5)
		binary.BigEndian.PutUint16(sub[38:], 6)
		binary.BigEndian.PutUint16(sub[40:], 1)
		binary.BigEndian.PutUint16(sub[42:], 4)
		binary.BigEndian.PutUint16(sub[44:], 2)  // Two ligature components.
		binary.BigEndian.PutUint16(sub[46:], 6)  // First component anchor.
		binary.BigEndian.PutUint16(sub[48:], 12) // Final component anchor.
		binary.BigEndian.PutUint16(sub[50:], 1)
		binary.BigEndian.PutUint16(sub[52:], 10)
		binary.BigEndian.PutUint16(sub[54:], 20)
		binary.BigEndian.PutUint16(sub[56:], 1)
		binary.BigEndian.PutUint16(sub[58:], 30)
		binary.BigEndian.PutUint16(sub[60:], 40)

		parsed, err := parseOpenTypeMarkToLigaturePositioning(sub, 5)
		if err != nil {
			t.Fatalf("parse MarkToLigature fixture: %v", err)
		}
		attach, ok := parsed.ligatures[1]
		if !ok || len(attach.Components) != 2 ||
			attach.Components[0][0] == nil || attach.Components[0][0].X != 10 || attach.Components[0][0].Y != 20 ||
			attach.Components[1][0] == nil || attach.Components[1][0].X != 30 || attach.Components[1][0].Y != 40 {
			t.Fatalf("parsed ligature attachment = %+v, want two components with anchors (10,20) and (30,40)", attach)
		}

		font := newFont(gpos)
		// Glyph 1 is a ligature in this subtest. Keep the GDEF GlyphClassDef
		// semantically valid rather than inheriting the base-glyph class used
		// by the MarkToBase sibling fixture.
		gdefOffset := int(font.tables["GDEF"].Offset)
		binary.BigEndian.PutUint16(font.data[gdefOffset+18:], 2)

		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, Text: "ligature", HasGlyph: true, Advance: 500, LigatureComponents: []string{"f", "i"}},
			{GlyphID: 2, Text: "filtered-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
			{GlyphID: 3, Text: "eligible-mark", HasGlyph: true},
		}}
		if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
			t.Fatalf("apply parsed MarkToLigature: %v", err)
		}
		filtered, mark := shaped.Clusters[1], shaped.Clusters[2]
		if filtered.GlyphID != 2 || filtered.Text != "filtered-mark" || filtered.XOffset != 7 || filtered.YOffset != 8 {
			t.Fatalf("filtered mark changed: %+v", filtered)
		}
		if mark.XOffset != -475 || mark.YOffset != 34 || mark.Advance != 0 {
			t.Fatalf("eligible mark = %+v, want offsets (-475,34) and unchanged advance", mark)
		}
	})

	t.Run("parsed ContextPos invokes GDEF-filtered MarkToBase", func(t *testing.T) {
		gpos := buildContextualMarkToBaseGPOS(t, 7)
		font := newFont(gpos)
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, Text: "base", HasGlyph: true, Advance: 500},
			{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
			{GlyphID: 3, Text: "eligible-mark", HasGlyph: true},
			{GlyphID: 4, Text: "trailing-context", HasGlyph: true},
		}}
		if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
			t.Fatalf("apply parsed ContextPos with nested MarkToBase: %v", err)
		}
		if got := shaped.Clusters[1]; got.GlyphID != 2 || got.Text != "filtered-intermediate-mark" || got.XOffset != 7 || got.YOffset != 8 {
			t.Fatalf("ContextPos filtered mark changed: %+v", got)
		}
		if got := shaped.Clusters[2]; got.XOffset != -475 || got.YOffset != 34 || got.Advance != 0 {
			t.Fatalf("ContextPos eligible mark = %+v, want offsets (-475,34)", got)
		}
	})

	t.Run("parsed ChainContextPos honors backtrack and lookahead", func(t *testing.T) {
		t.Run("matching backtrack and lookahead", func(t *testing.T) {
			gpos := buildContextualMarkToBaseGPOS(t, 8)
			font := newFont(gpos)
			shaped := ShapedText{Clusters: []ShapedCluster{
				{GlyphID: 1, Text: "backtrack-base", HasGlyph: true, Advance: 500},
				{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
				{GlyphID: 3, Text: "eligible-mark", HasGlyph: true},
				{GlyphID: 4, Text: "lookahead-glyph", HasGlyph: true},
			}}
			if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
				t.Fatalf("apply parsed ChainContextPos: %v", err)
			}
			if got := shaped.Clusters[1]; got.XOffset != 7 || got.YOffset != 8 {
				t.Fatalf("ChainContextPos filtered mark changed: %+v", got)
			}
			if got := shaped.Clusters[2]; got.XOffset != -475 || got.YOffset != 34 {
				t.Fatalf("ChainContextPos eligible mark = %+v, want offsets (-475,34)", got)
			}
		})
		t.Run("lookahead mismatch prevents nested attachment", func(t *testing.T) {
			gpos := buildContextualMarkToBaseGPOS(t, 8)
			font := newFont(gpos)
			shaped := ShapedText{Clusters: []ShapedCluster{
				{GlyphID: 1, Text: "backtrack-base", HasGlyph: true, Advance: 500},
				{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
				{GlyphID: 3, Text: "eligible-mark", HasGlyph: true},
				{GlyphID: 0, Text: "wrong-lookahead", HasGlyph: true},
			}}
			if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
				t.Fatalf("apply parsed ChainContextPos with mismatched lookahead: %v", err)
			}
			if got := shaped.Clusters[2]; got.XOffset != 0 || got.YOffset != 0 {
				t.Fatalf("ChainContextPos applied nested attachment despite lookahead mismatch: %+v", got)
			}
		})
	})

	t.Run("parsed ContextPos invokes GDEF-filtered MarkToMark", func(t *testing.T) {
		gpos := buildContextualMarkToBaseGPOS(t, 7)
		// The helper's nested lookup is a 50-byte MarkToBase subtable. Its
		// directory layout is shared by this compact MarkToMark fixture.
		lookupListStart := 44
		nestedLookupStart := lookupListStart + 6 + 26
		binary.BigEndian.PutUint16(gpos[nestedLookupStart:], 6)
		sub := gpos[nestedLookupStart+8 : nestedLookupStart+8+50]
		for i := range sub {
			sub[i] = 0
		}
		binary.BigEndian.PutUint16(sub[0:], 1)
		binary.BigEndian.PutUint16(sub[2:], 12)  // MarkCoverage.
		binary.BigEndian.PutUint16(sub[4:], 20)  // Mark2Coverage.
		binary.BigEndian.PutUint16(sub[6:], 1)   // ClassCount.
		binary.BigEndian.PutUint16(sub[8:], 28)  // MarkArray.
		binary.BigEndian.PutUint16(sub[10:], 40) // Mark2Array.
		binary.BigEndian.PutUint16(sub[12:], 1)
		binary.BigEndian.PutUint16(sub[14:], 1)
		binary.BigEndian.PutUint16(sub[16:], 3) // Child mark.
		binary.BigEndian.PutUint16(sub[20:], 1)
		binary.BigEndian.PutUint16(sub[22:], 1)
		binary.BigEndian.PutUint16(sub[24:], 4) // Parent mark.
		binary.BigEndian.PutUint16(sub[28:], 1)
		binary.BigEndian.PutUint16(sub[30:], 0)
		binary.BigEndian.PutUint16(sub[32:], 6)
		binary.BigEndian.PutUint16(sub[34:], 1)
		binary.BigEndian.PutUint16(sub[36:], 2)
		binary.BigEndian.PutUint16(sub[38:], 3) // Child anchor (2,3).
		binary.BigEndian.PutUint16(sub[40:], 1)
		binary.BigEndian.PutUint16(sub[42:], 4)
		binary.BigEndian.PutUint16(sub[44:], 1)
		binary.BigEndian.PutUint16(sub[46:], 4)
		binary.BigEndian.PutUint16(sub[48:], 6) // Parent anchor (4,6).

		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 4, Text: "parent-mark", HasGlyph: true, XOffset: 10, YOffset: 20},
			{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
			{GlyphID: 3, Text: "child-mark", HasGlyph: true, XOffset: 1, YOffset: 2},
		}}
		if err := (SFNTShaper{Font: newFont(gpos)}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
			t.Fatalf("apply parsed ContextPos with nested MarkToMark: %v", err)
		}
		if got := shaped.Clusters[1]; got.GlyphID != 2 || got.Text != "filtered-intermediate-mark" ||
			got.XOffset != 7 || got.YOffset != 8 {
			t.Fatalf("ContextPos changed filtered intermediate mark: %+v", got)
		}
		if got := shaped.Clusters[2]; got.XOffset != 12 || got.YOffset != 23 || got.Advance != 0 {
			t.Fatalf("ContextPos child mark = %+v, want offsets (12,23) with prior placement replaced", got)
		}
	})

	t.Run("parsed ChainContextPos invokes GDEF-filtered MarkToMark", func(t *testing.T) {
		gpos := buildContextualMarkToBaseGPOS(t, 8)
		// ChainContextPos format 3 has a 38-byte contextual subtable;
		// replace its nested MarkToBase with MarkToMark and retarget the
		// backtrack/input/lookahead coverages to parent/child/trailing glyphs.
		nestedLookupStart := 44 + 6 + 8 + 38
		binary.BigEndian.PutUint16(gpos[nestedLookupStart:], 6)
		sub := gpos[nestedLookupStart+8 : nestedLookupStart+8+50]
		for i := range sub {
			sub[i] = 0
		}
		binary.BigEndian.PutUint16(sub[0:], 1)
		binary.BigEndian.PutUint16(sub[2:], 12)
		binary.BigEndian.PutUint16(sub[4:], 20)
		binary.BigEndian.PutUint16(sub[6:], 1)
		binary.BigEndian.PutUint16(sub[8:], 28)
		binary.BigEndian.PutUint16(sub[10:], 40)
		binary.BigEndian.PutUint16(sub[12:], 1)
		binary.BigEndian.PutUint16(sub[14:], 1)
		binary.BigEndian.PutUint16(sub[16:], 3)
		binary.BigEndian.PutUint16(sub[20:], 1)
		binary.BigEndian.PutUint16(sub[22:], 1)
		binary.BigEndian.PutUint16(sub[24:], 4)
		binary.BigEndian.PutUint16(sub[28:], 1)
		binary.BigEndian.PutUint16(sub[30:], 0)
		binary.BigEndian.PutUint16(sub[32:], 6)
		binary.BigEndian.PutUint16(sub[34:], 1)
		binary.BigEndian.PutUint16(sub[36:], 2)
		binary.BigEndian.PutUint16(sub[38:], 3)
		binary.BigEndian.PutUint16(sub[40:], 1)
		binary.BigEndian.PutUint16(sub[42:], 4)
		binary.BigEndian.PutUint16(sub[44:], 1)
		binary.BigEndian.PutUint16(sub[46:], 4)
		binary.BigEndian.PutUint16(sub[48:], 6)

		// The chain rule must skip glyph 2 in its backtrack scan, while the
		// nested MarkToMark lookup independently skips the same mark when
		// searching for its parent.
		contextSubtable := gpos[58 : 58+38]
		binary.BigEndian.PutUint16(contextSubtable[24:], 4) // Backtrack coverage glyph.
		binary.BigEndian.PutUint16(contextSubtable[30:], 3) // Input coverage child mark.
		binary.BigEndian.PutUint16(contextSubtable[36:], 1) // Lookahead coverage glyph.

		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 4, Text: "parent-mark", HasGlyph: true, XOffset: 10, YOffset: 20},
			{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
			{GlyphID: 3, Text: "child-mark", HasGlyph: true, XOffset: 1, YOffset: 2},
			{GlyphID: 1, Text: "lookahead", HasGlyph: true},
		}}
		if err := (SFNTShaper{Font: newFont(gpos)}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
			t.Fatalf("apply parsed ChainContextPos with nested MarkToMark: %v", err)
		}
		if got := shaped.Clusters[1]; got.GlyphID != 2 || got.Text != "filtered-intermediate-mark" ||
			got.XOffset != 7 || got.YOffset != 8 {
			t.Fatalf("ChainContextPos changed filtered intermediate mark: %+v", got)
		}
		if got := shaped.Clusters[2]; got.XOffset != 12 || got.YOffset != 23 || got.Advance != 0 {
			t.Fatalf("ChainContextPos child mark = %+v, want offsets (12,23) with prior placement replaced", got)
		}
	})

	for _, tc := range []struct {
		name       string
		lookupType uint16
	}{
		{name: "parsed ContextPos invokes GDEF-filtered MarkToLigature", lookupType: 7},
		{name: "parsed ChainContextPos invokes GDEF-filtered MarkToLigature", lookupType: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gpos := buildContextualMarkToLigatureGPOS(t, tc.lookupType)
			font := newFont(gpos)
			// Glyph 1 is a ligature, not a base; retain the shared mark
			// classes and attachment classes for glyphs 2 and 3.
			gdefOffset := int(font.tables["GDEF"].Offset)
			binary.BigEndian.PutUint16(font.data[gdefOffset+18:], 2)
			clusters := []ShapedCluster{
				{GlyphID: 1, Text: "ligature", HasGlyph: true, Advance: 500, LigatureComponents: []string{"f", "i"}},
				{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
				{GlyphID: 3, Text: "eligible-mark", HasGlyph: true},
			}
			if tc.lookupType == 8 {
				clusters = append(clusters, ShapedCluster{GlyphID: 4, Text: "lookahead", HasGlyph: true})
			}
			shaped := ShapedText{Clusters: clusters}
			if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
				t.Fatalf("apply parsed contextual MarkToLigature: %v", err)
			}
			filtered := shaped.Clusters[1]
			if filtered.GlyphID != 2 || filtered.Text != "filtered-intermediate-mark" ||
				filtered.XOffset != 7 || filtered.YOffset != 8 {
				t.Fatalf("contextual MarkToLigature changed filtered mark: %+v", filtered)
			}
			mark := shaped.Clusters[2]
			if mark.XOffset != -475 || mark.YOffset != 34 || mark.Advance != 0 {
				t.Fatalf("contextual MarkToLigature mark = %+v, want final-component offsets (-475,34) and unchanged advance", mark)
			}
		})
	}

}

// TestSFNTShaperGPOSContextualMultipleLookupRecords preserves record order
// across independently parsed MarkToBase lookups at distinct input positions.
func TestSFNTShaperGPOSContextualMultipleLookupRecords(t *testing.T) {
	markBase := func(markGlyph, baseGlyph uint16, markX, markY, baseX, baseY int16) []byte {
		sub := make([]byte, 50)
		binary.BigEndian.PutUint16(sub[0:], 1)
		binary.BigEndian.PutUint16(sub[2:], 12)
		binary.BigEndian.PutUint16(sub[4:], 20)
		binary.BigEndian.PutUint16(sub[6:], 1)
		binary.BigEndian.PutUint16(sub[8:], 28)
		binary.BigEndian.PutUint16(sub[10:], 40)
		binary.BigEndian.PutUint16(sub[12:], 1)
		binary.BigEndian.PutUint16(sub[14:], 1)
		binary.BigEndian.PutUint16(sub[16:], markGlyph)
		binary.BigEndian.PutUint16(sub[20:], 1)
		binary.BigEndian.PutUint16(sub[22:], 1)
		binary.BigEndian.PutUint16(sub[24:], baseGlyph)
		binary.BigEndian.PutUint16(sub[28:], 1)
		binary.BigEndian.PutUint16(sub[30:], 0)
		binary.BigEndian.PutUint16(sub[32:], 6)
		binary.BigEndian.PutUint16(sub[34:], 1)
		binary.BigEndian.PutUint16(sub[36:], uint16(markX))
		binary.BigEndian.PutUint16(sub[38:], uint16(markY))
		binary.BigEndian.PutUint16(sub[40:], 1)
		binary.BigEndian.PutUint16(sub[42:], 4)
		binary.BigEndian.PutUint16(sub[44:], 1)
		binary.BigEndian.PutUint16(sub[46:], uint16(baseX))
		binary.BigEndian.PutUint16(sub[48:], uint16(baseY))
		return sub
	}
	// ContextPos format 3: five input coverages and two records. The
	// records target SequenceIndex 1 and 3, respectively.
	context := make([]byte, 54)
	binary.BigEndian.PutUint16(context[0:], 3)
	binary.BigEndian.PutUint16(context[2:], 5)
	binary.BigEndian.PutUint16(context[4:], 2)
	for i := 0; i < 5; i++ {
		binary.BigEndian.PutUint16(context[6+i*2:], uint16(24+i*6))
	}
	binary.BigEndian.PutUint16(context[16:], 1)
	binary.BigEndian.PutUint16(context[18:], 1)
	binary.BigEndian.PutUint16(context[20:], 3)
	binary.BigEndian.PutUint16(context[22:], 2)
	for i, glyph := range []uint16{1, 2, 3, 4, 5} {
		off := 24 + i*6
		binary.BigEndian.PutUint16(context[off:], 1)
		binary.BigEndian.PutUint16(context[off+2:], 1)
		binary.BigEndian.PutUint16(context[off+4:], glyph)
	}
	makeLookup := func(kind uint16, flag uint16, sub []byte) []byte {
		lookup := make([]byte, 8+len(sub))
		binary.BigEndian.PutUint16(lookup[0:], kind)
		binary.BigEndian.PutUint16(lookup[2:], flag)
		binary.BigEndian.PutUint16(lookup[4:], 1)
		binary.BigEndian.PutUint16(lookup[6:], 8)
		copy(lookup[8:], sub)
		return lookup
	}
	contextLookup := makeLookup(7, 0, context)
	firstMarkLookup := makeLookup(4, 0x0100, markBase(2, 1, 5, 6, 30, 40))
	secondMarkLookup := makeLookup(4, 0x0100, markBase(4, 3, 7, 8, 50, 70))
	lookupList := make([]byte, 8+len(contextLookup)+len(firstMarkLookup)+len(secondMarkLookup))
	binary.BigEndian.PutUint16(lookupList[0:], 3)
	offset := 8
	for i, lookup := range [][]byte{contextLookup, firstMarkLookup, secondMarkLookup} {
		binary.BigEndian.PutUint16(lookupList[2+i*2:], uint16(offset))
		copy(lookupList[offset:], lookup)
		offset += len(lookup)
	}
	prefix := make([]byte, 44)
	binary.BigEndian.PutUint16(prefix[0:], 1)
	binary.BigEndian.PutUint16(prefix[4:], 10)
	binary.BigEndian.PutUint16(prefix[6:], 30)
	binary.BigEndian.PutUint16(prefix[8:], 44)
	binary.BigEndian.PutUint16(prefix[10:], 1)
	copy(prefix[12:16], "DFLT")
	binary.BigEndian.PutUint16(prefix[16:], 8)
	binary.BigEndian.PutUint16(prefix[18:], 4)
	binary.BigEndian.PutUint16(prefix[24:], 0xffff)
	binary.BigEndian.PutUint16(prefix[26:], 1)
	binary.BigEndian.PutUint16(prefix[30:], 1)
	copy(prefix[32:36], "mark")
	binary.BigEndian.PutUint16(prefix[36:], 8)
	binary.BigEndian.PutUint16(prefix[40:], 1)
	gpos := append(prefix, lookupList...)

	// GDEF format-2 class definitions: base, mark, base, mark, base;
	// both mark glyphs belong to MarkAttachmentType 1.
	gdef := make([]byte, 62)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	binary.BigEndian.PutUint16(gdef[4:], 12)
	binary.BigEndian.PutUint16(gdef[10:], 46)
	binary.BigEndian.PutUint16(gdef[12:], 2)
	binary.BigEndian.PutUint16(gdef[14:], 5)
	for i, item := range []struct{ glyph, class uint16 }{
		{1, 1}, {2, 3}, {3, 1}, {4, 3}, {5, 1},
	} {
		off := 16 + i*6
		binary.BigEndian.PutUint16(gdef[off:], item.glyph)
		binary.BigEndian.PutUint16(gdef[off+2:], item.glyph)
		binary.BigEndian.PutUint16(gdef[off+4:], item.class)
	}
	binary.BigEndian.PutUint16(gdef[46:], 2)
	binary.BigEndian.PutUint16(gdef[48:], 2)
	for i, glyph := range []uint16{2, 4} {
		off := 50 + i*6
		binary.BigEndian.PutUint16(gdef[off:], glyph)
		binary.BigEndian.PutUint16(gdef[off+2:], glyph)
		binary.BigEndian.PutUint16(gdef[off+4:], 1)
	}
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:], 5)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 6)
	hmtx := make([]byte, 24)
	for i := 0; i < 6; i++ {
		binary.BigEndian.PutUint16(hmtx[i*4:], 500)
	}
	data := make([]byte, 0, len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		tables[tag] = FontTable{Offset: uint32(len(data)), Length: uint32(len(table))}
		data = append(data, table...)
	}
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: data, tables: tables}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, Text: "base-a", HasGlyph: true, Advance: 500},
		{GlyphID: 2, Text: "mark-a", HasGlyph: true},
		{GlyphID: 3, Text: "base-b", HasGlyph: true, Advance: 600},
		{GlyphID: 4, Text: "mark-b", HasGlyph: true},
		{GlyphID: 5, Text: "trailing-base", HasGlyph: true, Advance: 700},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply parsed ContextPos with multiple PosLookupRecords: %v", err)
	}
	if got := shaped.Clusters[1]; got.XOffset != -475 || got.YOffset != 34 || got.Advance != 0 {
		t.Fatalf("first nested mark = %+v, want offsets (-475,34) and zero advance", got)
	}
	if got := shaped.Clusters[3]; got.XOffset != -557 || got.YOffset != 62 || got.Advance != 0 {
		t.Fatalf("second nested mark = %+v, want offsets (-557,62) and zero advance", got)
	}
	if shaped.Clusters[0].Advance != 500 || shaped.Clusters[2].Advance != 600 || shaped.Clusters[4].Advance != 700 {
		t.Fatalf("nested lookups changed base advances: %+v", shaped.Clusters)
	}
}

func TestSFNTShaperGPOSChainContextMultipleLookupRecords(t *testing.T) {
	markBase := func(markGlyph, baseGlyph uint16, markX, markY, baseX, baseY int16) []byte {
		sub := make([]byte, 50)
		binary.BigEndian.PutUint16(sub[0:], 1)
		binary.BigEndian.PutUint16(sub[2:], 12)
		binary.BigEndian.PutUint16(sub[4:], 20)
		binary.BigEndian.PutUint16(sub[6:], 1)
		binary.BigEndian.PutUint16(sub[8:], 28)
		binary.BigEndian.PutUint16(sub[10:], 40)
		binary.BigEndian.PutUint16(sub[12:], 1)
		binary.BigEndian.PutUint16(sub[14:], 1)
		binary.BigEndian.PutUint16(sub[16:], markGlyph)
		binary.BigEndian.PutUint16(sub[20:], 1)
		binary.BigEndian.PutUint16(sub[22:], 1)
		binary.BigEndian.PutUint16(sub[24:], baseGlyph)
		binary.BigEndian.PutUint16(sub[28:], 1)
		binary.BigEndian.PutUint16(sub[30:], 0)
		binary.BigEndian.PutUint16(sub[32:], 6)
		binary.BigEndian.PutUint16(sub[34:], 1)
		binary.BigEndian.PutUint16(sub[36:], uint16(markX))
		binary.BigEndian.PutUint16(sub[38:], uint16(markY))
		binary.BigEndian.PutUint16(sub[40:], 1)
		binary.BigEndian.PutUint16(sub[42:], 4)
		binary.BigEndian.PutUint16(sub[44:], 1)
		binary.BigEndian.PutUint16(sub[46:], uint16(baseX))
		binary.BigEndian.PutUint16(sub[48:], uint16(baseY))
		return sub
	}
	// ChainContextPos format 3: backtrack glyph 6, five input glyphs,
	// lookahead glyph 7, and two nested lookup records.
	context := make([]byte, 74)
	binary.BigEndian.PutUint16(context[0:], 3)
	binary.BigEndian.PutUint16(context[2:], 1)
	binary.BigEndian.PutUint16(context[4:], 32)
	binary.BigEndian.PutUint16(context[6:], 5)
	for i := 0; i < 5; i++ {
		binary.BigEndian.PutUint16(context[8+i*2:], uint16(38+i*6))
	}
	binary.BigEndian.PutUint16(context[18:], 1)
	binary.BigEndian.PutUint16(context[20:], 68)
	binary.BigEndian.PutUint16(context[22:], 2)
	binary.BigEndian.PutUint16(context[24:], 1)
	binary.BigEndian.PutUint16(context[26:], 1)
	binary.BigEndian.PutUint16(context[28:], 3)
	binary.BigEndian.PutUint16(context[30:], 2)
	for i, glyph := range []uint16{6, 1, 2, 3, 4, 5, 7} {
		off := 32 + i*6
		binary.BigEndian.PutUint16(context[off:], 1)
		binary.BigEndian.PutUint16(context[off+2:], 1)
		binary.BigEndian.PutUint16(context[off+4:], glyph)
	}

	makeLookup := func(kind uint16, flag uint16, sub []byte) []byte {
		lookup := make([]byte, 8+len(sub))
		binary.BigEndian.PutUint16(lookup[0:], kind)
		binary.BigEndian.PutUint16(lookup[2:], flag)
		binary.BigEndian.PutUint16(lookup[4:], 1)
		binary.BigEndian.PutUint16(lookup[6:], 8)
		copy(lookup[8:], sub)
		return lookup
	}
	contextLookup := makeLookup(8, 0, context)
	firstMarkLookup := makeLookup(4, 0x0100, markBase(2, 1, 5, 6, 30, 40))
	secondMarkLookup := makeLookup(4, 0x0100, markBase(4, 3, 7, 8, 50, 70))
	lookupList := make([]byte, 8+len(contextLookup)+len(firstMarkLookup)+len(secondMarkLookup))
	binary.BigEndian.PutUint16(lookupList[0:], 3)
	offset := 8
	for i, lookup := range [][]byte{contextLookup, firstMarkLookup, secondMarkLookup} {
		binary.BigEndian.PutUint16(lookupList[2+i*2:], uint16(offset))
		copy(lookupList[offset:], lookup)
		offset += len(lookup)
	}
	prefix := make([]byte, 44)
	binary.BigEndian.PutUint16(prefix[0:], 1)
	binary.BigEndian.PutUint16(prefix[4:], 10)
	binary.BigEndian.PutUint16(prefix[6:], 30)
	binary.BigEndian.PutUint16(prefix[8:], 44)
	binary.BigEndian.PutUint16(prefix[10:], 1)
	copy(prefix[12:16], "DFLT")
	binary.BigEndian.PutUint16(prefix[16:], 8)
	binary.BigEndian.PutUint16(prefix[18:], 4)
	binary.BigEndian.PutUint16(prefix[24:], 0xffff)
	binary.BigEndian.PutUint16(prefix[26:], 1)
	binary.BigEndian.PutUint16(prefix[30:], 1)
	copy(prefix[32:36], "mark")
	binary.BigEndian.PutUint16(prefix[36:], 8)
	binary.BigEndian.PutUint16(prefix[40:], 1)
	gpos := append(prefix, lookupList...)

	// GDEF format-2 class definitions: base, mark, base, mark, base;
	// both mark glyphs belong to MarkAttachmentType 1.
	gdef := make([]byte, 74)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	binary.BigEndian.PutUint16(gdef[4:], 12)
	binary.BigEndian.PutUint16(gdef[10:], 58)
	binary.BigEndian.PutUint16(gdef[12:], 2)
	binary.BigEndian.PutUint16(gdef[14:], 7)
	for i, item := range []struct{ glyph, class uint16 }{
		{1, 1}, {2, 3}, {3, 1}, {4, 3}, {5, 1}, {6, 1}, {7, 1},
	} {
		off := 16 + i*6
		binary.BigEndian.PutUint16(gdef[off:], item.glyph)
		binary.BigEndian.PutUint16(gdef[off+2:], item.glyph)
		binary.BigEndian.PutUint16(gdef[off+4:], item.class)
	}
	binary.BigEndian.PutUint16(gdef[58:], 2)
	binary.BigEndian.PutUint16(gdef[60:], 2)
	for i, glyph := range []uint16{2, 4} {
		off := 62 + i*6
		binary.BigEndian.PutUint16(gdef[off:], glyph)
		binary.BigEndian.PutUint16(gdef[off+2:], glyph)
		binary.BigEndian.PutUint16(gdef[off+4:], 1)
	}
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:], 5)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 8)
	hmtx := make([]byte, 32)
	for i := 0; i < 8; i++ {
		binary.BigEndian.PutUint16(hmtx[i*4:], 500)
	}
	data := make([]byte, 0, len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		tables[tag] = FontTable{Offset: uint32(len(data)), Length: uint32(len(table))}
		data = append(data, table...)
	}
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: data, tables: tables}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 6, Text: "backtrack", HasGlyph: true},
		{GlyphID: 1, Text: "base-a", HasGlyph: true, Advance: 500},
		{GlyphID: 2, Text: "mark-a", HasGlyph: true},
		{GlyphID: 3, Text: "base-b", HasGlyph: true, Advance: 600},
		{GlyphID: 4, Text: "mark-b", HasGlyph: true},
		{GlyphID: 5, Text: "trailing-base", HasGlyph: true, Advance: 700},
		{GlyphID: 7, Text: "lookahead", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply parsed ChainContextPos with multiple PosLookupRecords: %v", err)
	}
	if got := shaped.Clusters[2]; got.XOffset != -475 || got.YOffset != 34 || got.Advance != 0 {
		t.Fatalf("first nested mark = %+v, want offsets (-475,34) and zero advance", got)
	}
	if got := shaped.Clusters[4]; got.XOffset != -557 || got.YOffset != 62 || got.Advance != 0 {
		t.Fatalf("second nested mark = %+v, want offsets (-557,62) and zero advance", got)
	}
	if shaped.Clusters[1].Advance != 500 || shaped.Clusters[3].Advance != 600 || shaped.Clusters[5].Advance != 700 {
		t.Fatalf("nested lookups changed base advances: %+v", shaped.Clusters)
	}
}

// buildContextualMarkToBaseGPOS constructs a real two-lookup GPOS table.
// Lookup 0 is ContextPos/ChainContextPos and references Lookup 1, a MarkToBase
// lookup whose MarkAttachmentType skips glyph 2 and attaches glyph 3 to glyph 1.
func buildContextualMarkToBaseGPOS(t *testing.T, lookupType uint16, baseGlyph ...uint16) []byte {
	t.Helper()
	if lookupType != 7 && lookupType != 8 {
		t.Fatalf("unsupported contextual lookup type %d", lookupType)
	}
	markBase := make([]byte, 50)
	binary.BigEndian.PutUint16(markBase[0:], 1)
	binary.BigEndian.PutUint16(markBase[2:], 12)
	binary.BigEndian.PutUint16(markBase[4:], 20)
	binary.BigEndian.PutUint16(markBase[6:], 1)
	binary.BigEndian.PutUint16(markBase[8:], 28)
	binary.BigEndian.PutUint16(markBase[10:], 40)
	binary.BigEndian.PutUint16(markBase[12:], 1)
	binary.BigEndian.PutUint16(markBase[14:], 1)
	binary.BigEndian.PutUint16(markBase[16:], 3)
	binary.BigEndian.PutUint16(markBase[20:], 1)
	binary.BigEndian.PutUint16(markBase[22:], 1)
	binary.BigEndian.PutUint16(markBase[24:], 1)
	if len(baseGlyph) > 0 {
		binary.BigEndian.PutUint16(markBase[24:], baseGlyph[0])
	}
	binary.BigEndian.PutUint16(markBase[28:], 1)
	binary.BigEndian.PutUint16(markBase[30:], 0)
	binary.BigEndian.PutUint16(markBase[32:], 6)
	binary.BigEndian.PutUint16(markBase[34:], 1)
	binary.BigEndian.PutUint16(markBase[36:], 5)
	binary.BigEndian.PutUint16(markBase[38:], 6)
	binary.BigEndian.PutUint16(markBase[40:], 1)
	binary.BigEndian.PutUint16(markBase[42:], 4)
	binary.BigEndian.PutUint16(markBase[44:], 1)
	binary.BigEndian.PutUint16(markBase[46:], 30)
	binary.BigEndian.PutUint16(markBase[48:], 40)

	var contextual []byte
	if lookupType == 7 {
		// ContextPos format 3: one input Coverage (glyph 3), one
		// PosLookupRecord targeting nested LookupList index 1.
		contextual = make([]byte, 18)
		binary.BigEndian.PutUint16(contextual[0:], 3)
		binary.BigEndian.PutUint16(contextual[2:], 1)
		binary.BigEndian.PutUint16(contextual[4:], 1)
		binary.BigEndian.PutUint16(contextual[6:], 12)
		binary.BigEndian.PutUint16(contextual[8:], 0)
		binary.BigEndian.PutUint16(contextual[10:], 1)
		binary.BigEndian.PutUint16(contextual[12:], 1)
		binary.BigEndian.PutUint16(contextual[14:], 1)
		binary.BigEndian.PutUint16(contextual[16:], 3)
	} else {
		// ChainContextPos format 3: nearest-first backtrack uses the
		// post-GSUB base glyph, followed by input glyph 3 and lookahead 4.
		contextual = make([]byte, 38)
		backtrackGlyph := uint16(1)
		if len(baseGlyph) > 0 {
			backtrackGlyph = baseGlyph[0]
		}
		lookaheadGlyph := uint16(4)
		if len(baseGlyph) > 1 {
			lookaheadGlyph = baseGlyph[1]
		}
		binary.BigEndian.PutUint16(contextual[0:], 3)
		binary.BigEndian.PutUint16(contextual[2:], 1)
		binary.BigEndian.PutUint16(contextual[4:], 20)
		binary.BigEndian.PutUint16(contextual[6:], 1)
		binary.BigEndian.PutUint16(contextual[8:], 26)
		binary.BigEndian.PutUint16(contextual[10:], 1)
		binary.BigEndian.PutUint16(contextual[12:], 32)
		binary.BigEndian.PutUint16(contextual[14:], 1)
		binary.BigEndian.PutUint16(contextual[16:], 0)
		binary.BigEndian.PutUint16(contextual[18:], 1)
		for i, glyph := range []uint16{backtrackGlyph, 3, lookaheadGlyph} {
			offset := 20 + i*6
			binary.BigEndian.PutUint16(contextual[offset:], 1)
			binary.BigEndian.PutUint16(contextual[offset+2:], 1)
			binary.BigEndian.PutUint16(contextual[offset+4:], glyph)
		}
	}
	makeLookup := func(kind uint16, subtable []byte) []byte {
		lookup := make([]byte, 8+len(subtable))
		binary.BigEndian.PutUint16(lookup[0:], kind)
		binary.BigEndian.PutUint16(lookup[2:], 0x0100) // MarkAttachmentType 1.
		binary.BigEndian.PutUint16(lookup[4:], 1)
		binary.BigEndian.PutUint16(lookup[6:], 8)
		copy(lookup[8:], subtable)
		return lookup
	}
	contextLookup := makeLookup(lookupType, contextual)
	markLookup := makeLookup(4, markBase)
	lookupList := make([]byte, 6+len(contextLookup)+len(markLookup))
	binary.BigEndian.PutUint16(lookupList[0:], 2)
	binary.BigEndian.PutUint16(lookupList[2:], 6)
	binary.BigEndian.PutUint16(lookupList[4:], uint16(6+len(contextLookup)))
	copy(lookupList[6:], contextLookup)
	copy(lookupList[6+len(contextLookup):], markLookup)

	// Reuse the compact DFLT script and "mark" feature directory layout:
	// GPOS header + ScriptList + FeatureList occupy the first 44 bytes.
	prefix := make([]byte, 44)
	binary.BigEndian.PutUint16(prefix[0:], 1)
	binary.BigEndian.PutUint16(prefix[4:], 10)
	binary.BigEndian.PutUint16(prefix[6:], 30)
	binary.BigEndian.PutUint16(prefix[8:], 44)
	binary.BigEndian.PutUint16(prefix[10:], 1)
	copy(prefix[12:16], "DFLT")
	binary.BigEndian.PutUint16(prefix[16:], 8)
	binary.BigEndian.PutUint16(prefix[18:], 4)
	binary.BigEndian.PutUint16(prefix[24:], 0xffff)
	binary.BigEndian.PutUint16(prefix[26:], 1)
	binary.BigEndian.PutUint16(prefix[30:], 1)
	copy(prefix[32:36], "mark")
	binary.BigEndian.PutUint16(prefix[36:], 8)
	binary.BigEndian.PutUint16(prefix[40:], 1)
	binary.BigEndian.PutUint16(prefix[42:], 0) // Feature selects contextual Lookup 0.
	return append(prefix, lookupList...)
}

// TestGPOSContextualNestedMarkAttachmentUsesIndependentLookupFlags verifies
// that the contextual match and its referenced attachment lookup each apply
// their own MarkAttachmentType filtering to the glyph stream.
func TestGPOSContextualNestedMarkAttachmentUsesIndependentLookupFlags(t *testing.T) {
	anchor := func(x, y int16) *gposMarkBaseAnchor { return &gposMarkBaseAnchor{X: x, Y: y} }
	gdef := &gposGlyphDefinition{
		glyphClasses:          []uint16{0, 1, 3, 3},
		markAttachClasses:     []uint16{0, 0, 2, 1},
		hasGlyphClassDef:      true,
		hasMarkAttachClassDef: true,
	}
	newClusters := func() []ShapedCluster {
		return []ShapedCluster{
			{GlyphID: 1, Text: "base", HasGlyph: true, Advance: 500},
			{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
			{GlyphID: 3, Text: "eligible-mark", HasGlyph: true},
		}
	}
	newLookups := func(contextFlag, attachmentFlag uint16) []gposPairLookup {
		return []gposPairLookup{
			{
				lookupListIndex: 0,
				lookupFlag:      contextFlag,
				glyphDefinition: gdef,
				contextual: []gposContextRule{{
					Backtrack: [][]uint16{{1}},
					Input:     [][]uint16{{3}},
					Records:   []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
				}},
			},
			{
				lookupListIndex: 1,
				lookupFlag:      attachmentFlag,
				glyphDefinition: gdef,
				markBase: &gposMarkBaseLookup{
					marks: map[uint16]gposMarkBaseRecord{3: {Class: 0, Anchor: *anchor(5, 6)}},
					bases: map[uint16][]*gposMarkBaseAnchor{1: {anchor(30, 40)}},
				},
			},
		}
	}
	tests := []struct {
		name           string
		contextFlag    uint16
		attachmentFlag uint16
		wantX, wantY   float64
	}{
		{name: "both lookups independently filter intermediate mark", contextFlag: 0x0100, attachmentFlag: 0x0100, wantX: -475, wantY: 34},
		{name: "context filters but nested attachment does not", contextFlag: 0x0100, attachmentFlag: 0, wantX: 0, wantY: 0},
		{name: "nested attachment filters but context does not match", contextFlag: 0, attachmentFlag: 0x0100, wantX: 0, wantY: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clusters := newClusters()
			if err := applyGPOSContextualLookup(clusters, newLookups(tt.contextFlag, tt.attachmentFlag), 0, 1); err != nil {
				t.Fatalf("apply contextual lookup with nested MarkToBase: %v", err)
			}
			filtered := clusters[1]
			if filtered.GlyphID != 2 || filtered.Text != "filtered-intermediate-mark" || filtered.XOffset != 7 || filtered.YOffset != 8 {
				t.Fatalf("intermediate filtered mark changed: %+v", filtered)
			}
			mark := clusters[2]
			if mark.XOffset != tt.wantX || mark.YOffset != tt.wantY {
				t.Fatalf("eligible mark offset = (%v,%v), want (%v,%v); clusters=%+v", mark.XOffset, mark.YOffset, tt.wantX, tt.wantY, clusters)
			}
		})
	}
}

// TestGPOSContextualNestedMarkFilteringSetUsesIndependentLookupFlags verifies
// that the parent ContextPos and its referenced MarkToBase lookup each apply
// their own GDEF MarkFilteringSet while retaining original cluster indices.
func TestGPOSContextualNestedMarkFilteringSetUsesIndependentLookupFlags(t *testing.T) {
	anchor := func(x, y int16) *gposMarkBaseAnchor { return &gposMarkBaseAnchor{X: x, Y: y} }
	gdef := &gposGlyphDefinition{
		glyphClasses:     []uint16{0, 1, 3, 3},
		markGlyphSets:    [][]uint16{{3}}, // Glyph 2 is excluded; glyph 3 is included.
		hasGlyphClassDef: true,
	}
	newClusters := func() []ShapedCluster {
		return []ShapedCluster{
			{GlyphID: 1, Text: "base", HasGlyph: true, Advance: 500},
			{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
			{GlyphID: 3, Text: "eligible-mark", HasGlyph: true},
		}
	}
	newLookups := func(contextFlag, attachmentFlag uint16) []gposPairLookup {
		return []gposPairLookup{
			{
				lookupListIndex:  0,
				lookupFlag:       contextFlag,
				markFilteringSet: 0,
				glyphDefinition:  gdef,
				contextual: []gposContextRule{{
					Backtrack: [][]uint16{{1}},
					Input:     [][]uint16{{3}},
					Records:   []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
				}},
			},
			{
				lookupListIndex:  1,
				lookupFlag:       attachmentFlag,
				markFilteringSet: 0,
				glyphDefinition:  gdef,
				markBase: &gposMarkBaseLookup{
					marks: map[uint16]gposMarkBaseRecord{3: {Class: 0, Anchor: *anchor(5, 6)}},
					bases: map[uint16][]*gposMarkBaseAnchor{1: {anchor(30, 40)}},
				},
			},
		}
	}
	tests := []struct {
		name           string
		contextFlag    uint16
		attachmentFlag uint16
		wantX, wantY   float64
	}{
		{name: "both lookups independently filter intermediate mark", contextFlag: 0x0010, attachmentFlag: 0x0010, wantX: -475, wantY: 34},
		{name: "context filters but nested attachment does not", contextFlag: 0x0010, attachmentFlag: 0, wantX: 0, wantY: 0},
		{name: "nested attachment filters but context does not match", contextFlag: 0, attachmentFlag: 0x0010, wantX: 0, wantY: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clusters := newClusters()
			if err := applyGPOSContextualLookup(clusters, newLookups(tt.contextFlag, tt.attachmentFlag), 0, 1); err != nil {
				t.Fatalf("apply contextual lookup with nested MarkToBase and MarkFilteringSet: %v", err)
			}
			filtered := clusters[1]
			if filtered.GlyphID != 2 || filtered.Text != "filtered-intermediate-mark" || filtered.XOffset != 7 || filtered.YOffset != 8 {
				t.Fatalf("intermediate filtered mark changed: %+v", filtered)
			}
			mark := clusters[2]
			if mark.XOffset != tt.wantX || mark.YOffset != tt.wantY {
				t.Fatalf("eligible mark offset = (%v,%v), want (%v,%v); clusters=%+v", mark.XOffset, mark.YOffset, tt.wantX, tt.wantY, clusters)
			}
		})
	}
}

// TestGPOSContextualMultipleLookupRecordsTargetDistinctInputSequences verifies
// that one ContextPos rule dispatches multiple nested attachment lookups to
// their own SequenceIndex targets without collapsing the glyph indices.
func TestGPOSContextualMultipleLookupRecordsTargetDistinctInputSequences(t *testing.T) {
	anchor := func(x, y int16) *gposMarkBaseAnchor {
		return &gposMarkBaseAnchor{X: x, Y: y}
	}
	gdef := &gposGlyphDefinition{
		glyphClasses:          []uint16{0, 1, 3, 1, 3, 1},
		markAttachClasses:     []uint16{0, 0, 1, 0, 1, 0},
		hasMarkAttachClassDef: true,
	}
	clusters := []ShapedCluster{
		{GlyphID: 1, Text: "base-a", HasGlyph: true, Advance: 500},
		{GlyphID: 2, Text: "mark-a", HasGlyph: true},
		{GlyphID: 3, Text: "base-b", HasGlyph: true, Advance: 600},
		{GlyphID: 4, Text: "mark-b", HasGlyph: true},
		{GlyphID: 5, Text: "trailing-base", HasGlyph: true, Advance: 700},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			contextual: []gposContextRule{{
				Input: [][]uint16{{1}, {2}, {3}, {4}, {5}},
				Records: []gposLookupRecord{
					{SequenceIndex: 1, LookupListIndex: 1},
					{SequenceIndex: 3, LookupListIndex: 2},
				},
			}},
			glyphDefinition: gdef,
		},
		{
			lookupListIndex: 1,
			lookupFlag:      0x0100,
			glyphDefinition: gdef,
			markBase: &gposMarkBaseLookup{
				marks: map[uint16]gposMarkBaseRecord{
					2: {Class: 0, Anchor: *anchor(5, 6)},
				},
				bases: map[uint16][]*gposMarkBaseAnchor{
					1: {anchor(30, 40)},
				},
			},
		},
		{
			lookupListIndex: 2,
			lookupFlag:      0x0100,
			glyphDefinition: gdef,
			markBase: &gposMarkBaseLookup{
				marks: map[uint16]gposMarkBaseRecord{
					4: {Class: 0, Anchor: *anchor(7, 8)},
				},
				bases: map[uint16][]*gposMarkBaseAnchor{
					3: {anchor(50, 70)},
				},
			},
		},
	}
	if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
		t.Fatalf("apply contextual rule with multiple nested attachment records: %v", err)
	}
	if got := clusters[1]; got.XOffset != -475 || got.YOffset != 34 || got.Advance != 0 {
		t.Fatalf("SequenceIndex 1 mark = %+v, want offsets (-475,34) and zero advance", got)
	}
	if got := clusters[3]; got.XOffset != -557 || got.YOffset != 62 || got.Advance != 0 {
		t.Fatalf("SequenceIndex 3 mark = %+v, want offsets (-557,62) and zero advance", got)
	}
	if clusters[0].Advance != 500 || clusters[2].Advance != 600 || clusters[4].Advance != 700 {
		t.Fatalf("nested attachment changed base advances: %+v", clusters)
	}
}

// TestGPOSContextualNestedMarkToMarkHonorsAttachmentFiltering verifies a
// parsed-rule execution path where a contextual record invokes MarkToMark at
// the child mark while its own LookupFlag skips an intermediate mark.
func TestGPOSContextualNestedMarkToMarkHonorsAttachmentFiltering(t *testing.T) {
	anchor := func(x, y int16) *gposMarkBaseAnchor {
		return &gposMarkBaseAnchor{X: x, Y: y}
	}
	gdef := &gposGlyphDefinition{
		glyphClasses:          []uint16{0, 1, 3, 3, 3},
		markAttachClasses:     []uint16{0, 0, 2, 1, 1},
		hasMarkAttachClassDef: true,
	}
	clusters := []ShapedCluster{
		{GlyphID: 4, Text: "parent-mark", HasGlyph: true, XOffset: 10, YOffset: 20},
		{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
		{GlyphID: 3, Text: "child-mark", HasGlyph: true, XOffset: 1, YOffset: 2},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			glyphDefinition: gdef,
			contextual: []gposContextRule{{
				Input: [][]uint16{{4}, {2}, {3}},
				Records: []gposLookupRecord{
					{SequenceIndex: 2, LookupListIndex: 1},
				},
			}},
		},
		{
			lookupListIndex: 1,
			lookupFlag:      0x0100,
			glyphDefinition: gdef,
			markMark: &gposMarkMarkLookup{
				marks: map[uint16]gposMarkBaseRecord{
					3: {Class: 0, Anchor: *anchor(2, 3)},
				},
				mark2: map[uint16][]*gposMarkBaseAnchor{
					4: {anchor(4, 6)},
				},
			},
		},
	}
	if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
		t.Fatalf("apply contextual nested MarkToMark: %v", err)
	}
	if got := clusters[1]; got.GlyphID != 2 || got.Text != "filtered-intermediate-mark" ||
		got.XOffset != 7 || got.YOffset != 8 {
		t.Fatalf("nested MarkToMark changed filtered intermediate mark: %+v", got)
	}
	if got := clusters[2]; got.XOffset != 12 || got.YOffset != 23 || got.Advance != 0 {
		t.Fatalf("nested MarkToMark child = %+v, want offsets (12,23) with prior MarkToBase placement replaced and unchanged advance", got)
	}
}

// TestGPOSContextualNestedMarkToLigatureHonorsAttachmentFiltering verifies
// that a contextual record invokes MarkToLigature at its own SequenceIndex
// and that the nested lookup skips a filtered mark before resolving the ligature.
func TestGPOSContextualNestedMarkToLigatureHonorsAttachmentFiltering(t *testing.T) {
	anchor := func(x, y int16) *gposMarkBaseAnchor {
		return &gposMarkBaseAnchor{X: x, Y: y}
	}
	gdef := &gposGlyphDefinition{
		glyphClasses:          []uint16{0, 2, 3, 3},
		markAttachClasses:     []uint16{0, 0, 2, 1},
		hasMarkAttachClassDef: true,
	}
	clusters := []ShapedCluster{
		{GlyphID: 1, Text: "ligature", HasGlyph: true, Advance: 500, LigatureComponents: []string{"f", "i"}},
		{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
		{GlyphID: 3, Text: "eligible-mark", HasGlyph: true},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			glyphDefinition: gdef,
			contextual: []gposContextRule{{
				Input: [][]uint16{{1}, {2}, {3}},
				Records: []gposLookupRecord{
					{SequenceIndex: 2, LookupListIndex: 1},
				},
			}},
		},
		{
			lookupListIndex: 1,
			lookupFlag:      0x0100,
			glyphDefinition: gdef,
			markLigature: &gposMarkLigatureLookup{
				marks: map[uint16]gposMarkBaseRecord{
					3: {Class: 0, Anchor: *anchor(5, 6)},
				},
				ligatures: map[uint16]gposMarkLigatureAttach{
					1: {Components: [][]*gposMarkBaseAnchor{{anchor(10, 20)}, {anchor(30, 40)}}},
				},
			},
		},
	}
	if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
		t.Fatalf("apply contextual nested MarkToLigature: %v", err)
	}
	if got := clusters[1]; got.GlyphID != 2 || got.Text != "filtered-intermediate-mark" ||
		got.XOffset != 7 || got.YOffset != 8 {
		t.Fatalf("nested MarkToLigature changed filtered intermediate mark: %+v", got)
	}
	if got := clusters[2]; got.XOffset != -475 || got.YOffset != 34 || got.Advance != 0 {
		t.Fatalf("nested MarkToLigature mark = %+v, want offsets (-475,34) and unchanged advance", got)
	}
}

// TestGPOSContextualNestedMarkToLigatureStopsAtVisibleMark ensures a nested
// MarkToLigature lookup cannot attach through an intervening mark that remains
// visible under the attachment lookup's own LookupFlag.
func TestGPOSContextualNestedMarkToLigatureStopsAtVisibleMark(t *testing.T) {
	anchor := func(x, y int16) *gposMarkBaseAnchor { return &gposMarkBaseAnchor{X: x, Y: y} }
	gdef := &gposGlyphDefinition{glyphClasses: []uint16{0, 2, 3, 3}}
	clusters := []ShapedCluster{
		{GlyphID: 1, Text: "ligature", HasGlyph: true, Advance: 500, LigatureComponents: []string{"f", "i"}},
		{GlyphID: 2, Text: "visible-intermediate-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
		{GlyphID: 3, Text: "eligible-mark", HasGlyph: true},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			glyphDefinition: gdef,
			contextual: []gposContextRule{{
				Input:   [][]uint16{{1}, {2}, {3}},
				Records: []gposLookupRecord{{SequenceIndex: 2, LookupListIndex: 1}},
			}},
		},
		{
			lookupListIndex: 1,
			glyphDefinition: gdef,
			markLigature: &gposMarkLigatureLookup{
				// The intervening glyph is a GDEF mark but is not covered by
				// this MarkToLigature subtable; it must block backward traversal.
				marks: map[uint16]gposMarkBaseRecord{
					3: {Class: 0, Anchor: *anchor(5, 6)},
				},
				ligatures: map[uint16]gposMarkLigatureAttach{
					1: {Components: [][]*gposMarkBaseAnchor{{anchor(10, 20)}, {anchor(30, 40)}}},
				},
			},
		},
	}
	if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
		t.Fatalf("apply nested MarkToLigature across visible mark: %v", err)
	}
	if got := clusters[1]; got.XOffset != 7 || got.YOffset != 8 {
		t.Fatalf("visible intermediate mark changed: %+v", got)
	}
	if got := clusters[2]; got.XOffset != 0 || got.YOffset != 0 {
		t.Fatalf("eligible mark attached through visible mark: offsets=(%v,%v), want (0,0); clusters=%+v", got.XOffset, got.YOffset, clusters)
	}
}

// buildContextualMarkToLigatureGPOS constructs a parsed two-lookup GPOS table.
// Lookup 0 is ContextPos/ChainContextPos; Lookup 1 is MarkToLigature with two
// component anchors so execution must select the final component.
func buildContextualMarkToLigatureGPOS(t *testing.T, lookupType uint16) []byte {
	t.Helper()
	if lookupType != 7 && lookupType != 8 {
		t.Fatalf("unsupported contextual lookup type %d", lookupType)
	}
	base := buildContextualMarkToBaseGPOS(t, lookupType)
	contextSubtableLen := 18
	if lookupType == 8 {
		contextSubtableLen = 38
	}
	nestedLookupStart := 44 + 6 + 8 + contextSubtableLen
	gpos := make([]byte, len(base)+12)
	copy(gpos, base[:nestedLookupStart+8])
	binary.BigEndian.PutUint16(gpos[nestedLookupStart:], 5) // MarkToLigature.
	binary.BigEndian.PutUint16(gpos[nestedLookupStart+2:], 0x0100)
	binary.BigEndian.PutUint16(gpos[nestedLookupStart+4:], 1)
	binary.BigEndian.PutUint16(gpos[nestedLookupStart+6:], 8)
	sub := gpos[nestedLookupStart+8:]
	binary.BigEndian.PutUint16(sub[0:], 1)
	binary.BigEndian.PutUint16(sub[2:], 12)  // MarkCoverage.
	binary.BigEndian.PutUint16(sub[4:], 20)  // LigatureCoverage.
	binary.BigEndian.PutUint16(sub[6:], 1)   // ClassCount.
	binary.BigEndian.PutUint16(sub[8:], 28)  // MarkArray.
	binary.BigEndian.PutUint16(sub[10:], 40) // LigatureArray.
	binary.BigEndian.PutUint16(sub[12:], 1)
	binary.BigEndian.PutUint16(sub[14:], 1)
	binary.BigEndian.PutUint16(sub[16:], 3) // Mark glyph.
	binary.BigEndian.PutUint16(sub[20:], 1)
	binary.BigEndian.PutUint16(sub[22:], 1)
	binary.BigEndian.PutUint16(sub[24:], 1) // Ligature glyph.
	binary.BigEndian.PutUint16(sub[28:], 1)
	binary.BigEndian.PutUint16(sub[30:], 0)
	binary.BigEndian.PutUint16(sub[32:], 6)
	binary.BigEndian.PutUint16(sub[34:], 1)
	binary.BigEndian.PutUint16(sub[36:], 5)
	binary.BigEndian.PutUint16(sub[38:], 6) // Mark anchor (5,6).
	binary.BigEndian.PutUint16(sub[40:], 1)
	binary.BigEndian.PutUint16(sub[42:], 4)  // LigatureAttach offset.
	binary.BigEndian.PutUint16(sub[44:], 2)  // Two components.
	binary.BigEndian.PutUint16(sub[46:], 6)  // Component 1 anchor offset.
	binary.BigEndian.PutUint16(sub[48:], 12) // Component 2 anchor offset.
	binary.BigEndian.PutUint16(sub[50:], 1)
	binary.BigEndian.PutUint16(sub[52:], 10)
	binary.BigEndian.PutUint16(sub[54:], 20) // First component anchor.
	binary.BigEndian.PutUint16(sub[56:], 1)
	binary.BigEndian.PutUint16(sub[58:], 30)
	binary.BigEndian.PutUint16(sub[60:], 40) // Final component anchor.
	return gpos
}

func TestGPOSContextFormat3CoverageOffsetsCannotOverlapLookupRecords(t *testing.T) {
	t.Run("ContextPos", func(t *testing.T) {
		data := []byte{
			0, 3, // PosFormat
			0, 1, // GlyphCount
			0, 1, // PosCount
			0, 12, // CoverageOffsets[0]
			0, 0, 0, 0, // PosLookupRecord: SequenceIndex 0, LookupListIndex 0
			0, 1, 0, 1, 0, 7, // Coverage Format 1 containing glyph 7
		}
		if _, err := parseOpenTypeContextPositionFormat3(data, 8, 1); err != nil {
			t.Fatalf("valid ContextPos format 3: %v", err)
		}
		// Point the Coverage into the PosLookupRecord instead of its own
		// bounded table region.
		binary.BigEndian.PutUint16(data[6:], 8)
		if _, err := parseOpenTypeContextPositionFormat3(data, 8, 1); err == nil {
			t.Fatal("ContextPos accepted a Coverage offset overlapping PosLookupRecords")
		}
	})

	t.Run("ChainContextPos", func(t *testing.T) {
		data := []byte{
			0, 3, // PosFormat
			0, 0, // BacktrackGlyphCount
			0, 1, // InputGlyphCount
			0, 16, // InputCoverageOffsets[0]
			0, 0, // LookaheadGlyphCount
			0, 1, // PosCount
			0, 0, 0, 0, // PosLookupRecord: SequenceIndex 0, LookupListIndex 0
			0, 1, 0, 1, 0, 7, // Coverage Format 1 containing glyph 7
		}
		if _, err := parseOpenTypeChainContextPositionFormat3(data, 8, 1); err != nil {
			t.Fatalf("valid ChainContextPos format 3: %v", err)
		}
		// Point the Input Coverage into the PosLookupRecord array.
		binary.BigEndian.PutUint16(data[6:], 12)
		if _, err := parseOpenTypeChainContextPositionFormat3(data, 8, 1); err == nil {
			t.Fatal("ChainContextPos accepted a Coverage offset overlapping PosLookupRecords")
		}
	})
}

func TestGPOSChainContextFormat3AllCoverageGroupsRespectRecordBoundary(t *testing.T) {
	makeData := func() []byte {
		data := make([]byte, 38)
		binary.BigEndian.PutUint16(data[0:], 3)   // PosFormat
		binary.BigEndian.PutUint16(data[2:], 1)   // BacktrackGlyphCount
		binary.BigEndian.PutUint16(data[4:], 20)  // Backtrack Coverage
		binary.BigEndian.PutUint16(data[6:], 1)   // InputGlyphCount
		binary.BigEndian.PutUint16(data[8:], 26)  // Input Coverage
		binary.BigEndian.PutUint16(data[10:], 1)  // LookaheadGlyphCount
		binary.BigEndian.PutUint16(data[12:], 32) // Lookahead Coverage
		binary.BigEndian.PutUint16(data[14:], 1)  // PosCount
		binary.BigEndian.PutUint16(data[16:], 0)  // SequenceIndex
		binary.BigEndian.PutUint16(data[18:], 0)  // LookupListIndex
		for i, glyph := range []uint16{2, 3, 4} {
			off := 20 + i*6
			binary.BigEndian.PutUint16(data[off:], 1) // Coverage Format 1
			binary.BigEndian.PutUint16(data[off+2:], 1)
			binary.BigEndian.PutUint16(data[off+4:], glyph)
		}
		return data
	}
	for _, tc := range []struct {
		name       string
		offsetByte int
	}{
		{name: "backtrack", offsetByte: 4},
		{name: "input", offsetByte: 8},
		{name: "lookahead", offsetByte: 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := makeData()
			if _, err := parseOpenTypeChainContextPositionFormat3(data, 8, 1); err != nil {
				t.Fatalf("valid ChainContextPos format 3: %v", err)
			}
			binary.BigEndian.PutUint16(data[tc.offsetByte:], 16)
			if _, err := parseOpenTypeChainContextPositionFormat3(data, 8, 1); err == nil {
				t.Fatalf("ChainContextPos accepted %s Coverage overlapping PosLookupRecords", tc.name)
			}
		})
	}
}

func TestGPOSChainContextFormat3AllowsSharedCoverageOffset(t *testing.T) {
	data := make([]byte, 26)
	binary.BigEndian.PutUint16(data[0:], 3)   // PosFormat
	binary.BigEndian.PutUint16(data[2:], 1)   // BacktrackGlyphCount
	binary.BigEndian.PutUint16(data[4:], 20)  // Shared Coverage.
	binary.BigEndian.PutUint16(data[6:], 1)   // InputGlyphCount
	binary.BigEndian.PutUint16(data[8:], 20)  // Same Coverage offset.
	binary.BigEndian.PutUint16(data[10:], 1)  // LookaheadGlyphCount
	binary.BigEndian.PutUint16(data[12:], 20) // Same Coverage offset.
	binary.BigEndian.PutUint16(data[14:], 0)  // PosCount.
	binary.BigEndian.PutUint16(data[20:], 1)  // Coverage Format 1.
	binary.BigEndian.PutUint16(data[22:], 1)  // One glyph.
	binary.BigEndian.PutUint16(data[24:], 7)
	rules, err := parseOpenTypeChainContextPositionFormat3(data, 8, 0)
	if err != nil {
		t.Fatalf("parse ChainContextPos with shared Coverage offset: %v", err)
	}
	if len(rules) != 1 || len(rules[0].Backtrack) != 1 || len(rules[0].Input) != 1 || len(rules[0].Lookahead) != 1 {
		t.Fatalf("shared Coverage rule groups = %+v, want one Coverage in each group", rules)
	}
	for name, coverage := range map[string][]uint16{
		"backtrack": rules[0].Backtrack[0],
		"input":     rules[0].Input[0],
		"lookahead": rules[0].Lookahead[0],
	} {
		if len(coverage) != 1 || coverage[0] != 7 {
			t.Errorf("%s shared Coverage = %v, want [7]", name, coverage)
		}
	}
}

func TestGPOSContextFormat3AllowsSharedCoverageOffset(t *testing.T) {
	data := make([]byte, 16)
	binary.BigEndian.PutUint16(data[0:], 3)  // PosFormat
	binary.BigEndian.PutUint16(data[2:], 2)  // GlyphCount.
	binary.BigEndian.PutUint16(data[4:], 0)  // PosCount.
	binary.BigEndian.PutUint16(data[6:], 10) // First input Coverage.
	binary.BigEndian.PutUint16(data[8:], 10) // Second input shares it.
	binary.BigEndian.PutUint16(data[10:], 1) // Coverage Format 1.
	binary.BigEndian.PutUint16(data[12:], 1) // One glyph.
	binary.BigEndian.PutUint16(data[14:], 7)
	rules, err := parseOpenTypeContextPositionFormat3(data, 8, 0)
	if err != nil {
		t.Fatalf("parse ContextPos with shared Coverage offset: %v", err)
	}
	if len(rules) != 1 || len(rules[0].Input) != 2 {
		t.Fatalf("shared ContextPos Coverage groups = %+v, want two inputs", rules)
	}
	for i, coverage := range rules[0].Input {
		if len(coverage) != 1 || coverage[0] != 7 {
			t.Errorf("input Coverage[%d] = %v, want [7]", i, coverage)
		}
	}
}

func TestGPOSChainContextFormat3AllowsEmptyBacktrackAndLookahead(t *testing.T) {
	data := make([]byte, 18)
	binary.BigEndian.PutUint16(data[0:], 3)  // PosFormat.
	binary.BigEndian.PutUint16(data[2:], 0)  // No backtrack glyphs.
	binary.BigEndian.PutUint16(data[4:], 1)  // One input glyph.
	binary.BigEndian.PutUint16(data[6:], 12) // Input Coverage follows the header.
	binary.BigEndian.PutUint16(data[8:], 0)  // No lookahead glyphs.
	binary.BigEndian.PutUint16(data[10:], 0) // No PosLookupRecords.
	binary.BigEndian.PutUint16(data[12:], 1) // Coverage Format 1.
	binary.BigEndian.PutUint16(data[14:], 1) // One glyph.
	binary.BigEndian.PutUint16(data[16:], 9)
	rules, err := parseOpenTypeChainContextPositionFormat3(data, 16, 0)
	if err != nil {
		t.Fatalf("parse ChainContextPos with empty backtrack/lookahead: %v", err)
	}
	if len(rules) != 1 || len(rules[0].Backtrack) != 0 || len(rules[0].Input) != 1 || len(rules[0].Lookahead) != 0 {
		t.Fatalf("empty optional context groups = %+v, want backtrack=0 input=1 lookahead=0", rules)
	}
	if got := rules[0].Input[0]; len(got) != 1 || got[0] != 9 {
		t.Fatalf("input Coverage = %v, want [9]", got)
	}
}

func TestGPOSChainContextFormat3AllowsEachOptionalGroupToBeEmptyIndependently(t *testing.T) {
	makeData := func(emptyBacktrack bool) []byte {
		data := make([]byte, 26)
		put16 := func(offset int, value uint16) {
			binary.BigEndian.PutUint16(data[offset:offset+2], value)
		}
		put16(0, 3)
		if emptyBacktrack {
			put16(2, 0)
			put16(4, 1)
			put16(6, 14) // Input Coverage.
			put16(8, 1)
			put16(10, 20) // Lookahead Coverage.
		} else {
			put16(2, 1)
			put16(4, 14) // Backtrack Coverage.
			put16(6, 1)
			put16(8, 20) // Input Coverage.
			put16(10, 0)
		}
		put16(12, 0) // No PosLookupRecords.
		for i, glyph := range []uint16{3, 5} {
			base := 14 + i*6
			put16(base, 1) // Coverage Format 1.
			put16(base+2, 1)
			put16(base+4, glyph)
		}
		return data
	}
	for _, tc := range []struct {
		name           string
		emptyBacktrack bool
		wantBack       int
		wantLookahead  int
		wantInputGlyph uint16
		wantOtherGlyph uint16
	}{
		{name: "empty_backtrack", emptyBacktrack: true, wantBack: 0, wantLookahead: 1, wantInputGlyph: 3, wantOtherGlyph: 5},
		{name: "empty_lookahead", emptyBacktrack: false, wantBack: 1, wantLookahead: 0, wantInputGlyph: 5, wantOtherGlyph: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rules, err := parseOpenTypeChainContextPositionFormat3(makeData(tc.emptyBacktrack), 16, 0)
			if err != nil {
				t.Fatalf("parse ChainContextPos with %s: %v", tc.name, err)
			}
			if len(rules) != 1 || len(rules[0].Backtrack) != tc.wantBack || len(rules[0].Input) != 1 || len(rules[0].Lookahead) != tc.wantLookahead {
				t.Fatalf("context groups = %+v, want backtrack=%d input=1 lookahead=%d", rules, tc.wantBack, tc.wantLookahead)
			}
			if got := rules[0].Input[0]; len(got) != 1 || got[0] != tc.wantInputGlyph {
				t.Fatalf("input Coverage = %v, want [%d]", got, tc.wantInputGlyph)
			}
			if tc.wantBack == 1 {
				if got := rules[0].Backtrack[0]; len(got) != 1 || got[0] != tc.wantOtherGlyph {
					t.Fatalf("backtrack Coverage = %v, want [%d]", got, tc.wantOtherGlyph)
				}
			}
			if tc.wantLookahead == 1 {
				if got := rules[0].Lookahead[0]; len(got) != 1 || got[0] != tc.wantOtherGlyph {
					t.Fatalf("lookahead Coverage = %v, want [%d]", got, tc.wantOtherGlyph)
				}
			}
		})
	}
}

func TestGPOSChainContextFormat3PreservesBacktrackAndLookaheadOrder(t *testing.T) {
	data := make([]byte, 50)
	put16 := func(offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}
	put16(0, 3)  // PosFormat.
	put16(2, 2)  // Two backtrack glyphs.
	put16(4, 20) // Nearest backtrack Coverage first.
	put16(6, 26) // Farther backtrack Coverage second.
	put16(8, 1)  // One input glyph.
	put16(10, 32)
	put16(12, 2)  // Two lookahead glyphs.
	put16(14, 38) // Nearest lookahead Coverage first.
	put16(16, 44) // Farther lookahead Coverage second.
	put16(18, 0)  // No PosLookupRecords.
	for i, glyph := range []uint16{11, 12, 20, 21, 30} {
		base := 20 + i*6
		put16(base, 1) // Coverage Format 1.
		put16(base+2, 1)
		put16(base+4, glyph)
	}
	rules, err := parseOpenTypeChainContextPositionFormat3(data, 32, 0)
	if err != nil {
		t.Fatalf("parse ordered ChainContextPos format 3: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("parsed rules = %d, want 1", len(rules))
	}
	assertGroups := func(label string, groups [][]uint16, want []uint16) {
		t.Helper()
		if len(groups) != len(want) {
			t.Fatalf("%s group count = %d, want %d", label, len(groups), len(want))
		}
		for i, glyph := range want {
			if len(groups[i]) != 1 || groups[i][0] != glyph {
				t.Fatalf("%s group %d = %v, want [%d]", label, i, groups[i], glyph)
			}
		}
	}
	assertGroups("backtrack", rules[0].Backtrack, []uint16{11, 12})
	assertGroups("input", rules[0].Input, []uint16{20})
	assertGroups("lookahead", rules[0].Lookahead, []uint16{21, 30})
}

// TestSFNTShaperGPOSMarkToBaseAfterGSUBChainContextFromGDEF verifies that
// parsed GSUB output is consumed by parsed ContextPos -> MarkToBase, while
// GDEF MarkAttachmentType skips an intervening mark during attachment search.
func TestSFNTShaperGPOSMarkToBaseAfterGSUBChainContextFromGDEF(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}

	// ChainContextSubst matches glyphs 0 and 1 across ignored mark glyph 2,
	// then substitutes the second input glyph 1 -> 4.
	gsub := make([]byte, 110)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 44)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 44, 2)
	put16(gsub, 46, 6)
	put16(gsub, 48, 44)
	put16(gsub, 50, 6)
	put16(gsub, 52, 0x0100)
	put16(gsub, 54, 1)
	put16(gsub, 56, 8)
	put16(gsub, 58, 3)
	put16(gsub, 60, 0)
	put16(gsub, 62, 2)
	put16(gsub, 64, 18)
	put16(gsub, 66, 24)
	put16(gsub, 68, 0)
	put16(gsub, 70, 1)
	put16(gsub, 72, 1)
	put16(gsub, 74, 1)
	put16(gsub, 76, 1)
	put16(gsub, 78, 1)
	put16(gsub, 80, 0)
	put16(gsub, 82, 1)
	put16(gsub, 84, 1)
	put16(gsub, 86, 1)
	nested := make([]byte, 22)
	put16(nested, 0, 1)
	put16(nested, 4, 1)
	put16(nested, 6, 8)
	put16(nested, 8, 2)
	put16(nested, 10, 8)
	put16(nested, 12, 1)
	put16(nested, 14, 4)
	put16(nested, 16, 1)
	put16(nested, 18, 1)
	put16(nested, 20, 1)
	copy(gsub[88:], nested)

	// GDEF 1.0: glyphs 0-1 and 4 are Bases; glyphs 2-3 are Marks.
	// MarkAttachClassDef assigns glyph 2 to class 2 (filtered) and
	// glyph 3 to class 1 (eligible under MarkAttachmentType = 1).
	gdef := make([]byte, 52)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	put16(gdef, 4, 12)
	put16(gdef, 10, 36)
	// GlyphClassDef format 2: [0,1] Base, [2,3] Mark, [4,4] Base.
	put16(gdef, 12, 2)
	put16(gdef, 14, 3)
	put16(gdef, 16, 0)
	put16(gdef, 18, 1)
	put16(gdef, 20, 1)
	put16(gdef, 22, 2)
	put16(gdef, 24, 3)
	put16(gdef, 26, 3)
	put16(gdef, 28, 4)
	put16(gdef, 30, 4)
	put16(gdef, 32, 1)
	// MarkAttachClassDef format 2: glyph 2 -> class 2; glyph 3 -> class 1.
	put16(gdef, 36, 2)
	put16(gdef, 38, 2)
	put16(gdef, 40, 2)
	put16(gdef, 42, 2)
	put16(gdef, 44, 2)
	put16(gdef, 46, 3)
	put16(gdef, 48, 3)
	put16(gdef, 50, 1)

	// Reuse the real two-lookup ContextPos -> MarkToBase fixture and retarget
	// BaseCoverage to glyph 4, the output of the preceding GSUB substitution.
	gpos := buildContextualMarkToBaseGPOS(t, 7, 4)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 5)
	maxp := make([]byte, 6)
	put16(maxp, 4, 5)
	hmtx := make([]byte, 20)
	for glyph := 0; glyph < 5; glyph++ {
		put16(hmtx, glyph*4, 500)
	}

	data := make([]byte, 0, len(gsub)+len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaper := SFNTShaper{Font: &FontContainer{data: data, tables: tables}}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "base-context", HasGlyph: true, Advance: 100},
		{GlyphID: 2, Text: "filtered-mark", HasGlyph: true, Advance: 100, XOffset: 7, YOffset: 8},
		{GlyphID: 1, Text: "substitution-input", HasGlyph: true, Advance: 100},
		{GlyphID: 3, Text: "eligible-mark", HasGlyph: true, Advance: 100},
	}}
	if err := shaper.applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GSUB ChainContextSubst before MarkToBase: %v", err)
	}
	if shaped.Clusters[0].GlyphID != 0 || shaped.Clusters[1].GlyphID != 2 ||
		shaped.Clusters[2].GlyphID != 4 || shaped.Clusters[3].GlyphID != 3 {
		t.Fatalf("post-GSUB glyphs = [%d %d %d %d], want [0 2 4 3]",
			shaped.Clusters[0].GlyphID, shaped.Clusters[1].GlyphID,
			shaped.Clusters[2].GlyphID, shaped.Clusters[3].GlyphID)
	}
	if err := shaper.applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply parsed ContextPos -> MarkToBase after GSUB: %v", err)
	}
	if got := shaped.Clusters[1]; got.GlyphID != 2 || got.Text != "filtered-mark" ||
		got.Advance != 500 || got.XOffset != 7 || got.YOffset != 8 {
		t.Fatalf("filtered mark changed during MarkToBase traversal: %+v", got)
	}
	if got := shaped.Clusters[2]; got.GlyphID != 4 || got.Advance != 500 {
		t.Fatalf("substituted base cluster = %+v, want glyph 4 with metric advance 500", got)
	}
	if got := shaped.Clusters[3]; got.GlyphID != 3 || got.Text != "eligible-mark" ||
		got.XOffset != -475 || got.YOffset != 34 || got.Advance != 500 {
		t.Fatalf("eligible mark attachment = %+v, want glyph 3 offsets (-475,34) and advance 500", got)
	}
}

func TestSFNTShaperGPOSMarkToBaseAfterGSUBChainContextPosFromGDEF(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}

	// ChainContextSubst matches glyphs 0 and 1 across ignored mark glyph 2,
	// then substitutes the second input glyph 1 -> 4.
	gsub := make([]byte, 110)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 44)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 44, 2)
	put16(gsub, 46, 6)
	put16(gsub, 48, 44)
	put16(gsub, 50, 6)
	put16(gsub, 52, 0x0100)
	put16(gsub, 54, 1)
	put16(gsub, 56, 8)
	put16(gsub, 58, 3)
	put16(gsub, 60, 0)
	put16(gsub, 62, 2)
	put16(gsub, 64, 18)
	put16(gsub, 66, 24)
	put16(gsub, 68, 0)
	put16(gsub, 70, 1)
	put16(gsub, 72, 1)
	put16(gsub, 74, 1)
	put16(gsub, 76, 1)
	put16(gsub, 78, 1)
	put16(gsub, 80, 0)
	put16(gsub, 82, 1)
	put16(gsub, 84, 1)
	put16(gsub, 86, 1)
	nested := make([]byte, 22)
	put16(nested, 0, 1)
	put16(nested, 4, 1)
	put16(nested, 6, 8)
	put16(nested, 8, 2)
	put16(nested, 10, 8)
	put16(nested, 12, 1)
	put16(nested, 14, 4)
	put16(nested, 16, 1)
	put16(nested, 18, 1)
	put16(nested, 20, 1)
	copy(gsub[88:], nested)

	// GDEF 1.0: glyphs 0-1 and 4 are Bases; glyphs 2-3 are Marks.
	// MarkAttachClassDef assigns glyph 2 to class 2 (filtered) and
	// glyph 3 to class 1 (eligible under MarkAttachmentType = 1).
	gdef := make([]byte, 52)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	put16(gdef, 4, 12)
	put16(gdef, 10, 36)
	// GlyphClassDef format 2: [0,1] Base, [2,3] Mark, [4,4] Base.
	put16(gdef, 12, 2)
	put16(gdef, 14, 3)
	put16(gdef, 16, 0)
	put16(gdef, 18, 1)
	put16(gdef, 20, 1)
	put16(gdef, 22, 2)
	put16(gdef, 24, 3)
	put16(gdef, 26, 3)
	put16(gdef, 28, 4)
	put16(gdef, 30, 4)
	put16(gdef, 32, 1)
	// MarkAttachClassDef format 2: glyph 2 -> class 2; glyph 3 -> class 1.
	put16(gdef, 36, 2)
	put16(gdef, 38, 2)
	put16(gdef, 40, 2)
	put16(gdef, 42, 2)
	put16(gdef, 44, 2)
	put16(gdef, 46, 3)
	put16(gdef, 48, 3)
	put16(gdef, 50, 1)

	// Reuse the real two-lookup ContextPos -> MarkToBase fixture and retarget
	// BaseCoverage to glyph 4, the output of the preceding GSUB substitution.
	// The final glyph remains 0 after GSUB, so the ChainContextPos lookahead must cover 0.
	gpos := buildContextualMarkToBaseGPOS(t, 8, 4, 0)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 5)
	maxp := make([]byte, 6)
	put16(maxp, 4, 5)
	hmtx := make([]byte, 20)
	for glyph := 0; glyph < 5; glyph++ {
		put16(hmtx, glyph*4, 500)
	}

	data := make([]byte, 0, len(gsub)+len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaper := SFNTShaper{Font: &FontContainer{data: data, tables: tables}}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "base-context", HasGlyph: true, Advance: 100},
		{GlyphID: 2, Text: "filtered-mark", HasGlyph: true, Advance: 100, XOffset: 7, YOffset: 8},
		{GlyphID: 1, Text: "substitution-input", HasGlyph: true, Advance: 100},
		{GlyphID: 3, Text: "eligible-mark", HasGlyph: true, Advance: 100},
		{GlyphID: 0, Text: "lookahead", HasGlyph: true, Advance: 100},
	}}
	if err := shaper.applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GSUB ChainContextSubst before MarkToBase: %v", err)
	}
	if shaped.Clusters[0].GlyphID != 0 || shaped.Clusters[1].GlyphID != 2 ||
		shaped.Clusters[2].GlyphID != 4 || shaped.Clusters[3].GlyphID != 3 || shaped.Clusters[4].GlyphID != 0 {
		t.Fatalf("post-GSUB glyphs = [%d %d %d %d %d], want [0 2 4 3 0]",
			shaped.Clusters[0].GlyphID, shaped.Clusters[1].GlyphID,
			shaped.Clusters[2].GlyphID, shaped.Clusters[3].GlyphID, shaped.Clusters[4].GlyphID)
	}
	// Diagnose the parsed ContextPos path before exercising the public
	// positioning pass: verify feature selection, rule matching, and the
	// referenced MarkToBase lookup independently.
	parsedLookups, err := shaper.Font.parseSelectedGPOSPairLookupsForScriptLanguage(nil, "", "")
	if err != nil {
		t.Fatalf("parse selected contextual GPOS lookups: %v", err)
	}
	var contextLookup, attachmentLookup *gposPairLookup
	for i := range parsedLookups {
		switch parsedLookups[i].lookupListIndex {
		case 0:
			contextLookup = &parsedLookups[i]
		case 1:
			attachmentLookup = &parsedLookups[i]
		}
	}
	if contextLookup == nil || !contextLookup.featureSelected || len(contextLookup.chainedContextual) != 1 {
		t.Fatalf("parsed ContextPos lookup = %+v, want selected lookup 0 with one ChainContextPos rule", contextLookup)
	}
	if attachmentLookup == nil || attachmentLookup.markBase == nil {
		t.Fatalf("parsed referenced lookup = %+v, want MarkToBase lookup 1", attachmentLookup)
	}
	if gposLookupIgnoresGlyph(*contextLookup, shaped.Clusters[3].GlyphID) ||
		gposLookupIgnoresGlyph(*attachmentLookup, shaped.Clusters[3].GlyphID) {
		t.Fatalf("eligible mark glyph %d was unexpectedly filtered by contextual or attachment lookup", shaped.Clusters[3].GlyphID)
	}
	inputIndices, matched := matchOpenTypeContextRuleWithLookup(shaped.Clusters, 3, contextLookup.chainedContextual[0], contextLookup)
	if !matched || len(inputIndices) != 1 || inputIndices[0] != 3 {
		t.Fatalf("ChainContextPos rule did not match eligible mark at cluster 3: input=%v matched=%v rule=%+v", inputIndices, matched, contextLookup.chainedContextual[0])
	}
	contextualOnly := ShapedText{Clusters: append([]ShapedCluster(nil), shaped.Clusters...)}
	deviceContext := &gposDeviceContext{PPEM: shaper.DevicePPEM}
	coordinates, coordinateErr := shaper.Font.normalizedVariationCoordinatesInAxisOrder(shaper.VariationCoordinates)
	if coordinateErr != nil {
		t.Fatalf("normalize GPOS variation coordinates: %v", coordinateErr)
	}
	deviceContext.Coordinates = coordinates
	if err := applyGPOSContextualLookup(contextualOnly.Clusters, parsedLookups, 0, 1, deviceContext); err != nil {
		t.Fatalf("apply parsed contextual lookup with production device context: %v", err)
	}
	if got := contextualOnly.Clusters[3]; got.XOffset != -475 || got.YOffset != 34 {
		t.Fatalf("direct contextual PosLookupRecord result with production device context = %+v, want offsets (-475,34)", got)
	}
	if err := shaper.applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply parsed ChainContextPos -> MarkToBase after GSUB: %v", err)
	}
	if got := shaped.Clusters[1]; got.GlyphID != 2 || got.Text != "filtered-mark" ||
		got.Advance != 500 || got.XOffset != 7 || got.YOffset != 8 {
		t.Fatalf("filtered mark changed during MarkToBase traversal: %+v", got)
	}
	if got := shaped.Clusters[2]; got.GlyphID != 4 || got.Advance != 500 {
		t.Fatalf("substituted base cluster = %+v, want glyph 4 with metric advance 500", got)
	}
	if got := shaped.Clusters[3]; got.GlyphID != 3 || got.Text != "eligible-mark" ||
		got.XOffset != -475 || got.YOffset != 34 || got.Advance != 500 {
		t.Fatalf("eligible mark attachment = %+v, want glyph 3 offsets (-475,34) and advance 500", got)
	}
}

func TestSFNTShaperGPOSMarkToMarkAfterGSUBChainContextFromGDEF(t *testing.T) {
	gpos := make([]byte, 106)
	binary.BigEndian.PutUint16(gpos[0:], 1)
	binary.BigEndian.PutUint16(gpos[4:], 10)
	binary.BigEndian.PutUint16(gpos[6:], 30)
	binary.BigEndian.PutUint16(gpos[8:], 44)
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 1)
	binary.BigEndian.PutUint16(gpos[28:], 0)
	binary.BigEndian.PutUint16(gpos[30:], 1)
	copy(gpos[32:36], "mark")
	binary.BigEndian.PutUint16(gpos[36:], 8)
	binary.BigEndian.PutUint16(gpos[40:], 1)
	binary.BigEndian.PutUint16(gpos[42:], 0)
	binary.BigEndian.PutUint16(gpos[44:], 1)
	binary.BigEndian.PutUint16(gpos[46:], 4)
	binary.BigEndian.PutUint16(gpos[48:], 6)      // MarkToMark lookup.
	binary.BigEndian.PutUint16(gpos[50:], 0x0100) // MarkAttachmentType = 1.
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 8)
	sub := gpos[56:]
	binary.BigEndian.PutUint16(sub[0:], 1)
	binary.BigEndian.PutUint16(sub[2:], 12)
	binary.BigEndian.PutUint16(sub[4:], 20)
	binary.BigEndian.PutUint16(sub[6:], 1)
	binary.BigEndian.PutUint16(sub[8:], 28)
	binary.BigEndian.PutUint16(sub[10:], 40)
	binary.BigEndian.PutUint16(sub[12:], 1)
	binary.BigEndian.PutUint16(sub[14:], 1)
	binary.BigEndian.PutUint16(sub[16:], 3) // Child mark glyph.
	binary.BigEndian.PutUint16(sub[20:], 1)
	binary.BigEndian.PutUint16(sub[22:], 1)
	binary.BigEndian.PutUint16(sub[24:], 4) // Eligible parent mark glyph.
	binary.BigEndian.PutUint16(sub[28:], 1)
	binary.BigEndian.PutUint16(sub[30:], 0)
	binary.BigEndian.PutUint16(sub[32:], 6)
	binary.BigEndian.PutUint16(sub[34:], 1)
	binary.BigEndian.PutUint16(sub[36:], 3)
	binary.BigEndian.PutUint16(sub[38:], 4)
	binary.BigEndian.PutUint16(sub[40:], 1)
	binary.BigEndian.PutUint16(sub[42:], 4)
	binary.BigEndian.PutUint16(sub[44:], 1)
	binary.BigEndian.PutUint16(sub[46:], 10)
	binary.BigEndian.PutUint16(sub[48:], 20)

	// Parsed ChainContextSubst changes glyph 1 into glyph 4 before GPOS.
	gsub := make([]byte, 110)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	binary.BigEndian.PutUint16(gsub[4:], 10)
	binary.BigEndian.PutUint16(gsub[6:], 30)
	binary.BigEndian.PutUint16(gsub[8:], 44)
	binary.BigEndian.PutUint16(gsub[10:], 1)
	copy(gsub[12:16], "DFLT")
	binary.BigEndian.PutUint16(gsub[16:], 8)
	binary.BigEndian.PutUint16(gsub[18:], 4)
	binary.BigEndian.PutUint16(gsub[24:], 0xffff)
	binary.BigEndian.PutUint16(gsub[26:], 1)
	binary.BigEndian.PutUint16(gsub[30:], 1)
	copy(gsub[32:36], "rlig")
	binary.BigEndian.PutUint16(gsub[36:], 8)
	binary.BigEndian.PutUint16(gsub[40:], 1)
	binary.BigEndian.PutUint16(gsub[44:], 2)
	binary.BigEndian.PutUint16(gsub[46:], 6)
	binary.BigEndian.PutUint16(gsub[48:], 44)
	binary.BigEndian.PutUint16(gsub[50:], 6)
	binary.BigEndian.PutUint16(gsub[52:], 0x0100)
	binary.BigEndian.PutUint16(gsub[54:], 1)
	binary.BigEndian.PutUint16(gsub[56:], 8)
	binary.BigEndian.PutUint16(gsub[58:], 3)
	binary.BigEndian.PutUint16(gsub[60:], 0)
	binary.BigEndian.PutUint16(gsub[62:], 2)
	binary.BigEndian.PutUint16(gsub[64:], 18)
	binary.BigEndian.PutUint16(gsub[66:], 24)
	binary.BigEndian.PutUint16(gsub[68:], 0)
	binary.BigEndian.PutUint16(gsub[70:], 1)
	binary.BigEndian.PutUint16(gsub[72:], 1)
	binary.BigEndian.PutUint16(gsub[74:], 1)
	binary.BigEndian.PutUint16(gsub[76:], 1)
	binary.BigEndian.PutUint16(gsub[78:], 1)
	binary.BigEndian.PutUint16(gsub[80:], 0)
	binary.BigEndian.PutUint16(gsub[82:], 1)
	binary.BigEndian.PutUint16(gsub[84:], 1)
	binary.BigEndian.PutUint16(gsub[86:], 1)
	nested := make([]byte, 22)
	binary.BigEndian.PutUint16(nested[0:], 1)
	binary.BigEndian.PutUint16(nested[4:], 1)
	binary.BigEndian.PutUint16(nested[6:], 8)
	binary.BigEndian.PutUint16(nested[8:], 2)
	binary.BigEndian.PutUint16(nested[10:], 8)
	binary.BigEndian.PutUint16(nested[12:], 1)
	binary.BigEndian.PutUint16(nested[14:], 4)
	binary.BigEndian.PutUint16(nested[16:], 1)
	binary.BigEndian.PutUint16(nested[18:], 1)
	binary.BigEndian.PutUint16(nested[20:], 1)
	copy(gsub[88:], nested)

	// GDEF 1.0: glyphs 2, 3, and 4 are marks. Glyph 2 has
	// attachment class 2 and must be skipped; glyphs 3 and 4 use class 1.
	gdef := make([]byte, 38)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	binary.BigEndian.PutUint16(gdef[4:], 12)  // GlyphClassDef.
	binary.BigEndian.PutUint16(gdef[10:], 26) // MarkAttachClassDef.
	binary.BigEndian.PutUint16(gdef[12:], 1)  // GlyphClassDef format 1.
	binary.BigEndian.PutUint16(gdef[14:], 1)  // First glyph.
	binary.BigEndian.PutUint16(gdef[16:], 4)  // Four glyphs.
	binary.BigEndian.PutUint16(gdef[18:], 1)  // Glyph 1: base.
	binary.BigEndian.PutUint16(gdef[20:], 3)  // Glyph 2: mark.
	binary.BigEndian.PutUint16(gdef[22:], 3)  // Glyph 3: mark.
	binary.BigEndian.PutUint16(gdef[24:], 3)  // Glyph 4: mark.
	binary.BigEndian.PutUint16(gdef[26:], 1)  // MarkAttachClassDef format 1.
	binary.BigEndian.PutUint16(gdef[28:], 2)  // First mark glyph.
	binary.BigEndian.PutUint16(gdef[30:], 3)  // Three glyphs.
	binary.BigEndian.PutUint16(gdef[32:], 2)  // Glyph 2: filtered class.
	binary.BigEndian.PutUint16(gdef[34:], 1)  // Glyph 3: eligible class.
	binary.BigEndian.PutUint16(gdef[36:], 1)  // Glyph 4: eligible class.

	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:], 5)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 5)
	hmtx := make([]byte, 20)
	for i := 0; i < 5; i++ {
		binary.BigEndian.PutUint16(hmtx[i*4:], 500)
	}

	data := make([]byte, 0, len(gsub)+len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "base-context", HasGlyph: true, Advance: 0},
		{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, Advance: 0, XOffset: 7, YOffset: 8},
		{GlyphID: 1, Text: "parent-mark-input", HasGlyph: true, Advance: 0, XOffset: 10, YOffset: 20},
		{GlyphID: 3, Text: "child-mark", HasGlyph: true, Advance: 0, XOffset: 1, YOffset: 2},
	}}
	shaper := SFNTShaper{Font: &FontContainer{data: data, tables: tables}}
	if err := shaper.applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GSUB ChainContextSubst before MarkToMark: %v", err)
	}
	if shaped.Clusters[0].GlyphID != 0 || shaped.Clusters[1].GlyphID != 2 ||
		shaped.Clusters[2].GlyphID != 4 || shaped.Clusters[3].GlyphID != 3 {
		t.Fatalf("post-GSUB glyph sequence = [%d %d %d %d], want [0 2 4 3]",
			shaped.Clusters[0].GlyphID, shaped.Clusters[1].GlyphID,
			shaped.Clusters[2].GlyphID, shaped.Clusters[3].GlyphID)
	}
	if err := shaper.applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply parsed GPOS MarkToMark with GDEF MarkAttachmentType: %v", err)
	}
	filtered := shaped.Clusters[1]
	if filtered.GlyphID != 2 || filtered.Text != "filtered-intermediate-mark" ||
		filtered.XOffset != 7 || filtered.YOffset != 8 || filtered.Advance != 500 {
		t.Fatalf("parsed GDEF filtered mark changed: %+v", filtered)
	}
	child := shaped.Clusters[3]
	if child.XOffset != -483 || child.YOffset != 36 || child.Advance != 500 {
		t.Fatalf("parsed GDEF child mark = %+v, want offsets (-483,36) with prior placement replaced and metric advance 500", child)
	}
}

// TestSFNTShaperGSUBContextualLigatureFeedsGPOSMarkToLigature verifies that a
// ligature produced by a parsed contextual GSUB lookup is consumed by parsed
// GPOS MarkToLigature, while GDEF filters an intervening mark.
func TestSFNTShaperGSUBContextualLigatureFeedsGPOSMarkToLigature(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}
	put32 := func(data []byte, offset int, value uint32) {
		binary.BigEndian.PutUint32(data[offset:offset+4], value)
	}

	// GSUB Lookup 0: ContextSubst Format 3 matches glyphs 1,2 and
	// dispatches Lookup 1 at SequenceIndex 0. Lookup 1 turns 1+2 into 5.
	context := make([]byte, 26)
	put16(context, 0, 3)
	put16(context, 2, 2)  // GlyphCount.
	put16(context, 4, 1)  // SubstCount.
	put16(context, 6, 14) // Coverage for first input.
	put16(context, 8, 20) // Coverage for second input.
	put16(context, 10, 0) // SequenceIndex.
	put16(context, 12, 1) // Nested LigatureSubst lookup.
	put16(context, 14, 1)
	put16(context, 16, 1)
	put16(context, 18, 1)
	put16(context, 20, 1)
	put16(context, 22, 1)
	put16(context, 24, 2)

	ligature := make([]byte, 24)
	put16(ligature, 0, 1)  // LigatureSubst Format 1.
	put16(ligature, 2, 18) // Coverage.
	put16(ligature, 4, 1)  // LigatureSetCount.
	put16(ligature, 6, 8)  // LigatureSet offset.
	put16(ligature, 8, 1)  // LigatureCount.
	put16(ligature, 10, 4) // Ligature offset.
	put16(ligature, 12, 5) // Ligature glyph.
	put16(ligature, 14, 2) // ComponentCount.
	put16(ligature, 16, 2) // Second component glyph.
	put16(ligature, 18, 1) // Coverage Format 1.
	put16(ligature, 20, 1)
	put16(ligature, 22, 1)

	lookupList := make([]byte, 2+4+8+len(context)+8+len(ligature))
	put16(lookupList, 0, 2)
	put16(lookupList, 2, 6)
	put16(lookupList, 4, uint16(6+8+len(context)))
	put16(lookupList, 6, 5) // ContextSubst.
	put16(lookupList, 8, 0)
	put16(lookupList, 10, 1)
	put16(lookupList, 12, 8)
	copy(lookupList[14:], context)
	secondLookup := 6 + 8 + len(context)
	put16(lookupList, secondLookup, 4) // LigatureSubst.
	put16(lookupList, secondLookup+2, 0)
	put16(lookupList, secondLookup+4, 1)
	put16(lookupList, secondLookup+6, 8)
	copy(lookupList[secondLookup+8:], ligature)

	gsub := make([]byte, 44+len(lookupList))
	put32(gsub, 0, 0x00010000)
	put16(gsub, 4, 10) // ScriptList.
	put16(gsub, 6, 30) // FeatureList.
	put16(gsub, 8, 44) // LookupList.
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 28, 0)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 42, 0)
	copy(gsub[44:], lookupList)

	// GPOS MarkToLigature: marks 3 and 4 share class 0. The two
	// component anchors differ so the selected final-component anchor is
	// observable in the resulting offsets.
	gposSubtable := make([]byte, 72)
	put16(gposSubtable, 0, 1)
	put16(gposSubtable, 2, 12)  // MarkCoverage.
	put16(gposSubtable, 4, 20)  // LigatureCoverage.
	put16(gposSubtable, 6, 1)   // ClassCount.
	put16(gposSubtable, 8, 26)  // MarkArray.
	put16(gposSubtable, 10, 48) // LigatureArray.
	put16(gposSubtable, 12, 1)
	put16(gposSubtable, 14, 2)
	put16(gposSubtable, 16, 3)
	put16(gposSubtable, 18, 4)
	put16(gposSubtable, 20, 1)
	put16(gposSubtable, 22, 1)
	put16(gposSubtable, 24, 5)
	put16(gposSubtable, 26, 2)
	put16(gposSubtable, 28, 0)
	put16(gposSubtable, 30, 10)
	put16(gposSubtable, 32, 0)
	put16(gposSubtable, 34, 16)
	put16(gposSubtable, 36, 1)
	put16(gposSubtable, 38, 5)
	put16(gposSubtable, 40, 6)
	put16(gposSubtable, 42, 1)
	put16(gposSubtable, 44, 5)
	put16(gposSubtable, 46, 6)
	put16(gposSubtable, 48, 1)
	put16(gposSubtable, 50, 4)
	put16(gposSubtable, 52, 2)
	put16(gposSubtable, 54, 6)
	put16(gposSubtable, 56, 12)
	put16(gposSubtable, 58, 1)
	put16(gposSubtable, 60, 10)
	put16(gposSubtable, 62, 20)
	put16(gposSubtable, 64, 1)
	put16(gposSubtable, 66, 30)
	put16(gposSubtable, 68, 40)

	gposLookup := make([]byte, 8+len(gposSubtable))
	put16(gposLookup, 0, 5)      // MarkToLigature.
	put16(gposLookup, 2, 0x0100) // MarkAttachmentType = 1.
	put16(gposLookup, 4, 1)
	put16(gposLookup, 6, 8)
	copy(gposLookup[8:], gposSubtable)
	gposLookupList := make([]byte, 2+2+len(gposLookup))
	put16(gposLookupList, 0, 1)
	put16(gposLookupList, 2, 4)
	copy(gposLookupList[4:], gposLookup)
	gpos := make([]byte, 44+len(gposLookupList))
	put32(gpos, 0, 0x00010000)
	put16(gpos, 4, 10)
	put16(gpos, 6, 30)
	put16(gpos, 8, 44)
	put16(gpos, 10, 1)
	copy(gpos[12:16], "DFLT")
	put16(gpos, 16, 8)
	put16(gpos, 18, 4)
	put16(gpos, 24, 0xffff)
	put16(gpos, 26, 1)
	put16(gpos, 28, 0)
	put16(gpos, 30, 1)
	copy(gpos[32:36], "mark")
	put16(gpos, 36, 8)
	put16(gpos, 40, 1)
	put16(gpos, 42, 0)
	copy(gpos[44:], gposLookupList)

	// GDEF: glyph 5 is a ligature; glyphs 2,3,4 are marks.
	// Glyph 2 has attachment class 2 and is filtered by lookup flag 1.
	gdef := make([]byte, 38)
	put32(gdef, 0, 0x00010000)
	put16(gdef, 4, 12)
	put16(gdef, 10, 26)
	put16(gdef, 12, 1)
	put16(gdef, 14, 2)
	put16(gdef, 16, 4)
	put16(gdef, 18, 3)
	put16(gdef, 20, 3)
	put16(gdef, 22, 3)
	put16(gdef, 24, 2)
	put16(gdef, 26, 1)
	put16(gdef, 28, 2)
	put16(gdef, 30, 3)
	put16(gdef, 32, 2)
	put16(gdef, 34, 1)
	put16(gdef, 36, 1)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 6)
	maxp := make([]byte, 6)
	put16(maxp, 4, 6)
	hmtx := make([]byte, 24)
	for i := 0; i < 6; i++ {
		advance := uint16(500)
		if i == 3 || i == 4 {
			// The two eligible mark glyphs have zero advance, as expected
			// by this attachment fixture; the filtered mark (glyph 2)
			// deliberately retains its 500-unit advance.
			advance = 0
		}
		put16(hmtx, i*4, advance)
	}

	data := make([]byte, 0, len(gsub)+len(gpos)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, table []byte) {
		offset := uint32(len(data))
		data = append(data, table...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
	}
	appendTable("GSUB", gsub)
	appendTable("GPOS", gpos)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: data, tables: tables}
	for glyph, want := range map[uint16]uint16{2: 500, 3: 0, 4: 0} {
		advance, _, metricErr := font.GlyphHorizontalMetrics(glyph)
		if metricErr != nil {
			t.Fatalf("read horizontal metrics for glyph %d: %v", glyph, metricErr)
		}
		if advance != want {
			t.Fatalf("glyph %d horizontal advance = %d, want %d", glyph, advance, want)
		}
	}
	shaper := SFNTShaper{Font: font}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, Text: "f", HasGlyph: true, Advance: 500},
		{GlyphID: 2, Text: "i", HasGlyph: true, Advance: 500},
		{GlyphID: 2, Text: "filtered-mark", HasGlyph: true, XOffset: 7, YOffset: 8},
		{GlyphID: 3, Text: "acute-one", HasGlyph: true},
		{GlyphID: 4, Text: "acute-two", HasGlyph: true},
	}}
	if err := shaper.applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply parsed contextual GSUB ligature: %v", err)
	}
	if len(shaped.Clusters) != 4 || shaped.Clusters[0].GlyphID != 5 ||
		shaped.Clusters[0].Text != "fi" ||
		len(shaped.Clusters[0].LigatureComponents) != 2 ||
		shaped.Clusters[0].LigatureComponents[0] != "f" ||
		shaped.Clusters[0].LigatureComponents[1] != "i" {
		t.Fatalf("contextual GSUB ligature result = %#v, want glyph 5 with [f i] components", shaped.Clusters)
	}
	if err := shaper.applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply parsed MarkToLigature after contextual GSUB: %v", err)
	}
	filtered := shaped.Clusters[1]
	if filtered.GlyphID != 2 || filtered.Text != "filtered-mark" ||
		filtered.XOffset != 7 || filtered.YOffset != 8 || filtered.Advance != 500 {
		t.Fatalf("filtered mark changed during GSUB/GPOS: %+v", filtered)
	}
	// Both marks attach to the final ligature component (30,40), not the
	// first component (10,20). The intervening filtered mark remains in the
	// advance accumulation because filtering skips attachment candidates,
	// not the shaped glyph's horizontal contribution.
	for _, index := range []int{2, 3} {
		mark := shaped.Clusters[index]
		if mark.XOffset != -975 || mark.YOffset != 34 || mark.Advance != 0 {
			t.Errorf("mark %d after GSUB→MarkToLigature = %+v, want offsets (-975,34) and zero advance", index, mark)
		}
	}
}

func TestApplyOpenTypeMarkToLigatureSelectsComponentFromNonContiguousSourceSpan(t *testing.T) {
	lookup := &gposMarkLigatureLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
			4: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		ligatures: map[uint16]gposMarkLigatureAttach{
			5: {Components: [][]*gposMarkBaseAnchor{
				{{X: 10, Y: 20}},
				{{X: 30, Y: 40}},
				{{X: 50, Y: 60}},
			}},
		},
		classCount: 1,
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{
			GlyphID: 5, Text: "ffi", HasGlyph: true, Advance: 500,
			LigatureComponents: []string{"f", "f", "i"},
		},
		{
			GlyphID: 3, Text: "acute-on-first-component", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
		{
			Text: "f", LigatureSpanContinuation: true,
		},
		{
			GlyphID: 4, Text: "acute-on-second-component", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
		{
			Text: "i", LigatureSpanContinuation: true,
		},
		{
			GlyphID: 3, Text: "acute-on-third-component", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
		{
			GlyphID: 4, Text: "acute-after-ligature-span", HasGlyph: true,
		},
	}}
	if err := applyOpenTypeMarkToLigature(&shaped, lookup, 1); err != nil {
		t.Fatalf("apply MarkToLigature to non-contiguous source span: %v", err)
	}
	first := shaped.Clusters[1]
	if first.XOffset != -495 || first.YOffset != 14 {
		t.Fatalf("mark inside first component span offsets = (%v,%v), want (-495,14)", first.XOffset, first.YOffset)
	}
	second := shaped.Clusters[3]
	if second.XOffset != -475 || second.YOffset != 34 {
		t.Fatalf("mark inside second component span offsets = (%v,%v), want (-475,34)", second.XOffset, second.YOffset)
	}
	third := shaped.Clusters[5]
	if third.XOffset != -455 || third.YOffset != 54 {
		t.Fatalf("mark inside third component span offsets = (%v,%v), want (-455,54)", third.XOffset, third.YOffset)
	}
	final := shaped.Clusters[6]
	if final.XOffset != -455 || final.YOffset != 54 {
		t.Fatalf("mark after complete ligature span offsets = (%v,%v), want (-455,54)", final.XOffset, final.YOffset)
	}
	if shaped.Clusters[0].GlyphID != 5 || shaped.Clusters[0].Text != "ffi" ||
		len(shaped.Clusters[0].LigatureComponents) != 3 ||
		shaped.Clusters[2].HasGlyph || shaped.Clusters[2].Text != "f" ||
		!shaped.Clusters[2].LigatureSpanContinuation ||
		shaped.Clusters[4].HasGlyph || shaped.Clusters[4].Text != "i" ||
		!shaped.Clusters[4].LigatureSpanContinuation {
		t.Fatalf("ligature source metadata changed during mark attachment: %#v", shaped.Clusters)
	}
}

func TestApplyOpenTypeMarkToLigatureCountsNestedSourceComponents(t *testing.T) {
	lookup := &gposMarkLigatureLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		ligatures: map[uint16]gposMarkLigatureAttach{
			5: {Components: [][]*gposMarkBaseAnchor{
				{{X: 10, Y: 20}},
				{{X: 30, Y: 40}},
				{{X: 50, Y: 60}},
				{{X: 70, Y: 80}},
			}},
		},
		classCount: 1,
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{
			GlyphID: 5, Text: "afix", HasGlyph: true, Advance: 500,
			LigatureComponents: []string{"a", "f", "i", "x"},
		},
		{
			Text: "fi", LigatureSpanContinuation: true,
			LigatureComponents: []string{"f", "i"},
		},
		{
			GlyphID: 3, Text: "acute-after-nested-component", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
		{
			Text: "x", LigatureSpanContinuation: true,
			LigatureComponents: []string{"x"},
		},
		{
			GlyphID: 3, Text: "acute-after-complete-span", HasGlyph: true,
		},
	}}
	if err := applyOpenTypeMarkToLigature(&shaped, lookup, 1); err != nil {
		t.Fatalf("apply MarkToLigature with nested source component: %v", err)
	}
	nested := shaped.Clusters[2]
	if nested.XOffset != -455 || nested.YOffset != 54 {
		t.Fatalf("mark after nested source component offsets = (%v,%v), want (-455,54)", nested.XOffset, nested.YOffset)
	}
	final := shaped.Clusters[4]
	if final.XOffset != -435 || final.YOffset != 74 {
		t.Fatalf("mark after complete nested ligature span offsets = (%v,%v), want (-435,74)", final.XOffset, final.YOffset)
	}
	if shaped.Clusters[1].HasGlyph || shaped.Clusters[1].Text != "fi" ||
		len(shaped.Clusters[1].LigatureComponents) != 2 ||
		shaped.Clusters[1].LigatureComponents[0] != "f" ||
		shaped.Clusters[1].LigatureComponents[1] != "i" {
		t.Fatalf("nested source component mapping was not retained: %+v", shaped.Clusters[1])
	}
}

func TestApplyOpenTypeMarkToLigatureVariationSelectorContinuationDoesNotAdvanceComponent(t *testing.T) {
	lookup := &gposMarkLigatureLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		ligatures: map[uint16]gposMarkLigatureAttach{
			5: {Components: [][]*gposMarkBaseAnchor{
				{{X: 10, Y: 20}},
				{{X: 30, Y: 40}},
			}},
		},
		classCount: 1,
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{
			GlyphID: 5, Text: "fi", HasGlyph: true, Advance: 500,
			LigatureComponents: []string{"f", "i"},
		},
		{
			Text: "\uFE0F", LigatureSpanContinuation: true,
		},
		{
			Text: "\U000E0100", LigatureSpanContinuation: true,
		},
		{
			Text: "i", LigatureSpanContinuation: true,
			LigatureComponents: []string{"i"},
		},
		{
			GlyphID: 3, Text: "acute-inside-span", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
		{
			GlyphID: 3, Text: "acute-after-span", HasGlyph: true,
		},
	}}
	if err := applyOpenTypeMarkToLigature(&shaped, lookup, 1); err != nil {
		t.Fatalf("apply MarkToLigature across variation-selector continuation: %v", err)
	}
	inside := shaped.Clusters[4]
	if inside.XOffset != -475 || inside.YOffset != 34 {
		t.Fatalf("mark after standalone variation selectors and second component offsets = (%v,%v), want (-475,34)", inside.XOffset, inside.YOffset)
	}
	after := shaped.Clusters[5]
	if after.XOffset != -475 || after.YOffset != 34 {
		t.Fatalf("mark after complete ligature span offsets = (%v,%v), want (-475,34)", after.XOffset, after.YOffset)
	}
	if shaped.Clusters[1].Text != "\uFE0F" || !shaped.Clusters[1].LigatureSpanContinuation ||
		shaped.Clusters[2].Text != "\U000E0100" || !shaped.Clusters[2].LigatureSpanContinuation ||
		shaped.Clusters[3].Text != "i" || !shaped.Clusters[3].LigatureSpanContinuation ||
		len(shaped.Clusters[3].LigatureComponents) != 1 || shaped.Clusters[3].LigatureComponents[0] != "i" {
		t.Fatalf("source-only continuation metadata changed during mark attachment: %+v", shaped.Clusters[1:4])
	}

	// A variation selector may also be carried in the same source cluster as
	// its base character. It must be stripped for component matching, while
	// the source text itself remains intact.
	combined := ShapedText{Clusters: []ShapedCluster{
		{
			GlyphID: 5, Text: "fi", HasGlyph: true, Advance: 500,
			LigatureComponents: []string{"f", "i"},
		},
		{
			Text: "i\uFE0F\U000E0100", LigatureSpanContinuation: true,
		},
		{
			GlyphID: 3, Text: "acute-inside-combined-selector-span", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
		{
			GlyphID: 3, Text: "acute-after-combined-selector-span", HasGlyph: true,
		},
	}}
	if err := applyOpenTypeMarkToLigature(&combined, lookup, 1); err != nil {
		t.Fatalf("apply MarkToLigature across combined variation-selector source: %v", err)
	}
	for _, index := range []int{2, 3} {
		if combined.Clusters[index].XOffset != -475 || combined.Clusters[index].YOffset != 34 {
			t.Fatalf("mark at cluster %d with combined variation-selector source offsets = (%v,%v), want (-475,34)",
				index, combined.Clusters[index].XOffset, combined.Clusters[index].YOffset)
		}
	}
	if combined.Clusters[1].Text != "i\uFE0F\U000E0100" || len(combined.Clusters[1].LigatureComponents) != 0 {
		t.Fatalf("combined variation-selector source metadata changed: %+v", combined.Clusters[1])
	}

	// A single source-only continuation can preserve multiple flattened
	// components. Each component may carry its own trailing selector; both
	// selectors must be ignored for matching without collapsing either
	// component or changing the source metadata.
	multi := ShapedText{Clusters: []ShapedCluster{
		{
			GlyphID: 5, Text: "fij", HasGlyph: true, Advance: 500,
			LigatureComponents: []string{"f", "i", "j"},
		},
		{
			Text: "i\uFE0Fj\U000E0100", LigatureSpanContinuation: true,
			LigatureComponents: []string{"i\uFE0F", "j\U000E0100"},
		},
		{
			GlyphID: 3, Text: "acute-inside-multi-component-span", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
		{
			GlyphID: 3, Text: "acute-after-multi-component-span", HasGlyph: true,
		},
	}}
	multiLookup := &gposMarkLigatureLookup{
		marks: lookup.marks,
		ligatures: map[uint16]gposMarkLigatureAttach{
			5: {Components: [][]*gposMarkBaseAnchor{
				{{X: 10, Y: 20}},
				{{X: 30, Y: 40}},
				{{X: 50, Y: 60}},
			}},
		},
		classCount: 1,
	}
	if err := applyOpenTypeMarkToLigature(&multi, multiLookup, 1); err != nil {
		t.Fatalf("apply MarkToLigature across multi-component selector continuation: %v", err)
	}
	for _, index := range []int{2, 3} {
		if multi.Clusters[index].XOffset != -455 || multi.Clusters[index].YOffset != 54 {
			t.Fatalf("multi-component selector mark at cluster %d offsets = (%v,%v), want (-455,54)",
				index, multi.Clusters[index].XOffset, multi.Clusters[index].YOffset)
		}
	}
	if multi.Clusters[1].Text != "i\uFE0Fj\U000E0100" ||
		len(multi.Clusters[1].LigatureComponents) != 2 ||
		multi.Clusters[1].LigatureComponents[0] != "i\uFE0F" ||
		multi.Clusters[1].LigatureComponents[1] != "j\U000E0100" {
		t.Fatalf("multi-component selector continuation metadata changed: %+v", multi.Clusters[1])
	}

	// The same flattened component sequence can arrive in separate adjacent
	// source-only continuation clusters. Component matching must accumulate
	// both clusters rather than restarting or consuming an extra component.
	adjacent := ShapedText{Clusters: []ShapedCluster{
		{
			GlyphID: 5, Text: "fij", HasGlyph: true, Advance: 500,
			LigatureComponents: []string{"f", "i", "j"},
		},
		{
			Text: "i\uFE0F", LigatureSpanContinuation: true,
			LigatureComponents: []string{"i\uFE0F"},
		},
		{
			Text: "j\U000E0100", LigatureSpanContinuation: true,
			LigatureComponents: []string{"j\U000E0100"},
		},
		{
			GlyphID: 3, Text: "acute-inside-adjacent-continuations", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
		{
			GlyphID: 3, Text: "acute-after-adjacent-continuations", HasGlyph: true,
		},
	}}
	if err := applyOpenTypeMarkToLigature(&adjacent, multiLookup, 1); err != nil {
		t.Fatalf("apply MarkToLigature across adjacent selector continuations: %v", err)
	}
	for _, index := range []int{3, 4} {
		if adjacent.Clusters[index].XOffset != -455 || adjacent.Clusters[index].YOffset != 54 {
			t.Fatalf("adjacent-continuation mark at cluster %d offsets = (%v,%v), want (-455,54)",
				index, adjacent.Clusters[index].XOffset, adjacent.Clusters[index].YOffset)
		}
	}
	if adjacent.Clusters[1].Text != "i\uFE0F" || adjacent.Clusters[1].LigatureComponents[0] != "i\uFE0F" ||
		adjacent.Clusters[2].Text != "j\U000E0100" || adjacent.Clusters[2].LigatureComponents[0] != "j\U000E0100" {
		t.Fatalf("adjacent selector continuation metadata changed: %+v", adjacent.Clusters[1:3])
	}

	// Once an earlier continuation advances the component index, a later
	// continuation that disagrees with the next ligature component must make
	// the mapping unusable. It must not silently retain the earlier index and
	// attach the mark to the wrong anchor.
	inconsistent := ShapedText{Clusters: []ShapedCluster{
		{
			GlyphID: 5, Text: "fij", HasGlyph: true, Advance: 500,
			LigatureComponents: []string{"f", "i", "j"},
		},
		{
			Text: "i", LigatureSpanContinuation: true,
			LigatureComponents: []string{"i"},
		},
		{
			Text: "x", LigatureSpanContinuation: true,
			LigatureComponents: []string{"x"},
		},
		{
			GlyphID: 3, Text: "acute-after-inconsistent-continuation", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
	}}
	if err := applyOpenTypeMarkToLigature(&inconsistent, multiLookup, 1); err != nil {
		t.Fatalf("apply MarkToLigature with inconsistent continuation metadata: %v", err)
	}
	if inconsistent.Clusters[3].XOffset != 0 || inconsistent.Clusters[3].YOffset != 0 {
		t.Fatalf("inconsistent continuation metadata attached mark to an anchor: offsets = (%v,%v), want (0,0)",
			inconsistent.Clusters[3].XOffset, inconsistent.Clusters[3].YOffset)
	}
	if inconsistent.Clusters[1].Text != "i" || inconsistent.Clusters[1].LigatureComponents[0] != "i" ||
		inconsistent.Clusters[2].Text != "x" || inconsistent.Clusters[2].LigatureComponents[0] != "x" {
		t.Fatalf("inconsistent continuation source metadata was modified: %+v", inconsistent.Clusters[1:3])
	}

	// A continuation that supplies more components than the ligature has
	// must also invalidate the mapping rather than falling back to component 1.
	overrun := ShapedText{Clusters: []ShapedCluster{
		{
			GlyphID: 5, Text: "fij", HasGlyph: true, Advance: 500,
			LigatureComponents: []string{"f", "i", "j"},
		},
		{
			Text: "ijk", LigatureSpanContinuation: true,
			LigatureComponents: []string{"i", "j", "k"},
		},
		{
			GlyphID: 3, Text: "acute-after-component-overrun", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
	}}
	if err := applyOpenTypeMarkToLigature(&overrun, multiLookup, 1); err != nil {
		t.Fatalf("apply MarkToLigature with continuation component overrun: %v", err)
	}
	if overrun.Clusters[2].XOffset != 0 || overrun.Clusters[2].YOffset != 0 {
		t.Fatalf("component overrun attached mark to an anchor: offsets = (%v,%v), want (0,0)",
			overrun.Clusters[2].XOffset, overrun.Clusters[2].YOffset)
	}

	// Flattened metadata must be a faithful representation of the source text
	// in its continuation cluster; matching components alone is insufficient.
	sourceMismatch := ShapedText{Clusters: []ShapedCluster{
		{
			GlyphID: 5, Text: "fij", HasGlyph: true, Advance: 500,
			LigatureComponents: []string{"f", "i", "j"},
		},
		{
			Text: "x", LigatureSpanContinuation: true,
			LigatureComponents: []string{"i"},
		},
		{
			GlyphID: 3, Text: "acute-after-source-metadata-mismatch", HasGlyph: true,
			LigatureSpanContinuation: true,
		},
	}}
	if err := applyOpenTypeMarkToLigature(&sourceMismatch, multiLookup, 1); err != nil {
		t.Fatalf("apply MarkToLigature with source/metadata mismatch: %v", err)
	}
	if sourceMismatch.Clusters[2].XOffset != 0 || sourceMismatch.Clusters[2].YOffset != 0 {
		t.Fatalf("source/metadata mismatch attached mark to an anchor: offsets = (%v,%v), want (0,0)",
			sourceMismatch.Clusters[2].XOffset, sourceMismatch.Clusters[2].YOffset)
	}
	if sourceMismatch.Clusters[1].Text != "x" || sourceMismatch.Clusters[1].LigatureComponents[0] != "i" {
		t.Fatalf("source/metadata mismatch mutated continuation: %+v", sourceMismatch.Clusters[1])
	}
}

// TestGPOSMarkToMarkPreflightRejectsMalformedFlagsWithoutMutation verifies
// that a later selected MarkToMark Lookup with invalid flags is rejected
// before an earlier valid Lookup can change any mark offsets.
func TestGPOSMarkToMarkPreflightRejectsMalformedFlagsWithoutMutation(t *testing.T) {
	shaped := &ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: 100, XOffset: 10, YOffset: 20},
		{GlyphID: 3, HasGlyph: true, XOffset: 1, YOffset: 2},
	}}
	before := &ShapedText{Clusters: append([]ShapedCluster(nil), shaped.Clusters...)}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			featureSelected: true,
			markMark: &gposMarkMarkLookup{
				marks: map[uint16]gposMarkBaseRecord{
					3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
				},
				mark2: map[uint16][]*gposMarkBaseAnchor{
					4: {{X: 50, Y: 40}},
				},
				classCount: 1,
			},
		},
		{
			lookupListIndex: 1,
			lookupFlag:      0x0020, // Reserved LookupFlag bit.
			featureSelected: true,
			markMark:        &gposMarkMarkLookup{},
		},
	}
	if err := applyGPOSMarkToMarkAttachments(shaped, lookups, 1, nil); err == nil || !strings.Contains(err.Error(), "reserved bits set") {
		t.Fatalf("MarkToMark preflight error = %v, want reserved LookupFlag error", err)
	}
	if !reflect.DeepEqual(shaped, before) {
		t.Fatalf("invalid later LookupFlag partially changed MarkToMark offsets: got %+v, want %+v", shaped, before)
	}
}

// TestGPOSMarkToMarkSubtablePrecedenceIsScopedToLookup verifies that the
// first matching MarkToMark subtable wins within one Lookup, while a later
// LookupList entry remains independently eligible to position the same mark.
func TestGPOSMarkToMarkSubtablePrecedenceIsScopedToLookup(t *testing.T) {
	shaped := &ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, XOffset: 10, YOffset: 20},
		{GlyphID: 3, HasGlyph: true, XOffset: 1, YOffset: 2},
	}}
	makeLookup := func(markAnchorX, parentAnchorX int16) *gposMarkMarkLookup {
		return &gposMarkMarkLookup{
			marks: map[uint16]gposMarkBaseRecord{
				3: {Class: 0, Anchor: gposMarkBaseAnchor{X: markAnchorX, Y: 6}},
			},
			mark2: map[uint16][]*gposMarkBaseAnchor{
				4: {{X: parentAnchorX, Y: 40}},
			},
			classCount: 1,
		}
	}
	lookups := []gposPairLookup{
		{lookupListIndex: 5, featureSelected: true, markMark: makeLookup(5, 50)},
		// Same LookupList entry: this matching subtable must not replace the
		// first subtable's attachment for the same child-glyph occurrence.
		{lookupListIndex: 5, featureSelected: true, markMark: makeLookup(100, 500)},
		// A distinct LookupList entry has independent match state and applies
		// after the first Lookup, replacing the child's previous placement.
		{lookupListIndex: 6, featureSelected: true, markMark: makeLookup(7, 60)},
	}
	if err := applyGPOSMarkToMarkAttachments(shaped, lookups, 1, nil); err != nil {
		t.Fatalf("apply ordered MarkToMark lookups: %v", err)
	}
	got := shaped.Clusters[1]
	if got.XOffset != 63 || got.YOffset != 54 {
		t.Fatalf("MarkToMark child offset = (%v,%v), want (63,54): first matching subtable in Lookup 5 then independent Lookup 6", got.XOffset, got.YOffset)
	}
}

// TestApplyOpenTypeMarkToMarkResolvesChainedParentOffsets verifies that a
// child mark uses the already-resolved offset of its parent mark, not the
// parent's original unpositioned origin.
func TestApplyOpenTypeMarkToMarkResolvesChainedParentOffsets(t *testing.T) {
	lookup := &gposMarkMarkLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
			2: {Class: 0, Anchor: gposMarkBaseAnchor{X: 7, Y: 8}},
		},
		mark2: map[uint16][]*gposMarkBaseAnchor{
			4: {{X: 50, Y: 40}},
			3: {{X: 20, Y: 30}},
		},
		classCount: 1,
	}
	shaped := &ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: 100},
		{GlyphID: 3, HasGlyph: true},
		{GlyphID: 2, HasGlyph: true},
	}}
	if err := applyOpenTypeMarkToMarkWithLookup(shaped, lookup, nil, 1); err != nil {
		t.Fatalf("apply chained MarkToMark attachments: %v", err)
	}
	if got := shaped.Clusters[1]; got.XOffset != -55 || got.YOffset != 34 {
		t.Fatalf("parent mark offset = (%v,%v), want (-55,34)", got.XOffset, got.YOffset)
	}
	if got := shaped.Clusters[2]; got.XOffset != -42 || got.YOffset != 56 {
		t.Fatalf("child mark offset = (%v,%v), want (-42,56) using resolved parent origin", got.XOffset, got.YOffset)
	}
}

func TestApplyOpenTypeMarkToMarkIncludesIgnoredGlyphAdvances(t *testing.T) {
	lookup := &gposMarkMarkLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		mark2: map[uint16][]*gposMarkBaseAnchor{
			4: {{X: 50, Y: 40}},
		},
		classCount: 1,
	}
	flags := &gposPairLookup{
		// MarkAttachmentType 1 ignores the intervening mark (class 2) but
		// allows the target mark (class 1) to participate in the lookup.
		lookupFlag: 0x0100,
		glyphDefinition: &gposGlyphDefinition{
			glyphClasses:      []uint16{0, 0, 0, 3, 0, 0, 0, 0, 0, 3},
			markAttachClasses: []uint16{0, 0, 0, 1, 0, 0, 0, 0, 0, 2},
		},
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: 100},
		// This mark is ignored for lookup matching but still advances the run.
		{GlyphID: 9, HasGlyph: true, Advance: 30},
		{GlyphID: 3, HasGlyph: true},
	}}
	if err := applyOpenTypeMarkToMarkWithLookupInPlace(&shaped, lookup, flags, 1); err != nil {
		t.Fatalf("apply MarkToMark across ignored mark: %v", err)
	}
	mark := shaped.Clusters[2]
	if mark.XOffset != -85 || mark.YOffset != 34 {
		t.Fatalf("MarkToMark offsets = (%v,%v), want (-85,34) after parent and ignored advances", mark.XOffset, mark.YOffset)
	}
	if shaped.Clusters[1].XOffset != 0 || shaped.Clusters[1].YOffset != 0 {
		t.Fatalf("ignored intervening mark was unexpectedly modified: %+v", shaped.Clusters[1])
	}
}

func TestApplyOpenTypeMarkToBaseInheritsPositionedBaseOffset(t *testing.T) {
	lookup := &gposMarkBaseLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		bases: map[uint16][]*gposMarkBaseAnchor{
			4: {{X: 50, Y: 40}},
		},
		classCount: 1,
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: 100, XOffset: 12, YOffset: -4},
		{GlyphID: 3, HasGlyph: true, XOffset: 2, YOffset: 3},
	}}
	if err := applyOpenTypeMarkToBaseWithLookupInPlace(&shaped, lookup, nil, 1); err != nil {
		t.Fatalf("apply MarkToBase with positioned base: %v", err)
	}
	mark := shaped.Clusters[1]
	if mark.XOffset != -41 || mark.YOffset != 33 {
		t.Fatalf("MarkToBase offsets = (%v,%v), want (-41,33) including base positioning", mark.XOffset, mark.YOffset)
	}
}

func TestApplyOpenTypeMarkToLigatureInheritsPositionedLigatureOffset(t *testing.T) {
	lookup := &gposMarkLigatureLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		ligatures: map[uint16]gposMarkLigatureAttach{
			4: {Components: [][]*gposMarkBaseAnchor{{{X: 50, Y: 40}}}},
		},
		classCount: 1,
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: 100, XOffset: 12, YOffset: -4, LigatureComponents: []string{"fi"}},
		{GlyphID: 3, HasGlyph: true, XOffset: 2, YOffset: 3},
	}}
	if err := applyOpenTypeMarkToLigatureWithLookupInPlace(&shaped, lookup, nil, 1); err != nil {
		t.Fatalf("apply MarkToLigature with positioned ligature: %v", err)
	}
	mark := shaped.Clusters[1]
	if mark.XOffset != -41 || mark.YOffset != 33 {
		t.Fatalf("MarkToLigature offsets = (%v,%v), want (-41,33) including ligature positioning", mark.XOffset, mark.YOffset)
	}
}

func TestApplyOpenTypeMarkToBaseRejectsNonFiniteAdvanceWithoutMutation(t *testing.T) {
	lookup := &gposMarkBaseLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		bases: map[uint16][]*gposMarkBaseAnchor{
			4: {{X: 50, Y: 40}},
		},
		classCount: 1,
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: math.Inf(1), XOffset: 12, YOffset: -4},
		{GlyphID: 3, HasGlyph: true, XOffset: 2, YOffset: 3},
	}}
	if err := applyOpenTypeMarkToBaseWithLookup(&shaped, lookup, nil, 1); err == nil {
		t.Fatal("expected non-finite MarkToBase advance to be rejected")
	}
	mark := shaped.Clusters[1]
	if mark.XOffset != 2 || mark.YOffset != 3 {
		t.Fatalf("failed MarkToBase partially mutated mark offsets to (%v,%v)", mark.XOffset, mark.YOffset)
	}
}

func TestApplyOpenTypeMarkToBaseSkipsUncoveredGDEFMarks(t *testing.T) {
	lookup := &gposMarkBaseLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		bases: map[uint16][]*gposMarkBaseAnchor{
			4: {{X: 50, Y: 40}},
		},
		classCount: 1,
	}
	flags := &gposPairLookup{
		lookupFlag: 0x0100,
		glyphDefinition: &gposGlyphDefinition{
			glyphClasses:      []uint16{0, 0, 0, 3, 1, 3},
			markAttachClasses: []uint16{0, 0, 0, 1, 0, 2},
		},
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: 100},
		{GlyphID: 5, HasGlyph: true, Advance: 20},
		{GlyphID: 3, HasGlyph: true},
	}}
	if err := applyOpenTypeMarkToBaseWithLookupInPlace(&shaped, lookup, flags, 1); err != nil {
		t.Fatalf("apply MarkToBase across uncovered GDEF mark: %v", err)
	}
	if got := shaped.Clusters[2].XOffset; got != -75 {
		t.Fatalf("MarkToBase XOffset = %v, want -75 after skipping uncovered mark and preserving its advance", got)
	}
}

func TestApplyOpenTypeMarkToLigatureSkipsUncoveredGDEFMarks(t *testing.T) {
	lookup := &gposMarkLigatureLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		ligatures: map[uint16]gposMarkLigatureAttach{
			4: {Components: [][]*gposMarkBaseAnchor{{{X: 50, Y: 40}}}},
		},
		classCount: 1,
	}
	flags := &gposPairLookup{
		lookupFlag: 0x0100,
		glyphDefinition: &gposGlyphDefinition{
			glyphClasses:      []uint16{0, 0, 0, 3, 2, 3},
			markAttachClasses: []uint16{0, 0, 0, 1, 0, 2},
		},
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: 100, LigatureComponents: []string{"fi"}},
		{GlyphID: 5, HasGlyph: true, Advance: 20},
		{GlyphID: 3, HasGlyph: true},
	}}
	if err := applyOpenTypeMarkToLigatureWithLookupInPlace(&shaped, lookup, flags, 1); err != nil {
		t.Fatalf("apply MarkToLigature across uncovered GDEF mark: %v", err)
	}
	if got := shaped.Clusters[2].XOffset; got != -75 {
		t.Fatalf("MarkToLigature XOffset = %v, want -75 after skipping uncovered mark and preserving its advance", got)
	}
}

func TestApplyOpenTypeMarkToMarkDoesNotSkipParticipatingNonMarkGlyph(t *testing.T) {
	lookup := &gposMarkMarkLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		mark2: map[uint16][]*gposMarkBaseAnchor{
			4: {{X: 50, Y: 40}},
		},
		classCount: 1,
	}
	flags := &gposPairLookup{glyphDefinition: &gposGlyphDefinition{
		glyphClasses: []uint16{0, 0, 0, 3, 3, 1},
	}}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: 100},
		// This base glyph participates in the lookup and therefore separates
		// the earlier Mark2 from the target Mark1.
		{GlyphID: 5, HasGlyph: true, Advance: 20},
		{GlyphID: 3, HasGlyph: true, XOffset: 7, YOffset: 8},
	}}
	if err := applyOpenTypeMarkToMarkWithLookupInPlace(&shaped, lookup, flags, 1); err != nil {
		t.Fatalf("apply MarkToMark with intervening participating base: %v", err)
	}
	mark := shaped.Clusters[2]
	if mark.XOffset != 7 || mark.YOffset != 8 {
		t.Fatalf("MarkToMark crossed participating non-Mark glyph: offsets = (%v,%v), want unchanged (7,8)", mark.XOffset, mark.YOffset)
	}
}

// TestApplyOpenTypeMarkToMarkStopsAtUncoveredVisibleGDEFMark verifies that
// MarkToMark does not attach through a visible GDEF mark outside Mark2
// Coverage, even when an earlier glyph is a valid Mark2 parent.
func TestApplyOpenTypeMarkToMarkStopsAtUncoveredVisibleGDEFMark(t *testing.T) {
	lookup := &gposMarkMarkLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		mark2: map[uint16][]*gposMarkBaseAnchor{
			4: {{X: 50, Y: 40}},
		},
		classCount: 1,
	}
	flags := &gposPairLookup{
		glyphDefinition: &gposGlyphDefinition{
			glyphClasses: []uint16{0, 0, 0, 3, 3},
		},
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: 100, XOffset: 10, YOffset: 20},
		// This visible mark is not in Mark2 Coverage and must block traversal.
		{GlyphID: 5, HasGlyph: true, Advance: 20, XOffset: 7, YOffset: 8},
		{GlyphID: 3, HasGlyph: true, XOffset: 1, YOffset: 2},
	}}
	if err := applyOpenTypeMarkToMarkWithLookupInPlace(&shaped, lookup, flags, 1); err != nil {
		t.Fatalf("apply MarkToMark with uncovered visible GDEF mark: %v", err)
	}
	mark := shaped.Clusters[2]
	if mark.XOffset != 1 || mark.YOffset != 2 {
		t.Fatalf("MarkToMark crossed uncovered visible GDEF mark: offsets = (%v,%v), want unchanged (1,2)", mark.XOffset, mark.YOffset)
	}
}

// TestApplyOpenTypeMarkToMarkRejectsNonFiniteAdvanceWithoutMutation verifies
// that an invalid parent/ignored-glyph advance cannot partially reposition a
// Mark1 glyph.
func TestApplyOpenTypeMarkToMarkRejectsNonFiniteAdvanceWithoutMutation(t *testing.T) {
	lookup := &gposMarkMarkLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 5, Y: 6}},
		},
		mark2: map[uint16][]*gposMarkBaseAnchor{
			4: {{X: 50, Y: 40}},
		},
		classCount: 1,
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: math.Inf(1), XOffset: 12, YOffset: -4},
		{GlyphID: 3, HasGlyph: true, XOffset: 2, YOffset: 3},
	}}
	if err := applyOpenTypeMarkToMarkWithLookup(&shaped, lookup, nil, 1); err == nil {
		t.Fatal("expected non-finite MarkToMark advance to be rejected")
	}
	mark := shaped.Clusters[1]
	if mark.XOffset != 2 || mark.YOffset != 3 {
		t.Fatalf("failed MarkToMark partially mutated mark offsets to (%v,%v)", mark.XOffset, mark.YOffset)
	}
}

// TestApplyOpenTypeCursiveSkipsIgnoredMarksBetweenJoiningGlyphs verifies
// that LookupFlag filtering lets CursivePos connect the neighboring eligible
// glyphs without modifying the skipped mark cluster.
func TestApplyOpenTypeCursiveSkipsIgnoredMarksBetweenJoiningGlyphs(t *testing.T) {
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, HasGlyph: true, Advance: 5},
		{GlyphID: 2, HasGlyph: true, Advance: 11, XOffset: 7, YOffset: 9},
		{GlyphID: 3, HasGlyph: true, Advance: 7, XOffset: 1, YOffset: 2},
	}}
	beforeIgnored := shaped.Clusters[1]
	flags := &gposPairLookup{
		lookupFlag: 0x0008, // IgnoreMarks.
		glyphDefinition: &gposGlyphDefinition{
			glyphClasses:     []uint16{0, 0, 3, 0},
			hasGlyphClassDef: true,
		},
		matchedCursivePairs: make(map[uint64]bool),
	}
	lookup := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
		1: {Exit: &gposMarkBaseAnchor{X: 10, Y: 20}},
		3: {Entry: &gposMarkBaseAnchor{X: 3, Y: 4}},
	}}
	if err := applyOpenTypeCursivePositioningWithLookup(&shaped, lookup, flags, 1); err != nil {
		t.Fatalf("apply CursivePos across ignored mark: %v", err)
	}
	if got := shaped.Clusters[2]; got.XOffset != 23 || got.YOffset != 16 {
		t.Fatalf("CursivePos did not connect eligible glyphs across ignored mark: got %+v, want XOffset=23 YOffset=16", got)
	}
	if got := shaped.Clusters[1]; !reflect.DeepEqual(got, beforeIgnored) {
		t.Fatalf("CursivePos changed ignored mark cluster: got %+v, want %+v", got, beforeIgnored)
	}
	if !flags.matchedCursivePairs[uint64(2)] {
		t.Fatal("CursivePos did not record the matched eligible glyph pair")
	}
}

// TestApplyOpenTypeCursiveHonorsGDEFMarkFilteringAndAttachmentType verifies
// that CursivePos neighbor selection uses both GDEF mark filtering mechanisms.
func TestApplyOpenTypeCursiveHonorsGDEFMarkFilteringAndAttachmentType(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		flag                  uint16
		filterSet             [][]uint16
		attachClasses         []uint16
		hasMarkAttachClassDef bool
	}{
		{
			name:      "UseMarkFilteringSet",
			flag:      0x0010,
			filterSet: [][]uint16{{3}},
		},
		{
			name:                  "MarkAttachmentType",
			flag:                  0x0200,
			attachClasses:         []uint16{0, 0, 1, 2},
			hasMarkAttachClassDef: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shaped := ShapedText{Clusters: []ShapedCluster{
				{GlyphID: 1, HasGlyph: true, Advance: 5},
				{GlyphID: 2, HasGlyph: true, Advance: 11, XOffset: 7, YOffset: 9},
				{GlyphID: 3, HasGlyph: true, Advance: 7, XOffset: 1, YOffset: 2},
			}}
			beforeFiltered := shaped.Clusters[1]
			gdef := &gposGlyphDefinition{
				glyphClasses:          []uint16{0, 0, 3, 0},
				markAttachClasses:     tc.attachClasses,
				hasMarkAttachClassDef: tc.hasMarkAttachClassDef,
				markGlyphSets:         tc.filterSet,
			}
			flags := &gposPairLookup{
				lookupFlag:          tc.flag,
				markFilteringSet:    0,
				glyphDefinition:     gdef,
				matchedCursivePairs: make(map[uint64]bool),
			}
			lookup := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
				1: {Exit: &gposMarkBaseAnchor{X: 10, Y: 20}},
				3: {Entry: &gposMarkBaseAnchor{X: 3, Y: 4}},
			}}
			if err := applyOpenTypeCursivePositioningWithLookup(&shaped, lookup, flags, 1); err != nil {
				t.Fatalf("apply CursivePos with %s: %v", tc.name, err)
			}
			if got := shaped.Clusters[2]; got.XOffset != 23 || got.YOffset != 16 {
				t.Fatalf("CursivePos did not connect eligible glyphs across filtered mark: got %+v, want XOffset=23 YOffset=16", got)
			}
			if got := shaped.Clusters[1]; !reflect.DeepEqual(got, beforeFiltered) {
				t.Fatalf("CursivePos changed filtered mark: got %+v, want %+v", got, beforeFiltered)
			}
			if !flags.matchedCursivePairs[uint64(2)] {
				t.Fatal("CursivePos did not record filtered-neighbor pair")
			}
		})
	}
}

// TestApplyOpenTypeCursiveIncludesNonGlyphClusterAdvances verifies that
// source clusters without glyph output still contribute to the pen position
// when CursivePos connects the surrounding glyphs.
func TestApplyOpenTypeCursiveIncludesNonGlyphClusterAdvances(t *testing.T) {
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, HasGlyph: true, Advance: 5},
		{Text: "\u0301", HasGlyph: false, Advance: 11, XOffset: 7, YOffset: 9},
		{GlyphID: 3, HasGlyph: true, Advance: 7, XOffset: 1, YOffset: 2},
	}}
	beforeIntermediate := shaped.Clusters[1]
	lookup := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
		1: {Exit: &gposMarkBaseAnchor{X: 10, Y: 20}},
		3: {Entry: &gposMarkBaseAnchor{X: 3, Y: 4}},
	}}
	if err := applyOpenTypeCursivePositioningWithLookup(&shaped, lookup, nil, 1); err != nil {
		t.Fatalf("apply CursivePos across non-glyph cluster: %v", err)
	}
	if got := shaped.Clusters[2]; got.XOffset != 23 || got.YOffset != 16 {
		t.Fatalf("CursivePos did not preserve non-glyph cluster advance: %+v", got)
	}
	if got := shaped.Clusters[1]; !reflect.DeepEqual(got, beforeIntermediate) {
		t.Fatalf("CursivePos changed non-glyph cluster: got %+v, want %+v", got, beforeIntermediate)
	}
}

// TestApplyOpenTypeCursiveRightToLeftKeepsFinalGlyphOnBaseline verifies that
// RTL cursive attachment resolves a connected chain from its final glyph
// backwards and applies cross-stream placement to preceding glyphs.
func TestApplyOpenTypeCursiveRightToLeftKeepsFinalGlyphOnBaseline(t *testing.T) {
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, HasGlyph: true, Advance: 5},
		{GlyphID: 2, HasGlyph: true, Advance: 6, YOffset: 1},
		{GlyphID: 3, HasGlyph: true, Advance: 7, YOffset: 2},
	}}
	originalFinal := shaped.Clusters[2]
	flags := &gposPairLookup{
		lookupFlag:          0x0001, // RightToLeft.
		matchedCursivePairs: make(map[uint64]bool),
	}
	lookup := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
		1: {Exit: &gposMarkBaseAnchor{X: 10, Y: 20}},
		2: {
			Entry: &gposMarkBaseAnchor{X: 3, Y: 4},
			Exit:  &gposMarkBaseAnchor{X: 12, Y: 18},
		},
		3: {Entry: &gposMarkBaseAnchor{X: 5, Y: 6}},
	}}
	if err := applyOpenTypeCursivePositioningWithLookup(&shaped, lookup, flags, 1); err != nil {
		t.Fatalf("apply RTL CursivePos chain: %v", err)
	}
	if got := shaped.Clusters[2]; got.YOffset != originalFinal.YOffset {
		t.Fatalf("RTL CursivePos moved final glyph off its baseline: got YOffset=%v, want %v", got.YOffset, originalFinal.YOffset)
	}
	if got := shaped.Clusters[1]; got.YOffset != -10 {
		t.Fatalf("RTL CursivePos did not attach middle glyph to final glyph: got YOffset=%v, want -10", got.YOffset)
	}
	if got := shaped.Clusters[0]; got.YOffset != -26 {
		t.Fatalf("RTL CursivePos did not resolve chain backwards: got YOffset=%v, want -26", got.YOffset)
	}
	if !flags.matchedCursivePairs[uint64(0)<<32|uint64(1)] ||
		!flags.matchedCursivePairs[uint64(1)<<32|uint64(2)] {
		t.Fatal("RTL CursivePos did not record both connected pairs")
	}
}

// TestApplyOpenTypeCursiveRightToLeftSkipsIgnoredMarks verifies that RTL
// attachment retains the final eligible glyph baseline while preserving the
// advance and positioning of a mark skipped by the lookup flags.
func TestApplyOpenTypeCursiveRightToLeftSkipsIgnoredMarks(t *testing.T) {
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, HasGlyph: true, Advance: 5},
		{GlyphID: 2, HasGlyph: true, Advance: 11, XOffset: 7, YOffset: 9},
		{GlyphID: 3, HasGlyph: true, Advance: 7, XOffset: 1, YOffset: 2},
	}}
	beforeMark := shaped.Clusters[1]
	beforeFinal := shaped.Clusters[2]
	flags := &gposPairLookup{
		lookupFlag: 0x0001 | 0x0008, // RightToLeft | IgnoreMarks.
		glyphDefinition: &gposGlyphDefinition{
			glyphClasses:     []uint16{0, 0, 3, 0},
			hasGlyphClassDef: true,
		},
		matchedCursivePairs: make(map[uint64]bool),
	}
	lookup := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
		1: {Exit: &gposMarkBaseAnchor{X: 10, Y: 20}},
		3: {Entry: &gposMarkBaseAnchor{X: 3, Y: 4}},
	}}
	if err := applyOpenTypeCursivePositioningWithLookup(&shaped, lookup, flags, 1); err != nil {
		t.Fatalf("apply RTL CursivePos across ignored mark: %v", err)
	}
	if got := shaped.Clusters[0]; got.YOffset != -14 {
		t.Fatalf("RTL CursivePos did not align preceding glyph to final baseline: got YOffset=%v, want -14", got.YOffset)
	}
	if got := shaped.Clusters[2]; got.YOffset != beforeFinal.YOffset {
		t.Fatalf("RTL CursivePos changed final glyph baseline: got %v, want %v", got.YOffset, beforeFinal.YOffset)
	}
	if got := shaped.Clusters[1]; !reflect.DeepEqual(got, beforeMark) {
		t.Fatalf("RTL CursivePos changed ignored mark: got %+v, want %+v", got, beforeMark)
	}
	if got := shaped.Clusters[2].XOffset; got != 23 {
		t.Fatalf("RTL CursivePos lost ignored mark advance: got XOffset=%v, want 23", got)
	}
	if !flags.matchedCursivePairs[uint64(0)<<32|uint64(2)] {
		t.Fatal("RTL CursivePos did not record eligible pair across ignored mark")
	}
}

// TestApplyOpenTypeCursiveFailureRollsBackEarlierPairs verifies that a later
// pair failure rolls back both earlier glyph adjustments and matched-pair
// bookkeeping from the same CursivePos lookup.
func TestApplyOpenTypeCursiveFailureRollsBackEarlierPairs(t *testing.T) {
	scale := math.MaxFloat64 / 32767
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, HasGlyph: true},
		{GlyphID: 2, HasGlyph: true},
		{GlyphID: 3, HasGlyph: true},
	}}
	before := append([]ShapedCluster(nil), shaped.Clusters...)
	flags := &gposPairLookup{matchedCursivePairs: make(map[uint64]bool)}
	lookup := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
		1: {Exit: &gposMarkBaseAnchor{Y: 32766}},
		2: {
			Entry: &gposMarkBaseAnchor{},
			Exit:  &gposMarkBaseAnchor{Y: 32767},
		},
		3: {Entry: &gposMarkBaseAnchor{}},
	}}

	if err := applyOpenTypeCursivePositioningWithLookup(&shaped, lookup, flags, scale); err == nil {
		t.Fatal("expected the second CursivePos pair to overflow")
	}
	if !reflect.DeepEqual(shaped.Clusters, before) {
		t.Fatalf("failed CursivePos lookup partially changed clusters: got %+v, want %+v", shaped.Clusters, before)
	}
	if len(flags.matchedCursivePairs) != 0 {
		t.Fatalf("failed CursivePos lookup retained partial pair matches: %v", flags.matchedCursivePairs)
	}
}

// TestGPOSContextualLookupRecordsPreserveRepeatedSequenceOrder verifies that PosLookupRecords targeting the same input
// glyph execute in encoded order, with later lookups observing earlier edits.
func TestGPOSContextualLookupRecordsPreserveRepeatedSequenceOrder(t *testing.T) {
	anchor := func(x, y int16) *gposMarkBaseAnchor {
		return &gposMarkBaseAnchor{X: x, Y: y}
	}
	run := func(records []gposLookupRecord) ShapedCluster {
		clusters := []ShapedCluster{
			{GlyphID: 4, Text: "parent-mark", HasGlyph: true, XOffset: 10, YOffset: 20},
			{GlyphID: 3, Text: "child-mark", HasGlyph: true},
		}
		lookups := []gposPairLookup{
			{
				lookupListIndex: 0,
				contextual: []gposContextRule{{
					Input:   [][]uint16{{4}, {3}},
					Records: records,
				}},
			},
			{
				lookupListIndex: 1,
				single: map[uint16]gposPairAdjustment{
					3: {XPlacement: 7},
				},
			},
			{
				lookupListIndex: 2,
				markMark: &gposMarkMarkLookup{
					marks: map[uint16]gposMarkBaseRecord{
						3: {Class: 0, Anchor: *anchor(2, 3)},
					},
					mark2: map[uint16][]*gposMarkBaseAnchor{
						4: {anchor(4, 6)},
					},
					classCount: 1,
				},
			},
		}
		if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
			t.Fatalf("apply ordered contextual PosLookupRecords: %v", err)
		}
		return clusters[1]
	}

	t.Run("later MarkToMark replaces earlier SinglePos placement", func(t *testing.T) {
		child := run([]gposLookupRecord{
			{SequenceIndex: 1, LookupListIndex: 1},
			{SequenceIndex: 1, LookupListIndex: 2},
		})
		if child.XOffset != 12 || child.YOffset != 23 {
			t.Fatalf("child after SinglePos then MarkToMark = (%v,%v), want (12,23)", child.XOffset, child.YOffset)
		}
	})

	t.Run("later SinglePos adds to earlier MarkToMark placement", func(t *testing.T) {
		child := run([]gposLookupRecord{
			{SequenceIndex: 1, LookupListIndex: 2},
			{SequenceIndex: 1, LookupListIndex: 1},
		})
		if child.XOffset != 19 || child.YOffset != 23 {
			t.Fatalf("child after MarkToMark then SinglePos = (%v,%v), want (19,23)", child.XOffset, child.YOffset)
		}
	})
}

// TestGPOSContextualExecutionGuards verifies cycle/depth protection and
// transactional rollback when a later PosLookupRecord cannot be dispatched.
func TestGPOSContextualExecutionGuards(t *testing.T) {
	newCluster := func() []ShapedCluster {
		return []ShapedCluster{{GlyphID: 7, Text: "target", HasGlyph: true}}
	}
	t.Run("self-referential lookup reports a cycle without mutation", func(t *testing.T) {
		clusters := newCluster()
		before := append([]ShapedCluster(nil), clusters...)
		lookups := []gposPairLookup{{
			lookupListIndex: 0,
			contextual: []gposContextRule{{
				Input:   [][]uint16{{7}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 0}},
			}},
		}}
		err := applyGPOSContextualLookup(clusters, lookups, 0, 1)
		if err == nil || !strings.Contains(err.Error(), "cyclic contextual GPOS lookup reference") {
			t.Fatalf("self-reference error = %v, want contextual cycle error", err)
		}
		if !reflect.DeepEqual(clusters, before) {
			t.Fatalf("cycle failure partially changed clusters: got %+v, want %+v", clusters, before)
		}
	})

	t.Run("two-lookup cycle reports a cycle without mutation", func(t *testing.T) {
		clusters := newCluster()
		before := append([]ShapedCluster(nil), clusters...)
		lookups := []gposPairLookup{
			{
				lookupListIndex: 0,
				contextual: []gposContextRule{{
					Input:   [][]uint16{{7}},
					Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
				}},
			},
			{
				lookupListIndex: 1,
				contextual: []gposContextRule{{
					Input:   [][]uint16{{7}},
					Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 0}},
				}},
			},
		}
		err := applyGPOSContextualLookup(clusters, lookups, 0, 1)
		if err == nil || !strings.Contains(err.Error(), "cyclic contextual GPOS lookup reference") {
			t.Fatalf("two-lookup cycle error = %v, want contextual cycle error", err)
		}
		if !reflect.DeepEqual(clusters, before) {
			t.Fatalf("two-lookup cycle partially changed clusters: got %+v, want %+v", clusters, before)
		}
	})

	t.Run("referenced lookup rejects reserved flags without mutation", func(t *testing.T) {
		clusters := newCluster()
		before := append([]ShapedCluster(nil), clusters...)
		lookups := []gposPairLookup{
			{
				lookupListIndex: 0,
				contextual: []gposContextRule{{
					Input:   [][]uint16{{7}},
					Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
				}},
			},
			{
				lookupListIndex: 1,
				lookupFlag:      0x0020, // Reserved LookupFlag bit.
				single:          map[uint16]gposPairAdjustment{7: {XPlacement: 9}},
			},
		}
		err := applyGPOSContextualLookup(clusters, lookups, 0, 1)
		if err == nil || !strings.Contains(err.Error(), "reserved bits set") {
			t.Fatalf("reserved LookupFlag error = %v, want reserved-bit validation error", err)
		}
		if !reflect.DeepEqual(clusters, before) {
			t.Fatalf("reserved-flag failure partially changed clusters: got %+v, want %+v", clusters, before)
		}
	})

	t.Run("referenced lookup validates GDEF-dependent flags", func(t *testing.T) {
		tests := []struct {
			name    string
			flag    uint16
			gdef    *gposGlyphDefinition
			wantErr string
		}{
			{name: "mark filtering set without GDEF", flag: 0x0010, wantErr: "requires a GDEF table"},
			{name: "mark filtering set index out of range", flag: 0x0010, gdef: &gposGlyphDefinition{}, wantErr: "MarkFilteringSet index 0 out of range"},
			{name: "ignore marks without glyph classes", flag: 0x0008, gdef: &gposGlyphDefinition{}, wantErr: "require a GDEF GlyphClassDef"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				clusters := newCluster()
				before := append([]ShapedCluster(nil), clusters...)
				lookups := []gposPairLookup{
					{
						lookupListIndex: 0,
						contextual: []gposContextRule{{
							Input:   [][]uint16{{7}},
							Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
						}},
					},
					{
						lookupListIndex: 1,
						lookupFlag:      tt.flag,
						glyphDefinition: tt.gdef,
						single:          map[uint16]gposPairAdjustment{7: {XPlacement: 9}},
					},
				}
				err := applyGPOSContextualLookup(clusters, lookups, 0, 1)
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("GDEF-dependent LookupFlag error = %v, want %q", err, tt.wantErr)
				}
				if !reflect.DeepEqual(clusters, before) {
					t.Fatalf("invalid-flag failure partially changed clusters: got %+v, want %+v", clusters, before)
				}
			})
		}
	})

	t.Run("present empty GDEF class definitions satisfy lookup flags", func(t *testing.T) {
		tests := []struct {
			name string
			flag uint16
			gdef *gposGlyphDefinition
		}{
			{
				name: "empty GlyphClassDef",
				flag: 0x0008, // IgnoreMarks.
				gdef: &gposGlyphDefinition{hasGlyphClassDef: true},
			},
			{
				name: "empty MarkAttachClassDef",
				flag: 0x0100, // MarkAttachmentType 1.
				gdef: &gposGlyphDefinition{hasMarkAttachClassDef: true},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				clusters := newCluster()
				lookups := []gposPairLookup{
					{
						lookupListIndex: 0,
						contextual: []gposContextRule{{
							Input:   [][]uint16{{7}},
							Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
						}},
					},
					{
						lookupListIndex: 1,
						lookupFlag:      tt.flag,
						glyphDefinition: tt.gdef,
						single:          map[uint16]gposPairAdjustment{7: {XPlacement: 9}},
					},
				}
				if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
					t.Fatalf("valid LookupFlag with present empty GDEF ClassDef: %v", err)
				}
				if got := clusters[0].XOffset; got != 9 {
					t.Fatalf("referenced lookup XOffset = %v, want 9", got)
				}
			})
		}
	})

	t.Run("excessive nested depth reports an error without mutation", func(t *testing.T) {
		clusters := newCluster()
		before := append([]ShapedCluster(nil), clusters...)
		lookups := make([]gposPairLookup, maxGPOSContextualLookupDepth+2)
		for i := 0; i < len(lookups)-1; i++ {
			lookups[i] = gposPairLookup{
				lookupListIndex: i,
				contextual: []gposContextRule{{
					Input:   [][]uint16{{7}},
					Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: uint16(i + 1)}},
				}},
			}
		}
		lookups[len(lookups)-1] = gposPairLookup{
			lookupListIndex: len(lookups) - 1,
			single:          map[uint16]gposPairAdjustment{7: {XPlacement: 9}},
		}
		err := applyGPOSContextualLookup(clusters, lookups, 0, 1)
		if err == nil || !strings.Contains(err.Error(), "contextual GPOS lookup recursion exceeds depth") {
			t.Fatalf("depth-limit error = %v, want recursion-depth error", err)
		}
		if !reflect.DeepEqual(clusters, before) {
			t.Fatalf("depth failure partially changed clusters: got %+v, want %+v", clusters, before)
		}
	})

	t.Run("later missing lookup rolls back earlier record", func(t *testing.T) {
		clusters := newCluster()
		before := append([]ShapedCluster(nil), clusters...)
		lookups := []gposPairLookup{
			{
				lookupListIndex: 0,
				contextual: []gposContextRule{{
					Input: [][]uint16{{7}},
					Records: []gposLookupRecord{
						{SequenceIndex: 0, LookupListIndex: 1},
						{SequenceIndex: 0, LookupListIndex: 99},
					},
				}},
			},
			{
				lookupListIndex: 1,
				single:          map[uint16]gposPairAdjustment{7: {XPlacement: 9}},
			},
		}
		err := applyGPOSContextualLookup(clusters, lookups, 0, 1)
		if err == nil || !strings.Contains(err.Error(), "was not parsed") {
			t.Fatalf("missing lookup error = %v, want missing LookupList index error", err)
		}
		if !reflect.DeepEqual(clusters, before) {
			t.Fatalf("failed PosLookupRecord sequence partially changed clusters: got %+v, want %+v", clusters, before)
		}
	})
}

// TestGPOSContextualNestedLookupFlagsPreserveOriginalIndices exercises a
// contextual lookup nested inside another PosLookupRecord. The inner lookup
// filters an intervening mark but must retain original cluster indices and
// independently apply its flag to the referenced target glyph.
func TestGPOSContextualNestedLookupFlagsPreserveOriginalIndices(t *testing.T) {
	newFixture := func(innerFlag uint16) ([]ShapedCluster, []gposPairLookup) {
		gdef := &gposGlyphDefinition{
			glyphClasses:          []uint16{0, 1, 3, 3},
			markAttachClasses:     []uint16{0, 0, 2, 1},
			hasMarkAttachClassDef: true,
		}
		clusters := []ShapedCluster{
			{GlyphID: 1, Text: "backtrack-base", HasGlyph: true, Advance: 500},
			{GlyphID: 2, Text: "filtered-intermediate-mark", HasGlyph: true, XOffset: 4, YOffset: 5},
			{GlyphID: 3, Text: "nested-target-mark", HasGlyph: true, XOffset: 6, YOffset: 7},
		}
		lookups := []gposPairLookup{
			{
				lookupListIndex: 0,
				glyphDefinition: gdef,
				contextual: []gposContextRule{{
					Input: [][]uint16{{1}, {2}, {3}},
					Records: []gposLookupRecord{
						{SequenceIndex: 2, LookupListIndex: 1},
					},
				}},
			},
			{
				lookupListIndex: 1,
				lookupFlag:      innerFlag,
				glyphDefinition: gdef,
				contextual: []gposContextRule{{
					Backtrack: [][]uint16{{1}},
					Input:     [][]uint16{{3}},
					Records: []gposLookupRecord{
						{SequenceIndex: 0, LookupListIndex: 2},
					},
				}},
			},
			{
				lookupListIndex: 2,
				glyphDefinition: gdef,
				single: map[uint16]gposPairAdjustment{
					3: {XPlacement: 9, YPlacement: 11},
				},
			},
		}
		return clusters, lookups
	}

	t.Run("inner lookup filters intermediate mark and keeps original target index", func(t *testing.T) {
		clusters, lookups := newFixture(0x0100)
		if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
			t.Fatalf("apply nested contextual lookup: %v", err)
		}
		if got := clusters[1]; got.XOffset != 4 || got.YOffset != 5 {
			t.Fatalf("filtered intermediate mark changed: %+v", got)
		}
		if got := clusters[2]; got.XOffset != 15 || got.YOffset != 18 {
			t.Fatalf("nested target = %+v, want offsets (15,18)", got)
		}
	})

	t.Run("inner lookup flag rejects its own referenced start glyph", func(t *testing.T) {
		clusters, lookups := newFixture(0x0200)
		before := append([]ShapedCluster(nil), clusters...)
		if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
			t.Fatalf("filtered nested start should be a non-match, not an error: %v", err)
		}
		if !reflect.DeepEqual(clusters, before) {
			t.Fatalf("nested lookup modified clusters despite filtering its start glyph: got %+v, want %+v", clusters, before)
		}
	})
}

// TestGPOSChainContextExecutionPreservesFilteredBacktrackAndLookaheadOrder checks executable ChainContextPos matching, not only binary parsing.
// Backtrack is nearest-first, lookup-filtered marks disappear from the visible
// stream, and lookahead remains ordered after the matched input sequence.
func TestGPOSChainContextExecutionPreservesFilteredBacktrackAndLookaheadOrder(t *testing.T) {
	newFixture := func(backtrack [][]uint16, lookahead uint16) ([]ShapedCluster, []gposPairLookup) {
		gdef := &gposGlyphDefinition{
			glyphClasses:          []uint16{0, 1, 3, 1, 1, 1, 1},
			markAttachClasses:     []uint16{0, 0, 2, 0, 0, 0, 0},
			hasMarkAttachClassDef: true,
		}
		clusters := []ShapedCluster{
			{GlyphID: 4, Text: "far-backtrack", HasGlyph: true},
			{GlyphID: 2, Text: "filtered-backtrack-mark", HasGlyph: true},
			{GlyphID: 3, Text: "near-backtrack", HasGlyph: true},
			{GlyphID: 1, Text: "input-start", HasGlyph: true},
			{GlyphID: 2, Text: "filtered-input-mark", HasGlyph: true},
			{GlyphID: 5, Text: "input-target", HasGlyph: true},
			{GlyphID: 6, Text: "lookahead", HasGlyph: true},
		}
		lookups := []gposPairLookup{
			{
				lookupListIndex: 0,
				lookupFlag:      0x0100,
				glyphDefinition: gdef,
				chainedContextual: []gposContextRule{{
					Backtrack: backtrack,
					Input:     [][]uint16{{1}, {5}},
					Lookahead: [][]uint16{{lookahead}},
					Records: []gposLookupRecord{
						{SequenceIndex: 1, LookupListIndex: 1},
					},
				}},
			},
			{
				lookupListIndex: 1,
				single: map[uint16]gposPairAdjustment{
					5: {XPlacement: 13, YPlacement: -4},
				},
			},
		}
		return clusters, lookups
	}

	t.Run("nearest-first backtrack and lookahead match through filtered marks", func(t *testing.T) {
		clusters, lookups := newFixture([][]uint16{{3}, {4}}, 6)
		if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
			t.Fatalf("apply ChainContextPos: %v", err)
		}
		if got := clusters[5]; got.XOffset != 13 || got.YOffset != -4 {
			t.Fatalf("input target = %+v, want placement (13,-4)", got)
		}
		for _, index := range []int{1, 4} {
			if got := clusters[index]; got.XOffset != 0 || got.YOffset != 0 {
				t.Fatalf("filtered mark at cluster %d was modified: %+v", index, got)
			}
		}
	})

	t.Run("reversed backtrack order does not match", func(t *testing.T) {
		clusters, lookups := newFixture([][]uint16{{4}, {3}}, 6)
		before := append([]ShapedCluster(nil), clusters...)
		if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
			t.Fatalf("reversed backtrack should be a non-match: %v", err)
		}
		if !reflect.DeepEqual(clusters, before) {
			t.Fatalf("reversed backtrack unexpectedly applied records: got %+v", clusters)
		}
	})

	t.Run("lookahead coverage must match after visible input", func(t *testing.T) {
		clusters, lookups := newFixture([][]uint16{{3}, {4}}, 4)
		before := append([]ShapedCluster(nil), clusters...)
		if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
			t.Fatalf("wrong lookahead should be a non-match: %v", err)
		}
		if !reflect.DeepEqual(clusters, before) {
			t.Fatalf("wrong lookahead unexpectedly applied records: got %+v", clusters)
		}
	})
}

// TestOpenTypeGDEFOpaqueChildOffsetsHonorVersionedHeaderAndTableEdges
// checks the minimum four-byte range rule for unparsed top-level child tables.
func TestOpenTypeGDEFOpaqueChildOffsetsHonorVersionedHeaderAndTableEdges(t *testing.T) {
	for _, version := range []struct {
		name      string
		value     uint32
		headerEnd int
	}{
		{name: "GDEF 1.0", value: 0x00010000, headerEnd: 12},
		{name: "GDEF 1.2", value: 0x00010002, headerEnd: 14},
		{name: "GDEF 1.3", value: 0x00010003, headerEnd: 18},
	} {
		t.Run(version.name, func(t *testing.T) {
			// AttachList and LigCaretList are opaque to this parser, but their
			// offsets must still identify at least four bytes within the table.
			data := make([]byte, 36)
			binary.BigEndian.PutUint32(data, version.value)
			binary.BigEndian.PutUint16(data[6:], uint16(version.headerEnd))
			binary.BigEndian.PutUint16(data[8:], uint16(len(data)-8))
			// Each opaque child still has a CoverageOffset; place a minimal
			// four-byte Coverage header immediately after its fixed header.
			binary.BigEndian.PutUint16(data[version.headerEnd:], 4)
			binary.BigEndian.PutUint16(data[len(data)-8:], 4)
			if _, err := parseOpenTypeGDEF(data, 8); err != nil {
				t.Fatalf("accept opaque children at header end with bounded Coverage headers: %v", err)
			}

			for _, offset := range []int{version.headerEnd - 1, len(data) - 3} {
				bad := make([]byte, len(data))
				binary.BigEndian.PutUint32(bad, version.value)
				binary.BigEndian.PutUint16(bad[6:], uint16(offset))
				if _, err := parseOpenTypeGDEF(bad, 8); err == nil ||
					!strings.Contains(err.Error(), "GDEF child table offset out of bounds") {
					t.Errorf("opaque child offset %d error = %v, want out-of-bounds rejection", offset, err)
				}
			}
		})
	}
}

// TestOpenTypeGDEFRejectsUndefinedVersion verifies that only the standardized
// GDEF 1.0, 1.2, and 1.3 headers are accepted, including major-version bounds.
func TestOpenTypeGDEFRejectsUndefinedVersion(t *testing.T) {
	for _, version := range []struct {
		major   uint16
		minor   uint16
		wantErr bool
	}{
		{major: 1, minor: 0},
		{major: 1, minor: 1, wantErr: true},
		{major: 1, minor: 2},
		{major: 1, minor: 3},
		{major: 1, minor: 4, wantErr: true},
		{major: 1, minor: ^uint16(0), wantErr: true},
		{major: 0, minor: 0, wantErr: true},
		{major: 0, minor: 2, wantErr: true},
		{major: 2, minor: 0, wantErr: true},
		{major: 2, minor: 2, wantErr: true},
		{major: ^uint16(0), minor: ^uint16(0), wantErr: true},
	} {
		headerSize := 12
		if version.minor == 2 || version.minor == 3 {
			headerSize = 14
		}
		if version.minor == 3 {
			headerSize = 18
		}
		data := make([]byte, headerSize)
		binary.BigEndian.PutUint16(data[0:], version.major)
		binary.BigEndian.PutUint16(data[2:], version.minor)
		_, err := parseOpenTypeGDEF(data, 8)
		if version.wantErr {
			if err == nil || !strings.Contains(err.Error(), "unsupported GDEF version") {
				t.Fatalf("GDEF version %d.%d error = %v, want unsupported-version error",
					version.major, version.minor, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("GDEF version %d.%d rejected: %v", version.major, version.minor, err)
		}
	}
}

// TestOpenTypeGDEFVersionedHeadersRequireTheirCompleteDeclaredLength verifies
// each supported GDEF version rejects a table truncated inside its versioned
// header while accepting a table ending exactly at the header boundary.
// TestOpenTypeGDEFVersionedChildOffsetsCannotPointIntoExtendedHeader verifies
// that every child-offset slot introduced by GDEF 1.2 and 1.3 is subject to
// the complete versioned-header boundary, including the 32-bit variation-store
// offset.
func TestOpenTypeGDEFVersionedChildOffsetsCannotPointIntoExtendedHeader(t *testing.T) {
	for _, version := range []struct {
		name        string
		value       uint32
		fields      []int
		offsetValue uint16
	}{
		{
			name:        "GDEF 1.2",
			value:       0x00010002,
			fields:      []int{4, 6, 8, 10, 12},
			offsetValue: 12,
		},
		{
			name:        "GDEF 1.3",
			value:       0x00010003,
			fields:      []int{4, 6, 8, 10, 12},
			offsetValue: 16,
		},
	} {
		t.Run(version.name, func(t *testing.T) {
			for _, field := range version.fields {
				t.Run("offset_slot_"+string(rune('0'+field/2)), func(t *testing.T) {
					data := make([]byte, 24)
					binary.BigEndian.PutUint32(data, version.value)
					binary.BigEndian.PutUint16(data[field:], version.offsetValue)
					if _, err := parseOpenTypeGDEF(data, 8); err == nil {
						t.Fatalf("accepted child offset %d inside %s header", version.offsetValue, version.name)
					}
				})
			}
			if version.value == 0x00010003 {
				t.Run("32-bit ItemVariationStore offset", func(t *testing.T) {
					data := make([]byte, 24)
					binary.BigEndian.PutUint32(data, version.value)
					binary.BigEndian.PutUint32(data[14:18], 16)
					if _, err := parseOpenTypeGDEF(data, 8); err == nil {
						t.Fatal("accepted ItemVariationStore offset inside GDEF 1.3 header")
					}
				})
			}
		})
	}
}

func TestOpenTypeGDEFVersionedHeadersRequireTheirCompleteDeclaredLength(t *testing.T) {
	for _, version := range []struct {
		name         string
		value        uint32
		headerLength int
	}{
		{name: "GDEF 1.0", value: 0x00010000, headerLength: 12},
		{name: "GDEF 1.2", value: 0x00010002, headerLength: 14},
		{name: "GDEF 1.3", value: 0x00010003, headerLength: 18},
	} {
		t.Run(version.name, func(t *testing.T) {
			truncated := make([]byte, version.headerLength-1)
			binary.BigEndian.PutUint32(truncated, version.value)
			if _, err := parseOpenTypeGDEF(truncated, 8); err == nil {
				t.Fatalf("accepted %s header truncated at %d bytes", version.name, len(truncated))
			}

			exact := make([]byte, version.headerLength)
			binary.BigEndian.PutUint32(exact, version.value)
			if _, err := parseOpenTypeGDEF(exact, 8); err != nil {
				t.Fatalf("rejected %s header at exact %d-byte boundary: %v", version.name, len(exact), err)
			}
		})
	}
}

// TestOpenTypeGDEFRejectsTopLevelOffsetsOutsideChildRegions verifies every
// top-level GDEF child offset is kept outside the versioned header and within
// the enclosing table. Unparsed AttachList/LigCaretList offsets receive the
// same structural validation as parsed child tables.
func TestOpenTypeGDEFRejectsTopLevelOffsetsOutsideChildRegions(t *testing.T) {
	t.Run("GDEF 1.0 child offsets cannot point into header", func(t *testing.T) {
		for _, field := range []int{4, 6, 8, 10} {
			data := make([]byte, 20)
			binary.BigEndian.PutUint32(data, 0x00010000)
			binary.BigEndian.PutUint16(data[field:], 2)
			if _, err := parseOpenTypeGDEF(data, 8); err == nil ||
				!strings.Contains(err.Error(), "GDEF child table offset out of bounds") {
				t.Errorf("GDEF 1.0 offset field %d error = %v, want header-overlap rejection", field, err)
			}
		}
	})

	t.Run("GDEF 1.0 child offsets require four bytes in table", func(t *testing.T) {
		for _, field := range []int{4, 6, 8, 10} {
			data := make([]byte, 20)
			binary.BigEndian.PutUint32(data, 0x00010000)
			binary.BigEndian.PutUint16(data[field:], 18)
			if _, err := parseOpenTypeGDEF(data, 8); err == nil ||
				!strings.Contains(err.Error(), "GDEF child table offset out of bounds") {
				t.Errorf("GDEF 1.0 offset field %d error = %v, want truncated-child rejection", field, err)
			}
		}
	})

	t.Run("duplicate opaque sibling offsets are rejected", func(t *testing.T) {
		data := make([]byte, 20)
		binary.BigEndian.PutUint32(data, 0x00010000)
		binary.BigEndian.PutUint16(data[4:], 12) // AttachList.
		binary.BigEndian.PutUint16(data[6:], 12) // LigCaretList.
		if _, err := parseOpenTypeGDEF(data, 8); err == nil ||
			!strings.Contains(err.Error(), "duplicate GDEF child table offset") {
			t.Fatalf("duplicate sibling offset error = %v, want duplicate-offset rejection", err)
		}
	})

	t.Run("GDEF 1.2 MarkGlyphSets offset cannot overlap header", func(t *testing.T) {
		data := make([]byte, 20)
		binary.BigEndian.PutUint32(data, 0x00010002)
		binary.BigEndian.PutUint16(data[12:], 12)
		if _, err := parseOpenTypeGDEF(data, 8); err == nil ||
			!strings.Contains(err.Error(), "GDEF child table offset out of bounds") {
			t.Fatalf("GDEF 1.2 MarkGlyphSets offset error = %v, want header-overlap rejection", err)
		}
	})

	t.Run("GDEF 1.3 ItemVariationStore offset cannot overlap header", func(t *testing.T) {
		data := make([]byte, 24)
		binary.BigEndian.PutUint32(data, 0x00010003)
		binary.BigEndian.PutUint32(data[14:], 16)
		if _, err := parseOpenTypeGDEF(data, 8); err == nil ||
			!strings.Contains(err.Error(), "ItemVariationStore offset out of bounds") {
			t.Fatalf("GDEF 1.3 ItemVariationStore offset error = %v, want header-overlap rejection", err)
		}
	})

	t.Run("GDEF 1.3 ItemVariationStore uint32 offset cannot wrap", func(t *testing.T) {
		data := make([]byte, 24)
		binary.BigEndian.PutUint32(data, 0x00010003)
		binary.BigEndian.PutUint32(data[14:], ^uint32(0))
		if _, err := parseOpenTypeGDEF(data, 8); err == nil ||
			!strings.Contains(err.Error(), "ItemVariationStore offset out of bounds") {
			t.Fatalf("GDEF 1.3 maximum ItemVariationStore offset error = %v, want overflow-safe rejection", err)
		}
	})
}

// TestOpenTypeGDEFMarkGlyphSetsCoverageRegions verifies MarkGlyphSets coverage
// offsets are bounded independently, regardless of their encoded order.

// TestOpenTypeGDEFClassDefinitionRegions verifies that GDEF ClassDef parsers
// cannot consume bytes belonging to the next top-level child table.

// TestOpenTypeGDEFGlyphClassDefinitionClassIDBounds verifies the five
// standardized glyph classes are enforced without constraining attachment
// class IDs, which use a separate namespace.
func TestOpenTypeGDEFGlyphClassDefinitionClassIDBounds(t *testing.T) {
	classDef := func(format, classID uint16) []byte {
		data := make([]byte, 20)
		binary.BigEndian.PutUint32(data, 0x00010000)
		binary.BigEndian.PutUint16(data[4:], 12)
		binary.BigEndian.PutUint16(data[12:], format)
		if format == 1 {
			binary.BigEndian.PutUint16(data[14:], 0) // startGlyph
			binary.BigEndian.PutUint16(data[16:], 1) // glyphCount
			binary.BigEndian.PutUint16(data[18:], classID)
		} else {
			binary.BigEndian.PutUint16(data[14:], 1) // rangeCount
			binary.BigEndian.PutUint16(data[16:], 0) // startGlyph
			binary.BigEndian.PutUint16(data[18:], 0) // endGlyph
			data = append(data, byte(classID>>8), byte(classID))
		}
		return data
	}

	for _, format := range []uint16{1, 2} {
		formatName := "format_1"
		if format == 2 {
			formatName = "format_2"
		}
		t.Run(formatName+"/reject_class_5", func(t *testing.T) {
			if _, err := parseOpenTypeGDEF(classDef(format, 5), 8); err == nil {
				t.Fatal("GlyphClassDef class ID 5 was accepted; valid IDs are 0 through 4")
			}
		})
		t.Run(formatName+"/accept_class_4", func(t *testing.T) {
			if _, err := parseOpenTypeGDEF(classDef(format, 4), 8); err != nil {
				t.Fatalf("GlyphClassDef class ID 4 was rejected: %v", err)
			}
		})
	}

	t.Run("MarkAttachClassDef_accepts_uint16_class_ID", func(t *testing.T) {
		data := make([]byte, 20)
		binary.BigEndian.PutUint32(data, 0x00010000)
		binary.BigEndian.PutUint16(data[10:], 12)
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 0)
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 0xffff)
		if _, err := parseOpenTypeGDEF(data, 8); err != nil {
			t.Fatalf("MarkAttachClassDef uint16 class ID was rejected: %v", err)
		}
	})
}

func TestOpenTypeGDEFClassDefinitionRegions(t *testing.T) {
	for _, classDef := range []struct {
		name    string
		field   int
		sibling int
	}{
		{name: "GlyphClassDef", field: 4, sibling: 6},
		{name: "MarkAttachClassDef", field: 10, sibling: 8},
	} {
		for _, format := range []uint16{1, 2} {
			formatName := "format_1"
			siblingOffset := 18
			if format == 2 {
				formatName = "format_2"
				siblingOffset = 20
			}
			t.Run(classDef.name+"/"+formatName+"_cannot_borrow_from_sibling", func(t *testing.T) {
				data := make([]byte, 24)
				binary.BigEndian.PutUint32(data, 0x00010000)
				binary.BigEndian.PutUint16(data[classDef.field:], 12)
				binary.BigEndian.PutUint16(data[classDef.sibling:], uint16(siblingOffset))
				binary.BigEndian.PutUint16(data[12:], format)
				if format == 1 {
					binary.BigEndian.PutUint16(data[14:], 0) // startGlyph
					binary.BigEndian.PutUint16(data[16:], 1) // truncated class value
				} else {
					binary.BigEndian.PutUint16(data[14:], 1) // one range record
					binary.BigEndian.PutUint16(data[16:], 0) // startGlyph
					binary.BigEndian.PutUint16(data[18:], 0) // endGlyph; class value is in sibling
				}

				if _, err := parseOpenTypeGDEF(data, 8); err == nil {
					t.Fatalf("%s %s borrowed bytes from sibling at offset %d", classDef.name, formatName, siblingOffset)
				}
			})
		}
	}
}

func TestOpenTypeGDEFMarkGlyphSetsCoverageRegions(t *testing.T) {
	t.Run("reverse-ordered coverage offsets decode independently", func(t *testing.T) {
		data := make([]byte, 24)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 2)
		binary.BigEndian.PutUint32(data[4:], 18)
		binary.BigEndian.PutUint32(data[8:], 12)
		// Coverage at 12 contains glyph 3; coverage at 18 contains glyph 9.
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 1)
		binary.BigEndian.PutUint16(data[16:], 3)
		binary.BigEndian.PutUint16(data[18:], 1)
		binary.BigEndian.PutUint16(data[20:], 1)
		binary.BigEndian.PutUint16(data[22:], 9)

		got, err := parseOpenTypeGDEFMarkGlyphSets(data, 10)
		if err != nil {
			t.Fatalf("parse reverse-ordered MarkGlyphSets: %v", err)
		}
		if !reflect.DeepEqual(got, [][]uint16{{9}, {3}}) {
			t.Fatalf("MarkGlyphSets = %v, want [[9] [3]]", got)
		}
	})

	t.Run("coverage cannot borrow bytes from following sibling", func(t *testing.T) {
		data := make([]byte, 22)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 2)
		binary.BigEndian.PutUint32(data[4:], 12)
		binary.BigEndian.PutUint32(data[8:], 16)
		// First coverage declares one glyph but is truncated at the next
		// sibling's offset. The following bytes must not complete its record.
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 1)
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 1)
		binary.BigEndian.PutUint16(data[20:], 7)

		if _, err := parseOpenTypeGDEFMarkGlyphSets(data, 10); err == nil {
			t.Fatal("truncated first Coverage borrowed bytes from following sibling")
		}
	})

	t.Run("coverage offset cannot point into offset array", func(t *testing.T) {
		data := make([]byte, 12)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 2)
		binary.BigEndian.PutUint32(data[4:], 8)
		binary.BigEndian.PutUint32(data[8:], 12)
		if _, err := parseOpenTypeGDEFMarkGlyphSets(data, 10); err == nil {
			t.Fatal("MarkGlyphSet Coverage offset into offset array was accepted")
		}
	})
	t.Run("reject uint32 maximum coverage offset without wrapping", func(t *testing.T) {
		data := make([]byte, 12)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 2)
		binary.BigEndian.PutUint32(data[4:], ^uint32(0))
		binary.BigEndian.PutUint32(data[8:], 12)
		if _, err := parseOpenTypeGDEFMarkGlyphSets(data, 10); err == nil {
			t.Fatal("accepted maximum uint32 Coverage offset")
		}
	})

	t.Run("reject duplicate coverage offsets", func(t *testing.T) {
		data := make([]byte, 18)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 2)
		binary.BigEndian.PutUint32(data[4:], 12)
		binary.BigEndian.PutUint32(data[8:], 12)
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 0)
		if _, err := parseOpenTypeGDEFMarkGlyphSets(data, 10); err == nil {
			t.Fatal("accepted duplicate MarkGlyphSet Coverage offsets")
		}
	})

}

// TestOpenTypeGDEFClassDefinitionFormat2ExpandsSparseRanges verifies that
// ClassDef format 2 preserves explicit classes while leaving uncovered glyphs
// in class zero for both GDEF class-definition namespaces.
func TestOpenTypeGDEFClassDefinitionFormat2ExpandsSparseRanges(t *testing.T) {
	data := make([]byte, 44)
	binary.BigEndian.PutUint32(data, 0x00010000)
	binary.BigEndian.PutUint16(data[4:], 12)  // GlyphClassDef.
	binary.BigEndian.PutUint16(data[10:], 28) // MarkAttachClassDef.

	// GlyphClassDef: [1,2] -> class 1; [5,6] -> class 4.
	binary.BigEndian.PutUint16(data[12:], 2)
	binary.BigEndian.PutUint16(data[14:], 2)
	binary.BigEndian.PutUint16(data[16:], 1)
	binary.BigEndian.PutUint16(data[18:], 2)
	binary.BigEndian.PutUint16(data[20:], 1)
	binary.BigEndian.PutUint16(data[22:], 5)
	binary.BigEndian.PutUint16(data[24:], 6)
	binary.BigEndian.PutUint16(data[26:], 4)

	// MarkAttachClassDef: [0,1] -> 0x1234; [8,9] -> 0xffff.
	binary.BigEndian.PutUint16(data[28:], 2)
	binary.BigEndian.PutUint16(data[30:], 2)
	binary.BigEndian.PutUint16(data[32:], 0)
	binary.BigEndian.PutUint16(data[34:], 1)
	binary.BigEndian.PutUint16(data[36:], 0x1234)
	binary.BigEndian.PutUint16(data[38:], 8)
	binary.BigEndian.PutUint16(data[40:], 9)
	binary.BigEndian.PutUint16(data[42:], 0xffff)

	got, err := parseOpenTypeGDEF(data, 10)
	if err != nil {
		t.Fatalf("parse GDEF sparse ClassDef format 2 tables: %v", err)
	}
	wantGlyphClasses := []uint16{0, 1, 1, 0, 0, 4, 4, 0, 0, 0}
	if !reflect.DeepEqual(got.glyphClasses, wantGlyphClasses) {
		t.Errorf("GlyphClassDef classes = %v, want %v", got.glyphClasses, wantGlyphClasses)
	}
	wantMarkAttachClasses := []uint16{0x1234, 0x1234, 0, 0, 0, 0, 0, 0, 0xffff, 0xffff}
	if !reflect.DeepEqual(got.markAttachClasses, wantMarkAttachClasses) {
		t.Errorf("MarkAttachClassDef classes = %v, want %v", got.markAttachClasses, wantMarkAttachClasses)
	}
}

// TestOpenTypeGDEFClassDefinitionFormat2AcceptsAdjacentRanges verifies that
// non-overlapping ranges whose endpoints are consecutive remain valid in both
// GDEF ClassDef namespaces.
func TestOpenTypeGDEFClassDefinitionFormat2AcceptsAdjacentRanges(t *testing.T) {
	for _, classDef := range []struct {
		name  string
		field int
	}{
		{name: "GlyphClassDef", field: 4},
		{name: "MarkAttachClassDef", field: 10},
	} {
		t.Run(classDef.name, func(t *testing.T) {
			data := make([]byte, 12+16)
			binary.BigEndian.PutUint32(data, 0x00010000)
			binary.BigEndian.PutUint16(data[classDef.field:], 12)
			binary.BigEndian.PutUint16(data[12:], 2) // ClassDef format 2.
			binary.BigEndian.PutUint16(data[14:], 2) // Two adjacent ranges.
			// [1,2] and [3,4] are consecutive, not overlapping.
			binary.BigEndian.PutUint16(data[16:], 1)
			binary.BigEndian.PutUint16(data[18:], 2)
			binary.BigEndian.PutUint16(data[20:], 1)
			binary.BigEndian.PutUint16(data[22:], 3)
			binary.BigEndian.PutUint16(data[24:], 4)
			binary.BigEndian.PutUint16(data[26:], 2)

			parsed, err := parseOpenTypeGDEF(data, 6)
			if err != nil {
				t.Fatalf("parse adjacent %s ranges: %v", classDef.name, err)
			}
			classes := parsed.glyphClasses
			if classDef.field == 10 {
				classes = parsed.markAttachClasses
			}
			want := []uint16{0, 1, 1, 2, 2, 0}
			if !reflect.DeepEqual(classes, want) {
				t.Fatalf("%s classes = %v, want %v", classDef.name, classes, want)
			}
		})
	}
}

// TestOpenTypeGDEFClassDefinitionFormat2RejectsMalformedRanges checks the
// shared GlyphClassDef and MarkAttachClassDef format-2 parser against malformed
// range records and glyph bounds.
func TestOpenTypeGDEFClassDefinitionFormat2RejectsMalformedRanges(t *testing.T) {
	cases := []struct {
		name string
		def  []byte
	}{
		{name: "truncated_range_record", def: []byte{0, 2, 0, 1, 0, 1, 0, 2, 0}},
		{name: "reversed_range", def: []byte{0, 2, 0, 1, 0, 3, 0, 2, 0, 1}},
		{name: "overlapping_ranges", def: []byte{0, 2, 0, 2, 0, 1, 0, 3, 0, 1, 0, 3, 0, 4, 0, 2}},
		{name: "range_exceeds_glyph_count", def: []byte{0, 2, 0, 1, 0, 7, 0, 8, 0, 1}},
	}
	for _, classDef := range []struct {
		name  string
		field int
	}{
		{name: "GlyphClassDef", field: 4},
		{name: "MarkAttachClassDef", field: 10},
	} {
		for _, tc := range cases {
			t.Run(classDef.name+"/"+tc.name, func(t *testing.T) {
				data := make([]byte, 12+len(tc.def))
				binary.BigEndian.PutUint32(data, 0x00010000)
				binary.BigEndian.PutUint16(data[classDef.field:], 12)
				copy(data[12:], tc.def)
				if _, err := parseOpenTypeGDEF(data, 8); err == nil {
					t.Fatalf("%s accepted malformed ClassDef format 2 data %x", classDef.name, tc.def)
				}
			})
		}
	}
}

func TestOpenTypeGDEFClassDefinitionFormat2AcceptsEmptyRanges(t *testing.T) {
	for _, classDef := range []struct {
		name  string
		field int
	}{
		{name: "GlyphClassDef", field: 4},
		{name: "MarkAttachClassDef", field: 10},
	} {
		t.Run(classDef.name, func(t *testing.T) {
			data := make([]byte, 16)
			binary.BigEndian.PutUint32(data, 0x00010000)
			binary.BigEndian.PutUint16(data[classDef.field:], 12)
			binary.BigEndian.PutUint16(data[12:], 2) // ClassDef format 2.
			binary.BigEndian.PutUint16(data[14:], 0) // No explicit glyph ranges.

			parsed, err := parseOpenTypeGDEF(data, 8)
			if err != nil {
				t.Fatalf("parse empty %s format 2: %v", classDef.name, err)
			}
			classes := parsed.glyphClasses
			if classDef.field == 10 {
				classes = parsed.markAttachClasses
			}
			if len(classes) != 8 {
				t.Fatalf("%s classes length = %d, want 8", classDef.name, len(classes))
			}
			for glyph, classID := range classes {
				if classID != 0 {
					t.Fatalf("%s glyph %d class = %d, want default class 0", classDef.name, glyph, classID)
				}
			}
		})
	}
}

func TestOpenTypeGDEFClassDefinitionFormat2ExpandsMaximumGlyphRange(t *testing.T) {
	data := make([]byte, 32)
	binary.BigEndian.PutUint32(data, 0x00010000)
	binary.BigEndian.PutUint16(data[4:], 12)  // GlyphClassDef.
	binary.BigEndian.PutUint16(data[10:], 22) // MarkAttachClassDef.

	// Both definitions cover the two highest valid glyph IDs for glyphCount
	// 65535. GlyphClassDef uses its highest defined class; MarkAttachClassDef
	// retains its independent uint16 class namespace.
	for _, offset := range []int{12, 22} {
		binary.BigEndian.PutUint16(data[offset:], 2) // ClassDef format 2.
		binary.BigEndian.PutUint16(data[offset+2:], 1)
		binary.BigEndian.PutUint16(data[offset+4:], 0xfffd)
		binary.BigEndian.PutUint16(data[offset+6:], 0xfffe)
		classID := uint16(4)
		if offset == 22 {
			classID = 0xffff
		}
		binary.BigEndian.PutUint16(data[offset+8:], classID)
	}

	parsed, err := parseOpenTypeGDEF(data, 0xffff)
	if err != nil {
		t.Fatalf("parse maximum-domain GDEF ClassDefs: %v", err)
	}
	if len(parsed.glyphClasses) != 0xffff ||
		parsed.glyphClasses[0xfffd] != 4 || parsed.glyphClasses[0xfffe] != 4 {
		t.Fatalf("GlyphClassDef maximum-domain values: len=%d [0xFFFD]=%d [0xFFFE]=%d; want 65535, 4, 4",
			len(parsed.glyphClasses), parsed.glyphClasses[0xfffd], parsed.glyphClasses[0xfffe])
	}
	if len(parsed.markAttachClasses) != 0xffff ||
		parsed.markAttachClasses[0xfffd] != 0xffff || parsed.markAttachClasses[0xfffe] != 0xffff {
		t.Fatalf("MarkAttachClassDef maximum-domain values: len=%d [0xFFFD]=%d [0xFFFE]=%d; want 65535, 65535, 65535",
			len(parsed.markAttachClasses), parsed.markAttachClasses[0xfffd], parsed.markAttachClasses[0xfffe])
	}
	if parsed.glyphClasses[0xfffc] != 0 || parsed.markAttachClasses[0xfffc] != 0 {
		t.Fatal("maximum-domain ClassDef expansion changed the preceding default-class gap")
	}
}

// TestGDEFClassDefinitionFormat2MaximumGlyphCountBoundary verifies that the
// final representable glyph ID is still outside the glyph domain when
// maxp.numGlyphs is 65,535, for both GDEF ClassDef namespaces.
func TestGDEFClassDefinitionFormat2MaximumGlyphCountBoundary(t *testing.T) {
	build := func(field int, start, end, classID uint16) []byte {
		data := make([]byte, 22)
		binary.BigEndian.PutUint32(data, 0x00010000)
		binary.BigEndian.PutUint16(data[field:], 12)
		binary.BigEndian.PutUint16(data[12:], 2) // ClassDef format 2.
		binary.BigEndian.PutUint16(data[14:], 1) // One range record.
		binary.BigEndian.PutUint16(data[16:], start)
		binary.BigEndian.PutUint16(data[18:], end)
		binary.BigEndian.PutUint16(data[20:], classID)
		return data
	}

	for _, classDef := range []struct {
		name       string
		field      int
		validClass uint16
	}{
		{name: "GlyphClassDef", field: 4, validClass: 4},
		{name: "MarkAttachClassDef", field: 10, validClass: 7},
	} {
		t.Run(classDef.name+"/reject_first_out_of_domain_glyph", func(t *testing.T) {
			if _, err := parseOpenTypeGDEF(build(classDef.field, 0xfffe, 0xffff, classDef.validClass), 0xffff); err == nil {
				t.Fatal("ClassDef format 2 accepted glyph ID 65,535 with glyphCount 65,535")
			}
		})

		t.Run(classDef.name+"/accept_last_in_domain_glyph", func(t *testing.T) {
			parsed, err := parseOpenTypeGDEF(build(classDef.field, 0xfffe, 0xfffe, classDef.validClass), 0xffff)
			if err != nil {
				t.Fatalf("parse ClassDef format 2 ending at glyph ID 65,534: %v", err)
			}
			classes := parsed.glyphClasses
			if classDef.field == 10 {
				classes = parsed.markAttachClasses
			}
			if len(classes) != 0xffff || classes[0xfffe] != classDef.validClass || classes[0xfffd] != 0 {
				t.Fatalf("ClassDef classes length=%d [65533]=%d [65534]=%d; want 65535, 0, %d",
					len(classes), classes[0xfffd], classes[0xfffe], classDef.validClass)
			}
		})
	}
}

// TestOpenTypeGDEFClassDefinitionFormat1ExpandsMaximumGlyphRange verifies
// ClassDef format 1 can address the final valid glyph IDs without uint16
// endpoint arithmetic wrapping at the maximum glyph count.
func TestOpenTypeGDEFClassDefinitionFormat1ExpandsMaximumGlyphRange(t *testing.T) {
	data := make([]byte, 32)
	binary.BigEndian.PutUint32(data, 0x00010000)
	binary.BigEndian.PutUint16(data[4:], 12)  // GlyphClassDef.
	binary.BigEndian.PutUint16(data[10:], 22) // MarkAttachClassDef.

	for _, def := range []struct {
		offset  int
		classes []uint16
	}{
		{offset: 12, classes: []uint16{4, 3}},
		{offset: 22, classes: []uint16{0xffff, 0x8000}},
	} {
		binary.BigEndian.PutUint16(data[def.offset:], 1) // ClassDef format 1.
		binary.BigEndian.PutUint16(data[def.offset+2:], 0xfffd)
		binary.BigEndian.PutUint16(data[def.offset+4:], uint16(len(def.classes)))
		for i, classID := range def.classes {
			binary.BigEndian.PutUint16(data[def.offset+6+i*2:], classID)
		}
	}

	parsed, err := parseOpenTypeGDEF(data, 0xffff)
	if err != nil {
		t.Fatalf("parse maximum-domain GDEF ClassDef format 1 tables: %v", err)
	}
	if len(parsed.glyphClasses) != 0xffff ||
		parsed.glyphClasses[0xfffd] != 4 || parsed.glyphClasses[0xfffe] != 3 {
		t.Fatalf("GlyphClassDef maximum-domain values: len=%d [0xFFFD]=%d [0xFFFE]=%d; want 65535, 4, 3",
			len(parsed.glyphClasses), parsed.glyphClasses[0xfffd], parsed.glyphClasses[0xfffe])
	}
	if len(parsed.markAttachClasses) != 0xffff ||
		parsed.markAttachClasses[0xfffd] != 0xffff || parsed.markAttachClasses[0xfffe] != 0x8000 {
		t.Fatalf("MarkAttachClassDef maximum-domain values: len=%d [0xFFFD]=%d [0xFFFE]=%d; want 65535, 65535, 32768",
			len(parsed.markAttachClasses), parsed.markAttachClasses[0xfffd], parsed.markAttachClasses[0xfffe])
	}
	if parsed.glyphClasses[0xfffc] != 0 || parsed.markAttachClasses[0xfffc] != 0 {
		t.Fatal("maximum-domain ClassDef format 1 expansion changed the preceding default-class gap")
	}
}

// TestOpenTypeGDEFClassDefinitionFormat1Bounds verifies format-1 ClassDef
// range validation for both GDEF class-definition namespaces, including the
// legal empty range at the glyph-domain endpoint.
func TestOpenTypeGDEFClassDefinitionFormat1Bounds(t *testing.T) {
	build := func(field int, start, count uint16, values []uint16) []byte {
		data := make([]byte, 12+6+len(values)*2)
		binary.BigEndian.PutUint32(data, 0x00010000)
		binary.BigEndian.PutUint16(data[field:], 12)
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], start)
		binary.BigEndian.PutUint16(data[16:], count)
		for i, value := range values {
			binary.BigEndian.PutUint16(data[18+i*2:], value)
		}
		return data
	}

	for _, classDef := range []struct {
		name  string
		field int
	}{
		{name: "GlyphClassDef", field: 4},
		{name: "MarkAttachClassDef", field: 10},
	} {
		t.Run(classDef.name+"/reject_start_beyond_glyph_count", func(t *testing.T) {
			if _, err := parseOpenTypeGDEF(build(classDef.field, 9, 0, nil), 8); err == nil {
				t.Fatal("ClassDef format 1 accepted startGlyph beyond glyphCount")
			}
		})
		t.Run(classDef.name+"/reject_range_beyond_glyph_count", func(t *testing.T) {
			if _, err := parseOpenTypeGDEF(build(classDef.field, 7, 2, []uint16{1, 1}), 8); err == nil {
				t.Fatal("ClassDef format 1 accepted a class-value range beyond glyphCount")
			}
		})
		t.Run(classDef.name+"/reject_truncated_class_values", func(t *testing.T) {
			if _, err := parseOpenTypeGDEF(build(classDef.field, 2, 2, []uint16{1}), 8); err == nil {
				t.Fatal("ClassDef format 1 accepted a truncated class-value array")
			}
		})
		t.Run(classDef.name+"/accept_empty_range_at_glyph_count", func(t *testing.T) {
			parsed, err := parseOpenTypeGDEF(build(classDef.field, 8, 0, nil), 8)
			if err != nil {
				t.Fatalf("parse empty terminal ClassDef format 1: %v", err)
			}
			classes := parsed.glyphClasses
			if classDef.field == 10 {
				classes = parsed.markAttachClasses
			}
			if len(classes) != 8 {
				t.Fatalf("class array length = %d, want 8", len(classes))
			}
			for glyph, classID := range classes {
				if classID != 0 {
					t.Fatalf("glyph %d class = %d, want default class 0", glyph, classID)
				}
			}
		})
	}
}

// TestOpenTypeGDEFItemVariationStoreCannotBorrowFromSibling verifies that a
// GDEF 1.3 ItemVariationStore's final delta row is bounded by the next
// top-level GDEF child, even when the sibling bytes would complete that row.
func TestOpenTypeGDEFItemVariationStoreCannotBorrowFromSibling(t *testing.T) {
	buildGDEF := func(storeLength, glyphClassOffset int) []byte {
		storeData := make([]byte, storeLength)
		binary.BigEndian.PutUint16(storeData[0:], 1)       // ItemVariationStore format.
		binary.BigEndian.PutUint32(storeData[2:], 16)      // VariationRegionList offset.
		binary.BigEndian.PutUint16(storeData[6:], 1)       // One ItemVariationData table.
		binary.BigEndian.PutUint32(storeData[8:], 26)      // ItemVariationData offset.
		binary.BigEndian.PutUint16(storeData[16:], 1)      // One variation axis.
		binary.BigEndian.PutUint16(storeData[18:], 1)      // One variation region.
		binary.BigEndian.PutUint16(storeData[20:], 0xc000) // Start = -1.
		binary.BigEndian.PutUint16(storeData[24:], 0x4000) // End = +1.
		binary.BigEndian.PutUint16(storeData[26:], 1)      // One delta row.
		binary.BigEndian.PutUint16(storeData[28:], 1)      // One word delta.
		binary.BigEndian.PutUint16(storeData[30:], 1)      // One region index.
		binary.BigEndian.PutUint16(storeData[32:], 0)      // Region index 0.
		storeData[34] = 1                                  // First byte of the int16 delta.
		// The valid ClassDef header's leading zero completes the delta as +256.
		if glyphClassOffset > 35 {
			storeData[35] = 0
		}
		// The ClassDef format-1 header starts with 0x0001. In the truncated
		// case its second byte is borrowed as the missing delta byte; in the
		// control case the complete delta precedes this valid empty ClassDef.
		copy(storeData[glyphClassOffset:], []byte{0, 1, 0, 0, 0, 0})

		gdef := make([]byte, 18+len(storeData))
		binary.BigEndian.PutUint16(gdef[0:], 1)
		binary.BigEndian.PutUint16(gdef[2:], 3)
		binary.BigEndian.PutUint16(gdef[4:], uint16(18+glyphClassOffset)) // GlyphClassDef sibling.
		binary.BigEndian.PutUint32(gdef[14:], 18)                         // ItemVariationStore.
		copy(gdef[18:], storeData)
		return gdef
	}

	t.Run("reject_delta_completed_by_sibling", func(t *testing.T) {
		// The sibling begins at store-relative offset 35, leaving only one
		// byte of the final int16 delta inside the ItemVariationStore.
		if _, err := parseOpenTypeGDEF(buildGDEF(41, 35), 8); err == nil {
			t.Fatal("GDEF ItemVariationStore borrowed the final delta byte from the following GlyphClassDef")
		}
	})

	t.Run("accept_complete_delta_before_sibling", func(t *testing.T) {
		// Move the same sibling one byte later. The final delta is now wholly
		// inside the store, and the following empty ClassDef remains valid.
		parsed, err := parseOpenTypeGDEF(buildGDEF(42, 36), 8)
		if err != nil {
			t.Fatalf("parse complete ItemVariationStore before sibling: %v", err)
		}
		if parsed.variationStore == nil {
			t.Fatal("complete GDEF ItemVariationStore was not retained")
		}
		if len(parsed.variationStore.Data) != 1 ||
			len(parsed.variationStore.Data[0].Deltas) != 1 ||
			len(parsed.variationStore.Data[0].Deltas[0]) != 1 ||
			parsed.variationStore.Data[0].Deltas[0][0] != 256 {
			t.Fatalf("complete ItemVariationStore delta = %#v, want one row containing +256", parsed.variationStore.Data)
		}
		if len(parsed.glyphClasses) != 8 {
			t.Fatalf("sibling GlyphClassDef length = %d, want 8", len(parsed.glyphClasses))
		}
	})
}

// TestOpenTypeItemVariationStoreChildRegionsCannotBorrowFromSiblings verifies
// that the VariationRegionList and each ItemVariationData subtable have
// independent physical extents inside an ItemVariationStore.
func TestOpenTypeItemVariationStoreChildRegionsCannotBorrowFromSiblings(t *testing.T) {
	buildStore := func(regionCount uint16, secondDataOffset int) []byte {
		data := make([]byte, 42)
		binary.BigEndian.PutUint16(data[0:], 1)                         // ItemVariationStore format.
		binary.BigEndian.PutUint32(data[2:], 16)                        // VariationRegionList offset.
		binary.BigEndian.PutUint16(data[6:], 2)                         // Two ItemVariationData subtables.
		binary.BigEndian.PutUint32(data[8:], 26)                        // First ItemVariationData offset.
		binary.BigEndian.PutUint32(data[12:], uint32(secondDataOffset)) // Second ItemVariationData offset.
		binary.BigEndian.PutUint16(data[16:], 1)                        // One variation axis.
		binary.BigEndian.PutUint16(data[18:], regionCount)
		binary.BigEndian.PutUint16(data[20:], 0xc000) // Start = -1.
		binary.BigEndian.PutUint16(data[22:], 0)      // Peak = 0.
		binary.BigEndian.PutUint16(data[24:], 0x4000) // End = +1.
		if regionCount > 1 {
			// The second region deliberately occupies the bytes at which the
			// first ItemVariationData subtable is placed.
			binary.BigEndian.PutUint16(data[26:], 0xc000)
			binary.BigEndian.PutUint16(data[28:], 0)
			binary.BigEndian.PutUint16(data[30:], 0x4000)
		}

		// First ItemVariationData: one row, one int16 delta, region index 0.
		binary.BigEndian.PutUint16(data[26:], 1)
		binary.BigEndian.PutUint16(data[28:], 1)
		binary.BigEndian.PutUint16(data[30:], 1)
		binary.BigEndian.PutUint16(data[32:], 0)
		binary.BigEndian.PutUint16(data[34:], 0x0100) // Delta = +256.

		// Second ItemVariationData is a valid empty subtable. When placed at
		// offset 35 it overlaps the last byte of the first subtable's delta.
		binary.BigEndian.PutUint16(data[secondDataOffset:], 0)
		binary.BigEndian.PutUint16(data[secondDataOffset+2:], 0)
		binary.BigEndian.PutUint16(data[secondDataOffset+4:], 0)
		return data
	}

	t.Run("reject_region_list_overlapping_first_item_data", func(t *testing.T) {
		// Two axis records require bytes through offset 32, but the first
		// ItemVariationData begins at 26 and must not complete the list.
		if _, err := parseOpenTypeItemVariationStore(buildStore(2, 36)); err == nil {
			t.Fatal("VariationRegionList borrowed bytes from the first ItemVariationData subtable")
		}
	})

	t.Run("reject_delta_row_completed_by_next_item_data", func(t *testing.T) {
		// The first delta row ends at 36; the next subtable begins at 35.
		if _, err := parseOpenTypeItemVariationStore(buildStore(1, 35)); err == nil {
			t.Fatal("first ItemVariationData borrowed its final delta byte from the next subtable")
		}
	})

	t.Run("accept_adjacent_complete_child_subtables", func(t *testing.T) {
		// The region list ends exactly where ItemVariationData 0 begins,
		// and ItemVariationData 0 ends exactly where ItemVariationData 1 begins.
		parsed, err := parseOpenTypeItemVariationStore(buildStore(1, 36))
		if err != nil {
			t.Fatalf("parse adjacent complete ItemVariationStore children: %v", err)
		}
		if parsed == nil || len(parsed.Regions) != 1 || len(parsed.Data) != 2 {
			t.Fatalf("parsed ItemVariationStore dimensions = %#v, want one region and two data subtables", parsed)
		}
		if len(parsed.Data[0].Deltas) != 1 ||
			len(parsed.Data[0].Deltas[0]) != 1 ||
			parsed.Data[0].Deltas[0][0] != 256 {
			t.Fatalf("first ItemVariationData deltas = %#v, want one row containing +256", parsed.Data[0].Deltas)
		}
		if len(parsed.Data[1].Deltas) != 0 {
			t.Fatalf("second empty ItemVariationData rows = %#v, want no rows", parsed.Data[1].Deltas)
		}
	})

	t.Run("reject_long_words_delta_row_completed_by_next_subtable", func(t *testing.T) {
		data := make([]byte, 44)
		binary.BigEndian.PutUint16(data[0:], 1)   // ItemVariationStore format.
		binary.BigEndian.PutUint32(data[2:], 16)  // VariationRegionList offset.
		binary.BigEndian.PutUint16(data[6:], 2)   // Two ItemVariationData subtables.
		binary.BigEndian.PutUint32(data[8:], 26)  // First ItemVariationData offset.
		binary.BigEndian.PutUint32(data[12:], 37) // Second starts one byte before first row ends.
		binary.BigEndian.PutUint16(data[16:], 1)  // One variation axis.
		binary.BigEndian.PutUint16(data[18:], 1)  // One variation region.
		binary.BigEndian.PutUint16(data[20:], 0xc000)
		binary.BigEndian.PutUint16(data[22:], 0)
		binary.BigEndian.PutUint16(data[24:], 0x4000)

		// LONG_WORDS stores the first delta as int32. Its four-byte row
		// occupies [34, 38), but the next child begins at 37.
		binary.BigEndian.PutUint16(data[26:], 1)      // One item.
		binary.BigEndian.PutUint16(data[28:], 0x8001) // LONG_WORDS, one int32 delta.
		binary.BigEndian.PutUint16(data[30:], 1)      // One region index.
		binary.BigEndian.PutUint16(data[32:], 0)
		binary.BigEndian.PutUint32(data[34:], 0x00000100)
		binary.BigEndian.PutUint16(data[37:], 0) // Empty next ItemVariationData.
		binary.BigEndian.PutUint16(data[39:], 0)
		binary.BigEndian.PutUint16(data[41:], 0)

		if _, err := parseOpenTypeItemVariationStore(data); err == nil {
			t.Fatal("LONG_WORDS delta row borrowed its final byte from the next ItemVariationData subtable")
		}
	})
}

// TestOpenTypeGDEFGDEF13ItemVariationStoreOffsetCannotAliasSibling verifies
// that the 32-bit GDEF 1.3 ItemVariationStore offset participates in the same
// top-level child-region uniqueness checks as the legacy 16-bit offsets.
func TestOpenTypeGDEFGDEF13ItemVariationStoreOffsetCannotAliasSibling(t *testing.T) {
	for _, sibling := range []struct {
		name  string
		field int
	}{
		{name: "GlyphClassDef", field: 4},
		{name: "AttachList", field: 6},
		{name: "LigCaretList", field: 8},
		{name: "MarkAttachClassDef", field: 10},
		{name: "MarkGlyphSetsDef", field: 12},
	} {
		t.Run(sibling.name, func(t *testing.T) {
			data := make([]byte, 26)
			binary.BigEndian.PutUint32(data[0:], 0x00010003)
			binary.BigEndian.PutUint16(data[sibling.field:], 18)
			binary.BigEndian.PutUint32(data[14:], 18)
			if _, err := parseOpenTypeGDEF(data, 8); err == nil ||
				!strings.Contains(err.Error(), "duplicate GDEF child table offset") {
				t.Fatalf("shared %s / ItemVariationStore offset error = %v, want duplicate-offset rejection",
					sibling.name, err)
			}
		})
	}
}

// TestOpenTypeGDEFItemVariationStoreCannotBorrowFromFollowingSibling
// verifies that the complete nested ItemVariationStore extent is bounded by
// the next top-level GDEF child, including its final VariationRegionList byte.
func TestOpenTypeGDEFItemVariationStoreCannotBorrowFromFollowingSibling(t *testing.T) {
	build := func(siblingOffset int) []byte {
		// GDEF header [0, 18), ItemVariationStore [18, 30), then
		// a six-byte empty GlyphClassDef. The store's VariationRegionList
		// header occupies [26, 30), so placing the sibling at 29 truncates it.
		data := make([]byte, 36)
		binary.BigEndian.PutUint32(data[0:], 0x00010003)
		binary.BigEndian.PutUint16(data[4:], uint16(siblingOffset))
		binary.BigEndian.PutUint32(data[14:], 18)
		binary.BigEndian.PutUint16(data[18:], 1) // ItemVariationStore format.
		binary.BigEndian.PutUint32(data[20:], 8)
		binary.BigEndian.PutUint16(data[24:], 0)            // No ItemVariationData subtables.
		binary.BigEndian.PutUint16(data[26:], 0)            // Zero axes.
		binary.BigEndian.PutUint16(data[28:], 0)            // Zero regions.
		binary.BigEndian.PutUint16(data[siblingOffset:], 1) // ClassDef format 1.
		binary.BigEndian.PutUint16(data[siblingOffset+2:], 0)
		binary.BigEndian.PutUint16(data[siblingOffset+4:], 0)
		return data
	}

	t.Run("reject_sibling_intruding_into_region_list_header", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(29), 8); err == nil {
			t.Fatal("GDEF ItemVariationStore borrowed the final VariationRegionList header byte from GlyphClassDef")
		}
	})

	t.Run("accept_exact_child_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(30), 8)
		if err != nil {
			t.Fatalf("parse adjacent complete GDEF children: %v", err)
		}
		if parsed.variationStore == nil {
			t.Fatal("complete adjacent ItemVariationStore was not retained")
		}
		if len(parsed.variationStore.Regions) != 0 || len(parsed.variationStore.Data) != 0 {
			t.Fatalf("empty adjacent ItemVariationStore decoded as regions=%d data=%d",
				len(parsed.variationStore.Regions), len(parsed.variationStore.Data))
		}
		if len(parsed.glyphClasses) != 8 {
			t.Fatalf("adjacent GlyphClassDef length = %d, want 8", len(parsed.glyphClasses))
		}
	})
}

// TestOpenTypeGDEF13ItemVariationStoreOffsetEndBoundaries verifies that
// uint32 ItemVariationStore offsets are checked against the containing GDEF
// table before any child header is read or an offset is converted to int.
func TestOpenTypeGDEF13ItemVariationStoreOffsetEndBoundaries(t *testing.T) {
	build := func(offset uint32) []byte {
		data := make([]byte, 30)
		binary.BigEndian.PutUint32(data[0:], 0x00010003)
		binary.BigEndian.PutUint32(data[14:], offset)
		// Minimal valid 12-byte ItemVariationStore at byte 18.
		binary.BigEndian.PutUint16(data[18:], 1)
		binary.BigEndian.PutUint32(data[20:], 8)
		binary.BigEndian.PutUint16(data[24:], 0)
		binary.BigEndian.PutUint16(data[26:], 0)
		binary.BigEndian.PutUint16(data[28:], 0)
		return data
	}

	t.Run("accept_child_at_first_byte_after_header", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(18), 8)
		if err != nil {
			t.Fatalf("parse ItemVariationStore adjacent to GDEF header: %v", err)
		}
		if parsed.variationStore == nil {
			t.Fatal("valid boundary ItemVariationStore was not retained")
		}
	})

	for _, tc := range []struct {
		name   string
		offset uint32
	}{
		{name: "reject_offset_at_table_end", offset: 30},
		{name: "reject_offset_one_byte_before_table_end", offset: 29},
		{name: "reject_maximum_uint32_offset", offset: ^uint32(0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseOpenTypeGDEF(build(tc.offset), 8); err == nil {
				t.Fatalf("GDEF accepted ItemVariationStore offset %#x outside its complete child range", tc.offset)
			}
		})
	}
}

// TestOpenTypeGDEF13ItemVariationStoreUsesFull32BitOffset verifies that the
// GDEF 1.3 ItemVariationStore offset is not truncated to the legacy uint16
// range, and that the complete store extent is still bounded by the table.
func TestOpenTypeGDEF13ItemVariationStoreUsesFull32BitOffset(t *testing.T) {
	const storeOffset = 1 << 16
	buildGDEF := func(storeLength int) []byte {
		// Build the complete child first, then truncate the containing GDEF
		// table. This keeps fixture construction independent of the malformed
		// table boundary being exercised by each subtest.
		data := make([]byte, storeOffset+12)
		binary.BigEndian.PutUint32(data[0:], 0x00010003)
		binary.BigEndian.PutUint32(data[14:], storeOffset)
		binary.BigEndian.PutUint16(data[storeOffset:], 1)    // ItemVariationStore format.
		binary.BigEndian.PutUint32(data[storeOffset+2:], 8)  // Empty VariationRegionList.
		binary.BigEndian.PutUint16(data[storeOffset+6:], 0)  // No ItemVariationData subtables.
		binary.BigEndian.PutUint16(data[storeOffset+8:], 0)  // Zero variation axes.
		binary.BigEndian.PutUint16(data[storeOffset+10:], 0) // Zero variation regions.
		return data[:storeOffset+storeLength]
	}

	t.Run("accept_store_beyond_uint16_range", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(buildGDEF(12), 8)
		if err != nil {
			t.Fatalf("parse GDEF 1.3 ItemVariationStore at offset %#x: %v", storeOffset, err)
		}
		if parsed.variationStore == nil {
			t.Fatal("GDEF 1.3 ItemVariationStore at uint32 offset was not retained")
		}
		if len(parsed.variationStore.Regions) != 0 || len(parsed.variationStore.Data) != 0 {
			t.Fatalf("empty ItemVariationStore decoded as regions=%d data=%d, want both empty",
				len(parsed.variationStore.Regions), len(parsed.variationStore.Data))
		}
	})

	t.Run("reject_store_truncated_at_table_end", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(buildGDEF(11), 8); err == nil {
			t.Fatal("GDEF accepted an ItemVariationStore whose VariationRegionList header exceeds the table end")
		}
	})
}

// TestOpenTypeGDEFItemVariationDataCannotBorrowFromFollowingSibling verifies
// that an ItemVariationData delta row is bounded by the next top-level GDEF
// child, not merely by the enclosing GDEF table.
func TestOpenTypeGDEFItemVariationDataCannotBorrowFromFollowingSibling(t *testing.T) {
	build := func(siblingOffset int) []byte {
		// The ItemVariationStore starts at 18. Its VariationRegionList
		// occupies [12, 22), and its ItemVariationData occupies [22, 31),
		// with the final delta byte at local offset 30.
		data := make([]byte, 55)
		binary.BigEndian.PutUint32(data[0:], 0x00010003)
		binary.BigEndian.PutUint16(data[4:], uint16(siblingOffset))
		binary.BigEndian.PutUint32(data[14:], 18)
		store := data[18:]
		binary.BigEndian.PutUint16(store[0:], 1)
		binary.BigEndian.PutUint32(store[2:], 12) // VariationRegionList.
		binary.BigEndian.PutUint16(store[6:], 1)  // One ItemVariationData.
		binary.BigEndian.PutUint32(store[8:], 22)
		binary.BigEndian.PutUint16(store[12:], 1) // One axis.
		binary.BigEndian.PutUint16(store[14:], 1) // One region.
		// Zero-valued support coordinates at [16, 22) form a valid region.
		binary.BigEndian.PutUint16(store[22:], 1) // One item.
		binary.BigEndian.PutUint16(store[24:], 0) // No word deltas.
		binary.BigEndian.PutUint16(store[26:], 1) // One region index.
		binary.BigEndian.PutUint16(store[28:], 0)
		store[30] = 7 // Final required delta byte.
		binary.BigEndian.PutUint16(data[siblingOffset:], 1)
		binary.BigEndian.PutUint16(data[siblingOffset+2:], 0)
		binary.BigEndian.PutUint16(data[siblingOffset+4:], 0)
		return data
	}

	t.Run("reject_sibling_intruding_into_delta_row", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(48), 8); err == nil {
			t.Fatal("GDEF ItemVariationData borrowed its final delta byte from GlyphClassDef")
		}
	})

	t.Run("accept_exact_item_data_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(49), 8)
		if err != nil {
			t.Fatalf("parse adjacent complete ItemVariationData and GlyphClassDef: %v", err)
		}
		if parsed.variationStore == nil || len(parsed.variationStore.Data) != 1 {
			t.Fatalf("parsed variation store = %#v, want one ItemVariationData", parsed.variationStore)
		}
		if got := parsed.variationStore.Data[0].Deltas[0][0]; got != 7 {
			t.Fatalf("final ItemVariationData delta = %d, want 7", got)
		}
		if len(parsed.glyphClasses) != 8 {
			t.Fatalf("adjacent GlyphClassDef length = %d, want 8", len(parsed.glyphClasses))
		}
	})
}

// TestOpenTypeGDEFItemVariationDataIndicesCannotBorrowFromFollowingSibling
// verifies that the ItemVariationData region-index array is bounded by the
// following top-level GDEF child, including its final encoded index byte.
func TestOpenTypeGDEFItemVariationDataIndicesCannotBorrowFromFollowingSibling(t *testing.T) {
	build := func(siblingOffset int) []byte {
		// The store begins at 18. The two-region VariationRegionList occupies
		// [12, 28), and ItemVariationData occupies [28, 40) relative to
		// the store (absolute GDEF range [46, 58)). Its two region indices
		// are [34, 38) relative to the store (absolute [52, 56)); the final
		// index byte is therefore overlapped by a sibling at absolute offset 55.
		// Two compact delta bytes follow the index array.
		data := make([]byte, 64)
		binary.BigEndian.PutUint32(data[0:], 0x00010003)
		binary.BigEndian.PutUint16(data[4:], uint16(siblingOffset))
		binary.BigEndian.PutUint32(data[14:], 18)
		store := data[18:]
		binary.BigEndian.PutUint16(store[0:], 1)
		binary.BigEndian.PutUint32(store[2:], 12)
		binary.BigEndian.PutUint16(store[6:], 1)
		binary.BigEndian.PutUint32(store[8:], 28)
		binary.BigEndian.PutUint16(store[12:], 1) // One axis.
		binary.BigEndian.PutUint16(store[14:], 2) // Two regions.
		// Two zero-valued support regions occupy [16, 28).
		binary.BigEndian.PutUint16(store[28:], 1) // One item.
		binary.BigEndian.PutUint16(store[30:], 0) // Compact byte deltas.
		binary.BigEndian.PutUint16(store[32:], 2) // Two region indices.
		binary.BigEndian.PutUint16(store[34:], 0)
		binary.BigEndian.PutUint16(store[36:], 1)
		store[38], store[39] = 7, 9
		binary.BigEndian.PutUint16(data[siblingOffset:], 1)
		binary.BigEndian.PutUint16(data[siblingOffset+2:], 0)
		binary.BigEndian.PutUint16(data[siblingOffset+4:], 0)
		return data
	}

	t.Run("reject_sibling_intruding_into_final_region_index_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(55), 8); err == nil {
			t.Fatal("GDEF ItemVariationData borrowed its final region-index byte from GlyphClassDef")
		}
	})

	t.Run("accept_exact_region_index_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(58), 8)
		if err != nil {
			t.Fatalf("parse adjacent complete ItemVariationData and GlyphClassDef: %v", err)
		}
		if parsed.variationStore == nil || len(parsed.variationStore.Data) != 1 {
			t.Fatalf("parsed variation store = %#v, want one ItemVariationData", parsed.variationStore)
		}
		entry := parsed.variationStore.Data[0]
		if len(entry.RegionIndices) != 2 || entry.RegionIndices[0] != 0 || entry.RegionIndices[1] != 1 {
			t.Fatalf("region indices = %v, want [0 1]", entry.RegionIndices)
		}
		if len(entry.Deltas) != 1 || len(entry.Deltas[0]) != 2 || entry.Deltas[0][0] != 7 || entry.Deltas[0][1] != 9 {
			t.Fatalf("delta rows = %v, want [[7 9]]", entry.Deltas)
		}
		if len(parsed.glyphClasses) != 8 {
			t.Fatalf("adjacent GlyphClassDef length = %d, want 8", len(parsed.glyphClasses))
		}
	})
}

// TestOpenTypeGDEFMarkGlyphSetCoverageCannotBorrowFromFollowingSet verifies
// that each MarkGlyphSetsDef Coverage table is bounded by the next set.
func TestOpenTypeGDEFMarkGlyphSetCoverageCannotBorrowFromFollowingSet(t *testing.T) {
	build := func(secondCoverageOffset int) []byte {
		// GDEF 1.2 has a 14-byte header. MarkGlyphSetsDef starts immediately
		// afterward; its two offsets are relative to that child table.
		data := make([]byte, 38)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 2)
		binary.BigEndian.PutUint16(data[12:], 14)
		sets := data[14:]
		binary.BigEndian.PutUint16(sets[0:], 1)  // MarkGlyphSetsDef format.
		binary.BigEndian.PutUint16(sets[2:], 2)  // Two mark glyph sets.
		binary.BigEndian.PutUint32(sets[4:], 12) // First Coverage.
		binary.BigEndian.PutUint32(sets[8:], uint32(secondCoverageOffset))
		for i, glyph := range []uint16{2, 5} {
			offset := []int{12, secondCoverageOffset}[i]
			binary.BigEndian.PutUint16(sets[offset:], 1)   // Coverage format 1.
			binary.BigEndian.PutUint16(sets[offset+2:], 1) // One glyph.
			binary.BigEndian.PutUint16(sets[offset+4:], glyph)
		}
		return data
	}

	t.Run("reject_second_set_overlapping_final_coverage_glyph_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(17), 8); err == nil {
			t.Fatal("first MarkGlyphSet Coverage borrowed its final glyph byte from the second set")
		}
	})

	t.Run("accept_exact_coverage_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(18), 8)
		if err != nil {
			t.Fatalf("parse adjacent complete MarkGlyphSet Coverage tables: %v", err)
		}
		if len(parsed.markGlyphSets) != 2 {
			t.Fatalf("mark glyph sets = %d, want 2", len(parsed.markGlyphSets))
		}
		if len(parsed.markGlyphSets[0]) != 1 || parsed.markGlyphSets[0][0] != 2 {
			t.Fatalf("first mark glyph set = %v, want [2]", parsed.markGlyphSets[0])
		}
		if len(parsed.markGlyphSets[1]) != 1 || parsed.markGlyphSets[1][0] != 5 {
			t.Fatalf("second mark glyph set = %v, want [5]", parsed.markGlyphSets[1])
		}
	})
}

// TestOpenTypeGDEFMarkGlyphSetsChildCannotBorrowFromFollowingGDEFChild verifies
// that the MarkGlyphSetsDef child itself is bounded by the next GDEF child.
func TestOpenTypeGDEFMarkGlyphSetsChildCannotBorrowFromFollowingGDEFChild(t *testing.T) {
	build := func(glyphClassOffset int) []byte {
		data := make([]byte, 36)
		binary.BigEndian.PutUint32(data[0:], 0x00010002)
		binary.BigEndian.PutUint16(data[4:], uint16(glyphClassOffset))
		binary.BigEndian.PutUint16(data[12:], 14)
		sets := data[14:]
		binary.BigEndian.PutUint16(sets[0:], 1) // MarkGlyphSetsDef format.
		binary.BigEndian.PutUint16(sets[2:], 1) // One mark glyph set.
		binary.BigEndian.PutUint32(sets[4:], 8)
		binary.BigEndian.PutUint16(sets[8:], 1) // Coverage format 1.
		binary.BigEndian.PutUint16(sets[10:], 1)
		binary.BigEndian.PutUint16(sets[12:], 2)
		classDef := data[glyphClassOffset:]
		binary.BigEndian.PutUint16(classDef[0:], 1) // ClassDef format 1.
		binary.BigEndian.PutUint16(classDef[2:], 0)
		binary.BigEndian.PutUint16(classDef[4:], 1)
		binary.BigEndian.PutUint16(classDef[6:], 1)
		return data
	}

	t.Run("reject_mark_glyph_sets_coverage_borrowing_from_next_child", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(27), 8); err == nil {
			t.Fatal("MarkGlyphSetsDef Coverage borrowed its final glyph byte from GlyphClassDef")
		}
	})

	t.Run("accept_exact_gdef_child_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(28), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent GDEF children: %v", err)
		}
		if len(parsed.markGlyphSets) != 1 || len(parsed.markGlyphSets[0]) != 1 || parsed.markGlyphSets[0][0] != 2 {
			t.Fatalf("mark glyph sets = %v, want [[2]]", parsed.markGlyphSets)
		}
		if len(parsed.glyphClasses) != 8 || parsed.glyphClasses[0] != 1 {
			t.Fatalf("glyph classes = %v, want 8 entries beginning with class 1", parsed.glyphClasses)
		}
	})
}

func TestOpenTypeGDEFClassDefinitionAcceptsExactSiblingAdjacency(t *testing.T) {
	build := func(markAttachOffset int) []byte {
		data := make([]byte, 26)
		binary.BigEndian.PutUint32(data, 0x00010000)
		binary.BigEndian.PutUint16(data[4:], 12) // GlyphClassDef.
		binary.BigEndian.PutUint16(data[10:], uint16(markAttachOffset))
		// GlyphClassDef format 1 occupies [12, 20): one glyph, class 1.
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 0)
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 1)
		// MarkAttachClassDef format 1 occupies [markAttachOffset, +6):
		// an empty class range is valid and does not consume GlyphClassDef bytes.
		binary.BigEndian.PutUint16(data[markAttachOffset:], 1)
		binary.BigEndian.PutUint16(data[markAttachOffset+2:], 0)
		binary.BigEndian.PutUint16(data[markAttachOffset+4:], 0)
		return data
	}

	t.Run("reject_one_byte_overlap", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(19), 8); err == nil {
			t.Fatal("GlyphClassDef borrowed its final class-value byte from MarkAttachClassDef")
		}
	})

	t.Run("accept_exact_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(20), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent GDEF ClassDef children: %v", err)
		}
		if len(parsed.glyphClasses) != 8 || parsed.glyphClasses[0] != 1 {
			t.Fatalf("glyph classes = %v, want 8 entries beginning with class 1", parsed.glyphClasses)
		}
		if len(parsed.markAttachClasses) != 8 || parsed.markAttachClasses[0] != 0 {
			t.Fatalf("mark attachment classes = %v, want 8 entries beginning with class 0", parsed.markAttachClasses)
		}
	})
}

func TestOpenTypeGDEFMarkGlyphSetsChildCannotBorrowFromFollowingItemVariationStore(t *testing.T) {
	build := func(storeOffset int) []byte {
		data := make([]byte, 44)
		binary.BigEndian.PutUint32(data[0:], 0x00010003)
		binary.BigEndian.PutUint16(data[12:], 18)                  // MarkGlyphSetsDef.
		binary.BigEndian.PutUint32(data[14:], uint32(storeOffset)) // ItemVariationStore.

		sets := data[18:]
		binary.BigEndian.PutUint16(sets[0:], 1) // MarkGlyphSetsDef format.
		binary.BigEndian.PutUint16(sets[2:], 1) // One mark glyph set.
		binary.BigEndian.PutUint32(sets[4:], 8) // Coverage offset.
		binary.BigEndian.PutUint16(sets[8:], 1) // Coverage format 1.
		binary.BigEndian.PutUint16(sets[10:], 1)
		binary.BigEndian.PutUint16(sets[12:], 2)

		store := data[storeOffset:]
		binary.BigEndian.PutUint16(store[0:], 1)  // ItemVariationStore format.
		binary.BigEndian.PutUint32(store[2:], 8)  // VariationRegionList offset.
		binary.BigEndian.PutUint16(store[6:], 0)  // No ItemVariationData subtables.
		binary.BigEndian.PutUint16(store[8:], 0)  // Zero variation axes.
		binary.BigEndian.PutUint16(store[10:], 0) // Zero variation regions.
		return data
	}

	t.Run("reject_mark_glyph_sets_coverage_borrowing_from_item_variation_store", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(31), 8); err == nil {
			t.Fatal("MarkGlyphSetsDef Coverage borrowed its final glyph byte from ItemVariationStore")
		}
	})

	t.Run("accept_exact_mark_glyph_sets_item_variation_store_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(32), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent MarkGlyphSetsDef and ItemVariationStore: %v", err)
		}
		if len(parsed.markGlyphSets) != 1 || len(parsed.markGlyphSets[0]) != 1 || parsed.markGlyphSets[0][0] != 2 {
			t.Fatalf("mark glyph sets = %v, want [[2]]", parsed.markGlyphSets)
		}
		if parsed.variationStore == nil || len(parsed.variationStore.Regions) != 0 || len(parsed.variationStore.Data) != 0 {
			t.Fatalf("ItemVariationStore = %#v, want a valid empty store", parsed.variationStore)
		}
	})
}

func TestOpenTypeGDEFMarkGlyphSetsOffsetDirectoryCannotBorrowFromFollowingGDEFChild(t *testing.T) {
	build := func(glyphClassOffset int) []byte {
		data := make([]byte, 40)
		binary.BigEndian.PutUint32(data[0:], 0x00010002)
		binary.BigEndian.PutUint16(data[4:], uint16(glyphClassOffset)) // GlyphClassDef.
		binary.BigEndian.PutUint16(data[12:], 14)                      // MarkGlyphSetsDef.

		sets := data[14:]
		binary.BigEndian.PutUint16(sets[0:], 1)  // MarkGlyphSetsDef format.
		binary.BigEndian.PutUint16(sets[2:], 2)  // Two mark glyph sets; 12-byte directory.
		binary.BigEndian.PutUint32(sets[4:], 12) // First empty Coverage.
		binary.BigEndian.PutUint32(sets[8:], 16) // Second empty Coverage.
		for _, offset := range []int{12, 16} {
			binary.BigEndian.PutUint16(sets[offset:], 1) // Coverage format 1.
			binary.BigEndian.PutUint16(sets[offset+2:], 0)
		}

		// GlyphClassDef format 1 with an empty range is a valid following child.
		binary.BigEndian.PutUint16(data[glyphClassOffset:], 1)
		binary.BigEndian.PutUint16(data[glyphClassOffset+2:], 0)
		binary.BigEndian.PutUint16(data[glyphClassOffset+4:], 0)
		return data
	}

	t.Run("reject_offset_directory_truncated_by_one_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(25), 8); err == nil {
			t.Fatal("MarkGlyphSetsDef offset directory borrowed its final byte from GlyphClassDef")
		}
	})

	t.Run("accept_exact_child_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(34), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent MarkGlyphSetsDef and GlyphClassDef: %v", err)
		}
		if len(parsed.markGlyphSets) != 2 || len(parsed.markGlyphSets[0]) != 0 || len(parsed.markGlyphSets[1]) != 0 {
			t.Fatalf("mark glyph sets = %v, want two empty sets", parsed.markGlyphSets)
		}
		if len(parsed.glyphClasses) != 8 {
			t.Fatalf("glyph classes length = %d, want 8", len(parsed.glyphClasses))
		}
	})
}

func TestOpenTypeGDEFMarkGlyphSetFormat2CoverageCannotBorrowFromFollowingSet(t *testing.T) {
	build := func(secondCoverageOffset int) []byte {
		data := make([]byte, 40)
		binary.BigEndian.PutUint32(data[0:], 0x00010002)
		binary.BigEndian.PutUint16(data[12:], 14) // MarkGlyphSetsDef.

		sets := data[14:]
		binary.BigEndian.PutUint16(sets[0:], 1)  // MarkGlyphSetsDef format.
		binary.BigEndian.PutUint16(sets[2:], 2)  // Two mark glyph sets.
		binary.BigEndian.PutUint32(sets[4:], 12) // First Coverage: format 2.
		binary.BigEndian.PutUint32(sets[8:], uint32(secondCoverageOffset))

		first := sets[12:]
		binary.BigEndian.PutUint16(first[0:], 2) // Coverage format 2.
		binary.BigEndian.PutUint16(first[2:], 1) // One range record.
		binary.BigEndian.PutUint16(first[4:], 2) // Start glyph.
		binary.BigEndian.PutUint16(first[6:], 2) // End glyph.
		binary.BigEndian.PutUint16(first[8:], 0) // Start coverage index.

		second := sets[secondCoverageOffset:]
		binary.BigEndian.PutUint16(second[0:], 1) // Empty Coverage format 1.
		binary.BigEndian.PutUint16(second[2:], 0)
		return data
	}

	t.Run("reject_format2_range_record_truncated_by_next_set", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(21), 8); err == nil {
			t.Fatal("format 2 Coverage borrowed its final range-record byte from the next MarkGlyphSet")
		}
	})

	t.Run("accept_exact_format2_coverage_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(22), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent format 2 and empty Coverage sets: %v", err)
		}
		if len(parsed.markGlyphSets) != 2 || len(parsed.markGlyphSets[0]) != 1 || parsed.markGlyphSets[0][0] != 2 || len(parsed.markGlyphSets[1]) != 0 {
			t.Fatalf("mark glyph sets = %v, want [[2] []]", parsed.markGlyphSets)
		}
	})
}

func TestOpenTypeGDEFMarkGlyphSetFormat2HeaderCannotBorrowFromFollowingSet(t *testing.T) {
	build := func(secondCoverageOffset int) []byte {
		data := make([]byte, 36)
		binary.BigEndian.PutUint32(data[0:], 0x00010002)
		binary.BigEndian.PutUint16(data[12:], 14) // MarkGlyphSetsDef.

		sets := data[14:]
		binary.BigEndian.PutUint16(sets[0:], 1)  // MarkGlyphSetsDef format.
		binary.BigEndian.PutUint16(sets[2:], 2)  // Two mark glyph sets.
		binary.BigEndian.PutUint32(sets[4:], 12) // First Coverage: format 2.
		binary.BigEndian.PutUint32(sets[8:], uint32(secondCoverageOffset))

		first := sets[12:]
		binary.BigEndian.PutUint16(first[0:], 2) // Coverage format 2.
		binary.BigEndian.PutUint16(first[2:], 0) // No range records.

		second := sets[secondCoverageOffset:]
		binary.BigEndian.PutUint16(second[0:], 1) // Empty Coverage format 1.
		binary.BigEndian.PutUint16(second[2:], 0)
		return data
	}

	t.Run("reject_range_count_truncated_by_next_set", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(15), 8); err == nil {
			t.Fatal("format 2 Coverage borrowed its final range-count byte from the next MarkGlyphSet")
		}
	})

	t.Run("accept_exact_format2_header_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(16), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent empty format 2 and format 1 Coverage sets: %v", err)
		}
		if len(parsed.markGlyphSets) != 2 || len(parsed.markGlyphSets[0]) != 0 || len(parsed.markGlyphSets[1]) != 0 {
			t.Fatalf("mark glyph sets = %v, want two empty sets", parsed.markGlyphSets)
		}
	})
}

func TestOpenTypeGDEFMarkGlyphSetFormat1HeaderCannotBorrowFromFollowingSet(t *testing.T) {
	build := func(secondCoverageOffset int) []byte {
		data := make([]byte, 36)
		binary.BigEndian.PutUint32(data[0:], 0x00010002)
		binary.BigEndian.PutUint16(data[12:], 14) // MarkGlyphSetsDef.

		sets := data[14:]
		binary.BigEndian.PutUint16(sets[0:], 1)  // MarkGlyphSetsDef format.
		binary.BigEndian.PutUint16(sets[2:], 2)  // Two mark glyph sets.
		binary.BigEndian.PutUint32(sets[4:], 12) // First Coverage: format 1.
		binary.BigEndian.PutUint32(sets[8:], uint32(secondCoverageOffset))

		first := sets[12:]
		binary.BigEndian.PutUint16(first[0:], 1) // Coverage format 1.
		binary.BigEndian.PutUint16(first[2:], 0) // No glyph IDs.

		second := sets[secondCoverageOffset:]
		binary.BigEndian.PutUint16(second[0:], 1) // Empty Coverage format 1.
		binary.BigEndian.PutUint16(second[2:], 0)
		return data
	}

	t.Run("reject_glyph_count_truncated_by_next_set", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(15), 8); err == nil {
			t.Fatal("format 1 Coverage borrowed its final glyph-count byte from the next MarkGlyphSet")
		}
	})

	t.Run("accept_exact_format1_header_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(16), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent empty format 1 Coverage sets: %v", err)
		}
		if len(parsed.markGlyphSets) != 2 || len(parsed.markGlyphSets[0]) != 0 || len(parsed.markGlyphSets[1]) != 0 {
			t.Fatalf("mark glyph sets = %v, want two empty sets", parsed.markGlyphSets)
		}
	})
}

func TestOpenTypeGDEFMarkGlyphSetFormat1GlyphArrayCannotBorrowFromFollowingSet(t *testing.T) {
	build := func(secondCoverageOffset int) []byte {
		data := make([]byte, 40)
		binary.BigEndian.PutUint32(data[0:], 0x00010002)
		binary.BigEndian.PutUint16(data[12:], 14) // MarkGlyphSetsDef.

		sets := data[14:]
		binary.BigEndian.PutUint16(sets[0:], 1)  // MarkGlyphSetsDef format.
		binary.BigEndian.PutUint16(sets[2:], 2)  // Two mark glyph sets.
		binary.BigEndian.PutUint32(sets[4:], 12) // First Coverage: format 1.
		binary.BigEndian.PutUint32(sets[8:], uint32(secondCoverageOffset))

		first := sets[12:]
		binary.BigEndian.PutUint16(first[0:], 1) // Coverage format 1.
		binary.BigEndian.PutUint16(first[2:], 2) // Two glyph IDs.
		binary.BigEndian.PutUint16(first[4:], 2)
		binary.BigEndian.PutUint16(first[6:], 5)

		second := sets[secondCoverageOffset:]
		binary.BigEndian.PutUint16(second[0:], 1) // Empty Coverage format 1.
		binary.BigEndian.PutUint16(second[2:], 0)
		return data
	}

	t.Run("reject_final_glyph_id_truncated_by_next_set", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(19), 8); err == nil {
			t.Fatal("format 1 Coverage borrowed its final glyph-ID byte from the next MarkGlyphSet")
		}
	})

	t.Run("accept_exact_format1_glyph_array_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(20), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent format 1 Coverage glyph array: %v", err)
		}
		if len(parsed.markGlyphSets) != 2 || !reflect.DeepEqual(parsed.markGlyphSets[0], []uint16{2, 5}) || len(parsed.markGlyphSets[1]) != 0 {
			t.Fatalf("mark glyph sets = %v, want [[2 5] []]", parsed.markGlyphSets)
		}
	})
}

func TestOpenTypeGDEFMarkGlyphSetFormat2MultipleRangeRecordsCannotBorrowFromFollowingSet(t *testing.T) {
	build := func(secondCoverageOffset int) []byte {
		data := make([]byte, 48)
		binary.BigEndian.PutUint32(data[0:], 0x00010002)
		binary.BigEndian.PutUint16(data[12:], 14) // MarkGlyphSetsDef.

		sets := data[14:]
		binary.BigEndian.PutUint16(sets[0:], 1)  // MarkGlyphSetsDef format.
		binary.BigEndian.PutUint16(sets[2:], 2)  // Two mark glyph sets.
		binary.BigEndian.PutUint32(sets[4:], 12) // First Coverage: format 2.
		binary.BigEndian.PutUint32(sets[8:], uint32(secondCoverageOffset))

		first := sets[12:]
		binary.BigEndian.PutUint16(first[0:], 2)  // Coverage format 2.
		binary.BigEndian.PutUint16(first[2:], 2)  // Two range records.
		binary.BigEndian.PutUint16(first[4:], 2)  // First range start.
		binary.BigEndian.PutUint16(first[6:], 2)  // First range end.
		binary.BigEndian.PutUint16(first[8:], 0)  // First coverage index.
		binary.BigEndian.PutUint16(first[10:], 5) // Second range start.
		binary.BigEndian.PutUint16(first[12:], 5) // Second range end.
		binary.BigEndian.PutUint16(first[14:], 1) // Second coverage index.

		second := sets[secondCoverageOffset:]
		binary.BigEndian.PutUint16(second[0:], 1) // Empty Coverage format 1.
		binary.BigEndian.PutUint16(second[2:], 0)
		return data
	}

	t.Run("reject_final_range_record_truncated_by_next_set", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(27), 8); err == nil {
			t.Fatal("format 2 Coverage borrowed its final range-record byte from the next MarkGlyphSet")
		}
	})

	t.Run("accept_exact_multiple_range_record_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(28), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent two-record format 2 Coverage: %v", err)
		}
		if len(parsed.markGlyphSets) != 2 || !reflect.DeepEqual(parsed.markGlyphSets[0], []uint16{2, 5}) || len(parsed.markGlyphSets[1]) != 0 {
			t.Fatalf("mark glyph sets = %v, want [[2 5] []]", parsed.markGlyphSets)
		}
	})
}

// TestOpenTypeGDEFClassDefinitionFormat2RecordsCannotBorrowFromSibling
// verifies that a GDEF GlyphClassDef format 2 range record is bounded by the
// following MarkAttachClassDef child, including its final class-value byte.
func TestOpenTypeGDEFClassDefinitionFormat2RecordsCannotBorrowFromSibling(t *testing.T) {
	build := func(markAttachOffset int) []byte {
		data := make([]byte, 32)
		binary.BigEndian.PutUint32(data, 0x00010000)
		binary.BigEndian.PutUint16(data[4:], 12) // GlyphClassDef.
		binary.BigEndian.PutUint16(data[10:], uint16(markAttachOffset))

		// GlyphClassDef format 2 occupies [12, 22): one range record
		// assigning glyph 1 to class 1.
		binary.BigEndian.PutUint16(data[12:], 2)
		binary.BigEndian.PutUint16(data[14:], 1)
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 1)
		binary.BigEndian.PutUint16(data[20:], 1)

		// MarkAttachClassDef format 1 with an empty range is a valid sibling.
		binary.BigEndian.PutUint16(data[markAttachOffset:], 1)
		binary.BigEndian.PutUint16(data[markAttachOffset+2:], 0)
		binary.BigEndian.PutUint16(data[markAttachOffset+4:], 0)
		return data
	}

	t.Run("reject_sibling_overlapping_final_range_class_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(21), 8); err == nil {
			t.Fatal("GlyphClassDef format 2 borrowed its final class-value byte from MarkAttachClassDef")
		}
	})

	t.Run("accept_exact_format2_record_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(22), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent GDEF ClassDef format 2 children: %v", err)
		}
		if len(parsed.glyphClasses) != 8 || parsed.glyphClasses[1] != 1 {
			t.Fatalf("glyph classes = %v, want glyph 1 in class 1", parsed.glyphClasses)
		}
		if len(parsed.markAttachClasses) != 8 || parsed.markAttachClasses[0] != 0 {
			t.Fatalf("mark attachment classes = %v, want 8 zero-valued entries", parsed.markAttachClasses)
		}
	})
}

// TestOpenTypeGDEFMarkAttachClassDefinitionFormat2RecordsCannotBorrowFromItemVariationStore
// verifies that MarkAttachClassDef format 2 range records cannot extend into
// the following GDEF 1.3 ItemVariationStore child.
func TestOpenTypeGDEFMarkAttachClassDefinitionFormat2RecordsCannotBorrowFromItemVariationStore(t *testing.T) {
	build := func(itemVariationStoreOffset int) []byte {
		data := make([]byte, 40)
		binary.BigEndian.PutUint32(data[0:], 0x00010003)
		binary.BigEndian.PutUint16(data[10:], 18) // MarkAttachClassDef.
		binary.BigEndian.PutUint32(data[14:], uint32(itemVariationStoreOffset))

		// MarkAttachClassDef format 2 occupies [18, 28): one range record
		// assigning glyph 3 to attachment class 1.
		binary.BigEndian.PutUint16(data[18:], 2)
		binary.BigEndian.PutUint16(data[20:], 1)
		binary.BigEndian.PutUint16(data[22:], 3)
		binary.BigEndian.PutUint16(data[24:], 3)
		binary.BigEndian.PutUint16(data[26:], 1)

		// A valid empty ItemVariationStore: format 1, an empty
		// VariationRegionList at offset 8, and no ItemVariationData tables.
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset:], 1)
		binary.BigEndian.PutUint32(data[itemVariationStoreOffset+2:], 8)
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+6:], 0)
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+8:], 0)  // axisCount
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+10:], 0) // regionCount
		return data
	}

	t.Run("reject_sibling_overlapping_final_class_value_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(27), 8); err == nil {
			t.Fatal("MarkAttachClassDef format 2 borrowed its final class-value byte from ItemVariationStore")
		}
	})

	t.Run("accept_exact_format2_record_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(28), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent MarkAttachClassDef and ItemVariationStore: %v", err)
		}
		if len(parsed.markAttachClasses) != 8 || parsed.markAttachClasses[3] != 1 {
			t.Fatalf("mark attachment classes = %v, want glyph 3 in class 1", parsed.markAttachClasses)
		}
		if parsed.variationStore == nil || len(parsed.variationStore.Regions) != 0 || len(parsed.variationStore.Data) != 0 {
			t.Fatalf("variation store = %#v, want a valid empty store", parsed.variationStore)
		}
	})
}

// TestOpenTypeGDEFMarkAttachClassDefinitionFormat1GlyphArrayCannotBorrowFromItemVariationStore
// verifies that the format 1 class-value array is bounded by the following
// GDEF 1.3 ItemVariationStore child.
func TestOpenTypeGDEFMarkAttachClassDefinitionFormat1GlyphArrayCannotBorrowFromItemVariationStore(t *testing.T) {
	build := func(itemVariationStoreOffset int) []byte {
		data := make([]byte, 40)
		binary.BigEndian.PutUint32(data[0:], 0x00010003)
		binary.BigEndian.PutUint16(data[10:], 18) // MarkAttachClassDef.
		binary.BigEndian.PutUint32(data[14:], uint32(itemVariationStoreOffset))

		// Format 1 occupies [18, 26): start glyph 3, one class value.
		binary.BigEndian.PutUint16(data[18:], 1)
		binary.BigEndian.PutUint16(data[20:], 3)
		binary.BigEndian.PutUint16(data[22:], 1)
		binary.BigEndian.PutUint16(data[24:], 1)

		// A valid empty ItemVariationStore.
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset:], 1)
		binary.BigEndian.PutUint32(data[itemVariationStoreOffset+2:], 8)
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+6:], 0)
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+8:], 0)
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+10:], 0)
		return data
	}

	t.Run("reject_sibling_overlapping_final_class_value_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(25), 8); err == nil {
			t.Fatal("MarkAttachClassDef format 1 borrowed its final class-value byte from ItemVariationStore")
		}
	})

	t.Run("accept_exact_format1_array_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(26), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent MarkAttachClassDef and ItemVariationStore: %v", err)
		}
		if len(parsed.markAttachClasses) != 8 || parsed.markAttachClasses[3] != 1 {
			t.Fatalf("mark attachment classes = %v, want glyph 3 in class 1", parsed.markAttachClasses)
		}
		if parsed.variationStore == nil || len(parsed.variationStore.Regions) != 0 || len(parsed.variationStore.Data) != 0 {
			t.Fatalf("variation store = %#v, want a valid empty store", parsed.variationStore)
		}
	})
}

// TestOpenTypeGDEFMarkAttachClassDefinitionFormat1HeaderCannotBorrowFromItemVariationStore
// verifies that the format 1 startGlyph/glyphCount header is bounded by the
// following GDEF 1.3 ItemVariationStore child.
func TestOpenTypeGDEFMarkAttachClassDefinitionFormat1HeaderCannotBorrowFromItemVariationStore(t *testing.T) {
	build := func(itemVariationStoreOffset int) []byte {
		data := make([]byte, 40)
		binary.BigEndian.PutUint32(data[0:], 0x00010003)
		binary.BigEndian.PutUint16(data[10:], 18) // MarkAttachClassDef.
		binary.BigEndian.PutUint32(data[14:], uint32(itemVariationStoreOffset))

		// A zero-count Format 1 ClassDef consists of its six-byte header only.
		// This isolates the header boundary from any following class-value array.
		binary.BigEndian.PutUint16(data[18:], 1)
		binary.BigEndian.PutUint16(data[20:], 3)
		binary.BigEndian.PutUint16(data[22:], 0)

		// A valid empty ItemVariationStore.
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset:], 1)
		binary.BigEndian.PutUint32(data[itemVariationStoreOffset+2:], 8)
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+6:], 0)
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+8:], 0)
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+10:], 0)
		return data
	}

	t.Run("reject_sibling_overlapping_glyph_count_header_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(23), 8); err == nil {
			t.Fatal("MarkAttachClassDef format 1 borrowed its glyphCount header byte from ItemVariationStore")
		}
	})

	t.Run("accept_exact_format1_header_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(24), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent MarkAttachClassDef and ItemVariationStore: %v", err)
		}
		if len(parsed.markAttachClasses) != 8 {
			t.Fatalf("mark attachment classes length = %d, want 8", len(parsed.markAttachClasses))
		}
		for glyph, class := range parsed.markAttachClasses {
			if class != 0 {
				t.Fatalf("mark attachment class for glyph %d = %d, want zero-count ClassDef default", glyph, class)
			}
		}
		if parsed.variationStore == nil || len(parsed.variationStore.Regions) != 0 || len(parsed.variationStore.Data) != 0 {
			t.Fatalf("variation store = %#v, want a valid empty store", parsed.variationStore)
		}
	})
}

// TestOpenTypeGDEFClassDefinitionFormat1GlyphArrayCannotBorrowFromSibling
// verifies that a GlyphClassDef format 1 class-value array is bounded by the
// following MarkAttachClassDef child.
func TestOpenTypeGDEFClassDefinitionFormat1GlyphArrayCannotBorrowFromSibling(t *testing.T) {
	build := func(markAttachOffset int) []byte {
		data := make([]byte, 32)
		binary.BigEndian.PutUint32(data, 0x00010000)
		binary.BigEndian.PutUint16(data[4:], 12) // GlyphClassDef.
		binary.BigEndian.PutUint16(data[10:], uint16(markAttachOffset))

		// GlyphClassDef format 1 occupies [12, 20): start glyph 1,
		// one class value assigning that glyph to class 1.
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 1)
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 1)

		// MarkAttachClassDef format 1 with an empty range is a valid sibling.
		binary.BigEndian.PutUint16(data[markAttachOffset:], 1)
		binary.BigEndian.PutUint16(data[markAttachOffset+2:], 0)
		binary.BigEndian.PutUint16(data[markAttachOffset+4:], 0)
		return data
	}

	t.Run("reject_sibling_overlapping_final_class_value_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(19), 8); err == nil {
			t.Fatal("GlyphClassDef format 1 borrowed its final class-value byte from MarkAttachClassDef")
		}
	})

	t.Run("accept_exact_format1_array_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(20), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent GlyphClassDef format 1 and MarkAttachClassDef: %v", err)
		}
		if len(parsed.glyphClasses) != 8 || parsed.glyphClasses[1] != 1 {
			t.Fatalf("glyph classes = %v, want glyph 1 in class 1", parsed.glyphClasses)
		}
		if len(parsed.markAttachClasses) != 8 {
			t.Fatalf("mark attachment classes length = %d, want 8", len(parsed.markAttachClasses))
		}
		for glyph, class := range parsed.markAttachClasses {
			if class != 0 {
				t.Fatalf("mark attachment class for glyph %d = %d, want default class 0", glyph, class)
			}
		}
	})
}

func TestOpenTypeGDEFClassDefinitionFormat1HeaderCannotBorrowFromSibling(t *testing.T) {
	build := func(markAttachOffset int) []byte {
		data := make([]byte, 24)
		binary.BigEndian.PutUint32(data, 0x00010000)
		binary.BigEndian.PutUint16(data[4:], 12) // GlyphClassDef.
		binary.BigEndian.PutUint16(data[10:], uint16(markAttachOffset))

		// A zero-count format 1 ClassDef consists of its six-byte header.
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 0)
		binary.BigEndian.PutUint16(data[16:], 0)

		// MarkAttachClassDef format 1 with an empty range is a valid sibling.
		binary.BigEndian.PutUint16(data[markAttachOffset:], 1)
		binary.BigEndian.PutUint16(data[markAttachOffset+2:], 0)
		binary.BigEndian.PutUint16(data[markAttachOffset+4:], 0)
		return data
	}

	t.Run("reject_sibling_overlapping_final_glyph_count_header_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(17), 8); err == nil {
			t.Fatal("GlyphClassDef format 1 borrowed its final glyph-count header byte from MarkAttachClassDef")
		}
	})

	t.Run("accept_exact_format1_header_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(18), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent GlyphClassDef format 1 header and MarkAttachClassDef: %v", err)
		}
		if len(parsed.glyphClasses) != 8 {
			t.Fatalf("glyph classes length = %d, want 8", len(parsed.glyphClasses))
		}
		for glyph, class := range parsed.glyphClasses {
			if class != 0 {
				t.Fatalf("glyph class for glyph %d = %d, want default class 0", glyph, class)
			}
		}
		if len(parsed.markAttachClasses) != 8 {
			t.Fatalf("mark attachment classes length = %d, want 8", len(parsed.markAttachClasses))
		}
		for glyph, class := range parsed.markAttachClasses {
			if class != 0 {
				t.Fatalf("mark attachment class for glyph %d = %d, want default class 0", glyph, class)
			}
		}
	})
}

func TestOpenTypeGDEFClassDefinitionFormat2HeaderCannotBorrowFromSibling(t *testing.T) {
	build := func(markAttachOffset int) []byte {
		data := make([]byte, 24)
		binary.BigEndian.PutUint32(data, 0x00010000)
		binary.BigEndian.PutUint16(data[4:], 12) // GlyphClassDef.
		binary.BigEndian.PutUint16(data[10:], uint16(markAttachOffset))

		// A zero-record format 2 ClassDef consists of its four-byte header.
		binary.BigEndian.PutUint16(data[12:], 2)
		binary.BigEndian.PutUint16(data[14:], 0)

		// MarkAttachClassDef format 1 with an empty range is a valid sibling.
		binary.BigEndian.PutUint16(data[markAttachOffset:], 1)
		binary.BigEndian.PutUint16(data[markAttachOffset+2:], 0)
		binary.BigEndian.PutUint16(data[markAttachOffset+4:], 0)
		return data
	}

	t.Run("reject_sibling_overlapping_final_range_count_header_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(15), 8); err == nil {
			t.Fatal("GlyphClassDef format 2 borrowed its final range-count header byte from MarkAttachClassDef")
		}
	})

	t.Run("accept_exact_format2_header_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(16), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent GlyphClassDef format 2 header and MarkAttachClassDef: %v", err)
		}
		if len(parsed.glyphClasses) != 8 {
			t.Fatalf("glyph classes length = %d, want 8", len(parsed.glyphClasses))
		}
		for glyph, class := range parsed.glyphClasses {
			if class != 0 {
				t.Fatalf("glyph class for glyph %d = %d, want default class 0", glyph, class)
			}
		}
		if len(parsed.markAttachClasses) != 8 {
			t.Fatalf("mark attachment classes length = %d, want 8", len(parsed.markAttachClasses))
		}
		for glyph, class := range parsed.markAttachClasses {
			if class != 0 {
				t.Fatalf("mark attachment class for glyph %d = %d, want default class 0", glyph, class)
			}
		}
	})
}

// TestOpenTypeGDEFMarkAttachClassDefinitionFormat2HeaderCannotBorrowFromItemVariationStore
// verifies that the format 2 MarkAttachClassDef header is bounded by the
// following GDEF 1.3 ItemVariationStore child.
func TestOpenTypeGDEFMarkAttachClassDefinitionFormat2HeaderCannotBorrowFromItemVariationStore(t *testing.T) {
	build := func(itemVariationStoreOffset int) []byte {
		data := make([]byte, 40)
		binary.BigEndian.PutUint32(data[0:], 0x00010003)
		binary.BigEndian.PutUint16(data[10:], 18) // MarkAttachClassDef.
		binary.BigEndian.PutUint32(data[14:], uint32(itemVariationStoreOffset))

		// A zero-range format 2 ClassDef consists of its four-byte header.
		binary.BigEndian.PutUint16(data[18:], 2)
		binary.BigEndian.PutUint16(data[20:], 0)

		// A valid empty ItemVariationStore follows the ClassDef.
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset:], 1)
		binary.BigEndian.PutUint32(data[itemVariationStoreOffset+2:], 8)
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+6:], 0)
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+8:], 0)  // axisCount
		binary.BigEndian.PutUint16(data[itemVariationStoreOffset+10:], 0) // regionCount
		return data
	}

	t.Run("reject_sibling_overlapping_final_range_count_header_byte", func(t *testing.T) {
		if _, err := parseOpenTypeGDEF(build(21), 8); err == nil {
			t.Fatal("MarkAttachClassDef format 2 borrowed its final range-count header byte from ItemVariationStore")
		}
	})

	t.Run("accept_exact_format2_header_adjacency", func(t *testing.T) {
		parsed, err := parseOpenTypeGDEF(build(22), 8)
		if err != nil {
			t.Fatalf("parse exactly adjacent MarkAttachClassDef format 2 header and ItemVariationStore: %v", err)
		}
		if len(parsed.markAttachClasses) != 8 {
			t.Fatalf("mark attachment classes length = %d, want 8", len(parsed.markAttachClasses))
		}
		for glyph, class := range parsed.markAttachClasses {
			if class != 0 {
				t.Fatalf("mark attachment class for glyph %d = %d, want default class 0", glyph, class)
			}
		}
		if parsed.variationStore == nil || len(parsed.variationStore.Regions) != 0 || len(parsed.variationStore.Data) != 0 {
			t.Fatalf("variation store = %#v, want a valid empty store", parsed.variationStore)
		}
	})
}

// TestOpenTypeGDEFTypedTopLevelChildrenCannotAlias verifies that distinct
// typed GDEF child offsets cannot alias the same byte range.
func TestOpenTypeGDEFTypedTopLevelChildrenCannotAlias(t *testing.T) {
	for _, tc := range []struct {
		name    string
		version uint32
		fields  []int
	}{
		{name: "GlyphClassDef_and_MarkAttachClassDef", version: 0x00010000, fields: []int{4, 10}},
		{name: "GlyphClassDef_and_MarkGlyphSetsDef", version: 0x00010002, fields: []int{4, 12}},
		{name: "MarkAttachClassDef_and_MarkGlyphSetsDef", version: 0x00010002, fields: []int{10, 12}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := make([]byte, 24)
			binary.BigEndian.PutUint32(data, tc.version)
			for _, field := range tc.fields {
				binary.BigEndian.PutUint16(data[field:], 16)
			}
			if _, err := parseOpenTypeGDEF(data, 8); err == nil ||
				!strings.Contains(err.Error(), "duplicate GDEF child table offset") {
				t.Fatalf("aliased typed GDEF child offsets error = %v, want duplicate-offset rejection", err)
			}
		})
	}
}

// TestOpenTypeGDEFOpaqueAndTypedTopLevelChildrenCannotAlias verifies that
// opaque attachment/caret list offsets cannot alias typed GDEF child tables.
func TestOpenTypeGDEFOpaqueAndTypedTopLevelChildrenCannotAlias(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fields []int
	}{
		{name: "GlyphClassDef_and_AttachList", fields: []int{4, 6}},
		{name: "LigCaretList_and_MarkGlyphSetsDef", fields: []int{8, 12}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := make([]byte, 24)
			binary.BigEndian.PutUint32(data, 0x00010002)
			for _, field := range tc.fields {
				binary.BigEndian.PutUint16(data[field:], 16)
			}
			if _, err := parseOpenTypeGDEF(data, 8); err == nil ||
				!strings.Contains(err.Error(), "duplicate GDEF child table offset") {
				t.Fatalf("aliased opaque/typed GDEF child offsets error = %v, want duplicate-offset rejection", err)
			}
		})
	}
}

// TestOpenTypeGDEFOtherTopLevelChildrenCannotAlias covers remaining pairs
// of GDEF top-level child offsets not exercised by the focused alias tests.
func TestOpenTypeGDEFOtherTopLevelChildrenCannotAlias(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fields []int
	}{
		{name: "GlyphClassDef_and_LigCaretList", fields: []int{4, 8}},
		{name: "AttachList_and_LigCaretList", fields: []int{6, 8}},
		{name: "AttachList_and_MarkAttachClassDef", fields: []int{6, 10}},
		{name: "AttachList_and_MarkGlyphSetsDef", fields: []int{6, 12}},
		{name: "LigCaretList_and_MarkAttachClassDef", fields: []int{8, 10}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := make([]byte, 24)
			binary.BigEndian.PutUint32(data, 0x00010002)
			for _, field := range tc.fields {
				binary.BigEndian.PutUint16(data[field:], 16)
			}
			if _, err := parseOpenTypeGDEF(data, 8); err == nil ||
				!strings.Contains(err.Error(), "duplicate GDEF child table offset") {
				t.Fatalf("aliased GDEF child offsets error = %v, want duplicate-offset rejection", err)
			}
		})
	}
}

// TestOpenTypeGDEFOpaqueChildrenCannotBorrowHeadersFromFollowingSiblings
// verifies that each opaque top-level child retains its complete four-byte
// header before the next GDEF child begins.
func TestOpenTypeGDEFOpaqueChildrenCannotBorrowHeadersFromFollowingSiblings(t *testing.T) {
	t.Run("AttachList_before_LigCaretList", func(t *testing.T) {
		build := func(ligCaretOffset int) []byte {
			data := make([]byte, 22)
			binary.BigEndian.PutUint32(data, 0x00010002)
			binary.BigEndian.PutUint16(data[6:], 14) // AttachList.
			binary.BigEndian.PutUint16(data[8:], uint16(ligCaretOffset))
			return data
		}

		if _, err := validateOpenTypeGDEFOpaqueOffsetDirectoryLength(build(17)[14:17], "AttachList"); err == nil ||
			!strings.Contains(err.Error(), "truncated GDEF AttachList header") {
			t.Fatalf("overlapped AttachList header error = %v, want truncated-header rejection", err)
		}

		if _, err := validateOpenTypeGDEFOpaqueOffsetDirectoryLength(build(18)[14:18], "AttachList"); err != nil {
			t.Fatalf("validate AttachList with exact four-byte sibling adjacency: %v", err)
		}
	})

	t.Run("LigCaretList_before_MarkAttachClassDef", func(t *testing.T) {
		build := func(markAttachOffset int) []byte {
			data := make([]byte, 22)
			binary.BigEndian.PutUint32(data, 0x00010000)
			binary.BigEndian.PutUint16(data[8:], 12) // LigCaretList.
			binary.BigEndian.PutUint16(data[10:], uint16(markAttachOffset))
			return data
		}

		if _, err := validateOpenTypeGDEFOpaqueOffsetDirectoryLength(build(15)[12:15], "LigCaretList"); err == nil ||
			!strings.Contains(err.Error(), "truncated GDEF LigCaretList header") {
			t.Fatalf("overlapped LigCaretList header error = %v, want truncated-header rejection", err)
		}

		if _, err := validateOpenTypeGDEFOpaqueOffsetDirectoryLength(build(16)[12:16], "LigCaretList"); err != nil {
			t.Fatalf("validate LigCaretList with exact four-byte sibling adjacency: %v", err)
		}
	})
}

// TestOpenTypeGDEFOpaqueChildOffsetDirectoriesCannotBorrowFromSiblings
// verifies that AttachList and LigCaretList offset directories fit wholly
// inside their bounded top-level child regions.
func TestOpenTypeGDEFOpaqueChildOffsetDirectoriesCannotBorrowFromSiblings(t *testing.T) {
	t.Run("AttachList_directory_before_LigCaretList", func(t *testing.T) {
		build := func(ligCaretOffset int) []byte {
			data := make([]byte, 24)
			binary.BigEndian.PutUint32(data, 0x00010002)
			binary.BigEndian.PutUint16(data[6:], 14) // AttachList.
			binary.BigEndian.PutUint16(data[8:], uint16(ligCaretOffset))
			binary.BigEndian.PutUint16(data[16:], 1) // glyphCount.
			binary.BigEndian.PutUint16(data[18:], 6) // AttachPoint offset.
			return data
		}

		if _, err := parseOpenTypeGDEF(build(19), 8); err == nil ||
			!strings.Contains(err.Error(), "truncated GDEF AttachList offset array") {
			t.Fatalf("overlapped AttachList offset directory error = %v, want bounded-directory rejection", err)
		}

		if _, err := validateOpenTypeGDEFOpaqueOffsetDirectoryLength(build(20)[14:], "AttachList"); err != nil {
			t.Fatalf("validate AttachList exact offset-directory adjacency: %v", err)
		}
	})

	t.Run("LigCaretList_directory_before_MarkAttachClassDef", func(t *testing.T) {
		build := func(markAttachOffset int) []byte {
			data := make([]byte, 24)
			binary.BigEndian.PutUint32(data, 0x00010000)
			binary.BigEndian.PutUint16(data[8:], 12) // LigCaretList.
			binary.BigEndian.PutUint16(data[10:], uint16(markAttachOffset))
			binary.BigEndian.PutUint16(data[14:], 1) // ligGlyphCount.
			binary.BigEndian.PutUint16(data[16:], 6) // LigGlyph offset.
			// MarkAttachClassDef format 1 with zero glyphs.
			binary.BigEndian.PutUint16(data[markAttachOffset:], 1)
			binary.BigEndian.PutUint16(data[markAttachOffset+2:], 0)
			binary.BigEndian.PutUint16(data[markAttachOffset+4:], 0)
			return data
		}

		if _, err := parseOpenTypeGDEF(build(17), 8); err == nil ||
			!strings.Contains(err.Error(), "truncated GDEF LigCaretList offset array") {
			t.Fatalf("overlapped LigCaretList offset directory error = %v, want bounded-directory rejection", err)
		}

		if _, err := validateOpenTypeGDEFOpaqueOffsetDirectoryLength(build(18)[12:], "LigCaretList"); err != nil {
			t.Fatalf("validate LigCaretList exact offset-directory adjacency: %v", err)
		}
	})
}

// TestOpenTypeGDEFOpaqueChildOffsetsStayInsideTheirSiblingRegions verifies
// that AttachList and LigCaretList child offsets cannot point into their own
// headers/directories or beyond the next GDEF sibling.
func TestOpenTypeGDEFOpaqueChildOffsetsStayInsideTheirSiblingRegions(t *testing.T) {
	tests := []struct {
		name                string
		childName           string
		build               func(coverageOffset, childOffset int) []byte
		validCoverageOffset int
		validChildOffset    int
		coverageError       string
		childError          string
	}{
		{
			name:      "AttachList",
			childName: "AttachList",
			build: func(coverageOffset, childOffset int) []byte {
				data := make([]byte, 30)
				binary.BigEndian.PutUint32(data, 0x00010000)
				binary.BigEndian.PutUint16(data[6:], 12)
				binary.BigEndian.PutUint16(data[10:], 24)
				binary.BigEndian.PutUint16(data[12:], uint16(coverageOffset))
				binary.BigEndian.PutUint16(data[14:], 1)
				binary.BigEndian.PutUint16(data[16:], uint16(childOffset))
				binary.BigEndian.PutUint16(data[18:], 1)
				binary.BigEndian.PutUint16(data[20:], 0)
				binary.BigEndian.PutUint16(data[22:], 0)
				binary.BigEndian.PutUint16(data[24:], 1)
				binary.BigEndian.PutUint16(data[26:], 0)
				binary.BigEndian.PutUint16(data[28:], 0)
				return data
			},
			validCoverageOffset: 6,
			validChildOffset:    10,
			coverageError:       "invalid GDEF AttachList Coverage offset",
			childError:          "invalid GDEF AttachList AttachPoint offset",
		},
		{
			name:      "LigCaretList",
			childName: "LigCaretList",
			build: func(coverageOffset, childOffset int) []byte {
				data := make([]byte, 30)
				binary.BigEndian.PutUint32(data, 0x00010000)
				binary.BigEndian.PutUint16(data[8:], 12)
				binary.BigEndian.PutUint16(data[10:], 24)
				binary.BigEndian.PutUint16(data[12:], uint16(coverageOffset))
				binary.BigEndian.PutUint16(data[14:], 1)
				binary.BigEndian.PutUint16(data[16:], uint16(childOffset))
				binary.BigEndian.PutUint16(data[18:], 1)
				binary.BigEndian.PutUint16(data[20:], 0)
				binary.BigEndian.PutUint16(data[22:], 0)
				binary.BigEndian.PutUint16(data[24:], 1)
				binary.BigEndian.PutUint16(data[26:], 0)
				binary.BigEndian.PutUint16(data[28:], 0)
				return data
			},
			validCoverageOffset: 6,
			validChildOffset:    10,
			coverageError:       "invalid GDEF LigCaretList Coverage offset",
			childError:          "invalid GDEF LigCaretList LigGlyph offset",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseOpenTypeGDEF(tt.build(4, tt.validChildOffset), 8); err == nil ||
				!strings.Contains(err.Error(), tt.coverageError) {
				t.Fatalf("header-overlapping Coverage offset error = %v, want %q", err, tt.coverageError)
			}
			if _, err := parseOpenTypeGDEF(tt.build(9, tt.validChildOffset), 8); err == nil ||
				!strings.Contains(err.Error(), tt.coverageError) {
				t.Fatalf("sibling-crossing Coverage offset error = %v, want %q", err, tt.coverageError)
			}
			if _, err := parseOpenTypeGDEF(tt.build(tt.validCoverageOffset, 4), 8); err == nil ||
				!strings.Contains(err.Error(), tt.childError) {
				t.Fatalf("directory-overlapping child offset error = %v, want %q", err, tt.childError)
			}
			if _, err := parseOpenTypeGDEF(tt.build(tt.validCoverageOffset, 11), 8); err == nil ||
				!strings.Contains(err.Error(), tt.childError) {
				t.Fatalf("out-of-bounds child offset error = %v, want %q", err, tt.childError)
			}
			if _, err := parseOpenTypeGDEF(tt.build(tt.validCoverageOffset, tt.validChildOffset), 8); err != nil {
				t.Fatalf("parse valid %s offsets at exact child boundaries: %v", tt.childName, err)
			}
		})
	}
}

// TestGDEFParsedMarkGlyphSetRespectsMaximumGlyphCountBoundary verifies
// that parsed Coverage cannot admit glyph ID 65,535 when glyphCount is 65,535.
func TestGDEFParsedMarkGlyphSetRespectsMaximumGlyphCountBoundary(t *testing.T) {
	// MarkGlyphSetsDef: one set, with a format 2 Coverage whose range ends at
	// the maximum uint16 glyph ID. That ID is outside [0, glyphCount).
	data := make([]byte, 18)
	binary.BigEndian.PutUint16(data[0:], 1) // MarkGlyphSetsDef format.
	binary.BigEndian.PutUint16(data[2:], 1) // One MarkGlyphSet.
	binary.BigEndian.PutUint32(data[4:], 8) // Coverage offset.
	binary.BigEndian.PutUint16(data[8:], 2) // Coverage format 2.
	binary.BigEndian.PutUint16(data[10:], 1)
	binary.BigEndian.PutUint16(data[12:], ^uint16(0)-1)
	binary.BigEndian.PutUint16(data[14:], ^uint16(0))
	binary.BigEndian.PutUint16(data[16:], 0) // startCoverageIndex.

	if _, err := parseOpenTypeGDEFMarkGlyphSets(data, ^uint16(0)); err == nil {
		t.Fatal("parsed MarkGlyphSetsDef containing glyph ID 65,535 with glyphCount 65,535")
	}

	// The same range ending at glyph ID 65,534 is valid for glyphCount 65,535.
	binary.BigEndian.PutUint16(data[14:], ^uint16(0)-1)
	sets, err := parseOpenTypeGDEFMarkGlyphSets(data, ^uint16(0))
	if err != nil {
		t.Fatalf("parse MarkGlyphSetsDef ending at maximum valid glyph ID: %v", err)
	}
	gdef := &gposGlyphDefinition{markGlyphSets: sets}
	if !gdefMarkGlyphSetContains(gdef, 0, ^uint16(0)-1) {
		t.Fatal("parsed MarkGlyphSet does not contain maximum valid glyph ID 65,534")
	}
	if gdefMarkGlyphSetContains(gdef, 0, ^uint16(0)) {
		t.Fatal("parsed MarkGlyphSet unexpectedly contains out-of-range glyph ID 65,535")
	}
}

// TestGDEFClassDefinitionMaximumClassCountBoundary verifies that the largest
// representable ClassDef class count admits class 65,534 but not class 65,535.
func TestGDEFClassDefinitionMaximumClassCountBoundary(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{
			name: "format 1",
			data: []byte{0, 1, 0, 0, 0, 1, 0xff, 0xfe},
		},
		{
			name: "format 2",
			data: []byte{0, 2, 0, 1, 0, 0, 0, 0, 0xff, 0xfe},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name+"/maximum valid class", func(t *testing.T) {
			classes, err := parseOpenTypeClassDefinition(tc.data, 0, 1, ^uint16(0))
			if err != nil {
				t.Fatalf("parse maximum valid class ID 65,534: %v", err)
			}
			if len(classes) != 1 || classes[0] != ^uint16(0)-1 {
				t.Fatalf("ClassDef classes = %v, want [65534]", classes)
			}
		})

		t.Run(tc.name+"/first out-of-range class", func(t *testing.T) {
			invalid := append([]byte(nil), tc.data...)
			binary.BigEndian.PutUint16(invalid[len(invalid)-2:], ^uint16(0))
			if _, err := parseOpenTypeClassDefinition(invalid, 0, 1, ^uint16(0)); err == nil {
				t.Fatal("accepted class ID 65,535 with classCount 65,535")
			}
		})
	}
}

// TestGDEFMarkAttachClassDefinitionRetainsUint16ClassValues verifies that
// MarkAttachClassDef stores uint16 class values even though LookupFlag's
// MarkAttachmentType selector is only eight bits wide.
func TestGDEFMarkAttachClassDefinitionRetainsUint16ClassValues(t *testing.T) {
	formats := []struct {
		name   string
		format uint16
	}{
		{name: "format 1", format: 1},
		{name: "format 2", format: 2},
	}
	classIDs := []struct {
		name string
		id   uint16
	}{
		{name: "class_255", id: 255},
		{name: "class_256", id: 256},
		{name: "class_65535", id: ^uint16(0)},
	}

	for _, format := range formats {
		for _, class := range classIDs {
			t.Run(format.name+"/"+class.name, func(t *testing.T) {
				classID := class.id
				var classDef []byte
				if format.format == 1 {
					classDef = make([]byte, 8)
					binary.BigEndian.PutUint16(classDef[0:], 1)
					binary.BigEndian.PutUint16(classDef[4:], 1)
					binary.BigEndian.PutUint16(classDef[6:], classID)
				} else {
					classDef = make([]byte, 10)
					binary.BigEndian.PutUint16(classDef[0:], 2)
					binary.BigEndian.PutUint16(classDef[2:], 1)
					binary.BigEndian.PutUint16(classDef[8:], classID)
				}

				gdefData := make([]byte, 12+len(classDef))
				binary.BigEndian.PutUint32(gdefData[0:], 0x00010000)
				binary.BigEndian.PutUint16(gdefData[10:], 12)
				copy(gdefData[12:], classDef)

				gdef, err := parseOpenTypeGDEF(gdefData, 1)
				if err != nil {
					t.Fatalf("parse MarkAttachClassDef class %d: %v", classID, err)
				}
				if !gdef.hasMarkAttachClassDef || len(gdef.markAttachClasses) != 1 ||
					gdef.markAttachClasses[0] != classID {
					t.Fatalf("MarkAttachClassDef classes = %v, want [%d]",
						gdef.markAttachClasses, classID)
				}
			})
		}
	}
}

// TestOpenTypeGDEFClassDefinitionFormat2MaximumRangeCount verifies that both
// GDEF ClassDef namespaces accept the largest uint16 range-record count while
// preserving every glyph's class across adjacent singleton ranges.
func TestOpenTypeGDEFClassDefinitionFormat2MaximumRangeCount(t *testing.T) {
	const glyphCount = 65535
	for _, tc := range []struct {
		name       string
		offsetAt   int
		classValue func(int) uint16
	}{
		{
			name:     "GlyphClassDef",
			offsetAt: 4,
			classValue: func(glyph int) uint16 {
				return uint16(glyph % 5)
			},
		},
		{
			name:     "MarkAttachClassDef",
			offsetAt: 10,
			classValue: func(glyph int) uint16 {
				return uint16(glyph)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const classDefOffset = 12
			data := make([]byte, classDefOffset+4+glyphCount*6)
			binary.BigEndian.PutUint32(data[0:], 0x00010000)
			binary.BigEndian.PutUint16(data[tc.offsetAt:], classDefOffset)
			binary.BigEndian.PutUint16(data[classDefOffset:], 2) // ClassDef Format 2.
			binary.BigEndian.PutUint16(data[classDefOffset+2:], glyphCount)

			for glyph := 0; glyph < glyphCount; glyph++ {
				record := data[classDefOffset+4+glyph*6 : classDefOffset+10+glyph*6]
				binary.BigEndian.PutUint16(record[0:], uint16(glyph))
				binary.BigEndian.PutUint16(record[2:], uint16(glyph))
				binary.BigEndian.PutUint16(record[4:], tc.classValue(glyph))
			}

			got, err := parseOpenTypeGDEF(data, glyphCount)
			if err != nil {
				t.Fatalf("parse maximum-count %s Format 2: %v", tc.name, err)
			}

			var classes []uint16
			switch tc.name {
			case "GlyphClassDef":
				if !got.hasGlyphClassDef {
					t.Fatal("GlyphClassDef presence flag is false")
				}
				classes = got.glyphClasses
			case "MarkAttachClassDef":
				if !got.hasMarkAttachClassDef {
					t.Fatal("MarkAttachClassDef presence flag is false")
				}
				classes = got.markAttachClasses
			}
			if len(classes) != glyphCount {
				t.Fatalf("%s decoded %d glyph classes, want %d", tc.name, len(classes), glyphCount)
			}
			for glyph, classValue := range classes {
				if want := tc.classValue(glyph); classValue != want {
					t.Fatalf("%s glyph %d class = %d, want %d", tc.name, glyph, classValue, want)
				}
			}
		})
	}
}

// TestGDEFMarkGlyphSetsDefMaximumCoverageRangeCount verifies the MarkGlyphSets
// wrapper preserves the complete glyph domain when its Coverage Format 2
// table uses the maximum uint16 range-record count.
func TestGDEFMarkGlyphSetsDefMaximumCoverageRangeCount(t *testing.T) {
	const glyphCount = 65535
	const coverageOffset = 8
	data := make([]byte, coverageOffset+4+glyphCount*6)
	binary.BigEndian.PutUint16(data[0:], 1) // MarkGlyphSetsDef format 1.
	binary.BigEndian.PutUint16(data[2:], 1) // One MarkGlyphSet.
	binary.BigEndian.PutUint32(data[4:], coverageOffset)
	binary.BigEndian.PutUint16(data[coverageOffset:], 2) // Coverage Format 2.
	binary.BigEndian.PutUint16(data[coverageOffset+2:], glyphCount)

	for glyph := 0; glyph < glyphCount; glyph++ {
		record := data[coverageOffset+4+glyph*6 : coverageOffset+10+glyph*6]
		binary.BigEndian.PutUint16(record[0:], uint16(glyph))
		binary.BigEndian.PutUint16(record[2:], uint16(glyph))
		binary.BigEndian.PutUint16(record[4:], uint16(glyph))
	}

	sets, err := parseOpenTypeGDEFMarkGlyphSets(data, glyphCount)
	if err != nil {
		t.Fatalf("parse MarkGlyphSetsDef with maximum Coverage range count: %v", err)
	}
	if len(sets) != 1 {
		t.Fatalf("MarkGlyphSets count = %d, want 1", len(sets))
	}
	if len(sets[0]) != glyphCount {
		t.Fatalf("MarkGlyphSet contains %d glyphs, want %d", len(sets[0]), glyphCount)
	}
	for glyph, got := range sets[0] {
		if want := uint16(glyph); got != want {
			t.Fatalf("MarkGlyphSet glyph[%d] = %d, want %d", glyph, got, want)
		}
	}
}

// TestOpenTypeGDEFMaximumUint16ChildOffset verifies the largest representable
// 16-bit GDEF child offset remains valid when the child begins at that byte
// and its complete minimum header is present.
func TestOpenTypeGDEFMaximumUint16ChildOffset(t *testing.T) {
	const childOffset = int(^uint16(0))

	for _, tc := range []struct {
		name      string
		version   uint32
		offsetAt  int
		childKind string
	}{
		{name: "GlyphClassDef", version: 0x00010000, offsetAt: 4, childKind: "ClassDef"},
		{name: "MarkAttachClassDef", version: 0x00010000, offsetAt: 10, childKind: "ClassDef"},
		{name: "MarkGlyphSetsDef", version: 0x00010002, offsetAt: 12, childKind: "MarkGlyphSetsDef"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := make([]byte, childOffset+4)
			binary.BigEndian.PutUint32(data[0:], tc.version)
			binary.BigEndian.PutUint16(data[tc.offsetAt:], uint16(childOffset))
			if tc.childKind == "ClassDef" {
				binary.BigEndian.PutUint16(data[childOffset:], 2) // Empty ClassDef Format 2.
			} else {
				binary.BigEndian.PutUint16(data[childOffset:], 1) // MarkGlyphSetsDef format 1.
			}

			got, err := parseOpenTypeGDEF(data, 1)
			if err != nil {
				t.Fatalf("parse GDEF child at maximum uint16 offset %d: %v", childOffset, err)
			}
			switch tc.name {
			case "GlyphClassDef":
				if !got.hasGlyphClassDef || !reflect.DeepEqual(got.glyphClasses, []uint16{0}) {
					t.Fatalf("GlyphClassDef = present %t, classes %v; want present empty Format 2 expansion [0]",
						got.hasGlyphClassDef, got.glyphClasses)
				}
			case "MarkAttachClassDef":
				if !got.hasMarkAttachClassDef || !reflect.DeepEqual(got.markAttachClasses, []uint16{0}) {
					t.Fatalf("MarkAttachClassDef = present %t, classes %v; want present empty Format 2 expansion [0]",
						got.hasMarkAttachClassDef, got.markAttachClasses)
				}
			case "MarkGlyphSetsDef":
				if len(got.markGlyphSets) != 0 {
					t.Fatalf("MarkGlyphSetsDef decoded %d sets, want an empty set list", len(got.markGlyphSets))
				}
			}
		})
	}
}

// TestOpenTypeGDEF13AcceptsUint32ItemVariationStoreOffset verifies the GDEF
// 1.3 ItemVariationStore offset is treated as a full 32-bit relative offset,
// including valid child tables located beyond the uint16 address range.
func TestOpenTypeGDEF13AcceptsUint32ItemVariationStoreOffset(t *testing.T) {
	const itemVariationStoreOffset = 1 << 16
	const itemVariationStoreSize = 12

	data := make([]byte, itemVariationStoreOffset+itemVariationStoreSize)
	binary.BigEndian.PutUint32(data[0:], 0x00010003) // GDEF 1.3.
	binary.BigEndian.PutUint32(data[14:], itemVariationStoreOffset)

	// A valid empty ItemVariationStore: format 1, an empty VariationRegionList,
	// and no ItemVariationData subtables.
	binary.BigEndian.PutUint16(data[itemVariationStoreOffset:], 1)
	binary.BigEndian.PutUint32(data[itemVariationStoreOffset+2:], 8)
	binary.BigEndian.PutUint16(data[itemVariationStoreOffset+6:], 0)
	binary.BigEndian.PutUint16(data[itemVariationStoreOffset+8:], 0)  // axisCount
	binary.BigEndian.PutUint16(data[itemVariationStoreOffset+10:], 0) // regionCount

	parsed, err := parseOpenTypeGDEF(data, 8)
	if err != nil {
		t.Fatalf("parse GDEF 1.3 ItemVariationStore at uint32 offset %d: %v", itemVariationStoreOffset, err)
	}
	if parsed.variationStore == nil {
		t.Fatal("GDEF 1.3 ItemVariationStore at uint32 offset was not parsed")
	}
}

// TestOpenTypeGDEF13ItemVariationStoreAcceptsUint32RegionListOffset verifies
// the ItemVariationStore's own 32-bit VariationRegionList offset is relative
// to the store and is not truncated to 16 bits.
func TestOpenTypeGDEF13ItemVariationStoreAcceptsUint32RegionListOffset(t *testing.T) {
	const itemVariationStoreOffset = 18
	const regionListOffset = 1 << 16
	const itemVariationStoreHeaderSize = 8
	const regionListSize = 4

	data := make([]byte, itemVariationStoreOffset+regionListOffset+regionListSize)
	binary.BigEndian.PutUint32(data[0:], 0x00010003) // GDEF 1.3.
	binary.BigEndian.PutUint32(data[14:], itemVariationStoreOffset)

	store := data[itemVariationStoreOffset:]
	binary.BigEndian.PutUint16(store[0:], 1) // ItemVariationStore format.
	binary.BigEndian.PutUint32(store[2:], regionListOffset)
	binary.BigEndian.PutUint16(store[6:], 0) // No ItemVariationData subtables.

	// Empty VariationRegionList at a 32-bit relative offset from the store.
	regionList := itemVariationStoreOffset + regionListOffset
	binary.BigEndian.PutUint16(data[regionList:], 0)   // axisCount
	binary.BigEndian.PutUint16(data[regionList+2:], 0) // regionCount

	parsed, err := parseOpenTypeGDEF(data, 8)
	if err != nil {
		t.Fatalf("parse GDEF 1.3 ItemVariationStore with uint32 region-list offset %d: %v", regionListOffset, err)
	}
	if parsed.variationStore == nil {
		t.Fatal("GDEF 1.3 ItemVariationStore with uint32 region-list offset was not parsed")
	}
	_ = itemVariationStoreHeaderSize
}
