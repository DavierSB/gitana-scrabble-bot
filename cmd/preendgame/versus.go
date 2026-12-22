package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/domino14/macondo/game"

	"gitana/kit"
	"gitana/preendgame"
)

type versusFlags struct {
	games   int
	budget  time.Duration
	workers int
	report  int
	cache   string
}

type versusRecord struct {
	Seat   int `json:"seat"`
	Spread int `json:"spread"`
}

func versus(args []string) error {
	f, err := parseVersus(args)
	if err != nil {
		return err
	}
	store, done, err := kit.OpenJSONL[versusRecord](f.cache)
	if err != nil {
		return err
	}
	defer store.Close()
	r := newVersusReport(f.games, f.report, done)
	announceVersus(f, len(done))
	if err := playVersus(f, f.games-len(done), store, r); err != nil {
		return err
	}
	r.summary()
	return nil
}

func parseVersus(args []string) (versusFlags, error) {
	var f versusFlags
	set := flag.NewFlagSet("versus", flag.ContinueOnError)
	set.IntVar(&f.games, "games", 3000, "partidas en total (las ya guardadas cuentan)")
	set.DurationVar(&f.budget, "budget", preendgame.Default.Endgame.Budget, "tiempo de la búsqueda de finales y de cada fase de «gano pasándome»")
	set.IntVar(&f.workers, "workers", max(runtime.NumCPU()/2, 1), "partidas en paralelo")
	set.IntVar(&f.report, "report", 100, "imprimir el resumen cada N partidas")
	set.StringVar(&f.cache, "cache", filepath.Join(kit.Root(), "out", "versus.jsonl"), "partidas ya jugadas (JSONL)")
	return f, set.Parse(args)
}

func announceVersus(f versusFlags, done int) {
	fmt.Println("Partidas completas al azar: Gitana (HastyBot + pre-final de la Q + finales haz-mixto-r)")
	fmt.Println("contra el bot sin pre-final (HastyBot + finales haz-mixto-r), saliendo cada uno la mitad de las veces.")
	fmt.Printf("Ya jugadas: %d. Por jugar: %d. En paralelo: %d. Ctrl+C para parar: lo jugado queda guardado.\n\n",
		done, max(f.games-done, 0), f.workers)
}

func playVersus(f versusFlags, remaining int, store *kit.JSONLStore, r *versusReport) error {
	if remaining <= 0 {
		return nil
	}
	c := preendgame.Default
	c.Endgame.Budget, c.ScanBudget = f.budget, f.budget
	var mu sync.Mutex
	return kit.MatchSeats(remaining, f.workers, currentSeat(c), baselineSeat(c), func(g *game.Game, seat int) {
		r.record(&mu, store, versusRecord{Seat: seat, Spread: kit.Spread(g, seat)})
	})
}

func currentSeat(c preendgame.Config) kit.Seat {
	return func(g *game.Game) (kit.Mover, error) {
		b, err := preendgame.New(g, c)
		if err != nil {
			return nil, err
		}
		return b.Move, nil
	}
}

func baselineSeat(c preendgame.Config) kit.Seat {
	return func(g *game.Game) (kit.Mover, error) {
		b, err := preendgame.NewBaseline(g, c)
		if err != nil {
			return nil, err
		}
		return b.Move, nil
	}
}

func (r *versusReport) record(mu *sync.Mutex, store *kit.JSONLStore, rec versusRecord) {
	mu.Lock()
	defer mu.Unlock()
	if err := store.Append(rec); err != nil {
		fmt.Fprintln(os.Stderr, "no se pudo guardar la partida:", err)
	}
	r.add(rec, true)
}
