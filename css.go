package goheadless

import (
	"context"
	"errors"
	"math"
	"math/big"
	neturl "net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/bidi"
)

// ComputedStyle contains the supported, cascaded CSS property values for an element.
// It is intentionally a small CSS subset, not a complete CSSOM implementation.
type ComputedStyle struct{ values map[string]string }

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
	for key, value := range s.values {
		result[key] = value
	}
	return result
}

type cssDeclaration struct {
	value     string
	important bool
	order     int
}
type cssSelector struct {
	parts            []string
	combinators      []byte
	namespaces       map[string]string
	defaultNamespace *string
}
type cssRule struct {
	selectors        []cssSelector
	declarations     map[string]cssDeclaration
	order            int
	media            string
	supports         []string
	namespaces       map[string]string
	defaultNamespace *string
	sourceURL        *neturl.URL
}
type cssSpecificity struct {
	inline  int
	ids     int
	classes int
	types   int
}

func (s cssSpecificity) compare(other cssSpecificity) int {
	if s.inline != other.inline {
		if s.inline < other.inline {
			return -1
		}
		return 1
	}
	if s.ids != other.ids {
		if s.ids < other.ids {
			return -1
		}
		return 1
	}
	if s.classes != other.classes {
		if s.classes < other.classes {
			return -1
		}
		return 1
	}
	if s.types != other.types {
		if s.types < other.types {
			return -1
		}
		return 1
	}
	return 0
}

type cssCandidate struct {
	value            string
	important        bool
	specificity      cssSpecificity
	order            int
	declarationOrder int
	sourceURL        *neturl.URL
}

// initialCSSValues contains initial values for the CSS properties whose
// defaults are modeled by this package. Unknown properties remain absent.
var initialCSSValues = map[string]string{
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

var inheritedCSSProperties = map[string]bool{
	"direction": true, "color": true, "font-family": true, "font-size": true, "font-style": true,
	"font-weight": true, "font-stretch": true, "font-optical-sizing": true, "font-variation-settings": true, "font-kerning": true, "line-height": true, "text-align": true, "text-indent": true,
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
// Because Document has no viewport, viewport-dependent @media rules are excluded;
// use Layout with explicit viewport dimensions to evaluate those rules.
func (d *Document) ComputedStyle(selector string) (ComputedStyle, error) {
	if d == nil || d.root == nil {
		return ComputedStyle{}, errors.New("goheadless: document is not initialized")
	}
	node := findCSSMatch(d.root, trimCSSWhitespace(selector))
	if node == nil {
		return ComputedStyle{}, errors.New("goheadless: selector did not match an element")
	}
	return ComputedStyle{values: computeNodeStyle(node, collectCSSRules(d))}, nil
}

func findCSSMatch(root *xhtml.Node, selector string) *xhtml.Node {
	if selector == "" {
		return nil
	}
	selectors, valid := parseCSSUnforgivingSelectorList(selector)
	if !valid {
		return nil
	}
	var found *xhtml.Node
	walk(root, func(node *xhtml.Node) {
		if found != nil || node.Type != xhtml.ElementNode {
			return
		}
		for _, candidate := range selectors {
			if candidate.matches(node) {
				found = node
				return
			}
		}
	})
	return found
}

func collectCSSRules(document *Document, viewport ...int) []cssRule {
	if document == nil || document.root == nil {
		return nil
	}
	var rules []cssRule
	externalSources, parsedStylesheets, stylesheetBaseURLs := document.stylesheetResourcesSnapshot()
	walk(document.root, func(node *xhtml.Node) {
		if node.Type != xhtml.ElementNode || isInsideHTMLTemplate(node) {
			return
		}
		switch node.Data {
		case "style":
			if parsed, ok := parsedStylesheets[node]; ok {
				for _, rule := range parsed {
					rule.order += len(rules)
					rules = append(rules, rule)
				}
			} else {
				var source strings.Builder
				for child := node.FirstChild; child != nil; child = child.NextSibling {
					if child.Type == xhtml.TextNode {
						source.WriteString(child.Data)
					}
				}
				rules = append(rules, parseCSS(source.String(), len(rules))...)
			}
		case "link":
			baseURL := stylesheetBaseURLs[node]
			if parsed, ok := parsedStylesheets[node]; ok {
				for _, rule := range parsed {
					rule.order += len(rules)
					if rule.sourceURL == nil {
						rule.sourceURL = cloneURL(baseURL)
					}
					rules = append(rules, rule)
				}
			} else if source, ok := externalSources[node]; ok {
				parsedRules := parseCSS(source, len(rules))
				for index := range parsedRules {
					parsedRules[index].sourceURL = cloneURL(baseURL)
				}
				rules = append(rules, parsedRules...)
			}
		}
	})
	// Document.ComputedStyle has no viewport parameter, so it deliberately
	// excludes viewport-dependent rules. Layout supplies its concrete viewport
	// and receives only rules whose media conditions match it.
	width, height := 0, 0
	if len(viewport) >= 2 {
		width, height = viewport[0], viewport[1]
	}
	filtered := rules[:0]
	for _, rule := range rules {
		if cssConditionsApply(rule.media, rule.supports, width, height) {
			filtered = append(filtered, rule)
		}
	}
	return filtered
}

// cssConditionsApply is the shared fail-closed evaluator for conditional CSS
// rules. It is used by both ordinary style rules and @font-face resource
// discovery/registration so the same media and supports conditions have the
// same meaning throughout the rendering pipeline.
func cssConditionsApply(media string, supports []string, width, height int) bool {
	if media != "" && (width <= 0 || height <= 0 || !stylesheetMediaAppliesForViewport(media, width, height)) {
		return false
	}
	for _, condition := range supports {
		if !cssSupportsConditionApplies(condition) {
			return false
		}
	}
	return true
}

// cssSupportsConditionApplies evaluates the supported @supports condition
// subset. Unsupported or malformed conditions fail closed.
func cssSupportsConditionApplies(condition string) bool {
	parsed, supported := parseCSSSupportsCondition(condition)
	return parsed && supported
}

// parseCSSSupportsCondition evaluates the supported boolean subset of the
// CSS Supports Condition grammar. Declaration queries remain the leaves, so
// boolean composition cannot expand the engine's advertised CSS feature set.
func parseCSSSupportsCondition(condition string) (parsed, supported bool) {
	condition = trimCSSWhitespace(removeCSSComments(condition))
	if condition == "" {
		return false, false
	}
	if hasCSSSupportsOuterParens(condition) {
		inner := trimCSSWhitespace(condition[1 : len(condition)-1])
		if declarationParsed, declarationSupported := parseCSSSupportsDeclarationCondition(condition); declarationParsed {
			return true, declarationSupported
		}
		return parseCSSSupportsCondition(inner)
	}
	if parts, found, valid := splitCSSSupportsBoolean(condition, "or"); found {
		if !valid || len(parts) < 2 {
			return false, false
		}
		result := false
		for _, part := range parts {
			partParsed, partSupported := parseCSSSupportsCondition(part)
			if !partParsed {
				return false, false
			}
			result = result || partSupported
		}
		return true, result
	}
	if parts, found, valid := splitCSSSupportsBoolean(condition, "and"); found {
		if !valid || len(parts) < 2 {
			return false, false
		}
		result := true
		for _, part := range parts {
			partParsed, partSupported := parseCSSSupportsCondition(part)
			if !partParsed {
				return false, false
			}
			result = result && partSupported
		}
		return true, result
	}
	if keywordEnd := cssSupportsKeywordEnd(condition); keywordEnd > 0 {
		keyword, ok := decodeCSSIdentifier(condition[:keywordEnd])
		if ok && asciiLower(keyword) == "not" {
			operand := trimCSSWhitespace(condition[keywordEnd:])
			if operand == "" {
				return false, false
			}
			operandParsed, operandSupported := parseCSSSupportsCondition(operand)
			if !operandParsed {
				return false, false
			}
			return true, !operandSupported
		}
	}
	if selectorParsed, selectorSupported := parseCSSSupportsSelectorCondition(condition); selectorParsed {
		return true, selectorSupported
	}
	return parseCSSSupportsDeclarationCondition(condition)
}

// cssSupportsKeywordEnd returns the first CSS-whitespace boundary after a
// leading identifier. Supports boolean keywords are case-insensitive and may
// be separated from their operand by any CSS whitespace, not only a space.
func cssSupportsKeywordEnd(condition string) int {
	for i := 0; i < len(condition); i++ {
		if isCSSWhitespace(condition[i]) {
			return i
		}
	}
	return 0
}

// parseCSSSupportsSelectorCondition validates selector() against the selector
// grammar implemented by this engine. A selector query is supported only when
// every branch parses; partial selector-list matches are deliberately rejected.
func parseCSSSupportsSelectorCondition(condition string) (parsed, supported bool) {
	const functionName = "selector"
	if len(condition) < len(functionName)+2 ||
		!strings.EqualFold(condition[:len(functionName)], functionName) ||
		condition[len(functionName)] != '(' ||
		findCSSFunctionEnd(condition, len(functionName)) != len(condition)-1 {
		return false, false
	}
	_, valid := parseCSSUnforgivingSelectorList(condition[len(functionName)+1 : len(condition)-1])
	if !valid {
		return false, false
	}
	return true, true
}

// hasCSSSupportsOuterParens reports whether one balanced pair encloses the
// complete expression, without mistaking parentheses inside strings for groups.
func hasCSSSupportsOuterParens(condition string) bool {
	if len(condition) < 2 || condition[0] != '(' || condition[len(condition)-1] != ')' {
		return false
	}
	depth := 0
	var quote byte
	for i := 0; i < len(condition); i++ {
		ch := condition[i]
		if quote != 0 {
			if ch == '\\' {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == 92 {
			i++
			continue
		}
		if ch == 34 || ch == 39 {
			quote = ch
			continue
		}
		if ch == '(' {
			depth++
		}
		if ch == ')' {
			depth--
			if depth < 0 || (depth == 0 && i != len(condition)-1) {
				return false
			}
		}
	}
	return depth == 0 && quote == 0
}

// splitCSSSupportsBoolean splits an expression at operators at parenthesis
// depth zero. It ignores quoted strings and escaped characters and requires
// CSS whitespace around each operator token.
func splitCSSSupportsBoolean(condition, operator string) (parts []string, found, valid bool) {
	depth := 0
	var quote byte
	start := 0
	for i := 0; i < len(condition); i++ {
		ch := condition[i]
		if quote != 0 {
			if ch == '\\' {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == 92 {
			i++
			continue
		}
		if ch == 34 || ch == 39 {
			quote = ch
			continue
		}
		if ch == '(' {
			depth++
			continue
		}
		if ch == ')' {
			depth--
			if depth < 0 {
				return nil, false, false
			}
			continue
		}
		if depth != 0 || !isCSSWhitespace(ch) || i+len(operator)+1 > len(condition) {
			continue
		}
		end := i + 1 + len(operator)
		if !strings.EqualFold(condition[i+1:end], operator) ||
			end >= len(condition) || !isCSSWhitespace(condition[end]) {
			continue
		}
		part := trimCSSWhitespace(condition[start:i])
		if part == "" {
			return nil, true, false
		}
		parts = append(parts, part)
		found = true
		start = end
		i = end - 1
	}
	if depth != 0 || quote != 0 {
		return nil, found, false
	}
	if !found {
		return nil, false, true
	}
	last := trimCSSWhitespace(condition[start:])
	if last == "" {
		return nil, true, false
	}
	parts = append(parts, last)
	return parts, true, true
}

// parseCSSSupportsDeclarationCondition parses the declaration grammar used by
// the supported @supports subset without routing through the stylesheet
// declaration map. That map intentionally discards unsupported declarations;
// feature queries must distinguish a syntactically valid but unsupported
// declaration from malformed declaration syntax.
func parseCSSSupportsDeclarationCondition(condition string) (parsed, supported bool) {
	if len(condition) < 2 || condition[0] != '(' || findCSSFunctionEnd(condition, 0) != len(condition)-1 {
		return false, false
	}
	inner := condition[1 : len(condition)-1]
	if len(splitCSS(inner, ';')) != 1 {
		return false, false
	}
	colon := findCSSDeclarationColon(inner)
	if colon < 1 {
		return false, false
	}
	rawProperty := trimCSSWhitespace(inner[:colon])
	property, decoded := decodeCSSIdentifier(rawProperty)
	if !decoded {
		return false, false
	}
	if !strings.HasPrefix(property, "--") {
		property = asciiLower(property)
	}
	if !validDecodedCSSPropertyName(property) {
		return false, false
	}
	value := trimCSSWhitespace(inner[colon+1:])
	if value == "" || findCSSImportantSuffix(value) >= 0 ||
		!validCSSDeclarationValueForProperty(value, strings.HasPrefix(property, "--")) {
		return false, false
	}
	if strings.HasPrefix(property, "--") {
		return true, isValidCSSCustomPropertyName(property)
	}
	if !isCSSSupportsKnownProperty(property) {
		return true, false
	}
	return true, validCSSPropertyValue(property, value)
}

// isCSSSupportsKnownProperty keeps feature queries aligned with the CSS
// declaration surface this engine actually recognizes. The value validator
// remains responsible for rejecting malformed values in constrained grammars.
func isCSSSupportsKnownProperty(property string) bool {
	if _, ok := initialCSSValues[property]; ok {
		return true
	}
	switch property {
	case "background-position", "background-size", "background-repeat",
		"border", "border-width", "border-top", "border-right",
		"border-bottom", "border-left", "border-top-width",
		"border-right-width", "border-bottom-width", "border-left-width":
		return true
	default:
		return false
	}
}

// cssStylesheetProcessor adapts the existing CSS parser to the navigation
// pipeline. Parsing is local and never performs network I/O.
type cssStylesheetProcessor struct{}

func (cssStylesheetProcessor) ParseStylesheet(ctx context.Context, source string, href *neturl.URL) (*StylesheetModel, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &StylesheetModel{
		Href: cloneURL(href), Source: source,
		Imports: parseCSSImportPrelude(source), FontFaces: parseCSSFontFaces(source), rules: parseCSS(source, 0),
	}, nil
}

// parseCSSImportPrelude extracts valid top-level @import statements from the
// stylesheet prelude. It performs no URL resolution or network I/O.
func parseCSSImportPrelude(source string) []CSSImport {
	var imports []CSSImport
	for len(source) > 0 {
		for len(source) > 0 {
			if isCSSWhitespace(source[0]) {
				source = source[1:]
				continue
			}
			if next, comment := skipCSSComment(source, 0); comment {
				source = source[next:]
				continue
			}
			break
		}
		if !strings.HasPrefix(source, "@") {
			break
		}
		end := findCSSStatementEnd(source)
		if end < 0 {
			break
		}
		statement := trimCSSWhitespaceAndBoundaryComments(source[:end])
		source = source[end+1:]
		name, nameEnd := cssAtRuleNameToken(statement)
		if name == "charset" {
			continue
		}
		if name != "import" {
			break
		}
		value := trimCSSWhitespace(statement[nameEnd:])
		var rawURL, media string
		if strings.HasPrefix(strings.ToLower(value), "url(") {
			value = trimCSSWhitespace(value[4:])
			close := cssImportURLClose(value)
			if close < 0 {
				continue
			}
			rawURL = strings.TrimSpace(value[:close])
			media = trimCSSWhitespace(value[close+1:])
			if strings.HasPrefix(media, ")") {
				media = trimCSSWhitespace(media[1:])
			}
			if strings.HasPrefix(rawURL, "\"") || strings.HasPrefix(rawURL, "'") {
				if len(rawURL) < 2 || rawURL[len(rawURL)-1] != rawURL[0] {
					continue
				}
				decoded, ok := decodeCSSString(rawURL[1 : len(rawURL)-1])
				if !ok {
					continue
				}
				rawURL = decoded
			} else {
				decoded, ok := decodeCSSURLToken(rawURL)
				if !ok {
					continue
				}
				rawURL = decoded
			}
		} else if len(value) > 0 && (value[0] == '"' || value[0] == '\'') {
			quote := value[0]
			close := -1
			for i := 1; i < len(value); i++ {
				if value[i] == '\\' {
					next := consumeCSSEscape(value, i)
					if next <= i+1 {
						break
					}
					i = next - 1
					continue
				}
				if value[i] == quote {
					close = i
					break
				}
			}
			if close < 0 {
				continue
			}
			decoded, ok := decodeCSSString(value[1:close])
			if !ok {
				continue
			}
			rawURL = decoded
			media = trimCSSWhitespace(value[close+1:])
		} else {
			continue
		}
		if strings.TrimSpace(rawURL) == "" {
			continue
		}
		imports = append(imports, CSSImport{URL: rawURL, Media: media})
	}
	return imports
}

// cssImportURLClose finds the closing parenthesis of a url() token while
// respecting quoted strings and CSS escapes.
// parseCSSImageURLs extracts url() image references from a computed CSS
// image value. It skips strings/comments, decodes CSS escapes, and leaves
// unsupported image functions (for example gradients) untouched.
func parseCSSImageURLs(value string) []string {
	var urls []string
	for i := 0; i < len(value); {
		if next, comment := skipCSSComment(value, i); comment {
			if next <= i {
				break
			}
			i = next
			continue
		}
		if value[i] == '"' || value[i] == '\'' {
			quote := value[i]
			i++
			for i < len(value) {
				if value[i] == '\\' {
					next := consumeCSSEscape(value, i)
					if next <= i+1 {
						i = len(value)
						break
					}
					i = next
					continue
				}
				if value[i] == quote {
					i++
					break
				}
				i++
			}
			continue
		}
		if value[i] == '\\' {
			next := consumeCSSEscape(value, i)
			if next <= i+1 {
				break
			}
			i = next
			continue
		}
		if !isCSSNameChar(rune(value[i])) && value[i] != '-' {
			i++
			continue
		}
		start := i
		for i < len(value) && (isCSSNameChar(rune(value[i])) || value[i] == '-' || value[i] == '\\') {
			if value[i] == '\\' {
				next := consumeCSSEscape(value, i)
				if next <= i+1 {
					i = len(value)
					break
				}
				i = next
			} else {
				i++
			}
		}
		if i > len(value) {
			break
		}
		name, ok := decodeCSSIdentifier(value[start:i])
		if !ok || !strings.EqualFold(name, "url") {
			continue
		}
		open := i
		for open < len(value) && isCSSWhitespace(value[open]) {
			open++
		}
		if open >= len(value) || value[open] != '(' {
			continue
		}
		close := cssImportURLClose(value[open+1:])
		if close < 0 {
			break
		}
		raw := trimCSSWhitespace(value[open+1 : open+1+close])
		var decoded string
		valid := false
		if len(raw) >= 2 && (raw[0] == '"' || raw[0] == '\'') && raw[len(raw)-1] == raw[0] {
			decoded, valid = decodeCSSString(raw[1 : len(raw)-1])
		} else if raw != "" {
			decoded, valid = decodeCSSURLToken(raw)
		}
		if valid && decoded != "" {
			urls = append(urls, decoded)
		}
		i = open + 1 + close + 1
	}
	return urls
}

func cssImportURLClose(source string) int {
	var quote byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 {
				return -1
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if ch == ')' {
			return i
		}
	}
	return -1
}

func parseCSS(source string, baseOrder int) []cssRule {
	return parseCSSWithConditions(source, baseOrder, "", nil, nil, nil)
}

// parseCSSWithConditions parses nested rule lists while retaining active media
// and feature-support conditions together with the namespace environment.
func parseCSSWithConditions(source string, baseOrder int, activeMedia string, activeSupports []string, inheritedNamespaces map[string]string, inheritedDefaultNamespace *string) []cssRule {
	var rules []cssRule
	order := baseOrder
	namespaces := make(map[string]string, len(inheritedNamespaces))
	for prefix, uri := range inheritedNamespaces {
		namespaces[prefix] = uri
	}
	defaultNamespace := inheritedDefaultNamespace
	charsetPrelude := true
	importPrelude := true
	namespacePrelude := true
	for len(source) > 0 {
		open := findCSSBlockStart(source)
		semicolon := findCSSStatementEnd(source)
		if semicolon >= 0 && (open < 0 || semicolon < open) {
			statement := trimCSSWhitespace(stripCSSComments(source[:semicolon]))
			source = source[semicolon+1:]
			switch {
			case cssAtRuleName(statement) == "charset":
				// @charset is only valid before every other statement.
				if !charsetPrelude {
					importPrelude = false
					namespacePrelude = false
				}
				charsetPrelude = false
			case cssAtRuleName(statement) == "import":
				// Imports may precede namespace declarations, but not follow them.
				charsetPrelude = false
				if !importPrelude {
					namespacePrelude = false
				}
			case cssAtRuleName(statement) == "namespace":
				charsetPrelude = false
				importPrelude = false
				if namespacePrelude {
					prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(statement)
					if ok {
						if isDefault {
							value := uri
							defaultNamespace = &value
						} else {
							namespaces[prefix] = uri
						}
					}
				}
			case statement != "":
				charsetPrelude = false
				importPrelude = false
				namespacePrelude = false
			}
			continue
		}
		if open < 0 {
			break
		}
		header := trimCSSWhitespace(stripCSSComments(source[:open]))
		close := findCSSBlockEnd(source, open)
		if close < 0 {
			break
		}
		body := stripCSSComments(source[open+1 : close])
		source = source[close+1:]
		if header == "" {
			continue
		}
		if strings.HasPrefix(header, "@") {
			charsetPrelude = false
			importPrelude = false
			namespacePrelude = false
			name, nameEnd := cssAtRuleNameToken(header)
			condition := trimCSSWhitespace(header[nameEnd:])
			switch name {
			case "media":
				if condition != "" {
					combined := combineCSSMediaConditions(activeMedia, condition)
					nested := parseCSSWithConditions(body, order, combined, activeSupports, namespaces, defaultNamespace)
					rules = append(rules, nested...)
					order += len(nested)
				}
			case "supports":
				if condition != "" {
					combined := append(append([]string(nil), activeSupports...), condition)
					nested := parseCSSWithConditions(body, order, activeMedia, combined, namespaces, defaultNamespace)
					rules = append(rules, nested...)
					order += len(nested)
				}
			}
			continue
		}
		charsetPrelude = false
		importPrelude = false
		namespacePrelude = false
		selectors, validSelectorList := parseCSSUnforgivingSelectorList(header)
		declarations := parseCSSDeclarationsWithoutCommentRemoval(body)
		if !validSelectorList || len(declarations) == 0 {
			continue
		}
		bindings := make(map[string]string, len(namespaces))
		for prefix, uri := range namespaces {
			bindings[prefix] = uri
		}
		var defaultBinding *string
		if defaultNamespace != nil {
			value := *defaultNamespace
			defaultBinding = &value
		}
		for index := range selectors {
			selectors[index].namespaces = bindings
			selectors[index].defaultNamespace = defaultBinding
		}
		rules = append(rules, cssRule{selectors: selectors, declarations: declarations, order: order, media: activeMedia, supports: append([]string(nil), activeSupports...), namespaces: bindings, defaultNamespace: defaultBinding})
		order++
	}
	return rules
}

// combineCSSMediaConditions computes the intersection of a parent and nested
// @media query list. Each comma-separated alternative in one list is paired
// with every alternative in the other list, preserving the query-list OR
// semantics while combining each pair with AND.
func combineCSSMediaConditions(parent, child string) string {
	if parent == "" {
		return child
	}
	parents, parentOK := splitCSSMediaList(parent)
	children, childOK := splitCSSMediaList(child)
	if !parentOK || !childOK || len(parents) == 0 || len(children) == 0 {
		// "not all" is a valid, always-false media query. Malformed nested
		// conditions therefore fail closed instead of accidentally applying.
		return "not all"
	}
	combined := make([]string, 0, len(parents)*len(children))
	for _, parentClause := range parents {
		parentClause = trimCSSWhitespace(parentClause)
		if parentClause == "" {
			continue
		}
		for _, childClause := range children {
			childClause = trimCSSWhitespace(childClause)
			if childClause == "" {
				continue
			}
			combined = append(combined, intersectCSSMediaClauses(parentClause, childClause))
		}
	}
	if len(combined) == 0 {
		return "not all"
	}
	return strings.Join(combined, ", ")
}

// intersectCSSMediaClauses intersects two individual media-query clauses.
// A media type may appear in either nested clause; keep one copy when the
// types agree, treat "all" as the identity type, and fail closed when two
// distinct concrete media types are intersected.
func intersectCSSMediaClauses(parent, child string) string {
	parentType, parentConditions := splitCSSMediaTypeClause(parent)
	childType, childConditions := splitCSSMediaTypeClause(child)
	if parentType != "" && childType != "" &&
		parentType != "all" && childType != "all" && parentType != childType {
		return "not all"
	}
	mediaType := parentType
	if mediaType == "" || mediaType == "all" {
		mediaType = childType
	}
	parts := make([]string, 0, 3)
	if mediaType != "" {
		parts = append(parts, mediaType)
	}
	if parentConditions != "" {
		parts = append(parts, parentConditions)
	}
	if childConditions != "" {
		parts = append(parts, childConditions)
	}
	if len(parts) == 0 {
		return "not all"
	}
	return strings.Join(parts, " and ")
}

// splitCSSMediaTypeClause separates a recognized media type from the
// remaining conjunction. The harmless `only` qualifier is normalized away.
func splitCSSMediaTypeClause(clause string) (mediaType, conditions string) {
	original := trimCSSWhitespace(clause)
	if modifier, remainder, ok := cssMediaLeadingIdentifier(original); ok && modifier == "only" {
		original = trimCSSWhitespace(remainder)
	}
	parts := splitCSSMediaAnd(original)
	if len(parts) == 0 {
		return "", trimCSSWhitespace(clause)
	}
	first := trimCSSWhitespace(parts[0])
	decoded, ok := decodeCSSIdentifier(first)
	if !ok || !isCSSMediaType(asciiLower(decoded)) {
		// "only" qualifies a media type, never a feature-only query. Keep
		// the original clause intact so the downstream media parser rejects
		// unsupported modifier placement instead of broadening its meaning.
		return "", trimCSSWhitespace(clause)
	}
	return asciiLower(decoded), strings.Join(parts[1:], " and ")
}

// findCSSStatementEnd finds a semicolon outside CSS strings and simple blocks.
func findCSSStatementEnd(source string) int {
	var quote byte
	var stack []byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == 92 {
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
			}
			continue
		}
		if next, comment := skipCSSComment(source, i); comment {
			i = next - 1
			continue
		}
		if ch == 34 || ch == 39 {
			quote = ch
			continue
		}
		switch ch {
		case 40, 91:
			stack = append(stack, ch)
		case 41, 93:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case 59:
			if len(stack) == 0 {
				return i
			}
		}
	}
	return -1
}

func cssAtRuleNameToken(statement string) (name string, end int) {
	if len(statement) < 2 || statement[0] != '@' {
		return "", 0
	}
	end = 1
	for end < len(statement) {
		if statement[end] == '\\' {
			next := consumeCSSEscape(statement, end)
			if next <= end+1 {
				return "", 0
			}
			end = next
			continue
		}
		r, size := utf8.DecodeRuneInString(statement[end:])
		if r == utf8.RuneError && size == 1 {
			return "", 0
		}
		if !isCSSNameChar(r) && r != '-' {
			break
		}
		end += size
	}
	if end == 1 {
		return "", 0
	}
	decoded, ok := decodeCSSIdentifier(statement[1:end])
	if !ok {
		return "", 0
	}
	return asciiLower(decoded), end
}

func cssAtRuleName(statement string) string {
	name, _ := cssAtRuleNameToken(statement)
	return name
}

func decodeCSSURLToken(source string) (string, bool) {
	for i := 0; i < len(source); {
		if source[i] == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) {
				return "", false
			}
			i = next
			continue
		}
		r, size := utf8.DecodeRuneInString(source[i:])
		if r == utf8.RuneError && size == 1 {
			return "", false
		}
		if r <= unicode.MaxASCII && isCSSWhitespace(byte(r)) || r == '"' || r == '\'' || r == '(' || r == ')' || unicode.IsControl(r) {
			return "", false
		}
		i += size
	}
	return decodeCSSIdentifier(source)
}

func consumeCSSNamespacePrefixToken(source string) (int, bool) {
	if len(source) > 0 && source[0] == '-' {
		if len(source) == 1 {
			return 0, false
		}
		if source[1] != '-' && source[1] != '\\' {
			r, size := utf8.DecodeRuneInString(source[1:])
			if r == utf8.RuneError && size == 1 || !isCSSNameStart(r) {
				return 0, false
			}
		}
	}
	end := 0
	first := true
	for end < len(source) {
		if source[end] == '\\' {
			next := consumeCSSEscape(source, end)
			if next <= end+1 || next > len(source) {
				return 0, false
			}
			hasTerminator := next > end+1 && isCSSWhitespace(source[next-1])
			end = next
			first = false
			if hasTerminator && end < len(source) {
				r, size := utf8.DecodeRuneInString(source[end:])
				if r == utf8.RuneError && size == 1 {
					return 0, false
				}
				if !isCSSNameChar(r) && source[end] != '\\' {
					// The escape terminator separates the prefix from the
					// following token; it is consumed by the escape but is
					// not part of the decoded namespace identifier.
					if source[end-1] == '\n' && end >= 2 && source[end-2] == '\r' {
						end -= 2
					} else {
						end--
					}
					break
				}
			}
			continue
		}
		// A quoted URI is a distinct CSS token even without intervening
		// whitespace. Do not absorb its opening quote into the namespace prefix.
		if source[end] == '"' || source[end] == '\'' {
			break
		}
		r, size := utf8.DecodeRuneInString(source[end:])
		if r == utf8.RuneError && size == 1 {
			return 0, false
		}
		if r <= unicode.MaxASCII && isCSSWhitespace(byte(r)) {
			break
		}
		if first {
			if !isCSSNameStart(r) && r != '-' {
				return 0, false
			}
		} else if !isCSSNameChar(r) {
			return 0, false
		}
		end += size
		first = false
	}
	if end == 0 || !validCSSSelectorName(source[:end]) {
		return 0, false
	}
	return end, true
}

func consumeCSSNameToken(source string) (int, bool) {
	end := 0
	for end < len(source) {
		if source[end] == '\\' {
			next := consumeCSSEscape(source, end)
			if next <= end+1 || next > len(source) {
				return 0, false
			}
			end = next
			continue
		}
		r, size := utf8.DecodeRuneInString(source[end:])
		if r == utf8.RuneError && size == 1 {
			return 0, false
		}
		if !isCSSNameChar(r) {
			break
		}
		end += size
	}
	return end, end > 0
}

func decodeCSSNamespaceQuotedURI(source string, quote byte) (string, bool) {
	for i := 0; i < len(source); {
		if source[i] == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) {
				return "", false
			}
			i = next
			continue
		}
		if source[i] == '\n' || source[i] == '\r' || source[i] == '\f' || source[i] == quote {
			return "", false
		}
		_, size := utf8.DecodeRuneInString(source[i:])
		if size == 1 && source[i] >= utf8.RuneSelf {
			return "", false
		}
		i += size
	}
	return decodeCSSString(source)
}

