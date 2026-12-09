package calc

import (
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/nathanstitt/omnidoc/pkg/xlsx"
	ycrdt "github.com/skyterra/y-crdt"
)

// Doc keys for named ranges. The namedRanges map mirrors NAMED_RANGES_MAP
// in tinycld/calc/lib/y-doc-bootstrap.ts: keyed by namedRangeKey, each
// value a Y.Map {name, expression, scope, comment?} where scope is a
// sheet id or null for a workbook-global name.
const (
	namedRangesMapName = "namedRanges"
	// definedNamesSeededKey (in the workbook map) marks a doc whose
	// bootstrap seeded namedRanges from the file's defined names. Only
	// such a doc owns the file's names on save: a doc bootstrapped
	// earlier has none of them, and treating that absence as "deleted"
	// would strip every name from the file on its first save.
	definedNamesSeededKey = "definedNamesSeeded"
)

// NamedRangeDTO is one workbook-defined name as the doc stores it.
// Expression is HyperFormula raw content: "=Data!$A$1:$A$10", "=0.085",
// or a plain constant such as "Quarterly". Scope is the doc sheet id of
// a sheet-local name, or "" for a workbook-global one.
type NamedRangeDTO struct {
	Name       string `json:"name"`
	Expression string `json:"expression"`
	Scope      string `json:"scope,omitempty"`
	Comment    string `json:"comment,omitempty"`
}

var (
	namedRangeA1Re = regexp.MustCompile(`^[A-Za-z]{1,3}[0-9]+$`)
	// R and C alone are Excel's row and column shorthands, and R<n>,
	// C<n> and R<n>C<n> are R1C1 references.
	namedRangeR1C1Re = regexp.MustCompile(`^([Rr][0-9]*([Cc][0-9]*)?|[Cc][0-9]*)$`)
)

// validNamedRangeName is the one name rule calc uses, the same as the
// client's validateName (lib/named-ranges/y-binding.ts); the shared
// cases are in testdata/named-range-names.json. The client tests the
// first character as one UTF-16 unit, so it refuses a name that starts
// with a letter outside the Basic Multilingual Plane, which passes
// here. A name:
//   - starts with a Unicode letter or "_";
//   - continues with Unicode letters, Unicode numbers (\p{N}, so "x²"),
//     "_" or ".";
//   - is not an A1 reference (1–3 letters then digits, e.g. Q4, XFD1);
//   - is not R or C alone, nor an R1C1 reference (R4, C7, R4C5, RC).
//
// The client trims the name before it checks it; a stored name never
// has surrounding whitespace, so here such a name is invalid.
func validNamedRangeName(name string) bool {
	if name == "" || strings.TrimSpace(name) != name {
		return false
	}
	for i, r := range name {
		switch {
		case unicode.IsLetter(r) || r == '_':
		case i > 0 && (unicode.IsNumber(r) || r == '.'):
		default:
			return false
		}
	}
	return !namedRangeA1Re.MatchString(name) && !namedRangeR1C1Re.MatchString(name)
}

// namedRangeKey is the doc key of a named range: the lower-cased name
// for a workbook-global name, "<sheet id>!<lower-cased name>" for a
// sheet-local one, so a global and a local name with the same text are
// two entries. Mirrors namedRangeKey in lib/named-ranges/y-binding.ts.
// A doc written before scoped keys holds a local name under its bare
// name; every reader takes the scope from the entry, not the key.
func namedRangeKey(name, scope string) string {
	key := strings.ToLower(strings.TrimSpace(name))
	if scope == "" {
		return key
	}
	return scope + "!" + key
}

// isModeledDefinedName reports whether calc reads a file's defined name
// into the doc. Built-in _xlnm. names (filter database, print area) are
// owned by the features that write them, hidden names are not shown in
// the app, external-workbook references cannot be evaluated, and a name
// whose localSheetId is past the workbook's sheets has no sheet to
// belong to; a save keeps all of those (see writeDefinedNames for the
// attributes a rewrite loses). sheetCount is
// the number of sheets the import read.
func isModeledDefinedName(n xlsx.DefinedName, sheetCount int) bool {
	if strings.HasPrefix(n.Name, "_xlnm.") || n.Hidden {
		return false
	}
	if strings.TrimSpace(n.RefersTo) == "" || strings.Contains(n.RefersTo, "[") {
		return false
	}
	if n.LocalSheet != nil && (*n.LocalSheet < 0 || *n.LocalSheet >= sheetCount) {
		return false
	}
	return validNamedRangeName(n.Name)
}

