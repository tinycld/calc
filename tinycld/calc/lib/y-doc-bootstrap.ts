// Y.Doc keys and readers shared by the client. The server bootstrap
// (server/bootstrap.go BootstrapYDocFromWorkbook) writes every room's
// doc before the first SyncReply; the client never seeds one itself.

import * as Y from 'yjs'
import type { CellKind, CellRaw, CellStyle } from './workbook-types'

// MERGES_KEY is the per-sheet meta key holding the merged-range Y.Map.
// Declared here (alongside SHEETS_MAP / CELLS_MAP) so merge.ts can read
// it without forming a require-cycle through y-doc-bootstrap.
export const MERGES_KEY = 'merges'

// SHEETS_MAP is the Y.Map name holding sheet metadata, keyed by sheet id.
export const SHEETS_MAP = 'sheets'
// CELLS_MAP is the Y.Map name holding cell values across all sheets,
// keyed by yCellKey(sheetId, row, col).
//
// Tombstone caveat: every Y.Map.set on the same key retains a CRDT
// tombstone for the prior value. For a single editing session this is
// bounded (~ "edits made this session") and fine. If we later persist
// the Y.Doc across sessions or expect long-lived editing without
// compaction, switch to `YKeyValue` from y-utility — it wraps a
// Y.Array and avoids the tombstone growth.
//   ref: https://docs.yjs.dev/api/shared-types/y.map (gotcha)
//   ref: https://github.com/yjs/y-utility
//
// Scale caveat: each cell is itself a Y.Map (raw/display/formula).
// 10k+ nested Y.Maps in one doc has been reported to slow browsers
// significantly (https://discuss.yjs.dev/t/common-concepts-best-practices/2436).
// A 100x100 sheet is 10k cells. If we hit perf walls on large sheets,
// options are:
//   - flatten cells to JSON strings keyed in one Y.Map (lose
//     per-field reactivity, gain ~Nx fewer nested types)
//   - subdocs per sheet so the live doc only holds the active sheet
//   - YKeyValue per cell to drop tombstones AND nested Y.Map overhead
export const CELLS_MAP = 'cells'

// STYLE_KEY is the cell-Y.Map key under which an optional Y.Map of
// formatting attributes lives (font, fill, alignment, numFmt). Present
// only when the cell has at least one tracked style attribute. Absence
// is significant — see CellStyle in workbook-types.ts.
export const STYLE_KEY = 'style'

// NAMED_RANGES_MAP holds workbook-defined names ("named expressions" in
// HyperFormula's terms). Keyed by namedRangeKey (lib/named-ranges/
// y-binding.ts): the lower-cased name for a workbook name,
// `${sheetId}!${lower-cased name}` for a sheet name. Each value is a
// Y.Map with:
//
//   name:        string               // original-casing display name
//   expression:  string               // HF raw-content form, e.g.
//                                     //   '=Sheet1!$A$1:$A$10'
//                                     //   '=0.085'
//                                     //   'Quarterly'  (constant)
//   scope:       string | null        // Y.Doc sheet id ('sheet1') for
//                                     //   sheet-local; null for
//                                     //   workbook-global.
//   comment?:    string               // optional user description.
//
// The server bootstrap seeds the map from the xlsx defined names, and
// each save writes it back to them (server/named_ranges.go). The bridge
// mirrors entries into HF via addNamedExpression on start and on live
// add/change/remove. Names use case-insensitive uniqueness within a
// scope, which matches HF and Excel/Sheets.
export const NAMED_RANGES_MAP = 'namedRanges'

// PIVOTS_MAP / PIVOT_SHEET_KEY are defined in ./pivot/keys.ts to keep
// y-binding.ts (which depends on them) and this module from forming a
// require cycle. Re-exported here so existing call sites keep working.
export { PIVOT_SHEET_KEY, PIVOTS_MAP } from './pivot/keys'