func parseCSSNamespaceAtRule(statement string) (prefix, uri string, isDefault, ok bool) {
	name, keywordEnd := cssAtRuleNameToken(statement)
	if name != "namespace" {
		return "", "", false, false
	}
	rest := trimCSSWhitespace(statement[keywordEnd:])
	if strings.HasSuffix(rest, ";") {
		rest = trimCSSWhitespace(rest[:len(rest)-1])
	}
	if rest == "" {
		return "", "", false, false
	}
	functionEnd, isFunctionName := consumeCSSNameToken(rest)
	functionName := ""
	if isFunctionName {
		functionName, isFunctionName = decodeCSSIdentifier(rest[:functionEnd])
	}
	isURLFunction := isFunctionName && asciiLower(functionName) == "url" && functionEnd < len(rest) && rest[functionEnd] == '('
	if rest[0] != 34 && rest[0] != 39 && !isURLFunction {
		end, valid := consumeCSSNamespacePrefixToken(rest)
		if !valid {
			return "", "", false, false
		}
		prefix, valid = decodeCSSIdentifier(rest[:end])
		if !valid {
			return "", "", false, false
		}
		rest = trimCSSWhitespace(rest[end:])
	} else {
		isDefault = true
	}
	functionEnd, isFunctionName = consumeCSSNameToken(rest)
	functionName = ""
	if isFunctionName {
		functionName, isFunctionName = decodeCSSIdentifier(rest[:functionEnd])
	}
	if isFunctionName && asciiLower(functionName) == "url" && functionEnd < len(rest) && rest[functionEnd] == '(' && strings.HasSuffix(rest, ")") {
		value := trimCSSWhitespace(rest[functionEnd+1 : len(rest)-1])
		if len(value) >= 2 && (value[0] == 34 || value[0] == 39) && value[len(value)-1] == value[0] {
			uri, ok = decodeCSSNamespaceQuotedURI(value[1:len(value)-1], value[0])
		} else {
			if value == "" {
				return "", "", false, false
			}
			uri, ok = decodeCSSURLToken(value)
		}
		return prefix, uri, isDefault, ok
	}
	if len(rest) < 2 || (rest[0] != 34 && rest[0] != 39) || rest[len(rest)-1] != rest[0] {
		return "", "", false, false
	}
	uri, ok = decodeCSSNamespaceQuotedURI(rest[1:len(rest)-1], rest[0])
	return prefix, uri, isDefault, ok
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
		if next, comment := skipCSSComment(source, i); comment {
			i = next - 1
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
		// Comments are recognized only outside strings. Checking for a
		// comment before honoring quote state can consume comment-looking
		// text inside a custom-property string and truncate the whole rule.
		if next, comment := skipCSSComment(source, i); comment {
			i = next - 1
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
				result.WriteString(source[i+1 : next])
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
			result.WriteString(source[i+1 : next])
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
			if end < 0 {
				break
			}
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
		if len(property) == 2 {
			return false
		}
		for _, r := range property[2:] {
			if !isCSSNameChar(r) {
				return false
			}
		}
		return true
	}
	name := property
	if name[0] == '-' {
		name = name[1:]
		if name == "" {
			return false
		}
	}
	first, firstSize := utf8.DecodeRuneInString(name)
	if !isCSSNameStart(first) {
		return false
	}
	for _, r := range name[firstSize:] {
		if !isCSSNameChar(r) {
			return false
		}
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
			return "", false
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
			if i < len(source) && (source[i] == ' ' || source[i] == '\t' || source[i] == '\n' || source[i] == '\r' || source[i] == '\f') {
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
	return validCSSDeclarationValueForProperty(source, false)
}

// Custom properties retain bad-string tokens as component-value data. The
// newline ends the string token but remains in the declaration value.
func validCSSDeclarationValueForProperty(source string, customProperty bool) bool {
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
			if next <= i+1 || next > len(source) {
				return false
			}
			if quote == 0 && (source[i+1] == '\n' || source[i+1] == '\r' || source[i+1] == '\f') {
				return false
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				if !customProperty {
					return false
				}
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
			components = append(components, ch)
		case ')', ']', '}':
			if len(components) == 0 {
				return false
			}
			open := components[len(components)-1]
			if ch == ')' && open != '(' || ch == ']' && open != '[' || ch == '}' && open != '{' {
				return false
			}
			components = components[:len(components)-1]
		}
	}
	// Custom properties retain malformed simple blocks as component values.
	// Their var() substitution is invalidated at computed-value time, where an
	// enclosing use-site fallback can recover; ordinary declarations stay strict.
	return (quote == 0 || customProperty) && len(components) == 0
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
	for declarationOrder, item := range splitCSS(source, ';') {
		colon := findCSSDeclarationColon(item)
		if colon < 1 {
			continue
		}
		rawProperty := trimCSSWhitespace(item[:colon])
		property, decoded := decodeCSSIdentifier(rawProperty)
		if !strings.HasPrefix(property, "--") {
			property = asciiLower(property)
		}
		value := trimCSSWhitespace(item[colon+1:])
		if !decoded || !validDecodedCSSPropertyName(property) || value == "" && !strings.HasPrefix(property, "--") {
			continue
		}
		important := false
		if index := findCSSImportantSuffix(value); index >= 0 {
			value, important = trimCSSWhitespace(value[:index]), true
		}
		if (value != "" || strings.HasPrefix(property, "--")) && !isUnsupportedCSSWideKeyword(value) &&
			validCSSDeclarationValueForProperty(value, strings.HasPrefix(property, "--")) &&
			(containsCSSVarFunction(value) || validCSSPropertyValue(property, value)) {
			decl := cssDeclaration{value: value, important: important, order: declarationOrder}
			// A shorthand containing var() cannot be split until its custom
			// property references have been substituted. The replacement may
			// contain multiple top-level components that determine the shorthand
			// longhands.
			if !containsCSSVarFunction(value) {
				for expanded, expandedValue := range expandCSSDeclaration(property, value) {
					setCSSDeclaration(result, expanded, cssDeclaration{value: expandedValue, important: important, order: declarationOrder})
				}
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
			if ch == '\\' {
				i = consumeCSSEscape(value, i) - 1
			} else if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '\\' {
			i = consumeCSSEscape(value, i) - 1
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
			if len(stack) > 0 {
				opening := stack[len(stack)-1]
				matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
				if matches {
					stack = stack[:len(stack)-1]
				}
			}
		case '!':
			if len(stack) == 0 {
				candidate = i
			}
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
	if exists && current.important && !next.important {
		return
	}
	declarations[property] = next
}

// isUnsupportedCSSWideKeyword identifies valid CSS-wide keywords whose
// cascade-origin/layer rollback semantics are not represented by this parser.
// Skipping the declaration is safer than exposing the keyword as a computed
// property value or pretending that revert and revert-layer are equivalent.
func isUnsupportedCSSWideKeyword(value string) bool {
	decoded, ok := decodeCSSIdentifier(trimCSSWhitespace(value))
	if !ok {
		return false
	}
	switch asciiLower(decoded) {
	case "revert", "revert-layer":
		return true
	default:
		return false
	}
}

func validCSSPropertyValue(property, value string) bool {
	parts := splitCSSWhitespace(value)
	if property == "font-optical-sizing" {
		return len(parts) == 1 && (asciiLower(parts[0]) == "auto" || asciiLower(parts[0]) == "none")
	}
	if property == "font-kerning" {
		return len(parts) == 1 && (isCSSWideKeywordComponent(parts[0]) || asciiLower(parts[0]) == "auto" || asciiLower(parts[0]) == "normal" || asciiLower(parts[0]) == "none")
	}
	if property == "font-variation-settings" {
		// A zero-value TextStyle may reach the runtime parser as an empty
		// string, but an empty CSS declaration is not a valid property value.
		value = trimCSSWhitespace(removeCSSComments(value))
		if value == "" {
			return false
		}
		_, err := parseCSSFontVariationSettings(value)
		return err == nil
	}
	// A single CSS-wide keyword is valid for every supported property. Mixed
	// shorthand components are rejected below before any expansion occurs.
	if len(parts) == 1 && isCSSWideKeywordComponent(parts[0]) {
		return true
	}
	if property == "margin" || property == "padding" || property == "border-width" {
		if len(parts) < 1 || len(parts) > 4 {
			return false
		}
		for _, part := range parts {
			if isCSSWideKeywordComponent(part) {
				return false
			}
			if property == "border-width" && !isCSSBorderWidthComponent(part) {
				return false
			}
		}
		return true
	}
	if property == "container-type" {
		if len(parts) != 1 {
			return false
		}
		switch asciiLower(parts[0]) {
		case "normal", "size", "inline-size", "scroll-state":
			return true
		default:
			return false
		}
	}
	if property == "background-position" {
		return validCSSBackgroundPosition(value)
	}
	if property == "background-size" {
		return validCSSBackgroundSize(value)
	}
	if property == "background-origin" || property == "background-clip" {
		// The renderer currently models the three geometric background boxes.
		// Keep comma-separated layer lists aligned with the layer model and
		// reject unsupported keywords rather than silently treating them as padding-box.
		value = removeCSSComments(value)
		layers := splitCSS(value, ',')
		if len(layers) == 0 {
			return false
		}
		for _, layer := range layers {
			switch asciiLower(trimCSSWhitespace(layer)) {
			case "border-box", "padding-box", "content-box":
			default:
				return false
			}
		}
		return true
	}
	if property == "background-attachment" {
		// CSS comments are removed before component values are validated.
		value = removeCSSComments(value)
		layers := splitCSS(value, ',')
		if len(layers) == 0 {
			return false
		}
		for _, layer := range layers {
			switch asciiLower(trimCSSWhitespace(layer)) {
			case "scroll", "fixed", "local":
			default:
				return false
			}
		}
		return true
	}
	if property == "background-repeat" {
		value = removeCSSComments(value)
		layers := splitCSS(value, ',')
		if len(layers) == 0 {
			return false
		}
		for _, layer := range layers {
			parts := splitCSSWhitespace(trimCSSWhitespace(layer))
			if len(parts) == 0 || len(parts) > 2 {
				return false
			}
			for _, part := range parts {
				switch asciiLower(part) {
				case "repeat", "no-repeat", "space", "round", "repeat-x", "repeat-y":
				default:
					return false
				}
			}
			if len(parts) == 2 {
				// The one-token repeat-x/repeat-y aliases cannot be mixed
				// with a second axis keyword.
				if asciiLower(parts[0]) == "repeat-x" || asciiLower(parts[0]) == "repeat-y" ||
					asciiLower(parts[1]) == "repeat-x" || asciiLower(parts[1]) == "repeat-y" {
					return false
				}
			}
		}
		return true
	}
	if property != "overflow" && property != "overflow-x" && property != "overflow-y" {
		return true
	}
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
		case "visible", "hidden", "clip", "scroll", "auto", "overlay", "inherit", "initial", "unset":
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

func validCSSBackgroundPositionCoordinate(value string) bool {
	value = strings.ToLower(trimCSSWhitespace(value))
	unit := ""
	number := value
	if strings.HasSuffix(number, "px") {
		unit = "px"
		number = strings.TrimSpace(strings.TrimSuffix(number, "px"))
	} else if strings.HasSuffix(number, "%") {
		unit = "%"
		number = strings.TrimSpace(strings.TrimSuffix(number, "%"))
	}
	n, err := strconv.ParseFloat(number, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return false
	}
	return unit != "" || n == 0
}

func cssBackgroundPositionKeywordAxis(value string) string {
	switch strings.ToLower(value) {
	case "left", "right":
		return "x"
	case "top", "bottom":
		return "y"
	case "center":
		return "either"
	default:
		return ""
	}
}

func validCSSBackgroundPositionLayer(value string) bool {
	parts := splitCSSWhitespace(trimCSSWhitespace(value))
	if len(parts) == 0 || len(parts) > 4 {
		return false
	}
	if len(parts) == 1 {
		return cssBackgroundPositionKeywordAxis(parts[0]) != "" || validCSSBackgroundPositionCoordinate(parts[0])
	}
	if len(parts) == 2 {
		axes := map[string]bool{}
		for i, part := range parts {
			axis := cssBackgroundPositionKeywordAxis(part)
			if axis == "either" {
				// In the two-value syntax, center occupies the axis implied
				// by its position: horizontal first, vertical second.
				if i == 0 {
					axis = "x"
				} else {
					axis = "y"
				}
			}
			if axis == "" {
				if !validCSSBackgroundPositionCoordinate(part) {
					return false
				}
				if i == 0 {
					axis = "x"
				} else {
					axis = "y"
				}
			}
			if axes[axis] {
				return false
			}
			axes[axis] = true
		}
		return len(axes) == 2
	}
	axes := map[string]bool{}
	for i := 0; i < len(parts); i++ {
		part := strings.ToLower(parts[i])
		axis := cssBackgroundPositionKeywordAxis(part)
		if axis == "either" {
			axis = ""
		}
		if axis != "" {
			if axes[axis] {
				return false
			}
			axes[axis] = true
			if (part == "left" || part == "right" || part == "top" || part == "bottom") &&
				i+1 < len(parts) && validCSSBackgroundPositionCoordinate(parts[i+1]) {
				i++
			}
			continue
		}
		if !validCSSBackgroundPositionCoordinate(part) {
			return false
		}
		if !axes["x"] {
			axes["x"] = true
		} else if !axes["y"] {
			axes["y"] = true
		} else {
			return false
		}
	}
	return axes["x"] && axes["y"]
}

func validCSSBackgroundPosition(value string) bool {
	value = removeCSSComments(value)
	layers := splitCSS(value, ',')
	if len(layers) == 0 {
		return false
	}
	for _, layer := range layers {
		if !validCSSBackgroundPositionLayer(layer) {
			return false
		}
	}
	return true
}

func validCSSBackgroundSizeComponent(value string) bool {
	value = strings.ToLower(trimCSSWhitespace(value))
	if value == "auto" {
		return true
	}
	unit := ""
	number := value
	if strings.HasSuffix(number, "px") {
		unit = "px"
		number = strings.TrimSpace(strings.TrimSuffix(number, "px"))
	} else if strings.HasSuffix(number, "%") {
		unit = "%"
		number = strings.TrimSpace(strings.TrimSuffix(number, "%"))
	}
	n, err := strconv.ParseFloat(number, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
		return false
	}
	// CSS permits a unitless zero, but non-zero lengths need a unit.
	return unit != "" || n == 0
}

func validCSSBackgroundSize(value string) bool {
	value = removeCSSComments(value)
	layers := splitCSS(value, ',')
	if len(layers) == 0 {
		return false
	}
	for _, layer := range layers {
		parts := splitCSSWhitespace(trimCSSWhitespace(layer))
		if len(parts) == 0 || len(parts) > 2 {
			return false
		}
		if len(parts) == 1 {
			switch asciiLower(parts[0]) {
			case "cover", "contain":
				continue
			}
		}
		for _, part := range parts {
			if !validCSSBackgroundSizeComponent(part) {
				return false
			}
		}
	}
	return true
}

// findCSSDeclarationColon finds the declaration separator, ignoring colons in
// strings, comments, and nested component values.
func findCSSDeclarationColon(source string) int {
	return findCSSDeclarationColonInternal(source, true)
}

func findCSSDeclarationColonInternal(source string, skipComments bool) int {
	var quote byte
	stack := make([]byte, 0, 4)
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
		if skipComments && ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 {
				return -1
			}
			i += end + 3
			continue
		}
		if ch == '\\' {
			i = consumeCSSEscape(source, i) - 1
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
			if len(stack) == 0 {
				return i
			}
		}
	}
	return -1
}

// isCSSCustomPropertyDeclarationPrefix reports whether the declaration
// prefix before a bad-string newline names a custom property.
func isCSSCustomPropertyDeclarationPrefix(prefix string) bool {
	colon := findCSSDeclarationColon(prefix)
	if colon < 1 {
		return false
	}
	name, ok := decodeCSSIdentifier(trimCSSWhitespace(prefix[:colon]))
	return ok && strings.HasPrefix(name, "--") && validDecodedCSSPropertyName(name)
}

func splitCSS(source string, delimiter byte) []string {
	return splitCSSInternal(source, delimiter, true)
}

func splitCSSInternal(source string, delimiter byte, skipComments bool) []string {
	var parts []string
	start := 0
	stack := make([]byte, 0, 4)
	var quote byte
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			if ch == '\\' {
				i = consumeCSSEscape(source, i) - 1
			} else if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// A bad-string token ends before its newline. For custom
				// properties, keep that newline and the following component
				// values in the same declaration; ordinary declarations still
				// recover at the newline so later declarations remain parseable.
				quote = 0
				if delimiter == ';' && !isCSSCustomPropertyDeclarationPrefix(source[start:i]) {
					parts = append(parts, trimCSSWhitespace(source[start:i]))
					start = i + 1
					stack = stack[:0]
				}
			}
			continue
		}
		if skipComments && ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 {
				break
			}
			i += end + 3
			continue
		}
		if ch == '\\' {
			i = consumeCSSEscape(source, i) - 1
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
			if len(stack) > 0 {
				opening := stack[len(stack)-1]
				matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
				if matches {
					stack = stack[:len(stack)-1]
				}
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
			if ch == '\\' {
				i = consumeCSSEscape(source, i) - 1
			} else if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				quote = 0
			}
			continue
		}
		// Do not borrow a closer from a later declaration or rule.
		if boundarySensitive && len(stack) == baseDepth && (ch == ';' || ch == '{' || ch == '}') {
			return false
		}
		if ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 {
				return false
			}
			i += end + 3
			continue
		}
		if ch == '\\' {
			i = consumeCSSEscape(source, i) - 1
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
			if len(stack) > 0 {
				opening := stack[len(stack)-1]
				matches := ch == ')' && opening == '(' || ch == ']' && opening == '[' || ch == '}' && opening == '{'
				if matches {
					stack = stack[:len(stack)-1]
				}
			}
		}
		if len(stack) == 0 {
			return true
		}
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
		if !ok || len(tokens) == 0 {
			continue
		}
		selector := cssSelector{}
		var pending byte
		valid := true
		for _, token := range tokens {
			if len(token) == 1 && strings.ContainsRune(">+~", rune(token[0])) {
				if len(selector.parts) == 0 || pending != 0 {
					valid = false
					break
				}
				pending = token[0]
				continue
			}
			part, ok := normalizeCSSCompound(token)
			if !ok {
				valid = false
				break
			}
			if len(selector.parts) > 0 {
				if pending == 0 {
					pending = ' '
				}
				selector.combinators = append(selector.combinators, pending)
			}
			selector.parts = append(selector.parts, part)
			pending = 0
		}
		if valid && len(selector.parts) > 0 && pending == 0 {
			selectors = append(selectors, selector)
		}
	}
	return selectors
}

