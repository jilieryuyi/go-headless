package goheadless

import (
	"errors"
	"math/big"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	xhtml "golang.org/x/net/html"
)

// ComputedStyle contains the supported, cascaded CSS property values for an element.
// It is intentionally a small CSS subset, not a complete CSSOM implementation.
type ComputedStyle struct { values map[string]string }

// Get returns a computed property value and whether it is present.
func (s ComputedStyle) Get(property string) (string, bool) {
	property = trimCSSWhitespace(property)
	if !strings.HasPrefix(property, "--") {
		property = asciiLower(property)
	}
	value, ok := s.values[property]
	return value, ok
}

// Properties returns a defensive copy of the computed property map.
func (s ComputedStyle) Properties() map[string]string {
	result := make(map[string]string, len(s.values))
	for key, value := range s.values { result[key] = value }
	return result
}

type cssDeclaration struct { value string; important bool }
type cssSelector struct { parts []string; combinators []byte }
type cssRule struct { selectors []cssSelector; declarations map[string]cssDeclaration; order int }
type cssSpecificity struct {
	inline int
	ids int
	classes int
	types int
}

func (s cssSpecificity) compare(other cssSpecificity) int {
	if s.inline != other.inline { if s.inline < other.inline { return -1 }; return 1 }
	if s.ids != other.ids { if s.ids < other.ids { return -1 }; return 1 }
	if s.classes != other.classes { if s.classes < other.classes { return -1 }; return 1 }
	if s.types != other.types { if s.types < other.types { return -1 }; return 1 }
	return 0
}

type cssCandidate struct { value string; important bool; specificity cssSpecificity; order int }

// initialCSSValues contains initial values for the CSS properties whose
// defaults are modeled by this package. Unknown properties remain absent.
var initialCSSValues = map[string]string{
	"display": "inline", "color": "black", "font-family": "serif",
	"font-size": "16px", "font-style": "normal", "font-weight": "normal",
	"line-height": "normal", "visibility": "visible", "text-align": "start",
	"white-space": "normal", "letter-spacing": "normal", "word-spacing": "normal",
	"text-indent": "0", "text-transform": "none", "margin": "0", "padding": "0",
	"margin-top": "0", "margin-right": "0", "margin-bottom": "0", "margin-left": "0",
	"padding-top": "0", "padding-right": "0", "padding-bottom": "0", "padding-left": "0",
	"opacity": "1", "position": "static", "overflow": "visible",
	"overflow-x": "visible", "overflow-y": "visible",
}

var inheritedCSSProperties = map[string]bool{
	"color": true, "font-family": true, "font-size": true, "font-style": true,
	"font-weight": true, "line-height": true, "text-align": true, "text-indent": true,
	"text-transform": true, "visibility": true, "white-space": true,
	"letter-spacing": true, "word-spacing": true,
}

func isInheritedCSSProperty(property string) bool {
	// Custom properties inherit by default, unlike most ordinary CSS
	// properties. Their guaranteed-invalid initial value is represented by
		// absence from the computed-style map.
	return inheritedCSSProperties[property] || strings.HasPrefix(property, "--")
}

// ComputedStyle returns the computed style of the first element matching selector.
// Styles are collected from embedded style elements and the element's style attribute.
func (d *Document) ComputedStyle(selector string) (ComputedStyle, error) {
	if d == nil || d.root == nil { return ComputedStyle{}, errors.New("goheadless: document is not initialized") }
	node := findCSSMatch(d.root, trimCSSWhitespace(selector))
	if node == nil { return ComputedStyle{}, errors.New("goheadless: selector did not match an element") }
	return ComputedStyle{values: computeNodeStyle(node, collectCSSRules(d.root))}, nil
}

func findCSSMatch(root *xhtml.Node, selector string) *xhtml.Node {
	if selector == "" { return nil }
	selectors := parseSelectorList(selector)
	if len(selectors) == 0 { return nil }
	var found *xhtml.Node
	walk(root, func(node *xhtml.Node) {
		if found != nil || node.Type != xhtml.ElementNode { return }
		for _, candidate := range selectors {
			if candidate.matches(node) { found = node; return }
		}
	})
	return found
}

func collectCSSRules(root *xhtml.Node) []cssRule {
	var rules []cssRule
	walk(root, func(node *xhtml.Node) {
		if node.Type != xhtml.ElementNode || node.Data != "style" { return }
		var source strings.Builder
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == xhtml.TextNode { source.WriteString(child.Data) }
		}
		rules = append(rules, parseCSS(source.String(), len(rules))...)
	})
	return rules
}

func parseCSS(source string, baseOrder int) []cssRule {
	source = stripCSSComments(source)
	var rules []cssRule
	order := baseOrder
	for len(source) > 0 {
		open := findCSSBlockStart(source)
		if open < 0 {
			break
		}
		header := trimCSSWhitespace(source[:open])
		close := findCSSBlockEnd(source, open)
		if close < 0 {
			break
		}
		body := source[open+1 : close]
		source = source[close+1:]
		if header == "" || strings.HasPrefix(header, "@") {
			continue
		}
		selectors := parseSelectorList(header)
		declarations := parseCSSDeclarationsWithoutCommentRemoval(body)
		if len(selectors) == 0 || len(declarations) == 0 {
			continue
		}
		rules = append(rules, cssRule{selectors: selectors, declarations: declarations, order: order})
		order++
	}
	return rules
}

func findCSSBlockStart(source string) int {
	var stack []byte
	var quote byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) {
				return -1
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		switch ch {
		case '(', '[':
			stack = append(stack, ch)
		case '{':
			if len(stack) == 0 {
				return i
			}
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 {
				continue
			}
			opening := stack[len(stack)-1]
			matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
			if matches {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return -1
}

func findCSSBlockEnd(source string, open int) int {
	if open < 0 || open >= len(source) || source[open] != '{' {
		return -1
	}
	stack := []byte{'{'}
	var quote byte
	for i := open + 1; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) {
				return -1
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// An unescaped newline terminates an invalid CSS string.
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ';':
			// Keep the parser's declaration-boundary recovery behavior for
			// an unclosed function/simple block when the suffix cannot close
			// that component and clearly begins another declaration.
			recoverable := len(stack) > 1
			for _, opening := range stack[1:] {
				if opening == '{' {
					recoverable = false
					break
				}
			}
			if recoverable && looksLikeCSSDeclaration(source[i+1:]) && !hasCSSComponentCloser(source[i+1:], stack[1:]) {
				stack = stack[:1]
			}
		case ')', ']', '}':
			if len(stack) == 0 {
				continue
			}
			opening := stack[len(stack)-1]
			matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
			if !matches {
				if ch == '}' && opening != '{' && !hasCSSComponentCloser(source[i+1:], stack[1:]) {
					// No later closer can complete the malformed nested
					// component. Recover at the outer rule boundary.
					return i
				}
				continue
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return i
			}
		}
	}
	return -1
}

func stripCSSComments(source string) string {
	var result strings.Builder
	result.Grow(len(source))
	var quote byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			result.WriteByte(ch)
			if ch == '\\' {
				next := consumeCSSEscape(source, i)
				result.WriteString(source[i+1:next])
				i = next - 1
			} else if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// CSS strings cannot contain an unescaped newline. End the
				// malformed string so comments and following rules can recover.
				quote = 0
			}
			continue
		}
		if ch == '\\' {
			result.WriteByte(ch)
			next := consumeCSSEscape(source, i)
			result.WriteString(source[i+1:next])
			i = next - 1
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			result.WriteByte(ch)
			continue
		}
		if ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 { break }
			i += end + 3
			// CSS comments are removed; they do not synthesize whitespace.
			// Any surrounding whitespace already exists in source and is preserved.
			continue
		}
		result.WriteByte(ch)
	}
	return result.String()
}


func validCSSPropertyName(property string) bool {
	decoded, ok := decodeCSSIdentifier(property)
	if !ok || decoded == "" {
		return false
	}
	return validDecodedCSSPropertyName(decoded)
}

func validDecodedCSSPropertyName(property string) bool {
	if property == "" || !utf8.ValidString(property) {
		return false
	}
	if strings.HasPrefix(property, "--") {
		if len(property) == 2 { return false }
		for _, r := range property[2:] {
			if !isCSSNameChar(r) { return false }
		}
		return true
	}
	name := property
	if name[0] == '-' {
		name = name[1:]
		if name == "" { return false }
	}
	first, firstSize := utf8.DecodeRuneInString(name)
	if !isCSSNameStart(first) { return false }
	for _, r := range name[firstSize:] {
		if !isCSSNameChar(r) { return false }
	}
	return true
}

// decodeCSSIdentifier resolves CSS escapes in a property identifier. A
// hexadecimal escape consumes at most six digits and one optional whitespace
// terminator, as defined by CSS Syntax.
func decodeCSSIdentifier(source string) (string, bool) {
	var result strings.Builder
	result.Grow(len(source))
	for i := 0; i < len(source); {
		if source[i] != '\\' {
			r, size := utf8.DecodeRuneInString(source[i:])
			if r == utf8.RuneError && size == 1 { return "", false }
			result.WriteRune(r)
			i += size
			continue
		}
		i++
		if i >= len(source) { return "", false }
		if source[i] == '\n' || source[i] == '\r' || source[i] == '\f' { return "", false }
		if isCSSHexDigit(source[i]) {
			start := i
			for i < len(source) && i-start < 6 && isCSSHexDigit(source[i]) { i++ }
			value, err := strconv.ParseUint(source[start:i], 16, 32)
			if err != nil { return "", false }
			if i < len(source) && (source[i] == ' ' || source[i] == '\t' || source[i] == '\n' || source[i] == '\r' || source[i] == '\f') {
				if source[i] == '\r' && i+1 < len(source) && source[i+1] == '\n' { i += 2 } else { i++ }
			}
			r := rune(value)
			if r == 0 || r > utf8.MaxRune || r >= 0xD800 && r <= 0xDFFF { r = utf8.RuneError }
			result.WriteRune(r)
			continue
		}
		r, size := utf8.DecodeRuneInString(source[i:])
		if r == utf8.RuneError && size == 1 { return "", false }
		result.WriteRune(r)
		i += size
	}
	return result.String(), true
}

// consumeCSSEscape returns the byte offset immediately after a CSS escape.
// Hex escapes consume up to six digits and one optional whitespace terminator;
// escaped CRLF is consumed as one string-line continuation.
func consumeCSSEscape(source string, slash int) int {
	i := slash + 1
	if i >= len(source) {
		return len(source)
	}
	if isCSSHexDigit(source[i]) {
		start := i
		for i < len(source) && i-start < 6 && isCSSHexDigit(source[i]) {
			i++
		}
		if i < len(source) && isCSSWhitespace(source[i]) {
			if source[i] == '\r' && i+1 < len(source) && source[i+1] == '\n' {
				return i + 2
			}
			return i + 1
		}
		return i
	}
	if source[i] == '\r' && i+1 < len(source) && source[i+1] == '\n' {
		return i + 2
	}
	return i + 1
}

func isCSSWhitespace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f'
}

 // validCSSDeclarationValue checks structural token boundaries only; it does
 // not validate property-specific grammars or compute CSS values.
func validCSSDeclarationValue(source string) bool {
	var quote byte
	var components []byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			// A backslash at EOF cannot start a CSS escape.
			if i+1 >= len(source) {
				return false
			}
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) { return false }
			if quote == 0 && (source[i+1] == '\n' || source[i+1] == '\r' || source[i+1] == '\f') { return false }
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote { quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' { return false }
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(', '[', '{':
			components = append(components, ch)
		case ')', ']', '}':
			if len(components) == 0 { return false }
			open := components[len(components)-1]
			if ch == ')' && open != '(' || ch == ']' && open != '[' || ch == '}' && open != '{' { return false }
			components = components[:len(components)-1]
		}
	}
	return quote == 0 && len(components) == 0
}


func isCSSHexDigit(ch byte) bool {
	return ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f' || ch >= 'A' && ch <= 'F'
}

func isCSSNameStart(r rune) bool {
	return r == '_' || r >= 0x80 || unicode.IsLetter(r)
}

func isCSSNameChar(r rune) bool {
	return isCSSNameStart(r) || r == '-' || unicode.IsDigit(r)
}

func parseCSSDeclarations(source string) map[string]cssDeclaration {
	return parseCSSDeclarationsWithoutCommentRemoval(stripCSSComments(source))
}

// parseCSSDeclarationsWithoutCommentRemoval parses a declaration block whose
// containing stylesheet has already had comments removed. Avoiding a second
// pass is important because removing a comment can join adjacent delimiters
// (for example, a slash before a comment and a star after it).
func parseCSSDeclarationsWithoutCommentRemoval(source string) map[string]cssDeclaration {
	result := make(map[string]cssDeclaration)
	for _, item := range splitCSS(source, ';') {
		colon := findCSSDeclarationColon(item)
		if colon < 1 { continue }
		rawProperty := trimCSSWhitespace(item[:colon])
		property, decoded := decodeCSSIdentifier(rawProperty)
		if !strings.HasPrefix(property, "--") {
			property = asciiLower(property)
		}
		value := trimCSSWhitespace(item[colon+1:])
		if !decoded || !validDecodedCSSPropertyName(property) || value == "" { continue }
		important := false
		if index := findCSSImportantSuffix(value); index >= 0 {
			value, important = trimCSSWhitespace(value[:index]), true
		}
		if value != "" && !isUnsupportedCSSWideKeyword(value) &&
			validCSSDeclarationValue(value) && validCSSPropertyValue(property, value) {
			decl := cssDeclaration{value: value, important: important}
			for expanded, expandedValue := range expandCSSDeclaration(property, value) {
				setCSSDeclaration(result, expanded, cssDeclaration{value: expandedValue, important: important})
			}
			setCSSDeclaration(result, property, decl)
		}
	}
	return result
}

// validCSSPropertyValue validates the supported value grammar for properties
// whose invalid declarations must be discarded before shorthand expansion.
// findCSSImportantSuffix recognizes a trailing ! important annotation,
// allowing CSS whitespace (including whitespace introduced by comments).
func findCSSImportantSuffix(value string) int {
	var quote byte
	stack := make([]byte, 0, 4)
	candidate := -1
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if quote != 0 {
			if ch == '\\' { i = consumeCSSEscape(value, i) - 1 } else if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' { i = consumeCSSEscape(value, i) - 1; continue }
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) > 0 {
				opening := stack[len(stack)-1]
				matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
				if matches { stack = stack[:len(stack)-1] }
			}
		case '!':
			if len(stack) == 0 { candidate = i }
		}
	}
	if candidate >= 0 && asciiLower(trimCSSWhitespace(value[candidate+1:])) == "important" {
		return candidate
	}
	return -1
}

// setCSSDeclaration preserves the importance ordering while parsing a
// declaration block: a later normal declaration cannot replace !important.
func setCSSDeclaration(declarations map[string]cssDeclaration, property string, next cssDeclaration) {
	current, exists := declarations[property]
	if exists && current.important && !next.important { return }
	declarations[property] = next
}

// isUnsupportedCSSWideKeyword identifies valid CSS-wide keywords whose
// cascade-origin/layer rollback semantics are not represented by this parser.
// Skipping the declaration is safer than exposing the keyword as a computed
// property value or pretending that revert and revert-layer are equivalent.
func isUnsupportedCSSWideKeyword(value string) bool {
	switch {
	case asciiLower(value) == "revert",
		asciiLower(value) == "revert-layer":
		return true
	default:
		return false
	}
}

func validCSSPropertyValue(property, value string) bool {
	if property != "overflow" && property != "overflow-x" && property != "overflow-y" {
		return true
	}
	parts := splitCSSWhitespace(value)
	if len(parts) == 0 {
		return false
	}
	if property == "overflow" {
		if len(parts) > 2 {
			return false
		}
	} else if len(parts) != 1 {
		return false
	}
	for _, part := range parts {
		switch asciiLower(part) {
		case "visible", "hidden", "clip", "scroll", "auto", "inherit", "initial", "unset":
		default:
			return false
		}
	}
	if len(parts) == 2 {
		for _, part := range parts {
			switch asciiLower(part) {
			case "inherit", "initial", "unset":
				return false
			}
		}
	}
	return true
}

// findCSSDeclarationColon finds the declaration separator, ignoring colons in
// strings, comments, and nested component values.
func findCSSDeclarationColon(source string) int {
	var quote byte
	stack := make([]byte, 0, 4)
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			if ch == '\\' { i = consumeCSSEscape(source, i) - 1 } else if ch == quote { quote = 0 }
			continue
		}
		if ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 { return -1 }
			i += end + 3
			continue
		}
		if ch == '\\' { i = consumeCSSEscape(source, i) - 1; continue }
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 {
				return -1
			}
			opening := stack[len(stack)-1]
			matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
			if !matches {
				// A crossed closer makes the prefix malformed. Do not let a
				// later colon masquerade as a declaration separator.
				return -1
			}
			stack = stack[:len(stack)-1]
		case ':':
			if len(stack) == 0 { return i }
		}
	}
	return -1
}

func splitCSS(source string, delimiter byte) []string {
	var parts []string
	start := 0
	stack := make([]byte, 0, 4)
	var quote byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			if ch == '\\' { i = consumeCSSEscape(source, i) - 1 } else if ch == quote { quote = 0
			} else if (ch == '\n' || ch == '\r' || ch == '\f') && delimiter == ';' {
				// CSS strings cannot contain an unescaped newline. Treat it as a
				// recovery boundary so following declarations can still be parsed.
				parts = append(parts, trimCSSWhitespace(source[start:i]))
				start = i + 1
				quote = 0
				stack = stack[:0]
			}
			continue
		}
		if ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 { break }
			i += end + 3
			continue
		}
		if ch == '\\' { i = consumeCSSEscape(source, i) - 1; continue }
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) > 0 {
				opening := stack[len(stack)-1]
				matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
				if matches { stack = stack[:len(stack)-1] }
			}
		default:
			if ch == delimiter && len(stack) == 0 {
				parts = append(parts, trimCSSWhitespace(source[start:i]))
				start = i + 1
			} else if ch == ';' && delimiter == ';' && len(stack) > 0 && !hasCSSBlockComponent(stack) && looksLikeCSSDeclaration(source[i+1:]) && !hasCSSComponentCloser(source[i+1:], stack) {
				// An unclosed component value is malformed. If the text after a
				// semicolon starts a declaration, treat it as a recovery boundary.
				parts = append(parts, trimCSSWhitespace(source[start:i]))
				start = i + 1
				stack = stack[:0]
			}
		}
	}
	return append(parts, trimCSSWhitespace(source[start:]))
}

