package calc

import (
	_ "embed"

	"ganigeorgiev.com/pocketbase/pocketbase"

	"tinycld.org/core/blankfile"
	"tinycld.org/core/oauth"
	"tinycld.org/core/offboard"
)

// xlsxMimeType is the drive_items.mime_type for spreadsheets — matches the
// client's XLSX_MIME_TYPE (calc/tinycld/calc/types.ts).
const xlsxMimeType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// blankXLSX is a minimal valid empty workbook, attached server-side to a
// blank-sheet create that arrives with no file. The client sends no bytes of
// its own: the index screen calls drive's useCreateBlankDriveItem and relies
// on this registration.
//
//go:embed blank.xlsx
var blankXLSX []byte

// Register wires server-side hooks for the Sheets package. Core's
// generator injects a call to this function from `server/package_extensions.go`
// once the package is linked.
//
// Typical responsibilities:
//   - Register audit hooks for your collections (see tinycld.org/core/audit).
//   - Bind record lifecycle hooks via `app.OnRecordCreate("...").BindFunc(...)`.
//   - Register HTTP endpoints via `app.OnServe().BindFunc(...)`.
//
// See contacts/server/register.go or calendar/server/register.go for richer
// examples.
func Register(app *pocketbase.PocketBase) {
	registerShared(app)
	// calc binds no listener and mounts no protocol server, so this single
	// entry point serves the standalone app and an embedded composition
	// identically. If embedded behavior must ever differ (e.g. a listener),
	// detect it with coreserver.GetEmbeddedContext — never fork registerShared
	// (a composition that drifts from the shared set is how guards go missing;
	// see the seam's own doc comment in core/server/coreserver/embedded.go).
}

// registerShared is the single source of truth for what BOTH compositions run.
func registerShared(app *pocketbase.PocketBase) {
	// What an OAuth token may reach in this package. Core knows nothing about
	// it until this runs; see oauth.Package for the shape.
	oauth.RegisterPackage(oauthPackage())

	offboard.RegisterReassignable(offboard.ReassignableRef{Collection: "calc_comments", Field: "author"})

	// Personal automation rules on sheet comments resolve their owner through
	// the workbook's participants; auto-detection would scope them to the
	// comment's author, which fires the wrong way round.
	registerAutomation()

	// Attach a blank workbook server-side when a new sheet is created with no
	// file — the client just inserts the drive_items row (no Blob upload).
	blankfile.Register(app, xlsxMimeType, "spreadsheet.xlsx", blankXLSX)

	registerRealtime(app)
	registerAPI(app)
}
