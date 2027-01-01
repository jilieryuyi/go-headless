package goheadless

import (
 "bytes"
 "errors"
 "fmt"
 "image"
 "image/color"
 "image/draw"
	"image/gif"
	"image/jpeg"
 "image/png"
 "math"
	"math/big"
 "strconv"
 "regexp"
 "strings"
)

const maxDecodedImagePixels = 64 * 1024 * 1024

// DecodeRasterImage decodes a PNG, JPEG, or GIF image after checking its
// declared dimensions against the raster backend's pixel budget. GIF currently
// yields its first frame; animation timing and compositing are handled later.
func DecodeRasterImage(data []byte) (image.Image, error) {
	if len(data) == 0 { return nil, errors.New("goheadless: image data is empty") }
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil { return nil, fmt.Errorf("goheadless: decode image header: %w", err) }
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width) > maxDecodedImagePixels/int64(config.Height) {
		return nil, errors.New("goheadless: decoded image exceeds pixel budget")
	}
	switch format {
	case "png", "jpeg", "gif":
	default:
		return nil, fmt.Errorf("goheadless: unsupported image format %q", format)
	}
	var decoded image.Image
	switch format {
	case "png":
		decoded, err = png.Decode(bytes.NewReader(data))
	case "jpeg":
		decoded, err = jpeg.Decode(bytes.NewReader(data))
	case "gif":
		// Decode only the first frame instead of materializing every animation
		// frame; animated playback will have its own bounded frame scheduler.
		decoded, err = gif.Decode(bytes.NewReader(data))
	}
	if err != nil { return nil, fmt.Errorf("goheadless: decode %s image: %w", format, err) }
	if decoded == nil { return nil, errors.New("goheadless: image decoder returned no pixels") }
	bounds := decoded.Bounds()
	if bounds.Empty() || int64(bounds.Dx()) > maxDecodedImagePixels/int64(bounds.Dy()) {
		return nil, errors.New("goheadless: decoded image exceeds pixel budget")
	}
	return decoded, nil
}

// TextRasterizer supplies a coverage mask for one measured text fragment.
// A fragment may contain multiple source clusters; the rasterizer must apply the
// same font selection and shaping behavior as the TextShaper used to build it.
// Mask bounds are relative to the fragment origin at its baseline (Y grows down).
// A nil mask represents text with no visible glyph coverage, such as whitespace.
type TextRasterizer interface {
 RasterizeText(text string, style TextStyle) (*image.Alpha, error)
}

// ShapedTextRasterizer optionally consumes the exact clusters produced by
// layout, preserving glyph selection and positioning adjustments through paint.
type ShapedTextRasterizer interface {
 RasterizeShapedText(text string, style TextStyle, shaped ShapedText) (*image.Alpha, error)
}

// RasterizeDisplayList paints background and supported border-style commands into an RGBA image.
// Text is rejected unless a rasterizer is supplied through the alternate API.
func RasterizeDisplayList(list *DisplayList) (*image.RGBA, error) {
 return RasterizeDisplayListWithText(list, nil)
}

// RasterizeDisplayListWithText also paints text using caller-supplied glyph masks.
func RasterizeDisplayListWithText(list *DisplayList, rasterizer TextRasterizer) (*image.RGBA, error) {
 if list == nil { return nil, errors.New("goheadless: display list is nil") }
 w,h := list.Viewport.Width,list.Viewport.Height
 if w<=0 || h<=0 || math.IsNaN(w) || math.IsNaN(h) || math.IsInf(w,0) || math.IsInf(h,0) || w!=math.Trunc(w) || h!=math.Trunc(h) {
  return nil, errors.New("goheadless: raster viewport must have positive integer dimensions")
 }
 if h > 64*1024*1024 || w > (64*1024*1024)/h { return nil, errors.New("goheadless: raster viewport exceeds pixel budget") }
 canvas:=image.NewRGBA(image.Rect(0,0,int(w),int(h)))
 for i,c:=range list.Items {
  if c.Kind==PaintImage {
   if c.Image == nil { return nil, fmt.Errorf("goheadless: paint command %d has no image", i) }
   if err := rasterImage(canvas, c); err != nil { return nil, fmt.Errorf("goheadless: paint command %d: %w", i, err) }
   continue
  }
  if c.Kind==PaintText {
   if rasterizer==nil { return nil,fmt.Errorf("goheadless: paint command %d contains text; glyph rasterizer unavailable",i) }
   if err:=rasterText(canvas,c,rasterizer); err!=nil { return nil,fmt.Errorf("goheadless: paint command %d: %w",i,err) }
   continue
  }
  if c.Kind!=PaintBackground && c.Kind!=PaintBorder && c.Kind!=PaintBorderCorner { return nil,fmt.Errorf("goheadless: unsupported paint command %q",c.Kind) }
  if c.Kind==PaintBorder || c.Kind==PaintBorderCorner { if err:=validateRasterBorderStyle(c.BorderStyle); err!=nil { return nil,fmt.Errorf("goheadless: paint command %d: %w",i,err) } }
  if c.Kind==PaintBorderCorner {
   if err:=validateRasterBorderCornerRect(c.Rect); err!=nil { return nil,fmt.Errorf("goheadless: paint command %d: %w",i,err) }
   if err:=validateRasterBorderCornerClipRect(c.ClipRect); err!=nil { return nil,fmt.Errorf("goheadless: paint command %d: %w",i,err) }
   // The all-zero rectangle is the no-clip sentinel. A non-sentinel
   // zero-area clip must suppress the command instead of relying on the
   // generic rectangle intersection helper, which may preserve its input.
   if c.ClipRect != (Rect{}) && (c.ClipRect.Width == 0 || c.ClipRect.Height == 0) {
    continue
   }
  }
  col,err:=parseRasterColor(c.Color); if err!=nil { return nil,fmt.Errorf("goheadless: paint command %d: %w",i,err) }
  paintRect := c.Rect
  if c.Kind == PaintBorderCorner {
   // An all-zero rectangle is the no-clip sentinel. Any other supplied
   // rectangle is an active clip, including zero-area clips (which paint
   // nothing after intersection).
   if c.ClipRect != (Rect{}) {
    paintRect = intersectPaintClip(paintRect, c.ClipRect)
   }
  } else if c.ClipRect.Width > 0 && c.ClipRect.Height > 0 {
   // Dashed and dotted borders evaluate clipping at subpixel sample
   // positions inside rasterBorder. Keep their original strip bounds here
   // so a narrow fractional clip cannot truncate the pattern's sampling
   // domain before phase and coverage are evaluated.
   style := strings.ToLower(strings.TrimSpace(c.BorderStyle))
   if c.Kind != PaintBorder || (style != "dashed" && style != "dotted") {
    paintRect = intersectPaintClip(paintRect, c.ClipRect)
   }
  }
  rect,ok:=rasterRect(paintRect,canvas.Bounds())
  if ok && col.A>0 {
   if c.Kind==PaintBorderCorner {
    if err:=rasterBorderCorner(canvas,c,rect,col); err!=nil { return nil,fmt.Errorf("goheadless: paint command %d: %w",i,err) }
   } else if c.Kind==PaintBorder {
    if err:=rasterBorder(canvas,c,rect,col); err!=nil { return nil,fmt.Errorf("goheadless: paint command %d: %w",i,err) }
   } else {
    draw.Draw(canvas,rect,&image.Uniform{C:premultipliedRasterColor(col)},image.Point{},draw.Over)
   }
  }
 }
 return canvas,nil
}



// validateRasterBorderCornerRect ensures the source paint geometry is finite
// and ordered before clipping or integer raster bounds can hide malformed data.
func validateRasterBorderCornerRect(rect Rect) error {
 for _, value := range []float64{rect.X, rect.Y, rect.Width, rect.Height} {
  if math.IsNaN(value) || math.IsInf(value, 0) {
   return errors.New("border corner paint rectangle contains a non-finite value")
  }
 }
 if rect.Width < 0 || rect.Height < 0 {
  return errors.New("border corner paint rectangle has a negative dimension")
 }
 if math.IsNaN(rect.X+rect.Width) || math.IsInf(rect.X+rect.Width, 0) ||
  math.IsNaN(rect.Y+rect.Height) || math.IsInf(rect.Y+rect.Height, 0) {
  return errors.New("border corner paint rectangle has a non-finite edge")
 }
 return nil
}


// validateRasterBorderCornerClipRect validates an optional clip rectangle.
// The all-zero rectangle means no clip; any supplied geometry must be finite,
// non-negative, and have finite right and bottom edges.
func validateRasterBorderCornerClipRect(rect Rect) error {
 if rect == (Rect{}) {
  return nil
 }
 for _, value := range []float64{rect.X, rect.Y, rect.Width, rect.Height} {
  if math.IsNaN(value) || math.IsInf(value, 0) {
   return errors.New("border corner clip rectangle contains a non-finite value")
  }
 }
 if rect.Width < 0 || rect.Height < 0 {
  return errors.New("border corner clip rectangle has a negative dimension")
 }
 if math.IsNaN(rect.X+rect.Width) || math.IsInf(rect.X+rect.Width, 0) ||
  math.IsNaN(rect.Y+rect.Height) || math.IsInf(rect.Y+rect.Height, 0) {
  return errors.New("border corner clip rectangle has a non-finite edge")
 }
 return nil
}

