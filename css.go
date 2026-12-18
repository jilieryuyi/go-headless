package goheadless

import (
	"errors"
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
	value, ok := s.values[strings.ToLower(strings.TrimSpace(property))]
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
type cssCandidate struct { value string; important bool; specificity int; order int }

var inheritedCSSProperties = map[string]bool{
	"color": true, "font-family": true, "font-size": true, "font-style": true,
	"font-weight": true, "line-height": true, "text-align": true, "text-indent": true,
	"text-transform": true, "visibility": true, "white-space": true,
	"letter-spacing": true, "word-spacing": true,
}

// ComputedStyle returns the computed style of the first element matching selector.
// Styles are collected from embedded style elements and the element's style attribute.
func (d *Document) ComputedStyle(selector string) (ComputedStyle, error) {
	if d == nil || d.root == nil { return ComputedStyle{}, errors.New("goheadless: document is not initialized") }
	node := findCSSMatch(d.root, strings.TrimSpace(selector))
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
		header := strings.TrimSpace(source[:open])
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
		declarations := parseCSSDeclarations(body)
		if len(selectors) == 0 || len(declarations) == 0 {
			continue
		}
		rules = append(rules, cssRule{selectors: selectors, declarations: declarations, order: order})
		order++
	}
	return rules
}

func findCSSBlockStart(source string) int {
	var quote byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			i = consumeCSSEscape(source, i) - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// An unescaped newline terminates an invalid CSS string. Reset
				// quote state so later rules and block delimiters remain visible.
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		if ch == '{' { return i }
	}
	return -1
}