// readNamedRanges converts the file's modeled defined names to doc named
// ranges, sorted by name then scope. A sheet-local name takes the id of
// the sheet at its localSheetId (bootstrap ids are `sheet${i+1}`). When
// a file repeats a name in one scope, the first in file order wins.
//
// Known limit: localSheetId counts every sheet in workbook.xml, but the
// import holds only the sheets omnidoc could parse. When omnidoc skips a
// sheet whose part is missing, the names of later sheets map to the
// wrong doc sheet. The save deletes the skipped sheet, because no doc
// sheet continues it.
func readNamedRanges(names []xlsx.DefinedName, sheetCount int) []NamedRangeDTO {
	seen := map[string]bool{}
	var out []NamedRangeDTO
	for _, n := range names {
		if !isModeledDefinedName(n, sheetCount) {
			continue
		}
		scope := ""
		if n.LocalSheet != nil {
			scope = fmt.Sprintf("sheet%d", *n.LocalSheet+1)
		}
		key := namedRangeKey(n.Name, scope)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, NamedRangeDTO{
			Name:       n.Name,
			Expression: expressionFromRefersTo(n.RefersTo),
			Scope:      scope,
		})
	}
	sortNamedRanges(out)
	return out
}

func sortNamedRanges(ranges []NamedRangeDTO) {
	slices.SortStableFunc(ranges, func(a, b NamedRangeDTO) int {
		if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return strings.Compare(a.Scope, b.Scope)
	})
}

// expressionFromRefersTo turns xlsx definition text into the doc's
// expression form. A whole string literal ("Quarterly") becomes the
// plain constant the app writes for text, but only when the formula
// engine reads that constant back as the same text. Text it reads as
// another type ("100", "8.5%", "TRUE", "#N/A", "'abc", "=foo", or text
// with surrounding spaces) stays a string-literal formula (="100"), so
// the app shows text and the save writes the same literal. The empty
// string also stays a formula (=""). "#CYCLE!" and "#ERROR!" do not:
// refersToFromExpression writes them back as the same string literal
// (Excel has no error literal for them), so they become plain
// constants, and the app reads those constants as errors, not text.
// Anything else is a formula.
func expressionFromRefersTo(refersTo string) string {
	text := strings.TrimSpace(refersTo)
	if s, ok := unquoteStringLiteral(text); ok && s != "" && refersToFromExpression(s) == text {
		return s
	}
	return "=" + text
}

// refersToFromExpression is the inverse of expressionFromRefersTo. A
// constant is written the way the formula engine reads it:
//   - an error HyperFormula reads (#REF!, #N/A, #DIV/0!, ...) as the
//     bare Excel error literal (hfErrorLiteral); #CYCLE! and #ERROR!,
//     which Excel has no literal for, fall through to a string;
//   - text that starts with ' as a string without that quote ('abc →
//     "abc"), as HyperFormula drops it;
//   - a plain numeral as written (hfNumberRe; not Go's ParseFloat, which
//     also takes Inf, NaN, hex floats and underscores);
//   - a boolean as TRUE / FALSE;
//   - a percent, currency amount, date, time or date-time as the number
//     HyperFormula computes (hfConstantNumber): 8.5% → 0.085, $100 →
//     100, 2024-01-15 → 45306 (serial number from 1899-12-30). The file
//     keeps only the number, so a re-seed shows "=0.085" or "=45306";
//   - anything else as a string literal, because Excel reads bare text
//     in a definition as a name.
//
// A date is written as the 1900-system serial number calc evaluates. In
// a workbook that uses the 1904 date system, Excel reads that serial
// number as a date 1462 days later.
func refersToFromExpression(expression string) string {
	text := strings.TrimSpace(expression)
	if rest, ok := strings.CutPrefix(text, "="); ok {
		return strings.TrimSpace(rest)
	}
	if literal, ok := hfErrorLiteral(expression); ok {
		return literal
	}
	if rest, ok := strings.CutPrefix(text, "'"); ok {
		return quoteStringLiteral(rest)
	}
	if hfNumberRe.MatchString(text) {
		return text
	}
	if strings.EqualFold(text, "TRUE") || strings.EqualFold(text, "FALSE") {
		return strings.ToUpper(text)
	}
	if v, ok := hfConstantNumber(text); ok {
		return excelNumber(v)
	}
	return quoteStringLiteral(text)
}

