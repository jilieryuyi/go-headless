package goheadless

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// Stage 1727: min-width wins over a smaller max-width, and descendants
// resolve percentage padding against the parent's final content box.
func TestLayoutModernInlineFlowRootsResolveDescendantPaddingAfterConflictingParentMinMaxWidth(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.outer { display: flow-root; width: 400px; }
					.parent { display: flow-root; box-sizing: border-box; width: 50%%; min-width: 60%%; max-width: 40%%; padding: 10%%; border: 2px solid; direction: %s; }
					.atomic { display: %s; box-sizing: border-box; width: 100px; height: 100px; padding: 10%%; border: 2px solid; }
					.child { height: 10px; }
				</style></head><body><div class="outer"><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				outer := boxes[0].Children[0].Children[0]
				if len(outer.Children) != 1 {
					t.Fatalf("outer child boxes = %d, want one constrained parent", len(outer.Children))
				}
				parent := outer.Children[0]
				if parent.Content.Width != 156 {
					t.Errorf("parent content width = %v, want 156 after min-width:60%% overrides max-width:40%% on the 400px containing block", parent.Content.Width)
				}
				if parent.PaddingLeft != 40 || parent.PaddingRight != 40 || parent.BorderLeft != 2 || parent.BorderRight != 2 {
					t.Errorf("parent horizontal edges padding=%v/%v border=%v/%v, want 40px padding and 2px borders", parent.PaddingLeft, parent.PaddingRight, parent.BorderLeft, parent.BorderRight)
				}
				if len(parent.Children) != 1 {
					t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children))
				}
				atomic := parent.Children[0]
				const childPadding = 15.6
				if atomic.PaddingTop != childPadding || atomic.PaddingRight != childPadding || atomic.PaddingBottom != childPadding || atomic.PaddingLeft != childPadding {
					t.Errorf("child padding = %v/%v/%v/%v, want 15.6px each (10%% of final 156px parent content width)", atomic.PaddingTop, atomic.PaddingRight, atomic.PaddingBottom, atomic.PaddingLeft)
				}
				const childContentSize = 64.8
				if atomic.Content.Width != childContentSize || atomic.Content.Height != childContentSize {
					t.Errorf("child content size = %v x %v, want 64.8 x 64.8 after subtracting percentage padding and 2px borders", atomic.Content.Width, atomic.Content.Height)
				}
				if len(atomic.Children) != 1 {
					t.Errorf("atomic child count = %d, want one retained child", len(atomic.Children))
				}
			})
		}
	}
}


// Stage 1728: nested percentage min/max constraints resolve against each
// containing block's width, after the ancestor's border-box clamp and edges.
func TestLayoutModernInlineFlowRootsResolveNestedPercentageWidthConstraintsAgainstFinalContentWidths(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.outer { display: flow-root; width: 400px; }
					.parent { display: flow-root; box-sizing: border-box; width: 80%%; min-width: 30%%; max-width: 60%%; padding: 5%%; border: 2px solid; direction: %s; }
					.atomic { display: %s; box-sizing: border-box; width: 30%%; min-width: 60%%; max-width: 40%%; padding: 10%%; border: 2px solid; }
					.child { height: 10px; }
				</style></head><body><div class="outer"><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				outer := boxes[0].Children[0].Children[0]
				if len(outer.Children) != 1 {
					t.Fatalf("outer child boxes = %d, want one max-width-constrained parent", len(outer.Children))
				}
				parent := outer.Children[0]
				if parent.Content.Width != 196 {
					t.Errorf("parent content width = %v, want 196 after max-width:60%% clamps its 320px border-box to 240px and edges consume 44px", parent.Content.Width)
				}
				if parent.PaddingLeft != 20 || parent.PaddingRight != 20 ||
					parent.BorderLeft != 2 || parent.BorderRight != 2 {
					t.Errorf("parent horizontal edges padding=%v/%v border=%v/%v, want 20px padding and 2px borders", parent.PaddingLeft, parent.PaddingRight, parent.BorderLeft, parent.BorderRight)
				}
				if len(parent.Children) != 1 {
					t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children))
				}
				atomic := parent.Children[0]
				if math.Abs(atomic.Content.Width-74.4) > 1e-9 {
					t.Errorf("atomic content width = %v, want 74.4 after min-width:60%% overrides max-width:40%% against the final 196px parent content width", atomic.Content.Width)
				}
				const childPadding = 19.6
				if atomic.PaddingTop != childPadding || atomic.PaddingRight != childPadding ||
					atomic.PaddingBottom != childPadding || atomic.PaddingLeft != childPadding {
					t.Errorf("atomic padding = %v/%v/%v/%v, want 19.6px each (10%% of final 196px parent content width)", atomic.PaddingTop, atomic.PaddingRight, atomic.PaddingBottom, atomic.PaddingLeft)
				}
				if atomic.BorderLeft != 2 || atomic.BorderRight != 2 || len(atomic.Children) != 1 {
					t.Errorf("atomic borders=%v/%v children=%d, want 2px borders and one retained child", atomic.BorderLeft, atomic.BorderRight, len(atomic.Children))
				}
			})
		}
	}
}