func findCSSBlockEnd(source string, open int) int {
	depth := 0
	var quote byte
	for i := open; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			i = consumeCSSEscape(source, i) - 1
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
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '{': depth++
		case '}':
			depth--
			if depth == 0 { return i }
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
			result.WriteByte(' ')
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
	// Comments are removed before token boundaries are interpreted. The
	// comment stripper preserves quoted strings and replaces comments with
	// whitespace so adjacent identifiers cannot accidentally merge.
	source = stripCSSComments(source)
	result := make(map[string]cssDeclaration)
	for _, item := range splitCSS(source, ';') {
		colon := findCSSDeclarationColon(item)
		if colon < 1 { continue }
		rawProperty := strings.TrimSpace(item[:colon])
		property, decoded := decodeCSSIdentifier(rawProperty)
		property = strings.ToLower(property)
		value := strings.TrimSpace(item[colon+1:])
		if !decoded || !validDecodedCSSPropertyName(property) || value == "" { continue }
		important := false
		if index := findCSSImportantSuffix(value); index >= 0 {
			value, important = strings.TrimSpace(value[:index]), true
		}
		if value != "" && validCSSDeclarationValue(value) && validCSSPropertyValue(property, value) {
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
	parenDepth, bracketDepth, braceDepth := 0, 0, 0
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
		case '(': parenDepth++
		case ')': if parenDepth > 0 { parenDepth-- }
		case '[': bracketDepth++
		case ']': if bracketDepth > 0 { bracketDepth-- }
		case '{': braceDepth++
		case '}': if braceDepth > 0 { braceDepth-- }
		case '!':
			if parenDepth == 0 && bracketDepth == 0 && braceDepth == 0 { candidate = i }
		}
	}
	if candidate >= 0 && strings.EqualFold(strings.TrimSpace(value[candidate+1:]), "important") {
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

func validCSSPropertyValue(property, value string) bool {
	if property != "overflow" && property != "overflow-x" && property != "overflow-y" {
		return true
	}
	parts := strings.Fields(value)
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
		switch strings.ToLower(part) {
		case "visible", "hidden", "clip", "scroll", "auto", "inherit", "initial", "unset":
		default:
			return false
		}
	}
	if len(parts) == 2 {
		for _, part := range parts {
			switch strings.ToLower(part) {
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
	parenDepth, bracketDepth, braceDepth := 0, 0, 0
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
		case '(': parenDepth++
		case ')': if parenDepth > 0 { parenDepth-- }
		case '[': bracketDepth++
		case ']': if bracketDepth > 0 { bracketDepth-- }
		case '{': braceDepth++
		case '}': if braceDepth > 0 { braceDepth-- }
		case ':':
			if parenDepth == 0 && bracketDepth == 0 && braceDepth == 0 { return i }
		}
	}
	return -1
}

func splitCSS(source string, delimiter byte) []string {
	var parts []string
	start := 0
	parenDepth, bracketDepth, braceDepth := 0, 0, 0
	var quote byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			if ch == '\\' { i = consumeCSSEscape(source, i) - 1 } else if ch == quote { quote = 0
			} else if (ch == '\n' || ch == '\r' || ch == '\f') && delimiter == ';' {
				// CSS strings cannot contain an unescaped newline. Treat it as a
				// recovery boundary so following declarations can still be parsed.
				parts = append(parts, strings.TrimSpace(source[start:i]))
				start = i + 1
				quote = 0
				parenDepth, bracketDepth, braceDepth = 0, 0, 0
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
		case '(': parenDepth++
		case ')': if parenDepth > 0 { parenDepth-- }
		case '[': bracketDepth++
		case ']': if bracketDepth > 0 { bracketDepth-- }
		case '{': braceDepth++
		case '}': if braceDepth > 0 { braceDepth-- }
		default:
			if ch == delimiter && parenDepth == 0 && bracketDepth == 0 && braceDepth == 0 {
				parts = append(parts, strings.TrimSpace(source[start:i]))
				start = i + 1
			} else if ch == ';' && delimiter == ';' && (parenDepth > 0 || bracketDepth > 0 || braceDepth > 0) && looksLikeCSSDeclaration(source[i+1:]) && !hasCSSComponentCloser(source[i+1:], parenDepth, bracketDepth, braceDepth) {
				// An unclosed component value is malformed. If the text after a
				// semicolon starts a declaration, treat it as a recovery boundary.
				parts = append(parts, strings.TrimSpace(source[start:i]))
				start = i + 1
				parenDepth, bracketDepth, braceDepth = 0, 0, 0
			}
		}
	}
	return append(parts, strings.TrimSpace(source[start:]))
}



func hasCSSComponentCloser(source string, parenDepth, bracketDepth, braceDepth int) bool {
	var quote byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			if ch == '\\' { i = consumeCSSEscape(source, i) - 1 } else if ch == quote { quote = 0 }
			continue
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
		case '(': parenDepth++
		case ')': if parenDepth > 0 { parenDepth-- }
		case '[': bracketDepth++
		case ']': if bracketDepth > 0 { bracketDepth-- }
		case '{': braceDepth++
		case '}': if braceDepth > 0 { braceDepth-- }
		}
		if parenDepth == 0 && bracketDepth == 0 && braceDepth == 0 { return true }
	}
	return false
}

func looksLikeCSSDeclaration(source string) bool {
	colon := strings.IndexByte(source, ':')
	if colon < 1 { return false }
	property := strings.TrimSpace(source[:colon])
	return validCSSPropertyName(property)
}