// hasCSSBlockComponent reports whether recovery is currently inside a curly simple block.
// Semicolons inside such blocks are component-value content, not declaration boundaries.
func hasCSSBlockComponent(stack []byte) bool {
	for _, opening := range stack {
		if opening == '{' {
			return true
		}
	}
	return false
}

func hasCSSComponentCloser(source string, initialStack []byte) bool {
	stack := append([]byte(nil), initialStack...)
	var quote byte
	baseDepth := len(stack)
	boundarySensitive := true
	for _, opening := range stack {
		if opening == '{' {
			boundarySensitive = false
			break
		}
	}
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			if ch == '\\' { i = consumeCSSEscape(source, i) - 1 } else if ch == quote { quote = 0 } else if ch == '\n' || ch == '\r' || ch == '\f' { quote = 0 }
			continue
		}
		// Do not borrow a closer from a later declaration or rule.
		if boundarySensitive && len(stack) == baseDepth && (ch == ';' || ch == '{' || ch == '}') {
			return false
		}
		if ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 { return false }
			i += end + 3
			continue
		}
		if ch == '\\' { i = consumeCSSEscape(source, i) - 1; continue }
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) > 0 {
				opening := stack[len(stack)-1]
				matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
				if matches { stack = stack[:len(stack)-1] }
			}
		}
		if len(stack) == 0 { return true }
	}
	return false
}

func looksLikeCSSDeclaration(source string) bool {
	// Recovery lookahead starts immediately after a declaration semicolon.
	// CSS comments are removed without adding whitespace, including comments
	// embedded in property names (for example, "back/**/ground").
	var property strings.Builder
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 {
				return false
			}
			i += end + 3
			continue
		}
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) {
				return false
			}
			property.WriteString(source[i:next])
			i = next - 1
			continue
		}
		switch ch {
		case '{', '}', ';':
			return false
		case ':':
			return validCSSPropertyName(trimCSSWhitespace(property.String()))
		default:
			property.WriteByte(ch)
		}
	}
	return false
}

func parseSelectorList(source string) []cssSelector {
	var selectors []cssSelector
	for _, raw := range splitCSS(source, ',') {
		tokens, ok := tokenizeCSSSelector(trimCSSWhitespace(raw))
		if !ok || len(tokens) == 0 { continue }
		selector := cssSelector{}
		var pending byte
		valid := true
		for _, token := range tokens {
			if len(token) == 1 && strings.ContainsRune(">+~", rune(token[0])) {
				if len(selector.parts) == 0 || pending != 0 { valid = false; break }
				pending = token[0]
				continue
			}
			part, ok := normalizeCSSCompound(token)
			if !ok { valid = false; break }
			if len(selector.parts) > 0 {
				if pending == 0 { pending = ' ' }
				selector.combinators = append(selector.combinators, pending)
			}
			selector.parts = append(selector.parts, part)
			pending = 0
		}
		if valid && len(selector.parts) > 0 && pending == 0 { selectors = append(selectors, selector) }
	}
	return selectors
}

// parseCSSUnforgivingSelectorList rejects the entire list when any branch
// is empty or invalid. Functional pseudo-classes such as :not() use this
// stricter behavior, unlike the forgiving :is() and :where() lists.
func parseCSSUnforgivingSelectorList(source string) ([]cssSelector, bool) {
	branches := splitCSS(source, ',')
	if len(branches) == 0 { return nil, false }
	selectors := make([]cssSelector, 0, len(branches))
	for _, branch := range branches {
		branch = trimCSSWhitespace(branch)
		if branch == "" { return nil, false }
		parsed := parseSelectorList(branch)
		if len(parsed) != 1 { return nil, false }
		selectors = append(selectors, parsed[0])
	}
	return selectors, len(selectors) > 0
}

func serializeCSSSelectorList(selectors []cssSelector) string {
	branches := make([]string, 0, len(selectors))
	for _, selector := range selectors {
		var branch strings.Builder
		for i, part := range selector.parts {
			if i > 0 {
				combinator := selector.combinators[i-1]
				branch.WriteByte(' ')
				if combinator != ' ' { branch.WriteByte(combinator); branch.WriteByte(' ') }
			}
			branch.WriteString(part)
		}
		branches = append(branches, branch.String())
	}
	return strings.Join(branches, ", ")
}

// tokenizeCSSSelector separates unescaped combinators and whitespace while
// keeping complete CSS escapes inside the current compound selector.
func tokenizeCSSSelector(source string) ([]string, bool) {
	var tokens []string
	var current strings.Builder
	var quote byte
	stack := make([]byte, 0, 4)
	flush := func() {
		if current.Len() > 0 {
			tokens = append(tokens, current.String())
			current.Reset()
		}
	}
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) { return nil, false }
			current.WriteString(source[i:next])
			i = next - 1
			continue
		}
		if quote != 0 {
			current.WriteByte(ch)
			if ch == quote { quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' { return nil, false }
			continue
		}
		if ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 { break }
			i += end + 3
			continue
		}
		if len(stack) > 0 && stack[len(stack)-1] == '[' && (ch == '"' || ch == '\'') {
			quote = ch
			current.WriteByte(ch)
			continue
		}
		switch ch {
		case '[', '(':
			stack = append(stack, ch)
			current.WriteByte(ch)
		case ']', ')':
			if len(stack) == 0 { return nil, false }
			opening := stack[len(stack)-1]
			if ch == ']' && opening != '[' || ch == ')' && opening != '(' { return nil, false }
			stack = stack[:len(stack)-1]
			current.WriteByte(ch)
		default:
			if len(stack) == 0 && isCSSWhitespace(ch) {
				flush()
				continue
			}
			if len(stack) == 0 && (ch == '>' || ch == '+' || ch == '~') {
				flush()
				tokens = append(tokens, string(ch))
				continue
			}
			current.WriteByte(ch)
		}
	}
	if quote != 0 || len(stack) != 0 { return nil, false }
	flush()
	return tokens, true
}

func findCSSFunctionEnd(source string, open int) int {
	if open < 0 || open >= len(source) || source[open] != '(' { return -1 }
	// A typed stack enforces CSS simple-block nesting order. Independent
	// counters can accidentally accept crossed delimiters such as ([)].
	stack := []byte{'('}
	var quote byte
	for i := open + 1; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 { return -1 }
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// An unescaped newline ends a CSS bad-string token. Do not
				// let a later quote hide the function's closing delimiter.
				return -1
			}
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 { continue }
			opening := stack[len(stack)-1]
			matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
			// A closing token that does not match the innermost block is an
			// ordinary component value; it must not close another block.
			if !matches { continue }
			stack = stack[:len(stack)-1]
			if len(stack) == 0 { return i }
		}
	}
	return -1
}

// containsCSSHasPseudo reports whether source contains a nested :has() pseudo-class.
 // It skips escaped characters, quoted strings, and attribute-selector contents.
 func containsCSSHasPseudo(source string) bool {
	var quote byte
	stack := make([]byte, 0, 4)
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) { return false }
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 { return false }
			i += end + 3
			continue
		}
		insideAttribute := false
		for _, opening := range stack {
			if opening == '[' { insideAttribute = true; break }
		}
		if insideAttribute && (ch == '"' || ch == '\'') {
			quote = ch
			continue
		}
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 { continue }
			opening := stack[len(stack)-1]
			matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
			if matches { stack = stack[:len(stack)-1] }
		}
		if insideAttribute || ch != ':' { continue }
		start := i + 1
		end := start
		for end < len(source) && (source[end] >= 'a' && source[end] <= 'z' || source[end] >= 'A' && source[end] <= 'Z' || source[end] == '-') { end++ }
		if asciiLower(source[start:end]) == "has" && end < len(source) && source[end] == '(' { return true }
	}
	return false
}

func normalizeCSSCompound(source string) (string, bool) {
 if source == "*" { return source, true }
 if strings.HasPrefix(source, "*") { source = source[1:]; if source == "" { return "*", true }; if source[0] != '#' && source[0] != '.' && source[0] != '[' && source[0] != ':' { return "", false } }
 var result strings.Builder
 for i := 0; i < len(source); {
  if source[i] == '[' {
   end := findCSSAttributeSelectorEnd(source, i); if end < 0 { return "", false }
   normalized, ok := normalizeCSSAttributeSelector(source[i+1:end]); if !ok { return "", false }
   result.WriteByte('['); result.WriteString(normalized); result.WriteByte(']'); i = end+1; continue
  }
  if source[i] == ':' {
   i++
   start := i
   for i < len(source) {
    if source[i] == '\\' {
     next := consumeCSSEscape(source, i)
     if next <= i+1 || next > len(source) { return "", false }
     i = next
     continue
    }
    r, size := utf8.DecodeRuneInString(source[i:])
    if r == utf8.RuneError && size == 1 { return "", false }
    if !isCSSNameChar(r) && r != '-' { break }
    i += size
   }
   rawName := source[start:i]
   decodedName, validName := decodeCSSIdentifier(rawName)
   if !validName || !validCSSSelectorName(rawName) { return "", false }
   name := asciiLower(decodedName)
   switch name {
   case "root", "empty", "first-child", "last-child", "only-child", "first-of-type", "last-of-type", "only-of-type":
    result.WriteByte(':'); result.WriteString(name)
   case "nth-child", "nth-last-child", "nth-of-type", "nth-last-of-type":
    if i >= len(source) || source[i] != '(' { return "", false }
    end := findCSSFunctionEnd(source, i)
    if end < 0 { return "", false }
    formula, validFormula := normalizeCSSNthArgument(source[i+1:end])
    if !validFormula || (name != "nth-child" && name != "nth-last-child" && strings.Contains(formula, " of ")) { return "", false }
    result.WriteByte(':'); result.WriteString(name); result.WriteByte('('); result.WriteString(formula); result.WriteByte(')')
    i = end + 1
   case "not":
    if i >= len(source) || source[i] != '(' { return "", false }
    end := findCSSFunctionEnd(source, i)
    if end < 0 { return "", false }
    argument := source[i+1:end]
    selectors, valid := parseCSSUnforgivingSelectorList(argument)
    if !valid { return "", false }
    for _, selector := range selectors {
     for _, part := range selector.parts {
      if strings.Contains(part, ":not(") { return "", false }
     }
    }
    result.WriteString(":not("); result.WriteString(serializeCSSSelectorList(selectors)); result.WriteByte(')')
    i = end + 1
   case "is", "where":
    if i >= len(source) || source[i] != '(' { return "", false }
    end := findCSSFunctionEnd(source, i)
    if end < 0 { return "", false }
    selectors := parseSelectorList(source[i+1:end])
    if len(selectors) == 0 { return "", false }
    result.WriteByte(':'); result.WriteString(name); result.WriteByte('(')
    result.WriteString(serializeCSSSelectorList(selectors)); result.WriteByte(')')
    i = end + 1
   case "has":
    if i >= len(source) || source[i] != '(' { return "", false }
    end := findCSSFunctionEnd(source, i)
    if end < 0 { return "", false }
    if containsCSSHasPseudo(source[i+1:end]) { return "", false }
    selectors, ok := parseCSSRelativeSelectorList(source[i+1:end])
    if !ok { return "", false }
    result.WriteString(":has(")
    result.WriteString(serializeCSSRelativeSelectorList(selectors))
    result.WriteByte(')')
    i = end + 1
   default: return "", false
   }
   continue
  }
  if source[i] == '#' || source[i] == '.' {
   kind := source[i]; i++; start := i
   for i < len(source) && source[i] != '#' && source[i] != '.' && source[i] != '[' && source[i] != ':' {
    if source[i] == '\\' { next := consumeCSSEscape(source, i); if next <= i+1 || next > len(source) { return "", false }; i = next } else { i++ }
   }
   raw := source[start:i]; name, ok := decodeCSSIdentifier(raw)
   if !ok || !validCSSSelectorName(raw) { return "", false }
   result.WriteByte(kind); result.WriteString(encodeCSSSelectorName(name)); continue
  }
  start := i
  for i < len(source) && source[i] != '#' && source[i] != '.' && source[i] != '[' && source[i] != ':' {
   if source[i] == '\\' { next := consumeCSSEscape(source, i); if next <= i+1 || next > len(source) { return "", false }; i = next } else { i++ }
  }
  raw := source[start:i]; name, ok := decodeCSSIdentifier(raw)
  if !ok || !validCSSSelectorName(raw) || result.Len() > 0 { return "", false }
  result.WriteString(encodeCSSSelectorName(name))
 }
 return result.String(), result.Len() > 0
}

func normalizeCSSAttributeSelector(source string) (string, bool) {
	name, operator, value, flag, ok := parseCSSAttributeSelector(source)
	if !ok { return "", false }
	decoded, ok := decodeCSSIdentifier(name)
	if !ok || !validCSSSelectorName(name) { return "", false }
	// Keep a decoded closing bracket escaped in the normalized representation;
	// otherwise findCSSAttributeSelectorEnd would mistake it for the selector
	// terminator before the attribute matcher can inspect the name.
	normalizedName := encodeCSSAttributeName(decoded)
	if operator == "" { return normalizedName, true }
	normalized := normalizedName + operator + value
	if flag != "" { normalized += " " + flag }
	return normalized, true
}

