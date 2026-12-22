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

type masterFlags struct {
	games   int
	budget  time.Duration
	workers int
	report  int
	cache   string
}

func master(args []string) error {
	f, err := parseMaster(args)
	if err != nil {
		return err
	}
	store, done, err := kit.OpenJSONL[masterRecord](f.cache)
	if err != nil {
		return err
	}
	defer store.Close()
	r, err := newMasterReport(f.games, f.report)
	if err != nil {
		return err
	}
	finished := r.resume(done)
	announceMaster(f, r.done())
	c := f.config()
	return playAll(f.games, f.workers, finished, func(i int) (masterRecord, error) { return playMaster(i, c) }, store, r)
}

func parseMaster(args []string) (masterFlags, error) {
	var f masterFlags
	set := flag.NewFlagSet("master", flag.ContinueOnError)
	set.IntVar(&f.games, "games", 1000, "partidas en total (las ya guardadas cuentan)")
	set.DurationVar(&f.budget, "budget", preendgame.Default.Endgame.Budget, "tiempo de la búsqueda de finales y de cada fase de «gano pasándome»")
	set.IntVar(&f.workers, "workers", max(runtime.NumCPU()/2, 1), "partidas en paralelo")
	set.IntVar(&f.report, "report", 100, "imprimir el resumen cada N partidas")
	set.StringVar(&f.cache, "cache", filepath.Join(kit.Root(), "out", "master.jsonl"), "partidas ya jugadas (JSONL)")
	return f, set.Parse(args)
}

func (f masterFlags) config() preendgame.Config {
	c := preendgame.Default
	c.Endgame.Budget, c.ScanBudget = f.budget, f.budget
	return c
}

func announceMaster(f masterFlags, done int) {
	fmt.Println("Bot (HastyBot + reglas de pre-final de la Q + finales haz-mixto-r) contra el Máster de la Duplicada")
	fmt.Println("(siempre la jugada de más puntos; si empatan varias, una al azar; sin jugada posible, cambia el atril")
	fmt.Println("entero si la bolsa lo permite y si no, pasa). Cada semilla de bolsa se juega dos veces, con los asientos cambiados.")
	fmt.Printf("Partidas ya jugadas: %d de %d. En paralelo: %d. Ctrl+C para parar: lo jugado queda guardado.\n\n",
		done, f.games, f.workers)
}
