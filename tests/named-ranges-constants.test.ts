import { readFileSync } from 'node:fs'
import path from 'node:path'
import { HyperFormula } from 'hyperformula'
import { describe, expect, it } from 'vitest'
import { HYPERFORMULA_CONFIG } from '../tinycld/calc/lib/formula/hyperformula-config'

// server/testdata/named-range-constants.json lists named-range constants
// with the value the server assumes the formula engine reads from them
// (refersToFromExpression in server/named_ranges.go writes "refersTo",
// checked by the Go test). This test holds each "value" to what
// HyperFormula, with calc's config, really reads, so the server writes
// the number calc evaluates.
interface ConstantCase {
    input: string
    refersTo: string
    value: number | string | boolean
}

const cases = JSON.parse(
    readFileSync(
        path.resolve(import.meta.dirname, '../server/testdata/named-range-constants.json'),
        'utf8'
    )
) as ConstantCase[]

function evaluate(input: string): unknown {
    const hf = HyperFormula.buildEmpty(HYPERFORMULA_CONFIG)
    hf.addSheet('Sheet1')
    hf.addNamedExpression('Constant', input)
    return hf.getNamedExpressionValue('Constant')
}

describe('named-range constants match HyperFormula', () => {
    it.each(cases)('$input', ({ input, value }) => {
        const got = evaluate(input)
        if (typeof value === 'number') {
            expect(typeof got).toBe('number')
            expect(got as number).toBeCloseTo(value, 9)
            return
        }
        expect(got).toBe(value)
    })
})
