package goheadless

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/big"
)

const (
	gvarHeaderSize       = 20
	maxGvarTupleCount    = 4095
	maxGvarDecodedValues = 1 << 20

	gvarFlagLongOffsets          = 0x0001
	gvarTupleCountMask           = 0x0fff
	gvarSharedPointNumbers       = 0x8000
	gvarTupleEmbeddedPeak        = 0x8000
	gvarTupleIntermediateRegion  = 0x4000
	gvarTuplePrivatePointNumbers = 0x2000
	gvarTupleReserved            = 0x1000
)

// gvarTable is a bounded view of a TrueType glyph-variation table. Glyph
// records are decoded on demand so a font with many glyphs does not require
// allocating one descriptor slice per glyph during table validation.
type gvarTable struct {
	data             []byte
	axisCount        int
	sharedTuples     [][]float64
	glyphDataOffset  uint64
	glyphDataOffsets []uint32
	longOffsets      bool
}

// gvarTupleVariationHeader describes one tuple's variation region and the
// byte range of its serialized point/delta payload.
type gvarTupleVariationHeader struct {
	dataSize            uint16
	tupleIndex          uint16
	peak                []float64
	start               []float64
	end                 []float64
	embeddedPeak        bool
	intermediateRegion  bool
	privatePointNumbers bool
}

// gvarGlyphVariationData is the parsed descriptor for one glyph. The packed
// point numbers and delta runs remain encoded in serializedData; a later
// processing stage will decode and apply them to outline points.
type gvarGlyphVariationData struct {
	sharedPointNumbers   bool
	allowTrailingPadding bool
	tuples               []gvarTupleVariationHeader
	serializedData       []byte
}

// parseGvarTable validates the gvar directory and shared tuples. The expected
// counts come from fvar and maxp and are checked before any decoded allocation.
func parseGvarTable(data []byte, expectedAxisCount, expectedGlyphCount int) (*gvarTable, error) {
	if len(data) < gvarHeaderSize {
		return nil, errors.New("goheadless: truncated gvar header")
	}
	if binary.BigEndian.Uint16(data[0:2]) != 1 || binary.BigEndian.Uint16(data[2:4]) != 0 {
		return nil, errors.New("goheadless: unsupported gvar version")
	}

	axisCount := int(binary.BigEndian.Uint16(data[4:6]))
	sharedTupleCount := int(binary.BigEndian.Uint16(data[6:8]))
	sharedTuplesOffset := uint64(binary.BigEndian.Uint32(data[8:12]))
	glyphCount := int(binary.BigEndian.Uint16(data[12:14]))
	flags := binary.BigEndian.Uint16(data[14:16])
	glyphDataOffset := uint64(binary.BigEndian.Uint32(data[16:20]))

	if expectedAxisCount <= 0 || expectedAxisCount > maxFvarAxes || axisCount != expectedAxisCount {
		return nil, fmt.Errorf("goheadless: gvar axis count %d does not match fvar axis count %d", axisCount, expectedAxisCount)
	}
	if expectedGlyphCount <= 0 || expectedGlyphCount > 1<<16-1 || glyphCount != expectedGlyphCount {
		return nil, fmt.Errorf("goheadless: gvar glyph count %d does not match maxp glyph count %d", glyphCount, expectedGlyphCount)
	}
	if flags & ^uint16(gvarFlagLongOffsets) != 0 {
		return nil, errors.New("goheadless: invalid gvar reserved flags")
	}

	offsetSize := 2
	if flags&gvarFlagLongOffsets != 0 {
		offsetSize = 4
	}
	offsetCount := glyphCount + 1
	if offsetCount > (len(data)-gvarHeaderSize)/offsetSize {
		return nil, errors.New("goheadless: truncated gvar glyph variation offsets")
	}
	offsetsStart := gvarHeaderSize
	offsetsEnd := offsetsStart + offsetCount*offsetSize
	if glyphDataOffset < uint64(offsetsEnd) || glyphDataOffset > uint64(len(data)) {
		return nil, errors.New("goheadless: invalid gvar glyph variation data offset")
	}

	decodedSharedValues := uint64(sharedTupleCount) * uint64(axisCount)
	if decodedSharedValues > maxGvarDecodedValues {
		return nil, errors.New("goheadless: gvar shared tuple allocation budget exceeded")
	}
	var sharedTuplesEnd uint64
	if sharedTupleCount > 0 {
		sharedBytes := decodedSharedValues * 2
		if sharedTuplesOffset < uint64(offsetsEnd) ||
			sharedTuplesOffset > uint64(len(data)) ||
			sharedBytes > uint64(len(data))-sharedTuplesOffset {
			return nil, errors.New("goheadless: invalid gvar shared tuple extent")
		}
		sharedTuplesEnd = sharedTuplesOffset + sharedBytes
		if sharedTuplesEnd > glyphDataOffset {
			return nil, errors.New("goheadless: overlapping gvar shared tuples and glyph variation data")
		}
	} else if sharedTuplesOffset != 0 &&
		(sharedTuplesOffset < uint64(offsetsEnd) || sharedTuplesOffset > glyphDataOffset) {
		return nil, errors.New("goheadless: invalid empty gvar shared tuple offset")
	}

	table := &gvarTable{
		data:             data,
		axisCount:        axisCount,
		glyphDataOffset:  glyphDataOffset,
		glyphDataOffsets: make([]uint32, offsetCount),
		longOffsets:      flags&gvarFlagLongOffsets != 0,
	}
	if sharedTupleCount > 0 {
		table.sharedTuples = make([][]float64, sharedTupleCount)
		pos := int(sharedTuplesOffset)
		for tupleIndex := range table.sharedTuples {
			tuple := make([]float64, axisCount)
			for axis := range tuple {
				value := int16(binary.BigEndian.Uint16(data[pos:]))
				pos += 2
				coordinate := float64(value) / 16384
				if coordinate < -1 || coordinate > 1 {
					return nil, fmt.Errorf("goheadless: gvar shared tuple %d axis %d is outside [-1, 1]", tupleIndex, axis)
				}
				tuple[axis] = coordinate
			}
			table.sharedTuples[tupleIndex] = tuple
		}
	}

	var previousOffset uint32
	for i := 0; i < offsetCount; i++ {
		var offset uint32
		if offsetSize == 2 {
			offset = uint32(binary.BigEndian.Uint16(data[offsetsStart+i*2:])) * 2
		} else {
			offset = binary.BigEndian.Uint32(data[offsetsStart+i*4:])
		}
		if i > 0 && offset < previousOffset {
			return nil, errors.New("goheadless: gvar glyph variation offsets are not monotonic")
		}
		if uint64(offset) > uint64(len(data))-glyphDataOffset {
			return nil, fmt.Errorf("goheadless: gvar glyph variation offset %d is out of range", i)
		}
		table.glyphDataOffsets[i] = offset
		previousOffset = offset
	}
	return table, nil
}

// glyphVariationData parses one glyph's tuple headers without eagerly
// decoding its packed point numbers or delta payload.
func (g *gvarTable) glyphVariationData(glyph uint16) (*gvarGlyphVariationData, error) {
	if g == nil || int(glyph)+1 >= len(g.glyphDataOffsets) {
		return nil, errors.New("goheadless: invalid gvar glyph index")
	}
	start := g.glyphDataOffset + uint64(g.glyphDataOffsets[glyph])
	end := g.glyphDataOffset + uint64(g.glyphDataOffsets[int(glyph)+1])
	if start > end || end > uint64(len(g.data)) {
		return nil, errors.New("goheadless: invalid gvar glyph data range")
	}
	if start == end {
		return &gvarGlyphVariationData{}, nil
	}
	data := g.data[int(start):int(end)]
	if len(data) < 4 {
		return nil, errors.New("goheadless: truncated gvar glyph variation data header")
	}

	packedCount := binary.BigEndian.Uint16(data[0:2])
	if packedCount&0x7000 != 0 {
		return nil, errors.New("goheadless: invalid gvar tuple variation count flags")
	}
	tupleCount := int(packedCount & gvarTupleCountMask)
	if tupleCount == 0 || tupleCount > maxGvarTupleCount {
		return nil, errors.New("goheadless: invalid gvar tuple variation count")
	}
	dataOffset := int(binary.BigEndian.Uint16(data[2:4]))
	if dataOffset < 4 || dataOffset > len(data) {
		return nil, errors.New("goheadless: invalid gvar serialized data offset")
	}
	if uint64(tupleCount)*(uint64(g.axisCount)*3+1) > maxGvarDecodedValues {
		return nil, errors.New("goheadless: gvar tuple header allocation budget exceeded")
	}

	result := &gvarGlyphVariationData{
		sharedPointNumbers:   packedCount&gvarSharedPointNumbers != 0,
		allowTrailingPadding: !g.longOffsets,
		tuples:               make([]gvarTupleVariationHeader, tupleCount),
	}
	pos := 4
	var serializedBytes uint64
	for tupleIndex := range result.tuples {
		if pos+4 > dataOffset {
			return nil, errors.New("goheadless: truncated gvar tuple variation header")
		}
		tuple := &result.tuples[tupleIndex]
		tuple.dataSize = binary.BigEndian.Uint16(data[pos : pos+2])
		tuple.tupleIndex = binary.BigEndian.Uint16(data[pos+2 : pos+4])
		pos += 4
		if tuple.tupleIndex&gvarTupleReserved != 0 {
			return nil, fmt.Errorf("goheadless: gvar tuple %d has reserved tuple-index flag", tupleIndex)
		}
		tuple.embeddedPeak = tuple.tupleIndex&gvarTupleEmbeddedPeak != 0
		tuple.intermediateRegion = tuple.tupleIndex&gvarTupleIntermediateRegion != 0
		tuple.privatePointNumbers = tuple.tupleIndex&gvarTuplePrivatePointNumbers != 0

		if tuple.embeddedPeak {
			var err error
			tuple.peak, pos, err = readGvarTupleCoordinates(data, pos, dataOffset, g.axisCount)
			if err != nil {
				return nil, fmt.Errorf("goheadless: gvar tuple %d peak: %w", tupleIndex, err)
			}
		} else {
			sharedIndex := int(tuple.tupleIndex & gvarTupleCountMask)
			if sharedIndex >= len(g.sharedTuples) {
				return nil, fmt.Errorf("goheadless: gvar tuple %d references missing shared tuple %d", tupleIndex, sharedIndex)
			}
			tuple.peak = append([]float64(nil), g.sharedTuples[sharedIndex]...)
		}
		if tuple.intermediateRegion {
			var err error
			tuple.start, pos, err = readGvarTupleCoordinates(data, pos, dataOffset, g.axisCount)
			if err != nil {
				return nil, fmt.Errorf("goheadless: gvar tuple %d start: %w", tupleIndex, err)
			}
			tuple.end, pos, err = readGvarTupleCoordinates(data, pos, dataOffset, g.axisCount)
			if err != nil {
				return nil, fmt.Errorf("goheadless: gvar tuple %d end: %w", tupleIndex, err)
			}
			for axis := 0; axis < g.axisCount; axis++ {
				if tuple.start[axis] > tuple.peak[axis] || tuple.peak[axis] > tuple.end[axis] ||
					(tuple.peak[axis] > 0 && tuple.start[axis] < 0) ||
					(tuple.peak[axis] < 0 && tuple.end[axis] > 0) {
					return nil, fmt.Errorf("goheadless: gvar tuple %d has invalid intermediate region on axis %d", tupleIndex, axis)
				}
			}
		}
		serializedBytes += uint64(tuple.dataSize)
	}
	if pos > dataOffset {
		return nil, errors.New("goheadless: gvar tuple headers exceed serialized data offset")
	}
	if serializedBytes > uint64(len(data)-dataOffset) {
		return nil, errors.New("goheadless: truncated gvar serialized tuple data")
	}
	result.serializedData = data[dataOffset:]
	return result, nil
}

func readGvarTupleCoordinates(data []byte, pos, limit, axisCount int) ([]float64, int, error) {
	if pos < 0 || limit < pos || axisCount < 0 || axisCount > (limit-pos)/2 {
		return nil, pos, errors.New("truncated tuple coordinates")
	}
	coordinates := make([]float64, axisCount)
	for axis := range coordinates {
		value := int16(binary.BigEndian.Uint16(data[pos:]))
		pos += 2
		coordinate := float64(value) / 16384
		if math.IsNaN(coordinate) || math.IsInf(coordinate, 0) || coordinate < -1 || coordinate > 1 {
			return nil, pos, fmt.Errorf("axis %d coordinate is outside [-1, 1]", axis)
		}
		coordinates[axis] = coordinate
	}
	return coordinates, pos, nil
}

// parsedGvar validates the optional gvar table against this font's fvar,
// maxp, glyf and loca tables. It does not apply tuple deltas to outlines.
func (f *FontContainer) parsedGvar() (*gvarTable, error) {
	if f == nil {
		return nil, errors.New("goheadless: nil font")
	}
	data, ok := f.Table("gvar")
	if !ok {
		return nil, nil
	}
	if _, ok := f.Table("glyf"); !ok {
		return nil, errors.New("goheadless: gvar requires a glyf table")
	}
	if _, ok := f.Table("loca"); !ok {
		return nil, errors.New("goheadless: gvar requires a loca table")
	}
	if err := f.validateGlyphLocations(); err != nil {
		return nil, fmt.Errorf("goheadless: gvar requires valid glyph locations: %w", err)
	}
	axes, err := f.VariationAxes()
	if err != nil {
		return nil, fmt.Errorf("goheadless: gvar requires valid fvar axes: %w", err)
	}
	metrics, err := f.Metrics()
	if err != nil {
		return nil, err
	}
	return parseGvarTable(data, len(axes), int(metrics.GlyphCount))
}

