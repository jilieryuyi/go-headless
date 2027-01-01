package goheadless

import (
	"bytes"
	"errors"
	"image"
	"net/url"
	"strings"
	"sync"
	"unicode"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
	"github.com/jilieryuyi/go-headless/internal/html5/atom"
)

// Document is the parsed HTML document for a Page.
//
// Document and its Element handles expose the live mutable DOM tree. Direct
// calls that traverse or mutate that tree are not safe for concurrent use;
// callers must serialize access when sharing these handles between goroutines.
// setImageResource associates a decoded image with its owning DOM element.
func (d *Document) setImageResource(node *xhtml.Node, decoded image.Image) {
	if d == nil || node == nil || decoded == nil { return }
	d.resourceMu.Lock()
	defer d.resourceMu.Unlock()
	if d.imageResources == nil { d.imageResources = make(map[*xhtml.Node]image.Image) }
	d.imageResources[node] = decoded
}

// setBackgroundImageResource appends one decoded CSS background layer to its
// consuming element. Layers are retained in CSS source order.
func (d *Document) setBackgroundImageResource(node *xhtml.Node, decoded image.Image) {
	if d == nil || node == nil || decoded == nil { return }
	d.resourceMu.Lock()
	defer d.resourceMu.Unlock()
	if d.backgroundImageResources == nil { d.backgroundImageResources = make(map[*xhtml.Node][]image.Image) }
	d.backgroundImageResources[node] = append(d.backgroundImageResources[node], decoded)
}

type Document struct {
	root *xhtml.Node
	onChange func()
	observerMu sync.RWMutex
	elementMu sync.Mutex
	elements map[*xhtml.Node]*Element
	resourceMu sync.RWMutex
	mutationObserver func()
	externalStyleSheets map[*xhtml.Node]string
	parsedStyleSheets map[*xhtml.Node][]cssRule
	stylesheetBaseURLs map[*xhtml.Node]*url.URL
	imageResources map[*xhtml.Node]image.Image
	backgroundImageResources map[*xhtml.Node][]image.Image
	textNodeMu sync.Mutex
	textNodeIDs map[*xhtml.Node]int
	nextTextNodeID int
}


// textSourceNodeID returns a document-lifetime identity for a text node.
// Existing nodes keep their identity across tree edits and repeated extraction.
func (d *Document) textSourceNodeID(node *xhtml.Node) int {
	if d == nil || node == nil || node.Type != xhtml.TextNode {
		return 0
	}
	d.textNodeMu.Lock()
	defer d.textNodeMu.Unlock()
	if d.textNodeIDs == nil {
		d.textNodeIDs = make(map[*xhtml.Node]int)
	}
	if id := d.textNodeIDs[node]; id != 0 {
		return id
	}
	d.nextTextNodeID++
	d.textNodeIDs[node] = d.nextTextNodeID
	return d.nextTextNodeID
}

func (d *Document) ensureStylesheetResources() {
	if d == nil { return }
	d.resourceMu.Lock()
	defer d.resourceMu.Unlock()
	if d.parsedStyleSheets == nil { d.parsedStyleSheets = make(map[*xhtml.Node][]cssRule) }
	if d.externalStyleSheets == nil { d.externalStyleSheets = make(map[*xhtml.Node]string) }
}

func (d *Document) hasParsedStylesheet(node *xhtml.Node) bool {
	if d == nil || node == nil { return false }
	d.resourceMu.RLock()
	_, ok := d.parsedStyleSheets[node]
	d.resourceMu.RUnlock()
	return ok
}

func cloneCSSRules(rules []cssRule) []cssRule {
	if rules == nil {
		return nil
	}
	cloned := make([]cssRule, len(rules))
	for i, rule := range rules {
		cloned[i] = rule
		if rule.selectors != nil {
			cloned[i].selectors = make([]cssSelector, len(rule.selectors))
		}
		for j, selector := range rule.selectors {
			clonedSelector := selector
			if selector.parts != nil {
				clonedSelector.parts = make([]string, len(selector.parts))
				copy(clonedSelector.parts, selector.parts)
			}
			if selector.combinators != nil {
				clonedSelector.combinators = make([]byte, len(selector.combinators))
				copy(clonedSelector.combinators, selector.combinators)
			}
			if selector.namespaces != nil {
				clonedSelector.namespaces = make(map[string]string, len(selector.namespaces))
				for prefix, namespace := range selector.namespaces {
					clonedSelector.namespaces[prefix] = namespace
				}
			}
			if selector.defaultNamespace != nil {
				value := *selector.defaultNamespace
				clonedSelector.defaultNamespace = &value
			}
			cloned[i].selectors[j] = clonedSelector
		}
		if rule.declarations != nil {
			cloned[i].declarations = make(map[string]cssDeclaration, len(rule.declarations))
			for property, declaration := range rule.declarations {
				cloned[i].declarations[property] = declaration
			}
		}
		if rule.supports != nil {
			cloned[i].supports = make([]string, len(rule.supports))
			copy(cloned[i].supports, rule.supports)
		}
		if rule.namespaces != nil {
			cloned[i].namespaces = make(map[string]string, len(rule.namespaces))
			for prefix, namespace := range rule.namespaces {
				cloned[i].namespaces[prefix] = namespace
			}
		}
		if rule.defaultNamespace != nil {
			value := *rule.defaultNamespace
			cloned[i].defaultNamespace = &value
		}
		cloned[i].sourceURL = cloneURL(rule.sourceURL)
	}
	return cloned
}

func (d *Document) setParsedStylesheet(node *xhtml.Node, rules []cssRule, baseURL *url.URL) {
	if d == nil || node == nil { return }
	d.resourceMu.Lock()
	defer d.resourceMu.Unlock()
	if d.parsedStyleSheets == nil { d.parsedStyleSheets = make(map[*xhtml.Node][]cssRule) }
	d.parsedStyleSheets[node] = cloneCSSRules(rules)
	if baseURL != nil {
		if d.stylesheetBaseURLs == nil { d.stylesheetBaseURLs = make(map[*xhtml.Node]*url.URL) }
		d.stylesheetBaseURLs[node] = cloneURL(baseURL)
	} else {
		delete(d.stylesheetBaseURLs, node)
	}
}

