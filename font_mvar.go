package goheadless

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

type mvarValueRecord struct {
	tag string
	outer uint16
	inner uint16
}

type mvarTable struct {
	store *itemVariationStore
	records map[string]mvarValueRecord
}

// parseMVARTable parses the MVAR 1.0 value records and ItemVariationStore.
func isKnownMVARValueTag(tag string) bool {
	switch tag {
	case "hasc", "hdsc", "hlgp", "hcla", "hcld",
		"vasc", "vdsc", "vlgp",
		"hcrs", "hcrn", "hcof", "vcrs", "vcrn", "vcof",
		"xhgt", "cpht",
		"sbxs", "sbys", "sbxo", "sbyo",
		"spxs", "spys", "spxo", "spyo",
		"strs", "stro", "unds", "undo",
		"gsp0", "gsp1", "gsp2", "gsp3", "gsp4",
		"gsp5", "gsp6", "gsp7", "gsp8", "gsp9":
		return true
	default:
		return false
	}
}

// MVAR private-use tags begin with an uppercase ASCII letter and contain
// only uppercase ASCII letters or digits. Unknown private-use tags are ignored.
func isPrivateMVARValueTag(tag string) bool {
	if len(tag) != 4 || tag[0] < 'A' || tag[0] > 'Z' {
		return false
	}
	for i := 1; i < len(tag); i++ {
		if (tag[i] < 'A' || tag[i] > 'Z') && (tag[i] < '0' || tag[i] > '9') {
			return false
		}
	}
	return true
}

