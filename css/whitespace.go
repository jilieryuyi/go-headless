package css

// TrimWhitespace removes CSS whitespace from both ends of value.
// CSS whitespace is limited to TAB, LF, FF, CR, and SPACE; Unicode
// whitespace such as NBSP is deliberately preserved.
func TrimWhitespace(value string) string {
	start, end := 0, len(value)
	for start < end && isWhitespace(value[start]) {
		start++
	}
	for end > start && isWhitespace(value[end-1]) {
		end--
	}
	return value[start:end]
}

func isWhitespace(value byte) bool {
	switch value {
	case ' ', '\t', '\n', '\r', '\f':
		return true
	default:
		return false
	}
}