func (d *Document) setExternalStylesheet(node *xhtml.Node, source string, rules []cssRule, baseURL *url.URL) {
	if d == nil || node == nil { return }
	d.resourceMu.Lock()
	defer d.resourceMu.Unlock()
	if d.externalStyleSheets == nil { d.externalStyleSheets = make(map[*xhtml.Node]string) }
	if d.parsedStyleSheets == nil { d.parsedStyleSheets = make(map[*xhtml.Node][]cssRule) }
	d.externalStyleSheets[node] = source
	d.parsedStyleSheets[node] = cloneCSSRules(rules)
	if baseURL != nil {
		if d.stylesheetBaseURLs == nil { d.stylesheetBaseURLs = make(map[*xhtml.Node]*url.URL) }
		d.stylesheetBaseURLs[node] = cloneURL(baseURL)
	} else {
		delete(d.stylesheetBaseURLs, node)
	}
}

func (d *Document) stylesheetResourcesSnapshot() (map[*xhtml.Node]string, map[*xhtml.Node][]cssRule, map[*xhtml.Node]*url.URL) {
	sources := make(map[*xhtml.Node]string)
	parsed := make(map[*xhtml.Node][]cssRule)
	bases := make(map[*xhtml.Node]*url.URL)
	if d == nil { return sources, parsed, bases }
	d.resourceMu.RLock()
	for node, source := range d.externalStyleSheets { sources[node] = source }
	for node, rules := range d.parsedStyleSheets { parsed[node] = cloneCSSRules(rules) }
	for node, base := range d.stylesheetBaseURLs { bases[node] = cloneURL(base) }
	d.resourceMu.RUnlock()
	return sources, parsed, bases
}

func (d *Document) imageResourcesSnapshot() map[*xhtml.Node]image.Image {
	result := make(map[*xhtml.Node]image.Image)
	if d == nil { return result }
	d.resourceMu.RLock()
	for node, decoded := range d.imageResources { result[node] = decoded }
	d.resourceMu.RUnlock()
	return result
}

func (d *Document) backgroundImageResourcesSnapshot() map[*xhtml.Node][]image.Image {
	result := make(map[*xhtml.Node][]image.Image)
	if d == nil { return result }
	d.resourceMu.RLock()
	for node, decoded := range d.backgroundImageResources {
		if decoded == nil {
			result[node] = nil
				continue
		}
			cloned := make([]image.Image, len(decoded))
			copy(cloned, decoded)
			result[node] = cloned
	}
	d.resourceMu.RUnlock()
	return result
}

func newDocument() *Document {
	root := &xhtml.Node{Type: xhtml.DocumentNode}
	html := &xhtml.Node{Type: xhtml.ElementNode, DataAtom: atom.Lookup([]byte("html")), Data: "html"}
	head := &xhtml.Node{Type: xhtml.ElementNode, DataAtom: atom.Lookup([]byte("head")), Data: "head"}
	body := &xhtml.Node{Type: xhtml.ElementNode, DataAtom: atom.Lookup([]byte("body")), Data: "body"}
	root.AppendChild(html)
	html.AppendChild(head)
	html.AppendChild(body)
	return newDocumentFromRoot(root)
}

func newDocumentFromRoot(root *xhtml.Node) *Document {
	return &Document{root: root}
}

func parseDocument(reader interface{ Read([]byte) (int, error) }) (*Document, error) {
	root, err := xhtml.Parse(reader)
	if err != nil {
		return nil, err
	}
	return newDocumentFromRoot(root), nil
}


// CreateElement creates a detached HTML element owned by this document.
// The tag name is normalized to lowercase.
func (d *Document) CreateElement(tagName string) (*Element, error) {
	if d == nil || d.root == nil {
		return nil, errors.New("goheadless: document is not initialized")
	}
	tagName = strings.TrimSpace(tagName)
	if !validHTMLAttributeName(tagName) {
		return nil, errors.New("goheadless: invalid HTML tag name")
	}
	tagName = strings.ToLower(tagName)
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		DataAtom: atom.Lookup([]byte(tagName)),
		Data: tagName,
	}
	element := &Element{node: node, document: d}
	if tagName == "iframe" {
		d.elementMu.Lock()
		if d.elements == nil {
			d.elements = make(map[*xhtml.Node]*Element)
		}
		d.elements[node] = element
		d.elementMu.Unlock()
	}
	return element, nil
}

// elementForNode returns the canonical Element wrapper for a DOM node in this
// Document. Keeping wrappers stable preserves handles returned before later
// DOM mutation and Frame-tree reconciliation.
func (d *Document) elementForNode(node *xhtml.Node) *Element {
	if d == nil || node == nil {
		return nil
	}
	if node.Type != xhtml.ElementNode || node.Data != "iframe" {
		return &Element{node: node, document: d}
	}
	d.elementMu.Lock()
	defer d.elementMu.Unlock()
	if d.elements == nil {
		d.elements = make(map[*xhtml.Node]*Element)
	}
	if element := d.elements[node]; element != nil {
		return element
	}
	element := &Element{node: node, document: d}
	d.elements[node] = element
	return element
}

// Title returns the normalized text content of the first title element.
func (d *Document) Title() string {
	if d == nil || d.root == nil {
		return ""
	}
	node := findFirst(d.root, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && n.Data == "title"
	})
	if node == nil {
		return ""
	}
	return strings.TrimSpace(textContent(node))
}

// TextContent returns all descendant text nodes in document order.
func (d *Document) TextContent() string {
	if d == nil || d.root == nil {
		return ""
	}
	return textContent(d.root)
}

// GetElementByID returns the first element whose id attribute matches id.
func (d *Document) GetElementByID(id string) *Element {
	if d == nil || d.root == nil || id == "" {
		return nil
	}
	node := findFirst(d.root, func(n *xhtml.Node) bool {
		return n.Type == xhtml.ElementNode && attribute(n, "id") == id
	})
	if node == nil {
		return nil
	}
	return d.elementForNode(node)
}

// QuerySelector returns the first match for the supported selector subset.
// Supported selectors include simple and compound selectors, descendant,
// child and sibling combinators, and selector lists. Unsupported or invalid
// selectors return nil.
func (d *Document) QuerySelector(selector string) *Element {
	matches := d.QuerySelectorAll(selector)
	if len(matches) == 0 {
		return nil
	}
	return matches[0]
}

// QuerySelectorAll returns matches in document order for a tag, #id, .class,
// [attr], [attr=value], same-element compound selectors, or descendant chains.
func (d *Document) QuerySelectorAll(selector string) []*Element {
	if d == nil || d.root == nil {
		return nil
	}
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return nil
	}
	predicate, ok := selectorChainPredicate(selector)
	if !ok {
		return nil
	}
	var result []*Element
	walk(d.root, func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode && predicate(n) {
			result = append(result, d.elementForNode(n))
		}
	})
	return result
}

// GetElementsByTagName returns all descendant elements with the given tag
// name in document order. The wildcard "*" matches every element.
func (d *Document) GetElementsByTagName(tagName string) []*Element {
	if d == nil || d.root == nil || tagName == "" {
		return nil
	}
	return collectElements(d.root, true, d, func(node *xhtml.Node) bool {
		return tagName == "*" || strings.EqualFold(node.Data, tagName)
	})
}