func rasterBorderCorner(dst *image.RGBA, command PaintCommand, bounds image.Rectangle, col color.RGBA) error {
	if strings.ToLower(strings.TrimSpace(command.BorderStyle)) != "solid" {
		return errors.New("border corner rasterization currently requires solid style")
	}
	if err := validateRasterBorderCornerRect(command.Rect); err != nil {
		return err
	}
	if err := validateRasterBorderCornerClipRect(command.ClipRect); err != nil {
		return err
	}
	clipActive := command.ClipRect != (Rect{})
	// A valid zero-area clip paints nothing.
	if clipActive && (command.ClipRect.Width == 0 || command.ClipRect.Height == 0) {
		return nil
	}
	paintRight := command.Rect.X + command.Rect.Width
	paintBottom := command.Rect.Y + command.Rect.Height
	a, b, c := command.BorderTriangle[0], command.BorderTriangle[1], command.BorderTriangle[2]
	for _, point := range [3]PaintPoint{a, b, c} {
		if math.IsNaN(point.X) || math.IsInf(point.X, 0) ||
			math.IsNaN(point.Y) || math.IsInf(point.Y, 0) {
			return errors.New("border corner triangle contains a non-finite coordinate")
		}
	}
	for _, point := range [3]PaintPoint{a, b, c} {
		if point.X < command.Rect.X || point.X > paintRight ||
			point.Y < command.Rect.Y || point.Y > paintBottom {
			return errors.New("border corner triangle vertex lies outside its paint rectangle")
		}
	}
	// Resolve winding from the fast determinant in the common case. A zero
	// or non-finite result is ambiguous at subnormal/extreme scales, so use
	// the exact predicate over the represented float64 coordinates.
	areaSign := rasterTriangleEdge(a, b, c.X, c.Y)
	if areaSign == 0 || math.IsNaN(areaSign) || math.IsInf(areaSign, 0) {
		areaSign = float64(rasterTriangleExactEdgeSign(a, b, c.X, c.Y))
	}
	if areaSign == 0 {
		return nil
	}
	// Normalize winding so every triangle uses the same half-open edge rule.
	// Shared edges are then owned by exactly one adjoining triangle, avoiding
	// double alpha compositing where a pixel center lies on the diagonal.
	if areaSign < 0 {
		b, c = c, b
	}
	sourceColor := premultipliedRasterColor(col)
	fractional := a.X != math.Trunc(a.X) || a.Y != math.Trunc(a.Y) ||
		b.X != math.Trunc(b.X) || b.Y != math.Trunc(b.Y) ||
		c.X != math.Trunc(c.X) || c.Y != math.Trunc(c.Y)
	// Integer-aligned vertices can still produce fractional viewport-edge
	// coverage when the viewport cuts through the triangle. In that case,
	// pixel-center sampling alone can classify a pixel center on the diagonal
	// as outside and discard the pixel's otherwise covered area.
	viewport := dst.Bounds()
	viewportClipped := false
	for _, point := range [3]PaintPoint{a, b, c} {
		if point.X < float64(viewport.Min.X) || point.X > float64(viewport.Max.X) ||
			point.Y < float64(viewport.Min.Y) || point.Y > float64(viewport.Max.Y) {
			viewportClipped = true
			break
		}
	}
	fractional = fractional || viewportClipped
	if clipActive {
		clip := command.ClipRect
		fractional = fractional || clip.X != math.Trunc(clip.X) ||
			clip.Y != math.Trunc(clip.Y) ||
			clip.Width != math.Trunc(clip.Width) ||
			clip.Height != math.Trunc(clip.Height)
	}
	const samplesPerAxis = 4
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			coverage := 0
			if clipActive || viewportClipped {
				// Route every clipped pixel through geometric intersection.
				// The sample-based fast paths can otherwise miss clip bounds
				// when an integer-aligned triangle and clip appear non-fractional.
				area := rasterTrianglePixelIntersectionArea(a, b, c, x, y, command.ClipRect, clipActive)
				coverage = int(math.Round(area * float64(samplesPerAxis*samplesPerAxis)))
			} else if fractional {
				for sy := 0; sy < samplesPerAxis; sy++ {
					for sx := 0; sx < samplesPerAxis; sx++ {
						px := float64(x) + (float64(sx)+0.5)/samplesPerAxis
						py := float64(y) + (float64(sy)+0.5)/samplesPerAxis
						insideClip := !clipActive ||
							(px >= command.ClipRect.X && px < command.ClipRect.X+command.ClipRect.Width &&
								py >= command.ClipRect.Y && py < command.ClipRect.Y+command.ClipRect.Height)
						if insideClip && rasterTriangleContainsTopLeft(a, b, c, px, py) {
							coverage++
						}
					}
				}
			} else {
				// Integer-aligned triangles use pixel-center coverage, but the
				// clip still applies to that sample. Without this check an
				// integer clip is silently ignored on the non-fractional path.
				px, py := float64(x)+0.5, float64(y)+0.5
				insideClip := !clipActive ||
					(px >= command.ClipRect.X && px < command.ClipRect.X+command.ClipRect.Width &&
						py >= command.ClipRect.Y && py < command.ClipRect.Y+command.ClipRect.Height)
				if insideClip && rasterTriangleContainsTopLeft(a, b, c, px, py) {
					coverage = samplesPerAxis * samplesPerAxis
				}
			}
			if coverage == 0 {
				continue
			}
			covered := scalePremultipliedRasterColor(sourceColor, coverage, samplesPerAxis*samplesPerAxis)
			draw.Draw(dst, image.Rect(x, y, x+1, y+1), &image.Uniform{C: covered}, image.Point{}, draw.Over)
		}
	}
	return nil
}


 // rasterTrianglePixelIntersectionArea computes exact geometric coverage for
 // viewport-clipped triangles. Supersample centers can all land on a diagonal
 // (for example y=x), incorrectly assigning an entire pixel to one side.
func rasterTrianglePixelIntersectionArea(a, b, c PaintPoint, x, y int, clip Rect, clipActive bool) float64 {
	// Reject exactly degenerate input triangles before clipping. The fast edge
	// evaluator can underflow to zero at tiny scales or become non-finite at
	// extreme scales, so resolve only those ambiguous cases with the exact
	// predicate over the represented float64 coordinates.
	areaSign := rasterTriangleEdge(a, b, c.X, c.Y)
	if areaSign == 0 || math.IsNaN(areaSign) || math.IsInf(areaSign, 0) {
		if rasterTriangleExactEdgeSign(a, b, c.X, c.Y) == 0 {
			return 0
		}
	}
	// Perform clipping in a coordinate frame local to the first vertex.
	// Keeping the geometry near zero is essential for thin slivers at large
	// absolute coordinates: interpolating an unconstrained coordinate around
	// 1e9 quantizes it to the absolute-coordinate ULP before area is measured.
	// Translate clip and pixel planes by the same baseOrigin, and form translated
	// far clip edges as (near-baseOrigin)+extent to avoid losing the extent when
	// adding it to a large absolute coordinate.
	baseOrigin := a
	localize := func(point PaintPoint) (PaintPoint, bool) {
		translated := PaintPoint{X: point.X - baseOrigin.X, Y: point.Y - baseOrigin.Y}
		return translated, !math.IsNaN(translated.X) && !math.IsInf(translated.X, 0) &&
			!math.IsNaN(translated.Y) && !math.IsInf(translated.Y, 0)
	}
	la, oka := localize(a)
	lb, okb := localize(b)
	lc, okc := localize(c)
	localX, localY := float64(x)-baseOrigin.X, float64(y)-baseOrigin.Y
	if !oka || !okb || !okc || math.IsInf(localX, 0) || math.IsInf(localY, 0) {
		// Preserve the overflow-safe absolute-coordinate path for geometries
		// whose finite endpoints cannot be represented in one local frame.
		la, lb, lc = a, b, c
		localX, localY = float64(x), float64(y)
		baseOrigin = PaintPoint{}
	}
	polygon := []PaintPoint{la, lb, lc}
	left, top := localX, localY
	right, bottom := left+1, top+1
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: left, keepGreater: true},
		{axis: 0, boundary: right, keepGreater: false},
		{axis: 1, boundary: top, keepGreater: true},
		{axis: 1, boundary: bottom, keepGreater: false},
	}
	if clipActive {
		clipLeft, clipTop := clip.X-baseOrigin.X, clip.Y-baseOrigin.Y
		planes = append(planes,
			rasterExactClipPlane{axis: 0, boundary: clipLeft, keepGreater: true},
			rasterExactClipPlane{axis: 0, boundary: clipLeft + clip.Width, keepGreater: false},
			rasterExactClipPlane{axis: 1, boundary: clipTop, keepGreater: true},
			rasterExactClipPlane{axis: 1, boundary: clipTop + clip.Height, keepGreater: false},
		)
	}
	for _, plane := range planes {
		polygon = clipRasterPolygonAxis(polygon, plane.axis, plane.boundary, plane.keepGreater)
	}
	if len(polygon) < 3 {
		return rasterExactClippedPolygonArea([]PaintPoint{la, lb, lc}, planes)
	}
	// Translate vertices to a local origin before applying the shoelace
	// formula. This avoids catastrophic cancellation when viewport coordinates
	// are large but the clipped polygon itself is only a few pixels wide.
	origin := polygon[0]
	area, compensation := 0.0, 0.0
	for i, point := range polygon {
		next := polygon[(i+1)%len(polygon)]
		px, py := point.X-origin.X, point.Y-origin.Y
		nx, ny := next.X-origin.X, next.Y-origin.Y
		// FMA rounds each cross-product difference once; compensated
		// accumulation then limits error when positive and negative edge
		// contributions nearly cancel for thin clipped polygons.
		term := math.FMA(px, ny, -(nx * py))
		adjusted := term - compensation
		sum := area + adjusted
		compensation = (sum - area) - adjusted
		area = sum
	}
	if math.IsNaN(area) || math.IsInf(area, 0) || area == 0 {
		return rasterExactClippedPolygonArea([]PaintPoint{la, lb, lc}, planes)
	}
	return math.Min(1, math.Abs(area)*0.5)
}


type rasterExactClipPlane struct {
	axis        int
	boundary    float64
	keepGreater bool
}

// rasterExactClippedPolygonArea is the precision fallback for intersections
// whose exact rational vertices cannot all be represented as float64. It clips
// the original localized triangle against the same represented float64 planes,
// but retains rational intersection coordinates through the shoelace sum.
func rasterExactClippedPolygonArea(points []PaintPoint, planes []rasterExactClipPlane) float64 {
	type exactPoint struct {
		x, y *big.Rat
	}
	newPoint := func(x, y *big.Rat) exactPoint {
		return exactPoint{x: new(big.Rat).Set(x), y: new(big.Rat).Set(y)}
	}
	toRat := func(value float64) *big.Rat {
		return new(big.Rat).SetFloat64(value)
	}
	polygon := make([]exactPoint, len(points))
	for i, point := range points {
		if math.IsNaN(point.X) || math.IsInf(point.X, 0) ||
			math.IsNaN(point.Y) || math.IsInf(point.Y, 0) {
			return 0
		}
		polygon[i] = exactPoint{x: toRat(point.X), y: toRat(point.Y)}
	}
	for _, plane := range planes {
		if (plane.axis != 0 && plane.axis != 1) || math.IsNaN(plane.boundary) || math.IsInf(plane.boundary, 0) {
			return 0
		}
		boundary := toRat(plane.boundary)
		coordinate := func(point exactPoint) *big.Rat {
			if plane.axis == 0 {
				return point.x
			}
			return point.y
		}
		inside := func(point exactPoint) bool {
			cmp := coordinate(point).Cmp(boundary)
			if plane.keepGreater {
				return cmp >= 0
			}
			return cmp <= 0
		}
		intersection := func(from, to exactPoint) exactPoint {
			var numerator, denominator, parameter big.Rat
			numerator.Sub(boundary, coordinate(from))
			denominator.Sub(coordinate(to), coordinate(from))
			if denominator.Sign() == 0 {
				return newPoint(from.x, from.y)
			}
			parameter.Quo(&numerator, &denominator)
			result := exactPoint{x: new(big.Rat), y: new(big.Rat)}
			if plane.axis == 0 {
				result.x.Set(boundary)
				var delta big.Rat
				delta.Sub(to.y, from.y)
				result.y.Mul(&delta, &parameter)
				result.y.Add(result.y, from.y)
			} else {
				result.y.Set(boundary)
				var delta big.Rat
				delta.Sub(to.x, from.x)
				result.x.Mul(&delta, &parameter)
				result.x.Add(result.x, from.x)
			}
			return result
		}
		equal := func(a, b exactPoint) bool {
			return a.x.Cmp(b.x) == 0 && a.y.Cmp(b.y) == 0
		}
		appendUnique := func(result []exactPoint, point exactPoint) []exactPoint {
			if len(result) > 0 && equal(result[len(result)-1], point) {
				return result
			}
			return append(result, newPoint(point.x, point.y))
		}
		if len(polygon) == 0 {
			return 0
		}
		result := make([]exactPoint, 0, len(polygon)+1)
		previous := polygon[len(polygon)-1]
		previousInside := inside(previous)
		for _, current := range polygon {
			currentInside := inside(current)
			if currentInside {
				if !previousInside {
					result = appendUnique(result, intersection(previous, current))
				}
				result = appendUnique(result, current)
			} else if previousInside {
				result = appendUnique(result, intersection(previous, current))
			}
			previous, previousInside = current, currentInside
		}
		if len(result) > 1 && equal(result[0], result[len(result)-1]) {
			result = result[:len(result)-1]
		}
		polygon = result
	}
	if len(polygon) < 3 {
		return 0
	}
	var twiceArea big.Rat
	// Translate the exact polygon to its first vertex before the shoelace
	// accumulation. The translation preserves area exactly while avoiding
	// large common coordinate components in every rational product.
	origin := polygon[0]
	for i, point := range polygon {
		next := polygon[(i+1)%len(polygon)]
		var px, py, nx, ny big.Rat
		px.Sub(point.x, origin.x)
		py.Sub(point.y, origin.y)
		nx.Sub(next.x, origin.x)
		ny.Sub(next.y, origin.y)
		var positive, negative, term big.Rat
		positive.Mul(&px, &ny)
		negative.Mul(&nx, &py)
		term.Sub(&positive, &negative)
		twiceArea.Add(&twiceArea, &term)
	}
	twiceArea.Abs(&twiceArea)
	twiceArea.Quo(&twiceArea, big.NewRat(2, 1))
	area, _ := twiceArea.Float64()
	if math.IsNaN(area) {
		return 0
	}
	// The helper reports normalized coverage capped at one. A finite exact
	// rational area can overflow float64 during conversion; that is saturated
	// coverage, not an invalid or zero-area polygon.
	if math.IsInf(area, 1) {
		return 1
	}
	if math.IsInf(area, -1) {
		return 0
	}
	return math.Min(1, area)
}

