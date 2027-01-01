package goheadless

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"strings"
	"testing"
)

func TestRasterizeDisplayListClipsAndPaintsInOrder(t *testing.T) {
	l := &DisplayList{Viewport: Rect{Width: 4, Height: 3}, Items: []PaintCommand{
		{Kind: PaintBackground, Rect: Rect{X: -1, Y: -1, Width: 3, Height: 3}, Color: "red"},
		{Kind: PaintBorder, Rect: Rect{X: 1, Y: 1, Width: 4, Height: 2}, Color: "#0000ff", BorderStyle: "solid"},
	}}
	img, err := RasterizeDisplayList(l)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("background=%v", got)
	}
	if got := img.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("border=%v", got)
	}
	if got := img.RGBAAt(3, 2); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("clipped edge=%v", got)
	}
}

func TestRasterizeDisplayListAlpha(t *testing.T) {
	l := &DisplayList{Viewport: Rect{Width: 1, Height: 1}, Items: []PaintCommand{
		{Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: "#ff0000"},
		{Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: "rgba(0,0,255,0.5)"},
	}}
	img, err := RasterizeDisplayList(l)
	if err != nil {
		t.Fatal(err)
	}
	c := img.RGBAAt(0, 0)
	if c.R < 120 || c.R > 130 || c.B < 125 || c.B > 130 || c.A != 255 {
		t.Fatalf("composite=%v", c)
	}
}

func TestEncodePNG(t *testing.T) {
	b, err := EncodePNG(&DisplayList{Viewport: Rect{Width: 2, Height: 1}, Items: []PaintCommand{{Kind: PaintBackground, Rect: Rect{Width: 2, Height: 1}, Color: "green"}}})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 2 || img.Bounds().Dy() != 1 {
		t.Fatalf("bounds=%v", img.Bounds())
	}
}

func TestRasterizeRejectsTextAndInvalidColor(t *testing.T) {
	for _, c := range []PaintCommand{{Kind: PaintText, Text: "hello"}, {Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: "bogus"}} {
		_, err := RasterizeDisplayList(&DisplayList{Viewport: Rect{Width: 1, Height: 1}, Items: []PaintCommand{c}})
		if err == nil {
			t.Fatalf("expected error for %+v", c)
		}
	}
}

func TestParseRasterColorValidatesFunctionalNotation(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{name: "percentage channels round to nearest byte", input: "rgb(50%, 0%, 100%)", want: color.RGBA{R: 128, B: 255, A: 255}},
		{name: "rgba percentage alpha", input: "rgba(100%, 0%, 0%, 50%)", want: color.RGBA{R: 255, A: 128}},
		{name: "rgba decimal alpha", input: "rgba(0, 0, 255, 0.25)", want: color.RGBA{B: 255, A: 64}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterColorRejectsNonFiniteAndMismatchedFunctions(t *testing.T) {
	for _, input := range []string{
		"rgb(NaN, 0, 0)", "rgb(+Inf, 0, 0)", "rgba(0, 0, 0, NaN)",
		"rgba(0, 0, 0, +Inf)", "rgb(0, 0, 0, 1)", "rgba(0, 0, 0)",
		"rgba(0, 0, 0, 101%)", "rgb(101%, 0%, 0%)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
			}
		})
	}
}

func TestParseRasterColorHSLFormsAndHueUnits(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{name: "legacy hsl red", input: "hsl(0, 100%, 50%)", want: color.RGBA{R: 255, A: 255}},
		{name: "legacy hsla green", input: "hsla(120, 100%, 50%, 0.5)", want: color.RGBA{G: 255, A: 128}},
		{name: "modern space slash blue", input: "hsl(240 100% 50% / 25%)", want: color.RGBA{B: 255, A: 64}},
		{name: "turn hue wraps to 120 degrees", input: "hsl(1.3333333333333333turn 100% 50%)", want: color.RGBA{G: 255, A: 255}},
		{name: "negative radian hue wraps", input: "hsl(2.0943951023931953rad 100% 50%)", want: color.RGBA{G: 255, A: 255}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterColorRejectsInvalidHSL(t *testing.T) {
	for _, input := range []string{
		"hsl(0 101% 50%)", "hsl(0 50 50%)", "hsl(NaN 50% 50%)",
		"hsla(0, 50%, 50%)",
		"hsl(0, 50%, 50%, 0.5)", "hsl(0 50% 50% /)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
			}
		})
	}
}

func TestParseRasterColorModernRGBSyntax(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{name: "space separated integer channels", input: "rgb(255 0 128)", want: color.RGBA{R: 255, B: 128, A: 255}},
		{name: "space separated percentages", input: "rgb(50% 0% 100%)", want: color.RGBA{R: 128, B: 255, A: 255}},
		{name: "slash decimal alpha", input: "rgb(255 0 0 / 0.5)", want: color.RGBA{R: 255, A: 128}},
		{name: "slash percentage alpha", input: "rgb(0 0 255 / 25%)", want: color.RGBA{B: 255, A: 64}},
		{name: "rgba modern alias", input: "rgba(0 255 0 / 75%)", want: color.RGBA{G: 255, A: 191}},
		{name: "modern rgb without alpha", input: "rgba(255 255 255)", want: color.RGBA{R: 255, G: 255, B: 255, A: 255}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterColorRejectsMalformedModernRGB(t *testing.T) {
	for _, input := range []string{
		"rgb(1 2)", "rgb(1 2 3 /)", "rgb(1 2 3 / 0.5 / 0.2)",
		"rgb(1, 2, 3 / 0.5)", "rgb(1 2 3 0.5)",
		"rgb(256 0 0)", "rgb(0 0 0 / 101%)", "rgb(0 0 0 / NaN)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
			}
		})
	}
}

func TestRasterizeDisplayListAlphaPremultipliedComposition(t *testing.T) {
	for _, tc := range []struct {
		name  string
		color string
		want  color.RGBA
	}{
		{name: "half blue over opaque red", color: "rgba(0,0,255,0.5)", want: color.RGBA{R: 127, B: 128, A: 255}},
		{name: "quarter green over opaque red", color: "rgb(0 255 0 / 25%)", want: color.RGBA{R: 191, G: 64, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{Viewport: Rect{Width: 1, Height: 1}, Items: []PaintCommand{
				{Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: "#ff0000"},
				{Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: tc.color},
			}})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(0, 0); got != tc.want {
				t.Fatalf("composite = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestRasterizeDisplayListAlphaUsesPremultipliedSource(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{Viewport: Rect{Width: 1, Height: 1}, Items: []PaintCommand{
		{Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: "#ff0000"},
		{Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: "rgba(0,0,255,0.5)"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got := img.RGBAAt(0, 0)
	if got.R < 120 || got.R > 130 || got.B < 125 || got.B > 130 || got.A != 255 {
		t.Fatalf("composite = %v, want approximately {127 0 128 255}", got)
	}
}

func TestRasterizeDisplayListAlphaPreservesTransparencyOnEmptyCanvas(t *testing.T) {
	for _, tc := range []struct {
		name  string
		color string
		want  color.RGBA
	}{
		{name: "half-alpha red", color: "rgba(255, 0, 0, 0.5)", want: color.RGBA{R: 128, A: 128}},
		{name: "quarter-alpha blue", color: "rgb(0 0 255 / 25%)", want: color.RGBA{B: 64, A: 64}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 1, Height: 1},
				Items: []PaintCommand{{
					Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: tc.color,
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(0, 0); got != tc.want {
				t.Fatalf("transparent-canvas pixel = %#v, want premultiplied %#v", got, tc.want)
			}
		})
	}
}

func TestRasterizeDisplayListAlphaCompositesTranslucentLayersOnTransparentCanvas(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 1, Height: 1},
		Items: []PaintCommand{
			{Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: "rgba(255, 0, 0, 0.5)"},
			{Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: "rgb(0 0 255 / 25%)"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// The blue source is composited over premultiplied half-alpha red:
	// red = 128 * (1 - 64/255) ~= 96, blue = 64, alpha = 64 + 128 * (1 - 64/255) = 160.
	if got, want := img.RGBAAt(0, 0), (color.RGBA{R: 96, B: 64, A: 160}); got != want {
		t.Fatalf("translucent layers over transparent canvas = %#v, want %#v", got, want)
	}
}

func TestParseRasterColorSRGBFunction(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{name: "normalized channels", input: "color(srgb 1 0 0)", want: color.RGBA{R: 255, A: 255}},
		{name: "fractional channels", input: "color(srgb 0.5 0.25 0)", want: color.RGBA{R: 128, G: 64, A: 255}},
		{name: "decimal alpha", input: "color(srgb 0 0 1 / 0.5)", want: color.RGBA{B: 255, A: 128}},
		{name: "percentage alpha", input: "color(srgb 0 1 0 / 25%)", want: color.RGBA{G: 255, A: 64}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterColorRejectsUnsupportedColorFunctionForms(t *testing.T) {
	for _, input := range []string{
		"color(unsupported-space 1 0 0)",
		"color(srgb 1 0)",
		"color(srgb 1 0 0 0.5)",
		"color(srgb NaN 0 0)",
		"color(srgb +Inf 0 0)",
		"color(srgb 1 0 0 /)",
		"color(srgb 1 0 0 / 0.5 / 0.2)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
			}
		})
	}
}

func TestParseRasterColorSRGBLinearFunction(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{name: "linear black", input: "color(srgb-linear 0 0 0)", want: color.RGBA{A: 255}},
		{name: "linear white", input: "color(srgb-linear 1 1 1)", want: color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{name: "linear midpoint uses sRGB transfer curve", input: "color(srgb-linear 0.5 0.5 0.5)", want: color.RGBA{R: 188, G: 188, B: 188, A: 255}},
		{name: "linear red with alpha", input: "color(srgb-linear 1 0 0 / 0.5)", want: color.RGBA{R: 255, A: 128}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterColorHWBFunction(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{name: "pure red", input: "hwb(0 0% 0%)", want: color.RGBA{R: 255, A: 255}},
		{name: "half white red", input: "hwb(0 50% 0%)", want: color.RGBA{R: 255, G: 128, B: 128, A: 255}},
		{name: "half black red", input: "hwb(0 0% 50%)", want: color.RGBA{R: 128, A: 255}},
		{name: "whiteness and blackness normalize to gray", input: "hwb(240 60% 60%)", want: color.RGBA{R: 128, G: 128, B: 128, A: 255}},
		{name: "hue units and alpha", input: "hwb(0.5turn 0% 0% / 25%)", want: color.RGBA{G: 255, B: 255, A: 64}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterColorRejectsMalformedHWBFunction(t *testing.T) {
	for _, input := range []string{
		"hwb(0 0%)",
		"hwb(0 0% 0% 0%)",
		"hwb(0 0 0%)",
		"hwb(0 101% 0%)",
		"hwb(0 0% -1%)",
		"hwb(0 0% 0% /)",
		"hwb(0 0% 0% / 0.5 / 0.2)",
		"hwb(NaN 0% 0%)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
			}
		})
	}
}

func TestParseRasterColorLabLCH(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"lab(0 0 0)", color.RGBA{A: 255}},
		{"lab(100% 0 0)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"lch(100 0 0)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"lab(50% 0 0 / 50%)", color.RGBA{R: 119, G: 119, B: 119, A: 128}},
		{"lch(50 0 0deg / 0.25)", color.RGBA{R: 119, G: 119, B: 119, A: 64}},
		{"lab(54.29 80.81 69.89)", color.RGBA{R: 255, G: 0, B: 0, A: 255}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterColorRejectsMalformedLabLCH(t *testing.T) {
	for _, input := range []string{
		"lab(50 0)", "lab(50 0 0 0)", "lab(NaN 0 0)",
		"lab(50 0 0 /)", "lab(50 0 0 / 0.5 / 0.2)",
		"lch(50 20 invalid)", "lch(50 20 NaN)", "lch(50, 20, 30)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
			}
		})
	}
}

func TestParseRasterColorOKLabOKLCH(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"oklab(0 0 0)", color.RGBA{A: 255}},
		{"oklab(100% 0 0)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"oklch(100% 0 0deg)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"oklab(50% 0 0 / 50%)", color.RGBA{R: 99, G: 99, B: 99, A: 128}},
		{"oklab(0.62795536 0.22486306 0.1258463)", color.RGBA{R: 255, A: 255}},
		{"oklch(0.5 0 0 / 0.25)", color.RGBA{R: 99, G: 99, B: 99, A: 64}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterColorRejectsMalformedOKLabOKLCH(t *testing.T) {
	for _, input := range []string{
		"oklab(0.5 0)", "oklab(0.5 0 0 0)", "oklab(NaN 0 0)",
		"oklab(0.5 0 0 /)", "oklab(0.5 0 0 / 0.5 / 0.2)",
		"oklch(0.5 0 invalid)", "oklch(0.5 0 NaN)", "oklch(0.5, 0, 0)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
			}
		})
	}
}

// Test rasterizer uses a mask with a negative bearing and a partial coverage pixel.
type testCoverageRasterizer struct{ fail bool }

func (r testCoverageRasterizer) RasterizeText(text string, style TextStyle) (*image.Alpha, error) {
	if r.fail {
		return nil, errors.New("test rasterizer failure")
	}
	if text == " " {
		return nil, nil
	}
	m := image.NewAlpha(image.Rect(-1, -1, 2, 1))
	m.SetAlpha(-1, -1, color.Alpha{A: 255})
	m.SetAlpha(0, -1, color.Alpha{A: 128})
	m.SetAlpha(1, 0, color.Alpha{A: 255})
	return m, nil
}

func TestRasterizeDisplayListWithTextCoverage(t *testing.T) {
	l := &DisplayList{Viewport: Rect{Width: 3, Height: 2}, Items: []PaintCommand{
		{Kind: PaintBackground, Rect: Rect{Width: 3, Height: 2}, Color: "white"},
		{Kind: PaintText, Rect: Rect{X: 0}, Baseline: 1, Text: "x", Color: "red"},
		{Kind: PaintText, Rect: Rect{X: 2}, Baseline: 1, Text: " ", Color: "blue"},
		{Kind: PaintBorder, Rect: Rect{X: 1, Y: 1, Width: 1, Height: 1}, Color: "blue"},
	}}
	img, err := RasterizeDisplayListWithText(l, testCoverageRasterizer{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		x, y int
		want color.RGBA
	}{
		{0, 0, color.RGBA{R: 255, G: 127, B: 127, A: 255}},
		{1, 1, color.RGBA{B: 255, A: 255}},
		{2, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255}},
	} {
		if got := img.RGBAAt(tc.x, tc.y); got != tc.want {
			t.Fatalf("pixel (%d,%d)=%v want %v", tc.x, tc.y, got, tc.want)
		}
	}
	if _, err := RasterizeDisplayList(l); err == nil {
		t.Fatal("expected missing rasterizer error")
	}
	if _, err := RasterizeDisplayListWithText(l, testCoverageRasterizer{fail: true}); err == nil {
		t.Fatal("expected rasterizer error")
	}
}

func TestEncodePNGWithText(t *testing.T) {
	l := &DisplayList{Viewport: Rect{Width: 3, Height: 2}, Items: []PaintCommand{
		{Kind: PaintBackground, Rect: Rect{Width: 3, Height: 2}, Color: "white"},
		{Kind: PaintText, Rect: Rect{X: 0}, Baseline: 1, Text: "x", Color: "red"},
	}}
	data, err := EncodePNGWithText(l, testCoverageRasterizer{})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 3 || img.Bounds().Dy() != 2 {
		t.Fatal("unexpected PNG dimensions")
	}
	r, g, b, a := img.At(0, 0).RGBA()
	if r != 65535 || g != 32639 || b != 32639 || a != 65535 {
		t.Fatalf("unexpected text pixel: %d %d %d %d", r, g, b, a)
	}
	if _, err := EncodePNGWithText(l, nil); err == nil {
		t.Fatal("expected missing rasterizer error")
	}
	if _, err := EncodePNGWithText(l, testCoverageRasterizer{fail: true}); err == nil {
		t.Fatal("expected backend error")
	}
}

func TestBitmapFontShapingAndRaster(t *testing.T) {
	f := BitmapFont{}
	style := TextStyle{FontSize: "6px"}
	shaped, err := f.ShapeText("A 1", style)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateShapedText("A 1", shaped); err != nil {
		t.Fatal(err)
	}
	if shaped.Ascent != 5 || shaped.Descent != 1 || len(shaped.Clusters) != 3 || !shaped.Clusters[1].BreakAfter || shaped.Clusters[0].Advance != 4 {
		t.Fatalf("shape=%+v", shaped)
	}
	mask, err := f.RasterizeText("A 1", style)
	if err != nil {
		t.Fatal(err)
	}
	if mask.Bounds() != image.Rect(0, -5, 12, 0) || mask.AlphaAt(1, -5).A != 255 || mask.AlphaAt(4, -5).A != 0 {
		t.Fatal("unexpected glyph mask")
	}
	l := &DisplayList{Viewport: Rect{Width: 12, Height: 6}, Items: []PaintCommand{{Kind: PaintText, Rect: Rect{Width: 12, Height: 6}, Baseline: 5, Text: "A 1", Color: "red", TextStyle: style}}}
	img, err := RasterizeDisplayListWithText(l, f)
	if err != nil {
		t.Fatal(err)
	}
	if img.RGBAAt(1, 0) != (color.RGBA{R: 255, A: 255}) {
		t.Fatal("missing glyph pixel")
	}
	for _, s := range []string{"a", "中", "!"} {
		if _, err := f.ShapeText(s, style); err == nil {
			t.Fatalf("accepted %q", s)
		}
	}
	if _, err := f.ShapeText("A", TextStyle{FontSize: "13px"}); err == nil {
		t.Fatal("accepted unsupported size")
	}
}

func TestParseRasterColorDisplayP3(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"color(display-p3 0 0 0)", color.RGBA{A: 255}},
		{"color(display-p3 1 1 1)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"color(display-p3 1 0 0 / 50%)", color.RGBA{R: 255, A: 128}},
		{"color(display-p3 0 1 0)", color.RGBA{G: 255, A: 255}},
		{"color(display-p3 0 0 1)", color.RGBA{B: 255, A: 255}},
		{"color(display-p3 0.5 0.5 0.5)", color.RGBA{R: 128, G: 128, B: 128, A: 255}},
		{"color(display-p3 0.5 0 0)", color.RGBA{R: 140, A: 255}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}
func TestParseRasterColorRejectsMalformedDisplayP3(t *testing.T) {
	for _, input := range []string{"color(display-p3 1 0)", "color(display-p3 1 0 0 1)", "color(display-p3 NaN 0 0)", "color(display-p3 0 0 0 /)", "color(display-p3 0 0 0 / 0.5 / 0.2)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestParseRasterColorCSSNamedColors(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"aliceblue", color.RGBA{R: 240, G: 248, B: 255, A: 255}},
		{"RebeccaPurple", color.RGBA{R: 102, G: 51, B: 153, A: 255}},
		{"  LightGoldenRodYellow  ", color.RGBA{R: 250, G: 250, B: 210, A: 255}},
		{"aqua", color.RGBA{G: 255, B: 255, A: 255}},
		{"cyan", color.RGBA{G: 255, B: 255, A: 255}},
		{"fuchsia", color.RGBA{R: 255, B: 255, A: 255}},
		{"magenta", color.RGBA{R: 255, B: 255, A: 255}},
		{"darkgray", color.RGBA{R: 169, G: 169, B: 169, A: 255}},
		{"darkgrey", color.RGBA{R: 169, G: 169, B: 169, A: 255}},
		{"green", color.RGBA{G: 128, A: 255}},
		{"lime", color.RGBA{G: 255, A: 255}},
		{"transparent", color.RGBA{}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
	for _, input := range []string{"notacolor", "currentcolor", "rebecca purple"} {
		if _, err := parseRasterColor(input); err == nil {
			t.Fatalf("accepted %q", input)
		}
	}
}

func TestParseRasterColorAdobeRGB(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"color(a98-rgb 0 0 0)", color.RGBA{A: 255}},
		{"color(a98-rgb 1 1 1)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"color(a98-rgb 1 0 0)", color.RGBA{R: 255, A: 255}},
		{"color(a98-rgb 0 1 0 / 50%)", color.RGBA{G: 255, A: 128}},
		{"color(a98-rgb 0 0 1)", color.RGBA{B: 255, A: 255}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
	for _, input := range []string{"color(a98-rgb 1 0)", "color(a98-rgb 0 0 1 /)", "color(a98-rgb NaN 0 0)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
}

func TestParseRasterColorProPhotoRGB(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"color(prophoto-rgb 0 0 0)", color.RGBA{A: 255}},
		{"color(prophoto-rgb 1 1 1)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"color(prophoto-rgb 1 0 0)", color.RGBA{R: 255, A: 255}},
		{"color(prophoto-rgb 0 1 0 / 50%)", color.RGBA{G: 255, A: 128}},
		{"color(prophoto-rgb 0 0 1)", color.RGBA{B: 255, A: 255}},
		{"color(prophoto-rgb 0.03125 0.03125 0.03125)", color.RGBA{R: 6, G: 6, B: 6, A: 255}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
	for _, input := range []string{"color(prophoto-rgb 1 0)", "color(prophoto-rgb 0 0 1 /)", "color(prophoto-rgb NaN 0 0)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
}

func TestParseRasterColorRec2020(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"color(rec2020 0 0 0)", color.RGBA{A: 255}},
		{"color(rec2020 1 1 1)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"color(rec2020 1 0 0)", color.RGBA{R: 255, A: 255}},
		{"color(rec2020 0 1 0 / 50%)", color.RGBA{G: 255, A: 128}},
		{"color(rec2020 0 0 1)", color.RGBA{B: 255, A: 255}},
		{"color(rec2020 0.045 0.045 0.045)", color.RGBA{R: 25, G: 25, B: 25, A: 255}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
	for _, input := range []string{"color(rec2020 1 0)", "color(rec2020 0 0 1 /)", "color(rec2020 NaN 0 0)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
}

func TestParseRasterColorXYZ(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"color(xyz 0 0 0)", color.RGBA{A: 255}},
		{"color(xyz-d65 0.95045593 1 1.08905775)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"color(xyz 0.4123908 0.212639 0.0193308 / 50%)", color.RGBA{R: 255, A: 128}},
		{"color(xyz-d50 0.9642957 1 0.8251046)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"color(xyz-d50 0 0 0)", color.RGBA{A: 255}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
	for _, input := range []string{"color(xyz 1 0)", "color(xyz-d65 0 0 1 /)", "color(xyz NaN 0 0)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
}

func TestParseRasterColorFunctionPercentChannels(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"color(srgb 100% 0% 50% / 25%)", color.RGBA{R: 255, B: 128, A: 64}},
		{"color(srgb-linear 0% 0% 100%)", color.RGBA{B: 255, A: 255}},
		{"color(display-p3 100% 0% 0%)", color.RGBA{R: 255, A: 255}},
		{"color(xyz-d65 0% 0% 0%)", color.RGBA{A: 255}},
		{"color(srgb 1 50% 0)", color.RGBA{R: 255, G: 128, A: 255}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
	for _, input := range []string{"color(srgb % 0 0)", "color(srgb 10%% 0 0)", "color(srgb NaN% 0 0)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
}

// TestParseRasterColorFunctionRejectsConversionOverflow ensures finite CSS
// components are rejected when a color-space transfer curve or matrix overflows.
func TestParseRasterColorFunctionRejectsConversionOverflow(t *testing.T) {
	for _, input := range []string{
		"color(display-p3 1e308 0 0)",
		"color(a98-rgb 1e308 0 0)",
		"color(prophoto-rgb 1e308 0 0)",
		"color(rec2020 1e308 0 0)",
		"color(xyz-d65 1e308 0 0)",
		"color(xyz-d50 1e308 0 0)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected conversion overflow error for %q", input)
			}
		})
	}
}

// TestParseRasterColorFunctionExtendedRangeAcceptance verifies that finite
// out-of-range components and alpha are accepted by CSS color() and clipped
// at the raster output boundary, while malformed tokens remain rejected.
func TestParseRasterColorFunctionExtendedRangeAcceptance(t *testing.T) {
	for _, input := range []string{
		"color(srgb -0.1 0 0)",
		"color(srgb 1.1 0 0)",
		"color(srgb 101% 0 0)",
		"color(srgb -1% 0 0)",
		"color(display-p3 -0.1 0 0)",
		"color(display-p3 1.1 0 0)",
		"color(xyz-d50 -1 0 0)",
		"color(a98-rgb -1 0 0)",
		"color(prophoto-rgb -1 0 0)",
		"color(rec2020 -1 0 0)",
		"color(srgb 0 0 0 / 101%)",
		"color(srgb 0 0 0 / -10%)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err != nil {
				t.Fatalf("parseRasterColor(%q): %v", input, err)
			}
		})
	}
}

func TestParseRasterColorFunctionMissingComponents(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"color(srgb none 50% none)", color.RGBA{G: 128, A: 255}},
		{"color(srgb none none none / none)", color.RGBA{}},
		{"color(srgb 1 none 0 / none)", color.RGBA{R: 255}},
		{"color(srgb-linear none 1 none / 50%)", color.RGBA{G: 255, A: 128}},
		{"color(xyz none none none)", color.RGBA{A: 255}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
	for _, input := range []string{"color(srgb nones 0 0)", "color(srgb none% 0 0)", "color(srgb 0 0 0 / nones)", "color(srgb 0 0 0 / none / none)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
}

// TestParseRasterColorFunctionMissingComponentsAcrossSpaces verifies that
// CSS none components resolve to zero consistently for every supported
// color() space, including each channel position and alpha.
func TestParseRasterColorFunctionMissingComponentsAcrossSpaces(t *testing.T) {
	spaces := []string{
		"srgb", "srgb-linear", "display-p3", "a98-rgb", "prophoto-rgb",
		"rec2020", "xyz", "xyz-d65", "xyz-d50",
	}
	for _, space := range spaces {
		t.Run(space, func(t *testing.T) {
			for channel := 0; channel < 3; channel++ {
				for _, tc := range []struct {
					name, zero string
				}{
					{"number", "0"},
					{"percentage", "0%"},
				} {
					fields := []string{"0.2", "0.3", "0.4"}
					if tc.name == "percentage" {
						fields = []string{"20%", "30%", "40%"}
					}
					missingFields := append([]string(nil), fields...)
					missingFields[channel] = "none"
					missing := "color(" + space + " " + strings.Join(missingFields, " ") + ")"
					zeroFields := append([]string(nil), fields...)
					zeroFields[channel] = tc.zero
					explicitZero := "color(" + space + " " + strings.Join(zeroFields, " ") + ")"
					gotMissing, err := parseRasterColor(missing)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", missing, err)
					}
					gotZero, err := parseRasterColor(explicitZero)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", explicitZero, err)
					}
					if gotMissing != gotZero {
						t.Errorf("%s channel %d: none %q = %#v, zero %q = %#v", tc.name, channel+1, missing, gotMissing, explicitZero, gotZero)
					}
				}
			}

			withNone := "color(" + space + " 0.2 0.3 0.4 / none)"
			withZero := "color(" + space + " 0.2 0.3 0.4 / 0)"
			withoutAlpha := "color(" + space + " 0.2 0.3 0.4)"
			gotNone, err := parseRasterColor(withNone)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", withNone, err)
			}
			gotZero, err := parseRasterColor(withZero)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", withZero, err)
			}
			gotDefault, err := parseRasterColor(withoutAlpha)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", withoutAlpha, err)
			}
			if gotNone.A != 0 || gotZero.A != 0 || gotDefault.A != 255 {
				t.Errorf("alpha none=%d explicit zero=%d omitted=%d; want 0, 0, 255", gotNone.A, gotZero.A, gotDefault.A)
			}
		})
	}
}

func TestParseRasterLabMissingComponents(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"lab(none none none)", color.RGBA{A: 255}},
		{"lch(none none none / none)", color.RGBA{}},
		{"oklab(none none none)", color.RGBA{A: 255}},
		{"oklch(none none none / none)", color.RGBA{}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
	for _, input := range []string{"lab(nones 0 0)", "lch(0 0 none%)", "oklab(0 none% 0)", "oklch(0 0 0 / nones)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
}

func TestParseRasterModernMissingComponents(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"rgb(none 255 none / none)", color.RGBA{G: 255}},
		{"rgba(none 0 255 / 50%)", color.RGBA{B: 255, A: 128}},
		{"hsl(none 100% 50%)", color.RGBA{R: 255, A: 255}},
		{"hsla(120 none 50% / none)", color.RGBA{R: 128, G: 128, B: 128}},
		{"hwb(none none none)", color.RGBA{R: 255, A: 255}},
		{"hwb(120 0% 0% / none)", color.RGBA{G: 255}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
	for _, input := range []string{"rgb(nones 0 0)", "hsl(0 none% 0%)", "hwb(0 0% 0% / nones)", "rgb(none, 0, 0)", "hsl(none, 0%, 0%)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
}

func TestParseRasterLegacyEmptyAlpha(t *testing.T) {
	for _, input := range []string{"rgba(1, 2, 3,)", "rgba(1, 2, 3,  )", "hsla(120, 50%, 50%,)", "hsla(120, 50%, 50%,  )"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"rgba(1, 2, 3, 0)", color.RGBA{R: 1, G: 2, B: 3}},
		{"hsla(120, 100%, 50%, 0)", color.RGBA{G: 255}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func TestParseRasterColorNumberSyntax(t *testing.T) {
	for _, input := range []string{
		"rgb(0x1p0 0 0)", "rgb(1_0 0 0)", "rgb(1. 0 0)",
		"hsl(0x1p0 100% 50%)", "hwb(0 0% 0% / 0x1p-1)",
		"lab(50 0x1p0 0)", "oklab(0.5 0 1_0)", "color(srgb 0x1p0 0 0)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
	for _, tc := range []struct {
		input string
		want  color.RGBA
	}{
		{"rgb(1e2 0 0)", color.RGBA{R: 100, A: 255}},
		{"rgb(+.5 0 0 / 5e-1)", color.RGBA{R: 1, A: 128}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil || got != tc.want {
				t.Fatalf("got %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}

func TestParseRasterLargeHueUnits(t *testing.T) {
	for _, input := range []string{
		"hsl(1e308turn 100% 50%)",
		"hsl(-1e308turn 100% 50%)",
		"hwb(1e308turn 0% 0%)",
		"hsl(1e308rad 100% 50%)",
		"hsl(1e308grad 100% 50%)",
	} {
		t.Run(input, func(t *testing.T) {
			got, err := parseRasterColor(input)
			if err != nil || got.A != 255 {
				t.Fatalf("got %v, %v", got, err)
			}
			if input == "hsl(1e308turn 100% 50%)" || input == "hsl(-1e308turn 100% 50%)" || input == "hwb(1e308turn 0% 0%)" {
				if got != (color.RGBA{R: 255, A: 255}) {
					t.Fatalf("got %v; want red", got)
				}
			}
		})
	}
}

func TestParseRasterHueUnitAdjacency(t *testing.T) {
	for _, input := range []string{
		"hsl(120 deg, 100%, 50%)", "hsla(1 turn, 100%, 50%, 1)",
		"hsl(120 deg 100% 50%)", "hwb(1 turn 0% 0%)",
		"lch(50 30 1 rad)", "oklch(0.5 0.1 1 grad)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
	for _, input := range []string{"hsl(120deg, 100%, 50%)", "hsl(120deg 100% 50%)"} {
		t.Run(input, func(t *testing.T) {
			got, err := parseRasterColor(input)
			if err != nil || got != (color.RGBA{G: 255, A: 255}) {
				t.Fatalf("got %v, %v", got, err)
			}
		})
	}
}

func TestParseRasterPercentageUnitAdjacency(t *testing.T) {
	for _, input := range []string{
		"rgb(50 % 0% 0%)", "rgb(0 0 0 / 50 %)",
		"hsl(0, 100 %, 50%)", "hsl(0 100% 50 %)",
		"hwb(0 0% 0% / 50 %)", "lab(50 % 0 0)",
		"color(srgb 50 % 0 0)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
	for _, input := range []string{"rgb(50% 0% 0% / 50%)", "hsl(0, 100%, 50%)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestParseRasterLegacyRGBChannelUnits(t *testing.T) {
	for _, input := range []string{"rgb(255, 0%, 0)", "rgba(100%, 0, 0%, 1)", "rgb(0%, 0%, 0)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("expected error for %q", input)
			}
		})
	}
	for _, input := range []string{"rgb(255, 0, 0)", "rgba(100%, 0%, 0%, 1)", "rgb(255 0% 0)"} {
		t.Run(input, func(t *testing.T) {
			got, err := parseRasterColor(input)
			if err != nil || got != (color.RGBA{R: 255, A: 255}) {
				t.Fatalf("got %v, %v", got, err)
			}
		})
	}
}

func TestParseRasterHexDigits(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  color.RGBA
		valid bool
	}{
		{"#abc", color.RGBA{R: 170, G: 187, B: 204, A: 255}, true},
		{"#ABCD", color.RGBA{R: 170, G: 187, B: 204, A: 221}, true},
		{"#12345678", color.RGBA{R: 18, G: 52, B: 86, A: 120}, true},
		{"#+12345", color.RGBA{}, false},
		{"#1234567g", color.RGBA{}, false},
		{"#12+456", color.RGBA{}, false},
		{"#１２３", color.RGBA{}, false},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if (err == nil) != tc.valid || (tc.valid && got != tc.want) {
				t.Fatalf("got %v, %v; want %v valid=%v", got, err, tc.want, tc.valid)
			}
		})
	}
}

func TestParseRasterXYZOverflow(t *testing.T) {
	for _, input := range []string{"color(xyz 1e308 0 0)", "color(xyz-d50 0 1e308 0)"} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatal("expected conversion overflow error")
			}
		})
	}
}

func TestParseRasterColorWideGamutNeutralMidtones(t *testing.T) {
	// Neutral inputs exercise each color space's transfer curve and matrix
	// together; all should remain neutral after conversion to sRGB.
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"display-p3", "color(display-p3 0.5 0.5 0.5)", color.RGBA{R: 128, G: 128, B: 128, A: 255}},
		{"a98-rgb", "color(a98-rgb 0.5 0.5 0.5)", color.RGBA{R: 129, G: 129, B: 129, A: 255}},
		{"prophoto-rgb", "color(prophoto-rgb 0.5 0.5 0.5)", color.RGBA{R: 146, G: 146, B: 146, A: 255}},
		{"rec2020", "color(rec2020 0.5 0.5 0.5)", color.RGBA{R: 139, G: 139, B: 139, A: 255}},
		{"xyz-d65", "color(xyz-d65 0.475227965 0.5 0.544528875)", color.RGBA{R: 188, G: 188, B: 188, A: 255}},
		{"srgb-linear", "color(srgb-linear 0.5 0.5 0.5)", color.RGBA{R: 188, G: 188, B: 188, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterColorFunctionPercentComponents(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"srgb", "color(srgb 50% 50% 50% / 50%)", color.RGBA{R: 128, G: 128, B: 128, A: 128}},
		{"srgb-linear", "color(srgb-linear 50% 50% 50% / 50%)", color.RGBA{R: 188, G: 188, B: 188, A: 128}},
		{"display-p3", "color(display-p3 50% 50% 50% / 50%)", color.RGBA{R: 128, G: 128, B: 128, A: 128}},
		{"a98-rgb", "color(a98-rgb 50% 50% 50% / 50%)", color.RGBA{R: 129, G: 129, B: 129, A: 128}},
		{"prophoto-rgb", "color(prophoto-rgb 50% 50% 50% / 50%)", color.RGBA{R: 146, G: 146, B: 146, A: 128}},
		{"rec2020", "color(rec2020 50% 50% 50% / 50%)", color.RGBA{R: 139, G: 139, B: 139, A: 128}},
		{"xyz-d65", "color(xyz-d65 47.5227965% 50% 54.4528875% / 50%)", color.RGBA{R: 188, G: 188, B: 188, A: 128}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterXYZD50NeutralMidtone(t *testing.T) {
	got, err := parseRasterColor("color(xyz-d50 48.21478382% 50% 41.255230125%)")
	if err != nil {
		t.Fatal(err)
	}
	want := color.RGBA{R: 188, G: 188, B: 188, A: 255}
	if got != want {
		t.Fatalf("parseRasterColor(xyz-d50 neutral midpoint) = %#v, want %#v", got, want)
	}
}

func TestParseRasterXYZD50SRGBPrimaries(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"red", "color(xyz-d50 0.4360747 0.2225045 0.0139322)", color.RGBA{R: 255, A: 255}},
		{"green", "color(xyz-d50 0.3850649 0.7168786 0.0971045)", color.RGBA{G: 255, A: 255}},
		{"blue", "color(xyz-d50 0.1430804 0.0606169 0.7141733)", color.RGBA{B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseRasterWideGamutTransferCurveBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name   string
		inputs [3]string
	}{
		{"rec2020", [3]string{
			"color(rec2020 0.0812427582986352 0.0812427582986352 0.0812427582986352)",
			"color(rec2020 0.0812428582986352 0.0812428582986352 0.0812428582986352)",
			"color(rec2020 0.0812429582986352 0.0812429582986352 0.0812429582986352)",
		}},
		{"prophoto-rgb", [3]string{
			"color(prophoto-rgb 0.0312499 0.0312499 0.0312499)",
			"color(prophoto-rgb 0.03125 0.03125 0.03125)",
			"color(prophoto-rgb 0.0312501 0.0312501 0.0312501)",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var previous color.RGBA
			for i, input := range tc.inputs {
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				if got.R != got.G || got.G != got.B {
					t.Fatalf("neutral input %q produced non-neutral output %#v", input, got)
				}
				if i > 0 && (got.R < previous.R || int(got.R)-int(previous.R) > 1) {
					t.Fatalf("transfer curve is discontinuous: previous=%#v current=%#v", previous, got)
				}
				previous = got
			}
		})
	}
}

// TestParseRasterAdobeRGBGammaReferenceSamples checks the Adobe RGB (1998)
// 563/256 decoding exponent against neutral reference samples. Neutral values
// also exercise the conversion matrix without introducing gamut clipping.
func TestParseRasterAdobeRGBGammaReferenceSamples(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  uint8
	}{
		{"10 percent", "color(a98-rgb 0.1 0.1 0.1)", 19},
		{"25 percent", "color(a98-rgb 0.25 0.25 0.25)", 62},
		{"50 percent", "color(a98-rgb 0.5 0.5 0.5)", 129},
		{"75 percent", "color(a98-rgb 0.75 0.75 0.75)", 193},
		{"99 percent", "color(a98-rgb 0.99 0.99 0.99)", 253},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got.R != tc.want || got.G != tc.want || got.B != tc.want || got.A != 255 {
				t.Fatalf("parseRasterColor(%q) = %#v, want neutral {%d %d %d 255}", tc.input, got, tc.want, tc.want, tc.want)
			}
		})
	}
}

// TestParseRasterDisplayP3ReferenceSamples checks non-neutral primary and
// mixed-channel reference values, exercising both the P3 transfer curve and
// the P3-to-linear-sRGB conversion matrix.
func TestParseRasterDisplayP3ReferenceSamples(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"red 10 percent", "color(display-p3 0.1 0 0)", color.RGBA{R: 29, A: 255}},
		{"green 25 percent", "color(display-p3 0 0.25 0)", color.RGBA{G: 65, A: 255}},
		{"blue 50 percent", "color(display-p3 0 0 0.5)", color.RGBA{B: 133, A: 255}},
		{"red 75 percent", "color(display-p3 0.75 0 0)", color.RGBA{R: 209, A: 255}},
		{"green 75 percent", "color(display-p3 0 0.75 0)", color.RGBA{G: 195, A: 255}},
		{"blue 75 percent", "color(display-p3 0 0 0.75)", color.RGBA{B: 199, A: 255}},
		{"mixed channels with alpha", "color(display-p3 0.5 0.25 0.1 / 50%)", color.RGBA{R: 137, G: 59, B: 9, A: 128}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterDisplayP3TransferCurveBoundary checks encoded Display P3
// values immediately below, at, and above the sRGB transfer-curve breakpoint.
func TestParseRasterDisplayP3TransferCurveBoundary(t *testing.T) {
	inputs := []string{
		"color(display-p3 0.040449 0 0)",
		"color(display-p3 0.04045 0 0)",
		"color(display-p3 0.040451 0 0)",
	}
	var previous color.RGBA
	for i, input := range inputs {
		got, err := parseRasterColor(input)
		if err != nil {
			t.Fatalf("parseRasterColor(%q): %v", input, err)
		}
		if got.G != 0 || got.B != 0 || got.A != 255 {
			t.Fatalf("unexpected Display P3 boundary output for %q: %#v", input, got)
		}
		if i > 0 && (got.R < previous.R || int(got.R)-int(previous.R) > 1) {
			t.Fatalf("Display P3 transfer curve is discontinuous: previous=%#v current=%#v", previous, got)
		}
		previous = got
	}
	if previous.R != 12 {
		t.Fatalf("Display P3 transfer curve boundary output = %#v, want red channel 12", previous)
	}
}

// TestParseRasterWideGamutGamutClipping verifies that wide-gamut colors are
// converted to linear sRGB before out-of-gamut components are clipped. The
// mixed samples deliberately produce both negative and above-one components.
func TestParseRasterWideGamutGamutClipping(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"display-p3 negative red component", "color(display-p3 0.1 0.9 0.8 / 75%)", color.RGBA{G: 234, B: 204, A: 191}},
		{"display-p3 upper red clipping", "color(display-p3 0.8 0.1 0.8)", color.RGBA{R: 223, B: 211, A: 255}},
		{"rec2020 negative red component", "color(rec2020 0.1 0.9 0.8 / 25%)", color.RGBA{G: 244, B: 209, A: 64}},
		{"rec2020 upper red clipping", "color(rec2020 0.8 0.1 0.8)", color.RGBA{R: 255, B: 218, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterAdobeProPhotoGamutClipping verifies that Adobe RGB and
// ProPhoto RGB conversions clip negative and above-one linear sRGB components
// only after their respective transfer curves and conversion matrices.
func TestParseRasterAdobeProPhotoGamutClipping(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"adobe rgb negative red", "color(a98-rgb 0.1 0.9 0.8 / 75%)", color.RGBA{G: 230, B: 208, A: 191}},
		{"adobe rgb upper red and blue", "color(a98-rgb 0.99 0.05 0.99)", color.RGBA{R: 255, G: 5, B: 255, A: 255}},
		{"prophoto negative red", "color(prophoto-rgb 0.1 0.9 0.8 / 25%)", color.RGBA{G: 255, B: 211, A: 64}},
		{"prophoto upper red and blue", "color(prophoto-rgb 0.99 0.05 0.99)", color.RGBA{R: 255, G: 0, B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterXYZD50D65GamutClipping verifies clipping after XYZ-to-sRGB
// conversion for both D65 input and D50 input with Bradford adaptation.
func TestParseRasterXYZD50D65GamutClipping(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"xyz d65 negative red and upper green", "color(xyz-d65 0.1 0.9 0.8 / 75%)", color.RGBA{G: 255, B: 213, A: 191}},
		{"xyz d65 upper red and negative green", "color(xyz 0.8 0.1 0.8 / 25%)", color.RGBA{R: 255, B: 240, A: 64}},
		{"xyz d50 negative red and upper green", "color(xyz-d50 0.1 0.9 0.8 / 50%)", color.RGBA{G: 255, B: 246, A: 128}},
		{"xyz d50 upper red negative green and upper blue", "color(xyz-d50 0.8 0.1 0.8)", color.RGBA{R: 255, G: 0, B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterXYZExtendedRangeAndOverflow verifies that XYZ channels may
// exceed the nominal 0..1 range and are gamut-clipped after conversion, while
// finite inputs whose matrix conversion overflows are rejected.
func TestParseRasterXYZExtendedRangeAndOverflow(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"xyz d65 extended red", "color(xyz-d65 1.5 0.5 0.5)", color.RGBA{R: 255, B: 189, A: 255}},
		{"xyz d65 extended green", "color(xyz 0.5 1.5 0.5)", color.RGBA{G: 255, B: 137, A: 255}},
		{"xyz d50 extended red", "color(xyz-d50 1.5 0.5 0.5)", color.RGBA{R: 255, B: 217, A: 255}},
		{"xyz d50 extended green", "color(xyz-d50 0.5 1.5 0.5)", color.RGBA{G: 255, B: 169, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
	for _, input := range []string{
		"color(xyz 1e308 0 0)",
		"color(xyz-d50 1e308 0 0)",
	} {
		t.Run("overflow "+input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
			}
		})
	}
}

// TestParseRasterXYZReferenceWhitepoints verifies that the D65 and D50
// reference whites both convert to neutral sRGB white after chromatic adaptation.
func TestParseRasterXYZReferenceWhitepoints(t *testing.T) {
	for _, tc := range []struct {
		name, input string
	}{
		{"xyz-d65", "color(xyz-d65 0.95047 1 1.08883)"},
		{"xyz-alias", "color(xyz 0.95047 1 1.08883)"},
		{"xyz-d50", "color(xyz-d50 0.96422 1 0.82521)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
				t.Fatalf("reference white %q = %#v, want opaque sRGB white", tc.input, got)
			}
		})
	}
}

// TestParseRasterXYZD50D65EquivalentNeutralMidpoint verifies that equivalent
// D50 and D65 tristimulus values produce the same neutral sRGB midpoint after
// chromatic adaptation.
func TestParseRasterXYZD50D65EquivalentNeutralMidpoint(t *testing.T) {
	inputs := []struct {
		name  string
		value string
	}{
		{"d65", "color(xyz-d65 0.47522796 0.5 0.54452896)"},
		{"d50", "color(xyz-d50 0.4821478382 0.5 0.41255230125)"},
	}
	want := color.RGBA{R: 188, G: 188, B: 188, A: 255}
	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.value)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.value, err)
			}
			if got != want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.value, got, want)
			}
		})
	}
}

// TestParseRasterXYZD50D65EquivalentChromaticSample verifies that a
// non-neutral sRGB color represented under either XYZ reference white converts
// back to the same RGB result after D50-to-D65 chromatic adaptation.
func TestParseRasterXYZD50D65EquivalentChromaticSample(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"d65", "color(xyz-d65 0.284830765230 0.161664809902 0.141914004627)", color.RGBA{R: 204, G: 51, B: 102, A: 255}},
		{"d50", "color(xyz-d50 0.295069360579 0.166134293550 0.106502683450)", color.RGBA{R: 204, G: 51, B: 102, A: 255}},
		{"d65-blue-heavy", "color(xyz-d65 0.270373517339 0.291979673582 0.790763192976)", color.RGBA{R: 51, G: 153, B: 230, A: 255}},
		{"d50-blue-heavy", "color(xyz-d50 0.250342287938 0.283695964003 0.596451243362)", color.RGBA{R: 51, G: 153, B: 230, A: 255}},
		{"d65-green-heavy", "color(xyz-d65 0.29938223 0.46049965 0.09318669)", color.RGBA{R: 128, G: 200, B: 40, A: 255}},
		{"d50-green-heavy", "color(xyz-d50 0.31962133 0.46337370 0.07423038)", color.RGBA{R: 128, G: 200, B: 40, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterWideGamutNeutralRamps verifies neutral-channel preservation
// and monotonic output across the supported wide-gamut RGB transfer pipelines.
// TestParseRasterSRGBLinearNeutralRampMatchesEncodedSRGB verifies that
// linear-light sRGB channels pass through the sRGB transfer curve and match
// equivalent encoded sRGB neutral samples at dark, midtone, and bright levels.
func TestParseRasterSRGBLinearNeutralRampMatchesEncodedSRGB(t *testing.T) {
	for _, tc := range []struct {
		name, linear, encoded string
		want                  uint8
	}{
		{"dark-32", "0.014443843596092545", "0.12549019607843137", 32},
		{"shadow-64", "0.05126945837404324", "0.25098039215686274", 64},
		{"midtone-128", "0.21586050011389926", "0.5019607843137255", 128},
		{"light-188", "0.5028864580325687", "0.7372549019607844", 188},
		{"bright-225", "0.7529422167760779", "0.8823529411764706", 225},
	} {
		t.Run(tc.name, func(t *testing.T) {
			linearInput := "color(srgb-linear " + tc.linear + " " + tc.linear + " " + tc.linear + ")"
			encodedInput := "color(srgb " + tc.encoded + " " + tc.encoded + " " + tc.encoded + ")"
			gotLinear, err := parseRasterColor(linearInput)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", linearInput, err)
			}
			gotEncoded, err := parseRasterColor(encodedInput)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", encodedInput, err)
			}
			want := color.RGBA{R: tc.want, G: tc.want, B: tc.want, A: 255}
			if gotLinear != want {
				t.Errorf("linear sample %q = %#v, want %#v", linearInput, gotLinear, want)
			}
			if gotEncoded != want {
				t.Errorf("encoded sample %q = %#v, want %#v", encodedInput, gotEncoded, want)
			}
		})
	}
}

// TestParseRasterSRGBLinearChromaticSamplesMatchEncodedSRGB verifies that
// independently encoded RGB channels decode to linear-light values that
// convert back to the same sRGB bytes, including asymmetric colors.
func TestParseRasterSRGBLinearChromaticSamplesMatchEncodedSRGB(t *testing.T) {
	for _, tc := range []struct {
		name    string
		encoded [3]string
		linear  [3]string
		want    color.RGBA
	}{
		{
			name:    "low-red-green-blue",
			encoded: [3]string{"0.06274509803921569", "0.25098039215686274", "0.5019607843137255"},
			linear:  [3]string{"0.005181516702338386", "0.051269458374043238", "0.21586050011389926"},
			want:    color.RGBA{R: 16, G: 64, B: 128, A: 255},
		},
		{
			name:    "bright-blue-red-green",
			encoded: [3]string{"0.9411764705882353", "0.7529411764705882", "0.25098039215686274"},
			linear:  [3]string{"0.87136711919879717", "0.52711512570581309", "0.051269458374043238"},
			want:    color.RGBA{R: 240, G: 192, B: 64, A: 255},
		},
		{
			name:    "mixed-channel-order",
			encoded: [3]string{"0.5019607843137255", "0.06274509803921569", "0.9411764705882353"},
			linear:  [3]string{"0.21586050011389926", "0.005181516702338386", "0.87136711919879717"},
			want:    color.RGBA{R: 128, G: 16, B: 240, A: 255},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			encodedInput := "color(srgb " + tc.encoded[0] + " " + tc.encoded[1] + " " + tc.encoded[2] + ")"
			linearInput := "color(srgb-linear " + tc.linear[0] + " " + tc.linear[1] + " " + tc.linear[2] + ")"
			gotEncoded, err := parseRasterColor(encodedInput)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", encodedInput, err)
			}
			gotLinear, err := parseRasterColor(linearInput)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", linearInput, err)
			}
			if gotEncoded != tc.want {
				t.Errorf("encoded sample %q = %#v, want %#v", encodedInput, gotEncoded, tc.want)
			}
			if gotLinear != tc.want {
				t.Errorf("linear sample %q = %#v, want %#v", linearInput, gotLinear, tc.want)
			}
		})
	}
}

// TestParseRasterSRGBLinearExtendedRangeClipping verifies that linear-light
// sRGB accepts finite extended-range channels, applies the transfer curve,
// and clips only at the final 8-bit output boundary.
func TestParseRasterSRGBLinearExtendedRangeClipping(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        color.RGBA
	}{
		{"negative-and-above-one", "color(srgb-linear -0.1 0.5 1.1)", color.RGBA{R: 0, G: 188, B: 255, A: 255}},
		{"percentage-negative-and-above-one", "color(srgb-linear -10% 50% 110% / 75%)", color.RGBA{R: 0, G: 188, B: 255, A: 191}},
		{"all-negative", "color(srgb-linear -0.1 -0.5 -1)", color.RGBA{A: 255}},
		{"all-above-one", "color(srgb-linear 1.01 1.5 10)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterSRGBLinearTransferCurveBoundary checks monotonic output
// immediately below, at, and above the linear-to-encoded sRGB breakpoint.
func TestParseRasterSRGBLinearTransferCurveBoundary(t *testing.T) {
	for _, tc := range []struct {
		name   string
		linear string
		want   uint8
	}{
		{"below-breakpoint", "0.0031307", 10},
		{"at-breakpoint", "0.0031308", 10},
		{"above-breakpoint", "0.0031309", 10},
		{"clear-above-breakpoint", "0.0032", 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := "color(srgb-linear " + tc.linear + " " + tc.linear + " " + tc.linear + ")"
			got, err := parseRasterColor(input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", input, err)
			}
			want := color.RGBA{R: tc.want, G: tc.want, B: tc.want, A: 255}
			if got != want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", input, got, want)
			}
		})
	}
}

// TestParseRasterSRGBLinearByteRoundingBoundaries verifies that linear sRGB
// transfer conversion preserves round-to-nearest behavior around 8-bit
// half-step boundaries rather than truncating or rounding in linear space.
func TestParseRasterSRGBLinearByteRoundingBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name   string
		linear string
		want   uint8
	}{
		{"below-64-half-step", "0.0504844832", 63},
		{"above-64-half-step", "0.0504844852", 64},
		{"below-128-half-step", "0.2140411395", 127},
		{"above-128-half-step", "0.2140411415", 128},
		{"below-192-half-step", "0.5240501378", 191},
		{"above-192-half-step", "0.5240501398", 192},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := "color(srgb-linear " + tc.linear + " " + tc.linear + " " + tc.linear + ")"
			got, err := parseRasterColor(input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", input, err)
			}
			want := color.RGBA{R: tc.want, G: tc.want, B: tc.want, A: 255}
			if got != want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", input, got, want)
			}
		})
	}
}

func TestParseRasterWideGamutNeutralRamps(t *testing.T) {
	spaces := []string{"display-p3", "a98-rgb", "prophoto-rgb", "rec2020"}
	values := []string{"0.05", "0.1", "0.25", "0.5", "0.75", "0.95"}
	for _, space := range spaces {
		t.Run(space, func(t *testing.T) {
			var previous uint8
			for i, value := range values {
				input := "color(" + space + " " + value + " " + value + " " + value + ")"
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				if got.R != got.G || got.G != got.B || got.A != 255 {
					t.Fatalf("neutral input %q produced non-neutral output %#v", input, got)
				}
				if i > 0 && got.R <= previous {
					t.Fatalf("neutral ramp is not strictly increasing for %s: previous=%d current=%d at %s", space, previous, got.R, value)
				}
				previous = got.R
			}
		})
	}
}

// TestParseRasterColorFunctionPercentEquivalent verifies that percentage
// channels and normalized numeric channels represent the same color() value
// in every supported color space, including XYZ D50/D65 and alpha.
func TestParseRasterColorFunctionPercentEquivalent(t *testing.T) {
	for _, space := range []string{
		"srgb", "srgb-linear", "display-p3", "a98-rgb",
		"prophoto-rgb", "rec2020", "xyz", "xyz-d65", "xyz-d50",
	} {
		t.Run(space, func(t *testing.T) {
			numeric := "color(" + space + " 0.25 0.3 0.2 / 0.5)"
			percent := "color(" + space + " 25% 30% 20% / 50%)"
			gotNumeric, err := parseRasterColor(numeric)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", numeric, err)
			}
			gotPercent, err := parseRasterColor(percent)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", percent, err)
			}
			if gotPercent != gotNumeric {
				t.Fatalf("percentage form %q = %#v, numeric form %q = %#v", percent, gotPercent, numeric, gotNumeric)
			}
		})
	}
}

// TestParseRasterColorFunctionPercentExtendedRangeEquivalent verifies that
// percentage channels preserve the same extended-range values as normalized
// numeric channels before the final sRGB gamut clipping step. Alpha is checked
// below zero and above one as well, where both syntaxes must clamp identically.
func TestParseRasterColorFunctionPercentExtendedRangeEquivalent(t *testing.T) {
	for _, space := range []string{
		"srgb", "srgb-linear", "display-p3", "a98-rgb",
		"prophoto-rgb", "rec2020", "xyz", "xyz-d65", "xyz-d50",
	} {
		t.Run(space, func(t *testing.T) {
			for _, tc := range []struct {
				name, numeric, percent string
			}{
				{
					name:    "negative and above-one channels",
					numeric: "color(" + space + " -0.1 0.5 1.2 / 1.2)",
					percent: "color(" + space + " -10% 50% 120% / 120%)",
				},
				{
					name:    "negative alpha",
					numeric: "color(" + space + " 0.2 0.4 0.6 / -0.25)",
					percent: "color(" + space + " 20% 40% 60% / -25%)",
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					gotNumeric, err := parseRasterColor(tc.numeric)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", tc.numeric, err)
					}
					gotPercent, err := parseRasterColor(tc.percent)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", tc.percent, err)
					}
					if gotPercent != gotNumeric {
						t.Fatalf("percentage form %q = %#v, numeric form %q = %#v",
							tc.percent, gotPercent, tc.numeric, gotNumeric)
					}
				})
			}
		})
	}
}

// TestParseRasterColorFunctionPercentTransferBoundaries verifies percentage
// normalization immediately around transfer-curve breakpoints. The test uses
// both sides of each supported RGB encoding's important low-end transition,
// ensuring percentage syntax follows the same conversion path as numeric
// syntax rather than introducing a separate rounding or scaling behavior.
func TestParseRasterColorFunctionPercentTransferBoundaries(t *testing.T) {
	for _, tc := range []struct {
		space  string
		values []struct{ numeric, percent string }
	}{
		{"srgb", []struct{ numeric, percent string }{{"0.0031307", "0.31307%"}, {"0.0031308", "0.31308%"}, {"0.0031309", "0.31309%"}, {"0.040449", "4.0449%"}, {"0.04045", "4.045%"}, {"0.040451", "4.0451%"}}},
		{"srgb-linear", []struct{ numeric, percent string }{{"0.0031307", "0.31307%"}, {"0.0031308", "0.31308%"}, {"0.0031309", "0.31309%"}, {"0.040449", "4.0449%"}, {"0.04045", "4.045%"}, {"0.040451", "4.0451%"}}},
		{"display-p3", []struct{ numeric, percent string }{{"0.0031307", "0.31307%"}, {"0.0031308", "0.31308%"}, {"0.0031309", "0.31309%"}, {"0.040449", "4.0449%"}, {"0.04045", "4.045%"}, {"0.040451", "4.0451%"}}},
		{"a98-rgb", []struct{ numeric, percent string }{{"0.0001", "0.01%"}, {"0.001", "0.1%"}, {"0.01", "1%"}, {"0.1", "10%"}, {"0.5", "50%"}, {"0.9", "90%"}}},
		{"prophoto-rgb", []struct{ numeric, percent string }{{"0.0312499", "3.12499%"}, {"0.03125", "3.125%"}, {"0.0312501", "3.12501%"}, {"0.1", "10%"}, {"0.5", "50%"}, {"0.9", "90%"}}},
		{"rec2020", []struct{ numeric, percent string }{{"0.0812427", "8.12427%"}, {"0.0812428", "8.12428%"}, {"0.0812429", "8.12429%"}, {"0.1", "10%"}, {"0.5", "50%"}, {"0.9", "90%"}}},
	} {
		t.Run(tc.space, func(t *testing.T) {
			for _, value := range tc.values {
				numericInput := "color(" + tc.space + " " + value.numeric + " " + value.numeric + " " + value.numeric + ")"
				percentInput := "color(" + tc.space + " " + value.percent + " " + value.percent + " " + value.percent + ")"
				gotNumeric, err := parseRasterColor(numericInput)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", numericInput, err)
				}
				gotPercent, err := parseRasterColor(percentInput)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", percentInput, err)
				}
				if gotPercent != gotNumeric {
					t.Errorf("percentage form %q = %#v, numeric form %q = %#v", percentInput, gotPercent, numericInput, gotNumeric)
				}
				if gotNumeric.R != gotNumeric.G || gotNumeric.G != gotNumeric.B {
					t.Errorf("neutral boundary input %q produced non-neutral output %#v", numericInput, gotNumeric)
				}
			}
		})
	}
}

// TestParseRasterColorFunctionNegativeTransferExtension verifies that negative
// encoded components use each RGB space's extended-range transfer behavior
// before conversion to sRGB and final output-gamut clipping.
func TestParseRasterColorFunctionNegativeTransferExtension(t *testing.T) {
	for _, tc := range []struct {
		space string
		input string
		want  color.RGBA
	}{
		{"display-p3", "color(display-p3 -0.1 0.5 0.2 / 75%)", color.RGBA{G: 130, B: 38, A: 191}},
		{"a98-rgb", "color(a98-rgb -0.1 0.5 0.2 / 75%)", color.RGBA{G: 129, B: 41, A: 191}},
		{"prophoto-rgb", "color(prophoto-rgb -0.1 0.5 0.2 / 75%)", color.RGBA{G: 161, B: 39, A: 191}},
		{"rec2020", "color(rec2020 -0.1 0.5 0.2 / 75%)", color.RGBA{G: 148, B: 54, A: 191}},
	} {
		t.Run(tc.space, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterColorFunctionAlphaRoundingAndClamping verifies modern
// color() alpha conversion at byte-rounding boundaries and outside [0,1].
// Both normalized and percentage forms must produce identical 8-bit alpha.
func TestParseRasterColorFunctionAlphaRoundingAndClamping(t *testing.T) {
	spaces := []string{
		"srgb", "srgb-linear", "display-p3", "a98-rgb", "prophoto-rgb",
		"rec2020", "xyz", "xyz-d65", "xyz-d50",
	}
	values := []struct {
		name, numeric, percent string
		want                   uint8
	}{
		{"zero", "0", "0%", 0},
		{"quarter", "0.25", "25%", 64},
		{"below-64-half-step", "0.24901960784313715", "24.901960784313715%", 63},
		{"above-64-half-step", "0.24901960784313735", "24.901960784313735%", 64},
		{"below-128-half-step", "0.4999999999999999", "49.99999999999999%", 127},
		{"above-128-half-step", "0.5000000000000001", "50.00000000000001%", 128},
		{"below-192-half-step", "0.75098039215686265", "75.09803921568624%", 191},
		{"above-192-half-step", "0.75098039215686285", "75.09803921568628%", 192},
		{"half", "0.5", "50%", 128},
		{"three-quarters", "0.75", "75%", 191},
		{"one", "1", "100%", 255},
		{"negative-clamped", "-0.25", "-25%", 0},
		{"above-one-clamped", "1.25", "125%", 255},
	}
	for _, space := range spaces {
		t.Run(space, func(t *testing.T) {
			for _, value := range values {
				t.Run(value.name, func(t *testing.T) {
					numeric := "color(" + space + " 0.2 0.3 0.4 / " + value.numeric + ")"
					percent := "color(" + space + " 20% 30% 40% / " + value.percent + ")"
					gotNumeric, err := parseRasterColor(numeric)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", numeric, err)
					}
					gotPercent, err := parseRasterColor(percent)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", percent, err)
					}
					if gotNumeric.A != value.want || gotPercent.A != value.want {
						t.Fatalf("alpha numeric=%d percent=%d, want %d", gotNumeric.A, gotPercent.A, value.want)
					}
				})
			}
		})
	}
}

// TestParseRasterColorFunctionRejectsInvalidAlphaTokens verifies that modern
// color() alpha accepts finite numeric and percentage values only, rejecting
// malformed separators and non-finite tokens in every supported color space.
func TestParseRasterColorFunctionRejectsInvalidAlphaTokens(t *testing.T) {
	spaces := []string{
		"srgb", "srgb-linear", "display-p3", "a98-rgb", "prophoto-rgb",
		"rec2020", "xyz", "xyz-d65", "xyz-d50",
	}
	invalidAlpha := []string{"", "NaN", "+Inf", "-Inf", "1e309", "50%%", "auto", "0 1", "0 / 1"}
	for _, space := range spaces {
		t.Run(space, func(t *testing.T) {
			for _, alpha := range invalidAlpha {
				input := "color(" + space + " 0.2 0.3 0.4 / " + alpha + ")"
				t.Run(alpha, func(t *testing.T) {
					if _, err := parseRasterColor(input); err == nil {
						t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
					}
				})
			}
		})
	}
	for _, input := range []string{
		"color(srgb 0.2 0.3 0.4 / 0.5 / 0.6)",
		"color(srgb 0.2 0.3 0.4 /)",
		"color(srgb 0.2 0.3 0.4 / 0.5 extra)",
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseRasterColor(input); err == nil {
				t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
			}
		})
	}
}

// TestParseRasterColorFunctionCSSNumberSyntax verifies valid CSS decimal
// number forms (explicit signs, leading-dot decimals, and exponents) across
// all supported color spaces, including percentage normalization.
func TestParseRasterColorFunctionCSSNumberSyntax(t *testing.T) {
	for _, space := range []string{
		"srgb", "srgb-linear", "display-p3", "a98-rgb", "prophoto-rgb",
		"rec2020", "xyz", "xyz-d65", "xyz-d50",
	} {
		t.Run(space, func(t *testing.T) {
			numeric := "color(" + space + " +.25 3e-1 .2 / +5e-1)"
			percent := "color(" + space + " 25% 30% 20% / 50%)"
			gotNumeric, err := parseRasterColor(numeric)
			if err != nil {
				t.Fatalf("valid CSS number syntax rejected for %q: %v", numeric, err)
			}
			gotPercent, err := parseRasterColor(percent)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", percent, err)
			}
			if gotNumeric != gotPercent {
				t.Fatalf("CSS decimal syntax %q = %#v, percentage reference %q = %#v", numeric, gotNumeric, percent, gotPercent)
			}
		})
	}
}

// TestParseRasterColorFunctionRejectsInvalidChannelTokens verifies that each
// color() channel uses CSS decimal-number or percentage syntax, rejecting
// malformed, non-finite, and non-decimal tokens across supported color spaces.
func TestParseRasterColorFunctionRejectsInvalidChannelTokens(t *testing.T) {
	spaces := []string{
		"srgb", "srgb-linear", "display-p3", "a98-rgb", "prophoto-rgb",
		"rec2020", "xyz", "xyz-d65", "xyz-d50",
	}
	invalid := []string{"", "NaN", "Inf", "-Inf", "1e309", "50%%", "auto", "none%", "1px", "0x1p0", "1_0", ".", "+", "-", "1e", "1e+", "1.", "e1", "--1", "1..0"}
	for _, space := range spaces {
		t.Run(space, func(t *testing.T) {
			for channel := 0; channel < 3; channel++ {
				for _, token := range invalid {
					fields := []string{"0.2", "0.3", "0.4"}
					fields[channel] = token
					input := "color(" + space + " " + strings.Join(fields, " ") + ")"
					t.Run(fmt.Sprintf("channel_%d/%q", channel+1, token), func(t *testing.T) {
						if _, err := parseRasterColor(input); err == nil {
							t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", input)
						}
					})
				}
			}
		})
	}
}

// TestParseRasterXYZD50D65PercentageChromaticSample verifies that XYZ channel
// percentages normalize consistently for D50 and D65 inputs, while alpha
// percentages retain the expected 8-bit conversion.
// TestParseRasterColorFunctionRejectsInvalidChannelArityAndSeparators verifies
// that color() requires exactly three whitespace-separated channels and a
// supported color-space identifier, with no legacy comma syntax.
func TestParseRasterColorFunctionRejectsInvalidChannelArityAndSeparators(t *testing.T) {
	spaces := []string{
		"srgb", "srgb-linear", "display-p3", "a98-rgb", "prophoto-rgb",
		"rec2020", "xyz", "xyz-d65", "xyz-d50",
	}
	for _, space := range spaces {
		t.Run(space, func(t *testing.T) {
			for _, tc := range []struct {
				name, input string
			}{
				{"zero-channels", "color(" + space + ")"},
				{"one-channel", "color(" + space + " 0.2)"},
				{"two-channels", "color(" + space + " 0.2 0.3)"},
				{"four-channels", "color(" + space + " 0.2 0.3 0.4 0.5)"},
				{"comma-separated", "color(" + space + ", 0.2, 0.3, 0.4)"},
				{"comma-between-channels", "color(" + space + " 0.2, 0.3 0.4)"},
				{"missing-close-paren", "color(" + space + " 0.2 0.3 0.4"},
				{"extra-close-paren", "color(" + space + " 0.2 0.3 0.4))"},
				{"unknown-space", "color(" + space + "-unknown 0.2 0.3 0.4)"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					if _, err := parseRasterColor(tc.input); err == nil {
						t.Fatalf("parseRasterColor(%q) unexpectedly succeeded", tc.input)
					}
				})
			}
		})
	}
}

func TestParseRasterXYZD50D65PercentageChromaticSample(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"d65-percentages", "color(xyz-d65 28.4830765230% 16.1664809902% 14.1914004627% / 50%)", color.RGBA{R: 204, G: 51, B: 102, A: 128}},
		{"xyz-alias-percentages", "color(xyz 28.4830765230% 16.1664809902% 14.1914004627% / 50%)", color.RGBA{R: 204, G: 51, B: 102, A: 128}},
		{"d50-percentages", "color(xyz-d50 29.5069360579% 16.6134293550% 10.6502683450% / 50%)", color.RGBA{R: 204, G: 51, B: 102, A: 128}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterXYZMissingComponents verifies CSS none components resolve
// to zero independently in the D65, xyz-alias, and D50 conversion paths.
func TestParseRasterXYZMissingComponents(t *testing.T) {
	for _, space := range []string{"xyz-d65", "xyz", "xyz-d50"} {
		t.Run(space, func(t *testing.T) {
			for channel := 0; channel < 3; channel++ {
				fields := []string{"0.2", "0.3", "0.4"}
				fields[channel] = "none"
				missing := "color(" + space + " " + strings.Join(fields, " ") + ")"
				fields[channel] = "0"
				explicitZero := "color(" + space + " " + strings.Join(fields, " ") + ")"
				gotMissing, err := parseRasterColor(missing)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", missing, err)
				}
				gotZero, err := parseRasterColor(explicitZero)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", explicitZero, err)
				}
				if gotMissing != gotZero {
					t.Errorf("none channel %q = %#v, explicit zero %q = %#v", missing, gotMissing, explicitZero, gotZero)
				}
			}
		})
	}
	for _, space := range []string{"xyz-d65", "xyz", "xyz-d50"} {
		withNone := "color(" + space + " 0.2 0.3 0.4 / none)"
		withZero := "color(" + space + " 0.2 0.3 0.4 / 0)"
		gotNone, err := parseRasterColor(withNone)
		if err != nil {
			t.Fatalf("parseRasterColor(%q): %v", withNone, err)
		}
		gotZero, err := parseRasterColor(withZero)
		if err != nil {
			t.Fatalf("parseRasterColor(%q): %v", withZero, err)
		}
		if gotNone != gotZero {
			t.Errorf("none alpha %q = %#v, explicit zero alpha %q = %#v", withNone, gotNone, withZero, gotZero)
		}
	}
	// Percentage channels must resolve a missing component to the same zero
	// used by an explicit 0%, independently of the selected XYZ white point.
	for _, space := range []string{"xyz-d65", "xyz", "xyz-d50"} {
		t.Run(space+"-percentage-none", func(t *testing.T) {
			for channel := 0; channel < 3; channel++ {
				fields := []string{"20%", "30%", "40%"}
				fields[channel] = "none"
				missing := "color(" + space + " " + strings.Join(fields, " ") + ")"
				fields[channel] = "0%"
				explicitZero := "color(" + space + " " + strings.Join(fields, " ") + ")"
				gotMissing, err := parseRasterColor(missing)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", missing, err)
				}
				gotZero, err := parseRasterColor(explicitZero)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", explicitZero, err)
				}
				if gotMissing != gotZero {
					t.Errorf("none percentage channel %q = %#v, explicit 0%% %q = %#v", missing, gotMissing, explicitZero, gotZero)
				}
			}
		})
	}
}

// TestParseRasterXYZNeutralGrayscaleRamp checks the neutral axis across
// multiple encoded sRGB levels and all supported XYZ reference-white forms.
func TestParseRasterXYZNeutralGrayscaleRamp(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        uint8
	}{
		{"d65-32", "color(xyz-d65 0.013728440023 0.014443843596 0.015726890223)", 32},
		{"alias-32", "color(xyz 0.013728440023 0.014443843596 0.015726890223)", 32},
		{"d50-32", "color(xyz-d50 0.013927042872 0.014443843596 0.011919204174)", 32},
		{"d65-64", "color(xyz-d65 0.048730082101 0.051269458374 0.055823724361)", 64},
		{"alias-64", "color(xyz 0.048730082101 0.051269458374 0.055823724361)", 64},
		{"d50-64", "color(xyz-d50 0.049435037153 0.051269458374 0.042308069745)", 64},
		{"d65-128", "color(xyz-d65 0.205168929543 0.215860500114 0.235035388339)", 128},
		{"alias-128", "color(xyz 0.205168929543 0.215860500114 0.235035388339)", 128},
		{"d50-128", "color(xyz-d50 0.208137011420 0.215860500114 0.178130243299)", 128},
		{"d65-188", "color(xyz-d65 0.477978491766 0.502886458033 0.547557862100)", 188},
		{"alias-188", "color(xyz 0.477978491766 0.502886458033 0.547557862100)", 188},
		{"d50-188", "color(xyz-d50 0.484893180564 0.502886458033 0.414986934033)", 188},
		{"d65-225", "color(xyz-d65 0.715648988779 0.752942216776 0.819826073892)", 225},
		{"alias-225", "color(xyz 0.715648988779 0.752942216776 0.819826073892)", 225},
		{"d50-225", "color(xyz-d50 0.726001944260 0.752942216776 0.621335446706)", 225},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			want := color.RGBA{R: tc.want, G: tc.want, B: tc.want, A: 255}
			if got != want {
				t.Errorf("parseRasterColor(%q) = %#v, want neutral gray %#v", tc.input, got, want)
			}
		})
	}
}

// TestParseRasterColorFunctionMissingComponentsAcrossSpaces verifies that
// missing color() channels and alpha resolve to zero in every supported space.

// TestParseRasterColorFunctionCaseInsensitiveAcrossSpaces verifies that CSS
// color() function and predefined color-space identifiers are ASCII
// case-insensitive, while flexible CSS whitespace does not change the result.
func TestParseRasterColorFunctionCaseInsensitiveAcrossSpaces(t *testing.T) {
	for _, space := range []string{
		"srgb", "srgb-linear", "display-p3", "a98-rgb", "prophoto-rgb",
		"rec2020", "xyz", "xyz-d65", "xyz-d50",
	} {
		t.Run(space, func(t *testing.T) {
			canonical := "color(" + space + " 0.25 0.5 0.75 / 0.5)"
			mixedCase := " CoLoR(\t" + strings.ToUpper(space) + "  0.25\t0.5  0.75 / 50% ) "
			gotCanonical, err := parseRasterColor(canonical)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", canonical, err)
			}
			gotMixedCase, err := parseRasterColor(mixedCase)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", mixedCase, err)
			}
			if gotMixedCase != gotCanonical {
				t.Fatalf("case/whitespace variant %q = %#v, canonical %q = %#v", mixedCase, gotMixedCase, canonical, gotCanonical)
			}
		})
	}
}

// TestParseRasterAlphaByteRoundingAcrossColorFunctions verifies that legacy
// and modern CSS color functions share consistent 8-bit alpha rounding.
func TestParseRasterAlphaByteRoundingAcrossColorFunctions(t *testing.T) {
	functions := []struct {
		name, prefix, suffix string
	}{
		{"rgb", "rgb(128 128 128 / ", ")"},
		{"hsl", "hsl(0 0% 50% / ", ")"},
		{"hwb", "hwb(0 25% 25% / ", ")"},
		{"lab", "lab(50 0 0 / ", ")"},
		{"lch", "lch(50 0 0 / ", ")"},
		{"oklab", "oklab(0.5 0 0 / ", ")"},
		{"oklch", "oklch(0.5 0 0 / ", ")"},
	}
	values := []struct {
		name, numeric, percent string
		want                   uint8
	}{
		{"below-64", "0.24901960784313715", "24.901960784313715%", 63},
		{"above-64", "0.24901960784313735", "24.901960784313735%", 64},
		{"below-128", "0.4999999999999999", "49.99999999999999%", 127},
		{"above-128", "0.5000000000000001", "50.00000000000001%", 128},
		{"below-192", "0.75098039215686265", "75.09803921568624%", 191},
		{"above-192", "0.75098039215686285", "75.09803921568628%", 192},
	}
	for _, fn := range functions {
		t.Run(fn.name, func(t *testing.T) {
			for _, value := range values {
				t.Run(value.name, func(t *testing.T) {
					numeric := fn.prefix + value.numeric + fn.suffix
					percent := fn.prefix + value.percent + fn.suffix
					gotNumeric, err := parseRasterColor(numeric)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", numeric, err)
					}
					gotPercent, err := parseRasterColor(percent)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", percent, err)
					}
					if gotNumeric.A != value.want || gotPercent.A != value.want {
						t.Fatalf("alpha numeric=%d percent=%d, want %d", gotNumeric.A, gotPercent.A, value.want)
					}
				})
			}
		})
	}
}

// TestParseRasterLabLCHD50NeutralRamp verifies that the Lab/LCH D50 reference
// white and Bradford adaptation preserve neutral grayscale across lightness.
func TestParseRasterLabLCHD50NeutralRamp(t *testing.T) {
	for _, tc := range []struct {
		name     string
		lab, lch string
		want     uint8
	}{
		{"black", "lab(0 0 0)", "lch(0 0 0)", 0},
		{"quarter", "lab(25 0 0)", "lch(25 0 137deg)", 59},
		{"midpoint", "lab(50 0 0)", "lch(50 0 271deg)", 119},
		{"three-quarter", "lab(75 0 0)", "lch(75 0 42deg)", 185},
		{"reference-white", "lab(100 0 0)", "lch(100 0 319deg)", 255},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := color.RGBA{R: tc.want, G: tc.want, B: tc.want, A: 255}
			for _, input := range []string{tc.lab, tc.lch} {
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				if got != want {
					t.Errorf("parseRasterColor(%q) = %#v, want %#v", input, got, want)
				}
			}
		})
	}
}

// TestParseRasterOKLabOKLCHNeutralRamp verifies neutral output and monotonic
// encoded-sRGB lightness for OKLab and zero-chroma OKLCH.
func TestParseRasterOKLabOKLCHNeutralRamp(t *testing.T) {
	type sample struct {
		name  string
		oklab string
		oklch string
		want  uint8
	}
	cases := []sample{
		{name: "black", oklab: "oklab(0 0 0)", oklch: "oklch(0 0 0deg)", want: 0},
		{name: "dark", oklab: "oklab(10% 0 0)", oklch: "oklch(10% 0 137deg)", want: 3},
		{name: "quarter", oklab: "oklab(25% 0 0)", oklch: "oklch(25% 0 271deg)", want: 34},
		{name: "midpoint", oklab: "oklab(50% 0 0)", oklch: "oklch(50% 0 42deg)", want: 99},
		{name: "three-quarter", oklab: "oklab(75% 0 0)", oklch: "oklch(75% 0 319deg)", want: 174},
		{name: "bright", oklab: "oklab(90% 0 0)", oklch: "oklch(90% 0 0.75turn)", want: 222},
		{name: "white", oklab: "oklab(100% 0 0)", oklch: "oklch(100% 0 0.5turn)", want: 255},
	}
	var previous uint8
	for index, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expected := color.RGBA{R: tc.want, G: tc.want, B: tc.want, A: 255}
			for _, input := range []string{tc.oklab, tc.oklch} {
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				if got != expected {
					t.Errorf("parseRasterColor(%q) = %#v, want %#v", input, got, expected)
				}
			}
		})
		if index > 0 && tc.want <= previous {
			t.Fatalf("test ramp is not strictly increasing at %s: %d <= %d", tc.name, tc.want, previous)
		}
		previous = tc.want
	}
}

// TestParseRasterLabAndOKLabEquivalentColorSamples verifies equivalent
// in-gamut colors expressed in Lab, LCH, OKLab, and OKLCH.
func TestParseRasterLabAndOKLabEquivalentColorSamples(t *testing.T) {
	type sample struct {
		name   string
		want   color.RGBA
		inputs []string
	}
	cases := []sample{
		{
			name: "rose",
			want: color.RGBA{R: 204, G: 51, B: 102, A: 255},
			inputs: []string{
				"lab(47.770008872 62.070402944 8.871869014)",
				"lch(47.770008872 62.701235884 8.134325593deg)",
				"oklab(0.569532899 0.190016634 0.019779860)",
				"oklch(0.569532899 0.191043357 5.942824195deg)",
			},
		},
		{
			name: "sky-blue",
			want: color.RGBA{R: 51, G: 153, B: 230, A: 255},
			inputs: []string{
				"lab(60.220778636 -9.574210788 -48.078702494)",
				"lch(60.220778636 49.022720709 258.737663203deg)",
				"oklab(0.661060882 -0.059990660 -0.133832747)",
				"oklch(0.661060882 0.146663163 245.855645346deg)",
			},
		},
		{
			name: "leaf-green",
			want: color.RGBA{R: 128, G: 200, B: 40, A: 255},
			inputs: []string{
				"lab(73.763756056 -40.892543445 65.145760665)",
				"lch(73.763756056 76.916644766 122.116838852deg)",
				"oklab(0.756839501 -0.130235714 0.145926560)",
				"oklch(0.756839501 0.195591160 131.748094101deg)",
			},
		},
		{
			name: "blue-gray",
			want: color.RGBA{R: 64, G: 128, B: 192, A: 255},
			inputs: []string{
				"lab(51.622344185 -5.241026588 -40.270999605)",
				"lch(51.622344185 40.610611531 262.584977883deg)",
				"oklab(0.587208597 -0.039537251 -0.111860560)",
				"oklch(0.587208597 0.118642232 250.533983396deg)",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, input := range tc.inputs {
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				actual := []uint8{got.R, got.G, got.B}
				expected := []uint8{tc.want.R, tc.want.G, tc.want.B}
				for channel := range actual {
					delta := int(actual[channel]) - int(expected[channel])
					if delta < -1 || delta > 1 {
						t.Errorf("%s channel = %d, want %d (±1); full color %#v", []string{"red", "green", "blue"}[channel], actual[channel], expected[channel], got)
					}
				}
				if got.A != 255 {
					t.Errorf("alpha = %d, want 255", got.A)
				}
			}
		})
	}
}

// TestParseRasterLabOKLabGamutClipping verifies that out-of-sRGB-gamut
// perceptual colors clip each encoded output channel at the final boundary.
func TestParseRasterLabOKLabGamutClipping(t *testing.T) {
	type sample struct {
		name   string
		inputs []string
		want   color.RGBA
	}
	cases := []sample{
		{name: "positive-a", inputs: []string{"lab(60 150 0)", "lch(60 150 0deg)"}, want: color.RGBA{R: 255, B: 154, A: 255}},
		{name: "negative-a", inputs: []string{"lab(60 -150 0)", "lch(60 150 180deg)"}, want: color.RGBA{G: 188, B: 141, A: 255}},
		{name: "positive-b", inputs: []string{"lab(60 0 150)", "lch(60 150 90deg)"}, want: color.RGBA{R: 171, G: 143, A: 255}},
		{name: "negative-b", inputs: []string{"lab(60 0 -150)", "lch(60 150 270deg)"}, want: color.RGBA{G: 160, B: 255, A: 255}},
		{name: "ok-positive-a", inputs: []string{"oklab(0.6 0.5 0)", "oklch(0.6 0.5 0deg)"}, want: color.RGBA{R: 255, B: 116, A: 255}},
		{name: "ok-negative-a", inputs: []string{"oklab(0.6 -0.5 0)", "oklch(0.6 0.5 180deg)"}, want: color.RGBA{G: 196, B: 140, A: 255}},
		{name: "ok-positive-b", inputs: []string{"oklab(0.6 0 0.5)", "oklch(0.6 0.5 90deg)"}, want: color.RGBA{R: 236, G: 47, A: 255}},
		{name: "ok-negative-b", inputs: []string{"oklab(0.6 0 -0.5)", "oklch(0.6 0.5 270deg)"}, want: color.RGBA{R: 88, B: 255, A: 255}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, input := range tc.inputs {
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				if got != tc.want {
					t.Errorf("parseRasterColor(%q) = %#v, want %#v", input, got, tc.want)
				}
			}
		})
	}
}

// TestParseRasterLabOKLCHNegativeChromaAndLightnessClamping checks the
// parser's documented rasterization policy for negative chroma and lightness.
func TestParseRasterLabOKLCHNegativeChromaAndLightnessClamping(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{name: "lab-negative-lightness", input: "lab(-20 0 0)", want: color.RGBA{A: 255}},
		{name: "lab-above-white-lightness", input: "lab(120 0 0)", want: color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{name: "lch-negative-chroma", input: "lch(50 -20 45deg)", want: color.RGBA{R: 119, G: 119, B: 119, A: 255}},
		{name: "oklab-negative-lightness", input: "oklab(-0.2 0 0)", want: color.RGBA{A: 255}},
		{name: "oklab-above-white-lightness", input: "oklab(1.2 0 0)", want: color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{name: "oklch-negative-chroma", input: "oklch(0.5 -0.2 45deg)", want: color.RGBA{R: 99, G: 99, B: 99, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterPerceptualGamutBoundaryContinuity verifies that tiny
// component changes and hue wraparound do not cause visible channel jumps.
func TestParseRasterPerceptualGamutBoundaryContinuity(t *testing.T) {
	type sample struct {
		name   string
		inputs []string
	}
	cases := []sample{
		{
			name: "lab-a-axis",
			inputs: []string{
				"lab(60 149.9999 0)",
				"lab(60 150 0)",
				"lab(60 150.0001 0)",
				"lch(60 150 0deg)",
			},
		},
		{
			name: "lab-hue-wrap",
			inputs: []string{
				"lch(60 150 359.9999deg)",
				"lch(60 150 0deg)",
				"lch(60 150 0.0001deg)",
			},
		},
		{
			name: "oklab-a-axis",
			inputs: []string{
				"oklab(0.6 0.4999999 0)",
				"oklab(0.6 0.5 0)",
				"oklab(0.6 0.5000001 0)",
				"oklch(0.6 0.5 0deg)",
			},
		},
		{
			name: "oklab-hue-wrap",
			inputs: []string{
				"oklch(0.6 0.5 359.99999deg)",
				"oklch(0.6 0.5 0deg)",
				"oklch(0.6 0.5 0.00001deg)",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			colors := make([]color.RGBA, 0, len(tc.inputs))
			for _, input := range tc.inputs {
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				colors = append(colors, got)
			}
			for i := 1; i < len(colors); i++ {
				previous := []uint8{colors[i-1].R, colors[i-1].G, colors[i-1].B}
				current := []uint8{colors[i].R, colors[i].G, colors[i].B}
				for channel := range previous {
					delta := int(current[channel]) - int(previous[channel])
					if delta < -1 || delta > 1 {
						t.Errorf("adjacent samples %q and %q jump by %d in channel %d: %#v -> %#v",
							tc.inputs[i-1], tc.inputs[i], delta, channel, colors[i-1], colors[i])
					}
				}
				if colors[i].A != colors[0].A {
					t.Errorf("alpha changed between adjacent samples: %d -> %d", colors[0].A, colors[i].A)
				}
			}
		})
	}
}

// TestParseRasterHueLargeFiniteUnits verifies that hue normalization reduces
// large finite values before unit conversion, avoiding intermediate overflow.
func TestParseRasterHueLargeFiniteUnits(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  float64
	}{
		{name: "large-degrees", input: "1e20deg", want: 280},
		{name: "negative-large-degrees", input: "-1e20deg", want: 80},
		{name: "large-gradians", input: "1e308grad", want: math.Mod(1e308, 400) * 0.9},
		{name: "large-turns", input: "1e308turn", want: 0},
		{name: "large-radians", input: "1e308rad", want: math.Mod(1e308, 2*math.Pi) * (180 / math.Pi)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterHue(tc.input)
			if err != nil {
				t.Fatalf("parseRasterHue(%q): %v", tc.input, err)
			}
			if math.IsNaN(got) || math.IsInf(got, 0) || got < 0 || got >= 360 {
				t.Fatalf("parseRasterHue(%q) = %v, want finite hue in [0, 360)", tc.input, got)
			}
			if math.Abs(got-tc.want) > 1e-10 {
				t.Fatalf("parseRasterHue(%q) = %.15g, want %.15g", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterPerceptualColorsAcceptLargeFiniteHueUnits ensures the Lab/LCH
// and OKLab/OKLCH conversion paths share the overflow-safe hue normalization.
func TestParseRasterPerceptualColorsAcceptLargeFiniteHueUnits(t *testing.T) {
	for _, tc := range []struct {
		name    string
		lch     string
		oklch   string
		wantHue string
	}{
		{name: "degrees", lch: "lch(60 20 1e20deg)", oklch: "oklch(0.6 0.08 1e20deg)", wantHue: "280deg"},
		{name: "gradians", lch: "lch(60 20 1e308grad)", oklch: "oklch(0.6 0.08 1e308grad)", wantHue: "302.4deg"},
		{name: "turns", lch: "lch(60 20 1e308turn)", oklch: "oklch(0.6 0.08 1e308turn)", wantHue: "0deg"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, pair := range [][2]string{{tc.lch, "lch(60 20 " + tc.wantHue + ")"}, {tc.oklch, "oklch(0.6 0.08 " + tc.wantHue + ")"}} {
				got, err := parseRasterColor(pair[0])
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", pair[0], err)
				}
				want, err := parseRasterColor(pair[1])
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", pair[1], err)
				}
				if got != want {
					t.Errorf("parseRasterColor(%q) = %#v, want equivalent %q = %#v", pair[0], got, pair[1], want)
				}
			}
		})
	}
}

// TestParseRasterRGBColorSpacesPreserveNeutralAxis verifies that equal encoded
// channels in each supported RGB color space remain neutral after conversion
// to the raster backend's sRGB output.
func TestParseRasterRGBColorSpacesPreserveNeutralAxis(t *testing.T) {
	spaces := []string{"srgb", "srgb-linear", "display-p3", "a98-rgb", "prophoto-rgb", "rec2020"}
	for _, space := range spaces {
		t.Run(space, func(t *testing.T) {
			for _, level := range []string{"0", "0.01", "0.18", "0.5", "0.9", "1"} {
				t.Run(level, func(t *testing.T) {
					got, err := parseRasterColor("color(" + space + " " + level + " " + level + " " + level + ")")
					if err != nil {
						t.Fatalf("parseRasterColor: %v", err)
					}
					max, min := got.R, got.R
					for _, channel := range []uint8{got.G, got.B} {
						if channel > max {
							max = channel
						}
						if channel < min {
							min = channel
						}
					}
					if int(max)-int(min) > 1 {
						t.Fatalf("neutral input produced chromatic output: %#v (channel spread %d)", got, int(max)-int(min))
					}
					if got.A != 255 {
						t.Fatalf("opaque neutral input alpha = %d, want 255", got.A)
					}
				})
			}
		})
	}
}

// TestParseRasterRGBTransferCurvePrimaryMonotonicity verifies that each
// supported RGB encoding remains monotonic along its primary axes around
// low-end transfer-curve transitions. Checking all three axes catches channel
// ordering mistakes that neutral-only samples cannot expose.
func TestParseRasterRGBTransferCurvePrimaryMonotonicity(t *testing.T) {
	type boundary struct {
		space  string
		values [3]string
	}
	boundaries := []boundary{
		{space: "srgb", values: [3]string{"0.040449", "0.04045", "0.040451"}},
		{space: "srgb-linear", values: [3]string{"0.0031307", "0.0031308", "0.0031309"}},
		{space: "display-p3", values: [3]string{"0.040449", "0.04045", "0.040451"}},
		{space: "a98-rgb", values: [3]string{"0.0099999", "0.01", "0.0100001"}},
		{space: "prophoto-rgb", values: [3]string{"0.0312499", "0.03125", "0.0312501"}},
		{space: "rec2020", values: [3]string{"0.0812427582986352", "0.0812428582986352", "0.0812429582986352"}},
	}
	channelNames := []string{"red", "green", "blue"}
	for _, boundary := range boundaries {
		t.Run(boundary.space, func(t *testing.T) {
			for primary := 0; primary < 3; primary++ {
				t.Run(channelNames[primary], func(t *testing.T) {
					var previous uint8
					for sampleIndex, value := range boundary.values {
						components := [3]string{"0", "0", "0"}
						components[primary] = value
						input := "color(" + boundary.space + " " +
							components[0] + " " + components[1] + " " + components[2] + ")"
						got, err := parseRasterColor(input)
						if err != nil {
							t.Fatalf("parseRasterColor(%q): %v", input, err)
						}
						channels := []uint8{got.R, got.G, got.B}
						current := channels[primary]
						if sampleIndex > 0 {
							if current < previous {
								t.Errorf("%s primary decreased across transfer boundary: %d -> %d (%q)",
									channelNames[primary], previous, current, input)
							}
							if int(current)-int(previous) > 1 {
								t.Errorf("%s primary jumped across transfer boundary: %d -> %d (%q)",
									channelNames[primary], previous, current, input)
							}
						}
						if got.A != 255 {
							t.Errorf("opaque primary input alpha = %d, want 255", got.A)
						}
						previous = current
					}
				})
			}
		})
	}
}

// TestParseRasterRGBColorSpacesChromaticReferenceSamples verifies mixed-channel
// reference conversions across supported RGB spaces. These samples exercise
// matrix channel mixing and output-gamut clipping, complementing neutral-axis
// and transfer-curve tests.
func TestParseRasterRGBColorSpacesChromaticReferenceSamples(t *testing.T) {
	type sample struct {
		name  string
		input string
		want  color.RGBA
	}
	cases := []struct {
		space   string
		samples []sample
	}{
		{space: "srgb", samples: []sample{
			{name: "mixed", input: "color(srgb 0.25 0.5 0.75)", want: color.RGBA{R: 64, G: 128, B: 191, A: 255}},
		}},
		{space: "srgb-linear", samples: []sample{
			{name: "mixed", input: "color(srgb-linear 0.25 0.5 0.75)", want: color.RGBA{R: 137, G: 188, B: 225, A: 255}},
		}},
		{space: "display-p3", samples: []sample{
			{name: "mixed", input: "color(display-p3 0.25 0.5 0.75)", want: color.RGBA{R: 32, G: 129, B: 197, A: 255}},
			{name: "warm", input: "color(display-p3 0.8 0.2 0.4)", want: color.RGBA{R: 222, G: 24, B: 101, A: 255}},
		}},
		{space: "a98-rgb", samples: []sample{
			{name: "mixed", input: "color(a98-rgb 0.25 0.5 0.75)", want: color.RGBA{G: 129, B: 198, A: 255}},
			{name: "warm", input: "color(a98-rgb 0.8 0.2 0.4)", want: color.RGBA{R: 237, G: 48, B: 96, A: 255}},
		}},
		{space: "prophoto-rgb", samples: []sample{
			{name: "mixed", input: "color(prophoto-rgb 0.25 0.5 0.75)", want: color.RGBA{G: 156, B: 210, A: 255}},
			{name: "warm", input: "color(prophoto-rgb 0.8 0.2 0.4)", want: color.RGBA{R: 255, B: 126, A: 255}},
		}},
		{space: "rec2020", samples: []sample{
			{name: "mixed", input: "color(rec2020 0.25 0.5 0.75)", want: color.RGBA{G: 144, B: 204, A: 255}},
			{name: "warm", input: "color(rec2020 0.8 0.2 0.4)", want: color.RGBA{R: 255, B: 117, A: 255}},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.space, func(t *testing.T) {
			for _, sample := range tc.samples {
				t.Run(sample.name, func(t *testing.T) {
					got, err := parseRasterColor(sample.input)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", sample.input, err)
					}
					if got != sample.want {
						t.Fatalf("parseRasterColor(%q) = %#v, want %#v", sample.input, got, sample.want)
					}
				})
			}
		})
	}
}

// TestParseRasterColorFunctionAlphaIsIndependentOfColorSpace verifies that
// alpha parsing and clamping are consistent across supported RGB and XYZ
// encodings, without changing the converted color channels.
func TestParseRasterColorFunctionAlphaIsIndependentOfColorSpace(t *testing.T) {
	inputs := []struct {
		name string
		base string
	}{
		{"srgb", "color(srgb 0.25 0.5 0.75"},
		{"srgb-linear", "color(srgb-linear 0.25 0.5 0.75"},
		{"display-p3", "color(display-p3 0.25 0.5 0.75"},
		{"a98-rgb", "color(a98-rgb 0.25 0.5 0.75"},
		{"prophoto-rgb", "color(prophoto-rgb 0.25 0.5 0.75"},
		{"rec2020", "color(rec2020 0.25 0.5 0.75"},
		{"xyz-d65", "color(xyz-d65 0.25 0.5 0.75"},
		{"xyz-d50", "color(xyz-d50 0.25 0.5 0.75"},
	}
	alphas := []struct {
		name  string
		value string
		want  uint8
	}{
		{"zero", "0", 0},
		{"quarter", "0.25", 64},
		{"half-percent", "50%", 128},
		{"opaque", "1", 255},
		{"clamped-high", "1.5", 255},
	}
	for _, input := range inputs {
		t.Run(input.name, func(t *testing.T) {
			opaque, err := parseRasterColor(input.base + ")")
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", input.base+")", err)
			}
			for _, alpha := range alphas {
				t.Run(alpha.name, func(t *testing.T) {
					value := input.base + " / " + alpha.value + ")"
					got, err := parseRasterColor(value)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", value, err)
					}
					if got.R != opaque.R || got.G != opaque.G || got.B != opaque.B {
						t.Errorf("alpha changed converted RGB: got %#v, opaque baseline %#v", got, opaque)
					}
					if got.A != alpha.want {
						t.Errorf("alpha result = %d, want %d for %q", got.A, alpha.want, alpha.value)
					}
				})
			}
		})
	}
}

// TestParseRasterColorFunctionNoneComponentsResolveToZero verifies CSS Color 4
// missing-component semantics for supported color() spaces. In this standalone
// raster conversion, each none channel resolves to zero and none alpha to zero.
func TestParseRasterColorFunctionNoneComponentsResolveToZero(t *testing.T) {
	spaces := []string{
		"srgb", "srgb-linear", "display-p3", "a98-rgb",
		"prophoto-rgb", "rec2020", "xyz", "xyz-d65", "xyz-d50",
	}
	for _, space := range spaces {
		t.Run(space, func(t *testing.T) {
			for channel := 0; channel < 3; channel++ {
				fields := []string{"0.25", "0.5", "0.75"}
				zeroFields := append([]string(nil), fields...)
				fields[channel] = "none"
				zeroFields[channel] = "0"
				input := "color(" + space + " " + strings.Join(fields, " ") + ")"
				zeroInput := "color(" + space + " " + strings.Join(zeroFields, " ") + ")"
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				want, err := parseRasterColor(zeroInput)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", zeroInput, err)
				}
				if got != want {
					t.Errorf("none component %d = %#v, want zero-component equivalent %#v", channel, got, want)
				}
			}
			noneAlpha, err := parseRasterColor("color(" + space + " 0.25 0.5 0.75 / none)")
			if err != nil {
				t.Fatalf("parseRasterColor(none alpha): %v", err)
			}
			zeroAlpha, err := parseRasterColor("color(" + space + " 0.25 0.5 0.75 / 0)")
			if err != nil {
				t.Fatalf("parseRasterColor(zero alpha): %v", err)
			}
			if noneAlpha != zeroAlpha {
				t.Errorf("none alpha = %#v, want zero-alpha equivalent %#v", noneAlpha, zeroAlpha)
			}
		})
	}
}

// TestParseRasterRGBColorSpacesPrimaryRampsMonotonic verifies that increasing
// one encoded primary from black to full intensity never decreases its
// corresponding output sRGB channel across supported RGB color spaces.
func TestParseRasterRGBColorSpacesPrimaryRampsMonotonic(t *testing.T) {
	spaces := []string{"srgb", "srgb-linear", "display-p3", "a98-rgb", "prophoto-rgb", "rec2020"}
	primaryNames := []string{"red", "green", "blue"}
	for _, space := range spaces {
		t.Run(space, func(t *testing.T) {
			for primary := 0; primary < 3; primary++ {
				t.Run(primaryNames[primary], func(t *testing.T) {
					var previous uint8
					for step := 0; step <= 100; step++ {
						channels := [3]int{0, 0, 0}
						channels[primary] = step
						input := fmt.Sprintf("color(%s %.2f %.2f %.2f)", space,
							float64(channels[0])/100, float64(channels[1])/100, float64(channels[2])/100)
						got, err := parseRasterColor(input)
						if err != nil {
							t.Fatalf("parseRasterColor(%q): %v", input, err)
						}
						output := []uint8{got.R, got.G, got.B}[primary]
						if step > 0 && output < previous {
							t.Fatalf("%s primary output decreased at input %.2f: %d < %d", primaryNames[primary], float64(step)/100, output, previous)
						}
						previous = output
					}
					if previous != 255 {
						t.Fatalf("full %s primary = %d, want 255", primaryNames[primary], previous)
					}
				})
			}
		})
	}
}

// TestParseRasterRGBColorSpacesExtendedRangeClipping verifies that large
// positive and negative finite channel values remain safely clipped to the
// output gamut across all supported RGB color() conversion paths.
func TestParseRasterRGBColorSpacesExtendedRangeClipping(t *testing.T) {
	for _, space := range []string{"srgb", "srgb-linear", "display-p3", "a98-rgb", "prophoto-rgb", "rec2020"} {
		t.Run(space, func(t *testing.T) {
			for _, tc := range []struct {
				name  string
				input string
				want  color.RGBA
			}{
				{"all-negative", "color(" + space + " -10 -10 -10)", color.RGBA{A: 255}},
				{"all-high", "color(" + space + " 10 10 10)", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
				{"red-overflow", "color(" + space + " 10 0 0)", color.RGBA{R: 255, A: 255}},
				{"green-overflow", "color(" + space + " 0 10 0)", color.RGBA{G: 255, A: 255}},
				{"blue-overflow", "color(" + space + " 0 0 10)", color.RGBA{B: 255, A: 255}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					got, err := parseRasterColor(tc.input)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
					}
					if got != tc.want {
						t.Fatalf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
					}
				})
			}
		})
	}
}

// TestParseRasterXYZColorSpacesExtendedRangeClipping verifies that finite
// extended-range XYZ inputs are converted and clipped safely for both D65
// aliases and the D50-adapted path.
func TestParseRasterXYZColorSpacesExtendedRangeClipping(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"positive-x", "10 0 0", color.RGBA{R: 255, B: 197, A: 255}},
		{"positive-y", "0 10 0", color.RGBA{G: 255, A: 255}},
		{"positive-z", "0 0 10", color.RGBA{G: 173, B: 255, A: 255}},
		{"negative-x", "-10 0 0", color.RGBA{G: 255, A: 255}},
		{"negative-y", "0 -10 0", color.RGBA{R: 255, B: 255, A: 255}},
		{"negative-z", "0 0 -10", color.RGBA{R: 255, A: 255}},
		{"all-high", "10 10 10", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"all-negative", "-10 -10 -10", color.RGBA{A: 255}},
	}
	for _, space := range []string{"xyz", "xyz-d65", "xyz-d50"} {
		t.Run(space, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					input := "color(" + space + " " + tc.input + ")"
					got, err := parseRasterColor(input)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", input, err)
					}
					want := tc.want
					if space == "xyz-d50" {
						switch tc.name {
						case "positive-x":
							want = color.RGBA{R: 255, B: 221, A: 255}
						case "positive-z":
							want = color.RGBA{G: 156, B: 255, A: 255}
						}
					}
					if got != want {
						t.Errorf("parseRasterColor(%q) = %#v, want %#v", input, got, want)
					}
				})
			}
		})
	}
}

// TestParseRasterXYZColorSpacesReferencePrimaries verifies standard sRGB
// primary and white-point XYZ reference values for D65 and Bradford-adapted
// D50 input spaces. It complements clipping tests with in-gamut conversions.
func TestParseRasterXYZColorSpacesReferencePrimaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"red-primary", "0.4124564 0.2126729 0.0193339", color.RGBA{R: 255, A: 255}},
		{"green-primary", "0.3575761 0.7151522 0.1191920", color.RGBA{G: 255, A: 255}},
		{"blue-primary", "0.1804375 0.0721750 0.9503041", color.RGBA{B: 255, A: 255}},
		{"white-point", "0.95047 1 1.08883", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{"mid-neutral", "0.20344 0.21404 0.23305", color.RGBA{R: 128, G: 127, B: 127, A: 255}},
	}
	for _, space := range []string{"xyz", "xyz-d65"} {
		t.Run(space, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					input := "color(" + space + " " + tc.input + ")"
					got, err := parseRasterColor(input)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", input, err)
					}
					if got != tc.want {
						t.Errorf("parseRasterColor(%q) = %#v, want %#v", input, got, tc.want)
					}
				})
			}
		})
	}

	d50Cases := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"red-primary", "0.4360747 0.2225045 0.0139322", color.RGBA{R: 255, A: 255}},
		{"green-primary", "0.3850649 0.7168786 0.0971045", color.RGBA{G: 255, A: 255}},
		{"blue-primary", "0.1430804 0.0606169 0.7141733", color.RGBA{B: 255, A: 255}},
		{"white-point", "0.96422 1 0.82521", color.RGBA{R: 255, G: 255, B: 255, A: 255}},
	}
	for _, tc := range d50Cases {
		t.Run("xyz-d50/"+tc.name, func(t *testing.T) {
			input := "color(xyz-d50 " + tc.input + ")"
			got, err := parseRasterColor(input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", input, err)
			}
			if got != tc.want {
				t.Errorf("parseRasterColor(%q) = %#v, want %#v", input, got, tc.want)
			}
		})
	}
}

// TestParseRasterXYZColorSpacesPercentChannelsMatchNormalizedValues verifies
// that CSS percentages in XYZ channels are normalized to the same 0..1 scale
// as numeric components, including extended-range and D50 white-point values.
func TestParseRasterXYZColorSpacesPercentChannelsMatchNormalizedValues(t *testing.T) {
	cases := []struct {
		name       string
		space      string
		numeric    string
		percentage string
	}{
		{"d65-mixed", "xyz", "0.4124564 0.2126729 0.0193339", "41.24564% 21.26729% 1.93339%"},
		{"d65-white", "xyz-d65", "0.95047 1 1.08883", "95.047% 100% 108.883%"},
		{"d50-mixed", "xyz-d50", "0.4360747 0.2225045 0.0139322", "43.60747% 22.25045% 1.39322%"},
		{"d50-white", "xyz-d50", "0.96422 1 0.82521", "96.422% 100% 82.521%"},
		{"negative-extended", "xyz-d65", "-0.1 0.25 -0.5", "-10% 25% -50%"},
		{"positive-extended", "xyz-d50", "1.5 0.25 2", "150% 25% 200%"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			numericInput := "color(" + tc.space + " " + tc.numeric + ")"
			percentageInput := "color(" + tc.space + " " + tc.percentage + ")"
			numeric, err := parseRasterColor(numericInput)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", numericInput, err)
			}
			percentage, err := parseRasterColor(percentageInput)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", percentageInput, err)
			}
			if percentage != numeric {
				t.Errorf("percentage conversion = %#v, want numeric equivalent %#v", percentage, numeric)
			}
		})
	}
}

// TestParseRasterXYZColorSpacesNeutralAxisMonotonic verifies that scaled D50
// and D65 white points remain neutral and monotonic throughout the luminance
// range after adaptation and XYZ-to-sRGB matrix conversion.
func TestParseRasterXYZColorSpacesNeutralAxisMonotonic(t *testing.T) {
	type whitePoint struct {
		space   string
		x, y, z float64
	}
	whitePoints := []whitePoint{
		{"xyz", 0.95047, 1, 1.08883},
		{"xyz-d65", 0.95047, 1, 1.08883},
		{"xyz-d50", 0.96422, 1, 0.82521},
	}
	levels := []float64{0, 0.001, 0.01, 0.05, 0.18, 0.25, 0.5, 0.75, 1}
	for _, wp := range whitePoints {
		t.Run(wp.space, func(t *testing.T) {
			var previous uint8
			for _, level := range levels {
				input := fmt.Sprintf("color(%s %.8f %.8f %.8f)", wp.space,
					wp.x*level, wp.y*level, wp.z*level)
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				max, min := got.R, got.R
				for _, channel := range []uint8{got.G, got.B} {
					if channel > max {
						max = channel
					}
					if channel < min {
						min = channel
					}
				}
				if int(max)-int(min) > 1 {
					t.Errorf("neutral XYZ level %.3f produced chromatic output %#v (spread %d)",
						level, got, int(max)-int(min))
				}
				if got.R < previous {
					t.Errorf("red output decreased at level %.3f: %d < %d", level, got.R, previous)
				}
				if got.A != 255 {
					t.Errorf("opaque neutral XYZ alpha = %d, want 255", got.A)
				}
				previous = got.R
			}
		})
	}
}

// TestParseRasterXYZColorSpacesNeutralGrayQuantization verifies that neutral
// XYZ values round-trip to representative sRGB gray code values without
// accumulating matrix/adaptation error across the 8-bit output range.
func TestParseRasterXYZColorSpacesNeutralGrayQuantization(t *testing.T) {
	type whitePoint struct {
		space   string
		x, y, z float64
	}
	whitePoints := []whitePoint{
		{"xyz", 0.95047, 1, 1.08883},
		{"xyz-d65", 0.95047, 1, 1.08883},
		{"xyz-d50", 0.96422, 1, 0.82521},
	}
	levels := []uint8{1, 2, 16, 32, 64, 96, 127, 128, 160, 192, 224, 254, 255}
	for _, wp := range whitePoints {
		t.Run(wp.space, func(t *testing.T) {
			for _, level := range levels {
				encoded := float64(level) / 255
				linear := encoded / 12.92
				if encoded > 0.04045 {
					linear = math.Pow((encoded+0.055)/1.055, 2.4)
				}
				input := fmt.Sprintf("color(%s %.12f %.12f %.12f)", wp.space,
					wp.x*linear, wp.y*linear, wp.z*linear)
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				for channelName, channel := range map[string]uint8{
					"red": got.R, "green": got.G, "blue": got.B,
				} {
					delta := int(channel) - int(level)
					if delta < -1 || delta > 1 {
						t.Errorf("%s gray level %d converted to %d (delta %d), want within one code value",
							channelName, level, channel, delta)
					}
				}
				if got.A != 255 {
					t.Errorf("gray level %d alpha = %d, want 255", level, got.A)
				}
			}
		})
	}
}

// TestParseRasterXYZColorSpacesMatrixGamutClipping verifies that XYZ-to-sRGB
// matrix conversion clips each out-of-gamut channel independently at the
// raster output boundary while preserving the remaining channel values.
func TestParseRasterXYZColorSpacesMatrixGamutClipping(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"x-primary", "color(xyz-d65 1 0 0)", color.RGBA{R: 255, G: 0, B: 67, A: 255}},
		{"y-primary", "color(xyz-d65 0 1 0)", color.RGBA{R: 0, G: 255, B: 0, A: 255}},
		{"z-primary", "color(xyz-d65 0 0 1)", color.RGBA{R: 0, G: 57, B: 255, A: 255}},
		{"d65-alias-x", "color(xyz 1 0 0)", color.RGBA{R: 255, G: 0, B: 67, A: 255}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterXYZD50BradfordAdaptationMatchesD65 verifies that D50 values
// transformed by the inverse Bradford matrix produce the same raster output
// as their equivalent D65 XYZ coordinates.
func TestParseRasterXYZD50BradfordAdaptationMatchesD65(t *testing.T) {
	inverseBradford := [3][3]float64{
		{1.04792979, 0.02294687, -0.05019226},
		{0.02962781, 0.99043442, -0.01707380},
		{-0.00924304, 0.01505519, 0.75187428},
	}
	cases := []struct {
		name    string
		x, y, z float64
	}{
		{"white", 0.95047, 1, 1.08883},
		{"red-primary", 0.4124564, 0.2126729, 0.0193339},
		{"green-primary", 0.3575761, 0.7151522, 0.1191920},
		{"blue-primary", 0.1804375, 0.0721750, 0.9503041},
		{"mixed-in-gamut", 0.25, 0.35, 0.15},
		{"extended-range", 1.2, -0.1, 0.8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d65 := fmt.Sprintf("color(xyz-d65 %.12f %.12f %.12f)", tc.x, tc.y, tc.z)
			d50x := inverseBradford[0][0]*tc.x + inverseBradford[0][1]*tc.y + inverseBradford[0][2]*tc.z
			d50y := inverseBradford[1][0]*tc.x + inverseBradford[1][1]*tc.y + inverseBradford[1][2]*tc.z
			d50z := inverseBradford[2][0]*tc.x + inverseBradford[2][1]*tc.y + inverseBradford[2][2]*tc.z
			d50 := fmt.Sprintf("color(xyz-d50 %.12f %.12f %.12f)", d50x, d50y, d50z)
			gotD65, err := parseRasterColor(d65)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", d65, err)
			}
			gotD50, err := parseRasterColor(d50)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", d50, err)
			}
			if gotD50 != gotD65 {
				t.Errorf("D50 adaptation = %#v, D65 equivalent = %#v (D50 input %q)",
					gotD50, gotD65, d50)
			}
		})
	}
}

// TestParseRasterXYZColorSpacesSecondaryPrimaries verifies XYZ matrix
// cross-channel mixing for the sRGB cyan, magenta, and yellow reference colors.
func TestParseRasterXYZColorSpacesSecondaryPrimaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  color.RGBA
	}{
		{"cyan", "color(xyz-d65 0.5380136 0.7873272 1.0695209)", color.RGBA{G: 255, B: 255, A: 255}},
		{"magenta", "color(xyz-d65 0.5928860 0.2848470 0.9696380)", color.RGBA{R: 255, B: 255, A: 255}},
		{"yellow", "color(xyz-d65 0.7700330 0.9278250 0.1385280)", color.RGBA{R: 255, G: 255, A: 255}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("parseRasterColor(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

// TestParseRasterXYZColorSpacesSecondaryPrimariesScaled verifies that
// secondary-primary XYZ coordinates preserve their expected channel values
// across multiple linear-light intensity levels.
func TestParseRasterXYZColorSpacesSecondaryPrimariesScaled(t *testing.T) {
	cases := []struct {
		name             string
		x, y, z          float64
		red, green, blue bool
	}{
		{"cyan", 0.5380136, 0.7873272, 1.0695209, false, true, true},
		{"magenta", 0.5928860, 0.2848470, 0.9696380, true, false, true},
		{"yellow", 0.7700330, 0.9278250, 0.1385280, true, true, false},
	}
	levels := []uint8{16, 64, 128, 192, 240}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, level := range levels {
				encoded := float64(level) / 255
				linear := encoded / 12.92
				if encoded > 0.04045 {
					linear = math.Pow((encoded+0.055)/1.055, 2.4)
				}
				input := fmt.Sprintf("color(xyz-d65 %.12f %.12f %.12f)",
					tc.x*linear, tc.y*linear, tc.z*linear)
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				want := color.RGBA{A: 255}
				if tc.red {
					want.R = level
				}
				if tc.green {
					want.G = level
				}
				if tc.blue {
					want.B = level
				}
				if got != want {
					t.Errorf("level %d: parseRasterColor(%q) = %#v, want %#v",
						level, input, got, want)
				}
			}
		})
	}
}

// TestParseRasterXYZD50SecondaryPrimariesScaled verifies scaled secondary
// colors remain consistent when D65 XYZ samples are adapted to D50.
func TestParseRasterXYZD50SecondaryPrimariesScaled(t *testing.T) {
	inverseBradford := [3][3]float64{
		{1.04792979, 0.02294687, -0.05019226},
		{0.02962781, 0.99043442, -0.01707380},
		{-0.00924304, 0.01505519, 0.75187428},
	}
	cases := []struct {
		name             string
		x, y, z          float64
		red, green, blue bool
	}{
		{"cyan", 0.5380136, 0.7873272, 1.0695209, false, true, true},
		{"magenta", 0.5928860, 0.2848470, 0.9696380, true, false, true},
		{"yellow", 0.7700330, 0.9278250, 0.1385280, true, true, false},
	}
	levels := []uint8{16, 64, 128, 192, 240}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, level := range levels {
				encoded := float64(level) / 255
				linear := encoded / 12.92
				if encoded > 0.04045 {
					linear = math.Pow((encoded+0.055)/1.055, 2.4)
				}
				x, y, z := tc.x*linear, tc.y*linear, tc.z*linear
				d50x := inverseBradford[0][0]*x + inverseBradford[0][1]*y + inverseBradford[0][2]*z
				d50y := inverseBradford[1][0]*x + inverseBradford[1][1]*y + inverseBradford[1][2]*z
				d50z := inverseBradford[2][0]*x + inverseBradford[2][1]*y + inverseBradford[2][2]*z
				input := fmt.Sprintf("color(xyz-d50 %.12f %.12f %.12f)", d50x, d50y, d50z)
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				want := color.RGBA{A: 255}
				if tc.red {
					want.R = level
				}
				if tc.green {
					want.G = level
				}
				if tc.blue {
					want.B = level
				}
				if got != want {
					t.Errorf("level %d: parseRasterColor(%q) = %#v, want %#v",
						level, input, got, want)
				}
			}
		})
	}
}

// TestParseRasterPerceptualNeutralGrayQuantization verifies that neutral
// sRGB gray levels round-trip through Lab/LCH and OKLab/OKLCH with bounded
// 8-bit quantization error across the full channel range.
func TestParseRasterPerceptualNeutralGrayQuantization(t *testing.T) {
	labCurve := func(value float64) float64 {
		if value > 216.0/24389.0 {
			return math.Cbrt(value)
		}
		return value*(841.0/108.0) + 4.0/29.0
	}
	for gray := 0; gray <= 255; gray++ {
		encoded := float64(gray) / 255
		linear := encoded / 12.92
		if encoded > 0.04045 {
			linear = math.Pow((encoded+0.055)/1.055, 2.4)
		}
		labLightness := 116*labCurve(linear) - 16
		okLightness := math.Cbrt(linear)
		inputs := []string{
			fmt.Sprintf("lab(%.12f 0 0)", labLightness),
			fmt.Sprintf("lch(%.12f 0 137deg)", labLightness),
			fmt.Sprintf("oklab(%.12f 0 0)", okLightness),
			fmt.Sprintf("oklch(%.12f 0 271deg)", okLightness),
		}
		for _, input := range inputs {
			got, err := parseRasterColor(input)
			if err != nil {
				t.Fatalf("gray %d: parseRasterColor(%q): %v", gray, input, err)
			}
			for channel, actual := range []uint8{got.R, got.G, got.B} {
				delta := int(actual) - gray
				if delta < -1 || delta > 1 {
					t.Errorf("gray %d via %q channel %d = %d, want %d (±1); full color %#v",
						gray, input, channel, actual, gray, got)
				}
			}
			if got.A != 255 {
				t.Errorf("gray %d via %q alpha = %d, want 255", gray, input, got.A)
			}
		}
	}
}

// TestParseRasterPerceptualPolarCartesianHueEquivalence checks that polar
// LCH/OKLCH coordinates agree with their Cartesian Lab/OKLab equivalents
// throughout a complete hue rotation, including quadrant boundaries.
func TestParseRasterPerceptualPolarCartesianHueEquivalence(t *testing.T) {
	for degrees := 0; degrees < 360; degrees += 15 {
		hue := float64(degrees) * math.Pi / 180
		labA, labB := 40*math.Cos(hue), 40*math.Sin(hue)
		okA, okB := 0.12*math.Cos(hue), 0.12*math.Sin(hue)
		cases := []struct {
			name      string
			cartesian string
			polar     string
		}{
			{
				name:      "Lab/LCH",
				cartesian: fmt.Sprintf("lab(65 %.12f %.12f)", labA, labB),
				polar:     fmt.Sprintf("lch(65 40 %ddeg)", degrees),
			},
			{
				name:      "OKLab/OKLCH",
				cartesian: fmt.Sprintf("oklab(0.7 %.12f %.12f)", okA, okB),
				polar:     fmt.Sprintf("oklch(0.7 0.12 %ddeg)", degrees),
			},
		}
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/%03ddeg", tc.name, degrees), func(t *testing.T) {
				cartesian, err := parseRasterColor(tc.cartesian)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", tc.cartesian, err)
				}
				polar, err := parseRasterColor(tc.polar)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", tc.polar, err)
				}
				for channel, pair := range [][2]uint8{
					{cartesian.R, polar.R},
					{cartesian.G, polar.G},
					{cartesian.B, polar.B},
					{cartesian.A, polar.A},
				} {
					delta := int(pair[0]) - int(pair[1])
					if delta < -1 || delta > 1 {
						t.Errorf("channel %d differs: %d vs %d (±1); %q vs %q",
							channel, pair[0], pair[1], tc.cartesian, tc.polar)
					}
				}
			})
		}
	}
}

// TestParseRasterPerceptualHueUnitEquivalence verifies equivalent CSS hue
// angles across degrees, gradians, radians, turns, and wrapped negative angles.
func TestParseRasterPerceptualHueUnitEquivalence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		angles []string
	}{
		{
			name:   "Lab-LCH",
			angles: []string{"30deg", "33.333333333333336grad", "0.5235987755982988rad", "0.08333333333333333turn", "390deg", "-330deg"},
		},
		{
			name:   "OKLab-OKLCH",
			angles: []string{"30deg", "33.333333333333336grad", "0.5235987755982988rad", "0.08333333333333333turn", "390deg", "-330deg"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			color := "lch(62 35 %s)"
			if tc.name == "OKLab-OKLCH" {
				color = "oklch(0.68 0.14 %s)"
			}
			want, err := parseRasterColor(fmt.Sprintf(color, tc.angles[0]))
			if err != nil {
				t.Fatalf("parse reference hue: %v", err)
			}
			for _, angle := range tc.angles[1:] {
				t.Run(angle, func(t *testing.T) {
					got, err := parseRasterColor(fmt.Sprintf(color, angle))
					if err != nil {
						t.Fatalf("parse hue %q: %v", angle, err)
					}
					for channel, pair := range [][2]uint8{
						{want.R, got.R}, {want.G, got.G},
						{want.B, got.B}, {want.A, got.A},
					} {
						delta := int(pair[0]) - int(pair[1])
						if delta < -1 || delta > 1 {
							t.Errorf("channel %d differs for hue %q: %d vs %d (±1)",
								channel, angle, pair[0], pair[1])
						}
					}
				})
			}
		})
	}
}

// TestParseRasterPerceptualLightnessMonotonicity checks that increasing
// perceptual lightness at fixed hue and chroma does not reduce output
// relative luminance for representative in-gamut LCH and OKLCH colors.
func TestParseRasterPerceptualLightnessMonotonicity(t *testing.T) {
	toLinear := func(channel uint8) float64 {
		v := float64(channel) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	for _, tc := range []struct {
		name      string
		format    string
		lightness []float64
	}{
		{
			name:      "LCH",
			format:    "lch(%.4f 18 37deg)",
			lightness: []float64{10, 20, 30, 40, 50, 60, 70, 80, 90},
		},
		{
			name:      "OKLCH",
			format:    "oklch(%.5f 0.045 217deg)",
			lightness: []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			previous := -1.0
			for _, lightness := range tc.lightness {
				input := fmt.Sprintf(tc.format, lightness)
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				luminance := 0.2126*toLinear(got.R) +
					0.7152*toLinear(got.G) +
					0.0722*toLinear(got.B)
				if luminance+1e-9 < previous {
					t.Errorf("relative luminance decreased at %q: %.8f after %.8f (RGB %#v)",
						input, luminance, previous, got)
				}
				if got.A != 255 {
					t.Errorf("opaque input %q produced alpha %d, want 255", input, got.A)
				}
				previous = luminance
			}
		})
	}
}

// TestParseRasterPerceptualChromaMonotonicity checks that increasing chroma
// at fixed lightness and hue moves the rendered color monotonically farther
// from its neutral counterpart while samples remain inside the sRGB gamut.
func TestParseRasterPerceptualChromaMonotonicity(t *testing.T) {
	toLinear := func(channel uint8) float64 {
		v := float64(channel) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	for _, tc := range []struct {
		name    string
		format  string
		neutral string
		chromas []float64
	}{
		{
			name:    "LCH",
			format:  "lch(65 %.4f 37deg)",
			neutral: "lab(65 0 0)",
			chromas: []float64{0, 2, 4, 6, 8, 10, 12, 14, 16, 18},
		},
		{
			name:    "OKLCH",
			format:  "oklch(0.68 %.5f 217deg)",
			neutral: "oklab(0.68 0 0)",
			chromas: []float64{0, 0.01, 0.02, 0.03, 0.04, 0.05, 0.06, 0.07, 0.08, 0.09},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			neutral, err := parseRasterColor(tc.neutral)
			if err != nil {
				t.Fatalf("parse neutral %q: %v", tc.neutral, err)
			}
			base := [3]float64{toLinear(neutral.R), toLinear(neutral.G), toLinear(neutral.B)}
			previous := -1.0
			for _, chroma := range tc.chromas {
				input := fmt.Sprintf(tc.format, chroma)
				got, err := parseRasterColor(input)
				if err != nil {
					t.Fatalf("parseRasterColor(%q): %v", input, err)
				}
				channels := [3]float64{toLinear(got.R), toLinear(got.G), toLinear(got.B)}
				distanceSquared := 0.0
				for i := range channels {
					delta := channels[i] - base[i]
					distanceSquared += delta * delta
				}
				if distanceSquared+1e-10 < previous {
					t.Errorf("linear RGB distance from neutral decreased at %q: %.8f after %.8f (RGB %#v)",
						input, distanceSquared, previous, got)
				}
				if got.A != 255 {
					t.Errorf("opaque input %q produced alpha %d, want 255", input, got.A)
				}
				previous = distanceSquared
			}
		})
	}
}

// TestParseRasterPerceptualAlphaIndependence verifies that alpha parsing for
// Lab, LCH, OKLab, and OKLCH does not affect the converted color channels.
func TestParseRasterPerceptualAlphaIndependence(t *testing.T) {
	inputs := []struct {
		name string
		base string
	}{
		{name: "Lab", base: "lab(58 24 -18"},
		{name: "LCH", base: "lch(58 30 323deg"},
		{name: "OKLab", base: "oklab(0.62 0.08 -0.04"},
		{name: "OKLCH", base: "oklch(0.62 0.09 333deg"},
	}
	alphas := []struct {
		name  string
		value string
		want  uint8
	}{
		{name: "zero", value: "0", want: 0},
		{name: "fraction", value: "0.125", want: 32},
		{name: "half-percent", value: "50%", want: 128},
		{name: "three-quarter", value: "0.75", want: 191},
		{name: "opaque", value: "1", want: 255},
		{name: "clamped-low", value: "-0.2", want: 0},
		{name: "clamped-high", value: "1.2", want: 255},
	}
	for _, input := range inputs {
		t.Run(input.name, func(t *testing.T) {
			opaqueInput := input.base + ")"
			opaque, err := parseRasterColor(opaqueInput)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", opaqueInput, err)
			}
			for _, alpha := range alphas {
				t.Run(alpha.name, func(t *testing.T) {
					value := input.base + " / " + alpha.value + ")"
					got, err := parseRasterColor(value)
					if err != nil {
						t.Fatalf("parseRasterColor(%q): %v", value, err)
					}
					if got.R != opaque.R || got.G != opaque.G || got.B != opaque.B {
						t.Errorf("alpha changed RGB: got %#v, opaque baseline %#v", got, opaque)
					}
					if got.A != alpha.want {
						t.Errorf("alpha = %d, want %d for %q", got.A, alpha.want, alpha.value)
					}
				})
			}
		})
	}
}

// TestParseRasterPerceptualIndividualNoneComponents verifies that each individual missing perceptual component
// resolves the same way as an explicit zero component in this raster parser.
func TestParseRasterPerceptualIndividualNoneComponents(t *testing.T) {
	pairs := []struct {
		name    string
		missing string
		zero    string
	}{
		{name: "Lab/lightness", missing: "lab(none 24 -18)", zero: "lab(0 24 -18)"},
		{name: "Lab/a", missing: "lab(58 none -18)", zero: "lab(58 0 -18)"},
		{name: "Lab/b", missing: "lab(58 24 none)", zero: "lab(58 24 0)"},
		{name: "LCH/lightness", missing: "lch(none 30 37deg)", zero: "lch(0 30 37deg)"},
		{name: "LCH/chroma", missing: "lch(58 none 37deg)", zero: "lch(58 0 37deg)"},
		{name: "LCH/hue", missing: "lch(58 30 none)", zero: "lch(58 30 0deg)"},
		{name: "OKLab/lightness", missing: "oklab(none 0.08 -0.04)", zero: "oklab(0 0.08 -0.04)"},
		{name: "OKLab/a", missing: "oklab(0.62 none -0.04)", zero: "oklab(0.62 0 -0.04)"},
		{name: "OKLab/b", missing: "oklab(0.62 0.08 none)", zero: "oklab(0.62 0.08 0)"},
		{name: "OKLCH/lightness", missing: "oklch(none 0.09 217deg)", zero: "oklch(0 0.09 217deg)"},
		{name: "OKLCH/chroma", missing: "oklch(0.62 none 217deg)", zero: "oklch(0.62 0 217deg)"},
		{name: "OKLCH/hue", missing: "oklch(0.62 0.09 none)", zero: "oklch(0.62 0.09 0deg)"},
	}
	for _, pair := range pairs {
		t.Run(pair.name, func(t *testing.T) {
			got, err := parseRasterColor(pair.missing)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", pair.missing, err)
			}
			want, err := parseRasterColor(pair.zero)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", pair.zero, err)
			}
			if got != want {
				t.Errorf("missing component result %#v differs from explicit-zero result %#v", got, want)
			}
		})
	}
}

// TestParseRasterAlphaClampsFiniteValues exercises the shared alpha conversion
// directly so range-clamping regressions are isolated from color-space parsing.
func TestParseRasterAlphaClampsFiniteValues(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  uint8
	}{
		{input: "-0.2", want: 0},
		{input: "0", want: 0},
		{input: "0.125", want: 32},
		{input: "1", want: 255},
		{input: "1.2", want: 255},
		{input: "-20%", want: 0},
		{input: "50%", want: 128},
		{input: "120%", want: 255},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseRasterAlpha(tc.input)
			if err != nil {
				t.Fatalf("parseRasterAlpha(%q): %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("parseRasterAlpha(%q) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}
	for _, input := range []string{"", "nope", "NaN", "Inf", "1e9999"} {
		t.Run("invalid/"+input, func(t *testing.T) {
			if _, err := parseRasterAlpha(input); err == nil {
				t.Errorf("parseRasterAlpha(%q) expected error", input)
			}
		})
	}
}

// TestParseRasterAlphaClampsAcrossColorFunctions verifies that every supported
// modern color syntax applies the same CSS alpha clamping behavior.
func TestParseRasterAlphaClampsAcrossColorFunctions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  uint8
	}{
		{name: "HSL percentage high", input: "hsl(0 50% 50% / 101%)", want: 255},
		{name: "HSL numeric low", input: "hsl(0 50% 50% / -0.2)", want: 0},
		{name: "Lab numeric high", input: "lab(50 0 0 / 2)", want: 255},
		{name: "LCH percentage high", input: "lch(50 20 30deg / 120%)", want: 255},
		{name: "OKLab numeric high", input: "oklab(0.5 0 0 / 2)", want: 255},
		{name: "OKLCH numeric low", input: "oklch(0.5 0 30deg / -1)", want: 0},
		{name: "color percentage high", input: "color(display-p3 1 0 0 / 150%)", want: 255},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRasterColor(tc.input)
			if err != nil {
				t.Fatalf("parseRasterColor(%q): %v", tc.input, err)
			}
			if got.A != tc.want {
				t.Errorf("alpha = %d, want %d", got.A, tc.want)
			}
		})
	}
}

func TestEncodeJPEGAndQualityValidation(t *testing.T) {
	list := &DisplayList{Viewport: Rect{Width: 2, Height: 1}, Items: []PaintCommand{
		{Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: "red"},
	}}
	for _, quality := range []int{1, 50, 90, 100} {
		data, err := EncodeJPEGWithQuality(list, quality)
		if err != nil {
			t.Fatalf("quality %d: %v", quality, err)
		}
		img, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("decode quality %d: %v", quality, err)
		}
		if img.Bounds().Dx() != 2 || img.Bounds().Dy() != 1 {
			t.Fatalf("quality %d bounds = %v", quality, img.Bounds())
		}
	}
	if _, err := EncodeJPEG(list); err != nil {
		t.Fatalf("EncodeJPEG: %v", err)
	}
	for _, quality := range []int{0, 101, -1} {
		if _, err := EncodeJPEGWithQuality(list, quality); err == nil {
			t.Errorf("quality %d: expected validation error", quality)
		}
	}
}

func TestEncodeJPEGCompositesTransparencyOverWhite(t *testing.T) {
	list := &DisplayList{Viewport: Rect{Width: 1, Height: 1}, Items: []PaintCommand{
		{Kind: PaintBackground, Rect: Rect{Width: 1, Height: 1}, Color: "rgba(0, 0, 0, 0)"},
	}}
	data, err := EncodeJPEGWithQuality(list, 100)
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	got := color.RGBAModel.Convert(img.At(0, 0)).(color.RGBA)
	if got.R < 245 || got.G < 245 || got.B < 245 {
		t.Fatalf("transparent pixel should composite over white, got %#v", got)
	}
}

func TestEncodeJPEGWithText(t *testing.T) {
	list := &DisplayList{Viewport: Rect{Width: 24, Height: 12}, Items: []PaintCommand{
		{Kind: PaintText, Rect: Rect{X: 1, Y: 6, Width: 16, Height: 6}, Baseline: 11, Text: "A", Color: "black", TextStyle: TextStyle{FontSize: "6px"}},
	}}
	data, err := EncodeJPEGWithTextAndQuality(list, BitmapFont{}, 95)
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 24 || img.Bounds().Dy() != 12 {
		t.Fatalf("bounds = %v", img.Bounds())
	}
	if _, err := EncodeJPEGWithText(list, BitmapFont{}); err != nil {
		t.Fatal(err)
	}
}

func TestPageScreenshotDispatchesConfiguredFormat(t *testing.T) {
	for _, tc := range []struct {
		name   string
		format OutputFormat
		want   string
	}{
		{name: "default JPEG", format: "", want: "jpeg"},
		{name: "configured JPEG", format: FormatJPEG, want: "jpeg"},
		{name: "configured PNG", format: FormatPNG, want: "png"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := &Page{
				document:     newDocument(),
				renderConfig: RenderConfig{ViewportWidth: 2, ViewportHeight: 1, OutputFormat: tc.format, JPEGQuality: 100},
			}
			data, err := page.Screenshot()
			if err != nil {
				t.Fatal(err)
			}
			switch tc.want {
			case "jpeg":
				if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
					t.Fatalf("expected JPEG: %v", err)
				}
			case "png":
				if _, err := png.Decode(bytes.NewReader(data)); err != nil {
					t.Fatalf("expected PNG: %v", err)
				}
			}
		})
	}
}

func TestPageScreenshotWithTextDispatchesConfiguredFormat(t *testing.T) {
	for _, tc := range []struct {
		name   string
		format OutputFormat
		decode func([]byte) error
	}{
		{name: "PNG", format: FormatPNG, decode: func(data []byte) error { _, err := png.Decode(bytes.NewReader(data)); return err }},
		{name: "JPEG", format: FormatJPEG, decode: func(data []byte) error { _, err := jpeg.Decode(bytes.NewReader(data)); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := &Page{
				document:     newDocument(),
				renderConfig: RenderConfig{ViewportWidth: 2, ViewportHeight: 1, OutputFormat: tc.format, JPEGQuality: 100},
			}
			data, err := page.ScreenshotWithText(BitmapFont{}, BitmapFont{})
			if err != nil {
				t.Fatal(err)
			}
			if err := tc.decode(data); err != nil {
				t.Fatalf("decode %s screenshot: %v", tc.name, err)
			}
		})
	}
}

func TestPageScreenshotRejectsUnsupportedFormatAndNilPage(t *testing.T) {
	page := &Page{document: newDocument(), renderConfig: RenderConfig{
		ViewportWidth: 1, ViewportHeight: 1, OutputFormat: OutputFormat("webp"),
	}}
	if _, err := page.Screenshot(); err == nil {
		t.Fatal("Screenshot accepted unsupported format")
	}
	if _, err := page.ScreenshotWithText(BitmapFont{}, BitmapFont{}); err == nil {
		t.Fatal("ScreenshotWithText accepted unsupported format")
	}
	var nilPage *Page
	if _, err := nilPage.Screenshot(); err == nil {
		t.Fatal("nil page Screenshot succeeded")
	}
	if _, err := nilPage.ScreenshotWithText(BitmapFont{}, BitmapFont{}); err == nil {
		t.Fatal("nil page ScreenshotWithText succeeded")
	}
}

func TestDecodeRasterImageSupportedFormats(t *testing.T) {
	rgba := image.NewRGBA(image.Rect(0, 0, 2, 1))
	rgba.Set(0, 0, color.RGBA{R: 220, G: 20, B: 30, A: 255})
	rgba.Set(1, 0, color.RGBA{B: 240, A: 255})
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, rgba); err != nil {
		t.Fatal(err)
	}
	var jpegData bytes.Buffer
	if err := jpeg.Encode(&jpegData, rgba, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	var gifData bytes.Buffer
	if err := gif.Encode(&gifData, rgba, nil); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		data []byte
	}{{"PNG", pngData.Bytes()}, {"JPEG", jpegData.Bytes()}, {"GIF", gifData.Bytes()}} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeRasterImage(tc.data)
			if err != nil {
				t.Fatal(err)
			}
			if got.Bounds().Dx() != 2 || got.Bounds().Dy() != 1 {
				t.Fatalf("bounds=%v", got.Bounds())
			}
		})
	}
	if _, err := DecodeRasterImage(nil); err == nil {
		t.Fatal("accepted empty image data")
	}
	if _, err := DecodeRasterImage([]byte("not an image")); err == nil {
		t.Fatal("accepted invalid image data")
	}
}

func TestRasterizeDisplayListImageScalingCroppingAndAlpha(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 3, 1))
	source.Set(0, 0, color.NRGBA{R: 255, A: 255})
	source.Set(1, 0, color.NRGBA{G: 255, A: 255})
	source.Set(2, 0, color.NRGBA{B: 255, A: 128})
	list := &DisplayList{Viewport: Rect{Width: 4, Height: 1}, Items: []PaintCommand{
		{Kind: PaintBackground, Rect: Rect{Width: 4, Height: 1}, Color: "white"},
		{Kind: PaintImage, Rect: Rect{Width: 4, Height: 1}, Image: source, SourceRect: image.Rect(1, 0, 3, 1)},
	}}
	got, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	want := []color.RGBA{
		{G: 255, A: 255}, {G: 255, A: 255}, {R: 127, G: 127, B: 255, A: 255}, {R: 127, G: 127, B: 255, A: 255},
	}
	for x, expected := range want {
		actual := color.RGBAModel.Convert(got.At(x, 0)).(color.RGBA)
		if actual != expected {
			t.Fatalf("pixel %d = %#v, want %#v", x, actual, expected)
		}
	}
}

func TestRasterizeDisplayListRejectsMissingImage(t *testing.T) {
	list := &DisplayList{Viewport: Rect{Width: 1, Height: 1}, Items: []PaintCommand{{Kind: PaintImage, Rect: Rect{Width: 1, Height: 1}}}}
	if _, err := RasterizeDisplayList(list); err == nil {
		t.Fatal("accepted image paint without decoded image")
	}
}

func TestRasterizeDashedAndDottedBorders(t *testing.T) {
	tests := []struct {
		name    string
		command PaintCommand
		painted []image.Point
		clear   []image.Point
	}{
		{
			name:    "horizontal dashed",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{Width: 12, Height: 2}, Color: "red", BorderStyle: "dashed", BorderSide: "top"},
			painted: []image.Point{{0, 0}, {5, 1}, {10, 0}, {11, 1}},
			clear:   []image.Point{{6, 0}, {9, 1}},
		},
		{
			name:    "vertical dashed",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{Width: 2, Height: 12}, Color: "blue", BorderStyle: "dashed", BorderSide: "left"},
			painted: []image.Point{{0, 0}, {1, 5}, {0, 10}},
			clear:   []image.Point{{0, 6}, {1, 9}},
		},
		{
			name:    "horizontal bottom dashed",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{Y: 7, Width: 12, Height: 2}, Color: "red", BorderStyle: "dashed", BorderSide: "bottom"},
			painted: []image.Point{{0, 7}, {5, 8}, {10, 7}, {11, 8}},
			clear:   []image.Point{{6, 7}, {9, 8}},
		},
		{
			name:    "vertical right dashed",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{X: 7, Width: 2, Height: 12}, Color: "blue", BorderStyle: "dashed", BorderSide: "right"},
			painted: []image.Point{{7, 0}, {8, 5}, {7, 10}},
			clear:   []image.Point{{7, 6}, {8, 9}},
		},
		{
			name:    "horizontal dotted",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{Y: 3, Width: 8, Height: 2}, Color: "green", BorderStyle: "dotted", BorderSide: "top"},
			painted: []image.Point{{0, 3}, {1, 4}, {4, 3}, {5, 4}},
			clear:   []image.Point{{2, 3}, {3, 4}, {6, 3}, {7, 4}},
		},
		{
			name:    "vertical dotted",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{X: 3, Width: 2, Height: 8}, Color: "green", BorderStyle: "dotted", BorderSide: "left"},
			painted: []image.Point{{3, 0}, {4, 1}, {3, 4}, {4, 5}},
			clear:   []image.Point{{3, 2}, {4, 3}, {3, 6}, {4, 7}},
		},
		{
			name:    "horizontal bottom dotted",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{Y: 7, Width: 8, Height: 2}, Color: "green", BorderStyle: "dotted", BorderSide: "bottom"},
			painted: []image.Point{{0, 7}, {1, 8}, {4, 7}, {5, 8}},
			clear:   []image.Point{{2, 7}, {3, 8}, {6, 7}, {7, 8}},
		},
		{
			name:    "vertical right dotted",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{X: 7, Width: 2, Height: 8}, Color: "green", BorderStyle: "dotted", BorderSide: "right"},
			painted: []image.Point{{7, 0}, {8, 1}, {7, 4}, {8, 5}},
			clear:   []image.Point{{7, 2}, {8, 3}, {7, 6}, {8, 7}},
		},
		{
			name:    "horizontal dotted segment narrower than border",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{Width: 2, Height: 4}, Color: "purple", BorderStyle: "dotted", BorderSide: "top"},
			// The circular dot is centered at (2,2) with radius 2. The
			// center of pixel (0,0) lies just outside that circle.
			painted: []image.Point{{1, 3}},
			clear:   []image.Point{{0, 0}},
		},
		{
			name:    "vertical dotted segment narrower than border",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{Width: 4, Height: 2}, Color: "purple", BorderStyle: "dotted", BorderSide: "left"},
			// The circular dot is centered at (2,2) with radius 2. The
			// center of pixel (0,0) lies just outside that circle.
			painted: []image.Point{{3, 1}},
			clear:   []image.Point{{0, 0}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{Viewport: Rect{Width: 12, Height: 12}, Items: []PaintCommand{tc.command}})
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range tc.painted {
				if got := img.RGBAAt(p.X, p.Y); got.A == 0 {
					t.Errorf("expected painted pixel %v to be opaque", p)
				}
			}
			for _, p := range tc.clear {
				if got := img.RGBAAt(p.X, p.Y); got.A != 0 {
					t.Errorf("expected gap pixel %v to remain transparent, got %#v", p, got)
				}
			}
		})
	}
}

func TestRasterizeBorderRejectsUnsupportedStyle(t *testing.T) {
	tests := []struct {
		name  string
		color string
		clip  Rect
	}{
		{name: "visible border", color: "red"},
		{name: "transparent border", color: "transparent"},
		{name: "fully clipped border", color: "red", clip: Rect{X: 8, Y: 8, Width: 1, Height: 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 4, Height: 2},
				Items: []PaintCommand{{
					Kind: PaintBorder, Rect: Rect{Width: 4, Height: 2},
					ClipRect: tc.clip, Color: tc.color, BorderStyle: "wavy", BorderSide: "top",
				}},
			})
			if err == nil || !strings.Contains(err.Error(), "unsupported border style") {
				t.Fatalf("unsupported border style error = %v", err)
			}
		})
	}
}

func TestRasterizeDoubleBorders(t *testing.T) {
	tests := []struct {
		name    string
		command PaintCommand
		painted []image.Point
		clear   []image.Point
	}{
		{
			name:    "horizontal double",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{Width: 12, Height: 6}, Color: "red", BorderStyle: "double", BorderSide: "top"},
			painted: []image.Point{{0, 0}, {5, 1}, {2, 4}, {11, 5}},
			clear:   []image.Point{{0, 2}, {5, 3}},
		},
		{
			name:    "vertical double",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{Width: 6, Height: 12}, Color: "blue", BorderStyle: "double", BorderSide: "left"},
			painted: []image.Point{{0, 0}, {1, 5}, {4, 2}, {5, 11}},
			clear:   []image.Point{{2, 0}, {3, 5}},
		},
		{
			name:    "narrow double falls back to solid",
			command: PaintCommand{Kind: PaintBorder, Rect: Rect{Width: 8, Height: 2}, Color: "green", BorderStyle: "double", BorderSide: "top"},
			painted: []image.Point{{0, 0}, {4, 1}},
			clear:   []image.Point{},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{Viewport: Rect{Width: 12, Height: 12}, Items: []PaintCommand{tc.command}})
			if err != nil {
				t.Fatal(err)
			}
			for _, point := range tc.painted {
				if got := img.RGBAAt(point.X, point.Y); got.A == 0 {
					t.Errorf("expected painted pixel %v to be opaque", point)
				}
			}
			for _, point := range tc.clear {
				if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
					t.Errorf("expected gap pixel %v to remain transparent, got %#v", point, got)
				}
			}
		})
	}
}

// Bevel-style borders use side-aware light and dark faces. Groove/ridge split
// each strip into two opposing shades; inset/outset shade the whole strip.
func TestRasterizeBevelBorders(t *testing.T) {
	base := color.RGBA{R: 120, G: 120, B: 120, A: 255}
	tests := []struct {
		style     string
		side      string
		rect      Rect
		outerDark bool
		split     bool
	}{
		{"inset", "top", Rect{Width: 12, Height: 4}, true, false},
		{"inset", "bottom", Rect{Y: 8, Width: 12, Height: 4}, false, false},
		{"inset", "left", Rect{Width: 4, Height: 12}, true, false},
		{"inset", "right", Rect{X: 8, Width: 4, Height: 12}, false, false},
		{"outset", "top", Rect{Width: 12, Height: 4}, false, false},
		{"outset", "bottom", Rect{Y: 8, Width: 12, Height: 4}, true, false},
		{"outset", "left", Rect{Width: 4, Height: 12}, false, false},
		{"outset", "right", Rect{X: 8, Width: 4, Height: 12}, true, false},
		{"groove", "top", Rect{Width: 12, Height: 4}, true, true},
		{"groove", "bottom", Rect{Y: 8, Width: 12, Height: 4}, false, true},
		{"groove", "left", Rect{Width: 4, Height: 12}, true, true},
		{"groove", "right", Rect{X: 8, Width: 4, Height: 12}, false, true},
		{"ridge", "top", Rect{Width: 12, Height: 4}, false, true},
		{"ridge", "bottom", Rect{Y: 8, Width: 12, Height: 4}, true, true},
		{"ridge", "left", Rect{Width: 4, Height: 12}, false, true},
		{"ridge", "right", Rect{X: 8, Width: 4, Height: 12}, true, true},
	}
	for _, tc := range tests {
		t.Run(tc.style+"/"+tc.side, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 12, Height: 12},
				Items: []PaintCommand{{
					Kind: PaintBorder, Rect: tc.rect, Color: "rgb(120 120 120)",
					BorderStyle: tc.style, BorderSide: tc.side,
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			var outer, inner color.RGBA
			if tc.side == "top" || tc.side == "bottom" {
				y := 0
				if tc.side == "bottom" {
					y = 8
				}
				outer, inner = img.RGBAAt(5, y), img.RGBAAt(5, y+3)
			} else {
				x := 0
				if tc.side == "right" {
					x = 8
				}
				outer, inner = img.RGBAAt(x, 5), img.RGBAAt(x+3, 5)
			}
			if outer.A != 255 || inner.A != 255 {
				t.Fatalf("bevel faces must remain opaque: outer=%#v inner=%#v", outer, inner)
			}
			outerIsDarker := outer.R < base.R
			if outerIsDarker != tc.outerDark {
				t.Errorf("outer face red=%d, base=%d; outerDark=%v", outer.R, base.R, tc.outerDark)
			}
			if tc.split {
				if tc.outerDark == (inner.R < base.R) {
					t.Errorf("inner face should use the opposite shade: outer=%#v inner=%#v", outer, inner)
				}
			} else if inner != outer {
				t.Errorf("single-face %s border varies across thickness: outer=%#v inner=%#v", tc.style, outer, inner)
			}
		})
	}
}

func TestRasterizeBevelBordersPreserveAlpha(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 4, Height: 2},
		Items: []PaintCommand{{
			Kind: PaintBorder, Rect: Rect{Width: 4, Height: 2},
			Color: "rgb(120 120 120 / 50%)", BorderStyle: "inset", BorderSide: "top",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(0, 0); got.A != 128 {
		t.Fatalf("shaded border alpha=%d, want 128", got.A)
	}
}

func TestRasterizeSolidBorderCornerSharedDiagonalCompositesOnce(t *testing.T) {
	list := &DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{
			{
				Kind: PaintBorderCorner, Rect: Rect{Width: 2, Height: 2},
				Color: "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
				BorderTriangle: [3]PaintPoint{{0, 0}, {2, 0}, {2, 2}},
			},
			{
				Kind: PaintBorderCorner, Rect: Rect{Width: 2, Height: 2},
				Color: "rgba(0, 0, 255, 0.5)", BorderStyle: "solid",
				BorderTriangle: [3]PaintPoint{{0, 0}, {2, 2}, {0, 2}},
			},
		},
	}
	img, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	// Pixel center (0.5, 0.5) lies exactly on the shared diagonal. It must
	// receive one half-alpha triangle, not the two colors composited together.
	got := img.RGBAAt(0, 0)
	if got.A != 128 || !((got.R == 128 && got.B == 0) || (got.R == 0 && got.B == 128)) {
		t.Fatalf("shared-edge pixel = %#v, want exactly one half-alpha triangle", got)
	}
	// Pixels on either side of the diagonal remain covered by their own face.
	if got := img.RGBAAt(1, 0); got != (color.RGBA{R: 128, A: 128}) {
		t.Fatalf("red face pixel = %#v, want %#v", got, color.RGBA{R: 128, A: 128})
	}
	if got := img.RGBAAt(0, 1); got != (color.RGBA{B: 128, A: 128}) {
		t.Fatalf("blue face pixel = %#v, want %#v", got, color.RGBA{B: 128, A: 128})
	}
}

func TestRasterizeFractionalSolidBorderCornerUsesSubpixelCoverage(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{{
			Kind:           PaintBorderCorner,
			Rect:           Rect{X: 0.5, Width: 1.5, Height: 2},
			Color:          "rgba(255, 0, 0, 0.5)",
			BorderStyle:    "solid",
			BorderTriangle: [3]PaintPoint{{0.5, 0}, {2, 0}, {0.5, 2}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Exactly half of the first pixel is covered by this vertical edge.
	// Half-alpha red over transparent therefore yields one-quarter alpha.
	if got, want := img.RGBAAt(0, 0), (color.RGBA{R: 64, A: 64}); got != want {
		t.Fatalf("fractional corner coverage = %#v, want %#v", got, want)
	}
	// The lower pixel is clipped by the diagonal as well as the vertical
	// edge; five of its sixteen subpixel samples are covered.
	if got, want := img.RGBAAt(0, 1), (color.RGBA{R: 40, A: 40}); got != want {
		t.Fatalf("fractional corner lower pixel = %#v, want %#v", got, want)
	}
}

func TestRasterizeClipRectCannotExpandPaintGeometry(t *testing.T) {
	for _, kind := range []PaintCommandKind{PaintBackground, PaintBorder} {
		t.Run(string(kind), func(t *testing.T) {
			command := PaintCommand{
				Kind:        kind,
				Rect:        Rect{X: 2, Y: 2, Width: 2, Height: 2},
				ClipRect:    Rect{X: 0, Y: 0, Width: 6, Height: 6},
				Color:       "red",
				BorderStyle: "solid",
			}
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 6, Height: 6},
				Items:    []PaintCommand{command},
			})
			if err != nil {
				t.Fatal(err)
			}
			for y := 0; y < 6; y++ {
				for x := 0; x < 6; x++ {
					inside := x >= 2 && x < 4 && y >= 2 && y < 4
					got := img.RGBAAt(x, y)
					if inside && got.A == 0 {
						t.Errorf("paint geometry pixel (%d,%d) was clipped: %#v", x, y, got)
					}
					if !inside && got.A != 0 {
						t.Errorf("clip expanded paint outside original rect at (%d,%d): %#v", x, y, got)
					}
				}
			}
		})
	}
}

func TestRasterizeFractionalSolidBorderCornerSharedDiagonalCompositesOnce(t *testing.T) {
	list := &DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{
			{
				Kind:  PaintBorderCorner,
				Rect:  Rect{X: 0.5, Y: 0.5, Width: 1.5, Height: 1.5},
				Color: "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
				BorderTriangle: [3]PaintPoint{{0.5, 0.5}, {2, 0.5}, {2, 2}},
			},
			{
				Kind:  PaintBorderCorner,
				Rect:  Rect{X: 0.5, Y: 0.5, Width: 1.5, Height: 1.5},
				Color: "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
				BorderTriangle: [3]PaintPoint{{0.5, 0.5}, {2, 2}, {0.5, 2}},
			},
		},
	}
	img, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	// The tiled square begins at (0.5, 0.5), so its four pixels have
	// different geometric coverage. The two triangle contributions are
	// source-over composited separately; the shared diagonal must not cause
	// either triangle to claim the same subpixel sample.
	want := [2][2]color.RGBA{
		{{R: 31, A: 31}, {R: 64, A: 64}},
		{{R: 64, A: 64}, {R: 113, A: 113}},
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := img.RGBAAt(x, y); got != want[y][x] {
				t.Errorf("fractional shared-edge pixel (%d,%d) = %#v, want coverage-composited %#v", x, y, got, want[y][x])
			}
		}
	}
}

func TestRasterizeBorderCornerRejectsNonFiniteVertices(t *testing.T) {
	invalid := []struct {
		name  string
		point PaintPoint
	}{
		{name: "nan x", point: PaintPoint{X: math.NaN(), Y: 1}},
		{name: "nan y", point: PaintPoint{X: 1, Y: math.NaN()}},
		{name: "positive infinity x", point: PaintPoint{X: math.Inf(1), Y: 1}},
		{name: "negative infinity y", point: PaintPoint{X: 1, Y: math.Inf(-1)}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			_, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 4, Height: 4},
				Items: []PaintCommand{{
					Kind:  PaintBorderCorner,
					Rect:  Rect{Width: 4, Height: 4},
					Color: "red", BorderStyle: "solid",
					BorderTriangle: [3]PaintPoint{{0, 0}, {4, 0}, tc.point},
				}},
			})
			if err == nil || !strings.Contains(err.Error(), "non-finite coordinate") {
				t.Fatalf("expected non-finite border-corner coordinate error, got %v", err)
			}
		})
	}
}

func TestRasterizeBorderCornerRejectsVerticesOutsidePaintRect(t *testing.T) {
	invalid := []struct {
		name  string
		point PaintPoint
	}{
		{name: "left", point: PaintPoint{X: -0.01, Y: 1}},
		{name: "right", point: PaintPoint{X: 4.01, Y: 1}},
		{name: "top", point: PaintPoint{X: 1, Y: -0.01}},
		{name: "bottom", point: PaintPoint{X: 1, Y: 4.01}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			_, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 4, Height: 4},
				Items: []PaintCommand{{
					Kind:  PaintBorderCorner,
					Rect:  Rect{Width: 4, Height: 4},
					Color: "red", BorderStyle: "solid",
					BorderTriangle: [3]PaintPoint{{0, 0}, {4, 0}, tc.point},
				}},
			})
			if err == nil || !strings.Contains(err.Error(), "outside its paint rectangle") {
				t.Fatalf("expected out-of-bounds border-corner vertex error, got %v", err)
			}
		})
	}
}

func TestRasterizeBorderCornerRejectsInvalidPaintRectangles(t *testing.T) {
	invalid := []struct {
		name string
		rect Rect
		want string
	}{
		{name: "nan x", rect: Rect{X: math.NaN(), Width: 4, Height: 4}, want: "non-finite value"},
		{name: "infinite width", rect: Rect{Width: math.Inf(1), Height: 4}, want: "non-finite value"},
		{name: "negative width", rect: Rect{Width: -1, Height: 4}, want: "negative dimension"},
		{name: "negative height", rect: Rect{Width: 4, Height: -1}, want: "negative dimension"},
		{name: "overflowing right edge", rect: Rect{X: math.MaxFloat64, Width: math.MaxFloat64, Height: 4}, want: "non-finite edge"},
		{name: "overflowing bottom edge", rect: Rect{Y: math.MaxFloat64, Width: 4, Height: math.MaxFloat64}, want: "non-finite edge"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			_, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 4, Height: 4},
				Items: []PaintCommand{{
					Kind: PaintBorderCorner, Rect: tc.rect,
					Color: "transparent", BorderStyle: "solid",
					BorderTriangle: [3]PaintPoint{{0, 0}, {1, 0}, {0, 1}},
				}},
			})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q paint-rectangle error, got %v", tc.want, err)
			}
		})
	}
}

func TestRasterizeBorderCornerRejectsInvalidClipRectangles(t *testing.T) {
	invalid := []struct {
		name string
		clip Rect
		want string
	}{
		{name: "nan x", clip: Rect{X: math.NaN(), Width: 2, Height: 2}, want: "non-finite value"},
		{name: "infinite y", clip: Rect{Y: math.Inf(-1), Width: 2, Height: 2}, want: "non-finite value"},
		{name: "infinite width", clip: Rect{Width: math.Inf(1), Height: 2}, want: "non-finite value"},
		{name: "negative width", clip: Rect{Width: -1, Height: 2}, want: "negative dimension"},
		{name: "negative height", clip: Rect{Width: 2, Height: -1}, want: "negative dimension"},
		{name: "overflowing right edge", clip: Rect{X: math.MaxFloat64, Width: math.MaxFloat64, Height: 2}, want: "non-finite edge"},
		{name: "overflowing bottom edge", clip: Rect{Y: math.MaxFloat64, Width: 2, Height: math.MaxFloat64}, want: "non-finite edge"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			_, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 4, Height: 4},
				Items: []PaintCommand{{
					Kind: PaintBorderCorner, Rect: Rect{Width: 4, Height: 4},
					ClipRect: tc.clip, Color: "transparent", BorderStyle: "solid",
					BorderTriangle: [3]PaintPoint{{0, 0}, {1, 0}, {0, 1}},
				}},
			})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q clip-rectangle error, got %v", tc.want, err)
			}
		})
	}
}

func TestRasterizeBorderCornerAcceptsEmptyClipRect(t *testing.T) {
	_, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{{
			Kind: PaintBorderCorner, Rect: Rect{Width: 2, Height: 2},
			ClipRect: Rect{}, Color: "red", BorderStyle: "solid",
			BorderTriangle: [3]PaintPoint{{0, 0}, {2, 0}, {0, 2}},
		}},
	})
	if err != nil {
		t.Fatalf("empty clip rectangle should mean no clip: %v", err)
	}
}

func TestRasterizeBorderCornerZeroAreaClipPaintsNothing(t *testing.T) {
	clips := []struct {
		name string
		clip Rect
	}{
		{name: "zero width", clip: Rect{X: 1, Y: 0, Width: 0, Height: 2}},
		{name: "zero height", clip: Rect{X: 0, Y: 1, Width: 2, Height: 0}},
		{name: "zero width at origin with nonzero height", clip: Rect{X: 0, Y: 0, Width: 0, Height: 2}},
	}
	for _, tc := range clips {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 2, Height: 2},
				Items: []PaintCommand{{
					Kind: PaintBorderCorner, Rect: Rect{Width: 2, Height: 2},
					ClipRect: tc.clip, Color: "red", BorderStyle: "solid",
					BorderTriangle: [3]PaintPoint{{0, 0}, {2, 0}, {0, 2}},
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Errorf("zero-area clip painted pixel (%d,%d): %#v", x, y, got)
					}
				}
			}
		})
	}
}

func TestRasterizeBorderCornerClipRestrictsOriginalTriangle(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 4, Height: 4},
		Items: []PaintCommand{{
			Kind: PaintBorderCorner, Rect: Rect{Width: 4, Height: 4},
			ClipRect: Rect{X: 1, Y: 1, Width: 2, Height: 2},
			Color:    "red", BorderStyle: "solid",
			BorderTriangle: [3]PaintPoint{{0, 0}, {4, 0}, {0, 4}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(1, 1); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("triangle should remain painted inside the clip: %#v", got)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}, {3, 3}} {
		if got := img.RGBAAt(point[0], point[1]); got.A != 0 {
			t.Errorf("corner paint escaped clip at (%d,%d): %#v", point[0], point[1], got)
		}
	}
}

func TestRasterizeBorderCornerDisjointClipPaintsNothing(t *testing.T) {
	clips := []struct {
		name string
		clip Rect
	}{
		{name: "left", clip: Rect{X: -3, Y: 1, Width: 1, Height: 2}},
		{name: "right", clip: Rect{X: 4, Y: 1, Width: 1, Height: 2}},
		{name: "above", clip: Rect{X: 1, Y: -3, Width: 2, Height: 1}},
		{name: "below", clip: Rect{X: 1, Y: 4, Width: 2, Height: 1}},
	}
	for _, tc := range clips {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 4, Height: 4},
				Items: []PaintCommand{{Kind: PaintBorderCorner,
					Rect: Rect{Width: 4, Height: 4}, ClipRect: tc.clip,
					Color: "blue", BorderStyle: "solid",
					BorderTriangle: [3]PaintPoint{{0, 0}, {4, 0}, {0, 4}},
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Errorf("disjoint clip %q painted (%d,%d): %#v", tc.name, x, y, got)
					}
				}
			}
		})
	}
}

func TestRasterizeBorderCornerClipsTriangleAtRightAndBottomViewportEdges(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{{
			Kind:  PaintBorderCorner,
			Rect:  Rect{Width: 4, Height: 4},
			Color: "red", BorderStyle: "solid",
			BorderTriangle: [3]PaintPoint{{0, 0}, {4, 0}, {4, 4}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(1, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("interior pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(1, 1); got != (color.RGBA{R: 128, A: 128}) {
		t.Errorf("triangle should cover exactly half of the bottom-right viewport pixel: %#v", got)
	}
	if got := img.RGBAAt(0, 1); got.A != 0 {
		t.Errorf("outside-triangle viewport pixel should remain transparent: %#v", got)
	}
}

func TestRasterizeBorderCornerClipsTriangleToViewport(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{{
			Kind:  PaintBorderCorner,
			Rect:  Rect{X: -2, Y: -2, Width: 6, Height: 6},
			Color: "red", BorderStyle: "solid",
			BorderTriangle: [3]PaintPoint{{-2, -2}, {4, -2}, {-2, 4}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("fully covered viewport pixel = %#v, want opaque red", got)
	}
	if got := img.RGBAAt(1, 0); got != (color.RGBA{R: 128, A: 128}) {
		t.Errorf("triangle crossing viewport edge should cover exactly half of pixel (1,0): %#v", got)
	}
	if got := img.RGBAAt(0, 1); got != (color.RGBA{R: 128, A: 128}) {
		t.Errorf("triangle crossing viewport edge should cover exactly half of pixel (0,1): %#v", got)
	}
	if got := img.RGBAAt(1, 1); got.A != 0 {
		t.Errorf("outside-triangle viewport pixel should remain transparent: %#v", got)
	}
}

func TestRasterizeBorderCornerViewportCoverageIntersectsFractionalClip(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{{
			Kind:     PaintBorderCorner,
			Rect:     Rect{X: -2, Y: -2, Width: 6, Height: 6},
			ClipRect: Rect{X: 0.5, Y: 0.5, Width: 1, Height: 1},
			Color:    "red", BorderStyle: "solid",
			BorderTriangle: [3]PaintPoint{{-2, -2}, {4, -2}, {-2, 4}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		x, y int
		want color.RGBA
	}{
		{0, 0, color.RGBA{R: 64, A: 64}},
		{1, 0, color.RGBA{R: 32, A: 32}},
		{0, 1, color.RGBA{R: 32, A: 32}},
		{1, 1, color.RGBA{}},
	} {
		if got := img.RGBAAt(tc.x, tc.y); got != tc.want {
			t.Errorf("clipped viewport coverage at (%d,%d) = %#v, want %#v", tc.x, tc.y, got, tc.want)
		}
	}
}

func TestRasterizeBorderCornerViewportClippedCoverageIgnoresClipOutsideViewport(t *testing.T) {
	triangle := [3]PaintPoint{
		{X: -1.25, Y: -0.5},
		{X: 3.5, Y: 0.25},
		{X: 0.5, Y: 3.75},
	}
	render := func(clip Rect, withClip bool) *image.RGBA {
		t.Helper()
		command := PaintCommand{
			Kind:  PaintBorderCorner,
			Rect:  Rect{X: -2, Y: -2, Width: 6, Height: 6},
			Color: "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
			BorderTriangle: triangle,
		}
		if withClip {
			command.ClipRect = clip
		}
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: 2, Height: 2},
			Items:    []PaintCommand{command},
		})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	withoutClip := render(Rect{}, false)
	for _, clip := range []Rect{
		{X: -0.75, Y: -0.5, Width: 3.5, Height: 3.25},
		{X: -10.25, Y: -8.5, Width: 20.5, Height: 18.25},
	} {
		t.Run(fmt.Sprintf("clip_%g_%g_%g_%g", clip.X, clip.Y, clip.Width, clip.Height), func(t *testing.T) {
			withClip := render(clip, true)
			if !bytes.Equal(withClip.Pix, withoutClip.Pix) {
				t.Errorf("clip rectangle wholly containing viewport changed exact coverage or compositing")
			}
		})
	}
}

func TestRasterTriangleTopLeftCoverageIsScaleInvariant(t *testing.T) {
	base := [3]PaintPoint{
		{X: 0, Y: 0},
		{X: 4, Y: 0},
		{X: 0, Y: 4},
	}
	baseInside := rasterTriangleContainsTopLeft(
		base[0], base[1], base[2], 1, 1,
	)
	if !baseInside {
		t.Fatal("reference point should be inside the triangle")
	}
	for _, scale := range []float64{1e-6, 1e-3, 1, 1e3, 1e6} {
		t.Run(fmt.Sprintf("scale-%g", scale), func(t *testing.T) {
			scaled := [3]PaintPoint{
				{X: base[0].X * scale, Y: base[0].Y * scale},
				{X: base[1].X * scale, Y: base[1].Y * scale},
				{X: base[2].X * scale, Y: base[2].Y * scale},
			}
			got := rasterTriangleContainsTopLeft(
				scaled[0], scaled[1], scaled[2], scale, scale,
			)
			if got != baseInside {
				t.Fatalf("scaled triangle coverage = %v, want %v", got, baseInside)
			}
		})
	}
}

func TestRasterTriangleEdgeIsAntisymmetricForReversedEndpoints(t *testing.T) {
	edges := []struct {
		name string
		a, b PaintPoint
		p    PaintPoint
	}{
		{"shallow-positive", PaintPoint{X: 0, Y: 1}, PaintPoint{X: 4, Y: 1 + 1e-10}, PaintPoint{X: 2, Y: 1 + 5e-11}},
		{"shallow-negative", PaintPoint{X: 0, Y: 1}, PaintPoint{X: 4, Y: 1 - 1e-10}, PaintPoint{X: 2, Y: 1 - 5e-11}},
	}
	for _, tc := range edges {
		t.Run(tc.name, func(t *testing.T) {
			forward := rasterTriangleEdge(tc.a, tc.b, tc.p.X, tc.p.Y)
			reverse := rasterTriangleEdge(tc.b, tc.a, tc.p.X, tc.p.Y)
			if reverse != -forward {
				t.Fatalf("reversed edge values = (%g, %g), want exact opposites", forward, reverse)
			}
		})
	}
}

func TestRasterTriangleTopLeftRuleAssignsSharedEdgesExactlyOnce(t *testing.T) {
	edges := []struct {
		name string
		a, b PaintPoint
	}{
		{name: "horizontal", a: PaintPoint{X: 0, Y: 1}, b: PaintPoint{X: 4, Y: 1}},
		{name: "vertical", a: PaintPoint{X: 2, Y: 0}, b: PaintPoint{X: 2, Y: 4}},
		{name: "diagonal", a: PaintPoint{X: 0, Y: 0}, b: PaintPoint{X: 4, Y: 4}},
		{name: "shallow-positive", a: PaintPoint{X: 0, Y: 1}, b: PaintPoint{X: 4, Y: 1 + 1e-10}},
		{name: "shallow-negative", a: PaintPoint{X: 0, Y: 1}, b: PaintPoint{X: 4, Y: 1 - 1e-10}},
	}
	for _, edge := range edges {
		t.Run(edge.name, func(t *testing.T) {
			mid := PaintPoint{
				X: (edge.a.X + edge.b.X) * 0.5,
				Y: (edge.a.Y + edge.b.Y) * 0.5,
			}
			dx, dy := edge.b.X-edge.a.X, edge.b.Y-edge.a.Y
			// Positive and negative perpendicular offsets form two
			// counter-clockwise triangles that share the directed edge in
			// opposite directions.
			left := PaintPoint{X: mid.X - dy, Y: mid.Y + dx}
			right := PaintPoint{X: mid.X + dy, Y: mid.Y - dx}
			first := rasterTriangleContainsTopLeft(edge.a, edge.b, left, mid.X, mid.Y)
			second := rasterTriangleContainsTopLeft(edge.b, edge.a, right, mid.X, mid.Y)
			if first == second {
				t.Fatalf("shared edge ownership = (%v, %v), want exactly one triangle to own midpoint %v", first, second, mid)
			}
		})
	}
}

func TestRasterizeBorderCornerTriangleIsInvariantToVertexOrder(t *testing.T) {
	triangle := [3]PaintPoint{
		{X: 0.25, Y: 0.5},
		{X: 4.75, Y: 0.75},
		{X: 1.25, Y: 4.5},
	}
	permutations := [][3]int{
		{0, 1, 2},
		{0, 2, 1},
		{1, 0, 2},
		{1, 2, 0},
		{2, 0, 1},
		{2, 1, 0},
	}
	var reference *image.RGBA
	for _, order := range permutations {
		ordered := [3]PaintPoint{
			triangle[order[0]], triangle[order[1]], triangle[order[2]],
		}
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: 6, Height: 6},
			Items: []PaintCommand{{
				Kind:           PaintBorder,
				Rect:           Rect{Width: 5, Height: 5},
				BorderTriangle: ordered,
				Color:          "rgba(220, 40, 80, 0.6)",
			}},
		})
		if err != nil {
			t.Fatalf("vertex order %v: %v", order, err)
		}
		if reference == nil {
			reference = img
			continue
		}
		if !bytes.Equal(reference.Pix, img.Pix) {
			t.Errorf("vertex order %v changed rasterized triangle coverage", order)
		}
	}
}

func TestClipRasterPolygonAxisPreservesAreaAcrossTranslatedBoundaryOrders(t *testing.T) {
	type clipPlane struct {
		axis        int
		boundary    float64
		keepGreater bool
	}
	const offset = float64(1 << 40)
	localPlanes := []clipPlane{
		{axis: 0, boundary: 0, keepGreater: true},
		{axis: 0, boundary: 1, keepGreater: false},
		{axis: 1, boundary: 0, keepGreater: true},
		{axis: 1, boundary: 1, keepGreater: false},
	}
	localPolygon := []PaintPoint{
		{X: -0.25, Y: 0.5},
		{X: 0.5, Y: -0.25},
		{X: 1.25, Y: 0.5},
		{X: 0.5, Y: 1.25},
	}
	translatedPolygon := make([]PaintPoint, len(localPolygon))
	for i, point := range localPolygon {
		translatedPolygon[i] = PaintPoint{X: point.X + offset, Y: point.Y + offset}
	}
	translatedPlanes := make([]clipPlane, len(localPlanes))
	for i, plane := range localPlanes {
		translatedPlanes[i] = plane
		translatedPlanes[i].boundary += offset
	}
	areaRelativeTo := func(points []PaintPoint, origin float64) float64 {
		if len(points) < 3 {
			return 0
		}
		sum := 0.0
		for i, point := range points {
			next := points[(i+1)%len(points)]
			x1, y1 := point.X-origin, point.Y-origin
			x2, y2 := next.X-origin, next.Y-origin
			sum += x1*y2 - x2*y1
		}
		return math.Abs(sum) * 0.5
	}
	apply := func(points []PaintPoint, planes []clipPlane) []PaintPoint {
		got := append([]PaintPoint(nil), points...)
		for _, plane := range planes {
			got = clipRasterPolygonAxis(got, plane.axis, plane.boundary, plane.keepGreater)
		}
		return got
	}
	const wantArea = 0.875
	const tolerance = 1e-12
	var visit func(int)
	checked := 0
	visit = func(index int) {
		if index == len(localPlanes) {
			checked++
			local := apply(localPolygon, localPlanes)
			translated := apply(translatedPolygon, translatedPlanes)
			if len(translated) != len(local) {
				t.Fatalf("order %d: translated vertex count = %d, want %d; translated=%+v local=%+v",
					checked, len(translated), len(local), translated, local)
			}
			for i, point := range translated {
				normalized := PaintPoint{X: point.X - offset, Y: point.Y - offset}
				if normalized != local[i] {
					t.Errorf("order %d: translated vertex %d normalizes to %+v, want exact %+v",
						checked, i, normalized, local[i])
				}
				if point.X < offset || point.X > offset+1 ||
					point.Y < offset || point.Y > offset+1 {
					t.Errorf("order %d: translated vertex %d escaped viewport: %+v", checked, i, point)
				}
			}
			if got := areaRelativeTo(translated, offset); math.Abs(got-wantArea) > tolerance {
				t.Errorf("order %d: translated clipped area = %.17g, want %.17g", checked, got, wantArea)
			}
			return
		}
		for i := index; i < len(localPlanes); i++ {
			localPlanes[index], localPlanes[i] = localPlanes[i], localPlanes[index]
			translatedPlanes[index], translatedPlanes[i] = translatedPlanes[i], translatedPlanes[index]
			visit(index + 1)
			localPlanes[index], localPlanes[i] = localPlanes[i], localPlanes[index]
			translatedPlanes[index], translatedPlanes[i] = translatedPlanes[i], translatedPlanes[index]
		}
	}
	visit(0)
	if checked != 24 {
		t.Fatalf("checked %d clipping orders, want 24", checked)
	}
}

func TestRasterTrianglePixelIntersectionAreaIsStableAtLargeCoordinates(t *testing.T) {
	const offset = float64(1 << 40)
	triangle := [3]PaintPoint{
		{X: offset + 0.125, Y: offset + 0.125},
		{X: offset + 1.875, Y: offset + 0.125},
		{X: offset + 0.125, Y: offset + 1.875},
	}
	got := rasterTrianglePixelIntersectionArea(
		triangle[0], triangle[1], triangle[2],
		int(offset), int(offset), Rect{}, false,
	)
	const want = 0.765625
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("large-coordinate triangle pixel intersection area = %.12f, want %.12f", got, want)
	}

	// The same geometry at the origin must produce identical coverage.
	origin := [3]PaintPoint{{0.125, 0.125}, {1.875, 0.125}, {0.125, 1.875}}
	reference := rasterTrianglePixelIntersectionArea(
		origin[0], origin[1], origin[2], 0, 0, Rect{}, false,
	)
	if math.Abs(got-reference) > 1e-9 {
		t.Fatalf("large-coordinate coverage %.12f differs from origin coverage %.12f", got, reference)
	}
}

func TestRasterTrianglePixelIntersectionAreaIsWindingInvariantAndRejectsDegenerates(t *testing.T) {
	triangle := [3]PaintPoint{
		{X: 0.125, Y: 0.125},
		{X: 1.875, Y: 0.125},
		{X: 0.125, Y: 1.875},
	}
	want := rasterTrianglePixelIntersectionArea(triangle[0], triangle[1], triangle[2], 0, 0, Rect{}, false)
	permutations := [][3]int{
		{0, 2, 1},
		{1, 0, 2},
		{1, 2, 0},
		{2, 0, 1},
		{2, 1, 0},
	}
	for _, order := range permutations {
		got := rasterTrianglePixelIntersectionArea(
			triangle[order[0]], triangle[order[1]], triangle[order[2]],
			0, 0, Rect{}, false,
		)
		if math.Abs(got-want) > 1e-12 {
			t.Errorf("triangle order %v produced area %.12f, want %.12f", order, got, want)
		}
	}

	collinear := [3]PaintPoint{{X: -1, Y: 0.5}, {X: 0.5, Y: 0.5}, {X: 2, Y: 0.5}}
	if got := rasterTrianglePixelIntersectionArea(
		collinear[0], collinear[1], collinear[2], 0, 0, Rect{}, false,
	); got != 0 {
		t.Fatalf("collinear triangle intersection area = %v, want 0", got)
	}

	zeroWidthClip := Rect{X: 0.25, Y: 0, Width: 0, Height: 1}
	if got := rasterTrianglePixelIntersectionArea(
		triangle[0], triangle[1], triangle[2], 0, 0, zeroWidthClip, true,
	); got != 0 {
		t.Fatalf("zero-width clip intersection area = %v, want 0", got)
	}
}

func TestClipRasterPolygonAxisPinsIntersectionsToBoundary(t *testing.T) {
	tests := []struct {
		name        string
		axis        int
		boundary    float64
		keepGreater bool
		polygon     []PaintPoint
		want        PaintPoint
	}{
		{
			name: "vertical",
			axis: 0, boundary: 2.5, keepGreater: true,
			polygon: []PaintPoint{{X: 0, Y: 1}, {X: 4, Y: 3}, {X: 4, Y: 5}},
			want:    PaintPoint{X: 2.5, Y: 2.25},
		},
		{
			name: "horizontal",
			axis: 1, boundary: 2.5, keepGreater: true,
			polygon: []PaintPoint{{X: 1, Y: 0}, {X: 3, Y: 4}, {X: 5, Y: 4}},
			want:    PaintPoint{X: 2.25, Y: 2.5},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := clipRasterPolygonAxis(tt.polygon, tt.axis, tt.boundary, tt.keepGreater)
			if len(got) == 0 {
				t.Fatal("clipping unexpectedly removed polygon")
			}
			found := false
			for _, point := range got {
				value := point.X
				if tt.axis == 1 {
					value = point.Y
				}
				if value == tt.boundary {
					other := point
					if tt.axis == 0 {
						if other.Y == tt.want.Y {
							found = true
						}
					} else if other.X == tt.want.X {
						found = true
					}
				}
			}
			if !found {
				t.Fatalf("clipped polygon %v does not contain exact boundary intersection %v", got, tt.want)
			}
		})
	}
}

func TestClipRasterPolygonAxisRemovesAdjacentDuplicateVertices(t *testing.T) {
	polygon := []PaintPoint{
		{X: -1, Y: 0},
		{X: 0, Y: 0},
		{X: 2, Y: 0},
		{X: 2, Y: 2},
		{X: -1, Y: 2},
	}
	got := clipRasterPolygonAxis(polygon, 0, 0, true)
	if len(got) != 4 {
		t.Fatalf("clipped polygon has %d vertices, want 4: %v", len(got), got)
	}
	for i, point := range got {
		next := got[(i+1)%len(got)]
		if point == next {
			t.Fatalf("clipped polygon contains zero-length edge at %d: %v", i, got)
		}
	}
	if got[0] == got[len(got)-1] {
		t.Fatalf("clipped polygon repeats its closing vertex: %v", got)
	}
}

func TestClipRasterPolygonAxisRemovesClosingDuplicateVertex(t *testing.T) {
	polygon := []PaintPoint{
		{X: 0, Y: 0},
		{X: 2, Y: 0},
		{X: 2, Y: 2},
		{X: -1, Y: 2},
	}
	got := clipRasterPolygonAxis(polygon, 0, 0, true)
	for i := range got {
		if got[i] == got[(i+1)%len(got)] {
			t.Fatalf("clipped polygon contains duplicate adjacent vertices: %v", got)
		}
	}
}

func TestClipRasterPolygonAxisIsIdempotentAtSameBoundary(t *testing.T) {
	polygon := []PaintPoint{
		{X: -1, Y: 0},
		{X: 0, Y: 0},
		{X: 3, Y: 1},
		{X: 2, Y: 3},
		{X: -1, Y: 2},
	}
	once := clipRasterPolygonAxis(polygon, 0, 0, true)
	twice := clipRasterPolygonAxis(once, 0, 0, true)
	if len(once) != len(twice) {
		t.Fatalf("repeated clipping changed vertex count: once=%v twice=%v", once, twice)
	}
	for i := range once {
		if once[i] != twice[i] {
			t.Fatalf("repeated clipping changed vertex %d: once=%v twice=%v", i, once, twice)
		}
	}
}

func TestClipRasterPolygonAxisOrderDoesNotChangeIntersection(t *testing.T) {
	polygon := []PaintPoint{
		{X: -1, Y: 0.25},
		{X: 2.75, Y: -1},
		{X: 4, Y: 2.5},
		{X: 1.5, Y: 4},
		{X: -1, Y: 3},
	}
	clipX := func(points []PaintPoint) []PaintPoint {
		return clipRasterPolygonAxis(points, 0, 0, true)
	}
	clipY := func(points []PaintPoint) []PaintPoint {
		return clipRasterPolygonAxis(points, 1, 0, true)
	}
	xThenY := clipY(clipX(polygon))
	yThenX := clipX(clipY(polygon))
	area := func(points []PaintPoint) float64 {
		if len(points) < 3 {
			return 0
		}
		origin := points[0]
		sum := 0.0
		for i, point := range points {
			next := points[(i+1)%len(points)]
			sum += (point.X-origin.X)*(next.Y-origin.Y) -
				(next.X-origin.X)*(point.Y-origin.Y)
		}
		return math.Abs(sum) * 0.5
	}
	if math.Abs(area(xThenY)-area(yThenX)) > 1e-9 {
		t.Fatalf("clipping order changed intersection area: x-then-y=%v (%.12f), y-then-x=%v (%.12f)",
			xThenY, area(xThenY), yThenX, area(yThenX))
	}
	for _, points := range [][]PaintPoint{xThenY, yThenX} {
		for i, point := range points {
			if point == points[(i+1)%len(points)] {
				t.Fatalf("clipping order produced adjacent duplicate vertices: %v", points)
			}
		}
	}
}

func TestClipRasterPolygonAxisInterpolatesWithoutDeltaOverflow(t *testing.T) {
	const huge = 1e308
	polygon := []PaintPoint{
		{X: -huge, Y: -huge},
		{X: huge, Y: huge},
		{X: huge, Y: -huge},
	}
	got := clipRasterPolygonAxis(polygon, 0, 0, true)
	if len(got) < 3 {
		t.Fatalf("clipped polygon has %d vertices, want at least 3: %v", len(got), got)
	}
	for _, point := range got {
		if math.IsNaN(point.X) || math.IsInf(point.X, 0) ||
			math.IsNaN(point.Y) || math.IsInf(point.Y, 0) {
			t.Fatalf("clipping produced non-finite intersection: %+v", point)
		}
	}
	found := false
	for _, point := range got {
		if point.X == 0 && point.Y == 0 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("clipping did not preserve the finite origin intersection: %v", got)
	}
}

func TestRasterizeBorderCornerViewportClippedCoverageAtPixelAlignedClipBoundary(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{{
			Kind:     PaintBorderCorner,
			Rect:     Rect{X: -2, Y: -2, Width: 6, Height: 6},
			ClipRect: Rect{X: 1, Y: 0, Width: 1, Height: 2},
			Color:    "red", BorderStyle: "solid",
			BorderTriangle: [3]PaintPoint{{-2, -2}, {4, -2}, {-2, 4}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		x, y int
		want color.RGBA
	}{
		{0, 0, color.RGBA{}},
		{0, 1, color.RGBA{}},
		{1, 0, color.RGBA{R: 128, A: 128}},
		{1, 1, color.RGBA{}},
	} {
		if got := img.RGBAAt(tc.x, tc.y); got != tc.want {
			t.Errorf("pixel (%d,%d) at pixel-aligned clip boundary = %#v, want %#v", tc.x, tc.y, got, tc.want)
		}
	}
}

func TestRasterizeBorderCornerPixelAlignedClipBoundaryIsSymmetricOnAllSides(t *testing.T) {
	baseTriangle := [3]PaintPoint{{X: -2, Y: -2}, {X: 4, Y: -2}, {X: -2, Y: 4}}
	baseClip := Rect{X: 1, Y: 0, Width: 1, Height: 2}
	render := func(flipX, flipY bool) *image.RGBA {
		t.Helper()
		triangle := baseTriangle
		for i, point := range triangle {
			if flipX {
				point.X = 2 - point.X
			}
			if flipY {
				point.Y = 2 - point.Y
			}
			triangle[i] = point
		}
		clip := baseClip
		if flipX {
			clip.X = 2 - (baseClip.X + baseClip.Width)
		}
		if flipY {
			clip.Y = 2 - (baseClip.Y + baseClip.Height)
		}
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: 2, Height: 2},
			Items: []PaintCommand{{
				Kind:     PaintBorderCorner,
				Rect:     Rect{X: -2, Y: -2, Width: 6, Height: 6},
				ClipRect: clip,
				Color:    "red", BorderStyle: "solid",
				BorderTriangle: triangle,
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}

	base := render(false, false)
	for _, tc := range []struct {
		name         string
		flipX, flipY bool
	}{
		{name: "left", flipX: true},
		{name: "bottom", flipY: true},
		{name: "top", flipX: true, flipY: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.flipX, tc.flipY)
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					baseX, baseY := x, y
					if tc.flipX {
						baseX = 1 - x
					}
					if tc.flipY {
						baseY = 1 - y
					}
					if pixel, want := got.RGBAAt(x, y), base.RGBAAt(baseX, baseY); pixel != want {
						t.Errorf("pixel (%d,%d) after %s clip-boundary reflection = %#v, want reflected reference %#v", x, y, tc.name, pixel, want)
					}
				}
			}
		})
	}
}

func TestRasterizeBorderCornerViewportClippedDegenerateTrianglesPaintNothing(t *testing.T) {
	triangles := []struct {
		name     string
		triangle [3]PaintPoint
	}{
		{name: "horizontal collinear", triangle: [3]PaintPoint{{-2, 1}, {1, 1}, {4, 1}}},
		{name: "vertical collinear", triangle: [3]PaintPoint{{1, -2}, {1, 1}, {1, 4}}},
		{name: "repeated vertex", triangle: [3]PaintPoint{{-2, -2}, {-2, -2}, {4, 4}}},
		{name: "near zero area", triangle: [3]PaintPoint{{0, 0}, {3, 3}, {3, 3 - 1e-12}}},
	}
	for _, tc := range triangles {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 2, Height: 2},
				Items: []PaintCommand{{
					Kind:     PaintBorderCorner,
					Rect:     Rect{X: -2, Y: -2, Width: 6, Height: 6},
					ClipRect: Rect{X: 0.25, Y: 0.25, Width: 1.5, Height: 1.5},
					Color:    "rgba(0, 0, 255, 0.5)", BorderStyle: "solid",
					BorderTriangle: tc.triangle,
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Errorf("degenerate viewport-clipped triangle painted (%d,%d): %#v", x, y, got)
					}
				}
			}
		})
	}
}

func TestRasterizeBorderCornerViewportClippedCoverageIsInvariantToIntegerTranslation(t *testing.T) {
	vertices := [3]PaintPoint{
		{X: -1.25, Y: -0.5},
		{X: 3.5, Y: 0.25},
		{X: 0.5, Y: 3.75},
	}
	clip := Rect{X: 0.25, Y: 0.25, Width: 1.5, Height: 1.5}
	render := func(offset float64, viewportSize float64) *image.RGBA {
		t.Helper()
		triangle := vertices
		for i := range triangle {
			triangle[i].X += offset
			triangle[i].Y += offset
		}
		translatedClip := Rect{
			X: clip.X + offset, Y: clip.Y + offset,
			Width: clip.Width, Height: clip.Height,
		}
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: viewportSize, Height: viewportSize},
			Items: []PaintCommand{{
				Kind:     PaintBorderCorner,
				Rect:     Rect{X: -2 + offset, Y: -2 + offset, Width: 6, Height: 6},
				ClipRect: translatedClip,
				Color:    "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
				BorderTriangle: triangle,
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	base := render(0, 2)
	translated := render(1, 3)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got, want := translated.RGBAAt(x+1, y+1), base.RGBAAt(x, y); got != want {
				t.Errorf("integer translation changed coverage at base (%d,%d): translated = %#v, want %#v", x, y, got, want)
			}
		}
	}
}

func TestRasterizeBorderCornerViewportClippedCoverageIsInvariantToVertexWinding(t *testing.T) {
	vertices := [3]PaintPoint{
		{X: -1.25, Y: -0.5},
		{X: 3.5, Y: 0.25},
		{X: 0.5, Y: 3.75},
	}
	permutations := [][3]int{
		{0, 1, 2}, {0, 2, 1},
		{1, 0, 2}, {1, 2, 0},
		{2, 0, 1}, {2, 1, 0},
	}
	clip := Rect{X: 0.25, Y: 0.25, Width: 1.5, Height: 1.5}
	var reference []byte
	for i, order := range permutations {
		triangle := [3]PaintPoint{
			vertices[order[0]], vertices[order[1]], vertices[order[2]],
		}
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: 2, Height: 2},
			Items: []PaintCommand{{
				Kind:     PaintBorderCorner,
				Rect:     Rect{X: -2, Y: -2, Width: 6, Height: 6},
				ClipRect: clip,
				Color:    "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
				BorderTriangle: triangle,
			}},
		})
		if err != nil {
			t.Fatalf("permutation %v: %v", order, err)
		}
		if i == 0 {
			reference = append([]byte(nil), img.Pix...)
			continue
		}
		if !bytes.Equal(img.Pix, reference) {
			t.Errorf("viewport-clipped vertex permutation %v changed exact coverage or compositing", order)
		}
	}
}

func TestRasterizeBorderCornerCoverageIsInvariantToVertexWinding(t *testing.T) {
	vertices := [3]PaintPoint{
		{X: 0.25, Y: 0.25},
		{X: 3.75, Y: 0.75},
		{X: 1.25, Y: 3.75},
	}
	permutations := [][3]int{
		{0, 1, 2}, {0, 2, 1},
		{1, 0, 2}, {1, 2, 0},
		{2, 0, 1}, {2, 1, 0},
	}
	var reference []byte
	for i, order := range permutations {
		triangle := [3]PaintPoint{
			vertices[order[0]], vertices[order[1]], vertices[order[2]],
		}
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: 4, Height: 4},
			Items: []PaintCommand{{
				Kind:  PaintBorderCorner,
				Rect:  Rect{Width: 4, Height: 4},
				Color: "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
				BorderTriangle: triangle,
			}},
		})
		if err != nil {
			t.Fatalf("permutation %v: %v", order, err)
		}
		if i == 0 {
			reference = append([]byte(nil), img.Pix...)
			continue
		}
		if !bytes.Equal(img.Pix, reference) {
			t.Errorf("vertex permutation %v changed raster coverage or compositing", order)
		}
	}
}

func TestRasterizeBorderCornerClippedCoverageIsInvariantToVertexWinding(t *testing.T) {
	vertices := [3]PaintPoint{
		{X: 0.25, Y: 0.375},
		{X: 3.625, Y: 0.75},
		{X: 0.875, Y: 3.625},
	}
	clip := Rect{X: 0.375, Y: 0.25, Width: 2.75, Height: 3.125}
	permutations := [][3]int{
		{0, 1, 2}, {0, 2, 1},
		{1, 0, 2}, {1, 2, 0},
		{2, 0, 1}, {2, 1, 0},
	}
	var reference []byte
	for i, order := range permutations {
		triangle := [3]PaintPoint{
			vertices[order[0]], vertices[order[1]], vertices[order[2]],
		}
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: 4, Height: 4},
			Items: []PaintCommand{{
				Kind: PaintBorderCorner, Rect: Rect{Width: 4, Height: 4},
				ClipRect: clip, Color: "rgba(255, 0, 0, 0.5)",
				BorderStyle: "solid", BorderTriangle: triangle,
			}},
		})
		if err != nil {
			t.Fatalf("permutation %v: %v", order, err)
		}
		if i == 0 {
			reference = append([]byte(nil), img.Pix...)
			continue
		}
		if !bytes.Equal(img.Pix, reference) {
			t.Errorf("vertex permutation %v changed clipped triangle coverage or compositing", order)
		}
	}
}

func TestRasterizeBorderCornerCoverageAreaIsInvariantToQuarterTurnsAndMirroring(t *testing.T) {
	const size = 4
	vertices := [3]PaintPoint{
		{X: 0.2, Y: 0.3},
		{X: 3.4, Y: 0.6},
		{X: 0.9, Y: 3.4},
	}
	render := func(points [3]PaintPoint) *image.RGBA {
		t.Helper()
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: size, Height: size},
			Items: []PaintCommand{{
				Kind: PaintBorderCorner, Rect: Rect{Width: size, Height: size},
				Color: "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
				BorderTriangle: points,
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	coverageSum := func(img *image.RGBA) int {
		total := 0
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				total += int(img.RGBAAt(x, y).A)
			}
		}
		return total
	}
	transform := func(point PaintPoint, kind string) PaintPoint {
		switch kind {
		case "rotate 90":
			return PaintPoint{X: size - point.Y, Y: point.X}
		case "rotate 180":
			return PaintPoint{X: size - point.X, Y: size - point.Y}
		case "rotate 270":
			return PaintPoint{X: point.Y, Y: size - point.X}
		case "mirror horizontal":
			return PaintPoint{X: size - point.X, Y: point.Y}
		case "mirror vertical":
			return PaintPoint{X: point.X, Y: size - point.Y}
		default:
			panic("unknown transform")
		}
	}
	baseCoverage := coverageSum(render(vertices))
	for _, kind := range []string{"rotate 90", "rotate 180", "rotate 270", "mirror horizontal", "mirror vertical"} {
		t.Run(kind, func(t *testing.T) {
			var transformed [3]PaintPoint
			for i, point := range vertices {
				transformed[i] = transform(point, kind)
			}
			if got := coverageSum(render(transformed)); got != baseCoverage {
				t.Errorf("transformed triangle coverage sum = %d, want %d", got, baseCoverage)
			}
		})
	}
}

func TestRasterizeBorderCornerDegenerateTrianglesPaintNothing(t *testing.T) {
	triangles := []struct {
		name     string
		triangle [3]PaintPoint
	}{
		{
			name:     "horizontal collinear",
			triangle: [3]PaintPoint{{0, 1}, {2, 1}, {4, 1}},
		},
		{
			name:     "vertical collinear",
			triangle: [3]PaintPoint{{2, 0}, {2, 2}, {2, 4}},
		},
		{
			name:     "repeated vertices",
			triangle: [3]PaintPoint{{1, 1}, {1, 1}, {3, 3}},
		},
		{
			name:     "near zero area",
			triangle: [3]PaintPoint{{0, 0}, {3, 3}, {3, 3 + 1e-12}},
		},
	}
	for _, tc := range triangles {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 4, Height: 4},
				Items: []PaintCommand{{
					Kind:  PaintBorderCorner,
					Rect:  Rect{Width: 4, Height: 4},
					Color: "rgba(0, 0, 255, 0.5)", BorderStyle: "solid",
					BorderTriangle: tc.triangle,
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Errorf("degenerate triangle painted pixel (%d,%d): %#v", x, y, got)
					}
				}
			}
		})
	}
}

func TestRasterizeBorderCornerTransparentColorLeavesExistingPixels(t *testing.T) {
	for _, clip := range []Rect{{}, {X: 1, Y: 1, Width: 2, Height: 2}} {
		base := PaintCommand{Kind: PaintBackground, Rect: Rect{Width: 4, Height: 4}, Color: "blue"}
		list := &DisplayList{Viewport: Rect{Width: 4, Height: 4}, Items: []PaintCommand{base}}
		want, err := RasterizeDisplayList(list)
		if err != nil {
			t.Fatal(err)
		}
		list.Items = append(list.Items, PaintCommand{
			Kind: PaintBorderCorner, Rect: Rect{Width: 4, Height: 4},
			ClipRect: clip, Color: "rgba(255, 0, 0, 0)", BorderStyle: "solid",
			BorderTriangle: [3]PaintPoint{{0, 0}, {4, 0}, {0, 4}},
		})
		got, err := RasterizeDisplayList(list)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Errorf("transparent corner changed existing pixels with clip %#v", clip)
		}
	}
}

func TestRasterizeBorderCornerCompositesOverBackground(t *testing.T) {
	list := &DisplayList{
		Viewport: Rect{Width: 4, Height: 4},
		Items: []PaintCommand{
			{Kind: PaintBackground, Rect: Rect{Width: 4, Height: 4}, Color: "blue"},
			{Kind: PaintBorderCorner, Rect: Rect{Width: 4, Height: 4},
				Color: "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
				BorderTriangle: [3]PaintPoint{{0, 0}, {4, 0}, {0, 4}}},
		},
	}
	img, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(0, 0); got != (color.RGBA{R: 128, B: 127, A: 255}) {
		t.Errorf("covered pixel = %#v", got)
	}
	if got := img.RGBAAt(3, 3); got != (color.RGBA{B: 255, A: 255}) {
		t.Errorf("uncovered pixel = %#v", got)
	}
}

func TestRasterizeBorderCornerFractionalCoverageCompositesOverBackground(t *testing.T) {
	list := &DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{
			{Kind: PaintBackground, Rect: Rect{Width: 2, Height: 2}, Color: "blue"},
			{Kind: PaintBorderCorner, Rect: Rect{Width: 2, Height: 2},
				Color: "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
				BorderTriangle: [3]PaintPoint{{0.25, 0}, {1.25, 0}, {0.25, 1}}},
		},
	}
	img, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	// Six of sixteen subpixel samples are inside the first pixel.
	if got := img.RGBAAt(0, 0); got != (color.RGBA{R: 48, B: 207, A: 255}) {
		t.Errorf("partially covered pixel = %#v", got)
	}
	if got := img.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Errorf("uncovered pixel = %#v", got)
	}
}

func TestRasterizeBorderCornerSharedFractionalEdgeCompositesOnce(t *testing.T) {
	// The shared diagonal passes through subpixel samples. Reversing the
	// triangle order must not change the result for identical source colors.
	a := PaintCommand{Kind: PaintBorderCorner, Rect: Rect{Width: 2, Height: 2},
		Color: "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
		BorderTriangle: [3]PaintPoint{{0.25, 0.25}, {1.75, 0.25}, {1.75, 1.75}}}
	b := a
	b.BorderTriangle = [3]PaintPoint{{0.25, 0.25}, {1.75, 1.75}, {0.25, 1.75}}
	render := func(first, second PaintCommand) *image.RGBA {
		t.Helper()
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: 2, Height: 2},
			Items:    []PaintCommand{first, second},
		})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	ab, ba := render(a, b), render(b, a)
	if !bytes.Equal(ab.Pix, ba.Pix) {
		t.Error("shared fractional edge depends on command order")
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := ab.RGBAAt(x, y); got.A > 192 {
				t.Errorf("shared edge coverage exceeded two complementary half-pixel composites at (%d,%d): %#v", x, y, got)
			}
		}
	}
}

func TestRasterizeBorderCornerSharedFractionalEdgeRespectsClipAndCommandOrder(t *testing.T) {
	a := PaintCommand{
		Kind: PaintBorderCorner, Rect: Rect{Width: 3, Height: 3},
		ClipRect: Rect{X: 0.375, Y: 0.375, Width: 1, Height: 1},
		Color:    "rgba(255, 0, 0, 0.5)", BorderStyle: "solid",
		BorderTriangle: [3]PaintPoint{{0.25, 0.25}, {1.75, 0.25}, {1.75, 1.75}},
	}
	b := a
	b.BorderTriangle = [3]PaintPoint{{0.25, 0.25}, {1.75, 1.75}, {0.25, 1.75}}
	render := func(first, second PaintCommand) *image.RGBA {
		t.Helper()
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: 3, Height: 3},
			Items:    []PaintCommand{first, second},
		})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	ab, ba := render(a, b), render(b, a)
	if !bytes.Equal(ab.Pix, ba.Pix) {
		t.Fatal("clipped shared fractional edge depends on command order")
	}
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			got := ab.RGBAAt(x, y)
			if x == 2 || y == 2 {
				if got.A != 0 {
					t.Errorf("corner paint escaped fractional clip at (%d,%d): %#v", x, y, got)
				}
				continue
			}
			if got.A == 0 {
				t.Errorf("fractional clip should cover pixel (%d,%d)", x, y)
			}
			if got.A > 192 {
				t.Errorf("clipped shared-edge alpha exceeded bounded coverage at (%d,%d): %#v", x, y, got)
			}
		}
	}
}

func TestRasterizeBorderCornerFractionalClipUsesSubpixelCoverage(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{{
			Kind: PaintBorderCorner, Rect: Rect{Width: 4, Height: 4},
			ClipRect: Rect{X: 0.5, Y: 0.5, Width: 1, Height: 1},
			Color:    "red", BorderStyle: "solid",
			BorderTriangle: [3]PaintPoint{{0, 0}, {4, 0}, {0, 4}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// The clip occupies four of the sixteen samples in each touched pixel.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := img.RGBAAt(x, y); got != (color.RGBA{R: 64, A: 64}) {
				t.Errorf("fractionally clipped pixel (%d,%d) = %#v, want quarter coverage", x, y, got)
			}
		}
	}
}

func TestRasterizeBorderCornerFractionalClipHonorsHalfOpenEdges(t *testing.T) {
	clips := []struct {
		name string
		clip Rect
	}{
		{name: "horizontal half pixel", clip: Rect{X: 0.25, Y: 0, Width: 0.5, Height: 1}},
		{name: "vertical half pixel", clip: Rect{X: 0, Y: 0.25, Width: 1, Height: 0.5}},
	}
	for _, tc := range clips {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 2, Height: 2},
				Items: []PaintCommand{{
					Kind: PaintBorderCorner, Rect: Rect{Width: 4, Height: 4},
					ClipRect: tc.clip, Color: "red", BorderStyle: "solid",
					BorderTriangle: [3]PaintPoint{{0, 0}, {4, 0}, {0, 4}},
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			want := color.RGBA{R: 128, A: 128}
			if got := img.RGBAAt(0, 0); got != want {
				t.Errorf("partially clipped pixel = %#v, want %#v", got, want)
			}
			for _, point := range [][2]int{{1, 0}, {0, 1}, {1, 1}} {
				if got := img.RGBAAt(point[0], point[1]); got.A != 0 {
					t.Errorf("fractional clip escaped into (%d,%d): %#v", point[0], point[1], got)
				}
			}
		})
	}
}

func TestRasterizeBorderCornerFractionalClipUsesHalfOpenSampleBoundaries(t *testing.T) {
	// The 4×4 sample centers in one pixel are .125, .375, .625, and .875.
	// A clip ending at .625 must exclude samples exactly on its right/bottom
	// edges, while including samples exactly on its left/top edges.
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 1, Height: 1},
		Items: []PaintCommand{{
			Kind: PaintBorderCorner, Rect: Rect{Width: 2, Height: 2},
			ClipRect: Rect{X: 0.125, Y: 0.125, Width: 0.5, Height: 0.5},
			Color:    "red", BorderStyle: "solid",
			BorderTriangle: [3]PaintPoint{{0, 0}, {2, 0}, {0, 2}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Exactly four samples (.125/.375 on both axes) lie in the half-open clip.
	if got := img.RGBAAt(0, 0); got != (color.RGBA{R: 64, A: 64}) {
		t.Fatalf("half-open sample coverage = %#v, want 4/16 coverage", got)
	}
}

func TestRasterizeSolidBorderUsesFractionalGeometryCoverage(t *testing.T) {
	cases := []struct {
		name string
		rect Rect
		clip Rect
		want color.RGBA
	}{
		{name: "half-pixel strip", rect: Rect{Width: 0.5, Height: 1}, want: color.RGBA{R: 128, A: 128}},
		{name: "fractional clip", rect: Rect{Width: 1, Height: 1}, clip: Rect{X: 0.25, Y: 0, Width: 0.5, Height: 1}, want: color.RGBA{R: 128, A: 128}},
		{name: "quarter-pixel area", rect: Rect{X: 0.25, Y: 0.25, Width: 0.5, Height: 0.5}, want: color.RGBA{R: 64, A: 64}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 2, Height: 2},
				Items: []PaintCommand{{
					Kind: PaintBorder, Rect: tc.rect, ClipRect: tc.clip,
					Color: "red", BorderStyle: "solid",
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(0, 0); got != tc.want {
				t.Fatalf("fractional solid border pixel = %#v, want %#v", got, tc.want)
			}
			if got := img.RGBAAt(1, 0); got.A != 0 {
				t.Fatalf("fractional solid border escaped into adjacent pixel: %#v", got)
			}
		})
	}
}

func TestRasterizeDashedAndDottedBordersUseFractionalCoverage(t *testing.T) {
	cases := []struct {
		name  string
		style string
		rect  Rect
		side  string
		want  color.RGBA
	}{
		{name: "dashed half-pixel strip", style: "dashed", rect: Rect{Width: 0.5, Height: 1}, side: "top", want: color.RGBA{R: 128, A: 128}},
		{name: "dotted half-pixel strip", style: "dotted", rect: Rect{Width: 0.5, Height: 1}, side: "top", want: color.RGBA{R: 96, A: 96}},
		{name: "dashed fractional clip", style: "dashed", rect: Rect{Width: 1, Height: 1}, side: "top", want: color.RGBA{R: 128, A: 128}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clip := Rect{}
			if tc.name == "dashed fractional clip" {
				clip = Rect{X: 0.25, Y: 0, Width: 0.5, Height: 1}
			}
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 2, Height: 2},
				Items: []PaintCommand{{
					Kind: PaintBorder, Rect: tc.rect, ClipRect: clip,
					BorderSide: tc.side, BorderStyle: tc.style, Color: "red",
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(0, 0); got != tc.want {
				t.Fatalf("fractional %s pixel = %#v, want %#v", tc.style, got, tc.want)
			}
			if got := img.RGBAAt(1, 0); got.A != 0 {
				t.Fatalf("fractional %s border escaped into adjacent pixel: %#v", tc.style, got)
			}
		})
	}
}

func TestRasterizeDoubleAndBevelBordersUseFractionalCoverage(t *testing.T) {
	for _, style := range []string{"double", "groove", "ridge", "inset", "outset"} {
		t.Run(style, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 2, Height: 2},
				Items: []PaintCommand{{
					Kind: PaintBorder, Rect: Rect{Width: 4, Height: 4},
					ClipRect:   Rect{X: 0.25, Y: 0, Width: 0.5, Height: 1},
					BorderSide: "top", BorderStyle: style, Color: "#808080",
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(0, 0); got.A != 128 {
				t.Fatalf("%s fractional clip alpha = %d, want 128", style, got.A)
			}
			if got := img.RGBAAt(1, 0); got.A != 0 {
				t.Fatalf("%s border escaped clip: %#v", style, got)
			}
		})
	}
}

func TestRasterizeFractionalDoubleAndBevelBordersUseExactShadeCoverage(t *testing.T) {
	cases := []struct {
		name  string
		style string
		side  string
		want  color.RGBA
	}{
		{name: "double top", style: "double", side: "top", want: color.RGBA{R: 64, G: 64, B: 64, A: 128}},
		{name: "double left", style: "double", side: "left", want: color.RGBA{R: 64, G: 64, B: 64, A: 128}},
		{name: "groove top dark half", style: "groove", side: "top", want: color.RGBA{R: 42, G: 42, B: 42, A: 128}},
		{name: "groove bottom light half", style: "groove", side: "bottom", want: color.RGBA{R: 87, G: 87, B: 87, A: 128}},
		{name: "ridge top light half", style: "ridge", side: "top", want: color.RGBA{R: 87, G: 87, B: 87, A: 128}},
		{name: "ridge bottom dark half", style: "ridge", side: "bottom", want: color.RGBA{R: 42, G: 42, B: 42, A: 128}},
		{name: "inset top", style: "inset", side: "top", want: color.RGBA{R: 42, G: 42, B: 42, A: 128}},
		{name: "inset left", style: "inset", side: "left", want: color.RGBA{R: 42, G: 42, B: 42, A: 128}},
		{name: "outset top", style: "outset", side: "top", want: color.RGBA{R: 87, G: 87, B: 87, A: 128}},
		{name: "outset left", style: "outset", side: "left", want: color.RGBA{R: 87, G: 87, B: 87, A: 128}},
		{name: "double bottom", style: "double", side: "bottom", want: color.RGBA{R: 64, G: 64, B: 64, A: 128}},
		{name: "double right", style: "double", side: "right", want: color.RGBA{R: 64, G: 64, B: 64, A: 128}},
		{name: "groove left", style: "groove", side: "left", want: color.RGBA{R: 42, G: 42, B: 42, A: 128}},
		{name: "groove right", style: "groove", side: "right", want: color.RGBA{R: 87, G: 87, B: 87, A: 128}},
		{name: "ridge left", style: "ridge", side: "left", want: color.RGBA{R: 87, G: 87, B: 87, A: 128}},
		{name: "ridge right", style: "ridge", side: "right", want: color.RGBA{R: 42, G: 42, B: 42, A: 128}},
		{name: "inset bottom", style: "inset", side: "bottom", want: color.RGBA{R: 87, G: 87, B: 87, A: 128}},
		{name: "inset right", style: "inset", side: "right", want: color.RGBA{R: 87, G: 87, B: 87, A: 128}},
		{name: "outset bottom", style: "outset", side: "bottom", want: color.RGBA{R: 42, G: 42, B: 42, A: 128}},
		{name: "outset right", style: "outset", side: "right", want: color.RGBA{R: 42, G: 42, B: 42, A: 128}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clip := Rect{X: 0.25, Y: 0, Width: 0.5, Height: 1}
			if tc.side == "left" || tc.side == "right" {
				clip = Rect{X: 0, Y: 0.25, Width: 1, Height: 0.5}
			}
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 1, Height: 1},
				Items: []PaintCommand{{
					Kind: PaintBorder, Rect: Rect{Width: 4, Height: 4},
					ClipRect: clip, BorderSide: tc.side, BorderStyle: tc.style, Color: "#808080",
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(0, 0); got != tc.want {
				t.Fatalf("fractional %s pixel = %#v, want exact shade/coverage %#v", tc.name, got, tc.want)
			}
		})
	}
}

func TestRasterizeFractionalDashedAndDottedBordersRespectPatternPhase(t *testing.T) {
	cases := []struct {
		name  string
		style string
		clip  Rect
		want  color.RGBA
	}{
		{name: "dashed fractional mark coverage", style: "dashed", clip: Rect{X: 2.75, Y: 0, Width: 0.25, Height: 1}, want: color.RGBA{R: 64, A: 64}},
		{name: "dashed fractional gap", style: "dashed", clip: Rect{X: 3.25, Y: 0, Width: 0.5, Height: 1}, want: color.RGBA{}},
		{name: "dotted fractional mark coverage", style: "dotted", clip: Rect{X: 2.75, Y: 0, Width: 0.25, Height: 1}, want: color.RGBA{R: 32, A: 32}},
		{name: "dotted fractional gap", style: "dotted", clip: Rect{X: 3.25, Y: 0, Width: 0.5, Height: 1}, want: color.RGBA{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 5, Height: 1},
				Items: []PaintCommand{{
					Kind: PaintBorder, Rect: Rect{Width: 8, Height: 1},
					ClipRect: tc.clip, BorderSide: "top", BorderStyle: tc.style, Color: "red",
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(2, 0); got != tc.want {
				t.Fatalf("fractional %s pattern pixel = %#v, want %#v", tc.name, got, tc.want)
			}
			if got := img.RGBAAt(3, 0); got.A != 0 {
				t.Fatalf("fractional %s pattern escaped clip: %#v", tc.name, got)
			}
		})
	}
}

func TestRasterizeHorizontalFractionalDashedAndDottedBordersRespectPatternPhase(t *testing.T) {
	for _, side := range []string{"top", "bottom"} {
		for _, style := range []string{"dashed", "dotted"} {
			t.Run(side+"/"+style+"/mark", func(t *testing.T) {
				img, err := RasterizeDisplayList(&DisplayList{
					Viewport: Rect{Width: 5, Height: 1},
					Items: []PaintCommand{{
						Kind: PaintBorder, Rect: Rect{X: -1, Width: 8, Height: 1},
						ClipRect:   Rect{X: 1.75, Y: 0, Width: 0.25, Height: 1},
						BorderSide: side, BorderStyle: style, Color: "red",
					}},
				})
				if err != nil {
					t.Fatal(err)
				}
				want := color.RGBA{R: 64, A: 64}
				if style == "dotted" {
					want = color.RGBA{R: 32, A: 32}
				}
				if got := img.RGBAAt(1, 0); got != want {
					t.Fatalf("%s fractional %s mark = %#v, want %#v", side, style, got, want)
				}
			})
			t.Run(side+"/"+style+"/gap", func(t *testing.T) {
				img, err := RasterizeDisplayList(&DisplayList{
					Viewport: Rect{Width: 5, Height: 1},
					Items: []PaintCommand{{
						Kind: PaintBorder, Rect: Rect{X: -1, Width: 8, Height: 1},
						ClipRect:   Rect{X: 2.25, Y: 0, Width: 0.25, Height: 1},
						BorderSide: side, BorderStyle: style, Color: "red",
					}},
				})
				if err != nil {
					t.Fatal(err)
				}
				if got := img.RGBAAt(2, 0); got.A != 0 {
					t.Fatalf("%s fractional %s gap was painted: %#v", side, style, got)
				}
			})
		}
	}
}

func TestRasterizeVerticalFractionalDashedAndDottedBordersRespectPatternPhase(t *testing.T) {
	for _, side := range []string{"left", "right"} {
		for _, style := range []string{"dashed", "dotted"} {
			t.Run(side+"/"+style+"/mark", func(t *testing.T) {
				img, err := RasterizeDisplayList(&DisplayList{
					Viewport: Rect{Width: 1, Height: 5},
					Items: []PaintCommand{{
						Kind: PaintBorder, Rect: Rect{Y: -1, Width: 1, Height: 8},
						ClipRect:   Rect{X: 0, Y: 1.75, Width: 1, Height: 0.25},
						BorderSide: side, BorderStyle: style, Color: "red",
					}},
				})
				if err != nil {
					t.Fatal(err)
				}
				want := color.RGBA{R: 64, A: 64}
				if style == "dotted" {
					want = color.RGBA{R: 32, A: 32}
				}
				if got := img.RGBAAt(0, 1); got != want {
					t.Fatalf("vertical fractional %s %s mark = %#v, want %#v", side, style, got, want)
				}
				if got := img.RGBAAt(0, 2); got.A != 0 {
					t.Fatalf("vertical fractional %s %s escaped mark clip: %#v", side, style, got)
				}
			})
			t.Run(side+"/"+style+"/gap", func(t *testing.T) {
				img, err := RasterizeDisplayList(&DisplayList{
					Viewport: Rect{Width: 1, Height: 5},
					Items: []PaintCommand{{
						Kind: PaintBorder, Rect: Rect{Y: -1, Width: 1, Height: 8},
						ClipRect:   Rect{X: 0, Y: 2.25, Width: 1, Height: 0.25},
						BorderSide: side, BorderStyle: style, Color: "red",
					}},
				})
				if err != nil {
					t.Fatal(err)
				}
				if got := img.RGBAAt(0, 2); got.A != 0 {
					t.Fatalf("vertical fractional %s %s gap was painted: %#v", side, style, got)
				}
			})
		}
	}
}

func TestRasterizeFractionalDottedBordersUseCircularDotCoverage(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 4, Height: 3},
		Items: []PaintCommand{{
			Kind: PaintBorder, Rect: Rect{Y: 0.25, Width: 4, Height: 2},
			BorderSide: "top", BorderStyle: "dotted", Color: "red",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// With a 2px border, the dot radius is 1px. Nine of the 16
	// samples in pixel (0,0) fall inside the circle and border strip.
	if got, want := img.RGBAAt(0, 0), (color.RGBA{R: 143, A: 143}); got != want {
		t.Fatalf("fractional dotted circular coverage = %#v, want %#v", got, want)
	}
}

func TestRasterizeFractionalDottedBordersRespectFractionalThickness(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 4, Height: 3},
		Items: []PaintCommand{{
			Kind:       PaintBorder,
			Rect:       Rect{Y: 0.25, Width: 4, Height: 1.5},
			ClipRect:   Rect{X: 0, Y: 0.25, Width: 1, Height: 1.5},
			BorderSide: "top", BorderStyle: "dotted", Color: "red",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// A 1.5px border has a 0.75px dot radius. Eleven of the 16
	// subpixel samples in the clipped first pixel lie inside the circle.
	if got, want := img.RGBAAt(0, 0), (color.RGBA{R: 175, A: 175}); got != want {
		t.Fatalf("fractional-thickness dotted coverage = %#v, want %#v", got, want)
	}
	if got := img.RGBAAt(1, 0); got.A != 0 {
		t.Fatalf("dotted border escaped fractional clip: %#v", got)
	}
}

func TestRasterizeFractionalDashedAndDottedBordersAreSymmetricAcrossOppositeSides(t *testing.T) {
	render := func(rect, clip Rect, side, style, cssColor string) *image.RGBA {
		t.Helper()
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: 6, Height: 6},
			Items:    []PaintCommand{{Kind: PaintBorder, Rect: rect, ClipRect: clip, BorderSide: side, BorderStyle: style, Color: cssColor}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	assertSame := func(name string, a, b *image.RGBA) {
		t.Helper()
		for y := 0; y < 6; y++ {
			for x := 0; x < 6; x++ {
				if got, want := a.RGBAAt(x, y), b.RGBAAt(x, y); got != want {
					t.Errorf("%s pixel (%d,%d) = %#v, opposite side = %#v", name, x, y, got, want)
				}
			}
		}
	}

	for _, style := range []string{"dashed", "dotted"} {
		for _, fixture := range []struct {
			name  string
			clip  Rect
			color string
		}{
			{name: "opaque-unclipped", color: "red"},
			{name: "translucent-fractional-clip", clip: Rect{X: 0.75, Y: 0.5, Width: 3.25, Height: 1.25}, color: "rgba(255, 0, 0, 0.5)"},
		} {
			t.Run(style+"/"+fixture.name+"/horizontal", func(t *testing.T) {
				rect := Rect{X: 0.25, Y: 0.25, Width: 4, Height: 2}
				assertSame(style+" horizontal symmetry", render(rect, fixture.clip, "top", style, fixture.color), render(rect, fixture.clip, "bottom", style, fixture.color))
			})
			t.Run(style+"/"+fixture.name+"/vertical", func(t *testing.T) {
				rect := Rect{X: 0.25, Y: 0.25, Width: 2, Height: 4}
				clip := fixture.clip
				if fixture.name == "translucent-fractional-clip" {
					clip = Rect{X: 0.5, Y: 0.75, Width: 1.25, Height: 3.25}
				}
				assertSame(style+" vertical symmetry", render(rect, clip, "left", style, fixture.color), render(rect, clip, "right", style, fixture.color))
			})
		}
	}
}

func TestRasterizeFractionalDashedBordersRespectFractionalThickness(t *testing.T) {
	cases := []struct {
		name string
		rect Rect
		clip Rect
		side string
		want color.RGBA
	}{
		{name: "half-pixel horizontal", rect: Rect{Y: 0.25, Width: 4, Height: 0.5}, clip: Rect{X: 0, Y: 0.25, Width: 1, Height: 0.5}, side: "top", want: color.RGBA{R: 128, A: 128}},
		{name: "one-and-a-half-pixel horizontal", rect: Rect{Y: 0.25, Width: 4, Height: 1.5}, clip: Rect{X: 0, Y: 0.25, Width: 1, Height: 1.5}, side: "bottom", want: color.RGBA{R: 191, A: 191}},
		{name: "half-pixel vertical", rect: Rect{X: 0.25, Width: 0.5, Height: 4}, clip: Rect{X: 0.25, Y: 0, Width: 0.5, Height: 1}, side: "left", want: color.RGBA{R: 128, A: 128}},
		{name: "one-and-a-half-pixel vertical", rect: Rect{X: 0.25, Width: 1.5, Height: 4}, clip: Rect{X: 0.25, Y: 0, Width: 1.5, Height: 1}, side: "right", want: color.RGBA{R: 191, A: 191}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RasterizeDisplayList(&DisplayList{
				Viewport: Rect{Width: 4, Height: 4},
				Items:    []PaintCommand{{Kind: PaintBorder, Rect: tc.rect, ClipRect: tc.clip, BorderSide: tc.side, BorderStyle: "dashed", Color: "red"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(0, 0); got != tc.want {
				t.Fatalf("fractional-thickness dashed coverage = %#v, want %#v", got, tc.want)
			}
			if tc.side == "top" || tc.side == "bottom" {
				if got := img.RGBAAt(1, 0); got.A != 0 {
					t.Fatalf("horizontal dashed border escaped clip: %#v", got)
				}
			} else if got := img.RGBAAt(0, 1); got.A != 0 {
				t.Fatalf("vertical dashed border escaped clip: %#v", got)
			}
		})
	}
}

func TestRasterizeFractionalDottedThicknessIsSymmetricAcrossOppositeSides(t *testing.T) {
	render := func(rect, clip Rect, side string) *image.RGBA {
		t.Helper()
		img, err := RasterizeDisplayList(&DisplayList{
			Viewport: Rect{Width: 6, Height: 6},
			Items:    []PaintCommand{{Kind: PaintBorder, Rect: rect, ClipRect: clip, BorderSide: side, BorderStyle: "dotted", Color: "red"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	assertSame := func(name string, a, b *image.RGBA) {
		t.Helper()
		for y := 0; y < 6; y++ {
			for x := 0; x < 6; x++ {
				if got, want := a.RGBAAt(x, y), b.RGBAAt(x, y); got != want {
					t.Errorf("%s pixel (%d,%d) = %#v, opposite side = %#v", name, x, y, got, want)
				}
			}
		}
	}
	for _, thickness := range []float64{0.5, 1.5} {
		t.Run(fmt.Sprintf("thickness-%g/horizontal", thickness), func(t *testing.T) {
			rect := Rect{X: 0.25, Y: 0.25, Width: 4, Height: thickness}
			clip := Rect{X: 0.5, Y: 0.25, Width: 3.5, Height: thickness}
			assertSame("dotted horizontal symmetry", render(rect, clip, "top"), render(rect, clip, "bottom"))
		})
		t.Run(fmt.Sprintf("thickness-%g/vertical", thickness), func(t *testing.T) {
			rect := Rect{X: 0.25, Y: 0.25, Width: thickness, Height: 4}
			clip := Rect{X: 0.25, Y: 0.5, Width: thickness, Height: 3.5}
			assertSame("dotted vertical symmetry", render(rect, clip, "left"), render(rect, clip, "right"))
		})
	}
}

func TestRasterizeFractionalDottedBorderCompositesCoverageOverBackground(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 4, Height: 3},
		Items: []PaintCommand{
			{Kind: PaintBackground, Rect: Rect{Width: 4, Height: 3}, Color: "blue"},
			{Kind: PaintBorder, Rect: Rect{Y: 0.25, Width: 4, Height: 2},
				BorderSide: "top", BorderStyle: "dotted", Color: "rgba(255, 0, 0, 0.5)"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Nine of sixteen samples are covered. Half-alpha red therefore
	// contributes 72 premultiplied red/alpha units over opaque blue.
	if got, want := img.RGBAAt(0, 0), (color.RGBA{R: 72, B: 183, A: 255}); got != want {
		t.Fatalf("fractional dotted composite = %#v, want %#v", got, want)
	}
	if got, want := img.RGBAAt(3, 2), (color.RGBA{B: 255, A: 255}); got != want {
		t.Fatalf("uncovered background pixel = %#v, want %#v", got, want)
	}
}

func TestRasterizeFractionalDashedBorderCompositesCoverageOverBackground(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 4, Height: 3},
		Items: []PaintCommand{
			{Kind: PaintBackground, Rect: Rect{Width: 4, Height: 3}, Color: "blue"},
			{Kind: PaintBorder, Rect: Rect{Y: 0.25, Width: 4, Height: 2},
				BorderSide: "top", BorderStyle: "dashed", Color: "rgba(255, 0, 0, 0.5)"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// The top strip covers twelve of sixteen samples in the first pixel.
	// Half-alpha red contributes 96 premultiplied red units over blue.
	if got, want := img.RGBAAt(0, 0), (color.RGBA{R: 96, B: 159, A: 255}); got != want {
		t.Fatalf("fractional dashed composite = %#v, want %#v", got, want)
	}
	// The last row still intersects the strip over one quarter of its area.
	// Four of sixteen samples contribute half-alpha red over the blue background.
	if got, want := img.RGBAAt(3, 2), (color.RGBA{R: 32, B: 223, A: 255}); got != want {
		t.Fatalf("fractional dashed edge composite = %#v, want %#v", got, want)
	}
}

func TestRasterizeFractionalClippedDashedBorderCompositesCoverageOverBackground(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 4, Height: 3},
		Items: []PaintCommand{
			{Kind: PaintBackground, Rect: Rect{Width: 4, Height: 3}, Color: "blue"},
			{Kind: PaintBorder, Rect: Rect{Y: 0.25, Width: 4, Height: 2},
				ClipRect:   Rect{X: 0.25, Y: 0.25, Width: 0.5, Height: 0.5},
				BorderSide: "top", BorderStyle: "dashed", Color: "rgba(255, 0, 0, 0.5)"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	// The fractional clip admits four of sixteen samples in pixel (0,0).
	// Half-alpha red therefore contributes 32 premultiplied red units.
	if got, want := img.RGBAAt(0, 0), (color.RGBA{R: 32, B: 223, A: 255}); got != want {
		t.Fatalf("fractional clipped dashed composite = %#v, want %#v", got, want)
	}
	for _, point := range []image.Point{{X: 1, Y: 0}, {X: 0, Y: 1}, {X: 3, Y: 2}} {
		if got, want := img.RGBAAt(point.X, point.Y), (color.RGBA{B: 255, A: 255}); got != want {
			t.Errorf("pixel %v outside fractional clip = %#v, want untouched background %#v", point, got, want)
		}
	}
}

func TestRasterTriangleTopLeftCoverageSurvivesExtremeCoordinateScales(t *testing.T) {
	for _, tc := range []struct {
		name  string
		scale float64
	}{
		{name: "very large", scale: 1e160},
		{name: "very small", scale: 1e-200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.scale
			a := PaintPoint{X: 0, Y: 0}
			b := PaintPoint{X: 4 * s, Y: 0}
			c := PaintPoint{X: 0, Y: 4 * s}
			p := PaintPoint{X: s, Y: s}
			if edge := rasterTriangleEdge(a, b, p.X, p.Y); !(edge > 0) {
				t.Fatalf("interior edge value = %g, want positive at scale %g", edge, s)
			}
			if !rasterTriangleContainsTopLeft(a, b, c, p.X, p.Y) {
				t.Fatalf("interior point %v was excluded at scale %g", p, s)
			}
			if reverse := rasterTriangleEdge(b, a, p.X, p.Y); reverse != -rasterTriangleEdge(a, b, p.X, p.Y) {
				t.Fatalf("reversed edge value = %g, want exact opposite", reverse)
			}
		})
	}
}

func TestRasterTriangleClippedPixelAreaIsInvariantToLargeIntegerTranslation(t *testing.T) {
	baseTriangle := [3]PaintPoint{
		{X: 0.125, Y: 0.125},
		{X: 1.875, Y: 0.125},
		{X: 0.125, Y: 1.875},
	}
	baseClip := Rect{X: 0.25, Y: 0.25, Width: 1.25, Height: 1.25}
	baseArea := rasterTrianglePixelIntersectionArea(
		baseTriangle[0], baseTriangle[1], baseTriangle[2],
		0, 0, baseClip, true,
	)
	const offset = float64(1 << 40)
	translatedTriangle := baseTriangle
	for i := range translatedTriangle {
		translatedTriangle[i].X += offset
		translatedTriangle[i].Y += offset
	}
	translatedClip := Rect{
		X: baseClip.X + offset, Y: baseClip.Y + offset,
		Width: baseClip.Width, Height: baseClip.Height,
	}
	translatedArea := rasterTrianglePixelIntersectionArea(
		translatedTriangle[0], translatedTriangle[1], translatedTriangle[2],
		int(offset), int(offset), translatedClip, true,
	)
	if math.Abs(translatedArea-baseArea) > 1e-9 {
		t.Fatalf("large-translation clipped area = %.12f, want origin area %.12f", translatedArea, baseArea)
	}
}

func TestRasterTriangleClippedPolygonTranslationPreservesLocalIntersections(t *testing.T) {
	base := []PaintPoint{
		{X: -0.75, Y: 0.25},
		{X: 2.5, Y: -0.5},
		{X: 3.25, Y: 2.75},
		{X: -0.25, Y: 3.5},
	}
	const offset = float64(1 << 40)
	clipAtOrigin := clipRasterPolygonAxis(base, 0, 0.25, true)
	clipAtOrigin = clipRasterPolygonAxis(clipAtOrigin, 1, 0.5, true)
	translated := make([]PaintPoint, len(base))
	for i, point := range base {
		translated[i] = PaintPoint{X: point.X + offset, Y: point.Y + offset}
	}
	clipTranslated := clipRasterPolygonAxis(translated, 0, offset+0.25, true)
	clipTranslated = clipRasterPolygonAxis(clipTranslated, 1, offset+0.5, true)
	if len(clipTranslated) != len(clipAtOrigin) {
		t.Fatalf("translated clipping produced %d vertices, want %d: %v", len(clipTranslated), len(clipAtOrigin), clipTranslated)
	}
	for i, point := range clipTranslated {
		local := PaintPoint{X: point.X - offset, Y: point.Y - offset}
		want := clipAtOrigin[i]
		if math.Abs(local.X-want.X) > 1e-3 || math.Abs(local.Y-want.Y) > 1e-3 {
			t.Errorf("translated vertex %d = %+v (local %+v), want %+v", i, point, local, want)
		}
	}
}

func TestRasterTriangleEdgePreservesExactCollinearZeroAtOrdinaryScale(t *testing.T) {
	// This point lies exactly on the diagonal. A zero determinant is a
	// meaningful top-left tie, not evidence of numeric underflow.
	a := PaintPoint{X: 0.25, Y: 1}
	b := PaintPoint{X: 1.25, Y: 0}
	p := PaintPoint{X: 0.375, Y: 0.875}
	if got := rasterTriangleEdge(a, b, p.X, p.Y); got != 0 {
		t.Fatalf("collinear edge value = %g, want exact zero", got)
	}
	if rasterTriangleContainsTopLeft(
		PaintPoint{X: 0.25, Y: 0},
		PaintPoint{X: 1.25, Y: 0},
		PaintPoint{X: 0.25, Y: 1},
		p.X, p.Y,
	) {
		t.Fatal("point on the non-top-left diagonal was included")
	}
}

func TestRasterTriangleTopLeftExcludesAllExactHypotenuseSamples(t *testing.T) {
	a := PaintPoint{X: 0.25, Y: 0}
	b := PaintPoint{X: 1.25, Y: 0}
	c := PaintPoint{X: 0.25, Y: 1}
	for _, point := range []PaintPoint{
		{X: 0.375, Y: 0.875},
		{X: 0.625, Y: 0.625},
		{X: 0.875, Y: 0.375},
	} {
		if rasterTriangleContainsTopLeft(a, b, c, point.X, point.Y) {
			t.Errorf("non-top-left hypotenuse sample %+v was included", point)
		}
	}
}

func TestRasterTriangleEdgeExactSignAtExtremeScale(t *testing.T) {
	s := 1e160
	a := PaintPoint{X: 0, Y: 0}
	b := PaintPoint{X: 4 * s, Y: 0}
	c := PaintPoint{X: 0, Y: 4 * s}
	p := PaintPoint{X: s, Y: s}
	for _, edge := range [][2]PaintPoint{{a, b}, {b, c}, {c, a}} {
		if got := rasterTriangleEdge(edge[0], edge[1], p.X, p.Y); !(got > 0) {
			t.Errorf("interior point has non-positive edge value %g for edge %+v", got, edge)
		}
	}
	if !rasterTriangleContainsTopLeft(a, b, c, p.X, p.Y) {
		t.Fatal("interior point was excluded at extreme coordinate scale")
	}
}

func TestClipRasterPolygonAxisKeepsRepeatedExtremeClipsFinite(t *testing.T) {
	const extent = 1e308
	const boundary = 1e307
	polygon := []PaintPoint{
		{X: -extent, Y: -extent},
		{X: extent, Y: -extent},
		{X: extent, Y: extent},
		{X: -extent, Y: extent},
	}
	clips := []struct {
		axis        int
		boundary    float64
		keepGreater bool
	}{
		{axis: 0, boundary: -boundary, keepGreater: true},
		{axis: 0, boundary: boundary, keepGreater: false},
		{axis: 1, boundary: -boundary, keepGreater: true},
		{axis: 1, boundary: boundary, keepGreater: false},
	}
	for _, clip := range clips {
		polygon = clipRasterPolygonAxis(polygon, clip.axis, clip.boundary, clip.keepGreater)
	}
	if len(polygon) != 4 {
		t.Fatalf("four-plane clipping produced %d vertices, want 4: %+v", len(polygon), polygon)
	}
	for i, point := range polygon {
		if math.IsNaN(point.X) || math.IsInf(point.X, 0) ||
			math.IsNaN(point.Y) || math.IsInf(point.Y, 0) {
			t.Fatalf("clipping produced non-finite vertex %d: %+v", i, point)
		}
		if point.X < -boundary || point.X > boundary ||
			point.Y < -boundary || point.Y > boundary {
			t.Fatalf("vertex %d escaped clipping rectangle: %+v", i, point)
		}
		if point == polygon[(i+1)%len(polygon)] {
			t.Fatalf("clipping produced adjacent duplicate vertices: %+v", polygon)
		}
	}
	// Reapplying every plane must not move or duplicate an already clipped
	// vertex, even when the original polygon crossed the planes at huge scales.
	once := append([]PaintPoint(nil), polygon...)
	for _, clip := range clips {
		polygon = clipRasterPolygonAxis(polygon, clip.axis, clip.boundary, clip.keepGreater)
	}
	if len(polygon) != len(once) {
		t.Fatalf("repeated clipping changed vertex count: once=%+v repeated=%+v", once, polygon)
	}
	for i := range once {
		if polygon[i] != once[i] {
			t.Fatalf("repeated clipping moved vertex %d: once=%+v repeated=%+v", i, once[i], polygon[i])
		}
	}
}

func TestClipRasterPolygonAxisPreservesSubnormalCrossing(t *testing.T) {
	unit := math.SmallestNonzeroFloat64
	polygon := []PaintPoint{
		{X: -4 * unit, Y: -2 * unit},
		{X: 4 * unit, Y: -2 * unit},
		{X: 4 * unit, Y: 2 * unit},
		{X: -4 * unit, Y: 2 * unit},
	}
	got := clipRasterPolygonAxis(polygon, 0, 0, true)
	if len(got) != 4 {
		t.Fatalf("subnormal clipping produced %d vertices, want 4: %+v", len(got), got)
	}
	for i, point := range got {
		if point.X < 0 || math.IsNaN(point.Y) || math.IsInf(point.Y, 0) {
			t.Fatalf("invalid subnormal clipped vertex %d: %+v", i, point)
		}
		if point == got[(i+1)%len(got)] {
			t.Fatalf("subnormal clipping produced duplicate adjacent vertices: %+v", got)
		}
	}
}

func TestClipRasterPolygonAxisRejectsNonFiniteGeometry(t *testing.T) {
	valid := []PaintPoint{
		{X: -1, Y: -1},
		{X: 2, Y: -1},
		{X: 2, Y: 2},
		{X: -1, Y: 2},
	}
	invalidPoints := []struct {
		name  string
		point PaintPoint
	}{
		{name: "nan x", point: PaintPoint{X: math.NaN(), Y: 0}},
		{name: "nan y", point: PaintPoint{X: 0, Y: math.NaN()}},
		{name: "positive infinity", point: PaintPoint{X: math.Inf(1), Y: 0}},
		{name: "negative infinity", point: PaintPoint{X: 0, Y: math.Inf(-1)}},
	}
	for _, tc := range invalidPoints {
		t.Run(tc.name, func(t *testing.T) {
			polygon := append([]PaintPoint(nil), valid...)
			polygon[1] = tc.point
			if got := clipRasterPolygonAxis(polygon, 0, 0, true); got != nil {
				t.Fatalf("non-finite polygon returned partial geometry: %+v", got)
			}
		})
	}
	for _, boundary := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if got := clipRasterPolygonAxis(valid, 0, boundary, true); got != nil {
			t.Errorf("non-finite boundary %v returned geometry: %+v", boundary, got)
		}
	}
	if got := clipRasterPolygonAxis(valid, 2, 0, true); got != nil {
		t.Errorf("invalid axis returned geometry: %+v", got)
	}
}

func TestClipRasterPolygonAxisConvexInterpolationStaysWithinEndpoints(t *testing.T) {
	const limit = 1e307
	from := PaintPoint{X: -limit, Y: 1e308}
	to := PaintPoint{X: limit, Y: -1e308}
	// Clipping Y at zero computes an X coordinate from a convex combination
	// whose rounded result must not escape the already established X interval.
	got := clipRasterPolygonAxis([]PaintPoint{from, to, {X: limit, Y: -1e308}}, 1, 0, true)
	for i, point := range got {
		if point.X < -limit || point.X > limit {
			t.Fatalf("interpolated X escaped endpoint interval at vertex %d: %+v", i, point)
		}
	}
}

func TestClipRasterPolygonAxisOutputAlwaysSatisfiesItsHalfPlane(t *testing.T) {
	const boundary = 1e307
	inputs := [][]PaintPoint{
		{{X: -1e308, Y: -1e308}, {X: 1e308, Y: -1e308}, {X: 1e308, Y: 1e308}, {X: -1e308, Y: 1e308}},
		{{X: math.Nextafter(boundary, math.Inf(1)), Y: -1e308}, {X: -1e308, Y: 1e308}, {X: 1e308, Y: 1e308}},
	}
	for polygonIndex, input := range inputs {
		for _, keepGreater := range []bool{false, true} {
			got := clipRasterPolygonAxis(input, 0, boundary, keepGreater)
			for i, point := range got {
				if keepGreater && point.X < boundary || !keepGreater && point.X > boundary {
					t.Fatalf("polygon %d keepGreater=%v emitted point outside half-plane at %d: %+v", polygonIndex, keepGreater, i, point)
				}
			}
		}
	}
}

func TestRasterTrianglePixelIntersectionAreaIsWindingInvariantAtExtremeScale(t *testing.T) {
	triangle := [3]PaintPoint{
		{X: -1e308, Y: -1e308},
		{X: 1e308, Y: -1e308},
		{X: 0, Y: 1e308},
	}
	forward := rasterTrianglePixelIntersectionArea(triangle[0], triangle[1], triangle[2], 0, 0, Rect{}, false)
	reversed := rasterTrianglePixelIntersectionArea(triangle[2], triangle[1], triangle[0], 0, 0, Rect{}, false)
	for name, area := range map[string]float64{"forward": forward, "reversed": reversed} {
		if math.IsNaN(area) || math.IsInf(area, 0) || area < 0 || area > 1 {
			t.Fatalf("%s winding produced invalid pixel intersection area %g", name, area)
		}
		if math.Abs(area-1) > 1e-12 {
			t.Errorf("%s winding produced area %g, want 1", name, area)
		}
	}
	if forward != reversed {
		t.Errorf("winding changed clipped pixel area: forward=%g reversed=%g", forward, reversed)
	}
}

func TestRasterTrianglePixelIntersectionAreaRejectsExactlyDegenerateTriangles(t *testing.T) {
	cases := []struct {
		name     string
		triangle [3]PaintPoint
	}{
		{
			name: "ordinary collinear",
			triangle: [3]PaintPoint{
				{X: -2, Y: -2}, {X: 0, Y: 0}, {X: 2, Y: 2},
			},
		},
		{
			name: "extreme collinear",
			triangle: [3]PaintPoint{
				{X: -1e308, Y: -1e308}, {X: 0, Y: 0}, {X: 1e308, Y: 1e308},
			},
		},
		{
			name: "subnormal collinear",
			triangle: [3]PaintPoint{
				{X: -2 * math.SmallestNonzeroFloat64, Y: 0},
				{X: 0, Y: 0},
				{X: 2 * math.SmallestNonzeroFloat64, Y: 0},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := rasterTrianglePixelIntersectionArea(
				tc.triangle[0], tc.triangle[1], tc.triangle[2], 0, 0, Rect{}, false,
			)
			if got != 0 {
				t.Fatalf("degenerate triangle produced pixel area %g, want 0", got)
			}
		})
	}
}

// TestRasterizeBorderCornerAcceptsFiniteTrianglesWhoseFastAreaOverflows verifies
// that winding classification does not reject valid geometry merely because
// the unscaled determinant overflows float64.
func TestRasterizeBorderCornerAcceptsFiniteTrianglesWhoseFastAreaOverflows(t *testing.T) {
	img, err := RasterizeDisplayList(&DisplayList{
		Viewport: Rect{Width: 2, Height: 2},
		Items: []PaintCommand{{
			Kind: PaintBorderCorner,
			Rect: Rect{Width: 1e200, Height: 1e200},
			BorderTriangle: [3]PaintPoint{
				{X: 0, Y: 0},
				{X: 1e200, Y: 0},
				{X: 0, Y: 1e200},
			},
			BorderStyle: "solid",
			Color:       "red",
		}},
	})
	if err != nil {
		t.Fatalf("finite extreme-scale triangle was rejected: %v", err)
	}
	if got := img.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("interior pixel = %#v, want opaque red", got)
	}
}

func TestRasterBorderCornerRejectsInvalidRectangleArithmetic(t *testing.T) {
	validTriangle := [3]PaintPoint{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 0, Y: 2}}
	cases := []struct {
		name    string
		rect    Rect
		clip    Rect
		wantErr bool
	}{
		{name: "nan paint origin", rect: Rect{X: math.NaN(), Width: 2, Height: 2}, wantErr: true},
		{name: "infinite paint dimension", rect: Rect{Width: math.Inf(1), Height: 2}, wantErr: true},
		{name: "negative paint width", rect: Rect{Width: -1, Height: 2}, wantErr: true},
		{name: "overflowing paint edge", rect: Rect{X: math.MaxFloat64, Width: math.MaxFloat64, Height: 2}, wantErr: true},
		{name: "nan clip origin", rect: Rect{Width: 2, Height: 2}, clip: Rect{X: math.NaN(), Width: 1, Height: 1}, wantErr: true},
		{name: "negative clip height", rect: Rect{Width: 2, Height: 2}, clip: Rect{Width: 1, Height: -1}, wantErr: true},
		{name: "overflowing clip edge", rect: Rect{Width: 2, Height: 2}, clip: Rect{X: math.MaxFloat64, Width: math.MaxFloat64, Height: 1}, wantErr: true},
		{name: "zero-area clip", rect: Rect{Width: 2, Height: 2}, clip: Rect{Width: 0, Height: 1}, wantErr: false},
		{name: "zero-height clip", rect: Rect{Width: 2, Height: 2}, clip: Rect{Width: 1, Height: 0}, wantErr: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 3, 3))
			err := rasterBorderCorner(dst, PaintCommand{
				Rect: tc.rect, ClipRect: tc.clip, BorderStyle: "solid", BorderTriangle: validTriangle,
			}, dst.Bounds(), color.RGBA{R: 255, A: 255})
			if tc.wantErr && err == nil {
				t.Fatal("invalid rectangle was accepted")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("valid empty clip returned error: %v", err)
			}
			if !tc.wantErr && (tc.clip.Width == 0 || tc.clip.Height == 0) {
				for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
					for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
						if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
							t.Fatalf("empty clip modified pixel (%d,%d): %#v", x, y, got)
						}
					}
				}
			}
		})
	}
}

func TestRasterBorderCornerClipUsesHalfOpenPixelBounds(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 3, 3))
	err := rasterBorderCorner(dst, PaintCommand{
		Rect:           Rect{Width: 3, Height: 3},
		ClipRect:       Rect{X: 1, Y: 0, Width: 1, Height: 3},
		BorderStyle:    "solid",
		BorderTriangle: [3]PaintPoint{{X: 0, Y: 0}, {X: 3, Y: 0}, {X: 0, Y: 3}},
	}, dst.Bounds(), color.RGBA{R: 255, A: 255})
	if err != nil {
		t.Fatalf("rasterize clipped border corner: %v", err)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel inside clip = %#v, want opaque red", got)
	}
	for _, point := range []image.Point{{X: 0, Y: 0}, {X: 2, Y: 0}} {
		if got := dst.RGBAAt(point.X, point.Y); got != (color.RGBA{}) {
			t.Errorf("pixel outside half-open clip at %v = %#v, want transparent", point, got)
		}
	}
}

func TestRasterBorderCornerClipUsesHalfOpenVerticalPixelBounds(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 3, 3))
	err := rasterBorderCorner(dst, PaintCommand{
		Rect:           Rect{Width: 3, Height: 3},
		ClipRect:       Rect{X: 0, Y: 1, Width: 3, Height: 1},
		BorderStyle:    "solid",
		BorderTriangle: [3]PaintPoint{{X: 0, Y: 0}, {X: 3, Y: 0}, {X: 0, Y: 3}},
	}, dst.Bounds(), color.RGBA{R: 255, A: 255})
	if err != nil {
		t.Fatalf("rasterize vertically clipped border corner: %v", err)
	}
	if got := dst.RGBAAt(0, 1); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("pixel inside vertical clip = %#v, want opaque red", got)
	}
	for _, point := range []image.Point{{X: 0, Y: 0}, {X: 0, Y: 2}} {
		if got := dst.RGBAAt(point.X, point.Y); got != (color.RGBA{}) {
			t.Errorf("pixel outside half-open vertical clip at %v = %#v, want transparent", point, got)
		}
	}
}

// TestRasterTrianglePixelIntersectionAreaHonorsFractionalClipGeometry verifies
// that geometric clipping preserves fractional area and rejects edge-only contact.
func TestRasterTrianglePixelIntersectionAreaHonorsFractionalClipGeometry(t *testing.T) {
	triangle := [3]PaintPoint{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 0, Y: 2}}

	got := rasterTrianglePixelIntersectionArea(
		triangle[0], triangle[1], triangle[2], 0, 0,
		Rect{X: 0.25, Y: 0.25, Width: 0.5, Height: 0.5}, true,
	)
	if math.Abs(got-0.25) > 1e-12 {
		t.Fatalf("fractional clip intersection area = %.16g, want 0.25", got)
	}

	got = rasterTrianglePixelIntersectionArea(
		triangle[0], triangle[1], triangle[2], 0, 0,
		Rect{X: 1, Y: 0, Width: 0.5, Height: 1}, true,
	)
	if got != 0 {
		t.Fatalf("edge-only clip contact produced area %.16g, want 0", got)
	}
}

// TestRasterTrianglePixelIntersectionAreaWithClipIsWindingInvariant verifies
// that clipping and area accumulation do not depend on triangle vertex order.
func TestRasterTrianglePixelIntersectionAreaWithClipIsWindingInvariant(t *testing.T) {
	triangle := [3]PaintPoint{
		{X: -0.5, Y: 0.25},
		{X: 1.75, Y: 0.5},
		{X: 0.25, Y: 1.75},
	}
	clip := Rect{X: 0.125, Y: 0.2, Width: 0.6, Height: 0.55}
	permutations := [][3]int{
		{0, 1, 2}, {0, 2, 1}, {1, 0, 2},
		{1, 2, 0}, {2, 0, 1}, {2, 1, 0},
	}
	want := -1.0
	for _, order := range permutations {
		got := rasterTrianglePixelIntersectionArea(
			triangle[order[0]], triangle[order[1]], triangle[order[2]],
			0, 0, clip, true,
		)
		if math.IsNaN(got) || math.IsInf(got, 0) || got <= 0 || got > 1 {
			t.Fatalf("permutation %v produced invalid intersection area %g", order, got)
		}
		if want < 0 {
			want = got
			continue
		}
		if math.Abs(got-want) > 1e-12 {
			t.Errorf("permutation %v produced area %.16g, want %.16g", order, got, want)
		}
	}
}

// TestRasterTrianglePixelIntersectionAreaIsAdditiveAcrossPixelBoundaries
// verifies that per-pixel clipped areas conserve the total geometric area.
func TestRasterTrianglePixelIntersectionAreaIsAdditiveAcrossPixelBoundaries(t *testing.T) {
	triangle := [3]PaintPoint{
		{X: -1, Y: -1},
		{X: 3, Y: -1},
		{X: -1, Y: 3},
	}
	clip := Rect{X: 0.25, Y: 0.25, Width: 1.5, Height: 1.5}
	total := 0.0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			total += rasterTrianglePixelIntersectionArea(
				triangle[0], triangle[1], triangle[2], x, y, clip, true,
			)
		}
	}
	const want = 1.125
	if math.Abs(total-want) > 1e-12 {
		t.Fatalf("sum of per-pixel clipped areas = %.16g, want %.16g", total, want)
	}
}

// TestRasterTrianglePixelIntersectionAreaConservesMultiRowClipArea verifies
// that pixel partitioning preserves the area of a fractional clip fully
// contained by a triangle, including when the triangle winding is reversed.
func TestRasterTrianglePixelIntersectionAreaConservesMultiRowClipArea(t *testing.T) {
	triangle := [3]PaintPoint{
		{X: -10, Y: -10},
		{X: 10, Y: -10},
		{X: 0, Y: 10},
	}
	clip := Rect{X: 0.25, Y: 0.5, Width: 2.5, Height: 1.5}
	const want = 3.75 // clip width × height; the triangle contains the clip.
	for _, order := range [][3]int{{0, 1, 2}, {2, 1, 0}} {
		total := 0.0
		for y := 0; y < 2; y++ {
			for x := 0; x < 3; x++ {
				total += rasterTrianglePixelIntersectionArea(
					triangle[order[0]], triangle[order[1]], triangle[order[2]],
					x, y, clip, true,
				)
			}
		}
		if math.Abs(total-want) > 1e-12 {
			t.Fatalf("winding %v: sum of six pixel areas = %.16g, want clip area %.16g", order, total, want)
		}
	}
}

// TestRasterSharedEdgeTrianglePairConservesClippedArea verifies that two
// triangles forming a square neither lose nor double-count area along their
// shared diagonal when independently clipped per pixel.
func TestRasterSharedEdgeTrianglePairConservesClippedArea(t *testing.T) {
	square := [4]PaintPoint{
		{X: 0, Y: 0},
		{X: 2, Y: 0},
		{X: 2, Y: 2},
		{X: 0, Y: 2},
	}
	triangles := [2][3]PaintPoint{
		{square[0], square[1], square[2]},
		{square[0], square[2], square[3]},
	}
	clip := Rect{X: 0.25, Y: 0.25, Width: 1.5, Height: 1.5}
	const want = 2.25 // clip width × height; the triangle pair covers it.
	for _, reverse := range []bool{false, true} {
		total := 0.0
		for _, triangle := range triangles {
			if reverse {
				triangle[1], triangle[2] = triangle[2], triangle[1]
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					total += rasterTrianglePixelIntersectionArea(
						triangle[0], triangle[1], triangle[2], x, y, clip, true,
					)
				}
			}
		}
		if math.Abs(total-want) > 1e-12 {
			t.Fatalf("reverse winding %v: shared-edge area sum = %.16g, want %.16g", reverse, total, want)
		}
	}
}

// TestRasterTrianglePixelIntersectionAreaIsStableAcrossClipIntersectionOrder
// verifies that intersecting multiple clip rectangles in any order, or
// applying one of them twice, preserves the resulting pixel coverage.
func TestRasterTrianglePixelIntersectionAreaIsStableAcrossClipIntersectionOrder(t *testing.T) {
	clips := [3]Rect{
		{X: 0.25, Y: 0.125, Width: 2.5, Height: 1.75},
		{X: 0.5, Y: 0.375, Width: 2, Height: 1.5},
		{X: 0.375, Y: 0.5, Width: 2.25, Height: 1.25},
	}
	intersect := func(a, b Rect) Rect {
		left := math.Max(a.X, b.X)
		top := math.Max(a.Y, b.Y)
		right := math.Min(a.X+a.Width, b.X+b.Width)
		bottom := math.Min(a.Y+a.Height, b.Y+b.Height)
		return Rect{X: left, Y: top, Width: math.Max(0, right-left), Height: math.Max(0, bottom-top)}
	}
	wantClip := intersect(intersect(clips[0], clips[1]), clips[2])
	const wantTolerance = 1e-12
	triangle := [3]PaintPoint{
		{X: -10, Y: -10},
		{X: 10, Y: -10},
		{X: 0, Y: 10},
	}
	permutations := [][3]int{
		{0, 1, 2}, {0, 2, 1}, {1, 0, 2},
		{1, 2, 0}, {2, 0, 1}, {2, 1, 0},
	}
	for _, order := range permutations {
		combined := clips[order[0]]
		combined = intersect(combined, clips[order[1]])
		combined = intersect(combined, clips[order[2]])
		total := 0.0
		for y := 0; y < 3; y++ {
			for x := 0; x < 3; x++ {
				total += rasterTrianglePixelIntersectionArea(
					triangle[0], triangle[1], triangle[2], x, y, combined, true,
				)
			}
		}
		want := wantClip.Width * wantClip.Height
		if math.Abs(total-want) > wantTolerance {
			t.Errorf("clip order %v: area sum = %.16g, want %.16g", order, total, want)
		}

		repeated := intersect(combined, clips[order[0]])
		repeatedTotal := 0.0
		for y := 0; y < 3; y++ {
			for x := 0; x < 3; x++ {
				repeatedTotal += rasterTrianglePixelIntersectionArea(
					triangle[0], triangle[1], triangle[2], x, y, repeated, true,
				)
			}
		}
		if math.Abs(repeatedTotal-total) > wantTolerance {
			t.Errorf("clip order %v: repeated clip changed area from %.16g to %.16g", order, total, repeatedTotal)
		}
	}
}

// TestRasterTrianglePixelIntersectionAreaPreservesThinTriangleArea checks
// that very thin triangles retain their analytic area at both ordinary and
// large translated coordinates, independent of vertex winding.
func TestRasterTrianglePixelIntersectionAreaPreservesThinTriangleArea(t *testing.T) {
	tests := []struct {
		name   string
		offset float64
		height float64
	}{
		{name: "sub-pixel-thin", height: 1e-12},
		{name: "very-thin", height: 1e-9},
		{name: "thin", height: 1e-6},
		{name: "large-coordinate-thin", offset: 1e9, height: 1e-5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offset := tt.offset
			triangle := [3]PaintPoint{
				{X: offset + 0.125, Y: offset + 0.25},
				{X: offset + 0.875, Y: offset + 0.25},
				{X: offset + 0.5, Y: offset + 0.25 + tt.height},
			}
			clip := Rect{
				X: offset + 0.1, Y: offset + 0.2,
				Width: 0.8, Height: 0.8,
			}
			pixelX, pixelY := int(offset), int(offset)
			// Derive the oracle from the represented float64 vertices: adding a tiny
			// height to a non-zero Y origin can round the stored apex coordinate.
			want := 0.5 * (triangle[1].X - triangle[0].X) * (triangle[2].Y - triangle[0].Y)
			tolerance := math.Max(1e-24, want*1e-9)
			for _, reverse := range []bool{false, true} {
				points := triangle
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				got := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], pixelX, pixelY, clip, true,
				)
				if math.Abs(got-want) > tolerance {
					t.Errorf("reverse winding %v: area = %.16g, want %.16g (tolerance %.3g)", reverse, got, want, tolerance)
				}
			}
		})
	}
}

// TestRasterThinTriangleCoverageIsStableAtPixelAndClipBoundaries verifies
// that a thin triangle split by a pixel edge conserves its area, and that a
// clip boundary through its symmetry axis selects exactly half the area.
func TestRasterThinTriangleCoverageIsStableAtPixelAndClipBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		offset float64
		height float64
	}{
		{name: "sub-pixel-thin", height: 1e-9},
		{name: "thin", height: 1e-6},
		{name: "large-coordinate", offset: 1e9, height: 1e-5},
		{name: "large-positive-coordinate-near-precision-limit", offset: float64(1 << 40), height: 0.015625},
		{name: "large-negative-coordinate-near-precision-limit", offset: -float64(1 << 40), height: 0.015625},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offset := tt.offset
			triangle := [3]PaintPoint{
				{X: offset + 0.625, Y: offset + 0.25},
				{X: offset + 1.375, Y: offset + 0.25},
				{X: offset + 1, Y: offset + 0.25 + tt.height},
			}
			fullClip := Rect{
				X: offset + 0.5, Y: offset + 0.2,
				Width: 1, Height: 0.8,
			}
			halfClip := Rect{
				X: offset + 1, Y: offset + 0.2,
				Width: 0.5, Height: 0.8,
			}
			// Use the actual stored vertex separation rather than the nominal height.
			fullWant := 0.5 * (triangle[1].X - triangle[0].X) * (triangle[2].Y - triangle[0].Y)
			halfWant := fullWant / 2
			tolerance := math.Max(1e-23, fullWant*1e-8)
			for _, reverse := range []bool{false, true} {
				points := triangle
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				left := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], int(offset), int(offset), fullClip, true,
				)
				right := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], int(offset)+1, int(offset), fullClip, true,
				)
				if math.Abs(left+right-fullWant) > tolerance {
					t.Errorf("reverse winding %v: pixel partition sum = %.16g, want %.16g", reverse, left+right, fullWant)
				}
				half := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], int(offset)+1, int(offset), halfClip, true,
				)
				if math.Abs(half-halfWant) > tolerance {
					t.Errorf("reverse winding %v: clip-boundary area = %.16g, want half area %.16g", reverse, half, halfWant)
				}
			}
		})
	}
}

// TestRasterThinTriangleNearApexClipPreservesSliverArea verifies the small
// triangular cap left by a clip boundary close to the apex, and confirms
// that moving the boundary one representable float above the apex removes it.
func TestRasterThinTriangleNearApexClipPreservesSliverArea(t *testing.T) {
	tests := []struct {
		name   string
		offset float64
		height float64
	}{
		{name: "sub-pixel-thin", height: 1e-9},
		{name: "thin", height: 1e-6},
		{name: "large-coordinate", offset: 1e9, height: 1e-5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offset := tt.offset
			triangle := [3]PaintPoint{
				{X: offset + 0.125, Y: offset + 0.25},
				{X: offset + 0.875, Y: offset + 0.25},
				{X: offset + 0.5, Y: offset + 0.25 + tt.height},
			}
			baseY := triangle[0].Y
			apexY := triangle[2].Y
			height := apexY - baseY
			if height <= 0 {
				t.Fatalf("represented triangle height is not positive: %.16g", height)
			}
			// Keep the top one-eighth of the triangle. The expected cap
			// area follows from similarity, using represented coordinates.
			cutY := apexY - height/8
			ratio := (apexY - cutY) / height
			fullArea := 0.5 * (triangle[1].X - triangle[0].X) * height
			want := fullArea * ratio * ratio
			clip := Rect{X: offset, Y: cutY, Width: 1, Height: 1}
			tolerance := math.Max(1e-24, want*1e-8)
			for _, reverse := range []bool{false, true} {
				points := triangle
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				got := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], int(offset), int(offset), clip, true,
				)
				if math.Abs(got-want) > tolerance {
					t.Errorf("reverse winding %v: near-apex cap area = %.16g, want %.16g (tolerance %.3g)", reverse, got, want, tolerance)
				}

				// A clip boundary immediately above the represented apex
				// is tangent-free and must leave no positive-area polygon.
				aboveApex := math.Nextafter(apexY, math.Inf(1))
				emptyClip := Rect{X: offset, Y: aboveApex, Width: 1, Height: 1}
				empty := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], int(offset), int(offset), emptyClip, true,
				)
				if empty != 0 {
					t.Errorf("reverse winding %v: clip above apex retained area %.16g, want 0", reverse, empty)
				}
			}
		})
	}
}

// TestRasterThinTriangleNearApexPixelSplitConservesSliverArea checks that
// splitting a near-apex sliver at a pixel boundary conserves its area.
func TestRasterThinTriangleNearApexPixelSplitConservesSliverArea(t *testing.T) {
	tests := []struct {
		name   string
		offset float64
		height float64
	}{
		{name: "sub-pixel-thin", height: 1e-9},
		{name: "thin", height: 1e-6},
		{name: "large-coordinate", offset: 1e9, height: 1e-5},
		{name: "large-positive-coordinate", offset: float64(1 << 40), height: 0.015625},
		{name: "large-negative-coordinate", offset: -float64(1 << 40), height: 0.015625},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offset := tt.offset
			triangle := [3]PaintPoint{
				{X: offset + 0.125, Y: offset + 0.25},
				{X: offset + 0.875, Y: offset + 0.25},
				{X: offset + 0.5, Y: offset + 0.25 + tt.height},
			}
			baseY, apexY := triangle[0].Y, triangle[2].Y
			height := apexY - baseY
			if height <= 0 {
				t.Fatalf("represented triangle height is not positive: %.16g", height)
			}
			cutY := apexY - height/8
			ratio := (apexY - cutY) / height
			fullArea := 0.5 * (triangle[1].X - triangle[0].X) * height
			want := fullArea * ratio * ratio
			midX := offset + 0.5
			leftClip := Rect{X: offset, Y: cutY, Width: 0.5, Height: 1}
			rightClip := Rect{X: midX, Y: cutY, Width: 0.5, Height: 1}
			tolerance := math.Max(1e-24, want*1e-8)

			for _, reverse := range []bool{false, true} {
				points := triangle
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				left := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], int(offset), int(offset), leftClip, true,
				)
				right := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], int(offset), int(offset), rightClip, true,
				)
				if math.Abs(left-want/2) > tolerance {
					t.Errorf("reverse winding %v: left near-apex sliver = %.16g, want %.16g", reverse, left, want/2)
				}
				if math.Abs(right-want/2) > tolerance {
					t.Errorf("reverse winding %v: right near-apex sliver = %.16g, want %.16g", reverse, right, want/2)
				}
				if math.Abs((left+right)-want) > 2*tolerance {
					t.Errorf("reverse winding %v: split sliver total = %.16g, want %.16g", reverse, left+right, want)
				}
			}
		})
	}
}

// TestClipRasterPolygonAxisRoundsExactRationalIntersectionOnce guards the
// final rounding of a clipping intersection. Computing a rounded crossing
// parameter first and then applying FMA can land one ULP away from the
// correctly rounded result for the exact rational intersection of the
// represented float64 inputs.
func TestClipRasterPolygonAxisRoundsExactRationalIntersectionOnce(t *testing.T) {
	const (
		fromAxis  = 4.0810123577299855
		toAxis    = -4.482743093074437
		boundary  = 0.8877080115842806
		fromOther = -30415.00197792126
		toOther   = 83024.75483145303
		wantOther = 11885.092942591631
	)
	for _, axis := range []int{0, 1} {
		axisName := "x"
		vertices := []PaintPoint{
			{X: fromAxis, Y: fromOther},
			{X: toAxis, Y: toOther},
			{X: toAxis, Y: -100000},
		}
		if axis == 1 {
			axisName = "y"
			vertices = []PaintPoint{
				{X: fromOther, Y: fromAxis},
				{X: toOther, Y: toAxis},
				{X: -100000, Y: toAxis},
			}
		}
		for _, keepGreater := range []bool{false, true} {
			for _, reverse := range []bool{false, true} {
				winding := append([]PaintPoint(nil), vertices...)
				if reverse {
					for left, right := 0, len(winding)-1; left < right; left, right = left+1, right-1 {
						winding[left], winding[right] = winding[right], winding[left]
					}
				}
				for start := range winding {
					polygon := append([]PaintPoint(nil), winding[start:]...)
					polygon = append(polygon, winding[:start]...)
					got := clipRasterPolygonAxis(polygon, axis, boundary, keepGreater)
					found := false
					for _, point := range got {
						if axis == 0 && point.X == boundary && point.Y == wantOther ||
							axis == 1 && point.Y == boundary && point.X == wantOther {
							found = true
							break
						}
					}
					if !found {
						wantX, wantY := boundary, wantOther
						if axis == 1 {
							wantX, wantY = wantOther, boundary
						}
						t.Errorf("axis=%s keepGreater=%v reverse=%v start=%d: exact crossing (%.17g, %.17g) not found: %+v",
							axisName, keepGreater, reverse, start, wantX, wantY, got)
					}
				}
			}
		}
	}
}

// TestClipRasterPolygonAxisUsesTiesToEvenForExactMidpointIntersection
// verifies that the final conversion from an exact rational intersection to
// float64 follows IEEE-754 round-to-nearest, ties-to-even semantics.
func TestClipRasterPolygonAxisUsesTiesToEvenForExactMidpointIntersection(t *testing.T) {
	cases := []struct {
		name  string
		lower float64
		upper float64
		want  float64
	}{
		{
			name:  "positive midpoint rounds to even lower",
			lower: 1,
			upper: math.Nextafter(1, math.Inf(1)),
			want:  1,
		},
		{
			name:  "negative midpoint rounds to even upper",
			lower: math.Nextafter(-1, math.Inf(-1)),
			upper: -1,
			want:  -1,
		},
		{
			name:  "positive subnormal midpoint rounds to even upper",
			lower: math.SmallestNonzeroFloat64,
			upper: 2 * math.SmallestNonzeroFloat64,
			want:  2 * math.SmallestNonzeroFloat64,
		},
		{
			name:  "negative subnormal midpoint rounds to even lower",
			lower: -2 * math.SmallestNonzeroFloat64,
			upper: -math.SmallestNonzeroFloat64,
			want:  -2 * math.SmallestNonzeroFloat64,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, axis := range []int{0, 1} {
				axisName := "x"
				for _, keepGreater := range []bool{true, false} {
					sideName := "keep-greater"
					firstAxis, secondAxis := -1.0, 1.0
					if !keepGreater {
						sideName = "keep-less"
						firstAxis, secondAxis = 1, -1
					}
					polygon := []PaintPoint{
						{X: firstAxis, Y: tc.upper},
						{X: secondAxis, Y: tc.lower},
						{X: firstAxis, Y: 0},
					}
					if axis == 1 {
						axisName = "y"
						polygon = []PaintPoint{
							{X: tc.upper, Y: firstAxis},
							{X: tc.lower, Y: secondAxis},
							{X: 0, Y: firstAxis},
						}
					}
					t.Run("axis-"+axisName+"/"+sideName, func(t *testing.T) {
						for _, reverse := range []bool{false, true} {
							winding := append([]PaintPoint(nil), polygon...)
							if reverse {
								winding[1], winding[2] = winding[2], winding[1]
							}
							for start := range winding {
								input := append([]PaintPoint(nil), winding[start:]...)
								input = append(input, winding[:start]...)
								clipped := clipRasterPolygonAxis(input, axis, 0, keepGreater)
								found := false
								for _, point := range clipped {
									if axis == 0 && point.X == 0 && point.Y == tc.want ||
										axis == 1 && point.Y == 0 && point.X == tc.want {
										found = true
										break
									}
								}
								if !found {
									t.Errorf("reverse=%v start=%d: expected ties-to-even crossing on %s/%s at %.17g not found: %+v",
										reverse, start, axisName, sideName, tc.want, clipped)
								}
							}
						}
					})
				}
			}
		})
	}
}

// TestClipRasterPolygonAxisHandlesBoundaryVerticesAndDegeneratePolygons
// verifies that vertices and edges already on the clipping plane are emitted
// once, including when the input contains repeated or degenerate geometry.
func TestClipRasterPolygonAxisHandlesBoundaryVerticesAndDegeneratePolygons(t *testing.T) {
	cases := []struct {
		name    string
		polygon []PaintPoint
		want    []PaintPoint
	}{
		{
			name:    "boundary vertex between inside vertices",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 1, Y: 2}},
			want:    []PaintPoint{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 1, Y: 2}},
		},
		{
			name:    "boundary vertex adjacent to outside vertex",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: -1, Y: 1}, {X: 2, Y: 2}},
			want:    []PaintPoint{{X: 0, Y: 0}, {X: 0, Y: 4.0 / 3.0}, {X: 2, Y: 2}},
		},
		{
			name:    "boundary edge with outside third vertex",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: 0, Y: 2}, {X: -1, Y: 1}},
			want:    []PaintPoint{{X: 0, Y: 0}, {X: 0, Y: 2}},
		},
		{
			name:    "all vertices on boundary",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: 0, Y: 2}, {X: 0, Y: 1}},
			want:    []PaintPoint{{X: 0, Y: 0}, {X: 0, Y: 2}, {X: 0, Y: 1}},
		},
		{
			name:    "repeated consecutive and closing vertices",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: 0, Y: 0}, {X: 2, Y: 0}, {X: 1, Y: 2}, {X: 0, Y: 0}},
			want:    []PaintPoint{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 1, Y: 2}},
		},
		{
			name:    "single boundary point",
			polygon: []PaintPoint{{X: 0, Y: 3}},
			want:    []PaintPoint{{X: 0, Y: 3}},
		},
		{
			name:    "two boundary points",
			polygon: []PaintPoint{{X: 0, Y: 1}, {X: 0, Y: 4}},
			want:    []PaintPoint{{X: 0, Y: 1}, {X: 0, Y: 4}},
		},
	}
	transform := func(point PaintPoint, axis int, keepGreater bool) PaintPoint {
		if axis == 1 {
			point.X, point.Y = point.Y, point.X
		}
		if !keepGreater {
			// Reflect the selected clipping coordinate after the optional
			// axis swap: X for axis 0, Y for axis 1.
			if axis == 0 {
				point.X = -point.X
			} else {
				point.Y = -point.Y
			}
		}
		return point
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, axis := range []int{0, 1} {
				for _, keepGreater := range []bool{true, false} {
					direction := "keep-greater"
					if !keepGreater {
						direction = "keep-less"
					}
					t.Run(fmt.Sprintf("axis-%d/%s", axis, direction), func(t *testing.T) {
						polygon := make([]PaintPoint, len(tc.polygon))
						want := make([]PaintPoint, len(tc.want))
						for i, point := range tc.polygon {
							polygon[i] = transform(point, axis, keepGreater)
						}
						for i, point := range tc.want {
							want[i] = transform(point, axis, keepGreater)
						}
						for _, reverse := range []bool{false, true} {
							input := append([]PaintPoint(nil), polygon...)
							expected := append([]PaintPoint(nil), want...)
							if reverse && len(input) > 2 {
								for left, right := 1, len(input)-1; left < right; left, right = left+1, right-1 {
									input[left], input[right] = input[right], input[left]
								}
							}
							if reverse && len(expected) > 2 {
								for left, right := 1, len(expected)-1; left < right; left, right = left+1, right-1 {
									expected[left], expected[right] = expected[right], expected[left]
								}
							}
							got := clipRasterPolygonAxis(input, axis, 0, keepGreater)
							if len(got) != len(expected) {
								t.Fatalf("reverse=%v: clipped vertex count = %d, want %d; vertices=%+v", reverse, len(got), len(expected), got)
							}
							for i := range expected {
								if got[i] != expected[i] {
									t.Errorf("reverse=%v: vertex %d = %+v, want %+v; vertices=%+v", reverse, i, got[i], expected[i], got)
								}
								value := got[i].X
								if axis == 1 {
									value = got[i].Y
								}
								if keepGreater && value < 0 || !keepGreater && value > 0 {
									t.Errorf("reverse=%v: vertex %d violates clipping half-plane: %+v", reverse, i, got[i])
								}
								if len(got) > 1 && got[i] == got[(i+1)%len(got)] {
									t.Errorf("reverse=%v: duplicate adjacent/closing vertex at %d: %+v", reverse, i, got)
								}
							}
						}
					})
				}
			}
		})
	}
}

// TestClipRasterPolygonAxisPreservesAreaAcrossBoundaryOrderings verifies that
// applying the four viewport half-planes in any order preserves the same
// clipped convex polygon area, and that repeating the full clip is idempotent.
func TestClipRasterPolygonAxisPreservesAreaAcrossBoundaryOrderings(t *testing.T) {
	type clipPlane struct {
		name        string
		axis        int
		boundary    float64
		keepGreater bool
	}
	planes := []clipPlane{
		{name: "left", axis: 0, boundary: 0, keepGreater: true},
		{name: "right", axis: 0, boundary: 1, keepGreater: false},
		{name: "top", axis: 1, boundary: 0, keepGreater: true},
		{name: "bottom", axis: 1, boundary: 1, keepGreater: false},
	}
	// A diamond with radius 0.75 centered on the unit square. The four
	// viewport corners each remove a 0.25-by-0.25 right triangle, leaving
	// an exact clipped area of 1 - 4*(0.25*0.25/2) = 0.875.
	polygon := []PaintPoint{
		{X: -0.25, Y: 0.5},
		{X: 0.5, Y: -0.25},
		{X: 1.25, Y: 0.5},
		{X: 0.5, Y: 1.25},
	}
	const wantArea = 0.875
	const tolerance = 1e-12
	area := func(points []PaintPoint) float64 {
		if len(points) < 3 {
			return 0
		}
		sum := 0.0
		for i, point := range points {
			next := points[(i+1)%len(points)]
			sum += point.X*next.Y - next.X*point.Y
		}
		return math.Abs(sum) * 0.5
	}
	var visit func(int)
	var checked int
	visit = func(index int) {
		if index == len(planes) {
			checked++
			got := append([]PaintPoint(nil), polygon...)
			for _, plane := range planes {
				got = clipRasterPolygonAxis(got, plane.axis, plane.boundary, plane.keepGreater)
			}
			if gotArea := area(got); math.Abs(gotArea-wantArea) > tolerance {
				t.Fatalf("permutation %d: clipped area = %.17g, want %.17g; polygon=%+v", checked, gotArea, wantArea, got)
			}
			for i, point := range got {
				if point.X < -tolerance || point.X > 1+tolerance ||
					point.Y < -tolerance || point.Y > 1+tolerance {
					t.Errorf("permutation %d: vertex %d escaped viewport: %+v", checked, i, point)
				}
			}
			// Reapplying the same four half-planes must not change the area.
			for _, plane := range planes {
				got = clipRasterPolygonAxis(got, plane.axis, plane.boundary, plane.keepGreater)
			}
			if repeatedArea := area(got); math.Abs(repeatedArea-wantArea) > tolerance {
				t.Errorf("permutation %d: repeated clipping changed area to %.17g, want %.17g; polygon=%+v",
					checked, repeatedArea, wantArea, got)
			}
			return
		}
		for i := index; i < len(planes); i++ {
			planes[index], planes[i] = planes[i], planes[index]
			visit(index + 1)
			planes[index], planes[i] = planes[i], planes[index]
		}
	}
	visit(0)
	if checked != 24 {
		t.Fatalf("checked %d clipping orders, want 24", checked)
	}
}

// TestRasterThinTriangleNearApexTwoDimensionalSplitConservesSliverArea checks
// that independently clipping a near-apex sliver into four quadrants conserves
// its area at large positive and negative coordinate offsets.
func TestRasterThinTriangleNearApexTwoDimensionalSplitConservesSliverArea(t *testing.T) {
	for _, tt := range []struct {
		name   string
		offset float64
	}{
		{name: "large-positive-coordinate", offset: float64(1 << 40)},
		{name: "large-negative-coordinate", offset: -float64(1 << 40)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			offset := tt.offset
			triangle := [3]PaintPoint{
				{X: offset + 0.125, Y: offset + 0.25},
				{X: offset + 0.875, Y: offset + 0.25},
				{X: offset + 0.5, Y: offset + 0.265625},
			}
			baseY, apexY := triangle[0].Y, triangle[2].Y
			height := apexY - baseY
			cutY := apexY - height/8
			midY := cutY + (apexY-cutY)/2
			midX := offset + 0.5
			ratio := (apexY - cutY) / height
			fullArea := 0.5 * (triangle[1].X - triangle[0].X) * height
			want := fullArea * ratio * ratio
			tolerance := math.Max(1e-24, want*1e-8)
			quadrants := []struct {
				name string
				clip Rect
				want float64
			}{
				{name: "left-lower", clip: Rect{X: offset, Y: cutY, Width: 0.5, Height: midY - cutY}, want: want * 3 / 8},
				{name: "right-lower", clip: Rect{X: midX, Y: cutY, Width: 0.5, Height: midY - cutY}, want: want * 3 / 8},
				{name: "left-upper", clip: Rect{X: offset, Y: midY, Width: 0.5, Height: apexY - midY}, want: want / 8},
				{name: "right-upper", clip: Rect{X: midX, Y: midY, Width: 0.5, Height: apexY - midY}, want: want / 8},
			}
			for _, reverse := range []bool{false, true} {
				points := triangle
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				total := 0.0
				for _, quadrant := range quadrants {
					got := rasterTrianglePixelIntersectionArea(
						points[0], points[1], points[2], int(offset), int(offset), quadrant.clip, true,
					)
					if math.Abs(got-quadrant.want) > tolerance {
						t.Errorf("reverse winding %v, %s: area = %.16g, want %.16g (tolerance %.3g)",
							reverse, quadrant.name, got, quadrant.want, tolerance)
					}
					total += got
				}
				if math.Abs(total-want) > 4*tolerance {
					t.Errorf("reverse winding %v: four-quadrant area = %.16g, want %.16g (tolerance %.3g)",
						reverse, total, want, 4*tolerance)
				}
			}
		})
	}
}

// TestRasterTrianglePixelIntersectionAreaCombinesPixelAndClipRect verifies
// that the pixel square and an optional external clip rectangle are
// intersected together, including partial, disjoint, and tangent clips.
func TestRasterTrianglePixelIntersectionAreaCombinesPixelAndClipRect(t *testing.T) {
	triangle := [3]PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
	tests := []struct {
		name   string
		clip   Rect
		active bool
		want   float64
	}{
		{name: "inactive clip", want: 0.5},
		{name: "clip contains pixel", clip: Rect{X: -1, Y: -1, Width: 3, Height: 3}, active: true, want: 0.5},
		{name: "left half", clip: Rect{X: 0, Y: 0, Width: 0.5, Height: 1}, active: true, want: 0.375},
		{name: "top half", clip: Rect{X: 0, Y: 0, Width: 1, Height: 0.5}, active: true, want: 0.375},
		{name: "clip outside pixel", clip: Rect{X: 1, Y: 1, Width: 1, Height: 1}, active: true, want: 0},
		{name: "clip tangent at pixel right edge", clip: Rect{X: 1, Y: 0, Width: 1, Height: 1}, active: true, want: 0},
		{name: "zero width clip", clip: Rect{X: 0.25, Y: 0, Width: 0, Height: 1}, active: true, want: 0},
		{name: "zero height clip", clip: Rect{X: 0, Y: 0.25, Width: 1, Height: 0}, active: true, want: 0},
		{name: "negative width clip", clip: Rect{X: 0.75, Y: 0, Width: -0.5, Height: 1}, active: true, want: 0},
		{name: "negative height clip", clip: Rect{X: 0, Y: 0.75, Width: 1, Height: -0.5}, active: true, want: 0},
		{name: "NaN clip origin", clip: Rect{X: math.NaN(), Y: 0, Width: 1, Height: 1}, active: true, want: 0},
		{name: "infinite clip origin", clip: Rect{X: 0, Y: math.Inf(1), Width: 1, Height: 1}, active: true, want: 0},
		{name: "infinite clip extent", clip: Rect{X: 0, Y: 0, Width: math.Inf(1), Height: 1}, active: true, want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, reverse := range []bool{false, true} {
				points := triangle
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				got := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], 0, 0, tc.clip, tc.active,
				)
				if math.Abs(got-tc.want) > 1e-12 {
					t.Errorf("reverse winding %v: intersection area = %.16g, want %.16g", reverse, got, tc.want)
				}
			}
		})
	}
}

// TestRasterTrianglePixelIntersectionAreaConservesFourQuadrants verifies
// that four disjoint clip rectangles partition the unit right-triangle area
// without gaps or double-counting along their shared boundaries.
func TestRasterTrianglePixelIntersectionAreaConservesFourQuadrants(t *testing.T) {
	triangle := [3]PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
	quadrants := []struct {
		name string
		clip Rect
		want float64
	}{
		{name: "lower-left", clip: Rect{X: 0, Y: 0, Width: 0.5, Height: 0.5}, want: 0.25},
		{name: "lower-right", clip: Rect{X: 0.5, Y: 0, Width: 0.5, Height: 0.5}, want: 0.125},
		{name: "upper-left", clip: Rect{X: 0, Y: 0.5, Width: 0.5, Height: 0.5}, want: 0.125},
		{name: "upper-right", clip: Rect{X: 0.5, Y: 0.5, Width: 0.5, Height: 0.5}, want: 0},
	}
	const wantTotal = 0.5
	const tolerance = 1e-12
	for _, reverse := range []bool{false, true} {
		points := triangle
		if reverse {
			points[1], points[2] = points[2], points[1]
		}
		total := 0.0
		for _, quadrant := range quadrants {
			got := rasterTrianglePixelIntersectionArea(
				points[0], points[1], points[2], 0, 0, quadrant.clip, true,
			)
			if math.Abs(got-quadrant.want) > tolerance {
				t.Errorf("reverse winding %v, %s: area = %.16g, want %.16g",
					reverse, quadrant.name, got, quadrant.want)
			}
			total += got
		}
		if math.Abs(total-wantTotal) > 4*tolerance {
			t.Errorf("reverse winding %v: four-quadrant area = %.16g, want %.16g",
				reverse, total, wantTotal)
		}
	}
}

// TestRasterTrianglePixelIntersectionAreaConservesTranslatedQuadrants verifies
// that quadrant area additivity is stable when the complete geometry is shifted
// to large positive and negative coordinates.
func TestRasterTrianglePixelIntersectionAreaConservesTranslatedQuadrants(t *testing.T) {
	const offset = float64(1 << 40)
	quadrants := []struct {
		name   string
		dx, dy float64
		want   float64
	}{
		{name: "lower-left", dx: 0, dy: 0, want: 0.25},
		{name: "lower-right", dx: 0.5, dy: 0, want: 0.125},
		{name: "upper-left", dx: 0, dy: 0.5, want: 0.125},
		{name: "upper-right", dx: 0.5, dy: 0.5, want: 0},
	}
	for _, translation := range []struct {
		name  string
		delta float64
	}{
		{name: "origin", delta: 0},
		{name: "positive large", delta: offset},
		{name: "negative large", delta: -offset},
	} {
		t.Run(translation.name, func(t *testing.T) {
			delta := translation.delta
			triangle := [3]PaintPoint{
				{X: delta, Y: delta},
				{X: delta + 1, Y: delta},
				{X: delta, Y: delta + 1},
			}
			pixelX, pixelY := int(delta), int(delta)
			for _, reverse := range []bool{false, true} {
				points := triangle
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				total := 0.0
				for _, quadrant := range quadrants {
					clip := Rect{
						X: delta + quadrant.dx, Y: delta + quadrant.dy,
						Width: 0.5, Height: 0.5,
					}
					got := rasterTrianglePixelIntersectionArea(
						points[0], points[1], points[2], pixelX, pixelY, clip, true,
					)
					if math.Abs(got-quadrant.want) > 1e-12 {
						t.Errorf("reverse winding %v, %s: area = %.16g, want %.16g",
							reverse, quadrant.name, got, quadrant.want)
					}
					total += got
				}
				if math.Abs(total-0.5) > 4e-12 {
					t.Errorf("reverse winding %v: translated quadrant area = %.16g, want 0.5",
						reverse, total)
				}
			}
		})
	}
}

// TestRasterTrianglePixelIntersectionAreaConservesUnevenVerticalStrips verifies
// area additivity for a non-midpoint partition of the unit pixel.
func TestRasterTrianglePixelIntersectionAreaConservesUnevenVerticalStrips(t *testing.T) {
	triangle := [3]PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
	strips := []struct {
		name string
		clip Rect
		want float64
	}{
		{name: "left quarter", clip: Rect{X: 0, Y: 0, Width: 0.25, Height: 1}, want: 7.0 / 32.0},
		{name: "middle half", clip: Rect{X: 0.25, Y: 0, Width: 0.5, Height: 1}, want: 0.25},
		{name: "right quarter", clip: Rect{X: 0.75, Y: 0, Width: 0.25, Height: 1}, want: 1.0 / 32.0},
	}
	const tolerance = 1e-12
	for _, reverse := range []bool{false, true} {
		points := triangle
		if reverse {
			points[1], points[2] = points[2], points[1]
		}
		total := 0.0
		for _, strip := range strips {
			got := rasterTrianglePixelIntersectionArea(
				points[0], points[1], points[2], 0, 0, strip.clip, true,
			)
			if math.Abs(got-strip.want) > tolerance {
				t.Errorf("reverse winding %v, %s: area = %.16g, want %.16g",
					reverse, strip.name, got, strip.want)
			}
			total += got
		}
		if math.Abs(total-0.5) > 4*tolerance {
			t.Errorf("reverse winding %v: uneven-strip area = %.16g, want 0.5",
				reverse, total)
		}
	}
}

// TestRasterTrianglePixelIntersectionAreaConservesUnevenHorizontalStrips verifies
// area additivity for a non-midpoint horizontal partition of the unit pixel.
func TestRasterTrianglePixelIntersectionAreaConservesUnevenHorizontalStrips(t *testing.T) {
	triangle := [3]PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
	strips := []struct {
		name string
		clip Rect
		want float64
	}{
		{name: "bottom quarter", clip: Rect{X: 0, Y: 0, Width: 1, Height: 0.25}, want: 7.0 / 32.0},
		{name: "middle half", clip: Rect{X: 0, Y: 0.25, Width: 1, Height: 0.5}, want: 0.25},
		{name: "top quarter", clip: Rect{X: 0, Y: 0.75, Width: 1, Height: 0.25}, want: 1.0 / 32.0},
	}
	const tolerance = 1e-12
	for _, reverse := range []bool{false, true} {
		points := triangle
		if reverse {
			points[1], points[2] = points[2], points[1]
		}
		total := 0.0
		for _, strip := range strips {
			got := rasterTrianglePixelIntersectionArea(
				points[0], points[1], points[2], 0, 0, strip.clip, true,
			)
			if math.Abs(got-strip.want) > tolerance {
				t.Errorf("reverse winding %v, %s: area = %.16g, want %.16g",
					reverse, strip.name, got, strip.want)
			}
			total += got
		}
		if math.Abs(total-0.5) > 4*tolerance {
			t.Errorf("reverse winding %v: horizontal-strip area = %.16g, want 0.5",
				reverse, total)
		}
	}
}

// TestRasterTrianglePixelIntersectionAreaIsStableForTranslatedClipRect checks
// that translating the triangle, pixel, and external clip rectangle together
// preserves the exact clipped area at large positive and negative coordinates.
func TestRasterTrianglePixelIntersectionAreaIsStableForTranslatedClipRect(t *testing.T) {
	const offset = float64(1 << 40)
	const want = 0.25
	for _, translation := range []struct {
		name  string
		delta float64
	}{
		{name: "origin", delta: 0},
		{name: "positive large", delta: offset},
		{name: "negative large", delta: -offset},
	} {
		t.Run(translation.name, func(t *testing.T) {
			triangle := [3]PaintPoint{
				{X: translation.delta, Y: translation.delta},
				{X: translation.delta + 2, Y: translation.delta},
				{X: translation.delta, Y: translation.delta + 2},
			}
			clip := Rect{
				X:      translation.delta + 0.125,
				Y:      translation.delta + 0.125,
				Width:  0.5,
				Height: 0.5,
			}
			pixelX, pixelY := int(translation.delta), int(translation.delta)
			for _, reverse := range []bool{false, true} {
				points := triangle
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				got := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], pixelX, pixelY, clip, true,
				)
				if math.Abs(got-want) > 1e-12 {
					t.Errorf("reverse winding %v: translated intersection area = %.16g, want %.16g", reverse, got, want)
				}
			}
		})
	}
}

// TestRasterTrianglePixelIntersectionAreaConservesTranslatedUnevenStrips verifies
// that non-uniform horizontal and vertical partitions remain area-additive when
// the triangle, pixel origin, and clip rectangles are translated together.
func TestRasterTrianglePixelIntersectionAreaConservesTranslatedUnevenStrips(t *testing.T) {
	const offset = float64(1 << 40)
	for _, translation := range []struct {
		name  string
		delta float64
	}{
		{name: "origin", delta: 0},
		{name: "positive large", delta: offset},
		{name: "negative large", delta: -offset},
	} {
		t.Run(translation.name, func(t *testing.T) {
			delta := translation.delta
			triangle := [3]PaintPoint{
				{X: delta, Y: delta},
				{X: delta + 1, Y: delta},
				{X: delta, Y: delta + 1},
			}
			pixelX, pixelY := int(delta), int(delta)
			partitions := []struct {
				name  string
				clips []Rect
				wants []float64
			}{
				{
					name: "vertical",
					clips: []Rect{
						{X: delta, Y: delta, Width: 0.25, Height: 1},
						{X: delta + 0.25, Y: delta, Width: 0.5, Height: 1},
						{X: delta + 0.75, Y: delta, Width: 0.25, Height: 1},
					},
					wants: []float64{7.0 / 32.0, 0.25, 1.0 / 32.0},
				},
				{
					name: "horizontal",
					clips: []Rect{
						{X: delta, Y: delta, Width: 1, Height: 0.25},
						{X: delta, Y: delta + 0.25, Width: 1, Height: 0.5},
						{X: delta, Y: delta + 0.75, Width: 1, Height: 0.25},
					},
					wants: []float64{7.0 / 32.0, 0.25, 1.0 / 32.0},
				},
			}
			for _, partition := range partitions {
				t.Run(partition.name, func(t *testing.T) {
					for _, reverse := range []bool{false, true} {
						points := triangle
						if reverse {
							points[1], points[2] = points[2], points[1]
						}
						total := 0.0
						for i, clip := range partition.clips {
							got := rasterTrianglePixelIntersectionArea(
								points[0], points[1], points[2],
								pixelX, pixelY, clip, true,
							)
							if math.Abs(got-partition.wants[i]) > 1e-12 {
								t.Errorf("reverse winding %v, strip %d: area = %.16g, want %.16g",
									reverse, i, got, partition.wants[i])
							}
							total += got
						}
						if math.Abs(total-0.5) > 4e-12 {
							t.Errorf("reverse winding %v: translated %s strip area = %.16g, want 0.5",
								reverse, partition.name, total)
						}
					}
				})
			}
		})
	}
}

// TestRasterTrianglePixelIntersectionAreaClipsRectBeyondPixel verifies that
// external clip rectangles extending beyond multiple pixel edges are first
// intersected with the pixel square without changing the exact triangle area.
func TestRasterTrianglePixelIntersectionAreaClipsRectBeyondPixel(t *testing.T) {
	triangle := [3]PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
	tests := []struct {
		name string
		clip Rect
		want float64
	}{
		{
			name: "extends beyond left and top",
			clip: Rect{X: -0.25, Y: -0.25, Width: 0.75, Height: 0.75},
			want: 0.25,
		},
		{
			name: "extends beyond right and bottom",
			clip: Rect{X: 0.25, Y: 0.25, Width: 1, Height: 1},
			want: 0.125,
		},
		{
			name: "extends beyond all pixel edges",
			clip: Rect{X: -1, Y: -1, Width: 3, Height: 3},
			want: 0.5,
		},
		{
			name: "crosses left and bottom with partial triangle",
			clip: Rect{X: -0.5, Y: 0.5, Width: 1, Height: 1},
			// Within the pixel, the overlap is x in [0, 1/2], y in [1/2, 1],
			// further bounded by x+y <= 1; its area is integral(1/2-x) dx = 1/8.
			want: 0.125,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, reverse := range []bool{false, true} {
				points := triangle
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				got := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2], 0, 0, tc.clip, true,
				)
				if math.Abs(got-tc.want) > 1e-12 {
					t.Errorf("reverse winding %v: clipped area = %.16g, want %.16g",
						reverse, got, tc.want)
				}
			}
		})
	}
}

// TestRasterTrianglePixelIntersectionAreaClipsRectBeyondPixelAtLargeOffsets
// verifies multi-edge clip intersections remain stable after translating the
// complete triangle, pixel, and external clip rectangle.
// TestRasterTrianglePixelIntersectionAreaPreservesULPScaleCornerSlivers verifies
// that intersections only a few representable float64 steps wide retain their
// positive geometric area instead of collapsing onto the triangle diagonal.
func TestRasterTrianglePixelIntersectionAreaPreservesULPScaleCornerSlivers(t *testing.T) {
	triangle := [3]PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
	ulp := 0.5 - math.Nextafter(0.5, 0)
	for _, tc := range []struct {
		name  string
		steps float64
	}{
		{name: "one ulp", steps: 1},
		{name: "eight ulps", steps: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			delta := tc.steps * ulp
			want := 0.5 * delta * delta
			clips := []struct {
				name string
				clip Rect
			}{
				{name: "near diagonal from left", clip: Rect{X: 0.5 - delta, Y: 0.5, Width: 0.5 + delta, Height: 0.5}},
				{name: "near diagonal from top", clip: Rect{X: 0.5, Y: 0.5 - delta, Width: 0.5, Height: 0.5 + delta}},
				// The corner case crosses both near and far clip planes while
				// retaining the same analytically sized diagonal triangle.
				{name: "near diagonal from corner", clip: Rect{X: 0.5 - delta, Y: 0.5, Width: 3 * delta, Height: 2 * delta}},
			}
			for _, clip := range clips {
				t.Run(clip.name, func(t *testing.T) {
					for _, reverse := range []bool{false, true} {
						points := triangle
						if reverse {
							points[1], points[2] = points[2], points[1]
						}
						got := rasterTrianglePixelIntersectionArea(
							points[0], points[1], points[2], 0, 0, clip.clip, true,
						)
						if got <= 0 || math.Abs(got-want) > want*1e-8 {
							t.Errorf("reverse winding %v: ULP-scale sliver area = %.17g, want %.17g",
								reverse, got, want)
						}
					}
				})
			}
		})
	}
}

// TestRasterTrianglePixelIntersectionAreaPreservesTranslatedULPSlivers verifies
// that tiny positive-area clips near the hypotenuse survive at large signed
// coordinate offsets, where the relevant ULP is larger than at the origin.
func TestRasterTrianglePixelIntersectionAreaPreservesTranslatedULPSlivers(t *testing.T) {
	for _, translation := range []struct {
		name  string
		delta float64
	}{
		{name: "origin", delta: 0},
		{name: "positive large", delta: float64(1 << 40)},
		{name: "negative large", delta: -float64(1 << 40)},
	} {
		t.Run(translation.name, func(t *testing.T) {
			offset := translation.delta
			triangle := [3]PaintPoint{
				{X: offset, Y: offset},
				{X: offset + 1, Y: offset},
				{X: offset, Y: offset + 1},
			}
			midX, midY := offset+0.5, offset+0.5
			ulpX := math.Nextafter(midX, math.Inf(1)) - midX
			ulpY := math.Nextafter(midY, math.Inf(1)) - midY
			delta := 8 * math.Max(ulpX, ulpY)
			clip := Rect{X: midX - delta, Y: midY, Width: 0.5 + delta, Height: 0.5}
			localWidth := midX - clip.X
			want := 0.5 * localWidth * localWidth
			for _, reverse := range []bool{false, true} {
				points := triangle
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				got := rasterTrianglePixelIntersectionArea(
					points[0], points[1], points[2],
					int(offset), int(offset), clip, true,
				)
				if got <= 0 || math.Abs(got-want) > want*1e-8 {
					t.Errorf("reverse winding %v: translated ULP sliver area = %.17g, want %.17g (local width %.17g)",
						reverse, got, want, localWidth)
				}
			}
		})
	}
}

func TestRasterTrianglePixelIntersectionAreaClipsRectBeyondPixelAtLargeOffsets(t *testing.T) {
	const offset = float64(1 << 40)
	tests := []struct {
		name                string
		x, y, width, height float64
		want                float64
	}{
		{name: "left-top corner", x: -0.25, y: -0.25, width: 0.75, height: 0.75, want: 0.25},
		{name: "right-bottom corner", x: 0.25, y: 0.25, width: 1, height: 1, want: 0.125},
		{name: "contains pixel", x: -1, y: -1, width: 3, height: 3, want: 0.5},
		{name: "left-bottom crossing", x: -0.5, y: 0.5, width: 1, height: 1, want: 0.125},
	}
	for _, translation := range []struct {
		name  string
		delta float64
	}{
		{name: "origin", delta: 0},
		{name: "positive large", delta: offset},
		{name: "negative large", delta: -offset},
	} {
		t.Run(translation.name, func(t *testing.T) {
			delta := translation.delta
			triangle := [3]PaintPoint{
				{X: delta, Y: delta},
				{X: delta + 1, Y: delta},
				{X: delta, Y: delta + 1},
			}
			for _, tc := range tests {
				t.Run(tc.name, func(t *testing.T) {
					clip := Rect{
						X: delta + tc.x, Y: delta + tc.y,
						Width: tc.width, Height: tc.height,
					}
					for _, reverse := range []bool{false, true} {
						points := triangle
						if reverse {
							points[1], points[2] = points[2], points[1]
						}
						got := rasterTrianglePixelIntersectionArea(
							points[0], points[1], points[2],
							int(delta), int(delta), clip, true,
						)
						if math.Abs(got-tc.want) > 1e-12 {
							t.Errorf("reverse winding %v: translated clipped area = %.16g, want %.16g",
								reverse, got, tc.want)
						}
					}
				})
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaIsInvariantToPlaneOrder verifies that
// retaining rational intersection coordinates makes the clipped area
// independent of the order in which the same axis-aligned half-planes apply.
func TestRasterExactClippedPolygonAreaIsInvariantToPlaneOrder(t *testing.T) {
	triangle := []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
	ulp := 0.5 - math.Nextafter(0.5, 0)
	for _, tc := range []struct {
		name  string
		steps float64
	}{
		{name: "one ulp", steps: 1},
		{name: "eight ulps", steps: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			delta := tc.steps * ulp
			left, top := 0.5-delta, 0.5
			planes := []rasterExactClipPlane{
				{axis: 0, boundary: left, keepGreater: true},
				{axis: 0, boundary: left + 3*delta, keepGreater: false},
				{axis: 1, boundary: top, keepGreater: true},
				{axis: 1, boundary: top + 2*delta, keepGreater: false},
			}
			want := 0.5 * delta * delta
			permutationCount := 0
			for _, reverse := range []bool{false, true} {
				for rotation := 0; rotation < len(triangle); rotation++ {
					points := make([]PaintPoint, len(triangle))
					for i := range triangle {
						points[i] = triangle[(i+rotation)%len(triangle)]
					}
					if reverse {
						points[1], points[2] = points[2], points[1]
					}
					ordered := append([]rasterExactClipPlane(nil), planes...)
					var visit func(int)
					visit = func(position int) {
						if position == len(ordered) {
							got := rasterExactClippedPolygonArea(points, ordered)
							if got <= 0 || math.Abs(got-want) > want*1e-8 {
								t.Errorf("reverse winding %v, cyclic start %d, plane order %v: area = %.17g, want %.17g",
									reverse, rotation, ordered, got, want)
							}
							permutationCount++
							return
						}
						for i := position; i < len(ordered); i++ {
							ordered[position], ordered[i] = ordered[i], ordered[position]
							visit(position + 1)
							ordered[position], ordered[i] = ordered[i], ordered[position]
						}
					}
					visit(0)
				}
			}
			if permutationCount != 144 {
				t.Fatalf("tested %d plane permutations, want 144", permutationCount)
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaConservesULPSliverPartitions verifies
// partitioning a sub-ULP diagonal cap does not create or lose exact area.
func TestRasterExactClippedPolygonAreaConservesULPSliverPartitions(t *testing.T) {
	ulp := 0.5 - math.Nextafter(0.5, 0)
	for _, tc := range []struct {
		name  string
		steps float64
	}{
		{name: "one ulp", steps: 1},
		{name: "eight ulps", steps: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			delta := tc.steps * ulp
			triangle := []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
			// Use a two-delta-wide cap so the midpoint is itself a
			// representable float64 even in the one-ULP case.
			width := 2 * delta
			split := 0.5 - delta
			base := []rasterExactClipPlane{
				{axis: 0, boundary: 0.5 - width, keepGreater: true},
				{axis: 1, boundary: 0.5, keepGreater: true},
			}
			wholePlanes := append([]rasterExactClipPlane(nil), base...)
			wholePlanes = append(wholePlanes, rasterExactClipPlane{axis: 0, boundary: 0.5, keepGreater: false})
			want := 0.5 * width * width
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), triangle...)
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				whole := rasterExactClippedPolygonArea(points, wholePlanes)
				leftPlanes := append([]rasterExactClipPlane(nil), base...)
				leftPlanes = append(leftPlanes, rasterExactClipPlane{axis: 0, boundary: split, keepGreater: false})
				rightPlanes := append([]rasterExactClipPlane(nil), base...)
				rightPlanes = append(rightPlanes, rasterExactClipPlane{axis: 0, boundary: split, keepGreater: true})
				left := rasterExactClippedPolygonArea(points, leftPlanes)
				right := rasterExactClippedPolygonArea(points, rightPlanes)
				if math.Abs(whole-want) > want*1e-8 {
					t.Errorf("reverse winding %v: whole area = %.17g, want %.17g", reverse, whole, want)
				}
				if math.Abs(left+right-whole) > want*1e-8 {
					t.Errorf("reverse winding %v: partition areas %.17g + %.17g = %.17g, want whole %.17g",
						reverse, left, right, left+right, whole)
				}
				if left <= 0 || right <= 0 {
					t.Errorf("reverse winding %v: expected two positive partitions, got %.17g and %.17g", reverse, left, right)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaConservesTwoAxisGridPartitions verifies
// that a tiny diagonal cap is conserved across a two-axis partition grid.
func TestRasterExactClippedPolygonAreaConservesTwoAxisGridPartitions(t *testing.T) {
	// Use the spacing above 0.5: the float64 binade boundary has half-sized spacing below it.
	ulp := math.Nextafter(0.5, math.Inf(1)) - 0.5
	for _, tc := range []struct {
		name  string
		steps float64
	}{
		{name: "one ulp", steps: 1},
		{name: "eight ulps", steps: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			delta := tc.steps * ulp
			triangle := []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
			x0, x1, x2 := 0.5-2*delta, 0.5-delta, 0.5
			y0, y1, y2 := 0.5, 0.5+delta, 0.5+2*delta
			cells := []struct {
				name                   string
				xmin, xmax, ymin, ymax float64
				want                   float64
			}{
				{name: "lower-left", xmin: x0, xmax: x1, ymin: y0, ymax: y1, want: delta * delta},
				{name: "upper-left", xmin: x0, xmax: x1, ymin: y1, ymax: y2, want: 0.5 * delta * delta},
				{name: "lower-right", xmin: x1, xmax: x2, ymin: y0, ymax: y1, want: 0.5 * delta * delta},
				{name: "upper-right-empty", xmin: x1, xmax: x2, ymin: y1, ymax: y2, want: 0},
			}
			wantTotal := 2 * delta * delta
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), triangle...)
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				total := 0.0
				for _, cell := range cells {
					planes := []rasterExactClipPlane{
						{axis: 0, boundary: cell.xmin, keepGreater: true},
						{axis: 0, boundary: cell.xmax, keepGreater: false},
						{axis: 1, boundary: cell.ymin, keepGreater: true},
						{axis: 1, boundary: cell.ymax, keepGreater: false},
					}
					got := rasterExactClippedPolygonArea(points, planes)
					if math.Abs(got-cell.want) > wantTotal*1e-8 {
						t.Errorf("reverse winding %v, cell %s: area = %.17g, want %.17g", reverse, cell.name, got, cell.want)
					}
					total += got
				}
				if math.Abs(total-wantTotal) > wantTotal*1e-8 {
					t.Errorf("reverse winding %v: grid area = %.17g, want %.17g", reverse, total, wantTotal)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaIgnoresRedundantClipPlanes verifies
// duplicate and nonrestrictive half-planes do not change an exact ULP-scale
// clipped area, regardless of their placement in the clipping sequence.
func TestRasterExactClippedPolygonAreaIgnoresRedundantClipPlanes(t *testing.T) {
	ulp := 0.5 - math.Nextafter(0.5, 0)
	for _, tc := range []struct {
		name  string
		steps float64
	}{
		{name: "one ulp", steps: 1},
		{name: "eight ulps", steps: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			delta := tc.steps * ulp
			triangle := []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
			xmin, xmax, ymin := 0.5-2*delta, 0.5, 0.5
			base := []rasterExactClipPlane{
				{axis: 0, boundary: xmin, keepGreater: true},
				{axis: 1, boundary: ymin, keepGreater: true},
				{axis: 0, boundary: xmax, keepGreater: false},
			}
			withRedundant := append([]rasterExactClipPlane(nil), base...)
			withRedundant = append(withRedundant,
				base[0], // duplicate lower X boundary
				rasterExactClipPlane{axis: 0, boundary: xmin - 2*delta, keepGreater: true},
				rasterExactClipPlane{axis: 1, boundary: ymin - 2*delta, keepGreater: true},
				rasterExactClipPlane{axis: 0, boundary: xmax + 2*delta, keepGreater: false},
				rasterExactClipPlane{axis: 1, boundary: ymin + 2*delta, keepGreater: false},
			)
			want := 2 * delta * delta
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), triangle...)
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				baseline := rasterExactClippedPolygonArea(points, base)
				got := rasterExactClippedPolygonArea(points, withRedundant)
				if math.Abs(baseline-want) > want*1e-8 {
					t.Errorf("reverse winding %v: baseline area = %.17g, want %.17g", reverse, baseline, want)
				}
				if math.Abs(got-baseline) > want*1e-8 {
					t.Errorf("reverse winding %v: redundant-plane area = %.17g, baseline = %.17g", reverse, got, baseline)
				}
				// Reversing the complete sequence also checks that repeated
				// and loose constraints remain harmless after later cuts.
				reversedPlanes := append([]rasterExactClipPlane(nil), withRedundant...)
				for left, right := 0, len(reversedPlanes)-1; left < right; left, right = left+1, right-1 {
					reversedPlanes[left], reversedPlanes[right] = reversedPlanes[right], reversedPlanes[left]
				}
				reversedArea := rasterExactClippedPolygonArea(points, reversedPlanes)
				if math.Abs(reversedArea-baseline) > want*1e-8 {
					t.Errorf("reverse winding %v: reversed redundant-plane area = %.17g, baseline = %.17g", reverse, reversedArea, baseline)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaConservesGridWithRedundantPlanes verifies
// that duplicate and nonrestrictive constraints do not disturb per-cell area
// or total-area conservation when a ULP-scale cap is partitioned on both axes.
func TestRasterExactClippedPolygonAreaConservesGridWithRedundantPlanes(t *testing.T) {
	// Use the spacing above 0.5: the float64 binade boundary has half-sized spacing below it.
	ulp := math.Nextafter(0.5, math.Inf(1)) - 0.5
	for _, tc := range []struct {
		name  string
		steps float64
	}{
		{name: "one ulp", steps: 1},
		{name: "eight ulps", steps: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			delta := tc.steps * ulp
			triangle := []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
			x0, x1, x2 := 0.5-2*delta, 0.5-delta, 0.5
			y0, y1, y2 := 0.5, 0.5+delta, 0.5+2*delta
			cells := []struct {
				name                   string
				xmin, xmax, ymin, ymax float64
				want                   float64
			}{
				{name: "lower-left", xmin: x0, xmax: x1, ymin: y0, ymax: y1, want: delta * delta},
				{name: "upper-left", xmin: x0, xmax: x1, ymin: y1, ymax: y2, want: 0.5 * delta * delta},
				{name: "lower-right", xmin: x1, xmax: x2, ymin: y0, ymax: y1, want: 0.5 * delta * delta},
				{name: "upper-right-empty", xmin: x1, xmax: x2, ymin: y1, ymax: y2, want: 0},
			}
			wantTotal := 2 * delta * delta
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), triangle...)
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				total := 0.0
				for _, cell := range cells {
					base := []rasterExactClipPlane{
						{axis: 0, boundary: cell.xmin, keepGreater: true},
						{axis: 0, boundary: cell.xmax, keepGreater: false},
						{axis: 1, boundary: cell.ymin, keepGreater: true},
						{axis: 1, boundary: cell.ymax, keepGreater: false},
					}
					redundant := append([]rasterExactClipPlane(nil), base...)
					redundant = append(redundant,
						base[0], base[1], base[2], base[3],
						rasterExactClipPlane{axis: 0, boundary: cell.xmin - 4*delta, keepGreater: true},
						rasterExactClipPlane{axis: 0, boundary: cell.xmax + 4*delta, keepGreater: false},
						rasterExactClipPlane{axis: 1, boundary: cell.ymin - 4*delta, keepGreater: true},
						rasterExactClipPlane{axis: 1, boundary: cell.ymax + 4*delta, keepGreater: false},
					)
					baseline := rasterExactClippedPolygonArea(points, base)
					got := rasterExactClippedPolygonArea(points, redundant)
					reversed := append([]rasterExactClipPlane(nil), redundant...)
					for left, right := 0, len(reversed)-1; left < right; left, right = left+1, right-1 {
						reversed[left], reversed[right] = reversed[right], reversed[left]
					}
					reversedArea := rasterExactClippedPolygonArea(points, reversed)
					tolerance := wantTotal * 1e-8
					if math.Abs(baseline-cell.want) > tolerance {
						t.Errorf("reverse winding %v, cell %s: baseline area = %.17g, want %.17g", reverse, cell.name, baseline, cell.want)
					}
					if math.Abs(got-baseline) > tolerance {
						t.Errorf("reverse winding %v, cell %s: redundant-plane area = %.17g, baseline = %.17g", reverse, cell.name, got, baseline)
					}
					if math.Abs(reversedArea-baseline) > tolerance {
						t.Errorf("reverse winding %v, cell %s: reversed redundant-plane area = %.17g, baseline = %.17g", reverse, cell.name, reversedArea, baseline)
					}
					total += got
				}
				if math.Abs(total-wantTotal) > wantTotal*1e-8 {
					t.Errorf("reverse winding %v: redundant-plane grid area = %.17g, want %.17g", reverse, total, wantTotal)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaHandlesBoundaryAndEmptyIntersections verifies
// inclusive boundary handling, empty intersections, and the no-plane identity
// for the exact-rational clipping fallback.
func TestRasterExactClippedPolygonAreaHandlesBoundaryAndEmptyIntersections(t *testing.T) {
	triangle := []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
	tests := []struct {
		name   string
		planes []rasterExactClipPlane
		want   float64
	}{
		{name: "no planes preserves original area", want: 0.5},
		{name: "inclusive edge through two vertices", planes: []rasterExactClipPlane{
			{axis: 0, boundary: 0, keepGreater: true},
		}, want: 0.5},
		{name: "opposite side of edge is zero area", planes: []rasterExactClipPlane{
			{axis: 0, boundary: 0, keepGreater: false},
		}, want: 0},
		{name: "opposing coincident planes retain only a line", planes: []rasterExactClipPlane{
			{axis: 0, boundary: 0.5, keepGreater: true},
			{axis: 0, boundary: 0.5, keepGreater: false},
		}, want: 0},
		{name: "disjoint corner constraints", planes: []rasterExactClipPlane{
			{axis: 0, boundary: 0.75, keepGreater: true},
			{axis: 1, boundary: 0.75, keepGreater: true},
		}, want: 0},
		{name: "single vertex contact", planes: []rasterExactClipPlane{
			{axis: 0, boundary: 1, keepGreater: true},
		}, want: 0},
		{name: "invalid axis rejected", planes: []rasterExactClipPlane{
			{axis: 2, boundary: 0, keepGreater: true},
		}, want: 0},
		{name: "nan boundary rejected", planes: []rasterExactClipPlane{
			{axis: 0, boundary: math.NaN(), keepGreater: true},
		}, want: 0},
		{name: "infinite boundary rejected", planes: []rasterExactClipPlane{
			{axis: 1, boundary: math.Inf(1), keepGreater: false},
		}, want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), triangle...)
				if reverse {
					points[1], points[2] = points[2], points[1]
				}
				got := rasterExactClippedPolygonArea(points, tc.planes)
				if math.Abs(got-tc.want) > 1e-15 {
					t.Errorf("reverse winding %v: area = %.17g, want %.17g", reverse, got, tc.want)
				}
			}
		})
	}
	if got := rasterExactClippedPolygonArea(nil, nil); got != 0 {
		t.Errorf("empty polygon area = %.17g, want 0", got)
	}
}

// TestRasterExactClippedPolygonAreaIgnoresRedundantPolygonVertices verifies
// duplicate and collinear input vertices do not change exact clipped area.
func TestRasterExactClippedPolygonAreaIgnoresRedundantPolygonVertices(t *testing.T) {
	ulp := math.Nextafter(0.5, math.Inf(1)) - 0.5
	for _, tc := range []struct {
		name  string
		steps float64
	}{
		{name: "one ulp", steps: 1},
		{name: "eight ulps", steps: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			delta := tc.steps * ulp
			base := []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
			withCollinear := []PaintPoint{
				{X: 0, Y: 0}, {X: 0.5, Y: 0}, {X: 1, Y: 0},
				{X: 0.5, Y: 0.5}, {X: 0, Y: 1}, {X: 0, Y: 0.5},
			}
			withDuplicates := []PaintPoint{
				{X: 0, Y: 0}, {X: 0, Y: 0},
				{X: 1, Y: 0}, {X: 1, Y: 0},
				{X: 0, Y: 1}, {X: 0, Y: 1},
				{X: 0, Y: 0},
			}
			planes := []rasterExactClipPlane{
				{axis: 0, boundary: 0.5 - 2*delta, keepGreater: true},
				{axis: 0, boundary: 0.5, keepGreater: false},
				{axis: 1, boundary: 0.5, keepGreater: true},
				{axis: 1, boundary: 0.5 + 2*delta, keepGreater: false},
			}
			want := 2 * delta * delta
			variants := []struct {
				name   string
				points []PaintPoint
			}{
				{name: "original", points: base},
				{name: "collinear edge vertices", points: withCollinear},
				{name: "consecutive and closing duplicates", points: withDuplicates},
			}
			for _, reverse := range []bool{false, true} {
				for _, variant := range variants {
					points := append([]PaintPoint(nil), variant.points...)
					if reverse {
						for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
							points[left], points[right] = points[right], points[left]
						}
					}
					for rotation := range points {
						rotated := make([]PaintPoint, len(points))
						for k := range points {
							rotated[k] = points[(k+rotation)%len(points)]
						}
						got := rasterExactClippedPolygonArea(rotated, planes)
						if math.Abs(got-want) > want*1e-8 {
							t.Errorf("reverse winding %v, polygon %s, cyclic start %d: area = %.17g, want %.17g",
								reverse, variant.name, rotation, got, want)
						}
					}
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaRejectsDegeneratePolygons verifies that
// clipping cannot turn zero-area polygon input into positive area.
func TestRasterExactClippedPolygonAreaRejectsDegeneratePolygons(t *testing.T) {
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: 0.25, keepGreater: true},
		{axis: 0, boundary: 0.75, keepGreater: false},
		{axis: 1, boundary: 0.25, keepGreater: true},
		{axis: 1, boundary: 0.75, keepGreater: false},
	}
	polygons := []struct {
		name   string
		points []PaintPoint
	}{
		{name: "empty"},
		{name: "single point", points: []PaintPoint{{X: 0.5, Y: 0.5}}},
		{name: "two points", points: []PaintPoint{{X: 0.25, Y: 0.5}, {X: 0.75, Y: 0.5}}},
		{name: "three collinear points", points: []PaintPoint{
			{X: 0.25, Y: 0.5}, {X: 0.5, Y: 0.5}, {X: 0.75, Y: 0.5},
		}},
		{name: "repeated collinear points", points: []PaintPoint{
			{X: 0.25, Y: 0.5}, {X: 0.5, Y: 0.5}, {X: 0.5, Y: 0.5},
			{X: 0.75, Y: 0.5}, {X: 0.25, Y: 0.5},
		}},
		{name: "all identical points", points: []PaintPoint{
			{X: 0.5, Y: 0.5}, {X: 0.5, Y: 0.5}, {X: 0.5, Y: 0.5},
		}},
	}
	for _, polygon := range polygons {
		t.Run(polygon.name, func(t *testing.T) {
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), polygon.points...)
				if reverse {
					for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
						points[left], points[right] = points[right], points[left]
					}
				}
				for _, clipPlanes := range [][]rasterExactClipPlane{nil, planes} {
					got := rasterExactClippedPolygonArea(points, clipPlanes)
					if got != 0 {
						t.Errorf("reverse winding %v, clipped %v: area = %.17g, want 0",
							reverse, clipPlanes != nil, got)
					}
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaRejectsNonFiniteVertices verifies invalid
// coordinates are rejected before conversion to exact rational values.
func TestRasterExactClippedPolygonAreaRejectsNonFiniteVertices(t *testing.T) {
	valid := PaintPoint{X: 0.5, Y: 0.5}
	invalid := []struct {
		name  string
		point PaintPoint
	}{
		{name: "nan x", point: PaintPoint{X: math.NaN(), Y: valid.Y}},
		{name: "positive infinity x", point: PaintPoint{X: math.Inf(1), Y: valid.Y}},
		{name: "negative infinity x", point: PaintPoint{X: math.Inf(-1), Y: valid.Y}},
		{name: "nan y", point: PaintPoint{X: valid.X, Y: math.NaN()}},
		{name: "positive infinity y", point: PaintPoint{X: valid.X, Y: math.Inf(1)}},
		{name: "negative infinity y", point: PaintPoint{X: valid.X, Y: math.Inf(-1)}},
	}
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: 0, keepGreater: true},
		{axis: 0, boundary: 1, keepGreater: false},
		{axis: 1, boundary: 0, keepGreater: true},
		{axis: 1, boundary: 1, keepGreater: false},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			points := []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
			points[1] = tc.point
			for _, clipPlanes := range [][]rasterExactClipPlane{nil, planes} {
				if got := rasterExactClippedPolygonArea(points, clipPlanes); got != 0 {
					t.Errorf("clipped %v: area = %.17g, want 0", clipPlanes != nil, got)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaHandlesExtremeFiniteCoordinates verifies
// exact clipping and normalized-area conversion at float64 range boundaries.
func TestRasterExactClippedPolygonAreaHandlesExtremeFiniteCoordinates(t *testing.T) {
	max := math.MaxFloat64
	minSubnormal := math.SmallestNonzeroFloat64
	tests := []struct {
		name   string
		points []PaintPoint
		planes []rasterExactClipPlane
		want   float64
	}{
		{
			name:   "unclipped huge finite triangle saturates coverage",
			points: []PaintPoint{{X: 0, Y: 0}, {X: max, Y: 0}, {X: 0, Y: max}},
			want:   1,
		},
		{
			name:   "huge finite triangle clipped to unit square",
			points: []PaintPoint{{X: 0, Y: 0}, {X: max, Y: 0}, {X: 0, Y: max}},
			planes: []rasterExactClipPlane{
				{axis: 0, boundary: 0, keepGreater: true},
				{axis: 0, boundary: 1, keepGreater: false},
				{axis: 1, boundary: 0, keepGreater: true},
				{axis: 1, boundary: 1, keepGreater: false},
			},
			want: 1,
		},
		{
			name:   "subnormal triangle area rounds to zero",
			points: []PaintPoint{{X: 0, Y: 0}, {X: minSubnormal, Y: 0}, {X: 0, Y: minSubnormal}},
			want:   0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), tc.points...)
				if reverse {
					for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
						points[left], points[right] = points[right], points[left]
					}
				}
				got := rasterExactClippedPolygonArea(points, tc.planes)
				if got != tc.want {
					t.Errorf("reverse winding %v: area = %.17g, want %.17g", reverse, got, tc.want)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaExtremeCoordinatesInvariantToPlaneOrder verifies plane-order invariance when a tiny result is
// clipped from a polygon spanning nearly the entire finite float64 range.
func TestRasterExactClippedPolygonAreaExtremeCoordinatesInvariantToPlaneOrder(t *testing.T) {
	limit := math.MaxFloat64
	upper := math.Nextafter(0.5, math.Inf(1))
	side := upper - 0.5
	points := []PaintPoint{
		{X: -limit, Y: -limit},
		{X: limit, Y: -limit},
		{X: limit, Y: limit},
		{X: -limit, Y: limit},
	}
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: 0.5, keepGreater: true},
		{axis: 0, boundary: upper, keepGreater: false},
		{axis: 1, boundary: 0.5, keepGreater: true},
		{axis: 1, boundary: upper, keepGreater: false},
	}
	want := side * side
	ordered := make([]rasterExactClipPlane, len(planes))
	used := make([]bool, len(planes))
	count := 0
	var visit func(int)
	visit = func(depth int) {
		if depth == len(planes) {
			count++
			for _, reverse := range []bool{false, true} {
				input := append([]PaintPoint(nil), points...)
				if reverse {
					for left, right := 0, len(input)-1; left < right; left, right = left+1, right-1 {
						input[left], input[right] = input[right], input[left]
					}
				}
				got := rasterExactClippedPolygonArea(input, ordered)
				if got != want {
					t.Errorf("plane order %v, reverse winding %v: area = %.17g, want %.17g",
						ordered, reverse, got, want)
				}
			}
			return
		}
		for i := range planes {
			if used[i] {
				continue
			}
			used[i] = true
			ordered[depth] = planes[i]
			visit(depth + 1)
			used[i] = false
		}
	}
	visit(0)
	if count != 24 {
		t.Fatalf("tested %d plane permutations, want 24", count)
	}
}

// TestRasterExactClippedPolygonAreaIsIdempotentForRepeatedPlanes verifies reapplying clipping half-planes cannot change coverage.
func TestRasterExactClippedPolygonAreaIsIdempotentForRepeatedPlanes(t *testing.T) {
	upper := math.Nextafter(0.5, math.Inf(1))
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: 0.5, keepGreater: true},
		{axis: 0, boundary: upper, keepGreater: false},
		{axis: 1, boundary: 0.5, keepGreater: true},
		{axis: 1, boundary: upper, keepGreater: false},
	}
	points := []PaintPoint{
		{X: -1, Y: -1},
		{X: 2, Y: -1},
		{X: 2, Y: 2},
		{X: -1, Y: 2},
	}
	want := (upper - 0.5) * (upper - 0.5)
	cases := []struct {
		name   string
		planes []rasterExactClipPlane
	}{
		{name: "single pass", planes: append([]rasterExactClipPlane(nil), planes...)},
		{name: "each plane repeated", planes: append(append([]rasterExactClipPlane(nil), planes...), planes...)},
		{name: "repeated sequence three times", planes: append(append(append([]rasterExactClipPlane(nil), planes...), planes...), planes...)},
		{name: "duplicate planes interleaved", planes: []rasterExactClipPlane{
			planes[0], planes[0], planes[1], planes[2], planes[2], planes[3], planes[1], planes[3],
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, reverse := range []bool{false, true} {
				input := append([]PaintPoint(nil), points...)
				if reverse {
					for left, right := 0, len(input)-1; left < right; left, right = left+1, right-1 {
						input[left], input[right] = input[right], input[left]
					}
				}
				got := rasterExactClippedPolygonArea(input, tc.planes)
				if got != want {
					t.Errorf("reverse winding %v: area = %.17g, want %.17g", reverse, got, want)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaHandlesVertexAndEdgeCoincidence covers cuts that pass through existing vertices or coincide
// with polygon edges, including vertices created by earlier clipping passes.
func TestRasterExactClippedPolygonAreaHandlesVertexAndEdgeCoincidence(t *testing.T) {
	square := []PaintPoint{
		{X: 0, Y: 0},
		{X: 2, Y: 0},
		{X: 2, Y: 2},
		{X: 0, Y: 2},
	}
	tests := []struct {
		name   string
		planes []rasterExactClipPlane
		want   float64
	}{
		{
			name: "coincident lower edges and cuts through opposite vertices",
			planes: []rasterExactClipPlane{
				{axis: 0, boundary: 0, keepGreater: true},
				{axis: 1, boundary: 0, keepGreater: true},
				{axis: 0, boundary: 1, keepGreater: false},
				{axis: 1, boundary: 1, keepGreater: false},
			},
			want: 1,
		},
		{
			name: "cuts meet at a vertex created by prior clipping",
			planes: []rasterExactClipPlane{
				{axis: 0, boundary: 1, keepGreater: true},
				{axis: 1, boundary: 1, keepGreater: true},
				{axis: 0, boundary: 2, keepGreater: false},
				{axis: 1, boundary: 2, keepGreater: false},
			},
			want: 1,
		},
		{
			name: "edge coincident constraints preserve full polygon",
			planes: []rasterExactClipPlane{
				{axis: 0, boundary: 0, keepGreater: true},
				{axis: 0, boundary: 2, keepGreater: false},
				{axis: 1, boundary: 0, keepGreater: true},
				{axis: 1, boundary: 2, keepGreater: false},
			},
			want: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), square...)
				if reverse {
					for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
						points[left], points[right] = points[right], points[left]
					}
				}
				got := rasterExactClippedPolygonArea(points, tc.planes)
				if got != tc.want {
					t.Errorf("reverse winding %v: area = %.17g, want %.17g", reverse, got, tc.want)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaConservesVertexAlignedGridPartitions verifies adjacent exact clips conserve area when grid boundaries
// pass through existing polygon vertices and along existing polygon edges.
func TestRasterExactClippedPolygonAreaConservesVertexAlignedGridPartitions(t *testing.T) {
	polygon := []PaintPoint{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
		{X: 0, Y: 1},
	}
	cells := []struct {
		name                   string
		xmin, xmax, ymin, ymax float64
		want                   float64
	}{
		{name: "lower-left", xmin: 0, xmax: 0.5, ymin: 0, ymax: 0.5, want: 0.25},
		{name: "lower-right", xmin: 0.5, xmax: 1, ymin: 0, ymax: 0.5, want: 0.25},
		{name: "upper-left", xmin: 0, xmax: 0.5, ymin: 0.5, ymax: 1, want: 0.25},
		{name: "upper-right", xmin: 0.5, xmax: 1, ymin: 0.5, ymax: 1, want: 0.25},
	}
	for _, reverse := range []bool{false, true} {
		points := append([]PaintPoint(nil), polygon...)
		if reverse {
			for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
				points[left], points[right] = points[right], points[left]
			}
		}
		whole := rasterExactClippedPolygonArea(points, nil)
		if whole != 1 {
			t.Errorf("reverse winding %v: normalized whole area = %.17g, want 1", reverse, whole)
		}
		total := 0.0
		for _, cell := range cells {
			planes := []rasterExactClipPlane{
				{axis: 0, boundary: cell.xmin, keepGreater: true},
				{axis: 0, boundary: cell.xmax, keepGreater: false},
				{axis: 1, boundary: cell.ymin, keepGreater: true},
				{axis: 1, boundary: cell.ymax, keepGreater: false},
			}
			got := rasterExactClippedPolygonArea(points, planes)
			if got != cell.want {
				t.Errorf("reverse winding %v, cell %s: area = %.17g, want %.17g", reverse, cell.name, got, cell.want)
			}
			total += got
		}
		if total != 1 {
			t.Errorf("reverse winding %v: unnormalized cell sum = %.17g, want 1", reverse, total)
		}
	}
}

// TestRasterExactClippedPolygonAreaConservesBinadeBoundaryPartitions verifies that adjacent clips conserve area on both sides
// of the 0.5 floating-point binade boundary, where the representable spacing changes.
func TestRasterExactClippedPolygonAreaConservesBinadeBoundaryPartitions(t *testing.T) {
	upper1 := math.Nextafter(0.5, math.Inf(1))
	upper2 := math.Nextafter(upper1, math.Inf(1))
	lower1 := math.Nextafter(0.5, math.Inf(-1))
	lower2 := math.Nextafter(lower1, math.Inf(-1))
	cases := []struct {
		name       string
		min, split float64
		max        float64
	}{
		{name: "above binade boundary", min: 0.5, split: upper1, max: upper2},
		{name: "below binade boundary", min: lower2, split: lower1, max: 0.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			polygon := []PaintPoint{
				{X: tc.min, Y: tc.min},
				{X: tc.max, Y: tc.min},
				{X: tc.max, Y: tc.max},
				{X: tc.min, Y: tc.max},
			}
			side := tc.max - tc.min
			wantWhole := side * side
			wantHalf := wantWhole / 2
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), polygon...)
				if reverse {
					for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
						points[left], points[right] = points[right], points[left]
					}
				}
				whole := rasterExactClippedPolygonArea(points, nil)
				if whole != wantWhole {
					t.Errorf("reverse winding %v: whole area = %.17g, want %.17g", reverse, whole, wantWhole)
				}
				left := rasterExactClippedPolygonArea(points, []rasterExactClipPlane{
					{axis: 0, boundary: tc.min, keepGreater: true},
					{axis: 0, boundary: tc.split, keepGreater: false},
				})
				right := rasterExactClippedPolygonArea(points, []rasterExactClipPlane{
					{axis: 0, boundary: tc.split, keepGreater: true},
					{axis: 0, boundary: tc.max, keepGreater: false},
				})
				if left != wantHalf {
					t.Errorf("reverse winding %v: left area = %.17g, want %.17g", reverse, left, wantHalf)
				}
				if right != wantHalf {
					t.Errorf("reverse winding %v: right area = %.17g, want %.17g", reverse, right, wantHalf)
				}
				if left+right != whole {
					t.Errorf("reverse winding %v: partition sum = %.17g, whole area = %.17g", reverse, left+right, whole)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaConservesTranslatedULPPartitions verifies that exact clipping area is invariant under
// translation to positive and negative coordinate scales with representable two-ULP partitions.
func TestRasterExactClippedPolygonAreaConservesTranslatedULPPartitions(t *testing.T) {
	bases := []struct {
		name  string
		value float64
	}{
		{name: "positive unit scale", value: 1},
		{name: "positive large scale", value: math.Ldexp(1, 20)},
		{name: "negative unit scale", value: -1},
		{name: "negative large scale", value: -math.Ldexp(1, 20)},
	}
	for _, tc := range bases {
		t.Run(tc.name, func(t *testing.T) {
			min := tc.value
			split := math.Nextafter(min, math.Inf(1))
			max := math.Nextafter(split, math.Inf(1))
			side := max - min
			wantWhole := side * side
			wantHalf := wantWhole / 2
			polygon := []PaintPoint{
				{X: min, Y: min},
				{X: max, Y: min},
				{X: max, Y: max},
				{X: min, Y: max},
			}
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), polygon...)
				if reverse {
					for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
						points[left], points[right] = points[right], points[left]
					}
				}
				whole := rasterExactClippedPolygonArea(points, nil)
				left := rasterExactClippedPolygonArea(points, []rasterExactClipPlane{
					{axis: 0, boundary: min, keepGreater: true},
					{axis: 0, boundary: split, keepGreater: false},
				})
				right := rasterExactClippedPolygonArea(points, []rasterExactClipPlane{
					{axis: 0, boundary: split, keepGreater: true},
					{axis: 0, boundary: max, keepGreater: false},
				})
				if whole != wantWhole {
					t.Errorf("reverse winding %v: whole area = %.17g, want %.17g", reverse, whole, wantWhole)
				}
				if left != wantHalf {
					t.Errorf("reverse winding %v: left area = %.17g, want %.17g", reverse, left, wantHalf)
				}
				if right != wantHalf {
					t.Errorf("reverse winding %v: right area = %.17g, want %.17g", reverse, right, wantHalf)
				}
				if left+right != whole {
					t.Errorf("reverse winding %v: translated partition sum = %.17g, whole area = %.17g", reverse, left+right, whole)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaConservesMixedScaleGridPartitions verifies area conservation when the X and Y axes
// have different ULP sizes and each axis is split at an exactly representable interior boundary.
func TestRasterExactClippedPolygonAreaConservesMixedScaleGridPartitions(t *testing.T) {
	cases := []struct {
		name string
		x, y float64
	}{
		{name: "small X large Y", x: 1, y: math.Ldexp(1, 20)},
		{name: "large X small Y", x: math.Ldexp(1, 20), y: 1},
		{name: "negative X positive Y", x: -math.Ldexp(1, 20), y: 1},
		{name: "positive X negative Y", x: 1, y: -math.Ldexp(1, 20)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x0 := tc.x
			x1 := math.Nextafter(x0, math.Inf(1))
			x2 := math.Nextafter(x1, math.Inf(1))
			y0 := tc.y
			y1 := math.Nextafter(y0, math.Inf(1))
			y2 := math.Nextafter(y1, math.Inf(1))
			dx, dy := x2-x0, y2-y0
			wantWhole := dx * dy
			wantCell := (dx / 2) * (dy / 2)
			polygon := []PaintPoint{
				{X: x0, Y: y0},
				{X: x2, Y: y0},
				{X: x2, Y: y2},
				{X: x0, Y: y2},
			}
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), polygon...)
				if reverse {
					for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
						points[left], points[right] = points[right], points[left]
					}
				}
				whole := rasterExactClippedPolygonArea(points, nil)
				if whole != wantWhole {
					t.Errorf("reverse winding %v: whole area = %.17g, want %.17g", reverse, whole, wantWhole)
				}
				total := 0.0
				for _, cell := range []struct {
					name                   string
					xmin, xmax, ymin, ymax float64
				}{
					{name: "lower-left", xmin: x0, xmax: x1, ymin: y0, ymax: y1},
					{name: "lower-right", xmin: x1, xmax: x2, ymin: y0, ymax: y1},
					{name: "upper-left", xmin: x0, xmax: x1, ymin: y1, ymax: y2},
					{name: "upper-right", xmin: x1, xmax: x2, ymin: y1, ymax: y2},
				} {
					planes := []rasterExactClipPlane{
						{axis: 0, boundary: cell.xmin, keepGreater: true},
						{axis: 0, boundary: cell.xmax, keepGreater: false},
						{axis: 1, boundary: cell.ymin, keepGreater: true},
						{axis: 1, boundary: cell.ymax, keepGreater: false},
					}
					got := rasterExactClippedPolygonArea(points, planes)
					if got != wantCell {
						t.Errorf("reverse winding %v, %s: area = %.17g, want %.17g", reverse, cell.name, got, wantCell)
					}
					total += got
				}
				if total != whole {
					t.Errorf("reverse winding %v: mixed-scale cell sum = %.17g, whole area = %.17g", reverse, total, whole)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaConservesAsymmetricGridPartitions verifies exact area conservation when
// clipping boundaries divide a mixed-scale rectangle at deliberately unequal representable intervals.
func TestRasterExactClippedPolygonAreaConservesAsymmetricGridPartitions(t *testing.T) {
	cases := []struct {
		name string
		x, y float64
	}{
		{name: "unit positive", x: 1, y: 1},
		{name: "large positive", x: math.Ldexp(1, 20), y: math.Ldexp(1, 20)},
		{name: "small X large negative Y", x: 1, y: -math.Ldexp(1, 20)},
		{name: "large negative X small Y", x: -math.Ldexp(1, 20), y: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x0 := tc.x
			x1 := math.Nextafter(x0, math.Inf(1))
			x2 := math.Nextafter(x1, math.Inf(1))
			x3 := math.Nextafter(x2, math.Inf(1))
			y0 := tc.y
			y1 := math.Nextafter(y0, math.Inf(1))
			y2 := math.Nextafter(y1, math.Inf(1))
			y3 := math.Nextafter(y2, math.Inf(1))
			xLeft, xRight := x1-x0, x3-x1
			yBottom, yTop := y2-y0, y3-y2
			wantWhole := (x3 - x0) * (y3 - y0)
			polygon := []PaintPoint{
				{X: x0, Y: y0},
				{X: x3, Y: y0},
				{X: x3, Y: y3},
				{X: x0, Y: y3},
			}
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), polygon...)
				if reverse {
					for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
						points[left], points[right] = points[right], points[left]
					}
				}
				whole := rasterExactClippedPolygonArea(points, nil)
				if whole != wantWhole {
					t.Errorf("reverse winding %v: whole area = %.17g, want %.17g", reverse, whole, wantWhole)
				}
				cells := []struct {
					name                   string
					xmin, xmax, ymin, ymax float64
					want                   float64
				}{
					{name: "left-bottom", xmin: x0, xmax: x1, ymin: y0, ymax: y2, want: xLeft * yBottom},
					{name: "right-bottom", xmin: x1, xmax: x3, ymin: y0, ymax: y2, want: xRight * yBottom},
					{name: "left-top", xmin: x0, xmax: x1, ymin: y2, ymax: y3, want: xLeft * yTop},
					{name: "right-top", xmin: x1, xmax: x3, ymin: y2, ymax: y3, want: xRight * yTop},
				}
				total := 0.0
				for _, cell := range cells {
					planes := []rasterExactClipPlane{
						{axis: 0, boundary: cell.xmin, keepGreater: true},
						{axis: 0, boundary: cell.xmax, keepGreater: false},
						{axis: 1, boundary: cell.ymin, keepGreater: true},
						{axis: 1, boundary: cell.ymax, keepGreater: false},
					}
					got := rasterExactClippedPolygonArea(points, planes)
					if got != cell.want {
						t.Errorf("reverse winding %v, %s: area = %.17g, want %.17g", reverse, cell.name, got, cell.want)
					}
					total += got
				}
				if total != whole {
					t.Errorf("reverse winding %v: asymmetric partition sum = %.17g, whole area = %.17g", reverse, total, whole)
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaConservesVertexAndEdgeAlignedTrianglePartitions verifies that clipping planes
// coincident with triangle edges and passing through existing vertices do not lose or duplicate area.
func TestRasterExactClippedPolygonAreaConservesVertexAndEdgeAlignedTrianglePartitions(t *testing.T) {
	polygon := []PaintPoint{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 0, Y: 1},
	}
	cells := []struct {
		name                   string
		xmin, xmax, ymin, ymax float64
		want                   float64
	}{
		{name: "lower-left", xmin: 0, xmax: 0.25, ymin: 0, ymax: 0.25, want: 1.0 / 16},
		{name: "lower-right", xmin: 0.25, xmax: 1, ymin: 0, ymax: 0.25, want: 5.0 / 32},
		{name: "upper-left", xmin: 0, xmax: 0.25, ymin: 0.25, ymax: 1, want: 5.0 / 32},
		{name: "upper-right", xmin: 0.25, xmax: 1, ymin: 0.25, ymax: 1, want: 1.0 / 8},
	}
	for _, reverse := range []bool{false, true} {
		points := append([]PaintPoint(nil), polygon...)
		if reverse {
			for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
				points[left], points[right] = points[right], points[left]
			}
		}
		whole := rasterExactClippedPolygonArea(points, nil)
		if whole != 0.5 {
			t.Errorf("reverse winding %v: whole triangle area = %.17g, want 0.5", reverse, whole)
		}
		total := 0.0
		for _, cell := range cells {
			planes := []rasterExactClipPlane{
				{axis: 0, boundary: cell.xmin, keepGreater: true},
				{axis: 0, boundary: cell.xmax, keepGreater: false},
				{axis: 1, boundary: cell.ymin, keepGreater: true},
				{axis: 1, boundary: cell.ymax, keepGreater: false},
			}
			// Repeat the outer-edge constraints to exercise inclusive classification of coincident edges and vertices.
			if cell.xmin == 0 {
				planes = append(planes, rasterExactClipPlane{axis: 0, boundary: 0, keepGreater: true})
			}
			if cell.ymin == 0 {
				planes = append(planes, rasterExactClipPlane{axis: 1, boundary: 0, keepGreater: true})
			}
			got := rasterExactClippedPolygonArea(points, planes)
			if got != cell.want {
				t.Errorf("reverse winding %v, %s: area = %.17g, want %.17g", reverse, cell.name, got, cell.want)
			}
			total += got
		}
		if total != whole {
			t.Errorf("reverse winding %v: vertex/edge-aligned partition sum = %.17g, whole area = %.17g", reverse, total, whole)
		}
	}
}

// TestRasterExactClippedPolygonAreaIsInvariantToAllFourPlaneOrders verifies the area result for every
// ordering of four distinct axis-aligned clipping planes on a rectangle.
func TestRasterExactClippedPolygonAreaIsInvariantToAllFourPlaneOrders(t *testing.T) {
	polygon := []PaintPoint{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
		{X: 0, Y: 1},
	}
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: 0.25, keepGreater: true},
		{axis: 0, boundary: 0.75, keepGreater: false},
		{axis: 1, boundary: 0.125, keepGreater: true},
		{axis: 1, boundary: 0.625, keepGreater: false},
	}
	const want = 0.25
	for _, reverse := range []bool{false, true} {
		points := append([]PaintPoint(nil), polygon...)
		if reverse {
			for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
				points[left], points[right] = points[right], points[left]
			}
		}
		permutations := 0
		var visit func(int)
		visit = func(index int) {
			if index == len(planes) {
				got := rasterExactClippedPolygonArea(points, planes)
				if got != want {
					t.Errorf("reverse winding %v, permutation %d: area = %.17g, want %.17g; planes = %#v", reverse, permutations, got, want, planes)
				}
				permutations++
				return
			}
			for i := index; i < len(planes); i++ {
				planes[index], planes[i] = planes[i], planes[index]
				visit(index + 1)
				planes[index], planes[i] = planes[i], planes[index]
			}
		}
		visit(0)
		if permutations != 24 {
			t.Errorf("reverse winding %v: visited %d plane orders, want 24", reverse, permutations)
		}
	}
}

// TestRasterExactClippedPolygonAreaIsInvariantToRepeatedConstraintMultiplicity verifies that repeating
// an already-applied clipping plane any number of times does not change the clipped polygon area.
func TestRasterExactClippedPolygonAreaIsInvariantToRepeatedConstraintMultiplicity(t *testing.T) {
	polygon := []PaintPoint{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
		{X: 0, Y: 1},
	}
	base := []rasterExactClipPlane{
		{axis: 0, boundary: 0.25, keepGreater: true},
		{axis: 0, boundary: 0.75, keepGreater: false},
		{axis: 1, boundary: 0.125, keepGreater: true},
		{axis: 1, boundary: 0.625, keepGreater: false},
	}
	const want = 0.25
	sequences := []struct {
		name   string
		planes []rasterExactClipPlane
	}{
		{name: "single application", planes: append([]rasterExactClipPlane(nil), base...)},
		{name: "each plane repeated twice", planes: []rasterExactClipPlane{
			base[0], base[0], base[1], base[1], base[2], base[2], base[3], base[3],
		}},
		{name: "repetitions interleaved", planes: []rasterExactClipPlane{
			base[2], base[0], base[3], base[1], base[2], base[0], base[3], base[1],
		}},
		{name: "high multiplicity", planes: []rasterExactClipPlane{
			base[3], base[1], base[0], base[2],
			base[0], base[1], base[2], base[3],
			base[2], base[3], base[1], base[0],
			base[1], base[0], base[3], base[2],
		}},
	}
	for _, reverse := range []bool{false, true} {
		points := append([]PaintPoint(nil), polygon...)
		if reverse {
			for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
				points[left], points[right] = points[right], points[left]
			}
		}
		for _, sequence := range sequences {
			t.Run(fmt.Sprintf("%s/reverse=%v", sequence.name, reverse), func(t *testing.T) {
				got := rasterExactClippedPolygonArea(points, sequence.planes)
				if got != want {
					t.Errorf("area = %.17g, want %.17g; constraints = %#v", got, want, sequence.planes)
				}
			})
		}
	}
}

// TestRasterExactClippedPolygonAreaIsInvariantToPlaneOrderForLineIntersection verifies that every
// clipping-plane order produces zero area when the intersection collapses to a boundary-aligned line.
func TestRasterExactClippedPolygonAreaIsInvariantToPlaneOrderForLineIntersection(t *testing.T) {
	polygon := []PaintPoint{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
		{X: 0, Y: 1},
	}
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: 0.5, keepGreater: true},
		{axis: 0, boundary: 0.5, keepGreater: false},
		{axis: 1, boundary: 0.25, keepGreater: true},
		{axis: 1, boundary: 0.75, keepGreater: false},
	}
	for _, reverse := range []bool{false, true} {
		points := append([]PaintPoint(nil), polygon...)
		if reverse {
			for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
				points[left], points[right] = points[right], points[left]
			}
		}
		permutations := 0
		var visit func(int)
		visit = func(index int) {
			if index == len(planes) {
				got := rasterExactClippedPolygonArea(points, planes)
				if got != 0 {
					t.Errorf("reverse winding %v, permutation %d: line intersection area = %.17g, want 0; planes = %#v", reverse, permutations, got, planes)
				}
				permutations++
				return
			}
			for i := index; i < len(planes); i++ {
				planes[index], planes[i] = planes[i], planes[index]
				visit(index + 1)
				planes[index], planes[i] = planes[i], planes[index]
			}
		}
		visit(0)
		if permutations != 24 {
			t.Errorf("reverse winding %v: visited %d plane orders, want 24", reverse, permutations)
		}
	}
}

// TestRasterExactClippedPolygonAreaIsInvariantToPlaneOrderForPointIntersection verifies that every
// clipping-plane order produces zero area when the intersection collapses to a single point.
func TestRasterExactClippedPolygonAreaIsInvariantToPlaneOrderForPointIntersection(t *testing.T) {
	polygon := []PaintPoint{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
		{X: 0, Y: 1},
	}
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: 0.5, keepGreater: true},
		{axis: 0, boundary: 0.5, keepGreater: false},
		{axis: 1, boundary: 0.5, keepGreater: true},
		{axis: 1, boundary: 0.5, keepGreater: false},
	}
	for _, reverse := range []bool{false, true} {
		points := append([]PaintPoint(nil), polygon...)
		if reverse {
			for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
				points[left], points[right] = points[right], points[left]
			}
		}
		permutations := 0
		var visit func(int)
		visit = func(index int) {
			if index == len(planes) {
				got := rasterExactClippedPolygonArea(points, planes)
				if got != 0 {
					t.Errorf("reverse winding %v, permutation %d: point intersection area = %.17g, want 0; planes = %#v", reverse, permutations, got, planes)
				}
				permutations++
				return
			}
			for i := index; i < len(planes); i++ {
				planes[index], planes[i] = planes[i], planes[index]
				visit(index + 1)
				planes[index], planes[i] = planes[i], planes[index]
			}
		}
		visit(0)
		if permutations != 24 {
			t.Errorf("reverse winding %v: visited %d plane orders, want 24", reverse, permutations)
		}
	}
}

// TestRasterExactClippedPolygonAreaIsInvariantToPlaneOrderForULPThinIntersection verifies that
// plane ordering preserves a positive-area intersection only one representable X step wide.
func TestRasterExactClippedPolygonAreaIsInvariantToPlaneOrderForULPThinIntersection(t *testing.T) {
	xmin := 0.5
	xmax := math.Nextafter(xmin, math.Inf(1))
	polygon := []PaintPoint{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
		{X: 0, Y: 1},
	}
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: xmin, keepGreater: true},
		{axis: 0, boundary: xmax, keepGreater: false},
		{axis: 1, boundary: 0.25, keepGreater: true},
		{axis: 1, boundary: 0.75, keepGreater: false},
	}
	want := (xmax - xmin) * 0.5
	for _, reverse := range []bool{false, true} {
		points := append([]PaintPoint(nil), polygon...)
		if reverse {
			for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
				points[left], points[right] = points[right], points[left]
			}
		}
		permutations := 0
		var visit func(int)
		visit = func(index int) {
			if index == len(planes) {
				got := rasterExactClippedPolygonArea(points, planes)
				if got != want {
					t.Errorf("reverse winding %v, permutation %d: ULP-thin area = %.17g, want %.17g; planes = %#v", reverse, permutations, got, want, planes)
				}
				permutations++
				return
			}
			for i := index; i < len(planes); i++ {
				planes[index], planes[i] = planes[i], planes[index]
				visit(index + 1)
				planes[index], planes[i] = planes[i], planes[index]
			}
		}
		visit(0)
		if permutations != 24 {
			t.Errorf("reverse winding %v: visited %d plane orders, want 24", reverse, permutations)
		}
	}
}

// TestRasterExactClippedPolygonAreaIsInvariantToPlaneOrderForULPThinIntersectionOnBothAxes
// verifies one-ULP-wide positive intersections for both axes, windings, cyclic starts, and plane orders.
func TestRasterExactClippedPolygonAreaIsInvariantToPlaneOrderForULPThinIntersectionOnBothAxes(t *testing.T) {
	lower := 0.5
	upper := math.Nextafter(lower, math.Inf(1))
	basePolygon := []PaintPoint{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
		{X: 0, Y: 1},
	}
	for _, tc := range []struct {
		name     string
		thinAxis int
	}{
		{name: "thin on X", thinAxis: 0},
		{name: "thin on Y", thinAxis: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			basePlanes := []rasterExactClipPlane{
				{axis: tc.thinAxis, boundary: lower, keepGreater: true},
				{axis: tc.thinAxis, boundary: upper, keepGreater: false},
				{axis: 1 - tc.thinAxis, boundary: 0.25, keepGreater: true},
				{axis: 1 - tc.thinAxis, boundary: 0.75, keepGreater: false},
			}
			want := (upper - lower) * 0.5
			for rotation := range basePolygon {
				for _, reverse := range []bool{false, true} {
					points := make([]PaintPoint, len(basePolygon))
					for i := range points {
						points[i] = basePolygon[(rotation+i)%len(basePolygon)]
					}
					if reverse {
						for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
							points[left], points[right] = points[right], points[left]
						}
					}
					planes := append([]rasterExactClipPlane(nil), basePlanes...)
					permutations := 0
					var visit func(int)
					visit = func(index int) {
						if index == len(planes) {
							got := rasterExactClippedPolygonArea(points, planes)
							if got != want {
								t.Errorf("rotation %d, reverse winding %v, permutation %d: area = %.17g, want %.17g; planes = %#v", rotation, reverse, permutations, got, want, planes)
							}
							permutations++
							return
						}
						for i := index; i < len(planes); i++ {
							planes[index], planes[i] = planes[i], planes[index]
							visit(index + 1)
							planes[index], planes[i] = planes[i], planes[index]
						}
					}
					visit(0)
					if permutations != 24 {
						t.Errorf("rotation %d, reverse winding %v: visited %d plane orders, want 24", rotation, reverse, permutations)
					}
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaPreservesNegativeULPThinIntersections verifies exact area
// preservation for one-ULP strips around a negative coordinate on both axes.
func TestRasterExactClippedPolygonAreaPreservesNegativeULPThinIntersections(t *testing.T) {
	lower := -0.5
	upper := math.Nextafter(lower, math.Inf(1))
	basePolygon := []PaintPoint{
		{X: -1, Y: -1},
		{X: 1, Y: -1},
		{X: 1, Y: 1},
		{X: -1, Y: 1},
	}
	for _, tc := range []struct {
		name     string
		thinAxis int
	}{
		{name: "negative thin X", thinAxis: 0},
		{name: "negative thin Y", thinAxis: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			basePlanes := []rasterExactClipPlane{
				{axis: tc.thinAxis, boundary: lower, keepGreater: true},
				{axis: tc.thinAxis, boundary: upper, keepGreater: false},
				{axis: 1 - tc.thinAxis, boundary: -0.75, keepGreater: true},
				{axis: 1 - tc.thinAxis, boundary: 0.25, keepGreater: false},
			}
			want := (upper - lower) * 1.0
			for rotation := range basePolygon {
				for _, reverse := range []bool{false, true} {
					points := make([]PaintPoint, len(basePolygon))
					for i := range points {
						points[i] = basePolygon[(rotation+i)%len(basePolygon)]
					}
					if reverse {
						for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
							points[left], points[right] = points[right], points[left]
						}
					}
					planes := append([]rasterExactClipPlane(nil), basePlanes...)
					permutations := 0
					var visit func(int)
					visit = func(index int) {
						if index == len(planes) {
							got := rasterExactClippedPolygonArea(points, planes)
							if got != want {
								t.Errorf("rotation %d, reverse winding %v, permutation %d: area = %.17g, want %.17g; planes = %#v", rotation, reverse, permutations, got, want, planes)
							}
							permutations++
							return
						}
						for i := index; i < len(planes); i++ {
							planes[index], planes[i] = planes[i], planes[index]
							visit(index + 1)
							planes[index], planes[i] = planes[i], planes[index]
						}
					}
					visit(0)
					if permutations != 24 {
						t.Errorf("rotation %d, reverse winding %v: visited %d plane orders, want 24", rotation, reverse, permutations)
					}
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaPreservesULPThinIntersectionsAcrossCoordinateScales
// verifies adjacent-float strips at several positive and negative magnitudes on both axes.
func TestRasterExactClippedPolygonAreaPreservesULPThinIntersectionsAcrossCoordinateScales(t *testing.T) {
	basePolygon := []PaintPoint{
		{X: -16, Y: -16},
		{X: 16, Y: -16},
		{X: 16, Y: 16},
		{X: -16, Y: 16},
	}
	centers := []struct {
		name  string
		value float64
	}{
		{name: "negative-eight", value: -8},
		{name: "negative-one", value: -1},
		{name: "negative-half", value: -0.5},
		{name: "positive-half", value: 0.5},
		{name: "positive-one", value: 1},
		{name: "positive-eight", value: 8},
	}
	for _, center := range centers {
		t.Run(center.name, func(t *testing.T) {
			lower := center.value
			upper := math.Nextafter(lower, math.Inf(1))
			want := upper - lower
			for axis := 0; axis < 2; axis++ {
				planesBase := []rasterExactClipPlane{
					{axis: axis, boundary: lower, keepGreater: true},
					{axis: axis, boundary: upper, keepGreater: false},
					{axis: 1 - axis, boundary: -0.25, keepGreater: true},
					{axis: 1 - axis, boundary: 0.75, keepGreater: false},
				}
				for rotation := range basePolygon {
					for _, reverse := range []bool{false, true} {
						points := make([]PaintPoint, len(basePolygon))
						for i := range points {
							points[i] = basePolygon[(rotation+i)%len(basePolygon)]
						}
						if reverse {
							for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
								points[left], points[right] = points[right], points[left]
							}
						}
						planes := append([]rasterExactClipPlane(nil), planesBase...)
						permutations := 0
						var visit func(int)
						visit = func(index int) {
							if index == len(planes) {
								got := rasterExactClippedPolygonArea(points, planes)
								if got != want {
									t.Errorf("axis %d, rotation %d, reverse winding %v, permutation %d: center %.17g area = %.17g, want %.17g; planes = %#v", axis, rotation, reverse, permutations, center.value, got, want, planes)
								}
								permutations++
								return
							}
							for i := index; i < len(planes); i++ {
								planes[index], planes[i] = planes[i], planes[index]
								visit(index + 1)
								planes[index], planes[i] = planes[i], planes[index]
							}
						}
						visit(0)
						if permutations != 24 {
							t.Errorf("axis %d, rotation %d, reverse winding %v: visited %d plane orders, want 24", axis, rotation, reverse, permutations)
						}
					}
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaPreservesULPThinIntersectionsAcrossExtremeScales
// covers subnormal through very large finite coordinates on both clipping axes.
func TestRasterExactClippedPolygonAreaPreservesULPThinIntersectionsAcrossExtremeScales(t *testing.T) {
	centers := []struct {
		name  string
		value float64
	}{
		{name: "zero-to-min-subnormal", value: 0},
		{name: "negative-min-normal", value: -math.SmallestNonzeroFloat64 * 0x1p52},
		{name: "positive-min-normal", value: math.SmallestNonzeroFloat64 * 0x1p52},
		{name: "negative-two-to-minus-500", value: -math.Ldexp(1, -500)},
		{name: "positive-two-to-minus-500", value: math.Ldexp(1, -500)},
		{name: "negative-two-to-500", value: -math.Ldexp(1, 500)},
		{name: "positive-two-to-500", value: math.Ldexp(1, 500)},
		{name: "negative-two-to-1022", value: -math.Ldexp(1, 1022)},
		{name: "positive-two-to-1022", value: math.Ldexp(1, 1022)},
	}
	for _, center := range centers {
		t.Run(center.name, func(t *testing.T) {
			lower := center.value
			upper := math.Nextafter(lower, math.Inf(1))
			delta := upper - lower
			if !(delta > 0) || math.IsInf(upper, 0) {
				t.Fatalf("invalid finite adjacent-float interval: lower=%.17g upper=%.17g delta=%.17g", lower, upper, delta)
			}
			radius := delta * 8
			want := math.Min(1, delta)
			for axis := 0; axis < 2; axis++ {
				var polygon []PaintPoint
				var planesBase []rasterExactClipPlane
				if axis == 0 {
					polygon = []PaintPoint{
						{X: lower - radius, Y: -1},
						{X: upper + radius, Y: -1},
						{X: upper + radius, Y: 1},
						{X: lower - radius, Y: 1},
					}
					planesBase = []rasterExactClipPlane{
						{axis: 0, boundary: lower, keepGreater: true},
						{axis: 0, boundary: upper, keepGreater: false},
						{axis: 1, boundary: -0.5, keepGreater: true},
						{axis: 1, boundary: 0.5, keepGreater: false},
					}
				} else {
					polygon = []PaintPoint{
						{X: -1, Y: lower - radius},
						{X: 1, Y: lower - radius},
						{X: 1, Y: upper + radius},
						{X: -1, Y: upper + radius},
					}
					planesBase = []rasterExactClipPlane{
						{axis: 1, boundary: lower, keepGreater: true},
						{axis: 1, boundary: upper, keepGreater: false},
						{axis: 0, boundary: -0.5, keepGreater: true},
						{axis: 0, boundary: 0.5, keepGreater: false},
					}
				}
				for rotation := range polygon {
					for _, reverse := range []bool{false, true} {
						points := make([]PaintPoint, len(polygon))
						for i := range points {
							points[i] = polygon[(rotation+i)%len(polygon)]
						}
						if reverse {
							for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
								points[left], points[right] = points[right], points[left]
							}
						}
						planes := append([]rasterExactClipPlane(nil), planesBase...)
						permutations := 0
						var visit func(int)
						visit = func(index int) {
							if index == len(planes) {
								got := rasterExactClippedPolygonArea(points, planes)
								if got != want {
									t.Errorf("axis %d, rotation %d, reverse %v, permutation %d: center %.17g delta %.17g area %.17g, want %.17g", axis, rotation, reverse, permutations, center.value, delta, got, want)
								}
								permutations++
								return
							}
							for i := index; i < len(planes); i++ {
								planes[index], planes[i] = planes[i], planes[index]
								visit(index + 1)
								planes[index], planes[i] = planes[i], planes[index]
							}
						}
						visit(0)
						if permutations != 24 {
							t.Errorf("axis %d, rotation %d, reverse %v: visited %d plane orders, want 24", axis, rotation, reverse, permutations)
						}
					}
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaPreservesULPThinIntersectionsWithCoincidentEdges
// verifies exact area when orthogonal clipping planes coincide with polygon edges.
func TestRasterExactClippedPolygonAreaPreservesULPThinIntersectionsWithCoincidentEdges(t *testing.T) {
	centers := []struct {
		name  string
		value float64
	}{
		{name: "zero-subnormal", value: 0},
		{name: "negative-min-normal", value: -math.Ldexp(1, -1022)},
		{name: "positive-min-normal", value: math.Ldexp(1, -1022)},
		{name: "negative-small", value: -math.Ldexp(1, -500)},
		{name: "positive-small", value: math.Ldexp(1, -500)},
		{name: "negative-large", value: -math.Ldexp(1, 500)},
		{name: "positive-large", value: math.Ldexp(1, 500)},
		{name: "negative-near-max", value: -math.Ldexp(1, 1022)},
		{name: "positive-near-max", value: math.Ldexp(1, 1022)},
	}
	for _, center := range centers {
		t.Run(center.name, func(t *testing.T) {
			lower := center.value
			upper := math.Nextafter(lower, math.Inf(1))
			delta := upper - lower
			want := math.Min(1, delta*2)
			for axis := 0; axis < 2; axis++ {
				var polygon []PaintPoint
				var planesBase []rasterExactClipPlane
				if axis == 0 {
					polygon = []PaintPoint{
						{X: lower - delta*8, Y: -1},
						{X: upper + delta*8, Y: -1},
						{X: upper + delta*8, Y: 1},
						{X: lower - delta*8, Y: 1},
					}
					planesBase = []rasterExactClipPlane{
						{axis: 0, boundary: lower, keepGreater: true},
						{axis: 0, boundary: upper, keepGreater: false},
						{axis: 1, boundary: -1, keepGreater: true},
						{axis: 1, boundary: 1, keepGreater: false},
					}
				} else {
					polygon = []PaintPoint{
						{X: -1, Y: lower - delta*8},
						{X: 1, Y: lower - delta*8},
						{X: 1, Y: upper + delta*8},
						{X: -1, Y: upper + delta*8},
					}
					planesBase = []rasterExactClipPlane{
						{axis: 1, boundary: lower, keepGreater: true},
						{axis: 1, boundary: upper, keepGreater: false},
						{axis: 0, boundary: -1, keepGreater: true},
						{axis: 0, boundary: 1, keepGreater: false},
					}
				}
				for rotation := range polygon {
					for _, reverse := range []bool{false, true} {
						points := make([]PaintPoint, len(polygon))
						for i := range points {
							points[i] = polygon[(rotation+i)%len(polygon)]
						}
						if reverse {
							for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
								points[left], points[right] = points[right], points[left]
							}
						}
						planes := append([]rasterExactClipPlane(nil), planesBase...)
						permutations := 0
						var visit func(int)
						visit = func(index int) {
							if index == len(planes) {
								got := rasterExactClippedPolygonArea(points, planes)
								if got != want {
									t.Errorf("axis %d, rotation %d, reverse %v, permutation %d: center %.17g delta %.17g area %.17g, want %.17g", axis, rotation, reverse, permutations, center.value, delta, got, want)
								}
								permutations++
								return
							}
							for i := index; i < len(planes); i++ {
								planes[index], planes[i] = planes[i], planes[index]
								visit(index + 1)
								planes[index], planes[i] = planes[i], planes[index]
							}
						}
						visit(0)
						if permutations != 24 {
							t.Errorf("axis %d, rotation %d, reverse %v: visited %d plane orders, want 24", axis, rotation, reverse, permutations)
						}
					}
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaPreservesNormalizedCapAcrossPlaneOrders verifies
// that clipping intersections whose geometric area exceeds one remain normalized to one,
// independently of polygon ordering and clipping-plane ordering.
func TestRasterExactClippedPolygonAreaPreservesNormalizedCapAcrossPlaneOrders(t *testing.T) {
	polygon := []PaintPoint{
		{X: -4, Y: -3},
		{X: 4, Y: -3},
		{X: 4, Y: 3},
		{X: -4, Y: 3},
	}
	planesBase := []rasterExactClipPlane{
		{axis: 0, boundary: -2, keepGreater: true},
		{axis: 0, boundary: 2, keepGreater: false},
		{axis: 1, boundary: -1, keepGreater: true},
		{axis: 1, boundary: 1, keepGreater: false},
	}
	// The clipped rectangle has geometric area 8, but this helper returns
	// normalized coverage capped at one.
	const want = 1.0
	for rotation := range polygon {
		for _, reverse := range []bool{false, true} {
			points := make([]PaintPoint, len(polygon))
			for i := range points {
				points[i] = polygon[(rotation+i)%len(polygon)]
			}
			if reverse {
				for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
					points[left], points[right] = points[right], points[left]
				}
			}
			planes := append([]rasterExactClipPlane(nil), planesBase...)
			permutations := 0
			var visit func(int)
			visit = func(index int) {
				if index == len(planes) {
					got := rasterExactClippedPolygonArea(points, planes)
					if got != want {
						t.Errorf("rotation %d, reverse %v, permutation %d: normalized area = %.17g, want %.17g", rotation, reverse, permutations, got, want)
					}
					permutations++
					return
				}
				for i := index; i < len(planes); i++ {
					planes[index], planes[i] = planes[i], planes[index]
					visit(index + 1)
					planes[index], planes[i] = planes[i], planes[index]
				}
			}
			visit(0)
			if permutations != 24 {
				t.Errorf("rotation %d, reverse %v: visited %d plane orders, want 24", rotation, reverse, permutations)
			}
		}
	}
}

// TestRasterExactClippedPolygonAreaPreservesValuesAroundNormalizedCap verifies
// the exact transition immediately below, at, and above unit normalized coverage.
func TestRasterExactClippedPolygonAreaPreservesValuesAroundNormalizedCap(t *testing.T) {
	below := math.Nextafter(1, 0)
	above := math.Nextafter(1, math.Inf(1))
	cases := []struct {
		name  string
		width float64
		want  float64
	}{
		{name: "one-ulp-below", width: below, want: below},
		{name: "exactly-one", width: 1, want: 1},
		{name: "one-ulp-above", width: above, want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			polygon := []PaintPoint{
				{X: 0, Y: 0},
				{X: tc.width, Y: 0},
				{X: tc.width, Y: 1},
				{X: 0, Y: 1},
			}
			planesBase := []rasterExactClipPlane{
				{axis: 0, boundary: 0, keepGreater: true},
				{axis: 0, boundary: tc.width, keepGreater: false},
				{axis: 1, boundary: 0, keepGreater: true},
				{axis: 1, boundary: 1, keepGreater: false},
			}
			for rotation := range polygon {
				for _, reverse := range []bool{false, true} {
					points := make([]PaintPoint, len(polygon))
					for i := range points {
						points[i] = polygon[(rotation+i)%len(polygon)]
					}
					if reverse {
						for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
							points[left], points[right] = points[right], points[left]
						}
					}
					planes := append([]rasterExactClipPlane(nil), planesBase...)
					permutations := 0
					var visit func(int)
					visit = func(index int) {
						if index == len(planes) {
							got := rasterExactClippedPolygonArea(points, planes)
							if got != tc.want {
								t.Errorf("rotation %d, reverse %v, permutation %d: normalized area = %.17g, want %.17g", rotation, reverse, permutations, got, tc.want)
							}
							permutations++
							return
						}
						for i := index; i < len(planes); i++ {
							planes[index], planes[i] = planes[i], planes[index]
							visit(index + 1)
							planes[index], planes[i] = planes[i], planes[index]
						}
					}
					visit(0)
					if permutations != 24 {
						t.Errorf("rotation %d, reverse %v: visited %d plane orders, want 24", rotation, reverse, permutations)
					}
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaCapsNonRectangularIntersections verifies
// normalized saturation for a triangular intersection, not only rectangles.
func TestRasterExactClippedPolygonAreaCapsNonRectangularIntersections(t *testing.T) {
	polygon := []PaintPoint{
		{X: -2, Y: -2},
		{X: 4, Y: -2},
		{X: -2, Y: 4},
	}
	planesBase := []rasterExactClipPlane{
		{axis: 0, boundary: -1, keepGreater: true},
		{axis: 0, boundary: 2, keepGreater: false},
		{axis: 1, boundary: -1, keepGreater: true},
		{axis: 1, boundary: 2, keepGreater: false},
	}
	// The clipped right triangle has geometric area 4.5; normalized coverage
	// must remain saturated at one for every equivalent input ordering.
	const want = 1.0
	for rotation := range polygon {
		for _, reverse := range []bool{false, true} {
			points := make([]PaintPoint, len(polygon))
			for i := range points {
				points[i] = polygon[(rotation+i)%len(polygon)]
			}
			if reverse {
				for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
					points[left], points[right] = points[right], points[left]
				}
			}
			planes := append([]rasterExactClipPlane(nil), planesBase...)
			permutations := 0
			var visit func(int)
			visit = func(index int) {
				if index == len(planes) {
					got := rasterExactClippedPolygonArea(points, planes)
					if got != want {
						t.Errorf("rotation %d, reverse %v, permutation %d: normalized triangular area = %.17g, want %.17g", rotation, reverse, permutations, got, want)
					}
					permutations++
					return
				}
				for i := index; i < len(planes); i++ {
					planes[index], planes[i] = planes[i], planes[index]
					visit(index + 1)
					planes[index], planes[i] = planes[i], planes[index]
				}
			}
			visit(0)
			if permutations != 24 {
				t.Errorf("rotation %d, reverse %v: visited %d plane orders, want 24", rotation, reverse, permutations)
			}
		}
	}
}

// TestRasterExactClippedPolygonAreaHandlesNonRectangularDegenerateIntersections
// verifies that triangular intersections collapsing to a segment, a point, or
// the empty set consistently have zero area regardless of clipping order.
func TestRasterExactClippedPolygonAreaHandlesNonRectangularDegenerateIntersections(t *testing.T) {
	polygon := []PaintPoint{
		{X: 0, Y: 0},
		{X: 2, Y: 0},
		{X: 0, Y: 2},
	}
	cases := []struct {
		name   string
		planes []rasterExactClipPlane
	}{
		{
			name: "line",
			planes: []rasterExactClipPlane{
				{axis: 0, boundary: 1, keepGreater: true},
				{axis: 0, boundary: 1, keepGreater: false},
				{axis: 1, boundary: 0, keepGreater: true},
				{axis: 1, boundary: 2, keepGreater: false},
			},
		},
		{
			name: "point",
			planes: []rasterExactClipPlane{
				{axis: 0, boundary: 1, keepGreater: true},
				{axis: 0, boundary: 2, keepGreater: false},
				{axis: 1, boundary: 1, keepGreater: true},
				{axis: 1, boundary: 2, keepGreater: false},
			},
		},
		{
			name: "empty",
			planes: []rasterExactClipPlane{
				{axis: 0, boundary: 2, keepGreater: true},
				{axis: 0, boundary: 3, keepGreater: false},
				{axis: 1, boundary: 0, keepGreater: true},
				{axis: 1, boundary: 2, keepGreater: false},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for rotation := range polygon {
				for _, reverse := range []bool{false, true} {
					points := make([]PaintPoint, len(polygon))
					for i := range points {
						points[i] = polygon[(rotation+i)%len(polygon)]
					}
					if reverse {
						for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
							points[left], points[right] = points[right], points[left]
						}
					}
					planes := append([]rasterExactClipPlane(nil), tc.planes...)
					permutations := 0
					var visit func(int)
					visit = func(index int) {
						if index == len(planes) {
							if got := rasterExactClippedPolygonArea(points, planes); got != 0 {
								t.Errorf("rotation %d, reverse %v, permutation %d: degenerate area = %.17g, want 0", rotation, reverse, permutations, got)
							}
							permutations++
							return
						}
						for i := index; i < len(planes); i++ {
							planes[index], planes[i] = planes[i], planes[index]
							visit(index + 1)
							planes[index], planes[i] = planes[i], planes[index]
						}
					}
					visit(0)
					if permutations != 24 {
						t.Errorf("rotation %d, reverse %v: visited %d plane orders, want 24", rotation, reverse, permutations)
					}
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaRejectsInvalidPlanesInEveryOrder verifies
// invalid constraints are rejected regardless of where they occur in the
// clipping sequence, including after earlier planes have changed the polygon.
func TestRasterExactClippedPolygonAreaRejectsInvalidPlanesInEveryOrder(t *testing.T) {
	polygon := []PaintPoint{
		{X: -1, Y: -1},
		{X: 2, Y: -1},
		{X: 2, Y: 2},
		{X: -1, Y: 2},
	}
	valid := []rasterExactClipPlane{
		{axis: 0, boundary: 0, keepGreater: true},
		{axis: 0, boundary: 1, keepGreater: false},
		{axis: 1, boundary: 0, keepGreater: true},
	}
	invalid := []struct {
		name  string
		plane rasterExactClipPlane
	}{
		{name: "invalid axis", plane: rasterExactClipPlane{axis: 2, boundary: 0.5, keepGreater: true}},
		{name: "nan boundary", plane: rasterExactClipPlane{axis: 0, boundary: math.NaN(), keepGreater: true}},
		{name: "positive infinity boundary", plane: rasterExactClipPlane{axis: 1, boundary: math.Inf(1), keepGreater: false}},
		{name: "negative infinity boundary", plane: rasterExactClipPlane{axis: 1, boundary: math.Inf(-1), keepGreater: true}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			planes := append(append([]rasterExactClipPlane(nil), valid...), tc.plane)
			permutations := 0
			var visit func(int)
			visit = func(index int) {
				if index == len(planes) {
					if got := rasterExactClippedPolygonArea(polygon, planes); got != 0 {
						t.Errorf("permutation %d: invalid-plane area = %.17g, want 0", permutations, got)
					}
					permutations++
					return
				}
				for i := index; i < len(planes); i++ {
					planes[index], planes[i] = planes[i], planes[index]
					visit(index + 1)
					planes[index], planes[i] = planes[i], planes[index]
				}
			}
			visit(0)
			if permutations != 24 {
				t.Errorf("visited %d plane orders, want 24", permutations)
			}
		})
	}
}

// TestRasterPolygonAxisClippingIsIdempotent verifies that applying an already
// satisfied axis-aligned half-plane does not add vertices or perturb crossings.
func TestRasterPolygonAxisClippingIsIdempotent(t *testing.T) {
	polygon := []PaintPoint{
		{X: -0.75, Y: 0.25},
		{X: 1.5, Y: -0.5},
		{X: 2.25, Y: 1.75},
		{X: -0.25, Y: 2.5},
	}
	for _, tc := range []struct {
		name        string
		axis        int
		boundary    float64
		keepGreater bool
	}{
		{name: "left half-plane", axis: 0, boundary: 0.25, keepGreater: true},
		{name: "right half-plane", axis: 0, boundary: 1.25, keepGreater: false},
		{name: "top half-plane", axis: 1, boundary: 0.5, keepGreater: true},
		{name: "bottom half-plane", axis: 1, boundary: 1.5, keepGreater: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			once := clipRasterPolygonAxis(polygon, tc.axis, tc.boundary, tc.keepGreater)
			if len(once) < 3 {
				t.Fatalf("first clipping produced %d vertices, want a polygon: %v", len(once), once)
			}
			twice := clipRasterPolygonAxis(once, tc.axis, tc.boundary, tc.keepGreater)
			if len(twice) != len(once) {
				t.Fatalf("repeated clipping produced %d vertices, want %d: once=%v twice=%v",
					len(twice), len(once), once, twice)
			}
			for i := range once {
				if twice[i] != once[i] {
					t.Errorf("vertex %d changed after repeated clipping: once=%+v twice=%+v",
						i, once[i], twice[i])
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaIsTranslationInvariant verifies that
// rational area accumulation is unchanged by a large common coordinate offset.
func TestRasterExactClippedPolygonAreaIsTranslationInvariant(t *testing.T) {
	const offset = float64(1 << 40)
	local := []PaintPoint{
		{X: 0, Y: 0},
		{X: 1.5, Y: 0},
		{X: 1.5, Y: 1},
		{X: 0, Y: 1},
	}
	localPlanes := []rasterExactClipPlane{
		{axis: 0, boundary: 0.25, keepGreater: true},
		{axis: 0, boundary: 1.25, keepGreater: false},
		{axis: 1, boundary: 0.125, keepGreater: true},
		{axis: 1, boundary: 0.875, keepGreater: false},
	}
	const want = 0.75
	if got := rasterExactClippedPolygonArea(local, localPlanes); got != want {
		t.Fatalf("local exact area = %.17g, want %.17g", got, want)
	}

	translated := make([]PaintPoint, len(local))
	for i, point := range local {
		translated[i] = PaintPoint{X: point.X + offset, Y: point.Y - offset}
	}
	translatedPlanes := append([]rasterExactClipPlane(nil), localPlanes...)
	for i := range translatedPlanes {
		if translatedPlanes[i].axis == 0 {
			translatedPlanes[i].boundary += offset
		} else {
			translatedPlanes[i].boundary -= offset
		}
	}
	for rotation := range translated {
		for _, reverse := range []bool{false, true} {
			points := make([]PaintPoint, len(translated))
			for i := range points {
				points[i] = translated[(rotation+i)%len(translated)]
			}
			if reverse {
				for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
					points[left], points[right] = points[right], points[left]
				}
			}
			if got := rasterExactClippedPolygonArea(points, translatedPlanes); got != want {
				t.Errorf("rotation %d, reverse %v: translated exact area = %.17g, want %.17g", rotation, reverse, got, want)
			}
		}
	}
}

// TestClipRasterPolygonAxisPreservesWindingAcrossPlaneOrders verifies that
// Sutherland-Hodgman clipping preserves the input polygon's winding while
// the four viewport constraints are applied in every order and from every
// cyclic starting vertex.
func TestClipRasterPolygonAxisPreservesWindingAcrossPlaneOrders(t *testing.T) {
	type clipPlane struct {
		axis        int
		boundary    float64
		keepGreater bool
	}
	planes := []clipPlane{
		{axis: 0, boundary: 0, keepGreater: true},
		{axis: 0, boundary: 1, keepGreater: false},
		{axis: 1, boundary: 0, keepGreater: true},
		{axis: 1, boundary: 1, keepGreater: false},
	}
	polygon := []PaintPoint{
		{X: -0.25, Y: 0.5},
		{X: 0.5, Y: -0.25},
		{X: 1.25, Y: 0.5},
		{X: 0.5, Y: 1.25},
	}
	signedArea := func(points []PaintPoint) float64 {
		if len(points) < 3 {
			return 0
		}
		origin := points[0]
		sum := 0.0
		for i, point := range points {
			next := points[(i+1)%len(points)]
			px, py := point.X-origin.X, point.Y-origin.Y
			nx, ny := next.X-origin.X, next.Y-origin.Y
			sum += px*ny - nx*py
		}
		return sum * 0.5
	}
	const wantMagnitude = 0.875
	const tolerance = 1e-12
	checked := 0
	var visit func(int)
	visit = func(index int) {
		if index == len(planes) {
			for _, reverse := range []bool{false, true} {
				winding := append([]PaintPoint(nil), polygon...)
				if reverse {
					for left, right := 0, len(winding)-1; left < right; left, right = left+1, right-1 {
						winding[left], winding[right] = winding[right], winding[left]
					}
				}
				for start := range winding {
					input := append([]PaintPoint(nil), winding[start:]...)
					input = append(input, winding[:start]...)
					clipped := append([]PaintPoint(nil), input...)
					for _, plane := range planes {
						clipped = clipRasterPolygonAxis(clipped, plane.axis, plane.boundary, plane.keepGreater)
					}
					want := wantMagnitude
					if reverse {
						want = -wantMagnitude
					}
					if got := signedArea(clipped); math.Abs(got-want) > tolerance {
						t.Errorf("reverse=%v start=%d permutation=%d: signed area %.17g, want %.17g; polygon=%+v",
							reverse, start, checked, got, want, clipped)
					}
				}
			}
			checked++
			return
		}
		for i := index; i < len(planes); i++ {
			planes[index], planes[i] = planes[i], planes[index]
			visit(index + 1)
			planes[index], planes[i] = planes[i], planes[index]
		}
	}
	visit(0)
	if checked != 24 {
		t.Fatalf("checked %d clipping orders, want 24", checked)
	}
}

// TestClipRasterPolygonAxisPreservesWindingAcrossLargeTranslations verifies
// signed-area orientation when the same clipped polygon is represented around
// large positive and negative coordinate origins.
func TestClipRasterPolygonAxisPreservesWindingAcrossLargeTranslations(t *testing.T) {
	type clipPlane struct {
		axis        int
		boundary    float64
		keepGreater bool
	}
	localPlanes := []clipPlane{
		{axis: 0, boundary: 0, keepGreater: true},
		{axis: 0, boundary: 1, keepGreater: false},
		{axis: 1, boundary: 0, keepGreater: true},
		{axis: 1, boundary: 1, keepGreater: false},
	}
	localPolygon := []PaintPoint{
		{X: -0.25, Y: 0.5},
		{X: 0.5, Y: -0.25},
		{X: 1.25, Y: 0.5},
		{X: 0.5, Y: 1.25},
	}
	signedArea := func(points []PaintPoint) float64 {
		if len(points) < 3 {
			return 0
		}
		origin := points[0]
		sum := 0.0
		for i, point := range points {
			next := points[(i+1)%len(points)]
			px, py := point.X-origin.X, point.Y-origin.Y
			nx, ny := next.X-origin.X, next.Y-origin.Y
			sum += px*ny - nx*py
		}
		return sum * 0.5
	}
	const wantMagnitude = 0.875
	const tolerance = 1e-12
	for _, offset := range []float64{float64(1 << 40), -float64(1 << 40)} {
		t.Run(fmt.Sprintf("offset-%g", offset), func(t *testing.T) {
			polygon := make([]PaintPoint, len(localPolygon))
			for i, point := range localPolygon {
				polygon[i] = PaintPoint{X: point.X + offset, Y: point.Y + offset}
			}
			planes := append([]clipPlane(nil), localPlanes...)
			for i := range planes {
				planes[i].boundary += offset
			}
			checked := 0
			var visit func(int)
			visit = func(index int) {
				if index == len(planes) {
					for _, reverse := range []bool{false, true} {
						winding := append([]PaintPoint(nil), polygon...)
						if reverse {
							for left, right := 0, len(winding)-1; left < right; left, right = left+1, right-1 {
								winding[left], winding[right] = winding[right], winding[left]
							}
						}
						for start := range winding {
							input := append([]PaintPoint(nil), winding[start:]...)
							input = append(input, winding[:start]...)
							clipped := append([]PaintPoint(nil), input...)
							for _, plane := range planes {
								clipped = clipRasterPolygonAxis(clipped, plane.axis, plane.boundary, plane.keepGreater)
							}
							want := wantMagnitude
							if reverse {
								want = -wantMagnitude
							}
							if got := signedArea(clipped); math.Abs(got-want) > tolerance {
								t.Errorf("reverse=%v start=%d order=%d: signed area %.17g, want %.17g; polygon=%+v",
									reverse, start, checked, got, want, clipped)
							}
						}
					}
					checked++
					return
				}
				for i := index; i < len(planes); i++ {
					planes[index], planes[i] = planes[i], planes[index]
					visit(index + 1)
					planes[index], planes[i] = planes[i], planes[index]
				}
			}
			visit(0)
			if checked != 24 {
				t.Fatalf("checked %d clipping orders, want 24", checked)
			}
		})
	}
}

// TestClipRasterPolygonAxisPinsTranslatedIntersectionsExactly verifies that
// large common coordinate offsets do not move an intersection off its exact
// clipping plane or perturb the independently interpolated coordinate.
func TestClipRasterPolygonAxisPinsTranslatedIntersectionsExactly(t *testing.T) {
	for _, offset := range []float64{float64(1 << 40), -float64(1 << 40), float64(1 << 50), -float64(1 << 50)} {
		for _, axis := range []int{0, 1} {
			for _, keepGreater := range []bool{false, true} {
				direction := "keep-less"
				if keepGreater {
					direction = "keep-greater"
				}
				t.Run(fmt.Sprintf("offset-%g/axis-%d/%s", offset, axis, direction), func(t *testing.T) {
					point := func(x, y float64) PaintPoint {
						if axis == 1 {
							x, y = y, x
						}
						return PaintPoint{X: offset + x, Y: offset + y}
					}
					polygon := []PaintPoint{
						point(0, 0),
						point(2, 2),
						point(2, 4),
					}
					boundary := offset + 1
					got := clipRasterPolygonAxis(polygon, axis, boundary, keepGreater)
					if len(got) < 3 {
						t.Fatalf("clipping produced %d vertices, want a polygon: %+v", len(got), got)
					}
					wantOther := []float64{offset + 1, offset + 2}
					found := make([]bool, len(wantOther))
					for i, vertex := range got {
						clippedCoordinate, otherCoordinate := vertex.X, vertex.Y
						if axis == 1 {
							clippedCoordinate, otherCoordinate = vertex.Y, vertex.X
						}
						if keepGreater && clippedCoordinate < boundary ||
							!keepGreater && clippedCoordinate > boundary {
							t.Errorf("vertex %d violates clipping half-plane: %+v", i, vertex)
						}
						if clippedCoordinate == boundary {
							for j, want := range wantOther {
								if otherCoordinate == want {
									found[j] = true
								}
							}
						}
					}
					for i, ok := range found {
						if !ok {
							t.Errorf("missing exact boundary intersection with other coordinate %.17g; polygon=%+v",
								wantOther[i], got)
						}
					}
				})
			}
		}
	}
}

// TestRasterExactClippedPolygonAreaIsTranslationInvariantAcrossBinades
// verifies exact clipped area around positive and negative floating-point
// binade boundaries, including the 2^52 range where float64 spacing is 1.
func TestRasterExactClippedPolygonAreaIsTranslationInvariantAcrossBinades(t *testing.T) {
	local := []PaintPoint{
		{X: 0, Y: 0},
		{X: 8, Y: 0},
		{X: 8, Y: 6},
		{X: 0, Y: 6},
	}
	localPlanes := []rasterExactClipPlane{
		{axis: 0, boundary: 2, keepGreater: true},
		{axis: 0, boundary: 6, keepGreater: false},
		{axis: 1, boundary: 1, keepGreater: true},
		{axis: 1, boundary: 5, keepGreater: false},
	}
	// The helper returns normalized coverage capped at one, not raw area.
	const want = 1.0
	if got := rasterExactClippedPolygonArea(local, localPlanes); got != want {
		t.Fatalf("origin exact area = %.17g, want %.17g", got, want)
	}

	for _, magnitude := range []float64{float64(1 << 40), float64(1 << 48), float64(1 << 50), float64(1 << 52)} {
		for _, sign := range []float64{-1, 1} {
			offset := sign * magnitude
			t.Run(fmt.Sprintf("offset-%g", offset), func(t *testing.T) {
				points := make([]PaintPoint, len(local))
				for i, point := range local {
					points[i] = PaintPoint{X: point.X + offset, Y: point.Y - offset}
				}
				planes := append([]rasterExactClipPlane(nil), localPlanes...)
				for i := range planes {
					if planes[i].axis == 0 {
						planes[i].boundary += offset
					} else {
						planes[i].boundary -= offset
					}
				}
				orders := 0
				var visit func(int)
				visit = func(index int) {
					if index == len(planes) {
						for rotation := range points {
							for _, reverse := range []bool{false, true} {
								ordered := make([]PaintPoint, len(points))
								for i := range ordered {
									ordered[i] = points[(rotation+i)%len(points)]
								}
								if reverse {
									for left, right := 0, len(ordered)-1; left < right; left, right = left+1, right-1 {
										ordered[left], ordered[right] = ordered[right], ordered[left]
									}
								}
								if got := rasterExactClippedPolygonArea(ordered, planes); got != want {
									t.Errorf("plane order %d, rotation %d, reverse %v: area %.17g, want %.17g",
										orders, rotation, reverse, got, want)
								}
							}
						}
						orders++
						return
					}
					for i := index; i < len(planes); i++ {
						planes[index], planes[i] = planes[i], planes[index]
						visit(index + 1)
						planes[index], planes[i] = planes[i], planes[index]
					}
				}
				visit(0)
				if orders != 24 {
					t.Fatalf("checked %d plane orders, want 24", orders)
				}
			})
		}
	}
}

// TestRasterExactClippedPolygonAreaConservesPartitionsAcrossBinadeEdges
// verifies exact area conservation for one-ULP grid cells immediately around
// positive and negative powers of two, where spacing changes across a binade.
func TestRasterExactClippedPolygonAreaConservesPartitionsAcrossBinadeEdges(t *testing.T) {
	centers := []struct {
		name  string
		value float64
	}{
		{name: "positive-2^52", value: math.Ldexp(1, 52)},
		{name: "negative-2^52", value: -math.Ldexp(1, 52)},
		{name: "positive-2^53", value: math.Ldexp(1, 53)},
		{name: "negative-2^53", value: -math.Ldexp(1, 53)},
		{name: "positive-2^100", value: math.Ldexp(1, 100)},
		{name: "negative-2^100", value: -math.Ldexp(1, 100)},
	}
	for _, tc := range centers {
		for largeAxis := 0; largeAxis < 2; largeAxis++ {
			t.Run(fmt.Sprintf("%s/large-axis-%d", tc.name, largeAxis), func(t *testing.T) {
				large0 := tc.value
				large1 := math.Nextafter(large0, math.Inf(1))
				large2 := math.Nextafter(large1, math.Inf(1))
				step0, step1 := large1-large0, large2-large1
				// Keep the normalized area at exactly one despite the large
				// ULPs by using a reciprocal, exactly representable extent
				// on the orthogonal axis.
				smallExtent := 1 / (step0 + step1)
				small0, small1, small2 := 0.0, smallExtent/2, smallExtent
				var x0, x1, x2, y0, y1, y2 float64
				if largeAxis == 0 {
					x0, x1, x2 = large0, large1, large2
					y0, y1, y2 = small0, small1, small2
				} else {
					x0, x1, x2 = small0, small1, small2
					y0, y1, y2 = large0, large1, large2
				}
				polygon := []PaintPoint{
					{X: x0, Y: y0},
					{X: x2, Y: y0},
					{X: x2, Y: y2},
					{X: x0, Y: y2},
				}
				wholeWant := 1.0
				if smallExtent <= 0 || math.IsInf(smallExtent, 0) || math.IsNaN(smallExtent) {
					t.Fatalf("invalid normalized orthogonal extent %.17g", smallExtent)
				}
				largeFractions := [2]float64{step0 / (step0 + step1), step1 / (step0 + step1)}
				smallFractions := [2]float64{(small1 - small0) / smallExtent, (small2 - small1) / smallExtent}
				var xFractions, yFractions [2]float64
				if largeAxis == 0 {
					xFractions, yFractions = largeFractions, smallFractions
				} else {
					xFractions, yFractions = smallFractions, largeFractions
				}
				cells := []struct {
					name                   string
					xmin, xmax, ymin, ymax float64
					want                   float64
				}{
					{name: "lower-left", xmin: x0, xmax: x1, ymin: y0, ymax: y1, want: xFractions[0] * yFractions[0]},
					{name: "lower-right", xmin: x1, xmax: x2, ymin: y0, ymax: y1, want: xFractions[1] * yFractions[0]},
					{name: "upper-left", xmin: x0, xmax: x1, ymin: y1, ymax: y2, want: xFractions[0] * yFractions[1]},
					{name: "upper-right", xmin: x1, xmax: x2, ymin: y1, ymax: y2, want: xFractions[1] * yFractions[1]},
				}
				for _, reverse := range []bool{false, true} {
					points := append([]PaintPoint(nil), polygon...)
					if reverse {
						for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
							points[left], points[right] = points[right], points[left]
						}
					}
					whole := rasterExactClippedPolygonArea(points, nil)
					if whole != wholeWant {
						t.Errorf("reverse %v: whole area %.17g, want %.17g", reverse, whole, wholeWant)
					}
					total := 0.0
					for _, cell := range cells {
						planes := []rasterExactClipPlane{
							{axis: 0, boundary: cell.xmin, keepGreater: true},
							{axis: 0, boundary: cell.xmax, keepGreater: false},
							{axis: 1, boundary: cell.ymin, keepGreater: true},
							{axis: 1, boundary: cell.ymax, keepGreater: false},
						}
						got := rasterExactClippedPolygonArea(points, planes)
						if got != cell.want {
							t.Errorf("reverse %v, %s: area %.17g, want %.17g", reverse, cell.name, got, cell.want)
						}
						total += got
					}
					if total != whole {
						t.Errorf("reverse %v: partition sum %.17g, whole area %.17g", reverse, total, whole)
					}
				}
			})
		}
	}
}

// TestRasterExactClippedPolygonAreaIsMonotonicAsConstraintsTighten verifies
// that adding axis-aligned half-plane constraints never increases coverage.
func TestRasterExactClippedPolygonAreaIsMonotonicAsConstraintsTighten(t *testing.T) {
	polygon := []PaintPoint{
		{X: -0.25, Y: -0.125},
		{X: 1.25, Y: 0.25},
		{X: 0.25, Y: 1.25},
	}
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: 0.125, keepGreater: true},
		{axis: 0, boundary: 0.875, keepGreater: false},
		{axis: 1, boundary: 0.125, keepGreater: true},
		{axis: 1, boundary: 0.875, keepGreater: false},
	}
	permutationCount := 0
	var visit func(int)
	visit = func(index int) {
		if index == len(planes) {
			permutationCount++
			for rotation := range polygon {
				for _, reverse := range []bool{false, true} {
					points := make([]PaintPoint, len(polygon))
					for i := range points {
						points[i] = polygon[(rotation+i)%len(polygon)]
					}
					if reverse {
						for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
							points[left], points[right] = points[right], points[left]
						}
					}
					previous := rasterExactClippedPolygonArea(points, nil)
					for prefix := 1; prefix <= len(planes); prefix++ {
						got := rasterExactClippedPolygonArea(points, planes[:prefix])
						if got > previous {
							t.Errorf("plane order %d, rotation %d, reverse %v, prefix %d: coverage increased from %.17g to %.17g",
								permutationCount, rotation, reverse, prefix, previous, got)
						}
						previous = got
					}
				}
			}
			return
		}
		for i := index; i < len(planes); i++ {
			planes[index], planes[i] = planes[i], planes[index]
			visit(index + 1)
			planes[index], planes[i] = planes[i], planes[index]
		}
	}
	visit(0)
	if permutationCount != 24 {
		t.Fatalf("checked %d plane orders, want 24", permutationCount)
	}
}

// TestRasterExactClippedPolygonAreaRoundsSubnormalCoverageCorrectly verifies
// exact rational areas at the float64 underflow and normal/subnormal boundaries.

// TestRasterExactClippedPolygonAreaIgnoresRedundantInputVertices verifies
// that zero-length boundary edges do not change exact polygon coverage.

// TestRasterExactClippedPolygonAreaIsInvariantToCollinearEdgeSubdivision
// verifies that inserting points along existing straight edges preserves area.
func TestRasterExactClippedPolygonAreaIsInvariantToCollinearEdgeSubdivision(t *testing.T) {
	base := []PaintPoint{
		{X: 0.125, Y: 0.25},
		{X: 0.875, Y: 0.25},
		{X: 0.75, Y: 0.875},
		{X: 0.25, Y: 0.75},
	}
	want := rasterExactClippedPolygonArea(base, nil)
	if want <= 0 || want >= 1 {
		t.Fatalf("fixture area = %.17g, want a value strictly between zero and one", want)
	}
	for rotation := range base {
		for _, reverse := range []bool{false, true} {
			points := make([]PaintPoint, len(base))
			for i := range points {
				points[i] = base[(rotation+i)%len(base)]
			}
			if reverse {
				for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
					points[left], points[right] = points[right], points[left]
				}
			}
			subdivided := make([]PaintPoint, 0, len(points)*4)
			for i, from := range points {
				to := points[(i+1)%len(points)]
				subdivided = append(subdivided, from)
				for _, numerator := range []float64{1, 2, 3} {
					fraction := numerator / 4
					subdivided = append(subdivided, PaintPoint{
						X: from.X + (to.X-from.X)*fraction,
						Y: from.Y + (to.Y-from.Y)*fraction,
					})
				}
			}
			got := rasterExactClippedPolygonArea(subdivided, nil)
			if math.Float64bits(got) != math.Float64bits(want) {
				t.Errorf("rotation %d, reverse %v: subdivided area = %.17g (%016x), want %.17g (%016x)",
					rotation, reverse, got, math.Float64bits(got), want, math.Float64bits(want))
			}
		}
	}
}

func TestRasterExactClippedPolygonAreaIgnoresRedundantInputVertices(t *testing.T) {
	base := []PaintPoint{
		{X: 0.125, Y: 0.25},
		{X: 0.875, Y: 0.25},
		{X: 0.75, Y: 0.875},
		{X: 0.25, Y: 0.75},
	}
	want := rasterExactClippedPolygonArea(base, nil)
	if want <= 0 || want >= 1 {
		t.Fatalf("fixture area = %.17g, want a value strictly between zero and one", want)
	}
	for rotation := range base {
		for _, reverse := range []bool{false, true} {
			points := make([]PaintPoint, len(base))
			for i := range points {
				points[i] = base[(rotation+i)%len(base)]
			}
			if reverse {
				for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
					points[left], points[right] = points[right], points[left]
				}
			}
			variants := map[string][]PaintPoint{
				"original": append([]PaintPoint(nil), points...),
			}
			duplicated := make([]PaintPoint, 0, len(points)*2)
			for _, point := range points {
				duplicated = append(duplicated, point, point)
			}
			variants["every-vertex-repeated"] = duplicated
			closed := append(append([]PaintPoint(nil), points...), points[0])
			variants["explicit-closing-vertex"] = closed
			closedAndDuplicated := make([]PaintPoint, 0, len(points)*2+1)
			for _, point := range points {
				closedAndDuplicated = append(closedAndDuplicated, point, point)
			}
			closedAndDuplicated = append(closedAndDuplicated, points[0])
			variants["repeated-and-explicitly-closed"] = closedAndDuplicated
			for name, variant := range variants {
				t.Run(fmt.Sprintf("rotation-%d/reverse-%v/%s", rotation, reverse, name), func(t *testing.T) {
					got := rasterExactClippedPolygonArea(variant, nil)
					if math.Float64bits(got) != math.Float64bits(want) {
						t.Errorf("area = %.17g (%016x), want %.17g (%016x)",
							got, math.Float64bits(got), want, math.Float64bits(want))
					}
				})
			}
		}
	}
}

func TestRasterExactClippedPolygonAreaRoundsSubnormalCoverageCorrectly(t *testing.T) {
	minSubnormal := math.SmallestNonzeroFloat64
	largestSubnormal := math.Float64frombits((uint64(1) << 52) - 1)
	smallestNormal := math.Float64frombits(uint64(1) << 52)
	cases := []struct {
		name    string
		polygon []PaintPoint
		want    float64
	}{
		{
			name:    "half-smallest-subnormal-rounds-to-zero",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: minSubnormal}, {X: 1, Y: 0}},
			want:    0,
		},
		{
			name:    "smallest-subnormal",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: minSubnormal}, {X: 0, Y: minSubnormal}},
			want:    minSubnormal,
		},
		{
			name:    "two-subnormal-units",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: 2, Y: 0}, {X: 2, Y: minSubnormal}, {X: 0, Y: minSubnormal}},
			want:    2 * minSubnormal,
		},
		{
			name:    "largest-subnormal",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: largestSubnormal}, {X: 0, Y: largestSubnormal}},
			want:    largestSubnormal,
		},
		{
			name:    "smallest-normal",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: smallestNormal}, {X: 0, Y: smallestNormal}},
			want:    smallestNormal,
		},
		{
			name:    "first-normal-successor",
			polygon: []PaintPoint{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: math.Nextafter(smallestNormal, math.Inf(1))}, {X: 0, Y: math.Nextafter(smallestNormal, math.Inf(1))}},
			want:    math.Nextafter(smallestNormal, math.Inf(1)),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, reverse := range []bool{false, true} {
				points := append([]PaintPoint(nil), tc.polygon...)
				if reverse {
					for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
						points[left], points[right] = points[right], points[left]
					}
				}
				got := rasterExactClippedPolygonArea(points, nil)
				if math.Float64bits(got) != math.Float64bits(tc.want) {
					t.Errorf("reverse %v: area = %.17g (%016x), want %.17g (%016x)",
						reverse, got, math.Float64bits(got), tc.want, math.Float64bits(tc.want))
				}
			}
		})
	}
}

// TestRasterExactClippedPolygonAreaIsInvariantToRepeatedConstraints verifies
// that applying the same axis-aligned clipping constraint more than once
// cannot change normalized polygon coverage.
func TestRasterExactClippedPolygonAreaIsInvariantToRepeatedConstraints(t *testing.T) {
	base := []PaintPoint{
		{X: -0.25, Y: -0.125},
		{X: 1.25, Y: 0.25},
		{X: 0.25, Y: 1.25},
	}
	planes := []rasterExactClipPlane{
		{axis: 0, boundary: 0.125, keepGreater: true},
		{axis: 0, boundary: 0.875, keepGreater: false},
		{axis: 1, boundary: 0.125, keepGreater: true},
		{axis: 1, boundary: 0.875, keepGreater: false},
	}
	permutationCount := 0
	var visit func(int)
	visit = func(index int) {
		if index == len(planes) {
			permutationCount++
			for rotation := range base {
				for _, reverse := range []bool{false, true} {
					points := make([]PaintPoint, len(base))
					for i := range points {
						points[i] = base[(rotation+i)%len(base)]
					}
					if reverse {
						for left, right := 0, len(points)-1; left < right; left, right = left+1, right-1 {
							points[left], points[right] = points[right], points[left]
						}
					}
					repeated := make([]rasterExactClipPlane, 0, len(planes)*2)
					for _, plane := range planes {
						repeated = append(repeated, plane, plane)
					}
					want := rasterExactClippedPolygonArea(points, planes)
					got := rasterExactClippedPolygonArea(points, repeated)
					if math.Float64bits(got) != math.Float64bits(want) {
						t.Errorf("plane order %d, rotation %d, reverse %v: repeated constraints coverage %.17g (%016x), want %.17g (%016x)",
							permutationCount, rotation, reverse, got, math.Float64bits(got), want, math.Float64bits(want))
					}
				}
			}
			return
		}
		for i := index; i < len(planes); i++ {
			planes[index], planes[i] = planes[i], planes[index]
			visit(index + 1)
			planes[index], planes[i] = planes[i], planes[index]
		}
	}
	visit(0)
	if permutationCount != 24 {
		t.Fatalf("checked %d clipping-plane orders, want 24", permutationCount)
	}
}

// TestRasterTriangleContainsTopLeftRejectsNonFiniteCoordinates verifies that
// non-finite triangle vertices and sample coordinates cannot be classified
// as covered by the top-left edge rule.
func TestRasterTriangleContainsTopLeftRejectsNonFiniteCoordinates(t *testing.T) {
	finite := [3]PaintPoint{
		{X: 0, Y: 0},
		{X: 4, Y: 0},
		{X: 0, Y: 4},
	}
	if !rasterTriangleContainsTopLeft(finite[0], finite[1], finite[2], 1, 1) {
		t.Fatal("finite interior sample was rejected")
	}
	invalid := []struct {
		name  string
		value float64
	}{
		{name: "nan", value: math.NaN()},
		{name: "positive-infinity", value: math.Inf(1)},
		{name: "negative-infinity", value: math.Inf(-1)},
	}
	for _, bad := range invalid {
		t.Run("sample-x/"+bad.name, func(t *testing.T) {
			if rasterTriangleContainsTopLeft(finite[0], finite[1], finite[2], bad.value, 1) {
				t.Fatalf("non-finite sample X %v was classified as inside", bad.value)
			}
			if edge := rasterTriangleEdge(finite[0], finite[1], bad.value, 1); !math.IsNaN(edge) {
				t.Fatalf("edge value for non-finite sample X = %v, want NaN", edge)
			}
		})
		t.Run("sample-y/"+bad.name, func(t *testing.T) {
			if rasterTriangleContainsTopLeft(finite[0], finite[1], finite[2], 1, bad.value) {
				t.Fatalf("non-finite sample Y %v was classified as inside", bad.value)
			}
			if edge := rasterTriangleEdge(finite[0], finite[1], 1, bad.value); !math.IsNaN(edge) {
				t.Fatalf("edge value for non-finite sample Y = %v, want NaN", edge)
			}
		})
		for vertex := range finite {
			for _, axis := range []string{"x", "y"} {
				t.Run(fmt.Sprintf("vertex-%d/%s/%s", vertex, axis, bad.name), func(t *testing.T) {
					triangle := finite
					if axis == "x" {
						triangle[vertex].X = bad.value
					} else {
						triangle[vertex].Y = bad.value
					}
					if rasterTriangleContainsTopLeft(triangle[0], triangle[1], triangle[2], 1, 1) {
						t.Fatalf("triangle with non-finite vertex %d %s=%v was classified as covering sample", vertex, axis, bad.value)
					}
				})
			}
		}
	}
}

// TestRasterTriangleEdgeIsAntisymmetricAcrossExtremeFiniteScales verifies
// endpoint reversal preserves exact determinant sign even when float64
// subtraction or multiplication overflows or underflows.
func TestRasterTriangleEdgeIsAntisymmetricAcrossExtremeFiniteScales(t *testing.T) {
	minSubnormal := math.SmallestNonzeroFloat64
	cases := []struct {
		name    string
		a, b, p PaintPoint
	}{
		{
			name: "opposite-huge-endpoints-overflow-delta",
			a:    PaintPoint{X: -1e308, Y: 0},
			b:    PaintPoint{X: 1e308, Y: 0},
			p:    PaintPoint{X: 0, Y: 1},
		},
		{
			name: "subnormal-products-underflow",
			a:    PaintPoint{X: 0, Y: 0},
			b:    PaintPoint{X: 2 * minSubnormal, Y: 0},
			p:    PaintPoint{X: minSubnormal, Y: minSubnormal},
		},
		{
			name: "large-translated-near-collinear",
			a:    PaintPoint{X: 1e150, Y: 1e150},
			b:    PaintPoint{X: math.Nextafter(1e150, math.Inf(1)), Y: math.Nextafter(1e150, math.Inf(1))},
			p:    PaintPoint{X: 1e150, Y: math.Nextafter(1e150, math.Inf(1))},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := rasterTriangleExactEdgeSign(tc.a, tc.b, tc.p.X, tc.p.Y)
			forward := rasterTriangleEdge(tc.a, tc.b, tc.p.X, tc.p.Y)
			reverse := rasterTriangleEdge(tc.b, tc.a, tc.p.X, tc.p.Y)
			if math.IsNaN(forward) || math.IsNaN(reverse) {
				t.Fatalf("finite inputs produced NaN edge values: forward=%v reverse=%v", forward, reverse)
			}
			if math.Signbit(forward) != math.Signbit(want) && forward != 0 {
				t.Errorf("forward edge sign = %g, exact sign = %g", forward, want)
			}
			if reverse != -forward {
				t.Errorf("reversed edge value = %g, want exact opposite of %g", reverse, forward)
			}
		})
	}
}

// TestRasterTriangleEdgeMatchesExactSignAcrossFloatExponentRange sweeps
// representable coordinate scales from subnormal values to near MaxFloat64.
func TestRasterTriangleEdgeMatchesExactSignAcrossFloatExponentRange(t *testing.T) {
	exponents := []int{-1074, -1070, -1022, -900, -500, -100, 0, 100, 500, 900, 1020}
	for _, exponent := range exponents {
		t.Run(fmt.Sprintf("exponent-%d", exponent), func(t *testing.T) {
			scale := math.Ldexp(1, exponent-3)
			points := []PaintPoint{
				{X: 0, Y: 0},
				{X: 3 * scale, Y: scale},
				{X: scale, Y: 3 * scale},
				{X: 2 * scale, Y: 2 * scale},
				{X: 3 * scale, Y: 3 * scale},
				{X: scale, Y: 2 * scale},
			}
			for edgeIndex := 0; edgeIndex < len(points)-1; edgeIndex++ {
				a, b := points[edgeIndex], points[edgeIndex+1]
				for sampleIndex, sample := range points {
					want := rasterTriangleExactEdgeSign(a, b, sample.X, sample.Y)
					got := rasterTriangleEdge(a, b, sample.X, sample.Y)
					reversed := rasterTriangleEdge(b, a, sample.X, sample.Y)
					if math.IsNaN(got) || math.IsNaN(reversed) {
						t.Fatalf("finite coordinates produced NaN: edge=%d sample=%d", edgeIndex, sampleIndex)
					}
					if (got > 0) != (want > 0) || (got < 0) != (want < 0) {
						t.Errorf("edge=%d sample=%d: got sign %g, exact sign %g", edgeIndex, sampleIndex, got, want)
					}
					if reversed != -got {
						t.Errorf("edge=%d sample=%d: reversed result %g, want %g", edgeIndex, sampleIndex, reversed, -got)
					}
				}
			}
		})
	}
}

// TestRasterTriangleEdgeMatchesExactSignForDeterministicFiniteBitPatterns
// differentially checks the fast edge path against exact rational arithmetic.
func TestRasterTriangleEdgeMatchesExactSignForDeterministicFiniteBitPatterns(t *testing.T) {
	state := uint64(0x9e3779b97f4a7c15)
	nextFinite := func() float64 {
		// xorshift64* gives reproducible, broadly distributed sign, exponent,
		// and mantissa bits. Restrict the exponent to finite IEEE-754 values.
		state ^= state >> 12
		state ^= state << 25
		state ^= state >> 27
		bits := state * 0x2545f4914f6cdd1d
		exponent := (bits >> 52) % 0x7ff
		bits = (bits & (uint64(1)<<63 | (uint64(1)<<52 - 1))) | exponent<<52
		return math.Float64frombits(bits)
	}
	for i := 0; i < 512; i++ {
		a := PaintPoint{X: nextFinite(), Y: nextFinite()}
		b := PaintPoint{X: nextFinite(), Y: nextFinite()}
		sample := PaintPoint{X: nextFinite(), Y: nextFinite()}
		want := rasterTriangleExactEdgeSign(a, b, sample.X, sample.Y)
		got := rasterTriangleEdge(a, b, sample.X, sample.Y)
		reversed := rasterTriangleEdge(b, a, sample.X, sample.Y)
		if math.IsNaN(got) || math.IsNaN(reversed) {
			t.Fatalf("case %d: finite bit patterns produced NaN: a=%+v b=%+v sample=%+v", i, a, b, sample)
		}
		if (got > 0) != (want > 0) || (got < 0) != (want < 0) {
			t.Errorf("case %d: edge sign %g differs from exact sign %g; a=%+v b=%+v sample=%+v", i, got, want, a, b, sample)
		}
		if reversed != -got {
			t.Errorf("case %d: reversed edge result %g, want %g", i, reversed, -got)
		}
	}
}

// TestRasterTriangleTopLeftCoverageIsInvariantToCyclicVertexOrder verifies
// cyclic rotations preserve orientation and therefore preserve coverage.
func TestRasterTriangleTopLeftCoverageIsInvariantToCyclicVertexOrder(t *testing.T) {
	triangle := [3]PaintPoint{
		{X: 0, Y: 0},
		{X: 6, Y: 0},
		{X: 0, Y: 6},
	}
	samples := [][2]float64{
		{1, 1}, {3, 1}, {1, 3},
		{0, 0}, {3, 0}, {0, 3},
		{6, 0}, {0, 6}, {3, 3},
		{-1, 1}, {1, -1}, {4, 4},
	}
	for sampleIndex, sample := range samples {
		want := rasterTriangleContainsTopLeft(triangle[0], triangle[1], triangle[2], sample[0], sample[1])
		for rotation := 1; rotation < 3; rotation++ {
			a := triangle[rotation]
			b := triangle[(rotation+1)%3]
			c := triangle[(rotation+2)%3]
			if got := rasterTriangleContainsTopLeft(a, b, c, sample[0], sample[1]); got != want {
				t.Errorf("sample %d %v, rotation %d: coverage=%v, want %v", sampleIndex, sample, rotation, got, want)
			}
		}
	}
}

// TestRasterAdjacentTrianglesShareTopLeftEdgeExactlyOnce verifies the
// top-left convention assigns every sample on a shared diagonal to one
// triangle, but never to both or neither.
func TestRasterAdjacentTrianglesShareTopLeftEdgeExactlyOnce(t *testing.T) {
	first := [3]PaintPoint{
		{X: 0, Y: 0},
		{X: 4, Y: 0},
		{X: 0, Y: 4},
	}
	second := [3]PaintPoint{
		{X: 4, Y: 0},
		{X: 4, Y: 4},
		{X: 0, Y: 4},
	}

	// The two shared-edge endpoints are also corners of the square's outer
	// boundary. Under the half-open top-left rule, both triangles may exclude
	// such an outer-boundary corner because ownership also depends on the
	// triangle's other incident edge. They are not interior shared-edge
	// samples and must not be used to assert crack-free edge ownership.
	for _, sample := range [][2]float64{{0, 4}, {4, 0}} {
		firstOwns := rasterTriangleContainsTopLeft(first[0], first[1], first[2], sample[0], sample[1])
		secondOwns := rasterTriangleContainsTopLeft(second[0], second[1], second[2], sample[0], sample[1])
		if firstOwns || secondOwns {
			t.Errorf("outer shared-edge endpoint (%g,%g): first=%v second=%v; want both excluded by the half-open outer boundary",
				sample[0], sample[1], firstOwns, secondOwns)
		}
	}

	// Only strict interior samples of the shared diagonal must have exactly
	// one owner, independent of the triangles' common outer boundary.
	for step := 1; step < 8; step++ {
		x := float64(step) / 2
		y := 4 - x
		firstOwns := rasterTriangleContainsTopLeft(first[0], first[1], first[2], x, y)
		secondOwns := rasterTriangleContainsTopLeft(second[0], second[1], second[2], x, y)
		if firstOwns == secondOwns {
			t.Errorf("shared-edge interior sample (%g,%g): first=%v second=%v; want exactly one owner", x, y, firstOwns, secondOwns)
		}
	}
}

// TestRasterAdjacentTrianglesOwnBothDiagonalOrientationsAcrossScales verifies
// top-left ownership for both square tessellations at translated and scaled
// coordinates, including shared-edge endpoints and interior samples.
func TestRasterAdjacentTrianglesOwnBothDiagonalOrientationsAcrossScales(t *testing.T) {
	cases := []struct {
		name                   string
		originX, originY, size float64
	}{
		{name: "unit", originX: 0, originY: 0, size: 4},
		{name: "fractional-translation", originX: 0.25, originY: -0.75, size: 2},
		{name: "large-translation", originX: 1e9, originY: -1e9, size: 8},
		{name: "small-scale", originX: 0, originY: 0, size: 4e-6},
		{name: "large-scale", originX: 0, originY: 0, size: 4e6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x0, y0, size := tc.originX, tc.originY, tc.size
			x1, y1 := x0+size, y0+size
			triangulations := []struct {
				name          string
				first, second [3]PaintPoint
				start, end    PaintPoint
			}{
				{
					name:   "descending-diagonal",
					first:  [3]PaintPoint{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x0, Y: y1}},
					second: [3]PaintPoint{{X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}},
					start:  PaintPoint{X: x1, Y: y0}, end: PaintPoint{X: x0, Y: y1},
				},
				{
					name:   "ascending-diagonal",
					first:  [3]PaintPoint{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}},
					second: [3]PaintPoint{{X: x0, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}},
					start:  PaintPoint{X: x0, Y: y0}, end: PaintPoint{X: x1, Y: y1},
				},
			}
			for _, split := range triangulations {
				t.Run(split.name, func(t *testing.T) {
					// The diagonal endpoints are also outer square corners. Their
					// inclusion is governed by the other incident outer edge, so
					// they are not suitable for the exactly-one-owner invariant.
					// Check only strict interior points of the shared diagonal.
					for step := 1; step < 16; step++ {
						fraction := float64(step) / 16
						x := split.start.X + (split.end.X-split.start.X)*fraction
						y := split.start.Y + (split.end.Y-split.start.Y)*fraction
						firstOwns := rasterTriangleContainsTopLeft(split.first[0], split.first[1], split.first[2], x, y)
						secondOwns := rasterTriangleContainsTopLeft(split.second[0], split.second[1], split.second[2], x, y)
						if firstOwns == secondOwns {
							t.Errorf("step %d shared-edge interior sample (%g,%g): first=%v second=%v; want exactly one owner", step, x, y, firstOwns, secondOwns)
						}
					}
				})
			}
		})
	}
}

// TestRasterTopLeftSharedDiagonalOwnershipAcrossEquivalentTriangleOrderings verifies that the diagonal shared by two adjacent triangles
// is owned by exactly one triangle for every equivalent vertex ordering.
func TestRasterTopLeftSharedDiagonalOwnershipAcrossEquivalentTriangleOrderings(t *testing.T) {
	a := PaintPoint{X: 0, Y: 0}
	b := PaintPoint{X: 4, Y: 0}
	c := PaintPoint{X: 4, Y: 4}
	d := PaintPoint{X: 0, Y: 4}
	triangles := [][3]PaintPoint{{a, b, c}, {a, c, d}}
	samples := []PaintPoint{{X: 1, Y: 1}, {X: 2, Y: 2}, {X: 3, Y: 3}}
	permutations := [][3]int{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}, {0, 2, 1}, {2, 1, 0}, {1, 0, 2}}
	for sampleIndex, sample := range samples {
		for leftIndex, left := range permutations {
			for rightIndex, right := range permutations {
				owned := 0
				for triangleIndex, triangle := range triangles {
					order := left
					if triangleIndex == 1 {
						order = right
					}
					v0, v1, v2 := triangle[order[0]], triangle[order[1]], triangle[order[2]]
					area := rasterTriangleEdge(v0, v1, v2.X, v2.Y)
					if area < 0 {
						v1, v2 = v2, v1
					}
					if rasterTriangleContainsTopLeft(v0, v1, v2, sample.X, sample.Y) {
						owned++
					}
				}
				if owned != 1 {
					t.Errorf("sample %d (%g,%g), left permutation %d, right permutation %d: shared-edge owners = %d, want exactly 1",
						sampleIndex, sample.X, sample.Y, leftIndex, rightIndex, owned)
				}
			}
		}
	}
}

// TestRasterTopLeftSharedEdgeOwnershipAtAdjacentFloatBoundaries verifies
// shared-edge ownership when square vertices occupy only two ULP steps,
// including subnormal, binade-boundary, and very large coordinates.
func TestRasterTopLeftSharedEdgeOwnershipAtAdjacentFloatBoundaries(t *testing.T) {
	centers := []struct {
		name  string
		value float64
	}{
		{name: "zero-subnormal", value: 0},
		{name: "smallest-normal", value: math.SmallestNonzeroFloat64 * 0x0010000000000000},
		{name: "positive-2^52", value: math.Ldexp(1, 52)},
		{name: "negative-2^52", value: -math.Ldexp(1, 52)},
		{name: "positive-2^53", value: math.Ldexp(1, 53)},
		{name: "negative-2^53", value: -math.Ldexp(1, 53)},
		{name: "positive-2^100", value: math.Ldexp(1, 100)},
		{name: "negative-2^100", value: -math.Ldexp(1, 100)},
	}
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	for _, center := range centers {
		t.Run(center.name, func(t *testing.T) {
			x0 := center.value
			x1 := math.Nextafter(x0, math.Inf(1))
			x2 := math.Nextafter(x1, math.Inf(1))
			y0, y1, y2 := x0, x1, x2
			if !(x0 < x1 && x1 < x2) {
				t.Fatalf("fixture is not strictly increasing: %.17g, %.17g, %.17g", x0, x1, x2)
			}
			triangulations := []struct {
				name          string
				first, second [3]PaintPoint
				samples       [3]PaintPoint
			}{
				{
					name:    "descending-diagonal",
					first:   [3]PaintPoint{{X: x0, Y: y0}, {X: x2, Y: y0}, {X: x0, Y: y2}},
					second:  [3]PaintPoint{{X: x2, Y: y0}, {X: x2, Y: y2}, {X: x0, Y: y2}},
					samples: [3]PaintPoint{{X: x2, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y2}},
				},
				{
					name:    "ascending-diagonal",
					first:   [3]PaintPoint{{X: x0, Y: y0}, {X: x2, Y: y0}, {X: x2, Y: y2}},
					second:  [3]PaintPoint{{X: x0, Y: y0}, {X: x2, Y: y2}, {X: x0, Y: y2}},
					samples: [3]PaintPoint{{X: x0, Y: y0}, {X: x1, Y: y1}, {X: x2, Y: y2}},
				},
			}
			for _, split := range triangulations {
				t.Run(split.name, func(t *testing.T) {
					// The first and last samples are outer square corners as well
					// as diagonal endpoints. The half-open rule may exclude both
					// triangles there; only the representable strict-interior
					// sample is subject to exactly-one-owner shared-edge coverage.
					for sampleIndex := 1; sampleIndex < len(split.samples)-1; sampleIndex++ {
						sample := split.samples[sampleIndex]
						for leftIndex, leftOrder := range permutations {
							for rightIndex, rightOrder := range permutations {
								triangles := [2][3]PaintPoint{split.first, split.second}
								orders := [2][3]int{leftOrder, rightOrder}
								owners := 0
								for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
									triangle := triangles[triangleIndex]
									order := orders[triangleIndex]
									a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
									if edge := rasterTriangleEdge(a, b, c.X, c.Y); edge == 0 {
										t.Fatalf("degenerate triangle in fixture: %+v", triangle)
									} else if edge < 0 {
										b, c = c, b
									}
									if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
										owners++
									}
								}
								if owners != 1 {
									t.Errorf("interior sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
										sampleIndex, sample.X, sample.Y, leftIndex, rightIndex, owners)
								}
							}
						}
					}
				})
			}
		})
	}
}

// TestRasterTopLeftSharedOwnershipForSlopedEdgesAcrossExponents exercises
// non-axis-aligned shared edges at very small, ordinary, and very large scales.
func TestRasterTopLeftSharedOwnershipForSlopedEdgesAcrossExponents(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	for exponent := -500; exponent <= 500; exponent += 25 {
		scale := math.Ldexp(1, exponent)
		t.Run(fmt.Sprintf("2^%d", exponent), func(t *testing.T) {
			a := PaintPoint{X: 0, Y: 0}
			b := PaintPoint{X: 8 * scale, Y: 4 * scale}
			// C and D lie strictly on opposite sides of the shared A-B edge.
			c := PaintPoint{X: 4 * scale, Y: 8 * scale}
			d := PaintPoint{X: 4 * scale, Y: -4 * scale}
			first := [3]PaintPoint{a, b, c}
			second := [3]PaintPoint{b, a, d}
			// Check every interior integer step along the eight-step shared edge.
			// All coordinates are exact binary fractions at the tested exponents.
			samples := []PaintPoint{
				{X: 1 * scale, Y: 0.5 * scale},
				{X: 2 * scale, Y: scale},
				{X: 3 * scale, Y: 1.5 * scale},
				{X: 4 * scale, Y: 2 * scale},
				{X: 5 * scale, Y: 2.5 * scale},
				{X: 6 * scale, Y: 3 * scale},
				{X: 7 * scale, Y: 3.5 * scale},
			}
			for sampleIndex, sample := range samples {
				for firstPermutation, firstOrder := range permutations {
					for secondPermutation, secondOrder := range permutations {
						triangles := [2][3]PaintPoint{first, second}
						orders := [2][3]int{firstOrder, secondOrder}
						owners := 0
						for triangleIndex, triangle := range triangles {
							order := orders[triangleIndex]
							ta, tb, tc := triangle[order[0]], triangle[order[1]], triangle[order[2]]
							orientation := rasterTriangleEdge(ta, tb, tc.X, tc.Y)
							if orientation == 0 || math.IsNaN(orientation) {
								t.Fatalf("degenerate triangle at exponent %d: %+v", exponent, triangle)
							}
							if orientation < 0 {
								tb, tc = tc, tb
							}
							if rasterTriangleContainsTopLeft(ta, tb, tc, sample.X, sample.Y) {
								owners++
							}
						}
						if owners != 1 {
							t.Errorf("sample %d (%g,%g), permutations %d/%d: owners=%d, want exactly one",
								sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
						}
					}
				}
			}
		})
	}
}

// TestRasterTopLeftSharedOwnershipForSlopedEdgesAtTranslatedULPScales verifies
// shared-edge ownership when a sloped triangle pair is translated to binade
// boundaries and its geometry is expressed in local ULP-sized increments.
func TestRasterTopLeftSharedOwnershipForSlopedEdgesAtTranslatedULPScales(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	for exponent := -500; exponent <= 500; exponent += 25 {
		for _, sign := range []float64{-1, 1} {
			center := sign * math.Ldexp(1, exponent)
			t.Run(fmt.Sprintf("%+g*2^%d", sign, exponent), func(t *testing.T) {
				step := math.Nextafter(center, math.Inf(1)) - center
				if !(step > 0) || math.IsInf(step, 0) {
					t.Fatalf("invalid ULP step at center %.17g: %.17g", center, step)
				}
				point := func(x, y float64) PaintPoint {
					return PaintPoint{X: center + x*step, Y: center + y*step}
				}
				a, b := point(0, 0), point(8, 4)
				c, d := point(4, 8), point(4, -4)
				first := [3]PaintPoint{a, b, c}
				second := [3]PaintPoint{b, a, d}
				// Check every strict-interior ULP step on the shared edge.
				samples := []PaintPoint{
					point(1, 0.5), point(2, 1), point(3, 1.5),
					point(4, 2), point(5, 2.5), point(6, 3), point(7, 3.5),
				}
				for sampleIndex, sample := range samples {
					for firstPermutation, firstOrder := range permutations {
						for secondPermutation, secondOrder := range permutations {
							triangles := [2][3]PaintPoint{first, second}
							orders := [2][3]int{firstOrder, secondOrder}
							owners := 0
							for triangleIndex, triangle := range triangles {
								order := orders[triangleIndex]
								ta, tb, tc := triangle[order[0]], triangle[order[1]], triangle[order[2]]
								orientation := rasterTriangleEdge(ta, tb, tc.X, tc.Y)
								if orientation == 0 || math.IsNaN(orientation) {
									t.Fatalf("degenerate translated triangle: %+v", triangle)
								}
								if orientation < 0 {
									tb, tc = tc, tb
								}
								if rasterTriangleContainsTopLeft(ta, tb, tc, sample.X, sample.Y) {
									owners++
								}
							}
							if owners != 1 {
								t.Errorf("sample %d (%g,%g), permutations %d/%d: owners=%d, want exactly one",
									sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
							}
						}
					}
				}
			})
		}
	}
}

// TestRasterTopLeftSharedOwnershipAcrossEdgeDirectionOctants verifies that
// the half-open ownership rule assigns a shared edge to exactly one adjacent
// triangle in every direction, including horizontal and vertical boundaries.
func TestRasterTopLeftSharedOwnershipAcrossEdgeDirectionOctants(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	directions := []struct {
		name   string
		dx, dy float64
	}{
		{name: "east", dx: 8, dy: 0},
		{name: "north-east-shallow", dx: 8, dy: 4},
		{name: "north-east-steep", dx: 4, dy: 8},
		{name: "north", dx: 0, dy: 8},
		{name: "north-west-steep", dx: -4, dy: 8},
		{name: "north-west-shallow", dx: -8, dy: 4},
		{name: "west", dx: -8, dy: 0},
		{name: "south-west-shallow", dx: -8, dy: -4},
		{name: "south-west-steep", dx: -4, dy: -8},
		{name: "south", dx: 0, dy: -8},
		{name: "south-east-steep", dx: 4, dy: -8},
		{name: "south-east-shallow", dx: 8, dy: -4},
	}
	for _, direction := range directions {
		t.Run(direction.name, func(t *testing.T) {
			a := PaintPoint{X: -4, Y: -2}
			b := PaintPoint{X: a.X + direction.dx, Y: a.Y + direction.dy}
			mid := PaintPoint{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
			// The perpendicular offset is non-zero and integral for every fixture.
			normal := PaintPoint{X: -direction.dy / 2, Y: direction.dx / 2}
			c := PaintPoint{X: mid.X + normal.X, Y: mid.Y + normal.Y}
			d := PaintPoint{X: mid.X - normal.X, Y: mid.Y - normal.Y}
			first := [3]PaintPoint{a, b, c}
			second := [3]PaintPoint{b, a, d}
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex, triangle := range triangles {
						order := orders[triangleIndex]
						ta, tb, tc := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(ta, tb, tc.X, tc.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate triangle: %+v", triangle)
						}
						if orientation < 0 {
							tb, tc = tc, tb
						}
						if rasterTriangleContainsTopLeft(ta, tb, tc, mid.X, mid.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("midpoint (%g,%g), permutations %d/%d: owners=%d, want exactly one",
							mid.X, mid.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

// TestRasterTriangleEdgeReversalIsExactAntisymmetric checks that reversing
// an edge changes only the determinant sign, including near-edge and
// translated coordinates where the exact-rational fallback is required.
func TestRasterTriangleEdgeReversalIsExactAntisymmetric(t *testing.T) {
	checked := 0
	for exponent := -500; exponent <= 500; exponent += 25 {
		for _, sign := range []float64{-1, 1} {
			center := sign * math.Ldexp(1, exponent)
			step := math.Nextafter(center, math.Inf(1)) - center
			if !(step > 0) || math.IsInf(step, 0) {
				t.Fatalf("invalid ULP step at center %.17g: %.17g", center, step)
			}
			a := PaintPoint{X: center, Y: -center}
			b := PaintPoint{X: center + 8*step, Y: -center + 4*step}
			mid := PaintPoint{X: center + 4*step, Y: -center + 2*step}
			samples := []PaintPoint{
				mid,
				{X: mid.X, Y: math.Nextafter(mid.Y, math.Inf(1))},
				{X: mid.X, Y: math.Nextafter(mid.Y, math.Inf(-1))},
				{X: center + 2*step, Y: -center + 7*step},
				a,
				b,
			}
			for sampleIndex, sample := range samples {
				forward := rasterTriangleEdge(a, b, sample.X, sample.Y)
				reverse := rasterTriangleEdge(b, a, sample.X, sample.Y)
				if math.IsNaN(forward) || math.IsNaN(reverse) {
					t.Fatalf("unexpected NaN at exponent %d sign %g sample %d: forward=%g reverse=%g",
						exponent, sign, sampleIndex, forward, reverse)
				}
				if forward != -reverse {
					t.Errorf("edge reversal mismatch at exponent %d sign %g sample %d (%g,%g): forward=%g reverse=%g",
						exponent, sign, sampleIndex, sample.X, sample.Y, forward, reverse)
				}
				checked++
			}
		}
	}
	if checked != 492 {
		t.Fatalf("checked %d edge/sample pairs, want 492", checked)
	}
}

// TestRasterTriangleEdgeExactSignAtOverflowAndSubnormalScales verifies that
// the exact determinant fallback preserves non-zero signs when float64
// subtraction or multiplication overflows or underflows.
func TestRasterTriangleEdgeExactSignAtOverflowAndSubnormalScales(t *testing.T) {
	max := math.MaxFloat64
	tiny := math.SmallestNonzeroFloat64
	fixtures := []struct {
		name    string
		a, b    PaintPoint
		samples []struct {
			point PaintPoint
			want  float64
		}
	}{
		{
			name: "overflowing-horizontal-edge",
			a:    PaintPoint{X: -max, Y: 0},
			b:    PaintPoint{X: max, Y: 0},
			samples: []struct {
				point PaintPoint
				want  float64
			}{
				{PaintPoint{X: 0, Y: 1}, 1},
				{PaintPoint{X: 0, Y: -1}, -1},
				{PaintPoint{X: 0, Y: 0}, 0},
			},
		},
		{
			name: "underflowing-horizontal-determinant",
			a:    PaintPoint{X: 0, Y: 0},
			b:    PaintPoint{X: tiny, Y: 0},
			samples: []struct {
				point PaintPoint
				want  float64
			}{
				{PaintPoint{X: 0, Y: tiny}, 1},
				{PaintPoint{X: 0, Y: -tiny}, -1},
				{PaintPoint{X: tiny, Y: 0}, 0},
			},
		},
		{
			name: "underflowing-diagonal-determinant",
			a:    PaintPoint{X: 0, Y: 0},
			b:    PaintPoint{X: tiny, Y: tiny},
			samples: []struct {
				point PaintPoint
				want  float64
			}{
				{PaintPoint{X: tiny, Y: 0}, -1},
				{PaintPoint{X: 0, Y: tiny}, 1},
				{PaintPoint{X: tiny, Y: tiny}, 0},
			},
		},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			for sampleIndex, sample := range fixture.samples {
				forward := rasterTriangleEdge(fixture.a, fixture.b, sample.point.X, sample.point.Y)
				reverse := rasterTriangleEdge(fixture.b, fixture.a, sample.point.X, sample.point.Y)
				if forward != sample.want {
					t.Errorf("sample %d (%g,%g): forward sign=%g, want %g",
						sampleIndex, sample.point.X, sample.point.Y, forward, sample.want)
				}
				if reverse != -sample.want {
					t.Errorf("sample %d (%g,%g): reverse sign=%g, want %g",
						sampleIndex, sample.point.X, sample.point.Y, reverse, -sample.want)
				}
			}
		})
	}
}

// TestRasterTriangleContainsTopLeftRejectsDegenerateTriangles verifies that
// zero-area triangles never claim coverage, regardless of vertex ordering.
func TestRasterTriangleContainsTopLeftRejectsDegenerateTriangles(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	fixtures := []struct {
		name    string
		points  [3]PaintPoint
		samples []PaintPoint
	}{
		{
			name:    "horizontal-collinear",
			points:  [3]PaintPoint{{X: 0, Y: 2}, {X: 4, Y: 2}, {X: 8, Y: 2}},
			samples: []PaintPoint{{X: 2, Y: 2}, {X: 4, Y: 2}, {X: 6, Y: 2}, {X: 2, Y: 3}, {X: 2, Y: 1}},
		},
		{
			name:    "vertical-collinear",
			points:  [3]PaintPoint{{X: 3, Y: 0}, {X: 3, Y: 4}, {X: 3, Y: 8}},
			samples: []PaintPoint{{X: 3, Y: 2}, {X: 3, Y: 4}, {X: 3, Y: 6}, {X: 4, Y: 2}, {X: 2, Y: 2}},
		},
		{
			name:    "diagonal-collinear",
			points:  [3]PaintPoint{{X: -4, Y: -2}, {X: 0, Y: 0}, {X: 4, Y: 2}},
			samples: []PaintPoint{{X: -2, Y: -1}, {X: 0, Y: 0}, {X: 2, Y: 1}, {X: 0, Y: 1}, {X: 0, Y: -1}},
		},
		{
			name:    "repeated-first-vertex",
			points:  [3]PaintPoint{{X: 1, Y: 1}, {X: 5, Y: 1}, {X: 1, Y: 1}},
			samples: []PaintPoint{{X: 1, Y: 1}, {X: 3, Y: 1}, {X: 3, Y: 2}, {X: 3, Y: 0}},
		},
		{
			name:    "repeated-last-vertices",
			points:  [3]PaintPoint{{X: 1, Y: 1}, {X: 5, Y: 1}, {X: 5, Y: 1}},
			samples: []PaintPoint{{X: 5, Y: 1}, {X: 3, Y: 1}, {X: 3, Y: 2}, {X: 3, Y: 0}},
		},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			for permutationIndex, order := range permutations {
				a := fixture.points[order[0]]
				b := fixture.points[order[1]]
				c := fixture.points[order[2]]
				for sampleIndex, sample := range fixture.samples {
					if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
						t.Errorf("permutation %d sample %d (%g,%g): degenerate triangle claimed coverage; vertices=%+v",
							permutationIndex, sampleIndex, sample.X, sample.Y, [3]PaintPoint{a, b, c})
					}
				}
			}
		})
	}
}

// TestRasterTopLeftRejectsDegenerateTrianglesAcrossExtremeScales verifies
// that exact collinearity remains zero-area at subnormal, ordinary, and
// translated ULP scales, even when float64 determinant intermediates underflow.
func TestRasterTopLeftRejectsDegenerateTrianglesAcrossExtremeScales(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	tiny := math.SmallestNonzeroFloat64
	fixtures := []struct {
		name    string
		points  [3]PaintPoint
		samples []PaintPoint
	}{
		{
			name:    "subnormal-diagonal",
			points:  [3]PaintPoint{{X: 0, Y: 0}, {X: tiny, Y: tiny}, {X: 2 * tiny, Y: 2 * tiny}},
			samples: []PaintPoint{{X: 0, Y: 0}, {X: tiny, Y: tiny}, {X: 0, Y: tiny}, {X: tiny, Y: 0}},
		},
		{
			name:    "maximum-finite-horizontal",
			points:  [3]PaintPoint{{X: -math.MaxFloat64, Y: 0}, {X: 0, Y: 0}, {X: math.MaxFloat64, Y: 0}},
			samples: []PaintPoint{{X: -math.MaxFloat64, Y: 0}, {X: 0, Y: 0}, {X: math.MaxFloat64, Y: 0}, {X: 0, Y: 1}, {X: 0, Y: -1}},
		},
		{
			name: "translated-positive-ulp-diagonal",
			points: [3]PaintPoint{
				{X: math.Ldexp(1, 500), Y: math.Ldexp(1, 500)},
				{X: math.Ldexp(1, 500) + 4*(math.Nextafter(math.Ldexp(1, 500), math.Inf(1))-math.Ldexp(1, 500)), Y: math.Ldexp(1, 500) + 4*(math.Nextafter(math.Ldexp(1, 500), math.Inf(1))-math.Ldexp(1, 500))},
				{X: math.Ldexp(1, 500) + 8*(math.Nextafter(math.Ldexp(1, 500), math.Inf(1))-math.Ldexp(1, 500)), Y: math.Ldexp(1, 500) + 8*(math.Nextafter(math.Ldexp(1, 500), math.Inf(1))-math.Ldexp(1, 500))},
			},
			samples: []PaintPoint{
				{X: math.Ldexp(1, 500) + 4*(math.Nextafter(math.Ldexp(1, 500), math.Inf(1))-math.Ldexp(1, 500)), Y: math.Ldexp(1, 500) + 4*(math.Nextafter(math.Ldexp(1, 500), math.Inf(1))-math.Ldexp(1, 500))},
				{X: math.Ldexp(1, 500) + 4*(math.Nextafter(math.Ldexp(1, 500), math.Inf(1))-math.Ldexp(1, 500)), Y: math.Ldexp(1, 500) + 5*(math.Nextafter(math.Ldexp(1, 500), math.Inf(1))-math.Ldexp(1, 500))},
				{X: math.Ldexp(1, 500) + 4*(math.Nextafter(math.Ldexp(1, 500), math.Inf(1))-math.Ldexp(1, 500)), Y: math.Ldexp(1, 500) + 3*(math.Nextafter(math.Ldexp(1, 500), math.Inf(1))-math.Ldexp(1, 500))},
			},
		},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			for permutationIndex, order := range permutations {
				a, b, c := fixture.points[order[0]], fixture.points[order[1]], fixture.points[order[2]]
				for sampleIndex, sample := range fixture.samples {
					if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
						t.Errorf("permutation %d sample %d (%g,%g): zero-area triangle claimed coverage; vertices=%+v",
							permutationIndex, sampleIndex, sample.X, sample.Y, [3]PaintPoint{a, b, c})
					}
				}
			}
		})
	}
}

// TestRasterTopLeftBoundaryOwnershipAtExtremeScales verifies that each
// triangle edge's midpoint is included exactly when that directed edge is
// top-left, including subnormal and translated-ULP coordinate fixtures.
func TestRasterTopLeftBoundaryOwnershipAtExtremeScales(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	tiny := math.SmallestNonzeroFloat64
	step := math.Nextafter(math.Ldexp(1, 500), math.Inf(1)) - math.Ldexp(1, 500)
	fixtures := []struct {
		name   string
		points [3]PaintPoint
	}{
		{
			name:   "subnormal",
			points: [3]PaintPoint{{X: 0, Y: 0}, {X: 8 * tiny, Y: 0}, {X: 0, Y: 8 * tiny}},
		},
		{
			name: "large-translated-ulp",
			points: [3]PaintPoint{
				{X: math.Ldexp(1, 500), Y: math.Ldexp(1, 500)},
				{X: math.Ldexp(1, 500) + 8*step, Y: math.Ldexp(1, 500)},
				{X: math.Ldexp(1, 500), Y: math.Ldexp(1, 500) + 8*step},
			},
		},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			for permutationIndex, order := range permutations {
				vertices := [3]PaintPoint{
					fixture.points[order[0]], fixture.points[order[1]], fixture.points[order[2]],
				}
				a, b, c := vertices[0], vertices[1], vertices[2]
				orientation := rasterTriangleEdge(a, b, c.X, c.Y)
				if orientation == 0 || math.IsNaN(orientation) {
					t.Fatalf("fixture unexpectedly degenerate for permutation %d: %+v", permutationIndex, vertices)
				}
				if orientation < 0 {
					b, c = c, b
				}
				ccw := [3]PaintPoint{a, b, c}
				for edgeIndex := 0; edgeIndex < 3; edgeIndex++ {
					start, end := ccw[edgeIndex], ccw[(edgeIndex+1)%3]
					sample := PaintPoint{X: start.X + (end.X-start.X)/2, Y: start.Y + (end.Y-start.Y)/2}
					want := end.Y-start.Y < 0 || (end.Y == start.Y && end.X-start.X > 0)
					got := rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y)
					if got != want {
						t.Errorf("permutation %d edge %d midpoint (%g,%g): covered=%v, want %v; edge=%+v -> %+v",
							permutationIndex, edgeIndex, sample.X, sample.Y, got, want, start, end)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftSharedEdgeHasExactlyOneOwnerAtExtremeScales verifies
// that adjacent triangles never both include or both exclude their common
// edge, independent of winding and coordinate magnitude.
func TestRasterTopLeftSharedEdgeHasExactlyOneOwnerAtExtremeScales(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	tiny := math.SmallestNonzeroFloat64
	base := math.Ldexp(1, 500)
	step := math.Nextafter(base, math.Inf(1)) - base
	fixtures := []struct {
		name           string
		square         [4]PaintPoint
		sharedMidpoint PaintPoint
	}{
		{
			name: "subnormal-square",
			square: [4]PaintPoint{
				{X: 0, Y: 0}, {X: 8 * tiny, Y: 0},
				{X: 8 * tiny, Y: 8 * tiny}, {X: 0, Y: 8 * tiny},
			},
			sharedMidpoint: PaintPoint{X: 4 * tiny, Y: 4 * tiny},
		},
		{
			name: "large-translated-ulp-square",
			square: [4]PaintPoint{
				{X: base, Y: base}, {X: base + 8*step, Y: base},
				{X: base + 8*step, Y: base + 8*step}, {X: base, Y: base + 8*step},
			},
			sharedMidpoint: PaintPoint{X: base + 4*step, Y: base + 4*step},
		},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			triangles := [2][3]PaintPoint{
				{fixture.square[0], fixture.square[1], fixture.square[2]},
				{fixture.square[0], fixture.square[2], fixture.square[3]},
			}
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					owners := 0
					for triangleIndex, order := range [2][3]int{firstOrder, secondOrder} {
						original := triangles[triangleIndex]
						a, b, c := original[order[0]], original[order[1]], original[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("triangle %d unexpectedly degenerate", triangleIndex)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, fixture.sharedMidpoint.X, fixture.sharedMidpoint.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("permutations %d/%d: shared-edge midpoint (%g,%g) has %d owners, want exactly one",
							firstPermutation, secondPermutation, fixture.sharedMidpoint.X, fixture.sharedMidpoint.Y, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftSharedVertexOwnershipIsPermutationInvariant verifies
// that half-open edge ownership at every tessellation vertex is unchanged
// by independently reordering either adjacent triangle's vertices.
func TestRasterTopLeftSharedVertexOwnershipIsPermutationInvariant(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	tiny := math.SmallestNonzeroFloat64
	base := math.Ldexp(1, 500)
	step := math.Nextafter(base, math.Inf(1)) - base
	fixtures := []struct {
		name   string
		square [4]PaintPoint
	}{
		{
			name: "subnormal-square",
			square: [4]PaintPoint{
				{X: 0, Y: 0}, {X: 8 * tiny, Y: 0},
				{X: 8 * tiny, Y: 8 * tiny}, {X: 0, Y: 8 * tiny},
			},
		},
		{
			name: "large-translated-ulp-square",
			square: [4]PaintPoint{
				{X: base, Y: base}, {X: base + 8*step, Y: base},
				{X: base + 8*step, Y: base + 8*step}, {X: base, Y: base + 8*step},
			},
		},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			triangles := [2][3]PaintPoint{
				{fixture.square[0], fixture.square[1], fixture.square[2]},
				{fixture.square[0], fixture.square[2], fixture.square[3]},
			}
			for vertexIndex, vertex := range fixture.square {
				baselineOwners := 0
				for _, triangle := range triangles {
					a, b, c := triangle[0], triangle[1], triangle[2]
					if rasterTriangleEdge(a, b, c.X, c.Y) < 0 {
						b, c = c, b
					}
					if rasterTriangleContainsTopLeft(a, b, c, vertex.X, vertex.Y) {
						baselineOwners++
					}
				}
				if baselineOwners > 1 {
					t.Fatalf("vertex %d has %d owners in canonical tessellation", vertexIndex, baselineOwners)
				}
				for firstPermutation, firstOrder := range permutations {
					for secondPermutation, secondOrder := range permutations {
						owners := 0
						for triangleIndex, order := range [2][3]int{firstOrder, secondOrder} {
							original := triangles[triangleIndex]
							a, b, c := original[order[0]], original[order[1]], original[order[2]]
							orientation := rasterTriangleEdge(a, b, c.X, c.Y)
							if orientation < 0 {
								b, c = c, b
							}
							if rasterTriangleContainsTopLeft(a, b, c, vertex.X, vertex.Y) {
								owners++
							}
						}
						if owners != baselineOwners {
							t.Errorf("vertex %d permutations %d/%d: got %d owners, canonical ownership is %d",
								vertexIndex, firstPermutation, secondPermutation, owners, baselineOwners)
						}
					}
				}
			}
		})
	}
}

// TestRasterTopLeftSharedEdgeInteriorHasExactlyOneOwnerAcrossItsLength
// verifies ownership at every interior ULP/subnormal step of a shared edge,
// not only at its midpoint.
func TestRasterTopLeftSharedEdgeInteriorHasExactlyOneOwnerAcrossItsLength(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	tiny := math.SmallestNonzeroFloat64
	base := math.Ldexp(1, 500)
	step := math.Nextafter(base, math.Inf(1)) - base
	fixtures := []struct {
		name          string
		square        [4]PaintPoint
		sharedSamples []PaintPoint
	}{
		{
			name: "subnormal-square",
			square: [4]PaintPoint{
				{X: 0, Y: 0}, {X: 8 * tiny, Y: 0},
				{X: 8 * tiny, Y: 8 * tiny}, {X: 0, Y: 8 * tiny},
			},
			sharedSamples: []PaintPoint{
				{X: tiny, Y: tiny}, {X: 2 * tiny, Y: 2 * tiny},
				{X: 3 * tiny, Y: 3 * tiny}, {X: 4 * tiny, Y: 4 * tiny},
				{X: 5 * tiny, Y: 5 * tiny}, {X: 6 * tiny, Y: 6 * tiny},
				{X: 7 * tiny, Y: 7 * tiny},
			},
		},
		{
			name: "large-translated-ulp-square",
			square: [4]PaintPoint{
				{X: base, Y: base}, {X: base + 8*step, Y: base},
				{X: base + 8*step, Y: base + 8*step}, {X: base, Y: base + 8*step},
			},
			sharedSamples: []PaintPoint{
				{X: base + step, Y: base + step},
				{X: base + 2*step, Y: base + 2*step},
				{X: base + 3*step, Y: base + 3*step},
				{X: base + 4*step, Y: base + 4*step},
				{X: base + 5*step, Y: base + 5*step},
				{X: base + 6*step, Y: base + 6*step},
				{X: base + 7*step, Y: base + 7*step},
			},
		},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			triangles := [2][3]PaintPoint{
				{fixture.square[0], fixture.square[1], fixture.square[2]},
				{fixture.square[0], fixture.square[2], fixture.square[3]},
			}
			for sampleIndex, sample := range fixture.sharedSamples {
				for firstPermutation, firstOrder := range permutations {
					for secondPermutation, secondOrder := range permutations {
						owners := 0
						for triangleIndex, order := range [2][3]int{firstOrder, secondOrder} {
							original := triangles[triangleIndex]
							a, b, c := original[order[0]], original[order[1]], original[order[2]]
							orientation := rasterTriangleEdge(a, b, c.X, c.Y)
							if orientation == 0 || math.IsNaN(orientation) {
								t.Fatalf("triangle %d unexpectedly degenerate", triangleIndex)
							}
							if orientation < 0 {
								b, c = c, b
							}
							if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
								owners++
							}
						}
						if owners != 1 {
							t.Errorf("sample %d (%g,%g), permutations %d/%d: got %d owners, want exactly one",
								sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
						}
					}
				}
			}
		})
	}
}

// TestRasterTopLeftSharedOwnershipIsInvariantToSignedZero verifies that the sign bit of zero coordinates cannot change
// ownership of a shared horizontal edge. IEEE-754 +0 and -0 denote the same
// geometric location, so all endpoint/sample sign combinations and vertex
// permutations must retain exactly-one-triangle ownership.
func TestRasterTopLeftSharedOwnershipIsInvariantToSignedZero(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	zero := func(negative bool) float64 {
		if negative {
			return math.Copysign(0, -1)
		}
		return 0
	}
	for mask := 0; mask < 32; mask++ {
		aFirst := PaintPoint{X: 0, Y: zero(mask&1 != 0)}
		bFirst := PaintPoint{X: 4, Y: zero(mask&2 != 0)}
		bSecond := PaintPoint{X: 4, Y: zero(mask&4 != 0)}
		aSecond := PaintPoint{X: 0, Y: zero(mask&8 != 0)}
		first := [3]PaintPoint{aFirst, bFirst, {X: 2, Y: 2}}
		second := [3]PaintPoint{bSecond, aSecond, {X: 2, Y: -2}}
		for sampleIndex := 0; sampleIndex < 3; sampleIndex++ {
			sample := PaintPoint{X: 1 + float64(sampleIndex), Y: zero(mask&16 != 0)}
			t.Run(fmt.Sprintf("zero-sign-mask-%02d/sample-%d", mask, sampleIndex), func(t *testing.T) {
				for firstPermutation, firstOrder := range permutations {
					for secondPermutation, secondOrder := range permutations {
						triangles := [2][3]PaintPoint{first, second}
						orders := [2][3]int{firstOrder, secondOrder}
						owners := 0
						for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
							triangle := triangles[triangleIndex]
							order := orders[triangleIndex]
							a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
							orientation := rasterTriangleEdge(a, b, c.X, c.Y)
							if orientation == 0 || math.IsNaN(orientation) {
								t.Fatalf("degenerate signed-zero fixture: %+v", triangle)
							}
							if orientation < 0 {
								b, c = c, b
							}
							if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
								owners++
							}
						}
						if owners != 1 {
							t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
								firstPermutation, secondPermutation, sample, owners)
						}
					}
				}
			})
		}
	}
}

// TestRasterTopLeftDiagonalSharedEdgeOwnershipIsInvariantToSignedZero verifies
// signed-zero sample coordinates on a diagonal shared edge through the origin.
func TestRasterTopLeftDiagonalSharedEdgeOwnershipIsInvariantToSignedZero(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -2, Y: -2}, {X: 2, Y: 2}, {X: 2, Y: -2},
	}
	second := [3]PaintPoint{
		{X: 2, Y: 2}, {X: -2, Y: -2}, {X: -2, Y: 2},
	}
	zero := func(negative bool) float64 {
		if negative {
			return math.Copysign(0, -1)
		}
		return 0
	}
	for mask := 0; mask < 4; mask++ {
		sample := PaintPoint{X: zero(mask&1 != 0), Y: zero(mask&2 != 0)}
		t.Run(fmt.Sprintf("sample-zero-sign-mask-%02b", mask), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate diagonal fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftDiagonalSharedEdgeOwnsSubnormalSamplesAroundSignedZero
// verifies that every representable subnormal sample around the origin on a
// diagonal shared edge has exactly one owner, independent of vertex order.
func TestRasterTopLeftDiagonalSharedEdgeOwnsSubnormalSamplesAroundSignedZero(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -2, Y: -2}, {X: 2, Y: 2}, {X: 2, Y: -2},
	}
	second := [3]PaintPoint{
		{X: 2, Y: 2}, {X: -2, Y: -2}, {X: -2, Y: 2},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 16)
	for step := -7; step <= 7; step++ {
		if step == 0 {
			samples = append(samples,
				PaintPoint{X: 0, Y: 0},
				PaintPoint{X: math.Copysign(0, -1), Y: math.Copysign(0, -1)},
			)
			continue
		}
		value := float64(step) * tiny
		samples = append(samples, PaintPoint{X: value, Y: value})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("subnormal-edge-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate diagonal fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftShallowDiagonalSharedEdgeOwnsSubnormalSamples verifies
// exact ownership for subnormal samples on a non-unit-slope shared diagonal.
func TestRasterTopLeftShallowDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -2, Y: -4}, {X: 2, Y: 4}, {X: 2, Y: -4},
	}
	second := [3]PaintPoint{
		{X: 2, Y: 4}, {X: -2, Y: -4}, {X: -2, Y: 4},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 18)
	for step := -7; step <= 7; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		x := float64(step) * tiny
		samples = append(samples, PaintPoint{X: x, Y: 2 * x})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("slope-two-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate slope-two fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftThreeHalvesDiagonalSharedEdgeOwnsSubnormalSamples verifies
// ownership on a slope-3/2 edge using exactly representable subnormal pairs.
func TestRasterTopLeftThreeHalvesDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -2, Y: -3}, {X: 2, Y: 3}, {X: 2, Y: -3},
	}
	second := [3]PaintPoint{
		{X: 2, Y: 3}, {X: -2, Y: -3}, {X: -2, Y: 3},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 11)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// Even X steps and corresponding triple Y steps keep both
		// coordinates exactly representable at subnormal magnitudes.
		samples = append(samples, PaintPoint{
			X: float64(2*step) * tiny,
			Y: float64(3*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("slope-three-halves-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate slope-three-halves fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftHalfSlopeDiagonalSharedEdgeOwnsSubnormalSamples verifies
// shared-edge ownership for exact subnormal samples on a slope-1/2 diagonal.
func TestRasterTopLeftHalfSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: -2}, {X: 4, Y: 2}, {X: 4, Y: -2},
	}
	second := [3]PaintPoint{
		{X: 4, Y: 2}, {X: -4, Y: -2}, {X: -4, Y: 2},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 11)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(2*step) * tiny,
			Y: float64(step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("slope-one-half-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate slope-one-half fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftThreeQuarterSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a slope-3/4 diagonal at subnormal magnitudes.
func TestRasterTopLeftThreeQuarterSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: -3}, {X: 4, Y: 3}, {X: 4, Y: -3},
	}
	second := [3]PaintPoint{
		{X: 4, Y: 3}, {X: -4, Y: -3}, {X: -4, Y: 3},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(4*step) * tiny,
			Y: float64(3*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("slope-three-quarters-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate slope-three-quarters fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeThreeQuarterSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative-slope diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeThreeQuarterSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: 3}, {X: 4, Y: -3}, {X: 4, Y: 3},
	}
	second := [3]PaintPoint{
		{X: 4, Y: -3}, {X: -4, Y: 3}, {X: -4, Y: -3},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(4*step) * tiny,
			Y: float64(-3*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-three-quarters-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-three-quarters fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeHalfSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-1/2 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeHalfSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: 2}, {X: 4, Y: -2}, {X: 4, Y: 2},
	}
	second := [3]PaintPoint{
		{X: 4, Y: -2}, {X: -4, Y: 2}, {X: -4, Y: -2},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(2*step) * tiny,
			Y: float64(-step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-one-half-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-one-half fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeThreeHalvesSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-3/2 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeThreeHalvesSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: 6}, {X: 4, Y: -6}, {X: 4, Y: 6},
	}
	second := [3]PaintPoint{
		{X: 4, Y: -6}, {X: -4, Y: 6}, {X: -4, Y: -6},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(2*step) * tiny,
			Y: float64(-3*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-three-halves-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-three-halves fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeTwoThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-2/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeTwoThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 2}, {X: 3, Y: -2}, {X: 3, Y: 2},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -2}, {X: -3, Y: 2}, {X: -3, Y: -2},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-2*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-two-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeThirdSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-1/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeThirdSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 1}, {X: 3, Y: -1}, {X: 3, Y: 1},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -1}, {X: -3, Y: 1}, {X: -3, Y: -1},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-one-third-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-one-third fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeFourThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-4/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeFourThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 4}, {X: 3, Y: -4}, {X: 3, Y: 4},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -4}, {X: -3, Y: 4}, {X: -3, Y: -4},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-4*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-four-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeFiveThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-5/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeFiveThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 5}, {X: 3, Y: -5}, {X: 3, Y: 5},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -5}, {X: -3, Y: 5}, {X: -3, Y: -5},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-5*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-five-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeFiveQuartersSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-5/4 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeFiveQuartersSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: 5}, {X: 4, Y: -5}, {X: 4, Y: 5},
	}
	second := [3]PaintPoint{
		{X: 4, Y: -5}, {X: -4, Y: 5}, {X: -4, Y: -5},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(4*step) * tiny,
			Y: float64(-5*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-five-quarters-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-five-quarters fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeSevenQuartersSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-7/4 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeSevenQuartersSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: 7}, {X: 4, Y: -7}, {X: 4, Y: 7},
	}
	second := [3]PaintPoint{
		{X: 4, Y: -7}, {X: -4, Y: 7}, {X: -4, Y: -7},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(4*step) * tiny,
			Y: float64(-7*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-seven-quarters-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-seven-quarters fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeSevenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-7/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeSevenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 7}, {X: 3, Y: -7}, {X: 3, Y: 7},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -7}, {X: -3, Y: 7}, {X: -3, Y: -7},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-7*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-seven-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeNineQuartersSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-9/4 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeNineQuartersSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: 9}, {X: 4, Y: -9}, {X: 4, Y: 9},
	}
	second := [3]PaintPoint{
		{X: 4, Y: -9}, {X: -4, Y: 9}, {X: -4, Y: -9},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(4*step) * tiny,
			Y: float64(-9*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-nine-quarters-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-nine-quarters fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeEightThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-8/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeEightThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 8}, {X: 3, Y: -8}, {X: 3, Y: 8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -8}, {X: -3, Y: 8}, {X: -3, Y: -8},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-8*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-eight-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeTenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-10/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeTenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 10}, {X: 3, Y: -10}, {X: 3, Y: 10},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -10}, {X: -3, Y: 10}, {X: -3, Y: -10},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-10*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-ten-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-ten-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeElevenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a negative slope-11/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftNegativeElevenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 11}, {X: 3, Y: -11}, {X: 3, Y: 11},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -11}, {X: -3, Y: 11}, {X: -3, Y: -11},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-11*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-slope-eleven-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-slope-eleven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftPositiveElevenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a positive slope-11/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftPositiveElevenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -11}, {X: 3, Y: 11}, {X: 3, Y: -11},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 11}, {X: -3, Y: -11}, {X: -3, Y: 11},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(11*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-eleven-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-eleven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftPositiveTenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a positive slope-10/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftPositiveTenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -10}, {X: 3, Y: 10}, {X: 3, Y: -10},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 10}, {X: -3, Y: -10}, {X: -3, Y: 10},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(10*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-ten-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-ten-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftPositiveNineThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a positive slope-9/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftPositiveNineThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -9}, {X: 3, Y: 9}, {X: 3, Y: -9},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 9}, {X: -3, Y: -9}, {X: -3, Y: 9},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(9*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-nine-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-nine-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftPositiveEightThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples
// verifies exact ownership on a positive slope-8/3 diagonal at subnormal magnitudes.
func TestRasterTopLeftPositiveEightThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -8}, {X: 3, Y: 8}, {X: 3, Y: -8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 8}, {X: -3, Y: -8}, {X: -3, Y: 8},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(8*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-eight-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveSevenThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -7}, {X: 3, Y: 7}, {X: 3, Y: -8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 7}, {X: -3, Y: -7}, {X: -3, Y: 7},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(7*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-seven-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveSixThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -6}, {X: 3, Y: 6}, {X: 3, Y: -8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 6}, {X: -3, Y: -6}, {X: -3, Y: 6},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(6*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-six-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveFiveThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -5}, {X: 3, Y: 5}, {X: 3, Y: -8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 5}, {X: -3, Y: -5}, {X: -3, Y: 5},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(5*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-five-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveFourThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -4}, {X: 3, Y: 4}, {X: 3, Y: -8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 4}, {X: -3, Y: -4}, {X: -3, Y: 4},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(4*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-four-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveThreeThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -3}, {X: 3, Y: 3}, {X: 3, Y: -8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 3}, {X: -3, Y: -3}, {X: -3, Y: 3},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(3*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-three-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveTwoThirdsSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -2}, {X: 3, Y: 2}, {X: 3, Y: -8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 2}, {X: -3, Y: -2}, {X: -3, Y: 2},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(2*step) * tiny,
			Y: float64(2*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-two-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveOneThirdSlopeDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -1}, {X: 3, Y: 1}, {X: 3, Y: -8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 1}, {X: -3, Y: -1}, {X: -3, Y: 1},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(step) * tiny,
			Y: float64(step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-slope-one-third-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-slope-one-third fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftPositiveOneThirdSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples
// verifies ownership at actual representable points on the y=x/3 shared edge.
// The sample lattice deliberately uses (3k, k) rather than (k, k), so every
// nonzero sample lies on the exact fixture edge.
func TestRasterTopLeftPositiveOneThirdSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -1}, {X: 3, Y: 1}, {X: 3, Y: -8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 1}, {X: -3, Y: -1}, {X: -3, Y: 1},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-third-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-third fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeOneThirdSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples
// verifies ownership at actual representable points on the y=-x/3 shared edge.
// The sample lattice uses (3k, -k), ensuring every nonzero point lies exactly
// on the shared diagonal rather than merely near it.
func TestRasterTopLeftNegativeOneThirdSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 1}, {X: 3, Y: -1}, {X: 3, Y: 1},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -1}, {X: -3, Y: 1}, {X: -3, Y: -1},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-one-third-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-one-third fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeTwoThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples
// explicitly verifies representable samples on the y=-2x/3 shared edge.
func TestRasterTopLeftNegativeTwoThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 2}, {X: 3, Y: -2}, {X: 3, Y: 2},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -2}, {X: -3, Y: 2}, {X: -3, Y: -2},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-2*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeFourThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples
// explicitly verifies representable samples on the y=-4x/3 shared edge.
func TestRasterTopLeftNegativeFourThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 4}, {X: 3, Y: -4}, {X: 3, Y: 4},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -4}, {X: -3, Y: 4}, {X: -3, Y: -4},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-4*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeFiveThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples
// explicitly verifies representable samples on the y=-5x/3 shared edge.
func TestRasterTopLeftNegativeFiveThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 5}, {X: 3, Y: -5}, {X: 3, Y: 5},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -5}, {X: -3, Y: 5}, {X: -3, Y: -5},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-5*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeSevenThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples
// explicitly verifies representable samples on the y=-7x/3 shared edge.
func TestRasterTopLeftNegativeSevenThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 7}, {X: 3, Y: -7}, {X: 3, Y: 7},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -7}, {X: -3, Y: 7}, {X: -3, Y: -7},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-7*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeEightThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples
// explicitly verifies representable samples on the y=-8x/3 shared edge.
func TestRasterTopLeftNegativeEightThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 8}, {X: 3, Y: -8}, {X: 3, Y: 8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -8}, {X: -3, Y: 8}, {X: -3, Y: -8},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-8*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeTenThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples
// explicitly verifies representable samples on the y=-10x/3 shared edge.
func TestRasterTopLeftNegativeTenThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 10}, {X: 3, Y: -10}, {X: 3, Y: 10},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -10}, {X: -3, Y: 10}, {X: -3, Y: -10},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-10*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-ten-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-ten-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftNegativeElevenThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 11}, {X: 3, Y: -11}, {X: 3, Y: 11},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -11}, {X: -3, Y: 11}, {X: -3, Y: -11},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-11*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-eleven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-eleven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftNegativeThirteenThirdsSlopeDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 13}, {X: 3, Y: -13}, {X: 3, Y: 13},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -13}, {X: -3, Y: 13}, {X: -3, Y: -13},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-13*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-thirteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-thirteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeFourteenThirdsDiagonalSharedEdgeOwnsSubnormalSamples verifies exact shared-edge ownership for subnormal samples
// on the negative slope-14/3 diagonal, including all signed-zero forms.
func TestRasterTopLeftNegativeFourteenThirdsDiagonalSharedEdgeOwnsSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -9, Y: 42}, {X: 9, Y: -42}, {X: 9, Y: 42},
	}
	second := [3]PaintPoint{
		{X: 9, Y: -42}, {X: -9, Y: 42}, {X: -9, Y: -42},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// x=3k and y=-14k are exactly representable subnormal multiples.
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-14*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		for firstPermutation, firstOrder := range permutations {
			for secondPermutation, secondOrder := range permutations {
				triangles := [2][3]PaintPoint{first, second}
				orders := [2][3]int{firstOrder, secondOrder}
				owners := 0
				for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
					triangle := triangles[triangleIndex]
					order := orders[triangleIndex]
					a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
					orientation := rasterTriangleEdge(a, b, c.X, c.Y)
					if orientation == 0 || math.IsNaN(orientation) {
						t.Fatalf("degenerate negative-slope-fourteen-thirds fixture: %+v", triangle)
					}
					if orientation < 0 {
						b, c = c, b
					}
					if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
						owners++
					}
				}
				if owners != 1 {
					t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
						sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
				}
			}
		}
	}
}

// TestRasterTopLeftNegativeFifteenFourthsDiagonalSharedEdgeOwnsExactSubnormalSamples verifies exact ownership on the negative slope-15/4 shared edge
// for subnormal samples and all signed-zero representations at the origin.
func TestRasterTopLeftNegativeFifteenFourthsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: 15}, {X: 4, Y: -15}, {X: 4, Y: 15},
	}
	second := [3]PaintPoint{
		{X: 4, Y: -15}, {X: -4, Y: 15}, {X: -4, Y: -15},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// x=4k and y=-15k are exact integer multiples of the least subnormal.
		samples = append(samples, PaintPoint{
			X: float64(4*step) * tiny,
			Y: float64(-15*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-fifteen-fourths-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-fifteen-fourths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
							sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeSixteenFifthsDiagonalSharedEdgeOwnsExactSubnormalSamples verifies exact ownership on the negative slope-16/5 shared edge
// for subnormal samples and all signed-zero representations at the origin.
func TestRasterTopLeftNegativeSixteenFifthsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -5, Y: 16}, {X: 5, Y: -16}, {X: 5, Y: 16},
	}
	second := [3]PaintPoint{
		{X: 5, Y: -16}, {X: -5, Y: 16}, {X: -5, Y: -16},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// x=5k and y=-16k are exact integer multiples of the least subnormal.
		samples = append(samples, PaintPoint{
			X: float64(5*step) * tiny,
			Y: float64(-16*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-sixteen-fifths-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-sixteen-fifths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
							sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeSeventeenFourthsDiagonalSharedEdgeOwnsExactSubnormalSamples verifies exact ownership on the negative slope-17/4 shared edge
// for subnormal samples and all signed-zero representations at the origin.
func TestRasterTopLeftNegativeSeventeenFourthsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: 17}, {X: 4, Y: -17}, {X: 4, Y: 17},
	}
	second := [3]PaintPoint{
		{X: 4, Y: -17}, {X: -4, Y: 17}, {X: -4, Y: -17},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// x=4k and y=-17k are exact integer multiples of the least subnormal.
		samples = append(samples, PaintPoint{
			X: float64(4*step) * tiny,
			Y: float64(-17*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-seventeen-fourths-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-seventeen-fourths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
							sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeEighteenFifthsDiagonalSharedEdgeOwnsExactSubnormalSamples verifies exact ownership on the negative slope-18/5 shared edge
// for subnormal samples and all signed-zero representations at the origin.
func TestRasterTopLeftNegativeEighteenFifthsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -5, Y: 18}, {X: 5, Y: -18}, {X: 5, Y: 18},
	}
	second := [3]PaintPoint{
		{X: 5, Y: -18}, {X: -5, Y: 18}, {X: -5, Y: -18},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// x=5k and y=-18k are exact integer multiples of the least subnormal.
		samples = append(samples, PaintPoint{
			X: float64(5*step) * tiny,
			Y: float64(-18*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-eighteen-fifths-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-eighteen-fifths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
							sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeNineteenFifthsDiagonalSharedEdgeOwnsExactSubnormalSamples verifies exact ownership on the negative slope-19/5 shared edge
// for subnormal samples and all signed-zero representations at the origin.
func TestRasterTopLeftNegativeNineteenFifthsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -5, Y: 19}, {X: 5, Y: -19}, {X: 5, Y: 19},
	}
	second := [3]PaintPoint{
		{X: 5, Y: -19}, {X: -5, Y: 19}, {X: -5, Y: -19},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// x=5k and y=-19k are exact integer multiples of the least subnormal.
		samples = append(samples, PaintPoint{
			X: float64(5*step) * tiny,
			Y: float64(-19*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-nineteen-fifths-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-nineteen-fifths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
							sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeTwentySeventhsDiagonalSharedEdgeOwnsExactSubnormalSamples verifies exact ownership on the negative slope-20/7 shared edge
// for subnormal samples and all signed-zero representations at the origin.
func TestRasterTopLeftNegativeTwentySeventhsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -7, Y: 20}, {X: 7, Y: -20}, {X: 7, Y: 20},
	}
	second := [3]PaintPoint{
		{X: 7, Y: -20}, {X: -7, Y: 20}, {X: -7, Y: -20},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// x=7k and y=-20k are exact integer multiples of the least subnormal.
		samples = append(samples, PaintPoint{
			X: float64(7*step) * tiny,
			Y: float64(-20*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-twenty-sevenths-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-twenty-sevenths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
							sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeTwentyOneFourthsDiagonalSharedEdgeOwnsExactSubnormalSamples verifies exact ownership on the negative slope-21/4 shared edge
// for subnormal samples and all signed-zero representations at the origin.
func TestRasterTopLeftNegativeTwentyOneFourthsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: 21}, {X: 4, Y: -21}, {X: 4, Y: 21},
	}
	second := [3]PaintPoint{
		{X: 4, Y: -21}, {X: -4, Y: 21}, {X: -4, Y: -21},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// x=4k and y=-21k are exact integer multiples of the least subnormal.
		samples = append(samples, PaintPoint{
			X: float64(4*step) * tiny,
			Y: float64(-21*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-twenty-one-fourths-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-twenty-one-fourths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
							sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeTwentyTwoFifthsDiagonalSharedEdgeOwnsExactSubnormalSamples verifies exact ownership on the negative slope-22/5 shared edge
// for subnormal samples and all signed-zero representations at the origin.
func TestRasterTopLeftNegativeTwentyTwoFifthsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -5, Y: 22}, {X: 5, Y: -22}, {X: 5, Y: 22},
	}
	second := [3]PaintPoint{
		{X: 5, Y: -22}, {X: -5, Y: 22}, {X: -5, Y: -22},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// x=5k and y=-22k are exact integer multiples of the least subnormal.
		samples = append(samples, PaintPoint{
			X: float64(5*step) * tiny,
			Y: float64(-22*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-twenty-two-fifths-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-twenty-two-fifths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
							sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeTwentyThreeFourthsDiagonalSharedEdgeOwnsExactSubnormalSamples verifies exact ownership on the negative slope-23/4 shared edge
// for subnormal samples and all signed-zero representations at the origin.
func TestRasterTopLeftNegativeTwentyThreeFourthsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -4, Y: 23}, {X: 4, Y: -23}, {X: 4, Y: 23},
	}
	second := [3]PaintPoint{
		{X: 4, Y: -23}, {X: -4, Y: 23}, {X: -4, Y: -23},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		// x=4k and y=-23k are exact integer multiples of the least subnormal.
		samples = append(samples, PaintPoint{
			X: float64(4*step) * tiny,
			Y: float64(-23*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-twenty-three-fourths-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-twenty-three-fourths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
							sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

// TestRasterTopLeftNegativeFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples verifies exact ownership on the negative slope-4/3 shared edge
// for subnormal samples and all signed-zero representations at the origin.
func TestRasterTopLeftNegativeFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 4}, {X: 3, Y: -4}, {X: 3, Y: 4},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -4}, {X: -3, Y: 4}, {X: -3, Y: -4},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
				continue
			}
			continue
		}
		// x=3k and y=-4k are exact integer multiples of the least subnormal.
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-4*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-four-thirds-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("sample %d (%g,%g), vertex permutations %d/%d: owners=%d, want exactly one",
							sampleIndex, sample.X, sample.Y, firstPermutation, secondPermutation, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftNegativeFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: 5}, {X: 3, Y: -5}, {X: 3, Y: 5},
	}
	second := [3]PaintPoint{
		{X: 3, Y: -5}, {X: -3, Y: 5}, {X: -3, Y: -5},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(-5*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftNegativeSixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -1, Y: 2}, {X: 1, Y: -2}, {X: 1, Y: 2},
	}
	second := [3]PaintPoint{
		{X: 1, Y: -2}, {X: -1, Y: 2}, {X: -1, Y: -2},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(step) * tiny,
			Y: float64(-2*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -2}, {X: 3, Y: 2}, {X: 3, Y: -2},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 2}, {X: -3, Y: -2}, {X: -3, Y: 2},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(2*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -4}, {X: 3, Y: 4}, {X: 3, Y: -4},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 4}, {X: -3, Y: -4}, {X: -3, Y: 4},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(4*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -5}, {X: 3, Y: 5}, {X: 3, Y: -5},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 5}, {X: -3, Y: -5}, {X: -3, Y: 5},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(5*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveSevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -7}, {X: 3, Y: 7}, {X: 3, Y: -7},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 7}, {X: -3, Y: -7}, {X: -3, Y: 7},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(7*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -8}, {X: 3, Y: 8}, {X: 3, Y: -8},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 8}, {X: -3, Y: -8}, {X: -3, Y: 8},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(8*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveTenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -10}, {X: 3, Y: 10}, {X: 3, Y: -10},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 10}, {X: -3, Y: -10}, {X: -3, Y: 10},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(10*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ten-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ten-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveElevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -11}, {X: 3, Y: 11}, {X: 3, Y: -11},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 11}, {X: -3, Y: -11}, {X: -3, Y: 11},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(11*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eleven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eleven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveThirteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -13}, {X: 3, Y: 13}, {X: 3, Y: -13},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 13}, {X: -3, Y: -13}, {X: -3, Y: 13},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(13*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveFourteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -14}, {X: 3, Y: 14}, {X: 3, Y: -14},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 14}, {X: -3, Y: -14}, {X: -3, Y: 14},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(14*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fourteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fourteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveFifteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -15}, {X: 3, Y: 15}, {X: 3, Y: -15},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 15}, {X: -3, Y: -15}, {X: -3, Y: 15},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(15*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveSixteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -16}, {X: 3, Y: 16}, {X: 3, Y: -16},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 16}, {X: -3, Y: -16}, {X: -3, Y: 16},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(16*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveSeventeenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -17}, {X: 3, Y: 17}, {X: 3, Y: -17},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 17}, {X: -3, Y: -17}, {X: -3, Y: 17},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(17*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventeen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventeen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveEighteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -18}, {X: 3, Y: 18}, {X: 3, Y: -18},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 18}, {X: -3, Y: -18}, {X: -3, Y: 18},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(18*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eighteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eighteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveNineteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -19}, {X: 3, Y: 19}, {X: 3, Y: -19},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 19}, {X: -3, Y: -19}, {X: -3, Y: 19},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(19*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-nineteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-nineteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveTwentyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -20}, {X: 3, Y: 20}, {X: 3, Y: -20},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 20}, {X: -3, Y: -20}, {X: -3, Y: 20},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(20*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-twenty-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-twenty-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveTwentyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -21}, {X: 3, Y: 21}, {X: 3, Y: -21},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 21}, {X: -3, Y: -21}, {X: -3, Y: 21},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(21*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-twenty-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-twenty-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveTwentyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -22}, {X: 3, Y: 22}, {X: 3, Y: -22},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 22}, {X: -3, Y: -22}, {X: -3, Y: 22},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(22*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-twenty-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-twenty-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

func TestRasterTopLeftPositiveTwentyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -23}, {X: 3, Y: 23}, {X: 3, Y: -23},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 23}, {X: -3, Y: -23}, {X: -3, Y: 23},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(23*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-twenty-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-twenty-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2413: cover the negative 17/5 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftNegativeSeventeenFifthsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -5, Y: 17}, {X: 5, Y: -17}, {X: 5, Y: 17},
	}
	second := [3]PaintPoint{
		{X: 5, Y: -17}, {X: -5, Y: 17}, {X: -5, Y: -17},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(5*step) * tiny,
			Y: float64(-17*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("negative-seventeen-fifths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate negative-seventeen-fifths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2441: cover the positive 24/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveTwentyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -24}, {X: 3, Y: 24}, {X: 3, Y: -24},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 24}, {X: -3, Y: -24}, {X: -3, Y: 24},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(24*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-twenty-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-twenty-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2442: cover the positive 25/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveTwentyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -25}, {X: 3, Y: 25}, {X: 3, Y: -25},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 25}, {X: -3, Y: -25}, {X: -3, Y: 25},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(25*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-twenty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-twenty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2443: cover the positive 26/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveTwentySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -26}, {X: 3, Y: 26}, {X: 3, Y: -26},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 26}, {X: -3, Y: -26}, {X: -3, Y: 26},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(26*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-twenty-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-twenty-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2444: cover the positive 27/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveTwentySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -27}, {X: 3, Y: 27}, {X: 3, Y: -27},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 27}, {X: -3, Y: -27}, {X: -3, Y: 27},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(27*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-twenty-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-twenty-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2445: cover the positive 28/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveTwentyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -28}, {X: 3, Y: 28}, {X: 3, Y: -28},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 28}, {X: -3, Y: -28}, {X: -3, Y: 28},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(28*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-twenty-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-twenty-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2446: cover the positive 30/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveThirtyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -30}, {X: 3, Y: 30}, {X: 3, Y: -30},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 30}, {X: -3, Y: -30}, {X: -3, Y: 30},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(30*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirty-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirty-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2447: cover the positive 31/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveThirtyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -31}, {X: 3, Y: 31}, {X: 3, Y: -31},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 31}, {X: -3, Y: -31}, {X: -3, Y: 31},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(31*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirty-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirty-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2448: cover the positive 32/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveThirtyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -32}, {X: 3, Y: 32}, {X: 3, Y: -32},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 32}, {X: -3, Y: -32}, {X: -3, Y: 32},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(32*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirty-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirty-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2449: cover the positive 33/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveThirtyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -33}, {X: 3, Y: 33}, {X: 3, Y: -33},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 33}, {X: -3, Y: -33}, {X: -3, Y: 33},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(33*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirty-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirty-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2450: cover the positive 34/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveThirtyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -34}, {X: 3, Y: 34}, {X: 3, Y: -34},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 34}, {X: -3, Y: -34}, {X: -3, Y: 34},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(34*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirty-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirty-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2451: cover the positive 35/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveThirtyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -35}, {X: 3, Y: 35}, {X: 3, Y: -35},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 35}, {X: -3, Y: -35}, {X: -3, Y: 35},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(35*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2452: cover the positive 36/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveThirtySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -36}, {X: 3, Y: 36}, {X: 3, Y: -36},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 36}, {X: -3, Y: -36}, {X: -3, Y: 36},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(36*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirty-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirty-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2453: cover the positive 37/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveThirtySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -37}, {X: 3, Y: 37}, {X: 3, Y: -37},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 37}, {X: -3, Y: -37}, {X: -3, Y: 37},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(37*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirty-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirty-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2454: cover the positive 38/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveThirtyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -38}, {X: 3, Y: 38}, {X: 3, Y: -38},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 38}, {X: -3, Y: -38}, {X: -3, Y: 38},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(38*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirty-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirty-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2456: cover the positive 39/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveThirtyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -39}, {X: 3, Y: 39}, {X: 3, Y: -39},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 39}, {X: -3, Y: -39}, {X: -3, Y: 39},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(39*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-thirty-nine-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-thirty-nine-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2457: cover the positive 40/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFortyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -40}, {X: 3, Y: 40}, {X: 3, Y: -40},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 40}, {X: -3, Y: -40}, {X: -3, Y: 40},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(40*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-forty-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-forty-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2458: cover the positive 41/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFortyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -41}, {X: 3, Y: 41}, {X: 3, Y: -41},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 41}, {X: -3, Y: -41}, {X: -3, Y: 41},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(41*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-forty-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-forty-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2459: cover the positive 42/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFortyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -42}, {X: 3, Y: 42}, {X: 3, Y: -42},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 42}, {X: -3, Y: -42}, {X: -3, Y: 42},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(42*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-forty-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-forty-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2460: cover the positive 43/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFortyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -43}, {X: 3, Y: 43}, {X: 3, Y: -43},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 43}, {X: -3, Y: -43}, {X: -3, Y: 43},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(43*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-forty-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-forty-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2461: cover the positive 44/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFortyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -44}, {X: 3, Y: 44}, {X: 3, Y: -44},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 44}, {X: -3, Y: -44}, {X: -3, Y: 44},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(44*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-forty-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-forty-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2462: cover the positive 45/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFortyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -45}, {X: 3, Y: 45}, {X: 3, Y: -45},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 45}, {X: -3, Y: -45}, {X: -3, Y: 45},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(45*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-forty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-forty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2463: cover the positive 46/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFortySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -46}, {X: 3, Y: 46}, {X: 3, Y: -46},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 46}, {X: -3, Y: -46}, {X: -3, Y: 46},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(46*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-forty-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-forty-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2464: cover the positive 47/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFortySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -47}, {X: 3, Y: 47}, {X: 3, Y: -47},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 47}, {X: -3, Y: -47}, {X: -3, Y: 47},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(47*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-forty-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-forty-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2465: cover the positive 48/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFortyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -48}, {X: 3, Y: 48}, {X: 3, Y: -48},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 48}, {X: -3, Y: -48}, {X: -3, Y: 48},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(48*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-forty-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-forty-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2466: cover the positive 49/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFortyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -49}, {X: 3, Y: 49}, {X: 3, Y: -49},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 49}, {X: -3, Y: -49}, {X: -3, Y: 49},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(49*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-forty-nine-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-forty-nine-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2467: cover the positive 50/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFiftyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -50}, {X: 3, Y: 50}, {X: 3, Y: -50},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 50}, {X: -3, Y: -50}, {X: -3, Y: 50},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(50*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifty-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifty-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2468: cover the positive 51/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFiftyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -51}, {X: 3, Y: 51}, {X: 3, Y: -51},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 51}, {X: -3, Y: -51}, {X: -3, Y: 51},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(51*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifty-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifty-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2469: cover the positive 52/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFiftyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -52}, {X: 3, Y: 52}, {X: 3, Y: -52},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 52}, {X: -3, Y: -52}, {X: -3, Y: 52},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(52*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifty-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifty-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2470: cover the positive 53/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFiftyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -53}, {X: 3, Y: 53}, {X: 3, Y: -53},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 53}, {X: -3, Y: -53}, {X: -3, Y: 53},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(53*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifty-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifty-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2471: cover the positive 54/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFiftyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -54}, {X: 3, Y: 54}, {X: 3, Y: -54},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 54}, {X: -3, Y: -54}, {X: -3, Y: 54},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(54*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifty-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifty-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2472: cover the positive 55/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFiftyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -55}, {X: 3, Y: 55}, {X: 3, Y: -55},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 55}, {X: -3, Y: -55}, {X: -3, Y: 55},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(55*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2473: cover the positive 56/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFiftySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -56}, {X: 3, Y: 56}, {X: 3, Y: -56},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 56}, {X: -3, Y: -56}, {X: -3, Y: 56},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(56*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifty-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifty-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2474: cover the positive 57/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFiftySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -57}, {X: 3, Y: 57}, {X: 3, Y: -57},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 57}, {X: -3, Y: -57}, {X: -3, Y: 57},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(57*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifty-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifty-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2475: cover the positive 58/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFiftyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -58}, {X: 3, Y: 58}, {X: 3, Y: -58},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 58}, {X: -3, Y: -58}, {X: -3, Y: 58},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(58*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifty-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifty-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2476: cover the positive 59/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveFiftyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -59}, {X: 3, Y: 59}, {X: 3, Y: -59},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 59}, {X: -3, Y: -59}, {X: -3, Y: 59},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(59*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-fifty-nine-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-fifty-nine-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2477: cover the positive 60/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSixtyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -60}, {X: 3, Y: 60}, {X: 3, Y: -60},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 60}, {X: -3, Y: -60}, {X: -3, Y: 60},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(60*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixty-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixty-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2478: cover the positive 61/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSixtyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -61}, {X: 3, Y: 61}, {X: 3, Y: -61},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 61}, {X: -3, Y: -61}, {X: -3, Y: 61},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(61*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixty-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixty-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2479: cover the positive 62/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSixtyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -62}, {X: 3, Y: 62}, {X: 3, Y: -62},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 62}, {X: -3, Y: -62}, {X: -3, Y: 62},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(62*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixty-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixty-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2480: cover the positive 63/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSixtyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -63}, {X: 3, Y: 63}, {X: 3, Y: -63},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 63}, {X: -3, Y: -63}, {X: -3, Y: 63},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(63*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixty-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixty-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2481: cover the positive 64/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSixtyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -64}, {X: 3, Y: 64}, {X: 3, Y: -64},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 64}, {X: -3, Y: -64}, {X: -3, Y: 64},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(64*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixty-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixty-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2482: cover the positive 65/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSixtyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -65}, {X: 3, Y: 65}, {X: 3, Y: -65},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 65}, {X: -3, Y: -65}, {X: -3, Y: 65},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(65*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2484: cover the positive 67/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSixtySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -67}, {X: 3, Y: 67}, {X: 3, Y: -67},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 67}, {X: -3, Y: -67}, {X: -3, Y: 67},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(67*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixty-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixty-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2483: cover the positive 66/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSixtySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -66}, {X: 3, Y: 66}, {X: 3, Y: -66},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 66}, {X: -3, Y: -66}, {X: -3, Y: 66},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(66*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixty-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixty-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2485: cover the positive 68/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSixtyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -68}, {X: 3, Y: 68}, {X: 3, Y: -68},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 68}, {X: -3, Y: -68}, {X: -3, Y: 68},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(68*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixty-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixty-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2486: cover the positive 69/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSixtyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -69}, {X: 3, Y: 69}, {X: 3, Y: -69},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 69}, {X: -3, Y: -69}, {X: -3, Y: 69},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(69*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-sixty-nine-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-sixty-nine-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2487: cover the positive 70/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSeventyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -70}, {X: 3, Y: 70}, {X: 3, Y: -70},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 70}, {X: -3, Y: -70}, {X: -3, Y: 70},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{X: float64(3*step) * tiny, Y: float64(70*step) * tiny})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventy-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventy-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one", firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2488: cover the positive SeventyOneThirds diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSeventyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -71}, {X: 3, Y: 71}, {X: 3, Y: -71},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 71}, {X: -3, Y: -71}, {X: -3, Y: 71},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(71*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventyonethirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventyonethirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one", firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2489: cover the positive SeventyTwoThirds diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSeventyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -72}, {X: 3, Y: 72}, {X: 3, Y: -72},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 72}, {X: -3, Y: -72}, {X: -3, Y: 72},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(72*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventytwothirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventytwothirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one", firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2490: cover the positive 73/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSeventyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -73}, {X: 3, Y: 73}, {X: 3, Y: -73},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 73}, {X: -3, Y: -73}, {X: -3, Y: 73},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(73*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventythreethirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventythreethirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2491: cover the positive 74/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSeventyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -74}, {X: 3, Y: 74}, {X: 3, Y: -74},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 74}, {X: -3, Y: -74}, {X: -3, Y: 74},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(74*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventyfourthirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventyfourthirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2492: cover the positive 75/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSeventyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -75}, {X: 3, Y: 75}, {X: 3, Y: -75},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 75}, {X: -3, Y: -75}, {X: -3, Y: 75},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(75*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventyfivethirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventyfivethirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2493: cover the positive 76/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSeventySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -76}, {X: 3, Y: 76}, {X: 3, Y: -76},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 76}, {X: -3, Y: -76}, {X: -3, Y: 76},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(76*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventysixthirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventysixthirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2494: cover the positive 77/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSeventySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -77}, {X: 3, Y: 77}, {X: 3, Y: -77},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 77}, {X: -3, Y: -77}, {X: -3, Y: 77},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(77*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventyseventhirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventyseventythirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2495: cover the positive 78/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSeventyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -78}, {X: 3, Y: 78}, {X: 3, Y: -78},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 78}, {X: -3, Y: -78}, {X: -3, Y: 78},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(78*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventyeightthirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventyseventythirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2496: cover the positive 79/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveSeventyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -79}, {X: 3, Y: 79}, {X: 3, Y: -79},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 79}, {X: -3, Y: -79}, {X: -3, Y: 79},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(79*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-seventyninethirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventyseventythirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2497: cover the positive 80/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveEightyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -80}, {X: 3, Y: 80}, {X: 3, Y: -80},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 80}, {X: -3, Y: -80}, {X: -3, Y: 80},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(80*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eightythirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-seventyseventythirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2498: cover the positive 81/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveEightyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -81}, {X: 3, Y: 81}, {X: 3, Y: -81},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 81}, {X: -3, Y: -81}, {X: -3, Y: 81},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(81*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eighty-one-onethirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eighty-onethirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2499: cover the positive 82/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveEightyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -82}, {X: 3, Y: 82}, {X: 3, Y: -82},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 82}, {X: -3, Y: -82}, {X: -3, Y: 82},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(82*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eighty-twothirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eighty-twothirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2500: cover the positive 83/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveEightyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -83}, {X: 3, Y: 83}, {X: 3, Y: -83},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 83}, {X: -3, Y: -83}, {X: -3, Y: 83},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(83*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eighty-threethirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eighty-threethirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2501: cover the positive 84/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveEightyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -84}, {X: 3, Y: 84}, {X: 3, Y: -84},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 84}, {X: -3, Y: -84}, {X: -3, Y: 84},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(84*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eighty-fourths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eighty-fourths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2502: cover the positive 85/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveEightyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -85}, {X: 3, Y: 85}, {X: 3, Y: -85},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 85}, {X: -3, Y: -85}, {X: -3, Y: 85},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(85*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eighty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eighty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2503: cover the positive 86/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveEightySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -86}, {X: 3, Y: 86}, {X: 3, Y: -86},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 86}, {X: -3, Y: -86}, {X: -3, Y: 86},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(86*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eighty-sixths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eighty-sixths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2504: cover the positive 87/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveEightySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -87}, {X: 3, Y: 87}, {X: 3, Y: -87},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 87}, {X: -3, Y: -87}, {X: -3, Y: 87},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(87*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eighty-sevenths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eighty-sevenths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2505: cover the positive 88/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveEightyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -88}, {X: 3, Y: 88}, {X: 3, Y: -88},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 88}, {X: -3, Y: -88}, {X: -3, Y: 88},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(88*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eighty-eightths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eighty-eightths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2506: cover the positive 89/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveEightyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -89}, {X: 3, Y: 89}, {X: 3, Y: -89},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 89}, {X: -3, Y: -89}, {X: -3, Y: 89},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(89*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-eighty-nineths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-eighty-nineths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2507: cover the positive 90/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveNinetyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -90}, {X: 3, Y: 90}, {X: 3, Y: -90},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 90}, {X: -3, Y: -90}, {X: -3, Y: 90},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(90*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ninetyths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ninetyths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2508: cover the positive 91/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveNinetyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -91}, {X: 3, Y: 91}, {X: 3, Y: -91},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 91}, {X: -3, Y: -91}, {X: -3, Y: 91},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(91*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ninety-oneths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ninety-oneths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2509: cover the positive 92/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveNinetyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -92}, {X: 3, Y: 92}, {X: 3, Y: -92},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 92}, {X: -3, Y: -92}, {X: -3, Y: 92},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(92*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ninety-twoths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ninety-twoths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2510: cover the positive 93/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveNinetyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -93}, {X: 3, Y: 93}, {X: 3, Y: -93},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 93}, {X: -3, Y: -93}, {X: -3, Y: 93},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(93*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ninety-threeths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ninety-threeths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2511: cover the positive 94/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveNinetyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -94}, {X: 3, Y: 94}, {X: 3, Y: -94},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 94}, {X: -3, Y: -94}, {X: -3, Y: 94},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(94*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ninety-fourths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ninety-fourths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2512: cover the positive 95/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveNinetyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -95}, {X: 3, Y: 95}, {X: 3, Y: -95},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 95}, {X: -3, Y: -95}, {X: -3, Y: 95},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(95*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ninety-fiveths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ninety-fiveths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2513: cover the positive 96/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveNinetySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -96}, {X: 3, Y: 96}, {X: 3, Y: -96},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 96}, {X: -3, Y: -96}, {X: -3, Y: 96},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(96*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ninety-sixths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ninety-sixths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2514: cover the positive 97/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveNinetySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -97}, {X: 3, Y: 97}, {X: 3, Y: -97},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 97}, {X: -3, Y: -97}, {X: -3, Y: 97},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(97*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ninety-sevenths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ninety-sevenths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2515: cover the positive 98/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveNinetyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -98}, {X: 3, Y: 98}, {X: 3, Y: -98},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 98}, {X: -3, Y: -98}, {X: -3, Y: 98},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(98*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ninety-eightths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ninety-eightths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2516: cover the positive 99/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveNinetyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -99}, {X: 3, Y: 99}, {X: 3, Y: -99},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 99}, {X: -3, Y: -99}, {X: -3, Y: 99},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(99*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-ninety-nineths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-ninety-nineths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2517: cover the positive 100/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -100}, {X: 3, Y: 100}, {X: 3, Y: -100},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 100}, {X: -3, Y: -100}, {X: -3, Y: 100},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(100*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one hundredths-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one hundredths fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2518: cover the positive 101/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -101}, {X: 3, Y: 101}, {X: 3, Y: -101},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 101}, {X: -3, Y: -101}, {X: -3, Y: 101},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(101*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2519: cover the positive 102/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -102}, {X: 3, Y: 102}, {X: 3, Y: -102},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 102}, {X: -3, Y: -102}, {X: -3, Y: 102},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(102*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2520: cover the positive 103/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -103}, {X: 3, Y: 103}, {X: 3, Y: -103},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 103}, {X: -3, Y: -103}, {X: -3, Y: 103},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(103*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2521: cover the positive 104/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -104}, {X: 3, Y: 104}, {X: 3, Y: -104},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 104}, {X: -3, Y: -104}, {X: -3, Y: 104},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(104*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2522: cover the positive 105/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -105}, {X: 3, Y: 105}, {X: 3, Y: -105},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 105}, {X: -3, Y: -105}, {X: -3, Y: 105},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(105*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2523: cover the positive 106/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -106}, {X: 3, Y: 106}, {X: 3, Y: -106},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 106}, {X: -3, Y: -106}, {X: -3, Y: 106},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(106*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2524: cover the positive 107/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -107}, {X: 3, Y: 107}, {X: 3, Y: -107},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 107}, {X: -3, Y: -107}, {X: -3, Y: 107},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(107*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2525: cover the positive 108/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -108}, {X: 3, Y: 108}, {X: 3, Y: -108},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 108}, {X: -3, Y: -108}, {X: -3, Y: 108},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(108*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2526: cover the positive 109/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -109}, {X: 3, Y: 109}, {X: 3, Y: -109},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 109}, {X: -3, Y: -109}, {X: -3, Y: 109},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(109*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-nine-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-nine-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2527: cover the positive 110/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -110}, {X: 3, Y: 110}, {X: 3, Y: -110},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 110}, {X: -3, Y: -110}, {X: -3, Y: 110},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(110*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-ten-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-ten-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2528: cover the positive 111/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredElevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -111}, {X: 3, Y: 111}, {X: 3, Y: -111},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 111}, {X: -3, Y: -111}, {X: -3, Y: 111},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(111*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-eleven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-eleven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2529: cover the positive 112/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwelveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -112}, {X: 3, Y: 112}, {X: 3, Y: -112},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 112}, {X: -3, Y: -112}, {X: -3, Y: 112},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(112*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twelve-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twelve-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2530: cover the positive 113/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -113}, {X: 3, Y: 113}, {X: 3, Y: -113},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 113}, {X: -3, Y: -113}, {X: -3, Y: 113},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(113*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2531: cover the positive 114/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFourteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -114}, {X: 3, Y: 114}, {X: 3, Y: -114},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 114}, {X: -3, Y: -114}, {X: -3, Y: 114},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(114*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fourteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fourteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2532: cover the positive 115/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFifteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -115}, {X: 3, Y: 115}, {X: 3, Y: -115},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 115}, {X: -3, Y: -115}, {X: -3, Y: 115},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(115*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2533: cover the positive 116/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSixteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -116}, {X: 3, Y: 116}, {X: 3, Y: -116},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 116}, {X: -3, Y: -116}, {X: -3, Y: 116},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(116*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-sixteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-sixteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2534: cover the positive 117/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSeventeenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -117}, {X: 3, Y: 117}, {X: 3, Y: -117},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 117}, {X: -3, Y: -117}, {X: -3, Y: 117},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(117*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-seventeen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-seventeen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2535: cover the positive 118/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredEighteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -118}, {X: 3, Y: 118}, {X: 3, Y: -118},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 118}, {X: -3, Y: -118}, {X: -3, Y: 118},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(118*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-eighteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-eighteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2536: cover the positive 119/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredNineteenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -119}, {X: 3, Y: 119}, {X: 3, Y: -119},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 119}, {X: -3, Y: -119}, {X: -3, Y: 119},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(119*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-nineteen-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-nineteen-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2537: cover the positive 120/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwentyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -120}, {X: 3, Y: 120}, {X: 3, Y: -120},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 120}, {X: -3, Y: -120}, {X: -3, Y: 120},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(120*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twenty-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twenty-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2538: cover the positive 121/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwentyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -121}, {X: 3, Y: 121}, {X: 3, Y: -121},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 121}, {X: -3, Y: -121}, {X: -3, Y: 121},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(121*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twenty-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twenty-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2539: cover the positive 122/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwentyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -122}, {X: 3, Y: 122}, {X: 3, Y: -122},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 122}, {X: -3, Y: -122}, {X: -3, Y: 122},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(122*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twenty-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twenty-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2540: cover the positive 123/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwentyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -123}, {X: 3, Y: 123}, {X: 3, Y: -123},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 123}, {X: -3, Y: -123}, {X: -3, Y: 123},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(123*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twenty-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twenty-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2541: cover the positive 124/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwentyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -124}, {X: 3, Y: 124}, {X: 3, Y: -124},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 124}, {X: -3, Y: -124}, {X: -3, Y: 124},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(124*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twenty-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twenty-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2542: cover the positive 125/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwentyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -125}, {X: 3, Y: 125}, {X: 3, Y: -125},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 125}, {X: -3, Y: -125}, {X: -3, Y: 125},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(125*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twenty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twenty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2543: cover the positive 126/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwentySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -126}, {X: 3, Y: 126}, {X: 3, Y: -126},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 126}, {X: -3, Y: -126}, {X: -3, Y: 126},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(126*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twenty-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twenty-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2544: cover the positive 127/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwentySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -127}, {X: 3, Y: 127}, {X: 3, Y: -127},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 127}, {X: -3, Y: -127}, {X: -3, Y: 127},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(127*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twenty-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twenty-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2545: cover the positive 128/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwentyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -128}, {X: 3, Y: 128}, {X: 3, Y: -128},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 128}, {X: -3, Y: -128}, {X: -3, Y: 128},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(128*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twenty-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twenty-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2546: cover the positive 129/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredTwentyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -129}, {X: 3, Y: 129}, {X: 3, Y: -129},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 129}, {X: -3, Y: -129}, {X: -3, Y: 129},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(129*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-twenty-nine-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-twenty-nine-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2547: cover the positive 130/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirtyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -130}, {X: 3, Y: 130}, {X: 3, Y: -130},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 130}, {X: -3, Y: -130}, {X: -3, Y: 130},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(130*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirty-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirty-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2548: cover the positive 131/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirtyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -131}, {X: 3, Y: 131}, {X: 3, Y: -131},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 131}, {X: -3, Y: -131}, {X: -3, Y: 131},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(131*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirty-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirty-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2549: cover the positive 132/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirtyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -132}, {X: 3, Y: 132}, {X: 3, Y: -132},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 132}, {X: -3, Y: -132}, {X: -3, Y: 132},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(132*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirty-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirty-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2550: cover the positive 133/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirtyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -133}, {X: 3, Y: 133}, {X: 3, Y: -133},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 133}, {X: -3, Y: -133}, {X: -3, Y: 133},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(133*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirty-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirty-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2551: cover the positive 134/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirtyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -134}, {X: 3, Y: 134}, {X: 3, Y: -134},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 134}, {X: -3, Y: -134}, {X: -3, Y: 134},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(134*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirty-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirty-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2552: cover the positive 135/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirtyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -135}, {X: 3, Y: 135}, {X: 3, Y: -135},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 135}, {X: -3, Y: -135}, {X: -3, Y: 135},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(135*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2553: cover the positive 136/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirtySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -136}, {X: 3, Y: 136}, {X: 3, Y: -136},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 136}, {X: -3, Y: -136}, {X: -3, Y: 136},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(136*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirty-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirty-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2554: cover the positive 137/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirtySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -137}, {X: 3, Y: 137}, {X: 3, Y: -137},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 137}, {X: -3, Y: -137}, {X: -3, Y: 137},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(137*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirty-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirty-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2555: cover the positive 138/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirtyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -138}, {X: 3, Y: 138}, {X: 3, Y: -138},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 138}, {X: -3, Y: -138}, {X: -3, Y: 138},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(138*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirty-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirty-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2556: cover the positive 139/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredThirtyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -139}, {X: 3, Y: 139}, {X: 3, Y: -139},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 139}, {X: -3, Y: -139}, {X: -3, Y: 139},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(139*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-thirty-nine-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-thirty-nine-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2557: cover the positive 140/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterStage2557Positive140ThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -140}, {X: 3, Y: 140}, {X: 3, Y: -140},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 140}, {X: -3, Y: -140}, {X: -3, Y: 140},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(140*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-forty-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-forty-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2558: cover the positive 141/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterStage2558Positive141ThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -141}, {X: 3, Y: 141}, {X: 3, Y: -141},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 141}, {X: -3, Y: -141}, {X: -3, Y: 141},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(141*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-forty-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-forty-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2559: cover the positive 142/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFortyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -142}, {X: 3, Y: 142}, {X: 3, Y: -142},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 142}, {X: -3, Y: -142}, {X: -3, Y: 142},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(142*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-forty-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-forty-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2560: cover the positive 143/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFortyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -143}, {X: 3, Y: 143}, {X: 3, Y: -143},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 143}, {X: -3, Y: -143}, {X: -3, Y: 143},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(143*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-forty-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-forty-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2561: cover the positive 144/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFortyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -144}, {X: 3, Y: 144}, {X: 3, Y: -144},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 144}, {X: -3, Y: -144}, {X: -3, Y: 144},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(144*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-forty-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-forty-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2562: cover the positive 145/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFortyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -145}, {X: 3, Y: 145}, {X: 3, Y: -145},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 145}, {X: -3, Y: -145}, {X: -3, Y: 145},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(145*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-forty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-forty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2563: cover the positive 146/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFortySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -146}, {X: 3, Y: 146}, {X: 3, Y: -146},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 146}, {X: -3, Y: -146}, {X: -3, Y: 146},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(146*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-forty-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-forty-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2564: cover the positive 147/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFortySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -147}, {X: 3, Y: 147}, {X: 3, Y: -147},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 147}, {X: -3, Y: -147}, {X: -3, Y: 147},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(147*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-forty-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-forty-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2565: cover the positive 148/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFortyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -148}, {X: 3, Y: 148}, {X: 3, Y: -148},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 148}, {X: -3, Y: -148}, {X: -3, Y: 148},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(148*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-forty-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-forty-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2566: cover the positive 149/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFortyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -149}, {X: 3, Y: 149}, {X: 3, Y: -149},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 149}, {X: -3, Y: -149}, {X: -3, Y: 149},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(149*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-forty-nine-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-forty-nine-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2567: cover the positive 150/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiftyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -150}, {X: 3, Y: 150}, {X: 3, Y: -150},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 150}, {X: -3, Y: -150}, {X: -3, Y: 150},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(150*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifty-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifty-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2568: cover the positive 151/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiftyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -151}, {X: 3, Y: 151}, {X: 3, Y: -151},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 151}, {X: -3, Y: -151}, {X: -3, Y: 151},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(151*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifty-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifty-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2569: cover the positive 152/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiftyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -152}, {X: 3, Y: 152}, {X: 3, Y: -152},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 152}, {X: -3, Y: -152}, {X: -3, Y: 152},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(152*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifty-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifty-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2570: cover the positive 153/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiftyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -153}, {X: 3, Y: 153}, {X: 3, Y: -153},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 153}, {X: -3, Y: -153}, {X: -3, Y: 153},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(153*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifty-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifty-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2571: cover the positive 154/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiftyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -154}, {X: 3, Y: 154}, {X: 3, Y: -154},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 154}, {X: -3, Y: -154}, {X: -3, Y: 154},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(154*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifty-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifty-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2572: cover the positive 155/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiftyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -155}, {X: 3, Y: 155}, {X: 3, Y: -155},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 155}, {X: -3, Y: -155}, {X: -3, Y: 155},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(155*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2573: cover the positive 156/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiftySixThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -156}, {X: 3, Y: 156}, {X: 3, Y: -156},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 156}, {X: -3, Y: -156}, {X: -3, Y: 156},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(156*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifty-six-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifty-six-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2574: cover the positive 157/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiftySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -157}, {X: 3, Y: 157}, {X: 3, Y: -157},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 157}, {X: -3, Y: -157}, {X: -3, Y: 157},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(157*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifty-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifty-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2575: cover the positive 158/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiftyEightThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -158}, {X: 3, Y: 158}, {X: 3, Y: -158},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 158}, {X: -3, Y: -158}, {X: -3, Y: 158},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(158*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifty-eight-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifty-eight-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2576: cover the positive 159/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredFiftyNineThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -159}, {X: 3, Y: 159}, {X: 3, Y: -159},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 159}, {X: -3, Y: -159}, {X: -3, Y: 159},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(159*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-fifty-nine-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-fifty-nine-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2577: cover the positive 160/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSixtyThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -160}, {X: 3, Y: 160}, {X: 3, Y: -160},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 160}, {X: -3, Y: -160}, {X: -3, Y: 160},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(160*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-sixty-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-sixty-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2578: cover the positive 161/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSixtyOneThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -161}, {X: 3, Y: 161}, {X: 3, Y: -161},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 161}, {X: -3, Y: -161}, {X: -3, Y: 161},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(161*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-sixty-one-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-sixty-one-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2579: cover the positive 162/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSixtyTwoThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -162}, {X: 3, Y: 162}, {X: 3, Y: -162},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 162}, {X: -3, Y: -162}, {X: -3, Y: 162},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(162*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-sixty-two-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-sixty-two-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2580: cover the positive 163/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSixtyThreeThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -163}, {X: 3, Y: 163}, {X: 3, Y: -163},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 163}, {X: -3, Y: -163}, {X: -3, Y: 163},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(163*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-sixty-three-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-sixty-three-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2581: cover the positive 164/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSixtyFourThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -164}, {X: 3, Y: 164}, {X: 3, Y: -164},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 164}, {X: -3, Y: -164}, {X: -3, Y: 164},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(164*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-sixty-four-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-sixty-four-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2582: cover the positive 165/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSixtyFiveThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -165}, {X: 3, Y: 165}, {X: 3, Y: -165},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 165}, {X: -3, Y: -165}, {X: -3, Y: 165},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(165*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-sixty-five-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-sixty-five-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

// Stage 2584: cover the positive 167/3 diagonal at exact subnormal coordinates,
// including signed-zero variants and all vertex permutations.
func TestRasterTopLeftPositiveOneHundredSixtySevenThirdsDiagonalSharedEdgeOwnsExactSubnormalSamples(t *testing.T) {
	permutations := [][3]int{
		{0, 1, 2}, {1, 2, 0}, {2, 0, 1},
		{0, 2, 1}, {2, 1, 0}, {1, 0, 2},
	}
	first := [3]PaintPoint{
		{X: -3, Y: -167}, {X: 3, Y: 167}, {X: 3, Y: -167},
	}
	second := [3]PaintPoint{
		{X: 3, Y: 167}, {X: -3, Y: -167}, {X: -3, Y: 167},
	}
	tiny := math.SmallestNonzeroFloat64
	samples := make([]PaintPoint, 0, 10)
	for step := -3; step <= 3; step++ {
		if step == 0 {
			for mask := 0; mask < 4; mask++ {
				x, y := 0.0, 0.0
				if mask&1 != 0 {
					x = math.Copysign(0, -1)
				}
				if mask&2 != 0 {
					y = math.Copysign(0, -1)
				}
				samples = append(samples, PaintPoint{X: x, Y: y})
			}
			continue
		}
		samples = append(samples, PaintPoint{
			X: float64(3*step) * tiny,
			Y: float64(167*step) * tiny,
		})
	}
	for sampleIndex, sample := range samples {
		t.Run(fmt.Sprintf("positive-one-hundred-sixty-seven-thirds-exact-subnormal-sample-%02d", sampleIndex), func(t *testing.T) {
			for firstPermutation, firstOrder := range permutations {
				for secondPermutation, secondOrder := range permutations {
					triangles := [2][3]PaintPoint{first, second}
					orders := [2][3]int{firstOrder, secondOrder}
					owners := 0
					for triangleIndex := 0; triangleIndex < len(triangles); triangleIndex++ {
						triangle := triangles[triangleIndex]
						order := orders[triangleIndex]
						a, b, c := triangle[order[0]], triangle[order[1]], triangle[order[2]]
						orientation := rasterTriangleEdge(a, b, c.X, c.Y)
						if orientation == 0 || math.IsNaN(orientation) {
							t.Fatalf("degenerate positive-one-hundred-sixty-seven-thirds fixture: %+v", triangle)
						}
						if orientation < 0 {
							b, c = c, b
						}
						if rasterTriangleContainsTopLeft(a, b, c, sample.X, sample.Y) {
							owners++
						}
					}
					if owners != 1 {
						t.Errorf("vertex permutations %d/%d, exact shared-edge sample %+v: owners=%d, want exactly one",
							firstPermutation, secondPermutation, sample, owners)
					}
				}
			}
		})
	}
}

type mutatingShapedTextRasterizer struct{}

func (mutatingShapedTextRasterizer) RasterizeText(string, TextStyle) (*image.Alpha, error) {
	return nil, nil
}

func (mutatingShapedTextRasterizer) RasterizeShapedText(_ string, _ TextStyle, shaped ShapedText) (*image.Alpha, error) {
	if len(shaped.Clusters) != 0 {
		cluster := &shaped.Clusters[0]
		cluster.GlyphID = 99
		cluster.VariationCoordinates["wght"] = 900
		cluster.LigatureComponents[0] = "mutated"
	}
	return nil, nil
}

func TestRasterizeDisplayListWithTextIsolatesShapedClustersFromRasterizerMutation(t *testing.T) {
	coordinates := map[string]float64{"wght": 650}
	components := []string{"f", "i"}
	list := &DisplayList{
		Viewport: Rect{Width: 4, Height: 4},
		Items: []PaintCommand{{
			Kind: PaintText, Rect: Rect{Width: 4, Height: 4}, Baseline: 3,
			Text: "fi", Color: "black",
			ShapedClusters: []ShapedCluster{{
				Text: "fi", Advance: 4, GlyphID: 17, HasGlyph: true,
				VariationCoordinates: coordinates,
				LigatureComponents:   components,
			}},
		}},
	}
	if _, err := RasterizeDisplayListWithText(list, mutatingShapedTextRasterizer{}); err != nil {
		t.Fatal(err)
	}
	got := list.Items[0].ShapedClusters[0]
	if got.GlyphID != 17 || got.VariationCoordinates["wght"] != 650 || got.LigatureComponents[0] != "f" {
		t.Fatalf("rasterizer mutation escaped into display list: %+v", got)
	}
	if coordinates["wght"] != 650 || components[0] != "f" {
		t.Fatalf("rasterizer mutation escaped into source metadata: coordinates=%v components=%v", coordinates, components)
	}
}