// decodeGvarPackedPointNumbers decodes the packed point-number stream used
// by gvar. An all-points sentinel is represented by allPoints=true and a nil
// point slice. maxPointCount includes any phantom points supplied by caller.
func decodeGvarPackedPointNumbers(data []byte, maxPointCount int) (points []uint16, consumed int, allPoints bool, err error) {
	return decodeGvarPackedPointNumbersWithBudget(data, maxPointCount, maxGvarDecodedValues)
}

func decodeGvarPackedPointNumbersWithBudget(data []byte, maxPointCount, maxDecodedCount int) (points []uint16, consumed int, allPoints bool, err error) {
	if maxPointCount < 0 || maxPointCount > maxGvarDecodedValues || maxDecodedCount < 0 || maxDecodedCount > maxGvarDecodedValues {
		return nil, 0, false, errors.New("goheadless: invalid gvar point-number limit")
	}
	if len(data) == 0 {
		return nil, 0, false, errors.New("goheadless: truncated gvar packed point count")
	}
	first := int(data[0])
	consumed = 1
	count := first
	if first&0x80 != 0 {
		if len(data) < 2 {
			return nil, 0, false, errors.New("goheadless: truncated gvar packed point count")
		}
		count = (first&0x7f)<<8 | int(data[1])
		consumed++
	}
	if count == 0 {
		return nil, consumed, true, nil
	}
	if count > maxPointCount || count > maxDecodedCount {
		return nil, 0, false, fmt.Errorf("goheadless: gvar packed point count %d exceeds point/allocation limit (%d/%d)", count, maxPointCount, maxDecodedCount)
	}
	points = make([]uint16, count)
	var current uint32
	for decoded := 0; decoded < count; {
		if consumed >= len(data) {
			return nil, 0, false, errors.New("goheadless: truncated gvar packed point run")
		}
		control := data[consumed]
		consumed++
		runCount := int(control&0x7f) + 1
		if runCount > count-decoded {
			return nil, 0, false, errors.New("goheadless: gvar packed point run exceeds declared count")
		}
		wordRun := control&0x80 != 0
		bytesPerValue := 1
		if wordRun {
			bytesPerValue = 2
		}
		if runCount > (len(data)-consumed)/bytesPerValue {
			return nil, 0, false, errors.New("goheadless: truncated gvar packed point run values")
		}
		for i := 0; i < runCount; i++ {
			var delta uint32
			if wordRun {
				delta = uint32(binary.BigEndian.Uint16(data[consumed:]))
				consumed += 2
			} else {
				delta = uint32(data[consumed])
				consumed++
			}
			if current+delta > uint32(^uint16(0)) || current+delta >= uint32(maxPointCount) {
				return nil, 0, false, errors.New("goheadless: gvar packed point number is out of range")
			}
			current += delta
			points[decoded] = uint16(current)
			decoded++
		}
	}
	return points, consumed, false, nil
}

// decodeGvarPackedDeltas decodes exactly count signed deltas from byte, word,
// and zero runs. It returns the number of input bytes consumed.
func decodeGvarPackedDeltas(data []byte, count int) (deltas []int16, consumed int, err error) {
	if count < 0 || count > maxGvarDecodedValues {
		return nil, 0, errors.New("goheadless: invalid gvar packed delta count")
	}
	if count == 0 {
		return []int16{}, 0, nil
	}
	deltas = make([]int16, count)
	for decoded := 0; decoded < count; {
		if consumed >= len(data) {
			return nil, 0, errors.New("goheadless: truncated gvar packed delta run")
		}
		control := data[consumed]
		consumed++
		runCount := int(control&0x3f) + 1
		if runCount > count-decoded {
			return nil, 0, errors.New("goheadless: gvar packed delta run exceeds declared count")
		}
		switch {
		case control&0x80 != 0:
			for i := 0; i < runCount; i++ {
				deltas[decoded] = 0
				decoded++
			}
		case control&0x40 != 0:
			if runCount > (len(data)-consumed)/2 {
				return nil, 0, errors.New("goheadless: truncated gvar packed word deltas")
			}
			for i := 0; i < runCount; i++ {
				deltas[decoded] = int16(binary.BigEndian.Uint16(data[consumed:]))
				consumed += 2
				decoded++
			}
		default:
			if runCount > len(data)-consumed {
				return nil, 0, errors.New("goheadless: truncated gvar packed byte deltas")
			}
			for i := 0; i < runCount; i++ {
				deltas[decoded] = int16(int8(data[consumed]))
				consumed++
				decoded++
			}
		}
	}
	return deltas, consumed, nil
}

// decodedGvarTupleVariation contains one tuple's decoded point domain and
// coordinate deltas. Its peak/start/end vectors own copies independent of the
// source tuple header and every other decoded tuple. points may reference the
// glyph's shared point-number slice when the source uses shared point numbers;
// consumers must treat that shared domain as read-only. allPoints means the
// tuple applies to every outline and phantom point in the caller-provided domain.
type decodedGvarTupleVariation struct {
	peak               []float64
	start              []float64
	end                []float64
	intermediateRegion bool
	points             []uint16
	allPoints          bool
	xDeltas            []int16
	yDeltas            []int16
}

func cloneGvarAxisValues(values []float64) []float64 {
	if values == nil {
		return nil
	}
	cloned := make([]float64, len(values))
	copy(cloned, values)
	return cloned
}

// decodeTupleVariations decodes the serialized point-number and X/Y delta
// streams for one glyph. pointCount must include the four phantom points.
func (g *gvarGlyphVariationData) decodeTupleVariations(pointCount int) ([]decodedGvarTupleVariation, error) {
	if g == nil {
		return nil, errors.New("goheadless: nil gvar glyph variation data")
	}
	if pointCount < 0 || pointCount > maxGvarDecodedValues || pointCount > int(^uint16(0))+1 {
		return nil, errors.New("goheadless: invalid gvar glyph point count")
	}
	if len(g.tuples) > maxGvarTupleCount {
		return nil, errors.New("goheadless: invalid gvar tuple count")
	}
	decoded := make([]decodedGvarTupleVariation, len(g.tuples))
	dataPos := 0
	var sharedPoints []uint16
	sharedAllPoints := false
	decodedValueBudget := 0
	if g.sharedPointNumbers {
		var consumed int
		var err error
		sharedPoints, consumed, sharedAllPoints, err = decodeGvarPackedPointNumbers(g.serializedData, pointCount)
		if err != nil {
			return nil, fmt.Errorf("goheadless: shared gvar point numbers: %w", err)
		}
		decodedValueBudget += len(sharedPoints)
		dataPos = consumed
	}

	for i, header := range g.tuples {
		dataSize := int(header.dataSize)
		if dataPos > len(g.serializedData) || dataSize > len(g.serializedData)-dataPos {
			return nil, fmt.Errorf("goheadless: gvar tuple %d serialized data is truncated", i)
		}
		payload := g.serializedData[dataPos : dataPos+dataSize]
		dataPos += dataSize

		entry := decodedGvarTupleVariation{
			peak:               cloneGvarAxisValues(header.peak),
			start:              cloneGvarAxisValues(header.start),
			end:                cloneGvarAxisValues(header.end),
			intermediateRegion: header.intermediateRegion,
		}
		var pointCountForTuple int
		switch {
		case header.privatePointNumbers:
			var consumed int
			var err error
			remainingBudget := maxGvarDecodedValues - decodedValueBudget
			if remainingBudget < 0 {
				return nil, errors.New("goheadless: gvar decoded-value budget exceeded")
			}
			entry.points, consumed, entry.allPoints, err = decodeGvarPackedPointNumbersWithBudget(payload, pointCount, remainingBudget)
			if err != nil {
				return nil, fmt.Errorf("goheadless: gvar tuple %d private point numbers: %w", i, err)
			}
			decodedValueBudget += len(entry.points)
			payload = payload[consumed:]
			if entry.allPoints {
				pointCountForTuple = pointCount
			} else {
				pointCountForTuple = len(entry.points)
			}
		case g.sharedPointNumbers:
			entry.points = sharedPoints
			entry.allPoints = sharedAllPoints
			if entry.allPoints {
				pointCountForTuple = pointCount
			} else {
				pointCountForTuple = len(entry.points)
			}
		default:
			entry.allPoints = true
			pointCountForTuple = pointCount
		}

		if pointCountForTuple > (maxGvarDecodedValues-decodedValueBudget)/2 {
			return nil, errors.New("goheadless: gvar decoded-value budget exceeded")
		}
		decodedValueBudget += pointCountForTuple * 2
		var consumed int
		var err error
		entry.xDeltas, consumed, err = decodeGvarPackedDeltas(payload, pointCountForTuple)
		if err != nil {
			return nil, fmt.Errorf("goheadless: gvar tuple %d X deltas: %w", i, err)
		}
		payload = payload[consumed:]
		entry.yDeltas, consumed, err = decodeGvarPackedDeltas(payload, pointCountForTuple)
		if err != nil {
			return nil, fmt.Errorf("goheadless: gvar tuple %d Y deltas: %w", i, err)
		}
		payload = payload[consumed:]
		if len(payload) != 0 {
			return nil, fmt.Errorf("goheadless: gvar tuple %d has %d unused serialized bytes", i, len(payload))
		}
		decoded[i] = entry
	}
	if dataPos != len(g.serializedData) {
		trailing := g.serializedData[dataPos:]
		// Short-offset glyph variation data records may be padded to the
		// next two-byte boundary; long-offset records may not hide trailing data.
		if !g.allowTrailingPadding || len(trailing) != 1 || trailing[0] != 0 {
			return nil, fmt.Errorf("goheadless: gvar glyph variation data has %d trailing serialized bytes", len(trailing))
		}
	}
	return decoded, nil
}

// exactGvarRatio computes (numeratorLeft-numeratorRight)/(denominatorLeft-denominatorRight)
// from the exact binary values of its float64 inputs. Computing either
// subtraction or the quotient in float64 first can move a multi-axis tuple
// scalar by one ULP before the exact cross-axis product is formed.
func exactGvarRatio(numeratorLeft, numeratorRight, denominatorLeft, denominatorRight float64) (*big.Rat, error) {
	numerator := new(big.Rat).Sub(
		new(big.Rat).SetFloat64(numeratorLeft),
		new(big.Rat).SetFloat64(numeratorRight),
	)
	denominator := new(big.Rat).Sub(
		new(big.Rat).SetFloat64(denominatorLeft),
		new(big.Rat).SetFloat64(denominatorRight),
	)
	if denominator.Sign() == 0 {
		return nil, errors.New("goheadless: zero denominator in gvar tuple factor")
	}
	return new(big.Rat).Quo(numerator, denominator), nil
}

// evaluateGvarTupleScalar computes the support scalar for one tuple at the
// font's normalized axis coordinates. For ordinary tuples, each nonzero peak
// axis contributes a same-sign linear factor capped at one. Intermediate
// tuples use the explicit start/peak/end support region.
func evaluateGvarTupleScalar(peak, start, end, coordinates []float64, intermediate bool) (float64, error) {
	axisCount := len(peak)
	if axisCount == 0 || len(coordinates) != axisCount {
		return 0, errors.New("goheadless: gvar tuple axis count mismatch")
	}
	if intermediate && (len(start) != axisCount || len(end) != axisCount) {
		return 0, errors.New("goheadless: gvar intermediate tuple region axis count mismatch")
	}
	if !intermediate && (len(start) != 0 || len(end) != 0) {
		return 0, errors.New("goheadless: ordinary gvar tuple has intermediate coordinates")
	}

	// A single-axis tuple has no product of factors to preserve. Handle the
	// common normalized endpoint peaks directly: division by +1 or -1 is
	// exact, so these cases produce the same correctly rounded scalar without
	// constructing the temporary big.Rat values used by the general path.
	if axisCount == 1 {
		p, coord := peak[0], coordinates[0]
		if math.IsNaN(p) || math.IsInf(p, 0) || p < -1 || p > 1 ||
			math.IsNaN(coord) || math.IsInf(coord, 0) || coord < -1 || coord > 1 {
			return 0, errors.New("goheadless: invalid gvar coordinate on axis 0")
		}
		if intermediate {
			lo, hi := start[0], end[0]
			if math.IsNaN(lo) || math.IsInf(lo, 0) || math.IsNaN(hi) || math.IsInf(hi, 0) ||
				lo < -1 || hi > 1 || lo > p || p > hi ||
				(p > 0 && lo < 0) || (p < 0 && hi > 0) {
				return 0, errors.New("goheadless: invalid gvar intermediate region on axis 0")
			}
			if coord < lo || coord > hi {
				return 0, nil
			}
			if coord == p {
				return 1, nil
			}
			if coord < p && lo == 0 && p == 1 {
				return coord, nil
			}
			if coord > p && hi == 0 && p == -1 {
				return -coord, nil
			}
		} else {
			if p == 0 {
				return 1, nil
			}
			if coord == p {
				return 1, nil
			}
			if coord == 0 || coord < math.Min(0, p) || coord > math.Max(0, p) {
				return 0, nil
			}
			if p == 1 {
				return coord, nil
			}
			if p == -1 {
				return -coord, nil
			}
			// A one-axis ordinary tuple has a single support factor. Keep the
			// normalized endpoint cases above division-free; only arbitrary
			// peaks need the correctly rounded quotient below.
			return coord / p, nil
		}
	}

	// Keep the product exact until the final float64 conversion. Repeated
	// float64 multiplication can round an intermediate subnormal product
	// before later axes move it across a rounding midpoint.
	scalarProduct := new(big.Rat).SetInt64(1)
	for axis := 0; axis < axisCount; axis++ {
		p := peak[axis]
		coord := coordinates[axis]
		if math.IsNaN(p) || math.IsInf(p, 0) || p < -1 || p > 1 ||
			math.IsNaN(coord) || math.IsInf(coord, 0) || coord < -1 || coord > 1 {
			return 0, fmt.Errorf("goheadless: invalid gvar coordinate on axis %d", axis)
		}
		if intermediate {
			lo, hi := start[axis], end[axis]
			if math.IsNaN(lo) || math.IsInf(lo, 0) || math.IsNaN(hi) || math.IsInf(hi, 0) ||
				lo < -1 || hi > 1 || lo > p || p > hi ||
				(p > 0 && lo < 0) || (p < 0 && hi > 0) {
				return 0, fmt.Errorf("goheadless: invalid gvar intermediate region on axis %d", axis)
			}
		}
		// A zero peak means this axis has no effect on the tuple scalar.
		if p == 0 {
			continue
		}

		var factorRat *big.Rat
		var factorErr error
		if intermediate {
			lo, hi := start[axis], end[axis]
			if coord < lo || coord > hi {
				scalarProduct.SetInt64(0)
				continue
			}
			switch {
			case coord == p:
				// At the peak, this axis contributes a factor of one.
			case coord < p:
				if p != lo {
					factorRat, factorErr = exactGvarRatio(coord, lo, p, lo)
					if factorErr != nil {
						return 0, fmt.Errorf("goheadless: invalid lower gvar tuple factor on axis %d: %w", axis, factorErr)
					}
				}
			default:
				if hi != p {
					factorRat, factorErr = exactGvarRatio(hi, coord, hi, p)
					if factorErr != nil {
						return 0, fmt.Errorf("goheadless: invalid upper gvar tuple factor on axis %d: %w", axis, factorErr)
					}
				}
			}
		} else {
			if coord == p {
				continue
			}
			if coord == 0 || coord < math.Min(0, p) || coord > math.Max(0, p) {
				scalarProduct.SetInt64(0)
				continue
			}
			factorRat, factorErr = exactGvarRatio(coord, 0, p, 0)
			if factorErr != nil {
				return 0, fmt.Errorf("goheadless: invalid ordinary gvar tuple factor on axis %d: %w", axis, factorErr)
			}
		}
		if factorRat != nil {
			if factorRat.Sign() == 0 {
				scalarProduct.SetInt64(0)
			} else {
				scalarProduct.Mul(scalarProduct, factorRat)
			}
		}
	}
	scalar, _ := scalarProduct.Float64()
	if scalar < 0 || scalar > 1 || math.IsNaN(scalar) || math.IsInf(scalar, 0) {
		return 0, errors.New("goheadless: invalid computed gvar tuple scalar")
	}
	return scalar, nil
}