func clipRasterPolygonAxis(polygon []PaintPoint, axis int, boundary float64, keepGreater bool) []PaintPoint {
	if len(polygon) == 0 || (axis != 0 && axis != 1) ||
		math.IsNaN(boundary) || math.IsInf(boundary, 0) {
		return nil
	}
	// Clipping assumes an ordered polygon in finite Cartesian space. A
	// non-finite vertex can poison crossing interpolation or silently turn
	// into a false inside/outside decision, so reject the whole polygon
	// rather than returning a partial, potentially misleading shape.
	for _, point := range polygon {
		if math.IsNaN(point.X) || math.IsInf(point.X, 0) ||
			math.IsNaN(point.Y) || math.IsInf(point.Y, 0) {
			return nil
		}
	}
	coordinate := func(point PaintPoint) float64 {
		if axis == 0 {
			return point.X
		}
		return point.Y
	}
	inside := func(point PaintPoint) bool {
		value := coordinate(point)
		if keepGreater {
			return value >= boundary
		}
		return value <= boundary
	}
	intersection := func(from, to PaintPoint) PaintPoint {
		fromValue, toValue := coordinate(from), coordinate(to)
		// Compute the crossing and the unconstrained coordinate from the
		// exact rational values represented by the input float64s. A rounded
		// parameter followed by FMA can still lose several low bits when a
		// very small cap is formed by subtracting nearby large-coordinate
		// inputs (or by clipping an already-clipped edge).
		var f, t, plane big.Rat
		f.SetFloat64(fromValue)
		t.SetFloat64(toValue)
		plane.SetFloat64(boundary)
		var numerator, denominator, parameter big.Rat
		numerator.Sub(&plane, &f)
		denominator.Sub(&t, &f)
		parameter.Quo(&numerator, &denominator)
		other := func(fromValue, toValue float64) float64 {
			var a, b, delta, interpolated big.Rat
			a.SetFloat64(fromValue)
			b.SetFloat64(toValue)
			delta.Sub(&b, &a)
			interpolated.Mul(&delta, &parameter)
			interpolated.Add(&interpolated, &a)
			value, _ := interpolated.Float64()
			// A convex interpolation must remain within its endpoint interval.
			minimum, maximum := math.Min(fromValue, toValue), math.Max(fromValue, toValue)
			if value < minimum {
				return minimum
			}
			if value > maximum {
				return maximum
			}
			return value
		}
		if axis == 0 {
			return PaintPoint{X: boundary, Y: other(from.Y, to.Y)}
		}
		return PaintPoint{X: other(from.X, to.X), Y: boundary}
	}
	result := make([]PaintPoint, 0, len(polygon)+1)
	appendUnique := func(point PaintPoint) {
		if len(result) > 0 && result[len(result)-1] == point {
			return
		}
		result = append(result, point)
	}
	previous := polygon[len(polygon)-1]
	previousInside := inside(previous)
	for _, current := range polygon {
		currentInside := inside(current)
		if currentInside {
			if !previousInside {
				appendUnique(intersection(previous, current))
			}
			appendUnique(current)
		} else if previousInside {
			appendUnique(intersection(previous, current))
		}
		previous, previousInside = current, currentInside
	}
	// A vertex on the clipping plane can be emitted both as the first and
	// last output point. Keep the polygon open-ended to avoid a zero-length
	// closing edge in subsequent clipping passes.
	if len(result) > 1 && result[0] == result[len(result)-1] {
		result = result[:len(result)-1]
	}
	// Enforce this pass's half-plane invariant on every emitted point. In
	// particular, retain exact boundary coordinates instead of allowing a
	// rounded endpoint/intersection to sit one ULP beyond the clipping plane.
	for i := range result {
		value := coordinate(result[i])
		if keepGreater && value < boundary {
			if axis == 0 {
				result[i].X = boundary
			} else {
				result[i].Y = boundary
			}
		} else if !keepGreater && value > boundary {
			if axis == 0 {
				result[i].X = boundary
			} else {
				result[i].Y = boundary
			}
		}
	}
	return result
}

// scalePremultipliedRasterColor applies geometric coverage to an already
// premultiplied source color, preserving correct source-over compositing.
func scalePremultipliedRasterColor(source color.RGBA, numerator, denominator int) color.RGBA {
	scale := func(channel uint8) uint8 {
		return uint8((int(channel)*numerator + denominator/2) / denominator)
	}
	return color.RGBA{
		R: scale(source.R), G: scale(source.G), B: scale(source.B), A: scale(source.A),
	}
}

// rasterTriangleEdge returns the signed edge function for point p relative to
// directed edge a-b. Positive values are inside a counter-clockwise triangle.
func rasterTriangleEdge(a, b PaintPoint, px, py float64) float64 {
	// Evaluate a geometric edge in one canonical endpoint order. Reversing
	// the directed edge then negates the exact same result.
	reversed := a.X > b.X || (a.X == b.X && a.Y > b.Y)
	start, end := a, b
	if reversed {
		start, end = b, a
	}
	dx, dy := end.X-start.X, end.Y-start.Y
	qx, qy := px-start.X, py-start.Y
	leftProduct, rightProduct := dx*qy, dy*qx
	value := leftProduct - rightProduct

	// Near an edge, floating-point cancellation can turn an exact zero into
	// a small signed value (or overflow/underflow can erase the determinant).
	// Resolve only those ambiguous cases using the exact rational values of
	// the input float64 coordinates. This keeps top-left ownership stable at
	// ordinary and extreme scales without imposing big-number work on the
	// common, clearly-inside/clearly-outside path.
	needsExact := math.IsInf(dx, 0) || math.IsInf(dy, 0) ||
		math.IsInf(qx, 0) || math.IsInf(qy, 0) ||
		math.IsInf(leftProduct, 0) || math.IsInf(rightProduct, 0) ||
		math.IsInf(value, 0) || math.IsNaN(value) || value == 0
	if !needsExact {
		magnitude := math.Max(math.Abs(leftProduct), math.Abs(rightProduct))
		needsExact = magnitude > 0 && math.Abs(value) <= magnitude*(8*math.Nextafter(1, 2)-8)
	}
	if needsExact {
		value = rasterTriangleExactEdgeSign(start, end, px, py)
	}
	if reversed {
		return -value
	}
	return value
}

// rasterTriangleExactEdgeSign returns the exact determinant sign for the
// represented float64 coordinates. It is used only for numerically ambiguous
// edge tests, where preserving exact zero is essential to top-left ownership.
func rasterTriangleExactEdgeSign(a, b PaintPoint, px, py float64) float64 {
	var ax, ay, bx, by, x, y big.Rat
	if ax.SetFloat64(a.X) == nil || ay.SetFloat64(a.Y) == nil ||
		bx.SetFloat64(b.X) == nil || by.SetFloat64(b.Y) == nil ||
		x.SetFloat64(px) == nil || y.SetFloat64(py) == nil {
		return math.NaN()
	}
	var dx, dy, qx, qy, left, right, determinant big.Rat
	dx.Sub(&bx, &ax)
	dy.Sub(&by, &ay)
	qx.Sub(&x, &ax)
	qy.Sub(&y, &ay)
	left.Mul(&dx, &qy)
	right.Mul(&dy, &qx)
	determinant.Sub(&left, &right)
	switch determinant.Sign() {
	case -1:
		return -1
	case 1:
		return 1
	default:
		return 0
	}
}

func rasterTriangleContainsTopLeft(a, b, c PaintPoint, px, py float64) bool {
	// Check every coordinate explicitly before edge evaluation. Keep both
	// infinity signs explicit so malformed vertices cannot reach edge ownership.
	if math.IsNaN(a.X) || math.IsInf(a.X, 1) || math.IsInf(a.X, -1) ||
		math.IsNaN(a.Y) || math.IsInf(a.Y, 1) || math.IsInf(a.Y, -1) ||
		math.IsNaN(b.X) || math.IsInf(b.X, 1) || math.IsInf(b.X, -1) ||
		math.IsNaN(b.Y) || math.IsInf(b.Y, 1) || math.IsInf(b.Y, -1) ||
		math.IsNaN(c.X) || math.IsInf(c.X, 1) || math.IsInf(c.X, -1) ||
		math.IsNaN(c.Y) || math.IsInf(c.Y, 1) || math.IsInf(c.Y, -1) ||
		math.IsNaN(px) || math.IsInf(px, 1) || math.IsInf(px, -1) ||
		math.IsNaN(py) || math.IsInf(py, 1) || math.IsInf(py, -1) {
		return false
	}
	for _, edge := range [][2]PaintPoint{{a, b}, {b, c}, {c, a}} {
		start, end := edge[0], edge[1]
		value := rasterTriangleEdge(start, end, px, py)
		if value > 0 {
			continue
		}
		if value < 0 {
			return false
		}
		dx, dy := end.X-start.X, end.Y-start.Y
		if !(dy < 0 || (dy == 0 && dx > 0)) {
			return false
		}
	}
	return true
}

func premultipliedRasterColor(col color.RGBA) color.RGBA {
 return color.RGBA{
  R:uint8((uint16(col.R)*uint16(col.A)+127)/255),
  G:uint8((uint16(col.G)*uint16(col.A)+127)/255),
  B:uint8((uint16(col.B)*uint16(col.A)+127)/255),
  A:col.A,
 }
}

// validateRasterBorderStyle rejects unsupported styles before clipping or color
// transparency can skip the rasterBorder call.
func validateRasterBorderStyle(value string) error {
	style := strings.ToLower(strings.TrimSpace(value))
	if style == "" {
		style = "solid"
	}
	switch style {
	case "solid", "dashed", "dotted", "double", "groove", "ridge", "inset", "outset":
		return nil
	default:
		return fmt.Errorf("unsupported border style %q", value)
	}
}

