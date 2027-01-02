package css

import "strings"

// ComputedStyle contains the supported, cascaded CSS property values for an
// element. It is intentionally a small CSS subset, not a complete CSSOM.
type ComputedStyle struct {
	values map[string]string
}

// NewComputedStyle constructs a computed style from property values. The
// input map is copied so callers cannot mutate the style after construction.
func NewComputedStyle(values map[string]string) ComputedStyle {
	copied := make(map[string]string, len(values))
	for property, value := range values {
		copied[property] = value
	}
	return ComputedStyle{values: copied}
}

// Get returns a computed property value and whether it is present.
func (s ComputedStyle) Get(property string) (string, bool) {
	property = strings.Trim(property, " \t\n\r\f")
	if !strings.HasPrefix(property, "--") {
		property = asciiLower(property)
	}
	value, ok := s.values[property]
	return value, ok
}

// Properties returns a defensive copy of the computed property map.
func (s ComputedStyle) Properties() map[string]string {
	result := make(map[string]string, len(s.values))
	for key, value := range s.values {
		result[key] = value
	}
	return result
}

func asciiLower(value string) string {
	bytes := []byte(value)
	for i, ch := range bytes {
		if ch >= 'A' && ch <= 'Z' {
			bytes[i] = ch + ('a' - 'A')
		}
	}
	return string(bytes)
}
