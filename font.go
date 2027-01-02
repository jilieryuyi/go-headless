package goheadless

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf16"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/language"
)

// FontTable describes a table in a single-face SFNT font.
type FontTable struct{ Offset, Length uint32 }

type fontTableRange struct {
	tag        string
	start, end uint32
}

// FontContainer owns a copy of a TrueType or OpenType SFNT container.
// Inspection validates the directory, not the contents of individual tables.
type FontContainer struct {
	data   []byte
	tables map[string]FontTable
}

// ParseFontContainer accepts single-face TrueType and OpenType fonts.
// Collections and compressed web fonts are not supported.
func ParseFontContainer(data []byte) (*FontContainer, error) {
	if len(data) < 12 || len(data) > 64*1024*1024 {
		return nil, errors.New("goheadless: invalid font size")
	}
	signature := string(data[:4])
	if signature != "\x00\x01\x00\x00" && signature != "OTTO" {
		return nil, errors.New("goheadless: unsupported font signature")
	}
	count := int(binary.BigEndian.Uint16(data[4:6]))
	if count == 0 || count > 4096 || count > (len(data)-12)/16 {
		return nil, errors.New("goheadless: invalid font table directory")
	}
	end := 12 + count*16
	tables := make(map[string]FontTable, count)
	ranges := make([]fontTableRange, 0, count)
	for i := 0; i < count; i++ {
		entry := data[12+i*16 : 12+(i+1)*16]
		tag := string(entry[:4])
		off := binary.BigEndian.Uint32(entry[8:12])
		size := binary.BigEndian.Uint32(entry[12:16])
		if uint64(off) < uint64(end) || uint64(off)+uint64(size) > uint64(len(data)) {
			return nil, fmt.Errorf("goheadless: font table %q out of bounds", tag)
		}
		if _, ok := tables[tag]; ok {
			return nil, fmt.Errorf("goheadless: duplicate font table %q", tag)
		}
		tables[tag] = FontTable{Offset: off, Length: size}
		if size > 0 {
			ranges = append(ranges, fontTableRange{tag: tag, start: off, end: off + size})
		}
	}
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].start == ranges[j].start {
			return ranges[i].end < ranges[j].end
		}
		return ranges[i].start < ranges[j].start
	})
	for i := 1; i < len(ranges); i++ {
		previous, current := ranges[i-1], ranges[i]
		if current.start < previous.end && (current.start != previous.start || current.end != previous.end) {
			return nil, fmt.Errorf("goheadless: font tables %q and %q overlap", previous.tag, current.tag)
		}
	}
	return &FontContainer{data: append([]byte(nil), data...), tables: tables}, nil
}

// Table returns a copy so callers cannot mutate the stored font.
func (f *FontContainer) Table(tag string) ([]byte, bool) {
	if f == nil {
		return nil, false
	}
	t, ok := f.tables[tag]
	if !ok {
		return nil, false
	}
	start := uint64(t.Offset)
	length := uint64(t.Length)
	dataLength := uint64(len(f.data))
	// Validate the range without adding offset+length, which could overflow.
	// Malformed table directories must not panic callers that inspect tables.
	if start > dataLength || length > dataLength-start {
		return nil, false
	}
	return append([]byte(nil), f.data[int(start):int(start+length)]...), true
}

// FontNames contains the typographic family and subfamily names from the
// SFNT name table. Empty fields mean the corresponding name was not supplied.
type FontNames struct {
	Family         string
	Subfamily      string
	PostScriptName string
}

