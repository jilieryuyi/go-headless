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
	"unicode"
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
		clusterFont := cl.Font
		if clusterFont == nil {
			clusterFont = font
		}
		clusterMetrics, metricsErr := clusterFont.Metrics()
		if metricsErr != nil {
			return nil, metricsErr
		}
		scale := size / float64(clusterMetrics.UnitsPerEm)
		// The shaper owns Unicode-to-glyph resolution (including cmap format 14,
		// substitutions and kerning). Re-resolving source text here could draw a
		// different glyph from the one whose advance was used for placement.
		if !cl.HasGlyph {
			pen += cl.Advance
			continue
		}
		clusterCoordinates := cl.VariationCoordinates
		if clusterCoordinates == nil {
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
// Downloaded SFNT @font-face resources can be registered with CSS descriptors;
// local fonts, compressed web-font formats, and full UAX #29 segmentation remain unsupported.
type sfntFaceInfo struct {
	family        string
	subfamily     string
	genericFamily string
	weight        int
	weightMin     int
	weightMax     int
	stretch       int
	stretchMin    int
	stretchMax    int
	style         string
	styleAngleMin float64
	styleAngleMax float64
	unicodeRanges []sfntUnicodeRange
}

type sfntFontRegistration struct {
	Font         *FontContainer
	Family       string
	Style        string
	Weight       string
	Stretch      string
	UnicodeRange string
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
		if family := strings.TrimSpace(registration.Family); family != "" {
			face.family = family
		}
		if style, angleMin, angleMax, ok := parseCSSFontStyleDescriptor(registration.Style); ok {
			face.style = style
			face.styleAngleMin = angleMin
			face.styleAngleMax = angleMax
		}
		if weightMin, weightMax, ok := cssFontWeightRange(registration.Weight); ok {
			face.weightMin = weightMin
			face.weightMax = weightMax
			face.weight = weightMin + (weightMax-weightMin)/2
		}
		if stretchMin, stretchMax, ok := cssFontStretchRange(registration.Stretch); ok {
			face.stretchMin = stretchMin
			face.stretchMax = stretchMax
			face.stretch = stretchMin + (stretchMax-stretchMin)/2
		}
		face.unicodeRanges = parseSFNTUnicodeRanges(registration.UnicodeRange)
	}
	return set, nil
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
	fonts  []*FontContainer
	faces  []sfntFaceInfo
	shaper SFNTShaper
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
		face := sfntFaceInfo{family: names.Family, subfamily: names.Subfamily, weight: 400, stretch: 200, stretchMin: 200, stretchMax: 200, style: "normal"}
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
			if len(os2) >= 64 && binary.BigEndian.Uint16(os2[62:64])&1 != 0 {
				face.style = "italic"
			}
		}
		face.weightMin, face.weightMax = face.weight, face.weight
		face.genericFamily = sfntGenericFamily(font)
		subfamily := strings.ToLower(face.subfamily)
		if strings.Contains(subfamily, "oblique") {
			face.style = "oblique"
			face.styleAngleMin, face.styleAngleMax = 14, 14
		}
		if strings.Contains(subfamily, "italic") {
			face.style = "italic"
		}
		set.fonts[i] = font
		set.faces[i] = face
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