// decodeCSSString decodes the contents of a quoted CSS string. Unlike an
// identifier escape, a backslash-newline sequence is a valid string
// continuation and contributes no character to the resulting value.
func encodeCSSAttributeName(name string) string {
	var result strings.Builder
	for _, r := range name {
		// Attribute names are decoded before being serialized back into the
		// selector grammar. Re-escape every character that the attribute
		// scanner could otherwise reinterpret as a delimiter or token boundary.
		switch r {
		case ']', '=', '~', '|', '^', '$', '*', '"', '\'', '\\', ' ', '\t', '\n', '\r', '\f':
			result.WriteByte('\\')
			result.WriteString(strconv.FormatInt(int64(r), 16))
			result.WriteByte(' ')
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}

// decodeCSSString decodes the contents of a quoted CSS string.
func decodeCSSString(source string) (string, bool) {
	var result strings.Builder
	result.Grow(len(source))
	for i := 0; i < len(source); {
		if source[i] != '\\' {
			r, size := utf8.DecodeRuneInString(source[i:])
			if r == utf8.RuneError && size == 1 {
				return "", false
			}
			result.WriteRune(r)
			i += size
			continue
		}
		i++
		if i >= len(source) {
			return "", false
		}
		if source[i] == '\n' || source[i] == '\r' || source[i] == '\f' {
			if source[i] == '\r' && i+1 < len(source) && source[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
			continue
		}
		if isCSSHexDigit(source[i]) {
			start := i
			for i < len(source) && i-start < 6 && isCSSHexDigit(source[i]) {
				i++
			}
			value, err := strconv.ParseUint(source[start:i], 16, 32)
			if err != nil {
				return "", false
			}
			if i < len(source) && isCSSWhitespace(source[i]) {
				if source[i] == '\r' && i+1 < len(source) && source[i+1] == '\n' {
					i += 2
				} else {
					i++
				}
			}
			r := rune(value)
			if r == 0 || r > utf8.MaxRune || r >= 0xD800 && r <= 0xDFFF {
				r = utf8.RuneError
			}
			result.WriteRune(r)
			continue
		}
		r, size := utf8.DecodeRuneInString(source[i:])
		if r == utf8.RuneError && size == 1 {
			return "", false
		}
		result.WriteRune(r)
		i += size
	}
	return result.String(), true
}

// parseCSSAttributeSelector parses quoted attribute values and optional i/s flags.
func parseCSSAttributeSelector(source string) (name, operator, value, flag string, ok bool) {
	source = trimCSSWhitespace(source)
	if source == "" { return "", "", "", "", false }
	var quote byte
	operatorAt := -1
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) { return "", "", "", "", false }
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		if (ch == '~' || ch == '|' || ch == '^' || ch == '$' || ch == '*') && i+1 < len(source) && source[i+1] == '=' { operatorAt = i; break }
		if ch == '=' { operatorAt = i; break }
	}
	if operatorAt < 0 {
		name = trimCSSWhitespace(source)
		_, valid := decodeCSSIdentifier(name)
		return name, "", "", "", valid && validCSSSelectorName(name)
	}
	name = trimCSSWhitespace(source[:operatorAt])
	operator = source[operatorAt:operatorAt+1]
	if operator != "=" { operator += "=" }
	valuePart := trimCSSWhitespace(source[operatorAt+len(operator):])
	if valuePart == "" {
		return "", "", "", "", false
	}
	if valuePart[0] == '"' || valuePart[0] == '\'' {
		quote = valuePart[0]
		end := -1
		for i := 1; i < len(valuePart); i++ {
			if valuePart[i] == '\\' {
				next := consumeCSSEscape(valuePart, i)
				if next <= i+1 || next > len(valuePart) { return "", "", "", "", false }
				i = next - 1
				continue
			}
			if valuePart[i] == quote { end = i; break }
			if valuePart[i] == '\n' || valuePart[i] == '\r' || valuePart[i] == '\f' { return "", "", "", "", false }
		}
		if end < 0 { return "", "", "", "", false }
		value = valuePart[:end+1]
		suffix := splitCSSWhitespace(valuePart[end+1:])
		if len(suffix) > 1 { return "", "", "", "", false }
		if len(suffix) == 1 {
			flag = asciiLower(suffix[0])
			if flag != "i" && flag != "s" { return "", "", "", "", false }
		}
	} else {
		end := 0
		for end < len(valuePart) {
			if valuePart[end] == '\\' {
				next := consumeCSSEscape(valuePart, end)
				if next <= end+1 || next > len(valuePart) { return "", "", "", "", false }
				end = next
				continue
			}
			if isCSSWhitespace(valuePart[end]) { break }
			end++
		}
		if end == 0 { return "", "", "", "", false }
		value = valuePart[:end]
		if !validCSSSelectorName(value) { return "", "", "", "", false }
		suffix := splitCSSWhitespace(valuePart[end:])
		if len(suffix) > 1 { return "", "", "", "", false }
		if len(suffix) == 1 {
			flag = asciiLower(suffix[0])
			if flag != "i" && flag != "s" { return "", "", "", "", false }
		}
	}
	if _, valid := decodeCSSIdentifier(name); !valid || !validCSSSelectorName(name) { return "", "", "", "", false }
	return name, operator, value, flag, true
}
func encodeCSSSelectorName(name string) string {
	// Use private-use marker pairs that cannot be confused with the selector's
	// structural '#' and '.' delimiters. Escape the marker itself so this
	// representation remains reversible for arbitrary DOM identifier text.
	const marker, hashMarker, dotMarker, colonMarker, openBracketMarker, closeBracketMarker = '\uE000', '\uE001', '\uE002', '\uE003', '\uE004', '\uE005'
	var result strings.Builder
	for _, r := range name {
		switch r {
		case marker:
			result.WriteRune(marker)
			result.WriteRune(marker)
		case '#':
			result.WriteRune(marker)
			result.WriteRune(hashMarker)
		case '.':
			result.WriteRune(marker)
			result.WriteRune(dotMarker)
		case ':':
			result.WriteRune(marker)
			result.WriteRune(colonMarker)
		case '[':
			result.WriteRune(marker)
			result.WriteRune(openBracketMarker)
		case ']':
			result.WriteRune(marker)
			result.WriteRune(closeBracketMarker)
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}

func decodeCSSSelectorName(name string) string {
	const marker, hashMarker, dotMarker, colonMarker, openBracketMarker, closeBracketMarker = '\uE000', '\uE001', '\uE002', '\uE003', '\uE004', '\uE005'
	var result strings.Builder
	for i := 0; i < len(name); {
		r, size := utf8.DecodeRuneInString(name[i:])
		if r != marker {
			result.WriteRune(r)
			i += size
			continue
		}
		i += size
		if i >= len(name) {
			result.WriteRune(marker)
			break
		}
		next, nextSize := utf8.DecodeRuneInString(name[i:])
		switch next {
		case marker:
			result.WriteRune(marker)
		case hashMarker:
			result.WriteRune('#')
		case dotMarker:
			result.WriteRune('.')
		case colonMarker:
			result.WriteRune(':')
		case openBracketMarker:
			result.WriteRune('[')
		case closeBracketMarker:
			result.WriteRune(']')
		default:
			result.WriteRune(marker)
			result.WriteRune(next)
		}
		i += nextSize
	}
	return result.String()
}

func validCSSSelectorName(source string) bool {
	if source == "" || !utf8.ValidString(source) { return false }
	first := true
	for i := 0; i < len(source); {
		if source[i] == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) { return false }
			i = next
			first = false
			continue
		}
		r, size := utf8.DecodeRuneInString(source[i:])
		if r == utf8.RuneError && size == 1 { return false }
		if first {
			if !isCSSNameStart(r) && r != '-' { return false }
		} else if !isCSSNameChar(r) { return false }
		i += size
		first = false
	}
	return true
}

func (s cssSelector) matches(node *xhtml.Node) bool {
	if len(s.parts) == 0 || len(s.combinators) != len(s.parts)-1 {
		return false
	}

	// Keep the allocation-free right-to-left path for the common case where
	// the nearest matching ancestor/sibling satisfies the complete chain.
	current := node
	fastMatch := current != nil && current.Type == xhtml.ElementNode &&
		matchesCSSCompound(current, s.parts[len(s.parts)-1])
	if fastMatch {
		for index := len(s.parts)-2; index >= 0; index-- {
			switch s.combinators[index] {
			case '>':
				current = current.Parent
				fastMatch = current != nil && current.Type == xhtml.ElementNode &&
					matchesCSSCompound(current, s.parts[index])
			case ' ':
				current = current.Parent
				for current != nil && (current.Type != xhtml.ElementNode ||
					!matchesCSSCompound(current, s.parts[index])) {
					current = current.Parent
				}
				fastMatch = current != nil
			case '+':
				current = previousElementSibling(current)
				fastMatch = current != nil && matchesCSSCompound(current, s.parts[index])
			case '~':
				current = previousElementSibling(current)
				for current != nil && !matchesCSSCompound(current, s.parts[index]) {
					current = previousElementSibling(current)
				}
				fastMatch = current != nil
			default:
				fastMatch = false
			}
			if !fastMatch {
				break
			}
		}
	}
	if fastMatch {
		return true
	}

	// Backtracking is needed only when the nearest candidate fails a later
	// compound. Memoization bounds repeated work across candidate paths.
	type matchState struct {
		node  *xhtml.Node
		index int
	}
	memo := make(map[matchState]bool)
	visited := make(map[matchState]bool)
	var match func(*xhtml.Node, int) bool
	match = func(current *xhtml.Node, index int) bool {
		if current == nil || current.Type != xhtml.ElementNode {
			return false
		}
		state := matchState{node: current, index: index}
		if visited[state] {
			return memo[state]
		}
		visited[state] = true
		if !matchesCSSCompound(current, s.parts[index]) {
			return false
		}
		if index == 0 {
			memo[state] = true
			return true
		}

		matched := false
		switch s.combinators[index-1] {
		case '>':
			matched = match(current.Parent, index-1)
		case ' ':
			for ancestor := current.Parent; ancestor != nil; ancestor = ancestor.Parent {
				if ancestor.Type == xhtml.ElementNode && match(ancestor, index-1) {
					matched = true
					break
				}
			}
		case '+':
			matched = match(previousElementSibling(current), index-1)
		case '~':
			for sibling := previousElementSibling(current); sibling != nil; sibling = previousElementSibling(sibling) {
				if match(sibling, index-1) {
					matched = true
					break
				}
			}
		}
		memo[state] = matched
		return matched
	}
	return match(node, len(s.parts)-1)
}

func nextElementSibling(node *xhtml.Node) *xhtml.Node {
	if node == nil { return nil }
	for sibling := node.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type == xhtml.ElementNode { return sibling }
	}
	return nil
}

func previousElementSibling(node *xhtml.Node) *xhtml.Node {
	if node == nil { return nil }
	for sibling := node.PrevSibling; sibling != nil; sibling = sibling.PrevSibling {
		if sibling.Type == xhtml.ElementNode { return sibling }
	}
	return nil
}

func findCSSAttributeSelectorEnd(selector string, start int) int {
	if start < 0 || start >= len(selector) || selector[start] != '[' {
		return -1
	}
	var quote byte
	for i := start + 1; i < len(selector); i++ {
		ch := selector[i]
		if ch == '\\' {
			next := consumeCSSEscape(selector, i)
			if next <= i+1 || next > len(selector) {
				return -1
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// An unescaped newline ends a CSS bad-string token. Do not
				// let a later quote or bracket extend this selector boundary.
				return -1
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if ch == ']' {
			return i
		}
	}
	return -1
}

func equalCSSASCIIInsensitive(a, b string) bool {
 if len(a) != len(b) { return false }
 for i := 0; i < len(a); i++ {
  left, right := a[i], b[i]
  if left >= 'A' && left <= 'Z' { left += 'a' - 'A' }
  if right >= 'A' && right <= 'Z' { right += 'a' - 'A' }
  if left != right { return false }
 }
 return true
}

func matchesCSSCompound(node *xhtml.Node, selector string) bool {
 if node == nil || node.Type != xhtml.ElementNode || selector == "" { return false }
 if selector == "*" { return true }
 i := 0
 if selector[0] != '#' && selector[0] != '.' && selector[0] != '[' && selector[0] != ':' {
  start := i
  for i < len(selector) && selector[i] != '#' && selector[i] != '.' && selector[i] != '[' && selector[i] != ':' { i++ }
  if !equalCSSASCIIInsensitive(node.Data, decodeCSSSelectorName(selector[start:i])) { return false }
 }
 for i < len(selector) {
  switch selector[i] {
  case '#', '.':
   kind := selector[i]; i++; start := i
   for i < len(selector) && selector[i] != '#' && selector[i] != '.' && selector[i] != '[' && selector[i] != ':' { i++ }
   value := decodeCSSSelectorName(selector[start:i]); if value == "" { return false }
   if kind == '#' && attribute(node, "id") != value { return false }
   if kind == '.' { found := false; for _, className := range splitCSSWhitespace(attribute(node, "class")) { if className == value { found = true; break } }; if !found { return false } }
  case '[':
   end := findCSSAttributeSelectorEnd(selector, i); if end < 0 { return false }
   if !matchesCSSAttributeSelector(node, selector[i+1:end]) { return false }; i = end+1
  case ':':
   i++
   start := i
   for i < len(selector) && (selector[i] >= 'a' && selector[i] <= 'z' || selector[i] == '-') { i++ }
   name := selector[start:i]
   if name == "nth-child" || name == "nth-last-child" || name == "nth-of-type" || name == "nth-last-of-type" {
    if i >= len(selector) || selector[i] != '(' { return false }
    end := findCSSFunctionEnd(selector, i)
    if end < 0 || !matchesCSSNthPseudo(node, name, selector[i+1:end]) { return false }
    i = end + 1
   } else if name == "not" {
    if i >= len(selector) || selector[i] != '(' { return false }
    end := findCSSFunctionEnd(selector, i)
    if end < 0 { return false }
    excluded := false
    for _, candidate := range parseSelectorList(selector[i+1:end]) {
     if candidate.matches(node) { excluded = true; break }
    }
    if excluded { return false }
    i = end + 1
   } else if name == "is" || name == "where" {
    if i >= len(selector) || selector[i] != '(' { return false }
    end := findCSSFunctionEnd(selector, i)
    if end < 0 { return false }
    matched := false
    for _, candidate := range parseSelectorList(selector[i+1:end]) {
     if candidate.matches(node) { matched = true; break }
    }
    if !matched { return false }
    i = end + 1
   } else if name == "has" {
    if i >= len(selector) || selector[i] != '(' { return false }
    end := findCSSFunctionEnd(selector, i)
    if end < 0 { return false }
    candidates, ok := parseCSSRelativeSelectorList(selector[i+1:end])
    if !ok || !matchesCSSHas(node, candidates) { return false }
    i = end + 1
   } else if !matchesCSSStructuralPseudo(node, name) { return false }
  default: return false
  }
 }
 return true
}

// splitCSSNthOfArgument separates the optional top-level "of" clause.
// The keyword must be a standalone token surrounded by CSS whitespace; nested
// functions and attribute selectors are deliberately opaque to this scan.
func splitCSSNthOfArgument(source string) (formula, selectorList string, hasOf, ok bool) {
	var quote byte
	stack := make([]byte, 0, 4)
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) { return "", "", false, false }
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote { quote = 0 }
			continue
		}
		if len(stack) > 0 && stack[len(stack)-1] == '[' && (ch == '"' || ch == '\'') {
			quote = ch
			continue
		}
		switch ch {
		case '(', '[':
			stack = append(stack, ch)
		case ')', ']':
			if len(stack) == 0 { return "", "", false, false }
			opening := stack[len(stack)-1]
			if ch == ')' && opening != '(' || ch == ']' && opening != '[' { return "", "", false, false }
			stack = stack[:len(stack)-1]
		}
		if len(stack) != 0 || !isCSSWhitespace(ch) { continue }
		start := i
		for i+1 < len(source) && isCSSWhitespace(source[i+1]) { i++ }
		if i+2 >= len(source) || asciiLower(source[i+1:i+3]) != "of" { continue }
		end := i + 3
		if end >= len(source) || !isCSSWhitespace(source[end]) { continue }
		for end < len(source) && isCSSWhitespace(source[end]) { end++ }
		if end == len(source) { return "", "", true, false }
		return trimCSSWhitespace(source[:start]), trimCSSWhitespace(source[end:]), true, true
	}
	if quote != 0 || len(stack) != 0 { return "", "", false, false }
	return trimCSSWhitespace(source), "", false, true
}

func normalizeCSSNthArgument(source string) (string, bool) {
	formulaSource, selectorSource, hasOf, ok := splitCSSNthOfArgument(source)
	if !ok { return "", false }
	formula, ok := normalizeCSSNthFormula(formulaSource)
	if !ok { return "", false }
	if !hasOf { return formula, true }
	selectors, ok := parseCSSUnforgivingSelectorList(selectorSource)
	if !ok { return "", false }
	return formula + " of " + serializeCSSSelectorList(selectors), true
}

// normalizeCSSNthFormula removes CSS whitespace only where the An+B grammar permits.
func normalizeCSSNthFormula(source string) (string, bool) {
 formula := asciiLower(trimCSSWhitespace(source))
 if formula == "odd" || formula == "even" { return formula, true }
 if formula == "" { return "", false }
 if !strings.Contains(formula, "n") {
  if strings.ContainsAny(formula, " \t\r\n\f") { return "", false }
  if !validCSSNthFormula(formula) { return "", false }
  return formula, true
 }
 if strings.Count(formula, "n") != 1 { return "", false }
 parts := strings.SplitN(formula, "n", 2)
 if strings.ContainsAny(parts[0], " \t\r\n\f") { return "", false }
 suffix := trimCSSWhitespace(parts[1])
 if suffix != "" {
  sign := suffix[0]
  if sign != '+' && sign != '-' { return "", false }
  offset := trimCSSWhitespace(suffix[1:])
  if offset == "" { return "", false }
  suffix = string(sign) + offset
 }
 canonical := parts[0] + "n" + suffix
 if !validCSSNthFormula(canonical) { return "", false }
 return canonical, true
}

func validCSSNthFormula(formula string) bool {
 if formula == "odd" || formula == "even" { return true }
 if formula == "" { return false }
 if !strings.Contains(formula, "n") { _, err := strconv.Atoi(formula); return err == nil }
 if strings.Count(formula, "n") != 1 { return false }
 parts := strings.SplitN(formula, "n", 2)
 a := parts[0]
 if a != "" && a != "+" && a != "-" { if _, err := strconv.Atoi(a); err != nil { return false } }
 b := parts[1]
 if b == "+" || b == "-" { return false }
 if b != "" { if _, err := strconv.Atoi(b); err != nil { return false } }
 return true
}

func matchesCSSNthPseudo(node *xhtml.Node, name, formula string) bool {
 if node == nil || node.Type != xhtml.ElementNode || node.Parent == nil { return false }
 formulaSource, selectorSource, hasOf, ok := splitCSSNthOfArgument(formula)
 if !ok { return false }
 formula = formulaSource
 var filters []cssSelector
 if hasOf {
  if name != "nth-child" && name != "nth-last-child" { return false }
  filters, ok = parseCSSUnforgivingSelectorList(selectorSource)
  if !ok { return false }
 }
 reverse := name == "nth-last-child" || name == "nth-last-of-type"
 ofType := name == "nth-of-type" || name == "nth-last-of-type"
 index, total := 0, 0
 for sibling := node.Parent.FirstChild; sibling != nil; sibling = sibling.NextSibling {
  if sibling.Type != xhtml.ElementNode { continue }
  if ofType && !equalCSSASCIIInsensitive(sibling.Data, node.Data) { continue }
  if hasOf {
   matched := false
   for _, filter := range filters { if filter.matches(sibling) { matched = true; break } }
   if !matched { continue }
  }
  total++
  if sibling == node { index = total }
 }
 if index == 0 { return false }
 if reverse { index = total - index + 1 }
 if formula == "odd" { return index%2 == 1 }
 if formula == "even" { return index%2 == 0 }
 if !strings.Contains(formula, "n") { want, err := strconv.Atoi(formula); return err == nil && index == want }
 parts := strings.SplitN(formula, "n", 2)
 a := 1
 if parts[0] == "-" { a = -1 } else if parts[0] != "" && parts[0] != "+" { parsed, err := strconv.Atoi(parts[0]); if err != nil { return false }; a = parsed }
 b := 0
 if parts[1] != "" && parts[1] != "+" && parts[1] != "-" { parsed, err := strconv.Atoi(parts[1]); if err != nil { return false }; b = parsed } else if parts[1] == "-" { b = -1 } else if parts[1] == "+" { b = 1 }
 if a == 0 { return index == b }
 minInt := -int(^uint(0)>>1) - 1
 maxInt := int(^uint(0) >> 1)
 overflowSafeMatch := func() bool {
  var coefficient, offset, position, delta, remainder, quotient big.Int
  coefficient.SetInt64(int64(a))
  offset.SetInt64(int64(b))
  position.SetInt64(int64(index))
  delta.Sub(&position, &offset)
  remainder.Rem(&delta, &coefficient)
  if remainder.Sign() != 0 { return false }
  quotient.Quo(&delta, &coefficient)
  return quotient.Sign() >= 0
 }
 if b > 0 && index < minInt+b || b < 0 && index > maxInt+b {
  return overflowSafeMatch()
 }
 delta := index - b
 if delta == minInt && a == -1 { return overflowSafeMatch() }
 return delta%a == 0 && delta/a >= 0
}

func matchesCSSStructuralPseudo(node *xhtml.Node, name string) bool {
 if node == nil || node.Type != xhtml.ElementNode { return false }
 if name == "root" { return node.Parent != nil && node.Parent.Type == xhtml.DocumentNode }
 if name == "empty" {
  for child := node.FirstChild; child != nil; child = child.NextSibling {
   if child.Type == xhtml.ElementNode || child.Type == xhtml.TextNode && child.Data != "" { return false }
  }
  return true
 }
 if node.Parent == nil { return false }
 index, count := 0, 0
 for sibling := node.Parent.FirstChild; sibling != nil; sibling = sibling.NextSibling {
  if sibling.Type != xhtml.ElementNode { continue }
  if strings.HasSuffix(name, "-of-type") && !equalCSSASCIIInsensitive(sibling.Data, node.Data) { continue }
  count++
  if sibling == node { index = count }
 }
 if index == 0 { return false }
 switch name {
 case "first-child", "first-of-type": return index == 1
 case "last-child", "last-of-type": return index == count
 case "only-child", "only-of-type": return count == 1
 }
 return false
}