// GetElementsByClassName returns all elements that contain every
// ASCII-whitespace-separated class token, in document order.
func (d *Document) GetElementsByClassName(classNames string) []*Element {
	if d == nil || d.root == nil {
		return nil
	}
	tokens := splitHTMLASCIIWhitespace(classNames)
	if len(tokens) == 0 {
		return nil
	}
	return collectElements(d.root, true, d, func(node *xhtml.Node) bool {
		return elementHasClassTokens(node, tokens)
	})
}

// QuerySelector returns the first descendant matching selector in document order.
func (e *Element) QuerySelector(selector string) *Element {
	matches := e.QuerySelectorAll(selector)
	if len(matches) == 0 {
		return nil
	}
	return matches[0]
}

// QuerySelectorAll returns matching descendants in document order. The
// receiver itself is excluded; selector parsing matches Document.QuerySelectorAll.
func (e *Element) QuerySelectorAll(selector string) []*Element {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return nil
	}
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return nil
	}
	predicate, ok := selectorChainPredicate(selector)
	if !ok {
		return nil
	}
	return collectElements(e.node, false, e.document, predicate)
}

// HTML serializes the document tree.
func (d *Document) HTML() (string, error) {
	if d == nil || d.root == nil {
		return "", errors.New("goheadless: document is not initialized")
	}
	var output bytes.Buffer
	if err := xhtml.Render(&output, d.root); err != nil {
		return "", err
	}
	return output.String(), nil
}

// Element is a lightweight handle to an HTML element in a Document's live DOM tree.
//
// Element methods that read or mutate the DOM are not safe for concurrent use
// with other DOM operations on the same Document. Callers must provide the
// synchronization when sharing Element handles between goroutines.
type Element struct {
	node *xhtml.Node
	document *Document
}

// DOMTokenList is a live, ordered-set view of an element's class attribute.
type DOMTokenList struct {
	element *Element
}

// DOMStringMap is a live view of an element's data-* attributes.
type DOMStringMap struct {
	element *Element
}

// Dataset returns a live view of the element's data-* attributes.
// It returns nil when the receiver is nil or does not wrap an element node.
func (e *Element) Dataset() *DOMStringMap {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return nil
	}
	return &DOMStringMap{element: e}
}

// Get returns the value associated with a dataset property name.
func (d *DOMStringMap) Get(name string) (string, bool, error) {
	attribute, err := datasetPropertyToAttribute(name)
	if err != nil {
		return "", false, err
	}
	if d == nil || d.element == nil {
		return "", false, errors.New("goheadless: dataset is not initialized")
	}
	for _, attr := range d.element.node.Attr {
		if attr.Namespace == "" && strings.EqualFold(attr.Key, attribute) {
			return attr.Val, true, nil
		}
	}
	return "", false, nil
}

// Has reports whether a dataset property is present.
func (d *DOMStringMap) Has(name string) (bool, error) {
	_, ok, err := d.Get(name)
	return ok, err
}

// Set creates or updates the data-* attribute associated with name.
func (d *DOMStringMap) Set(name, value string) error {
	attribute, err := datasetPropertyToAttribute(name)
	if err != nil {
		return err
	}
	if d == nil || d.element == nil {
		return errors.New("goheadless: dataset is not initialized")
	}
	return d.element.SetAttribute(attribute, value)
}

// Delete removes the data-* attribute associated with name when present.
func (d *DOMStringMap) Delete(name string) error {
	attribute, err := datasetPropertyToAttribute(name)
	if err != nil {
		return err
	}
	if d == nil || d.element == nil {
		return errors.New("goheadless: dataset is not initialized")
	}
	d.element.RemoveAttribute(attribute)
	return nil
}

// Keys returns dataset property names in the order of their attributes.
func (d *DOMStringMap) Keys() []string {
	if d == nil || d.element == nil || d.element.node == nil {
		return nil
	}
	var keys []string
	for _, attr := range d.element.node.Attr {
		if attr.Namespace != "" || len(attr.Key) <= len("data-") || !strings.EqualFold(attr.Key[:len("data-")], "data-") {
			continue
		}
		keys = append(keys, datasetAttributeToProperty(attr.Key))
	}
	return keys
}

func datasetPropertyToAttribute(name string) (string, error) {
	if name == "" {
		return "", errors.New("goheadless: dataset property name must not be empty")
	}
	var attribute strings.Builder
	attribute.WriteString("data-")
	for i := 0; i < len(name); i++ {
		char := name[i]
		if char == '-' && i+1 < len(name) && name[i+1] >= 'a' && name[i+1] <= 'z' {
			return "", errors.New("goheadless: dataset property name cannot contain a hyphen followed by lowercase ASCII")
		}
		if char >= 'A' && char <= 'Z' {
			attribute.WriteByte('-')
			attribute.WriteByte(char + ('a' - 'A'))
			continue
		}
		attribute.WriteByte(char)
	}
	attributeName := attribute.String()
	if !validHTMLAttributeName(attributeName) {
		return "", errors.New("goheadless: dataset property name produces an invalid attribute name")
	}
	return attributeName, nil
}

func datasetAttributeToProperty(attribute string) string {
	suffix := attribute[len("data-"):]
	var property strings.Builder
	for i := 0; i < len(suffix); i++ {
		char := suffix[i]
		if char == '-' && i+1 < len(suffix) && suffix[i+1] >= 'a' && suffix[i+1] <= 'z' {
			i++
			property.WriteByte(suffix[i] - ('a' - 'A'))
			continue
		}
		property.WriteByte(char)
	}
	return property.String()
}

// ClassList returns a live token-list view of the element's class attribute.
// It returns nil when the receiver is nil or does not wrap an element node.
func (e *Element) ClassList() *DOMTokenList {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return nil
	}
	return &DOMTokenList{element: e}
}

// Value returns the class attribute exactly as stored on the element.
func (l *DOMTokenList) Value() string {
	if l == nil || l.element == nil {
		return ""
	}
	value, _ := l.element.GetAttribute("class")
	return value
}

// SetValue replaces the underlying class attribute value.
func (l *DOMTokenList) SetValue(value string) error {
	if l == nil || l.element == nil {
		return errors.New("goheadless: class list is not initialized")
	}
	return l.element.SetAttribute("class", value)
}

// Length returns the number of unique class tokens in tree order.
func (l *DOMTokenList) Length() int {
	return len(l.tokens())
}