// sameGvarTupleScalarRegion reports whether two decoded tuples share the
// same support region. Consecutive tuples with identical regions have the
// same scalar for a given coordinate vector and can reuse its evaluation.
func sameGvarTupleScalarRegion(a, b *decodedGvarTupleVariation) bool {
	if a == nil || b == nil || a.intermediateRegion != b.intermediateRegion ||
		len(a.peak) != len(b.peak) || len(a.start) != len(b.start) || len(a.end) != len(b.end) {
		return false
	}
	for i := range a.peak {
		if a.peak[i] != b.peak[i] {
			return false
		}
	}
	for i := range a.start {
		if a.start[i] != b.start[i] {
			return false
		}
	}
	for i := range a.end {
		if a.end[i] != b.end[i] {
			return false
		}
	}
	return true
}

func (tuple *decodedGvarTupleVariation) scalarAt(coordinates []float64) (float64, error) {
	if tuple == nil {
		return 0, errors.New("goheadless: nil decoded gvar tuple")
	}
	return evaluateGvarTupleScalar(tuple.peak, tuple.start, tuple.end, coordinates, tuple.intermediateRegion)
}

// interpolateGvarIUPDelta evaluates the IUP linear interpolation as an exact
// rational expression. Converting the coordinate ratio to float64 first can
// move a value across a half-integer boundary when endpoint deltas are large.
// subtractGvarInt64 and multiplyGvarInt64 provide checked arithmetic for
// the common IUP coordinate range. Extreme coordinates fall back to big.Int.
func subtractGvarInt64(a, b int64) (int64, bool) {
	if (b > 0 && a < math.MinInt64+b) || (b < 0 && a > math.MaxInt64+b) {
		return 0, false
	}
	return a - b, true
}

func multiplyGvarInt64(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	if (a == math.MinInt64 && b == -1) || (b == math.MinInt64 && a == -1) {
		return 0, false
	}
	product := a * b
	if product/b != a {
		return 0, false
	}
	return product, true
}

func addGvarInt64(a, b int64) (int64, bool) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, false
	}
	return a + b, true
}

// interpolateGvarIUPDeltaInt64 avoids big-number allocations for ordinary
// glyph coordinates while preserving exact integer arithmetic and rounding.
func interpolateGvarIUPDeltaInt64(x1, x2, x int, d1, d2 int32) (int32, bool) {
	denominator, ok := subtractGvarInt64(int64(x2), int64(x1))
	if !ok || denominator <= 0 {
		return 0, false
	}
	offset, ok := subtractGvarInt64(int64(x), int64(x1))
	if !ok {
		return 0, false
	}
	deltaOffset := int64(d2) - int64(d1)
	scaled, ok := multiplyGvarInt64(offset, deltaOffset)
	if !ok {
		return 0, false
	}
	base, ok := multiplyGvarInt64(int64(d1), denominator)
	if !ok {
		return 0, false
	}
	numerator, ok := addGvarInt64(base, scaled)
	if !ok {
		return 0, false
	}
	quotient, remainder := numerator/denominator, numerator%denominator
	if remainder < 0 {
		remainder = -remainder
	}
	if remainder >= denominator/2+denominator%2 {
		if numerator < 0 {
			quotient--
		} else if numerator > 0 {
			quotient++
		}
	}
	return int32(quotient), true
}

func interpolateGvarIUPDelta(x1, x2, x int, d1, d2 int32) int32 {
	if value, ok := interpolateGvarIUPDeltaInt64(x1, x2, x, d1, d2); ok {
		return value
	}
	denominator := new(big.Int).Sub(big.NewInt(int64(x2)), big.NewInt(int64(x1)))
	coordinateOffset := new(big.Int).Sub(big.NewInt(int64(x)), big.NewInt(int64(x1)))
	deltaOffset := new(big.Int).Sub(big.NewInt(int64(d2)), big.NewInt(int64(d1)))
	numerator := new(big.Int).Mul(big.NewInt(int64(d1)), denominator)
	numerator.Add(numerator, new(big.Int).Mul(coordinateOffset, deltaOffset))

	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(numerator, denominator, remainder)
	if new(big.Int).Lsh(new(big.Int).Abs(remainder), 1).Cmp(denominator) >= 0 {
		if numerator.Sign() < 0 {
			quotient.Sub(quotient, big.NewInt(1))
		} else if numerator.Sign() > 0 {
			quotient.Add(quotient, big.NewInt(1))
		}
	}
	return int32(quotient.Int64())
}

// iupInterpolateContourDeltas fills untouched point deltas in one contour.
// coordinates, deltas, and touched are parallel slices in contour order. The
// caller invokes this independently for X and Y and never across contour
// boundaries. The input deltas at touched points are preserved.
func iupInterpolateContourDeltas(coordinates []int, deltas []int32, touched []bool) error {
	if len(coordinates) != len(deltas) || len(deltas) != len(touched) {
		return errors.New("goheadless: inconsistent gvar IUP contour lengths")
	}
	pointCount := len(coordinates)
	if pointCount == 0 {
		return nil
	}
	firstTouched, touchedCount := -1, 0
	for i, isTouched := range touched {
		if !isTouched {
			continue
		}
		if firstTouched < 0 {
			firstTouched = i
		}
		touchedCount++
	}
	switch touchedCount {
	case 0:
		for i := range deltas {
			deltas[i] = 0
		}
		return nil
	case 1:
		value := deltas[firstTouched]
		// The summary guarantees exactly one touched point. Fill the two
		// contiguous ranges around it without re-reading the touched bitmap.
		for i := 0; i < firstTouched; i++ {
			deltas[i] = value
		}
		for i := firstTouched + 1; i < pointCount; i++ {
			deltas[i] = value
		}
		return nil
	}

	// Walk the contour once from the first touched point. Processing the
	// first point again closes the final cyclic interval without allocating
	// a temporary list of touched-point indices.
	previous := firstTouched
	for step := 1; step <= pointCount; step++ {
		end := (firstTouched + step) % pointCount
		if !touched[end] {
			continue
		}
		x1, x2 := coordinates[previous], coordinates[end]
		d1, d2 := deltas[previous], deltas[end]
		if x1 > x2 {
			x1, x2 = x2, x1
			d1, d2 = d2, d1
		}
		for point := (previous + 1) % pointCount; point != end; point = (point + 1) % pointCount {
			if touched[point] {
				continue
			}
			x := coordinates[point]
			switch {
			case x1 == x2:
				// With coincident reference coordinates, retain the
				// corresponding endpoint delta on each side of the tie.
				if x <= x1 {
					deltas[point] = d1
				} else {
					deltas[point] = d2
				}
			case x <= x1:
				deltas[point] = d1
			case x >= x2:
				deltas[point] = d2
			default:
				deltas[point] = interpolateGvarIUPDelta(x1, x2, x, d1, d2)
			}
		}
		previous = end
	}
	return nil
}

// iupInterpolateContourDeltasInt64 preserves duplicate sparse point sums
// that exceed int32 while expanding a simple-glyph tuple.
func iupInterpolateGlyphContourDeltasInt64(points []GlyphPoint, xAxis bool, deltas []int64, touched []bool) error {
	if len(points) != len(deltas) || len(deltas) != len(touched) {
		return errors.New("goheadless: inconsistent gvar IUP contour lengths")
	}
	firstTouched, touchedCount := summarizeGvarIUPTouchedPoints(touched)
	return iupInterpolateGlyphContourDeltasInt64WithSummary(points, xAxis, deltas, touched, firstTouched, touchedCount)
}

// summarizeGvarIUPTouchedPoints computes axis-independent metadata once so
// the X and Y interpolation passes can share the same touched-point scan.
func summarizeGvarIUPTouchedPoints(touched []bool) (firstTouched, touchedCount int) {
	firstTouched = -1
	for i, isTouched := range touched {
		if !isTouched {
			continue
		}
		if firstTouched < 0 {
			firstTouched = i
		}
		touchedCount++
	}
	return firstTouched, touchedCount
}

// summarizeGvarSparseContourAnchors derives the IUP anchor summary from the
// sorted sparse point stream. Repeated indices represent accumulated deltas
// for one anchor and therefore count only once.
func summarizeGvarSparseContourAnchors(points []uint16, start, end int) (firstTouched, touchedCount int) {
	firstTouched, touchedCount, _ = summarizeGvarSparseContourAnchorsFrom(points, 0, start, end)
	return firstTouched, touchedCount
}

// summarizeGvarSparseContourAnchorsFrom advances a shared cursor through the
// sorted point stream. Callers visiting contours in order can summarize all
// active contours in one linear pass rather than lower-bounding each contour.
// gvarFirstContourEndingAfter returns the first contour whose exclusive
// end offset is greater than point. Contour ends are validated as strictly
// increasing, so a hand-written lower-bound search avoids sort.Search's
// callback overhead in the sparse GVAR hot path.
func gvarFirstContourEndingAfter(contourEnds []int, point int) int {
	low, high := 0, len(contourEnds)
	for low < high {
		middle := low + (high-low)/2
		if point < contourEnds[middle] {
			high = middle
		} else {
			low = middle + 1
		}
	}
	return low
}

func summarizeGvarSparseContourAnchorsFrom(points []uint16, pointIndex, start, end int) (firstTouched, touchedCount, nextPointIndex int) {
	if pointIndex < 0 {
		pointIndex = 0
	}
	for pointIndex < len(points) && int(points[pointIndex]) < start {
		pointIndex++
	}
	return summarizeGvarSparseContourAnchorsFromCursor(points, pointIndex, start, end)
}

// summarizeGvarSparseContourAnchorsFromCursor consumes an already positioned
// cursor. The sparse expansion loop maintains this invariant between active
// contours, so it can avoid repeating the defensive seek loop for every
// contour. points[pointIndex] is either at/after start or the stream is done.
func summarizeGvarSparseContourAnchorsFromCursor(points []uint16, pointIndex, start, end int) (firstTouched, touchedCount, nextPointIndex int) {
	if pointIndex < 0 {
		pointIndex = 0
	}
	firstTouched = -1
	previous := -1
	for pointIndex < len(points) {
		point := int(points[pointIndex])
		if point >= end {
			break
		}
		pointIndex++
		if point == previous {
			continue
		}
		if firstTouched < 0 {
			firstTouched = point - start
		}
		touchedCount++
		previous = point
	}
	return firstTouched, touchedCount, pointIndex
}

