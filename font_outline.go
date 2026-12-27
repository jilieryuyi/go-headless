package goheadless

import (
 "encoding/binary"
 "errors"
	"fmt"
)

// GlyphPoint is a TrueType outline point in font design units.
type GlyphPoint struct { X,Y int; OnCurve bool }
// GlyphOutline contains contours of a simple TrueType glyph.
type GlyphOutline struct { Contours [][]GlyphPoint }

// SimpleGlyphOutline reads an unhinted simple glyf outline. Composite glyphs
// are deliberately rejected until component transforms are implemented.
const maxGlyphOutlinePoints = 1 << 20

// glyphOutlineBudget bounds allocations across a complete composite expansion.
type glyphOutlineBudget struct {
 points int
 components int
 maxComponentElements int
 maxComponentDepth int
 maxCompositePoints int
 maxCompositeContours int
 hasMaxpCompositeLimits bool
}

// SimpleGlyphOutlineAtVariation returns a simple glyph outline after applying
// gvar tuple deltas at the requested user-space axis coordinates. Coordinates
// are normalized through fvar/avar. Composite glyphs remain unsupported.
func (f *FontContainer) SimpleGlyphOutlineAtVariation(glyph uint16, overrides map[string]float64) (GlyphOutline, error) {
	outline, _, err := f.simpleGlyphOutlineAndPhantomAtVariation(glyph, overrides)
	return outline, err
}

// simpleGlyphOutlineAndPhantomAtVariation returns the varied simple outline
// and the four accumulated phantom-point deltas. Keeping both results together
// lets metric callers use gvar without decoding and weighting tuple data twice.
func (f *FontContainer) simpleGlyphOutlineAndPhantomAtVariation(glyph uint16, overrides map[string]float64) (GlyphOutline, [4]GlyphPoint, error) {
	var phantom [4]GlyphPoint
	axes, err := f.VariationAxes()
	if err != nil {
		return GlyphOutline{}, phantom, err
	}
	normalized, err := f.NormalizeVariationCoordinates(overrides)
	if err != nil {
		return GlyphOutline{}, phantom, err
	}
	base, err := f.SimpleGlyphOutline(glyph)
	if err != nil {
		return GlyphOutline{}, phantom, err
	}
	table, err := f.parsedGvar()
	if err != nil {
		return GlyphOutline{}, phantom, err
	}
	if table == nil {
		return base, phantom, nil
	}
	coordinates := make([]float64, len(axes))
	for i, axis := range axes {
		coordinates[i] = normalized[axis.Tag]
	}
	glyphData, err := table.glyphVariationData(glyph)
	if err != nil {
		return GlyphOutline{}, phantom, err
	}
	if len(glyphData.tuples) == 0 {
		return base, phantom, nil
	}
	pointCount := 4
	flatCount := 0
	for _, contour := range base.Contours {
		if len(contour) > maxGlyphOutlinePoints-flatCount {
			return GlyphOutline{}, phantom, errors.New("goheadless: gvar outline point budget exceeded")
		}
		flatCount += len(contour)
	}
	pointCount += flatCount
	tuples, err := glyphData.decodeTupleVariations(pointCount)
	if err != nil {
		return GlyphOutline{}, phantom, err
	}
	varied, phantom, err := applyGvarTupleVariationsToOutline(base, tuples, coordinates)
	if err != nil {
		return GlyphOutline{}, [4]GlyphPoint{}, err
	}
	return varied, phantom, nil
}