func quoteStringLiteral(text string) string {
	return `"` + strings.ReplaceAll(text, `"`, `""`) + `"`
}

// unquoteStringLiteral returns the text of a formula that is exactly one
// string literal ("a ""b"" c" → a "b" c).
func unquoteStringLiteral(text string) (string, bool) {
	if len(text) < 2 || text[0] != '"' || text[len(text)-1] != '"' {
		return "", false
	}
	inner := text[1 : len(text)-1]
	if strings.Contains(strings.ReplaceAll(inner, `""`, ""), `"`) {
		return "", false
	}
	return strings.ReplaceAll(inner, `""`, `"`), true
}

// buildNamedRangeYMap builds one entry of the doc's namedRanges map.
// scope is always set (null for a global name),
// because the client reads an entry with no scope key as malformed.
func buildNamedRangeYMap(r NamedRangeDTO) *ycrdt.YMap {
	entry := ycrdt.NewYMap(nil)
	entry.Set("name", r.Name)
	entry.Set("expression", r.Expression)
	if r.Scope == "" {
		entry.Set("scope", nil)
	} else {
		entry.Set("scope", r.Scope)
	}
	if r.Comment != "" {
		entry.Set("comment", r.Comment)
	}
	return entry
}

// collectNamedRanges reads the doc's namedRanges map, sorted by name
// then scope. Malformed entries (no name, non-string expression) are
// skipped, as the client's readNamedRange does. The scope comes from
// the entry, so a doc that keys a local name by its bare name (written
// before scoped keys) reads the same. If such a doc holds one name twice
// in one scope, the entry under the scoped key wins.
func collectNamedRanges(m *ycrdt.YMap) []NamedRangeDTO {
	byKey := map[string]NamedRangeDTO{}
	m.ForEach(func(key string, value any, _ *ycrdt.YMap) {
		entry, ok := value.(*ycrdt.YMap)
		if !ok {
			return
		}
		name := stringFromAny(entry.Get("name"))
		expression, ok := entry.Get("expression").(string)
		if name == "" || !ok {
			return
		}
		dto := NamedRangeDTO{
			Name:       name,
			Expression: expression,
			Scope:      stringFromAny(entry.Get("scope")),
			Comment:    stringFromAny(entry.Get("comment")),
		}
		canonical := namedRangeKey(dto.Name, dto.Scope)
		if _, taken := byKey[canonical]; taken && key != canonical {
			return
		}
		byKey[canonical] = dto
	})
	out := make([]NamedRangeDTO, 0, len(byKey))
	for _, dto := range byKey {
		out = append(out, dto)
	}
	sortNamedRanges(out)
	return out
}

// fileDefinedNames is the file's defined-name state before the save
// edits any sheet: the names exactly as the bootstrap read them, the
// sheet count the bootstrap used, and the on-disk sheet order with the
// snapshot's claim on each sheet (matchSnapshotSheets). writeDefinedNames
// decides which names the doc owns from this state, never from the
// edited workbook, so a name is judged by the same identity the
// bootstrap used: its own entry and its original localSheetId.
type fileDefinedNames struct {
	names         []xlsx.DefinedName
	parsedSheets  int
	diskSheets    []string
	diskIndexByID map[string]int
}

// localSheetAfterSave maps a file name's original localSheetId to the
// saved workbook. finalIndex is sheet name → index after the save. ok
// is false when the save deleted that sheet (the name goes with it, as
// in Excel). An index past the on-disk sheets
// pointed at no sheet before the save and is kept as it is.
func (fd fileDefinedNames) localSheetAfterSave(old *int, sheetNameByID map[string]string, finalIndex map[string]int) (*int, bool) {
	if old == nil || *old < 0 || *old >= len(fd.diskSheets) {
		return old, true
	}
	for id, disk := range fd.diskIndexByID {
		if disk != *old {
			continue
		}
		idx, ok := finalIndex[sheetNameByID[id]]
		return &idx, ok
	}
	// No doc sheet continues this one. The save deletes it, unless it
	// is the last visible sheet, which stays under its own name.
	idx, ok := finalIndex[fd.diskSheets[*old]]
	return &idx, ok
}

