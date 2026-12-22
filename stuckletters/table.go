package stuckletters

import (
	"encoding/json"
	"os"
)

type Table struct {
	values map[Key]float64
}

type entry struct {
	Key
	Cost float64 `json:"cost"`
}

func NewTable() *Table {
	return &Table{values: map[Key]float64{}}
}

func LoadTable(path string) (*Table, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var entries []entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return tableOf(entries), nil
}

func (t *Table) Cost(k Key) float64 {
	return t.values[k]
}

func (t *Table) Set(k Key, cost float64) {
	t.values[k] = cost
}

func (t *Table) Save(path string) error {
	data, err := json.MarshalIndent(t.entries(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func tableOf(entries []entry) *Table {
	t := NewTable()
	for _, e := range entries {
		t.Set(e.Key, e.Cost)
	}
	return t
}

func (t *Table) entries() []entry {
	entries := make([]entry, 0, len(t.values))
	for k, cost := range t.values {
		entries = append(entries, entry{Key: k, Cost: cost})
	}
	return entries
}
