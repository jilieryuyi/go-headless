package goheadless

import (
	cssengine "github.com/jilieryuyi/go-headless/css"
	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

// htmlCSSNode adapts the browser's HTML tree to the DOM-neutral CSS engine
// contract. The CSS package never needs to import the browser's HTML parser.
type htmlCSSNode struct {
	node *xhtml.Node
}

func adaptHTMLCSSNode(node *xhtml.Node) cssengine.Node {
	if node == nil {
		return nil
	}
	return htmlCSSNode{node: node}
}

func (n htmlCSSNode) Kind() cssengine.NodeKind {
	if n.node == nil {
		return cssengine.NodeUnknown
	}
	switch n.node.Type {
	case xhtml.ElementNode:
		return cssengine.NodeElement
	case xhtml.TextNode:
		return cssengine.NodeText
	case xhtml.DocumentNode:
		return cssengine.NodeDocument
	default:
		return cssengine.NodeUnknown
	}
}

func (n htmlCSSNode) Name() string {
	if n.node == nil || n.node.Type != xhtml.ElementNode {
		return ""
	}
	return n.node.Data
}

func (n htmlCSSNode) Namespace() string {
	if n.node == nil {
		return ""
	}
	return n.node.Namespace
}

func (n htmlCSSNode) Text() string {
	if n.node == nil || n.node.Type != xhtml.TextNode {
		return ""
	}
	return n.node.Data
}

func (n htmlCSSNode) Attributes() []cssengine.Attribute {
	if n.node == nil || n.node.Type != xhtml.ElementNode || len(n.node.Attr) == 0 {
		return nil
	}
	attributes := make([]cssengine.Attribute, len(n.node.Attr))
	for i, attribute := range n.node.Attr {
		attributes[i] = cssengine.Attribute{
			Namespace: attribute.Namespace,
			Name:      attribute.Key,
			Value:     attribute.Val,
		}
	}
	return attributes
}

func (n htmlCSSNode) Parent() cssengine.Node {
	if n.node == nil {
		return nil
	}
	return adaptHTMLCSSNode(n.node.Parent)
}

func (n htmlCSSNode) FirstChild() cssengine.Node {
	if n.node == nil {
		return nil
	}
	return adaptHTMLCSSNode(n.node.FirstChild)
}

func (n htmlCSSNode) LastChild() cssengine.Node {
	if n.node == nil {
		return nil
	}
	return adaptHTMLCSSNode(n.node.LastChild)
}

func (n htmlCSSNode) PreviousSibling() cssengine.Node {
	if n.node == nil {
		return nil
	}
	return adaptHTMLCSSNode(n.node.PrevSibling)
}

func (n htmlCSSNode) NextSibling() cssengine.Node {
	if n.node == nil {
		return nil
	}
	return adaptHTMLCSSNode(n.node.NextSibling)
}
