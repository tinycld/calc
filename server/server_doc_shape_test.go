package calc

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	ycrdt "github.com/skyterra/y-crdt"
)

// The server-doc-shape fixture pins the doc the production bootstrap
// writes. model.json is a WorkbookModel; doc.json is the JSON of the doc
// BootstrapYDocFromWorkbook builds from it. The TS unit tests seed their
// docs with tests/_server-doc.ts, and tests/server-doc-shape.test.ts
// checks that helper against the same doc.json, so the TS tests run on
// the doc shape production serves.
//
// After an intended bootstrap change, regenerate doc.json with
// UPDATE_SERVER_DOC_SHAPE=1 go test -run TestServerDocShapeFixture, then
// update the TS helper until its test passes.
const (
	serverDocShapeModel = "testdata/server-doc-shape/model.json"
	serverDocShapeDoc   = "testdata/server-doc-shape/doc.json"
)

// serverDocMaps are the top-level maps the fixture covers.
var serverDocMaps = []string{"sheets", "cells", "pivots", workbookMapName, namedRangesMapName}

func TestServerDocShapeFixture(t *testing.T) {
	data, err := os.ReadFile(serverDocShapeModel)
	if err != nil {
		t.Fatalf("read model: %v", err)
	}
	var model WorkbookModel
	if err := json.Unmarshal(data, &model); err != nil {
		t.Fatalf("decode model: %v", err)
	}
	handle, _ := bootstrapAndSnapshot(t, model)

	shape := map[string]any{}
	for _, name := range serverDocMaps {
		m, ok := handle.doc.GetMap(name).(*ycrdt.YMap)
		if !ok {
			t.Fatalf("map %s is not a YMap", name)
		}
		shape[name] = m.ToJson()
	}
	got, err := json.MarshalIndent(shape, "", "    ")
	if err != nil {
		t.Fatalf("encode doc: %v", err)
	}
	got = append(got, '\n')

	if os.Getenv("UPDATE_SERVER_DOC_SHAPE") == "1" {
		if err := os.WriteFile(serverDocShapeDoc, got, 0o644); err != nil {
			t.Fatalf("write %s: %v", serverDocShapeDoc, err)
		}
		return
	}
	want, err := os.ReadFile(serverDocShapeDoc)
	if err != nil {
		t.Fatalf("read %s (run with UPDATE_SERVER_DOC_SHAPE=1 to create it): %v", serverDocShapeDoc, err)
	}
	if !bytes.Equal(want, got) {
		t.Fatalf("bootstrap doc shape changed; regenerate %s with UPDATE_SERVER_DOC_SHAPE=1 and update tests/_server-doc.ts.\ngot:\n%s", serverDocShapeDoc, got)
	}
}