// Stage 1729: percentage height constraints resolve against a definite
// containing-block content height, while vertical percentage padding still
// resolves against that containing block's content width.
func TestLayoutModernInlineFlowRootsResolveConflictingPercentageHeightConstraintsAndWidthBasedPadding(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.parent { display: flow-root; width: 400px; height: 200px; direction: %s; }
					.atomic { display: %s; box-sizing: border-box; width: 100px; height: 50%%; min-height: 60%%; max-height: 40%%; padding: 10%%; border: 2px solid; }
					.child { height: 10px; }
				</style></head><body><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil {
								continue
							}
						if item.sourceNode != nil {
							for _, attr := range item.sourceNode.Attr {
								if attr.Key == "class" {
									for _, name := range strings.Fields(attr.Val) {
										if name == className {
											return item
										}
									}
								}
							}
						}
						if found := find(item.Children); found != nil {
							return found
						}
					}
					return nil
					}
					return find(boxes)
				}
				parent := findClass("parent")
				if parent == nil {
					t.Fatalf("layout tree = %#v, missing .parent containing block", boxes)
				}
				if parent.Content.Width != 400 || parent.Content.Height != 200 {
					t.Fatalf(".parent content size = %v x %v, want 400 x 200 definite containing block", parent.Content.Width, parent.Content.Height)
				}
				atomic := findClass("atomic")
				if atomic == nil {
					t.Fatalf("layout tree = %#v, missing .atomic inline flow-root", boxes)
				}
				if atomic.Content.Height != 36 {
					t.Errorf("atomic content height = %v, want 36: min-height:60%% wins at 120px border-box, then 80px total vertical padding and 4px borders are subtracted", atomic.Content.Height)
				}
				if atomic.PaddingTop != 40 || atomic.PaddingBottom != 40 {
					t.Errorf("atomic vertical padding = %v/%v, want 40px each (10%% of 400px containing-block content width)", atomic.PaddingTop, atomic.PaddingBottom)
				}
				if atomic.BorderTop != 2 || atomic.BorderBottom != 2 {
					t.Errorf("atomic vertical borders = %v/%v, want 2px each", atomic.BorderTop, atomic.BorderBottom)
				}
				if atomic.Content.Width != 16 {
					t.Errorf("atomic content width = %v, want 16 after 100px border-box width subtracts 80px horizontal padding and 4px borders", atomic.Content.Width)
				}
				if len(atomic.Children) != 1 {
					t.Errorf("atomic child count = %d, want one retained block child", len(atomic.Children))
				}
			})
		}
	}
}


// Stage 1731: descendants resolve percentage heights against an ancestor's
// final content height after min-height raises the specified border-box height.
func TestLayoutModernInlineFlowRootsResolveDescendantPercentageHeightsAfterAncestorMinHeight(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: flow-root; box-sizing: border-box; width: 400px; height: 20%%; min-height: 40%%; max-height: 60%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { display: %s; height: 50%%; }
					.grandchild { height: 50%%; }
				</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil {
								continue
							}
							if item.sourceNode != nil {
								for _, attr := range item.sourceNode.Attr {
									if attr.Key == "class" {
										for _, name := range strings.Fields(attr.Val) {
											if name == className {
												return item
											}
										}
									}
								}
							}
							if found := find(item.Children); found != nil {
								return found
							}
						}
						return nil
					}
					return find(boxes)
				}
				parent := findClass("parent")
				if parent == nil {
					t.Fatalf("layout tree = %#v, missing .parent box", boxes)
				}
				child := findClass("child")
				if child == nil {
					t.Fatalf("layout tree = %#v, missing .child box", boxes)
				}
				grandchild := findClass("grandchild")
				if grandchild == nil {
					t.Fatalf("layout tree = %#v, missing .grandchild box", boxes)
				}
				if parent.Content.Width != 316 || parent.Content.Height != 156 {
					t.Errorf("parent content size = %v x %v, want 316 x 156: min-height raises the 120px specified border-box to 240px before 84px vertical edges are removed", parent.Content.Width, parent.Content.Height)
				}
				if parent.Content.Width+parent.PaddingLeft+parent.PaddingRight+parent.BorderLeft+parent.BorderRight != 400 {
					t.Errorf("parent border-box width = %v, want 400", parent.Content.Width+parent.PaddingLeft+parent.PaddingRight+parent.BorderLeft+parent.BorderRight)
				}
				if parent.PaddingTop != 40 || parent.PaddingBottom != 40 || parent.BorderTop != 2 || parent.BorderBottom != 2 {
					t.Errorf("parent vertical edges padding=%v/%v border=%v/%v, want 40px padding and 2px borders", parent.PaddingTop, parent.PaddingBottom, parent.BorderTop, parent.BorderBottom)
				}
				if child.Content.Height != 78 {
					t.Errorf("child content height = %v, want 78 (50%% of the parent's final 156px content height)", child.Content.Height)
				}
				if grandchild.Content.Height != 39 {
					t.Errorf("grandchild content height = %v, want 39 (50%% of the child's definite 78px content height)", grandchild.Content.Height)
				}
			})
		}
	}
}


