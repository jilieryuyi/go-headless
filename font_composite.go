package goheadless

import (
 "encoding/binary"
 "fmt"
 "math"
)

// GlyphOutline reads unhinted TrueType outlines, including composite glyphs
// with XY offsets or point-to-point attachment.
const maxGlyphOutlineComponents = 4096


type compositeGlyphComponent struct {
	flags uint16
	glyph uint16
	arg1, arg2 int
	argsAreXY bool
	a, b, c, d float64
}

// variedOffset returns the component translation after applying the serialized
// XY offset rules and the gvar component pseudo-point delta. For point-attached
// components the caller supplies the attachment-derived base translation; the
// gvar delta is still an additive translation in the parent coordinate space.
// compositeGlyphVariationDeltas decodes the component pseudo-point and
// phantom-point variation domain for one composite glyph. The first
// componentCount entries correspond exactly to serialized component order.
func (f *FontContainer) compositeGlyphVariationDeltas(glyph uint16, componentCount int, overrides map[string]float64) ([]GlyphPoint, error) {
	if componentCount < 0 || componentCount > maxGlyphOutlineComponents {
		return nil, fmt.Errorf("goheadless: composite gvar component count exceeds limit")
	}
	pointCount := componentCount + 4
	zero := func() []GlyphPoint { return make([]GlyphPoint, pointCount) }
	axes, err := f.VariationAxes()
	if err != nil { return nil, err }
	normalized, err := f.NormalizeVariationCoordinates(overrides)
	if err != nil { return nil, err }
	table, err := f.parsedGvar()
	if err != nil { return nil, err }
	if table == nil { return zero(), nil }
	coordinates := make([]float64, len(axes))
	for i, axis := range axes { coordinates[i] = normalized[axis.Tag] }
	glyphData, err := table.glyphVariationData(glyph)
	if err != nil { return nil, err }
	if len(glyphData.tuples) == 0 { return zero(), nil }
	tuples, err := glyphData.decodeTupleVariations(pointCount)
	if err != nil { return nil, err }
	return applyGvarCompositeTupleVariations(componentCount, tuples, coordinates)
}

func (component compositeGlyphComponent) variedOffset(dx, dy float64, delta GlyphPoint) (float64, float64) {
	if component.argsAreXY {
		if component.flags&0x800 != 0 {
			dx, dy = component.a*dx+component.c*dy, component.b*dx+component.d*dy
		}
		if component.flags&4 != 0 {
			dx, dy = math.Round(dx), math.Round(dy)
		}
	}
	dx += float64(delta.X)
	dy += float64(delta.Y)
	return dx, dy
}

type compositeGlyphComponents struct {
	components []compositeGlyphComponent
	instructions []byte
}

