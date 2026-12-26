package goheadless

import (
 "errors"
 "image"
 "image/color"
 "math"
 "unicode/utf8"
)

// SFNTRasterizer renders the same simple horizontal glyph sequence as SFNTShaper.
// It supports unhinted glyf outlines, not CFF, hinting, GPOS or complex shaping.
type SFNTRasterizer struct { Font *FontContainer }

type outlineVertex struct { x,y float64 }
type outlineEdge struct { a,b outlineVertex }

// RasterizeText returns a baseline-relative, antialiased coverage mask.
func (s SFNTRasterizer) RasterizeText(text string, style TextStyle) (*image.Alpha,error) {
 shaped,err:=(SFNTShaper{Font:s.Font}).ShapeText(text,style)
 if err!=nil{return nil,err}
 if !utf8.ValidString(text){return nil,errors.New("goheadless: invalid UTF-8")}
 if len(shaped.Clusters)==0{return nil,nil}
 m,err:=s.Font.Metrics();if err!=nil{return nil,err}
 size,ok:=layoutLengthValue(style.FontSize);if !ok{return nil,errors.New("goheadless: invalid font size")}
 scale:=size/float64(m.UnitsPerEm)
 var edges []outlineEdge
 minX,minY,maxX,maxY:=math.Inf(1),math.Inf(1),math.Inf(-1),math.Inf(-1)
 pen:=0.0
 add:=func(a,b outlineVertex) error {
  if a==b{return nil}
  if len(edges)>=200000{return errors.New("goheadless: outline edge budget exceeded")}
  edges=append(edges,outlineEdge{a,b})
  for _,p:=range []outlineVertex{a,b}{
   minX=math.Min(minX,p.x);maxX=math.Max(maxX,p.x);minY=math.Min(minY,p.y);maxY=math.Max(maxY,p.y)
  }
  return nil
 }
 for _,cl:=range shaped.Clusters {
  r,size:=utf8.DecodeRuneInString(cl.Text)
  // Standalone variation selectors are default-ignorable source clusters.
  // They remain in shaping output for source preservation but have no outline.
  if isUnicodeVariationSelector(r) {
   pen+=cl.Advance
   continue
  }
  id,err:=s.Font.GlyphIndex(r);if err!=nil{return nil,err}
  // ShapeText keeps a base+selector pair in one cluster and may select an
  // explicit cmap format-14 glyph. Rasterization must use that same glyph,
  // rather than silently drawing the base glyph a second time.
  if rsize<len(cl.Text) {
   selector,selectorSize:=utf8.DecodeRuneInString(cl.Text[rsize:])
   if selectorSize>0 && isUnicodeVariationSelector(selector) {
    variationGlyph,variationErr:=s.Font.GlyphIndexForVariation(r,selector)
    if variationErr!=nil{return nil,variationErr}
    if variationGlyph!=0 { id=variationGlyph }
   }
  }
  outline,err:=s.Font.GlyphOutline(id);if err!=nil{return nil,err}
  for _,contour:=range outline.Contours {
   if len(contour)==0{continue}
   points:=make([]struct{p outlineVertex;on bool},len(contour))
   for i,p:=range contour {points[i].p=outlineVertex{pen+float64(p.X)*scale,-float64(p.Y)*scale};points[i].on=p.OnCurve}
   midpoint:=func(a,b outlineVertex)outlineVertex{return outlineVertex{(a.x+b.x)/2,(a.y+b.y)/2}}
   first,last:=points[0],points[len(points)-1]
   start:=first.p
   index:=0
   if first.on {index=1} else if last.on {start=last.p} else {start=midpoint(last.p,first.p)}
   cur:=start
   for index<len(points) {
    p:=points[index]
    if p.on {if err:=add(cur,p.p);err!=nil{return nil,err};cur=p.p;index++;continue}
    next:=points[(index+1)%len(points)]
    end:=next.p
    if !next.on {end=midpoint(p.p,next.p)}
    // Fixed subdivision bounded by the edge budget; quadratic Beziers.
    prev:=cur
    for k:=1;k<=8;k++ {t:=float64(k)/8;u:=1-t
     v:=outlineVertex{u*u*cur.x+2*u*t*p.p.x+t*t*end.x,u*u*cur.y+2*u*t*p.p.y+t*t*end.y}
     if err:=add(prev,v);err!=nil{return nil,err};prev=v
    }
    cur=end;index++
    if next.on && index<len(points){index++}
   }
   if err:=add(cur,start);err!=nil{return nil,err}
  }
  pen+=cl.Advance
 }
 if len(edges)==0{return nil,nil}
 for _,v:=range []float64{minX,minY,maxX,maxY}{if math.IsNaN(v)||math.IsInf(v,0)||math.Abs(v)>1<<20{return nil,errors.New("goheadless: invalid outline bounds")}}
 left := int(math.Floor(minX))
 top := int(math.Floor(minY))
 right := int(math.Ceil(maxX))
 bottom := int(math.Ceil(maxY))
 bounds := image.Rect(left, top, right, bottom)
 w,h:=bounds.Dx(),bounds.Dy()
 if w<=0||h<=0{return nil,nil}
 if w>4096||h>4096||w*h>4*1024*1024||int64(w)*int64(h)*16*int64(len(edges))>100000000{return nil,errors.New("goheadless: text raster budget exceeded")}
 mask:=image.NewAlpha(bounds)
 // Four-by-four supersampling with nonzero winding fill.
 for y:=bounds.Min.Y;y<bounds.Max.Y;y++ {for x:=bounds.Min.X;x<bounds.Max.X;x++ {
  hits:=0
  for sy:=0;sy<4;sy++ {for sx:=0;sx<4;sx++ {
   px:=float64(x)+(float64(sx)+0.5)/4;py:=float64(y)+(float64(sy)+0.5)/4
   winding:=0
   for _,e:=range edges {
    cross:=(e.b.x-e.a.x)*(py-e.a.y)-(px-e.a.x)*(e.b.y-e.a.y)
    if e.a.y<=py && e.b.y>py && cross>0 {winding++}
    if e.a.y>py && e.b.y<=py && cross<0 {winding--}
   }
   if winding!=0{hits++}
  }}
  mask.SetAlpha(x,y,color.Alpha{A:uint8((hits*255+8)/16)})
 }}
 return mask,nil
}