// Stage 1732: min-height takes precedence over a smaller max-height, and
// descendants resolve percentages against the resulting final content height.
func TestLayoutModernInlineFlowRootsResolveDescendantPercentageHeightsWhenMinExceedsMax(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: flow-root; box-sizing: border-box; width: 400px; height: 20%%; min-height: 60%%; max-height: 40%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { display: %s; height: 50%%; }
					.grandchild { height: 50%%; }
				</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil {
								continue
							}
							if item.sourceNode != nil {
								for _, attr := range item.sourceNode.Attr {
									if attr.Key == "class" {
										for _, name := range strings.Fields(attr.Val) {
											if name == className {
												return item
											}
										}
									}
								}
							}
							if found := find(item.Children); found != nil {
								return found
							}
						}
						return nil
					}
					return find(boxes)
				}
				parent := findClass("parent")
				if parent == nil {
					t.Fatalf("layout tree = %#v, missing .parent box", boxes)
				}
				child := findClass("child")
				if child == nil {
					t.Fatalf("layout tree = %#v, missing .child box", boxes)
				}
				grandchild := findClass("grandchild")
				if grandchild == nil {
					t.Fatalf("layout tree = %#v, missing .grandchild box", boxes)
				}
				if parent.Content.Width != 316 || parent.Content.Height != 276 {
					t.Errorf("parent content size = %v x %v, want 316 x 276: min-height:60%% wins over max-height:40%%, producing a 360px border-box before 84px vertical edges are removed", parent.Content.Width, parent.Content.Height)
				}
				if parent.PaddingTop != 40 || parent.PaddingBottom != 40 || parent.BorderTop != 2 || parent.BorderBottom != 2 {
					t.Errorf("parent vertical edges padding=%v/%v border=%v/%v, want 40px padding and 2px borders", parent.PaddingTop, parent.PaddingBottom, parent.BorderTop, parent.BorderBottom)
				}
				if child.Content.Height != 138 {
					t.Errorf("child content height = %v, want 138 (50%% of the parent's final 276px content height)", child.Content.Height)
				}
				if grandchild.Content.Height != 69 {
					t.Errorf("grandchild content height = %v, want 69 (50%% of the child's definite 138px content height)", grandchild.Content.Height)
				}
			})
		}
	}
}


// Stage 1733: when the specified height is between min-height and max-height,
// neither constraint changes the used height inherited by percentage descendants.
func TestLayoutModernInlineFlowRootsKeepDescendantPercentagesWhenHeightWithinMinMax(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: flow-root; box-sizing: border-box; width: 400px; height: 40%%; min-height: 20%%; max-height: 60%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { display: %s; height: 50%%; }
					.grandchild { height: 50%%; }
				</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil {
								continue
							}
							if item.sourceNode != nil {
								for _, attr := range item.sourceNode.Attr {
									if attr.Key == "class" {
										for _, name := range strings.Fields(attr.Val) {
											if name == className {
												return item
											}
										}
									}
								}
							}
							if found := find(item.Children); found != nil {
								return found
							}
						}
						return nil
					}
					return find(boxes)
				}
				parent := findClass("parent")
				if parent == nil {
					t.Fatalf("layout tree = %#v, missing .parent box", boxes)
				}
				child := findClass("child")
				if child == nil {
					t.Fatalf("layout tree = %#v, missing .child box", boxes)
				}
				grandchild := findClass("grandchild")
				if grandchild == nil {
					t.Fatalf("layout tree = %#v, missing .grandchild box", boxes)
				}
				if parent.Content.Width != 316 || parent.Content.Height != 156 {
					t.Errorf("parent content size = %v x %v, want 316 x 156: 240px specified border-box height remains between 120px min-height and 360px max-height", parent.Content.Width, parent.Content.Height)
				}
				if parent.PaddingTop != 40 || parent.PaddingBottom != 40 || parent.BorderTop != 2 || parent.BorderBottom != 2 {
					t.Errorf("parent vertical edges padding=%v/%v border=%v/%v, want 40px padding and 2px borders", parent.PaddingTop, parent.PaddingBottom, parent.BorderTop, parent.BorderBottom)
				}
				if child.Content.Height != 78 {
					t.Errorf("child content height = %v, want 78 (50%% of the parent's unchanged 156px content height)", child.Content.Height)
				}
				if grandchild.Content.Height != 39 {
					t.Errorf("grandchild content height = %v, want 39 (50%% of the child's definite 78px content height)", grandchild.Content.Height)
				}
			})
		}
	}
}