export interface YSheetMeta {
    name: string
    position: number
    rowCount: number
    colCount: number
    // Sparse per-column width overrides. Absent = render at
    // DEFAULT_COL_WIDTH. Read via `readColWidth` in lib/dimensions.ts —
    // call sites should not index this directly so the default-fallback
    // stays in one place.
    colWidths?: Record<number, number>
    // Sparse per-row height overrides. Absent = render at
    // DEFAULT_ROW_HEIGHT. Read via `readRowHeight` in lib/dimensions.ts.
    rowHeights?: Record<number, number>
    // The size a column/row with no stored size takes (CSS px): the
    // imported sheet's own default when it has one, else the app's.
    defaultColWidth?: number
    defaultRowHeight?: number
    // Sparse per-row style overrides. Absent = no row-level style,
    // cells render with their own + col/sheet layers only. Read via
    // `readRowStylesFromMeta` in lib/sheet-styles.ts.
    rowStyles?: Record<number, import('./workbook-types').CellStyle>
    // Persistent filter view metadata when the user has set up a
    // filter on this sheet. The Y.Map under the `filterView` key holds
    // { range, criteria, savedHeights } — read/written via the helpers
    // in lib/filter.ts. The server bootstrap seeds it from the xlsx
    // autoFilter (server/filter_view.go), and save writes it back.
    filterView?: unknown
    // Optional tab color. User-chosen literal hex string (e.g. "#FF0000").
    // Absent = render with the default tab color. Round-trips through
    // the xlsx sheet's TabColorRGB (omnidoc pkg/xlsx) on the server side.
    color?: string
    // Optional hidden flag. Absent = visible. Hidden sheets are filtered
    // out of the public sheet list (see useYSheets) but still appear in
    // the "Show hidden" submenu in the sheet-tabs UI.
    hidden?: boolean
    // Number of rows frozen at the top of the sheet. Absent / 0 = no
    // frozen rows. Read by Body.tsx to split the viewport into
    // quadrants. Mirrors the xlsx <pane> ySplit value. Setters live in
    // hooks/use-y-sheets.ts.
    frozenRows?: number
    // Number of columns frozen at the left of the sheet. Mirrors
    // xlsx <pane> xSplit. Independent of frozenRows.
    frozenCols?: number
    // True when the sheet draws no gridlines between cells. Absent =
    // gridlines show. Mirrors the xlsx <sheetView showGridLines="0">.
    hideGridLines?: boolean
}

export const SHEET_COLOR_KEY = 'color'
export const SHEET_HIDDEN_KEY = 'hidden'
export const HIDE_GRID_LINES_KEY = 'hideGridLines'

// FROZEN_ROWS_KEY / FROZEN_COLS_KEY are the nested keys under each
// sheet's metadata Y.Map holding the frozen row/column counts. Absent
// or zero means "no freeze on this axis" — the writer deletes the key
// rather than storing 0, matching the sparse colWidths/rowHeights
// pattern.
export const FROZEN_ROWS_KEY = 'frozenRows'
export const FROZEN_COLS_KEY = 'frozenCols'

// YCellValue is the typed snapshot returned by useYCell. `kind` carries
// the cell's semantic type; `raw` is the value in a Yjs-serializable
// form (no JS Date — dates are ISO strings). Legacy cells written
// before the typed-cell schema landed have no `kind` key on disk; the
// reader synthesizes `kind: 'string'` and string-coerces `raw` to
// match what was rendered before.
export interface YCellValue {
    kind: CellKind
    raw: CellRaw
    display: string
    formula?: string
    style?: CellStyle
    // link is the URL the cell's text links to (LINK_KEY).
    link?: string
}

// LINK_KEY holds a cell's hyperlink URL, beside its value and style.
export const LINK_KEY = 'link'

// numberFromYRaw recovers a numeric value from a `raw` read out of the
// Y.Doc, or null when it isn't numeric. It understands three shapes:
//   - a native number (a whole number from the server bootstrap, and
//     the client's cell and formula writes)
//   - a single-element array wrapping a number — the form the Go
//     server bootstrap writes for FRACTIONAL numbers, because y-crdt's
//     Go TypeMapSet accepts only int for a bare number and drops a bare
//     float64 (see server/bootstrap.go normalizeRawForY). The wrapper
//     keeps the value numeric end-to-end instead of degrading it to text.
//   - a numeric-looking string (legacy docs bootstrapped before the
//     wrapper existed, where a fractional number was stringified)
// Returns null for anything non-finite so callers can null out the cell.
export function numberFromYRaw(rawRaw: unknown): number | null {
    if (typeof rawRaw === 'number') return Number.isFinite(rawRaw) ? rawRaw : null
    if (Array.isArray(rawRaw) && rawRaw.length === 1) return numberFromYRaw(rawRaw[0])
    if (typeof rawRaw === 'string') {
        const n = Number(rawRaw)
        return Number.isFinite(n) ? n : null
    }
    return null
}

