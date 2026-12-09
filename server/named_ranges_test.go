package calc

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/nathanstitt/omnidoc/pkg/xlsx"
	ycrdt "github.com/skyterra/y-crdt"
)

// workbookWithDefinedNames builds an xlsx with two sheets (Data, Calc)
// and the given defined names.
func workbookWithDefinedNames(t *testing.T, names []xlsx.DefinedName) []byte {
	t.Helper()
	f, err := xlsx.Edit(t.Context(), blankXLSX)
	if err != nil {
		t.Fatalf("Edit: %v", err)
	}
	first := f.SheetNames()[0]
	sh, err := f.Sheet(first)
	if err != nil {
		t.Fatalf("Sheet: %v", err)
	}
	if err := sh.SetName("Data"); err != nil {
		t.Fatalf("SetName: %v", err)
	}
	if _, err := f.AddSheet("Calc"); err != nil {
		t.Fatalf("AddSheet: %v", err)
	}
	if err := f.SetDefinedNames(names); err != nil {
		t.Fatalf("SetDefinedNames: %v", err)
	}
	return saveNewWorkbook(t, f)
}

func definedNamesByName(t *testing.T, data []byte) map[string]xlsx.DefinedName {
	t.Helper()
	out := map[string]xlsx.DefinedName{}
	for _, n := range openWorkbook(t, data).DefinedNames {
		out[n.Name] = n
	}
	return out
}

func intPtr(n int) *int { return &n }

// TestNamedRangesRoundTrip: named ranges made in the app are written to
// the xlsx defined names on save, and a re-seed from that file brings
// them back into the doc with the same name, expression and scope.
func TestNamedRangesRoundTrip(t *testing.T) {
	ranges := []NamedRangeDTO{
		{Name: "Label", Expression: "Quarterly"},
		{Name: "Revenue", Expression: "=Data!$A$1:$A$10", Scope: "sheet2"},
		{Name: "TaxRate", Expression: "=0.085"},
	}
	snap := YDocSnapshot{
		Sheets: []SheetMeta{
			{ID: "sheet1", Name: "Data", Position: 0},
			{ID: "sheet2", Name: "Calc", Position: 1},
		},
		NamedRanges:        ranges,
		DefinedNamesSeeded: true,
	}
	saved := saveSnapshot(t, nil, snap)

	names := definedNamesByName(t, saved)
	want := map[string]xlsx.DefinedName{
		"Label":   {Name: "Label", RefersTo: `"Quarterly"`},
		"Revenue": {Name: "Revenue", RefersTo: "Data!$A$1:$A$10", LocalSheet: intPtr(1)},
		"TaxRate": {Name: "TaxRate", RefersTo: "0.085"},
	}
	if diff := cmp.Diff(want, names); diff != "" {
		t.Fatalf("defined names (-want +got):\n%s", diff)
	}

	_, handle, reseeded := importAndSnapshot(t, saved)
	if !reseeded.DefinedNamesSeeded {
		t.Fatal("bootstrap did not mark the doc definedNamesSeeded")
	}
	// The client reads an entry without a scope key as malformed, so a
	// global name must carry an explicit null scope.
	namedRanges, _ := handle.doc.GetMap(namedRangesMapName).(*ycrdt.YMap)
	taxRate, _ := namedRanges.Get("taxrate").(*ycrdt.YMap)
	if taxRate == nil {
		t.Fatal("namedRanges has no taxrate entry")
	}
	if scope, ok := taxRate.ToJson().(ycrdt.Object)["scope"]; !ok || scope != nil {
		t.Fatalf("taxrate scope = %v (present %v), want explicit null", scope, ok)
	}
	wantRanges := []NamedRangeDTO{
		{Name: "Label", Expression: "Quarterly"},
		{Name: "Revenue", Expression: "=Data!$A$1:$A$10", Scope: "sheet2"},
		{Name: "TaxRate", Expression: "=0.085"},
	}
	if diff := cmp.Diff(wantRanges, reseeded.NamedRanges); diff != "" {
		t.Fatalf("re-seeded named ranges (-want +got):\n%s", diff)
	}

	// A second save of the re-seeded doc changes nothing.
	again := saveSnapshot(t, saved, reseeded)
	if diff := cmp.Diff(want, definedNamesByName(t, again)); diff != "" {
		t.Fatalf("defined names after second save (-want +got):\n%s", diff)
	}
}