// parseCSSUnforgivingSelectorList rejects the entire list when any branch
// is empty or invalid. Functional pseudo-classes such as :not() use this
// stricter behavior, unlike the forgiving :is() and :where() lists.
func parseCSSUnforgivingSelectorList(source string) ([]cssSelector, bool) {
	branches := splitCSS(source, ',')
	if len(branches) == 0 {
		return nil, false
	}
	selectors := make([]cssSelector, 0, len(branches))
	for _, branch := range branches {
		branch = trimCSSWhitespace(branch)
		if branch == "" {
			return nil, false
		}
		parsed := parseSelectorList(branch)
		if len(parsed) != 1 {
			return nil, false
		}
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
				if combinator != ' ' {
					branch.WriteByte(combinator)
					branch.WriteByte(' ')
				}
			}
			branch.WriteString(serializeCSSSelectorPart(part))
		}
		branches = append(branches, branch.String())
	}
	return strings.Join(branches, ", ")
}

// serializeCSSSelectorPart converts internal identifier markers back to CSS escapes
// where the character would otherwise be parsed as selector-list syntax.
func serializeCSSSelectorPart(part string) string {
	replacer := strings.NewReplacer(
		"\uE000\uE001", `\#`,
		"\uE000\uE002", `\.`,
		"\uE000\uE003", `\:`,
		"\uE000\uE004", `\[`,
		"\uE000\uE005", `\]`,
		"\uE000\uE006", `\,`,
		"\uE000\uE007", `\>`,
		"\uE000\uE008", `\+`,
		"\uE000\uE009", `\~`,
		"\uE000\uE00A", `\(`,
		"\uE000\uE00B", `\)`,
		"\uE000\uE00C", `\/`,
		"\uE000\uE00D", `\*`,
	)
	return replacer.Replace(part)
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
			if next <= i+1 || next > len(source) {
				return nil, false
			}
			current.WriteString(source[i:next])
			i = next - 1
			continue
		}
		if quote != 0 {
			current.WriteByte(ch)
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				return nil, false
			}
			continue
		}
		if ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 {
				break
			}
			i += end + 3
			continue
		}
		// Strings can occur in functional pseudo-class arguments as well
		// as attribute selectors (for example, :lang("en")). Keep comment-like
		// text inside every quoted CSS string opaque to selector tokenization.
		if ch == '"' || ch == '\'' {
			quote = ch
			current.WriteByte(ch)
			continue
		}
		switch ch {
		case '[', '(':
			stack = append(stack, ch)
			current.WriteByte(ch)
		case ']', ')':
			if len(stack) == 0 {
				return nil, false
			}
			opening := stack[len(stack)-1]
			if ch == ']' && opening != '[' || ch == ')' && opening != '(' {
				return nil, false
			}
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
	if quote != 0 || len(stack) != 0 {
		return nil, false
	}
	flush()
	return tokens, true
}

func findCSSFunctionEnd(source string, open int) int {
	if open < 0 || open >= len(source) || source[open] != '(' {
		return -1
	}
	// A typed stack enforces CSS simple-block nesting order. Independent
	// counters can accidentally accept crossed delimiters such as ([)].
	stack := []byte{'('}
	var quote byte
	for i := open + 1; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 {
				return -1
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// An unescaped newline ends a CSS bad-string token. Resume
				// scanning after the token so later delimiters can close the
				// surrounding function and later fallback tokens stay visible.
				quote = 0
			}
			continue
		}
		if next, comment := skipCSSComment(source, i); comment {
			i = next - 1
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
			// A closing token that does not match the innermost block is an
			// ordinary component value; it must not close another block.
			if !matches {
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

// containsCSSHasPseudo reports whether source contains a nested :has() pseudo-class.
// It skips escaped characters, quoted strings, and attribute-selector contents.
func containsCSSHasPseudo(source string) bool {
	var quote byte
	stack := make([]byte, 0, 4)
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) {
				return false
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '/' && i+1 < len(source) && source[i+1] == '*' {
			end := strings.Index(source[i+2:], "*/")
			if end < 0 {
				return false
			}
			i += end + 3
			continue
		}
		insideAttribute := false
		for _, opening := range stack {
			if opening == '[' {
				insideAttribute = true
				break
			}
		}
		if insideAttribute && (ch == '"' || ch == '\'') {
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
		}
		if insideAttribute || ch != ':' {
			continue
		}
		start := i + 1
		end := start
		for end < len(source) {
			if source[end] == '\\' {
				next := consumeCSSEscape(source, end)
				if next <= end+1 || next > len(source) {
					break
				}
				end = next
				continue
			}
			r, size := utf8.DecodeRuneInString(source[end:])
			if r == utf8.RuneError && size == 1 {
				break
			}
			if !isCSSNameChar(r) && r != '-' {
				break
			}
			end += size
		}
		name, validName := decodeCSSIdentifier(source[start:end])
		if validName && asciiLower(name) == "has" && end < len(source) && source[end] == '(' {
			return true
		}
	}
	return false
}

func normalizeCSSCompound(source string) (string, bool) {
	// CSS comments are removed before selector names are tokenized. In particular,
	// comments adjacent to ':' or inside a pseudo-class name do not terminate
	// the name token (for example, :/**/lang and :n/**/th-child).
	source = removeCSSComments(source)
	if source == "*" {
		return source, true
	}
	if bar := strings.IndexByte(source, '|'); bar >= 0 && !strings.ContainsAny(source[:bar], "#.[:") {
		prefix := source[:bar]
		if strings.ContainsAny(prefix, "#.[:|") {
			return "", false
		}
		if prefix != "" && prefix != "*" {
			decodedPrefix, validPrefix := decodeCSSIdentifier(prefix)
			if !validPrefix || !validCSSSelectorName(prefix) {
				return "", false
			}
			prefix = encodeCSSSelectorName(decodedPrefix)
		}
		end := bar + 1
		for end < len(source) && source[end] != '#' && source[end] != '.' && source[end] != '[' && source[end] != ':' {
			end++
		}
		rawLocal := source[bar+1 : end]
		if rawLocal == "" {
			return "", false
		}
		local := rawLocal
		if rawLocal != "*" {
			decoded, ok := decodeCSSIdentifier(rawLocal)
			if !ok || !validCSSSelectorName(rawLocal) {
				return "", false
			}
			local = encodeCSSSelectorName(decoded)
		}
		rest := ""
		if end < len(source) {
			var valid bool
			rest, valid = normalizeCSSCompound(source[end:])
			if !valid {
				return "", false
			}
		}
		return prefix + "|" + local + rest, true
	}
	if strings.HasPrefix(source, "*") {
		source = source[1:]
		if source == "" {
			return "*", true
		}
		if source[0] != '#' && source[0] != '.' && source[0] != '[' && source[0] != ':' {
			return "", false
		}
	}
	var result strings.Builder
	for i := 0; i < len(source); {
		if source[i] == '[' {
			end := findCSSAttributeSelectorEnd(source, i)
			if end < 0 {
				return "", false
			}
			normalized, ok := normalizeCSSAttributeSelector(source[i+1 : end])
			if !ok {
				return "", false
			}
			result.WriteByte('[')
			result.WriteString(normalized)
			result.WriteByte(']')
			i = end + 1
			continue
		}
		if source[i] == ':' {
			i++
			start := i
			for i < len(source) {
				if source[i] == '\\' {
					next := consumeCSSEscape(source, i)
					if next <= i+1 || next > len(source) {
						return "", false
					}
					i = next
					continue
				}
				r, size := utf8.DecodeRuneInString(source[i:])
				if r == utf8.RuneError && size == 1 {
					return "", false
				}
				if !isCSSNameChar(r) && r != '-' {
					break
				}
				i += size
			}
			rawName := source[start:i]
			decodedName, validName := decodeCSSIdentifier(rawName)
			if !validName || !validCSSSelectorName(rawName) {
				return "", false
			}
			name := asciiLower(decodedName)
			switch name {
			case "root", "scope", "link", "any-link", "empty", "checked", "default", "required", "optional", "valid", "invalid", "in-range", "out-of-range", "enabled", "disabled", "indeterminate", "placeholder-shown", "read-only", "read-write", "first-child", "last-child", "only-child", "first-of-type", "last-of-type", "only-of-type":
				result.WriteByte(':')
				result.WriteString(name)
			case "lang":
				if i >= len(source) || source[i] != '(' {
					return "", false
				}
				end := findCSSFunctionEnd(source, i)
				if end < 0 {
					return "", false
				}
				ranges, valid := parseCSSLanguageRanges(source[i+1 : end])
				if !valid {
					return "", false
				}
				result.WriteString(":lang(")
				for index, languageRange := range ranges {
					if index > 0 {
						result.WriteString(", ")
					}
					// Empty and wildcard-subtag ranges must remain strings when normalized.
					if languageRange == "" || strings.Contains(languageRange, "*") {
						result.WriteByte('"')
						result.WriteString(languageRange)
						result.WriteByte('"')
					} else {
						result.WriteString(languageRange)
					}
				}
				result.WriteByte(')')
				i = end + 1
			case "dir":
				if i >= len(source) || source[i] != '(' {
					return "", false
				}
				end := findCSSFunctionEnd(source, i)
				if end < 0 {
					return "", false
				}
				argument, valid := decodeCSSIdentifier(trimCSSWhitespace(source[i+1 : end]))
				argument = asciiLower(argument)
				if !valid || argument != "ltr" && argument != "rtl" {
					return "", false
				}
				result.WriteString(":dir(")
				result.WriteString(argument)
				result.WriteByte(')')
				i = end + 1
			case "nth-child", "nth-last-child", "nth-of-type", "nth-last-of-type":
				if i >= len(source) || source[i] != '(' {
					return "", false
				}
				end := findCSSFunctionEnd(source, i)
				if end < 0 {
					return "", false
				}
				formula, validFormula := normalizeCSSNthArgument(source[i+1 : end])
				if !validFormula || (name != "nth-child" && name != "nth-last-child" && strings.Contains(formula, " of ")) {
					return "", false
				}
				result.WriteByte(':')
				result.WriteString(name)
				result.WriteByte('(')
				result.WriteString(formula)
				result.WriteByte(')')
				i = end + 1
			case "not":
				if i >= len(source) || source[i] != '(' {
					return "", false
				}
				end := findCSSFunctionEnd(source, i)
				if end < 0 {
					return "", false
				}
				argument := source[i+1 : end]
				selectors, valid := parseCSSUnforgivingSelectorList(argument)
				if !valid {
					return "", false
				}
				result.WriteString(":not(")
				result.WriteString(serializeCSSSelectorList(selectors))
				result.WriteByte(')')
				i = end + 1
			case "is", "where":
				if i >= len(source) || source[i] != '(' {
					return "", false
				}
				end := findCSSFunctionEnd(source, i)
				if end < 0 {
					return "", false
				}
				selectors := parseSelectorList(source[i+1 : end])
				if len(selectors) == 0 {
					return "", false
				}
				result.WriteByte(':')
				result.WriteString(name)
				result.WriteByte('(')
				result.WriteString(serializeCSSSelectorList(selectors))
				result.WriteByte(')')
				i = end + 1
			case "has":
				if i >= len(source) || source[i] != '(' {
					return "", false
				}
				end := findCSSFunctionEnd(source, i)
				if end < 0 {
					return "", false
				}
				if containsCSSHasPseudo(source[i+1 : end]) {
					return "", false
				}
				selectors, ok := parseCSSRelativeSelectorList(source[i+1 : end])
				if !ok {
					return "", false
				}
				result.WriteString(":has(")
				result.WriteString(serializeCSSRelativeSelectorList(selectors))
				result.WriteByte(')')
				i = end + 1
			default:
				return "", false
			}
			continue
		}
		if source[i] == '#' || source[i] == '.' {
			kind := source[i]
			i++
			start := i
			for i < len(source) && source[i] != '#' && source[i] != '.' && source[i] != '[' && source[i] != ':' {
				if source[i] == '\\' {
					next := consumeCSSEscape(source, i)
					if next <= i+1 || next > len(source) {
						return "", false
					}
					i = next
				} else {
					i++
				}
			}
			raw := source[start:i]
			name, ok := decodeCSSIdentifier(raw)
			if !ok || !validCSSSelectorName(raw) {
				return "", false
			}
			result.WriteByte(kind)
			result.WriteString(encodeCSSSelectorName(name))
			continue
		}
		start := i
		for i < len(source) && source[i] != '#' && source[i] != '.' && source[i] != '[' && source[i] != ':' {
			if source[i] == '\\' {
				next := consumeCSSEscape(source, i)
				if next <= i+1 || next > len(source) {
					return "", false
				}
				i = next
			} else {
				i++
			}
		}
		raw := source[start:i]
		name, ok := decodeCSSIdentifier(raw)
		if !ok || !validCSSSelectorName(raw) || result.Len() > 0 {
			return "", false
		}
		result.WriteString(encodeCSSSelectorName(name))
	}
	return result.String(), result.Len() > 0
}

func normalizeCSSAttributeSelector(source string) (string, bool) {
	// CSS comments are removed during tokenization, including comments between
	// an attribute name and its matcher. Normalize the same token stream here.
	source = removeCSSComments(source)
	name, operator, value, flag, ok := parseCSSAttributeSelector(source)
	if !ok {
		return "", false
	}
	if operator != "" {
		// Validate the value while normalizing the selector, not only when
		// matching it. This prevents malformed UTF-8 from entering the
		// normalized selector representation and being treated as valid syntax.
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') {
			if _, valid := decodeCSSString(value[1 : len(value)-1]); !valid {
				return "", false
			}
		} else if _, valid := decodeCSSIdentifier(value); !valid {
			return "", false
		}
	}
	prefix, localName, qualified, valid := splitCSSAttributeNamespace(name)
	if !valid {
		return "", false
	}
	normalizedName := encodeCSSAttributeName(localName)
	if qualified {
		if prefix != "" && prefix != "*" {
			prefix = encodeCSSSelectorName(prefix)
		}
		normalizedName = prefix + "|" + normalizedName
	}
	if operator == "" {
		return normalizedName, true
	}
	normalized := normalizedName + operator + value
	if flag != "" {
		normalized += " " + flag
	}
	return normalized, true
}

// splitCSSAttributeNamespace separates an unescaped namespace pipe from the
// attribute local name. Escaped pipes remain part of an ordinary attribute name.
func splitCSSAttributeNamespace(name string) (prefix, localName string, qualified, ok bool) {
	pipe := -1
	for i := 0; i < len(name); i++ {
		if name[i] == 92 {
			next := consumeCSSEscape(name, i)
			if next <= i+1 || next > len(name) {
				return "", "", false, false
			}
			i = next - 1
			continue
		}
		if name[i] == '|' {
			if pipe >= 0 {
				return "", "", false, false
			}
			pipe = i
		}
	}
	if pipe < 0 {
		decoded, valid := decodeCSSIdentifier(name)
		return "", decoded, false, valid && validCSSSelectorName(name)
	}
	rawPrefix, rawLocal := name[:pipe], name[pipe+1:]
	if rawLocal == "" {
		return "", "", false, false
	}
	if rawPrefix == "*" {
		prefix = "*"
	} else if rawPrefix != "" {
		decoded, valid := decodeCSSIdentifier(rawPrefix)
		if !valid || !validCSSSelectorName(rawPrefix) {
			return "", "", false, false
		}
		prefix = decoded
	}
	localName, ok = decodeCSSIdentifier(rawLocal)
	if !ok || !validCSSSelectorName(rawLocal) {
		return "", "", false, false
	}
	return prefix, localName, true, true
}

// decodeCSSString decodes the contents of a quoted CSS string. Unlike an
// identifier escape, a backslash-newline sequence is a valid string
// continuation and contributes no character to the resulting value.
func encodeCSSAttributeName(name string) string {
	runes := []rune(name)
	var result strings.Builder
	for i, r := range runes {
		// Attribute names are decoded before serialization. Keep only code
		// points that can participate in a CSS identifier at this position.
		// A leading hyphen must be followed by a name-start character, another
		// hyphen, or an escape; a raw digit would tokenize as a number instead.
		valid := isCSSNameChar(r)
		if i == 0 {
			valid = isCSSNameStart(r) || r == '-' && len(runes) > 1
		} else if i == 1 && runes[0] == '-' && unicode.IsDigit(r) {
			valid = false
		}
		if !valid {
			result.WriteByte('\\')
			result.WriteString(strconv.FormatInt(int64(r), 16))
			result.WriteByte(' ')
		} else {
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
	if source == "" {
		return "", "", "", "", false
	}
	var quote byte
	operatorAt := -1
	for i := 0; i < len(source); i++ {
		ch := source[i]
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) {
				return "", "", "", "", false
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if (ch == '~' || ch == '|' || ch == '^' || ch == '$' || ch == '*') && i+1 < len(source) && source[i+1] == '=' {
			operatorAt = i
			break
		}
		if ch == '=' {
			operatorAt = i
			break
		}
	}
	if operatorAt < 0 {
		name = trimCSSWhitespace(source)
		_, _, _, valid := splitCSSAttributeNamespace(name)
		return name, "", "", "", valid
	}
	name = trimCSSWhitespace(source[:operatorAt])
	operator = source[operatorAt : operatorAt+1]
	if operator != "=" {
		operator += "="
	}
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
				if next <= i+1 || next > len(valuePart) {
					return "", "", "", "", false
				}
				i = next - 1
				continue
			}
			if valuePart[i] == quote {
				end = i
				break
			}
			if valuePart[i] == '\n' || valuePart[i] == '\r' || valuePart[i] == '\f' {
				return "", "", "", "", false
			}
		}
		if end < 0 {
			return "", "", "", "", false
		}
		value = valuePart[:end+1]
		suffix := splitCSSWhitespace(valuePart[end+1:])
		if len(suffix) > 1 {
			return "", "", "", "", false
		}
		if len(suffix) == 1 {
			decodedFlag, validFlag := decodeCSSIdentifier(suffix[0])
			if !validFlag {
				return "", "", "", "", false
			}
			flag = asciiLower(decodedFlag)
			if flag != "i" && flag != "s" {
				return "", "", "", "", false
			}
		}
	} else {
		end := 0
		for end < len(valuePart) {
			if valuePart[end] == '\\' {
				next := consumeCSSEscape(valuePart, end)
				if next <= end+1 || next > len(valuePart) {
					return "", "", "", "", false
				}
				end = next
				continue
			}
			if isCSSWhitespace(valuePart[end]) {
				break
			}
			end++
		}
		if end == 0 {
			return "", "", "", "", false
		}
		value = valuePart[:end]
		if !validCSSSelectorName(value) {
			return "", "", "", "", false
		}
		suffix := splitCSSWhitespace(valuePart[end:])
		if len(suffix) > 1 {
			return "", "", "", "", false
		}
		if len(suffix) == 1 {
			decodedFlag, validFlag := decodeCSSIdentifier(suffix[0])
			if !validFlag {
				return "", "", "", "", false
			}
			flag = asciiLower(decodedFlag)
			if flag != "i" && flag != "s" {
				return "", "", "", "", false
			}
		}
	}
	if _, _, _, valid := splitCSSAttributeNamespace(name); !valid {
		return "", "", "", "", false
	}
	return name, operator, value, flag, true
}
func encodeCSSSelectorName(name string) string {
	// Use private-use marker pairs that cannot be confused with the selector's
	// structural '#' and '.' delimiters. Escape the marker itself so this
	// representation remains reversible for arbitrary DOM identifier text.
	const marker, hashMarker, dotMarker, colonMarker, openBracketMarker, closeBracketMarker, commaMarker, greaterMarker, plusMarker, tildeMarker, openParenMarker, closeParenMarker, slashMarker, starMarker = '\uE000', '\uE001', '\uE002', '\uE003', '\uE004', '\uE005', '\uE006', '\uE007', '\uE008', '\uE009', '\uE00A', '\uE00B', '\uE00C', '\uE00D'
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
		case ',':
			result.WriteRune(marker)
			result.WriteRune(commaMarker)
		case '>':
			result.WriteRune(marker)
			result.WriteRune(greaterMarker)
		case '+':
			result.WriteRune(marker)
			result.WriteRune(plusMarker)
		case '~':
			result.WriteRune(marker)
			result.WriteRune(tildeMarker)
		case '(':
			result.WriteRune(marker)
			result.WriteRune(openParenMarker)
		case ')':
			result.WriteRune(marker)
			result.WriteRune(closeParenMarker)
		case '/':
			result.WriteRune(marker)
			result.WriteRune(slashMarker)
		case '*':
			result.WriteRune(marker)
			result.WriteRune(starMarker)
		default:
			result.WriteRune(r)
		}
	}
	return result.String()
}

func decodeCSSSelectorName(name string) string {
	const marker, hashMarker, dotMarker, colonMarker, openBracketMarker, closeBracketMarker, commaMarker, greaterMarker, plusMarker, tildeMarker, openParenMarker, closeParenMarker, slashMarker, starMarker = '\uE000', '\uE001', '\uE002', '\uE003', '\uE004', '\uE005', '\uE006', '\uE007', '\uE008', '\uE009', '\uE00A', '\uE00B', '\uE00C', '\uE00D'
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
		case commaMarker:
			result.WriteRune(',')
		case greaterMarker:
			result.WriteRune('>')
		case plusMarker:
			result.WriteRune('+')
		case tildeMarker:
			result.WriteRune('~')
		case openParenMarker:
			result.WriteRune('(')
		case closeParenMarker:
			result.WriteRune(')')
		case slashMarker:
			result.WriteRune('/')
		case starMarker:
			result.WriteRune('*')
		default:
			result.WriteRune(marker)
			result.WriteRune(next)
		}
		i += nextSize
	}
	return result.String()
}

