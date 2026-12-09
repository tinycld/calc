import { readFileSync } from 'node:fs'
import path from 'node:path'
import { LOCAL_ORIGIN } from '@tinycld/core/lib/realtime/client'
import { describe, expect, it } from 'vitest'
import * as Y from 'yjs'
import {
    findExistingKey,
    listNamedRanges,
    normalizeName,
    readNamedRange,
    removeNamedRangeByKey,
    updateNamedRange,
    validateName,
    writeNamedRange,
} from '../tinycld/calc/lib/named-ranges/y-binding'
import { NAMED_RANGES_MAP } from '../tinycld/calc/lib/y-doc-bootstrap'

describe('validateName', () => {
    it.each([
        ['TaxRate', true],
        ['_taxes', true],
        ['Q.Total', true],
        ['Greek_α', true],
        // Four-letter "column" → outside Excel's column space (max XFD),
        // so this is NOT an A1 lookalike.
        ['Year2023', true],
    ])('accepts %s', (input, expected) => {
        const result = validateName(input)
        expect(result.ok).toBe(expected)
    })

    it.each([
        ['Q4'],
        ['Tax2024'],
        ['R4C5'],
        ['RC'],
        ['A1'],
    ])('rejects A1/R1C1 lookalike %s', input => {
        const result = validateName(input)
        expect(result.ok).toBe(false)
    })

    it.each([['1foo'], ['.NET'], [' '], ['']])('rejects bad leading char %s', input => {
        expect(validateName(input).ok).toBe(false)
    })

    it('rejects names with illegal characters', () => {
        expect(validateName('foo bar').ok).toBe(false)
        expect(validateName('foo-bar').ok).toBe(false)
        expect(validateName('foo+bar').ok).toBe(false)
    })
})

// The server applies the same rule (validNamedRangeName in
// server/named_ranges.go) to the same cases.
const nameCases = JSON.parse(
    readFileSync(
        path.resolve(import.meta.dirname, '../server/testdata/named-range-names.json'),
        'utf8'
    )
) as { valid: string[]; invalid: string[] }

describe('validateName — shared server cases', () => {
    it.each(nameCases.valid)('accepts %s', name => {
        expect(validateName(name).ok).toBe(true)
    })
    it.each(nameCases.invalid)('rejects %s', name => {
        expect(validateName(name).ok).toBe(false)
    })
})

describe('normalizeName', () => {
    it('lowercases + trims', () => {
        expect(normalizeName('  TaxRate  ')).toBe('taxrate')
    })
})

describe('writeNamedRange / readNamedRange', () => {
    it('round-trips a workbook-global range', () => {
        const doc = new Y.Doc()
        doc.transact(() => {
            writeNamedRange(doc, {
                name: 'TaxRate',
                expression: '=0.085',
                scope: null,
            })
        }, LOCAL_ORIGIN)
        const entry = doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP).get('taxrate')
        const range = readNamedRange(entry)
        expect(range).toEqual({
            name: 'TaxRate',
            expression: '=0.085',
            scope: null,
            comment: undefined,
        })
    })

    it('round-trips a sheet-scoped range with comment', () => {
        const doc = new Y.Doc()
        doc.transact(() => {
            writeNamedRange(doc, {
                name: 'Revenue',
                expression: '=Sheet1!$A$1:$A$10',
                scope: 'sheet1',
                comment: 'Top-line revenue',
            })
        }, LOCAL_ORIGIN)
        const entry = doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP).get('sheet1!revenue')
        const range = readNamedRange(entry)
        expect(range?.scope).toBe('sheet1')
        expect(range?.comment).toBe('Top-line revenue')
    })

    it('writeNamedRange throws on invalid name', () => {
        const doc = new Y.Doc()
        expect(() =>
            doc.transact(() => {
                writeNamedRange(doc, { name: 'Q4', expression: '=1', scope: null })
            }, LOCAL_ORIGIN)
        ).toThrow(/Invalid named range/)
    })
})

describe('listNamedRanges', () => {
    it('returns entries sorted by normalized name, then scope', () => {
        const doc = new Y.Doc()
        doc.transact(() => {
            writeNamedRange(doc, { name: 'Beta', expression: '=2', scope: null })
            writeNamedRange(doc, { name: 'Alpha', expression: '=1', scope: null })
        }, LOCAL_ORIGIN)
        const out = listNamedRanges(doc)
        expect(out.map(e => e.range.name)).toEqual(['Alpha', 'Beta'])
    })
})

