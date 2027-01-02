package goheadless

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strconv"
	"strings"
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
	if shaper.VariationCoordinates == nil {
		shaper.VariationCoordinates = s.VariationCoordinates
	}
	// A shaped run may carry the exact face on every glyph cluster. In that
	// case a rasterizer-wide default font is unnecessary; rasterizeShapedText
	// reports an error only if a glyph cluster has neither face source.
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
	size, ok := layoutLengthValue(style.FontSize)
	if !ok {
		return nil, errors.New("goheadless: invalid font size")
	}
	var err error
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
		// Non-glyph clusters (for example, standalone default-ignorable
		// controls) consume their shaped advance but need no face metrics.
		if !cl.HasGlyph {
			pen += cl.Advance
			continue
		}
		clusterFont := cl.Font
		if clusterFont == nil {
			clusterFont = font
		}
		if clusterFont == nil {
			return nil, errors.New("goheadless: shaped glyph cluster has no font")
		}
		clusterMetrics, metricsErr := clusterFont.Metrics()
		if metricsErr != nil {
			return nil, metricsErr
		}
		scale := size / float64(clusterMetrics.UnitsPerEm)
		// The shaper owns Unicode-to-glyph resolution (including cmap format 14,
		// substitutions and kerning). Re-resolving source text here could draw a
		// different glyph from the one whose advance was used for placement.
		clusterCoordinates := cl.VariationCoordinates
		// Font-set shaping records the selected face on each cluster. A nil
		// per-cluster coordinate map is authoritative for that face (for
		// example, a static fallback), not a request to reuse coordinates from
		// the primary face supplied to this rasterizer.
		if clusterCoordinates == nil && cl.Font == nil {
			clusterCoordinates = coordinates
		}
		if clusterCoordinates == nil {
			clusterCoordinates, err = sfntVariationCoordinatesForStyle(clusterFont, style, nil)
			if err != nil {
				return nil, err
			}
		}
		var outline GlyphOutline
		if clusterCoordinates != nil {
			outline, err = clusterFont.GlyphOutlineAtVariation(cl.GlyphID, clusterCoordinates)
		} else {
			outline, err = clusterFont.GlyphOutline(cl.GlyphID)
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

// SFNTFontSet is an immutable ordered collection of SFNT fonts. It selects
// one face per supported grapheme cluster, then shapes contiguous same-face
// runs so kerning and OpenType substitutions remain available within a run.
// It can be supplied as both TextShaper and TextRasterizer to WithTextRenderer.
// Downloaded SFNT @font-face resources and configured local() aliases can be
// registered with CSS descriptors; compressed web-font formats and full UAX
// #29 segmentation remain unsupported.
type sfntFaceInfo struct {
	family              string
	subfamily           string
	postScriptName      string
	localFamilyName     string
	localFullName       string
	localPostScriptName string
	genericFamily       string
	weight              int
	weightMin           int
	weightMax           int
	weightMinExact      float64
	weightMaxExact      float64
	stretch             int
	stretchMin          int
	stretchMax          int
	stretchMinExact     float64
	stretchMaxExact     float64
	stretchRangeExact   bool
	style               string
	styleAngleMin       float64
	styleAngleMax       float64
	styleNormal         bool
	styleItalic         bool
	styleOblique        bool
	unicodeRanges       []sfntUnicodeRange
}

type sfntFontRegistration struct {
	Font         *FontContainer
	Family       string
	Style        string
	Weight       string
	Stretch      string
	UnicodeRange string
	// FaceOrder preserves the source-order position of the originating
	// @font-face rule within one navigation candidate.
	FaceOrder int
}

// extendSFNTFontSet creates a page-owned font set without mutating the
// browser's configured fallback set. Downloaded CSS faces are appended in
// stylesheet/source order and receive their @font-face descriptors as aliases.
func extendSFNTFontSet(base *SFNTFontSet, registrations []sfntFontRegistration) (*SFNTFontSet, error) {
	if len(registrations) == 0 {
		return base, nil
	}
	fonts := make([]*FontContainer, 0, len(registrations))
	if base != nil {
		fonts = append(fonts, base.fonts...)
	}
	for i, registration := range registrations {
		if registration.Font == nil {
			return nil, fmt.Errorf("goheadless: CSS font registration %d has no font", i)
		}
		fonts = append(fonts, registration.Font)
	}
	set, err := NewSFNTFontSet(fonts...)
	if err != nil {
		return nil, err
	}
	baseCount := 0
	if base != nil {
		baseCount = len(base.fonts)
		copy(set.faces, base.faces)
		set.shaper = base.shaper
	}
	for i, registration := range registrations {
		face := &set.faces[baseCount+i]
		if family := normalizeCSSFontFamilyName(registration.Family); family != "" {
			face.family = family
		}
		styleDescriptor := strings.TrimSpace(registration.Style)
		if styleDescriptor == "" {
			styleDescriptor = "normal"
		}
		style, angleMin, angleMax, valid := parseCSSFontStyleDescriptor(styleDescriptor)
		if !valid {
			return nil, fmt.Errorf("goheadless: invalid CSS font-style descriptor %q", registration.Style)
		}
		face.style = style
		face.styleAngleMin = angleMin
		face.styleAngleMax = angleMax
		face.styleNormal = style == "normal"
		face.styleItalic = style == "italic"
		face.styleOblique = style == "oblique"

		weightDescriptor := strings.TrimSpace(registration.Weight)
		if weightDescriptor == "" {
			weightDescriptor = "normal"
		}
		weightMinExact, weightMaxExact, valid := cssFontWeightRangeCoordinates(weightDescriptor)
		if !valid {
			return nil, fmt.Errorf("goheadless: invalid CSS font-weight descriptor %q", registration.Weight)
		}
		face.weightMinExact = weightMinExact
		face.weightMaxExact = weightMaxExact
		face.weightMin = int(math.Round(weightMinExact))
		face.weightMax = int(math.Round(weightMaxExact))
		face.weight = int(math.Round(weightMinExact + (weightMaxExact-weightMinExact)/2))

		stretchDescriptor := strings.TrimSpace(registration.Stretch)
		if stretchDescriptor == "" {
			stretchDescriptor = "normal"
		}
		stretchMinExact, stretchMaxExact, valid := cssFontStretchRangeCoordinates(stretchDescriptor)
		if !valid {
			return nil, fmt.Errorf("goheadless: invalid CSS font-stretch descriptor %q", registration.Stretch)
		}
		face.stretchMinExact = stretchMinExact
		face.stretchMaxExact = stretchMaxExact
		face.stretchRangeExact = true
		face.stretchMin = cssFontStretchCompatibilityValue(stretchMinExact)
		face.stretchMax = cssFontStretchCompatibilityValue(stretchMaxExact)
		face.stretch = cssFontStretchCompatibilityValue(stretchMinExact + (stretchMaxExact-stretchMinExact)/2)
		if descriptor := strings.TrimSpace(registration.UnicodeRange); descriptor != "" {
			ranges, valid := parseSFNTUnicodeRangesWithValidity(descriptor)
			if !valid {
				return nil, fmt.Errorf("goheadless: invalid CSS unicode-range descriptor %q", descriptor)
			}
			face.unicodeRanges = ranges
		}
	}
	return set, nil
}

// sfntFontSetForRenderConfig returns the configured SFNT faces when the
// shaping and rasterization backends form a compatible built-in pair. It is
// used as the bounded local() font provider for CSS @font-face rules.
func sfntFontSetForRenderConfig(config RenderConfig) (*SFNTFontSet, error) {
	switch shaper := config.TextShaper.(type) {
	case *SFNTFontSet:
		rasterizer, ok := config.TextRasterizer.(*SFNTFontSet)
		if ok && rasterizer == shaper && shaper != nil && len(shaper.fonts) > 0 {
			return shaper, nil
		}
	case SFNTShaper:
		rasterizer, ok := config.TextRasterizer.(SFNTRasterizer)
		if ok && shaper.Font != nil && rasterizer.Font == shaper.Font {
			set, err := NewSFNTFontSet(shaper.Font)
			if err != nil {
				return nil, err
			}
			set.shaper = shaper
			return set, nil
		}
	}
	return nil, nil
}

// sortSFNTFontRegistrations restores CSS @font-face rule order after local
// and downloaded sources have been resolved in separate phases.
func sortSFNTFontRegistrations(registrations []sfntFontRegistration) {
	for i := 1; i < len(registrations); i++ {
		for j := i; j > 0 && registrations[j].FaceOrder < registrations[j-1].FaceOrder; j-- {
			registrations[j], registrations[j-1] = registrations[j-1], registrations[j]
		}
	}
}

func applySFNTFontRegistrations(config *RenderConfig, registrations []sfntFontRegistration) error {
	if config == nil || len(registrations) == 0 {
		return nil
	}
	var base *SFNTFontSet
	switch shaper := config.TextShaper.(type) {
	case *SFNTFontSet:
		base = shaper
	case SFNTShaper:
		if rasterizer, ok := config.TextRasterizer.(SFNTRasterizer); ok && rasterizer.Font == shaper.Font && shaper.Font != nil {
			var err error
			base, err = NewSFNTFontSet(shaper.Font)
			if err != nil {
				return err
			}
			base.shaper = shaper
		}
	case nil:
		if config.TextRasterizer != nil {
			return nil
		}
	default:
		return nil
	}
	if base != nil {
		if len(base.fonts) == 0 {
			return nil
		}
		if rasterizer, ok := config.TextRasterizer.(*SFNTFontSet); ok {
			if rasterizer != base {
				return nil
			}
		} else if rasterizer, ok := config.TextRasterizer.(SFNTRasterizer); !ok || rasterizer.Font != base.fonts[0] {
			return nil
		}
	}
	set, err := extendSFNTFontSet(base, registrations)
	if err != nil {
		return err
	}
	config.TextShaper = set
	config.TextRasterizer = set
	return nil
}

type SFNTFontSet struct {
	fonts      []*FontContainer
	faces      []sfntFaceInfo
	localNames map[string]int
	shaper     SFNTShaper
}

// NewSFNTFontSet validates and copies an ordered list of fallback fonts.
// Earlier fonts have higher priority. The returned set is safe for concurrent
// shaping and rasterization as long as its FontContainer values are not mutated.
func NewSFNTFontSet(fonts ...*FontContainer) (*SFNTFontSet, error) {
	if len(fonts) == 0 {
		return nil, errors.New("goheadless: SFNT font set must not be empty")
	}
	set := &SFNTFontSet{fonts: make([]*FontContainer, len(fonts)), faces: make([]sfntFaceInfo, len(fonts))}
	for i, font := range fonts {
		if font == nil {
			return nil, fmt.Errorf("goheadless: SFNT fallback font %d is nil", i)
		}
		if _, err := font.Metrics(); err != nil {
			return nil, fmt.Errorf("goheadless: SFNT fallback font %d: %w", i, err)
		}
		names, err := font.Names()
		if err != nil {
			return nil, fmt.Errorf("goheadless: SFNT fallback font %d names: %w", i, err)
		}
		face := sfntFaceInfo{
			family: names.Family, subfamily: names.Subfamily, postScriptName: names.PostScriptName,
			localFamilyName:     normalizeCSSFontFamilyName(names.Family),
			localFullName:       normalizeCSSFontFamilyName(names.Family + " " + names.Subfamily),
			localPostScriptName: normalizeCSSFontFamilyName(names.PostScriptName),
			weight:              400, stretch: 200, stretchMin: 200, stretchMax: 200, style: "normal",
		}
		hasOS2StyleSelection := false
		if os2, ok := font.Table("OS/2"); ok {
			if len(os2) >= 4 {
				widthClass := int(binary.BigEndian.Uint16(os2[2:4]))
				if widthClass >= 1 && widthClass <= 9 {
					face.stretch = [...]int{0, 100, 125, 150, 175, 200, 225, 250, 300, 400}[widthClass]
					face.stretchMin, face.stretchMax = face.stretch, face.stretch
				}
			}
			if len(os2) >= 6 {
				weight := int(binary.BigEndian.Uint16(os2[4:6]))
				if weight >= 1 && weight <= 1000 {
					face.weight = weight
				}
			}
			if len(os2) >= 64 {
				selection := binary.BigEndian.Uint16(os2[62:64])
				switch {
				case selection&0x0200 != 0: // OS/2 fsSelection OBLIQUE.
					face.style = "oblique"
					face.styleAngleMin, face.styleAngleMax = sfntObliqueAngle(font)
					hasOS2StyleSelection = true
				case selection&0x0001 != 0: // OS/2 fsSelection ITALIC.
					face.style = "italic"
					hasOS2StyleSelection = true
				}
			}
		}
		// Resolve static style metadata before adding variable-axis capabilities.
		// Otherwise a subfamily-name fallback such as "Italic" can leave the
		// initial normal flag set and incorrectly make the face match upright text.
		if !hasOS2StyleSelection {
			sfntApplySubfamilyStyleFallback(&face, font)
		}
		sfntSetFaceStyleCapabilities(&face)
		axes, err := font.VariationAxes()
		if err != nil {
			return nil, fmt.Errorf("goheadless: SFNT fallback font %d variation axes: %w", i, err)
		}
		hasItalicAxis, hasSlantAxis := false, false
		italicSupportsUpright, italicSupportsItalic := false, false
		slantSupportsUpright, slantSupportsOblique := false, false
		for _, axis := range axes {
			switch axis.Tag {
			case "wght":
				minimum := int(math.Round(axis.MinValue))
				maximum := int(math.Round(axis.MaxValue))
				if minimum >= 1 && maximum <= 1000 && maximum >= minimum {
					face.weightMin, face.weightMax = minimum, maximum
					face.weightMinExact, face.weightMaxExact = axis.MinValue, axis.MaxValue
					face.weight = int(math.Round(axis.DefaultValue))
				}
			case "wdth":
				if axis.MinValue >= 0 && axis.MaxValue >= axis.MinValue {
					face.stretchMin = cssFontStretchCompatibilityValue(axis.MinValue)
					face.stretchMax = cssFontStretchCompatibilityValue(axis.MaxValue)
					face.stretchMinExact, face.stretchMaxExact = axis.MinValue, axis.MaxValue
					face.stretchRangeExact = true
					face.stretch = cssFontStretchCompatibilityValue(axis.DefaultValue)
				}
			case "ital":
				hasItalicAxis = true
				italicSupportsUpright = axis.MinValue <= 0 && axis.MaxValue >= 0
				italicSupportsItalic = axis.MinValue <= 1 && axis.MaxValue >= 1
			case "slnt":
				hasSlantAxis = true
				slantSupportsUpright = axis.MinValue <= 0 && axis.MaxValue >= 0
				slantSupportsOblique = axis.MinValue < 0 || axis.MaxValue > 0
				if slantSupportsOblique {
					face.styleAngleMin = -axis.MaxValue
					face.styleAngleMax = -axis.MinValue
				}
			}
		}
		// A requested style must be reachable while every other style axis is
		// held at its neutral coordinate. Evaluate capabilities after reading
		// all axes so fvar record order cannot change the result.
		if hasItalicAxis || hasSlantAxis {
			face.styleNormal = (!hasItalicAxis || italicSupportsUpright) &&
				(!hasSlantAxis || slantSupportsUpright)
		}
		if hasItalicAxis {
			face.styleItalic = italicSupportsItalic &&
				(!hasSlantAxis || slantSupportsUpright)
		}
		if hasSlantAxis {
			face.styleOblique = slantSupportsOblique &&
				(!hasItalicAxis || italicSupportsUpright)
		}
		if face.styleNormal {
			face.style = "normal"
		} else if face.styleItalic {
			face.style = "italic"
		} else if face.styleOblique {
			face.style = "oblique"
		}
		if face.weightMin == 0 && face.weightMax == 0 {
			face.weightMin, face.weightMax = face.weight, face.weight
		}
		if face.weightMinExact == 0 && face.weightMaxExact == 0 {
			face.weightMinExact, face.weightMaxExact = float64(face.weightMin), float64(face.weightMax)
		}
		if !face.stretchRangeExact {
			face.stretchMinExact, face.stretchMaxExact = float64(face.stretchMin)/2, float64(face.stretchMax)/2
		}
		face.genericFamily = sfntGenericFamily(font)
		set.fonts[i] = font
		set.faces[i] = face
	}
	set.localNames = make(map[string]int, len(set.faces)*3)
	for i, face := range set.faces {
		for _, name := range []string{face.localFamilyName, face.localFullName, face.localPostScriptName} {
			if name == "" {
				continue
			}
			key := strings.ToLower(name)
			if _, exists := set.localNames[key]; !exists {
				// Keep the first configured font when aliases collide, matching
				// the ordered linear scan used by local() resolution.
				set.localNames[key] = i
			}
		}
	}
	return set, nil
}

// localFont resolves a configured local() name to the earliest matching face.
// The index is immutable after construction and is safe for concurrent reads.
func (s *SFNTFontSet) localFont(name string) *FontContainer {
	if s == nil || len(s.fonts) == 0 || len(s.faces) != len(s.fonts) {
		return nil
	}
	key := strings.ToLower(normalizeCSSFontFamilyName(name))
	if key == "" {
		return nil
	}
	index, ok := s.localNames[key]
	if ok && index >= 0 && index < len(s.fonts) {
		face := s.faces[index]
		if strings.EqualFold(name, face.localFamilyName) ||
			(face.localFullName != "" && strings.EqualFold(name, face.localFullName)) ||
			(face.localPostScriptName != "" && strings.EqualFold(name, face.localPostScriptName)) {
			return s.fonts[index]
		}
	}
	// strings.ToLower is a fast index key, but EqualFold also recognizes
	// Unicode simple-fold pairs whose lowercase spellings differ (for example,
	// the long s). Retain the old matching semantics for those uncommon names.
	for i, face := range s.faces {
		if i >= len(s.fonts) || s.fonts[i] == nil {
			continue
		}
		if strings.EqualFold(name, face.localFamilyName) ||
			(face.localFullName != "" && strings.EqualFold(name, face.localFullName)) ||
			(face.localPostScriptName != "" && strings.EqualFold(name, face.localPostScriptName)) {
			return s.fonts[i]
		}
	}
	return nil
}

// fontForText selects the first candidate that covers the complete fragment.
func (s *SFNTFontSet) fontForText(text string) (*FontContainer, error) {
	if s == nil || len(s.fonts) == 0 {
		return nil, errors.New("goheadless: SFNT font set is not initialized")
	}
	return SelectSFNTFont(text, s.fonts)
}

// ShapeText implements TextShaper with ordered per-grapheme fallback.
// sfntVariationCoordinatesForStyle maps CSS font-stretch to the OpenType
// variable-font width axis when the font exposes a "wdth" axis. Explicit axis
// coordinates always take precedence over the CSS-derived value.
func cloneSFNTVariationCoordinates(coordinates map[string]float64) map[string]float64 {
	if coordinates == nil {
		return nil
	}
	cloned := make(map[string]float64, len(coordinates))
	for tag, value := range coordinates {
		cloned[tag] = value
	}
	return cloned
}

func parseCSSFontVariationSettings(value string) (map[string]float64, error) {
	value = trimCSSWhitespace(removeCSSComments(value))
	if strings.EqualFold(value, "normal") {
		return nil, nil
	}
	// TextStyle is also constructed directly by public callers; its zero
	// value represents the CSS initial value (normal), not an invalid token.
	if value == "" {
		return nil, nil
	}
	settings := make(map[string]float64)
	for _, component := range splitCSS(value, ',') {
		component = trimCSSWhitespace(component)
		if len(component) < 2 || (component[0] != '\'' && component[0] != '"') {
			return nil, errors.New("goheadless: font-variation-settings axis tag must be quoted")
		}
		quote := component[0]
		end := -1
		for i := 1; i < len(component); i++ {
			if component[i] == '\\' {
				i++
				continue
			}
			if component[i] == quote {
				end = i
				break
			}
		}
		if end < 0 {
			return nil, errors.New("goheadless: unterminated font-variation-settings axis tag")
		}
		tag, ok := decodeCSSString(component[1:end])
		if !ok || len(tag) != 4 {
			return nil, errors.New("goheadless: font-variation-settings axis tag must contain four characters")
		}
		for i := 0; i < len(tag); i++ {
			if tag[i] < 0x20 || tag[i] > 0x7e {
				return nil, errors.New("goheadless: invalid font-variation-settings axis tag")
			}
		}
		number := trimCSSWhitespace(component[end+1:])
		if number == "" {
			return nil, errors.New("goheadless: missing font-variation-settings coordinate")
		}
		coordinate, err := strconv.ParseFloat(number, 64)
		if err != nil || math.IsNaN(coordinate) || math.IsInf(coordinate, 0) {
			return nil, errors.New("goheadless: invalid font-variation-settings coordinate")
		}
		settings[tag] = coordinate
	}
	if len(settings) == 0 {
		return nil, errors.New("goheadless: no font-variation-settings axes")
	}
	return settings, nil
}

func sfntVariationCoordinatesForStyle(font *FontContainer, style TextStyle, coordinates map[string]float64) (map[string]float64, error) {
	cssSettings, settingsErr := parseCSSFontVariationSettings(style.FontVariationSettings)
	if settingsErr != nil {
		return nil, settingsErr
	}
	var axes []FontVariationAxis
	var supportedAxes map[string]struct{}
	if font != nil {
		var err error
		axes, err = font.VariationAxes()
		if err != nil {
			return nil, err
		}
		supportedAxes = make(map[string]struct{}, len(axes))
		for _, axis := range axes {
			supportedAxes[axis.Tag] = struct{}{}
		}
	}
	if len(cssSettings) > 0 {
		merged := cloneSFNTVariationCoordinates(coordinates)
		if merged == nil {
			merged = make(map[string]float64, len(cssSettings))
		}
		for tag, coordinate := range cssSettings {
			// CSS variation settings for axes absent from the selected face
			// are ignored. Do not reintroduce them after fallback filtering,
			// where they would otherwise fail NormalizeVariationCoordinates.
			if font != nil {
				if _, supported := supportedAxes[tag]; !supported {
					continue
				}
			}
			if _, explicitlyProvided := merged[tag]; !explicitlyProvided {
				merged[tag] = coordinate
			}
		}
		coordinates = merged
	}
	if font == nil {
		return coordinates, nil
	}
	var widthAxis, weightAxis, italicAxis, slantAxis, opticalSizeAxis *FontVariationAxis
	for i := range axes {
		switch axes[i].Tag {
		case "wdth":
			widthAxis = &axes[i]
		case "wght":
			weightAxis = &axes[i]
		case "ital":
			italicAxis = &axes[i]
		case "slnt":
			slantAxis = &axes[i]
		case "opsz":
			opticalSizeAxis = &axes[i]
		}
	}
	var width, weight, italic, slant, opticalSize float64
	var applyWidth, applyWeight, applyItalic, applySlant, applyOpticalSize bool
	if opticalSizeAxis != nil {
		// CSS optical sizing is enabled by default. OpenType opsz coordinates
		// are expressed in points, while computed CSS font-size is in pixels.
		// An explicit coordinate always wins; "none" leaves the axis at its
		// font-declared default.
		_, explicit := coordinates["opsz"]
		opticalSizing := strings.ToLower(strings.TrimSpace(style.FontOpticalSizing))
		if !explicit && opticalSizing != "none" {
			if size, ok := layoutLengthValue(style.FontSize); ok && size > 0 && !math.IsNaN(size) && !math.IsInf(size, 0) {
				opticalSize = size * 0.75
				opticalSize = math.Max(opticalSizeAxis.MinValue, math.Min(opticalSizeAxis.MaxValue, opticalSize))
				applyOpticalSize = true
			}
		}
	}
	requestedStyle, angleMin, angleMax, styleOK := parseCSSFontStyleDescriptor(style.FontStyle)
	if !styleOK {
		requestedStyle, angleMin, angleMax = "normal", 0, 0
	}
	if italicAxis != nil {
		if _, explicit := coordinates["ital"]; !explicit {
			switch requestedStyle {
			case "italic":
				italic = 1
			case "oblique":
				// CSS font matching may select an italic-only variable face
				// when no oblique-capable face is available. Preserve that
				// fallback in the rendered instance instead of leaving ital=0.
				if slantAxis == nil {
					italic = 1
				}
			}
			italic = math.Max(italicAxis.MinValue, math.Min(italicAxis.MaxValue, italic))
			applyItalic = true
		}
	}
	if slantAxis != nil {
		if _, explicit := coordinates["slnt"]; !explicit {
			switch requestedStyle {
			case "oblique":
				slant = -(angleMin + angleMax) / 2
			case "italic":
				// An slnt-only face is the CSS fallback for italic when no
				// ital axis exists. Use CSS's default oblique angle (14deg).
				if italicAxis == nil {
					slant = -14
				}
			}
			slant = math.Max(slantAxis.MinValue, math.Min(slantAxis.MaxValue, slant))
			applySlant = true
		}
	}
	if widthAxis != nil {
		if _, explicit := coordinates["wdth"]; !explicit {
			width = cssFontStretchCoordinate(style.FontStretch)
			if width < widthAxis.MinValue {
				width = widthAxis.MinValue
			}
			if width > widthAxis.MaxValue {
				width = widthAxis.MaxValue
			}
			applyWidth = true
		}
	}
	if weightAxis != nil {
		if _, explicit := coordinates["wght"]; !explicit {
			weight = cssFontWeightCoordinate(style.FontWeight)
			if weight < weightAxis.MinValue {
				weight = weightAxis.MinValue
			}
			if weight > weightAxis.MaxValue {
				weight = weightAxis.MaxValue
			}
			applyWeight = true
		}
	}
	if !applyWidth && !applyWeight && !applyItalic && !applySlant && !applyOpticalSize {
		return coordinates, nil
	}
	result := make(map[string]float64, len(coordinates)+5)
	for tag, value := range coordinates {
		result[tag] = value
	}
	if applyWidth {
		result["wdth"] = width
	}
	if applyWeight {
		result["wght"] = weight
	}
	if applyItalic {
		result["ital"] = italic
	}
	if applySlant {
		result["slnt"] = slant
	}
	if applyOpticalSize {
		result["opsz"] = opticalSize
	}
	return result, nil
}

// sfntVariationCoordinatesForFont keeps only axes supported by the selected
// face. A font set can contain static and variable faces with different axis
// sets; unsupported settings must not make an otherwise valid fallback run fail.
func sfntVariationCoordinatesForFont(font *FontContainer, coordinates map[string]float64) (map[string]float64, error) {
	if len(coordinates) == 0 {
		return cloneSFNTVariationCoordinates(coordinates), nil
	}
	axes, err := font.VariationAxes()
	if err != nil {
		return nil, err
	}
	supported := make(map[string]struct{}, len(axes))
	for _, axis := range axes {
		supported[axis.Tag] = struct{}{}
	}
	filtered := make(map[string]float64, len(coordinates))
	for tag, value := range coordinates {
		if _, ok := supported[tag]; ok {
			filtered[tag] = value
		}
	}
	if len(filtered) == 0 {
		return nil, nil
	}
	return filtered, nil
}

func (s *SFNTFontSet) ShapeText(text string, style TextStyle) (ShapedText, error) {
	if s == nil || len(s.fonts) == 0 {
		return ShapedText{}, errors.New("goheadless: SFNT font set is not initialized")
	}
	if !utf8.ValidString(text) {
		return ShapedText{}, errors.New("goheadless: invalid UTF-8 text")
	}
	if text == "" {
		shaper := s.shaper
		shaper.Font = s.fonts[0]
		faceCoordinates, err := sfntVariationCoordinatesForFont(shaper.Font, shaper.VariationCoordinates)
		if err != nil {
			return ShapedText{}, err
		}
		coordinates, err := sfntVariationCoordinatesForStyle(shaper.Font, style, faceCoordinates)
		if err != nil {
			return ShapedText{}, err
		}
		shaper.VariationCoordinates = coordinates
		return shaper.ShapeText(text, style)
	}
	graphemes := splitSFNTGraphemeClusters(text)
	orderedFaces := s.fontsForStyle(style)
	type fontRun struct {
		font        *FontContainer
		text        strings.Builder
		forceNotdef bool
	}
	runs := make([]fontRun, 0, len(graphemes))
	for _, grapheme := range graphemes {
		candidates := make([]*FontContainer, 0, len(orderedFaces))
		for _, faceIndex := range orderedFaces {
			if s.faceAllowedForGrapheme(faceIndex, grapheme) {
				candidates = append(candidates, s.fonts[faceIndex])
			}
		}
		font, err := SelectSFNTFont(grapheme, candidates)
		forceNotdef := false
		if err != nil {
			if !errors.Is(err, errNoSFNTFontCoversText) {
				return ShapedText{}, fmt.Errorf("goheadless: select font for grapheme %q: %w", grapheme, err)
			}
			// CSS unicode-range can exclude a grapheme from every registered
			// face. Preserve the run, but explicitly request glyph zero: shaping
			// the original scalar against the last face would incorrectly emit
			// its normal cmap glyph even though that face is ineligible.
			forceNotdef = true
			if len(candidates) > 0 {
				font = candidates[len(candidates)-1]
			} else {
				font = s.fonts[len(s.fonts)-1]
			}
		}
		// Keep each last-resort grapheme isolated. A normal shaping run may
		// combine adjacent source clusters through GSUB; that is not valid for
		// a unicode-range exclusion, which must produce a deterministic .notdef
		// for each excluded grapheme.
		if forceNotdef || len(runs) == 0 || runs[len(runs)-1].font != font || runs[len(runs)-1].forceNotdef != forceNotdef {
			runs = append(runs, fontRun{font: font, forceNotdef: forceNotdef})
		}
		runs[len(runs)-1].text.WriteString(grapheme)
	}
	var result ShapedText
	for _, run := range runs {
		shaper := s.shaper
		shaper.Font = run.font
		faceCoordinates, coordinateErr := sfntVariationCoordinatesForFont(run.font, shaper.VariationCoordinates)
		if coordinateErr != nil {
			return ShapedText{}, coordinateErr
		}
		coordinates, coordinateErr := sfntVariationCoordinatesForStyle(run.font, style, faceCoordinates)
		if coordinateErr != nil {
			return ShapedText{}, coordinateErr
		}
		shaper.VariationCoordinates = coordinates
		shapeInput := run.text.String()
		if run.forceNotdef {
			// An empty shaping pass supplies this face's metrics without
			// running cmap, GSUB, or GPOS on a grapheme that is ineligible.
			shapeInput = ""
		}
		shaped, err := shaper.ShapeText(shapeInput, style)
		if err != nil {
			return ShapedText{}, err
		}
		if run.forceNotdef {
			size, ok := layoutLengthValue(style.FontSize)
			if !ok || size <= 0 || math.IsNaN(size) || math.IsInf(size, 0) {
				return ShapedText{}, errors.New("goheadless: invalid font size for last-resort glyph")
			}
			metrics, metricsErr := run.font.Metrics()
			if metricsErr != nil {
				return ShapedText{}, metricsErr
			}
			notdefAdvance, _, metricsErr := run.font.GlyphHorizontalMetricsWithVariations(0, coordinates)
			if metricsErr != nil {
				return ShapedText{}, metricsErr
			}
			advance := float64(notdefAdvance) * size / float64(metrics.UnitsPerEm)
			// Discard cmap/GSUB/GPOS output for this excluded grapheme.
			// Keeping one source cluster with glyph zero prevents ligatures or
			// mark positioning from changing the last-resort glyph identity.
			shaped.Clusters = []ShapedCluster{{
				Text:                 run.text.String(),
				Advance:              advance,
				GlyphID:              0,
				HasGlyph:             true,
				Font:                 run.font,
				VariationCoordinates: cloneSFNTVariationCoordinates(coordinates),
			}}
		}
		result.Ascent = math.Max(result.Ascent, shaped.Ascent)
		result.Descent = math.Max(result.Descent, shaped.Descent)
		result.LineGap = math.Max(result.LineGap, shaped.LineGap)
		for i := range shaped.Clusters {
			shaped.Clusters[i].Font = run.font
			shaped.Clusters[i].VariationCoordinates = cloneSFNTVariationCoordinates(coordinates)
		}
		result.Clusters = append(result.Clusters, shaped.Clusters...)
	}
	if err := ValidateShapedText(text, result); err != nil {
		return ShapedText{}, err
	}
	return result, nil
}

// splitSFNTGraphemeClusters keeps combining sequences, variation selectors,
// emoji modifiers and tag characters, ZWJ sequences, CRLF pairs, flag pairs,
// Hangul syllable sequences and prepend characters intact. It implements the
// high-value extended-grapheme rules needed by font fallback, not every
// property and boundary rule in the Unicode grapheme-break algorithm.
func splitSFNTGraphemeClusters(text string) []string {
	runes := []rune(text)
	if len(runes) == 0 {
		return nil
	}
	clusters := make([]string, 0, len(runes))
	start := 0
	regionalCount := 0
	if isRegionalIndicator(runes[0]) {
		regionalCount = 1
	}
	for i := 1; i < len(runes); i++ {
		prev, current := runes[i-1], runes[i]
		prevClass, currentClass := hangulGraphemeClass(prev), hangulGraphemeClass(current)
		attach := false
		if prev == '\r' && current == '\n' {
			// GB3: CR and LF form one cluster even though both are controls.
			attach = true
		} else if !isSFNTGraphemeControl(prev) && prev != '\r' && prev != '\n' &&
			!isSFNTGraphemeControl(current) && current != '\r' && current != '\n' {
			// GB4/GB5: controls form standalone clusters. CR/LF are handled
			// explicitly above because their GCB values are CR and LF, not Control.
			attach = current == '\u200d' || isExtendedPictographicZWJSequence(runes, i) ||
				(isSFNTGraphemeExtend(current) || isSFNTGraphemeSpacingMark(current)) || isSFNTGraphemePrepend(prev) ||
				isIndicConjunctBoundary(runes, i) ||
				(prevClass == hangulGraphemeL && (currentClass == hangulGraphemeL ||
					currentClass == hangulGraphemeV || currentClass == hangulGraphemeLV ||
					currentClass == hangulGraphemeLVT)) ||
				((prevClass == hangulGraphemeLV || prevClass == hangulGraphemeV) &&
					(currentClass == hangulGraphemeV || currentClass == hangulGraphemeT)) ||
				((prevClass == hangulGraphemeLVT || prevClass == hangulGraphemeT) &&
					currentClass == hangulGraphemeT)
		}
		if isRegionalIndicator(current) {
			if isRegionalIndicator(prev) && regionalCount%2 == 1 {
				attach = true
			}
			regionalCount++
		} else {
			// GB12/GB13 count only immediately consecutive Regional_Indicator
			// scalars. An Extend or ZWJ may stay in the current grapheme, but it
			// still terminates the RI run used to pair the next indicator.
			regionalCount = 0
		}
		if !attach {
			clusters = append(clusters, string(runes[start:i]))
			start = i
		}
	}
	clusters = append(clusters, string(runes[start:]))
	return clusters
}

// isIndicConjunctBoundary implements the GB9c linker-consonant pattern
// used by common Indic scripts. It scans the Extend/Linker run immediately
// before the current consonant and requires both a linker and a preceding
// consonant, so unrelated combining sequences do not merge across letters.
func isIndicConjunctBoundary(runes []rune, current int) bool {
	if current <= 0 || current >= len(runes) || !isIndicConsonant(runes[current]) {
		return false
	}
	seenLinker := false
	for i := current - 1; i >= 0; i-- {
		r := runes[i]
		if isIndicConjunctLinker(r) {
			seenLinker = true
			continue
		}
		if isIndicConjunctExtend(r) {
			continue
		}
		return seenLinker && isIndicConsonant(r)
	}
	return false
}

// indicConsonantRanges is generated from Unicode 17.0.0
// DerivedCoreProperties.txt (Indic_Conjunct_Break=Consonant).
var indicConsonantRanges = [...]sfntUnicodeRange{
	{0x915, 0x939},
	{0x958, 0x95f},
	{0x978, 0x97f},
	{0x995, 0x9a8},
	{0x9aa, 0x9b0},
	{0x9b2, 0x9b2},
	{0x9b6, 0x9b9},
	{0x9dc, 0x9dd},
	{0x9df, 0x9df},
	{0x9f0, 0x9f1},
	{0xa95, 0xaa8},
	{0xaaa, 0xab0},
	{0xab2, 0xab3},
	{0xab5, 0xab9},
	{0xaf9, 0xaf9},
	{0xb15, 0xb28},
	{0xb2a, 0xb30},
	{0xb32, 0xb33},
	{0xb35, 0xb39},
	{0xb5c, 0xb5d},
	{0xb5f, 0xb5f},
	{0xb71, 0xb71},
	{0xc15, 0xc28},
	{0xc2a, 0xc39},
	{0xc58, 0xc5a},
	{0xd15, 0xd3a},
	{0x1000, 0x102a},
	{0x103f, 0x103f},
	{0x1050, 0x1055},
	{0x105a, 0x105d},
	{0x1061, 0x1061},
	{0x1065, 0x1066},
	{0x106e, 0x1070},
	{0x1075, 0x1081},
	{0x108e, 0x108e},
	{0x1780, 0x17b3},
	{0x1a20, 0x1a54},
	{0x1b0b, 0x1b0c},
	{0x1b13, 0x1b33},
	{0x1b45, 0x1b4c},
	{0x1b83, 0x1ba0},
	{0x1bae, 0x1baf},
	{0x1bbb, 0x1bbd},
	{0xa989, 0xa98b},
	{0xa98f, 0xa9b2},
	{0xa9e0, 0xa9e4},
	{0xa9e7, 0xa9ef},
	{0xa9fa, 0xa9fe},
	{0xaa60, 0xaa6f},
	{0xaa71, 0xaa73},
	{0xaa7a, 0xaa7a},
	{0xaa7e, 0xaa7f},
	{0xaae0, 0xaaea},
	{0xabc0, 0xabda},
	{0x10a00, 0x10a00},
	{0x10a10, 0x10a13},
	{0x10a15, 0x10a17},
	{0x10a19, 0x10a35},
	{0x11103, 0x11126},
	{0x11144, 0x11144},
	{0x11147, 0x11147},
	{0x11380, 0x11389},
	{0x1138b, 0x1138b},
	{0x1138e, 0x1138e},
	{0x11390, 0x113b5},
	{0x11900, 0x11906},
	{0x11909, 0x11909},
	{0x1190c, 0x11913},
	{0x11915, 0x11916},
	{0x11918, 0x1192f},
	{0x11a00, 0x11a00},
	{0x11a0b, 0x11a32},
	{0x11a50, 0x11a50},
	{0x11a5c, 0x11a83},
	{0x11f04, 0x11f10},
	{0x11f12, 0x11f33},
}

func isIndicConsonant(r rune) bool {
	i := sort.Search(len(indicConsonantRanges), func(i int) bool {
		return indicConsonantRanges[i].last >= r
	})
	return i < len(indicConsonantRanges) && indicConsonantRanges[i].first <= r
}

// indicConjunctExtendRanges is generated from Unicode 17.0.0
// DerivedCoreProperties.txt (Indic_Conjunct_Break=Extend).
var indicConjunctExtendRanges = [...]sfntUnicodeRange{
	{0x300, 0x36f},
	{0x483, 0x487},
	{0x488, 0x489},
	{0x591, 0x5bd},
	{0x5bf, 0x5bf},
	{0x5c1, 0x5c2},
	{0x5c4, 0x5c5},
	{0x5c7, 0x5c7},
	{0x610, 0x61a},
	{0x64b, 0x65f},
	{0x670, 0x670},
	{0x6d6, 0x6dc},
	{0x6df, 0x6e4},
	{0x6e7, 0x6e8},
	{0x6ea, 0x6ed},
	{0x711, 0x711},
	{0x730, 0x74a},
	{0x7a6, 0x7b0},
	{0x7eb, 0x7f3},
	{0x7fd, 0x7fd},
	{0x816, 0x819},
	{0x81b, 0x823},
	{0x825, 0x827},
	{0x829, 0x82d},
	{0x859, 0x85b},
	{0x897, 0x89f},
	{0x8ca, 0x8e1},
	{0x8e3, 0x902},
	{0x93a, 0x93a},
	{0x93c, 0x93c},
	{0x941, 0x948},
	{0x951, 0x957},
	{0x962, 0x963},
	{0x981, 0x981},
	{0x9bc, 0x9bc},
	{0x9be, 0x9be},
	{0x9c1, 0x9c4},
	{0x9d7, 0x9d7},
	{0x9e2, 0x9e3},
	{0x9fe, 0x9fe},
	{0xa01, 0xa02},
	{0xa3c, 0xa3c},
	{0xa41, 0xa42},
	{0xa47, 0xa48},
	{0xa4b, 0xa4d},
	{0xa51, 0xa51},
	{0xa70, 0xa71},
	{0xa75, 0xa75},
	{0xa81, 0xa82},
	{0xabc, 0xabc},
	{0xac1, 0xac5},
	{0xac7, 0xac8},
	{0xae2, 0xae3},
	{0xafa, 0xaff},
	{0xb01, 0xb01},
	{0xb3c, 0xb3c},
	{0xb3e, 0xb3e},
	{0xb3f, 0xb3f},
	{0xb41, 0xb44},
	{0xb55, 0xb56},
	{0xb57, 0xb57},
	{0xb62, 0xb63},
	{0xb82, 0xb82},
	{0xbbe, 0xbbe},
	{0xbc0, 0xbc0},
	{0xbcd, 0xbcd},
	{0xbd7, 0xbd7},
	{0xc00, 0xc00},
	{0xc04, 0xc04},
	{0xc3c, 0xc3c},
	{0xc3e, 0xc40},
	{0xc46, 0xc48},
	{0xc4a, 0xc4c},
	{0xc55, 0xc56},
	{0xc62, 0xc63},
	{0xc81, 0xc81},
	{0xcbc, 0xcbc},
	{0xcbf, 0xcbf},
	{0xcc0, 0xcc0},
	{0xcc2, 0xcc2},
	{0xcc6, 0xcc6},
	{0xcc7, 0xcc8},
	{0xcca, 0xccb},
	{0xccc, 0xccd},
	{0xcd5, 0xcd6},
	{0xce2, 0xce3},
	{0xd00, 0xd01},
	{0xd3b, 0xd3c},
	{0xd3e, 0xd3e},
	{0xd41, 0xd44},
	{0xd57, 0xd57},
	{0xd62, 0xd63},
	{0xd81, 0xd81},
	{0xdca, 0xdca},
	{0xdcf, 0xdcf},
	{0xdd2, 0xdd4},
	{0xdd6, 0xdd6},
	{0xddf, 0xddf},
	{0xe31, 0xe31},
	{0xe34, 0xe3a},
	{0xe47, 0xe4e},
	{0xeb1, 0xeb1},
	{0xeb4, 0xebc},
	{0xec8, 0xece},
	{0xf18, 0xf19},
	{0xf35, 0xf35},
	{0xf37, 0xf37},
	{0xf39, 0xf39},
	{0xf71, 0xf7e},
	{0xf80, 0xf84},
	{0xf86, 0xf87},
	{0xf8d, 0xf97},
	{0xf99, 0xfbc},
	{0xfc6, 0xfc6},
	{0x102d, 0x1030},
	{0x1032, 0x1037},
	{0x103a, 0x103a},
	{0x103d, 0x103e},
	{0x1058, 0x1059},
	{0x105e, 0x1060},
	{0x1071, 0x1074},
	{0x1082, 0x1082},
	{0x1085, 0x1086},
	{0x108d, 0x108d},
	{0x109d, 0x109d},
	{0x135d, 0x135f},
	{0x1712, 0x1714},
	{0x1715, 0x1715},
	{0x1732, 0x1733},
	{0x1734, 0x1734},
	{0x1752, 0x1753},
	{0x1772, 0x1773},
	{0x17b4, 0x17b5},
	{0x17b7, 0x17bd},
	{0x17c6, 0x17c6},
	{0x17c9, 0x17d1},
	{0x17d3, 0x17d3},
	{0x17dd, 0x17dd},
	{0x180b, 0x180d},
	{0x180f, 0x180f},
	{0x1885, 0x1886},
	{0x18a9, 0x18a9},
	{0x1920, 0x1922},
	{0x1927, 0x1928},
	{0x1932, 0x1932},
	{0x1939, 0x193b},
	{0x1a17, 0x1a18},
	{0x1a1b, 0x1a1b},
	{0x1a56, 0x1a56},
	{0x1a58, 0x1a5e},
	{0x1a62, 0x1a62},
	{0x1a65, 0x1a6c},
	{0x1a73, 0x1a7c},
	{0x1a7f, 0x1a7f},
	{0x1ab0, 0x1abd},
	{0x1abe, 0x1abe},
	{0x1abf, 0x1add},
	{0x1ae0, 0x1aeb},
	{0x1b00, 0x1b03},
	{0x1b34, 0x1b34},
	{0x1b35, 0x1b35},
	{0x1b36, 0x1b3a},
	{0x1b3b, 0x1b3b},
	{0x1b3c, 0x1b3c},
	{0x1b3d, 0x1b3d},
	{0x1b42, 0x1b42},
	{0x1b43, 0x1b43},
	{0x1b6b, 0x1b73},
	{0x1b80, 0x1b81},
	{0x1ba2, 0x1ba5},
	{0x1ba8, 0x1ba9},
	{0x1baa, 0x1baa},
	{0x1bac, 0x1bad},
	{0x1be6, 0x1be6},
	{0x1be8, 0x1be9},
	{0x1bed, 0x1bed},
	{0x1bef, 0x1bf1},
	{0x1bf2, 0x1bf3},
	{0x1c2c, 0x1c33},
	{0x1c36, 0x1c37},
	{0x1cd0, 0x1cd2},
	{0x1cd4, 0x1ce0},
	{0x1ce2, 0x1ce8},
	{0x1ced, 0x1ced},
	{0x1cf4, 0x1cf4},
	{0x1cf8, 0x1cf9},
	{0x1dc0, 0x1dff},
	{0x200d, 0x200d},
	{0x20d0, 0x20dc},
	{0x20dd, 0x20e0},
	{0x20e1, 0x20e1},
	{0x20e2, 0x20e4},
	{0x20e5, 0x20f0},
	{0x2cef, 0x2cf1},
	{0x2d7f, 0x2d7f},
	{0x2de0, 0x2dff},
	{0x302a, 0x302d},
	{0x302e, 0x302f},
	{0x3099, 0x309a},
	{0xa66f, 0xa66f},
	{0xa670, 0xa672},
	{0xa674, 0xa67d},
	{0xa69e, 0xa69f},
	{0xa6f0, 0xa6f1},
	{0xa802, 0xa802},
	{0xa806, 0xa806},
	{0xa80b, 0xa80b},
	{0xa825, 0xa826},
	{0xa82c, 0xa82c},
	{0xa8c4, 0xa8c5},
	{0xa8e0, 0xa8f1},
	{0xa8ff, 0xa8ff},
	{0xa926, 0xa92d},
	{0xa947, 0xa951},
	{0xa953, 0xa953},
	{0xa980, 0xa982},
	{0xa9b3, 0xa9b3},
	{0xa9b6, 0xa9b9},
	{0xa9bc, 0xa9bd},
	{0xa9e5, 0xa9e5},
	{0xaa29, 0xaa2e},
	{0xaa31, 0xaa32},
	{0xaa35, 0xaa36},
	{0xaa43, 0xaa43},
	{0xaa4c, 0xaa4c},
	{0xaa7c, 0xaa7c},
	{0xaab0, 0xaab0},
	{0xaab2, 0xaab4},
	{0xaab7, 0xaab8},
	{0xaabe, 0xaabf},
	{0xaac1, 0xaac1},
	{0xaaec, 0xaaed},
	{0xabe5, 0xabe5},
	{0xabe8, 0xabe8},
	{0xabed, 0xabed},
	{0xfb1e, 0xfb1e},
	{0xfe00, 0xfe0f},
	{0xfe20, 0xfe2f},
	{0xff9e, 0xff9f},
	{0x101fd, 0x101fd},
	{0x102e0, 0x102e0},
	{0x10376, 0x1037a},
	{0x10a01, 0x10a03},
	{0x10a05, 0x10a06},
	{0x10a0c, 0x10a0f},
	{0x10a38, 0x10a3a},
	{0x10ae5, 0x10ae6},
	{0x10d24, 0x10d27},
	{0x10d69, 0x10d6d},
	{0x10eab, 0x10eac},
	{0x10efa, 0x10eff},
	{0x10f46, 0x10f50},
	{0x10f82, 0x10f85},
	{0x11001, 0x11001},
	{0x11038, 0x11046},
	{0x11070, 0x11070},
	{0x11073, 0x11074},
	{0x1107f, 0x11081},
	{0x110b3, 0x110b6},
	{0x110b9, 0x110ba},
	{0x110c2, 0x110c2},
	{0x11100, 0x11102},
	{0x11127, 0x1112b},
	{0x1112d, 0x11132},
	{0x11134, 0x11134},
	{0x11173, 0x11173},
	{0x11180, 0x11181},
	{0x111b6, 0x111be},
	{0x111c0, 0x111c0},
	{0x111c9, 0x111cc},
	{0x111cf, 0x111cf},
	{0x1122f, 0x11231},
	{0x11234, 0x11234},
	{0x11235, 0x11235},
	{0x11236, 0x11237},
	{0x1123e, 0x1123e},
	{0x11241, 0x11241},
	{0x112df, 0x112df},
	{0x112e3, 0x112ea},
	{0x11300, 0x11301},
	{0x1133b, 0x1133c},
	{0x1133e, 0x1133e},
	{0x11340, 0x11340},
	{0x1134d, 0x1134d},
	{0x11357, 0x11357},
	{0x11366, 0x1136c},
	{0x11370, 0x11374},
	{0x113b8, 0x113b8},
	{0x113bb, 0x113c0},
	{0x113c2, 0x113c2},
	{0x113c5, 0x113c5},
	{0x113c7, 0x113c9},
	{0x113ce, 0x113ce},
	{0x113cf, 0x113cf},
	{0x113d2, 0x113d2},
	{0x113e1, 0x113e2},
	{0x11438, 0x1143f},
	{0x11442, 0x11444},
	{0x11446, 0x11446},
	{0x1145e, 0x1145e},
	{0x114b0, 0x114b0},
	{0x114b3, 0x114b8},
	{0x114ba, 0x114ba},
	{0x114bd, 0x114bd},
	{0x114bf, 0x114c0},
	{0x114c2, 0x114c3},
	{0x115af, 0x115af},
	{0x115b2, 0x115b5},
	{0x115bc, 0x115bd},
	{0x115bf, 0x115c0},
	{0x115dc, 0x115dd},
	{0x11633, 0x1163a},
	{0x1163d, 0x1163d},
	{0x1163f, 0x11640},
	{0x116ab, 0x116ab},
	{0x116ad, 0x116ad},
	{0x116b0, 0x116b5},
	{0x116b6, 0x116b6},
	{0x116b7, 0x116b7},
	{0x1171d, 0x1171d},
	{0x1171f, 0x1171f},
	{0x11722, 0x11725},
	{0x11727, 0x1172b},
	{0x1182f, 0x11837},
	{0x11839, 0x1183a},
	{0x11930, 0x11930},
	{0x1193b, 0x1193c},
	{0x1193d, 0x1193d},
	{0x11943, 0x11943},
	{0x119d4, 0x119d7},
	{0x119da, 0x119db},
	{0x119e0, 0x119e0},
	{0x11a01, 0x11a0a},
	{0x11a33, 0x11a38},
	{0x11a3b, 0x11a3e},
	{0x11a51, 0x11a56},
	{0x11a59, 0x11a5b},
	{0x11a8a, 0x11a96},
	{0x11a98, 0x11a98},
	{0x11b60, 0x11b60},
	{0x11b62, 0x11b64},
	{0x11b66, 0x11b66},
	{0x11c30, 0x11c36},
	{0x11c38, 0x11c3d},
	{0x11c3f, 0x11c3f},
	{0x11c92, 0x11ca7},
	{0x11caa, 0x11cb0},
	{0x11cb2, 0x11cb3},
	{0x11cb5, 0x11cb6},
	{0x11d31, 0x11d36},
	{0x11d3a, 0x11d3a},
	{0x11d3c, 0x11d3d},
	{0x11d3f, 0x11d45},
	{0x11d47, 0x11d47},
	{0x11d90, 0x11d91},
	{0x11d95, 0x11d95},
	{0x11d97, 0x11d97},
	{0x11ef3, 0x11ef4},
	{0x11f00, 0x11f01},
	{0x11f36, 0x11f3a},
	{0x11f40, 0x11f40},
	{0x11f41, 0x11f41},
	{0x11f5a, 0x11f5a},
	{0x13440, 0x13440},
	{0x13447, 0x13455},
	{0x1611e, 0x16129},
	{0x1612d, 0x1612f},
	{0x16af0, 0x16af4},
	{0x16b30, 0x16b36},
	{0x16f4f, 0x16f4f},
	{0x16f8f, 0x16f92},
	{0x16fe4, 0x16fe4},
	{0x16ff0, 0x16ff1},
	{0x1bc9d, 0x1bc9e},
	{0x1cf00, 0x1cf2d},
	{0x1cf30, 0x1cf46},
	{0x1d165, 0x1d166},
	{0x1d167, 0x1d169},
	{0x1d16d, 0x1d172},
	{0x1d17b, 0x1d182},
	{0x1d185, 0x1d18b},
	{0x1d1aa, 0x1d1ad},
	{0x1d242, 0x1d244},
	{0x1da00, 0x1da36},
	{0x1da3b, 0x1da6c},
	{0x1da75, 0x1da75},
	{0x1da84, 0x1da84},
	{0x1da9b, 0x1da9f},
	{0x1daa1, 0x1daaf},
	{0x1e000, 0x1e006},
	{0x1e008, 0x1e018},
	{0x1e01b, 0x1e021},
	{0x1e023, 0x1e024},
	{0x1e026, 0x1e02a},
	{0x1e08f, 0x1e08f},
	{0x1e130, 0x1e136},
	{0x1e2ae, 0x1e2ae},
	{0x1e2ec, 0x1e2ef},
	{0x1e4ec, 0x1e4ef},
	{0x1e5ee, 0x1e5ef},
	{0x1e6e3, 0x1e6e3},
	{0x1e6e6, 0x1e6e6},
	{0x1e6ee, 0x1e6ef},
	{0x1e6f5, 0x1e6f5},
	{0x1e8d0, 0x1e8d6},
	{0x1e944, 0x1e94a},
	{0x1f3fb, 0x1f3ff},
	{0xe0020, 0xe007f},
	{0xe0100, 0xe01ef},
}

func isIndicConjunctExtend(r rune) bool {
	i := sort.Search(len(indicConjunctExtendRanges), func(i int) bool {
		return indicConjunctExtendRanges[i].last >= r
	})
	return i < len(indicConjunctExtendRanges) && indicConjunctExtendRanges[i].first <= r
}

func isIndicConjunctLinker(r rune) bool {
	switch r {
	case 0x094d, 0x09cd, 0x0acd, 0x0b4d, 0x0c4d, 0x0d4d,
		0x1039, 0x17d2, 0x1a60, 0x1b44, 0x1bab, 0xa9c0,
		0xaaf6, 0x10a3f, 0x11133, 0x113d0, 0x1193e, 0x11a47,
		0x11a99, 0x11f42:
		return true
	default:
		return false
	}
}

// graphemeControlRanges is the Unicode 17.0.0 Grapheme_Cluster_Break=Control
// property. It is kept separate from General_Category because GCB is the
// normative property used by UAX #29 and includes reserved code points.
var graphemeControlRanges = [...]sfntUnicodeRange{
	{0x0000, 0x0009}, {0x000b, 0x000c}, {0x000e, 0x001f}, {0x007f, 0x009f},
	{0x00ad, 0x00ad}, {0x061c, 0x061c}, {0x180e, 0x180e}, {0x200b, 0x200b},
	{0x200e, 0x200f}, {0x2028, 0x2028}, {0x2029, 0x2029}, {0x202a, 0x202e},
	{0x2060, 0x2064}, {0x2065, 0x2065}, {0x2066, 0x206f}, {0xfeff, 0xfeff},
	{0xfff0, 0xfff8}, {0xfff9, 0xfffb}, {0x13430, 0x1343f}, {0x1bca0, 0x1bca3},
	{0x1d173, 0x1d17a}, {0xe0000, 0xe0000}, {0xe0001, 0xe0001},
	{0xe0002, 0xe001f}, {0xe0080, 0xe00ff}, {0xe01f0, 0xe0fff},
}

func isSFNTGraphemeControl(r rune) bool {
	i := sort.Search(len(graphemeControlRanges), func(i int) bool {
		return graphemeControlRanges[i].last >= r
	})
	return i < len(graphemeControlRanges) && graphemeControlRanges[i].first <= r
}

// graphemeExtendRanges and graphemeSpacingMarkRanges are the exact Unicode
// 17.0.0 Grapheme_Cluster_Break properties used by UAX #29 GB9 and GB9a.
// The final ranges include U+E0020..U+E007F TAG characters: Unicode 17 assigns
// them GCB=Extend (not Control), just like the supplementary variation selectors.
// They are generated from GraphemeBreakProperty.txt, not Go General_Category.
var graphemeExtendRanges = [...]sfntUnicodeRange{
	{0x300, 0x36f}, {0x483, 0x489}, {0x591, 0x5bd}, {0x5bf, 0x5bf},
	{0x5c1, 0x5c2}, {0x5c4, 0x5c5}, {0x5c7, 0x5c7}, {0x610, 0x61a},
	{0x64b, 0x65f}, {0x670, 0x670}, {0x6d6, 0x6dc}, {0x6df, 0x6e4},
	{0x6e7, 0x6e8}, {0x6ea, 0x6ed}, {0x711, 0x711}, {0x730, 0x74a},
	{0x7a6, 0x7b0}, {0x7eb, 0x7f3}, {0x7fd, 0x7fd}, {0x816, 0x819},
	{0x81b, 0x823}, {0x825, 0x827}, {0x829, 0x82d}, {0x859, 0x85b},
	{0x897, 0x89f}, {0x8ca, 0x8e1}, {0x8e3, 0x902}, {0x93a, 0x93a},
	{0x93c, 0x93c}, {0x941, 0x948}, {0x94d, 0x94d}, {0x951, 0x957},
	{0x962, 0x963}, {0x981, 0x981}, {0x9bc, 0x9bc}, {0x9be, 0x9be},
	{0x9c1, 0x9c4}, {0x9cd, 0x9cd}, {0x9d7, 0x9d7}, {0x9e2, 0x9e3},
	{0x9fe, 0x9fe}, {0xa01, 0xa02}, {0xa3c, 0xa3c}, {0xa41, 0xa42},
	{0xa47, 0xa48}, {0xa4b, 0xa4d}, {0xa51, 0xa51}, {0xa70, 0xa71},
	{0xa75, 0xa75}, {0xa81, 0xa82}, {0xabc, 0xabc}, {0xac1, 0xac5},
	{0xac7, 0xac8}, {0xacd, 0xacd}, {0xae2, 0xae3}, {0xafa, 0xaff},
	{0xb01, 0xb01}, {0xb3c, 0xb3c}, {0xb3e, 0xb3f}, {0xb41, 0xb44},
	{0xb4d, 0xb4d}, {0xb55, 0xb57}, {0xb62, 0xb63}, {0xb82, 0xb82},
	{0xbbe, 0xbbe}, {0xbc0, 0xbc0}, {0xbcd, 0xbcd}, {0xbd7, 0xbd7},
	{0xc00, 0xc00}, {0xc04, 0xc04}, {0xc3c, 0xc3c}, {0xc3e, 0xc40},
	{0xc46, 0xc48}, {0xc4a, 0xc4d}, {0xc55, 0xc56}, {0xc62, 0xc63},
	{0xc81, 0xc81}, {0xcbc, 0xcbc}, {0xcbf, 0xcc0}, {0xcc2, 0xcc2},
	{0xcc6, 0xcc8}, {0xcca, 0xccd}, {0xcd5, 0xcd6}, {0xce2, 0xce3},
	{0xd00, 0xd01}, {0xd3b, 0xd3c}, {0xd3e, 0xd3e}, {0xd41, 0xd44},
	{0xd4d, 0xd4d}, {0xd57, 0xd57}, {0xd62, 0xd63}, {0xd81, 0xd81},
	{0xdca, 0xdca}, {0xdcf, 0xdcf}, {0xdd2, 0xdd4}, {0xdd6, 0xdd6},
	{0xddf, 0xddf}, {0xe31, 0xe31}, {0xe34, 0xe3a}, {0xe47, 0xe4e},
	{0xeb1, 0xeb1}, {0xeb4, 0xebc}, {0xec8, 0xece}, {0xf18, 0xf19},
	{0xf35, 0xf35}, {0xf37, 0xf37}, {0xf39, 0xf39}, {0xf71, 0xf7e},
	{0xf80, 0xf84}, {0xf86, 0xf87}, {0xf8d, 0xf97}, {0xf99, 0xfbc},
	{0xfc6, 0xfc6}, {0x102d, 0x1030}, {0x1032, 0x1037}, {0x1039, 0x103a},
	{0x103d, 0x103e}, {0x1058, 0x1059}, {0x105e, 0x1060}, {0x1071, 0x1074},
	{0x1082, 0x1082}, {0x1085, 0x1086}, {0x108d, 0x108d}, {0x109d, 0x109d},
	{0x135d, 0x135f}, {0x1712, 0x1715}, {0x1732, 0x1734}, {0x1752, 0x1753},
	{0x1772, 0x1773}, {0x17b4, 0x17b5}, {0x17b7, 0x17bd}, {0x17c6, 0x17c6},
	{0x17c9, 0x17d3}, {0x17dd, 0x17dd}, {0x180b, 0x180d}, {0x180f, 0x180f},
	{0x1885, 0x1886}, {0x18a9, 0x18a9}, {0x1920, 0x1922}, {0x1927, 0x1928},
	{0x1932, 0x1932}, {0x1939, 0x193b}, {0x1a17, 0x1a18}, {0x1a1b, 0x1a1b},
	{0x1a56, 0x1a56}, {0x1a58, 0x1a5e}, {0x1a60, 0x1a60}, {0x1a62, 0x1a62},
	{0x1a65, 0x1a6c}, {0x1a73, 0x1a7c}, {0x1a7f, 0x1a7f}, {0x1ab0, 0x1add},
	{0x1ae0, 0x1aeb}, {0x1b00, 0x1b03}, {0x1b34, 0x1b3d}, {0x1b42, 0x1b44},
	{0x1b6b, 0x1b73}, {0x1b80, 0x1b81}, {0x1ba2, 0x1ba5}, {0x1ba8, 0x1bad},
	{0x1be6, 0x1be6}, {0x1be8, 0x1be9}, {0x1bed, 0x1bed}, {0x1bef, 0x1bf3},
	{0x1c2c, 0x1c33}, {0x1c36, 0x1c37}, {0x1cd0, 0x1cd2}, {0x1cd4, 0x1ce0},
	{0x1ce2, 0x1ce8}, {0x1ced, 0x1ced}, {0x1cf4, 0x1cf4}, {0x1cf8, 0x1cf9},
	{0x1dc0, 0x1dff}, {0x200c, 0x200c}, {0x20d0, 0x20f0}, {0x2cef, 0x2cf1},
	{0x2d7f, 0x2d7f}, {0x2de0, 0x2dff}, {0x302a, 0x302f}, {0x3099, 0x309a},
	{0xa66f, 0xa672}, {0xa674, 0xa67d}, {0xa69e, 0xa69f}, {0xa6f0, 0xa6f1},
	{0xa802, 0xa802}, {0xa806, 0xa806}, {0xa80b, 0xa80b}, {0xa825, 0xa826},
	{0xa82c, 0xa82c}, {0xa8c4, 0xa8c5}, {0xa8e0, 0xa8f1}, {0xa8ff, 0xa8ff},
	{0xa926, 0xa92d}, {0xa947, 0xa951}, {0xa953, 0xa953}, {0xa980, 0xa982},
	{0xa9b3, 0xa9b3}, {0xa9b6, 0xa9b9}, {0xa9bc, 0xa9bd}, {0xa9c0, 0xa9c0},
	{0xa9e5, 0xa9e5}, {0xaa29, 0xaa2e}, {0xaa31, 0xaa32}, {0xaa35, 0xaa36},
	{0xaa43, 0xaa43}, {0xaa4c, 0xaa4c}, {0xaa7c, 0xaa7c}, {0xaab0, 0xaab0},
	{0xaab2, 0xaab4}, {0xaab7, 0xaab8}, {0xaabe, 0xaabf}, {0xaac1, 0xaac1},
	{0xaaec, 0xaaed}, {0xaaf6, 0xaaf6}, {0xabe5, 0xabe5}, {0xabe8, 0xabe8},
	{0xabed, 0xabed}, {0xfb1e, 0xfb1e}, {0xfe00, 0xfe0f}, {0xfe20, 0xfe2f},
	{0xff9e, 0xff9f}, {0x101fd, 0x101fd}, {0x102e0, 0x102e0}, {0x10376, 0x1037a},
	{0x10a01, 0x10a03}, {0x10a05, 0x10a06}, {0x10a0c, 0x10a0f}, {0x10a38, 0x10a3a},
	{0x10a3f, 0x10a3f}, {0x10ae5, 0x10ae6}, {0x10d24, 0x10d27}, {0x10d69, 0x10d6d},
	{0x10eab, 0x10eac}, {0x10efa, 0x10eff}, {0x10f46, 0x10f50}, {0x10f82, 0x10f85},
	{0x11001, 0x11001}, {0x11038, 0x11046}, {0x11070, 0x11070}, {0x11073, 0x11074},
	{0x1107f, 0x11081}, {0x110b3, 0x110b6}, {0x110b9, 0x110ba}, {0x110c2, 0x110c2},
	{0x11100, 0x11102}, {0x11127, 0x1112b}, {0x1112d, 0x11134}, {0x11173, 0x11173},
	{0x11180, 0x11181}, {0x111b6, 0x111be}, {0x111c0, 0x111c0}, {0x111c9, 0x111cc},
	{0x111cf, 0x111cf}, {0x1122f, 0x11231}, {0x11234, 0x11237}, {0x1123e, 0x1123e},
	{0x11241, 0x11241}, {0x112df, 0x112df}, {0x112e3, 0x112ea}, {0x11300, 0x11301},
	{0x1133b, 0x1133c}, {0x1133e, 0x1133e}, {0x11340, 0x11340}, {0x1134d, 0x1134d},
	{0x11357, 0x11357}, {0x11366, 0x1136c}, {0x11370, 0x11374}, {0x113b8, 0x113b8},
	{0x113bb, 0x113c0}, {0x113c2, 0x113c2}, {0x113c5, 0x113c5}, {0x113c7, 0x113c9},
	{0x113ce, 0x113d0}, {0x113d2, 0x113d2}, {0x113e1, 0x113e2}, {0x11438, 0x1143f},
	{0x11442, 0x11444}, {0x11446, 0x11446}, {0x1145e, 0x1145e}, {0x114b0, 0x114b0},
	{0x114b3, 0x114b8}, {0x114ba, 0x114ba}, {0x114bd, 0x114bd}, {0x114bf, 0x114c0},
	{0x114c2, 0x114c3}, {0x115af, 0x115af}, {0x115b2, 0x115b5}, {0x115bc, 0x115bd},
	{0x115bf, 0x115c0}, {0x115dc, 0x115dd}, {0x11633, 0x1163a}, {0x1163d, 0x1163d},
	{0x1163f, 0x11640}, {0x116ab, 0x116ab}, {0x116ad, 0x116ad}, {0x116b0, 0x116b7},
	{0x1171d, 0x1171d}, {0x1171f, 0x1171f}, {0x11722, 0x11725}, {0x11727, 0x1172b},
	{0x1182f, 0x11837}, {0x11839, 0x1183a}, {0x11930, 0x11930}, {0x1193b, 0x1193e},
	{0x11943, 0x11943}, {0x119d4, 0x119d7}, {0x119da, 0x119db}, {0x119e0, 0x119e0},
	{0x11a01, 0x11a0a}, {0x11a33, 0x11a38}, {0x11a3b, 0x11a3e}, {0x11a47, 0x11a47},
	{0x11a51, 0x11a56}, {0x11a59, 0x11a5b}, {0x11a8a, 0x11a96}, {0x11a98, 0x11a99},
	{0x11b60, 0x11b60}, {0x11b62, 0x11b64}, {0x11b66, 0x11b66}, {0x11c30, 0x11c36},
	{0x11c38, 0x11c3d}, {0x11c3f, 0x11c3f}, {0x11c92, 0x11ca7}, {0x11caa, 0x11cb0},
	{0x11cb2, 0x11cb3}, {0x11cb5, 0x11cb6}, {0x11d31, 0x11d36}, {0x11d3a, 0x11d3a},
	{0x11d3c, 0x11d3d}, {0x11d3f, 0x11d45}, {0x11d47, 0x11d47}, {0x11d90, 0x11d91},
	{0x11d95, 0x11d95}, {0x11d97, 0x11d97}, {0x11ef3, 0x11ef4}, {0x11f00, 0x11f01},
	{0x11f36, 0x11f3a}, {0x11f40, 0x11f42}, {0x11f5a, 0x11f5a}, {0x13440, 0x13440},
	{0x13447, 0x13455}, {0x1611e, 0x16129}, {0x1612d, 0x1612f}, {0x16af0, 0x16af4},
	{0x16b30, 0x16b36}, {0x16f4f, 0x16f4f}, {0x16f8f, 0x16f92}, {0x16fe4, 0x16fe4},
	{0x16ff0, 0x16ff1}, {0x1bc9d, 0x1bc9e}, {0x1cf00, 0x1cf2d}, {0x1cf30, 0x1cf46},
	{0x1d165, 0x1d169}, {0x1d16d, 0x1d172}, {0x1d17b, 0x1d182}, {0x1d185, 0x1d18b},
	{0x1d1aa, 0x1d1ad}, {0x1d242, 0x1d244}, {0x1da00, 0x1da36}, {0x1da3b, 0x1da6c},
	{0x1da75, 0x1da75}, {0x1da84, 0x1da84}, {0x1da9b, 0x1da9f}, {0x1daa1, 0x1daaf},
	{0x1e000, 0x1e006}, {0x1e008, 0x1e018}, {0x1e01b, 0x1e021}, {0x1e023, 0x1e024},
	{0x1e026, 0x1e02a}, {0x1e08f, 0x1e08f}, {0x1e130, 0x1e136}, {0x1e2ae, 0x1e2ae},
	{0x1e2ec, 0x1e2ef}, {0x1e4ec, 0x1e4ef}, {0x1e5ee, 0x1e5ef}, {0x1e6e3, 0x1e6e3},
	{0x1e6e6, 0x1e6e6}, {0x1e6ee, 0x1e6ef}, {0x1e6f5, 0x1e6f5}, {0x1e8d0, 0x1e8d6},
	{0x1e944, 0x1e94a}, {0x1f3fb, 0x1f3ff}, {0xe0020, 0xe007f}, {0xe0100, 0xe01ef},
}

var graphemeSpacingMarkRanges = [...]sfntUnicodeRange{
	{0x903, 0x903}, {0x93b, 0x93b}, {0x93e, 0x940}, {0x949, 0x94c},
	{0x94e, 0x94f}, {0x982, 0x983}, {0x9bf, 0x9c0}, {0x9c7, 0x9c8},
	{0x9cb, 0x9cc}, {0xa03, 0xa03}, {0xa3e, 0xa40}, {0xa83, 0xa83},
	{0xabe, 0xac0}, {0xac9, 0xac9}, {0xacb, 0xacc}, {0xb02, 0xb03},
	{0xb40, 0xb40}, {0xb47, 0xb48}, {0xb4b, 0xb4c}, {0xbbf, 0xbbf},
	{0xbc1, 0xbc2}, {0xbc6, 0xbc8}, {0xbca, 0xbcc}, {0xc01, 0xc03},
	{0xc41, 0xc44}, {0xc82, 0xc83}, {0xcbe, 0xcbe}, {0xcc1, 0xcc1},
	{0xcc3, 0xcc4}, {0xcf3, 0xcf3}, {0xd02, 0xd03}, {0xd3f, 0xd40},
	{0xd46, 0xd48}, {0xd4a, 0xd4c}, {0xd82, 0xd83}, {0xdd0, 0xdd1},
	{0xdd8, 0xdde}, {0xdf2, 0xdf3}, {0xe33, 0xe33}, {0xeb3, 0xeb3},
	{0xf3e, 0xf3f}, {0xf7f, 0xf7f}, {0x1031, 0x1031}, {0x103b, 0x103c},
	{0x1056, 0x1057}, {0x1084, 0x1084}, {0x17b6, 0x17b6}, {0x17be, 0x17c5},
	{0x17c7, 0x17c8}, {0x1923, 0x1926}, {0x1929, 0x192b}, {0x1930, 0x1931},
	{0x1933, 0x1938}, {0x1a19, 0x1a1a}, {0x1a55, 0x1a55}, {0x1a57, 0x1a57},
	{0x1a6d, 0x1a72}, {0x1b04, 0x1b04}, {0x1b3e, 0x1b41}, {0x1b82, 0x1b82},
	{0x1ba1, 0x1ba1}, {0x1ba6, 0x1ba7}, {0x1be7, 0x1be7}, {0x1bea, 0x1bec},
	{0x1bee, 0x1bee}, {0x1c24, 0x1c2b}, {0x1c34, 0x1c35}, {0x1ce1, 0x1ce1},
	{0x1cf7, 0x1cf7}, {0xa823, 0xa824}, {0xa827, 0xa827}, {0xa880, 0xa881},
	{0xa8b4, 0xa8c3}, {0xa952, 0xa952}, {0xa983, 0xa983}, {0xa9b4, 0xa9b5},
	{0xa9ba, 0xa9bb}, {0xa9be, 0xa9bf}, {0xaa2f, 0xaa30}, {0xaa33, 0xaa34},
	{0xaa4d, 0xaa4d}, {0xaaeb, 0xaaeb}, {0xaaee, 0xaaef}, {0xaaf5, 0xaaf5},
	{0xabe3, 0xabe4}, {0xabe6, 0xabe7}, {0xabe9, 0xabea}, {0xabec, 0xabec},
	{0x11000, 0x11000}, {0x11002, 0x11002}, {0x11082, 0x11082}, {0x110b0, 0x110b2},
	{0x110b7, 0x110b8}, {0x1112c, 0x1112c}, {0x11145, 0x11146}, {0x11182, 0x11182},
	{0x111b3, 0x111b5}, {0x111bf, 0x111bf}, {0x111ce, 0x111ce}, {0x1122c, 0x1122e},
	{0x11232, 0x11233}, {0x112e0, 0x112e2}, {0x11302, 0x11303}, {0x1133f, 0x1133f},
	{0x11341, 0x11344}, {0x11347, 0x11348}, {0x1134b, 0x1134c}, {0x11362, 0x11363},
	{0x113b9, 0x113ba}, {0x113ca, 0x113ca}, {0x113cc, 0x113cd}, {0x11435, 0x11437},
	{0x11440, 0x11441}, {0x11445, 0x11445}, {0x114b1, 0x114b2}, {0x114b9, 0x114b9},
	{0x114bb, 0x114bc}, {0x114be, 0x114be}, {0x114c1, 0x114c1}, {0x115b0, 0x115b1},
	{0x115b8, 0x115bb}, {0x115be, 0x115be}, {0x11630, 0x11632}, {0x1163b, 0x1163c},
	{0x1163e, 0x1163e}, {0x116ac, 0x116ac}, {0x116ae, 0x116af}, {0x1171e, 0x1171e},
	{0x11726, 0x11726}, {0x1182c, 0x1182e}, {0x11838, 0x11838}, {0x11931, 0x11935},
	{0x11937, 0x11938}, {0x11940, 0x11940}, {0x11942, 0x11942}, {0x119d1, 0x119d3},
	{0x119dc, 0x119df}, {0x119e4, 0x119e4}, {0x11a39, 0x11a39}, {0x11a57, 0x11a58},
	{0x11a97, 0x11a97}, {0x11b61, 0x11b61}, {0x11b65, 0x11b65}, {0x11b67, 0x11b67},
	{0x11c2f, 0x11c2f}, {0x11c3e, 0x11c3e}, {0x11ca9, 0x11ca9}, {0x11cb1, 0x11cb1},
	{0x11cb4, 0x11cb4}, {0x11d8a, 0x11d8e}, {0x11d93, 0x11d94}, {0x11d96, 0x11d96},
	{0x11ef5, 0x11ef6}, {0x11f03, 0x11f03}, {0x11f34, 0x11f35}, {0x11f3e, 0x11f3f},
	{0x1612a, 0x1612c}, {0x16f51, 0x16f87},
}

func isSFNTGraphemeExtend(r rune) bool {
	i := sort.Search(len(graphemeExtendRanges), func(i int) bool {
		return graphemeExtendRanges[i].last >= r
	})
	return i < len(graphemeExtendRanges) && graphemeExtendRanges[i].first <= r
}

func isSFNTGraphemeSpacingMark(r rune) bool {
	i := sort.Search(len(graphemeSpacingMarkRanges), func(i int) bool {
		return graphemeSpacingMarkRanges[i].last >= r
	})
	return i < len(graphemeSpacingMarkRanges) && graphemeSpacingMarkRanges[i].first <= r
}

// GB11's Extend* scan uses the exact GCB=Extend property; SpacingMark is
// intentionally excluded even though GB9a attaches it to the preceding base.
func isSFNTGraphemeExtendForGB11(r rune) bool {
	return isSFNTGraphemeExtend(r)
}

func isSFNTGraphemePrepend(r rune) bool {
	return r >= 0x0600 && r <= 0x0605 || r == 0x06dd || r == 0x070f ||
		r == 0x0890 || r == 0x0891 || r == 0x08e2 || r == 0x0d4e ||
		r == 0x110bd || r == 0x110cd || r >= 0x111c2 && r <= 0x111c3 ||
		r == 0x113d1 || r == 0x1193f || r == 0x11941 ||
		r >= 0x11a84 && r <= 0x11a89 || r == 0x11d46 || r == 0x11f02
}

const (
	hangulGraphemeOther = iota
	hangulGraphemeL
	hangulGraphemeV
	hangulGraphemeT
	hangulGraphemeLV
	hangulGraphemeLVT
)

func hangulGraphemeClass(r rune) int {
	switch {
	case r >= 0x1100 && r <= 0x115f || r >= 0xa960 && r <= 0xa97c:
		return hangulGraphemeL
	case r >= 0x1160 && r <= 0x11a7 || r >= 0xd7b0 && r <= 0xd7c6:
		return hangulGraphemeV
	case r >= 0x11a8 && r <= 0x11ff || r >= 0xd7cb && r <= 0xd7fb:
		return hangulGraphemeT
	case r >= 0xac00 && r <= 0xd7a3:
		if (r-0xac00)%28 == 0 {
			return hangulGraphemeLV
		}
		return hangulGraphemeLVT
	default:
		return hangulGraphemeOther
	}
}

// extendedPictographicRanges is generated from Unicode 17.0.0
// emoji/emoji-data.txt (Extended_Pictographic).
var extendedPictographicRanges = [...]sfntUnicodeRange{
	{0xa9, 0xa9},
	{0xae, 0xae},
	{0x203c, 0x203c},
	{0x2049, 0x2049},
	{0x2122, 0x2122},
	{0x2139, 0x2139},
	{0x2194, 0x2199},
	{0x21a9, 0x21aa},
	{0x231a, 0x231b},
	{0x2328, 0x2328},
	{0x23cf, 0x23cf},
	{0x23e9, 0x23f3},
	{0x23f8, 0x23fa},
	{0x24c2, 0x24c2},
	{0x25aa, 0x25ab},
	{0x25b6, 0x25b6},
	{0x25c0, 0x25c0},
	{0x25fb, 0x25fe},
	{0x2600, 0x2604},
	{0x260e, 0x260e},
	{0x2611, 0x2611},
	{0x2614, 0x2615},
	{0x2618, 0x2618},
	{0x261d, 0x261d},
	{0x2620, 0x2620},
	{0x2622, 0x2623},
	{0x2626, 0x2626},
	{0x262a, 0x262a},
	{0x262e, 0x262f},
	{0x2638, 0x263a},
	{0x2640, 0x2640},
	{0x2642, 0x2642},
	{0x2648, 0x2653},
	{0x265f, 0x2660},
	{0x2663, 0x2663},
	{0x2665, 0x2666},
	{0x2668, 0x2668},
	{0x267b, 0x267b},
	{0x267e, 0x267f},
	{0x2692, 0x2697},
	{0x2699, 0x2699},
	{0x269b, 0x269c},
	{0x26a0, 0x26a1},
	{0x26a7, 0x26a7},
	{0x26aa, 0x26ab},
	{0x26b0, 0x26b1},
	{0x26bd, 0x26be},
	{0x26c4, 0x26c5},
	{0x26c8, 0x26c8},
	{0x26ce, 0x26cf},
	{0x26d1, 0x26d1},
	{0x26d3, 0x26d4},
	{0x26e9, 0x26ea},
	{0x26f0, 0x26f5},
	{0x26f7, 0x26fa},
	{0x26fd, 0x26fd},
	{0x2702, 0x2702},
	{0x2705, 0x2705},
	{0x2708, 0x270d},
	{0x270f, 0x270f},
	{0x2712, 0x2712},
	{0x2714, 0x2714},
	{0x2716, 0x2716},
	{0x271d, 0x271d},
	{0x2721, 0x2721},
	{0x2728, 0x2728},
	{0x2733, 0x2734},
	{0x2744, 0x2744},
	{0x2747, 0x2747},
	{0x274c, 0x274c},
	{0x274e, 0x274e},
	{0x2753, 0x2755},
	{0x2757, 0x2757},
	{0x2763, 0x2764},
	{0x2795, 0x2797},
	{0x27a1, 0x27a1},
	{0x27b0, 0x27b0},
	{0x27bf, 0x27bf},
	{0x2934, 0x2935},
	{0x2b05, 0x2b07},
	{0x2b1b, 0x2b1c},
	{0x2b50, 0x2b50},
	{0x2b55, 0x2b55},
	{0x3030, 0x3030},
	{0x303d, 0x303d},
	{0x3297, 0x3297},
	{0x3299, 0x3299},
	{0x1f004, 0x1f004},
	{0x1f02c, 0x1f02f},
	{0x1f094, 0x1f09f},
	{0x1f0af, 0x1f0b0},
	{0x1f0c0, 0x1f0c0},
	{0x1f0cf, 0x1f0d0},
	{0x1f0f6, 0x1f0ff},
	{0x1f170, 0x1f171},
	{0x1f17e, 0x1f17f},
	{0x1f18e, 0x1f18e},
	{0x1f191, 0x1f19a},
	{0x1f1ae, 0x1f1e5},
	{0x1f201, 0x1f20f},
	{0x1f21a, 0x1f21a},
	{0x1f22f, 0x1f22f},
	{0x1f232, 0x1f23a},
	{0x1f23c, 0x1f23f},
	{0x1f249, 0x1f25f},
	{0x1f266, 0x1f321},
	{0x1f324, 0x1f393},
	{0x1f396, 0x1f397},
	{0x1f399, 0x1f39b},
	{0x1f39e, 0x1f3f0},
	{0x1f3f3, 0x1f3f5},
	{0x1f3f7, 0x1f3fa},
	{0x1f400, 0x1f4fd},
	{0x1f4ff, 0x1f53d},
	{0x1f549, 0x1f54e},
	{0x1f550, 0x1f567},
	{0x1f56f, 0x1f570},
	{0x1f573, 0x1f57a},
	{0x1f587, 0x1f587},
	{0x1f58a, 0x1f58d},
	{0x1f590, 0x1f590},
	{0x1f595, 0x1f596},
	{0x1f5a4, 0x1f5a5},
	{0x1f5a8, 0x1f5a8},
	{0x1f5b1, 0x1f5b2},
	{0x1f5bc, 0x1f5bc},
	{0x1f5c2, 0x1f5c4},
	{0x1f5d1, 0x1f5d3},
	{0x1f5dc, 0x1f5de},
	{0x1f5e1, 0x1f5e1},
	{0x1f5e3, 0x1f5e3},
	{0x1f5e8, 0x1f5e8},
	{0x1f5ef, 0x1f5ef},
	{0x1f5f3, 0x1f5f3},
	{0x1f5fa, 0x1f64f},
	{0x1f680, 0x1f6c5},
	{0x1f6cb, 0x1f6d2},
	{0x1f6d5, 0x1f6e5},
	{0x1f6e9, 0x1f6e9},
	{0x1f6eb, 0x1f6f0},
	{0x1f6f3, 0x1f6ff},
	{0x1f7da, 0x1f7ff},
	{0x1f80c, 0x1f80f},
	{0x1f848, 0x1f84f},
	{0x1f85a, 0x1f85f},
	{0x1f888, 0x1f88f},
	{0x1f8ae, 0x1f8af},
	{0x1f8bc, 0x1f8bf},
	{0x1f8c2, 0x1f8cf},
	{0x1f8d9, 0x1f8ff},
	{0x1f90c, 0x1f93a},
	{0x1f93c, 0x1f945},
	{0x1f947, 0x1f9ff},
	{0x1fa58, 0x1fa5f},
	{0x1fa6e, 0x1faff},
	{0x1fc00, 0x1fffd},
}

func isExtendedPictographic(r rune) bool {
	i := sort.Search(len(extendedPictographicRanges), func(i int) bool {
		return extendedPictographicRanges[i].last >= r
	})
	return i < len(extendedPictographicRanges) && extendedPictographicRanges[i].first <= r
}

// isExtendedPictographicZWJSequence implements GB11's
// Extended_Pictographic Extend* ZWJ × Extended_Pictographic condition.
func isExtendedPictographicZWJSequence(runes []rune, current int) bool {
	if current < 2 || current >= len(runes) ||
		!isExtendedPictographic(runes[current]) || runes[current-1] != '\u200d' {
		return false
	}
	for i := current - 2; i >= 0; i-- {
		if isSFNTGraphemeExtendForGB11(runes[i]) {
			continue
		}
		return isExtendedPictographic(runes[i])
	}
	return false
}

func isRegionalIndicator(r rune) bool {
	return r >= 0x1f1e6 && r <= 0x1f1ff
}

// RasterizeText implements TextRasterizer and uses the same ordered fallback
// policy as ShapeText.
func (s *SFNTFontSet) RasterizeText(text string, style TextStyle) (*image.Alpha, error) {
	shaped, err := s.ShapeText(text, style)
	if err != nil {
		return nil, err
	}
	return s.RasterizeShapedText(text, style, shaped)
}

// RasterizeShapedText paints each cluster with the exact face that shaped it.
func (s *SFNTFontSet) RasterizeShapedText(text string, style TextStyle, shaped ShapedText) (*image.Alpha, error) {
	if s == nil || len(s.fonts) == 0 {
		return nil, errors.New("goheadless: SFNT font set is not initialized")
	}
	rasterizer := SFNTRasterizer{Font: s.fonts[0], Shaper: s.shaper}
	return rasterizer.RasterizeShapedText(text, style, shaped)
}

// fontsForStyle applies the CSS font-family list first, then prefers the
// closest available style and weight within each family. Unnamed faces remain
// ordered fallbacks after explicitly matched families.
type sfntUnicodeRange struct{ first, last rune }

// parseSFNTUnicodeRanges parses CSS unicode-range tokens for callers that only
// need the normalized ranges. Use parseSFNTUnicodeRangesWithValidity when an
// invalid descriptor must be distinguished from the unrestricted initial value.
func parseSFNTUnicodeRanges(value string) []sfntUnicodeRange {
	ranges, _ := parseSFNTUnicodeRangesWithValidity(value)
	return ranges
}

func parseSFNTUnicodeRangesWithValidity(value string) ([]sfntUnicodeRange, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, true
	}
	parseHex := func(token string) (uint64, bool) {
		if len(token) == 0 || len(token) > 6 {
			return 0, false
		}
		for i := 0; i < len(token); i++ {
			if !isCSSHexDigit(token[i]) {
				return 0, false
			}
		}
		parsed, err := strconv.ParseUint(token, 16, 32)
		return parsed, err == nil
	}
	parts := strings.Split(value, ",")
	ranges := make([]sfntUnicodeRange, 0, len(parts))
	for _, part := range parts {
		token := strings.ToUpper(strings.TrimSpace(part))
		if !strings.HasPrefix(token, "U+") {
			return nil, false
		}
		spec := token[2:]
		if len(spec) == 0 {
			return nil, false
		}
		var first, last uint64
		if strings.Contains(spec, "?") {
			// CSS wildcard ranges only permit trailing question marks.
			if len(spec) > 6 {
				return nil, false
			}
			prefix := strings.TrimRight(spec, "?")
			if strings.Contains(prefix, "?") {
				return nil, false
			}
			low := uint64(0)
			if prefix != "" {
				parsed, ok := parseHex(prefix)
				if !ok {
					return nil, false
				}
				low = parsed
			}
			width := len(spec) - len(prefix)
			first = low << (4 * width)
			last = first + (uint64(1) << (4 * width)) - 1
		} else if strings.Contains(spec, "-") {
			bounds := strings.Split(spec, "-")
			if len(bounds) != 2 {
				return nil, false
			}
			var ok bool
			first, ok = parseHex(bounds[0])
			if !ok {
				return nil, false
			}
			last, ok = parseHex(bounds[1])
			if !ok {
				return nil, false
			}
		} else {
			parsed, ok := parseHex(spec)
			if !ok {
				return nil, false
			}
			first, last = parsed, parsed
		}
		if first > last || last > 0x10ffff {
			return nil, false
		}
		ranges = append(ranges, sfntUnicodeRange{first: rune(first), last: rune(last)})
	}
	// Normalize descriptors once so grapheme coverage checks can use a
	// logarithmic search instead of scanning every declared interval.
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].first == ranges[j].first {
			return ranges[i].last < ranges[j].last
		}
		return ranges[i].first < ranges[j].first
	})
	merged := ranges[:0]
	for _, current := range ranges {
		last := len(merged) - 1
		if last >= 0 && current.first <= merged[last].last+1 {
			if current.last > merged[last].last {
				merged[last].last = current.last
			}
			continue
		}
		merged = append(merged, current)
	}
	return merged, true
}

