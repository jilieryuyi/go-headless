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
	gsub := make([]byte, 106)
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