// rasterBorder paints solid, dashed, dotted, double, and CSS bevel-style borders.
func rasterBorder(dst *image.RGBA, command PaintCommand, bounds image.Rectangle, col color.RGBA) error {
	style := strings.ToLower(strings.TrimSpace(command.BorderStyle))
	if style == "" {
		style = "solid"
	}
	if err := validateRasterBorderStyle(style); err != nil {
		return err
	}
	if style == "solid" {
		fractional := command.Rect.X != math.Trunc(command.Rect.X) ||
			command.Rect.Y != math.Trunc(command.Rect.Y) ||
			command.Rect.Width != math.Trunc(command.Rect.Width) ||
			command.Rect.Height != math.Trunc(command.Rect.Height)
		clipActive := command.ClipRect != (Rect{})
		if clipActive {
			clip := command.ClipRect
			fractional = fractional || clip.X != math.Trunc(clip.X) ||
				clip.Y != math.Trunc(clip.Y) ||
				clip.Width != math.Trunc(clip.Width) ||
				clip.Height != math.Trunc(clip.Height)
		}
		if !fractional {
			draw.Draw(dst, bounds, &image.Uniform{C: premultipliedRasterColor(col)}, image.Point{}, draw.Over)
			return nil
		}
		const samplesPerAxis = 4
		source := premultipliedRasterColor(col)
		right, bottom := command.Rect.X+command.Rect.Width, command.Rect.Y+command.Rect.Height
		clipRight, clipBottom := command.ClipRect.X+command.ClipRect.Width, command.ClipRect.Y+command.ClipRect.Height
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				coverage := 0
				for sy := 0; sy < samplesPerAxis; sy++ {
					for sx := 0; sx < samplesPerAxis; sx++ {
						px := float64(x) + (float64(sx)+0.5)/samplesPerAxis
						py := float64(y) + (float64(sy)+0.5)/samplesPerAxis
						inside := px >= command.Rect.X && px < right && py >= command.Rect.Y && py < bottom
						if clipActive {
							inside = inside && px >= command.ClipRect.X && px < clipRight &&
								py >= command.ClipRect.Y && py < clipBottom
						}
						if inside { coverage++ }
					}
				}
				if coverage > 0 {
					covered := scalePremultipliedRasterColor(source, coverage, samplesPerAxis*samplesPerAxis)
					draw.Draw(dst, image.Rect(x, y, x+1, y+1), &image.Uniform{C: covered}, image.Point{}, draw.Over)
				}
			}
		}
		return nil
	}

	side := strings.ToLower(strings.TrimSpace(command.BorderSide))
	horizontal := side == "top" || side == "bottom"
	if !horizontal && side != "left" && side != "right" {
		return errors.New("non-solid borders require a valid border side")
	}
	// Border thickness is measured perpendicular to the edge. Using the
	// shorter rectangle dimension incorrectly shrinks thick borders whose
	// visible edge segment is shorter than the border itself.
	thickness := command.Rect.Width
	if horizontal {
		thickness = command.Rect.Height
	}
	if thickness <= 0 || math.IsNaN(thickness) || math.IsInf(thickness, 0) {
		return nil
	}
	axisStart, crossStart := command.Rect.X, command.Rect.Y
	if !horizontal {
		axisStart, crossStart = command.Rect.Y, command.Rect.X
	}

	// Fractional double/bevel strips classify each subpixel before blending.
	// Aggregate the mutually exclusive shade samples into one premultiplied
	// pixel so the two bevel halves never source-over composite on each other.
	fractionalStyle := command.Rect.X != math.Trunc(command.Rect.X) ||
		command.Rect.Y != math.Trunc(command.Rect.Y) ||
		command.Rect.Width != math.Trunc(command.Rect.Width) ||
		command.Rect.Height != math.Trunc(command.Rect.Height)
	clipActive := command.ClipRect != (Rect{})
	if clipActive {
		clip := command.ClipRect
		fractionalStyle = fractionalStyle || clip.X != math.Trunc(clip.X) ||
			clip.Y != math.Trunc(clip.Y) || clip.Width != math.Trunc(clip.Width) ||
			clip.Height != math.Trunc(clip.Height)
	}
	if fractionalStyle && (style == "double" || style == "groove" || style == "ridge" || style == "inset" || style == "outset") {
		const samplesPerAxis = 4
		const sampleTotal = samplesPerAxis * samplesPerAxis
		right, bottom := command.Rect.X+command.Rect.Width, command.Rect.Y+command.Rect.Height
		clipRight, clipBottom := command.ClipRect.X+command.ClipRect.Width, command.ClipRect.Y+command.ClipRect.Height
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				var darkCount, lightCount int
				for sy := 0; sy < samplesPerAxis; sy++ {
					for sx := 0; sx < samplesPerAxis; sx++ {
						px := float64(x)+(float64(sx)+0.5)/samplesPerAxis
						py := float64(y)+(float64(sy)+0.5)/samplesPerAxis
						inside := px >= command.Rect.X && px < right && py >= command.Rect.Y && py < bottom
						if clipActive {
							inside = inside && px >= command.ClipRect.X && px < clipRight && py >= command.ClipRect.Y && py < clipBottom
						}
						if !inside { continue }
						cross := py-crossStart
						if !horizontal { cross = px-crossStart }
					if style == "double" {
						if thickness < 3 || cross < thickness/3 || cross >= 2*thickness/3 { darkCount++ }
						continue
					}
					topOrLeft := side == "top" || side == "left"
					outerDark := topOrLeft
					if style == "outset" || style == "ridge" { outerDark = !outerDark }
					dark := outerDark
					if style == "groove" || style == "ridge" {
						if cross >= thickness/2 { dark = !dark }
					}
					if dark { darkCount++ } else { lightCount++ }
				}
				}
				if darkCount+lightCount == 0 { continue }
				darkFactor, lightFactor := 0.65, 1.35
				if style == "double" { darkFactor, lightFactor = 1, 1 }
				darkColor := premultipliedRasterColor(shadeRasterBorderColor(col, darkFactor))
				lightColor := premultipliedRasterColor(shadeRasterBorderColor(col, lightFactor))
				if style == "double" { lightCount = 0 }
				combine := func(d, l uint8) uint8 {
					return uint8((int(d)*darkCount+int(l)*lightCount+sampleTotal/2)/sampleTotal)
				}
				covered := color.RGBA{R:combine(darkColor.R,lightColor.R),G:combine(darkColor.G,lightColor.G),B:combine(darkColor.B,lightColor.B),A:combine(darkColor.A,lightColor.A)}
				draw.Draw(dst,image.Rect(x,y,x+1,y+1),&image.Uniform{C:covered},image.Point{},draw.Over)
			}
		}
		return nil
	}

	if style == "double" {
		if thickness < 3 {
			draw.Draw(dst, bounds, &image.Uniform{C: premultipliedRasterColor(col)}, image.Point{}, draw.Over)
			return nil
		}
		source := image.NewUniform(premultipliedRasterColor(col))
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				cross := float64(y) + 0.5 - crossStart
				if !horizontal {
					cross = float64(x) + 0.5 - crossStart
				}
				if cross < thickness/3 || cross >= 2*thickness/3 {
					draw.Draw(dst, image.Rect(x, y, x+1, y+1), source, image.Point{}, draw.Over)
				}
			}
		}
		return nil
	}

	if style == "groove" || style == "ridge" || style == "inset" || style == "outset" {
		topOrLeft := side == "top" || side == "left"
		outerDark := topOrLeft
		if style == "outset" || style == "ridge" {
			outerDark = !outerDark
		}
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				cross := float64(y) + 0.5 - crossStart
				if !horizontal {
					cross = float64(x) + 0.5 - crossStart
				}
				dark := outerDark
				if style == "groove" || style == "ridge" {
					if cross >= thickness/2 {
						dark = !dark
					}
				}
				factor := 1.35
				if dark {
					factor = 0.65
				}
				shaded := premultipliedRasterColor(shadeRasterBorderColor(col, factor))
				draw.Draw(dst, image.Rect(x, y, x+1, y+1), &image.Uniform{C: shaded}, image.Point{}, draw.Over)
			}
		}
		return nil
	}

	period, mark := 5*thickness, 3*thickness
	if style == "dotted" {
		period, mark = 2*thickness, thickness
	}
	// Fractional dashed/dotted strips use the same 4×4 coverage grid as
	// solid borders. Keep the integer pixel-center path unchanged.
	fractional := command.Rect.X != math.Trunc(command.Rect.X) ||
		command.Rect.Y != math.Trunc(command.Rect.Y) ||
		command.Rect.Width != math.Trunc(command.Rect.Width) ||
		command.Rect.Height != math.Trunc(command.Rect.Height)
	clipActive = command.ClipRect != (Rect{})
	if clipActive {
		clip := command.ClipRect
		fractional = fractional || clip.X != math.Trunc(clip.X) ||
			clip.Y != math.Trunc(clip.Y) ||
			clip.Width != math.Trunc(clip.Width) ||
			clip.Height != math.Trunc(clip.Height)
	}
	sourceColor := premultipliedRasterColor(col)
	right, bottom := command.Rect.X+command.Rect.Width, command.Rect.Y+command.Rect.Height
	clipRight, clipBottom := command.ClipRect.X+command.ClipRect.Width, command.ClipRect.Y+command.ClipRect.Height
	const samplesPerAxis = 4
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			coverage := 0
			sampleCount := 1
			if fractional { sampleCount = samplesPerAxis }
			for sy := 0; sy < sampleCount; sy++ {
				for sx := 0; sx < sampleCount; sx++ {
					px, py := float64(x)+0.5, float64(y)+0.5
					if fractional {
						px = float64(x)+(float64(sx)+0.5)/samplesPerAxis
						py = float64(y)+(float64(sy)+0.5)/samplesPerAxis
					}
					inside := px >= command.Rect.X && px < right && py >= command.Rect.Y && py < bottom
					if clipActive {
						inside = inside && px >= command.ClipRect.X && px < clipRight &&
							py >= command.ClipRect.Y && py < clipBottom
					}
					if !inside { continue }
					axis, cross := px, py
					if !horizontal { axis, cross = py, px }
					cross -= crossStart
					phase := positiveModuloFloat(axis-axisStart, period)
					paint := phase < mark
					if style == "dotted" {
						// A dotted border is a sequence of circular dots, not
						// rectangular marks. Measure both axis and cross-axis
						// distance from the center of the current dot.
						radius := thickness / 2
						axisOffset := phase - radius
						crossOffset := cross - radius
						paint = axisOffset*axisOffset+crossOffset*crossOffset <= radius*radius
					}
				if paint { coverage++ }
				}
			}
			if coverage == 0 { continue }
			denominator := sampleCount*sampleCount
			covered := scalePremultipliedRasterColor(sourceColor, coverage, denominator)
			draw.Draw(dst, image.Rect(x, y, x+1, y+1), &image.Uniform{C: covered}, image.Point{}, draw.Over)
		}
	}
	return nil
}

// shadeRasterBorderColor adjusts RGB brightness while preserving the border's
// alpha channel. Premultiplication is applied by the caller after shading.
func shadeRasterBorderColor(col color.RGBA, factor float64) color.RGBA {
	shade := func(channel uint8) uint8 {
		value := math.Round(float64(channel) * factor)
		if value < 0 {
			value = 0
		}
		if value > 255 {
			value = 255
		}
		return uint8(value)
	}
	return color.RGBA{R: shade(col.R), G: shade(col.G), B: shade(col.B), A: col.A}
}

// EncodeJPEG rasterizes a display list and encodes an opaque JPEG at the default quality.
func EncodeJPEG(list *DisplayList) ([]byte, error) {
	return EncodeJPEGWithQuality(list, DefaultJPEGQuality)
}

