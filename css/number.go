package css

import (
	"strconv"
	"strings"
)

// CSSNumber parses a unitless numeric CSS value using CSS whitespace rules.
// It is exposed independently so document renderers can share CSS numeric
// handling without importing the browser package.
func CSSNumber(value string) (float64, bool) {
	number, err := strconv.ParseFloat(strings.Trim(value, " \t\n\r\f"), 64)
	return number, err == nil
}
