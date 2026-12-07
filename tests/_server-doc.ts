// Test helper: seeds a Y.Doc with the shape the server bootstrap writes
// (BootstrapYDocFromWorkbook in server/bootstrap.go), so unit tests run
// on the doc production serves. The client never bootstraps a doc
// itself. tests/server-doc-shape.test.ts checks this helper against
// server/testdata/server-doc-shape/doc.json, the doc the Go bootstrap
// builds from model.json; a Go bootstrap change fails that test until
// this helper follows it.
//
// The model is the JSON shape of the Go WorkbookModel. Only the fields
// the tests use are supported; add one here (and to model.json) when a
// test needs it.

import * as Y from 'yjs'
import { namedRangeKey } from '../tinycld/calc/lib/named-ranges/y-binding'
import { PIVOT_SHEET_KEY } from '../tinycld/calc/lib/pivot/keys'
import { writePivot } from '../tinycld/calc/lib/pivot/y-binding'
import { DEFAULT_FONT_KEY, WORKBOOK_MAP } from '../tinycld/calc/lib/workbook-default-font'
import type {
    CellKind,
    CellRaw,
    CellStyle,
    MergeRangeModel,
    PivotDefinition,
} from '../tinycld/calc/lib/workbook-types'
import { yCellKey } from '../tinycld/calc/lib/y-cell-key'
import {
    CELLS_MAP,
    FROZEN_COLS_KEY,
    FROZEN_ROWS_KEY,
    HIDE_GRID_LINES_KEY,
    LINK_KEY,
    MERGES_KEY,
    NAMED_RANGES_MAP,
    SHEET_COLOR_KEY,
    SHEET_HIDDEN_KEY,
    SHEETS_MAP,
    STYLE_KEY,
} from '../tinycld/calc/lib/y-doc-bootstrap'

export interface ServerCellValue {
    kind: CellKind
    raw: CellRaw
    display: string
    formula?: string
    style?: CellStyle
    link?: string
}

export interface ServerWorksheetModel {
    name: string
    rowCount: number
    colCount: number
    cells: Record<string, ServerCellValue>
    color?: string
    hidden?: boolean
    merges?: MergeRangeModel[]
    frozenRows?: number
    frozenCols?: number
    rowHeights?: Record<string, number>
    colWidths?: Record<string, number>
    defaultRowHeight?: number
    defaultColWidth?: number
    hideGridLines?: boolean
}

export interface ServerNamedRange {
    name: string
    expression: string
    // Sheet id of a sheet-local name; absent for a workbook-global one.
    scope?: string
}

export interface ServerWorkbookModel {
    sheets: ServerWorksheetModel[]
    pivots?: PivotDefinition[]
    defaultFont?: { name?: string; size?: number }
    namedRanges?: ServerNamedRange[]
}

// seedServerDoc writes model into doc in one transaction, as the server
// bootstrap does before the first SyncReply.
export function seedServerDoc(doc: Y.Doc, model: ServerWorkbookModel): void {
    const sheetsMap = doc.getMap<Y.Map<unknown>>(SHEETS_MAP)
    const cellsMap = doc.getMap<Y.Map<unknown>>(CELLS_MAP)
    const workbookMap = doc.getMap<unknown>(WORKBOOK_MAP)
    const namedRangesMap = doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP)

    const sheetIdByName = new Map<string, string>()
    model.sheets.forEach((sheet, i) => {
        sheetIdByName.set(sheet.name, `sheet${i + 1}`)
    })
    const pivotIdBySheet = new Map<string, string>()
    for (const def of model.pivots ?? []) {
        // The Go bootstrap creates a missing pivot target sheet; no test
        // needs that, so the helper refuses rather than diverge.
        if (!sheetIdByName.has(def.targetSheetName)) {
            throw new Error(
                `seedServerDoc: pivot target sheet ${def.targetSheetName} is not in the model`
            )
        }
        pivotIdBySheet.set(def.targetSheetName, def.id)
    }

    doc.transact(() => {
        model.sheets.forEach((sheet, i) => {
            const sheetId = `sheet${i + 1}`
            sheetsMap.set(sheetId, buildSheetMeta(sheet, i, pivotIdBySheet.get(sheet.name)))
            for (const [localKey, value] of Object.entries(sheet.cells)) {
                const [row, col] = localKey.split(':').map(Number)
                if (!(row > 0 && col > 0)) continue
                cellsMap.set(yCellKey(sheetId, row, col), buildCell(value))
            }
        })
        for (const def of model.pivots ?? []) {
            writePivot(doc, def)
        }
        if (model.defaultFont != null) {
            const font = new Y.Map<unknown>()
            if (model.defaultFont.name) font.set('name', model.defaultFont.name)
            if (model.defaultFont.size != null && model.defaultFont.size > 0) {
                font.set('size', cellRaw(model.defaultFont.size))
            }
            workbookMap.set(DEFAULT_FONT_KEY, font)
        }
        for (const range of model.namedRanges ?? []) {
            const entry = new Y.Map<unknown>()
            entry.set('name', range.name)
            entry.set('expression', range.expression)
            entry.set('scope', range.scope ?? null)
            namedRangesMap.set(namedRangeKey(range.name, range.scope ?? null), entry)
        }
        workbookMap.set('sheetFactsSeeded', true)
        workbookMap.set('definedNamesSeeded', true)
    })
}

