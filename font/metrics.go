package font

// Metrics contains unscaled horizontal font-wide metrics in design units.
type Metrics struct {
	UnitsPerEm               uint16
	Ascent, Descent, LineGap int16
	GlyphCount               uint16
}

// VerticalMetrics contains unscaled vertical font-wide metrics in design units.
type VerticalMetrics struct {
	Ascent, Descent, LineGap int16
	GlyphCount               uint16
}