// EncodeJPEGWithQuality rasterizes a display list and encodes an opaque JPEG.
// Transparent pixels are composited over white because JPEG has no alpha channel.
func EncodeJPEGWithQuality(list *DisplayList, quality int) ([]byte, error) {
	if quality < 1 || quality > 100 {
		return nil, errors.New("goheadless: JPEG quality must be between 1 and 100")
	}
	img, err := RasterizeDisplayList(list)
	if err != nil { return nil, err }
	opaque := image.NewRGBA(img.Bounds())
	draw.Draw(opaque, opaque.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(opaque, opaque.Bounds(), img, image.Point{}, draw.Over)
	return encodeRasterJPEG(opaque, quality)
}

// EncodeJPEGWithText rasterizes a display list with the supplied glyph backend
// and encodes it at the default JPEG quality.
func EncodeJPEGWithText(list *DisplayList, rasterizer TextRasterizer) ([]byte, error) {
	return EncodeJPEGWithTextAndQuality(list, rasterizer, DefaultJPEGQuality)
}

// EncodeJPEGWithTextAndQuality rasterizes text and encodes an opaque JPEG.
func EncodeJPEGWithTextAndQuality(list *DisplayList, rasterizer TextRasterizer, quality int) ([]byte, error) {
	if quality < 1 || quality > 100 {
		return nil, errors.New("goheadless: JPEG quality must be between 1 and 100")
	}
	img, err := RasterizeDisplayListWithText(list, rasterizer)
	if err != nil { return nil, err }
	opaque := image.NewRGBA(img.Bounds())
	draw.Draw(opaque, opaque.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(opaque, opaque.Bounds(), img, image.Point{}, draw.Over)
	return encodeRasterJPEG(opaque, quality)
}

func encodeRasterJPEG(img image.Image, quality int) ([]byte, error) {
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, fmt.Errorf("goheadless: encode JPEG: %w", err)
	}
	return b.Bytes(), nil
}

// ScreenshotJPEG returns a JPEG screenshot using the page's configured quality.
func (p *Page) ScreenshotJPEG() ([]byte, error) {
	if p == nil { return nil, errors.New("goheadless: page is not initialized") }
	if p.renderConfig.TextShaper != nil || p.renderConfig.TextRasterizer != nil {
		if p.renderConfig.TextShaper == nil || p.renderConfig.TextRasterizer == nil { return nil, errors.New("goheadless: screenshot text renderer is incomplete") }
		return p.ScreenshotJPEGWithText(p.renderConfig.TextShaper, p.renderConfig.TextRasterizer)
	}
	list, err := p.DisplayList()
	if err != nil { return nil, err }
	quality := p.renderConfig.JPEGQuality
	if quality == 0 { quality = DefaultJPEGQuality }
	return EncodeJPEGWithQuality(list, quality)
}

// ScreenshotJPEGWithText builds a shaped display list and renders it to JPEG.
func (p *Page) ScreenshotJPEGWithText(shaper TextShaper, rasterizer TextRasterizer) ([]byte, error) {
	if shaper == nil || rasterizer == nil { return nil, errors.New("goheadless: text shaper and rasterizer are required") }
	list, err := p.DisplayListWithTextShaper(shaper)
	if err != nil { return nil, err }
	quality := p.renderConfig.JPEGQuality
	if quality == 0 { quality = DefaultJPEGQuality }
	return EncodeJPEGWithTextAndQuality(list, rasterizer, quality)
}

// Screenshot encodes the current page using its configured output format.
// PNG is lossless; JPEG uses the configured quality and composites transparency
// over white. Configure WithTextRenderer to include text in ordinary screenshots,
// or use ScreenshotWithText to provide a per-call backend pair.
func (p *Page) Screenshot() ([]byte, error) {
	if p == nil { return nil, errors.New("goheadless: page is not initialized") }
	switch p.renderConfig.OutputFormat {
	case FormatPNG:
		return p.ScreenshotPNG()
	case FormatJPEG, "":
		return p.ScreenshotJPEG()
	default:
		return nil, fmt.Errorf("goheadless: unsupported screenshot output format %q", p.renderConfig.OutputFormat)
	}
}

// ScreenshotWithText encodes the current page using its configured output
// format and matching caller-supplied shaping and glyph rasterization backends.
func (p *Page) ScreenshotWithText(shaper TextShaper, rasterizer TextRasterizer) ([]byte, error) {
	if p == nil { return nil, errors.New("goheadless: page is not initialized") }
	if shaper == nil || rasterizer == nil {
		return nil, errors.New("goheadless: text shaper and rasterizer are required")
	}
	switch p.renderConfig.OutputFormat {
	case FormatPNG:
		return p.ScreenshotPNGWithText(shaper, rasterizer)
	case FormatJPEG, "":
		return p.ScreenshotJPEGWithText(shaper, rasterizer)
	default:
		return nil, fmt.Errorf("goheadless: unsupported screenshot output format %q", p.renderConfig.OutputFormat)
	}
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
 if p == nil { return nil, errors.New("goheadless: page is not initialized") }
 if p.renderConfig.TextShaper != nil || p.renderConfig.TextRasterizer != nil {
  if p.renderConfig.TextShaper == nil || p.renderConfig.TextRasterizer == nil { return nil, errors.New("goheadless: screenshot text renderer is incomplete") }
  return p.ScreenshotPNGWithText(p.renderConfig.TextShaper, p.renderConfig.TextRasterizer)
 }
 list,err:=p.DisplayList(); if err!=nil{return nil,err}
 return EncodePNG(list)
}

func rasterImage(canvas *image.RGBA, command PaintCommand) error {
	if canvas == nil || command.Image == nil { return errors.New("goheadless: image paint requires a canvas and image") }
	clipRect := command.Rect
	if command.ClipRect.Width > 0 && command.ClipRect.Height > 0 { clipRect = command.ClipRect }
	target, ok := rasterRect(clipRect, canvas.Bounds())
	if !ok { return nil }
	source := command.SourceRect
	if source.Empty() { source = command.Image.Bounds() } else { source = source.Intersect(command.Image.Bounds()) }
	if source.Empty() { return nil }
	for y := target.Min.Y; y < target.Max.Y; y++ {
		for x := target.Min.X; x < target.Max.X; x++ {
			var sx, sy int
			if command.TileImage {
				tileWidth, tileHeight := command.TileWidth, command.TileHeight
				if tileWidth <= 0 { tileWidth = float64(source.Dx()) }; if tileHeight <= 0 { tileHeight = float64(source.Dy()) }
				localX := float64(x)+0.5-command.Rect.X-command.TileOffsetX
				localY := float64(y)+0.5-command.Rect.Y-command.TileOffsetY
				if command.SpaceX {
					period := tileWidth + command.TileGapX
					if period <= 0 { continue }
					localX = positiveModuloFloat(localX, period)
					if localX >= tileWidth { continue }
				} else if command.RepeatX { localX = positiveModuloFloat(localX,tileWidth) } else if localX < 0 || localX >= tileWidth { continue }
				if command.SpaceY {
					period := tileHeight + command.TileGapY
					if period <= 0 { continue }
					localY = positiveModuloFloat(localY, period)
					if localY >= tileHeight { continue }
				} else if command.RepeatY { localY = positiveModuloFloat(localY,tileHeight) } else if localY < 0 || localY >= tileHeight { continue }
				sx = source.Min.X + int(math.Floor(localX*float64(source.Dx())/tileWidth))
				sy = source.Min.Y + int(math.Floor(localY*float64(source.Dy())/tileHeight))
				if sx < source.Min.X { sx=source.Min.X }; if sx>=source.Max.X { sx=source.Max.X-1 }
				if sy < source.Min.Y { sy=source.Min.Y }; if sy>=source.Max.Y { sy=source.Max.Y-1 }
			} else {
				sx = source.Min.X + int(math.Floor((float64(x)+0.5-command.Rect.X)*float64(source.Dx())/command.Rect.Width))
				sy = source.Min.Y + int(math.Floor((float64(y)+0.5-command.Rect.Y)*float64(source.Dy())/command.Rect.Height))
				if sx < source.Min.X { sx = source.Min.X }; if sx >= source.Max.X { sx = source.Max.X-1 }
				if sy < source.Min.Y { sy = source.Min.Y }; if sy >= source.Max.Y { sy = source.Max.Y-1 }
			}
			draw.Draw(canvas, image.Rect(x,y,x+1,y+1), command.Image, image.Pt(sx,sy), draw.Over)
		}
	}
	return nil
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
	if s == "transparent" { return color.RGBA{}, nil }
	names := map[string]uint32{
		"aliceblue": 0xF0F8FF,
		"antiquewhite": 0xFAEBD7,
		"aqua": 0x00FFFF,
		"aquamarine": 0x7FFFD4,
		"azure": 0xF0FFFF,
		"beige": 0xF5F5DC,
		"bisque": 0xFFE4C4,
		"black": 0x000000,
		"blanchedalmond": 0xFFEBCD,
		"blue": 0x0000FF,
		"blueviolet": 0x8A2BE2,
		"brown": 0xA52A2A,
		"burlywood": 0xDEB887,
		"cadetblue": 0x5F9EA0,
		"chartreuse": 0x7FFF00,
		"chocolate": 0xD2691E,
		"coral": 0xFF7F50,
		"cornflowerblue": 0x6495ED,
		"cornsilk": 0xFFF8DC,
		"crimson": 0xDC143C,
		"cyan": 0x00FFFF,
		"darkblue": 0x00008B,
		"darkcyan": 0x008B8B,
		"darkgoldenrod": 0xB8860B,
		"darkgray": 0xA9A9A9,
		"darkgreen": 0x006400,
		"darkgrey": 0xA9A9A9,
		"darkkhaki": 0xBDB76B,
		"darkmagenta": 0x8B008B,
		"darkolivegreen": 0x556B2F,
		"darkorange": 0xFF8C00,
		"darkorchid": 0x9932CC,
		"darkred": 0x8B0000,
		"darksalmon": 0xE9967A,
		"darkseagreen": 0x8FBC8F,
		"darkslateblue": 0x483D8B,
		"darkslategray": 0x2F4F4F,
		"darkslategrey": 0x2F4F4F,
		"darkturquoise": 0x00CED1,
		"darkviolet": 0x9400D3,
		"deeppink": 0xFF1493,
		"deepskyblue": 0x00BFFF,
		"dimgray": 0x696969,
		"dimgrey": 0x696969,
		"dodgerblue": 0x1E90FF,
		"firebrick": 0xB22222,
		"floralwhite": 0xFFFAF0,
		"forestgreen": 0x228B22,
		"fuchsia": 0xFF00FF,
		"gainsboro": 0xDCDCDC,
		"ghostwhite": 0xF8F8FF,
		"gold": 0xFFD700,
		"goldenrod": 0xDAA520,
		"gray": 0x808080,
		"green": 0x008000,
		"greenyellow": 0xADFF2F,
		"grey": 0x808080,
		"honeydew": 0xF0FFF0,
		"hotpink": 0xFF69B4,
		"indianred": 0xCD5C5C,
		"indigo": 0x4B0082,
		"ivory": 0xFFFFF0,
		"khaki": 0xF0E68C,
		"lavender": 0xE6E6FA,
		"lavenderblush": 0xFFF0F5,
		"lawngreen": 0x7CFC00,
		"lemonchiffon": 0xFFFACD,
		"lightblue": 0xADD8E6,
		"lightcoral": 0xF08080,
		"lightcyan": 0xE0FFFF,
		"lightgoldenrodyellow": 0xFAFAD2,
		"lightgray": 0xD3D3D3,
		"lightgreen": 0x90EE90,
		"lightgrey": 0xD3D3D3,
		"lightpink": 0xFFB6C1,
		"lightsalmon": 0xFFA07A,
		"lightseagreen": 0x20B2AA,
		"lightskyblue": 0x87CEFA,
		"lightslategray": 0x778899,
		"lightslategrey": 0x778899,
		"lightsteelblue": 0xB0C4DE,
		"lightyellow": 0xFFFFE0,
		"lime": 0x00FF00,
		"limegreen": 0x32CD32,
		"linen": 0xFAF0E6,
		"magenta": 0xFF00FF,
		"maroon": 0x800000,
		"mediumaquamarine": 0x66CDAA,
		"mediumblue": 0x0000CD,
		"mediumorchid": 0xBA55D3,
		"mediumpurple": 0x9370DB,
		"mediumseagreen": 0x3CB371,
		"mediumslateblue": 0x7B68EE,
		"mediumspringgreen": 0x00FA9A,
		"mediumturquoise": 0x48D1CC,
		"mediumvioletred": 0xC71585,
		"midnightblue": 0x191970,
		"mintcream": 0xF5FFFA,
		"mistyrose": 0xFFE4E1,
		"moccasin": 0xFFE4B5,
		"navajowhite": 0xFFDEAD,
		"navy": 0x000080,
		"oldlace": 0xFDF5E6,
		"olive": 0x808000,
		"olivedrab": 0x6B8E23,
		"orange": 0xFFA500,
		"orangered": 0xFF4500,
		"orchid": 0xDA70D6,
		"palegoldenrod": 0xEEE8AA,
		"palegreen": 0x98FB98,
		"paleturquoise": 0xAFEEEE,
		"palevioletred": 0xDB7093,
		"papayawhip": 0xFFEFD5,
		"peachpuff": 0xFFDAB9,
		"peru": 0xCD853F,
		"pink": 0xFFC0CB,
		"plum": 0xDDA0DD,
		"powderblue": 0xB0E0E6,
		"purple": 0x800080,
		"rebeccapurple": 0x663399,
		"red": 0xFF0000,
		"rosybrown": 0xBC8F8F,
		"royalblue": 0x4169E1,
		"saddlebrown": 0x8B4513,
		"salmon": 0xFA8072,
		"sandybrown": 0xF4A460,
		"seagreen": 0x2E8B57,
		"seashell": 0xFFF5EE,
		"sienna": 0xA0522D,
		"silver": 0xC0C0C0,
		"skyblue": 0x87CEEB,
		"slateblue": 0x6A5ACD,
		"slategray": 0x708090,
		"slategrey": 0x708090,
		"snow": 0xFFFAFA,
		"springgreen": 0x00FF7F,
		"steelblue": 0x4682B4,
		"tan": 0xD2B48C,
		"teal": 0x008080,
		"thistle": 0xD8BFD8,
		"tomato": 0xFF6347,
		"turquoise": 0x40E0D0,
		"violet": 0xEE82EE,
		"wheat": 0xF5DEB3,
		"white": 0xFFFFFF,
		"whitesmoke": 0xF5F5F5,
		"yellow": 0xFFFF00,
		"yellowgreen": 0x9ACD32,
	}
	if n, ok := names[s]; ok {
		return color.RGBA{R:uint8(n>>16), G:uint8(n>>8), B:uint8(n), A:255}, nil
	}
	if strings.HasPrefix(s, "#") {
		h := s[1:]
		// ParseUint accepts a leading plus; CSS hex colors contain only hex digits.
		for _, ch := range h {
			if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f') {
				return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
			}
		}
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
		return parseRasterRGB(s)
	}
	if strings.HasPrefix(s, "hsl(") || strings.HasPrefix(s, "hsla(") {
		return parseRasterHSL(s)
	}
	if strings.HasPrefix(s, "hwb(") {
		return parseRasterHWB(s)
	}
	if strings.HasPrefix(s, "oklab(") || strings.HasPrefix(s, "oklch(") {
		return parseRasterOKLab(s)
	}
	if strings.HasPrefix(s, "lab(") || strings.HasPrefix(s, "lch(") {
		return parseRasterLab(s)
	}
	if strings.HasPrefix(s, "color(") {
		return parseRasterColorFunction(s)
	}
	return color.RGBA{}, fmt.Errorf("unsupported CSS color %q", s)
}