// Item returns the token at index, or false when index is out of range.
func (l *DOMTokenList) Item(index int) (string, bool) {
	tokens := l.tokens()
	if index < 0 || index >= len(tokens) {
		return "", false
	}
	return tokens[index], true
}

// Contains reports whether token is present. Empty tokens and tokens
// containing HTML ASCII whitespace are rejected.
func (l *DOMTokenList) Contains(token string) (bool, error) {
	if err := validateDOMToken(token); err != nil {
		return false, err
	}
	for _, current := range l.tokens() {
		if current == token {
			return true, nil
		}
	}
	return false, nil
}

// Add appends each missing token while preserving existing token order.
func (l *DOMTokenList) Add(tokens ...string) error {
	if err := validateDOMTokens(tokens); err != nil {
		return err
	}
	if len(tokens) == 0 {
		return nil
	}
	current := l.tokens()
	seen := make(map[string]struct{}, len(current)+len(tokens))
	for _, token := range current {
		seen[token] = struct{}{}
	}
	changed := false
	for _, token := range tokens {
		if _, exists := seen[token]; exists {
			continue
		}
		current = append(current, token)
		seen[token] = struct{}{}
		changed = true
	}
	if !changed {
		return nil
	}
	return l.setTokens(current)
}

// Remove removes all occurrences of each requested token.
func (l *DOMTokenList) Remove(tokens ...string) error {
	if err := validateDOMTokens(tokens); err != nil {
		return err
	}
	if len(tokens) == 0 {
		return nil
	}
	removed := make(map[string]struct{}, len(tokens))
	for _, token := range tokens {
		removed[token] = struct{}{}
	}
	current := l.tokens()
	result := current[:0]
	for _, token := range current {
		if _, exists := removed[token]; !exists {
			result = append(result, token)
		}
	}
	if len(result) == len(current) {
		return nil
	}
	return l.setTokens(result)
}

// Toggle adds or removes token. When force is supplied, it determines whether
// the token is present after the operation. The returned bool is the final state.
func (l *DOMTokenList) Toggle(token string, force ...bool) (bool, error) {
	if err := validateDOMToken(token); err != nil {
		return false, err
	}
	if len(force) > 1 {
		return false, errors.New("goheadless: Toggle accepts at most one force argument")
	}
	current := l.tokens()
	index := tokenIndex(current, token)
	if len(force) == 1 {
		if force[0] {
			if index < 0 {
				current = append(current, token)
				if err := l.setTokens(current); err != nil {
					return false, err
				}
			}
			return true, nil
		}
		if index >= 0 {
			current = append(current[:index], current[index+1:]...)
			if err := l.setTokens(current); err != nil {
				return false, err
			}
		}
		return false, nil
	}
	if index >= 0 {
		current = append(current[:index], current[index+1:]...)
		if err := l.setTokens(current); err != nil {
			return false, err
		}
		return false, nil
	}
	current = append(current, token)
	if err := l.setTokens(current); err != nil {
		return false, err
	}
	return true, nil
}

// Replace replaces oldToken with newToken while preserving ordered-set semantics.
// It reports false when oldToken is not present.
func (l *DOMTokenList) Replace(oldToken, newToken string) (bool, error) {
	if err := validateDOMTokens([]string{oldToken, newToken}); err != nil {
		return false, err
	}
	current := l.tokens()
	oldIndex := tokenIndex(current, oldToken)
	if oldIndex < 0 {
		return false, nil
	}
	if oldToken == newToken {
		return true, nil
	}
	if tokenIndex(current, newToken) >= 0 {
		current = append(current[:oldIndex], current[oldIndex+1:]...)
	} else {
		current[oldIndex] = newToken
	}
	return true, l.setTokens(current)
}

func (l *DOMTokenList) tokens() []string {
	if l == nil || l.element == nil {
		return nil
	}
	value, _ := l.element.GetAttribute("class")
	var tokens []string
	seen := make(map[string]struct{})
	start := -1
	for i := 0; i <= len(value); i++ {
		if i < len(value) && !isHTMLASCIIWhitespace(value[i]) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			token := value[start:i]
			if _, exists := seen[token]; !exists {
				tokens = append(tokens, token)
				seen[token] = struct{}{}
			}
			start = -1
		}
	}
	return tokens
}

func (l *DOMTokenList) setTokens(tokens []string) error {
	if l == nil || l.element == nil {
		return errors.New("goheadless: class list is not initialized")
	}
	return l.element.SetAttribute("class", strings.Join(tokens, " "))
}

func validateDOMTokens(tokens []string) error {
	for _, token := range tokens {
		if err := validateDOMToken(token); err != nil {
			return err
		}
	}
	return nil
}

func validateDOMToken(token string) error {
	if token == "" {
		return errors.New("goheadless: class token must not be empty")
	}
	for i := 0; i < len(token); i++ {
		if isHTMLASCIIWhitespace(token[i]) {
			return errors.New("goheadless: class token must not contain ASCII whitespace")
		}
	}
	return nil
}

func isHTMLASCIIWhitespace(char byte) bool {
	switch char {
	case '\t', '\n', '\f', '\r', ' ':
		return true
	default:
		return false
	}
}

func tokenIndex(tokens []string, token string) int {
	for i, current := range tokens {
		if current == token {
			return i
		}
	}
	return -1
}

// GetElementsByTagName returns matching descendant elements in document order.
// The receiver itself is not included.
func (e *Element) GetElementsByTagName(tagName string) []*Element {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode || tagName == "" {
		return nil
	}
	return collectElements(e.node, false, e.document, func(node *xhtml.Node) bool {
		return tagName == "*" || strings.EqualFold(node.Data, tagName)
	})
}

// GetElementsByClassName returns descendant elements containing every
// ASCII-whitespace-separated class token. The receiver itself is not included.
func (e *Element) GetElementsByClassName(classNames string) []*Element {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return nil
	}
	tokens := splitHTMLASCIIWhitespace(classNames)
	if len(tokens) == 0 {
		return nil
	}
	return collectElements(e.node, false, e.document, func(node *xhtml.Node) bool {
		return elementHasClassTokens(node, tokens)
	})
}

// ParentElement returns the nearest parent node when it is an element.
func (e *Element) ParentElement() *Element {
	if e == nil || e.node == nil {
		return nil
	}
	parent := e.node.Parent
	if parent == nil || parent.Type != xhtml.ElementNode {
		return nil
	}
	return e.document.elementForNode(parent)
}

// Children returns the element children in document order, skipping text and
// comment nodes. The returned slice is independent of the underlying tree.
func (e *Element) Children() []*Element {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return nil
	}
	var children []*Element
	for child := e.node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == xhtml.ElementNode {
			children = append(children, e.document.elementForNode(child))
		}
	}
	return children
}