func parseMVARTable(data []byte, axisCount int) (*mvarTable, error) {
	if len(data) < 12 {
		return nil, errors.New("goheadless: truncated MVAR header")
	}
	major := binary.BigEndian.Uint16(data[0:2])
	if major != 1 {
		return nil, fmt.Errorf("goheadless: unsupported MVAR major version %d", major)
	}
	// Minor-version additions are forward-compatible: the base ValueRecord
	// layout is defined by recordSize, so readers can skip trailing fields.
	if binary.BigEndian.Uint16(data[4:6]) != 0 {
		return nil, errors.New("goheadless: nonzero MVAR reserved field")
	}
	recordSize := int(binary.BigEndian.Uint16(data[6:8]))
	recordCount := int(binary.BigEndian.Uint16(data[8:10]))
	storeOffset := uint64(binary.BigEndian.Uint16(data[10:12]))
	if recordSize == 0 || (recordCount > 0 && recordSize < 8) || recordCount > (len(data)-12)/recordSize {
		return nil, errors.New("goheadless: invalid MVAR value record array")
	}
	recordsEnd := uint64(12 + recordSize*recordCount)
	if recordCount == 0 {
		if storeOffset != 0 {
			return nil, errors.New("goheadless: MVAR ItemVariationStore offset must be zero without value records")
		}
		return &mvarTable{records: make(map[string]mvarValueRecord)}, nil
	}
	// Validate the complete ValueTag sequence before parsing the potentially
	// much larger ItemVariationStore. Malformed metadata must not force the
	// decoder to allocate and traverse an otherwise valid variation store.
	var previous []byte
	for i := 0; i < recordCount; i++ {
		start := 12 + i*recordSize
		tagBytes := data[start : start+4]
		if previous != nil && bytes.Compare(previous, tagBytes) >= 0 {
			return nil, errors.New("goheadless: MVAR ValueTags are not strictly sorted")
		}
		previous = append(previous[:0], tagBytes...)
		tag := string(tagBytes)
		if !isKnownMVARValueTag(tag) && !isPrivateMVARValueTag(tag) {
			return nil, fmt.Errorf("goheadless: unsupported MVAR ValueTag %q", tag)
		}
	}
	if storeOffset == 0 || storeOffset < recordsEnd || storeOffset > uint64(len(data)-8) {
		return nil, errors.New("goheadless: invalid MVAR ItemVariationStore offset")
	}
	// The extent preflight also validates every RegionIndex reference, so it
	// can preserve the specific missing-region diagnostic without a second
	// header probe that might mask malformed Store format/extent errors.
	// Establish the complete physical extent before decoding regions and
	// delta rows. MVAR metadata has already been validated, so malformed
	// store layouts can be rejected without allocating the decoded store.
	storeLength, err := itemVariationStoreEncodedLength(data[int(storeOffset):])
	if err != nil {
		// Missing RegionIndex references are semantic MVAR errors rather
		// than physical extent failures; preserve their established diagnostic.
		if strings.Contains(err.Error(), "references missing region") {
			return nil, fmt.Errorf("goheadless: invalid MVAR ItemVariationStore: %w", err)
		}
		return nil, fmt.Errorf("goheadless: invalid MVAR ItemVariationStore extent: %w", err)
	}
	if storeLength < 8 || uint64(storeLength) > uint64(len(data))-storeOffset {
		return nil, errors.New("goheadless: invalid MVAR ItemVariationStore extent")
	}
	if storeOffset < recordsEnd || recordsEnd > uint64(len(data)) || storeOffset+uint64(storeLength) > uint64(len(data)) {
		return nil, errors.New("goheadless: overlapping or truncated MVAR structures")
	}
	store, err := parseOpenTypeItemVariationStore(data[int(storeOffset):int(storeOffset)+storeLength])
	if err != nil {
		return nil, fmt.Errorf("goheadless: invalid MVAR ItemVariationStore: %w", err)
	}
	if int(store.AxisCount) != axisCount {
		return nil, fmt.Errorf("goheadless: MVAR axis count %d does not match fvar axis count %d", store.AxisCount, axisCount)
	}
	records := make(map[string]mvarValueRecord)
	for i := 0; i < recordCount; i++ {
		start := 12 + i*recordSize
		record := data[start : start+recordSize]
		tag := string(record[:4])
		if !isKnownMVARValueTag(tag) {
			continue
		}
		value := mvarValueRecord{
			tag: tag,
			outer: binary.BigEndian.Uint16(record[4:6]),
			inner: binary.BigEndian.Uint16(record[6:8]),
		}
		if int(value.outer) >= len(store.Data) || int(value.inner) >= len(store.Data[value.outer].Deltas) {
			return nil, fmt.Errorf("goheadless: MVAR ValueRecord %q references missing delta set (%d, %d)", value.tag, value.outer, value.inner)
		}
		records[value.tag] = value
	}
	return &mvarTable{store: store, records: records}, nil
}

func (m *mvarTable) delta(tag string, coordinates []float64) (float64, error) {
	if m == nil {
		return 0, errors.New("goheadless: missing MVAR table")
	}
	record, ok := m.records[tag]
	if !ok {
		return 0, nil
	}
	if m.store == nil {
		return 0, errors.New("goheadless: missing MVAR ItemVariationStore")
	}
	return m.store.evaluateDelta(record.outer, record.inner, coordinates)
}

// GaspRange contains one grid-fitting and scan-conversion threshold.
type GaspRange struct {
	RangeMaxPPEM float64
	Behavior uint16
}

// parseGaspVariationRanges validates the gasp range array while preserving its
// behavior flags. The final 0xFFFF threshold is a fixed sentinel.
func parseGaspVariationRanges(data []byte) (uint16, []GaspRange, error) {
	if len(data) < 4 {
		return 0, nil, errors.New("goheadless: truncated gasp header")
	}
	version := binary.BigEndian.Uint16(data[:2])
	if version > 1 {
		return 0, nil, errors.New("goheadless: unsupported gasp version")
	}
	count := int(binary.BigEndian.Uint16(data[2:4]))
	if count == 0 || len(data) != 4+count*4 {
		return 0, nil, errors.New("goheadless: invalid gasp range array extent")
	}
	allowedBehavior := uint16(0x0003)
	if version == 1 {
		allowedBehavior = 0x000f
	}
	ranges := make([]GaspRange, count)
	previous := uint16(0)
	for i := 0; i < count; i++ {
		start := 4 + i*4
		maximum := binary.BigEndian.Uint16(data[start : start+2])
		behavior := binary.BigEndian.Uint16(data[start+2 : start+4])
		if (i > 0 && maximum <= previous) || behavior & ^allowedBehavior != 0 {
			return 0, nil, errors.New("goheadless: invalid gasp range ordering or behavior flags")
		}
		ranges[i] = GaspRange{RangeMaxPPEM: float64(maximum), Behavior: behavior}
		previous = maximum
	}
	if previous != 0xffff {
		return 0, nil, errors.New("goheadless: gasp final range must use 0xFFFF sentinel")
	}
	return version, ranges, nil
}

