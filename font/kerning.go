package font

import (
	"encoding/binary"
	"errors"
)

// Kerning returns the legacy horizontal kern format-0 adjustment in design
// units. GPOS is not applied. An empty table has no adjustment.
func Kerning(kern []byte, left, right, glyphCount uint16) (int, error) {
	if left >= glyphCount || right >= glyphCount {
		return 0, errors.New("font: invalid kerning glyph")
	}
	b := kern
	if len(b) == 0 {
		return 0, nil
	}
	bad := errors.New("font: invalid kern table")
	if len(b) < 4 {
		return 0, bad
	}
	u := binary.BigEndian.Uint16
	if u(b) != 0 {
		return 0, errors.New("font: unsupported kern version")
	}
	count := int(u(b[2:]))
	pos := 4
	result := 0
	for i := 0; i < count; i++ {
		if len(b)-pos < 6 {
			return 0, bad
		}
		length := int(u(b[pos+2:]))
		coverage := u(b[pos+4:])
		if length < 6 || length > len(b)-pos {
			return 0, bad
		}
		sub := b[pos : pos+length]
		pos += length
		// Only horizontal, non-cross-stream, non-minimum format 0.
		if coverage>>8 != 0 || coverage&1 == 0 || coverage&6 != 0 {
			continue
		}
		if len(sub) < 14 {
			return 0, bad
		}
		n := int(u(sub[6:]))
		if n > (len(sub)-14)/6 || 14+6*n != len(sub) {
			return 0, bad
		}
		// Format 0 search parameters describe the pair array's binary-search layout.
		searchPower, searchSelector := 0, 0
		if n > 0 {
			searchPower = 1
			for searchPower*2 <= n {
				searchPower *= 2
				searchSelector++
			}
		}
		if int(u(sub[8:])) != 6*searchPower || int(u(sub[10:])) != searchSelector || int(u(sub[12:])) != 6*n-6*searchPower {
			return 0, bad
		}
		var previousKey uint32
		for i := 0; i < n; i++ {
			p := sub[14+6*i:]
			pairKey := binary.BigEndian.Uint32(p)
			pairLeft, pairRight := uint16(pairKey>>16), uint16(pairKey)
			if (i > 0 && pairKey <= previousKey) || pairLeft >= glyphCount || pairRight >= glyphCount {
				return 0, bad
			}
			previousKey = pairKey
		}
		key := uint32(left)<<16 | uint32(right)
		lo, hi := 0, n
		for lo < hi {
			mid := (lo + hi) / 2
			p := sub[14+6*mid:]
			k := binary.BigEndian.Uint32(p)
			if k < key {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < n {
			p := sub[14+6*lo:]
			if binary.BigEndian.Uint32(p) == key {
				v := int(int16(u(p[4:])))
				if coverage&8 != 0 {
					result = v
				} else {
					result += v
				}
			}
		}
	}
	if pos != len(b) {
		return 0, bad
	}
	return result, nil
}