// parseCompositeGlyphComponents preserves the serialized component records
// independently of the flattened outline. gvar addresses this component order,
// not the expanded contour point order.
func parseCompositeGlyphComponents(data []byte) (compositeGlyphComponents, error) {
	var result compositeGlyphComponents
	fail := func(reason string) (compositeGlyphComponents, error) {
		return compositeGlyphComponents{}, fmt.Errorf("goheadless: invalid composite glyph: %s", reason)
	}
	if len(data) < 10 || int16(binary.BigEndian.Uint16(data)) != -1 {
		return fail("invalid composite glyph header")
	}
	u16 := func(p []byte) uint16 { return binary.BigEndian.Uint16(p) }
	if int16(u16(data[2:])) > int16(u16(data[6:])) || int16(u16(data[4:])) > int16(u16(data[8:])) {
		return fail("invalid composite bounding box")
	}
	pos := 10
	for {
		if len(result.components) >= maxGlyphOutlineComponents {
			return fail("component budget exceeded")
		}
		if pos+4 > len(data) {
			return fail("truncated component header")
		}
		flags, glyph := u16(data[pos:]), u16(data[pos+2:])
		pos += 4
		if flags & ^uint16(0x1fef) != 0 {
			return fail("reserved component flags")
		}
		index := len(result.components)
		if flags&0x0400 != 0 && index != 0 {
			return fail("OVERLAP_COMPOUND on non-first component")
		}
		if index == 0 && flags&2 == 0 {
			return fail("first component requires XY arguments")
		}
		if flags&0x120 == 0x120 {
			return fail("instructions flag before final component")
		}
		if flags&0x1800 == 0x1800 {
			return fail("conflicting scaled and unscaled offset flags")
		}
		component := compositeGlyphComponent{flags: flags, glyph: glyph, argsAreXY: flags&2 != 0, a: 1, d: 1}
		if flags&1 != 0 {
			if pos+4 > len(data) { return fail("truncated word arguments") }
			if component.argsAreXY {
				component.arg1 = int(int16(u16(data[pos:])))
				component.arg2 = int(int16(u16(data[pos+2:])))
			} else {
				component.arg1 = int(u16(data[pos:]))
				component.arg2 = int(u16(data[pos+2:]))
			}
			pos += 4
		} else {
			if pos+2 > len(data) { return fail("truncated byte arguments") }
			if component.argsAreXY {
				component.arg1 = int(int8(data[pos]))
				component.arg2 = int(int8(data[pos+1]))
			} else {
				component.arg1 = int(data[pos])
				component.arg2 = int(data[pos+1])
			}
			pos += 2
		}
		read := func() (float64, bool) {
			if pos+2 > len(data) { return 0, false }
			value := float64(int16(u16(data[pos:]))) / 16384
			pos += 2
			return value, true
		}
		switch flags & 0xc8 {
		case 0:
		case 8:
			value, ok := read(); if !ok { return fail("truncated uniform scale") }
			component.a, component.d = value, value
		case 0x40:
			value, ok := read(); if !ok { return fail("truncated x/y scale") }; component.a = value
			value, ok = read(); if !ok { return fail("truncated y scale") }; component.d = value
		case 0x80:
			values := []*float64{&component.a, &component.b, &component.c, &component.d}
			names := []string{"a", "b", "c", "d"}
			for i := range values {
				value, ok := read(); if !ok { return fail("truncated 2x2 matrix coefficient " + names[i]) }
				*values[i] = value
			}
		default:
			return fail("transformed coordinate out of range")
		}
		result.components = append(result.components, component)
		if flags&0x20 == 0 {
			if flags&0x100 != 0 {
				if pos+2 > len(data) { return fail("truncated composite instruction length") }
				n := int(u16(data[pos:])); pos += 2
				if n > len(data)-pos { return fail("truncated composite instruction payload") }
				result.instructions = append([]byte(nil), data[pos:pos+n]...)
				pos += n
			}
			break
		}
	}
	if len(data)-pos > 3 {
		return fail("invalid composite structure")
	}
	for _, padding := range data[pos:] {
		if padding != 0 { return fail("invalid composite structure") }
	}
	return result, nil
}

func (f *FontContainer) GlyphOutline(glyph uint16) (GlyphOutline,error) {
 if err:=f.validateGlyphLocations();err!=nil{return GlyphOutline{},err}
 budget:=&glyphOutlineBudget{}
 if maxp,ok:=f.Table("maxp");ok && len(maxp)>=4 && binary.BigEndian.Uint32(maxp[:4])==0x00010000 {
  if len(maxp)<32{return GlyphOutline{},fmt.Errorf("goheadless: invalid maxp table: truncated version 1.0")}
  budget.maxCompositePoints=int(binary.BigEndian.Uint16(maxp[10:]))
  budget.maxCompositeContours=int(binary.BigEndian.Uint16(maxp[12:]))
  budget.maxComponentElements=int(binary.BigEndian.Uint16(maxp[28:]))
  budget.maxComponentDepth=int(binary.BigEndian.Uint16(maxp[30:]))
  budget.hasMaxpCompositeLimits=true
 }
 return f.glyphOutline(glyph,make(map[uint16]bool),0,budget,nil,false)
}

 
// GlyphOutlinePoint returns one point from the glyph's fully expanded outline.
// Point indices follow TrueType contour order; for composite glyphs this is
// the flattened component order after each component transform and attachment.

 // GlyphOutlineAtVariation expands simple and composite outlines after applying
 // gvar deltas at the requested user-space axis coordinates.
 func (f *FontContainer) GlyphOutlineAtVariation(glyph uint16, overrides map[string]float64) (GlyphOutline, error) {
  if err := f.validateGlyphLocations(); err != nil { return GlyphOutline{}, err }
  budget := &glyphOutlineBudget{}
  if maxp, ok := f.Table("maxp"); ok && len(maxp) >= 4 && binary.BigEndian.Uint32(maxp[:4]) == 0x00010000 {
   if len(maxp) < 32 { return GlyphOutline{}, fmt.Errorf("goheadless: invalid maxp table: truncated version 1.0") }
   budget.maxCompositePoints = int(binary.BigEndian.Uint16(maxp[10:]))
   budget.maxCompositeContours = int(binary.BigEndian.Uint16(maxp[12:]))
   budget.maxComponentElements = int(binary.BigEndian.Uint16(maxp[28:]))
   budget.maxComponentDepth = int(binary.BigEndian.Uint16(maxp[30:]))
   budget.hasMaxpCompositeLimits = true
  }
  return f.glyphOutline(glyph, make(map[uint16]bool), 0, budget, overrides, true)
 }