func (s *SFNTFontSet) faceAllowedForGrapheme(faceIndex int, grapheme string) bool {
	if s == nil || faceIndex < 0 || faceIndex >= len(s.fonts) || s.fonts[faceIndex] == nil {
		return false
	}
	ranges := s.faces[faceIndex].unicodeRanges
	if len(ranges) == 0 {
		return true
	}
	for _, char := range grapheme {
		// Default-ignorable controls and variation selectors affect shaping
		// but are not independently rendered characters. They must not
		// disqualify a face whose unicode-range covers the visible base.
		if isSFNTDefaultIgnorableControl(char) || isUnicodeVariationSelector(char) {
			continue
		}
		index := sort.Search(len(ranges), func(i int) bool {
			return ranges[i].last >= char
		})
		if index == len(ranges) || ranges[index].first > char {
			return false
		}
	}
	return true
}

func (s *SFNTFontSet) fontsForStyle(style TextStyle) []int {
	if s == nil || len(s.fonts) == 0 {
		return nil
	}
	families := parseCSSFontFamilyList(style.FontFamily)
	if len(families) == 0 {
		indices := make([]int, len(s.fonts))
		for i := range indices {
			indices[i] = i
		}
		return indices
	}
	ordered := make([]int, 0, len(s.fonts))
	used := make([]bool, len(s.fonts))
	stretch := cssFontStretchCoordinate(style.FontStretch)
	requestedStyle := strings.ToLower(strings.TrimSpace(style.FontStyle))
	if requestedStyle == "" {
		requestedStyle = "normal"
	}
	for _, family := range families {
		matches := make([]int, 0)
		generic := isCSSGenericFontFamily(family)
		for i, face := range s.faces {
			if (!generic && strings.EqualFold(normalizeCSSFontFamilyName(face.family), normalizeCSSFontFamilyName(family))) || (generic && strings.EqualFold(face.genericFamily, cssGenericFontFamilyCategory(family))) {
				matches = append(matches, i)
			}
		}
		sort.SliceStable(matches, func(i, j int) bool {
			a, b := s.faces[matches[i]], s.faces[matches[j]]
			// CSS font matching narrows a family by stretch first, then
			// style, and finally weight. A closer style must not override an
			// exact stretch match.
			wa, wb := cssFontStretchRangeDistanceCoordinate(stretch, a.stretchMinExact, a.stretchMaxExact), cssFontStretchRangeDistanceCoordinate(stretch, b.stretchMinExact, b.stretchMaxExact)
			if wa != wb {
				return wa < wb
			}
			sa, sb := sfntFaceStyleRangeDistance(requestedStyle, a), sfntFaceStyleRangeDistance(requestedStyle, b)
			if sa != sb {
				return sa < sb
			}
			requestedWeight := cssFontWeightCoordinate(style.FontWeight)
			da, db := cssFontWeightRangeDistanceCoordinate(requestedWeight, a.weightMinExact, a.weightMaxExact), cssFontWeightRangeDistanceCoordinate(requestedWeight, b.weightMinExact, b.weightMaxExact)
			if da != db {
				return da < db
			}
			return matches[i] < matches[j]
		})
		for _, index := range matches {
			if !used[index] {
				ordered = append(ordered, index)
				used[index] = true
			}
		}
	}
	// Keep remaining configured faces as fallback candidates, but do not
	// reintroduce the same underlying font through a second unrestricted face.
	// Local @font-face registrations may wrap an already configured font with
	// a unicode-range restriction; pointer deduplication preserves that rule.
	selectedFonts := make(map[*FontContainer]bool, len(ordered))
	for _, index := range ordered {
		selectedFonts[s.fonts[index]] = true
	}
	for index, font := range s.fonts {
		if !used[index] && !selectedFonts[font] {
			ordered = append(ordered, index)
			selectedFonts[font] = true
		}
	}
	return ordered
}

