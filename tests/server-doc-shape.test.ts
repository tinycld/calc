import { readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import * as Y from 'yjs'
import { type ServerWorkbookModel, seedServerDoc } from './_server-doc'

// server/server_doc_shape_test.go writes doc.json from the Go bootstrap
// of model.json. The TS helper must build the same doc from the same
// model, so the unit tests that seed through it see production's shape.
const fixtureDir = path.resolve(import.meta.dirname, '../server/testdata/server-doc-shape')
const MAPS = ['sheets', 'cells', 'pivots', 'workbook', 'namedRanges'] as const

function readFixture(name: string): unknown {
    return JSON.parse(readFileSync(path.join(fixtureDir, name), 'utf8'))
}

describe('seedServerDoc', () => {
    it('builds the doc the Go bootstrap builds', () => {
        const doc = new Y.Doc()
        seedServerDoc(doc, readFixture('model.json') as ServerWorkbookModel)
        const shape = Object.fromEntries(MAPS.map(name => [name, doc.getMap(name).toJSON()]))
        expect(shape).toEqual(readFixture('doc.json'))
    })

    it('writes the whole doc in one transaction', () => {
        const doc = new Y.Doc()
        let updates = 0
        doc.on('update', () => {
            updates++
        })
        seedServerDoc(doc, readFixture('model.json') as ServerWorkbookModel)
        expect(updates).toBe(1)
    })
})