func sfntVariationCoordinatesForStyle(font *FontContainer, style TextStyle, coordinates map[string]float64) (map[string]float64, error) {
	if font == nil {
		return coordinates, nil
	}
	axes, err := font.VariationAxes()
	if err != nil {
		return nil, err
	}
	var widthAxis, weightAxis, italicAxis, slantAxis *FontVariationAxis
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
		}
	}
	var width, weight, italic, slant float64
	var applyWidth, applyWeight, applyItalic, applySlant bool
	requestedStyle, angleMin, angleMax, styleOK := parseCSSFontStyleDescriptor(style.FontStyle)
	if !styleOK {
		requestedStyle, angleMin, angleMax = "normal", 0, 0
	}
	if italicAxis != nil {
		if _, explicit := coordinates["ital"]; !explicit {
			if requestedStyle == "italic" {
				italic = 1
			}
			italic = math.Max(italicAxis.MinValue, math.Min(italicAxis.MaxValue, italic))
			applyItalic = true
		}
	}
	if slantAxis != nil {
		if _, explicit := coordinates["slnt"]; !explicit {
			if requestedStyle == "oblique" {
				slant = -(angleMin + angleMax) / 2
			}
			slant = math.Max(slantAxis.MinValue, math.Min(slantAxis.MaxValue, slant))
			applySlant = true
		}
	}
	if widthAxis != nil {
		if _, explicit := coordinates["wdth"]; !explicit {
			width = float64(cssFontStretch(style.FontStretch)) / 2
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
			weight = float64(cssFontWeight(style.FontWeight))
			if weight < weightAxis.MinValue {
				weight = weightAxis.MinValue
			}
			if weight > weightAxis.MaxValue {
				weight = weightAxis.MaxValue
			}
			applyWeight = true
		}
	}
	if !applyWidth && !applyWeight && !applyItalic && !applySlant {
		return coordinates, nil
	}
	result := make(map[string]float64, len(coordinates)+4)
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
		coordinates, err := sfntVariationCoordinatesForStyle(shaper.Font, style, shaper.VariationCoordinates)
		if err != nil {
			return ShapedText{}, err
		}
		shaper.VariationCoordinates = coordinates
		return shaper.ShapeText(text, style)
	}
	graphemes := splitSFNTGraphemeClusters(text)
	orderedFaces := s.fontsForStyle(style)
	type fontRun struct {
		font *FontContainer
		text strings.Builder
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
		if err != nil {
			return ShapedText{}, fmt.Errorf("goheadless: select font for grapheme %q: %w", grapheme, err)
		}
		if len(runs) == 0 || runs[len(runs)-1].font != font {
			runs = append(runs, fontRun{font: font})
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
		shaped, err := shaper.ShapeText(run.text.String(), style)
		if err != nil {
			return ShapedText{}, err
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
	joinNext := false
	for i := 1; i < len(runes); i++ {
		prev, current := runes[i-1], runes[i]
		prevClass, currentClass := hangulGraphemeClass(prev), hangulGraphemeClass(current)
		attach := false
		if prev == '\r' && current == '\n' {
			// GB3: CR and LF form one cluster even though both are controls.
			attach = true
		} else if !isSFNTGraphemeControl(prev) && !isSFNTGraphemeControl(current) {
			// GB4/GB5: controls form standalone clusters; in particular, an
			// Extend character must not attach across a control boundary.
			attach = joinNext || prev == '\u200d' || current == '\u200d' ||
				isSFNTGraphemeExtend(current) || isSFNTGraphemePrepend(prev) ||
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
		} else if !isSFNTGraphemeExtend(current) && current != '\u200d' {
			regionalCount = 0
		}
		if !attach {
			clusters = append(clusters, string(runes[start:i]))
			start = i
		}
		joinNext = current == '\u200d'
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
		if isSFNTGraphemeExtend(r) {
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

func isSFNTGraphemeControl(r rune) bool {
	if r == '\u200d' || isSFNTGraphemeExtend(r) || isSFNTGraphemePrepend(r) {
		return false
	}
	return unicode.Is(unicode.Cc, r) || unicode.Is(unicode.Cf, r)
}

func isSFNTGraphemeExtend(r rune) bool {
	return r == '\u200c' || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) ||
		unicode.Is(unicode.Me, r) || isUnicodeVariationSelector(r) ||
		(r >= 0x1f3fb && r <= 0x1f3ff) || (r >= 0xe0020 && r <= 0xe007f)
}

func isSFNTGraphemePrepend(r rune) bool {
	return r >= 0x0600 && r <= 0x0605 || r == 0x06dd || r == 0x070f ||
		r == 0x0890 || r == 0x0891 || r == 0x08e2 || r == 0x0d4e ||
		r == 0x110bd || r == 0x110cd || r >= 0x111c2 && r <= 0x111c3 ||
		r == 0x1193f || r == 0x11941 || r == 0x11a3a ||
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

// parseSFNTUnicodeRanges parses CSS unicode-range tokens (single code points,
// inclusive ranges, and trailing-question-mark wildcards). An empty or invalid
// descriptor is treated as unrestricted, matching the CSS initial value.
func parseSFNTUnicodeRanges(value string) []sfntUnicodeRange {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	ranges := make([]sfntUnicodeRange, 0, len(parts))
	for _, part := range parts {
		token := strings.ToUpper(strings.TrimSpace(part))
		if !strings.HasPrefix(token, "U+") {
			return nil
		}
		spec := token[2:]
		if len(spec) == 0 {
			return nil
		}
		var first, last uint64
		if strings.Contains(spec, "?") {
			// CSS wildcard ranges only permit trailing question marks.
			if len(spec) > 6 {
				return nil
			}
			prefix := strings.TrimRight(spec, "?")
			if strings.Contains(prefix, "?") {
				return nil
			}
			low := uint64(0)
			if prefix != "" {
				parsed, err := strconv.ParseUint(prefix, 16, 32)
				if err != nil {
					return nil
				}
				low = parsed
			}
			width := len(spec) - len(prefix)
			first = low << (4 * width)
			last = first + (uint64(1) << (4 * width)) - 1
		} else if strings.Contains(spec, "-") {
			bounds := strings.Split(spec, "-")
			if len(bounds) != 2 || len(bounds[0]) == 0 || len(bounds[1]) == 0 || len(bounds[0]) > 6 || len(bounds[1]) > 6 {
				return nil
			}
			var err error
			first, err = strconv.ParseUint(bounds[0], 16, 32)
			if err != nil {
				return nil
			}
			last, err = strconv.ParseUint(bounds[1], 16, 32)
			if err != nil {
				return nil
			}
		} else {
			if len(spec) > 6 {
				return nil
			}
			parsed, err := strconv.ParseUint(spec, 16, 32)
			if err != nil {
				return nil
			}
			first, last = parsed, parsed
		}
		if first > last || last > 0x10ffff {
			return nil
		}
		ranges = append(ranges, sfntUnicodeRange{first: rune(first), last: rune(last)})
	}
	return ranges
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
		// Variation selectors and ZWJ are shaping controls, not independently
		// rendered characters. They must not disqualify a face whose unicode-range
		// covers the visible base characters in the grapheme.
		if char == '\u200d' || isUnicodeVariationSelector(char) {
			continue
		}
		covered := false
		for _, allowed := range ranges {
			if char >= allowed.first && char <= allowed.last {
				covered = true
				break
			}
		}
		if !covered {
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
	weight := cssFontWeight(style.FontWeight)
	stretch := cssFontStretch(style.FontStretch)
	requestedStyle := strings.ToLower(strings.TrimSpace(style.FontStyle))
	if requestedStyle == "" {
		requestedStyle = "normal"
	}
	for _, family := range families {
		matches := make([]int, 0)
		generic := isCSSGenericFontFamily(family)
		for i, face := range s.faces {
			if (!generic && strings.EqualFold(face.family, family)) || (generic && face.genericFamily == family) {
				matches = append(matches, i)
			}
		}
		sort.SliceStable(matches, func(i, j int) bool {
			a, b := s.faces[matches[i]], s.faces[matches[j]]
			sa, sb := cssFontStyleRangeDistance(requestedStyle, a.style, a.styleAngleMin, a.styleAngleMax), cssFontStyleRangeDistance(requestedStyle, b.style, b.styleAngleMin, b.styleAngleMax)
			if sa != sb {
				return sa < sb
			}
			wa, wb := cssFontStretchRangeDistance(stretch, a.stretchMin, a.stretchMax), cssFontStretchRangeDistance(stretch, b.stretchMin, b.stretchMax)
			if wa != wb {
				return wa < wb
			}
			da, db := cssFontWeightRangeDistance(weight, a.weightMin, a.weightMax), cssFontWeightRangeDistance(weight, b.weightMin, b.weightMax)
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
	for i := range s.fonts {
		if !used[i] {
			ordered = append(ordered, i)
		}
	}
	return ordered
}

func parseCSSFontFamilyList(value string) []string {
	var result []string
	start := 0
	var quote byte
	escaped := false
	for i := 0; i < len(value); i++ {
		c := value[i]
		if escaped {
			escaped = false
			continue
		}
		if quote != 0 {
			if c == 92 {
				escaped = true
			} else if c == quote {
				quote = 0
			}
			continue
		}
		if c == 39 || c == 34 {
			quote = c
			continue
		}
		if c == ',' {
			if family := strings.Trim(strings.TrimSpace(value[start:i]), "'\""); family != "" {
				result = append(result, family)
			}
			start = i + 1
		}
	}
	if family := strings.Trim(strings.TrimSpace(value[start:]), "'\""); family != "" {
		result = append(result, family)
	}
	return result
}

func cssFontStretch(value string) int {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "normal", "100%":
		return 200
	case "ultra-condensed":
		return 100
	case "extra-condensed":
		return 125
	case "condensed":
		return 150
	case "semi-condensed":
		return 175
	case "semi-expanded":
		return 225
	case "expanded":
		return 250
	case "extra-expanded":
		return 300
	case "ultra-expanded":
		return 400
	}
	value = strings.TrimSpace(value)
	if strings.HasSuffix(value, "%") {
		value = strings.TrimSpace(strings.TrimSuffix(value, "%"))
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed <= 0 || parsed > 1000 {
		return 200
	}
	return int(math.Round(parsed * 2))
}

// cssFontStretchRange parses the @font-face font-stretch descriptor. A
// single value creates an exact face; two values describe a variable face's
// inclusive supported range. Invalid descriptors leave the font's intrinsic
// OS/2 width class untouched.
func cssFontStretchRange(value string) (int, int, bool) {
	parts := strings.Fields(strings.TrimSpace(value))
	if len(parts) < 1 || len(parts) > 2 {
		return 0, 0, false
	}
	minimum, ok := cssFontStretchValue(parts[0])
	if !ok {
		return 0, 0, false
	}
	maximum := minimum
	if len(parts) == 2 {
		maximum, ok = cssFontStretchValue(parts[1])
		if !ok || maximum < minimum {
			return 0, 0, false
		}
	}
	return minimum, maximum, true
}

func cssFontStretchValue(value string) (int, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "ultra-condensed":
		return 100, true
	case "extra-condensed":
		return 125, true
	case "condensed":
		return 150, true
	case "semi-condensed":
		return 175, true
	case "", "normal":
		return 200, true
	case "semi-expanded":
		return 225, true
	case "expanded":
		return 250, true
	case "extra-expanded":
		return 300, true
	case "ultra-expanded":
		return 400, true
	}
	value = strings.TrimSpace(value)
	if !strings.HasSuffix(value, "%") {
		return 0, false
	}
	number := strings.TrimSpace(strings.TrimSuffix(value, "%"))
	parsed, err := strconv.ParseFloat(number, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed <= 0 || parsed > 1000 {
		return 0, false
	}
	return int(math.Round(parsed * 2)), true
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
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(value)))
	if len(parts) < 1 || len(parts) > 2 {
		return 0, 0, false
	}
	parse := func(part string) (int, bool) {
		switch part {
		case "normal":
			return 400, true
		case "bold":
			return 700, true
		}
		weight, err := strconv.Atoi(part)
		return weight, err == nil && weight >= 1 && weight <= 1000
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
			if requestedMin >= availableMin && requestedMax <= availableMax {
				return 0
			}
			gap := math.Max(availableMin-requestedMax, requestedMin-availableMax)
			if gap < 0 {
				gap = 0
			}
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
	case "serif", "sans-serif", "monospace", "cursive", "fantasy":
		return true
	default:
		return false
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