func matchesCSSAttributeSelector(node *xhtml.Node, selector string) bool {
	name, operator, rawValue, flag, ok := parseCSSAttributeSelector(selector)
	if !ok { return false }
	expected := ""
	if operator != "" {
		var decoded bool
		if len(rawValue) >= 2 && (rawValue[0] == '"' || rawValue[0] == '\'') {
			expected, decoded = decodeCSSString(rawValue[1:len(rawValue)-1])
		} else {
			expected, decoded = decodeCSSIdentifier(rawValue)
		}
		if !decoded { return false }
	}
	decodedName, validName := decodeCSSIdentifier(name)
	if !validName { return false }
	for _, attr := range node.Attr {
		if asciiLower(attr.Key) != asciiLower(decodedName) { continue }
		actual := attr.Val
		if flag == "i" { actual, expected = asciiLower(actual), asciiLower(expected) }
		switch operator {
		case "": return true
		case "=": return actual == expected
		case "~=":
			for _, token := range splitCSSWhitespace(actual) { if token == expected { return true } }
			return false
		case "|=": return actual == expected || strings.HasPrefix(actual, expected+"-")
		case "^=": return expected != "" && strings.HasPrefix(actual, expected)
		case "$=": return expected != "" && strings.HasSuffix(actual, expected)
		case "*=": return expected != "" && strings.Contains(actual, expected)
		default: return false
		}
	}
	return false
}

func asciiLower(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' { return r + ('a' - 'A') }
		return r
	}, value)
}
func selectorSpecificity(selector cssSelector) cssSpecificity {
	var score cssSpecificity
	for _, part := range selector.parts {
		score = addCSSSpecificity(score, cssCompoundSpecificity(part))
	}
	return score
}

func addCSSSpecificity(a, b cssSpecificity) cssSpecificity {
	return cssSpecificity{
		inline: a.inline + b.inline,
		ids: a.ids + b.ids,
		classes: a.classes + b.classes,
		types: a.types + b.types,
	}
}

func cssCompoundSpecificity(part string) cssSpecificity {
	var score cssSpecificity
	if part != "" && part != "*" && part[0] != '#' && part[0] != '.' && part[0] != '[' && part[0] != ':' {
		score.types++
	}
	for i := 0; i < len(part); {
		// Escaped punctuation belongs to the identifier token, not to a
		// selector component. Skip the complete CSS escape before looking
		// for ID, class, attribute, or pseudo-class delimiters.
		if part[i] == '\\' {
			next := consumeCSSEscape(part, i)
			if next <= i+1 || next > len(part) {
				return score
			}
			i = next
			continue
		}
		switch part[i] {
		case '[':
			end := findCSSAttributeSelectorEnd(part, i)
			if end < 0 { return score }
			score.classes++
			i = end + 1
		case '#':
			score.ids++
			i++
		case '.':
			score.classes++
			i++
		case ':':
			i++
			start := i
			for i < len(part) && (part[i] >= 'a' && part[i] <= 'z' || part[i] == '-') { i++ }
			name := part[start:i]
			if i < len(part) && part[i] == '(' {
				end := findCSSFunctionEnd(part, i)
				if end < 0 { return score }
				switch name {
				case "not", "is":
					score = addCSSSpecificity(score, maxCSSSelectorListSpecificity(parseSelectorList(part[i+1:end])))
				case "nth-child", "nth-last-child":
					score.classes++
					_, selectorSource, hasOf, valid := splitCSSNthOfArgument(part[i+1:end])
					if valid && hasOf {
						if selectors, valid := parseCSSUnforgivingSelectorList(selectorSource); valid {
							score = addCSSSpecificity(score, maxCSSSelectorListSpecificity(selectors))
						}
					}
				case "where":
					// :where() and all of its arguments have zero specificity.
				case "has":
					score = addCSSSpecificity(score, maxCSSSelectorListSpecificityFromRelative(part[i+1:end]))
				default:
					score.classes++
				}
				i = end + 1
			} else {
				score.classes++
			}
		default:
			i++
		}
	}
	return score
}

func maxCSSSelectorListSpecificity(selectors []cssSelector) cssSpecificity {
	var maximum cssSpecificity
	for _, selector := range selectors {
		if specificity := selectorSpecificity(selector); specificity.compare(maximum) > 0 {
			maximum = specificity
		}
	}
	return maximum
}

func parseCSSRelativeSelectorList(source string) ([]cssSelector, bool) {
	branches := splitCSS(source, ',')
	if len(branches) == 0 { return nil, false }
	selectors := make([]cssSelector, 0, len(branches))
	for _, branch := range branches {
		tokens, ok := tokenizeCSSSelector(trimCSSWhitespace(branch))
		if !ok || len(tokens) == 0 { return nil, false }
		selector := cssSelector{}
		first := tokens[0]
		if len(first) == 1 && strings.ContainsRune(">+~", rune(first[0])) {
			selector.parts = append(selector.parts, "*")
			selector.combinators = append(selector.combinators, first[0])
			tokens = tokens[1:]
		} else {
			selector.parts = append(selector.parts, "*")
			selector.combinators = append(selector.combinators, ' ')
		}
		var pending byte
		for _, token := range tokens {
			if len(token) == 1 && strings.ContainsRune(">+~", rune(token[0])) {
				if pending != 0 { return nil, false }
				pending = token[0]
				continue
			}
			part, valid := normalizeCSSCompound(token)
			if !valid { return nil, false }
			if len(selector.parts) > 1 {
				if pending == 0 { pending = ' ' }
				selector.combinators = append(selector.combinators, pending)
			}
			selector.parts = append(selector.parts, part)
			pending = 0
		}
		if pending != 0 || len(selector.parts) < 2 || len(selector.combinators) != len(selector.parts)-1 { return nil, false }
		selectors = append(selectors, selector)
	}
	return selectors, len(selectors) > 0
}

func serializeCSSRelativeSelectorList(selectors []cssSelector) string {
	branches := make([]string, 0, len(selectors))
	for _, selector := range selectors {
		var branch strings.Builder
		firstCombinator := selector.combinators[0]
		if firstCombinator != ' ' { branch.WriteByte(firstCombinator); branch.WriteByte(' ') }
		for i := 1; i < len(selector.parts); i++ {
			if i > 1 {
				combinator := selector.combinators[i-1]
				branch.WriteByte(' ')
				if combinator != ' ' { branch.WriteByte(combinator); branch.WriteByte(' ') }
			}
			branch.WriteString(selector.parts[i])
		}
		branches = append(branches, branch.String())
	}
	return strings.Join(branches, ", ")
}

func matchesCSSHas(anchor *xhtml.Node, selectors []cssSelector) bool {
	if anchor == nil || anchor.Type != xhtml.ElementNode { return false }

	// Reuse one explicit traversal stack across candidate regions. This avoids
	// allocating a fresh stack for each following-sibling subtree while still
	// keeping traversal iterative for deeply nested documents.
	stack := make([]*xhtml.Node, 0, 16)
	visitSubtree := func(root *xhtml.Node, includeRoot bool, visit func(*xhtml.Node) bool) bool {
		if root == nil { return false }
		if includeRoot && root.Type == xhtml.ElementNode && visit(root) { return true }

		// Text and comment nodes cannot contain element descendants, so skip them.
		stack = stack[:0]
		for child := root.LastChild; child != nil; child = child.PrevSibling {
			if child.Type == xhtml.ElementNode { stack = append(stack, child) }
		}
		for len(stack) > 0 {
			last := len(stack)-1
			candidate := stack[last]
			stack = stack[:last]
			if visit(candidate) { return true }
			for child := candidate.LastChild; child != nil; child = child.PrevSibling {
				if child.Type == xhtml.ElementNode { stack = append(stack, child) }
			}
		}
		return false
	}

	// Classify region availability once before walking candidates. Keep the
	// original selector slice rather than allocating filtered slices: matching
	// is invoked per anchor, so even small per-call allocations add up quickly.
	hasDescendantSelectors := false
	hasSiblingSelectors := false
	hasGeneralSibling := false
	for _, selector := range selectors {
		if len(selector.parts) < 2 || len(selector.combinators) == 0 {
			continue
		}
		switch selector.combinators[0] {
		case '+':
			hasSiblingSelectors = true
		case '~':
			hasSiblingSelectors = true
			hasGeneralSibling = true
		default:
			hasDescendantSelectors = true
		}
	}

	matchInRegion := func(candidate *xhtml.Node, siblingRegion, adjacentSiblingRegion bool) bool {
		for _, selector := range selectors {
			if len(selector.parts) < 2 || len(selector.combinators) == 0 {
				continue
			}
			leadingCombinator := selector.combinators[0]
			if siblingRegion {
				if leadingCombinator != '+' && leadingCombinator != '~' {
					continue
				}
				// A leading + branch cannot match candidates in a later sibling
				// subtree. In mixed +/~ lists, skip that guaranteed-false branch.
				if leadingCombinator == '+' && !adjacentSiblingRegion {
					continue
				}
			} else if leadingCombinator == '+' || leadingCombinator == '~' {
				continue
			}
			if matchesCSSRelativeSelector(anchor, candidate, selector) {
				return true
			}
		}
		return false
	}

	// Do not walk a candidate region when the selector list has no branch
	// capable of matching there.
	if hasDescendantSelectors {
		if visitSubtree(anchor, false, func(candidate *xhtml.Node) bool {
			return matchInRegion(candidate, false, false)
		}) { return true }
	}

	// An adjacent-sibling relative selector can only match within the
	// immediately following element sibling. Traverse later siblings only
	// when at least one branch starts with the general-sibling combinator.
	if hasSiblingSelectors {
		firstFollowingSibling := nextElementSibling(anchor)
		for sibling := firstFollowingSibling; sibling != nil; sibling = nextElementSibling(sibling) {
			adjacentSiblingRegion := sibling == firstFollowingSibling
			if visitSubtree(sibling, true, func(candidate *xhtml.Node) bool {
				return matchInRegion(candidate, true, adjacentSiblingRegion)
			}) { return true }
			if !hasGeneralSibling { break }
		}
	}
	return false
}
func matchesCSSRelativeSelector(anchor, candidate *xhtml.Node, selector cssSelector) bool {
	if anchor == nil || candidate == nil || len(selector.parts) < 2 ||
		len(selector.combinators) != len(selector.parts)-1 {
		return false
	}

	// Child and adjacent-sibling combinators have exactly one predecessor.
	// Avoid allocating a memo table for selectors that cannot backtrack.
	linear := true
	for _, combinator := range selector.combinators {
		if combinator == ' ' || combinator == '~' {
			linear = false
			break
		}
	}
	if linear {
		current := candidate
		for index := len(selector.parts)-1; index > 0; index-- {
			if current == nil || current.Type != xhtml.ElementNode ||
				!matchesCSSCompound(current, selector.parts[index]) {
				return false
			}
			switch selector.combinators[index-1] {
			case '>':
				current = current.Parent
			case '+':
				current = previousElementSibling(current)
			default:
				return false
			}
		}
		return current == anchor
	}

	type matchState struct {
		node  *xhtml.Node
		index int
	}
	// Keep the common small backtracking cases in a fixed-size inline cache.
	// Promote to a map only when the selector explores more distinct states.
	const inlineMemoCapacity = 8
	var inlineStates [inlineMemoCapacity]matchState
	var inlineValues [inlineMemoCapacity]uint8
	inlineLen := 0
	var memo map[matchState]uint8

	getMemo := func(state matchState) uint8 {
		if memo != nil {
			return memo[state]
		}
		for i := 0; i < inlineLen; i++ {
			if inlineStates[i] == state {
				return inlineValues[i]
			}
		}
		return 0
	}
	setMemo := func(state matchState, value uint8) {
		if memo != nil {
			memo[state] = value
			return
		}
		if inlineLen < inlineMemoCapacity {
			inlineStates[inlineLen] = state
			inlineValues[inlineLen] = value
			inlineLen++
			return
		}
		memo = make(map[matchState]uint8, inlineMemoCapacity*2)
		for i := 0; i < inlineLen; i++ {
			memo[inlineStates[i]] = inlineValues[i]
		}
		memo[state] = value
	}

	var match func(*xhtml.Node, int) bool
	match = func(current *xhtml.Node, index int) bool {
		state := matchState{node: current, index: index}
		if cached := getMemo(state); cached != 0 {
			return cached == 2
		}

		matched := false
		// Part zero is the synthetic anchor placeholder, not a real
		// selector compound (the relative selector begins after the anchor).
		if index == 0 {
			matched = current == anchor
		} else if current != nil && current.Type == xhtml.ElementNode &&
			matchesCSSCompound(current, selector.parts[index]) {
			switch selector.combinators[index-1] {
			case '>':
				matched = match(current.Parent, index-1)
			case ' ':
				for ancestor := current.Parent; ancestor != nil; ancestor = ancestor.Parent {
					if ancestor == anchor {
						// A relative selector cannot satisfy an earlier compound
						// with an ancestor outside its :has() anchor.
						matched = index-1 == 0
						break
					}
					if ancestor.Type == xhtml.ElementNode && match(ancestor, index-1) {
						matched = true
						break
					}
				}
			case '+':
				matched = match(previousElementSibling(current), index-1)
			case '~':
				for sibling := previousElementSibling(current); sibling != nil; sibling = previousElementSibling(sibling) {
					if match(sibling, index-1) {
						matched = true
						break
					}
				}
			}
		}
		if matched {
			setMemo(state, 2)
		} else {
			setMemo(state, 1)
		}
		return matched
	}
	return match(candidate, len(selector.parts)-1)
}

func maxCSSSelectorListSpecificityFromRelative(source string) cssSpecificity {
	selectors, ok := parseCSSRelativeSelectorList(source)
	if !ok { return cssSpecificity{} }
	var maximum cssSpecificity
	for _, selector := range selectors {
		// The synthetic anchor compound is not part of :has() argument specificity.
		if specificity := selectorSpecificity(cssSelector{
			parts: selector.parts[1:], combinators: selector.combinators[1:],
		}); specificity.compare(maximum) > 0 {
			maximum = specificity
		}
	}
	return maximum
}

func computeNodeStyle(node *xhtml.Node, rules []cssRule) map[string]string {
	return computeNodeStyleCached(node, rules, make(map[*xhtml.Node]map[string]string))
}

// computeNodeStyleCached memoizes each ancestor's computed values for one
// style query. Cached maps are treated as immutable; child nodes copy inherited
// entries into their own map before applying declarations.
func computeNodeStyleCached(node *xhtml.Node, rules []cssRule, cache map[*xhtml.Node]map[string]string) map[string]string {
	if values, ok := cache[node]; ok {
		return values
	}
	// Start with the modeled initial values so CSS-wide `inherit` can
	// inherit a parent's computed initial value even when no declaration
	// explicitly set that property on the parent.
	values := make(map[string]string, len(initialCSSValues))
	for property, initial := range initialCSSValues {
		values[property] = initial
	}
	values["display"] = defaultDisplay(node.Data)
	if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
		parent := computeNodeStyleCached(node.Parent, rules, cache)
		for property, value := range parent {
			if isInheritedCSSProperty(property) { values[property] = value }
		}
	}
	// Custom properties inherit by default. If a local declaration becomes
	// invalid at computed-value time (including a dependency cycle), its
	// effective value is the inherited value, not an absent map entry.
	inheritedCustomProperties := make(map[string]string)
	for property, value := range values {
		if strings.HasPrefix(property, "--") { inheritedCustomProperties[property] = value }
	}
	candidates := make(map[string]cssCandidate)
	for _, rule := range rules {
		for _, selector := range rule.selectors {
			if !selector.matches(node) { continue }
			specificity := selectorSpecificity(selector)
			for property, declaration := range rule.declarations {
				applyCandidate(candidates, property, cssCandidate{value: declaration.value, important: declaration.important, specificity: specificity, order: rule.order})
			}
		}
	}
	if inline := attribute(node, "style"); inline != "" {
		for property, declaration := range parseCSSDeclarations(inline) {
			applyCandidate(candidates, property, cssCandidate{value: declaration.value, important: declaration.important, specificity: cssSpecificity{inline: 1}, order: int(^uint(0)>>1)})
		}
	}
	// Resolve custom properties before ordinary declarations so var() can
	// reference values declared on the same element regardless of map order.
	for property, candidate := range candidates {
		if strings.HasPrefix(property, "--") {
			applyCSSWideValue(values, node, property, candidate.value, rules, cache)
		}
	}
	customProperties := make(map[string]string)
	for property, value := range values {
		if strings.HasPrefix(property, "--") { customProperties[property] = value }
	}
	// CSS custom-property cycles are determined from the dependency graph,
	// including references inside fallback arguments. A fallback cannot break
	// a cycle between custom-property declarations.
	for property := range findCSSCustomPropertyCycles(customProperties) {
		delete(customProperties, property)
		if inherited, ok := inheritedCustomProperties[property]; ok {
			values[property] = inherited
		} else {
			delete(values, property)
		}
	}
	for property, value := range customProperties {
		resolved, ok := resolveCSSVariables(value, customProperties, nil)
		if !ok {
			if inherited, exists := inheritedCustomProperties[property]; exists {
				values[property] = inherited
			} else {
				delete(values, property)
			}
		} else {
			values[property] = resolved
		}
	}
	customProperties = make(map[string]string)
	for property, value := range values {
		if strings.HasPrefix(property, "--") { customProperties[property] = value }
	}
	for property, candidate := range candidates {
		if strings.HasPrefix(property, "--") { continue }
		value := candidate.value
		// CSS-wide keywords are recognized on the authored declaration, before
		// var() substitution. A keyword produced by substitution is ordinary
		// component-value data and makes the declaration invalid at computed-value
		// time; it must not acquire inherit/initial/unset semantics retroactively.
		if asciiLower(value) == "inherit" ||
			asciiLower(value) == "initial" ||
			asciiLower(value) == "unset" {
			applyCSSWideValue(values, node, property, value, rules, cache)
			continue
		}
		resolved, ok := resolveCSSVariables(value, customProperties, nil)
		if !ok { continue } // Invalid at computed-value time; retain modeled initial/inherited value.
		if asciiLower(resolved) == "inherit" ||
			asciiLower(resolved) == "initial" ||
			asciiLower(resolved) == "unset" {
			continue
		}
		values[property] = resolved
	}
	cache[node] = values
	return values
}