func normalizeCSSFontFamilyName(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

func parseCSSFontFamilyList(value string) []string {
	var result []string
	start := 0
	var quote byte
	escaped := false
	appendFamily := func(raw string) {
		raw = strings.TrimSpace(raw)
		if len(raw) >= 2 && (raw[0] == '\'' || raw[0] == '"') && raw[len(raw)-1] == raw[0] {
			raw = raw[1 : len(raw)-1]
		}
		family := normalizeCSSFontFamilyName(decodeCSSFontFamilyEscapes(raw))
		if family != "" {
			result = append(result, family)
		}
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if escaped {
			escaped = false
			continue
		}
		if c == 92 {
			escaped = true
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == 39 || c == 34 {
			quote = c
			continue
		}
		if c == ',' {
			appendFamily(value[start:i])
			start = i + 1
		}
	}
	// An unterminated string or trailing escape makes the final family
	// component invalid. Keep earlier comma-separated components, which have
	// already been parsed independently.
	if quote == 0 && !escaped {
		appendFamily(value[start:])
	}
	return result
}

// decodeCSSFontFamilyEscapes resolves CSS escapes in a family-name token.
// It handles simple escapes, up to six hexadecimal digits, and the optional
// whitespace terminator required by CSS Syntax.
func decodeCSSFontFamilyEscapes(value string) string {
	var result strings.Builder
	result.Grow(len(value))
	for i := 0; i < len(value); {
		if value[i] != 92 {
			_, size := utf8.DecodeRuneInString(value[i:])
			if size == 0 {
				break
			}
			result.WriteString(value[i : i+size])
			i += size
			continue
		}
		i++
		if i >= len(value) {
			result.WriteRune(utf8.RuneError)
			break
		}
		if value[i] == '\n' || value[i] == '\f' {
			i++
			continue
		}
		if value[i] == '\r' {
			i++
			if i < len(value) && value[i] == '\n' {
				i++
			}
			continue
		}
		if isCSSHexDigit(value[i]) {
			start := i
			for i < len(value) && i-start < 6 && isCSSHexDigit(value[i]) {
				i++
			}
			codepoint, err := strconv.ParseUint(value[start:i], 16, 32)
			if err != nil || !utf8.ValidRune(rune(codepoint)) || codepoint == 0 {
				result.WriteRune(utf8.RuneError)
			} else {
				result.WriteRune(rune(codepoint))
			}
			if i < len(value) && isCSSWhitespace(value[i]) {
				if value[i] == '\r' && i+1 < len(value) && value[i+1] == '\n' {
					i += 2
				} else {
					i++
				}
			}
			continue
		}
		_, size := utf8.DecodeRuneInString(value[i:])
		if size == 0 {
			break
		}
		result.WriteString(value[i : i+size])
		i += size
	}
	return result.String()
}

func cssFontStretch(value string) int {
	coordinate := cssFontStretchCoordinate(value)
	return cssFontStretchCompatibilityValue(coordinate)
}

// cssFontStretchCoordinate preserves fractional CSS font-stretch percentages
// for variable OpenType wdth axes. CSS permits any finite non-negative
// percentage; the selected font's wdth axis supplies the effective bounds.
func cssFontStretchCoordinate(value string) float64 {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "ultra-condensed":
		return 50
	case "extra-condensed":
		return 62.5
	case "condensed":
		return 75
	case "semi-condensed":
		return 87.5
	case "", "normal":
		return 100
	case "semi-expanded":
		return 112.5
	case "expanded":
		return 125
	case "extra-expanded":
		return 150
	case "ultra-expanded":
		return 200
	}
	value = strings.TrimSpace(value)
	if !strings.HasSuffix(value, "%") {
		// Preserve the legacy fractional-coordinate input accepted by
		// callers, while keeping bare integer CSS tokens from being mistaken
		// for percentages (for example, "125" must not mean 125%).
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed < 0 || parsed == math.Trunc(parsed) {
			return 100
		}
		return parsed
	}
	value = strings.TrimSpace(strings.TrimSuffix(value, "%"))
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed < 0 {
		return 100
	}
	return parsed
}

func cssFontStretchCompatibilityValue(coordinate float64) int {
	maximum := float64(int(^uint(0) >> 1))
	if math.IsNaN(coordinate) || coordinate < 0 {
		coordinate = 100
	}
	if math.IsInf(coordinate, 0) || coordinate >= maximum/2 {
		return int(^uint(0) >> 1)
	}
	value := int(math.Round(coordinate * 2))
	if value == 0 {
		// Zero is a valid exact CSS percentage, but the legacy integer
		// metadata uses zero as its "unset" sentinel.
		return 1
	}
	return value
}

// cssFontStretchRange parses the @font-face font-stretch descriptor. A
// single value creates an exact face; two values describe a variable face's
// inclusive supported range. Invalid descriptors leave the font's intrinsic
// OS/2 width class untouched.
func cssFontStretchRange(value string) (int, int, bool) {
	minimum, maximum, ok := cssFontStretchRangeCoordinates(value)
	if !ok {
		return 0, 0, false
	}
	return cssFontStretchCompatibilityValue(minimum), cssFontStretchCompatibilityValue(maximum), true
}

func cssFontStretchRangeCoordinates(value string) (float64, float64, bool) {
	parts := strings.Fields(strings.TrimSpace(value))
	if len(parts) < 1 || len(parts) > 2 {
		return 0, 0, false
	}
	parse := func(part string) (float64, bool) {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "ultra-condensed":
			return 50, true
		case "extra-condensed":
			return 62.5, true
		case "condensed":
			return 75, true
		case "semi-condensed":
			return 87.5, true
		case "", "normal":
			return 100, true
		case "semi-expanded":
			return 112.5, true
		case "expanded":
			return 125, true
		case "extra-expanded":
			return 150, true
		case "ultra-expanded":
			return 200, true
		}
		part = strings.TrimSpace(part)
		if !strings.HasSuffix(part, "%") {
			return 0, false
		}
		number := strings.TrimSpace(strings.TrimSuffix(part, "%"))
		parsed, err := strconv.ParseFloat(number, 64)
		return parsed, err == nil && !math.IsNaN(parsed) && !math.IsInf(parsed, 0) && parsed >= 0
	}
	minimum, ok := parse(parts[0])
	if !ok {
		return 0, 0, false
	}
	maximum := minimum
	if len(parts) == 2 {
		maximum, ok = parse(parts[1])
		if !ok || maximum < minimum {
			return 0, 0, false
		}
	}
	return minimum, maximum, true
}

