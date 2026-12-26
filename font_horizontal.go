package goheadless

import (
 "encoding/binary"
 "errors"
)

// GlyphHorizontalMetrics returns advance width and left side bearing in design units.
func (f *FontContainer) GlyphHorizontalMetrics(glyph uint16) (uint16,int16,error) {
 m,err:=f.Metrics();if err!=nil{return 0,0,err}
 if glyph>=m.GlyphCount{return 0,0,errors.New("goheadless: invalid glyph index")}
 hhea,ok:=f.Table("hhea");if !ok||len(hhea)!=36{return 0,0,errors.New("goheadless: invalid horizontal header")}
 for _,v:=range hhea[24:34] { if v!=0 { return 0,0,errors.New("goheadless: invalid horizontal header reserved fields") } }
 n:=int(binary.BigEndian.Uint16(hhea[34:36]))
 if n==0||n>int(m.GlyphCount){return 0,0,errors.New("goheadless: invalid horizontal metric count")}
 hmtx,ok:=f.Table("hmtx")
 if !ok||len(hmtx)!=4*n+2*(int(m.GlyphCount)-n){return 0,0,errors.New("goheadless: invalid horizontal metrics")}
 i:=int(glyph);if i<n{return binary.BigEndian.Uint16(hmtx[4*i:]),int16(binary.BigEndian.Uint16(hmtx[4*i+2:])),nil}
 return binary.BigEndian.Uint16(hmtx[4*(n-1):]),int16(binary.BigEndian.Uint16(hmtx[4*n+2*(i-n):])),nil
}
