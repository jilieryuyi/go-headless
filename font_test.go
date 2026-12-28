		{
			lookupListIndex: 0,
			contextual: []gposContextRule{{
				Input: [][]uint16{{5}, {6}, {7}},
				Records: []gposLookupRecord{
					{SequenceIndex: 0, LookupListIndex: 1},
					{SequenceIndex: 1, LookupListIndex: 1},
				},
			}},
		},
		{
			lookupListIndex: 1,
			format1: map[uint32]gposPairAdjustment{
				uint32(5)<<16 | uint32(6): {Devices: [8]*gposDeviceTable{nil, nil, device}},
				uint32(6)<<16 | uint32(7): {Devices: [8]*gposDeviceTable{nil, nil, device}},
			},
		},
	}
	if err := applyGPOSContextualLookup(clusters, lookups, 0, 1, context); err != nil {
		t.Fatalf("execute sibling PairPos references: %v", err)
	}
	if got := []float64{clusters[0].Advance, clusters[1].Advance, clusters[2].Advance}; !reflect.DeepEqual(got, []float64{14, 13, 8}) {
		t.Fatalf("sibling PairPos VariationIndex advances = %v, want [14 13 8]", got)
	}
	if !reflect.DeepEqual(callerCache, beforeCache) {
		t.Fatalf("sibling child lookups mutated caller VariationIndex cache: got %+v, want %+v", callerCache, beforeCache)
	}
}

func TestSelectedGPOSCursiveLookupRollsBackEarlierSubtableOnFailure(t *testing.T) {
	shaped := &ShapedText{Clusters: []ShapedCluster{
		{GlyphID: 1, HasGlyph: true, Advance: 10, XOffset: 1, YOffset: 2},
		{GlyphID: 2, HasGlyph: true, Advance: 5, XOffset: 3, YOffset: 4},
		{GlyphID: 3, HasGlyph: true, Advance: 8, XOffset: 5, YOffset: 6},
		{GlyphID: 4, HasGlyph: true, Advance: 2, XOffset: 7, YOffset: 8},
	}}
	before := append([]ShapedCluster(nil), shaped.Clusters...)
	lookups := []gposPairLookup{
		{
			lookupListIndex: 61,
			featureSelected: true,
			cursive: &gposCursiveLookup{records: map[uint16]gposCursiveRecord{
				1: {Exit: &gposMarkBaseAnchor{AnchorFormat: 1, X: 2, Y: 3}},
				2: {Entry: &gposMarkBaseAnchor{AnchorFormat: 1, X: 1, Y: 1}},
			}},
		},
		{