// iupInterpolateGlyphContourDeltasInt64BothAxesWithSummary applies IUP to
// both coordinate axes while discovering touched anchors only once. Sparse
// tuple expansion shares the touched bitmap and contour metadata across axes,
// so a combined walk avoids repeating the anchor scan for X and Y.
func iupInterpolateGlyphContourDeltasInt64BothAxesWithSummary(points []GlyphPoint, xDeltas, yDeltas []int64, touched []bool, firstTouched, touchedCount int) error {
	if len(points) != len(xDeltas) || len(points) != len(yDeltas) || len(points) != len(touched) {
		return errors.New("goheadless: inconsistent gvar IUP contour lengths")
	}
	pointCount := len(points)
	if touchedCount < 0 || touchedCount > pointCount {
		return errors.New("goheadless: invalid gvar IUP touched-point summary")
	}
	if touchedCount > 0 && (firstTouched < 0 || firstTouched >= pointCount || !touched[firstTouched]) {
		return errors.New("goheadless: invalid gvar IUP first touched point")
	}
	if pointCount == 0 || touchedCount == pointCount {
		return nil
	}
	switch touchedCount {
	case 0:
		clear(xDeltas)
		clear(yDeltas)
		return nil
	case 1:
		xValue, yValue := xDeltas[firstTouched], yDeltas[firstTouched]
		for point := 0; point < firstTouched; point++ {
			xDeltas[point], yDeltas[point] = xValue, yValue
		}
		for point := firstTouched + 1; point < pointCount; point++ {
			xDeltas[point], yDeltas[point] = xValue, yValue
		}
		return nil
	case 2:
		second := firstTouched + 1
		for second < pointCount && !touched[second] {
			second++
		}
		if second == pointCount {
			return errors.New("goheadless: incomplete gvar IUP two-anchor summary")
		}
		interpolateGvarIUPAnchorIntervalBothAxes(points, xDeltas, yDeltas, firstTouched, second)
		interpolateGvarIUPAnchorIntervalBothAxes(points, xDeltas, yDeltas, second, firstTouched)
		return nil
	}
	previous := firstTouched
	for point := firstTouched + 1; point < pointCount; point++ {
		if !touched[point] {
			continue
		}
		interpolateGvarIUPAnchorIntervalBothAxes(points, xDeltas, yDeltas, previous, point)
		previous = point
	}
	for point := 0; point < firstTouched; point++ {
		if !touched[point] {
			continue
		}
		interpolateGvarIUPAnchorIntervalBothAxes(points, xDeltas, yDeltas, previous, point)
		previous = point
	}
	interpolateGvarIUPAnchorIntervalBothAxes(points, xDeltas, yDeltas, previous, firstTouched)
	return nil
}

func iupInterpolateGlyphContourDeltasInt64WithSummary(points []GlyphPoint, xAxis bool, deltas []int64, touched []bool, firstTouched, touchedCount int) error {
	if len(points) != len(deltas) || len(deltas) != len(touched) {
		return errors.New("goheadless: inconsistent gvar IUP contour lengths")
	}
	pointCount := len(points)
	if pointCount == 0 {
		return nil
	}
	// When every point is explicitly supplied, IUP has no values to
	// interpolate. Avoid the cyclic contour walk for fully specified tuples.
	if touchedCount == pointCount {
		return nil
	}
	switch touchedCount {
	case 0:
		for i := range deltas {
			deltas[i] = 0
		}
		return nil
	case 1:
		value := deltas[firstTouched]
		// The summary guarantees exactly one touched point. Fill the two
		// contiguous ranges around it without re-reading the touched bitmap.
		for i := 0; i < firstTouched; i++ {
			deltas[i] = value
		}
		for i := firstTouched + 1; i < pointCount; i++ {
			deltas[i] = value
		}
		return nil
	}
	// Two-anchor contours need no general anchor-discovery pass: locate the
	// second anchor once, then interpolate the two cyclic open intervals.
	if touchedCount == 2 {
		// firstTouched is the lowest touched index, so the other anchor
		// must occur later in the same linear slice.
		second := firstTouched + 1
		for !touched[second] {
			second++
		}
		interpolateGvarIUPAnchorInterval(points, xAxis, deltas, firstTouched, second)
		interpolateGvarIUPAnchorInterval(points, xAxis, deltas, second, firstTouched)
		return nil
	}
	// Walk the two contiguous suffix/prefix ranges in cyclic order. This
	// avoids a modulo operation for every candidate anchor index.
	previous := interpolateGvarIUPAnchorRange(points, xAxis, deltas, touched, firstTouched+1, pointCount, firstTouched)
	previous = interpolateGvarIUPAnchorRange(points, xAxis, deltas, touched, 0, firstTouched, previous)
	interpolateGvarIUPAnchorInterval(points, xAxis, deltas, previous, firstTouched)
	return nil
}

func interpolateGvarIUPAnchorRange(points []GlyphPoint, xAxis bool, deltas []int64, touched []bool, start, end, previous int) int {
	for point := start; point < end; point++ {
		if !touched[point] {
			continue
		}
		// point is the next explicitly touched anchor, so the open interval
		// from previous to point contains only untouched points.
		interpolateGvarIUPAnchorInterval(points, xAxis, deltas, previous, point)
		previous = point
	}
	return previous
}

// interpolateGvarIUPAnchorIntervalBothAxes fills one cyclic interval for
// both axes in a single point traversal. Sparse tuple expansion shares the
// contour topology across X and Y, so visiting each outline point once avoids
// repeating the range walk while preserving the independent axis rules.
func interpolateGvarIUPAnchorIntervalBothAxes(points []GlyphPoint, xDeltas, yDeltas []int64, previous, end int) {
	pointCount := len(points)
	if previous+1 == end || (previous == pointCount-1 && end == 0) {
		return
	}
	x1, x2 := points[previous].X, points[end].X
	y1, y2 := points[previous].Y, points[end].Y
	dx1, dx2 := xDeltas[previous], xDeltas[end]
	dy1, dy2 := yDeltas[previous], yDeltas[end]
	if x1 > x2 {
		x1, x2, dx1, dx2 = x2, x1, dx2, dx1
	}
	if y1 > y2 {
		y1, y2, dy1, dy2 = y2, y1, dy2, dy1
	}
	if previous < end {
		interpolateGvarIUPAnchorIntervalBothAxesPoints(points, xDeltas, yDeltas, previous+1, end, x1, x2, y1, y2, dx1, dx2, dy1, dy2)
		return
	}
	if previous+1 < pointCount {
		interpolateGvarIUPAnchorIntervalBothAxesPoints(points, xDeltas, yDeltas, previous+1, pointCount, x1, x2, y1, y2, dx1, dx2, dy1, dy2)
	}
	if end > 0 {
		interpolateGvarIUPAnchorIntervalBothAxesPoints(points, xDeltas, yDeltas, 0, end, x1, x2, y1, y2, dx1, dx2, dy1, dy2)
	}
}

func interpolateGvarIUPAnchorIntervalBothAxesPoints(points []GlyphPoint, xDeltas, yDeltas []int64, start, end, x1, x2, y1, y2 int, dx1, dx2, dy1, dy2 int64) {
	xCoincident, yCoincident := x1 == x2, y1 == y2
	switch {
	case xCoincident && yCoincident:
		for point := start; point < end; point++ {
			outlinePoint := points[point]
			if outlinePoint.X <= x1 {
				xDeltas[point] = dx1
			} else {
				xDeltas[point] = dx2
			}
			if outlinePoint.Y <= y1 {
				yDeltas[point] = dy1
			} else {
				yDeltas[point] = dy2
			}
		}
	case xCoincident:
		for point := start; point < end; point++ {
			outlinePoint := points[point]
			if outlinePoint.X <= x1 {
				xDeltas[point] = dx1
			} else {
				xDeltas[point] = dx2
			}
			yDeltas[point] = interpolateGvarIUPCoordinateDelta(outlinePoint.Y, y1, y2, dy1, dy2)
		}
	case yCoincident:
		for point := start; point < end; point++ {
			outlinePoint := points[point]
			xDeltas[point] = interpolateGvarIUPCoordinateDelta(outlinePoint.X, x1, x2, dx1, dx2)
			if outlinePoint.Y <= y1 {
				yDeltas[point] = dy1
			} else {
				yDeltas[point] = dy2
			}
		}
	default:
		for point := start; point < end; point++ {
			outlinePoint := points[point]
			xDeltas[point] = interpolateGvarIUPCoordinateDeltaDistinct(outlinePoint.X, x1, x2, dx1, dx2)
			yDeltas[point] = interpolateGvarIUPCoordinateDeltaDistinct(outlinePoint.Y, y1, y2, dy1, dy2)
		}
	}
}

func interpolateGvarIUPCoordinateDelta(x, x1, x2 int, d1, d2 int64) int64 {
	if x1 == x2 {
		if x <= x1 {
			return d1
		}
		return d2
	}
	return interpolateGvarIUPCoordinateDeltaDistinct(x, x1, x2, d1, d2)
}

// interpolateGvarIUPCoordinateDeltaDistinct handles a normalized interval
// whose endpoint coordinates are known to differ.
func interpolateGvarIUPCoordinateDeltaDistinct(x, x1, x2 int, d1, d2 int64) int64 {
	switch {
	case x <= x1:
		return d1
	case x >= x2:
		return d2
	default:
		return interpolateGvarIUPDeltaWide(x1, x2, x, d1, d2)
	}
}

func interpolateGvarIUPAnchorInterval(points []GlyphPoint, xAxis bool, deltas []int64, previous, end int) {
	pointCount := len(points)
	// Adjacent anchors have no open interval to interpolate. Return before
	// loading coordinates or entering the contiguous-range helper.
	if previous+1 == end || (previous == pointCount-1 && end == 0) {
		return
	}
	x1, x2 := gvarPointCoordinate(points[previous], xAxis), gvarPointCoordinate(points[end], xAxis)
	d1, d2 := deltas[previous], deltas[end]
	if x1 > x2 {
		x1, x2, d1, d2 = x2, x1, d2, d1
	}
	if previous < end {
		interpolateGvarIUPAnchorIntervalPoints(points, xAxis, deltas, previous+1, end, x1, x2, d1, d2)
		return
	}
	// A cyclic interval crossing point zero is split into two contiguous
	// ranges, avoiding a modulo operation for every interpolated point.
	if previous+1 < pointCount {
		interpolateGvarIUPAnchorIntervalPoints(points, xAxis, deltas, previous+1, pointCount, x1, x2, d1, d2)
	}
	if end > 0 {
		interpolateGvarIUPAnchorIntervalPoints(points, xAxis, deltas, 0, end, x1, x2, d1, d2)
	}
}

func interpolateGvarIUPAnchorIntervalPoints(points []GlyphPoint, xAxis bool, deltas []int64, start, end, x1, x2 int, d1, d2 int64) {
	if x1 == x2 {
		for point := start; point < end; point++ {
			if gvarPointCoordinate(points[point], xAxis) <= x1 {
				deltas[point] = d1
			} else {
				deltas[point] = d2
			}
		}
		return
	}
	for point := start; point < end; point++ {
		x := gvarPointCoordinate(points[point], xAxis)
		deltas[point] = interpolateGvarIUPCoordinateDeltaDistinct(x, x1, x2, d1, d2)
	}
}

func interpolateGvarIUPDeltaWide(x1, x2, x int, d1, d2 int64) int64 {
	if value, ok := interpolateGvarIUPDeltaWideInt64(x1, x2, x, d1, d2); ok {
		return value
	}
	denominator := new(big.Int).Sub(big.NewInt(int64(x2)), big.NewInt(int64(x1)))
	coordinateOffset := new(big.Int).Sub(big.NewInt(int64(x)), big.NewInt(int64(x1)))
	deltaOffset := new(big.Int).Sub(big.NewInt(d2), big.NewInt(d1))
	numerator := new(big.Int).Mul(big.NewInt(d1), denominator)
	numerator.Add(numerator, new(big.Int).Mul(coordinateOffset, deltaOffset))
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(numerator, denominator, remainder)
	if new(big.Int).Lsh(new(big.Int).Abs(remainder), 1).Cmp(denominator) >= 0 {
		if numerator.Sign() < 0 {
			quotient.Sub(quotient, big.NewInt(1))
		} else if numerator.Sign() > 0 {
			quotient.Add(quotient, big.NewInt(1))
		}
	}
	return quotient.Int64()
}

// interpolateGvarIUPDeltaWideInt64 keeps the common wide-delta path allocation
// free; callers fall back to big.Int when any exact intermediate would overflow.
func interpolateGvarIUPDeltaWideInt64(x1, x2, x int, d1, d2 int64) (int64, bool) {
	denominator, ok := subtractGvarInt64(int64(x2), int64(x1))
	if !ok || denominator <= 0 {
		return 0, false
	}
	offset, ok := subtractGvarInt64(int64(x), int64(x1))
	if !ok {
		return 0, false
	}
	deltaOffset, ok := subtractGvarInt64(d2, d1)
	if !ok {
		return 0, false
	}
	scaled, ok := multiplyGvarInt64(offset, deltaOffset)
	if !ok {
		return 0, false
	}
	base, ok := multiplyGvarInt64(d1, denominator)
	if !ok {
		return 0, false
	}
	numerator, ok := addGvarInt64(base, scaled)
	if !ok {
		return 0, false
	}
	quotient, remainder := numerator/denominator, numerator%denominator
	if remainder < 0 {
		remainder = -remainder
	}
	if remainder >= denominator/2+denominator%2 {
		if numerator < 0 {
			quotient--
		} else if numerator > 0 {
			quotient++
		}
	}
	return quotient, true
}

// validateGvarTuplePointDomain checks the decoded point-index and delta shape
// without allocating the expanded point domain or running IUP interpolation.
// gvarTupleHasNonzeroCombinedSparseDeltas validates a sparse tuple while
// determining whether any duplicate-index run contributes. Combining domain
// validation and contribution detection avoids two full traversals before
// sparse expansion. Duplicate anchors whose vectors cancel cannot affect IUP.
func gvarTupleHasNonzeroCombinedSparseDeltas(pointCount int, tuple *decodedGvarTupleVariation, overflowMessage string) (bool, error) {
	if tuple == nil || tuple.allPoints {
		return false, errors.New("goheadless: invalid sparse gvar tuple")
	}
	if pointCount < 0 || pointCount > maxGvarDecodedValues || pointCount > int(^uint16(0))+1 {
		return false, errors.New("goheadless: invalid gvar tuple point domain")
	}
	if len(tuple.points) != len(tuple.xDeltas) || len(tuple.points) != len(tuple.yDeltas) {
		return false, errors.New("goheadless: sparse gvar tuple point and delta counts differ")
	}
	maxInt := int64(^uint(0) >> 1)
	minInt := -maxInt - 1
	hasContribution := false
	for i := 0; i < len(tuple.points); {
		point := tuple.points[i]
		if int(point) >= pointCount || (i > 0 && point < tuple.points[i-1]) {
			return false, errors.New("goheadless: invalid sparse gvar tuple point index order or range")
		}
		var deltaX, deltaY int64
		for i < len(tuple.points) && tuple.points[i] == point {
			deltaX += int64(tuple.xDeltas[i])
			deltaY += int64(tuple.yDeltas[i])
			i++
		}
		if deltaX < minInt || deltaX > maxInt || deltaY < minInt || deltaY > maxInt {
			return false, errors.New(overflowMessage)
		}
		if deltaX != 0 || deltaY != 0 {
			hasContribution = true
		}
	}
	return hasContribution, nil
}