// Stage 1734: percentage min/max constraints also clamp an auto-height
// modern inline flow-root using its intrinsic in-flow content height.
func TestLayoutModernInlineFlowRootsClampAutoHeightWithPercentageMinMax(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, scenario := range []struct {
				name       string
				minHeight  string
				maxHeight  string
				childHeight string
			}{
				{name: "min-height-expands-auto", minHeight: "40%", maxHeight: "60%", childHeight: "20px"},
				{name: "max-height-clamps-auto", minHeight: "20%", maxHeight: "40%", childHeight: "500px"},
			} {
				t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_")+"/"+scenario.name, func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						body { width: 400px; height: 600px; }
						.parent { display: %s; box-sizing: border-box; width: 400px; height: auto; min-height: %s; max-height: %s; padding: 10%%; border: 2px solid; direction: %s; }
						.child { height: %s; }
					</style></head><body><div class="parent"><div class="child"></div></div></body></html>`, display, scenario.minHeight, scenario.maxHeight, direction, scenario.childHeight)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil {
						t.Fatal(err)
					}
					boxes, err := doc.Layout(800, 600)
					if err != nil {
						t.Fatal(err)
					}
					findClass := func(className string) *LayoutBox {
						var find func([]*LayoutBox) *LayoutBox
						find = func(items []*LayoutBox) *LayoutBox {
							for _, item := range items {
								if item == nil {
									continue
								}
								if item.sourceNode != nil {
									for _, attr := range item.sourceNode.Attr {
										if attr.Key == "class" && strings.Contains(" "+attr.Val+" ", " "+className+" ") {
											return item
										}
									}
								}
								if found := find(item.Children); found != nil {
									return found
								}
							}
							return nil
						}
						return find(boxes)
					}
					parent := findClass("parent")
					if parent == nil {
						t.Fatalf("layout tree = %#v, missing .parent box", boxes)
					}
					child := findClass("child")
					if child == nil {
						t.Fatalf("layout tree = %#v, missing .child box", boxes)
					}
					if parent.Content.Width != 316 || parent.Content.Height != 156 {
						t.Errorf("parent content size = %v x %v, want 316 x 156 after percentage min/max clamp", parent.Content.Width, parent.Content.Height)
					}
					if parent.PaddingTop != 40 || parent.PaddingBottom != 40 || parent.BorderTop != 2 || parent.BorderBottom != 2 {
						t.Errorf("parent vertical edges padding=%v/%v border=%v/%v, want 40px padding and 2px borders", parent.PaddingTop, parent.PaddingBottom, parent.BorderTop, parent.BorderBottom)
					}
					if scenario.name == "min-height-expands-auto" && child.Content.Height != 20 {
						t.Errorf("intrinsic child height = %v, want 20", child.Content.Height)
					}
					if scenario.name == "max-height-clamps-auto" && child.Content.Height != 500 {
						t.Errorf("intrinsic child height = %v, want 500 (content may overflow the max-height constrained parent)", child.Content.Height)
					}
				})
			}
		}
	}
}


// Stage 1735: min-height remains stronger than max-height for an auto-height
// modern inline flow-root, even when intrinsic content is below both bounds.
func TestLayoutModernInlineFlowRootsAutoHeightMinExceedsMax(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: %s; box-sizing: border-box; width: 400px; height: auto; min-height: 60%%; max-height: 40%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { height: 20px; }
				</style></head><body><div class="parent"><div class="child"></div></div></body></html>`, display, direction)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil {
								continue
							}
							if item.sourceNode != nil {
								for _, attr := range item.sourceNode.Attr {
									if attr.Key == "class" && strings.Contains(" "+attr.Val+" ", " "+className+" ") {
											return item
										}
								}
							}
							if found := find(item.Children); found != nil {
								return found
							}
						}
						return nil
					}
					return find(boxes)
				}
				parent := findClass("parent")
				if parent == nil {
					t.Fatalf("layout tree = %#v, missing .parent box", boxes)
				}
				child := findClass("child")
				if child == nil {
					t.Fatalf("layout tree = %#v, missing .child box", boxes)
				}
				if parent.Content.Width != 316 || parent.Content.Height != 276 {
					t.Errorf("parent content size = %v x %v, want 316 x 276: min-height:60%% (360px border-box) must win over max-height:40%% (240px border-box)", parent.Content.Width, parent.Content.Height)
				}
				if parent.PaddingTop != 40 || parent.PaddingBottom != 40 || parent.BorderTop != 2 || parent.BorderBottom != 2 {
					t.Errorf("parent vertical edges padding=%v/%v border=%v/%v, want 40px padding and 2px borders", parent.PaddingTop, parent.PaddingBottom, parent.BorderTop, parent.BorderBottom)
				}
				if child.Content.Height != 20 {
					t.Errorf("intrinsic child height = %v, want 20; min/max constraints affect the parent used height, not the child's intrinsic height", child.Content.Height)
				}
			})
		}
	}
}