// VariableFontMetrics contains global font metrics with fractional variation
// deltas preserved in design units.
type VariableFontMetrics struct {
	UnitsPerEm uint16
	Ascent, Descent, LineGap float64
	GlyphCount uint16

	HasOS2Metrics bool
	TypoAscent, TypoDescent, TypoLineGap float64
	WinAscent, WinDescent float64
	HasOS2XHeightCapHeight bool
	XHeight, CapHeight float64
	HasOS2SubSuperscriptStrikeout bool
	SubscriptXSize, SubscriptYSize, SubscriptXOffset, SubscriptYOffset float64
	SuperscriptXSize, SuperscriptYSize, SuperscriptXOffset, SuperscriptYOffset float64
	StrikeoutSize, StrikeoutPosition float64

	HasVerticalMetrics bool
	VerticalAscent, VerticalDescent, VerticalLineGap float64
	HasHorizontalCaretMetrics bool
	HorizontalCaretSlopeRise, HorizontalCaretSlopeRun, HorizontalCaretOffset float64
	HasVerticalCaretMetrics bool
	VerticalCaretSlopeRise, VerticalCaretSlopeRun, VerticalCaretOffset float64
	HasPostUnderlineMetrics bool
	UnderlinePosition, UnderlineThickness float64
	HasGaspMetrics bool
	GaspVersion uint16
	GaspRanges []GaspRange
}

type os2VariationMetrics struct {
	typoAscent, typoDescent, typoLineGap int16
	winAscent, winDescent uint16
	xHeight, capHeight int16
	subscriptXSize, subscriptYSize, subscriptXOffset, subscriptYOffset int16
	superscriptXSize, superscriptYSize, superscriptXOffset, superscriptYOffset int16
	strikeoutSize, strikeoutPosition int16
	hasXHeightCapHeight bool
}

func parseOS2VariationMetrics(data []byte) (os2VariationMetrics, error) {
	var metrics os2VariationMetrics
	if len(data) < 78 {
		return metrics, errors.New("goheadless: truncated OS/2 metrics")
	}
	version := binary.BigEndian.Uint16(data[:2])
	if version > 5 {
		return metrics, errors.New("goheadless: unsupported OS/2 version")
	}
	minimumLength := 78
	if version == 1 {
		minimumLength = 86
	} else if version >= 2 {
		minimumLength = 96
	}
	if len(data) < minimumLength {
		return metrics, errors.New("goheadless: truncated OS/2 versioned metrics")
	}
	metrics.typoAscent = int16(binary.BigEndian.Uint16(data[68:70]))
	metrics.typoDescent = int16(binary.BigEndian.Uint16(data[70:72]))
	metrics.typoLineGap = int16(binary.BigEndian.Uint16(data[72:74]))
	metrics.winAscent = binary.BigEndian.Uint16(data[74:76])
	metrics.winDescent = binary.BigEndian.Uint16(data[76:78])
	metrics.subscriptXSize = int16(binary.BigEndian.Uint16(data[10:12]))
	metrics.subscriptYSize = int16(binary.BigEndian.Uint16(data[12:14]))
	metrics.subscriptXOffset = int16(binary.BigEndian.Uint16(data[14:16]))
	metrics.subscriptYOffset = int16(binary.BigEndian.Uint16(data[16:18]))
	metrics.superscriptXSize = int16(binary.BigEndian.Uint16(data[18:20]))
	metrics.superscriptYSize = int16(binary.BigEndian.Uint16(data[20:22]))
	metrics.superscriptXOffset = int16(binary.BigEndian.Uint16(data[22:24]))
	metrics.superscriptYOffset = int16(binary.BigEndian.Uint16(data[24:26]))
	metrics.strikeoutSize = int16(binary.BigEndian.Uint16(data[26:28]))
	metrics.strikeoutPosition = int16(binary.BigEndian.Uint16(data[28:30]))
	if version >= 2 {
		metrics.xHeight = int16(binary.BigEndian.Uint16(data[86:88]))
		metrics.capHeight = int16(binary.BigEndian.Uint16(data[88:90]))
		metrics.hasXHeightCapHeight = true
	}
	return metrics, nil
}

