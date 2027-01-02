package css

// FontFaceSource describes one source candidate in an @font-face src list.
// URL is populated for url() sources; Local is populated for local() sources.
// The parser preserves source order so a later loader can try candidates in order.
type FontFaceSource struct {
	URL    string
	Local  string
	Format string
	Tech   []string
}

// FontFace contains the supported descriptors from one @font-face rule.
// Unsupported descriptors are ignored; source order and original family
// spelling are retained for subsequent font matching and resource discovery.
type FontFace struct {
	Family       string
	Sources      []FontFaceSource
	Style        string
	Weight       string
	Stretch      string
	Display      string
	UnicodeRange string
	Media        string
	Supports     []string
}
