import { Platform } from 'react-native'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { GridStoreApi } from '../tinycld/calc/hooks/grid-store'
import { openCommentOnSelection } from '../tinycld/calc/hooks/use-comment-shortcut'

// On a React Native build `window` is the global object, so it exists but has no
// innerWidth or innerHeight. The toolbar's comment button calls this there.
describe('openCommentOnSelection on native', () => {
    const realOS = Platform.OS
    const hadWindow = 'window' in globalThis

    beforeEach(() => {
        Object.assign(Platform, { OS: 'ios' })
        Object.assign(globalThis, { window: globalThis })
    })

    afterEach(() => {
        Object.assign(Platform, { OS: realOS })
        if (!hadWindow) Reflect.deleteProperty(globalThis, 'window')
    })

    it('anchors the popover at a finite point in the middle of the screen', () => {
        const openCommentPopover = vi.fn()
        const store = {
            getState: () => ({
                selection: { ranges: [{ anchor: { row: 2, col: 3 } }] },
                openCommentPopover,
            }),
        } as unknown as GridStoreApi
        openCommentOnSelection(store)
        expect(openCommentPopover).toHaveBeenCalledTimes(1)
        const [row, col, x, y] = openCommentPopover.mock.calls[0]
        expect([row, col]).toEqual([2, 3])
        expect(Number.isFinite(x)).toBe(true)
        expect(Number.isFinite(y)).toBe(true)
        expect(x).toBeGreaterThan(0)
        expect(y).toBeGreaterThan(0)
    })
})
