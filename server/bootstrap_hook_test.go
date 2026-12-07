package calc

import "testing"

// TestEmptyRoomDocOwnsItsFacts: an item with no file (or a zero-byte
// file) opens as an empty doc. That doc is the only source of its names,
// filter views and links, so it must carry the seeded markers: after its
// first save writes a name, a filter view and a link, deleting them in
// the app removes them from the file on the next save.
func TestEmptyRoomDocOwnsItsFacts(t *testing.T) {
	handle, err := NewRuntime().NewDoc("empty-room")
	if err != nil {
		t.Fatalf("NewDoc: %v", err)
	}
	t.Cleanup(func() { _ = handle.Close() })
	sh := handle.(*sheetsDocHandle)
	if err := seedRoomDoc(t.Context(), sh.doc, nil); err != nil {
		t.Fatalf("seedRoomDoc: %v", err)
	}
	snap, err := sh.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if !snap.DefinedNamesSeeded || !snap.SheetFactsSeeded {
		t.Fatalf("empty doc markers: definedNamesSeeded=%v sheetFactsSeeded=%v, want both true",
			snap.DefinedNamesSeeded, snap.SheetFactsSeeded)
	}

	snap.Sheets = []SheetMeta{{
		ID: "sheet1", Name: "Sheet1", RowCount: 3, ColCount: 2,
		FilterView: &FilterView{Mode: "header", Range: FilterRange{StartRow: 1, EndRow: 3, StartCol: 1, EndCol: 2}},
	}}
	snap.Cells = []CellEntry{{
		SheetID: "sheet1", Row: 1, Col: 1, Kind: "string", RawString: "site", Display: "site",
		Link: "https://example.com",
	}}
	snap.NamedRanges = []NamedRangeDTO{{Name: "Rate", Expression: "=0.1"}}
	first := saveSnapshot(t, nil, snap)
	firstWB := openWorkbook(t, first)
	if len(firstWB.DefinedNames) == 0 || firstWB.Sheets[0].AutoFilter == nil || len(firstWB.Sheets[0].Hyperlinks) == 0 {
		t.Fatalf("first save is missing the name, filter or link: %+v", firstWB.DefinedNames)
	}

	snap.Sheets[0].FilterView = nil
	snap.Cells[0].Link = ""
	snap.NamedRanges = nil
	wb := openWorkbook(t, saveSnapshot(t, first, snap))
	for _, n := range wb.DefinedNames {
		if n.Name == "Rate" {
			t.Error("deleted name Rate survived the save")
		}
	}
	if wb.Sheets[0].AutoFilter != nil {
		t.Errorf("removed filter view survived: %+v", wb.Sheets[0].AutoFilter)
	}
	if len(wb.Sheets[0].Hyperlinks) != 0 {
		t.Errorf("removed link survived: %+v", wb.Sheets[0].Hyperlinks)
	}
}