func (f *FontContainer) GlyphOutlinePoint(glyph, pointIndex uint16) (GlyphPoint, error) {
	outline, err := f.GlyphOutline(glyph)
	if err != nil {
		return GlyphPoint{}, err
	}
	index := int(pointIndex)
	for _, contour := range outline.Contours {
		if index < len(contour) {
			return contour[index], nil
		}
		index -= len(contour)
	}
	return GlyphPoint{}, fmt.Errorf("goheadless: glyph %d outline point index %d out of range", glyph, pointIndex)
}

func (f *FontContainer) glyphOutline(glyph uint16, active map[uint16]bool, depth int, budget *glyphOutlineBudget, overrides map[string]float64, vary bool) (GlyphOutline,error) {
 var out GlyphOutline
 if depth>32||active[glyph]{return out,fmt.Errorf("goheadless: invalid composite glyph: recursion depth or cycle")}
 glyphBytes,err:=f.glyphData(glyph);if err!=nil{return out,err}
 if len(glyphBytes)==0{return out,nil}
 if len(glyphBytes)<10{return out,fmt.Errorf("goheadless: invalid composite glyph: short glyph header")}
 u16:=func(p []byte)uint16{return binary.BigEndian.Uint16(p)}
 contours:=int16(u16(glyphBytes))
 if contours>=0{
  if vary {
   outline, _, variationErr := f.simpleGlyphOutlineAndPhantomAtVariation(glyph, overrides)
   if variationErr != nil { return out, fmt.Errorf("goheadless: simple glyph %d outline: %w", glyph, variationErr) }
   return outline, nil
  }
  outline,err:=f.simpleGlyphOutline(glyph,budget)
  if err!=nil{return out,fmt.Errorf("goheadless: simple glyph %d outline: %w",glyph,err)}
  return outline,nil
 }
 if contours!=-1{return out,fmt.Errorf("goheadless: invalid composite glyph: invalid contour count")}
 if budget.hasMaxpCompositeLimits && depth+1>budget.maxComponentDepth { return out,fmt.Errorf("goheadless: invalid composite glyph: maxp maxComponentDepth exceeded") }
 // Composite glyphs use the same signed bounding-box header as simple glyphs.
 if int16(u16(glyphBytes[2:]))>int16(u16(glyphBytes[6:])) || int16(u16(glyphBytes[4:]))>int16(u16(glyphBytes[8:])) { return out,fmt.Errorf("goheadless: invalid composite glyph: invalid composite bounding box") }
 active[glyph]=true;defer delete(active,glyph)
 componentDeltas := []GlyphPoint(nil)
 if vary {
  parsed, parseErr := parseCompositeGlyphComponents(glyphBytes)
  if parseErr != nil { return out, parseErr }
  componentDeltas, err = f.compositeGlyphVariationDeltas(glyph, len(parsed.components), overrides)
  if err != nil { return out, fmt.Errorf("goheadless: composite glyph %d variation: %w", glyph, err) }
 }
 pos:=10;total:=0;componentIndex:=0
 for {
  if pos+4>len(glyphBytes){return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated component header")}
  flags,id:=u16(glyphBytes[pos:]),u16(glyphBytes[pos+2:]);pos+=4
  // Reject reserved composite-component flag bits instead of silently
  // interpreting malformed records as valid component transforms.
  if flags & ^uint16(0x1fef) != 0 { return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: reserved component flags") }
  // OVERLAP_COMPOUND is metadata for the composite glyph and belongs
  // only on its first component record.
  if flags&0x0400!=0 && componentIndex!=0 { return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: OVERLAP_COMPOUND on non-first component") }
  componentIndex++
  if budget.hasMaxpCompositeLimits && componentIndex>budget.maxComponentElements { return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: maxp maxComponentElements exceeded") }
  // The first component establishes the composite origin and must use XY
  // arguments; point-number attachment is only meaningful after points exist.
  if componentIndex==1 && flags&2==0 { return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: first component requires XY arguments") }
  // Instructions are stored after the final component, never before another component.
  if flags&0x120==0x120 { return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: instructions flag before final component") }
  budget.components++
  if budget.components > maxGlyphOutlineComponents { return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: component budget exceeded") }
  var dx,dy float64
  var parentPoint,childPoint int
  if flags&1!=0{
   if pos+4>len(glyphBytes){return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated word arguments")}
   if flags&2!=0{dx=float64(int16(u16(glyphBytes[pos:])));dy=float64(int16(u16(glyphBytes[pos+2:])))}else{parentPoint=int(u16(glyphBytes[pos:]));childPoint=int(u16(glyphBytes[pos+2:]))};pos+=4
  }else{
   if pos+2>len(glyphBytes){return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated byte arguments")}
   if flags&2!=0{dx=float64(int8(glyphBytes[pos]));dy=float64(int8(glyphBytes[pos+1]))}else{parentPoint=int(glyphBytes[pos]);childPoint=int(glyphBytes[pos+1])};pos+=2
  }
  a,matrixB,c,d:=1.0,0.0,0.0,1.0
  read:=func()(float64,bool){if pos+2>len(glyphBytes){return 0,false};v:=float64(int16(u16(glyphBytes[pos:])))/16384;pos+=2;return v,true}
  switch flags&0xc8 {
  case 0:
  case 8:
   v,ok:=read();if !ok{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated uniform scale")};a=v;d=v
  case 0x40:
   var ok bool;a,ok=read();if !ok{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated x/y scale")};d,ok=read();if !ok{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated y scale")}
  case 0x80:
   var ok bool;a,ok=read();if !ok{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated 2x2 matrix coefficient a")};matrixB,ok=read();if !ok{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated 2x2 matrix coefficient b")};c,ok=read();if !ok{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated 2x2 matrix coefficient c")};d,ok=read();if !ok{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated 2x2 matrix coefficient d")}
  default:return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: transformed coordinate out of range")
  }
  if flags&0x1800==0x1800{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: conflicting scaled and unscaled offset flags")}
  componentRecord := compositeGlyphComponent{flags: flags, glyph: id, argsAreXY: flags&2 != 0, a: a, b: matrixB, c: c, d: d}
  // Keep base and variable component placement on one code path. A zero
  // pseudo-point delta preserves the existing non-variation outline result.
  child,err:=f.glyphOutline(id,active,depth+1,budget,overrides,vary);if err!=nil{return GlyphOutline{},fmt.Errorf("goheadless: composite component glyph %d: %w",id,err)}
  if flags&2==0{
   pointAt:=func(o GlyphOutline,n int)(GlyphPoint,bool){for _,c:=range o.Contours{if n<len(c){return c[n],true};n-=len(c)};return GlyphPoint{},false}
   p,ok:=pointAt(out,parentPoint);if !ok{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: parent point index %d out of range",parentPoint)}
   q,ok:=pointAt(child,childPoint);if !ok{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: child point index %d out of range",childPoint)}
   dx=float64(p.X)-(a*float64(q.X)+c*float64(q.Y));dy=float64(p.Y)-(matrixB*float64(q.X)+d*float64(q.Y))
  }
  var componentDelta GlyphPoint
  if vary {
   if componentIndex-1 >= len(componentDeltas)-4 { return GlyphOutline{}, fmt.Errorf("goheadless: invalid composite gvar component delta index") }
   componentDelta = componentDeltas[componentIndex-1]
  }
  dx, dy = componentRecord.variedOffset(dx, dy, componentDelta)
  for _,contour:=range child.Contours{
   total+=len(contour)
   if budget.hasMaxpCompositeLimits && (total>budget.maxCompositePoints || len(out.Contours)+1>budget.maxCompositeContours) {
    return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: maxp composite point or contour limit exceeded")
   }
   if total>maxGlyphOutlinePoints || len(contour)>maxGlyphOutlinePoints-budget.points { return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: expanded point budget exceeded") }
   budget.points += len(contour)
   dst:=make([]GlyphPoint,len(contour))
   for i,p:=range contour{x,y:=a*float64(p.X)+c*float64(p.Y)+dx,matrixB*float64(p.X)+d*float64(p.Y)+dy
    if math.Abs(x)>1<<30||math.Abs(y)>1<<30{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: invalid composite structure")}
    dst[i]=GlyphPoint{int(math.Round(x)),int(math.Round(y)),p.OnCurve}
   }
   out.Contours=append(out.Contours,dst)
  }
  if flags&0x20==0{
   if flags&0x100!=0{
    if pos+2>len(glyphBytes){return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated composite instruction length")}
    n:=int(u16(glyphBytes[pos:]));pos+=2
    if n>len(glyphBytes)-pos{return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: truncated composite instruction payload")}
    pos+=n
   }
   break
  }
 }
 // loca glyph offsets are two-byte aligned, so a glyph may carry at most
 // one zero byte after its final component or instruction payload.
 if len(glyphBytes)-pos>3 { return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: invalid composite structure") }
 for _, padding := range glyphBytes[pos:] { if padding != 0 { return GlyphOutline{},fmt.Errorf("goheadless: invalid composite glyph: invalid composite structure") } }
 return out,nil
}
