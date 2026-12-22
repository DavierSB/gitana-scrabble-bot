package stuckletters

import (
	"path/filepath"
	"testing"
)

func TestTableRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "costs.json")
	k := Key{Bag: 1, Partners: 0, Spots: 0}
	table := NewTable()
	table.Set(k, 12.5)
	if err := table.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadTable(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Cost(k) != 12.5 || loaded.Cost(Key{}) != 0 {
		t.Fatalf("costes: %v, %v", loaded.Cost(k), loaded.Cost(Key{}))
	}
}
