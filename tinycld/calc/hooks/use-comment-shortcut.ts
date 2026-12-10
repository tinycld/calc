import { useEffect } from 'react'
import { Dimensions, Platform } from 'react-native'
import { primaryAnchor } from '../lib/selection-range'
import type { GridStoreApi } from './grid-store'

// Cmd/Ctrl+Alt+M opens the comment popover on the currently-selected
// cell. Web-only — physical Cmd+Alt on touch devices is rare and the
// listener attaches to the DOM window, which native runtimes do not have.
//
// Anchoring: keyboard-triggered popovers don't have a cursor, so we use
// the viewport center as a conservative fallback. The Menu component
// edge-flips so the popover stays on screen regardless. Per-cell
// screen-coords would require plumbing the body's window-rect through
// here, which is more wiring than v1 needs.
export function useCommentShortcut(store: GridStoreApi, readOnly: boolean) {
    useEffect(() => {
        if (Platform.OS !== 'web') return
        if (readOnly) return

        const onKeyDown = (e: KeyboardEvent) => {
            if (!(e.metaKey || e.ctrlKey)) return
            if (!e.altKey) return
            if (e.key !== 'm' && e.key !== 'M') return
            const state = store.getState()
            const anchor = primaryAnchor(state.selection)
            if (anchor == null) return
            // Avoid intercepting when the user is typing in the cell
            // editor or formula bar — Cmd+Alt+M during an edit should
            // belong to whatever the input wants to do (or, more
            // commonly, nothing).
            if (state.editSession != null) return
            e.preventDefault()
            openCommentOnSelection(store)
        }
        window.addEventListener('keydown', onKeyDown)
        return () => {
            window.removeEventListener('keydown', onKeyDown)
        }
    }, [store, readOnly])
}

// openCommentOnSelection opens the comment popover on the primary
// selected cell. Shared by the shortcut and the toolbar button, neither
// of which has a cursor position to anchor to.
export function openCommentOnSelection(store: GridStoreApi) {
    const anchor = primaryAnchor(store.getState().selection)
    if (anchor == null) return
    // Dimensions, not window.innerWidth: on native `window` is the global object,
    // which has no innerWidth, so the anchor would be NaN.
    const { width, height } = Dimensions.get('window')
    store.getState().openCommentPopover(anchor.row, anchor.col, width / 2, height / 2)
}