// glyphOutlineAndPhantomAtVariation returns the base and varied outline plus
// the four gvar phantom-point deltas for either a simple or composite glyph.
// Composite phantom deltas use the component pseudo-point count as their base.
func (f *FontContainer) glyphOutlineAndPhantomAtVariation(glyph uint16, overrides map[string]float64) (GlyphOutline, GlyphOutline, [4]GlyphPoint, error) {
	var phantom [4]GlyphPoint
	data, err := f.glyphData(glyph)
	if err != nil {
		return GlyphOutline{}, GlyphOutline{}, phantom, err
	}
	if len(data) == 0 || int16(binary.BigEndian.Uint16(data)) >= 0 {
		base, baseErr := f.SimpleGlyphOutline(glyph)
		if baseErr != nil {
			return GlyphOutline{}, GlyphOutline{}, phantom, baseErr
		}
		varied, phantom, variationErr := f.simpleGlyphOutlineAndPhantomAtVariation(glyph, overrides)
		if variationErr != nil {
			return GlyphOutline{}, GlyphOutline{}, [4]GlyphPoint{}, variationErr
		}
		return base, varied, phantom, nil
	}
	if len(data) < 10 || int16(binary.BigEndian.Uint16(data)) != -1 {
		return GlyphOutline{}, GlyphOutline{}, phantom, errors.New("goheadless: invalid glyph type for variation metrics")
	}
	components, err := parseCompositeGlyphComponents(data)
	if err != nil {
		return GlyphOutline{}, GlyphOutline{}, phantom, err
	}
	base, err := f.GlyphOutline(glyph)
	if err != nil {
		return GlyphOutline{}, GlyphOutline{}, phantom, err
	}
	varied, err := f.GlyphOutlineAtVariation(glyph, overrides)
	if err != nil {
		return GlyphOutline{}, GlyphOutline{}, phantom, err
	}
	deltas, err := f.compositeGlyphVariationDeltas(glyph, len(components.components), overrides)
	if err != nil {
		return GlyphOutline{}, GlyphOutline{}, phantom, err
	}
	if len(deltas) != len(components.components)+4 {
		return GlyphOutline{}, GlyphOutline{}, phantom, errors.New("goheadless: invalid composite gvar phantom-point domain")
	}
	copy(phantom[:], deltas[len(deltas)-4:])
	return base, varied, phantom, nil
}

func (f *FontContainer) SimpleGlyphOutline(glyph uint16) (GlyphOutline,error) {
 if err:=f.validateGlyphLocations();err!=nil{return GlyphOutline{},err}
 return f.simpleGlyphOutline(glyph, &glyphOutlineBudget{})
}

// validateGlyphLocations checks the complete index once at each public outline
// entry point, including offsets unrelated to the requested glyph.
func (f *FontContainer) validateGlyphLocations() error {
 bad:=errors.New("goheadless: invalid glyph location data")
 m,err:=f.Metrics();if err!=nil{return err}
 head,ok:=f.Table("head");if !ok||len(head)<54{return bad}
 loca,ok:=f.Table("loca");if !ok{return bad}
 glyf,ok:=f.Table("glyf");if !ok{return bad}
 locaFormat:=int16(binary.BigEndian.Uint16(head[50:]))
 entrySize:=2
 if locaFormat==1{entrySize=4}else if locaFormat!=0{return bad}
 expected:=entrySize*(int(m.GlyphCount)+1)
 if len(loca)!=expected{return bad}
 readOffset:=func(index int)uint32{
  if entrySize==2{return uint32(binary.BigEndian.Uint16(loca[index*2:]))*2}
  return binary.BigEndian.Uint32(loca[index*4:])
 }
 var previous uint32
 for i:=0;i<=int(m.GlyphCount);i++ {
  offset:=readOffset(i)
  if uint64(offset)>uint64(len(glyf)) || (i>0&&offset<previous) {return bad}
  previous=offset
 }
 return nil
}

// glyphData returns one record after validating its local range. The public
// outline entry points validate the complete loca index before decoding.
func (f *FontContainer) glyphData(glyph uint16) ([]byte,error) {
 bad:=errors.New("goheadless: invalid glyph location data")
 m,err:=f.Metrics();if err!=nil{return nil,err}
 if glyph>=m.GlyphCount{return nil,bad}
 head,ok:=f.Table("head");if !ok||len(head)<54{return nil,bad}
 loca,ok:=f.Table("loca");if !ok{return nil,bad}
 glyf,ok:=f.Table("glyf");if !ok{return nil,bad}
 locaFormat:=int16(binary.BigEndian.Uint16(head[50:]))
 entrySize:=2
 if locaFormat==1{entrySize=4}else if locaFormat!=0{return nil,bad}
 if len(loca)!=entrySize*(int(m.GlyphCount)+1){return nil,bad}
 readOffset:=func(index int)uint32{
  if entrySize==2{return uint32(binary.BigEndian.Uint16(loca[index*2:]))*2}
  return binary.BigEndian.Uint32(loca[index*4:])
 }
 i:=int(glyph)
 start,end:=readOffset(i),readOffset(i+1)
 if start>end||uint64(end)>uint64(len(glyf)){return nil,bad}
 if i>0&&readOffset(i-1)>start{return nil,bad}
 if i+2<=int(m.GlyphCount)&&end>readOffset(i+2){return nil,bad}
 return glyf[int(start):int(end)],nil
}

