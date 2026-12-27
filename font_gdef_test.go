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
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "other-attachment-mark" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("GDEF ChainContextSubst UseMarkFilteringSet result = %#v, want [0 2 4] with mark-filtered cluster preserved", shaped.Clusters)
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
	binary.BigEndian.PutUint16(gsub[88:], 3) // ChainContextSubst format 3.
	binary.BigEndian.PutUint16(gsub[88:], 0) // No backtrack glyphs.
	binary.BigEndian.PutUint16(gsub[88:], 2) // Two input glyphs.
	binary.BigEndian.PutUint16(gsub[88:], 18)
	binary.BigEndian.PutUint16(gsub[88:], 24)
	binary.BigEndian.PutUint16(gsub[88:], 0) // No lookahead glyphs.
	binary.BigEndian.PutUint16(gsub[88:], 1) // One nested substitution.
	binary.BigEndian.PutUint16(gsub[88:], 1) // Apply to second input glyph.
	binary.BigEndian.PutUint16(gsub[88:], 1) // Nested lookup 1.
	binary.BigEndian.PutUint16(gsub[88:], 1) // First Coverage: glyph 0.
	binary.BigEndian.PutUint16(gsub[88:], 1)
	binary.BigEndian.PutUint16(gsub[88:], 0)
	binary.BigEndian.PutUint16(gsub[88:], 1) // Second Coverage: glyph 1.
	binary.BigEndian.PutUint16(gsub[88:], 1)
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
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "other-attachment-mark" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("GDEF ChainContextSubst UseMarkFilteringSet result = %#v, want [0 2 4] with mark-filtered cluster preserved", shaped.Clusters)
	}
}