func validCSSSelectorName(source string) bool {
	if source == "" || !utf8.ValidString(source) {
		return false
	}
	first := true
	for i := 0; i < len(source); {
		if source[i] == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) {
				return false
			}
			i = next
			first = false
			continue
		}
		r, size := utf8.DecodeRuneInString(source[i:])
		if r == utf8.RuneError && size == 1 {
			return false
		}
		if first {
			if !isCSSNameStart(r) && r != '-' {
				return false
			}
		} else if !isCSSNameChar(r) {
			return false
		}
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
		matchesCSSCompoundWithNamespaces(current, s.parts[len(s.parts)-1], s.namespaces, s.defaultNamespace)
	if fastMatch {
		for index := len(s.parts) - 2; index >= 0; index-- {
			switch s.combinators[index] {
			case '>':
				current = current.Parent
				fastMatch = current != nil && current.Type == xhtml.ElementNode &&
					matchesCSSCompoundWithNamespaces(current, s.parts[index], s.namespaces, s.defaultNamespace)
			case ' ':
				current = current.Parent
				for current != nil && (current.Type != xhtml.ElementNode ||
					!matchesCSSCompoundWithNamespaces(current, s.parts[index], s.namespaces, s.defaultNamespace)) {
					current = current.Parent
				}
				fastMatch = current != nil
			case '+':
				current = previousElementSibling(current)
				fastMatch = current != nil && matchesCSSCompoundWithNamespaces(current, s.parts[index], s.namespaces, s.defaultNamespace)
			case '~':
				current = previousElementSibling(current)
				for current != nil && !matchesCSSCompoundWithNamespaces(current, s.parts[index], s.namespaces, s.defaultNamespace) {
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
		if !matchesCSSCompoundWithNamespaces(current, s.parts[index], s.namespaces, s.defaultNamespace) {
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
	if node == nil {
		return nil
	}
	for sibling := node.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type == xhtml.ElementNode {
			return sibling
		}
	}
	return nil
}

func previousElementSibling(node *xhtml.Node) *xhtml.Node {
	if node == nil {
		return nil
	}
	for sibling := node.PrevSibling; sibling != nil; sibling = sibling.PrevSibling {
		if sibling.Type == xhtml.ElementNode {
			return sibling
		}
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
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		left, right := a[i], b[i]
		if left >= 'A' && left <= 'Z' {
			left += 'a' - 'A'
		}
		if right >= 'A' && right <= 'Z' {
			right += 'a' - 'A'
		}
		if left != right {
			return false
		}
	}
	return true
}

func cssElementNamespaceMatches(nodeNamespace, uri string) bool {
	if nodeNamespace == uri {
		return true
	}
	// golang.org/x/net/html stores foreign-content namespace tokens rather
	// than their full namespace URIs on parsed nodes.
	switch uri {
	case "http://www.w3.org/2000/svg":
		return nodeNamespace == "svg"
	case "http://www.w3.org/1998/Math/MathML":
		return nodeNamespace == "math"
	default:
		return false
	}
}

func matchesCSSCompound(node *xhtml.Node, selector string) bool {
	return matchesCSSCompoundWithNamespaces(node, selector, nil, nil)
}

func matchesCSSCompoundWithNamespaces(node *xhtml.Node, selector string, namespaces map[string]string, defaultNamespace *string) bool {
	if node == nil || node.Type != xhtml.ElementNode || selector == "" {
		return false
	}
	if selector == "*" {
		return defaultNamespace == nil || cssElementNamespaceMatches(node.Namespace, *defaultNamespace)
	}
	i := 0
	if selector[0] != '#' && selector[0] != '.' && selector[0] != '[' && selector[0] != ':' {
		start := i
		for i < len(selector) && selector[i] != '#' && selector[i] != '.' && selector[i] != '[' && selector[i] != ':' {
			i++
		}
		typeName := selector[start:i]
		localName := typeName
		if bar := strings.IndexByte(typeName, '|'); bar >= 0 {
			prefix := typeName[:bar]
			localName = typeName[bar+1:]
			switch prefix {
			case "":
				if node.Namespace != "" {
					return false
				}
			case "*":
			default:
				uri, exists := namespaces[prefix]
				if !exists || !cssElementNamespaceMatches(node.Namespace, uri) {
					return false
				}
			}
		} else if defaultNamespace != nil && !cssElementNamespaceMatches(node.Namespace, *defaultNamespace) {
			return false
		}
		if localName != "*" && !sameCSSLocalName(node.Namespace, node.Data, decodeCSSSelectorName(localName)) {
			return false
		}
	}
	for i < len(selector) {
		switch selector[i] {
		case '#', '.':
			kind := selector[i]
			i++
			start := i
			for i < len(selector) && selector[i] != '#' && selector[i] != '.' && selector[i] != '[' && selector[i] != ':' {
				i++
			}
			value := decodeCSSSelectorName(selector[start:i])
			if value == "" {
				return false
			}
			if kind == '#' && attribute(node, "id") != value {
				return false
			}
			if kind == '.' {
				found := false
				for _, className := range splitCSSWhitespace(attribute(node, "class")) {
					if className == value {
						found = true
						break
					}
				}
				if !found {
					return false
				}
			}
		case '[':
			end := findCSSAttributeSelectorEnd(selector, i)
			if end < 0 {
				return false
			}
			if !matchesCSSAttributeSelectorWithNamespaces(node, selector[i+1:end], namespaces) {
				return false
			}
			i = end + 1
		case ':':
			i++
			start := i
			for i < len(selector) && (selector[i] >= 'a' && selector[i] <= 'z' || selector[i] == '-') {
				i++
			}
			name := selector[start:i]
			if name == "nth-child" || name == "nth-last-child" || name == "nth-of-type" || name == "nth-last-of-type" {
				if i >= len(selector) || selector[i] != '(' {
					return false
				}
				end := findCSSFunctionEnd(selector, i)
				if end < 0 || !matchesCSSNthPseudo(node, name, selector[i+1:end], namespaces, defaultNamespace) {
					return false
				}
				i = end + 1
			} else if name == "not" {
				if i >= len(selector) || selector[i] != '(' {
					return false
				}
				end := findCSSFunctionEnd(selector, i)
				if end < 0 {
					return false
				}
				candidates, ok := parseCSSUnforgivingSelectorList(selector[i+1 : end])
				if !ok {
					return false
				}
				for index := range candidates {
					candidates[index].namespaces = namespaces
					candidates[index].defaultNamespace = defaultNamespace
				}
				excluded := false
				for _, candidate := range candidates {
					if candidate.matches(node) {
						excluded = true
						break
					}
				}
				if excluded {
					return false
				}
				i = end + 1
			} else if name == "is" || name == "where" {
				if i >= len(selector) || selector[i] != '(' {
					return false
				}
				end := findCSSFunctionEnd(selector, i)
				if end < 0 {
					return false
				}
				matched := false
				candidates := parseSelectorList(selector[i+1 : end])
				for index := range candidates {
					candidates[index].namespaces = namespaces
					candidates[index].defaultNamespace = defaultNamespace
				}
				for _, candidate := range candidates {
					if candidate.matches(node) {
						matched = true
						break
					}
				}
				if !matched {
					return false
				}
				i = end + 1
			} else if name == "lang" {
				if i >= len(selector) || selector[i] != '(' {
					return false
				}
				end := findCSSFunctionEnd(selector, i)
				if end < 0 {
					return false
				}
				ranges, valid := parseCSSLanguageRanges(selector[i+1 : end])
				if !valid || !matchesCSSLanguage(node, ranges) {
					return false
				}
				i = end + 1
			} else if name == "dir" {
				if i >= len(selector) || selector[i] != '(' {
					return false
				}
				end := findCSSFunctionEnd(selector, i)
				if end < 0 {
					return false
				}
				argument, valid := decodeCSSIdentifier(trimCSSWhitespace(selector[i+1 : end]))
				argument = asciiLower(argument)
				if !valid || argument != "ltr" && argument != "rtl" || !matchesCSSDirection(node, argument) {
					return false
				}
				i = end + 1
			} else if name == "has" {
				if i >= len(selector) || selector[i] != '(' {
					return false
				}
				end := findCSSFunctionEnd(selector, i)
				if end < 0 {
					return false
				}
				candidates, ok := parseCSSRelativeSelectorList(selector[i+1 : end])
				if !ok {
					return false
				}
				for index := range candidates {
					candidates[index].namespaces = namespaces
					candidates[index].defaultNamespace = defaultNamespace
				}
				if !matchesCSSHas(node, candidates) {
					return false
				}
				i = end + 1
			} else if !matchesCSSStructuralPseudo(node, name) {
				return false
			}
		default:
			return false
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
			if next <= i+1 || next > len(source) {
				return "", "", false, false
			}
			i = next - 1
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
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
			if len(stack) == 0 {
				return "", "", false, false
			}
			opening := stack[len(stack)-1]
			if ch == ')' && opening != '(' || ch == ']' && opening != '[' {
				return "", "", false, false
			}
			stack = stack[:len(stack)-1]
		}
		if len(stack) != 0 || !isCSSWhitespace(ch) {
			continue
		}
		start := i
		for i+1 < len(source) && isCSSWhitespace(source[i+1]) {
			i++
		}
		if i+2 >= len(source) || asciiLower(source[i+1:i+3]) != "of" {
			continue
		}
		end := i + 3
		if end >= len(source) || !isCSSWhitespace(source[end]) {
			continue
		}
		for end < len(source) && isCSSWhitespace(source[end]) {
			end++
		}
		if end == len(source) {
			return "", "", true, false
		}
		return trimCSSWhitespace(source[:start]), trimCSSWhitespace(source[end:]), true, true
	}
	if quote != 0 || len(stack) != 0 {
		return "", "", false, false
	}
	return trimCSSWhitespace(source), "", false, true
}

func normalizeCSSNthArgument(source string) (string, bool) {
	// CSS comments are removed before tokenization. Preserve quoted strings and
	// escaped delimiters while eliding comments so they cannot split or merge
	// the An+B formula and its optional whitespace-delimited "of" keyword.
	source = removeCSSComments(source)
	formulaSource, selectorSource, hasOf, ok := splitCSSNthOfArgument(source)
	if !ok {
		return "", false
	}
	formula, ok := normalizeCSSNthFormula(formulaSource)
	if !ok {
		return "", false
	}
	if !hasOf {
		return formula, true
	}
	selectors, ok := parseCSSUnforgivingSelectorList(selectorSource)
	if !ok {
		return "", false
	}
	return formula + " of " + serializeCSSSelectorList(selectors), true
}

// normalizeCSSNthFormula removes CSS whitespace only where the An+B grammar permits.
func normalizeCSSNthFormula(source string) (string, bool) {
	formula := asciiLower(trimCSSWhitespace(source))
	if formula == "odd" || formula == "even" {
		return formula, true
	}
	if formula == "" {
		return "", false
	}
	if !strings.Contains(formula, "n") {
		if strings.ContainsAny(formula, " \t\r\n\f") {
			return "", false
		}
		if !validCSSNthFormula(formula) {
			return "", false
		}
		return formula, true
	}
	if strings.Count(formula, "n") != 1 {
		return "", false
	}
	parts := strings.SplitN(formula, "n", 2)
	if strings.ContainsAny(parts[0], " \t\r\n\f") {
		return "", false
	}
	suffix := trimCSSWhitespace(parts[1])
	if suffix != "" {
		sign := suffix[0]
		if sign != '+' && sign != '-' {
			return "", false
		}
		offset := trimCSSWhitespace(suffix[1:])
		if offset == "" {
			return "", false
		}
		suffix = string(sign) + offset
	}
	canonical := parts[0] + "n" + suffix
	if !validCSSNthFormula(canonical) {
		return "", false
	}
	return canonical, true
}

func validCSSNthFormula(formula string) bool {
	if formula == "odd" || formula == "even" {
		return true
	}
	if formula == "" {
		return false
	}
	if !strings.Contains(formula, "n") {
		_, err := strconv.Atoi(formula)
		return err == nil
	}
	if strings.Count(formula, "n") != 1 {
		return false
	}
	parts := strings.SplitN(formula, "n", 2)
	a := parts[0]
	if a != "" && a != "+" && a != "-" {
		if _, err := strconv.Atoi(a); err != nil {
			return false
		}
	}
	b := parts[1]
	if b == "+" || b == "-" {
		return false
	}
	if b != "" {
		if _, err := strconv.Atoi(b); err != nil {
			return false
		}
	}
	return true
}

// sameCSSLocalName follows HTML's ASCII-insensitive tag-name rules while
// preserving case-sensitive local names in foreign namespaces.
func sameCSSLocalName(namespace, a, b string) bool {
	if namespace == "" {
		return equalCSSASCIIInsensitive(a, b)
	}
	return a == b
}

func sameCSSOfTypeIdentity(a, b *xhtml.Node) bool {
	return a != nil && b != nil && a.Namespace == b.Namespace &&
		sameCSSLocalName(a.Namespace, a.Data, b.Data)
}

func matchesCSSNthPseudo(node *xhtml.Node, name, formula string, namespaces map[string]string, defaultNamespace *string) bool {
	if node == nil || node.Type != xhtml.ElementNode || node.Parent == nil {
		return false
	}
	formulaSource, selectorSource, hasOf, ok := splitCSSNthOfArgument(formula)
	if !ok {
		return false
	}
	formula = formulaSource
	var filters []cssSelector
	if hasOf {
		if name != "nth-child" && name != "nth-last-child" {
			return false
		}
		filters, ok = parseCSSUnforgivingSelectorList(selectorSource)
		if !ok {
			return false
		}
		for index := range filters {
			filters[index].namespaces = namespaces
			filters[index].defaultNamespace = defaultNamespace
		}
	}
	reverse := name == "nth-last-child" || name == "nth-last-of-type"
	ofType := name == "nth-of-type" || name == "nth-last-of-type"
	index, total := 0, 0
	for sibling := node.Parent.FirstChild; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type != xhtml.ElementNode {
			continue
		}
		if ofType && !sameCSSOfTypeIdentity(sibling, node) {
			continue
		}
		if hasOf {
			matched := false
			for _, filter := range filters {
				if filter.matches(sibling) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		total++
		if sibling == node {
			index = total
		}
	}
	if index == 0 {
		return false
	}
	if reverse {
		index = total - index + 1
	}
	if formula == "odd" {
		return index%2 == 1
	}
	if formula == "even" {
		return index%2 == 0
	}
	if !strings.Contains(formula, "n") {
		want, err := strconv.Atoi(formula)
		return err == nil && index == want
	}
	parts := strings.SplitN(formula, "n", 2)
	a := 1
	if parts[0] == "-" {
		a = -1
	} else if parts[0] != "" && parts[0] != "+" {
		parsed, err := strconv.Atoi(parts[0])
		if err != nil {
			return false
		}
		a = parsed
	}
	b := 0
	if parts[1] != "" && parts[1] != "+" && parts[1] != "-" {
		parsed, err := strconv.Atoi(parts[1])
		if err != nil {
			return false
		}
		b = parsed
	} else if parts[1] == "-" {
		b = -1
	} else if parts[1] == "+" {
		b = 1
	}
	if a == 0 {
		return index == b
	}
	minInt := -int(^uint(0)>>1) - 1
	maxInt := int(^uint(0) >> 1)
	overflowSafeMatch := func() bool {
		var coefficient, offset, position, delta, remainder, quotient big.Int
		coefficient.SetInt64(int64(a))
		offset.SetInt64(int64(b))
		position.SetInt64(int64(index))
		delta.Sub(&position, &offset)
		remainder.Rem(&delta, &coefficient)
		if remainder.Sign() != 0 {
			return false
		}
		quotient.Quo(&delta, &coefficient)
		return quotient.Sign() >= 0
	}
	if b > 0 && index < minInt+b || b < 0 && index > maxInt+b {
		return overflowSafeMatch()
	}
	delta := index - b
	if delta == minInt && a == -1 {
		return overflowSafeMatch()
	}
	return delta%a == 0 && delta/a >= 0
}

func parseCSSLanguageRanges(source string) ([]string, bool) {
	// Language ranges are tokenized after CSS comments are removed; quoted
	// strings and escaped delimiters are preserved by the shared helper.
	source = removeCSSComments(source)
	branches := splitCSS(source, ',')
	if len(branches) == 0 {
		return nil, false
	}
	ranges := make([]string, 0, len(branches))
	for _, branch := range branches {
		branch = trimCSSWhitespace(branch)
		if branch == "" {
			return nil, false
		}
		var value string
		if len(branch) >= 2 && (branch[0] == '"' || branch[0] == '\'') {
			if branch[len(branch)-1] != branch[0] {
				return nil, false
			}
			decoded, ok := decodeCSSString(branch[1 : len(branch)-1])
			if !ok {
				return nil, false
			}
			value = decoded
		} else {
			decoded, ok := decodeCSSIdentifier(branch)
			if !ok {
				return nil, false
			}
			value = decoded
		}
		value = asciiLower(value)
		if value != "" && value != "*" {
			parts := strings.Split(value, "-")
			for index, part := range parts {
				if part == "*" {
					continue
				}
				if len(part) == 0 || len(part) > 8 {
					return nil, false
				}
				for _, ch := range part {
					isAlpha := ch >= 'a' && ch <= 'z'
					isDigit := ch >= '0' && ch <= '9'
					if !isAlpha && (index == 0 || !isDigit) {
						return nil, false
					}
				}
			}
		}
		ranges = append(ranges, value)
	}
	return ranges, true
}

func matchesCSSLanguage(node *xhtml.Node, ranges []string) bool {
	var language string
	found := false
	for current := node; current != nil && !found; current = current.Parent {
		var htmlLanguage, xmlLanguage string
		hasHTMLLanguage, hasXMLLanguage := false, false
		for _, attr := range current.Attr {
			if attr.Namespace == "" &&
				(current.Namespace == "" && asciiLower(attr.Key) == "lang" ||
					current.Namespace != "" && attr.Key == "lang") {
				htmlLanguage, hasHTMLLanguage = attr.Val, true
				continue
			}
			if attr.Namespace == "xml" && attr.Key == "lang" ||
				current.Namespace == "" && attr.Namespace == "" && asciiLower(attr.Key) == "xml:lang" {
				xmlLanguage, hasXMLLanguage = attr.Val, true
			}
		}
		// HTML lang takes precedence over xml:lang on the same element,
		// including when its value is empty (which stops inheritance).
		if hasHTMLLanguage {
			language, found = htmlLanguage, true
		} else if hasXMLLanguage {
			language, found = xmlLanguage, true
		}
	}
	language = asciiLower(language)
	tagged := found && language != ""
	for _, languageRange := range ranges {
		if languageRange == "" {
			if !tagged {
				return true
			}
			continue
		}
		if !tagged {
			continue
		}
		if languageRange == "*" {
			return true
		}
		canonicalLanguage, languageOK := canonicalizeCSSLanguageValue(language)
		canonicalRange, rangeOK := canonicalizeCSSLanguageRange(languageRange)
		if languageOK && rangeOK && matchesCSSLanguageRange(canonicalLanguage, canonicalRange) {
			return true
		}
	}
	return false
}

// matchesCSSDirection resolves the inherited directionality of a node for
// the CSS :dir() pseudo-class. The first strong bidi character determines
// dir=auto; elements without an explicit direction default to ltr.
func matchesCSSDirection(node *xhtml.Node, wanted string) bool {
	return cssResolvedDirection(node) == wanted
}

func cssResolvedDirection(node *xhtml.Node) string {
	for current := node; current != nil; current = current.Parent {
		if current.Type != xhtml.ElementNode {
			continue
		}
		for _, attr := range current.Attr {
			if attr.Namespace != "" {
				continue
			}
			isDir := current.Namespace == "" && asciiLower(attr.Key) == "dir"
			if !isDir {
				continue
			}
			switch asciiLower(attr.Val) {
			case "ltr":
				return "ltr"
			case "rtl":
				return "rtl"
			case "auto":
				return cssFirstStrongDirection(current)
			default:
				// Invalid values do not override an inherited direction.
			}
			break
		}
		// A bdi element with a missing or invalid dir value has automatic
		// directionality instead of inheriting its parent's direction.
		if current.Namespace == "" && asciiLower(current.Data) == "bdi" {
			return cssFirstStrongDirection(current)
		}
		// Text-entry inputs derive directionality from their current value
		// when dir is missing. The telephone state is always LTR.
		if current.Namespace == "" && asciiLower(current.Data) == "input" {
			inputType := "text"
			for _, attr := range current.Attr {
				if attr.Namespace == "" && asciiLower(attr.Key) == "type" {
					inputType = asciiLower(attr.Val)
					break
				}
			}
			if inputType == "tel" {
				return "ltr"
			}
			if inputType == "text" {
				return cssFirstStrongDirection(current)
			}
		}
	}
	return "ltr"
}

func cssFirstStrongDirection(node *xhtml.Node) string {
	if node == nil {
		return "ltr"
	}
	if node.Namespace == "" && asciiLower(node.Data) == "input" {
		inputType := "text"
		for _, attr := range node.Attr {
			if attr.Namespace == "" && asciiLower(attr.Key) == "type" {
				inputType = asciiLower(attr.Val)
				break
			}
		}
		switch inputType {
		case "checkbox", "radio", "file", "image", "number", "range", "color",
			"date", "month", "week", "time", "datetime-local":
			// These states do not derive automatic directionality from value.
			return "ltr"
		default:
			// Hidden, text-entry, button, and invalid-value (Text fallback)
			// states derive automatic directionality from the value.
		}
		for _, attr := range node.Attr {
			if attr.Namespace == "" && asciiLower(attr.Key) == "value" {
				if direction := cssFirstStrongInText(attr.Val); direction != "" {
					return direction
				}
				return "ltr"
			}
		}
		return "ltr"
	}
	if node.Type == xhtml.TextNode {
		if direction := cssFirstStrongInText(node.Data); direction != "" {
			return direction
		}
	}
	type directionFrame struct {
		nextChild *xhtml.Node
	}
	// Keep one frame per ancestor rather than pushing all siblings at once.
	// This preserves preorder while bounding auxiliary state by DOM depth,
	// even for elements with very wide child lists.
	stack := []directionFrame{{nextChild: node.FirstChild}}
	for len(stack) > 0 {
		frame := &stack[len(stack)-1]
		current := frame.nextChild
		if current == nil {
			stack = stack[:len(stack)-1]
			continue
		}
		frame.nextChild = current.NextSibling
		if current.Type == xhtml.TextNode {
			if direction := cssFirstStrongInText(current.Data); direction != "" {
				return direction
			}
			continue
		}
		if current.Type == xhtml.ElementNode && current.Namespace == "" {
			tag := asciiLower(current.Data)
			// Only HTML descendants create these directionality scan
			// boundaries. The root itself is not excluded when computing
			// its own auto directionality.
			if tag == "bdi" || tag == "script" || tag == "style" || tag == "textarea" {
				continue
			}
			blocked := false
			for _, attr := range current.Attr {
				if attr.Namespace != "" || asciiLower(attr.Key) != "dir" {
					continue
				}
				switch asciiLower(attr.Val) {
				case "ltr", "rtl":
					blocked = true
				case "auto":
					// A nested editable element inside the same editing
					// host is not a directionality scan boundary. Its text
					// contributes to the editing host's auto direction.
					blocked = !isCSSNestedEditableElement(current)
				}
				if blocked {
					break
				}
			}
			if blocked {
				continue
			}
		}
		stack = append(stack, directionFrame{nextChild: current.FirstChild})
	}
	return "ltr"
}

func cssFirstStrongInText(value string) string {
	for _, r := range value {
		properties, _ := bidi.LookupRune(r)
		switch properties.Class() {
		case bidi.L:
			return "ltr"
		case bidi.R, bidi.AL:
			return "rtl"
		}
	}
	return ""
}

// canonicalizeCSSLanguageRange canonicalizes a complete range directly. For
// wildcard ranges, it canonicalizes fixed subtags by their BCP 47 shape while
// leaving wildcard positions intact.
func canonicalizeCSSLanguageRange(value string) (string, bool) {
	value = asciiLower(value)
	if !strings.Contains(value, "*") {
		return canonicalizeCSSLanguageValue(value)
	}
	parts := strings.Split(value, "-")
	for index, part := range parts {
		if part == "*" {
			continue
		}
		if index == 0 {
			canonical, ok := canonicalizeCSSLanguageValue(part)
			if !ok {
				return "", false
			}
			parts[index] = canonical
			continue
		}
		allAlpha, allDigits := true, true
		for _, ch := range part {
			if ch < 'a' || ch > 'z' {
				allAlpha = false
			}
			if ch < '0' || ch > '9' {
				allDigits = false
			}
		}
		isScript := len(part) == 4 && allAlpha
		isRegion := len(part) == 2 && allAlpha || len(part) == 3 && allDigits
		if !isScript && !isRegion {
			continue
		}
		context := "en-"
		if isScript {
			// Chinese does not suppress Latn, so script aliases remain visible.
			context = "zh-"
		}
		tag, err := language.BCP47.Parse(context + part)
		if err != nil {
			if _, ok := err.(language.ValueError); ok {
				continue
			}
			return "", false
		}
		canonicalParts := strings.Split(asciiLower(tag.String()), "-")
		if len(canonicalParts) > 1 {
			parts[index] = canonicalParts[len(canonicalParts)-1]
		}
	}
	return strings.Join(parts, "-"), true
}

// canonicalizeCSSLanguageValue applies BCP 47 canonicalization. x/text reports
// syntactically valid but unregistered subtags as ValueError; those values are
// retained in lowercase so future or private registered subtags still undergo
// RFC 4647 filtering rather than being silently discarded.

// isCSSLanguageTagSyntax rejects non-BCP-47 separators and malformed subtag
// boundaries before passing a tag to x/text, whose locale parser is more
// permissive and also accepts underscore-separated locale identifiers.
func isCSSLanguageTagSyntax(value string) bool {
	if value == "" {
		return false
	}
	for _, ch := range value {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' ||
			ch >= '0' && ch <= '9' || ch == '-') {
			return false
		}
	}
	for _, part := range strings.Split(value, "-") {
		if len(part) == 0 || len(part) > 8 {
			return false
		}
	}
	return true
}

func canonicalizeCSSLanguageValue(value string) (string, bool) {
	if !isCSSLanguageTagSyntax(value) {
		return "", false
	}
	tag, err := language.BCP47.Parse(value)
	if err != nil {
		if _, ok := err.(language.ValueError); ok {
			return asciiLower(value), true
		}
		return "", false
	}
	return asciiLower(tag.String()), true
}

// matchesCSSLanguageRange implements RFC 4647 extended filtering. A range
// subtag may skip intervening non-singleton language-tag subtags; a singleton
// extension subtag cannot be skipped.
func matchesCSSLanguageRange(language, languageRange string) bool {
	if languageRange == "*" {
		return language != ""
	}
	tagParts := strings.Split(language, "-")
	rangeParts := strings.Split(languageRange, "-")
	tagIndex := 0
	for _, rangePart := range rangeParts {
		matched := false
		for tagIndex < len(tagParts) {
			tagPart := tagParts[tagIndex]
			if rangePart == "*" || rangePart == tagPart {
				tagIndex++
				matched = true
				break
			}
			if len(tagPart) == 1 {
				return false
			}
			tagIndex++
		}
		if !matched {
			return false
		}
	}
	return true
}

func hasCSSAttribute(node *xhtml.Node, name string) bool {
	if node == nil || node.Type != xhtml.ElementNode {
		return false
	}
	for _, attr := range node.Attr {
		if attr.Namespace == "" && asciiLower(attr.Key) == asciiLower(name) {
			return true
		}
	}
	return false
}

// isCSSDisabledByFieldset reports whether a form control is disabled by an
// ancestor fieldset. Descendants of that fieldset's first legend element child
// are exempt, as required by the HTML disabled-fieldset rules.
func isCSSDisabledByFieldset(node *xhtml.Node) bool {
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if ancestor.Type != xhtml.ElementNode || ancestor.Namespace != "" || !equalCSSASCIIInsensitive(ancestor.Data, "fieldset") || !hasCSSAttribute(ancestor, "disabled") {
			continue
		}
		var firstLegend *xhtml.Node
		for child := ancestor.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == xhtml.ElementNode && child.Namespace == "" && equalCSSASCIIInsensitive(child.Data, "legend") {
				firstLegend = child
				break
			}
		}
		branch := node
		for branch != nil && branch.Parent != ancestor {
			branch = branch.Parent
		}
		if firstLegend != nil && branch == firstLegend {
			continue
		}
		return true
	}
	return false
}

// parseCSSHTMLFloatingPointRat accepts the HTML valid floating-point
// number grammar and returns its exact decimal value. Go's ParseFloat accepts
// additional spellings (NaN, Inf, hexadecimal floats, and leading plus) that
// are not valid HTML floating-point tokens.
func parseCSSHTMLFloatingPointRat(raw string) (*big.Rat, bool) {
	value := trimCSSWhitespace(raw)
	if value == "" {
		return nil, false
	}
	i := 0
	if value[i] == '-' {
		i++
	}
	integerDigits := 0
	for i < len(value) && value[i] >= '0' && value[i] <= '9' {
		i++
		integerDigits++
	}
	fractionDigits := 0
	if i < len(value) && value[i] == '.' {
		i++
		for i < len(value) && value[i] >= '0' && value[i] <= '9' {
			i++
			fractionDigits++
		}
	}
	if integerDigits == 0 && fractionDigits == 0 {
		return nil, false
	}
	if i < len(value) && (value[i] == 'e' || value[i] == 'E') {
		i++
		if i < len(value) && (value[i] == '+' || value[i] == '-') {
			i++
		}
		exponentDigits := 0
		for i < len(value) && value[i] >= '0' && value[i] <= '9' {
			i++
			exponentDigits++
		}
		if exponentDigits == 0 {
			return nil, false
		}
	}
	if i != len(value) {
		return nil, false
	}
	rat, ok := new(big.Rat).SetString(value)
	return rat, ok
}

func parseCSSHTMLFloatingPoint(raw string) (float64, bool) {
	rat, ok := parseCSSHTMLFloatingPointRat(raw)
	if !ok {
		return 0, false
	}
	value, _ := rat.Float64()
	if math.IsInf(value, 0) || math.IsNaN(value) {
		return 0, false
	}
	return value, true
}

func isCSSInputInRange(node *xhtml.Node) (bool, bool) {
	if node == nil || node.Type != xhtml.ElementNode || node.Namespace != "" || !equalCSSASCIIInsensitive(node.Data, "input") {
		return false, false
	}
	if !isCSSConstraintValidationCandidate(node) {
		return false, false
	}
	kind := "text"
	value, hasValue := "", false
	minValue, hasMin := "", false
	maxValue, hasMax := "", false
	for _, attr := range node.Attr {
		if attr.Namespace != "" {
			continue
		}
		switch asciiLower(attr.Key) {
		case "type":
			kind = asciiLower(attr.Val)
		case "value":
			value, hasValue = attr.Val, true
		case "min":
			minValue, hasMin = attr.Val, true
		case "max":
			maxValue, hasMax = attr.Val, true
		}
	}
	if kind != "number" && kind != "range" {
		return false, false
	}
	if kind == "range" {
		// Range controls always have a value. Missing, empty, and malformed
		// values are sanitized to the midpoint (or min when max < min).
		min, max := 0.0, 100.0
		if hasMin {
			if parsed, valid := parseCSSHTMLFloatingPoint(minValue); valid {
				min = parsed
			}
		}
		if hasMax {
			if parsed, valid := parseCSSHTMLFloatingPoint(maxValue); valid {
				max = parsed
			}
		}
		defaultValue := min
		if max >= min {
			defaultValue = min/2 + max/2
		}
		number := defaultValue
		if hasValue && trimCSSWhitespace(value) != "" {
			if parsed, valid := parseCSSHTMLFloatingPoint(value); valid {
				number = parsed
			}
		}
		if number < min {
			number = min
		}
		if max >= min && number > max {
			number = max
		}
		return true, true
	}
	min, validMin := 0.0, false
	max, validMax := 0.0, false
	if hasMin {
		min, validMin = parseCSSHTMLFloatingPoint(minValue)
	}
	if hasMax {
		max, validMax = parseCSSHTMLFloatingPoint(maxValue)
	}
	// Invalid min/max content attributes do not establish range limitations.
	if !validMin && !validMax {
		return false, false
	}
	if !hasValue || trimCSSWhitespace(value) == "" {
		return false, false
	}
	number, valid := parseCSSHTMLFloatingPoint(value)
	if !valid {
		return false, false
	}
	if validMin && number < min {
		return false, true
	}
	if validMax && number > max {
		return false, true
	}
	return true, true
}

// cssRadioFormOwner returns the form owner represented by static markup.
// An explicit form attribute takes precedence over ancestor form association.
func cssRadioFormOwner(node, treeRoot *xhtml.Node) *xhtml.Node {
	if node == nil || treeRoot == nil || node.Type != xhtml.ElementNode || node.Namespace != "" {
		return nil
	}
	if hasCSSAttribute(node, "form") {
		id := ""
		for _, attr := range node.Attr {
			if attr.Namespace == "" && asciiLower(attr.Key) == "form" {
				id = attr.Val
				break
			}
		}
		if id == "" {
			return nil
		}
		var firstMatch *xhtml.Node
		var visit func(*xhtml.Node)
		visit = func(current *xhtml.Node) {
			if current == nil || firstMatch != nil {
				return
			}
			if current.Type == xhtml.ElementNode && attribute(current, "id") == id {
				firstMatch = current
				return
			}
			for child := current.FirstChild; child != nil; child = child.NextSibling {
				visit(child)
				if firstMatch != nil {
					return
				}
			}
		}
		visit(treeRoot)
		if firstMatch != nil && firstMatch.Type == xhtml.ElementNode && firstMatch.Namespace == "" &&
			equalCSSASCIIInsensitive(firstMatch.Data, "form") {
			return firstMatch
		}
		return nil
	}
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if ancestor.Type == xhtml.ElementNode && ancestor.Namespace == "" && equalCSSASCIIInsensitive(ancestor.Data, "form") {
			return ancestor
		}
	}
	return nil
}