func cssFontStretchValue(value string) (int, bool) {
	parts := strings.Fields(strings.TrimSpace(value))
	if len(parts) != 1 {
		return 0, false
	}
	minimum, maximum, ok := cssFontStretchRangeCoordinates(parts[0])
	if !ok || minimum != maximum {
		return 0, false
	}
	return cssFontStretchCompatibilityValue(minimum), true
}

func cssFontStretchRangeDistanceCoordinate(requested, minimum, maximum float64) float64 {
	if math.IsNaN(minimum) || math.IsInf(minimum, 0) || minimum < 0 ||
		math.IsNaN(maximum) || math.IsInf(maximum, 0) || maximum < minimum {
		return cssFontStretchDistanceCoordinate(requested, 100)
	}
	if requested >= minimum && requested <= maximum {
		return 0
	}
	if requested < minimum {
		return cssFontStretchDistanceCoordinate(requested, minimum)
	}
	return cssFontStretchDistanceCoordinate(requested, maximum)
}

func cssFontStretchDistanceCoordinate(requested, available float64) float64 {
	if math.IsNaN(requested) || math.IsInf(requested, 0) || requested < 0 {
		requested = 100
	}
	if math.IsNaN(available) || math.IsInf(available, 0) || available < 0 {
		available = 100
	}
	if requested <= 100 {
		if available <= requested {
			return requested - available
		}
		return 10000 + available - requested
	}
	if available >= requested {
		return available - requested
	}
	return 10000 + requested - available
}