func validateGvarTuplePointDomain(pointCount int, tuple *decodedGvarTupleVariation) error {
	if tuple == nil {
		return errors.New("goheadless: nil decoded gvar tuple")
	}
	if pointCount < 0 || pointCount > maxGvarDecodedValues || pointCount > int(^uint16(0))+1 {
		return errors.New("goheadless: invalid gvar tuple point domain")
	}
	if tuple.allPoints {
		if len(tuple.points) != 0 || len(tuple.xDeltas) != pointCount || len(tuple.yDeltas) != pointCount {
			return errors.New("goheadless: all-points gvar tuple delta count mismatch")
		}
		return nil
	}
	if len(tuple.points) != len(tuple.xDeltas) || len(tuple.points) != len(tuple.yDeltas) {
		return errors.New("goheadless: sparse gvar tuple point and delta counts differ")
	}
	for i, point := range tuple.points {
		if int(point) >= pointCount || (i > 0 && point < tuple.points[i-1]) {
			return errors.New("goheadless: invalid sparse gvar tuple point index order or range")
		}
	}
	return nil
}

// expandGvarCompositeTupleDeltas expands a composite glyph tuple over its
// component pseudo-points followed by the four phantom points. Unlike simple
// glyph contours, component pseudo-points are not IUP-interpolated.
func expandGvarCompositeTupleDeltas(componentCount int, tuple *decodedGvarTupleVariation) ([]GlyphPoint, error) {
	if tuple == nil {
		return nil, errors.New("goheadless: nil composite gvar tuple")
	}
	if componentCount < 0 || componentCount > maxGlyphOutlineComponents {
		return nil, errors.New("goheadless: composite gvar component count exceeds limit")
	}
	pointCount := componentCount + 4
	if pointCount > maxGvarDecodedValues || pointCount > int(^uint16(0))+1 {
		return nil, errors.New("goheadless: composite gvar point domain exceeds limit")
	}
	deltas := make([]GlyphPoint, pointCount)
	if tuple.allPoints {
		if len(tuple.points) != 0 || len(tuple.xDeltas) != pointCount || len(tuple.yDeltas) != pointCount {
			return nil, errors.New("goheadless: all-points composite gvar tuple delta count mismatch")
		}
		for i := range deltas {
			deltas[i] = GlyphPoint{X: int(tuple.xDeltas[i]), Y: int(tuple.yDeltas[i])}
		}
		return deltas, nil
	}
	if len(tuple.points) != len(tuple.xDeltas) || len(tuple.points) != len(tuple.yDeltas) {
		return nil, errors.New("goheadless: sparse composite gvar tuple point and delta counts differ")
	}
	// Sparse points are sorted, so combine each duplicate-index run directly
	// into the result. Keep each run wide until the platform-int check; this
	// avoids two point-domain-sized temporary accumulator slices.
	maxInt := int64(^uint(0) >> 1)
	minInt := -maxInt - 1
	for i := 0; i < len(tuple.points); {
		point := tuple.points[i]
		index := int(point)
		if index >= pointCount || (i > 0 && point < tuple.points[i-1]) {
			return nil, errors.New("goheadless: invalid sparse composite gvar point index order or range")
		}
		var deltaX, deltaY int64
		for i < len(tuple.points) && tuple.points[i] == point {
			deltaX += int64(tuple.xDeltas[i])
			deltaY += int64(tuple.yDeltas[i])
			i++
		}
		if deltaX < minInt || deltaX > maxInt || deltaY < minInt || deltaY > maxInt {
			return nil, errors.New("goheadless: composite gvar duplicate delta sum exceeds platform int range")
		}
		deltas[index] = GlyphPoint{X: int(deltaX), Y: int(deltaY)}
	}
	return deltas, nil
}

// applyGvarCompositeTupleVariations accumulates tuple deltas for component
// pseudo-points and phantom points. The returned slice preserves that point
// domain; callers apply the first componentCount entries to component offsets.
// newGvarTupleAccumulatorBuffers partitions one backing allocation into
// independent X/Y sum and compensation domains.
func newGvarTupleAccumulatorBuffers(pointCount int) (accumX, accumY, compensationX, compensationY []float64) {
	if pointCount <= 0 {
		return nil, nil, nil, nil
	}
	storage := make([]float64, pointCount*4)
	accumX = storage[:pointCount:pointCount]
	accumY = storage[pointCount : 2*pointCount : 2*pointCount]
	compensationX = storage[2*pointCount : 3*pointCount : 3*pointCount]
	compensationY = storage[3*pointCount : 4*pointCount : 4*pointCount]
	return
}

func applyGvarCompositeTupleVariations(componentCount int, tuples []decodedGvarTupleVariation, coordinates []float64) ([]GlyphPoint, error) {
	if componentCount < 0 || componentCount > maxGlyphOutlineComponents {
		return nil, errors.New("goheadless: composite gvar component count exceeds limit")
	}
	pointCount := componentCount + 4
	if pointCount > maxGvarDecodedValues || pointCount > int(^uint16(0))+1 {
		return nil, errors.New("goheadless: composite gvar point domain exceeds limit")
	}
	if len(tuples) > maxGvarTupleCount {
		return nil, errors.New("goheadless: composite gvar tuple count exceeds limit")
	}
	if len(tuples) == 0 {
		// An empty tuple set has no deltas to accumulate. Return the required
		// zero-valued component/phantom domain without allocating four
		// point-sized floating-point work buffers.
		return make([]GlyphPoint, pointCount), nil
	}
	var accumX, accumY, compensationX, compensationY []float64
	var exactCorrectionX, exactCorrectionY gvarExactCorrectionWorkspace
	var previousScalarTuple *decodedGvarTupleVariation
	var previousScalar float64
	previousScalarValid := false
	maxInt := int64(^uint(0) >> 1)
	minInt := -maxInt - 1
	for tupleIndex := range tuples {
		tuple := &tuples[tupleIndex]
		var scalar float64
		if previousScalarValid && sameGvarTupleScalarRegion(previousScalarTuple, tuple) {
			// Adjacent tuples with identical peak/intermediate-region metadata
			// share one scalar evaluation, just like simple-outline GVAR.
			scalar = previousScalar
		} else {
			var err error
			scalar, err = tuple.scalarAt(coordinates)
			if err != nil {
				return nil, fmt.Errorf("goheadless: composite gvar tuple %d scalar: %w", tupleIndex, err)
			}
			previousScalarTuple, previousScalar, previousScalarValid = tuple, scalar, tuple != nil
		}
		if tuple.allPoints {
			if len(tuple.points) != 0 || len(tuple.xDeltas) != pointCount || len(tuple.yDeltas) != pointCount {
				return nil, fmt.Errorf("goheadless: composite gvar tuple %d deltas: %w",
					tupleIndex, errors.New("goheadless: all-points gvar tuple delta count mismatch"))
			}
			if scalar == 0 {
				continue
			}
			for point := 0; point < pointCount; point++ {
				dx, dy := int64(tuple.xDeltas[point]), int64(tuple.yDeltas[point])
				if dx == 0 && dy == 0 {
					continue
				}
				// A nonzero scalar alone does not imply a contribution: avoid
				// allocating point-domain accumulators for all-zero tuples.
				if accumX == nil {
					accumX, accumY, compensationX, compensationY = newGvarTupleAccumulatorBuffers(pointCount)
				}
				if dx != 0 {
					accumulateGvarTupleDelta(accumX, compensationX, &exactCorrectionX, point, dx, scalar)
				}
				if dy != 0 {
					accumulateGvarTupleDelta(accumY, compensationY, &exactCorrectionY, point, dy, scalar)
				}
			}
			continue
		}
		if len(tuple.points) != len(tuple.xDeltas) || len(tuple.points) != len(tuple.yDeltas) {
			return nil, fmt.Errorf("goheadless: composite gvar tuple %d deltas: %w",
				tupleIndex, errors.New("goheadless: sparse gvar tuple point and delta counts differ"))
		}
		// Sparse composite tuples are ordered by point index. Validate and
		// combine each duplicate run in one traversal; this avoids a separate
		// point-domain validation pass before accumulation. Inactive tuples
		// still traverse every run so malformed point indices remain errors.
		for i := 0; i < len(tuple.points); {
			pointIndex := tuple.points[i]
			if int(pointIndex) >= pointCount || (i > 0 && pointIndex < tuple.points[i-1]) {
				return nil, fmt.Errorf("goheadless: composite gvar tuple %d deltas: %w",
					tupleIndex, errors.New("goheadless: invalid sparse gvar tuple point index order or range"))
			}
			point := int(pointIndex)
			var deltaX, deltaY int64
			for i < len(tuple.points) && tuple.points[i] == pointIndex {
				deltaX += int64(tuple.xDeltas[i])
				deltaY += int64(tuple.yDeltas[i])
				i++
			}
			if scalar == 0 {
				continue
			}
			if deltaX < minInt || deltaX > maxInt || deltaY < minInt || deltaY > maxInt {
				return nil, fmt.Errorf("goheadless: composite gvar tuple %d deltas: %w",
					tupleIndex, errors.New("goheadless: composite gvar duplicate delta sum exceeds platform int range"))
			}
			if deltaX == 0 && deltaY == 0 {
				continue
			}
			if accumX == nil {
				accumX, accumY, compensationX, compensationY = newGvarTupleAccumulatorBuffers(pointCount)
			}
			accumulateGvarTupleDelta(accumX, compensationX, &exactCorrectionX, point, deltaX, scalar)
			accumulateGvarTupleDelta(accumY, compensationY, &exactCorrectionY, point, deltaY, scalar)
		}
	}
	result := make([]GlyphPoint, pointCount)
	if accumX == nil {
		return result, nil
	}
	for point := range result {
		dx, dy := roundGvarTupleDelta(accumX[point], compensationX[point], gvarCorrectionAt(exactCorrectionX.values, point)), roundGvarTupleDelta(accumY[point], compensationY[point], gvarCorrectionAt(exactCorrectionY.values, point))
		if math.IsNaN(dx) || math.IsInf(dx, 0) || math.IsNaN(dy) || math.IsInf(dy, 0) ||
			dx > 1<<30 || dx < -(1<<30) || dy > 1<<30 || dy < -(1<<30) {
			return nil, errors.New("goheadless: accumulated composite gvar delta exceeds safe range")
		}
		result[point] = GlyphPoint{X: int(dx), Y: int(dy)}
	}
	return result, nil
}

