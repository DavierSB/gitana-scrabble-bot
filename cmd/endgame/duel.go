package main

import (
	"flag"
	"fmt"
	"runtime"
	"strings"

	"gitana/kit"
)

type duelFlags struct {
	candidateFlags
	file      string
	cache     string
	positions int
	workers   int
	report    int
}

func duel(args []string) error {
	f, err := parseDuel(args)
	if err != nil {
		return err
	}
	positions, err := loadPositions(f.file, f.positions)
	if err != nil {
		return err
	}
	cs, err := candidates(f.candidateFlags)
	if err != nil {
		return err
	}
	store, records, err := kit.OpenJSONL[gameRecord](f.cache)
	if err != nil {
		return err
	}
	defer store.Close()
	t := newTournament(positions, cs, f.report)
	pending := t.resume(records)
	t.announce(len(pending), f.workers)
	return t.run(pending, f.workers, store)
}

func parseDuel(args []string) (duelFlags, error) {
	var f duelFlags
	set := flag.NewFlagSet("duel", flag.ContinueOnError)
	set.StringVar(&f.file, "file", defaultPositions(), "archivo de finales (CGP, uno por línea)")
	set.StringVar(&f.cache, "cache", defaultDuelCache(), "partidas ya jugadas (JSONL)")
	set.IntVar(&f.positions, "positions", 0, "usar solo los N primeros finales (0 = todos)")
	set.IntVar(&f.workers, "workers", max(runtime.NumCPU()/2, 1), "partidas en paralelo")
	set.IntVar(&f.report, "report", 10, "imprimir la clasificación cada N finales completos")
	f.register(set)
	return f, set.Parse(args)
}

func (t *tournament) announce(pending, workers int) {
	fmt.Printf("Duelo: %d finales, candidatos %s, %d partidas por final (cada par, desde los dos asientos)\n",
		len(t.positions), strings.Join(t.standings.names, ", "), t.perPosition())
	fmt.Printf("Ya jugadas: %d. Pendientes: %d. En paralelo: %d. Ctrl+C para parar: lo jugado queda guardado.\n\n",
		t.played, pending, workers)
}