// isCSSRadioGroupIndeterminate reports the statically observable radio-group
// state. Radios are grouped by non-empty name, tree root, and form owner.
func isCSSRadioGroupIndeterminate(node *xhtml.Node) bool {
	if node == nil || node.Type != xhtml.ElementNode || node.Namespace != "" ||
		!equalCSSASCIIInsensitive(node.Data, "input") || cssInputType(node) != "radio" {
		return false
	}
	name, hasName := "", false
	for _, attr := range node.Attr {
		if attr.Namespace == "" && asciiLower(attr.Key) == "name" {
			name, hasName = attr.Val, true
			break
		}
	}
	if !hasName || name == "" {
		return false
	}
	treeRoot := node
	for treeRoot.Parent != nil {
		treeRoot = treeRoot.Parent
	}
	formOwner := cssRadioFormOwner(node, treeRoot)
	indeterminate := true
	var visit func(*xhtml.Node)
	visit = func(current *xhtml.Node) {
		if current == nil || !indeterminate {
			return
		}
		if current.Type == xhtml.ElementNode && current.Namespace == "" && equalCSSASCIIInsensitive(current.Data, "input") &&
			cssInputType(current) == "radio" {
			candidateName, candidateHasName := "", false
			for _, attr := range current.Attr {
				if attr.Namespace == "" && asciiLower(attr.Key) == "name" {
					candidateName, candidateHasName = attr.Val, true
					break
				}
			}
			if candidateHasName && candidateName == name &&
				cssRadioFormOwner(current, treeRoot) == formOwner && hasCSSAttribute(current, "checked") {
				indeterminate = false
				return
			}
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(treeRoot)
	return indeterminate
}

func cssInputType(node *xhtml.Node) string {
	for _, attr := range node.Attr {
		if attr.Namespace == "" && asciiLower(attr.Key) == "type" {
			kind := asciiLower(attr.Val)
			if kind != "" {
				return kind
			}
			break
		}
	}
	return "text"
}

// isCSSRequiredAttributeApplicable reports whether :required / :optional apply to an HTML control.
func isCSSRequiredAttributeApplicable(node *xhtml.Node) bool {
	if node == nil || node.Type != xhtml.ElementNode || node.Namespace != "" {
		return false
	}
	switch asciiLower(node.Data) {
	case "select", "textarea":
		return true
	case "input":
		switch cssInputType(node) {
		case "hidden", "button", "submit", "reset", "image", "range", "color":
			return false
		default:
			return true
		}
	default:
		return false
	}
}

// isCSSControlStaticallyInvalid reports whether a constraint-validation
// candidate is invalid according to the static attributes visible to this parser.
func isCSSControlStaticallyInvalid(node *xhtml.Node) bool {
	if !isCSSConstraintValidationCandidate(node) {
		return false
	}
	if mismatch, applicable := isCSSInputStepMismatch(node); applicable && mismatch {
		return true
	}
	if inRange, applicable := isCSSInputInRange(node); applicable && !inRange {
		return true
	}
	return !isCSSStaticallyValidControl(node)
}

// isCSSInputStepMismatch evaluates the static step constraint for number and
// range inputs. Rational arithmetic avoids false mismatches from float rounding.
func cssFloorRat(value *big.Rat) *big.Int {
	return new(big.Int).Div(value.Num(), value.Denom())
}

func cssCeilRat(value *big.Rat) *big.Int {
	floor := cssFloorRat(value)
	if new(big.Rat).SetInt(floor).Cmp(value) != 0 {
		floor.Add(floor, big.NewInt(1))
	}
	return floor
}

// nearestCSSRangeStepValue returns the nearest step-aligned value within the
// effective range. Exact ties prefer the greater value, per the HTML algorithm.
func nearestCSSRangeStepValue(value, base, step, min, max *big.Rat) (*big.Rat, bool) {
	if value == nil || base == nil || step == nil || min == nil || max == nil || step.Sign() <= 0 {
		return nil, false
	}
	lowerQuotient := new(big.Rat).Quo(new(big.Rat).Sub(min, base), step)
	lower := cssCeilRat(lowerQuotient)
	var upper *big.Int
	if max.Cmp(min) >= 0 {
		upperQuotient := new(big.Rat).Quo(new(big.Rat).Sub(max, base), step)
		upper = cssFloorRat(upperQuotient)
		if lower.Cmp(upper) > 0 {
			return nil, false
		}
	}
	quotient := new(big.Rat).Quo(new(big.Rat).Sub(value, base), step)
	nearest := cssFloorRat(quotient)
	fraction := new(big.Rat).Sub(quotient, new(big.Rat).SetInt(nearest))
	if new(big.Rat).Mul(fraction, big.NewRat(2, 1)).Cmp(big.NewRat(1, 1)) >= 0 {
		nearest.Add(nearest, big.NewInt(1))
	}
	if nearest.Cmp(lower) < 0 {
		nearest.Set(lower)
	}
	if upper != nil && nearest.Cmp(upper) > 0 {
		nearest.Set(upper)
	}
	return new(big.Rat).Add(base, new(big.Rat).Mul(step, new(big.Rat).SetInt(nearest))), true
}

func isCSSRangeInputStepMismatch(valueText string, hasValue bool, minText string, hasMin bool, maxText string, hasMax bool, stepText string, hasStep bool) bool {
	parse := func(raw string) (*big.Rat, bool) {
		return parseCSSHTMLFloatingPointRat(raw)
	}
	min := new(big.Rat)
	max := big.NewRat(100, 1)
	var minAttribute *big.Rat
	if hasMin {
		if parsed, ok := parse(minText); ok {
			min.Set(parsed)
			minAttribute = new(big.Rat).Set(parsed)
		}
	}
	if hasMax {
		if parsed, ok := parse(maxText); ok {
			max.Set(parsed)
		}
	}
	defaultValue := new(big.Rat).Set(min)
	if max.Cmp(min) >= 0 {
		defaultValue.Add(min, max)
		defaultValue.Quo(defaultValue, big.NewRat(2, 1))
	}
	value := new(big.Rat).Set(defaultValue)
	var valueAttribute *big.Rat
	if hasValue {
		if parsed, ok := parse(valueText); ok {
			valueAttribute = new(big.Rat).Set(parsed)
			value.Set(parsed)
		}
	}
	if value.Cmp(min) < 0 {
		value.Set(min)
	}
	if max.Cmp(min) >= 0 && value.Cmp(max) > 0 {
		value.Set(max)
	}

	if hasStep && equalCSSASCIIInsensitive(trimCSSWhitespace(stepText), "any") {
		return false
	}
	step := big.NewRat(1, 1)
	if hasStep {
		if parsed, ok := parse(stepText); ok && parsed.Sign() > 0 {
			step = parsed
		}
	}
	base := new(big.Rat)
	switch {
	case minAttribute != nil:
		base.Set(minAttribute)
	case valueAttribute != nil:
		base.Set(valueAttribute)
	}
	_, found := nearestCSSRangeStepValue(value, base, step, min, max)
	return !found
}

func isCSSInputStepMismatch(node *xhtml.Node) (bool, bool) {
	if node == nil || node.Type != xhtml.ElementNode ||
		!equalCSSASCIIInsensitive(node.Data, "input") {
		return false, false
	}
	kind := cssInputType(node)
	if kind != "number" && kind != "range" {
		return false, false
	}
	if !isCSSConstraintValidationCandidate(node) {
		return false, false
	}

	valueText, minText, maxText, stepText := "", "", "", ""
	hasValue, hasMin, hasMax, hasStep := false, false, false, false
	for _, attr := range node.Attr {
		if attr.Namespace != "" {
			continue
		}
		switch asciiLower(attr.Key) {
		case "value":
			valueText, hasValue = attr.Val, true
		case "min":
			minText, hasMin = attr.Val, true
		case "max":
			maxText, hasMax = attr.Val, true
		case "step":
			stepText, hasStep = attr.Val, true
		}
	}
	if kind == "range" {
		return isCSSRangeInputStepMismatch(valueText, hasValue, minText, hasMin, maxText, hasMax, stepText, hasStep), true
	}
	if !hasValue || trimCSSWhitespace(valueText) == "" {
		return false, true
	}
	value, ok := parseCSSHTMLFloatingPointRat(valueText)
	if !ok {
		return false, true
	}

	if hasStep && equalCSSASCIIInsensitive(trimCSSWhitespace(stepText), "any") {
		return false, true
	}
	step := big.NewRat(1, 1)
	if hasStep {
		if parsed, valid := parseCSSHTMLFloatingPointRat(stepText); valid && parsed.Sign() > 0 {
			step = parsed
		}
	}

	// HTML's step base is min when valid, otherwise the value content
	// attribute when valid, otherwise zero.
	base := new(big.Rat)
	if hasMin {
		if parsed, valid := parseCSSHTMLFloatingPointRat(minText); valid {
			base = parsed
		} else if valueBase, valid := parseCSSHTMLFloatingPointRat(valueText); valid {
			base = valueBase
		}
	} else if valueBase, valid := parseCSSHTMLFloatingPointRat(valueText); valid {
		base = valueBase
	}
	delta := new(big.Rat).Sub(value, base)
	quotient := new(big.Rat).Quo(delta, step)
	return quotient.Denom().Cmp(big.NewInt(1)) != 0, true
}

// isCSSAggregateValidityContainerInvalid evaluates the aggregate validity of
// form and fieldset elements. Forms include controls associated through form
// ownership, while fieldsets include descendant controls.
func isCSSAggregateValidityContainerInvalid(container *xhtml.Node) bool {
	if container == nil || container.Type != xhtml.ElementNode {
		return false
	}
	tag := asciiLower(container.Data)
	if tag != "form" && tag != "fieldset" {
		return false
	}
	treeRoot := container
	for treeRoot.Parent != nil {
		treeRoot = treeRoot.Parent
	}
	invalid := false
	var visit func(*xhtml.Node)
	visit = func(current *xhtml.Node) {
		if current == nil || invalid {
			return
		}
		if isCSSFormControl(current) {
			associated := false
			if tag == "form" {
				associated = cssRadioFormOwner(current, treeRoot) == container
			} else {
				for ancestor := current.Parent; ancestor != nil; ancestor = ancestor.Parent {
					if ancestor == container {
						associated = true
						break
					}
				}
			}
			if associated && isCSSControlStaticallyInvalid(current) {
				invalid = true
				return
			}
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	if tag == "form" {
		visit(treeRoot)
	} else {
		for child := container.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	return invalid
}

func isCSSFormControl(node *xhtml.Node) bool {
	if node == nil || node.Type != xhtml.ElementNode || node.Namespace != "" {
		return false
	}
	switch asciiLower(node.Data) {
	case "input", "select", "textarea":
		return true
	default:
		return false
	}
}

func isCSSInsideDatalist(node *xhtml.Node) bool {
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if ancestor.Type == xhtml.ElementNode && ancestor.Namespace == "" && equalCSSASCIIInsensitive(ancestor.Data, "datalist") {
			return true
		}
	}
	return false
}

func isCSSConstraintValidationCandidate(node *xhtml.Node) bool {
	if node == nil || node.Type != xhtml.ElementNode {
		return false
	}
	tag := asciiLower(node.Data)
	if tag != "input" && tag != "select" && tag != "textarea" {
		return false
	}
	if hasCSSAttribute(node, "disabled") || isCSSDisabledByFieldset(node) {
		return false
	}
	// Controls inside a datalist are barred from constraint validation.
	if isCSSInsideDatalist(node) {
		return false
	}
	if tag == "input" {
		kind := cssInputType(node)
		switch kind {
		case "hidden", "button", "submit", "reset", "image":
			return false
		}
	}
	// Readonly only bars constraint validation for controls to which the
	// readonly state applies. Unsupported readonly attributes (for example on
	// checkbox, radio, range, and color inputs) do not suppress validation.
	if tag == "textarea" && hasCSSAttribute(node, "readonly") {
		return false
	}
	if tag == "input" && hasCSSAttribute(node, "readonly") &&
		isCSSInputReadonlyApplicable(cssInputType(node)) {
		return false
	}
	return true
}

// isCSSOptionDisabled reports the static disabled state of an option,
// including inheritance from its containing optgroup.
// isCSSSelectPlaceholderOption reports whether option is the placeholder-label
// option of a required single-select control with display size one.
func isCSSSelectDisplaySizeOne(selectNode *xhtml.Node) bool {
	if selectNode == nil || selectNode.Type != xhtml.ElementNode || selectNode.Namespace != "" ||
		!equalCSSASCIIInsensitive(selectNode.Data, "select") || hasCSSAttribute(selectNode, "multiple") {
		return false
	}
	for _, attr := range selectNode.Attr {
		if attr.Namespace != "" || asciiLower(attr.Key) != "size" {
			continue
		}
		rawSize := trimCSSWhitespace(attr.Val)
		if rawSize == "" {
			return false
		}
		for i := 0; i < len(rawSize); i++ {
			if rawSize[i] < '0' || rawSize[i] > '9' {
				return false
			}
		}
		size, err := strconv.Atoi(rawSize)
		return err == nil && size == 1
	}
	// A non-multiple select without an explicit size has display size one.
	return true
}

func isCSSSelectPlaceholderOption(selectNode, option *xhtml.Node) bool {
	if selectNode == nil || option == nil || selectNode.Type != xhtml.ElementNode ||
		option.Type != xhtml.ElementNode || selectNode.Namespace != "" || option.Namespace != "" ||
		!equalCSSASCIIInsensitive(selectNode.Data, "select") ||
		!equalCSSASCIIInsensitive(option.Data, "option") || option.Parent != selectNode ||
		!isCSSSelectDisplaySizeOne(selectNode) {
		return false
	}
	var firstOption *xhtml.Node
	for child := selectNode.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == xhtml.ElementNode && child.Namespace == "" && equalCSSASCIIInsensitive(child.Data, "option") {
			firstOption = child
			break
		}
	}
	if firstOption != option {
		return false
	}
	if hasCSSAttribute(option, "value") {
		// An explicit value is used verbatim. Whitespace is not stripped:
		// only the exact empty string is the placeholder-label value.
		return attribute(option, "value") == ""
	}
	var collectText func(*xhtml.Node)
	var builder strings.Builder
	collectText = func(current *xhtml.Node) {
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == xhtml.TextNode {
				builder.WriteString(child.Data)
			} else if child.Type == xhtml.ElementNode {
				collectText(child)
			}
		}
	}
	collectText(option)
	// Without an explicit value, surrounding ASCII whitespace is stripped.
	return trimCSSWhitespace(builder.String()) == ""
}

func isCSSOptionDisabled(option *xhtml.Node) bool {
	if option == nil || option.Type != xhtml.ElementNode || option.Namespace != "" || !equalCSSASCIIInsensitive(option.Data, "option") {
		return false
	}
	if hasCSSAttribute(option, "disabled") {
		return true
	}
	parent := option.Parent
	return parent != nil && parent.Type == xhtml.ElementNode && parent.Namespace == "" &&
		equalCSSASCIIInsensitive(parent.Data, "optgroup") && hasCSSAttribute(parent, "disabled")
}

func cssSelectOptions(selectNode *xhtml.Node) []*xhtml.Node {
	if selectNode == nil || selectNode.Type != xhtml.ElementNode || selectNode.Namespace != "" ||
		!equalCSSASCIIInsensitive(selectNode.Data, "select") {
		return nil
	}
	var options []*xhtml.Node
	var visit func(*xhtml.Node, bool)
	visit = func(current *xhtml.Node, insideOptgroup bool) {
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			if child.Type != xhtml.ElementNode {
				continue
			}
			// A nested select or datalist owns a separate option context.
			if child.Namespace == "" && (equalCSSASCIIInsensitive(child.Data, "select") ||
				equalCSSASCIIInsensitive(child.Data, "datalist")) {
				continue
			}
			if child.Namespace == "" && equalCSSASCIIInsensitive(child.Data, "option") {
				options = append(options, child)
				// Option descendants are label content, not additional options.
				continue
			}
			if child.Namespace == "" && equalCSSASCIIInsensitive(child.Data, "optgroup") {
				// The option-list algorithm excludes an optgroup nested inside
				// another optgroup, including through intervening wrapper nodes.
				if insideOptgroup {
					continue
				}
				visit(child, true)
				continue
			}
			visit(child, insideOptgroup)
		}
	}
	visit(selectNode, false)
	return options
}

// isCSSRadioGroupMissingValue reports the required-group value-missing
// state represented by static radio markup. Every radio in a required group
// shares this state, even when only one member carries the required attribute.
func isCSSRadioGroupMissingValue(node *xhtml.Node) bool {
	if node == nil || node.Type != xhtml.ElementNode || node.Namespace != "" ||
		!equalCSSASCIIInsensitive(node.Data, "input") || cssInputType(node) != "radio" {
		return false
	}
	name, hasName := "", false
	for _, attr := range node.Attr {
		if attr.Namespace == "" && asciiLower(attr.Key) == "name" {
			name, hasName = attr.Val, true
			break
		}
	}
	if !hasName || name == "" {
		return false
	}
	treeRoot := node
	for treeRoot.Parent != nil {
		treeRoot = treeRoot.Parent
	}
	formOwner := cssRadioFormOwner(node, treeRoot)
	required, checked := false, false
	var visit func(*xhtml.Node)
	visit = func(current *xhtml.Node) {
		if current == nil {
			return
		}
		if current.Type == xhtml.ElementNode && current.Namespace == "" && equalCSSASCIIInsensitive(current.Data, "input") &&
			cssInputType(current) == "radio" {
			candidateName, candidateHasName := "", false
			for _, attr := range current.Attr {
				if attr.Namespace == "" && asciiLower(attr.Key) == "name" {
					candidateName, candidateHasName = attr.Val, true
					break
				}
			}
			if candidateHasName && candidateName == name &&
				cssRadioFormOwner(current, treeRoot) == formOwner {
				required = required || hasCSSAttribute(current, "required")
				checked = checked || hasCSSAttribute(current, "checked")
			}
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(treeRoot)
	return required && !checked
}

// isCSSValidEmailAddress checks the conservative static email-address
// syntax supported by this package. List separators are handled by the caller.
func isCSSValidEmailAddress(value string) bool {
	if value == "" || strings.Count(value, "@") != 1 ||
		strings.HasPrefix(value, "@") || strings.HasSuffix(value, "@") ||
		strings.ContainsAny(value, " \t\r\n,") {
		return false
	}
	return true
}

func isCSSStaticallyValidControl(node *xhtml.Node) bool {
	if !isCSSConstraintValidationCandidate(node) {
		return false
	}
	tag := asciiLower(node.Data)
	value := ""
	hasValue := false
	for _, attr := range node.Attr {
		if attr.Namespace == "" && asciiLower(attr.Key) == "value" {
			value, hasValue = attr.Val, true
			break
		}
	}
	if tag == "textarea" {
		value = ""
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == xhtml.TextNode {
				value += child.Data
			}
		}
		hasValue = true
	}
	if tag == "input" && cssInputType(node) == "radio" && isCSSRadioGroupMissingValue(node) {
		return false
	}
	// Radio requiredness is evaluated for the whole group above; unlike
	// text-like controls, radio inputs do not require a non-empty value attribute.
	if hasCSSAttribute(node, "required") && isCSSRequiredAttributeApplicable(node) &&
		!(tag == "input" && cssInputType(node) == "radio") {
		if tag == "select" {
			selected := false
			hasExplicitSelection := false
			options := cssSelectOptions(node)
			if hasCSSAttribute(node, "multiple") {
				for _, option := range options {
					if hasCSSAttribute(option, "selected") {
						hasExplicitSelection = true
						if !isCSSSelectPlaceholderOption(node, option) {
							selected = true
						}
					}
				}
			} else {
				// A single-select keeps only the last explicitly selected option in
				// tree order when malformed markup supplies more than one.
				var effectiveOption *xhtml.Node
				for _, option := range options {
					if hasCSSAttribute(option, "selected") {
						hasExplicitSelection = true
						effectiveOption = option
					}
				}
				if effectiveOption != nil {
					selected = !isCSSSelectPlaceholderOption(node, effectiveOption)
				}
			}
			if !hasExplicitSelection && isCSSSelectDisplaySizeOne(node) {
				// The implicit default is the first enabled option, not necessarily
				// the first option in the list.
				for _, option := range options {
					if !isCSSOptionDisabled(option) {
						selected = !isCSSSelectPlaceholderOption(node, option)
						break
					}
				}
			}
			if !selected {
				return false
			}
		} else if tag == "input" && cssInputType(node) == "checkbox" {
			// A required checkbox is value-missing when it is not checked; its
			// submitted value attribute does not determine checkedness.
			if !hasCSSAttribute(node, "checked") {
				return false
			}
		} else if !hasValue || value == "" {
			return false
		}
	}
	if tag == "input" {
		kind := "text"
		for _, attr := range node.Attr {
			if attr.Namespace == "" && asciiLower(attr.Key) == "type" {
				kind = asciiLower(attr.Val)
				break
			}
		}
		if kind == "email" && value != "" {
			if hasCSSAttribute(node, "multiple") {
				for _, address := range strings.Split(value, ",") {
					if !isCSSValidEmailAddress(trimCSSWhitespace(address)) {
						return false
					}
				}
			} else if !isCSSValidEmailAddress(value) {
				return false
			}
		}
		if kind == "url" && value != "" && !isCSSValidURL(value) {
			return false
		}
	}
	return true
}

// isCSSValidURL validates the statically observable parts of an absolute URL.
// Opaque and custom-scheme URLs are accepted; network schemes require a host.
func isCSSValidURL(value string) bool {
	if value == "" || strings.ContainsAny(value, " \t\r\n\f") {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	parsed, err := neturl.Parse(value)
	if err != nil || parsed.Scheme == "" {
		return false
	}
	switch asciiLower(parsed.Scheme) {
	case "http", "https", "ftp", "ws", "wss":
		return parsed.Hostname() != ""
	}
	return parsed.Opaque != "" || parsed.Host != "" || parsed.Path != ""
}

func isCSSSubmitButton(node *xhtml.Node) bool {
	if node == nil || node.Type != xhtml.ElementNode || node.Namespace != "" {
		return false
	}
	switch asciiLower(node.Data) {
	case "button":
		for _, attr := range node.Attr {
			if attr.Namespace == "" && asciiLower(attr.Key) == "type" {
				switch asciiLower(attr.Val) {
				case "button", "reset":
					return false
				default:
					// Missing, empty, and invalid button type values use the submit state.
					return true
				}
			}
		}
		return true
	case "input":
		for _, attr := range node.Attr {
			if attr.Namespace == "" && asciiLower(attr.Key) == "type" {
				kind := asciiLower(attr.Val)
				return kind == "submit" || kind == "image"
			}
		}
	}
	return false
}

func isCSSDefaultSubmitButton(node *xhtml.Node) bool {
	if !isCSSSubmitButton(node) {
		return false
	}
	treeRoot := node
	for treeRoot.Parent != nil {
		treeRoot = treeRoot.Parent
	}
	formOwner := cssRadioFormOwner(node, treeRoot)
	// The default button is defined for a form. Controls without a form
	// owner cannot be a form's default submit button.
	if formOwner == nil {
		return false
	}
	var first *xhtml.Node
	var visit func(*xhtml.Node)
	visit = func(current *xhtml.Node) {
		if current == nil || first != nil {
			return
		}
		if current.Type == xhtml.ElementNode && isCSSSubmitButton(current) &&
			cssRadioFormOwner(current, treeRoot) == formOwner {
			first = current
			return
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
			if first != nil {
				return
			}
		}
	}
	visit(treeRoot)
	return first == node
}

// isCSSInputReadonlyApplicable reports whether an input type supports the
// HTML readonly attribute. This set is broader than placeholder-capable types.
func isCSSInputReadonlyApplicable(inputType string) bool {
	switch inputType {
	case "hidden", "range", "color", "checkbox", "radio", "file",
		"submit", "image", "reset", "button":
		return false
	default:
		// Omitted, empty, and unrecognized types fall back to the Text state.
		return true
	}
}

// isCSSInputTextEntryType reports whether an input is in the HTML Text state
// or another text-entry state that supports read-write and placeholder-shown.
// Empty and unrecognized type values fall back to the Text state.
func isCSSInputTextEntryType(inputType string) bool {
	switch inputType {
	case "hidden", "date", "month", "week", "time", "datetime-local",
		"number", "range", "color", "checkbox", "radio", "file",
		"submit", "image", "reset", "button":
		return false
	default:
		return true
	}
}

// isCSSContentEditable resolves the nearest valid contenteditable state.
// Invalid attribute values inherit; explicit false stops inherited editing.
func isCSSContentEditable(node *xhtml.Node) bool {
	for current := node; current != nil; current = current.Parent {
		if current.Type != xhtml.ElementNode || current.Namespace != "" {
			continue
		}
		for _, attr := range current.Attr {
			if attr.Namespace != "" || asciiLower(attr.Key) != "contenteditable" {
				continue
			}
			switch asciiLower(attr.Val) {
			case "", "true", "plaintext-only":
				return true
			case "false":
				return false
			default:
				// Invalid values inherit from the nearest ancestor state.
			}
			break
		}
	}
	return false
}

// isCSSNestedEditableElement reports an editable descendant that is part of
// an already-editable ancestor's editing host rather than a separate host.
func isCSSNestedEditableElement(node *xhtml.Node) bool {
	if node == nil || node.Type != xhtml.ElementNode || node.Namespace != "" ||
		!isCSSContentEditable(node) {
		return false
	}
	for _, attr := range node.Attr {
		if attr.Namespace == "" && asciiLower(attr.Key) == "contenteditable" {
			return true
		}
	}
	return false
}

func matchesCSSStructuralPseudo(node *xhtml.Node, name string) bool {
	if node == nil || node.Type != xhtml.ElementNode {
		return false
	}
	if name == "scope" {
		return node.Parent != nil && node.Parent.Type == xhtml.DocumentNode
	}
	if name == "link" || name == "any-link" {
		if node.Namespace != "" || !hasCSSAttribute(node, "href") {
			return false
		}
		switch asciiLower(node.Data) {
		case "a", "area", "link":
			return true
		default:
			return false
		}
	}
	// These HTML state pseudo-classes do not apply to SVG / MathML lookalikes.
	if (name == "checked" || name == "default" || name == "indeterminate") && node.Namespace != "" {
		return false
	}
	if name == "read-only" || name == "read-write" {
		tag := asciiLower(node.Data)
		editable := false
		switch tag {
		case "textarea":
			if node.Namespace == "" {
				editable = !hasCSSAttribute(node, "readonly") && !hasCSSAttribute(node, "disabled") && !isCSSDisabledByFieldset(node)
			}
		case "input":
			if node.Namespace == "" {
				inputType := "text"
				for _, attr := range node.Attr {
					if attr.Namespace == "" && asciiLower(attr.Key) == "type" {
						inputType = asciiLower(attr.Val)
						break
					}
				}
				if isCSSInputReadonlyApplicable(inputType) {
					editable = !hasCSSAttribute(node, "readonly") && !hasCSSAttribute(node, "disabled") && !isCSSDisabledByFieldset(node)
				}
			}
		}
		if node.Type == xhtml.ElementNode && tag != "input" && tag != "textarea" {
			editable = isCSSContentEditable(node)
		}
		if name == "read-write" {
			return editable
		}
		return !editable
	}
	if name == "placeholder-shown" {
		if node.Namespace != "" {
			return false
		}
		tag := asciiLower(node.Data)
		switch tag {
		case "textarea":
			if !hasCSSAttribute(node, "placeholder") {
				return false
			}
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				if child.Type == xhtml.TextNode && child.Data != "" {
					return false
				}
			}
			return true
		case "input":
			if !hasCSSAttribute(node, "placeholder") {
				return false
			}
			inputType := "text"
			for _, attr := range node.Attr {
				if attr.Namespace == "" && asciiLower(attr.Key) == "type" {
					inputType = asciiLower(attr.Val)
					break
				}
			}
			if !isCSSInputTextEntryType(inputType) {
				return false
			}
			for _, attr := range node.Attr {
				if attr.Namespace == "" && asciiLower(attr.Key) == "value" && attr.Val != "" {
					return false
				}
			}
			return true
		default:
			return false
		}
	}
	if name == "indeterminate" {
		// Static markup represents progress indeterminacy through a missing value
		// attribute and radio-group indeterminacy through the absence of a checked
		// content attribute in the group. Checkbox IDL indeterminacy is runtime-only.
		if equalCSSASCIIInsensitive(node.Data, "progress") {
			return !hasCSSAttribute(node, "value")
		}
		return isCSSRadioGroupIndeterminate(node)
	}
	if name == "default" {
		switch asciiLower(node.Data) {
		case "input":
			inputType := cssInputType(node)
			if inputType == "checkbox" || inputType == "radio" {
				return hasCSSAttribute(node, "checked")
			}
			return (inputType == "submit" || inputType == "image") && isCSSDefaultSubmitButton(node)
		case "option":
			return hasCSSAttribute(node, "selected")
		case "button":
			return isCSSDefaultSubmitButton(node)
		default:
			return false
		}
	}
	if name == "checked" {
		switch asciiLower(node.Data) {
		case "input":
			inputType := cssInputType(node)
			return (inputType == "checkbox" || inputType == "radio") && hasCSSAttribute(node, "checked")
		case "option":
			return hasCSSAttribute(node, "selected")
		default:
			return false
		}
	}
	if name == "in-range" || name == "out-of-range" {
		inRange, applicable := isCSSInputInRange(node)
		if !applicable {
			return false
		}
		if name == "in-range" {
			return inRange
		}
		return !inRange
	}
	if name == "valid" || name == "invalid" {
		tag := asciiLower(node.Data)
		if tag == "form" || tag == "fieldset" {
			// Aggregate form validity is defined only for HTML form containers.
			if node.Namespace != "" {
				return false
			}
			invalid := isCSSAggregateValidityContainerInvalid(node)
			if name == "invalid" {
				return invalid
			}
			return !invalid
		}
		if !isCSSFormControl(node) {
			return false
		}
		// Validity pseudo-classes only apply to candidates for constraint
		// validation. Barred controls (including datalist descendants) match neither.
		candidate := isCSSConstraintValidationCandidate(node)
		if !candidate {
			return false
		}
		if mismatch, applicable := isCSSInputStepMismatch(node); applicable && mismatch {
			return name == "invalid"
		}
		if inRange, applicable := isCSSInputInRange(node); applicable && !inRange {
			return name == "invalid"
		}
		if name == "valid" {
			return isCSSStaticallyValidControl(node)
		}
		return !isCSSStaticallyValidControl(node)
	}
	if name == "required" || name == "optional" {
		if !isCSSRequiredAttributeApplicable(node) {
			return false
		}
		required := hasCSSAttribute(node, "required")
		if name == "required" {
			return required
		}
		return !required
	}
	if name == "enabled" || name == "disabled" {
		// These pseudo-classes apply to HTML form-associated elements only.
		// SVG / MathML elements with matching local names are not form controls.
		if node.Namespace != "" {
			return false
		}
		tag := asciiLower(node.Data)
		switch tag {
		case "button", "fieldset", "input", "optgroup", "option", "select", "textarea":
		default:
			return false
		}
		disabled := hasCSSAttribute(node, "disabled")
		if !disabled {
			switch tag {
			case "option":
				// An option is disabled by its own attribute or its containing optgroup,
				// not merely because the owning select is disabled.
				if node.Parent != nil && node.Parent.Type == xhtml.ElementNode && node.Parent.Namespace == "" &&
					equalCSSASCIIInsensitive(node.Parent.Data, "optgroup") {
					disabled = hasCSSAttribute(node.Parent, "disabled")
				}
			case "button", "input", "select", "textarea":
				disabled = isCSSDisabledByFieldset(node)
			}
		}
		if name == "disabled" {
			return disabled
		}
		return !disabled
	}
	if name == "root" {
		return node.Parent != nil && node.Parent.Type == xhtml.DocumentNode
	}
	if name == "empty" {
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == xhtml.ElementNode || child.Type == xhtml.TextNode && child.Data != "" {
				return false
			}
		}
		return true
	}
	if node.Parent == nil {
		return false
	}
	index, count := 0, 0
	for sibling := node.Parent.FirstChild; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type != xhtml.ElementNode {
			continue
		}
		if strings.HasSuffix(name, "-of-type") &&
			!sameCSSOfTypeIdentity(sibling, node) {
			continue
		}
		count++
		if sibling == node {
			index = count
		}
	}
	if index == 0 {
		return false
	}
	switch name {
	case "first-child", "first-of-type":
		return index == 1
	case "last-child", "last-of-type":
		return index == count
	case "only-child", "only-of-type":
		return count == 1
	}
	return false
}

