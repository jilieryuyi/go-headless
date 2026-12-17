package goheadless

import (
	"bytes"
	"errors"
	"strings"

	xhtml "golang.org/x/net/html"
)

// Document is the parsed HTML document for a Page.
type Document struct {
	root *xhtml.Node
}

func newDocument() *Document {
	return &Document{root: &xhtml.Node{Type: xhtml.DocumentNode}}
}

func parseDocument(reader interface{ Read([]byte) (int, error) }) (*Document, error) {
	root, err := xhtml.Parse(reader)
	if err != nil {
		return nil, err
	}
	return &Document{root: root}, nil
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
	return &Element{node: node}
}

// QuerySelector returns the first match for a deliberately small selector subset:
// a tag name, #id, or .class. Compound selectors and combinators are not supported yet.
func (d *Document) QuerySelector(selector string) *Element {
	matches := d.QuerySelectorAll(selector)
	if len(matches) == 0 {
		return nil
	}
	return matches[0]
}

// QuerySelectorAll returns all matches in document order for a tag, #id, or .class selector.
func (d *Document) QuerySelectorAll(selector string) []*Element {
	if d == nil || d.root == nil {
		return nil
	}
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return nil
	}
	predicate, ok := selectorPredicate(selector)
	if !ok {
		return nil
	}
	var result []*Element
	walk(d.root, func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode && predicate(n) {
			result = append(result, &Element{node: n})
		}
	})
	return result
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

// Element is a lightweight handle to an HTML element.
type Element struct {
	node *xhtml.Node
}

// TagName returns the lower-case HTML tag name.
func (e *Element) TagName() string {
	if e == nil || e.node == nil || e.node.Type != xhtml.ElementNode {
		return ""
	}
	return e.node.Data
}

// TextContent returns the concatenated descendant text.
func (e *Element) TextContent() string {
	if e == nil || e.node == nil {
		return ""
	}
	return textContent(e.node)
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

func selectorPredicate(selector string) (func(*xhtml.Node) bool, bool) {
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
		if strings.ContainsAny(selector, " #.[	
>+:~") {
			return nil, false
		}
		tag := strings.ToLower(selector)
		return func(n *xhtml.Node) bool { return n.Data == tag }, true
	}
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