func cssFontStretchRangeDistance(requested, minimum, maximum int) int {
	if minimum <= 0 || maximum < minimum {
		return cssFontStretchDistance(requested, 200)
	}
	if requested >= minimum && requested <= maximum {
		return 0
	}
	if requested < minimum {
		return cssFontStretchDistance(requested, minimum)
	}
	return cssFontStretchDistance(requested, maximum)
}

// CSS stretch matching prefers the requested width direction before falling
// back across it, mirroring the directional rules used by CSS font matching.
func cssFontStretchDistance(requested, available int) int {
	if requested <= 0 {
		requested = 200
	}
	if available <= 0 {
		available = 200
	}
	if requested <= 200 {
		if available <= requested {
			return requested - available
		}
		return 10000 + available - requested
	}
	if available >= requested {
		return available - requested
	}
	return 10000 + requested - available
}

// cssFontWeightRange parses the @font-face font-weight descriptor. A
// single normal/bold/numeric value defines an exact face; two numeric values
// define an inclusive variable-font range.
func cssFontWeightRange(value string) (int, int, bool) {
	minimum, maximum, ok := cssFontWeightRangeCoordinates(value)
	if !ok {
		return 0, 0, false
	}
	return int(math.Round(minimum)), int(math.Round(maximum)), true
}

