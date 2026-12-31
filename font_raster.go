package goheadless

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"unicode/utf8"
)

// SFNTRasterizer renders unhinted TrueType glyf outlines. It consumes shaped
// glyph identities and applies per-glyph GPOS X/Y offsets. CFF outlines,
// TrueType hinting, and full complex-script raster behavior are not implemented.
type SFNTRasterizer struct {
	Font *FontContainer
	// VariationCoordinates supplies user-space fvar axis values. Missing axes
	// use their defaults; unknown axes and non-finite values are rejected.
	// Shaper optionally supplies the exact OpenType shaping configuration used
	// by layout, including script, language, alternate features and variations.
	// When Shaper.Font is set it must be the same font as Font, if Font is also set.
	Shaper               SFNTShaper
	VariationCoordinates map[string]float64
}

type outlineVertex struct{ x, y float64 }
type outlineEdge struct{ a, b outlineVertex }

// RasterizeText returns a baseline-relative, antialiased coverage mask.
func (s SFNTRasterizer) RasterizeText(text string, style TextStyle) (*image.Alpha, error) {
	font := s.Font
	shaper := s.Shaper
	if shaper.Font != nil {
		if font != nil && font != shaper.Font {
			return nil, errors.New("goheadless: SFNT rasterizer and shaper fonts do not match")
		}
		font = shaper.Font
	}
	if font == nil {
		return nil, errors.New("goheadless: SFNT font must not be nil")
	}
	shaper.Font = font
	if shaper.VariationCoordinates == nil {
		shaper.VariationCoordinates = s.VariationCoordinates
	}
	coordinates := shaper.VariationCoordinates
	shaped, err := shaper.ShapeText(text, style)
	if err != nil {
		return nil, err
	}
	return s.rasterizeShapedText(font, text, style, coordinates, shaped)
}

// RasterizeShapedText paints the exact clusters supplied by layout, avoiding a
// second shaping pass that could lose glyph identity or GPOS positioning.
func (s SFNTRasterizer) RasterizeShapedText(text string, style TextStyle, shaped ShapedText) (*image.Alpha, error) {
	if err := ValidateShapedText(text, shaped); err != nil {
		return nil, err
	}
	font := s.Font
	shaper := s.Shaper
	if shaper.Font != nil {
		if font != nil && font != shaper.Font {
			return nil, errors.New("goheadless: SFNT rasterizer and shaper fonts do not match")
		}
		font = shaper.Font
	}
	if font == nil {
		return nil, errors.New("goheadless: SFNT font must not be nil")
	}
	if shaper.VariationCoordinates == nil {
		shaper.VariationCoordinates = s.VariationCoordinates
	}
	return s.rasterizeShapedText(font, text, style, shaper.VariationCoordinates, shaped)
}

// rasterizeShapedText paints already-shaped clusters so positioning adjustments
// from GPOS are applied identically to layout and glyph outlines.
func (s SFNTRasterizer) rasterizeShapedText(font *FontContainer, text string, style TextStyle, coordinates map[string]float64, shaped ShapedText) (*image.Alpha, error) {
	if !utf8.ValidString(text) {
		return nil, errors.New("goheadless: invalid UTF-8")
	}
	if len(shaped.Clusters) == 0 {
		return nil, nil
	}
	m, err := font.Metrics()
	if err != nil {
		return nil, err
	}
	size, ok := layoutLengthValue(style.FontSize)
	if !ok {
		return nil, errors.New("goheadless: invalid font size")
	}
	scale := size / float64(m.UnitsPerEm)
	var edges []outlineEdge
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	pen := 0.0
	add := func(a, b outlineVertex) error {
		if a == b {
			return nil
		}
		if len(edges) >= 200000 {
			return errors.New("goheadless: outline edge budget exceeded")
		}
		edges = append(edges, outlineEdge{a, b})
		for _, p := range []outlineVertex{a, b} {
			minX = math.Min(minX, p.x)
			maxX = math.Max(maxX, p.x)
			minY = math.Min(minY, p.y)
			maxY = math.Max(maxY, p.y)
		}
		return nil
	}
	for _, cl := range shaped.Clusters {
		// The shaper owns Unicode-to-glyph resolution (including cmap format 14,
		// substitutions and kerning). Re-resolving source text here could draw a
		// different glyph from the one whose advance was used for placement.
		if !cl.HasGlyph {
			pen += cl.Advance
			continue
		}
		var outline GlyphOutline
		if coordinates != nil {
			outline, err = font.GlyphOutlineAtVariation(cl.GlyphID, coordinates)
		} else {
			outline, err = font.GlyphOutline(cl.GlyphID)
		}
		if err != nil {
			return nil, err
		}
		for _, contour := range outline.Contours {
			if len(contour) == 0 {
				continue
			}
			points := make([]struct {
				p  outlineVertex
				on bool
			}, len(contour))
			for i, p := range contour {
				points[i].p = outlineVertex{pen + cl.XOffset + float64(p.X)*scale, -(cl.YOffset + float64(p.Y)*scale)}
				points[i].on = p.OnCurve
			}
			midpoint := func(a, b outlineVertex) outlineVertex { return outlineVertex{(a.x + b.x) / 2, (a.y + b.y) / 2} }
			first, last := points[0], points[len(points)-1]
			start := first.p
			index := 0
			if first.on {
				index = 1
			} else if last.on {
				start = last.p
			} else {
				start = midpoint(last.p, first.p)
			}
			cur := start
			for index < len(points) {
				p := points[index]
				if p.on {
					if err := add(cur, p.p); err != nil {
						return nil, err
					}
					cur = p.p
					index++
					continue
				}
				next := points[(index+1)%len(points)]
				end := next.p
				if !next.on {
					end = midpoint(p.p, next.p)
				}
				// Fixed subdivision bounded by the edge budget; quadratic Beziers.
				prev := cur
				for k := 1; k <= 8; k++ {
					t := float64(k) / 8
					u := 1 - t
					v := outlineVertex{u*u*cur.x + 2*u*t*p.p.x + t*t*end.x, u*u*cur.y + 2*u*t*p.p.y + t*t*end.y}
					if err := add(prev, v); err != nil {
						return nil, err
					}
					prev = v
				}
				cur = end
				index++
				if next.on && index < len(points) {
					index++
				}
			}
			if err := add(cur, start); err != nil {
				return nil, err
			}
		}
		pen += cl.Advance
	}
	if len(edges) == 0 {
		return nil, nil
	}
	for _, v := range []float64{minX, minY, maxX, maxY} {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1<<20 {
			return nil, errors.New("goheadless: invalid outline bounds")
		}
	}
	left := int(math.Floor(minX))
	top := int(math.Floor(minY))
	right := int(math.Ceil(maxX))
	bottom := int(math.Ceil(maxY))
	bounds := image.Rect(left, top, right, bottom)
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil, nil
	}
	if w > 4096 || h > 4096 || w*h > 4*1024*1024 || int64(w)*int64(h)*16*int64(len(edges)) > 100000000 {
		return nil, errors.New("goheadless: text raster budget exceeded")
	}
	mask := image.NewAlpha(bounds)
	// Four-by-four supersampling with nonzero winding fill.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			hits := 0
			for sy := 0; sy < 4; sy++ {
				for sx := 0; sx < 4; sx++ {
					px := float64(x) + (float64(sx)+0.5)/4
					py := float64(y) + (float64(sy)+0.5)/4
					winding := 0
					for _, e := range edges {
						cross := (e.b.x-e.a.x)*(py-e.a.y) - (px-e.a.x)*(e.b.y-e.a.y)
						if e.a.y <= py && e.b.y > py && cross > 0 {
							winding++
						}
						if e.a.y > py && e.b.y <= py && cross < 0 {
							winding--
						}
					}
					if winding != 0 {
						hits++
					}
				}
			}
			mask.SetAlpha(x, y, color.Alpha{A: uint8((hits*255 + 8) / 16)})
		}
	}
	return mask, nil
}