// Stage 1736: a min-height on an auto-height containing block does not make
// that block's content height definite for percentage-height children.
func TestLayoutModernInlineFlowRootsAutoHeightMinHeightKeepsChildPercentageAuto(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: %s; box-sizing: border-box; width: 400px; height: auto; min-height: 40%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { height: 50%%; }
					.grandchild { height: 30px; }
				</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, display, direction)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil {
								continue
							}
							if item.sourceNode != nil {
								for _, attr := range item.sourceNode.Attr {
									if attr.Key == "class" && strings.Contains(" "+attr.Val+" ", " "+className+" ") {
											return item
										}
								}
							}
							if found := find(item.Children); found != nil {
								return found
							}
						}
						return nil
					}
					return find(boxes)
				}
				parent := findClass("parent")
				if parent == nil {
					t.Fatalf("layout tree = %#v, missing .parent box", boxes)
				}
				child := findClass("child")
				if child == nil {
					t.Fatalf("layout tree = %#v, missing .child box", boxes)
				}
				grandchild := findClass("grandchild")
				if grandchild == nil {
					t.Fatalf("layout tree = %#v, missing .grandchild box", boxes)
				}
				if parent.Content.Width != 316 || parent.Content.Height != 156 {
					t.Errorf("parent content size = %v x %v, want 316 x 156 after min-height establishes a 240px border-box minimum", parent.Content.Width, parent.Content.Height)
				}
				if child.Content.Height != 30 {
					t.Errorf("child content height = %v, want 30: 50%% height remains auto because the parent's specified height is auto, despite its min-height", child.Content.Height)
				}
				if grandchild.Content.Height != 30 {
					t.Errorf("grandchild content height = %v, want its intrinsic 30px height", grandchild.Content.Height)
				}
			})
		}
	}
}


