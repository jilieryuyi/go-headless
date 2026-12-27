package goheadless

import (
	"encoding/binary"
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
	binary.BigEndian.PutUint16(gdef[4:], 18) // GlyphClassDef.
	binary.BigEndian.PutUint16(gdef[12:], 32) // MarkGlyphSetsDef.
	binary.BigEndian.PutUint16(gdef[18:], 2) // GlyphClassDef format 2.
	binary.BigEndian.PutUint16(gdef[20:], 1) // One glyph range.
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
	put16(gpos, 54, 1) // SinglePos lookup.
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
	put16(gpos, 54, 1) // SinglePos lookup.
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
				glyphClasses: glyphClasses,
				markAttachClasses: markAttachClasses,
				hasGlyphClassDef: true,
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
			marks: map[uint16]gposMarkBaseRecord{2: markRecord(), 3: markRecord(), 4: markRecord()},
			bases: map[uint16][]*gposMarkBaseAnchor{1: {anchor}},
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
			marks: map[uint16]gposMarkBaseRecord{2: markRecord(), 3: markRecord(), 4: markRecord()},
			mark2: map[uint16][]*gposMarkBaseAnchor{4: {anchor}},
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
		if child.XOffset != 36 || child.YOffset != 56 {
			t.Fatalf("child mark offset = (%v,%v), want (36,56)", child.XOffset, child.YOffset)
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
	binary.BigEndian.PutUint16(gdef[4:], 12) // GlyphClassDef.
	binary.BigEndian.PutUint16(gdef[10:], 26) // MarkAttachClassDef.
	binary.BigEndian.PutUint16(gdef[12:], 1) // GlyphClassDef format 1.
	binary.BigEndian.PutUint16(gdef[14:], 1) // First glyph.
	binary.BigEndian.PutUint16(gdef[16:], 4) // Four glyphs.
	binary.BigEndian.PutUint16(gdef[18:], 1) // Glyph 1: base.
	binary.BigEndian.PutUint16(gdef[20:], 3) // Glyph 2: mark.
	binary.BigEndian.PutUint16(gdef[22:], 3) // Glyph 3: mark.
	binary.BigEndian.PutUint16(gdef[24:], 3) // Glyph 4: mark.
	binary.BigEndian.PutUint16(gdef[26:], 1) // MarkAttachClassDef format 1.
	binary.BigEndian.PutUint16(gdef[28:], 2) // First mark glyph.
	binary.BigEndian.PutUint16(gdef[30:], 3) // Three glyphs.
	binary.BigEndian.PutUint16(gdef[32:], 2) // Glyph 2: filtered class.
	binary.BigEndian.PutUint16(gdef[34:], 1) // Glyph 3: eligible class.
	binary.BigEndian.PutUint16(gdef[36:], 1) // Glyph 4: eligible class.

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
	if child.XOffset != 18 || child.YOffset != 38 || child.Advance != 0 {
		t.Fatalf("parsed GDEF child mark = %+v, want offsets (18,38) and unchanged advance", child)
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
		binary.BigEndian.PutUint16(sub[2:], 12) // MarkCoverage.
		binary.BigEndian.PutUint16(sub[4:], 20) // Mark2Coverage.
		binary.BigEndian.PutUint16(sub[6:], 1)  // ClassCount.
		binary.BigEndian.PutUint16(sub[8:], 28) // MarkArray.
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
		if got := shaped.Clusters[2]; got.XOffset != 13 || got.YOffset != 25 || got.Advance != 0 {
			t.Fatalf("ContextPos child mark = %+v, want offsets (13,25) and unchanged advance", got)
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
		if got := shaped.Clusters[2]; got.XOffset != 13 || got.YOffset != 25 || got.Advance != 0 {
			t.Fatalf("ChainContextPos child mark = %+v, want offsets (13,25) and unchanged advance", got)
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
func buildContextualMarkToBaseGPOS(t *testing.T, lookupType uint16) []byte {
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
		// ChainContextPos format 3: nearest-first backtrack glyph 1,
		// input glyph 3, lookahead glyph 4, then nested lookup record.
		contextual = make([]byte, 38)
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
		glyphs := []uint16{1, 3, 4}
		if lookupType == 8 {
			glyphs = []uint16{4, 3, 0}
		}
		for i, glyph := range glyphs {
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
		glyphClasses:     []uint16{0, 1, 3, 3},
		markAttachClasses: []uint16{0, 0, 2, 1},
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


// TestGPOSContextualMultipleLookupRecordsTargetDistinctInputSequences verifies
// that one ContextPos rule dispatches multiple nested attachment lookups to
// their own SequenceIndex targets without collapsing the glyph indices.
func TestGPOSContextualMultipleLookupRecordsTargetDistinctInputSequences(t *testing.T) {
	anchor := func(x, y int16) *gposMarkBaseAnchor {
		return &gposMarkBaseAnchor{X: x, Y: y}
	}
	gdef := &gposGlyphDefinition{
		glyphClasses:      []uint16{0, 1, 3, 1, 3, 1},
		markAttachClasses: []uint16{0, 0, 1, 0, 1, 0},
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
		glyphClasses:      []uint16{0, 1, 3, 3, 3},
		markAttachClasses: []uint16{0, 0, 2, 1, 1},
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
	if got := clusters[2]; got.XOffset != 13 || got.YOffset != 25 || got.Advance != 0 {
		t.Fatalf("nested MarkToMark child = %+v, want offsets (13,25) and unchanged advance", got)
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
		glyphClasses:      []uint16{0, 2, 3, 3},
		markAttachClasses: []uint16{0, 0, 2, 1},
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
	binary.BigEndian.PutUint16(sub[2:], 12) // MarkCoverage.
	binary.BigEndian.PutUint16(sub[4:], 20) // LigatureCoverage.
	binary.BigEndian.PutUint16(sub[6:], 1)  // ClassCount.
	binary.BigEndian.PutUint16(sub[8:], 28) // MarkArray.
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
	binary.BigEndian.PutUint16(sub[42:], 4) // LigatureAttach offset.
	binary.BigEndian.PutUint16(sub[44:], 2) // Two components.
	binary.BigEndian.PutUint16(sub[46:], 6) // Component 1 anchor offset.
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
		binary.BigEndian.PutUint16(data[0:], 3)  // PosFormat
		binary.BigEndian.PutUint16(data[2:], 1)  // BacktrackGlyphCount
		binary.BigEndian.PutUint16(data[4:], 20) // Backtrack Coverage
		binary.BigEndian.PutUint16(data[6:], 1)  // InputGlyphCount
		binary.BigEndian.PutUint16(data[8:], 26) // Input Coverage
		binary.BigEndian.PutUint16(data[10:], 1) // LookaheadGlyphCount
		binary.BigEndian.PutUint16(data[12:], 32) // Lookahead Coverage
		binary.BigEndian.PutUint16(data[14:], 1) // PosCount
		binary.BigEndian.PutUint16(data[16:], 0) // SequenceIndex
		binary.BigEndian.PutUint16(data[18:], 0) // LookupListIndex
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
	binary.BigEndian.PutUint16(data[0:], 3)  // PosFormat
	binary.BigEndian.PutUint16(data[2:], 1)  // BacktrackGlyphCount
	binary.BigEndian.PutUint16(data[4:], 20) // Shared Coverage.
	binary.BigEndian.PutUint16(data[6:], 1)  // InputGlyphCount
	binary.BigEndian.PutUint16(data[8:], 20) // Same Coverage offset.
	binary.BigEndian.PutUint16(data[10:], 1) // LookaheadGlyphCount
	binary.BigEndian.PutUint16(data[12:], 20) // Same Coverage offset.
	binary.BigEndian.PutUint16(data[14:], 0) // PosCount.
	binary.BigEndian.PutUint16(data[20:], 1) // Coverage Format 1.
	binary.BigEndian.PutUint16(data[22:], 1) // One glyph.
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
		"input": rules[0].Input[0],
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
	binary.BigEndian.PutUint16(data[0:], 3)   // PosFormat.
	binary.BigEndian.PutUint16(data[2:], 0)   // No backtrack glyphs.
	binary.BigEndian.PutUint16(data[4:], 1)   // One input glyph.
	binary.BigEndian.PutUint16(data[6:], 12)  // Input Coverage follows the header.
	binary.BigEndian.PutUint16(data[8:], 0)   // No lookahead glyphs.
	binary.BigEndian.PutUint16(data[10:], 0)  // No PosLookupRecords.
	binary.BigEndian.PutUint16(data[12:], 1)  // Coverage Format 1.
	binary.BigEndian.PutUint16(data[14:], 1)  // One glyph.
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
		name          string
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
	put16(12, 2) // Two lookahead glyphs.
	put16(14, 38) // Nearest lookahead Coverage first.
	put16(16, 44) // Farther lookahead Coverage second.
	put16(18, 0) // No PosLookupRecords.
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
	gpos := buildContextualMarkToBaseGPOS(t, 7)
	markBaseSubtable := 44 + 6 + (8 + 18) + 8
	put16(gpos, markBaseSubtable+24, 4)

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
	binary.BigEndian.PutUint16(gdef[4:], 18) // GlyphClassDef.
	binary.BigEndian.PutUint16(gdef[12:], 32) // MarkGlyphSetsDef.
	binary.BigEndian.PutUint16(gdef[18:], 2) // GlyphClassDef format 2.
	binary.BigEndian.PutUint16(gdef[20:], 1) // One glyph range.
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
	put16(gpos, 54, 1) // SinglePos lookup.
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
	put16(gpos, 54, 1) // SinglePos lookup.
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
				glyphClasses: glyphClasses,
				markAttachClasses: markAttachClasses,
				hasGlyphClassDef: true,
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
			marks: map[uint16]gposMarkBaseRecord{2: markRecord(), 3: markRecord(), 4: markRecord()},
			bases: map[uint16][]*gposMarkBaseAnchor{1: {anchor}},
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
			marks: map[uint16]gposMarkBaseRecord{2: markRecord(), 3: markRecord(), 4: markRecord()},
			mark2: map[uint16][]*gposMarkBaseAnchor{4: {anchor}},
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
		if child.XOffset != 36 || child.YOffset != 56 {
			t.Fatalf("child mark offset = (%v,%v), want (36,56)", child.XOffset, child.YOffset)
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
	binary.BigEndian.PutUint16(gdef[4:], 12) // GlyphClassDef.
	binary.BigEndian.PutUint16(gdef[10:], 26) // MarkAttachClassDef.
	binary.BigEndian.PutUint16(gdef[12:], 1) // GlyphClassDef format 1.
	binary.BigEndian.PutUint16(gdef[14:], 1) // First glyph.
	binary.BigEndian.PutUint16(gdef[16:], 4) // Four glyphs.
	binary.BigEndian.PutUint16(gdef[18:], 1) // Glyph 1: base.
	binary.BigEndian.PutUint16(gdef[20:], 3) // Glyph 2: mark.
	binary.BigEndian.PutUint16(gdef[22:], 3) // Glyph 3: mark.
	binary.BigEndian.PutUint16(gdef[24:], 3) // Glyph 4: mark.
	binary.BigEndian.PutUint16(gdef[26:], 1) // MarkAttachClassDef format 1.
	binary.BigEndian.PutUint16(gdef[28:], 2) // First mark glyph.
	binary.BigEndian.PutUint16(gdef[30:], 3) // Three glyphs.
	binary.BigEndian.PutUint16(gdef[32:], 2) // Glyph 2: filtered class.
	binary.BigEndian.PutUint16(gdef[34:], 1) // Glyph 3: eligible class.
	binary.BigEndian.PutUint16(gdef[36:], 1) // Glyph 4: eligible class.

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
	if child.XOffset != 18 || child.YOffset != 38 || child.Advance != 0 {
		t.Fatalf("parsed GDEF child mark = %+v, want offsets (18,38) and unchanged advance", child)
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
		binary.BigEndian.PutUint16(sub[2:], 12) // MarkCoverage.
		binary.BigEndian.PutUint16(sub[4:], 20) // Mark2Coverage.
		binary.BigEndian.PutUint16(sub[6:], 1)  // ClassCount.
		binary.BigEndian.PutUint16(sub[8:], 28) // MarkArray.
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
		if got := shaped.Clusters[2]; got.XOffset != 13 || got.YOffset != 25 || got.Advance != 0 {
			t.Fatalf("ContextPos child mark = %+v, want offsets (13,25) and unchanged advance", got)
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
		if got := shaped.Clusters[2]; got.XOffset != 13 || got.YOffset != 25 || got.Advance != 0 {
			t.Fatalf("ChainContextPos child mark = %+v, want offsets (13,25) and unchanged advance", got)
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
func buildContextualMarkToBaseGPOS(t *testing.T, lookupType uint16) []byte {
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
		// ChainContextPos format 3: nearest-first backtrack glyph 1,
		// input glyph 3, lookahead glyph 4, then nested lookup record.
		contextual = make([]byte, 38)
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
		glyphs := []uint16{1, 3, 4}
		if lookupType == 8 {
			glyphs = []uint16{4, 3, 0}
		}
		for i, glyph := range glyphs {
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
		glyphClasses:     []uint16{0, 1, 3, 3},
		markAttachClasses: []uint16{0, 0, 2, 1},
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


// TestGPOSContextualMultipleLookupRecordsTargetDistinctInputSequences verifies
// that one ContextPos rule dispatches multiple nested attachment lookups to
// their own SequenceIndex targets without collapsing the glyph indices.
func TestGPOSContextualMultipleLookupRecordsTargetDistinctInputSequences(t *testing.T) {
	anchor := func(x, y int16) *gposMarkBaseAnchor {
		return &gposMarkBaseAnchor{X: x, Y: y}
	}
	gdef := &gposGlyphDefinition{
		glyphClasses:      []uint16{0, 1, 3, 1, 3, 1},
		markAttachClasses: []uint16{0, 0, 1, 0, 1, 0},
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
		glyphClasses:      []uint16{0, 1, 3, 3, 3},
		markAttachClasses: []uint16{0, 0, 2, 1, 1},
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
	if got := clusters[2]; got.XOffset != 13 || got.YOffset != 25 || got.Advance != 0 {
		t.Fatalf("nested MarkToMark child = %+v, want offsets (13,25) and unchanged advance", got)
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
		glyphClasses:      []uint16{0, 2, 3, 3},
		markAttachClasses: []uint16{0, 0, 2, 1},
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
	binary.BigEndian.PutUint16(sub[2:], 12) // MarkCoverage.
	binary.BigEndian.PutUint16(sub[4:], 20) // LigatureCoverage.
	binary.BigEndian.PutUint16(sub[6:], 1)  // ClassCount.
	binary.BigEndian.PutUint16(sub[8:], 28) // MarkArray.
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
	binary.BigEndian.PutUint16(sub[42:], 4) // LigatureAttach offset.
	binary.BigEndian.PutUint16(sub[44:], 2) // Two components.
	binary.BigEndian.PutUint16(sub[46:], 6) // Component 1 anchor offset.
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
		binary.BigEndian.PutUint16(data[0:], 3)  // PosFormat
		binary.BigEndian.PutUint16(data[2:], 1)  // BacktrackGlyphCount
		binary.BigEndian.PutUint16(data[4:], 20) // Backtrack Coverage
		binary.BigEndian.PutUint16(data[6:], 1)  // InputGlyphCount
		binary.BigEndian.PutUint16(data[8:], 26) // Input Coverage
		binary.BigEndian.PutUint16(data[10:], 1) // LookaheadGlyphCount
		binary.BigEndian.PutUint16(data[12:], 32) // Lookahead Coverage
		binary.BigEndian.PutUint16(data[14:], 1) // PosCount
		binary.BigEndian.PutUint16(data[16:], 0) // SequenceIndex
		binary.BigEndian.PutUint16(data[18:], 0) // LookupListIndex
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
	binary.BigEndian.PutUint16(data[0:], 3)  // PosFormat
	binary.BigEndian.PutUint16(data[2:], 1)  // BacktrackGlyphCount
	binary.BigEndian.PutUint16(data[4:], 20) // Shared Coverage.
	binary.BigEndian.PutUint16(data[6:], 1)  // InputGlyphCount
	binary.BigEndian.PutUint16(data[8:], 20) // Same Coverage offset.
	binary.BigEndian.PutUint16(data[10:], 1) // LookaheadGlyphCount
	binary.BigEndian.PutUint16(data[12:], 20) // Same Coverage offset.
	binary.BigEndian.PutUint16(data[14:], 0) // PosCount.
	binary.BigEndian.PutUint16(data[20:], 1) // Coverage Format 1.
	binary.BigEndian.PutUint16(data[22:], 1) // One glyph.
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
		"input": rules[0].Input[0],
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
	binary.BigEndian.PutUint16(data[0:], 3)   // PosFormat.
	binary.BigEndian.PutUint16(data[2:], 0)   // No backtrack glyphs.
	binary.BigEndian.PutUint16(data[4:], 1)   // One input glyph.
	binary.BigEndian.PutUint16(data[6:], 12)  // Input Coverage follows the header.
	binary.BigEndian.PutUint16(data[8:], 0)   // No lookahead glyphs.
	binary.BigEndian.PutUint16(data[10:], 0)  // No PosLookupRecords.
	binary.BigEndian.PutUint16(data[12:], 1)  // Coverage Format 1.
	binary.BigEndian.PutUint16(data[14:], 1)  // One glyph.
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
		name          string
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
	put16(12, 2) // Two lookahead glyphs.
	put16(14, 38) // Nearest lookahead Coverage first.
	put16(16, 44) // Farther lookahead Coverage second.
	put16(18, 0) // No PosLookupRecords.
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
	gpos := buildContextualMarkToBaseGPOS(t, 7)
	markBaseSubtable := 44 + 6 + (8 + 18) + 8
	put16(gpos, markBaseSubtable+24, 4)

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
	gpos := buildContextualMarkToBaseGPOS(t, 8)
	markBaseSubtable := 44 + 6 + (8 + 18) + 8
	put16(gpos, markBaseSubtable+24, 4)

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
	binary.BigEndian.PutUint16(gdef[4:], 12) // GlyphClassDef.
	binary.BigEndian.PutUint16(gdef[10:], 26) // MarkAttachClassDef.
	binary.BigEndian.PutUint16(gdef[12:], 1) // GlyphClassDef format 1.
	binary.BigEndian.PutUint16(gdef[14:], 1) // First glyph.
	binary.BigEndian.PutUint16(gdef[16:], 4) // Four glyphs.
	binary.BigEndian.PutUint16(gdef[18:], 1) // Glyph 1: base.
	binary.BigEndian.PutUint16(gdef[20:], 3) // Glyph 2: mark.
	binary.BigEndian.PutUint16(gdef[22:], 3) // Glyph 3: mark.
	binary.BigEndian.PutUint16(gdef[24:], 3) // Glyph 4: mark.
	binary.BigEndian.PutUint16(gdef[26:], 1) // MarkAttachClassDef format 1.
	binary.BigEndian.PutUint16(gdef[28:], 2) // First mark glyph.
	binary.BigEndian.PutUint16(gdef[30:], 3) // Three glyphs.
	binary.BigEndian.PutUint16(gdef[32:], 2) // Glyph 2: filtered class.
	binary.BigEndian.PutUint16(gdef[34:], 1) // Glyph 3: eligible class.
	binary.BigEndian.PutUint16(gdef[36:], 1) // Glyph 4: eligible class.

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
		filtered.XOffset != 7 || filtered.YOffset != 8 || filtered.Advance != 0 {
		t.Fatalf("parsed GDEF filtered mark changed: %+v", filtered)
	}
	child := shaped.Clusters[3]
	if child.XOffset != 18 || child.YOffset != 38 || child.Advance != 0 {
		t.Fatalf("parsed GDEF child mark = %+v, want offsets (18,38) and unchanged advance", child)
	}
}