// writeDefinedNames replaces the file's modeled defined names with the
// doc's named ranges. It runs after the sheets are renamed, deleted and
// ordered, so a sheet-local name's localSheetId is its scope sheet's
// index in the saved workbook. The written list is:
//   - built-in _xlnm. names as the edited workbook holds them (omnidoc
//     and the save's own filter writes keep those current);
//   - the file's names the bootstrap did not seed, taken from the
//     pre-edit list in file and its localSheetId moved with its sheet;
//     a doc name with the same text and scope replaces such a name
//     (the app does not show hidden or external names, so it cannot
//     refuse the clash; the name the user made wins, and the file never
//     holds a name twice in one scope, which Excel would repair);
//   - when the doc was not seeded from the file's names (seeded is
//     false), the file's seeded-kind names the doc does not carry;
//   - the doc's named ranges. One whose scope sheet is gone is logged
//     and dropped.
//
// omnidoc's DefinedName holds only Name, RefersTo, LocalSheet and
// Hidden, and SetDefinedNames rebuilds the whole <definedNames> list.
// So a name's comment is not written to the file, and when the list
// changes every other attribute (comment, description, function,
// vbProcedure, xlm, shortcutKey, ...) is lost from every name, also
// from the names the app does not show.
func writeDefinedNames(f *xlsx.File, ranges []NamedRangeDTO, seeded bool, sheetNameByID map[string]string, file fileDefinedNames) error {
	sheetIndex := map[string]int{}
	for i, name := range f.SheetNames() {
		sheetIndex[name] = i
	}
	scopeKey := func(name string, localSheet *int) string {
		if localSheet == nil {
			return strings.ToLower(name)
		}
		return strconv.Itoa(*localSheet) + "!" + strings.ToLower(name)
	}
	docKeys := map[string]bool{}
	var fromDoc []xlsx.DefinedName
	for _, r := range ranges {
		refersTo := refersToFromExpression(r.Expression)
		if refersTo == "" {
			continue
		}
		dn := xlsx.DefinedName{Name: r.Name, RefersTo: refersTo}
		if r.Scope != "" {
			idx, ok := sheetIndex[sheetNameByID[r.Scope]]
			if !ok {
				slog.Warn("calc: named range scope sheet is gone; not saving the name",
					"name", r.Name, "scope", r.Scope)
				continue
			}
			dn.LocalSheet = &idx
		}
		docKeys[scopeKey(dn.Name, dn.LocalSheet)] = true
		fromDoc = append(fromDoc, dn)
	}

	existing := f.DefinedNames()
	out := make([]xlsx.DefinedName, 0, len(existing)+len(file.names)+len(fromDoc))
	for _, n := range existing {
		if isBuiltinDefinedName(n) {
			out = append(out, n)
		}
	}
	for _, n := range file.names {
		if isBuiltinDefinedName(n) {
			continue
		}
		local, ok := file.localSheetAfterSave(n.LocalSheet, sheetNameByID, sheetIndex)
		if !ok {
			continue
		}
		moved := n
		moved.LocalSheet = local
		// A doc name with the same text and scope replaces the file's
		// name, so the file never holds a name twice in one scope.
		if docKeys[scopeKey(moved.Name, moved.LocalSheet)] {
			continue
		}
		if !seeded || !isModeledDefinedName(n, file.parsedSheets) {
			out = append(out, moved)
		}
	}
	out = append(out, fromDoc...)
	if slices.EqualFunc(existing, out, sameDefinedName) {
		return nil
	}
	return f.SetDefinedNames(out)
}

// isBuiltinDefinedName reports an Excel built-in name (_xlnm.
// _FilterDatabase, Print_Area, ...). omnidoc keeps these in step with
// sheet edits and filter writes itself.
func isBuiltinDefinedName(n xlsx.DefinedName) bool {
	return strings.HasPrefix(n.Name, "_xlnm.")
}

func sameDefinedName(a, b xlsx.DefinedName) bool {
	sameScope := (a.LocalSheet == nil) == (b.LocalSheet == nil) &&
		(a.LocalSheet == nil || *a.LocalSheet == *b.LocalSheet)
	return a.Name == b.Name && a.RefersTo == b.RefersTo && a.Hidden == b.Hidden && sameScope
}
