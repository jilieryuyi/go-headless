					20: {{AnchorFormat: 1, X: 50}},
				},
			},
		},
	}
	if err := applyGPOSMarkToMarkAttachments(shaped, lookups, 1, nil); err != nil {
		t.Fatalf("apply MarkToMark subtables in one Lookup: %v", err)
	}
	if got := shaped.Clusters[1].XOffset; got != 4 {
		t.Fatalf("MarkToMark child offset = %g, want 4 from the first matching subtable", got)
	}
}

func TestGPOSMarkToMarkPhaseRollsBackEarlierSubtableOnFailure(t *testing.T) {
	shaped := &ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, HasGlyph: true, Advance: 10, XOffset: 2, YOffset: 3},
		{GlyphID: 2, HasGlyph: true, Advance: 1, XOffset: 4, YOffset: 5},
		{GlyphID: 3, HasGlyph: true, Advance: 8, XOffset: 6, YOffset: 7},
		{GlyphID: 4, HasGlyph: true, Advance: 1, XOffset: 8, YOffset: 9},
	}}
	before := append([]ShapedCluster(nil), shaped.Clusters...)
	lookups := []gposPairLookup{
		{
			lookupListIndex: 51,
			featureSelected: true,
			markMark: &gposMarkMarkLookup{
				marks: map[uint16]gposMarkBaseRecord{
					2: {Class: 0, Anchor: gposMarkBaseAnchor{AnchorFormat: 1, X: 1, Y: 2}},
				},
				mark2: map[uint16][]*gposMarkBaseAnchor{
					1: {{AnchorFormat: 1, X: 5, Y: 6}},
				},
			},
		},
		{
			lookupListIndex: 51,
			featureSelected: true,
			markMark: &gposMarkMarkLookup{
				marks: map[uint16]gposMarkBaseRecord{
					4: {Class: 0, Anchor: gposMarkBaseAnchor{AnchorFormat: 1, X: 1, Y: 2}},
				},
				mark2: map[uint16][]*gposMarkBaseAnchor{
					// Anchor format 2 requires outline-point resolution; the nil outline
					// context makes this a runtime failure after the earlier subtable succeeds.
					3: {{AnchorFormat: 2, X: 5, Y: 6}},
				},
			},
		},
	}
	if err := applyGPOSMarkToMarkAttachments(shaped, lookups, 1, nil); err == nil {
		t.Fatal("MarkToMark phase unexpectedly accepted a non-finite later subtable anchor")
	}
	if !reflect.DeepEqual(shaped.Clusters, before) {
		t.Fatalf("failed MarkToMark phase retained an earlier subtable result: got %#v, want %#v", shaped.Clusters, before)
	}
}
func TestGPOSMarkToMarkRunsAfterBaseAttachment(t *testing.T) {
	shaped := &ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 10, HasGlyph: true, Advance: 5},
		{GlyphID: 20, HasGlyph: true},
		{GlyphID: 30, HasGlyph: true},
	}}
	// The selected Feature order deliberately lists mkmk before mark. The
	// child must still inherit the parent's completed MarkToBase displacement.
	lookups := []gposPairLookup{
		{
			lookupListIndex: 1,
			featureSelected: true,
			markMark: &gposMarkMarkLookup{
				marks: map[uint16]gposMarkBaseRecord{
					30: {Class: 0, Anchor: gposMarkBaseAnchor{AnchorFormat: 1, X: 1, Y: 2}},
				},
				mark2: map[uint16][]*gposMarkBaseAnchor{