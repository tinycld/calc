# calc

Collaborative spreadsheets for your server.

A feature package for the [tinycld](https://tinycld.org/) ecosystem.
Lives as a standalone git repo alongside the [tinycld app
shell](https://github.com/tinycld/tinycld) and other sibling feature
packages (`contacts`, `mail`, `calendar`, `drive`, `text`,
`google-takeout-import`). `@tinycld/core` is the shared runtime/UI
library, nested inside the `tinycld` shell repo at `tinycld/core/` and
imported as `@tinycld/core`.

## What it does

Stores spreadsheets as `.xlsx` files in `@tinycld/drive` and edits them
collaboratively. Workbooks open from the drive UI (calc registers an xlsx
preview + an "Open in Calc" file action) or from the dedicated
`/a/calc` index.

Editing features:

- Cell editing — type to enter, double-click to edit in place, Enter /
  Tab navigation, ⌘Z / ⌘⇧Z undo + redo backed by `Y.UndoManager`
- Formulas via **HyperFormula** running client-side, with formula-bar
  editing, autocomplete by function name, every registered HyperFormula
  function listed in **Help → Function list** (a hand-curated catalog,
  `lib/formula/function-catalog.ts`, matched to HF 3.5.0), and a
  rewrite layer that keeps cross-sheet refs and inserted/deleted rows
  and columns in sync (`lib/formula/`)
- Cell formatting — font (family / size / color), fill color, text
  styles (**bold / italic / underline / strike**), horizontal and
  vertical alignment, per-edge borders with presets, a **Format painter**
  toolbar button that stamps one cell's style onto a range
  (`FormatPainterOverlay`), and a clear-formatting shortcut (⌘\)
- Number formats — preset registry (currency, percent, decimal
  stepper, date / time) backed by `numfmt` (`lib/number-format/`)
- Structural mutations — insert / delete rows and columns, merge
  cells, column / row resize (drag the gridline; double-click a
  column gridline to auto-fit, a row gridline to reset to the
  default height), freeze panes (rows / columns / up to selection).
  Sheets: **Add sheet** on the tab bar; the tab's context menu has
  Rename, Duplicate, Delete, Move left / right, Hide and Change color;
  hidden sheets come back from the tab bar's "⋯" **Show hidden sheets**
  menu or **View → Hidden sheets**
- Copy / cut / paste with a **marching-ants cut overlay**, paste
  special (**Values only** / **Format only** in the Edit menu;
  **Formulas only** / **Transposed** via shortcut and the cell context
  menu), and TSV / HTML clipboard codecs that round-trip with Excel
  and Sheets (`lib/clipboard/`)
- **Fill handle** — drag the selected range's corner to extend a
  series; the detector (`lib/fill/detect-series.ts`) handles linear
  numeric and date patterns, month and weekday names, text with a
  numeric suffix (`Item 1`, `Item 2`), and formulas (references
  shift); anything else is copied; on web, holding shift as the drag
  STARTS extends the selection instead of filling
- **Hyperlinks** — the toolbar's **Insert link** button opens
  `LinkDialog` (an empty URL removes the link); a chip under the
  selected linked cell opens, edits or removes it. A link to
  `#Sheet2!A1` jumps inside the workbook. Links round-trip with the
  xlsx hyperlinks (`components/link/`, `server/hyperlinks.go`)
- Sort and filter — single-column sort, filter banner with
  per-column predicates (`lib/sort.ts`, `lib/filter.ts`)
- **Named ranges** — assign workbook-defined names to a cell, range,
  or constant and use them in formulas; managed from **Data → Named
  ranges** or the right-click **Define name from selection** action
  (`lib/named-ranges/`, `hooks/use-named-ranges.ts`). Names round-trip
  through the xlsx defined names: the bootstrap reads them into the
  `namedRanges` Y.Map and each save writes them back
  (`server/named_ranges.go`). These file names are not shown in the
  app, and the save keeps their name, definition, scope and hidden
  flag (`isModeledDefinedName`): built-in `_xlnm.` names, hidden
  names, names with an empty definition, external references (a `[`
  in the definition), names whose `localSheetId` points past the
  workbook's sheets, and names that fail calc's name rule
  (`validNamedRangeName`; the client's `validateName` applies the same
  rule, but it tests the first character as one UTF-16 unit, so it
  refuses a name that starts with a letter outside the Basic
  Multilingual Plane). A name made in the app with the same text and
  scope as one of them replaces it on save. The save compares the
  names it builds with the file's list, in order. It builds the
  built-in `_xlnm.` names first, then the names the app does not show
  in file order, then the app's names sorted by name (case ignored)
  and then by scope. When the names do not change and the file
  already lists them in this order, the save does not touch them. A
  file that lists them in a different order (for example, Excel sorts
  all names by name) gets its names written again in this order. A
  string-literal name in the file stays text: plain text shows as a
  constant (`Quarterly`), and text that HyperFormula would read as
  another type shows as a formula (`="100"`, `="8.5%"`, `="TRUE"`).
  Text that starts with `'`, text with a space at the start or end,
  and empty text also show as a formula (`="'abc"`, `=" x "`, `=""`).
  The save writes the same string literal again. Exception: the text
  `#CYCLE!` or `#ERROR!` shows as a plain constant, so the app shows
  an error, not text. Excel has no error literal for these two, so
  the save writes the same string literal again. A constant made in the app is written as HyperFormula
  reads it: a percent, currency amount, date or time becomes the
  number calc evaluates (8.5% → 0.085, 2024-01-15 → serial 45306), so
  a re-seed shows that number; an error constant (`#REF!`, `#N/A`,
  ...) becomes the bare error literal, and text that starts with `'`
  is written without the quote. The import does not read a name's
  Excel comment, and the save does not write the app's comment to the
  xlsx. If a file has a sheet whose part is missing, omnidoc skips it
  on import, and the sheet-scoped defined names of later sheets are
  put on the wrong doc sheet (`readNamedRanges`). The save then
  deletes the skipped sheet, because no doc sheet continues it
- **Conditional formatting** — rule-based cell highlighting
  (`lib/conditional-format/`); rules round-trip through the xlsx
  conditional-format XML on save
- **Pivot tables** — toolbar **Insert pivot table** button pre-fills
  the dialog with the current selection; rows / columns / values /
  filters fields, per-filter selections, grand-total + subtotal
  toggles. The pivot definition lives in a dedicated `pivots` Y.Map.
  Each pivot owns a dedicated output sheet; each client renders it
  from the pivot engine's output, and nothing is written into `cells`
  (`lib/pivot/`, `components/pivot/PivotGrid.tsx`)
- Per-cell **threaded comments** (`useCellComments`,
  `CommentPopover`, `CommentIndicator`) with @mentions, persisted in
  PocketBase and written to the xlsx as classic cell notes on save;
  **View → Show comments** opens core's comment drawer listing every
  thread in the workbook (`components/comments/CalcCommentDrawer.tsx`)
- **Live presence** — peer cursors, selections, and "who's editing
  this cell" through Yjs awareness
- Find and replace (`FindReplaceDialog`) — **Match case**, **Whole
  cell**, **Regex**, **In formulas** and **All sheets** (else the
  active sheet only) toggles, replace one / replace all
- CSV import (with a preview dialog so you can check the delimiter
  before committing) and CSV export, per active sheet or every sheet
  (`lib/csv/`)
- **Save version** — drive flushes the live room, then snapshots the
  stored xlsx file into a `drive_item_versions` row so a named state
  can be restored later from Drive's version history (no Yjs state is
  stored; calc registers no `versionhooks` hook)
- File actions — **New spreadsheet**, **Open**, **Make a copy**,
  **Share** (Drive's share dialog rendered inside the editor),
  **Rename**, **Move to trash**, **Details**, and a **Download**
  submenu (CSV per sheet / all sheets, PDF via drive's server-side
  `exportItem`). The Share dialog is gated on
  `capabilities.canUseFileActions` so guest / anon share-link
  visitors don't see it.
- **Templates** — any workbook named `*.tmpl.xlsx` is a template.
  **File → New from template…** (and **From template…** on the index)
  opens drive's `TemplatePickerDialog` and copies the pick into a fresh
  workbook; **File → Export as template…** saves the current workbook
  as a `.tmpl.xlsx` through the folder-picker copy flow. Naming helpers
  come from `@tinycld/drive/lib/template-naming`.
- **Print** (`lib/print/`) — dedicated render pipeline that
  paginates the active sheet for browser print on web and the iOS
  print sheet on iPad
- Landing panel (**No-File panel**) — when the workspace has no
  last-opened workbook, the rail surfaces **New sheet** / **Upload
  files** / **Recent files** / **All files**; otherwise the rail deep-links straight
  back to the most recent spreadsheet
- Anonymous share links — viewer / commentor anon visitors land
  read-only with the editor mounted; the server resolves the
  read-only flag once at connect time and the broker's write
  predicate gates every inbound frame so a stale or spoofed client
  can't write
- **Read-only enforcement** — viewer / commentor roles see the
  editor in read-only form; menus that would mutate the workbook
  disable as a group rather than per-item

Calc depends on `@tinycld/drive` — the drive_item record is the
spreadsheet's identity, the drive share rules govern who can open the
room, and the xlsx blob attached to the drive_item is the source of
truth that survives across sessions.

## Automation rules

Calc contributes one trigger and one action to the ecosystem-wide
automation-rule engine:

- **`calc:comment-added`** — "A comment is added to a spreadsheet",
  fired on `calc_comments` create. Exposed fields: `body`,
  `author_name`, `drive_item`, `sheet_id`, `row`, `col`.

Because sheet comments anchor to a cell, rules can filter by sheet, row
and column as well as by text and author — enough to watch one region
of a model (an assumptions block, say) and ignore the rest. Note there
is **no `quoted_text` field**, unlike text's trigger: a sheet comment
anchors to a cell rather than to a passage.

The ownership design matches text's. The trigger declares no
`ownerField`; `calc/server/automation.go` registers a participant owner
resolver that delegates to core's `driveshare.ParticipantIDs`, so the
rule fires for every participant on the spreadsheet rather than only
for the commenter.

- **`calc:append-row`** — "Add a row to a spreadsheet", a native action.
  Params: `workbook` (relation to `drive_items`, limited to spreadsheets
  by `relationMatch`; the picker can make a new `.xlsx` owned by the
  rule's owner) and `sheet` (text; empty means the first visible,
  non-pivot sheet).

The action writes the trigger's row (`automation.TriggerRow`: its
exposed fields, then a web form's answers) below the last row that holds
a value. Each value goes under the row-1 header with the same text
(trimmed, case-blind); a label with no header gets a new header column
after the last one, so an empty sheet gets a header row on the first
run. Repeated labels get a ` (2)`, ` (3)` … suffix. Values are never
formulas: a leading `=` is written as text. A per-workbook lock keeps
two runs from picking the same row. When the workbook's room is open,
the row goes into the live Y.Doc and only that update is published to
the editors; the room's save schedule writes it to the xlsx. When it is
closed, the row is written to the stored file inside
`realtime.WriteItem` through the same `SaveRoom` a room uses.

`server/automation.go` registers a relation authorizer on the
`workbook` param: the item must be a spreadsheet (not a folder,
xlsx MIME type) and the rule's owner must pass
`driveshare.CheckWrite`. This also covers an owner who lost write
access after the rule was saved.

The catalog is declared with `automation: { definitions: 'automation' }`
in `manifest.ts` plus a `"./automation"` entry in the `package.json`
exports map; the definitions live in `tinycld/calc/automation.ts`, the
Go-side registration in `server/automation.go`, and the row writer in
`server/append_row.go` / `server/append_row_write.go`. The in-app help
topic is `help/rules.md`.

Docs: [Automation rules](https://tinycld.org/docs/automation-rules)
(users) · [Automation anatomy](https://tinycld.org/docs/anatomy/automation)
(package authors).

## Platform support

| Feature                              | Web | iPad |
|--------------------------------------|-----|------|
| Open / view spreadsheets             | ✅  | ✅   |
| Edit cells (tap, soft keyboard)      | ✅  | ✅   |
| Drag-select a range                  | ✅  | ✅   |
| Extend selection                     | shift+click / shift+arrow | drag corner handles |
| Fill handle (drag corner to autofill)| ✅  | ✅   |
| Context menus                        | right-click | long-press |
| Keyboard shortcuts                   | ✅  | external keyboard only |
| CSV export                           | browser download | iOS share sheet |
| Print                                | browser print | iOS print sheet |
| Realtime collaboration               | ✅  | ✅   |
| Find/replace                         | ✅  | ✅   |
| Sort / filter                        | ✅  | ✅   |
| Conditional formatting               | ✅  | ✅   |
| Pivot tables                         | ✅  | ✅   |
| Disjoint selection (⌘-click)         | ✅  | n/a (no modifier key) |
| Shift-at-drag-start extend (fill handle) | ✅  | n/a (drag the selection's corner handles) |
| Marching-ants cut animation          | ✅  | static dashed border |

iPhone (small screens) is not supported yet. Android has no testing surface
today.

For manual iPad release-gating, see `tinycld/calc/tests/manual/ipad-smoke.md`.

## Menus

A Sheets-style menubar sits above the toolbar:

- **File** — New spreadsheet, New from template… (shown only when a
  `.tmpl.xlsx` exists in Drive), Open, Import, Make a copy (a name
  prompt, then drive's `CopyToFolderDialog` folder picker, mounted in
  `screens/[id].tsx`; on confirm it clones the workbook's xlsx blob into
  a new drive_items row and opens it), Export
  as template… (hidden when the workbook already is one), Share
  (Drive's share dialog rendered directly inside the editor — gated on
  EditorMount `capabilities.canUseFileActions` so guest/anon share-link
  visitors don't see it), Save version (flushes the room, then snapshots
  the stored xlsx for later restore from Drive's version history),
  Automatically version while editing (a check item, shown only to
  users who can write the workbook; drive's `useAutoVersions` stores the
  choice, and the org default applies until one is set), a
  **Download** submenu (Download as CSV — current sheet / all sheets —
  and Download as PDF, which calls drive's server-side `exportItem`),
  Rename, Move to trash, Details, Print (⌘P). The Download submenu is
  wired to accept an optional XLSX download handler (`onDownloadXlsx`
  on `FileMenu` / `Toolbar`), but no caller currently provides one —
  the "Download as XLSX" item is conditionally hidden until that
  handler is connected. Round-tripping the doc back to xlsx happens
  server-side on every save, so the bits for an XLSX download already
  exist on `drive_items.file`; wiring is the missing piece.
- **Edit** — Undo, Redo, Cut, Copy, Paste, Paste special (Values only,
  Format only — Formulas only and Transposed are reachable by shortcut
  and from the cell context menu), Find and replace (⌘⇧H).
- **View** — Freeze (rows / columns / up to selection / Unfreeze), Show →
  Gridlines (a check item that hides or shows the active sheet's
  gridlines; stored as the sheet's `hideGridLines`), Show
  comments (opens the workbook-wide comment drawer), Hidden sheets
  (re-show a hidden tab).
- **Format** — Number (preset registry), Text (Bold / Italic / Underline /
  Strikethrough with active-state check), Alignment (Left / Center / Right),
  Font size, Merge cells (submenu: Merge all / Merge horizontally / Merge
  vertically / Unmerge), Conditional formatting, Clear formatting (⌘\\).
- **Data** — Sort range, Create / Remove filter, Named ranges. (Pivot
  tables are created from a toolbar button, not the Data menu.)
- **Help** — Search help (⌘/), Keyboard shortcuts, Function list (the
  curated catalog of HyperFormula functions), Browse calc help (opens the package's
  topic index), Report an issue (opens a pre-filled GitHub issue for
  the manifest's `repository.url`; hidden when the package declares
  none).

The toolbar (`components/Toolbar.tsx`) is built on core's
`ResponsiveToolbar`: each control is declared once as a `ToolbarItem`
with both an in-row element and an `overflow` row, and whatever does
not fit the current width folds into a trailing **More** menu (the
pickers become submenus there). It carries the core formatting
controls (Undo/Redo, Format painter, number format, currency / percent
/ decimal stepper, font family, font size, bold / italic / underline /
strike, text color, fill color, borders, horizontal and vertical
alignment, insert link, insert comment, find), plus an
"Insert pivot table" button (`usePivotInsert` from
`components/pivot/PivotInsertButton.tsx`) that opens the new-pivot
dialog pre-filled with the current selection and active sheet — the
dialog is hoisted out of the button so it stays mounted while the
button is folded away. Sort, filter, merge, freeze, download, and print
are menu-only.

## Architecture

```
┌──────────────────────────────────────────────────────────────────────┐
│  Client (React Native / web)                                         │
│                                                                      │
│   Grid / Toolbar / FormulaBar / SheetTabs / CommentPopover           │
│                       │                                              │
│                       ▼                                              │
│   hooks/use-y-cell  use-y-sheets  use-grid-store  use-realtime       │
│                       │                                              │
│                       ▼                                              │
│   Y.Doc  (sheets Y.Map, cells Y.Map, awareness, undo manager)        │
│                       │                                              │
│                       │  HyperFormula bridge mirrors formulas        │
│                       │  in/out of the doc (FORMULA_ORIGIN)          │
│                       │                                              │
│                       ▼                                              │
│   @tinycld/core useRealtimeRoom  ── WebSocket ──┐                    │
└─────────────────────────────────────────────────┼────────────────────┘
                                                  │
┌─────────────────────────────────────────────────┼────────────────────┐
│  Server (Go, PocketBase + tinycld.org/core)     │                    │
│                                                 ▼                    │
│   core/realtime  broker  (roomKind "calc")                           │
│                       │                                              │
│                       ▼                                              │
│   calc Runtime  (per-room server-side ycrdt.Doc; same shape as TS)   │
│        │   ▲                                                         │
│        │   │  bootstrapHook: on first open, parse xlsx blob and      │
│        │   │  stamp sheets + cells into the doc BEFORE SyncReply     │
│        │   │  ┌────────────────────────────────────────────────┐     │
│        │   └──┤ drive_items.file  (xlsx blob in PocketBase)     │    │
│        │      └────────────────────────────────────────────────┘     │
│        ▼                                                             │
│   SaveCoordinator  (debounce 3s, ceiling 15s, final ≤30s)            │
│        │                                                             │
│        ▼                                                             │
│   persist.SaveRoom: base xlsx (the last save's bytes, else the       │
│                     stored file) → snapshot ycrdt.Doc →              │
│                     overlay (sheets + sheet facts, row/col sizes,    │
│                     row styles, cells, formulas, links, comments,    │
│                     conditional formats, pivots) →                   │
│                     write via pkg/xlsx edit → save drive_items.file  │
│                     + preview hashes; stash the preview payload      │
└──────────────────────────────────────────────────────────────────────┘
```

### Y.Doc as the shared format

The wire format and the in-memory format are the same: a Yjs document with
four top-level `Y.Map`s — `sheets`, `cells`, `pivots` and `namedRanges` —
mirrored byte-for-byte on the client (yjs) and the server
(`github.com/skyterra/y-crdt`). A fifth map, `workbook`, is written only
by the server bootstrap.

**`sheets`** — keyed by stable sheet id (`sheet1`, `sheet2`, …). Each value
is a `Y.Map` with:

- `name: string`
- `position: number` — render order
- `rowCount`, `colCount: number` — extent, written back to xlsx
  `<dimension>` (unioned with the original, never shrunk)
- `colWidths?: Record<number, number>`, `rowHeights?: Record<number, number>`
  — sparse pixel overrides; `0` means hidden
- `rowStyles?: Record<number, CellStyle>` — sparse row-level styling
- `color?: string` — optional tab color, e.g. `"#FF0000"`; written back
  to the xlsx tab color attribute
- `hidden?: boolean` — when `true` the sheet is filtered out of the tab
  bar and exposed through the View menu's "Hidden sheets" submenu and
  the tab bar's "⋯" **Show hidden sheets** menu (`SheetTabs.tsx`)
- `frozenRows?`, `frozenCols?: number` — freeze panes (xlsx `<pane>`)
- `hideGridLines?: boolean` — `true` when the sheet draws no gridlines
  (xlsx `showGridLines="0"`)
- `filterView?: Y.Map` — the filter range and per-column criteria
  (`FILTER_VIEW_KEY` in `lib/filter.ts`, `server/filter_view.go`);
  written back as the sheet's xlsx `autoFilter`
- `merges?: Y.Map` — merged ranges, keyed `${anchorRow}:${anchorCol}`,
  each a `{ rowSpan, colSpan }` map (`MERGES_KEY` in
  `lib/y-doc-bootstrap.ts`)
- `conditionalFormats?: Y.Array` — the sheet's conditional-format rules
  (`CONDITIONAL_FORMATS_KEY` in `lib/conditional-format/y-binding.ts`)
- `defaultRowHeight?`, `defaultColWidth?: number` — the sheet's own
  default sizes from the xlsx `sheetFormatPr`, in CSS px; a row or
  column with no stored size takes these, else the app default
  (`lib/dimensions.ts`)
- `pivotId?: string` — marks a pivot's output sheet; the value is the
  pivot id (`PIVOT_SHEET_KEY` in `lib/pivot/keys.ts`)

**`cells`** — keyed by `${sheetId}:${row}:${col}` (see
`lib/y-cell-key.ts` and `parseCellKey` in `server/runtime.go`). Each value
is a `Y.Map` per cell:

- `kind: 'string' | 'number' | 'boolean' | 'date' | 'formula'` — semantic
  type, distinct from `typeof raw` so an ISO date string and literal text
  remain distinguishable
- `raw: string | number | boolean | null` — Yjs-serializable scalar (no
  `Date` — dates are ISO strings)
- `display: string` — cached `formatCell(kind, raw, formula, numFmt)` so
  non-formatter readers (server serializer, alternate clients) render
  identically without re-running the formatter
- `formula?: string` — present only for `kind === 'formula'`
- `style?: Y.Map` — nested `font` / `fill` / `alignment` / `borders` group
  maps plus scalar `numFmt`. Absent groups and absent keys mean
  "untracked" — the serializer leaves the source xlsx attribute alone
- `link?: string` — the cell's hyperlink: a URL, or `#` + a location
  inside the workbook (`LINK_KEY`, `server/hyperlinks.go`)

**`pivots`** — keyed by stable pivot id. Each value is a `Y.Map`
encoding a `PivotDefinition` (see `lib/workbook-types.ts`): `sourceRange`,
`targetSheetName`, `rows` / `cols` / `values` / `filters` field arrays,
per-filter `filterSelections`, grand-total and subtotal toggles,
optional `styleName`, and optional `cacheFields` (the imported xlsx
pivot cache's field names; `CACHE_FIELDS_KEY`, absent on pivots made in
the app or whose source range changed). The pivot Y.Map is the only
stored state: the target sheet carries `pivotId`, and the grid renders it from the
engine output (`hooks/use-pivot-for-sheet.ts`,
`hooks/use-rendered-pivot.ts`, `components/pivot/PivotGrid.tsx`),
recomputed on each client. Nothing is written into `cells`, and on
save the target sheet is written empty (see `docs/pivot.md`). Server-side
`server/pivot.go` round-trips definitions through omnidoc
`pkg/xlsx`'s pivot-table parts; client-side keys live in `lib/pivot/keys.ts`
(`PIVOTS_MAP`, `PIVOT_SHEET_KEY`).

**`workbook`** — workbook-wide facts that belong to no one sheet
(`WORKBOOK_MAP` in `lib/workbook-default-font.ts`, `workbookMapName` in
`server/bootstrap.go`). The server bootstrap writes:

- `defaultFont?: Y.Map { name, size }` — the xlsx "Normal" style font,
  size in points; every cell without its own font name or size draws in
  it (`readWorkbookDefaultFont`, `hooks/use-workbook-default-font.ts`)
- `sheetFactsSeeded: boolean` — marks a doc whose bootstrap seeded the
  sheet facts (gridlines, filter views, hyperlinks, hidden rows and
  columns) from the file; only such a doc is authoritative for them on
  save
- `definedNamesSeeded: boolean` — marks a doc whose bootstrap seeded
  `namedRanges` from the xlsx defined names; only such a doc owns the
  file's names on save (a name deleted in the app is removed from the
  file). An older doc keeps the file's names and adds its own

**`namedRanges`** — keyed by `namedRangeKey` (`lib/named-ranges/y-binding.ts`,
mirrored in `server/named_ranges.go`): the lower-cased name for a
workbook name, `${sheetId}!${lower-cased name}` for a sheet name, so a
workbook name and a sheet name with the same text are two entries. A doc
written before scoped keys holds a sheet name under its bare lower-cased
name; readers take the scope from the entry, and `writeNamedRange` moves
such an entry when a workbook name needs its key. Each value is a `Y.Map` `{ name, expression,
scope, comment? }`: `expression` is HyperFormula raw content
(`=Sheet1!$A$1:$A$10`, `=0.085`, or a plain constant), and `scope` is a
sheet id or `null` for a workbook-global name. The server converts to
and from the xlsx defined names in `server/named_ranges.go`.

`BootstrapYDocFromWorkbook` in `server/bootstrap.go` is the only
bootstrap. The client never parses xlsx or seeds a doc — when a room
opens, the server has already stamped the doc and the first `SyncReply`
carries populated state. TS unit tests seed docs with
`tests/_server-doc.ts`, which `tests/server-doc-shape.test.ts` holds to
the doc the Go bootstrap writes for
`server/testdata/server-doc-shape/model.json`.

The `style` `Y.Map` shape is intentionally additive: a new attribute
lands as one field in TS `CellStyle`, one field in Go `CellStyle`, one
reader in `server/style_map.go::styleToCellStyle` (the xlsx→`CellStyle`
mapping bootstrap runs via `readRowStyles`), and one writer in
`server/style_map.go::cellStyleToPatch` (which `persist.go` passes to
`PatchCellStyle`). Nothing in
between needs to change.

### Realtime room lifecycle

Calc registers itself as a `realtime.RoomKind` named `"calc"` (see
`server/realtime_authorize.go`). For each `drive_item.id` clients reach
via `useRealtimeRoom({ roomKind: 'calc', roomID: driveItemID, … })`:

1. **Authorize** — `driveshare.CheckRead` admits the item's creator and
   anyone with a `drive_shares` row for it, and refuses suspended users.
   Anonymous share-link visitors are admitted through a separate
   `AuthorizeShare` path.
2. **Open** — the broker decides where the document comes from. A
   document whose room emptied within the last 30 minutes is still in
   memory (parked) and is reused as is. Otherwise, if a checkpoint is
   stored for the room and its fingerprint still matches the stored
   file, the Y.Doc is rebuilt from that state. Only when neither exists
   does `Runtime.Seed` run the bootstrap hook: load `drive_items.file`,
   parse the xlsx with omnidoc `pkg/xlsx`, and seed the `Y.Doc` via
   `BootstrapYDocFromWorkbook` — all before the broker sends
   `SyncReply`. An item with no file or a zero-byte file yields an
   empty doc. Its first `SaveRoom` starts from the embedded `blank.xlsx`
   (the same workbook `blankfile.Register` attaches to a file-less
   create), so the save writes a valid xlsx.
3. **Updates** — every accepted `MsgDocUpdate` is folded into the
   server's doc via `ycrdt.ApplyUpdate`, then fanned out to other peers.
   Nothing is written per edit.
4. **Save** — the `SaveCoordinator` watches doc updates and triggers
   `SaveRoom` on a 3-second debounce or a 15-second ceiling. A failed
   flush retries with exponential backoff (1s, 2s, 4s, 8s, 16s, 30s cap).
   When the last client leaves, a final flush starts at once if the doc
   has unsaved changes; it has 30 seconds to finish, and a failure is
   logged, not retried. While the server is read-only
   a save is deferred, not failed.
5. **Park and checkpoint** — when the last client leaves, the broker
   keeps the Y.Doc in memory and reuses it on a reopen within
   `realtime.ParkIdle` (30 min). It stores the full state, the document's
   epoch and the stored file's name in `realtime_doc_checkpoints` when it
   evicts the parked document, when read-only mode begins, at drain and
   at terminate; the next open from that row is the same document.

The room opts in with `EditCheckpoints: true`: the broker records who
edits and fires a core `editcheckpoint` after an idle period and when the
last client leaves. Drive listens on it to make the automatic versions
that **File → Automatically version while editing** turns on.

`SaveRoom` takes as its base the previous save's output, which the room's
handle still holds; it reads the xlsx bytes off `drive_items` only when
the record names a blob this room did not write (the first save, or an
external write). It then snapshots the
server-side `Y.Doc` (`Snapshot()` walks the `sheets`, `cells` and
`pivots` maps into Go structs and reads `sheetFactsSeeded` from the
`workbook` map), and applies the snapshot on top of the original
workbook via omnidoc `pkg/xlsx` — a preservation-first overlay
editor that patches only what the doc tracks (renaming, appending and
reordering sheets; growing dimensions; row/column sizes, hidden rows
and columns, and row styles; merges, freeze panes, tab color,
gridlines and the autoFilter; sheet visibility; each cell's formula or
value and style; hyperlinks; classic xlsx cell notes for the threaded
comments; conditional formats, replaced per sheet; and pivot tables,
rebuilt last) and leaves every untracked part of
the source file byte-intact. The resulting bytes replace
`drive_items.file`; PocketBase renames the on-disk blob to a fresh
hash so the prior version isn't overwritten in place. The same save
sets `thumb_region_hash` and `index_hash` on the row (hashes of the
top-left preview grid and of all cell text) and stashes a preview
payload (plaintext + grid page model) with `previewqueue.Stash`; drive's
save hook uses them to skip thumbnail and search-index regeneration when
neither changed.

### Why the document identity matters

A Y.Doc rebuilt from the xlsx is a new incarnation: y-crdt mints a fresh
clientID and the seed order is not stable, so every item gets a new
identity even though the cells are the same. A client that still holds the
previous incarnation then duplicates the content when it merges, and its
unsent edits reference items the server never had. The parked document
and the checkpoint keep the identities. The epoch names the incarnation:
the broker puts it in every `MsgServerHello`, and core's `useRealtimeRoom`
discards the local doc only when the epoch it synced under changes.

The fingerprint is the stored file's name. Every save writes the file
under a fresh random suffix, so an upload or any other replacement changes
it, and the broker then re-seeds from the new file.

A cascade hook in `realtime_authorize.go` calls `realtime.DropRoom` when a
`drive_items` record is deleted, so a deleted workbook's parked Y.Doc and
checkpoint row don't linger.

Worst-case durability window: the xlsx blob in `drive_items.file` lags by
up to `DefaultCeilingInterval` (15s) of continuous editing. Every graceful
stop stores the document first and loses nothing; a hard crash loses at
most that window, and the next open re-seeds from the xlsx under a new
epoch.

### Why server-side bootstrap

Bootstrap happens server-side (not client-side) so the wire shape clients
see is canonical regardless of join order — there is no "first joiner
parses xlsx, everyone else syncs from peer" race, and a peer dropping
mid-edit doesn't strand the next joiner with stale state. The client
package has no xlsx parser at all; omnidoc `pkg/xlsx` is a Go-only
dependency. (`excelize` remains in `server/go.mod` as a test-only
dependency — `parity_oracle_test.go` and the other `*_test.go` files use
it as an independent oracle for the read and write paths; no non-test
file imports it.)

### Formula evaluation

HyperFormula runs client-side only. The `FormulaBridge`
(`lib/formula/bridge.ts`) mirrors the `Y.Doc`'s cells into HF on bootstrap,
attaches a `valuesUpdated` listener, and writes cached scalars back into
each formula cell's `raw` tagged with `FORMULA_ORIGIN`. The `observeDeep`
callback short-circuits on that origin so HF never re-receives its own
outputs. The server stores the cached scalar in `raw` but does no
evaluation of its own — the formula text is the source of truth and any
client recomputes from there.

### Comments

Comments are not in the `Y.Doc`. They live in a regular PocketBase
collection, `calc_comments` (see `pb-migrations/`), one row per thread
root or reply. The grid subscribes via `useCellComments`, which wraps
`useLiveQuery`; mutations go through `useCommentMutations`, which
writes the `calc_comments` collection directly (`.insert` / `.update` /
`.delete`).
An @mention in a comment also writes a row to the shared
`comment_mentions` collection; `use-mention-suggestions.ts` supplies the
picker's candidates through core's `useMentionCandidates`. When a user is
offboarded, `server/register.go` lets core reassign their
`calc_comments.author` (`offboard.RegisterReassignable`). On save,
`SaveRoom` snapshots the threads and writes them into the xlsx as
classic cell notes (one-way: app → xlsx; external editor notes are
overwritten).

### Server package layout

```
server/
    register.go               Register(app) — OAuth scopes, offboard
                              reassignment of calc_comments.author,
                              automation, blankfile.Register, realtime + API
    oauth_scopes.go           oauth.RegisterPackage input: calc:read / calc:write
                              scopes governing the calc_comments collection
    automation.go             calc:comment-added participant owner resolver;
                              calc:append-row action + its workbook
                              authorizer (see Automation rules)
    append_row.go             appendRowToDoc — header matching, new header
                              columns, typed cells for one appended row
    append_row_write.go       AppendRow — per-workbook lock; live-room doc
                              update or stored-file write via SaveRoom
    realtime_authorize.go     RoomKind "calc"; drive_shares-based access;
                              SaveCoordinator + checkpoint wiring;
                              EditCheckpoints opt-in; cascade drop
    runtime.go                per-room ycrdt.Doc registry; Snapshot()
    bootstrap.go              ReadWorkbookFromXLSX, BootstrapYDocFromWorkbook
    bootstrap_hook.go         production bootstrap closure (load drive_items file)
    save_coordinator.go       calc-side flush wrapper around core's SaveCoordinator
    persist.go                SaveRoom — Y.Doc snapshot overlaid onto the
                              source xlsx via omnidoc pkg/xlsx (a
                              preservation-first editor: untracked parts
                              of the file pass through byte-intact);
                              preview hashes + previewqueue payload
    comments.go               CommentRow loader; classic xlsx cell-note writer
    snapshot.go               Go-side YDocSnapshot / SheetMeta / CellEntry shapes
    filter_view.go            filter view ⇄ xlsx autoFilter (read, Y.Map
                              encode / decode, write-back)
    hyperlinks.go             cell links ⇄ xlsx hyperlinks (URL, or
                              "#" + in-workbook location)
    named_ranges.go           named ranges ⇄ xlsx defined names (bootstrap
                              read, Y.Map encode / decode, write-back;
                              names the app does not show pass through)
    named_range_constants.go  reads a named-range constant as HyperFormula
                              does (number, percent, currency, date, time,
                              error), so the save writes that value
    numfmt_date.go            isDateNumFmt — which number formats draw a
                              date or time, so save shifts those values back
    blank.xlsx                embedded blank workbook (blankfile.Register)
    pivot.go                  PivotDefinitionDTO + pkg/xlsx pivot-table
                              reader/writer
    conditional_format.go     conditional formatting round-trip with
                              pkg/xlsx; rule kinds outside the modelled
                              subset pass through as verbatim <cfRule> XML
    legacy_cf.go              converts pre-migration excelize-JSON opaque
                              CF blobs persisted in old Y.Docs into rule XML
    style_attribute_registry.go  single source of truth for every CellStyle
                                 leaf attribute (canaries, probes, extractors)
    style_map.go              hand-written CellStyle ⇄ xlsx.Style /
                              xlsx.StylePatch mappers (read, patch-write,
                              and dxf builds)
    indexed_palette.go        resolves legacy indexed (64-color palette)
                              style colors to hex on the read path
    render/                   content-only HTML renderer for one workbook
                              (RenderHTML); sanitized by core/render
    render_shim.go            WorkbookModel → render.Workbook conversion,
                              so render/ never imports calc's wire types
    api.go                    GET /api/calc/render/{id} (thumbnail / file preview)
    parity_oracle_test.go     excelize-as-oracle parity suite (excelize is
                              a test-only dependency; no non-test file
                              imports it)
```

Go module: `tinycld.org/packages/calc`. Imports `tinycld.org/core/realtime`
through the `replace` directive in `server/go.work`, which the app shell
generates (`tinycld/scripts/gen-server.ts`) and git ignores. `server/go.mod`
pins `tinycld.org/core` at the placeholder `v0.0.0`.

### Client package layout

The tree below is a map, not an inventory — `ls tinycld/calc/<dir>` is
the source of truth.

```
manifest.ts            package manifest (slug, nav, provider, server, cli, deps) — repo root
tinycld/calc/
    provider.tsx       registers CalcPreview for xlsx mime + drive actions, and
                       the share editor (registerShareEditor) for share-link visitors
    collections.ts     calc_comments pbtsdb registration
    types.ts           CalcSchema (for MergedSchema) + CalcComments row shape
    automation.ts      automation catalog: calc:comment-added trigger,
                       calc:append-row action
    seed.ts            sample data (loads assets/team-scorecard.xlsx)
    assets/            blank.xlsx, team-scorecard.xlsx (seed + parity fixtures)
    tests/manual/      ipad-smoke.md (manual iPad release gate)
    screens/
        _layout.tsx
        index.tsx      No-File panel ("new sheet", upload, browse Drive Recent / All), template picker, CSV import
        [id].tsx       editor — opens room, mounts MenuBar + Toolbar + Grid + SheetTabs
    components/
        Grid.tsx, Toolbar.tsx, FormulaBar, FormulaSuggestionList, NameBox,
        SheetTabs, CalcPreview (+ preview-css), CsvImportDialog,
        FindReplaceDialog, PrintDialog, SelectionStatusBanner, SortStatusBanner
        grid/              Body, Cell, CellContextMenu, HeaderContextMenu,
                           HandleContextMenu, ColumnHeader, RowHeader, CornerCell,
                           CommentPopover, CommentIndicator, CommentsContext,
                           CutMarchingAntsOverlay, FormatPainterOverlay,
                           FindMatchOverlay, SelectionEdgeHandles, SortDialog,
                           FilterButton, FilterColumnDialog, GridCanvasTheme,
                           overlays; helpers: constants, filter-column-schema,
                           resize-actions, selection-edge-handles-math,
                           style-helpers, subscribe-awareness
        menubar/           MenuBar.tsx, FileMenu, EditMenu, ViewMenu, FormatMenu,
                           DataMenu, HelpMenu, SaveVersionDialog
        toolbar/           ToolbarButton, FontSizeStepper + the picker menus
                           (number format, font family, text/fill color,
                           borders, horizontal / vertical align); each exports
                           both a control and a `*Rows` overflow view;
                           ColorPickerMenu is the shared color picker of the
                           text/fill color and borders menus
        link/              LinkDialog (add / edit / remove a cell link),
                           LinkChipOverlay (chip under a linked cell),
                           link-url-schema
        comments/          CalcCommentDrawer (View → Show comments)
        conditional-format/  ConditionalFormatPanel, RuleEditor, RuleListRow,
                           ConditionTypePicker, StylePicker, rule-schema
        named-ranges/      NamedRangesDialog, NamedRangesList, NamedRangeForm,
                           named-range-schema
        pivot/             NewPivotDialog, PivotInsertButton (usePivotInsert),
                           PivotSidePanel, PivotGrid, PivotBanner,
                           PivotEmptyState, FieldList, FieldSlot, field rows;
                           helpers: field-row-helpers, new-pivot-dialog-helpers,
                           pivot-banner-lines, pivot-grid-view-state,
                           pivot-side-panel-helpers
        print/             PrintScopeFields, PrintPageFields, PrintLayoutFields
        sheet-tabs/        SheetTabContextMenu, RenameSheetInput
        dialogs/           display-keys
        icons/             Border* icons, PivotTableIcon
    hooks/
        use-realtime.ts            calc-flavored useRealtimeRoom
        use-workbook-context.tsx   provider with doc + awareness
        use-y-cell.ts              read/write a single cell with origin tagging
        use-y-sheets.ts            sheets + sparse dim/style overrides
        use-sheet-actions.ts       add / rename / duplicate / delete / reorder / hide sheets
        use-sheet-tabs-store.ts    tab-bar UI state
        grid-store.ts, use-grid-store.tsx   zustand store for grid UI state
        grid/                      one hook per Grid concern: toolbar actions +
                                   toggles, format controls, formula bar,
                                   freeze, filter, gridlines toggle, print
                                   dialog, CSV download, viewport, column/row
                                   resize, suggestions, ref-drag, grid store
                                   instance (use-grid-store-instance.ts)
        find/                      find store + actions (FindReplaceDialog)
        use-formula-bridge.ts      mounts FormulaBridge to the doc
        use-formula-function-names.ts
        use-cell-comments.ts       live calc_comments per workbook
        use-comment-mutations.ts   insert / update / delete / resolve threads
        use-comment-shortcut.ts, use-mention-suggestions.ts
        use-presence.ts            awareness selection/editing
        use-undo-manager.ts        Y.UndoManager scoped to cells + sheets + names
        use-clipboard.ts           copy/cut/paste (web + native adapters)
        use-column-resize.ts, use-row-resize.ts
        use-calc-shortcuts.ts      shortcut registry + docs for Help → Keyboard shortcuts
        use-clear-formatting.ts    wipe cell styles in a range (⌘\)
        use-cell-merge.ts          merge all / horizontal / vertical / unmerge
        use-borders-picker-store.ts
        use-conditional-style.ts, use-sheet-conditional-formats.ts
        use-filter-view.ts, use-reactive-filter.ts
        use-named-ranges.ts        name manager bindings
        use-pivots.ts, use-pivot-for-sheet.ts, use-rendered-pivot.ts
        use-print-dialog.tsx
        use-workbook-file-actions.ts  rename / trash / copy / export-as-template / details
        use-workbook-default-font.ts  the workbook map's default font
        use-filled-cells.ts        filled-cell set for text overflow
    lib/
        workbook-types.ts          CellKind, CellStyle, formatCell, PivotDefinition
        y-doc-bootstrap.ts         SHEETS_MAP / CELLS_MAP / PIVOTS_MAP / NAMED_RANGES_MAP / cell readers
        y-cell-key.ts              ${sheet}:${row}:${col} keying
        cell-key-action.ts         cell-key-derived selection helpers
        cell-input.ts              parse a typed cell value into kind + raw
        structural-mutations.ts    insert/delete row/col (in a Y.Doc transaction)
        sort.ts, filter.ts, merge.ts, selection-range.ts
        pluralize.ts
        cell-edit-text.ts          text the cell editor / formula bar starts with
        caret-at-x.ts, caret-from-press.ts   caret under the click on edit
        text-overflow.ts           how far text runs into empty neighbors
        font-family.ts             font list + CSS fallbacks per family
        link-target.ts             in-workbook link → name-box address
        scroll-into-view.ts        scroll offsets to bring a cell into view
        workbook-default-font.ts   WORKBOOK_MAP + default-font reader
        formula/
            bridge.ts              HyperFormula ↔ Y.Doc mirror
            rewrite-on-structural-mutation.ts
            normalize.ts, origins.ts, autocomplete.ts, cell-ref-insertion.ts,
            function-names.ts, function-catalog.ts, hyperformula-config.ts,
            hyperformula-license.ts
        clipboard/                 web + native adapters, TSV/HTML codecs,
                                   formula rewriting on paste
        fill/                      detect-series.ts + apply-fill.ts (fill handle)
        number-format/             presets, formatter, decimal stepper
        named-ranges/              types, Y.Map binding, sheet-prefix, lifecycle
        pivot/                     PivotDefinition writer, aggregate + render,
                                   range parser, Y.Map binding
        conditional-format/        rule model, evaluator, range index, Y.Map binding
        csv/                       CSV decode/encode, import store, per-platform download
        print/                     print-rendering pipeline (web + iOS)
        stores/                    zustand stores: conditional-format panel,
                                   named-ranges dialog, pivot panel,
                                   pending sheet selection
        sheet-styles.ts, dimensions.ts, border-presets.ts, cell-style-render.ts
        grid-colors.ts, render-class-styles.ts
        comments.ts                comment thread grouping
        open-in-calc-action.tsx, open-in-calc-drive-action.tsx
```

There is no client-side blank-workbook generator: the index screen calls
drive's `useCreateBlankDriveItem`, and `server/register.go` registers
the embedded `server/blank.xlsx` with core's `blankfile.Register` so the
server attaches it to a file-less create. The client never parses or
builds xlsx (see "Why server-side bootstrap").

## Command line

Calc contributes exactly one command group to the `tinycld` binary:

```sh
tinycld calc comments <path>            # list a workbook's threads
tinycld calc comments <path> --add "Where does this rate come from?" --cell B7 --sheet sheet1
tinycld calc comments <path> --add "Q3 tab" --cell B7 --sheet sheet3
tinycld calc comments <path> --add "Agreed" --reply-to <id>
tinycld calc comments <path> --resolve <id>
tinycld calc comments <path> --reopen <id>
tinycld calc comments <path> --all      # include resolved threads
```

`comment` is accepted as an alias. The commands need the `calc:read`
and `calc:write` OAuth scopes, which `server/oauth_scopes.go` defines and
`registerShared` in `server/register.go` registers;
the CLI asks for every scope the server supports at login. A new root comment requires both
`--cell` (A1 notation, converted at the CLI edge to the **one-based**
`row` / `col` the collection stores — `min: 1`, so A1 is `1,1`) and
`--sheet` (the sheet **id**, `sheet1` / `sheet2` / …, not its display
name). A `--reply-to` reply inherits its thread's anchor and rejects
`--cell` / `--sheet`. `cli/cell.go` documents why the conversion must
not subtract one.

There is deliberately **no `calc new` command.** Workbooks *are*
`drive_items`, so `tinycld drive put` / `cat` / `get` / `rm` already
create, read, download and delete them; and a Yjs CRDT body has no safe
shell write representation. That is why the command line exposes
comments only.

The `tinycld` binary is a Go CLI the server cross-compiles containing
exactly its installed package set; users download it from **Settings →
About**. This package's group is sourced from `cli/` and
declared by a `cli` manifest block naming the Go module. The OAuth
scopes above are not on the manifest: `server/oauth_scopes.go`
defines them (and the `calc_comments` collection they govern), and
`registerShared` in `server/register.go` registers them with core via
`oauth.RegisterPackage`. The in-app help topic is
`help/command-line.md`.

Docs: [Command line tool](https://tinycld.org/docs/command-line-tool) ·
[CLI reference](https://tinycld.org/docs/reference/cli-reference).

## Development

```sh
# Assemble a workspace with this package + its dependency (drive).
# Bootstrap does not resolve manifest dependencies: name drive yourself.
mkdir ~/code/tinycld && cd ~/code/tinycld
npx @tinycld/bootstrap@latest --assemble-only --with calc --with drive

# Install at the workspace root (the generator runs as postinstall).
pnpm install

# Run the full stack
cd tinycld && pnpm run dev
```

## Standalone checks

Run quality checks from inside this package via the workspace-installed
`tinycld-pkg` CLI:

```sh
cd ~/code/tinycld/calc
pnpm exec tinycld-pkg check     # biome lint + typecheck + vitest + `playwright test --list` (scoped to this package)
pnpm exec tinycld-pkg test      # vitest only
pnpm exec tinycld-pkg test:e2e  # Playwright for this package
pnpm exec tinycld-pkg typecheck # tsc only
```

For an ecosystem-wide sweep, run from the workspace's `tinycld/` directory:

```sh
cd ~/code/tinycld/tinycld
pnpm run lint        # biome over the whole workspace
pnpm run pkg:check   # `tinycld-pkg check --all`: the check above for every present member
pnpm run pkg:test:e2e  # Playwright across every present member
```

The canonical Biome config lives in the app shell (`tinycld/biome.json`)
and the workspace root holds a `root: true` copy of it (written by
`tinycld/scripts/write-workspace-root.ts`, with paths re-rooted and no
`extends`). This repo intentionally ships no
`biome.json` of its own.

## CI

`.github/workflows/ci.yml` runs three jobs on every push to `main` and
every PR: `tinycld-pkg check` (biome lint, typecheck, unit tests, and
the Playwright spec list),
a security audit of dependencies, and `tinycld-pkg test:e2e`
(end-to-end Playwright specs). There is no
Go test step. It checks out this package into a workspace member slot
(`ws/calc`), runs `npx @tinycld/bootstrap@latest --assemble-only` to
clone app + core + drive as siblings, installs at the workspace root,
and invokes `tinycld-pkg check` / `tinycld-pkg test:e2e` from inside
this package — exactly what a developer does locally.

## Package anatomy

- `manifest.ts` — single source of truth for capabilities (routes, nav,
  collections, migrations, provider, help, automation, seed, server
  module, cli, repository, package dependencies, peer versions)
- `package.json` — name, exports map, peer deps (`@tinycld/drive`,
  `expo-print`, `expo-sharing`, `hyperformula`, `numfmt`)
- `pb-migrations/` — PocketBase migrations (symlinked into the app shell's
  server on `packages:generate`)
- `server/` — Go server module, registered by the generator; includes
  `server/automation.go` (the participant owner resolver, plus the
  append-row action and its workbook authorizer)
- `cli/` — Go source for this package's `tinycld calc` command group
- `help/` — in-app help topics (the manifest's `help` directory)
- `scripts/build-function-help.ts` — regenerates `help/functions.md`
  from `FUNCTION_CATALOG` (`lib/formula/function-catalog.ts`)
- `docs/` — developer notes (`pivot.md`, `TODO.md`)
- `tests/` — vitest unit tests (sibling tests run from the app shell) and
  Playwright e2e specs (`*.spec.ts`)
- `tinycld/calc/` — TypeScript source (screens, components, hooks, lib),
  including `tinycld/calc/automation.ts` — the automation trigger and
  action catalog