func cssFontWeightRangeCoordinates(value string) (float64, float64, bool) {
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(value)))
	if len(parts) < 1 || len(parts) > 2 {
		return 0, 0, false
	}
	parse := func(part string) (float64, bool) {
		switch part {
		case "normal":
			return 400, true
		case "bold":
			return 700, true
		}
		weight, err := strconv.ParseFloat(part, 64)
		return weight, err == nil && !math.IsNaN(weight) && !math.IsInf(weight, 0) && weight >= 1 && weight <= 1000
	}
	minimum, ok := parse(parts[0])
	if !ok {
		return 0, 0, false
	}
	maximum := minimum
	if len(parts) == 2 {
		if parts[0] == "normal" || parts[0] == "bold" || parts[1] == "normal" || parts[1] == "bold" {
			return 0, 0, false
		}
		maximum, ok = parse(parts[1])
		if !ok || maximum < minimum {
			return 0, 0, false
		}
	}
	return minimum, maximum, true
}

func cssFontWeightRangeDistanceCoordinate(requested, minimum, maximum float64) float64 {
	if minimum <= 0 || maximum < minimum {
		return cssFontWeightDistanceCoordinate(requested, 400)
	}
	if requested >= minimum && requested <= maximum {
		return 0
	}
	if requested < minimum {
		return cssFontWeightDistanceCoordinate(requested, minimum)
	}
	return cssFontWeightDistanceCoordinate(requested, maximum)
}