func parseSelectorList(source string) []cssSelector {
	var selectors []cssSelector
	for _, raw := range splitCSS(source, ',') {
		tokens, ok := tokenizeCSSSelector(strings.TrimSpace(raw))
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

// tokenizeCSSSelector separates unescaped combinators and whitespace while
// keeping complete CSS escapes inside the current compound selector.
func tokenizeCSSSelector(source string) ([]string, bool) {
 var tokens []string
 var current strings.Builder
 var quote byte
 bracketDepth := 0
 flush := func() { if current.Len() > 0 { tokens = append(tokens, current.String()); current.Reset() } }
 for i := 0; i < len(source); i++ {
  ch := source[i]
  if ch == '\\' { next := consumeCSSEscape(source, i); if next <= i+1 || next > len(source) { return nil, false }; current.WriteString(source[i:next]); i = next-1; continue }
  if quote != 0 { current.WriteByte(ch); if ch == quote { quote = 0 }; continue }
  if bracketDepth > 0 && (ch == '"' || ch == '\'') { quote = ch; current.WriteByte(ch); continue }
  if ch == '[' { bracketDepth++; current.WriteByte(ch); continue }
  if ch == ']' { bracketDepth--; if bracketDepth < 0 { return nil, false }; current.WriteByte(ch); continue }
  if bracketDepth == 0 && isCSSWhitespace(ch) { flush(); continue }
  if bracketDepth == 0 && (ch == '>' || ch == '+' || ch == '~') { flush(); tokens = append(tokens, string(ch)); continue }
  current.WriteByte(ch)
 }
 if quote != 0 || bracketDepth != 0 { return nil, false }
 flush()
 return tokens, true
}
func normalizeCSSCompound(source string) (string, bool) {
 if source == "*" { return source, true }
 if strings.HasPrefix(source, "*") { source = source[1:]; if source == "" { return "*", true }; if source[0] != '#' && source[0] != '.' && source[0] != '[' { return "", false } }
 var result strings.Builder
 for i := 0; i < len(source); {
  if source[i] == '[' {
   end := strings.IndexByte(source[i+1:], ']'); if end < 0 { return "", false }; end += i+1
   normalized, ok := normalizeCSSAttributeSelector(source[i+1:end]); if !ok { return "", false }
   result.WriteByte('['); result.WriteString(normalized); result.WriteByte(']'); i = end+1; continue
  }
  if source[i] == '#' || source[i] == '.' {
   kind := source[i]; i++; start := i
   for i < len(source) && source[i] != '#' && source[i] != '.' && source[i] != '[' {
    if source[i] == '\\' { next := consumeCSSEscape(source, i); if next <= i+1 || next > len(source) { return "", false }; i = next } else { i++ }
   }
   raw := source[start:i]; name, ok := decodeCSSIdentifier(raw)
   if !ok || !validCSSSelectorName(raw) { return "", false }
   result.WriteByte(kind); result.WriteString(encodeCSSSelectorName(name)); continue
  }
  start := i
  for i < len(source) && source[i] != '#' && source[i] != '.' && source[i] != '[' {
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
	if operator == "" { return strings.ToLower(decoded), true }
	normalized := strings.ToLower(decoded) + operator + value
	if flag != "" { normalized += " " + flag }
	return normalized, true
}

// parseCSSAttributeSelector parses quoted attribute values and optional i/s flags.
func parseCSSAttributeSelector(source string) (name, operator, value, flag string, ok bool) {
	source = strings.TrimSpace(source)
	if source == "" { return "", "", "", "", false }
	var quote byte
	operatorAt := -1
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			if ch == '\\' { i = consumeCSSEscape(source, i)-1; continue }
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		if (ch == '~' || ch == '|' || ch == '^' || ch == '
func encodeCSSSelectorName(name string) string {
	// Use private-use marker pairs that cannot be confused with the selector's
	// structural '#' and '.' delimiters. Escape the marker itself so this
	// representation remains reversible for arbitrary DOM identifier text.
	const marker, hashMarker, dotMarker = '\uE000', '\uE001', '\uE002'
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
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}

func decodeCSSSelectorName(name string) string {
	const marker, hashMarker, dotMarker = '\uE000', '\uE001', '\uE002'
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
	if len(s.parts) == 0 || len(s.combinators) != len(s.parts)-1 ||
		!matchesCSSCompound(node, s.parts[len(s.parts)-1]) { return false }
	current := node
	for index := len(s.parts)-2; index >= 0; index-- {
		combinator := s.combinators[index]
		switch combinator {
		case '>':
			current = current.Parent
			if current == nil || current.Type != xhtml.ElementNode || !matchesCSSCompound(current, s.parts[index]) { return false }
		case ' ':
			current = current.Parent
			for current != nil && (current.Type != xhtml.ElementNode || !matchesCSSCompound(current, s.parts[index])) {
				current = current.Parent
			}
			if current == nil { return false }
		case '+':
			current = previousElementSibling(current)
			if current == nil || !matchesCSSCompound(current, s.parts[index]) { return false }
		case '~':
			current = previousElementSibling(current)
			for current != nil && !matchesCSSCompound(current, s.parts[index]) {
				current = previousElementSibling(current)
			}
			if current == nil { return false }
		default:
			return false
		}
	}
	return true
}

func previousElementSibling(node *xhtml.Node) *xhtml.Node {
	if node == nil { return nil }
	for sibling := node.PrevSibling; sibling != nil; sibling = sibling.PrevSibling {
		if sibling.Type == xhtml.ElementNode { return sibling }
	}
	return nil
}

func matchesCSSCompound(node *xhtml.Node, selector string) bool {
 if node == nil || node.Type != xhtml.ElementNode || selector == "" { return false }
 i := 0
 if selector[0] != '#' && selector[0] != '.' && selector[0] != '[' {
  start := i
  for i < len(selector) && selector[i] != '#' && selector[i] != '.' && selector[i] != '[' { i++ }
  if !strings.EqualFold(node.Data, decodeCSSSelectorName(selector[start:i])) { return false }
 }
 for i < len(selector) {
  switch selector[i] {
  case '#', '.':
   kind := selector[i]; i++; start := i
   for i < len(selector) && selector[i] != '#' && selector[i] != '.' && selector[i] != '[' { i++ }
   value := decodeCSSSelectorName(selector[start:i]); if value == "" { return false }
   if kind == '#' && attribute(node, "id") != value { return false }
   if kind == '.' { found := false; for _, className := range strings.Fields(attribute(node, "class")) { if className == value { found = true; break } }; if !found { return false } }
  case '[':
   end := strings.IndexByte(selector[i+1:], ']'); if end < 0 { return false }; end += i+1
   if !matchesCSSAttributeSelector(node, selector[i+1:end]) { return false }; i = end+1
  default: return false
  }
 }
 return true
}

func matchesCSSAttributeSelector(node *xhtml.Node, selector string) bool {
	name, operator, rawValue, flag, ok := parseCSSAttributeSelector(selector)
	if !ok { return false }
	expected := ""
	if operator != "" { expected = rawValue[1:len(rawValue)-1] }
	for _, attr := range node.Attr {
		if !strings.EqualFold(attr.Key, name) { continue }
		actual := attr.Val
		if flag == "i" { actual, expected = asciiLower(actual), asciiLower(expected) }
		switch operator {
		case "": return true
		case "=": return actual == expected
		case "~=":
			for _, token := range strings.Fields(actual) { if token == expected { return true } }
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
func selectorSpecificity(selector cssSelector) int {
 score := 0
 for _, part := range selector.parts {
  inAttribute := false
  for i := 0; i < len(part); i++ {
   switch part[i] {
   case '[': if !inAttribute { score += 10 }; inAttribute = true
   case ']': inAttribute = false
   case '#': if !inAttribute { score += 100 }
   case '.': if !inAttribute { score += 10 }
   default: if !inAttribute && i == 0 && part != "*" && part[0] != '*' { score++ }
   }
  }
 }
 return score
}
func computeNodeStyle(node *xhtml.Node, rules []cssRule) map[string]string {
	values := map[string]string{
		"display": defaultDisplay(node.Data), "color": "black", "font-family": "serif",
		"font-size": "16px", "font-style": "normal", "font-weight": "normal",
		"line-height": "normal", "visibility": "visible",
	}
	if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
		parent := computeNodeStyle(node.Parent, rules)
		for property := range inheritedCSSProperties { if value, ok := parent[property]; ok { values[property] = value } }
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
			applyCandidate(candidates, property, cssCandidate{value: declaration.value, important: declaration.important, specificity: 1000, order: int(^uint(0)>>1)})
		}
	}
	for property, candidate := range candidates {
		switch candidate.value {
		case "inherit":
			if node.Parent != nil && node.Parent.Type == xhtml.ElementNode { values[property] = computeNodeStyle(node.Parent, rules)[property] }
		case "initial":
			delete(values, property)
		case "unset":
			// CSS-wide unset behaves as inherit for inherited properties and
			// as initial for non-inherited properties.
			if !inheritedCSSProperties[property] { delete(values, property) }
		default:
			values[property] = candidate.value
		}
	}
	return values
}

func applyCandidate(candidates map[string]cssCandidate, property string, next cssCandidate) {
	current, exists := candidates[property]
	if !exists || next.important && !current.important ||
		next.important == current.important && (next.specificity > current.specificity ||
			next.specificity == current.specificity && next.order >= current.order) {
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

// expandCSSDeclaration expands the supported box-model shorthand subset.
func expandCSSDeclaration(property, value string) map[string]string {
	parts := strings.Fields(value)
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
	number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return number, err == nil
}
 || ch == '*') && i+1 < len(source) && source[i+1] == '=' { operatorAt = i; break }
		if ch == '=' { operatorAt = i; break }
	}
	if operatorAt < 0 {
		name = strings.TrimSpace(source)
		_, valid := decodeCSSIdentifier(name)
		return name, "", "", "", valid && validCSSSelectorName(name)
	}
	name = strings.TrimSpace(source[:operatorAt])
	operator = source[operatorAt:operatorAt+1]
	if operator != "=" { operator += "=" }
	valuePart := strings.TrimSpace(source[operatorAt+len(operator):])
	if len(valuePart) < 2 || (valuePart[0] != '"' && valuePart[0] != '\'') { return "", "", "", "", false }
	quote = valuePart[0]
	end := -1
	for i := 1; i < len(valuePart); i++ {
		if valuePart[i] == '\\' { i = consumeCSSEscape(valuePart, i)-1; continue }
		if valuePart[i] == quote { end = i; break }
		if valuePart[i] == '\n' || valuePart[i] == '\r' || valuePart[i] == '\f' { return "", "", "", "", false }
	}
	if end < 0 || strings.ContainsAny(valuePart[1:end], "[]") { return "", "", "", "", false }
	value = valuePart[:end+1]
	suffix := strings.Fields(valuePart[end+1:])
	if len(suffix) > 1 { return "", "", "", "", false }
	if len(suffix) == 1 {
		flag = strings.ToLower(suffix[0])
		if flag != "i" && flag != "s" { return "", "", "", "", false }
	}
	if _, valid := decodeCSSIdentifier(name); !valid || !validCSSSelectorName(name) { return "", "", "", "", false }
	return name, operator, value, flag, true
}
func encodeCSSSelectorName(name string) string {
	// Use private-use marker pairs that cannot be confused with the selector's
	// structural '#' and '.' delimiters. Escape the marker itself so this
	// representation remains reversible for arbitrary DOM identifier text.
	const marker, hashMarker, dotMarker = '\uE000', '\uE001', '\uE002'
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
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}

func decodeCSSSelectorName(name string) string {
	const marker, hashMarker, dotMarker = '\uE000', '\uE001', '\uE002'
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
	if len(s.parts) == 0 || len(s.combinators) != len(s.parts)-1 ||
		!matchesCSSCompound(node, s.parts[len(s.parts)-1]) { return false }
	current := node
	for index := len(s.parts)-2; index >= 0; index-- {
		combinator := s.combinators[index]
		switch combinator {
		case '>':
			current = current.Parent
			if current == nil || current.Type != xhtml.ElementNode || !matchesCSSCompound(current, s.parts[index]) { return false }
		case ' ':
			current = current.Parent
			for current != nil && (current.Type != xhtml.ElementNode || !matchesCSSCompound(current, s.parts[index])) {
				current = current.Parent
			}
			if current == nil { return false }
		case '+':
			current = previousElementSibling(current)
			if current == nil || !matchesCSSCompound(current, s.parts[index]) { return false }
		case '~':
			current = previousElementSibling(current)
			for current != nil && !matchesCSSCompound(current, s.parts[index]) {
				current = previousElementSibling(current)
			}
			if current == nil { return false }
		default:
			return false
		}
	}
	return true
}

func previousElementSibling(node *xhtml.Node) *xhtml.Node {
	if node == nil { return nil }
	for sibling := node.PrevSibling; sibling != nil; sibling = sibling.PrevSibling {
		if sibling.Type == xhtml.ElementNode { return sibling }
	}
	return nil
}

func matchesCSSCompound(node *xhtml.Node, selector string) bool {
 if node == nil || node.Type != xhtml.ElementNode || selector == "" { return false }
 i := 0
 if selector[0] != '#' && selector[0] != '.' && selector[0] != '[' {
  start := i
  for i < len(selector) && selector[i] != '#' && selector[i] != '.' && selector[i] != '[' { i++ }
  if !strings.EqualFold(node.Data, decodeCSSSelectorName(selector[start:i])) { return false }
 }
 for i < len(selector) {
  switch selector[i] {
  case '#', '.':
   kind := selector[i]; i++; start := i
   for i < len(selector) && selector[i] != '#' && selector[i] != '.' && selector[i] != '[' { i++ }
   value := decodeCSSSelectorName(selector[start:i]); if value == "" { return false }
   if kind == '#' && attribute(node, "id") != value { return false }
   if kind == '.' { found := false; for _, className := range strings.Fields(attribute(node, "class")) { if className == value { found = true; break } }; if !found { return false } }
  case '[':
   end := strings.IndexByte(selector[i+1:], ']'); if end < 0 { return false }; end += i+1
   if !matchesCSSAttributeSelector(node, selector[i+1:end]) { return false }; i = end+1
  default: return false
  }
 }
 return true
}

func matchesCSSAttributeSelector(node *xhtml.Node, selector string) bool {
 name, expected, hasValue := selector, "", false
 if index := strings.IndexByte(selector, '='); index >= 0 {
  name, expected, hasValue = selector[:index], selector[index+1:], true
  if len(expected) < 2 { return false }; expected = expected[1:len(expected)-1]
 }
 name = strings.ToLower(strings.TrimSpace(name))
 for _, attr := range node.Attr { if strings.EqualFold(attr.Key, name) { return !hasValue || attr.Val == expected } }
 return false
}
func selectorSpecificity(selector cssSelector) int {
 score := 0
 for _, part := range selector.parts {
  inAttribute := false
  for i := 0; i < len(part); i++ {
   switch part[i] {
   case '[': if !inAttribute { score += 10 }; inAttribute = true
   case ']': inAttribute = false
   case '#': if !inAttribute { score += 100 }
   case '.': if !inAttribute { score += 10 }
   default: if !inAttribute && i == 0 && part != "*" && part[0] != '*' { score++ }
   }
  }
 }
 return score
}
func computeNodeStyle(node *xhtml.Node, rules []cssRule) map[string]string {
	values := map[string]string{
		"display": defaultDisplay(node.Data), "color": "black", "font-family": "serif",
		"font-size": "16px", "font-style": "normal", "font-weight": "normal",
		"line-height": "normal", "visibility": "visible",
	}
	if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
		parent := computeNodeStyle(node.Parent, rules)
		for property := range inheritedCSSProperties { if value, ok := parent[property]; ok { values[property] = value } }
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
			applyCandidate(candidates, property, cssCandidate{value: declaration.value, important: declaration.important, specificity: 1000, order: int(^uint(0)>>1)})
		}
	}
	for property, candidate := range candidates {
		switch candidate.value {
		case "inherit":
			if node.Parent != nil && node.Parent.Type == xhtml.ElementNode { values[property] = computeNodeStyle(node.Parent, rules)[property] }
		case "initial":
			delete(values, property)
		case "unset":
			// CSS-wide unset behaves as inherit for inherited properties and
			// as initial for non-inherited properties.
			if !inheritedCSSProperties[property] { delete(values, property) }
		default:
			values[property] = candidate.value
		}
	}
	return values
}

func applyCandidate(candidates map[string]cssCandidate, property string, next cssCandidate) {
	current, exists := candidates[property]
	if !exists || next.important && !current.important ||
		next.important == current.important && (next.specificity > current.specificity ||
			next.specificity == current.specificity && next.order >= current.order) {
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

// expandCSSDeclaration expands the supported box-model shorthand subset.
func expandCSSDeclaration(property, value string) map[string]string {
	parts := strings.Fields(value)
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
	number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	return number, err == nil
}