// Stage 1730: descendants resolve percentage heights against an ancestor's
// final content height after max-height clamping and border-box edge removal.
func TestLayoutModernInlineFlowRootsResolveDescendantPercentageHeightsAfterAncestorMaxHeight(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: flow-root; box-sizing: border-box; width: 400px; height: 60%%; min-height: 20%%; max-height: 40%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { display: %s; height: 50%%; }
					.grandchild { height: 50%%; }
				</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil {
								continue
							}
						if item.sourceNode != nil {
							for _, attr := range item.sourceNode.Attr {
								if attr.Key == "class" {
									for _, name := range strings.Fields(attr.Val) {
										if name == className {
											return item
										}
									}
								}
							}
						}
						if found := find(item.Children); found != nil {
							return found
						}
					}
					return nil
					}
					return find(boxes)
				}
				parent := findClass("parent")
				if parent == nil {
					t.Fatalf("layout tree = %#v, missing .parent box", boxes)
				}
				child := findClass("child")
				if child == nil {
					t.Fatalf("layout tree = %#v, missing .child box", boxes)
				}
				grandchild := findClass("grandchild")
				if grandchild == nil {
					t.Fatalf("layout tree = %#v, missing .grandchild box", boxes)
				}
				if parent.Content.Width != 316 || parent.Content.Height != 156 {
					t.Errorf("parent content size = %v x %v, want 316 x 156: 400px border-box width minus 84px horizontal edges, and 240px border-box height minus 84px vertical edges", parent.Content.Width, parent.Content.Height)
				}
				if parent.Content.Width+parent.PaddingLeft+parent.PaddingRight+parent.BorderLeft+parent.BorderRight != 400 {
					t.Errorf("parent border-box width = %v, want 400", parent.Content.Width+parent.PaddingLeft+parent.PaddingRight+parent.BorderLeft+parent.BorderRight)
				}
				if parent.PaddingTop != 40 || parent.PaddingBottom != 40 || parent.BorderTop != 2 || parent.BorderBottom != 2 {
					t.Errorf("parent vertical edges padding=%v/%v border=%v/%v, want 40px padding and 2px borders", parent.PaddingTop, parent.PaddingBottom, parent.BorderTop, parent.BorderBottom)
				}
				if child.Content.Height != 78 {
					t.Errorf("child content height = %v, want 78 (50%% of the parent's final 156px content height)", child.Content.Height)
				}
				if grandchild.Content.Height != 39 {
					t.Errorf("grandchild content height = %v, want 39 (50%% of the child's definite 78px content height)", grandchild.Content.Height)
				}
			})
		}
	}
}

// Stage 1737: max-height on an auto-height containing block does not make
// that block's content height definite for percentage-height children.
func TestLayoutModernInlineFlowRootsAutoHeightMaxHeightKeepsChildPercentageAuto(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, constraints := range []struct {
				name string
				minHeight string
				maxHeight string
				wantParentContentHeight float64
			}{
				{name: "max-height-only", maxHeight: "40%", wantParentContentHeight: 156},
				{name: "min-and-max-height", minHeight: "20%", maxHeight: "40%", wantParentContentHeight: 156},
			} {
				t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_")+"/"+constraints.name, func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						body { width: 400px; height: 600px; }
						.parent { display: %s; box-sizing: border-box; width: 400px; height: auto; min-height: %s; max-height: %s; padding: 10%%; border: 2px solid; direction: %s; }
						.child { height: 50%%; }
						.grandchild { height: 300px; }
					</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, display, constraints.minHeight, constraints.maxHeight, direction)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil {
						t.Fatal(err)
					}
					boxes, err := doc.Layout(800, 600)
					if err != nil {
						t.Fatal(err)
					}
					findClass := func(className string) *LayoutBox {
						var find func([]*LayoutBox) *LayoutBox
						find = func(items []*LayoutBox) *LayoutBox {
							for _, item := range items {
								if item == nil {
									continue
								}
								if item.sourceNode != nil {
									for _, attr := range item.sourceNode.Attr {
										if attr.Key == "class" && strings.Contains(" "+attr.Val+" ", " "+className+" ") {
											return item
										}
									}
								}
								if found := find(item.Children); found != nil {
									return found
								}
							}
							return nil
						}
						return find(boxes)
					}
					parent := findClass("parent")
					child := findClass("child")
					grandchild := findClass("grandchild")
					if parent == nil || child == nil || grandchild == nil {
						t.Fatalf("layout tree is missing a target box: parent=%v child=%v grandchild=%v", parent != nil, child != nil, grandchild != nil)
					}
					if parent.Content.Width != 316 || parent.Content.Height != constraints.wantParentContentHeight {
						t.Errorf("parent content size = %v x %v, want 316 x %v after percentage max-height clamp", parent.Content.Width, parent.Content.Height, constraints.wantParentContentHeight)
					}
					if parent.PaddingTop != 40 || parent.PaddingBottom != 40 || parent.BorderTop != 2 || parent.BorderBottom != 2 {
						t.Errorf("parent vertical edges padding=%v/%v border=%v/%v, want 40px padding and 2px borders", parent.PaddingTop, parent.PaddingBottom, parent.BorderTop, parent.BorderBottom)
					}
					if child.Content.Height != 300 {
						t.Errorf("child content height = %v, want 300: its 50%% height remains auto because the parent's specified height is auto, despite max-height", child.Content.Height)
					}
					if grandchild.Content.Height != 300 {
						t.Errorf("grandchild content height = %v, want its intrinsic 300px height", grandchild.Content.Height)
					}
				})
			}
		}
	}
}

