package goheadless

import (
 "encoding/binary"
 "errors"
)

// GlyphHorizontalMetrics returns advance width and left side bearing in design units.
func (f *FontContainer) GlyphHorizontalMetrics(glyph uint16) (uint16, int16, error) {
	m, err := f.Metrics()
	if err != nil { return 0, 0, err }
	if glyph >= m.GlyphCount { return 0, 0, errors.New("goheadless: invalid glyph index") }
	hhea, ok := f.Table("hhea")
	if !ok || len(hhea) != 36 { return 0, 0, errors.New("goheadless: invalid horizontal header") }
	for _, v := range hhea[24:34] {
		if v != 0 { return 0, 0, errors.New("goheadless: invalid horizontal header reserved fields") }
	}
	n := int(binary.BigEndian.Uint16(hhea[34:36]))
	if n == 0 || n > int(m.GlyphCount) { return 0, 0, errors.New("goheadless: invalid horizontal metric count") }
	hmtx, ok := f.Table("hmtx")
	if !ok || len(hmtx) != 4*n+2*(int(m.GlyphCount)-n) { return 0, 0, errors.New("goheadless: invalid horizontal metrics") }

	metricGlyph := glyph
	// CFF fonts have no glyf/loca outline data and always use their own hmtx
	// entry. TrueType composites may redirect metrics with USE_MY_METRICS.
	if _, hasGlyf := f.Table("glyf"); hasGlyf {
		// Match the outline APIs: validate the complete loca index, not only
		// the adjacent offsets needed to retrieve the requested glyph.
		if err := f.validateGlyphLocations(); err != nil {
			return 0, 0, err
		}
		metricGlyph, err = f.compositeMetricGlyph(glyph, make(map[uint16]bool), 0)
		if err != nil { return 0, 0, err }
	}
	i := int(metricGlyph)
	if i < n {
		return binary.BigEndian.Uint16(hmtx[4*i:]), int16(binary.BigEndian.Uint16(hmtx[4*i+2:])), nil
	}
	return binary.BigEndian.Uint16(hmtx[4*(n-1):]), int16(binary.BigEndian.Uint16(hmtx[4*n+2*(i-n):])), nil
}

// compositeMetricGlyph follows USE_MY_METRICS through nested composites.
// When multiple components carry the flag, the last one takes precedence.
func (f *FontContainer) compositeMetricGlyph(glyph uint16, active map[uint16]bool, depth int) (uint16, error) {
	budget := 0
	return f.compositeMetricGlyphWithBudget(glyph, active, depth, &budget)
}