// expandGvarTupleDeltas expands one decoded tuple into the complete glyph point
// domain. contourEnds contains exclusive end offsets into outlinePoints;
// phantom points follow the outline points and are copied directly, never IUP
// interpolated. Returned GlyphPoint X/Y fields hold design-unit deltas.
func expandGvarTupleDeltas(outlinePoints []GlyphPoint, contourEnds []int, tuple *decodedGvarTupleVariation) ([]GlyphPoint, error) {
	if tuple == nil {
		return nil, errors.New("goheadless: nil decoded gvar tuple")
	}
	const phantomPointCount = 4
	outlineCount := len(outlinePoints)
	if outlineCount > maxGlyphOutlinePoints || outlineCount+phantomPointCount > maxGvarDecodedValues {
		return nil, errors.New("goheadless: gvar glyph point domain exceeds budget")
	}
	previousEnd := 0
	for _, end := range contourEnds {
		if end <= previousEnd || end > outlineCount {
			return nil, errors.New("goheadless: invalid gvar contour end offsets")
		}
		previousEnd = end
	}
	if (outlineCount == 0 && len(contourEnds) != 0) || (outlineCount != 0 && previousEnd != outlineCount) {
		return nil, errors.New("goheadless: gvar contour ends do not cover outline points")
	}
	pointCount := outlineCount + phantomPointCount
	if pointCount > int(^uint16(0))+1 {
		return nil, errors.New("goheadless: gvar point domain exceeds packed point-number range")
	}
	maxInt := int64(^uint(0) >> 1)
	minInt := -maxInt - 1
	if tuple.allPoints {
		if len(tuple.points) != 0 || len(tuple.xDeltas) != pointCount || len(tuple.yDeltas) != pointCount {
			return nil, errors.New("goheadless: all-points gvar tuple delta count mismatch")
		}
		// All-points tuples need neither sparse touched-point tracking nor IUP
		// work buffers. Convert directly into the owned result slice.
		result := make([]GlyphPoint, pointCount)
		for i := range result {
			deltaX, deltaY := int64(tuple.xDeltas[i]), int64(tuple.yDeltas[i])
			if deltaX < minInt || deltaX > maxInt || deltaY < minInt || deltaY > maxInt {
				return nil, errors.New("goheadless: expanded gvar delta exceeds platform int range")
			}
			result[i] = GlyphPoint{X: int(deltaX), Y: int(deltaY)}
		}
		return result, nil
	}
	if len(tuple.points) > maxGvarDecodedValues {
		return nil, errors.New("goheadless: sparse gvar tuple point count exceeds allocation budget")
	}
	if len(tuple.points) != len(tuple.xDeltas) || len(tuple.points) != len(tuple.yDeltas) {
		return nil, errors.New("goheadless: sparse gvar tuple point and delta counts differ")
	}
	if outlineCount == 0 {
		// With no outline contours, sparse points can only address the four
		// phantom points. Accumulate in fixed-size wide locals and allocate
		// only the returned point slice.
		var x, y [phantomPointCount]int64
		for i, point := range tuple.points {
			index := int(point)
			if index >= phantomPointCount || (i > 0 && point < tuple.points[i-1]) {
				return nil, errors.New("goheadless: invalid sparse gvar point index order or range")
			}
			x[index] += int64(tuple.xDeltas[i])
			y[index] += int64(tuple.yDeltas[i])
		}
		result := make([]GlyphPoint, phantomPointCount)
		for i := range result {
			if x[i] < minInt || x[i] > maxInt || y[i] < minInt || y[i] > maxInt {
				return nil, errors.New("goheadless: expanded gvar delta exceeds platform int range")
			}
			result[i] = GlyphPoint{X: int(x[i]), Y: int(y[i])}
		}
		return result, nil
	}
	// Validate the complete sparse index stream before allocating buffers
	// proportional to the glyph point domain.
	for i, point := range tuple.points {
		if int(point) >= pointCount || (i > 0 && point < tuple.points[i-1]) {
			return nil, errors.New("goheadless: invalid sparse gvar point index order or range")
		}
	}
	x := make([]int64, pointCount)
	y := make([]int64, pointCount)
	touched := make([]bool, pointCount)
	// Discover active contours while accumulating the already ordered sparse
	// deltas. This avoids a second traversal of the tuple point stream.
	activeContourCapacity := len(tuple.points)
	if activeContourCapacity > len(contourEnds) {
		activeContourCapacity = len(contourEnds)
	}
	activeContours := make([]int, 0, activeContourCapacity)
	contourIndex := 0
	previousContour := -1
	for i, point := range tuple.points {
		index := int(point)
		touched[index] = true
		x[index] += int64(tuple.xDeltas[i])
		y[index] += int64(tuple.yDeltas[i])
		if index >= outlineCount {
			continue
		}
		for contourIndex < len(contourEnds) && index >= contourEnds[contourIndex] {
			contourIndex++
		}
		if contourIndex >= len(contourEnds) {
			return nil, errors.New("goheadless: sparse gvar point has no containing contour")
		}
		if contourIndex != previousContour {
			activeContours = append(activeContours, contourIndex)
			previousContour = contourIndex
		}
	}
	// Only active contours need anchor summarization and IUP interpolation.
	sparseAnchorIndex := 0
	for _, contourIndex := range activeContours {
		start := 0
		if contourIndex > 0 {
			start = contourEnds[contourIndex-1]
		}
		end := contourEnds[contourIndex]
		contourPoints := outlinePoints[start:end]
		contourTouched := touched[start:end]
		firstTouched, touchedCount, nextSparseAnchorIndex := summarizeGvarSparseContourAnchorsFromCursor(tuple.points, sparseAnchorIndex, start, end)
		sparseAnchorIndex = nextSparseAnchorIndex
		if err := iupInterpolateGlyphContourDeltasInt64BothAxesWithSummary(
			contourPoints,
			x[start:end],
			y[start:end],
			contourTouched,
			firstTouched,
			touchedCount,
		); err != nil {
			return nil, err
		}
	}
	// The four phantom points are outside every contour. Their deltas
	// are meaningful only when explicitly present in the sparse tuple.
	result := make([]GlyphPoint, pointCount)
	for i := range result {
		if x[i] < minInt || x[i] > maxInt || y[i] < minInt || y[i] > maxInt {
			return nil, errors.New("goheadless: expanded gvar delta exceeds platform int range")
		}
		result[i].X = int(x[i])
		result[i].Y = int(y[i])
	}
	return result, nil
}

func expandGvarSparseTupleDeltasInto(outlinePoints []GlyphPoint, contourEnds []int, tuple *decodedGvarTupleVariation, x, y []int64, touched []bool, resetPoints []uint16, resetContours, activeContours []int) ([]int, error) {
	pointCount := len(outlinePoints) + 4
	if tuple == nil || tuple.allPoints {
		return activeContours, errors.New("goheadless: invalid sparse gvar tuple workspace request")
	}
	if len(x) != pointCount || len(y) != pointCount || len(touched) != pointCount {
		return activeContours, errors.New("goheadless: sparse gvar tuple workspace has incorrect point domain")
	}
	if err := validateGvarTuplePointDomain(pointCount, tuple); err != nil {
		return activeContours, err
	}
	return expandGvarSparseTupleDeltasIntoValidated(outlinePoints, contourEnds, tuple, x, y, touched, resetPoints, resetContours, activeContours)
}

// expandGvarSparseTupleDeltasIntoValidated applies a sparse tuple whose point
// domain, ordering, and delta lengths have already been validated by the
// caller. Keeping the checked wrapper above preserves the standalone helper
// contract while allowing the GVAR application path to reuse its contribution
// scan instead of traversing the same point stream a second time.
func expandGvarSparseTupleDeltasIntoValidated(outlinePoints []GlyphPoint, contourEnds []int, tuple *decodedGvarTupleVariation, x, y []int64, touched []bool, resetPoints []uint16, resetContours, activeContours []int) ([]int, error) {
	return expandGvarSparseTupleDeltasIntoValidatedWithSummaries(outlinePoints, contourEnds, tuple, x, y, touched, resetPoints, resetContours, activeContours, nil, nil)
}

func expandGvarSparseTupleDeltasIntoValidatedWithSummaries(outlinePoints []GlyphPoint, contourEnds []int, tuple *decodedGvarTupleVariation, x, y []int64, touched []bool, resetPoints []uint16, resetContours, activeContours, firstTouchedByActive, touchedCountByActive []int) ([]int, error) {
	pointCount := len(outlinePoints) + 4
	if tuple == nil || tuple.allPoints {
		return activeContours, errors.New("goheadless: invalid sparse gvar tuple workspace request")
	}
	if len(x) != pointCount || len(y) != pointCount || len(touched) != pointCount {
		return activeContours, errors.New("goheadless: sparse gvar tuple workspace has incorrect point domain")
	}
	if (firstTouchedByActive == nil) != (touchedCountByActive == nil) ||
		(firstTouchedByActive != nil && (len(firstTouchedByActive) < cap(activeContours) || len(touchedCountByActive) < cap(activeContours))) {
		return activeContours, errors.New("goheadless: sparse gvar contour summary workspace has incorrect capacity")
	}
	// Only contours touched by the preceding tuple can contain stale
	// interpolated values. Reset their X/Y ranges, but clear touched flags only
	// at the preceding tuple's explicit anchors instead of scanning every
	// point in each active contour.
	for i := 0; i < len(resetContours); {
		firstContour := resetContours[i]
		if firstContour < 0 || firstContour >= len(contourEnds) {
			return activeContours, errors.New("goheadless: invalid sparse gvar reset contour")
		}
		start := 0
		if firstContour > 0 {
			start = contourEnds[firstContour-1]
		}
		end := contourEnds[firstContour]
		i++
		// Active contours are normally ordered. Coalesce adjacent contours
		// into one clear range to reduce repeated slice setup and clear calls
		// when a sparse tuple touches a contiguous run of contours.
		for i < len(resetContours) && resetContours[i] == resetContours[i-1]+1 {
			contourIndex := resetContours[i]
			if contourIndex < 0 || contourIndex >= len(contourEnds) {
				return activeContours, errors.New("goheadless: invalid sparse gvar reset contour")
			}
			end = contourEnds[contourIndex]
			i++
		}
		clear(x[start:end])
		clear(y[start:end])
	}
	// resetPoints comes from the preceding validated, sorted tuple. Its
	// final entry therefore bounds the complete reset domain, including the
	// phantom suffix, without scanning that suffix just to validate it.
	if len(resetPoints) > 0 && int(resetPoints[len(resetPoints)-1]) >= pointCount {
		return activeContours, errors.New("goheadless: invalid sparse gvar reset point")
	}
	// A phantom-only preceding tuple cannot have left outline touched flags.
	// Its phantom flags are cleared with the four-point tail below, so avoid
	// walking its point list when no outline contour was active.
	if len(resetContours) > 0 {
		resetStart, resetEnd := -1, -1
		for _, point := range resetPoints {
			index := int(point)
			// Decoded sparse indices are nondecreasing. Repeated indices are
			// valid and their deltas were already combined during expansion.
			if index >= len(outlinePoints) {
				break
			}
			if resetStart < 0 {
				resetStart, resetEnd = index, index+1
				continue
			}
			if index == resetEnd-1 {
				continue
			}
			if index == resetEnd {
				resetEnd++
				continue
			}
			// Consecutive explicit anchors form a dense flag range; clear
			// the range at once rather than issuing one write per anchor.
			clear(touched[resetStart:resetEnd])
			resetStart, resetEnd = index, index+1
		}
		if resetStart >= 0 {
			clear(touched[resetStart:resetEnd])
		}
	}
	clear(x[len(outlinePoints):])
	clear(y[len(outlinePoints):])
	clear(touched[len(outlinePoints):])

	activeContours = activeContours[:0]
	contourSearchStart := 0
	if len(tuple.points) > 0 && int(tuple.points[0]) < len(outlinePoints) {
		firstOutlinePoint := int(tuple.points[0])
		// Start at the first contour that can contain this tuple's first
		// outline anchor; subsequent sorted anchors advance linearly.
		contourSearchStart = gvarFirstContourEndingAfter(contourEnds, firstOutlinePoint)
	}
	previousContour := -1
	if firstTouchedByActive != nil {
		// The reusable path has summary storage for every possible active
		// contour. Keep this traversal separate so its per-anchor hot loop
		// performs no workspace-mode branch.
		for i := 0; i < len(tuple.points); {
			encodedIndex := tuple.points[i]
			index := int(encodedIndex)
			var dx, dy int64
			for i < len(tuple.points) && tuple.points[i] == encodedIndex {
				dx += int64(tuple.xDeltas[i])
				dy += int64(tuple.yDeltas[i])
				i++
			}
			touched[index] = true
			if dx != 0 {
				x[index] += dx
			}
			if dy != 0 {
				y[index] += dy
			}
			if index >= len(outlinePoints) {
				continue
			}
			for contourSearchStart < len(contourEnds) && index >= contourEnds[contourSearchStart] {
				contourSearchStart++
			}
			contourIndex := contourSearchStart
			if contourIndex >= len(contourEnds) {
				continue
			}
			contourSearchStart = contourIndex
			if contourIndex != previousContour {
				activeContours = append(activeContours, contourIndex)
				activeIndex := len(activeContours) - 1
				if activeIndex >= len(firstTouchedByActive) || activeIndex >= len(touchedCountByActive) {
					return activeContours, errors.New("goheadless: sparse gvar contour summary capacity exceeded")
				}
				contourStart := 0
				if contourIndex > 0 {
					contourStart = contourEnds[contourIndex-1]
				}
				firstTouchedByActive[activeIndex] = index - contourStart
				touchedCountByActive[activeIndex] = 1
				previousContour = contourIndex
			} else {
				activeIndex := len(activeContours) - 1
				if activeIndex >= len(touchedCountByActive) {
					return activeContours, errors.New("goheadless: sparse gvar contour summary capacity exceeded")
				}
				touchedCountByActive[activeIndex]++
			}
		}
	} else {
		// Standalone callers without summary buffers keep the same ordered
		// contour discovery but avoid summary bookkeeping entirely.
		for i := 0; i < len(tuple.points); {
			encodedIndex := tuple.points[i]
			index := int(encodedIndex)
			var dx, dy int64
			for i < len(tuple.points) && tuple.points[i] == encodedIndex {
				dx += int64(tuple.xDeltas[i])
				dy += int64(tuple.yDeltas[i])
				i++
			}
			touched[index] = true
			if dx != 0 {
				x[index] += dx
			}
			if dy != 0 {
				y[index] += dy
			}
			if index >= len(outlinePoints) {
				continue
			}
			for contourSearchStart < len(contourEnds) && index >= contourEnds[contourSearchStart] {
				contourSearchStart++
			}
			contourIndex := contourSearchStart
			if contourIndex >= len(contourEnds) {
				continue
			}
			contourSearchStart = contourIndex
			if contourIndex != previousContour {
				activeContours = append(activeContours, contourIndex)
				previousContour = contourIndex
			}
		}
	}
	// Only contours with explicit sparse points can receive IUP-generated
	// deltas. The ordered active subset was collected during delta expansion.
	if firstTouchedByActive != nil {
		// The reusable path always has summaries from the expansion pass.
		// Keep this branch outside the contour loop so each active contour
		// avoids a repeated workspace-mode check and cursor bookkeeping.
		for activeIndex, contourIndex := range activeContours {
			if contourIndex < 0 || contourIndex >= len(contourEnds) {
				return activeContours, errors.New("goheadless: invalid sparse gvar active contour")
			}
			start := 0
			if contourIndex > 0 {
				start = contourEnds[contourIndex-1]
			}
			end := contourEnds[contourIndex]
			if err := iupInterpolateGlyphContourDeltasInt64BothAxesWithSummary(
				outlinePoints[start:end], x[start:end], y[start:end], touched[start:end],
				firstTouchedByActive[activeIndex], touchedCountByActive[activeIndex],
			); err != nil {
				return activeContours, err
			}
		}
	} else {
		// Standalone callers without summary workspaces retain the positioned
		// cursor fallback, shared across the ordered active-contour sequence.
		sparseAnchorIndex := 0
		for _, contourIndex := range activeContours {
			if contourIndex < 0 || contourIndex >= len(contourEnds) {
				return activeContours, errors.New("goheadless: invalid sparse gvar active contour")
			}
			start := 0
			if contourIndex > 0 {
				start = contourEnds[contourIndex-1]
			}
			end := contourEnds[contourIndex]
			firstTouched, touchedCount, nextSparseAnchorIndex := summarizeGvarSparseContourAnchorsFromCursor(tuple.points, sparseAnchorIndex, start, end)
			sparseAnchorIndex = nextSparseAnchorIndex
			if err := iupInterpolateGlyphContourDeltasInt64BothAxesWithSummary(
				outlinePoints[start:end], x[start:end], y[start:end], touched[start:end],
				firstTouched, touchedCount,
			); err != nil {
				return activeContours, err
			}
		}
	}
	return activeContours, nil
}

