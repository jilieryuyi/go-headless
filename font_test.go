package goheadless

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)


func TestSimpleGlyphOutlineSignedCoordinateDeltas(t *testing.T) {
	makeFont := func(flags, coordinateBytes []byte) *FontContainer {
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1) // long loca
		hhea := make([]byte, 10)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 1)

		glyph := make([]byte, 14+len(flags)+len(coordinateBytes))
		binary.BigEndian.PutUint16(glyph, 1) // one contour
		binary.BigEndian.PutUint16(glyph[10:], 1) // final point index
		binary.BigEndian.PutUint16(glyph[12:], 0) // no instructions
		copy(glyph[14:], flags)
		copy(glyph[14+len(flags):], coordinateBytes)

		loca := make([]byte, 8)
		binary.BigEndian.PutUint32(loca[4:], uint32(len(glyph)))
		tables := []struct {
			tag string
			data []byte
		}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyph}}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(data)
		if err != nil {
			t.Fatalf("parse signed-delta fixture: %v", err)
		}
		return font
	}

	for _, tc := range []struct {
		name string
		flags []byte
		coordinates []byte
		wantFirst GlyphPoint
		checkFirst bool
		want GlyphPoint
	}{
		{name: "negative x and y short deltas", flags: []byte{0x31, 0x07}, coordinates: []byte{20, 30}, want: GlyphPoint{-20, -30, true}},
		{name: "positive x and negative y short deltas", flags: []byte{0x31, 0x17}, coordinates: []byte{20, 30}, want: GlyphPoint{20, -30, true}},
		{name: "negative x and positive y short deltas", flags: []byte{0x31, 0x27}, coordinates: []byte{20, 30}, want: GlyphPoint{-20, 30, true}},
		{name: "signed 16-bit long delta boundaries", flags: []byte{0x31, 0x01}, coordinates: []byte{0x80, 0x00, 0x7f, 0xff}, want: GlyphPoint{-32768, 32767, true}},
		{name: "repeated positive short-vector flag", flags: []byte{0x3b, 0x01}, coordinates: []byte{12, 8}, wantFirst: GlyphPoint{12, 0, true}, checkFirst: true, want: GlyphPoint{20, 0, true}},
		{name: "same-coordinate flags encode zero deltas", flags: []byte{0x31, 0x31}, coordinates: nil, want: GlyphPoint{0, 0, true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outline, err := makeFont(tc.flags, tc.coordinates).SimpleGlyphOutline(0)
			if err != nil {
				t.Fatalf("decode signed coordinate deltas: %v", err)
			}
			if len(outline.Contours) != 1 || len(outline.Contours[0]) != 2 {
				t.Fatalf("outline = %+v; want one two-point contour", outline.Contours)
			}
			if tc.checkFirst {
				if got := outline.Contours[0][0]; got != tc.wantFirst {
					t.Fatalf("first point = %+v; want %+v", got, tc.wantFirst)
				}
			}
			if got := outline.Contours[0][1]; got != tc.want {
				t.Fatalf("second point = %+v; want %+v", got, tc.want)
			}
		})
	}

	// Malformed flag and coordinate streams must fail cleanly instead of
	// accepting partial point data or reading beyond the glyph record.
	for _, tc := range []struct {
		name string
		flags []byte
		coordinates []byte
	}{
		{name: "missing repeat count", flags: []byte{0x39}},
		{name: "repeat count expands beyond point count", flags: []byte{0x39, 0x02}},
		{name: "truncated short X delta", flags: []byte{0x33, 0x13}},
		{name: "truncated short Y delta", flags: []byte{0x35, 0x25}},
		{name: "truncated long X delta", flags: []byte{0x31, 0x01}, coordinates: []byte{0x12}},
		{name: "truncated long Y delta", flags: []byte{0x31, 0x11}},
	} {
		t.Run("malformed/"+tc.name, func(t *testing.T) {
			if _, err := makeFont(tc.flags, tc.coordinates).SimpleGlyphOutline(0); err == nil {
				t.Fatal("accepted malformed simple-glyph flag or coordinate stream")
			}
		})
	}
}


func TestSimpleGlyphOutlineRejectsAccumulatedCoordinateOverflow(t *testing.T) {
	makeFont := func(pointCount int, delta int16) *FontContainer {
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1)
		hhea := make([]byte, 10)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 1)

		glyph := make([]byte, 14+pointCount+pointCount*2)
		binary.BigEndian.PutUint16(glyph, 1)
		binary.BigEndian.PutUint16(glyph[10:], uint16(pointCount-1))
		// Every point uses a signed 16-bit X delta; Y_SAME makes Y delta zero.
		binary.BigEndian.PutUint16(glyph[12:], 0)
		flagsStart := 14
		for i := 0; i < pointCount; i++ {
			glyph[flagsStart+i] = 0x21
			binary.BigEndian.PutUint16(glyph[flagsStart+pointCount+i*2:], uint16(delta))
		}

		loca := make([]byte, 8)
		binary.BigEndian.PutUint32(loca[4:], uint32(len(glyph)))
		tables := []struct {
			tag string
			data []byte
		}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyph}}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(data)
		if err != nil {
			t.Fatalf("parse coordinate-overflow fixture: %v", err)
		}
		return font
	}

	for _, tc := range []struct {
		name string
		points int
		delta int16
	}{
		{name: "positive accumulation", points: 32770, delta: 32767},
		{name: "negative accumulation", points: 32769, delta: -32768},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := makeFont(tc.points, tc.delta).SimpleGlyphOutline(0); err == nil {
				t.Fatalf("accepted %d accumulated X deltas of %d beyond the coordinate safety bound", tc.points, tc.delta)
			}
		})
	}
}

func TestFontContainer(t *testing.T) {
 data:=make([]byte,32)
 copy(data,"OTTO")
 binary.BigEndian.PutUint16(data[4:6],1)
 copy(data[12:16],"head")
 binary.BigEndian.PutUint32(data[20:24],28)
 binary.BigEndian.PutUint32(data[24:28],4)
 copy(data[28:],"test")
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 data[28]='X'
 table,ok:=f.Table("head");if !ok||string(table)!="test"{t.Fatalf("table=%q",table)}
 table[0]='Y'
 table,_=f.Table("head");if string(table)!="test"{t.Fatal("table aliases font")}
 if _,ok:=f.Table("missing");ok{t.Fatal("unexpected table")}
 for _,bad:=range [][]byte{nil,[]byte("wOFF00000000"),data[:20]} {
  if _,err:=ParseFontContainer(bad);err==nil{t.Fatal("accepted invalid font")}
 }
 binary.BigEndian.PutUint32(data[20:24],31)
 if _,err:=ParseFontContainer(data);err==nil{t.Fatal("accepted out-of-bounds table")}

 // The TrueType scaler signature is accepted alongside the OTTO signature.
 binary.BigEndian.PutUint32(data[20:24],28)
 copy(data,"\x00\x01\x00\x00")
 if _,err:=ParseFontContainer(data);err!=nil{t.Fatalf("rejected TrueType signature: %v",err)}
}



func TestFontContainerValidatesTableDirectoryCountBoundary(t *testing.T) {
 makeFont:=func(count int) []byte {
  directoryEnd:=12+16*count
  data:=make([]byte,directoryEnd)
  copy(data,"OTTO")
  binary.BigEndian.PutUint16(data[4:6],uint16(count))
  for i:=0;i<count;i++ {
   entry:=data[12+16*i:12+16*(i+1)]
   copy(entry,fmt.Sprintf("%04X",i))
   binary.BigEndian.PutUint32(entry[8:12],uint32(directoryEnd))
  }
  return data
 }
 if _,err:=ParseFontContainer(makeFont(4096));err!=nil {
  t.Fatalf("rejected maximum supported table count: %v",err)
 }
 if _,err:=ParseFontContainer(makeFont(4097));err==nil {
  t.Fatal("accepted table count above the parser limit")
 }
 if _,err:=ParseFontContainer(makeFont(0));err==nil {
  t.Fatal("accepted an empty SFNT table directory")
 }
}

func TestFontContainerRejectsDuplicateTableTags(t *testing.T) {
 data:=make([]byte,12+2*16+8)
 copy(data,"OTTO")
 binary.BigEndian.PutUint16(data[4:6],2)
 for i:=0;i<2;i++ {
  entry:=data[12+i*16:12+(i+1)*16]
  copy(entry,"head")
  binary.BigEndian.PutUint32(entry[8:12],44+uint32(i)*4)
  binary.BigEndian.PutUint32(entry[12:16],4)
  copy(data[44+i*4:48+i*4],[]byte{byte(i+1),2,3,4})
 }
 if _,err:=ParseFontContainer(data);err==nil {
  t.Fatal("accepted duplicate SFNT table tags")
 }
}


func TestFontContainerValidatesEmptyTableOffsets(t *testing.T) {
 makeFont:=func(offset uint32) []byte {
  data:=make([]byte,28)
  copy(data,"OTTO")
  binary.BigEndian.PutUint16(data[4:6],1)
  copy(data[12:16],"name")
  binary.BigEndian.PutUint32(data[20:24],offset)
  // A zero-length table has no payload bytes.
  return data
 }
 if _,err:=ParseFontContainer(makeFont(28));err!=nil {
  t.Fatalf("rejected empty table at end of directory: %v",err)
 }
 if _,err:=ParseFontContainer(makeFont(29));err==nil {
  t.Fatal("accepted empty table whose offset exceeds the font data")
 }
 if _,err:=ParseFontContainer(makeFont(27));err==nil {
  t.Fatal("accepted empty table whose offset points into the directory")
 }
}

func TestFontContainerRejectsPartialTableOverlap(t *testing.T) {
 makeFont := func(firstOffset, firstLength, secondOffset, secondLength uint32) []byte {
  data := make([]byte, 64)
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:6], 2)
  copy(data[12:16], "head")
  binary.BigEndian.PutUint32(data[20:24], firstOffset)
  binary.BigEndian.PutUint32(data[24:28], firstLength)
  copy(data[28:32], "maxp")
  binary.BigEndian.PutUint32(data[36:40], secondOffset)
  binary.BigEndian.PutUint32(data[40:44], secondLength)
  return data
 }

 if _, err := ParseFontContainer(makeFont(44, 12, 52, 8)); err == nil {
  t.Fatal("accepted partially overlapping font tables")
 }
 if _, err := ParseFontContainer(makeFont(44, 8, 52, 8)); err != nil {
  t.Fatalf("rejected adjacent font tables: %v", err)
 }
 if _, err := ParseFontContainer(makeFont(44, 8, 44, 8)); err != nil {
  t.Fatalf("rejected identical shared table data: %v", err)
 }
 if _, err := ParseFontContainer(makeFont(0xfffffff0, 0x40, 0, 0)); err == nil {
  t.Fatal("accepted font table range whose 32-bit end offset would wrap")
 }
}

func TestFontMetricsAndCmap(t *testing.T) {
 head:=make([]byte,20);binary.BigEndian.PutUint16(head[18:],1000)
 hhea:=make([]byte,10);binary.BigEndian.PutUint16(hhea[4:],800);binary.BigEndian.PutUint16(hhea[6:],0xff38)
 maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],100)
 cmap:=make([]byte,40)
 binary.BigEndian.PutUint16(cmap[2:],1);binary.BigEndian.PutUint16(cmap[4:],3);binary.BigEndian.PutUint16(cmap[6:],10);binary.BigEndian.PutUint32(cmap[8:],12)
 s:=cmap[12:];binary.BigEndian.PutUint16(s,12);binary.BigEndian.PutUint32(s[4:],28);binary.BigEndian.PutUint32(s[12:],1)
 binary.BigEndian.PutUint32(s[16:],0x1f600);binary.BigEndian.PutUint32(s[20:],0x1f601);binary.BigEndian.PutUint32(s[24:],7)
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"cmap",cmap}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 m,err:=f.Metrics();if err!=nil||m.UnitsPerEm!=1000||m.Ascent!=800||m.Descent!=-200||m.GlyphCount!=100{t.Fatalf("metrics=%+v err=%v",m,err)}
 for _,tc:=range []struct{r rune;want uint16}{{0x1f600,7},{0x1f601,8},{'A',0}}{got,err:=f.GlyphIndex(tc.r);if err!=nil||got!=tc.want{t.Fatalf("glyph %U=%d err=%v",tc.r,got,err)}}
 if _,err:=f.GlyphIndex(0xd800);err==nil{t.Fatal("accepted surrogate")}
}


func TestFontMetricsRejectsZeroGlyphCount(t *testing.T) {
 head:=make([]byte,20)
 binary.BigEndian.PutUint16(head[18:],1000)
 hhea:=make([]byte,10)
 maxp:=make([]byte,6) // numGlyphs is zero
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp}}
 data:=make([]byte,12+16*len(tables))
 copy(data,"OTTO")
 binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,table:=range tables {
  entry:=data[12+16*i:]
  copy(entry,table.tag)
  binary.BigEndian.PutUint32(entry[8:],uint32(len(data)))
  binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
  data=append(data,table.data...)
 }
 font,err:=ParseFontContainer(data)
 if err!=nil {t.Fatalf("build font: %v",err)}
 if _,err=font.Metrics();err==nil {t.Fatal("Metrics accepted zero maxp.numGlyphs")}
 if _,err=font.GlyphIndex('A');err==nil {t.Fatal("GlyphIndex accepted zero maxp.numGlyphs")}
}


func TestFontMetricsValidatesUnitsPerEmBoundaries(t *testing.T) {
 makeFont:=func(units uint16)*FontContainer {
  head:=make([]byte,20)
  binary.BigEndian.PutUint16(head[18:],units)
  hhea:=make([]byte,10)
  maxp:=make([]byte,6)
  binary.BigEndian.PutUint16(maxp[4:],1)
  tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp}}
  data:=make([]byte,12+16*len(tables))
  copy(data,"OTTO")
  binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
  for i,table:=range tables {
   entry:=data[12+16*i:]
   copy(entry,table.tag)
   binary.BigEndian.PutUint32(entry[8:],uint32(len(data)))
   binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
   data=append(data,table.data...)
  }
  font,err:=ParseFontContainer(data)
  if err!=nil {t.Fatalf("build font for unitsPerEm %d: %v",units,err)}
  return font
 }
 for _,tc:=range []struct{units uint16;valid bool}{{15,false},{16,true},{16384,true},{16385,false}} {
  t.Run(fmt.Sprintf("unitsPerEm_%d",tc.units),func(t *testing.T) {
   _,err:=makeFont(tc.units).Metrics()
   if tc.valid&&err!=nil {t.Fatalf("rejected valid unitsPerEm %d: %v",tc.units,err)}
   if !tc.valid&&err==nil {t.Fatalf("accepted invalid unitsPerEm %d",tc.units)}
  })
 }
}


func TestFontMetricsRejectsTruncatedRequiredTables(t *testing.T) {
 makeFont:=func(headLength,hheaLength,maxpLength int)*FontContainer {
  head:=make([]byte,headLength)
  if headLength>=20 {binary.BigEndian.PutUint16(head[18:],1000)}
  hhea:=make([]byte,hheaLength)
  maxp:=make([]byte,maxpLength)
  if maxpLength>=6 {binary.BigEndian.PutUint16(maxp[4:],1)}
  tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp}}
  data:=make([]byte,12+16*len(tables))
  copy(data,"OTTO")
  binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
  for i,table:=range tables {
   entry:=data[12+16*i:]
   copy(entry,table.tag)
   binary.BigEndian.PutUint32(entry[8:],uint32(len(data)))
   binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
   data=append(data,table.data...)
  }
  font,err:=ParseFontContainer(data)
  if err!=nil {t.Fatalf("build font: %v",err)}
  return font
 }
 cases:=[]struct{name string;head,hhea,maxp int;valid bool}{
  {"minimum valid lengths",20,10,6,true},
  {"head one byte short",19,10,6,false},
  {"hhea one byte short",20,9,6,false},
  {"maxp one byte short",20,10,5,false},
 }
 for _,tc:=range cases {
  t.Run(tc.name,func(t *testing.T) {
   _,err:=makeFont(tc.head,tc.hhea,tc.maxp).Metrics()
   if tc.valid&&err!=nil {t.Fatalf("rejected minimum valid tables: %v",err)}
   if !tc.valid&&err==nil {t.Fatal("accepted truncated required table")}
  })
 }
}

func TestFontCmap12RejectsInvalidGroups(t *testing.T) {
 makeFont := func(groups [][3]uint32) *FontContainer {
  head := make([]byte, 20)
  binary.BigEndian.PutUint16(head[18:], 1000)
  hhea := make([]byte, 10)
  maxp := make([]byte, 6)
  binary.BigEndian.PutUint16(maxp[4:], 100)
  cmap := make([]byte, 28+12*len(groups))
  binary.BigEndian.PutUint16(cmap[2:], 1)
  binary.BigEndian.PutUint16(cmap[4:], 3)
  binary.BigEndian.PutUint16(cmap[6:], 10)
  binary.BigEndian.PutUint32(cmap[8:], 12)
  sub := cmap[12:]
  binary.BigEndian.PutUint16(sub, 12)
  binary.BigEndian.PutUint32(sub[4:], uint32(16+12*len(groups)))
  binary.BigEndian.PutUint32(sub[12:], uint32(len(groups)))
  for i, group := range groups {
   p := sub[16+12*i:]
   binary.BigEndian.PutUint32(p, group[0])
   binary.BigEndian.PutUint32(p[4:], group[1])
   binary.BigEndian.PutUint32(p[8:], group[2])
  }
  tables := []struct { tag string; data []byte }{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
  data := make([]byte, 12+16*len(tables))
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
  for i, table := range tables {
   entry := data[12+16*i:]
   copy(entry, table.tag)
   binary.BigEndian.PutUint32(entry[8:], uint32(len(data)))
   binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
   data = append(data, table.data...)
  }
  font, err := ParseFontContainer(data)
  if err != nil { t.Fatalf("build font: %v", err) }
  return font
 }
 cases := []struct { name string; groups [][3]uint32 }{
  {"unsorted", [][3]uint32{{0x100, 0x110, 1}, {0x50, 0x60, 20}}},
  {"overlapping", [][3]uint32{{0x100, 0x110, 1}, {0x108, 0x120, 20}}},
  {"glyph range overflow", [][3]uint32{{0x100, 0x110, 95}}},
  {"surrogate-only range", [][3]uint32{{0xd800, 0xdfff, 1}}},
  {"range crossing surrogate block", [][3]uint32{{0xd7ff, 0xe000, 1}}},
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   if _, err := makeFont(tc.groups).GlyphIndex('A'); err == nil { t.Fatal("accepted invalid cmap format 12 groups") }
  })
 }
 if _, err := makeFont([][3]uint32{{0x100, 0x110, 1}, {0x120, 0x130, 20}}).GlyphIndex('A'); err != nil {
  t.Fatalf("rejected ordered non-overlapping groups: %v", err)
 }

 // Verify inclusive start/end lookup, linear glyph progression inside each
 // group, and glyph-zero fallback in the gaps between disjoint groups.
 lookupFont := makeFont([][3]uint32{{0x100, 0x102, 1}, {0x110, 0x111, 10}})
 for _, tc := range []struct {
  scalar rune
  want uint16
 }{
  {0x100, 1}, {0x101, 2}, {0x102, 3},
  {0x103, 0}, {0x10f, 0},
  {0x110, 10}, {0x111, 11}, {0x112, 0},
 } {
  got, err := lookupFont.GlyphIndex(tc.scalar)
  if err != nil || got != tc.want {
   t.Fatalf("GlyphIndex(%U) = %d, err=%v; want %d", tc.scalar, got, err, tc.want)
  }
 }

 languageFont := makeFont([][3]uint32{{0x100, 0x110, 1}})
 languageOffset := int(languageFont.tables["cmap"].Offset) + 12
 binary.BigEndian.PutUint32(languageFont.data[languageOffset+8:], 1)
 if _, err := languageFont.GlyphIndex('A'); err == nil {
  t.Fatal("accepted nonzero cmap format 12 language")
 }

 reservedFont := makeFont([][3]uint32{{0x100, 0x110, 1}})
 cmapTable := reservedFont.tables["cmap"]
 reservedOffset := int(cmapTable.Offset) + 12
 binary.BigEndian.PutUint16(reservedFont.data[reservedOffset+2:], 1)
 if _, err := reservedFont.GlyphIndex('A'); err == nil {
  t.Fatal("accepted nonzero cmap format 12 reserved field")
 }

 badVersionFont := makeFont([][3]uint32{{0x100, 0x110, 1}})
 cmapOffset := int(badVersionFont.tables["cmap"].Offset)
 binary.BigEndian.PutUint16(badVersionFont.data[cmapOffset:], 1)
 if _, err := badVersionFont.GlyphIndex('A'); err == nil {
  t.Fatal("accepted unsupported cmap table version")
 }

 directoryOffsetFont := makeFont([][3]uint32{{0x100, 0x110, 1}})
 cmapOffset = int(directoryOffsetFont.tables["cmap"].Offset)
 binary.BigEndian.PutUint32(directoryOffsetFont.data[cmapOffset+8:], 4)
 if _, err := directoryOffsetFont.GlyphIndex('A'); err == nil {
  t.Fatal("accepted cmap subtable offset into encoding-record directory")
 }

 extraGroupFont := makeFont([][3]uint32{{0x100, 0x110, 1}, {0x120, 0x130, 20}})
 cmapOffset = int(extraGroupFont.tables["cmap"].Offset)
 binary.BigEndian.PutUint32(extraGroupFont.data[cmapOffset+12+12:], 1)
 if _, err := extraGroupFont.GlyphIndex('A'); err == nil {
  t.Fatal("accepted cmap format 12 length with unaccounted group data")
 }

 // Encoding records may legally share an identical subtable offset.
 makeDirectoryVariant := func(shared bool) *FontContainer {
  font := makeFont([][3]uint32{{0x100, 0x110, 1}})
  table := font.tables["cmap"]
  oldStart := int(table.Offset)
  oldEnd := oldStart + int(table.Length)
  oldCmap := font.data[oldStart:oldEnd]
  next := make([]byte, len(oldCmap)+8)
  binary.BigEndian.PutUint16(next[2:], 2)
  binary.BigEndian.PutUint16(next[4:], 3)
  binary.BigEndian.PutUint16(next[6:], 1)
  binary.BigEndian.PutUint32(next[8:], 20)
  binary.BigEndian.PutUint16(next[12:], 3)
  binary.BigEndian.PutUint16(next[14:], 10)
  secondOffset := uint32(20)
  if !shared { secondOffset = 21 }
  binary.BigEndian.PutUint32(next[16:], secondOffset)
  copy(next[20:], oldCmap[12:])
  font.data = append(append([]byte(nil), font.data[:oldStart]...), next...)
  font.tables["cmap"] = FontTable{Offset: table.Offset, Length: uint32(len(next))}
  return font
 }
 if glyph, err := makeDirectoryVariant(true).GlyphIndex(0x100); err != nil || glyph != 1 {
  t.Fatalf("rejected shared cmap subtable offset: glyph=%d err=%v", glyph, err)
 }
 if _, err := makeDirectoryVariant(false).GlyphIndex(0x100); err == nil {
  t.Fatal("accepted cmap format 12 subtable crossing a distinct encoding-record offset")
 }

 makeOrderedDirectory := func(records [][3]uint32) *FontContainer {
  font := makeFont([][3]uint32{{0x100, 0x110, 1}})
  table := font.tables["cmap"]
  oldStart, oldEnd := int(table.Offset), int(table.Offset+table.Length)
  oldCmap := font.data[oldStart:oldEnd]
  next := make([]byte, len(oldCmap)+8*(len(records)-1))
  binary.BigEndian.PutUint16(next[2:], uint16(len(records)))
  for i, record := range records {
   entry := next[4+i*8:]
   binary.BigEndian.PutUint16(entry, uint16(record[0]))
   binary.BigEndian.PutUint16(entry[2:], uint16(record[1]))
   binary.BigEndian.PutUint32(entry[4:], record[2])
  }
  copy(next[4+8*len(records):], oldCmap[12:])
  font.data = append(append([]byte(nil), font.data[:oldStart]...), next...)
  font.tables["cmap"] = FontTable{Offset: table.Offset, Length: uint32(len(next))}
  return font
 }
 if _, err := makeOrderedDirectory([][3]uint32{{3, 1, 20}, {3, 10, 20}}).GlyphIndex(0x100); err != nil {
  t.Fatalf("rejected sorted cmap encoding records: %v", err)
 }
 for _, records := range [][][3]uint32{
  {{3, 10, 20}, {3, 1, 20}},
  {{3, 1, 20}, {3, 1, 20}},
 } {
  if _, err := makeOrderedDirectory(records).GlyphIndex(0x100); err == nil {
   t.Fatalf("accepted unsorted or duplicate cmap encoding records: %v", records)
  }
 }
}

func TestFontCmap4(t *testing.T) {
 head:=make([]byte,20);binary.BigEndian.PutUint16(head[18:],1000)
 hhea:=make([]byte,10);maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],100)
 cmap:=make([]byte,12+34);binary.BigEndian.PutUint16(cmap[2:],1);binary.BigEndian.PutUint16(cmap[4:],3);binary.BigEndian.PutUint16(cmap[6:],1);binary.BigEndian.PutUint32(cmap[8:],12)
 s:=cmap[12:];binary.BigEndian.PutUint16(s,4);binary.BigEndian.PutUint16(s[2:],34);binary.BigEndian.PutUint16(s[6:],4)
 binary.BigEndian.PutUint16(s[8:],4);binary.BigEndian.PutUint16(s[10:],1)
 binary.BigEndian.PutUint16(s[14:],65);binary.BigEndian.PutUint16(s[16:],0xffff)
 binary.BigEndian.PutUint16(s[20:],65);binary.BigEndian.PutUint16(s[22:],0xffff)
 binary.BigEndian.PutUint16(s[24:],0);binary.BigEndian.PutUint16(s[26:],1)
 binary.BigEndian.PutUint16(s[28:],4);binary.BigEndian.PutUint16(s[32:],9)
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"cmap",cmap}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 for _,tc:=range []struct{r rune;want uint16}{{'A',9},{'B',0},{0xffff,0}}{got,err:=f.GlyphIndex(tc.r);if err!=nil||got!=tc.want{t.Fatalf("glyph %U=%d err=%v",tc.r,got,err)}}
 // Format 4 encodes only BMP code points; valid supplementary scalars
 // are not malformed input and simply have no mapping in this subtable.
 for _, scalar := range []rune{0x10000, 0x1f600, 0x10ffff} {
  if glyph, err := f.GlyphIndex(scalar); err != nil || glyph != 0 {
   t.Fatalf("Format-4-only GlyphIndex(%U) = %d, err=%v; want unmapped glyph 0", scalar, glyph, err)
  }
 }

 // Reject values that are not Unicode scalar values even when the selected
 // cmap format would otherwise treat an unmapped value as glyph zero.
 for _, scalar := range []rune{-1, 0xd800, 0xdfff, 0x110000} {
  if glyph, err := f.GlyphIndex(scalar); err == nil {
   t.Fatalf("Format-4-only GlyphIndex(%#x) = %d, nil error; want invalid-scalar error", scalar, glyph)
  }
 }
 // A distinct encoding-record offset inside this subtable must bound its span.
 cmapOffset:=int(f.tables["cmap"].Offset)
 cmapLength:=int(f.tables["cmap"].Length)
 originalSubtable:=append([]byte(nil),f.data[cmapOffset+12:cmapOffset+cmapLength]...)
 f.data=append(f.data,make([]byte,8)...)
 copy(f.data[cmapOffset+20:],originalSubtable)
 cmapEntry:=12+16*3
 binary.BigEndian.PutUint32(f.data[cmapEntry+12:],uint32(cmapLength+8))
 f.tables["cmap"]=FontTable{Offset:uint32(cmapOffset),Length:uint32(cmapLength+8)}
 cmapData:=f.data[cmapOffset:cmapOffset+cmapLength+8]
 binary.BigEndian.PutUint16(cmapData[2:],2)
 binary.BigEndian.PutUint16(cmapData[4:],3);binary.BigEndian.PutUint16(cmapData[6:],1);binary.BigEndian.PutUint32(cmapData[8:],20)
 binary.BigEndian.PutUint16(cmapData[12:],3);binary.BigEndian.PutUint16(cmapData[14:],10);binary.BigEndian.PutUint32(cmapData[16:],21)
 if _,err:=f.GlyphIndex('A');err==nil{t.Fatal("accepted cmap subtable overlapping a distinct encoding-record offset")}

	// Each idRangeOffset is relative to its own word. Exercise two mapped
	// segments whose glyph arrays are adjacent but independently addressed.
	multiCmap := make([]byte, 12+44)
	binary.BigEndian.PutUint16(multiCmap[2:], 1)
	binary.BigEndian.PutUint16(multiCmap[4:], 3)
	binary.BigEndian.PutUint16(multiCmap[6:], 1)
	binary.BigEndian.PutUint32(multiCmap[8:], 12)
	multi := multiCmap[12:]
	binary.BigEndian.PutUint16(multi, 4)
	binary.BigEndian.PutUint16(multi[2:], 44)
	binary.BigEndian.PutUint16(multi[6:], 6)
	binary.BigEndian.PutUint16(multi[8:], 4)
	binary.BigEndian.PutUint16(multi[10:], 1)
	binary.BigEndian.PutUint16(multi[12:], 2)
	for i, code := range []uint16{'A', 'C', 0xffff} {
		binary.BigEndian.PutUint16(multi[14+2*i:], code)
		binary.BigEndian.PutUint16(multi[22+2*i:], code)
	}
	binary.BigEndian.PutUint16(multi[28:], 0xffff)
	binary.BigEndian.PutUint16(multi[30:], 0xfffe)
	binary.BigEndian.PutUint16(multi[32:], 1)
	binary.BigEndian.PutUint16(multi[34:], 6)
	binary.BigEndian.PutUint16(multi[36:], 6)
	binary.BigEndian.PutUint16(multi[40:], 2)
	binary.BigEndian.PutUint16(multi[42:], 4)
	multiMaxp := append([]byte(nil), maxp...)
	binary.BigEndian.PutUint16(multiMaxp[4:], 3)
	multiTables := []struct{ tag string; data []byte }{{"head", head}, {"hhea", hhea}, {"maxp", multiMaxp}, {"cmap", multiCmap}}
	multiData := make([]byte, 12+16*len(multiTables))
	copy(multiData, "OTTO")
	binary.BigEndian.PutUint16(multiData[4:], uint16(len(multiTables)))
	for i, table := range multiTables {
		entry := multiData[12+16*i:]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(len(multiData)))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		multiData = append(multiData, table.data...)
	}
	multiFont, err := ParseFontContainer(multiData)
	if err != nil {
		t.Fatalf("parse Format-4 cmap with multiple idRangeOffset segments: %v", err)
	}
	for _, tc := range []struct { r rune; want uint16 }{{'A', 1}, {'C', 2}} {
		got, err := multiFont.GlyphIndex(tc.r)
		if err != nil || got != tc.want {
			t.Fatalf("GlyphIndex(%q) with independent idRangeOffset = %d, err=%v; want %d", tc.r, got, err, tc.want)
		}
	}

}

func TestFontCmap4RejectsMalformedSegments(t *testing.T) {
 makeFont := func(mutator func([]byte)) *FontContainer {
  head := make([]byte, 20); binary.BigEndian.PutUint16(head[18:], 1000)
  hhea := make([]byte, 10)
  maxp := make([]byte, 6); binary.BigEndian.PutUint16(maxp[4:], 100)
  cmap := make([]byte, 12+34)
  binary.BigEndian.PutUint16(cmap[2:], 1); binary.BigEndian.PutUint16(cmap[4:], 3); binary.BigEndian.PutUint16(cmap[6:], 1); binary.BigEndian.PutUint32(cmap[8:], 12)
  sub := cmap[12:]; binary.BigEndian.PutUint16(sub, 4); binary.BigEndian.PutUint16(sub[2:], 34); binary.BigEndian.PutUint16(sub[6:], 4)
  binary.BigEndian.PutUint16(sub[8:], 4); binary.BigEndian.PutUint16(sub[10:], 1)
  binary.BigEndian.PutUint16(sub[14:], 65); binary.BigEndian.PutUint16(sub[16:], 0xffff)
  binary.BigEndian.PutUint16(sub[20:], 65); binary.BigEndian.PutUint16(sub[22:], 0xffff)
  binary.BigEndian.PutUint16(sub[24:], 0); binary.BigEndian.PutUint16(sub[26:], 1)
  binary.BigEndian.PutUint16(sub[28:], 4); binary.BigEndian.PutUint16(sub[32:], 9)
  if mutator != nil { mutator(sub) }
  tables := []struct { tag string; data []byte }{{"head",head},{"hhea",hhea},{"maxp",maxp},{"cmap",cmap}}
  data := make([]byte,12+16*len(tables)); copy(data,"OTTO"); binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
  for i,table := range tables { entry:=data[12+16*i:]; copy(entry,table.tag); binary.BigEndian.PutUint32(entry[8:],uint32(len(data))); binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data))); data=append(data,table.data...) }
  font,err:=ParseFontContainer(data); if err!=nil { t.Fatalf("build font: %v",err) }; return font
 }
 cases:=[]struct{name string;mutate func([]byte)}{
  {"nonzero reserved pad",func(b []byte){binary.BigEndian.PutUint16(b[18:],1)}},
  {"nonzero language",func(b []byte){binary.BigEndian.PutUint16(b[4:],1)}},
  {"inverted segment range",func(b []byte){binary.BigEndian.PutUint16(b[14:],66)}},
  {"surrogate-only segment",func(b []byte){binary.BigEndian.PutUint16(b[14:],0xd800);binary.BigEndian.PutUint16(b[20:],0xd800);binary.BigEndian.PutUint16(b[28:],0)}},
  {"segment crossing surrogate block",func(b []byte){binary.BigEndian.PutUint16(b[14:],0xe000);binary.BigEndian.PutUint16(b[20:],0xd7ff);binary.BigEndian.PutUint16(b[28:],0)}},
  {"incorrect search range",func(b []byte){binary.BigEndian.PutUint16(b[8:],2)}},
  {"incorrect entry selector",func(b []byte){binary.BigEndian.PutUint16(b[10:],2)}},
  {"incorrect range shift",func(b []byte){binary.BigEndian.PutUint16(b[12:],2)}},
  {"unsorted segments",func(b []byte){binary.BigEndian.PutUint16(b[16:],64);binary.BigEndian.PutUint16(b[22:],64)}},
  {"overlapping segments",func(b []byte){binary.BigEndian.PutUint16(b[22:],65)}},
  {"missing sentinel",func(b []byte){binary.BigEndian.PutUint16(b[22:],0xfffe)}},
  {"invalid sentinel delta",func(b []byte){binary.BigEndian.PutUint16(b[26:],2)}},
  {"invalid sentinel range offset",func(b []byte){binary.BigEndian.PutUint16(b[30:],2)}},
  {"odd glyph offset",func(b []byte){binary.BigEndian.PutUint16(b[28:],3)}},
  {"glyph offset into segment arrays",func(b []byte){binary.BigEndian.PutUint16(b[28:],2)}},
  {"glyph offset beyond subtable",func(b []byte){binary.BigEndian.PutUint16(b[28:],0xfffe)}},
  {"glyph array range exceeds subtable",func(b []byte){binary.BigEndian.PutUint16(b[14:],66)}},
  {"odd glyph array byte length",func(b []byte){binary.BigEndian.PutUint16(b[2:],33)}},
  {"mapping outside glyph domain",func(b []byte){binary.BigEndian.PutUint16(b[24:],100)}},
 }
 for _,tc:=range cases { t.Run(tc.name,func(t *testing.T){if _,err:=makeFont(tc.mutate).GlyphIndex('A');err==nil{t.Fatal("accepted malformed cmap format 4")}}) }
}

func TestFontVerticalMetrics(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	vhea := make([]byte, 36)
	binary.BigEndian.PutUint16(vhea[4:], 900)
	binary.BigEndian.PutUint16(vhea[6:], 0xff06)
	binary.BigEndian.PutUint16(vhea[8:], 50)
	binary.BigEndian.PutUint16(vhea[34:], 2)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 3)
	vmtx := make([]byte, 10)
	binary.BigEndian.PutUint16(vmtx, 1000)
	binary.BigEndian.PutUint16(vmtx[2:], 0xffec)
	binary.BigEndian.PutUint16(vmtx[4:], 1100)
	binary.BigEndian.PutUint16(vmtx[6:], 30)
	binary.BigEndian.PutUint16(vmtx[8:], 0xffd8)
	tables := []struct{ tag string; data []byte }{
		{"head", head}, {"hhea", hhea}, {"vhea", vhea}, {"maxp", maxp}, {"vmtx", vmtx},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil { t.Fatalf("parse vertical metrics fixture: %v", err) }
	metrics, err := font.VerticalMetrics()
	if err != nil { t.Fatal(err) }
	if metrics.Ascent != 900 || metrics.Descent != -250 || metrics.LineGap != 50 || metrics.GlyphCount != 3 {
		t.Fatalf("vertical metrics = %+v", metrics)
	}
	for _, tc := range []struct{ glyph uint16; advance uint16; bearing int16 }{
		{0, 1000, -20}, {1, 1100, 30}, {2, 1100, -40},
	} {
		advance, bearing, err := font.GlyphVerticalMetrics(tc.glyph)
		if err != nil || advance != tc.advance || bearing != tc.bearing {
			t.Errorf("glyph %d vertical metrics = (%d, %d), err=%v; want (%d, %d)",
				tc.glyph, advance, bearing, err, tc.advance, tc.bearing)
		}
	}
	if _, _, err := font.GlyphVerticalMetrics(3); err == nil {
		t.Fatal("accepted out-of-range vertical metric glyph")
	}

	// Horizontal and vertical metric APIs must share the same core head/maxp
	// validation. A malformed unitsPerEm value must not pass only the vertical path.
	badFont := &FontContainer{
		data: append([]byte(nil), font.data...),
		tables: font.tables,
	}
	headTable := badFont.tables["head"]
	binary.BigEndian.PutUint16(badFont.data[int(headTable.Offset)+18:], 15)
	if _, err := badFont.Metrics(); err == nil {
		t.Fatal("Metrics accepted unitsPerEm below the supported range")
	}
	if _, err := badFont.VerticalMetrics(); err == nil {
		t.Fatal("VerticalMetrics accepted unitsPerEm below the supported range")
	}
	if _, _, err := badFont.GlyphVerticalMetrics(0); err == nil {
		t.Fatal("GlyphVerticalMetrics accepted unitsPerEm below the supported range")
	}
}

func TestFontVerticalMetricsRejectsMalformedTables(t *testing.T) {
	for _, tc := range []struct {
		name string
		vheaLength, vmtxLength int
		metricCount uint16
	}{
		{"short vhea", 35, 4, 1},
		{"long vhea", 37, 4, 1},
		{"short vmtx", 36, 3, 1},
		{"trailing vmtx byte", 36, 5, 1},
		{"zero long metric count", 36, 4, 0},
		{"too many long metrics", 36, 4, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			head := make([]byte, 20)
			binary.BigEndian.PutUint16(head[18:], 1000)
			hhea := make([]byte, 10)
			vhea := make([]byte, tc.vheaLength)
			if len(vhea) >= 36 { binary.BigEndian.PutUint16(vhea[34:], tc.metricCount) }
			maxp := make([]byte, 6)
			binary.BigEndian.PutUint16(maxp[4:], 1)
			vmtx := make([]byte, tc.vmtxLength)
			tables := []struct{ tag string; data []byte }{
				{"head", head}, {"hhea", hhea}, {"vhea", vhea}, {"maxp", maxp}, {"vmtx", vmtx},
			}
			data := make([]byte, 12+16*len(tables))
			copy(data, "OTTO")
			binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
			for i, table := range tables {
				offset := len(data)
				data = append(data, table.data...)
				entry := data[12+16*i : 12+16*(i+1)]
				copy(entry, table.tag)
				binary.BigEndian.PutUint32(entry[8:], uint32(offset))
				binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
			}
			font, err := ParseFontContainer(data)
			if err != nil { t.Fatalf("parse malformed fixture: %v", err) }
			if _, err := font.VerticalMetrics(); err == nil {
				t.Fatal("accepted malformed vertical metrics")
			}
			if _, _, err := font.GlyphVerticalMetrics(0); err == nil {
				t.Fatal("accepted malformed vertical glyph metrics")
			}
		})
	}
}

func TestFontHorizontalMetrics(t *testing.T) {
 head:=make([]byte,20);binary.BigEndian.PutUint16(head[18:],1000)
 hhea:=make([]byte,36);binary.BigEndian.PutUint16(hhea[34:],2)
 maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],3)
 hmtx:=make([]byte,10);binary.BigEndian.PutUint16(hmtx,500);binary.BigEndian.PutUint16(hmtx[2:],10);binary.BigEndian.PutUint16(hmtx[4:],600);binary.BigEndian.PutUint16(hmtx[6:],20);binary.BigEndian.PutUint16(hmtx[8:],0xfffb)
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"hmtx",hmtx}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 for _,tc:=range []struct{g uint16;a uint16;b int16}{{0,500,10},{1,600,20},{2,600,-5}}{a,b,err:=f.GlyphHorizontalMetrics(tc.g);if err!=nil||a!=tc.a||b!=tc.b{t.Fatalf("glyph %d: %d %d %v",tc.g,a,b,err)}}
 if _,_,err:=f.GlyphHorizontalMetrics(3);err==nil{t.Fatal("accepted invalid glyph")}
}


func TestCompositeGlyphHorizontalMetricsUseMyMetrics(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:], 5)
	maxp := make([]byte, 32)
	binary.BigEndian.PutUint32(maxp, 0x00010000)
	binary.BigEndian.PutUint16(maxp[4:], 5)
	binary.BigEndian.PutUint16(maxp[28:], 8)
	binary.BigEndian.PutUint16(maxp[30:], 8)
	hmtx := make([]byte, 20)
	for i, metric := range []struct{ advance uint16; bearing int16 }{
		{400, -10}, {500, 20}, {600, 30}, {700, 40}, {800, 50},
	} {
		binary.BigEndian.PutUint16(hmtx[4*i:], metric.advance)
		binary.BigEndian.PutUint16(hmtx[4*i+2:], uint16(metric.bearing))
	}
	simple := make([]byte, 10)
	makeComponent := func(glyph uint16, flags uint16) []byte {
		record := make([]byte, 8)
		binary.BigEndian.PutUint16(record, flags|0x0003)
		binary.BigEndian.PutUint16(record[2:], glyph)
		return record
	}
	makeComposite := func(records ...[]byte) []byte {
		data := make([]byte, 10)
		binary.BigEndian.PutUint16(data, 0xffff)
		for _, record := range records { data = append(data, record...) }
		return data
	}
	glyphs := [][]byte{
		simple,
		simple,
		makeComposite(makeComponent(0, 0x0200|0x0020), makeComponent(1, 0x0200)),
		makeComposite(makeComponent(2, 0x0200)),
		makeComposite(makeComponent(0, 0)),
	}
	loca := make([]byte, 4*(len(glyphs)+1))
	glyf := make([]byte, 0)
	for i, glyphData := range glyphs {
		if len(glyf)&1 != 0 { glyf = append(glyf, 0) }
		binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
		glyf = append(glyf, glyphData...)
	}
	binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))
	tables := []struct{ tag string; data []byte }{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"hmtx", hmtx}, {"loca", loca}, {"glyf", glyf},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil { t.Fatalf("parse USE_MY_METRICS fixture: %v", err) }
	for _, tc := range []struct{ glyph uint16; advance uint16; bearing int16 }{
		{2, 500, 20}, // last flagged component (glyph 1)
		{3, 500, 20}, // nested composite inherits glyph 2's selected metrics
		{4, 800, 50}, // no flag: use the composite's own hmtx entry
	} {
		advance, bearing, err := font.GlyphHorizontalMetrics(tc.glyph)
		if err != nil || advance != tc.advance || bearing != tc.bearing {
			t.Errorf("glyph %d metrics = (%d, %d), err=%v; want (%d, %d)",
				tc.glyph, advance, bearing, err, tc.advance, tc.bearing)
		}
	}

	// Horizontal metrics must reject corruption anywhere in the loca index,
	// even when the requested glyph's own adjacent offsets remain valid.
	invalidLocaData := append([]byte(nil), data...)
	var invalidLocaOffset, invalidGlyfLength uint32
	for i := 0; i < int(binary.BigEndian.Uint16(invalidLocaData[4:])); i++ {
		entry := invalidLocaData[12+16*i : 12+16*(i+1)]
		switch string(entry[:4]) {
		case "loca":
			invalidLocaOffset = binary.BigEndian.Uint32(entry[8:])
		case "glyf":
			invalidGlyfLength = binary.BigEndian.Uint32(entry[12:])
		}
	}
	binary.BigEndian.PutUint32(invalidLocaData[int(invalidLocaOffset)+4:], invalidGlyfLength+2)
	invalidLocaFont, err := ParseFontContainer(invalidLocaData)
	if err != nil { t.Fatalf("parse invalid loca fixture: %v", err) }
	if _, _, err := invalidLocaFont.GlyphHorizontalMetrics(4); err == nil {
		t.Fatal("accepted horizontal metrics with an out-of-range unrelated loca entry")
	}
	if _, err := invalidLocaFont.GlyphOutline(4); err == nil {
		t.Fatal("accepted outline with an out-of-range unrelated loca entry")
	}

	if _, err := invalidLocaFont.SimpleGlyphOutline(4); err == nil {
		t.Fatal("accepted simple outline with an out-of-range unrelated loca entry")
	}

	// The metrics resolver must enforce the same maxp v1.0 component
	// limits as GlyphOutline, including the exact accepted depth boundary.
	fontWithMaxpLimits := func(maxElements, maxDepth uint16) *FontContainer {
		malformed := append([]byte(nil), data...)
		var maxpOffset uint32
		numTables := int(binary.BigEndian.Uint16(malformed[4:]))
		for i := 0; i < numTables; i++ {
			entry := malformed[12+16*i : 12+16*(i+1)]
			if string(entry[:4]) == "maxp" {
				maxpOffset = binary.BigEndian.Uint32(entry[8:])
				break
			}
		}
		binary.BigEndian.PutUint16(malformed[int(maxpOffset)+28:], maxElements)
		binary.BigEndian.PutUint16(malformed[int(maxpOffset)+30:], maxDepth)
		parsed, parseErr := ParseFontContainer(malformed)
		if parseErr != nil { t.Fatalf("parse maxp-limited font: %v", parseErr) }
		return parsed
	}
	if _, _, err := fontWithMaxpLimits(1, 8).GlyphHorizontalMetrics(2); err == nil {
		t.Error("accepted more components than maxp.maxComponentElements")
	}
	if _, _, err := fontWithMaxpLimits(8, 1).GlyphHorizontalMetrics(3); err == nil {
		t.Error("accepted nested composite deeper than maxp.maxComponentDepth")
	}
	if _, _, err := fontWithMaxpLimits(8, 2).GlyphHorizontalMetrics(3); err != nil {
		t.Errorf("rejected nested composite at maxp.maxComponentDepth boundary: %v", err)
	}

	fontWithTruncatedMaxp := func() *FontContainer {
		malformed := append([]byte(nil), data...)
		numTables := int(binary.BigEndian.Uint16(malformed[4:]))
		for i := 0; i < numTables; i++ {
			entry := malformed[12+16*i : 12+16*(i+1)]
			if string(entry[:4]) == "maxp" {
				// Expose only the six-byte maxp v1.0 header through the
				// table directory while leaving the fixture backing bytes intact.
				binary.BigEndian.PutUint32(entry[12:], 6)
				break
			}
		}
		parsed, parseErr := ParseFontContainer(malformed)
		if parseErr != nil { t.Fatalf("parse truncated maxp font: %v", parseErr) }
		return parsed
	}
	if _, _, err := fontWithTruncatedMaxp().GlyphHorizontalMetrics(3); err == nil {
		t.Error("accepted composite horizontal metrics with truncated maxp version 1.0")
	}

	// Build each malformed font by mutating the backing SFNT bytes before
	// parsing. glyphData and Table intentionally return defensive copies.
	fontWithComponentFlags := func(glyph uint16, componentOffset int, flags uint16) *FontContainer {
		malformed := append([]byte(nil), data...)
		var locaOffset, glyfOffset uint32
		numTables := int(binary.BigEndian.Uint16(malformed[4:]))
		for i := 0; i < numTables; i++ {
			entry := malformed[12+16*i : 12+16*(i+1)]
			switch string(entry[:4]) {
			case "loca":
				locaOffset = binary.BigEndian.Uint32(entry[8:])
			case "glyf":
				glyfOffset = binary.BigEndian.Uint32(entry[8:])
			}
		}
		glyphStart := binary.BigEndian.Uint32(malformed[int(locaOffset)+4*int(glyph):])
		binary.BigEndian.PutUint16(malformed[int(glyfOffset+glyphStart)+componentOffset:], flags)
		parsed, parseErr := ParseFontContainer(malformed)
		if parseErr != nil {
			t.Fatalf("parse mutated composite glyph %d: %v", glyph, parseErr)
		}
		return parsed
	}

	// SCALED_COMPONENT_OFFSET and UNSCALED_COMPONENT_OFFSET are mutually
	// exclusive; either flag alone is valid, but setting both is malformed.
	for _, flag := range []uint16{0x0800, 0x1000} {
		flagFont := fontWithComponentFlags(4, 10, 0x0003|flag)
		if _, _, err := flagFont.GlyphHorizontalMetrics(4); err != nil {
			t.Errorf("rejected component offset flag %#04x by itself: %v", flag, err)
		}
	}
	conflictingFlagsFont := fontWithComponentFlags(4, 10, 0x0003|0x0800|0x1000)
	if _, _, err := conflictingFlagsFont.GlyphHorizontalMetrics(4); err == nil {
		t.Fatal("accepted conflicting scaled and unscaled component offset flags")
	}

	// The first composite component establishes the origin and therefore
	// must use XY arguments, not point-number attachment.
	firstComponentFont := fontWithComponentFlags(2, 10, 0x0200|0x0020|0x0001)
	if _, _, err := firstComponentFont.GlyphHorizontalMetrics(2); err == nil {
		t.Fatal("accepted point-number attachment on the first composite component")
	}

	// OVERLAP_COMPOUND is permitted only on the first component record.
	secondComponentFont := fontWithComponentFlags(2, 18, 0x0200|0x0400|0x0003)
	if _, _, err := secondComponentFont.GlyphHorizontalMetrics(2); err == nil {
		t.Fatal("accepted OVERLAP_COMPOUND on a non-first component")
	}

	// A non-metric component still participates in the composite graph:
	// nested cycles and maxp depth violations must not be hidden by omitting
	// USE_MY_METRICS on the branch that contains them.
	nonMetricCycleData := append([]byte(nil), data...)
	var cycleLocaOffset, cycleGlyfOffset uint32
	for i := 0; i < int(binary.BigEndian.Uint16(nonMetricCycleData[4:])); i++ {
		entry := nonMetricCycleData[12+16*i : 12+16*(i+1)]
		switch string(entry[:4]) {
		case "loca":
			cycleLocaOffset = binary.BigEndian.Uint32(entry[8:])
		case "glyf":
			cycleGlyfOffset = binary.BigEndian.Uint32(entry[8:])
		}
	}
	glyphTwoStart := binary.BigEndian.Uint32(nonMetricCycleData[int(cycleLocaOffset)+4*2:])
	secondComponent := int(cycleGlyfOffset+glyphTwoStart) + 18
	binary.BigEndian.PutUint16(nonMetricCycleData[secondComponent:], 0x0003) // clear USE_MY_METRICS
	binary.BigEndian.PutUint16(nonMetricCycleData[secondComponent+2:], 3) // glyph 3 points back to glyph 2
	nonMetricCycleFont, err := ParseFontContainer(nonMetricCycleData)
	if err != nil { t.Fatalf("parse non-metric cycle fixture: %v", err) }
	if _, _, err := nonMetricCycleFont.GlyphHorizontalMetrics(2); err == nil {
		t.Fatal("accepted a cycle hidden in a non-USE_MY_METRICS component subtree")
	}

	// The same unselected branch must enforce maxComponentDepth even when
	// it is acyclic: glyph 2 -> glyph 3 -> glyph 4 (simple).
	nonMetricDepthData := append([]byte(nil), data...)
	var depthLocaOffset, depthGlyfOffset uint32
	for i := 0; i < int(binary.BigEndian.Uint16(nonMetricDepthData[4:])); i++ {
		entry := nonMetricDepthData[12+16*i : 12+16*(i+1)]
		switch string(entry[:4]) {
		case "loca":
			depthLocaOffset = binary.BigEndian.Uint32(entry[8:])
		case "glyf":
			depthGlyfOffset = binary.BigEndian.Uint32(entry[8:])
		}
	}
	glyphTwoOffset := binary.BigEndian.Uint32(nonMetricDepthData[int(depthLocaOffset)+4*2:])
	glyphThreeOffset := binary.BigEndian.Uint32(nonMetricDepthData[int(depthLocaOffset)+4*3:])
	glyphTwoSecond := int(depthGlyfOffset+glyphTwoOffset) + 18
	glyphThreeChild := int(depthGlyfOffset+glyphThreeOffset) + 12
	binary.BigEndian.PutUint16(nonMetricDepthData[glyphTwoSecond:], 0x0003) // clear USE_MY_METRICS
	binary.BigEndian.PutUint16(nonMetricDepthData[glyphTwoSecond+2:], 3)
	binary.BigEndian.PutUint16(nonMetricDepthData[glyphThreeChild+2:], 4)
	depthMaxpOffset := -1
	for i := 0; i < int(binary.BigEndian.Uint16(nonMetricDepthData[4:])); i++ {
		entry := nonMetricDepthData[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "maxp" {
			depthMaxpOffset = int(binary.BigEndian.Uint32(entry[8:]))
			break
		}
	}
	if depthMaxpOffset < 0 { t.Fatal("missing maxp table in depth fixture") }
	binary.BigEndian.PutUint16(nonMetricDepthData[depthMaxpOffset+30:], 1)
	nonMetricDepthFont, err := ParseFontContainer(nonMetricDepthData)
	if err != nil { t.Fatalf("parse non-metric depth fixture: %v", err) }
	if _, _, err := nonMetricDepthFont.GlyphHorizontalMetrics(2); err == nil {
		t.Fatal("accepted maxComponentDepth overflow hidden in a non-USE_MY_METRICS branch")
	}

	// Every component glyph index must be valid, even when that component
	// does not carry USE_MY_METRICS and is not recursively selected.
	invalidChildData := append([]byte(nil), data...)
	var locaOffset, glyfOffset uint32
	for i := 0; i < int(binary.BigEndian.Uint16(invalidChildData[4:])); i++ {
		entry := invalidChildData[12+16*i : 12+16*(i+1)]
		switch string(entry[:4]) {
		case "loca":
			locaOffset = binary.BigEndian.Uint32(entry[8:])
		case "glyf":
			glyfOffset = binary.BigEndian.Uint32(entry[8:])
		}
	}
	glyphStart := binary.BigEndian.Uint32(invalidChildData[int(locaOffset)+4*4:])
	binary.BigEndian.PutUint16(invalidChildData[int(glyfOffset+glyphStart)+12:], 5)
	invalidChildFont, err := ParseFontContainer(invalidChildData)
	if err != nil {
		t.Fatalf("parse invalid component glyph fixture: %v", err)
	}
	if _, _, err := invalidChildFont.GlyphHorizontalMetrics(4); err == nil {
		t.Fatal("accepted out-of-range non-metric composite component glyph")
	}

	// Horizontal metric lookup must reject malformed composite bounds just
	// like the full outline decoder does.
	invalidBoundsData := append([]byte(nil), data...)
	var boundsLocaOffset, boundsGlyfOffset uint32
	for i := 0; i < int(binary.BigEndian.Uint16(invalidBoundsData[4:])); i++ {
		entry := invalidBoundsData[12+16*i : 12+16*(i+1)]
		switch string(entry[:4]) {
		case "loca":
			boundsLocaOffset = binary.BigEndian.Uint32(entry[8:])
		case "glyf":
			boundsGlyfOffset = binary.BigEndian.Uint32(entry[8:])
		}
	}
	boundsGlyphStart := binary.BigEndian.Uint32(invalidBoundsData[int(boundsLocaOffset)+4*4:])
	boundsGlyph := int(boundsGlyfOffset + boundsGlyphStart)
	binary.BigEndian.PutUint16(invalidBoundsData[boundsGlyph+2:], 1) // xMin > xMax
	invalidBoundsFont, err := ParseFontContainer(invalidBoundsData)
	if err != nil {
		t.Fatalf("parse invalid composite bounds fixture: %v", err)
	}
	if _, _, err := invalidBoundsFont.GlyphHorizontalMetrics(4); err == nil {
		t.Fatal("accepted composite glyph with reversed horizontal bounds")
	}
}

func TestFontHorizontalMetricsRejectsIncorrectTableLength(t *testing.T) {
 for _,tc:=range []struct{name string;hmtxLength int}{{"truncated",3},{"trailing byte",5}} {
  head:=make([]byte,20);binary.BigEndian.PutUint16(head[18:],1000)
  hhea:=make([]byte,36);binary.BigEndian.PutUint16(hhea[34:],1)
  maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],1)
  hmtx:=make([]byte,tc.hmtxLength)
  tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"hmtx",hmtx}}
  data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
  for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
  f,err:=ParseFontContainer(data);if err!=nil{t.Fatalf("%s: build font: %v",tc.name,err)}
  if _,_,err=f.GlyphHorizontalMetrics(0);err==nil{t.Errorf("%s: accepted hmtx length %d",tc.name,tc.hmtxLength)}
 }
}

func TestFontHorizontalMetricsRejectsIncorrectHeaderLength(t *testing.T) {
 for _,tc:=range []struct{name string;hheaLength int}{{"truncated",35},{"trailing byte",37}} {
  head:=make([]byte,20);binary.BigEndian.PutUint16(head[18:],1000)
  hhea:=make([]byte,tc.hheaLength)
  maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],1)
  hmtx:=make([]byte,4)
  tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"hmtx",hmtx}}
  data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
  for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
  f,err:=ParseFontContainer(data);if err!=nil{t.Fatalf("%s: build font: %v",tc.name,err)}
  if _,_,err=f.GlyphHorizontalMetrics(0);err==nil{t.Errorf("%s: accepted hhea length %d",tc.name,tc.hheaLength)}
 }
}



func TestFontHorizontalMetricsAcceptsAllLongMetrics(t *testing.T) {
 head:=make([]byte,20);binary.BigEndian.PutUint16(head[18:],1000)
 hhea:=make([]byte,36);binary.BigEndian.PutUint16(hhea[34:],2)
 maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],2)
 hmtx:=make([]byte,8)
 binary.BigEndian.PutUint16(hmtx,400);binary.BigEndian.PutUint16(hmtx[2:],0xfff6)
 binary.BigEndian.PutUint16(hmtx[4:],600);binary.BigEndian.PutUint16(hmtx[6:],20)
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"hmtx",hmtx}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatalf("build font: %v",err)}
 for _,tc:=range []struct{glyph uint16;advance uint16;bearing int16}{{0,400,-10},{1,600,20}} {
  advance,bearing,err:=f.GlyphHorizontalMetrics(tc.glyph)
  if err!=nil||advance!=tc.advance||bearing!=tc.bearing{t.Errorf("glyph %d: advance=%d bearing=%d err=%v",tc.glyph,advance,bearing,err)}
 }
}

func TestFontHorizontalMetricsRejectsInvalidMetricCount(t *testing.T) {
 for _,tc:=range []struct{name string;metricCount uint16}{{"zero",0},{"greater than glyph count",2}} {
  head:=make([]byte,20);binary.BigEndian.PutUint16(head[18:],1000)
  hhea:=make([]byte,36);binary.BigEndian.PutUint16(hhea[34:],tc.metricCount)
  maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],1)
  hmtx:=make([]byte,4)
  tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"hmtx",hmtx}}
  data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
  for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
  f,err:=ParseFontContainer(data);if err!=nil{t.Fatalf("%s: build font: %v",tc.name,err)}
  if _,_,err=f.GlyphHorizontalMetrics(0);err==nil{t.Errorf("%s: accepted numberOfLongHorMetrics=%d for one glyph",tc.name,tc.metricCount)}
 }
}

func TestFontHorizontalMetricsRejectsNonzeroReservedHeaderFields(t *testing.T) {
 for _,tc:=range []struct{name string;offset int}{{"reserved byte 24",24},{"reserved byte 25",25},{"reserved byte 26",26},{"reserved byte 27",27},{"reserved byte 28",28},{"reserved byte 29",29},{"reserved byte 30",30},{"reserved byte 31",31},{"metric data format high byte",32},{"metric data format low byte",33}} {
  head:=make([]byte,20);binary.BigEndian.PutUint16(head[18:],1000)
  hhea:=make([]byte,36);binary.BigEndian.PutUint16(hhea[34:],1);hhea[tc.offset]=1
  maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],1)
  hmtx:=make([]byte,4)
  tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"hmtx",hmtx}}
  data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
  for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
  f,err:=ParseFontContainer(data);if err!=nil{t.Fatalf("%s: build font: %v",tc.name,err)}
  if _,_,err=f.GlyphHorizontalMetrics(0);err==nil{t.Errorf("%s: accepted nonzero hhea field at byte %d",tc.name,tc.offset)}
 }
}

func TestSimpleGlyphOutline(t *testing.T) {
 head:=make([]byte,54);binary.BigEndian.PutUint16(head[18:],1000);binary.BigEndian.PutUint16(head[50:],1)
 hhea:=make([]byte,10);maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],2)
 loca:=make([]byte,12);binary.BigEndian.PutUint32(loca[4:],17);binary.BigEndian.PutUint32(loca[8:],17)
 glyf:=make([]byte,17);binary.BigEndian.PutUint16(glyf,1);binary.BigEndian.PutUint16(glyf[10:],1)
 glyf[14]=0x31;glyf[15]=0x33;glyf[16]=20
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"loca",loca},{"glyf",glyf}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 o,err:=f.SimpleGlyphOutline(0);if err!=nil||len(o.Contours)!=1||len(o.Contours[0])!=2{t.Fatalf("outline=%+v err=%v",o,err)}
 if o.Contours[0][0]!=(GlyphPoint{0,0,true})||o.Contours[0][1]!=(GlyphPoint{20,0,true}){t.Fatalf("points=%+v",o.Contours)}
 o,err=f.SimpleGlyphOutline(1);if err!=nil||len(o.Contours)!=0{t.Fatalf("empty=%+v err=%v",o,err)}
 if _,err=f.SimpleGlyphOutline(2);err==nil{t.Fatal("accepted invalid glyph")}
 // OVERLAP_SIMPLE (bit 6) is valid metadata and must not affect outline decoding.
 var glyfOffset uint32
 for i:=0;i<int(binary.BigEndian.Uint16(data[4:]));i++ {
  entry:=data[12+16*i:]
  if string(entry[:4])=="glyf" { glyfOffset=binary.BigEndian.Uint32(entry[8:]);break }
 }
 overlapSimple:=append([]byte(nil),data...)
 overlapSimple[int(glyfOffset)+14]|=0x40
 overlapFont,parseErr:=ParseFontContainer(overlapSimple)
 if parseErr!=nil { t.Fatalf("parse OVERLAP_SIMPLE fixture: %v",parseErr) }
 for name,decode:=range map[string]func(uint16)(GlyphOutline,error){
  "SimpleGlyphOutline":overlapFont.SimpleGlyphOutline,
  "GlyphOutline":overlapFont.GlyphOutline,
 } {
  if outline,outlineErr:=decode(0);outlineErr!=nil || len(outline.Contours)!=1 || len(outline.Contours[0])!=2 {
   t.Errorf("%s rejected OVERLAP_SIMPLE metadata or returned an invalid outline: outline=%+v err=%v",name,outline,outlineErr)
  }
 }
 // OVERLAP_SIMPLE is only valid on the first encoded flag byte.
 laterOverlap:=append([]byte(nil),data...)
 laterOverlap[int(glyfOffset)+15]|=0x40
 laterOverlapFont,laterParseErr:=ParseFontContainer(laterOverlap)
 if laterParseErr!=nil { t.Fatalf("parse misplaced OVERLAP_SIMPLE fixture: %v",laterParseErr) }
 for name,decode:=range map[string]func(uint16)(GlyphOutline,error){
  "SimpleGlyphOutline":laterOverlapFont.SimpleGlyphOutline,
  "GlyphOutline":laterOverlapFont.GlyphOutline,
 } {
  if _,outlineErr:=decode(0);outlineErr==nil { t.Errorf("%s accepted OVERLAP_SIMPLE on a later flag byte",name) }
 }
 // Bit 7 remains reserved and must be rejected by both outline APIs.
 for _,reserved:=range []byte{0x80} {
  malformed:=append([]byte(nil),data...)
  malformed[int(glyfOffset)+14]|=reserved
  badFont,parseErr:=ParseFontContainer(malformed)
  if parseErr!=nil { t.Fatalf("parse reserved-point-flag fixture %02x: %v",reserved,parseErr) }
  if _,outlineErr:=badFont.SimpleGlyphOutline(0);outlineErr==nil { t.Errorf("SimpleGlyphOutline accepted reserved point flag %02x",reserved) }
  if _,outlineErr:=badFont.GlyphOutline(0);outlineErr==nil { t.Errorf("GlyphOutline accepted reserved point flag %02x",reserved) }
 }
 // Signed glyph header bounds must not be reversed on either axis.
 var boundsGlyfOffset uint32
 for i:=0;i<int(binary.BigEndian.Uint16(data[4:]));i++ {
  entry:=data[12+16*i:]
  if string(entry[:4])=="glyf" { boundsGlyfOffset=binary.BigEndian.Uint32(entry[8:]);break }
 }
 for _,tc:=range []struct{name string;offset int;value int16}{
  {"xMin greater than xMax",2,10},
  {"yMin greater than yMax",4,10},
 } {
  malformed:=append([]byte(nil),data...)
  binary.BigEndian.PutUint16(malformed[int(boundsGlyfOffset)+tc.offset:],uint16(tc.value))
  badFont,parseErr:=ParseFontContainer(malformed)
  if parseErr!=nil { t.Fatalf("parse %s fixture: %v",tc.name,parseErr) }
  if _,outlineErr:=badFont.SimpleGlyphOutline(0);outlineErr==nil { t.Errorf("accepted glyph with %s",tc.name) }
 }
 var locaTableOffset,glyfLengthField int
 for i:=0;i<int(binary.BigEndian.Uint16(data[4:]));i++ {
  entry:=data[12+16*i:]
  switch string(entry[:4]) {
  case "loca":locaTableOffset=int(binary.BigEndian.Uint32(entry[8:]))
  case "glyf":glyfLengthField=12+16*i+12
  }
 }
 for _,tc:=range []struct{name string;tail byte;wantError bool}{
  {"zero alignment padding",0,false},
  {"non-zero trailing byte",0x7f,true},
 } {
  malformed:=append([]byte(nil),data...)
  insertAt:=int(boundsGlyfOffset)+17
  malformed=append(malformed[:insertAt],append([]byte{tc.tail},malformed[insertAt:]...)...)
  binary.BigEndian.PutUint32(malformed[locaTableOffset+4:],18)
  binary.BigEndian.PutUint32(malformed[locaTableOffset+8:],18)
  binary.BigEndian.PutUint32(malformed[glyfLengthField:],18)
  badFont,parseErr:=ParseFontContainer(malformed)
  if parseErr!=nil { t.Fatalf("parse %s fixture: %v",tc.name,parseErr) }
  _,outlineErr:=badFont.SimpleGlyphOutline(0)
  if tc.wantError && outlineErr==nil { t.Errorf("accepted %s",tc.name) }
  if !tc.wantError && outlineErr!=nil { t.Errorf("rejected %s: %v",tc.name,outlineErr) }
 }
 // The neighboring loca entries must preserve monotonic glyph record ranges.
 malformedLoca:=append([]byte(nil),data...)
 binary.BigEndian.PutUint32(malformedLoca[locaTableOffset+8:],16)
 badLocaFont,parseErr:=ParseFontContainer(malformedLoca)
 if parseErr!=nil { t.Fatalf("parse descending-loca fixture: %v",parseErr) }
 if _,outlineErr:=badLocaFont.SimpleGlyphOutline(0);outlineErr==nil { t.Error("SimpleGlyphOutline accepted a descending next loca offset") }
 if _,outlineErr:=badLocaFont.GlyphOutline(0);outlineErr==nil { t.Error("GlyphOutline accepted a descending next loca offset") }
 // The preceding loca entry must not point beyond the requested glyph start.
 precedingLoca:=append([]byte(nil),data...)
 binary.BigEndian.PutUint32(precedingLoca[locaTableOffset:],18)
 precedingFont,parseErr:=ParseFontContainer(precedingLoca)
 if parseErr!=nil { t.Fatalf("parse out-of-order preceding-loca fixture: %v",parseErr) }
 if _,outlineErr:=precedingFont.SimpleGlyphOutline(1);outlineErr==nil { t.Error("SimpleGlyphOutline accepted a preceding loca offset beyond the glyph start") }
 if _,outlineErr:=precedingFont.GlyphOutline(1);outlineErr==nil { t.Error("GlyphOutline accepted a preceding loca offset beyond the glyph start") }

 // loca must contain exactly numGlyphs+1 entries, not a truncated or padded index.
 locaLengthField:=-1
 for i:=0;i<int(binary.BigEndian.Uint16(data[4:]));i++ {
  entry:=data[12+16*i:]
  if string(entry[:4])=="loca" {locaLengthField=12+16*i+12;break}
 }
 if locaLengthField<0 {t.Fatal("missing loca directory entry")}
 shortLoca:=append([]byte(nil),data...)
 binary.BigEndian.PutUint32(shortLoca[locaLengthField:],11)
 shortFont,parseErr:=ParseFontContainer(shortLoca)
 if parseErr!=nil {t.Fatalf("parse short-loca fixture: %v",parseErr)}
 if _,outlineErr:=shortFont.SimpleGlyphOutline(0);outlineErr==nil {t.Error("SimpleGlyphOutline accepted a truncated loca table")}
 if _,outlineErr:=shortFont.GlyphOutline(0);outlineErr==nil {t.Error("GlyphOutline accepted a truncated loca table")}

 // An extra loca byte is kept outside glyf so the container itself remains valid.
 extraLoca:=append([]byte(nil),data...)
 glyfDirectoryOffsetField:=-1
 for i:=0;i<int(binary.BigEndian.Uint16(extraLoca[4:]));i++ {
  entry:=extraLoca[12+16*i:]
  if string(entry[:4])=="glyf" {glyfDirectoryOffsetField=12+16*i+8;break}
 }
 if glyfDirectoryOffsetField<0 {t.Fatal("missing glyf directory entry")}
 insertAt:=int(boundsGlyfOffset)
 extraLoca=append(extraLoca[:insertAt],append([]byte{0},extraLoca[insertAt:]...)...)
 binary.BigEndian.PutUint32(extraLoca[locaLengthField:],13)
 binary.BigEndian.PutUint32(extraLoca[glyfDirectoryOffsetField:],boundsGlyfOffset+1)
 extraFont,parseErr:=ParseFontContainer(extraLoca)
 if parseErr!=nil {t.Fatalf("parse oversized-loca fixture: %v",parseErr)}
 if _,outlineErr:=extraFont.SimpleGlyphOutline(0);outlineErr==nil {t.Error("SimpleGlyphOutline accepted an oversized loca table")}
 if _,outlineErr:=extraFont.GlyphOutline(0);outlineErr==nil {t.Error("GlyphOutline accepted an oversized loca table")}
}

func TestShortLocaGlyphOutline(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	// indexToLocFormat defaults to zero: short loca entries are divided by two.
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)
	glyf := make([]byte, 18)
	binary.BigEndian.PutUint16(glyf, 1)
	binary.BigEndian.PutUint16(glyf[10:], 1)
	glyf[14], glyf[15], glyf[16] = 0x31, 0x33, 20
	loca := make([]byte, 6)
	binary.BigEndian.PutUint16(loca[2:], 9)
	binary.BigEndian.PutUint16(loca[4:], 9)

	buildFont := func(locaData []byte) []byte {
		tables := []struct {
			tag  string
			data []byte
		}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", locaData}, {"glyf", glyf}}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i:]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		return data
	}

	font, err := ParseFontContainer(buildFont(loca))
	if err != nil {
		t.Fatal(err)
	}
	for name, decode := range map[string]func(uint16) (GlyphOutline, error){
		"simple":    font.SimpleGlyphOutline,
		"composite": font.GlyphOutline,
	} {
		outline, decodeErr := decode(0)
		if decodeErr != nil || len(outline.Contours) != 1 || len(outline.Contours[0]) != 2 {
			t.Errorf("%s short-loca outline=%+v err=%v", name, outline, decodeErr)
		}
	}
	if empty, emptyErr := font.GlyphOutline(1); emptyErr != nil || len(empty.Contours) != 0 {
		t.Errorf("empty short-loca glyph=%+v err=%v", empty, emptyErr)
	}

	// The final short-loca entry is a byte offset multiplied by two. A
	// descending final entry and an entry beyond glyf must both be rejected.
	for _, tc := range []struct {
		name   string
		offset uint16
	}{
		{"descending", 8},
		{"out of bounds", 10},
	} {
		malformedLoca := append([]byte(nil), loca...)
		binary.BigEndian.PutUint16(malformedLoca[4:], tc.offset)
		badFont, parseErr := ParseFontContainer(buildFont(malformedLoca))
		if parseErr != nil {
			t.Fatalf("parse %s short-loca fixture: %v", tc.name, parseErr)
		}
		if _, outlineErr := badFont.SimpleGlyphOutline(0); outlineErr == nil {
			t.Errorf("SimpleGlyphOutline accepted %s short-loca offset", tc.name)
		}
		if _, outlineErr := badFont.GlyphOutline(0); outlineErr == nil {
			t.Errorf("GlyphOutline accepted %s short-loca offset", tc.name)
		}
	}

	truncatedLoca := append([]byte(nil), loca[:4]...)
	shortFont, err := ParseFontContainer(buildFont(truncatedLoca))
	if err != nil {
		t.Fatalf("parse truncated short-loca fixture: %v", err)
	}
	if _, err := shortFont.GlyphOutline(0); err == nil {
		t.Fatal("GlyphOutline accepted a truncated short-loca table")
	}

	oversizedLoca := append(append([]byte(nil), loca...), 0, 0)
	oversizedFont, err := ParseFontContainer(buildFont(oversizedLoca))
	if err != nil {
		t.Fatalf("parse oversized short-loca fixture: %v", err)
	}
	if _, err := oversizedFont.SimpleGlyphOutline(0); err == nil {
		t.Fatal("SimpleGlyphOutline accepted an oversized short-loca table")
	}
	if _, err := oversizedFont.GlyphOutline(0); err == nil {
		t.Fatal("GlyphOutline accepted an oversized short-loca table")
	}
}

func TestCompositeGlyphOutline(t *testing.T) {
 head:=make([]byte,54);binary.BigEndian.PutUint16(head[18:],1000);binary.BigEndian.PutUint16(head[50:],1)
 hhea:=make([]byte,10);maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],3)
 simple:=make([]byte,17);binary.BigEndian.PutUint16(simple,1);binary.BigEndian.PutUint16(simple[10:],1);simple[14]=0x31;simple[15]=0x33;simple[16]=20
 comp:=make([]byte,20);binary.BigEndian.PutUint16(comp,0xffff);binary.BigEndian.PutUint16(comp[10:],0x0b);binary.BigEndian.PutUint16(comp[12:],0);binary.BigEndian.PutUint16(comp[14:],10);binary.BigEndian.PutUint16(comp[16:],5);binary.BigEndian.PutUint16(comp[18:],8192)
 cycle:=make([]byte,16);binary.BigEndian.PutUint16(cycle,0xffff);binary.BigEndian.PutUint16(cycle[10:],3);binary.BigEndian.PutUint16(cycle[12:],2)
 glyf:=append(append(append([]byte{},simple...),comp...),cycle...)
 loca:=make([]byte,16);binary.BigEndian.PutUint32(loca[4:],17);binary.BigEndian.PutUint32(loca[8:],37);binary.BigEndian.PutUint32(loca[12:],53)
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"loca",loca},{"glyf",glyf}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{offset:=len(data);data=append(data,tab.data...);e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(offset));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)))}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 var boundsGlyfOffset uint32
 for i:=0;i<int(binary.BigEndian.Uint16(data[4:]));i++{
  entry:=data[12+16*i:]
  if string(entry[:4])=="glyf"{boundsGlyfOffset=binary.BigEndian.Uint32(entry[8:]);break}
 }

 // XY component offsets have distinct scaled and unscaled interpretations.
 // Keep this fixture minimal so only the offset-mode flag differs.
 makeOffsetFont:=func(offsetFlag uint16)*FontContainer{
  component:=make([]byte,20)
  binary.BigEndian.PutUint16(component,0xffff)
  binary.BigEndian.PutUint16(component[10:],0x000b|offsetFlag) // words, XY args, uniform scale
  binary.BigEndian.PutUint16(component[12:],0)
  binary.BigEndian.PutUint16(component[14:],10)
  binary.BigEndian.PutUint16(component[16:],20)
  binary.BigEndian.PutUint16(component[18:],24576) // 1.5 in F2Dot14
  glyphData:=append(append([]byte(nil),simple...),component...)
  offsetHead:=append([]byte(nil),head...)
  offsetMaxp:=append([]byte(nil),maxp...)
  binary.BigEndian.PutUint16(offsetMaxp[4:],2)
  offsetLoca:=make([]byte,12)
  binary.BigEndian.PutUint32(offsetLoca[4:],uint32(len(simple)))
  binary.BigEndian.PutUint32(offsetLoca[8:],uint32(len(glyphData)))
  offsetTables:=[]struct{tag string;data []byte}{{"head",offsetHead},{"hhea",hhea},{"maxp",offsetMaxp},{"loca",offsetLoca},{"glyf",glyphData}}
  offsetFontData:=make([]byte,12+16*len(offsetTables))
  copy(offsetFontData,"OTTO")
  binary.BigEndian.PutUint16(offsetFontData[4:],uint16(len(offsetTables)))
  for i,table:=range offsetTables{
   tableOffset:=len(offsetFontData)
   offsetFontData=append(offsetFontData,table.data...)
   entry:=offsetFontData[12+16*i:12+16*(i+1)]
   copy(entry,table.tag)
   binary.BigEndian.PutUint32(entry[8:],uint32(tableOffset))
   binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
  }
  offsetFont,parseErr:=ParseFontContainer(offsetFontData)
  if parseErr!=nil{t.Fatalf("parse component offset fixture %#x: %v",offsetFlag,parseErr)}
  return offsetFont
 }
 for _,tc:=range []struct{name string;flag uint16;want GlyphPoint}{
  {name:"scaled offset",flag:0x0800,want:GlyphPoint{15,30,true}},
  {name:"unscaled offset",flag:0x1000,want:GlyphPoint{10,20,true}},
 }{
  t.Run(tc.name,func(t *testing.T){
   outline,outlineErr:=makeOffsetFont(tc.flag).GlyphOutline(1)
   if outlineErr!=nil{t.Fatalf("decode %s: %v",tc.name,outlineErr)}
   if len(outline.Contours)!=1||len(outline.Contours[0])!=2{t.Fatalf("%s outline=%+v; want one two-point contour",tc.name,outline)}
   if got:=outline.Contours[0][0];got!=tc.want{t.Fatalf("%s origin=%+v; want %+v",tc.name,got,tc.want)}
   wantEnd:=GlyphPoint{tc.want.X+30,tc.want.Y,true}
   if got:=outline.Contours[0][1];got!=wantEnd{t.Fatalf("%s endpoint=%+v; want %+v",tc.name,got,wantEnd)}
  })
 }
 // A full 2x2 matrix must transform scaled XY offsets using both
 // coordinates, including off-diagonal shear/rotation terms.
 matrixComponent:=make([]byte,26)
 binary.BigEndian.PutUint16(matrixComponent,0xffff)
 binary.BigEndian.PutUint16(matrixComponent[10:],0x0883) // words, XY args, 2x2 matrix, scaled offset
 binary.BigEndian.PutUint16(matrixComponent[12:],0)
 binary.BigEndian.PutUint16(matrixComponent[14:],4)
 binary.BigEndian.PutUint16(matrixComponent[16:],6)
 binary.BigEndian.PutUint16(matrixComponent[18:],24576) // a = 1.5
 binary.BigEndian.PutUint16(matrixComponent[20:],8192) // c = 0.5
 binary.BigEndian.PutUint16(matrixComponent[22:],0xf000) // e = -0.25
 binary.BigEndian.PutUint16(matrixComponent[24:],28672) // d = 1.75 (representable in signed F2Dot14)
 matrixGlyph:=append(append([]byte(nil),simple...),matrixComponent...)
 matrixMaxp:=append([]byte(nil),maxp...)
 binary.BigEndian.PutUint16(matrixMaxp[4:],2)
 matrixLoca:=make([]byte,12)
 binary.BigEndian.PutUint32(matrixLoca[4:],uint32(len(simple)))
 binary.BigEndian.PutUint32(matrixLoca[8:],uint32(len(matrixGlyph)))
 matrixTables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",matrixMaxp},{"loca",matrixLoca},{"glyf",matrixGlyph}}
 matrixData:=make([]byte,12+16*len(matrixTables))
 copy(matrixData,"OTTO")
 binary.BigEndian.PutUint16(matrixData[4:],uint16(len(matrixTables)))
 for i,table:=range matrixTables{
  tableOffset:=len(matrixData)
  matrixData=append(matrixData,table.data...)
  entry:=matrixData[12+16*i:12+16*(i+1)]
  copy(entry,table.tag)
  binary.BigEndian.PutUint32(entry[8:],uint32(tableOffset))
  binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
 }
 matrixFont,parseErr:=ParseFontContainer(matrixData)
 if parseErr!=nil{t.Fatalf("parse 2x2 scaled-offset fixture: %v",parseErr)}
 matrixOutline,decodeErr:=matrixFont.GlyphOutline(1)
 if decodeErr!=nil{t.Fatalf("decode 2x2 scaled-offset fixture: %v",decodeErr)}
 wantMatrixPoints:=[2]GlyphPoint{{5,13,true},{35,23,true}}
 if len(matrixOutline.Contours)!=1||len(matrixOutline.Contours[0])!=2||matrixOutline.Contours[0][0]!=wantMatrixPoints[0]||matrixOutline.Contours[0][1]!=wantMatrixPoints[1]{
  t.Fatalf("2x2 scaled-offset points=%+v; want %v",matrixOutline.Contours,wantMatrixPoints)
 }
 // Separate X/Y scale coefficients must be applied independently to
 // scaled component offsets; explicit unscaled offsets remain unchanged.
 makeAxisScaleFont:=func(offsetFlag uint16)*FontContainer{
  component:=make([]byte,22)
  binary.BigEndian.PutUint16(component,0xffff)
  binary.BigEndian.PutUint16(component[10:],0x0043|offsetFlag) // words, XY args, X/Y scale
  binary.BigEndian.PutUint16(component[12:],0)
  binary.BigEndian.PutUint16(component[14:],4)
  binary.BigEndian.PutUint16(component[16:],6)
  binary.BigEndian.PutUint16(component[18:],24576) // X = 1.5
  binary.BigEndian.PutUint16(component[20:],8192) // Y = 0.5
  glyphData:=append(append([]byte(nil),simple...),component...)
  axisMaxp:=append([]byte(nil),maxp...)
  binary.BigEndian.PutUint16(axisMaxp[4:],2)
  axisLoca:=make([]byte,12)
  binary.BigEndian.PutUint32(axisLoca[4:],uint32(len(simple)))
  binary.BigEndian.PutUint32(axisLoca[8:],uint32(len(glyphData)))
  axisTables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",axisMaxp},{"loca",axisLoca},{"glyf",glyphData}}
  axisData:=make([]byte,12+16*len(axisTables))
  copy(axisData,"OTTO")
  binary.BigEndian.PutUint16(axisData[4:],uint16(len(axisTables)))
  for i,table:=range axisTables{
   tableOffset:=len(axisData)
   axisData=append(axisData,table.data...)
   entry:=axisData[12+16*i:12+16*(i+1)]
   copy(entry,table.tag)
   binary.BigEndian.PutUint32(entry[8:],uint32(tableOffset))
   binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
  }
  axisFont,parseErr:=ParseFontContainer(axisData)
  if parseErr!=nil{t.Fatalf("parse anisotropic offset fixture %#x: %v",offsetFlag,parseErr)}
  return axisFont
 }
 for _,tc:=range []struct{name string;flag uint16;want [2]GlyphPoint}{
  {"scaled anisotropic offset",0x0800,[2]GlyphPoint{{6,3,true},{36,3,true}}},
  {"unscaled anisotropic offset",0x1000,[2]GlyphPoint{{4,6,true},{34,6,true}}},
 }{
  t.Run(tc.name,func(t *testing.T){
   outline,decodeErr:=makeAxisScaleFont(tc.flag).GlyphOutline(1)
   if decodeErr!=nil{t.Fatalf("decode %s: %v",tc.name,decodeErr)}
   if len(outline.Contours)!=1||len(outline.Contours[0])!=2||outline.Contours[0][0]!=tc.want[0]||outline.Contours[0][1]!=tc.want[1]{
    t.Fatalf("%s points=%+v; want %v",tc.name,outline.Contours,tc.want)
   }
  })
 }
 // ROUND_XY_TO_GRID rounds the transformed XY translation before it is
 // combined with the transformed child points. Use a child point at (1,1)
 // and a half-scale transform so this differs from final point rounding.
 makeRoundingFont:=func(offsetX,offsetY int16,roundToGrid bool)*FontContainer{
  roundingSimple:=make([]byte,19)
  binary.BigEndian.PutUint16(roundingSimple,1) // one contour
  binary.BigEndian.PutUint16(roundingSimple[10:],0) // one point
  roundingSimple[14]=1 // on-curve, signed 16-bit X/Y deltas follow
  binary.BigEndian.PutUint16(roundingSimple[15:],1)
  binary.BigEndian.PutUint16(roundingSimple[17:],1)
  roundingComponent:=make([]byte,20)
  binary.BigEndian.PutUint16(roundingComponent,0xffff)
  flags:=uint16(0x000b|0x0800) // words, XY arguments, uniform scale, scaled offset
  if roundToGrid{flags|=0x0004}
  binary.BigEndian.PutUint16(roundingComponent[10:],flags)
  binary.BigEndian.PutUint16(roundingComponent[12:],0)
  binary.BigEndian.PutUint16(roundingComponent[14:],uint16(offsetX))
  binary.BigEndian.PutUint16(roundingComponent[16:],uint16(offsetY))
  binary.BigEndian.PutUint16(roundingComponent[18:],8192) // 0.5 in F2Dot14
  roundingGlyph:=append(append([]byte(nil),roundingSimple...),roundingComponent...)
  roundingMaxp:=append([]byte(nil),maxp...)
  binary.BigEndian.PutUint16(roundingMaxp[4:],2)
  roundingLoca:=make([]byte,12)
  binary.BigEndian.PutUint32(roundingLoca[4:],uint32(len(roundingSimple)))
  binary.BigEndian.PutUint32(roundingLoca[8:],uint32(len(roundingGlyph)))
  roundingTables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",roundingMaxp},{"loca",roundingLoca},{"glyf",roundingGlyph}}
  roundingData:=make([]byte,12+16*len(roundingTables))
  copy(roundingData,"OTTO")
  binary.BigEndian.PutUint16(roundingData[4:],uint16(len(roundingTables)))
  for i,table:=range roundingTables{
   tableOffset:=len(roundingData)
   roundingData=append(roundingData,table.data...)
   entry:=roundingData[12+16*i:12+16*(i+1)]
   copy(entry,table.tag)
   binary.BigEndian.PutUint32(entry[8:],uint32(tableOffset))
   binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
  }
  roundingFont,parseErr:=ParseFontContainer(roundingData)
  if parseErr!=nil{t.Fatalf("parse ROUND_XY_TO_GRID fixture: %v",parseErr)}
  return roundingFont
 }
 for _,tc:=range []struct{name string;x,y int16;wantRounded,wantUnrounded GlyphPoint}{
  {"positive half-grid",1,1,GlyphPoint{2,2,true},GlyphPoint{1,1,true}},
  {"negative half-grid",-1,-1,GlyphPoint{-1,-1,true},GlyphPoint{0,0,true}},
 }{
  t.Run("ROUND_XY_TO_GRID/"+tc.name,func(t *testing.T){
   rounded,decodeErr:=makeRoundingFont(tc.x,tc.y,true).GlyphOutline(1)
   if decodeErr!=nil{t.Fatalf("decode rounded offset: %v",decodeErr)}
   if len(rounded.Contours)!=1||len(rounded.Contours[0])!=1||rounded.Contours[0][0]!=tc.wantRounded{
    t.Fatalf("rounded point=%+v; want %+v",rounded.Contours,tc.wantRounded)
   }
   unrounded,decodeErr:=makeRoundingFont(tc.x,tc.y,false).GlyphOutline(1)
   if decodeErr!=nil{t.Fatalf("decode unrounded offset: %v",decodeErr)}
   if len(unrounded.Contours)!=1||len(unrounded.Contours[0])!=1||unrounded.Contours[0][0]!=tc.wantUnrounded{
    t.Fatalf("unrounded point=%+v; want %+v",unrounded.Contours,tc.wantUnrounded)
   }
  })
 }
 o,err:=f.GlyphOutline(1);if err!=nil||len(o.Contours)!=1||len(o.Contours[0])!=2{t.Fatalf("outline=%+v err=%v",o,err)}
 // USE_MY_METRICS and OVERLAP_COMPOUND are valid composite metadata
 // flags. Outline extraction does not consume them as argument or transform
 // encodings, so they must preserve the component's geometry.
 for _,tc:=range []struct{name string;metadata uint16}{
  {name:"USE_MY_METRICS",metadata:0x0200},
  {name:"OVERLAP_COMPOUND",metadata:0x0400},
  {name:"both composite metadata flags",metadata:0x0600},
 }{
  t.Run(tc.name,func(t *testing.T){
   variant:=append([]byte(nil),data...)
   binary.BigEndian.PutUint16(variant[int(boundsGlyfOffset)+17+10:],0x000b|tc.metadata)
   variantFont,variantErr:=ParseFontContainer(variant)
   if variantErr!=nil{t.Fatalf("parse %s fixture: %v",tc.name,variantErr)}
   outline,outlineErr:=variantFont.GlyphOutline(1)
   if outlineErr!=nil{t.Fatalf("decode %s fixture: %v",tc.name,outlineErr)}
   want:=[2]GlyphPoint{{10,5,true},{20,5,true}}
   if len(outline.Contours)!=1||len(outline.Contours[0])!=2||outline.Contours[0][0]!=want[0]||outline.Contours[0][1]!=want[1]{
    t.Fatalf("%s points=%+v; want %v",tc.name,outline.Contours,want)
   }
  })
 }
 if o.Contours[0][0]!=(GlyphPoint{10,5,true})||o.Contours[0][1]!=(GlyphPoint{20,5,true}){t.Fatalf("points=%+v",o.Contours)}

 // Component offset scaling is controlled independently from the glyph
 // transform. The default and explicit unscaled flags preserve (10,5),
 // while SCALED_COMPONENT_OFFSET transforms it by the component's 1/2 scale.
 for _,tc:=range []struct{name string;flags uint16;want [2]GlyphPoint}{
  {"default offset",0x000b,[2]GlyphPoint{{10,5,true},{20,5,true}}},
  {"explicit unscaled offset",0x100b,[2]GlyphPoint{{10,5,true},{20,5,true}}},
  {"scaled offset",0x080b,[2]GlyphPoint{{5,3,true},{15,3,true}}},
 }{
  t.Run(tc.name,func(t *testing.T){
   variant:=append([]byte(nil),data...)
   binary.BigEndian.PutUint16(variant[int(boundsGlyfOffset)+17+10:],tc.flags)
   variantFont,variantErr:=ParseFontContainer(variant)
   if variantErr!=nil{t.Fatalf("parse offset variant: %v",variantErr)}
   outline,outlineErr:=variantFont.GlyphOutline(1)
   if outlineErr!=nil{t.Fatalf("decode offset variant: %v",outlineErr)}
   if len(outline.Contours)!=1||len(outline.Contours[0])!=2||outline.Contours[0][0]!=tc.want[0]||outline.Contours[0][1]!=tc.want[1]{
    t.Fatalf("points=%+v; want %v",outline.Contours,tc.want)
   }
  })
 }
 if _,err=f.GlyphOutline(2);err==nil{t.Fatal("accepted cyclic composite")}
 // Reserved component flags are malformed even when all component data is
 // otherwise valid. Reuse the valid font and alter only the component flags.
 for _,reserved:=range []uint16{0x0010,0x2000,0x4000,0x8000}{
  malformed:=append([]byte(nil),data...)
  binary.BigEndian.PutUint16(malformed[int(boundsGlyfOffset)+17+10:],0x0002|reserved)
  badFont,parseErr:=ParseFontContainer(malformed)
  if parseErr!=nil{t.Fatalf("parse reserved-flag fixture %04x: %v",reserved,parseErr)}
  if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil{t.Errorf("accepted reserved component flag bits %04x",reserved)}
 }
 // Scaled and unscaled component-offset modes are defined only for XY
 // component arguments. Point-attachment arguments must not silently carry
 // either offset-mode flag.
 for _,tc:=range []struct{name string;flag uint16}{
  {"scaled offset with point arguments",0x0801},
  {"unscaled offset with point arguments",0x1001},
  {"grid rounding with point arguments",0x0005},
 }{
  malformed:=append([]byte(nil),data...)
  binary.BigEndian.PutUint16(malformed[int(boundsGlyfOffset)+17+10:],tc.flag)
  badFont,parseErr:=ParseFontContainer(malformed)
  if parseErr!=nil{t.Fatalf("parse %s fixture: %v",tc.name,parseErr)}
  if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil{t.Errorf("accepted %s",tc.name)}
 }
 // Offset mode flags are mutually exclusive, and exactly one transform
 // encoding may be selected for a component.
 for _,tc:=range []struct{name string;flags uint16}{
  {"conflicting scaled and unscaled offset flags",0x180b},
  {"uniform and XY scale flags together",0x004a},
  {"uniform scale and 2x2 transform flags together",0x008a},
  {"XY scale and 2x2 transform flags together",0x00c2},
 }{
  malformed:=append([]byte(nil),data...)
  binary.BigEndian.PutUint16(malformed[int(boundsGlyfOffset)+17+10:],tc.flags)
  badFont,parseErr:=ParseFontContainer(malformed)
  if parseErr!=nil{t.Fatalf("parse %s fixture: %v",tc.name,parseErr)}
  if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil{t.Errorf("accepted component with %s",tc.name)}
 }
 // Composite glyph headers must reject reversed signed bounds as well.
 for _,tc:=range []struct{name string;offset int;value int16}{
  {"xMin greater than xMax",2,10},
  {"yMin greater than yMax",4,10},
 }{
  malformed:=append([]byte(nil),data...)
  binary.BigEndian.PutUint16(malformed[int(boundsGlyfOffset)+17+tc.offset:],uint16(tc.value))
  badFont,parseErr:=ParseFontContainer(malformed)
  if parseErr!=nil{t.Fatalf("parse %s fixture: %v",tc.name,parseErr)}
  if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil{t.Errorf("accepted composite glyph with %s",tc.name)}
 }
 // Only -1 denotes a composite glyph; other negative contour counts are invalid.
 for _,invalidCount:=range []int16{-2,-32768}{
  malformed:=append([]byte(nil),data...)
  binary.BigEndian.PutUint16(malformed[int(boundsGlyfOffset)+17:],uint16(invalidCount))
  badFont,parseErr:=ParseFontContainer(malformed)
  if parseErr!=nil{t.Fatalf("parse invalid contour-count fixture %d: %v",invalidCount,parseErr)}
  if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil{t.Errorf("accepted invalid negative contour count %d",invalidCount)}
 }
 // WE_HAVE_INSTRUCTIONS is only valid on the final component.
 malformed:=append([]byte(nil),data...)
 componentFlags:=int(boundsGlyfOffset)+17+10
 binary.BigEndian.PutUint16(malformed[componentFlags:],0x0100|0x0020|0x000b)
 badFont,parseErr:=ParseFontContainer(malformed)
 if parseErr!=nil{t.Fatalf("parse premature-instructions fixture: %v",parseErr)}
 if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil{t.Fatal("accepted WE_HAVE_INSTRUCTIONS on a non-final component")}
 // A final component may carry a length-prefixed instruction payload.
 instructionFont:=append([]byte(nil),data...)
 locaOffset,glyfLengthOffset:=0,0
 for i:=0;i<int(binary.BigEndian.Uint16(instructionFont[4:]));i++{
  entry:=instructionFont[12+16*i:]
  switch string(entry[:4]){
  case "loca":locaOffset=int(binary.BigEndian.Uint32(entry[8:]))
  case "glyf":glyfLengthOffset=12+16*i+12
  }
 }
 validInstructions:=append([]byte(nil),instructionFont...)
 binary.BigEndian.PutUint16(validInstructions[int(boundsGlyfOffset)+17+10:],0x0100|0x000b)
 instructionBytes:=[]byte{0,2,0xaa,0xbb}
 insertAt:=int(boundsGlyfOffset)+37
 validInstructions=append(validInstructions[:insertAt],append(instructionBytes,validInstructions[insertAt:]...)...)
 binary.BigEndian.PutUint32(validInstructions[glyfLengthOffset:],57)
 binary.BigEndian.PutUint32(validInstructions[locaOffset+8:],41)
 binary.BigEndian.PutUint32(validInstructions[locaOffset+12:],57)
 validFont,parseErr:=ParseFontContainer(validInstructions)
 if parseErr!=nil{t.Fatalf("parse final-instructions fixture: %v",parseErr)}
 if _,outlineErr:=validFont.GlyphOutline(1);outlineErr!=nil{t.Fatalf("rejected valid final instruction payload: %v",outlineErr)}
 // The declared instruction length must fit entirely inside this glyph's loca range.
 truncatedInstructions:=append([]byte(nil),validInstructions...)
 binary.BigEndian.PutUint16(truncatedInstructions[int(boundsGlyfOffset)+17+20:],3)
 truncatedFont,parseErr:=ParseFontContainer(truncatedInstructions)
 if parseErr!=nil{t.Fatalf("parse truncated-instructions fixture: %v",parseErr)}
 if _,outlineErr:=truncatedFont.GlyphOutline(1);outlineErr==nil{t.Fatal("accepted truncated final instruction payload")}
 // One zero byte may pad the glyph to a two-byte boundary.
 paddedInstructions:=append([]byte(nil),validInstructions...)
 padAt:=int(boundsGlyfOffset)+41
 paddedInstructions=append(paddedInstructions[:padAt],append([]byte{0},paddedInstructions[padAt:]...)...)
 binary.BigEndian.PutUint32(paddedInstructions[glyfLengthOffset:],58)
 binary.BigEndian.PutUint32(paddedInstructions[locaOffset+8:],42)
 binary.BigEndian.PutUint32(paddedInstructions[locaOffset+12:],58)
 paddedFont,parseErr:=ParseFontContainer(paddedInstructions)
 if parseErr!=nil{t.Fatalf("parse padded-instructions fixture: %v",parseErr)}
 if _,outlineErr:=paddedFont.GlyphOutline(1);outlineErr!=nil{t.Fatalf("rejected zero glyph padding: %v",outlineErr)}
 // Non-zero trailing bytes are not alignment padding.
 trailingData:=append([]byte(nil),validInstructions...)
 trailingData=append(trailingData[:padAt],append([]byte{0x7f},trailingData[padAt:]...)...)
 binary.BigEndian.PutUint32(trailingData[glyfLengthOffset:],58)
 binary.BigEndian.PutUint32(trailingData[locaOffset+8:],42)
 binary.BigEndian.PutUint32(trailingData[locaOffset+12:],58)
 trailingFont,parseErr:=ParseFontContainer(trailingData)
 if parseErr!=nil{t.Fatalf("parse trailing-data fixture: %v",parseErr)}
 if _,outlineErr:=trailingFont.GlyphOutline(1);outlineErr==nil{t.Fatal("accepted non-zero trailing glyph data")}
 // The same preceding-offset invariant applies when the requested glyph is composite.
 precedingLoca:=append([]byte(nil),data...)
 binary.BigEndian.PutUint32(precedingLoca[locaOffset:],18)
 precedingFont,parseErr:=ParseFontContainer(precedingLoca)
 if parseErr!=nil{t.Fatalf("parse composite preceding-loca fixture: %v",parseErr)}
 if _,outlineErr:=precedingFont.GlyphOutline(1);outlineErr==nil{t.Fatal("accepted composite glyph with a preceding loca offset beyond its start")}

 // A malformed offset outside the requested glyph's immediate neighbors must
 // still invalidate the loca index before any outline is decoded.
 unrelatedDescending:=append([]byte(nil),data...)
 binary.BigEndian.PutUint32(unrelatedDescending[locaOffset+12:],36)
 descendingFont,parseErr:=ParseFontContainer(unrelatedDescending)
 if parseErr!=nil{t.Fatalf("parse unrelated descending-loca fixture: %v",parseErr)}
 if _,outlineErr:=descendingFont.SimpleGlyphOutline(0);outlineErr==nil{t.Fatal("SimpleGlyphOutline accepted a loca index with a descending later entry")}
 if _,outlineErr:=descendingFont.GlyphOutline(0);outlineErr==nil{t.Fatal("GlyphOutline accepted a loca index with a descending later entry")}
 unrelatedOutOfBounds:=append([]byte(nil),data...)
 binary.BigEndian.PutUint32(unrelatedOutOfBounds[locaOffset+12:],0xffffffff)
 outOfBoundsFont,parseErr:=ParseFontContainer(unrelatedOutOfBounds)
 if parseErr!=nil{t.Fatalf("parse unrelated out-of-bounds-loca fixture: %v",parseErr)}
 if _,outlineErr:=outOfBoundsFont.SimpleGlyphOutline(0);outlineErr==nil{t.Fatal("SimpleGlyphOutline accepted a loca index with an out-of-bounds later entry")}
 if _,outlineErr:=outOfBoundsFont.GlyphOutline(0);outlineErr==nil{t.Fatal("GlyphOutline accepted a loca index with an out-of-bounds later entry")}
}


func TestNestedCompositeGlyphTransforms(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 3)

	// The simple child has points (0,0) and (20,0).
	simple := make([]byte, 17)
	binary.BigEndian.PutUint16(simple, 1)
	binary.BigEndian.PutUint16(simple[10:], 1)
	simple[14], simple[15], simple[16] = 0x31, 0x33, 20

	// The first composite scales the simple glyph by 1.5 and translates it.
	inner := make([]byte, 20)
	binary.BigEndian.PutUint16(inner, 0xffff)
	binary.BigEndian.PutUint16(inner[10:], 0x000b) // words, XY arguments, uniform scale
	binary.BigEndian.PutUint16(inner[12:], 0)
	binary.BigEndian.PutUint16(inner[14:], 10)
	binary.BigEndian.PutUint16(inner[16:], 5)
	binary.BigEndian.PutUint16(inner[18:], 24576) // 1.5

	// The outer composite applies y' = 0.5*x + y, then translates.
	outer := make([]byte, 26)
	binary.BigEndian.PutUint16(outer, 0xffff)
	binary.BigEndian.PutUint16(outer[10:], 0x0083) // words, XY arguments, 2x2 matrix
	binary.BigEndian.PutUint16(outer[12:], 1)
	binary.BigEndian.PutUint16(outer[14:], 3)
	binary.BigEndian.PutUint16(outer[16:], 0xfffe) // signed -2 in two's-complement form
	binary.BigEndian.PutUint16(outer[18:], 16384) // a = 1
	binary.BigEndian.PutUint16(outer[20:], 8192)  // c = 0.5
	binary.BigEndian.PutUint16(outer[22:], 0)     // e = 0
	binary.BigEndian.PutUint16(outer[24:], 16384) // d = 1

	glyf := append(append(append([]byte(nil), simple...), inner...), outer...)
	loca := make([]byte, 16)
	binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
	binary.BigEndian.PutUint32(loca[8:], uint32(len(simple)+len(inner)))
	binary.BigEndian.PutUint32(loca[12:], uint32(len(glyf)))
	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}

	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse nested composite fixture: %v", err)
	}
	outline, err := font.GlyphOutline(2)
	if err != nil {
		t.Fatalf("decode nested composite outline: %v", err)
	}
	want := [2]GlyphPoint{{13, 8, true}, {43, 23, true}}
	if len(outline.Contours) != 1 || len(outline.Contours[0]) != len(want) ||
		outline.Contours[0][0] != want[0] || outline.Contours[0][1] != want[1] {
		t.Fatalf("nested composite points=%+v; want %v", outline.Contours, want)
	}
}

func TestPointMatchedCompositeGlyph(t *testing.T) {
 head:=make([]byte,54);binary.BigEndian.PutUint16(head[18:],1000);binary.BigEndian.PutUint16(head[50:],1)
 hhea:=make([]byte,10);maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],6)
 simple:=make([]byte,17);binary.BigEndian.PutUint16(simple,1);binary.BigEndian.PutUint16(simple[10:],1);simple[14]=0x31;simple[15]=0x33;simple[16]=20
 // First component is translated; second attaches its first point to the first component's second point.
 comp:=make([]byte,26);binary.BigEndian.PutUint16(comp,0xffff)
 binary.BigEndian.PutUint16(comp[10:],0x23);binary.BigEndian.PutUint16(comp[12:],0);binary.BigEndian.PutUint16(comp[14:],10)
 binary.BigEndian.PutUint16(comp[18:],1);binary.BigEndian.PutUint16(comp[20:],0);binary.BigEndian.PutUint16(comp[22:],1)
 bad:=append([]byte{},comp...);binary.BigEndian.PutUint16(bad[22:],9)
 // The second component's point is scaled by 1.5 before attachment to parent point 1.
 transformed:=make([]byte,28);binary.BigEndian.PutUint16(transformed,0xffff)
 binary.BigEndian.PutUint16(transformed[10:],0x23);binary.BigEndian.PutUint16(transformed[12:],0);binary.BigEndian.PutUint16(transformed[14:],10)
 binary.BigEndian.PutUint16(transformed[18:],0x09);binary.BigEndian.PutUint16(transformed[20:],0);binary.BigEndian.PutUint16(transformed[22:],1);binary.BigEndian.PutUint16(transformed[24:],0);binary.BigEndian.PutUint16(transformed[26:],24576)
 // A 2x2 matrix (x'=x, y'=x+y) must be applied before point matching.
 matrix:=make([]byte,34);binary.BigEndian.PutUint16(matrix,0xffff)
 binary.BigEndian.PutUint16(matrix[10:],0x23);binary.BigEndian.PutUint16(matrix[12:],0);binary.BigEndian.PutUint16(matrix[14:],10)
 binary.BigEndian.PutUint16(matrix[18:],0x81);binary.BigEndian.PutUint16(matrix[20:],0);binary.BigEndian.PutUint16(matrix[22:],1)
 binary.BigEndian.PutUint16(matrix[26:],16384);binary.BigEndian.PutUint16(matrix[28:],16384);binary.BigEndian.PutUint16(matrix[30:],0);binary.BigEndian.PutUint16(matrix[32:],16384)
 // Reflect X before attaching child point 1 to parent point 1.
 reflected:=make([]byte,34);binary.BigEndian.PutUint16(reflected,0xffff)
 binary.BigEndian.PutUint16(reflected[10:],0x23);binary.BigEndian.PutUint16(reflected[12:],0);binary.BigEndian.PutUint16(reflected[14:],10)
 binary.BigEndian.PutUint16(reflected[18:],0x81);binary.BigEndian.PutUint16(reflected[20:],0);binary.BigEndian.PutUint16(reflected[22:],1)
 binary.BigEndian.PutUint16(reflected[26:],0xc000);binary.BigEndian.PutUint16(reflected[28:],0);binary.BigEndian.PutUint16(reflected[30:],0);binary.BigEndian.PutUint16(reflected[32:],16384)
 // The accumulated-parent regression is built as a separate two-glyph font
 // below, so its glyph IDs and loca offsets are independent of this fixture.
 glyf:=append(append(append(append(append(append([]byte{},simple...),comp...),bad...),transformed...),matrix...),reflected...)
 loca:=make([]byte,28);binary.BigEndian.PutUint32(loca[4:],17);binary.BigEndian.PutUint32(loca[8:],43);binary.BigEndian.PutUint32(loca[12:],69);binary.BigEndian.PutUint32(loca[16:],97);binary.BigEndian.PutUint32(loca[20:],131);binary.BigEndian.PutUint32(loca[24:],165)
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"loca",loca},{"glyf",glyf}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 o,err:=f.GlyphOutline(1);if err!=nil||len(o.Contours)!=2{t.Fatalf("outline=%+v err=%v",o,err)}
 if o.Contours[0][1]!=o.Contours[1][0]||o.Contours[1][1]!=(GlyphPoint{50,0,true}){t.Fatalf("points=%+v",o.Contours)}
 scaled,err:=f.GlyphOutline(3);if err!=nil||len(scaled.Contours)!=2{t.Fatalf("scaled point-matched outline=%+v err=%v",scaled,err)}
 if scaled.Contours[0][1]!=(GlyphPoint{30,0,true})||scaled.Contours[1][0]!=(GlyphPoint{30,0,true})||scaled.Contours[1][1]!=(GlyphPoint{60,0,true}){t.Fatalf("scaled point attachment points=%+v; want parent/child attachment at (30,0) and transformed endpoint (60,0)",scaled.Contours)}
 sheared,err:=f.GlyphOutline(4);if err!=nil||len(sheared.Contours)!=2{t.Fatalf("2x2 point-matched outline=%+v err=%v",sheared,err)}
 if sheared.Contours[0][1]!=(GlyphPoint{30,0,true})||sheared.Contours[1][0]!=(GlyphPoint{30,0,true})||sheared.Contours[1][1]!=(GlyphPoint{50,20,true}){t.Fatalf("2x2 point attachment points=%+v; want attached point (30,0) and transformed endpoint (50,20)",sheared.Contours)}
 mirrored,err:=f.GlyphOutline(5);if err!=nil||len(mirrored.Contours)!=2{t.Fatalf("reflected point-matched outline=%+v err=%v",mirrored,err)}
 if mirrored.Contours[0][0]!=(GlyphPoint{10,0,true})||mirrored.Contours[1][0]!=(GlyphPoint{30,0,true})||mirrored.Contours[1][1]!=(GlyphPoint{10,0,true}){t.Fatalf("reflected point attachment points=%+v; want attached child point (10,0) and reflected contour (30,0),(10,0)",mirrored.Contours)}
 accumulated:=make([]byte,34)
 binary.BigEndian.PutUint16(accumulated,0xffff)
 // First component establishes parent points at (10,0) and (30,0).
 binary.BigEndian.PutUint16(accumulated[10:],0x23)
 binary.BigEndian.PutUint16(accumulated[12:],0)
 binary.BigEndian.PutUint16(accumulated[14:],10)
 // Second component attaches child point 0 to accumulated parent point 1.
 binary.BigEndian.PutUint16(accumulated[18:],0x21)
 binary.BigEndian.PutUint16(accumulated[20:],0)
 binary.BigEndian.PutUint16(accumulated[22:],1)
 binary.BigEndian.PutUint16(accumulated[24:],0)
 // Third component attaches child point 0 to parent point 3, contributed
 // by the second component.
 binary.BigEndian.PutUint16(accumulated[26:],0x01)
 binary.BigEndian.PutUint16(accumulated[28:],0)
 binary.BigEndian.PutUint16(accumulated[30:],3)
 binary.BigEndian.PutUint16(accumulated[32:],0)
 accumulatedGlyphs:=append(append([]byte(nil),simple...),accumulated...)
 accumulatedMaxp:=make([]byte,6)
 binary.BigEndian.PutUint16(accumulatedMaxp[4:],2)
 accumulatedLoca:=make([]byte,12)
 binary.BigEndian.PutUint32(accumulatedLoca[4:],uint32(len(simple)))
 binary.BigEndian.PutUint32(accumulatedLoca[8:],uint32(len(accumulatedGlyphs)))
 accumulatedTables:=[]struct{tag string;data []byte}{
  {"head",head},{"hhea",hhea},{"maxp",accumulatedMaxp},
  {"loca",accumulatedLoca},{"glyf",accumulatedGlyphs},
 }
 headerLength:=12+16*len(accumulatedTables)
 totalLength:=headerLength
 for _,table:=range accumulatedTables{totalLength+=len(table.data)}
 accumulatedData:=make([]byte,totalLength)
 copy(accumulatedData,"OTTO")
 binary.BigEndian.PutUint16(accumulatedData[4:],uint16(len(accumulatedTables)))
 tableOffset:=headerLength
 for i,table:=range accumulatedTables{
  entry:=accumulatedData[12+16*i:12+16*(i+1)]
  copy(entry,table.tag)
  binary.BigEndian.PutUint32(entry[8:],uint32(tableOffset))
  binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
  copy(accumulatedData[tableOffset:],table.data)
  tableOffset+=len(table.data)
 }
 accumulatedFont,accumulatedErr:=ParseFontContainer(accumulatedData)
 if accumulatedErr!=nil{t.Fatalf("parse isolated accumulated-point fixture: %v",accumulatedErr)}
 accumulatedOutline,err:=accumulatedFont.GlyphOutline(1)
 if err!=nil||len(accumulatedOutline.Contours)!=3{t.Fatalf("three-component point attachment outline=%+v err=%v",accumulatedOutline,err)}
 wantAccumulated:=[3][2]GlyphPoint{{{10,0,true},{30,0,true}},{{30,0,true},{50,0,true}},{{50,0,true},{70,0,true}}}
 for i,want:=range wantAccumulated{
  if len(accumulatedOutline.Contours[i])!=2||accumulatedOutline.Contours[i][0]!=want[0]||accumulatedOutline.Contours[i][1]!=want[1]{
   t.Fatalf("component %d attached through accumulated parent point: got %+v; want %v",i,accumulatedOutline.Contours[i],want)
  }
 }

 // Point indices are flattened across contour boundaries. Attach a second
 // two-contour component using point 2 (the first point of contour 2) on
 // both sides, and ensure the four source contours remain distinct.
 multi:=make([]byte,22)
 binary.BigEndian.PutUint16(multi,2)
 binary.BigEndian.PutUint16(multi[10:],1)
 binary.BigEndian.PutUint16(multi[12:],3)
 multi[16],multi[17],multi[18],multi[19]=0x31,0x33,0x31,0x33
 multi[20],multi[21]=20,20
 multiComposite:=make([]byte,26)
 binary.BigEndian.PutUint16(multiComposite,0xffff)
 binary.BigEndian.PutUint16(multiComposite[10:],0x23)
 binary.BigEndian.PutUint16(multiComposite[12:],0)
 binary.BigEndian.PutUint16(multiComposite[14:],10)
 binary.BigEndian.PutUint16(multiComposite[18:],0x01)
 binary.BigEndian.PutUint16(multiComposite[20:],0)
 binary.BigEndian.PutUint16(multiComposite[22:],2)
 binary.BigEndian.PutUint16(multiComposite[24:],2)
 multiGlyphs:=append(append([]byte(nil),multi...),multiComposite...)
 multiHead:=append([]byte(nil),head...)
 multiMaxp:=make([]byte,6)
 binary.BigEndian.PutUint16(multiMaxp[4:],2)
 multiLoca:=make([]byte,12)
 binary.BigEndian.PutUint32(multiLoca[4:],uint32(len(multi)))
 binary.BigEndian.PutUint32(multiLoca[8:],uint32(len(multiGlyphs)))
 multiTables:=[]struct{tag string;data []byte}{
  {"head",multiHead},{"hhea",hhea},{"maxp",multiMaxp},{"loca",multiLoca},{"glyf",multiGlyphs},
 }
 multiHeaderLength:=12+16*len(multiTables)
 multiTotalLength:=multiHeaderLength
 for _,table:=range multiTables{multiTotalLength+=len(table.data)}
 multiData:=make([]byte,multiTotalLength)
 copy(multiData,"OTTO")
 binary.BigEndian.PutUint16(multiData[4:],uint16(len(multiTables)))
 multiOffset:=multiHeaderLength
 for i,table:=range multiTables{
  entry:=multiData[12+16*i:12+16*(i+1)]
  copy(entry,table.tag)
  binary.BigEndian.PutUint32(entry[8:],uint32(multiOffset))
  binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
  copy(multiData[multiOffset:],table.data)
  multiOffset+=len(table.data)
 }
 multiFont,multiErr:=ParseFontContainer(multiData)
 if multiErr!=nil{t.Fatalf("parse multi-contour point-attachment fixture: %v",multiErr)}
 multiOutline,multiErr:=multiFont.GlyphOutline(1)
 if multiErr!=nil{t.Fatalf("decode multi-contour point-attachment fixture: %v",multiErr)}
 if len(multiOutline.Contours)!=4{
  t.Fatalf("multi-contour attachment returned %d contours; want 4: %+v",len(multiOutline.Contours),multiOutline.Contours)
 }
 if multiOutline.Contours[0][0]!=(GlyphPoint{10,0,true})||
  multiOutline.Contours[1][0]!=(GlyphPoint{30,0,true})||
  multiOutline.Contours[2][0]!=(GlyphPoint{10,0,true})||
  multiOutline.Contours[3][0]!=(GlyphPoint{30,0,true}){
  t.Fatalf("multi-contour point-index attachment=%+v; want both contours translated intact",multiOutline.Contours)
 }

 if _,err=f.GlyphOutline(2);err==nil{t.Fatal("accepted invalid attachment")}

 // Malformed component flags must be rejected before they can alter the
 // interpretation of arguments, transforms, or trailing instructions.
 for _,tc:=range []struct{name string;flags uint16}{
  {name:"reserved flag",flags:0x23|0x10},
  {name:"conflicting offset flags",flags:0x23|0x0800|0x1000},
  {name:"instructions before final component",flags:0x23|0x0100},
  {name:"conflicting transform flags",flags:0x23|0x0008|0x0040},
 } {
  t.Run(tc.name,func(t *testing.T){
   malformed:=append([]byte(nil),data...)
   tableCount:=int(binary.BigEndian.Uint16(malformed[4:6]))
   var glyfOffset uint32
   for i:=0;i<tableCount;i++ {entry:=malformed[12+i*16:12+(i+1)*16];if string(entry[:4])=="glyf"{glyfOffset=binary.BigEndian.Uint32(entry[8:12]);break}}
   if glyfOffset==0 {t.Fatal("missing glyf table in fixture")}
   binary.BigEndian.PutUint16(malformed[int(glyfOffset)+10:],tc.flags)
   badFont,parseErr:=ParseFontContainer(malformed);if parseErr!=nil {t.Fatalf("parse malformed-component fixture: %v",parseErr)}
   if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil {t.Fatal("accepted malformed composite component flags")}
  })
 }

 // Recursive component references must fail safely instead of recursing
 // indefinitely or reading a glyph outside maxp.numGlyphs.
 for _,tc:=range []struct{name string;componentGlyph uint16}{
  {name:"self-referential component",componentGlyph:1},
  {name:"component glyph out of range",componentGlyph:7},
 } {
  t.Run(tc.name,func(t *testing.T){
   malformed:=append([]byte(nil),data...)
   tableCount:=int(binary.BigEndian.Uint16(malformed[4:6]))
   var glyfOffset uint32
   for i:=0;i<tableCount;i++ {entry:=malformed[12+i*16:12+(i+1)*16];if string(entry[:4])=="glyf"{glyfOffset=binary.BigEndian.Uint32(entry[8:12]);break}}
   if glyfOffset==0 {t.Fatal("missing glyf table in fixture")}
   // Glyph 1 begins immediately after the 17-byte simple glyph. Its first
   // component glyph ID follows the 10-byte glyph header and 2-byte flags.
   binary.BigEndian.PutUint16(malformed[int(glyfOffset)+17+12:],tc.componentGlyph)
   badFont,parseErr:=ParseFontContainer(malformed)
   if parseErr!=nil {t.Fatalf("parse malformed-component fixture: %v",parseErr)}
   if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil {t.Fatal("accepted invalid recursive component reference")}
  })
 }
 // Indirect cycles must be rejected just like direct self-references.
 t.Run("indirect composite cycle",func(t *testing.T){
  malformed:=append([]byte(nil),data...)
  tableCount:=int(binary.BigEndian.Uint16(malformed[4:6]))
  var glyfOffset uint32
  for i:=0;i<tableCount;i++ {
   entry:=malformed[12+i*16:12+(i+1)*16]
   if string(entry[:4])=="glyf" {glyfOffset=binary.BigEndian.Uint32(entry[8:12]);break}
  }
  if glyfOffset==0 {t.Fatal("missing glyf table in fixture")}
  // Glyph 1 starts after the 17-byte simple glyph; glyph 2 follows
  // glyph 1's 26-byte composite record. Redirect each first component
  // to the other glyph to create the cycle 1 -> 2 -> 1.
  binary.BigEndian.PutUint16(malformed[int(glyfOffset)+17+12:],2)
  binary.BigEndian.PutUint16(malformed[int(glyfOffset)+17+26+12:],1)
  badFont,parseErr:=ParseFontContainer(malformed)
  if parseErr!=nil {t.Fatalf("parse indirect-cycle fixture: %v",parseErr)}
  if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil {
   t.Fatal("accepted indirect composite glyph cycle")
  }
 })
 // A final component may advertise instructions, but the instruction-length
 // word must still be present within that glyph's loca-bounded record.
 t.Run("truncated composite instruction length",func(t *testing.T){
  malformed:=append([]byte(nil),data...)
  tableCount:=int(binary.BigEndian.Uint16(malformed[4:6]))
  var glyfOffset uint32
  for i:=0;i<tableCount;i++ {entry:=malformed[12+i*16:12+(i+1)*16];if string(entry[:4])=="glyf"{glyfOffset=binary.BigEndian.Uint32(entry[8:12]);break}}
  if glyfOffset==0 {t.Fatal("missing glyf table in fixture")}
  // Glyph 1 starts after the 17-byte simple glyph; its final component
  // flags are at byte 18 of the 26-byte composite record.
  binary.BigEndian.PutUint16(malformed[int(glyfOffset)+17+18:],0x101)
  badFont,parseErr:=ParseFontContainer(malformed)
  if parseErr!=nil {t.Fatalf("parse malformed-instruction fixture: %v",parseErr)}
  if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil {t.Fatal("accepted composite instructions without a length word")}
 })
 t.Run("composite instruction payload exceeds glyph record",func(t *testing.T){
  tableCount:=int(binary.BigEndian.Uint16(data[4:6]))
  var glyfIndex,locaIndex int = -1,-1
  for i:=0;i<tableCount;i++ {
   entry:=data[12+i*16:12+(i+1)*16]
   switch string(entry[:4]) {case "glyf":glyfIndex=i;case "loca":locaIndex=i}
  }
  if glyfIndex<0||locaIndex<0 {t.Fatal("missing glyf or loca table in fixture")}
  glyfEntry:=data[12+glyfIndex*16:12+(glyfIndex+1)*16]
  locaEntry:=data[12+locaIndex*16:12+(locaIndex+1)*16]
  glyfOffset,glyfLength:=binary.BigEndian.Uint32(glyfEntry[8:12]),binary.BigEndian.Uint32(glyfEntry[12:16])
  locaOffset,locaLength:=binary.BigEndian.Uint32(locaEntry[8:12]),binary.BigEndian.Uint32(locaEntry[12:16])
  oldGlyf:=data[int(glyfOffset):int(glyfOffset+glyfLength)]
  expanded:=make([]byte,len(oldGlyf)+2)
  copy(expanded,oldGlyf[:43])
  copy(expanded[45:],oldGlyf[43:])
  // The final component now has a length word declaring one instruction
  // byte, but the glyph record ends immediately after that length word.
  binary.BigEndian.PutUint16(expanded[17+18:],0x101)
  binary.BigEndian.PutUint16(expanded[43:],1)
  loca:=append([]byte(nil),data[int(locaOffset):int(locaOffset+locaLength)]...)
  for i:=2;i<6;i++ {binary.BigEndian.PutUint32(loca[i*4:],binary.BigEndian.Uint32(loca[i*4:])+2)}
  rebuilt:=make([]byte,12+16*tableCount)
  copy(rebuilt,data[:12+16*tableCount])
  for i:=0;i<tableCount;i++ {
   entry:=rebuilt[12+i*16:12+(i+1)*16]
   sourceEntry:=data[12+i*16:12+(i+1)*16]
   tag:=string(sourceEntry[:4])
   var tableData []byte
   switch tag {
   case "glyf":tableData=expanded
   case "loca":tableData=loca
   default:
    off,n:=binary.BigEndian.Uint32(sourceEntry[8:12]),binary.BigEndian.Uint32(sourceEntry[12:16])
    tableData=data[int(off):int(off+n)]
   }
   offset:=len(rebuilt)
   rebuilt=append(rebuilt,tableData...)
   binary.BigEndian.PutUint32(entry[8:12],uint32(offset))
   binary.BigEndian.PutUint32(entry[12:16],uint32(len(tableData)))
  }
  badFont,parseErr:=ParseFontContainer(rebuilt)
  if parseErr!=nil {t.Fatalf("parse malformed-instruction fixture: %v",parseErr)}
  if _,outlineErr:=badFont.GlyphOutline(1);outlineErr==nil {t.Fatal("accepted instruction payload extending beyond glyph record")}
 })
 // Composite glyph records may contain one zero alignment byte, but must
 // reject non-zero padding and more than one trailing byte.
 withPadding := func(padding []byte) []byte {
  tableCount := int(binary.BigEndian.Uint16(data[4:6]))
  glyfIndex, locaIndex := -1, -1
  for i := 0; i < tableCount; i++ {
   entry := data[12+i*16 : 12+(i+1)*16]
   switch string(entry[:4]) {
   case "glyf":
    glyfIndex = i
   case "loca":
    locaIndex = i
   }
  }
  if glyfIndex < 0 || locaIndex < 0 {
   t.Fatal("missing glyf or loca table in fixture")
  }
  glyfEntry := data[12+glyfIndex*16 : 12+(glyfIndex+1)*16]
  locaEntry := data[12+locaIndex*16 : 12+(locaIndex+1)*16]
  glyfOffset := binary.BigEndian.Uint32(glyfEntry[8:12])
  glyfLength := binary.BigEndian.Uint32(glyfEntry[12:16])
  locaOffset := binary.BigEndian.Uint32(locaEntry[8:12])
  locaLength := binary.BigEndian.Uint32(locaEntry[12:16])
  oldGlyf := data[int(glyfOffset) : int(glyfOffset+glyfLength)]
  expanded := make([]byte, len(oldGlyf)+len(padding))
  copy(expanded, oldGlyf[:43])
  copy(expanded[43:], padding)
  copy(expanded[43+len(padding):], oldGlyf[43:])
  loca := append([]byte(nil), data[int(locaOffset):int(locaOffset+locaLength)]...)
  for i := 2; i < 7; i++ {
   offset := binary.BigEndian.Uint32(loca[i*4:])
   binary.BigEndian.PutUint32(loca[i*4:], offset+uint32(len(padding)))
  }
  headerLength := 12 + 16*tableCount
  tableData := make([][]byte, tableCount)
  totalLength := headerLength
  for i := 0; i < tableCount; i++ {
   source := data[12+i*16 : 12+(i+1)*16]
   switch string(source[:4]) {
   case "glyf":
    tableData[i] = expanded
   case "loca":
    tableData[i] = loca
   default:
    offset := binary.BigEndian.Uint32(source[8:12])
    length := binary.BigEndian.Uint32(source[12:16])
    tableData[i] = data[int(offset):int(offset+length)]
   }
   totalLength += len(tableData[i])
  }
  // Allocate the complete SFNT once so directory entries never alias a
  // backing array that can be replaced by append.
  rebuilt := make([]byte, totalLength)
  copy(rebuilt, data[:headerLength])
  offset := headerLength
  for i, payload := range tableData {
   copy(rebuilt[offset:], payload)
   entry := rebuilt[12+i*16 : 12+(i+1)*16]
   binary.BigEndian.PutUint32(entry[8:12], uint32(offset))
   binary.BigEndian.PutUint32(entry[12:16], uint32(len(payload)))
   offset += len(payload)
  }
  return rebuilt
 }
 t.Run("single zero composite padding", func(t *testing.T) {
  padded := withPadding([]byte{0})
  paddedFont, parseErr := ParseFontContainer(padded)
  if parseErr != nil {
   t.Fatalf("parse zero-padded composite fixture: %v", parseErr)
  }
  if outline, outlineErr := paddedFont.GlyphOutline(1); outlineErr != nil || len(outline.Contours) != 2 {
   t.Fatalf("zero-padded composite outline=%+v err=%v", outline, outlineErr)
  }
 })
 for _, tc := range []struct {
  name string
  padding []byte
 }{
  {name: "non-zero composite padding", padding: []byte{0x7f}},
  {name: "multiple composite padding bytes", padding: []byte{0, 0}},
 } {
  t.Run(tc.name, func(t *testing.T) {
   malformed := withPadding(tc.padding)
   badFont, parseErr := ParseFontContainer(malformed)
   if parseErr != nil {
    t.Fatalf("parse padded composite fixture: %v", parseErr)
   }
   if _, outlineErr := badFont.GlyphOutline(1); outlineErr == nil {
    t.Fatal("accepted invalid composite glyph trailing padding")
   }
  })
 }



}

func TestFontLegacyKerning(t *testing.T) {
 head:=make([]byte,54);binary.BigEndian.PutUint16(head[18:],1000)
 hhea:=make([]byte,10);maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],4)
 kern:=make([]byte,24);binary.BigEndian.PutUint16(kern[2:],1)
 binary.BigEndian.PutUint16(kern[6:],20);binary.BigEndian.PutUint16(kern[8:],1)
 binary.BigEndian.PutUint16(kern[10:],1);binary.BigEndian.PutUint16(kern[12:],6)
 binary.BigEndian.PutUint16(kern[18:],1);binary.BigEndian.PutUint16(kern[20:],2)
 binary.BigEndian.PutUint16(kern[22:],uint16(65506))
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"kern",kern}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 for _,tc:=range []struct{l,r uint16;want int}{{1,2,-30},{2,1,0},{0,0,0}} {
  got,err:=f.Kerning(tc.l,tc.r);if err!=nil||got!=tc.want{t.Fatalf("pair %d,%d: got %d err %v",tc.l,tc.r,got,err)}
 }
 if _,err:=f.Kerning(4,0);err==nil{t.Fatal("accepted invalid glyph")}
}


func TestFontLegacyKerningMultipleSubtables(t *testing.T) {
 for _,tc:=range []struct{name string;coverage uint16;want int}{
  {"additive",1,-35},
  {"override",9,-5},
 } {
  head:=make([]byte,54);binary.BigEndian.PutUint16(head[18:],1000)
  hhea:=make([]byte,10)
  maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],4)
  kern:=make([]byte,4)
  binary.BigEndian.PutUint16(kern[2:],2)
  appendFormat0:=func(coverage uint16,adjustment int16) {
   sub:=make([]byte,20)
   binary.BigEndian.PutUint16(sub[2:],uint16(len(sub)))
   binary.BigEndian.PutUint16(sub[4:],coverage)
   binary.BigEndian.PutUint16(sub[6:],1)
   binary.BigEndian.PutUint16(sub[8:],6)
   // entrySelector and rangeShift are zero for one pair.
   binary.BigEndian.PutUint16(sub[14:],1)
   binary.BigEndian.PutUint16(sub[16:],2)
   binary.BigEndian.PutUint16(sub[18:],uint16(adjustment))
   kern=append(kern,sub...)
  }
  // First horizontal format 0 subtable contributes -30.
  appendFormat0(1,-30)
  // The second subtable either adds -5 or replaces the prior adjustment.
  appendFormat0(tc.coverage,-5)
  tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"kern",kern}}
  data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
  for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
  f,err:=ParseFontContainer(data);if err!=nil{t.Fatalf("%s: build font: %v",tc.name,err)}
  got,err:=f.Kerning(1,2)
  if err!=nil||got!=tc.want{t.Errorf("%s: got %d, err %v; want %d",tc.name,got,err,tc.want)}
 }
}


func TestFontLegacyKerningEmptyFormat0Subtable(t *testing.T) {
 head:=make([]byte,54);binary.BigEndian.PutUint16(head[18:],1000)
 hhea:=make([]byte,10)
 maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],4)
 kern:=make([]byte,18)
 binary.BigEndian.PutUint16(kern[2:],1)
 binary.BigEndian.PutUint16(kern[6:],14)
 binary.BigEndian.PutUint16(kern[8:],1)
 // nPairs and all three search parameters are zero for an empty pair array.
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"kern",kern}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 got,err:=f.Kerning(1,2)
 if err!=nil||got!=0{t.Fatalf("empty pair array: got %d, err %v; want 0",got,err)}
}

func TestFontLegacyKerningRejectsMalformedPairs(t *testing.T) {
 makeFont := func(firstLeft, firstRight, secondLeft, secondRight, subtableLength, searchRange, entrySelector, rangeShift uint16, tableTrailingBytes int) *FontContainer {
  head:=make([]byte,54);binary.BigEndian.PutUint16(head[18:],1000)
  hhea:=make([]byte,10)
  maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],4)
  kern:=make([]byte,4+int(subtableLength)+tableTrailingBytes)
  binary.BigEndian.PutUint16(kern[2:],1)
  binary.BigEndian.PutUint16(kern[6:],subtableLength)
  binary.BigEndian.PutUint16(kern[8:],1)
  binary.BigEndian.PutUint16(kern[10:],2)
  binary.BigEndian.PutUint16(kern[12:],searchRange)
  binary.BigEndian.PutUint16(kern[14:],entrySelector)
  binary.BigEndian.PutUint16(kern[16:],rangeShift)
  binary.BigEndian.PutUint16(kern[18:],firstLeft);binary.BigEndian.PutUint16(kern[20:],firstRight)
  binary.BigEndian.PutUint16(kern[24:],secondLeft);binary.BigEndian.PutUint16(kern[26:],secondRight)
  tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"kern",kern}}
  data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
  for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
  f,err:=ParseFontContainer(data);if err!=nil{t.Fatalf("build font: %v",err)};return f
 }
 for _,tc:=range []struct{name string;left1,right1,left2,right2,subtableLength,searchRange,entrySelector,rangeShift uint16;tableTrailingBytes int}{
  {"unsorted pair keys",2,1,1,2,26,12,1,0,0},
  {"duplicate pair keys",1,2,1,2,26,12,1,0,0},
  {"out-of-range glyph",1,2,4,0,26,12,1,0,0},
  {"trailing subtable byte",1,2,3,0,27,12,1,0,0},
  {"trailing kern table byte",1,2,3,0,26,12,1,0,1},
  {"invalid searchRange",1,2,3,0,26,6,1,0,0},
  {"invalid entrySelector",1,2,3,0,26,12,0,0,0},
  {"invalid rangeShift",1,2,3,0,26,12,1,6,0},
 } {
  f:=makeFont(tc.left1,tc.right1,tc.left2,tc.right2,tc.subtableLength,tc.searchRange,tc.entrySelector,tc.rangeShift,tc.tableTrailingBytes)
  if _,err:=f.Kerning(1,2);err==nil{t.Errorf("%s: accepted malformed kerning pairs",tc.name)}
 }
}

func TestSFNTShaper(t *testing.T) {
 head:=make([]byte,54);binary.BigEndian.PutUint16(head[18:],1000)
 hhea:=make([]byte,36);binary.BigEndian.PutUint16(hhea[4:],800);binary.BigEndian.PutUint16(hhea[6:],uint16(65536-200));binary.BigEndian.PutUint16(hhea[34:],3)
 maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],3)
 hmtx:=make([]byte,12);for i:=0;i<3;i++{binary.BigEndian.PutUint16(hmtx[4*i:],500)}
 cmap:=make([]byte,40);binary.BigEndian.PutUint16(cmap[2:],1);binary.BigEndian.PutUint16(cmap[4:],3);binary.BigEndian.PutUint16(cmap[6:],10);binary.BigEndian.PutUint32(cmap[8:],12)
 binary.BigEndian.PutUint16(cmap[12:],12);binary.BigEndian.PutUint32(cmap[16:],28);binary.BigEndian.PutUint32(cmap[24:],1)
 binary.BigEndian.PutUint32(cmap[28:],65);binary.BigEndian.PutUint32(cmap[32:],66);binary.BigEndian.PutUint32(cmap[36:],1)
 kern:=make([]byte,24);binary.BigEndian.PutUint16(kern[2:],1);binary.BigEndian.PutUint16(kern[6:],20);binary.BigEndian.PutUint16(kern[8:],1);binary.BigEndian.PutUint16(kern[10:],1);binary.BigEndian.PutUint16(kern[12:],6);binary.BigEndian.PutUint16(kern[18:],1);binary.BigEndian.PutUint16(kern[20:],2);binary.BigEndian.PutUint16(kern[22:],65506)
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"hmtx",hmtx},{"cmap",cmap},{"kern",kern}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 // Whole-run selection respects candidate order and missing glyphs.
 selected,err:=SelectSFNTFont("AB",[]*FontContainer{f,f})
 if err!=nil||selected!=f{t.Fatalf("font selection: %v",err)}
 if _,err=SelectSFNTFont("AC",[]*FontContainer{f});err==nil{t.Fatal("accepted missing glyph")}
 if _,err=SelectSFNTFont("A",nil);err==nil{t.Fatal("accepted empty font list")}
 if _,err=SelectSFNTFont("A",[]*FontContainer{nil});err==nil{t.Fatal("accepted nil candidate")}
 if _,err=SelectSFNTFont(string([]byte{0xff}),[]*FontContainer{f});err==nil{t.Fatal("accepted invalid UTF-8")}
 selected,err=SelectSFNTFont("",[]*FontContainer{f})
 if err!=nil||selected!=f{t.Fatalf("empty text selection: %v",err)}
 s:=SFNTShaper{Font:f};style:=TextStyle{FontSize:"20px"}
 shaped,err:=s.ShapeText("AB",style);if err!=nil{t.Fatal(err)}
 if shaped.Ascent!=16||shaped.Descent!=4||len(shaped.Clusters)!=2||shaped.Clusters[0].Advance!=9.4||shaped.Clusters[1].Advance!=10{t.Fatalf("shaped=%+v",shaped)}
 if !shaped.Clusters[0].HasGlyph||shaped.Clusters[0].GlyphID!=1||!shaped.Clusters[1].HasGlyph||shaped.Clusters[1].GlyphID!=2{t.Fatalf("shaped clusters lost resolved glyph identities: %+v",shaped.Clusters)}
 empty,err:=s.ShapeText("",style);if err!=nil||empty.Ascent!=16||len(empty.Clusters)!=0{t.Fatalf("empty=%+v err=%v",empty,err)}
 if _,err=s.ShapeText("AB",TextStyle{FontSize:"bad"});err==nil{t.Fatal("accepted invalid size")}
 if _,err=(SFNTShaper{}).ShapeText("AB",style);err==nil{t.Fatal("accepted nil font")}
}

func TestSFNTRasterizer(t *testing.T) {
 head:=make([]byte,54);binary.BigEndian.PutUint16(head[18:],1000);binary.BigEndian.PutUint16(head[50:],1)
 hhea:=make([]byte,36);binary.BigEndian.PutUint16(hhea[4:],800);binary.BigEndian.PutUint16(hhea[34:],1)
 maxp:=make([]byte,6);binary.BigEndian.PutUint16(maxp[4:],1)
 hmtx:=make([]byte,4);binary.BigEndian.PutUint16(hmtx,600)
 cmap:=make([]byte,28);binary.BigEndian.PutUint16(cmap[2:],1);binary.BigEndian.PutUint16(cmap[4:],3);binary.BigEndian.PutUint16(cmap[6:],10);binary.BigEndian.PutUint32(cmap[8:],12)
 binary.BigEndian.PutUint16(cmap[12:],12);binary.BigEndian.PutUint32(cmap[16:],16)
 // Four on-curve points: (0,0), (500,0), (500,700), (0,700).
 glyf:=make([]byte,34);binary.BigEndian.PutUint16(glyf,1);binary.BigEndian.PutUint16(glyf[10:],3)
 glyf[14]=0x31;glyf[15]=0x21;glyf[16]=0x11;glyf[17]=0x21
 binary.BigEndian.PutUint16(glyf[18:],500);binary.BigEndian.PutUint16(glyf[20:],uint16(65536-500));binary.BigEndian.PutUint16(glyf[22:],700)
 glyf=glyf[:24]
 loca:=make([]byte,8);binary.BigEndian.PutUint32(loca[4:],uint32(len(glyf)))
 tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"hmtx",hmtx},{"cmap",cmap},{"loca",loca},{"glyf",glyf}}
 data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 s:=SFNTRasterizer{Font:f};style:=TextStyle{FontSize:"20px"}
 mask,err:=s.RasterizeText("A",style);if err!=nil||mask==nil{t.Fatalf("mask=%v err=%v",mask,err)}
 if mask.Bounds().Min.X!=0||mask.Bounds().Min.Y!=-14||mask.Bounds().Max.X!=10||mask.Bounds().Max.Y!=0{t.Fatalf("bounds=%v",mask.Bounds())}
 if mask.AlphaAt(5,-7).A!=255{t.Fatalf("interior=%v",mask.AlphaAt(5,-7))}
 empty,err:=s.RasterizeText("",style);if err!=nil||empty!=nil{t.Fatalf("empty=%v err=%v",empty,err)}
 selectorOnly,err:=s.RasterizeText("\ufe0f\U000E0100",style)
 if err!=nil||selectorOnly!=nil{t.Fatalf("standalone variation selectors rasterized as visible glyphs: mask=%v err=%v",selectorOnly,err)}
 if _,err=(SFNTRasterizer{}).RasterizeText("A",style);err==nil{t.Fatal("accepted nil font")}
 // Exercise the same font through display-list compositing and PNG encoding.
 list:=&DisplayList{Viewport:Rect{Width:20,Height:20},Items:[]PaintCommand{
  {Kind:PaintBackground,Rect:Rect{Width:20,Height:20},Color:"white"},
  {Kind:PaintText,Rect:Rect{X:2},Baseline:16,Text:"A",Color:"red",TextStyle:style},
 }}
 pngData,err:=EncodePNGWithText(list,s);if err!=nil{t.Fatal(err)}
 img,err:=png.Decode(bytes.NewReader(pngData));if err!=nil{t.Fatal(err)}
 red,green,blue,alpha:=img.At(7,9).RGBA()
 if red!=65535||green!=0||blue!=0||alpha!=65535{t.Fatalf("PNG glyph pixel=%d,%d,%d,%d",red,green,blue,alpha)}
  // Exercise the real page pipeline with the same shaper and rasterizer.
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","text/html")
  _,_=w.Write([]byte("<html><body style='margin:0;background:white'><span style='font-size:20px;color:red'>A</span></body></html>"))
 }))
 defer server.Close()
 browser,err:=New();if err!=nil{t.Fatal(err)}
 defer browser.Close()
 page,err:=browser.NewPage();if err!=nil{t.Fatal(err)}
 if err=page.Navigate(context.Background(),server.URL);err!=nil{t.Fatal(err)}
 shot,err:=page.ScreenshotPNGWithText(SFNTShaper{Font:f},s)
 if err!=nil{t.Fatal(err)}
 rendered,err:=png.Decode(bytes.NewReader(shot));if err!=nil{t.Fatal(err)}
 found:=false
 for y:=rendered.Bounds().Min.Y;y<rendered.Bounds().Max.Y&&!found;y++ {
  for x:=rendered.Bounds().Min.X;x<rendered.Bounds().Max.X;x++ {
   r,g,b,a:=rendered.At(x,y).RGBA()
   if r>60000&&g<10000&&b<10000&&a>60000{found=true;break}
  }
 }
 if !found{t.Fatal("page screenshot has no red SFNT glyph pixels")}
 // Two oppositely wound rectangles: the inner contour must remain a hole.
 ring:=make([]byte,24+32)
 binary.BigEndian.PutUint16(ring,2)
 binary.BigEndian.PutUint16(ring[10:],3);binary.BigEndian.PutUint16(ring[12:],7)
 for i:=0;i<8;i++{ring[16+i]=1}
 xs:=[]int16{0,500,500,0,100,100,400,400}
 ys:=[]int16{0,0,700,700,100,600,600,100}
 pos:=24;var prev int16
 for _,v:=range xs{binary.BigEndian.PutUint16(ring[pos:],uint16(v-prev));pos+=2;prev=v}
 prev=0
 for _,v:=range ys{binary.BigEndian.PutUint16(ring[pos:],uint16(v-prev));pos+=2;prev=v}
 tables[len(tables)-1].data=ring
 binary.BigEndian.PutUint32(loca[4:],uint32(len(ring)))
 data=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
 for i,tab:=range tables{e:=data[12+16*i:];copy(e,tab.tag);binary.BigEndian.PutUint32(e[8:],uint32(len(data)));binary.BigEndian.PutUint32(e[12:],uint32(len(tab.data)));data=append(data,tab.data...)}
 f,err=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 mask,err=(SFNTRasterizer{Font:f}).RasterizeText("A",style);if err!=nil||mask==nil{t.Fatalf("ring: %v",err)}
 if mask.AlphaAt(5,-7).A!=0||mask.AlphaAt(0,-7).A==0{t.Fatalf("ring hole or rim incorrect")}

 // An off-curve first point uses the last on-curve point as the start.
 data[len(data)-len(ring)+16]=0
 curved,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 curvedMask,err:=(SFNTRasterizer{Font:curved}).RasterizeText("A",style)
 if err!=nil||curvedMask==nil{t.Fatalf("quadratic contour: %v",err)}
 if curvedMask.AlphaAt(5,-7).A!=0{t.Fatal("quadratic contour lost inner hole")}
 if bytes.Equal(mask.Pix,curvedMask.Pix){t.Fatal("off-curve point did not change coverage")}
 partial:=false
 for _,a:=range curvedMask.Pix{if a>0&&a<255{partial=true;break}}
 if !partial{t.Fatal("quadratic edge has no antialiased coverage")}

}



func TestCompositeGlyphOutlineHonorsMaxpComponentLimits(t *testing.T) {
	makeFont := func(maxElements, maxDepth uint16, nested bool, componentCount int) *FontContainer {
		glyphs := make([][]byte, 3)
		makeComposite := func(child uint16, count int) []byte {
			b := make([]byte, 10, 10+8*count)
			binary.BigEndian.PutUint16(b, 0xffff)
			for i := 0; i < count; i++ {
				flags := uint16(0x0003)
				if i+1 < count { flags |= 0x0020 }
				record := make([]byte, 8)
				binary.BigEndian.PutUint16(record, flags)
				binary.BigEndian.PutUint16(record[2:], child)
				b = append(b, record...)
			}
			return b
		}
		if nested {
			glyphs[1] = makeComposite(2, 1)
			glyphs[2] = makeComposite(0, 1)
		} else {
			glyphs[1] = makeComposite(0, componentCount)
		}
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1)
		hhea := make([]byte, 10)
		maxp := make([]byte, 32)
		binary.BigEndian.PutUint32(maxp, 0x00010000)
		binary.BigEndian.PutUint16(maxp[4:], 3)
		binary.BigEndian.PutUint16(maxp[28:], maxElements)
		binary.BigEndian.PutUint16(maxp[30:], maxDepth)
		loca := make([]byte, 16)
		glyf := make([]byte, 0)
		for i := 0; i < len(glyphs); i++ {
			binary.BigEndian.PutUint32(loca[i*4:], uint32(len(glyf)))
			glyf = append(glyf, glyphs[i]...)
		}
		binary.BigEndian.PutUint32(loca[12:], uint32(len(glyf)))
		tables := []struct{ tag string; data []byte }{{"head",head},{"hhea",hhea},{"maxp",maxp},{"loca",loca},{"glyf",glyf}}
		data := make([]byte, 12+16*len(tables))
		copy(data,"OTTO")
		binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
		for i, table := range tables {
			offset:=len(data);data=append(data,table.data...)
			entry:=data[12+16*i:12+16*(i+1)]
			copy(entry,table.tag)
			binary.BigEndian.PutUint32(entry[8:],uint32(offset))
			binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
		}
		font,err:=ParseFontContainer(data)
		if err!=nil { t.Fatalf("parse maxp composite fixture: %v",err) }
		return font
	}
	t.Run("component count at declared maximum",func(t *testing.T) {
		if _,err:=makeFont(2,1,false,2).GlyphOutline(1);err!=nil { t.Fatalf("rejected declared component maximum: %v",err) }
	})
	t.Run("component count exceeds declared maximum",func(t *testing.T) {
		if _,err:=makeFont(1,1,false,2).GlyphOutline(1);err==nil { t.Fatal("accepted more components than maxp.maxComponentElements") }
	})
	t.Run("nested depth at declared maximum",func(t *testing.T) {
		if _,err:=makeFont(1,2,true,1).GlyphOutline(1);err!=nil { t.Fatalf("rejected declared composite depth: %v",err) }
	})
	t.Run("nested depth exceeds declared maximum",func(t *testing.T) {
		if _,err:=makeFont(1,1,true,1).GlyphOutline(1);err==nil { t.Fatal("accepted nesting deeper than maxp.maxComponentDepth") }
	})
}

func TestCompositeGlyphOutlineRejectsTruncatedMaxpVersionOne(t *testing.T) {
	head:=make([]byte,54);binary.BigEndian.PutUint16(head[18:],1000);binary.BigEndian.PutUint16(head[50:],1)
	hhea:=make([]byte,10)
	maxp:=make([]byte,6);binary.BigEndian.PutUint32(maxp,0x00010000);binary.BigEndian.PutUint16(maxp[4:],1)
	glyph:=make([]byte,10)
	loca:=make([]byte,8)
	tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"loca",loca},{"glyf",glyph}}
	data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
	for i,table:=range tables { offset:=len(data);data=append(data,table.data...);entry:=data[12+16*i:12+16*(i+1)];copy(entry,table.tag);binary.BigEndian.PutUint32(entry[8:],uint32(offset));binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data))) }
	font,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
	if _,err:=font.GlyphOutline(0);err==nil{t.Fatal("accepted truncated maxp version 1.0")}
}


func TestCompositeGlyphOutlineHonorsMaxpCompositePointAndContourLimits(t *testing.T) {
	makeFont := func(maxPoints, maxContours uint16) *FontContainer {
		// One simple contour containing a single on-curve point.
		simple := make([]byte, 15)
		binary.BigEndian.PutUint16(simple, 1)
		binary.BigEndian.PutUint16(simple[10:], 0)
		binary.BigEndian.PutUint16(simple[12:], 0)
		simple[14] = 0x31 // on-curve, x same, y same
		composite := make([]byte, 18)
		binary.BigEndian.PutUint16(composite, 0xffff)
		binary.BigEndian.PutUint16(composite[10:], 0x0003) // words + XY arguments
		binary.BigEndian.PutUint16(composite[12:], 0) // glyph 0
		// Remaining four argument bytes are zero XY offsets.
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1)
		hhea := make([]byte, 10)
		maxp := make([]byte, 32)
		binary.BigEndian.PutUint32(maxp, 0x00010000)
		binary.BigEndian.PutUint16(maxp[4:], 2)
		binary.BigEndian.PutUint16(maxp[10:], maxPoints)
		binary.BigEndian.PutUint16(maxp[12:], maxContours)
		binary.BigEndian.PutUint16(maxp[28:], 1)
		binary.BigEndian.PutUint16(maxp[30:], 1)
		loca := make([]byte, 12)
		glyf := append(append([]byte{}, simple...), composite...)
		binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
		binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
		tables := []struct{ tag string; data []byte }{{"head",head},{"hhea",hhea},{"maxp",maxp},{"loca",loca},{"glyf",glyf}}
		data := make([]byte, 12+16*len(tables))
		copy(data,"OTTO")
		binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
		for i,table:=range tables {
			offset:=len(data);data=append(data,table.data...)
			entry:=data[12+16*i:12+16*(i+1)]
			copy(entry,table.tag)
			binary.BigEndian.PutUint32(entry[8:],uint32(offset))
			binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
		}
		font,err:=ParseFontContainer(data)
		if err!=nil { t.Fatalf("parse maxp composite point/contour fixture: %v",err) }
		return font
	}
	t.Run("points at declared maximum",func(t *testing.T) {
		outline,err:=makeFont(1,1).GlyphOutline(1)
		if err!=nil { t.Fatalf("rejected composite at declared point maximum: %v",err) }
		if len(outline.Contours)!=1 || len(outline.Contours[0])!=1 { t.Fatalf("outline=%+v; want one contour and one point",outline) }
	})
	t.Run("points exceed declared maximum",func(t *testing.T) {
		if _,err:=makeFont(0,1).GlyphOutline(1);err==nil { t.Fatal("accepted composite exceeding maxp.maxCompositePoints") }
	})
	t.Run("contours at declared maximum",func(t *testing.T) {
		if _,err:=makeFont(1,1).GlyphOutline(1);err!=nil { t.Fatalf("rejected composite at declared contour maximum: %v",err) }
	})
	t.Run("contours exceed declared maximum",func(t *testing.T) {
		if _,err:=makeFont(1,0).GlyphOutline(1);err==nil { t.Fatal("accepted composite exceeding maxp.maxCompositeContours") }
	})
}

func TestCompositeGlyphOutlineDepthBoundary(t *testing.T) {
 head := make([]byte, 54)
 binary.BigEndian.PutUint16(head[18:], 1000)
 binary.BigEndian.PutUint16(head[50:], 1)
 hhea := make([]byte, 10)
 maxp := make([]byte, 6)
 const glyphCount = 34
 binary.BigEndian.PutUint16(maxp[4:], glyphCount)

 // Glyph zero is empty. Every subsequent glyph references its predecessor,
 // producing a predictable chain whose recursion depth equals its glyph ID.
 glyf := make([]byte, 0, (glyphCount-1)*16)
 loca := make([]byte, 4*(glyphCount+1))
 for glyph := 1; glyph < glyphCount; glyph++ {
  binary.BigEndian.PutUint32(loca[4*glyph:], uint32(len(glyf)))
  component := make([]byte, 16)
  binary.BigEndian.PutUint16(component, 0xffff) // composite contour count
  binary.BigEndian.PutUint16(component[10:], 0x0002) // XY arguments
  binary.BigEndian.PutUint16(component[12:], uint16(glyph-1))
  glyf = append(glyf, component...)
 }
 binary.BigEndian.PutUint32(loca[4*glyphCount:], uint32(len(glyf)))

 tables := []struct { tag string; data []byte }{
  {"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf},
 }
 data := make([]byte, 12+16*len(tables))
 copy(data, "OTTO")
 binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
 for i, table := range tables {
  offset := len(data)
  data = append(data, table.data...)
  entry := data[12+16*i:]
  copy(entry, table.tag)
  binary.BigEndian.PutUint32(entry[8:], uint32(offset))
  binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
 }
 font, err := ParseFontContainer(data)
 if err != nil { t.Fatal(err) }

 if _, err := font.GlyphOutline(32); err != nil {
  t.Fatalf("rejected composite chain at maximum supported depth: %v", err)
 }
 if _, err := font.GlyphOutline(33); err == nil {
  t.Fatal("accepted composite chain beyond maximum supported depth")
 }
}

func TestGlyphOutlineExpansionBudgets(t *testing.T) {
	// A simple glyph with 65,536 points is referenced repeatedly by one
	// composite. The shared expansion budget must count both component decoding and
	// expanded output points, rejecting growth before the global cap is exceeded.
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)

	simple := make([]byte, 10+4+512+65536)
	binary.BigEndian.PutUint16(simple, 1) // one contour ending at point 65,535
	binary.BigEndian.PutUint16(simple[10:], 65535)
	pos := 14
	for i := 0; i < 256; i++ {
		simple[pos] = 0x2b // on-curve, short x, same y, repeat
		simple[pos+1] = 255
		pos += 2
	}
	for i := 0; i < 65536; i++ {
		simple[pos+i] = 1
	}

	const components = 17
	composite := make([]byte, 10+components*6)
	binary.BigEndian.PutUint16(composite, 0xffff)
	pos = 10
	for i := 0; i < components; i++ {
		flags := uint16(0x02) // XY arguments
		if i != components-1 {
			flags |= 0x20 // MORE_COMPONENTS
		}
		binary.BigEndian.PutUint16(composite[pos:], flags)
		binary.BigEndian.PutUint16(composite[pos+2:], 0)
		pos += 6 // zero-valued byte arguments are already present
	}

	glyf := append(append([]byte(nil), simple...), composite...)
	loca := make([]byte, 12)
	binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
	binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i:]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatal(err)
	}
	baseOutline, err := font.SimpleGlyphOutline(0)
	if err != nil {
		t.Fatalf("decode large simple-glyph fixture: %v", err)
	}
	basePoints := 0
	for _, contour := range baseOutline.Contours {
		basePoints += len(contour)
	}
	if basePoints != 65536 {
		t.Fatalf("simple-glyph fixture has %d points, want 65536", basePoints)
	}
	if _, err := font.GlyphOutline(1); err == nil {
		t.Fatal("accepted composite expansion beyond the shared point budget")
	}

	// Empty components isolate the component-count budget from point expansion.
	// The exact limit must remain accepted; only the next component is rejected.
	makeWideCompositeFont := func(componentCount int) *FontContainer {
		wide := make([]byte, 10+componentCount*6)
		binary.BigEndian.PutUint16(wide, 0xffff)
		pos := 10
		for i := 0; i < componentCount; i++ {
			flags := uint16(0x22) // XY arguments and another component follows.
			if i == componentCount-1 {
				flags = 0x02 // Final component.
			}
			binary.BigEndian.PutUint16(wide[pos:], flags)
			pos += 6 // Zero-valued byte arguments are already present.
		}
		wideLoca := make([]byte, 12)
		binary.BigEndian.PutUint32(wideLoca[8:], uint32(len(wide)))
		wideTables := []struct {
			tag  string
			data []byte
		}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", wideLoca}, {"glyf", wide}}
		wideData := make([]byte, 12+16*len(wideTables))
		copy(wideData, "OTTO")
		binary.BigEndian.PutUint16(wideData[4:], uint16(len(wideTables)))
		for i, table := range wideTables {
			offset := len(wideData)
			wideData = append(wideData, table.data...)
			entry := wideData[12+16*i:]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(wideData)
		if err != nil {
			t.Fatalf("parse %d-component font: %v", componentCount, err)
		}
		return font
	}
	atComponentLimit := makeWideCompositeFont(maxGlyphOutlineComponents)
	if _, err := atComponentLimit.GlyphOutline(1); err != nil {
		t.Fatalf("rejected composite at the %d-component limit: %v", maxGlyphOutlineComponents, err)
	}
	beyondComponentLimit := makeWideCompositeFont(maxGlyphOutlineComponents + 1)
	if _, err := beyondComponentLimit.GlyphOutline(1); err == nil {
		t.Fatal("accepted composite expansion beyond the component budget")
	}

 // Composite coordinate validation accepts the largest value strictly
 // inside the configured limit, but rejects a transform that crosses it.
 const boundaryPoints = 32769
 makeBoundaryFont := func(scale uint16, pointCount int, negative, yAxis, exactPositiveUpper bool, transform ...uint16) *FontContainer {
  head := make([]byte, 54)
  binary.BigEndian.PutUint16(head[18:], 1000)
  binary.BigEndian.PutUint16(head[50:], 1)
  hhea := make([]byte, 10)
  maxp := make([]byte, 6)
  binary.BigEndian.PutUint16(maxp[4:], 2)

  // Each point advances the selected axis by a signed int16 delta. Most
  // fixtures end one unit inside the cap; the 32,770-point positive fixture
  // uses a final one-unit delta to reach the exact inclusive upper bound.
  // Reserve the encoded coordinate streams. Y-axis cases include an
  // explicit zero X stream before their signed Y deltas.
  simpleSize := 14 + 3*pointCount
  if yAxis {
   simpleSize = 14 + 5*pointCount
  }
  simple := make([]byte, simpleSize)
  binary.BigEndian.PutUint16(simple, 1)
  binary.BigEndian.PutUint16(simple[10:], uint16(pointCount-1))
  pos := 14
  flag := byte(0x21) // on-curve, unchanged Y, long signed X delta
  if yAxis {
   flag = 0x01 // on-curve, long signed X and Y deltas
  }
  for i := 0; i < pointCount; i++ {
   simple[pos+i] = flag
  }
  // The X coordinate stream always precedes the Y stream. For Y-axis
  // cases, retain an explicit zero X delta for every point.
  pos += pointCount
  if yAxis {
   pos += 2 * pointCount // zero-filled X deltas
  }
  for i := 0; i < pointCount; i++ {
   delta := int16(0x7fff)
   if negative {
    delta = -32768
   } else if exactPositiveUpper && i == pointCount-1 {
    // The caller explicitly requests the exact inclusive upper boundary:
    // 32,769 maximum deltas followed by a one-unit final delta.
    delta = 1
   }
   binary.BigEndian.PutUint16(simple[pos+2*i:], uint16(delta))
  }

  // By default use a uniform scale. Optional transform coefficients
  // select the non-uniform (a,d) or 2x2 (a,c,b,d) representation.
  composite := make([]byte, 20)
  flags := uint16(0x000b) // words, XY arguments, uniform scale
  if len(transform) == 2 {
   flags = 0x0043 // words, XY arguments, independent X/Y scales
   composite = make([]byte, 22)
  } else if len(transform) == 4 {
   flags = 0x0083 // words, XY arguments, 2x2 matrix
   composite = make([]byte, 26)
  } else if len(transform) != 0 {
   t.Fatalf("unsupported boundary transform with %d coefficients", len(transform))
  }
  // Set the contour marker only after selecting the final record size:
  // replacing the slice above would otherwise discard the initialized bytes.
  binary.BigEndian.PutUint16(composite, 0xffff)
  binary.BigEndian.PutUint16(composite[10:], flags)
  binary.BigEndian.PutUint16(composite[12:], 0)
  if len(transform) == 0 {
   binary.BigEndian.PutUint16(composite[18:], scale)
  } else {
   for i, coefficient := range transform {
    binary.BigEndian.PutUint16(composite[18+2*i:], coefficient)
   }
  }

  glyf := append(append([]byte(nil), simple...), composite...)
  loca := make([]byte, 12)
  binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
  binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
  tables := []struct {
   tag string
   data []byte
  }{
   {"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf},
  }
  data := make([]byte, 12+16*len(tables))
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
  for i, table := range tables {
   offset := len(data)
   data = append(data, table.data...)
   entry := data[12+16*i:]
   copy(entry, table.tag)
   binary.BigEndian.PutUint32(entry[8:], uint32(offset))
   binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
  }
  font, err := ParseFontContainer(data)
  if err != nil {
   t.Fatalf("parse coordinate-boundary font: %v", err)
  }
  return font
 }
 inRangeFont := makeBoundaryFont(0x4000, boundaryPoints, false, false, false)
 simpleOutline, err := inRangeFont.SimpleGlyphOutline(0)
 if err != nil {
  t.Fatalf("rejected simple-glyph coordinate at (1<<30)-1: %v", err)
 }
 lastPoint := simpleOutline.Contours[0][len(simpleOutline.Contours[0])-1]
 if lastPoint.X != (1<<30)-1 {
  t.Fatalf("simple-glyph boundary point X=%d, want %d", lastPoint.X, (1<<30)-1)
 }
 if _, err := inRangeFont.GlyphOutline(1); err != nil {
  t.Fatalf("rejected composite coordinate at (1<<30)-1: %v", err)
 }
 // Keep overflow coverage independent from the exact-boundary fixture mode.
 if _, err := makeBoundaryFont(0x4000, boundaryPoints+1, false, false, false).SimpleGlyphOutline(0); err == nil {
  t.Fatal("accepted simple-glyph coordinate exceeding the coordinate limit")
 }
 if _, err := makeBoundaryFont(0x7fff, boundaryPoints, false, false, false).GlyphOutline(1); err == nil {
  t.Fatal("accepted composite transform exceeding the coordinate limit")
 }

 // Mirror the positive boundary with negative signed deltas. Every point
 // advances by -32768, placing the final point exactly at -(1<<30).
 negativeBoundary := makeBoundaryFont(0x4000, 32768, true, false, false)
 negativeOutline, err := negativeBoundary.SimpleGlyphOutline(0)
 if err != nil {
  t.Fatalf("rejected simple-glyph coordinate at -(1<<30): %v", err)
 }
 negativeLast := negativeOutline.Contours[0][len(negativeOutline.Contours[0])-1]
 if negativeLast.X != -(1<<30) {
  t.Fatalf("negative simple-glyph boundary point X=%d, want %d", negativeLast.X, -(1<<30))
 }
 if _, err := negativeBoundary.GlyphOutline(1); err != nil {
  t.Fatalf("rejected negative composite coordinate at -(1<<30): %v", err)
 }
 if _, err := makeBoundaryFont(0x4000, 32769, true, false, false).SimpleGlyphOutline(0); err == nil {
  t.Fatal("accepted negative simple-glyph coordinate exceeding the coordinate limit")
 }

 // Repeat the negative boundary on Y. This exercises the second coordinate
 // stream independently, including its composite-outline consumer.
 negativeYBoundary := makeBoundaryFont(0x4000, 32768, true, true, false)
 negativeYOutline, err := negativeYBoundary.SimpleGlyphOutline(0)
 if err != nil {
  t.Fatalf("rejected simple-glyph Y coordinate at -(1<<30): %v", err)
 }
 negativeYLast := negativeYOutline.Contours[0][len(negativeYOutline.Contours[0])-1]
 if negativeYLast.Y != -(1<<30) {
  t.Fatalf("negative simple-glyph boundary point Y=%d, want %d", negativeYLast.Y, -(1<<30))
 }
 if _, err := negativeYBoundary.GlyphOutline(1); err != nil {
  t.Fatalf("rejected negative composite Y coordinate at -(1<<30): %v", err)
 }
 if _, err := makeBoundaryFont(0x4000, 32769, true, true, false).SimpleGlyphOutline(0); err == nil {
  t.Fatal("accepted negative simple-glyph Y coordinate exceeding the coordinate limit")
 }

 // A transform can push an otherwise valid negative coordinate beyond the
 // inclusive lower bound. Cover both axes independently so the post-transform
 // guard cannot regress to checking only positive or X coordinates.
 negativeOverflowX := makeBoundaryFont(0x7fff, 32768, true, false, false)
 if _, err := negativeOverflowX.GlyphOutline(1); err == nil {
  t.Fatal("accepted composite transform below the negative X coordinate limit")
 }
 negativeOverflowY := makeBoundaryFont(0x7fff, 32768, true, true, false)
 if _, err := negativeOverflowY.GlyphOutline(1); err == nil {
  t.Fatal("accepted composite transform below the negative Y coordinate limit")
 }

 // Verify the inclusive positive limit on both coordinate streams. The
 // final one-unit delta makes the accumulated coordinate exactly 1<<30.
 positiveUpperX := makeBoundaryFont(0x4000, 32770, false, false, true)
 positiveUpperXOutline, err := positiveUpperX.SimpleGlyphOutline(0)
 if err != nil {
  t.Fatalf("rejected simple-glyph X coordinate at 1<<30: %v", err)
 }
 positiveUpperXLast := positiveUpperXOutline.Contours[0][len(positiveUpperXOutline.Contours[0])-1]
 if positiveUpperXLast.X != 1<<30 {
  t.Fatalf("positive simple-glyph boundary point X=%d, want %d", positiveUpperXLast.X, 1<<30)
 }
 if _, err := positiveUpperX.GlyphOutline(1); err != nil {
  t.Fatalf("rejected positive composite X coordinate at 1<<30: %v", err)
 }
 if _, err := makeBoundaryFont(0x4000, 32771, false, false, false).SimpleGlyphOutline(0); err == nil {
  t.Fatal("accepted positive simple-glyph X coordinate exceeding the coordinate limit")
 }

 positiveUpperY := makeBoundaryFont(0x4000, 32770, false, true, true)
 positiveUpperYOutline, err := positiveUpperY.SimpleGlyphOutline(0)
 if err != nil {
  t.Fatalf("rejected simple-glyph Y coordinate at 1<<30: %v", err)
 }
 positiveUpperYLast := positiveUpperYOutline.Contours[0][len(positiveUpperYOutline.Contours[0])-1]
 if positiveUpperYLast.Y != 1<<30 {
  t.Fatalf("positive simple-glyph boundary point Y=%d, want %d", positiveUpperYLast.Y, 1<<30)
 }
 if _, err := positiveUpperY.GlyphOutline(1); err != nil {
  t.Fatalf("rejected positive composite Y coordinate at 1<<30: %v", err)
 }
 if _, err := makeBoundaryFont(0x4000, 32771, false, true, false).SimpleGlyphOutline(0); err == nil {
  t.Fatal("accepted positive simple-glyph Y coordinate exceeding the coordinate limit")
 }

 // The recursion guard is inclusive at depth 32 and rejects the next
 // nested level. Build a chain of single-component glyphs ending in an
 // empty glyph so the test isolates recursion depth from point budgets.
 makeDepthFont := func(compositeCount int) *FontContainer {
  numGlyphs := compositeCount + 2 // empty glyph 0, chain, empty terminal
  head := make([]byte, 54)
  binary.BigEndian.PutUint16(head[18:], 1000)
  binary.BigEndian.PutUint16(head[50:], 1)
  hhea := make([]byte, 10)
  maxp := make([]byte, 6)
  binary.BigEndian.PutUint16(maxp[4:], uint16(numGlyphs))
  glyf := make([]byte, compositeCount*16)
  for i := 0; i < compositeCount; i++ {
   record := glyf[i*16 : (i+1)*16]
   binary.BigEndian.PutUint16(record, 0xffff)
   binary.BigEndian.PutUint16(record[10:], 0x02) // final component, XY byte args
   binary.BigEndian.PutUint16(record[12:], uint16(i+2))
  }
  loca := make([]byte, (numGlyphs+1)*4)
  for glyphID := 2; glyphID < numGlyphs; glyphID++ {
   binary.BigEndian.PutUint32(loca[glyphID*4:], uint32((glyphID-1)*16))
  }
  binary.BigEndian.PutUint32(loca[numGlyphs*4:], uint32(len(glyf)))
  tables := []struct { tag string; data []byte }{
   {"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf},
  }
  data := make([]byte, 12+16*len(tables))
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
  for i, table := range tables {
   offset := len(data)
   data = append(data, table.data...)
   entry := data[12+16*i : 12+16*(i+1)]
   copy(entry, table.tag)
   binary.BigEndian.PutUint32(entry[8:], uint32(offset))
   binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
  }
  font, parseErr := ParseFontContainer(data)
  if parseErr != nil {
   t.Fatalf("parse %d-level composite chain: %v", compositeCount, parseErr)
  }
  return font
 }
 if _, err := makeDepthFont(32).GlyphOutline(1); err != nil {
  t.Fatalf("rejected composite chain ending at recursion depth 32: %v", err)
 }
 if _, err := makeDepthFont(33).GlyphOutline(1); err == nil {
  t.Fatal("accepted composite chain exceeding recursion depth 32")
 }

 // Each composite below stays well under the per-record component limit,
 // but expanding the outer glyph repeats the inner component list enough
 // times to exceed the shared 4,096-component budget.
 makeNestedComponentBudgetFont := func(componentsPerGlyph int) *FontContainer {
  head := make([]byte, 54)
  binary.BigEndian.PutUint16(head[18:], 1000)
  binary.BigEndian.PutUint16(head[50:], 1)
  hhea := make([]byte, 10)
  maxp := make([]byte, 6)
  binary.BigEndian.PutUint16(maxp[4:], 3)

  empty := make([]byte, 12) // glyph 0: empty simple glyph with zero instruction length
  makeComposite := func(componentCount int, childGlyph uint16) []byte {
   record := make([]byte, 10+componentCount*6)
   binary.BigEndian.PutUint16(record, 0xffff)
   pos := 10
   for i := 0; i < componentCount; i++ {
    flags := uint16(0x22) // MORE_COMPONENTS and XY byte arguments
    if i == componentCount-1 {
     flags = 0x02 // final component
    }
    binary.BigEndian.PutUint16(record[pos:], flags)
    binary.BigEndian.PutUint16(record[pos+2:], childGlyph)
    pos += 6 // two zero-valued byte arguments
   }
   return record
  }
  inner := makeComposite(componentsPerGlyph, 0)
  outer := makeComposite(componentsPerGlyph, 1)
  glyf := append(append(append([]byte(nil), empty...), inner...), outer...)
  loca := make([]byte, 16)
  binary.BigEndian.PutUint32(loca[4:], uint32(len(empty)))
  binary.BigEndian.PutUint32(loca[8:], uint32(len(empty)+len(inner)))
  binary.BigEndian.PutUint32(loca[12:], uint32(len(glyf)))
  tables := []struct { tag string; data []byte }{
   {"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf},
  }
  data := make([]byte, 12+16*len(tables))
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
  for i, table := range tables {
   offset := len(data)
   data = append(data, table.data...)
   entry := data[12+16*i : 12+16*(i+1)]
   copy(entry, table.tag)
   binary.BigEndian.PutUint32(entry[8:], uint32(offset))
   binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
  }
  font, parseErr := ParseFontContainer(data)
  if parseErr != nil {
   t.Fatalf("parse nested component-budget fixture: %v", parseErr)
  }
  return font
 }
 // 64 outer components plus 64 expansions of a 64-component child
 // require 4,160 component visits, while each record contains only 64.
 if _, err := makeNestedComponentBudgetFont(64).GlyphOutline(2); err == nil {
  t.Fatal("accepted nested composite expansion beyond the shared component budget")
 }

 // Repeated nested children must share the expanded-point budget as well.
 // Each simple glyph has 20,000 points; the inner composite repeats it 16
 // times and the outer composite repeats that inner outline twice. Neither
 // composite record is individually large, but the nested expansion exceeds
 // the global point cap.
 makeNestedPointBudgetFont := func() *FontContainer {
  head := make([]byte, 54)
  binary.BigEndian.PutUint16(head[18:], 1000)
  binary.BigEndian.PutUint16(head[50:], 1)
  hhea := make([]byte, 10)
  maxp := make([]byte, 6)
  binary.BigEndian.PutUint16(maxp[4:], 3)

  const simplePointCount = 20000
  simple := make([]byte, 14+simplePointCount)
  binary.BigEndian.PutUint16(simple, 1)
  binary.BigEndian.PutUint16(simple[10:], uint16(simplePointCount-1))
  // One on-curve point flag per point; both coordinate deltas are zero.
  for i := 0; i < simplePointCount; i++ {
   simple[14+i] = 0x31
  }
  makeComposite := func(componentCount int, childGlyph uint16) []byte {
   record := make([]byte, 10+componentCount*6)
   binary.BigEndian.PutUint16(record, 0xffff)
   pos := 10
   for i := 0; i < componentCount; i++ {
    flags := uint16(0x22)
    if i == componentCount-1 {
     flags = 0x02
    }
    binary.BigEndian.PutUint16(record[pos:], flags)
    binary.BigEndian.PutUint16(record[pos+2:], childGlyph)
    pos += 6
   }
   return record
  }
  inner := makeComposite(16, 0)
  outer := makeComposite(2, 1)
  glyf := append(append(append([]byte(nil), simple...), inner...), outer...)
  loca := make([]byte, 16)
  binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
  binary.BigEndian.PutUint32(loca[8:], uint32(len(simple)+len(inner)))
  binary.BigEndian.PutUint32(loca[12:], uint32(len(glyf)))
  tables := []struct { tag string; data []byte }{
   {"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf},
  }
  data := make([]byte, 12+16*len(tables))
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
  for i, table := range tables {
   offset := len(data)
   data = append(data, table.data...)
   entry := data[12+16*i : 12+16*(i+1)]
   copy(entry, table.tag)
   binary.BigEndian.PutUint32(entry[8:], uint32(offset))
   binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
  }
  font, parseErr := ParseFontContainer(data)
  if parseErr != nil {
   t.Fatalf("parse nested point-budget fixture: %v", parseErr)
  }
  return font
 }
 if _, err := makeNestedPointBudgetFont().GlyphOutline(2); err == nil {
  t.Fatal("accepted nested composite expansion beyond the shared point budget")
 }

 // Isolate the exact simple-glyph endpoint before exercising the
 // composite transform. This distinguishes malformed coordinate fixtures
 // from failures introduced while expanding the composite component.
 nonUniformPositiveXBoundary := makeBoundaryFont(0x4000, 32770, false, false, true, 16384, 8192)
 if outline, err := nonUniformPositiveXBoundary.SimpleGlyphOutline(0); err != nil {
  t.Fatalf("rejected exact positive X boundary in simple glyph before non-uniform transform: %v", err)
 } else if got := outline.Contours[0][len(outline.Contours[0])-1].X; got != 1<<30 {
  t.Fatalf("simple glyph exact positive X boundary=%d, want %d", got, 1<<30)
 }

 // Verify the exact bytes selected by loca before composite dispatch. The
 // simple-glyph isolation above proves glyph 0 is valid; this assertion
 // makes a stale or misdirected glyph-1 slice fail at the fixture boundary.
 compositeData, err := nonUniformPositiveXBoundary.glyphData(1)
 if err != nil {
  t.Fatalf("read composite glyph 1 fixture: %v", err)
 }
 if len(compositeData) < 10 {
  t.Fatalf("composite glyph 1 fixture has only %d bytes", len(compositeData))
 }
 if got := int16(binary.BigEndian.Uint16(compositeData)); got != -1 {
  loca, _ := nonUniformPositiveXBoundary.Table("loca")
  glyf, _ := nonUniformPositiveXBoundary.Table("glyf")
  t.Fatalf("glyph 1 fixture dispatch contour count=%d, want -1 (loca[1]=%d loca[2]=%d glyf_len=%d header=% x)", got, binary.BigEndian.Uint32(loca[4:]), binary.BigEndian.Uint32(loca[8:]), len(glyf), compositeData[:10])
 }
 if len(compositeData) != 22 {
  t.Fatalf("composite glyph 1 fixture length=%d, want 22", len(compositeData))
 }
 if flags := binary.BigEndian.Uint16(compositeData[10:]); flags != 0x0043 {
  t.Fatalf("composite glyph 1 fixture flags=%#04x, want %#04x", flags, 0x0043)
 }
 if child := binary.BigEndian.Uint16(compositeData[12:]); child != 0 {
  t.Fatalf("composite glyph 1 fixture child=%d, want glyph 0", child)
 }
 if a, d := binary.BigEndian.Uint16(compositeData[18:]), binary.BigEndian.Uint16(compositeData[20:]); a != 16384 || d != 8192 {
  t.Fatalf("composite glyph 1 fixture scales=(%d,%d), want (16384,8192)", a, d)
 }

 // Independent X/Y scales must preserve inclusive endpoints and reject
 // overflow on either axis, including negative coordinates.
 if outline, err := nonUniformPositiveXBoundary.GlyphOutline(1); err != nil {
  t.Fatalf("rejected exact positive X boundary with non-uniform transform: %v", err)
 } else if got := outline.Contours[0][len(outline.Contours[0])-1].X; got != 1<<30 {
  t.Fatalf("composite exact positive X boundary=%d, want %d", got, 1<<30)
 }
 if _, err := makeBoundaryFont(0x4000, 32770, false, false, true, 32767, 16384).GlyphOutline(1); err == nil {
  t.Fatal("accepted positive X overflow with non-uniform transform")
 }
 if _, err := makeBoundaryFont(0x4000, 32768, true, true, false, 8192, 16384).GlyphOutline(1); err != nil {
  t.Fatalf("rejected exact negative Y boundary with non-uniform transform: %v", err)
 }
 if _, err := makeBoundaryFont(0x4000, 32768, true, true, false, 16384, 32767).GlyphOutline(1); err == nil {
  t.Fatal("accepted negative Y overflow with non-uniform transform")
 }
 if _, err := makeBoundaryFont(0x4000, 32770, false, true, true, 8192, 16384).GlyphOutline(1); err != nil {
  t.Fatalf("rejected exact positive Y boundary with non-uniform transform: %v", err)
 }
 if _, err := makeBoundaryFont(0x4000, 32770, false, true, true, 16384, 32767).GlyphOutline(1); err == nil {
  t.Fatal("accepted positive Y overflow with non-uniform transform")
 }
 if _, err := makeBoundaryFont(0x4000, 32768, true, false, false, 32767, 16384).GlyphOutline(1); err == nil {
  t.Fatal("accepted negative X overflow with non-uniform transform")
 }

 // In a 2x2 matrix, c maps X into Y and b maps Y into X. Exercise
 // positive and negative overflow through both cross-axis coefficients.
 // An identity 2x2 matrix must retain inclusive positive and
 // negative endpoints without introducing cross-axis overflow.
 for _, tc := range []struct {
  name string
  points int
  negative bool
  yAxis bool
 }{
  {"positive X endpoint", 32770, false, false},
  {"negative Y endpoint", 32768, true, true},
 } {
  t.Run("matrix identity "+tc.name, func(t *testing.T) {
   if _, err := makeBoundaryFont(0x4000, tc.points, tc.negative, tc.yAxis, !tc.negative, 16384, 0, 0, 16384).GlyphOutline(1); err != nil {
    t.Fatalf("rejected exact endpoint with identity matrix: %v", err)
   }
  })
 }

 matrixCases := []struct {
  name string
  points int
  negative bool
  yAxis bool
  matrix []uint16
 }{
  {"positive Y to X", 32770, false, true, []uint16{16384, 0, 32767, 16384}},
  {"negative Y to X", 32768, true, true, []uint16{16384, 0, 32767, 16384}},
  {"positive X to Y", 32770, false, false, []uint16{16384, 32767, 0, 16384}},
  {"negative X to Y", 32768, true, false, []uint16{16384, 32767, 0, 16384}},
 }
 for _, tc := range matrixCases {
  t.Run("matrix cross-axis "+tc.name, func(t *testing.T) {
   if _, err := makeBoundaryFont(0x4000, tc.points, tc.negative, tc.yAxis, !tc.negative, tc.matrix...).GlyphOutline(1); err == nil {
    t.Fatalf("accepted transformed coordinate overflow for %s", tc.name)
   }
  })
 }

}

func TestFontCmap12AcceptsMaximumUnicodeAndGlyphIDs(t *testing.T) {
 head := make([]byte, 20)
 binary.BigEndian.PutUint16(head[18:], 1000)
 hhea := make([]byte, 10)
 maxp := make([]byte, 6)
 binary.BigEndian.PutUint16(maxp[4:], 100)

 // U+10FFFF is the largest Unicode scalar value. Mapping it to the
 // final valid glyph ID exercises both inclusive upper boundaries.
 cmap := make([]byte, 40)
 binary.BigEndian.PutUint16(cmap[2:], 1)
 binary.BigEndian.PutUint16(cmap[4:], 3)
 binary.BigEndian.PutUint16(cmap[6:], 10)
 binary.BigEndian.PutUint32(cmap[8:], 12)
 sub := cmap[12:]
 binary.BigEndian.PutUint16(sub, 12)
 binary.BigEndian.PutUint32(sub[4:], 28)
 binary.BigEndian.PutUint32(sub[12:], 1)
 binary.BigEndian.PutUint32(sub[16:], 0x10ffff)
 binary.BigEndian.PutUint32(sub[20:], 0x10ffff)
 binary.BigEndian.PutUint32(sub[24:], 99)

 tables := []struct { tag string; data []byte }{
  {"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap},
 }
 data := make([]byte, 12+16*len(tables))
 copy(data, "OTTO")
 binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
 for i, table := range tables {
  offset := len(data)
  data = append(data, table.data...)
  entry := data[12+16*i:]
  copy(entry, table.tag)
  binary.BigEndian.PutUint32(entry[8:], uint32(offset))
  binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
 }
 font, err := ParseFontContainer(data)
 if err != nil { t.Fatal(err) }

 glyph, err := font.GlyphIndex(0x10ffff)
 if err != nil || glyph != 99 {
  t.Fatalf("maximum Unicode scalar mapped to glyph %d, err=%v; want glyph 99", glyph, err)
 }
 glyph, err = font.GlyphIndex(0x10fffe)
 if err != nil || glyph != 0 {
  t.Fatalf("unmapped adjacent scalar returned glyph %d, err=%v; want glyph 0", glyph, err)
 }
}


func TestFontCmap4MapsLastNonSentinelBMPScalar(t *testing.T) {
 head := make([]byte, 20)
 binary.BigEndian.PutUint16(head[18:], 1000)
 hhea := make([]byte, 10)
 maxp := make([]byte, 6)
 binary.BigEndian.PutUint16(maxp[4:], 100)

 // Two format-4 segments: U+FFFE maps to glyph 99 and the required
 // U+FFFF sentinel maps to glyph zero. This pins the final non-sentinel
 // BMP code point without treating the sentinel as ordinary text.
 cmap := make([]byte, 12+32)
 binary.BigEndian.PutUint16(cmap[2:], 1)
 binary.BigEndian.PutUint16(cmap[4:], 3)
 binary.BigEndian.PutUint16(cmap[6:], 1)
 binary.BigEndian.PutUint32(cmap[8:], 12)
 sub := cmap[12:]
 binary.BigEndian.PutUint16(sub, 4)
 binary.BigEndian.PutUint16(sub[2:], 32)
 binary.BigEndian.PutUint16(sub[6:], 4)
 binary.BigEndian.PutUint16(sub[8:], 4)
 binary.BigEndian.PutUint16(sub[10:], 1)
 binary.BigEndian.PutUint16(sub[14:], 0xfffe)
 binary.BigEndian.PutUint16(sub[16:], 0xffff)
 binary.BigEndian.PutUint16(sub[20:], 0xfffe)
 binary.BigEndian.PutUint16(sub[22:], 0xffff)
 binary.BigEndian.PutUint16(sub[24:], 0x0065)
 binary.BigEndian.PutUint16(sub[26:], 1)

 tables := []struct { tag string; data []byte }{
  {"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap},
 }
 data := make([]byte, 12+16*len(tables))
 copy(data, "OTTO")
 binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
 for i, table := range tables {
  offset := len(data)
  data = append(data, table.data...)
  entry := data[12+16*i:]
  copy(entry, table.tag)
  binary.BigEndian.PutUint32(entry[8:], uint32(offset))
  binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
 }
 font, err := ParseFontContainer(data)
 if err != nil { t.Fatal(err) }

 glyph, err := font.GlyphIndex(0xfffe)
 if err != nil || glyph != 99 {
  t.Fatalf("U+FFFE mapped to glyph %d, err=%v; want glyph 99", glyph, err)
 }
 glyph, err = font.GlyphIndex(0xffff)
 if err != nil || glyph != 0 {
  t.Fatalf("U+FFFF sentinel mapped to glyph %d, err=%v; want glyph 0", glyph, err)
 }
}



func TestCompositeGlyphOutlineTransformMatrixVariants(t *testing.T) {
 makeFont := func(flags uint16, transform []uint16) *FontContainer {
  head := make([]byte, 54)
  binary.BigEndian.PutUint16(head[18:], 1000)
  binary.BigEndian.PutUint16(head[50:], 1)
  hhea := make([]byte, 10)
  maxp := make([]byte, 6)
  binary.BigEndian.PutUint16(maxp[4:], 2)

  // The second point is (20,20), ensuring the 2x2 matrix's
  // cross-axis term contributes to the resulting X coordinate.
  simple := make([]byte, 18)
  binary.BigEndian.PutUint16(simple, 1)
  binary.BigEndian.PutUint16(simple[10:], 1)
  simple[14], simple[15] = 0x31, 0x37
  simple[16], simple[17] = 20, 20

  component := make([]byte, 18+2*len(transform))
  binary.BigEndian.PutUint16(component, 0xffff)
  binary.BigEndian.PutUint16(component[10:], flags)
  binary.BigEndian.PutUint16(component[12:], 0) // child glyph
  binary.BigEndian.PutUint16(component[14:], 10)
  binary.BigEndian.PutUint16(component[16:], 5)
  for i, value := range transform {
   binary.BigEndian.PutUint16(component[18+2*i:], value)
  }
  glyf := append(append([]byte(nil), simple...), component...)
  loca := make([]byte, 12)
  binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
  binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))

  tables := []struct { tag string; data []byte }{
   {"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf},
  }
  data := make([]byte, 12+16*len(tables))
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
  for i, table := range tables {
   offset := len(data)
   data = append(data, table.data...)
   entry := data[12+16*i:]
   copy(entry, table.tag)
   binary.BigEndian.PutUint32(entry[8:], uint32(offset))
   binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
  }
  font, err := ParseFontContainer(data)
  if err != nil { t.Fatalf("build font: %v", err) }
  return font
 }

 cases := []struct {
  name string
  flags uint16
  transform []uint16
  want [2]GlyphPoint
 }{
  {
   name: "independent x and y scale",
   flags: 0x0043, // words, XY values, WE_HAVE_AN_X_AND_Y_SCALE
   transform: []uint16{8192, 16384}, // x=1/2, y=1
   want: [2]GlyphPoint{{10, 5, true}, {20, 25, true}},
  },
  {
   name: "two by two matrix",
   flags: 0x0083, // words, XY values, WE_HAVE_A_TWO_BY_TWO
   transform: []uint16{8192, 0, 4096, 16384}, // a=1/2, c=0, b=1/4, d=1
   want: [2]GlyphPoint{{10, 5, true}, {25, 25, true}},
  },
  {
   name: "negative two by two matrix coefficients",
   flags: 0x0083, // words, XY values, WE_HAVE_A_TWO_BY_TWO
   transform: []uint16{0xE000, 0xF000, 0xF000, 16384}, // a=-1/2, c=-1/4, b=-1/4, d=1
   want: [2]GlyphPoint{{10, 5, true}, {-5, 20, true}},
  },
  {
   name: "negative two by two matrix d coefficient",
   flags: 0x0083, // words, XY values, WE_HAVE_A_TWO_BY_TWO
   transform: []uint16{8192, 4096, 4096, 0xC000}, // a=1/2, c=1/4, b=1/4, d=-1
   want: [2]GlyphPoint{{10, 5, true}, {25, -10, true}},
  },
  {
   name: "F2Dot14 signed coefficient extremes",
   flags: 0x0083, // words, XY values, WE_HAVE_A_TWO_BY_TWO
   transform: []uint16{0x7FFF, 0, 0, 0x8000}, // a=32767/16384, d=-2
   want: [2]GlyphPoint{{10, 5, true}, {50, -35, true}},
  },
  {
   name: "all four F2Dot14 signed coefficient extremes",
   flags: 0x0083, // words, XY values, WE_HAVE_A_TWO_BY_TWO
   transform: []uint16{0x7FFF, 0x8000, 0x7FFF, 0x8000}, // a=+max, c=-2, b=+max, d=-2
   want: [2]GlyphPoint{{10, 5, true}, {90, -75, true}},
  },
 }

 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   font := makeFont(tc.flags, tc.transform)
   outline, err := font.GlyphOutline(1)
   if err != nil { t.Fatalf("decode transformed composite: %v", err) }
   if len(outline.Contours) != 1 || len(outline.Contours[0]) != 2 ||
    outline.Contours[0][0] != tc.want[0] || outline.Contours[0][1] != tc.want[1] {
    t.Fatalf("points=%+v; want %v", outline.Contours, tc.want)
   }
  })
 }
}

func TestCompositeGlyphOutlineRoundScaledOffset(t *testing.T) {
 makeFont := func(flags uint16, transform []uint16, offsetX, offsetY int16) *FontContainer {
  head := make([]byte, 54)
  binary.BigEndian.PutUint16(head[18:], 1000)
  binary.BigEndian.PutUint16(head[50:], 1)
  hhea := make([]byte, 10)
  maxp := make([]byte, 6)
  binary.BigEndian.PutUint16(maxp[4:], 2)

  // Encode source points (1,1) and (2,2).
  simple := make([]byte, 20)
  binary.BigEndian.PutUint16(simple, 1)
  binary.BigEndian.PutUint16(simple[10:], 1)
  simple[14], simple[15] = 0x37, 0x37
  simple[16], simple[17], simple[18], simple[19] = 1, 1, 1, 1

  component := make([]byte, 18+2*len(transform))
  binary.BigEndian.PutUint16(component, 0xffff)
  binary.BigEndian.PutUint16(component[10:], flags)
  binary.BigEndian.PutUint16(component[12:], 0)
  binary.BigEndian.PutUint16(component[14:], uint16(offsetX))
  binary.BigEndian.PutUint16(component[16:], uint16(offsetY))
  for i, coefficient := range transform {
   binary.BigEndian.PutUint16(component[18+2*i:], coefficient)
  }

  glyf := append(append([]byte(nil), simple...), component...)
  loca := make([]byte, 12)
  binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
  binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
  tables := []struct { tag string; data []byte }{
   {"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf},
  }
  data := make([]byte, 12+16*len(tables))
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
  for i, table := range tables {
   offset := len(data)
   data = append(data, table.data...)
   entry := data[12+16*i:]
   copy(entry, table.tag)
   binary.BigEndian.PutUint32(entry[8:], uint32(offset))
   binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
  }
  font, err := ParseFontContainer(data)
  if err != nil { t.Fatalf("build font: %v", err) }
  return font
 }

 cases := []struct {
  name string
  flags uint16
  transform []uint16
  offsetX, offsetY int16
  want [2]GlyphPoint
 }{
  {"uniform fractional scaled offset", 0x080b, []uint16{8192}, 1, 1,
   [2]GlyphPoint{{1, 1, true}, {2, 2, true}}},
  {"uniform rounded scaled offset", 0x080f, []uint16{8192}, 1, 1,
   [2]GlyphPoint{{2, 2, true}, {2, 2, true}}},
  {"negative half-grid rounded scaled offset", 0x080f, []uint16{8192}, -1, -1,
   [2]GlyphPoint{{-1, -1, true}, {0, 0, true}}},
  {"negative fractional scaled offset", 0x080b, []uint16{8192}, -1, -1,
   [2]GlyphPoint{{0, 0, true}, {1, 1, true}}},
  {"non-uniform unscaled offset", 0x0043, []uint16{8192, 16384}, 1, 1,
   [2]GlyphPoint{{2, 2, true}, {2, 3, true}}},
  {"non-uniform scaled offset", 0x0843, []uint16{8192, 16384}, 1, 1,
   [2]GlyphPoint{{1, 2, true}, {2, 3, true}}},
  {"non-uniform rounded scaled offset", 0x0847, []uint16{8192, 16384}, 1, 1,
   [2]GlyphPoint{{2, 2, true}, {2, 3, true}}},
  {"non-uniform negative fractional scaled offset", 0x0843, []uint16{8192, 16384}, -1, -1,
   [2]GlyphPoint{{0, 0, true}, {1, 1, true}}},
  {"non-uniform negative rounded scaled offset", 0x0847, []uint16{8192, 16384}, -1, -1,
   [2]GlyphPoint{{-1, 0, true}, {0, 1, true}}},
  {"matrix unscaled offset", 0x0083, []uint16{8192, 0, 4096, 16384}, 1, 1,
   [2]GlyphPoint{{2, 2, true}, {3, 3, true}}},
  {"matrix scaled offset", 0x0883, []uint16{8192, 0, 4096, 16384}, 1, 1,
   [2]GlyphPoint{{2, 2, true}, {2, 3, true}}},
  {"matrix rounded scaled offset", 0x0887, []uint16{8192, 0, 4096, 16384}, 1, 1,
   [2]GlyphPoint{{2, 2, true}, {3, 3, true}}},
  {"matrix negative scaled offset", 0x0883, []uint16{8192, 0, 4096, 16384}, -1, -1,
   [2]GlyphPoint{{0, 0, true}, {1, 1, true}}},
  {"matrix negative rounded scaled offset", 0x0887, []uint16{8192, 0, 4096, 16384}, -1, -1,
   [2]GlyphPoint{{0, 0, true}, {1, 1, true}}},
  {"matrix y-cross-axis unscaled offset", 0x0083, []uint16{8192, 4096, 0, 16384}, 1, 1,
   [2]GlyphPoint{{2, 2, true}, {2, 4, true}}},
  {"matrix y-cross-axis scaled offset", 0x0883, []uint16{8192, 4096, 0, 16384}, 1, 1,
   [2]GlyphPoint{{1, 3, true}, {2, 4, true}}},
  {"matrix y-cross-axis rounded scaled offset", 0x0887, []uint16{8192, 4096, 0, 16384}, 1, 1,
   [2]GlyphPoint{{2, 2, true}, {2, 4, true}}},
  {"matrix mixed-sign rounded scaled offset", 0x0887, []uint16{8192, 4096, 0, 16384}, 1, -1,
   [2]GlyphPoint{{2, 0, true}, {2, 2, true}}},
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   outline, err := makeFont(tc.flags, tc.transform, tc.offsetX, tc.offsetY).GlyphOutline(1)
   if err != nil { t.Fatalf("decode composite: %v", err) }
   if len(outline.Contours) != 1 || len(outline.Contours[0]) != 2 ||
    outline.Contours[0][0] != tc.want[0] || outline.Contours[0][1] != tc.want[1] {
    t.Fatalf("points=%+v; want %v", outline.Contours, tc.want)
   }
  })
 }
}
// TestNestedPointMatchedCompositeGlyph verifies that point indices in a
// nested composite refer to the fully expanded parent and child point lists.
// The child is first scaled and translated, then sheared and attached to a
// point in the outer glyph.
func TestNestedPointMatchedCompositeGlyph(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 3)

	// The simple glyph contains (0,0) and (20,0).
	simple := make([]byte, 17)
	binary.BigEndian.PutUint16(simple, 1)
	binary.BigEndian.PutUint16(simple[10:], 1)
	simple[14], simple[15], simple[16] = 0x31, 0x33, 20

	// Glyph 1 scales the simple child by 1.5 and translates it by (10,5).
	inner := make([]byte, 20)
	binary.BigEndian.PutUint16(inner, 0xffff)
	binary.BigEndian.PutUint16(inner[10:], 0x000b) // words, XY args, uniform scale
	binary.BigEndian.PutUint16(inner[12:], 0)
	binary.BigEndian.PutUint16(inner[14:], 10)
	binary.BigEndian.PutUint16(inner[16:], 5)
	binary.BigEndian.PutUint16(inner[18:], 24576) // 1.5

	// Glyph 2 first contributes the parent points (0,0) and (20,0).
	// Its second component references glyph 1 and attaches child point 1
	// to parent point 1 after applying y' = 0.5*x + y.
	outer := make([]byte, 34)
	binary.BigEndian.PutUint16(outer, 0xffff)
	binary.BigEndian.PutUint16(outer[10:], 0x0023) // words, XY args, more components
	binary.BigEndian.PutUint16(outer[12:], 0)
	binary.BigEndian.PutUint16(outer[14:], 0)
	binary.BigEndian.PutUint16(outer[16:], 0)

	pos := 18
	binary.BigEndian.PutUint16(outer[pos:], 0x0081) // words, point args, 2x2 matrix
	binary.BigEndian.PutUint16(outer[pos+2:], 1)
	binary.BigEndian.PutUint16(outer[pos+4:], 1) // parent point 1
	binary.BigEndian.PutUint16(outer[pos+6:], 1) // child point 1
	binary.BigEndian.PutUint16(outer[pos+8:], 16384) // a = 1
	binary.BigEndian.PutUint16(outer[pos+10:], 8192) // c = 0.5
	binary.BigEndian.PutUint16(outer[pos+12:], 0) // b = 0
	binary.BigEndian.PutUint16(outer[pos+14:], 16384) // d = 1

	glyf := append(append(append([]byte(nil), simple...), inner...), outer...)
	loca := make([]byte, 16)
	binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
	binary.BigEndian.PutUint32(loca[8:], uint32(len(simple)+len(inner)))
	binary.BigEndian.PutUint32(loca[12:], uint32(len(glyf)))
	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}

	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse nested point-matched fixture: %v", err)
	}
	outline, err := font.GlyphOutline(2)
	if err != nil {
		t.Fatalf("decode nested point-matched outline: %v", err)
	}
	want := [][]GlyphPoint{
		{{0, 0, true}, {20, 0, true}},
		{{-10, -15, true}, {20, 0, true}},
	}
	if len(outline.Contours) != len(want) {
		t.Fatalf("nested point-matched contours=%+v; want %d contours", outline.Contours, len(want))
	}
	for i := range want {
		if len(outline.Contours[i]) != len(want[i]) {
			t.Fatalf("contour %d points=%+v; want %v", i, outline.Contours[i], want[i])
		}
		for j := range want[i] {
			if outline.Contours[i][j] != want[i][j] {
				t.Fatalf("contour %d point %d=%+v; want %+v", i, j, outline.Contours[i][j], want[i][j])
			}
		}
	}

}

 
// TestNestedCompositePointIndicesAcrossContours verifies that point matching
// counts points across contour boundaries in both an already-expanded parent
// and a nested composite child.
func TestNestedCompositePointIndicesAcrossContours(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 3)

	// Two contours: (0,0)-(10,0), then (100,0)-(110,0).
	// Point index 2 is therefore the first point of the second contour.
	simple := make([]byte, 23)
	binary.BigEndian.PutUint16(simple, 2)
	binary.BigEndian.PutUint16(simple[10:], 1)
	binary.BigEndian.PutUint16(simple[12:], 3)
	simple[14], simple[15] = 0, 0 // no instructions
	simple[16] = 0x31 // zero X/Y deltas for point 0
	simple[17], simple[18], simple[19] = 0x33, 0x33, 0x33
	simple[20], simple[21], simple[22] = 10, 90, 10

	// Glyph 1 wraps the two-contour simple glyph in a composite.
	inner := make([]byte, 18)
	binary.BigEndian.PutUint16(inner, 0xffff)
	binary.BigEndian.PutUint16(inner[10:], 0x0003) // words, XY arguments
	binary.BigEndian.PutUint16(inner[12:], 0)
	binary.BigEndian.PutUint16(inner[14:], 0)
	binary.BigEndian.PutUint16(inner[16:], 0)

	// Glyph 2 adds glyph 1 unchanged, then adds it again at half X scale.
	// Both attachment indices are 2, crossing into contour 2 of the
	// expanded parent and the nested child respectively.
	outer := make([]byte, 30)
	binary.BigEndian.PutUint16(outer, 0xffff)
	binary.BigEndian.PutUint16(outer[10:], 0x0023) // words, XY args, more components
	binary.BigEndian.PutUint16(outer[12:], 1)
	binary.BigEndian.PutUint16(outer[14:], 0)
	binary.BigEndian.PutUint16(outer[16:], 0)

	pos := 18
	binary.BigEndian.PutUint16(outer[pos:], 0x0041) // words, point args, X/Y scale
	binary.BigEndian.PutUint16(outer[pos+2:], 1)
	binary.BigEndian.PutUint16(outer[pos+4:], 2) // parent point 2: contour 2
	binary.BigEndian.PutUint16(outer[pos+6:], 2) // child point 2: contour 2
	binary.BigEndian.PutUint16(outer[pos+8:], 8192) // X scale = 0.5
	binary.BigEndian.PutUint16(outer[pos+10:], 16384) // Y scale = 1

	glyf := append(append(append([]byte(nil), simple...), inner...), outer...)
	loca := make([]byte, 16)
	binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
	binary.BigEndian.PutUint32(loca[8:], uint32(len(simple)+len(inner)))
	binary.BigEndian.PutUint32(loca[12:], uint32(len(glyf)))
	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}

	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse multi-contour nested fixture: %v", err)
	}
	outline, err := font.GlyphOutline(2)
	if err != nil {
		t.Fatalf("decode multi-contour nested fixture: %v", err)
	}
	want := [][]GlyphPoint{
		{{0, 0, true}, {10, 0, true}},
		{{100, 0, true}, {110, 0, true}},
		{{50, 0, true}, {55, 0, true}},
		{{100, 0, true}, {105, 0, true}},
	}
	if len(outline.Contours) != len(want) {
		t.Fatalf("nested multi-contour outline=%+v; want %d contours", outline.Contours, len(want))
	}
	for i := range want {
		if len(outline.Contours[i]) != len(want[i]) {
			t.Fatalf("contour %d points=%+v; want %v", i, outline.Contours[i], want[i])
		}
		for j := range want[i] {
			if outline.Contours[i][j] != want[i][j] {
				t.Fatalf("contour %d point %d=%+v; want %+v", i, j, outline.Contours[i][j], want[i][j])
			}
		}
	}
	// The expanded parent and nested child each contain four flattened points.
	// Index 4 is therefore the first invalid attachment index for either.
	glyfOffset := int(font.tables["glyf"].Offset)
	secondComponent := glyfOffset + len(simple) + len(inner) + 18
	parentArg, childArg := secondComponent+4, secondComponent+6
	binary.BigEndian.PutUint16(font.data[parentArg:], 3)
	binary.BigEndian.PutUint16(font.data[childArg:], 3)
	lastPointOutline, err := font.GlyphOutline(2)
	if err != nil {
		t.Fatalf("rejected final valid cross-contour point index 3: %v", err)
	}
	wantTail := [][]GlyphPoint{
		{{55, 0, true}, {60, 0, true}},
		{{105, 0, true}, {110, 0, true}},
	}
	if len(lastPointOutline.Contours) != 4 {
		t.Fatalf("last-point attachment produced %d contours; want 4", len(lastPointOutline.Contours))
	}
	for i := range wantTail {
		got := lastPointOutline.Contours[i+2]
		if len(got) != len(wantTail[i]) || got[0] != wantTail[i][0] || got[1] != wantTail[i][1] {
			t.Fatalf("last-point attached contour %d=%+v; want %+v", i+2, got, wantTail[i])
		}
	}
	binary.BigEndian.PutUint16(font.data[parentArg:], 2)
	binary.BigEndian.PutUint16(font.data[childArg:], 2)

	for _, tc := range []struct {
		name   string
		offset int
	}{
		{name: "parent", offset: secondComponent + 4},
		{name: "child", offset: secondComponent + 6},
	} {
		t.Run(tc.name+"_point_index_out_of_range", func(t *testing.T) {
			binary.BigEndian.PutUint16(font.data[tc.offset:], 4)
			if _, err := font.GlyphOutline(2); err == nil {
				t.Fatalf("accepted out-of-range %s point index 4", tc.name)
			}
			binary.BigEndian.PutUint16(font.data[tc.offset:], 2)
		})
	}
}


func TestCompositeGlyphInstructionPayload(t *testing.T) {
 makeFont := func(instructions []byte) *FontContainer {
  head:=make([]byte,54)
  binary.BigEndian.PutUint16(head[18:],1000)
  binary.BigEndian.PutUint16(head[50:],1) // long loca
  hhea:=make([]byte,10)
  maxp:=make([]byte,6)
  binary.BigEndian.PutUint16(maxp[4:],2)
  simple:=make([]byte,17)
  binary.BigEndian.PutUint16(simple,1)
  binary.BigEndian.PutUint16(simple[10:],1)
  simple[14],simple[15],simple[16]=0x31,0x33,10
  // Final component: word-sized XY arguments and WE_HAVE_INSTRUCTIONS.
  composite:=make([]byte,10+8+2+len(instructions))
  binary.BigEndian.PutUint16(composite,0xffff)
  binary.BigEndian.PutUint16(composite[10:],0x0103)
  binary.BigEndian.PutUint16(composite[12:],0)
  binary.BigEndian.PutUint16(composite[14:],0)
  binary.BigEndian.PutUint16(composite[16:],0)
  binary.BigEndian.PutUint16(composite[18:],uint16(len(instructions)))
  copy(composite[20:],instructions)
  if len(composite)%2!=0 { composite=append(composite,0) }
  glyf:=append(append([]byte(nil),simple...),composite...)
  loca:=make([]byte,12)
  binary.BigEndian.PutUint32(loca[4:],uint32(len(simple)))
  binary.BigEndian.PutUint32(loca[8:],uint32(len(glyf)))
  tables:=[]struct{tag string;data []byte}{{"head",head},{"hhea",hhea},{"maxp",maxp},{"loca",loca},{"glyf",glyf}}
  data:=make([]byte,12+16*len(tables))
  copy(data,"OTTO")
  binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
  for i,table:=range tables {
   offset:=len(data)
   data=append(data,table.data...)
   entry:=data[12+16*i:]
   copy(entry,table.tag)
   binary.BigEndian.PutUint32(entry[8:],uint32(offset))
   binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
  }
  font,err:=ParseFontContainer(data)
  if err!=nil {t.Fatalf("parse instruction fixture: %v",err)}
  return font
 }
 for _,tc:=range []struct{name string;instructions []byte}{
  {name:"empty instruction program",instructions:nil},
  {name:"non-empty instruction program with alignment padding",instructions:[]byte{0xb0,0x00,0x2f}},
 } {
  t.Run(tc.name,func(t *testing.T){
   outline,err:=makeFont(tc.instructions).GlyphOutline(1)
   if err!=nil {t.Fatalf("decode composite with %s: %v",tc.name,err)}
   if len(outline.Contours)!=1||len(outline.Contours[0])!=2||
    outline.Contours[0][0]!=(GlyphPoint{0,0,true})||
    outline.Contours[0][1]!=(GlyphPoint{10,0,true}) {
    t.Fatalf("outline with %s = %+v; want unchanged two-point contour",tc.name,outline.Contours)
   }
  })
 }
}


// FuzzFontContainerGlyphOutline ensures malformed SFNT and glyf data never
// panic during parsing or bounded outline extraction.
func FuzzFontContainerGlyphOutline(f *testing.F) {
	buildSeed := func(format4, glyphArray, glyphArrayDelta, glyphArraySpan, format12NonBMP, format12MaxScalar, pointAttachment bool) []byte {
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1) // long loca
		hhea := make([]byte, 10)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 2)

		// Glyph zero is a two-point simple contour. Glyph one is a composite
		// that references glyph zero with a zero XY translation.
		simple := make([]byte, 17)
		binary.BigEndian.PutUint16(simple, 1)
		binary.BigEndian.PutUint16(simple[10:], 1)
		simple[14], simple[15], simple[16] = 0x31, 0x33, 10
		composite := make([]byte, 18)
		binary.BigEndian.PutUint16(composite, 0xffff)
		binary.BigEndian.PutUint16(composite[10:], 0x0003)
		binary.BigEndian.PutUint16(composite[12:], 0)
		binary.BigEndian.PutUint16(composite[14:], 0)
		binary.BigEndian.PutUint16(composite[16:], 0)
		if pointAttachment {
			// The first component is placed by XY offsets; the second is
			// attached by aligning child point 1 with parent point 0.
			composite = make([]byte, 26)
			binary.BigEndian.PutUint16(composite, 0xffff)
			binary.BigEndian.PutUint16(composite[10:], 0x0023) // words, XY, more components
			binary.BigEndian.PutUint16(composite[12:], 0)
			binary.BigEndian.PutUint16(composite[14:], 0)
			binary.BigEndian.PutUint16(composite[16:], 0)
			binary.BigEndian.PutUint16(composite[18:], 0x0001) // words, point attachment
			binary.BigEndian.PutUint16(composite[20:], 0)
			binary.BigEndian.PutUint16(composite[22:], 0)
			binary.BigEndian.PutUint16(composite[24:], 1)
		}
		glyf := append(append([]byte(nil), simple...), composite...)
		loca := make([]byte, 12)
		binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
		binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))

		// Exercise both supported Unicode cmap formats with a valid mapping.
		var cmap []byte
		if format4 {
			subtableSize := 32
			if glyphArray {
				subtableSize += 2
				if glyphArraySpan {
					subtableSize += 2
				}
			}
			cmap = make([]byte, 4+8+subtableSize)
			binary.BigEndian.PutUint16(cmap[2:], 1)
			binary.BigEndian.PutUint16(cmap[4:], 3)
			binary.BigEndian.PutUint16(cmap[6:], 1)
			binary.BigEndian.PutUint32(cmap[8:], 12)
			sub := cmap[12:]
			binary.BigEndian.PutUint16(sub, 4)
			binary.BigEndian.PutUint16(sub[2:], uint16(subtableSize))
			binary.BigEndian.PutUint16(sub[6:], 4)  // segCountX2
			binary.BigEndian.PutUint16(sub[8:], 4)  // searchRange
			binary.BigEndian.PutUint16(sub[10:], 1) // entrySelector
			// rangeShift is zero.
			endCode := uint16('A')
			if glyphArraySpan {
				endCode = 'B'
			}
			binary.BigEndian.PutUint16(sub[14:], endCode)
			binary.BigEndian.PutUint16(sub[16:], 0xffff)
			// reservedPad at [18:20] is zero.
			binary.BigEndian.PutUint16(sub[20:], 'A')
			binary.BigEndian.PutUint16(sub[22:], 0xffff)
			if glyphArray {
				glyphArrayValue := uint16(1)
				delta := uint16(0)
				if glyphArrayDelta {
					glyphArrayValue = 2
					delta = 0xffff // Wrap glyph 2 back to glyph 1 after lookup.
				}
				binary.BigEndian.PutUint16(sub[24:], delta)
				binary.BigEndian.PutUint16(sub[28:], 4) // Point the first segment at the glyph array.
				binary.BigEndian.PutUint16(sub[32:], glyphArrayValue)
				if glyphArraySpan {
					binary.BigEndian.PutUint16(sub[34:], glyphArrayValue)
				}
			} else {
				binary.BigEndian.PutUint16(sub[24:], 0xffc0) // A maps to glyph 1.
			}
			binary.BigEndian.PutUint16(sub[26:], 1) // sentinel segment
			// The sentinel idRangeOffset remains zero.
		} else {
			cmap = make([]byte, 4+8+28)
			binary.BigEndian.PutUint16(cmap[2:], 1)
			binary.BigEndian.PutUint16(cmap[4:], 3)
			binary.BigEndian.PutUint16(cmap[6:], 10)
			binary.BigEndian.PutUint32(cmap[8:], 12)
			binary.BigEndian.PutUint16(cmap[12:], 12)
			binary.BigEndian.PutUint32(cmap[16:], 28)
			binary.BigEndian.PutUint32(cmap[24:], 1)
			codePoint := uint32('A')
			glyphID := uint32(0)
			if format12NonBMP {
				codePoint = 0x1f600
				glyphID = 1
			}
			if format12MaxScalar {
				codePoint = 0x10ffff
				glyphID = 1
			}
			binary.BigEndian.PutUint32(cmap[28:], codePoint)
			binary.BigEndian.PutUint32(cmap[32:], codePoint)
			binary.BigEndian.PutUint32(cmap[36:], glyphID)
		}
		tables := []struct {
			tag  string
			data []byte
		}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}, {"cmap", cmap}}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		return data
	}
	// Declare the shared valid seed immediately after the builder so every
	// subsequent seed mutation is in scope, independent of seed ordering.
	malformedBase := buildSeed(false, false, false, false, false, false, false)
	f.Add(buildSeed(false, false, false, false, false, false, false))
	trueTypeSeed := buildSeed(false, false, false, false, false, false, false)
	copy(trueTypeSeed, "\x00\x01\x00\x00")
	f.Add(trueTypeSeed)
	f.Add(buildSeed(false, false, false, false, true, false, false))
	f.Add(buildSeed(false, false, false, false, false, true, false))
	f.Add(buildSeed(true, false, false, false, false, false, false))
	f.Add(buildSeed(true, true, false, false, false, false, false))
	f.Add(buildSeed(true, true, true, false, false, false, false))
	f.Add(buildSeed(true, true, false, true, false, false, false))
	f.Add(buildSeed(false, false, false, false, false, false, true))


	// Valid equal-offset loca entries represent empty glyph records. Keep
	// both leading- and trailing-empty cases in the corpus so outline lookup
	// exercises zero-length glyph slices without confusing them with corrupt
	// descending or out-of-range offsets.
	leadingEmptyGlyph := append([]byte(nil), malformedBase...)
	var leadingLocaOffset int
	for i := 0; i < 6; i++ {
		entry := leadingEmptyGlyph[12+16*i : 12+16*(i+1)]
		switch string(entry[:4]) {
		case "glyf":
			binary.BigEndian.PutUint32(entry[12:], 17)
		case "loca":
			leadingLocaOffset = int(binary.BigEndian.Uint32(entry[8:]))
		}
	}
	if leadingLocaOffset >= 0 {
		binary.BigEndian.PutUint32(leadingEmptyGlyph[leadingLocaOffset+4:], 0)
		binary.BigEndian.PutUint32(leadingEmptyGlyph[leadingLocaOffset+8:], 17)
		f.Add(leadingEmptyGlyph)
	}

	trailingEmptyGlyph := append([]byte(nil), malformedBase...)
	var trailingLocaOffset int
	for i := 0; i < 6; i++ {
		entry := trailingEmptyGlyph[12+16*i : 12+16*(i+1)]
		switch string(entry[:4]) {
		case "glyf":
			binary.BigEndian.PutUint32(entry[12:], 17)
		case "loca":
			trailingLocaOffset = int(binary.BigEndian.Uint32(entry[8:]))
		}
	}
	if trailingLocaOffset >= 0 {
		binary.BigEndian.PutUint32(trailingEmptyGlyph[trailingLocaOffset+8:], 17)
		f.Add(trailingEmptyGlyph)
	}

	// Truncate the final byte of a word-argument composite component while
	// keeping the SFNT directory and long-loca offsets internally consistent.
	truncatedComposite := buildSeed(false, false, false, false, false, false, false)
	var locaOffset int
	for i := 0; i < 6; i++ {
		entry := truncatedComposite[12+16*i : 12+16*(i+1)]
		switch string(entry[:4]) {
		case "glyf":
			binary.BigEndian.PutUint32(entry[12:], 34) // 17-byte simple + 17-byte truncated composite
		case "loca":
			locaOffset = int(binary.BigEndian.Uint32(entry[8:]))
		}
	}
	binary.BigEndian.PutUint32(truncatedComposite[locaOffset+8:], 34)
	f.Add(truncatedComposite)

	// Keep malformed container-layout cases in the seed corpus as well as
	// relying on mutations to discover directory and table-boundary failures.

	// Composite component flags contain reserved bits that must not be
	// silently accepted, and WE_HAVE_INSTRUCTIONS is only valid on the
	// final component. Keep these malformed records structurally in-bounds.
	for _, flags := range []uint16{
		0x0013, // Reserved component flag bit 4.
		0x2013, // Reserved component flag bit 13.
		0x4013, // Reserved component flag bit 14.
		0x8013, // Reserved component flag bit 15.
		0x0123, // MORE_COMPONENTS and WE_HAVE_INSTRUCTIONS together.
		0x0801, // Scaled component offset with point-attachment arguments.
		0x1001, // Unscaled component offset with point-attachment arguments.
		0x0005, // Grid rounding with point-attachment arguments.
	} {
		malformedFlags := append([]byte(nil), malformedBase...)
		var glyfOffset int
		for i := 0; i < 6; i++ {
			entry := malformedFlags[12+16*i : 12+16*(i+1)]
			if string(entry[:4]) == "glyf" {
				glyfOffset = int(binary.BigEndian.Uint32(entry[8:]))
				break
			}
		}
		binary.BigEndian.PutUint16(malformedFlags[glyfOffset+17+10:], flags)
		f.Add(malformedFlags)
	}
	// Format-4 glyph-array offsets are relative to their own idRangeOffset
	// word. Keep the subtable and table directory valid while corrupting the
	// offset alignment, its reachable range, and the mapped glyph ID.
	format4GlyphArray := buildSeed(true, true, false, false, false, false, false)
	var format4CmapOffset int
	for i := 0; i < 6; i++ {
		entry := format4GlyphArray[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "cmap" {
			format4CmapOffset = int(binary.BigEndian.Uint32(entry[8:]))
			break
		}
	}
	format4SubtableOffset := format4CmapOffset + int(binary.BigEndian.Uint32(format4GlyphArray[format4CmapOffset+8:]))
	for _, rangeOffset := range []uint16{
		3,     // Odd idRangeOffset is invalid.
		0xfffe, // Even offset points outside the glyph array.
	} {
		malformedRange := append([]byte(nil), format4GlyphArray...)
		binary.BigEndian.PutUint16(malformedRange[format4SubtableOffset+28:], rangeOffset)
		f.Add(malformedRange)
	}
	invalidFormat4Glyph := append([]byte(nil), format4GlyphArray...)
	binary.BigEndian.PutUint16(invalidFormat4Glyph[format4SubtableOffset+32:], 0xffff)
	f.Add(invalidFormat4Glyph)

	// Format-12 groups must be ordered, stay within Unicode scalar values,
	// and map entirely to existing glyph IDs. Mutate one invariant per seed.
	format12Base := buildSeed(false, false, false, false, false, false, false)
	var format12CmapOffset int
	for i := 0; i < 6; i++ {
		entry := format12Base[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "cmap" {
			format12CmapOffset = int(binary.BigEndian.Uint32(entry[8:]))
			break
		}
	}
	format12SubtableOffset := format12CmapOffset + int(binary.BigEndian.Uint32(format12Base[format12CmapOffset+8:]))
	for _, mutate := range []func([]byte){
		func(seed []byte) { binary.BigEndian.PutUint32(seed[format12SubtableOffset+16:], 0x42) }, // start > end
		func(seed []byte) { binary.BigEndian.PutUint32(seed[format12SubtableOffset+20:], 0x110000) }, // beyond Unicode
		func(seed []byte) { binary.BigEndian.PutUint32(seed[format12SubtableOffset+24:], 2) }, // glyph outside maxp
		func(seed []byte) { binary.BigEndian.PutUint32(seed[format12SubtableOffset+8:], 1) }, // nonzero language
	} {
		malformedGroup := append([]byte(nil), format12Base...)
		mutate(malformedGroup)
		f.Add(malformedGroup)
	}

	// Format-12 ranges may not intersect the UTF-16 surrogate block, and
	// the final glyph ID of a multi-code-point group must remain in maxp.
	surrogateFormat12 := append([]byte(nil), format12Base...)
	binary.BigEndian.PutUint32(surrogateFormat12[format12SubtableOffset+16:], 0xd7ff)
	binary.BigEndian.PutUint32(surrogateFormat12[format12SubtableOffset+20:], 0xe000)
	f.Add(surrogateFormat12)

	format12GlyphSpan := append([]byte(nil), format12Base...)
	binary.BigEndian.PutUint32(format12GlyphSpan[format12SubtableOffset+20:], uint32('B'))
	binary.BigEndian.PutUint32(format12GlyphSpan[format12SubtableOffset+24:], 1)
	f.Add(format12GlyphSpan)

	// Encoding-record offsets must begin after the complete cmap directory
	// and leave room for a format word. Exercise directory aliasing, a
	// truncated format header, and an offset beyond the cmap table.
	format12CmapLength := 0
	for i := 0; i < 6; i++ {
		entry := format12Base[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "cmap" {
			format12CmapLength = int(binary.BigEndian.Uint32(entry[12:]))
			break
		}
	}
	for _, offset := range []uint32{
		0, // Points into the cmap header/encoding directory.
		uint32(format12CmapLength - 1), // Leaves no complete format word.
		0xffffffff, // Outside the cmap table.
	} {
		badCmapOffset := append([]byte(nil), format12Base...)
		binary.BigEndian.PutUint32(badCmapOffset[format12CmapOffset+8:], offset)
		f.Add(badCmapOffset)
	}

	// Build a two-record cmap directory while preserving the complete
	// Format-12 subtable. Records share the same valid subtable offset; only
	// their ordering/identity is malformed in these two cases.
	makeTwoCmapRecords := func(firstPlatform, firstEncoding, secondPlatform, secondEncoding uint16) []byte {
		cmapTableOffset := format12CmapOffset
		oldLength := format12CmapLength
		seed := make([]byte, len(format12Base)+8)
		copy(seed, format12Base[:cmapTableOffset+12])
		copy(seed[cmapTableOffset+20:], format12Base[cmapTableOffset+12:])
		binary.BigEndian.PutUint16(seed[cmapTableOffset+2:], 2)
		binary.BigEndian.PutUint16(seed[cmapTableOffset+4:], firstPlatform)
		binary.BigEndian.PutUint16(seed[cmapTableOffset+6:], firstEncoding)
		binary.BigEndian.PutUint32(seed[cmapTableOffset+8:], 20)
		binary.BigEndian.PutUint16(seed[cmapTableOffset+12:], secondPlatform)
		binary.BigEndian.PutUint16(seed[cmapTableOffset+14:], secondEncoding)
		binary.BigEndian.PutUint32(seed[cmapTableOffset+16:], 20)
		for i := 0; i < 6; i++ {
			entry := seed[12+16*i : 12+16*(i+1)]
			if string(entry[:4]) == "cmap" {
				binary.BigEndian.PutUint32(entry[12:], uint32(oldLength+8))
				break
			}
		}
		return seed
	}
	f.Add(makeTwoCmapRecords(3, 10, 0, 4)) // Platform/encoding records are out of order.
	f.Add(makeTwoCmapRecords(3, 10, 3, 10)) // Duplicate platform/encoding pair.

	truncatedDirectory := append([]byte(nil), malformedBase[:12+16*5-1]...)
	f.Add(truncatedDirectory)

	invalidGlyfOffset := append([]byte(nil), malformedBase...)
	for i := 0; i < 6; i++ {
		entry := invalidGlyfOffset[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "glyf" {
			binary.BigEndian.PutUint32(entry[8:], ^uint32(0))
			break
		}
	}
	f.Add(invalidGlyfOffset)

	invalidCmapLength := append([]byte(nil), malformedBase...)
	for i := 0; i < 6; i++ {
		entry := invalidCmapLength[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "cmap" {
			binary.BigEndian.PutUint32(entry[12:], ^uint32(0))
			break
		}
	}
	f.Add(invalidCmapLength)

	// A 32-bit offset-plus-length calculation would wrap this table range
	// back into the beginning of the file. The parser must validate the sum
	// in a wider integer domain before constructing any slice.
	wrappedTableRange := append([]byte(nil), malformedBase...)
	for i := 0; i < 6; i++ {
		entry := wrappedTableRange[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "glyf" {
			binary.BigEndian.PutUint32(entry[8:12], ^uint32(0)-15)
			binary.BigEndian.PutUint32(entry[12:16], 32)
			break
		}
	}
	f.Add(wrappedTableRange)

	// Exercise directory invariants that are easy to miss when mutating
	// otherwise-valid table payloads: partial table overlap and duplicate tags.
	partialTableOverlap := append([]byte(nil), malformedBase...)
	var glyfOffset, cmapOffset uint32
	var cmapEntry []byte
	for i := 0; i < 6; i++ {
		entry := partialTableOverlap[12+16*i : 12+16*(i+1)]
		switch string(entry[:4]) {
		case "glyf":
			glyfOffset = binary.BigEndian.Uint32(entry[8:12])
		case "cmap":
			cmapOffset = binary.BigEndian.Uint32(entry[8:12])
			cmapEntry = entry
		}
	}
	if cmapEntry != nil && glyfOffset < cmapOffset {
		binary.BigEndian.PutUint32(cmapEntry[8:12], glyfOffset+1)
		f.Add(partialTableOverlap)

	// A shared table payload is accepted only when both non-empty ranges
	// match exactly; equal starts with different ends are still an overlap.
	sharedTableRange := append([]byte(nil), malformedBase...)
	var headOffset, headLength uint32
	for i := 0; i < 6; i++ {
		entry := sharedTableRange[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "head" {
			headOffset = binary.BigEndian.Uint32(entry[8:12])
			headLength = binary.BigEndian.Uint32(entry[12:16])
		}
		if string(entry[:4]) == "hhea" {
			binary.BigEndian.PutUint32(entry[8:12], headOffset)
			binary.BigEndian.PutUint32(entry[12:16], headLength)
		}
	}
	f.Add(sharedTableRange)

	sameStartDifferentEnd := append([]byte(nil), malformedBase...)
	var sameStartOffset uint32
	for i := 0; i < 6; i++ {
		entry := sameStartDifferentEnd[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "head" {
			sameStartOffset = binary.BigEndian.Uint32(entry[8:12])
		}
		if string(entry[:4]) == "hhea" {
			binary.BigEndian.PutUint32(entry[8:12], sameStartOffset)
		}
	}
	f.Add(sameStartDifferentEnd)
	}

	// A directory count larger than the available records must be rejected
	// before any table-entry slice is formed.
	oversizedDirectoryCount := append([]byte(nil), malformedBase...)
	binary.BigEndian.PutUint16(oversizedDirectoryCount[4:6], 0xffff)
	f.Add(oversizedDirectoryCount)

	zeroTableDirectory := append([]byte(nil), malformedBase...)
	binary.BigEndian.PutUint16(zeroTableDirectory[4:6], 0)
	f.Add(zeroTableDirectory)

	duplicateTableTag := append([]byte(nil), malformedBase...)
	for i := 0; i < 6; i++ {
		entry := duplicateTableTag[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "cmap" {
			copy(entry[:4], "glyf")
			break
		}
	}
	f.Add(duplicateTableTag)

	// Zero-length tables still need a directory-external, in-bounds offset.
	makeEmptyTableSeed := func(offset uint32) []byte {
		data := make([]byte, 28)
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:6], 1)
		copy(data[12:16], "name")
		binary.BigEndian.PutUint32(data[20:24], offset)
		return data
	}
	f.Add(makeEmptyTableSeed(27)) // Points into the directory.
	f.Add(makeEmptyTableSeed(29)) // One byte beyond the input.

	// A zero-length table is valid when its offset is exactly at EOF. Use a
	// non-standard tag to exercise directory-wide ownership checks for tables
	// that are not interpreted by the font accessors.
	emptyTableAtEOF := makeEmptyTableSeed(28)
	copy(emptyTableAtEOF[12:16], "ZZZZ")
	f.Add(emptyTableAtEOF)

	// A non-empty custom table ending exactly at EOF is valid too; this
	// distinguishes an inclusive end boundary from a one-byte overrun.
	nonEmptyTableAtEOF := make([]byte, 29)
	copy(nonEmptyTableAtEOF, "OTTO")
	binary.BigEndian.PutUint16(nonEmptyTableAtEOF[4:6], 1)
	copy(nonEmptyTableAtEOF[12:16], "DATA")
	binary.BigEndian.PutUint32(nonEmptyTableAtEOF[20:24], 28)
	binary.BigEndian.PutUint32(nonEmptyTableAtEOF[24:28], 1)
	nonEmptyTableAtEOF[28] = 0xa5
	f.Add(nonEmptyTableAtEOF)

	// The same table with a two-byte length overruns EOF by one byte and
	// must be rejected, even though its first byte is present.
	nonEmptyTablePastEOF := append([]byte(nil), nonEmptyTableAtEOF...)
	binary.BigEndian.PutUint32(nonEmptyTablePastEOF[24:28], 2)
	f.Add(nonEmptyTablePastEOF)

	// Two non-empty table ranges that meet exactly at a boundary are
	// adjacent, not overlapping, and must both be accepted.
	adjacentTableRanges := make([]byte, 46)
	copy(adjacentTableRanges, "OTTO")
	binary.BigEndian.PutUint16(adjacentTableRanges[4:6], 2)
	copy(adjacentTableRanges[12:16], "AAAA")
	binary.BigEndian.PutUint32(adjacentTableRanges[20:24], 44)
	binary.BigEndian.PutUint32(adjacentTableRanges[24:28], 1)
	copy(adjacentTableRanges[28:32], "BBBB")
	binary.BigEndian.PutUint32(adjacentTableRanges[36:40], 45)
	binary.BigEndian.PutUint32(adjacentTableRanges[40:44], 1)
	adjacentTableRanges[44] = 0x11
	adjacentTableRanges[45] = 0x22
	f.Add(adjacentTableRanges)

	// Moving the second table back by one byte creates a one-byte overlap;
	// this must be rejected rather than treated as adjacent.
	oneByteOverlappingRanges := append([]byte(nil), adjacentTableRanges...)
	binary.BigEndian.PutUint32(oneByteOverlappingRanges[36:40], 45)
	binary.BigEndian.PutUint32(oneByteOverlappingRanges[24:28], 2)
	f.Add(oneByteOverlappingRanges)

	// Exercise the parser's maximum accepted directory size with unique,
	// zero-length custom tables whose offsets all point exactly at EOF.
	const maxDirectoryTables = 4096
	maxDirectoryEnd := 12 + 16*maxDirectoryTables
	maxDirectoryCountSeed := make([]byte, maxDirectoryEnd)
	copy(maxDirectoryCountSeed, "OTTO")
	binary.BigEndian.PutUint16(maxDirectoryCountSeed[4:6], maxDirectoryTables)
	for i := 0; i < maxDirectoryTables; i++ {
		entry := maxDirectoryCountSeed[12+16*i : 12+16*(i+1)]
		binary.BigEndian.PutUint32(entry[:4], uint32(i))
		binary.BigEndian.PutUint32(entry[8:12], uint32(maxDirectoryEnd))
	}
	f.Add(maxDirectoryCountSeed)

	// The immediately larger directory must be rejected even though all
	// 4097 records are physically present and individually well-formed.
	const overLimitDirectoryTables = maxDirectoryTables + 1
	overLimitDirectoryEnd := 12 + 16*overLimitDirectoryTables
	overLimitDirectorySeed := make([]byte, overLimitDirectoryEnd)
	copy(overLimitDirectorySeed, "OTTO")
	binary.BigEndian.PutUint16(overLimitDirectorySeed[4:6], overLimitDirectoryTables)
	for i := 0; i < overLimitDirectoryTables; i++ {
		entry := overLimitDirectorySeed[12+16*i : 12+16*(i+1)]
		binary.BigEndian.PutUint32(entry[:4], uint32(i))
		binary.BigEndian.PutUint32(entry[8:12], uint32(overLimitDirectoryEnd))
	}
	f.Add(overLimitDirectorySeed)

	// Keep glyph-location index corruption in the seed corpus. These inputs
	// remain valid SFNT containers so the outline accessors, rather than the
	// directory parser, must reject malformed loca metadata.
	locaDirectoryOffset, headDirectoryOffset := -1, -1
	for i := 0; i < 6; i++ {
		entry := malformedBase[12+16*i : 12+16*(i+1)]
		switch string(entry[:4]) {
		case "loca":
			locaDirectoryOffset = 12 + 16*i
		case "head":
			headDirectoryOffset = 12 + 16*i
		}
	}
	if locaDirectoryOffset >= 0 && headDirectoryOffset >= 0 {
		locaTableOffset := int(binary.BigEndian.Uint32(malformedBase[locaDirectoryOffset+8:]))
		shortLoca := append([]byte(nil), malformedBase...)
		binary.BigEndian.PutUint32(shortLoca[locaDirectoryOffset+12:], 11)
		f.Add(shortLoca)

		descendingLoca := append([]byte(nil), malformedBase...)
		binary.BigEndian.PutUint32(descendingLoca[locaTableOffset+8:], 16)
		f.Add(descendingLoca)

		outOfBoundsLoca := append([]byte(nil), malformedBase...)
		binary.BigEndian.PutUint32(outOfBoundsLoca[locaTableOffset+8:], 36)
		f.Add(outOfBoundsLoca)

		unsupportedLocaFormat := append([]byte(nil), malformedBase...)
		headTableOffset := int(binary.BigEndian.Uint32(unsupportedLocaFormat[headDirectoryOffset+8:]))
		binary.BigEndian.PutUint16(unsupportedLocaFormat[headTableOffset+50:], 2)
		f.Add(unsupportedLocaFormat)
	}

	f.Add([]byte("OTTO"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		// Keep fuzz inputs bounded so parser behavior, not test harness memory
		// pressure, determines the result.
		if len(data) > 1<<20 {
			t.Skip()
		}
		font, err := ParseFontContainer(data)
		if err != nil {
			return
		}

		// A parsed font owns its input, and Table returns an independent copy.
		// Cover every directory entry, not only the tables used by outline
		// decoding: ParseFontContainer accepts arbitrary unique SFNT tags.
		tableCount := int(binary.BigEndian.Uint16(data[4:6]))
		tableSnapshots := make(map[string]string, tableCount)
		for i := 0; i < tableCount; i++ {
			entry := data[12+i*16 : 12+(i+1)*16]
			tag := string(entry[:4])
			table, ok := font.Table(tag)
			if !ok {
				t.Fatalf("parsed table %q is missing", tag)
			}
			tableSnapshots[tag] = string(table)
		}
		for i := range data {
			data[i] ^= 0xff
		}
		for tag, want := range tableSnapshots {
			table, ok := font.Table(tag)
			if !ok || string(table) != want {
				t.Fatalf("table %q changed after caller input mutation", tag)
			}
			if len(table) > 0 {
				table[0] ^= 0xff
				again, ok := font.Table(tag)
				if !ok || string(again) != want {
					t.Fatalf("table %q exposes mutable internal storage", tag)
				}
			}
		}

		// The valid seed contains both a simple and a composite glyph. Glyph
		// two is deliberately outside its two-glyph maxp range.
		_, _ = font.Metrics()
		_, _ = font.GlyphIndex('A')
		_, _ = font.GlyphIndex('B')
		_, _ = font.GlyphIndex(0x1f600)
		_, _ = font.GlyphIndex(0x10ffff)
		_, _ = font.Kerning(0, 1)
		_, _ = font.SimpleGlyphOutline(0)
		_, _ = font.GlyphOutline(0)
		_, _ = font.GlyphOutline(1)
		_, _ = font.GlyphOutline(2)
	})
}

// TestGlyphIndexPrefersFormat12OverFormat4 verifies that a supported
// Format-12 subtable wins over Format 4 when both are present in one cmap.
// The two formats intentionally map the same character to different glyphs.
func TestGlyphIndexPrefersFormat12OverFormat4(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)

	cmap := make([]byte, 4+2*8+32+28)
	binary.BigEndian.PutUint16(cmap[2:], 2)
	// Keep records in the parser's required lexicographic order.
	binary.BigEndian.PutUint16(cmap[4:], 3)
	binary.BigEndian.PutUint16(cmap[6:], 1)
	binary.BigEndian.PutUint32(cmap[8:], 20)
	binary.BigEndian.PutUint16(cmap[12:], 3)
	binary.BigEndian.PutUint16(cmap[14:], 10)
	binary.BigEndian.PutUint32(cmap[16:], 52)

	// Format 4 maps 'A' to glyph 1 using idDelta.
	format4 := cmap[20:52]
	binary.BigEndian.PutUint16(format4, 4)
	binary.BigEndian.PutUint16(format4[2:], 32)
	binary.BigEndian.PutUint16(format4[6:], 4) // segCountX2
	binary.BigEndian.PutUint16(format4[8:], 4) // searchRange
	binary.BigEndian.PutUint16(format4[10:], 1)
	binary.BigEndian.PutUint16(format4[14:], 'A')
	binary.BigEndian.PutUint16(format4[16:], 0xffff)
	binary.BigEndian.PutUint16(format4[20:], 'A')
	binary.BigEndian.PutUint16(format4[22:], 0xffff)
	binary.BigEndian.PutUint16(format4[24:], 0xffc0) // 'A' - 64 = glyph 1
	binary.BigEndian.PutUint16(format4[26:], 1)      // sentinel delta

	// Format 12 maps 'A' to glyph 0; this must be selected over Format 4.
	format12 := cmap[52:]
	binary.BigEndian.PutUint16(format12, 12)
	binary.BigEndian.PutUint32(format12[4:], 28)
	binary.BigEndian.PutUint32(format12[12:], 1)
	binary.BigEndian.PutUint32(format12[16:], 'A')
	binary.BigEndian.PutUint32(format12[20:], 'A')
	binary.BigEndian.PutUint32(format12[24:], 0)

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head},
		{"hhea", hhea},
		{"maxp", maxp},
		{"cmap", cmap},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}

	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse font with both cmap formats: %v", err)
	}
	got, err := font.GlyphIndex('A')
	if err != nil {
		t.Fatalf("GlyphIndex('A'): %v", err)
	}
	if got != 0 {
		t.Fatalf("GlyphIndex('A') = %d; want Format-12 glyph 0 rather than Format-4 glyph 1", got)
	}

	// Distinct encoding records may legally share one subtable offset. Point
	// the Format-12 record at the Format-4 subtable and ensure the alias itself
	// is accepted rather than treated as a zero-length subtable.
	sharedOffsetData := append([]byte(nil), data...)
	var cmapOffset int
	for i := 0; i < len(tables); i++ {
		entry := sharedOffsetData[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "cmap" {
			cmapOffset = int(binary.BigEndian.Uint32(entry[8:12]))
			break
		}
	}
	binary.BigEndian.PutUint32(sharedOffsetData[cmapOffset+16:], 20)
	sharedFont, err := ParseFontContainer(sharedOffsetData)
	if err != nil {
		t.Fatalf("parse font with shared cmap subtable offset: %v", err)
	}
	sharedGlyph, err := sharedFont.GlyphIndex('A')
	if err != nil {
		t.Fatalf("GlyphIndex('A') with shared cmap subtable offset: %v", err)
	}
	if sharedGlyph != 1 {
		t.Fatalf("GlyphIndex('A') with shared cmap subtable offset = %d; want Format-4 glyph 1", sharedGlyph)
	}

	// An unsupported Unicode subtable format must not displace a supported
	// Format-4 mapping from another encoding record.
	unsupportedFormatData := append([]byte(nil), data...)
	for i := 0; i < len(tables); i++ {
		entry := unsupportedFormatData[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "cmap" {
			cmapOffset := int(binary.BigEndian.Uint32(entry[8:12]))
			binary.BigEndian.PutUint16(unsupportedFormatData[cmapOffset+52:], 14)
			break
		}
	}
	unsupportedFont, err := ParseFontContainer(unsupportedFormatData)
	if err != nil {
		t.Fatalf("parse font with unsupported Unicode cmap format: %v", err)
	}
	unsupportedGlyph, err := unsupportedFont.GlyphIndex('A')
	if err != nil {
		t.Fatalf("GlyphIndex('A') with unsupported Unicode cmap format: %v", err)
	}
	if unsupportedGlyph != 1 {
		t.Fatalf("GlyphIndex('A') with unsupported Unicode cmap format = %d; want supported Format-4 glyph 1", unsupportedGlyph)
	}

	// A valid nonzero idRangeOffset is measured from its own word in the
	// idRangeOffset array. The referenced glyph ID is then adjusted by
	// idDelta; here raw glyph 2 plus delta -1 must produce glyph 1.
	rangeOffsetData := append([]byte(nil), data...)
	var rangeCmapOffset, rangeCmapLengthField int
	for i := 0; i < len(tables); i++ {
		entry := rangeOffsetData[12+16*i : 12+16*(i+1)]
		if string(entry[:4]) == "cmap" {
			rangeCmapOffset = int(binary.BigEndian.Uint32(entry[8:12]))
			rangeCmapLengthField = 12 + 16*i + 12
			break
		}
	}
	oldCmap := rangeOffsetData[rangeCmapOffset : rangeCmapOffset+len(cmap)]
	expandedCmap := make([]byte, len(oldCmap)+2)
	copy(expandedCmap, oldCmap[:52])
	copy(expandedCmap[54:], oldCmap[52:])
	binary.BigEndian.PutUint32(expandedCmap[16:], 54)
	binary.BigEndian.PutUint16(expandedCmap[22:], 34) // Format-4 length.
	binary.BigEndian.PutUint16(expandedCmap[44:], 0xffff) // 'A' idDelta (-1).
	binary.BigEndian.PutUint16(expandedCmap[46:], 1) // Sentinel idDelta.
	binary.BigEndian.PutUint16(expandedCmap[48:], 4) // Offset from this idRangeOffset word to glyphIdArray.
	binary.BigEndian.PutUint16(expandedCmap[52:], 2) // Raw glyph ID in glyphIdArray.
	// Isolate this lookup to a one-record cmap. The earlier assertions
	// already cover Format-12 precedence and fallback selection; keeping
	// this fixture to a single Format-4 record prevents unrelated records
	// from masking the idRangeOffset path under test.
	isolatedCmap := make([]byte, 4+8+34)
	binary.BigEndian.PutUint16(isolatedCmap[2:], 1)
	binary.BigEndian.PutUint16(isolatedCmap[4:], 3)
	binary.BigEndian.PutUint16(isolatedCmap[6:], 1)
	binary.BigEndian.PutUint32(isolatedCmap[8:], 12)
	copy(isolatedCmap[12:], expandedCmap[20:54])
	rangeOffsetData = append(rangeOffsetData[:rangeCmapOffset], append(isolatedCmap, rangeOffsetData[rangeCmapOffset+len(cmap):]...)...)
	binary.BigEndian.PutUint32(rangeOffsetData[rangeCmapLengthField:], uint32(len(isolatedCmap)))
	rangeOffsetFont, err := ParseFontContainer(rangeOffsetData)
	if err != nil {
		t.Fatalf("parse font with valid Format-4 idRangeOffset: %v", err)
	}
	rangeOffsetGlyph, err := rangeOffsetFont.GlyphIndex('A')
	if err != nil {
		t.Fatalf("GlyphIndex('A') with valid Format-4 idRangeOffset: %v", err)
	}
	if rangeOffsetGlyph != 1 {
		t.Fatalf("GlyphIndex('A') with valid Format-4 idRangeOffset = %d; want glyph 1", rangeOffsetGlyph)
	}

	// A zero glyphIdArray entry maps to glyph zero directly; idDelta must
	// not be applied to that sentinel value. Mutate the local Format-4
	// subtable before rebuilding the isolated cmap, avoiding stale absolute
	// file offsets after the cmap table has been resized.
	zeroArrayCmap := append([]byte(nil), expandedCmap...)
	binary.BigEndian.PutUint16(zeroArrayCmap[52:], 0)
	zeroIsolatedCmap := make([]byte, len(isolatedCmap))
	copy(zeroIsolatedCmap, isolatedCmap)
	copy(zeroIsolatedCmap[12:], zeroArrayCmap[20:54])
	zeroArrayData := append([]byte(nil), data...)
	zeroArrayData = append(zeroArrayData[:rangeCmapOffset], append(zeroIsolatedCmap, data[rangeCmapOffset+len(cmap):]...)...)
	binary.BigEndian.PutUint32(zeroArrayData[rangeCmapLengthField:], uint32(len(zeroIsolatedCmap)))
	zeroArrayFont, err := ParseFontContainer(zeroArrayData)
	if err != nil {
		t.Fatalf("parse font with zero Format-4 glyph-array entry: %v", err)
	}
	zeroArrayGlyph, err := zeroArrayFont.GlyphIndex('A')
	if err != nil {
		t.Fatalf("GlyphIndex('A') with zero Format-4 glyph-array entry: %v", err)
	}
	if zeroArrayGlyph != 0 {
		t.Fatalf("GlyphIndex('A') with zero Format-4 glyph-array entry = %d; want glyph 0", zeroArrayGlyph)
	}
}


// FuzzFontGlyphIndexCmap exercises the Unicode cmap directory and supported
// Format-4/Format-12 decoders independently of the rest of the font tables.
// Every accepted mapping must remain inside maxp.numGlyphs; malformed input
// may return an error but must never panic.
func FuzzFontGlyphIndexCmap(f *testing.F) {
	makeFont := func(cmap []byte) []byte {
		head := make([]byte, 20)
		binary.BigEndian.PutUint16(head[18:], 1000)
		hhea := make([]byte, 10)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 4)
		tables := []struct {
			tag  string
			data []byte
		}{
			{"head", head},
			{"hhea", hhea},
			{"maxp", maxp},
			{"cmap", cmap},
		}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(len(data)))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
			data = append(data, table.data...)
		}
		return data
	}

	format4 := make([]byte, 12+34)
	binary.BigEndian.PutUint16(format4[2:], 1)
	binary.BigEndian.PutUint16(format4[4:], 3)
	binary.BigEndian.PutUint16(format4[6:], 1)
	binary.BigEndian.PutUint32(format4[8:], 12)
	sub4 := format4[12:]
	binary.BigEndian.PutUint16(sub4, 4)
	binary.BigEndian.PutUint16(sub4[2:], 34)
	binary.BigEndian.PutUint16(sub4[6:], 4)
	binary.BigEndian.PutUint16(sub4[8:], 4)
	binary.BigEndian.PutUint16(sub4[10:], 1)
	binary.BigEndian.PutUint16(sub4[14:], 'A')
	binary.BigEndian.PutUint16(sub4[16:], 0xffff)
	binary.BigEndian.PutUint16(sub4[20:], 'A')
	binary.BigEndian.PutUint16(sub4[22:], 0xffff)
	binary.BigEndian.PutUint16(sub4[24:], 0xffff) // idDelta -1
	binary.BigEndian.PutUint16(sub4[26:], 1)      // sentinel idDelta
	binary.BigEndian.PutUint16(sub4[28:], 4)      // relative to this idRangeOffset word
	binary.BigEndian.PutUint16(sub4[32:], 2)      // raw glyph 2 -> glyph 1

	format12 := make([]byte, 12+28)
	binary.BigEndian.PutUint16(format12[2:], 1)
	binary.BigEndian.PutUint16(format12[4:], 3)
	binary.BigEndian.PutUint16(format12[6:], 10)
	binary.BigEndian.PutUint32(format12[8:], 12)
	sub12 := format12[12:]
	binary.BigEndian.PutUint16(sub12, 12)
	binary.BigEndian.PutUint32(sub12[4:], 28)
	binary.BigEndian.PutUint32(sub12[12:], 1)
	binary.BigEndian.PutUint32(sub12[16:], 0x1f600)
	binary.BigEndian.PutUint32(sub12[20:], 0x1f600)
	binary.BigEndian.PutUint32(sub12[24:], 1)

	// Pair cmap mutations with arbitrary scalar values so the fuzzer explores
	// lookup boundaries as well as directory and subtable structure.
	for _, scalar := range []uint32{0, 'A', 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xffff, 0x10000, 0x1f600, 0x10ffff, 0x110000, ^uint32(0)} {
		f.Add(format4, scalar)
		f.Add(format12, scalar)
	}
	f.Add([]byte{}, uint32('A'))
	f.Add([]byte{0, 1, 0, 0}, uint32('A')) // unsupported cmap version
	badOffset := append([]byte(nil), format12...)
	binary.BigEndian.PutUint32(badOffset[8:], 4) // inside encoding-record directory
	f.Add(badOffset, uint32(0x1f600))

	f.Fuzz(func(t *testing.T, cmap []byte, scalar uint32) {
		if len(cmap) > 1<<20 {
			t.Skip()
		}
		font, err := ParseFontContainer(makeFont(cmap))
		if err != nil {
			return
		}
		glyph, err := font.GlyphIndex(rune(scalar))
		invalidScalar := scalar > 0x10ffff || (scalar >= 0xd800 && scalar <= 0xdfff)
		if invalidScalar {
			if err == nil {
				t.Fatalf("GlyphIndex(%#x) accepted an invalid Unicode scalar with glyph %d", scalar, glyph)
			}
			return
		}
		if err == nil && glyph >= 4 {
			t.Fatalf("GlyphIndex(%U) = %d, outside maxp.numGlyphs 4", rune(scalar), glyph)
		}
	})
}

func TestCompositeGlyphOutlineRejectsTransformedCoordinateOverflow(t *testing.T) {
	// The final simple-glyph X coordinate is exactly one less than the
	// decoder's 1<<30 limit. A near-2x composite scale must exceed that
	// limit and be rejected before converting the transformed float to int.
	const points = 32769
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1) // long loca
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)

	glyph := make([]byte, 14+5*points)
	binary.BigEndian.PutUint16(glyph, 1) // one contour
	binary.BigEndian.PutUint16(glyph[10:], points-1)
	// Instruction length at [12:14] is zero; one on-curve flag per point.
	for i := 0; i < points; i++ {
		glyph[14+i] = 1
		binary.BigEndian.PutUint16(glyph[14+points+2*i:], 32767)
		// Y deltas are already zero in the allocated buffer.
	}
	// Keep the next glyph on a two-byte boundary as required by glyf.
	glyph = append(glyph, 0)

	composite := make([]byte, 20)
	binary.BigEndian.PutUint16(composite, 0xffff)
	binary.BigEndian.PutUint16(composite[10:], 0x000b) // words, XY args, uniform scale
	binary.BigEndian.PutUint16(composite[12:], 0) // component glyph zero
	binary.BigEndian.PutUint16(composite[14:], 0)
	binary.BigEndian.PutUint16(composite[16:], 0)
	binary.BigEndian.PutUint16(composite[18:], 32767) // almost 2x in F2Dot14

	glyf := append(append([]byte(nil), glyph...), composite...)
	loca := make([]byte, 12)
	binary.BigEndian.PutUint32(loca[4:], uint32(len(glyph)))
	binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
	tables := []struct {
		tag string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse coordinate-overflow font: %v", err)
	}
	if outline, err := font.SimpleGlyphOutline(0); err != nil || len(outline.Contours) != 1 || len(outline.Contours[0]) != points {
		t.Fatalf("simple source glyph should remain within the coordinate budget: points=%d err=%v", len(outline.Contours), err)
	}
	if _, err := font.GlyphOutline(1); err == nil {
		t.Fatal("accepted a composite transform whose final point exceeds the coordinate limit")
	}
}

func TestCompositeGlyphOutlineRejectsNegativeCoordinateOverflow(t *testing.T) {
	// Accumulate a legal negative simple-glyph coordinate just inside -2^30,
	// then apply a near-2x component scale. The transformed value crosses
	// the negative coordinate boundary and must be rejected.
	const points = 16385
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1) // long loca
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)

	glyph := make([]byte, 14+3*points)
	binary.BigEndian.PutUint16(glyph, 1) // one contour
	binary.BigEndian.PutUint16(glyph[10:], points-1)
	// Zero instruction length at [12:14]. Each point is on-curve and
	// has a zero Y delta; each signed X delta is the minimum int16 value.
	for i := 0; i < points; i++ {
		glyph[14+i] = 0x21 // ON_CURVE_POINT | Y_IS_SAME_OR_POSITIVE
		binary.BigEndian.PutUint16(glyph[14+points+2*i:], 0x8000)
	}
	glyph = append(glyph, 0) // two-byte glyf record alignment

	composite := make([]byte, 20)
	binary.BigEndian.PutUint16(composite, 0xffff)
	binary.BigEndian.PutUint16(composite[10:], 0x000b) // words, XY args, uniform scale
	binary.BigEndian.PutUint16(composite[12:], 0) // component glyph zero
	binary.BigEndian.PutUint16(composite[14:], 0)
	binary.BigEndian.PutUint16(composite[16:], 0)
	binary.BigEndian.PutUint16(composite[18:], 32767) // almost 2x in F2Dot14

	glyf := append(append([]byte(nil), glyph...), composite...)
	loca := make([]byte, 12)
	binary.BigEndian.PutUint32(loca[4:], uint32(len(glyph)))
	binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
	tables := []struct {
		tag string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse negative coordinate-overflow font: %v", err)
	}
	source, err := font.SimpleGlyphOutline(0)
	if err != nil {
		t.Fatalf("decode source simple glyph: %v", err)
	}
	if got, want := source.Contours[0][points-1].X, -points*32768; got != want {
		t.Fatalf("source final X = %d; want %d", got, want)
	}
	if _, err := font.GlyphOutline(1); err == nil {
		t.Fatal("accepted a composite transform whose final point is below the negative coordinate limit")
	}
}

// buildOffDiagonalCompositeOverflowFont creates a one-point source glyph,
// expands its Y coordinate through 15 valid nested uniform transforms, then
// applies a 2x2 off-diagonal transform that must exceed the coordinate limit.
func buildOffDiagonalCompositeOverflowFont(t *testing.T, positive, sourceX bool) *FontContainer {
	t.Helper()

	const nestedTransforms = 23
	glyphs := make([][]byte, 0, nestedTransforms+2)

	// Use the compact, well-defined short-vector encoding for one point.
	// Y-source cases use 0x35/+127 and 0x15/-128; X-source cases
	// use 0x33/+127 and 0x23/-128.
	simple := make([]byte, 16)
	binary.BigEndian.PutUint16(simple, 1) // one contour
	binary.BigEndian.PutUint16(simple[10:], 0)
	binary.BigEndian.PutUint16(simple[12:], 0) // no instructions
	if sourceX {
		if positive {
			simple[14], simple[15] = 0x33, 127
		} else {
			simple[14], simple[15] = 0x23, 128
		}
	} else if positive {
		simple[14], simple[15] = 0x35, 127
	} else {
		simple[14], simple[15] = 0x15, 128
	}
	glyphs = append(glyphs, simple) // already even-sized

	// Repeated 1.9999x transforms approach (but do not cross) the limit.
	for i := 0; i < nestedTransforms; i++ {
		glyph := make([]byte, 20)
		binary.BigEndian.PutUint16(glyph, 0xffff)
		binary.BigEndian.PutUint16(glyph[10:], 0x000b) // words, XY args, uniform scale
		binary.BigEndian.PutUint16(glyph[12:], uint16(i))
		binary.BigEndian.PutUint16(glyph[18:], 32767)
		glyphs = append(glyphs, glyph)
	}

	// Map the accumulated source coordinate across the opposite axis.
	final := make([]byte, 26)
	binary.BigEndian.PutUint16(final, 0xffff)
	binary.BigEndian.PutUint16(final[10:], 0x0083) // words, XY args, 2x2 matrix
	binary.BigEndian.PutUint16(final[12:], nestedTransforms)
	if sourceX {
		binary.BigEndian.PutUint16(final[20:], 32767) // y' = x * (32767/16384)
	} else {
		binary.BigEndian.PutUint16(final[22:], 32767) // x' = y * (32767/16384)
	}
	glyphs = append(glyphs, final)

	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1) // long loca
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], uint16(len(glyphs)))

	var glyf []byte
	loca := make([]byte, 4*(len(glyphs)+1))
	for i, glyph := range glyphs {
		binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
		glyf = append(glyf, glyph...)
	}
	binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse off-diagonal coordinate-overflow font: %v", err)
	}
	return font
}

func TestCompositeGlyphOutlineRejectsOffDiagonalCoordinateOverflow(t *testing.T) {
	font := buildOffDiagonalCompositeOverflowFont(t, true, false)
	source, err := font.SimpleGlyphOutline(0)
	if err != nil {
		t.Fatalf("decode source simple glyph: %v", err)
	}
	if got := source.Contours[0][0].Y; got != 127 {
		t.Fatalf("source Y = %d; want 127", got)
	}
	intermediate, err := font.GlyphOutline(23)
	if err != nil {
		t.Fatalf("decode in-range nested composite: %v", err)
	}
	if got := intermediate.Contours[0][0].Y; got <= 0 || got > 1<<30 {
		t.Fatalf("intermediate Y = %d; want a positive value within 2^30", got)
	}
	if _, err := font.GlyphOutline(24); err == nil {
		t.Fatal("accepted an off-diagonal transform whose X coordinate exceeds the supported limit")
	}
}

func TestCompositeGlyphOutlineRejectsNegativeOffDiagonalCoordinateOverflow(t *testing.T) {
	font := buildOffDiagonalCompositeOverflowFont(t, false, false)
	source, err := font.SimpleGlyphOutline(0)
	if err != nil {
		t.Fatalf("decode negative source simple glyph: %v", err)
	}
	if got := source.Contours[0][0].Y; got != -128 {
		t.Fatalf("source Y = %d; want -128", got)
	}
	intermediate, err := font.GlyphOutline(23)
	if err != nil {
		t.Fatalf("decode in-range negative nested composite: %v", err)
	}
	if got := intermediate.Contours[0][0].Y; got >= 0 || got < -(1<<30) {
		t.Fatalf("intermediate Y = %d; want a negative value within -2^30", got)
	}
	if _, err := font.GlyphOutline(24); err == nil {
		t.Fatal("accepted an off-diagonal transform whose X coordinate falls below the negative limit")
	}
}


func TestCompositeGlyphOutlineRejectsOtherOffDiagonalCoordinateOverflow(t *testing.T) {
	for _, tc := range []struct {
		name     string
		positive bool
		want     int
	}{
		{name: "positive X to Y", positive: true, want: 127},
		{name: "negative X to Y", positive: false, want: -128},
	} {
		t.Run(tc.name, func(t *testing.T) {
			font := buildOffDiagonalCompositeOverflowFont(t, tc.positive, true)
			source, err := font.SimpleGlyphOutline(0)
			if err != nil {
				t.Fatalf("decode source simple glyph: %v", err)
			}
			if got := source.Contours[0][0].X; got != tc.want {
				t.Fatalf("source X = %d; want %d", got, tc.want)
			}
			intermediate, err := font.GlyphOutline(23)
			if err != nil {
				t.Fatalf("decode in-range nested composite: %v", err)
			}
			got := intermediate.Contours[0][0].X
			if tc.positive && (got <= 0 || got > 1<<30) {
				t.Fatalf("intermediate X = %d; want positive value within 2^30", got)
			}
			if !tc.positive && (got >= 0 || got < -(1<<30)) {
				t.Fatalf("intermediate X = %d; want negative value within -2^30", got)
			}
			if _, err := font.GlyphOutline(24); err == nil {
				t.Fatal("accepted an off-diagonal transform whose Y coordinate exceeds the supported limit")
			}
		})
	}
}

func TestNestedCompositeGlyphOutlineRejectsCumulativeCoordinateOverflow(t *testing.T) {
	// Each composite level is individually valid, but their cumulative
	// transforms move the source point beyond the supported coordinate range.
	const points = 20000
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1) // long loca
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 3)

	glyph := make([]byte, 14+3*points)
	binary.BigEndian.PutUint16(glyph, 1) // one contour
	binary.BigEndian.PutUint16(glyph[10:], points-1)
	for i := 0; i < points; i++ {
		glyph[14+i] = 0x21 // on-curve; Y unchanged; signed X delta follows
		binary.BigEndian.PutUint16(glyph[14+points+2*i:], 32767)
	}
	glyph = append(glyph, 0) // two-byte glyf record alignment

	makeScaledComposite := func(component uint16) []byte {
		b := make([]byte, 20)
		binary.BigEndian.PutUint16(b, 0xffff)
		binary.BigEndian.PutUint16(b[10:], 0x000b) // words, XY args, uniform scale
		binary.BigEndian.PutUint16(b[12:], component)
		binary.BigEndian.PutUint16(b[14:], 0)
		binary.BigEndian.PutUint16(b[16:], 0)
		binary.BigEndian.PutUint16(b[18:], 24576) // 1.5x in F2Dot14
		return b
	}
	firstComposite := makeScaledComposite(0)
	secondComposite := makeScaledComposite(1)
	glyfData := append(append(append([]byte(nil), glyph...), firstComposite...), secondComposite...)

	loca := make([]byte, 16)
	binary.BigEndian.PutUint32(loca[4:], uint32(len(glyph)))
	binary.BigEndian.PutUint32(loca[8:], uint32(len(glyph)+len(firstComposite)))
	binary.BigEndian.PutUint32(loca[12:], uint32(len(glyfData)))
	tables := []struct {
		tag string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyfData}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse nested coordinate-overflow font: %v", err)
	}
	source, err := font.SimpleGlyphOutline(0)
	if err != nil {
		t.Fatalf("decode source simple glyph: %v", err)
	}
	if got, want := source.Contours[0][points-1].X, points*32767; got != want {
		t.Fatalf("source final X = %d; want %d", got, want)
	}
	first, err := font.GlyphOutline(1)
	if err != nil {
		t.Fatalf("first composite transform should remain within range: %v", err)
	}
	if got := first.Contours[0][points-1].X; got <= 0 || got > 1<<30 {
		t.Fatalf("first composite final X = %d; want a positive value within the supported range", got)
	}
	if _, err := font.GlyphOutline(2); err == nil {
		t.Fatal("accepted nested composite transforms whose cumulative coordinate exceeds the supported limit")
	}
}


func TestCompositeGlyphOutlineRejectsCoordinateOverflowAfterXYOffset(t *testing.T) {
	for _, tc := range []struct {
		name   string
		points int
		delta  int16
		offset int16
		want   int
	}{
		{name: "positive offset", points: 32769, delta: 32767, offset: 2, want: (1 << 30) - 1},
		{name: "negative offset", points: 32768, delta: -32768, offset: -1, want: -(1 << 30)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			head := make([]byte, 54)
			binary.BigEndian.PutUint16(head[18:], 1000)
			binary.BigEndian.PutUint16(head[50:], 1) // long loca
			hhea := make([]byte, 10)
			maxp := make([]byte, 6)
			binary.BigEndian.PutUint16(maxp[4:], 2)

			simple := make([]byte, 14+3*tc.points)
			binary.BigEndian.PutUint16(simple, 1) // one contour
			binary.BigEndian.PutUint16(simple[10:], uint16(tc.points-1))
			for i := 0; i < tc.points; i++ {
				simple[14+i] = 0x21 // on-curve; Y unchanged; signed X delta follows
				binary.BigEndian.PutUint16(simple[14+tc.points+2*i:], uint16(tc.delta))
			}
			if len(simple)%2 != 0 {
				simple = append(simple, 0)
			}

			composite := make([]byte, 18)
			binary.BigEndian.PutUint16(composite, 0xffff)
			binary.BigEndian.PutUint16(composite[10:], 0x0003) // words, XY arguments
			binary.BigEndian.PutUint16(composite[12:], 0)      // component glyph zero
			binary.BigEndian.PutUint16(composite[14:], uint16(tc.offset))
			binary.BigEndian.PutUint16(composite[16:], 0) // Y offset

			glyf := append(append([]byte(nil), simple...), composite...)
			loca := make([]byte, 12)
			binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
			binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
			tables := []struct {
				tag  string
				data []byte
			}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
			data := make([]byte, 12+16*len(tables))
			copy(data, "OTTO")
			binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
			for i, table := range tables {
				offset := len(data)
				data = append(data, table.data...)
				entry := data[12+16*i : 12+16*(i+1)]
				copy(entry, table.tag)
				binary.BigEndian.PutUint32(entry[8:], uint32(offset))
				binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
			}

			font, err := ParseFontContainer(data)
			if err != nil {
				t.Fatalf("parse XY-offset overflow font: %v", err)
			}
			source, err := font.SimpleGlyphOutline(0)
			if err != nil {
				t.Fatalf("decode in-range source glyph: %v", err)
			}
			if got := source.Contours[0][tc.points-1].X; got != tc.want {
				t.Fatalf("source final X = %d; want %d", got, tc.want)
			}
			if _, err := font.GlyphOutline(1); err == nil {
				t.Fatal("accepted a composite XY offset that moves a point outside the coordinate limit")
			}
		})
	}
}


func TestCompositeGlyphOutlineRejectsMalformedComponentFlags(t *testing.T) {
	makeFont := func(flags uint16, reverseBounds bool) *FontContainer {
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1)
		hhea := make([]byte, 10)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 2)

		simple := make([]byte, 17)
		binary.BigEndian.PutUint16(simple, 1)
		binary.BigEndian.PutUint16(simple[10:], 1)
		simple[14], simple[15], simple[16] = 0x31, 0x33, 10

		composite := make([]byte, 18)
		binary.BigEndian.PutUint16(composite, 0xffff)
		if reverseBounds {
			binary.BigEndian.PutUint16(composite[2:], 1)
		}
		binary.BigEndian.PutUint16(composite[10:], flags)
		binary.BigEndian.PutUint16(composite[12:], 0)
		glyf := append(append([]byte(nil), simple...), composite...)
		loca := make([]byte, 12)
		binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
		binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
		tables := []struct {
			tag  string
			data []byte
		}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(data)
		if err != nil {
			t.Fatalf("parse malformed composite fixture: %v", err)
		}
		return font
	}

	for _, tc := range []struct {
		name   string
		flags  uint16
		reverseBounds bool
	}{
		{name: "reserved flag bit 4", flags: 0x0010},
		{name: "reserved flag bit 13", flags: 0x2000},
		{name: "reserved flag bit 14", flags: 0x4000},
		{name: "reserved flag bit 15", flags: 0x8000},
		{name: "instructions before final component", flags: 0x0123},
		{name: "first component requires XY arguments", flags: 0x0001},
		{name: "conflicting offset modes", flags: 0x1803},
		{name: "uniform and independent scale flags", flags: 0x004b},
		{name: "uniform and 2x2 scale flags", flags: 0x008b},
		{name: "independent and 2x2 scale flags", flags: 0x00c3},
		{name: "uniform independent and 2x2 scale flags", flags: 0x00cb},
		{name: "reversed composite bounds", flags: 0x0003, reverseBounds: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := makeFont(tc.flags, tc.reverseBounds).GlyphOutline(1); err == nil {
				t.Fatal("accepted malformed composite component metadata")
			}
		})
	}

	// USE_MY_METRICS and OVERLAP_COMPOUND are defined metadata bits. They
	// do not alter the unhinted outline, but must remain accepted.
	for _, tc := range []struct {
		name  string
		flags uint16
	}{
		{name: "USE_MY_METRICS", flags: 0x0203},
		{name: "OVERLAP_COMPOUND", flags: 0x0403},
		{name: "both metadata flags", flags: 0x0603},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outline, err := makeFont(tc.flags, false).GlyphOutline(1)
			if err != nil {
				t.Fatalf("rejected valid component metadata flags: %v", err)
			}
			if len(outline.Contours) != 1 || len(outline.Contours[0]) != 2 ||
				outline.Contours[0][0] != (GlyphPoint{0, 0, true}) ||
				outline.Contours[0][1] != (GlyphPoint{10, 0, true}) {
				t.Fatalf("metadata flags changed outline: %+v", outline.Contours)
			}
		})
	}
	// OVERLAP_COMPOUND is legal on the first component only.
	makeTwoComponentFont := func(firstFlags, secondFlags uint16) *FontContainer {
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1)
		hhea := make([]byte, 10)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 2)
		simple := make([]byte, 17)
		binary.BigEndian.PutUint16(simple, 1)
		binary.BigEndian.PutUint16(simple[10:], 1)
		simple[14], simple[15], simple[16] = 0x31, 0x33, 10
		composite := make([]byte, 22)
		binary.BigEndian.PutUint16(composite, 0xffff)
		binary.BigEndian.PutUint16(composite[10:], firstFlags)
		binary.BigEndian.PutUint16(composite[12:], 0)
		binary.BigEndian.PutUint16(composite[16:], secondFlags)
		binary.BigEndian.PutUint16(composite[18:], 0)
		glyf := append(append([]byte(nil), simple...), composite...)
		loca := make([]byte, 12)
		binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
		binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
		tables := []struct { tag string; data []byte }{{"head",head},{"hhea",hhea},{"maxp",maxp},{"loca",loca},{"glyf",glyf}}
		data:=make([]byte,12+16*len(tables));copy(data,"OTTO");binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
		for i,table:=range tables { offset:=len(data);data=append(data,table.data...);entry:=data[12+16*i:12+16*(i+1)];copy(entry,table.tag);binary.BigEndian.PutUint32(entry[8:],uint32(offset));binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data))) }
		font,err:=ParseFontContainer(data);if err!=nil{t.Fatalf("parse two-component fixture: %v",err)};return font
	}
	t.Run("OVERLAP_COMPOUND on first component",func(t *testing.T) {
		outline,err:=makeTwoComponentFont(0x0422,0x0002).GlyphOutline(1)
		if err!=nil { t.Fatalf("rejected OVERLAP_COMPOUND on first component: %v",err) }
		if len(outline.Contours)!=2 { t.Fatalf("contours=%d; want 2",len(outline.Contours)) }
	})
	t.Run("OVERLAP_COMPOUND on second component",func(t *testing.T) {
		_,err:=makeTwoComponentFont(0x0022,0x0402).GlyphOutline(1)
		if err==nil { t.Fatal("accepted OVERLAP_COMPOUND on second component") }
	})

}


func TestCompositeGlyphOutlineComponentBudgetBoundary(t *testing.T) {
 makeFont := func(componentCount int) *FontContainer {
  composite := make([]byte, 10, 10+8*componentCount)
  binary.BigEndian.PutUint16(composite, 0xffff)
  for i := 0; i < componentCount; i++ {
   flags := uint16(0x0003) // word XY arguments
   if i+1 < componentCount {
    flags |= 0x0020 // MORE_COMPONENTS
   }
   record := make([]byte, 8)
   binary.BigEndian.PutUint16(record, flags)
   binary.BigEndian.PutUint16(record[2:], 0) // empty glyph
   composite = append(composite, record...)
  }

  head := make([]byte, 54)
  binary.BigEndian.PutUint16(head[18:], 1000)
  binary.BigEndian.PutUint16(head[50:], 1) // long loca offsets
  hhea := make([]byte, 10)
  maxp := make([]byte, 6)
  binary.BigEndian.PutUint16(maxp[4:], 2)
  loca := make([]byte, 12)
  binary.BigEndian.PutUint32(loca[8:], uint32(len(composite)))
  tables := []struct {
   tag string
   data []byte
  }{
   {"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", composite},
  }
  data := make([]byte, 12+16*len(tables))
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
  for i, table := range tables {
   offset := len(data)
   data = append(data, table.data...)
   entry := data[12+16*i : 12+16*(i+1)]
   copy(entry, table.tag)
   binary.BigEndian.PutUint32(entry[8:], uint32(offset))
   binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
  }
  font, err := ParseFontContainer(data)
  if err != nil {
   t.Fatalf("parse component-budget fixture: %v", err)
  }
  return font
 }

 for _, tc := range []struct {
  name string
  components int
  wantError bool
 }{
  {"exact component budget", maxGlyphOutlineComponents, false},
  {"one over component budget", maxGlyphOutlineComponents + 1, true},
 } {
  t.Run(tc.name, func(t *testing.T) {
   _, err := makeFont(tc.components).GlyphOutline(1)
   if (err != nil) != tc.wantError {
    t.Fatalf("GlyphOutline with %d components error = %v; wantError %v", tc.components, err, tc.wantError)
   }
  })
 }
}

func TestCompositeGlyphOutlineRejectsTruncatedComponentRecords(t *testing.T) {
	makeFont := func(record []byte) *FontContainer {
		composite := make([]byte, 10+len(record))
		binary.BigEndian.PutUint16(composite, 0xffff)
		copy(composite[10:], record)
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1)
		hhea := make([]byte, 10)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 2)
		loca := make([]byte, 12)
		binary.BigEndian.PutUint32(loca[8:], uint32(len(composite)))
		tables := []struct {
			tag  string
			data []byte
		}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", composite}}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i:]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(data)
		if err != nil {
			t.Fatalf("parse truncated component fixture: %v", err)
		}
		return font
	}

	for _, tc := range []struct {
		name      string
		record    []byte
		wantError string
	}{
		{name: "component header", record: []byte{0x00, 0x02, 0x00}},
		{name: "word arguments", record: []byte{0x00, 0x03, 0x00, 0x00, 0x00}},
		{name: "byte arguments", record: []byte{0x00, 0x02, 0x00, 0x00, 0x00}},
		{name: "uniform scale", record: []byte{0x00, 0x0b, 0x00, 0x00, 0x00, 0x00, 0x40}},
		{name: "independent x/y scales", record: []byte{0x00, 0x43, 0x00, 0x00, 0x00, 0x00, 0x40, 0x00, 0x40}},
		{name: "2x2 transform", record: []byte{0x00, 0x83, 0x00, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00, 0x00, 0x40}},
		{name: "2x2 matrix coefficient a", record: []byte{0x00, 0x83, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}, wantError: "goheadless: invalid composite glyph: truncated 2x2 matrix coefficient a"},
		{name: "2x2 matrix coefficient b", record: []byte{0x00, 0x83, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x40, 0x00}, wantError: "goheadless: invalid composite glyph: truncated 2x2 matrix coefficient b"},
		{name: "2x2 matrix coefficient c", record: []byte{0x00, 0x83, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x40, 0x00, 0x40, 0x00}, wantError: "goheadless: invalid composite glyph: truncated 2x2 matrix coefficient c"},
		{name: "2x2 matrix coefficient d", record: []byte{0x00, 0x83, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x40, 0x00, 0x40, 0x00, 0x40, 0x00}, wantError: "goheadless: invalid composite glyph: truncated 2x2 matrix coefficient d"},
		{name: "instruction length", record: []byte{0x01, 0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}, wantError: "goheadless: invalid composite glyph: truncated composite instruction length"},
		{name: "instruction payload", record: []byte{0x01, 0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x02, 0xaa}, wantError: "goheadless: invalid composite glyph: truncated composite instruction payload"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := makeFont(tc.record).GlyphOutline(1)
			if err == nil {
				t.Fatal("accepted a truncated composite component record")
			}
			if tc.wantError != "" && err.Error() != tc.wantError {
				t.Fatalf("error = %q; want %q", err, tc.wantError)
			}
		})
	}
}


func TestCompositeGlyphOutlineRejectsOutOfRangeAttachmentPoints(t *testing.T) {
	makeFont := func(parentPoint, childPoint, componentFlags uint16) *FontContainer {
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1)
		hhea := make([]byte, 10)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 3)

		simple := make([]byte, 17)
		binary.BigEndian.PutUint16(simple, 1)
		binary.BigEndian.PutUint16(simple[10:], 1)
		simple[14], simple[15], simple[16] = 0x31, 0x33, 10
		child := append([]byte(nil), simple...)

		composite := make([]byte, 26)
		binary.BigEndian.PutUint16(composite, 0xffff)
		binary.BigEndian.PutUint16(composite[10:], 0x0023) // words, XY arguments, more components
		binary.BigEndian.PutUint16(composite[12:], 0)
		binary.BigEndian.PutUint16(composite[18:], componentFlags)
		binary.BigEndian.PutUint16(composite[20:], 1)
		binary.BigEndian.PutUint16(composite[22:], parentPoint)
		binary.BigEndian.PutUint16(composite[24:], childPoint)

		glyf := append(append(append([]byte(nil), simple...), child...), composite...)
		loca := make([]byte, 16)
		binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
		binary.BigEndian.PutUint32(loca[8:], uint32(2*len(simple)))
		binary.BigEndian.PutUint32(loca[12:], uint32(len(glyf)))
		tables := []struct {
			tag  string
			data []byte
		}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(data)
		if err != nil {
			t.Fatalf("parse point-attachment fixture: %v", err)
		}
		return font
	}


	for _, tc := range []struct {
		name  string
		flags uint16
	}{
		{name: "rounding ignored for point attachment", flags: 0x0005},
		{name: "scaled offset ignored for point attachment", flags: 0x0801},
		{name: "unscaled offset ignored for point attachment", flags: 0x1001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outline, err := makeFont(1, 0, tc.flags).GlyphOutline(2)
			if err != nil {
				t.Fatalf("ignored XY-only flags rejected valid point attachment: %v", err)
			}
			if len(outline.Contours) != 2 || outline.Contours[1][0] != (GlyphPoint{10, 0, true}) {
				t.Fatalf("point attachment result = %+v", outline.Contours)
			}
		})
	}

	for _, tc := range []struct {
		name        string
		parentPoint uint16
		childPoint  uint16
	}{
		{name: "parent point out of range", parentPoint: 2, childPoint: 0},
		{name: "child point out of range", parentPoint: 0, childPoint: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := makeFont(tc.parentPoint, tc.childPoint, 0x0001).GlyphOutline(2); err == nil {
				t.Fatal("accepted an out-of-range point attachment index")
			}
		})
	}
}


func TestFontCmap4PreservesZeroGlyphFromGlyphArray(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	cmap := make([]byte, 12+36)
	binary.BigEndian.PutUint16(cmap[2:], 1)
	binary.BigEndian.PutUint16(cmap[4:], 3)
	binary.BigEndian.PutUint16(cmap[6:], 1)
	binary.BigEndian.PutUint32(cmap[8:], 12)
	sub := cmap[12:]
	binary.BigEndian.PutUint16(sub, 4)
	binary.BigEndian.PutUint16(sub[2:], 36)
	binary.BigEndian.PutUint16(sub[6:], 4) // two segments
	binary.BigEndian.PutUint16(sub[8:], 4)
	binary.BigEndian.PutUint16(sub[10:], 1)
	binary.BigEndian.PutUint16(sub[14:], 'B')
	binary.BigEndian.PutUint16(sub[16:], 0xffff)
	binary.BigEndian.PutUint16(sub[20:], 'A')
	binary.BigEndian.PutUint16(sub[22:], 0xffff)
	binary.BigEndian.PutUint16(sub[24:], 1) // Apply only to nonzero glyph-array entries.
	binary.BigEndian.PutUint16(sub[26:], 1)
	binary.BigEndian.PutUint16(sub[28:], 4) // First glyph-array word is four bytes after this word.
	binary.BigEndian.PutUint16(sub[30:], 0)
	binary.BigEndian.PutUint16(sub[32:], 0) // A maps to glyph zero and must remain zero.
	binary.BigEndian.PutUint16(sub[34:], 2) // B maps to glyph 2 + delta 1 = glyph 3.

	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse Format-4 zero-glyph fixture: %v", err)
	}
	for _, tc := range []struct {
		scalar rune
		want   uint16
	}{{'A', 0}, {'B', 3}, {'C', 0}} {
		got, lookupErr := font.GlyphIndex(tc.scalar)
		if lookupErr != nil || got != tc.want {
			t.Fatalf("GlyphIndex(%U) = %d, err=%v; want %d", tc.scalar, got, lookupErr, tc.want)
		}
	}
}


func TestFontCmap12AcceptsRangesAdjacentToSurrogates(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	// Unicode scalar ranges may end immediately before or begin immediately
	// after the surrogate block; neither range contains a surrogate.
	cmap := make([]byte, 52)
	binary.BigEndian.PutUint16(cmap[2:], 1)
	binary.BigEndian.PutUint16(cmap[4:], 3)
	binary.BigEndian.PutUint16(cmap[6:], 10)
	binary.BigEndian.PutUint32(cmap[8:], 12)
	sub := cmap[12:]
	binary.BigEndian.PutUint16(sub, 12)
	binary.BigEndian.PutUint32(sub[4:], 40)
	binary.BigEndian.PutUint32(sub[12:], 2)
	binary.BigEndian.PutUint32(sub[16:], 0xd7ff)
	binary.BigEndian.PutUint32(sub[20:], 0xd7ff)
	binary.BigEndian.PutUint32(sub[24:], 1)
	binary.BigEndian.PutUint32(sub[28:], 0xe000)
	binary.BigEndian.PutUint32(sub[32:], 0xe001)
	binary.BigEndian.PutUint32(sub[36:], 2)

	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse cmap format-12 surrogate-adjacent ranges: %v", err)
	}
	for _, tc := range []struct {
		scalar  rune
		want    uint16
		wantErr bool
	}{
		{0xd7ff, 1, false},
		{0xd800, 0, true},
		{0xdfff, 0, true},
		{0xe000, 2, false},
		{0xe001, 3, false},
		{0xe002, 0, false},
	} {
		got, lookupErr := font.GlyphIndex(tc.scalar)
		if tc.wantErr {
			if lookupErr == nil {
				t.Fatalf("GlyphIndex(%U) = %d, err=nil; want invalid-scalar error", tc.scalar, got)
			}
			continue
		}
		if lookupErr != nil || got != tc.want {
			t.Fatalf("GlyphIndex(%U) = %d, err=%v; want %d", tc.scalar, got, lookupErr, tc.want)
		}
	}
}


func TestFontCmap12AcceptsEmptyGroupArray(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)

	// A format-12 subtable with zero groups is a valid empty Unicode
	// mapping; all valid scalar lookups should use the missing-glyph ID.
	cmap := make([]byte, 28)
	binary.BigEndian.PutUint16(cmap[2:], 1)
	binary.BigEndian.PutUint16(cmap[4:], 3)
	binary.BigEndian.PutUint16(cmap[6:], 10)
	binary.BigEndian.PutUint32(cmap[8:], 12)
	sub := cmap[12:]
	binary.BigEndian.PutUint16(sub, 12)
	binary.BigEndian.PutUint32(sub[4:], 16)
	binary.BigEndian.PutUint32(sub[12:], 0)

	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse empty cmap format-12 subtable: %v", err)
	}
	for _, scalar := range []rune{'A', 0x1f600, 0x10ffff} {
		got, lookupErr := font.GlyphIndex(scalar)
		if lookupErr != nil || got != 0 {
			t.Fatalf("GlyphIndex(%U) = %d, err=%v; want missing glyph 0", scalar, got, lookupErr)
		}
	}
}


func TestFontCmap12MapsNullScalar(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)

	// U+0000 is a valid Unicode scalar and may be mapped explicitly.
	cmap := make([]byte, 40)
	binary.BigEndian.PutUint16(cmap[2:], 1)
	binary.BigEndian.PutUint16(cmap[4:], 3)
	binary.BigEndian.PutUint16(cmap[6:], 10)
	binary.BigEndian.PutUint32(cmap[8:], 12)
	sub := cmap[12:]
	binary.BigEndian.PutUint16(sub, 12)
	binary.BigEndian.PutUint32(sub[4:], 28)
	binary.BigEndian.PutUint32(sub[12:], 1)
	binary.BigEndian.PutUint32(sub[16:], 0)
	binary.BigEndian.PutUint32(sub[20:], 0)
	binary.BigEndian.PutUint32(sub[24:], 1)

	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse cmap format-12 U+0000 mapping: %v", err)
	}
	for _, tc := range []struct {
		scalar rune
		want   uint16
	}{{0, 1}, {1, 0}} {
		got, lookupErr := font.GlyphIndex(tc.scalar)
		if lookupErr != nil || got != tc.want {
			t.Fatalf("GlyphIndex(%U) = %d, err=%v; want %d", tc.scalar, got, lookupErr, tc.want)
		}
	}
}


func TestFontCmap12PreservesExplicitGlyphZero(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 3)

	// A format-12 group may begin at glyph zero; subsequent code points
	// advance linearly from that explicit starting glyph ID.
	cmap := make([]byte, 40)
	binary.BigEndian.PutUint16(cmap[2:], 1)
	binary.BigEndian.PutUint16(cmap[4:], 3)
	binary.BigEndian.PutUint16(cmap[6:], 10)
	binary.BigEndian.PutUint32(cmap[8:], 12)
	sub := cmap[12:]
	binary.BigEndian.PutUint16(sub, 12)
	binary.BigEndian.PutUint32(sub[4:], 28)
	binary.BigEndian.PutUint32(sub[12:], 1)
	binary.BigEndian.PutUint32(sub[16:], 0x41)
	binary.BigEndian.PutUint32(sub[20:], 0x43)
	binary.BigEndian.PutUint32(sub[24:], 0)

	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse cmap format-12 glyph-zero group: %v", err)
	}
	for _, tc := range []struct {
		scalar rune
		want   uint16
	}{{0x41, 0}, {0x42, 1}, {0x43, 2}, {0x44, 0}} {
		got, lookupErr := font.GlyphIndex(tc.scalar)
		if lookupErr != nil || got != tc.want {
			t.Fatalf("GlyphIndex(%U) = %d, err=%v; want %d", tc.scalar, got, lookupErr, tc.want)
		}
	}
}


func TestFontCmapPrefersFormat12OverFormat4(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	// Format 4 maps 'A' to glyph 1; format 12 maps it to glyph 2.
	// The Unicode full-repertoire format must take precedence.
	format4 := make([]byte, 32)
	binary.BigEndian.PutUint16(format4, 4)
	binary.BigEndian.PutUint16(format4[2:], uint16(len(format4)))
	binary.BigEndian.PutUint16(format4[6:], 4)
	binary.BigEndian.PutUint16(format4[8:], 4)
	binary.BigEndian.PutUint16(format4[10:], 1)
	binary.BigEndian.PutUint16(format4[14:], 'A')
	binary.BigEndian.PutUint16(format4[16:], 0xffff)
	binary.BigEndian.PutUint16(format4[20:], 'A')
	binary.BigEndian.PutUint16(format4[22:], 0xffff)
	binary.BigEndian.PutUint16(format4[24:], uint16(0x10000-int('A')+1))
	binary.BigEndian.PutUint16(format4[26:], 1)

	format12 := make([]byte, 28)
	binary.BigEndian.PutUint16(format12, 12)
	binary.BigEndian.PutUint32(format12[4:], uint32(len(format12)))
	binary.BigEndian.PutUint32(format12[12:], 1)
	binary.BigEndian.PutUint32(format12[16:], 'A')
	binary.BigEndian.PutUint32(format12[20:], 'A')
	binary.BigEndian.PutUint32(format12[24:], 2)

	cmap := make([]byte, 20)
	binary.BigEndian.PutUint16(cmap[2:], 2)
	binary.BigEndian.PutUint16(cmap[4:], 3)
	binary.BigEndian.PutUint16(cmap[6:], 1)
	binary.BigEndian.PutUint32(cmap[8:], 20)
	binary.BigEndian.PutUint16(cmap[12:], 3)
	binary.BigEndian.PutUint16(cmap[14:], 10)
	binary.BigEndian.PutUint32(cmap[16:], 52)
	cmap = append(cmap, format4...)
	cmap = append(cmap, format12...)

	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse font with format-4 and format-12 cmap: %v", err)
	}
	got, err := font.GlyphIndex('A')
	if err != nil || got != 2 {
		t.Fatalf("GlyphIndex('A') = %d, err=%v; want format-12 glyph 2", got, err)
	}
}




func TestFontCmap10MapsTrimmedUnicodeGlyphArray(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	// Format 10 maps a contiguous Unicode range through a uint16 glyph array.
	format10 := make([]byte, 24)
	binary.BigEndian.PutUint16(format10, 10)
	binary.BigEndian.PutUint32(format10[4:], uint32(len(format10)))
	binary.BigEndian.PutUint32(format10[12:], 0x1f600)
	binary.BigEndian.PutUint32(format10[16:], 2)
	binary.BigEndian.PutUint16(format10[20:], 1)
	binary.BigEndian.PutUint16(format10[22:], 2)

	cmap := make([]byte, 12)
	binary.BigEndian.PutUint16(cmap[2:], 1)
	binary.BigEndian.PutUint16(cmap[4:], 0)
	binary.BigEndian.PutUint16(cmap[6:], 4)
	binary.BigEndian.PutUint32(cmap[8:], 12)
	cmap = append(cmap, format10...)

	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse cmap format-10 fixture: %v", err)
	}
	for scalar, want := range map[rune]uint16{0x1f600: 1, 0x1f601: 2} {
		got, lookupErr := font.GlyphIndex(scalar)
		if lookupErr != nil || got != want {
			t.Fatalf("format-10 GlyphIndex(%U) = %d, err=%v; want %d", scalar, got, lookupErr, want)
		}
	}
	if got, lookupErr := font.GlyphIndex(0x1f602); lookupErr != nil || got != 0 {
		t.Fatalf("format-10 unmapped scalar = %d, err=%v; want glyph zero", got, lookupErr)
	}

	cmapOffset := int(binary.BigEndian.Uint32(data[12+16*3+8:]))
	badGlyph := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badGlyph[cmapOffset+12+20:], 4)
	badFont, err := ParseFontContainer(badGlyph)
	if err != nil {
		t.Fatalf("parse format-10 fixture with invalid glyph: %v", err)
	}
	if _, lookupErr := badFont.GlyphIndex(0x1f600); lookupErr == nil {
		t.Fatal("accepted a format-10 glyph ID outside maxp.numGlyphs")
	}

	truncated := append([]byte(nil), data...)
	binary.BigEndian.PutUint32(truncated[cmapOffset+12+4:], uint32(len(format10)-1))
	truncatedFont, err := ParseFontContainer(truncated)
	if err != nil {
		t.Fatalf("parse truncated format-10 fixture container: %v", err)
	}
	if _, lookupErr := truncatedFont.GlyphIndex(0x1f600); lookupErr == nil {
		t.Fatal("accepted a format-10 subtable with a truncated glyph array")
	}

	invalidCases := []struct {
		name   string
		mutate func([]byte)
	}{
		{
			name: "reserved field",
			mutate: func(b []byte) { binary.BigEndian.PutUint16(b[cmapOffset+12+2:], 1) },
		},
		{
			name: "language field",
			mutate: func(b []byte) { binary.BigEndian.PutUint32(b[cmapOffset+12+8:], 1) },
		},
		{
			name: "surrogate range",
			mutate: func(b []byte) {
				binary.BigEndian.PutUint32(b[cmapOffset+12+12:], 0xd7ff)
				binary.BigEndian.PutUint32(b[cmapOffset+12+16:], 2)
			},
		},
		{
			name: "range beyond Unicode",
			mutate: func(b []byte) {
				binary.BigEndian.PutUint32(b[cmapOffset+12+12:], 0x10ffff)
				binary.BigEndian.PutUint32(b[cmapOffset+12+16:], 2)
			},
		},
		{
			name: "invalid unmapped-slot glyph",
			mutate: func(b []byte) { binary.BigEndian.PutUint16(b[cmapOffset+12+22:], 4) },
		},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			malformed := append([]byte(nil), data...)
			tc.mutate(malformed)
			malformedFont, parseErr := ParseFontContainer(malformed)
			if parseErr != nil {
				t.Fatalf("parse malformed format-10 fixture container: %v", parseErr)
			}
			if _, lookupErr := malformedFont.GlyphIndex(0x1f600); lookupErr == nil {
				t.Fatal("accepted malformed format-10 subtable")
			}
		})
	}

	// The final Unicode scalar is a valid one-element trimmed range. The
	// exclusive end may equal U+110000, but the mapped scalar itself is U+10FFFF.
	lastScalar := append([]byte(nil), data...)
	binary.BigEndian.PutUint32(lastScalar[cmapOffset+12+12:], 0x10ffff)
	binary.BigEndian.PutUint32(lastScalar[cmapOffset+12+16:], 1)
	binary.BigEndian.PutUint32(lastScalar[cmapOffset+12+4:], 22)
	lastFont, err := ParseFontContainer(lastScalar)
	if err != nil {
		t.Fatalf("parse format-10 maximum-scalar fixture: %v", err)
	}
	if got, lookupErr := lastFont.GlyphIndex(0x10ffff); lookupErr != nil || got != 1 {
		t.Fatalf("format-10 maximum scalar = %d, err=%v; want glyph 1", got, lookupErr)
	}

	// Format 10 uses Unicode platform encoding 4, not encoding 6 (Format 13).
	wrongEncoding := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(wrongEncoding[cmapOffset+6:], 6)
	wrongFont, err := ParseFontContainer(wrongEncoding)
	if err != nil {
		t.Fatalf("parse format-10 wrong-encoding fixture: %v", err)
	}
	if _, lookupErr := wrongFont.GlyphIndex(0x1f600); lookupErr == nil {
		t.Fatal("accepted format 10 under Unicode encoding 6")
	}
}

func TestFontCmap13MapsConstantGlyphAndYieldsToFormat12(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	format13 := make([]byte, 28)
	binary.BigEndian.PutUint16(format13, 13)
	binary.BigEndian.PutUint32(format13[4:], uint32(len(format13)))
	binary.BigEndian.PutUint32(format13[12:], 1)
	binary.BigEndian.PutUint32(format13[16:], 0x1f600)
	binary.BigEndian.PutUint32(format13[20:], 0x1f601)
	binary.BigEndian.PutUint32(format13[24:], 1)

	makeFont := func(includeFormat12 bool) *FontContainer {
		cmap := make([]byte, 12)
		binary.BigEndian.PutUint16(cmap[2:], 1)
		binary.BigEndian.PutUint16(cmap[4:], 0)
		binary.BigEndian.PutUint16(cmap[6:], 6)
		binary.BigEndian.PutUint32(cmap[8:], 12)
		cmap = append(cmap, format13...)
		if includeFormat12 {
			format12 := make([]byte, 28)
			binary.BigEndian.PutUint16(format12, 12)
			binary.BigEndian.PutUint32(format12[4:], uint32(len(format12)))
			binary.BigEndian.PutUint32(format12[12:], 1)
			binary.BigEndian.PutUint32(format12[16:], 0x1f600)
			binary.BigEndian.PutUint32(format12[20:], 0x1f601)
			binary.BigEndian.PutUint32(format12[24:], 2)

			// Both directory records precede either subtable payload.
			cmap = make([]byte, 20)
			binary.BigEndian.PutUint16(cmap[2:], 2)
			binary.BigEndian.PutUint16(cmap[4:], 0)
			binary.BigEndian.PutUint16(cmap[6:], 6)
			binary.BigEndian.PutUint32(cmap[8:], 20)
			binary.BigEndian.PutUint16(cmap[12:], 3)
			binary.BigEndian.PutUint16(cmap[14:], 10)
			binary.BigEndian.PutUint32(cmap[16:], 48)
			cmap = append(cmap, format13...)
			cmap = append(cmap, format12...)
		}
		tables := []struct {
			tag  string
			data []byte
		}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(data)
		if err != nil {
			t.Fatalf("parse cmap fixture: %v", err)
		}
		return font
	}

	font13 := makeFont(false)
	wrongFormat13Encoding := append([]byte(nil), font13.data...)
	wrongCmapOffset := int(font13.tables["cmap"].Offset)
	binary.BigEndian.PutUint16(wrongFormat13Encoding[wrongCmapOffset+6:], 4)
	wrongEncodingFont, err := ParseFontContainer(wrongFormat13Encoding)
	if err != nil {
		t.Fatalf("parse format-13 wrong-encoding fixture: %v", err)
	}
	if _, lookupErr := wrongEncodingFont.GlyphIndex(0x1f600); lookupErr == nil {
		t.Fatal("accepted format 13 under Unicode encoding 4")
	}
	for _, scalar := range []rune{0x1f600, 0x1f601} {
		got, err := font13.GlyphIndex(scalar)
		if err != nil || got != 1 {
			t.Fatalf("format-13 GlyphIndex(%U) = %d, err=%v; want constant glyph 1", scalar, got, err)
		}
	}
	if got, err := font13.GlyphIndex(0x1f602); err != nil || got != 0 {
		t.Fatalf("format-13 unmapped scalar = %d, err=%v; want glyph zero", got, err)
	}

	fontBoth := makeFont(true)
	if got, err := fontBoth.GlyphIndex(0x1f600); err != nil || got != 2 {
		t.Fatalf("format-12/13 precedence = %d, err=%v; want format-12 glyph 2", got, err)
	}

	// Format 13 uses the same 12-byte group layout as format 12, but every
	// scalar in a group maps to one constant glyph. Validate the whole group,
	// not only the queried scalar.
	cmapOffset := int(font13.tables["cmap"].Offset)
	invalidCases := []struct {
		name   string
		mutate func([]byte)
	}{
		{"nonzero reserved field", func(b []byte) { binary.BigEndian.PutUint16(b[cmapOffset+12+2:], 1) }},
		{"nonzero language", func(b []byte) { binary.BigEndian.PutUint32(b[cmapOffset+12+8:], 1) }},
		{"truncated declared length", func(b []byte) { binary.BigEndian.PutUint32(b[cmapOffset+12+4:], 27) }},
		{"group count exceeds payload", func(b []byte) { binary.BigEndian.PutUint32(b[cmapOffset+12+12:], 2) }},
		{"reversed scalar range", func(b []byte) {
			binary.BigEndian.PutUint32(b[cmapOffset+12+16:], 0x1f602)
		}},
		{"range intersects surrogate block", func(b []byte) {
			binary.BigEndian.PutUint32(b[cmapOffset+12+16:], 0xd7ff)
			binary.BigEndian.PutUint32(b[cmapOffset+12+20:], 0xe000)
		}},
		{"range exceeds Unicode maximum", func(b []byte) {
			binary.BigEndian.PutUint32(b[cmapOffset+12+20:], 0x110000)
		}},
		{"glyph outside maxp domain", func(b []byte) {
			binary.BigEndian.PutUint32(b[cmapOffset+12+24:], 4)
		}},
	}
	for _, tc := range invalidCases {
		t.Run("format13 invalid/"+tc.name, func(t *testing.T) {
			malformed := append([]byte(nil), font13.data...)
			tc.mutate(malformed)
			badFont, parseErr := ParseFontContainer(malformed)
			if parseErr != nil {
				t.Fatalf("parse malformed format-13 container: %v", parseErr)
			}
			if _, lookupErr := badFont.GlyphIndex(0x1f600); lookupErr == nil {
				t.Fatal("accepted malformed format-13 group")
			}
		})
	}
}

func TestFontCmap14MapsDefaultAndNonDefaultVariationSequences(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	// FE0F: U+0041 is a default UVS and keeps its base glyph; U+0042
	// has an explicit non-default glyph. U+0043 is unsupported.
	format14 := make([]byte, 38)
	binary.BigEndian.PutUint16(format14, 14)
	binary.BigEndian.PutUint32(format14[2:], uint32(len(format14)))
	binary.BigEndian.PutUint32(format14[6:], 1)
	format14[10], format14[11], format14[12] = 0, 0xfe, 0x0f
	binary.BigEndian.PutUint32(format14[13:], 21) // default UVS table
	binary.BigEndian.PutUint32(format14[17:], 29) // non-default UVS table
	binary.BigEndian.PutUint32(format14[21:], 1)
	format14[25], format14[26], format14[27] = 0, 0, 'A'
	format14[28] = 0
	binary.BigEndian.PutUint32(format14[29:], 1)
	format14[33], format14[34], format14[35] = 0, 0, 'B'
	binary.BigEndian.PutUint16(format14[36:], 2)

	format12 := make([]byte, 28)
	binary.BigEndian.PutUint16(format12, 12)
	binary.BigEndian.PutUint32(format12[4:], uint32(len(format12)))
	binary.BigEndian.PutUint32(format12[12:], 1)
	binary.BigEndian.PutUint32(format12[16:], 'A')
	binary.BigEndian.PutUint32(format12[20:], 'C')
	binary.BigEndian.PutUint32(format12[24:], 1)

	cmap := make([]byte, 20)
	binary.BigEndian.PutUint16(cmap[2:], 2)
	binary.BigEndian.PutUint16(cmap[4:], 0)
	binary.BigEndian.PutUint16(cmap[6:], 5)
	binary.BigEndian.PutUint32(cmap[8:], 20)
	binary.BigEndian.PutUint16(cmap[12:], 3)
	binary.BigEndian.PutUint16(cmap[14:], 10)
	binary.BigEndian.PutUint32(cmap[16:], uint32(20+len(format14)))
	cmap = append(cmap, format14...)
	cmap = append(cmap, format12...)

	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse cmap format-14 fixture: %v", err)
	}

	// The format-14 lookup must enforce the same canonical encoding-record
	// ordering as the ordinary Unicode cmap lookup.
	unsortedDirectory := append([]byte(nil), data...)
	cmapOffset := int(binary.BigEndian.Uint32(unsortedDirectory[12+16*3+8:]))
	binary.BigEndian.PutUint16(unsortedDirectory[cmapOffset+4:], 3)
	binary.BigEndian.PutUint16(unsortedDirectory[cmapOffset+6:], 10)
	binary.BigEndian.PutUint16(unsortedDirectory[cmapOffset+12:], 0)
	binary.BigEndian.PutUint16(unsortedDirectory[cmapOffset+14:], 5)
	unsortedFont, err := ParseFontContainer(unsortedDirectory)
	if err != nil {
		t.Fatalf("parse font with unsorted cmap encoding records: %v", err)
	}
	if _, err := unsortedFont.GlyphIndexForVariation('A', 0xfe0f); err == nil {
		t.Fatal("accepted unsorted cmap encoding records during variation lookup")
	}

	for _, tc := range []struct {
		base, selector rune
		want           uint16
	}{
		{'A', 0xfe0f, 1}, // default UVS
		{'B', 0xfe0f, 2}, // non-default UVS
		{'C', 0xfe0f, 0}, // unsupported sequence
		{'A', 0xfe0e, 0}, // selector absent from format 14
	} {
		got, lookupErr := font.GlyphIndexForVariation(tc.base, tc.selector)
		if lookupErr != nil || got != tc.want {
			t.Fatalf("GlyphIndexForVariation(%U, %U) = %d, err=%v; want %d", tc.base, tc.selector, got, lookupErr, tc.want)
		}
	}
	if _, err := font.GlyphIndexForVariation('A', 'A'); err == nil {
		t.Fatal("accepted a non-variation-selector code point")
	}
	for _, tc := range []struct {
		name string
		base, selector rune
	}{
		{"negative base scalar", rune(-1), 0xfe0f},
		{"surrogate base scalar", rune(0xd800), 0xfe0f},
		{"base scalar above Unicode maximum", rune(0x110000), 0xfe0f},
		{"selector in BMP gap", 'A', 0xfe10},
		{"selector above supplementary range", 'A', 0xe01f0},
	} {
		t.Run("invalid input/"+tc.name, func(t *testing.T) {
			if _, err := font.GlyphIndexForVariation(tc.base, tc.selector); err == nil {
				t.Fatalf("accepted base=%U selector=%U", tc.base, tc.selector)
			}
		})
	}

	// The default UVS table ends where the non-default table begins. A
	// count that would read through that boundary must be rejected.
	malformed := append([]byte(nil), data...)
	cmapOffset = int(binary.BigEndian.Uint32(malformed[12+16*3+8:]))
	binary.BigEndian.PutUint32(malformed[cmapOffset+20+21:], 2)
	malformedFont, err := ParseFontContainer(malformed)
	if err != nil {
		t.Fatalf("parse font with malformed adjacent UVS payloads: %v", err)
	}
	if _, err := malformedFont.GlyphIndexForVariation('A', 0xfe0f); err == nil {
		t.Fatal("accepted a default UVS count that overlaps the next payload table")
	}

	// Even when both offsets are within the declared subtable, a distance
	// shorter than the four-byte payload header must not cause a slice panic.
	truncatedHeader := append([]byte(nil), data...)
	cmapOffset = int(binary.BigEndian.Uint32(truncatedHeader[12+16*3+8:]))
	binary.BigEndian.PutUint32(truncatedHeader[cmapOffset+20+17:], 23)
	truncatedFont, err := ParseFontContainer(truncatedHeader)
	if err != nil {
		t.Fatalf("parse font with truncated UVS payload header: %v", err)
	}
	if _, err := truncatedFont.GlyphIndexForVariation('A', 0xfe0f); err == nil {
		t.Fatal("accepted a UVS payload whose local boundary truncates its header")
	}

	// Distinct default and non-default UVS structures must not alias the
	// same byte range, even when that range can be interpreted both ways.
	aliasedPayload := append([]byte(nil), data...)
	cmapOffset = int(binary.BigEndian.Uint32(aliasedPayload[12+16*3+8:]))
	binary.BigEndian.PutUint32(aliasedPayload[cmapOffset+20+17:], 21)
	aliasedFont, err := ParseFontContainer(aliasedPayload)
	if err != nil {
		t.Fatalf("parse font with aliased UVS payload offsets: %v", err)
	}
	if _, err := aliasedFont.GlyphIndexForVariation('A', 0xfe0f); err == nil {
		t.Fatal("accepted aliased default and non-default UVS payload offsets")
	}

	// Multiple selectors may legally reference the same payload table.
	// Rebuild the format-14 subtable with two sorted selector records sharing
	// one default UVS payload, and shift the following format-12 subtable.
	sharedPayload := make([]byte, len(data)+2)
	cmapOffset = int(binary.BigEndian.Uint32(data[12+16*3+8:]))
	oldFormat14Start := cmapOffset + 20
	copy(sharedPayload, data[:oldFormat14Start])
	sharedFormat14 := make([]byte, 40)
	binary.BigEndian.PutUint16(sharedFormat14, 14)
	binary.BigEndian.PutUint32(sharedFormat14[2:], uint32(len(sharedFormat14)))
	binary.BigEndian.PutUint32(sharedFormat14[6:], 2)
	sharedFormat14[10], sharedFormat14[11], sharedFormat14[12] = 0, 0xfe, 0x0e
	binary.BigEndian.PutUint32(sharedFormat14[13:], 32)
	sharedFormat14[21], sharedFormat14[22], sharedFormat14[23] = 0, 0xfe, 0x0f
	binary.BigEndian.PutUint32(sharedFormat14[24:], 32)
	binary.BigEndian.PutUint32(sharedFormat14[32:], 1)
	sharedFormat14[36], sharedFormat14[37], sharedFormat14[38] = 0, 0, 'A'
	copy(sharedPayload[oldFormat14Start:], sharedFormat14)
	oldFormat12Start := cmapOffset + 20 + 38
	newFormat12Start := cmapOffset + 20 + 40
	copy(sharedPayload[newFormat12Start:], data[oldFormat12Start:])
	binary.BigEndian.PutUint32(sharedPayload[cmapOffset+16:], uint32(60))
	binary.BigEndian.PutUint32(sharedPayload[12+16*3+12:], uint32(len(sharedPayload)-cmapOffset))
	sharedFont, err := ParseFontContainer(sharedPayload)
	if err != nil {
		t.Fatalf("parse font with shared UVS payload: %v", err)
	}
	for _, selector := range []rune{0xfe0e, 0xfe0f} {
		got, lookupErr := sharedFont.GlyphIndexForVariation('A', selector)
		if lookupErr != nil || got != 1 {
			t.Fatalf("shared default UVS payload for selector %U = %d, err=%v; want 1", selector, got, lookupErr)
		}
	}

	// A scalar cannot be listed as both a default range and an explicit
	// non-default mapping for the same variation selector.
	overlap := append([]byte(nil), data...)
	cmapOffset = int(binary.BigEndian.Uint32(overlap[12+16*3+8:]))
	overlap[cmapOffset+20+33] = 0
	overlap[cmapOffset+20+34] = 0
	overlap[cmapOffset+20+35] = 'A'
	overlapFont, err := ParseFontContainer(overlap)
	if err != nil {
		t.Fatalf("parse font with overlapping UVS mappings: %v", err)
	}
	if _, err := overlapFont.GlyphIndexForVariation('A', 0xfe0f); err == nil {
		t.Fatal("accepted a scalar present in both default and non-default UVS tables")
	}
}

func TestFontCmap14RejectsOutOfRangeVariationGlyph(t *testing.T) {
	head := make([]byte, 20)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)

	format14 := make([]byte, 30)
	binary.BigEndian.PutUint16(format14, 14)
	binary.BigEndian.PutUint32(format14[2:], uint32(len(format14)))
	binary.BigEndian.PutUint32(format14[6:], 1)
	format14[10], format14[11], format14[12] = 0, 0xfe, 0x0f
	binary.BigEndian.PutUint32(format14[17:], 21)
	binary.BigEndian.PutUint32(format14[21:], 1)
	format14[25], format14[26], format14[27] = 0, 0, 'A'
	binary.BigEndian.PutUint16(format14[28:], 2) // GlyphCount is two, so glyph ID two is out of range.

	format12 := make([]byte, 28)
	binary.BigEndian.PutUint16(format12, 12)
	binary.BigEndian.PutUint32(format12[4:], uint32(len(format12)))
	binary.BigEndian.PutUint32(format12[12:], 1)
	binary.BigEndian.PutUint32(format12[16:], 'A')
	binary.BigEndian.PutUint32(format12[20:], 'A')
	binary.BigEndian.PutUint32(format12[24:], 1)

	cmap := make([]byte, 20)
	binary.BigEndian.PutUint16(cmap[2:], 2)
	binary.BigEndian.PutUint16(cmap[4:], 0)
	binary.BigEndian.PutUint16(cmap[6:], 5)
	binary.BigEndian.PutUint32(cmap[8:], 20)
	binary.BigEndian.PutUint16(cmap[12:], 3)
	binary.BigEndian.PutUint16(cmap[14:], 10)
	binary.BigEndian.PutUint32(cmap[16:], uint32(20+len(format14)))
	cmap = append(cmap, format14...)
	cmap = append(cmap, format12...)

	tables := []struct {
		tag  string
		data []byte
	}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"cmap", cmap}}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse malformed cmap format-14 fixture container: %v", err)
	}
	if _, err := font.GlyphIndexForVariation('A', 0xfe0f); err == nil {
		t.Fatal("accepted a truncated cmap format-14 non-default mapping table")
	}
}


// TestCompositeGlyphOutlineByteXYArgumentsAreSigned verifies that byte-sized
// component XY arguments are decoded as signed int8 offsets, including both
// representable extremes.
func TestCompositeGlyphOutlineByteXYArgumentsAreSigned(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)

	// Two on-curve points at (0,0) and (10,0).
	simple := make([]byte, 17)
	binary.BigEndian.PutUint16(simple, 1)
	binary.BigEndian.PutUint16(simple[10:], 1)
	simple[14], simple[15], simple[16] = 0x31, 0x33, 10

	for _, tc := range []struct {
		name string
		dx   byte
		dy   byte
		want [2]GlyphPoint
	}{
		{name: "minimum signed offsets", dx: 0x80, dy: 0x80, want: [2]GlyphPoint{{-128, -128, true}, {-118, -128, true}}},
		{name: "maximum signed offsets", dx: 0x7f, dy: 0x7f, want: [2]GlyphPoint{{127, 127, true}, {137, 127, true}}},
		{name: "mixed signed offsets", dx: 0x80, dy: 0x7f, want: [2]GlyphPoint{{-128, 127, true}, {-118, 127, true}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			composite := make([]byte, 16)
			binary.BigEndian.PutUint16(composite, 0xffff)
			binary.BigEndian.PutUint16(composite[10:], 0x0002) // byte-sized XY arguments
			binary.BigEndian.PutUint16(composite[12:], 0)
			composite[14], composite[15] = tc.dx, tc.dy
			glyf := append(append([]byte(nil), simple...), composite...)
			loca := make([]byte, 12)
			binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
			binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
			tables := []struct {
				tag  string
				data []byte
			}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
			data := make([]byte, 12+16*len(tables))
			copy(data, "OTTO")
			binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
			for i, table := range tables {
				offset := len(data)
				data = append(data, table.data...)
				entry := data[12+16*i : 12+16*(i+1)]
				copy(entry, table.tag)
				binary.BigEndian.PutUint32(entry[8:], uint32(offset))
				binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
			}
			font, err := ParseFontContainer(data)
			if err != nil {
				t.Fatalf("parse byte-argument fixture: %v", err)
			}
			outline, err := font.GlyphOutline(1)
			if err != nil {
				t.Fatalf("decode byte-argument composite: %v", err)
			}
			if len(outline.Contours) != 1 || len(outline.Contours[0]) != len(tc.want) {
				t.Fatalf("outline=%+v; want one two-point contour", outline.Contours)
			}
			for i, want := range tc.want {
				if got := outline.Contours[0][i]; got != want {
					t.Errorf("point %d=%+v; want %+v", i, got, want)
				}
			}
		})
	}
}


// TestCompositeGlyphOutlineWordXYArgumentsAreSigned covers both int16
// boundaries and mixed-sign word arguments in composite glyph records.
func TestCompositeGlyphOutlineWordXYArgumentsAreSigned(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)

	// Two on-curve points at (0,0) and (10,0).
	simple := make([]byte, 17)
	binary.BigEndian.PutUint16(simple, 1)
	binary.BigEndian.PutUint16(simple[10:], 1)
	simple[14], simple[15], simple[16] = 0x31, 0x33, 10

	for _, tc := range []struct {
		name string
		dx   int16
		dy   int16
		want [2]GlyphPoint
	}{
		{name: "minimum signed offsets", dx: -32768, dy: -32768, want: [2]GlyphPoint{{-32768, -32768, true}, {-32758, -32768, true}}},
		{name: "maximum signed offsets", dx: 32767, dy: 32767, want: [2]GlyphPoint{{32767, 32767, true}, {32777, 32767, true}}},
		{name: "mixed signed offsets", dx: -32768, dy: 32767, want: [2]GlyphPoint{{-32768, 32767, true}, {-32758, 32767, true}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			composite := make([]byte, 18)
			binary.BigEndian.PutUint16(composite, 0xffff)
			binary.BigEndian.PutUint16(composite[10:], 0x0003) // word-sized XY arguments
			binary.BigEndian.PutUint16(composite[12:], 0)
			binary.BigEndian.PutUint16(composite[14:], uint16(tc.dx))
			binary.BigEndian.PutUint16(composite[16:], uint16(tc.dy))
			glyf := append(append([]byte(nil), simple...), composite...)
			loca := make([]byte, 12)
			binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
			binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
			tables := []struct {
				tag  string
				data []byte
			}{{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf}}
			data := make([]byte, 12+16*len(tables))
			copy(data, "OTTO")
			binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
			for i, table := range tables {
				offset := len(data)
				data = append(data, table.data...)
				entry := data[12+16*i : 12+16*(i+1)]
				copy(entry, table.tag)
				binary.BigEndian.PutUint32(entry[8:], uint32(offset))
				binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
			}
			font, err := ParseFontContainer(data)
			if err != nil {
				t.Fatalf("parse word-argument fixture: %v", err)
			}
			outline, err := font.GlyphOutline(1)
			if err != nil {
				t.Fatalf("decode word-argument composite: %v", err)
			}
			if len(outline.Contours) != 1 || len(outline.Contours[0]) != len(tc.want) {
				t.Fatalf("outline=%+v; want one two-point contour", outline.Contours)
			}
			for i, want := range tc.want {
				if got := outline.Contours[0][i]; got != want {
					t.Errorf("point %d=%+v; want %+v", i, got, want)
				}
			}
		})
	}
}

// TestCompositeGlyphOutlineExpandedPointBudgetBoundary distinguishes an
// exact shared allocation-budget fit from the first over-budget expansion.
// Each leaf contributes 65,536 decoded points and the composite allocates a
// second transformed copy, so eight components consume exactly 1<<20 points.
func TestCompositeGlyphOutlineExpandedPointBudgetBoundary(t *testing.T) {
 makeFont := func(componentCount int) *FontContainer {
  const leafPoints = 65536
  simple := make([]byte, 10+4+512+leafPoints)
  binary.BigEndian.PutUint16(simple, 1)
  binary.BigEndian.PutUint16(simple[10:], leafPoints-1)
  pos := 14
  for i := 0; i < leafPoints/256; i++ {
   simple[pos] = 0x2b // on-curve, short X, unchanged Y, repeat flag
   simple[pos+1] = 255
   pos += 2
  }
  for i := 0; i < leafPoints; i++ {
   simple[pos+i] = 1
  }

  composite := make([]byte, 10+componentCount*6)
  binary.BigEndian.PutUint16(composite, 0xffff)
  pos = 10
  for i := 0; i < componentCount; i++ {
   flags := uint16(0x22) // XY byte arguments and another component follows
   if i == componentCount-1 {
    flags = 0x02 // final component
   }
   binary.BigEndian.PutUint16(composite[pos:], flags)
   binary.BigEndian.PutUint16(composite[pos+2:], 0)
   pos += 6 // zero-valued byte arguments
  }

  glyf := append(append([]byte(nil), simple...), composite...)
  head := make([]byte, 54)
  binary.BigEndian.PutUint16(head[18:], 1000)
  binary.BigEndian.PutUint16(head[50:], 1)
  hhea := make([]byte, 10)
  maxp := make([]byte, 6)
  binary.BigEndian.PutUint16(maxp[4:], 2)
  loca := make([]byte, 12)
  binary.BigEndian.PutUint32(loca[4:], uint32(len(simple)))
  binary.BigEndian.PutUint32(loca[8:], uint32(len(glyf)))
  tables := []struct {
   tag string
   data []byte
  }{
   {"head", head}, {"hhea", hhea}, {"maxp", maxp},
   {"loca", loca}, {"glyf", glyf},
  }
  data := make([]byte, 12+16*len(tables))
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
  for i, table := range tables {
   offset := len(data)
   data = append(data, table.data...)
   entry := data[12+16*i : 12+16*(i+1)]
   copy(entry, table.tag)
   binary.BigEndian.PutUint32(entry[8:], uint32(offset))
   binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
  }
  font, err := ParseFontContainer(data)
  if err != nil {
   t.Fatalf("parse %d-component point-budget fixture: %v", componentCount, err)
  }
  return font
 }

 for _, tc := range []struct {
  name string
  components int
  wantError bool
 }{
  {"exact expanded allocation budget", 8, false},
  {"one component over expanded allocation budget", 9, true},
 } {
  t.Run(tc.name, func(t *testing.T) {
   _, err := makeFont(tc.components).GlyphOutline(1)
   if (err != nil) != tc.wantError {
    t.Fatalf("GlyphOutline with %d components error = %v; wantError %v", tc.components, err, tc.wantError)
   }
  })
 }
}

func TestCompositeGlyphOutlineNestedComponentBudgetBoundary(t *testing.T) {
 makeComposite := func(child uint16, count int) []byte {
  glyph := make([]byte, 10+count*6)
  binary.BigEndian.PutUint16(glyph, 0xffff)
  pos := 10
  for i := 0; i < count; i++ {
   flags := uint16(0x22) // XY byte arguments and another component follows
   if i == count-1 {
    flags = 0x02
   }
   binary.BigEndian.PutUint16(glyph[pos:], flags)
   binary.BigEndian.PutUint16(glyph[pos+2:], child)
   pos += 6
  }
  return glyph
 }

 makeFont := func(rootComponents int) *FontContainer {
  // Glyph zero is empty. Glyph one has three references to glyph zero;
  // glyph two repeats glyph one. The shared budget must count nested
  // component records, not just the root glyph's direct components.
  nested := makeComposite(0, 3)
  root := makeComposite(1, rootComponents)
  glyf := append(append([]byte(nil), nested...), root...)
  head := make([]byte, 54)
  binary.BigEndian.PutUint16(head[18:], 1000)
  binary.BigEndian.PutUint16(head[50:], 1)
  hhea := make([]byte, 10)
  maxp := make([]byte, 6)
  binary.BigEndian.PutUint16(maxp[4:], 3)
  loca := make([]byte, 16)
  binary.BigEndian.PutUint32(loca[8:], uint32(len(nested)))
  binary.BigEndian.PutUint32(loca[12:], uint32(len(glyf)))
  tables := []struct {
   tag string
   data []byte
  }{
   {"head", head}, {"hhea", hhea}, {"maxp", maxp},
   {"loca", loca}, {"glyf", glyf},
  }
  data := make([]byte, 12+16*len(tables))
  copy(data, "OTTO")
  binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
  for i, table := range tables {
   offset := len(data)
   data = append(data, table.data...)
   entry := data[12+16*i : 12+16*(i+1)]
   copy(entry, table.tag)
   binary.BigEndian.PutUint32(entry[8:], uint32(offset))
   binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
  }
  font, err := ParseFontContainer(data)
  if err != nil {
   t.Fatalf("parse nested component-budget fixture: %v", err)
  }
  return font
 }

 for _, tc := range []struct {
  name string
  rootComponents int
  wantError bool
 }{
  {"nested components exactly reach shared limit", 1024, false},
  {"nested components exceed shared limit", 1025, true},
 } {
  t.Run(tc.name, func(t *testing.T) {
   _, err := makeFont(tc.rootComponents).GlyphOutline(2)
   if (err != nil) != tc.wantError {
    t.Fatalf("GlyphOutline with %d root components error = %v; wantError %v", tc.rootComponents, err, tc.wantError)
   }
  })
 }
}

func TestCompositeGlyphOutlineRejectsCycles(t *testing.T) {
	makeFont := func(firstChild, secondChild uint16) *FontContainer {
		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1) // long loca offsets
		hhea := make([]byte, 10)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 3)

		makeComposite := func(child uint16) []byte {
			glyph := make([]byte, 16)
			binary.BigEndian.PutUint16(glyph, 0xffff)
			binary.BigEndian.PutUint16(glyph[10:], 0x0002) // byte-sized XY arguments
			binary.BigEndian.PutUint16(glyph[12:], child)
			return glyph
		}
		first := makeComposite(firstChild)
		second := makeComposite(secondChild)
		glyf := append(append([]byte(nil), first...), second...)
		loca := make([]byte, 16)
		binary.BigEndian.PutUint32(loca[8:], uint32(len(first)))
		binary.BigEndian.PutUint32(loca[12:], uint32(len(glyf)))

		tables := []struct {
			tag  string
			data []byte
		}{
			{"head", head}, {"hhea", hhea}, {"maxp", maxp},
			{"loca", loca}, {"glyf", glyf},
		}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(data)
		if err != nil {
			t.Fatalf("parse cyclic composite fixture: %v", err)
		}
		return font
	}

	for _, tc := range []struct {
		name         string
		firstChild   uint16
		secondChild  uint16
	}{
		{name: "self-referencing component", firstChild: 1, secondChild: 0},
		{name: "two-glyph cycle", firstChild: 2, secondChild: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := makeFont(tc.firstChild, tc.secondChild).GlyphOutline(1); err == nil {
				t.Fatal("accepted a cyclic composite glyph reference")
			}
		})
	}
}

func TestCompositeGlyphOutlineAllowsSharedSubcomponents(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1) // long loca offsets
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	// A two-point simple glyph is shared by two intermediate composites.
	leaf := make([]byte, 17)
	binary.BigEndian.PutUint16(leaf, 1) // one contour, ending at point 1
	binary.BigEndian.PutUint16(leaf[10:], 1)
	leaf[14], leaf[15], leaf[16] = 0x31, 0x33, 10

	makeComposite := func(children ...uint16) []byte {
		glyph := make([]byte, 10+6*len(children))
		binary.BigEndian.PutUint16(glyph, 0xffff)
		pos := 10
		for i, child := range children {
			flags := uint16(0x22) // XY byte arguments; another component follows.
			if i == len(children)-1 {
				flags = 0x02 // final component
			}
			binary.BigEndian.PutUint16(glyph[pos:], flags)
			binary.BigEndian.PutUint16(glyph[pos+2:], child)
			pos += 6 // zero-valued byte arguments are already present.
		}
		return glyph
	}
	first := makeComposite(0)
	second := makeComposite(0)
	root := makeComposite(1, 2)
	glyphs := [][]byte{leaf, first, second, root}
	glyf := make([]byte, 0)
	loca := make([]byte, 4*(len(glyphs)+1))
	for i, glyph := range glyphs {
		binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
		glyf = append(glyf, glyph...)
	}
	binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"loca", loca}, {"glyf", glyf},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse shared-component fixture: %v", err)
	}
	outline, err := font.GlyphOutline(3)
	if err != nil {
		t.Fatalf("accepted acyclic shared subcomponent graph: %v", err)
	}
	if len(outline.Contours) != 2 {
		t.Fatalf("shared subcomponent produced %d contours, want 2", len(outline.Contours))
	}
	for i, contour := range outline.Contours {
		if len(contour) != 2 || contour[0] != (GlyphPoint{0, 0, true}) ||
			contour[1] != (GlyphPoint{10, 0, true}) {
			t.Fatalf("shared subcomponent contour %d = %+v, want two original points", i, contour)
		}
	}
}

func TestCompositeGlyphOutlineRejectsOutOfRangeComponentGlyph(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1) // long loca offsets
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 2)

	// Glyph 1 is composite, but its component ID is exactly maxp.numGlyphs.
	composite := make([]byte, 16)
	binary.BigEndian.PutUint16(composite, 0xffff)
	binary.BigEndian.PutUint16(composite[10:], 0x0002) // byte-sized XY arguments
	binary.BigEndian.PutUint16(composite[12:], 2)

	loca := make([]byte, 12)
	binary.BigEndian.PutUint32(loca[8:], uint32(len(composite)))
	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"loca", loca}, {"glyf", composite},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse out-of-range component fixture: %v", err)
	}
	if _, err := font.GlyphOutline(1); err == nil {
		t.Fatal("accepted component glyph ID equal to maxp.numGlyphs")
	}
}

func TestCompositeGlyphOutlineSkipsEmptyComponentAndContinues(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1) // long loca offsets
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 3)

	// Glyph 0 is intentionally empty. Glyph 1 is a one-contour simple glyph.
	leaf := make([]byte, 17)
	binary.BigEndian.PutUint16(leaf, 1)
	binary.BigEndian.PutUint16(leaf[10:], 1)
	leaf[14], leaf[15], leaf[16] = 0x31, 0x33, 10

	// The composite references the empty glyph first and the drawable glyph second.
	root := make([]byte, 22)
	binary.BigEndian.PutUint16(root, 0xffff)
	binary.BigEndian.PutUint16(root[10:], 0x22) // more components, XY byte args
	binary.BigEndian.PutUint16(root[12:], 0)
	binary.BigEndian.PutUint16(root[16:], 0x02) // final component, XY byte args
	binary.BigEndian.PutUint16(root[18:], 1)

	glyphs := [][]byte{nil, leaf, root}
	glyf := make([]byte, 0)
	loca := make([]byte, 4*(len(glyphs)+1))
	for i, glyph := range glyphs {
		binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
		glyf = append(glyf, glyph...)
	}
	binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"loca", loca}, {"glyf", glyf},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse empty-component fixture: %v", err)
	}
	outline, err := font.GlyphOutline(2)
	if err != nil {
		t.Fatalf("accepted empty component followed by drawable component: %v", err)
	}
	if len(outline.Contours) != 1 || len(outline.Contours[0]) != 2 {
		t.Fatalf("outline after empty component = %+v, want one two-point contour", outline)
	}
	if outline.Contours[0][0] != (GlyphPoint{0, 0, true}) ||
		outline.Contours[0][1] != (GlyphPoint{10, 0, true}) {
		t.Fatalf("drawable component points = %+v, want original leaf coordinates", outline.Contours[0])
	}
}

func TestCompositeGlyphOutlineRejectsPointAttachmentToEmptyComponent(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 3)

	leaf := make([]byte, 17)
	binary.BigEndian.PutUint16(leaf, 1)
	binary.BigEndian.PutUint16(leaf[10:], 1)
	leaf[14], leaf[15], leaf[16] = 0x31, 0x33, 10

	// The first component contributes a parent point. The second component
	// references an empty glyph and attempts to attach its nonexistent point 0.
	root := make([]byte, 24)
	binary.BigEndian.PutUint16(root, 0xffff)
	binary.BigEndian.PutUint16(root[10:], 0x22) // more components, XY byte args
	binary.BigEndian.PutUint16(root[12:], 1)
	binary.BigEndian.PutUint16(root[16:], 0x01) // point arguments, word-sized
	binary.BigEndian.PutUint16(root[18:], 0)
	binary.BigEndian.PutUint16(root[20:], 0)
	binary.BigEndian.PutUint16(root[22:], 0)

	glyphs := [][]byte{nil, leaf, root}
	glyf := make([]byte, 0)
	loca := make([]byte, 4*(len(glyphs)+1))
	for i, glyph := range glyphs {
		binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
		glyf = append(glyf, glyph...)
	}
	binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"loca", loca}, {"glyf", glyf},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse empty point-attachment fixture: %v", err)
	}
	if _, err := font.GlyphOutline(2); err == nil {
		t.Fatal("accepted point attachment to an empty component with no child points")
	}
}

func TestCompositeGlyphOutlineRejectsPointAttachmentToEmptyParent(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 3)

	leaf := make([]byte, 17)
	binary.BigEndian.PutUint16(leaf, 1)
	binary.BigEndian.PutUint16(leaf[10:], 1)
	leaf[14], leaf[15], leaf[16] = 0x31, 0x33, 10

	// The first component is empty and contributes no parent points. The
	// second component has a valid child point but requests parent point 0.
	root := make([]byte, 24)
	binary.BigEndian.PutUint16(root, 0xffff)
	binary.BigEndian.PutUint16(root[10:], 0x22) // more components, XY byte args
	binary.BigEndian.PutUint16(root[12:], 0)
	binary.BigEndian.PutUint16(root[16:], 0x01) // point arguments, word-sized
	binary.BigEndian.PutUint16(root[18:], 1)
	binary.BigEndian.PutUint16(root[20:], 0)
	binary.BigEndian.PutUint16(root[22:], 0)

	glyphs := [][]byte{nil, leaf, root}
	glyf := make([]byte, 0)
	loca := make([]byte, 4*(len(glyphs)+1))
	for i, glyph := range glyphs {
		binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
		glyf = append(glyf, glyph...)
	}
	binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"loca", loca}, {"glyf", glyf},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse empty parent fixture: %v", err)
	}
	if _, err := font.GlyphOutline(2); err == nil {
		t.Fatal("accepted point attachment to a parent with no accumulated points")
	}
}

func TestCompositeGlyphOutlinePointAttachmentIgnoresEmptyComponents(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	leaf := make([]byte, 17)
	binary.BigEndian.PutUint16(leaf, 1)
	binary.BigEndian.PutUint16(leaf[10:], 1)
	leaf[14], leaf[15], leaf[16] = 0x31, 0x33, 10

	// Empty component, then a two-point contour, then a second contour
	// attached to point 1 of the accumulated parent outline.
	root := make([]byte, 30)
	binary.BigEndian.PutUint16(root, 0xffff)
	binary.BigEndian.PutUint16(root[10:], 0x22) // more components, XY byte args
	binary.BigEndian.PutUint16(root[12:], 0)
	binary.BigEndian.PutUint16(root[16:], 0x22)
	binary.BigEndian.PutUint16(root[18:], 1)
	binary.BigEndian.PutUint16(root[22:], 0x01) // point arguments, word-sized
	binary.BigEndian.PutUint16(root[24:], 2)
	binary.BigEndian.PutUint16(root[26:], 1) // parent point 1
	binary.BigEndian.PutUint16(root[28:], 0) // child point 0

	glyphs := [][]byte{nil, leaf, leaf, root}
	glyf := make([]byte, 0)
	loca := make([]byte, 4*(len(glyphs)+1))
	for i, glyph := range glyphs {
		binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
		glyf = append(glyf, glyph...)
	}
	binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"loca", loca}, {"glyf", glyf},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse empty-component point-index fixture: %v", err)
	}
	outline, err := font.GlyphOutline(3)
	if err != nil {
		t.Fatalf("point attachment after empty component failed: %v", err)
	}
	if len(outline.Contours) != 2 {
		t.Fatalf("contour count = %d, want 2", len(outline.Contours))
	}
	if got := outline.Contours[1][0]; got != (GlyphPoint{10, 0, true}) {
		t.Fatalf("attached contour first point = %+v, want (10, 0, on-curve)", got)
	}
	if got := outline.Contours[1][1]; got != (GlyphPoint{20, 0, true}) {
		t.Fatalf("attached contour second point = %+v, want (20, 0, on-curve)", got)
	}
}

func TestCompositeGlyphOutlinePointAttachmentUsesTransformedParentAfterEmptyComponent(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	leaf := make([]byte, 17)
	binary.BigEndian.PutUint16(leaf, 1)
	binary.BigEndian.PutUint16(leaf[10:], 1)
	leaf[14], leaf[15], leaf[16] = 0x31, 0x33, 10

	// The root skips an empty component, scales glyph 1 by 2, then attaches
	// glyph 2's point 0 to point 1 of that transformed accumulated contour.
	root := make([]byte, 34)
	binary.BigEndian.PutUint16(root, 0xffff)
	binary.BigEndian.PutUint16(root[10:], 0x22) // more components, byte XY args
	binary.BigEndian.PutUint16(root[12:], 0)
	binary.BigEndian.PutUint16(root[16:], 0x2b) // more, word XY args, uniform scale
	binary.BigEndian.PutUint16(root[18:], 1)
	binary.BigEndian.PutUint16(root[20:], 0)
	binary.BigEndian.PutUint16(root[22:], 0)
	binary.BigEndian.PutUint16(root[24:], 32767) // scale ~= 2.0 (largest positive F2Dot14)
	binary.BigEndian.PutUint16(root[26:], 0x01)  // word point arguments
	binary.BigEndian.PutUint16(root[28:], 2)
	binary.BigEndian.PutUint16(root[30:], 1) // parent point 1
	binary.BigEndian.PutUint16(root[32:], 0) // child point 0

	glyphs := [][]byte{nil, leaf, leaf, root}
	glyf := make([]byte, 0)
	loca := make([]byte, 4*(len(glyphs)+1))
	for i, glyph := range glyphs {
		binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
		glyf = append(glyf, glyph...)
	}
	binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"loca", loca}, {"glyf", glyf},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse transformed-parent attachment fixture: %v", err)
	}
	outline, err := font.GlyphOutline(3)
	if err != nil {
		t.Fatalf("point attachment after transformed component failed: %v", err)
	}
	if len(outline.Contours) != 2 {
		t.Fatalf("contour count = %d, want 2", len(outline.Contours))
	}
	if got := outline.Contours[1][0]; got != (GlyphPoint{20, 0, true}) {
		t.Fatalf("attached contour first point = %+v, want (20, 0, on-curve)", got)
	}
	if got := outline.Contours[1][1]; got != (GlyphPoint{30, 0, true}) {
		t.Fatalf("attached contour second point = %+v, want (30, 0, on-curve)", got)
	}
}


func TestCompositeGlyphOutlinePointAttachmentUsesTransformedChildAndParentPoints(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	leaf := make([]byte, 17)
	binary.BigEndian.PutUint16(leaf, 1)
	binary.BigEndian.PutUint16(leaf[10:], 1)
	leaf[14], leaf[15], leaf[16] = 0x31, 0x33, 10

	// The first component is scaled by 2. The second is scaled by 1/2
	// before its point 0 is attached to point 1 of the accumulated parent.
	root := make([]byte, 26)
	binary.BigEndian.PutUint16(root, 0xffff)
	binary.BigEndian.PutUint16(root[10:], 0x2a) // more, byte XY args, uniform scale
	binary.BigEndian.PutUint16(root[12:], 1)
	binary.BigEndian.PutUint16(root[16:], 32767) // scale ~= 2.0 (largest positive F2Dot14)
	binary.BigEndian.PutUint16(root[18:], 0x09)  // word point args, uniform scale
	binary.BigEndian.PutUint16(root[20:], 2)
	binary.BigEndian.PutUint16(root[22:], 1) // parent point 1
	binary.BigEndian.PutUint16(root[24:], 0) // child point 0
	// The child transform follows its arguments in the component record.
	root = append(root, 0x20, 0x00) // scale = 1/2

	glyphs := [][]byte{nil, leaf, leaf, root}
	glyf := make([]byte, 0)
	loca := make([]byte, 4*(len(glyphs)+1))
	for i, glyph := range glyphs {
		binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
		glyf = append(glyf, glyph...)
	}
	binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"loca", loca}, {"glyf", glyf},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse transformed-child attachment fixture: %v", err)
	}
	outline, err := font.GlyphOutline(3)
	if err != nil {
		t.Fatalf("point attachment with transformed child failed: %v", err)
	}
	if len(outline.Contours) != 2 {
		t.Fatalf("contour count = %d, want 2", len(outline.Contours))
	}
	if got := outline.Contours[1][0]; got != (GlyphPoint{20, 0, true}) {
		t.Fatalf("attached contour first point = %+v, want (20, 0, on-curve)", got)
	}
	if got := outline.Contours[1][1]; got != (GlyphPoint{25, 0, true}) {
		t.Fatalf("attached contour second point = %+v, want (25, 0, on-curve)", got)
	}
}


func TestCompositeGlyphOutlinePointAttachmentUsesTwoByTwoComponentTransforms(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1)
	hhea := make([]byte, 10)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)

	leaf := make([]byte, 17)
	binary.BigEndian.PutUint16(leaf, 1)
	binary.BigEndian.PutUint16(leaf[10:], 1)
	leaf[14], leaf[15], leaf[16] = 0x31, 0x33, 10

	// Parent matrix maps (10, 0) to (20, 10). The child matrix maps
	// (10, 0) to (5, 5); point 0 is attached to the transformed parent
	// point 1, so its second point must end at (25, 15).
	root := make([]byte, 40)
	binary.BigEndian.PutUint16(root, 0xffff)
	binary.BigEndian.PutUint16(root[10:], 0xa2) // more, byte XY args, 2x2 transform
	binary.BigEndian.PutUint16(root[12:], 1)
	root[14], root[15] = 0, 0
	binary.BigEndian.PutUint16(root[16:], 32767) // a ~= 2.0 (largest positive F2Dot14)
	binary.BigEndian.PutUint16(root[18:], 16384) // b = 1
	binary.BigEndian.PutUint16(root[20:], 0)     // c = 0
	binary.BigEndian.PutUint16(root[22:], 16384) // d = 1
	binary.BigEndian.PutUint16(root[24:], 0x81)  // word point args, 2x2 transform
	binary.BigEndian.PutUint16(root[26:], 2)
	binary.BigEndian.PutUint16(root[28:], 1)    // parent point 1
	binary.BigEndian.PutUint16(root[30:], 0)    // child point 0
	binary.BigEndian.PutUint16(root[32:], 8192) // a = 1/2
	binary.BigEndian.PutUint16(root[34:], 8192) // b = 1/2
	binary.BigEndian.PutUint16(root[36:], 4096) // c = 1/4
	binary.BigEndian.PutUint16(root[38:], 16384) // d = 1

	glyphs := [][]byte{nil, leaf, leaf, root}
	glyf := make([]byte, 0)
	loca := make([]byte, 4*(len(glyphs)+1))
	for i, glyph := range glyphs {
		binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
		glyf = append(glyf, glyph...)
	}
	binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"loca", loca}, {"glyf", glyf},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse two-by-two attachment fixture: %v", err)
	}
	outline, err := font.GlyphOutline(3)
	if err != nil {
		t.Fatalf("point attachment with two-by-two transforms failed: %v", err)
	}
	if len(outline.Contours) != 2 {
		t.Fatalf("contour count = %d, want 2", len(outline.Contours))
	}
	if got := outline.Contours[1][0]; got != (GlyphPoint{20, 10, true}) {
		t.Fatalf("attached contour first point = %+v, want (20, 10, on-curve)", got)
	}
	if got := outline.Contours[1][1]; got != (GlyphPoint{25, 15, true}) {
		t.Fatalf("attached contour second point = %+v, want (25, 15, on-curve)", got)
	}
}

func TestCompositeGlyphOutlineAggregatesMaxpLimitsAcrossComponents(t *testing.T) {
	makeFont := func(maxPoints, maxContours uint16, nested bool) *FontContainer {
		// Glyph zero is a one-point, one-contour simple glyph. Glyph one
		// references it twice; glyph two optionally wraps glyph one to verify
		// that limits are applied to the fully expanded nested outline.
		simple := make([]byte, 15)
		binary.BigEndian.PutUint16(simple, 1)
		binary.BigEndian.PutUint16(simple[10:], 0)
		binary.BigEndian.PutUint16(simple[12:], 0)
		simple[14] = 0x31 // on-curve, zero x/y delta

		makeComponentRecord := func(glyph uint16, more bool) []byte {
			record := make([]byte, 8)
			flags := uint16(0x0003) // words + XY arguments
			if more {
				flags |= 0x0020
			}
			binary.BigEndian.PutUint16(record, flags)
			binary.BigEndian.PutUint16(record[2:], glyph)
			// The two signed XY arguments at bytes 4..7 are zero.
			return record
		}
		makeComposite := func(records ...[]byte) []byte {
			glyph := make([]byte, 10)
			binary.BigEndian.PutUint16(glyph, 0xffff) // composite glyph header
			for _, record := range records {
				glyph = append(glyph, record...)
			}
			return glyph
		}
		composite := makeComposite(makeComponentRecord(0, true), makeComponentRecord(0, false))
		glyphs := [][]byte{simple, composite}
		if nested {
			glyphs = append(glyphs, makeComposite(makeComponentRecord(1, false)))
		}

		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1)
		hhea := make([]byte, 10)
		maxp := make([]byte, 32)
		binary.BigEndian.PutUint32(maxp, 0x00010000)
		binary.BigEndian.PutUint16(maxp[4:], uint16(len(glyphs)))
		binary.BigEndian.PutUint16(maxp[10:], maxPoints)
		binary.BigEndian.PutUint16(maxp[12:], maxContours)
		binary.BigEndian.PutUint16(maxp[28:], 2)
		binary.BigEndian.PutUint16(maxp[30:], 2)

		loca := make([]byte, 4*(len(glyphs)+1))
		glyf := make([]byte, 0, len(simple)+len(composite)+18)
		for i, glyphData := range glyphs {
			// TrueType glyf records begin on two-byte boundaries. The simple
			// one-point fixture is 15 bytes, so pad it before recording the
			// following composite glyph's loca offset.
			if len(glyf)&1 != 0 {
				glyf = append(glyf, 0)
			}
			binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
			glyf = append(glyf, glyphData...)
		}
		binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

		tables := []struct { tag string; data []byte }{
			{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf},
		}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(data)
		if err != nil { t.Fatalf("parse aggregate maxp fixture: %v", err) }
		return font
	}

	for _, nested := range []bool{false, true} {
		name, glyph := "multiple components", uint16(1)
		if nested { name, glyph = "nested composite", 2 }
		t.Run(name+"/exact point and contour limits", func(t *testing.T) {
			outline, err := makeFont(2, 2, nested).GlyphOutline(glyph)
			if err != nil { t.Fatalf("rejected outline at aggregate maxp limits: %v", err) }
			if len(outline.Contours) != 2 || len(outline.Contours[0]) != 1 || len(outline.Contours[1]) != 1 {
				t.Fatalf("outline has %d contours; want two one-point contours", len(outline.Contours))
			}
		})
		t.Run(name+"/point limit exceeded", func(t *testing.T) {
			if _, err := makeFont(1, 2, nested).GlyphOutline(glyph); err == nil {
				t.Fatal("accepted expanded outline exceeding maxp.maxCompositePoints")
			}
		})
		t.Run(name+"/contour limit exceeded", func(t *testing.T) {
			if _, err := makeFont(2, 1, nested).GlyphOutline(glyph); err == nil {
				t.Fatal("accepted expanded outline exceeding maxp.maxCompositeContours")
			}
		})
	}
}

func TestCompositeGlyphOutlineMaxpComponentDepthLongChain(t *testing.T) {
	makeFont := func(maxDepth uint16, compositeDepth int) *FontContainer {
		simple := make([]byte, 15)
		binary.BigEndian.PutUint16(simple, 1)
		binary.BigEndian.PutUint16(simple[10:], 0)
		binary.BigEndian.PutUint16(simple[12:], 0)
		simple[14] = 0x31

		glyphs := make([][]byte, compositeDepth+1)
		glyphs[0] = simple
		for glyph := 1; glyph <= compositeDepth; glyph++ {
			child := uint16(glyph + 1)
			if glyph == compositeDepth { child = 0 }
			composite := make([]byte, 18)
			binary.BigEndian.PutUint16(composite, 0xffff)
			binary.BigEndian.PutUint16(composite[10:], 0x0003)
			binary.BigEndian.PutUint16(composite[12:], child)
			glyphs[glyph] = composite
		}

		head := make([]byte, 54)
		binary.BigEndian.PutUint16(head[18:], 1000)
		binary.BigEndian.PutUint16(head[50:], 1)
		hhea := make([]byte, 10)
		maxp := make([]byte, 32)
		binary.BigEndian.PutUint32(maxp, 0x00010000)
		binary.BigEndian.PutUint16(maxp[4:], uint16(len(glyphs)))
		binary.BigEndian.PutUint16(maxp[10:], 1) // one expanded point
		binary.BigEndian.PutUint16(maxp[12:], 1) // one expanded contour
		binary.BigEndian.PutUint16(maxp[28:], 1)
		binary.BigEndian.PutUint16(maxp[30:], maxDepth)

		loca := make([]byte, 4*(len(glyphs)+1))
		glyf := make([]byte, 0, len(simple)+18*compositeDepth)
		for i, glyph := range glyphs {
			// Keep each glyph start two-byte aligned, including the first
			// composite after the 15-byte simple-glyph fixture.
			if len(glyf)&1 != 0 {
				glyf = append(glyf, 0)
			}
			binary.BigEndian.PutUint32(loca[4*i:], uint32(len(glyf)))
			glyf = append(glyf, glyph...)
		}
		binary.BigEndian.PutUint32(loca[4*len(glyphs):], uint32(len(glyf)))

		tables := []struct{ tag string; data []byte }{
			{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"loca", loca}, {"glyf", glyf},
		}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(data)
		if err != nil { t.Fatalf("parse maxp depth-chain fixture: %v", err) }
		return font
	}

	const chainDepth = 4
	t.Run("exact declared depth", func(t *testing.T) {
		outline, err := makeFont(chainDepth, chainDepth).GlyphOutline(1)
		if err != nil { t.Fatalf("rejected component chain at maxp.maxComponentDepth: %v", err) }
		if len(outline.Contours) != 1 || len(outline.Contours[0]) != 1 {
			t.Fatalf("expanded outline = %+v; want one contour with one point", outline)
		}
	})
	t.Run("one level beyond declared depth", func(t *testing.T) {
		if _, err := makeFont(chainDepth-1, chainDepth).GlyphOutline(1); err == nil {
			t.Fatal("accepted component chain deeper than maxp.maxComponentDepth")
		}
	})
	t.Run("zero declared depth", func(t *testing.T) {
		if _, err := makeFont(0, 1).GlyphOutline(1); err == nil {
			t.Fatal("accepted a composite with maxp.maxComponentDepth set to zero")
		}
	})
}


func TestFontGlyphVerticalOriginY(t *testing.T) {
	makeFont := func(vorg []byte) *FontContainer {
		head := make([]byte, 20)
		binary.BigEndian.PutUint16(head[18:], 1000)
		hhea := make([]byte, 10)
		maxp := make([]byte, 6)
		binary.BigEndian.PutUint16(maxp[4:], 4)
		tables := []struct{ tag string; data []byte }{
			{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"VORG", vorg},
		}
		data := make([]byte, 12+16*len(tables))
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
		for i, table := range tables {
			offset := len(data)
			data = append(data, table.data...)
			entry := data[12+16*i : 12+16*(i+1)]
			copy(entry, table.tag)
			binary.BigEndian.PutUint32(entry[8:], uint32(offset))
			binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
		}
		font, err := ParseFontContainer(data)
		if err != nil { t.Fatalf("parse VORG fixture: %v", err) }
		return font
	}
	vorg := make([]byte, 16)
	binary.BigEndian.PutUint16(vorg[0:], 1)
	binary.BigEndian.PutUint16(vorg[2:], 0)
	binary.BigEndian.PutUint16(vorg[4:], 880)
	binary.BigEndian.PutUint16(vorg[6:], 2)
	binary.BigEndian.PutUint16(vorg[8:], 1)
	binary.BigEndian.PutUint16(vorg[10:], 900)
	binary.BigEndian.PutUint16(vorg[12:], 3)
	binary.BigEndian.PutUint16(vorg[14:], 840)
	font := makeFont(vorg)
	for _, tc := range []struct{ glyph uint16; want int16 }{{0, 880}, {1, 900}, {2, 880}, {3, 840}} {
		got, err := font.GlyphVerticalOriginY(tc.glyph)
		if err != nil || got != tc.want {
			t.Errorf("glyph %d vertical origin = %d, err=%v; want %d", tc.glyph, got, err, tc.want)
		}
	}
	if _, err := font.GlyphVerticalOriginY(4); err == nil {
		t.Fatal("accepted out-of-range glyph")
	}
	badFont := &FontContainer{data: append([]byte(nil), font.data...), tables: font.tables}
	headTable := badFont.tables["head"]
	binary.BigEndian.PutUint16(badFont.data[int(headTable.Offset)+18:], 15)
	if _, err := badFont.GlyphVerticalOriginY(0); err == nil {
		t.Fatal("GlyphVerticalOriginY accepted invalid unitsPerEm")
	}
}

func TestFontGlyphVerticalOriginYRejectsMalformedVORG(t *testing.T) {
	base := make([]byte, 12)
	binary.BigEndian.PutUint16(base[0:], 1)
	binary.BigEndian.PutUint16(base[4:], 880)
	cases := []struct{ name string; data []byte }{
		{"short header", base[:7]},
		{"unsupported major version", func() []byte { b:=append([]byte(nil),base...); binary.BigEndian.PutUint16(b,2); return b }()},
		{"unsupported minor version", func() []byte { b:=append([]byte(nil),base...); binary.BigEndian.PutUint16(b[2:],1); return b }()},
		{"truncated records", func() []byte { b:=append([]byte(nil),base[:10]...); binary.BigEndian.PutUint16(b[6:],1); return b }()},
		{"trailing bytes", func() []byte { b:=append([]byte(nil),base...); return append(b,0) }()},
		{"duplicate glyph index", func() []byte { b:=make([]byte,16); binary.BigEndian.PutUint16(b,1); binary.BigEndian.PutUint16(b[6:],2); binary.BigEndian.PutUint16(b[8:],1); binary.BigEndian.PutUint16(b[12:],1); return b }()},
		{"unsorted glyph indices", func() []byte { b:=make([]byte,16); binary.BigEndian.PutUint16(b,1); binary.BigEndian.PutUint16(b[6:],2); binary.BigEndian.PutUint16(b[8:],2); binary.BigEndian.PutUint16(b[12:],1); return b }()},
		{"glyph index out of range", func() []byte { b:=make([]byte,12); binary.BigEndian.PutUint16(b,1); binary.BigEndian.PutUint16(b[6:],1); binary.BigEndian.PutUint16(b[8:],4); return b }()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			head:=make([]byte,20); binary.BigEndian.PutUint16(head[18:],1000)
			hhea:=make([]byte,10)
			vhea:=make([]byte,36); binary.BigEndian.PutUint16(vhea[34:],1)
			maxp:=make([]byte,6); binary.BigEndian.PutUint16(maxp[4:],4)
			tables:=[]struct{tag string; data []byte}{{"head",head},{"hhea",hhea},{"vhea",vhea},{"maxp",maxp},{"VORG",tc.data}}
			data:=make([]byte,12+16*len(tables)); copy(data,"OTTO"); binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
			for i,table:=range tables { offset:=len(data); data=append(data,table.data...); entry:=data[12+16*i:12+16*(i+1)]; copy(entry,table.tag); binary.BigEndian.PutUint32(entry[8:],uint32(offset)); binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data))) }
			font,err:=ParseFontContainer(data); if err!=nil {t.Fatalf("parse malformed VORG fixture: %v",err)}
			if _,err:=font.GlyphVerticalOriginY(0); err==nil {t.Fatal("accepted malformed VORG")}
		})
	}
}


func TestSFNTRasterizerAccountsForSupersamplingInWorkBudget(t *testing.T) {
	const pointCount = 1000
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	binary.BigEndian.PutUint16(head[50:], 1) // long loca

	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:], 1)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 1)
	hmtx := make([]byte, 4)
	binary.BigEndian.PutUint16(hmtx, 1000)

	// Map 'A' to glyph zero with a two-segment Format-4 subtable.
	cmap := make([]byte, 4+8+32)
	binary.BigEndian.PutUint16(cmap[2:], 1)
	binary.BigEndian.PutUint16(cmap[4:], 0)
	binary.BigEndian.PutUint16(cmap[6:], 3)
	binary.BigEndian.PutUint32(cmap[8:], 12)
	format4 := cmap[12:]
	binary.BigEndian.PutUint16(format4, 4)
	binary.BigEndian.PutUint16(format4[2:], 32)
	binary.BigEndian.PutUint16(format4[6:], 4)
	binary.BigEndian.PutUint16(format4[8:], 4)
	binary.BigEndian.PutUint16(format4[10:], 1)
	binary.BigEndian.PutUint16(format4[14:], 'A')
	binary.BigEndian.PutUint16(format4[16:], 0xffff)
	binary.BigEndian.PutUint16(format4[20:], 'A')
	binary.BigEndian.PutUint16(format4[22:], 0xffff)
	binary.BigEndian.PutUint16(format4[24:], 0xffbf)
	binary.BigEndian.PutUint16(format4[26:], 1)

	// Alternating points span a 500x500 design-unit box and produce about
	// one thousand non-degenerate edges. At 200px, the mask is 100x100:
	// pixelCount*edgeCount fits the old budget, but 16x supersampling work
	// exceeds the actual bounded-work allowance.
	glyph := make([]byte, 14+pointCount+pointCount*4)
	binary.BigEndian.PutUint16(glyph, 1)
	binary.BigEndian.PutUint16(glyph[6:], 500)
	binary.BigEndian.PutUint16(glyph[8:], 500)
	binary.BigEndian.PutUint16(glyph[10:], pointCount-1)
	for i := 0; i < pointCount; i++ {
		glyph[14+i] = 0x01 // on-curve, signed 16-bit X and Y deltas
	}
	xStart := 14 + pointCount
	yStart := xStart + pointCount*2
	var previous int16
	for i := 0; i < pointCount; i++ {
		current := int16(0)
		if i%2 != 0 {
			current = 500
		}
		binary.BigEndian.PutUint16(glyph[xStart+i*2:], uint16(current-previous))
		previous = current
	}
	previous = 0
	for i := 0; i < pointCount; i++ {
		current := int16(0)
		if i%2 != 0 {
			current = 500
		}
		binary.BigEndian.PutUint16(glyph[yStart+i*2:], uint16(current-previous))
		previous = current
	}

	loca := make([]byte, 8)
	binary.BigEndian.PutUint32(loca[4:], uint32(len(glyph)))
	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp}, {"hmtx", hmtx},
		{"cmap", cmap}, {"loca", loca}, {"glyf", glyph},
	}
	data := make([]byte, 12+16*len(tables))
	copy(data, "OTTO")
	binary.BigEndian.PutUint16(data[4:], uint16(len(tables)))
	for i, table := range tables {
		offset := len(data)
		data = append(data, table.data...)
		entry := data[12+16*i : 12+16*(i+1)]
		copy(entry, table.tag)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(table.data)))
	}
	font, err := ParseFontContainer(data)
	if err != nil {
		t.Fatalf("parse raster-budget fixture: %v", err)
	}
	_, err = (SFNTRasterizer{Font: font}).RasterizeText("A", TextStyle{FontSize: "200px"})
	if err == nil || err.Error() != "goheadless: text raster budget exceeded" {
		t.Fatalf("RasterizeText error = %v; want supersampling-aware raster budget rejection", err)
	}
}


func TestSFNTShaperVariationSequences(t *testing.T) {
	head:=make([]byte,54)
	binary.BigEndian.PutUint16(head[18:],1000)
	hhea:=make([]byte,36)
	binary.BigEndian.PutUint16(hhea[4:],800)
	binary.BigEndian.PutUint16(hhea[6:],uint16(65536-200))
	binary.BigEndian.PutUint16(hhea[34:],3)
	maxp:=make([]byte,6)
	binary.BigEndian.PutUint16(maxp[4:],3)
	hmtx:=make([]byte,12)
	binary.BigEndian.PutUint16(hmtx[4:],500)
	binary.BigEndian.PutUint16(hmtx[8:],700)

	// Format 12 maps A to glyph zero and B to glyph 1. Format 14 maps A+FE0F
	// to glyph 2; B+FE0F is unsupported and falls back to B's base glyph.
	cmap:=make([]byte,20+40+41)
	binary.BigEndian.PutUint16(cmap[2:],2)
	binary.BigEndian.PutUint16(cmap[4:],0)
	binary.BigEndian.PutUint16(cmap[6:],4)
	binary.BigEndian.PutUint32(cmap[8:],20)
	binary.BigEndian.PutUint16(cmap[12:],0)
	binary.BigEndian.PutUint16(cmap[14:],5)
	binary.BigEndian.PutUint32(cmap[16:],60)
	format12:=cmap[20:60]
	binary.BigEndian.PutUint16(format12,12)
	binary.BigEndian.PutUint32(format12[4:],40)
	binary.BigEndian.PutUint32(format12[12:],2)
	binary.BigEndian.PutUint32(format12[16:],65)
	binary.BigEndian.PutUint32(format12[20:],65)
	binary.BigEndian.PutUint32(format12[24:],0) // A has no ordinary cmap glyph; its UVS maps explicitly below.
	binary.BigEndian.PutUint32(format12[28:],66)
	binary.BigEndian.PutUint32(format12[32:],66)
	binary.BigEndian.PutUint32(format12[36:],1)
	format14:=cmap[60:]
	binary.BigEndian.PutUint16(format14,14)
	binary.BigEndian.PutUint32(format14[2:],41)
	binary.BigEndian.PutUint32(format14[6:],2)
	format14[10]=0x00
	format14[11]=0xfe
	format14[12]=0x0f
	binary.BigEndian.PutUint32(format14[17:],32)
	// The supplementary selector U+E0100 shares the same non-default
	// mapping payload as FE0F, exercising shared format-14 offsets.
	format14[21]=0x0e
	format14[22]=0x01
	format14[23]=0x00
	binary.BigEndian.PutUint32(format14[28:],32)
	binary.BigEndian.PutUint32(format14[32:],1)
	format14[36]=0
	format14[37]=0
	format14[38]='A'
	binary.BigEndian.PutUint16(format14[39:],2)

	tables:=[]struct{tag string;data []byte}{
		{"head",head},{"hhea",hhea},{"maxp",maxp},{"hmtx",hmtx},{"cmap",cmap},
	}
	data:=make([]byte,12+16*len(tables))
	copy(data,"OTTO")
	binary.BigEndian.PutUint16(data[4:],uint16(len(tables)))
	for i,table:=range tables {
		offset:=len(data)
		data=append(data,table.data...)
		entry:=data[12+16*i:12+16*(i+1)]
		copy(entry,table.tag)
		binary.BigEndian.PutUint32(entry[8:],uint32(offset))
		binary.BigEndian.PutUint32(entry[12:],uint32(len(table.data)))
	}
	font,err:=ParseFontContainer(data)
	if err!=nil {t.Fatalf("parse variation-sequence font: %v",err)}

	shaped,err:=(SFNTShaper{Font:font}).ShapeText("A\ufe0fB\ufe0f",TextStyle{FontSize:"20px"})
	if err!=nil {t.Fatalf("shape variation sequences: %v",err)}
	if len(shaped.Clusters)!=2 {
		t.Fatalf("clusters=%+v; want two base+selector clusters",shaped.Clusters)
	}
	if shaped.Clusters[0].Text!="A\ufe0f" || shaped.Clusters[0].Advance!=14 || !shaped.Clusters[0].HasGlyph || shaped.Clusters[0].GlyphID!=2 {
		t.Fatalf("first variation cluster=%+v; want mapped glyph 2 at 14px",shaped.Clusters[0])
	}
	if shaped.Clusters[1].Text!="B\ufe0f" || shaped.Clusters[1].Advance!=10 {
		t.Fatalf("unsupported variation cluster=%+v; want base glyph fallback at 10px",shaped.Clusters[1])
	}
	if err:=ValidateShapedText("A\ufe0fB\ufe0f",shaped);err!=nil {
		t.Fatalf("variation clusters do not preserve source text: %v",err)
	}
	for _, sequence := range []string{"A\ufe0f", "B\ufe0f"} {
		selected,selectErr:=SelectSFNTFont(sequence,[]*FontContainer{font})
		if selectErr!=nil || selected!=font {
			t.Errorf("SelectSFNTFont(%q) = %p, err=%v; want variation-capable font",sequence,selected,selectErr)
		}
	}
	if selected,selectErr:=SelectSFNTFont("A",[]*FontContainer{font}); selectErr==nil || selected!=nil {
		t.Errorf("SelectSFNTFont(base without cmap glyph) = %p, err=%v; want no font",selected,selectErr)
	}
	leadingSelector,leadingErr:=(SFNTShaper{Font:font}).ShapeText("\ufe0fB",TextStyle{FontSize:"20px"})
	if leadingErr!=nil || len(leadingSelector.Clusters)!=2 || leadingSelector.Clusters[0].Text!="\ufe0f" || leadingSelector.Clusters[0].Advance!=0 || leadingSelector.Clusters[1].Text!="B" || leadingSelector.Clusters[1].Advance!=10 {
		t.Errorf("leading standalone selector shape=%+v, err=%v; want zero-advance selector then B",leadingSelector,leadingErr)
	}
	if selected,selectErr:=SelectSFNTFont("\ufe0fB",[]*FontContainer{font}); selectErr!=nil || selected!=font {
		t.Errorf("SelectSFNTFont(leading standalone selector) = %p, err=%v; want B font",selected,selectErr)
	}
	selectorOnly,selectorOnlyErr:=(SFNTShaper{Font:font}).ShapeText("\ufe0f\U000E0100",TextStyle{FontSize:"20px"})
	if selectorOnlyErr!=nil || len(selectorOnly.Clusters)!=2 || selectorOnly.Clusters[0].Advance!=0 || selectorOnly.Clusters[1].Advance!=0 || selectorOnly.Clusters[0].HasGlyph || selectorOnly.Clusters[1].HasGlyph || selectorOnly.Clusters[0].Text+selectorOnly.Clusters[1].Text!="\ufe0f\U000E0100" {
		t.Errorf("selector-only text shape=%+v, err=%v; want two zero-advance source clusters",selectorOnly,selectorOnlyErr)
	}
	if selected,selectErr:=SelectSFNTFont("\ufe0f\U000E0100",[]*FontContainer{font}); selectErr!=nil || selected!=font {
		t.Errorf("SelectSFNTFont(selector-only text) = %p, err=%v; want first valid font",selected,selectErr)
	}
	supplementary,err:=(SFNTShaper{Font:font}).ShapeText("A\U000E0100",TextStyle{FontSize:"20px"})
	if err!=nil || len(supplementary.Clusters)!=1 || supplementary.Clusters[0].Text!="A\U000E0100" || supplementary.Clusters[0].Advance!=14 {
		t.Errorf("supplementary variation sequence shape=%+v, err=%v; want one 14px alternate cluster",supplementary,err)
	}
	if selected,selectErr:=SelectSFNTFont("A\U000E0100",[]*FontContainer{font}); selectErr!=nil || selected!=font {
		t.Errorf("SelectSFNTFont(supplementary UVS) = %p, err=%v; want variation-capable font",selected,selectErr)
	}
}


func TestOpenTypeLayoutRecordTagOrdering(t *testing.T) {
	for _, tag := range []string{"GSUB", "GPOS"} {
		t.Run(tag+" FeatureList tag order", func(t *testing.T) {
			makeFeatureList := func(first, second string) []byte {
				data := make([]byte, 22)
				binary.BigEndian.PutUint16(data[0:], 2)
				copy(data[2:6], first)
				binary.BigEndian.PutUint16(data[6:], 14)
				copy(data[8:12], second)
				binary.BigEndian.PutUint16(data[12:], 18)
				return data
			}
			if _, err := validateOpenTypeFeatureList(makeFeatureList("kern", "liga"), 0, 0, tag); err != nil {
				t.Fatalf("rejected ascending FeatureTags: %v", err)
			}
			for _, tags := range [][2]string{{"liga", "kern"}, {"kern", "kern"}} {
				if _, err := validateOpenTypeFeatureList(makeFeatureList(tags[0], tags[1]), 0, 0, tag); err == nil {
					t.Fatalf("accepted non-increasing FeatureTags %q, %q", tags[0], tags[1])
				}
			}
		})
		t.Run(tag+" ScriptList tag order", func(t *testing.T) {
			makeScriptList := func(first, second string) []byte {
				data := make([]byte, 22)
				binary.BigEndian.PutUint16(data[0:], 2)
				copy(data[2:6], first)
				binary.BigEndian.PutUint16(data[6:], 14)
				copy(data[8:12], second)
				binary.BigEndian.PutUint16(data[12:], 18)
				return data
			}
			if err := validateOpenTypeScriptList(makeScriptList("DFLT", "latn"), 0, 0, tag); err != nil {
				t.Fatalf("rejected ascending ScriptTags: %v", err)
			}
			for _, tags := range [][2]string{{"latn", "DFLT"}, {"latn", "latn"}} {
				if err := validateOpenTypeScriptList(makeScriptList(tags[0], tags[1]), 0, 0, tag); err == nil {
					t.Fatalf("accepted non-increasing ScriptTags %q, %q", tags[0], tags[1])
				}
			}
		})
		t.Run(tag+" LangSysRecord tag order", func(t *testing.T) {
			makeScript := func(first, second string) []byte {
				data := make([]byte, 32)
				binary.BigEndian.PutUint16(data[0:], 0)
				binary.BigEndian.PutUint16(data[2:], 2)
				copy(data[4:8], first)
				binary.BigEndian.PutUint16(data[8:], 16)
				copy(data[10:14], second)
				binary.BigEndian.PutUint16(data[14:], 24)
				// Both LangSys tables have no required feature; zero is not the
				// sentinel and would be invalid with an empty FeatureList.
				binary.BigEndian.PutUint16(data[18:], 0xffff)
				binary.BigEndian.PutUint16(data[26:], 0xffff)
				return data
			}
			makeScriptList := func(script []byte) []byte {
				data := make([]byte, 2+6+len(script))
				binary.BigEndian.PutUint16(data[0:], 1)
				copy(data[2:6], "latn")
				binary.BigEndian.PutUint16(data[6:], 8)
				copy(data[8:], script)
				return data
			}
			if err := validateOpenTypeScriptList(makeScriptList(makeScript("ENG ", "FRA ")), 0, 0, tag); err != nil {
				t.Fatalf("rejected ascending LangSysTags: %v", err)
			}
			for _, tags := range [][2]string{{"FRA ", "ENG "}, {"ENG ", "ENG "}} {
				if err := validateOpenTypeScriptList(makeScriptList(makeScript(tags[0], tags[1])), 0, 0, tag); err == nil {
					t.Fatalf("accepted non-increasing LangSysTags %q, %q", tags[0], tags[1])
				}
			}
		})
	}
}

func TestOpenTypeLayoutDirectoryValidation(t *testing.T) {
	makeFont := func(tag string, table []byte) *FontContainer {
		return &FontContainer{
			data: append([]byte(nil), table...),
			tables: map[string]FontTable{tag: {Offset: 0, Length: uint32(len(table))}},
		}
	}
	makeValid := func(tag string) []byte {
		// Version 1.0 header followed by empty ScriptList and FeatureList,
		// then one LookupList entry whose lookup has no subtables.
		data := make([]byte, 24)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 0)
		binary.BigEndian.PutUint16(data[4:], 10)
		binary.BigEndian.PutUint16(data[6:], 12)
		binary.BigEndian.PutUint16(data[8:], 14)
		binary.BigEndian.PutUint16(data[10:], 0)
		binary.BigEndian.PutUint16(data[12:], 0)
		binary.BigEndian.PutUint16(data[14:], 1)
		binary.BigEndian.PutUint16(data[16:], 4)
		binary.BigEndian.PutUint16(data[18:], 1) // lookup type
		binary.BigEndian.PutUint16(data[20:], 0) // lookup flags
		binary.BigEndian.PutUint16(data[22:], 0) // subtable count
		return data
	}
	for _, tag := range []string{"GSUB", "GPOS"} {
		t.Run(tag+" valid directory", func(t *testing.T) {
			layout, err := makeFont(tag, makeValid(tag)).parseOpenTypeLayoutTable(tag)
			if err != nil {
				t.Fatal(err)
			}
			if layout.Tag != tag || layout.Major != 1 || layout.Minor != 0 || len(layout.LookupOffsets) != 1 {
				t.Fatalf("unexpected parsed layout directory: %+v", layout)
			}
		})
		t.Run(tag+" rejects Feature table crossing next Feature", func(t *testing.T) {
			data := make([]byte, 52)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 12)
			binary.BigEndian.PutUint16(data[8:], 50)
			binary.BigEndian.PutUint16(data[12:], 2)
			binary.BigEndian.PutUint16(data[18:], 14)
			binary.BigEndian.PutUint16(data[24:], 24)
			binary.BigEndian.PutUint16(data[28:], 4)
			binary.BigEndian.PutUint16(data[38:], 0)
			binary.BigEndian.PutUint16(data[40:], 0)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a Feature lookup array crossing into the next Feature")
			}
		})
		t.Run(tag+" rejects duplicate Feature offsets", func(t *testing.T) {
			data := make([]byte, 42)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 12)
			binary.BigEndian.PutUint16(data[8:], 40)
			binary.BigEndian.PutUint16(data[12:], 2)
			binary.BigEndian.PutUint16(data[18:], 14)
			binary.BigEndian.PutUint16(data[24:], 14)
			binary.BigEndian.PutUint16(data[40:], 0)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted duplicate FeatureList offsets")
			}
		})
		t.Run(tag+" rejects Script table crossing next Script", func(t *testing.T) {
			data := make([]byte, 50)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 40)
			binary.BigEndian.PutUint16(data[8:], 42)
			binary.BigEndian.PutUint16(data[10:], 2)
			binary.BigEndian.PutUint16(data[16:], 14)
			binary.BigEndian.PutUint16(data[22:], 22)
			binary.BigEndian.PutUint16(data[24:], 4)
			binary.BigEndian.PutUint16(data[26:], 0)
			binary.BigEndian.PutUint16(data[28:], 0)
			binary.BigEndian.PutUint16(data[30:], 0)
			binary.BigEndian.PutUint16(data[32:], 1)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a Script default LangSys crossing into the next Script")
			}
		})
		t.Run(tag+" rejects duplicate Script offsets", func(t *testing.T) {
			data := make([]byte, 48)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 40)
			binary.BigEndian.PutUint16(data[8:], 42)
			binary.BigEndian.PutUint16(data[10:], 2)
			binary.BigEndian.PutUint16(data[16:], 14)
			binary.BigEndian.PutUint16(data[22:], 14)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted duplicate ScriptList offsets")
			}
		})
		t.Run(tag+" rejects LangSys crossing next LangSys", func(t *testing.T) {
			data := make([]byte, 64)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 50)
			binary.BigEndian.PutUint16(data[8:], 62)
			binary.BigEndian.PutUint16(data[10:], 1)
			binary.BigEndian.PutUint16(data[16:], 8)
			binary.BigEndian.PutUint16(data[20:], 2)
			binary.BigEndian.PutUint16(data[26:], 16)
			binary.BigEndian.PutUint16(data[32:], 24)
			binary.BigEndian.PutUint16(data[38:], 2)
			binary.BigEndian.PutUint16(data[40:], 0)
			binary.BigEndian.PutUint16(data[42:], 0)
			binary.BigEndian.PutUint16(data[50:], 1)
			binary.BigEndian.PutUint16(data[56:], 8)
			binary.BigEndian.PutUint16(data[58:], 0)
			binary.BigEndian.PutUint16(data[60:], 0)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a LangSys feature index array crossing into its sibling")
			}
		})
		t.Run(tag+" rejects overlapping top-level list offsets", func(t *testing.T) {
			data := makeValid(tag)
			binary.BigEndian.PutUint16(data[6:], 10)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted duplicate ScriptList and FeatureList offsets")
			}
		})
		t.Run(tag+" rejects FeatureList crossing into LookupList", func(t *testing.T) {
			data := make([]byte, 30)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 12)
			binary.BigEndian.PutUint16(data[8:], 20)
			binary.BigEndian.PutUint16(data[10:], 0)
			binary.BigEndian.PutUint16(data[12:], 1)
			binary.BigEndian.PutUint16(data[18:], 6)
			binary.BigEndian.PutUint16(data[20:], 0)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a FeatureList record crossing into LookupList")
			}
		})
		t.Run(tag+" rejects FeatureTableSubstitution crossing into LookupList", func(t *testing.T) {
			data := make([]byte, 42)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[2:], 1)
			binary.BigEndian.PutUint16(data[4:], 14)
			binary.BigEndian.PutUint16(data[6:], 16)
			binary.BigEndian.PutUint16(data[8:], 40)
			binary.BigEndian.PutUint32(data[10:], 24)
			binary.BigEndian.PutUint16(data[14:], 0) // empty ScriptList
			binary.BigEndian.PutUint16(data[16:], 0) // empty FeatureList
			binary.BigEndian.PutUint16(data[24:], 1) // FeatureVariations 1.0
			binary.BigEndian.PutUint32(data[28:], 1) // one record
			binary.BigEndian.PutUint32(data[32:], 0) // unconditional ConditionSet
			binary.BigEndian.PutUint32(data[36:], 16) // substitution at LookupList
			binary.BigEndian.PutUint16(data[40:], 0) // empty LookupList / fake substitution header
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted FeatureTableSubstitution crossing into LookupList")
			}
		})
		t.Run(tag+" rejects FeatureVariations nested table crossing into LookupList", func(t *testing.T) {
			// FeatureVariations is a top-level sibling before LookupList. Its
			// ConditionSet offset points exactly at the LookupList body.
			data := make([]byte, 42)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[2:], 1)
			binary.BigEndian.PutUint16(data[4:], 14)
			binary.BigEndian.PutUint16(data[6:], 16)
			binary.BigEndian.PutUint16(data[8:], 40)
			binary.BigEndian.PutUint32(data[10:], 24)
			binary.BigEndian.PutUint16(data[14:], 0) // empty ScriptList
			binary.BigEndian.PutUint16(data[16:], 0) // empty FeatureList
			binary.BigEndian.PutUint16(data[24:], 1) // FeatureVariations 1.0
			binary.BigEndian.PutUint32(data[28:], 1) // one record
			binary.BigEndian.PutUint32(data[32:], 16) // ConditionSet at LookupList
			binary.BigEndian.PutUint16(data[40:], 0) // empty LookupList / fake empty ConditionSet
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted FeatureVariations ConditionSet crossing into LookupList")
			}
		})
		t.Run(tag+" accepts valid FeatureVariations 1.1", func(t *testing.T) {
			data := make([]byte, 32)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[2:], 1)
			binary.BigEndian.PutUint16(data[4:], 14)
			binary.BigEndian.PutUint16(data[6:], 16)
			binary.BigEndian.PutUint16(data[8:], 18)
			binary.BigEndian.PutUint32(data[10:], 24)
			binary.BigEndian.PutUint16(data[24:], 1)
			binary.BigEndian.PutUint16(data[26:], 0)
			binary.BigEndian.PutUint32(data[28:], 0)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err != nil {
				t.Fatalf("rejected valid FeatureVariations table: %v", err)
			}
		})
		t.Run(tag+" rejects unsupported FeatureVariations version", func(t *testing.T) {
			data := make([]byte, 32)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[2:], 1)
			binary.BigEndian.PutUint16(data[4:], 14)
			binary.BigEndian.PutUint16(data[6:], 16)
			binary.BigEndian.PutUint16(data[8:], 18)
			binary.BigEndian.PutUint32(data[10:], 24)
			binary.BigEndian.PutUint16(data[24:], 2)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted unsupported FeatureVariations version")
			}
		})
		t.Run(tag+" rejects truncated FeatureVariationRecords", func(t *testing.T) {
			data := make([]byte, 32)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[2:], 1)
			binary.BigEndian.PutUint16(data[4:], 14)
			binary.BigEndian.PutUint16(data[6:], 16)
			binary.BigEndian.PutUint16(data[8:], 18)
			binary.BigEndian.PutUint32(data[10:], 24)
			binary.BigEndian.PutUint16(data[24:], 1)
			binary.BigEndian.PutUint32(data[28:], 1)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted truncated FeatureVariationRecords")
			}
		})
		t.Run(tag+" accepts zero FeatureVariations record offsets", func(t *testing.T) {
			// FeatureVariations has an 8-byte header followed by one complete
			// 8-byte FeatureVariationRecord, even when both optional offsets are zero.
			data := make([]byte, 48)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[2:], 1)
			binary.BigEndian.PutUint16(data[4:], 14)
			binary.BigEndian.PutUint16(data[6:], 16)
			binary.BigEndian.PutUint16(data[8:], 30)
			binary.BigEndian.PutUint16(data[16:], 1)
	binary.BigEndian.PutUint16(data[18:], 4) // Rule offset relative to ChainPosClassSet.
			binary.BigEndian.PutUint16(data[22:], 8)
			binary.BigEndian.PutUint16(data[24:], 0)
			binary.BigEndian.PutUint16(data[26:], 0)
			binary.BigEndian.PutUint16(data[30:], 0)
			binary.BigEndian.PutUint32(data[10:], 32)
			binary.BigEndian.PutUint16(data[32:], 1)
			binary.BigEndian.PutUint32(data[36:], 1)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err != nil {
				t.Fatalf("rejected zero optional FeatureVariations offsets: %v", err)
			}
		})
		t.Run(tag+" accepts valid nested FeatureVariations tables", func(t *testing.T) {
			data := make([]byte, 66)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[2:], 1)
			binary.BigEndian.PutUint16(data[4:], 14)
			binary.BigEndian.PutUint16(data[6:], 16)
			binary.BigEndian.PutUint16(data[8:], 30)
			binary.BigEndian.PutUint32(data[10:], 32)
			binary.BigEndian.PutUint16(data[32:], 1)
			binary.BigEndian.PutUint16(data[16:], 1)
			binary.BigEndian.PutUint16(data[22:], 8)
			binary.BigEndian.PutUint16(data[24:], 0)
			binary.BigEndian.PutUint16(data[26:], 0)
			binary.BigEndian.PutUint16(data[30:], 0)
			binary.BigEndian.PutUint32(data[36:], 1)
			binary.BigEndian.PutUint32(data[40:], 16)
			binary.BigEndian.PutUint32(data[44:], 18)
			binary.BigEndian.PutUint16(data[48:], 0)
			binary.BigEndian.PutUint16(data[50:], 1)
			binary.BigEndian.PutUint16(data[52:], 0)
			binary.BigEndian.PutUint16(data[54:], 1)
			binary.BigEndian.PutUint16(data[56:], 0)
			binary.BigEndian.PutUint32(data[58:], 12)
			binary.BigEndian.PutUint16(data[62:], 0)
			binary.BigEndian.PutUint16(data[64:], 0)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err != nil {
				t.Fatalf("rejected valid nested FeatureVariations tables: %v", err)
			}
		})
		t.Run(tag+" rejects out-of-range FeatureVariation substitution index", func(t *testing.T) {
			data := make([]byte, 66)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[2:], 1)
			binary.BigEndian.PutUint16(data[4:], 14)
			binary.BigEndian.PutUint16(data[6:], 16)
			binary.BigEndian.PutUint16(data[8:], 30)
			binary.BigEndian.PutUint32(data[10:], 32)
			binary.BigEndian.PutUint16(data[32:], 1)
			binary.BigEndian.PutUint16(data[16:], 1)
			binary.BigEndian.PutUint16(data[22:], 8)
			binary.BigEndian.PutUint16(data[30:], 0)
			binary.BigEndian.PutUint32(data[36:], 1)
			binary.BigEndian.PutUint32(data[40:], 16)
			binary.BigEndian.PutUint32(data[44:], 18)
			binary.BigEndian.PutUint16(data[50:], 1)
			binary.BigEndian.PutUint16(data[54:], 1)
			binary.BigEndian.PutUint16(data[56:], 1) // FeatureIndex 1 is outside the single-entry FeatureList.
			binary.BigEndian.PutUint32(data[58:], 12)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a substitution FeatureIndex outside the FeatureList")
			}
		})
		t.Run(tag+" rejects alternate Feature lookup index outside LookupList", func(t *testing.T) {
			data := make([]byte, 68)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[2:], 1)
			binary.BigEndian.PutUint16(data[4:], 14)
			binary.BigEndian.PutUint16(data[6:], 16)
			binary.BigEndian.PutUint16(data[8:], 30)
			binary.BigEndian.PutUint32(data[10:], 32)
			binary.BigEndian.PutUint16(data[16:], 1) // one base Feature
			binary.BigEndian.PutUint16(data[22:], 8)
			binary.BigEndian.PutUint16(data[30:], 0) // empty LookupList
			binary.BigEndian.PutUint16(data[32:], 1) // FeatureVariations 1.0
			binary.BigEndian.PutUint32(data[36:], 1)
			binary.BigEndian.PutUint32(data[40:], 16) // empty ConditionSet
			binary.BigEndian.PutUint32(data[44:], 18) // FeatureTableSubstitution
			binary.BigEndian.PutUint16(data[48:], 0)
			binary.BigEndian.PutUint16(data[50:], 1)
			binary.BigEndian.PutUint16(data[54:], 1)
			binary.BigEndian.PutUint16(data[56:], 0) // replace Feature 0
			binary.BigEndian.PutUint32(data[58:], 12)
			binary.BigEndian.PutUint16(data[62:], 0) // alternate FeatureParams
			binary.BigEndian.PutUint16(data[64:], 1) // one alternate lookup reference
			binary.BigEndian.PutUint16(data[66:], 0) // Lookup 0 is invalid because LookupList is empty
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted an alternate Feature lookup index outside the LookupList")
			}
		})
		makeConditionFixture := func(conditionFormat, minimum, maximum uint16) []byte {
			data := make([]byte, 84)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[2:], 1)
			binary.BigEndian.PutUint16(data[4:], 14)
			binary.BigEndian.PutUint16(data[6:], 16)
			binary.BigEndian.PutUint16(data[8:], 30)
			binary.BigEndian.PutUint32(data[10:], 32)
			binary.BigEndian.PutUint16(data[16:], 1)
			binary.BigEndian.PutUint16(data[22:], 8)
			binary.BigEndian.PutUint16(data[30:], 0)
			binary.BigEndian.PutUint16(data[32:], 1)
			binary.BigEndian.PutUint32(data[36:], 16)
			binary.BigEndian.PutUint32(data[40:], 30)
			binary.BigEndian.PutUint16(data[48:], 1)
			binary.BigEndian.PutUint32(data[50:], 6)
			binary.BigEndian.PutUint16(data[54:], conditionFormat)
			binary.BigEndian.PutUint16(data[56:], 0)
			binary.BigEndian.PutUint16(data[58:], minimum)
			binary.BigEndian.PutUint16(data[60:], maximum)
			binary.BigEndian.PutUint16(data[62:], 1)
			binary.BigEndian.PutUint16(data[64:], 0)
			binary.BigEndian.PutUint16(data[66:], 1)
			binary.BigEndian.PutUint16(data[68:], 0)
			binary.BigEndian.PutUint32(data[70:], 12)
					return data
		}
		t.Run(tag+" rejects unsupported ConditionTable format", func(t *testing.T) {
			data := makeConditionFixture(2, 0, 0)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted an unsupported ConditionTable format")
			}
		})
		t.Run(tag+" rejects reversed ConditionTable range", func(t *testing.T) {
			data := makeConditionFixture(1, 0x4000, 0x2000)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a reversed ConditionTable range")
			}
		})
		t.Run(tag+" rejects invalid header offset", func(t *testing.T) {
			data := makeValid(tag)
			binary.BigEndian.PutUint16(data[4:], 9)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted ScriptList overlapping the table header")
			}
		})
		t.Run(tag+" rejects truncated lookup offsets", func(t *testing.T) {
			data := makeValid(tag)[:17]
			binary.BigEndian.PutUint16(data[14:], 2)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a truncated LookupList offset array")
			}
		})
		t.Run(tag+" rejects reserved lookup types", func(t *testing.T) {
			data := makeValid(tag)
			reservedType := uint16(9)
			if tag == "GPOS" {
				reservedType = 10
			}
			binary.BigEndian.PutUint16(data[18:], reservedType)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatalf("accepted reserved lookup type %d", reservedType)
			}
		})
		t.Run(tag+" rejects zero lookup type", func(t *testing.T) {
			data := makeValid(tag)
			binary.BigEndian.PutUint16(data[18:], 0)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted reserved lookup type 0")
			}
		})
		t.Run(tag+" accepts highest defined lookup type", func(t *testing.T) {
			data := makeValid(tag)
			maxType := uint16(8)
			if tag == "GPOS" {
				maxType = 9
			}
			binary.BigEndian.PutUint16(data[18:], maxType)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err != nil {
				t.Fatalf("rejected highest defined lookup type %d: %v", maxType, err)
			}
		})
		t.Run(tag+" accepts defined lookup flag bits", func(t *testing.T) {
			data := append(makeValid(tag), 0, 7)
			binary.BigEndian.PutUint16(data[20:], 0x001f)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err != nil {
				t.Fatalf("rejected defined lookup flags: %v", err)
			}
		})
		t.Run(tag+" accepts mark attachment type in lookup flags", func(t *testing.T) {
			data := append(makeValid(tag), 0, 7)
			binary.BigEndian.PutUint16(data[20:], 0xab1f)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err != nil {
				t.Fatalf("rejected defined mark attachment type bits: %v", err)
			}
		})
		t.Run(tag+" rejects truncated MarkFilteringSet field", func(t *testing.T) {
			data := makeValid(tag)
			binary.BigEndian.PutUint16(data[20:], 0x0010)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted UseMarkFilteringSet without its trailing field")
			}
		})
		t.Run(tag+" rejects subtable offset into MarkFilteringSet field", func(t *testing.T) {
			data := make([]byte, 28)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 12)
			binary.BigEndian.PutUint16(data[8:], 14)
			binary.BigEndian.PutUint16(data[14:], 1)
			binary.BigEndian.PutUint16(data[16:], 4)
			binary.BigEndian.PutUint16(data[18:], 1)
			binary.BigEndian.PutUint16(data[20:], 0x0010)
			binary.BigEndian.PutUint16(data[22:], 1)
			binary.BigEndian.PutUint16(data[24:], 8)
			binary.BigEndian.PutUint16(data[26:], 3)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a subtable offset into the trailing MarkFilteringSet field")
			}
		})
		t.Run(tag+" rejects reserved lookup flag bits", func(t *testing.T) {
			data := makeValid(tag)
			binary.BigEndian.PutUint16(data[20:], 0x0020)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a reserved lookup flag bit")
			}
		})
		t.Run(tag+" rejects duplicate subtable offsets", func(t *testing.T) {
			data := make([]byte, 30)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 12)
			binary.BigEndian.PutUint16(data[8:], 14)
			binary.BigEndian.PutUint16(data[14:], 1)
			binary.BigEndian.PutUint16(data[16:], 6)
			binary.BigEndian.PutUint16(data[18:], 1)
			binary.BigEndian.PutUint16(data[20:], 0)
			binary.BigEndian.PutUint16(data[22:], 2)
			binary.BigEndian.PutUint16(data[24:], 10)
			binary.BigEndian.PutUint16(data[26:], 10)
			binary.BigEndian.PutUint16(data[28:], 1)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted duplicate lookup subtable offsets")
			}
		})
		t.Run(tag+" accepts lookup offsets in non-address order", func(t *testing.T) {
			data := make([]byte, 36)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 12)
			binary.BigEndian.PutUint16(data[8:], 14)
			binary.BigEndian.PutUint16(data[14:], 2)
			binary.BigEndian.PutUint16(data[16:], 16)
			binary.BigEndian.PutUint16(data[18:], 6)
			binary.BigEndian.PutUint16(data[20:], 1)
			binary.BigEndian.PutUint16(data[30:], 1)
			layout, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag)
			if err != nil {
				t.Fatalf("rejected valid out-of-order Lookup offsets: %v", err)
			}
			if len(layout.LookupOffsets) != 2 || layout.LookupOffsets[0] != 16 || layout.LookupOffsets[1] != 6 {
				t.Fatalf("LookupList order changed: %v", layout.LookupOffsets)
			}
		})
		t.Run(tag+" rejects lookup subtable crossing next lookup", func(t *testing.T) {
			data := make([]byte, 38)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 12)
			binary.BigEndian.PutUint16(data[8:], 14)
			binary.BigEndian.PutUint16(data[14:], 2)
			binary.BigEndian.PutUint16(data[16:], 6)
			binary.BigEndian.PutUint16(data[18:], 16)
			// First lookup starts at 20; offset 10 points into lookup two at 30.
			binary.BigEndian.PutUint16(data[20:], 1)
			binary.BigEndian.PutUint16(data[22:], 0)
			binary.BigEndian.PutUint16(data[24:], 1)
			binary.BigEndian.PutUint16(data[26:], 10)
			binary.BigEndian.PutUint16(data[30:], 1)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a lookup subtable offset crossing into the next lookup")
			}
		})
		t.Run(tag+" rejects duplicate lookup offsets", func(t *testing.T) {
			data := make([]byte, 30)
			binary.BigEndian.PutUint16(data[0:], 1)
			binary.BigEndian.PutUint16(data[4:], 10)
			binary.BigEndian.PutUint16(data[6:], 12)
			binary.BigEndian.PutUint16(data[8:], 14)
			binary.BigEndian.PutUint16(data[14:], 2)
			binary.BigEndian.PutUint16(data[16:], 6)
			binary.BigEndian.PutUint16(data[18:], 6)
			binary.BigEndian.PutUint16(data[20:], 1)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted duplicate LookupList offsets")
			}
		})
		t.Run(tag+" rejects invalid subtable offset", func(t *testing.T) {
			data := makeValid(tag)
			binary.BigEndian.PutUint16(data[22:], 1)
			data = append(data, 0, 0)
			// Lookup table begins at 18; its subtable offset must follow
			// the complete lookup header and offset array.
			binary.BigEndian.PutUint16(data[24:], 7)
			if _, err := makeFont(tag, data).parseOpenTypeLayoutTable(tag); err == nil {
				t.Fatal("accepted a subtable offset overlapping the lookup header")
			}
		})
	}
	t.Run("version 1.1 header", func(t *testing.T) {
		data := make([]byte, 28)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 1)
		binary.BigEndian.PutUint16(data[4:], 14)
		binary.BigEndian.PutUint16(data[6:], 16)
		binary.BigEndian.PutUint16(data[8:], 18)
		binary.BigEndian.PutUint16(data[14:], 0)
		binary.BigEndian.PutUint16(data[16:], 0)
		binary.BigEndian.PutUint16(data[18:], 1)
		binary.BigEndian.PutUint16(data[20:], 4)
		binary.BigEndian.PutUint16(data[22:], 1)
		font := makeFont("GSUB", data)
		layout, err := font.parseOpenTypeLayoutTable("GSUB")
		if err != nil {
			t.Fatal(err)
		}
		if layout.Minor != 1 || len(layout.LookupOffsets) != 1 {
			t.Fatalf("unexpected version 1.1 layout directory: %+v", layout)
		}
	})
}


func TestOpenTypeLayoutNestedReferenceValidation(t *testing.T) {
	t.Run("feature lookup index", func(t *testing.T) {
		data := make([]byte, 14)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[6:], 8) // Feature table
		binary.BigEndian.PutUint16(data[8:], 0) // FeatureParams
		binary.BigEndian.PutUint16(data[10:], 1)
		binary.BigEndian.PutUint16(data[12:], 0)
		if count, err := validateOpenTypeFeatureList(data, 0, 1, "GSUB"); err != nil || count != 1 {
			t.Fatalf("valid FeatureList rejected: count=%d err=%v", count, err)
		}
		if _, err := validateOpenTypeFeatureList(data, 0, 0, "GSUB"); err == nil {
			t.Fatal("accepted a feature lookup index outside LookupList")
		}
	})
	t.Run("script language feature index", func(t *testing.T) {
		data := make([]byte, 24)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[6:], 8) // Script table
		binary.BigEndian.PutUint16(data[8:], 10) // Default LangSys
		binary.BigEndian.PutUint16(data[10:], 0) // no language records
		binary.BigEndian.PutUint16(data[18:], 0) // lookupOrder
		binary.BigEndian.PutUint16(data[20:], 0xffff) // no required feature
		binary.BigEndian.PutUint16(data[22:], 1)
		// Feature index zero is valid when one feature exists.
		// The array itself is placed at the end of this fixture.
		data = append(data, 0, 0)
		if err := validateOpenTypeScriptList(data, 0, 1, "GPOS"); err != nil {
			t.Fatalf("valid ScriptList rejected: %v", err)
		}
		binary.BigEndian.PutUint16(data[24:], 1)
		if err := validateOpenTypeScriptList(data, 0, 1, "GPOS"); err == nil {
			t.Fatal("accepted a LangSys feature index outside FeatureList")
		}
	})
	t.Run("reserved lookup order", func(t *testing.T) {
		data := make([]byte, 6)
		binary.BigEndian.PutUint16(data[0:], 1)
		if err := validateOpenTypeLangSys(data, 0); err == nil {
			t.Fatal("accepted a nonzero reserved lookupOrder field")
		}
	})
}


func TestOpenTypeLigatureSubtableParsing(t *testing.T) {
	makeLigature := func() []byte {
		data := make([]byte, 24)
		binary.BigEndian.PutUint16(data[0:], 1)  // LigatureSubst format
		binary.BigEndian.PutUint16(data[2:], 18) // Coverage offset
		binary.BigEndian.PutUint16(data[4:], 1)  // LigatureSet count
		binary.BigEndian.PutUint16(data[6:], 8)  // LigatureSet offset
		binary.BigEndian.PutUint16(data[8:], 1)  // Ligature count
		binary.BigEndian.PutUint16(data[10:], 4) // Ligature offset
		binary.BigEndian.PutUint16(data[12:], 3) // output glyph
		binary.BigEndian.PutUint16(data[14:], 2) // component count
		binary.BigEndian.PutUint16(data[16:], 2) // second component
		binary.BigEndian.PutUint16(data[18:], 1) // Coverage format 1
		binary.BigEndian.PutUint16(data[20:], 1) // Coverage glyph count
		binary.BigEndian.PutUint16(data[22:], 1) // first glyph
		return data
	}
	t.Run("valid format one", func(t *testing.T) {
		rules, err := parseOpenTypeLigatureSubtable(makeLigature(), 4)
		if err != nil {
			t.Fatal(err)
		}
		got := rules[1]
		if len(got) != 1 || got[0].OutputGlyph != 3 || len(got[0].Components) != 1 || got[0].Components[0] != 2 {
			t.Fatalf("unexpected ligature rules: %#v", rules)
		}
	})
	t.Run("coverage may precede ligature sets", func(t *testing.T) {
		// Coverage occupies [8,14); the LigatureSet begins at byte 14.
		// Both offsets are relative to the LigatureSubst subtable.
		data := make([]byte, 24)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 8)
		binary.BigEndian.PutUint16(data[4:], 1)
		binary.BigEndian.PutUint16(data[6:], 14)
		binary.BigEndian.PutUint16(data[8:], 1)  // Coverage format 1.
		binary.BigEndian.PutUint16(data[10:], 1) // One covered glyph.
		binary.BigEndian.PutUint16(data[12:], 1) // First glyph.
		binary.BigEndian.PutUint16(data[14:], 1) // One Ligature table.
		binary.BigEndian.PutUint16(data[16:], 4) // Ligature offset from LigatureSet.
		binary.BigEndian.PutUint16(data[18:], 3) // Output glyph.
		binary.BigEndian.PutUint16(data[20:], 2) // Component count.
		binary.BigEndian.PutUint16(data[22:], 2) // Second component.
		rules, err := parseOpenTypeLigatureSubtable(data, 4)
		if err != nil {
			t.Fatalf("parse Coverage-before-LigatureSet layout: %v", err)
		}
		got := rules[1]
		if len(got) != 1 || got[0].OutputGlyph != 3 || len(got[0].Components) != 1 || got[0].Components[0] != 2 {
			t.Fatalf("unexpected rules for Coverage-before-LigatureSet layout: %#v", rules)
		}
	})
	t.Run("coverage format two", func(t *testing.T) {
		coverage := []byte{0, 2, 0, 1, 0, 2, 0, 3, 0, 0}
		glyphs, err := parseOpenTypeCoverage(coverage, 8)
		if err != nil {
			t.Fatal(err)
		}
		if len(glyphs) != 2 || glyphs[0] != 2 || glyphs[1] != 3 {
			t.Fatalf("unexpected coverage expansion: %v", glyphs)
		}
	})
	t.Run("reject invalid references", func(t *testing.T) {
		data := makeLigature()
		binary.BigEndian.PutUint16(data[22:], 4)
		if _, err := parseOpenTypeLigatureSubtable(data, 4); err == nil {
			t.Fatal("accepted coverage glyph outside font")
		}
		data = makeLigature()
		binary.BigEndian.PutUint16(data[16:], 4)
		if _, err := parseOpenTypeLigatureSubtable(data, 4); err == nil {
			t.Fatal("accepted component glyph outside font")
		}
		data = makeLigature()
		binary.BigEndian.PutUint16(data[6:], 0xffff)
		if _, err := parseOpenTypeLigatureSubtable(data, 4); err == nil {
			t.Fatal("accepted out-of-bounds LigatureSet offset")
		}
	})
	t.Run("reject truncated component array", func(t *testing.T) {
		data := makeLigature()[:17]
		if _, err := parseOpenTypeLigatureSubtable(data, 4); err == nil {
			t.Fatal("accepted truncated ligature component")
		}
	})
}





func TestOpenTypeContextSubstitutionFormat2Parser(t *testing.T) {
	makeContext := func() []byte {
		data := make([]byte, 42)
		binary.BigEndian.PutUint16(data[0:], 2)  // ContextSubst Format 2
		binary.BigEndian.PutUint16(data[2:], 36) // Coverage
		binary.BigEndian.PutUint16(data[4:], 26) // ClassDef
		binary.BigEndian.PutUint16(data[6:], 2)  // ClassSetCount (class 1 has a null ClassSet)
		binary.BigEndian.PutUint16(data[8:], 12) // ClassSet[0]; ClassSet[1] is null
		binary.BigEndian.PutUint16(data[12:], 1) // ClassRuleCount
		binary.BigEndian.PutUint16(data[14:], 4) // ClassRule offset
		binary.BigEndian.PutUint16(data[16:], 2) // GlyphCount
		binary.BigEndian.PutUint16(data[18:], 1) // SubstLookupRecordCount
		binary.BigEndian.PutUint16(data[20:], 1) // Input class after first
		binary.BigEndian.PutUint16(data[22:], 1) // SequenceIndex
		binary.BigEndian.PutUint16(data[24:], 0) // LookupListIndex
		binary.BigEndian.PutUint16(data[26:], 1) // ClassDef Format 1
		binary.BigEndian.PutUint16(data[28:], 0) // StartGlyph
		binary.BigEndian.PutUint16(data[30:], 2) // GlyphCount
		binary.BigEndian.PutUint16(data[32:], 0) // Glyph 0 -> class 0
		binary.BigEndian.PutUint16(data[34:], 1) // Glyph 1 -> class 1
		binary.BigEndian.PutUint16(data[36:], 1) // Coverage Format 1
		binary.BigEndian.PutUint16(data[38:], 1) // Coverage glyph count
		binary.BigEndian.PutUint16(data[40:], 0) // First glyph
		return data
	}

	t.Run("expands class rules and executes nested lookup", func(t *testing.T) {
		rules, err := parseOpenTypeContextSubstitutionFormat2(makeContext(), 4, 2)
		if err != nil { t.Fatal(err) }
		if len(rules) != 1 { t.Fatalf("parsed rules = %d, want 1", len(rules)) }
		rule := rules[0]
		if len(rule.Input) != 2 || len(rule.Input[0]) != 1 || rule.Input[0][0] != 0 || len(rule.Input[1]) != 1 || rule.Input[1][0] != 1 {
			t.Fatalf("expanded class input = %#v, want [[0] [1]]", rule.Input)
		}
		clusters := []ShapedCluster{{GlyphID: 0, HasGlyph: true}, {GlyphID: 1, HasGlyph: true}}
		if !applyOpenTypeContextSubstitutionRule(&clusters, 0, rule, map[uint16]openTypeSingleSubstitutionLookup{0: {{1: 3}}}, nil) {
			t.Fatal("Format 2 class rule did not match its glyph sequence")
		}
		if clusters[1].GlyphID != 3 { t.Fatalf("nested lookup output glyph = %d, want 3", clusters[1].GlyphID) }
	})

	t.Run("rejects invalid class definitions and lookup records", func(t *testing.T) {
		data := makeContext()
		binary.BigEndian.PutUint16(data[30:], 5)
		if _, err := parseOpenTypeContextSubstitutionFormat2(data, 4, 2); err == nil {
			t.Fatal("accepted ClassDef range outside glyph count")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[22:], 2)
		if _, err := parseOpenTypeContextSubstitutionFormat2(data, 4, 2); err == nil {
			t.Fatal("accepted SequenceIndex outside input sequence")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[24:], 2)
		if _, err := parseOpenTypeContextSubstitutionFormat2(data, 4, 2); err == nil {
			t.Fatal("accepted LookupListIndex outside LookupList")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[26:], 3)
		if _, err := parseOpenTypeContextSubstitutionFormat2(data, 4, 2); err == nil {
			t.Fatal("accepted unsupported ClassDef format")
		}
	})
}

func TestOpenTypeContextSubstitutionFormat1Parser(t *testing.T) {
	makeContext := func() []byte {
		data := make([]byte, 32)
		binary.BigEndian.PutUint16(data[0:], 1)  // ContextSubst Format 1
		binary.BigEndian.PutUint16(data[2:], 24) // Coverage
		binary.BigEndian.PutUint16(data[4:], 2)  // RuleSetCount
		binary.BigEndian.PutUint16(data[6:], 10) // RuleSet for Coverage[0]
		// Coverage[1] deliberately has a null RuleSet offset.
		binary.BigEndian.PutUint16(data[10:], 1) // SubRuleCount
		binary.BigEndian.PutUint16(data[12:], 4) // SubRule offset from RuleSet
		binary.BigEndian.PutUint16(data[14:], 2) // GlyphCount
		binary.BigEndian.PutUint16(data[16:], 1) // SubstLookupRecordCount
		binary.BigEndian.PutUint16(data[18:], 7) // Input glyph after first
		binary.BigEndian.PutUint16(data[20:], 1) // SequenceIndex
		binary.BigEndian.PutUint16(data[22:], 2) // LookupListIndex
		binary.BigEndian.PutUint16(data[24:], 1) // Coverage Format 1
		binary.BigEndian.PutUint16(data[26:], 2) // GlyphCount
		binary.BigEndian.PutUint16(data[28:], 3)
		binary.BigEndian.PutUint16(data[30:], 5)
		return data
	}

	t.Run("normalizes glyph rules and preserves null RuleSet", func(t *testing.T) {
		rules, err := parseOpenTypeContextSubstitutionFormat1(makeContext(), 10, 4)
		if err != nil { t.Fatal(err) }
		if len(rules) != 1 { t.Fatalf("parsed rules = %d, want 1", len(rules)) }
		rule := rules[0]
		if len(rule.Input) != 2 || len(rule.Input[0]) != 1 || rule.Input[0][0] != 3 || len(rule.Input[1]) != 1 || rule.Input[1][0] != 7 {
			t.Fatalf("normalized input glyphs = %#v, want [[3] [7]]", rule.Input)
		}
		if len(rule.Records) != 1 || rule.Records[0] != (openTypeSubstitutionLookupRecord{SequenceIndex: 1, LookupListIndex: 2}) {
			t.Fatalf("parsed SubstLookupRecords = %#v", rule.Records)
		}
		clusters := []ShapedCluster{{GlyphID: 3, HasGlyph: true}, {GlyphID: 7, HasGlyph: true}}
		if !applyOpenTypeContextSubstitutionRule(&clusters, 0, rule, map[uint16]openTypeSingleSubstitutionLookup{2: {{7: 9}}}, nil) {
			t.Fatal("normalized Format 1 rule did not match its glyph sequence")
		}
		if clusters[1].GlyphID != 9 {
			t.Fatalf("nested lookup output glyph = %d, want 9", clusters[1].GlyphID)
		}
	})

	t.Run("rejects malformed offsets, glyphs, and lookup records", func(t *testing.T) {
		data := makeContext()
		binary.BigEndian.PutUint16(data[4:], 1)
		if _, err := parseOpenTypeContextSubstitutionFormat1(data, 10, 4); err == nil {
			t.Fatal("accepted RuleSet count that differs from Coverage count")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[18:], 10)
		if _, err := parseOpenTypeContextSubstitutionFormat1(data, 10, 4); err == nil {
			t.Fatal("accepted input glyph outside font")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[20:], 2)
		if _, err := parseOpenTypeContextSubstitutionFormat1(data, 10, 4); err == nil {
			t.Fatal("accepted SequenceIndex equal to input glyph count")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[22:], 4)
		if _, err := parseOpenTypeContextSubstitutionFormat1(data, 10, 4); err == nil {
			t.Fatal("accepted LookupListIndex equal to LookupList count")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[16:], 2)
		if _, err := parseOpenTypeContextSubstitutionFormat1(data, 10, 4); err == nil {
			t.Fatal("accepted truncated SubstLookupRecord array")
		}
	})
}

func TestOpenTypeContextSubstitutionFormat3Parser(t *testing.T) {
	makeContext := func() []byte {
		data := make([]byte, 26)
		binary.BigEndian.PutUint16(data[0:], 3)
		binary.BigEndian.PutUint16(data[2:], 2)
		binary.BigEndian.PutUint16(data[4:], 1)
		binary.BigEndian.PutUint16(data[6:], 14)
		binary.BigEndian.PutUint16(data[8:], 20)
		binary.BigEndian.PutUint16(data[10:], 1)
		binary.BigEndian.PutUint16(data[12:], 2)
		binary.BigEndian.PutUint16(data[14:], 1)
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 5)
		binary.BigEndian.PutUint16(data[20:], 1)
		binary.BigEndian.PutUint16(data[22:], 1)
		binary.BigEndian.PutUint16(data[24:], 7)
		return data
	}
	t.Run("valid format three", func(t *testing.T) {
		rule, err := parseOpenTypeContextSubstitutionFormat3(makeContext(), 10, 4)
		if err != nil {
			t.Fatal(err)
		}
		if len(rule.Input) != 2 || len(rule.Input[0]) != 1 || rule.Input[0][0] != 5 || len(rule.Input[1]) != 1 || rule.Input[1][0] != 7 {
			t.Fatalf("unexpected ContextSubst input coverage: %#v", rule.Input)
		}
		if len(rule.Records) != 1 || rule.Records[0] != (openTypeSubstitutionLookupRecord{SequenceIndex: 1, LookupListIndex: 2}) {
			t.Fatalf("unexpected SubstLookupRecords: %#v", rule.Records)
		}
	})
	t.Run("shared Coverage offsets", func(t *testing.T) {
		data := makeContext()
		binary.BigEndian.PutUint16(data[8:], 14)
		rule, err := parseOpenTypeContextSubstitutionFormat3(data, 10, 4)
		if err != nil {
			t.Fatalf("parse aliased Coverage offsets: %v", err)
		}
		if len(rule.Input[0]) != 1 || len(rule.Input[1]) != 1 || rule.Input[0][0] != 5 || rule.Input[1][0] != 5 {
			t.Fatalf("shared Coverage was not applied to both positions: %#v", rule.Input)
		}
	})
	t.Run("reject invalid record indices and Coverage bounds", func(t *testing.T) {
		data := makeContext()
		binary.BigEndian.PutUint16(data[10:], 2)
		if _, err := parseOpenTypeContextSubstitutionFormat3(data, 10, 4); err == nil {
			t.Fatal("accepted SequenceIndex equal to input glyph count")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[12:], 4)
		if _, err := parseOpenTypeContextSubstitutionFormat3(data, 10, 4); err == nil {
			t.Fatal("accepted LookupListIndex equal to lookup count")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[6:], 10)
		if _, err := parseOpenTypeContextSubstitutionFormat3(data, 10, 4); err == nil {
			t.Fatal("accepted Coverage offset overlapping SubstLookupRecords")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[8:], 0xffff)
		if _, err := parseOpenTypeContextSubstitutionFormat3(data, 10, 4); err == nil {
			t.Fatal("accepted out-of-bounds Coverage offset")
		}
	})
	t.Run("reject truncated records and invalid Coverage glyph", func(t *testing.T) {
		data := makeContext()[:12]
		if _, err := parseOpenTypeContextSubstitutionFormat3(data, 10, 4); err == nil {
			t.Fatal("accepted truncated SubstLookupRecord array")
		}
		data = makeContext()
		binary.BigEndian.PutUint16(data[18:], 10)
		if _, err := parseOpenTypeContextSubstitutionFormat3(data, 10, 4); err == nil {
			t.Fatal("accepted Coverage glyph outside font")
		}
	})
	t.Run("reject zero input glyph count", func(t *testing.T) {
		data := makeContext()
		binary.BigEndian.PutUint16(data[2:], 0)
		if _, err := parseOpenTypeContextSubstitutionFormat3(data, 10, 4); err == nil {
			t.Fatal("accepted zero input glyph count")
		}
	})
}



func TestOpenTypeReverseChainSingleSubstitutionParser(t *testing.T) {
	makeSubtable := func() []byte {
		data := make([]byte, 34)
		put16 := func(offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
		put16(0, 1)  // ReverseChainSingleSubst Format 1
		put16(2, 16) // Input Coverage
		put16(4, 1)  // BacktrackGlyphCount
		put16(6, 22) // Backtrack Coverage, nearest glyph first
		put16(8, 1)  // LookaheadGlyphCount
		put16(10, 28)// Lookahead Coverage
		put16(12, 1) // GlyphCount
		put16(14, 9) // Substitute glyph
		for i, glyph := range []uint16{5, 4, 6} {
			at := 16 + i*6
			put16(at, 1) // Coverage Format 1
			put16(at+2, 1)
			put16(at+4, glyph)
		}
		return data
	}

	rule, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(makeSubtable(), 16)
	if err != nil { t.Fatal(err) }
	if len(rule.Backtrack) != 1 || len(rule.Backtrack[0]) != 1 || rule.Backtrack[0][0] != 4 {
		t.Fatalf("backtrack Coverage = %#v, want [[4]]", rule.Backtrack)
	}
	if got := rule.Input[5]; got != 9 { t.Fatalf("input substitution = %d, want 9", got) }
	if len(rule.Lookahead) != 1 || len(rule.Lookahead[0]) != 1 || rule.Lookahead[0][0] != 6 {
		t.Fatalf("lookahead Coverage = %#v, want [[6]]", rule.Lookahead)
	}

	t.Run("rejects duplicate coverage offsets", func(t *testing.T) {
		data := makeSubtable()
		binary.BigEndian.PutUint16(data[10:], 22)
		if _, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 16); err == nil {
			t.Fatal("accepted duplicate reverse-chain Coverage offsets")
		}
	})
	t.Run("rejects substitute count mismatch", func(t *testing.T) {
		data := makeSubtable()
		binary.BigEndian.PutUint16(data[12:], 2)
		if _, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 16); err == nil {
			t.Fatal("accepted substitute count that differs from input Coverage")
		}
	})
	t.Run("rejects output glyph outside font", func(t *testing.T) {
		data := makeSubtable()
		binary.BigEndian.PutUint16(data[14:], 16)
		if _, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 16); err == nil {
			t.Fatal("accepted out-of-range reverse-chain output glyph")
		}
	})
	t.Run("rejects input Coverage overlapping the header", func(t *testing.T) {
		data := makeSubtable()
		binary.BigEndian.PutUint16(data[2:], 14)
		if _, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 16); err == nil {
			t.Fatal("accepted input Coverage overlapping the substitution header")
		}
	})
	t.Run("rejects zero backtrack Coverage offset", func(t *testing.T) {
		data := makeSubtable()
		binary.BigEndian.PutUint16(data[6:], 0)
		if _, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 16); err == nil {
			t.Fatal("accepted zero backtrack Coverage offset")
		}
	})
	t.Run("rejects out-of-bounds lookahead Coverage offset", func(t *testing.T) {
		data := makeSubtable()
		binary.BigEndian.PutUint16(data[10:], 0xffff)
		if _, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 16); err == nil {
			t.Fatal("accepted out-of-bounds lookahead Coverage offset")
		}
	})
	t.Run("rejects truncated backtrack Coverage", func(t *testing.T) {
		data := makeSubtable()
		binary.BigEndian.PutUint16(data[10:], 27) // Make lookahead the backtrack Coverage's sibling boundary.
		if _, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 16); err == nil {
			t.Fatal("accepted backtrack Coverage truncated by its next sibling")
		}
	})
	t.Run("rejects input Coverage truncated by its next sibling", func(t *testing.T) {
		data := makeSubtable()
		binary.BigEndian.PutUint16(data[6:], 21) // Backtrack Coverage begins before input Coverage is complete.
		if _, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 16); err == nil {
			t.Fatal("accepted input Coverage truncated by the backtrack sibling")
		}
	})
	t.Run("rejects truncated lookahead Coverage", func(t *testing.T) {
		data := makeSubtable()
		binary.BigEndian.PutUint16(data[10:], 30) // Only four bytes remain for a six-byte Coverage.
		binary.BigEndian.PutUint16(data[32:], 1)  // Coverage glyph count; glyph payload is truncated.
		if _, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 16); err == nil {
			t.Fatal("accepted lookahead Coverage truncated at the subtable boundary")
		}
	})
	t.Run("rejects Coverage glyph outside font", func(t *testing.T) {
		data := makeSubtable()
		binary.BigEndian.PutUint16(data[32:], 16) // Lookahead Coverage glyph.
		if _, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 16); err == nil {
			t.Fatal("accepted out-of-range glyph in reverse-chain context Coverage")
		}
	})
}

func TestOpenTypeGSUBExtensionReverseChainSelectionAndExecution(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:offset+2], value) }
	gsub := make([]byte, 86)
	binary.BigEndian.PutUint32(gsub, 0x00010000)
	put16(gsub, 4, 10) // ScriptList
	put16(gsub, 6, 30) // FeatureList
	put16(gsub, 8, 46) // LookupList

	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 20, 0)
	put16(gsub, 22, 0)
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 28, 0)

	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 42, 0)

	put16(gsub, 46, 1) // One lookup.
	put16(gsub, 48, 4) // Lookup starts at 50.
	put16(gsub, 50, 7) // ExtensionSubst lookup.
	put16(gsub, 52, 0)
	put16(gsub, 54, 1)
	put16(gsub, 56, 8) // Extension subtable offset.
	put16(gsub, 58, 1) // ExtensionSubst format 1.
	put16(gsub, 60, 8) // Wrapped ReverseChainSingleSubst.
	binary.BigEndian.PutUint32(gsub[62:66], 8)
	put16(gsub, 66, 1) // ReverseChainSingleSubst format 1.
	put16(gsub, 68, 14) // Input Coverage.
	put16(gsub, 70, 0) // No backtrack coverages.
	put16(gsub, 72, 0) // No lookahead coverages.
	put16(gsub, 74, 1) // One substitute.
	put16(gsub, 76, 2) // Glyph 1 -> glyph 2.
	put16(gsub, 80, 1) // Coverage format 1.
	put16(gsub, 82, 1)
	put16(gsub, 84, 1)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 4)
	maxp := make([]byte, 6)
	put16(maxp, 4, 4)
	hmtx := make([]byte, 16)
	for i, advance := range []uint16{500, 400, 450, 700} { put16(hmtx, i*4, advance) }
	fontData := make([]byte, 0, len(gsub)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	cmap := make([]byte, 44)
	put16(cmap, 2, 1) // One encoding record.
	put16(cmap, 4, 3) // Windows platform.
	put16(cmap, 6, 1) // Unicode BMP encoding.
	binary.BigEndian.PutUint32(cmap[8:12], 12)
	put16(cmap, 12, 4) // Format 4.
	put16(cmap, 14, 32) // Subtable length.
	put16(cmap, 18, 4) // segCountX2 = 2 segments.
	put16(cmap, 20, 4)
	put16(cmap, 22, 1)
	put16(cmap, 24, 0)
	put16(cmap, 26, 0x61) // endCode: 'a'.
	put16(cmap, 28, 0xffff)
	put16(cmap, 30, 0)
	put16(cmap, 32, 0x61) // startCode: 'a'.
	put16(cmap, 34, 0xffff)
	put16(cmap, 36, uint16(0x10000+1-0x61)) // 'a' -> glyph 1.
	put16(cmap, 38, 1)
	put16(cmap, 40, 0)
	put16(cmap, 42, 0)
	appendTable("cmap", cmap)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: fontData, tables: tables}
	shaped, err := (SFNTShaper{Font: font}).ShapeText("a", TextStyle{FontSize: "20px"})
	if err != nil {
		t.Fatalf("ShapeText selected ExtensionSubst-wrapped Type 8: %v", err)
	}
	if len(shaped.Clusters) != 1 || shaped.Clusters[0].GlyphID != 2 {
		t.Fatalf("ExtensionSubst Type 8 ShapeText result = %#v, want glyph 2", shaped.Clusters)
	}
	if shaped.Clusters[0].Advance != 9 {
		t.Fatalf("ExtensionSubst Type 8 ShapeText advance = %v, want 9", shaped.Clusters[0].Advance)
	}

	t.Run("reject malformed extension offset", func(t *testing.T) {
		if _, _, err := parseOpenTypeGSUBExtensionSubtable([]byte{0, 1, 0, 8, 0, 0, 0, 0xff}); err == nil {
			t.Fatal("accepted out-of-bounds ExtensionSubst offset")
		}
	})
	t.Run("reject extension target with fewer than two payload bytes", func(t *testing.T) {
		data := []byte{0, 1, 0, 8, 0, 0, 0, 9, 0, 1}
		if _, _, err := parseOpenTypeGSUBExtensionSubtable(data); err == nil {
			t.Fatal("accepted ExtensionSubst target with only one remaining byte")
		}
	})
	t.Run("accept extension target at exact two-byte boundary", func(t *testing.T) {
		data := []byte{0, 1, 0, 1, 0, 0, 0, 8, 0xaa, 0xbb}
		wrappedType, payload, err := parseOpenTypeGSUBExtensionSubtable(data)
		if err != nil {
			t.Fatalf("parse exact-boundary ExtensionSubst target: %v", err)
		}
		if wrappedType != 1 || len(payload) != 2 || payload[0] != 0xaa || payload[1] != 0xbb {
			t.Fatalf("exact-boundary ExtensionSubst result = type %d payload %v, want type 1 and [170 187]", wrappedType, payload)
		}
	})
	t.Run("reject recursive extension wrapper", func(t *testing.T) {
		data := []byte{0, 1, 0, 7, 0, 0, 0, 8, 0, 1}
		if _, _, err := parseOpenTypeGSUBExtensionSubtable(data); err == nil {
			t.Fatal("accepted ExtensionSubst wrapping another ExtensionSubst")
		}
	})
}

func TestApplyOpenTypeReverseChainSingleSubstitution(t *testing.T) {
	rule := &openTypeReverseChainSingleSubstitutionRule{
		Backtrack: [][]uint16{{4}},
		Input: map[uint16]uint16{5: 9},
		Lookahead: [][]uint16{{6}},
	}
	t.Run("matches nearest-first backtrack and forward lookahead", func(t *testing.T) {
		clusters := []ShapedCluster{
			{GlyphID: 4, HasGlyph: true},
			{GlyphID: 5, HasGlyph: true},
			{GlyphID: 6, HasGlyph: true},
		}
		applyOpenTypeReverseChainSingleSubstitution(clusters, []*openTypeReverseChainSingleSubstitutionRule{rule}, gsubLookupFilter{})
		if clusters[1].GlyphID != 9 {
			t.Fatalf("target glyph = %d, want 9", clusters[1].GlyphID)
		}
	})
	t.Run("lookup flag ignored marks do not satisfy or block context", func(t *testing.T) {
		gdef := &gposGlyphDefinition{glyphClasses: make([]uint16, 16)}
		gdef.glyphClasses[7] = 3
		clusters := []ShapedCluster{
			{GlyphID: 4, HasGlyph: true},
			{GlyphID: 5, HasGlyph: true},
			{GlyphID: 7, HasGlyph: true},
			{GlyphID: 6, HasGlyph: true},
		}
		filter := gsubLookupFilter{lookupFlag: 0x0008, glyphDefinition: gdef}
		applyOpenTypeReverseChainSingleSubstitution(clusters, []*openTypeReverseChainSingleSubstitutionRule{rule}, filter)
		if clusters[1].GlyphID != 9 {
			t.Fatalf("target glyph with ignored mark = %d, want 9", clusters[1].GlyphID)
		}
	})
	t.Run("nonmatching context leaves glyph unchanged", func(t *testing.T) {
		clusters := []ShapedCluster{
			{GlyphID: 3, HasGlyph: true},
			{GlyphID: 5, HasGlyph: true},
			{GlyphID: 6, HasGlyph: true},
		}
		applyOpenTypeReverseChainSingleSubstitution(clusters, []*openTypeReverseChainSingleSubstitutionRule{rule}, gsubLookupFilter{})
		if clusters[1].GlyphID != 5 {
			t.Fatalf("nonmatching target glyph = %d, want 5", clusters[1].GlyphID)
		}
	})
	t.Run("mark filtering set skips marks outside the set in both context directions", func(t *testing.T) {
		gdef := &gposGlyphDefinition{glyphClasses: make([]uint16, 16), markGlyphSets: [][]uint16{{8}}}
		gdef.glyphClasses[7] = 3
		clusters := []ShapedCluster{
			{GlyphID: 4, HasGlyph: true},
			{GlyphID: 7, HasGlyph: true},
			{GlyphID: 5, HasGlyph: true},
			{GlyphID: 7, HasGlyph: true},
			{GlyphID: 6, HasGlyph: true},
		}
		filter := gsubLookupFilter{lookupFlag: 0x0010, markFilteringSet: 0, glyphDefinition: gdef}
		applyOpenTypeReverseChainSingleSubstitution(clusters, []*openTypeReverseChainSingleSubstitutionRule{rule}, filter)
		if clusters[2].GlyphID != 9 {
			t.Fatalf("target glyph with marks excluded by MarkFilteringSet = %d, want 9", clusters[2].GlyphID)
		}
	})
	t.Run("mark filtering set retains included marks in context", func(t *testing.T) {
		gdef := &gposGlyphDefinition{glyphClasses: make([]uint16, 16), markGlyphSets: [][]uint16{{7}}}
		gdef.glyphClasses[7] = 3
		clusters := []ShapedCluster{
			{GlyphID: 4, HasGlyph: true},
			{GlyphID: 7, HasGlyph: true},
			{GlyphID: 5, HasGlyph: true},
			{GlyphID: 6, HasGlyph: true},
		}
		filter := gsubLookupFilter{lookupFlag: 0x0010, markFilteringSet: 0, glyphDefinition: gdef}
		applyOpenTypeReverseChainSingleSubstitution(clusters, []*openTypeReverseChainSingleSubstitutionRule{rule}, filter)
		if clusters[2].GlyphID != 5 {
			t.Fatalf("target glyph with included mark in backtrack = %d, want unchanged glyph 5", clusters[2].GlyphID)
		}
	})
	t.Run("mark attachment type filters nonmatching marks", func(t *testing.T) {
		gdef := &gposGlyphDefinition{glyphClasses: make([]uint16, 16), markAttachClasses: make([]uint16, 16)}
		gdef.glyphClasses[7] = 3
		gdef.markAttachClasses[7] = 2
		clusters := []ShapedCluster{
			{GlyphID: 4, HasGlyph: true},
			{GlyphID: 7, HasGlyph: true},
			{GlyphID: 5, HasGlyph: true},
			{GlyphID: 7, HasGlyph: true},
			{GlyphID: 6, HasGlyph: true},
		}
		filter := gsubLookupFilter{lookupFlag: 0x0100, glyphDefinition: gdef}
		applyOpenTypeReverseChainSingleSubstitution(clusters, []*openTypeReverseChainSingleSubstitutionRule{rule}, filter)
		if clusters[2].GlyphID != 9 {
			t.Fatalf("target glyph with nonmatching mark attachment type = %d, want 9", clusters[2].GlyphID)
		}
	})
	t.Run("processes overlapping substitutions from right to left", func(t *testing.T) {
		rules := []*openTypeReverseChainSingleSubstitutionRule{
			{Backtrack: [][]uint16{{5}}, Input: map[uint16]uint16{6: 8}},
			{Input: map[uint16]uint16{5: 9}, Lookahead: [][]uint16{{6}}},
		}
		clusters := []ShapedCluster{{GlyphID: 5, HasGlyph: true}, {GlyphID: 6, HasGlyph: true}}
		applyOpenTypeReverseChainSingleSubstitution(clusters, rules, gsubLookupFilter{})
		if clusters[0].GlyphID != 5 || clusters[1].GlyphID != 8 {
			t.Fatalf("overlapping ReverseChain substitutions = [%d %d], want [5 8] after right-to-left processing", clusters[0].GlyphID, clusters[1].GlyphID)
		}
	})
}

func TestOpenTypeSingleSubstitutionFormats(t *testing.T) {
	format1 := []byte{0, 1, 0, 8, 0, 2, 0, 0, 0, 1, 0, 1, 0, 5}
	got, err := parseOpenTypeSingleSubstitutionSubtable(format1, 16)
	if err != nil { t.Fatal(err) }
	if got[5] != 7 { t.Fatalf("format 1 substitution = %d, want 7", got[5]) }
	format2 := []byte{0, 2, 0, 8, 0, 1, 0, 9, 0, 1, 0, 1, 0, 5}
	got, err = parseOpenTypeSingleSubstitutionSubtable(format2, 16)
	if err != nil { t.Fatal(err) }
	if got[5] != 9 { t.Fatalf("format 2 substitution = %d, want 9", got[5]) }
	format2[4], format2[5] = 0, 2
	if _, err := parseOpenTypeSingleSubstitutionSubtable(format2, 16); err == nil { t.Fatal("accepted mismatched format-2 substitute count") }
	format2 = []byte{0, 2, 0, 8, 0, 2, 0, 9, 0, 1, 0, 2, 0, 5, 0, 6}
	if _, err := parseOpenTypeSingleSubstitutionSubtable(format2, 16); err == nil { t.Fatal("accepted substitute array overlapping Coverage") }
}

func TestApplyOpenTypeContextSubstitutionRule(t *testing.T) {
	rule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{3}, {5}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 2},
			{SequenceIndex: 1, LookupListIndex: 3},
		},
	}
	substitutions := map[uint16]openTypeSingleSubstitutionLookup{
		2: {{3: 7}},
		3: {{5: 8}},
	}
	clusters := []ShapedCluster{{GlyphID: 3, HasGlyph: true}, {GlyphID: 5, HasGlyph: true}}
	if !applyOpenTypeContextSubstitutionRule(&clusters, 0, rule, substitutions, nil) {
		t.Fatal("expected contextual input sequence to match")
	}
	if clusters[0].GlyphID != 7 || clusters[1].GlyphID != 8 {
		t.Fatalf("context lookup results = [%d %d], want [7 8]", clusters[0].GlyphID, clusters[1].GlyphID)
	}
	unmatched := []ShapedCluster{{GlyphID: 4, HasGlyph: true}, {GlyphID: 5, HasGlyph: true}}
	if applyOpenTypeContextSubstitutionRule(&unmatched, 0, rule, substitutions, nil) {
		t.Fatal("unexpectedly matched a glyph outside the input Coverage")
	}
	if unmatched[0].GlyphID != 4 || unmatched[1].GlyphID != 5 {
		t.Fatalf("unmatched glyph sequence was modified: %#v", unmatched)
	}
}

func TestApplyOpenTypeContextSubstitutionSkipsIgnoredMark(t *testing.T) {
	gdef := &gposGlyphDefinition{glyphClasses: []uint16{1, 0, 3}, hasGlyphClassDef: true}
	rule := &openTypeContextSubstitutionRule{Input: [][]uint16{{0}, {1}}}
	clusters := []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "\u0301", HasGlyph: true},
		{GlyphID: 1, Text: "b", HasGlyph: true},
	}
	if !applyOpenTypeContextSubstitutionRuleWithFlags(&clusters, 0, rule, nil, nil, 0x0008, 0, gdef, nil, nil) {
		t.Fatal("expected context to match across ignored mark")
	}
	if len(clusters) != 3 || clusters[1].GlyphID != 2 || clusters[1].Text != "\u0301" {
		t.Fatalf("ignored mark was not preserved: %#v", clusters)
	}
}

func TestOpenTypeGSUBLookupFlagFiltersGlyphs(t *testing.T) {
	gdef := &gposGlyphDefinition{
		glyphClasses: []uint16{1, 2, 3, 3, 3},
		markAttachClasses: []uint16{0, 0, 1, 2, 1},
		markGlyphSets: [][]uint16{{2, 4}},
	}
	cases := []struct {
		name string
		filter gsubLookupFilter
		glyph uint16
		want bool
	}{
		{name: "ignore base", filter: gsubLookupFilter{lookupFlag: 0x0002, glyphDefinition: gdef}, glyph: 0, want: true},
		{name: "ignore ligature", filter: gsubLookupFilter{lookupFlag: 0x0004, glyphDefinition: gdef}, glyph: 1, want: true},
		{name: "ignore marks", filter: gsubLookupFilter{lookupFlag: 0x0008, glyphDefinition: gdef}, glyph: 2, want: true},
		{name: "matching attachment class", filter: gsubLookupFilter{lookupFlag: 0x0100, glyphDefinition: gdef}, glyph: 2, want: false},
		{name: "different attachment class", filter: gsubLookupFilter{lookupFlag: 0x0200, glyphDefinition: gdef}, glyph: 2, want: true},
		{name: "mark filtering set member", filter: gsubLookupFilter{lookupFlag: 0x0010, glyphDefinition: gdef}, glyph: 4, want: false},
		{name: "mark filtering set nonmember", filter: gsubLookupFilter{lookupFlag: 0x0010, glyphDefinition: gdef}, glyph: 3, want: true},
		{name: "mark filtering set takes precedence", filter: gsubLookupFilter{lookupFlag: 0x0210, glyphDefinition: gdef}, glyph: 2, want: false},
		{name: "ignore marks takes precedence", filter: gsubLookupFilter{lookupFlag: 0x0218, glyphDefinition: gdef}, glyph: 2, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := gsubLookupIgnoresGlyph(tc.filter, tc.glyph); got != tc.want {
				t.Fatalf("gsubLookupIgnoresGlyph(%#v, %d) = %v, want %v", tc.filter, tc.glyph, got, tc.want)
			}
		})
	}
}

func TestApplyOpenTypeNestedLigaturePreservesIgnoredMark(t *testing.T) {
	gdef := &gposGlyphDefinition{glyphClasses: []uint16{1, 0, 3, 2}, hasGlyphClassDef: true}
	clusters := []ShapedCluster{
		{GlyphID: 0, Text: "f", HasGlyph: true},
		{GlyphID: 2, Text: "\u0301", HasGlyph: true},
		{GlyphID: 1, Text: "i", HasGlyph: true},
	}
	rules := map[uint16][]openTypeLigatureRule{0: {{OutputGlyph: 3, Components: []uint16{1}}}}
	updated, removed, matched := applyOpenTypeNestedLigatureFiltered(clusters, 0, rules, gsubLookupFilter{lookupFlag: 0x0008, glyphDefinition: gdef})
	if !matched || len(removed) != 0 || len(updated) != 3 {
		t.Fatalf("filtered ligature result = %#v removed=%v matched=%v", updated, removed, matched)
	}
	if updated[0].GlyphID != 3 || !updated[0].HasGlyph ||
		updated[1].GlyphID != 2 || !updated[1].HasGlyph || updated[1].Text != "\u0301" ||
		!updated[1].LigatureSpanContinuation ||
		updated[2].HasGlyph || updated[2].Text != "i" || !updated[2].LigatureSpanContinuation {
		t.Fatalf("ligature did not preserve ignored mark and component source clusters: %#v", updated)
	}
	if err := ValidateShapedText("f\u0301i", ShapedText{Clusters: updated}); err != nil {
		t.Fatalf("ligature changed ignored-mark source order: %v", err)
	}
}

func TestApplyOpenTypeContextNestedLigature(t *testing.T) {
	rule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{3}, {5}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 4},
			{SequenceIndex: 0, LookupListIndex: 5},
		},
	}
	clusters := []ShapedCluster{
		{GlyphID: 3, Text: "a", HasGlyph: true},
		{GlyphID: 5, Text: "b", HasGlyph: true},
	}
	ligatures := map[uint16]map[uint16][]openTypeLigatureRule{
		4: {3: {{OutputGlyph: 9, Components: []uint16{5}}}},
	}
	substitutions := map[uint16]openTypeSingleSubstitutionLookup{5: {{9: 10}}}
	if !applyOpenTypeContextSubstitutionRule(&clusters, 0, rule, substitutions, ligatures) {
		t.Fatal("expected contextual sequence to match")
	}
	if len(clusters) != 1 || clusters[0].GlyphID != 10 || clusters[0].Text != "ab" {
		t.Fatalf("nested ligature result = %#v, want one glyph 10 with text ab", clusters)
	}
	if len(clusters[0].LigatureComponents) != 2 || clusters[0].LigatureComponents[0] != "a" || clusters[0].LigatureComponents[1] != "b" {
		t.Fatalf("ligature components = %#v, want [a b]", clusters[0].LigatureComponents)
	}

	// A nested ligature consumes the second contextual input while an ignored
	// mark remains between its components. The following action targets the
	// third contextual input, whose cluster index must shift after the merge.
	gdef := &gposGlyphDefinition{glyphClasses: make([]uint16, 8)}
	gdef.glyphClasses[2] = 3 // Mark glyph, ignored by both contextual lookups.
	clusters = []ShapedCluster{
		{GlyphID: 3, Text: "f", HasGlyph: true},
		{GlyphID: 2, Text: "\u0301", HasGlyph: true},
		{GlyphID: 5, Text: "i", HasGlyph: true},
		{GlyphID: 7, Text: "x", HasGlyph: true},
	}
	remapRule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{3}, {5}, {7}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 4},
			{SequenceIndex: 2, LookupListIndex: 5},
		},
	}
	remapLigatures := map[uint16]map[uint16][]openTypeLigatureRule{
		4: {3: {{OutputGlyph: 9, Components: []uint16{5}}}},
	}
	remapSubstitutions := map[uint16]openTypeSingleSubstitutionLookup{
		5: {{7: 8}},
	}
	matched, removed, err := applyOpenTypeContextSubstitutionRuleGraph(
		&clusters, 0, remapRule, remapSubstitutions, nil, remapLigatures, nil,nil, nil, 
		0x0008, 0, gdef, map[uint16]uint16{4: 0x0008, 5: 0x0008}, nil, nil, 0,
	)
	if err != nil {
		t.Fatalf("execute contextual ligature with later SequenceIndex: %v", err)
	}
	if !matched || len(removed) != 0 {
		t.Fatalf("contextual match/removals = %v/%v, want true/[] because non-contiguous ligatures retain source clusters", matched, removed)
	}
	if len(clusters) != 4 || clusters[0].GlyphID != 9 || clusters[1].GlyphID != 2 ||
		clusters[2].HasGlyph || !clusters[2].LigatureSpanContinuation || clusters[3].GlyphID != 8 {
		t.Fatalf("SequenceIndex stability after ignored-mark ligature = %#v, want [ligature mark source-only-component substituted-third-input]", clusters)
	}
	if clusters[1].Text != "\u0301" || clusters[2].Text != "i" || clusters[3].Text != "x" {
		t.Fatalf("ignored mark, consumed source component, or later input text was not preserved: %#v", clusters)
	}

	// Two ordered nested ligature actions must each remap later contextual
	// SequenceIndex targets, while removals are reported in the entry space.
	clusters = []ShapedCluster{
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
		{GlyphID: 3, Text: "c", HasGlyph: true},
		{GlyphID: 4, Text: "d", HasGlyph: true},
		{GlyphID: 5, Text: "e", HasGlyph: true},
		{GlyphID: 6, Text: "f", HasGlyph: true},
	}
	multipleRule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{1}, {2}, {3}, {4}, {5}, {6}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 6},
			{SequenceIndex: 4, LookupListIndex: 7},
		},
	}
	multipleLigatures := map[uint16]map[uint16][]openTypeLigatureRule{
		6: {1: {{OutputGlyph: 11, Components: []uint16{2}}}},
		7: {5: {{OutputGlyph: 15, Components: []uint16{6}}}},
	}
	matched, removed, err = applyOpenTypeContextSubstitutionRuleGraph(
		&clusters, 0, multipleRule, nil, nil, multipleLigatures, nil,nil, nil, 
		0, 0, nil, nil, nil, nil, 0,
	)
	if err != nil {
		t.Fatalf("execute consecutive nested ligature actions: %v", err)
	}
	if !matched || len(removed) != 2 || removed[0] != 1 || removed[1] != 5 {
		t.Fatalf("consecutive ligature match/removals = %v/%v, want true/[1 5] in entry coordinates", matched, removed)
	}
	if len(clusters) != 4 || clusters[0].GlyphID != 11 || clusters[0].Text != "ab" ||
		clusters[1].GlyphID != 3 || clusters[2].GlyphID != 4 ||
		clusters[3].GlyphID != 15 || clusters[3].Text != "ef" {
		t.Fatalf("consecutive nested ligature result = %#v, want [11 3 4 15]", clusters)
	}
	if len(clusters[0].LigatureComponents) != 2 || clusters[0].LigatureComponents[0] != "a" || clusters[0].LigatureComponents[1] != "b" ||
		len(clusters[3].LigatureComponents) != 2 || clusters[3].LigatureComponents[0] != "e" || clusters[3].LigatureComponents[1] != "f" {
		t.Fatalf("consecutive ligature components were not preserved: %#v", clusters)
	}
}


func TestApplyOpenTypeNestedContextMultipleLigatureRemovalRemapping(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 90, Text: "prefix", HasGlyph: true},
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
		{GlyphID: 3, Text: "c", HasGlyph: true},
		{GlyphID: 4, Text: "d", HasGlyph: true},
		{GlyphID: 5, Text: "e", HasGlyph: true},
		{GlyphID: 6, Text: "f", HasGlyph: true},
		{GlyphID: 99, Text: "suffix", HasGlyph: true},
	}
	innerRule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{1}, {2}, {3}, {4}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 10},
			{SequenceIndex: 2, LookupListIndex: 11},
		},
	}
	outerRule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{1}, {2}, {3}, {4}, {5}, {6}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 8},
			{SequenceIndex: 5, LookupListIndex: 9},
		},
	}
	ligatures := map[uint16]map[uint16][]openTypeLigatureRule{
		10: {1: {{OutputGlyph: 11, Components: []uint16{2}}}},
		11: {3: {{OutputGlyph: 14, Components: []uint16{4}}}},
	}
	substitutions := map[uint16]openTypeSingleSubstitutionLookup{
		9: {{6: 16}},
	}
	matched, removed, err := applyOpenTypeContextSubstitutionRuleGraph(
		&clusters, 1, outerRule, substitutions, nil, ligatures,
		map[uint16][]*openTypeContextSubstitutionRule{8: {innerRule}},nil, nil, 
		0, 0, nil, nil, nil, nil, 0,
	)
	if err != nil {
		t.Fatalf("execute nested ContextSubst with multiple inner ligatures: %v", err)
	}
	if !matched {
		t.Fatal("outer ContextSubst did not match")
	}
	if len(removed) != 2 || removed[0] != 2 || removed[1] != 4 {
		t.Fatalf("nested ContextSubst removals = %v, want [2 4] in outer entry coordinates", removed)
	}
	if len(clusters) != 6 ||
		clusters[0].GlyphID != 90 || clusters[0].Text != "prefix" ||
		clusters[1].GlyphID != 11 || clusters[1].Text != "ab" ||
		clusters[2].GlyphID != 14 || clusters[2].Text != "cd" ||
		clusters[3].GlyphID != 5 || clusters[3].Text != "e" ||
		clusters[4].GlyphID != 16 || clusters[4].Text != "f" ||
		clusters[5].GlyphID != 99 || clusters[5].Text != "suffix" {
		t.Fatalf("nested ContextSubst remapping result = %#v, want [90 11 14 5 16 99]", clusters)
	}
	if len(clusters[1].LigatureComponents) != 2 ||
		clusters[1].LigatureComponents[0] != "a" || clusters[1].LigatureComponents[1] != "b" ||
		len(clusters[2].LigatureComponents) != 2 ||
		clusters[2].LigatureComponents[0] != "c" || clusters[2].LigatureComponents[1] != "d" {
		t.Fatalf("nested ligature component text was not preserved: %#v", clusters)
	}
}


func TestApplyOpenTypeContextMultipleSubstRemapsLaterSequenceIndex(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 3, Text: "a", HasGlyph: true},
		{GlyphID: 5, Text: "b", HasGlyph: true},
	}
	rule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{3}, {5}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 4},
			// The first action expands input 0. Input 1 must then resolve
			// to the shifted third cluster, not the inserted second glyph.
			{SequenceIndex: 1, LookupListIndex: 5},
		},
	}
	multiples := map[uint16]openTypeMultipleSubstitutionLookup{
		4: {{3: {7, 8}}},
	}
	substitutions := map[uint16]openTypeSingleSubstitutionLookup{
		5: {{5: 9}},
	}
	matched, removed, err := applyOpenTypeContextSubstitutionRuleGraph(
		&clusters, 0, rule, substitutions, multiples, nil, nil,nil, nil, 
		0, 0, nil, nil, nil, nil, 0,
	)
	if err != nil {
		t.Fatalf("execute MultipleSubst with shifted later SequenceIndex: %v", err)
	}
	if !matched || len(removed) != 0 {
		t.Fatalf("MultipleSubst contextual match/removals = %v/%v, want true/[]", matched, removed)
	}
	if len(clusters) != 3 || clusters[0].GlyphID != 7 || clusters[1].GlyphID != 8 || clusters[2].GlyphID != 9 {
		t.Fatalf("MultipleSubst SequenceIndex remapping result = %#v, want glyphs [7 8 9]", clusters)
	}
	if clusters[0].Text != "a" || clusters[1].Text != "" || clusters[2].Text != "b" {
		t.Fatalf("MultipleSubst SequenceIndex remapping text = %#v, want [a empty b]", clusters)
	}

	// If a later ligature combines all descendants of an expanded source,
	// the original source remains represented by the ligature and must not be
	// reported as removed; unrelated following glyphs remain in the run.
	clusters = []ShapedCluster{{GlyphID: 3, Text: "a", HasGlyph: true}, {GlyphID: 5, Text: "b", HasGlyph: true}}
	partialRule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{3}, {5}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 4},
			{SequenceIndex: 0, LookupListIndex: 6},
		},
	}
	partialMultiples := map[uint16]openTypeMultipleSubstitutionLookup{4: {{3: {7, 8}}}}
	partialLigatures := map[uint16]map[uint16][]openTypeLigatureRule{
		6: {7: {{OutputGlyph: 9, Components: []uint16{8}}}},
	}
	matched, removed, err = applyOpenTypeContextSubstitutionRuleGraph(
		&clusters, 0, partialRule, nil, partialMultiples, partialLigatures, nil,nil, nil, 
		0, 0, nil, nil, nil, nil, 0,
	)
	if err != nil {
		t.Fatalf("execute ligature over one MultipleSubst descendant: %v", err)
	}
	if !matched || len(removed) != 0 || len(clusters) != 2 ||
		clusters[0].GlyphID != 9 || clusters[1].GlyphID != 5 {
		t.Fatalf("MultipleSubst descendant ligature result = matched %v, removed %v, clusters %#v; want true/[]/[9 5]", matched, removed, clusters)
	}
	if clusters[0].Text != "a" || clusters[0].LigatureComponents == nil || len(clusters[0].LigatureComponents) != 2 {
		t.Fatalf("MultipleSubst descendant ligature source metadata = %#v; want both expanded descendants retained in glyph 9", clusters[0])
	}
}

func TestApplyOpenTypeContextConsumedSequenceIndexRemapsToLigature(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 3, Text: "a", HasGlyph: true},
		{GlyphID: 5, Text: "b", HasGlyph: true},
	}
	rule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{3}, {5}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 4},
			// Input 1 is consumed by the first ligature. Its contextual
			// target must resolve to the resulting ligature glyph.
			{SequenceIndex: 1, LookupListIndex: 5},
			// The original ligature-head input must resolve to that same glyph.
			{SequenceIndex: 0, LookupListIndex: 6},
		},
	}
	ligatures := map[uint16]map[uint16][]openTypeLigatureRule{
		4: {3: {{OutputGlyph: 9, Components: []uint16{5}}}},
	}
	substitutions := map[uint16]openTypeSingleSubstitutionLookup{
		5: {{9: 10}},
		6: {{10: 11}},
	}
	matched, removed, err := applyOpenTypeContextSubstitutionRuleGraph(
		&clusters, 0, rule, substitutions, nil, ligatures, nil,nil, nil, 
		0, 0, nil, nil, nil, nil, 0,
	)
	if err != nil {
		t.Fatalf("execute records targeting consumed contextual input: %v", err)
	}
	if !matched || len(removed) != 1 || removed[0] != 1 {
		t.Fatalf("consumed-input contextual match/removals = %v/%v, want true/[1]", matched, removed)
	}
	if len(clusters) != 1 || clusters[0].GlyphID != 11 || clusters[0].Text != "ab" {
		t.Fatalf("consumed SequenceIndex remapping result = %#v, want one glyph 11 with text ab", clusters)
	}
	if len(clusters[0].LigatureComponents) != 2 ||
		clusters[0].LigatureComponents[0] != "a" || clusters[0].LigatureComponents[1] != "b" {
		t.Fatalf("consumed SequenceIndex changed ligature components: %#v", clusters[0].LigatureComponents)
	}
}

func TestApplyOpenTypeContextNestedLigatureUnmatched(t *testing.T) {
	rule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{3}, {5}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: 4}},
	}
	clusters := []ShapedCluster{{GlyphID: 3, Text: "a", HasGlyph: true}, {GlyphID: 7, Text: "x", HasGlyph: true}}
	ligatures := map[uint16]map[uint16][]openTypeLigatureRule{4: {3: {{OutputGlyph: 9, Components: []uint16{5}}}}}
	if applyOpenTypeContextSubstitutionRule(&clusters, 0, rule, nil, ligatures) {
		t.Fatal("unexpectedly matched a context outside the input Coverage")
	}
	if len(clusters) != 2 || clusters[0].GlyphID != 3 || clusters[1].GlyphID != 7 {
		t.Fatalf("unmatched sequence was modified: %#v", clusters)
	}
}


func TestSFNTShaperExecutesInterleavedGSUBLookupTypesInLookupListOrder(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}

	// GSUB 1.0: Lookup 0 ContextSubst changes glyph 0 -> 1 through
	// nested lookup 2; Lookup 1 then ligates glyphs 1+2 -> 3.
	// The previous grouped ligature-then-context pipeline could not produce
	// glyph 3 because the ligature lookup ran before glyph 0 became glyph 1.
	gsub := make([]byte, 134)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	put16(gsub, 4, 10) // ScriptList
	put16(gsub, 6, 30) // FeatureList
	put16(gsub, 8, 46) // LookupList

	// DFLT script with one default LangSys selecting feature 0.
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4) // Script default LangSys offset
	put16(gsub, 20, 0) // No language-specific records
	put16(gsub, 22, 0) // lookupOrder
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 28, 0)

	// Feature 0 selects contextual lookup 0 followed by ligature lookup 1.
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 38, 0) // FeatureParams
	put16(gsub, 40, 2)
	put16(gsub, 42, 0)
	put16(gsub, 44, 1)

	// LookupList: type-5 at index 0, type-4 at index 1, nested type-1 at 2.
	put16(gsub, 46, 3)
	put16(gsub, 48, 8)
	put16(gsub, 50, 34)
	put16(gsub, 52, 66)

	// Lookup 0: ContextSubst Format 3, glyph 0 invokes nested lookup 2.
	put16(gsub, 54, 5)
	put16(gsub, 56, 0)
	put16(gsub, 58, 1)
	put16(gsub, 60, 8)
	put16(gsub, 62, 3)
	put16(gsub, 64, 1)  // glyphCount
	put16(gsub, 66, 1)  // substCount
	put16(gsub, 68, 12) // Coverage offset
	put16(gsub, 70, 0)  // SequenceIndex
	put16(gsub, 72, 2)  // LookupListIndex: nested SingleSubst
	put16(gsub, 74, 1)  // Coverage format 1
	put16(gsub, 76, 1)
	put16(gsub, 78, 0)

	// Lookup 1: LigatureSubst Format 1, glyphs 1+2 -> glyph 3.
	put16(gsub, 80, 4)
	put16(gsub, 82, 0)
	put16(gsub, 84, 1)
	put16(gsub, 86, 8)
	put16(gsub, 88, 1)
	put16(gsub, 90, 18) // Coverage follows the LigatureSet.
	put16(gsub, 92, 1)  // LigatureSet count
	put16(gsub, 94, 8)  // LigatureSet offset within LigatureSubst
	put16(gsub, 96, 1)  // LigatureSet contains one ligature
	put16(gsub, 98, 4)  // Ligature table offset within set
	put16(gsub, 100, 3) // Ligature output glyph
	put16(gsub, 102, 2) // Component count
	put16(gsub, 104, 2) // Second component glyph
	put16(gsub, 106, 1) // Coverage format 1
	put16(gsub, 108, 1)
	put16(gsub, 110, 1) // First component glyph

	// Lookup 2: nested SingleSubst Format 2, glyph 0 -> glyph 1.
	put16(gsub, 112, 1)
	put16(gsub, 114, 0)
	put16(gsub, 116, 1)
	put16(gsub, 118, 8)
	put16(gsub, 120, 2)
	put16(gsub, 122, 8) // Coverage offset
	put16(gsub, 124, 1)
	put16(gsub, 126, 1)
	put16(gsub, 128, 1) // Coverage format 1
	put16(gsub, 130, 1)
	put16(gsub, 132, 0)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 4)
	maxp := make([]byte, 6)
	put16(maxp, 4, 4)
	hmtx := make([]byte, 16)
	for i, advance := range []uint16{500, 400, 450, 700} {
		put16(hmtx, i*4, advance)
	}
	fontData := make([]byte, 0, len(gsub)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: fontData, tables: tables}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply interleaved GSUB lookups: %v", err)
	}
	if len(shaped.Clusters) != 1 || shaped.Clusters[0].GlyphID != 3 {
		t.Fatalf("interleaved GSUB result = %#v, want one ligature glyph 3", shaped.Clusters)
	}
	if shaped.Clusters[0].Advance != 700 {
		t.Fatalf("ligature advance = %v, want 700 after one final metric recomputation", shaped.Clusters[0].Advance)
	}

	// Reuse the same valid SFNT fixture but make Lookup 1 a ContextSubst
	// that references Lookup 2. Lookup 0 also references Lookup 1, so the
	// parser must discover the second-level SingleSubst through the graph.
	graphData := append([]byte(nil), font.data...)
	graphGSUB := graphData[:len(gsub)]
	put16(graphGSUB, 72, 1) // Lookup 0 -> nested ContextSubst lookup 1.
	for i := 80; i < 112; i++ {
		graphGSUB[i] = 0
	}
	put16(graphGSUB, 80, 5)  // Lookup 1: ContextSubst.
	put16(graphGSUB, 82, 0)
	put16(graphGSUB, 84, 1)
	put16(graphGSUB, 86, 8)
	put16(graphGSUB, 88, 3)  // ContextSubst Format 3.
	put16(graphGSUB, 90, 1)  // One input glyph.
	put16(graphGSUB, 92, 1)  // One nested lookup record.
	put16(graphGSUB, 94, 12) // Coverage follows the record.
	put16(graphGSUB, 96, 0)  // SequenceIndex.
	put16(graphGSUB, 98, 2)  // Lookup 2: SingleSubst.
	put16(graphGSUB, 100, 1) // Coverage Format 1.
	put16(graphGSUB, 102, 1)
	put16(graphGSUB, 104, 1)
	graphFont := &FontContainer{data: graphData, tables: font.tables}
	graphLookups, err := graphFont.parseSelectedGSUBContextSubstitutionLookupsWithCoordinates(nil)
	if err != nil {
		t.Fatalf("parse nested ContextSubst lookup graph: %v", err)
	}
	if len(graphLookups) == 0 {
		t.Fatal("expected selected root ContextSubst lookup")
	}
	root := graphLookups[0]
	if nested := root.NestedContexts[1]; len(nested) != 1 {
		t.Fatalf("nested ContextSubst rules = %d, want 1", len(nested))
	}
	if nested := root.Substitutions[2]; len(nested) != 1 || nested[0][0] != 1 {
		t.Fatalf("second-level SingleSubst was not discovered: %#v", nested)
	}
	put16(graphGSUB, 104, 0) // Nested ContextSubst Coverage matches glyph 0.
	graphShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	if err := (SFNTShaper{Font: graphFont}).applyGSUBSubstitutions(&graphShaped, 1); err != nil {
		t.Fatalf("execute parsed nested ContextSubst graph: %v", err)
	}
	if len(graphShaped.Clusters) != 1 || graphShaped.Clusters[0].GlyphID != 1 {
		t.Fatalf("parsed nested ContextSubst result = %#v, want glyph 1", graphShaped.Clusters)
	}

	// Replace the second-level nested SingleSubst with ReverseChainSingleSubst
	// and verify the contextual action dispatches Type 8 at its target index.
	const reverseChainGrowth = 4
	reverseChainData := make([]byte, len(graphData)+reverseChainGrowth)
	copy(reverseChainData[:len(gsub)], graphData[:len(gsub)])
	copy(reverseChainData[len(gsub)+reverseChainGrowth:], graphData[len(gsub):])
	reverseChainGSUB := reverseChainData[:len(gsub)+reverseChainGrowth]
	put16(reverseChainGSUB, 112, 8)  // Lookup 2: ReverseChainSingleSubst.
	put16(reverseChainGSUB, 114, 0)
	put16(reverseChainGSUB, 116, 1)
	put16(reverseChainGSUB, 118, 8)
	put16(reverseChainGSUB, 120, 1)  // ReverseChainSingleSubst Format 1.
	put16(reverseChainGSUB, 122, 12) // Coverage follows the substitute array.
	put16(reverseChainGSUB, 124, 0)  // No backtrack coverages.
	put16(reverseChainGSUB, 126, 0)  // No lookahead coverages.
	put16(reverseChainGSUB, 128, 1)  // One substitute glyph.
	put16(reverseChainGSUB, 130, 1)  // Glyph 0 -> glyph 1.
	put16(reverseChainGSUB, 132, 1)  // Coverage Format 1.
	put16(reverseChainGSUB, 134, 1)
	put16(reverseChainGSUB, 136, 0)
	reverseChainTables := make(map[string]FontTable, len(font.tables))
	for tag, table := range font.tables {
		if tag == "GSUB" {
			table.Length = uint32(len(reverseChainGSUB))
		} else if table.Offset >= uint32(len(gsub)) {
			table.Offset += reverseChainGrowth
		}
		reverseChainTables[tag] = table
	}
	reverseChainFont := &FontContainer{data: reverseChainData, tables: reverseChainTables}
	reverseChainShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	if err := (SFNTShaper{Font: reverseChainFont}).applyGSUBSubstitutions(&reverseChainShaped, 1); err != nil {
		t.Fatalf("execute nested ReverseChainSingleSubst graph: %v", err)
	}
	if len(reverseChainShaped.Clusters) != 1 || reverseChainShaped.Clusters[0].GlyphID != 1 {
		t.Fatalf("nested ReverseChainSingleSubst graph result = %#v, want glyph 1", reverseChainShaped.Clusters)
	}

	// Turn the second-level action into a reference back to the root lookup.
	// This is a real GSUB table cycle (Lookup 0 -> Lookup 1 -> Lookup 0), not
	// merely an in-memory graph passed directly to the executor.
	cycleData := append([]byte(nil), graphData...)
	cycleGSUB := cycleData[:len(gsub)]
	put16(cycleGSUB, 98, 0) // Nested ContextSubst now invokes root Lookup 0.
	cycleFont := &FontContainer{data: cycleData, tables: font.tables}
	cycleShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	if err := (SFNTShaper{Font: cycleFont}).applyGSUBSubstitutions(&cycleShaped, 1); err == nil || !strings.Contains(err.Error(), "cyclic GSUB nested lookup") {
		t.Fatalf("cyclic font-table nested ContextSubst error = %v, want cycle rejection", err)
	}

	// A malformed LookupListIndex in a second-level ContextSubst must be
	// rejected while parsing the lookup graph, before any glyph is changed.
	invalidReferenceData := append([]byte(nil), graphData...)
	invalidReferenceGSUB := invalidReferenceData[:len(gsub)]
	put16(invalidReferenceGSUB, 98, 3) // LookupList has indices [0, 1, 2].
	invalidReferenceFont := &FontContainer{data: invalidReferenceData, tables: font.tables}
	invalidReferenceShaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
	}}
	invalidReferenceErr := (SFNTShaper{Font: invalidReferenceFont}).applyGSUBSubstitutions(&invalidReferenceShaped, 1)
	if invalidReferenceErr == nil || !strings.Contains(invalidReferenceErr.Error(), "lookup index out of range") {
		t.Fatalf("malformed second-level LookupListIndex error = %v, want lookup index out of range", invalidReferenceErr)
	}
	if len(invalidReferenceShaped.Clusters) != 2 ||
		invalidReferenceShaped.Clusters[0].GlyphID != 0 ||
		invalidReferenceShaped.Clusters[1].GlyphID != 2 {
		t.Fatalf("malformed nested lookup changed glyphs before parse failure: %#v", invalidReferenceShaped.Clusters)
	}

	for _, tc := range []struct {
		name       string
		mutate     func([]byte)
		wantError  string
	}{
		{
			name: "nested lookup header truncated",
			mutate: func(data []byte) {
				// LookupList[1] begins with fewer than the six required header bytes.
				put16(data, 50, 84) // LookupList starts at 46; 46 + 84 = len(GSUB) - 4.
			},
			wantError: "lookup 1 offset out of bounds",
		},
		{
			name: "nested subtable offset out of bounds",
			mutate: func(data []byte) {
				// Lookup 1 starts at byte 80; its first subtable offset is at 86.
				put16(data, 86, 0xffff)
			},
			wantError: "lookup 1 subtable 0 offset out of bounds",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			malformedData := append([]byte(nil), graphData...)
			malformedGSUB := malformedData[:len(gsub)]
			tc.mutate(malformedGSUB)
			malformedFont := &FontContainer{data: malformedData, tables: font.tables}
			malformedShaped := ShapedText{Clusters: []ShapedCluster{
				{GlyphID: 0, Text: "a", HasGlyph: true},
				{GlyphID: 2, Text: "b", HasGlyph: true},
			}}
			err := (SFNTShaper{Font: malformedFont}).applyGSUBSubstitutions(&malformedShaped, 1)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("malformed nested lookup error = %v, want %q", err, tc.wantError)
			}
			if len(malformedShaped.Clusters) != 2 ||
				malformedShaped.Clusters[0].GlyphID != 0 ||
				malformedShaped.Clusters[1].GlyphID != 2 {
				t.Fatalf("malformed nested lookup changed glyphs before parse failure: %#v", malformedShaped.Clusters)
			}
		})
	}

	for _, tc := range []struct {
		name      string
		lookupType uint16
		wantError string
	}{
		{
			name: "reserved zero lookup type is malformed",
			lookupType: 0,
			wantError: "lookup 1 has reserved type 0",
		},
		{
			name: "MultipleSubst lookup rejects incompatible subtable header",
			lookupType: 2,
			wantError: "invalid GSUB multiple substitution format 1 subtable",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			malformedData := append([]byte(nil), graphData...)
			malformedGSUB := malformedData[:len(gsub)]
			put16(malformedGSUB, 80, tc.lookupType) // LookupList[1] type.
			malformedFont := &FontContainer{data: malformedData, tables: font.tables}
			malformedShaped := ShapedText{Clusters: []ShapedCluster{
				{GlyphID: 0, Text: "a", HasGlyph: true},
				{GlyphID: 2, Text: "b", HasGlyph: true},
			}}
			err := (SFNTShaper{Font: malformedFont}).applyGSUBSubstitutions(&malformedShaped, 1)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("nested lookup type %d error = %v, want %q", tc.lookupType, err, tc.wantError)
			}
			if len(malformedShaped.Clusters) != 2 ||
				malformedShaped.Clusters[0].GlyphID != 0 ||
				malformedShaped.Clusters[1].GlyphID != 2 {
				t.Fatalf("invalid nested lookup changed glyphs: %#v", malformedShaped.Clusters)
			}
		})
	}
	// A type-2 nested lookup must reach the MultipleSubst parser with a
	// structurally valid Format 1 header before malformed Sequence offsets
	// are diagnosed. Reusing the ContextSubst bytes here would only test a
	// format mismatch and mask the Sequence boundary check.
	multipleSequenceData := append([]byte(nil), graphData...)
	multipleSequenceGSUB := multipleSequenceData[:len(gsub)]
	put16(multipleSequenceGSUB, 80, 2)  // LookupList[1]: MultipleSubst.
	put16(multipleSequenceGSUB, 88, 1)  // MultipleSubst Format 1.
	put16(multipleSequenceGSUB, 90, 12) // Coverage follows the Sequence offset array.
	put16(multipleSequenceGSUB, 92, 1)  // One Sequence.
	put16(multipleSequenceGSUB, 94, 0xffff) // Deliberately invalid Sequence offset.
	put16(multipleSequenceGSUB, 100, 1) // Coverage Format 1.
	put16(multipleSequenceGSUB, 102, 1) // One covered input glyph.
	put16(multipleSequenceGSUB, 104, 0)
	multipleSequenceFont := &FontContainer{data: multipleSequenceData, tables: font.tables}
	multipleSequenceShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	multipleSequenceErr := (SFNTShaper{Font: multipleSequenceFont}).applyGSUBSubstitutions(&multipleSequenceShaped, 1)
	if multipleSequenceErr == nil || !strings.Contains(multipleSequenceErr.Error(), "Sequence 0 offset out of bounds") {
		t.Fatalf("malformed MultipleSubst Sequence offset error = %v, want Sequence 0 offset out of bounds", multipleSequenceErr)
	}
	if len(multipleSequenceShaped.Clusters) != 1 || multipleSequenceShaped.Clusters[0].GlyphID != 0 {
		t.Fatalf("malformed MultipleSubst Sequence changed glyphs before parse failure: %#v", multipleSequenceShaped.Clusters)
	}

	// ExtensionSubst Format 1 wraps a bounded SingleSubst Format 1 target.
	// The extension offset is relative to the ExtensionSubst subtable start.
	extensionData := append([]byte(nil), graphData...)
	extensionGSUB := extensionData[:len(gsub)]
	put16(extensionGSUB, 80, 7)  // Lookup 1: ExtensionSubst.
	put16(extensionGSUB, 88, 1)  // ExtensionSubst Format 1.
	put16(extensionGSUB, 90, 1)  // Wrapped SingleSubst lookup type.
	binary.BigEndian.PutUint32(extensionGSUB[92:96], 8)
	put16(extensionGSUB, 96, 1)  // SingleSubst Format 1.
	put16(extensionGSUB, 98, 8)  // Coverage offset.
	put16(extensionGSUB, 100, 1) // DeltaGlyphID: 0 -> 1.
	put16(extensionGSUB, 104, 1) // Coverage Format 1.
	put16(extensionGSUB, 106, 1)
	put16(extensionGSUB, 108, 0)
	extensionFont := &FontContainer{data: extensionData, tables: font.tables}
	extensionShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	if err := (SFNTShaper{Font: extensionFont}).applyGSUBSubstitutions(&extensionShaped, 1); err != nil {
		t.Fatalf("execute nested GSUB ExtensionSubst: %v", err)
	}
	if len(extensionShaped.Clusters) != 1 || extensionShaped.Clusters[0].GlyphID != 1 {
		t.Fatalf("nested GSUB ExtensionSubst result = %#v, want glyph 1", extensionShaped.Clusters)
	}

	// The same ExtensionSubst path must dispatch to the existing LigatureSubst
	// parser and preserve its component matching semantics.
	// The LigatureSubst payload occupies bytes 96..122. Relocate Lookup 2
	// (originally at byte 112) after that payload instead of overwriting its
	// header and subtable offset in this synthetic GSUB table.
	const ligatureGSUBGrowth = 16
	ligatureData := make([]byte, len(extensionData)+ligatureGSUBGrowth)
	copy(ligatureData[:len(gsub)], extensionData[:len(gsub)])
	copy(ligatureData[len(gsub)+ligatureGSUBGrowth:], extensionData[len(gsub):])
	ligatureGSUB := ligatureData[:len(gsub)+ligatureGSUBGrowth]
	copy(ligatureGSUB[128:150], extensionData[112:134]) // Move Lookup 2.
	put16(ligatureGSUB, 52, 82) // LookupList[2] now starts at byte 128.
	put16(ligatureGSUB, 90, 4) // Wrapped LigatureSubst.
	put16(ligatureGSUB, 96, 1) // LigatureSubst Format 1.
	put16(ligatureGSUB, 98, 8) // Coverage offset.
	put16(ligatureGSUB, 100, 1)
	put16(ligatureGSUB, 102, 16) // LigatureSet offset.
	put16(ligatureGSUB, 104, 1) // Coverage Format 1.
	put16(ligatureGSUB, 106, 1)
	put16(ligatureGSUB, 108, 0) // First component glyph.
	put16(ligatureGSUB, 112, 1) // One LigatureSet.
	put16(ligatureGSUB, 114, 4) // Ligature table follows the offset.
	put16(ligatureGSUB, 116, 3) // Result glyph.
	put16(ligatureGSUB, 118, 2) // Two components.
	put16(ligatureGSUB, 120, 2) // Second component glyph.
	ligatureTables := make(map[string]FontTable, len(font.tables))
	for tag, table := range font.tables {
		if tag == "GSUB" {
			table.Length = uint32(len(ligatureGSUB))
		} else if table.Offset >= uint32(len(gsub)) {
			table.Offset += ligatureGSUBGrowth
		}
		ligatureTables[tag] = table
	}
	ligatureFont := &FontContainer{data: ligatureData, tables: ligatureTables}
	ligatureShaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: ligatureFont}).applyGSUBSubstitutions(&ligatureShaped, 1); err != nil {
		t.Fatalf("execute nested GSUB ExtensionSubst LigatureSubst: %v", err)
	}
	if len(ligatureShaped.Clusters) != 1 || ligatureShaped.Clusters[0].GlyphID != 3 {
		t.Fatalf("nested GSUB ExtensionSubst LigatureSubst result = %#v, want ligature glyph 3", ligatureShaped.Clusters)
	}

	// Wrapped ContextSubst Format 3 references Lookup 2, proving the
	// ExtensionSubst target is parsed as a graph node rather than as a
	// top-level-only substitution.
	// ContextSubst's Coverage occupies bytes 108..113. Lookup 2 originally
	// began at byte 112, so grow GSUB and relocate that lookup rather than
	// corrupting its lookup-type header while building the Coverage table.
	const contextGSUBGrowth = 8
	contextData := make([]byte, len(extensionData)+contextGSUBGrowth)
	copy(contextData[:len(gsub)], extensionData[:len(gsub)])
	copy(contextData[len(gsub)+contextGSUBGrowth:], extensionData[len(gsub):])
	contextGSUB := contextData[:len(gsub)+contextGSUBGrowth]
	// Rebuild Lookup 2 at its new location instead of copying a range that
	// also contains the old lookup's padding. LookupList offsets are relative
	// to byte 46, so 74 resolves exactly to byte 120.
	put16(contextGSUB, 52, 74)  // LookupList[2] now starts at byte 120.
	put16(contextGSUB, 120, 1) // Lookup 2: SingleSubst.
	put16(contextGSUB, 122, 0) // LookupFlag.
	put16(contextGSUB, 124, 1) // One subtable.
	put16(contextGSUB, 126, 8) // Subtable offset.
	put16(contextGSUB, 128, 2) // SingleSubst Format 2.
	put16(contextGSUB, 130, 8) // Coverage offset.
	put16(contextGSUB, 132, 1) // One substitute glyph.
	put16(contextGSUB, 134, 1) // Glyph 0 -> glyph 1.
	put16(contextGSUB, 136, 1) // Coverage Format 1.
	put16(contextGSUB, 138, 1) // One covered glyph.
	put16(contextGSUB, 140, 0) // Coverage glyph 0.
	if got := binary.BigEndian.Uint16(contextGSUB[120:122]); got != 1 {
		t.Fatalf("relocated LookupList[2] type = %d, want SingleSubst type 1", got)
	}
	if got := binary.BigEndian.Uint16(contextGSUB[52:54]); got != 74 {
		t.Fatalf("relocated LookupList[2] offset = %d, want 74", got)
	}
	put16(contextGSUB, 90, 5)  // Wrapped ContextSubst.
	put16(contextGSUB, 96, 3)  // ContextSubst Format 3.
	put16(contextGSUB, 98, 1)  // One input glyph.
	put16(contextGSUB, 100, 1) // One substitution record.
	put16(contextGSUB, 102, 12)
	put16(contextGSUB, 104, 0) // SequenceIndex.
	put16(contextGSUB, 106, 2) // Lookup 2: SingleSubst.
	put16(contextGSUB, 108, 1) // Coverage Format 1.
	put16(contextGSUB, 110, 1)
	put16(contextGSUB, 112, 0)
	contextTables := make(map[string]FontTable, len(font.tables))
	for tag, table := range font.tables {
		if tag == "GSUB" {
			table.Length = uint32(len(contextGSUB))
		} else if table.Offset >= uint32(len(gsub)) {
			table.Offset += contextGSUBGrowth
		}
		contextTables[tag] = table
	}
	contextFont := &FontContainer{data: contextData, tables: contextTables}
	contextShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	if err := (SFNTShaper{Font: contextFont}).applyGSUBSubstitutions(&contextShaped, 1); err != nil {
		t.Fatalf("execute nested GSUB ExtensionSubst ContextSubst: %v", err)
	}
	if len(contextShaped.Clusters) != 1 || contextShaped.Clusters[0].GlyphID != 1 {
		t.Fatalf("nested GSUB ExtensionSubst ContextSubst result = %#v, want glyph 1", contextShaped.Clusters)
	}

	// MultipleSubst Format 1 expands one contextual target into two glyphs.
	// Its Coverage extends through byte 115, so move Lookup 2 beyond that
	// payload; otherwise the lookup boundary at byte 112 truncates Coverage.
	const multipleGSUBGrowth = 16
	multipleData := make([]byte, len(extensionData)+multipleGSUBGrowth)
	copy(multipleData[:len(gsub)], extensionData[:len(gsub)])
	copy(multipleData[len(gsub)+multipleGSUBGrowth:], extensionData[len(gsub):])
	multipleGSUB := multipleData[:len(gsub)+multipleGSUBGrowth]
	put16(multipleGSUB, 52, 82) // LookupList[2] moves from byte 112 to 128.
	put16(multipleGSUB, 90, 2)  // Wrapped MultipleSubst.
	put16(multipleGSUB, 96, 1)  // MultipleSubst Format 1.
	put16(multipleGSUB, 98, 14) // Coverage follows Sequence table.
	put16(multipleGSUB, 100, 1) // One Sequence.
	put16(multipleGSUB, 102, 8) // Sequence offset.
	put16(multipleGSUB, 104, 2) // Two output glyphs.
	put16(multipleGSUB, 106, 1)
	put16(multipleGSUB, 108, 2)
	put16(multipleGSUB, 110, 1) // Coverage Format 1.
	put16(multipleGSUB, 112, 1)
	put16(multipleGSUB, 114, 0) // Input glyph 0.
	// Validate the exact ExtensionSubst slice independently of LookupList
	// graph discovery, so fixture payload errors and graph-boundary errors
	// produce distinct failures.
	wrappedMultipleType, wrappedMultipleData, wrappedMultipleErr := parseOpenTypeGSUBExtensionSubtable(multipleGSUB[88:128])
	if wrappedMultipleErr != nil {
		t.Fatalf("parse MultipleSubst ExtensionSubst fixture: %v", wrappedMultipleErr)
	}
	if wrappedMultipleType != 2 {
		t.Fatalf("MultipleSubst ExtensionSubst wrapped type = %d, want 2", wrappedMultipleType)
	}
	if _, parseErr := parseOpenTypeMultipleSubstitutionSubtable(wrappedMultipleData, 4); parseErr != nil {
		t.Fatalf("parse bounded MultipleSubst fixture payload: %v (payload length %d)", parseErr, len(wrappedMultipleData))
	}
	put16(multipleGSUB, 128, 1) // Relocated Lookup 2: SingleSubst.
	put16(multipleGSUB, 130, 0)
	put16(multipleGSUB, 132, 1)
	put16(multipleGSUB, 134, 8)
	put16(multipleGSUB, 136, 2)
	put16(multipleGSUB, 138, 8)
	put16(multipleGSUB, 140, 1)
	put16(multipleGSUB, 142, 1)
	put16(multipleGSUB, 144, 1)
	put16(multipleGSUB, 146, 1)
	put16(multipleGSUB, 148, 0)
	multipleTables := make(map[string]FontTable, len(font.tables))
	for tag, table := range font.tables {
		if tag == "GSUB" {
			table.Length = uint32(len(multipleGSUB))
		} else if table.Offset >= uint32(len(gsub)) {
			table.Offset += multipleGSUBGrowth
		}
		multipleTables[tag] = table
	}
	multipleFont := &FontContainer{data: multipleData, tables: multipleTables}
	multipleShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", BreakAfter: true, HasGlyph: true}}}
	if err := (SFNTShaper{Font: multipleFont}).applyGSUBSubstitutions(&multipleShaped, 1); err != nil {
		t.Fatalf("execute nested GSUB MultipleSubst: %v", err)
	}
	if len(multipleShaped.Clusters) != 2 ||
		multipleShaped.Clusters[0].GlyphID != 1 || multipleShaped.Clusters[1].GlyphID != 2 ||
		multipleShaped.Clusters[0].Text != "a" || multipleShaped.Clusters[1].Text != "" ||
		multipleShaped.Clusters[0].BreakAfter || !multipleShaped.Clusters[1].BreakAfter {
		t.Fatalf("nested GSUB MultipleSubst result = %#v, want glyphs [1 2] with text/break metadata on final glyph", multipleShaped.Clusters)
	}

	// A nested ExtensionSubst may wrap AlternateSubst. It is reachable
	// only through the ContextSubst action (the root feature deliberately
	// selects Lookup 0 alone), and chooses the first encoded alternate.
	alternateData := make([]byte, len(extensionData)+multipleGSUBGrowth)
	copy(alternateData[:len(gsub)], extensionData[:len(gsub)])
	copy(alternateData[len(gsub)+multipleGSUBGrowth:], extensionData[len(gsub):])
	alternateGSUB := alternateData[:len(gsub)+multipleGSUBGrowth]
	put16(alternateGSUB, 40, 1) // Root feature selects only contextual Lookup 0.
	put16(alternateGSUB, 52, 82) // Relocate nested Lookup 2 to byte 128.
	put16(alternateGSUB, 90, 3)  // Nested ExtensionSubst wraps AlternateSubst.
	put16(alternateGSUB, 96, 1)  // AlternateSubst Format 1.
	put16(alternateGSUB, 98, 14) // Coverage follows AlternateSet.
	put16(alternateGSUB, 100, 1) // One AlternateSet.
	put16(alternateGSUB, 102, 8) // AlternateSet offset.
	put16(alternateGSUB, 104, 1) // One alternate.
	put16(alternateGSUB, 106, 1) // First alternate glyph 1.
	put16(alternateGSUB, 110, 1) // Coverage Format 1.
	put16(alternateGSUB, 112, 1) // One covered glyph.
	put16(alternateGSUB, 114, 0) // Input glyph 0.
	put16(alternateGSUB, 128, 1) // Relocated nested Lookup 2: SingleSubst.
	put16(alternateGSUB, 130, 0)
	put16(alternateGSUB, 132, 1)
	put16(alternateGSUB, 134, 8)
	put16(alternateGSUB, 136, 2)
	put16(alternateGSUB, 138, 8)
	put16(alternateGSUB, 140, 1)
	put16(alternateGSUB, 142, 1)
	put16(alternateGSUB, 144, 1)
	put16(alternateGSUB, 146, 1)
	put16(alternateGSUB, 148, 0)
	alternateTables := make(map[string]FontTable, len(font.tables))
	for tag, table := range font.tables {
		if tag == "GSUB" {
			table.Length = uint32(len(alternateGSUB))
		} else if table.Offset >= uint32(len(gsub)) {
			table.Offset += multipleGSUBGrowth
		}
		alternateTables[tag] = table
	}
	alternateFont := &FontContainer{data: alternateData, tables: alternateTables}
	alternateShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	if err := (SFNTShaper{Font: alternateFont}).applyGSUBSubstitutions(&alternateShaped, 1); err != nil {
		t.Fatalf("execute nested GSUB ExtensionSubst AlternateSubst: %v", err)
	}
	if len(alternateShaped.Clusters) != 1 || alternateShaped.Clusters[0].GlyphID != 1 {
		t.Fatalf("nested GSUB ExtensionSubst AlternateSubst result = %#v, want glyph 1", alternateShaped.Clusters)
	}

	// The same contextual graph must also support a direct Type-3 Lookup,
	// without an ExtensionSubst wrapper. Keep the nested Lookup at byte 128
	// so its record boundary remains independent of the AlternateSubst data.
	directAlternateData := append([]byte(nil), alternateData...)
	directAlternateGSUB := directAlternateData[:len(gsub)+multipleGSUBGrowth]
	put16(directAlternateGSUB, 80, 3) // Nested Lookup 1 is AlternateSubst directly.
	put16(directAlternateGSUB, 86, 8) // Its subtable begins at byte 88.
	for i := 88; i < 116; i++ {
		directAlternateGSUB[i] = 0
	}
	put16(directAlternateGSUB, 88, 1)  // AlternateSubst Format 1.
	put16(directAlternateGSUB, 90, 14) // Coverage follows AlternateSet.
	put16(directAlternateGSUB, 92, 1)  // One AlternateSet.
	put16(directAlternateGSUB, 94, 8)  // AlternateSet offset.
	put16(directAlternateGSUB, 96, 1)  // One alternate.
	put16(directAlternateGSUB, 98, 1)  // First alternate glyph 1.
	put16(directAlternateGSUB, 102, 1) // Coverage Format 1.
	put16(directAlternateGSUB, 104, 1) // One covered glyph.
	put16(directAlternateGSUB, 106, 0) // Input glyph 0.
	directAlternateFont := &FontContainer{data: directAlternateData, tables: alternateTables}
	directAlternateShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	if err := (SFNTShaper{Font: directAlternateFont}).applyGSUBSubstitutions(&directAlternateShaped, 1); err != nil {
		t.Fatalf("execute direct nested GSUB AlternateSubst: %v", err)
	}
	if len(directAlternateShaped.Clusters) != 1 || directAlternateShaped.Clusters[0].GlyphID != 1 {
		t.Fatalf("direct nested GSUB AlternateSubst result = %#v, want glyph 1", directAlternateShaped.Clusters)
	}

	// Lookup Type 2 must also execute directly, without ExtensionSubst wrapping.
	directMultipleData := append([]byte(nil), extensionData...)
	directMultipleGSUB := directMultipleData[:len(gsub)]
	put16(directMultipleGSUB, 80, 2)  // Lookup 1: MultipleSubst directly.
	put16(directMultipleGSUB, 88, 1)  // MultipleSubst Format 1.
	put16(directMultipleGSUB, 90, 16) // Coverage follows the Sequence table.
	put16(directMultipleGSUB, 92, 1)  // One Sequence.
	put16(directMultipleGSUB, 94, 8)  // Sequence offset.
	put16(directMultipleGSUB, 96, 2)  // Two output glyphs.
	put16(directMultipleGSUB, 98, 1)
	put16(directMultipleGSUB, 100, 2)
	put16(directMultipleGSUB, 104, 1) // Coverage Format 1.
	put16(directMultipleGSUB, 106, 1)
	put16(directMultipleGSUB, 108, 0) // Input glyph 0.
	directMultipleFont := &FontContainer{data: directMultipleData, tables: font.tables}
	directMultipleShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	if err := (SFNTShaper{Font: directMultipleFont}).applyGSUBSubstitutions(&directMultipleShaped, 1); err != nil {
		t.Fatalf("execute direct GSUB MultipleSubst: %v", err)
	}
	if len(directMultipleShaped.Clusters) != 2 ||
		directMultipleShaped.Clusters[0].GlyphID != 1 || directMultipleShaped.Clusters[1].GlyphID != 2 {
		t.Fatalf("direct GSUB MultipleSubst result = %#v, want glyphs [1 2]", directMultipleShaped.Clusters)
	}

	for _, tc := range []struct {
		name string
		mutate func([]byte)
		wantError string
	}{
		{
			name: "sequence offset out of bounds",
			mutate: func(data []byte) { put16(data, 102, 0xffff) },
			wantError: "Sequence 0 offset out of bounds",
		},
		{
			name: "truncated sequence glyph array",
			mutate: func(data []byte) {
				// The bounded MultipleSubst payload ends at byte 128. Place
				// the Sequence count at byte 124 and declare three glyphs:
				// only one glyph ID fits before the payload boundary.
				put16(data, 102, 28) // Sequence table starts at byte 124.
				put16(data, 124, 3)  // Three glyphs declared; only one fits.
			},
			wantError: "invalid or truncated GSUB multiple substitution Sequence 0",
		},
		{
			name: "empty sequence prohibited by OpenType",
			mutate: func(data []byte) { put16(data, 104, 0) },
			wantError: "invalid or truncated GSUB multiple substitution Sequence 0",
		},
		{
			name: "output glyph out of range",
			mutate: func(data []byte) { put16(data, 106, 4) },
			wantError: "output glyph 4 out of range",
		},
		{
			name: "coverage sequence count mismatch",
			mutate: func(data []byte) { put16(data, 100, 2) },
			wantError: "sequence count does not match Coverage",
		},
	} {
		t.Run("nested MultipleSubst "+tc.name, func(t *testing.T) {
			malformed := append([]byte(nil), multipleData...)
			malformedGSUB := malformed[:len(multipleGSUB)]
			tc.mutate(malformedGSUB)
			wrappedType, wrappedPayload, unwrapErr := parseOpenTypeGSUBExtensionSubtable(malformedGSUB[88:128])
			if unwrapErr != nil {
				t.Fatalf("unwrap malformed MultipleSubst ExtensionSubst: %v", unwrapErr)
			}
			if wrappedType != 2 {
				t.Fatalf("malformed MultipleSubst wrapped type = %d, want 2", wrappedType)
			}
			_, err := parseOpenTypeMultipleSubstitutionSubtable(wrappedPayload, 4)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("malformed MultipleSubst payload error = %v, want %q", err, tc.wantError)
			}
		})
	}

	// Two extension subtables in one Lookup must agree on the wrapped
	// lookup type. Insert four bytes after the Lookup header so both relative
	// subtable offsets fit before the first ExtensionSubst payload.
	mixedExtensionData := make([]byte, 0, len(extensionData)+14)
	mixedExtensionData = append(mixedExtensionData, extensionData[:88]...)
	mixedExtensionData = append(mixedExtensionData, make([]byte, 4)...)
	mixedExtensionData = append(mixedExtensionData, extensionData[88:len(gsub)]...)
	mixedExtensionData = append(mixedExtensionData, make([]byte, 10)...)
	mixedExtensionData = append(mixedExtensionData, extensionData[len(gsub):]...)
	mixedTables := make(map[string]FontTable, len(font.tables))
	for tag, table := range font.tables {
		if tag == "GSUB" {
			table.Length += 14
		} else if table.Offset >= uint32(len(gsub)) {
			table.Offset += 14
		}
		mixedTables[tag] = table
	}
	mixedGSUB := mixedExtensionData[:len(gsub)+14]
	put16(mixedGSUB, 84, 2)  // Two ExtensionSubst subtables.
	put16(mixedGSUB, 86, 12) // First extension subtable at GSUB offset 92.
	put16(mixedGSUB, 88, 58) // Second extension subtable at GSUB offset 138.
	put16(mixedGSUB, 138, 1) // ExtensionSubst Format 1.
	put16(mixedGSUB, 140, 4) // Conflicts with first subtable's wrapped type 1.
	binary.BigEndian.PutUint32(mixedGSUB[142:146], 8)
	mixedExtensionFont := &FontContainer{data: mixedExtensionData, tables: mixedTables}
	mixedExtensionShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	mixedExtensionErr := (SFNTShaper{Font: mixedExtensionFont}).applyGSUBSubstitutions(&mixedExtensionShaped, 1)
	if mixedExtensionErr == nil || !strings.Contains(mixedExtensionErr.Error(), "inconsistent GSUB ExtensionSubst lookup types") {
		t.Fatalf("mixed ExtensionSubst wrapped types error = %v, want inconsistent wrapped type rejection", mixedExtensionErr)
	}
	if len(mixedExtensionShaped.Clusters) != 1 || mixedExtensionShaped.Clusters[0].GlyphID != 0 {
		t.Fatalf("mixed ExtensionSubst lookup mutated glyphs: %#v", mixedExtensionShaped.Clusters)
	}

	// The lookup-type invariant also covers valid but unsupported wrapped
	// types. Neither ordering may let an unsupported wrapper hide a mismatch.
	for _, tc := range []struct {
		name        string
		firstType   uint16
		secondType  uint16
	}{
		{name: "unsupported first", firstType: 5, secondType: 1},
		{name: "unsupported second", firstType: 1, secondType: 5},
	} {
		t.Run("mixed ExtensionSubst "+tc.name, func(t *testing.T) {
			data := append([]byte(nil), mixedExtensionData...)
			gsubData := data[:len(gsub)+14]
			put16(gsubData, 94, tc.firstType)
			put16(gsubData, 140, tc.secondType)
			font := &FontContainer{data: data, tables: mixedTables}
			shaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
			err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1)
			if err == nil || !strings.Contains(err.Error(), "inconsistent GSUB ExtensionSubst lookup types") {
				t.Fatalf("mixed wrapped types (%d, %d) error = %v, want inconsistent wrapped type rejection", tc.firstType, tc.secondType, err)
			}
			if len(shaped.Clusters) != 1 || shaped.Clusters[0].GlyphID != 0 {
				t.Fatalf("mixed unsupported ExtensionSubst lookup mutated glyphs: %#v", shaped.Clusters)
			}
		})
	}

	// A valid first extension followed by a malformed second extension must
	// fail the whole lookup before the contextual action mutates the run.
	mixedMalformedData := append([]byte(nil), mixedExtensionData...)
	mixedMalformedGSUB := mixedMalformedData[:len(gsub)+14]
	put16(mixedMalformedGSUB, 140, 1) // Same wrapped type as the first record.
	binary.BigEndian.PutUint32(mixedMalformedGSUB[142:146], 0xffffffff)
	mixedMalformedFont := &FontContainer{data: mixedMalformedData, tables: mixedTables}
	mixedMalformedShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
	mixedMalformedErr := (SFNTShaper{Font: mixedMalformedFont}).applyGSUBSubstitutions(&mixedMalformedShaped, 1)
	if mixedMalformedErr == nil || !strings.Contains(mixedMalformedErr.Error(), "ExtensionSubst extension offset out of bounds") {
		t.Fatalf("valid-plus-malformed ExtensionSubst error = %v, want out-of-bounds extension offset", mixedMalformedErr)
	}
	if len(mixedMalformedShaped.Clusters) != 1 || mixedMalformedShaped.Clusters[0].GlyphID != 0 {
		t.Fatalf("valid-plus-malformed ExtensionSubst mutated glyphs: %#v", mixedMalformedShaped.Clusters)
	}


	// Same-type ExtensionSubst subtables are retained in their original
	// Lookup order and each wrapped target is parsed independently.
	orderedExtensionData := make([]byte, 0, len(extensionData)+26)
	orderedExtensionData = append(orderedExtensionData, extensionData[:88]...)
	orderedExtensionData = append(orderedExtensionData, make([]byte, 4)...)
	orderedExtensionData = append(orderedExtensionData, extensionData[88:len(gsub)]...)
	orderedExtensionData = append(orderedExtensionData, make([]byte, 22)...)
	orderedExtensionData = append(orderedExtensionData, extensionData[len(gsub):]...)
	orderedTables := make(map[string]FontTable, len(font.tables))
	for tag, table := range font.tables {
		if tag == "GSUB" {
			table.Length += 26
		} else if table.Offset >= uint32(len(gsub)) {
			table.Offset += 26
		}
		orderedTables[tag] = table
	}
	orderedGSUB := orderedExtensionData[:len(gsub)+26]
	put16(orderedGSUB, 84, 2)
	put16(orderedGSUB, 86, 12)
	put16(orderedGSUB, 88, 58)
	put16(orderedGSUB, 52, 70) // LookupList[2] shifts four bytes with the inserted subtable-offset slot.
	put16(orderedGSUB, 40, 1) // Select only root ContextSubst; Lookup 1 is reached only as a nested action.
	// Keep the relocated LookupList[2] record explicit: it begins immediately after
	// the original GSUB payload shifted by the four-byte second-offset insertion.
	copy(orderedGSUB[116:138], extensionData[112:134])
	if got := binary.BigEndian.Uint16(orderedGSUB[116:118]); got != 1 {
		t.Fatalf("relocated LookupList[2] type = %d at offset 116, want SingleSubst type 1", got)
	}
	put16(orderedGSUB, 138, 1) // Second ExtensionSubst Format 1.
	put16(orderedGSUB, 140, 1) // Same wrapped SingleSubst type.
	binary.BigEndian.PutUint32(orderedGSUB[142:146], 8)
	put16(orderedGSUB, 146, 1) // Second SingleSubst Format 1.
	put16(orderedGSUB, 148, 8)
	put16(orderedGSUB, 150, 1) // Glyph 1 -> glyph 2.
	put16(orderedGSUB, 154, 1) // Coverage Format 1.
	put16(orderedGSUB, 156, 1)
	put16(orderedGSUB, 158, 1)
	orderedFont := &FontContainer{data: orderedExtensionData, tables: orderedTables}
	orderedLookups, orderedErr := orderedFont.parseSelectedGSUBContextSubstitutionLookupsWithCoordinates(nil)
	if orderedErr != nil {
		t.Fatalf("parse same-type nested ExtensionSubst subtables: %v", orderedErr)
	}
	if len(orderedLookups) == 0 {
		t.Fatal("expected root contextual lookup for same-type ExtensionSubst subtables")
	}
	orderedSubs := orderedLookups[0].Substitutions[1]
	if len(orderedSubs) != 2 || orderedSubs[0][0] != 1 || orderedSubs[1][1] != 2 {
		t.Fatalf("same-type ExtensionSubst targets = %#v, want ordered mappings 0->1 then 1->2", orderedSubs)
	}

	// A Lookup tries its subtables in order and applies the first matching
	// subtable; it does not feed one subtable's output into the next subtable.
	for _, tc := range []struct {
		name string
		input uint16
		want uint16
	}{
		{name: "first wrapped subtable", input: 0, want: 1},
		{name: "second wrapped subtable", input: 1, want: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: tc.input, Text: "a", HasGlyph: true}}}
			// Isolate nested Lookup dispatch for both inputs. The enclosing
			// ContextSubst fixture is intentionally a separate test concern;
			// this assertion verifies that ExtensionSubst subtables are tried
			// in encoded order and stop at the first Coverage match.
			context := orderedLookups[0]
			nestedIndex := context.Rules[0].Records[0].LookupListIndex
			rule := &openTypeContextSubstitutionRule{
				Input: [][]uint16{{tc.input}},
				Records: []openTypeSubstitutionLookupRecord{{
					SequenceIndex: 0,
					LookupListIndex: nestedIndex,
				}},
			}
			_, _, err := applyOpenTypeContextSubstitutionRuleGraph(
				&shaped.Clusters, 0, rule,
				map[uint16]openTypeSingleSubstitutionLookup{nestedIndex: orderedSubs},
				nil, nil, nil, nil, nil, 0, 0, nil, nil, nil, nil, 0,
			)
			if err != nil {
				t.Fatalf("execute same-type nested ExtensionSubst subtable: %v", err)
			}
			if len(shaped.Clusters) != 1 || shaped.Clusters[0].GlyphID != tc.want {
				t.Fatalf("same-type ExtensionSubst result for glyph %d = %#v, want glyph %d", tc.input, shaped.Clusters, tc.want)
			}
		})
	}

	for _, tc := range []struct {
		name string
		mutate func([]byte)
		wantError string
	}{
		{
			name: "extension header truncated",
			mutate: func(data []byte) { put16(data, 86, 28) }, // Leave only four bytes in the extension subtable.
			wantError: "truncated GSUB ExtensionSubst header",
		},
		{
			name: "unsupported extension format",
			mutate: func(data []byte) { put16(data, 88, 2) },
			wantError: "unsupported GSUB ExtensionSubst format 2",
		},
		{
			name: "extension offset points into header",
			mutate: func(data []byte) { binary.BigEndian.PutUint32(data[92:96], 4) },
			wantError: "ExtensionSubst extension offset out of bounds",
		},
		{
			name: "extension offset out of bounds",
			mutate: func(data []byte) { binary.BigEndian.PutUint32(data[92:96], 0xffffffff) },
			wantError: "ExtensionSubst extension offset out of bounds",
		},
		{
			name: "recursive extension wrapper rejected",
			mutate: func(data []byte) { put16(data, 90, 7) },
			wantError: "recursive GSUB ExtensionSubst",
		},
		{
			name: "malformed wrapped ChainContextSubst rejected",
			mutate: func(data []byte) { put16(data, 90, 6) },
			wantError: "RuleSet 0 offset out of bounds",
		},
	} {
		t.Run("nested ExtensionSubst "+tc.name, func(t *testing.T) {
			malformedData := append([]byte(nil), extensionData...)
			malformedGSUB := malformedData[:len(gsub)]
			tc.mutate(malformedGSUB)
			malformedFont := &FontContainer{data: malformedData, tables: font.tables}
			malformedShaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}}
			err := (SFNTShaper{Font: malformedFont}).applyGSUBSubstitutions(&malformedShaped, 1)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("malformed nested ExtensionSubst error = %v, want %q", err, tc.wantError)
			}
			if len(malformedShaped.Clusters) != 1 || malformedShaped.Clusters[0].GlyphID != 0 {
				t.Fatalf("malformed nested ExtensionSubst mutated glyphs: %#v", malformedShaped.Clusters)
			}
		})
	}

}

func TestOpenTypeGSUBNestedContextSubstitutionExecutesAndRejectsCycles(t *testing.T) {
	clusters := []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}
	rootRule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{0}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
	}
	nestedRule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{0}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: 2}},
	}
	substitutions := map[uint16]openTypeSingleSubstitutionLookup{
		2: {{0: 1}},
	}
	nestedContexts := map[uint16][]*openTypeContextSubstitutionRule{1: {nestedRule}}
	var path openTypeGSUBNestedLookupPath
	leave, err := path.enter(0, 0)
	if err != nil { t.Fatalf("enter root lookup: %v", err) }
	matched, _, applyErr := applyOpenTypeContextSubstitutionRuleGraph(&clusters, 0, rootRule, substitutions, nil, nil, nestedContexts,nil, nil,  0, 0, nil, nil, nil, &path, 0)
	leave()
	if applyErr != nil { t.Fatalf("execute nested ContextSubst: %v", applyErr) }
	if !matched || clusters[0].GlyphID != 1 {
		t.Fatalf("nested ContextSubst result = matched %v, clusters %#v; want glyph 1", matched, clusters)
	}

	cycleRoot := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{1}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
	}
	cycleChild := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{1}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: 0}},
	}
	cycleContexts := map[uint16][]*openTypeContextSubstitutionRule{
		1: {cycleChild},
		0: {cycleRoot},
	}
	var cyclePath openTypeGSUBNestedLookupPath
	leaveCycleRoot, err := cyclePath.enter(0, 0)
	if err != nil { t.Fatalf("enter cycle root lookup: %v", err) }
	_, _, cycleErr := applyOpenTypeContextSubstitutionRuleGraph(&clusters, 0, cycleRoot, nil, nil, nil, cycleContexts,nil, nil,  0, 0, nil, nil, nil, &cyclePath, 0)
	leaveCycleRoot()
	if cycleErr == nil || !strings.Contains(cycleErr.Error(), "cyclic GSUB nested lookup") {
		t.Fatalf("cycle error = %v, want contextual lookup cycle rejection", cycleErr)
	}

	depthContexts := make(map[uint16][]*openTypeContextSubstitutionRule)
	for lookupIndex := uint16(1); lookupIndex <= maxOpenTypeGSUBNestedLookupDepth; lookupIndex++ {
		depthContexts[lookupIndex] = []*openTypeContextSubstitutionRule{{
			Input: [][]uint16{{1}},
			Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: lookupIndex + 1}},
		}}
	}
	depthRoot := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{1}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
	}
	var depthPath openTypeGSUBNestedLookupPath
	leaveDepthRoot, err := depthPath.enter(0, 0)
	if err != nil { t.Fatalf("enter depth root lookup: %v", err) }
	_, _, depthErr := applyOpenTypeContextSubstitutionRuleGraph(&clusters, 0, depthRoot, nil, nil, nil, depthContexts,nil, nil,  0, 0, nil, nil, nil, &depthPath, 0)
	leaveDepthRoot()
	if depthErr == nil || !strings.Contains(depthErr.Error(), "depth exceeds limit") {
		t.Fatalf("depth error = %v, want nested lookup depth rejection", depthErr)
	}
}


func TestOpenTypeGSUBNestedLookupSiblingReuseExecutesInOrder(t *testing.T) {
	clusters := []ShapedCluster{{GlyphID: 0, Text: "a", HasGlyph: true}}
	rootRule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{0}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 1},
			{SequenceIndex: 0, LookupListIndex: 1},
		},
	}
	childRule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{0, 1}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: 2}},
	}
	substitutions := map[uint16]openTypeSingleSubstitutionLookup{
		2: {{0: 1, 1: 2}},
	}
	nestedContexts := map[uint16][]*openTypeContextSubstitutionRule{1: {childRule}}
	var path openTypeGSUBNestedLookupPath
	leaveRoot, err := path.enter(0, 0)
	if err != nil {
		t.Fatalf("enter root lookup: %v", err)
	}
	matched, removed, applyErr := applyOpenTypeContextSubstitutionRuleGraph(
		&clusters, 0, rootRule, substitutions, nil, nil, nestedContexts,nil, nil, 
		0, 0, nil, nil, nil, &path, 0,
	)
	leaveRoot()
	if applyErr != nil {
		t.Fatalf("reuse nested lookup from sibling records: %v", applyErr)
	}
	if !matched || len(removed) != 0 || len(clusters) != 1 || clusters[0].GlyphID != 2 {
		t.Fatalf("sibling nested lookup result = matched %v, removed %v, clusters %#v; want glyph 2 with no removals", matched, removed, clusters)
	}
}

func TestOpenTypeGSUBNestedLookupPathGuard(t *testing.T) {
	var path openTypeGSUBNestedLookupPath
	leaveRoot, err := path.enter(2, 0)
	if err != nil { t.Fatalf("enter root lookup: %v", err) }
	leaveChild, err := path.enter(5, 1)
	if err != nil { t.Fatalf("enter child lookup: %v", err) }
	if _, err := path.enter(2, 2); err == nil { t.Fatal("expected active-path cycle to be rejected") }
	leaveChild()
	leaveSibling, err := path.enter(5, 1)
	if err != nil { t.Fatalf("sibling lookup reuse should be allowed: %v", err) }
	leaveSibling()
	leaveRoot()
	if _, err := path.enter(9, maxOpenTypeGSUBNestedLookupDepth); err == nil { t.Fatal("expected maximum nested lookup depth to be enforced") }
}

func TestSelectedGSUBFeatureVariationsReplaceBaseFeatureLookups(t *testing.T) {
	// GSUB 1.1: the default LangSys selects liga. FeatureVariations replaces
	// its base SingleSubst lookup 0 with alternate SingleSubst lookup 1.
	gsub := make([]byte, 164)
	binary.BigEndian.PutUint16(gsub[0:], 1)
	binary.BigEndian.PutUint16(gsub[2:], 1)
	binary.BigEndian.PutUint16(gsub[4:], 14)  // ScriptList
	binary.BigEndian.PutUint16(gsub[6:], 42)  // FeatureList
	binary.BigEndian.PutUint16(gsub[8:], 60)  // LookupList
	binary.BigEndian.PutUint32(gsub[10:], 120) // FeatureVariations

	// ScriptList and default LangSys select Feature 0.
	binary.BigEndian.PutUint16(gsub[14:], 1)
	copy(gsub[16:20], "DFLT")
	binary.BigEndian.PutUint16(gsub[20:], 8)
	binary.BigEndian.PutUint16(gsub[22:], 8)
	binary.BigEndian.PutUint16(gsub[24:], 0)
	binary.BigEndian.PutUint16(gsub[30:], 0)
	binary.BigEndian.PutUint16(gsub[32:], 0xffff)
	binary.BigEndian.PutUint16(gsub[34:], 1)
	binary.BigEndian.PutUint16(gsub[36:], 0)

	// Base liga Feature references Lookup 0.
	binary.BigEndian.PutUint16(gsub[42:], 1)
	copy(gsub[44:48], "liga")
	binary.BigEndian.PutUint16(gsub[48:], 8)
	binary.BigEndian.PutUint16(gsub[50:], 0)
	binary.BigEndian.PutUint16(gsub[52:], 1)
	binary.BigEndian.PutUint16(gsub[54:], 0)

	// LookupList contains two SingleSubst lookups. Lookup 0 substitutes
	// glyph 1 -> 2; lookup 1 substitutes glyph 1 -> 3.
	binary.BigEndian.PutUint16(gsub[60:], 2)
	binary.BigEndian.PutUint16(gsub[62:], 6)
	binary.BigEndian.PutUint16(gsub[64:], 32)
	for _, lookup := range []struct {
		start int
		output uint16
	}{
		{66, 2},
		{92, 3},
	} {
		binary.BigEndian.PutUint16(gsub[lookup.start:], 1) // SingleSubst
		binary.BigEndian.PutUint16(gsub[lookup.start+2:], 0)
		binary.BigEndian.PutUint16(gsub[lookup.start+4:], 1)
		binary.BigEndian.PutUint16(gsub[lookup.start+6:], 8)
		subtable := lookup.start + 8
		binary.BigEndian.PutUint16(gsub[subtable:], 2) // SingleSubst Format 2
		binary.BigEndian.PutUint16(gsub[subtable+2:], 8)
		binary.BigEndian.PutUint16(gsub[subtable+4:], 1)
		binary.BigEndian.PutUint16(gsub[subtable+6:], lookup.output)
		binary.BigEndian.PutUint16(gsub[subtable+8:], 1) // Coverage Format 1
		binary.BigEndian.PutUint16(gsub[subtable+10:], 1)
		binary.BigEndian.PutUint16(gsub[subtable+12:], 1) // input glyph 1
	}

	// One unconditional FeatureVariation replaces Feature 0 with a Feature
	// that references Lookup 1 instead of Lookup 0.
	binary.BigEndian.PutUint16(gsub[120:], 1)
	binary.BigEndian.PutUint32(gsub[124:], 1)
	binary.BigEndian.PutUint32(gsub[128:], 16) // empty ConditionSet at 136
	binary.BigEndian.PutUint32(gsub[132:], 18) // FeatureTableSubstitution at 138
	binary.BigEndian.PutUint16(gsub[138:], 1)
	binary.BigEndian.PutUint16(gsub[140:], 0)
	binary.BigEndian.PutUint16(gsub[142:], 1)
	binary.BigEndian.PutUint16(gsub[144:], 0) // replace Feature 0
	binary.BigEndian.PutUint32(gsub[146:], 12)
	binary.BigEndian.PutUint16(gsub[150:], 0) // alternate FeatureParams
	binary.BigEndian.PutUint16(gsub[152:], 1)
	binary.BigEndian.PutUint16(gsub[154:], 1) // alternate Lookup 1

	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[34:], 4)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 4)
	hmtx := make([]byte, 16)
	for i, advance := range []uint16{500, 400, 450, 700} {
		binary.BigEndian.PutUint16(hmtx[i*4:], advance)
	}
	fontData := make([]byte, 0, len(gsub)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: fontData, tables: tables}
	entries, err := font.parseSelectedGSUBLigatureLookupEntriesWithCoordinates(nil)
	if err != nil {
		t.Fatalf("parse GSUB with FeatureVariations: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("selected lookup count = %d, want 1; entries=%+v", len(entries), entries)
	}
	if entries[0].LookupIndex != 1 {
		t.Fatalf("selected lookup index = %d, want alternate lookup 1 (base lookup 0 must be replaced)", entries[0].LookupIndex)
	}
	if len(entries[0].SingleSubtables) != 1 {
		t.Fatalf("alternate SingleSubst subtable count = %d, want 1", len(entries[0].SingleSubtables))
	}
	alternateSingleSubtable := entries[0].SingleSubtables[0]
	alternateGlyph, alternateGlyphFound := alternateSingleSubtable[uint16(1)]
	if !alternateGlyphFound || alternateGlyph != uint16(3) {
		t.Fatalf("alternate SingleSubst mapping for glyph 1 = %d (found=%t), want glyph 3", alternateGlyph, alternateGlyphFound)
	}

	shaped := ShapedText{Clusters: []ShapedCluster{{Text: "a", GlyphID: 1, HasGlyph: true}}}
	if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply GSUB FeatureVariations replacement through shaping: %v", err)
	}
	if len(shaped.Clusters) != 1 || shaped.Clusters[0].GlyphID != 3 {
		t.Fatalf("shaped FeatureVariations result = %#v, want one cluster with alternate glyph 3", shaped.Clusters)
	}
	if shaped.Clusters[0].Advance != 700 {
		t.Fatalf("alternate glyph advance = %v, want 700 after GSUB metric recomputation", shaped.Clusters[0].Advance)
	}

	// Move the FeatureTableSubstitution after a one-axis ConditionSet whose
	// normalized interval excludes the default wght coordinate. The base
	// Feature must remain active when this variation record does not match.
	fallbackGSUB := make([]byte, 170)
	copy(fallbackGSUB, gsub)
	binary.BigEndian.PutUint32(fallbackGSUB[132:], 32) // substitution at 152
	binary.BigEndian.PutUint16(fallbackGSUB[136:], 1)  // one condition
	binary.BigEndian.PutUint32(fallbackGSUB[138:], 6)  // condition at 142
	binary.BigEndian.PutUint16(fallbackGSUB[142:], 1)  // Condition format 1
	binary.BigEndian.PutUint16(fallbackGSUB[144:], 0)  // wght axis
	binary.BigEndian.PutUint16(fallbackGSUB[146:], 0x2000)
	binary.BigEndian.PutUint16(fallbackGSUB[148:], 0x4000)
	binary.BigEndian.PutUint16(fallbackGSUB[152:], 1) // substitution major version
	binary.BigEndian.PutUint16(fallbackGSUB[154:], 0)
	binary.BigEndian.PutUint16(fallbackGSUB[156:], 1)
	binary.BigEndian.PutUint16(fallbackGSUB[158:], 0) // replace Feature 0
	binary.BigEndian.PutUint32(fallbackGSUB[160:], 12)
	binary.BigEndian.PutUint16(fallbackGSUB[164:], 0)
	binary.BigEndian.PutUint16(fallbackGSUB[166:], 1)
	binary.BigEndian.PutUint16(fallbackGSUB[168:], 1) // alternate Lookup 1

	fvar := make([]byte, 36)
	binary.BigEndian.PutUint16(fvar[0:], 1)
	binary.BigEndian.PutUint16(fvar[4:], 16)
	binary.BigEndian.PutUint16(fvar[6:], 2)
	binary.BigEndian.PutUint16(fvar[8:], 1)
	binary.BigEndian.PutUint16(fvar[10:], 20)
	copy(fvar[16:20], "wght")
	binary.BigEndian.PutUint32(fvar[20:], uint32(100<<16))
	binary.BigEndian.PutUint32(fvar[24:], uint32(400<<16))
	binary.BigEndian.PutUint32(fvar[28:], uint32(900<<16))

	fallbackFontData := make([]byte, 0, len(fallbackGSUB)+len(fontData)-len(gsub)+len(fvar))
	fallbackFontData = append(fallbackFontData, fallbackGSUB...)
	fallbackFontData = append(fallbackFontData, fontData[len(gsub):]...)
	fallbackFvarOffset := uint32(len(fallbackFontData))
	fallbackFontData = append(fallbackFontData, fvar...)
	fallbackTables := make(map[string]FontTable, len(tables)+1)
	for tag, table := range tables {
		if tag == "GSUB" {
			table.Length = uint32(len(fallbackGSUB))
		} else if tag != "fvar" {
			table.Offset += uint32(len(fallbackGSUB) - len(gsub))
		}
		fallbackTables[tag] = table
	}
	fallbackTables["fvar"] = FontTable{Offset: fallbackFvarOffset, Length: uint32(len(fvar))}
	fallbackFont := &FontContainer{data: fallbackFontData, tables: fallbackTables}
	fallbackEntries, err := fallbackFont.parseSelectedGSUBLigatureLookupEntriesWithCoordinates(nil)
	if err != nil {
		t.Fatalf("parse non-matching GSUB FeatureVariation: %v", err)
	}
	if len(fallbackEntries) != 1 || fallbackEntries[0].LookupIndex != 0 {
		t.Fatalf("non-matching variation selected lookups = %+v, want base Lookup 0", fallbackEntries)
	}
	fallbackShaped := ShapedText{Clusters: []ShapedCluster{{Text: "a", GlyphID: 1, HasGlyph: true}}}
	if err := (SFNTShaper{Font: fallbackFont}).applyGSUBSubstitutions(&fallbackShaped, 1); err != nil {
		t.Fatalf("apply base GSUB Feature after non-matching variation: %v", err)
	}
	if len(fallbackShaped.Clusters) != 1 || fallbackShaped.Clusters[0].GlyphID != 2 {
		t.Fatalf("non-matching variation shaped result = %#v, want base glyph 2", fallbackShaped.Clusters)
	}

	invalidAlternateReferenceData := append([]byte(nil), fontData...)
	binary.BigEndian.PutUint16(invalidAlternateReferenceData[154:], 2) // LookupList has only indices 0 and 1.
	invalidAlternateReferenceFont := &FontContainer{data: invalidAlternateReferenceData, tables: tables}
	invalidReferenceShape := ShapedText{Clusters: []ShapedCluster{{Text: "a", GlyphID: 1, HasGlyph: true}}}
	if err := (SFNTShaper{Font: invalidAlternateReferenceFont}).applyGSUBSubstitutions(&invalidReferenceShape, 1); err == nil {
		t.Fatal("accepted out-of-range alternate Feature lookup reference during shaping")
	}

	malformedAlternateSubtableData := append([]byte(nil), fontData...)
	binary.BigEndian.PutUint16(malformedAlternateSubtableData[100:], 99) // Unsupported SingleSubst format.
	malformedAlternateSubtableFont := &FontContainer{data: malformedAlternateSubtableData, tables: tables}
	malformedShape := ShapedText{Clusters: []ShapedCluster{{Text: "a", GlyphID: 1, HasGlyph: true}}}
	if err := (SFNTShaper{Font: malformedAlternateSubtableFont}).applyGSUBSubstitutions(&malformedShape, 1); err == nil {
		t.Fatal("accepted malformed alternate SingleSubst subtable during shaping")
	}
}

func TestBuildOpenTypeGSUBExecutionPlanPreservesCrossTypeLookupOrder(t *testing.T) {
	contexts := []openTypeContextSubstitutionLookup{{LookupIndex: 3, LookupFlag: 0x0008}, {LookupIndex: 1}}
	ligatures := []openTypeGSUBLigatureLookup{{LookupIndex: 2, LookupFlag: 0x0002}, {LookupIndex: 0}}
	plan := buildOpenTypeGSUBExecutionPlan(contexts, ligatures)
	wantIndices := []int{0, 1, 2, 3}
	wantTypes := []uint16{4, 5, 4, 5}
	if len(plan) != len(wantIndices) { t.Fatalf("execution plan length = %d, want %d", len(plan), len(wantIndices)) }
	for i := range plan {
		if plan[i].LookupIndex != wantIndices[i] || plan[i].LookupType != wantTypes[i] {
			t.Fatalf("plan[%d] = (index %d, type %d), want (index %d, type %d)", i, plan[i].LookupIndex, plan[i].LookupType, wantIndices[i], wantTypes[i])
		}
	}
	if plan[3].LookupFlag != 0x0008 || plan[2].LookupFlag != 0x0002 {
		t.Fatalf("lookup flags were not retained in execution plan: %#v", plan)
	}
}

func TestOrderedOpenTypeLookupIndices(t *testing.T) {
	got := orderedOpenTypeLookupIndices([]int{4, 1, 3, 1, 0, 4, 2})
	want := []int{0, 1, 2, 3, 4}
	if len(got) != len(want) {
		t.Fatalf("ordered lookup indices = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ordered lookup indices = %v, want %v", got, want)
		}
	}
	if empty := orderedOpenTypeLookupIndices(nil); len(empty) != 0 {
		t.Fatalf("empty lookup list = %v, want empty", empty)
	}
}

func TestSelectOpenTypeDefaultGSUBFeatures(t *testing.T) {
	makeLayout := func(scriptTag string, required uint16, optional []uint16) []byte {
		data := make([]byte, 46)
		binary.BigEndian.PutUint16(data[0:], 1)
		copy(data[2:6], scriptTag)
		binary.BigEndian.PutUint16(data[6:], 8)
		binary.BigEndian.PutUint16(data[8:], 4)
		binary.BigEndian.PutUint16(data[14:], required)
		binary.BigEndian.PutUint16(data[16:], uint16(len(optional)))
		for i, index := range optional {
			binary.BigEndian.PutUint16(data[18+i*2:], index)
		}
		binary.BigEndian.PutUint16(data[24:], 2)
		copy(data[26:30], "liga")
		binary.BigEndian.PutUint16(data[30:], 14)
		copy(data[32:36], "rlig")
		binary.BigEndian.PutUint16(data[36:], 18)
		return data
	}

	tests := []struct {
		name string
		data []byte
		want []int
		wantErr bool
	}{
		{name: "required and optional features preserve order", data: makeLayout("DFLT", 0, []uint16{1, 0}), want: []int{0, 1}},
		{name: "latn fallback", data: makeLayout("latn", 0xffff, []uint16{1}), want: []int{1}},
		{name: "unsupported feature ignored", data: func() []byte { d := makeLayout("DFLT", 0xffff, []uint16{0}); copy(d[26:30], "kern"); return d }()},
		{name: "invalid optional feature rejected", data: makeLayout("DFLT", 0xffff, []uint16{2}), wantErr: true},
		{name: "invalid required feature rejected", data: makeLayout("DFLT", 2, nil), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := selectOpenTypeDefaultFeatures(tt.data, 0, 24, "GSUB")
			if (err != nil) != tt.wantErr {
				t.Fatalf("selectOpenTypeDefaultFeatures() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil {
				if len(got) != len(tt.want) {
					t.Fatalf("selected features = %v, want %v", got, tt.want)
				}
				for i := range tt.want {
					if got[i] != tt.want[i] {
						t.Fatalf("selected features = %v, want %v", got, tt.want)
					}
				}
			}
		})
	}

	t.Run("DFLT takes precedence over latn", func(t *testing.T) {
		data := make([]byte, 60)
		binary.BigEndian.PutUint16(data[0:], 2)
		copy(data[2:6], "DFLT")
		binary.BigEndian.PutUint16(data[6:], 14)
		copy(data[8:12], "latn")
		binary.BigEndian.PutUint16(data[12:], 24)
		binary.BigEndian.PutUint16(data[24:], 4)
		binary.BigEndian.PutUint16(data[28:], 0xffff)
		binary.BigEndian.PutUint16(data[30:], 1)
		binary.BigEndian.PutUint16(data[32:], 1)
		binary.BigEndian.PutUint16(data[34:], 1)
		copy(data[36:40], "rlig")
		binary.BigEndian.PutUint16(data[40:], 14)
		copy(data[42:46], "liga")
		binary.BigEndian.PutUint16(data[46:], 18)
		got, err := selectOpenTypeDefaultFeatures(data, 0, 34, "GSUB")
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Fatalf("DFLT must take precedence even without default LangSys; got %v", got)
		}
	})

	malformed := []struct {
		name string
		data []byte
		scriptOffset int
	}{
		{name: "truncated ScriptList directory", data: func() []byte { d := make([]byte, 13); binary.BigEndian.PutUint16(d, 2); return d }(), scriptOffset: 11},
		{name: "unsorted ScriptRecords", data: func() []byte { d := make([]byte, 80); binary.BigEndian.PutUint16(d, 2); copy(d[2:6], "latn"); binary.BigEndian.PutUint16(d[6:], 14); copy(d[8:12], "DFLT"); binary.BigEndian.PutUint16(d[12:], 24); return d }(), scriptOffset: 40},
		{name: "duplicate Script table offsets", data: func() []byte { d := make([]byte, 80); binary.BigEndian.PutUint16(d, 2); copy(d[2:6], "DFLT"); binary.BigEndian.PutUint16(d[6:], 14); copy(d[8:12], "latn"); binary.BigEndian.PutUint16(d[12:], 14); return d }(), scriptOffset: 40},
	}
	for _, tt := range malformed {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := selectOpenTypeDefaultFeatures(tt.data, 0, tt.scriptOffset, "GSUB"); err == nil {
				t.Fatal("accepted malformed ScriptList")
			}
		})
	}

	featureCases := []struct {
		name string
		mutate func([]byte)
	}{
		{name: "unsorted FeatureRecords", mutate: func(d []byte) { copy(d[26:30], "rlig"); copy(d[32:36], "liga") }},
		{name: "duplicate Feature table offsets", mutate: func(d []byte) { binary.BigEndian.PutUint16(d[36:], 14) }},
		{name: "truncated Feature lookup array", mutate: func(d []byte) { binary.BigEndian.PutUint16(d[44:], 2) }},
		{name: "Feature lookup array cannot cross next sibling", mutate: func(d []byte) { binary.BigEndian.PutUint16(d[40:], 2) }},
		{name: "invalid FeatureParams offset", mutate: func(d []byte) { binary.BigEndian.PutUint16(d[38:], 1) }},
		{name: "overlapping Feature tables", mutate: func(d []byte) { binary.BigEndian.PutUint16(d[36:], 16) }},
	}
	for _, tt := range featureCases {
		t.Run(tt.name, func(t *testing.T) {
			d := makeLayout("DFLT", 0xffff, []uint16{0})
			tt.mutate(d)
			if _, err := selectOpenTypeDefaultFeatures(d, 0, 24, "GSUB"); err == nil {
				t.Fatal("accepted malformed FeatureList")
			}
		})
	}

	t.Run("malformed named LangSys rejected even when default is absent", func(t *testing.T) {
		data := make([]byte, 64)
		binary.BigEndian.PutUint16(data[0:], 1)
		copy(data[2:6], "DFLT")
		binary.BigEndian.PutUint16(data[6:], 8)
		binary.BigEndian.PutUint16(data[10:], 1)
		copy(data[12:16], "ENG ")
		binary.BigEndian.PutUint16(data[16:], 8)
		if _, err := selectOpenTypeDefaultFeatures(data, 0, 24, "GSUB"); err == nil {
			t.Fatal("accepted malformed named LangSys offset")
		}
	})

	t.Run("default LangSys bounded by next Script sibling", func(t *testing.T) {
		data := make([]byte, 80)
		binary.BigEndian.PutUint16(data[0:], 2)
		copy(data[2:6], "DFLT")
		binary.BigEndian.PutUint16(data[6:], 14)
		copy(data[8:12], "latn")
		binary.BigEndian.PutUint16(data[12:], 24)
		binary.BigEndian.PutUint16(data[14:], 8)
		if _, err := selectOpenTypeDefaultFeatures(data, 0, 24, "GSUB"); err == nil {
			t.Fatal("accepted a default LangSys extending into the next Script")
		}
	})
}

func TestSFNTShaperAppliesGSUBLigature(t *testing.T) {
	head := make([]byte, 54)
	binary.BigEndian.PutUint16(head[18:], 1000)
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint16(hhea[4:], 800)
	binary.BigEndian.PutUint16(hhea[6:], uint16(65536-200))
	binary.BigEndian.PutUint16(hhea[34:], 5)
	maxp := make([]byte, 6)
	binary.BigEndian.PutUint16(maxp[4:], 5)
	hmtx := make([]byte, 20)
	for i, advance := range []uint16{500, 400, 450, 700, 300} {
		binary.BigEndian.PutUint16(hmtx[i*4:], advance)
	}
	cmap := make([]byte, 64)
	binary.BigEndian.PutUint16(cmap[2:], 1)
	binary.BigEndian.PutUint16(cmap[4:], 3)
	binary.BigEndian.PutUint16(cmap[6:], 10)
	binary.BigEndian.PutUint32(cmap[8:], 12)
	binary.BigEndian.PutUint16(cmap[12:], 12)
	binary.BigEndian.PutUint32(cmap[16:], 52)
	binary.BigEndian.PutUint32(cmap[24:], 3)
	binary.BigEndian.PutUint32(cmap[28:], 65)
	binary.BigEndian.PutUint32(cmap[32:], 66)
	binary.BigEndian.PutUint32(cmap[36:], 1)
	binary.BigEndian.PutUint32(cmap[40:], 67)
	binary.BigEndian.PutUint32(cmap[44:], 67)
	binary.BigEndian.PutUint32(cmap[48:], 0) // first combining mark maps to glyph zero
	binary.BigEndian.PutUint32(cmap[52:], 68)
	binary.BigEndian.PutUint32(cmap[56:], 68)
	binary.BigEndian.PutUint32(cmap[60:], 4) // second combining mark maps to glyph four

	// Minimal GSUB 1.0: DFLT/default LangSys -> liga -> lookup 0 -> A+B => glyph 3.
	gsub := make([]byte, 80)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	binary.BigEndian.PutUint16(gsub[4:], 10) // ScriptList
	binary.BigEndian.PutUint16(gsub[6:], 30) // FeatureList
	binary.BigEndian.PutUint16(gsub[8:], 44) // LookupList
	binary.BigEndian.PutUint16(gsub[10:], 1)
	copy(gsub[12:16], "DFLT")
	binary.BigEndian.PutUint16(gsub[16:], 8)
	binary.BigEndian.PutUint16(gsub[18:], 4) // Script default LangSys
	binary.BigEndian.PutUint16(gsub[22:], 0) // lookupOrder
	binary.BigEndian.PutUint16(gsub[24:], 0xffff) // no required feature
	binary.BigEndian.PutUint16(gsub[26:], 1) // one optional feature
	binary.BigEndian.PutUint16(gsub[28:], 0) // feature index 0
	binary.BigEndian.PutUint16(gsub[30:], 1)
	copy(gsub[32:36], "liga")
	binary.BigEndian.PutUint16(gsub[36:], 8)
	binary.BigEndian.PutUint16(gsub[38:], 0)
	binary.BigEndian.PutUint16(gsub[40:], 1)
	binary.BigEndian.PutUint16(gsub[42:], 0)
	binary.BigEndian.PutUint16(gsub[44:], 1)
	binary.BigEndian.PutUint16(gsub[46:], 4)
	binary.BigEndian.PutUint16(gsub[48:], 4) // LigatureSubst lookup
	binary.BigEndian.PutUint16(gsub[52:], 1)
	binary.BigEndian.PutUint16(gsub[54:], 8)
	binary.BigEndian.PutUint16(gsub[56:], 1)
	binary.BigEndian.PutUint16(gsub[58:], 18)
	binary.BigEndian.PutUint16(gsub[60:], 1)
	binary.BigEndian.PutUint16(gsub[62:], 8)
	binary.BigEndian.PutUint16(gsub[64:], 1)
	binary.BigEndian.PutUint16(gsub[66:], 4)
	binary.BigEndian.PutUint16(gsub[68:], 3)
	binary.BigEndian.PutUint16(gsub[70:], 2)
	binary.BigEndian.PutUint16(gsub[72:], 2)
	binary.BigEndian.PutUint16(gsub[74:], 1)
	binary.BigEndian.PutUint16(gsub[76:], 1)
	binary.BigEndian.PutUint16(gsub[78:], 1)

	// GPOS 1.0: DFLT/default LangSys -> mark -> MarkToLigature then MarkToMark.
	// The ligature glyph (3) has two components; glyph 0 attaches to its
	// final component, then glyph 4 attaches to that first mark.
	gpos := make([]byte, 188)
	binary.BigEndian.PutUint32(gpos[0:], 0x00010000)
	binary.BigEndian.PutUint16(gpos[4:], 10)
	binary.BigEndian.PutUint16(gpos[6:], 30)
	binary.BigEndian.PutUint16(gpos[8:], 46)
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
	binary.BigEndian.PutUint16(gpos[40:], 2)
	binary.BigEndian.PutUint16(gpos[42:], 0)
	binary.BigEndian.PutUint16(gpos[44:], 1)
	// LookupList: MarkToLigature first, then MarkToMark.
	binary.BigEndian.PutUint16(gpos[46:], 2)
	binary.BigEndian.PutUint16(gpos[48:], 6)
	binary.BigEndian.PutUint16(gpos[50:], 76)
	binary.BigEndian.PutUint16(gpos[52:], 5)
	binary.BigEndian.PutUint16(gpos[54:], 0)
	binary.BigEndian.PutUint16(gpos[56:], 1)
	binary.BigEndian.PutUint16(gpos[58:], 8)
	sub := gpos[60:122]
	binary.BigEndian.PutUint16(sub[0:], 1)
	binary.BigEndian.PutUint16(sub[2:], 12)
	binary.BigEndian.PutUint16(sub[4:], 20)
	binary.BigEndian.PutUint16(sub[6:], 1)
	binary.BigEndian.PutUint16(sub[8:], 28)
	binary.BigEndian.PutUint16(sub[10:], 40)
	binary.BigEndian.PutUint16(sub[12:], 1)
	binary.BigEndian.PutUint16(sub[14:], 1)
	binary.BigEndian.PutUint16(sub[16:], 0) // mark glyph 0
	binary.BigEndian.PutUint16(sub[20:], 1)
	binary.BigEndian.PutUint16(sub[22:], 1)
	binary.BigEndian.PutUint16(sub[24:], 3) // ligature glyph 3
	binary.BigEndian.PutUint16(sub[28:], 1)
	binary.BigEndian.PutUint16(sub[30:], 0)
	binary.BigEndian.PutUint16(sub[32:], 6)
	binary.BigEndian.PutUint16(sub[34:], 1)
	binary.BigEndian.PutUint16(sub[36:], 3)
	binary.BigEndian.PutUint16(sub[38:], 4)
	binary.BigEndian.PutUint16(sub[40:], 1)
	binary.BigEndian.PutUint16(sub[42:], 4)
	binary.BigEndian.PutUint16(sub[44:], 2)
	binary.BigEndian.PutUint16(sub[46:], 6)
	binary.BigEndian.PutUint16(sub[48:], 12)
	binary.BigEndian.PutUint16(sub[50:], 1)
	binary.BigEndian.PutUint16(sub[52:], 10)
	binary.BigEndian.PutUint16(sub[54:], 20)
	binary.BigEndian.PutUint16(sub[56:], 1)
	binary.BigEndian.PutUint16(sub[58:], 30)
	binary.BigEndian.PutUint16(sub[60:], 40)

	// Second selected lookup is ExtensionPos -> MarkToMark. This verifies
	// type-9 dispatch as part of the actual ShapeText stacked-mark pipeline.
	binary.BigEndian.PutUint16(gpos[122:], 9)
	binary.BigEndian.PutUint16(gpos[124:], 0)
	binary.BigEndian.PutUint16(gpos[126:], 1)
	binary.BigEndian.PutUint16(gpos[128:], 8)
	binary.BigEndian.PutUint16(gpos[130:], 1) // ExtensionPos format.
	binary.BigEndian.PutUint16(gpos[132:], 6) // Wrapped MarkToMark lookup.
	binary.BigEndian.PutUint32(gpos[134:], 8) // Extension target relative to wrapper.
	markMark := gpos[138:]
	binary.BigEndian.PutUint16(markMark[0:], 1)
	binary.BigEndian.PutUint16(markMark[2:], 12)
	binary.BigEndian.PutUint16(markMark[4:], 20)
	binary.BigEndian.PutUint16(markMark[6:], 1)
	binary.BigEndian.PutUint16(markMark[8:], 28)
	binary.BigEndian.PutUint16(markMark[10:], 40)
	binary.BigEndian.PutUint16(markMark[12:], 1)
	binary.BigEndian.PutUint16(markMark[14:], 1)
	binary.BigEndian.PutUint16(markMark[16:], 4) // Mark1: second mark.
	binary.BigEndian.PutUint16(markMark[20:], 1)
	binary.BigEndian.PutUint16(markMark[22:], 1)
	binary.BigEndian.PutUint16(markMark[24:], 0) // Mark2: first mark.
	binary.BigEndian.PutUint16(markMark[28:], 1)
	binary.BigEndian.PutUint16(markMark[30:], 0)
	binary.BigEndian.PutUint16(markMark[32:], 6)
	binary.BigEndian.PutUint16(markMark[34:], 1)
	binary.BigEndian.PutUint16(markMark[36:], 3)
	binary.BigEndian.PutUint16(markMark[38:], 4)
	binary.BigEndian.PutUint16(markMark[40:], 1)
	binary.BigEndian.PutUint16(markMark[42:], 4)
	binary.BigEndian.PutUint16(markMark[44:], 1)
	binary.BigEndian.PutUint16(markMark[46:], 10)
	binary.BigEndian.PutUint16(markMark[48:], 20)

	tables := []struct {
		tag  string
		data []byte
	}{
		{"head", head}, {"hhea", hhea}, {"maxp", maxp},
		{"hmtx", hmtx}, {"cmap", cmap}, {"GSUB", gsub}, {"GPOS", gpos},
	}
	fontData := make([]byte, 12+16*len(tables))
	copy(fontData, "OTTO")
	binary.BigEndian.PutUint16(fontData[4:], uint16(len(tables)))
	for i, table := range tables {
		record := fontData[12+i*16:]
		copy(record[:4], table.tag)
		binary.BigEndian.PutUint32(record[8:], uint32(len(fontData)))
		binary.BigEndian.PutUint32(record[12:], uint32(len(table.data)))
		fontData = append(fontData, table.data...)
	}
	font, err := ParseFontContainer(fontData)
	if err != nil {
		t.Fatal(err)
	}
	shaped, err := (SFNTShaper{Font: font}).ShapeText("AB", TextStyle{FontSize: "10px"})
	if err != nil {
		t.Fatal(err)
	}
	if len(shaped.Clusters) != 1 {
		t.Fatalf("got %d clusters, want one ligature cluster: %+v", len(shaped.Clusters), shaped.Clusters)
	}
	cluster := shaped.Clusters[0]
	if cluster.Text != "AB" || !cluster.HasGlyph || cluster.GlyphID != 3 {
		t.Fatalf("unexpected ligature cluster: %+v", cluster)
	}
	if len(cluster.LigatureComponents) != 2 || cluster.LigatureComponents[0] != "A" || cluster.LigatureComponents[1] != "B" {
		t.Fatalf("GSUB did not preserve ligature source components: %+v", cluster.LigatureComponents)
	}
	if cluster.Advance != 7 {
		t.Fatalf("ligature advance = %v, want 7px", cluster.Advance)
	}
	if err := ValidateShapedText("AB", shaped); err != nil {
		t.Fatalf("ligature lost source text: %v", err)
	}

	// Exercise the complete pipeline: cmap maps A/B/C, GSUB turns A+B into
	// ligature glyph 3 while preserving two components, then GPOS attaches
	// the following mark glyph 0 to component two.
	combined, err := (SFNTShaper{Font: font}).ShapeText("ABC", TextStyle{FontSize: "10px"})
	if err != nil {
		t.Fatalf("ShapeText GSUB -> GPOS MarkToLigature: %v", err)
	}
	if len(combined.Clusters) != 2 {
		t.Fatalf("combined shaping produced %d clusters, want ligature + mark: %+v", len(combined.Clusters), combined.Clusters)
	}
	ligature, mark := combined.Clusters[0], combined.Clusters[1]
	if ligature.GlyphID != 3 || ligature.Text != "AB" || len(ligature.LigatureComponents) != 2 {
		t.Fatalf("GSUB ligature component metadata missing before GPOS: %+v", ligature)
	}
	if mark.GlyphID != 0 || mark.Text != "C" || math.Abs(mark.XOffset-(-6.73)) > 1e-9 || math.Abs(mark.YOffset-0.36) > 1e-9 {
		t.Fatalf("GPOS MarkToLigature did not position mark on final component: %+v", mark)
	}
	if ligature.Advance != 7 || mark.Advance != 5 {
		t.Fatalf("MarkToLigature changed advances: ligature=%v mark=%v", ligature.Advance, mark.Advance)
	}
	if err := ValidateShapedText("ABC", combined); err != nil {
		t.Fatalf("combined shaping lost source text: %v", err)
	}

	// Execute the selected liga Lookup over an explicit cluster stream.
	// The variation selector has no glyph but must remain in the output while
	// the visible A/B components still form the configured ligature.
	acrossGlyphless := ShapedText{Clusters: []ShapedCluster{
		{Text: "A", GlyphID: 1, HasGlyph: true},
		{Text: "\uFE0F", HasGlyph: false},
		{Text: "B", GlyphID: 2, HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&acrossGlyphless, 1); err != nil {
		t.Fatalf("apply selected GSUB liga Lookup across glyphless cluster: %v", err)
	}
	if len(acrossGlyphless.Clusters) != 3 ||
		acrossGlyphless.Clusters[0].GlyphID != 3 || !acrossGlyphless.Clusters[0].HasGlyph ||
		acrossGlyphless.Clusters[0].Text != "A" ||
		acrossGlyphless.Clusters[1].Text != "\uFE0F" || acrossGlyphless.Clusters[1].HasGlyph || !acrossGlyphless.Clusters[1].LigatureSpanContinuation ||
		acrossGlyphless.Clusters[2].Text != "B" || acrossGlyphless.Clusters[2].HasGlyph || !acrossGlyphless.Clusters[2].LigatureSpanContinuation {
		t.Fatalf("selected GSUB Lookup result across glyphless cluster = %+v, want source-ordered ligature and continuation clusters", acrossGlyphless.Clusters)
	}
	if err := ValidateShapedText("A\uFE0FB", acrossGlyphless); err != nil {
		t.Fatalf("selected GSUB Lookup changed source order: %v", err)
	}

	// The same lookup can substitute at multiple independent positions.
	doubled, err := (SFNTShaper{Font: font}).ShapeText("ABAB", TextStyle{FontSize: "10px"})
	if err != nil {
		t.Fatal(err)
	}
	if len(doubled.Clusters) != 2 || doubled.Clusters[0].GlyphID != 3 || doubled.Clusters[1].GlyphID != 3 || doubled.Clusters[0].Text != "AB" || doubled.Clusters[1].Text != "AB" {
		t.Fatalf("multiple ligatures were not applied independently: %+v", doubled.Clusters)
	}

	// Two non-contiguous ligatures must preserve both source spans in order.
	interleaved, err := (SFNTShaper{Font: font}).ShapeText("A\uFE0FBA\uFE0FB", TextStyle{FontSize: "10px"})
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateShapedText("A\uFE0FBA\uFE0FB", interleaved); err != nil {
		t.Fatalf("multiple non-contiguous ligatures changed source order: %v", err)
	}
	if len(interleaved.Clusters) != 6 {
		t.Fatalf("multiple non-contiguous ligature clusters = %d, want 6: %+v", len(interleaved.Clusters), interleaved.Clusters)
	}
	for _, start := range []int{0, 3} {
		if interleaved.Clusters[start].GlyphID != 3 || !interleaved.Clusters[start].HasGlyph ||
			interleaved.Clusters[start+1].Text != "\uFE0F" || !interleaved.Clusters[start+1].LigatureSpanContinuation ||
			interleaved.Clusters[start+2].Text != "B" || !interleaved.Clusters[start+2].LigatureSpanContinuation {
			t.Fatalf("non-contiguous ligature at cluster %d lost its source span: %+v", start, interleaved.Clusters)
		}
	}

	// Nonmatching glyph sequences must remain separate and keep their cmap IDs.
	unmatched, err := (SFNTShaper{Font: font}).ShapeText("AA", TextStyle{FontSize: "10px"})
	if err != nil {
		t.Fatal(err)
	}
	if len(unmatched.Clusters) != 2 || unmatched.Clusters[0].GlyphID != 1 || unmatched.Clusters[1].GlyphID != 1 || unmatched.Clusters[0].Text != "A" || unmatched.Clusters[1].Text != "A" {
		t.Fatalf("unmatched sequence was changed: %+v", unmatched.Clusters)
	}

	// A second combining mark is positioned relative to the first mark,
	// proving that MarkToMark inherits the MarkToLigature placement through
	// the complete ShapeText pipeline rather than only in an isolated helper.
	stacked, err := (SFNTShaper{Font: font}).ShapeText("ABCD", TextStyle{FontSize: "10px"})
	if err != nil {
		t.Fatalf("ShapeText GSUB -> GPOS stacked MarkToMark: %v", err)
	}
	if len(stacked.Clusters) != 3 {
		t.Fatalf("stacked shaping produced %d clusters, want ligature + two marks: %+v", len(stacked.Clusters), stacked.Clusters)
	}
	stackedLigature, firstMark, secondMark := stacked.Clusters[0], stacked.Clusters[1], stacked.Clusters[2]
	if stackedLigature.GlyphID != 3 || stackedLigature.Text != "AB" || firstMark.GlyphID != 0 || firstMark.Text != "C" || secondMark.GlyphID != 4 || secondMark.Text != "D" {
		t.Fatalf("unexpected stacked source/glyph sequence: %+v", stacked.Clusters)
	}
	if math.Abs(firstMark.XOffset-(-6.73)) > 1e-9 || math.Abs(firstMark.YOffset-0.36) > 1e-9 {
		t.Fatalf("MarkToLigature parent mark position = (%v,%v), want (-6.73,0.36)", firstMark.XOffset, firstMark.YOffset)
	}
	if math.Abs(secondMark.XOffset-(-11.66)) > 1e-9 || math.Abs(secondMark.YOffset-0.52) > 1e-9 {
		t.Fatalf("MarkToMark stacked position = (%v,%v), want (-11.66,0.52)", secondMark.XOffset, secondMark.YOffset)
	}
	if stackedLigature.Advance != 7 || firstMark.Advance != 5 || secondMark.Advance != 3 {
		t.Fatalf("stacked mark positioning changed advances: %+v", stacked.Clusters)
	}
	if err := ValidateShapedText("ABCD", stacked); err != nil {
		t.Fatalf("stacked shaping lost source text: %v", err)
	}

}


func TestFontVariationAxesAndCoordinateNormalization(t *testing.T) {
	makeFont := func(fvar []byte) *FontContainer {
		if fvar == nil {
			data := make([]byte, 28)
			copy(data, "OTTO")
			binary.BigEndian.PutUint16(data[4:], 1)
			copy(data[12:], "head")
			binary.BigEndian.PutUint32(data[20:], 28)
			returnFont, err := ParseFontContainer(data)
			if err != nil {
				t.Fatalf("parse static font fixture: %v", err)
			}
			return returnFont
		}
		data := make([]byte, 28)
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], 1)
		copy(data[12:], "fvar")
		binary.BigEndian.PutUint32(data[20:], 28)
		binary.BigEndian.PutUint32(data[24:], uint32(len(fvar)))
		data = append(data, fvar...)
		font, err := ParseFontContainer(data)
		if err != nil {
			t.Fatalf("parse fvar font fixture: %v", err)
		}
		return font
	}
	makeFvar := func(axisTags []string, minValues, defaults, maxValues []int32, instanceCoordinates [][]int32) []byte {
		axisCount := len(axisTags)
		instanceCount := len(instanceCoordinates)
		instanceSize := 0
		if instanceCount > 0 {
			instanceSize = 4 + axisCount*4
		}
		data := make([]byte, 16+axisCount*20+instanceCount*instanceSize)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 0)
		binary.BigEndian.PutUint16(data[4:], 16)
		binary.BigEndian.PutUint16(data[6:], 2)
		binary.BigEndian.PutUint16(data[8:], uint16(axisCount))
		binary.BigEndian.PutUint16(data[10:], 20)
		binary.BigEndian.PutUint16(data[12:], uint16(instanceCount))
		binary.BigEndian.PutUint16(data[14:], uint16(instanceSize))
		for i, tag := range axisTags {
			record := data[16+i*20 : 16+(i+1)*20]
			copy(record, tag)
			binary.BigEndian.PutUint32(record[4:], uint32(minValues[i]))
			binary.BigEndian.PutUint32(record[8:], uint32(defaults[i]))
			binary.BigEndian.PutUint32(record[12:], uint32(maxValues[i]))
			binary.BigEndian.PutUint16(record[18:], uint16(256+i))
		}
		for i, coordinates := range instanceCoordinates {
			record := data[16+axisCount*20+i*instanceSize:]
			binary.BigEndian.PutUint16(record[0:], uint16(300+i))
			for axisIndex, coordinate := range coordinates {
				binary.BigEndian.PutUint32(record[4+axisIndex*4:], uint32(coordinate))
			}
		}
		return data
	}
	fixed := func(value int32) int32 { return value * 65536 }
	font := makeFont(makeFvar(
		[]string{"wght", "wdth"},
		[]int32{fixed(100), fixed(50)},
		[]int32{fixed(400), fixed(100)},
		[]int32{fixed(900), fixed(200)},
		[][]int32{{fixed(700), fixed(120)}},
	))
	axes, err := font.VariationAxes()
	if err != nil {
		t.Fatalf("parse valid fvar axes: %v", err)
	}
	if len(axes) != 2 || axes[0].Tag != "wght" || axes[0].MinValue != 100 || axes[0].DefaultValue != 400 || axes[0].MaxValue != 900 || axes[1].Tag != "wdth" {
		t.Fatalf("unexpected axes: %+v", axes)
	}
	coordinates, err := font.NormalizeVariationCoordinates(nil)
	if err != nil {
		t.Fatalf("normalize default coordinates: %v", err)
	}
	if coordinates["wght"] != 0 || coordinates["wdth"] != 0 {
		t.Fatalf("default coordinates = %v, want both zero", coordinates)
	}
	coordinates, err = font.NormalizeVariationCoordinates(map[string]float64{"wght": 100, "wdth": 200})
	if err != nil {
		t.Fatalf("normalize minimum/maximum coordinates: %v", err)
	}
	if coordinates["wght"] != -1 || coordinates["wdth"] != 1 {
		t.Fatalf("boundary coordinates = %v, want wght=-1 and wdth=1", coordinates)
	}
	coordinates, err = font.NormalizeVariationCoordinates(map[string]float64{"wght": 650, "wdth": 150})
	if err != nil {
		t.Fatalf("normalize intermediate coordinates: %v", err)
	}
	if coordinates["wght"] != 0.5 || coordinates["wdth"] != 0.5 {
		t.Fatalf("intermediate coordinates = %v, want both 0.5", coordinates)
	}
	coordinates, err = font.NormalizeVariationCoordinates(map[string]float64{"wght": -100, "wdth": 500})
	if err != nil {
		t.Fatalf("clamp out-of-range coordinates: %v", err)
	}
	if coordinates["wght"] != -1 || coordinates["wdth"] != 1 {
		t.Fatalf("clamped coordinates = %v, want -1/+1", coordinates)
	}
	if _, err := font.NormalizeVariationCoordinates(map[string]float64{"opsz": 12}); err == nil {
		t.Fatal("accepted unknown variation axis")
	}
	if _, err := font.NormalizeVariationCoordinates(map[string]float64{"wght": math.NaN()}); err == nil {
		t.Fatal("accepted NaN variation coordinate")
	}
	if _, err := font.NormalizeVariationCoordinates(map[string]float64{"wght": math.Inf(1)}); err == nil {
		t.Fatal("accepted infinite variation coordinate")
	}

	staticFont := makeFont(nil)
	staticAxes, err := staticFont.VariationAxes()
	if err != nil || len(staticAxes) != 0 {
		t.Fatalf("static font axes = %v, error = %v; want empty axes and no error", staticAxes, err)
	}
	staticCoordinates, err := staticFont.NormalizeVariationCoordinates(nil)
	if err != nil || len(staticCoordinates) != 0 {
		t.Fatalf("static font coordinates = %v, error = %v; want empty map and no error", staticCoordinates, err)
	}
}

func TestFontVariationAxesRejectMalformedFvarTables(t *testing.T) {
	makeFont := func(fvar []byte) *FontContainer {
		data := make([]byte, 28)
		copy(data, "OTTO")
		binary.BigEndian.PutUint16(data[4:], 1)
		copy(data[12:], "fvar")
		binary.BigEndian.PutUint32(data[20:], 28)
		binary.BigEndian.PutUint32(data[24:], uint32(len(fvar)))
		data = append(data, fvar...)
		font, err := ParseFontContainer(data)
		if err != nil {
			t.Fatalf("parse SFNT fixture: %v", err)
		}
		return font
	}
	valid := func() []byte {
		data := make([]byte, 36)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[4:], 16)
		binary.BigEndian.PutUint16(data[6:], 2)
		binary.BigEndian.PutUint16(data[8:], 1)
		binary.BigEndian.PutUint16(data[10:], 20)
		copy(data[16:], "wght")
		binary.BigEndian.PutUint32(data[20:], uint32(int32(100*65536)))
		binary.BigEndian.PutUint32(data[24:], uint32(int32(400*65536)))
		binary.BigEndian.PutUint32(data[28:], uint32(int32(900*65536)))
		return data
	}
	for _, tc := range []struct {
		name   string
		mutate func([]byte) []byte
	}{
		{name: "truncated header", mutate: func(data []byte) []byte { return data[:15] }},
		{name: "unsupported version", mutate: func(data []byte) []byte { binary.BigEndian.PutUint16(data, 2); return data }},
		{name: "invalid reserved field", mutate: func(data []byte) []byte { binary.BigEndian.PutUint16(data[6:], 0); return data }},
		{name: "zero axes", mutate: func(data []byte) []byte { binary.BigEndian.PutUint16(data[8:], 0); return data }},
		{name: "too many axes", mutate: func(data []byte) []byte { binary.BigEndian.PutUint16(data[8:], 65); return data }},
		{name: "invalid axis record size", mutate: func(data []byte) []byte { binary.BigEndian.PutUint16(data[10:], 19); return data }},
		{name: "axes offset overlaps header", mutate: func(data []byte) []byte { binary.BigEndian.PutUint16(data[4:], 12); return data }},
		{name: "truncated axis record", mutate: func(data []byte) []byte { return data[:35] }},
		{name: "invalid axis range", mutate: func(data []byte) []byte { binary.BigEndian.PutUint32(data[20:], uint32(int32(500*65536))); return data }},
		{name: "reserved axis flags", mutate: func(data []byte) []byte { binary.BigEndian.PutUint16(data[32:], 2); return data }},
		{name: "non-printable axis tag", mutate: func(data []byte) []byte { data[16] = 0; return data }},
		{name: "duplicate axis tags", mutate: func(data []byte) []byte {
			data = append(data, make([]byte, 20)...)
			binary.BigEndian.PutUint16(data[8:], 2)
			copy(data[36:], data[16:20])
			binary.BigEndian.PutUint32(data[40:], uint32(int32(100*65536)))
			binary.BigEndian.PutUint32(data[44:], uint32(int32(400*65536)))
			binary.BigEndian.PutUint32(data[48:], uint32(int32(900*65536)))
			return data
		}},
		{name: "instance size too small", mutate: func(data []byte) []byte {
			data = append(data, make([]byte, 10)...)
			binary.BigEndian.PutUint16(data[12:], 1)
			binary.BigEndian.PutUint16(data[14:], 7)
			return data
		}},
		{name: "truncated instance record", mutate: func(data []byte) []byte {
			data = append(data, make([]byte, 9)...)
			binary.BigEndian.PutUint16(data[12:], 1)
			binary.BigEndian.PutUint16(data[14:], 10)
			return data
		}},
		{name: "instance coordinate outside axis range", mutate: func(data []byte) []byte {
			data = append(data, make([]byte, 10)...)
			binary.BigEndian.PutUint16(data[12:], 1)
			binary.BigEndian.PutUint16(data[14:], 10)
			binary.BigEndian.PutUint32(data[40:], uint32(int32(1000*65536)))
			return data
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := tc.mutate(valid())
			if _, err := makeFont(data).VariationAxes(); err == nil {
				t.Fatal("accepted malformed fvar table")
			}
		})
	}
}



func TestOpenTypeFeatureVariationsRejectsOffsetsIntoHeaderAndRecords(t *testing.T) {
	for _, tag := range []string{"GSUB", "GPOS"} {
		t.Run(tag, func(t *testing.T) {
			for _, target := range []uint32{4, 8, 12} {
				t.Run(fmt.Sprintf("ConditionSet offset %d", target), func(t *testing.T) {
					data := make([]byte, 68)
					const variationsOffset = 4 // zero is the absent-table sentinel to the selector
					binary.BigEndian.PutUint16(data[variationsOffset:], 1)
					binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
					binary.BigEndian.PutUint32(data[variationsOffset+8:], target)
					binary.BigEndian.PutUint32(data[variationsOffset+12:], 48)
					binary.BigEndian.PutUint16(data[variationsOffset+32:], 0) // valid empty ConditionSet
					binary.BigEndian.PutUint16(data[variationsOffset+48:], 1) // FeatureTableSubstitution 1.0
					binary.BigEndian.PutUint16(data[variationsOffset+50:], 0)
					binary.BigEndian.PutUint16(data[variationsOffset+52:], 0)
					if err := validateOpenTypeFeatureVariations(data, variationsOffset, 1, 1<<16, tag); err == nil {
						t.Fatalf("validator accepted ConditionSet offset %d into header/records", target)
					}
					if _, err := selectOpenTypeFeatureVariations(data, variationsOffset, nil, nil, 1, tag); err == nil {
						t.Fatalf("selector accepted ConditionSet offset %d into header/records", target)
					}
				})
				t.Run(fmt.Sprintf("FeatureTableSubstitution offset %d", target), func(t *testing.T) {
					data := make([]byte, 68)
					const variationsOffset = 4
					binary.BigEndian.PutUint16(data[variationsOffset:], 1)
					binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
					binary.BigEndian.PutUint32(data[variationsOffset+8:], 48)
					binary.BigEndian.PutUint32(data[variationsOffset+12:], target)
					binary.BigEndian.PutUint16(data[variationsOffset+32:], 0) // valid empty ConditionSet
					binary.BigEndian.PutUint16(data[variationsOffset+48:], 1) // valid substitution sibling
					binary.BigEndian.PutUint16(data[variationsOffset+50:], 0)
					binary.BigEndian.PutUint16(data[variationsOffset+52:], 0)
					if err := validateOpenTypeFeatureVariations(data, variationsOffset, 1, 1<<16, tag); err == nil {
						t.Fatalf("validator accepted FeatureTableSubstitution offset %d into header/records", target)
					}
					if _, err := selectOpenTypeFeatureVariations(data, variationsOffset, nil, nil, 1, tag); err == nil {
						t.Fatalf("selector accepted FeatureTableSubstitution offset %d into header/records", target)
					}
				})
			}
		})
	}
}

func TestOpenTypeFeatureVariationsSiblingBoundaries(t *testing.T) {
	for _, tag := range []string{"GSUB", "GPOS"} {
		t.Run(tag, func(t *testing.T) {
			t.Run("accepts out-of-order sibling targets", func(t *testing.T) {
				data := make([]byte, 64)
				binary.BigEndian.PutUint16(data[0:], 1)
				binary.BigEndian.PutUint32(data[4:], 2)
				// Record targets are intentionally out of order: 40, 32, 24.
				binary.BigEndian.PutUint32(data[8:], 40)
				binary.BigEndian.PutUint32(data[12:], 32)
				binary.BigEndian.PutUint32(data[16:], 24)
				binary.BigEndian.PutUint16(data[24:], 0) // empty ConditionSet
				binary.BigEndian.PutUint16(data[32:], 1) // FeatureTableSubstitution 1.0
				binary.BigEndian.PutUint16(data[34:], 0)
				binary.BigEndian.PutUint16(data[36:], 0)
				binary.BigEndian.PutUint16(data[40:], 0) // empty ConditionSet
				if err := validateOpenTypeFeatureVariations(data, 0, 1, 4, tag); err != nil {
					t.Fatalf("rejected valid out-of-order sibling targets: %v", err)
				}
			})

			t.Run("rejects duplicate nested table targets", func(t *testing.T) {
				data := make([]byte, 48)
				binary.BigEndian.PutUint16(data[0:], 1)
				binary.BigEndian.PutUint32(data[4:], 2)
				binary.BigEndian.PutUint32(data[8:], 24)
				binary.BigEndian.PutUint32(data[16:], 24)
				if err := validateOpenTypeFeatureVariations(data, 0, 1, 4, tag); err == nil {
					t.Fatal("accepted duplicate ConditionSet and FeatureTableSubstitution targets")
				}
			})

			t.Run("rejects ConditionSet crossing into next sibling", func(t *testing.T) {
				data := make([]byte, 48)
				binary.BigEndian.PutUint16(data[0:], 1)
				binary.BigEndian.PutUint32(data[4:], 1)
				binary.BigEndian.PutUint32(data[8:], 16)
				binary.BigEndian.PutUint32(data[12:], 32)
				binary.BigEndian.PutUint16(data[16:], 2)
				binary.BigEndian.PutUint32(data[18:], 10)
				binary.BigEndian.PutUint32(data[22:], 16)
				if err := validateOpenTypeFeatureVariations(data, 0, 1, 4, tag); err == nil {
					t.Fatal("accepted a ConditionSet condition offset crossing into FeatureTableSubstitution")
				}
			})

			t.Run("rejects substitution records crossing into next sibling", func(t *testing.T) {
				data := make([]byte, 48)
				binary.BigEndian.PutUint16(data[0:], 1)
				binary.BigEndian.PutUint32(data[4:], 2)
				binary.BigEndian.PutUint32(data[12:], 24)
				binary.BigEndian.PutUint32(data[16:], 32)
				binary.BigEndian.PutUint16(data[24:], 1)
				binary.BigEndian.PutUint16(data[26:], 0)
				binary.BigEndian.PutUint16(data[28:], 1)
				binary.BigEndian.PutUint16(data[32:], 0)
				if err := validateOpenTypeFeatureVariations(data, 0, 1, 4, tag); err == nil {
					t.Fatal("accepted FeatureTableSubstitution records crossing into the next ConditionSet")
				}
			})
		})
	}
}


func TestOpenTypeFeatureVariationsSelectionRejectsSiblingCrossing(t *testing.T) {
	for _, tag := range []string{"GSUB", "GPOS"} {
		t.Run(tag, func(t *testing.T) {
			data := make([]byte, 40)
			const variationsOffset = 4
			binary.BigEndian.PutUint16(data[variationsOffset:], 1)
			binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
			binary.BigEndian.PutUint32(data[variationsOffset+8:], 16)
			binary.BigEndian.PutUint32(data[variationsOffset+12:], 26)
			// ConditionSet starts at +16 and its sole ConditionTable starts
			// at +6. Only four bytes remain before the substitution sibling
			// at +26, but ConditionFormat1 requires eight bytes.
			conditionSet := variationsOffset + 16
			binary.BigEndian.PutUint16(data[conditionSet:], 1)
			binary.BigEndian.PutUint32(data[conditionSet+2:], 6)
			substitution := variationsOffset + 26
			binary.BigEndian.PutUint16(data[substitution:], 1)
			binary.BigEndian.PutUint16(data[substitution+2:], 0)
			binary.BigEndian.PutUint16(data[substitution+4:], 0)
			if err := validateOpenTypeFeatureVariations(data, variationsOffset, 1, 1<<16, tag); err == nil {
				t.Fatal("validator accepted a ConditionTable crossing into the next sibling")
			}
			if _, err := selectOpenTypeFeatureVariations(data, variationsOffset, nil, nil, 1, tag); err == nil {
				t.Fatal("selection accepted a ConditionTable crossing into the next sibling")
			}
		})
	}
}

func TestOpenTypeFeatureVariationsRejectsMalformedLaterRecordAfterMatch(t *testing.T) {
	for _, tag := range []string{"GSUB", "GPOS"} {
		t.Run(tag, func(t *testing.T) {
			data := make([]byte, 40)
			const variationsOffset = 4
			binary.BigEndian.PutUint16(data[variationsOffset:], 1)
			binary.BigEndian.PutUint16(data[variationsOffset+2:], 0)
			binary.BigEndian.PutUint32(data[variationsOffset+4:], 2)
			// The first record is unconditional and has an empty, valid
			// FeatureTableSubstitution after the complete record array.
			binary.BigEndian.PutUint32(data[variationsOffset+12:], 26)
			// The second record is malformed: its ConditionSet offset
			// aliases the FeatureVariations record array.
			binary.BigEndian.PutUint32(data[variationsOffset+16:], 8)
			binary.BigEndian.PutUint16(data[variationsOffset+26:], 1) // FeatureTableSubstitution 1.0
			binary.BigEndian.PutUint16(data[variationsOffset+30:], 0)

			if _, err := selectOpenTypeFeatureVariations(data, variationsOffset, nil, nil, 1, tag); err == nil {
				t.Fatal("selector accepted malformed later record after an earlier unconditional match")
			}
		})
	}
}

func TestOpenTypeFeatureVariationsSelectFirstMatchingRecord(t *testing.T) {
	data := make([]byte, 52)
	const variationsOffset = 4
	binary.BigEndian.PutUint16(data[variationsOffset:], 1)
	binary.BigEndian.PutUint16(data[variationsOffset+2:], 0)
	binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
	// One record: ConditionSet at +16, FeatureTableSubstitution at +30.
	binary.BigEndian.PutUint32(data[variationsOffset+8:], 16)
	binary.BigEndian.PutUint32(data[variationsOffset+12:], 30)
	conditionSet := variationsOffset + 16
	binary.BigEndian.PutUint16(data[conditionSet:], 1)
	binary.BigEndian.PutUint32(data[conditionSet+2:], 6)
	condition := conditionSet + 6
	binary.BigEndian.PutUint16(data[condition:], 1) // format 1
	binary.BigEndian.PutUint16(data[condition+2:], 0) // axis index 0
	binary.BigEndian.PutUint16(data[condition+4:], uint16(0xe000))
	binary.BigEndian.PutUint16(data[condition+6:], uint16(int16(8192)))

	substitution := variationsOffset + 30
	binary.BigEndian.PutUint16(data[substitution:], 1)
	binary.BigEndian.PutUint16(data[substitution+2:], 0)
	binary.BigEndian.PutUint16(data[substitution+4:], 1)
	binary.BigEndian.PutUint16(data[substitution+6:], 0) // FeatureIndex 0
	binary.BigEndian.PutUint32(data[substitution+8:], 12)
	alternate := substitution + 12
	binary.BigEndian.PutUint16(data[alternate:], 0) // FeatureParams offset
	binary.BigEndian.PutUint16(data[alternate+2:], 1)
	binary.BigEndian.PutUint16(data[alternate+4:], 2) // LookupList index

	axes := []FontVariationAxis{{Tag: "wght", MinValue: 100, DefaultValue: 400, MaxValue: 900}}
	selected, err := selectOpenTypeFeatureVariations(data, variationsOffset, axes, map[string]float64{"wght": 0.5}, 1, "GSUB")
	if err != nil {
		t.Fatalf("select matching FeatureVariations record: %v", err)
	}
	feature, ok := selected[0]
	if !ok || len(feature) != 6 || binary.BigEndian.Uint16(feature[2:]) != 1 || binary.BigEndian.Uint16(feature[4:]) != 2 {
		t.Fatalf("selected alternate feature = %v, present=%v; want one lookup index 2", feature, ok)
	}

	// Both ends of the F2DOT14 interval are inclusive; just outside it does not match.
	for _, coordinate := range []float64{-0.5001, 0.5001} {
		selected, err = selectOpenTypeFeatureVariations(data, variationsOffset, axes, map[string]float64{"wght": coordinate}, 1, "GSUB")
		if err != nil {
			t.Fatalf("select non-matching record at %v: %v", coordinate, err)
		}
		if len(selected) != 0 {
			t.Fatalf("coordinate %v unexpectedly selected alternate features: %v", coordinate, selected)
		}
	}
	for _, coordinate := range []float64{-0.5, 0.5} {
		selected, err = selectOpenTypeFeatureVariations(data, variationsOffset, axes, map[string]float64{"wght": coordinate}, 1, "GSUB")
		if err != nil || len(selected[0]) == 0 {
			t.Fatalf("inclusive boundary %v did not match: features=%v error=%v", coordinate, selected, err)
		}
	}
}

func TestOpenTypeFeatureVariationsMatchAllAxisConditions(t *testing.T) {
	data := make([]byte, 66)
	const variationsOffset = 4
	binary.BigEndian.PutUint16(data[variationsOffset:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+8:], 16)
	binary.BigEndian.PutUint32(data[variationsOffset+12:], 44)

	conditionSet := variationsOffset + 16
	binary.BigEndian.PutUint16(data[conditionSet:], 2)
	binary.BigEndian.PutUint32(data[conditionSet+2:], 10)
	binary.BigEndian.PutUint32(data[conditionSet+6:], 18)
	firstCondition := conditionSet + 10
	binary.BigEndian.PutUint16(data[firstCondition:], 1)
	binary.BigEndian.PutUint16(data[firstCondition+2:], 0) // wght
	binary.BigEndian.PutUint16(data[firstCondition+4:], 0xe000) // F2DOT14 -0.5
	binary.BigEndian.PutUint16(data[firstCondition+6:], uint16(int16(8192)))
	secondCondition := conditionSet + 18
	binary.BigEndian.PutUint16(data[secondCondition:], 1)
	binary.BigEndian.PutUint16(data[secondCondition+2:], 1) // wdth
	binary.BigEndian.PutUint16(data[secondCondition+4:], uint16(int16(4096)))
	binary.BigEndian.PutUint16(data[secondCondition+6:], uint16(int16(12288)))

	substitution := variationsOffset + 44
	binary.BigEndian.PutUint16(data[substitution:], 1)
	binary.BigEndian.PutUint16(data[substitution+4:], 1)
	binary.BigEndian.PutUint16(data[substitution+6:], 0)
	binary.BigEndian.PutUint32(data[substitution+8:], 12)
	alternate := substitution + 12
	binary.BigEndian.PutUint16(data[alternate+2:], 1)
	binary.BigEndian.PutUint16(data[alternate+4:], 2)

	axes := []FontVariationAxis{
		{Tag: "wght", MinValue: 100, DefaultValue: 400, MaxValue: 900},
		{Tag: "wdth", MinValue: 50, DefaultValue: 100, MaxValue: 200},
	}
	selected, err := selectOpenTypeFeatureVariations(data, variationsOffset, axes,
		map[string]float64{"wght": 0, "wdth": 0.5}, 1, "GSUB")
	if err != nil {
		t.Fatalf("select record matching both axes: %v", err)
	}
	if got := binary.BigEndian.Uint16(selected[0][4:]); got != 2 {
		t.Fatalf("selected lookup index = %d, want 2", got)
	}

	// A record matches only when every axis condition matches.
	selected, err = selectOpenTypeFeatureVariations(data, variationsOffset, axes,
		map[string]float64{"wght": 0.75, "wdth": 0.5}, 1, "GSUB")
	if err != nil {
		t.Fatalf("select record with first axis outside range: %v", err)
	}
	if len(selected) != 0 {
		t.Fatalf("selected alternate despite first axis mismatch: %v", selected)
	}
	selected, err = selectOpenTypeFeatureVariations(data, variationsOffset, axes,
		map[string]float64{"wght": 0, "wdth": 0.8}, 1, "GSUB")
	if err != nil {
		t.Fatalf("select record with second axis outside range: %v", err)
	}
	if len(selected) != 0 {
		t.Fatalf("selected alternate despite second axis mismatch: %v", selected)
	}

	// Even after an earlier condition fails, malformed later conditions must
	// still be rejected instead of being skipped by short-circuit evaluation.
	binary.BigEndian.PutUint16(data[secondCondition:], 2)
	if _, err := selectOpenTypeFeatureVariations(data, variationsOffset, axes,
		map[string]float64{"wght": 0.75, "wdth": 0.5}, 1, "GSUB"); err == nil {
		t.Fatal("ignored malformed second condition after first condition did not match")
	}
}

func TestOpenTypeFeatureVariationsMatchesInclusiveNormalizedEndpoints(t *testing.T) {
	for _, tc := range []struct {
		name       string
		coordinate int16
	}{
		{name: "negative one", coordinate: -16384},
		{name: "positive one", coordinate: 16384},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := make([]byte, 52)
			const variationsOffset = 4
			binary.BigEndian.PutUint16(data[variationsOffset:], 1)
			binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
			binary.BigEndian.PutUint32(data[variationsOffset+8:], 16)
			binary.BigEndian.PutUint32(data[variationsOffset+12:], 30)

			conditionSet := variationsOffset + 16
			binary.BigEndian.PutUint16(data[conditionSet:], 1)
			binary.BigEndian.PutUint32(data[conditionSet+2:], 6)
			condition := conditionSet + 6
			binary.BigEndian.PutUint16(data[condition:], 1)
			binary.BigEndian.PutUint16(data[condition+2:], 0)
			binary.BigEndian.PutUint16(data[condition+4:], uint16(tc.coordinate))
			binary.BigEndian.PutUint16(data[condition+6:], uint16(tc.coordinate))

			substitution := variationsOffset + 30
			binary.BigEndian.PutUint16(data[substitution:], 1)
			binary.BigEndian.PutUint16(data[substitution+4:], 1)
			binary.BigEndian.PutUint16(data[substitution+6:], 0)
			binary.BigEndian.PutUint32(data[substitution+8:], 12)
			alternate := substitution + 12
			binary.BigEndian.PutUint16(data[alternate+2:], 1)
			binary.BigEndian.PutUint16(data[alternate+4:], 0)

			selected, err := selectOpenTypeFeatureVariations(data, variationsOffset,
				[]FontVariationAxis{{Tag: "wght"}}, map[string]float64{"wght": float64(tc.coordinate) / 16384}, 1, "GPOS")
			if err != nil {
				t.Fatalf("select endpoint-matching FeatureVariationRecord: %v", err)
			}
			if len(selected) != 1 {
				t.Fatalf("selected alternate feature count = %d, want 1 at coordinate %v", len(selected), float64(tc.coordinate)/16384)
			}
			if got := binary.BigEndian.Uint16(selected[0][4:]); got != 0 {
				t.Fatalf("selected alternate lookup index = %d, want 0", got)
			}
		})
	}
}

func TestOpenTypeFeatureVariationsRejectsOutOfRangeConditionBounds(t *testing.T) {
	for _, tc := range []struct {
		name     string
		minimum  uint16
		maximum  uint16
	}{
		{name: "minimum below minus one", minimum: 0xBFFF, maximum: 0x4000},
		{name: "maximum above plus one", minimum: 0xC000, maximum: 0x4001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := make([]byte, 42)
			const variationsOffset = 4
			binary.BigEndian.PutUint16(data[variationsOffset:], 1)
			binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
			binary.BigEndian.PutUint32(data[variationsOffset+8:], 16)
			conditionSet := variationsOffset + 16
			binary.BigEndian.PutUint16(data[conditionSet:], 1)
			binary.BigEndian.PutUint32(data[conditionSet+2:], 6)
			condition := conditionSet + 6
			binary.BigEndian.PutUint16(data[condition:], 1)
			binary.BigEndian.PutUint16(data[condition+2:], 0)
			binary.BigEndian.PutUint16(data[condition+4:], tc.minimum)
			binary.BigEndian.PutUint16(data[condition+6:], tc.maximum)

			_, err := selectOpenTypeFeatureVariations(data, variationsOffset,
				[]FontVariationAxis{{Tag: "wght"}}, map[string]float64{"wght": 0}, 1, "GPOS")
			if err == nil {
				t.Fatalf("accepted condition bounds outside normalized [-1, +1]: min=%#04x max=%#04x", tc.minimum, tc.maximum)
			}
		})
	}
}

func TestOpenTypeFeatureVariationsRejectsNonFiniteCoordinates(t *testing.T) {
	data := make([]byte, 42)
	const variationsOffset = 4
	binary.BigEndian.PutUint16(data[variationsOffset:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+8:], 16)
	conditionSet := variationsOffset + 16
	binary.BigEndian.PutUint16(data[conditionSet:], 1)
	binary.BigEndian.PutUint32(data[conditionSet+2:], 6)
	condition := conditionSet + 6
	binary.BigEndian.PutUint16(data[condition:], 1)
	binary.BigEndian.PutUint16(data[condition+2:], 0)
	binary.BigEndian.PutUint16(data[condition+4:], 0xC000) // -16384 in F2DOT14
	binary.BigEndian.PutUint16(data[condition+6:], 0x4000) // +16384 in F2DOT14
	axes := []FontVariationAxis{{Tag: "wght"}}

	for _, tc := range []struct {
		name string
		coordinate float64
	}{
		{name: "NaN", coordinate: math.NaN()},
		{name: "positive infinity", coordinate: math.Inf(1)},
		{name: "negative infinity", coordinate: math.Inf(-1)},
		{name: "below minus one", coordinate: -1.0001},
		{name: "above plus one", coordinate: 1.0001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := selectOpenTypeFeatureVariations(data, variationsOffset, axes,
				map[string]float64{"wght": tc.coordinate}, 1, "GSUB"); err == nil {
				t.Fatalf("accepted non-finite normalized axis coordinate %v", tc.coordinate)
			}
		})
	}
}

func TestOpenTypeFeatureVariationsRejectsInvalidUnreferencedCoordinates(t *testing.T) {
	data := make([]byte, 42)
	const variationsOffset = 4
	binary.BigEndian.PutUint16(data[variationsOffset:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+8:], 16)
	conditionSet := variationsOffset + 16
	binary.BigEndian.PutUint16(data[conditionSet:], 1)
	binary.BigEndian.PutUint32(data[conditionSet+2:], 6)
	condition := conditionSet + 6
	binary.BigEndian.PutUint16(data[condition:], 1)
	binary.BigEndian.PutUint16(data[condition+2:], 0)
	binary.BigEndian.PutUint16(data[condition+4:], 0xC000)
	binary.BigEndian.PutUint16(data[condition+6:], 0x4000)
	axes := []FontVariationAxis{{Tag: "wght"}, {Tag: "wdth"}}

	for _, tc := range []struct {
		name  string
		coords map[string]float64
	}{
		{name: "unreferenced NaN", coords: map[string]float64{"wght": 0, "wdth": math.NaN()}},
		{name: "unreferenced infinity", coords: map[string]float64{"wght": 0, "wdth": math.Inf(1)}},
		{name: "unreferenced below range", coords: map[string]float64{"wght": 0, "wdth": -1.01}},
		{name: "unreferenced above range", coords: map[string]float64{"wght": 0, "wdth": 1.01}},
		{name: "unknown axis", coords: map[string]float64{"wght": 0, "opsz": 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := selectOpenTypeFeatureVariations(data, variationsOffset, axes, tc.coords, 1, "GPOS"); err == nil {
				t.Fatalf("accepted invalid normalized-coordinate input: %#v", tc.coords)
			}
		})
	}
}

func TestOpenTypeFeatureVariationsRejectsInvalidAxisMetadata(t *testing.T) {
	data := make([]byte, 12)
	binary.BigEndian.PutUint16(data[4:], 1)
	binary.BigEndian.PutUint32(data[8:], 0) // No FeatureVariationRecords.
	axes := []FontVariationAxis{{Tag: "wght"}}
	for _, tc := range []struct {
		name string
		axes []FontVariationAxis
	}{
		{name: "short tag", axes: []FontVariationAxis{{Tag: "wgt"}}},
		{name: "long tag", axes: []FontVariationAxis{{Tag: "weight"}}},
		{name: "non printable tag", axes: []FontVariationAxis{{Tag: "wg\x00t"}}},
		{name: "duplicate tags", axes: []FontVariationAxis{{Tag: "wght"}, {Tag: "wght"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := selectOpenTypeFeatureVariations(data, 4, tc.axes, map[string]float64{"wght": 0}, 0, "GPOS"); err == nil {
				t.Fatalf("accepted invalid axis metadata: %#v", tc.axes)
			}
		})
	}
	if _, err := selectOpenTypeFeatureVariations(data, 4, axes, map[string]float64{"wght": 0}, 0, "GPOS"); err != nil {
		t.Fatalf("rejected valid axis metadata: %v", err)
	}
}

func TestOpenTypeFeatureVariationsRejectInvalidSelectionReferences(t *testing.T) {
	data := make([]byte, 48)
	const variationsOffset = 4
	binary.BigEndian.PutUint16(data[variationsOffset:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+8:], 16)
	conditionSet := variationsOffset + 16
	binary.BigEndian.PutUint16(data[conditionSet:], 1)
	binary.BigEndian.PutUint32(data[conditionSet+2:], 6)
	condition := conditionSet + 6
	binary.BigEndian.PutUint16(data[condition:], 1)
	binary.BigEndian.PutUint16(data[condition+2:], 1) // missing axis 1
	binary.BigEndian.PutUint16(data[condition+4:], 0)
	binary.BigEndian.PutUint16(data[condition+6:], 0)
	_, err := selectOpenTypeFeatureVariations(data, variationsOffset,
		[]FontVariationAxis{{Tag: "wght"}}, map[string]float64{"wght": 0}, 1, "GPOS")
	if err == nil {
		t.Fatal("accepted FeatureVariation condition with out-of-range axis index")
	}

	// A replacement referring beyond FeatureList.count is rejected.
	data = make([]byte, 48)
	binary.BigEndian.PutUint16(data[variationsOffset:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+12:], 16)
	substitution := variationsOffset + 16
	binary.BigEndian.PutUint16(data[substitution:], 1)
	binary.BigEndian.PutUint16(data[substitution+4:], 1)
	binary.BigEndian.PutUint16(data[substitution+6:], 1) // FeatureIndex 1, count is 1
	binary.BigEndian.PutUint32(data[substitution+8:], 12)
	_, err = selectOpenTypeFeatureVariations(data, variationsOffset, nil, nil, 1, "GSUB")
	if err == nil {
		t.Fatal("accepted alternate FeatureIndex outside FeatureList")
	}
}


func TestOpenTypeFeatureVariationsFirstMatchingRecordWins(t *testing.T) {
	data := make([]byte, 64)
	const offset = 4
	binary.BigEndian.PutUint16(data[offset:], 1)
	binary.BigEndian.PutUint32(data[offset+4:], 2)
	// Both records are unconditional. The first substitution must win.
	binary.BigEndian.PutUint32(data[offset+8+4:], 24)
	binary.BigEndian.PutUint32(data[offset+16+4:], 42)
	for i, lookupIndex := range []uint16{2, 3} {
		substitution := offset + 24 + i*18
		binary.BigEndian.PutUint16(data[substitution:], 1)
		binary.BigEndian.PutUint16(data[substitution+4:], 1)
		binary.BigEndian.PutUint16(data[substitution+6:], 0)
		binary.BigEndian.PutUint32(data[substitution+8:], 12)
		feature := substitution + 12
		binary.BigEndian.PutUint16(data[feature+2:], 1)
		binary.BigEndian.PutUint16(data[feature+4:], lookupIndex)
	}
	selected, err := selectOpenTypeFeatureVariations(data, offset, nil, nil, 1, "GSUB")
	if err != nil {
		t.Fatalf("select first matching record: %v", err)
	}
	if got := binary.BigEndian.Uint16(selected[0][4:]); got != 2 {
		t.Fatalf("selected lookup index = %d, want first record's index 2", got)
	}
}


// TestShapedClusterPositioningAdjustments validates the signed positioning
// fields used by GPOS while preserving the existing non-negative horizontal
// advance contract required by line layout.
func TestShapedClusterPositioningAdjustments(t *testing.T) {
	shaped := ShapedText{Clusters: []ShapedCluster{{
		Text: "A", Advance: 8, GlyphID: 1, HasGlyph: true,
		XOffset: -1.25, YOffset: 2.5, YAdvance: -0.75,
	}}}
	if err := ValidateShapedText("A", shaped); err != nil {
		t.Fatalf("rejected finite signed positioning adjustments: %v", err)
	}
	for _, tc := range []struct {
		name string
		edit func(*ShapedCluster)
	}{
		{"NaN x offset", func(c *ShapedCluster) { c.XOffset = math.NaN() }},
		{"infinite y offset", func(c *ShapedCluster) { c.YOffset = math.Inf(1) }},
		{"infinite y advance", func(c *ShapedCluster) { c.YAdvance = math.Inf(-1) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := shaped
			bad.Clusters = append([]ShapedCluster(nil), shaped.Clusters...)
			tc.edit(&bad.Clusters[0])
			if err := ValidateShapedText("A", bad); err == nil {
				t.Fatal("accepted non-finite positioning adjustment")
			}
		})
	}
	if shaped.Clusters[0].Advance < 0 {
		t.Fatal("fixture must retain a non-negative horizontal advance")
	}
}


// TestOpenTypePairPositionFormat1 verifies parsing of scalar pair adjustments.
func TestOpenTypePairPositionFormat1(t *testing.T) {
	data := make([]byte, 38)
	binary.BigEndian.PutUint16(data[0:], 1)  // PairPos format 1
	binary.BigEndian.PutUint16(data[2:], 12) // Coverage
	binary.BigEndian.PutUint16(data[4:], 0x000f)
	binary.BigEndian.PutUint16(data[6:], 0x000f)
	binary.BigEndian.PutUint16(data[8:], 1)  // PairSetCount
	binary.BigEndian.PutUint16(data[10:], 18)
	binary.BigEndian.PutUint16(data[12:], 1) // Coverage format 1
	binary.BigEndian.PutUint16(data[14:], 1)
	binary.BigEndian.PutUint16(data[16:], 3) // first glyph
	binary.BigEndian.PutUint16(data[18:], 1) // PairValueCount
	binary.BigEndian.PutUint16(data[20:], 4) // second glyph
	binary.BigEndian.PutUint16(data[22:], 0xffec) // -20
	binary.BigEndian.PutUint16(data[24:], 30)
	binary.BigEndian.PutUint16(data[26:], 0xffd8) // -40
	binary.BigEndian.PutUint16(data[28:], 50)
	binary.BigEndian.PutUint16(data[30:], 2) // second glyph X placement
	binary.BigEndian.PutUint16(data[32:], 3)
	binary.BigEndian.PutUint16(data[34:], 4)
	binary.BigEndian.PutUint16(data[36:], 5)

	pairs, err := parseOpenTypePairPositionFormat1(data, 10)
	if err != nil {
		t.Fatalf("parse PairPos format 1: %v", err)
	}
	got, ok := pairs[uint32(3)<<16|4]
	if !ok {
		t.Fatal("pair (3,4) missing")
	}
	if got.XPlacement != -20 || got.YPlacement != 30 || got.XAdvance != -40 || got.YAdvance != 50 || got.SecondXPlacement != 2 || got.SecondYPlacement != 3 || got.SecondXAdvance != 4 || got.SecondYAdvance != 5 {
		t.Fatalf("pair adjustment = %+v", got)
	}
	if !got.SecondValueRecordPresent {
		t.Fatal("non-null ValueFormat2 was not retained")
	}

	nullSecond := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(nullSecond[6:], 0)
	nullPairs, err := parseOpenTypePairPositionFormat1(nullSecond, 10)
	if err != nil {
		t.Fatalf("parse PairPos format 1 with null ValueRecord2: %v", err)
	}
	if nullPairs[uint32(3)<<16|4].SecondValueRecordPresent {
		t.Fatal("null ValueRecord2 was marked present")
	}
}

func TestOpenTypePairPositionFormat1RejectsMalformedCoverage(t *testing.T) {
	data := make([]byte, 24)
	binary.BigEndian.PutUint16(data[0:], 1)
	binary.BigEndian.PutUint16(data[2:], 12)
	binary.BigEndian.PutUint16(data[8:], 1)
	binary.BigEndian.PutUint16(data[10:], 18)
	binary.BigEndian.PutUint16(data[12:], 1)
	binary.BigEndian.PutUint16(data[14:], 1)
	binary.BigEndian.PutUint16(data[16:], 10) // out of glyph range
	binary.BigEndian.PutUint16(data[18:], 0)
	if _, err := parseOpenTypePairPositionFormat1(data, 10); err == nil {
		t.Fatal("accepted Coverage glyph outside font glyph range")
	}
}


// TestOpenTypePairPositionFormat2 covers compact class-pair matrix lookup.
func TestOpenTypePairPositionFormat1RejectsSiblingOverlap(t *testing.T) {
	t.Run("coverage crosses into PairSet", func(t *testing.T) {
		data := make([]byte, 20)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 12)
		binary.BigEndian.PutUint16(data[8:], 1)
		binary.BigEndian.PutUint16(data[10:], 16)
		binary.BigEndian.PutUint16(data[12:], 1) // Coverage format 1
		binary.BigEndian.PutUint16(data[14:], 1) // one glyph, but glyph entry crosses sibling
		binary.BigEndian.PutUint16(data[16:], 0) // empty PairSet
		if _, err := parseOpenTypePairPositionFormat1(data, 8); err == nil {
			t.Fatal("accepted Coverage crossing into PairSet")
		}
	})
	t.Run("PairSet crosses into Coverage", func(t *testing.T) {
		data := make([]byte, 24)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 14)
		binary.BigEndian.PutUint16(data[8:], 1)
		binary.BigEndian.PutUint16(data[10:], 12)
		binary.BigEndian.PutUint16(data[12:], 1) // one PairValueRecord
		binary.BigEndian.PutUint16(data[14:], 1) // Coverage format 1 begins here
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 3)
		if _, err := parseOpenTypePairPositionFormat1(data, 8); err == nil {
			t.Fatal("accepted PairSet crossing into Coverage")
		}
	})
	t.Run("duplicate offsets", func(t *testing.T) {
		data := make([]byte, 24)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint16(data[2:], 12)
		binary.BigEndian.PutUint16(data[8:], 1)
		binary.BigEndian.PutUint16(data[10:], 12)
		if _, err := parseOpenTypePairPositionFormat1(data, 8); err == nil {
			t.Fatal("accepted identical Coverage and PairSet offsets")
		}
	})
}


func TestOpenTypeGPOSPairPositionFormat2DeviceReferences(t *testing.T) {
	data := make([]byte, 58)
	binary.BigEndian.PutUint16(data[0:], 2)
	binary.BigEndian.PutUint16(data[2:], 20) // Coverage
	binary.BigEndian.PutUint16(data[4:], 0x0040) // first XAdvanceDevice
	binary.BigEndian.PutUint16(data[6:], 0x0020) // second YPlacementDevice
	binary.BigEndian.PutUint16(data[8:], 26) // ClassDef1
	binary.BigEndian.PutUint16(data[10:], 34) // ClassDef2
	binary.BigEndian.PutUint16(data[12:], 1)
	binary.BigEndian.PutUint16(data[14:], 1)
	binary.BigEndian.PutUint16(data[16:], 42) // first Device offset
	binary.BigEndian.PutUint16(data[18:], 50) // second Device offset
	// Coverage glyph 3.
	binary.BigEndian.PutUint16(data[20:], 1)
	binary.BigEndian.PutUint16(data[22:], 1)
	binary.BigEndian.PutUint16(data[24:], 3)
	// Both ClassDefs use class zero, which is the only matrix cell.
	binary.BigEndian.PutUint16(data[26:], 1)
	binary.BigEndian.PutUint16(data[28:], 3)
	binary.BigEndian.PutUint16(data[30:], 1)
	binary.BigEndian.PutUint16(data[32:], 0)
	binary.BigEndian.PutUint16(data[34:], 1)
	binary.BigEndian.PutUint16(data[36:], 4)
	binary.BigEndian.PutUint16(data[38:], 1)
	binary.BigEndian.PutUint16(data[40:], 0)
	for _, offset := range []int{42, 50} {
		binary.BigEndian.PutUint16(data[offset:], 12)
		binary.BigEndian.PutUint16(data[offset+2:], 12)
		binary.BigEndian.PutUint16(data[offset+4:], 1)
	}
	binary.BigEndian.PutUint16(data[48:], 0x4000)
	binary.BigEndian.PutUint16(data[56:], 0xc000)
	lookup, err := parseOpenTypePairPositionFormat2(data, 8)
	if err != nil { t.Fatalf("parse PairPos format 2 Device references: %v", err) }
	if len(lookup.classMatrix) != 1 { t.Fatalf("class matrix length = %d, want 1", len(lookup.classMatrix)) }
	value := lookup.classMatrix[0]
	if value.Devices[2] == nil || value.Devices[2].Deltas[0] != 1 || value.Devices[5] == nil || value.Devices[5].Deltas[0] != -1 {
		t.Fatalf("PairPos format 2 Device references = %+v, want +1/-1", value.Devices)
	}
	// Verify the class-matrix lookup returns both glyph records with their
	// Device adjustments intact, not merely that parsing retained the refs.
	adjustment, ok := lookup.adjustment(3, 4)
	if !ok {
		t.Fatal("PairPos format 2 class pair (3,4) was not found")
	}
	context := &gposDeviceContext{PPEM: 12}
	first, second := &ShapedCluster{}, &ShapedCluster{}
	if err := applyOpenTypeGPOSValueRecord(first, adjustment, 1, context); err != nil {
		t.Fatalf("apply first PairPos format 2 ValueRecord: %v", err)
	}
	if err := applyOpenTypeGPOSValueRecord(second, secondOpenTypeGPOSValueRecord(adjustment), 1, context); err != nil {
		t.Fatalf("apply second PairPos format 2 ValueRecord: %v", err)
	}
	if first.Advance != 1 || second.YOffset != -1 {
		t.Fatalf("PairPos format 2 Device effects = first advance %v, second y offset %v; want 1 and -1", first.Advance, second.YOffset)
	}
}

func TestOpenTypeGPOSPairValueRecordsAreAtomic(t *testing.T) {
	left := &ShapedCluster{XOffset: 3, YOffset: 4, Advance: 20, YAdvance: 1}
	right := &ShapedCluster{XOffset: math.MaxFloat64, YOffset: -2, Advance: 10, YAdvance: 0}
	beforeLeft, beforeRight := *left, *right
	value := gposPairAdjustment{XAdvance: -1, SecondXPlacement: 1}
	// Scale the second placement to MaxFloat64 so adding it to the finite
	// MaxFloat64 starting offset genuinely overflows (adding 1 would round
	// back to MaxFloat64 and would not exercise the overflow path).
	if err := applyOpenTypeGPOSPairValueRecords(left, right, value, math.MaxFloat64, nil); err == nil {
		t.Fatal("accepted overflowing second PairPos ValueRecord")
	}
	if left.XOffset != beforeLeft.XOffset || left.YOffset != beforeLeft.YOffset || left.Advance != beforeLeft.Advance || left.YAdvance != beforeLeft.YAdvance || right.XOffset != beforeRight.XOffset || right.YOffset != beforeRight.YOffset || right.Advance != beforeRight.Advance || right.YAdvance != beforeRight.YAdvance {
		t.Fatalf("failed PairPos partially mutated clusters: left=%+v right=%+v", *left, *right)
	}
}

func TestOpenTypeGPOSPairMatchFailureDoesNotCommitLookupState(t *testing.T) {
	left := &ShapedCluster{XOffset: 3, Advance: 20}
	right := &ShapedCluster{XOffset: math.MaxFloat64, Advance: 10}
	beforeLeft, beforeRight := *left, *right
	matchedPairs := map[uint64]bool{}
	matchedPairConsumesSecond := map[uint64]bool{}
	consumedGlyphs := map[int]bool{}
	const pairKey uint64 = 0x0000000200000003
	value := gposPairAdjustment{XPlacement: 2, SecondXPlacement: 1, SecondValueRecordPresent: true}
	consumesSecond, err := applyOpenTypeGPOSPairMatch(left, right, value, math.MaxFloat64, nil, pairKey, 3, matchedPairs, matchedPairConsumesSecond, consumedGlyphs)
	if err == nil {
		t.Fatal("accepted overflowing second ValueRecord")
	}
	if consumesSecond {
		t.Fatal("failed PairPos reported second-glyph consumption")
	}
	if matchedPairs[pairKey] || matchedPairConsumesSecond[pairKey] || consumedGlyphs[3] {
		t.Fatalf("failed PairPos committed Lookup state: matched=%v consumes=%v consumed=%v", matchedPairs, matchedPairConsumesSecond, consumedGlyphs)
	}
	if left.XOffset != beforeLeft.XOffset || left.Advance != beforeLeft.Advance || right.XOffset != beforeRight.XOffset || right.Advance != beforeRight.Advance {
		t.Fatalf("failed PairPos mutated clusters: left=%+v right=%+v", *left, *right)
	}
}

func TestOpenTypeGPOSValueRecordRejectsIntermediateOverflow(t *testing.T) {
	cluster := &ShapedCluster{XOffset: 7, YOffset: -3, Advance: 11, YAdvance: 2}
	before := *cluster
	value := gposPairAdjustment{XPlacement: 2}
	if err := applyOpenTypeGPOSValueRecord(cluster, value, math.MaxFloat64, nil); err == nil {
		t.Fatal("accepted overflowing scaled ValueRecord placement")
	}
	if cluster.XOffset != before.XOffset || cluster.YOffset != before.YOffset || cluster.Advance != before.Advance || cluster.YAdvance != before.YAdvance {
		t.Fatalf("failed ValueRecord partially mutated cluster: got %+v, want %+v", *cluster, before)
	}

	cluster = &ShapedCluster{XOffset: math.MaxFloat64, Advance: 1}
	before = *cluster
	value = gposPairAdjustment{XPlacement: 1}
	if err := applyOpenTypeGPOSValueRecord(cluster, value, math.MaxFloat64, nil); err == nil {
		t.Fatal("accepted overflowing ValueRecord accumulation")
	}
	if cluster.XOffset != before.XOffset || cluster.YOffset != before.YOffset || cluster.Advance != before.Advance || cluster.YAdvance != before.YAdvance {
		t.Fatalf("failed ValueRecord accumulation partially mutated cluster: got %+v, want %+v", *cluster, before)
	}
}

func TestOpenTypePairPositionFormat2(t *testing.T) {
	data := make([]byte, 166)
	binary.BigEndian.PutUint16(data[0:], 2)
	binary.BigEndian.PutUint16(data[2:], 80) // Coverage
	binary.BigEndian.PutUint16(data[4:], 0x000f)
	binary.BigEndian.PutUint16(data[6:], 0x000f)
	binary.BigEndian.PutUint16(data[8:], 86) // ClassDef1
	binary.BigEndian.PutUint16(data[10:], 94) // ClassDef2
	binary.BigEndian.PutUint16(data[12:], 2)
	binary.BigEndian.PutUint16(data[14:], 2)
	// Coverage format 1 contains glyph 3.
	binary.BigEndian.PutUint16(data[80:], 1)
	binary.BigEndian.PutUint16(data[82:], 1)
	binary.BigEndian.PutUint16(data[84:], 3)
	// ClassDef1 format 1: glyph 3 belongs to class 1.
	binary.BigEndian.PutUint16(data[86:], 1)
	binary.BigEndian.PutUint16(data[88:], 3)
	binary.BigEndian.PutUint16(data[90:], 1)
	binary.BigEndian.PutUint16(data[92:], 1)
	// ClassDef2 format 1: glyph 4 belongs to class 1.
	binary.BigEndian.PutUint16(data[94:], 1)
	binary.BigEndian.PutUint16(data[96:], 4)
	binary.BigEndian.PutUint16(data[98:], 1)
	binary.BigEndian.PutUint16(data[100:], 1)
	// Four matrix entries, each containing two four-field ValueRecords.
	for i := 0; i < 4; i++ {
		base := 16 + i*16
		binary.BigEndian.PutUint16(data[base:], uint16(i+1))
		binary.BigEndian.PutUint16(data[base+4:], uint16(i+2))
		binary.BigEndian.PutUint16(data[base+8:], uint16(i+3))
	}
	lookup, err := parseOpenTypePairPositionFormat2(data, 8)
	if err != nil {
		t.Fatalf("parse PairPos format 2: %v", err)
	}
	if lookup.class1[3] != 1 || lookup.class2[4] != 1 {
		t.Fatalf("class definitions = (%d, %d), want (1, 1)", lookup.class1[3], lookup.class2[4])
	}
	if len(lookup.classMatrix) != 4 {
		t.Fatalf("class matrix length = %d, want 4", len(lookup.classMatrix))
	}
	if got := lookup.classMatrix[3]; got.XPlacement != 4 || got.XAdvance != 5 || got.SecondXPlacement != 6 {
		t.Fatalf("class matrix entry 3 = %+v, want XPlacement=4 XAdvance=5 SecondXPlacement=6", got)
	} else if !got.SecondValueRecordPresent {
		t.Fatal("non-null class-matrix ValueFormat2 was not retained")
	}

	nullSecond := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(nullSecond[6:], 0)
	nullLookup, err := parseOpenTypePairPositionFormat2(nullSecond, 8)
	if err != nil {
		t.Fatalf("parse PairPos format 2 with null ValueRecord2: %v", err)
	}
	if len(nullLookup.classMatrix) != 4 || nullLookup.classMatrix[3].SecondValueRecordPresent {
		t.Fatalf("null class-matrix ValueRecord2 state = %+v", nullLookup.classMatrix)
	}
	got, ok := lookup.adjustment(3, 4)
	if !ok {
		t.Fatal("covered class pair was not found")
	}
	if got.XPlacement != 4 || got.XAdvance != 5 || got.SecondXPlacement != 6 {
		t.Fatalf("class pair adjustment = %+v", got)
	}
	if _, ok := lookup.adjustment(2, 4); ok {
		t.Fatal("matched first glyph outside Coverage")
	}
}

func TestOpenTypeClassDefinitionRejectsInvalidRanges(t *testing.T) {
	data := []byte{0, 2, 0, 2, 0, 3, 0, 4, 0, 2, 0, 1, 0, 4, 0, 5, 0, 1}
	if _, err := parseOpenTypeClassDefinition(data, 0, 10, 2); err == nil {
		t.Fatal("accepted overlapping ClassDef ranges")
	}
}


// TestOpenTypeSinglePositioningFormats verifies SinglePos formats 1 and 2.
func TestOpenTypeSinglePositioningFormats(t *testing.T) {
	format1 := []byte{
		0, 1, 0, 8, 0, 4, 0xff, 0xf4,
		0, 1, 0, 2, 0, 3, 0, 4,
	}
	values, err := parseOpenTypeSinglePositioning(format1, 8)
	if err != nil {
		t.Fatalf("parse SinglePos format 1: %v", err)
	}
	if len(values) != 2 || values[3].XAdvance != -12 || values[4].XAdvance != -12 {
		t.Fatalf("unexpected SinglePos format 1 values: %+v", values)
	}

	format2 := []byte{
		0, 2, 0, 12, 0, 4, 0, 2,
		0xff, 0xfb, 0xff, 0xf7,
		0, 1, 0, 2, 0, 3, 0, 4,
	}
	values, err = parseOpenTypeSinglePositioning(format2, 8)
	if err != nil {
		t.Fatalf("parse SinglePos format 2: %v", err)
	}
	if len(values) != 2 || values[3].XAdvance != -5 || values[4].XAdvance != -9 {
		t.Fatalf("unexpected SinglePos format 2 values: %+v", values)
	}

	badCount := append([]byte(nil), format2...)
	binary.BigEndian.PutUint16(badCount[6:], 1)
	if _, err := parseOpenTypeSinglePositioning(badCount, 8); err == nil {
		t.Fatal("accepted SinglePos ValueRecord count inconsistent with Coverage")
	}
	if _, err := parseOpenTypeSinglePositioning(format2[:10], 8); err == nil {
		t.Fatal("accepted truncated SinglePos format 2 ValueRecords")
	}
}

// TestSelectedGPOSSinglePositioning verifies selected SinglePos lookup parsing
// and application to the matching shaped glyph only.
func TestSelectedGPOSSinglePositioning(t *testing.T) {
	gpos := make([]byte, 78)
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
	copy(gpos[32:36], "kern")
	binary.BigEndian.PutUint16(gpos[36:], 8)
	binary.BigEndian.PutUint16(gpos[40:], 1)
	binary.BigEndian.PutUint16(gpos[42:], 0)
	binary.BigEndian.PutUint16(gpos[44:], 1)
	binary.BigEndian.PutUint16(gpos[46:], 4)
	binary.BigEndian.PutUint16(gpos[48:], 1) // SinglePos lookup.
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 8)
	binary.BigEndian.PutUint16(gpos[56:], 1) // SinglePos format 1.
	binary.BigEndian.PutUint16(gpos[58:], 8)
	binary.BigEndian.PutUint16(gpos[60:], 4) // XAdvance.
	binary.BigEndian.PutUint16(gpos[62:], 0xfff1) // -15.
	binary.BigEndian.PutUint16(gpos[64:], 1) // Coverage format 1.
	binary.BigEndian.PutUint16(gpos[66:], 1)
	binary.BigEndian.PutUint16(gpos[68:], 3)

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}
	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("select GPOS SinglePos lookup: %v", err)
	}
	if len(lookups) != 1 || lookups[0].single[3].XAdvance != -15 {
		t.Fatalf("unexpected selected SinglePos lookups: %+v", lookups)
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply GPOS SinglePos: %v", err)
	}
	if shaped.Clusters[0].Advance != 85 || shaped.Clusters[1].Advance != 100 {
		t.Fatalf("SinglePos advances = (%v, %v), want (85, 100)", shaped.Clusters[0].Advance, shaped.Clusters[1].Advance)
	}
	oneGlyph := ShapedText{Clusters: []ShapedCluster{{GlyphID: 3, HasGlyph: true, Advance: 100}}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&oneGlyph, 1); err != nil {
		t.Fatalf("apply SinglePos to one-glyph run: %v", err)
	}
	if oneGlyph.Clusters[0].Advance != 85 {
		t.Fatalf("one-glyph SinglePos advance = %v, want 85", oneGlyph.Clusters[0].Advance)
	}
}

// TestOpenTypeClassDefinitionFormat2 verifies ordered class ranges and
// implicit class-zero assignments for glyphs outside explicit ranges.

func TestSelectedGPOSSinglePositioningCoverageFormat2(t *testing.T) {
	gpos := make([]byte, 82)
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
	copy(gpos[32:36], "kern")
	binary.BigEndian.PutUint16(gpos[36:], 8)
	binary.BigEndian.PutUint16(gpos[40:], 1)
	binary.BigEndian.PutUint16(gpos[42:], 0)
	binary.BigEndian.PutUint16(gpos[44:], 1)
	binary.BigEndian.PutUint16(gpos[46:], 4)
	binary.BigEndian.PutUint16(gpos[48:], 1) // SinglePos lookup.
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 8)
	binary.BigEndian.PutUint16(gpos[56:], 1) // SinglePos format 1.
	binary.BigEndian.PutUint16(gpos[58:], 8)
	binary.BigEndian.PutUint16(gpos[60:], 4) // XAdvance.
	binary.BigEndian.PutUint16(gpos[62:], 0xfff1) // -15.
	binary.BigEndian.PutUint16(gpos[64:], 2) // Coverage format 2.
	binary.BigEndian.PutUint16(gpos[66:], 1)
	binary.BigEndian.PutUint16(gpos[68:], 3)
	binary.BigEndian.PutUint16(gpos[70:], 3)
	binary.BigEndian.PutUint16(gpos[72:], 0)

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}
	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("select GPOS SinglePos lookup: %v", err)
	}
	if len(lookups) != 1 || lookups[0].single[3].XAdvance != -15 {
		t.Fatalf("unexpected selected SinglePos lookups: %+v", lookups)
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply GPOS SinglePos: %v", err)
	}
	if shaped.Clusters[0].Advance != 85 || shaped.Clusters[1].Advance != 100 {
		t.Fatalf("SinglePos advances = (%v, %v), want (85, 100)", shaped.Clusters[0].Advance, shaped.Clusters[1].Advance)
	}
	oneGlyph := ShapedText{Clusters: []ShapedCluster{{GlyphID: 3, HasGlyph: true, Advance: 100}}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&oneGlyph, 1); err != nil {
		t.Fatalf("apply SinglePos to one-glyph run: %v", err)
	}
	if oneGlyph.Clusters[0].Advance != 85 {
		t.Fatalf("one-glyph SinglePos advance = %v, want 85", oneGlyph.Clusters[0].Advance)
	}
}

// TestOpenTypeClassDefinitionFormat2 verifies ordered class ranges and
// implicit class-zero assignments for glyphs outside explicit ranges.
func TestOpenTypeClassDefinitionFormat2(t *testing.T) {
	data := []byte{
		0, 2, 0, 2,
		0, 3, 0, 4, 0, 1,
		0, 7, 0, 8, 0, 2,
	}
	classes, err := parseOpenTypeClassDefinition(data, 0, 10, 3)
	if err != nil {
		t.Fatalf("parse ClassDef format 2: %v", err)
	}
	if classes[3] != 1 || classes[4] != 1 || classes[7] != 2 || classes[8] != 2 || classes[5] != 0 {
		t.Fatalf("unexpected ClassDef assignments: %v", classes)
	}
}


func TestOpenTypePairPositionFormat2RejectsSiblingOverlap(t *testing.T) {
	t.Run("rejects duplicate Coverage and ClassDef targets", func(t *testing.T) {
		data := make([]byte, 112)
		binary.BigEndian.PutUint16(data[0:], 2)
		binary.BigEndian.PutUint16(data[2:], 80)
		binary.BigEndian.PutUint16(data[8:], 86)
		binary.BigEndian.PutUint16(data[10:], 86)
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 1)
		if _, err := parseOpenTypePairPositionFormat2(data, 8); err == nil {
			t.Fatal("accepted duplicate ClassDef offsets")
		}
	})

	t.Run("rejects matrix crossing into first side table", func(t *testing.T) {
		data := make([]byte, 112)
		binary.BigEndian.PutUint16(data[0:], 2)
		binary.BigEndian.PutUint16(data[2:], 20)
		binary.BigEndian.PutUint16(data[4:], 1)
		binary.BigEndian.PutUint16(data[8:], 86)
		binary.BigEndian.PutUint16(data[10:], 96)
		binary.BigEndian.PutUint16(data[12:], 2)
		binary.BigEndian.PutUint16(data[14:], 2)
		if _, err := parseOpenTypePairPositionFormat2(data, 8); err == nil {
			t.Fatal("accepted class-pair matrix overlapping Coverage")
		}
	})

	t.Run("bounds Coverage by next ClassDef sibling", func(t *testing.T) {
		data := make([]byte, 112)
		binary.BigEndian.PutUint16(data[0:], 2)
		binary.BigEndian.PutUint16(data[2:], 80)
		binary.BigEndian.PutUint16(data[8:], 84)
		binary.BigEndian.PutUint16(data[10:], 96)
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 1)
		// Coverage format 1 declares one glyph, but only its four-byte
		// header fits before the ClassDef1 sibling starts.
		binary.BigEndian.PutUint16(data[80:], 1)
		binary.BigEndian.PutUint16(data[82:], 1)
		binary.BigEndian.PutUint16(data[84:], 1) // ClassDef1 format 1
		binary.BigEndian.PutUint16(data[86:], 0)
		binary.BigEndian.PutUint16(data[88:], 0)
		binary.BigEndian.PutUint16(data[96:], 1) // ClassDef2 format 1
		if _, err := parseOpenTypePairPositionFormat2(data, 8); err == nil {
			t.Fatal("accepted Coverage records crossing into ClassDef1")
		}
	})
}

func TestOpenTypePairPositionFormat2RejectsTruncatedMatrix(t *testing.T) {
	data := make([]byte, 32)
	binary.BigEndian.PutUint16(data[0:], 2)
	binary.BigEndian.PutUint16(data[2:], 16)
	binary.BigEndian.PutUint16(data[4:], 0x000f)
	binary.BigEndian.PutUint16(data[6:], 0x000f)
	binary.BigEndian.PutUint16(data[8:], 20)
	binary.BigEndian.PutUint16(data[10:], 26)
	binary.BigEndian.PutUint16(data[12:], 2)
	binary.BigEndian.PutUint16(data[14:], 2)
	// Valid empty Coverage format 1.
	binary.BigEndian.PutUint16(data[16:], 1)
	binary.BigEndian.PutUint16(data[18:], 0)
	// Both ClassDefs are empty format 1 tables.
	binary.BigEndian.PutUint16(data[20:], 1)
	binary.BigEndian.PutUint16(data[22:], 0)
	binary.BigEndian.PutUint16(data[24:], 0)
	binary.BigEndian.PutUint16(data[26:], 1)
	binary.BigEndian.PutUint16(data[28:], 0)
	binary.BigEndian.PutUint16(data[30:], 0)
	if _, err := parseOpenTypePairPositionFormat2(data, 10); err == nil {
		t.Fatal("accepted truncated class-pair value matrix")
	}
}


// TestOpenTypeExtensionPositioningSubtable verifies ExtensionPos resolution.
func TestOpenTypeExtensionPositioningSubtable(t *testing.T) {
	lookup := make([]byte, 18)
	binary.BigEndian.PutUint16(lookup[0:], 9) // Extension Positioning lookup
	binary.BigEndian.PutUint16(lookup[2:], 0)
	binary.BigEndian.PutUint16(lookup[4:], 1)
	binary.BigEndian.PutUint16(lookup[6:], 8)
	binary.BigEndian.PutUint16(lookup[8:], 1) // ExtensionPos format 1
	binary.BigEndian.PutUint16(lookup[10:], 2) // PairPos
	binary.BigEndian.PutUint32(lookup[12:], 8)
	binary.BigEndian.PutUint16(lookup[16:], 2) // PairPos format 2 target
	target, err := parseOpenTypeExtensionPositioningSubtable(lookup[8:])
	if err != nil {
		t.Fatalf("resolve ExtensionPos: %v", err)
	}
	if len(target) != 2 || binary.BigEndian.Uint16(target) != 2 {
		t.Fatalf("unexpected extension target: %v", target)
	}
	binary.BigEndian.PutUint16(lookup[10:], 1) // SinglePos.
	binary.BigEndian.PutUint16(lookup[16:], 1) // SinglePos format 1 target.
	target, err = parseOpenTypeExtensionPositioningSubtable(lookup[8:])
	if err != nil {
		t.Fatalf("resolve SinglePos ExtensionPos: %v", err)
	}
	if len(target) != 2 || binary.BigEndian.Uint16(target) != 1 {
		t.Fatalf("unexpected SinglePos extension target: %v", target)
	}
	binary.BigEndian.PutUint16(lookup[10:], 3) // CursivePos.
	binary.BigEndian.PutUint16(lookup[16:], 1) // CursivePos format 1 target.
	target, err = parseOpenTypeExtensionPositioningSubtable(lookup[8:])
	if err != nil { t.Fatalf("resolve CursivePos ExtensionPos: %v", err) }
	if len(target) != 2 || binary.BigEndian.Uint16(target) != 1 { t.Fatalf("unexpected CursivePos extension target: %v", target) }
	binary.BigEndian.PutUint16(lookup[10:], 4) // MarkToBase.
	binary.BigEndian.PutUint16(lookup[16:], 1) // MarkToBase format 1 target.
	target, err = parseOpenTypeExtensionPositioningSubtable(lookup[8:])
	if err != nil { t.Fatalf("resolve MarkToBase ExtensionPos: %v", err) }
	if len(target) != 2 || binary.BigEndian.Uint16(target) != 1 { t.Fatalf("unexpected MarkToBase extension target: %v", target) }
	binary.BigEndian.PutUint16(lookup[10:], 5) // MarkToLigature.
	target, err = parseOpenTypeExtensionPositioningSubtable(lookup[8:])
	if err != nil { t.Fatalf("resolve MarkToLigature ExtensionPos: %v", err) }
	if len(target) != 2 || binary.BigEndian.Uint16(target) != 1 { t.Fatalf("unexpected MarkToLigature extension target: %v", target) }
	binary.BigEndian.PutUint16(lookup[10:], 6) // MarkToMark.
	target, err = parseOpenTypeExtensionPositioningSubtable(lookup[8:])
	if err != nil { t.Fatalf("resolve MarkToMark ExtensionPos: %v", err) }
	if len(target) != 2 || binary.BigEndian.Uint16(target) != 1 { t.Fatalf("unexpected MarkToMark extension target: %v", target) }
	for _, lookupType := range []uint16{7, 8} {
		binary.BigEndian.PutUint16(lookup[10:], lookupType)
		target, err = parseOpenTypeExtensionPositioningSubtable(lookup[8:])
		if err != nil { t.Fatalf("resolve contextual ExtensionPos type %d: %v", lookupType, err) }
		if len(target) != 2 || binary.BigEndian.Uint16(target) != 1 { t.Fatalf("unexpected contextual extension target for type %d: %v", lookupType, target) }
	}
}

func TestOpenTypeExtensionPositioningSubtableRejectsInvalidTarget(t *testing.T) {
	lookup := make([]byte, 16)
	binary.BigEndian.PutUint16(lookup[8:], 1)
	binary.BigEndian.PutUint16(lookup[10:], 2)
	binary.BigEndian.PutUint32(lookup[12:], 0xffffffff)
	if _, err := parseOpenTypeExtensionPositioningSubtable(lookup[8:]); err == nil {
		t.Fatal("accepted out-of-bounds ExtensionPos target")
	}

	// A target at the next sibling boundary is outside this subtable.
	sibling := make([]byte, 8)
	binary.BigEndian.PutUint16(sibling[0:], 1)
	binary.BigEndian.PutUint16(sibling[2:], 2)
	binary.BigEndian.PutUint32(sibling[4:], 8)
	if _, err := parseOpenTypeExtensionPositioningSubtable(sibling); err == nil {
		t.Fatal("accepted ExtensionPos target beyond its bounded subtable")
	}

	for _, targetOffset := range []uint32{0, 7, 8} {
		binary.BigEndian.PutUint16(lookup[8:], 1)
		binary.BigEndian.PutUint16(lookup[10:], 2)
		binary.BigEndian.PutUint32(lookup[12:], targetOffset)
		if _, err := parseOpenTypeExtensionPositioningSubtable(lookup[8:]); err == nil {
			t.Errorf("accepted invalid ExtensionPos target offset %d", targetOffset)
		}
	}

	binary.BigEndian.PutUint32(lookup[12:], 8)
	for _, extensionFormat := range []uint16{0, 2, 0xffff} {
		binary.BigEndian.PutUint16(lookup[8:], extensionFormat)
		if _, err := parseOpenTypeExtensionPositioningSubtable(lookup[8:]); err == nil {
			t.Errorf("accepted unsupported ExtensionPos format %d", extensionFormat)
		}
	}

	binary.BigEndian.PutUint16(lookup[8:], 1)
	for _, lookupType := range []uint16{0, 9, 0xffff} {
		binary.BigEndian.PutUint16(lookup[10:], lookupType)
		if _, err := parseOpenTypeExtensionPositioningSubtable(lookup[8:]); err == nil {
			t.Errorf("accepted unsupported extension lookup type %d", lookupType)
		}
	}
}

// TestSelectedGPOSExtensionPairPositioning exercises the complete layout
// selection path from DFLT/kern through ExtensionPos to a PairPos format 1
// subtable, using a minimal in-memory font container.
func TestSelectedGPOSExtensionPairPositioning(t *testing.T) {
	gpos := make([]byte, 88)
	// GPOS 1.0 header: ScriptList, FeatureList, LookupList.
	binary.BigEndian.PutUint16(gpos[0:], 1)
	binary.BigEndian.PutUint16(gpos[2:], 0)
	binary.BigEndian.PutUint16(gpos[4:], 10)
	binary.BigEndian.PutUint16(gpos[6:], 30)
	binary.BigEndian.PutUint16(gpos[8:], 44)

	// ScriptList: DFLT -> Script -> default LangSys -> feature 0.
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[20:], 0)
	binary.BigEndian.PutUint16(gpos[22:], 0)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 1)
	binary.BigEndian.PutUint16(gpos[28:], 0)

	// FeatureList: kern -> lookup 0.
	binary.BigEndian.PutUint16(gpos[30:], 1)
	copy(gpos[32:36], "kern")
	binary.BigEndian.PutUint16(gpos[36:], 8)
	binary.BigEndian.PutUint16(gpos[38:], 0)
	binary.BigEndian.PutUint16(gpos[40:], 1)
	binary.BigEndian.PutUint16(gpos[42:], 0)

	// LookupList: Extension Positioning lookup with one ExtensionPos.
	binary.BigEndian.PutUint16(gpos[44:], 1)
	binary.BigEndian.PutUint16(gpos[46:], 4)
	binary.BigEndian.PutUint16(gpos[48:], 9)
	binary.BigEndian.PutUint16(gpos[50:], 0)
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 8)
	binary.BigEndian.PutUint16(gpos[56:], 1) // ExtensionPos format 1.
	binary.BigEndian.PutUint16(gpos[58:], 2) // Wrapped PairPos lookup.
	binary.BigEndian.PutUint32(gpos[60:], 8)

	// PairPos format 1 at byte 64: glyph pair (3,4), XAdvance = -20.
	binary.BigEndian.PutUint16(gpos[64:], 1)
	binary.BigEndian.PutUint16(gpos[66:], 18) // Coverage.
	binary.BigEndian.PutUint16(gpos[68:], 4)  // ValueFormat1: XAdvance.
	binary.BigEndian.PutUint16(gpos[70:], 0)
	binary.BigEndian.PutUint16(gpos[72:], 1)
	binary.BigEndian.PutUint16(gpos[74:], 12) // PairSet.
	binary.BigEndian.PutUint16(gpos[76:], 1)
	binary.BigEndian.PutUint16(gpos[78:], 4)
	binary.BigEndian.PutUint16(gpos[80:], 0xffec) // -20.
	binary.BigEndian.PutUint16(gpos[82:], 1)      // Coverage format 1.
	binary.BigEndian.PutUint16(gpos[84:], 1)
	binary.BigEndian.PutUint16(gpos[86:], 3)

	// Minimal metrics tables required by parseSelectedGPOSPairLookups.
	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}
	featureIndices, err := selectOpenTypePositioningFeatures(gpos, 10, 30)
	if err != nil {
		t.Fatalf("select GPOS positioning features: %v", err)
	}
	if len(featureIndices) != 1 || featureIndices[0] != 0 {
		t.Fatalf("selected GPOS feature indices = %v, want [0]", featureIndices)
	}
	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("select GPOS pair lookups: %v", err)
	}
	if len(lookups) != 1 {
		t.Fatalf("selected lookup count = %d, want 1", len(lookups))
	}
	adjustment, ok := lookups[0].adjustment(3, 4)
	if !ok {
		t.Fatal("selected extension lookup did not expose pair (3,4)")
	}
	if adjustment.XAdvance != -20 {
		t.Fatalf("selected pair XAdvance = %d, want -20", adjustment.XAdvance)
	}
	if _, ok := lookups[0].adjustment(3, 5); ok {
		t.Fatal("selected extension lookup matched an unrelated second glyph")
	}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply selected GPOS positioning: %v", err)
	}
	if shaped.Clusters[0].Advance != 80 || shaped.Clusters[1].Advance != 100 {
		t.Fatalf("shaped advances = (%v, %v), want (80, 100)", shaped.Clusters[0].Advance, shaped.Clusters[1].Advance)
	}
}

func TestOpenTypeMarkToBasePositioning(t *testing.T) {
	data := make([]byte, 64)
	binary.BigEndian.PutUint16(data[0:], 1)  // MarkToBase format 1.
	binary.BigEndian.PutUint16(data[2:], 12) // MarkCoverage.
	binary.BigEndian.PutUint16(data[4:], 20) // BaseCoverage.
	binary.BigEndian.PutUint16(data[6:], 1)  // ClassCount.
	binary.BigEndian.PutUint16(data[8:], 28) // MarkArray.
	binary.BigEndian.PutUint16(data[10:], 44) // BaseArray.
	// MarkCoverage contains glyph 2.
	binary.BigEndian.PutUint16(data[12:], 1)
	binary.BigEndian.PutUint16(data[14:], 1)
	binary.BigEndian.PutUint16(data[16:], 2)
	// BaseCoverage contains glyph 1.
	binary.BigEndian.PutUint16(data[20:], 1)
	binary.BigEndian.PutUint16(data[22:], 1)
	binary.BigEndian.PutUint16(data[24:], 1)
	// MarkArray: one class-0 record, anchor at MarkArray + 6.
	binary.BigEndian.PutUint16(data[28:], 1)
	binary.BigEndian.PutUint16(data[30:], 0)
	binary.BigEndian.PutUint16(data[32:], 6)
	binary.BigEndian.PutUint16(data[34:], 1) // Anchor format 1.
	binary.BigEndian.PutUint16(data[36:], 3)
	binary.BigEndian.PutUint16(data[38:], 4)
	// BaseArray: one base, one class anchor at BaseArray + 4. Leave
	// trailing space so the bounded array and anchor are not end-clipped.
	binary.BigEndian.PutUint16(data[44:], 1)
	binary.BigEndian.PutUint16(data[46:], 4)
	binary.BigEndian.PutUint16(data[48:], 1)
	binary.BigEndian.PutUint16(data[50:], 10)
	binary.BigEndian.PutUint16(data[52:], 20)

	anchor2 := []byte{0, 0, 2, 0, 5, 0, 6, 0, 9}
	parsedAnchor, err := parseOpenTypeAnchor(anchor2, 1)
	if err != nil || parsedAnchor.X != 5 || parsedAnchor.Y != 6 {
		t.Fatalf("parse Anchor format 2: anchor=%+v err=%v", parsedAnchor, err)
	}
	anchor3 := []byte{0, 0, 3, 0, 7, 0, 8, 0, 0, 0, 0}
	parsedAnchor, err = parseOpenTypeAnchor(anchor3, 1)
	if err != nil || parsedAnchor.X != 7 || parsedAnchor.Y != 8 {
		t.Fatalf("parse Anchor format 3: anchor=%+v err=%v", parsedAnchor, err)
	}

	// A bounded anchor slice begins at byte zero, but zero is also the
	// sentinel for a missing offset in the offset-based parser. The bounded
	// parser must therefore parse the first byte as the Anchor format.
	boundedAnchor, err := parseOpenTypeAnchorData([]byte{0, 1, 0, 10, 0, 20})
	if err != nil || boundedAnchor == nil || boundedAnchor.X != 10 || boundedAnchor.Y != 20 {
		t.Fatalf("parse bounded Anchor at slice start: anchor=%+v err=%v", boundedAnchor, err)
	}


	// Anchor format 3 contains two independently offset Device tables. Keep
	// their nested extents bounded by the next Device sibling and the Anchor.
	anchorWithDevices := []byte{
		0, 3, 0, 7, 0, 8, 0, 10, 0, 16,
		0, 1, 0, 2, 0x80, 0, // X Device: VariationIndex (outer=1, inner=2).
		0, 3, 0, 4, 0x80, 0, // Y Device: VariationIndex (outer=3, inner=4).
	}
	deviceAnchor, err := parseOpenTypeAnchorData(anchorWithDevices)
	if err != nil || deviceAnchor.XDevice == nil || deviceAnchor.YDevice == nil ||
		!deviceAnchor.XDevice.VariationIndex || !deviceAnchor.YDevice.VariationIndex ||
		deviceAnchor.XDevice.OuterIndex != 1 || deviceAnchor.XDevice.InnerIndex != 2 ||
		deviceAnchor.YDevice.OuterIndex != 3 || deviceAnchor.YDevice.InnerIndex != 4 {
		t.Fatalf("parse Anchor format 3 Device siblings: anchor=%+v err=%v", deviceAnchor, err)
	}
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{
			name: "Device offset overlaps Anchor header",
			data: []byte{0, 3, 0, 7, 0, 8, 0, 8, 0, 0},
		},
		{
			name: "X Device overlaps next Y Device sibling",
			data: []byte{0, 3, 0, 7, 0, 8, 0, 10, 0, 12, 0, 1, 0, 2, 0x80, 0, 0, 3, 0, 4, 0x80, 0},
		},
		{
			name: "truncated terminal Device table",
			data: []byte{0, 3, 0, 7, 0, 8, 0, 10, 0, 0, 0, 1, 0, 2, 0x80},
		},
		{
			name: "truncated packed delta payload",
			data: []byte{0, 3, 0, 7, 0, 8, 0, 10, 0, 0, 0, 1, 0, 1, 0, 1},
		},
	} {
		t.Run("reject Anchor format 3 "+tc.name, func(t *testing.T) {
			if _, err := parseOpenTypeAnchorData(tc.data); err == nil {
				t.Fatalf("accepted malformed Anchor format 3: %s", tc.name)
			}
		})
	}

	lookup, err := parseOpenTypeMarkToBasePositioning(data, 8)
	if err != nil { t.Fatalf("parse MarkToBase: %v", err) }
	shaped := ShapedText{Clusters: []ShapedCluster{
		{Text:"A", GlyphID:1, HasGlyph:true, Advance:8},
		{Text:"\u0301", GlyphID:2, HasGlyph:true, Advance:5},
	}}
	if err := applyOpenTypeMarkToBase(&shaped, lookup, 1); err != nil { t.Fatalf("apply MarkToBase: %v", err) }
	mark := shaped.Clusters[1]
	if mark.XOffset != -1 || mark.YOffset != 16 || mark.Advance != 5 {
		t.Fatalf("unexpected mark positioning: %+v", mark)
	}

	badClass := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badClass[30:], 1)
	if _, err := parseOpenTypeMarkToBasePositioning(badClass, 8); err == nil {
		t.Fatal("accepted MarkRecord class outside ClassCount")
	}
	badCount := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badCount[28:], 2)
	if _, err := parseOpenTypeMarkToBasePositioning(badCount, 8); err == nil {
		t.Fatal("accepted MarkArray count inconsistent with MarkCoverage")
	}
	badCoverageSibling := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badCoverageSibling[4:], 16) // BaseCoverage truncates MarkCoverage.
	if _, err := parseOpenTypeMarkToBasePositioning(badCoverageSibling, 8); err == nil {
		t.Fatal("accepted MarkCoverage crossing into BaseCoverage")
	}
	badMarkAnchorSibling := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badMarkAnchorSibling[32:], 8) // Anchor has only four bytes before BaseArray.
	if _, err := parseOpenTypeMarkToBasePositioning(badMarkAnchorSibling, 8); err == nil {
		t.Fatal("accepted MarkAnchor crossing into BaseArray")
	}
	badBaseAnchorEnd := append([]byte(nil), data...)
	// BaseArray starts at byte 44. Its sole BaseRecord offset is at byte 46
	// and is relative to BaseArray, so 16 points to byte 60. Truncate the
	// containing table at byte 62 to leave only two bytes for the Anchor
	// header, making this boundary regression independent of trailing padding.
	binary.BigEndian.PutUint16(badBaseAnchorEnd[46:], 16)
	badBaseAnchorEnd = badBaseAnchorEnd[:62]
	if got := int(binary.BigEndian.Uint16(badBaseAnchorEnd[46:48])); got != 16 {
		t.Fatalf("BaseArray anchor offset fixture = %d, want 16", got)
	}
	if _, err := parseOpenTypeMarkToBasePositioning(badBaseAnchorEnd, 8); err == nil {
		t.Fatal("accepted truncated BaseAnchor at BaseArray boundary")
	}
}

func TestSelectedGPOSMarkToBasePositioning(t *testing.T) {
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
	binary.BigEndian.PutUint16(gpos[48:], 4) // MarkToBase lookup.
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 8)
	// MarkToBase subtable begins at 56. All offsets below are subtable-relative.
	binary.BigEndian.PutUint16(gpos[56:], 1)
	binary.BigEndian.PutUint16(gpos[58:], 12)
	binary.BigEndian.PutUint16(gpos[60:], 20)
	binary.BigEndian.PutUint16(gpos[62:], 1)
	binary.BigEndian.PutUint16(gpos[64:], 28)
	binary.BigEndian.PutUint16(gpos[66:], 40)
	binary.BigEndian.PutUint16(gpos[68:], 1) // MarkCoverage.
	binary.BigEndian.PutUint16(gpos[70:], 1)
	binary.BigEndian.PutUint16(gpos[72:], 2)
	binary.BigEndian.PutUint16(gpos[76:], 1) // BaseCoverage.
	binary.BigEndian.PutUint16(gpos[78:], 1)
	binary.BigEndian.PutUint16(gpos[80:], 1)
	binary.BigEndian.PutUint16(gpos[84:], 1) // MarkArray.
	binary.BigEndian.PutUint16(gpos[86:], 0)
	binary.BigEndian.PutUint16(gpos[88:], 6)
	binary.BigEndian.PutUint16(gpos[90:], 1) // MarkAnchor.
	binary.BigEndian.PutUint16(gpos[92:], 3)
	binary.BigEndian.PutUint16(gpos[94:], 4)
	binary.BigEndian.PutUint16(gpos[96:], 1) // BaseArray.
	binary.BigEndian.PutUint16(gpos[98:], 4)
	binary.BigEndian.PutUint16(gpos[100:], 1) // BaseAnchor.
	binary.BigEndian.PutUint16(gpos[102:], 10)
	binary.BigEndian.PutUint16(gpos[104:], 20)

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}
	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil { t.Fatalf("select mark feature: %v", err) }
	if len(lookups) != 1 || lookups[0].markBase == nil {
		t.Fatalf("selected mark lookups = %+v, want one MarkToBase lookup", lookups)
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{Text:"base", GlyphID:1, HasGlyph:true, Advance:8},
		{Text:"mark-a", GlyphID:2, HasGlyph:true, Advance:5},
		{Text:"mark-b", GlyphID:2, HasGlyph:true, Advance:5},
	}}
	if err := (SFNTShaper{Font:font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply selected MarkToBase: %v", err)
	}
	if shaped.Clusters[1].XOffset != -1 || shaped.Clusters[2].XOffset != -6 ||
		shaped.Clusters[1].YOffset != 16 || shaped.Clusters[2].YOffset != 16 {
		t.Fatalf("unexpected stacked mark offsets: %+v", shaped.Clusters)
	}
	if shaped.Clusters[0].Advance != 8 || shaped.Clusters[1].Advance != 5 || shaped.Clusters[2].Advance != 5 {
		t.Fatalf("MarkToBase changed advances: %+v", shaped.Clusters)
	}
}


func TestSelectedGPOSMarkToBaseCoverageFormat2(t *testing.T) {
	gpos := make([]byte, 114)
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
	binary.BigEndian.PutUint16(gpos[48:], 4) // MarkToBase lookup.
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 8)
	// MarkToBase subtable begins at 56. All offsets below are subtable-relative.
	binary.BigEndian.PutUint16(gpos[56:], 1)
	binary.BigEndian.PutUint16(gpos[58:], 12)
	binary.BigEndian.PutUint16(gpos[60:], 22)
	binary.BigEndian.PutUint16(gpos[62:], 1)
	binary.BigEndian.PutUint16(gpos[64:], 32)
	binary.BigEndian.PutUint16(gpos[66:], 44)
	// Both coverages use format 2 with one-glyph ranges and CoverageIndex 0.
	binary.BigEndian.PutUint16(gpos[68:], 2) // MarkCoverage.
	binary.BigEndian.PutUint16(gpos[70:], 1)
	binary.BigEndian.PutUint16(gpos[72:], 2)
	binary.BigEndian.PutUint16(gpos[74:], 2)
	binary.BigEndian.PutUint16(gpos[76:], 0)
	binary.BigEndian.PutUint16(gpos[78:], 2) // BaseCoverage.
	binary.BigEndian.PutUint16(gpos[80:], 1)
	binary.BigEndian.PutUint16(gpos[82:], 1)
	binary.BigEndian.PutUint16(gpos[84:], 1)
	binary.BigEndian.PutUint16(gpos[86:], 0)
	binary.BigEndian.PutUint16(gpos[88:], 1) // MarkArray.
	binary.BigEndian.PutUint16(gpos[90:], 0)
	binary.BigEndian.PutUint16(gpos[92:], 6)
	binary.BigEndian.PutUint16(gpos[94:], 1) // MarkAnchor.
	binary.BigEndian.PutUint16(gpos[96:], 3)
	binary.BigEndian.PutUint16(gpos[98:], 4)
	binary.BigEndian.PutUint16(gpos[100:], 1) // BaseArray.
	binary.BigEndian.PutUint16(gpos[102:], 4)
	binary.BigEndian.PutUint16(gpos[104:], 1) // BaseAnchor.
	binary.BigEndian.PutUint16(gpos[106:], 10)
	binary.BigEndian.PutUint16(gpos[108:], 20)
}

func TestOpenTypeMarkToLigaturePositioning(t *testing.T) {
	data := make([]byte, 62)
	binary.BigEndian.PutUint16(data[0:], 1) // MarkToLigature format 1.
	binary.BigEndian.PutUint16(data[2:], 12)
	binary.BigEndian.PutUint16(data[4:], 20)
	binary.BigEndian.PutUint16(data[6:], 1)
	binary.BigEndian.PutUint16(data[8:], 28)
	binary.BigEndian.PutUint16(data[10:], 40)
	// MarkCoverage: glyph 3.
	binary.BigEndian.PutUint16(data[12:], 1)
	binary.BigEndian.PutUint16(data[14:], 1)
	binary.BigEndian.PutUint16(data[16:], 3)
	// LigatureCoverage: glyph 7.
	binary.BigEndian.PutUint16(data[20:], 1)
	binary.BigEndian.PutUint16(data[22:], 1)
	binary.BigEndian.PutUint16(data[24:], 7)
	// MarkArray with one class-0 record and anchor at +6.
	binary.BigEndian.PutUint16(data[28:], 1)
	binary.BigEndian.PutUint16(data[30:], 0)
	binary.BigEndian.PutUint16(data[32:], 6)
	binary.BigEndian.PutUint16(data[34:], 1)
	binary.BigEndian.PutUint16(data[36:], 3)
	binary.BigEndian.PutUint16(data[38:], 4)
	// LigatureArray points to one LigatureAttach at +4.
	binary.BigEndian.PutUint16(data[40:], 1)
	binary.BigEndian.PutUint16(data[42:], 4)
	// Two components, one class each; anchors at +6 and +12.
	binary.BigEndian.PutUint16(data[44:], 2)
	binary.BigEndian.PutUint16(data[46:], 6)
	binary.BigEndian.PutUint16(data[48:], 12)
	binary.BigEndian.PutUint16(data[50:], 1)
	binary.BigEndian.PutUint16(data[52:], 10)
	binary.BigEndian.PutUint16(data[54:], 20)
	binary.BigEndian.PutUint16(data[56:], 1)
	binary.BigEndian.PutUint16(data[58:], 30)
	binary.BigEndian.PutUint16(data[60:], 40)

	lookup, err := parseOpenTypeMarkToLigaturePositioning(data, 10)
	if err != nil { t.Fatalf("parse MarkToLigature: %v", err) }
	attach, ok := lookup.ligatures[7]
	if !ok || len(attach.Components) != 2 || attach.Components[0][0].X != 10 || attach.Components[1][0].X != 30 {
		t.Fatalf("unexpected component anchors: %+v", attach)
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{Text:"fi", GlyphID:7, HasGlyph:true, Advance:12, LigatureComponents:[]string{"f","i"}},
		{Text:"acute", GlyphID:3, HasGlyph:true, Advance:4},
	}}
	if err := applyOpenTypeMarkToLigature(&shaped, lookup, 1); err != nil { t.Fatalf("apply MarkToLigature: %v", err) }
	if shaped.Clusters[1].XOffset != 15 || shaped.Clusters[1].YOffset != 36 || shaped.Clusters[1].Advance != 4 {
		t.Fatalf("unexpected final-component mark placement: %+v", shaped.Clusters[1])
	}
	// Missing component metadata must not guess an attachment component.
	shaped.Clusters[0].LigatureComponents = nil
	shaped.Clusters[1].XOffset, shaped.Clusters[1].YOffset = 0, 0
	if err := applyOpenTypeMarkToLigature(&shaped, lookup, 1); err != nil { t.Fatalf("apply without component metadata: %v", err) }
	if shaped.Clusters[1].XOffset != 0 || shaped.Clusters[1].YOffset != 0 {
		t.Fatalf("attached mark without component metadata: %+v", shaped.Clusters[1])
	}
	badCount := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badCount[44:], 0)
	if _, err := parseOpenTypeMarkToLigaturePositioning(badCount, 10); err == nil {
		t.Fatal("accepted zero LigatureAttach component count")
	}
	badOffset := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badOffset[46:], 0xffff)
	if _, err := parseOpenTypeMarkToLigaturePositioning(badOffset, 10); err == nil {
		t.Fatal("accepted out-of-bounds LigatureAttach anchor")
	}
	badHeaderOffset := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badHeaderOffset[46:], 4)
	if _, err := parseOpenTypeMarkToLigaturePositioning(badHeaderOffset, 10); err == nil {
		t.Fatal("accepted LigatureAttach anchor overlapping component records")
	}
	truncatedLastComponentAnchor := append([]byte(nil), data[:60]...)
	if _, err := parseOpenTypeMarkToLigaturePositioning(truncatedLastComponentAnchor, 10); err == nil {
		t.Fatal("accepted truncated final LigatureAttach anchor at array boundary")
	}
	for _, tc := range []struct {
		name string
		offset int
		value uint16
	}{
		{"Coverage crosses into next sibling", 4, 16},
		{"duplicate top-level sibling", 4, 12},
		{"MarkAnchor crosses into LigatureArray", 32, 8},
		{"component Anchor crosses into next Anchor", 46, 10},
	} {
		t.Run("reject "+tc.name, func(t *testing.T) {
			malformed := append([]byte(nil), data...)
			binary.BigEndian.PutUint16(malformed[tc.offset:], tc.value)
			if _, err := parseOpenTypeMarkToLigaturePositioning(malformed, 10); err == nil {
				t.Fatalf("accepted malformed MarkToLigature data: %s", tc.name)
			}
		})
	}
}

func TestSelectedGPOSMarkToLigaturePositioning(t *testing.T) {
	// A complete DFLT -> mark Feature -> Lookup Type 5 -> MarkToLigature
	// fixture. The ligature cluster already carries GSUB source-component
	// metadata, matching the shaping pipeline's GSUB-before-GPOS ordering.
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
	binary.BigEndian.PutUint16(gpos[28:], 0)
	binary.BigEndian.PutUint16(gpos[30:], 1)
	copy(gpos[32:36], "mark")
	binary.BigEndian.PutUint16(gpos[36:], 8)
	binary.BigEndian.PutUint16(gpos[40:], 1)
	binary.BigEndian.PutUint16(gpos[42:], 0)
	binary.BigEndian.PutUint16(gpos[44:], 1)
	binary.BigEndian.PutUint16(gpos[46:], 4)
	binary.BigEndian.PutUint16(gpos[48:], 5) // MarkToLigature lookup.
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 8)
	// MarkToLigature subtable starts at 56.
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
	binary.BigEndian.PutUint16(sub[24:], 7)
	binary.BigEndian.PutUint16(sub[28:], 1)
	binary.BigEndian.PutUint16(sub[30:], 0)
	binary.BigEndian.PutUint16(sub[32:], 6)
	binary.BigEndian.PutUint16(sub[34:], 1)
	binary.BigEndian.PutUint16(sub[36:], 3)
	binary.BigEndian.PutUint16(sub[38:], 4)
	binary.BigEndian.PutUint16(sub[40:], 1)
	binary.BigEndian.PutUint16(sub[42:], 4)
	binary.BigEndian.PutUint16(sub[44:], 2)
	binary.BigEndian.PutUint16(sub[46:], 6)
	binary.BigEndian.PutUint16(sub[48:], 12)
	binary.BigEndian.PutUint16(sub[50:], 1)
	binary.BigEndian.PutUint16(sub[52:], 10)
	binary.BigEndian.PutUint16(sub[54:], 20)
	binary.BigEndian.PutUint16(sub[56:], 1)
	binary.BigEndian.PutUint16(sub[58:], 30)
	binary.BigEndian.PutUint16(sub[60:], 40)

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 10)
	font := &FontContainer{data:fontData,tables:map[string]FontTable{
		"GPOS":{Offset:0,Length:uint32(len(gpos))},
		"head":{Offset:headOffset,Length:20},
		"hhea":{Offset:hheaOffset,Length:10},
		"maxp":{Offset:maxpOffset,Length:6},
	}}
	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil { t.Fatalf("select MarkToLigature feature: %v", err) }
	if len(lookups) != 1 || lookups[0].markLigature == nil {
		t.Fatalf("selected lookups = %+v, want one MarkToLigature lookup", lookups)
	}
	shaped := ShapedText{Clusters:[]ShapedCluster{
		{Text:"fi",GlyphID:7,HasGlyph:true,Advance:12,LigatureComponents:[]string{"f","i"}},
		{Text:"acute",GlyphID:3,HasGlyph:true,Advance:4},
	}}
	if err := (SFNTShaper{Font:font}).applyGPOSPairAdjustments(&shaped,1); err != nil {
		t.Fatalf("apply selected MarkToLigature feature: %v",err)
	}
	if shaped.Clusters[1].XOffset != 15 || shaped.Clusters[1].YOffset != 36 || shaped.Clusters[1].Advance != 4 {
		t.Fatalf("unexpected selected-feature offsets or advance: %+v",shaped.Clusters[1])
	}
}


func TestSelectedGPOSMarkToLigatureCoverageFormat2(t *testing.T) {
	// A complete DFLT -> mark Feature -> Lookup Type 5 -> MarkToLigature
	// fixture. The ligature cluster already carries GSUB source-component
	// metadata, matching the shaping pipeline's GSUB-before-GPOS ordering.
	gpos := make([]byte, 122)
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
	binary.BigEndian.PutUint16(gpos[48:], 5) // MarkToLigature lookup.
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 8)
	// MarkToLigature subtable starts at 56.
	sub := gpos[56:]
	binary.BigEndian.PutUint16(sub[0:], 1)
	binary.BigEndian.PutUint16(sub[2:], 12)
	binary.BigEndian.PutUint16(sub[4:], 22)
	binary.BigEndian.PutUint16(sub[6:], 1)
	binary.BigEndian.PutUint16(sub[8:], 32)
	binary.BigEndian.PutUint16(sub[10:], 44)
	// MarkCoverage and LigatureCoverage both use format 2.
	binary.BigEndian.PutUint16(sub[12:], 2)
	binary.BigEndian.PutUint16(sub[14:], 1)
	binary.BigEndian.PutUint16(sub[16:], 3)
	binary.BigEndian.PutUint16(sub[18:], 3)
	binary.BigEndian.PutUint16(sub[20:], 0)
	binary.BigEndian.PutUint16(sub[22:], 2)
	binary.BigEndian.PutUint16(sub[24:], 1)
	binary.BigEndian.PutUint16(sub[26:], 7)
	binary.BigEndian.PutUint16(sub[28:], 7)
	binary.BigEndian.PutUint16(sub[30:], 0)
	// MarkArray and LigatureArray follow the expanded Coverage tables.
	binary.BigEndian.PutUint16(sub[32:], 1)
	binary.BigEndian.PutUint16(sub[34:], 0)
	binary.BigEndian.PutUint16(sub[36:], 6)
	binary.BigEndian.PutUint16(sub[38:], 1)
	binary.BigEndian.PutUint16(sub[40:], 3)
	binary.BigEndian.PutUint16(sub[42:], 4)
	binary.BigEndian.PutUint16(sub[44:], 1)
	binary.BigEndian.PutUint16(sub[46:], 4)
	binary.BigEndian.PutUint16(sub[48:], 2)
	binary.BigEndian.PutUint16(sub[50:], 6)
	binary.BigEndian.PutUint16(sub[52:], 12)
	binary.BigEndian.PutUint16(sub[54:], 1)
	binary.BigEndian.PutUint16(sub[56:], 10)
	binary.BigEndian.PutUint16(sub[58:], 20)
	binary.BigEndian.PutUint16(sub[60:], 1)
	binary.BigEndian.PutUint16(sub[62:], 30)
	binary.BigEndian.PutUint16(sub[64:], 40)

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 10)
	font := &FontContainer{data:fontData,tables:map[string]FontTable{
		"GPOS":{Offset:0,Length:uint32(len(gpos))},
		"head":{Offset:headOffset,Length:20},
		"hhea":{Offset:hheaOffset,Length:10},
		"maxp":{Offset:maxpOffset,Length:6},
	}}
	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil { t.Fatalf("select MarkToLigature feature: %v", err) }
	if len(lookups) != 1 || lookups[0].markLigature == nil {
		t.Fatalf("selected lookups = %+v, want one MarkToLigature lookup", lookups)
	}
	shaped := ShapedText{Clusters:[]ShapedCluster{
		{Text:"fi",GlyphID:7,HasGlyph:true,Advance:12,LigatureComponents:[]string{"f","i"}},
		{Text:"acute",GlyphID:3,HasGlyph:true,Advance:4},
	}}
	if err := (SFNTShaper{Font:font}).applyGPOSPairAdjustments(&shaped,1); err != nil {
		t.Fatalf("apply selected MarkToLigature feature: %v",err)
	}
	if shaped.Clusters[1].XOffset != 15 || shaped.Clusters[1].YOffset != 36 || shaped.Clusters[1].Advance != 4 {
		t.Fatalf("unexpected selected-feature offsets or advance: %+v",shaped.Clusters[1])
	}
}

func TestOpenTypeMarkToMarkPositioning(t *testing.T) {
	data := make([]byte, 64)
	binary.BigEndian.PutUint16(data[0:], 1)
	binary.BigEndian.PutUint16(data[2:], 12) // Mark1Coverage.
	binary.BigEndian.PutUint16(data[4:], 20) // Mark2Coverage.
	binary.BigEndian.PutUint16(data[6:], 1)  // ClassCount.
	binary.BigEndian.PutUint16(data[8:], 28) // Mark1Array.
	binary.BigEndian.PutUint16(data[10:], 40) // Mark2Array.
	// Mark1Coverage contains glyph 2.
	binary.BigEndian.PutUint16(data[12:], 1)
	binary.BigEndian.PutUint16(data[14:], 1)
	binary.BigEndian.PutUint16(data[16:], 2)
	// Mark2Coverage contains glyphs 1 and 2; glyph 2 is both Mark1 and Mark2
	// so it can form a chain of stacked marks.
	binary.BigEndian.PutUint16(data[20:], 1)
	binary.BigEndian.PutUint16(data[22:], 2)
	binary.BigEndian.PutUint16(data[24:], 1)
	binary.BigEndian.PutUint16(data[26:], 2)
	// Mark1Array: one class-0 record, anchor at +6.
	binary.BigEndian.PutUint16(data[28:], 1)
	binary.BigEndian.PutUint16(data[30:], 0)
	binary.BigEndian.PutUint16(data[32:], 6)
	binary.BigEndian.PutUint16(data[34:], 1)
	binary.BigEndian.PutUint16(data[36:], 3)
	binary.BigEndian.PutUint16(data[38:], 4)
	// Mark2Array: two records, one class each; anchors at +6 and +12.
	binary.BigEndian.PutUint16(data[40:], 2)
	binary.BigEndian.PutUint16(data[42:], 6)
	binary.BigEndian.PutUint16(data[44:], 12)
	binary.BigEndian.PutUint16(data[46:], 1)
	binary.BigEndian.PutUint16(data[48:], 10)
	binary.BigEndian.PutUint16(data[50:], 20)
	binary.BigEndian.PutUint16(data[52:], 1)
	binary.BigEndian.PutUint16(data[54:], 15)
	binary.BigEndian.PutUint16(data[56:], 25)

	lookup, err := parseOpenTypeMarkToMarkPositioning(data, 8)
	if err != nil { t.Fatalf("parse MarkToMark: %v", err) }
	if lookup.marks[2].Anchor.X != 3 || lookup.mark2[1][0].X != 10 || lookup.mark2[2][0].X != 15 {
		t.Fatalf("unexpected MarkToMark anchors: %+v", lookup)
	}
	shaped := ShapedText{Clusters:[]ShapedCluster{
		{Text:"base-mark",GlyphID:1,HasGlyph:true,Advance:5},
		{Text:"mark-a",GlyphID:2,HasGlyph:true,Advance:4},
		{Text:"mark-b",GlyphID:2,HasGlyph:true,Advance:3},
	}}
	if err := applyOpenTypeMarkToMark(&shaped,lookup,1); err != nil { t.Fatalf("apply MarkToMark: %v",err) }
	if shaped.Clusters[1].XOffset != 2 || shaped.Clusters[1].YOffset != 16 ||
		shaped.Clusters[2].XOffset != 10 || shaped.Clusters[2].YOffset != 37 {
		t.Fatalf("unexpected stacked mark offsets: %+v",shaped.Clusters)
	}
	if shaped.Clusters[0].Advance != 5 || shaped.Clusters[1].Advance != 4 || shaped.Clusters[2].Advance != 3 {
		t.Fatalf("MarkToMark changed glyph advances: %+v",shaped.Clusters)
	}
	// A mark without an immediately preceding Mark2 glyph must not attach.
	unmatched := ShapedText{Clusters:[]ShapedCluster{
		{Text:"ordinary",GlyphID:7,HasGlyph:true,Advance:5},
		{Text:"mark",GlyphID:2,HasGlyph:true,Advance:4},
	}}
	if err := applyOpenTypeMarkToMark(&unmatched,lookup,1); err != nil { t.Fatalf("apply unmatched MarkToMark: %v",err) }
	if unmatched.Clusters[1].XOffset != 0 || unmatched.Clusters[1].YOffset != 0 {
		t.Fatalf("attached Mark1 without Mark2 predecessor: %+v",unmatched.Clusters[1])
	}
	badClass := append([]byte(nil),data...)
	binary.BigEndian.PutUint16(badClass[30:],1)
	if _,err:=parseOpenTypeMarkToMarkPositioning(badClass,8);err==nil { t.Fatal("accepted Mark1 class outside ClassCount") }
	badAnchor := append([]byte(nil),data...)
	binary.BigEndian.PutUint16(badAnchor[42:],0xffff)
	if _,err:=parseOpenTypeMarkToMarkPositioning(badAnchor,8);err==nil { t.Fatal("accepted out-of-bounds Mark2Anchor") }
	truncatedLastMark2Anchor := append([]byte(nil), data[:57]...)
	if _, err := parseOpenTypeMarkToMarkPositioning(truncatedLastMark2Anchor, 8); err == nil {
		t.Fatal("accepted truncated final Mark2Anchor at array boundary")
	}

	// Keep malformed array and nested-anchor boundaries covered in the same
	// module test. These mutations preserve the surrounding fixture so each
	// assertion reaches the intended MarkToMark validation branch.
	for _, tc := range []struct {
		name string
		edit func([]byte)
	}{
		{"zero class count", func(b []byte) { binary.BigEndian.PutUint16(b[6:], 0) }},
		{"Mark1 count differs from coverage", func(b []byte) { binary.BigEndian.PutUint16(b[28:], 2) }},
		{"Mark2 count differs from coverage", func(b []byte) { binary.BigEndian.PutUint16(b[40:], 1) }},
		{"Mark1 anchor overlaps records", func(b []byte) { binary.BigEndian.PutUint16(b[32:], 2) }},
		{"Mark2 anchor overlaps records", func(b []byte) { binary.BigEndian.PutUint16(b[42:], 2) }},
		{"Mark2 anchor out of bounds", func(b []byte) { binary.BigEndian.PutUint16(b[42:], 0xffff) }},
		{"Mark1 array points into header", func(b []byte) { binary.BigEndian.PutUint16(b[8:], 0) }},
		{"Mark2 array points into header", func(b []byte) { binary.BigEndian.PutUint16(b[10:], 0) }},
		{"Mark1 Coverage crosses into Mark2 Coverage", func(b []byte) { binary.BigEndian.PutUint16(b[4:], 16) }},
		{"duplicate top-level sibling", func(b []byte) { binary.BigEndian.PutUint16(b[4:], 12) }},
		{"Mark1 Anchor crosses into Mark2Array", func(b []byte) { binary.BigEndian.PutUint16(b[32:], 8) }},
		{"Mark2 Anchor crosses into next Anchor", func(b []byte) { binary.BigEndian.PutUint16(b[42:], 8) }},
	} {
		t.Run("reject "+tc.name, func(t *testing.T) {
			malformed := append([]byte(nil), data...)
			tc.edit(malformed)
			if _, err := parseOpenTypeMarkToMarkPositioning(malformed, 8); err == nil {
				t.Fatalf("accepted malformed MarkToMark data: %s", tc.name)
			}
		})
	}

}

func TestSelectedGPOSMarkToMarkPositioning(t *testing.T) {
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
	binary.BigEndian.PutUint16(gpos[48:], 6) // MarkToMark lookup.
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
	binary.BigEndian.PutUint16(sub[16:], 3) // Mark1 glyph.
	binary.BigEndian.PutUint16(sub[20:], 1)
	binary.BigEndian.PutUint16(sub[22:], 1)
	binary.BigEndian.PutUint16(sub[24:], 2) // Mark2 glyph.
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

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{data:fontData,tables:map[string]FontTable{
		"GPOS":{Offset:0,Length:uint32(len(gpos))},
		"head":{Offset:headOffset,Length:20},
		"hhea":{Offset:hheaOffset,Length:10},
		"maxp":{Offset:maxpOffset,Length:6},
	}}
	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil { t.Fatalf("select MarkToMark feature: %v",err) }
	if len(lookups)!=1 || lookups[0].markMark==nil { t.Fatalf("selected lookups = %+v, want MarkToMark",lookups) }
	shaped:=ShapedText{Clusters:[]ShapedCluster{
		{Text:"parent",GlyphID:2,HasGlyph:true,Advance:5},
		{Text:"mark",GlyphID:3,HasGlyph:true,Advance:4},
	}}
	if err:=(SFNTShaper{Font:font}).applyGPOSPairAdjustments(&shaped,1);err!=nil { t.Fatalf("apply selected MarkToMark: %v",err) }
	if shaped.Clusters[1].XOffset!=2 || shaped.Clusters[1].YOffset!=16 || shaped.Clusters[1].Advance!=4 {
		t.Fatalf("unexpected selected MarkToMark result: %+v",shaped.Clusters)
	}
}


func TestSelectedGPOSMarkToMarkCoverageFormat2(t *testing.T) {
	gpos := make([]byte, 110)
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
	binary.BigEndian.PutUint16(gpos[48:], 6) // MarkToMark lookup.
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 8)
	sub := gpos[56:]
	binary.BigEndian.PutUint16(sub[0:], 1)
	binary.BigEndian.PutUint16(sub[2:], 12)
	binary.BigEndian.PutUint16(sub[4:], 22)
	binary.BigEndian.PutUint16(sub[6:], 1)
	binary.BigEndian.PutUint16(sub[8:], 32)
	binary.BigEndian.PutUint16(sub[10:], 44)
	// Mark1 and Mark2 coverage use format 2 and map to array index 0.
	binary.BigEndian.PutUint16(sub[12:], 2)
	binary.BigEndian.PutUint16(sub[14:], 1)
	binary.BigEndian.PutUint16(sub[16:], 3)
	binary.BigEndian.PutUint16(sub[18:], 3)
	binary.BigEndian.PutUint16(sub[20:], 0)
	binary.BigEndian.PutUint16(sub[22:], 2)
	binary.BigEndian.PutUint16(sub[24:], 1)
	binary.BigEndian.PutUint16(sub[26:], 2)
	binary.BigEndian.PutUint16(sub[28:], 2)
	binary.BigEndian.PutUint16(sub[30:], 0)
	// Mark1Array and Mark2Array follow both expanded Coverage tables.
	binary.BigEndian.PutUint16(sub[32:], 1)
	binary.BigEndian.PutUint16(sub[34:], 0)
	binary.BigEndian.PutUint16(sub[36:], 6)
	binary.BigEndian.PutUint16(sub[38:], 1)
	binary.BigEndian.PutUint16(sub[40:], 3)
	binary.BigEndian.PutUint16(sub[42:], 4)
	binary.BigEndian.PutUint16(sub[44:], 1)
	binary.BigEndian.PutUint16(sub[46:], 4)
	binary.BigEndian.PutUint16(sub[48:], 1)
	binary.BigEndian.PutUint16(sub[50:], 10)
	binary.BigEndian.PutUint16(sub[52:], 20)

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{data:fontData,tables:map[string]FontTable{
		"GPOS":{Offset:0,Length:uint32(len(gpos))},
		"head":{Offset:headOffset,Length:20},
		"hhea":{Offset:hheaOffset,Length:10},
		"maxp":{Offset:maxpOffset,Length:6},
	}}
	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil { t.Fatalf("select MarkToMark feature: %v",err) }
	if len(lookups)!=1 || lookups[0].markMark==nil { t.Fatalf("selected lookups = %+v, want MarkToMark",lookups) }
	shaped:=ShapedText{Clusters:[]ShapedCluster{
		{Text:"parent",GlyphID:2,HasGlyph:true,Advance:5},
		{Text:"mark",GlyphID:3,HasGlyph:true,Advance:4},
	}}
	if err:=(SFNTShaper{Font:font}).applyGPOSPairAdjustments(&shaped,1);err!=nil { t.Fatalf("apply selected MarkToMark: %v",err) }
	if shaped.Clusters[1].XOffset!=2 || shaped.Clusters[1].YOffset!=16 || shaped.Clusters[1].Advance!=4 {
		t.Fatalf("unexpected selected MarkToMark result: %+v",shaped.Clusters)
	}
}

func TestOpenTypeCursivePositioning(t *testing.T) {
	data:=make([]byte,34)
	binary.BigEndian.PutUint16(data[0:],1) // CursivePos format 1.
	binary.BigEndian.PutUint16(data[2:],14) // Coverage.
	binary.BigEndian.PutUint16(data[4:],2)
	binary.BigEndian.PutUint16(data[6:],0)  // glyph 1 has no EntryAnchor.
	binary.BigEndian.PutUint16(data[8:],22) // glyph 1 ExitAnchor.
	binary.BigEndian.PutUint16(data[10:],28) // glyph 2 EntryAnchor.
	binary.BigEndian.PutUint16(data[12:],0) // glyph 2 has no ExitAnchor.
	binary.BigEndian.PutUint16(data[14:],1) // Coverage format 1.
	binary.BigEndian.PutUint16(data[16:],2)
	binary.BigEndian.PutUint16(data[18:],1)
	binary.BigEndian.PutUint16(data[20:],2)
	binary.BigEndian.PutUint16(data[22:],1) // ExitAnchor format 1.
	binary.BigEndian.PutUint16(data[24:],10)
	binary.BigEndian.PutUint16(data[26:],20)
	binary.BigEndian.PutUint16(data[28:],1) // EntryAnchor format 1.
	binary.BigEndian.PutUint16(data[30:],3)
	binary.BigEndian.PutUint16(data[32:],4)

	lookup,err:=parseOpenTypeCursivePositioning(data,8)
	if err!=nil { t.Fatalf("parse CursivePos: %v",err) }
	if lookup.records[1].Exit==nil || lookup.records[1].Exit.X!=10 || lookup.records[2].Entry==nil || lookup.records[2].Entry.Y!=4 {
		t.Fatalf("unexpected CursivePos anchors: %+v",lookup.records)
	}
	shaped:=ShapedText{Clusters:[]ShapedCluster{
		{Text:"left",GlyphID:1,HasGlyph:true,Advance:5},
		{Text:"right",GlyphID:2,HasGlyph:true,Advance:7},
	}}
	if err:=applyOpenTypeCursivePositioning(&shaped,lookup,1);err!=nil { t.Fatalf("apply CursivePos: %v",err) }
	if shaped.Clusters[1].XOffset!=12 || shaped.Clusters[1].YOffset!=16 {
		t.Fatalf("unexpected cursive attachment offsets: %+v",shaped.Clusters)
	}
	if shaped.Clusters[0].Advance!=5 || shaped.Clusters[1].Advance!=7 || shaped.Clusters[0].Text!="left" || shaped.Clusters[1].Text!="right" {
		t.Fatalf("CursivePos changed advances or source clusters: %+v",shaped.Clusters)
	}

	// Coverage format 2 must expand ordered ranges using contiguous
	// Coverage indices, not assume a format 1 glyph array.
	format2 := make([]byte, 36)
	binary.BigEndian.PutUint16(format2[0:], 1)
	binary.BigEndian.PutUint16(format2[2:], 14)
	binary.BigEndian.PutUint16(format2[4:], 2)
	binary.BigEndian.PutUint16(format2[8:], 24) // glyph 1 ExitAnchor
	binary.BigEndian.PutUint16(format2[10:], 30) // glyph 2 EntryAnchor
	binary.BigEndian.PutUint16(format2[14:], 2) // Coverage format 2
	binary.BigEndian.PutUint16(format2[16:], 1) // one range
	binary.BigEndian.PutUint16(format2[18:], 1) // start glyph
	binary.BigEndian.PutUint16(format2[20:], 2) // end glyph
	binary.BigEndian.PutUint16(format2[22:], 0) // start Coverage index
	binary.BigEndian.PutUint16(format2[24:], 1)
	binary.BigEndian.PutUint16(format2[26:], 10)
	binary.BigEndian.PutUint16(format2[28:], 20)
	binary.BigEndian.PutUint16(format2[30:], 1)
	binary.BigEndian.PutUint16(format2[32:], 3)
	binary.BigEndian.PutUint16(format2[34:], 4)
	format2Lookup, err := parseOpenTypeCursivePositioning(format2, 8)
	if err != nil {
		t.Fatalf("parse CursivePos Coverage format 2: %v", err)
	}
	if format2Lookup.records[1].Exit == nil || format2Lookup.records[2].Entry == nil {
		t.Fatalf("Coverage format 2 did not map CursivePos records: %+v", format2Lookup.records)
	}
	badCoverageIndex := append([]byte(nil), format2...)
	binary.BigEndian.PutUint16(badCoverageIndex[22:], 1)
	if _, err := parseOpenTypeCursivePositioning(badCoverageIndex, 8); err == nil {
		t.Fatal("accepted non-contiguous CursivePos Coverage format 2 index")
	}

	badCoverage:=append([]byte(nil),data...)
	binary.BigEndian.PutUint16(badCoverage[2:],8) // Coverage overlaps the EntryExitRecord array.
	if _,err:=parseOpenTypeCursivePositioning(badCoverage,8);err==nil { t.Fatal("accepted Coverage overlapping EntryExitRecords") }
	badAnchor:=append([]byte(nil),data...)
	binary.BigEndian.PutUint16(badAnchor[8:],0xffff)
	if _,err:=parseOpenTypeCursivePositioning(badAnchor,8);err==nil { t.Fatal("accepted out-of-bounds ExitAnchor") }
	badCount:=append([]byte(nil),data...)
	binary.BigEndian.PutUint16(badCount[4:],1)
	if _,err:=parseOpenTypeCursivePositioning(badCount,8);err==nil { t.Fatal("accepted CursivePos record count differing from Coverage") }

	sharedAnchor := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(sharedAnchor[10:], 22) // Glyph 2 Entry reuses glyph 1 Exit.
	if _, err := parseOpenTypeCursivePositioning(sharedAnchor, 8); err != nil {
		t.Fatalf("valid shared Entry/Exit Anchor reference rejected: %v", err)
	}

	badCoverageExtent:=append([]byte(nil),data...)
	binary.BigEndian.PutUint16(badCoverageExtent[16:],5) // Coverage would run through the first Anchor.
	if _,err:=parseOpenTypeCursivePositioning(badCoverageExtent,8);err==nil { t.Fatal("accepted CursivePos Coverage crossing into an Anchor sibling") }
}

func TestSelectedGPOSCursivePositioning(t *testing.T) {
	for _, extension:=range []bool{false,true} {
		name:="direct"
		lookupType:=uint16(3)
		subtableStart:=56
		if extension { name="ExtensionPos"; lookupType=9; subtableStart=64 }
		t.Run(name,func(t *testing.T) {
			gpos:=make([]byte,subtableStart+34)
			binary.BigEndian.PutUint16(gpos[0:],1)
			binary.BigEndian.PutUint16(gpos[4:],10)
			binary.BigEndian.PutUint16(gpos[6:],30)
			binary.BigEndian.PutUint16(gpos[8:],44)
			binary.BigEndian.PutUint16(gpos[10:],1)
			copy(gpos[12:16],"DFLT")
			binary.BigEndian.PutUint16(gpos[16:],8)
			binary.BigEndian.PutUint16(gpos[18:],4)
			binary.BigEndian.PutUint16(gpos[24:],0xffff)
			binary.BigEndian.PutUint16(gpos[26:],1)
			binary.BigEndian.PutUint16(gpos[28:],0)
			binary.BigEndian.PutUint16(gpos[30:],1)
			copy(gpos[32:36],"curs")
			binary.BigEndian.PutUint16(gpos[36:],8)
			binary.BigEndian.PutUint16(gpos[40:],1)
			binary.BigEndian.PutUint16(gpos[42:],0)
			binary.BigEndian.PutUint16(gpos[44:],1)
			binary.BigEndian.PutUint16(gpos[46:],4)
			binary.BigEndian.PutUint16(gpos[48:],lookupType)
			binary.BigEndian.PutUint16(gpos[50:],0)
			binary.BigEndian.PutUint16(gpos[52:],1)
			binary.BigEndian.PutUint16(gpos[54:],8)
			if extension {
				binary.BigEndian.PutUint16(gpos[56:],1)
				binary.BigEndian.PutUint16(gpos[58:],3)
				binary.BigEndian.PutUint32(gpos[60:],8)
			}
			sub:=gpos[subtableStart:]
			binary.BigEndian.PutUint16(sub[0:],1)
			binary.BigEndian.PutUint16(sub[2:],14)
			binary.BigEndian.PutUint16(sub[4:],2)
			binary.BigEndian.PutUint16(sub[6:],0)
			binary.BigEndian.PutUint16(sub[8:],22)
			binary.BigEndian.PutUint16(sub[10:],28)
			binary.BigEndian.PutUint16(sub[12:],0)
			binary.BigEndian.PutUint16(sub[14:],1)
			binary.BigEndian.PutUint16(sub[16:],2)
			binary.BigEndian.PutUint16(sub[18:],1)
			binary.BigEndian.PutUint16(sub[20:],2)
			binary.BigEndian.PutUint16(sub[22:],1)
			binary.BigEndian.PutUint16(sub[24:],10)
			binary.BigEndian.PutUint16(sub[26:],20)
			binary.BigEndian.PutUint16(sub[28:],1)
			binary.BigEndian.PutUint16(sub[30:],3)
			binary.BigEndian.PutUint16(sub[32:],4)

			fontData:=make([]byte,len(gpos)+20+10+6)
			copy(fontData,gpos)
			headOffset:=uint32(len(gpos))
			hheaOffset:=headOffset+20
			maxpOffset:=hheaOffset+10
			binary.BigEndian.PutUint16(fontData[int(headOffset)+18:],1000)
			binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:],8)
			font:=&FontContainer{data:fontData,tables:map[string]FontTable{
				"GPOS":{Offset:0,Length:uint32(len(gpos))},
				"head":{Offset:headOffset,Length:20},
				"hhea":{Offset:hheaOffset,Length:10},
				"maxp":{Offset:maxpOffset,Length:6},
			}}
			lookups,err:=font.parseSelectedGPOSPairLookups(nil)
			if err!=nil { t.Fatalf("select cursive lookup: %v",err) }
			if len(lookups)!=1 || lookups[0].cursive==nil { t.Fatalf("selected lookups = %+v, want CursivePos",lookups) }
			shaped:=ShapedText{Clusters:[]ShapedCluster{
				{Text:"left",GlyphID:1,HasGlyph:true,Advance:5},
				{Text:"right",GlyphID:2,HasGlyph:true,Advance:7},
			}}
			if err:=(SFNTShaper{Font:font}).applyGPOSPairAdjustments(&shaped,1);err!=nil { t.Fatalf("apply selected cursive: %v",err) }
			if shaped.Clusters[1].XOffset!=12 || shaped.Clusters[1].YOffset!=16 { t.Fatalf("unexpected selected cursive result: %+v",shaped.Clusters) }
		})
	}
}


func TestSelectedGPOSCursivePositioningCoverageFormat2(t *testing.T) {
	for _, extension := range []bool{false, true} {
		name, lookupType, subtableStart := "direct", uint16(3), 56
		if extension {
			name, lookupType, subtableStart = "ExtensionPos", 9, 64
		}
		t.Run(name, func(t *testing.T) {
			gpos := make([]byte, subtableStart+36)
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
			copy(gpos[32:36], "curs")
			binary.BigEndian.PutUint16(gpos[36:], 8)
			binary.BigEndian.PutUint16(gpos[40:], 1)
			binary.BigEndian.PutUint16(gpos[42:], 0)
			binary.BigEndian.PutUint16(gpos[44:], 1)
			binary.BigEndian.PutUint16(gpos[46:], 4)
			binary.BigEndian.PutUint16(gpos[48:], lookupType)
			binary.BigEndian.PutUint16(gpos[50:], 0)
			binary.BigEndian.PutUint16(gpos[52:], 1)
			binary.BigEndian.PutUint16(gpos[54:], 8)
			if extension {
				binary.BigEndian.PutUint16(gpos[56:], 1)
				binary.BigEndian.PutUint16(gpos[58:], 3)
				binary.BigEndian.PutUint32(gpos[60:], 8)
			}

			sub := gpos[subtableStart:]
			binary.BigEndian.PutUint16(sub[0:], 1)
			binary.BigEndian.PutUint16(sub[2:], 14)
			binary.BigEndian.PutUint16(sub[4:], 2)
			binary.BigEndian.PutUint16(sub[8:], 24)
			binary.BigEndian.PutUint16(sub[10:], 30)
			// Coverage format 2: glyphs 1–2 map to contiguous indices 0–1.
			binary.BigEndian.PutUint16(sub[14:], 2)
			binary.BigEndian.PutUint16(sub[16:], 1)
			binary.BigEndian.PutUint16(sub[18:], 1)
			binary.BigEndian.PutUint16(sub[20:], 2)
			binary.BigEndian.PutUint16(sub[22:], 0)
			binary.BigEndian.PutUint16(sub[24:], 1)
			binary.BigEndian.PutUint16(sub[26:], 10)
			binary.BigEndian.PutUint16(sub[28:], 20)
			binary.BigEndian.PutUint16(sub[30:], 1)
			binary.BigEndian.PutUint16(sub[32:], 3)
			binary.BigEndian.PutUint16(sub[34:], 4)

			fontData := make([]byte, len(gpos)+20+10+6)
			copy(fontData, gpos)
			headOffset := uint32(len(gpos))
			hheaOffset := headOffset + 20
			maxpOffset := hheaOffset + 10
			binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
			binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
			font := &FontContainer{data: fontData, tables: map[string]FontTable{
				"GPOS": {Offset: 0, Length: uint32(len(gpos))},
				"head": {Offset: headOffset, Length: 20},
				"hhea": {Offset: hheaOffset, Length: 10},
				"maxp": {Offset: maxpOffset, Length: 6},
			}}
			lookups, err := font.parseSelectedGPOSPairLookups(nil)
			if err != nil {
				t.Fatalf("select CursivePos Coverage format 2 lookup: %v", err)
			}
			if len(lookups) != 1 || lookups[0].cursive == nil {
				t.Fatalf("selected lookups = %+v, want CursivePos", lookups)
			}
			if got := lookups[0].cursive.records[1].Exit; got == nil || got.X != 10 || got.Y != 20 {
				t.Fatalf("glyph 1 ExitAnchor = %+v, want (10,20)", got)
			}
			if got := lookups[0].cursive.records[2].Entry; got == nil || got.X != 3 || got.Y != 4 {
				t.Fatalf("glyph 2 EntryAnchor = %+v, want (3,4)", got)
			}

			shaped := ShapedText{Clusters: []ShapedCluster{
				{Text: "left", GlyphID: 1, HasGlyph: true, Advance: 5},
				{Text: "right", GlyphID: 2, HasGlyph: true, Advance: 7},
			}}
			if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
				t.Fatalf("apply selected CursivePos Coverage format 2: %v", err)
			}
			if got := shaped.Clusters[1]; got.XOffset != 12 || got.YOffset != 16 {
				t.Fatalf("Coverage format 2 positioning = %+v, want offsets (12,16)", got)
			}
		})
	}
}


func TestOpenTypeContextualPositioningFormat3Parsers(t *testing.T) {
	coverage := func(glyph uint16) []byte {
		return []byte{0, 1, 0, 1, byte(glyph >> 8), byte(glyph)}
	}
	context := []byte{0, 3, 0, 2, 0, 1, 0, 14, 0, 20, 0, 1, 0, 2}
	context = append(context, coverage(4)...)
	context = append(context, coverage(7)...)
	rules, err := parseOpenTypeContextPositionFormat3(context, 16, 4)
	if err != nil { t.Fatalf("parse ContextPos format 3: %v", err) }
	if len(rules) != 1 || len(rules[0].Input) != 2 || rules[0].Input[0][0] != 4 || rules[0].Input[1][0] != 7 {
		t.Fatalf("unexpected ContextPos rules: %#v", rules)
	}
	if len(rules[0].Records) != 1 || rules[0].Records[0] != (gposLookupRecord{SequenceIndex: 1, LookupListIndex: 2}) {
		t.Fatalf("unexpected ContextPos records: %#v", rules[0].Records)
	}
	sharedContextCoverage := append([]byte(nil), context...)
	sharedContextCoverage[8], sharedContextCoverage[9] = sharedContextCoverage[6], sharedContextCoverage[7]
	sharedContextRules, err := parseOpenTypeContextPositionFormat3(sharedContextCoverage, 16, 4)
	if err != nil {
		t.Fatalf("parse ContextPos with shared Coverage: %v", err)
	}
	if got := sharedContextRules[0].Input; len(got) != 2 || got[0][0] != 4 || got[1][0] != 4 {
		t.Fatalf("shared ContextPos Coverage was not reused: %#v", got)
	}
	if _, err := parseOpenTypeContextPositionFormat3(context, 16, 2); err == nil {
		t.Fatal("expected out-of-range contextual lookup index to fail")
	}
	badSequence := append([]byte(nil), context...)
	badSequence[11] = 2
	if _, err := parseOpenTypeContextPositionFormat3(badSequence, 16, 4); err == nil {
		t.Fatal("expected out-of-range contextual sequence index to fail")
	}
	truncatedFirstCoverage := append([]byte(nil), context...)
	binary.BigEndian.PutUint16(truncatedFirstCoverage[16:], 2)
	if _, err := parseOpenTypeContextPositionFormat3(truncatedFirstCoverage, 16, 4); err == nil {
		t.Fatal("accepted ContextPos Coverage extending into the next Coverage sibling")
	}
	truncatedTerminalCoverage := append([]byte(nil), context...)
	binary.BigEndian.PutUint16(truncatedTerminalCoverage[22:], 2)
	if _, err := parseOpenTypeContextPositionFormat3(truncatedTerminalCoverage, 16, 4); err == nil {
		t.Fatal("accepted truncated terminal ContextPos Coverage")
	}
	emptyCoverage := append([]byte(nil), context...)
	binary.BigEndian.PutUint16(emptyCoverage[16:], 0)
	if _, err := parseOpenTypeContextPositionFormat3(emptyCoverage, 16, 4); err == nil {
		t.Fatal("accepted empty ContextPos Coverage")
	}

	chain := []byte{0, 3, 0, 1, 0, 20, 0, 1, 0, 26, 0, 1, 0, 32, 0, 1, 0, 0, 0, 3}
	chain = append(chain, coverage(2)...)
	chain = append(chain, coverage(4)...)
	chain = append(chain, coverage(9)...)
	chainRules, err := parseOpenTypeChainContextPositionFormat3(chain, 16, 4)
	if err != nil { t.Fatalf("parse ChainContextPos format 3: %v", err) }
	if len(chainRules) != 1 || len(chainRules[0].Backtrack) != 1 || chainRules[0].Backtrack[0][0] != 2 || chainRules[0].Input[0][0] != 4 || chainRules[0].Lookahead[0][0] != 9 {
		t.Fatalf("unexpected ChainContextPos rules: %#v", chainRules)
	}
	if len(chainRules[0].Records) != 1 || chainRules[0].Records[0].LookupListIndex != 3 {
		t.Fatalf("unexpected ChainContextPos records: %#v", chainRules[0].Records)
	}
	badOffset := append([]byte(nil), chain...)
	badOffset[4], badOffset[5] = 0, 1
	if _, err := parseOpenTypeChainContextPositionFormat3(badOffset, 16, 4); err == nil {
		t.Fatal("expected Coverage offset overlapping ChainContextPos header to fail")
	}
	sharedChainCoverage := append([]byte(nil), chain...)
	sharedChainCoverage[8], sharedChainCoverage[9] = sharedChainCoverage[4], sharedChainCoverage[5]
	sharedChainRules, err := parseOpenTypeChainContextPositionFormat3(sharedChainCoverage, 16, 4)
	if err != nil {
		t.Fatalf("parse ChainContextPos with shared backtrack/input Coverage: %v", err)
	}
	if sharedChainRules[0].Backtrack[0][0] != sharedChainRules[0].Input[0][0] {
		t.Fatalf("shared ChainContextPos Coverage differs: backtrack=%v input=%v", sharedChainRules[0].Backtrack[0], sharedChainRules[0].Input[0])
	}
	truncatedBacktrackCoverage := append([]byte(nil), chain...)
	binary.BigEndian.PutUint16(truncatedBacktrackCoverage[22:], 2)
	if _, err := parseOpenTypeChainContextPositionFormat3(truncatedBacktrackCoverage, 16, 4); err == nil {
		t.Fatal("accepted ChainContextPos backtrack Coverage extending into its next sibling")
	}
	{
		terminalChainCoverageFixture := append([]byte(nil), chain...)
		binary.BigEndian.PutUint16(terminalChainCoverageFixture[34:], 2)
		if _, err := parseOpenTypeChainContextPositionFormat3(terminalChainCoverageFixture, 16, 4); err == nil {
			t.Fatal("accepted truncated terminal ChainContextPos Coverage")
		}
	}
	emptyLookaheadCoverage := append([]byte(nil), chain...)
	binary.BigEndian.PutUint16(emptyLookaheadCoverage[34:], 0)
	if _, err := parseOpenTypeChainContextPositionFormat3(emptyLookaheadCoverage, 16, 4); err == nil {
		t.Fatal("accepted empty ChainContextPos lookahead Coverage")
	}
}


func TestOpenTypeContextualPositioningFormat1Parser(t *testing.T) {
	data := []byte{
		0, 1, 0, 22, 0, 1, // ContextPos format 1 header.
		0, 8, // One PosRuleSet.
		0, 1, 0, 4, // One PosRule at +4.
		0, 2, 0, 1, 0, 5, 0, 1, 0, 2, // Two input glyphs; one PosLookupRecord.
		0, 1, 0, 1, 0, 4, // Coverage format 1: first glyph is 4.
	}
	rules, err := parseOpenTypeContextPositionFormat1(data, 16, 4)
	if err != nil { t.Fatalf("parse ContextPos format 1: %v", err) }
	if len(rules) != 1 || len(rules[0].Input) != 2 || rules[0].Input[0][0] != 4 || rules[0].Input[1][0] != 5 {
		t.Fatalf("unexpected ContextPos format 1 rules: %#v", rules)
	}
	if len(rules[0].Records) != 1 || rules[0].Records[0] != (gposLookupRecord{SequenceIndex: 1, LookupListIndex: 2}) {
		t.Fatalf("unexpected ContextPos format 1 records: %#v", rules[0].Records)
	}
	badCoverage := append([]byte(nil), data...)
	badCoverage[24], badCoverage[25] = 0, 2
	if _, err := parseOpenTypeContextPositionFormat1(badCoverage, 16, 4); err == nil {
		t.Fatal("expected ContextPos Coverage count mismatch to fail")
	}
	badRule := append([]byte(nil), data...)
	badRule[16], badRule[17] = 0, 16
	if _, err := parseOpenTypeContextPositionFormat1(badRule, 16, 4); err == nil {
		t.Fatal("expected out-of-range ContextPos input glyph to fail")
	}
	truncatedTerminalRecords := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(truncatedTerminalRecords[14:], 2)
	if _, err := parseOpenTypeContextPositionFormat1(truncatedTerminalRecords, 16, 4); err == nil {
		t.Fatal("accepted ContextPos PosLookupRecords crossing into Coverage")
	}
}


func TestOpenTypeContextualPositioningFormat2Parser(t *testing.T) {
	build := func(classDefFormat uint16) []byte {
		coverageOffset := 38
		if classDefFormat == 2 { coverageOffset = 46 }
		data := make([]byte, coverageOffset+6)
		binary.BigEndian.PutUint16(data[0:], 2)
		binary.BigEndian.PutUint16(data[2:], uint16(coverageOffset))
		binary.BigEndian.PutUint16(data[4:], 28)
		binary.BigEndian.PutUint16(data[6:], 2)
		binary.BigEndian.PutUint16(data[8:], 14)
		binary.BigEndian.PutUint16(data[14:], 1)
		binary.BigEndian.PutUint16(data[16:], 4)
		binary.BigEndian.PutUint16(data[18:], 2)
		binary.BigEndian.PutUint16(data[20:], 1)
		binary.BigEndian.PutUint16(data[22:], 1)
		binary.BigEndian.PutUint16(data[24:], 1)
		binary.BigEndian.PutUint16(data[26:], 2)
		if classDefFormat == 1 {
			binary.BigEndian.PutUint16(data[28:], 1)
			binary.BigEndian.PutUint16(data[30:], 4)
			binary.BigEndian.PutUint16(data[32:], 2)
			binary.BigEndian.PutUint16(data[34:], 0)
			binary.BigEndian.PutUint16(data[36:], 1)
		} else {
			binary.BigEndian.PutUint16(data[28:], 2)
			binary.BigEndian.PutUint16(data[30:], 2)
			binary.BigEndian.PutUint16(data[32:], 4)
			binary.BigEndian.PutUint16(data[34:], 4)
			binary.BigEndian.PutUint16(data[36:], 0)
			binary.BigEndian.PutUint16(data[38:], 5)
			binary.BigEndian.PutUint16(data[40:], 5)
			binary.BigEndian.PutUint16(data[42:], 1)
			// Keep a two-byte gap after the 16-byte ClassDef table so the
			// Coverage offset is independently obvious and non-overlapping.
			data[44], data[45] = 0, 0
		}
		binary.BigEndian.PutUint16(data[coverageOffset:], 1)
		binary.BigEndian.PutUint16(data[coverageOffset+2:], 1)
		binary.BigEndian.PutUint16(data[coverageOffset+4:], 4)
		return data
	}
	for _, format := range []uint16{1, 2} {
		t.Run(fmt.Sprintf("ClassDef format %d", format), func(t *testing.T) {
			data := build(format)
			coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
			if got := binary.BigEndian.Uint16(data[coverageOffset:]); got != 1 {
				t.Fatalf("fixture Coverage at %d has format %d", coverageOffset, got)
			}
			rules, err := parseOpenTypeContextPositionFormat2(data, 16, 4)
			if err != nil { t.Fatalf("parse ContextPos format 2: %v", err) }
			if len(rules) != 1 || len(rules[0].Input) != 2 ||
				len(rules[0].Input[0]) != 1 || rules[0].Input[0][0] != 4 ||
				len(rules[0].Input[1]) != 1 || rules[0].Input[1][0] != 5 {
				t.Fatalf("unexpected ContextPos format 2 rules: %#v", rules)
			}
			if len(rules[0].Records) != 1 || rules[0].Records[0] != (gposLookupRecord{SequenceIndex: 1, LookupListIndex: 2}) {
				t.Fatalf("unexpected ContextPos format 2 records: %#v", rules[0].Records)
			}
		})
	}
	badClass := build(1)
	binary.BigEndian.PutUint16(badClass[36:], 2)
	if _, err := parseOpenTypeContextPositionFormat2(badClass, 16, 4); err == nil {
		t.Fatal("accepted ClassDef class outside PosClassSet range")
	}
	badRule := build(1)
	binary.BigEndian.PutUint16(badRule[22:], 2)
	if _, err := parseOpenTypeContextPositionFormat2(badRule, 16, 4); err == nil {
		t.Fatal("accepted PosClassRule input class outside class range")
	}
	for _, format := range []uint16{1, 2} {
		t.Run(fmt.Sprintf("terminal ClassDef format %d truncation", format), func(t *testing.T) {
			truncated := build(format)
			if format == 1 {
				// The ClassDef is bounded by Coverage at byte 38.
				binary.BigEndian.PutUint16(truncated[32:], 3)
			} else {
				// The format 2 range count claims one more six-byte record
				// than fits before Coverage at byte 46.
				binary.BigEndian.PutUint16(truncated[30:], 3)
			}
			if _, err := parseOpenTypeContextPositionFormat2(truncated, 16, 4); err == nil {
				t.Fatal("accepted ClassDef extending beyond its sibling boundary")
			}
		})
	}
	truncatedTerminalRecords := build(1)
	binary.BigEndian.PutUint16(truncatedTerminalRecords[20:], 2)
	if _, err := parseOpenTypeContextPositionFormat2(truncatedTerminalRecords, 16, 4); err == nil {
		t.Fatal("accepted PosClassRule records crossing into ClassDef")
	}

	// ClassDef format 1 is followed immediately by Coverage. Its count
	// must not consume Coverage's format word as an extra class value.
	crossSiblingClassDef := build(1)
	binary.BigEndian.PutUint16(crossSiblingClassDef[32:], 3)
	if _, err := parseOpenTypeContextPositionFormat2(crossSiblingClassDef, 16, 4); err == nil {
		t.Fatal("accepted ContextPos ClassDef format 1 borrowing Coverage bytes")
	}
}
func TestOpenTypeChainContextPositioningFormat1Parser(t *testing.T) {
	// The rule occupies bytes 12-33; Coverage immediately follows at 34.
	data := make([]byte, 40)
	for off, value := range map[int]uint16{
		0:1, 2:34, 4:1, 6:8, // Header and Coverage offset.
		8:1, 10:4, // One ChainPosRuleSet; rule offset is relative to set.
		12:1, 14:2, // Backtrack count and glyph.
		16:1, 18:5, // Input tail count and glyph (Coverage supplies first input).
		20:1, 22:9, // Lookahead count and glyph.
		24:2, // Two PosLookupRecords, so the rule ends exactly at byte 34.
		26:1, 28:2, 30:0, 32:3,
		34:1, 36:1, 38:4, // Coverage format 1, one glyph.
	} {
		binary.BigEndian.PutUint16(data[off:], value)
	}
	if got, err := parseOpenTypeCoverage(data[34:], 16); err != nil || len(got) != 1 || got[0] != 4 {
		t.Fatalf("invalid fixture Coverage at offset 34: glyphs=%v err=%v", got, err)
	}
	rules, err := parseOpenTypeChainContextPositionFormat1(data, 16, 4)
	if err != nil { t.Fatalf("parse ChainContextPos format 1: %v", err) }
	if len(rules) != 1 || len(rules[0].Backtrack) != 1 || rules[0].Backtrack[0][0] != 2 ||
		len(rules[0].Input) != 2 || rules[0].Input[0][0] != 4 || rules[0].Input[1][0] != 5 ||
		len(rules[0].Lookahead) != 1 || rules[0].Lookahead[0][0] != 9 {
		t.Fatalf("unexpected chained contextual rules: %#v", rules)
	}
	if len(rules[0].Records) != 2 || rules[0].Records[0] != (gposLookupRecord{SequenceIndex: 1, LookupListIndex: 2}) ||
		rules[0].Records[1] != (gposLookupRecord{SequenceIndex: 0, LookupListIndex: 3}) {
		t.Fatalf("unexpected chained PosLookupRecords: %#v", rules[0].Records)
	}
	badGlyph := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badGlyph[14:], 16)
	if _, err := parseOpenTypeChainContextPositionFormat1(badGlyph, 16, 4); err == nil {
		t.Fatal("accepted out-of-range chained backtrack glyph")
	}
	badLookup := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badLookup[32:], 4)
	if _, err := parseOpenTypeChainContextPositionFormat1(badLookup, 16, 4); err == nil {
		t.Fatal("accepted out-of-range chained lookup index")
	}
	truncatedTerminalRecords := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(truncatedTerminalRecords[24:], 3)
	if _, err := parseOpenTypeChainContextPositionFormat1(truncatedTerminalRecords, 16, 4); err == nil {
		t.Fatal("accepted ChainPosRule records crossing into Coverage")
	}

	// The ChainPosRule offset is relative to its RuleSet. Point it at
	// Coverage's valid format-1 header to ensure the RuleSet boundary wins.
	crossSiblingRule := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(crossSiblingRule[10:], 26) // RuleSet at 8; target 34.
	if _, err := parseOpenTypeChainContextPositionFormat1(crossSiblingRule, 16, 4); err == nil {
		t.Fatal("accepted ChainPosRule offset targeting sibling Coverage")
	}
}
func TestOpenTypeChainContextPositioningFormat2ClassExpansion(t *testing.T) {
	// All child tables are contiguous: class set 16-37, Coverage 38-43,
	// backtrack ClassDef 44-55, input ClassDef 56-69, lookahead 70-81.
	data := make([]byte, 82)
	binary.BigEndian.PutUint16(data[0:], 2)
	binary.BigEndian.PutUint16(data[2:], 38)
	binary.BigEndian.PutUint16(data[4:], 44)
	binary.BigEndian.PutUint16(data[6:], 56)
	binary.BigEndian.PutUint16(data[8:], 70)
	binary.BigEndian.PutUint16(data[10:], 1)
	binary.BigEndian.PutUint16(data[12:], 16)
	binary.BigEndian.PutUint16(data[16:], 1)
	binary.BigEndian.PutUint16(data[18:], 4)
	for off, value := range map[int]uint16{20:1,22:1,24:1,26:1,28:1,30:1,32:1,34:1,36:2} {
		binary.BigEndian.PutUint16(data[off:], value)
	}
	// Backtrack and lookahead ClassDefs: glyphs 2-4 are class 1.
	for _, off := range []int{44,70} {
		// Format 1 ClassDef: format, startGlyph, glyphCount, three class values.
		if off < 0 || off+12 > len(data) {
			t.Fatalf("ClassDef fixture at %d exceeds %d-byte buffer", off, len(data))
		}
		binary.BigEndian.PutUint16(data[off:off+2], 1)
		binary.BigEndian.PutUint16(data[off+2:off+4], 2)
		binary.BigEndian.PutUint16(data[off+4:off+6], 3)
		binary.BigEndian.PutUint16(data[off+6:off+8], 1)
		binary.BigEndian.PutUint16(data[off+8:off+10], 1)
		binary.BigEndian.PutUint16(data[off+10:off+12], 1)
	}
	// Input ClassDef: glyph 4 is class 0; glyphs 5-7 are class 1.
	binary.BigEndian.PutUint16(data[56:], 1)
	binary.BigEndian.PutUint16(data[58:], 4)
	binary.BigEndian.PutUint16(data[60:], 4)
	binary.BigEndian.PutUint16(data[62:], 0)
	binary.BigEndian.PutUint16(data[64:], 1)
	binary.BigEndian.PutUint16(data[66:], 1)
	binary.BigEndian.PutUint16(data[68:], 1)
	inputClasses, err := parseOpenTypeContextClassDefinition(data[56:70], 8, 0xffff)
	if err != nil || inputClasses[4] != 0 || inputClasses[5] != 1 || inputClasses[6] != 1 || inputClasses[7] != 1 {
		t.Fatalf("invalid input ClassDef fixture: classes=%v err=%v", inputClasses, err)
	}
	binary.BigEndian.PutUint16(data[38:], 1)
	binary.BigEndian.PutUint16(data[40:], 1)
	binary.BigEndian.PutUint16(data[42:], 4)
	rules, err := parseOpenTypeChainContextPositionFormat2(data, 8, 3)
	if err != nil { t.Fatalf("parse ChainContextPos format 2: %v", err) }
	if len(rules) != 1 || len(rules[0].Backtrack) != 1 || len(rules[0].Backtrack[0]) != 3 ||
		len(rules[0].Input) != 2 || len(rules[0].Input[0]) != 1 || rules[0].Input[0][0] != 4 ||
		len(rules[0].Input[1]) != 3 || len(rules[0].Lookahead) != 1 || len(rules[0].Lookahead[0]) != 3 {
		t.Fatalf("unexpected class-expanded chained rules: %#v", rules)
	}
	if len(rules[0].Records) != 1 || rules[0].Records[0].SequenceIndex != 1 || rules[0].Records[0].LookupListIndex != 2 {
		t.Fatalf("unexpected chained class PosLookupRecords: %#v", rules[0].Records)
	}
	emptyClassRule := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(emptyClassRule[22:], 7)
	if _, err := parseOpenTypeChainContextPositionFormat2(emptyClassRule, 8, 3); err != nil {
		t.Fatalf("valid but unpopulated class should expand to an empty glyph set: %v", err)
	}
	badCoverageClass := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(badCoverageClass[62:], 1)
	if _, err := parseOpenTypeChainContextPositionFormat2(badCoverageClass, 8, 3); err == nil {
		t.Fatal("accepted Coverage input class outside ChainPosClassSet range")
	}
	for _, child := range []struct {
		name string
		offset int
		count int
	}{
		{name: "backtrack", offset: 48, count: 4},
		{name: "input", offset: 60, count: 5},
		{name: "lookahead", offset: 74, count: 4},
	} {
		t.Run("terminal "+child.name+" ClassDef truncation", func(t *testing.T) {
			truncated := append([]byte(nil), data...)
			binary.BigEndian.PutUint16(truncated[child.offset:], uint16(child.count))
			if _, err := parseOpenTypeChainContextPositionFormat2(truncated, 8, 3); err == nil {
				t.Fatalf("accepted %s ClassDef extending beyond its sibling boundary", child.name)
			}
		})
	}
	truncatedTerminalRecords := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(truncatedTerminalRecords[32:], 2)
	if _, err := parseOpenTypeChainContextPositionFormat2(truncatedTerminalRecords, 8, 3); err == nil {
		t.Fatal("accepted ChainPosClassRule records crossing into Coverage")
	}
}
func TestOpenTypeContextualPositioningRuleMatcher(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 1, HasGlyph: true},
		{GlyphID: 2, HasGlyph: true},
		{Text: "\uFE0F"},
		{GlyphID: 4, HasGlyph: true},
		{GlyphID: 5, HasGlyph: true},
		{Text: "\uFE0F"},
		{GlyphID: 9, HasGlyph: true},
	}
	rule := gposContextRule{
		Backtrack: [][]uint16{{2}, {1}},
		Input: [][]uint16{{4}, {5}},
		Lookahead: [][]uint16{{9}},
	}
	indices, ok := matchOpenTypeContextRule(clusters, 3, rule)
	if !ok || len(indices) != 2 || indices[0] != 3 || indices[1] != 4 {
		t.Fatalf("unexpected contextual match: indices=%v matched=%v", indices, ok)
	}
	wrongBacktrack := rule
	wrongBacktrack.Backtrack = [][]uint16{{1}, {2}}
	if _, ok := matchOpenTypeContextRule(clusters, 3, wrongBacktrack); ok {
		t.Fatal("matched backtrack glyphs in the wrong (non-nearest-first) order")
	}
	wrongInput := rule
	wrongInput.Input = [][]uint16{{4}, {6}}
	if _, ok := matchOpenTypeContextRule(clusters, 3, wrongInput); ok {
		t.Fatal("matched an input sequence with a mismatching glyph")
	}
	wrongLookahead := rule
	wrongLookahead.Lookahead = [][]uint16{{8}}
	if _, ok := matchOpenTypeContextRule(clusters, 3, wrongLookahead); ok {
		t.Fatal("matched a mismatching lookahead glyph")
	}
	if _, ok := matchOpenTypeContextRule(clusters, 2, rule); ok {
		t.Fatal("matched a rule starting at a non-glyph cluster")
	}
}


func TestOpenTypeChainContextPositioningFormat2RangeClassExpansion(t *testing.T) {
	// Format 2 ClassDefs cover backtrack glyphs 2-4, input glyph 4 as
	// class 0 and glyphs 5-7 as class 1, and lookahead glyphs 2-4.
	data := make([]byte, 78)
	put := func(offset int, value uint16) {
		t.Helper()
		if offset < 0 || offset > len(data)-2 {
			t.Fatalf("fixture uint16 at %d exceeds %d-byte buffer", offset, len(data))
		}
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}

	// ChainContextPos format 2 header and its single class set.
	for offset, value := range map[int]uint16{
		0: 2, 2: 36, 4: 42, 6: 52, 8: 68, 10: 1, 12: 14,
		14: 1, 16: 4, // One ChainPosClassRule at +4 from the class set.
		18: 1, 20: 1, // One backtrack class: 1.
		22: 1, 24: 1, // One input-tail class: 1.
		26: 1, 28: 1, // One lookahead class: 1.
		30: 1, 32: 1, 34: 2, // One PosLookupRecord.
		36: 1, 38: 1, 40: 4, // Coverage format 1: glyph 4.
	} {
		put(offset, value)
	}

	// Backtrack ClassDef format 2: glyphs 2-4 belong to class 1.
	put(42, 2)
	put(44, 1)
	put(46, 2)
	put(48, 4)
	put(50, 1)

	// Input ClassDef format 2: glyph 4 belongs to class 0; glyphs 5-7
	// belong to class 1. The two ranges are adjacent and non-overlapping.
	put(52, 2)
	put(54, 2)
	put(56, 4)
	put(58, 4)
	put(60, 0)
	put(62, 5)
	put(64, 7)
	put(66, 1)

	// Lookahead ClassDef format 2: glyphs 2-4 belong to class 1.
	put(68, 2)
	put(70, 1)
	put(72, 2)
	put(74, 4)
	put(76, 1)

	rules, err := parseOpenTypeChainContextPositionFormat2(data, 8, 3)
	if err != nil {
		t.Fatalf("parse ChainContextPos format 2 with range ClassDefs: %v", err)
	}
	equalGlyphs := func(got, want []uint16) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range want {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}
	if len(rules) != 1 ||
		len(rules[0].Backtrack) != 1 || !equalGlyphs(rules[0].Backtrack[0], []uint16{2, 3, 4}) ||
		len(rules[0].Input) != 2 || !equalGlyphs(rules[0].Input[0], []uint16{4}) ||
		!equalGlyphs(rules[0].Input[1], []uint16{5, 6, 7}) ||
		len(rules[0].Lookahead) != 1 || !equalGlyphs(rules[0].Lookahead[0], []uint16{2, 3, 4}) {
		t.Fatalf("unexpected range-expanded chained rules: %#v", rules)
	}
	if len(rules[0].Records) != 1 ||
		rules[0].Records[0] != (gposLookupRecord{SequenceIndex: 1, LookupListIndex: 2}) {
		t.Fatalf("unexpected range-expanded PosLookupRecords: %#v", rules[0].Records)
	}

	overlappingRanges := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(overlappingRanges[62:], 4)
	if _, err := parseOpenTypeChainContextPositionFormat2(overlappingRanges, 8, 3); err == nil {
		t.Fatal("accepted overlapping input ClassDef format 2 ranges")
	}

	outOfRangeGlyph := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(outOfRangeGlyph[64:], 8)
	if _, err := parseOpenTypeChainContextPositionFormat2(outOfRangeGlyph, 8, 3); err == nil {
		t.Fatal("accepted input ClassDef format 2 range beyond glyph count")
	}

	invalidCoverageClass := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(invalidCoverageClass[60:], 1)
	if _, err := parseOpenTypeChainContextPositionFormat2(invalidCoverageClass, 8, 3); err == nil {
		t.Fatal("accepted Coverage glyph whose input class exceeds ChainPosClassSet count")
	}

	// The backtrack ClassDef ends immediately before the input ClassDef.
	// Make its range count claim a second record and arrange the following
	// sibling bytes to look like a valid, non-overlapping second range. The
	// parser must use the bounded ClassDef slice rather than borrowing those
	// bytes from the input ClassDef.
	crossSiblingClassDef := append([]byte(nil), data...)
	binary.BigEndian.PutUint16(crossSiblingClassDef[44:], 2) // two ranges, only one fits before offset 52
	binary.BigEndian.PutUint16(crossSiblingClassDef[46:], 0) // first range starts at glyph 0
	binary.BigEndian.PutUint16(crossSiblingClassDef[48:], 1) // ends at glyph 1
	binary.BigEndian.PutUint16(crossSiblingClassDef[50:], 1) // class 1
	// Bytes at 52..58 (the next ClassDef header and first range start) encode
	// a valid second range [2,2] / class 4 if the sibling boundary is ignored.
	if _, err := parseOpenTypeChainContextPositionFormat2(crossSiblingClassDef, 8, 3); err == nil {
		t.Fatal("accepted backtrack ClassDef borrowing bytes from the input ClassDef sibling")
	}
}


func TestOpenTypePositioningFeatureSelectionIncludesMarkToMark(t *testing.T) {
	// Keep every OpenType layout list in a separate, non-overlapping region.
	// ScriptList: [0, 8), Script: [16, 20), LangSys: [20, 38),
	// FeatureList: [64, 102), Feature tables: [128, 176).
	data := make([]byte, 192)

	binary.BigEndian.PutUint16(data[0:], 1) // ScriptRecord count.
	copy(data[2:6], "DFLT")
	binary.BigEndian.PutUint16(data[6:], 16) // Script offset.

	binary.BigEndian.PutUint16(data[16:], 4) // DefaultLangSys offset.
	binary.BigEndian.PutUint16(data[18:], 0) // No named LangSys records.
	binary.BigEndian.PutUint16(data[20:], 0) // LookupOrder.
	binary.BigEndian.PutUint16(data[22:], 0xffff)
	binary.BigEndian.PutUint16(data[24:], 6) // Feature index count.
	for i := 0; i < 6; i++ {
		binary.BigEndian.PutUint16(data[26+i*2:], uint16(i))
	}

	const featureOffset = 64
	binary.BigEndian.PutUint16(data[featureOffset:], 6)
	for i, tag := range []string{"abvm", "blwm", "dist", "kern", "mark", "mkmk"} {
		record := featureOffset + 2 + i*6
		copy(data[record:record+4], tag)
		binary.BigEndian.PutUint16(data[record+4:], uint16(64+i*8))
	}
	// Keep Feature tables well separated from the FeatureRecord directory and
	// leave room after the final table so bounds checks do not depend on EOF.
	for _, offset := range []int{128, 136, 144, 152, 160, 168} {
		binary.BigEndian.PutUint16(data[offset:], 0)
		binary.BigEndian.PutUint16(data[offset+2:], 0)
	}

	// Assert the fixture's absolute offsets before exercising the parser. This
	// prevents an accidental overlap from masquerading as a selector failure.
	if got := binary.BigEndian.Uint16(data[24:26]); got != 6 {
		t.Fatalf("LangSys feature count = %d, want 6", got)
	}
	if got := binary.BigEndian.Uint16(data[featureOffset:]); got != 6 {
		t.Fatalf("FeatureList count = %d, want 6", got)
	}
	for i := 0; i < 6; i++ {
		if got := binary.BigEndian.Uint16(data[26+i*2:]); got != uint16(i) {
			t.Fatalf("LangSys feature index %d = %d, want %d", i, got, i)
		}
	}

	indices, err := selectOpenTypePositioningFeatures(data, 0, featureOffset)
	if err != nil {
		t.Fatalf("select GPOS positioning features: %v", err)
	}
	// dist is a supported standard GPOS feature tag and must be retained
	// alongside kern, mark, mkmk, abvm, and blwm.
	want := []int{0, 1, 2, 3, 4, 5}
	if len(indices) != len(want) {
		t.Fatalf("selected feature indices = %v, want %v", indices, want)
	}
	for i := range want {
		if indices[i] != want[i] {
			t.Fatalf("selected feature indices = %v, want %v", indices, want)
		}
	}
}

func TestOpenTypePositioningFeatureSelectionRejectsTruncatedFeatureList(t *testing.T) {
	// The LangSys selects feature 0, but the FeatureList advertises one
	// six-byte FeatureRecord while only four bytes remain in the table.
	data := make([]byte, 30)
	binary.BigEndian.PutUint16(data[0:], 1)
	copy(data[2:6], "DFLT")
	binary.BigEndian.PutUint16(data[6:], 8)
	binary.BigEndian.PutUint16(data[8:], 4)
	binary.BigEndian.PutUint16(data[10:], 0)
	binary.BigEndian.PutUint16(data[12:], 0)
	binary.BigEndian.PutUint16(data[14:], 0xffff)
	binary.BigEndian.PutUint16(data[16:], 1)
	binary.BigEndian.PutUint16(data[18:], 0)
	const featureOffset = 24
	binary.BigEndian.PutUint16(data[featureOffset:], 1)

	if _, err := selectOpenTypePositioningFeatures(data, 0, featureOffset); err == nil {
		t.Fatal("accepted a truncated GPOS FeatureList record")
	}
}

func TestOpenTypePositioningFeatureSelectionRejectsMalformedScriptTables(t *testing.T) {
	makeBase := func() []byte {
		data := make([]byte, 48)
		binary.BigEndian.PutUint16(data[0:], 1)
		copy(data[2:6], "DFLT")
		binary.BigEndian.PutUint16(data[6:], 8)
		binary.BigEndian.PutUint16(data[8:], 4)
		binary.BigEndian.PutUint16(data[10:], 0)
		binary.BigEndian.PutUint16(data[12:], 0)
		binary.BigEndian.PutUint16(data[14:], 0xffff)
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 0)
		binary.BigEndian.PutUint16(data[32:], 0)
		return data
	}

	t.Run("script record table truncated", func(t *testing.T) {
		data := make([]byte, 7)
		binary.BigEndian.PutUint16(data[0:], 1)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 2); err == nil {
			t.Fatal("accepted truncated ScriptRecord array")
		}
	})

	makeTwoScripts := func(firstTag, secondTag string, firstOffset, secondOffset uint16) []byte {
		data := make([]byte, 40)
		binary.BigEndian.PutUint16(data[0:], 2)
		copy(data[2:6], firstTag)
		binary.BigEndian.PutUint16(data[6:], firstOffset)
		copy(data[8:12], secondTag)
		binary.BigEndian.PutUint16(data[12:], secondOffset)
		// The selected DFLT Script has an empty default LangSys.
		binary.BigEndian.PutUint16(data[14:], 4)
		binary.BigEndian.PutUint16(data[16:], 0)
		binary.BigEndian.PutUint16(data[18:], 0)
		binary.BigEndian.PutUint16(data[20:], 0xffff)
		binary.BigEndian.PutUint16(data[22:], 0)
		return data
	}

	t.Run("duplicate ScriptTag rejected", func(t *testing.T) {
		data := makeTwoScripts("DFLT", "DFLT", 14, 24)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted duplicate GPOS ScriptTag records")
		}
	})

	t.Run("unsorted ScriptTags rejected", func(t *testing.T) {
		data := makeTwoScripts("latn", "DFLT", 14, 24)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted unsorted GPOS ScriptTag records")
		}
	})

	t.Run("shared Script table offset rejected", func(t *testing.T) {
		data := makeTwoScripts("DFLT", "latn", 14, 14)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted GPOS ScriptRecords sharing one Script table offset")
		}
	})

	t.Run("unselected Script offset validated", func(t *testing.T) {
		data := makeTwoScripts("DFLT", "latn", 14, 0xffff)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted invalid offset in unselected GPOS ScriptRecord")
		}
	})

	t.Run("selected script offset points into records", func(t *testing.T) {
		data := makeBase()
		binary.BigEndian.PutUint16(data[6:], 2)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted Script offset into ScriptRecord array")
		}
	})

	t.Run("script LangSys records truncated", func(t *testing.T) {
		data := makeBase()
		binary.BigEndian.PutUint16(data[10:], 0)
		binary.BigEndian.PutUint16(data[12:], 1)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted truncated Script LangSysRecord array")
		}
	})

	t.Run("default LangSys overlaps script header", func(t *testing.T) {
		data := makeBase()
		binary.BigEndian.PutUint16(data[8:], 4)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted default LangSys overlapping Script header")
		}
	})

	t.Run("selected script offset points beyond table", func(t *testing.T) {
		data := makeBase()
		binary.BigEndian.PutUint16(data[6:], 0xffff)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted selected Script offset beyond table")
		}
	})

	t.Run("default LangSys offset points beyond table", func(t *testing.T) {
		data := makeBase()
		binary.BigEndian.PutUint16(data[8:], 0xffff)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted default LangSys offset beyond table")
		}
	})

	t.Run("default LangSys has fewer than six bytes", func(t *testing.T) {
		data := makeBase()[:17]
		if _, err := selectOpenTypePositioningFeatures(data, 0, 14); err == nil {
			t.Fatal("accepted default LangSys with fewer than six bytes")
		}
	})

	t.Run("default LangSys feature indices truncated", func(t *testing.T) {
		data := makeBase()[:20]
		binary.BigEndian.PutUint16(data[16:], 2)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 18); err == nil {
			t.Fatal("accepted truncated default LangSys feature indices")
		}
	})

	makeLangSysScript := func(firstTag, secondTag string, firstOffset, secondOffset uint16) []byte {
		data := make([]byte, 80)
		binary.BigEndian.PutUint16(data[0:], 1)
		copy(data[2:6], "DFLT")
		binary.BigEndian.PutUint16(data[6:], 8)
		// Script table: default LangSys at +16, followed by two named records.
		binary.BigEndian.PutUint16(data[8:], 16)
		binary.BigEndian.PutUint16(data[10:], 2)
		copy(data[12:16], firstTag)
		binary.BigEndian.PutUint16(data[16:], firstOffset)
		copy(data[18:22], secondTag)
		binary.BigEndian.PutUint16(data[22:], secondOffset)
		// Empty default LangSys at absolute byte 24.
		binary.BigEndian.PutUint16(data[24:], 0)
		binary.BigEndian.PutUint16(data[26:], 0xffff)
		binary.BigEndian.PutUint16(data[28:], 0)
		// Empty named LangSys tables at absolute bytes 40 and 48.
		binary.BigEndian.PutUint16(data[48:], 0)
		binary.BigEndian.PutUint16(data[50:], 0xffff)
		binary.BigEndian.PutUint16(data[52:], 0)
		binary.BigEndian.PutUint16(data[56:], 0)
		binary.BigEndian.PutUint16(data[58:], 0xffff)
		binary.BigEndian.PutUint16(data[60:], 0)
		// Empty FeatureList.
		binary.BigEndian.PutUint16(data[64:], 0)
		return data
	}

	t.Run("duplicate LangSysTag rejected", func(t *testing.T) {
		data := makeLangSysScript("ENG ", "ENG ", 32, 40)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 64); err == nil {
			t.Fatal("accepted duplicate GPOS LangSysTag records")
		}
	})

	t.Run("unsorted LangSysTags rejected", func(t *testing.T) {
		data := makeLangSysScript("ZHH ", "ENG ", 32, 40)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 64); err == nil {
			t.Fatal("accepted unsorted GPOS LangSysTag records")
		}
	})

	t.Run("invalid unselected LangSys offset rejected", func(t *testing.T) {
		data := makeLangSysScript("ENG ", "FRA ", 32, 0xffff)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 64); err == nil {
			t.Fatal("accepted invalid offset in unselected GPOS LangSysRecord")
		}
	})

	t.Run("nonzero unselected LangSys lookupOrder rejected", func(t *testing.T) {
		data := makeLangSysScript("ENG ", "FRA ", 32, 40)
		binary.BigEndian.PutUint16(data[40:], 1)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 64); err == nil {
			t.Fatal("accepted nonzero lookupOrder in unselected GPOS LangSysRecord")
		}
	})

	t.Run("named LangSys aliases default offset rejected", func(t *testing.T) {
		data := makeLangSysScript("ENG ", "FRA ", 16, 40)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 64); err == nil {
			t.Fatal("accepted named GPOS LangSysRecord sharing default LangSys offset")
		}
	})

	t.Run("LangSys tables overlap rejected", func(t *testing.T) {
		data := makeLangSysScript("ENG ", "FRA ", 20, 40)
		// Extend the default LangSys through byte 31 so its body overlaps
		// the first named LangSys beginning at Script-relative offset 20.
		binary.BigEndian.PutUint16(data[28:], 2)
		binary.BigEndian.PutUint16(data[30:], 0)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 64); err == nil {
			t.Fatal("accepted overlapping GPOS LangSys tables")
		}
	})

	makeFeatureDirectory := func(firstTag, secondTag string, firstOffset, secondOffset uint16) []byte {
		data := make([]byte, 96)
		// One DFLT Script with a default LangSys selecting FeatureRecord 0.
		binary.BigEndian.PutUint16(data[0:], 1)
		copy(data[2:6], "DFLT")
		binary.BigEndian.PutUint16(data[6:], 8)
		binary.BigEndian.PutUint16(data[8:], 4)
		binary.BigEndian.PutUint16(data[10:], 0)
		binary.BigEndian.PutUint16(data[12:], 0)
		binary.BigEndian.PutUint16(data[14:], 0xffff)
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 0)
		// FeatureList at byte 32, with two records.
		binary.BigEndian.PutUint16(data[32:], 2)
		copy(data[34:38], firstTag)
		binary.BigEndian.PutUint16(data[38:], firstOffset)
		copy(data[40:44], secondTag)
		binary.BigEndian.PutUint16(data[44:], secondOffset)
		return data
	}

	t.Run("duplicate FeatureTag rejected", func(t *testing.T) {
		data := makeFeatureDirectory("kern", "kern", 14, 20)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted duplicate GPOS FeatureTag records")
		}
	})

	t.Run("unsorted FeatureTags rejected", func(t *testing.T) {
		data := makeFeatureDirectory("mark", "kern", 14, 20)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted unsorted GPOS FeatureTag records")
		}
	})

	t.Run("Feature offset into records rejected", func(t *testing.T) {
		data := makeFeatureDirectory("kern", "mark", 2, 20)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted GPOS Feature offset into FeatureRecord array")
		}
	})

	t.Run("invalid unselected Feature offset rejected", func(t *testing.T) {
		data := makeFeatureDirectory("kern", "mark", 14, 0xffff)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted invalid offset in unselected GPOS FeatureRecord")
		}
	})

	t.Run("shared Feature table offset rejected", func(t *testing.T) {
		data := makeFeatureDirectory("kern", "mark", 14, 14)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted GPOS FeatureRecords sharing one Feature table offset")
		}
	})

	t.Run("overlapping Feature tables rejected", func(t *testing.T) {
		data := makeFeatureDirectory("kern", "mark", 14, 20)
		binary.BigEndian.PutUint16(data[46+2:], 2)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted overlapping GPOS Feature tables")
		}
	})

	t.Run("truncated Feature lookup indices rejected", func(t *testing.T) {
		data := makeFeatureDirectory("kern", "mark", 14, 20)
		binary.BigEndian.PutUint16(data[46+2:], 3)
		if _, err := selectOpenTypePositioningFeatures(data[:53], 0, 32); err == nil {
			t.Fatal("accepted truncated GPOS Feature lookup-index array")
		}
	})

	t.Run("FeatureParams overlapping inline data rejected", func(t *testing.T) {
		data := makeFeatureDirectory("kern", "mark", 14, 20)
		binary.BigEndian.PutUint16(data[46:], 2)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted GPOS FeatureParams offset overlapping inline data")
		}
	})
}

func TestOpenTypeFeatureTableRejectsInvalidOffsets(t *testing.T) {
	makeFeatureList := func(relative uint16) []byte {
		data := make([]byte, 20)
		binary.BigEndian.PutUint16(data[0:], 1)
		copy(data[2:6], "kern")
		binary.BigEndian.PutUint16(data[6:], relative)
		return data
	}

	t.Run("offset overlaps FeatureRecord array", func(t *testing.T) {
		data := makeFeatureList(2)
		if _, err := openTypeFeatureTable(data, 0, 0); err == nil {
			t.Fatal("accepted Feature offset into FeatureRecord array")
		}
	})

	t.Run("offset points beyond table", func(t *testing.T) {
		data := makeFeatureList(0xffff)
		if _, err := openTypeFeatureTable(data, 0, 0); err == nil {
			t.Fatal("accepted out-of-bounds Feature offset")
		}
	})

	t.Run("truncated Feature header", func(t *testing.T) {
		data := makeFeatureList(8)
		binary.BigEndian.PutUint16(data[6:], 8)
		data = data[:11]
		if _, err := openTypeFeatureTable(data, 0, 0); err == nil {
			t.Fatal("accepted truncated Feature header")
		}
	})

	t.Run("valid Feature table", func(t *testing.T) {
		data := makeFeatureList(8)
		// Feature table starts at byte 8: FeatureParams=0,
		// LookupIndexCount=1, LookupListIndex[0]=3.
		copy(data[8:], []byte{0, 0, 0, 1, 0, 3})
		if got := data[8:14]; !bytes.Equal(got, []byte{0, 0, 0, 1, 0, 3}) {
			t.Fatalf("Feature table fixture bytes = %v", got)
		}
		feature, err := openTypeFeatureTable(data, 0, 0)
		if err != nil {
			t.Fatalf("resolve valid Feature table: %v", err)
		}
		if len(feature) < 6 || binary.BigEndian.Uint16(feature[2:4]) != 1 ||
			binary.BigEndian.Uint16(feature[4:6]) != 3 {
			t.Fatalf("resolved Feature table = %v", feature)
		}
	})
}

func TestOpenTypePositioningLookupListIdentity(t *testing.T) {
	lookups := []gposPairLookup{
		{lookupListIndex: 4, lookupFlag: 0x0001},
		{lookupListIndex: 1},
		{lookupListIndex: 4, lookupFlag: 0x0010},
		{lookupListIndex: 7},
	}
	got := gposLookupSubtables(lookups, 4)
	if len(got) != 2 {
		t.Fatalf("lookup 4 resolved to %d subtables, want 2", len(got))
	}
	if got[0].lookupListIndex != 4 || got[1].lookupListIndex != 4 {
		t.Fatalf("resolved subtables lost LookupList identity: %#v", got)
	}
	if got[0].lookupFlag != 0x0001 || got[1].lookupFlag != 0x0010 {
		t.Fatalf("resolved subtables lost LookupFlag metadata: %#v", got)
	}
	if other := gposLookupSubtables(lookups, 2); len(other) != 0 {
		t.Fatalf("unreferenced lookup unexpectedly resolved: %#v", other)
	}
}


func TestOpenTypeGPOSContextLookupWorklist(t *testing.T) {
	queue := []int{2}
	seen := map[int]bool{2: true}
	rules := []gposContextRule{
		{Records: []gposLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 5},
			{SequenceIndex: 1, LookupListIndex: 1},
			{SequenceIndex: 0, LookupListIndex: 5},
		}},
		{Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 3}}},
	}
	queue = appendGPOSContextLookupReferences(queue, seen, rules)
	want := []int{2, 5, 1, 3}
	if len(queue) != len(want) {
		t.Fatalf("lookup worklist = %v, want %v", queue, want)
	}
	for i := range want {
		if queue[i] != want[i] {
			t.Fatalf("lookup worklist = %v, want %v", queue, want)
		}
	}
	// A second pass models a referenced contextual lookup that points back
	// to an already scheduled lookup; the seen set prevents worklist cycles.
	queue = appendGPOSContextLookupReferences(queue, seen, []gposContextRule{
		{Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 2}}},
	})
	if len(queue) != len(want) {
		t.Fatalf("cyclic reference expanded lookup worklist: %v", queue)
	}
}


func TestOpenTypeGPOSContextualRecordsTargetSequenceIndex(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 10, HasGlyph: true, Advance: 10},
		{GlyphID: 20, HasGlyph: true, Advance: 10},
		{GlyphID: 30, HasGlyph: true, Advance: 10},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			featureSelected: true,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}, {20}, {30}},
				Records: []gposLookupRecord{
					{SequenceIndex: 1, LookupListIndex: 1},
					{SequenceIndex: 2, LookupListIndex: 2},
				},
			}},
		},
		{
			lookupListIndex: 1,
			single: map[uint16]gposPairAdjustment{
				20: {XPlacement: 7},
			},
		},
		{
			lookupListIndex: 2,
			single: map[uint16]gposPairAdjustment{
				30: {XPlacement: 4},
			},
		},
	}
	if err := applyGPOSContextualRecords(clusters, lookups, 1); err != nil {
		t.Fatal(err)
	}
	if clusters[0].XOffset != 0 || clusters[1].XOffset != 7 || clusters[2].XOffset != 4 {
		t.Fatalf("contextual SinglePos escaped SequenceIndex targets: offsets = [%v %v %v]", clusters[0].XOffset, clusters[1].XOffset, clusters[2].XOffset)
	}

	// A failed context match must not dispatch its referenced lookup.
	clusters[0].GlyphID = 11
	clusters[1].XOffset = 0
	if err := applyGPOSContextualRecords(clusters, lookups, 1); err != nil {
		t.Fatal(err)
	}
	if clusters[1].XOffset != 0 {
		t.Fatalf("nonmatching context applied referenced SinglePos: offset = %v", clusters[1].XOffset)
	}
}

func TestOpenTypeGPOSContextualPairLookupTargetsSequenceIndex(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 10, HasGlyph: true, Advance: 10},
		{GlyphID: 20, HasGlyph: true, Advance: 10},
		{GlyphID: 30, HasGlyph: true, Advance: 10},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			featureSelected: true,
			chainedContextual: []gposContextRule{{
				Input: [][]uint16{{10}, {20}},
				Records: []gposLookupRecord{{SequenceIndex: 1, LookupListIndex: 2}},
			}},
		},
		{
			lookupListIndex: 2,
			format1: map[uint32]gposPairAdjustment{
				uint32(20)<<16 | uint32(30): {XAdvance: 4, SecondXPlacement: 3},
			},
		},
	}
	if err := applyGPOSContextualRecords(clusters, lookups, 1); err != nil {
		t.Fatal(err)
	}
	if clusters[0].Advance != 10 || clusters[1].Advance != 14 || clusters[2].XOffset != 3 {
		t.Fatalf("contextual PairPos targeted wrong clusters: %#v", clusters)
	}
}

func TestOpenTypeGPOSContextualUnsupportedLookupFailsExplicitly(t *testing.T) {
	clusters := []ShapedCluster{{GlyphID: 10, HasGlyph: true, Advance: 10}}
	lookups := []gposPairLookup{
		{lookupListIndex: 1, unsupported: true},
	}
	err := applyGPOSReferencedLookupAt(clusters, lookups, 1, 0, 1, make(map[gposContextualExecutionKey]bool), 0)
	if err == nil || err.Error() != "goheadless: contextual GPOS lookup 1 has an unsupported lookup type" {
		t.Fatalf("unsupported contextual lookup error = %v, want explicit unsupported lookup type error", err)
	}
	if clusters[0].XOffset != 0 || clusters[0].Advance != 10 {
		t.Fatalf("unsupported contextual lookup changed glyph positioning: %#v", clusters[0])
	}
}

func TestOpenTypeGPOSContextualLookupAcceptsRightToLeftFlagForSinglePos(t *testing.T) {
	clusters := []ShapedCluster{{GlyphID: 10, HasGlyph: true, Advance: 10}}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			featureSelected: true,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
			}},
		},
		// RightToLeft is a defined LookupFlag bit. It affects cursive
		// attachment direction, not whether SinglePos may be executed.
		{lookupListIndex: 1, lookupFlag: 0x0001, single: map[uint16]gposPairAdjustment{10: {XPlacement: 5}}},
	}
	if err := applyGPOSContextualRecords(clusters, lookups, 1); err != nil {
		t.Fatalf("valid RightToLeft flag rejected for SinglePos: %v", err)
	}
	if clusters[0].XOffset != 5 {
		t.Fatalf("contextual SinglePos XOffset = %v, want 5", clusters[0].XOffset)
	}
}


func TestOpenTypeGPOSContextualRecordsDoNotPartiallyApplyOnError(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 10, HasGlyph: true, Advance: 10},
		{GlyphID: 20, HasGlyph: true, Advance: 10},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}, {20}},
				Records: []gposLookupRecord{
					{SequenceIndex: 1, LookupListIndex: 1},
					{SequenceIndex: 1, LookupListIndex: 99},
				},
			}},
		},
		{lookupListIndex: 1, single: map[uint16]gposPairAdjustment{20: {XPlacement: 7}}},
	}
	before := append([]ShapedCluster(nil), clusters...)
	matched, _, err := applyGPOSContextualLookupAt(clusters, lookups, 0, 0, 1, make(map[gposContextualExecutionKey]bool), 0)
	if matched {
		t.Fatal("failed contextual lookup reported a successful match")
	}
	if err == nil {
		t.Fatal("expected missing referenced lookup error")
	}
	for i := range clusters {
		if clusters[i].XOffset != before[i].XOffset || clusters[i].YOffset != before[i].YOffset || clusters[i].Advance != before[i].Advance {
			t.Fatalf("failed contextual lookup partially changed clusters: got %+v, want %+v", clusters, before)
		}
	}
}

func TestOpenTypeGPOSNestedContextualRecordsRollbackWithParent(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 10, HasGlyph: true, Advance: 10},
		{GlyphID: 20, HasGlyph: true, Advance: 10},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}, {20}},
				Records: []gposLookupRecord{
					{SequenceIndex: 1, LookupListIndex: 1},
					{SequenceIndex: 1, LookupListIndex: 99},
				},
			}},
		},
		{
			lookupListIndex: 1,
			contextual: []gposContextRule{{
				Input: [][]uint16{{20}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 2}},
			}},
		},
		{lookupListIndex: 2, single: map[uint16]gposPairAdjustment{20: {XPlacement: 11}}},
	}
	matched, _, err := applyGPOSContextualLookupAt(clusters, lookups, 0, 0, 1, make(map[gposContextualExecutionKey]bool), 0)
	if matched {
		t.Fatal("failed parent contextual lookup reported a successful match")
	}
	if err == nil {
		t.Fatal("expected parent contextual lookup to fail on missing later reference")
	}
	for i := range clusters {
		if clusters[i].XOffset != 0 || clusters[i].YOffset != 0 || clusters[i].Advance != 10 {
			t.Fatalf("nested contextual change escaped failed parent transaction: %+v", clusters)
		}
	}
}

func TestOpenTypeGPOSContextualRecordsRejectInvalidSequenceWithoutPartialApply(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 10, HasGlyph: true, Advance: 10},
		{GlyphID: 20, HasGlyph: true, Advance: 10},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}, {20}},
				Records: []gposLookupRecord{
					{SequenceIndex: 1, LookupListIndex: 1},
					{SequenceIndex: 2, LookupListIndex: 1},
				},
			}},
		},
		{lookupListIndex: 1, single: map[uint16]gposPairAdjustment{20: {XPlacement: 7}}},
	}
	matched, _, err := applyGPOSContextualLookupAt(clusters, lookups, 0, 0, 1, make(map[gposContextualExecutionKey]bool), 0)
	if matched {
		t.Fatal("invalid contextual sequence reported a successful match")
	}
	if err == nil {
		t.Fatal("expected out-of-range SequenceIndex error")
	}
	for i := range clusters {
		if clusters[i].XOffset != 0 || clusters[i].YOffset != 0 || clusters[i].Advance != 10 {
			t.Fatalf("invalid SequenceIndex partially changed clusters: %+v", clusters)
		}
	}
}

func TestOpenTypeGPOSContextualRecordsAccumulateRepeatedTargetLookups(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 10, HasGlyph: true, Advance: 10},
		{GlyphID: 20, HasGlyph: true, Advance: 10},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			featureSelected: true,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}, {20}},
				Records: []gposLookupRecord{
					{SequenceIndex: 1, LookupListIndex: 1},
					{SequenceIndex: 1, LookupListIndex: 2},
					// A repeated reference is a separate invocation, not a
					// duplicate to be deduplicated by target or lookup index.
					{SequenceIndex: 1, LookupListIndex: 1},
				},
			}},
		},
		{lookupListIndex: 1, single: map[uint16]gposPairAdjustment{20: {XPlacement: 2}}},
		{lookupListIndex: 2, single: map[uint16]gposPairAdjustment{20: {XPlacement: 5}}},
	}
	if err := applyGPOSContextualRecords(clusters, lookups, 1); err != nil {
		t.Fatalf("apply repeated contextual records: %v", err)
	}
	if got, want := clusters[1].XOffset, float64(9); got != want {
		t.Fatalf("repeated SequenceIndex target accumulated offset = %v, want %v", got, want)
	}
	if clusters[0].XOffset != 0 {
		t.Fatalf("repeated target records modified the wrong glyph: %+v", clusters)
	}
}

func TestOpenTypeGPOSContextualLookupUsesFirstMatchingSubtable(t *testing.T) {
	clusters := []ShapedCluster{{GlyphID: 10, HasGlyph: true, Advance: 10}}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			featureSelected: true,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
			}},
		},
		{
			lookupListIndex: 0,
			featureSelected: true,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 2}},
			}},
		},
		{lookupListIndex: 1, single: map[uint16]gposPairAdjustment{10: {XPlacement: 2}}},
		{lookupListIndex: 2, single: map[uint16]gposPairAdjustment{10: {XPlacement: 9}}},
	}
	if err := applyGPOSContextualRecords(clusters, lookups, 1); err != nil {
		t.Fatal(err)
	}
	if clusters[0].XOffset != 2 {
		t.Fatalf("later contextual subtable also applied: offset = %v, want 2", clusters[0].XOffset)
	}
}


func TestOpenTypeGPOSContextualLookupAdvancesPastMatchedInputButNotLookahead(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 10, HasGlyph: true},
		{GlyphID: 11, HasGlyph: true},
		{GlyphID: 12, HasGlyph: true},
	}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			contextual: []gposContextRule{
				{
					Input:   [][]uint16{{11}, {12}},
					Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 2}},
				},
				{
					Input:   [][]uint16{{12}},
					Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 3}},
				},
			},
			chainedContextual: []gposContextRule{{
				Input:     [][]uint16{{10}, {11}},
				Lookahead: [][]uint16{{12}},
				Records:   []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
			}},
		},
		{lookupListIndex: 1, single: map[uint16]gposPairAdjustment{10: {XPlacement: 2}}},
		{lookupListIndex: 2, single: map[uint16]gposPairAdjustment{11: {XPlacement: 9}}},
		{lookupListIndex: 3, single: map[uint16]gposPairAdjustment{12: {XPlacement: 5}}},
	}
	if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
		t.Fatalf("apply contextual lookup with overlapping input: %v", err)
	}
	if clusters[0].XOffset != 2 {
		t.Fatalf("first input adjustment = %v, want 2", clusters[0].XOffset)
	}
	if clusters[1].XOffset != 0 {
		t.Fatalf("overlapping rule reprocessed a glyph in the matched input: offset=%v, want 0", clusters[1].XOffset)
	}
	if clusters[2].XOffset != 5 {
		t.Fatalf("lookahead glyph was not eligible as the next lookup start: offset=%v, want 5", clusters[2].XOffset)
	}
}

func TestOpenTypeGPOSContextLookupFlagsDoNotFilterCurrentGlyph(t *testing.T) {
	gdef := &gposGlyphDefinition{glyphClasses: []uint16{1, 3, 3, 2}}
	clusters := []ShapedCluster{
		{GlyphID: 1, HasGlyph: true},
		{GlyphID: 2, HasGlyph: true},
		{GlyphID: 0, HasGlyph: true},
	}
	lookup := gposPairLookup{lookupFlag: 0x0008, glyphDefinition: gdef}
	rule := gposContextRule{Input: [][]uint16{{1}, {0}}}
	indices, matched := matchOpenTypeContextRuleWithLookup(clusters, 0, rule, &lookup)
	if !matched {
		t.Fatal("IgnoreMarks incorrectly filtered the current mark glyph")
	}
	if len(indices) != 2 || indices[0] != 0 || indices[1] != 2 {
		t.Fatalf("lookup-visible input indices = %v, want [0 2]", indices)
	}

	baseLookup := gposPairLookup{lookupFlag: 0x0002, glyphDefinition: gdef}
	baseRule := gposContextRule{Input: [][]uint16{{0}, {1}}}
	baseClusters := []ShapedCluster{
		{GlyphID: 0, HasGlyph: true},
		{GlyphID: 1, HasGlyph: true},
	}
	baseIndices, baseMatched := matchOpenTypeContextRuleWithLookup(baseClusters, 0, baseRule, &baseLookup)
	if !baseMatched || len(baseIndices) != 2 || baseIndices[0] != 0 || baseIndices[1] != 1 {
		t.Fatalf("IgnoreBaseGlyphs must preserve the current base glyph: indices=%v matched=%v", baseIndices, baseMatched)
	}
}

func TestOpenTypeGPOSNestedLookupUsesItsOwnLookupFlag(t *testing.T) {
	gdef := &gposGlyphDefinition{glyphClasses: []uint16{3, 3, 1}}
	newLookups := func(nestedFlag uint16) []gposPairLookup {
		return []gposPairLookup{
			{
				lookupListIndex: 0,
				lookupFlag: 0x0008, // Parent ignores marks while matching other input positions.
				glyphDefinition: gdef,
				contextual: []gposContextRule{{
					Input: [][]uint16{{1}, {2}},
					Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
				}},
			},
			{
				lookupListIndex: 1,
				lookupFlag: nestedFlag,
				glyphDefinition: gdef,
				single: map[uint16]gposPairAdjustment{1: {XPlacement: 7}},
			},
		}
	}
	clusters := []ShapedCluster{{GlyphID: 1, HasGlyph: true}, {GlyphID: 2, HasGlyph: true}}
	if err := applyGPOSContextualLookup(clusters, newLookups(0), 0, 1); err != nil {
		t.Fatal(err)
	}
	if clusters[0].XOffset != 7 {
		t.Fatalf("parent IgnoreMarks leaked into nested lookup: offset=%v, want 7", clusters[0].XOffset)
	}

	clusters = []ShapedCluster{{GlyphID: 1, HasGlyph: true}, {GlyphID: 2, HasGlyph: true}}
	if err := applyGPOSContextualLookup(clusters, newLookups(0x0008), 0, 1); err != nil {
		t.Fatal(err)
	}
	if clusters[0].XOffset != 0 {
		t.Fatalf("nested IgnoreMarks was not applied independently: offset=%v, want 0", clusters[0].XOffset)
	}
}

func TestOpenTypeGPOSContextualLookupExecutesAttachmentLookupsAtTarget(t *testing.T) {
	anchor := func(x, y int16) *gposMarkBaseAnchor { return &gposMarkBaseAnchor{X: x, Y: y} }
	tests := []struct {
		name string
		clusters []ShapedCluster
		lookup gposPairLookup
		wantX, wantY float64
		checkIndex int
		target int
	}{
		{
			name: "MarkToBase",
			clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 5}, {GlyphID: 2, HasGlyph: true, Advance: 3}},
			lookup: gposPairLookup{markBase: &gposMarkBaseLookup{
				marks: map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: *anchor(1, 2)}},
				bases: map[uint16][]*gposMarkBaseAnchor{1: {anchor(5, 10)}},
			}},
			wantX: -1, wantY: 8, checkIndex: 1, target: 1,
		},
		{
			name: "MarkToLigature",
			clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 5, LigatureComponents: []string{"f", "i"}}, {GlyphID: 2, HasGlyph: true, Advance: 3}},
			lookup: gposPairLookup{markLigature: &gposMarkLigatureLookup{
				marks: map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: *anchor(1, 2)}},
				ligatures: map[uint16]gposMarkLigatureAttach{1: {Components: [][]*gposMarkBaseAnchor{{anchor(3, 4)}, {anchor(7, 12)}}}},
			}},
			wantX: 1, wantY: 10, checkIndex: 1, target: 1,
		},
		{
			name: "MarkToMark",
			clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 5}, {GlyphID: 2, HasGlyph: true, Advance: 3}},
			lookup: gposPairLookup{markMark: &gposMarkMarkLookup{
				marks: map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: *anchor(1, 2)}},
				mark2: map[uint16][]*gposMarkBaseAnchor{1: {anchor(5, 10)}},
			}},
			wantX: -1, wantY: 8, checkIndex: 1, target: 1,
		},
		{
			name: "CursivePos",
			clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 5}, {GlyphID: 2, HasGlyph: true, Advance: 3}},
			lookup: gposPairLookup{cursive: &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
				1: {Exit: anchor(2, 4)}, 2: {Entry: anchor(1, 1)},
			}}},
			wantX: 6, wantY: 3, checkIndex: 1, target: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := applyGPOSReferencedLookupAt(tt.clusters, []gposPairLookup{tt.lookup}, 0, tt.target, 1, make(map[gposContextualExecutionKey]bool), 0); err != nil {
				t.Fatalf("execute referenced attachment lookup: %v", err)
			}
			got := tt.clusters[tt.checkIndex]
			if got.XOffset != tt.wantX || got.YOffset != tt.wantY {
				t.Fatalf("attachment offsets = (%v, %v), want (%v, %v); clusters=%+v", got.XOffset, got.YOffset, tt.wantX, tt.wantY, tt.clusters)
			}
		})
	}
}

func TestOpenTypeGPOSNestedContextualLookupExecutesReferencedSinglePos(t *testing.T) {
	clusters := []ShapedCluster{{GlyphID: 10, HasGlyph: true, Advance: 10}}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			featureSelected: true,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
			}},
		},
		{
			lookupListIndex: 1,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 2}},
			}},
		},
		{lookupListIndex: 2, single: map[uint16]gposPairAdjustment{10: {XPlacement: 6}}},
	}
	if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
		t.Fatal(err)
	}
	if clusters[0].XOffset != 6 {
		t.Fatalf("nested contextual SinglePos was not applied: offset = %v, want 6", clusters[0].XOffset)
	}
}

func TestOpenTypeGPOSContextualLookupCycleRejected(t *testing.T) {
	clusters := []ShapedCluster{{GlyphID: 10, HasGlyph: true, Advance: 10}}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			featureSelected: true,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 0}},
			}},
		},
	}
	if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err == nil {
		t.Fatal("cyclic contextual lookup unexpectedly executed")
	}
	if clusters[0].XOffset != 0 {
		t.Fatalf("cyclic contextual lookup changed positioning: %v", clusters[0].XOffset)
	}
}

func TestOpenTypeGPOSContextualLookupDepthLimit(t *testing.T) {
	clusters := []ShapedCluster{{GlyphID: 10, HasGlyph: true, Advance: 10}}
	lookups := make([]gposPairLookup, maxGPOSContextualLookupDepth+2)
	for i := range lookups {
		lookups[i] = gposPairLookup{
			lookupListIndex: i,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: uint16(i + 1)}},
			}},
		}
	}
	lookups[len(lookups)-1] = gposPairLookup{
		lookupListIndex: len(lookups)-1,
		single: map[uint16]gposPairAdjustment{10: {XPlacement: 1}},
	}
	if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err == nil {
		t.Fatal("excessively deep contextual lookup unexpectedly executed")
	}
	if clusters[0].XOffset != 0 {
		t.Fatalf("depth-limited contextual lookup changed positioning: %v", clusters[0].XOffset)
	}
}


func TestOpenTypeGPOSNestedContextualLookupFallsThroughUnmatchedSubtable(t *testing.T) {
	clusters := []ShapedCluster{{GlyphID: 10, HasGlyph: true, Advance: 10}}
	lookups := []gposPairLookup{
		{
			lookupListIndex: 0,
			featureSelected: true,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 1}},
			}},
		},
		{
			lookupListIndex: 1,
			contextual: []gposContextRule{{
				Input: [][]uint16{{11}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 3}},
			}},
		},
		{
			lookupListIndex: 1,
			contextual: []gposContextRule{{
				Input: [][]uint16{{10}},
				Records: []gposLookupRecord{{SequenceIndex: 0, LookupListIndex: 2}},
			}},
		},
		{lookupListIndex: 2, single: map[uint16]gposPairAdjustment{10: {XPlacement: 8}}},
		{lookupListIndex: 3, single: map[uint16]gposPairAdjustment{10: {XPlacement: 3}}},
	}
	if err := applyGPOSContextualLookup(clusters, lookups, 0, 1); err != nil {
		t.Fatal(err)
	}
	if clusters[0].XOffset != 8 {
		t.Fatalf("nested lookup did not continue to its first matching subtable: offset = %v, want 8", clusters[0].XOffset)
	}
}


func TestOpenTypeGPOSMarkFilteringSetMetadata(t *testing.T) {
	lookup := []byte{0, 0, 0, 0x10, 0, 1, 0, 8, 0, 7}
	set, err := parseGPOSMarkFilteringSet(lookup, 0x0010, 1)
	if err != nil {
		t.Fatal(err)
	}
	if set != 7 {
		t.Fatalf("MarkFilteringSet = %d, want 7", set)
	}
	if _, err := parseGPOSMarkFilteringSet(lookup[:9], 0x0010, 1); err == nil {
		t.Fatal("truncated MarkFilteringSet unexpectedly accepted")
	}
	if set, err := parseGPOSMarkFilteringSet(lookup, 0, 1); err != nil || set != 0 {
		t.Fatalf("lookup without UseMarkFilteringSet returned (%d, %v), want (0, nil)", set, err)
	}
}


func TestOpenTypeGDEFParsesGlyphAndMarkAttachmentClasses(t *testing.T) {
	// GDEF 1.2: GlyphClassDef (format 1), MarkAttachClassDef (format 2),
	// and one MarkGlyphSet Coverage (format 1).
	data := make([]byte, 50)
	binary.BigEndian.PutUint16(data[0:], 1)
	binary.BigEndian.PutUint16(data[2:], 2)
	binary.BigEndian.PutUint16(data[4:], 14)
	binary.BigEndian.PutUint16(data[10:], 24)
	binary.BigEndian.PutUint16(data[12:], 34)

	// GlyphClassDef: glyph 3 -> base, glyph 4 -> mark.
	binary.BigEndian.PutUint16(data[14:], 1)
	binary.BigEndian.PutUint16(data[16:], 3)
	binary.BigEndian.PutUint16(data[18:], 2)
	binary.BigEndian.PutUint16(data[20:], 1)
	binary.BigEndian.PutUint16(data[22:], 3)

	// MarkAttachClassDef: glyphs 5-6 -> attachment class 7.
	binary.BigEndian.PutUint16(data[24:], 2)
	binary.BigEndian.PutUint16(data[26:], 1)
	binary.BigEndian.PutUint16(data[28:], 5)
	binary.BigEndian.PutUint16(data[30:], 6)
	binary.BigEndian.PutUint16(data[32:], 7)

	// MarkGlyphSetsDef: one Coverage at relative offset 8, containing 4, 5.
	binary.BigEndian.PutUint16(data[34:], 1)
	binary.BigEndian.PutUint16(data[36:], 1)
	binary.BigEndian.PutUint32(data[38:], 8)
	binary.BigEndian.PutUint16(data[42:], 1)
	binary.BigEndian.PutUint16(data[44:], 2)
	binary.BigEndian.PutUint16(data[46:], 4)
	binary.BigEndian.PutUint16(data[48:], 5)

	gdef, err := parseOpenTypeGDEF(data, 8)
	if err != nil {
		t.Fatalf("parse GDEF: %v", err)
	}
	if gdef.glyphClasses[3] != 1 || gdef.glyphClasses[4] != 3 || gdef.glyphClasses[2] != 0 {
		t.Fatalf("unexpected GDEF glyph classes: %v", gdef.glyphClasses)
	}
	if gdef.markAttachClasses[5] != 7 || gdef.markAttachClasses[6] != 7 || gdef.markAttachClasses[4] != 0 {
		t.Fatalf("unexpected GDEF mark attachment classes: %v", gdef.markAttachClasses)
	}
	if len(gdef.markGlyphSets) != 1 || !gdefMarkGlyphSetContains(gdef, 0, 4) || !gdefMarkGlyphSetContains(gdef, 0, 5) || gdefMarkGlyphSetContains(gdef, 0, 6) {
		t.Fatalf("unexpected GDEF mark glyph sets: %#v", gdef.markGlyphSets)
	}
}

func TestOpenTypeGDEFRejectsInvalidGlyphClassesAndMarkSets(t *testing.T) {
	valid := make([]byte, 22)
	binary.BigEndian.PutUint16(valid[0:], 1)
	binary.BigEndian.PutUint16(valid[2:], 0)
	binary.BigEndian.PutUint16(valid[4:], 12)
	binary.BigEndian.PutUint16(valid[12:], 1)
	binary.BigEndian.PutUint16(valid[14:], 0)
	binary.BigEndian.PutUint16(valid[16:], 1)
	binary.BigEndian.PutUint16(valid[18:], 5)
	if _, err := parseOpenTypeGDEF(valid, 8); err == nil {
		t.Fatal("accepted GDEF GlyphClassDef class value 5")
	}

	sets := []byte{
		0, 1, 0, 2, // Format 1, two sets.
		0, 0, 0, 12, 0, 0, 0, 12, // Duplicate relative Coverage offsets.
		0, 1, 0, 1, 0, 3, // One-glyph Coverage.
	}
	if _, err := parseOpenTypeGDEFMarkGlyphSets(sets, 8); err == nil {
		t.Fatal("accepted duplicate GDEF MarkGlyphSet Coverage offsets")
	}
	outOfRange := []byte{
		0, 1, 0, 1, 0, 0, 0, 8, // One set, Coverage at offset 8.
		0, 1, 0, 1, 0, 8, // Coverage contains glyph 8, outside glyphCount 8.
	}
	if _, err := parseOpenTypeGDEFMarkGlyphSets(outOfRange, 8); err == nil {
		t.Fatal("accepted GDEF MarkGlyphSet Coverage glyph outside font")
	}
}


func TestOpenTypeGSUBLookupFlagValidationUsesGDEF(t *testing.T) {
	gdef := &gposGlyphDefinition{
		glyphClasses: []uint16{1, 3},
		markAttachClasses: []uint16{0, 2},
		markGlyphSets: [][]uint16{{1}},
		hasGlyphClassDef: true,
		hasMarkAttachClassDef: true,
	}
	for _, flag := range []uint16{0, 0x0001, 0x0002, 0x0004, 0x0008, 0x0010, 0x0200} {
		set := uint16(0)
		if flag&0x0010 != 0 {
			if err := validateOpenTypeLookupFlag("GSUB", flag, set, gdef); err != nil {
				t.Fatalf("valid GSUB LookupFlag 0x%04x rejected: %v", flag, err)
			}
			continue
		}
		if err := validateOpenTypeLookupFlag("GSUB", flag, set, gdef); err != nil {
			t.Fatalf("valid GSUB LookupFlag 0x%04x rejected: %v", flag, err)
		}
	}
	if err := validateOpenTypeLookupFlag("GSUB", 0x0020, 0, gdef); err == nil {
		t.Fatal("accepted reserved GSUB LookupFlag bit")
	}
	if err := validateOpenTypeLookupFlag("GSUB", 0x0002, 0, &gposGlyphDefinition{}); err == nil {
		t.Fatal("accepted IgnoreBaseGlyphs without GDEF GlyphClassDef")
	}
	if err := validateOpenTypeLookupFlag("GSUB", 0x0100, 0, &gposGlyphDefinition{}); err == nil {
		t.Fatal("accepted MarkAttachmentType without GDEF MarkAttachClassDef")
	}
	if err := validateOpenTypeLookupFlag("GSUB", 0x0010, 1, gdef); err == nil {
		t.Fatal("accepted out-of-range GSUB MarkFilteringSet")
	}
	if err := validateOpenTypeLookupFlag("GSUB", 0x0010, 0, nil); err == nil {
		t.Fatal("accepted GSUB UseMarkFilteringSet without GDEF")
	}
}

func TestSFNTShaperAppliesGSUBLookupFlagsFromFontTables(t *testing.T) {
	// Build a minimal GSUB 1.0 table with one ContextSubst format-3 lookup.
	// IgnoreMarks must let the rule match glyphs 0 and 1 across glyph 2, and
	// the nested SingleSubst must replace glyph 1 with glyph 4.
	gsub := make([]byte, 106)
	binary.BigEndian.PutUint32(gsub[0:], 0x00010000)
	binary.BigEndian.PutUint16(gsub[4:], 10) // ScriptList
	binary.BigEndian.PutUint16(gsub[6:], 30) // FeatureList
	binary.BigEndian.PutUint16(gsub[8:], 44) // LookupList
	binary.BigEndian.PutUint16(gsub[10:], 1)
	copy(gsub[12:16], "DFLT")
	binary.BigEndian.PutUint16(gsub[16:], 8)
	binary.BigEndian.PutUint16(gsub[18:], 4) // Script default LangSys
	binary.BigEndian.PutUint16(gsub[22:], 0) // lookupOrder
	binary.BigEndian.PutUint16(gsub[24:], 0xffff) // No required feature
	binary.BigEndian.PutUint16(gsub[26:], 1)
	binary.BigEndian.PutUint16(gsub[28:], 0)
	binary.BigEndian.PutUint16(gsub[30:], 1)
	copy(gsub[32:36], "rlig")
	binary.BigEndian.PutUint16(gsub[36:], 8)
	binary.BigEndian.PutUint16(gsub[40:], 1)
	binary.BigEndian.PutUint16(gsub[42:], 0)
	binary.BigEndian.PutUint16(gsub[44:], 2)
	binary.BigEndian.PutUint16(gsub[46:], 6)
	binary.BigEndian.PutUint16(gsub[48:], 40) // Second lookup offset
	binary.BigEndian.PutUint16(gsub[50:], 5) // ContextSubst lookup
	binary.BigEndian.PutUint16(gsub[52:], 0x0008) // IgnoreMarks
	binary.BigEndian.PutUint16(gsub[54:], 1)
	binary.BigEndian.PutUint16(gsub[56:], 8)
	binary.BigEndian.PutUint16(gsub[58:], 3) // ContextSubst format 3
	binary.BigEndian.PutUint16(gsub[60:], 2) // Two input glyphs
	binary.BigEndian.PutUint16(gsub[62:], 1) // One SubstLookupRecord
	binary.BigEndian.PutUint16(gsub[64:], 14)
	binary.BigEndian.PutUint16(gsub[66:], 20)
	binary.BigEndian.PutUint16(gsub[68:], 1) // Apply to second input glyph
	binary.BigEndian.PutUint16(gsub[70:], 1) // Nested lookup 1
	binary.BigEndian.PutUint16(gsub[72:], 1) // First Coverage: glyph 0
	binary.BigEndian.PutUint16(gsub[74:], 1)
	binary.BigEndian.PutUint16(gsub[76:], 0)
	binary.BigEndian.PutUint16(gsub[78:], 1) // Second Coverage: glyph 1
	binary.BigEndian.PutUint16(gsub[80:], 1)
	binary.BigEndian.PutUint16(gsub[82:], 1)
	binary.BigEndian.PutUint16(gsub[84:], 1) // Nested SingleSubst lookup
	binary.BigEndian.PutUint16(gsub[86:], 0)
	binary.BigEndian.PutUint16(gsub[88:], 1)
	binary.BigEndian.PutUint16(gsub[90:], 8)
	binary.BigEndian.PutUint16(gsub[92:], 2) // SingleSubst format 2
	binary.BigEndian.PutUint16(gsub[94:], 8)
	binary.BigEndian.PutUint16(gsub[96:], 1)
	binary.BigEndian.PutUint16(gsub[98:], 4) // Substitute glyph 4
	binary.BigEndian.PutUint16(gsub[100:], 1) // Coverage format 1
	binary.BigEndian.PutUint16(gsub[102:], 1)
	binary.BigEndian.PutUint16(gsub[104:], 1)

	// GDEF 1.0 GlyphClassDef: glyphs 0-1 are bases; glyph 2 is a mark.
	gdef := make([]byte, 28)
	binary.BigEndian.PutUint32(gdef[0:], 0x00010000)
	binary.BigEndian.PutUint16(gdef[4:], 12)
	binary.BigEndian.PutUint16(gdef[12:], 2) // ClassDef format 2
	binary.BigEndian.PutUint16(gdef[14:], 2)
	binary.BigEndian.PutUint16(gdef[16:], 0)
	binary.BigEndian.PutUint16(gdef[18:], 1)
	binary.BigEndian.PutUint16(gdef[20:], 1)
	binary.BigEndian.PutUint16(gdef[22:], 2)
	binary.BigEndian.PutUint16(gdef[24:], 2)
	binary.BigEndian.PutUint16(gdef[26:], 3)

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

	fontData := make([]byte, 0, len(gsub)+len(gdef)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: fontData, tables: tables}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "mark", HasGlyph: true}, // Ignored mark must remain in output.
		{GlyphID: 1, Text: "b", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply ordered GSUB contextual lookup with font GDEF: %v", err)
	}
	if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 0 ||
		shaped.Clusters[1].GlyphID != 2 || shaped.Clusters[1].Text != "mark" ||
		shaped.Clusters[2].GlyphID != 4 {
		t.Fatalf("GDEF-filtered GSUB result = %#v, want glyphs [0 2 4] with mark preserved", shaped.Clusters)
	}
}

func TestOpenTypeGPOSLookupFlagValidationUsesGDEF(t *testing.T) {
	gdef := &gposGlyphDefinition{markGlyphSets: [][]uint16{{1, 3, 5}}}
	if err := validateGPOSLookupFlag(0x0010, 0, gdef); err != nil {
		t.Fatalf("valid MarkFilteringSet reference rejected: %v", err)
	}
	if !gdefMarkGlyphSetContains(gdef, 0, 3) || gdefMarkGlyphSetContains(gdef, 0, 4) {
		t.Fatal("GDEF MarkGlyphSet membership lookup returned an incorrect result")
	}
	if err := validateGPOSLookupFlag(0x0010, 1, gdef); err == nil {
		t.Fatal("accepted out-of-range MarkFilteringSet index")
	}
	if err := validateGPOSLookupFlag(0x0010, 0, nil); err == nil {
		t.Fatal("accepted UseMarkFilteringSet without GDEF")
	}
	if err := validateGPOSLookupFlag(0x0020, 0, gdef); err == nil {
		t.Fatal("accepted reserved GPOS LookupFlag bit")
	}
	if err := validateGPOSLookupFlag(0x0001, 0, nil); err != nil {
		t.Fatalf("rejected defined RightToLeft LookupFlag bit: %v", err)
	}

	if err := validateGPOSLookupFlag(0x0002, 0, &gposGlyphDefinition{}); err == nil {
		t.Fatal("accepted IgnoreBaseGlyphs without GDEF GlyphClassDef")
	}
	if err := validateGPOSLookupFlag(0x0100, 0, &gposGlyphDefinition{}); err == nil {
		t.Fatal("accepted MarkAttachmentType without GDEF MarkAttachClassDef")
	}
	if err := validateGPOSLookupFlag(0x0002, 0, &gposGlyphDefinition{hasGlyphClassDef: true}); err != nil {
		t.Fatalf("rejected IgnoreBaseGlyphs with GDEF GlyphClassDef: %v", err)
	}
	if err := validateGPOSLookupFlag(0x0100, 0, &gposGlyphDefinition{hasMarkAttachClassDef: true}); err != nil {
		t.Fatalf("rejected MarkAttachmentType with GDEF MarkAttachClassDef: %v", err)
	}
}

func TestOpenTypeGPOSLookupFlagFiltersGlyphs(t *testing.T) {
	gdef := &gposGlyphDefinition{
		glyphClasses:      []uint16{1, 2, 3, 3, 3, 4},
		markAttachClasses: []uint16{0, 0, 1, 2, 1, 0},
		markGlyphSets:     [][]uint16{{2, 4}},
	}
	tests := []struct {
		name string
		lookup gposPairLookup
		glyph uint16
		want bool
	}{
		{name: "ignore base", lookup: gposPairLookup{lookupFlag: 0x0002, glyphDefinition: gdef}, glyph: 0, want: true},
		{name: "ignore ligature", lookup: gposPairLookup{lookupFlag: 0x0004, glyphDefinition: gdef}, glyph: 1, want: true},
		{name: "ignore marks", lookup: gposPairLookup{lookupFlag: 0x0008, glyphDefinition: gdef}, glyph: 2, want: true},
		{name: "mark attachment match", lookup: gposPairLookup{lookupFlag: 0x0100, glyphDefinition: gdef}, glyph: 2, want: false},
		{name: "mark attachment mismatch", lookup: gposPairLookup{lookupFlag: 0x0200, glyphDefinition: gdef}, glyph: 2, want: true},
		{name: "mark filtering set match", lookup: gposPairLookup{lookupFlag: 0x0010, markFilteringSet: 0, glyphDefinition: gdef}, glyph: 4, want: false},
		{name: "mark filtering set mismatch", lookup: gposPairLookup{lookupFlag: 0x0010, markFilteringSet: 0, glyphDefinition: gdef}, glyph: 3, want: true},
		{name: "mark filtering set supersedes attachment type", lookup: gposPairLookup{lookupFlag: 0x0210, markFilteringSet: 0, glyphDefinition: &gposGlyphDefinition{glyphClasses: []uint16{3}, markAttachClasses: []uint16{1}, markGlyphSets: [][]uint16{{0}}}}, glyph: 0, want: false},
		{name: "ignore marks supersedes both mark filters", lookup: gposPairLookup{lookupFlag: 0x0218, markFilteringSet: 0, glyphDefinition: &gposGlyphDefinition{glyphClasses: []uint16{3}, markAttachClasses: []uint16{2}, markGlyphSets: [][]uint16{{0}}}}, glyph: 0, want: true},
		{name: "mark filters do not suppress base", lookup: gposPairLookup{lookupFlag: 0x0118, markFilteringSet: 0, glyphDefinition: gdef}, glyph: 0, want: false},
		{name: "component remains eligible", lookup: gposPairLookup{lookupFlag: 0x000e, glyphDefinition: gdef}, glyph: 5, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := gposLookupIgnoresGlyph(test.lookup, test.glyph); got != test.want {
				t.Fatalf("gposLookupIgnoresGlyph(%d) = %v, want %v", test.glyph, got, test.want)
			}
		})
	}
}

func TestOpenTypeGPOSLookupFlagSkipsIgnoredPairGlyphs(t *testing.T) {
	gdef := &gposGlyphDefinition{glyphClasses: []uint16{1, 3, 1}}
	lookup := gposPairLookup{lookupFlag: 0x0008, glyphDefinition: gdef}
	clusters := []ShapedCluster{{GlyphID: 0, HasGlyph: true}, {GlyphID: 1, HasGlyph: true}, {GlyphID: 2, HasGlyph: true}}
	if got := nextGPOSLookupGlyph(clusters, 1, lookup); got != 2 {
		t.Fatalf("next eligible glyph index = %d, want 2", got)
	}
}

func TestOpenTypeGPOSLookupFlagFiltersAttachmentTraversal(t *testing.T) {
	gdef := &gposGlyphDefinition{
		glyphClasses:      []uint16{1, 2, 3},
		markAttachClasses: []uint16{0, 0, 1},
	}
	baseAnchor := &gposMarkBaseAnchor{X: 10, Y: 20}
	markAnchor := gposMarkBaseAnchor{X: 1, Y: 2}
	markBase := &gposMarkBaseLookup{
		marks: map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: markAnchor}},
		bases: map[uint16][]*gposMarkBaseAnchor{0: {baseAnchor}},
		classCount: 1,
	}

	t.Run("MarkToBase ignores mark", func(t *testing.T) {
		shaped := &ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 0, HasGlyph: true, Advance: 5},
			{GlyphID: 2, HasGlyph: true},
		}}
		flags := &gposPairLookup{lookupFlag: 0x0008, glyphDefinition: gdef}
		if err := applyOpenTypeMarkToBaseWithLookup(shaped, markBase, flags, 1); err != nil {
			t.Fatal(err)
		}
		if shaped.Clusters[1].XOffset != 0 || shaped.Clusters[1].YOffset != 0 {
			t.Fatalf("ignored mark was positioned at (%v,%v)", shaped.Clusters[1].XOffset, shaped.Clusters[1].YOffset)
		}
	})

	t.Run("MarkToBase ignores base", func(t *testing.T) {
		shaped := &ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 0, HasGlyph: true, Advance: 5},
			{GlyphID: 2, HasGlyph: true},
		}}
		flags := &gposPairLookup{lookupFlag: 0x0002, glyphDefinition: gdef}
		if err := applyOpenTypeMarkToBaseWithLookup(shaped, markBase, flags, 1); err != nil {
			t.Fatal(err)
		}
		if shaped.Clusters[1].XOffset != 0 || shaped.Clusters[1].YOffset != 0 {
			t.Fatalf("mark attached to an ignored base at (%v,%v)", shaped.Clusters[1].XOffset, shaped.Clusters[1].YOffset)
		}
	})

	t.Run("MarkToLigature ignores ligature candidate", func(t *testing.T) {
		shaped := &ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, HasGlyph: true, LigatureComponents: []string{"fi"}},
			{GlyphID: 2, HasGlyph: true},
		}}
		ligature := &gposMarkLigatureLookup{
			marks: map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: markAnchor}},
			ligatures: map[uint16]gposMarkLigatureAttach{1: {Components: [][]*gposMarkBaseAnchor{{baseAnchor}}}},
			classCount: 1,
		}
		flags := &gposPairLookup{lookupFlag: 0x0004, glyphDefinition: gdef}
		if err := applyOpenTypeMarkToLigatureWithLookup(shaped, ligature, flags, 1); err != nil {
			t.Fatal(err)
		}
		if shaped.Clusters[1].XOffset != 0 || shaped.Clusters[1].YOffset != 0 {
			t.Fatalf("mark attached to ignored ligature at (%v,%v)", shaped.Clusters[1].XOffset, shaped.Clusters[1].YOffset)
		}
	})

	t.Run("MarkToMark skips excluded parent mark", func(t *testing.T) {
		markDefinition := &gposGlyphDefinition{
			glyphClasses:  []uint16{0, 3, 3},
			markGlyphSets: [][]uint16{{2}},
		}
		shaped := &ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, HasGlyph: true},
			{GlyphID: 2, HasGlyph: true},
		}}
		markMark := &gposMarkMarkLookup{
			marks: map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: markAnchor}},
			mark2: map[uint16][]*gposMarkBaseAnchor{1: {baseAnchor}},
			classCount: 1,
		}
		flags := &gposPairLookup{lookupFlag: 0x0010, markFilteringSet: 0, glyphDefinition: markDefinition}
		if err := applyOpenTypeMarkToMarkWithLookup(shaped, markMark, flags, 1); err != nil {
			t.Fatal(err)
		}
		if shaped.Clusters[1].XOffset != 0 || shaped.Clusters[1].YOffset != 0 {
			t.Fatalf("mark attached to excluded parent mark at (%v,%v)", shaped.Clusters[1].XOffset, shaped.Clusters[1].YOffset)
		}
	})

	t.Run("Cursive skips ignored mark between visible glyphs", func(t *testing.T) {
		shaped := &ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 0, HasGlyph: true, Advance: 5},
			{GlyphID: 2, HasGlyph: true},
			{GlyphID: 0, HasGlyph: true, Advance: 5},
		}}
		cursive := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
			0: {Entry: &gposMarkBaseAnchor{}, Exit: &gposMarkBaseAnchor{X: 10}},
		}}
		flags := &gposPairLookup{lookupFlag: 0x0008, glyphDefinition: gdef}
		if err := applyOpenTypeCursivePositioningWithLookup(shaped, cursive, flags, 1); err != nil {
			t.Fatal(err)
		}
		if shaped.Clusters[2].XOffset != 15 {
			t.Fatalf("visible cursive successor XOffset = %v, want 15", shaped.Clusters[2].XOffset)
		}
	})
}

func TestOpenTypeMarkToLigatureCrossesExplicitSourceContinuations(t *testing.T) {
	baseAnchor := &gposMarkBaseAnchor{X: 30, Y: 40}
	markAnchor := gposMarkBaseAnchor{X: 3, Y: 4}
	lookup := &gposMarkLigatureLookup{
		marks: map[uint16]gposMarkBaseRecord{9: {Class: 0, Anchor: markAnchor}},
		ligatures: map[uint16]gposMarkLigatureAttach{
			7: {Components: [][]*gposMarkBaseAnchor{{&gposMarkBaseAnchor{X: 10, Y: 20}}, {baseAnchor}}},
		},
		classCount: 1,
	}

	t.Run("crosses only marked continuation clusters", func(t *testing.T) {
		shaped := &ShapedText{Clusters: []ShapedCluster{
			{Text: "a", GlyphID: 7, HasGlyph: true, Advance: 12, LigatureComponents: []string{"a", "b"}},
			{Text: "\uFE0F", LigatureSpanContinuation: true},
			{Text: "b", LigatureSpanContinuation: true},
			{Text: "\u0301", GlyphID: 9, HasGlyph: true},
		}}
		if err := applyOpenTypeMarkToLigatureWithLookup(shaped, lookup, nil, 1); err != nil {
			t.Fatal(err)
		}
		if shaped.Clusters[3].XOffset != 15 || shaped.Clusters[3].YOffset != 36 {
			t.Fatalf("mark offset = (%v,%v), want (15,36)", shaped.Clusters[3].XOffset, shaped.Clusters[3].YOffset)
		}
	})

	t.Run("unrelated glyphless cluster remains a boundary", func(t *testing.T) {
		shaped := &ShapedText{Clusters: []ShapedCluster{
			{Text: "a", GlyphID: 7, HasGlyph: true, Advance: 12, LigatureComponents: []string{"a", "b"}},
			{Text: "\uFE0F"},
			{Text: "b", LigatureSpanContinuation: true},
			{Text: "\u0301", GlyphID: 9, HasGlyph: true},
		}}
		if err := applyOpenTypeMarkToLigatureWithLookup(shaped, lookup, nil, 1); err != nil {
			t.Fatal(err)
		}
		if shaped.Clusters[3].XOffset != 0 || shaped.Clusters[3].YOffset != 0 {
			t.Fatalf("mark crossed unrelated glyphless cluster: offset=(%v,%v)", shaped.Clusters[3].XOffset, shaped.Clusters[3].YOffset)
		}
	})

	t.Run("MarkToBase crosses only marked continuation clusters", func(t *testing.T) {
		baseLookup := &gposMarkBaseLookup{
			marks: map[uint16]gposMarkBaseRecord{9: {Class: 0, Anchor: markAnchor}},
			bases: map[uint16][]*gposMarkBaseAnchor{7: {baseAnchor}},
			classCount: 1,
		}
		shaped := &ShapedText{Clusters: []ShapedCluster{
			{Text: "a", GlyphID: 7, HasGlyph: true, Advance: 12},
			{Text: "\uFE0F", LigatureSpanContinuation: true},
			{Text: "b", LigatureSpanContinuation: true},
			{Text: "\u0301", GlyphID: 9, HasGlyph: true},
		}}
		if err := applyOpenTypeMarkToBaseWithLookup(shaped, baseLookup, nil, 1); err != nil {
			t.Fatal(err)
		}
		if shaped.Clusters[3].XOffset != 15 || shaped.Clusters[3].YOffset != 36 {
			t.Fatalf("MarkToBase offset = (%v,%v), want (15,36)", shaped.Clusters[3].XOffset, shaped.Clusters[3].YOffset)
		}
	})
	t.Run("MarkToBase stops at unrelated glyphless cluster", func(t *testing.T) {
		baseLookup := &gposMarkBaseLookup{
			marks: map[uint16]gposMarkBaseRecord{9: {Class: 0, Anchor: markAnchor}},
			bases: map[uint16][]*gposMarkBaseAnchor{7: {baseAnchor}},
			classCount: 1,
		}
		shaped := &ShapedText{Clusters: []ShapedCluster{
			{Text: "a", GlyphID: 7, HasGlyph: true, Advance: 12},
			{Text: "\uFE0F"},
			{Text: "b", LigatureSpanContinuation: true},
			{Text: "\u0301", GlyphID: 9, HasGlyph: true},
		}}
		if err := applyOpenTypeMarkToBaseWithLookup(shaped, baseLookup, nil, 1); err != nil {
			t.Fatal(err)
		}
		if shaped.Clusters[3].XOffset != 0 || shaped.Clusters[3].YOffset != 0 {
			t.Fatalf("MarkToBase crossed unrelated glyphless cluster: offset=(%v,%v)", shaped.Clusters[3].XOffset, shaped.Clusters[3].YOffset)
		}
	})
}

func TestOpenTypeGPOSContextRuleMatchesVisibleGlyphStream(t *testing.T) {
	gdef := &gposGlyphDefinition{
		glyphClasses:      []uint16{1, 3, 2, 1, 3, 1},
		markAttachClasses: []uint16{0, 1, 0, 0, 2, 0},
		markGlyphSets:     [][]uint16{{1, 4}},
	}
	clusters := []ShapedCluster{
		{GlyphID: 4, HasGlyph: true}, // Mark; backtrack.
		{GlyphID: 0, HasGlyph: true}, // Base; ignored.
		{GlyphID: 1, HasGlyph: true}, // Mark; first input.
		{GlyphID: 2, HasGlyph: true}, // Ligature; ignored.
		{GlyphID: 4, HasGlyph: true}, // Mark; second input.
		{GlyphID: 3, HasGlyph: true}, // Base; ignored.
		{GlyphID: 1, HasGlyph: true}, // Mark; lookahead.
	}
	// IgnoreBaseGlyphs, IgnoreLigatures, and UseMarkFilteringSet are
	// combined here. IgnoreMarks is deliberately absent: setting it would
	// suppress every mark regardless of the filtering-set membership.
	lookup := &gposPairLookup{lookupFlag: 0x0016, markFilteringSet: 0, glyphDefinition: gdef}
	rule := gposContextRule{
		Backtrack: [][]uint16{{4}},
		Input:     [][]uint16{{1}, {4}},
		Lookahead: [][]uint16{{1}},
	}
	// Only marks in the selected filtering set are visible to this lookup.
	indices, matched := matchOpenTypeContextRuleWithLookup(clusters, 2, rule, lookup)
	if !matched {
		t.Fatal("expected contextual rule to match after LookupFlag filtering")
	}
	if len(indices) != 2 || indices[0] != 2 || indices[1] != 4 {
		t.Fatalf("matched input indices = %v, want [2 4]", indices)
	}

	// An excluded starting glyph must never begin a contextual match.
	if _, matched := matchOpenTypeContextRuleWithLookup(clusters, 1, rule, lookup); matched {
		t.Fatal("context rule matched from an ignored base glyph")
	}

	// MarkAttachmentType filters marks by class when no filtering-set bit is used.
	attachmentLookup := &gposPairLookup{lookupFlag: 0x0100, glyphDefinition: gdef}
	attachmentRule := gposContextRule{Input: [][]uint16{{1}}}
	if _, matched := matchOpenTypeContextRuleWithLookup(clusters, 2, attachmentRule, attachmentLookup); !matched {
		t.Fatal("mark with matching attachment class should remain visible")
	}
	if _, matched := matchOpenTypeContextRuleWithLookup(clusters, 4, attachmentRule, attachmentLookup); matched {
		t.Fatal("mark with a different attachment class should be skipped")
	}
}

func TestOpenTypeGPOSMarkToMarkSkipsFilteredIntermediateGlyph(t *testing.T) {
	gdef := &gposGlyphDefinition{
		glyphClasses:  []uint16{0, 3, 3, 3},
		markGlyphSets: [][]uint16{{1, 3}},
	}
	shaped := &ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, HasGlyph: true, Advance: 4}, // Eligible Mark2 parent.
		{GlyphID: 2, HasGlyph: true},             // Excluded by MarkFilteringSet.
		{GlyphID: 3, HasGlyph: true},             // Eligible Mark1 child.
	}}
	lookup := &gposMarkMarkLookup{
		marks: map[uint16]gposMarkBaseRecord{
			3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 1, Y: 2}},
		},
		mark2: map[uint16][]*gposMarkBaseAnchor{
			1: {{X: 10, Y: 20}},
		},
		classCount: 1,
	}
	flags := &gposPairLookup{
		lookupFlag:       0x0010,
		markFilteringSet: 0,
		glyphDefinition:  gdef,
	}
	if err := applyOpenTypeMarkToMarkWithLookup(shaped, lookup, flags, 1); err != nil {
		t.Fatal(err)
	}
	child := shaped.Clusters[2]
	if child.XOffset != 5 || child.YOffset != 18 {
		t.Fatalf("Mark1 offset = (%v,%v), want (5,18)", child.XOffset, child.YOffset)
	}
	if shaped.Clusters[0].Advance != 4 || child.Advance != 0 {
		t.Fatalf("MarkToMark changed advances: parent=%v child=%v", shaped.Clusters[0].Advance, child.Advance)
	}
}


func TestOpenTypeGPOSDeviceTableParsing(t *testing.T) {
	tests := []struct {
		name string
		format uint16
		packed []byte
		want []int16
	}{
		{name: "2-bit signed deltas", format: 1, packed: []byte{0xb1, 0x00}, want: []int16{-2, -1, 0, 1}},
		{name: "4-bit signed deltas", format: 2, packed: []byte{0x8f, 0x07}, want: []int16{-8, -1, 0, 7}},
		{name: "8-bit signed deltas", format: 3, packed: []byte{0x80, 0xff, 0x00, 0x7f}, want: []int16{-128, -1, 0, 127}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := []byte{0, 1, 0, byte(len(tt.want)), byte(tt.format >> 8), byte(tt.format)}
			data = append(data, tt.packed...)
			got, err := parseOpenTypeDeviceTable(data)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Deltas) != len(tt.want) {
				t.Fatalf("delta count = %d, want %d", len(got.Deltas), len(tt.want))
			}
			for i := range tt.want {
				if got.Deltas[i] != tt.want[i] {
					t.Fatalf("delta[%d] = %d, want %d", i, got.Deltas[i], tt.want[i])
				}
			}
		})
	}

	t.Run("VariationIndex preserves outer and inner indices", func(t *testing.T) {
		got, err := parseOpenTypeDeviceTable([]byte{0, 3, 0, 9, 0x80, 0})
		if err != nil {
			t.Fatal(err)
		}
		if !got.VariationIndex || got.StartSize != 3 || got.EndSize != 9 || got.OuterIndex != 3 || got.InnerIndex != 9 || len(got.Deltas) != 0 {
			t.Fatalf("VariationIndex parse = %+v", got)
		}
	})

	for _, tt := range []struct {
		name string
		data []byte
	}{
		{name: "truncated header", data: []byte{0, 1, 0, 2, 0}},
		{name: "reversed PPEM range", data: []byte{0, 3, 0, 2, 0, 1}},
		{name: "reserved delta format", data: []byte{0, 1, 0, 1, 0, 4}},
		{name: "truncated packed values", data: []byte{0, 1, 0, 8, 0, 3, 0, 0}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseOpenTypeDeviceTable(tt.data); err == nil {
				t.Fatal("expected malformed Device table to be rejected")
			}
		})
	}
}

func TestOpenTypeGPOSAnchorFormat3ValidatesDeviceTables(t *testing.T) {
	device := []byte{0, 1, 0, 2, 0, 1, 0x40, 0}
	anchor := make([]byte, 10+len(device))
	binary.BigEndian.PutUint16(anchor[0:], 3)
	binary.BigEndian.PutUint16(anchor[6:], 10)
	copy(anchor[10:], device)
	if _, err := parseOpenTypeAnchorData(anchor); err != nil {
		t.Fatalf("valid Anchor format 3 Device table rejected: %v", err)
	}

	binary.BigEndian.PutUint16(anchor[6:], 6) // Overlaps the Anchor header.
	if _, err := parseOpenTypeAnchorData(anchor); err == nil {
		t.Fatal("expected overlapping Anchor Device offset to be rejected")
	}

	deviceWithTwoDeltas := []byte{0, 1, 0, 2, 0, 1, 0x40, 0}
	t.Run("two sibling Device tables", func(t *testing.T) {
		valid := make([]byte, 10+len(deviceWithTwoDeltas)*2)
		binary.BigEndian.PutUint16(valid, 3)
		binary.BigEndian.PutUint16(valid[6:], 10)
		binary.BigEndian.PutUint16(valid[8:], uint16(10+len(deviceWithTwoDeltas)))
		copy(valid[10:], deviceWithTwoDeltas)
		copy(valid[10+len(deviceWithTwoDeltas):], deviceWithTwoDeltas)
		got, err := parseOpenTypeAnchorData(valid)
		if err != nil {
			t.Fatalf("valid sibling Device tables rejected: %v", err)
		}
		if got.XDevice == nil || got.YDevice == nil {
			t.Fatalf("expected both Anchor Device tables, got X=%v Y=%v", got.XDevice, got.YDevice)
		}
	})

	t.Run("first Device crosses into second Device", func(t *testing.T) {
		malformed := make([]byte, 10+6+8)
		binary.BigEndian.PutUint16(malformed, 3)
		binary.BigEndian.PutUint16(malformed[6:], 10)
		binary.BigEndian.PutUint16(malformed[8:], 16)
		copy(malformed[10:], deviceWithTwoDeltas)
		copy(malformed[16:], deviceWithTwoDeltas)
		if _, err := parseOpenTypeAnchorData(malformed); err == nil {
			t.Fatal("accepted first Device table crossing into the second Device table")
		}
	})

	t.Run("reverse Device offset order", func(t *testing.T) {
		valid := make([]byte, 10+len(deviceWithTwoDeltas)*2)
		binary.BigEndian.PutUint16(valid, 3)
		binary.BigEndian.PutUint16(valid[6:], uint16(10+len(deviceWithTwoDeltas)))
		binary.BigEndian.PutUint16(valid[8:], 10)
		copy(valid[10:], deviceWithTwoDeltas)
		copy(valid[10+len(deviceWithTwoDeltas):], deviceWithTwoDeltas)
		if _, err := parseOpenTypeAnchorData(valid); err != nil {
			t.Fatalf("valid reverse-order Device offsets rejected: %v", err)
		}
	})
	t.Run("terminal Device table truncated at Anchor boundary", func(t *testing.T) {
		truncated := make([]byte, 17)
		binary.BigEndian.PutUint16(truncated, 3)
		binary.BigEndian.PutUint16(truncated[6:], 10)
		copy(truncated[10:], deviceWithTwoDeltas[:7])
		if _, err := parseOpenTypeAnchorData(truncated); err == nil {
			t.Fatal("accepted terminal Device table truncated by Anchor boundary")
		}
	})
	t.Run("terminal Device delta payload truncated", func(t *testing.T) {
		truncated := make([]byte, 16)
		binary.BigEndian.PutUint16(truncated, 3)
		binary.BigEndian.PutUint16(truncated[6:], 10)
		// Header declares PPEM 1..16 in 2-bit format: two packed words
		// are required, but only one is available.
		binary.BigEndian.PutUint16(truncated[10:], 1)
		binary.BigEndian.PutUint16(truncated[12:], 16)
		binary.BigEndian.PutUint16(truncated[14:], 1)
		if _, err := parseOpenTypeAnchorData(truncated); err == nil {
			t.Fatal("accepted terminal Device table with truncated delta payload")
		}
	})
}


func TestOpenTypeItemVariationStoreParsing(t *testing.T) {
	data := make([]byte, 36)
	binary.BigEndian.PutUint16(data[0:], 1)  // format
	binary.BigEndian.PutUint32(data[2:], 16) // VariationRegionList offset
	binary.BigEndian.PutUint16(data[6:], 1)  // ItemVariationData count
	binary.BigEndian.PutUint32(data[8:], 26)
	binary.BigEndian.PutUint16(data[16:], 1) // axis count
	binary.BigEndian.PutUint16(data[18:], 1) // region count
	binary.BigEndian.PutUint16(data[20:], 0xc000)
	binary.BigEndian.PutUint16(data[22:], 0)
	binary.BigEndian.PutUint16(data[24:], 16384)
	binary.BigEndian.PutUint16(data[26:], 1) // item count
	binary.BigEndian.PutUint16(data[28:], 1) // word delta count
	binary.BigEndian.PutUint16(data[30:], 1) // region index count
	binary.BigEndian.PutUint16(data[32:], 0) // region index
	binary.BigEndian.PutUint16(data[34:], 0xfffd)

	store, err := parseOpenTypeItemVariationStore(data)
	if err != nil {
		t.Fatal(err)
	}
	if store.AxisCount != 1 || len(store.Regions) != 1 || len(store.Data) != 1 {
		t.Fatalf("unexpected ItemVariationStore dimensions: %+v", store)
	}
	region := store.Regions[0].Axes[0]
	if region.Start != -1 || region.Peak != 0 || region.End != 1 {
		t.Fatalf("region support = %+v, want [-1,0,1]", region)
	}
	entry := store.Data[0]
	if len(entry.RegionIndices) != 1 || entry.RegionIndices[0] != 0 || len(entry.Deltas) != 1 || entry.Deltas[0][0] != -3 {
		t.Fatalf("parsed ItemVariationData = %+v", entry)
	}
}

func TestOpenTypeItemVariationStoreRejectsMalformedData(t *testing.T) {
	valid := make([]byte, 36)
	binary.BigEndian.PutUint16(valid[0:], 1)
	binary.BigEndian.PutUint32(valid[2:], 16)
	binary.BigEndian.PutUint16(valid[6:], 1)
	binary.BigEndian.PutUint32(valid[8:], 26)
	binary.BigEndian.PutUint16(valid[16:], 1)
	binary.BigEndian.PutUint16(valid[18:], 1)
	binary.BigEndian.PutUint16(valid[20:], 0xc000)
	binary.BigEndian.PutUint16(valid[24:], 16384)
	binary.BigEndian.PutUint16(valid[26:], 1)
	binary.BigEndian.PutUint16(valid[28:], 1)
	binary.BigEndian.PutUint16(valid[30:], 1)
	binary.BigEndian.PutUint16(valid[34:], 1)

	cases := []struct {
		name string
		mutate func([]byte) []byte
	}{
		{name: "truncated header", mutate: func(b []byte) []byte { return b[:7] }},
		{name: "invalid format", mutate: func(b []byte) []byte { binary.BigEndian.PutUint16(b, 2); return b }},
		{name: "region offset out of bounds", mutate: func(b []byte) []byte { binary.BigEndian.PutUint32(b[2:], 0xffff); return b }},
		{name: "invalid support coordinates", mutate: func(b []byte) []byte { binary.BigEndian.PutUint16(b[20:], 0x6000); return b }},
		{name: "missing region index", mutate: func(b []byte) []byte { binary.BigEndian.PutUint16(b[32:], 1); return b }},
		{name: "truncated delta row", mutate: func(b []byte) []byte { return b[:35] }},
		{name: "word delta count exceeds region count", mutate: func(b []byte) []byte { binary.BigEndian.PutUint16(b[28:], 2); return b }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := append([]byte(nil), valid...)
			input = tc.mutate(input)
			if _, err := parseOpenTypeItemVariationStore(input); err == nil {
				t.Fatal("expected malformed ItemVariationStore to be rejected")
			}
		})
	}
}


func TestOpenTypeItemVariationStoreRejectsOverlappingSubtables(t *testing.T) {
	t.Run("data overlaps region list", func(t *testing.T) {
		data := make([]byte, 36)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint32(data[2:], 16)
		binary.BigEndian.PutUint16(data[6:], 1)
		binary.BigEndian.PutUint32(data[8:], 20)
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 1)
		binary.BigEndian.PutUint16(data[20:], 0xc000)
		binary.BigEndian.PutUint16(data[24:], 16384)
		if _, err := parseOpenTypeItemVariationStore(data); err == nil {
			t.Fatal("expected ItemVariationData/VariationRegionList overlap to be rejected")
		}
	})
	t.Run("data subtables overlap", func(t *testing.T) {
		data := make([]byte, 50)
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint32(data[2:], 20)
		binary.BigEndian.PutUint16(data[6:], 2)
		binary.BigEndian.PutUint32(data[8:], 30)
		binary.BigEndian.PutUint32(data[12:], 40)
		binary.BigEndian.PutUint16(data[20:], 1)
		binary.BigEndian.PutUint16(data[22:], 1)
		binary.BigEndian.PutUint16(data[24:], 0xc000)
		binary.BigEndian.PutUint16(data[28:], 16384)
		for _, offset := range []int{30, 40} {
			binary.BigEndian.PutUint16(data[offset:], 1)
			binary.BigEndian.PutUint16(data[offset+2:], 1)
			binary.BigEndian.PutUint16(data[offset+4:], 1)
			binary.BigEndian.PutUint16(data[offset+6:], 0)
			binary.BigEndian.PutUint16(data[offset+8:], 1)
		}
		// Duplicate the first subtable's offset to create an exact overlap.
		binary.BigEndian.PutUint32(data[12:], 30)
		if _, err := parseOpenTypeItemVariationStore(data); err == nil {
			t.Fatal("expected overlapping ItemVariationData subtables to be rejected")
		}
	})
}

func TestOpenTypeVariationRegionScalarAndDeltaEvaluation(t *testing.T) {
	cases := []struct {
		name string
		region variationRegion
		coordinate float64
		want float64
	}{
		{name: "peak", region: variationRegion{Axes: []variationRegionAxis{{Start: -1, Peak: 0.5, End: 1}}}, coordinate: 0.5, want: 1},
		{name: "positive interpolation", region: variationRegion{Axes: []variationRegionAxis{{Start: 0, Peak: 1, End: 1}}}, coordinate: 0.5, want: 0.5},
		{name: "negative interpolation", region: variationRegion{Axes: []variationRegionAxis{{Start: -1, Peak: -0.5, End: 0}}}, coordinate: -0.625, want: 0.75},
		{name: "region boundary", region: variationRegion{Axes: []variationRegionAxis{{Start: -1, Peak: 0.5, End: 1}}}, coordinate: 1, want: 0},
	}
	for _, tc := range cases {
		axis := tc.region.Axes[0]
		got, err := variationRegionScalar(tc.region, []float64{tc.coordinate})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if math.Abs(got-tc.want) > 1e-9 {
			t.Fatalf("%s: region scalar = %v, want %v (start=%v peak=%v end=%v coordinate=%v)", tc.name, got, tc.want, axis.Start, axis.Peak, axis.End, tc.coordinate)
		}
	}

	// Use a non-zero peak: a zero-peak axis is intentionally ignored by
	// OpenType VariationRegion scalar evaluation.
	region := variationRegion{Axes: []variationRegionAxis{{Start: 0, Peak: 1, End: 1}}}
	store := &itemVariationStore{
		AxisCount: 1,
		Regions: []variationRegion{region},
		Data: []itemVariationData{{
			RegionIndices: []uint16{0},
			Deltas:        [][]int32{{-3}},
		}},
	}
	got, err := store.evaluateDelta(0, 0, []float64{0.5})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-(-1.5)) > 1e-9 {
		t.Fatalf("interpolated delta = %v, want -1.5", got)
	}
	if _, err := store.evaluateDelta(1, 0, []float64{0}); err == nil {
		t.Fatal("expected invalid outer index to fail")
	}
	if _, err := store.evaluateDelta(0, 1, []float64{0}); err == nil {
		t.Fatal("expected invalid inner index to fail")
	}
	if _, err := store.evaluateDelta(0, 0, nil); err == nil {
		t.Fatal("expected coordinate dimension mismatch to fail")
	}
	if _, err := variationRegionScalar(region, []float64{math.NaN()}); err == nil {
		t.Fatal("expected non-finite coordinate to fail")
	}

	// Multi-axis support scalars multiply, while ItemVariationData sums
	// independently weighted region deltas.
	multiRegion := variationRegion{Axes: []variationRegionAxis{
		{Start: 0, Peak: 0.5, End: 1},
		{Start: -1, Peak: -0.5, End: 0},
	}}
	multiCoordinates := []float64{0.25, -0.5}
	multiScalar, err := variationRegionScalar(multiRegion, multiCoordinates)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(multiScalar-0.5) > 1e-9 {
		t.Fatalf("multi-axis region scalar = %v, want 0.5", multiScalar)
	}

	multiStore := &itemVariationStore{
		AxisCount: 2,
		Regions: []variationRegion{
			multiRegion,
			{Axes: []variationRegionAxis{
				{Start: 0, Peak: 0.5, End: 1},
				{Start: 0, Peak: 0.5, End: 1},
			}},
		},
		Data: []itemVariationData{{
			RegionIndices: []uint16{0, 1},
			Deltas:        [][]int32{{10, -4}},
		}},
	}
	multiDelta, err := multiStore.evaluateDelta(0, 0, multiCoordinates)
	if err != nil {
		t.Fatal(err)
	}
	// Region 0 contributes 10*0.5; region 1 is outside its second-axis
	// support and contributes zero.
	if math.Abs(multiDelta-5) > 1e-9 {
		t.Fatalf("multi-region ItemVariationStore delta = %v, want 5", multiDelta)
	}
}

func TestOpenTypeVariationRegionZeroPeakAxisIsIgnored(t *testing.T) {
	region := variationRegion{Axes: []variationRegionAxis{
		{Start: -1, Peak: 0, End: 1},
		{Start: 0, Peak: 0, End: 0},
	}}
	got, err := variationRegionScalar(region, []float64{0.25, 0.9})
	if err != nil {
		t.Fatal(err)
	}
	if got != 1 {
		t.Fatalf("zero-peak axis scalar = %v, want 1", got)
	}
}


func TestOpenTypeGDEFLoadsItemVariationStore(t *testing.T) {
	storeData := make([]byte, 36)
	binary.BigEndian.PutUint16(storeData[0:], 1)
	binary.BigEndian.PutUint32(storeData[2:], 16)
	binary.BigEndian.PutUint16(storeData[6:], 1)
	binary.BigEndian.PutUint32(storeData[8:], 26)
	binary.BigEndian.PutUint16(storeData[16:], 1)
	binary.BigEndian.PutUint16(storeData[18:], 1)
	binary.BigEndian.PutUint16(storeData[20:], 0xc000)
	binary.BigEndian.PutUint16(storeData[24:], 0x4000)
	binary.BigEndian.PutUint16(storeData[26:], 1)
	binary.BigEndian.PutUint16(storeData[28:], 1)
	binary.BigEndian.PutUint16(storeData[30:], 1)
	binary.BigEndian.PutUint16(storeData[34:], 7)

	gdef := make([]byte, 18+len(storeData))
	binary.BigEndian.PutUint16(gdef[0:], 1)
	binary.BigEndian.PutUint16(gdef[2:], 3)
	binary.BigEndian.PutUint32(gdef[14:], 18)
	copy(gdef[18:], storeData)

	parsed, err := parseOpenTypeGDEF(gdef, 8)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.variationStore == nil {
		t.Fatal("GDEF 1.3 ItemVariationStore was not retained")
	}
	got, err := parsed.variationStore.evaluateDelta(0, 0, []float64{0})
	if err != nil {
		t.Fatal(err)
	}
	if got != 7 {
		t.Fatalf("GDEF VariationIndex delta = %v, want 7", got)
	}
}

func TestOpenTypeGDEFRejectsMalformedItemVariationStore(t *testing.T) {
	gdef := make([]byte, 18+8)
	binary.BigEndian.PutUint16(gdef[0:], 1)
	binary.BigEndian.PutUint16(gdef[2:], 3)
	binary.BigEndian.PutUint32(gdef[14:], 18)
	binary.BigEndian.PutUint16(gdef[18:], 2) // Unsupported ItemVariationStore format.
	if _, err := parseOpenTypeGDEF(gdef, 1); err == nil {
		t.Fatal("expected malformed GDEF ItemVariationStore to be rejected")
	}
}


func TestOpenTypeItemVariationStoreParsesCompactAndLongWordDeltas(t *testing.T) {
	makeStore := func(wordDeltaCount uint16, encodedDelta []byte) []byte {
		dataOffset := 26
		data := make([]byte, dataOffset+8+len(encodedDelta))
		binary.BigEndian.PutUint16(data[0:], 1)
		binary.BigEndian.PutUint32(data[2:], 16)
		binary.BigEndian.PutUint16(data[6:], 1)
		binary.BigEndian.PutUint32(data[8:], uint32(dataOffset))
		binary.BigEndian.PutUint16(data[16:], 1)
		binary.BigEndian.PutUint16(data[18:], 1)
		binary.BigEndian.PutUint16(data[20:], 0xc000)
		binary.BigEndian.PutUint16(data[24:], 0x4000)
		binary.BigEndian.PutUint16(data[dataOffset:], 1)
		binary.BigEndian.PutUint16(data[dataOffset+2:], wordDeltaCount)
		binary.BigEndian.PutUint16(data[dataOffset+4:], 1)
		binary.BigEndian.PutUint16(data[dataOffset+6:], 0)
		copy(data[dataOffset+8:], encodedDelta)
		return data
	}

	compact, err := parseOpenTypeItemVariationStore(makeStore(0, []byte{0xfe}))
	if err != nil {
		t.Fatal(err)
	}
	if got := compact.Data[0].Deltas[0][0]; got != -2 {
		t.Fatalf("compact int8 delta = %d, want -2", got)
	}

	longWord, err := parseOpenTypeItemVariationStore(makeStore(0x8001, []byte{0xff, 0xfe, 0xee, 0x90}))
	if err != nil {
		t.Fatal(err)
	}
	if got := longWord.Data[0].Deltas[0][0]; got != -70000 {
		t.Fatalf("long-word int32 delta = %d, want -70000", got)
	}
}


func TestOpenTypeGPOSAnchorFormat3RetainsDeviceReferences(t *testing.T) {
	anchor := make([]byte, 24)
	binary.BigEndian.PutUint16(anchor[0:], 3)
	binary.BigEndian.PutUint16(anchor[6:], 10)
	binary.BigEndian.PutUint16(anchor[8:], 18)
	copy(anchor[10:], []byte{0, 9, 0, 11, 0, 1, 0xc4, 0}) // Device: PPEM 9..11, 2-bit deltas.
	copy(anchor[18:], []byte{0, 2, 0, 4, 0x80, 0}) // VariationIndex: outer=2, inner=4.

	parsed, err := parseOpenTypeAnchorData(anchor)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.XDevice == nil || parsed.YDevice == nil {
		t.Fatalf("Anchor format 3 device references were not retained: %+v", parsed)
	}
	if parsed.XDevice.VariationIndex || parsed.XDevice.StartSize != 9 || parsed.XDevice.EndSize != 11 {
		t.Fatalf("X Device reference = %+v", parsed.XDevice)
	}
	if !parsed.YDevice.VariationIndex || parsed.YDevice.OuterIndex != 2 || parsed.YDevice.InnerIndex != 4 {
		t.Fatalf("Y VariationIndex reference = %+v", parsed.YDevice)
	}
}


func TestOpenTypeGPOSValueRecordDeviceParsingAndExecution(t *testing.T) {
	// SinglePos format 1: XPlacementDevice points to a one-entry PPEM table.
	single := make([]byte, 26)
	binary.BigEndian.PutUint16(single[0:], 1)
	binary.BigEndian.PutUint16(single[2:], 12)
	binary.BigEndian.PutUint16(single[4:], 0x0010)
	binary.BigEndian.PutUint16(single[6:], 18)
	binary.BigEndian.PutUint16(single[12:], 1) // Coverage format 1
	binary.BigEndian.PutUint16(single[14:], 1)
	binary.BigEndian.PutUint16(single[16:], 3)
	binary.BigEndian.PutUint16(single[18:], 12)
	binary.BigEndian.PutUint16(single[20:], 12)
	binary.BigEndian.PutUint16(single[22:], 1)
	binary.BigEndian.PutUint16(single[24:], 0x4000) // +1 at PPEM 12
	values, err := parseOpenTypeSinglePositioning(single, 8)
	if err != nil { t.Fatalf("parse SinglePos Device: %v", err) }
	if values[3].Devices[0] == nil || values[3].Devices[0].Deltas[0] != 1 {
		t.Fatalf("SinglePos Device = %+v, want +1 PPEM delta", values[3].Devices[0])
	}
	singleCluster := &ShapedCluster{}
	if err := applyOpenTypeGPOSValueRecord(singleCluster, values[3], 1, &gposDeviceContext{PPEM: 12}); err != nil { t.Fatal(err) }
	if singleCluster.XOffset != 1 { t.Fatalf("SinglePos Device adjustment = %v, want 1", singleCluster.XOffset) }

	overlappingSingle := append([]byte(nil), single...)
	binary.BigEndian.PutUint16(overlappingSingle[6:], 12) // Device points into Coverage.
	if _, err := parseOpenTypeSinglePositioning(overlappingSingle, 8); err == nil {
		t.Fatal("accepted SinglePos Device table overlapping Coverage")
	}

	sharedSingle := make([]byte, 28)
	binary.BigEndian.PutUint16(sharedSingle[0:], 2)
	binary.BigEndian.PutUint16(sharedSingle[2:], 12)
	binary.BigEndian.PutUint16(sharedSingle[4:], 0x0010)
	binary.BigEndian.PutUint16(sharedSingle[6:], 2)
	binary.BigEndian.PutUint16(sharedSingle[8:], 20) // Both ValueRecords share one Device table.
	binary.BigEndian.PutUint16(sharedSingle[10:], 20)
	binary.BigEndian.PutUint16(sharedSingle[12:], 1)
	binary.BigEndian.PutUint16(sharedSingle[14:], 2)
	binary.BigEndian.PutUint16(sharedSingle[16:], 3)
	binary.BigEndian.PutUint16(sharedSingle[18:], 4)
	copy(sharedSingle[20:], []byte{0, 12, 0, 12, 0, 1, 0x40, 0})
	sharedValues, err := parseOpenTypeSinglePositioning(sharedSingle, 8)
	if err != nil {
		t.Fatalf("valid shared SinglePos Device reference rejected: %v", err)
	}
	if sharedValues[3].Devices[0] == nil || sharedValues[4].Devices[0] == nil {
		t.Fatalf("shared SinglePos Device references not retained: %+v", sharedValues)
	}

	crossingSingle := make([]byte, 34)
	binary.BigEndian.PutUint16(crossingSingle[0:], 2)
	binary.BigEndian.PutUint16(crossingSingle[2:], 12)
	binary.BigEndian.PutUint16(crossingSingle[4:], 0x0010)
	binary.BigEndian.PutUint16(crossingSingle[6:], 2)
	binary.BigEndian.PutUint16(crossingSingle[8:], 20)
	binary.BigEndian.PutUint16(crossingSingle[10:], 26)
	binary.BigEndian.PutUint16(crossingSingle[12:], 1)
	binary.BigEndian.PutUint16(crossingSingle[14:], 2)
	binary.BigEndian.PutUint16(crossingSingle[16:], 3)
	binary.BigEndian.PutUint16(crossingSingle[18:], 4)
	copy(crossingSingle[20:], []byte{0, 1, 0, 2, 0, 1}) // First Device is truncated by the next sibling.
	copy(crossingSingle[26:], []byte{0, 1, 0, 2, 0, 1, 0x40, 0})
	if _, err := parseOpenTypeSinglePositioning(crossingSingle, 8); err == nil {
		t.Fatal("accepted SinglePos Device table crossing into its next sibling")
	}

	// PairPos format 1: first-glyph XAdvanceDevice and second-glyph
	// YPlacementDevice are both relative to the PairPos subtable.
	pair := make([]byte, 44)
	binary.BigEndian.PutUint16(pair[0:], 1)
	binary.BigEndian.PutUint16(pair[2:], 12)
	binary.BigEndian.PutUint16(pair[4:], 0x0040) // first XAdvanceDevice
	binary.BigEndian.PutUint16(pair[6:], 0x0020) // second YPlacementDevice
	binary.BigEndian.PutUint16(pair[8:], 1)
	binary.BigEndian.PutUint16(pair[10:], 18)
	binary.BigEndian.PutUint16(pair[12:], 1)
	binary.BigEndian.PutUint16(pair[14:], 1)
	binary.BigEndian.PutUint16(pair[16:], 3)
	binary.BigEndian.PutUint16(pair[18:], 1)
	binary.BigEndian.PutUint16(pair[20:], 4)
	binary.BigEndian.PutUint16(pair[22:], 28) // first XAdvanceDevice offset
	binary.BigEndian.PutUint16(pair[24:], 36) // second YPlacementDevice offset
	for _, offset := range []int{28, 36} {
		binary.BigEndian.PutUint16(pair[offset:], 12)
		binary.BigEndian.PutUint16(pair[offset+2:], 12)
		binary.BigEndian.PutUint16(pair[offset+4:], 1)
	}
	binary.BigEndian.PutUint16(pair[34:], 0x4000) // +1 first glyph
	binary.BigEndian.PutUint16(pair[42:], 0xc000) // -1 second glyph
	pairValues, err := parseOpenTypePairPositionFormat1(pair, 8)
	if err != nil { t.Fatalf("parse PairPos Device records: %v", err) }
	pairValue := pairValues[uint32(3)<<16|4]
	if pairValue.Devices[2] == nil || pairValue.Devices[2].Deltas[0] != 1 || pairValue.Devices[5] == nil || pairValue.Devices[5].Deltas[0] != -1 {
		t.Fatalf("PairPos Device references = %+v, want first +1 and second -1", pairValue.Devices)
	}
	pairContext := &gposDeviceContext{PPEM: 12}
	left, right := &ShapedCluster{}, &ShapedCluster{}
	if err := applyOpenTypeGPOSValueRecord(left, pairValue, 1, pairContext); err != nil { t.Fatal(err) }
	if err := applyOpenTypeGPOSValueRecord(right, secondOpenTypeGPOSValueRecord(pairValue), 1, pairContext); err != nil { t.Fatal(err) }
	if left.Advance != 1 || right.YOffset != -1 { t.Fatalf("PairPos Device effects = left advance %v, right y offset %v; want 1 and -1", left.Advance, right.YOffset) }
	malformed := append([]byte(nil), pair...)
	binary.BigEndian.PutUint16(malformed[22:], 0xffff)
	if _, err := parseOpenTypePairPositionFormat1(malformed, 8); err == nil { t.Fatal("accepted out-of-bounds PairPos Device offset") }

	overlappingPairCoverage := append([]byte(nil), pair...)
	binary.BigEndian.PutUint16(overlappingPairCoverage[22:], 12)
	if _, err := parseOpenTypePairPositionFormat1(overlappingPairCoverage, 8); err == nil {
		t.Fatal("accepted PairPos Device overlapping Coverage")
	}
	overlappingPairSet := append([]byte(nil), pair...)
	binary.BigEndian.PutUint16(overlappingPairSet[22:], 20)
	if _, err := parseOpenTypePairPositionFormat1(overlappingPairSet, 8); err == nil {
		t.Fatal("accepted PairPos Device overlapping PairSet records")
	}
	sharedPairDevice := append([]byte(nil), pair...)
	binary.BigEndian.PutUint16(sharedPairDevice[24:], 28)
	sharedPairValues, err := parseOpenTypePairPositionFormat1(sharedPairDevice, 8)
	if err != nil {
		t.Fatalf("valid shared PairPos Device reference rejected: %v", err)
	}
	sharedPairValue := sharedPairValues[uint32(3)<<16|4]
	if sharedPairValue.Devices[2] == nil || sharedPairValue.Devices[5] == nil {
		t.Fatalf("shared PairPos Device references not retained: %+v", sharedPairValue.Devices)
	}
	crossingPairDevice := append([]byte(nil), pair...)
	binary.BigEndian.PutUint16(crossingPairDevice[24:], 34)
	if _, err := parseOpenTypePairPositionFormat1(crossingPairDevice, 8); err == nil {
		t.Fatal("accepted PairPos Device crossing into its next sibling")
	}

	// Exercise the shared executor with both pixel and design-unit adjustments.
	pixel := &gposDeviceTable{StartSize: 12, EndSize: 12, DeltaFormat: 1, Deltas: []int16{2}}
	variation := &gposDeviceTable{VariationIndex: true, OuterIndex: 0, InnerIndex: 0}
	store := &itemVariationStore{
		AxisCount: 1,
		Regions: []variationRegion{{Axes: []variationRegionAxis{{Start: 0, Peak: 0.5, End: 1}}}},
		Data: []itemVariationData{{RegionIndices: []uint16{0}, Deltas: [][]int32{{4}}}},
	}
	context := &gposDeviceContext{PPEM: 12, Store: store, Coordinates: []float64{0.25}}
	cluster := &ShapedCluster{Advance: 10}
	value := gposPairAdjustment{XPlacement: 3, XAdvance: 2, Devices: [8]*gposDeviceTable{pixel, variation}}
	if err := applyOpenTypeGPOSValueRecord(cluster, value, 2, context); err != nil { t.Fatal(err) }
	if cluster.XOffset != 8 || cluster.YOffset != 4 || cluster.Advance != 14 {
		t.Fatalf("single ValueRecord result = offsets (%v,%v) advance %v, want (8,4) and 14", cluster.XOffset, cluster.YOffset, cluster.Advance)
	}
	secondPairValue := gposPairAdjustment{
		SecondYPlacement: 3, SecondXAdvance: 2,
		Devices: [8]*gposDeviceTable{nil, nil, nil, nil, variation, pixel},
	}
	secondValue := secondOpenTypeGPOSValueRecord(secondPairValue)
	if secondValue.Devices[0] != variation || secondValue.Devices[1] != pixel {
		t.Fatalf("second ValueRecord Device mapping = (%p,%p), want (%p,%p)", secondValue.Devices[0], secondValue.Devices[1], variation, pixel)
	}
	variationAdjustment, err := evaluateOpenTypeDeviceAdjustment(secondValue.Devices[0], context.PPEM, context.Store, context.Coordinates)
	if err != nil { t.Fatalf("evaluate second XPlacement VariationIndex: %v", err) }
	pixelAdjustment, err := evaluateOpenTypeDeviceAdjustment(secondValue.Devices[1], context.PPEM, context.Store, context.Coordinates)
	if err != nil { t.Fatalf("evaluate second YPlacement Device: %v", err) }
	if !variationAdjustment.Variation || variationAdjustment.Delta != 2 || pixelAdjustment.Variation || pixelAdjustment.Delta != 2 {
		t.Fatalf("second ValueRecord device adjustments = (%+v,%+v), want variation 2 and pixel 2", variationAdjustment, pixelAdjustment)
	}
	second := &ShapedCluster{}
	if err := applyOpenTypeGPOSValueRecord(second, secondValue, 2, context); err != nil { t.Fatal(err) }
	if second.XOffset != 4 || second.YOffset != 8 || second.Advance != 4 {
		t.Fatalf("second ValueRecord result = offsets (%v,%v) advance %v, want (4,8) and 4", second.XOffset, second.YOffset, second.Advance)
	}
}

func TestOpenTypeGPOSValueRecordExecutionIsAtomicOnError(t *testing.T) {
	device := &gposDeviceTable{StartSize: 12, EndSize: 12, DeltaFormat: 1, Deltas: []int16{2}}
	variation := &gposDeviceTable{VariationIndex: true, OuterIndex: 9, InnerIndex: 0}
	cases := []struct {
		name string
		value gposPairAdjustment
		scale float64
		context *gposDeviceContext
	}{
		{
			name: "missing device context",
			value: gposPairAdjustment{XPlacement: 3, YPlacement: 4, XAdvance: 2, YAdvance: 1, Devices: [8]*gposDeviceTable{device}},
		},
		{
			name: "invalid variation index",
			value: gposPairAdjustment{XPlacement: 3, YPlacement: 4, XAdvance: 2, YAdvance: 1, Devices: [8]*gposDeviceTable{variation}},
			context: &gposDeviceContext{PPEM: 12},
		},
		{
			name: "device failure after earlier valid adjustment",
			value: gposPairAdjustment{XPlacement: 3, YPlacement: 4, XAdvance: 2, YAdvance: 1, Devices: [8]*gposDeviceTable{device, variation}},
			context: &gposDeviceContext{PPEM: 12},
		},
		{
			name: "non-finite scale",
			value: gposPairAdjustment{XPlacement: 3, XAdvance: 2},
			scale: math.Inf(1),
			context: &gposDeviceContext{PPEM: 12},
		},
		{
			name: "non-finite accumulated positioning",
			value: gposPairAdjustment{XPlacement: 3},
			scale: math.MaxFloat64,
			context: &gposDeviceContext{PPEM: 12},
		},
		{
			name: "negative resulting advance",
			value: gposPairAdjustment{XPlacement: 3, YPlacement: 4, XAdvance: -5, YAdvance: 1},
			context: &gposDeviceContext{PPEM: 12},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cluster := &ShapedCluster{XOffset: 7, YOffset: 8, Advance: 4, YAdvance: 9}
			before := *cluster
			scale := tc.scale
			if scale == 0 { scale = 2 }
			if err := applyOpenTypeGPOSValueRecord(cluster, tc.value, scale, tc.context); err == nil {
				t.Fatal("expected ValueRecord execution to fail")
			}
			if cluster.XOffset != before.XOffset || cluster.YOffset != before.YOffset ||
				cluster.Advance != before.Advance || cluster.YAdvance != before.YAdvance {
				t.Fatalf("failed ValueRecord execution mutated cluster: got (%v,%v,%v,%v), want (%v,%v,%v,%v)",
					cluster.XOffset, cluster.YOffset, cluster.Advance, cluster.YAdvance,
					before.XOffset, before.YOffset, before.Advance, before.YAdvance)
			}
		})
	}
}

func TestOpenTypeGPOSDeviceAdjustmentEvaluation(t *testing.T) {
	device := &gposDeviceTable{StartSize: 10, EndSize: 12, DeltaFormat: 1, Deltas: []int16{-1, 0, 1}}
	for _, tc := range []struct {
		ppem uint16
		want float64
	}{
		{ppem: 9, want: 0},
		{ppem: 10, want: -1},
		{ppem: 11, want: 0},
		{ppem: 12, want: 1},
		{ppem: 13, want: 0},
	} {
		got, err := evaluateOpenTypeDeviceAdjustment(device, tc.ppem, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got.Variation || got.Delta != tc.want {
			t.Fatalf("ppem %d adjustment = %+v, want delta %v", tc.ppem, got, tc.want)
		}
	}

	store := &itemVariationStore{
		AxisCount: 1,
		Regions: []variationRegion{{Axes: []variationRegionAxis{{Start: 0, Peak: 0.5, End: 1}}}},
		Data: []itemVariationData{{RegionIndices: []uint16{0}, Deltas: [][]int32{{8}}}},
	}
	variation := &gposDeviceTable{VariationIndex: true, OuterIndex: 0, InnerIndex: 0}
	coordinates := []float64{0.25}
	scalar, err := variationRegionScalar(store.Regions[0], coordinates)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(scalar-0.5) > 1e-9 {
		t.Fatalf("VariationIndex fixture scalar = %v, want 0.5 (region=%+v coordinates=%v)", scalar, store.Regions[0], coordinates)
	}
	directDelta, err := store.evaluateDelta(0, 0, coordinates)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(directDelta-4) > 1e-9 {
		t.Fatalf("direct ItemVariationStore delta = %v, want 4", directDelta)
	}
	got, err := evaluateOpenTypeDeviceAdjustment(variation, 12, store, coordinates)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Variation || math.Abs(got.Delta-4) > 1e-9 {
		t.Fatalf("VariationIndex adjustment = %+v, want design-unit delta 4 (region=%+v coordinates=%v directDelta=%v)", got, store.Regions[0], coordinates, directDelta)
	}
	if _, err := evaluateOpenTypeDeviceAdjustment(variation, 12, nil, []float64{0}); err == nil {
		t.Fatal("expected missing ItemVariationStore to fail")
	}

	for _, tc := range []struct {
		name string
		device *gposDeviceTable
		coordinates []float64
	}{
		{
			name: "outer index out of range",
			device: &gposDeviceTable{VariationIndex: true, OuterIndex: 1, InnerIndex: 0},
			coordinates: coordinates,
		},
		{
			name: "inner index out of range",
			device: &gposDeviceTable{VariationIndex: true, OuterIndex: 0, InnerIndex: 1},
			coordinates: coordinates,
		},
		{
			name: "coordinate axis count mismatch",
			device: variation,
			coordinates: nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := evaluateOpenTypeDeviceAdjustment(tc.device, 12, store, tc.coordinates); err == nil {
				t.Fatal("accepted invalid VariationIndex reference or coordinates")
			}
		})
	}
}
 
func TestOpenTypeGPOSAnchorDeviceAdjustmentsApplyToAttachments(t *testing.T) {
	store := &itemVariationStore{
		AxisCount: 1,
		Regions: []variationRegion{{Axes: []variationRegionAxis{{Start: 0, Peak: 0.5, End: 1}}}},
		Data: []itemVariationData{{RegionIndices: []uint16{0}, Deltas: [][]int32{{4}}}},
	}
	context := &gposDeviceContext{PPEM: 12, Store: store, Coordinates: []float64{0.25}}
	pixel := &gposDeviceTable{StartSize: 12, EndSize: 12, DeltaFormat: 1, Deltas: []int16{2}}
	variation := &gposDeviceTable{VariationIndex: true, OuterIndex: 0, InnerIndex: 0}

	t.Run("MarkToBase", func(t *testing.T) {
		shaped := &ShapedText{Clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 5}, {GlyphID: 2, HasGlyph: true}}}
		lookup := &gposMarkBaseLookup{
			marks: map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: gposMarkBaseAnchor{X: 3, Y: 5}}},
			bases: map[uint16][]*gposMarkBaseAnchor{1: {{X: 10, Y: 20, XDevice: pixel, YDevice: variation}}},
			classCount: 1,
		}
		if err := applyOpenTypeMarkToBaseWithLookup(shaped, lookup, nil, 2, context); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 11 || shaped.Clusters[1].YOffset != 34 { t.Fatalf("mark offset = (%v,%v), want (11,34)", shaped.Clusters[1].XOffset, shaped.Clusters[1].YOffset) }
	})

	t.Run("MarkToLigature", func(t *testing.T) {
		shaped := &ShapedText{Clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 5, LigatureComponents: []string{"f", "i"}}, {GlyphID: 2, HasGlyph: true}}}
		lookup := &gposMarkLigatureLookup{
			marks: map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: gposMarkBaseAnchor{X: 3, Y: 5}}},
			ligatures: map[uint16]gposMarkLigatureAttach{1: {Components: [][]*gposMarkBaseAnchor{nil, {{X: 10, Y: 20, XDevice: pixel, YDevice: variation}}}}},
			classCount: 1,
		}
		if err := applyOpenTypeMarkToLigatureWithLookup(shaped, lookup, nil, 2, context); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 11 || shaped.Clusters[1].YOffset != 34 { t.Fatalf("ligature mark offset = (%v,%v), want (11,34)", shaped.Clusters[1].XOffset, shaped.Clusters[1].YOffset) }
	})

	t.Run("MarkToLigatureAdvanceAccumulation", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 7, HasGlyph: true, Advance: math.MaxFloat64, LigatureComponents: []string{"f", "i"}},
			{GlyphID: 3, HasGlyph: true, Advance: math.MaxFloat64},
			{GlyphID: 4, HasGlyph: true},
		}}
		flags := &gposPairLookup{matchedAttachmentGlyphs: map[int]bool{1: true}}
		lookup := &gposMarkLigatureLookup{
			marks: map[uint16]gposMarkBaseRecord{
				3: {Class: 0},
				4: {Class: 0},
			},
			ligatures: map[uint16]gposMarkLigatureAttach{
				7: {Components: [][]*gposMarkBaseAnchor{{{}}, {{X: 1}}}},
			},
		}
		if err := applyOpenTypeMarkToLigatureWithLookup(&shaped, lookup, flags, 1); err == nil {
			t.Fatal("accepted overflowing MarkToLigature advance accumulation")
		}
		if shaped.Clusters[2].XOffset != 0 || shaped.Clusters[2].YOffset != 0 || flags.matchedAttachmentGlyphs[2] {
			t.Fatalf("failed MarkToLigature partially mutated mark: %+v", shaped.Clusters[2])
		}
	})
	t.Run("MarkToMark", func(t *testing.T) {
		shaped := &ShapedText{Clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 5, XOffset: 1, YOffset: 2}, {GlyphID: 2, HasGlyph: true}}}
		lookup := &gposMarkMarkLookup{
			marks: map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: gposMarkBaseAnchor{X: 3, Y: 5}}},
			mark2: map[uint16][]*gposMarkBaseAnchor{1: {{X: 10, Y: 20, XDevice: pixel, YDevice: variation}}},
			classCount: 1,
		}
		if err := applyOpenTypeMarkToMarkWithLookup(shaped, lookup, nil, 2, context); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 12 || shaped.Clusters[1].YOffset != 36 { t.Fatalf("Mark1 offset = (%v,%v), want (12,36)", shaped.Clusters[1].XOffset, shaped.Clusters[1].YOffset) }
	})

	t.Run("Cursive", func(t *testing.T) {
		shaped := &ShapedText{Clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 5}, {GlyphID: 2, HasGlyph: true}}}
		lookup := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
			1: {Exit: &gposMarkBaseAnchor{X: 10, Y: 20, XDevice: pixel}},
			2: {Entry: &gposMarkBaseAnchor{X: 3, Y: 5, YDevice: variation}},
		}}
		if err := applyOpenTypeCursivePositioningWithLookup(shaped, lookup, nil, 2, context); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 21 || shaped.Clusters[1].YOffset != 26 { t.Fatalf("cursive offset = (%v,%v), want (21,26)", shaped.Clusters[1].XOffset, shaped.Clusters[1].YOffset) }
	})
}



func TestOpenTypePairPositionFormat2DeviceSiblingBounds(t *testing.T) {
	fixture := func() []byte {
		data := make([]byte, 58)
		binary.BigEndian.PutUint16(data[0:], 2)
		binary.BigEndian.PutUint16(data[2:], 20) // Coverage
		binary.BigEndian.PutUint16(data[4:], 0x0040)
		binary.BigEndian.PutUint16(data[6:], 0x0020)
		binary.BigEndian.PutUint16(data[8:], 26) // ClassDef1
		binary.BigEndian.PutUint16(data[10:], 34) // ClassDef2
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 1)
		binary.BigEndian.PutUint16(data[16:], 42)
		binary.BigEndian.PutUint16(data[18:], 50)
		binary.BigEndian.PutUint16(data[20:], 1)
		binary.BigEndian.PutUint16(data[22:], 1)
		binary.BigEndian.PutUint16(data[24:], 3)
		binary.BigEndian.PutUint16(data[26:], 1)
		binary.BigEndian.PutUint16(data[28:], 3)
		binary.BigEndian.PutUint16(data[30:], 1)
		binary.BigEndian.PutUint16(data[32:], 0)
		binary.BigEndian.PutUint16(data[34:], 1)
		binary.BigEndian.PutUint16(data[36:], 4)
		binary.BigEndian.PutUint16(data[38:], 1)
		binary.BigEndian.PutUint16(data[40:], 0)
		for _, offset := range []int{42, 50} {
			binary.BigEndian.PutUint16(data[offset:], 12)
			binary.BigEndian.PutUint16(data[offset+2:], 12)
			binary.BigEndian.PutUint16(data[offset+4:], 1)
		}
		binary.BigEndian.PutUint16(data[48:], 0x4000)
		binary.BigEndian.PutUint16(data[56:], 0xc000)
		return data
	}

	t.Run("VariationIndex reference preserves outer and inner indices", func(t *testing.T) {
		data := fixture()
		binary.BigEndian.PutUint16(data[16:], 42)
		binary.BigEndian.PutUint16(data[18:], 42)
		binary.BigEndian.PutUint16(data[42:], 2)       // OuterIndex
		binary.BigEndian.PutUint16(data[44:], 7)       // InnerIndex
		binary.BigEndian.PutUint16(data[46:], 0x8000)  // VariationIndex format
		lookup, err := parseOpenTypePairPositionFormat2(data, 8)
		if err != nil {
			t.Fatalf("parse PairPos Format 2 VariationIndex: %v", err)
		}
		value := lookup.classMatrix[0]
		for _, field := range []int{2, 5} {
			device := value.Devices[field]
			if device == nil || !device.VariationIndex || device.OuterIndex != 2 || device.InnerIndex != 7 {
				t.Fatalf("ValueRecord Device[%d] = %+v, want VariationIndex outer=2 inner=7", field, device)
			}
		}
	})

	t.Run("VariationIndex ends exactly at next Device sibling", func(t *testing.T) {
		data := fixture()
		binary.BigEndian.PutUint16(data[18:], 48)
		binary.BigEndian.PutUint16(data[42:], 3)      // OuterIndex
		binary.BigEndian.PutUint16(data[44:], 9)      // InnerIndex
		binary.BigEndian.PutUint16(data[46:], 0x8000) // VariationIndex format
		binary.BigEndian.PutUint16(data[48:], 12)
		binary.BigEndian.PutUint16(data[50:], 12)
		binary.BigEndian.PutUint16(data[52:], 1)
		binary.BigEndian.PutUint16(data[54:], 0x4000)
		lookup, err := parseOpenTypePairPositionFormat2(data, 8)
		if err != nil {
			t.Fatalf("parse adjacent VariationIndex and Device siblings: %v", err)
		}
		value := lookup.classMatrix[0]
		if device := value.Devices[2]; device == nil || !device.VariationIndex || device.OuterIndex != 3 || device.InnerIndex != 9 {
			t.Fatalf("first ValueRecord VariationIndex = %+v, want outer=3 inner=9", device)
		}
		if device := value.Devices[5]; device == nil || device.VariationIndex || len(device.Deltas) != 1 || device.Deltas[0] != 1 {
			t.Fatalf("second ValueRecord Device = %+v, want one +1 delta", device)
		}
	})

	t.Run("shared Device reference is accepted", func(t *testing.T) {
		data := fixture()
		binary.BigEndian.PutUint16(data[18:], 42)
		lookup, err := parseOpenTypePairPositionFormat2(data, 8)
		if err != nil {
			t.Fatalf("parse shared PairPos format 2 Device reference: %v", err)
		}
		value := lookup.classMatrix[0]
		if value.Devices[2] == nil || value.Devices[5] == nil ||
			value.Devices[2].Deltas[0] != 1 || value.Devices[5].Deltas[0] != 1 {
			t.Fatalf("shared Device values = %+v, want both references to +1", value.Devices)
		}
	})

	t.Run("Device reference inside ClassDef is rejected", func(t *testing.T) {
		data := fixture()
		binary.BigEndian.PutUint16(data[16:], 27)
		if _, err := parseOpenTypePairPositionFormat2(data, 8); err == nil {
			t.Fatal("accepted Device reference overlapping ClassDef1")
		}
	})

	t.Run("Device reference inside Coverage is rejected", func(t *testing.T) {
		data := fixture()
		binary.BigEndian.PutUint16(data[16:], 21)
		if _, err := parseOpenTypePairPositionFormat2(data, 8); err == nil {
			t.Fatal("accepted Device reference overlapping Coverage")
		}
	})

	t.Run("Device reference inside ClassDef2 is rejected", func(t *testing.T) {
		data := fixture()
		binary.BigEndian.PutUint16(data[18:], 35)
		if _, err := parseOpenTypePairPositionFormat2(data, 8); err == nil {
			t.Fatal("accepted Device reference overlapping ClassDef2")
		}
	})

	t.Run("Device payload crossing next Device sibling is rejected", func(t *testing.T) {
		data := fixture()
		binary.BigEndian.PutUint16(data[18:], 48)
		if _, err := parseOpenTypePairPositionFormat2(data, 8); err == nil {
			t.Fatal("accepted Device payload crossing the next Device sibling")
		}
	})

	t.Run("final Device payload truncated at end of subtable is rejected", func(t *testing.T) {
		data := fixture()[:57]
		if _, err := parseOpenTypePairPositionFormat2(data, 8); err == nil {
			t.Fatal("accepted final Device payload truncated by the PairPos subtable boundary")
		}
	})
}


func TestOpenTypePairPositionFormat2EmptyMatrixDoesNotAllocate(t *testing.T) {
	// The final empty ClassDef format 1 header occupies bytes [28, 34).
	data := make([]byte, 34)
	binary.BigEndian.PutUint16(data[0:], 2)
	binary.BigEndian.PutUint16(data[2:], 16) // Coverage
	binary.BigEndian.PutUint16(data[8:], 22) // ClassDef1
	binary.BigEndian.PutUint16(data[10:], 28) // ClassDef2
	binary.BigEndian.PutUint16(data[12:], 0xffff)
	binary.BigEndian.PutUint16(data[14:], 0xffff)
	// Coverage format 1 contains glyph 1, so the pair is eligible.
	binary.BigEndian.PutUint16(data[16:], 1)
	binary.BigEndian.PutUint16(data[18:], 1)
	binary.BigEndian.PutUint16(data[20:], 1)
	// Empty ClassDef format 1 tables leave every glyph in implicit class 0.
	binary.BigEndian.PutUint16(data[22:], 1)
	binary.BigEndian.PutUint16(data[28:], 1)
	lookup, err := parseOpenTypePairPositionFormat2(data, 8)
	if err != nil {
		t.Fatalf("parse zero-sized class-pair ValueRecord matrix: %v", err)
	}
	if len(lookup.classMatrix) != 0 {
		t.Fatalf("empty ValueRecord matrix allocated %d entries, want none", len(lookup.classMatrix))
	}
	if adjustment, ok := lookup.adjustment(1, 2); !ok || adjustment != (gposPairAdjustment{}) {
		t.Fatalf("zero-sized class-pair matrix adjustment = %+v, matched=%v; want zero adjustment and match", adjustment, ok)
	}
}


func TestOpenTypePairPositionFormat2RejectsOutOfRangeClassDefinitions(t *testing.T) {
	base := func() []byte {
		data := make([]byte, 44)
		binary.BigEndian.PutUint16(data[0:], 2)
		binary.BigEndian.PutUint16(data[2:], 20) // Coverage
		binary.BigEndian.PutUint16(data[8:], 26) // ClassDef1
		binary.BigEndian.PutUint16(data[10:], 34) // ClassDef2
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 1)
		// Coverage contains glyph 3.
		binary.BigEndian.PutUint16(data[20:], 1)
		binary.BigEndian.PutUint16(data[22:], 1)
		binary.BigEndian.PutUint16(data[24:], 3)
		// ClassDef1 format 1 assigns glyph 3 to class zero.
		binary.BigEndian.PutUint16(data[26:], 1)
		binary.BigEndian.PutUint16(data[28:], 3)
		binary.BigEndian.PutUint16(data[30:], 1)
		binary.BigEndian.PutUint16(data[32:], 0)
		// ClassDef2 format 2 assigns glyph 4 to class zero.
		binary.BigEndian.PutUint16(data[34:], 2)
		binary.BigEndian.PutUint16(data[36:], 1)
		binary.BigEndian.PutUint16(data[38:], 4)
		binary.BigEndian.PutUint16(data[40:], 4)
		binary.BigEndian.PutUint16(data[42:], 0)
		return data
	}

	t.Run("ClassDef format 1 rejects class equal to class count", func(t *testing.T) {
		data := base()
		binary.BigEndian.PutUint16(data[32:], 1)
		if _, err := parseOpenTypePairPositionFormat2(data, 8); err == nil {
			t.Fatal("accepted ClassDef1 class value equal to Class1Count")
		}
	})

	t.Run("ClassDef format 2 rejects class equal to class count", func(t *testing.T) {
		data := base()
		binary.BigEndian.PutUint16(data[42:], 1)
		if _, err := parseOpenTypePairPositionFormat2(data, 8); err == nil {
			t.Fatal("accepted ClassDef2 class value equal to Class2Count")
		}
	})
}

func TestOpenTypePairPositionFormat2UsesImplicitClassZero(t *testing.T) {
	data := make([]byte, 44)
	binary.BigEndian.PutUint16(data[0:], 2)
	binary.BigEndian.PutUint16(data[2:], 20) // Coverage
	binary.BigEndian.PutUint16(data[8:], 26) // ClassDef1
	binary.BigEndian.PutUint16(data[10:], 34) // ClassDef2
	binary.BigEndian.PutUint16(data[12:], 2)
	binary.BigEndian.PutUint16(data[14:], 2)
	binary.BigEndian.PutUint16(data[20:], 1)
	binary.BigEndian.PutUint16(data[22:], 1)
	binary.BigEndian.PutUint16(data[24:], 3)
	// ClassDef1 format 1 assigns only glyph 3 to class 1.
	binary.BigEndian.PutUint16(data[26:], 1)
	binary.BigEndian.PutUint16(data[28:], 3)
	binary.BigEndian.PutUint16(data[30:], 1)
	binary.BigEndian.PutUint16(data[32:], 1)
	// Empty ClassDef2 format 1: every glyph implicitly belongs to class 0.
	binary.BigEndian.PutUint16(data[34:], 1)
	binary.BigEndian.PutUint16(data[36:], 0)
	binary.BigEndian.PutUint16(data[38:], 0)

	lookup, err := parseOpenTypePairPositionFormat2(data, 8)
	if err != nil {
		t.Fatalf("parse PairPos format 2 with implicit class zero: %v", err)
	}
	if lookup.class1[2] != 0 || lookup.class1[3] != 1 || lookup.class2[4] != 0 {
		t.Fatalf("implicit/explicit classes = class1[2]=%d class1[3]=%d class2[4]=%d, want 0/1/0",
			lookup.class1[2], lookup.class1[3], lookup.class2[4])
	}
	if _, ok := lookup.adjustment(3, 4); !ok {
		t.Fatal("covered glyph pair should resolve through class (1,0)")
	}
	if _, ok := lookup.adjustment(2, 4); ok {
		t.Fatal("first glyph outside Coverage matched PairPos format 2")
	}
}


func TestOpenTypePairPositionFormat2SelectsDistinctClassMatrixCells(t *testing.T) {
	data := make([]byte, 60)
	binary.BigEndian.PutUint16(data[0:], 2)
	binary.BigEndian.PutUint16(data[2:], 32) // Coverage
	binary.BigEndian.PutUint16(data[4:], 0x0004) // First XAdvance
	binary.BigEndian.PutUint16(data[6:], 0x0002) // Second YPlacement
	binary.BigEndian.PutUint16(data[8:], 40) // ClassDef1
	binary.BigEndian.PutUint16(data[10:], 50) // ClassDef2
	binary.BigEndian.PutUint16(data[12:], 2)
	binary.BigEndian.PutUint16(data[14:], 2)
	// Matrix order is class1-major, then class2.
	for i, record := range [][2]int16{{10, -1}, {20, -2}, {30, -3}, {40, -4}} {
		base := 16 + i*4
		binary.BigEndian.PutUint16(data[base:], uint16(record[0]))
		binary.BigEndian.PutUint16(data[base+2:], uint16(record[1]))
	}
	// Coverage includes first glyphs 3 and 4.
	binary.BigEndian.PutUint16(data[32:], 1)
	binary.BigEndian.PutUint16(data[34:], 2)
	binary.BigEndian.PutUint16(data[36:], 3)
	binary.BigEndian.PutUint16(data[38:], 4)
	// ClassDef1 format 1: glyph 3 -> class 1; glyph 4 -> class 0.
	binary.BigEndian.PutUint16(data[40:], 1)
	binary.BigEndian.PutUint16(data[42:], 3)
	binary.BigEndian.PutUint16(data[44:], 2)
	binary.BigEndian.PutUint16(data[46:], 1)
	binary.BigEndian.PutUint16(data[48:], 0)
	// ClassDef2 format 1: glyph 5 -> class 0; glyph 6 -> class 1.
	binary.BigEndian.PutUint16(data[50:], 1)
	binary.BigEndian.PutUint16(data[52:], 5)
	binary.BigEndian.PutUint16(data[54:], 2)
	binary.BigEndian.PutUint16(data[56:], 0)
	binary.BigEndian.PutUint16(data[58:], 1)

	lookup, err := parseOpenTypePairPositionFormat2(data, 8)
	if err != nil {
		t.Fatalf("parse multi-class PairPos format 2: %v", err)
	}
	cases := []struct {
		left, right uint16
		xAdvance    int16
		yAdvance    int16
	}{
		{4, 5, 10, -1}, // class 0,0
		{4, 6, 20, -2}, // class 0,1
		{3, 5, 30, -3}, // class 1,0
		{3, 6, 40, -4}, // class 1,1
	}
	for _, tc := range cases {
		adjustment, ok := lookup.adjustment(tc.left, tc.right)
		if !ok {
			t.Fatalf("class pair (%d,%d) was not matched", tc.left, tc.right)
		}
		if adjustment.XAdvance != tc.xAdvance || adjustment.SecondYPlacement != tc.yAdvance {
			t.Fatalf("class pair (%d,%d) adjustment = (%d,%d), want (%d,%d)",
				tc.left, tc.right, adjustment.XAdvance, adjustment.SecondYPlacement, tc.xAdvance, tc.yAdvance)
		}
	}

	adjustment, ok := lookup.adjustment(3, 6)
	if !ok {
		t.Fatal("covered class pair (3,6) was not found")
	}
	first, second := &ShapedCluster{}, &ShapedCluster{}
	if err := applyOpenTypeGPOSValueRecord(first, adjustment, 1, nil); err != nil {
		t.Fatalf("apply first class-matrix ValueRecord: %v", err)
	}
	if err := applyOpenTypeGPOSValueRecord(second, secondOpenTypeGPOSValueRecord(adjustment), 1, nil); err != nil {
		t.Fatalf("apply second class-matrix ValueRecord: %v", err)
	}
	if first.Advance != 40 || second.YOffset != -4 {
		t.Fatalf("class-matrix execution produced advance/offset %v/%v, want 40/-4", first.Advance, second.YOffset)
	}
}


// TestSelectedGPOSPairPositionFormat2FeatureExecution verifies that FeatureList
// selection reaches PairPos format 2 and that an unselected feature's lookup
// cannot alter the shaped run.


func TestSelectedGPOSSinglePositionFormat1UsesFirstMatchingSubtable(t *testing.T) {
	// One selected Lookup contains two SinglePos subtables that both match
	// glyph 3. The first subtable wins independently at every run position.
	gpos := make([]byte, 102)
	binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.0
	binary.BigEndian.PutUint16(gpos[4:], 10) // ScriptList
	binary.BigEndian.PutUint16(gpos[6:], 32) // FeatureList
	binary.BigEndian.PutUint16(gpos[8:], 58) // LookupList

	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 1)
	binary.BigEndian.PutUint16(gpos[28:], 0)

	binary.BigEndian.PutUint16(gpos[32:], 1)
	copy(gpos[34:38], "kern")
	binary.BigEndian.PutUint16(gpos[38:], 8)
	binary.BigEndian.PutUint16(gpos[42:], 1)
	binary.BigEndian.PutUint16(gpos[44:], 0)

	// Lookup 0 contains two ordered SinglePos format 1 subtables.
	binary.BigEndian.PutUint16(gpos[58:], 1)
	binary.BigEndian.PutUint16(gpos[60:], 6)
	binary.BigEndian.PutUint16(gpos[64:], 1)
	binary.BigEndian.PutUint16(gpos[68:], 2)
	binary.BigEndian.PutUint16(gpos[70:], 10)
	binary.BigEndian.PutUint16(gpos[72:], 24)

	writeSingleSubtable := func(start int, adjustment int16) {
		binary.BigEndian.PutUint16(gpos[start:], 1) // SinglePos format 1
		binary.BigEndian.PutUint16(gpos[start+2:], 8) // Coverage
		binary.BigEndian.PutUint16(gpos[start+4:], 4) // ValueFormat: XAdvance
		binary.BigEndian.PutUint16(gpos[start+6:], uint16(adjustment))
		binary.BigEndian.PutUint16(gpos[start+8:], 1) // Coverage format 1
		binary.BigEndian.PutUint16(gpos[start+10:], 1)
		binary.BigEndian.PutUint16(gpos[start+12:], 3)
	}
	writeSingleSubtable(74, -30)
	writeSingleSubtable(88, 99)

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}

	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("parse GPOS lookup with multiple SinglePos subtables: %v", err)
	}
	if len(lookups) != 2 || lookups[0].lookupListIndex != 0 || lookups[1].lookupListIndex != 0 {
		t.Fatalf("parsed subtable entries = %+v, want two subtables from Lookup 0", lookups)
	}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 3, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply GPOS lookup with multiple SinglePos subtables: %v", err)
	}
	if shaped.Clusters[0].Advance != 70 || shaped.Clusters[1].Advance != 70 {
		t.Fatalf("shaped advances = (%v, %v), want (70, 70): first-match state must be per glyph occurrence", shaped.Clusters[0].Advance, shaped.Clusters[1].Advance)
	}
}

func TestSelectedGPOSPairPositionFormat2MultipleLookupsAccumulate(t *testing.T) {
	gpos := make([]byte, 188)
	binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.0
	binary.BigEndian.PutUint16(gpos[4:], 10)
	binary.BigEndian.PutUint16(gpos[6:], 32)
	binary.BigEndian.PutUint16(gpos[8:], 58)

	// DFLT default LangSys selects both Feature indices 0 and 1.
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 2)
	binary.BigEndian.PutUint16(gpos[28:], 0)
	binary.BigEndian.PutUint16(gpos[30:], 1)

	// FeatureList records are sorted by tag: dist -> lookup 0 and kern -> lookup 1; both are selected.
	binary.BigEndian.PutUint16(gpos[32:], 2)
	copy(gpos[34:38], "dist")
	binary.BigEndian.PutUint16(gpos[38:], 14)
	copy(gpos[40:44], "kern")
	binary.BigEndian.PutUint16(gpos[44:], 20)
	binary.BigEndian.PutUint16(gpos[48:], 1)
	binary.BigEndian.PutUint16(gpos[50:], 0)
	binary.BigEndian.PutUint16(gpos[54:], 1)
	binary.BigEndian.PutUint16(gpos[56:], 1)

	// LookupList: two selected PairPos format 2 lookups. Their adjustments
	// must accumulate once each, in LookupList order.
	binary.BigEndian.PutUint16(gpos[58:], 2)
	binary.BigEndian.PutUint16(gpos[60:], 6)
	binary.BigEndian.PutUint16(gpos[62:], 68)

	writePairLookup := func(start int, firstAdjustment, secondAdjustment int16) {
		binary.BigEndian.PutUint16(gpos[start:], 2) // Pair Adjustment
		binary.BigEndian.PutUint16(gpos[start+4:], 1)
		binary.BigEndian.PutUint16(gpos[start+6:], 8)
		sub := start + 8
		binary.BigEndian.PutUint16(gpos[sub:], 2)
		binary.BigEndian.PutUint16(gpos[sub+2:], 32) // Coverage
		binary.BigEndian.PutUint16(gpos[sub+4:], 4)  // ValueFormat1: XAdvance
		binary.BigEndian.PutUint16(gpos[sub+6:], 4)  // ValueFormat2: XAdvance
		binary.BigEndian.PutUint16(gpos[sub+8:], 38) // ClassDef1
		binary.BigEndian.PutUint16(gpos[sub+10:], 46) // ClassDef2
		binary.BigEndian.PutUint16(gpos[sub+12:], 2)
		binary.BigEndian.PutUint16(gpos[sub+14:], 2)
		// The (1,1) class pair adjusts both glyphs in each Lookup.
		binary.BigEndian.PutUint16(gpos[sub+28:], uint16(firstAdjustment))
		binary.BigEndian.PutUint16(gpos[sub+30:], uint16(secondAdjustment))
		// Coverage format 1 contains first glyph 3.
		binary.BigEndian.PutUint16(gpos[sub+32:], 1)
		binary.BigEndian.PutUint16(gpos[sub+34:], 1)
		binary.BigEndian.PutUint16(gpos[sub+36:], 3)
		// ClassDef1: glyph 3 -> class 1.
		binary.BigEndian.PutUint16(gpos[sub+38:], 1)
		binary.BigEndian.PutUint16(gpos[sub+40:], 3)
		binary.BigEndian.PutUint16(gpos[sub+42:], 1)
		binary.BigEndian.PutUint16(gpos[sub+44:], 1)
		// ClassDef2: glyph 4 -> class 1.
		binary.BigEndian.PutUint16(gpos[sub+46:], 1)
		binary.BigEndian.PutUint16(gpos[sub+48:], 4)
		binary.BigEndian.PutUint16(gpos[sub+50:], 1)
		binary.BigEndian.PutUint16(gpos[sub+52:], 1)
	}
	writePairLookup(64, -30, 5)
	writePairLookup(126, 99, 7)

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}

	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("select GPOS PairPos format 2 lookups: %v", err)
	}
	if len(lookups) != 2 {
		t.Fatalf("selected lookup count = %d, want 2", len(lookups))
	}
	if lookups[0].lookupListIndex != 0 || lookups[1].lookupListIndex != 1 {
		t.Fatalf("selected lookup order = (%d, %d), want (0, 1)", lookups[0].lookupListIndex, lookups[1].lookupListIndex)
	}
	for i, want := range []struct{ first, second int16 }{{-30, 5}, {99, 7}} {
		adjustment, ok := lookups[i].adjustment(3, 4)
		if !ok || adjustment.XAdvance != want.first || adjustment.SecondXAdvance != want.second || !adjustment.SecondValueRecordPresent {
			t.Fatalf("selected lookup %d class pair adjustment = %+v, matched=%v; want (%d,%d) with explicit ValueRecord2", i, adjustment, ok, want.first, want.second)
		}
	}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		// A standalone default-ignorable scalar is retained as a glyphless
		// cluster and must not interrupt PairPos visible-glyph traversal.
		{Text: "\uFE0F", HasGlyph: false},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply selected GPOS PairPos format 2 across glyphless cluster: %v", err)
	}
	if shaped.Clusters[0].Advance != 169 || shaped.Clusters[1].Advance != 0 || shaped.Clusters[2].Advance != 112 {
		t.Fatalf("shaped advances = (%v, %v, %v), want (169, 0, 112); both Lookups must independently apply both ValueRecords to the same visible pair", shaped.Clusters[0].Advance, shaped.Clusters[1].Advance, shaped.Clusters[2].Advance)
	}
}

func TestSelectedGPOSPairPositionFormat2UsesFirstMatchingSubtable(t *testing.T) {
	// One selected Lookup contains two PairPos subtables that both match
	// glyph pair (3,4). The first subtable must win; the second must not
	// contribute another adjustment to the same pair occurrence.
	gpos := make([]byte, 166)
	binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.0
	binary.BigEndian.PutUint16(gpos[4:], 10) // ScriptList
	binary.BigEndian.PutUint16(gpos[6:], 32) // FeatureList
	binary.BigEndian.PutUint16(gpos[8:], 58) // LookupList

	// DFLT default LangSys selects Feature 0.
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 1)
	binary.BigEndian.PutUint16(gpos[28:], 0)

	// Feature 0 selects Lookup 0.
	binary.BigEndian.PutUint16(gpos[32:], 1)
	copy(gpos[34:38], "kern")
	binary.BigEndian.PutUint16(gpos[38:], 8)
	binary.BigEndian.PutUint16(gpos[42:], 1)
	binary.BigEndian.PutUint16(gpos[44:], 0)

	// Lookup 0 contains two ordered PairPos subtables at offsets 10 and 56.
	binary.BigEndian.PutUint16(gpos[58:], 1)
	binary.BigEndian.PutUint16(gpos[60:], 6)
	binary.BigEndian.PutUint16(gpos[64:], 2)
	binary.BigEndian.PutUint16(gpos[68:], 2)
	binary.BigEndian.PutUint16(gpos[70:], 10)
	binary.BigEndian.PutUint16(gpos[72:], 56)

	writePairSubtable := func(start int, adjustment int16) {
		// Keep the fixture self-sizing: each PairPos subtable occupies 50 bytes,
		// including the final ClassDef2 range record.
		if required := start + 50; len(gpos) < required {
			gpos = append(gpos, make([]byte, required-len(gpos))...)
		}
		binary.BigEndian.PutUint16(gpos[start:], 2) // PairPos format 2
		binary.BigEndian.PutUint16(gpos[start+2:], 24) // Coverage
		binary.BigEndian.PutUint16(gpos[start+4:], 4) // ValueFormat1: XAdvance
		binary.BigEndian.PutUint16(gpos[start+8:], 30) // ClassDef1
		binary.BigEndian.PutUint16(gpos[start+10:], 38) // ClassDef2
		binary.BigEndian.PutUint16(gpos[start+12:], 2) // Class1Count
		binary.BigEndian.PutUint16(gpos[start+14:], 2) // Class2Count
		binary.BigEndian.PutUint16(gpos[start+22:], uint16(adjustment)) // class pair (1,1)

		binary.BigEndian.PutUint16(gpos[start+24:], 1) // Coverage format 1
		binary.BigEndian.PutUint16(gpos[start+26:], 1)
		binary.BigEndian.PutUint16(gpos[start+28:], 3)

		binary.BigEndian.PutUint16(gpos[start+30:], 1) // ClassDef1 format 1
		binary.BigEndian.PutUint16(gpos[start+32:], 3)
		binary.BigEndian.PutUint16(gpos[start+34:], 1)
		binary.BigEndian.PutUint16(gpos[start+36:], 1)

		binary.BigEndian.PutUint16(gpos[start+38:], 1) // ClassDef2 format 1
		binary.BigEndian.PutUint16(gpos[start+40:], 4)
		binary.BigEndian.PutUint16(gpos[start+42:], 1)
		binary.BigEndian.PutUint16(gpos[start+44:], 1)
	}
	writePairSubtable(74, -30)
	writePairSubtable(120, 99)

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}

	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("parse GPOS lookup with multiple PairPos subtables: %v", err)
	}
	if len(lookups) != 2 || lookups[0].lookupListIndex != 0 || lookups[1].lookupListIndex != 0 {
		t.Fatalf("parsed subtable entries = %+v, want two subtables from Lookup 0", lookups)
	}
	for i, want := range []int16{-30, 99} {
		value, ok := lookups[i].adjustment(3, 4)
		if !ok || value.XAdvance != want {
			t.Fatalf("subtable %d adjustment = %+v, matched=%v; want XAdvance %d", i, value, ok, want)
		}
	}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply GPOS lookup with multiple PairPos subtables: %v", err)
	}
	if shaped.Clusters[0].Advance != 70 || shaped.Clusters[1].Advance != 100 ||
		shaped.Clusters[2].Advance != 70 || shaped.Clusters[3].Advance != 100 {
		t.Fatalf("shaped advances = (%v, %v, %v, %v), want (70, 100, 70, 100): first-match state must be per pair occurrence", shaped.Clusters[0].Advance, shaped.Clusters[1].Advance, shaped.Clusters[2].Advance, shaped.Clusters[3].Advance)
	}
}


func TestSelectedGPOSPairPositionFormat2CoverageFormat2(t *testing.T) {
	// One selected Lookup contains two PairPos subtables that both match
	// glyph pair (3,4). The first subtable must win; the second must not
	// contribute another adjustment to the same pair occurrence.
	gpos := make([]byte, 174) // Includes the final uint16 written by the second subtable fixture.
	binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.0
	binary.BigEndian.PutUint16(gpos[4:], 10) // ScriptList
	binary.BigEndian.PutUint16(gpos[6:], 32) // FeatureList
	binary.BigEndian.PutUint16(gpos[8:], 58) // LookupList

	// DFLT default LangSys selects Feature 0.
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 1)
	binary.BigEndian.PutUint16(gpos[28:], 0)

	// Feature 0 selects Lookup 0.
	binary.BigEndian.PutUint16(gpos[32:], 1)
	copy(gpos[34:38], "kern")
	binary.BigEndian.PutUint16(gpos[38:], 8)
	binary.BigEndian.PutUint16(gpos[42:], 1)
	binary.BigEndian.PutUint16(gpos[44:], 0)

	// Lookup 0 contains two ordered PairPos subtables at offsets 10 and 56.
	binary.BigEndian.PutUint16(gpos[58:], 1)
	binary.BigEndian.PutUint16(gpos[60:], 6)
	binary.BigEndian.PutUint16(gpos[64:], 2)
	binary.BigEndian.PutUint16(gpos[68:], 2)
	binary.BigEndian.PutUint16(gpos[70:], 10)
	binary.BigEndian.PutUint16(gpos[72:], 60)

	writePairSubtable := func(start int, adjustment int16) {
		binary.BigEndian.PutUint16(gpos[start:], 2) // PairPos format 2
		binary.BigEndian.PutUint16(gpos[start+2:], 24) // Coverage
		binary.BigEndian.PutUint16(gpos[start+4:], 4) // ValueFormat1: XAdvance
		binary.BigEndian.PutUint16(gpos[start+8:], 34) // ClassDef1 after Coverage format 2
		binary.BigEndian.PutUint16(gpos[start+10:], 42) // ClassDef2 after Coverage format 2
		binary.BigEndian.PutUint16(gpos[start+12:], 2) // Class1Count
		binary.BigEndian.PutUint16(gpos[start+14:], 2) // Class2Count
		binary.BigEndian.PutUint16(gpos[start+22:], uint16(adjustment)) // class pair (1,1)

		binary.BigEndian.PutUint16(gpos[start+24:], 2) // Coverage format 2
		binary.BigEndian.PutUint16(gpos[start+26:], 1)
		binary.BigEndian.PutUint16(gpos[start+28:], 3)
		binary.BigEndian.PutUint16(gpos[start+30:], 3)
		binary.BigEndian.PutUint16(gpos[start+32:], 0)

		binary.BigEndian.PutUint16(gpos[start+34:], 1) // ClassDef1 format 1
		binary.BigEndian.PutUint16(gpos[start+36:], 3)
		binary.BigEndian.PutUint16(gpos[start+38:], 1)
		binary.BigEndian.PutUint16(gpos[start+40:], 1)

		binary.BigEndian.PutUint16(gpos[start+42:], 1) // ClassDef2 format 1
		binary.BigEndian.PutUint16(gpos[start+44:], 4)
		binary.BigEndian.PutUint16(gpos[start+46:], 1)
		binary.BigEndian.PutUint16(gpos[start+48:], 1)
	}
	writePairSubtable(74, -30)
	writePairSubtable(124, 99)

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}

	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("parse GPOS lookup with multiple PairPos subtables: %v", err)
	}
	if len(lookups) != 2 || lookups[0].lookupListIndex != 0 || lookups[1].lookupListIndex != 0 {
		t.Fatalf("parsed subtable entries = %+v, want two subtables from Lookup 0", lookups)
	}
	for i, want := range []int16{-30, 99} {
		value, ok := lookups[i].adjustment(3, 4)
		if !ok || value.XAdvance != want {
			t.Fatalf("subtable %d adjustment = %+v, matched=%v; want XAdvance %d", i, value, ok, want)
		}
	}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply GPOS lookup with multiple PairPos subtables: %v", err)
	}
	if shaped.Clusters[0].Advance != 70 || shaped.Clusters[1].Advance != 100 ||
		shaped.Clusters[2].Advance != 70 || shaped.Clusters[3].Advance != 100 {
		t.Fatalf("shaped advances = (%v, %v, %v, %v), want (70, 100, 70, 100): first-match state must be per pair occurrence", shaped.Clusters[0].Advance, shaped.Clusters[1].Advance, shaped.Clusters[2].Advance, shaped.Clusters[3].Advance)
	}
}

func TestSelectedGPOSPairPositionFormat2MultipleLookupsPreserveValueRecordFields(t *testing.T) {
	gpos := make([]byte, 188)
	binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.0
	binary.BigEndian.PutUint16(gpos[4:], 10)
	binary.BigEndian.PutUint16(gpos[6:], 32)
	binary.BigEndian.PutUint16(gpos[8:], 58)

	// DFLT default LangSys selects both Feature indices 0 and 1.
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 2)
	binary.BigEndian.PutUint16(gpos[28:], 0)
	binary.BigEndian.PutUint16(gpos[30:], 1)

	// FeatureList records are sorted by tag: dist -> lookup 0 and kern -> lookup 1; both are selected.
	binary.BigEndian.PutUint16(gpos[32:], 2)
	copy(gpos[34:38], "dist")
	binary.BigEndian.PutUint16(gpos[38:], 14)
	copy(gpos[40:44], "kern")
	binary.BigEndian.PutUint16(gpos[44:], 20)
	binary.BigEndian.PutUint16(gpos[48:], 1)
	binary.BigEndian.PutUint16(gpos[50:], 0)
	binary.BigEndian.PutUint16(gpos[54:], 1)
	binary.BigEndian.PutUint16(gpos[56:], 1)

	// LookupList: two selected PairPos format 2 lookups. Their adjustments
	// must accumulate once each, in LookupList order.
	binary.BigEndian.PutUint16(gpos[58:], 2)
	binary.BigEndian.PutUint16(gpos[60:], 6)
	binary.BigEndian.PutUint16(gpos[62:], 68)

	writePairLookup := func(start int, firstFormat, secondFormat uint16, firstValue, secondValue int16) {
		binary.BigEndian.PutUint16(gpos[start:], 2) // Pair Adjustment
		binary.BigEndian.PutUint16(gpos[start+4:], 1)
		binary.BigEndian.PutUint16(gpos[start+6:], 8)
		sub := start + 8
		binary.BigEndian.PutUint16(gpos[sub:], 2)
		binary.BigEndian.PutUint16(gpos[sub+2:], 32) // Coverage follows the expanded matrix
		binary.BigEndian.PutUint16(gpos[sub+4:], firstFormat)
		binary.BigEndian.PutUint16(gpos[sub+6:], secondFormat)
		binary.BigEndian.PutUint16(gpos[sub+8:], 38) // ClassDef1
		binary.BigEndian.PutUint16(gpos[sub+10:], 46) // ClassDef2
		binary.BigEndian.PutUint16(gpos[sub+12:], 2)
		binary.BigEndian.PutUint16(gpos[sub+14:], 2)
		// Four matrix cells; the final (1,1) cell has both ValueRecords.
		for cell := 0; cell < 4; cell++ {
			first, second := int16(0), int16(0)
			if cell == 3 { first, second = firstValue, secondValue }
			at := sub + 16 + cell*4
			binary.BigEndian.PutUint16(gpos[at:], uint16(first))
			binary.BigEndian.PutUint16(gpos[at+2:], uint16(second))
		}
		// Coverage format 1 contains first glyph 3.
		binary.BigEndian.PutUint16(gpos[sub+32:], 1)
		binary.BigEndian.PutUint16(gpos[sub+34:], 1)
		binary.BigEndian.PutUint16(gpos[sub+36:], 3)
		// ClassDef1: glyph 3 -> class 1.
		binary.BigEndian.PutUint16(gpos[sub+38:], 1)
		binary.BigEndian.PutUint16(gpos[sub+40:], 3)
		binary.BigEndian.PutUint16(gpos[sub+42:], 1)
		binary.BigEndian.PutUint16(gpos[sub+44:], 1)
		// ClassDef2: glyph 4 -> class 1.
		binary.BigEndian.PutUint16(gpos[sub+46:], 1)
		binary.BigEndian.PutUint16(gpos[sub+48:], 4)
		binary.BigEndian.PutUint16(gpos[sub+50:], 1)
		binary.BigEndian.PutUint16(gpos[sub+52:], 1)
	}
	writePairLookup(64, 0x0004, 0x0002, -30, 11) // first XAdvance, second YPlacement
	writePairLookup(126, 0x0001, 0x0004, 5, 20) // first XPlacement, second XAdvance

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}

	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("select GPOS PairPos format 2 lookups: %v", err)
	}
	if len(lookups) != 2 {
		t.Fatalf("selected lookup count = %d, want 2", len(lookups))
	}
	if lookups[0].lookupListIndex != 0 || lookups[1].lookupListIndex != 1 {
		t.Fatalf("selected lookup order = (%d, %d), want (0, 1)", lookups[0].lookupListIndex, lookups[1].lookupListIndex)
	}
	first, ok := lookups[0].adjustment(3, 4)
	if !ok || first.XAdvance != -30 || first.SecondYPlacement != 11 {
		t.Fatalf("lookup 0 adjustment = %+v, matched=%v; want first XAdvance -30 and second YPlacement 11", first, ok)
	}
	second, ok := lookups[1].adjustment(3, 4)
	if !ok || second.XPlacement != 5 || second.SecondXAdvance != 20 {
		t.Fatalf("lookup 1 adjustment = %+v, matched=%v; want first XPlacement 5 and second XAdvance 20", second, ok)
	}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply selected GPOS PairPos format 2: %v", err)
	}
	if shaped.Clusters[0].Advance != 70 || shaped.Clusters[0].XOffset != 5 || shaped.Clusters[1].Advance != 120 || shaped.Clusters[1].YOffset != 11 {
		t.Fatalf("shaped clusters = (%+v, %+v); want first advance/x-offset (70, 5), second advance/y-offset (120, 11)", shaped.Clusters[0], shaped.Clusters[1])
	}
}

func TestSelectedGPOSPairPositionFormat2SharedLookupSelectedByMultipleFeatures(t *testing.T) {
	gpos := make([]byte, 188)
	binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.0
	binary.BigEndian.PutUint16(gpos[4:], 10)
	binary.BigEndian.PutUint16(gpos[6:], 32)
	binary.BigEndian.PutUint16(gpos[8:], 58)

	// DFLT default LangSys selects both Feature indices 0 and 1.
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 2)
	binary.BigEndian.PutUint16(gpos[28:], 0)
	binary.BigEndian.PutUint16(gpos[30:], 1)

	// FeatureList records are sorted by tag: dist -> lookup 0 and kern -> lookup 1; both are selected.
	binary.BigEndian.PutUint16(gpos[32:], 2)
	copy(gpos[34:38], "dist")
	binary.BigEndian.PutUint16(gpos[38:], 14)
	copy(gpos[40:44], "kern")
	binary.BigEndian.PutUint16(gpos[44:], 20)
	binary.BigEndian.PutUint16(gpos[48:], 1)
	binary.BigEndian.PutUint16(gpos[50:], 0)
	binary.BigEndian.PutUint16(gpos[54:], 1)
	binary.BigEndian.PutUint16(gpos[56:], 0)

	// LookupList: two selected PairPos format 2 lookups. Their adjustments
	// must accumulate once each, in LookupList order.
	binary.BigEndian.PutUint16(gpos[58:], 2)
	binary.BigEndian.PutUint16(gpos[60:], 6)
	binary.BigEndian.PutUint16(gpos[62:], 68)

	writePairLookup := func(start int, firstFormat, secondFormat uint16, firstValue, secondValue int16) {
		binary.BigEndian.PutUint16(gpos[start:], 2) // Pair Adjustment
		binary.BigEndian.PutUint16(gpos[start+4:], 1)
		binary.BigEndian.PutUint16(gpos[start+6:], 8)
		sub := start + 8
		binary.BigEndian.PutUint16(gpos[sub:], 2)
		binary.BigEndian.PutUint16(gpos[sub+2:], 32) // Coverage follows the expanded matrix
		binary.BigEndian.PutUint16(gpos[sub+4:], firstFormat)
		binary.BigEndian.PutUint16(gpos[sub+6:], secondFormat)
		binary.BigEndian.PutUint16(gpos[sub+8:], 38) // ClassDef1
		binary.BigEndian.PutUint16(gpos[sub+10:], 46) // ClassDef2
		binary.BigEndian.PutUint16(gpos[sub+12:], 2)
		binary.BigEndian.PutUint16(gpos[sub+14:], 2)
		// Four matrix cells; the final (1,1) cell has both ValueRecords.
		for cell := 0; cell < 4; cell++ {
			first, second := int16(0), int16(0)
			if cell == 3 { first, second = firstValue, secondValue }
			at := sub + 16 + cell*4
			binary.BigEndian.PutUint16(gpos[at:], uint16(first))
			binary.BigEndian.PutUint16(gpos[at+2:], uint16(second))
		}
		// Coverage format 1 contains first glyph 3.
		binary.BigEndian.PutUint16(gpos[sub+32:], 1)
		binary.BigEndian.PutUint16(gpos[sub+34:], 1)
		binary.BigEndian.PutUint16(gpos[sub+36:], 3)
		// ClassDef1: glyph 3 -> class 1.
		binary.BigEndian.PutUint16(gpos[sub+38:], 1)
		binary.BigEndian.PutUint16(gpos[sub+40:], 3)
		binary.BigEndian.PutUint16(gpos[sub+42:], 1)
		binary.BigEndian.PutUint16(gpos[sub+44:], 1)
		// ClassDef2: glyph 4 -> class 1.
		binary.BigEndian.PutUint16(gpos[sub+46:], 1)
		binary.BigEndian.PutUint16(gpos[sub+48:], 4)
		binary.BigEndian.PutUint16(gpos[sub+50:], 1)
		binary.BigEndian.PutUint16(gpos[sub+52:], 1)
	}
	writePairLookup(64, 0x0004, 0x0002, -30, 11) // first XAdvance, second YPlacement
	writePairLookup(126, 0x0001, 0x0004, 5, 20) // first XPlacement, second XAdvance

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}

	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("select GPOS PairPos format 2 lookups: %v", err)
	}
	if len(lookups) != 1 {
		t.Fatalf("selected lookup count = %d, want one deduplicated lookup", len(lookups))
	}
	if lookups[0].lookupListIndex != 0 {
		t.Fatalf("selected lookup index = %d, want 0", lookups[0].lookupListIndex)
	}
	first, ok := lookups[0].adjustment(3, 4)
	if !ok || first.XAdvance != -30 || first.SecondYPlacement != 11 {
		t.Fatalf("lookup 0 adjustment = %+v, matched=%v; want first XAdvance -30 and second YPlacement 11", first, ok)
	}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply selected GPOS PairPos format 2: %v", err)
	}
	if shaped.Clusters[0].Advance != 70 || shaped.Clusters[0].XOffset != 0 || shaped.Clusters[1].Advance != 100 || shaped.Clusters[1].YOffset != 11 {
		t.Fatalf("shared lookup shaped clusters = (%+v, %+v); want one application: first advance 70, second y-offset 11", shaped.Clusters[0], shaped.Clusters[1])
	}
}

func TestSelectedGPOSPairPositionFormat1MultipleLookupsAccumulateValueRecordFields(t *testing.T) {
	gpos := make([]byte, 132)
	binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.0
	binary.BigEndian.PutUint16(gpos[4:], 10)
	binary.BigEndian.PutUint16(gpos[6:], 32)
	binary.BigEndian.PutUint16(gpos[8:], 58)

	// DFLT selects two features; each feature selects a distinct PairPos lookup.
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 2)
	binary.BigEndian.PutUint16(gpos[28:], 0)
	binary.BigEndian.PutUint16(gpos[30:], 1)

	binary.BigEndian.PutUint16(gpos[32:], 2)
	copy(gpos[34:38], "dist")
	binary.BigEndian.PutUint16(gpos[38:], 14)
	copy(gpos[40:44], "kern")
	binary.BigEndian.PutUint16(gpos[44:], 20)
	binary.BigEndian.PutUint16(gpos[48:], 1)
	binary.BigEndian.PutUint16(gpos[50:], 0)
	binary.BigEndian.PutUint16(gpos[54:], 1)
	binary.BigEndian.PutUint16(gpos[56:], 1)

	binary.BigEndian.PutUint16(gpos[58:], 2)
	binary.BigEndian.PutUint16(gpos[60:], 6)
	binary.BigEndian.PutUint16(gpos[62:], 40)

	writePairLookup := func(start int, firstFormat, secondFormat uint16, firstValue, secondValue int16) {
		binary.BigEndian.PutUint16(gpos[start:], 2)
		binary.BigEndian.PutUint16(gpos[start+4:], 1)
		binary.BigEndian.PutUint16(gpos[start+6:], 8)
		sub := start + 8
		binary.BigEndian.PutUint16(gpos[sub:], 1) // PairPos format 1
		binary.BigEndian.PutUint16(gpos[sub+2:], 20) // Coverage follows the PairSet
		binary.BigEndian.PutUint16(gpos[sub+4:], firstFormat)
		binary.BigEndian.PutUint16(gpos[sub+6:], secondFormat)
		binary.BigEndian.PutUint16(gpos[sub+8:], 1)
		binary.BigEndian.PutUint16(gpos[sub+10:], 12)
		// One PairValueRecord for second glyph 4.
		binary.BigEndian.PutUint16(gpos[sub+12:], 1)
		binary.BigEndian.PutUint16(gpos[sub+14:], 4)
		binary.BigEndian.PutUint16(gpos[sub+16:], uint16(firstValue))
		binary.BigEndian.PutUint16(gpos[sub+18:], uint16(secondValue))
		// Coverage format 1 contains first glyph 3.
		binary.BigEndian.PutUint16(gpos[sub+20:], 1)
		binary.BigEndian.PutUint16(gpos[sub+22:], 1)
		binary.BigEndian.PutUint16(gpos[sub+24:], 3)
	}
	writePairLookup(64, 0x0004, 0x0002, -30, 11) // first XAdvance, second YPlacement
	writePairLookup(98, 0x0001, 0x0004, 5, 20) // first XPlacement, second XAdvance

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}

	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("select GPOS PairPos format 1 lookups: %v", err)
	}
	if len(lookups) != 2 {
		t.Fatalf("selected lookup count = %d, want 2", len(lookups))
	}
	for i, want := range []int{0, 1} {
		if lookups[i].lookupListIndex != want {
			t.Fatalf("lookup %d has LookupList index %d, want %d", i, lookups[i].lookupListIndex, want)
		}
	}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply selected GPOS PairPos format 1 lookups: %v", err)
	}
	if shaped.Clusters[0].Advance != 70 || shaped.Clusters[0].XOffset != 5 ||
		shaped.Clusters[1].Advance != 120 || shaped.Clusters[1].YOffset != 11 {
		t.Fatalf("shaped clusters = (%+v, %+v); want first advance/x-offset (70, 5), second advance/y-offset (120, 11)", shaped.Clusters[0], shaped.Clusters[1])
	}

	// Unsupported PairPos formats must fail explicitly instead of silently
	// dropping the selected lookup and producing incomplete positioning.
	// Build a fresh font snapshot with the malformed field already present so
	// both layout validation and selected-lookup parsing read the same bytes.
	malformedData := append([]byte(nil), font.data...)
	binary.BigEndian.PutUint16(malformedData[72:], 3)
	malformedFont := &FontContainer{data: malformedData, tables: font.tables}
	if _, err := malformedFont.parseSelectedGPOSPairLookups(nil); err == nil {
		t.Fatal("accepted unsupported selected PairPos format")
	}

	// Unknown lookup kinds referenced by contextual rules are retained for
	// contextual execution to reject, but a directly selected unknown lookup
	// must fail during feature parsing rather than becoming a no-op.
	unsupportedLookupData := append([]byte(nil), font.data...)
	binary.BigEndian.PutUint16(unsupportedLookupData[64:], 10)
	unsupportedLookupFont := &FontContainer{data: unsupportedLookupData, tables: font.tables}
	if _, err := unsupportedLookupFont.parseSelectedGPOSPairLookups(nil); err == nil {
		t.Fatal("accepted unsupported selected GPOS lookup type")
	}
}


func TestSelectedGPOSPairPositionFormat1CoverageFormat2(t *testing.T) {
	gpos := make([]byte, 140)
	binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.0
	binary.BigEndian.PutUint16(gpos[4:], 10)
	binary.BigEndian.PutUint16(gpos[6:], 32)
	binary.BigEndian.PutUint16(gpos[8:], 58)

	// DFLT selects two features; each feature selects a distinct PairPos lookup.
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 2)
	binary.BigEndian.PutUint16(gpos[28:], 0)
	binary.BigEndian.PutUint16(gpos[30:], 1)

	binary.BigEndian.PutUint16(gpos[32:], 2)
	copy(gpos[34:38], "dist")
	binary.BigEndian.PutUint16(gpos[38:], 14)
	copy(gpos[40:44], "kern")
	binary.BigEndian.PutUint16(gpos[44:], 20)
	binary.BigEndian.PutUint16(gpos[48:], 1)
	binary.BigEndian.PutUint16(gpos[50:], 0)
	binary.BigEndian.PutUint16(gpos[54:], 1)
	binary.BigEndian.PutUint16(gpos[56:], 1)

	binary.BigEndian.PutUint16(gpos[58:], 2)
	binary.BigEndian.PutUint16(gpos[60:], 6)
	binary.BigEndian.PutUint16(gpos[62:], 44)

	writePairLookup := func(start int, firstFormat, secondFormat uint16, firstValue, secondValue int16) {
		binary.BigEndian.PutUint16(gpos[start:], 2)
		binary.BigEndian.PutUint16(gpos[start+4:], 1)
		binary.BigEndian.PutUint16(gpos[start+6:], 8)
		sub := start + 8
		binary.BigEndian.PutUint16(gpos[sub:], 1) // PairPos format 1
		binary.BigEndian.PutUint16(gpos[sub+2:], 20) // Coverage follows the PairSet (format 2)
		binary.BigEndian.PutUint16(gpos[sub+4:], firstFormat)
		binary.BigEndian.PutUint16(gpos[sub+6:], secondFormat)
		binary.BigEndian.PutUint16(gpos[sub+8:], 1)
		binary.BigEndian.PutUint16(gpos[sub+10:], 12)
		// One PairValueRecord for second glyph 4.
		binary.BigEndian.PutUint16(gpos[sub+12:], 1)
		binary.BigEndian.PutUint16(gpos[sub+14:], 4)
		binary.BigEndian.PutUint16(gpos[sub+16:], uint16(firstValue))
		binary.BigEndian.PutUint16(gpos[sub+18:], uint16(secondValue))
		// Coverage format 2 maps glyph 3 to PairSet index 0.
		binary.BigEndian.PutUint16(gpos[sub+20:], 2)
		binary.BigEndian.PutUint16(gpos[sub+22:], 1)
		binary.BigEndian.PutUint16(gpos[sub+24:], 3)
		binary.BigEndian.PutUint16(gpos[sub+26:], 3)
		binary.BigEndian.PutUint16(gpos[sub+28:], 0)
	}
	writePairLookup(64, 0x0004, 0x0002, -30, 11) // first XAdvance, second YPlacement
	writePairLookup(102, 0x0001, 0x0004, 5, 20) // first XPlacement, second XAdvance

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}

	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("select GPOS PairPos format 1 lookups: %v", err)
	}
	if len(lookups) != 2 {
		t.Fatalf("selected lookup count = %d, want 2", len(lookups))
	}
	for i, want := range []int{0, 1} {
		if lookups[i].lookupListIndex != want {
			t.Fatalf("lookup %d has LookupList index %d, want %d", i, lookups[i].lookupListIndex, want)
		}
	}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 3, HasGlyph: true, Advance: 100},
		{GlyphID: 4, HasGlyph: true, Advance: 100},
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply selected GPOS PairPos format 1 lookups: %v", err)
	}
	if shaped.Clusters[0].Advance != 70 || shaped.Clusters[0].XOffset != 5 ||
		shaped.Clusters[1].Advance != 120 || shaped.Clusters[1].YOffset != 11 {
		t.Fatalf("shaped clusters = (%+v, %+v); want first advance/x-offset (70, 5), second advance/y-offset (120, 11)", shaped.Clusters[0], shaped.Clusters[1])
	}

	// Unsupported PairPos formats must fail explicitly instead of silently
	// dropping the selected lookup and producing incomplete positioning.
	// Build a fresh font snapshot with the malformed field already present so
	// both layout validation and selected-lookup parsing read the same bytes.
	malformedData := append([]byte(nil), font.data...)
	binary.BigEndian.PutUint16(malformedData[72:], 3)
	malformedFont := &FontContainer{data: malformedData, tables: font.tables}
	if _, err := malformedFont.parseSelectedGPOSPairLookups(nil); err == nil {
		t.Fatal("accepted unsupported selected PairPos format")
	}

	// Unknown lookup kinds referenced by contextual rules are retained for
	// contextual execution to reject, but a directly selected unknown lookup
	// must fail during feature parsing rather than becoming a no-op.
	unsupportedLookupData := append([]byte(nil), font.data...)
	binary.BigEndian.PutUint16(unsupportedLookupData[64:], 10)
	unsupportedLookupFont := &FontContainer{data: unsupportedLookupData, tables: font.tables}
	if _, err := unsupportedLookupFont.parseSelectedGPOSPairLookups(nil); err == nil {
		t.Fatal("accepted unsupported selected GPOS lookup type")
	}
}

func TestOpenTypePairPositionFormat1DeviceSiblingBounds(t *testing.T) {
	build := func(firstDeviceOffset, secondDeviceOffset int, size int) []byte {
		data := make([]byte, size)
		binary.BigEndian.PutUint16(data[0:], 1) // PairPos format 1
		binary.BigEndian.PutUint16(data[2:], 20) // Coverage
		binary.BigEndian.PutUint16(data[4:], 0x0040) // first XAdvanceDevice
		binary.BigEndian.PutUint16(data[6:], 0x0020) // second YPlacementDevice
		binary.BigEndian.PutUint16(data[8:], 1)
		binary.BigEndian.PutUint16(data[10:], 12)
		// PairSet with one second glyph and two Device offsets.
		binary.BigEndian.PutUint16(data[12:], 1)
		binary.BigEndian.PutUint16(data[14:], 4)
		binary.BigEndian.PutUint16(data[16:], uint16(firstDeviceOffset))
		binary.BigEndian.PutUint16(data[18:], uint16(secondDeviceOffset))
		// Coverage format 1 contains first glyph 3.
		binary.BigEndian.PutUint16(data[20:], 1)
		binary.BigEndian.PutUint16(data[22:], 1)
		binary.BigEndian.PutUint16(data[24:], 3)
		if size >= 32 {
			binary.BigEndian.PutUint16(data[26:], 12)
			binary.BigEndian.PutUint16(data[28:], 12)
			binary.BigEndian.PutUint16(data[30:], 1)
		}
		if size >= 34 {
			binary.BigEndian.PutUint16(data[32:], 0x4000) // +1 at PPEM 12
		} else if size == 33 {
			data[32] = 0x40 // only half of the required delta word
		}
		if size >= 42 {
			binary.BigEndian.PutUint16(data[34:], 12)
			binary.BigEndian.PutUint16(data[36:], 12)
			binary.BigEndian.PutUint16(data[38:], 1)
			binary.BigEndian.PutUint16(data[40:], 0xc000) // -1 at PPEM 12
		}
		return data
	}

	t.Run("distinct device tables resolve for both value records", func(t *testing.T) {
		pairs, err := parseOpenTypePairPositionFormat1(build(26, 34, 42), 8)
		if err != nil {
			t.Fatalf("parse PairPos format 1 Device references: %v", err)
		}
		value, ok := pairs[uint32(3)<<16|4]
		if !ok {
			t.Fatal("pair (3,4) missing")
		}
		if value.Devices[2] == nil || len(value.Devices[2].Deltas) != 1 || value.Devices[2].Deltas[0] != 1 {
			t.Fatalf("first ValueRecord Device = %+v, want +1", value.Devices[2])
		}
		if value.Devices[5] == nil || len(value.Devices[5].Deltas) != 1 || value.Devices[5].Deltas[0] != -1 {
			t.Fatalf("second ValueRecord Device = %+v, want -1", value.Devices[5])
		}
	})

	t.Run("shared device reference", func(t *testing.T) {
		pairs, err := parseOpenTypePairPositionFormat1(build(26, 26, 42), 8)
		if err != nil {
			t.Fatalf("parse shared PairPos format 1 Device reference: %v", err)
		}
		value := pairs[uint32(3)<<16|4]
		if value.Devices[2] == nil || value.Devices[5] == nil ||
			value.Devices[2].Deltas[0] != 1 || value.Devices[5].Deltas[0] != 1 {
			t.Fatalf("shared ValueRecord Device references = (%+v, %+v), want both +1", value.Devices[2], value.Devices[5])
		}
	})

	t.Run("device overlaps PairSet", func(t *testing.T) {
		if _, err := parseOpenTypePairPositionFormat1(build(14, 34, 42), 8); err == nil {
			t.Fatal("accepted Device table starting inside PairSet records")
		}
	})

	t.Run("device overlaps Coverage", func(t *testing.T) {
		if _, err := parseOpenTypePairPositionFormat1(build(22, 34, 42), 8); err == nil {
			t.Fatal("accepted Device table starting inside Coverage data")
		}
	})

	t.Run("truncated device payload", func(t *testing.T) {
		if _, err := parseOpenTypePairPositionFormat1(build(26, 0, 33), 8); err == nil {
			t.Fatal("accepted truncated first Device payload")
		}
	})
}


// TestOpenTypePositioningFeatureSelectionAlwaysIncludesRequiredFeature verifies
// that LangSys required features are retained even when their tags are not in
// the engine's optional-feature allow-list.




func TestSelectOpenTypeDefaultGSUBFeaturesIncludesCharacterCompositionAndLocalizedForms(t *testing.T) {
	data := make([]byte, 80)
	binary.BigEndian.PutUint16(data[0:], 1)
	copy(data[2:6], "DFLT")
	binary.BigEndian.PutUint16(data[6:], 8)
	binary.BigEndian.PutUint16(data[8:], 4) // Default LangSys.
	binary.BigEndian.PutUint16(data[14:], 0xffff)
	binary.BigEndian.PutUint16(data[16:], 4)
	for i := 0; i < 4; i++ {
		binary.BigEndian.PutUint16(data[18+i*2:], uint16(i))
	}

	const featureOffset = 32
	binary.BigEndian.PutUint16(data[featureOffset:], 4)
	for i, entry := range []struct {
		tag string
		offset uint16
	}{{"ccmp", 26}, {"liga", 30}, {"locl", 34}, {"rlig", 38}} {
		record := featureOffset + 2 + i*6
		copy(data[record:record+4], entry.tag)
		binary.BigEndian.PutUint16(data[record+4:], entry.offset)
		binary.BigEndian.PutUint16(data[featureOffset+int(entry.offset)+2:], 0)
	}

	got, err := selectOpenTypeDefaultFeatures(data, 0, featureOffset, "GSUB")
	if err != nil {
		t.Fatalf("select default GSUB shaping features: %v", err)
	}
	want := []int{0, 1, 2, 3}
	if len(got) != len(want) {
		t.Fatalf("selected GSUB feature indices = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("selected GSUB feature indices = %v, want %v", got, want)
		}
	}
}

func TestOpenTypeGSUBFeatureSelectionAlwaysIncludesRequiredFeature(t *testing.T) {
	makeLayout := func(required uint16, optional []uint16) []byte {
		data := make([]byte, 64)
		binary.BigEndian.PutUint16(data[0:], 1) // ScriptRecord count.
		copy(data[2:6], "DFLT")
		binary.BigEndian.PutUint16(data[6:], 8) // Script offset.
		binary.BigEndian.PutUint16(data[8:], 4) // Default LangSys offset.
		binary.BigEndian.PutUint16(data[14:], required)
		binary.BigEndian.PutUint16(data[16:], uint16(len(optional)))
		for i, index := range optional {
			binary.BigEndian.PutUint16(data[18+i*2:], index)
		}

		const featureOffset = 32
		binary.BigEndian.PutUint16(data[featureOffset:], 2)
		copy(data[featureOffset+2:featureOffset+6], "rlig")
		binary.BigEndian.PutUint16(data[featureOffset+6:], 16)
		copy(data[featureOffset+8:featureOffset+12], "xxxx")
		binary.BigEndian.PutUint16(data[featureOffset+12:], 24)
		return data
	}

	t.Run("unknown required feature precedes supported optional feature", func(t *testing.T) {
		data := makeLayout(1, []uint16{0})
		got, err := selectOpenTypeDefaultFeatures(data, 0, 32, "GSUB")
		if err != nil {
			t.Fatalf("select required and optional GSUB features: %v", err)
		}
		want := []int{1, 0}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("selected feature indices = %v, want %v", got, want)
		}
	})

	t.Run("required feature repeated in optional list is applied once", func(t *testing.T) {
		data := makeLayout(1, []uint16{1, 0})
		got, err := selectOpenTypeDefaultFeatures(data, 0, 32, "GSUB")
		if err != nil {
			t.Fatalf("select duplicate required GSUB feature: %v", err)
		}
		want := []int{1, 0}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("selected feature indices = %v, want %v", got, want)
		}
	})

	t.Run("out-of-range required feature is rejected", func(t *testing.T) {
		data := makeLayout(2, nil)
		if _, err := selectOpenTypeDefaultFeatures(data, 0, 32, "GSUB"); err == nil {
			t.Fatal("accepted required GSUB feature index outside FeatureList")
		}
	})
}

func TestOpenTypePositioningFeatureSelectionAlwaysIncludesRequiredFeature(t *testing.T) {
	makeLayout := func(required uint16, optional []uint16) []byte {
		data := make([]byte, 64)
		binary.BigEndian.PutUint16(data[0:], 1) // ScriptRecord count.
		copy(data[2:6], "DFLT")
		binary.BigEndian.PutUint16(data[6:], 8) // Script offset.
		binary.BigEndian.PutUint16(data[8:], 4) // Default LangSys offset.
		binary.BigEndian.PutUint16(data[10:], 0) // No named LangSys records.
		binary.BigEndian.PutUint16(data[12:], 0) // LookupOrder.
		binary.BigEndian.PutUint16(data[14:], required)
		binary.BigEndian.PutUint16(data[16:], uint16(len(optional)))
		for i, index := range optional {
			binary.BigEndian.PutUint16(data[18+i*2:], index)
		}

		const featureOffset = 32
		binary.BigEndian.PutUint16(data[featureOffset:], 2)
		// FeatureRecords are sorted by FeatureTag: kern precedes xxxx. Their tables are placed well inside the data bounds.
		copy(data[featureOffset+2:featureOffset+6], "kern")
		binary.BigEndian.PutUint16(data[featureOffset+6:], 16)
		copy(data[featureOffset+8:featureOffset+12], "xxxx")
		binary.BigEndian.PutUint16(data[featureOffset+12:], 24)
		return data
	}

	t.Run("unknown required feature is retained before supported optional feature", func(t *testing.T) {
		data := makeLayout(1, []uint16{0})
		got, err := selectOpenTypePositioningFeatures(data, 0, 32)
		if err != nil {
			t.Fatalf("select required and optional GPOS features: %v", err)
		}
		want := []int{1, 0}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("selected feature indices = %v, want %v", got, want)
		}
	})

	t.Run("required feature repeated in optional list is applied once", func(t *testing.T) {
		data := makeLayout(1, []uint16{1, 0})
		got, err := selectOpenTypePositioningFeatures(data, 0, 32)
		if err != nil {
			t.Fatalf("select duplicate required GPOS feature: %v", err)
		}
		want := []int{1, 0}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("selected feature indices = %v, want %v", got, want)
		}
	})

	t.Run("out-of-range required feature is rejected", func(t *testing.T) {
		data := makeLayout(2, nil)
		if _, err := selectOpenTypePositioningFeatures(data, 0, 32); err == nil {
			t.Fatal("accepted required feature index outside FeatureList")
		}
	})
}


func TestOpenTypePositioningFeatureTableBoundsAndReservedParams(t *testing.T) {
	build := func(firstLookupCount uint16) []byte {
		data := make([]byte, 30)
		binary.BigEndian.PutUint16(data[0:], 2) // FeatureRecord count.
		copy(data[2:6], "kern")
		binary.BigEndian.PutUint16(data[6:], 14)
		copy(data[8:12], "dist")
		binary.BigEndian.PutUint16(data[12:], 20)
		binary.BigEndian.PutUint16(data[14:], 0) // Reserved FeatureParams.
		binary.BigEndian.PutUint16(data[16:], firstLookupCount)
		binary.BigEndian.PutUint16(data[18:], 0)
		binary.BigEndian.PutUint16(data[20:], 0) // Adjacent FeatureParams.
		binary.BigEndian.PutUint16(data[22:], 1)
		binary.BigEndian.PutUint16(data[24:], 1)
		return data
	}

	t.Run("selected Feature is bounded by next sibling", func(t *testing.T) {
		data := build(2) // Claims two indices although only one fits before offset 20.
		feature, err := openTypeFeatureTable(data, 0, 0)
		if err != nil {
			t.Fatalf("resolve bounded Feature table: %v", err)
		}
		if len(feature) != 6 {
			t.Fatalf("bounded Feature length = %d, want 6", len(feature))
		}
		if _, err := openTypePositioningFeatureLookupIndices(feature); err == nil {
			t.Fatal("accepted Feature LookupIndexCount extending into the next Feature table")
		}
	})

	t.Run("FeatureParams cannot overlap lookup index array", func(t *testing.T) {
		feature := []byte{0, 1, 0, 0}
		if _, err := openTypePositioningFeatureLookupIndices(feature); err == nil {
			t.Fatal("accepted FeatureParams offset into Feature header")
		}
	})

	t.Run("valid nonzero FeatureParams offset", func(t *testing.T) {
		feature := []byte{0, 4, 0, 0, 0, 0}
		indices, err := openTypePositioningFeatureLookupIndices(feature)
		if err != nil {
			t.Fatalf("accepted valid optional FeatureParams offset: %v", err)
		}
		if len(indices) != 0 {
			t.Fatalf("lookup indices = %v, want none", indices)
		}
	})

	t.Run("valid empty Feature table", func(t *testing.T) {
		indices, err := openTypePositioningFeatureLookupIndices([]byte{0, 0, 0, 0})
		if err != nil {
			t.Fatalf("parse empty Feature table: %v", err)
		}
		if len(indices) != 0 {
			t.Fatalf("lookup indices = %v, want none", indices)
		}
	})
}


func TestSelectedGPOSFeatureVariationsReplaceBaseFeatureLookups(t *testing.T) {
	// GPOS 1.1: default LangSys selects feature 0 (kern). FeatureVariations
	// replaces its base Feature (lookup 0) with one selecting SinglePos lookup 1.
	gpos := make([]byte, 164)
	binary.BigEndian.PutUint16(gpos[0:], 1)
	binary.BigEndian.PutUint16(gpos[2:], 1)
	binary.BigEndian.PutUint16(gpos[4:], 14)  // ScriptList
	binary.BigEndian.PutUint16(gpos[6:], 42)  // FeatureList
	binary.BigEndian.PutUint16(gpos[8:], 60)  // LookupList
	binary.BigEndian.PutUint32(gpos[10:], 96)

	// ScriptList at 14; Script table at 22; LangSys at 30.
	binary.BigEndian.PutUint16(gpos[14:], 1)
	copy(gpos[16:20], "DFLT")
	binary.BigEndian.PutUint16(gpos[20:], 8)
	binary.BigEndian.PutUint16(gpos[22:], 8) // default LangSys offset
	binary.BigEndian.PutUint16(gpos[24:], 0) // language record count
	binary.BigEndian.PutUint16(gpos[30:], 0) // reserved lookupOrder
	binary.BigEndian.PutUint16(gpos[32:], 0xffff)
	binary.BigEndian.PutUint16(gpos[34:], 1)
	binary.BigEndian.PutUint16(gpos[36:], 0) // FeatureIndex 0

	// FeatureList at 42; kern Feature at 50 references base lookup 0.
	binary.BigEndian.PutUint16(gpos[42:], 1)
	copy(gpos[44:48], "kern")
	binary.BigEndian.PutUint16(gpos[48:], 8)
	binary.BigEndian.PutUint16(gpos[50:], 0) // FeatureParams
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 0) // Base lookup 0

	// LookupList at 60. Lookup 0 is an empty CursivePos used by the base Feature;
	// lookup 1 is SinglePos and is used by the alternate Feature.
	binary.BigEndian.PutUint16(gpos[60:], 2)
	binary.BigEndian.PutUint16(gpos[62:], 6)
	binary.BigEndian.PutUint16(gpos[64:], 12)
	binary.BigEndian.PutUint16(gpos[66:], 3)
	binary.BigEndian.PutUint16(gpos[72:], 1)
	binary.BigEndian.PutUint16(gpos[76:], 1)
	binary.BigEndian.PutUint16(gpos[78:], 8)
	binary.BigEndian.PutUint16(gpos[80:], 1) // SinglePos format 1
	binary.BigEndian.PutUint16(gpos[82:], 8) // Coverage offset
	binary.BigEndian.PutUint16(gpos[84:], 4) // XAdvance
	binary.BigEndian.PutUint16(gpos[86:], 25)
	binary.BigEndian.PutUint16(gpos[88:], 1) // Coverage format 1
	binary.BigEndian.PutUint16(gpos[90:], 1)
	binary.BigEndian.PutUint16(gpos[92:], 1) // Glyph 1

	// FeatureVariations at 96. ConditionSet is at 112; substitution is at 144.
	binary.BigEndian.PutUint16(gpos[96:], 1)
	binary.BigEndian.PutUint32(gpos[100:], 1)
	binary.BigEndian.PutUint32(gpos[104:], 16) // ConditionSet at byte 112
	binary.BigEndian.PutUint32(gpos[108:], 48) // FeatureTableSubstitution at byte 144

	// Both axis conditions must match: wght in [0.5, 0.75] and wdth in [0, 0.5].
	binary.BigEndian.PutUint16(gpos[112:], 2)
	binary.BigEndian.PutUint32(gpos[114:], 10)
	binary.BigEndian.PutUint32(gpos[118:], 18)
	binary.BigEndian.PutUint16(gpos[122:], 1) // wght Condition format 1
	binary.BigEndian.PutUint16(gpos[124:], 0) // axis index 0
	binary.BigEndian.PutUint16(gpos[126:], 0x2000)
	binary.BigEndian.PutUint16(gpos[128:], 0x3000)
	binary.BigEndian.PutUint16(gpos[130:], 1) // wdth Condition format 1
	binary.BigEndian.PutUint16(gpos[132:], 1) // axis index 1
	binary.BigEndian.PutUint16(gpos[134:], 0)
	binary.BigEndian.PutUint16(gpos[136:], 0x2000)
	binary.BigEndian.PutUint16(gpos[144:], 1)  // substitution major version
	binary.BigEndian.PutUint16(gpos[146:], 0)  // substitution minor version
	binary.BigEndian.PutUint16(gpos[148:], 1)
	binary.BigEndian.PutUint16(gpos[150:], 0) // replace feature 0
	binary.BigEndian.PutUint32(gpos[152:], 12)
	binary.BigEndian.PutUint16(gpos[156:], 0) // alternate FeatureParams
	binary.BigEndian.PutUint16(gpos[158:], 1)
	binary.BigEndian.PutUint16(gpos[160:], 1) // replacement lookup 1

	fontData := make([]byte, len(gpos)+20+10+6+56)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	fvarOffset := maxpOffset + 6
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 2)
	// fvar defines wght 100..900 (default 400) and wdth 50..200
	// (default 100). Both normalized axis conditions are required.
	fvar := fontData[int(fvarOffset):]
	binary.BigEndian.PutUint16(fvar[0:], 1)
	binary.BigEndian.PutUint16(fvar[4:], 16)
	binary.BigEndian.PutUint16(fvar[6:], 2)
	binary.BigEndian.PutUint16(fvar[8:], 2)
	binary.BigEndian.PutUint16(fvar[10:], 20)
	copy(fvar[16:20], "wght")
	binary.BigEndian.PutUint32(fvar[20:], uint32(100<<16))
	binary.BigEndian.PutUint32(fvar[24:], uint32(400<<16))
	binary.BigEndian.PutUint32(fvar[28:], uint32(900<<16))
	copy(fvar[36:40], "wdth")
	binary.BigEndian.PutUint32(fvar[40:], uint32(50<<16))
	binary.BigEndian.PutUint32(fvar[44:], uint32(100<<16))
	binary.BigEndian.PutUint32(fvar[48:], uint32(200<<16))
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
			"fvar": {Offset: fvarOffset, Length: 56},
		},
	}
	baseFeature, err := openTypeFeatureTable(gpos, 42, 0)
	if err != nil {
		t.Fatalf("read base GPOS Feature: %v", err)
	}
	baseIndices, err := openTypePositioningFeatureLookupIndices(baseFeature)
	if err != nil {
		t.Fatalf("read base GPOS Feature lookup indices: %v", err)
	}
	if len(baseIndices) != 1 || baseIndices[0] != 0 {
		t.Fatalf("base GPOS Feature lookup indices = %v, want [0]", baseIndices)
	}

	lookups, err := font.parseSelectedGPOSPairLookups(map[string]float64{"wght": 650})
	if err != nil {
		t.Fatalf("parse GPOS with FeatureVariations: %v", err)
	}
	if len(lookups) != 1 {
		t.Fatalf("selected lookup count = %d, want 1; lookups=%+v", len(lookups), lookups)
	}
	if lookups[0].lookupListIndex != 1 {
		t.Fatalf("selected lookup index = %d, want replacement lookup 1 (base lookup 0 must be replaced)", lookups[0].lookupListIndex)
	}
	if value := lookups[0].single[1]; value.XAdvance != 25 {
		t.Fatalf("replacement SinglePos value = %+v, want XAdvance 25", value)
	}
	shaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 100}}}
	if err := (SFNTShaper{Font: font, VariationCoordinates: map[string]float64{"wght": 650, "wdth": 100}}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply replacement GPOS SinglePos lookup: %v", err)
	}
	if shaped.Clusters[0].Advance != 125 {
		t.Fatalf("shaped advance = %v, want 125 from alternate Feature lookup", shaped.Clusters[0].Advance)
	}

	// The ConditionTable endpoints are inclusive. Coordinates immediately
	// outside the interval must retain the base Feature lookup list.
	for _, tc := range []struct {
		coordinate float64
		wantLookup int
		wantAlt    bool
	}{
		{coordinate: 99, wantLookup: -1},  // clamps to axis minimum
		{coordinate: 100, wantLookup: -1}, // normalized -1
		{coordinate: 400, wantLookup: -1}, // default normalized 0
		{coordinate: 649, wantLookup: -1},
		{coordinate: 650, wantLookup: 1, wantAlt: true},
		{coordinate: 700, wantLookup: 1, wantAlt: true},
		{coordinate: 776, wantLookup: -1},
		{coordinate: 900, wantLookup: -1}, // normalized +1
		{coordinate: 901, wantLookup: -1}, // clamps to axis maximum
	} {
		selected, selectErr := font.parseSelectedGPOSPairLookups(map[string]float64{"wght": tc.coordinate})
		if selectErr != nil {
			t.Fatalf("select GPOS Feature for wght=%v: %v", tc.coordinate, selectErr)
		}
		if tc.wantLookup < 0 {
			if len(selected) != 0 {
				t.Fatalf("wght=%v selected lookups=%+v, want no parsed subtable from the empty base lookup", tc.coordinate, selected)
			}
			continue
		}
		if len(selected) != 1 || selected[0].lookupListIndex != tc.wantLookup {
			t.Fatalf("wght=%v selected lookups=%+v, want lookup %d", tc.coordinate, selected, tc.wantLookup)
		}
		if selected[0].unsupported {
			t.Fatalf("wght=%v selected lookup unexpectedly marked unsupported: %+v", tc.coordinate, selected[0])
		}
	}
	// The alternate requires both axis conditions. The wdth endpoint 150
	// is inclusive; 151 normalizes above +0.5 and must retain the base Feature.
	for _, tc := range []struct {
		wdth       float64
		wantLookup int
	}{
		{wdth: 50, wantLookup: -1},
		{wdth: 100, wantLookup: 1},
		{wdth: 150, wantLookup: 1},
		{wdth: 151, wantLookup: -1},
		{wdth: 200, wantLookup: -1},
	} {
		selected, selectErr := font.parseSelectedGPOSPairLookups(map[string]float64{"wght": 650, "wdth": tc.wdth})
		if selectErr != nil {
			t.Fatalf("select GPOS Feature for wght=650 wdth=%v: %v", tc.wdth, selectErr)
		}
		if tc.wantLookup < 0 {
			if len(selected) != 0 {
				t.Fatalf("wght=650 wdth=%v selected lookups=%+v, want no parsed subtable from the empty base lookup", tc.wdth, selected)
			}
			continue
		}
		if len(selected) != 1 || selected[0].lookupListIndex != tc.wantLookup {
			t.Fatalf("wght=650 wdth=%v selected lookups=%+v, want lookup %d", tc.wdth, selected, tc.wantLookup)
		}
	}

	// Verify the selected alternate Feature affects final shaping only when
	// every axis condition matches. This checks the complete fvar normalization,
	// FeatureVariations selection, SinglePos parsing, and GPOS application path.
	for _, tc := range []struct {
		name        string
		coordinates map[string]float64
		wantAdvance float64
	}{
		{
			name:        "both axes match at interior coordinates",
			coordinates: map[string]float64{"wght": 650, "wdth": 100},
			wantAdvance: 125,
		},
		{
			name:        "both axes match at width upper endpoint",
			coordinates: map[string]float64{"wght": 650, "wdth": 150},
			wantAdvance: 125,
		},
		{
			name:        "width below condition",
			coordinates: map[string]float64{"wght": 650, "wdth": 50},
			wantAdvance: 100,
		},
		{
			name:        "width above condition",
			coordinates: map[string]float64{"wght": 650, "wdth": 151},
			wantAdvance: 100,
		},
		{
			name:        "weight below condition",
			coordinates: map[string]float64{"wght": 649, "wdth": 100},
			wantAdvance: 100,
		},
	} {
		t.Run("shaping/"+tc.name, func(t *testing.T) {
			shaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 100}}}
			shaper := SFNTShaper{Font: font, VariationCoordinates: tc.coordinates}
			if err := shaper.applyGPOSPairAdjustments(&shaped, 1); err != nil {
				t.Fatalf("apply GPOS with coordinates %v: %v", tc.coordinates, err)
			}
			if got := shaped.Clusters[0].Advance; got != tc.wantAdvance {
				t.Fatalf("shaped advance with coordinates %v = %v, want %v", tc.coordinates, got, tc.wantAdvance)
			}
		})
	}


}

func TestOpenTypeFeatureVariationsSelectionPreservesFeatureParams(t *testing.T) {
	for _, tag := range []string{"GSUB", "GPOS"} {
		t.Run(tag, func(t *testing.T) {
			data := make([]byte, 40)
			const variationsOffset = 4
			binary.BigEndian.PutUint16(data[variationsOffset:], 1)
			binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
			binary.BigEndian.PutUint32(data[variationsOffset+12:], 16) // substitution at +20
			substitution := variationsOffset + 16
			binary.BigEndian.PutUint16(data[substitution:], 1)
			binary.BigEndian.PutUint16(data[substitution+2:], 0)
			binary.BigEndian.PutUint16(data[substitution+4:], 1)
			binary.BigEndian.PutUint16(data[substitution+6:], 0)
			binary.BigEndian.PutUint32(data[substitution+8:], 12) // alternate at +32
			alternate := substitution + 12
			binary.BigEndian.PutUint16(data[alternate:], 6) // optional FeatureParams payload
			binary.BigEndian.PutUint16(data[alternate+2:], 1)
			binary.BigEndian.PutUint16(data[alternate+4:], 2)
			data[alternate+6] = 0xaa
			data[alternate+7] = 0xbb

			selected, err := selectOpenTypeFeatureVariations(data, variationsOffset, nil, nil, 1, tag)
			if err != nil {
				t.Fatalf("select alternate feature with FeatureParams: %v", err)
			}
			feature, ok := selected[0]
			if !ok || len(feature) != 8 {
				t.Fatalf("selected alternate Feature length = %d, present=%v; want 8", len(feature), ok)
			}
			if tag == "GPOS" {
				indices, err := openTypePositioningFeatureLookupIndices(feature)
				if err != nil {
					t.Fatalf("parse selected GPOS alternate Feature: %v", err)
				}
				if len(indices) != 1 || indices[0] != 2 {
					t.Fatalf("selected GPOS lookup indices = %v, want [2]", indices)
				}
			}

			for _, tc := range []struct {
				name   string
				offset uint16
			}{
				{name: "FeatureParams overlaps lookup indices", offset: 4},
				{name: "FeatureParams outside alternate Feature", offset: 9},
			} {
				t.Run(tc.name, func(t *testing.T) {
					binary.BigEndian.PutUint16(data[alternate:], tc.offset)
					if _, err := selectOpenTypeFeatureVariations(data, variationsOffset, nil, nil, 1, tag); err == nil {
						t.Fatalf("accepted invalid alternate FeatureParams offset %d", tc.offset)
					}
				})
			}
		})
	}
}


func TestOpenTypeFeatureVariationsZeroSubstitutionStopsSelection(t *testing.T) {
	for _, tc := range []struct {
		name string
		zeroSubstitution bool
	}{
		{name: "zero substitution offset", zeroSubstitution: true},
		{name: "empty substitution table"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := make([]byte, 52)
			const offset = 4
			binary.BigEndian.PutUint16(data[offset:], 1)
			binary.BigEndian.PutUint32(data[offset+4:], 2)
			// Both records are unconditional. The first record matches but
			// deliberately provides no replacement for any feature.
			if !tc.zeroSubstitution {
				binary.BigEndian.PutUint32(data[offset+12:], 24)
				binary.BigEndian.PutUint16(data[offset+24+4:], 0) // zero records
			}
			// The second record contains a replacement for feature zero.
			binary.BigEndian.PutUint32(data[offset+16+4:], 24)
			substitution := offset + 24
			if tc.zeroSubstitution {
				binary.BigEndian.PutUint16(data[substitution:], 1)
				binary.BigEndian.PutUint16(data[substitution+4:], 1)
				binary.BigEndian.PutUint16(data[substitution+6:], 0)
				binary.BigEndian.PutUint32(data[substitution+8:], 12)
				binary.BigEndian.PutUint16(data[substitution+12+2:], 1)
				binary.BigEndian.PutUint16(data[substitution+12+4:], 7)
			} else {
				// First record points at a valid empty substitution table.
				binary.BigEndian.PutUint16(data[substitution:], 1)
				binary.BigEndian.PutUint16(data[substitution+2:], 0)
				binary.BigEndian.PutUint16(data[substitution+4:], 0)
				// Second record's substitution table follows the first one.
				second := substitution + 6
				binary.BigEndian.PutUint16(data[second:], 1)
				binary.BigEndian.PutUint16(data[second+2:], 0)
				binary.BigEndian.PutUint16(data[second+4:], 1)
				binary.BigEndian.PutUint16(data[second+6:], 0)
				binary.BigEndian.PutUint32(data[second+8:], 12)
				binary.BigEndian.PutUint16(data[second+12+2:], 1)
				binary.BigEndian.PutUint16(data[second+12+4:], 7)
				// Point record 1 to the second substitution table.
				binary.BigEndian.PutUint32(data[offset+16+4:], 30)
			}
			selected, err := selectOpenTypeFeatureVariations(data, offset, nil, nil, 1, "GSUB")
			if err != nil {
				t.Fatalf("select first matching FeatureVariationRecord: %v", err)
			}
			if len(selected) != 0 {
				t.Fatalf("later matching record was applied after an empty first match: %v", selected)
			}
		})
	}
}


func TestOpenTypeFeatureVariationsReplacesMultipleFeatures(t *testing.T) {
	// One matching record replaces two distinct Feature tables. Alternate
	// offsets are relative to FeatureTableSubstitution and each replacement
	// carries a different lookup index.
	data := make([]byte, 50)
	const variationsOffset = 4
	binary.BigEndian.PutUint16(data[variationsOffset:], 1) // FeatureVariations 1.0
	binary.BigEndian.PutUint32(data[variationsOffset+4:], 1)
	binary.BigEndian.PutUint32(data[variationsOffset+12:], 16) // substitution at +20

	substitution := variationsOffset + 16
	binary.BigEndian.PutUint16(data[substitution:], 1)
	binary.BigEndian.PutUint16(data[substitution+2:], 0)
	binary.BigEndian.PutUint16(data[substitution+4:], 2)
	binary.BigEndian.PutUint16(data[substitution+6:], 0) // replace Feature 0
	binary.BigEndian.PutUint32(data[substitution+8:], 18)
	binary.BigEndian.PutUint16(data[substitution+12:], 1) // replace Feature 1
	binary.BigEndian.PutUint32(data[substitution+14:], 24)

	firstAlternate := substitution + 18
	binary.BigEndian.PutUint16(data[firstAlternate:], 0) // FeatureParams
	binary.BigEndian.PutUint16(data[firstAlternate+2:], 1)
	binary.BigEndian.PutUint16(data[firstAlternate+4:], 4)
	secondAlternate := substitution + 24
	binary.BigEndian.PutUint16(data[secondAlternate:], 0)
	binary.BigEndian.PutUint16(data[secondAlternate+2:], 1)
	binary.BigEndian.PutUint16(data[secondAlternate+4:], 5)

	selected, err := selectOpenTypeFeatureVariations(data, variationsOffset, nil, nil, 2, "GPOS")
	if err != nil {
		t.Fatalf("select multiple alternate Features: %v", err)
	}
	for featureIndex, wantLookup := range map[int]uint16{0: 4, 1: 5} {
		feature, ok := selected[featureIndex]
		if !ok {
			t.Fatalf("alternate Feature %d missing from result: %v", featureIndex, selected)
		}
		if len(feature) != 6 {
			t.Fatalf("alternate Feature %d length = %d, want 6", featureIndex, len(feature))
		}
		if got := binary.BigEndian.Uint16(feature[4:]); got != wantLookup {
			t.Fatalf("alternate Feature %d lookup = %d, want %d", featureIndex, got, wantLookup)
		}
		indices, err := openTypePositioningFeatureLookupIndices(feature)
		if err != nil {
			t.Fatalf("parse alternate GPOS Feature %d: %v", featureIndex, err)
		}
		if len(indices) != 1 || indices[0] != int(wantLookup) {
			t.Fatalf("alternate GPOS Feature %d lookup indices = %v, want [%d]", featureIndex, indices, wantLookup)
		}
	}
	if len(selected) != 2 {
		t.Fatalf("selected alternate Feature count = %d, want 2", len(selected))
	}
}


func TestOpenTypeFeatureVariationsFirstMatchingRecordReplacesMultipleFeatures(t *testing.T) {
	// Both records match unconditionally and each replaces Feature 0 and 1.
	// The first record must win as a whole: neither alternate from the later
	// record may leak into the selected replacement map.
	data := make([]byte, 88)
	const offset = 4
	binary.BigEndian.PutUint16(data[offset:], 1) // FeatureVariations 1.0
	binary.BigEndian.PutUint32(data[offset+4:], 2)
	binary.BigEndian.PutUint32(data[offset+8+4:], 24) // first substitution
	binary.BigEndian.PutUint32(data[offset+16+4:], 54) // second substitution

	for recordIndex, lookupIndices := range [][]uint16{{4, 5}, {6, 7}} {
		substitution := offset + 24 + recordIndex*30
		binary.BigEndian.PutUint16(data[substitution:], 1)
		binary.BigEndian.PutUint16(data[substitution+2:], 0)
		binary.BigEndian.PutUint16(data[substitution+4:], 2)
		binary.BigEndian.PutUint16(data[substitution+6:], 0)
		binary.BigEndian.PutUint32(data[substitution+8:], 18)
		binary.BigEndian.PutUint16(data[substitution+12:], 1)
		binary.BigEndian.PutUint32(data[substitution+14:], 24)

		for featureIndex, lookupIndex := range lookupIndices {
			feature := substitution + 18 + featureIndex*6
			binary.BigEndian.PutUint16(data[feature:], 0)
			binary.BigEndian.PutUint16(data[feature+2:], 1)
			binary.BigEndian.PutUint16(data[feature+4:], lookupIndex)
		}
	}

	selected, err := selectOpenTypeFeatureVariations(data, offset, nil, nil, 2, "GPOS")
	if err != nil {
		t.Fatalf("select first matching multi-Feature record: %v", err)
	}
	for featureIndex, wantLookup := range map[int]uint16{0: 4, 1: 5} {
		feature, ok := selected[featureIndex]
		if !ok {
			t.Fatalf("Feature %d missing from first matching record: %v", featureIndex, selected)
		}
		if len(feature) != 6 {
			t.Fatalf("Feature %d alternate length = %d, want 6", featureIndex, len(feature))
		}
		if got := binary.BigEndian.Uint16(feature[4:]); got != wantLookup {
			t.Fatalf("Feature %d lookup = %d, want first record lookup %d", featureIndex, got, wantLookup)
		}
		indices, err := openTypePositioningFeatureLookupIndices(feature)
		if err != nil {
			t.Fatalf("parse alternate GPOS Feature %d: %v", featureIndex, err)
		}
		if len(indices) != 1 || indices[0] != int(wantLookup) {
			t.Fatalf("alternate GPOS Feature %d lookup indices = %v, want [%d]", featureIndex, indices, wantLookup)
		}
	}
	if len(selected) != 2 {
		t.Fatalf("selected Feature count = %d, want 2", len(selected))
	}
}


func TestSelectedGPOSFeatureVariationsCombineMultipleFeatureLookups(t *testing.T) {
	// Two LangSys-selected Features are both replaced by one matching
	// FeatureVariationRecord. Their distinct SinglePos lookups must remain
	// ordered and both contribute to the final glyph advance.
	gpos := make([]byte, 332)
	binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.1
	binary.BigEndian.PutUint16(gpos[2:], 1)
	binary.BigEndian.PutUint16(gpos[4:], 14)  // ScriptList
	binary.BigEndian.PutUint16(gpos[6:], 260) // FeatureList
	binary.BigEndian.PutUint16(gpos[8:], 60)  // LookupList
	binary.BigEndian.PutUint32(gpos[10:], 286) // FeatureVariations

	// DFLT Script with a default LangSys selecting Feature 0 and Feature 1.
	binary.BigEndian.PutUint16(gpos[14:], 1)
	copy(gpos[16:20], "DFLT")
	binary.BigEndian.PutUint16(gpos[20:], 8)
	binary.BigEndian.PutUint16(gpos[22:], 8)
	binary.BigEndian.PutUint16(gpos[24:], 0)
	binary.BigEndian.PutUint16(gpos[30:], 0)
	binary.BigEndian.PutUint16(gpos[32:], 0xffff)
	binary.BigEndian.PutUint16(gpos[34:], 2)
	binary.BigEndian.PutUint16(gpos[36:], 0)
	binary.BigEndian.PutUint16(gpos[38:], 1)

	// Three lookups: the base Features share an empty CursivePos lookup and
	// the replacement Features select two SinglePos lookups.
	binary.BigEndian.PutUint16(gpos[60:], 3)
	binary.BigEndian.PutUint16(gpos[62:], 8)   // lookup 0 at 68
	binary.BigEndian.PutUint16(gpos[64:], 14)  // lookup 1 at 74
	binary.BigEndian.PutUint16(gpos[66:], 170) // lookup 2 at 230
	binary.BigEndian.PutUint16(gpos[68:], 3)
	binary.BigEndian.PutUint16(gpos[74:], 1)
	binary.BigEndian.PutUint16(gpos[78:], 1)
	binary.BigEndian.PutUint16(gpos[80:], 8)
	binary.BigEndian.PutUint16(gpos[82:], 1)
	binary.BigEndian.PutUint16(gpos[84:], 8)
	binary.BigEndian.PutUint16(gpos[86:], 4)
	binary.BigEndian.PutUint16(gpos[88:], 25)
	binary.BigEndian.PutUint16(gpos[90:], 1)
	binary.BigEndian.PutUint16(gpos[92:], 1)
	binary.BigEndian.PutUint16(gpos[94:], 1)

	binary.BigEndian.PutUint16(gpos[230:], 1)
	binary.BigEndian.PutUint16(gpos[234:], 1)
	binary.BigEndian.PutUint16(gpos[236:], 8)
	binary.BigEndian.PutUint16(gpos[238:], 1)
	binary.BigEndian.PutUint16(gpos[240:], 8)
	binary.BigEndian.PutUint16(gpos[242:], 4)
	binary.BigEndian.PutUint16(gpos[244:], 40)
	binary.BigEndian.PutUint16(gpos[246:], 1)
	binary.BigEndian.PutUint16(gpos[248:], 1)
	binary.BigEndian.PutUint16(gpos[250:], 1)

	// One unconditional FeatureVariationRecord replaces both Features.
// Keep this peer structure after the LookupList and FeatureList so neither
// top-level list is truncated by the next structure's boundary.
	binary.BigEndian.PutUint16(gpos[286:], 1)
	binary.BigEndian.PutUint32(gpos[290:], 1)
	binary.BigEndian.PutUint32(gpos[298:], 16) // substitution at 302
	binary.BigEndian.PutUint16(gpos[302:], 1)
	binary.BigEndian.PutUint16(gpos[304:], 0)
	binary.BigEndian.PutUint16(gpos[306:], 2)
	binary.BigEndian.PutUint16(gpos[308:], 0)
	binary.BigEndian.PutUint32(gpos[310:], 18) // alternate Feature 0 at 320
	binary.BigEndian.PutUint16(gpos[314:], 1)
	binary.BigEndian.PutUint32(gpos[316:], 24) // alternate Feature 1 at 326
	for _, alternate := range []struct {
		offset int
		lookup uint16
	}{{320, 1}, {326, 2}} {
		binary.BigEndian.PutUint16(gpos[alternate.offset:], 0)
		binary.BigEndian.PutUint16(gpos[alternate.offset+2:], 1)
		binary.BigEndian.PutUint16(gpos[alternate.offset+4:], alternate.lookup)
	}

	// Base Feature tables both point at valid empty CursivePos lookup 0.
	binary.BigEndian.PutUint16(gpos[260:], 2)
	copy(gpos[262:266], "kern")
	binary.BigEndian.PutUint16(gpos[266:], 14)
	copy(gpos[268:272], "mark")
	binary.BigEndian.PutUint16(gpos[272:], 20)
	for _, feature := range []int{274, 280} {
		binary.BigEndian.PutUint16(gpos[feature:], 0)
		binary.BigEndian.PutUint16(gpos[feature+2:], 1)
		binary.BigEndian.PutUint16(gpos[feature+4:], 0)
	}

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 2)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}

	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("parse GPOS with two replaced Features: %v", err)
	}
	if len(lookups) != 2 {
		t.Fatalf("selected lookup count = %d, want 2: %+v", len(lookups), lookups)
	}
	for i, want := range []struct {
		index  int
		advance int16
	}{{1, 25}, {2, 40}} {
		if lookups[i].lookupListIndex != want.index {
			t.Fatalf("lookup[%d] index = %d, want %d", i, lookups[i].lookupListIndex, want.index)
		}
		if got := lookups[i].single[1].XAdvance; int(got) != int(want.advance) {
			t.Fatalf("lookup[%d] glyph 1 XAdvance = %v, want %v", i, got, want.advance)
		}
	}
	shaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 100}}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply both alternate GPOS lookups: %v", err)
	}
	if got := shaped.Clusters[0].Advance; got != 165 {
		t.Fatalf("combined alternate GPOS advance = %v, want 165", got)
	}

	// If both alternate Features reference the same lookup, the selected
	// LookupList index is executed only once.
	// Mutate the backing font data: FontContainer owns a copy of the GPOS bytes.
	binary.BigEndian.PutUint16(font.data[330:], 1)
	lookups, err = font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("parse duplicate alternate GPOS lookup references: %v", err)
	}
	if len(lookups) != 1 || lookups[0].lookupListIndex != 1 {
		t.Fatalf("duplicate lookup references produced %+v, want one lookup 1", lookups)
	}
	shaped = ShapedText{Clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 100}}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply deduplicated alternate GPOS lookup: %v", err)
	}
	if got := shaped.Clusters[0].Advance; got != 125 {
		t.Fatalf("deduplicated alternate GPOS advance = %v, want 125", got)
	}
}


func TestSelectedGPOSFeatureVariationsExecuteAlternateExtensionLookup(t *testing.T) {
	// The selected alternate Feature points at an ExtensionPos lookup (type 9),
	// which wraps a SinglePos subtable. Verify the complete replacement,
	// extension dispatch, and shaping path rather than only parsing its bytes.
	gpos := make([]byte, 70040)
	binary.BigEndian.PutUint16(gpos[0:], 1)
	binary.BigEndian.PutUint16(gpos[2:], 1)
	binary.BigEndian.PutUint16(gpos[4:], 14)
	binary.BigEndian.PutUint16(gpos[6:], 42)
	binary.BigEndian.PutUint16(gpos[8:], 60)
	binary.BigEndian.PutUint32(gpos[10:], 70000)

	// DFLT default LangSys selects Feature 0.
	binary.BigEndian.PutUint16(gpos[14:], 1)
	copy(gpos[16:20], "DFLT")
	binary.BigEndian.PutUint16(gpos[20:], 8)
	binary.BigEndian.PutUint16(gpos[22:], 8)
	binary.BigEndian.PutUint16(gpos[30:], 0)
	binary.BigEndian.PutUint16(gpos[32:], 0xffff)
	binary.BigEndian.PutUint16(gpos[34:], 1)
	binary.BigEndian.PutUint16(gpos[36:], 0)

	// Base Feature selects empty CursivePos lookup 0; the alternate selects lookup 1.
	binary.BigEndian.PutUint16(gpos[42:], 1)
	copy(gpos[44:48], "kern")
	binary.BigEndian.PutUint16(gpos[48:], 8)
	binary.BigEndian.PutUint16(gpos[50:], 0)
	binary.BigEndian.PutUint16(gpos[52:], 1)
	binary.BigEndian.PutUint16(gpos[54:], 0)

	// Lookup 0 is the empty base CursivePos lookup. Lookup 1 is ExtensionPos wrapping SinglePos.
	binary.BigEndian.PutUint16(gpos[60:], 2)
	binary.BigEndian.PutUint16(gpos[62:], 6)
	binary.BigEndian.PutUint16(gpos[64:], 12)
	binary.BigEndian.PutUint16(gpos[66:], 3) // valid unselected CursivePos lookup
	binary.BigEndian.PutUint16(gpos[72:], 9)
	binary.BigEndian.PutUint16(gpos[76:], 1)
	binary.BigEndian.PutUint16(gpos[78:], 8)
	binary.BigEndian.PutUint16(gpos[80:], 1) // ExtensionPos format 1
	binary.BigEndian.PutUint16(gpos[82:], 1) // wrapped SinglePos lookup type
	// The wrapped SinglePos begins beyond 64 KiB, requiring the full 32-bit ExtensionOffset.
	binary.BigEndian.PutUint32(gpos[84:], 69892)
	binary.BigEndian.PutUint16(gpos[69972:], 1) // SinglePos format 1
	binary.BigEndian.PutUint16(gpos[69974:], 8) // Coverage offset
	binary.BigEndian.PutUint16(gpos[69976:], 4)
	binary.BigEndian.PutUint16(gpos[69978:], 25) // XAdvance
	binary.BigEndian.PutUint16(gpos[69980:], 1)  // Coverage format 1
	binary.BigEndian.PutUint16(gpos[69982:], 1)
	binary.BigEndian.PutUint16(gpos[69984:], 1) // Glyph 1

	// An unconditional FeatureVariationRecord replaces Feature 0.
	binary.BigEndian.PutUint16(gpos[70000:], 1) // FeatureVariations major version
	binary.BigEndian.PutUint16(gpos[70002:], 0) // minor version
	binary.BigEndian.PutUint32(gpos[70004:], 1) // one FeatureVariationRecord
	binary.BigEndian.PutUint32(gpos[70008:], 0)  // unconditional ConditionSet
	binary.BigEndian.PutUint32(gpos[70012:], 16) // substitution at 70016
	binary.BigEndian.PutUint16(gpos[70016:], 1)
	binary.BigEndian.PutUint16(gpos[70020:], 1)
	binary.BigEndian.PutUint16(gpos[70022:], 0)
	binary.BigEndian.PutUint32(gpos[70024:], 14) // alternate Feature at 70030
	binary.BigEndian.PutUint16(gpos[70030:], 0)
	binary.BigEndian.PutUint16(gpos[70032:], 1)
	binary.BigEndian.PutUint16(gpos[70034:], 1) // replacement lookup 1

	fontData := make([]byte, len(gpos)+20+10+6)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 2)
	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
		},
	}
	layout, err := font.parseOpenTypeLayoutTable("GPOS")
	if err != nil {
		t.Fatalf("parse GPOS layout bounds: %v", err)
	}
	if layout.LookupListEnd != 70000 {
		t.Fatalf("LookupList end = %d, want 70000 before FeatureVariations", layout.LookupListEnd)
	}
	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("parse alternate ExtensionPos lookup: %v", err)
	}
	if len(lookups) != 1 || lookups[0].lookupListIndex != 1 {
		t.Fatalf("selected extension lookups = %+v, want only lookup 1", lookups)
	}
	if got := lookups[0].single[1].XAdvance; got != 25 {
		t.Fatalf("wrapped SinglePos XAdvance = %v, want 25", got)
	}
	shaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 1, HasGlyph: true, Advance: 100}}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply alternate ExtensionPos lookup: %v", err)
	}
	if got := shaped.Clusters[0].Advance; got != 125 {
		t.Fatalf("shaped advance = %v, want 125 from alternate ExtensionPos lookup", got)
	}

	// An ExtensionOffset is relative to its ExtensionPos subtable and must
	// remain inside this LookupList entry. Point it at FeatureVariations,
	// which begins exactly at LookupListEnd, and require rejection.
	originalExtensionOffset := binary.BigEndian.Uint32(font.data[84:88])
	binary.BigEndian.PutUint32(font.data[84:88], 69920) // target = GPOS offset 70000
	if _, err := font.parseSelectedGPOSPairLookups(nil); err == nil {
		t.Fatal("accepted ExtensionPos target at FeatureVariations boundary")
	}
	binary.BigEndian.PutUint32(font.data[84:88], originalExtensionOffset)
}

func TestSelectedGPOSAttachmentSubtablesUseFirstMatch(t *testing.T) {
	t.Run("MarkToBase", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, HasGlyph: true, Advance: 8},
			{GlyphID: 2, HasGlyph: true, Advance: 5},
			{GlyphID: 2, HasGlyph: true, Advance: 5},
		}}
		flags := &gposPairLookup{matchedAttachmentGlyphs: make(map[int]bool)}
		mark := map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: gposMarkBaseAnchor{X: 3, Y: 4}}}
		first := &gposMarkBaseLookup{marks: mark, bases: map[uint16][]*gposMarkBaseAnchor{1: {{X: 10, Y: 20}}}}
		second := &gposMarkBaseLookup{marks: mark, bases: map[uint16][]*gposMarkBaseAnchor{1: {{X: 100, Y: 200}}}}
		if err := applyOpenTypeMarkToBaseWithLookup(&shaped, first, flags, 1); err != nil { t.Fatal(err) }
		want := [][2]float64{{-1, 16}, {-6, 16}}
		for i := 1; i <= 2; i++ {
			if shaped.Clusters[i].XOffset != want[i-1][0] || shaped.Clusters[i].YOffset != want[i-1][1] { t.Fatalf("first MarkToBase result at %d: %+v", i, shaped.Clusters[i]) }
		}
		if err := applyOpenTypeMarkToBaseWithLookup(&shaped, second, flags, 1); err != nil { t.Fatal(err) }
		for i := 1; i <= 2; i++ {
			if shaped.Clusters[i].XOffset != want[i-1][0] || shaped.Clusters[i].YOffset != want[i-1][1] { t.Fatalf("later MarkToBase subtable changed occurrence %d: %+v", i, shaped.Clusters[i]) }
		}
	})
	t.Run("MarkToLigature", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 7, HasGlyph: true, Advance: 12, LigatureComponents: []string{"f", "i"}},
			{GlyphID: 3, HasGlyph: true, Advance: 4},
		}}
		flags := &gposPairLookup{matchedAttachmentGlyphs: make(map[int]bool)}
		marks := map[uint16]gposMarkBaseRecord{3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 3, Y: 4}}}
		first := &gposMarkLigatureLookup{marks: marks, ligatures: map[uint16]gposMarkLigatureAttach{7: {Components: [][]*gposMarkBaseAnchor{{{X: 10, Y: 20}}, {{X: 30, Y: 40}}}}}}
		second := &gposMarkLigatureLookup{marks: marks, ligatures: map[uint16]gposMarkLigatureAttach{7: {Components: [][]*gposMarkBaseAnchor{{{X: 80, Y: 90}}, {{X: 100, Y: 200}}}}}}
		if err := applyOpenTypeMarkToLigatureWithLookup(&shaped, first, flags, 1); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 15 || shaped.Clusters[1].YOffset != 36 { t.Fatalf("first MarkToLigature result: %+v", shaped.Clusters[1]) }
		if err := applyOpenTypeMarkToLigatureWithLookup(&shaped, second, flags, 1); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 15 || shaped.Clusters[1].YOffset != 36 { t.Fatalf("later MarkToLigature subtable changed mark: %+v", shaped.Clusters[1]) }
	})
	t.Run("MarkToMark", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, HasGlyph: true, Advance: 5},
			{GlyphID: 2, HasGlyph: true, Advance: 4},
		}}
		flags := &gposPairLookup{matchedAttachmentGlyphs: make(map[int]bool)}
		marks := map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: gposMarkBaseAnchor{X: 3, Y: 4}}}
		first := &gposMarkMarkLookup{marks: marks, mark2: map[uint16][]*gposMarkBaseAnchor{1: {{X: 10, Y: 20}}}}
		second := &gposMarkMarkLookup{marks: marks, mark2: map[uint16][]*gposMarkBaseAnchor{1: {{X: 100, Y: 200}}}}
		if err := applyOpenTypeMarkToMarkWithLookup(&shaped, first, flags, 1); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 2 || shaped.Clusters[1].YOffset != 16 { t.Fatalf("first MarkToMark result: %+v", shaped.Clusters[1]) }
		if err := applyOpenTypeMarkToMarkWithLookup(&shaped, second, flags, 1); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 2 || shaped.Clusters[1].YOffset != 16 { t.Fatalf("later MarkToMark subtable changed mark: %+v", shaped.Clusters[1]) }
	})
	t.Run("Cursive", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, HasGlyph: true, Advance: 5},
			{GlyphID: 2, HasGlyph: true, Advance: 7},
		}}
		flags := &gposPairLookup{matchedCursivePairs: make(map[uint64]bool)}
		first := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
			1: {Exit: &gposMarkBaseAnchor{X: 10, Y: 20}},
			2: {Entry: &gposMarkBaseAnchor{X: 3, Y: 4}},
		}}
		second := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
			1: {Exit: &gposMarkBaseAnchor{X: 100, Y: 200}},
			2: {Entry: &gposMarkBaseAnchor{X: 30, Y: 40}},
		}}
		if err := applyOpenTypeCursivePositioningWithLookup(&shaped, first, flags, 1); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 12 || shaped.Clusters[1].YOffset != 16 { t.Fatalf("first CursivePos result: %+v", shaped.Clusters[1]) }
		if err := applyOpenTypeCursivePositioningWithLookup(&shaped, second, flags, 1); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 12 || shaped.Clusters[1].YOffset != 16 { t.Fatalf("later CursivePos subtable changed pair: %+v", shaped.Clusters[1]) }
	})
}

func TestSelectedGPOSAttachmentSubtablesFallThroughMissingAnchors(t *testing.T) {
	t.Run("MarkToBase", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, HasGlyph: true, Advance: 8},
			{GlyphID: 2, HasGlyph: true, Advance: 5},
		}}
		flags := &gposPairLookup{matchedAttachmentGlyphs: make(map[int]bool)}
		marks := map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: gposMarkBaseAnchor{X: 3, Y: 4}}}
		missing := &gposMarkBaseLookup{marks: marks, bases: map[uint16][]*gposMarkBaseAnchor{1: {nil}}}
		valid := &gposMarkBaseLookup{marks: marks, bases: map[uint16][]*gposMarkBaseAnchor{1: {{X: 10, Y: 20}}}}
		if err := applyOpenTypeMarkToBaseWithLookup(&shaped, missing, flags, 1); err != nil { t.Fatal(err) }
		if flags.matchedAttachmentGlyphs[1] { t.Fatal("missing base anchor was recorded as a match") }
		if err := applyOpenTypeMarkToBaseWithLookup(&shaped, valid, flags, 1); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != -1 || shaped.Clusters[1].YOffset != 16 { t.Fatalf("valid fallback did not attach mark: %+v", shaped.Clusters[1]) }
	})
	t.Run("MarkToLigature", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 7, HasGlyph: true, Advance: 12, LigatureComponents: []string{"f", "i"}},
			{GlyphID: 3, HasGlyph: true, Advance: 4},
		}}
		flags := &gposPairLookup{matchedAttachmentGlyphs: make(map[int]bool)}
		marks := map[uint16]gposMarkBaseRecord{3: {Class: 0, Anchor: gposMarkBaseAnchor{X: 3, Y: 4}}}
		missing := &gposMarkLigatureLookup{marks: marks, ligatures: map[uint16]gposMarkLigatureAttach{7: {Components: [][]*gposMarkBaseAnchor{{nil}, {nil}}}}}
		valid := &gposMarkLigatureLookup{marks: marks, ligatures: map[uint16]gposMarkLigatureAttach{7: {Components: [][]*gposMarkBaseAnchor{{nil}, {{X: 30, Y: 40}}}}}}
		if err := applyOpenTypeMarkToLigatureWithLookup(&shaped, missing, flags, 1); err != nil { t.Fatal(err) }
		if flags.matchedAttachmentGlyphs[1] { t.Fatal("missing ligature anchor was recorded as a match") }
		if err := applyOpenTypeMarkToLigatureWithLookup(&shaped, valid, flags, 1); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 15 || shaped.Clusters[1].YOffset != 36 { t.Fatalf("valid fallback did not attach mark: %+v", shaped.Clusters[1]) }
	})
	t.Run("MarkToMark", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, HasGlyph: true, Advance: 5},
			{GlyphID: 2, HasGlyph: true, Advance: 4},
		}}
		flags := &gposPairLookup{matchedAttachmentGlyphs: make(map[int]bool)}
		marks := map[uint16]gposMarkBaseRecord{2: {Class: 0, Anchor: gposMarkBaseAnchor{X: 3, Y: 4}}}
		missing := &gposMarkMarkLookup{marks: marks, mark2: map[uint16][]*gposMarkBaseAnchor{1: {nil}}}
		valid := &gposMarkMarkLookup{marks: marks, mark2: map[uint16][]*gposMarkBaseAnchor{1: {{X: 10, Y: 20}}}}
		if err := applyOpenTypeMarkToMarkWithLookup(&shaped, missing, flags, 1); err != nil { t.Fatal(err) }
		if flags.matchedAttachmentGlyphs[1] { t.Fatal("missing mark2 anchor was recorded as a match") }
		if err := applyOpenTypeMarkToMarkWithLookup(&shaped, valid, flags, 1); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 2 || shaped.Clusters[1].YOffset != 16 { t.Fatalf("valid fallback did not attach mark: %+v", shaped.Clusters[1]) }
	})
	t.Run("Cursive", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, HasGlyph: true, Advance: 5},
			{GlyphID: 2, HasGlyph: true, Advance: 7},
		}}
		flags := &gposPairLookup{matchedCursivePairs: make(map[uint64]bool)}
		missing := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
			1: {Exit: nil},
			2: {Entry: &gposMarkBaseAnchor{X: 3, Y: 4}},
		}}
		valid := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
			1: {Exit: &gposMarkBaseAnchor{X: 10, Y: 20}},
			2: {Entry: &gposMarkBaseAnchor{X: 3, Y: 4}},
		}}
		if err := applyOpenTypeCursivePositioningWithLookup(&shaped, missing, flags, 1); err != nil { t.Fatal(err) }
		pairKey := uint64(0)<<32 | uint64(1)
		if flags.matchedCursivePairs[pairKey] { t.Fatal("missing cursive exit anchor was recorded as a match") }
		if err := applyOpenTypeCursivePositioningWithLookup(&shaped, valid, flags, 1); err != nil { t.Fatal(err) }
		if shaped.Clusters[1].XOffset != 12 || shaped.Clusters[1].YOffset != 16 { t.Fatalf("valid fallback did not position cursive pair: %+v", shaped.Clusters[1]) }
	})
}

func TestSelectedGPOSPairPositionCursorPersistsAcrossSubtables(t *testing.T) {
	makeFont := func(secondValueFormat uint16, ignoreMarks bool) *FontContainer {
		gpos := make([]byte, 146)
		binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.0
		binary.BigEndian.PutUint16(gpos[4:], 10) // ScriptList
		binary.BigEndian.PutUint16(gpos[6:], 32) // FeatureList
		binary.BigEndian.PutUint16(gpos[8:], 58) // LookupList

		// DFLT default LangSys selects Feature 0.
		binary.BigEndian.PutUint16(gpos[10:], 1)
		copy(gpos[12:16], "DFLT")
		binary.BigEndian.PutUint16(gpos[16:], 8)
		binary.BigEndian.PutUint16(gpos[18:], 4)
		binary.BigEndian.PutUint16(gpos[24:], 0xffff)
		binary.BigEndian.PutUint16(gpos[26:], 1)
		binary.BigEndian.PutUint16(gpos[28:], 0)

		// Feature 0 selects Lookup 0.
		binary.BigEndian.PutUint16(gpos[32:], 1)
		copy(gpos[34:38], "kern")
		binary.BigEndian.PutUint16(gpos[38:], 8)
		binary.BigEndian.PutUint16(gpos[42:], 1)
		binary.BigEndian.PutUint16(gpos[44:], 0)

		// One Lookup with two ordered PairPos format 1 subtables.
		binary.BigEndian.PutUint16(gpos[58:], 1)
		binary.BigEndian.PutUint16(gpos[60:], 6)
		binary.BigEndian.PutUint16(gpos[64:], 2) // Pair Adjustment
		if ignoreMarks {
			binary.BigEndian.PutUint16(gpos[66:], 0x0008) // IgnoreMarks
		}
		binary.BigEndian.PutUint16(gpos[68:], 2)
		binary.BigEndian.PutUint16(gpos[70:], 10)
		binary.BigEndian.PutUint16(gpos[72:], 56)

		writePairSubtable := func(start int, firstGlyph, secondGlyph uint16, firstAdvance, secondAdvance int16) {
			coverageOffset := uint16(18)
			if secondValueFormat != 0 {
				coverageOffset = 20
			}
			binary.BigEndian.PutUint16(gpos[start:], 1) // PairPos format 1
			binary.BigEndian.PutUint16(gpos[start+2:], coverageOffset)
			binary.BigEndian.PutUint16(gpos[start+4:], 4) // ValueFormat1: XAdvance
			binary.BigEndian.PutUint16(gpos[start+6:], secondValueFormat)
			binary.BigEndian.PutUint16(gpos[start+8:], 1) // PairSetCount
			binary.BigEndian.PutUint16(gpos[start+10:], 12) // PairSet offset
			pairSet := start + 12
			binary.BigEndian.PutUint16(gpos[pairSet:], 1) // PairValueCount
			binary.BigEndian.PutUint16(gpos[pairSet+2:], secondGlyph)
			binary.BigEndian.PutUint16(gpos[pairSet+4:], uint16(firstAdvance))
			if secondValueFormat != 0 {
				binary.BigEndian.PutUint16(gpos[pairSet+6:], uint16(secondAdvance))
			}
			coverage := start + int(coverageOffset)
			binary.BigEndian.PutUint16(gpos[coverage:], 1) // Coverage format 1
			binary.BigEndian.PutUint16(gpos[coverage+2:], 1)
			binary.BigEndian.PutUint16(gpos[coverage+4:], firstGlyph)
		}
		// Normally subtable 1 matches A/B (3,4), then subtable 2 matches B/C (4,5).
		// The IgnoreMarks case inserts mark glyph 4 between A and B and moves
		// the second subtable to B/C (5,6).
		firstRight, secondLeft, secondRight := uint16(4), uint16(4), uint16(5)
		if ignoreMarks {
			firstRight, secondLeft, secondRight = 5, 5, 6
		}
		writePairSubtable(74, 3, firstRight, -10, -1)
		writePairSubtable(120, secondLeft, secondRight, -20, -1)

		fontData := make([]byte, len(gpos)+20+10+6+20)
		copy(fontData, gpos)
		headOffset := uint32(len(gpos))
		hheaOffset := headOffset + 20
		maxpOffset := hheaOffset + 10
		binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
		binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
		gdefOffset := maxpOffset + 6
		gdef := fontData[int(gdefOffset):]
		binary.BigEndian.PutUint16(gdef[0:], 1) // GDEF 1.0
		binary.BigEndian.PutUint16(gdef[4:], 12) // GlyphClassDef
		binary.BigEndian.PutUint16(gdef[12:], 1) // ClassDef format 1
		binary.BigEndian.PutUint16(gdef[14:], 4) // First glyph: mark 4
		binary.BigEndian.PutUint16(gdef[16:], 1) // One glyph
		binary.BigEndian.PutUint16(gdef[18:], 3) // Mark glyph class
		return &FontContainer{
			data: fontData,
			tables: map[string]FontTable{
				"GPOS": {Offset: 0, Length: uint32(len(gpos))},
				"head": {Offset: headOffset, Length: 20},
				"hhea": {Offset: hheaOffset, Length: 10},
				"maxp": {Offset: maxpOffset, Length: 6},
				"GDEF": {Offset: gdefOffset, Length: 20},
			},
		}
	}

	for _, tc := range []struct {
		name               string
		secondValueFormat  uint16
		ignoreMarks        bool
		wantAdvances       []float64
	}{
		{name: "non-null ValueRecord2 consumes middle glyph across subtables", secondValueFormat: 4, wantAdvances: []float64{90, 99, 100}},
		{name: "null ValueRecord2 allows middle glyph in later subtable", secondValueFormat: 0, wantAdvances: []float64{90, 80, 100}},
		{name: "IgnoreMarks skipped cluster preserves consumed second glyph", secondValueFormat: 4, ignoreMarks: true, wantAdvances: []float64{90, 100, 99, 100}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			font := makeFont(tc.secondValueFormat, tc.ignoreMarks)
			lookups, err := font.parseSelectedGPOSPairLookups(nil)
			if err != nil {
				t.Fatalf("parse selected PairPos lookups: %v", err)
			}
			if len(lookups) != 2 || lookups[0].lookupListIndex != 0 || lookups[1].lookupListIndex != 0 {
				t.Fatalf("parsed subtables = %+v, want two subtables in Lookup 0", lookups)
			}
			clusters := []ShapedCluster{
				{GlyphID: 3, HasGlyph: true, Advance: 100},
				{GlyphID: 4, HasGlyph: true, Advance: 100},
				{GlyphID: 5, HasGlyph: true, Advance: 100},
			}
			if tc.ignoreMarks {
				clusters = append(clusters, ShapedCluster{GlyphID: 6, HasGlyph: true, Advance: 100})
			}
			shaped := ShapedText{Clusters: clusters}
			if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
				t.Fatalf("apply selected PairPos lookup: %v", err)
			}
			for i, want := range tc.wantAdvances {
				if shaped.Clusters[i].Advance != want {
					t.Fatalf("cluster %d advance = %v, want %v; clusters=%+v", i, shaped.Clusters[i].Advance, want, shaped.Clusters)
				}
			}
		})
	}
}

func TestSelectedGPOSPairPositionFormat2CursorPersistsAcrossIgnoredMarks(t *testing.T) {
	gpos := make([]byte, 256)
	binary.BigEndian.PutUint16(gpos[0:], 1) // GPOS 1.0
	binary.BigEndian.PutUint16(gpos[4:], 10) // ScriptList
	binary.BigEndian.PutUint16(gpos[6:], 32) // FeatureList
	binary.BigEndian.PutUint16(gpos[8:], 64) // LookupList

	// DFLT default LangSys selects Feature 0.
	binary.BigEndian.PutUint16(gpos[10:], 1)
	copy(gpos[12:16], "DFLT")
	binary.BigEndian.PutUint16(gpos[16:], 8)
	binary.BigEndian.PutUint16(gpos[18:], 4)
	binary.BigEndian.PutUint16(gpos[24:], 0xffff)
	binary.BigEndian.PutUint16(gpos[26:], 1)
	binary.BigEndian.PutUint16(gpos[28:], 0)

	// Feature 0 selects both Lookup 0 and Lookup 1.
	binary.BigEndian.PutUint16(gpos[32:], 1)
	copy(gpos[34:38], "kern")
	binary.BigEndian.PutUint16(gpos[38:], 8)
	binary.BigEndian.PutUint16(gpos[42:], 2)
	binary.BigEndian.PutUint16(gpos[44:], 0)
	binary.BigEndian.PutUint16(gpos[46:], 1)

	// LookupList contains two entries. Lookup 0 ignores marks and ligatures and
	// contains two ordered PairPos format 2 subtables. Lookup 1 is independent
	// and must be allowed to start a new B/C pair after Lookup 0 consumed B.
	binary.BigEndian.PutUint16(gpos[64:], 2) // LookupCount
	binary.BigEndian.PutUint16(gpos[66:], 6) // Lookup 0 offset
	binary.BigEndian.PutUint16(gpos[68:], 128) // Lookup 1 offset
	binary.BigEndian.PutUint16(gpos[70:], 2) // Lookup 0: Pair Adjustment
	binary.BigEndian.PutUint16(gpos[72:], 0x000c) // IgnoreMarks | IgnoreLigatures
	binary.BigEndian.PutUint16(gpos[74:], 2) // SubTableCount
	binary.BigEndian.PutUint16(gpos[76:], 10) // Subtable 1 offset from Lookup 0
	binary.BigEndian.PutUint16(gpos[78:], 66) // Subtable 2 offset from Lookup 0
	binary.BigEndian.PutUint16(gpos[192:], 2) // Lookup 1: Pair Adjustment
	binary.BigEndian.PutUint16(gpos[194:], 0) // No filtering flags
	binary.BigEndian.PutUint16(gpos[196:], 1) // One subtable
	binary.BigEndian.PutUint16(gpos[198:], 8) // Subtable offset from Lookup 1

	writePairSubtable := func(start int, leftGlyph, rightGlyph uint16, firstAdvance int16) {
		binary.BigEndian.PutUint16(gpos[start:], 2) // PairPos format 2
		binary.BigEndian.PutUint16(gpos[start+2:], 32) // Coverage
		binary.BigEndian.PutUint16(gpos[start+4:], 4) // ValueFormat1: XAdvance
		binary.BigEndian.PutUint16(gpos[start+6:], 4) // ValueFormat2: explicit XAdvance
		binary.BigEndian.PutUint16(gpos[start+8:], 40) // ClassDef1
		binary.BigEndian.PutUint16(gpos[start+10:], 48) // ClassDef2
		binary.BigEndian.PutUint16(gpos[start+12:], 2) // Class1Count
		binary.BigEndian.PutUint16(gpos[start+14:], 2) // Class2Count
		// Class-pair (1,1) is the fourth record. ValueRecord2 is explicit zero,
		// which still consumes the second glyph for the rest of this Lookup.
		binary.BigEndian.PutUint16(gpos[start+28:], uint16(firstAdvance))

		binary.BigEndian.PutUint16(gpos[start+32:], 1) // Coverage format 1
		binary.BigEndian.PutUint16(gpos[start+34:], 1)
		binary.BigEndian.PutUint16(gpos[start+36:], leftGlyph)

		binary.BigEndian.PutUint16(gpos[start+40:], 1) // ClassDef1 format 1
		binary.BigEndian.PutUint16(gpos[start+42:], leftGlyph)
		binary.BigEndian.PutUint16(gpos[start+44:], 1)
		binary.BigEndian.PutUint16(gpos[start+46:], 1)

		binary.BigEndian.PutUint16(gpos[start+48:], 1) // ClassDef2 format 1
		binary.BigEndian.PutUint16(gpos[start+50:], rightGlyph)
		binary.BigEndian.PutUint16(gpos[start+52:], 1)
		binary.BigEndian.PutUint16(gpos[start+54:], 1)
	}
	// First subtable matches A/B across an ignored mark and ligature. The
	// second would match B/C if consumed B were reused as a first glyph.
	writePairSubtable(80, 3, 5, -10)
	writePairSubtable(136, 5, 6, -20) // Must not restart at B within Lookup 0
	writePairSubtable(200, 5, 6, -20) // Lookup 1 may independently match B/C

	fontData := make([]byte, len(gpos)+20+10+6+26)
	copy(fontData, gpos)
	headOffset := uint32(len(gpos))
	hheaOffset := headOffset + 20
	maxpOffset := hheaOffset + 10
	binary.BigEndian.PutUint16(fontData[int(headOffset)+18:], 1000)
	binary.BigEndian.PutUint16(fontData[int(maxpOffset)+4:], 8)
	gdefOffset := maxpOffset + 6
	gdef := fontData[int(gdefOffset):]
	binary.BigEndian.PutUint16(gdef[0:], 1) // GDEF 1.0
	binary.BigEndian.PutUint16(gdef[4:], 12) // GlyphClassDef
	binary.BigEndian.PutUint16(gdef[12:], 1) // ClassDef format 1
	binary.BigEndian.PutUint16(gdef[14:], 4) // First glyph ID in class range
	binary.BigEndian.PutUint16(gdef[16:], 4) // Four glyph classes: Mark, Base, Base, Ligature
	binary.BigEndian.PutUint16(gdef[18:], 3) // Glyph 4: Mark
	binary.BigEndian.PutUint16(gdef[20:], 0) // Glyph 5: Base
	binary.BigEndian.PutUint16(gdef[22:], 0) // Glyph 6: Base
	binary.BigEndian.PutUint16(gdef[24:], 2) // Glyph 7: Ligature

	font := &FontContainer{
		data: fontData,
		tables: map[string]FontTable{
			"GPOS": {Offset: 0, Length: uint32(len(gpos))},
			"head": {Offset: headOffset, Length: 20},
			"hhea": {Offset: hheaOffset, Length: 10},
			"maxp": {Offset: maxpOffset, Length: 6},
			"GDEF": {Offset: gdefOffset, Length: 26},
		},
	}
	lookups, err := font.parseSelectedGPOSPairLookups(nil)
	if err != nil {
		t.Fatalf("parse selected PairPos format 2 lookups: %v", err)
	}
	if len(lookups) != 3 || lookups[0].lookupListIndex != 0 || lookups[1].lookupListIndex != 0 || lookups[2].lookupListIndex != 1 {
		t.Fatalf("parsed PairPos format 2 subtables = %+v, want two subtables in Lookup 0 and one in Lookup 1", lookups)
	}
	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, HasGlyph: true, Advance: 100}, // Leading ignored Mark
		{GlyphID: 7, HasGlyph: true, Advance: 100}, // Leading ignored Ligature
		{GlyphID: 3, HasGlyph: true, Advance: 100}, // A
		{}, // A no-glyph cluster is transparent to PairPos traversal.
		{GlyphID: 4, HasGlyph: true, Advance: 100}, // Intervening Mark
		{GlyphID: 7, HasGlyph: true, Advance: 100}, // Intervening Ligature
		{GlyphID: 5, HasGlyph: true, Advance: 100}, // B
		{GlyphID: 6, HasGlyph: true, Advance: 100}, // C
	}}
	if err := (SFNTShaper{Font: font}).applyGPOSPairAdjustments(&shaped, 1); err != nil {
		t.Fatalf("apply selected PairPos format 2 lookup: %v", err)
	}
	want := []float64{100, 100, 90, 0, 100, 100, 80, 100}
	for i, advance := range want {
		if shaped.Clusters[i].Advance != advance {
			t.Fatalf("cluster %d advance = %v, want %v; clusters=%+v", i, shaped.Clusters[i].Advance, advance, shaped.Clusters)
		}
	}
}

func TestOpenTypePositioningFeatureSelectionUsesDefaultLangSysAndDFLTPrecedence(t *testing.T) {
	// ScriptList contains DFLT and latn. DFLT has a named ENG LangSys
	// selecting dist, while its default LangSys selects kern. The latn
	// default selects mark. With no language/script request in this API,
	// selection must remain deterministic: DFLT default LangSys wins.
	data := make([]byte, 112)
	binary.BigEndian.PutUint16(data[0:], 2)
	copy(data[2:6], "DFLT")
	binary.BigEndian.PutUint16(data[6:], 16)
	copy(data[8:12], "latn")
	binary.BigEndian.PutUint16(data[12:], 48)

	// DFLT Script: default LangSys at +10, named ENG LangSys at +18.
	binary.BigEndian.PutUint16(data[16:], 10)
	binary.BigEndian.PutUint16(data[18:], 1)
	copy(data[20:24], "ENG ")
	binary.BigEndian.PutUint16(data[24:], 18)
	// LangSys lookupOrder is reserved and must be zero.
	// Default DFLT LangSys selects feature 1 (kern).
	binary.BigEndian.PutUint16(data[26:], 0)
	binary.BigEndian.PutUint16(data[28:], 0xffff)
	binary.BigEndian.PutUint16(data[30:], 1)
	binary.BigEndian.PutUint16(data[32:], 1)
	// Named ENG LangSys selects feature 0 (dist), but is not requested.
	binary.BigEndian.PutUint16(data[34:], 0)
	binary.BigEndian.PutUint16(data[36:], 0xffff)
	binary.BigEndian.PutUint16(data[38:], 1)
	binary.BigEndian.PutUint16(data[40:], 0)

	// Keep the latn Script and its default LangSys disjoint from DFLT data.
	binary.BigEndian.PutUint16(data[48:], 4)
	binary.BigEndian.PutUint16(data[50:], 0) // No named LangSys records.
	// latn default LangSys selects feature 2 (mark).
	binary.BigEndian.PutUint16(data[52:], 0)
	binary.BigEndian.PutUint16(data[54:], 0xffff)
	binary.BigEndian.PutUint16(data[56:], 1)
	binary.BigEndian.PutUint16(data[58:], 2)

	const featureOffset = 72
	binary.BigEndian.PutUint16(data[featureOffset:], 3)
	for i, tag := range []string{"dist", "kern", "mark"} {
		record := featureOffset + 2 + i*6
		copy(data[record:record+4], tag)
		binary.BigEndian.PutUint16(data[record+4:], uint16(24+i*4))
	}
	// Empty, valid Feature tables at absolute offsets 96, 100, and 104.
	for _, offset := range []int{96, 100, 104} {
		binary.BigEndian.PutUint16(data[offset:], 0)
		binary.BigEndian.PutUint16(data[offset+2:], 0)
	}

	got, err := selectOpenTypePositioningFeatures(data, 0, featureOffset)
	if err != nil {
		t.Fatalf("select GPOS features: %v", err)
	}
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("selected GPOS feature indices = %v, want [1] (DFLT default kern only)", got)
	}
}
// TestOpenTypePositioningFeatureSelectionFallsBackToLatnWithoutDFLT verifies
// the documented GPOS script fallback and that unsupported optional features
// are not selected merely because they appear in the default LangSys.
func TestOpenTypePositioningFeatureSelectionFallsBackToLatnWithoutDFLT(t *testing.T) {
	build := func(featureTag string) []byte {
		data := make([]byte, 48)
		binary.BigEndian.PutUint16(data[0:], 1) // One ScriptRecord.
		copy(data[2:6], "latn")
		binary.BigEndian.PutUint16(data[6:], 8) // Script offset.
		binary.BigEndian.PutUint16(data[8:], 4) // Default LangSys offset.
		binary.BigEndian.PutUint16(data[12:], 0) // LookupOrder.
		binary.BigEndian.PutUint16(data[14:], 0xffff) // No required feature.
		binary.BigEndian.PutUint16(data[16:], 1) // One optional feature.
		binary.BigEndian.PutUint16(data[18:], 0) // Feature index zero.
		const featureOffset = 32
		binary.BigEndian.PutUint16(data[featureOffset:], 1)
		copy(data[featureOffset+2:featureOffset+6], featureTag)
		binary.BigEndian.PutUint16(data[featureOffset+6:], 8) // Feature table at byte 40.
		binary.BigEndian.PutUint16(data[40:], 0) // FeatureParams offset.
		binary.BigEndian.PutUint16(data[42:], 0) // No lookup indices.
		return data
	}

	t.Run("latn fallback selects supported kern", func(t *testing.T) {
		got, err := selectOpenTypePositioningFeatures(build("kern"), 0, 32)
		if err != nil {
			t.Fatalf("select GPOS latn fallback: %v", err)
		}
		if len(got) != 1 || got[0] != 0 {
			t.Fatalf("selected GPOS features = %v, want [0]", got)
		}
	})

	t.Run("latn fallback ignores unsupported optional feature", func(t *testing.T) {
		got, err := selectOpenTypePositioningFeatures(build("xxxx"), 0, 32)
		if err != nil {
			t.Fatalf("select GPOS unsupported optional feature: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("selected unsupported optional GPOS features = %v, want []", got)
		}
	})
}

func TestOpenTypePositionLookupRecordValidation(t *testing.T) {
	valid := []byte{0, 1, 0, 2, 0, 0, 0, 3}
	records, err := parseOpenTypePositionLookupRecords(valid, 2, 2, 4)
	if err != nil {
		t.Fatalf("parse valid PosLookupRecords: %v", err)
	}
	if len(records) != 2 ||
		records[0] != (gposLookupRecord{SequenceIndex: 1, LookupListIndex: 2}) ||
		records[1] != (gposLookupRecord{SequenceIndex: 0, LookupListIndex: 3}) {
		t.Fatalf("unexpected PosLookupRecords: %#v", records)
	}

	tests := []struct {
		name       string
		data       []byte
		count      int
		inputCount int
		lookupCount uint16
	}{
		{name: "truncated record", data: valid[:7], count: 2, inputCount: 2, lookupCount: 4},
		{name: "trailing bytes", data: append(append([]byte(nil), valid...), 0, 0), count: 2, inputCount: 2, lookupCount: 4},
		{name: "negative count", data: valid, count: -1, inputCount: 2, lookupCount: 4},
		{name: "sequence index equals input count", data: []byte{0, 2, 0, 0}, count: 1, inputCount: 2, lookupCount: 4},
		{name: "lookup index equals lookup count", data: []byte{0, 0, 0, 4}, count: 1, inputCount: 2, lookupCount: 4},
		{name: "zero input count", data: []byte{0, 0, 0, 0}, count: 1, inputCount: 0, lookupCount: 4},
		{name: "zero lookup count", data: []byte{0, 0, 0, 0}, count: 1, inputCount: 1, lookupCount: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseOpenTypePositionLookupRecords(tt.data, tt.count, tt.inputCount, tt.lookupCount); err == nil {
				t.Fatal("accepted invalid PosLookupRecord array or index")
			}
		})
	}
}

// TestApplyOpenTypeContextNestedLookupErrorsRollbackPriorActions verifies that
// cycle and depth failures do not leave earlier records partially applied.
func TestApplyOpenTypeContextNestedLookupErrorsRollbackPriorActions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		path  *openTypeGSUBNestedLookupPath
		depth int
	}{
		{
			name: "active lookup cycle",
			path: &openTypeGSUBNestedLookupPath{active: map[uint16]struct{}{7: {}}},
		},
		{
			name:  "maximum nesting depth",
			path:  &openTypeGSUBNestedLookupPath{active: map[uint16]struct{}{}},
			depth: maxOpenTypeGSUBNestedLookupDepth - 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clusters := []ShapedCluster{
				{GlyphID: 1, Text: "a", HasGlyph: true},
				{GlyphID: 2, Text: "b", HasGlyph: true},
			}
			rule := &openTypeContextSubstitutionRule{
				Input: [][]uint16{{1}, {2}},
				Records: []openTypeSubstitutionLookupRecord{
					{SequenceIndex: 0, LookupListIndex: 1},
					{SequenceIndex: 1, LookupListIndex: 7},
				},
			}
			nested := &openTypeContextSubstitutionRule{Input: [][]uint16{{2}}}
			matched, removed, err := applyOpenTypeContextSubstitutionRuleGraph(
				&clusters, 0, rule,
				map[uint16]openTypeSingleSubstitutionLookup{1: []map[uint16]uint16{{1: 10}}},
				nil,
				nil,
				map[uint16][]*openTypeContextSubstitutionRule{7: {nested}},nil, nil, 

				0, 0, nil, nil, nil, tc.path, tc.depth,
			)
			if err == nil {
				t.Fatal("expected nested lookup failure")
			}
			if matched || removed != nil {
				t.Fatalf("failed contextual result = matched %v, removed %v; want false/nil", matched, removed)
			}
			if len(clusters) != 2 || clusters[0].GlyphID != 1 || clusters[1].GlyphID != 2 {
				t.Fatalf("failed contextual lookup left partial mutations: %#v", clusters)
			}
		})
	}
}


func TestSFNTShaperExecutesContextSubstitutionFormat2Lookup(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}

	// The selected rlig feature activates Lookup 0 (ContextSubst Format 2).
	// Its class rule matches glyphs [0, 1], then invokes Lookup 1 on sequence
	// position 1 to substitute glyph 1 -> 3.
	gsub := make([]byte, 126)
	binary.BigEndian.PutUint32(gsub, 0x00010000)
	put16(gsub, 4, 10)  // ScriptList
	put16(gsub, 6, 30)  // FeatureList
	put16(gsub, 8, 46)  // LookupList

	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 20, 0)
	put16(gsub, 22, 0)
	put16(gsub, 24, 0xffff)
	put16(gsub, 26, 1)
	put16(gsub, 28, 0)

	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 38, 0)
	put16(gsub, 40, 1)
	put16(gsub, 42, 0)

	put16(gsub, 46, 2)
	put16(gsub, 48, 8)
	put16(gsub, 50, 58)

	// Lookup 0: ContextSubst Format 2.
	put16(gsub, 54, 5)
	put16(gsub, 56, 0)
	put16(gsub, 58, 1)
	put16(gsub, 60, 8)
	sub := gsub[62:104]
	put16(sub, 0, 2)
	put16(sub, 2, 36) // Coverage
	put16(sub, 4, 26) // ClassDef
	put16(sub, 6, 2)  // ClassSetCount
	put16(sub, 8, 12) // ClassSet[0]; ClassSet[1] is null
	put16(sub, 12, 1) // ClassRuleCount
	put16(sub, 14, 4) // ClassRule offset
	put16(sub, 16, 2) // InputGlyphCount
	put16(sub, 18, 1) // SubstLookupRecordCount
	put16(sub, 20, 1) // Second input class
	put16(sub, 22, 1) // SequenceIndex
	put16(sub, 24, 1) // LookupListIndex
	put16(sub, 26, 1) // ClassDef Format 1
	put16(sub, 28, 0) // StartGlyph
	put16(sub, 30, 2) // GlyphCount
	put16(sub, 32, 0) // Glyph 0 -> class 0
	put16(sub, 34, 1) // Glyph 1 -> class 1
	put16(sub, 36, 1) // Coverage Format 1
	put16(sub, 38, 1) // Coverage glyph count
	put16(sub, 40, 0)

	// Lookup 1: SingleSubst Format 2, glyph 1 -> glyph 3.
	put16(gsub, 104, 1)
	put16(gsub, 106, 0)
	put16(gsub, 108, 1)
	put16(gsub, 110, 8)
	put16(gsub, 112, 2)
	put16(gsub, 114, 8)
	put16(gsub, 116, 1) // SubstituteGlyphCount
	put16(gsub, 118, 3) // Substitute glyph
	put16(gsub, 120, 1) // Coverage Format 1
	put16(gsub, 122, 1) // Coverage glyph count
	put16(gsub, 124, 1) // Coverage glyph 1

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 4)
	maxp := make([]byte, 6)
	put16(maxp, 4, 4)
	hmtx := make([]byte, 16)
	for i, advance := range []uint16{500, 400, 450, 700} {
		put16(hmtx, i*4, advance)
	}
	fontData := make([]byte, 0, len(gsub)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: fontData, tables: tables}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 0, Text: "a", HasGlyph: true},
		{GlyphID: 1, Text: "b", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply selected Format 2 contextual lookup: %v", err)
	}
	if len(shaped.Clusters) != 2 || shaped.Clusters[0].GlyphID != 0 || shaped.Clusters[1].GlyphID != 3 {
		t.Fatalf("Format 2 SFNT shaping result = %#v, want glyphs [0 3]", shaped.Clusters)
	}
}


func TestSFNTShaperExecutesAlternateSubstitutionLookup(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}
	makeAlternateSubtable := func() []byte {
		// Coverage [1,2] maps to AlternateSets [3] and [4,5].
		data := make([]byte, 30)
		put16(data, 0, 1)  // AlternateSubst Format 1
		put16(data, 2, 22) // Coverage
		put16(data, 4, 2)  // AlternateSetCount
		put16(data, 6, 10) // AlternateSet[0]
		put16(data, 8, 14) // AlternateSet[1]
		put16(data, 10, 1)
		put16(data, 12, 3)
		put16(data, 14, 2)
		put16(data, 16, 4)
		put16(data, 18, 5)
		put16(data, 22, 1) // Coverage Format 1
		put16(data, 24, 2)
		put16(data, 26, 1)
		put16(data, 28, 2)
		return data
	}

	parsed, err := parseOpenTypeAlternateSubstitutionSubtable(makeAlternateSubtable(), 6)
	if err != nil {
		t.Fatalf("parse AlternateSubst Format 1: %v", err)
	}
	if len(parsed) != 2 || len(parsed[1]) != 1 || parsed[1][0] != 3 ||
		len(parsed[2]) != 2 || parsed[2][0] != 4 || parsed[2][1] != 5 {
		t.Fatalf("parsed alternate sets = %#v, want 1->[3], 2->[4 5]", parsed)
	}

	for _, tc := range []struct {
		name   string
		mutate func([]byte)
		want   string
	}{
		{
			name: "coverage and alternate set count mismatch",
			mutate: func(data []byte) { put16(data, 24, 1) },
			want: "Coverage and AlternateSet counts differ",
		},
		{
			name: "empty alternate set",
			mutate: func(data []byte) { put16(data, 10, 0) },
			want: "invalid or truncated GSUB AlternateSet 0",
		},
		{
			name: "truncated alternate glyph array",
			mutate: func(data []byte) { put16(data, 10, 3) },
			want: "invalid or truncated GSUB AlternateSet 0",
		},
		{
			name: "alternate glyph out of range",
			mutate: func(data []byte) { put16(data, 12, 6) },
			want: "GSUB AlternateSet 0 glyph 6 out of range",
		},
		{
			name: "duplicate structure offsets",
			mutate: func(data []byte) { put16(data, 8, 10) },
			want: "duplicate GSUB alternate substitution structure offset",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := makeAlternateSubtable()
			tc.mutate(data)
			if _, parseErr := parseOpenTypeAlternateSubstitutionSubtable(data, 6); parseErr == nil || !strings.Contains(parseErr.Error(), tc.want) {
				t.Fatalf("malformed AlternateSubst error = %v, want %q", parseErr, tc.want)
			}
		})
	}

	makeFont := func(extensionWrapped bool) *FontContainer {
		alternate := makeAlternateSubtable()
		gsubLength := 58 + len(alternate)
		if extensionWrapped {
			gsubLength = 66 + len(alternate)
		}
		gsub := make([]byte, gsubLength)
		binary.BigEndian.PutUint32(gsub, 0x00010000)
		put16(gsub, 4, 10) // ScriptList
		put16(gsub, 6, 30) // FeatureList
		put16(gsub, 8, 46) // LookupList

		put16(gsub, 10, 1)
		copy(gsub[12:16], "DFLT")
		put16(gsub, 16, 8)
		put16(gsub, 18, 4) // Script default LangSys
		put16(gsub, 22, 0) // LookupOrder
		put16(gsub, 24, 0xffff)
		put16(gsub, 26, 1)
		put16(gsub, 28, 0)

		put16(gsub, 30, 1)
		copy(gsub[32:36], "salt")
		put16(gsub, 36, 8) // Feature table at 38
		put16(gsub, 40, 1)
		put16(gsub, 42, 0)

		put16(gsub, 46, 1) // LookupList count
		put16(gsub, 48, 4) // Lookup 0 at 50
		if extensionWrapped {
			put16(gsub, 50, 7) // ExtensionSubst
		} else {
			put16(gsub, 50, 3) // AlternateSubst
		}
		put16(gsub, 52, 0)
		put16(gsub, 54, 1)
		put16(gsub, 56, 8)
		if extensionWrapped {
			put16(gsub, 58, 1) // ExtensionSubst Format 1
			put16(gsub, 60, 3) // Wrapped AlternateSubst
			binary.BigEndian.PutUint32(gsub[62:66], 8)
			copy(gsub[66:], alternate)
		} else {
			copy(gsub[58:], alternate)
		}

		head := make([]byte, 54)
		put16(head, 18, 1000)
		hhea := make([]byte, 36)
		put16(hhea, 34, 6)
		maxp := make([]byte, 6)
		put16(maxp, 4, 6)
		hmtx := make([]byte, 24)
		for i := 0; i < 6; i++ {
			put16(hmtx, i*4, 500)
		}
		fontData := make([]byte, 0, len(gsub)+len(head)+len(hhea)+len(maxp)+len(hmtx))
		tables := make(map[string]FontTable)
		appendTable := func(tag string, table []byte) {
			offset := uint32(len(fontData))
			fontData = append(fontData, table...)
			tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
		}
		appendTable("GSUB", gsub)
		appendTable("head", head)
		appendTable("hhea", hhea)
		appendTable("maxp", maxp)
		appendTable("hmtx", hmtx)
		return &FontContainer{data: fontData, tables: tables}
	}

	if _, err := selectOpenTypeDefaultFeatures(make([]byte, 0), 0, 0, "GSUB", "bad!"); err == nil || !strings.Contains(err.Error(), "unsupported GSUB alternate feature tag") {
		t.Fatalf("invalid alternate feature tag error = %v", err)
	}

	t.Run("alternate feature is opt-in", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, Text: "a", HasGlyph: true},
			{GlyphID: 2, Text: "b", HasGlyph: true},
		}}
		if err := (SFNTShaper{Font: makeFont(false)}).applyGSUBSubstitutions(&shaped, 1); err != nil {
			t.Fatalf("apply default GSUB features: %v", err)
		}
		if shaped.Clusters[0].GlyphID != 1 || shaped.Clusters[1].GlyphID != 2 {
			t.Fatalf("unrequested alternate feature changed glyphs: %#v", shaped.Clusters)
		}
	})

	for _, extensionWrapped := range []bool{false, true} {
		name := "direct"
		if extensionWrapped {
			name = "ExtensionSubst wrapped"
		}
		t.Run(name, func(t *testing.T) {
			shaped := ShapedText{Clusters: []ShapedCluster{
				{GlyphID: 1, Text: "a", HasGlyph: true},
				{GlyphID: 2, Text: "b", HasGlyph: true},
			}}
			if err := (SFNTShaper{Font: makeFont(extensionWrapped), AlternateFeatureTags: []string{"salt"}}).applyGSUBSubstitutions(&shaped, 1); err != nil {
				t.Fatalf("apply selected AlternateSubst lookup: %v", err)
			}
			if len(shaped.Clusters) != 2 || shaped.Clusters[0].GlyphID != 3 || shaped.Clusters[1].GlyphID != 4 {
				t.Fatalf("AlternateSubst result = %#v, want glyphs [3 4] with unchanged cluster count", shaped.Clusters)
			}
			if shaped.Clusters[0].Text != "a" || shaped.Clusters[1].Text != "b" ||
				shaped.Clusters[0].Advance != 500 || shaped.Clusters[1].Advance != 500 {
				t.Fatalf("AlternateSubst changed source ownership or final metrics: %#v", shaped.Clusters)
			}
		})
	}
}


func TestApplyOpenTypeNestedReverseChainSingleSubstitution(t *testing.T) {
	// ReverseChainSingleSubst Format 1: input glyph 1 is replaced by glyph 4
	// only when glyph 2 is immediately behind it and glyph 3 is ahead.
	data := make([]byte, 34)
	binary.BigEndian.PutUint16(data[0:], 1)  // Format 1.
	binary.BigEndian.PutUint16(data[2:], 16) // Input Coverage.
	binary.BigEndian.PutUint16(data[4:], 1)  // One backtrack Coverage.
	binary.BigEndian.PutUint16(data[6:], 22)
	binary.BigEndian.PutUint16(data[8:], 1)  // One lookahead Coverage.
	binary.BigEndian.PutUint16(data[10:], 28)
	binary.BigEndian.PutUint16(data[12:], 1) // One substitute.
	binary.BigEndian.PutUint16(data[14:], 4)
	for _, offset := range []int{16, 22, 28} {
		binary.BigEndian.PutUint16(data[offset:], 1)   // Coverage Format 1.
		binary.BigEndian.PutUint16(data[offset+2:], 1) // One glyph.
	}
	binary.BigEndian.PutUint16(data[20:], 1) // Input glyph.
	binary.BigEndian.PutUint16(data[26:], 2) // Backtrack glyph.
	binary.BigEndian.PutUint16(data[32:], 3) // Lookahead glyph.

	rule, err := parseOpenTypeReverseChainSingleSubstitutionSubtable(data, 5)
	if err != nil {
		t.Fatalf("parse nested ReverseChainSingleSubst fixture: %v", err)
	}
	clusters := []ShapedCluster{
		{GlyphID: 2, Text: "b", HasGlyph: true},
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 3, Text: "c", HasGlyph: true},
	}
	if !applyOpenTypeReverseChainSingleSubstitutionAt(clusters, 1, []*openTypeReverseChainSingleSubstitutionRule{rule}, gsubLookupFilter{}) {
		t.Fatal("nested ReverseChainSingleSubst did not match expected context")
	}
	if clusters[1].GlyphID != 4 {
		t.Fatalf("nested ReverseChainSingleSubst output = %d, want glyph 4", clusters[1].GlyphID)
	}

	mismatch := []ShapedCluster{
		{GlyphID: 2, Text: "b", HasGlyph: true},
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 0, Text: "x", HasGlyph: true},
	}
	if applyOpenTypeReverseChainSingleSubstitutionAt(mismatch, 1, []*openTypeReverseChainSingleSubstitutionRule{rule}, gsubLookupFilter{}) {
		t.Fatal("nested ReverseChainSingleSubst matched an incorrect lookahead")
	}
	if mismatch[1].GlyphID != 1 {
		t.Fatalf("failed nested ReverseChainSingleSubst changed target glyph to %d", mismatch[1].GlyphID)
	}

	// LookupFlag IgnoreMarks must skip mark glyphs while walking both
	// backtrack and lookahead, but must not allow a mark as the target.
	filtered := []ShapedCluster{
		{GlyphID: 2, Text: "b", HasGlyph: true},
		{GlyphID: 5, Text: "", HasGlyph: true},
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 5, Text: "", HasGlyph: true},
		{GlyphID: 3, Text: "c", HasGlyph: true},
	}
	gdef := &gposGlyphDefinition{glyphClasses: make([]uint16, 6)}
	gdef.glyphClasses[5] = 3 // Mark glyph.
	filter := gsubLookupFilter{lookupFlag: 0x0008, glyphDefinition: gdef}
	if !applyOpenTypeReverseChainSingleSubstitutionAt(filtered, 2, []*openTypeReverseChainSingleSubstitutionRule{rule}, filter) {
		t.Fatal("nested ReverseChainSingleSubst did not skip ignored marks in context")
	}
	if filtered[2].GlyphID != 4 {
		t.Fatalf("filtered nested ReverseChainSingleSubst output = %d, want glyph 4", filtered[2].GlyphID)
	}
	markTarget := []ShapedCluster{{GlyphID: 5, Text: "", HasGlyph: true}}
	if applyOpenTypeReverseChainSingleSubstitutionAt(markTarget, 0, []*openTypeReverseChainSingleSubstitutionRule{rule}, filter) {
		t.Fatal("nested ReverseChainSingleSubst substituted a target ignored by LookupFlag")
	}
}

func TestOpenTypeChainContextSubstitutionFormat3Parser(t *testing.T) {
	makeSubtable := func() []byte {
		data := make([]byte, 46)
		put16 := func(offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
		put16(0, 3)  // ChainContextSubst Format 3.
		put16(2, 1)  // One backtrack Coverage.
		put16(4, 22)
		put16(6, 2)  // Two input Coverages.
		put16(8, 28)
		put16(10, 34)
		put16(12, 1) // One lookahead Coverage.
		put16(14, 40)
		put16(16, 1) // One SubstLookupRecord.
		put16(18, 1) // SequenceIndex addresses the second input glyph.
		put16(20, 0) // LookupListIndex.
		for i, glyph := range []uint16{3, 4, 5, 6} {
			at := 22 + i*6
			put16(at, 1)
			put16(at+2, 1)
			put16(at+4, glyph)
		}
		return data
	}

	parsed, err := parseOpenTypeChainContextSubstitutionFormat3(makeSubtable(), 8, 1)
	if err != nil {
		t.Fatalf("parse valid ChainContextSubst Format 3: %v", err)
	}
	if len(parsed.Backtrack) != 1 || len(parsed.Backtrack[0]) != 1 || parsed.Backtrack[0][0] != 3 {
		t.Fatalf("backtrack coverages = %#v, want [[3]]", parsed.Backtrack)
	}
	if len(parsed.Input) != 2 || parsed.Input[0][0] != 4 || parsed.Input[1][0] != 5 {
		t.Fatalf("input coverages = %#v, want [[4] [5]]", parsed.Input)
	}
	if len(parsed.Lookahead) != 1 || parsed.Lookahead[0][0] != 6 {
		t.Fatalf("lookahead coverages = %#v, want [[6]]", parsed.Lookahead)
	}
	if len(parsed.Records) != 1 || parsed.Records[0] != (openTypeSubstitutionLookupRecord{SequenceIndex: 1, LookupListIndex: 0}) {
		t.Fatalf("SubstLookupRecords = %#v, want sequence 1 / lookup 0", parsed.Records)
	}

	for _, tc := range []struct {
		name   string
		mutate func([]byte)
	}{
		{name: "zero input count", mutate: func(data []byte) { binary.BigEndian.PutUint16(data[6:], 0) }},
		{name: "coverage points into header", mutate: func(data []byte) { binary.BigEndian.PutUint16(data[4:], 2) }},
		{name: "coverage offset beyond subtable", mutate: func(data []byte) { binary.BigEndian.PutUint16(data[4:], 0xffff) }},
		{name: "coverage overlaps lookup records", mutate: func(data []byte) {
			binary.BigEndian.PutUint16(data[4:], 22)
			binary.BigEndian.PutUint16(data[8:], 34)
			binary.BigEndian.PutUint16(data[16:], 2)
			binary.BigEndian.PutUint16(data[22:], 1)
			binary.BigEndian.PutUint16(data[24:], 0)
			binary.BigEndian.PutUint16(data[26:], 1)
			binary.BigEndian.PutUint16(data[28:], 0)
		}},
		{name: "coverage format 2 range truncated at sibling boundary", mutate: func(data []byte) {
			binary.BigEndian.PutUint16(data[22:], 2)
			binary.BigEndian.PutUint16(data[24:], 1)
		}},
		{name: "sequence index out of range", mutate: func(data []byte) { binary.BigEndian.PutUint16(data[18:], 2) }},
		{name: "lookup index out of range", mutate: func(data []byte) { binary.BigEndian.PutUint16(data[20:], 1) }},
		{name: "truncated lookup record", mutate: func(data []byte) { binary.BigEndian.PutUint16(data[16:], 2) }},
		{name: "coverage glyph out of range", mutate: func(data []byte) { binary.BigEndian.PutUint16(data[26:], 8) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := makeSubtable()
			tc.mutate(data)
			if _, err := parseOpenTypeChainContextSubstitutionFormat3(data, 8, 1); err == nil {
				t.Fatal("accepted malformed ChainContextSubst Format 3 data")
			}
		})
	}

	if _, err := parseOpenTypeChainContextSubstitutionFormat3([]byte{0, 3, 0, 0}, 8, 1); err == nil {
		t.Fatal("accepted truncated ChainContextSubst Format 3 header")
	}

	// Coverage offsets may intentionally alias a shared Coverage table.
	// Verify only the positions that share an offset; unrelated Coverages
	// must retain their own glyphs.
	aliasCases := []struct {
		name       string
		mutate     func([]byte)
		positions  []int
		wantGlyph  uint16
	}{
		{name: "backtrack and lookahead share coverage", mutate: func(data []byte) {
			binary.BigEndian.PutUint16(data[14:], 22)
		}, positions: []int{0, 3}, wantGlyph: 3},
		{name: "input and lookahead share coverage", mutate: func(data []byte) {
			binary.BigEndian.PutUint16(data[14:], 28)
		}, positions: []int{1, 3}, wantGlyph: 4},
		{name: "all positions share coverage", mutate: func(data []byte) {
			for _, offsetField := range []int{4, 8, 10, 14} {
				binary.BigEndian.PutUint16(data[offsetField:], 22)
			}
		}, positions: []int{0, 1, 2, 3}, wantGlyph: 3},
	}
	for _, tc := range aliasCases {
		t.Run("coverage alias "+tc.name, func(t *testing.T) {
			aliased := makeSubtable()
			tc.mutate(aliased)
			parsedAlias, err := parseOpenTypeChainContextSubstitutionFormat3(aliased, 8, 1)
			if err != nil {
				t.Fatalf("parse aliased Coverage tables: %v", err)
			}
			coverages := make([][]uint16, 0, len(parsedAlias.Backtrack)+len(parsedAlias.Input)+len(parsedAlias.Lookahead))
			coverages = append(coverages, parsedAlias.Backtrack...)
			coverages = append(coverages, parsedAlias.Input...)
			coverages = append(coverages, parsedAlias.Lookahead...)
			for _, position := range tc.positions {
				if position >= len(coverages) {
					t.Fatalf("aliased Coverage position %d missing from %d parsed tables", position, len(coverages))
				}
				if len(coverages[position]) != 1 || coverages[position][0] != tc.wantGlyph {
					t.Fatalf("aliased Coverage position %d = %#v, want [%d]", position, coverages[position], tc.wantGlyph)
				}
			}
		})
	}
}

func TestApplyOpenTypeChainContextSubstitutionRuleGraph(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 1, HasGlyph: true},
		{GlyphID: 2, HasGlyph: true},
		{GlyphID: 3, HasGlyph: true},
		{GlyphID: 4, HasGlyph: true},
	}
	lookup := openTypeContextSubstitutionLookup{
		LookupIndex: 2,
		ChainRules: []*openTypeChainContextSubstitutionRule{{
			Backtrack: [][]uint16{{1}},
			Input: [][]uint16{{2}, {3}},
			Lookahead: [][]uint16{{4}},
			Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 1, LookupListIndex: 7}},
		}},
		Substitutions: map[uint16]openTypeSingleSubstitutionLookup{
			7: {{3: 9}},
		},
		NestedLookupFlags: map[uint16]uint16{},
		NestedMarkFilteringSets: map[uint16]uint16{},
	}
	matched, err := applyOpenTypeChainContextSubstitutionRuleGraph(&clusters, 1, lookup.ChainRules[0], lookup, nil, 0)
	if err != nil { t.Fatalf("apply chain context rule: %v", err) }
	if !matched { t.Fatal("chain context rule did not match") }
	if clusters[1].GlyphID != 2 || clusters[2].GlyphID != 9 {
		t.Fatalf("glyphs after chain contextual substitution = [%d %d], want [2 9]", clusters[1].GlyphID, clusters[2].GlyphID)
	}

	// A mismatch in either context boundary must leave the glyph stream intact.
	for _, tc := range []struct {
		name string
		position int
		glyph uint16
	}{
		{name: "backtrack mismatch", position: 0, glyph: 8},
		{name: "lookahead mismatch", position: 3, glyph: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := []ShapedCluster{{GlyphID: 1, HasGlyph: true}, {GlyphID: 2, HasGlyph: true}, {GlyphID: 3, HasGlyph: true}, {GlyphID: 4, HasGlyph: true}}
			input[tc.position].GlyphID = tc.glyph
			matched, err := applyOpenTypeChainContextSubstitutionRuleGraph(&input, 1, lookup.ChainRules[0], lookup, nil, 0)
			if err != nil { t.Fatalf("apply mismatching rule: %v", err) }
			if matched { t.Fatal("matched chain context with a mismatching boundary") }
			if input[2].GlyphID != 3 { t.Fatalf("mismatching rule changed target glyph to %d", input[2].GlyphID) }
		})
	}

	// IgnoreMarks must skip mark glyphs consistently in backtrack, input,
	// and lookahead matching without removing those marks from the stream.
	t.Run("ignore marks across chain context", func(t *testing.T) {
		filteredLookup := lookup
		filteredLookup.LookupFlag = 0x0008 // IgnoreMarks.
		filteredLookup.GlyphDefinition = &gposGlyphDefinition{
			glyphClasses: []uint16{0, 1, 1, 1, 1, 3, 3, 3},
		}
		input := []ShapedCluster{
			{GlyphID: 1, HasGlyph: true},
			{GlyphID: 5, HasGlyph: true}, // ignored backtrack mark
			{GlyphID: 2, HasGlyph: true},
			{GlyphID: 6, HasGlyph: true}, // ignored input-interior mark
			{GlyphID: 3, HasGlyph: true},
			{GlyphID: 7, HasGlyph: true}, // ignored lookahead mark
			{GlyphID: 4, HasGlyph: true},
		}
		matched, err := applyOpenTypeChainContextSubstitutionRuleGraph(&input, 2, filteredLookup.ChainRules[0], filteredLookup, nil, 0)
		if err != nil { t.Fatalf("apply IgnoreMarks chain context: %v", err) }
		if !matched { t.Fatal("chain context did not skip ignored marks") }
		if input[4].GlyphID != 9 { t.Fatalf("substituted input glyph = %d, want 9", input[4].GlyphID) }
		for position, want := range map[int]uint16{1: 5, 3: 6, 5: 7} {
			if input[position].GlyphID != want { t.Fatalf("ignored mark at position %d changed to %d, want %d", position, input[position].GlyphID, want) }
		}

		plainLookup := filteredLookup
		plainLookup.LookupFlag = 0
		unfiltered := []ShapedCluster{
			{GlyphID: 1, HasGlyph: true}, {GlyphID: 5, HasGlyph: true},
			{GlyphID: 2, HasGlyph: true}, {GlyphID: 6, HasGlyph: true},
			{GlyphID: 3, HasGlyph: true}, {GlyphID: 7, HasGlyph: true},
			{GlyphID: 4, HasGlyph: true},
		}
		matched, err = applyOpenTypeChainContextSubstitutionRuleGraph(&unfiltered, 2, plainLookup.ChainRules[0], plainLookup, nil, 0)
		if err != nil { t.Fatalf("apply chain context without IgnoreMarks: %v", err) }
		if matched { t.Fatal("chain context unexpectedly skipped marks without IgnoreMarks") }
		if unfiltered[4].GlyphID != 3 { t.Fatalf("unfiltered glyph changed to %d, want 3", unfiltered[4].GlyphID) }
	})
}


func TestApplyOpenTypeContextSequenceIndexRemapsAfterMultipleExpansion(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
	}
	rule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{1}, {2}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 7},
			{SequenceIndex: 1, LookupListIndex: 8},
		},
	}
	multiples := map[uint16]openTypeMultipleSubstitutionLookup{
		7: {{1: []uint16{10, 11}}},
	}
	substitutions := map[uint16]openTypeSingleSubstitutionLookup{
		8: {{2: 9}},
	}

	matched, removed, err := applyOpenTypeContextSubstitutionRuleGraph(
		&clusters, 0, rule, substitutions, multiples, nil, nil, nil, nil,
		0, 0, nil, nil, nil, nil, 0,
	)
	if err != nil {
		t.Fatalf("apply ContextSubst with expanding nested MultipleSubst: %v", err)
	}
	if !matched {
		t.Fatal("ContextSubst rule did not match")
	}
	if len(removed) != 0 {
		t.Fatalf("removed entry positions = %v, want none", removed)
	}
	if len(clusters) != 3 || clusters[0].GlyphID != 10 ||
		clusters[1].GlyphID != 11 || clusters[2].GlyphID != 9 {
		t.Fatalf("SequenceIndex after MultipleSubst expansion = %#v, want glyphs [10 11 9]", clusters)
	}
	if clusters[0].Text != "a" || clusters[1].Text != "" || clusters[2].Text != "b" {
		t.Fatalf("expanded/substituted cluster text = %#v, want [a, empty, b]", clusters)
	}
}


func TestApplyOpenTypeChainContextSequenceIndexRemapsAfterMultipleExpansion(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 3, Text: "x", HasGlyph: true},
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
		{GlyphID: 4, Text: "y", HasGlyph: true},
	}
	lookup := openTypeContextSubstitutionLookup{
		LookupIndex: 5,
		ChainRules: []*openTypeChainContextSubstitutionRule{{
			Backtrack: [][]uint16{{3}},
			Input:     [][]uint16{{1}, {2}},
			Lookahead: [][]uint16{{4}},
			Records: []openTypeSubstitutionLookupRecord{
				{SequenceIndex: 0, LookupListIndex: 7},
				{SequenceIndex: 1, LookupListIndex: 8},
			},
		}},
		Multiples: map[uint16]openTypeMultipleSubstitutionLookup{
			7: {{1: []uint16{10, 11}}},
		},
		Substitutions: map[uint16]openTypeSingleSubstitutionLookup{
			8: {{2: 9}},
		},
	}

	matched, err := applyOpenTypeChainContextSubstitutionRuleGraph(
		&clusters, 1, lookup.ChainRules[0], lookup, nil, 0,
	)
	if err != nil {
		t.Fatalf("apply ChainContextSubst with expanding nested MultipleSubst: %v", err)
	}
	if !matched {
		t.Fatal("ChainContextSubst rule did not match")
	}
	want := []uint16{3, 10, 11, 9, 4}
	if len(clusters) != len(want) {
		t.Fatalf("ChainContextSubst expansion produced %d clusters, want %d: %#v", len(clusters), len(want), clusters)
	}
	for i, glyph := range want {
		if clusters[i].GlyphID != glyph {
			t.Fatalf("ChainContextSubst glyphs = %#v, want %v", clusters, want)
		}
	}
	if clusters[1].Text != "a" || clusters[2].Text != "" || clusters[3].Text != "b" {
		t.Fatalf("ChainContextSubst text mapping = %#v, want [a, empty, b] at expanded inputs", clusters)
	}
}

func TestApplyOpenTypeNestedChainContextSubstitutionRuleGraph(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 1, HasGlyph: true},
		{GlyphID: 2, HasGlyph: true},
		{GlyphID: 3, HasGlyph: true},
		{GlyphID: 4, HasGlyph: true},
	}
	nested := &openTypeChainContextSubstitutionRule{
		Input: [][]uint16{{3}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: 8}},
	}
	outer := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{2}, {3}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 1, LookupListIndex: 7}},
	}
	lookup := openTypeContextSubstitutionLookup{
		LookupIndex: 2,
		Rules: []*openTypeContextSubstitutionRule{outer},
		NestedChainContexts: map[uint16][]*openTypeChainContextSubstitutionRule{7: {nested}},
		Substitutions: map[uint16]openTypeSingleSubstitutionLookup{8: {{3: 9}}},
		NestedLookupFlags: map[uint16]uint16{},
		NestedMarkFilteringSets: map[uint16]uint16{},
	}
	var path openTypeGSUBNestedLookupPath
	leave, err := path.enter(2, 0)
	if err != nil { t.Fatal(err) }
	matched, _, err := applyOpenTypeContextSubstitutionRuleGraph(&clusters, 1, outer,
		lookup.Substitutions, nil, nil, nil, nil, lookup.NestedChainContexts,
		0, 0, nil, lookup.NestedLookupFlags, lookup.NestedMarkFilteringSets, &path, 0)
	leave()
	if err != nil { t.Fatalf("execute nested chain context: %v", err) }
	if !matched { t.Fatal("outer context rule did not match") }
	if clusters[2].GlyphID != 9 { t.Fatalf("nested chain substitution glyph = %d, want 9", clusters[2].GlyphID) }

	// A nested Type-6 cycle must be rejected and the outer transaction rolled back.
	clusters = []ShapedCluster{{GlyphID: 1, HasGlyph: true}, {GlyphID: 2, HasGlyph: true}, {GlyphID: 3, HasGlyph: true}}
	cyclic := &openTypeChainContextSubstitutionRule{
		Input: [][]uint16{{3}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: 7}},
	}
	lookup.NestedChainContexts[7] = []*openTypeChainContextSubstitutionRule{cyclic}
	lookup.Substitutions[8] = openTypeSingleSubstitutionLookup{{3: 10}}
	path = openTypeGSUBNestedLookupPath{}
	leave, err = path.enter(2, 0)
	if err != nil { t.Fatal(err) }
	_, _, err = applyOpenTypeContextSubstitutionRuleGraph(&clusters, 1, outer,
		lookup.Substitutions, nil, nil, nil, nil, lookup.NestedChainContexts,
		0, 0, nil, lookup.NestedLookupFlags, lookup.NestedMarkFilteringSets, &path, 0)
	leave()
	if err == nil { t.Fatal("expected cyclic nested ChainContextSubst lookup error") }
	if clusters[2].GlyphID != 3 { t.Fatalf("cyclic nested lookup was not rolled back: glyph = %d", clusters[2].GlyphID) }
}

func TestSFNTShaperExecutesChainContextSubstitutionFormat3Lookup(t *testing.T) {
	buildFont := func(extension bool) *FontContainer {
		put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
		// Lookup 0 is ChainContextSubst Format 3 (or ExtensionSubst wrapping
		// it); its record invokes nested SingleSubst lookup 1 on the input glyph.
		chain := make([]byte, 38)
		put16(chain, 0, 3)  // ChainContextSubst Format 3
		put16(chain, 2, 1)  // one backtrack glyph
		put16(chain, 4, 20) // backtrack Coverage
		put16(chain, 6, 1)  // one input glyph
		put16(chain, 8, 26) // input Coverage
		put16(chain, 10, 1) // one lookahead glyph
		put16(chain, 12, 32) // lookahead Coverage
		put16(chain, 14, 1) // one SubstLookupRecord
		put16(chain, 16, 0) // SequenceIndex
		put16(chain, 18, 1) // nested LookupList index
		for i, glyph := range []uint16{1, 2, 3} {
			at := 20 + i*6
			put16(chain, at, 1) // Coverage Format 1
			put16(chain, at+2, 1)
			put16(chain, at+4, glyph)
		}
		firstLookup := make([]byte, 8)
		lookupType := uint16(6)
		if extension {
			lookupType = 7
		}
		put16(firstLookup, 0, lookupType)
		put16(firstLookup, 4, 1)
		put16(firstLookup, 6, 8)
		if extension {
			wrapper := make([]byte, 8)
			put16(wrapper, 0, 1) // ExtensionSubst Format 1
			put16(wrapper, 2, 6) // wrapped ChainContextSubst
			binary.BigEndian.PutUint32(wrapper[4:], 8)
			firstLookup = append(firstLookup, wrapper...)
		}
		firstLookup = append(firstLookup, chain...)

		secondLookup := make([]byte, 20)
		put16(secondLookup, 0, 1) // SingleSubst
		put16(secondLookup, 4, 1)
		put16(secondLookup, 6, 8)
		put16(secondLookup, 8, 2) // SingleSubst Format 2
		put16(secondLookup, 10, 8)
		put16(secondLookup, 12, 1)
		put16(secondLookup, 14, 9) // substitute glyph 9
		put16(secondLookup, 16, 1) // Coverage Format 1
		put16(secondLookup, 18, 1)
		// Coverage glyph follows the 20-byte lookup header + subtable prefix.
		// Grow to 22 bytes and place it at the subtable-relative offset 8.
		secondLookup = append(secondLookup, 0, 2)

		lookupList := make([]byte, 2+4+len(firstLookup)+len(secondLookup))
		put16(lookupList, 0, 2)
		put16(lookupList, 2, 6)
		put16(lookupList, 4, uint16(6+len(firstLookup)))
		copy(lookupList[6:], firstLookup)
		copy(lookupList[6+len(firstLookup):], secondLookup)

		gsub := make([]byte, 46+len(lookupList))
		binary.BigEndian.PutUint32(gsub, 0x00010000)
		put16(gsub, 4, 10) // ScriptList
		put16(gsub, 6, 30) // FeatureList
		put16(gsub, 8, 46) // LookupList
		put16(gsub, 10, 1)
		copy(gsub[12:16], "DFLT")
		put16(gsub, 16, 8)
		put16(gsub, 18, 4)
		put16(gsub, 26, 1)
		put16(gsub, 28, 0)
		put16(gsub, 30, 1)
		copy(gsub[32:36], "rlig")
		put16(gsub, 36, 8)
		put16(gsub, 40, 1)
		put16(gsub, 42, 0)
		copy(gsub[46:], lookupList) // LookupList already includes its count and offsets.

		head := make([]byte, 54)
		put16(head, 18, 1000)
		hhea := make([]byte, 36)
		put16(hhea, 34, 10)
		maxp := make([]byte, 6)
		put16(maxp, 4, 10)
		hmtx := make([]byte, 40)
		for i := 0; i < 10; i++ { put16(hmtx, i*4, 500) }
		fontData := make([]byte, 0)
		tables := make(map[string]FontTable)
		appendTable := func(tag string, data []byte) {
			offset := uint32(len(fontData))
			fontData = append(fontData, data...)
			tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
		}
		appendTable("GSUB", gsub)
		appendTable("head", head)
		appendTable("hhea", hhea)
		appendTable("maxp", maxp)
		appendTable("hmtx", hmtx)
		return &FontContainer{data: fontData, tables: tables}
	}
	for _, tc := range []struct{name string; extension bool}{
		{name: "direct type 6"},
		{name: "extension wrapped type 6", extension: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			font := buildFont(tc.extension)
			shaped := ShapedText{Clusters: []ShapedCluster{
				{GlyphID: 1, Text: "a", HasGlyph: true},
				{GlyphID: 2, Text: "b", HasGlyph: true},
				{GlyphID: 3, Text: "c", HasGlyph: true},
			}}
			if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
				t.Fatalf("apply ChainContextSubst Format 3: %v", err)
			}
			if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 1 || shaped.Clusters[1].GlyphID != 9 || shaped.Clusters[2].GlyphID != 3 {
				t.Fatalf("ChainContextSubst result = %#v, want glyphs [1 9 3]", shaped.Clusters)
			}
		})
	}
}

func TestSFNTShaperExecutesNestedChainContextSubstitutionLookup(t *testing.T) {
	buildFont := func(nestedExtension bool) *FontContainer {
		put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
		// Top-level ContextSubst invokes nested Lookup 1. Lookup 1 is
		// ChainContextSubst and invokes SingleSubst Lookup 2.
		context := make([]byte, 18)
		put16(context, 0, 3)
		put16(context, 2, 1)
		put16(context, 4, 1)
		put16(context, 6, 12)
		put16(context, 8, 0)
		put16(context, 10, 1)
		put16(context, 12, 1)
		put16(context, 14, 1)
		put16(context, 16, 2)

		chain := make([]byte, 38)
		put16(chain, 0, 3)
		put16(chain, 2, 1)
		put16(chain, 4, 20)
		put16(chain, 6, 1)
		put16(chain, 8, 26)
		put16(chain, 10, 1)
		put16(chain, 12, 32)
		put16(chain, 14, 1)
		put16(chain, 16, 0)
		put16(chain, 18, 2)
		for i, glyph := range []uint16{1, 2, 3} {
			at := 20 + i*6
			put16(chain, at, 1)
			put16(chain, at+2, 1)
			put16(chain, at+4, glyph)
		}

		contextLookup := make([]byte, 8+len(context))
		put16(contextLookup, 0, 5)
		put16(contextLookup, 4, 1)
		put16(contextLookup, 6, 8)
		copy(contextLookup[8:], context)

		chainLookup := make([]byte, 8)
		chainType := uint16(6)
		if nestedExtension { chainType = 7 }
		put16(chainLookup, 0, chainType)
		put16(chainLookup, 4, 1)
		put16(chainLookup, 6, 8)
		if nestedExtension {
			wrapper := make([]byte, 8)
			put16(wrapper, 0, 1)
			put16(wrapper, 2, 6)
			binary.BigEndian.PutUint32(wrapper[4:], 8)
			chainLookup = append(chainLookup, wrapper...)
		}
		chainLookup = append(chainLookup, chain...)

		singleLookup := make([]byte, 22)
		put16(singleLookup, 0, 1)
		put16(singleLookup, 4, 1)
		put16(singleLookup, 6, 8)
		put16(singleLookup, 8, 2)
		put16(singleLookup, 10, 8)
		put16(singleLookup, 12, 1)
		put16(singleLookup, 14, 9)
		put16(singleLookup, 16, 1)
		put16(singleLookup, 18, 1)
		put16(singleLookup, 20, 2)

		lookupList := make([]byte, 2+6+len(contextLookup)+len(chainLookup)+len(singleLookup))
		put16(lookupList, 0, 3)
		put16(lookupList, 2, 8)
		put16(lookupList, 4, uint16(8+len(contextLookup)))
		put16(lookupList, 6, uint16(8+len(contextLookup)+len(chainLookup)))
		copy(lookupList[8:], contextLookup)
		copy(lookupList[8+len(contextLookup):], chainLookup)
		copy(lookupList[8+len(contextLookup)+len(chainLookup):], singleLookup)

		gsub := make([]byte, 46+len(lookupList))
		binary.BigEndian.PutUint32(gsub, 0x00010000)
		put16(gsub, 4, 10)
		put16(gsub, 6, 30)
		put16(gsub, 8, 46)
		put16(gsub, 10, 1)
		copy(gsub[12:16], "DFLT")
		put16(gsub, 16, 8)
		put16(gsub, 18, 4)
		put16(gsub, 26, 1)
		put16(gsub, 28, 0)
		put16(gsub, 30, 1)
		copy(gsub[32:36], "rlig")
		put16(gsub, 36, 8)
		put16(gsub, 40, 1)
		put16(gsub, 42, 0)
		copy(gsub[46:], lookupList) // LookupList already includes its count and offsets.

		head := make([]byte, 54)
		put16(head, 18, 1000)
		hhea := make([]byte, 36)
		put16(hhea, 34, 10)
		maxp := make([]byte, 6)
		put16(maxp, 4, 10)
		hmtx := make([]byte, 40)
		for i := 0; i < 10; i++ { put16(hmtx, i*4, 500) }
		fontData := make([]byte, 0)
		tables := make(map[string]FontTable)
		appendTable := func(tag string, data []byte) {
			offset := uint32(len(fontData))
			fontData = append(fontData, data...)
			tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
		}
		appendTable("GSUB", gsub)
		appendTable("head", head)
		appendTable("hhea", hhea)
		appendTable("maxp", maxp)
		appendTable("hmtx", hmtx)
		return &FontContainer{data: fontData, tables: tables}
	}
	for _, tc := range []struct{name string; extension bool}{
		{name: "direct nested type 6"},
		{name: "extension wrapped nested type 6", extension: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			font := buildFont(tc.extension)
			shaped := ShapedText{Clusters: []ShapedCluster{
				{GlyphID: 1, Text: "a", HasGlyph: true},
				{GlyphID: 2, Text: "b", HasGlyph: true},
				{GlyphID: 3, Text: "c", HasGlyph: true},
			}}
			if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
				t.Fatalf("apply nested ChainContextSubst: %v", err)
			}
			if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 1 || shaped.Clusters[1].GlyphID != 9 || shaped.Clusters[2].GlyphID != 3 {
				t.Fatalf("nested ChainContextSubst result = %#v, want glyphs [1 9 3]", shaped.Clusters)
			}
		})
	}
}


func TestApplyOpenTypeContextRemapsAfterNestedChainLigatureRemoval(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
		{GlyphID: 3, Text: "c", HasGlyph: true},
		{GlyphID: 4, Text: "d", HasGlyph: true},
	}
	chainRule := &openTypeChainContextSubstitutionRule{
		Input: [][]uint16{{1}, {2}},
		Lookahead: [][]uint16{{3}},
		Records: []openTypeSubstitutionLookupRecord{{SequenceIndex: 0, LookupListIndex: 9}},
	}
	outerRule := &openTypeContextSubstitutionRule{
		Input: [][]uint16{{1}, {2}, {3}, {4}},
		Records: []openTypeSubstitutionLookupRecord{
			{SequenceIndex: 0, LookupListIndex: 7},
			{SequenceIndex: 3, LookupListIndex: 8},
		},
	}
	lookup := openTypeContextSubstitutionLookup{
		LookupIndex: 0,
		NestedChainContexts: map[uint16][]*openTypeChainContextSubstitutionRule{7: {chainRule}},
		Ligatures: map[uint16]map[uint16][]openTypeLigatureRule{
			9: {1: {{OutputGlyph: 10, Components: []uint16{2}}}},
		},
		Substitutions: map[uint16]openTypeSingleSubstitutionLookup{
			8: {{4: 8}},
		},
		NestedLookupFlags: map[uint16]uint16{7: 0, 8: 0, 9: 0},
		NestedMarkFilteringSets: map[uint16]uint16{},
	}
	var path openTypeGSUBNestedLookupPath
	leave, err := path.enter(0, 0)
	if err != nil { t.Fatal(err) }
	matched, removed, err := applyOpenTypeContextSubstitutionRuleGraph(
		&clusters, 0, outerRule, lookup.Substitutions, nil, lookup.Ligatures,
		nil, nil, lookup.NestedChainContexts, 0, 0, nil,
		lookup.NestedLookupFlags, lookup.NestedMarkFilteringSets, &path, 0,
	)
	leave()
	if err != nil { t.Fatalf("execute outer ContextSubst with nested ChainContextSubst ligature: %v", err) }
	if !matched { t.Fatal("outer ContextSubst did not match") }
	if len(removed) != 1 || removed[0] != 1 {
		t.Fatalf("outer removed positions = %v, want [1] in entry coordinates", removed)
	}
	if len(clusters) != 3 || clusters[0].GlyphID != 10 || clusters[0].Text != "ab" ||
		clusters[1].GlyphID != 3 || clusters[1].Text != "c" ||
		clusters[2].GlyphID != 8 || clusters[2].Text != "d" {
		t.Fatalf("parent SequenceIndex after nested ChainContextSubst removal = %#v, want [10 3 8]", clusters)
	}
	if len(clusters[0].LigatureComponents) != 2 ||
		clusters[0].LigatureComponents[0] != "a" || clusters[0].LigatureComponents[1] != "b" {
		t.Fatalf("nested ChainContextSubst ligature components = %#v, want [a b]", clusters[0].LigatureComponents)
	}
}

func TestParseOpenTypeChainContextSubstitutionFormat1(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
	data := make([]byte, 36)
	put16(data, 0, 1)  // ChainContextSubst Format 1.
	put16(data, 2, 30) // Coverage follows the RuleSet and Rule.
	put16(data, 4, 1)  // One ChainSubRuleSet.
	put16(data, 6, 8)  // RuleSet begins immediately after header.
	put16(data, 8, 1)  // One ChainSubRule.
	put16(data, 10, 4) // Rule begins after RuleSet header.
	put16(data, 12, 1) // One backtrack glyph.
	put16(data, 14, 4)
	put16(data, 16, 2) // Two input glyphs including the Coverage glyph.
	put16(data, 18, 6)
	put16(data, 20, 1) // One lookahead glyph.
	put16(data, 22, 7)
	put16(data, 24, 1) // One SubstLookupRecord.
	put16(data, 26, 1) // SequenceIndex targets second input glyph.
	put16(data, 28, 2) // LookupListIndex.
	put16(data, 30, 1) // Coverage Format 1.
	put16(data, 32, 1) // One covered glyph.
	put16(data, 34, 5) // First input glyph.

	rules, err := parseOpenTypeChainContextSubstitutionFormat1(data, 16, 4)
	if err != nil {
		t.Fatalf("parse ChainContextSubst Format 1: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("parsed rule count = %d, want 1", len(rules))
	}
	rule := rules[0]
	if len(rule.Backtrack) != 1 || len(rule.Input) != 2 || len(rule.Lookahead) != 1 || len(rule.Records) != 1 {
		t.Fatalf("parsed ChainContextSubst rule dimensions = backtrack %d, input %d, lookahead %d, records %d",
			len(rule.Backtrack), len(rule.Input), len(rule.Lookahead), len(rule.Records))
	}
	if rule.Backtrack[0][0] != 4 || rule.Input[0][0] != 5 || rule.Input[1][0] != 6 || rule.Lookahead[0][0] != 7 {
		t.Fatalf("parsed ChainContextSubst glyphs = backtrack %#v input %#v lookahead %#v",
			rule.Backtrack, rule.Input, rule.Lookahead)
	}
	if rule.Records[0] != (openTypeSubstitutionLookupRecord{SequenceIndex: 1, LookupListIndex: 2}) {
		t.Fatalf("parsed SubstLookupRecord = %#v", rule.Records[0])
	}

	for _, tc := range []struct {
		name string
		mutate func([]byte)
		want string
	}{
		{name: "Coverage offset out of bounds", mutate: func(b []byte) { put16(b, 2, 0xffff) }, want: "format 1 Coverage offset out of bounds"},
		{name: "Coverage offset overlaps header", mutate: func(b []byte) { put16(b, 2, 6) }, want: "format 1 Coverage offset out of bounds"},
		{name: "RuleSet offset out of bounds", mutate: func(b []byte) { put16(b, 6, 0xffff) }, want: "RuleSet 0 offset out of bounds"},
		{name: "RuleSet offset overlaps header", mutate: func(b []byte) { put16(b, 6, 6) }, want: "RuleSet 0 offset out of bounds"},
		{name: "Rule offset out of bounds", mutate: func(b []byte) { put16(b, 10, 0xffff) }, want: "Rule 0 offset out of bounds"},
		{name: "Rule offset overlaps RuleSet header", mutate: func(b []byte) { put16(b, 10, 2) }, want: "Rule 0 offset out of bounds"},
		{name: "Rule payload truncated at Coverage boundary", mutate: func(b []byte) { put16(b, 10, 20); put16(b, 28, 0) }, want: "truncated GSUB ChainContextSubst RuleSet 0 Rule 0 input count"},
		{name: "duplicate Rule offsets", mutate: func(b []byte) { put16(b, 8, 2); put16(b, 10, 6); put16(b, 12, 6); put16(b, 14, 0); put16(b, 16, 1); put16(b, 18, 0); put16(b, 20, 0) }, want: "duplicate GSUB ChainContextSubst RuleSet 0 Rule offset"},
		{name: "sequence index out of range", mutate: func(b []byte) { put16(b, 26, 2) }, want: "sequence index out of range"},
		{name: "lookup index out of range", mutate: func(b []byte) { put16(b, 28, 9) }, want: "lookup index out of range"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			malformed := append([]byte(nil), data...)
			tc.mutate(malformed)
			_, parseErr := parseOpenTypeChainContextSubstitutionFormat1(malformed, 16, 4)
			if parseErr == nil || !strings.Contains(parseErr.Error(), tc.want) {
				t.Fatalf("malformed Format 1 error = %v, want %q", parseErr, tc.want)
			}
		})
	}
}

func TestParseOpenTypeChainContextSubstitutionFormat2(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
	data := make([]byte, 70)
	put16(data, 0, 2)  // ChainContextSubst Format 2.
	put16(data, 2, 38) // Coverage.
	put16(data, 4, 44) // Backtrack ClassDef.
	put16(data, 6, 52) // Input ClassDef.
	put16(data, 8, 62) // Lookahead ClassDef.
	put16(data, 10, 2) // Two ClassSets; class 0 has no rules.
	put16(data, 12, 0)
	put16(data, 14, 16) // ClassSet for input class 1.
	put16(data, 16, 1) // One ChainSubClassRule.
	put16(data, 18, 4) // Rule offset.
	put16(data, 20, 1) // One backtrack class.
	put16(data, 22, 1)
	put16(data, 24, 2) // InputGlyphCount includes first covered glyph.
	put16(data, 26, 2) // Input tail class.
	put16(data, 28, 1) // One lookahead class.
	put16(data, 30, 3)
	put16(data, 32, 1) // One SubstLookupRecord.
	put16(data, 34, 1) // SequenceIndex.
	put16(data, 36, 2) // LookupListIndex.

	put16(data, 38, 1) // Coverage Format 1.
	put16(data, 40, 1) // One covered glyph.
	put16(data, 42, 5) // Glyph 5 selects ClassSet 1.
	put16(data, 44, 1) // Backtrack ClassDef Format 1.
	put16(data, 46, 4) // Start glyph.
	put16(data, 48, 1) // One class value.
	put16(data, 50, 1) // Glyph 4 is class 1.
	put16(data, 52, 1) // Input ClassDef Format 1.
	put16(data, 54, 5) // Start glyph.
	put16(data, 56, 2) // Two class values.
	put16(data, 58, 1) // Glyph 5 is class 1.
	put16(data, 60, 2) // Glyph 6 is class 2.
	put16(data, 62, 1) // Lookahead ClassDef Format 1.
	put16(data, 64, 7) // Start glyph.
	put16(data, 66, 1) // One class value.
	put16(data, 68, 3) // Glyph 7 is class 3.

	rules, err := parseOpenTypeChainContextSubstitutionFormat2(data, 16, 4)
	if err != nil {
		t.Fatalf("parse ChainContextSubst Format 2: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("parsed rule count = %d, want 1", len(rules))
	}
	rule := rules[0]
	if len(rule.Backtrack) != 1 || len(rule.Input) != 2 || len(rule.Lookahead) != 1 || len(rule.Records) != 1 {
		t.Fatalf("parsed ChainContextSubst rule dimensions = backtrack %d, input %d, lookahead %d, records %d",
			len(rule.Backtrack), len(rule.Input), len(rule.Lookahead), len(rule.Records))
	}
	if rule.Backtrack[0][0] != 4 || rule.Input[0][0] != 5 || rule.Input[1][0] != 6 || rule.Lookahead[0][0] != 7 {
		t.Fatalf("expanded ChainContextSubst classes = backtrack %#v input %#v lookahead %#v",
			rule.Backtrack, rule.Input, rule.Lookahead)
	}
	if rule.Records[0] != (openTypeSubstitutionLookupRecord{SequenceIndex: 1, LookupListIndex: 2}) {
		t.Fatalf("parsed SubstLookupRecord = %#v", rule.Records[0])
	}
	maxClass := append([]byte(nil), data...)
	put16(maxClass, 26, 0xffff) // Rule references the largest uint16 class ID.
	put16(maxClass, 60, 0xffff) // Input ClassDef assigns that class to glyph 6.
	if _, parseErr := parseOpenTypeChainContextSubstitutionFormat2(maxClass, 16, 4); parseErr != nil {
		t.Fatalf("Format 2 rejected the full-width class identifier: %v", parseErr)
	}

	for _, tc := range []struct {
		name string
		mutate func([]byte)
		want string
	}{
		{name: "ClassSet offset out of bounds", mutate: func(b []byte) { put16(b, 14, 0xffff) }, want: "ClassSet 1 offset out of bounds"},
		{name: "ClassSet offset overlaps header", mutate: func(b []byte) { put16(b, 14, 12) }, want: "ClassSet 1 offset out of bounds"},
		{name: "ClassSet offset overlaps Coverage payload", mutate: func(b []byte) { put16(b, 14, 40) }, want: "ClassSet 1 overlaps Coverage"},
		{name: "ClassSet offset overlaps backtrack ClassDef", mutate: func(b []byte) { put16(b, 14, 46) }, want: "ClassSet 1 overlaps backtrack ClassDef"},
		{name: "ClassSet offset overlaps input ClassDef", mutate: func(b []byte) { put16(b, 14, 54) }, want: "ClassSet 1 overlaps input ClassDef"},
		{name: "ClassSet offset overlaps lookahead ClassDef", mutate: func(b []byte) { put16(b, 14, 64) }, want: "ClassSet 1 overlaps lookahead ClassDef"},
		{name: "malformed rule in uncovered class set", mutate: func(b []byte) { put16(b, 12, 16); put16(b, 14, 0); put16(b, 24, 0) }, want: "invalid GSUB ChainContextSubst ClassSet 0 ClassRule 0 input count"},
		{name: "duplicate ClassSet offsets", mutate: func(b []byte) { put16(b, 12, 16) }, want: "duplicate GSUB ChainContextSubst ClassSet offset"},
		{name: "Coverage offset out of bounds", mutate: func(b []byte) { put16(b, 2, 0xffff) }, want: "Coverage offset out of bounds"},
		{name: "backtrack ClassDef offset out of bounds", mutate: func(b []byte) { put16(b, 4, 0xffff) }, want: "backtrack ClassDef"},
		{name: "input ClassDef offset out of bounds", mutate: func(b []byte) { put16(b, 6, 0xffff) }, want: "input ClassDef"},
		{name: "lookahead ClassDef offset out of bounds", mutate: func(b []byte) { put16(b, 8, 0xffff) }, want: "lookahead ClassDef"},
		{name: "overlapping ClassDef tables", mutate: func(b []byte) { put16(b, 6, 44) }, want: "overlapping GSUB ChainContextSubst format 2"},
		{name: "ClassDef payload crosses next sibling boundary", mutate: func(b []byte) { put16(b, 56, 4) }, want: "overlapping GSUB ChainContextSubst format 2"},
		{name: "input ClassDef glyph range out of bounds", mutate: func(b []byte) { put16(b, 54, 15) }, want: "input ClassDef"},
		{name: "Coverage glyph class has no ClassSet slot", mutate: func(b []byte) { put16(b, 58, 2) }, want: "Coverage glyph 5 input class 2 exceeds ClassSetCount 2"},
		
		{name: "sequence index out of range", mutate: func(b []byte) { put16(b, 34, 2) }, want: "sequence index out of range"},
		{name: "lookup index out of range", mutate: func(b []byte) { put16(b, 36, 9) }, want: "lookup index out of range"},
		{name: "ClassRule offset overlaps ClassSet header", mutate: func(b []byte) { put16(b, 18, 2) }, want: "ClassRule 0 offset out of bounds"},
		{name: "ClassRule payload truncated at Coverage boundary", mutate: func(b []byte) { put16(b, 16, 1); put16(b, 18, 20); put16(b, 36, 0) }, want: "truncated GSUB ChainContextSubst ClassSet 1 ClassRule 0 input count"},
		{name: "ClassRule SubstLookupRecord array truncated at next Rule boundary", mutate: func(b []byte) {
			put16(b, 16, 2) // Two ClassRules in ClassSet 1.
			put16(b, 18, 6) // First Rule begins at ClassSet-relative offset 6.
			put16(b, 20, 14) // Second Rule bounds the first Rule payload at offset 14.
			put16(b, 22, 0) // No backtrack classes.
			put16(b, 24, 1) // One input glyph (the covered first glyph).
			put16(b, 26, 0) // No lookahead classes.
			put16(b, 28, 1) // One record, but its four bytes lie beyond the next Rule boundary.
		}, want: "truncated GSUB ChainContextSubst ClassSet 1 ClassRule 0 SubstLookupRecord array"},
		{name: "duplicate ClassRule offsets", mutate: func(b []byte) { put16(b, 16, 2); put16(b, 18, 6); put16(b, 20, 6); put16(b, 22, 0); put16(b, 24, 1); put16(b, 26, 0); put16(b, 28, 0) }, want: "duplicate GSUB ChainContextSubst ClassRule offset"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			malformed := append([]byte(nil), data...)
			tc.mutate(malformed)
			_, parseErr := parseOpenTypeChainContextSubstitutionFormat2(malformed, 16, 4)
			if parseErr == nil || !strings.Contains(parseErr.Error(), tc.want) {
				t.Fatalf("malformed Format 2 error = %v, want %q", parseErr, tc.want)
			}
		})
	}

	// ClassDef Format 2 range records must be ordered, non-overlapping,
	// and confined to the font's glyph domain.
	for _, tc := range []struct {
		name   string
		mutate func([]byte) []byte
	}{
		{name: "Format 2 ClassDef range start exceeds end", mutate: func(b []byte) []byte {
			put16(b, 52, 2) // Input ClassDef Format 2.
			put16(b, 54, 1)
			put16(b, 56, 7)
			put16(b, 58, 6)
			put16(b, 60, 2)
			return b
		}},
		{name: "Format 2 ClassDef range exceeds glyph domain", mutate: func(b []byte) []byte {
			put16(b, 52, 2)
			put16(b, 54, 1)
			put16(b, 56, 15)
			put16(b, 58, 16)
			put16(b, 60, 2)
			return b
		}},
		{name: "Format 2 ClassDef ranges overlap", mutate: func(b []byte) []byte {
			// Expand the input ClassDef to two ranges and move the following
			// lookahead ClassDef so the complete malformed payload is bounded.
			b = append(b, make([]byte, 6)...)
			copy(b[68:76], b[62:70])
			put16(b, 8, 68)
			put16(b, 52, 2)
			put16(b, 54, 2)
			put16(b, 56, 5)
			put16(b, 58, 6)
			put16(b, 60, 2)
			put16(b, 62, 6)
			put16(b, 64, 7)
			put16(b, 66, 3)
			return b
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			malformed := append([]byte(nil), data...)
			malformed = tc.mutate(malformed)
			_, parseErr := parseOpenTypeChainContextSubstitutionFormat2(malformed, 16, 4)
			if parseErr == nil || !strings.Contains(parseErr.Error(), "input ClassDef") {
				t.Fatalf("malformed ClassDef Format 2 error = %v, want input ClassDef range error", parseErr)
			}
		})

	}

	// ClassDef Format 2 may contain zero range records: every glyph then
	// belongs to the implicit Class 0. Empty referenced classes are also
	// valid (though they can never match a glyph), so parsing must preserve
	// the empty set rather than reject the rule.
	zeroRanges := append([]byte(nil), data...)
	for _, offset := range []int{44, 52, 62} {
		put16(zeroRanges, offset, 2) // ClassDef Format 2.
		put16(zeroRanges, offset+2, 0) // No ClassRangeRecords.
	}
	put16(zeroRanges, 12, 16) // ClassSet 0 contains the rule.
	put16(zeroRanges, 14, 0)  // ClassSet 1 is absent.
	put16(zeroRanges, 22, 0)  // Backtrack Class 0.
	put16(zeroRanges, 26, 0)  // Input tail Class 0.
	put16(zeroRanges, 30, 0)  // Lookahead Class 0.
	zeroRules, zeroErr := parseOpenTypeChainContextSubstitutionFormat2(zeroRanges, 16, 4)
	if zeroErr != nil {
		t.Fatalf("zero-range ClassDef tables were rejected: %v", zeroErr)
	}
	if len(zeroRules) != 1 || len(zeroRules[0].Backtrack) != 1 ||
		len(zeroRules[0].Input) != 2 || len(zeroRules[0].Lookahead) != 1 {
		t.Fatalf("zero-range ClassDef rule dimensions = %#v", zeroRules)
	}
	// The first input position is constrained by Coverage, not expanded
	// from the input ClassDef. The remaining class references expand Class 0
	// across the glyph domain when their ClassDef has no range records.
	if got := zeroRules[0].Input[0]; len(got) != 1 || got[0] != 5 {
		t.Fatalf("zero-range ClassDef changed the Coverage-selected first input glyphs: %#v", got)
	}
	for _, tc := range []struct {
		name   string
		glyphs []uint16
	}{
		{name: "backtrack", glyphs: zeroRules[0].Backtrack[0]},
		{name: "input tail", glyphs: zeroRules[0].Input[1]},
		{name: "lookahead", glyphs: zeroRules[0].Lookahead[0]},
	} {
		if len(tc.glyphs) != 16 || tc.glyphs[0] != 0 || tc.glyphs[15] != 15 {
			t.Fatalf("zero-range %s ClassDef did not expand implicit Class 0 across glyph domain: %#v (count %d)", tc.name, tc.glyphs, len(tc.glyphs))
		}
	}

	// Sparse ClassDef Format 2 ranges assign only their explicit glyphs
	// to nonzero classes; all gaps and glyphs outside the ranges stay Class 0.
	sparseRanges := append([]byte(nil), data...)
	sparseRanges = append(sparseRanges, make([]byte, 48)...)
	for i, offset := range []int{70, 86, 102} {
		put16(sparseRanges, []int{4, 6, 8}[i], uint16(offset))
		put16(sparseRanges, offset, 2) // ClassDef Format 2.
		put16(sparseRanges, offset+2, 2) // Two sparse ClassRangeRecords.
		firstStart, firstEnd, firstClass := uint16(2), uint16(3), uint16(1)
		secondStart, secondEnd, secondClass := uint16(7), uint16(8), uint16(2)
		if i == 1 {
			// Coverage glyph 5 must remain in input class 1; glyph 9
			// exercises a second nonzero range and its surrounding gaps.
			firstStart, firstEnd, firstClass = 5, 5, 1
			secondStart, secondEnd, secondClass = 9, 9, 2
		}
		put16(sparseRanges, offset+4, firstStart)
		put16(sparseRanges, offset+6, firstEnd)
		put16(sparseRanges, offset+8, firstClass)
		put16(sparseRanges, offset+10, secondStart)
		put16(sparseRanges, offset+12, secondEnd)
		put16(sparseRanges, offset+14, secondClass)
	}
	put16(sparseRanges, 12, 0)  // ClassSet 0 is absent.
	put16(sparseRanges, 14, 16) // ClassSet 1 contains the Coverage class rule.
	put16(sparseRanges, 22, 0)  // Backtrack Class 0.
	put16(sparseRanges, 26, 0)  // Input tail Class 0.
	put16(sparseRanges, 30, 0)  // Lookahead Class 0.
	sparseRules, sparseErr := parseOpenTypeChainContextSubstitutionFormat2(sparseRanges, 16, 4)
	if sparseErr != nil {
		t.Fatalf("sparse ClassDef Format 2 tables were rejected: %v", sparseErr)
	}
	if len(sparseRules) != 1 || len(sparseRules[0].Input[0]) != 1 || sparseRules[0].Input[0][0] != 5 {
		t.Fatalf("sparse ClassDef Format 2 changed Coverage-selected first input glyphs: %#v", sparseRules)
	}
	for _, tc := range []struct {
		name string
		glyphs []uint16
		want []uint16
	}{
		{name: "backtrack", glyphs: sparseRules[0].Backtrack[0], want: []uint16{0, 1, 4, 5, 6, 9, 10, 11, 12, 13, 14, 15}},
		{name: "input tail", glyphs: sparseRules[0].Input[1], want: []uint16{0, 1, 2, 3, 4, 6, 7, 8, 10, 11, 12, 13, 14, 15}},
		{name: "lookahead", glyphs: sparseRules[0].Lookahead[0], want: []uint16{0, 1, 4, 5, 6, 9, 10, 11, 12, 13, 14, 15}},
	} {
		if len(tc.glyphs) != len(tc.want) {
			t.Fatalf("sparse ClassDef Format 2 %s Class 0 glyph count = %d, want %d (%#v)", tc.name, len(tc.glyphs), len(tc.want), tc.glyphs)
		}
		for i := range tc.want {
			if tc.glyphs[i] != tc.want[i] {
				t.Fatalf("sparse ClassDef Format 2 %s Class 0 glyphs = %#v, want %#v", tc.name, tc.glyphs, tc.want)
			}
		}
	}

	// ClassDef Format 1 with a zero-length glyph array also assigns
	// implicit Class 0 to the entire glyph domain, regardless of StartGlyph.
	format1ImplicitZero := append([]byte(nil), data...)
	for _, tc := range []struct {
		name        string
		offset      int
		startGlyph uint16
	}{
		{name: "backtrack", offset: 44, startGlyph: 12},
		{name: "input", offset: 52, startGlyph: 13},
		{name: "lookahead", offset: 62, startGlyph: 14},
	} {
		put16(format1ImplicitZero, tc.offset, 1) // ClassDef Format 1.
		put16(format1ImplicitZero, tc.offset+2, tc.startGlyph)
		put16(format1ImplicitZero, tc.offset+4, 0) // No explicit class values.
	}
	put16(format1ImplicitZero, 12, 16) // ClassSet 0 contains the rule.
	put16(format1ImplicitZero, 14, 0)  // ClassSet 1 is absent.
	put16(format1ImplicitZero, 22, 0)  // Backtrack Class 0.
	put16(format1ImplicitZero, 26, 0)  // Input tail Class 0.
	put16(format1ImplicitZero, 30, 0)  // Lookahead Class 0.
	format1Rules, format1Err := parseOpenTypeChainContextSubstitutionFormat2(format1ImplicitZero, 16, 4)
	if format1Err != nil {
		t.Fatalf("zero-value ClassDef Format 1 tables were rejected: %v", format1Err)
	}
	if len(format1Rules) != 1 || len(format1Rules[0].Input[0]) != 1 || format1Rules[0].Input[0][0] != 5 {
		t.Fatalf("ClassDef Format 1 changed Coverage-selected first input glyphs: %#v", format1Rules)
	}
	for _, tc := range []struct {
		name   string
		glyphs []uint16
	}{
		{name: "backtrack", glyphs: format1Rules[0].Backtrack[0]},
		{name: "input tail", glyphs: format1Rules[0].Input[1]},
		{name: "lookahead", glyphs: format1Rules[0].Lookahead[0]},
	} {
		if len(tc.glyphs) != 16 || tc.glyphs[0] != 0 || tc.glyphs[15] != 15 {
			t.Fatalf("zero-value ClassDef Format 1 %s did not expand implicit Class 0: %#v", tc.name, tc.glyphs)
		}
	}

	for _, tc := range []struct {
		name string
		classDefOffset int
		classIDOffset int
	}{
		{name: "empty backtrack class reference", classDefOffset: 44, classIDOffset: 22},
		{name: "empty input class reference", classDefOffset: 52, classIDOffset: 26},
		{name: "empty lookahead class reference", classDefOffset: 62, classIDOffset: 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			emptyClass := append([]byte(nil), data...)
			if tc.classDefOffset == 44 {
				emptyClass = append(emptyClass, make([]byte, 2)...)
				copy(emptyClass[54:62], emptyClass[52:60])
				copy(emptyClass[64:72], emptyClass[62:70])
				put16(emptyClass, 6, 54)
				put16(emptyClass, 8, 64)
			} else if tc.classDefOffset == 52 {
				emptyClass = append(emptyClass, make([]byte, 2)...)
				copy(emptyClass[64:72], emptyClass[62:70])
				put16(emptyClass, 8, 64)
			} else {
				emptyClass = append(emptyClass, make([]byte, 10)...)
			}
			put16(emptyClass, tc.classDefOffset, 2)
			put16(emptyClass, tc.classDefOffset+2, 1)
			put16(emptyClass, tc.classDefOffset+4, 0)
			put16(emptyClass, tc.classDefOffset+6, 15)
			put16(emptyClass, tc.classDefOffset+8, 1) // Every glyph is Class 1; Class 0 is empty.
			put16(emptyClass, tc.classIDOffset, 0)
			parsed, parseErr := parseOpenTypeChainContextSubstitutionFormat2(emptyClass, 16, 4)
			if parseErr != nil {
				t.Fatalf("valid reference to empty implicit Class 0 was rejected: %v", parseErr)
			}
			if len(parsed) != 1 {
				t.Fatalf("parsed rules = %d, want 1", len(parsed))
			}
			var referenced []uint16
			switch tc.classIDOffset {
			case 22:
				referenced = parsed[0].Backtrack[0]
			case 26:
				referenced = parsed[0].Input[1]
			case 30:
				referenced = parsed[0].Lookahead[0]
			}
			if len(referenced) != 0 {
				t.Fatalf("referenced empty Class 0 expanded to %#v, want empty set", referenced)
			}
		})
	}
}

func TestSFNTShaperExecutesChainContextSubstitutionFormat1And2Lookups(t *testing.T) {
	buildFont := func(format uint16, extension bool) *FontContainer {
		put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
		var chain []byte
		switch format {
		case 1:
			chain = make([]byte, 34)
			put16(chain, 0, 1)
			put16(chain, 2, 28) // Coverage.
			put16(chain, 4, 1)  // One RuleSet.
			put16(chain, 6, 8)  // RuleSet offset.
			put16(chain, 8, 1)  // One Rule.
			put16(chain, 10, 4) // Rule offset.
			put16(chain, 12, 1) // BacktrackGlyphCount.
			put16(chain, 14, 1) // Backtrack glyph.
			put16(chain, 16, 1) // InputGlyphCount includes Coverage glyph.
			put16(chain, 18, 1) // LookaheadGlyphCount.
			put16(chain, 20, 3) // Lookahead glyph.
			put16(chain, 22, 1) // SubstLookupRecordCount.
			put16(chain, 24, 0) // SequenceIndex.
			put16(chain, 26, 1) // LookupListIndex.
			put16(chain, 28, 1) // Coverage Format 1.
			put16(chain, 30, 1) // One covered glyph.
			put16(chain, 32, 2) // First input glyph.
		case 2:
			chain = make([]byte, 66)
			put16(chain, 0, 2)
			put16(chain, 2, 36) // Coverage.
			put16(chain, 4, 42) // Backtrack ClassDef.
			put16(chain, 6, 50) // Input ClassDef.
			put16(chain, 8, 58) // Lookahead ClassDef.
			put16(chain, 10, 2) // Two ClassSets.
			put16(chain, 12, 0)
			put16(chain, 14, 16) // ClassSet for input class 1.
			put16(chain, 16, 1)  // One ClassRule.
			put16(chain, 18, 4)  // ClassRule offset.
			put16(chain, 20, 1)  // BacktrackGlyphCount.
			put16(chain, 22, 1)  // Backtrack class.
			put16(chain, 24, 1)  // InputGlyphCount includes first glyph.
			put16(chain, 26, 1)  // LookaheadGlyphCount.
			put16(chain, 28, 1)  // Lookahead class.
			put16(chain, 30, 1)  // SubstLookupRecordCount.
			put16(chain, 32, 0)  // SequenceIndex.
			put16(chain, 34, 1)  // LookupListIndex.
			put16(chain, 36, 1)  // Coverage Format 1.
			put16(chain, 38, 1)
			put16(chain, 40, 2) // Coverage selects glyph 2.
			for _, table := range []struct{ offset, start, class uint16 }{
				{42, 1, 1}, {50, 2, 1}, {58, 3, 1},
			} {
				put16(chain, int(table.offset), 1) // ClassDef Format 1.
				put16(chain, int(table.offset)+2, table.start)
				put16(chain, int(table.offset)+4, 1)
				put16(chain, int(table.offset)+6, table.class)
			}
		default:
			t.Fatalf("unsupported test ChainContextSubst format %d", format)
		}
		firstLookup := make([]byte, 8)
		lookupType := uint16(6)
		if extension { lookupType = 7 }
		put16(firstLookup, 0, lookupType)
		put16(firstLookup, 4, 1)
		put16(firstLookup, 6, 8)
		if extension {
			wrapper := make([]byte, 8)
			put16(wrapper, 0, 1)
			put16(wrapper, 2, 6)
			binary.BigEndian.PutUint32(wrapper[4:], 8)
			firstLookup = append(firstLookup, wrapper...)
		}
		firstLookup = append(firstLookup, chain...)

		single := make([]byte, 22)
		put16(single, 0, 1)
		put16(single, 4, 1)
		put16(single, 6, 8)
		put16(single, 8, 2)
		put16(single, 10, 8)
		put16(single, 12, 1)
		put16(single, 14, 9)
		put16(single, 16, 1)
		put16(single, 18, 1)
		put16(single, 20, 2)
		lookupList := make([]byte, 2+4+len(firstLookup)+len(single))
		put16(lookupList, 0, 2)
		put16(lookupList, 2, 6)
		put16(lookupList, 4, uint16(6+len(firstLookup)))
		copy(lookupList[6:], firstLookup)
		copy(lookupList[6+len(firstLookup):], single)

		gsub := make([]byte, 46+len(lookupList))
		binary.BigEndian.PutUint32(gsub, 0x00010000)
		put16(gsub, 4, 10)
		put16(gsub, 6, 30)
		put16(gsub, 8, 46)
		put16(gsub, 10, 1)
		copy(gsub[12:16], "DFLT")
		put16(gsub, 16, 8)
		put16(gsub, 18, 4)
		put16(gsub, 26, 1)
		put16(gsub, 28, 0)
		put16(gsub, 30, 1)
		copy(gsub[32:36], "rlig")
		put16(gsub, 36, 8)
		put16(gsub, 40, 1)
		put16(gsub, 42, 0)
		copy(gsub[46:], lookupList)

		head := make([]byte, 54)
		put16(head, 18, 1000)
		hhea := make([]byte, 36)
		put16(hhea, 34, 10)
		maxp := make([]byte, 6)
		put16(maxp, 4, 10)
		hmtx := make([]byte, 40)
		for i := 0; i < 10; i++ { put16(hmtx, i*4, 500) }
		fontData := make([]byte, 0)
		tables := make(map[string]FontTable)
		appendTable := func(tag string, data []byte) {
			offset := uint32(len(fontData))
			fontData = append(fontData, data...)
			tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
		}
		appendTable("GSUB", gsub)
		appendTable("head", head)
		appendTable("hhea", hhea)
		appendTable("maxp", maxp)
		appendTable("hmtx", hmtx)
		return &FontContainer{data: fontData, tables: tables}
	}

	for _, format := range []uint16{1, 2} {
		for _, extension := range []bool{false, true} {
			name := fmt.Sprintf("format_%d/direct", format)
			if extension { name = fmt.Sprintf("format_%d/extension_wrapped", format) }
			t.Run(name, func(t *testing.T) {
				font := buildFont(format, extension)
				shaped := ShapedText{Clusters: []ShapedCluster{
					{GlyphID: 1, Text: "a", HasGlyph: true},
					{GlyphID: 2, Text: "b", HasGlyph: true},
					{GlyphID: 3, Text: "c", HasGlyph: true},
				}}
				if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
					t.Fatalf("apply ChainContextSubst Format %d: %v", format, err)
				}
				if len(shaped.Clusters) != 3 || shaped.Clusters[0].GlyphID != 1 || shaped.Clusters[1].GlyphID != 9 || shaped.Clusters[2].GlyphID != 3 {
					t.Fatalf("ChainContextSubst Format %d result = %#v, want glyphs [1 9 3]", format, shaped.Clusters)
				}
			})
		}
	}
}


func TestSFNTShaperExecutesExtensionChainContextSequenceIndexAfterMultipleExpansion(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
	put32 := func(data []byte, offset int, value uint32) { binary.BigEndian.PutUint32(data[offset:], value) }

	// ChainContextSubst Format 3 matches [4] [5,6] [7]. Its first
	// action expands glyph 5 through an ExtensionSubst-wrapped MultipleSubst;
	// its second action must still target the original second input glyph 6.
	chain := make([]byte, 44)
	put16(chain, 0, 3)
	put16(chain, 2, 1)
	put16(chain, 4, 26) // backtrack Coverage
	put16(chain, 6, 2)
	put16(chain, 8, 32) // first input Coverage
	put16(chain, 10, 38) // second input Coverage
	put16(chain, 12, 1)
	put16(chain, 14, 38+6) // lookahead Coverage
	put16(chain, 16, 2)
	put16(chain, 18, 0) // SequenceIndex 0 -> MultipleSubst
	put16(chain, 20, 1)
	put16(chain, 22, 1) // SequenceIndex 1 -> SingleSubst
	put16(chain, 24, 2)
	for i, glyph := range []uint16{4, 5, 6} {
		at := 26 + i*6
		put16(chain, at, 1)
		put16(chain, at+2, 1)
		put16(chain, at+4, glyph)
	}
	// Lookahead Coverage is glyph 7. The previous offset is relative to
	// ChainContextSubst and points just after the three input/backtrack tables.
	chain = append(chain, make([]byte, 6)...)
	put16(chain, 44, 1)
	put16(chain, 46, 1)
	put16(chain, 48, 7)

	outerLookup := make([]byte, 16+len(chain))
	put16(outerLookup, 0, 7) // ExtensionSubst
	put16(outerLookup, 4, 1)
	put16(outerLookup, 6, 8)
	put16(outerLookup, 8, 1)
	put16(outerLookup, 10, 6) // wrapped ChainContextSubst
	put32(outerLookup, 12, 8)
	copy(outerLookup[16:], chain)

	// MultipleSubst Format 1: glyph 5 -> glyphs 10 and 11.
	multiple := make([]byte, 28)
	put16(multiple, 0, 1)
	put16(multiple, 2, 22) // Coverage
	put16(multiple, 4, 1)
	put16(multiple, 6, 8) // Sequence
	put16(multiple, 8, 2)
	put16(multiple, 10, 10)
	put16(multiple, 12, 11)
	put16(multiple, 22, 1)
	put16(multiple, 24, 1)
	put16(multiple, 26, 5)
	multipleLookup := make([]byte, 16+len(multiple))
	put16(multipleLookup, 0, 7)
	put16(multipleLookup, 4, 1)
	put16(multipleLookup, 6, 8)
	put16(multipleLookup, 8, 1)
	put16(multipleLookup, 10, 2) // wrapped MultipleSubst
	put32(multipleLookup, 12, 8)
	copy(multipleLookup[16:], multiple)

	// SingleSubst Format 2: glyph 6 -> glyph 9.
	single := make([]byte, 14)
	put16(single, 0, 2)
	put16(single, 2, 8)
	put16(single, 4, 1)
	put16(single, 6, 9)
	put16(single, 8, 1)
	put16(single, 10, 1)
	put16(single, 12, 6)
	singleLookup := make([]byte, 8+len(single))
	put16(singleLookup, 0, 1)
	put16(singleLookup, 4, 1)
	put16(singleLookup, 6, 8)
	copy(singleLookup[8:], single)

	lookupList := make([]byte, 8+len(outerLookup)+len(multipleLookup)+len(singleLookup))
	put16(lookupList, 0, 3)
	put16(lookupList, 2, 8)
	put16(lookupList, 4, uint16(8+len(outerLookup)))
	put16(lookupList, 6, uint16(8+len(outerLookup)+len(multipleLookup)))
	copy(lookupList[8:], outerLookup)
	copy(lookupList[8+len(outerLookup):], multipleLookup)
	copy(lookupList[8+len(outerLookup)+len(multipleLookup):], singleLookup)

	gsub := make([]byte, 46+len(lookupList))
	put32(gsub, 0, 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 46)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 26, 1)
	put16(gsub, 28, 0)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 42, 0)
	copy(gsub[46:], lookupList)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 12)
	maxp := make([]byte, 6)
	put16(maxp, 4, 12)
	// Keep one full horizontal metric per glyph to make the fixture's
	// metrics table length unambiguous while GSUB expands the glyph stream.
	hmtx := make([]byte, 4*12)
	for i := 0; i < 12; i++ { put16(hmtx, i*4, 500) }
	fontData := make([]byte, 0)
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: fontData, tables: tables}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 4, Text: "x", HasGlyph: true},
		{GlyphID: 5, Text: "a", HasGlyph: true},
		{GlyphID: 6, Text: "b", HasGlyph: true},
		{GlyphID: 7, Text: "y", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply extension-wrapped ChainContextSubst with expansion: %v", err)
	}
	want := []uint16{4, 10, 11, 9, 7}
	if len(shaped.Clusters) != len(want) {
		t.Fatalf("expanded ChainContextSubst clusters = %#v, want glyphs %v", shaped.Clusters, want)
	}
	for i, glyph := range want {
		if shaped.Clusters[i].GlyphID != glyph {
			t.Fatalf("expanded ChainContextSubst glyphs = %#v, want %v", shaped.Clusters, want)
		}
	}
	if shaped.Clusters[1].Text != "a" || shaped.Clusters[2].Text != "" || shaped.Clusters[3].Text != "b" {
		t.Fatalf("expanded source-text mapping = %#v, want [a empty b]", shaped.Clusters)
	}
}


func TestSFNTShaperExecutesTopLevelSingleSubstitutionAndExtensionLookup(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
	put32 := func(data []byte, offset int, value uint32) { binary.BigEndian.PutUint32(data[offset:], value) }

	// Direct SingleSubst Format 1: glyph 1 -> glyph 3.
	directSubtable := make([]byte, 12)
	put16(directSubtable, 0, 1)
	put16(directSubtable, 2, 6)
	put16(directSubtable, 4, 2) // DeltaGlyphID.
	put16(directSubtable, 6, 1) // Coverage Format 1.
	put16(directSubtable, 8, 1)
	put16(directSubtable, 10, 1)

	directLookup := make([]byte, 8+len(directSubtable))
	put16(directLookup, 0, 1)
	put16(directLookup, 4, 1)
	put16(directLookup, 6, 8)
	copy(directLookup[8:], directSubtable)

	// ExtensionSubst wraps SingleSubst Format 2: glyph 2 -> glyph 5.
	extensionSubtable := make([]byte, 14)
	put16(extensionSubtable, 0, 2)
	put16(extensionSubtable, 2, 8)
	put16(extensionSubtable, 4, 1)
	put16(extensionSubtable, 6, 5)
	put16(extensionSubtable, 8, 1)
	put16(extensionSubtable, 10, 1)
	put16(extensionSubtable, 12, 2)
	extensionLookup := make([]byte, 16+len(extensionSubtable))
	put16(extensionLookup, 0, 7)
	put16(extensionLookup, 4, 1)
	put16(extensionLookup, 6, 8)
	put16(extensionLookup, 8, 1) // ExtensionSubst Format 1.
	put16(extensionLookup, 10, 1) // Wrapped SingleSubst.
	put32(extensionLookup, 12, 8)
	copy(extensionLookup[16:], extensionSubtable)

	lookupList := make([]byte, 6+len(directLookup)+len(extensionLookup))
	put16(lookupList, 0, 2)
	put16(lookupList, 2, 6)
	put16(lookupList, 4, uint16(6+len(directLookup)))
	copy(lookupList[6:], directLookup)
	copy(lookupList[6+len(directLookup):], extensionLookup)

	gsub := make([]byte, 46+len(lookupList))
	put32(gsub, 0, 0x00010000)
	put16(gsub, 4, 10) // ScriptList.
	put16(gsub, 6, 30) // FeatureList.
	put16(gsub, 8, 46) // LookupList.
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 26, 1)
	put16(gsub, 28, 0)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 2)
	put16(gsub, 42, 0)
	put16(gsub, 44, 1)
	copy(gsub[46:], lookupList)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 8)
	maxp := make([]byte, 6)
	put16(maxp, 4, 8)
	hmtx := make([]byte, 32)
	for i := 0; i < 8; i++ { put16(hmtx, i*4, 500) }

	fontData := make([]byte, 0)
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: fontData, tables: tables}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
		{GlyphID: 3, Text: "c", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply top-level SingleSubst and ExtensionSubst: %v", err)
	}
	want := []uint16{3, 5, 3}
	for i, glyph := range want {
		if shaped.Clusters[i].GlyphID != glyph {
			t.Fatalf("top-level SingleSubst glyphs = %#v, want %v", shaped.Clusters, want)
		}
	}
}


func TestSFNTShaperExecutesTopLevelAlternateSubstitutionAndExtensionLookup(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
	put32 := func(data []byte, offset int, value uint32) { binary.BigEndian.PutUint32(data[offset:], value) }

	// AlternateSubst Format 1: glyph 1 has two choices; this implementation
	// deterministically chooses the first encoded alternate (4).
	directSubtable := make([]byte, 20)
	put16(directSubtable, 0, 1)  // Format 1.
	put16(directSubtable, 2, 14) // Coverage follows AlternateSet.
	put16(directSubtable, 4, 1)  // One AlternateSet.
	put16(directSubtable, 6, 8)  // AlternateSet offset.
	put16(directSubtable, 8, 2)  // Two alternate glyphs.
	put16(directSubtable, 10, 4)
	put16(directSubtable, 12, 5)
	put16(directSubtable, 14, 1) // Coverage Format 1.
	put16(directSubtable, 16, 1)
	put16(directSubtable, 18, 1) // Input glyph 1.

	directLookup := make([]byte, 8+len(directSubtable))
	put16(directLookup, 0, 3) // Lookup Type 3.
	put16(directLookup, 4, 1)
	put16(directLookup, 6, 8)
	copy(directLookup[8:], directSubtable)

	// ExtensionSubst wraps AlternateSubst: glyph 2 -> first alternate 6.
	wrappedSubtable := make([]byte, 20)
	put16(wrappedSubtable, 0, 1)
	put16(wrappedSubtable, 2, 14)
	put16(wrappedSubtable, 4, 1)
	put16(wrappedSubtable, 6, 8)
	put16(wrappedSubtable, 8, 2)
	put16(wrappedSubtable, 10, 6)
	put16(wrappedSubtable, 12, 7)
	put16(wrappedSubtable, 14, 1)
	put16(wrappedSubtable, 16, 1)
	put16(wrappedSubtable, 18, 2)
	extensionLookup := make([]byte, 16+len(wrappedSubtable))
	put16(extensionLookup, 0, 7) // Lookup Type 7.
	put16(extensionLookup, 4, 1)
	put16(extensionLookup, 6, 8)
	put16(extensionLookup, 8, 1) // ExtensionSubst Format 1.
	put16(extensionLookup, 10, 3) // Wrapped AlternateSubst Type 3.
	put32(extensionLookup, 12, 8)
	copy(extensionLookup[16:], wrappedSubtable)

	lookupList := make([]byte, 6+len(directLookup)+len(extensionLookup))
	put16(lookupList, 0, 2)
	put16(lookupList, 2, 6)
	put16(lookupList, 4, uint16(6+len(directLookup)))
	copy(lookupList[6:], directLookup)
	copy(lookupList[6+len(directLookup):], extensionLookup)

	gsub := make([]byte, 46+len(lookupList))
	put32(gsub, 0, 0x00010000)
	put16(gsub, 4, 10) // ScriptList.
	put16(gsub, 6, 30) // FeatureList.
	put16(gsub, 8, 46) // LookupList.
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 26, 1)
	put16(gsub, 28, 0)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 2)
	put16(gsub, 42, 0)
	put16(gsub, 44, 1)
	copy(gsub[46:], lookupList)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 8)
	maxp := make([]byte, 6)
	put16(maxp, 4, 8)
	hmtx := make([]byte, 32)
	for i := 0; i < 8; i++ {
		put16(hmtx, i*4, 500)
	}

	fontData := make([]byte, 0)
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: fontData, tables: tables}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
		{GlyphID: 3, Text: "c", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply top-level AlternateSubst and ExtensionSubst: %v", err)
	}
	want := []uint16{4, 6, 3}
	for i, glyph := range want {
		if shaped.Clusters[i].GlyphID != glyph {
			t.Fatalf("top-level AlternateSubst glyphs = %#v, want %v", shaped.Clusters, want)
		}
	}
}


func TestSFNTShaperExecutesExtensionWrappedTopLevelLigatureSubstitution(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
	put32 := func(data []byte, offset int, value uint32) { binary.BigEndian.PutUint32(data[offset:], value) }

	// LigatureSubst Format 1: glyph 1 + glyph 2 -> glyph 3.
	ligature := make([]byte, 24)
	put16(ligature, 0, 1)
	put16(ligature, 2, 18)
	put16(ligature, 4, 1)
	put16(ligature, 6, 8)
	put16(ligature, 8, 1)
	put16(ligature, 10, 4)
	put16(ligature, 12, 3)
	put16(ligature, 14, 2)
	put16(ligature, 16, 2)
	put16(ligature, 18, 1)
	put16(ligature, 20, 1)
	put16(ligature, 22, 1)

	extensionLookup := make([]byte, 16+len(ligature))
	put16(extensionLookup, 0, 7) // ExtensionSubst lookup.
	put16(extensionLookup, 4, 1)
	put16(extensionLookup, 6, 8)
	put16(extensionLookup, 8, 1) // ExtensionSubst Format 1.
	put16(extensionLookup, 10, 4) // Wrapped LigatureSubst.
	put32(extensionLookup, 12, 8)
	copy(extensionLookup[16:], ligature)

	lookupList := make([]byte, 2+2+len(extensionLookup))
	put16(lookupList, 0, 1)
	put16(lookupList, 2, 4)
	copy(lookupList[4:], extensionLookup)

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

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 4)
	maxp := make([]byte, 6)
	put16(maxp, 4, 4)
	hmtx := make([]byte, 16)
	for i := 0; i < 4; i++ {
		put16(hmtx, i*4, uint16(400+i*100))
	}

	fontData := make([]byte, 0)
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: fontData, tables: tables}

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, Text: "f", HasGlyph: true, Advance: 500},
		{GlyphID: 2, Text: "i", HasGlyph: true, Advance: 600, BreakAfter: true},
	}}
	if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply ExtensionSubst-wrapped top-level LigatureSubst: %v", err)
	}
	if len(shaped.Clusters) != 1 {
		t.Fatalf("ligature cluster count = %d, want 1: %#v", len(shaped.Clusters), shaped.Clusters)
	}
	got := shaped.Clusters[0]
	if got.GlyphID != 3 || got.Text != "fi" || !got.BreakAfter || len(got.LigatureComponents) != 2 || got.LigatureComponents[0] != "f" || got.LigatureComponents[1] != "i" {
		t.Fatalf("ExtensionSubst ligature result = %#v, want glyph 3, text fi, components [f i], BreakAfter", got)
	}
}


// buildAvarNormalizationTestFont creates a one-axis variable font with an
// optional avar 1.0 segment map.
func buildAvarNormalizationTestFont(avar []byte) *FontContainer {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}
	put32 := func(data []byte, offset int, value uint32) {
		binary.BigEndian.PutUint32(data[offset:offset+4], value)
	}
	fvar := make([]byte, 36)
	put16(fvar, 0, 1)
	put16(fvar, 2, 0)
	put16(fvar, 4, 16)
	put16(fvar, 6, 2)
	put16(fvar, 8, 1)
	put16(fvar, 10, 20)
	copy(fvar[16:20], "wght")
	put32(fvar, 20, uint32(int32(0)))
	put32(fvar, 24, uint32(int32(100 << 16)))
	put32(fvar, 28, uint32(int32(200 << 16)))
	fontData := make([]byte, 0, len(fvar)+len(avar))
	tables := make(map[string]FontTable, 2)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("fvar", fvar)
	if avar != nil {
		appendTable("avar", avar)
	}
	return &FontContainer{data: fontData, tables: tables}
}

func makeAvarSegmentMap(points ...[2]int16) []byte {
	data := make([]byte, 10+len(points)*4)
	binary.BigEndian.PutUint16(data[0:2], 1)
	binary.BigEndian.PutUint16(data[2:4], 0)
	binary.BigEndian.PutUint16(data[4:6], 0)
	binary.BigEndian.PutUint16(data[6:8], 1)
	binary.BigEndian.PutUint16(data[8:10], uint16(len(points)))
	for i, point := range points {
		binary.BigEndian.PutUint16(data[10+i*4:12+i*4], uint16(point[0]))
		binary.BigEndian.PutUint16(data[12+i*4:14+i*4], uint16(point[1]))
	}
	return data
}

func TestNormalizeVariationCoordinatesAppliesAvarSegmentMap(t *testing.T) {
	avar := makeAvarSegmentMap(
		[2]int16{-16384, -16384},
		[2]int16{0, 0},
		[2]int16{8192, 12288},
		[2]int16{16384, 16384},
	)
	font := buildAvarNormalizationTestFont(avar)
	coordinates, err := font.NormalizeVariationCoordinates(map[string]float64{"wght": 150})
	if err != nil {
		t.Fatalf("normalize avar coordinate: %v", err)
	}
	if got := coordinates["wght"]; math.Abs(got-0.75) > 1e-9 {
		t.Fatalf("avar-mapped wght coordinate = %v, want 0.75", got)
	}
	axisOrder, err := font.normalizedVariationCoordinatesInAxisOrder(map[string]float64{"wght": 150})
	if err != nil {
		t.Fatalf("normalize avar coordinates in fvar axis order: %v", err)
	}
	if len(axisOrder) != 1 || math.Abs(axisOrder[0]-0.75) > 1e-9 {
		t.Fatalf("axis-ordered avar coordinates = %v, want [0.75]", axisOrder)
	}
}

func TestNormalizeVariationCoordinatesUsesIdentityWithoutAvar(t *testing.T) {
	font := buildAvarNormalizationTestFont(nil)
	coordinates, err := font.NormalizeVariationCoordinates(map[string]float64{"wght": 150})
	if err != nil {
		t.Fatalf("normalize coordinate without avar: %v", err)
	}
	if got := coordinates["wght"]; math.Abs(got-0.5) > 1e-9 {
		t.Fatalf("identity-mapped wght coordinate = %v, want 0.5", got)
	}
}

func TestNormalizeVariationCoordinatesRejectsMalformedAvarMaps(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{name: "truncated header", data: []byte{0, 1}},
		{name: "missing origin", data: makeAvarSegmentMap([2]int16{-16384, -16384}, [2]int16{16384, 16384})},
		{name: "unordered input", data: makeAvarSegmentMap([2]int16{-16384, -16384}, [2]int16{8192, 8192}, [2]int16{0, 0}, [2]int16{16384, 16384})},
		{name: "non-monotonic output", data: makeAvarSegmentMap([2]int16{-16384, -16384}, [2]int16{0, 0}, [2]int16{8192, -4096}, [2]int16{16384, 16384})},
		{name: "missing endpoint", data: makeAvarSegmentMap([2]int16{0, 0}, [2]int16{16384, 16384})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			font := buildAvarNormalizationTestFont(tc.data)
			if _, err := font.NormalizeVariationCoordinates(nil); err == nil {
				t.Fatal("expected malformed avar table to be rejected")
			}
		})
	}
	// Assert the regression vector itself is strictly decreasing in output,
	// independently of the font-table parser.
	badOutput := []avarSegmentPoint{{from: -1, to: -1}, {from: 0, to: 0}, {from: 0.5, to: -0.25}, {from: 1, to: 1}}
	if !(badOutput[2].to < badOutput[1].to) {
		t.Fatal("non-monotonic output fixture is not decreasing")
	}
}


func makeAvar2ItemVariationStore(delta int16) []byte {
	data := make([]byte, 32)
	binary.BigEndian.PutUint16(data[0:2], 1)
	binary.BigEndian.PutUint32(data[2:6], 12)
	binary.BigEndian.PutUint16(data[6:8], 1)
	binary.BigEndian.PutUint32(data[8:12], 22)
	binary.BigEndian.PutUint16(data[12:14], 1) // axisCount
	binary.BigEndian.PutUint16(data[14:16], 1) // regionCount
	binary.BigEndian.PutUint16(data[16:18], 0) // start
	binary.BigEndian.PutUint16(data[18:20], 16384) // peak
	binary.BigEndian.PutUint16(data[20:22], 16384) // end
	binary.BigEndian.PutUint16(data[22:24], 1) // itemCount
	binary.BigEndian.PutUint16(data[24:26], 1) // wordDeltaCount
	binary.BigEndian.PutUint16(data[26:28], 1) // regionIndexCount
	binary.BigEndian.PutUint16(data[28:30], 0) // region index
	binary.BigEndian.PutUint16(data[30:32], uint16(delta))
	return data
}

func makeAvar2Table(delta int16, includeAxisIndexMap bool) []byte {
	segmentMaps := makeAvarSegmentMap(
		[2]int16{-16384, -16384},
		[2]int16{0, 0},
		[2]int16{16384, 16384},
	)[8:]
	axisMap := []byte(nil)
	if includeAxisIndexMap {
		axisMap = []byte{0, 0, 0, 1, 0} // format 0, one-byte entries, one (0,0) index
	}
	store := makeAvar2ItemVariationStore(delta)
	tailOffset := 8 + len(segmentMaps)
	axisMapOffset := uint32(0)
	storeOffset := uint32(tailOffset + 8)
	if includeAxisIndexMap {
		axisMapOffset = uint32(tailOffset + 8)
		storeOffset += uint32(len(axisMap))
	}
	data := make([]byte, tailOffset+8+len(axisMap)+len(store))
	binary.BigEndian.PutUint16(data[0:2], 2)
	binary.BigEndian.PutUint16(data[2:4], 0)
	binary.BigEndian.PutUint16(data[4:6], 0)
	binary.BigEndian.PutUint16(data[6:8], 1)
	copy(data[8:tailOffset], segmentMaps)
	binary.BigEndian.PutUint32(data[tailOffset:tailOffset+4], axisMapOffset)
	binary.BigEndian.PutUint32(data[tailOffset+4:tailOffset+8], storeOffset)
	if includeAxisIndexMap {
		copy(data[axisMapOffset:], axisMap)
	}
	copy(data[storeOffset:], store)
	return data
}

func TestNormalizeVariationCoordinatesAppliesAvar2CrossAxisDelta(t *testing.T) {
	font := buildAvarNormalizationTestFont(makeAvar2Table(8192, true))
	coordinates, err := font.NormalizeVariationCoordinates(map[string]float64{"wght": 125})
	if err != nil {
		t.Fatalf("normalize avar 2.0 coordinate: %v", err)
	}
	if got := coordinates["wght"]; math.Abs(got-0.375) > 1e-9 {
		t.Fatalf("avar 2.0 mapped wght coordinate = %v, want 0.375", got)
	}
}

func TestNormalizeVariationCoordinatesAvar2AllowsNullVariationStore(t *testing.T) {
	data := makeAvar2Table(8192, false)
	// avar 2.0 permits a null varStoreOffset; the per-axis segment maps
	// remain active and the cross-axis delta stage contributes no change.
	binary.BigEndian.PutUint32(data[26:30], 0)
	font := buildAvarNormalizationTestFont(data)
	coordinates, err := font.NormalizeVariationCoordinates(map[string]float64{"wght": 125})
	if err != nil {
		t.Fatalf("normalize avar 2.0 with null variation store: %v", err)
	}
	if got := coordinates["wght"]; math.Abs(got-0.25) > 1e-9 {
		t.Fatalf("null-store avar 2.0 coordinate = %v, want segment-mapped 0.25", got)
	}
}

func TestNormalizeVariationCoordinatesAvar2UsesImplicitAxisIndexMap(t *testing.T) {
	font := buildAvarNormalizationTestFont(makeAvar2Table(8192, false))
	coordinates, err := font.NormalizeVariationCoordinates(map[string]float64{"wght": 125})
	if err != nil {
		t.Fatalf("normalize avar 2.0 coordinate with implicit map: %v", err)
	}
	if got := coordinates["wght"]; math.Abs(got-0.375) > 1e-9 {
		t.Fatalf("implicit-map avar 2.0 coordinate = %v, want 0.375", got)
	}
}

func TestNormalizeVariationCoordinatesRejectsOverlappingAvar2Tables(t *testing.T) {
	data := makeAvar2Table(8192, true)
	// The one-entry map starts at byte 26 in this fixture and occupies five
	// bytes. Point the variation store into its final entry byte.
	binary.BigEndian.PutUint32(data[30:34], 30)
	font := buildAvarNormalizationTestFont(data)
	if _, err := font.NormalizeVariationCoordinates(nil); err == nil {
		t.Fatal("expected overlapping avar axis index map and variation store to be rejected")
	}
}

func TestNormalizeVariationCoordinatesRejectsMalformedAvar2(t *testing.T) {
	valid := makeAvar2Table(8192, true)
	cases := []struct {
		name string
		mutate func([]byte)
	}{
		{name: "truncated offsets", mutate: func(data []byte) { data = data[:len(data)-1] }},
		{name: "axis map offset before tail", mutate: func(data []byte) { binary.BigEndian.PutUint32(data[22:26], 8) }},
		{name: "variation store axis count mismatch", mutate: func(data []byte) { binary.BigEndian.PutUint16(data[35+12:35+14], 2) }},
		{name: "unsupported delta map format", mutate: func(data []byte) { data[30] = 2 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := append([]byte(nil), valid...)
			switch tc.name {
			case "truncated offsets":
				data = data[:29]
			case "axis map offset before tail":
				tc.mutate(data)
			case "variation store axis count mismatch":
				tc.mutate(data)
			case "unsupported delta map format":
				tc.mutate(data)
			}
			font := buildAvarNormalizationTestFont(data)
			if _, err := font.NormalizeVariationCoordinates(nil); err == nil {
				t.Fatal("expected malformed avar 2.0 table to be rejected")
			}
		})
	}
}


func buildTwoAxisAvar2TestFont() *FontContainer {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:offset+2], value)
	}
	put32 := func(data []byte, offset int, value uint32) {
		binary.BigEndian.PutUint32(data[offset:offset+4], value)
	}
	fvar := make([]byte, 56)
	put16(fvar, 0, 1)
	put16(fvar, 2, 0)
	put16(fvar, 4, 16)
	put16(fvar, 6, 2)
	put16(fvar, 8, 2)
	put16(fvar, 10, 20)
	copy(fvar[16:20], "wght")
	put32(fvar, 20, 0)
	put32(fvar, 24, uint32(100<<16))
	put32(fvar, 28, uint32(200<<16))
	copy(fvar[36:40], "wdth")
	put32(fvar, 40, 0)
	put32(fvar, 44, uint32(100<<16))
	put32(fvar, 48, uint32(200<<16))

	segmentMap := makeAvarSegmentMap(
		[2]int16{-16384, -16384},
		[2]int16{0, 0},
		[2]int16{16384, 16384},
	)[8:]
	tailOffset := 8 + 2*len(segmentMap)
	axisMap := []byte{0, 0, 0, 2, 0, 1} // axis 0 -> (0,0), axis 1 -> (0,1)
	store := make([]byte, 40)
	put16(store, 0, 1)
	put32(store, 2, 12)
	put16(store, 6, 1)
	put32(store, 8, 28)
	put16(store, 12, 2) // two variation axes
	put16(store, 14, 1) // one support region
	// Axis 0 does not participate in the region.
	put16(store, 16, 0)
	put16(store, 18, 0)
	put16(store, 20, 0)
	// Axis 1 controls the region over [0, 1].
	put16(store, 22, 0)
	put16(store, 24, 16384)
	put16(store, 26, 16384)
	put16(store, 28, 2) // two delta sets, one per axis
	put16(store, 30, 1) // one word delta
	put16(store, 32, 1) // one region index
	put16(store, 34, 0)
	put16(store, 36, 8192) // axis 0 receives +0.5 in the region
	put16(store, 38, 0)    // axis 1 receives no delta

	axisMapOffset := uint32(tailOffset + 8)
	storeOffset := axisMapOffset + uint32(len(axisMap))
	avar := make([]byte, int(storeOffset)+len(store))
	put16(avar, 0, 2)
	put16(avar, 2, 0)
	put16(avar, 4, 0)
	put16(avar, 6, 2)
	copy(avar[8:8+len(segmentMap)], segmentMap)
	copy(avar[8+len(segmentMap):tailOffset], segmentMap)
	put32(avar, tailOffset, axisMapOffset)
	put32(avar, tailOffset+4, storeOffset)
	copy(avar[axisMapOffset:], axisMap)
	copy(avar[storeOffset:], store)

	fontData := append(append([]byte(nil), fvar...), avar...)
	tables := map[string]FontTable{
		"fvar": {Offset: 0, Length: uint32(len(fvar))},
		"avar": {Offset: uint32(len(fvar)), Length: uint32(len(avar))},
	}
	return &FontContainer{data: fontData, tables: tables}
}

func TestNormalizeVariationCoordinatesAvar2RepeatsLastAxisIndexMapEntry(t *testing.T) {
	font := buildTwoAxisAvar2TestFont()
	avarOffset := int(font.tables["avar"].Offset)
	axisMapOffset := int(binary.BigEndian.Uint32(font.data[avarOffset+36 : avarOffset+40]))
	// A one-entry DeltaSetIndexMap applies its final entry to subsequent
	// logical axis indices, as specified for DeltaSetIndexMap consumers.
	binary.BigEndian.PutUint16(font.data[avarOffset+axisMapOffset+2:avarOffset+axisMapOffset+4], 1)

	coordinates, err := font.NormalizeVariationCoordinates(map[string]float64{
		"wght": 125,
		"wdth": 125,
	})
	if err != nil {
		t.Fatalf("normalize avar 2.0 coordinates with short axis index map: %v", err)
	}
	if got := coordinates["wght"]; math.Abs(got-0.375) > 1e-9 {
		t.Fatalf("first axis mapped coordinate = %v, want 0.375", got)
	}
	if got := coordinates["wdth"]; math.Abs(got-0.375) > 1e-9 {
		t.Fatalf("second axis mapped coordinate = %v, want repeated final map entry result 0.375", got)
	}
}

func TestNormalizeVariationCoordinatesAvar2UsesOtherAxisAsRegionInput(t *testing.T) {
	font := buildTwoAxisAvar2TestFont()
	coordinates, err := font.NormalizeVariationCoordinates(map[string]float64{
		"wght": 125,
		"wdth": 125,
	})
	if err != nil {
		t.Fatalf("normalize cross-axis avar 2.0 coordinates: %v", err)
	}
	if got := coordinates["wght"]; math.Abs(got-0.375) > 1e-9 {
		t.Fatalf("cross-axis mapped wght coordinate = %v, want 0.375", got)
	}
	if got := coordinates["wdth"]; math.Abs(got-0.25) > 1e-9 {
		t.Fatalf("cross-axis mapped wdth coordinate = %v, want 0.25", got)
	}
}


func TestParseOpenTypeDeltaSetIndexMapFormats(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{name: "format 0", data: []byte{0, 0, 0, 1, 0}},
		{name: "format 1", data: []byte{1, 0, 0, 0, 0, 1, 0}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			indices, size, err := parseOpenTypeDeltaSetIndexMap(tc.data)
			if err != nil {
				t.Fatalf("parse DeltaSetIndexMap: %v", err)
			}
			if size != len(tc.data) || len(indices) != 1 || indices[0] != (variationIndex{}) {
				t.Fatalf("parsed map = %#v, size %d; want one zero index consuming %d bytes", indices, size, len(tc.data))
			}
		})
	}
}

func TestNormalizeVariationCoordinatesClampsAvar2FinalCoordinate(t *testing.T) {
	font := buildAvarNormalizationTestFont(makeAvar2Table(32767, true))
	coordinates, err := font.NormalizeVariationCoordinates(map[string]float64{"wght": 175})
	if err != nil {
		t.Fatalf("normalize clamped avar 2.0 coordinate: %v", err)
	}
	if got := coordinates["wght"]; got != 1 {
		t.Fatalf("avar 2.0 final coordinate = %v, want clamped 1", got)
	}
}


func TestOpenTypeItemVariationStoreValidatesCoordinatesWithoutRegions(t *testing.T) {
	store := &itemVariationStore{
		AxisCount: 2,
		Data: []itemVariationData{{
			RegionIndices: nil,
			Deltas:        [][]int32{{}},
		}},
	}
	cases := []struct {
		name        string
		coordinates []float64
		wantErr     bool
	}{
		{name: "valid coordinates", coordinates: []float64{0, 0}},
		{name: "wrong axis count", coordinates: []float64{0}, wantErr: true},
		{name: "NaN coordinate", coordinates: []float64{math.NaN(), 0}, wantErr: true},
		{name: "infinite coordinate", coordinates: []float64{0, math.Inf(1)}, wantErr: true},
		{name: "coordinate below normalized range", coordinates: []float64{-1.01, 0}, wantErr: true},
		{name: "coordinate above normalized range", coordinates: []float64{0, 1.01}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := store.evaluateDelta(0, 0, tc.coordinates)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("evaluateDelta(%v) = %v, want an error", tc.coordinates, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("evaluateDelta(%v): %v", tc.coordinates, err)
			}
			if got != 0 {
				t.Fatalf("evaluateDelta(%v) = %v, want 0 for an empty region list", tc.coordinates, got)
			}
		})
	}
}


func TestOpenTypeGPOSAnchorDeviceRequiresPositioningContext(t *testing.T) {
	plain := &gposMarkBaseAnchor{X: 3, Y: -2}
	x, y, err := effectiveGPOSAnchorPosition(plain, nil, 2)
	if err != nil {
		t.Fatalf("plain anchor without Device tables: %v", err)
	}
	if x != 6 || y != -4 {
		t.Fatalf("plain anchor position = (%v,%v), want (6,-4)", x, y)
	}

	device := &gposDeviceTable{StartSize: 12, EndSize: 12, DeltaFormat: 1, Deltas: []int16{1}}
	variation := &gposDeviceTable{VariationIndex: true, OuterIndex: 0, InnerIndex: 0}
	for _, tc := range []struct {
		name   string
		anchor *gposMarkBaseAnchor
	}{
		{name: "X Device", anchor: &gposMarkBaseAnchor{X: 3, Y: -2, XDevice: device}},
		{name: "Y Device", anchor: &gposMarkBaseAnchor{X: 3, Y: -2, YDevice: device}},
		{name: "X VariationIndex", anchor: &gposMarkBaseAnchor{X: 3, Y: -2, XDevice: variation}},
		{name: "Y VariationIndex", anchor: &gposMarkBaseAnchor{X: 3, Y: -2, YDevice: variation}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := effectiveGPOSAnchorPosition(tc.anchor, nil, 2); err == nil {
				t.Fatal("accepted Anchor Device/VariationIndex without positioning context")
			}
		})
	}
}


func TestOpenTypeGPOSAnchorRejectsNonFiniteScaleAndResult(t *testing.T) {
	anchor := &gposMarkBaseAnchor{X: 1, Y: -1}
	for _, scale := range []struct {
		name  string
		value float64
	}{
		{name: "NaN", value: math.NaN()},
		{name: "positive infinity", value: math.Inf(1)},
		{name: "negative infinity", value: math.Inf(-1)},
	} {
		t.Run(scale.name, func(t *testing.T) {
			if _, _, err := effectiveGPOSAnchorPosition(anchor, nil, scale.value); err == nil {
				t.Fatalf("accepted non-finite scale %v", scale.value)
			}
		})
	}
	overflowingAnchor := &gposMarkBaseAnchor{X: 2, Y: -1}
	overflowScale := math.MaxFloat64
	for _, tc := range []struct {
		name    string
		context *gposDeviceContext
	}{
		{name: "without positioning context"},
		{name: "with positioning context", context: &gposDeviceContext{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if x, y, err := effectiveGPOSAnchorPosition(overflowingAnchor, tc.context, overflowScale); err == nil {
				t.Fatalf("accepted overflowing anchor position (%v,%v)", x, y)
			}
		})
	}
}


func TestOpenTypeCursivePositioningRejectsNonFiniteOffsets(t *testing.T) {
	for _, tc := range []struct {
		name  string
		left  ShapedCluster
		exit  *gposMarkBaseAnchor
		entry *gposMarkBaseAnchor
		scale float64
	}{
		{
			name: "horizontal overflow",
			left: ShapedCluster{GlyphID: 1, HasGlyph: true, Advance: math.MaxFloat64, XOffset: math.MaxFloat64},
			exit: &gposMarkBaseAnchor{X: 1},
			entry: &gposMarkBaseAnchor{},
			scale: 1,
		},
		{
			name: "vertical computed overflow",
			left: ShapedCluster{GlyphID: 1, HasGlyph: true, Advance: 1, YOffset: math.MaxFloat64},
			exit: &gposMarkBaseAnchor{Y: 1},
			entry: &gposMarkBaseAnchor{},
			scale: math.MaxFloat64,
		},
		{
			name: "horizontal exit-anchor addition overflow",
			left: ShapedCluster{GlyphID: 1, HasGlyph: true, Advance: math.MaxFloat64},
			exit: &gposMarkBaseAnchor{X: 1},
			entry: &gposMarkBaseAnchor{},
			scale: math.MaxFloat64,
		},
		{
			name: "vertical exit-anchor addition overflow",
			left: ShapedCluster{GlyphID: 1, HasGlyph: true, YOffset: math.MaxFloat64},
			exit: &gposMarkBaseAnchor{Y: 1},
			entry: &gposMarkBaseAnchor{},
			scale: math.MaxFloat64,
		},
		{
			name: "vertical non-finite source offset",
			left: ShapedCluster{GlyphID: 1, HasGlyph: true, Advance: 1, YOffset: math.Inf(1)},
			exit: &gposMarkBaseAnchor{Y: 1},
			entry: &gposMarkBaseAnchor{},
			scale: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shaped := ShapedText{Clusters: []ShapedCluster{tc.left, {GlyphID: 2, HasGlyph: true, XOffset: 17, YOffset: 19}}}
			before := shaped.Clusters[1]
			flags := &gposPairLookup{matchedCursivePairs: make(map[uint64]bool)}
			lookup := &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
				1: {Exit: tc.exit},
					2: {Entry: tc.entry},
			}}
			if err := applyOpenTypeCursivePositioningWithLookup(&shaped, lookup, flags, tc.scale); err == nil {
				t.Fatal("accepted non-finite CursivePos offset")
			}
			if shaped.Clusters[1].XOffset != before.XOffset || shaped.Clusters[1].YOffset != before.YOffset ||
				flags.matchedCursivePairs[uint64(1)] {
				t.Fatalf("failed CursivePos mutated target offset: got (%v,%v), want (%v,%v)",
					shaped.Clusters[1].XOffset, shaped.Clusters[1].YOffset, before.XOffset, before.YOffset)
			}
		})
	}
}


func TestOpenTypeGPOSMarkAttachmentsRejectNonFiniteOffsets(t *testing.T) {
	t.Run("MarkToBase", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			mark ShapedCluster
			anchor *gposMarkBaseAnchor
		}{
			{
				name: "horizontal overflow",
				mark: ShapedCluster{GlyphID: 2, HasGlyph: true, XOffset: math.MaxFloat64},
				anchor: &gposMarkBaseAnchor{X: 1},
			},
			{
				name: "vertical overflow",
				mark: ShapedCluster{GlyphID: 2, HasGlyph: true, YOffset: math.MaxFloat64},
				anchor: &gposMarkBaseAnchor{Y: 1},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				shaped := ShapedText{Clusters: []ShapedCluster{
					{GlyphID: 1, HasGlyph: true},
					tc.mark,
				}}
				before := shaped.Clusters[1]
				lookup := &gposMarkBaseLookup{
					marks: map[uint16]gposMarkBaseRecord{2: {Class: 0}},
					bases: map[uint16][]*gposMarkBaseAnchor{1: []*gposMarkBaseAnchor{tc.anchor}},
				}
				if lookup.bases[1][0] == nil || lookup.marks[2].Class != 0 {
					t.Fatal("invalid MarkToBase overflow fixture")
				}
				if err := applyOpenTypeMarkToBaseWithLookup(&shaped, lookup, nil, math.MaxFloat64); err == nil {
					t.Fatal("accepted overflowing MarkToBase offset")
				}
				if shaped.Clusters[1].XOffset != before.XOffset ||
					shaped.Clusters[1].YOffset != before.YOffset {
					t.Fatalf("failed MarkToBase partially mutated mark: got %+v, want offsets (%v,%v)",
						shaped.Clusters[1], before.XOffset, before.YOffset)
				}
			})
		}
	})
	t.Run("MarkToLigature", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 7, HasGlyph: true, LigatureComponents: []string{"f"}},
			{GlyphID: 3, HasGlyph: true, XOffset: math.MaxFloat64},
		}}
		flags := &gposPairLookup{matchedAttachmentGlyphs: make(map[int]bool)}
		lookup := &gposMarkLigatureLookup{
			marks: map[uint16]gposMarkBaseRecord{3: {Class: 0}},
			ligatures: map[uint16]gposMarkLigatureAttach{7: {Components: [][]*gposMarkBaseAnchor{{{X: 1}}}}},
		}
		if err := applyOpenTypeMarkToLigatureWithLookup(&shaped, lookup, flags, math.MaxFloat64); err == nil {
			t.Fatal("accepted overflowing MarkToLigature offset")
		}
		if shaped.Clusters[1].XOffset != math.MaxFloat64 || flags.matchedAttachmentGlyphs[1] {
			t.Fatalf("failed MarkToLigature partially mutated mark: %+v", shaped.Clusters[1])
		}
	})
	t.Run("MarkToMark", func(t *testing.T) {
		shaped := ShapedText{Clusters: []ShapedCluster{
			{GlyphID: 1, HasGlyph: true, XOffset: math.MaxFloat64},
			{GlyphID: 2, HasGlyph: true, XOffset: math.MaxFloat64},
		}}
		flags := &gposPairLookup{matchedAttachmentGlyphs: make(map[int]bool)}
		lookup := &gposMarkMarkLookup{
			marks: map[uint16]gposMarkBaseRecord{2: {Class: 0}},
			mark2: map[uint16][]*gposMarkBaseAnchor{1: {{}}},
		}
		if err := applyOpenTypeMarkToMarkWithLookup(&shaped, lookup, flags, 1); err == nil {
			t.Fatal("accepted overflowing MarkToMark offset")
		}
		if shaped.Clusters[1].XOffset != math.MaxFloat64 || flags.matchedAttachmentGlyphs[1] {
			t.Fatalf("failed MarkToMark partially mutated mark: %+v", shaped.Clusters[1])
		}
	})
}


func TestNextGPOSLookupGlyphSkipsGlyphlessClusters(t *testing.T) {
	clusters := []ShapedCluster{
		{GlyphID: 10, HasGlyph: true},
		{Text: "\u200b", HasGlyph: false},
		{GlyphID: 20, HasGlyph: true},
		{Text: "\u00ad", HasGlyph: false},
		{GlyphID: 30, HasGlyph: true},
	}
	lookup := gposPairLookup{}
	for _, tc := range []struct {
		start int
		want  int
	}{
		{start: 0, want: 0},
		{start: 1, want: 2},
		{start: 2, want: 2},
		{start: 3, want: 4},
		{start: 4, want: 4},
		{start: 5, want: -1},
	} {
		if got := nextGPOSLookupGlyph(clusters, tc.start, lookup); got != tc.want {
			t.Errorf("nextGPOSLookupGlyph(start=%d) = %d, want %d", tc.start, got, tc.want)
		}
	}
}


func TestOpenTypeGSUBLigatureSkipsGlyphlessClusters(t *testing.T) {
	clusters := []ShapedCluster{
		{Text: "a", GlyphID: 1, HasGlyph: true, Advance: 5, BreakAfter: true},
		{Text: "\uFE0F", HasGlyph: false, BreakAfter: true},
		{Text: "b", GlyphID: 2, HasGlyph: true, Advance: 6, BreakAfter: true},
	}
	rules := map[uint16][]openTypeLigatureRule{
		1: {{Components: []uint16{2}, OutputGlyph: 3}},
	}
	updated, removed, matched := applyOpenTypeNestedLigatureFiltered(clusters, 0, rules, gsubLookupFilter{})
	if !matched {
		t.Fatal("expected GSUB ligature to match across a glyphless cluster")
	}
	if len(updated) != 3 || updated[0].GlyphID != 3 || !updated[0].HasGlyph ||
		updated[0].Text != "a" || len(updated[0].LigatureComponents) != 2 ||
		updated[1].Text != "\uFE0F" || updated[1].HasGlyph || !updated[1].LigatureSpanContinuation ||
		updated[2].Text != "b" || updated[2].HasGlyph || !updated[2].LigatureSpanContinuation {
		t.Fatalf("GSUB ligature result = %+v, want source-ordered glyph and continuation clusters", updated)
	}
	if len(removed) != 0 {
		t.Fatalf("removed source positions = %v, want no removed clusters", removed)
	}
	if updated[0].BreakAfter || updated[1].BreakAfter || !updated[2].BreakAfter {
		t.Fatalf("break opportunities = [%v %v %v], want only the final source cluster breakable", updated[0].BreakAfter, updated[1].BreakAfter, updated[2].BreakAfter)
	}
	if err := ValidateShapedText("a\uFE0Fb", ShapedText{Clusters: updated}); err != nil {
		t.Fatalf("non-contiguous ligature changed source order: %v", err)
	}
}


func TestSplitTrailingVariationSelectors(t *testing.T) {
	tests := []struct {
		name, input, wantBase, wantSelectors string
	}{
		{name: "plain text", input: "AB", wantBase: "AB"},
		{name: "BMP selector", input: "A\uFE0F", wantBase: "A", wantSelectors: "\uFE0F"},
		{name: "supplementary selector", input: "A\U000E0100", wantBase: "A", wantSelectors: "\U000E0100"},
		{name: "multiple trailing selectors", input: "A\uFE0F\U000E0100", wantBase: "A", wantSelectors: "\uFE0F\U000E0100"},
		{name: "standalone selector", input: "\uFE0F", wantBase: "\uFE0F"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			base, selectors := splitTrailingVariationSelectors(tc.input)
			if base != tc.wantBase || strings.Join(selectors, "") != tc.wantSelectors {
				t.Fatalf("splitTrailingVariationSelectors(%q) = (%q, %q), want (%q, %q)", tc.input, base, strings.Join(selectors, ""), tc.wantBase, tc.wantSelectors)
			}
		})
	}
}


func TestSFNTShaperExecutesTopLevelMultipleSubstitutionAndExtensionLookup(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
	put32 := func(data []byte, offset int, value uint32) { binary.BigEndian.PutUint32(data[offset:], value) }

	buildFont := func(extension bool) *FontContainer {
		// MultipleSubst Format 1: glyph 1 expands to glyphs 4 and 5.
		subtable := make([]byte, 20)
		put16(subtable, 0, 1)  // Format 1.
		put16(subtable, 2, 14) // Coverage offset.
		put16(subtable, 4, 1)  // SequenceCount.
		put16(subtable, 6, 8)  // Sequence offset.
		put16(subtable, 8, 2)  // Two output glyphs.
		put16(subtable, 10, 4)
		put16(subtable, 12, 5)
		put16(subtable, 14, 1) // Coverage Format 1.
		put16(subtable, 16, 1)
		put16(subtable, 18, 1) // Input glyph 1.

		var lookup []byte
		if extension {
			lookup = make([]byte, 16+len(subtable))
			put16(lookup, 0, 7) // ExtensionSubst.
			put16(lookup, 4, 1)
			put16(lookup, 6, 8)
			put16(lookup, 8, 1) // ExtensionSubst Format 1.
			put16(lookup, 10, 2) // Wrapped MultipleSubst.
			put32(lookup, 12, 8)
			copy(lookup[16:], subtable)
		} else {
			lookup = make([]byte, 8+len(subtable))
			put16(lookup, 0, 2) // MultipleSubst.
			put16(lookup, 4, 1)
			put16(lookup, 6, 8)
			copy(lookup[8:], subtable)
		}

		lookupList := make([]byte, 4+len(lookup))
		put16(lookupList, 0, 1)
		put16(lookupList, 2, 4)
		copy(lookupList[4:], lookup)

		gsub := make([]byte, 46+len(lookupList))
		put32(gsub, 0, 0x00010000)
		put16(gsub, 4, 10) // ScriptList.
		put16(gsub, 6, 30) // FeatureList.
		put16(gsub, 8, 46) // LookupList.
		put16(gsub, 10, 1)
		copy(gsub[12:16], "DFLT")
		put16(gsub, 16, 8)
		put16(gsub, 18, 4)
		put16(gsub, 26, 1)
		put16(gsub, 28, 0)
		put16(gsub, 30, 1)
		copy(gsub[32:36], "rlig")
		put16(gsub, 36, 8)
		put16(gsub, 40, 1)
		put16(gsub, 42, 0)
		copy(gsub[46:], lookupList)

		head := make([]byte, 54)
		put16(head, 18, 1000)
		hhea := make([]byte, 36)
		put16(hhea, 34, 8)
		maxp := make([]byte, 6)
		put16(maxp, 4, 8)
		hmtx := make([]byte, 32)
		for glyph := 0; glyph < 8; glyph++ {
			put16(hmtx, glyph*4, uint16(300+glyph*10))
		}

		data := make([]byte, 0)
		tables := make(map[string]FontTable)
		appendTable := func(tag string, table []byte) {
			offset := uint32(len(data))
			data = append(data, table...)
			tables[tag] = FontTable{Offset: offset, Length: uint32(len(table))}
		}
		appendTable("GSUB", gsub)
		appendTable("head", head)
		appendTable("hhea", hhea)
		appendTable("maxp", maxp)
		appendTable("hmtx", hmtx)
		return &FontContainer{data: data, tables: tables}
	}

	for _, extension := range []bool{false, true} {
		name := "direct"
		if extension {
			name = "extension_wrapped"
		}
		t.Run(name, func(t *testing.T) {
			font := buildFont(extension)
			shaped := ShapedText{Clusters: []ShapedCluster{
				{GlyphID: 1, Text: "a", HasGlyph: true, Advance: 999, BreakAfter: true},
				{GlyphID: 2, Text: "b", HasGlyph: true, Advance: 999},
			}}
			if err := (SFNTShaper{Font: font}).applyGSUBSubstitutions(&shaped, 1); err != nil {
				t.Fatalf("apply top-level MultipleSubst: %v", err)
			}
			if len(shaped.Clusters) != 3 {
				t.Fatalf("expanded cluster count = %d, want 3: %#v", len(shaped.Clusters), shaped.Clusters)
			}
			wantGlyphs := []uint16{4, 5, 2}
			wantTexts := []string{"a", "", "b"}
			wantAdvances := []float64{340, 350, 320}
			for i := range wantGlyphs {
				got := shaped.Clusters[i]
				if got.GlyphID != wantGlyphs[i] || got.Text != wantTexts[i] || !got.HasGlyph || got.Advance != wantAdvances[i] {
					t.Errorf("cluster %d = %+v, want glyph=%d text=%q advance=%v", i, got, wantGlyphs[i], wantTexts[i], wantAdvances[i])
				}
			}
			if shaped.Clusters[0].BreakAfter || !shaped.Clusters[1].BreakAfter || shaped.Clusters[2].BreakAfter {
				t.Fatalf("BreakAfter propagation = [%v %v %v], want [false true false]", shaped.Clusters[0].BreakAfter, shaped.Clusters[1].BreakAfter, shaped.Clusters[2].BreakAfter)
			}
		})
	}

	t.Run("malformed_sequence_offset", func(t *testing.T) {
		malformed := make([]byte, 20)
		put16(malformed, 0, 1)
		put16(malformed, 2, 14)
		put16(malformed, 4, 1)
		put16(malformed, 6, 0xffff)
		put16(malformed, 14, 1)
		put16(malformed, 16, 1)
		put16(malformed, 18, 1)
		if _, err := parseOpenTypeMultipleSubstitutionSubtable(malformed, 8); err == nil {
			t.Fatal("expected out-of-bounds Sequence offset to be rejected")
		}
	})
}


func TestSFNTShaperAppliesLaterLookupToMultipleSubstitutionOutputs(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
	put32 := func(data []byte, offset int, value uint32) { binary.BigEndian.PutUint32(data[offset:], value) }

	// Lookup 0: glyph 1 -> [4, 5] via MultipleSubst.
	multiple := make([]byte, 20)
	put16(multiple, 0, 1)
	put16(multiple, 2, 14)
	put16(multiple, 4, 1)
	put16(multiple, 6, 8)
	put16(multiple, 8, 2)
	put16(multiple, 10, 4)
	put16(multiple, 12, 5)
	put16(multiple, 14, 1)
	put16(multiple, 16, 1)
	put16(multiple, 18, 1)
	lookup0 := make([]byte, 8+len(multiple))
	put16(lookup0, 0, 2)
	put16(lookup0, 4, 1)
	put16(lookup0, 6, 8)
	copy(lookup0[8:], multiple)

	// Lookup 1: SingleSubst maps the first output glyph 4 -> 6.
	single := make([]byte, 16)
	put16(single, 0, 1) // SingleSubst Format 1.
	put16(single, 2, 8) // Coverage offset.
	put16(single, 4, 2) // DeltaGlyphID.
	put16(single, 8, 1)  // Coverage Format 1.
	put16(single, 10, 1) // One covered glyph.
	put16(single, 12, 4) // Covered glyph 4.
	// Keep a trailing word so the Coverage payload remains fully bounded
	// when the fixture is sliced at the containing lookup boundary.
	put16(single, 14, 0)
	lookup1 := make([]byte, 8+len(single))
	put16(lookup1, 0, 1)
	put16(lookup1, 4, 1)
	put16(lookup1, 6, 8)
	copy(lookup1[8:], single)

	lookupList := make([]byte, 6+len(lookup0)+len(lookup1))
	put16(lookupList, 0, 2)
	put16(lookupList, 2, 6)
	put16(lookupList, 4, uint16(6+len(lookup0)))
	copy(lookupList[6:], lookup0)
	copy(lookupList[6+len(lookup0):], lookup1)

	gsub := make([]byte, 46+len(lookupList))
	put32(gsub, 0, 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 46)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 26, 1)
	put16(gsub, 28, 0)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 2)
	put16(gsub, 42, 0)
	put16(gsub, 44, 1)
	copy(gsub[46:], lookupList)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 8)
	maxp := make([]byte, 6)
	put16(maxp, 4, 8)
	hmtx := make([]byte, 32)
	for glyph := 0; glyph < 8; glyph++ {
		put16(hmtx, glyph*4, uint16(300+glyph*10))
	}

	var fontData []byte
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaped := ShapedText{Clusters: []ShapedCluster{{GlyphID: 1, Text: "a", HasGlyph: true}}}
	if err := (SFNTShaper{Font: &FontContainer{data: fontData, tables: tables}}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply ordered MultipleSubst then SingleSubst: %v", err)
	}
	if len(shaped.Clusters) != 2 || shaped.Clusters[0].GlyphID != 6 || shaped.Clusters[1].GlyphID != 5 {
		t.Fatalf("LookupList-ordered result = %#v, want glyphs [6 5]", shaped.Clusters)
	}
	if shaped.Clusters[0].Text != "a" || shaped.Clusters[1].Text != "" {
		t.Fatalf("LookupList-ordered text ownership = %#v, want [a, empty]", shaped.Clusters)
	}
}

func TestSFNTShaperMultipleSubstitutionHonorsIgnoreMarks(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
	put32 := func(data []byte, offset int, value uint32) { binary.BigEndian.PutUint32(data[offset:], value) }

	subtable := make([]byte, 28)
	put16(subtable, 0, 1)  // MultipleSubst Format 1.
	put16(subtable, 2, 20) // Coverage offset.
	put16(subtable, 4, 2)  // Two Sequence tables.
	put16(subtable, 6, 10) // Sequence 0 starts after the offset array.
	put16(subtable, 8, 14) // Sequence 1 follows Sequence 0.
	put16(subtable, 10, 1)
	put16(subtable, 12, 4) // Glyph 1 -> [4].
	put16(subtable, 14, 2)
	put16(subtable, 16, 6)
	put16(subtable, 18, 7) // Glyph 5 -> [6, 7], must be ignored.
	put16(subtable, 20, 1) // Coverage Format 1.
	put16(subtable, 22, 2)
	put16(subtable, 24, 1)
	put16(subtable, 26, 5)

	lookup := make([]byte, 8+len(subtable))
	put16(lookup, 0, 2)
	put16(lookup, 2, 0x0008) // IgnoreMarks.
	put16(lookup, 4, 1)
	put16(lookup, 6, 8)
	copy(lookup[8:], subtable)

	lookupList := make([]byte, 4+len(lookup))
	put16(lookupList, 0, 1)
	put16(lookupList, 2, 4)
	copy(lookupList[4:], lookup)

	gsub := make([]byte, 46+len(lookupList))
	put32(gsub, 0, 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 46)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 26, 1)
	put16(gsub, 28, 0)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 42, 0)
	copy(gsub[46:], lookupList)

	// GDEF 1.0 GlyphClassDef Format 1: glyph 5 is a Mark glyph (class 3).
	gdef := make([]byte, 20)
	put32(gdef, 0, 0x00010000)
	put16(gdef, 4, 12)
	put16(gdef, 12, 1)
	put16(gdef, 14, 5)
	put16(gdef, 16, 1)
	put16(gdef, 18, 3)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 8)
	maxp := make([]byte, 6)
	put16(maxp, 4, 8)
	hmtx := make([]byte, 32)
	for glyph := 0; glyph < 8; glyph++ {
		put16(hmtx, glyph*4, uint16(300+glyph*10))
	}

	var fontData []byte
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("GDEF", gdef)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 5, Text: "", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: &FontContainer{data: fontData, tables: tables}}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply MultipleSubst with IgnoreMarks: %v", err)
	}
	if len(shaped.Clusters) != 2 {
		t.Fatalf("cluster count = %d, want 2: %#v", len(shaped.Clusters), shaped.Clusters)
	}
	if shaped.Clusters[0].GlyphID != 4 || shaped.Clusters[1].GlyphID != 5 {
		t.Fatalf("glyphs after IgnoreMarks MultipleSubst = [%d %d], want [4 5]", shaped.Clusters[0].GlyphID, shaped.Clusters[1].GlyphID)
	}
	if shaped.Clusters[1].Text != "" || !shaped.Clusters[1].HasGlyph {
		t.Fatalf("ignored mark cluster was not preserved: %+v", shaped.Clusters[1])
	}
}

func TestOpenTypeMultipleSubstitutionRejectsOverlappingRecords(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:], value)
	}

	// Sequence 0 begins at byte 8 and claims four bytes; Coverage begins
	// at byte 10, so the Sequence payload aliases the Coverage record.
	overlapCoverage := make([]byte, 16)
	put16(overlapCoverage, 0, 1)
	put16(overlapCoverage, 2, 10)
	put16(overlapCoverage, 4, 1)
	put16(overlapCoverage, 6, 8)
	put16(overlapCoverage, 8, 1)
	put16(overlapCoverage, 10, 1)
	put16(overlapCoverage, 12, 1)
	put16(overlapCoverage, 14, 0)
	if _, err := parseOpenTypeMultipleSubstitutionSubtable(overlapCoverage, 8); err == nil || !strings.Contains(err.Error(), "invalid or truncated GSUB multiple substitution Sequence 0") {
		t.Fatalf("overlapping Sequence/Coverage error = %v, want Sequence 0 boundary rejection", err)
	}

	// Sequence 0 must not consume bytes belonging to Sequence 1.
	sequenceOverlap := make([]byte, 28)
	put16(sequenceOverlap, 0, 1)
	put16(sequenceOverlap, 2, 20)
	put16(sequenceOverlap, 4, 2)
	put16(sequenceOverlap, 6, 10)
	put16(sequenceOverlap, 8, 16)
	put16(sequenceOverlap, 10, 3) // Claims 3 outputs, but only 2 fit before offset 16.
	put16(sequenceOverlap, 12, 4)
	put16(sequenceOverlap, 14, 5)
	put16(sequenceOverlap, 16, 1) // Sequence 1 starts here.
	put16(sequenceOverlap, 18, 6)
	put16(sequenceOverlap, 20, 1) // Coverage Format 1.
	put16(sequenceOverlap, 22, 2)
	put16(sequenceOverlap, 24, 1)
	put16(sequenceOverlap, 26, 2)
	if _, err := parseOpenTypeMultipleSubstitutionSubtable(sequenceOverlap, 8); err == nil || !strings.Contains(err.Error(), "invalid or truncated GSUB multiple substitution Sequence 0") {
		t.Fatalf("overlapping Sequence payload error = %v, want Sequence 0 truncation", err)
	}

	// Two Sequence offsets must not alias the same record.
	duplicateSequence := make([]byte, 22)
	put16(duplicateSequence, 0, 1)
	put16(duplicateSequence, 2, 14)
	put16(duplicateSequence, 4, 2)
	put16(duplicateSequence, 6, 10)
	put16(duplicateSequence, 8, 10)
	put16(duplicateSequence, 10, 1)
	put16(duplicateSequence, 12, 4)
	put16(duplicateSequence, 14, 1) // Coverage Format 1.
	put16(duplicateSequence, 16, 2) // Two covered glyphs match SequenceCount.
	put16(duplicateSequence, 18, 1)
	put16(duplicateSequence, 20, 2)
	if _, err := parseOpenTypeMultipleSubstitutionSubtable(duplicateSequence, 8); err == nil || !strings.Contains(err.Error(), "duplicate GSUB multiple substitution Sequence offset") {
		t.Fatalf("duplicate Sequence offset error = %v, want duplicate-offset rejection", err)
	}
}


func TestOpenTypeMultipleSubstitutionCoverageFormat2(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:], value)
	}

	// One Coverage range expands to two glyphs, so Coverage cardinality
	// matches SequenceCount even though the encoded range count is one.
	valid := make([]byte, 28)
	put16(valid, 0, 1)  // MultipleSubst format.
	put16(valid, 2, 18) // Coverage offset.
	put16(valid, 4, 2)  // SequenceCount.
	put16(valid, 6, 10) // Sequence 0.
	put16(valid, 8, 14) // Sequence 1.
	put16(valid, 10, 1) // Sequence 0 output count.
	put16(valid, 12, 3)
	put16(valid, 14, 1) // Sequence 1 output count.
	put16(valid, 16, 4)
	put16(valid, 18, 2) // Coverage Format 2.
	put16(valid, 20, 1) // One range record.
	put16(valid, 22, 1) // Start glyph.
	put16(valid, 24, 2) // End glyph.
	put16(valid, 26, 0) // StartCoverageIndex.
	got, err := parseOpenTypeMultipleSubstitutionSubtable(valid, 8)
	if err != nil {
		t.Fatalf("parse MultipleSubst Coverage Format 2: %v", err)
	}
	if len(got) != 2 || len(got[1]) != 1 || got[1][0] != 3 || len(got[2]) != 1 || got[2][0] != 4 {
		t.Fatalf("Coverage Format 2 substitution map = %#v, want glyph 1 -> [3], glyph 2 -> [4]", got)
	}

	// The Sequence payload begins before Coverage but extends into its
	// Format 2 range record. Its available byte range must stop at Coverage.
	overlap := make([]byte, 24)
	put16(overlap, 0, 1)
	put16(overlap, 2, 14) // Coverage begins before the Sequence's declared payload ends.
	put16(overlap, 4, 1)
	put16(overlap, 6, 8)
	put16(overlap, 8, 3) // Three outputs need eight bytes, but only six precede Coverage.
	put16(overlap, 10, 3)
	put16(overlap, 12, 4)
	put16(overlap, 14, 2) // Coverage Format 2.
	put16(overlap, 16, 1) // One range record.
	put16(overlap, 18, 1)
	put16(overlap, 20, 1) // Keep expanded Coverage cardinality equal to SequenceCount.
	put16(overlap, 22, 0)
	if _, err := parseOpenTypeMultipleSubstitutionSubtable(overlap, 8); err == nil || !strings.Contains(err.Error(), "invalid or truncated GSUB multiple substitution Sequence 0") {
		t.Fatalf("Format 2 Sequence/Coverage overlap error = %v, want bounded Sequence rejection", err)
	}
}


func TestSFNTShaperMultipleSubstitutionCoverageFormat2(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:], value) }
	put32 := func(data []byte, offset int, value uint32) { binary.BigEndian.PutUint32(data[offset:], value) }

	// Two adjacent input glyphs are covered by one Format 2 range. Each
	// glyph has its own Sequence record and expands to two output glyphs.
	multiple := make([]byte, 32)
	put16(multiple, 0, 1)
	put16(multiple, 2, 22) // Coverage follows both Sequence records.
	put16(multiple, 4, 2)
	put16(multiple, 6, 10)
	put16(multiple, 8, 16)
	put16(multiple, 10, 2)
	put16(multiple, 12, 4)
	put16(multiple, 14, 5)
	put16(multiple, 16, 2)
	put16(multiple, 18, 6)
	put16(multiple, 20, 7)
	put16(multiple, 22, 2) // Coverage Format 2.
	put16(multiple, 24, 1) // One range record covers two glyphs.
	put16(multiple, 26, 1)
	put16(multiple, 28, 2)
	put16(multiple, 30, 0)

	lookup := make([]byte, 8+len(multiple))
	put16(lookup, 0, 2) // GSUB Lookup Type 2.
	put16(lookup, 4, 1)
	put16(lookup, 6, 8)
	copy(lookup[8:], multiple)

	lookupList := make([]byte, 4+len(lookup))
	put16(lookupList, 0, 1)
	put16(lookupList, 2, 4)
	copy(lookupList[4:], lookup)

	gsub := make([]byte, 46+len(lookupList))
	put32(gsub, 0, 0x00010000)
	put16(gsub, 4, 10)
	put16(gsub, 6, 30)
	put16(gsub, 8, 46)
	put16(gsub, 10, 1)
	copy(gsub[12:16], "DFLT")
	put16(gsub, 16, 8)
	put16(gsub, 18, 4)
	put16(gsub, 26, 1)
	put16(gsub, 28, 0)
	put16(gsub, 30, 1)
	copy(gsub[32:36], "rlig")
	put16(gsub, 36, 8)
	put16(gsub, 40, 1)
	put16(gsub, 42, 0)
	put16(gsub, 44, 0)
	copy(gsub[46:], lookupList)

	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 8)
	maxp := make([]byte, 6)
	put16(maxp, 4, 8)
	hmtx := make([]byte, 32)
	for glyph := 0; glyph < 8; glyph++ {
		put16(hmtx, glyph*4, uint16(300+glyph*10))
	}

	var fontData []byte
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GSUB", gsub)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)

	shaped := ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, Text: "a", HasGlyph: true},
		{GlyphID: 2, Text: "b", HasGlyph: true},
	}}
	if err := (SFNTShaper{Font: &FontContainer{data: fontData, tables: tables}}).applyGSUBSubstitutions(&shaped, 1); err != nil {
		t.Fatalf("apply MultipleSubst with Coverage Format 2: %v", err)
	}
	if len(shaped.Clusters) != 4 {
		t.Fatalf("Coverage Format 2 expanded cluster count = %d, want 4: %#v", len(shaped.Clusters), shaped.Clusters)
	}
	wantGlyphs := []uint16{4, 5, 6, 7}
	for i, want := range wantGlyphs {
		if shaped.Clusters[i].GlyphID != want {
			t.Fatalf("Coverage Format 2 output glyph[%d] = %d, want %d; clusters=%#v", i, shaped.Clusters[i].GlyphID, want, shaped.Clusters)
		}
	}
	if shaped.Clusters[0].Text != "a" || shaped.Clusters[1].Text != "" || shaped.Clusters[2].Text != "b" || shaped.Clusters[3].Text != "" {
		t.Fatalf("Coverage Format 2 source ownership = %#v, want [a, empty, b, empty]", shaped.Clusters)
	}
}

// TestOpenTypeMultipleSubstitutionCoverageFormat2SupportsDisjointRanges verifies
// that Coverage Format 2 range records preserve their global coverage indices.
func TestOpenTypeMultipleSubstitutionCoverageFormat2SupportsDisjointRanges(t *testing.T) {
	put16 := func(data []byte, offset int, value uint16) {
		binary.BigEndian.PutUint16(data[offset:], value)
	}

	data := make([]byte, 40)
	put16(data, 0, 1)  // MultipleSubst Format 1.
	put16(data, 2, 24) // Coverage follows all Sequence records.
	put16(data, 4, 3)  // Three covered input glyphs.
	put16(data, 6, 12)
	put16(data, 8, 16)
	put16(data, 10, 20)
	for i, glyph := range []uint16{4, 5, 6} {
		offset := 12 + i*4
		put16(data, offset, 1)
		put16(data, offset+2, glyph)
	}
	put16(data, 24, 2) // Coverage Format 2.
	put16(data, 26, 2) // Two disjoint ranges.
	put16(data, 28, 1) // First range: glyphs 1-2.
	put16(data, 30, 2)
	put16(data, 32, 0) // Coverage indices 0-1.
	put16(data, 34, 5) // Second range: glyph 5.
	put16(data, 36, 5)
	put16(data, 38, 2) // Coverage index continues across ranges.

	got, err := parseOpenTypeMultipleSubstitutionSubtable(data, 8)
	if err != nil {
		t.Fatalf("parse disjoint Coverage Format 2 ranges: %v", err)
	}
	want := map[uint16]uint16{1: 4, 2: 5, 5: 6}
	if len(got) != len(want) {
		t.Fatalf("substitution map = %#v, want %d entries", got, len(want))
	}
	for input, output := range want {
		if len(got[input]) != 1 || got[input][0] != output {
			t.Errorf("glyph %d substitution = %v, want [%d]", input, got[input], output)
		}
	}
}


func TestOpenTypeScriptAndLanguageSelectionForGSUBAndGPOS(t *testing.T) {
	buildLayout := func(firstFeature, secondFeature string) []byte {
		data := make([]byte, 122)
		put16 := func(offset int, value uint16) { binary.BigEndian.PutUint16(data[offset:offset+2], value) }
		// ScriptList with sorted DFLT and arab records.
		put16(0, 2)
		copy(data[2:6], "DFLT")
		put16(6, 14)
		copy(data[8:12], "arab")
		put16(12, 40)
		// DFLT Script: default LangSys selects feature 0; ENG selects feature 1.
		put16(14, 10)
		put16(16, 1)
		copy(data[18:22], "ENG ")
		put16(22, 18)
		put16(24, 0)
		put16(26, 0xffff)
		put16(28, 1)
		put16(30, 0)
		put16(32, 0)
		put16(34, 0xffff)
		put16(36, 1)
		put16(38, 1)
		// arab Script: default selects feature 1; ENG selects feature 0.
		put16(40, 10)
		put16(42, 1)
		copy(data[44:48], "ENG ")
		put16(48, 18)
		put16(50, 0)
		put16(52, 0xffff)
		put16(54, 1)
		put16(56, 1)
		put16(58, 0)
		put16(60, 0xffff)
		put16(62, 1)
		put16(64, 0)
		// FeatureList: two distinct, empty Feature tables.
		put16(100, 2)
		copy(data[102:106], firstFeature)
		put16(106, 14)
		copy(data[108:112], secondFeature)
		put16(112, 18)
		put16(114, 0)
		put16(116, 0)
		put16(118, 0)
		put16(120, 0)
		return data
	}

	t.Run("GSUB explicit script and language", func(t *testing.T) {
		data := buildLayout("ccmp", "locl")
		for _, tc := range []struct {
			name, script, language string
			want []int
		}{
			{name: "default script and default language", want: []int{0}},
			{name: "explicit language", script: "DFLT", language: "ENG ", want: []int{1}},
			{name: "missing language falls back to default", script: "DFLT", language: "FRA ", want: []int{0}},
			{name: "explicit script", script: "arab", want: []int{1}},
			{name: "explicit script and language", script: "arab", language: "ENG ", want: []int{0}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got, err := selectOpenTypeDefaultFeaturesForScriptLanguage(data, 0, 100, "GSUB", tc.script, tc.language)
				if err != nil { t.Fatalf("select features: %v", err) }
				if !reflect.DeepEqual(got, tc.want) { t.Fatalf("selected features = %v, want %v", got, tc.want) }
			})
		}
		if _, err := selectOpenTypeDefaultFeaturesForScriptLanguage(data, 0, 100, "GSUB", "cyrl", ""); err == nil || !strings.Contains(err.Error(), "requested ScriptTag") {
			t.Fatalf("missing explicit ScriptTag error = %v", err)
		}
	})

	t.Run("GPOS explicit script and language", func(t *testing.T) {
		data := buildLayout("kern", "mark")
		got, err := selectOpenTypePositioningFeaturesForScriptLanguage(data, 0, 100, "DFLT", "ENG ")
		if err != nil { t.Fatalf("select GPOS features: %v", err) }
		if !reflect.DeepEqual(got, []int{1}) { t.Fatalf("selected GPOS features = %v, want [1]", got) }
		got, err = selectOpenTypePositioningFeaturesForScriptLanguage(data, 0, 100, "arab", "FRA ")
		if err != nil { t.Fatalf("select GPOS default fallback: %v", err) }
		if !reflect.DeepEqual(got, []int{1}) { t.Fatalf("GPOS fallback features = %v, want [1]", got) }
		if _, err := selectOpenTypePositioningFeaturesForScriptLanguage(data, 0, 100, "cyrl", ""); err == nil || !strings.Contains(err.Error(), "requested ScriptTag") {
			t.Fatalf("missing GPOS ScriptTag error = %v", err)
		}
	})

	t.Run("invalid tags", func(t *testing.T) {
		if err := validateOpenTypeScriptLanguageTags("lat", "ENG "); err == nil {
			t.Fatal("expected short ScriptTag to be rejected")
		}
		if err := validateOpenTypeScriptLanguageTags("latn", "EN\x00 "); err == nil {
			t.Fatal("expected non-printable LanguageTag byte to be rejected")
		}
	})
}