func matchesCSSAttributeSelector(node *xhtml.Node, selector string) bool {
	return matchesCSSAttributeSelectorWithNamespaces(node, selector, nil)
}

func matchesCSSAttributeSelectorWithNamespaces(node *xhtml.Node, selector string, namespaces map[string]string) bool {
	name, operator, rawValue, flag, ok := parseCSSAttributeSelector(selector)
	if !ok {
		return false
	}
	prefix, localName, qualified, validName := splitCSSAttributeNamespace(name)
	if !validName {
		return false
	}
	expected := ""
	if operator != "" {
		var decoded bool
		if len(rawValue) >= 2 && (rawValue[0] == '"' || rawValue[0] == '\'') {
			expected, decoded = decodeCSSString(rawValue[1 : len(rawValue)-1])
		} else {
			expected, decoded = decodeCSSIdentifier(rawValue)
		}
		if !decoded {
			return false
		}
	}
	decodedName := localName
	for _, attr := range node.Attr {
		namespaceMatches := attr.Namespace == ""
		if qualified {
			switch prefix {
			case "":
				namespaceMatches = attr.Namespace == ""
			case "*":
				namespaceMatches = true
			default:
				uri, exists := namespaces[prefix]
				namespaceMatches = exists && cssAttributeNamespaceMatches(attr.Namespace, uri)
			}
		}
		if !namespaceMatches {
			continue
		}
		nameMatches := attr.Key == decodedName
		if node.Namespace == "" && attr.Namespace == "" {
			nameMatches = asciiLower(attr.Key) == asciiLower(decodedName)
		}
		if !nameMatches {
			continue
		}
		actual := attr.Val
		comparisonExpected := expected
		caseInsensitiveValue := flag == "i" ||
			(flag != "s" && node.Namespace == "" && attr.Namespace == "" && isHTMLCaseInsensitiveEnumeratedAttribute(decodedName))
		if caseInsensitiveValue {
			actual = asciiLower(actual)
			comparisonExpected = asciiLower(comparisonExpected)
		}
		matchesValue := false
		switch operator {
		case "":
			matchesValue = true
		case "=":
			matchesValue = actual == comparisonExpected
		case "~=":
			for _, token := range splitCSSWhitespace(actual) {
				if token == comparisonExpected {
					matchesValue = true
					break
				}
			}
		case "|=":
			matchesValue = actual == comparisonExpected || strings.HasPrefix(actual, comparisonExpected+"-")
		case "^=":
			matchesValue = comparisonExpected != "" && strings.HasPrefix(actual, comparisonExpected)
		case "$=":
			matchesValue = comparisonExpected != "" && strings.HasSuffix(actual, comparisonExpected)
		case "*=":
			matchesValue = comparisonExpected != "" && strings.Contains(actual, comparisonExpected)
		default:
			return false
		}
		if matchesValue {
			return true
		}
	}
	return false
}

// isHTMLCaseInsensitiveEnumeratedAttribute reports HTML attributes whose
// enumerated keyword values are ASCII case-insensitive by the HTML syntax.
func isHTMLCaseInsensitiveEnumeratedAttribute(name string) bool {
	switch asciiLower(name) {
	case "autocapitalize", "contenteditable", "dir", "draggable", "spellcheck", "translate":
		return true
	default:
		return false
	}
}

func cssAttributeNamespaceMatches(nodeNamespace, uri string) bool {
	if nodeNamespace == uri {
		return true
	}
	switch nodeNamespace {
	case "xlink":
		return uri == "http://www.w3.org/1999/xlink"
	case "xml":
		return uri == "http://www.w3.org/XML/1998/namespace"
	case "xmlns":
		return uri == "http://www.w3.org/2000/xmlns/"
	default:
		return false
	}
}

func asciiLower(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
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
		inline:  a.inline + b.inline,
		ids:     a.ids + b.ids,
		classes: a.classes + b.classes,
		types:   a.types + b.types,
	}
}

