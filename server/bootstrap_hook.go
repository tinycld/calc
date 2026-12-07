package calc

import (
	"context"
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	ycrdt "github.com/skyterra/y-crdt"
)

// makeXLSXBootstrap returns the runtime bootstrap closure. On first
// open of a calc room, it loads the drive_items xlsx referenced by
// roomID, parses it into a WorkbookModel, and stamps the result into
// the freshly-minted server-side Y.Doc.
//
// The hook is invoked synchronously inside Runtime.NewDoc, before the
// broker delivers any SyncReply. So peers always see populated state
// regardless of join order — eliminating the prior client-side first-
// joiner-bootstrap path that required clients to parse xlsx bytes.
//
// A drive_item with no attached file (newly-created, mid-upload) reads
// as zero bytes; the room starts with an empty Y.Doc (no sheets, with
// the seeded markers set; see seedRoomDoc). Edits sync between peers, and the first SaveRoom
// writes a valid xlsx: serializeSnapshotToXLSX starts from blank.xlsx
// when there are no base bytes. blankfile.Register normally attaches
// blank.xlsx at create, so a file-less item is rare.
func makeXLSXBootstrap(app core.App) func(ctx context.Context, roomID string, doc *ycrdt.Doc) error {
	return func(ctx context.Context, roomID string, doc *ycrdt.Doc) error {
		item, err := app.FindRecordById(driveItemsCollection, roomID)
		if err != nil {
			return fmt.Errorf("load drive_items %s: %w", roomID, err)
		}
		xlsxBytes, err := readDriveItemBytes(app, item)
		if err != nil {
			return fmt.Errorf("read xlsx for %s: %w", roomID, err)
		}
		if err := seedRoomDoc(ctx, doc, xlsxBytes); err != nil {
			return fmt.Errorf("seed Y.Doc for %s: %w", roomID, err)
		}
		return nil
	}
}

// seedRoomDoc stamps a fresh room doc from the item's xlsx bytes.
//
// No bytes seeds an empty workbook through the same bootstrap. That
// registers the pivots map (so a peer that adds the first pivot has the
// type visible in the next EncodeStateAsUpdate) and sets the
// sheetFactsSeeded and definedNamesSeeded markers: the empty doc is the
// only source of its names, filter views and links, so a later save must
// treat their removal in the app as a removal from the file.
func seedRoomDoc(ctx context.Context, doc *ycrdt.Doc, xlsxBytes []byte) error {
	if len(xlsxBytes) == 0 {
		return BootstrapYDocFromWorkbook(doc, WorkbookModel{})
	}
	model, err := ReadWorkbookFromXLSX(ctx, xlsxBytes, 0, 0)
	if err != nil {
		return fmt.Errorf("parse xlsx: %w", err)
	}
	return BootstrapYDocFromWorkbook(doc, model)
}