// findCSSCustomPropertyCycles returns every custom property participating in
// a dependency cycle. References in fallback arguments still form dependency
// edges, as required by CSS custom-property cycle detection.
func findCSSCustomPropertyCycles(custom map[string]string) map[string]bool {
	if len(custom) == 0 { return nil }

	var references map[string][]string
	for name, value := range custom {
		parsed := cssCustomPropertyReferences(value)
		// A dependency graph is a set of edges: repeated var() references to
		// one property do not change reachability or cycle membership. Drop
		// missing targets here as they cannot contribute graph edges.
		var dependencies []string
		var seen map[string]struct{}
		for _, dependency := range parsed {
			if _, exists := custom[dependency]; !exists { continue }
			if len(parsed) > 1 {
				if seen == nil { seen = make(map[string]struct{}, len(parsed)) }
				if _, duplicate := seen[dependency]; duplicate { continue }
				seen[dependency] = struct{}{}
			}
			dependencies = append(dependencies, dependency)
		}
		if len(dependencies) > 0 {
			if references == nil { references = make(map[string][]string, len(custom)) }
			references[name] = dependencies
		}
	}
	// Most computed styles have no custom-property references at all. Avoid
	// allocating traversal state for an empty dependency graph.
	if len(references) == 0 { return nil }

	type frame struct {
		name string
		next int
	}
	state := make(map[string]uint8, len(references))
	position := make(map[string]int, len(references))
	path := make([]string, 0, len(references))
	frames := make([]frame, 0, len(references))
	cycles := make(map[string]bool)

	// Use an explicit DFS stack so a long, valid dependency chain cannot
	// exhaust the goroutine stack.
	for root := range references {
		if state[root] != 0 { continue }
		state[root] = 1
		position[root] = len(path)
		path = append(path, root)
		frames = append(frames, frame{name: root})

		for len(frames) > 0 {
			top := &frames[len(frames)-1]
			dependencies := references[top.name]
			if top.next >= len(dependencies) {
				state[top.name] = 2
				delete(position, top.name)
				path = path[:len(path)-1]
				frames = frames[:len(frames)-1]
				continue
			}

			dependency := dependencies[top.next]
			top.next++
			switch state[dependency] {
			case 0:
				state[dependency] = 1
				position[dependency] = len(path)
				path = append(path, dependency)
				frames = append(frames, frame{name: dependency})
			case 1:
				for _, member := range path[position[dependency]:] {
					cycles[member] = true
				}
			}
		}
	}
	return cycles
}

// cssCustomPropertyReferences extracts var() references without interpreting
// quoted or escaped text. It scans inside fallback arguments as well.

func cssCustomPropertyReferences(value string) []string {
	var references []string
	for i := 0; i < len(value); {
		ch := value[i]
		if ch == '"' || ch == 39 {
			quote := ch
			i++
			for i < len(value) {
				ch = value[i]
				i++
				if ch == '\\' && i < len(value) { i++; continue }
				if ch == quote { break }
			}
			continue
		}
		open, isVar := findCSSVarFunctionOpen(value, i)
		if !isVar {
			if ch == '\\' {
				next := consumeCSSEscape(value, i)
				if next <= i+1 { break }
				i = next
			} else {
				i++
			}
			continue
		}

		start := open + 1
		end := findCSSFunctionEnd(value, open)
		if end < 0 { break }
		name, _, _ := splitCSSVarArguments(value[start:end])
		if decodedName, ok := decodeCSSCustomPropertyName(name); ok {
			references = append(references, decodedName)
		}
		// Continue scanning the function body so nested fallback references
		// also contribute dependency edges.
		i = start
	}
	return references
}

func applyCSSWideValue(values map[string]string, node *xhtml.Node, property, value string, rules []cssRule, cache map[*xhtml.Node]map[string]string) {
	switch {
	case asciiLower(value) == "inherit":
		if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
			if inherited, ok := computeNodeStyleCached(node.Parent, rules, cache)[property]; ok {
				values[property] = inherited
			} else { delete(values, property) }
		} else if strings.HasPrefix(property, "--") { delete(values, property) }
	case asciiLower(value) == "initial":
		if initial, ok := initialCSSValues[property]; ok { values[property] = initial } else { delete(values, property) }
	case asciiLower(value) == "unset":
		if isInheritedCSSProperty(property) {
			if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
				if inherited, ok := computeNodeStyleCached(node.Parent, rules, cache)[property]; ok { values[property] = inherited } else { delete(values, property) }
			} else if strings.HasPrefix(property, "--") { delete(values, property) }
		} else if initial, ok := initialCSSValues[property]; ok { values[property] = initial } else { delete(values, property) }
	default:
		values[property] = value
	}
}

// resolveCSSVariables substitutes var() references. The stack detects cycles
// while allowing a fallback to recover from a missing or cyclic reference.
func resolveCSSVariables(value string, custom map[string]string, stack map[string]bool) (string, bool) {
	cycle := false
	resolved, ok := resolveCSSVariablesWithCycle(value, custom, stack, &cycle, false)
	return resolved, ok && !cycle
}

// resolveCSSVariablesWithCycle shares cycle state across recursive custom-property
// evaluation. Once a cycle is encountered, no fallback inside that dependency
// chain may turn the cyclic value back into a valid value.
func resolveCSSVariablesWithCycle(value string, custom map[string]string, stack map[string]bool, cycle *bool, inCustomProperty bool) (string, bool) {
	var out strings.Builder
	for i := 0; i < len(value); {
		ch := value[i]
		// var() is not evaluated inside quoted strings or escaped identifiers.
		if ch == '"' || ch == 39 {
			quote := ch
			out.WriteByte(ch)
			i++
			for i < len(value) {
				ch = value[i]
				out.WriteByte(ch)
				i++
				if ch == '\\' && i < len(value) {
					out.WriteByte(value[i])
					i++
					continue
				}
				if ch == quote { break }
			}
			continue
		}
		open, isVar := findCSSVarFunctionOpen(value, i)
		if !isVar {
			if ch == '\\' {
				next := consumeCSSEscape(value, i)
				if next <= i+1 { return "", false }
				out.WriteString(value[i:next])
				i = next
			} else {
				out.WriteByte(ch)
				i++
			}
			continue
		}
		start := open + 1
		end := findCSSFunctionEnd(value, open)
		if end < 0 { return "", false }
		name, fallback, hasFallback := splitCSSVarArguments(value[start:end])
		decodedName, validName := decodeCSSCustomPropertyName(name)
		if !validName { return "", false }
		resolved, ok := resolveCSSCustomPropertyWithCycle(decodedName, custom, stack, cycle)
		if !ok && hasFallback && (!*cycle || !inCustomProperty) {
			// A cycle invalidates custom properties along the active chain. An
			// outer use-site fallback may recover, but a fallback inside one of
			// those custom-property values must not break the cycle.
			if *cycle { *cycle = false }
			resolved, ok = resolveCSSVariablesWithCycle(fallback, custom, stack, cycle, inCustomProperty)
		}
		if *cycle { return "", false }
		if !ok { return "", false }
		out.WriteString(resolved)
		i = end + 1
	}
	return out.String(), true
}

// isValidCSSCustomPropertyName validates the supported, unescaped subset of
// CSS dashed-ident names. Escape decoding is intentionally handled separately.
func isValidCSSCustomPropertyName(name string) bool {
	_, ok := decodeCSSCustomPropertyName(name)
	return ok
}

// decodeCSSCustomPropertyName applies the same CSS escape decoding and
// dashed-ident validation used when parsing custom-property declarations.
func decodeCSSCustomPropertyName(name string) (string, bool) {
	decoded, ok := decodeCSSIdentifier(name)
	if !ok || !strings.HasPrefix(decoded, "--") || len(decoded) <= 2 || !utf8.ValidString(decoded) {
		return "", false
	}
	first, firstSize := utf8.DecodeRuneInString(decoded[2:])
	if first == utf8.RuneError && firstSize == 1 || unicode.IsDigit(first) {
		return "", false
	}
	for _, r := range decoded[2+firstSize:] {
		if !isCSSNameChar(r) {
			return "", false
		}
	}
	return decoded, true
}

func isCSSNameByte(ch byte) bool {
	return ch >= 0x80 || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' ||
		ch >= '0' && ch <= '9' || ch == '-' || ch == '_' || ch == '\\'
}

// findCSSVarFunctionOpen consumes a CSS identifier at start and reports
// its opening parenthesis when the decoded function name is ASCII-insensitive
// "var". Escaped spellings such as v\\61r( are therefore recognized.
func findCSSVarFunctionOpen(source string, start int) (int, bool) {
	if start < 0 || start >= len(source) || isCSSNameByteBefore(source, start) {
		return -1, false
	}
	end := start
	for end < len(source) {
		if source[end] == '\\' {
			next := consumeCSSEscape(source, end)
			if next <= end+1 {
				return -1, false
			}
			end = next
			continue
		}
		r, size := utf8.DecodeRuneInString(source[end:])
		if r == utf8.RuneError && size == 1 {
			return -1, false
		}
		if !isCSSNameChar(r) {
			break
		}
		end += size
	}
	if end == start || end >= len(source) || source[end] != '(' {
		return -1, false
	}
	decoded, ok := decodeCSSIdentifier(source[start:end])
	if !ok || asciiLower(decoded) != "var" {
		return -1, false
	}
	return end, true
}

// isCSSNameByteBefore reports whether the byte immediately before index is
// part of the same CSS identifier. Escaped punctuation is an identifier byte
// too, and consecutive backslashes determine whether that byte is escaped.
func isCSSNameByteBefore(source string, index int) bool {
	if index <= 0 {
		return false
	}
	if isCSSNameByte(source[index-1]) {
		return true
	}
	backslashes := 0
	for i := index - 2; i >= 0 && source[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func splitCSSVarArguments(argument string) (name, fallback string, hasFallback bool) {
	// Track the innermost simple block, not independent delimiter counts:
	// a crossed closer must not expose a comma still inside an outer block.
	stack := make([]byte, 0, 4)
	quote := byte(0)
	for i := 0; i < len(argument); i++ {
		ch := argument[i]
		if ch == '\\' {
			next := consumeCSSEscape(argument, i)
			if next <= i+1 {
				return trimCSSWhitespace(argument), "", false
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				return trimCSSWhitespace(argument), "", false
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 {
				continue
			}
			opening := stack[len(stack)-1]
			matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
			if matches {
				stack = stack[:len(stack)-1]
			}
		case ',':
			if len(stack) == 0 {
				return trimCSSWhitespace(argument[:i]), trimCSSWhitespace(argument[i+1:]), true
			}
		}
	}
	return trimCSSWhitespace(argument), "", false
}

func resolveCSSCustomProperty(name string, custom map[string]string, stack map[string]bool) (string, bool) {
	cycle := false
	resolved, ok := resolveCSSCustomPropertyWithCycle(name, custom, stack, &cycle)
	return resolved, ok && !cycle
}

func resolveCSSCustomPropertyWithCycle(name string, custom map[string]string, stack map[string]bool, cycle *bool) (string, bool) {
	value, ok := custom[name]
	if !ok { return "", false }
	if stack[name] {
		*cycle = true
		return "", false
	}
	if stack == nil { stack = make(map[string]bool) }
	stack[name] = true
	resolved, valid := resolveCSSVariablesWithCycle(value, custom, stack, cycle, true)
	delete(stack, name)
	return resolved, valid && !*cycle
}

func applyCandidate(candidates map[string]cssCandidate, property string, next cssCandidate) {
	current, exists := candidates[property]
	if !exists || next.important && !current.important ||
		next.important == current.important && (next.specificity.compare(current.specificity) > 0 ||
			next.specificity.compare(current.specificity) == 0 && next.order >= current.order) {
		candidates[property] = next
	}
}

func defaultDisplay(tag string) string {
	switch tag {
	case "html", "body", "address", "article", "aside", "blockquote", "div", "dl", "fieldset", "figcaption", "figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hr", "main", "nav", "ol", "p", "pre", "section", "table", "ul":
		return "block"
	case "li": return "list-item"
	case "head", "script", "style", "title", "meta", "link", "template": return "none"
	case "strong", "b": return "inline"
	default: return "inline"
	}
}

// splitCSSWhitespace separates component values only at top-level CSS whitespace.
// Whitespace inside functions, brackets, braces, strings, or escaped identifiers
// remains part of the current token.
// trimCSSWhitespace trims only CSS whitespace (space, tab, LF, CR, and FF).
// Unicode whitespace such as NBSP remains part of the authored token.
func trimCSSWhitespace(value string) string {
	return strings.Trim(value, " \t\n\r\f")
}

func splitCSSWhitespace(source string) []string {
	var parts []string
	start := -1
	// Keep whitespace inside the innermost simple block, even when a
	// mismatched closer appears before the matching outer delimiter.
	stack := make([]byte, 0, 4)
	var quote byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			if ch == '\\' {
				i = consumeCSSEscape(source, i) - 1
			} else if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '\\' {
			if start < 0 { start = i }
			i = consumeCSSEscape(source, i) - 1
			continue
		}
		if ch == '"' || ch == '\'' {
			if start < 0 { start = i }
			quote = ch
			continue
		}
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) > 0 {
				opening := stack[len(stack)-1]
				matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
				if matches { stack = stack[:len(stack)-1] }
			}
		}
		if isCSSWhitespace(ch) && len(stack) == 0 {
			if start >= 0 {
				parts = append(parts, source[start:i])
				start = -1
			}
			continue
		}
		if start < 0 { start = i }
	}
	if start >= 0 { parts = append(parts, source[start:]) }
	return parts
}

// expandCSSDeclaration expands the supported box-model shorthand subset.
func expandCSSDeclaration(property, value string) map[string]string {
	parts := splitCSSWhitespace(value)
	if property == "margin" || property == "padding" || property == "border-width" {
		if len(parts) < 1 || len(parts) > 4 { return map[string]string{property:value} }
		top, right, bottom, left := parts[0], parts[0], parts[0], parts[0]
		if len(parts) > 1 { right, left = parts[1], parts[1] }
		if len(parts) > 2 { bottom = parts[2] }
		if len(parts) > 3 { left = parts[3] }
		prefix, suffix := property, ""
		if property == "border-width" { prefix, suffix = "border", "-width" }
		return map[string]string{prefix+"-top"+suffix:top, prefix+"-right"+suffix:right,
			prefix+"-bottom"+suffix:bottom, prefix+"-left"+suffix:left}
	}
	if property == "overflow" {
		if len(parts) < 1 || len(parts) > 2 { return map[string]string{property:value} }
		x, y := parts[0], parts[0]
		if len(parts) == 2 { y = parts[1] }
		return map[string]string{"overflow-x": x, "overflow-y": y, property: value}
	}
	if property == "border" {
		for _, part := range parts {
			if _, ok := layoutLengthValue(part); ok {
				return map[string]string{"border-top-width":part,"border-right-width":part,
					"border-bottom-width":part,"border-left-width":part}
			}
		}
	}
	return map[string]string{property:value}
}

// ParseInlineStyle parses a style attribute into normalized property/value pairs.
func ParseInlineStyle(source string) map[string]string {
	declarations := parseCSSDeclarations(source)
	result := make(map[string]string, len(declarations))
	for property, declaration := range declarations {
		value := declaration.value
		if declaration.important { value += " !important" }
		result[property] = value
	}
	return result
}

// CSSNumber parses a unitless numeric CSS value.
func CSSNumber(value string) (float64, bool) {
	number, err := strconv.ParseFloat(trimCSSWhitespace(value), 64)
	return number, err == nil
}
, '*', '"', '\'', '\\', ' ', '\\t', '\\n', '\\r', '\\f':
			result.WriteByte('\\\\')
			result.WriteString(strconv.FormatInt(int64(r), 16))
			result.WriteByte(' ')
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}