// compositeMetricGlyphWithBudget validates every component subtree while
// following USE_MY_METRICS only to select the inherited metric source.
func (f *FontContainer) compositeMetricGlyphWithBudget(glyph uint16, active map[uint16]bool, depth int, budget *int) (uint16, error) {
	if depth > 32 || active[glyph] {
		return 0, errors.New("goheadless: invalid composite metrics: recursion depth or cycle")
	}
	fontMetrics, err := f.Metrics()
	if err != nil {
		return 0, err
	}
	glyphCount := fontMetrics.GlyphCount
	data, err := f.glyphData(glyph)
	if err != nil { return 0, err }
	if len(data) == 0 { return glyph, nil }
	if len(data) < 10 { return 0, errors.New("goheadless: invalid composite metrics: short glyph header") }
	contours := int16(binary.BigEndian.Uint16(data))
	if contours >= 0 { return glyph, nil }
	if contours != -1 { return 0, errors.New("goheadless: invalid composite metrics: invalid contour count") }
	if int16(binary.BigEndian.Uint16(data[2:])) > int16(binary.BigEndian.Uint16(data[6:])) ||
		int16(binary.BigEndian.Uint16(data[4:])) > int16(binary.BigEndian.Uint16(data[8:])) {
		return 0, errors.New("goheadless: invalid composite metrics: invalid composite bounding box")
	}

	// Match GlyphOutline's maxp v1.0 limits so malformed composites cannot
	// bypass structural validation through the horizontal-metrics path.
	maxComponentElements, maxComponentDepth := 0, 0
	hasMaxpCompositeLimits := false
	if maxp, ok := f.Table("maxp"); ok && len(maxp) >= 4 && binary.BigEndian.Uint32(maxp[:4]) == 0x00010000 {
		if len(maxp) < 32 {
			return 0, errors.New("goheadless: invalid maxp table: truncated version 1.0")
		}
		maxComponentElements = int(binary.BigEndian.Uint16(maxp[28:]))
		maxComponentDepth = int(binary.BigEndian.Uint16(maxp[30:]))
		hasMaxpCompositeLimits = true
	}
	if hasMaxpCompositeLimits && depth+1 > maxComponentDepth {
		return 0, errors.New("goheadless: invalid composite metrics: maxp maxComponentDepth exceeded")
	}

	active[glyph] = true
	defer delete(active, glyph)
	pos, components := 10, 0
	selected, hasSelected := glyph, false
	for {
		if pos+4 > len(data) { return 0, errors.New("goheadless: invalid composite metrics: truncated component header") }
		flags := binary.BigEndian.Uint16(data[pos:])
		child := binary.BigEndian.Uint16(data[pos+2:])
		pos += 4
		if child >= glyphCount {
			return 0, errors.New("goheadless: invalid composite metrics: component glyph index out of range")
		}
		if flags & ^uint16(0x1fef) != 0 { return 0, errors.New("goheadless: invalid composite metrics: reserved component flags") }
		if flags&0x0800 != 0 && flags&0x1000 != 0 {
			return 0, errors.New("goheadless: invalid composite metrics: conflicting component offset flags")
		}
		components++
		(*budget)++
		if *budget > maxGlyphOutlineComponents { return 0, errors.New("goheadless: invalid composite metrics: component budget exceeded") }
		if hasMaxpCompositeLimits && components > maxComponentElements {
			return 0, errors.New("goheadless: invalid composite metrics: maxp maxComponentElements exceeded")
		}
		if flags&0x0400 != 0 && components != 1 {
			return 0, errors.New("goheadless: invalid composite metrics: OVERLAP_COMPOUND on non-first component")
		}
		if components == 1 && flags&0x0002 == 0 {
			return 0, errors.New("goheadless: invalid composite metrics: first component requires XY arguments")
		}
		// Validate every referenced subtree, not only the component selected
		// for metric inheritance. maxComponentDepth and cycle checks apply to
		// the complete composite graph.
		childMetric, childErr := f.compositeMetricGlyphWithBudget(child, active, depth+1, budget)
		if childErr != nil { return 0, childErr }
		if flags&0x0200 != 0 { selected, hasSelected = childMetric, true }
		argBytes := 2
		if flags&1 != 0 { argBytes = 4 }
		if argBytes > len(data)-pos { return 0, errors.New("goheadless: invalid composite metrics: truncated component arguments") }
		pos += argBytes
		transformBytes := 0
		switch flags & 0x00c8 {
		case 0:
		case 0x0008: transformBytes = 2
		case 0x0040: transformBytes = 4
		case 0x0080: transformBytes = 8
		default: return 0, errors.New("goheadless: invalid composite metrics: conflicting component transforms")
		}
		if transformBytes > len(data)-pos { return 0, errors.New("goheadless: invalid composite metrics: truncated component transform") }
		pos += transformBytes
		if flags&0x0020 == 0 {
			if flags&0x0100 != 0 {
				if pos+2 > len(data) { return 0, errors.New("goheadless: invalid composite metrics: truncated instruction length") }
				instructionBytes := int(binary.BigEndian.Uint16(data[pos:]))
				pos += 2
				if instructionBytes > len(data)-pos { return 0, errors.New("goheadless: invalid composite metrics: truncated instructions") }
				pos += instructionBytes
			}
			break
		}
		if flags&0x0100 != 0 { return 0, errors.New("goheadless: invalid composite metrics: instructions flag before final component") }
	}
	// Composite glyph records are aligned to two-byte loca boundaries;
	// accept at most the single zero byte needed for that alignment.
	if len(data)-pos > 3 {
		return 0, errors.New("goheadless: invalid composite metrics: invalid trailing data")
	}
	for _, padding := range data[pos:] {
		if padding != 0 {
			return 0, errors.New("goheadless: invalid composite metrics: invalid trailing data")
		}
	}
	if !hasSelected { return glyph, nil }
	return selected, nil
}
