	head := make([]byte, 54)
	put16(head, 18, 1000)
	hhea := make([]byte, 36)
	put16(hhea, 34, 8)
	maxp := make([]byte, 6)
	put16(maxp, 4, 8)
	hmtx := make([]byte, 32)
	for i := 0; i < 8; i++ {
		put16(hmtx, i*4, 500)
	}
	fontData := make([]byte, 0, len(gpos)+len(head)+len(hhea)+len(maxp)+len(hmtx))
	tables := make(map[string]FontTable)
	appendTable := func(tag string, data []byte) {
		offset := uint32(len(fontData))
		fontData = append(fontData, data...)
		tables[tag] = FontTable{Offset: offset, Length: uint32(len(data))}
	}
	appendTable("GPOS", gpos)
	appendTable("head", head)
	appendTable("hhea", hhea)
	appendTable("maxp", maxp)
	appendTable("hmtx", hmtx)
	font := &FontContainer{data: fontData, tables: tables}
	for _, tc := range []struct {
		name, script, language string
		wantAdvance float64
	}{