func decodeCSSString(source string) (string, bool) {
	var result strings.Builder
	result.Grow(len(source))
	for i := 0; i < len(source); {
		if source[i] != '\\' {
			r, size := utf8.DecodeRuneInString(source[i:])
			if r == utf8.RuneError && size == 1 {
				return "", false
			}
			result.WriteRune(r)
			i += size
			continue
		}
		i++
		if i >= len(source) {
			return "", false
		}
		if source[i] == '\n' || source[i] == '\r' || source[i] == '\f' {
			if source[i] == '\r' && i+1 < len(source) && source[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
			continue
		}
		if isCSSHexDigit(source[i]) {
			start := i
			for i < len(source) && i-start < 6 && isCSSHexDigit(source[i]) {
				i++
			}
			value, err := strconv.ParseUint(source[start:i], 16, 32)
			if err != nil {
				return "", false
			}
			if i < len(source) && isCSSWhitespace(source[i]) {
				if source[i] == '\r' && i+1 < len(source) && source[i+1] == '\n' {
					i += 2
				} else {
					i++
				}
			}
			r := rune(value)
			if r == 0 || r > utf8.MaxRune || r >= 0xD800 && r <= 0xDFFF {
				r = utf8.RuneError
			}
			result.WriteRune(r)
			continue
		}
		r, size := utf8.DecodeRuneInString(source[i:])
		if r == utf8.RuneError && size == 1 {
			return "", false
		}
		result.WriteRune(r)
		i += size
	}
	return result.String(), true
}

// parseCSSAttributeSelector parses quoted attribute values and optional i/s flags.
func parseCSSAttributeSelector(source string) (name, operator, value, flag string, ok bool) {
	source = trimCSSWhitespace(source)
	if source == "" { return "", "", "", "", false }
	var quote byte
	operatorAt := -1
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) { return "", "", "", "", false }
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		if (ch == '~' || ch == '|' || ch == '^' || ch == '$' || ch == '*') && i+1 < len(source) && source[i+1] == '=' { operatorAt = i; break }
		if ch == '=' { operatorAt = i; break }
	}
	if operatorAt < 0 {
		name = trimCSSWhitespace(source)
		_, valid := decodeCSSIdentifier(name)
		return name, "", "", "", valid && validCSSSelectorName(name)
	}
	name = trimCSSWhitespace(source[:operatorAt])
	operator = source[operatorAt:operatorAt+1]
	if operator != "=" { operator += "=" }
	valuePart := trimCSSWhitespace(source[operatorAt+len(operator):])
	if valuePart == "" {
		return "", "", "", "", false
	}
	if valuePart[0] == '"' || valuePart[0] == '\'' {
		quote = valuePart[0]
		end := -1
		for i := 1; i < len(valuePart); i++ {
			if valuePart[i] == '\\' {
				next := consumeCSSEscape(valuePart, i)
				if next <= i+1 || next > len(valuePart) { return "", "", "", "", false }
				i = next - 1
				continue
			}
			if valuePart[i] == quote { end = i; break }
			if valuePart[i] == '\n' || valuePart[i] == '\r' || valuePart[i] == '\f' { return "", "", "", "", false }
		}
		if end < 0 { return "", "", "", "", false }
		value = valuePart[:end+1]
		suffix := splitCSSWhitespace(valuePart[end+1:])
		if len(suffix) > 1 { return "", "", "", "", false }
		if len(suffix) == 1 {
			flag = asciiLower(suffix[0])
			if flag != "i" && flag != "s" { return "", "", "", "", false }
		}
	} else {
		end := 0
		for end < len(valuePart) {
			if valuePart[end] == '\\' {
				next := consumeCSSEscape(valuePart, end)
				if next <= end+1 || next > len(valuePart) { return "", "", "", "", false }
				end = next
				continue
			}
			if isCSSWhitespace(valuePart[end]) { break }
			end++
		}
		if end == 0 { return "", "", "", "", false }
		value = valuePart[:end]
		if !validCSSSelectorName(value) { return "", "", "", "", false }
		suffix := splitCSSWhitespace(valuePart[end:])
		if len(suffix) > 1 { return "", "", "", "", false }
		if len(suffix) == 1 {
			flag = asciiLower(suffix[0])
			if flag != "i" && flag != "s" { return "", "", "", "", false }
		}
	}
	if _, valid := decodeCSSIdentifier(name); !valid || !validCSSSelectorName(name) { return "", "", "", "", false }
	return name, operator, value, flag, true
}
func encodeCSSSelectorName(name string) string {
	// Use private-use marker pairs that cannot be confused with the selector's
	// structural '#' and '.' delimiters. Escape the marker itself so this
	// representation remains reversible for arbitrary DOM identifier text.
	const marker, hashMarker, dotMarker, colonMarker, openBracketMarker, closeBracketMarker = '\uE000', '\uE001', '\uE002', '\uE003', '\uE004', '\uE005'
	var result strings.Builder
	for _, r := range name {
		switch r {
		case marker:
			result.WriteRune(marker)
			result.WriteRune(marker)
		case '#':
			result.WriteRune(marker)
			result.WriteRune(hashMarker)
		case '.':
			result.WriteRune(marker)
			result.WriteRune(dotMarker)
		case ':':
			result.WriteRune(marker)
			result.WriteRune(colonMarker)
		case '[':
			result.WriteRune(marker)
			result.WriteRune(openBracketMarker)
		case ']':
			result.WriteRune(marker)
			result.WriteRune(closeBracketMarker)
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}

func decodeCSSSelectorName(name string) string {
	const marker, hashMarker, dotMarker, colonMarker, openBracketMarker, closeBracketMarker = '\uE000', '\uE001', '\uE002', '\uE003', '\uE004', '\uE005'
	var result strings.Builder
	for i := 0; i < len(name); {
		r, size := utf8.DecodeRuneInString(name[i:])
		if r != marker {
			result.WriteRune(r)
			i += size
			continue
		}
		i += size
		if i >= len(name) {
			result.WriteRune(marker)
			break
		}
		next, nextSize := utf8.DecodeRuneInString(name[i:])
		switch next {
		case marker:
			result.WriteRune(marker)
		case hashMarker:
			result.WriteRune('#')
		case dotMarker:
			result.WriteRune('.')
		case colonMarker:
			result.WriteRune(':')
		case openBracketMarker:
			result.WriteRune('[')
		case closeBracketMarker:
			result.WriteRune(']')
		default:
			result.WriteRune(marker)
			result.WriteRune(next)
		}
		i += nextSize
	}
	return result.String()
}

func validCSSSelectorName(source string) bool {
	if source == "" || !utf8.ValidString(source) { return false }
	first := true
	for i := 0; i < len(source); {
		if source[i] == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) { return false }
			i = next
			first = false
			continue
		}
		r, size := utf8.DecodeRuneInString(source[i:])
		if r == utf8.RuneError && size == 1 { return false }
		if first {
			if !isCSSNameStart(r) && r != '-' { return false }
		} else if !isCSSNameChar(r) { return false }
		i += size
		first = false
	}
	return true
}

func (s cssSelector) matches(node *xhtml.Node) bool {
	if len(s.parts) == 0 || len(s.combinators) != len(s.parts)-1 {
		return false
	}

	// Keep the allocation-free right-to-left path for the common case where
	// the nearest matching ancestor/sibling satisfies the complete chain.
	current := node
	fastMatch := current != nil && current.Type == xhtml.ElementNode &&
		matchesCSSCompound(current, s.parts[len(s.parts)-1])
	if fastMatch {
		for index := len(s.parts)-2; index >= 0; index-- {
			switch s.combinators[index] {
			case '>':
				current = current.Parent
				fastMatch = current != nil && current.Type == xhtml.ElementNode &&
					matchesCSSCompound(current, s.parts[index])
			case ' ':
				current = current.Parent
				for current != nil && (current.Type != xhtml.ElementNode ||
					!matchesCSSCompound(current, s.parts[index])) {
					current = current.Parent
				}
				fastMatch = current != nil
			case '+':
				current = previousElementSibling(current)
				fastMatch = current != nil && matchesCSSCompound(current, s.parts[index])
			case '~':
				current = previousElementSibling(current)
				for current != nil && !matchesCSSCompound(current, s.parts[index]) {
					current = previousElementSibling(current)
				}
				fastMatch = current != nil
			default:
				fastMatch = false
			}
			if !fastMatch {
				break
			}
		}
	}
	if fastMatch {
		return true
	}

	// Backtracking is needed only when the nearest candidate fails a later
	// compound. Memoization bounds repeated work across candidate paths.
	type matchState struct {
		node  *xhtml.Node
		index int
	}
	memo := make(map[matchState]bool)
	visited := make(map[matchState]bool)
	var match func(*xhtml.Node, int) bool
	match = func(current *xhtml.Node, index int) bool {
		if current == nil || current.Type != xhtml.ElementNode {
			return false
		}
		state := matchState{node: current, index: index}
		if visited[state] {
			return memo[state]
		}
		visited[state] = true
		if !matchesCSSCompound(current, s.parts[index]) {
			return false
		}
		if index == 0 {
			memo[state] = true
			return true
		}

		matched := false
		switch s.combinators[index-1] {
		case '>':
			matched = match(current.Parent, index-1)
		case ' ':
			for ancestor := current.Parent; ancestor != nil; ancestor = ancestor.Parent {
				if ancestor.Type == xhtml.ElementNode && match(ancestor, index-1) {
					matched = true
					break
				}
			}
		case '+':
			matched = match(previousElementSibling(current), index-1)
		case '~':
			for sibling := previousElementSibling(current); sibling != nil; sibling = previousElementSibling(sibling) {
				if match(sibling, index-1) {
					matched = true
					break
				}
			}
		}
		memo[state] = matched
		return matched
	}
	return match(node, len(s.parts)-1)
}

func nextElementSibling(node *xhtml.Node) *xhtml.Node {
	if node == nil { return nil }
	for sibling := node.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type == xhtml.ElementNode { return sibling }
	}
	return nil
}

func previousElementSibling(node *xhtml.Node) *xhtml.Node {
	if node == nil { return nil }
	for sibling := node.PrevSibling; sibling != nil; sibling = sibling.PrevSibling {
		if sibling.Type == xhtml.ElementNode { return sibling }
	}
	return nil
}

func findCSSAttributeSelectorEnd(selector string, start int) int {
	if start < 0 || start >= len(selector) || selector[start] != '[' {
		return -1
	}
	var quote byte
	for i := start + 1; i < len(selector); i++ {
		ch := selector[i]
		if ch == '\\' {
			next := consumeCSSEscape(selector, i)
			if next <= i+1 || next > len(selector) {
				return -1
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// An unescaped newline ends a CSS bad-string token. Do not
				// let a later quote or bracket extend this selector boundary.
				return -1
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if ch == ']' {
			return i
		}
	}
	return -1
}

func equalCSSASCIIInsensitive(a, b string) bool {
 if len(a) != len(b) { return false }
 for i := 0; i < len(a); i++ {
  left, right := a[i], b[i]
  if left >= 'A' && left <= 'Z' { left += 'a' - 'A' }
  if right >= 'A' && right <= 'Z' { right += 'a' - 'A' }
  if left != right { return false }
 }
 return true
}

func matchesCSSCompound(node *xhtml.Node, selector string) bool {
 if node == nil || node.Type != xhtml.ElementNode || selector == "" { return false }
 if selector == "*" { return true }
 i := 0
 if selector[0] != '#' && selector[0] != '.' && selector[0] != '[' && selector[0] != ':' {
  start := i
  for i < len(selector) && selector[i] != '#' && selector[i] != '.' && selector[i] != '[' && selector[i] != ':' { i++ }
  if !equalCSSASCIIInsensitive(node.Data, decodeCSSSelectorName(selector[start:i])) { return false }
 }
 for i < len(selector) {
  switch selector[i] {
  case '#', '.':
   kind := selector[i]; i++; start := i
   for i < len(selector) && selector[i] != '#' && selector[i] != '.' && selector[i] != '[' && selector[i] != ':' { i++ }
   value := decodeCSSSelectorName(selector[start:i]); if value == "" { return false }
   if kind == '#' && attribute(node, "id") != value { return false }
   if kind == '.' { found := false; for _, className := range splitCSSWhitespace(attribute(node, "class")) { if className == value { found = true; break } }; if !found { return false } }
  case '[':
   end := findCSSAttributeSelectorEnd(selector, i); if end < 0 { return false }
   if !matchesCSSAttributeSelector(node, selector[i+1:end]) { return false }; i = end+1
  case ':':
   i++
   start := i
   for i < len(selector) && (selector[i] >= 'a' && selector[i] <= 'z' || selector[i] == '-') { i++ }
   name := selector[start:i]
   if name == "nth-child" || name == "nth-last-child" || name == "nth-of-type" || name == "nth-last-of-type" {
    if i >= len(selector) || selector[i] != '(' { return false }
    end := findCSSFunctionEnd(selector, i)
    if end < 0 || !matchesCSSNthPseudo(node, name, selector[i+1:end]) { return false }
    i = end + 1
   } else if name == "not" {
    if i >= len(selector) || selector[i] != '(' { return false }
    end := findCSSFunctionEnd(selector, i)
    if end < 0 { return false }
    excluded := false
    for _, candidate := range parseSelectorList(selector[i+1:end]) {
     if candidate.matches(node) { excluded = true; break }
    }
    if excluded { return false }
    i = end + 1
   } else if name == "is" || name == "where" {
    if i >= len(selector) || selector[i] != '(' { return false }
    end := findCSSFunctionEnd(selector, i)
    if end < 0 { return false }
    matched := false
    for _, candidate := range parseSelectorList(selector[i+1:end]) {
     if candidate.matches(node) { matched = true; break }
    }
    if !matched { return false }
    i = end + 1
   } else if name == "has" {
    if i >= len(selector) || selector[i] != '(' { return false }
    end := findCSSFunctionEnd(selector, i)
    if end < 0 { return false }
    candidates, ok := parseCSSRelativeSelectorList(selector[i+1:end])
    if !ok || !matchesCSSHas(node, candidates) { return false }
    i = end + 1
   } else if !matchesCSSStructuralPseudo(node, name) { return false }
  default: return false
  }
 }
 return true
}

// splitCSSNthOfArgument separates the optional top-level "of" clause.
// The keyword must be a standalone token surrounded by CSS whitespace; nested
// functions and attribute selectors are deliberately opaque to this scan.
func splitCSSNthOfArgument(source string) (formula, selectorList string, hasOf, ok bool) {
	var quote byte
	stack := make([]byte, 0, 4)
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) { return "", "", false, false }
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote { quote = 0 }
			continue
		}
		if len(stack) > 0 && stack[len(stack)-1] == '[' && (ch == '"' || ch == '\'') {
			quote = ch
			continue
		}
		switch ch {
		case '(', '[':
			stack = append(stack, ch)
		case ')', ']':
			if len(stack) == 0 { return "", "", false, false }
			opening := stack[len(stack)-1]
			if ch == ')' && opening != '(' || ch == ']' && opening != '[' { return "", "", false, false }
			stack = stack[:len(stack)-1]
		}
		if len(stack) != 0 || !isCSSWhitespace(ch) { continue }
		start := i
		for i+1 < len(source) && isCSSWhitespace(source[i+1]) { i++ }
		if i+2 >= len(source) || asciiLower(source[i+1:i+3]) != "of" { continue }
		end := i + 3
		if end >= len(source) || !isCSSWhitespace(source[end]) { continue }
		for end < len(source) && isCSSWhitespace(source[end]) { end++ }
		if end == len(source) { return "", "", true, false }
		return trimCSSWhitespace(source[:start]), trimCSSWhitespace(source[end:]), true, true
	}
	if quote != 0 || len(stack) != 0 { return "", "", false, false }
	return trimCSSWhitespace(source), "", false, true
}

func normalizeCSSNthArgument(source string) (string, bool) {
	formulaSource, selectorSource, hasOf, ok := splitCSSNthOfArgument(source)
	if !ok { return "", false }
	formula, ok := normalizeCSSNthFormula(formulaSource)
	if !ok { return "", false }
	if !hasOf { return formula, true }
	selectors, ok := parseCSSUnforgivingSelectorList(selectorSource)
	if !ok { return "", false }
	return formula + " of " + serializeCSSSelectorList(selectors), true
}

// normalizeCSSNthFormula removes CSS whitespace only where the An+B grammar permits.
func normalizeCSSNthFormula(source string) (string, bool) {
 formula := asciiLower(trimCSSWhitespace(source))
 if formula == "odd" || formula == "even" { return formula, true }
 if formula == "" { return "", false }
 if !strings.Contains(formula, "n") {
  if strings.ContainsAny(formula, " \t\r\n\f") { return "", false }
  if !validCSSNthFormula(formula) { return "", false }
  return formula, true
 }
 if strings.Count(formula, "n") != 1 { return "", false }
 parts := strings.SplitN(formula, "n", 2)
 if strings.ContainsAny(parts[0], " \t\r\n\f") { return "", false }
 suffix := trimCSSWhitespace(parts[1])
 if suffix != "" {
  sign := suffix[0]
  if sign != '+' && sign != '-' { return "", false }
  offset := trimCSSWhitespace(suffix[1:])
  if offset == "" { return "", false }
  suffix = string(sign) + offset
 }
 canonical := parts[0] + "n" + suffix
 if !validCSSNthFormula(canonical) { return "", false }
 return canonical, true
}

func validCSSNthFormula(formula string) bool {
 if formula == "odd" || formula == "even" { return true }
 if formula == "" { return false }
 if !strings.Contains(formula, "n") { _, err := strconv.Atoi(formula); return err == nil }
 if strings.Count(formula, "n") != 1 { return false }
 parts := strings.SplitN(formula, "n", 2)
 a := parts[0]
 if a != "" && a != "+" && a != "-" { if _, err := strconv.Atoi(a); err != nil { return false } }
 b := parts[1]
 if b == "+" || b == "-" { return false }
 if b != "" { if _, err := strconv.Atoi(b); err != nil { return false } }
 return true
}

func matchesCSSNthPseudo(node *xhtml.Node, name, formula string) bool {
 if node == nil || node.Type != xhtml.ElementNode || node.Parent == nil { return false }
 formulaSource, selectorSource, hasOf, ok := splitCSSNthOfArgument(formula)
 if !ok { return false }
 formula = formulaSource
 var filters []cssSelector
 if hasOf {
  if name != "nth-child" && name != "nth-last-child" { return false }
  filters, ok = parseCSSUnforgivingSelectorList(selectorSource)
  if !ok { return false }
 }
 reverse := name == "nth-last-child" || name == "nth-last-of-type"
 ofType := name == "nth-of-type" || name == "nth-last-of-type"
 index, total := 0, 0
 for sibling := node.Parent.FirstChild; sibling != nil; sibling = sibling.NextSibling {
  if sibling.Type != xhtml.ElementNode { continue }
  if ofType && !equalCSSASCIIInsensitive(sibling.Data, node.Data) { continue }
  if hasOf {
   matched := false
   for _, filter := range filters { if filter.matches(sibling) { matched = true; break } }
   if !matched { continue }
  }
  total++
  if sibling == node { index = total }
 }
 if index == 0 { return false }
 if reverse { index = total - index + 1 }
 if formula == "odd" { return index%2 == 1 }
 if formula == "even" { return index%2 == 0 }
 if !strings.Contains(formula, "n") { want, err := strconv.Atoi(formula); return err == nil && index == want }
 parts := strings.SplitN(formula, "n", 2)
 a := 1
 if parts[0] == "-" { a = -1 } else if parts[0] != "" && parts[0] != "+" { parsed, err := strconv.Atoi(parts[0]); if err != nil { return false }; a = parsed }
 b := 0
 if parts[1] != "" && parts[1] != "+" && parts[1] != "-" { parsed, err := strconv.Atoi(parts[1]); if err != nil { return false }; b = parsed } else if parts[1] == "-" { b = -1 } else if parts[1] == "+" { b = 1 }
 if a == 0 { return index == b }
 minInt := -int(^uint(0)>>1) - 1
 maxInt := int(^uint(0) >> 1)
 overflowSafeMatch := func() bool {
  var coefficient, offset, position, delta, remainder, quotient big.Int
  coefficient.SetInt64(int64(a))
  offset.SetInt64(int64(b))
  position.SetInt64(int64(index))
  delta.Sub(&position, &offset)
  remainder.Rem(&delta, &coefficient)
  if remainder.Sign() != 0 { return false }
  quotient.Quo(&delta, &coefficient)
  return quotient.Sign() >= 0
 }
 if b > 0 && index < minInt+b || b < 0 && index > maxInt+b {
  return overflowSafeMatch()
 }
 delta := index - b
 if delta == minInt && a == -1 { return overflowSafeMatch() }
 return delta%a == 0 && delta/a >= 0
}