// readYCell is the canonical reader for one cell's value out of the
// Y.Doc. Legacy cells (written before the typed-cell schema) have no
// `kind` key; the reader synthesizes `kind: 'string'` and coerces
// `raw` to a string so display continues to render the way it did.
//
// Used by useYCell (and any other consumer that needs a typed snapshot
// out of the doc — a single source of read-side truth keeps live
// renders and the snapshot pipeline in sync).
export function readYCell(cell: Y.Map<unknown>): YCellValue {
    const rawRaw = cell.get('raw')
    const kindRaw = cell.get('kind')
    const display = cell.get('display')
    const formula = cell.get('formula')
    const link = cell.get(LINK_KEY)
    const style = readStyleFromYMap(cell)

    const kind: CellKind =
        kindRaw === 'number' || kindRaw === 'boolean' || kindRaw === 'date' || kindRaw === 'formula'
            ? kindRaw
            : 'string'
    let raw: CellRaw
    switch (kind) {
        case 'number':
            raw = numberFromYRaw(rawRaw)
            break
        case 'boolean':
            raw = typeof rawRaw === 'boolean' ? rawRaw : null
            break
        case 'date':
            raw = typeof rawRaw === 'string' ? rawRaw : null
            break
        case 'formula': {
            // Cached scalar may be string/number/boolean/null. Trust
            // whatever was written; null means "no cached value yet".
            // Unwrap the fractional-number array form too, so a cached
            // fractional result reads back as a number.
            const asNumber = numberFromYRaw(rawRaw)
            raw = typeof rawRaw === 'string' || typeof rawRaw === 'boolean' ? rawRaw : asNumber
            break
        }
        case 'string':
            // Legacy cells written before kind existed wrote `raw` as a
            // string; new string cells likewise carry strings. Coerce
            // anything else (defensively) to its string form.
            raw = typeof rawRaw === 'string' ? rawRaw : rawRaw == null ? '' : String(rawRaw)
            break
    }

    return {
        kind,
        raw,
        display: typeof display === 'string' ? display : display == null ? '' : String(display),
        formula: typeof formula === 'string' ? formula : undefined,
        style,
        link: typeof link === 'string' && link !== '' ? link : undefined,
    }
}

// buildStyleYMap converts a partial CellStyle into a nested Y.Map tree
// suitable for storing under cell[STYLE_KEY]. Only groups (font, fill,
// alignment, borders) and individual keys that are actually present in
// the patch are written — the "absent = untracked" rule applies at
// every nesting level. Returns null if the patch is structurally empty.
//
// Three nesting levels are supported: scalar leaves (font.bold), and
// per-edge object leaves (borders.top = {style, color}). Boolean
// `false` under a group key (borders.top = false) is the explicit
// "clear" signal and lands as a scalar — not a nested map.
//
// New style groups land here additively: just add another field with
// the same shape.
export function buildStyleYMap(style: CellStyle): Y.Map<unknown> | null {
    const out = new Y.Map<unknown>()
    let any = false
    for (const groupKey of Object.keys(style) as (keyof CellStyle)[]) {
        const groupValue = style[groupKey]
        if (groupValue == null) continue
        if (typeof groupValue === 'string') {
            // Scalar group (e.g. numFmt). Mirror as a plain string.
            out.set(groupKey, groupValue)
            any = true
            continue
        }
        const groupMap = new Y.Map<unknown>()
        let groupAny = false
        for (const [k, v] of Object.entries(groupValue)) {
            if (v == null) continue
            if (typeof v === 'object') {
                const inner = new Y.Map<unknown>()
                let innerAny = false
                for (const [ik, iv] of Object.entries(v)) {
                    if (iv == null) continue
                    inner.set(ik, iv as unknown)
                    innerAny = true
                }
                if (innerAny) {
                    groupMap.set(k, inner)
                    groupAny = true
                }
                continue
            }
            groupMap.set(k, v as unknown)
            groupAny = true
        }
        if (groupAny) {
            out.set(groupKey, groupMap)
            any = true
        }
    }
    return any ? out : null
}