func cssFontWeightDistanceCoordinate(requested, available float64) float64 {
	if requested >= 400 && requested <= 500 {
		if available >= requested && available <= 500 {
			return available - requested
		}
		if available < requested {
			return 1000 + requested - available
		}
		return 2000 + available - 500
	}
	if requested < 400 {
		if available <= requested {
			return requested - available
		}
		return 1000 + available - requested
	}
	if available >= requested {
		return available - requested
	}
	return 1000 + requested - available
}

func cssFontWeightRangeDistance(requested, minimum, maximum int) int {
	if minimum <= 0 || maximum < minimum {
		return cssFontWeightDistance(requested, 400)
	}
	if requested >= minimum && requested <= maximum {
		return 0
	}
	if requested < minimum {
		return cssFontWeightDistance(requested, minimum)
	}
	return cssFontWeightDistance(requested, maximum)
}

// cssFontWeightCoordinate preserves fractional CSS font-weight values for
// variable OpenType wght axes. Face ranking still uses the nearest integer
// weight class, but the selected variable face receives the requested value.
func cssFontWeightCoordinate(value string) float64 {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "bold", "bolder":
		return 700
	case "lighter":
		return 300
	case "", "normal":
		return 400
	}
	weight, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 1 || weight > 1000 {
		return 400
	}
	return weight
}
func cssFontWeight(value string) int {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "bold":
		return 700
	case "bolder":
		return 700
	case "lighter":
		return 300
	case "", "normal":
		return 400
	}
	weight, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || weight < 1 || weight > 1000 {
		return 400
	}
	return weight
}

