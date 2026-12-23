package goheadless

import (
 "bytes"
 "image/color"
 "image/png"
 "testing"
)

func TestRasterizeDisplayListClipsAndPaintsInOrder(t *testing.T) {
 l:=&DisplayList{Viewport:Rect{Width:4,Height:3},Items:[]PaintCommand{
  {Kind:PaintBackground,Rect:Rect{X:-1,Y:-1,Width:3,Height:3},Color:"red"},
  {Kind:PaintBorder,Rect:Rect{X:1,Y:1,Width:4,Height:2},Color:"#0000ff",BorderStyle:"solid"},
 }}
 img,err:=RasterizeDisplayList(l);if err!=nil{t.Fatal(err)}
 if got:=img.RGBAAt(0,0);got!=(color.RGBA{R:255,A:255}){t.Fatalf("background=%v",got)}
 if got:=img.RGBAAt(1,1);got!=(color.RGBA{B:255,A:255}){t.Fatalf("border=%v",got)}
 if got:=img.RGBAAt(3,2);got!=(color.RGBA{B:255,A:255}){t.Fatalf("clipped edge=%v",got)}
}

func TestRasterizeDisplayListAlpha(t *testing.T) {
 l:=&DisplayList{Viewport:Rect{Width:1,Height:1},Items:[]PaintCommand{
  {Kind:PaintBackground,Rect:Rect{Width:1,Height:1},Color:"#ff0000"},
  {Kind:PaintBackground,Rect:Rect{Width:1,Height:1},Color:"rgba(0,0,255,0.5)"},
 }}
 img,err:=RasterizeDisplayList(l);if err!=nil{t.Fatal(err)}
 c:=img.RGBAAt(0,0);if c.R<120||c.R>130||c.B<125||c.B>130||c.A!=255{t.Fatalf("composite=%v",c)}
}

func TestEncodePNG(t *testing.T) {
 b,err:=EncodePNG(&DisplayList{Viewport:Rect{Width:2,Height:1},Items:[]PaintCommand{{Kind:PaintBackground,Rect:Rect{Width:2,Height:1},Color:"green"}}})
 if err!=nil{t.Fatal(err)}
 img,err:=png.Decode(bytes.NewReader(b));if err!=nil{t.Fatal(err)}
 if img.Bounds().Dx()!=2||img.Bounds().Dy()!=1{t.Fatalf("bounds=%v",img.Bounds())}
}

func TestRasterizeRejectsTextAndInvalidColor(t *testing.T) {
 for _,c:=range []PaintCommand{{Kind:PaintText,Text:"hello"},{Kind:PaintBackground,Rect:Rect{Width:1,Height:1},Color:"bogus"}} {
  _,err:=RasterizeDisplayList(&DisplayList{Viewport:Rect{Width:1,Height:1},Items:[]PaintCommand{c}})
  if err==nil{t.Fatalf("expected error for %+v",c)}
 }
}
