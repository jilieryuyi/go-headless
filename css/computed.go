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


// InitialValues returns the initial values for the CSS properties modeled by
// this engine. The returned map is a defensive copy.
func InitialValues() map[string]string {
	return map[string]string{
		"display": "inline", "direction": "ltr", "color": "black", "background-color": "transparent", "font-family": "serif",
		"font-size": "16px", "font-style": "normal", "font-weight": "normal", "font-stretch": "normal", "font-optical-sizing": "auto", "font-variation-settings": "normal", "font-kerning": "auto",
		"line-height": "normal", "visibility": "visible", "text-align": "start",
		"white-space": "normal", "letter-spacing": "normal", "word-spacing": "normal",
		"text-indent": "0", "text-transform": "none", "margin": "0", "padding": "0",
		"margin-top": "0", "margin-right": "0", "margin-bottom": "0", "margin-left": "0",
		"padding-top": "0", "padding-right": "0", "padding-bottom": "0", "padding-left": "0",
		"opacity": "1", "position": "static", "overflow": "visible",
		"background-origin": "padding-box", "background-clip": "border-box", "background-attachment": "scroll",
		"overflow-x": "visible", "overflow-y": "visible", "container-type": "normal",
	}
}

// IsInheritedProperty reports whether a property inherits by default in the
// supported CSS model. Custom properties inherit unless explicitly overridden.
func IsInheritedProperty(property string) bool {
	property = strings.Trim(property, " \t\n\r\f")
	if !strings.HasPrefix(property, "--") {
		property = asciiLower(property)
	}
	switch property {
	case "direction", "color", "font-family", "font-size", "font-style",
		"font-weight", "font-stretch", "font-optical-sizing",
		"font-variation-settings", "font-kerning", "line-height",
		"text-align", "text-indent", "text-transform", "visibility",
		"white-space", "letter-spacing", "word-spacing":
		return true
	default:
		return strings.HasPrefix(property, "--")
	}
}
