package calc

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The functions in this file read a named-range constant the way the
// client's formula engine (HyperFormula, configured in
// lib/formula/hyperformula-config.ts) reads raw cell content, so a
// constant the app evaluates as a number is written to the xlsx as that
// number. They port HyperFormula's CellContentParser.parse and
// DateTimeDefault.defaultParseToDateTime for calc's config: currency
// symbol "$", decimal separator ".", no thousands separator, null year
// 30, null date 1899-12-30, date formats YYYY-MM-DD, MM/DD/YYYY and
// MM/DD/YY, time formats hh:mm, hh:mm:ss and hh:mm:ss.sss.
// testdata/named-range-constants.json holds the shared cases; the TS
// test runs them through HyperFormula itself.

// hfNumberRe is HyperFormula's numberPattern with no thousands
// separator. It also gates which constants are written as written.
var hfNumberRe = regexp.MustCompile(`^[+-]?(\.[0-9]+|[0-9]+(\.[0-9]*)?)([eE][+-]?[0-9]+)?$`)

var (
	hfDateTimeQuickRe = regexp.MustCompile(`^[0-9/.\-: ]+[ap]?m?$`)
	hfWhitespaceRe    = regexp.MustCompile(`\s+`)
	hfDateSeparatorRe = regexp.MustCompile(`[ /.-]`)
	// hfNullDate is day 0 of HyperFormula's (and Excel's 1900-system)
	// serial numbers.
	hfNullDate = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
)

const hfNullYear = 30

// hfErrors are the error values HyperFormula reads from constant text
// (its English error names; the match is case-insensitive and on the
// untrimmed text, as in CellContentParser's isError). The value is the
// literal written to the xlsx: Excel's own error literal, or "" for an
// error Excel has no literal for (#CYCLE!, #ERROR!), which is then
// written as its text. #NULL! is an Excel error HyperFormula reads as a
// string, so it is not here.
var hfErrors = map[string]string{
	"#DIV/0!": "#DIV/0!",
	"#N/A":    "#N/A",
	"#NAME?":  "#NAME?",
	"#NUM!":   "#NUM!",
	"#REF!":   "#REF!",
	"#SPILL!": "#SPILL!",
	"#VALUE!": "#VALUE!",
	"#CYCLE!": "",
	"#ERROR!": "",
}

// hfErrorLiteral returns the bare Excel error literal for a constant
// HyperFormula reads as an error that Excel can hold.
func hfErrorLiteral(text string) (string, bool) {
	literal := hfErrors[strings.ToUpper(text)]
	return literal, literal != ""
}

// hfConstantNumber returns the number HyperFormula reads from a
// constant that is not a plain numeral: a percent ("8.5%" → 0.085), a
// currency amount ("$100", "100$"), or a date, time or date-time (a
// serial number, so "2024-01-15" → 45306 and "06:00" → 0.25). ok is
// false when HyperFormula reads the text as a string.
func hfConstantNumber(text string) (float64, bool) {
	trimmed := strings.TrimSpace(text)
	percent := false
	switch {
	case strings.HasSuffix(trimmed, "%"):
		percent = true
		trimmed = strings.TrimSuffix(trimmed, "%")
	case strings.HasPrefix(trimmed, "$"):
		trimmed = strings.TrimPrefix(trimmed, "$")
	case strings.HasSuffix(trimmed, "$"):
		trimmed = strings.TrimSuffix(trimmed, "$")
	}
	if hfNumberRe.MatchString(trimmed) {
		v, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return 0, false
		}
		if percent {
			v /= 100
		}
		return v, true
	}
	// As in HyperFormula, the date parse sees the text with the % or $
	// already removed.
	return hfDateTimeNumber(trimmed)
}

// hfDateTimeNumber ports defaultParseToDateTime plus the serial-number
// conversion of DateTimeHelper, trying each configured date format with
// each time format in order.
func hfDateTimeNumber(text string) (float64, bool) {
	// HyperFormula's whitespace regexp has no g flag: only the first
	// run of whitespace becomes one space.
	if loc := hfWhitespaceRe.FindStringIndex(text); loc != nil {
		text = text[:loc[0]] + " " + text[loc[1]:]
	}
	s := strings.ToLower(strings.TrimSpace(text))
	if !hfDateTimeQuickRe.MatchString(s) {
		return 0, false
	}
	ampm := ""
	switch {
	case strings.HasSuffix(s, "am") || strings.HasSuffix(s, "pm"):
		ampm = s[len(s)-2:]
		s = strings.TrimSpace(s[:len(s)-2])
	case strings.HasSuffix(s, "a") || strings.HasSuffix(s, "p"):
		ampm = s[len(s)-1:]
		s = strings.TrimSpace(s[:len(s)-1])
	}
	dateItems := hfDateSeparatorRe.Split(s, -1)
	if n := len(dateItems); n >= 2 && strings.Contains(dateItems[n-2], ":") {
		dateItems[n-2] = dateItems[n-2] + "." + dateItems[n-1]
		dateItems = dateItems[:n-1]
	}
	timeItems := strings.Split(dateItems[len(dateItems)-1], ":")
	if ampm != "" {
		timeItems = append(timeItems, ampm)
	}

	for _, df := range hfDateFormats {
		for _, tf := range hfTimeFormats {
			if v, ok := hfParseSingleFormat(dateItems, timeItems, df, tf); ok {
				return v, true
			}
		}
	}
	return 0, false
}