// parseRasterHSL parses legacy comma-separated and modern space/slash HSL colors.
func parseRasterHSL(s string) (color.RGBA, error) {
	isHSLA := strings.HasPrefix(s, "hsla(")
	if !strings.HasSuffix(s, ")") {
		return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
	}
	body := strings.TrimSpace(s[strings.IndexByte(s, '(')+1:len(s)-1])
	var channels []string
	var alpha string
	if strings.Contains(body, ",") {
		channels = strings.Split(body, ",")
		expected := 3
		if isHSLA { expected = 4 }
		if len(channels) != expected {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
		if isHSLA {
			alpha = strings.TrimSpace(channels[3])
			if alpha == "" { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
			channels = channels[:3]
		}
	} else {
		if slash := strings.IndexByte(body, '/'); slash >= 0 {
			alpha = strings.TrimSpace(body[slash+1:])
			body = strings.TrimSpace(body[:slash])
			if alpha == "" { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
		}
		channels = strings.Fields(body)
		if len(channels) != 3 { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
	}
	if !strings.Contains(body, ",") {
		for i := range channels { if channels[i] == "none" { channels[i] = "0%"; if i == 0 { channels[i] = "0" } } }
		if alpha == "none" { alpha = "0" }
	}
	hue, err := parseRasterHue(strings.TrimSpace(channels[0]))
	if err != nil { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
	saturation, err := parseRasterPercentage(channels[1])
	if err != nil { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
	lightness, err := parseRasterPercentage(channels[2])
	if err != nil { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
	if saturation < 0 || saturation > 1 || lightness < 0 || lightness > 1 {
		return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
	}
	a := uint8(255)
	if alpha != "" {
		a, err = parseRasterAlpha(alpha)
		if err != nil { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
	}
	h := hue / 360
	chroma := (1 - math.Abs(2*lightness-1)) * saturation
	x := chroma * (1 - math.Abs(math.Mod(h*6, 2)-1))
	var r, g, b float64
	switch sector := int(math.Floor(h*6)) % 6; sector {
	case 0: r,g,b = chroma,x,0
	case 1: r,g,b = x,chroma,0
	case 2: r,g,b = 0,chroma,x
	case 3: r,g,b = 0,x,chroma
	case 4: r,g,b = x,0,chroma
	case 5: r,g,b = chroma,0,x
	}
	m := lightness - chroma/2
	return color.RGBA{
		R:uint8(math.Round((r+m)*255)),
		G:uint8(math.Round((g+m)*255)),
		B:uint8(math.Round((b+m)*255)),
		A:a,
	}, nil
}

func parseRasterHue(s string) (float64, error) {
	unit := ""
	for _, suffix := range []string{"deg", "grad", "rad", "turn"} {
		if strings.HasSuffix(s, suffix) { unit = suffix; s = strings.TrimSuffix(s, suffix); break }
	}
	n, err := parseRasterNumber(s, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) { return 0, errors.New("invalid hue") }
	// Reduce in the original unit before conversion to avoid overflow for
	// large but finite CSS numbers (for example 1e308turn).
	switch unit {
	case "grad": n = math.Mod(n, 400) * 0.9
	case "rad": n = math.Mod(n, 2*math.Pi) * (180 / math.Pi)
	case "turn": n = math.Mod(n, 1) * 360
	default: n = math.Mod(n, 360)
	}
	if n < 0 { n += 360 }
	return n, nil
}

func parseRasterPercentage(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if !strings.HasSuffix(s, "%") { return 0, errors.New("percentage required") }
	n, err := parseRasterNumber(strings.TrimSuffix(s, "%"), 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) { return 0, errors.New("invalid percentage") }
	return n / 100, nil
}

func parseRasterAlpha(s string) (uint8, error) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "%") {
		n, err := parseRasterNumber(strings.TrimSuffix(s, "%"), 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) { return 0, errors.New("invalid alpha") }
		n = math.Max(0, math.Min(100, n))
		return uint8(math.Round(n * 255 / 100)), nil
	}
	n, err := parseRasterNumber(s, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) { return 0, errors.New("invalid alpha") }
	n = math.Max(0, math.Min(1, n))
	return uint8(math.Round(n * 255)), nil
}


// parseRasterRGB accepts legacy comma syntax and modern space/slash syntax.
// rgba() remains an alias of rgb() in modern notation.
func parseRasterRGB(s string) (color.RGBA, error) {
	isRGBA := strings.HasPrefix(s, "rgba(")
	if !strings.HasSuffix(s, ")") {
		return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
	}
	body := strings.TrimSpace(s[strings.IndexByte(s, '(')+1:len(s)-1])
	var channels []string
	alpha := ""
	if strings.Contains(body, ",") {
		channels = strings.Split(body, ",")
		if (!isRGBA && len(channels) != 3) || (isRGBA && len(channels) != 4) {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
		if isRGBA {
			alpha = strings.TrimSpace(channels[3])
			if alpha == "" { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
			channels = channels[:3]
		}
	} else {
		if slash := strings.IndexByte(body, '/'); slash >= 0 {
			if strings.IndexByte(body[slash+1:], '/') >= 0 {
				return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
			}
			alpha = strings.TrimSpace(body[slash+1:])
			body = strings.TrimSpace(body[:slash])
			if alpha == "" { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
		}
		channels = strings.Fields(body)
		if len(channels) != 3 { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
	}
	if !strings.Contains(body, ",") {
		for i := range channels { if channels[i] == "none" { channels[i] = "0" } }
		if alpha == "none" { alpha = "0" }
	}
	var rgb [3]uint8
	legacyPercent := strings.HasSuffix(strings.TrimSpace(channels[0]), "%")
	for i, channel := range channels {
		if strings.Contains(body, ",") && strings.HasSuffix(strings.TrimSpace(channel), "%") != legacyPercent {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
		v := strings.TrimSpace(channel)
		percent := strings.HasSuffix(v, "%")
		if percent { v = strings.TrimSuffix(v, "%") }
		n, err := parseRasterNumber(v, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
		if percent {
			if n < 0 || n > 100 { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
			n = n * 255 / 100
		} else if n < 0 || n > 255 {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
		rgb[i] = uint8(math.Round(n))
	}
	a := uint8(255)
	if alpha != "" {
		v := strings.TrimSpace(alpha)
		percent := strings.HasSuffix(v, "%")
		if percent { v = strings.TrimSuffix(v, "%") }
		n, err := parseRasterNumber(v, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
		if percent {
			if n > 100 { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
			n = n * 255 / 100
		} else {
			if n > 1 { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
			n *= 255
		}
		a = uint8(math.Round(n))
	}
	return color.RGBA{R:rgb[0], G:rgb[1], B:rgb[2], A:a}, nil
}


// rasterColorComponentsFinite reports whether every intermediate color component
// remains representable after transfer-curve and matrix conversion.
func rasterColorComponentsFinite(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

// rasterColorByte clips a finite encoded channel to the output sRGB byte range.
func rasterColorByte(v float64) uint8 {
	if math.IsNaN(v) || v <= 0 { return 0 }
	if v >= 1 { return 255 }
	return uint8(math.Round(v * 255))
}

// parseRasterColorFunctionAlpha applies CSS color() alpha clamping after
// parsing either a number or percentage. Unlike legacy rgb() parsing, the
// modern color() syntax accepts finite out-of-range alpha values.
func parseRasterColorFunctionAlpha(s string) (uint8, error) {
	s = strings.TrimSpace(s)
	percent := strings.HasSuffix(s, "%")
	if percent { s = strings.TrimSuffix(s, "%") }
	n, err := parseRasterNumber(s, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, errors.New("invalid alpha")
	}
	if percent { n /= 100 }
	n = math.Max(0, math.Min(1, n))
	return uint8(math.Round(n * 255)), nil
}

// parseRasterColorFunction parses CSS color() values in the supported RGB and
// XYZ spaces, converting each through the appropriate transfer curve and matrix
// into the raster backend's sRGB output space.
func parseRasterColorFunction(s string) (color.RGBA, error) {
	if !strings.HasSuffix(s, ")") {
		return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
	}
	body := strings.TrimSpace(s[strings.IndexByte(s, '(')+1:len(s)-1])
	alpha := ""
	if slash := strings.IndexByte(body, '/'); slash >= 0 {
		if strings.IndexByte(body[slash+1:], '/') >= 0 {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
		alpha = strings.TrimSpace(body[slash+1:])
		body = strings.TrimSpace(body[:slash])
		if alpha == "" {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
	}
	fields := strings.Fields(body)
	if len(fields) != 4 || (fields[0] != "srgb" && fields[0] != "srgb-linear" && fields[0] != "display-p3" && fields[0] != "a98-rgb" && fields[0] != "prophoto-rgb" && fields[0] != "rec2020" && fields[0] != "xyz" && fields[0] != "xyz-d65" && fields[0] != "xyz-d50") {
		return color.RGBA{}, fmt.Errorf("unsupported or invalid CSS color %q", s)
	}
	linear := fields[0] == "srgb-linear"
	xyz := fields[0] == "xyz" || fields[0] == "xyz-d65" || fields[0] == "xyz-d50"
	var rgb [3]uint8
	var channels [3]float64
	for i, field := range fields[1:] {
		// CSS color() permits percentages as well as normalized numbers.
		number := field
		// A missing component resolves to zero in a standalone raster color.
		if number == "none" { number = "0" }
		percent := strings.HasSuffix(number, "%")
		if percent { number = strings.TrimSuffix(number, "%") }
		n, err := parseRasterNumber(number, 64)
		if percent { n /= 100 }
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
		if linear {
			// The linear segment also applies to negative extended-range values.
			if n <= 0.0031308 {
				n *= 12.92
			} else {
				n = 1.055*math.Pow(n, 1.0/2.4) - 0.055
			}
		}
		channels[i] = n
		if !xyz { rgb[i] = rasterColorByte(n) }
	}
	if fields[0] == "xyz" || fields[0] == "xyz-d65" || fields[0] == "xyz-d50" {
		x, y, z := channels[0], channels[1], channels[2]
		if fields[0] == "xyz-d50" {
			// Bradford adaptation from D50 to D65.
			x, y, z = 0.95547342*x-0.02309845*y+0.06325924*z,
				-0.02836971*x+1.00999540*y+0.02104144*z,
				0.01231401*x-0.02050765*y+1.33036593*z
		}
		linearRGB := [3]float64{
			3.24096994*x-1.53738318*y-0.49861076*z,
			-0.96924364*x+1.87596750*y+0.04155506*z,
			0.05563008*x-0.20397696*y+1.05697151*z,
		}
		for i, v := range linearRGB {
			// Finite input components can still overflow during matrix conversion.
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
			}
			v = math.Max(0, math.Min(1, v))
			if v <= 0.0031308 { v *= 12.92 } else { v = 1.055*math.Pow(v, 1.0/2.4)-0.055 }
			rgb[i] = rasterColorByte(v)
		}
	}
	if fields[0] == "rec2020" {
		// BT.2020 uses the inverse camera transfer function and D65 primaries.
		for i, v := range channels {
			if v < 0.0812428582986352 { channels[i] = v/4.5 } else { channels[i] = math.Pow((v+0.09929682680944)/1.09929682680944, 1/0.45) }
		}
		if !rasterColorComponentsFinite(channels[:]...) { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
		r, g, b := channels[0], channels[1], channels[2]
		linearRGB := [3]float64{
			1.66049100*r-0.58764114*g-0.07284986*b,
			-0.12455047*r+1.13289990*g-0.00834942*b,
			-0.01815076*r-0.10057890*g+1.11872966*b,
		}
		if !rasterColorComponentsFinite(linearRGB[:]...) { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
		for i, v := range linearRGB {
			v = math.Max(0, math.Min(1, v))
			if v <= 0.0031308 { v *= 12.92 } else { v = 1.055*math.Pow(v, 1.0/2.4)-0.055 }
			rgb[i] = rasterColorByte(v)
		}
	}
	if fields[0] == "prophoto-rgb" {
		// ProPhoto RGB uses a D50 white point and a 1.8 transfer curve.
		for i, v := range channels {
			if v <= 16.0/512.0 { channels[i] = v/16 } else { channels[i] = math.Pow(v, 1.8) }
		}
		if !rasterColorComponentsFinite(channels[:]...) { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
		r, g, b := channels[0], channels[1], channels[2]
		// Combined ProPhoto RGB D50 -> XYZ D50 -> sRGB D65 matrix.
		linearRGB := [3]float64{
			2.03436754*r-0.72763447*g-0.30673307*b,
			-0.22882680*r+1.23175340*g-0.00292660*b,
			-0.00855842*r-0.15326819*g+1.16182661*b,
		}
		if !rasterColorComponentsFinite(linearRGB[:]...) { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
		for i, v := range linearRGB {
			v = math.Max(0, math.Min(1, v))
			if v <= 0.0031308 { v *= 12.92 } else { v = 1.055*math.Pow(v, 1.0/2.4)-0.055 }
			rgb[i] = rasterColorByte(v)
		}
	}
	if fields[0] == "a98-rgb" {
		// Adobe RGB (1998) uses a 563/256 gamma and D65 primaries.
		r := math.Copysign(math.Pow(math.Abs(channels[0]), 563.0/256.0), channels[0])
		g := math.Copysign(math.Pow(math.Abs(channels[1]), 563.0/256.0), channels[1])
		b := math.Copysign(math.Pow(math.Abs(channels[2]), 563.0/256.0), channels[2])
		linearRGB := [3]float64{1.39835574*r-0.39835574*g, g, -0.04292899*r-0.04292899*g+1.08585798*b}
		if !rasterColorComponentsFinite(linearRGB[:]...) { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
		for i, v := range linearRGB {
			v = math.Max(0, math.Min(1, v))
			if v <= 0.0031308 { v *= 12.92 } else { v = 1.055*math.Pow(v, 1.0/2.4)-0.055 }
			rgb[i] = rasterColorByte(v)
		}
	}
	if fields[0] == "display-p3" {
		// Display P3 uses the sRGB transfer function and D65 white point.
		// Convert linear P3 to linear sRGB, then encode and clip to the output gamut.
		for i, v := range channels {
			if v <= 0.04045 { channels[i] = v / 12.92 } else { channels[i] = math.Pow((v+0.055)/1.055, 2.4) }
		}
		if !rasterColorComponentsFinite(channels[:]...) { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
		r, g, b := channels[0], channels[1], channels[2]
		linearRGB := [3]float64{1.2249401763*r-0.2249401763*g, -0.0420569547*r+1.0420569547*g, -0.0196375546*r-0.0786360456*g+1.0982736002*b}
		if !rasterColorComponentsFinite(linearRGB[:]...) { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
		for i, v := range linearRGB {
			v = math.Max(0, math.Min(1, v))
			if v <= 0.0031308 { v *= 12.92 } else { v = 1.055*math.Pow(v, 1.0/2.4)-0.055 }
			rgb[i] = rasterColorByte(v)
		}
	}
	a := uint8(255)
	if alpha != "" {
		var err error
		if alpha == "none" { alpha = "0" }
		a, err = parseRasterColorFunctionAlpha(alpha)
		if err != nil {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
	}
	return color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: a}, nil
}

// parseRasterHWB parses the CSS Color 4 HWB color function.
func parseRasterHWB(s string) (color.RGBA, error) {
	if !strings.HasSuffix(s, ")") {
		return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
	}
	body := strings.TrimSpace(s[strings.IndexByte(s, '(')+1:len(s)-1])
	alpha := ""
	if slash := strings.IndexByte(body, '/'); slash >= 0 {
		if strings.IndexByte(body[slash+1:], '/') >= 0 {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
		alpha = strings.TrimSpace(body[slash+1:])
		body = strings.TrimSpace(body[:slash])
		if alpha == "" {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
	}
	fields := strings.Fields(body)
	if len(fields) != 3 {
		return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
	}
	for i := range fields { if fields[i] == "none" { fields[i] = "0%"; if i == 0 { fields[i] = "0" } } }
	if alpha == "none" { alpha = "0" }
	hue, err := parseRasterHue(fields[0])
	if err != nil {
		return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
	}
	whiteness, err := parseRasterPercentage(fields[1])
	if err != nil {
		return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
	}
	blackness, err := parseRasterPercentage(fields[2])
	if err != nil {
		return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
	}
	if whiteness < 0 || whiteness > 1 || blackness < 0 || blackness > 1 {
		return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
	}
	var r, g, b float64
	if whiteness+blackness >= 1 {
		gray := whiteness / (whiteness + blackness)
		r, g, b = gray, gray, gray
	} else {
		// Start with the fully saturated hue, then scale its chroma and add white.
		h := hue / 60
		chroma := 1 - whiteness - blackness
		x := chroma * (1 - math.Abs(math.Mod(h, 2)-1))
		switch int(math.Floor(h)) % 6 {
		case 0:
			r, g, b = chroma, x, 0
		case 1:
			r, g, b = x, chroma, 0
		case 2:
			r, g, b = 0, chroma, x
		case 3:
			r, g, b = 0, x, chroma
		case 4:
			r, g, b = x, 0, chroma
		case 5:
			r, g, b = chroma, 0, x
		}
		r += whiteness
		g += whiteness
		b += whiteness
	}
	a := uint8(255)
	if alpha != "" {
		a, err = parseRasterAlpha(alpha)
		if err != nil {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s)
		}
	}
	return color.RGBA{
		R: uint8(math.Round(r * 255)),
		G: uint8(math.Round(g * 255)),
		B: uint8(math.Round(b * 255)),
		A: a,
	}, nil
}


 // parseRasterLab converts CSS Lab/LCH (D50) to the sRGB raster output space.
 // This implementation accepts numeric components and clips out-of-gamut RGB.
func parseRasterLab(s string) (color.RGBA, error) {
	bad := func() (color.RGBA, error) { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
	if !strings.HasSuffix(s, ")") { return bad() }
	body := strings.TrimSpace(s[strings.IndexByte(s, '(')+1:len(s)-1])
	alpha := ""
	if i := strings.IndexByte(body, '/'); i >= 0 {
		alpha = strings.TrimSpace(body[i+1:])
		body = strings.TrimSpace(body[:i])
		if alpha == "" || strings.Contains(alpha, "/") { return bad() }
	}
	f := strings.Fields(body)
	if len(f) != 3 { return bad() }
	// Standalone missing components resolve to zero at rasterization.
	for i := range f { if f[i] == "none" { f[i] = "0" } }
	if alpha == "none" { alpha = "0" }
	number := func(v string, percentScale float64) (float64, bool) {
		scale := 1.0
		if strings.HasSuffix(v, "%") {
			v = strings.TrimSuffix(v, "%")
			scale = percentScale / 100
		}
		n, err := parseRasterNumber(v, 64)
		n *= scale
		return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
	}
	l, ok := number(f[0], 100)
	if !ok { return bad() }
	l = math.Max(0, math.Min(100, l))
	a, ok := number(f[1], 125)
	if !ok { return bad() }
	var b float64
	if strings.HasPrefix(s, "lch(") {
		c := math.Max(0, a)
		h, err := parseRasterHue(f[2])
		if err != nil || math.IsNaN(h) || math.IsInf(h, 0) { return bad() }
		a, b = c*math.Cos(h*math.Pi/180), c*math.Sin(h*math.Pi/180)
	} else {
		b, ok = number(f[2], 125)
		if !ok { return bad() }
	}
	opacity := uint8(255)
	if alpha != "" {
		var err error
		opacity, err = parseRasterAlpha(alpha)
		if err != nil {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q: alpha %q: %w", s, alpha, err)
		}
	}
	// Lab -> XYZ D50 -> XYZ D65 (Bradford) -> linear sRGB.
	fy := (l + 16) / 116
	fx, fz := fy+a/500, fy-b/200
	inv := func(t float64) float64 {
		if t > 6.0/29 { return t*t*t }
		return (t-4.0/29)*108.0/841
	}
	x, y, z := inv(fx)*0.9642956764, inv(fy), inv(fz)*0.8251046025
	xd := 0.9554734215*x - 0.0230984549*y + 0.0632592432*z
	yd := -0.0283697093*x + 1.0099953981*y + 0.0210414412*z
	zd := 0.0123140149*x - 0.0205076493*y + 1.3303659262*z
	encode := func(v float64) uint8 {
		if math.IsNaN(v) || v <= 0 { return 0 }
		if v >= 1 { return 255 }
		if v <= 0.0031308 { v *= 12.92 } else { v = 1.055*math.Pow(v, 1.0/2.4)-0.055 }
		return uint8(math.Round(v*255))
	}
	return color.RGBA{
		R: encode(3.2409699419*xd - 1.5373831776*yd - 0.4986107603*zd),
		G: encode(-0.9692436363*xd + 1.8759675015*yd + 0.0415550574*zd),
		B: encode(0.0556300797*xd - 0.2039769589*yd + 1.0569715142*zd),
		A: opacity,
	}, nil
}

// parseRasterOKLab converts CSS OKLab/OKLCH to clipped encoded sRGB.
func parseRasterOKLab(s string) (color.RGBA, error) {
	bad := func() (color.RGBA, error) { return color.RGBA{}, fmt.Errorf("invalid CSS color %q", s) }
	if !strings.HasSuffix(s, ")") { return bad() }
	body := strings.TrimSpace(s[strings.IndexByte(s, '(')+1:len(s)-1])
	alpha := ""
	if i := strings.IndexByte(body, '/'); i >= 0 {
		alpha = strings.TrimSpace(body[i+1:])
		body = strings.TrimSpace(body[:i])
		if alpha == "" || strings.Contains(alpha, "/") { return bad() }
	}
	f := strings.Fields(body)
	if len(f) != 3 { return bad() }
	// Standalone missing components resolve to zero at rasterization.
	for i := range f { if f[i] == "none" { f[i] = "0" } }
	if alpha == "none" { alpha = "0" }
	number := func(v string, scale float64) (float64, bool) {
		if strings.HasSuffix(v, "%") { v = strings.TrimSuffix(v, "%"); scale /= 100 } else { scale = 1 }
		n, err := parseRasterNumber(v, 64)
		n *= scale
		return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
	}
	l, ok := number(f[0], 1)
	if !ok { return bad() }
	l = math.Max(0, math.Min(1, l))
	a, ok := number(f[1], 0.4)
	if !ok { return bad() }
	var b float64
	if strings.HasPrefix(s, "oklch(") {
		h, err := parseRasterHue(f[2])
		if err != nil || math.IsNaN(h) || math.IsInf(h, 0) { return bad() }
		chroma := math.Max(0, a)
		a, b = chroma*math.Cos(h*math.Pi/180), chroma*math.Sin(h*math.Pi/180)
	} else {
		b, ok = number(f[2], 0.4)
		if !ok { return bad() }
	}
	opacity := uint8(255)
	if alpha != "" {
		var err error
		opacity, err = parseRasterAlpha(alpha)
		if err != nil {
			return color.RGBA{}, fmt.Errorf("invalid CSS color %q: alpha %q: %w", s, alpha, err)
		}
	}
	ll := l + 0.3963377774*a + 0.2158037573*b
	mm := l - 0.1055613458*a - 0.0638541728*b
	ss := l - 0.0894841775*a - 1.2914855480*b
	ll, mm, ss = ll*ll*ll, mm*mm*mm, ss*ss*ss
	encode := func(v float64) uint8 {
		if math.IsNaN(v) || v <= 0 { return 0 }
		if v >= 1 { return 255 }
		if v <= 0.0031308 { v *= 12.92 } else { v = 1.055*math.Pow(v, 1.0/2.4)-0.055 }
		return uint8(math.Round(v*255))
	}
	return color.RGBA{
		R: encode(4.0767416621*ll - 3.3077115913*mm + 0.2309699292*ss),
		G: encode(-1.2684380046*ll + 2.6097574011*mm - 0.3413193965*ss),
		B: encode(-0.0041960863*ll - 0.7034186147*mm + 1.7076147010*ss),
		A: opacity,
	}, nil
}

// rasterText composites a coverage mask in paint order. The mask's bounds are
// relative to the baseline; fractional origins are rounded to the nearest pixel.
// cloneShapedClusters isolates display-list-owned shaping data from caller-supplied
// rasterizers. A ShapedTextRasterizer may retain or mutate its input; it must not
// be able to corrupt a display list that can be rasterized more than once.
func cloneShapedClusters(clusters []ShapedCluster) []ShapedCluster {
	if len(clusters) == 0 {
		return nil
	}
	cloned := append([]ShapedCluster(nil), clusters...)
	for i := range cloned {
		cloned[i].VariationCoordinates = cloneSFNTVariationCoordinates(cloned[i].VariationCoordinates)
		cloned[i].LigatureComponents = append([]string(nil), cloned[i].LigatureComponents...)
	}
	return cloned
}

func rasterText(dst *image.RGBA, c PaintCommand, rasterizer TextRasterizer) error {
 for _,v:=range []float64{c.Rect.X,c.Baseline} {
  if math.IsNaN(v)||math.IsInf(v,0)||math.Abs(v)>1<<30 { return errors.New("invalid text origin") }
 }
 col,err:=parseRasterColor(c.Color); if err!=nil{return err}
 var mask *image.Alpha
 if len(c.ShapedClusters) > 0 {
  if shapedRasterizer, ok := rasterizer.(ShapedTextRasterizer); ok {
   mask, err = shapedRasterizer.RasterizeShapedText(c.Text, c.TextStyle, ShapedText{Clusters: cloneShapedClusters(c.ShapedClusters)})
  } else {
   mask, err = rasterizer.RasterizeText(c.Text, c.TextStyle)
  }
 } else {
  mask, err = rasterizer.RasterizeText(c.Text,c.TextStyle)
 }
 if err!=nil{return err}
 if mask==nil || mask.Bounds().Empty() || col.A==0{return nil}
 b:=mask.Bounds()
 // Bound offsets before integer addition and clip before compositing.
 for _,v:=range []int{b.Min.X,b.Min.Y,b.Max.X,b.Max.Y} {
  if v < -(1<<30)||v>1<<30{return errors.New("invalid text mask bounds")}
 }
 origin:=image.Pt(int(math.Round(c.Rect.X)),int(math.Round(c.Baseline)))
 rect:=b.Add(origin).Intersect(dst.Bounds())
 if rect.Empty(){return nil}
 premul:=color.RGBA{R:uint8((uint16(col.R)*uint16(col.A)+127)/255),G:uint8((uint16(col.G)*uint16(col.A)+127)/255),B:uint8((uint16(col.B)*uint16(col.A)+127)/255),A:col.A}
 draw.DrawMask(dst,rect,&image.Uniform{C:premul},image.Point{},mask,rect.Min.Sub(origin),draw.Over)
 return nil
}

// EncodePNGWithText rasterizes a display list including text with the supplied
// font backend. The backend must match the shaper used to build the list.
func EncodePNGWithText(list *DisplayList, rasterizer TextRasterizer) ([]byte,error) {
 img,err:=RasterizeDisplayListWithText(list,rasterizer); if err!=nil{return nil,err}
 var b bytes.Buffer
 if err:=png.Encode(&b,img);err!=nil{return nil,fmt.Errorf("goheadless: encode PNG: %w",err)}
 return b.Bytes(),nil
}

// ScreenshotPNGWithText builds a shaped display list and renders it to PNG.
// The caller supplies matching shaping and rasterization backends.
func (p *Page) ScreenshotPNGWithText(shaper TextShaper, rasterizer TextRasterizer) ([]byte,error) {
 if shaper==nil || rasterizer==nil{return nil,errors.New("goheadless: text shaper and rasterizer are required")}
 list,err:=p.DisplayListWithTextShaper(shaper); if err!=nil{return nil,err}
 return EncodePNGWithText(list,rasterizer)
}

// BitmapFont is a small diagnostic 3x5 font, not a general CSS font backend.
// It supports ASCII uppercase letters, digits and space, with integer scales.
// FontSize must be a positive multiple of 6px (or empty for 12px). Other
// font properties are not interpreted. Unsupported characters return an error.
type BitmapFont struct{}

var bitmapGlyphs = map[rune][5]uint8{
 'A':{2,5,7,5,5}, 'B':{6,5,6,5,6}, 'C':{3,4,4,4,3},
 'D':{6,5,5,5,6}, 'E':{7,4,6,4,7}, 'F':{7,4,6,4,4},
 'G':{3,4,5,5,3}, 'H':{5,5,7,5,5}, 'I':{7,2,2,2,7},
 'J':{1,1,1,5,2}, 'K':{5,5,6,5,5}, 'L':{4,4,4,4,7},
 'M':{5,7,7,5,5}, 'N':{5,7,7,7,5}, 'O':{2,5,5,5,2},
 'P':{6,5,6,4,4}, 'Q':{2,5,5,3,1}, 'R':{6,5,6,5,5},
 'S':{3,4,2,1,6}, 'T':{7,2,2,2,2}, 'U':{5,5,5,5,7},
 'V':{5,5,5,5,2}, 'W':{5,5,7,7,5}, 'X':{5,5,2,5,5},
 'Y':{5,5,2,2,2}, 'Z':{7,1,2,4,7},
 '0':{7,5,5,5,7}, '1':{2,6,2,2,7}, '2':{6,1,2,4,7},
 '3':{6,1,2,1,6}, '4':{5,5,7,1,1}, '5':{7,4,6,1,6},
 '6':{3,4,7,5,7}, '7':{7,1,2,2,2}, '8':{7,5,7,5,7},
 '9':{7,5,7,1,6}, ' ':{0,0,0,0,0},
}

func bitmapScale(style TextStyle) (int,error) {
 s:=strings.TrimSpace(style.FontSize)
 if s=="" {return 2,nil}
 if !strings.HasSuffix(s,"px"){return 0,errors.New("bitmap font requires px size")}
 n,err:=strconv.Atoi(strings.TrimSuffix(s,"px"))
 if err!=nil || n<6 || n>600 || n%6!=0{return 0,errors.New("bitmap font size must be a multiple of 6px, from 6px to 600px")}
 return n/6,nil
}

// ShapeText uses fixed four-cell advances and a five-cell ascent.
func (BitmapFont) ShapeText(text string, style TextStyle) (ShapedText,error) {
 scale,err:=bitmapScale(style); if err!=nil{return ShapedText{},err}
 out:=ShapedText{Ascent:float64(5*scale),Descent:float64(scale)}
 for _,ch:=range text {
  if _,ok:=bitmapGlyphs[ch]; !ok{return ShapedText{},fmt.Errorf("bitmap font: unsupported character %q",ch)}
  out.Clusters=append(out.Clusters,ShapedCluster{Text:string(ch),Advance:float64(4*scale),BreakAfter:ch==' '})
 }
 return out,nil
}

// RasterizeText produces a baseline-relative mask for the same fixed advances.
func (BitmapFont) RasterizeText(text string, style TextStyle) (*image.Alpha,error) {
 shaped,err:=(BitmapFont{}).ShapeText(text,style); if err!=nil{return nil,err}
 scale,err:=bitmapScale(style); if err!=nil{return nil,err}
 if len(shaped.Clusters)==0{return nil,nil}
 if len(shaped.Clusters)>100000 || len(shaped.Clusters)> (16*1024*1024)/(20*scale*scale) {return nil,errors.New("bitmap font: mask exceeds pixel budget")}
 mask:=image.NewAlpha(image.Rect(0,-5*scale,4*scale*len(shaped.Clusters),0))
 for i,cl:=range shaped.Clusters {
  ch:=[]rune(cl.Text)[0]; glyph:=bitmapGlyphs[ch]
  for y,row:=range glyph {for x:=0;x<3;x++ {if row&(1<<uint(2-x))==0{continue}
   for dy:=0;dy<scale;dy++ {for dx:=0;dx<scale;dx++ {
    mask.SetAlpha(i*4*scale+x*scale+dx,-5*scale+y*scale+dy,color.Alpha{A:255})
   }}
  }}
 }
 return mask,nil
}

// CSS numbers use decimal notation, not Go's hexadecimal floats, underscores,
// NaN or infinities. Callers additionally enforce their channel ranges.
var rasterNumberPattern = regexp.MustCompile(`^[+-]?(?:[0-9]*\.[0-9]+|[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

func parseRasterNumber(s string, bits int) (float64, error) {
 if !rasterNumberPattern.MatchString(s) { return 0, fmt.Errorf("invalid CSS number %q", s) }
 return strconv.ParseFloat(s, bits)
}


// positiveModulo returns a non-negative remainder for image tile coordinates.
func positiveModulo(value, modulus int) int {
	if modulus <= 0 { return 0 }
	result := value % modulus
	if result < 0 { result += modulus }
	return result
}


func positiveModuloFloat(value, modulus float64) float64 {
 if modulus <= 0 { return 0 }; result:=math.Mod(value,modulus); if result<0 { result+=modulus }; return result
}