func (f *FontContainer) simpleGlyphOutline(glyph uint16, budget *glyphOutlineBudget) (GlyphOutline, error) {
	var out GlyphOutline
	fail := func(stage string) (GlyphOutline, error) {
		return out, fmt.Errorf("goheadless: simple glyph %d outline: invalid glyph outline (%s)", glyph, stage)
	}
	b, err := f.glyphData(glyph)
	if err != nil {
		return out, err
	}
	if len(b) == 0 {
		return out, nil
	}
	if len(b) < 10 {
		return fail("truncated glyph header")
	}
	u16 := func(p []byte) uint16 { return binary.BigEndian.Uint16(p) }
	count := int(int16(u16(b)))
	if count < 0 {
		return out, errors.New("goheadless: composite glyph not supported")
	}
	// The glyf header stores signed x/y minima and maxima; reversed bounds are malformed.
	if int16(u16(b[2:])) > int16(u16(b[6:])) || int16(u16(b[4:])) > int16(u16(b[8:])) {
		return fail("invalid glyph bounds")
	}
	if count > (len(b)-10)/2 {
		return fail("contour count exceeds record bounds")
	}
	pos := 10
	ends := make([]int, count)
	points := 0
	for j := range ends {
		v := int(u16(b[pos:]))
		pos += 2
		if v < points {
			return fail("contour endpoints are not strictly increasing")
		}
		ends[j] = v
		points = v + 1
	}
	if points > maxGlyphOutlinePoints-budget.points {
		return fail("point allocation exceeds glyph budget")
	}
	budget.points += points
	if pos+2 > len(b) {
		return fail("missing instruction length")
	}
	ins := int(u16(b[pos:]))
	pos += 2
	if ins > len(b)-pos {
		return fail("instruction bytes exceed glyph record")
	}
	pos += ins
	flags := make([]byte, 0, points)
	for len(flags) < points {
		if pos >= len(b) {
			return fail("truncated point flag stream")
		}
		flag := b[pos]
		pos++
		// Bit 7 is reserved. OVERLAP_SIMPLE (bit 6) is advisory metadata
		// and is accepted on any encoded point flag below.
		if flag&0x80 != 0 {
			return fail("reserved point flag bit is set")
		}
		// OVERLAP_SIMPLE (bit 6) is advisory glyph metadata. Accept it on
		// any encoded point flag; bit 7 remains reserved.
		repeat := 1
		if flag&8 != 0 {
			if pos >= len(b) {
				return fail("truncated repeated point flag")
			}
			repeat += int(b[pos])
			pos++
		}
		if repeat > points-len(flags) {
			return fail("point flag repeat exceeds point count")
		}
		for k := 0; k < repeat; k++ {
			flags = append(flags, flag)
		}
	}
	pts := make([]GlyphPoint, points)
	for j, flag := range flags {
		pts[j].OnCurve = flag&1 != 0
	}
	for axis := 0; axis < 2; axis++ {
		// Accumulate in int64 so malformed coordinate deltas cannot overflow int
		// before the outline coordinate bound is checked (including on 32-bit hosts).
		coord := int64(0)
		for j, flag := range flags {
			short, same := byte(2), byte(16)
			if axis == 1 {
				short, same = 4, 32
			}
			delta := 0
			if flag&short != 0 {
				if pos >= len(b) {
					return fail("truncated short coordinate delta")
				}
				delta = int(b[pos])
				pos++
				if flag&same == 0 {
					delta = -delta
				}
			} else if flag&same == 0 {
				if pos+2 > len(b) {
					return fail("truncated long coordinate delta")
				}
				delta = int(int16(u16(b[pos:])))
				pos += 2
			}
			coord += int64(delta)
			if coord > 1<<30 || coord < -(1<<30) {
				return fail("coordinate exceeds safe design-unit bound")
			}
			if axis == 0 {
				pts[j].X = int(coord)
			} else {
				pts[j].Y = int(coord)
			}
		}
	}
	first := 0
	for _, last := range ends {
		out.Contours = append(out.Contours, pts[first:last+1])
		first = last + 1
	}
	// Some producers align glyf records to a four-byte boundary. Accept at
	// most three trailing zero bytes, but never treat nonzero data or an
	// unbounded suffix as padding: both usually indicate a malformed record.
	padding := b[pos:]
	if len(padding) > 3 {
		return fail("unexpected trailing glyph bytes")
	}
	for _, value := range padding {
		if value != 0 {
			return fail("nonzero trailing glyph padding")
		}
	}
	return out, nil
}