// FirstElementChild returns the first element child, skipping other node types.
func (e *Element) FirstElementChild() *Element {
	if e == nil || e.node == nil {
		return nil
	}
	for child := e.node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == xhtml.ElementNode {
			return e.document.elementForNode(child)
		}
	}
	return nil
}

// LastElementChild returns the last element child, skipping other node types.
func (e *Element) LastElementChild() *Element {
	if e == nil || e.node == nil {
		return nil
	}
	for child := e.node.LastChild; child != nil; child = child.PrevSibling {
		if child.Type == xhtml.ElementNode {
			return e.document.elementForNode(child)
		}
	}
	return nil
}

// NextElementSibling returns the next element sibling, skipping other node types.
func (e *Element) NextElementSibling() *Element {
	if e == nil || e.node == nil {
		return nil
	}
	for sibling := e.node.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type == xhtml.ElementNode {
			return e.document.elementForNode(sibling)
		}
	}
	return nil
}

// PreviousElementSibling returns the previous element sibling, skipping other node types.
func (e *Element) PreviousElementSibling() *Element {
	if e == nil || e.node == nil {
		return nil
	}
	for sibling := e.node.PrevSibling; sibling != nil; sibling = sibling.PrevSibling {
		if sibling.Type == xhtml.ElementNode {
			return e.document.elementForNode(sibling)
		}
	}
	return nil
}

// AppendChild moves child to the end of this element's child nodes.
func (e *Element) AppendChild(child *Element) error {
	if err := validateElementInsertion(e, child); err != nil {
		return err
	}
	detachElementNode(child.node)
	e.node.AppendChild(child.node)
	e.notifyChange()
	return nil
}


// RemoveChild removes child, which must be a direct child of this element.
func (e *Element) RemoveChild(child *Element) error {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return errors.New("goheadless: parent element is not initialized")
	}
	if child == nil || child.node == nil || child.node.Type != xhtml.ElementNode || child.node.Parent != e.node {
		return errors.New("goheadless: child is not a direct element child")
	}
	if e.document != child.document {
		return errors.New("goheadless: cannot remove a child owned by another document")
	}
	if e.document != nil {
		e.document.invalidateResourcesInSubtree(child.node)
	}
	e.node.RemoveChild(child.node)
	e.notifyChange()
	return nil
}

// PrependChild moves child to the beginning of this element's child nodes.
func (e *Element) PrependChild(child *Element) error {
	if err := validateElementInsertion(e, child); err != nil {
		return err
	}
	detachElementNode(child.node)
	if e.node.FirstChild == nil {
		e.node.AppendChild(child.node)
	} else {
		e.node.InsertBefore(child.node, e.node.FirstChild)
	}
	e.notifyChange()
	return nil
}

// ReplaceChild replaces oldChild, which must be a direct child, with newChild.
func (e *Element) ReplaceChild(newChild, oldChild *Element) error {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return errors.New("goheadless: parent element is not initialized")
	}
	if newChild == nil || newChild.node == nil || newChild.node.Type != xhtml.ElementNode {
		return errors.New("goheadless: replacement child is not initialized")
	}
	if oldChild == nil || oldChild.node == nil || oldChild.node.Parent != e.node {
		return errors.New("goheadless: old child is not a direct child")
	}
	if newChild.node == oldChild.node {
		return nil
	}
	if err := validateElementInsertion(e, newChild); err != nil {
		return err
	}
	detachElementNode(newChild.node)
	if e.document != nil {
		e.document.invalidateResourcesInSubtree(oldChild.node)
	}
	e.node.InsertBefore(newChild.node, oldChild.node)
	e.node.RemoveChild(oldChild.node)
	e.notifyChange()
	return nil
}

// Remove detaches this element from its parent. Removing a detached element is
// a no-op.
func (e *Element) Remove() error {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return errors.New("goheadless: element is not initialized")
	}
	if e.node.Parent != nil {
		parent := e.node.Parent
		if e.document != nil {
			e.document.invalidateResourcesInSubtree(e.node)
		}
		parent.RemoveChild(e.node)
		// Notify through the former parent: the removed element is detached
		// by the time the mutation is reported.
		(&Element{node: parent, document: e.document}).notifyChange()
	}
	return nil
}

func validateElementInsertion(parent, child *Element) error {
	if parent == nil || parent.node == nil || parent.node.Type != xhtml.ElementNode {
		return errors.New("goheadless: parent element is not initialized")
	}
	if child == nil || child.node == nil || child.node.Type != xhtml.ElementNode {
		return errors.New("goheadless: child element is not initialized")
	}
	if parent.document != child.document {
		return errors.New("goheadless: cannot insert an element owned by another document")
	}
	for ancestor := parent.node; ancestor != nil; ancestor = ancestor.Parent {
		if ancestor == child.node {
			return errors.New("goheadless: inserting element would create a cycle")
		}
	}
	return nil
}

func detachElementNode(node *xhtml.Node) {
	if node != nil && node.Parent != nil {
		node.Parent.RemoveChild(node)
	}
}

// Matches reports whether this element matches selector using the selector
// subset supported by Document.QuerySelectorAll.
func (e *Element) Matches(selector string) bool {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return false
	}
	predicate, ok := selectorChainPredicate(strings.TrimSpace(selector))
	return ok && predicate(e.node)
}

// Closest returns the nearest element matching selector, starting with this
// element and then walking toward the document root.
func (e *Element) Closest(selector string) *Element {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return nil
	}
	predicate, ok := selectorChainPredicate(strings.TrimSpace(selector))
	if !ok {
		return nil
	}
	for node := e.node; node != nil; node = node.Parent {
		if node.Type == xhtml.ElementNode && predicate(node) {
			return e.document.elementForNode(node)
		}
	}
	return nil
}

// TagName returns the lower-case HTML tag name.
func (e *Element) TagName() string {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return ""
	}
	return e.node.Data
}

// Value returns the current string value for supported text controls.
// Unsupported elements and input types return an empty string.
func (e *Element) Value() string {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return ""
	}
	switch e.node.Data {
	case "textarea":
		return textContent(e.node)
	case "input":
		inputType, ok := e.GetAttribute("type")
		if !ok || inputType == "" {
			inputType = "text"
		}
		switch strings.ToLower(inputType) {
		case "text", "search", "email", "url", "tel", "password":
			value, _ := e.GetAttribute("value")
			return value
		}
	}
	return ""
}

