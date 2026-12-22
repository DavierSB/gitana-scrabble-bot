package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"slices"

	"gitana/kit"
)

func generate(args []string) error {
	set := flag.NewFlagSet("generate", flag.ContinueOnError)
	n := set.Int("positions", 30, "finales que debe tener el archivo")
	file := set.String("file", defaultPositions(), "archivo de finales (CGP, uno por línea)")
	blanks := set.Int("blanks", -1, "solo finales con exactamente N comodines en los atriles (-1 = cualquiera)")
	if err := set.Parse(args); err != nil {
		return err
	}
	positions, err := existing(*file)
	if err != nil {
		return err
	}
	fmt.Printf("Hay %d finales en %s; se generan %d más\n", len(positions), *file, max(*n-len(positions), 0))
	return topUp(*file, positions, *n, *blanks)
}

func existing(path string) ([]string, error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return readPositions(path)
}

func topUp(path string, positions []string, n, blanks int) error {
	for seed := uint64(0); len(positions) < n; {
		g, next, err := kit.NextEndgame(seed, kit.Hasty(), kit.Hasty())
		if err != nil {
			return err
		}
		seed = next
		position := kit.ToCGP(g)
		if blanks >= 0 && kit.BlanksOnRacks(g) != blanks || slices.Contains(positions, position) {
			continue
		}
		positions = append(positions, position)
		fmt.Printf("final %d/%d: %d fichas, %d comodines (semilla %d)\n", len(positions), n,
			kit.TilesOnRacks(g), kit.BlanksOnRacks(g), next-1)
	}
	return savePositions(path, positions)
}
