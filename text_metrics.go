package goheadless

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// ShapedCluster is one indivisible shaped-text cluster. TextShaper
// implementations must not split a grapheme/shaping cluster across entries.
// Advance is the horizontal advance in CSS pixels. BreakAfter marks a legal
// soft-wrap opportunity after this cluster.
type ShapedCluster struct {
	Text       string
	Advance    float64
	BreakAfter bool
	// GlyphID and HasGlyph preserve the resolved font glyph selected by the
	// shaping backend. Renderers must use this identity instead of resolving
	// the source Unicode text again; multiple Unicode sequences may map to a
	// different glyph while retaining the same source cluster.
	GlyphID  uint16
	HasGlyph bool
	// Font identifies the SFNT face that produced this glyph. It is nil for
	// shapers that do not expose font identity; SFNT fallback runs set it so
	// shaped glyphs are rasterized with the same face used for shaping.
	Font *FontContainer
	// VariationCoordinates records the user-space variation instance used to
	// shape this glyph. SFNT fallback runs set it per face so rasterization
	// applies the same variable-font instance even when fallback faces expose
	// different axis ranges.
	VariationCoordinates map[string]float64
	// LigatureComponents preserves source-cluster text for each GSUB ligature component.
	LigatureComponents []string
	// LigatureSpanContinuation marks a cluster retained inside the source span
	// of a non-contiguous GSUB ligature. It allows ligature-aware GPOS mark
	// attachment to cross only those no-glyph/source-continuation clusters.
	LigatureSpanContinuation bool
	// XOffset and YOffset are signed positioning adjustments in CSS pixels.
	// YAdvance is a signed vertical advance adjustment; Advance remains the
	// non-negative horizontal advance consumed by the current line layout.
	XOffset  float64
	YOffset  float64
	YAdvance float64
}

// ShapedText is the output contract for a font shaping backend. Ascent,
// Descent, and LineGap are non-negative CSS-pixel font metrics for the run.
type ShapedText struct {
	Clusters []ShapedCluster
	Ascent   float64
	Descent  float64
	LineGap  float64
}

// TextShaper converts text and computed style into shaped clusters and real
// font metrics. Implementations own font selection/fallback, shaping,
// cluster boundaries, advances, and language-sensitive break opportunities.
// Implementations must also return valid font metrics for empty text, which the
// line builder uses to size empty lines created by explicit hard breaks.
// This package intentionally supplies no rune-width approximation.
type TextShaper interface {
	ShapeText(text string, style TextStyle) (ShapedText, error)
}

// ValidateShapedText checks the invariants required by downstream line layout.
// It ensures clusters reproduce the input text exactly and all measurements
// are finite and non-negative.
func validateFontMetrics(shaped ShapedText) error {
	if math.IsNaN(shaped.Ascent) || math.IsInf(shaped.Ascent, 0) || shaped.Ascent < 0 {
		return errors.New("goheadless: shaped text ascent must be finite and non-negative")
	}
	if math.IsNaN(shaped.Descent) || math.IsInf(shaped.Descent, 0) || shaped.Descent < 0 {
		return errors.New("goheadless: shaped text descent must be finite and non-negative")
	}
	if math.IsNaN(shaped.LineGap) || math.IsInf(shaped.LineGap, 0) || shaped.LineGap < 0 {
		return errors.New("goheadless: shaped text line gap must be finite and non-negative")
	}
	return nil
}

// ValidateShapedText checks the invariants required by downstream line layout.
// It ensures clusters reproduce the input text exactly and all measurements
// are finite and non-negative.
func ValidateShapedText(input string, shaped ShapedText) error {
	if err := validateFontMetrics(shaped); err != nil {
		return err
	}
	var text strings.Builder
	for i, cluster := range shaped.Clusters {
		if cluster.Text == "" {
			return fmt.Errorf("goheadless: shaped cluster %d has empty text", i)
		}
		if math.IsNaN(cluster.Advance) || math.IsInf(cluster.Advance, 0) || cluster.Advance < 0 {
			return fmt.Errorf("goheadless: shaped cluster %d advance must be finite and non-negative", i)
		}
		for name, value := range map[string]float64{
			"x offset": cluster.XOffset, "y offset": cluster.YOffset, "y advance": cluster.YAdvance,
		} {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return fmt.Errorf("goheadless: shaped cluster %d %s must be finite", i, name)
			}
		}
		text.WriteString(cluster.Text)
	}
	if text.String() != input {
		return errors.New("goheadless: shaped clusters do not reproduce input text")
	}
	return nil
}

// ResolveTextLineHeight resolves the supported computed line-height subset.
// "normal" uses the shaper's ascent + descent + line gap; a unitless number is
// multiplied by the computed font size; a px length is used directly.
// Unsupported units are rejected rather than guessed.
func ResolveTextLineHeight(style TextStyle, shaped ShapedText) (float64, error) {
	if err := validateFontMetrics(shaped); err != nil {
		return 0, err
	}
	lineHeight := strings.ToLower(trimCSSWhitespace(style.LineHeight))
	if lineHeight == "" || lineHeight == "normal" {
		height := shaped.Ascent + shaped.Descent + shaped.LineGap
		if math.IsNaN(height) || math.IsInf(height, 0) {
			return 0, errors.New("goheadless: normal line-height is not finite")
		}
		return height, nil
	}
	if number, ok := parseLayoutCSSNumber(lineHeight); ok {
		fontSize, valid := layoutLengthValue(style.FontSize)
		if !valid || fontSize <= 0 {
			return 0, fmt.Errorf("goheadless: unitless line-height requires a positive px font-size, got %q", style.FontSize)
		}
		height := number * fontSize
		if number < 0 || math.IsNaN(height) || math.IsInf(height, 0) {
			return 0, errors.New("goheadless: unitless line-height must resolve to a finite non-negative value")
		}
		return height, nil
	}
	if length, ok := layoutLengthValue(lineHeight); ok {
		return length, nil
	}
	return 0, fmt.Errorf("goheadless: unsupported computed line-height %q", style.LineHeight)
}
