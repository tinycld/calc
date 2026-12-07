import { describe, expect, it } from 'vitest'
import * as Y from 'yjs'
import { cellKey } from '../tinycld/calc/lib/workbook-types'
import { yCellKey } from '../tinycld/calc/lib/y-cell-key'
import { CELLS_MAP, readYCell, ydocSheetIds } from '../tinycld/calc/lib/y-doc-bootstrap'
import { type ServerWorkbookModel, seedServerDoc } from './_server-doc'

// The server bootstrap writes the doc (server/bootstrap.go); these tests
// pin the client readers against that shape, seeded through the helper
// that tests/server-doc-shape.test.ts holds to the Go output.

function makeWorkbook(): ServerWorkbookModel {
    return {
        sheets: [
            {
                name: 'Sheet1',
                rowCount: 3,
                colCount: 3,
                cells: {
                    [cellKey(1, 1)]: { kind: 'string', raw: 'A1', display: 'A1' },
                    [cellKey(2, 1)]: { kind: 'number', raw: 13.5, display: '13.5' },
                    [cellKey(3, 1)]: {
                        kind: 'formula',
                        raw: 2.25,
                        display: '2.25',
                        formula: '=A2/6',
                    },
                },
            },
            { name: 'Numbers', rowCount: 2, colCount: 2, cells: {} },
        ],
    }
}

describe('ydocSheetIds', () => {
    it('is empty for an unseeded doc', () => {
        expect(ydocSheetIds(new Y.Doc())).toEqual([])
    })

    it('lists the server sheet ids in position order', () => {
        const doc = new Y.Doc()
        seedServerDoc(doc, makeWorkbook())
        expect(ydocSheetIds(doc)).toEqual(['sheet1', 'sheet2'])
    })
})

describe('readYCell on server-seeded cells', () => {
    it('unwraps the array the server writes for a fractional number', () => {
        const doc = new Y.Doc()
        seedServerDoc(doc, makeWorkbook())
        const cells = doc.getMap<Y.Map<unknown>>(CELLS_MAP)

        const number = cells.get(yCellKey('sheet1', 2, 1))
        expect(number?.get('raw')).toEqual([13.5])
        expect(number != null && readYCell(number).raw).toBe(13.5)

        const formula = cells.get(yCellKey('sheet1', 3, 1))
        expect(formula != null && readYCell(formula)).toMatchObject({
            kind: 'formula',
            raw: 2.25,
            formula: '=A2/6',
        })
    })
})