// SetValue updates a supported text input or textarea. It intentionally does
// not emulate selection, sanitization, or type-specific browser constraints.
func (e *Element) SetValue(value string) error {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return errors.New("goheadless: element is not initialized")
	}
	switch e.node.Data {
	case "textarea":
		return e.SetTextContent(value)
	case "input":
		inputType, ok := e.GetAttribute("type")
		if !ok || inputType == "" {
			inputType = "text"
		}
		switch strings.ToLower(inputType) {
		case "text", "search", "email", "url", "tel", "password":
			return e.SetAttribute("value", value)
		}
	}
	return errors.New("goheadless: value is supported only for text, search, email, url, tel, password inputs and textarea")
}

// TextContent returns the concatenated descendant text.
func (e *Element) TextContent() string {
	if e == nil || e.node == nil {
		return ""
	}
	return textContent(e.node)
}

// SetTextContent replaces all child nodes with a single text node containing value.
// An empty value removes all children. Markup in value is treated as text, not parsed HTML.
func (e *Element) SetTextContent(value string) error {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return errors.New("goheadless: element is not initialized")
	}
	if value == "" && e.node.FirstChild == nil || value != "" && e.node.FirstChild != nil && e.node.FirstChild == e.node.LastChild && e.node.FirstChild.Type == xhtml.TextNode && e.node.FirstChild.Data == value {
		return nil
	}
	for e.node.FirstChild != nil {
		if e.document != nil {
			e.document.invalidateResourcesInSubtree(e.node.FirstChild)
		}
		e.node.RemoveChild(e.node.FirstChild)
	}
	if value != "" {
		e.node.AppendChild(&xhtml.Node{Type: xhtml.TextNode, Data: value})
	}
	e.notifyChange()
	return nil
}

// InnerHTML serializes the child nodes of this element without the element itself.
func (e *Element) InnerHTML() (string, error) {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return "", errors.New("goheadless: element is not initialized")
	}
	var output bytes.Buffer
	for child := e.node.FirstChild; child != nil; child = child.NextSibling {
		if err := xhtml.Render(&output, child); err != nil {
			return "", err
		}
	}
	return output.String(), nil
}

// SetInnerHTML parses markup as an HTML fragment in this element's context,
// then replaces its existing children with the parsed nodes.
func (e *Element) SetInnerHTML(markup string) error {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return errors.New("goheadless: element is not initialized")
	}
	fragment, err := xhtml.ParseFragment(strings.NewReader(markup), e.node)
	if err != nil {
		return err
	}
	var replacement bytes.Buffer
	for _, child := range fragment {
		if err := xhtml.Render(&replacement, child); err != nil {
			return err
		}
	}
	current, err := e.InnerHTML()
	if err != nil {
		return err
	}
	changed := current != replacement.String() && current != markup
	// Assigning innerHTML always installs the newly parsed nodes, even when
	// their serialization is equivalent. Only notify rendering observers when
	// the serialized content actually changes.
	for e.node.FirstChild != nil {
		if e.document != nil {
			e.document.invalidateResourcesInSubtree(e.node.FirstChild)
		}
		e.node.RemoveChild(e.node.FirstChild)
	}
	for _, child := range fragment {
		e.node.AppendChild(child)
	}
	if changed {
		e.notifyChange()
	}
	return nil
}

// HTML serializes this element and its descendants, excluding any parent node.
func (e *Element) HTML() (string, error) {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return "", errors.New("goheadless: element is not initialized")
	}
	var output bytes.Buffer
	if err := xhtml.Render(&output, e.node); err != nil {
		return "", err
	}
	return output.String(), nil
}

// AttributeNames returns the element's attribute names in stored order.
func (e *Element) AttributeNames() []string {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return nil
	}
	names := make([]string, 0, len(e.node.Attr))
	for _, attr := range e.node.Attr {
		names = append(names, attr.Key)
	}
	return names
}

// AttributeCount returns the number of attributes on this element.
func (e *Element) AttributeCount() int {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return 0
	}
	return len(e.node.Attr)
}

// ToggleAttribute toggles an attribute's presence. When force is provided,
// it determines whether the attribute is present after the operation.
func (e *Element) ToggleAttribute(name string, force ...bool) (bool, error) {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return false, errors.New("goheadless: element is not initialized")
	}
	if !validHTMLAttributeName(name) {
		return false, errors.New("goheadless: invalid HTML attribute name")
	}
	if len(force) > 1 {
		return false, errors.New("goheadless: ToggleAttribute accepts at most one force argument")
	}
	name = strings.ToLower(name)
	present := false
	for _, attr := range e.node.Attr {
		if attr.Namespace == "" && strings.EqualFold(attr.Key, name) {
			present = true
			break
		}
	}
	desired := !present
	if len(force) == 1 {
		desired = force[0]
	}
	if desired == present {
		return present, nil
	}
	if desired {
		if err := e.SetAttribute(name, ""); err != nil {
			return false, err
		}
		return true, nil
	}
	e.RemoveAttribute(name)
	return false, nil
}

// GetAttribute returns an attribute value and whether it exists.
func (e *Element) GetAttribute(name string) (string, bool) {
	if e == nil || e.node == nil {
		return "", false
	}
	for _, attr := range e.node.Attr {
		if strings.EqualFold(attr.Key, name) {
			return attr.Val, true
		}
	}
	return "", false
}

// HasAttribute reports whether the element has an attribute with the given name.
func (e *Element) HasAttribute(name string) bool {
	_, ok := e.GetAttribute(name)
	return ok
}

// SetAttribute creates or replaces an attribute. HTML attribute names are
// normalized to lower case; values are preserved and escaped during serialization.
func (e *Element) SetAttribute(name, value string) error {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return errors.New("goheadless: element is not initialized")
	}
	if !validHTMLAttributeName(name) {
		return errors.New("goheadless: invalid HTML attribute name")
	}

	name = strings.ToLower(name)
	for i := range e.node.Attr {
		if e.node.Attr[i].Namespace == "" && strings.EqualFold(e.node.Attr[i].Key, name) {
			e.node.Attr[i].Key = name
			if e.node.Attr[i].Val != value { e.node.Attr[i].Val = value; e.notifyChange() }
			return nil
		}
	}
	e.node.Attr = append(e.node.Attr, xhtml.Attribute{Key: name, Val: value})
	e.notifyChange()
	return nil
}

// RemoveAttribute removes the named attribute if present. Attribute names are
// matched case-insensitively; removing a missing attribute is a no-op.
func (e *Element) RemoveAttribute(name string) {
	if e == nil || e.node == nil || !validHTMLAttributeName(name) {
		return
	}
	name = strings.ToLower(name)
	originalLength := len(e.node.Attr)
	attrs := e.node.Attr[:0]
	for _, attr := range e.node.Attr {
		if attr.Namespace != "" || !strings.EqualFold(attr.Key, name) {
			attrs = append(attrs, attr)
		}
	}
	for i := len(attrs); i < len(e.node.Attr); i++ {
		e.node.Attr[i] = xhtml.Attribute{}
	}
	e.node.Attr = attrs
	if len(attrs) != originalLength { e.notifyChange() }
}