// TestNamedRangesSeededDocOwnsNames: a doc seeded from the file is
// authoritative for the names it models, so a name deleted in the app
// is removed from the file. Names calc does not model (built-in _xlnm.
// names, hidden names, names calc cannot parse) stay as they were.
func TestNamedRangesSeededDocOwnsNames(t *testing.T) {
	original := workbookWithDefinedNames(t, []xlsx.DefinedName{
		{Name: "Keep", RefersTo: "Data!$B$2"},
		{Name: "Gone", RefersTo: "Data!$C$3"},
		{Name: "_xlnm.Print_Area", RefersTo: "Data!$A$1:$D$9", LocalSheet: intPtr(0)},
		{Name: "Secret", RefersTo: "Data!$D$4", Hidden: true},
		{Name: "External", RefersTo: "[1]Other!$A$1"},
	})
	_, _, snap := importAndSnapshot(t, original)

	gotNames := make([]string, 0, len(snap.NamedRanges))
	for _, r := range snap.NamedRanges {
		gotNames = append(gotNames, r.Name)
	}
	if !slices.Equal(gotNames, []string{"Gone", "Keep"}) {
		t.Fatalf("seeded names = %v, want [Gone Keep]", gotNames)
	}

	snap.NamedRanges = slices.DeleteFunc(snap.NamedRanges, func(r NamedRangeDTO) bool { return r.Name == "Gone" })
	names := definedNamesByName(t, saveSnapshot(t, original, snap))
	if _, ok := names["Gone"]; ok {
		t.Fatal("deleted name Gone is still in the file")
	}
	for _, keep := range []string{"Keep", "_xlnm.Print_Area", "Secret", "External"} {
		if _, ok := names[keep]; !ok {
			t.Fatalf("name %s was dropped; names = %v", keep, names)
		}
	}
}

// TestNamedRangesUnseededDocKeepsFileNames: a doc bootstrapped before
// calc read defined names has none of the file's names. Its save adds
// the names made in the app and keeps the file's own.
func TestNamedRangesUnseededDocKeepsFileNames(t *testing.T) {
	original := workbookWithDefinedNames(t, []xlsx.DefinedName{
		{Name: "FromFile", RefersTo: "Data!$B$2"},
	})
	_, _, snap := importAndSnapshot(t, original)
	snap.DefinedNamesSeeded = false
	snap.NamedRanges = []NamedRangeDTO{{Name: "FromApp", Expression: "=Calc!$A$1"}}

	names := definedNamesByName(t, saveSnapshot(t, original, snap))
	for _, keep := range []string{"FromFile", "FromApp"} {
		if _, ok := names[keep]; !ok {
			t.Fatalf("name %s missing; names = %v", keep, names)
		}
	}
}

// TestNamedRangesSameNameInTwoScopes: a workbook name and a sheet-local
// name with the same text are two names. The bootstrap seeds both under
// distinct keys, and a save keeps both.
func TestNamedRangesSameNameInTwoScopes(t *testing.T) {
	original := workbookWithDefinedNames(t, []xlsx.DefinedName{
		{Name: "Rate", RefersTo: "0.1"},
		{Name: "RATE", RefersTo: "0.2", LocalSheet: intPtr(1)},
	})
	_, handle, snap := importAndSnapshot(t, original)

	wantRanges := []NamedRangeDTO{
		{Name: "Rate", Expression: "=0.1"},
		{Name: "RATE", Expression: "=0.2", Scope: "sheet2"},
	}
	if diff := cmp.Diff(wantRanges, snap.NamedRanges); diff != "" {
		t.Fatalf("seeded named ranges (-want +got):\n%s", diff)
	}
	namedRanges, _ := handle.doc.GetMap(namedRangesMapName).(*ycrdt.YMap)
	for _, key := range []string{"rate", "sheet2!rate"} {
		if _, ok := namedRanges.Get(key).(*ycrdt.YMap); !ok {
			t.Fatalf("namedRanges has no %q entry", key)
		}
	}

	saved := saveSnapshot(t, original, snap)
	var got []xlsx.DefinedName
	for _, n := range openWorkbook(t, saved).DefinedNames {
		if n.Name == "Rate" || n.Name == "RATE" {
			got = append(got, n)
		}
	}
	want := []xlsx.DefinedName{
		{Name: "Rate", RefersTo: "0.1"},
		{Name: "RATE", RefersTo: "0.2", LocalSheet: intPtr(1)},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("saved names (-want +got):\n%s", diff)
	}
}

