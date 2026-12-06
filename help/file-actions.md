---
title: Managing workbooks
summary: New, open, rename, copy, trash, and workbook details
tags: [file, new, rename, trash, copy]
order: 160
---

## New spreadsheet

**File → New spreadsheet** creates a blank workbook in your Drive and opens it. The new file is named "Untitled spreadsheet" — rename it from the workbook title or from Drive.

## Open

**File → Open** takes you back to the Calc index, where you can pick another workbook. Drive's search and browse work as usual.

## Import

**File → Import** brings outside data in — see [CSV import and export](help://calc:csv-import-export).

## New from template and Export as template

**File → New from template…** starts a workbook from one of your `.tmpl.xlsx` templates; **File → Export as template…** saves the current workbook as one. See [Spreadsheet templates](help://calc:templates).

## Save version

**File → Save version** snapshots the workbook as a named version you can restore later — see [Saving a version](help://calc:save-version).

## Download

**File → Download** is a submenu:

- **Download as CSV (current sheet)** and **Download as CSV (all sheets)** — see [CSV import and export](help://calc:csv-import-export).
- **Download as PDF** — converts the last-saved workbook to a PDF on the server and downloads it. This is a file export, so it reflects what has been saved (Calc saves a few seconds after you stop typing); to print the active sheet as shown on screen, use **File → Print** instead — see [Printing a workbook](help://calc:print).

## Make a copy

**File → Make a copy** clones the workbook. Type a name for the copy, then pick the Drive folder to put it in (the workbook's own folder is selected first) and confirm. The current `.xlsx` file is duplicated into a new Drive item, and the copy opens in place of the original. The copy is independent — edits don't propagate back to the source.

## Rename

**File → Rename** opens an inline editor on the workbook title at the top of the editor. Type a new name and press **Enter**. The new name applies immediately and propagates to Drive.

You can also click the workbook title directly to rename in place.

## Move to trash

**File → Move to trash** deletes the workbook. It goes to Drive's trash, where you can restore it within the retention window. After that it's permanently deleted.

Deleting a workbook removes everyone's access — collaborators see the room close.

## Details

**File → Details** opens a side panel with:

- Last modified time and who made the change.
- Created time and who created it.
- Owner.
- File size.
- A link to the underlying Drive item (where you can manage sharing, versions, etc.).

## Sharing

Sharing is managed from Drive. **File → Share** jumps you to the Drive share dialog for this workbook. See [Drive sharing](help://drive:sharing).

## See also

- [Getting started](help://calc:getting-started)
- [Collaboration](help://calc:collaboration)