// Names reads typographic family/subfamily names (name IDs 16/17), falling
// back to legacy IDs 1/2, and the PostScript name (ID 6). It validates all
// table offsets before decoding.
func fontNameLanguagePreference(platform, languageID, format uint16, languageTags []string) (int, error) {
	if format == 1 && languageID >= 0x8000 {
		languageTagIndex := int(languageID - 0x8000)
		if languageTagIndex >= len(languageTags) {
			return 0, errors.New("goheadless: name record references missing language tag")
		}
		rawLanguageTag := languageTags[languageTagIndex]
		if strings.Contains(rawLanguageTag, "_") {
			return 0, nil
		}
		tag, parseErr := language.Parse(rawLanguageTag)
		if parseErr != nil {
			// Invalid BCP 47 tags are not useful locale preferences. Keep
			// the record eligible at the neutral language rank.
			return 0, nil
		}
		base, _ := tag.Base()
		if base.String() != "en" {
			return 0, nil
		}
		// The language package handles script, extension, and private-use
		// subtags, so only an actual parsed region can receive US priority.
		_, _, region := tag.Raw()
		if region.String() == "US" {
			return 8, nil
		}
		return 4, nil
	}
	// Macintosh name records use language ID 0 for English.
	if platform == 1 && languageID == 0 {
		return 4, nil
	}
	// Windows LANGID stores the primary language in the low ten bits.
	// The same numeric values on Unicode and Macintosh records are not
	// Windows language identifiers and must not affect their preference.
	if platform == 3 && languageID&0x03ff == 0x0009 {
		if languageID == 0x0409 {
			return 8, nil
		}
		return 4, nil
	}
	return 0, nil
}

