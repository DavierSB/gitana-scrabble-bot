package main

import (
	"flag"
	"fmt"
	"path/filepath"
	"runtime"
	"time"

	"gitana/kit"
	"gitana/preendgame"
)

type duelFlags struct {
	pairs   int
	penalty float64
	budget  time.Duration
	workers int
	report  int
	cache   string
}

func duel(args []string) error {
	f, err := parseDuel(args)
	if err != nil {
		return err
	}
	store, done, err := kit.OpenJSONL[pairRecord](f.cache)
	if err != nil {
		return err
	}
	defer store.Close()
	r := newReport(f.pairs, f.report)
	finished := r.resume(done)
	announce(f, r.pairs(), r.skipped)
	c := f.config()
	return playAll(f.pairs, f.workers, finished, func(i int) (pairRecord, error) { return playPair(i, c) }, store, r)
}

func parseDuel(args []string) (duelFlags, error) {
	var f duelFlags
	set := flag.NewFlagSet("duel", flag.ContinueOnError)
	set.IntVar(&f.pairs, "pairs", 500, "pares en total, sin contar las posiciones saltadas (cada par, dos partidas con asientos cambiados)")
	set.Float64Var(&f.penalty, "penalty", preendgame.Default.Penalty, "penalizacionQ")
	set.DurationVar(&f.budget, "budget", preendgame.Default.Endgame.Budget, "tiempo de la búsqueda de finales y de cada fase de «gano pasándome»")
	set.IntVar(&f.workers, "workers", max(runtime.NumCPU()/2, 1), "pares en paralelo")
	set.IntVar(&f.report, "report", 20, "imprimir el resumen cada N pares")
	set.StringVar(&f.cache, "cache", filepath.Join(kit.Root(), "out", "preendgame.jsonl"), "pares ya jugados (JSONL)")
	return f, set.Parse(args)
}

func (f duelFlags) config() preendgame.Config {
	c := preendgame.Default
	c.Penalty, c.Endgame.Budget, c.ScanBudget = f.penalty, f.budget, f.budget
	return c
}

func announce(f duelFlags, done, skipped int) {
	fmt.Printf("Duelo de pre-final: A = HastyBot + reglas de la Q (penalizacionQ %g) contra B = HastyBot.\n", f.penalty)
	fmt.Println("Los dos juegan los finales con la búsqueda haz-mixto-r. Cada posición (bolsa ≤ 14 por primera vez,")
	fmt.Println("Q aún sin jugar) se juega dos veces, con los asientos cambiados y la misma semilla de bolsa.")
	fmt.Println("Las posiciones en las que la Q ya salió se saltan y no cuentan como par.")
	fmt.Printf("Pares ya jugados: %d de %d (posiciones saltadas: %d). En paralelo: %d. Ctrl+C para parar: lo jugado queda guardado.\n\n",
		done, f.pairs, skipped, f.workers)
}