// TestNamedRangesKeyedByNameOnlyStillSave: a doc written before names
// were keyed by scope holds a sheet-local name under its bare name. Its
// save still writes the name with its scope.
func TestNamedRangesKeyedByNameOnlyStillSave(t *testing.T) {
	handle, _ := bootstrapAndSnapshot(t, WorkbookModel{Sheets: []WorksheetModel{
		{Name: "Data", RowCount: 1, ColCount: 1},
		{Name: "Calc", RowCount: 1, ColCount: 1},
	}})
	namedRanges, _ := handle.doc.GetMap(namedRangesMapName).(*ycrdt.YMap)
	handle.doc.Transact(func(_ *ycrdt.Transaction) {
		namedRanges.Set("local", buildNamedRangeYMap(NamedRangeDTO{Name: "Local", Expression: "=Data!$A$1", Scope: "sheet2"}))
	}, nil)
	snap, err := handle.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	names := definedNamesByName(t, saveSnapshot(t, nil, snap))
	if got := names["Local"].LocalSheet; got == nil || *got != 1 {
		t.Fatalf("Local localSheetId = %v, want 1", got)
	}
}

// TestNamedRangeStrayLocalSheetKept: a defined name whose localSheetId
// points past the workbook's sheets is not shown in the app, and a save
// keeps it as it is.
func TestNamedRangeStrayLocalSheetKept(t *testing.T) {
	original := workbookWithDefinedNames(t, []xlsx.DefinedName{
		{Name: "Stray", RefersTo: "Data!$A$1", LocalSheet: intPtr(7)},
	})
	_, _, snap := importAndSnapshot(t, original)
	if len(snap.NamedRanges) != 0 {
		t.Fatalf("seeded %v, want no named ranges", snap.NamedRanges)
	}
	names := definedNamesByName(t, saveSnapshot(t, original, snap))
	stray, ok := names["Stray"]
	if !ok {
		t.Fatalf("Stray was dropped; names = %v", names)
	}
	if stray.LocalSheet == nil || *stray.LocalSheet != 7 {
		t.Fatalf("Stray localSheetId = %v, want 7", stray.LocalSheet)
	}
}

// TestNamedRangeFileOnlyTwinNotDuplicated: a name the app does not show
// can share its name, definition and kind of scope with a name the doc
// holds. The save keeps each exactly once.
func TestNamedRangeFileOnlyTwinNotDuplicated(t *testing.T) {
	original := workbookWithDefinedNames(t, []xlsx.DefinedName{
		{Name: "Twin", RefersTo: "Data!$A$1", LocalSheet: intPtr(7)},
		{Name: "Twin", RefersTo: "Data!$A$1", LocalSheet: intPtr(1)},
	})
	_, _, snap := importAndSnapshot(t, original)
	if len(snap.NamedRanges) != 1 || snap.NamedRanges[0].Scope != "sheet2" {
		t.Fatalf("seeded %v, want only the sheet2 Twin", snap.NamedRanges)
	}

	var scopes []int
	for _, n := range openWorkbook(t, saveSnapshot(t, original, snap)).DefinedNames {
		if n.Name == "Twin" && n.LocalSheet != nil {
			scopes = append(scopes, *n.LocalSheet)
		}
	}
	slices.Sort(scopes)
	if !slices.Equal(scopes, []int{1, 7}) {
		t.Fatalf("Twin localSheetIds = %v, want [1 7]", scopes)
	}
}

