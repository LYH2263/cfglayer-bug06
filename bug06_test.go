package cfglayer_test

import (
	"testing"

	cl "github.com/LYH2263/go-cfglayer"
)

func TestBug06_ImportSnapshotKeyCount(t *testing.T) {
	m := newMerger(t)
	push(t, m, "a", map[string]string{"x": "1", "y": "2"})
	snap, err := m.ExportMerged()
	if err != nil {
		t.Fatal(err)
	}
	m2, err := cl.New(cl.Options{MaxLayers: 8})
	if err != nil {
		t.Fatal(err)
	}
	defer m2.Close()
	if err := m2.ImportSnapshot(snap); err != nil {
		t.Fatal(err)
	}
	if m2.Stats().KeysTotal != 2 {
		t.Fatalf("keys=%d", m2.Stats().KeysTotal)
	}
}