// SFNTFontSet is an immutable ordered collection of SFNT fonts that selects
// the first font capable of shaping each complete text fragment. It can be
// supplied as both the TextShaper and TextRasterizer to WithTextRenderer.
// Selection is per fragment; mixed-script fallback within a single shaping
// fragment and CSS @font-face loading are not implemented.
type SFNTFontSet struct {
	fonts []*FontContainer
}

// NewSFNTFontSet validates and copies an ordered list of fallback fonts.
// Earlier fonts have higher priority. The returned set is safe for concurrent
// shaping and rasterization as long as its FontContainer values are not mutated.
func NewSFNTFontSet(fonts ...*FontContainer) (*SFNTFontSet, error) {
	if len(fonts) == 0 {
		return nil, errors.New("goheadless: SFNT font set must not be empty")
	}
	set := &SFNTFontSet{fonts: make([]*FontContainer, len(fonts))}
	for i, font := range fonts {
		if font == nil {
			return nil, fmt.Errorf("goheadless: SFNT fallback font %d is nil", i)
		}
		if _, err := font.Metrics(); err != nil {
			return nil, fmt.Errorf("goheadless: SFNT fallback font %d: %w", i, err)
		}
		set.fonts[i] = font
	}
	return set, nil
}

// fontForText selects the first candidate that covers the complete fragment.
func (s *SFNTFontSet) fontForText(text string) (*FontContainer, error) {
	if s == nil || len(s.fonts) == 0 {
		return nil, errors.New("goheadless: SFNT font set is not initialized")
	}
	return SelectSFNTFont(text, s.fonts)
}

// ShapeText implements TextShaper using the first font that covers the
// complete text fragment.
func (s *SFNTFontSet) ShapeText(text string, style TextStyle) (ShapedText, error) {
	font, err := s.fontForText(text)
	if err != nil {
		return ShapedText{}, err
	}
	return (SFNTShaper{Font: font}).ShapeText(text, style)
}

// RasterizeText implements TextRasterizer and uses the same ordered font
// selection policy as ShapeText.
func (s *SFNTFontSet) RasterizeText(text string, style TextStyle) (*image.Alpha, error) {
	font, err := s.fontForText(text)
	if err != nil {
		return nil, err
	}
	return (SFNTRasterizer{Font: font}).RasterizeText(text, style)
}

// RasterizeShapedText implements ShapedTextRasterizer. It selects the same
// font from the original source fragment and paints the exact layout clusters.
func (s *SFNTFontSet) RasterizeShapedText(text string, style TextStyle, shaped ShapedText) (*image.Alpha, error) {
	font, err := s.fontForText(text)
	if err != nil {
		return nil, err
	}
	return (SFNTRasterizer{Font: font}).RasterizeShapedText(text, style, shaped)
}