// TestNamedRangeFileOnlyFollowsSheetEdits: a sheet-local name the app
// does not show (here, a hidden one) follows its sheet through a rename
// and a reorder, and goes with the sheet when the sheet is deleted.
func TestNamedRangeFileOnlyFollowsSheetEdits(t *testing.T) {
	original := workbookWithDefinedNames(t, []xlsx.DefinedName{
		{Name: "OnCalc", RefersTo: "Calc!$A$1", LocalSheet: intPtr(1), Hidden: true},
		{Name: "OnData", RefersTo: "Data!$A$1", LocalSheet: intPtr(0), Hidden: true},
	})
	_, _, snap := importAndSnapshot(t, original)

	moved := snap
	moved.Sheets = []SheetMeta{
		{ID: "sheet2", Name: "Totals", Position: 0},
		{ID: "sheet1", Name: "Data", Position: 1},
	}
	names := definedNamesByName(t, saveSnapshot(t, original, moved))
	if got := names["OnCalc"].LocalSheet; got == nil || *got != 0 {
		t.Fatalf("OnCalc localSheetId = %v, want 0", got)
	}
	if got := names["OnData"].LocalSheet; got == nil || *got != 1 {
		t.Fatalf("OnData localSheetId = %v, want 1", got)
	}

	deleted := snap
	deleted.Sheets = []SheetMeta{{ID: "sheet1", Name: "Data", Position: 0}}
	names = definedNamesByName(t, saveSnapshot(t, original, deleted))
	if _, ok := names["OnCalc"]; ok {
		t.Fatal("OnCalc stayed after its sheet was deleted")
	}
	if got := names["OnData"].LocalSheet; got == nil || *got != 0 {
		t.Fatalf("OnData localSheetId = %v, want 0", got)
	}
}

// TestNamedRangeScopeFollowsSheetOrder: a sheet-local name's
// localSheetId is the scope sheet's index in the saved workbook, after
// the doc's sheet order is applied.
func TestNamedRangeScopeFollowsSheetOrder(t *testing.T) {
	snap := YDocSnapshot{
		Sheets: []SheetMeta{
			{ID: "sheet2", Name: "Calc", Position: 0},
			{ID: "sheet1", Name: "Data", Position: 1},
		},
		NamedRanges:        []NamedRangeDTO{{Name: "Local", Expression: "=Data!$A$1", Scope: "sheet1"}},
		DefinedNamesSeeded: true,
	}
	names := definedNamesByName(t, saveSnapshot(t, nil, snap))
	got := names["Local"].LocalSheet
	if got == nil || *got != 1 {
		t.Fatalf("Local localSheetId = %v, want 1", got)
	}
}