func matchesCSSStructuralPseudo(node *xhtml.Node, name string) bool {
 if node == nil || node.Type != xhtml.ElementNode { return false }
 if name == "root" { return node.Parent != nil && node.Parent.Type == xhtml.DocumentNode }
 if name == "empty" {
  for child := node.FirstChild; child != nil; child = child.NextSibling {
   if child.Type == xhtml.ElementNode || child.Type == xhtml.TextNode && child.Data != "" { return false }
  }
  return true
 }
 if node.Parent == nil { return false }
 index, count := 0, 0
 for sibling := node.Parent.FirstChild; sibling != nil; sibling = sibling.NextSibling {
  if sibling.Type != xhtml.ElementNode { continue }
  if strings.HasSuffix(name, "-of-type") && !equalCSSASCIIInsensitive(sibling.Data, node.Data) { continue }
  count++
  if sibling == node { index = count }
 }
 if index == 0 { return false }
 switch name {
 case "first-child", "first-of-type": return index == 1
 case "last-child", "last-of-type": return index == count
 case "only-child", "only-of-type": return count == 1
 }
 return false
}

func matchesCSSAttributeSelector(node *xhtml.Node, selector string) bool {
	name, operator, rawValue, flag, ok := parseCSSAttributeSelector(selector)
	if !ok { return false }
	expected := ""
	if operator != "" {
		var decoded bool
		if len(rawValue) >= 2 && (rawValue[0] == '"' || rawValue[0] == '\'') {
			expected, decoded = decodeCSSString(rawValue[1:len(rawValue)-1])
		} else {
			expected, decoded = decodeCSSIdentifier(rawValue)
		}
		if !decoded { return false }
	}
	decodedName, validName := decodeCSSIdentifier(name)
	if !validName { return false }
	for _, attr := range node.Attr {
		if asciiLower(attr.Key) != asciiLower(decodedName) { continue }
		actual := attr.Val
		if flag == "i" { actual, expected = asciiLower(actual), asciiLower(expected) }
		switch operator {
		case "": return true
		case "=": return actual == expected
		case "~=":
			for _, token := range splitCSSWhitespace(actual) { if token == expected { return true } }
			return false
		case "|=": return actual == expected || strings.HasPrefix(actual, expected+"-")
		case "^=": return expected != "" && strings.HasPrefix(actual, expected)
		case "$=": return expected != "" && strings.HasSuffix(actual, expected)
		case "*=": return expected != "" && strings.Contains(actual, expected)
		default: return false
		}
	}
	return false
}

func asciiLower(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' { return r + ('a' - 'A') }
		return r
	}, value)
}
func selectorSpecificity(selector cssSelector) cssSpecificity {
	var score cssSpecificity
	for _, part := range selector.parts {
		score = addCSSSpecificity(score, cssCompoundSpecificity(part))
	}
	return score
}

func addCSSSpecificity(a, b cssSpecificity) cssSpecificity {
	return cssSpecificity{
		inline: a.inline + b.inline,
		ids: a.ids + b.ids,
		classes: a.classes + b.classes,
		types: a.types + b.types,
	}
}

func cssCompoundSpecificity(part string) cssSpecificity {
	var score cssSpecificity
	if part != "" && part != "*" && part[0] != '#' && part[0] != '.' && part[0] != '[' && part[0] != ':' {
		score.types++
	}
	for i := 0; i < len(part); {
		// Escaped punctuation belongs to the identifier token, not to a
		// selector component. Skip the complete CSS escape before looking
		// for ID, class, attribute, or pseudo-class delimiters.
		if part[i] == '\\' {
			next := consumeCSSEscape(part, i)
			if next <= i+1 || next > len(part) {
				return score
			}
			i = next
			continue
		}
		switch part[i] {
		case '[':
			end := findCSSAttributeSelectorEnd(part, i)
			if end < 0 { return score }
			score.classes++
			i = end + 1
		case '#':
			score.ids++
			i++
		case '.':
			score.classes++
			i++
		case ':':
			i++
			start := i
			for i < len(part) && (part[i] >= 'a' && part[i] <= 'z' || part[i] == '-') { i++ }
			name := part[start:i]
			if i < len(part) && part[i] == '(' {
				end := findCSSFunctionEnd(part, i)
				if end < 0 { return score }
				switch name {
				case "not", "is":
					score = addCSSSpecificity(score, maxCSSSelectorListSpecificity(parseSelectorList(part[i+1:end])))
				case "nth-child", "nth-last-child":
					score.classes++
					_, selectorSource, hasOf, valid := splitCSSNthOfArgument(part[i+1:end])
					if valid && hasOf {
						if selectors, valid := parseCSSUnforgivingSelectorList(selectorSource); valid {
							score = addCSSSpecificity(score, maxCSSSelectorListSpecificity(selectors))
						}
					}
				case "where":
					// :where() and all of its arguments have zero specificity.
				case "has":
					score = addCSSSpecificity(score, maxCSSSelectorListSpecificityFromRelative(part[i+1:end]))
				default:
					score.classes++
				}
				i = end + 1
			} else {
				score.classes++
			}
		default:
			i++
		}
	}
	return score
}

func maxCSSSelectorListSpecificity(selectors []cssSelector) cssSpecificity {
	var maximum cssSpecificity
	for _, selector := range selectors {
		if specificity := selectorSpecificity(selector); specificity.compare(maximum) > 0 {
			maximum = specificity
		}
	}
	return maximum
}

func parseCSSRelativeSelectorList(source string) ([]cssSelector, bool) {
	branches := splitCSS(source, ',')
	if len(branches) == 0 { return nil, false }
	selectors := make([]cssSelector, 0, len(branches))
	for _, branch := range branches {
		tokens, ok := tokenizeCSSSelector(trimCSSWhitespace(branch))
		if !ok || len(tokens) == 0 { return nil, false }
		selector := cssSelector{}
		first := tokens[0]
		if len(first) == 1 && strings.ContainsRune(">+~", rune(first[0])) {
			selector.parts = append(selector.parts, "*")
			selector.combinators = append(selector.combinators, first[0])
			tokens = tokens[1:]
		} else {
			selector.parts = append(selector.parts, "*")
			selector.combinators = append(selector.combinators, ' ')
		}
		var pending byte
		for _, token := range tokens {
			if len(token) == 1 && strings.ContainsRune(">+~", rune(token[0])) {
				if pending != 0 { return nil, false }
				pending = token[0]
				continue
			}
			part, valid := normalizeCSSCompound(token)
			if !valid { return nil, false }
			if len(selector.parts) > 1 {
				if pending == 0 { pending = ' ' }
				selector.combinators = append(selector.combinators, pending)
			}
			selector.parts = append(selector.parts, part)
			pending = 0
		}
		if pending != 0 || len(selector.parts) < 2 || len(selector.combinators) != len(selector.parts)-1 { return nil, false }
		selectors = append(selectors, selector)
	}
	return selectors, len(selectors) > 0
}

func serializeCSSRelativeSelectorList(selectors []cssSelector) string {
	branches := make([]string, 0, len(selectors))
	for _, selector := range selectors {
		var branch strings.Builder
		firstCombinator := selector.combinators[0]
		if firstCombinator != ' ' { branch.WriteByte(firstCombinator); branch.WriteByte(' ') }
		for i := 1; i < len(selector.parts); i++ {
			if i > 1 {
				combinator := selector.combinators[i-1]
				branch.WriteByte(' ')
				if combinator != ' ' { branch.WriteByte(combinator); branch.WriteByte(' ') }
			}
			branch.WriteString(selector.parts[i])
		}
		branches = append(branches, branch.String())
	}
	return strings.Join(branches, ", ")
}

func matchesCSSHas(anchor *xhtml.Node, selectors []cssSelector) bool {
	if anchor == nil || anchor.Type != xhtml.ElementNode { return false }

	// Reuse one explicit traversal stack across candidate regions. This avoids
	// allocating a fresh stack for each following-sibling subtree while still
	// keeping traversal iterative for deeply nested documents.
	stack := make([]*xhtml.Node, 0, 16)
	visitSubtree := func(root *xhtml.Node, includeRoot bool, visit func(*xhtml.Node) bool) bool {
		if root == nil { return false }
		if includeRoot && root.Type == xhtml.ElementNode && visit(root) { return true }

		// Text and comment nodes cannot contain element descendants, so skip them.
		stack = stack[:0]
		for child := root.LastChild; child != nil; child = child.PrevSibling {
			if child.Type == xhtml.ElementNode { stack = append(stack, child) }
		}
		for len(stack) > 0 {
			last := len(stack)-1
			candidate := stack[last]
			stack = stack[:last]
			if visit(candidate) { return true }
			for child := candidate.LastChild; child != nil; child = child.PrevSibling {
				if child.Type == xhtml.ElementNode { stack = append(stack, child) }
			}
		}
		return false
	}

	// Classify region availability once before walking candidates. Keep the
	// original selector slice rather than allocating filtered slices: matching
	// is invoked per anchor, so even small per-call allocations add up quickly.
	hasDescendantSelectors := false
	hasSiblingSelectors := false
	hasGeneralSibling := false
	for _, selector := range selectors {
		if len(selector.parts) < 2 || len(selector.combinators) == 0 {
			continue
		}
		switch selector.combinators[0] {
		case '+':
			hasSiblingSelectors = true
		case '~':
			hasSiblingSelectors = true
			hasGeneralSibling = true
		default:
			hasDescendantSelectors = true
		}
	}

	matchInRegion := func(candidate *xhtml.Node, siblingRegion, adjacentSiblingRegion bool) bool {
		for _, selector := range selectors {
			if len(selector.parts) < 2 || len(selector.combinators) == 0 {
				continue
			}
			leadingCombinator := selector.combinators[0]
			if siblingRegion {
				if leadingCombinator != '+' && leadingCombinator != '~' {
					continue
				}
				// A leading + branch cannot match candidates in a later sibling
				// subtree. In mixed +/~ lists, skip that guaranteed-false branch.
				if leadingCombinator == '+' && !adjacentSiblingRegion {
					continue
				}
			} else if leadingCombinator == '+' || leadingCombinator == '~' {
				continue
			}
			if matchesCSSRelativeSelector(anchor, candidate, selector) {
				return true
			}
		}
		return false
	}

	// Do not walk a candidate region when the selector list has no branch
	// capable of matching there.
	if hasDescendantSelectors {
		if visitSubtree(anchor, false, func(candidate *xhtml.Node) bool {
			return matchInRegion(candidate, false, false)
		}) { return true }
	}

	// An adjacent-sibling relative selector can only match within the
	// immediately following element sibling. Traverse later siblings only
	// when at least one branch starts with the general-sibling combinator.
	if hasSiblingSelectors {
		firstFollowingSibling := nextElementSibling(anchor)
		for sibling := firstFollowingSibling; sibling != nil; sibling = nextElementSibling(sibling) {
			adjacentSiblingRegion := sibling == firstFollowingSibling
			if visitSubtree(sibling, true, func(candidate *xhtml.Node) bool {
				return matchInRegion(candidate, true, adjacentSiblingRegion)
			}) { return true }
			if !hasGeneralSibling { break }
		}
	}
	return false
}
func matchesCSSRelativeSelector(anchor, candidate *xhtml.Node, selector cssSelector) bool {
	if anchor == nil || candidate == nil || len(selector.parts) < 2 ||
		len(selector.combinators) != len(selector.parts)-1 {
		return false
	}

	// Child and adjacent-sibling combinators have exactly one predecessor.
	// Avoid allocating a memo table for selectors that cannot backtrack.
	linear := true
	for _, combinator := range selector.combinators {
		if combinator == ' ' || combinator == '~' {
			linear = false
			break
		}
	}
	if linear {
		current := candidate
		for index := len(selector.parts)-1; index > 0; index-- {
			if current == nil || current.Type != xhtml.ElementNode ||
				!matchesCSSCompound(current, selector.parts[index]) {
				return false
			}
			switch selector.combinators[index-1] {
			case '>':
				current = current.Parent
			case '+':
				current = previousElementSibling(current)
			default:
				return false
			}
		}
		return current == anchor
	}

	type matchState struct {
		node  *xhtml.Node
		index int
	}
	// Keep the common small backtracking cases in a fixed-size inline cache.
	// Promote to a map only when the selector explores more distinct states.
	const inlineMemoCapacity = 8
	var inlineStates [inlineMemoCapacity]matchState
	var inlineValues [inlineMemoCapacity]uint8
	inlineLen := 0
	var memo map[matchState]uint8

	getMemo := func(state matchState) uint8 {
		if memo != nil {
			return memo[state]
		}
		for i := 0; i < inlineLen; i++ {
			if inlineStates[i] == state {
				return inlineValues[i]
			}
		}
		return 0
	}
	setMemo := func(state matchState, value uint8) {
		if memo != nil {
			memo[state] = value
			return
		}
		if inlineLen < inlineMemoCapacity {
			inlineStates[inlineLen] = state
			inlineValues[inlineLen] = value
			inlineLen++
			return
		}
		memo = make(map[matchState]uint8, inlineMemoCapacity*2)
		for i := 0; i < inlineLen; i++ {
			memo[inlineStates[i]] = inlineValues[i]
		}
		memo[state] = value
	}

	var match func(*xhtml.Node, int) bool
	match = func(current *xhtml.Node, index int) bool {
		state := matchState{node: current, index: index}
		if cached := getMemo(state); cached != 0 {
			return cached == 2
		}

		matched := false
		// Part zero is the synthetic anchor placeholder, not a real
		// selector compound (the relative selector begins after the anchor).
		if index == 0 {
			matched = current == anchor
		} else if current != nil && current.Type == xhtml.ElementNode &&
			matchesCSSCompound(current, selector.parts[index]) {
			switch selector.combinators[index-1] {
			case '>':
				matched = match(current.Parent, index-1)
			case ' ':
				for ancestor := current.Parent; ancestor != nil; ancestor = ancestor.Parent {
					if ancestor == anchor {
						// A relative selector cannot satisfy an earlier compound
						// with an ancestor outside its :has() anchor.
						matched = index-1 == 0
						break
					}
					if ancestor.Type == xhtml.ElementNode && match(ancestor, index-1) {
						matched = true
						break
					}
				}
			case '+':
				matched = match(previousElementSibling(current), index-1)
			case '~':
				for sibling := previousElementSibling(current); sibling != nil; sibling = previousElementSibling(sibling) {
					if match(sibling, index-1) {
						matched = true
						break
					}
				}
			}
		}
		if matched {
			setMemo(state, 2)
		} else {
			setMemo(state, 1)
		}
		return matched
	}
	return match(candidate, len(selector.parts)-1)
}

func maxCSSSelectorListSpecificityFromRelative(source string) cssSpecificity {
	selectors, ok := parseCSSRelativeSelectorList(source)
	if !ok { return cssSpecificity{} }
	var maximum cssSpecificity
	for _, selector := range selectors {
		// The synthetic anchor compound is not part of :has() argument specificity.
		if specificity := selectorSpecificity(cssSelector{
			parts: selector.parts[1:], combinators: selector.combinators[1:],
		}); specificity.compare(maximum) > 0 {
			maximum = specificity
		}
	}
	return maximum
}

func computeNodeStyle(node *xhtml.Node, rules []cssRule) map[string]string {
	return computeNodeStyleCached(node, rules, make(map[*xhtml.Node]map[string]string))
}