func parseCSSFontAngle(value string) (float64, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	units := []struct {
		suffix string
		factor float64
	}{{"deg", 1}, {"grad", 0.9}, {"rad", 180 / math.Pi}, {"turn", 360}}
	for _, unit := range units {
		if strings.HasSuffix(value, unit.suffix) {
			number := strings.TrimSpace(strings.TrimSuffix(value, unit.suffix))
			angle, err := strconv.ParseFloat(number, 64)
			if err != nil || math.IsNaN(angle) || math.IsInf(angle, 0) {
				return 0, false
			}
			angle *= unit.factor
			return angle, angle >= -90 && angle <= 90
		}
	}
	return 0, false
}

// parseCSSFontStyleDescriptor parses the font-style descriptor/property subset
// used by SFNT face matching. An omitted oblique angle has CSS's 14deg default.
func parseCSSFontStyleDescriptor(value string) (style string, angleMin, angleMax float64, ok bool) {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(value)))
	if len(fields) == 0 {
		return "", 0, 0, false
	}
	switch fields[0] {
	case "normal", "italic":
		if len(fields) != 1 {
			return "", 0, 0, false
		}
		return fields[0], 0, 0, true
	case "oblique":
		if len(fields) == 1 {
			return "oblique", 14, 14, true
		}
		if len(fields) != 2 && len(fields) != 3 {
			return "", 0, 0, false
		}
		first, valid := parseCSSFontAngle(fields[1])
		if !valid {
			return "", 0, 0, false
		}
		last := first
		if len(fields) == 3 {
			last, valid = parseCSSFontAngle(fields[2])
			if !valid || last < first {
				return "", 0, 0, false
			}
		}
		return "oblique", first, last, true
	default:
		return "", 0, 0, false
	}
}

func cssFontStyleDistance(requested, available string) int {
	return cssFontStyleRangeDistance(requested, available, 14, 14)
}

// sfntObliqueAngle converts the post table's clockwise italic angle to the
// positive CSS oblique angle. A missing, zero, or out-of-range value uses the
// CSS default oblique angle of 14 degrees.
func sfntObliqueAngle(font *FontContainer) (float64, float64) {
	const defaultAngle = 14.0
	if font == nil {
		return defaultAngle, defaultAngle
	}
	post, ok := font.Table("post")
	if !ok || len(post) < 8 {
		return defaultAngle, defaultAngle
	}
	italicAngle := int32(binary.BigEndian.Uint32(post[4:8]))
	angle := -float64(italicAngle) / 65536
	if angle <= -90 || angle >= 90 || angle == 0 {
		return defaultAngle, defaultAngle
	}
	return angle, angle
}

func sfntApplySubfamilyStyleFallback(face *sfntFaceInfo, font *FontContainer) {
	subfamily := strings.ToLower(strings.TrimSpace(face.subfamily))
	if sfntSubfamilyHasStyleQualifier(subfamily, "oblique") {
		face.style = "oblique"
		face.styleAngleMin, face.styleAngleMax = sfntObliqueAngle(font)
	} else if sfntSubfamilyHasStyleQualifier(subfamily, "italic") {
		face.style = "italic"
	}
}

// sfntSubfamilyHasStyleQualifier avoids treating explicitly negated style words
// such as "Not Italic" or "Non-Oblique" as positive style metadata.
func sfntSubfamilyHasStyleQualifier(subfamily, style string) bool {
	for _, negated := range []string{
		"not " + style,
		"non " + style,
		"non-" + style,
		"non" + style,
	} {
		if strings.Contains(subfamily, negated) {
			return false
		}
	}
	return strings.Contains(subfamily, style)
}

func sfntSetFaceStyleCapabilities(face *sfntFaceInfo) {
	face.styleNormal = face.style == "normal"
	face.styleItalic = face.style == "italic"
	face.styleOblique = face.style == "oblique"
}

func sfntFaceStyleRangeDistance(requested string, face sfntFaceInfo) int {
	if !face.styleNormal && !face.styleItalic && !face.styleOblique {
		return cssFontStyleRangeDistance(requested, face.style, face.styleAngleMin, face.styleAngleMax)
	}
	best := int(^uint(0) >> 1)
	if face.styleNormal {
		best = cssFontStyleRangeDistance(requested, "normal", 0, 0)
	}
	if face.styleItalic {
		if distance := cssFontStyleRangeDistance(requested, "italic", 0, 0); distance < best {
			best = distance
		}
	}
	if face.styleOblique {
		if distance := cssFontStyleRangeDistance(requested, "oblique", face.styleAngleMin, face.styleAngleMax); distance < best {
			best = distance
		}
	}
	return best
}

func cssFontStyleRangeDistance(requested, available string, availableMin, availableMax float64) int {
	requestedStyle, requestedMin, requestedMax, ok := parseCSSFontStyleDescriptor(requested)
	if !ok {
		requestedStyle, requestedMin, requestedMax = "normal", 0, 0
	}
	if available == "oblique" {
		if availableMin == 0 && availableMax == 0 {
			availableMin, availableMax = 14, 14
		}
	}
	switch requestedStyle {
	case "italic":
		switch available {
		case "italic":
			return 0
		case "oblique":
			return 1000
		default:
			return 2000
		}
	case "oblique":
		switch available {
		case "oblique":
			if availableMin > availableMax {
				availableMin, availableMax = availableMax, availableMin
			}
			// A requested oblique-angle interval matches any face whose
			// supported interval overlaps it. Requiring full containment would
			// incorrectly rank a partially overlapping variable face below a
			// non-overlapping face.
			if math.Max(requestedMin, availableMin) <= math.Min(requestedMax, availableMax) {
				return 0
			}
			gap := math.Max(availableMin-requestedMax, requestedMin-availableMax)
			return 1 + int(math.Round(gap*1000))
		case "italic":
			return 91000
		default:
			return 92000
		}
	default:
		switch available {
		case "normal":
			return 0
		case "oblique":
			return 1000
		default:
			return 2000
		}
	}
}

func cssFontWeightDistance(requested, available int) int {
	if requested >= 400 && requested <= 500 {
		if available >= requested && available <= 500 {
			return available - requested
		}
		if available < requested {
			return 1000 + requested - available
		}
		return 2000 + available - 500
	}
	if requested < 400 {
		if available <= requested {
			return requested - available
		}
		return 1000 + available - requested
	}
	if available >= requested {
		return available - requested
	}
	return 1000 + requested - available
}

func isCSSGenericFontFamily(family string) bool {
	switch strings.ToLower(strings.TrimSpace(family)) {
	case "serif", "sans-serif", "monospace", "cursive", "fantasy",
		"ui-serif", "ui-sans-serif", "ui-monospace", "ui-rounded":
		return true
	default:
		return false
	}
}

// cssGenericFontFamilyCategory maps standardized generic families to the
// closest metadata category available in the configured font set. This is a
// deterministic approximation, not platform system-font discovery.
func cssGenericFontFamilyCategory(family string) string {
	switch strings.ToLower(strings.TrimSpace(family)) {
	case "ui-serif":
		return "serif"
	case "ui-sans-serif", "ui-rounded":
		return "sans-serif"
	case "ui-monospace":
		return "monospace"
	default:
		return strings.ToLower(strings.TrimSpace(family))
	}
}

// sfntGenericFamily classifies only metadata that can be read without
// platform font discovery. Unknown families remain ordinary ordered fallbacks.
func sfntGenericFamily(font *FontContainer) string {
	if font == nil {
		return ""
	}
	if post, ok := font.Table("post"); ok && len(post) >= 16 && binary.BigEndian.Uint32(post[12:16]) != 0 {
		return "monospace"
	}
	if os2, ok := font.Table("OS/2"); ok && len(os2) >= 32 {
		familyClass := int(binary.BigEndian.Uint16(os2[30:32]) >> 8)
		switch familyClass {
		case 1, 2, 3, 4, 5, 7:
			return "serif"
		case 8:
			return "sans-serif"
		case 9:
			return "fantasy"
		case 10:
			return "cursive"
		}
	}
	return ""
}