func gvarPointCoordinate(point GlyphPoint, xAxis bool) int {
	if xAxis {
		return point.X
	}
	return point.Y
}

// applyGvarTupleVariationsToOutline applies the weighted tuple deltas to a
// decoded simple outline. Phantom-point deltas are intentionally returned
// separately by expandGvarTupleDeltas and are not folded into contour points.
// accumulateGvarTupleDelta preserves multiplication and summation residuals
// while combining one tuple's contribution into a point coordinate. The exact
// second-level accumulator is allocated only when a nonzero residual appears.
type gvarExactCorrectionWorkspace struct {
	values []big.Float
	term   big.Float
}

func accumulateGvarTupleDelta(sum, compensation []float64, exactCorrection *gvarExactCorrectionWorkspace, point int, delta int64, scalar float64) {
	value := float64(delta)
	contribution := value * scalar
	productCorrection := math.FMA(value, scalar, -contribution)
	addGvarExactCorrection(exactCorrection, len(sum), point, productCorrection)

	next := sum[point] + contribution
	var correction float64
	if math.Abs(sum[point]) >= math.Abs(contribution) {
		correction = (sum[point] - next) + contribution
	} else {
		correction = (contribution - next) + sum[point]
	}
	nextCompensation := compensation[point] + correction
	var compensationCorrection float64
	if math.Abs(compensation[point]) >= math.Abs(correction) {
		compensationCorrection = (compensation[point] - nextCompensation) + correction
	} else {
		compensationCorrection = (correction - nextCompensation) + compensation[point]
	}
	addGvarExactCorrection(exactCorrection, len(sum), point, compensationCorrection)
	compensation[point] = nextCompensation
	sum[point] = next
}

// addGvarExactCorrection accumulates a nonzero float64 residual without
// allowing later cancellation to erase its low-order contribution.
func addGvarExactCorrection(workspace *gvarExactCorrectionWorkspace, pointCount, point int, value float64) {
	if value == 0 {
		return
	}
	if workspace.values == nil {
		workspace.values = make([]big.Float, pointCount)
	}
	correction := &workspace.values[point]
	if correction.Prec() == 0 {
		correction.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven).SetFloat64(value)
		return
	}
	workspace.term.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven).SetFloat64(value)
	correction.Add(correction, &workspace.term)
}

// gvarCorrectionAt returns the per-point exact residual, or nil when no
// nonzero residual was produced for this coordinate.
func gvarCorrectionAt(corrections []big.Float, point int) *big.Float {
	if len(corrections) == 0 {
		return nil
	}
	return &corrections[point]
}

// roundGvarTupleDelta combines all accumulators and rounds the exact sum
// directly to an integer. An intermediate float64 conversion could erase a
// residual smaller than the sum's ULP even when it decides a half-integer tie.
func roundGvarTupleDelta(sum, compensation float64, exactCorrection *big.Float) float64 {
	if compensation == 0 && (exactCorrection == nil || exactCorrection.Prec() == 0 || exactCorrection.Sign() == 0) {
		return math.Round(sum)
	}
	var exact, term big.Float
	exact.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven).SetFloat64(sum)
	term.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven).SetFloat64(compensation)
	exact.Add(&exact, &term)
	if exactCorrection != nil && exactCorrection.Prec() != 0 && exactCorrection.Sign() != 0 {
		exact.Add(&exact, exactCorrection)
	}
	negative := exact.Sign() < 0
	if negative {
		exact.Neg(&exact)
	}
	integer, _ := exact.Int(nil)
	var integerPart, fraction, half big.Float
	integerPart.SetPrec(exactFloat64SumPrecision).SetInt(integer)
	fraction.SetPrec(exactFloat64SumPrecision).Sub(&exact, &integerPart)
	half.SetPrec(exactFloat64SumPrecision).SetFloat64(0.5)
	if fraction.Cmp(&half) >= 0 {
		integer.Add(integer, big.NewInt(1))
	}
	if negative {
		integer.Neg(integer)
	}
	rounded, _ := new(big.Float).SetInt(integer).Float64()
	return rounded
}

// gvarSparseActiveContourCapacity reserves enough reusable contour slots for
// the largest sparse tuple in the remaining sequence, bounded by the number
// of contours that can actually become active.
func gvarSparseActiveContourCapacity(tuples []decodedGvarTupleVariation, contourEnds []int) int {
	if len(contourEnds) == 0 {
		return 0
	}
	outlinePointCount := contourEnds[len(contourEnds)-1]
	if outlinePointCount <= 0 {
		return 0
	}
	maxActiveContours := 0
	for i := range tuples {
		tuple := &tuples[i]
		if tuple.allPoints {
			continue
		}
		// A tuple cannot improve the current maximum when even its raw
		// entry count is no larger. Every active contour needs at least
		// one unique outline anchor.
		if len(tuple.points) <= maxActiveContours {
			continue
		}
		firstOutlinePoint := int(tuple.points[0])
		if firstOutlinePoint >= outlinePointCount {
			continue
		}
		activeContours := 0
		// Sparse points are sorted. Binary-search the first anchor once so
		// tuples concentrated in late contours do not scan every preceding
		// contour merely to establish their initial cursor.
		contourSearchStart := gvarFirstContourEndingAfter(contourEnds, firstOutlinePoint)
		previousContour := -1
		for pointIndex := 0; pointIndex < len(tuple.points); {
			encodedPoint := tuple.points[pointIndex]
			point := int(encodedPoint)
			// Sparse point indices are sorted. The phantom suffix cannot
			// activate contours, so it is outside this capacity calculation.
			if point >= outlinePointCount {
				break
			}
			// Consume a duplicate-anchor run as one unit. Duplicates cannot
			// increase active-contour capacity, so avoid converting and
			// classifying each repeated entry in the outer contour walk.
			for pointIndex < len(tuple.points) && tuple.points[pointIndex] == encodedPoint {
				pointIndex++
			}
			for contourSearchStart < len(contourEnds) && point >= contourEnds[contourSearchStart] {
				contourSearchStart++
			}
			if contourSearchStart >= len(contourEnds) {
				break
			}
			if contourSearchStart != previousContour {
				activeContours++
				previousContour = contourSearchStart
				if activeContours >= len(contourEnds) {
					return len(contourEnds)
				}
			}
		}
		if activeContours > maxActiveContours {
			maxActiveContours = activeContours
		}
	}
	return maxActiveContours
}

// newGvarSparseActiveContourBuffers gives the alternating active-contour
// lists separate capacity windows over one backing allocation. The lists
// must remain disjoint because one is read to reset the previous tuple while
// the other is populated for the current tuple.
func newGvarSparseActiveContourBuffers(capacity int) ([]int, []int) {
	if capacity <= 0 {
		return nil, nil
	}
	storage := make([]int, 2*capacity)
	return storage[:0:capacity], storage[capacity : capacity : 2*capacity]
}

// newGvarSparseDeltaBuffers stores the X and Y accumulators in disjoint
// windows of one allocation. Sparse tuple expansion indexes both domains
// identically, so sharing the backing array avoids a second point-domain
// allocation without changing the slice-based expansion interface.
func newGvarSparseDeltaBuffers(pointCount int) ([]int64, []int64) {
	if pointCount <= 0 {
		return nil, nil
	}
	storage := make([]int64, 2*pointCount)
	return storage[:pointCount:pointCount], storage[pointCount : 2*pointCount : 2*pointCount]
}

// newGvarSparseActiveContourSummaryBuffers stores each active contour's first
// explicit anchor and unique-anchor count alongside the active-contour list.
// The summaries are populated during sparse delta expansion, avoiding a
// second traversal of the tuple's sorted point stream before IUP.
func newGvarSparseActiveContourSummaryBuffers(capacity int) ([]int, []int) {
	if capacity <= 0 {
		return nil, nil
	}
	storage := make([]int, 2*capacity)
	return storage[:capacity:capacity], storage[capacity : 2*capacity : 2*capacity]
}

// newGvarSparseActiveContourWorkspaceBuffers places the alternating contour
// lists and their IUP summaries in four disjoint windows of one allocation.
// The lists swap roles between tuples, while the summary windows are rewritten
// during each expansion, so all four windows can safely share this backing
// storage without overlapping.
func newGvarSparseActiveContourWorkspaceBuffers(capacity int) (touched, previous, firstTouched, touchedCounts []int) {
	if capacity <= 0 {
		return nil, nil, nil, nil
	}
	storage := make([]int, 4*capacity)
	return storage[:0:capacity],
		storage[capacity : capacity : 2*capacity],
		storage[2*capacity : 3*capacity : 3*capacity],
		storage[3*capacity : 4*capacity : 4*capacity]
}

// gvarTuplesCanUseCompactPhantomAccumulator reports whether every tuple
// stays outside the outline point domain. Empty sparse tuples are harmless:
// their validated point stream cannot contribute or require IUP workspaces.
func gvarTuplesCanUseCompactPhantomAccumulator(tuples []decodedGvarTupleVariation, outlinePointCount int) bool {
	if len(tuples) == 0 || outlinePointCount < 0 {
		return false
	}
	for i := range tuples {
		tuple := &tuples[i]
		if tuple.allPoints || len(tuple.points) != len(tuple.xDeltas) || len(tuple.points) != len(tuple.yDeltas) {
			return false
		}
		// Sparse point numbers are ordered and duplicate runs are additive.
		// Classify the combined anchor delta rather than individual entries:
		// duplicate outline anchors that cancel cannot affect IUP and should
		// not force a glyph-wide accumulator.
		for pointIndex := 0; pointIndex < len(tuple.points); {
			point := tuple.points[pointIndex]
			// Sparse indices are sorted. Once the phantom suffix begins,
			// no later entry can require an outline accumulator.
			if int(point) >= outlinePointCount {
				break
			}
			var deltaX, deltaY int64
			for pointIndex < len(tuple.points) && tuple.points[pointIndex] == point {
				deltaX += int64(tuple.xDeltas[pointIndex])
				deltaY += int64(tuple.yDeltas[pointIndex])
				pointIndex++
			}
			if int(point) < outlinePointCount && (deltaX != 0 || deltaY != 0) {
				return false
			}
		}
	}
	return true
}

func gvarSparseTupleHasNonzeroOutlineDelta(tuple *decodedGvarTupleVariation, outlinePointCount int) bool {
	if tuple == nil || tuple.allPoints || len(tuple.points) != len(tuple.xDeltas) || len(tuple.points) != len(tuple.yDeltas) {
		return true
	}
	// Sparse point indices are sorted and duplicate entries are additive.
	// Classify each unique outline anchor by its combined delta so cancelling
	// duplicates do not force the glyph-wide IUP workspace in mixed sequences.
	for i := 0; i < len(tuple.points); {
		point := tuple.points[i]
		// The sorted phantom suffix cannot contain another outline anchor.
		// Stop here instead of combining phantom deltas that this predicate
		// does not need to inspect.
		if int(point) >= outlinePointCount {
			break
		}
		var deltaX, deltaY int64
		for i < len(tuple.points) && tuple.points[i] == point {
			deltaX += int64(tuple.xDeltas[i])
			deltaY += int64(tuple.yDeltas[i])
			i++
		}
		if int(point) < outlinePointCount && (deltaX != 0 || deltaY != 0) {
			return true
		}
	}
	return false
}

