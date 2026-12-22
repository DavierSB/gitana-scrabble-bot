package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gitana/kit"
)

func defaultPositions() string {
	return filepath.Join(kit.Root(), "out", "endgames.cgp")
}

func defaultCache() string {
	return filepath.Join(kit.Root(), "out", "exact.json")
}

func defaultDuelCache() string {
	return filepath.Join(kit.Root(), "out", "duel.jsonl")
}

func savePositions(path string, positions []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.Join(positions, "\n")+"\n"), 0o644)
}

func loadPositions(path string, limit int) ([]string, error) {
	positions, err := readPositions(path)
	if err != nil {
		return nil, err
	}
	if limit > 0 && limit < len(positions) {
		positions = positions[:limit]
	}
	return positions, nil
}

func readPositions(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no existe %s: genera los finales antes con «endgame generate»", path)
	}
	if err != nil {
		return nil, err
	}
	return nonEmptyLines(string(data)), nil
}

func nonEmptyLines(text string) []string {
	var lines []string
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