type hheaCaretVariationMetrics struct {
	slopeRise, slopeRun, offset int16
}

func parseHHEACaretVariationMetrics(data []byte) (hheaCaretVariationMetrics, error) {
	var metrics hheaCaretVariationMetrics
	if len(data) < 36 {
		return metrics, errors.New("goheadless: truncated hhea caret metrics")
	}
	if binary.BigEndian.Uint32(data[:4]) != 0x00010000 {
		return metrics, errors.New("goheadless: unsupported hhea version")
	}
	metrics.slopeRise = int16(binary.BigEndian.Uint16(data[18:20]))
	metrics.slopeRun = int16(binary.BigEndian.Uint16(data[20:22]))
	metrics.offset = int16(binary.BigEndian.Uint16(data[22:24]))
	return metrics, nil
}

type vheaVariationMetrics struct {
	ascent, descent, lineGap int16
	slopeRise, slopeRun, offset int16
}

func parseVHEAVariationMetrics(data []byte) (vheaVariationMetrics, error) {
	var metrics vheaVariationMetrics
	if len(data) < 36 {
		return metrics, errors.New("goheadless: truncated vhea metrics")
	}
	if binary.BigEndian.Uint32(data[:4]) != 0x00010000 {
		return metrics, errors.New("goheadless: unsupported vhea version")
	}
	metrics.ascent = int16(binary.BigEndian.Uint16(data[4:6]))
	metrics.descent = int16(binary.BigEndian.Uint16(data[6:8]))
	metrics.lineGap = int16(binary.BigEndian.Uint16(data[8:10]))
	metrics.slopeRise = int16(binary.BigEndian.Uint16(data[18:20]))
	metrics.slopeRun = int16(binary.BigEndian.Uint16(data[20:22]))
	metrics.offset = int16(binary.BigEndian.Uint16(data[22:24]))
	return metrics, nil
}

type postVariationMetrics struct {
	underlinePosition, underlineThickness int16
}

func parsePostVariationMetrics(data []byte) (postVariationMetrics, error) {
	var metrics postVariationMetrics
	if len(data) < 32 {
		return metrics, errors.New("goheadless: truncated post table")
	}
	version := binary.BigEndian.Uint32(data[:4])
	if version != 0x00010000 && version != 0x00020000 && version != 0x00025000 && version != 0x00030000 {
		return metrics, errors.New("goheadless: unsupported post version")
	}
	metrics.underlinePosition = int16(binary.BigEndian.Uint16(data[8:10]))
	metrics.underlineThickness = int16(binary.BigEndian.Uint16(data[10:12]))
	return metrics, nil
}

