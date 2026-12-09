// Y.Doc read/write helpers for named ranges. The bridge layer
// (lib/formula/bridge.ts) consumes these on bootstrap and on observed
// edits; the hooks layer (hooks/use-named-ranges.ts) wraps the writers
// in LOCAL_ORIGIN transactions. The bridge's observer reconciles those
// local writes into HF too (it skips only FORMULA_ORIGIN), so every
// writer here reaches HF by one path.
//
// Naming rules (enforced here so the form layer can show errors before
// a write hits HF). The server applies the same rule
// (validNamedRangeName in server/named_ranges.go); the shared cases are
// in server/testdata/named-range-names.json. One difference: the first
// character test here reads one UTF-16 unit (trimmed[0]), so a name
// that starts with a letter outside the Basic Multilingual Plane fails
// here but passes on the server.
//
//   - Must start with a Unicode letter or `_`.
//   - Subsequent chars: Unicode letter / Unicode number (\p{N}) / `_` / `.`.
//   - Must NOT look like an A1 reference (e.g. `Q4`, `XFD1`), be `R` or
//     `C` alone, or look like an R1C1 reference (e.g. `R4`, `C7`,
//     `R4C5`, `RC`). Case-insensitive comparison.
//   - Unique within a scope (case-insensitive). Workbook-global and
//     sheet-local scopes are independent — a local name shadows a
//     global of the same name within that sheet's evaluation context.

import * as Y from 'yjs'
import { NAMED_RANGES_MAP } from '../y-doc-bootstrap'
import type { NamedRange, NamedRangeKey, ValidationResult } from './types'

// normalizeName is the case-insensitive form of a name, and the
// NAMED_RANGES_MAP key of a workbook name (see namedRangeKey).
// Lowercasing matches HF's case-insensitive lookup. Trimming guards
// against UI inputs with surrounding whitespace.
export function normalizeName(name: string): string {
    return name.trim().toLowerCase()
}

// normalizeExpression strips a leading `=`, uppercases, and trims so two
// formula strings can be compared up to case + absolute markers. Used
// by the NameBox display path to match the current selection's encoded
// expression against defined ranges. Cheap (single allocation, no
// regex backtracking) so it's safe in a per-render lookup table.
export function normalizeExpression(expr: string): string {
    return expr.replace(/^=/, '').toUpperCase().trim()
}

// A1 and R1C1 lookalikes get rejected so HF doesn't choke on
// `addNamedExpression`. The patterns are deliberately narrow — Excel's
// column space tops out at three letters (XFD), so anything wider
// (e.g. `Tax2024` → 3 letters but `Year2023` → 4 letters) is fine as a
// name. R1C1 follows Excel's convention: `R` and `C` alone are its row
// and column shorthands, and `R<n>`, `C<n>`, `R<n>C<n>` and `RC` are
// R1C1 references.
const A1_RE = /^[A-Z]{1,3}\d+$/i
const R1C1_RE = /^(R\d*(C\d*)?|C\d*)$/i
// First char: letter or underscore. Unicode-aware to match HF's
// permissive identifier rule.
const FIRST_CHAR_RE = /^[\p{L}_]/u
// Continuation chars: letters / digits / `_` / `.`.
const CONTINUE_RE = /^[\p{L}\p{N}_.]+$/u

export function validateName(name: string): ValidationResult {
    const trimmed = name.trim()
    if (trimmed.length === 0) {
        return { ok: false, reason: 'Name cannot be empty.' }
    }
    if (!FIRST_CHAR_RE.test(trimmed[0])) {
        return { ok: false, reason: 'Name must start with a letter or underscore.' }
    }
    if (!CONTINUE_RE.test(trimmed)) {
        return {
            ok: false,
            reason: 'Name can contain only letters, digits, underscores, and periods.',
        }
    }
    if (A1_RE.test(trimmed)) {
        return {
            ok: false,
            reason: 'Name cannot look like a cell reference (e.g. A1 or Q4).',
        }
    }
    if (R1C1_RE.test(trimmed)) {
        return {
            ok: false,
            reason: 'Name cannot be R or C, or look like an R1C1 reference (e.g. R4C5).',
        }
    }
    return { ok: true }
}

// readNamedRange decodes one Y.Map entry into a typed NamedRange.
// Returns null when the entry is malformed (missing required fields,
// wrong types) — the caller's `forEach` skips it rather than blowing up.
export function readNamedRange(entry: unknown): NamedRange | null {
    if (!(entry instanceof Y.Map)) return null
    const name = entry.get('name')
    const expression = entry.get('expression')
    const scope = entry.get('scope')
    const comment = entry.get('comment')
    if (typeof name !== 'string' || name.length === 0) return null
    if (typeof expression !== 'string') return null
    if (scope !== null && typeof scope !== 'string') return null
    return {
        name,
        expression,
        scope: typeof scope === 'string' ? scope : null,
        comment: typeof comment === 'string' ? comment : undefined,
    }
}