// TestNamedRangeReplacesFileOnlyTwin: a name made in the app with the
// same text and scope as a name the app does not show (hidden here)
// replaces it on save, so the file never holds the name twice.
func TestNamedRangeReplacesFileOnlyTwin(t *testing.T) {
	original := workbookWithDefinedNames(t, []xlsx.DefinedName{
		{Name: "Secret", RefersTo: "Data!$D$4", Hidden: true},
	})
	_, _, snap := importAndSnapshot(t, original)
	snap.NamedRanges = append(snap.NamedRanges, NamedRangeDTO{Name: "SECRET", Expression: "=Calc!$A$1"})

	var got []xlsx.DefinedName
	for _, n := range openWorkbook(t, saveSnapshot(t, original, snap)).DefinedNames {
		if strings.EqualFold(n.Name, "secret") {
			got = append(got, n)
		}
	}
	want := []xlsx.DefinedName{{Name: "SECRET", RefersTo: "Calc!$A$1"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("saved names (-want +got):\n%s", diff)
	}
}

// TestNamedRangeFileStringLiteralStaysText: an xlsx string-literal name
// stays text in the app and in the saved file, also when its text looks
// like a number, percent, boolean, error, quote prefix or formula.
func TestNamedRangeFileStringLiteralStaysText(t *testing.T) {
	cases := map[string]string{
		"Num":     `"100"`,
		"Pct":     `"8.5%"`,
		"Bool":    `"TRUE"`,
		"Err":     `"#N/A"`,
		"Quoted":  `"'abc"`,
		"Formula": `"=foo"`,
		"Padded":  `" x "`,
		"Label":   `"Quarterly"`,
		"Inner":   `"say ""hi"""`,
	}
	var names []xlsx.DefinedName
	for name, refersTo := range cases {
		names = append(names, xlsx.DefinedName{Name: name, RefersTo: refersTo})
	}
	original := workbookWithDefinedNames(t, names)
	_, _, snap := importAndSnapshot(t, original)

	// Text the engine would read as another type keeps its string
	// literal as a formula; plain text stays a plain constant.
	wantExpr := map[string]string{
		"Num":     `="100"`,
		"Pct":     `="8.5%"`,
		"Bool":    `="TRUE"`,
		"Err":     `="#N/A"`,
		"Quoted":  `="'abc"`,
		"Formula": `="=foo"`,
		"Padded":  `=" x "`,
		"Label":   "Quarterly",
		"Inner":   `say "hi"`,
	}
	gotExpr := map[string]string{}
	for _, r := range snap.NamedRanges {
		gotExpr[r.Name] = r.Expression
	}
	if diff := cmp.Diff(wantExpr, gotExpr); diff != "" {
		t.Fatalf("seeded expressions (-want +got):\n%s", diff)
	}

	// Add a name so the save rewrites the file's defined names.
	snap.NamedRanges = append(snap.NamedRanges, NamedRangeDTO{Name: "Added", Expression: "=Data!$A$1"})
	saved := definedNamesByName(t, saveSnapshot(t, original, snap))
	for name, refersTo := range cases {
		if got := saved[name].RefersTo; got != refersTo {
			t.Errorf("%s saved as %q, want %q", name, got, refersTo)
		}
	}
}

// TestRefersToFromExpressionNumbers: only a plain decimal numeral is
// written as a number; text Go's ParseFloat also accepts (Inf, NaN, hex
// floats, underscores) is a string constant.
func TestRefersToFromExpressionNumbers(t *testing.T) {
	cases := map[string]string{
		"1.5":     "1.5",
		"-2":      "-2",
		"+3":      "+3",
		".5":      ".5",
		"1e3":     "1e3",
		"2.5E-4":  "2.5E-4",
		"Inf":     `"Inf"`,
		"-inf":    `"-inf"`,
		"NaN":     `"NaN"`,
		"0x1p-2":  `"0x1p-2"`,
		"1_000":   `"1_000"`,
		"true":    "TRUE",
		"=A1":     "A1",
		"Quarter": `"Quarter"`,
	}
	for in, want := range cases {
		if got := refersToFromExpression(in); got != want {
			t.Errorf("refersToFromExpression(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestRefersToFromExpressionConstants: a constant is written the way
// HyperFormula reads it. A percent, currency amount, date or time is
// written as the number HF computes (dates as serial numbers from
// 1899-12-30); text HF reads as a string is a string literal. The cases
// are shared with tests/named-ranges-constants.test.ts, which checks
// each "value" against HyperFormula itself.
func TestRefersToFromExpressionConstants(t *testing.T) {
	data, err := os.ReadFile("testdata/named-range-constants.json")
	if err != nil {
		t.Fatalf("read cases: %v", err)
	}
	var cases []struct {
		Input    string `json:"input"`
		RefersTo string `json:"refersTo"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("decode cases: %v", err)
	}
	for _, c := range cases {
		if got := refersToFromExpression(c.Input); got != c.RefersTo {
			t.Errorf("refersToFromExpression(%q) = %q, want %q", c.Input, got, c.RefersTo)
		}
	}
}

// TestValidNamedRangeNameSpec: the Go name rule matches the client's
// validateName on the shared cases in testdata/named-range-names.json
// (tests/named-ranges-y-binding.test.ts reads the same file).
func TestValidNamedRangeNameSpec(t *testing.T) {
	data, err := os.ReadFile("testdata/named-range-names.json")
	if err != nil {
		t.Fatalf("read cases: %v", err)
	}
	var cases struct {
		Valid   []string `json:"valid"`
		Invalid []string `json:"invalid"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("decode cases: %v", err)
	}
	for _, name := range cases.Valid {
		if !validNamedRangeName(name) {
			t.Errorf("validNamedRangeName(%q) = false, want true", name)
		}
	}
	for _, name := range cases.Invalid {
		if validNamedRangeName(name) {
			t.Errorf("validNamedRangeName(%q) = true, want false", name)
		}
	}
}