// computeNodeStyleCached memoizes each ancestor's computed values for one
// style query. Cached maps are treated as immutable; child nodes copy inherited
// entries into their own map before applying declarations.
func computeNodeStyleCached(node *xhtml.Node, rules []cssRule, cache map[*xhtml.Node]map[string]string) map[string]string {
	if values, ok := cache[node]; ok {
		return values
	}
	// Start with the modeled initial values so CSS-wide `inherit` can
	// inherit a parent's computed initial value even when no declaration
	// explicitly set that property on the parent.
	values := make(map[string]string, len(initialCSSValues))
	for property, initial := range initialCSSValues {
		values[property] = initial
	}
	values["display"] = defaultDisplay(node.Data)
	if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
		parent := computeNodeStyleCached(node.Parent, rules, cache)
		for property, value := range parent {
			if isInheritedCSSProperty(property) { values[property] = value }
		}
	}
	// Custom properties inherit by default. If a local declaration becomes
	// invalid at computed-value time (including a dependency cycle), its
	// effective value is the inherited value, not an absent map entry.
	inheritedCustomProperties := make(map[string]string)
	for property, value := range values {
		if strings.HasPrefix(property, "--") { inheritedCustomProperties[property] = value }
	}
	candidates := make(map[string]cssCandidate)
	for _, rule := range rules {
		for _, selector := range rule.selectors {
			if !selector.matches(node) { continue }
			specificity := selectorSpecificity(selector)
			for property, declaration := range rule.declarations {
				applyCandidate(candidates, property, cssCandidate{value: declaration.value, important: declaration.important, specificity: specificity, order: rule.order})
			}
		}
	}
	if inline := attribute(node, "style"); inline != "" {
		for property, declaration := range parseCSSDeclarations(inline) {
			applyCandidate(candidates, property, cssCandidate{value: declaration.value, important: declaration.important, specificity: cssSpecificity{inline: 1}, order: int(^uint(0)>>1)})
		}
	}
	// Resolve custom properties before ordinary declarations so var() can
	// reference values declared on the same element regardless of map order.
	for property, candidate := range candidates {
		if strings.HasPrefix(property, "--") {
			applyCSSWideValue(values, node, property, candidate.value, rules, cache)
		}
	}
	customProperties := make(map[string]string)
	for property, value := range values {
		if strings.HasPrefix(property, "--") { customProperties[property] = value }
	}
	// CSS custom-property cycles are determined from the dependency graph,
	// including references inside fallback arguments. A fallback cannot break
	// a cycle between custom-property declarations.
	for property := range findCSSCustomPropertyCycles(customProperties) {
		delete(customProperties, property)
		if inherited, ok := inheritedCustomProperties[property]; ok {
			values[property] = inherited
		} else {
			delete(values, property)
		}
	}
	for property, value := range customProperties {
		resolved, ok := resolveCSSVariables(value, customProperties, nil)
		if !ok {
			if inherited, exists := inheritedCustomProperties[property]; exists {
				values[property] = inherited
			} else {
				delete(values, property)
			}
		} else {
			values[property] = resolved
		}
	}
	customProperties = make(map[string]string)
	for property, value := range values {
		if strings.HasPrefix(property, "--") { customProperties[property] = value }
	}
	for property, candidate := range candidates {
		if strings.HasPrefix(property, "--") { continue }
		value := candidate.value
		// CSS-wide keywords are recognized on the authored declaration, before
		// var() substitution. A keyword produced by substitution is ordinary
		// component-value data and makes the declaration invalid at computed-value
		// time; it must not acquire inherit/initial/unset semantics retroactively.
		if asciiLower(value) == "inherit" ||
			asciiLower(value) == "initial" ||
			asciiLower(value) == "unset" {
			applyCSSWideValue(values, node, property, value, rules, cache)
			continue
		}
		resolved, ok := resolveCSSVariables(value, customProperties, nil)
		if !ok { continue } // Invalid at computed-value time; retain modeled initial/inherited value.
		if asciiLower(resolved) == "inherit" ||
			asciiLower(resolved) == "initial" ||
			asciiLower(resolved) == "unset" {
			continue
		}
		values[property] = resolved
	}
	cache[node] = values
	return values
}




// findCSSCustomPropertyCycles returns every custom property participating in
// a dependency cycle. References in fallback arguments still form dependency
// edges, as required by CSS custom-property cycle detection.
func findCSSCustomPropertyCycles(custom map[string]string) map[string]bool {
	if len(custom) == 0 { return nil }

	var references map[string][]string
	for name, value := range custom {
		parsed := cssCustomPropertyReferences(value)
		// A dependency graph is a set of edges: repeated var() references to
		// one property do not change reachability or cycle membership. Drop
		// missing targets here as they cannot contribute graph edges.
		var dependencies []string
		var seen map[string]struct{}
		for _, dependency := range parsed {
			if _, exists := custom[dependency]; !exists { continue }
			if len(parsed) > 1 {
				if seen == nil { seen = make(map[string]struct{}, len(parsed)) }
				if _, duplicate := seen[dependency]; duplicate { continue }
				seen[dependency] = struct{}{}
			}
			dependencies = append(dependencies, dependency)
		}
		if len(dependencies) > 0 {
			if references == nil { references = make(map[string][]string, len(custom)) }
			references[name] = dependencies
		}
	}
	// Most computed styles have no custom-property references at all. Avoid
	// allocating traversal state for an empty dependency graph.
	if len(references) == 0 { return nil }

	type frame struct {
		name string
		next int
	}
	state := make(map[string]uint8, len(references))
	position := make(map[string]int, len(references))
	path := make([]string, 0, len(references))
	frames := make([]frame, 0, len(references))
	cycles := make(map[string]bool)

	// Use an explicit DFS stack so a long, valid dependency chain cannot
	// exhaust the goroutine stack.
	for root := range references {
		if state[root] != 0 { continue }
		state[root] = 1
		position[root] = len(path)
		path = append(path, root)
		frames = append(frames, frame{name: root})

		for len(frames) > 0 {
			top := &frames[len(frames)-1]
			dependencies := references[top.name]
			if top.next >= len(dependencies) {
				state[top.name] = 2
				delete(position, top.name)
				path = path[:len(path)-1]
				frames = frames[:len(frames)-1]
				continue
			}

			dependency := dependencies[top.next]
			top.next++
			switch state[dependency] {
			case 0:
				state[dependency] = 1
				position[dependency] = len(path)
				path = append(path, dependency)
				frames = append(frames, frame{name: dependency})
			case 1:
				for _, member := range path[position[dependency]:] {
					cycles[member] = true
				}
			}
		}
	}
	return cycles
}

// cssCustomPropertyReferences extracts var() references without interpreting
// quoted or escaped text. It scans inside fallback arguments as well.

func cssCustomPropertyReferences(value string) []string {
	var references []string
	for i := 0; i < len(value); {
		ch := value[i]
		if ch == '"' || ch == 39 {
			quote := ch
			i++
			for i < len(value) {
				ch = value[i]
				i++
				if ch == '\\' && i < len(value) { i++; continue }
				if ch == quote { break }
			}
			continue
		}
		open, isVar := findCSSVarFunctionOpen(value, i)
		if !isVar {
			if ch == '\\' {
				next := consumeCSSEscape(value, i)
				if next <= i+1 { break }
				i = next
			} else {
				i++
			}
			continue
		}

		start := open + 1
		end := findCSSFunctionEnd(value, open)
		if end < 0 { break }
		name, _, _ := splitCSSVarArguments(value[start:end])
		if decodedName, ok := decodeCSSCustomPropertyName(name); ok {
			references = append(references, decodedName)
		}
		// Continue scanning the function body so nested fallback references
		// also contribute dependency edges.
		i = start
	}
	return references
}

func applyCSSWideValue(values map[string]string, node *xhtml.Node, property, value string, rules []cssRule, cache map[*xhtml.Node]map[string]string) {
	switch {
	case asciiLower(value) == "inherit":
		if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
			if inherited, ok := computeNodeStyleCached(node.Parent, rules, cache)[property]; ok {
				values[property] = inherited
			} else { delete(values, property) }
		} else if strings.HasPrefix(property, "--") { delete(values, property) }
	case asciiLower(value) == "initial":
		if initial, ok := initialCSSValues[property]; ok { values[property] = initial } else { delete(values, property) }
	case asciiLower(value) == "unset":
		if isInheritedCSSProperty(property) {
			if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
				if inherited, ok := computeNodeStyleCached(node.Parent, rules, cache)[property]; ok { values[property] = inherited } else { delete(values, property) }
			} else if strings.HasPrefix(property, "--") { delete(values, property) }
		} else if initial, ok := initialCSSValues[property]; ok { values[property] = initial } else { delete(values, property) }
	default:
		values[property] = value
	}
}

// resolveCSSVariables substitutes var() references. The stack detects cycles
// while allowing a fallback to recover from a missing or cyclic reference.
func resolveCSSVariables(value string, custom map[string]string, stack map[string]bool) (string, bool) {
	cycle := false
	resolved, ok := resolveCSSVariablesWithCycle(value, custom, stack, &cycle, false)
	return resolved, ok && !cycle
}

// resolveCSSVariablesWithCycle shares cycle state across recursive custom-property
// evaluation. Once a cycle is encountered, no fallback inside that dependency
// chain may turn the cyclic value back into a valid value.
func resolveCSSVariablesWithCycle(value string, custom map[string]string, stack map[string]bool, cycle *bool, inCustomProperty bool) (string, bool) {
	var out strings.Builder
	for i := 0; i < len(value); {
		ch := value[i]
		// var() is not evaluated inside quoted strings or escaped identifiers.
		if ch == '"' || ch == 39 {
			quote := ch
			out.WriteByte(ch)
			i++
			for i < len(value) {
				ch = value[i]
				out.WriteByte(ch)
				i++
				if ch == '\\' && i < len(value) {
					out.WriteByte(value[i])
					i++
					continue
				}
				if ch == quote { break }
			}
			continue
		}
		open, isVar := findCSSVarFunctionOpen(value, i)
		if !isVar {
			if ch == '\\' {
				next := consumeCSSEscape(value, i)
				if next <= i+1 { return "", false }
				out.WriteString(value[i:next])
				i = next
			} else {
				out.WriteByte(ch)
				i++
			}
			continue
		}
		start := open + 1
		end := findCSSFunctionEnd(value, open)
		if end < 0 { return "", false }
		name, fallback, hasFallback := splitCSSVarArguments(value[start:end])
		decodedName, validName := decodeCSSCustomPropertyName(name)
		if !validName { return "", false }
		resolved, ok := resolveCSSCustomPropertyWithCycle(decodedName, custom, stack, cycle)
		if !ok && hasFallback && (!*cycle || !inCustomProperty) {
			// A cycle invalidates custom properties along the active chain. An
			// outer use-site fallback may recover, but a fallback inside one of
			// those custom-property values must not break the cycle.
			if *cycle { *cycle = false }
			resolved, ok = resolveCSSVariablesWithCycle(fallback, custom, stack, cycle, inCustomProperty)
		}
		if *cycle { return "", false }
		if !ok { return "", false }
		out.WriteString(resolved)
		i = end + 1
	}
	return out.String(), true
}

// isValidCSSCustomPropertyName validates the supported, unescaped subset of
// CSS dashed-ident names. Escape decoding is intentionally handled separately.
func isValidCSSCustomPropertyName(name string) bool {
	_, ok := decodeCSSCustomPropertyName(name)
	return ok
}

// decodeCSSCustomPropertyName applies the same CSS escape decoding and
// dashed-ident validation used when parsing custom-property declarations.
func decodeCSSCustomPropertyName(name string) (string, bool) {
	decoded, ok := decodeCSSIdentifier(name)
	if !ok || !strings.HasPrefix(decoded, "--") || len(decoded) <= 2 || !utf8.ValidString(decoded) {
		return "", false
	}
	first, firstSize := utf8.DecodeRuneInString(decoded[2:])
	if first == utf8.RuneError && firstSize == 1 || unicode.IsDigit(first) {
		return "", false
	}
	for _, r := range decoded[2+firstSize:] {
		if !isCSSNameChar(r) {
			return "", false
		}
	}
	return decoded, true
}

func isCSSNameByte(ch byte) bool {
	return ch >= 0x80 || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' ||
		ch >= '0' && ch <= '9' || ch == '-' || ch == '_' || ch == '\\'
}

// findCSSVarFunctionOpen consumes a CSS identifier at start and reports
// its opening parenthesis when the decoded function name is ASCII-insensitive
// "var". Escaped spellings such as v\\61r( are therefore recognized.
func findCSSVarFunctionOpen(source string, start int) (int, bool) {
	if start < 0 || start >= len(source) || isCSSNameByteBefore(source, start) {
		return -1, false
	}
	end := start
	for end < len(source) {
		if source[end] == '\\' {
			next := consumeCSSEscape(source, end)
			if next <= end+1 {
				return -1, false
			}
			end = next
			continue
		}
		r, size := utf8.DecodeRuneInString(source[end:])
		if r == utf8.RuneError && size == 1 {
			return -1, false
		}
		if !isCSSNameChar(r) {
			break
		}
		end += size
	}
	if end == start || end >= len(source) || source[end] != '(' {
		return -1, false
	}
	decoded, ok := decodeCSSIdentifier(source[start:end])
	if !ok || asciiLower(decoded) != "var" {
		return -1, false
	}
	return end, true
}

// isCSSNameByteBefore reports whether the byte immediately before index is
// part of the same CSS identifier. Escaped punctuation is an identifier byte
// too, and consecutive backslashes determine whether that byte is escaped.
func isCSSNameByteBefore(source string, index int) bool {
	if index <= 0 {
		return false
	}
	if isCSSNameByte(source[index-1]) {
		return true
	}
	backslashes := 0
	for i := index - 2; i >= 0 && source[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func splitCSSVarArguments(argument string) (name, fallback string, hasFallback bool) {
	// Track the innermost simple block, not independent delimiter counts:
	// a crossed closer must not expose a comma still inside an outer block.
	stack := make([]byte, 0, 4)
	quote := byte(0)
	for i := 0; i < len(argument); i++ {
		ch := argument[i]
		if ch == '\\' {
			next := consumeCSSEscape(argument, i)
			if next <= i+1 {
				return trimCSSWhitespace(argument), "", false
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				return trimCSSWhitespace(argument), "", false
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 {
				continue
			}
			opening := stack[len(stack)-1]
			matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
			if matches {
				stack = stack[:len(stack)-1]
			}
		case ',':
			if len(stack) == 0 {
				return trimCSSWhitespace(argument[:i]), trimCSSWhitespace(argument[i+1:]), true
			}
		}
	}
	return trimCSSWhitespace(argument), "", false
}

func resolveCSSCustomProperty(name string, custom map[string]string, stack map[string]bool) (string, bool) {
	cycle := false
	resolved, ok := resolveCSSCustomPropertyWithCycle(name, custom, stack, &cycle)
	return resolved, ok && !cycle
}

func resolveCSSCustomPropertyWithCycle(name string, custom map[string]string, stack map[string]bool, cycle *bool) (string, bool) {
	value, ok := custom[name]
	if !ok { return "", false }
	if stack[name] {
		*cycle = true
		return "", false
	}
	if stack == nil { stack = make(map[string]bool) }
	stack[name] = true
	resolved, valid := resolveCSSVariablesWithCycle(value, custom, stack, cycle, true)
	delete(stack, name)
	return resolved, valid && !*cycle
}

func applyCandidate(candidates map[string]cssCandidate, property string, next cssCandidate) {
	current, exists := candidates[property]
	if !exists || next.important && !current.important ||
		next.important == current.important && (next.specificity.compare(current.specificity) > 0 ||
			next.specificity.compare(current.specificity) == 0 && next.order >= current.order) {
		candidates[property] = next
	}
}

func defaultDisplay(tag string) string {
	switch tag {
	case "html", "body", "address", "article", "aside", "blockquote", "div", "dl", "fieldset", "figcaption", "figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hr", "main", "nav", "ol", "p", "pre", "section", "table", "ul":
		return "block"
	case "li": return "list-item"
	case "head", "script", "style", "title", "meta", "link", "template": return "none"
	case "strong", "b": return "inline"
	default: return "inline"
	}
}

// splitCSSWhitespace separates component values only at top-level CSS whitespace.
// Whitespace inside functions, brackets, braces, strings, or escaped identifiers
// remains part of the current token.
// trimCSSWhitespace trims only CSS whitespace (space, tab, LF, CR, and FF).
// Unicode whitespace such as NBSP remains part of the authored token.
func trimCSSWhitespace(value string) string {
	return strings.Trim(value, " \t\n\r\f")
}

func splitCSSWhitespace(source string) []string {
	var parts []string
	start := -1
	// Keep whitespace inside the innermost simple block, even when a
	// mismatched closer appears before the matching outer delimiter.
	stack := make([]byte, 0, 4)
	var quote byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			if ch == '\\' {
				i = consumeCSSEscape(source, i) - 1
			} else if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '\\' {
			if start < 0 { start = i }
			i = consumeCSSEscape(source, i) - 1
			continue
		}
		if ch == '"' || ch == '\'' {
			if start < 0 { start = i }
			quote = ch
			continue
		}
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) > 0 {
				opening := stack[len(stack)-1]
				matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
				if matches { stack = stack[:len(stack)-1] }
			}
		}
		if isCSSWhitespace(ch) && len(stack) == 0 {
			if start >= 0 {
				parts = append(parts, source[start:i])
				start = -1
			}
			continue
		}
		if start < 0 { start = i }
	}
	if start >= 0 { parts = append(parts, source[start:]) }
	return parts
}

// expandCSSDeclaration expands the supported box-model shorthand subset.
func expandCSSDeclaration(property, value string) map[string]string {
	parts := splitCSSWhitespace(value)
	if property == "margin" || property == "padding" || property == "border-width" {
		if len(parts) < 1 || len(parts) > 4 { return map[string]string{property:value} }
		top, right, bottom, left := parts[0], parts[0], parts[0], parts[0]
		if len(parts) > 1 { right, left = parts[1], parts[1] }
		if len(parts) > 2 { bottom = parts[2] }
		if len(parts) > 3 { left = parts[3] }
		prefix, suffix := property, ""
		if property == "border-width" { prefix, suffix = "border", "-width" }
		return map[string]string{prefix+"-top"+suffix:top, prefix+"-right"+suffix:right,
			prefix+"-bottom"+suffix:bottom, prefix+"-left"+suffix:left}
	}
	if property == "overflow" {
		if len(parts) < 1 || len(parts) > 2 { return map[string]string{property:value} }
		x, y := parts[0], parts[0]
		if len(parts) == 2 { y = parts[1] }
		return map[string]string{"overflow-x": x, "overflow-y": y, property: value}
	}
	if property == "border" {
		for _, part := range parts {
			if _, ok := layoutLengthValue(part); ok {
				return map[string]string{"border-top-width":part,"border-right-width":part,
					"border-bottom-width":part,"border-left-width":part}
			}
		}
	}
	return map[string]string{property:value}
}

// ParseInlineStyle parses a style attribute into normalized property/value pairs.
func ParseInlineStyle(source string) map[string]string {
	declarations := parseCSSDeclarations(source)
	result := make(map[string]string, len(declarations))
	for property, declaration := range declarations {
		value := declaration.value
		if declaration.important { value += " !important" }
		result[property] = value
	}
	return result
}

// CSSNumber parses a unitless numeric CSS value.
func CSSNumber(value string) (float64, bool) {
	number, err := strconv.ParseFloat(trimCSSWhitespace(value), 64)
	return number, err == nil
}