// namedRangeKey is the NAMED_RANGES_MAP key of a name in a scope: the
// normalized name for a workbook name, `${sheetId}!${normalized name}`
// for a sheet name, so a workbook name and a sheet name with the same
// text are two entries. Mirrors namedRangeKey in server/named_ranges.go.
//
// Docs written before scoped keys hold a sheet name under its bare
// normalized name. Readers therefore take the scope from the entry, not
// the key, and writeNamedRange moves such an entry when a workbook name
// needs its key.
export function namedRangeKey(name: string, scope: string | null): NamedRangeKey {
    const normalized = normalizeName(name)
    return scope == null ? normalized : `${scope}!${normalized}`
}

// listNamedRanges returns every named range in the doc, paired with its
// Y.Map key. Stable order: by normalized name, then the workbook name
// before sheet names, so the list UI renders deterministically. Returns
// [] when the map is empty or absent.
export function listNamedRanges(doc: Y.Doc): Array<{ key: NamedRangeKey; range: NamedRange }> {
    const map = doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP)
    const out: Array<{ key: NamedRangeKey; range: NamedRange }> = []
    map.forEach((entry, key) => {
        const r = readNamedRange(entry)
        if (r != null) out.push({ key, range: r })
    })
    out.sort(
        (a, b) =>
            normalizeName(a.range.name).localeCompare(normalizeName(b.range.name)) ||
            (a.range.scope ?? '').localeCompare(b.range.scope ?? '')
    )
    return out
}

// findExistingKey returns the key of the entry named `name`
// (case-insensitive) in `scope`, or null if there is none. Scans the
// map, so it also finds a sheet name stored under its bare name.
export function findExistingKey(
    doc: Y.Doc,
    name: string,
    scope: string | null
): NamedRangeKey | null {
    const normalized = normalizeName(name)
    const map = doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP)
    let found: NamedRangeKey | null = null
    map.forEach((entry, key) => {
        if (found != null) return
        const r = readNamedRange(entry)
        if (r != null && r.scope === scope && normalizeName(r.name) === normalized) found = key
    })
    return found
}

// writeNamedRange persists a NamedRange into the doc under
// namedRangeKey(name, scope), replacing the entry for that name in that
// scope. Callers must wrap this in one Y.Doc transaction (the hooks use
// LOCAL_ORIGIN), so the bridge's observer sees the move and the write
// as one change.
//
// Returns the key written. Throws if the name fails validation; the
// form layer is expected to validate first and only reach this on the
// happy path.
export function writeNamedRange(doc: Y.Doc, range: NamedRange): NamedRangeKey {
    const result = validateName(range.name)
    if (!result.ok) {
        throw new Error(`Invalid named range: ${result.reason}`)
    }
    const key = namedRangeKey(range.name, range.scope)
    const map = doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP)
    moveOtherScopeEntry(map, key, range.scope)
    const entry = new Y.Map<unknown>()
    entry.set('name', range.name.trim())
    entry.set('expression', range.expression)
    entry.set('scope', range.scope)
    if (range.comment != null && range.comment.trim() !== '') {
        entry.set('comment', range.comment.trim())
    }
    map.set(key, entry)
    return key
}

// moveOtherScopeEntry moves an entry of another scope out of `key` to
// its own scoped key. Only a sheet name stored under its bare name (a
// doc written before scoped keys) can sit there.
function moveOtherScopeEntry(map: Y.Map<Y.Map<unknown>>, key: NamedRangeKey, scope: string | null) {
    const current = readNamedRange(map.get(key))
    if (current == null || current.scope === scope) return
    const moved = new Y.Map<unknown>()
    map.get(key)?.forEach((v, k) => {
        moved.set(k, v)
    })
    map.delete(key)
    map.set(namedRangeKey(current.name, current.scope), moved)
}

// removeNamedRangeByKey removes a named range by its doc key
// (namedRangeKey: the normalized name, or `${sheetId}!name` for a sheet
// name). No-op when no entry exists. Like writeNamedRange, must run
// inside a transaction.
export function removeNamedRangeByKey(doc: Y.Doc, key: NamedRangeKey): void {
    const map = doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP)
    if (map.has(key)) map.delete(key)
}

// updateNamedRange replaces the entry at existingKey with `range`. A
// change of name or scope moves the entry to its new key. Used by the
// form layer when the user edits a name. Must run inside a transaction.
//
// Returns the key written, or null when another entry already has that
// name in that scope.
export function updateNamedRange(
    doc: Y.Doc,
    existingKey: NamedRangeKey,
    range: NamedRange
): NamedRangeKey | null {
    const taken = findExistingKey(doc, range.name, range.scope)
    if (taken != null && taken !== existingKey) return null
    // Delete the edited entry even when its key is the new key: a sheet
    // name stored under its bare name (a doc written before scoped
    // keys) has the key of the workbook name it becomes, and
    // writeNamedRange would otherwise move it aside as another name.
    doc.getMap<Y.Map<unknown>>(NAMED_RANGES_MAP).delete(existingKey)
    return writeNamedRange(doc, range)
}