// Stage 1738: an auto-height modern inline flow-root keeps percentage-height
// descendants auto even when the percentage-height child is itself a flow-root.
func TestLayoutModernInlineFlowRootsAutoHeightKeepsNestedFlowRootPercentageAuto(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, childDisplay := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(childDisplay, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: flow-root; box-sizing: border-box; width: 400px; height: auto; min-height: 40%%; max-height: 60%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { display: %s; height: 50%%; }
					.grandchild { height: 300px; }
				</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, direction, childDisplay)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil {
						t.Fatal(err)
					}
					boxes, err := doc.Layout(800, 600)
					if err != nil {
						t.Fatal(err)
					}
					findClass := func(className string) *LayoutBox {
						var find func([]*LayoutBox) *LayoutBox
						find = func(items []*LayoutBox) *LayoutBox {
							for _, item := range items {
								if item == nil {
									continue
								}
								if item.sourceNode != nil {
									for _, attr := range item.sourceNode.Attr {
										if attr.Key == "class" && strings.Contains(" "+attr.Val+" ", " "+className+" ") {
											return item
										}
									}
								}
								if found := find(item.Children); found != nil {
									return found
								}
							}
							return nil
						}
						return find(boxes)
					}
					parent := findClass("parent")
					child := findClass("child")
					grandchild := findClass("grandchild")
					if parent == nil || child == nil || grandchild == nil {
						t.Fatalf("layout tree is missing a target box: parent=%v child=%v grandchild=%v", parent != nil, child != nil, grandchild != nil)
					}
					if parent.Content.Width != 316 || parent.Content.Height != 276 {
						t.Errorf("parent content size = %v x %v, want 316 x 276 after max-height:60%% clamps the intrinsic child", parent.Content.Width, parent.Content.Height)
					}
					if child.Content.Height != 300 {
						t.Errorf("nested flow-root child content height = %v, want 300: 50%% remains auto because the parent's specified height is auto", child.Content.Height)
					}
					if grandchild.Content.Height != 300 {
						t.Errorf("grandchild content height = %v, want its intrinsic 300px height", grandchild.Content.Height)
					}
				})
		}
	}
}

// Stage 1739: percentage min/max-height on a child also remain unresolved
// when its auto-height containing block has only a used min/max height.
func TestLayoutModernInlineFlowRootsAutoHeightKeepsChildPercentageMinMaxAuto(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: %s; box-sizing: border-box; width: 400px; height: auto; min-height: 40%%; max-height: 60%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { height: 50%%; min-height: 60%%; max-height: 80%%; }
					.grandchild { height: 300px; }
				</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, display, direction)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil {
								continue
							}
							if item.sourceNode != nil {
								for _, attr := range item.sourceNode.Attr {
									if attr.Key == "class" && strings.Contains(" "+attr.Val+" ", " "+className+" ") {
										return item
									}
								}
							}
							if found := find(item.Children); found != nil {
								return found
							}
						}
						return nil
					}
					return find(boxes)
				}
				parent := findClass("parent")
				child := findClass("child")
				grandchild := findClass("grandchild")
				if parent == nil || child == nil || grandchild == nil {
					t.Fatalf("layout tree is missing a target box: parent=%v child=%v grandchild=%v", parent != nil, child != nil, grandchild != nil)
				}
				if parent.Content.Height != 276 {
					t.Errorf("parent content height = %v, want 276 after max-height:60%% clamps the 300px intrinsic child", parent.Content.Height)
				}
				if child.Content.Height != 300 {
					t.Errorf("child content height = %v, want 300: percentage height/min-height/max-height must not resolve against the parent's auto height", child.Content.Height)
				}
				if grandchild.Content.Height != 300 {
					t.Errorf("grandchild content height = %v, want its intrinsic 300px height", grandchild.Content.Height)
				}
			})
		}
	}
}
 
// Stage 1740: percentage height constraints remain auto-like on a modern
// inline flow-root child when its block flow-root containing block has auto height.
func TestLayoutModernInlineFlowRootsAutoHeightKeepsChildPercentageMinMaxAutoInlineChild(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, childDisplay := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(childDisplay, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: flow-root; box-sizing: border-box; width: 400px; height: auto; min-height: 40%%; max-height: 60%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { display: %s; height: 50%%; min-height: 60%%; max-height: 80%%; }
					.grandchild { height: 300px; }
				</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, direction, childDisplay)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil { continue }
							if item.sourceNode != nil {
								for _, attr := range item.sourceNode.Attr {
									if attr.Key == "class" && strings.Contains(" "+attr.Val+" ", " "+className+" ") { return item }
								}
							}
							if found := find(item.Children); found != nil { return found }
						}
						return nil
					}
					return find(boxes)
				}
				parent, child, grandchild := findClass("parent"), findClass("child"), findClass("grandchild")
				if parent == nil || child == nil || grandchild == nil {
					t.Fatalf("layout tree is missing a target box: parent=%v child=%v grandchild=%v", parent != nil, child != nil, grandchild != nil)
				}
				if parent.Content.Height != 276 { t.Errorf("parent content height = %v, want 276 after max-height:60%% clamps the intrinsic child", parent.Content.Height) }
				if child.Content.Height != 300 { t.Errorf("modern inline flow-root child content height = %v, want 300: percentage height/min-height/max-height must remain unresolved against the auto-height parent", child.Content.Height) }
				if grandchild.Content.Height != 300 { t.Errorf("grandchild content height = %v, want its intrinsic 300px height", grandchild.Content.Height) }
			})
		}
	}
}
 