// FontMetricsWithVariations returns global font metrics adjusted by MVAR.
// Metrics remains the unchanged static-font API.
func (f *FontContainer) FontMetricsWithVariations(overrides map[string]float64) (VariableFontMetrics, error) {
	static, err := f.Metrics()
	if err != nil {
		return VariableFontMetrics{}, err
	}
	result := VariableFontMetrics{
		UnitsPerEm: static.UnitsPerEm,
		Ascent: float64(static.Ascent),
		Descent: float64(static.Descent),
		LineGap: float64(static.LineGap),
		GlyphCount: static.GlyphCount,
	}
	var os2 os2VariationMetrics
	if data, ok := f.Table("hhea"); ok {
		hhea, hheaErr := parseHHEACaretVariationMetrics(data)
		if hheaErr != nil {
			return VariableFontMetrics{}, hheaErr
		}
		result.HasHorizontalCaretMetrics = true
		result.HorizontalCaretSlopeRise = float64(hhea.slopeRise)
		result.HorizontalCaretSlopeRun = float64(hhea.slopeRun)
		result.HorizontalCaretOffset = float64(hhea.offset)
	}
	if data, ok := f.Table("vhea"); ok {
		vhea, vheaErr := parseVHEAVariationMetrics(data)
		if vheaErr != nil {
			return VariableFontMetrics{}, vheaErr
		}
		result.HasVerticalMetrics = true
		result.VerticalAscent = float64(vhea.ascent)
		result.VerticalDescent = float64(vhea.descent)
		result.VerticalLineGap = float64(vhea.lineGap)
		result.HasVerticalCaretMetrics = true
		result.VerticalCaretSlopeRise = float64(vhea.slopeRise)
		result.VerticalCaretSlopeRun = float64(vhea.slopeRun)
		result.VerticalCaretOffset = float64(vhea.offset)
	}
	if data, ok := f.Table("post"); ok {
		post, postErr := parsePostVariationMetrics(data)
		if postErr != nil {
			return VariableFontMetrics{}, postErr
		}
		result.HasPostUnderlineMetrics = true
		result.UnderlinePosition = float64(post.underlinePosition)
		result.UnderlineThickness = float64(post.underlineThickness)
	}
	if data, ok := f.Table("gasp"); ok {
		version, ranges, gaspErr := parseGaspVariationRanges(data)
		if gaspErr != nil {
			return VariableFontMetrics{}, gaspErr
		}
		result.HasGaspMetrics = true
		result.GaspVersion = version
		result.GaspRanges = ranges
	}
	if data, ok := f.Table("OS/2"); ok {
		os2, err = parseOS2VariationMetrics(data)
		if err != nil {
			return VariableFontMetrics{}, err
		}
		result.HasOS2Metrics = true
		result.TypoAscent = float64(os2.typoAscent)
		result.TypoDescent = float64(os2.typoDescent)
		result.TypoLineGap = float64(os2.typoLineGap)
		result.WinAscent = float64(os2.winAscent)
		result.WinDescent = float64(os2.winDescent)
		result.HasOS2SubSuperscriptStrikeout = true
		result.SubscriptXSize = float64(os2.subscriptXSize)
		result.SubscriptYSize = float64(os2.subscriptYSize)
		result.SubscriptXOffset = float64(os2.subscriptXOffset)
		result.SubscriptYOffset = float64(os2.subscriptYOffset)
		result.SuperscriptXSize = float64(os2.superscriptXSize)
		result.SuperscriptYSize = float64(os2.superscriptYSize)
		result.SuperscriptXOffset = float64(os2.superscriptXOffset)
		result.SuperscriptYOffset = float64(os2.superscriptYOffset)
		result.StrikeoutSize = float64(os2.strikeoutSize)
		result.StrikeoutPosition = float64(os2.strikeoutPosition)
		result.HasOS2XHeightCapHeight = os2.hasXHeightCapHeight
		if os2.hasXHeightCapHeight {
			result.XHeight = float64(os2.xHeight)
			result.CapHeight = float64(os2.capHeight)
		}
	}
	data, ok := f.Table("MVAR")
	if !ok {
		return result, nil
	}
	axes, err := f.VariationAxes()
	if err != nil {
		return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR requires valid fvar axes: %w", err)
	}
	coordinates, err := f.normalizedVariationCoordinatesInAxisOrder(overrides)
	if err != nil {
		return VariableFontMetrics{}, err
	}
	parsed, err := parseMVARTable(data, len(axes))
	if err != nil {
		return VariableFontMetrics{}, err
	}
	for index := 0; index < 10; index++ {
		tag := fmt.Sprintf("gsp%d", index)
		if _, exists := parsed.records[tag]; !exists {
			continue
		}
		if !result.HasGaspMetrics {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR %s requires a gasp table", tag)
		}
		if index >= len(result.GaspRanges)-1 {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR %s targets absent or final gasp range", tag)
		}
	}
	for index := 0; index < 10 && result.HasGaspMetrics && index < len(result.GaspRanges)-1; index++ {
		tag := fmt.Sprintf("gsp%d", index)
		if _, exists := parsed.records[tag]; !exists {
			continue
		}
		delta, deltaErr := parsed.delta(tag, coordinates)
		if deltaErr != nil {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR %s delta: %w", tag, deltaErr)
		}
		adjusted := result.GaspRanges[index].RangeMaxPPEM + delta
		if math.IsNaN(adjusted) || math.IsInf(adjusted, 0) || adjusted < 0 || adjusted >= 65535 {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: invalid MVAR-adjusted %s range", tag)
		}
		result.GaspRanges[index].RangeMaxPPEM = adjusted
	}
	for index := 1; index < len(result.GaspRanges); index++ {
		if result.GaspRanges[index-1].RangeMaxPPEM >= result.GaspRanges[index].RangeMaxPPEM {
			return VariableFontMetrics{}, errors.New("goheadless: MVAR-adjusted gasp ranges are not strictly increasing")
		}
	}
	// Keep the MVAR tag semantics explicit: hcrs is caretSlopeRise and
	// hcrn is caretSlopeRun (the final letter is not a field abbreviation).
	for _, item := range []struct {
			tag string
			target *float64
		}{
		{tag: "hcrs", target: &result.HorizontalCaretSlopeRise},
		{tag: "hcrn", target: &result.HorizontalCaretSlopeRun},
		{tag: "hcof", target: &result.HorizontalCaretOffset},
	} {
		if !result.HasHorizontalCaretMetrics {
			break
		}
		delta, deltaErr := parsed.delta(item.tag, coordinates)
		if deltaErr != nil {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR %s delta: %w", item.tag, deltaErr)
		}
		*item.target += delta
		if math.IsNaN(*item.target) || math.IsInf(*item.target, 0) || *item.target < -32768 || *item.target > 32767 {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: invalid MVAR-adjusted %s metric", item.tag)
		}
	}
	for _, item := range []struct {
		tag string
		target *float64
	}{
		{tag: "vasc", target: &result.VerticalAscent},
		{tag: "vdsc", target: &result.VerticalDescent},
		{tag: "vlgp", target: &result.VerticalLineGap},
	} {
		if !result.HasVerticalMetrics {
			break
		}
		delta, deltaErr := parsed.delta(item.tag, coordinates)
		if deltaErr != nil {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR %s delta: %w", item.tag, deltaErr)
		}
		*item.target += delta
		if math.IsNaN(*item.target) || math.IsInf(*item.target, 0) || *item.target < -32768 || *item.target > 32767 {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: invalid MVAR-adjusted %s metric", item.tag)
		}
	}
	// The vertical ValueTags follow the same suffix convention as hhea:
	// vcrs is caretSlopeRise and vcrn is caretSlopeRun.
	for _, item := range []struct {
			tag string
			target *float64
		}{
		{tag: "vcrs", target: &result.VerticalCaretSlopeRise},
		{tag: "vcrn", target: &result.VerticalCaretSlopeRun},
		{tag: "vcof", target: &result.VerticalCaretOffset},
	} {
		if !result.HasVerticalCaretMetrics {
			break
		}
		delta, deltaErr := parsed.delta(item.tag, coordinates)
		if deltaErr != nil {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR %s delta: %w", item.tag, deltaErr)
		}
		*item.target += delta
		if math.IsNaN(*item.target) || math.IsInf(*item.target, 0) || *item.target < -32768 || *item.target > 32767 {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: invalid MVAR-adjusted %s metric", item.tag)
		}
	}
	for _, item := range []struct {
		tag string
		target *float64
		min, max float64
	}{
		{tag: "hasc", target: &result.TypoAscent, min: -32768, max: 32767},
		{tag: "hdsc", target: &result.TypoDescent, min: -32768, max: 32767},
		{tag: "hlgp", target: &result.TypoLineGap, min: -32768, max: 32767},
		{tag: "hcla", target: &result.WinAscent, min: 0, max: 65535},
		{tag: "hcld", target: &result.WinDescent, min: 0, max: 65535},
	} {
		if !result.HasOS2Metrics {
			break
		}
		delta, deltaErr := parsed.delta(item.tag, coordinates)
		if deltaErr != nil {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR %s delta: %w", item.tag, deltaErr)
		}
		*item.target += delta
		if math.IsNaN(*item.target) || math.IsInf(*item.target, 0) || *item.target < item.min || *item.target > item.max {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: invalid MVAR-adjusted %s metric", item.tag)
		}
	}
	if result.HasPostUnderlineMetrics {
		for _, item := range []struct {
			tag string
			target *float64
		}{
			{tag: "undo", target: &result.UnderlinePosition},
			{tag: "unds", target: &result.UnderlineThickness},
		} {
			delta, deltaErr := parsed.delta(item.tag, coordinates)
			if deltaErr != nil {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR %s delta: %w", item.tag, deltaErr)
		}
			*item.target += delta
			if math.IsNaN(*item.target) || math.IsInf(*item.target, 0) || *item.target < -32768 || *item.target > 32767 {
			return VariableFontMetrics{}, fmt.Errorf("goheadless: invalid MVAR-adjusted %s metric", item.tag)
		}
		}
	}
	if result.HasOS2SubSuperscriptStrikeout {
		for _, item := range []struct {
			tag string
			target *float64
		}{
			{tag: "sbxs", target: &result.SubscriptXSize},
			{tag: "sbys", target: &result.SubscriptYSize},
			{tag: "sbxo", target: &result.SubscriptXOffset},
			{tag: "sbyo", target: &result.SubscriptYOffset},
			{tag: "spxs", target: &result.SuperscriptXSize},
			{tag: "spys", target: &result.SuperscriptYSize},
			{tag: "spxo", target: &result.SuperscriptXOffset},
			{tag: "spyo", target: &result.SuperscriptYOffset},
			{tag: "strs", target: &result.StrikeoutSize},
			{tag: "stro", target: &result.StrikeoutPosition},
		} {
			delta, deltaErr := parsed.delta(item.tag, coordinates)
			if deltaErr != nil {
				return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR %s delta: %w", item.tag, deltaErr)
			}
			*item.target += delta
			if math.IsNaN(*item.target) || math.IsInf(*item.target, 0) || *item.target < -32768 || *item.target > 32767 {
				return VariableFontMetrics{}, fmt.Errorf("goheadless: invalid MVAR-adjusted %s metric", item.tag)
			}
		}
	}
	if result.HasOS2XHeightCapHeight {
		for _, item := range []struct {
			tag string
			target *float64
		}{
			{tag: "xhgt", target: &result.XHeight},
			{tag: "cpht", target: &result.CapHeight},
		} {
			delta, deltaErr := parsed.delta(item.tag, coordinates)
			if deltaErr != nil {
				return VariableFontMetrics{}, fmt.Errorf("goheadless: MVAR %s delta: %w", item.tag, deltaErr)
			}
			*item.target += delta
			if math.IsNaN(*item.target) || math.IsInf(*item.target, 0) || *item.target < -32768 || *item.target > 32767 {
				return VariableFontMetrics{}, fmt.Errorf("goheadless: invalid MVAR-adjusted %s metric", item.tag)
			}
		}
	}
	return result, nil
}