describe('removeNamedRangeByKey', () => {
    it('removes the entry', () => {
        const doc = new Y.Doc()
        doc.transact(() => {
            writeNamedRange(doc, { name: 'TaxRate', expression: '=0.085', scope: null })
        }, LOCAL_ORIGIN)
        expect(findExistingKey(doc, 'taxrate', null)).toBe('taxrate')
        doc.transact(() => removeNamedRangeByKey(doc, 'taxrate'), LOCAL_ORIGIN)
        expect(findExistingKey(doc, 'taxrate', null)).toBeNull()
    })
})

describe('updateNamedRange', () => {
    it('updates the display name in-place when lowercase is unchanged', () => {
        const doc = new Y.Doc()
        doc.transact(() => {
            writeNamedRange(doc, { name: 'taxrate', expression: '=0.085', scope: null })
        }, LOCAL_ORIGIN)
        doc.transact(() => {
            updateNamedRange(doc, 'taxrate', { name: 'TaxRate', expression: '=0.085', scope: null })
        }, LOCAL_ORIGIN)
        const entry = doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP).get('taxrate')
        expect(readNamedRange(entry)?.name).toBe('TaxRate')
    })

    it('returns null when the target name already exists in the scope', () => {
        const doc = new Y.Doc()
        doc.transact(() => {
            writeNamedRange(doc, { name: 'Alpha', expression: '=1', scope: null })
            writeNamedRange(doc, { name: 'Beta', expression: '=2', scope: null })
        }, LOCAL_ORIGIN)
        let result: string | null = null
        doc.transact(() => {
            result = updateNamedRange(doc, 'alpha', { name: 'Beta', expression: '=1', scope: null })
        }, LOCAL_ORIGIN)
        expect(result).toBeNull()
    })

    it('moves the entry to the new key when the scope changes', () => {
        const doc = new Y.Doc()
        doc.transact(() => {
            writeNamedRange(doc, { name: 'Rate', expression: '=1', scope: null })
        }, LOCAL_ORIGIN)
        doc.transact(() => {
            updateNamedRange(doc, 'rate', { name: 'Rate', expression: '=1', scope: 'sheet1' })
        }, LOCAL_ORIGIN)
        const map = doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP)
        expect(map.has('rate')).toBe(false)
        expect(readNamedRange(map.get('sheet1!rate'))?.scope).toBe('sheet1')
    })

    it('moves a sheet name stored under its bare name to workbook scope, not copies it', () => {
        // Docs written before scoped keys hold a sheet name under the
        // bare lower-cased name, which is also the new workbook key.
        const doc = new Y.Doc()
        const legacy = new Y.Map<unknown>()
        legacy.set('name', 'Rate')
        legacy.set('expression', '=2')
        legacy.set('scope', 'sheet1')
        doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP).set('rate', legacy)

        doc.transact(() => {
            updateNamedRange(doc, 'rate', { name: 'Rate', expression: '=3', scope: null })
        }, LOCAL_ORIGIN)
        const out = listNamedRanges(doc)
        expect(out.map(e => [e.key, e.range.scope, e.range.expression])).toEqual([
            ['rate', null, '=3'],
        ])
    })
})

describe('one name in two scopes', () => {
    it('keeps a workbook name and a sheet name with the same text', () => {
        const doc = new Y.Doc()
        doc.transact(() => {
            writeNamedRange(doc, { name: 'Rate', expression: '=1', scope: null })
            writeNamedRange(doc, { name: 'RATE', expression: '=2', scope: 'sheet1' })
        }, LOCAL_ORIGIN)
        const out = listNamedRanges(doc)
        expect(out.map(e => [e.key, e.range.scope])).toEqual([
            ['rate', null],
            ['sheet1!rate', 'sheet1'],
        ])
        expect(findExistingKey(doc, 'rate', 'sheet1')).toBe('sheet1!rate')
        expect(findExistingKey(doc, 'rate', null)).toBe('rate')
        expect(findExistingKey(doc, 'rate', 'sheet2')).toBeNull()
    })

    it('moves a sheet name stored under its bare name before a workbook name takes the key', () => {
        // Docs written before scoped keys hold a sheet name under the
        // bare lower-cased name.
        const doc = new Y.Doc()
        const legacy = new Y.Map<unknown>()
        legacy.set('name', 'Rate')
        legacy.set('expression', '=2')
        legacy.set('scope', 'sheet1')
        doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP).set('rate', legacy)
        expect(findExistingKey(doc, 'Rate', 'sheet1')).toBe('rate')

        doc.transact(() => {
            writeNamedRange(doc, { name: 'Rate', expression: '=1', scope: null })
        }, LOCAL_ORIGIN)
        const map = doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP)
        expect(readNamedRange(map.get('rate'))).toMatchObject({ expression: '=1', scope: null })
        expect(readNamedRange(map.get('sheet1!rate'))).toMatchObject({
            expression: '=2',
            scope: 'sheet1',
        })
    })
})
