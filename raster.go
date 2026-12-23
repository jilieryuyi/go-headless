package goheadless

import (
 "bytes"
 "errors"
 "fmt"
 "image"
 "image/color"
 "image/draw"
 "image/png"
 "math"
 "strconv"
 "strings"
)

// RasterizeDisplayList paints background and solid-border commands into an RGBA image.
// Text requires a glyph rasterizer and is rejected explicitly.
func RasterizeDisplayList(list *DisplayList) (*image.RGBA, error) {
 if list == nil { return nil, errors.New("goheadless: display list is nil") }
 w,h := list.Viewport.Width,list.Viewport.Height
 if w<=0 || h<=0 || math.IsNaN(w) || math.IsNaN(h) || math.IsInf(w,0) || math.IsInf(h,0) || w!=math.Trunc(w) || h!=math.Trunc(h) {
  return nil, errors.New("goheadless: raster viewport must have positive integer dimensions")
 }
 if h > 64*1024*1024 || w > (64*1024*1024)/h { return nil, errors.New("goheadless: raster viewport exceeds pixel budget") }
 canvas:=image.NewRGBA(image.Rect(0,0,int(w),int(h)))
 for i,c:=range list.Items {
  if c.Kind==PaintText { return nil,fmt.Errorf("goheadless: paint command %d contains text; glyph rasterizer unavailable",i) }
  if c.Kind!=PaintBackground && c.Kind!=PaintBorder { return nil,fmt.Errorf("goheadless: unsupported paint command %q",c.Kind) }
  if c.Kind==PaintBorder && c.BorderStyle!="" && !strings.EqualFold(c.BorderStyle,"solid") { return nil,fmt.Errorf("goheadless: unsupported border style %q",c.BorderStyle) }
  col,err:=parseRasterColor(c.Color); if err!=nil { return nil,fmt.Errorf("goheadless: paint command %d: %w",i,err) }
  rect,ok:=rasterRect(c.Rect,canvas.Bounds()); if ok && col.A>0 { draw.Draw(canvas,rect,&image.Uniform{C:col},image.Point{},draw.Over) }
 }
 return canvas,nil
}

// EncodePNG rasterizes a display list and encodes its pixels as PNG.
func EncodePNG(list *DisplayList) ([]byte,error) {
 img,err:=RasterizeDisplayList(list); if err!=nil{return nil,err}
 var b bytes.Buffer
 if err:=png.Encode(&b,img);err!=nil{return nil,fmt.Errorf("goheadless: encode PNG: %w",err)}
 return b.Bytes(),nil
}

// ScreenshotPNG returns a PNG screenshot for pages without text paint commands.
func (p *Page) ScreenshotPNG() ([]byte,error) {
 list,err:=p.DisplayList(); if err!=nil{return nil,err}
 return EncodePNG(list)
}

func rasterRect(r Rect,b image.Rectangle)(image.Rectangle,bool) {
 for _,v:=range []float64{r.X,r.Y,r.Width,r.Height} { if math.IsNaN(v)||math.IsInf(v,0){return image.Rectangle{},false} }
 if r.Width<=0||r.Height<=0{return image.Rectangle{},false}
 right,bottom:=r.X+r.Width,r.Y+r.Height
 if math.IsInf(right,0)||math.IsInf(bottom,0){return image.Rectangle{},false}
 x0,y0:=math.Floor(r.X),math.Floor(r.Y); x1,y1:=math.Ceil(right),math.Ceil(bottom)
 x0=math.Max(x0,float64(b.Min.X)); y0=math.Max(y0,float64(b.Min.Y)); x1=math.Min(x1,float64(b.Max.X)); y1=math.Min(y1,float64(b.Max.Y))
 if x1<=x0||y1<=y0{return image.Rectangle{},false}
 return image.Rect(int(x0),int(y0),int(x1),int(y1)),true
}

func parseRasterColor(s string) (color.RGBA, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	names := map[string]color.RGBA{
		"black": {A: 255}, "white": {R: 255, G: 255, B: 255, A: 255},
		"red": {R: 255, A: 255}, "green": {G: 128, A: 255},
		"blue": {B: 255, A: 255}, "yellow": {R: 255, G: 255, A: 255},
		"gray": {R: 128, G: 128, B: 128, A: 255}, "grey": {R: 128, G: 128, B: 128, A: 255},
		"orange": {R: 255, G: 165, A: 255}, "transparent": {},
	}
	if c, ok := names[s]; ok {
		return c, nil
	}
	if strings.HasPrefix(s, "#") {
		h := s[1:]
		if len(h) == 3 || len(h) == 4 {
			var a [4]uint8
			for i, ch := range h {
				n, err := strconv.ParseUint(string(ch), 16, 8)
				if err != nil { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
				a[i] = uint8(n * 17)
			}
			if len(h) == 3 { a[3] = 255 }
			return color.RGBA{R:a[0], G:a[1], B:a[2], A:a[3]}, nil
		}
		if len(h) == 6 || len(h) == 8 {
			n, err := strconv.ParseUint(h, 16, 32)
			if err != nil { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
			if len(h) == 6 { return color.RGBA{R:uint8(n>>16), G:uint8(n>>8), B:uint8(n), A:255}, nil }
			return color.RGBA{R:uint8(n>>24), G:uint8(n>>16), B:uint8(n>>8), A:uint8(n)}, nil
		}
	}
	if strings.HasPrefix(s, "rgb(") || strings.HasPrefix(s, "rgba(") {
		isRGBA := strings.HasPrefix(s, "rgba(")
		i := strings.IndexByte(s, '(')
		if !strings.HasSuffix(s, ")") { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
		p := strings.Split(s[i+1:len(s)-1], ",")
		if (!isRGBA && len(p) != 3) || (isRGBA && len(p) != 4) {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
		var a [4]uint8
		for j := 0; j < 3; j++ {
			v := strings.TrimSpace(p[j])
			isPercent := strings.HasSuffix(v, "%")
			if isPercent { v = strings.TrimSpace(strings.TrimSuffix(v, "%")) }
			n, err := strconv.ParseFloat(v, 64)
			if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
				return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
			}
			if isPercent {
				if n < 0 || n > 100 { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
				n = n * 255 / 100
			} else if n < 0 || n > 255 {
				return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
			}
			a[j] = uint8(math.Round(n))
		}
		a[3] = 255
		if isRGBA {
			v := strings.TrimSpace(p[3])
			isPercent := strings.HasSuffix(v, "%")
			if isPercent { v = strings.TrimSpace(strings.TrimSuffix(v, "%")) }
			n, err := strconv.ParseFloat(v, 64)
			if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
				return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
			}
			if isPercent {
				if n > 100 { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
				n = n * 255 / 100
			} else if n > 1 {
				return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
			} else {
				n *= 255
			}
			a[3] = uint8(math.Round(n))
		}
		return color.RGBA{R:a[0], G:a[1], B:a[2], A:a[3]}, nil
	}
	return color.RGBA{}, fmt.Errorf("unsupported CSS color %q", s)
}