func (f *FontContainer) Names() (FontNames, error) {
	var names FontNames
	table, ok := f.Table("name")
	if !ok {
		return names, nil
	}
	if len(table) < 6 {
		return names, errors.New("goheadless: truncated name table header")
	}
	format := binary.BigEndian.Uint16(table[0:2])
	if format > 1 {
		return names, fmt.Errorf("goheadless: unsupported name table format %d", format)
	}
	count := int(binary.BigEndian.Uint16(table[2:4]))
	stringOffset := int(binary.BigEndian.Uint16(table[4:6]))
	recordsEnd := 6 + count*12
	if count > (len(table)-6)/12 || stringOffset > len(table) || stringOffset < recordsEnd {
		return names, errors.New("goheadless: invalid name table directory")
	}
	decodeUTF16 := func(raw []byte) (string, error) {
		if len(raw)%2 != 0 {
			return "", errors.New("goheadless: odd UTF-16 name string length")
		}
		units := make([]uint16, len(raw)/2)
		for j := range units {
			units[j] = binary.BigEndian.Uint16(raw[j*2 : j*2+2])
		}
		for j := 0; j < len(units); j++ {
			unit := units[j]
			switch {
			case unit >= 0xd800 && unit <= 0xdbff:
				if j+1 >= len(units) || units[j+1] < 0xdc00 || units[j+1] > 0xdfff {
					return "", errors.New("goheadless: invalid UTF-16 surrogate in name string")
				}
				j++
			case unit >= 0xdc00 && unit <= 0xdfff:
				return "", errors.New("goheadless: invalid UTF-16 surrogate in name string")
			}
		}
		return string(utf16.Decode(units)), nil
	}
	decodeLanguageTagUTF16 := func(raw []byte) (string, error) {
		if len(raw)%2 != 0 {
			return "", errors.New("goheadless: odd UTF-16 name language-tag length")
		}
		units := make([]uint16, len(raw)/2)
		for j := range units {
			units[j] = binary.BigEndian.Uint16(raw[j*2 : j*2+2])
		}
		for j := 0; j < len(units); j++ {
			unit := units[j]
			// OpenType format-1 language tags are BCP 47 identifiers, whose
			// syntax is ASCII. Reject non-ASCII code units rather than letting
			// locale parsing treat malformed input as a neutral-priority tag.
			if unit > 0x7f {
				return "", errors.New("goheadless: non-ASCII code unit in name language tag")
			}
			switch {
			case unit >= 0xd800 && unit <= 0xdbff:
				if j+1 >= len(units) || units[j+1] < 0xdc00 || units[j+1] > 0xdfff {
					return "", errors.New("goheadless: invalid UTF-16 surrogate in name language tag")
				}
				j++
			case unit >= 0xdc00 && unit <= 0xdfff:
				return "", errors.New("goheadless: invalid UTF-16 surrogate in name language tag")
			}
		}
		return string(utf16.Decode(units)), nil
	}
	var languageTags []string
	if format == 1 {
		languageCountOffset := 6 + count*12
		if languageCountOffset > len(table)-2 {
			return names, errors.New("goheadless: truncated name language-tag directory")
		}
		languageTagCount := int(binary.BigEndian.Uint16(table[languageCountOffset : languageCountOffset+2]))
		languageRecordsStart := languageCountOffset + 2
		if languageTagCount > (len(table)-languageRecordsStart)/4 ||
			languageRecordsStart+languageTagCount*4 > stringOffset {
			return names, errors.New("goheadless: invalid name language-tag directory")
		}
		languageTags = make([]string, languageTagCount)
		for i := 0; i < languageTagCount; i++ {
			record := table[languageRecordsStart+i*4 : languageRecordsStart+(i+1)*4]
			length := int(binary.BigEndian.Uint16(record[0:2]))
			offset := int(binary.BigEndian.Uint16(record[2:4]))
			start := stringOffset + offset
			if start < stringOffset || start > len(table) || length > len(table)-start {
				return names, errors.New("goheadless: name language tag out of bounds")
			}
			tag, err := decodeLanguageTagUTF16(table[start : start+length])
			if err != nil {
				return names, fmt.Errorf("goheadless: decode name language tag: %w", err)
			}
			languageTags[i] = tag
		}
	}
	// Keep family/subfamily candidates grouped by locale and platform.
	// Independent name-ID selection can combine a family from one locale
	// with a subfamily from another when the preferred ID is absent.
	type nameCandidate struct {
		rank  int
		value string
	}
	candidates := make(map[uint16]map[int]nameCandidate)
	best := map[uint16]nameCandidate{6: {rank: -1}}
	for i := 0; i < count; i++ {
		record := table[6+i*12 : 18+i*12]
		platform := binary.BigEndian.Uint16(record[0:2])
		encodingID := binary.BigEndian.Uint16(record[2:4])
		nameID := binary.BigEndian.Uint16(record[6:8])
		if nameID != 1 && nameID != 2 && nameID != 6 && nameID != 16 && nameID != 17 {
			continue
		}
		length := int(binary.BigEndian.Uint16(record[8:10]))
		offset := int(binary.BigEndian.Uint16(record[10:12]))
		start := stringOffset + offset
		if start < 0 || start > len(table) || length > len(table)-start {
			return names, errors.New("goheadless: name string out of bounds")
		}
		raw := table[start : start+length]
		var decoded string
		switch platform {
		case 0:
			// Unicode-platform name strings use UTF-16BE. Reserved encoding
			// IDs are not defined by the OpenType name-table specification.
			if encodingID > 6 {
				continue
			}
			var err error
			decoded, err = decodeUTF16(raw)
			if err != nil {
				return names, err
			}
		case 3:
			// Windows encoding IDs 2–5 are legacy East Asian code pages.
			// Decode each with its actual mapping instead of treating the
			// bytes as UTF-16 or silently dropping otherwise usable names.
			var decodedBytes []byte
			var decodeErr error
			switch encodingID {
			case 1, 10:
				decoded, decodeErr = decodeUTF16(raw)
				if decodeErr != nil {
					return names, decodeErr
				}
			case 2:
				decodedBytes, decodeErr = japanese.ShiftJIS.NewDecoder().Bytes(raw)
			case 3:
				decodedBytes, decodeErr = simplifiedchinese.GBK.NewDecoder().Bytes(raw)
			case 4:
				decodedBytes, decodeErr = traditionalchinese.Big5.NewDecoder().Bytes(raw)
			case 5:
				decodedBytes, decodeErr = korean.EUCKR.NewDecoder().Bytes(raw)
			default:
				// Windows symbol encoding (0), Johab (6), and reserved
				// values are not interpreted as UTF-16.
				continue
			}
			if decodeErr != nil {
				return names, fmt.Errorf("goheadless: decode Windows name encoding %d: %w", encodingID, decodeErr)
			}
			if encodingID >= 2 && encodingID <= 5 {
				decoded = string(decodedBytes)
			}
		case 1:
			// Macintosh platform encoding IDs identify script-specific
			// encodings. Decode the common East Asian scripts explicitly;
			// the remaining script encodings are skipped rather than
			// misinterpreted as Macintosh Roman.
			var decodedBytes []byte
			var decodeErr error
			switch encodingID {
			case 0:
				decodedBytes, decodeErr = charmap.Macintosh.NewDecoder().Bytes(raw)
			case 1:
				decodedBytes, decodeErr = japanese.ShiftJIS.NewDecoder().Bytes(raw)
			case 2:
				decodedBytes, decodeErr = traditionalchinese.Big5.NewDecoder().Bytes(raw)
			case 3:
				decodedBytes, decodeErr = korean.EUCKR.NewDecoder().Bytes(raw)
			case 6:
				decodedBytes, decodeErr = charmap.MacintoshGreek.NewDecoder().Bytes(raw)
			case 7:
				decodedBytes, decodeErr = charmap.MacintoshCyrillic.NewDecoder().Bytes(raw)
			case 25:
				decodedBytes, decodeErr = simplifiedchinese.GBK.NewDecoder().Bytes(raw)
			default:
				continue
			}
			if decodeErr != nil {
				return names, fmt.Errorf("goheadless: decode Macintosh name encoding %d: %w", encodingID, decodeErr)
			}
			decoded = string(decodedBytes)
		default:
			continue
		}
		decoded = strings.TrimSpace(decoded)
		if decoded == "" {
			continue
		}
		language := binary.BigEndian.Uint16(record[4:6])
		// Compare preference dimensions lexicographically: locale must
		// outrank platform, and platform must outrank encoding details.
		languageRank, err := fontNameLanguagePreference(platform, language, format, languageTags)
		if err != nil {
			return names, err
		}
		platformRank := 0
		if platform == 3 {
			platformRank = 3
		} else if platform == 0 {
			platformRank = 2
		} else if platform == 1 {
			platformRank = 1
		}
		encodingRank := 0
		if platform == 3 && encodingID == 1 {
			encodingRank = 2
		} else if platform == 3 && encodingID == 10 {
			encodingRank = 1
		} else if platform == 0 {
			encodingRank = 6 - int(encodingID)
		}
		rank := languageRank*100 + platformRank*10 + encodingRank
		// Ignore encoding preference for pair grouping so BMP and UCS-4
		// records from the same locale/platform remain compatible.
		pairRank := rank / 10
		if nameID == 1 || nameID == 2 || nameID == 16 || nameID == 17 {
			if candidates[nameID] == nil {
				candidates[nameID] = make(map[int]nameCandidate)
			}
			current, exists := candidates[nameID][pairRank]
			if !exists || rank > current.rank || (rank == current.rank && decoded < current.value) {
				candidates[nameID][pairRank] = nameCandidate{rank: rank, value: decoded}
			}
		} else if rank > best[nameID].rank || (rank == best[nameID].rank && (best[nameID].value == "" || decoded < best[nameID].value)) {
			best[nameID] = nameCandidate{rank: rank, value: decoded}
		}
	}
	preferredPairRank := -1
	// A family name anchors the locale/platform pair. A higher-ranked
	// subfamily-only record must not suppress a usable family from another
	// locale; once a family pair is selected, never borrow a subfamily from
	// a different pair. Legacy family ID 1 is equivalent when ID 16 is absent.
	for _, nameID := range []uint16{16, 1} {
		for pairRank := range candidates[nameID] {
			if pairRank > preferredPairRank {
				preferredPairRank = pairRank
			}
		}
	}
	// Some malformed or deliberately minimal fonts contain subfamily names
	// without any family name. Preserve the best available subfamily in that
	// case rather than dropping all name metadata.
	if preferredPairRank < 0 {
		for _, nameID := range []uint16{17, 2} {
			for pairRank := range candidates[nameID] {
				if pairRank > preferredPairRank {
					preferredPairRank = pairRank
				}
			}
		}
	}
	selectPairName := func(primaryID, legacyID uint16) string {
		if preferredPairRank >= 0 {
			if candidate, ok := candidates[primaryID][preferredPairRank]; ok {
				return candidate.value
			}
			if candidate, ok := candidates[legacyID][preferredPairRank]; ok {
				return candidate.value
			}
		}
		// Do not fall back across locale/platform groups: doing so can
		// silently pair a family with an unrelated localized subfamily.
		return ""
	}
	names.Family = selectPairName(16, 1)
	names.Subfamily = selectPairName(17, 2)
	names.PostScriptName = best[6].value
	return names, nil
}