func (d *Document) setMutationObserver(observer func()) {
	if d == nil {
		return
	}
	d.observerMu.Lock()
	d.mutationObserver = observer
	d.observerMu.Unlock()
}

func (d *Document) notifyChange() {
	if d == nil {
		return
	}
	// Reconcile structural observers before dispatching the document-local
	// Runtime/Page notification. The latter may be queued while a Runtime owner
	// is executing or may invoke arbitrary user callbacks; neither should delay
	// invalidating detached frame navigations and parser Runtime owners.
	d.observerMu.RLock()
	observer := d.mutationObserver
	d.observerMu.RUnlock()
	if observer != nil {
		observer()
	}
	if d.onChange != nil {
		d.onChange()
	}
}

func (e *Element) notifyChange() {
	if e == nil || e.document == nil || e.node == nil || e.document.root == nil {
		return
	}
	for node := e.node; node != nil; node = node.Parent {
		if node == e.document.root {
			e.document.invalidateStylesheetForMutation(e.node)
			e.document.notifyChange()
			return
		}
	}
}

func (d *Document) invalidateResourcesInSubtree(root *xhtml.Node) {
	if d == nil || root == nil {
		return
	}
	var nodes []*xhtml.Node
	var visit func(*xhtml.Node)
	visit = func(node *xhtml.Node) {
		if node == nil {
			return
		}
		if node.Type == xhtml.ElementNode {
			nodes = append(nodes, node)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(root)
	if len(nodes) == 0 {
		return
	}
	d.resourceMu.Lock()
	defer d.resourceMu.Unlock()
	for _, node := range nodes {
		delete(d.imageResources, node)
		delete(d.backgroundImageResources, node)
		if node.Data == "style" || node.Data == "link" {
			delete(d.parsedStyleSheets, node)
			delete(d.externalStyleSheets, node)
			delete(d.stylesheetBaseURLs, node)
		}
	}
}

func (d *Document) invalidateStylesheetForMutation(node *xhtml.Node) {
	if d == nil {
		return
	}
	for current := node; current != nil; current = current.Parent {
		if current.Type != xhtml.ElementNode || (current.Data != "style" && current.Data != "link") {
			continue
		}
		d.resourceMu.Lock()
		delete(d.parsedStyleSheets, current)
		if current.Data == "link" {
			delete(d.externalStyleSheets, current)
			delete(d.stylesheetBaseURLs, current)
		}
		d.resourceMu.Unlock()
		return
	}
}

func validHTMLAttributeName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) || strings.ContainsRune(" \t\r\n\f\"'<>/=", r) {
			return false
		}
	}
	return true
}


func selectorChainPredicate(selector string) (func(*xhtml.Node) bool, bool) {
	var parts []string
	start := 0
	bracketDepth := 0
	quote := byte(0)
	for i := 0; i < len(selector); i++ {
		char := selector[i]
		if quote != 0 {
			if char == quote {
				quote = 0
			}
			continue
		}
		if bracketDepth > 0 && (char == '"' || char == '\'') {
			quote = char
			continue
		}
		switch char {
		case '[':
			if bracketDepth != 0 {
				return nil, false
			}
			bracketDepth = 1
		case ']':
			if bracketDepth == 0 {
				return nil, false
			}
			bracketDepth = 0
		default:
			if bracketDepth == 0 && unicode.IsSpace(rune(char)) {
				if start < i {
					parts = append(parts, selector[start:i])
				}
				for i+1 < len(selector) && unicode.IsSpace(rune(selector[i+1])) {
					i++
				}
				start = i + 1
			}
		}
	}
	if quote != 0 || bracketDepth != 0 {
		return nil, false
	}
	if start < len(selector) {
		parts = append(parts, selector[start:])
	}
	if len(parts) == 0 {
		return nil, false
	}
	predicates := make([]func(*xhtml.Node) bool, 0, len(parts))
	for _, part := range parts {
		predicate, ok := selectorPredicate(part)
		if !ok {
			return nil, false
		}
		predicates = append(predicates, predicate)
	}
	return func(node *xhtml.Node) bool {
		var matches func(*xhtml.Node, int) bool
		matches = func(current *xhtml.Node, index int) bool {
			if current == nil || !predicates[index](current) {
				return false
			}
			if index == 0 {
				return true
			}
			for ancestor := current.Parent; ancestor != nil; ancestor = ancestor.Parent {
				if ancestor.Type == xhtml.ElementNode && matches(ancestor, index-1) {
					return true
				}
			}
			return false
		}
		return matches(node, len(predicates)-1)
	}, true
}

func selectorPredicate(selector string) (func(*xhtml.Node) bool, bool) {
	if isCompoundSelector(selector) {
		return compoundSelectorPredicate(selector)
	}
	if strings.HasPrefix(selector, "[") {
		name, expected, hasValue, ok := parseAttributeSelector(selector)
		if !ok {
			return nil, false
		}
		if !hasValue {
			return func(n *xhtml.Node) bool {
				for _, attr := range n.Attr {
					if attr.Namespace == "" && strings.EqualFold(attr.Key, name) {
						return true
					}
				}
				return false
			}, true
		}
		return func(n *xhtml.Node) bool {
			for _, attr := range n.Attr {
				if attr.Namespace == "" && strings.EqualFold(attr.Key, name) {
					return attr.Val == expected
				}
			}
			return false
		}, true
	}
	switch selector[0] {
	case '#':
		id := selector[1:]
		if id == "" {
			return nil, false
		}
		return func(n *xhtml.Node) bool { return attribute(n, "id") == id }, true
	case '.':
		className := selector[1:]
		if className == "" {
			return nil, false
		}
		return func(n *xhtml.Node) bool {
			for _, class := range strings.Fields(attribute(n, "class")) {
				if class == className {
					return true
				}
			}
			return false
		}, true
	default:
		if strings.ContainsAny(selector, " #.[\t\r\n>+:~") {
			return nil, false
		}
		tag := strings.ToLower(selector)
		return func(n *xhtml.Node) bool { return n.Data == tag }, true
	}
}

func isCompoundSelector(selector string) bool {
	if selector == "" {
		return false
	}
	if selector[0] != '#' && selector[0] != '.' && selector[0] != '[' {
		return strings.ContainsAny(selector, "#.[")
	}
	seen := byte(0)
	for i := 0; i < len(selector); i++ {
		if selector[i] == '[' {
			end := attributeSelectorEnd(selector, i)
			if end < 0 {
				return false
			}
			i = end
			if seen != 0 {
				return true
			}
			seen = '['
			continue
		}
		if selector[i] == '#' || selector[i] == '.' {
			if seen != 0 {
				return true
			}
			seen = selector[i]
		}
	}
	return false
}

