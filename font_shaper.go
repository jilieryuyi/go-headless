package goheadless

import (
 "errors"
 "math"
 "unicode/utf8"
)

// SFNTShaper maps Unicode scalars through a single font's cmap and horizontal
// metrics. It applies legacy kerning, but does not implement GSUB, GPOS, bidi,
// grapheme segmentation or font fallback. Use only for simple horizontal text.
type SFNTShaper struct { Font *FontContainer }

func (s SFNTShaper) ShapeText(text string, style TextStyle) (ShapedText,error) {
 var out ShapedText
 if s.Font==nil || !utf8.ValidString(text) { return out,errors.New("goheadless: invalid font or UTF-8 text") }
 size,ok:=layoutLengthValue(style.FontSize)
 if !ok || size<=0 || math.IsNaN(size) || math.IsInf(size,0) { return out,errors.New("goheadless: invalid font size") }
 m,err:=s.Font.Metrics(); if err!=nil{return out,err}
 scale:=size/float64(m.UnitsPerEm)
 out.Ascent=math.Max(0,float64(m.Ascent)*scale)
 out.Descent=math.Max(0,-float64(m.Descent)*scale)
 out.LineGap=math.Max(0,float64(m.LineGap)*scale)
 var prev uint16
 for _,r:=range text {
  glyph,err:=s.Font.GlyphIndex(r); if err!=nil{return ShapedText{},err}
  advance,_,err:=s.Font.GlyphHorizontalMetrics(glyph); if err!=nil{return ShapedText{},err}
  if len(out.Clusters)>0 {
   kern,err:=s.Font.Kerning(prev,glyph); if err!=nil{return ShapedText{},err}
   last:=&out.Clusters[len(out.Clusters)-1]
   last.Advance+=float64(kern)*scale
   if last.Advance<0{return ShapedText{},errors.New("goheadless: negative kerned advance")}
  }
  out.Clusters=append(out.Clusters,ShapedCluster{Text:string(r),Advance:float64(advance)*scale,BreakAfter:r==' '})
  prev=glyph
 }
 if err:=ValidateShapedText(text,out);err!=nil{return ShapedText{},err}
 return out,nil
}

// SelectSFNTFont selects the first font covering every scalar in text.
// A zero glyph index is treated as missing. This is whole-run selection,
// not per-character fallback; malformed fonts return an error.
func SelectSFNTFont(text string, fonts []*FontContainer) (*FontContainer,error) {
 if !utf8.ValidString(text){return nil,errors.New("goheadless: invalid UTF-8 text")}
 for _,font:=range fonts {
  if font==nil{return nil,errors.New("goheadless: nil font candidate")}
  if _,err:=font.Metrics();err!=nil{return nil,err}
  covered:=true
  for _,r:=range text {
   glyph,err:=font.GlyphIndex(r);if err!=nil{return nil,err}
   if glyph==0{covered=false;break}
  }
  if covered{return font,nil}
 }
 return nil,errors.New("goheadless: no font covers text")
}