// Stage 1741: a min-height-only auto-height parent does not make percentage
// height constraints definite for a modern inline flow-root child.
func TestLayoutModernInlineFlowRootsAutoHeightMinHeightKeepsChildPercentageMinMaxAuto(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, childDisplay := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(childDisplay, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: flow-root; box-sizing: border-box; width: 400px; height: auto; min-height: 40%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { display: %s; height: 50%%; min-height: 60%%; max-height: 80%%; }
					.grandchild { height: 30px; }
				</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, direction, childDisplay)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil { continue }
							if item.sourceNode != nil {
								for _, attr := range item.sourceNode.Attr {
									if attr.Key == "class" && strings.Contains(" "+attr.Val+" ", " "+className+" ") { return item }
								}
							}
							if found := find(item.Children); found != nil { return found }
						}
						return nil
					}
					return find(boxes)
				}
				parent, child, grandchild := findClass("parent"), findClass("child"), findClass("grandchild")
				if parent == nil || child == nil || grandchild == nil {
					t.Fatalf("layout tree is missing a target box: parent=%v child=%v grandchild=%v", parent != nil, child != nil, grandchild != nil)
				}
				if parent.Content.Height != 156 { t.Errorf("parent content height = %v, want 156 from min-height:40%%", parent.Content.Height) }
				if child.Content.Height != 30 { t.Errorf("modern inline flow-root child content height = %v, want 30: percentage height/min-height/max-height must remain unresolved against the auto-height parent", child.Content.Height) }
				if grandchild.Content.Height != 30 { t.Errorf("grandchild content height = %v, want its intrinsic 30px height", grandchild.Content.Height) }
			})
		}
	}
}

// Stage 1742: percentage height constraints remain auto-like on a modern
// inline flow-root child when its block flow-root parent has max-height only.
func TestLayoutModernInlineFlowRootsAutoHeightMaxHeightKeepsChildPercentageMinMaxAuto(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, childDisplay := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(childDisplay, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					body { width: 400px; height: 600px; }
					.parent { display: flow-root; box-sizing: border-box; width: 400px; height: auto; max-height: 40%%; padding: 10%%; border: 2px solid; direction: %s; }
					.child { display: %s; height: 50%%; min-height: 60%%; max-height: 80%%; }
					.grandchild { height: 300px; }
				</style></head><body><div class="parent"><div class="child"><div class="grandchild"></div></div></div></body></html>`, direction, childDisplay)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				findClass := func(className string) *LayoutBox {
					var find func([]*LayoutBox) *LayoutBox
					find = func(items []*LayoutBox) *LayoutBox {
						for _, item := range items {
							if item == nil { continue }
							if item.sourceNode != nil {
								for _, attr := range item.sourceNode.Attr {
									if attr.Key == "class" && strings.Contains(" "+attr.Val+" ", " "+className+" ") { return item }
								}
							}
							if found := find(item.Children); found != nil { return found }
						}
						return nil
					}
					return find(boxes)
				}
				parent, child, grandchild := findClass("parent"), findClass("child"), findClass("grandchild")
				if parent == nil || child == nil || grandchild == nil {
					t.Fatalf("layout tree is missing a target box: parent=%v child=%v grandchild=%v", parent != nil, child != nil, grandchild != nil)
				}
				if parent.Content.Height != 156 { t.Errorf("parent content height = %v, want 156 after max-height:40%%", parent.Content.Height) }
				if child.Content.Height != 300 { t.Errorf("modern inline flow-root child content height = %v, want 300: percentage height/min-height/max-height must remain unresolved against the auto-height parent", child.Content.Height) }
				if grandchild.Content.Height != 300 { t.Errorf("grandchild content height = %v, want its intrinsic 300px height", grandchild.Content.Height) }
			})
		}
	}
}