func cssCompoundSpecificity(part string) cssSpecificity {
	var score cssSpecificity
	typeNameEnd := len(part)
	for i := 0; i < len(part); i++ {
		if part[i] == '#' || part[i] == '.' || part[i] == '[' || part[i] == ':' {
			typeNameEnd = i
			break
		}
	}
	typeName := part[:typeNameEnd]
	if typeName != "" && typeName != "*" && !strings.HasSuffix(typeName, "|*") {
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
			if end < 0 {
				return score
			}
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
			for i < len(part) && (part[i] >= 'a' && part[i] <= 'z' || part[i] == '-') {
				i++
			}
			name := part[start:i]
			if i < len(part) && part[i] == '(' {
				end := findCSSFunctionEnd(part, i)
				if end < 0 {
					return score
				}
				switch name {
				case "not", "is":
					score = addCSSSpecificity(score, maxCSSSelectorListSpecificity(parseSelectorList(part[i+1:end])))
				case "nth-child", "nth-last-child":
					score.classes++
					_, selectorSource, hasOf, valid := splitCSSNthOfArgument(part[i+1 : end])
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
	if len(branches) == 0 {
		return nil, false
	}
	selectors := make([]cssSelector, 0, len(branches))
	for _, branch := range branches {
		branch = trimCSSWhitespaceAndBoundaryComments(branch)
		if branch == "" {
			return nil, false
		}
		tokens, ok := tokenizeCSSSelector(branch)
		if !ok || len(tokens) == 0 {
			return nil, false
		}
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
		validBranch := true
		for _, token := range tokens {
			if len(token) == 1 && strings.ContainsRune(">+~", rune(token[0])) {
				if pending != 0 {
					validBranch = false
					break
				}
				pending = token[0]
				continue
			}
			part, valid := normalizeCSSCompound(token)
			if !valid {
				validBranch = false
				break
			}
			if len(selector.parts) > 1 {
				if pending == 0 {
					pending = ' '
				}
				selector.combinators = append(selector.combinators, pending)
			}
			selector.parts = append(selector.parts, part)
			pending = 0
		}
		if !validBranch || pending != 0 || len(selector.parts) < 2 || len(selector.combinators) != len(selector.parts)-1 {
			return nil, false
		}
		selectors = append(selectors, selector)
	}
	// :has() takes an unforgiving relative-selector list: every branch must
	// be valid, including branches that contain only whitespace or comments.
	return selectors, len(selectors) == len(branches) && len(selectors) > 0
}

func serializeCSSRelativeSelectorList(selectors []cssSelector) string {
	branches := make([]string, 0, len(selectors))
	for _, selector := range selectors {
		var branch strings.Builder
		firstCombinator := selector.combinators[0]
		if firstCombinator != ' ' {
			branch.WriteByte(firstCombinator)
			branch.WriteByte(' ')
		}
		for i := 1; i < len(selector.parts); i++ {
			if i > 1 {
				combinator := selector.combinators[i-1]
				branch.WriteByte(' ')
				if combinator != ' ' {
					branch.WriteByte(combinator)
					branch.WriteByte(' ')
				}
			}
			branch.WriteString(serializeCSSSelectorPart(selector.parts[i]))
		}
		branches = append(branches, branch.String())
	}
	return strings.Join(branches, ", ")
}

func cssRelativeLeadingCombinator(selector cssSelector) byte {
	if len(selector.parts) > 1 && len(selector.combinators) > 1 &&
		strings.Contains(selector.parts[1], ":scope") {
		return selector.combinators[1]
	}
	if len(selector.combinators) == 0 {
		return 0
	}
	return selector.combinators[0]
}

func matchesCSSHas(anchor *xhtml.Node, selectors []cssSelector) bool {
	if anchor == nil || anchor.Type != xhtml.ElementNode {
		return false
	}

	// Reuse one explicit traversal stack across candidate regions. This avoids
	// allocating a fresh stack for each following-sibling subtree while still
	// keeping traversal iterative for deeply nested documents.
	stack := make([]*xhtml.Node, 0, 16)
	visitSubtree := func(root *xhtml.Node, includeRoot bool, visit func(*xhtml.Node) bool) bool {
		if root == nil {
			return false
		}
		if includeRoot && root.Type == xhtml.ElementNode && visit(root) {
			return true
		}

		// Text and comment nodes cannot contain element descendants, so skip them.
		stack = stack[:0]
		for child := root.LastChild; child != nil; child = child.PrevSibling {
			if child.Type == xhtml.ElementNode {
				stack = append(stack, child)
			}
		}
		for len(stack) > 0 {
			last := len(stack) - 1
			candidate := stack[last]
			stack = stack[:last]
			if visit(candidate) {
				return true
			}
			for child := candidate.LastChild; child != nil; child = child.PrevSibling {
				if child.Type == xhtml.ElementNode {
					stack = append(stack, child)
				}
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
		for _, combinator := range selector.combinators {
			if combinator == '~' {
				hasGeneralSibling = true
				break
			}
		}
		switch cssRelativeLeadingCombinator(selector) {
		case '+', '~':
			hasSiblingSelectors = true
		default:
			hasDescendantSelectors = true
		}
	}

	matchInRegion := func(candidate *xhtml.Node, siblingRegion, adjacentSiblingRegion bool) bool {
		for _, selector := range selectors {
			if len(selector.parts) < 2 || len(selector.combinators) == 0 {
				continue
			}
			leadingCombinator := cssRelativeLeadingCombinator(selector)
			if siblingRegion {
				if leadingCombinator != '+' && leadingCombinator != '~' {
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
		}) {
			return true
		}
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
			}) {
				return true
			}
			if !hasGeneralSibling {
				break
			}
		}
	}
	return false
}

// matchesCSSRelativeCompound binds an explicit :scope compound in a
// relative selector to the :has() anchor, not to the document element.
func matchesCSSRelativeCompound(node *xhtml.Node, part string, anchor *xhtml.Node, namespaces map[string]string, defaultNamespace *string) bool {
	// :scope keeps the :has() anchor as its reference even when nested inside
	// :is(), :where(), or :not(). Rewrite only actual pseudo tokens (not text
	// inside strings, comments, or attribute selectors) to a selector that has
	// the same truth value for this candidate and can use the normal matcher.
	part = rewriteCSSRelativeScope(part, node == anchor)
	return matchesCSSCompoundWithNamespaces(node, part, namespaces, defaultNamespace)
}

func rewriteCSSRelativeScope(selector string, isAnchor bool) string {
	var out strings.Builder
	for i := 0; i < len(selector); {
		if next, comment := skipCSSComment(selector, i); comment {
			out.WriteString(selector[i:next])
			i = next
			continue
		}
		if selector[i] == '\\' {
			next := consumeCSSEscape(selector, i)
			if next <= i {
				next = i + 1
			}
			out.WriteString(selector[i:next])
			i = next
			continue
		}
		if selector[i] == '"' || selector[i] == 39 {
			quote := selector[i]
			start := i
			i++
			for i < len(selector) {
				if selector[i] == '\\' {
					next := consumeCSSEscape(selector, i)
					if next <= i {
						next = i + 1
					}
					i = next
					continue
				}
				if selector[i] == quote {
					i++
					break
				}
				i++
			}
			out.WriteString(selector[start:i])
			continue
		}
		if selector[i] == '[' {
			end := findCSSAttributeSelectorEnd(selector, i)
			if end < 0 {
				out.WriteString(selector[i:])
				break
			}
			out.WriteString(selector[i : end+1])
			i = end + 1
			continue
		}
		if selector[i] == ':' && strings.HasPrefix(selector[i+1:], "scope") {
			end := i + 6
			boundary := end == len(selector)
			if !boundary {
				nextRune, _ := utf8.DecodeRuneInString(selector[end:])
				boundary = selector[end] != '\\' && !isCSSNameChar(nextRune)
			}
			if boundary {
				if isAnchor {
					out.WriteByte('*')
				} else {
					out.WriteString(":not(*)")
				}
				i = end
				continue
			}
		}
		out.WriteByte(selector[i])
		i++
	}
	return out.String()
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
		for index := len(selector.parts) - 1; index > 0; index-- {
			if current == nil || current.Type != xhtml.ElementNode ||
				!matchesCSSRelativeCompound(current, selector.parts[index], anchor, selector.namespaces, selector.defaultNamespace) {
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
			matchesCSSRelativeCompound(current, selector.parts[index], anchor, selector.namespaces, selector.defaultNamespace) {
			switch selector.combinators[index-1] {
			case '>':
				matched = match(current.Parent, index-1)
			case ' ':
				if current == anchor && index-1 == 0 && strings.Contains(selector.parts[index], ":scope") {
					matched = true
					break
				}
				for ancestor := current.Parent; ancestor != nil; ancestor = ancestor.Parent {
					if ancestor == anchor {
						// The synthetic first compound represents the anchor.
						// An explicit :scope compound may also match that same node.
						if index-1 == 0 {
							matched = true
						} else if strings.Contains(selector.parts[index-1], ":scope") {
							matched = match(ancestor, index-1)
						}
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
	if !ok {
		return cssSpecificity{}
	}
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

// computedCSSPropertyBaseURL returns the stylesheet URL of the winning direct
// declaration for a non-inherited property. Inline declarations use the
// document fallback URL. This keeps relative url() references anchored to the
// stylesheet that authored the winning background-image value.
func computedCSSPropertyBaseURL(node *xhtml.Node, rules []cssRule, property string) *neturl.URL {
	if node == nil {
		return nil
	}
	candidates := make(map[string]cssCandidate)
	for _, rule := range rules {
		for _, selector := range rule.selectors {
			if !selector.matches(node) {
				continue
			}
			specificity := selectorSpecificity(selector)
			if declaration, ok := rule.declarations[property]; ok {
				applyCandidate(candidates, property, cssCandidate{
					value: declaration.value, important: declaration.important,
					specificity: specificity, order: rule.order,
					declarationOrder: declaration.order, sourceURL: rule.sourceURL,
				})
			}
		}
	}
	if inline := attribute(node, "style"); inline != "" {
		if declaration, ok := parseCSSDeclarations(inline)[property]; ok {
			applyCandidate(candidates, property, cssCandidate{
				value: declaration.value, important: declaration.important,
				specificity: cssSpecificity{inline: 1}, order: int(^uint(0) >> 1),
				declarationOrder: declaration.order,
			})
		}
	}
	return candidates[property].sourceURL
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
			if isInheritedCSSProperty(property) {
				values[property] = value
			}
		}
	}
	// Custom properties inherit by default. If a local declaration becomes
	// invalid at computed-value time (including a dependency cycle), its
	// effective value is the inherited value, not an absent map entry.
	inheritedCustomProperties := make(map[string]string)
	for property, value := range values {
		if strings.HasPrefix(property, "--") {
			inheritedCustomProperties[property] = value
		}
	}
	candidates := make(map[string]cssCandidate)
	for _, rule := range rules {
		for _, selector := range rule.selectors {
			if !selector.matches(node) {
				continue
			}
			specificity := selectorSpecificity(selector)
			for property, declaration := range rule.declarations {
				applyCandidate(candidates, property, cssCandidate{value: declaration.value, important: declaration.important, specificity: specificity, order: rule.order, declarationOrder: declaration.order})
			}
		}
	}
	if inline := attribute(node, "style"); inline != "" {
		for property, declaration := range parseCSSDeclarations(inline) {
			applyCandidate(candidates, property, cssCandidate{value: declaration.value, important: declaration.important, specificity: cssSpecificity{inline: 1}, order: int(^uint(0) >> 1), declarationOrder: declaration.order})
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
		if strings.HasPrefix(property, "--") {
			customProperties[property] = value
		}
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
		if strings.HasPrefix(property, "--") {
			customProperties[property] = value
		}
	}
	// Expand variable-backed shorthands only after substitution. Apply each
	// resulting longhand as a candidate carrying the shorthand's original
	// importance, specificity, and source order so it competes normally with
	// independently authored longhand declarations.
	computedCandidates := make(map[string]cssCandidate, len(candidates))
	// Seed every authored candidate before expanding any variable-backed
	// shorthand. Otherwise map iteration can expand a shorthand first and a
	// later copy of its explicit longhand can overwrite the higher-priority
	// expanded candidate without cascade comparison.
	for property, candidate := range candidates {
		computedCandidates[property] = candidate
	}
	for property, candidate := range candidates {
		if strings.HasPrefix(property, "--") || !containsCSSVarFunction(candidate.value) {
			continue
		}
		resolved, ok := resolveCSSVariables(candidate.value, customProperties, nil)
		if !ok || isCSSWideKeywordComponent(trimCSSWhitespace(resolved)) ||
			!validCSSPropertyValue(property, resolved) {
			// A shorthand that becomes invalid at computed-value time behaves
			// as unset for each longhand it controls. Preserve cascade metadata
			// so lower-priority longhands do not reappear after substitution fails.
			invalidLonghands := expandCSSDeclaration(property, "unset")
			if property == "border" {
				invalidLonghands = map[string]string{
					"border-top-width":    "unset",
					"border-top-style":    "unset",
					"border-top-color":    "unset",
					"border-right-width":  "unset",
					"border-right-style":  "unset",
					"border-right-color":  "unset",
					"border-bottom-width": "unset",
					"border-bottom-style": "unset",
					"border-bottom-color": "unset",
					"border-left-width":   "unset",
					"border-left-style":   "unset",
					"border-left-color":   "unset",
				}
			}
			for expanded, expandedValue := range invalidLonghands {
				if expanded == property {
					continue
				}
				applyCandidate(computedCandidates, expanded, cssCandidate{
					value: expandedValue, important: candidate.important,
					specificity: candidate.specificity, order: candidate.order,
					declarationOrder: candidate.declarationOrder,
				})
			}
			if property == "margin" || property == "padding" || property == "border-width" || property == "border" {
				delete(values, property)
			}
			continue
		}
		expandedValues := expandCSSDeclaration(property, resolved)
		if property == "border" && containsCSSVarFunction(candidate.value) {
			expandedValues = expandCSSDeclarationInternal(property, resolved, true)
		}
		for expanded, expandedValue := range expandedValues {
			if expanded == property {
				continue
			}
			applyCandidate(computedCandidates, expanded, cssCandidate{
				value: expandedValue, important: candidate.important,
				specificity: candidate.specificity, order: candidate.order,
				declarationOrder: candidate.declarationOrder,
			})
		}
	}
	for property, candidate := range computedCandidates {
		if strings.HasPrefix(property, "--") {
			continue
		}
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
		if !ok {
			continue
		} // Invalid at computed-value time; retain modeled initial/inherited value.
		if trimCSSWhitespace(resolved) == "" ||
			asciiLower(resolved) == "inherit" ||
			asciiLower(resolved) == "initial" ||
			asciiLower(resolved) == "unset" ||
			!validCSSPropertyValue(property, resolved) {
			continue
		}
		if property == "font-weight" {
			resolved = resolveCSSRelativeFontWeight(resolved, values[property])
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
	if len(custom) == 0 {
		return nil
	}

	// Build both directions of the dependency graph. Missing references do
	// not contribute edges, and repeated references do not change SCCs.
	references := make(map[string][]string, len(custom))
	reverse := make(map[string][]string, len(custom))
	for name, value := range custom {
		parsed := cssCustomPropertyReferences(value)
		seen := make(map[string]struct{}, len(parsed))
		for _, dependency := range parsed {
			if _, exists := custom[dependency]; !exists {
				continue
			}
			if _, duplicate := seen[dependency]; duplicate {
				continue
			}
			seen[dependency] = struct{}{}
			references[name] = append(references[name], dependency)
			reverse[dependency] = append(reverse[dependency], name)
		}
	}

	// Kosaraju's algorithm uses iterative DFS in both passes. Unlike marking
	// only the active path on a back edge, SCC decomposition also finds cycle
	// members that reach an already-completed vertex through a cross edge.
	type frame struct {
		name string
		next int
	}
	visited := make(map[string]bool, len(custom))
	order := make([]string, 0, len(custom))
	frames := make([]frame, 0, len(custom))

	for root := range custom {
		if visited[root] {
			continue
		}
		visited[root] = true
		frames = append(frames, frame{name: root})
		for len(frames) > 0 {
			top := &frames[len(frames)-1]
			dependencies := references[top.name]
			if top.next < len(dependencies) {
				dependency := dependencies[top.next]
				top.next++
				if !visited[dependency] {
					visited[dependency] = true
					frames = append(frames, frame{name: dependency})
				}
				continue
			}
			order = append(order, top.name)
			frames = frames[:len(frames)-1]
		}
	}

	clear(visited)
	cycles := make(map[string]bool)
	stack := make([]string, 0, len(custom))
	for i := len(order) - 1; i >= 0; i-- {
		root := order[i]
		if visited[root] {
			continue
		}
		visited[root] = true
		stack = append(stack[:0], root)
		component := make([]string, 0, 1)
		for len(stack) > 0 {
			name := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			component = append(component, name)
			for _, predecessor := range reverse[name] {
				if !visited[predecessor] {
					visited[predecessor] = true
					stack = append(stack, predecessor)
				}
			}
		}

		if len(component) > 1 {
			for _, name := range component {
				cycles[name] = true
			}
			continue
		}
		for _, dependency := range references[root] {
			if dependency == root {
				cycles[root] = true
				break
			}
		}
	}
	return cycles
}

// cssCustomPropertyReferences extracts var() references without interpreting
// quoted or escaped text. It scans inside fallback arguments as well.

// skipCSSComment advances over a CSS comment. An unterminated comment consumes
// the remainder of the input, matching CSS comment tokenization at EOF.
func skipCSSComment(source string, start int) (int, bool) {
	if start < 0 || start+1 >= len(source) || source[start] != '/' || source[start+1] != '*' {
		return start, false
	}
	if end := strings.Index(source[start+2:], "*/"); end >= 0 {
		return start + 2 + end + 2, true
	}
	return len(source), true
}

func cssCustomPropertyReferences(value string) []string {
	var references []string
	for i := 0; i < len(value); {
		ch := value[i]
		if next, comment := skipCSSComment(value, i); comment {
			i = next
			continue
		}
		if ch == '"' || ch == 39 {
			quote := ch
			i++
			for i < len(value) {
				ch = value[i]
				if ch == '\\' {
					next := consumeCSSEscape(value, i)
					if next <= i {
						i++
					} else {
						i = next
					}
					continue
				}
				// CSS bad-string tokens end before an unescaped newline;
				// reprocess that newline as ordinary component whitespace.
				if ch == '\n' || ch == '\r' || ch == '\f' {
					break
				}
				i++
				if ch == quote {
					break
				}
			}
			continue
		}
		open, isVar := findCSSVarFunctionOpen(value, i)
		if !isVar {
			if ch == '\\' {
				next := consumeCSSEscape(value, i)
				if next <= i+1 {
					break
				}
				i = next
			} else {
				i++
			}
			continue
		}

		start := open + 1
		end := findCSSFunctionEnd(value, open)
		if end < 0 {
			break
		}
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

// resolveCSSRelativeFontWeight converts CSS relative weight keywords to the
// numeric computed value using the inherited computed weight. Keeping the
// result numeric is important for variable-font wght axis coordinates.
func resolveCSSRelativeFontWeight(value, inherited string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value != "bolder" && value != "lighter" {
		return value
	}
	parent := cssFontWeightCoordinate(inherited)
	if value == "bolder" {
		switch {
		case parent <= 350:
			return "400"
		case parent <= 550:
			return "700"
		default:
			return "900"
		}
	}
	switch {
	case parent <= 550:
		return "100"
	case parent <= 750:
		return "400"
	default:
		return "700"
	}
}

func applyCSSWideValue(values map[string]string, node *xhtml.Node, property, value string, rules []cssRule, cache map[*xhtml.Node]map[string]string) {
	switch {
	case asciiLower(value) == "inherit":
		if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
			if inherited, ok := computeNodeStyleCached(node.Parent, rules, cache)[property]; ok {
				values[property] = inherited
			} else {
				delete(values, property)
			}
		} else if strings.HasPrefix(property, "--") {
			delete(values, property)
		}
	case asciiLower(value) == "initial":
		if initial, ok := initialCSSValues[property]; ok {
			values[property] = initial
		} else {
			delete(values, property)
		}
	case asciiLower(value) == "unset":
		if isInheritedCSSProperty(property) {
			if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
				if inherited, ok := computeNodeStyleCached(node.Parent, rules, cache)[property]; ok {
					values[property] = inherited
				} else {
					delete(values, property)
				}
			} else if strings.HasPrefix(property, "--") {
				delete(values, property)
			}
		} else if initial, ok := initialCSSValues[property]; ok {
			values[property] = initial
		} else {
			delete(values, property)
		}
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
		if next, comment := skipCSSComment(value, i); comment {
			i = next
			continue
		}
		// var() is not evaluated inside quoted strings or escaped identifiers.
		if ch == '"' || ch == 39 {
			quote := ch
			out.WriteByte(ch)
			i++
			for i < len(value) {
				ch = value[i]
				if ch == '\\' {
					next := consumeCSSEscape(value, i)
					if next <= i {
						next = i + 1
					}
					out.WriteString(value[i:next])
					i = next
					continue
				}
				// Leave the newline for the outer scanner: it terminates a
				// CSS bad-string token and subsequent tokens remain active.
				if ch == '\n' || ch == '\r' || ch == '\f' {
					break
				}
				out.WriteByte(ch)
				i++
				if ch == quote {
					break
				}
			}
			continue
		}
		open, isVar := findCSSVarFunctionOpen(value, i)
		if !isVar {
			if ch == '\\' {
				next := consumeCSSEscape(value, i)
				if next <= i+1 {
					return "", false
				}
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
		if end < 0 {
			return "", false
		}
		name, fallback, hasFallback := splitCSSVarArguments(value[start:end])
		decodedName, validName := decodeCSSCustomPropertyName(name)
		if !validName {
			return "", false
		}
		resolved, ok := resolveCSSCustomPropertyWithCycle(decodedName, custom, stack, cycle)
		if !ok && hasFallback && (!*cycle || !inCustomProperty) {
			// A cycle invalidates custom properties along the active chain. An
			// outer use-site fallback may recover, but a fallback inside one of
			// those custom-property values must not break the cycle.
			if *cycle {
				*cycle = false
			}
			resolved, ok = resolveCSSVariablesWithCycle(fallback, custom, stack, cycle, inCustomProperty)
		}
		if *cycle {
			return "", false
		}
		if !ok {
			return "", false
		}
		out.WriteString(resolved)
		i = end + 1
	}
	return out.String(), true
}

// containsCSSVarFunction reports whether a value contains an actual var()
// function token, ignoring quoted strings and escaped identifiers.
func containsCSSVarFunction(value string) bool {
	for i := 0; i < len(value); {
		ch := value[i]
		if next, comment := skipCSSComment(value, i); comment {
			i = next
			continue
		}
		if ch == '"' || ch == '\'' {
			quote := ch
			i++
			for i < len(value) {
				if value[i] == '\\' {
					next := consumeCSSEscape(value, i)
					if next <= i {
						i++
					} else {
						i = next
					}
					continue
				}
				if value[i] == '\n' || value[i] == '\r' || value[i] == '\f' {
					break
				}
				if value[i] == quote {
					i++
					break
				}
				i++
			}
			continue
		}
		if ch == '\\' {
			if _, ok := findCSSVarFunctionOpen(value, i); ok {
				return true
			}
			i = consumeCSSEscape(value, i)
			continue
		}
		if _, ok := findCSSVarFunctionOpen(value, i); ok {
			return true
		}
		i++
	}
	return false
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
	var identifier strings.Builder
	end := start
	for end < len(source) {
		if next, comment := skipCSSComment(source, end); comment {
			// CSS comments are removed before tokenization, so a comment
			// embedded in an identifier does not split that identifier.
			end = next
			continue
		}
		if source[end] == '\\' {
			next := consumeCSSEscape(source, end)
			if next <= end+1 {
				return -1, false
			}
			identifier.WriteString(source[end:next])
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
		identifier.WriteString(source[end : end+size])
		end += size
	}
	if identifier.Len() == 0 || end >= len(source) || source[end] != '(' {
		return -1, false
	}
	decoded, ok := decodeCSSIdentifier(identifier.String())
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

// removeCSSComments removes comment tokens without changing quoted strings or
// escaped delimiters. It is used for the var() name token before identifier
// validation; fallback content is passed through the normal resolver instead.
func removeCSSComments(value string) string {
	var out strings.Builder
	for i := 0; i < len(value); {
		ch := value[i]
		if ch == '"' || ch == '\'' {
			quote := ch
			start := i
			i++
			for i < len(value) {
				if value[i] == '\\' {
					i = consumeCSSEscape(value, i)
					continue
				}
				if value[i] == quote {
					i++
					break
				}
				i++
			}
			out.WriteString(value[start:i])
			continue
		}
		if next, comment := skipCSSComment(value, i); comment {
			i = next
			continue
		}
		if ch == '\\' {
			next := consumeCSSEscape(value, i)
			if next <= i+1 {
				out.WriteByte(ch)
				i++
			} else {
				out.WriteString(value[i:next])
				i = next
			}
			continue
		}
		out.WriteByte(ch)
		i++
	}
	return out.String()
}

// trimCSSWhitespaceAndBoundaryComments removes CSS whitespace and comments
// only at the outer edges of a component-value sequence. Interior comments are
// preserved so callers that split tokens can defer comment elision until the
// value is actually interpreted.
func trimCSSWhitespaceAndBoundaryComments(source string) string {
	start, end := 0, len(source)
	for {
		for start < end && isCSSWhitespace(source[start]) {
			start++
		}
		if next, comment := skipCSSComment(source[:end], start); comment {
			start = next
			continue
		}
		break
	}
	for {
		for end > start && isCSSWhitespace(source[end-1]) {
			end--
		}
		if end-start < 4 || source[end-2] != '*' || source[end-1] != '/' {
			break
		}
		commentStart := strings.LastIndex(source[start:end], "/*")
		if commentStart < 0 {
			break
		}
		commentStart += start
		next, comment := skipCSSComment(source[:end], commentStart)
		if !comment || next != end {
			break
		}
		end = commentStart
	}
	for start < end && isCSSWhitespace(source[start]) {
		start++
	}
	for end > start && isCSSWhitespace(source[end-1]) {
		end--
	}
	return source[start:end]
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
				// CSS bad-string tokens end before an unescaped newline.
				// Continue at the next component value so a later top-level
				// comma can still delimit the var() fallback.
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if next, comment := skipCSSComment(argument, i); comment {
			i = next - 1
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
				return trimCSSWhitespace(removeCSSComments(argument[:i])), trimCSSWhitespaceAndBoundaryComments(argument[i+1:]), true
			}
		}
	}
	return trimCSSWhitespace(removeCSSComments(argument)), "", false
}

func resolveCSSCustomProperty(name string, custom map[string]string, stack map[string]bool) (string, bool) {
	cycle := false
	resolved, ok := resolveCSSCustomPropertyWithCycle(name, custom, stack, &cycle)
	return resolved, ok && !cycle
}

func resolveCSSCustomPropertyWithCycle(name string, custom map[string]string, stack map[string]bool, cycle *bool) (string, bool) {
	value, ok := custom[name]
	if !ok {
		return "", false
	}
	if stack[name] {
		*cycle = true
		return "", false
	}
	if stack == nil {
		stack = make(map[string]bool)
	}
	stack[name] = true
	resolved, valid := resolveCSSVariablesWithCycle(value, custom, stack, cycle, true)
	delete(stack, name)
	return resolved, valid && !*cycle
}

func applyCandidate(candidates map[string]cssCandidate, property string, next cssCandidate) {
	current, exists := candidates[property]
	if !exists || next.important && !current.important ||
		next.important == current.important && (next.specificity.compare(current.specificity) > 0 ||
			next.specificity.compare(current.specificity) == 0 &&
				(next.order > current.order || next.order == current.order && next.declarationOrder >= current.declarationOrder)) {
		candidates[property] = next
	}
}

func defaultDisplay(tag string) string {
	switch tag {
	case "html", "body", "address", "article", "aside", "blockquote", "div", "dl", "fieldset", "figcaption", "figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hr", "main", "nav", "ol", "p", "pre", "section", "table", "ul":
		return "block"
	case "li":
		return "list-item"
	case "head", "script", "style", "title", "meta", "link", "template":
		return "none"
	case "strong", "b":
		return "inline"
	default:
		return "inline"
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

// hasCSSNumberPrefix reports whether source begins with a CSS number token.
// It intentionally permits a following unit name or escape to be parsed by
// the caller; exponent notation is included for dimension token boundaries.
func hasCSSNumberPrefix(source string) bool {
	i := 0
	if i < len(source) && (source[i] == '+' || source[i] == '-') {
		i++
	}
	digits := 0
	for i < len(source) && source[i] >= '0' && source[i] <= '9' {
		i++
		digits++
	}
	if i < len(source) && source[i] == '.' {
		i++
		for i < len(source) && source[i] >= '0' && source[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(source) && (source[i] == 'e' || source[i] == 'E') {
		exponent := i + 1
		if exponent < len(source) && (source[exponent] == '+' || source[exponent] == '-') {
			exponent++
		}
		startDigits := exponent
		for exponent < len(source) && source[exponent] >= '0' && source[exponent] <= '9' {
			exponent++
		}
		if exponent > startDigits {
			i = exponent
		}
	}
	return true
}

// cssEscapeEndsNumericDimension reports whether a hexadecimal escape's
// optional whitespace terminator ends a numeric dimension token. In an
// ordinary identifier the same whitespace is consumed as part of the escape,
// allowing the identifier to continue (for example, "t\\68 in").
func cssEscapeEndsNumericDimension(source string, tokenStart, slash, escapeEnd int) bool {
	if tokenStart < 0 || tokenStart >= slash || escapeEnd <= slash+1 || escapeEnd > len(source) {
		return false
	}
	i := tokenStart
	if source[i] == '+' || source[i] == '-' {
		i++
	}
	integerStart := i
	for i < slash && source[i] >= '0' && source[i] <= '9' {
		i++
	}
	integerDigits := i - integerStart
	fractionDigits := 0
	if i < slash && source[i] == '.' {
		i++
		fractionStart := i
		for i < slash && source[i] >= '0' && source[i] <= '9' {
			i++
		}
		fractionDigits = i - fractionStart
	}
	// A decimal point alone is not a CSS number.
	if integerDigits == 0 && fractionDigits == 0 {
		return false
	}
	// Exponents are part of the numeric representation, not the unit.
	if i < slash && (source[i] == 'e' || source[i] == 'E') {
		j := i + 1
		if j < slash && (source[j] == '+' || source[j] == '-') {
			j++
		}
		start := j
		for j < slash && source[j] >= '0' && source[j] <= '9' {
			j++
		}
		if j > start {
			i = j
		}
	}
	return i < slash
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
				continue
			} else if ch == quote {
				quote = 0
				continue
			} else if ch != '\n' && ch != '\r' && ch != '\f' {
				continue
			}
			// An unescaped newline terminates a CSS bad-string token.
			// Do not consume it here: the outer whitespace handling below
			// must reprocess it as a component-value separator.
			quote = 0
		}
		if ch == '\\' {
			next := consumeCSSEscape(source, i)
			if start < 0 {
				start = i
			}
			// The optional whitespace after a hexadecimal escape normally
			// remains inside an identifier. For a numeric dimension, however,
			// it terminates the unit token and must also separate the next
			// component (while being excluded from the returned token text).
			if next > i && next <= len(source) && isCSSWhitespace(source[next-1]) &&
				cssEscapeEndsNumericDimension(source, start, i, next) {
				end := next - 1
				if source[next-1] == '\n' && end > i && source[end-1] == '\r' {
					end--
				}
				if end > start {
					parts = append(parts, source[start:end])
				}
				start = -1
				i = next - 1
				continue
			}
			i = next - 1
			continue
		}
		if ch == '"' || ch == '\'' {
			if start < 0 {
				start = i
			}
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
				if matches {
					stack = stack[:len(stack)-1]
				}
			}
		}
		if isCSSWhitespace(ch) && len(stack) == 0 {
			if start >= 0 {
				parts = append(parts, source[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		parts = append(parts, source[start:])
	}
	return parts
}

// isCSSWideKeywordComponent reports CSS-wide keywords that cannot be mixed
// with other components in a shorthand value.
func isCSSWideKeywordComponent(value string) bool {
	decoded, valid := decodeCSSIdentifier(value)
	if !valid {
		return false
	}
	switch asciiLower(decoded) {
	case "inherit", "initial", "unset", "revert", "revert-layer":
		return true
	default:
		return false
	}
}

// isCSSBorderWidthComponent reports whether a border shorthand token belongs
// to the supported border-width subset.
func isCSSBorderWidthComponent(value string) bool {
	// Dimensions and zero are numeric tokens, not CSS identifiers.
	// Decode escapes only in the unit, preserving the numeric token boundary.
	// Decoding the entire token could turn an escaped digit into part of the number.
	unit := 0
	if unit < len(value) && (value[unit] == '+' || value[unit] == '-') {
		unit++
	}
	for unit < len(value) && value[unit] >= '0' && value[unit] <= '9' {
		unit++
	}
	if unit < len(value) && value[unit] == '.' {
		unit++
		for unit < len(value) && value[unit] >= '0' && value[unit] <= '9' {
			unit++
		}
	}
	if unit < len(value) && (value[unit] == 'e' || value[unit] == 'E') {
		j := unit + 1
		if j < len(value) && (value[j] == '+' || value[j] == '-') {
			j++
		}
		start := j
		for j < len(value) && value[j] >= '0' && value[j] <= '9' {
			j++
		}
		if j > start {
			unit = j
		}
	}
	if unit > 0 {
		if decodedUnit, ok := decodeCSSIdentifier(value[unit:]); ok {
			if width, ok := layoutLengthValue(value[:unit] + decodedUnit); ok && width >= 0 {
				return true
			}
		}
	}
	decoded, valid := decodeCSSIdentifier(value)
	if !valid {
		return false
	}
	switch asciiLower(decoded) {
	case "thin", "medium", "thick":
		return true
	}
	return false
}

// expandCSSDeclaration expands the supported box-model shorthand subset.
func expandCSSDeclaration(property, value string) map[string]string {
	return expandCSSDeclarationInternal(property, value, false)
}

// expandCSSDeclarationInternal optionally tolerates repeated non-width
// components when a border shorthand has already undergone var() substitution.
// The ordinary authored shorthand parser remains strict.
func expandCSSDeclarationInternal(property, value string, allowRepeatedNonWidth bool) map[string]string {
	parts := splitCSSWhitespace(value)
	if property == "margin" || property == "padding" || property == "border-width" {
		if len(parts) < 1 || len(parts) > 4 {
			return map[string]string{property: value}
		}
		top, right, bottom, left := parts[0], parts[0], parts[0], parts[0]
		if len(parts) > 1 {
			right, left = parts[1], parts[1]
		}
		if len(parts) > 2 {
			bottom = parts[2]
		}
		if len(parts) > 3 {
			left = parts[3]
		}
		prefix, suffix := property, ""
		if property == "border-width" {
			prefix, suffix = "border", "-width"
		}
		return map[string]string{prefix + "-top" + suffix: top, prefix + "-right" + suffix: right,
			prefix + "-bottom" + suffix: bottom, prefix + "-left" + suffix: left}
	}
	if property == "overflow" {
		if len(parts) < 1 || len(parts) > 2 {
			return map[string]string{property: value}
		}
		x, y := parts[0], parts[0]
		if len(parts) == 2 {
			y = parts[1]
		}
		return map[string]string{"overflow-x": x, "overflow-y": y, property: value}
	}
	// Expand side and all-edge border shorthands into the supported
	// width, style, and color longhands. Unknown tokens keep the shorthand
	// intact rather than partially applying an invalid declaration.
	borderStyle := func(part string) bool {
		decoded, ok := decodeCSSIdentifier(part)
		if !ok {
			return false
		}
		switch asciiLower(decoded) {
		case "none", "hidden", "dotted", "dashed", "solid", "double", "groove", "ridge", "inset", "outset":
			return true
		}
		return false
	}
	borderColor := func(part string) bool {
		decoded, ok := decodeCSSIdentifier(part)
		if !ok {
			return false
		}
		if strings.EqualFold(decoded, "currentcolor") {
			return true
		}
		_, err := parseRasterColor(decoded)
		return err == nil
	}
	expandBorder := func(sides []string) map[string]string {
		width, style, color := "", "", ""
		for _, part := range parts {
			if isCSSWideKeywordComponent(part) {
				return map[string]string{property: value}
			}
			switch {
			case isCSSBorderWidthComponent(part):
				if width != "" {
					return map[string]string{property: value}
				}
				width = part
			case borderStyle(part):
				// Repeated non-width components invalidate an authored shorthand.
				// Variable-substituted shorthand expansion separately preserves
				// an unambiguous width candidate for the supported computed subset.
				if style != "" && !allowRepeatedNonWidth {
					return map[string]string{property: value}
				}
				if style == "" {
					style = part
				}
			case borderColor(part):
				if color != "" && !allowRepeatedNonWidth {
					return map[string]string{property: value}
				}
				if color == "" {
					color = part
				}
			default:
				return map[string]string{property: value}
			}
		}
		result := make(map[string]string, len(sides)*3)
		for _, side := range sides {
			if width != "" {
				result["border-"+side+"-width"] = width
			}
			if style != "" {
				result["border-"+side+"-style"] = style
			}
			if color != "" {
				result["border-"+side+"-color"] = color
			}
		}
		if len(result) == 0 {
			return map[string]string{property: value}
		}
		return result
	}
	for _, side := range []string{"top", "right", "bottom", "left"} {
		if property == "border-"+side {
			return expandBorder([]string{side})
		}
	}
	if property == "border" {
		return expandBorder([]string{"top", "right", "bottom", "left"})
	}
	return map[string]string{property: value}
}

// ParseInlineStyle parses a style attribute into normalized property/value pairs.
func ParseInlineStyle(source string) map[string]string {
	declarations := parseCSSDeclarations(source)
	result := make(map[string]string, len(declarations))
	for property, declaration := range declarations {
		value := declaration.value
		if declaration.important {
			value += " !important"
		}
		result[property] = value
	}
	return result
}

// CSSNumber parses a unitless numeric CSS value.
func CSSNumber(value string) (float64, bool) {
	number, err := strconv.ParseFloat(trimCSSWhitespace(value), 64)
	return number, err == nil
}

// CSSFontFaceSource describes one source candidate in an @font-face src list.
// URL is populated for url() sources; Local is populated for local() sources.
// The parser preserves source order so a later loader can try candidates in order.
type CSSFontFaceSource struct {
	URL    string
	Local  string
	Format string
	Tech   []string
}

// CSSFontFace contains the supported descriptors from one @font-face rule.
// Unsupported descriptors are ignored; source order and the original family
// spelling are retained for subsequent font matching and resource discovery.
type CSSFontFace struct {
	Family       string
	Sources      []CSSFontFaceSource
	Style        string
	Weight       string
	Stretch      string
	Display      string
	UnicodeRange string
	Media        string
	Supports     []string
}

// parseCSSFontFaces extracts @font-face rules from a stylesheet without doing
// network I/O. Nested @media and @supports blocks are traversed; other at-rules
// and ordinary style rules are skipped. A nesting limit protects malformed CSS.
func parseCSSFontFaces(source string) []CSSFontFace {
	return parseCSSFontFacesNested(source, 0, "", nil)
}

func parseCSSFontFacesNested(source string, depth int, activeMedia string, activeSupports []string) []CSSFontFace {
	if depth > 16 {
		return nil
	}
	var faces []CSSFontFace
	for len(source) > 0 {
		open := findCSSBlockStart(source)
		semicolon := findCSSStatementEnd(source)
		if semicolon >= 0 && (open < 0 || semicolon < open) {
			source = source[semicolon+1:]
			continue
		}
		if open < 0 {
			break
		}
		header := trimCSSWhitespace(stripCSSComments(source[:open]))
		close := findCSSBlockEnd(source, open)
		if close < 0 {
			break
		}
		body := source[open+1 : close]
		source = source[close+1:]
		if !strings.HasPrefix(header, "@") {
			continue
		}
		name, nameEnd := cssAtRuleNameToken(header)
		condition := trimCSSWhitespace(header[nameEnd:])
		switch name {
		case "font-face":
			if face, ok := parseCSSFontFace(body); ok {
				face.Media = activeMedia
				face.Supports = append([]string(nil), activeSupports...)
				faces = append(faces, face)
			}
		case "media":
			if condition != "" {
				combined := combineCSSMediaConditions(activeMedia, condition)
				faces = append(faces, parseCSSFontFacesNested(body, depth+1, combined, activeSupports)...)
			}
		case "supports":
			if condition != "" {
				combined := append(append([]string(nil), activeSupports...), condition)
				faces = append(faces, parseCSSFontFacesNested(body, depth+1, activeMedia, combined)...)
			}
		}
	}
	return faces
}

func parseCSSFontFace(body string) (CSSFontFace, bool) {
	// An invalid unicode-range must not silently turn an otherwise
	// unrestricted @font-face into a match for every character. Descriptor
	// collection drops invalid declarations while retaining earlier valid
	// declarations, so only reject when no valid value survived.
	invalidUnicodeRange := false
	for _, item := range splitCSS(stripCSSComments(body), ';') {
		colon := findCSSDeclarationColon(item)
		if colon < 1 {
			continue
		}
		property, valid := decodeCSSIdentifier(trimCSSWhitespace(item[:colon]))
		if !valid || asciiLower(property) != "unicode-range" {
			continue
		}
		value := trimCSSWhitespace(item[colon+1:])
		if value != "" {
			if _, valid := parseSFNTUnicodeRangesWithValidity(value); !valid {
				invalidUnicodeRange = true
			}
		}
	}
	declarations := parseCSSFontFaceDescriptors(body)
	if invalidUnicodeRange && declarations["unicode-range"] == "" {
		return CSSFontFace{}, false
	}
	family, ok := parseCSSFontFaceFamilyName(declarations["font-family"])
	if !ok {
		return CSSFontFace{}, false
	}
	src := declarations["src"]
	if strings.TrimSpace(src) == "" {
		return CSSFontFace{}, false
	}
	unicodeRange := strings.TrimSpace(declarations["unicode-range"])
	if unicodeRange != "" {
		if _, valid := parseSFNTUnicodeRangesWithValidity(unicodeRange); !valid {
			return CSSFontFace{}, false
		}
	}
	// Invalid matching descriptors are ignored independently, leaving the
	// CSS @font-face initial values in effect rather than inheriting the
	// downloaded font's intrinsic style, weight, or width metadata.
	style := descriptorOrDefault(declarations, "font-style", "normal")
	if _, _, _, valid := parseCSSFontStyleDescriptor(style); !valid {
		style = "normal"
	}
	weight := descriptorOrDefault(declarations, "font-weight", "normal")
	if _, _, valid := cssFontWeightRange(weight); !valid {
		weight = "normal"
	}
	stretch := descriptorOrDefault(declarations, "font-stretch", "normal")
	if _, _, valid := cssFontStretchRange(stretch); !valid {
		stretch = "normal"
	}
	face := CSSFontFace{
		Family: family, Sources: parseCSSFontFaceSources(src),
		Style: style, Weight: weight, Stretch: stretch,
		Display:      descriptorOrDefault(declarations, "font-display", "auto"),
		UnicodeRange: unicodeRange,
	}
	if len(face.Sources) == 0 {
		return CSSFontFace{}, false
	}
	return face, true
}

func parseCSSFontFaceDescriptors(body string) map[string]string {
	result := make(map[string]string)
	for _, item := range splitCSS(stripCSSComments(body), ';') {
		colon := findCSSDeclarationColon(item)
		if colon < 1 {
			continue
		}
		property, ok := decodeCSSIdentifier(trimCSSWhitespace(item[:colon]))
		if !ok {
			continue
		}
		property = asciiLower(property)
		value := trimCSSWhitespace(item[colon+1:])
		if value == "" || findCSSImportantSuffix(value) >= 0 || !cssFontFaceDescriptorValueValid(property, value) {
			continue
		}
		result[property] = value
	}
	return result
}

// cssFontFaceDescriptorValueValid keeps invalid declarations out of the
// descriptor map. This preserves an earlier valid declaration when a later
// duplicate is malformed, matching CSS declaration-list error recovery.
func parseCSSFontFaceFamilyName(value string) (string, bool) {
	value = trimCSSWhitespace(value)
	if value == "" {
		return "", false
	}
	if value[0] == '"' || value[0] == 0x27 {
		if len(value) < 2 || value[len(value)-1] != value[0] {
			return "", false
		}
		// A CSS string ends at its first unescaped matching quote. Do not
		// accept trailing tokens or raw newlines merely because the value
		// happens to end with another quote.
		for i := 1; i < len(value)-1; i++ {
			ch := value[i]
			if ch == '\\' {
				next := consumeCSSEscape(value, i)
				if next <= i+1 || next > len(value) {
					return "", false
				}
				i = next - 1
				continue
			}
			if ch == value[0] || ch == '\n' || ch == '\r' || ch == '\f' {
				return "", false
			}
		}
		decoded, ok := decodeCSSString(value[1 : len(value)-1])
		decoded = strings.TrimSpace(decoded)
		return decoded, ok && decoded != ""
	}

	// The unquoted <family-name> form is one or more CSS custom identifiers.
	// Reject CSS-wide/default keywords rather than treating them as a family.
	var parts []string
	for i := 0; i < len(value); {
		for i < len(value) && isCSSWhitespace(value[i]) {
			i++
		}
		if i == len(value) {
			break
		}
		start := i
		for i < len(value) && !isCSSWhitespace(value[i]) {
			if value[i] == '\\' {
				next := consumeCSSEscape(value, i)
				if next <= i+1 || next > len(value) || value[i+1] == '\n' || value[i+1] == '\r' || value[i+1] == '\f' {
					return "", false
				}
				i = next
				continue
			}
			_, size := utf8.DecodeRuneInString(value[i:])
			i += size
		}
		identifier := value[start:i]
		if !validCSSFontFamilyIdentifier(identifier) {
			return "", false
		}
		decoded, ok := decodeCSSIdentifier(identifier)
		if !ok || decoded == "" {
			return "", false
		}
		switch strings.ToLower(decoded) {
		case "initial", "inherit", "unset", "revert", "revert-layer", "default":
			return "", false
		}
		parts = append(parts, decoded)
	}
	if len(parts) == 0 {
		return "", false
	}
	return strings.Join(parts, " "), true
}

// validCSSFontFamilyIdentifier validates the source spelling of one CSS
// identifier. Validation must happen before escape decoding because a valid
// escaped space becomes whitespace in the decoded family name.
func validCSSFontFamilyIdentifier(source string) bool {
	if source == "" {
		return false
	}
	i := 0
	if source[i] == '-' {
		i++
		if i == len(source) {
			return false
		}
		if source[i] == '-' {
			i++
		} else if source[i] != '\\' {
			r, size := utf8.DecodeRuneInString(source[i:])
			if !isCSSNameStart(r) {
				return false
			}
			i += size
		}
	} else if source[i] != '\\' {
		r, size := utf8.DecodeRuneInString(source[i:])
		if !isCSSNameStart(r) {
			return false
		}
		i += size
	}
	for i < len(source) {
		if source[i] == '\\' {
			next := consumeCSSEscape(source, i)
			if next <= i+1 || next > len(source) || source[i+1] == '\n' || source[i+1] == '\r' || source[i+1] == '\f' {
				return false
			}
			i = next
			continue
		}
		r, size := utf8.DecodeRuneInString(source[i:])
		if !isCSSNameChar(r) {
			return false
		}
		i += size
	}
	return true
}

func cssFontFaceDescriptorValueValid(property, value string) bool {
	switch property {
	case "font-family":
		_, ok := parseCSSFontFaceFamilyName(value)
		return ok
	case "src":
		return len(parseCSSFontFaceSources(value)) != 0
	case "font-style":
		_, _, _, valid := parseCSSFontStyleDescriptor(value)
		return valid
	case "font-weight":
		_, _, valid := cssFontWeightRange(value)
		return valid
	case "font-stretch":
		_, _, valid := cssFontStretchRange(value)
		return valid
	case "unicode-range":
		_, valid := parseSFNTUnicodeRangesWithValidity(value)
		return valid
	case "font-display":
		switch asciiLower(trimCSSWhitespace(value)) {
		case "auto", "block", "swap", "fallback", "optional":
			return true
		default:
			return false
		}
	default:
		// Unsupported descriptors are ignored by this implementation and
		// must not affect any supported descriptor's value.
		return true
	}
}

func descriptorOrDefault(declarations map[string]string, name, fallback string) string {
	if value := strings.TrimSpace(declarations[name]); value != "" {
		return value
	}
	return fallback
}

// cssFontFaceFunctionArgument finds a top-level CSS function and returns its
// raw argument. Nested functions, quoted strings, and escaped characters are
// skipped, so text such as "tech(variations)" inside a url() is never treated
// as a source descriptor.
func cssFontFaceFunctionArgument(item, function string) (string, bool) {
	depth := 0
	var quote byte
	for i := 0; i < len(item); i++ {
		ch := item[i]
		if quote != 0 {
			if ch == '\\' {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '\\' {
			i++
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if ch == '(' {
			depth++
			continue
		}
		if ch == ')' {
			if depth > 0 {
				depth--
			}
			continue
		}
		if depth != 0 || i+len(function)+1 > len(item) ||
			!strings.EqualFold(item[i:i+len(function)], function) ||
			item[i+len(function)] != '(' {
			continue
		}
		// A function name must start at an identifier boundary.
		if i > 0 && (isCSSNameByte(item[i-1]) || item[i-1] == '-') {
			continue
		}
		start := i + len(function) + 1
		end := findCSSFunctionEnd(item, i+len(function))
		if end < 0 {
			return "", false
		}
		return item[start:end], true
	}
	return "", false
}

// cssFontFaceTechHints parses an optional tech() capability hint list.
func cssFontFaceTechHints(item, lower string) []string {
	argument, found := cssFontFaceFunctionArgument(item, "tech")
	if !found {
		return nil
	}
	hints := splitCSS(argument, ',')
	if len(hints) == 0 {
		return []string{"unsupported"}
	}
	result := make([]string, 0, len(hints))
	for _, hint := range hints {
		hint = trimCSSWhitespace(hint)
		if hint == "" {
			return []string{"unsupported"}
		}
		var value string
		if len(hint) >= 2 && (hint[0] == '"' || hint[0] == '\'') && hint[len(hint)-1] == hint[0] {
			decoded, ok := decodeCSSString(hint[1 : len(hint)-1])
			if !ok {
				return []string{"unsupported"}
			}
			value = decoded
		} else {
			decoded, ok := decodeCSSIdentifier(hint)
			if !ok {
				return []string{"unsupported"}
			}
			value = decoded
		}
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" {
			return []string{"unsupported"}
		}
		result = append(result, value)
	}
	return result
}

// cssFontFaceFormatHint resolves the format() hint list for one src candidate.
// CSS permits a comma-separated list of formats; the candidate is usable when
// at least one listed format is supported by this SFNT decoder.
func cssFontFaceFormatHint(item, lower string) string {
	argument, found := cssFontFaceFunctionArgument(item, "format")
	if !found {
		return ""
	}
	hints := splitCSS(argument, ',')
	if len(hints) == 0 {
		return "unsupported"
	}
	first := ""
	for _, hint := range hints {
		hint = trimCSSWhitespace(hint)
		if hint == "" {
			return "unsupported"
		}
		var format string
		if len(hint) >= 2 && (hint[0] == '"' || hint[0] == '\'') && hint[len(hint)-1] == hint[0] {
			decoded, ok := decodeCSSString(hint[1 : len(hint)-1])
			if !ok {
				return "unsupported"
			}
			format = decoded
		} else {
			decoded, ok := decodeCSSIdentifier(hint)
			if !ok {
				return "unsupported"
			}
			format = decoded
		}
		format = strings.ToLower(strings.TrimSpace(format))
		if format == "" {
			return "unsupported"
		}
		if first == "" {
			first = format
		}
		switch format {
		case "truetype", "opentype", "sfnt":
			return format
		}
	}
	return first
}

func parseCSSFontFaceSources(value string) []CSSFontFaceSource {
	var sources []CSSFontFaceSource
	for _, item := range splitCSS(value, ',') {
		item = trimCSSWhitespace(item)
		if item == "" {
			continue
		}
		lower := strings.ToLower(item)
		if strings.HasPrefix(lower, "local(") && strings.HasSuffix(item, ")") {
			name := trimCSSWhitespace(item[len("local(") : len(item)-1])
			if len(name) >= 2 && (name[0] == '"' || name[0] == '\'') && name[len(name)-1] == name[0] {
				if decoded, ok := decodeCSSString(name[1 : len(name)-1]); ok && decoded != "" {
					sources = append(sources, CSSFontFaceSource{Local: decoded})
				}
			}
			continue
		}
		urls := parseCSSImageURLs(item)
		if len(urls) == 0 {
			continue
		}
		format := cssFontFaceFormatHint(item, lower)
		tech := cssFontFaceTechHints(item, lower)
		for _, rawURL := range urls {
			sources = append(sources, CSSFontFaceSource{URL: rawURL, Format: format, Tech: append([]string(nil), tech...)})
		}
	}
	return sources
}