function buildSheetMeta(
    sheet: ServerWorksheetModel,
    position: number,
    pivotId: string | undefined
): Y.Map<unknown> {
    const meta = new Y.Map<unknown>()
    meta.set('name', sheet.name)
    meta.set('position', position)
    meta.set('rowCount', sheet.rowCount)
    meta.set('colCount', sheet.colCount)
    if (sheet.color) meta.set(SHEET_COLOR_KEY, sheet.color)
    if (sheet.hidden) meta.set(SHEET_HIDDEN_KEY, true)
    if ((sheet.frozenRows ?? 0) > 0) meta.set(FROZEN_ROWS_KEY, sheet.frozenRows)
    if ((sheet.frozenCols ?? 0) > 0) meta.set(FROZEN_COLS_KEY, sheet.frozenCols)
    if ((sheet.defaultRowHeight ?? 0) > 0) meta.set('defaultRowHeight', sheet.defaultRowHeight)
    if ((sheet.defaultColWidth ?? 0) > 0) meta.set('defaultColWidth', sheet.defaultColWidth)
    if (pivotId != null) meta.set(PIVOT_SHEET_KEY, pivotId)
    if (sheet.hideGridLines) meta.set(HIDE_GRID_LINES_KEY, true)
    setSparseMap(meta, MERGES_KEY, mergeEntries(sheet.merges ?? []))
    setSparseMap(meta, 'rowHeights', sizeEntries(sheet.rowHeights))
    setSparseMap(meta, 'colWidths', sizeEntries(sheet.colWidths))
    return meta
}

type MapEntry = [string, unknown]

function mergeEntries(merges: MergeRangeModel[]): MapEntry[] {
    return merges
        .filter(m => m.rowSpan >= 1 && m.colSpan >= 1 && !(m.rowSpan === 1 && m.colSpan === 1))
        .map(m => {
            const entry = new Y.Map<number>()
            entry.set('rowSpan', m.rowSpan)
            entry.set('colSpan', m.colSpan)
            return [`${m.anchorRow}:${m.anchorCol}`, entry]
        })
}

function sizeEntries(sizes: Record<string, number> | undefined): MapEntry[] {
    return Object.entries(sizes ?? {}).filter(([key, px]) => Number(key) >= 1 && px >= 0)
}

function setSparseMap(meta: Y.Map<unknown>, key: string, entries: MapEntry[]): void {
    if (entries.length === 0) return
    const map = new Y.Map<unknown>()
    for (const [k, v] of entries) map.set(k, v)
    meta.set(key, map)
}

function buildCell(value: ServerCellValue): Y.Map<unknown> {
    const cell = new Y.Map<unknown>()
    cell.set('kind', value.kind)
    cell.set('raw', cellRaw(value.raw))
    cell.set('display', value.display)
    if (value.formula) cell.set('formula', value.formula)
    if (value.link) cell.set(LINK_KEY, value.link)
    const style = value.style != null ? buildServerStyle(value.style) : null
    if (style != null) cell.set(STYLE_KEY, style)
    return cell
}

// cellRaw mirrors normalizeCellRawForY: y-crdt cannot store a bare
// float, so the server wraps a fractional number in a one-element array.
function cellRaw(raw: CellRaw): CellRaw | number[] {
    if (typeof raw === 'number' && !Number.isInteger(raw)) return [raw]
    return raw
}

// buildServerStyle mirrors buildStyleYMapFromStyle: the server writes a
// fractional style leaf (a font size) as a numeric string.
function buildServerStyle(style: object): Y.Map<unknown> | null {
    const out = new Y.Map<unknown>()
    let any = false
    for (const [key, value] of Object.entries(style)) {
        if (value == null) continue
        if (typeof value === 'object') {
            const group = buildServerStyle(value)
            if (group != null) {
                out.set(key, group)
                any = true
            }
            continue
        }
        out.set(key, typeof value === 'number' && !Number.isInteger(value) ? String(value) : value)
        any = true
    }
    return any ? out : null
}