func compoundSelectorPredicate(selector string) (func(*xhtml.Node) bool, bool) {
	var predicates []func(*xhtml.Node) bool
	position := 0
	if selector[0] != '#' && selector[0] != '.' && selector[0] != '[' {
		end := strings.IndexAny(selector, "#.[")
		if end < 0 {
			return nil, false
		}
		tag := selector[:end]
		if !validSelectorIdentifier(tag) {
			return nil, false
		}
		tag = strings.ToLower(tag)
		predicates = append(predicates, func(n *xhtml.Node) bool { return n.Data == tag })
		position = end
	}
	for position < len(selector) {
		switch selector[position] {
		case '#', '.':
			kind := selector[position]
			position++
			start := position
			for position < len(selector) && !strings.ContainsRune("#.[", rune(selector[position])) {
				position++
			}
			token := selector[start:position]
			if !validSelectorIdentifier(token) {
				return nil, false
			}
			if kind == '#' {
				predicates = append(predicates, func(n *xhtml.Node) bool { return attribute(n, "id") == token })
			} else {
				predicates = append(predicates, func(n *xhtml.Node) bool {
					for _, class := range strings.Fields(attribute(n, "class")) {
						if class == token {
							return true
						}
					}
					return false
				})
			}
		case '[':
			end := attributeSelectorEnd(selector, position)
			if end < 0 {
				return nil, false
			}
			part := selector[position : end+1]
			name, value, hasValue, ok := parseAttributeSelector(part)
			if !ok {
				return nil, false
			}
			if hasValue {
				predicates = append(predicates, func(n *xhtml.Node) bool {
					for _, attr := range n.Attr {
						if attr.Namespace == "" && strings.EqualFold(attr.Key, name) {
							return attr.Val == value
						}
					}
					return false
				})
			} else {
				predicates = append(predicates, func(n *xhtml.Node) bool {
					for _, attr := range n.Attr {
						if attr.Namespace == "" && strings.EqualFold(attr.Key, name) {
							return true
						}
					}
					return false
				})
			}
			position = end + 1
		default:
			return nil, false
		}
	}
	if len(predicates) < 2 {
		return nil, false
	}
	return func(n *xhtml.Node) bool {
		for _, predicate := range predicates {
			if !predicate(n) {
				return false
			}
		}
		return true
	}, true
}

func attributeSelectorEnd(selector string, start int) int {
	quote := byte(0)
	for i := start + 1; i < len(selector); i++ {
		char := selector[i]
		if quote != 0 {
			if char == quote {
				quote = 0
			}
			continue
		}
		if char == '"' || char == '\'' {
			quote = char
			continue
		}
		if char == ']' {
			return i
		}
		if char == '[' {
			return -1
		}
	}
	return -1
}

func validSelectorIdentifier(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune("#.[\\]>,+:~='\"()", r) {
			return false
		}
	}
	return true
}

func parseAttributeSelector(selector string) (name, value string, hasValue, ok bool) {
	if len(selector) < 3 || selector[0] != '[' || selector[len(selector)-1] != ']' {
		return "", "", false, false
	}
	expression := selector[1 : len(selector)-1]
	quote := byte(0)
	equal := -1
	for i := 0; i < len(expression); i++ {
		char := expression[i]
		if quote != 0 {
			if char == quote {
				quote = 0
			}
			continue
		}
		switch char {
		case '"', '\'':
			quote = char
		case '[', ']':
			return "", "", false, false
		case '=':
			if equal >= 0 {
				return "", "", false, false
			}
			equal = i
		}
	}
	if quote != 0 {
		return "", "", false, false
	}
	if equal < 0 {
		name = strings.TrimSpace(expression)
		if !validHTMLAttributeName(name) {
			return "", "", false, false
		}
		return name, "", false, true
	}
	name = strings.TrimSpace(expression[:equal])
	value = strings.TrimSpace(expression[equal+1:])
	if !validHTMLAttributeName(name) || value == "" {
		return "", "", false, false
	}
	if value[0] == '"' || value[0] == '\'' {
		delimiter := value[0]
		if len(value) < 2 || value[len(value)-1] != delimiter {
			return "", "", false, false
		}
		value = value[1 : len(value)-1]
		if strings.ContainsRune(value, rune(delimiter)) {
			return "", "", false, false
		}
		return name, value, true, true
	}
	if strings.ContainsAny(value, " \t\r\n\f\"'[]=") {
		return "", "", false, false
	}
	return name, value, true, true
}

func attribute(n *xhtml.Node, name string) string {
	for _, attr := range n.Attr {
		if strings.EqualFold(attr.Key, name) {
			return attr.Val
		}
	}
	return ""
}

func findFirst(root *xhtml.Node, predicate func(*xhtml.Node) bool) *xhtml.Node {
	var found *xhtml.Node
	walk(root, func(n *xhtml.Node) {
		if found == nil && predicate(n) {
			found = n
		}
	})
	return found
}

func collectElements(root *xhtml.Node, includeRoot bool, document *Document, predicate func(*xhtml.Node) bool) []*Element {
	var result []*Element
	walk(root, func(node *xhtml.Node) {
		if (!includeRoot && node == root) || node.Type != xhtml.ElementNode {
			return
		}
		if predicate(node) {
			result = append(result, document.elementForNode(node))
		}
	})
	return result
}

func elementHasClassTokens(node *xhtml.Node, tokens []string) bool {
	available := make(map[string]struct{})
	for _, token := range splitHTMLASCIIWhitespace(attribute(node, "class")) {
		available[token] = struct{}{}
	}
	for _, token := range tokens {
		if _, ok := available[token]; !ok {
			return false
		}
	}
	return true
}

func splitHTMLASCIIWhitespace(value string) []string {
	var tokens []string
	start := -1
	for i := 0; i <= len(value); i++ {
		if i < len(value) && !isHTMLASCIIWhitespace(value[i]) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			tokens = append(tokens, value[start:i])
			start = -1
		}
	}
	return tokens
}

func walk(root *xhtml.Node, visit func(*xhtml.Node)) {
	if root == nil {
		return
	}
	visit(root)
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		walk(child, visit)
	}
}

func textContent(root *xhtml.Node) string {
	var builder strings.Builder
	var visit func(*xhtml.Node)
	visit = func(n *xhtml.Node) {
		if n.Type == xhtml.TextNode {
			builder.WriteString(n.Data)
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(root)
	return builder.String()
}
