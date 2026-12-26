package goheadless

import (
 "encoding/binary"
 "errors"
 "math"
)

// GlyphOutline reads unhinted TrueType outlines, including composite glyphs
// with XY offsets or point-to-point attachment.
const maxGlyphOutlineComponents = 4096

func (f *FontContainer) GlyphOutline(glyph uint16) (GlyphOutline,error) {
 return f.glyphOutline(glyph,make(map[uint16]bool),0,&glyphOutlineBudget{})
}

func (f *FontContainer) glyphOutline(glyph uint16, active map[uint16]bool, depth int, budget *glyphOutlineBudget) (GlyphOutline,error) {
 var out GlyphOutline
 bad:=errors.New("goheadless: invalid composite glyph")
 if depth>32||active[glyph]{return out,bad}
 m,err:=f.Metrics();if err!=nil{return out,err};if glyph>=m.GlyphCount{return out,bad}
 head,ok:=f.Table("head");if !ok||len(head)<54{return out,bad}
 loca,ok:=f.Table("loca");if !ok{return out,bad}
 glyf,ok:=f.Table("glyf");if !ok{return out,bad}
 u16:=func(b []byte)uint16{return binary.BigEndian.Uint16(b)}
 i:=int(glyph);var start,end uint32
 locaFormat:=int16(u16(head[50:]))
 entrySize:=2
 if locaFormat==1{entrySize=4}else if locaFormat!=0{return out,bad}
 if len(loca)<entrySize*(int(m.GlyphCount)+1){return out,bad}
 readOffset:=func(index int)uint32{
  if entrySize==2{return uint32(u16(loca[index*2:]))*2}
  return binary.BigEndian.Uint32(loca[index*4:])
 }
 start,end=readOffset(i),readOffset(i+1)
 if i>0&&readOffset(i-1)>start{return out,bad}
 if i+2<=int(m.GlyphCount)&&end>readOffset(i+2){return out,bad}
 if start>end||uint64(end)>uint64(len(glyf)){return out,bad}
 if i>0&&uint64(readOffset(i-1))>uint64(len(glyf)){return out,bad}
 if i+2<=int(m.GlyphCount)&&uint64(readOffset(i+2))>uint64(len(glyf)){return out,bad}
 if start==end{return out,nil}
 b:=glyf[int(start):int(end)];if len(b)<10{return out,bad}
 contours:=int16(u16(b))
 if contours>=0{return f.simpleGlyphOutline(glyph,budget)}
 if contours!=-1{return out,bad}
 // Composite glyphs use the same signed bounding-box header as simple glyphs.
 if int16(u16(b[2:]))>int16(u16(b[6:])) || int16(u16(b[4:]))>int16(u16(b[8:])) { return out,bad }
 active[glyph]=true;defer delete(active,glyph)
 pos:=10;total:=0
 for {
  if pos+4>len(b){return GlyphOutline{},bad}
  flags,id:=u16(b[pos:]),u16(b[pos+2:]);pos+=4
  // Reject reserved composite-component flag bits instead of silently
  // interpreting malformed records as valid component transforms.
  if flags & ^uint16(0x1fef) != 0 { return GlyphOutline{},bad }
  // Instructions are stored after the final component, never before another component.
  if flags&0x120==0x120 { return GlyphOutline{},bad }
  budget.components++
  if budget.components > maxGlyphOutlineComponents { return GlyphOutline{},bad }
  var dx,dy float64
  var parentPoint,childPoint int
  if flags&1!=0{
   if pos+4>len(b){return GlyphOutline{},bad}
   if flags&2!=0{dx=float64(int16(u16(b[pos:])));dy=float64(int16(u16(b[pos+2:])))}else{parentPoint=int(u16(b[pos:]));childPoint=int(u16(b[pos+2:]))};pos+=4
  }else{
   if pos+2>len(b){return GlyphOutline{},bad}
   if flags&2!=0{dx=float64(int8(b[pos]));dy=float64(int8(b[pos+1]))}else{parentPoint=int(b[pos]);childPoint=int(b[pos+1])};pos+=2
  }
  a,d,c,e:=1.0,1.0,0.0,0.0
  read:=func()(float64,bool){if pos+2>len(b){return 0,false};v:=float64(int16(u16(b[pos:])))/16384;pos+=2;return v,true}
  switch flags&0xc8 {
  case 0:
  case 8:
   v,ok:=read();if !ok{return GlyphOutline{},bad};a=v;d=v
  case 0x40:
   var ok bool;a,ok=read();if !ok{return GlyphOutline{},bad};d,ok=read();if !ok{return GlyphOutline{},bad}
  case 0x80:
   var ok bool;a,ok=read();if !ok{return GlyphOutline{},bad};c,ok=read();if !ok{return GlyphOutline{},bad};e,ok=read();if !ok{return GlyphOutline{},bad};d,ok=read();if !ok{return GlyphOutline{},bad}
  default:return GlyphOutline{},bad
  }
  if flags&0x1800==0x1800{return GlyphOutline{},bad}
  if flags&0x800!=0{dx,dy=a*dx+e*dy,c*dx+d*dy}
  if flags&4!=0{dx=math.Round(dx);dy=math.Round(dy)}
  child,err:=f.glyphOutline(id,active,depth+1,budget);if err!=nil{return GlyphOutline{},err}
  if flags&2==0{
   pointAt:=func(o GlyphOutline,n int)(GlyphPoint,bool){for _,c:=range o.Contours{if n<len(c){return c[n],true};n-=len(c)};return GlyphPoint{},false}
   p,ok:=pointAt(out,parentPoint);if !ok{return GlyphOutline{},bad}
   q,ok:=pointAt(child,childPoint);if !ok{return GlyphOutline{},bad}
   dx=float64(p.X)-(a*float64(q.X)+e*float64(q.Y));dy=float64(p.Y)-(c*float64(q.X)+d*float64(q.Y))
  }
  for _,contour:=range child.Contours{
   total+=len(contour)
   if total>maxGlyphOutlinePoints || len(contour)>maxGlyphOutlinePoints-budget.points { return GlyphOutline{},bad }
   budget.points += len(contour)
   dst:=make([]GlyphPoint,len(contour))
   for i,p:=range contour{x,y:=a*float64(p.X)+e*float64(p.Y)+dx,c*float64(p.X)+d*float64(p.Y)+dy
    if math.Abs(x)>1<<30||math.Abs(y)>1<<30{return GlyphOutline{},bad}
    dst[i]=GlyphPoint{int(math.Round(x)),int(math.Round(y)),p.OnCurve}
   }
   out.Contours=append(out.Contours,dst)
  }
  if flags&0x20==0{
   if flags&0x100!=0{
    if pos+2>len(b){return GlyphOutline{},bad}
    n:=int(u16(b[pos:]));pos+=2
    if n>len(b)-pos{return GlyphOutline{},bad}
    pos+=n
   }
   break
  }
 }
 // glyf records are padded to a two-byte boundary; allow only one zero pad byte.
 if len(b)-pos>1 || (pos<len(b) && b[pos]!=0) { return GlyphOutline{},bad }
 return out,nil
}
