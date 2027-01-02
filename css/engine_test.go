package css

import "testing"

func TestInitialValuesReturnsIndependentCopy(t *testing.T) {
	first := InitialValues()
	if first["display"] != "inline" || first["font-size"] != "16px" {
		t.Fatalf("unexpected initial values: %#v", first)
	}
	first["display"] = "block"
	second := InitialValues()
	if second["display"] != "inline" {
		t.Fatalf("InitialValues exposed shared mutable state: %#v", second)
	}
}

func TestIsInheritedProperty(t *testing.T) {
	for _, property := range []string{"color", "COLOR", " font-family ", "letter-spacing", "--theme-color"} {
		if !IsInheritedProperty(property) {
			t.Errorf("IsInheritedProperty(%q) = false, want true", property)
		}
	}
	for _, property := range []string{"display", "margin", "background-color", "unknown-property"} {
		if IsInheritedProperty(property) {
			t.Errorf("IsInheritedProperty(%q) = true, want false", property)
		}
	}
}

func TestComputedStyleCopiesAndNormalizesProperties(t *testing.T) {
	values := map[string]string{"COLOR": "navy", "--Accent": "gold"}
	style := NewComputedStyle(values)
	values["COLOR"] = "red"
	if got, ok := style.Get("color"); !ok || got != "navy" {
		t.Fatalf("Get(color) = %q, %v; want navy, true", got, ok)
	}
	if got, ok := style.Get("--Accent"); !ok || got != "gold" {
		t.Fatalf("Get(--Accent) = %q, %v; want gold, true", got, ok)
	}
	copy := style.Properties()
	copy["color"] = "red"
	if got, _ := style.Get("color"); got != "navy" {
		t.Fatalf("Properties exposed mutable state: %q", got)
	}
}