type hfDateFormat struct{ day, month, shortYear, longYear int }

type hfTimeFormat struct{ count, second int }

var (
	hfDateFormats = []hfDateFormat{
		{day: 2, month: 1, shortYear: -1, longYear: 0}, // YYYY-MM-DD
		{day: 1, month: 0, shortYear: -1, longYear: 2}, // MM/DD/YYYY
		{day: 1, month: 0, shortYear: 2, longYear: -1}, // MM/DD/YY
	}
	hfTimeFormats = []hfTimeFormat{
		{count: 2, second: -1}, // hh:mm
		{count: 3, second: 2},  // hh:mm:ss
		{count: 3, second: 2},  // hh:mm:ss.sss
	}
)

func hfParseSingleFormat(dateItems, timeItems []string, df hfDateFormat, tf hfTimeFormat) (float64, bool) {
	switch {
	case len(dateItems) == 1:
		return hfParseTime(timeItems, tf)
	case len(timeItems) == 1:
		return hfParseDate(dateItems, df)
	}
	d, ok := hfParseDate(dateItems[:len(dateItems)-1], df)
	if !ok {
		return 0, false
	}
	t, ok := hfParseTime(timeItems, tf)
	if !ok {
		return 0, false
	}
	return t + d, true
}

// hfParseTime ports defaultParseToTime and timeToNumber. As in
// HyperFormula, hours are not capped at 23 (only at 12 with am/pm).
func hfParseTime(items []string, tf hfTimeFormat) (float64, bool) {
	items = append([]string(nil), items...)
	pm, hasAmPm := false, false
	switch items[len(items)-1] {
	case "am", "a":
		hasAmPm = true
		items = items[:len(items)-1]
	case "pm", "p":
		hasAmPm, pm = true, true
		items = items[:len(items)-1]
	}
	if len(items) != tf.count {
		return 0, false
	}
	seconds := 0.0
	if tf.second >= 0 {
		v, ok := jsNumber(items[tf.second])
		if !ok {
			return 0, false
		}
		seconds = math.Round(v*1000) / 1000
	}
	minutes, ok := jsInteger(items[1])
	if !ok {
		return 0, false
	}
	hours, ok := jsInteger(items[0])
	if !ok {
		return 0, false
	}
	if hasAmPm {
		if hours < 0 || hours > 12 {
			return 0, false
		}
		hours = math.Mod(hours, 12)
		if pm {
			hours += 12
		}
	}
	return ((seconds/60+minutes)/60 + hours) / 24, true
}

// hfParseDate ports defaultParseToDate, the two-digit-year rule of
// parseSingleFormat and isValidDate, and returns the serial number.
func hfParseDate(items []string, df hfDateFormat) (float64, bool) {
	if len(items) != 3 {
		return 0, false
	}
	day, ok := jsInteger(items[df.day])
	if !ok {
		return 0, false
	}
	month, ok := jsInteger(items[df.month])
	if !ok {
		return 0, false
	}
	yearIdx := df.longYear
	if yearIdx < 0 {
		yearIdx = df.shortYear
	}
	year, ok := jsInteger(items[yearIdx])
	if !ok {
		return 0, false
	}
	if df.longYear >= 0 && (year < 1000 || year > 9999) {
		return 0, false
	}
	if df.shortYear >= 0 && (year < 0 || year > 99) {
		return 0, false
	}
	if year >= 0 && year < 100 {
		if year < hfNullYear {
			year += 2000
		} else {
			year += 1900
		}
	}
	if year < 1582 || month < 1 || month > 12 || day < 1 {
		return 0, false
	}
	t := time.Date(int(year), time.Month(month), int(day), 0, 0, 0, 0, time.UTC)
	if t.Day() != int(day) {
		return 0, false // past the end of the month
	}
	return math.Round(t.Sub(hfNullDate).Hours() / 24), true
}

// jsNumber is JavaScript's Number() for the strings the date-time quick
// check lets through (digits and at most one "."): "" is 0.
func jsNumber(s string) (float64, bool) {
	if s == "" {
		return 0, true
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

func jsInteger(s string) (float64, bool) {
	v, ok := jsNumber(s)
	return v, ok && v == math.Trunc(v)
}

// excelNumber writes a computed constant at Excel's 15 significant
// digits, so 12.3% is written 0.123, not 0.12300000000000001.
func excelNumber(v float64) string {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(v, 'g', 15, 64), 64)
	if err != nil {
		rounded = v
	}
	return strconv.FormatFloat(rounded, 'g', -1, 64)
}
