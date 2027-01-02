package css

// NodeKind identifies the kind of node exposed to CSS selector and cascade
// processing. Renderers should map their native document node kinds to these
// values; nodes that do not participate in CSS matching use NodeUnknown.
type NodeKind uint8

const (
	// NodeUnknown represents a node that is not an element, text, or document.
	NodeUnknown NodeKind = iota
	// NodeElement represents an element node.
	NodeElement
	// NodeText represents a text node.
	NodeText
	// NodeDocument represents a document root.
	NodeDocument
)

// Attribute is a namespace-aware attribute exposed by a Node adapter.
type Attribute struct {
	Namespace string
	Name      string
	Value     string
}

// Node is the DOM-neutral contract consumed by CSS selector and cascade
// processing. Implementations may wrap HTML, SVG, or another document model.
//
// Name and Namespace describe element nodes. Text returns the data for text
// nodes. Attributes must return the attributes currently present on the node;
// callers must not rely on the returned slice being mutable.
//
// Parent, child, and sibling methods return nil when the relationship does
// not exist. Adapters must preserve document order.
type Node interface {
	Kind() NodeKind
	Name() string
	Namespace() string
	Text() string
	Attributes() []Attribute
	Parent() Node
	FirstChild() Node
	LastChild() Node
	PreviousSibling() Node
	NextSibling() Node
}

// StateProvider is an optional extension for renderer-managed pseudo-class
// state such as focus, hover, active, and validity. The known result is false
// when the adapter does not model a state; known=false means that the state is
// unavailable and lets the CSS engine avoid treating absence as a negative
// assertion.
type StateProvider interface {
	CSSState(name string) (value bool, known bool)
}