func applyGvarTupleVariationsToOutline(outline GlyphOutline, tuples []decodedGvarTupleVariation, coordinates []float64) (GlyphOutline, [4]GlyphPoint, error) {
	var phantom [4]GlyphPoint
	if len(tuples) > maxGvarTupleCount {
		return GlyphOutline{}, phantom, errors.New("goheadless: gvar tuple count exceeds limit")
	}
	// Count and validate first so the flattened point domain is allocated
	// exactly once instead of growing geometrically as contours are appended.
	pointCount := 0
	for _, contour := range outline.Contours {
		if len(contour) == 0 {
			return GlyphOutline{}, phantom, errors.New("goheadless: empty contour in gvar outline")
		}
		if pointCount > maxGlyphOutlinePoints-len(contour) {
			return GlyphOutline{}, phantom, errors.New("goheadless: gvar outline point budget exceeded")
		}
		pointCount += len(contour)
	}
	if pointCount+4 > maxGvarDecodedValues || pointCount+4 > int(^uint16(0))+1 {
		return GlyphOutline{}, phantom, errors.New("goheadless: gvar outline point domain exceeds limit")
	}
	flat := make([]GlyphPoint, pointCount)
	// Contour-end offsets are needed only by sparse tuples for IUP. All-points
	// tuples and phantom-only sparse tuples can use the flattened point domain
	// without allocating a contour-index workspace.
	var ends []int
	flatOffset := 0
	for _, contour := range outline.Contours {
		flatOffset += copy(flat[flatOffset:], contour)
	}
	// Keep the four-slot accumulator only when every tuple is sparse and
	// begins in the phantom domain. Empty sparse tuples cannot contribute and
	// must not disable the compact path for later phantom-only tuples.
	compactPhantomOnly := gvarTuplesCanUseCompactPhantomAccumulator(tuples, pointCount)
	var accumX, accumY, compensationX, compensationY []float64
	var exactCorrectionX, exactCorrectionY gvarExactCorrectionWorkspace
	compactPhantomAccumulators := false
	var sparseX, sparseY []int64
	var sparseTouched []bool
	var sparseTouchedContours, sparsePreviousContours []int
	var sparseFirstTouched, sparseTouchedCounts []int
	var sparsePreviousPoints []uint16
	var previousScalarTuple *decodedGvarTupleVariation
	var previousScalar float64
	previousScalarValid := false
	for tupleIndex := range tuples {
		tuple := &tuples[tupleIndex]
		var scalar float64
		if previousScalarValid && sameGvarTupleScalarRegion(previousScalarTuple, tuple) {
			scalar = previousScalar
		} else {
			var err error
			scalar, err = tuple.scalarAt(coordinates)
			if err != nil {
				return GlyphOutline{}, phantom, fmt.Errorf("goheadless: gvar tuple %d scalar: %w", tupleIndex, err)
			}
			previousScalarTuple, previousScalar, previousScalarValid = tuple, scalar, tuple != nil
		}
		if scalar == 0 {
			if err := validateGvarTuplePointDomain(len(flat)+4, tuple); err != nil {
				return GlyphOutline{}, phantom, fmt.Errorf("goheadless: gvar tuple %d deltas: %w", tupleIndex, err)
			}
			continue
		}
		if !tuple.allPoints {
			// Validate before inspecting sparse values. Duplicate point indices
			// are combined before deciding whether this tuple can contribute.
			hasContribution, err := gvarTupleHasNonzeroCombinedSparseDeltas(len(flat)+4, tuple, "goheadless: sparse gvar duplicate delta sum exceeds platform int range")
			if err != nil {
				return GlyphOutline{}, phantom, fmt.Errorf("goheadless: gvar tuple %d deltas: %w", tupleIndex, err)
			}
			if !hasContribution {
				// Duplicate anchors that cancel to zero interpolate to zero
				// throughout each contour and cannot move phantom points.
				continue
			}
		}
		if tuple.allPoints {
			if err := validateGvarTuplePointDomain(len(flat)+4, tuple); err != nil {
				return GlyphOutline{}, phantom, fmt.Errorf("goheadless: gvar tuple %d deltas: %w", tupleIndex, err)
			}
			// All-points deltas already cover the complete point domain. Feed
			// nonzero entries directly into the compensated accumulators; a
			// structurally valid zero tuple needs no point-sized scratch arrays.
			for point := 0; point < len(flat)+4; point++ {
				dx, dy := int64(tuple.xDeltas[point]), int64(tuple.yDeltas[point])
				if dx == 0 && dy == 0 {
					continue
				}
				if accumX == nil {
					accumX, accumY, compensationX, compensationY = newGvarTupleAccumulatorBuffers(len(flat) + 4)
				}
				if dx != 0 {
					accumulateGvarTupleDelta(accumX, compensationX, &exactCorrectionX, point, dx, scalar)
				}
				if dy != 0 {
					accumulateGvarTupleDelta(accumY, compensationY, &exactCorrectionY, point, dy, scalar)
				}
			}
			continue
		}
		if compactPhantomOnly || !gvarSparseTupleHasNonzeroOutlineDelta(tuple, len(flat)) {
			// The whole-sequence pre-scan already proves that compact-eligible
			// tuples have no nonzero outline deltas. Reuse that result instead
			// of scanning every sparse tuple a second time. In mixed sequences,
			// retain this per-tuple check to keep phantom-only tuples direct.
			for i := 0; i < len(tuple.points); {
				encodedPoint := tuple.points[i]
				point := int(encodedPoint)
				var dx, dy int64
				for i < len(tuple.points) && tuple.points[i] == encodedPoint {
					dx += int64(tuple.xDeltas[i])
					dy += int64(tuple.yDeltas[i])
					i++
				}
				if dx == 0 && dy == 0 {
					continue
				}
				if accumX == nil {
					accumulatorPointCount := len(flat) + 4
					if compactPhantomOnly {
						accumulatorPointCount = 4
						compactPhantomAccumulators = true
					}
					accumX, accumY, compensationX, compensationY = newGvarTupleAccumulatorBuffers(accumulatorPointCount)
				}
				// Sparse point numbers use the glyph-wide domain (outline
				// points followed by four phantom points). Only a sequence
				// proven phantom-only can use the compact local domain.
				accumulatorPoint := point
				if compactPhantomAccumulators {
					accumulatorPoint -= len(flat)
				}
				if dx != 0 {
					accumulateGvarTupleDelta(accumX, compensationX, &exactCorrectionX, accumulatorPoint, dx, scalar)
				}
				if dy != 0 {
					accumulateGvarTupleDelta(accumY, compensationY, &exactCorrectionY, accumulatorPoint, dy, scalar)
				}
			}
			continue
		}
		if sparseX == nil {
			ends = make([]int, len(outline.Contours))
			contourEnd := 0
			for contourIndex, contour := range outline.Contours {
				contourEnd += len(contour)
				ends[contourIndex] = contourEnd
			}
			sparseX, sparseY = newGvarSparseDeltaBuffers(len(flat) + 4)
			sparseTouched = make([]bool, len(flat)+4)
			// A tuple cannot activate more contours than it has point
			// entries. Avoid reserving one slot per glyph contour for a
			// tuple that touches only a small subset.
			contourCapacity := gvarSparseActiveContourCapacity(tuples[tupleIndex:], ends)
			sparseTouchedContours, sparsePreviousContours, sparseFirstTouched, sparseTouchedCounts = newGvarSparseActiveContourWorkspaceBuffers(contourCapacity)
		}
		// Expand sparse deltas and discover active contours in one pass.
		// The contour-index slice is reused across tuples.
		var err error
		sparseTouchedContours, err = expandGvarSparseTupleDeltasIntoValidatedWithSummaries(flat, ends, tuple, sparseX, sparseY, sparseTouched, sparsePreviousPoints, sparsePreviousContours, sparseTouchedContours, sparseFirstTouched, sparseTouchedCounts)
		if err != nil {
			return GlyphOutline{}, phantom, fmt.Errorf("goheadless: gvar tuple %d deltas: %w", tupleIndex, err)
		}
		sparsePreviousPoints = tuple.points
		for _, touchedContour := range sparseTouchedContours {
			start := 0
			if touchedContour > 0 {
				start = ends[touchedContour-1]
			}
			for point := start; point < ends[touchedContour]; point++ {
				dx, dy := sparseX[point], sparseY[point]
				if dx == 0 && dy == 0 {
					continue
				}
				if accumX == nil {
					accumX, accumY, compensationX, compensationY = newGvarTupleAccumulatorBuffers(len(flat) + 4)
				}
				if dx != 0 {
					accumulateGvarTupleDelta(accumX, compensationX, &exactCorrectionX, point, dx, scalar)
				}
				if dy != 0 {
					accumulateGvarTupleDelta(accumY, compensationY, &exactCorrectionY, point, dy, scalar)
				}
			}
		}
		// Phantom points are outside the contour domain and are never IUP
		// interpolated, so only explicitly supplied nonzero phantom deltas apply.
		for point := len(flat); point < len(flat)+4; point++ {
			if !sparseTouched[point] {
				continue
			}
			dx, dy := sparseX[point], sparseY[point]
			if dx == 0 && dy == 0 {
				continue
			}
			if accumX == nil {
				accumX, accumY, compensationX, compensationY = newGvarTupleAccumulatorBuffers(len(flat) + 4)
			}
			if dx != 0 {
				accumulateGvarTupleDelta(accumX, compensationX, &exactCorrectionX, point, dx, scalar)
			}
			if dy != 0 {
				accumulateGvarTupleDelta(accumY, compensationY, &exactCorrectionY, point, dy, scalar)
			}
		}
		sparsePreviousContours, sparseTouchedContours = sparseTouchedContours, sparsePreviousContours
	}
	result := GlyphOutline{Contours: make([][]GlyphPoint, len(outline.Contours))}
	// flat already owns a copy of the base outline. Reuse it as the returned
	// point storage instead of allocating a second point-sized slice.
	pointIndex := 0
	for contourIndex, contour := range outline.Contours {
		contourEnd := pointIndex + len(contour)
		// Clip capacity at each contour boundary so appending to one contour
		// cannot overwrite the next contour in the shared backing array.
		result.Contours[contourIndex] = flat[pointIndex:contourEnd:contourEnd]
		for range contour {
			point := flat[pointIndex]
			var dx, dy float64
			if accumX != nil && !compactPhantomAccumulators {
				// Compact phantom-only accumulators have no outline-point
				// entries; never interpret their first four slots as outline
				// deltas when the glyph itself has contours.
				dx = roundGvarTupleDelta(accumX[pointIndex], compensationX[pointIndex], gvarCorrectionAt(exactCorrectionX.values, pointIndex))
				dy = roundGvarTupleDelta(accumY[pointIndex], compensationY[pointIndex], gvarCorrectionAt(exactCorrectionY.values, pointIndex))
			}
			if math.IsNaN(dx) || math.IsInf(dx, 0) || math.IsNaN(dy) || math.IsInf(dy, 0) ||
				dx > 1<<30 || dx < -(1<<30) || dy > 1<<30 || dy < -(1<<30) {
				return GlyphOutline{}, phantom, errors.New("goheadless: accumulated gvar outline delta exceeds safe range")
			}
			x, y := int64(point.X)+int64(dx), int64(point.Y)+int64(dy)
			if x > 1<<30 || x < -(1<<30) || y > 1<<30 || y < -(1<<30) {
				return GlyphOutline{}, phantom, errors.New("goheadless: varied glyph coordinate exceeds safe range")
			}
			point.X, point.Y = int(x), int(y)
			flat[pointIndex] = point
			pointIndex++
		}
	}
	for i := range phantom {
		index := len(flat) + i
		accumulatorIndex := index
		if compactPhantomAccumulators {
			// Phantom-only sparse tuples use compact four-element
			// accumulators; all other paths retain the glyph-wide domain.
			accumulatorIndex = i
		}
		var dx, dy float64
		if accumX != nil {
			dx = roundGvarTupleDelta(accumX[accumulatorIndex], compensationX[accumulatorIndex], gvarCorrectionAt(exactCorrectionX.values, accumulatorIndex))
			dy = roundGvarTupleDelta(accumY[accumulatorIndex], compensationY[accumulatorIndex], gvarCorrectionAt(exactCorrectionY.values, accumulatorIndex))
		}
		if math.IsNaN(dx) || math.IsInf(dx, 0) || math.IsNaN(dy) || math.IsInf(dy, 0) ||
			dx > 1<<30 || dx < -(1<<30) || dy > 1<<30 || dy < -(1<<30) {
			return GlyphOutline{}, phantom, errors.New("goheadless: accumulated gvar phantom delta exceeds safe range")
		}
		phantom[i] = GlyphPoint{X: int(dx), Y: int(dy)}
	}
	return result, phantom, nil
}

// glyphOutlineBounds returns the extrema of the stored outline points. TrueType
// glyph header bounds are point bounds (including off-curve control points),
// so scanning every decoded point matches the bounds used by phantom metrics.
func glyphOutlineBounds(outline GlyphOutline) (minX, maxX, minY, maxY int, ok bool) {
	for _, contour := range outline.Contours {
		for _, point := range contour {
			if !ok {
				minX, maxX, minY, maxY = point.X, point.X, point.Y, point.Y
				ok = true
				continue
			}
			if point.X < minX {
				minX = point.X
			}
			if point.X > maxX {
				maxX = point.X
			}
			if point.Y < minY {
				minY = point.Y
			}
			if point.Y > maxY {
				maxY = point.Y
			}
		}
	}
	return
}

// applyGvarHorizontalPhantomMetrics derives varied horizontal metrics from
// pp1/pp2. The advance is pp2-pp1; the left bearing is xMin-pp1.
func applyGvarHorizontalPhantomMetrics(advance float64, bearing int16, base, varied GlyphOutline, phantom [4]GlyphPoint) (float64, int16, error) {
	adjustedAdvance := advance + float64(phantom[1].X) - float64(phantom[0].X)
	adjustedBearing := float64(bearing)
	baseMinX, _, _, _, hasBaseBounds := glyphOutlineBounds(base)
	variedMinX, _, _, _, hasVariedBounds := glyphOutlineBounds(varied)
	if hasBaseBounds != hasVariedBounds {
		return 0, 0, errors.New("goheadless: varied glyph outline emptiness changed")
	}
	// Empty glyphs have a zero-sized origin box; pp1 still adjusts their
	// left side bearing even though there are no outline points to bound.
	adjustedBearing += float64(variedMinX) - float64(baseMinX) - float64(phantom[0].X)
	if math.IsNaN(adjustedAdvance) || math.IsInf(adjustedAdvance, 0) || adjustedAdvance < 0 ||
		math.IsNaN(adjustedBearing) || math.IsInf(adjustedBearing, 0) ||
		adjustedBearing < -32768 || adjustedBearing > 32767 {
		return 0, 0, errors.New("goheadless: invalid gvar-adjusted horizontal metrics")
	}
	return adjustedAdvance, int16(math.Round(adjustedBearing)), nil
}

// applyGvarVerticalPhantomMetrics derives varied vertical metrics from
// pp3/pp4. The advance height is pp3-pp4; the top bearing is pp3-yMax.
func applyGvarVerticalPhantomMetrics(advance, bearing float64, base, varied GlyphOutline, phantom [4]GlyphPoint) (float64, float64, error) {
	adjustedAdvance := advance + float64(phantom[2].Y) - float64(phantom[3].Y)
	adjustedBearing := bearing
	_, _, _, baseMaxY, hasBaseBounds := glyphOutlineBounds(base)
	_, _, _, variedMaxY, hasVariedBounds := glyphOutlineBounds(varied)
	if hasBaseBounds != hasVariedBounds {
		return 0, 0, errors.New("goheadless: varied glyph outline emptiness changed")
	}
	// Empty glyphs use a zero-sized origin box, but pp3 still carries the
	// top-side-bearing variation.
	adjustedBearing += float64(phantom[2].Y) - (float64(variedMaxY) - float64(baseMaxY))
	if math.IsNaN(adjustedAdvance) || math.IsInf(adjustedAdvance, 0) || adjustedAdvance < 0 ||
		math.IsNaN(adjustedBearing) || math.IsInf(adjustedBearing, 0) ||
		adjustedBearing < -32768 || adjustedBearing > 32767 {
		return 0, 0, errors.New("goheadless: invalid gvar-adjusted vertical metrics")
	}
	return adjustedAdvance, adjustedBearing, nil
}