// readStyleFromYMapEntry walks a nested style Y.Map tree (the same
// shape buildStyleYMap produces) and returns a partial CellStyle.
// Returns undefined if the entry is empty. Works for any caller that
// already holds the style YMap directly — used by sheet-level row /
// column / sheet-default style readers, which store the style YMap on
// sheet metadata rather than inside a cell.
//
// Recurses one extra level when a leaf is itself a nested Y.Map (the
// per-edge {style, color} shape under borders). Without that, a
// borders edge would land back on the consumer as a Y.Map proxy and
// the render layer would crash on .style/.color access.
export function readStyleFromYMapEntry(entry: Y.Map<unknown>): CellStyle | undefined {
    const out: Record<string, unknown> = {}
    let any = false
    entry.forEach((v, k) => {
        if (v == null) return
        if (v instanceof Y.Map) {
            const group: Record<string, unknown> = {}
            let groupAny = false
            v.forEach((vv, kk) => {
                if (vv == null) return
                if (vv instanceof Y.Map) {
                    const inner: Record<string, unknown> = {}
                    let innerAny = false
                    vv.forEach((iv, ik) => {
                        if (iv != null) {
                            inner[ik] = iv
                            innerAny = true
                        }
                    })
                    if (innerAny) {
                        group[kk] = inner
                        groupAny = true
                    }
                    return
                }
                group[kk] = vv
                groupAny = true
            })
            if (groupAny) {
                out[k] = group
                any = true
            }
        } else {
            out[k] = v
            any = true
        }
    })
    return any ? (out as CellStyle) : undefined
}

// readStyleFromYMap is the inverse of buildStyleYMap — walks the
// nested style Y.Map tree and produces a partial CellStyle. Returns
// undefined if the cell has no style entry or the entry is empty.
export function readStyleFromYMap(cell: Y.Map<unknown>): CellStyle | undefined {
    const entry = cell.get(STYLE_KEY)
    if (!(entry instanceof Y.Map)) return undefined
    return readStyleFromYMapEntry(entry)
}

// cloneYMapDeep returns a fresh, unintegrated Y.Map that mirrors
// source's contents. Nested Y.Maps are recursively cloned. Scalars
// (number/string/boolean/null) are copied by value. Anything else
// (Y.Array, Y.Text — not currently used in cell or style maps) is
// copied by reference of the scalar form, which is unreachable for
// today's schema.
//
// Used by row/column structural mutations (insert/delete shift cells)
// and by sheet duplication (clone every cell into the new sheet).
// Lives here rather than in structural-mutations.ts so use-sheet-actions
// can share it without dragging in the structural-mutations namespace.
export function cloneYMapDeep(source: Y.Map<unknown>): Y.Map<unknown> {
    const out = new Y.Map<unknown>()
    source.forEach((value, key) => {
        if (value instanceof Y.Map) {
            out.set(key, cloneYMapDeep(value as Y.Map<unknown>))
        } else {
            out.set(key, value)
        }
    })
    return out
}

// ydocSheetIds returns the array of sheet ids in the doc's `sheets`
// Y.Map, sorted by their `position` field. Used by `useYSheets`.
export function ydocSheetIds(doc: Y.Doc): string[] {
    const sheetsMap = doc.getMap<Y.Map<unknown>>(SHEETS_MAP)
    const entries: Array<{ id: string; position: number }> = []
    sheetsMap.forEach((meta, id) => {
        const position = (meta.get('position') as number) ?? 0
        entries.push({ id, position })
    })
    entries.sort((a, b) => a.position - b.position)
    return entries.map(e => e.id)
}

// readFrozenCount reads frozenRows or frozenCols off a sheet's metadata
// Y.Map. Returns undefined when the key is absent (no freeze on that
// axis) or non-numeric. Zero is treated as "no freeze" too — the
// writer never stores 0, but a stale doc could carry one.
export function readFrozenCount(
    meta: Y.Map<unknown> | undefined,
    key: typeof FROZEN_ROWS_KEY | typeof FROZEN_COLS_KEY
): number | undefined {
    if (meta == null) return undefined
    const v = meta.get(key)
    if (typeof v !== 'number' || !Number.isFinite(v) || v <= 0) return undefined
    return Math.floor(v)
}

// setYFrozenCount writes frozenRows / frozenCols on the sheet's
// metadata Y.Map. count <= 0 deletes the key (the sparse "no freeze"
// state) so unfreezing leaves no trace on disk and useYSheets returns
// undefined for the field. The actual transactor batches both
// frozenRows and frozenCols writes together — see setYFreeze.
export function setYFrozenCount(
    doc: Y.Doc | null,
    sheetId: string,
    key: typeof FROZEN_ROWS_KEY | typeof FROZEN_COLS_KEY,
    count: number
): void {
    if (doc == null) return
    const sheetsMap = doc.getMap<Y.Map<unknown>>(SHEETS_MAP)
    const meta = sheetsMap.get(sheetId)
    if (meta == null) return
    const clamped = Number.isFinite(count) ? Math.max(0, Math.floor(count)) : 0
    doc.transact(() => {
        if (clamped <= 0) {
            meta.delete(key)
            return
        }
        meta.set(key, clamped)
    })
}
