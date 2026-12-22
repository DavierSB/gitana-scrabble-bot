package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"sync"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gitana/kit"
)

type matchFlags struct {
	candidateFlags
	candidate string
	games     int
	workers   int
	report    int
	cache     string
}

type matchRecord struct {
	Seat   int `json:"seat"`
	Spread int `json:"spread"`
}

func match(args []string) error {
	f, err := parseMatch(args)
	if err != nil {
		return err
	}
	c, ok := catalog(f.budget)[f.candidate]
	if !ok {
		return fmt.Errorf("candidato desconocido «%s»", f.candidate)
	}
	store, done, err := kit.OpenJSONL[matchRecord](f.cache)
	if err != nil {
		return err
	}
	defer store.Close()
	return playMatch(f, c, store, done)
}

func parseMatch(args []string) (matchFlags, error) {
	var f matchFlags
	set := flag.NewFlagSet("match", flag.ContinueOnError)
	set.StringVar(&f.candidate, "candidate", "haz-mixto-r", "búsqueda de finales del bot nuevo (búsqueda, haz, haz-mixto-r...)")
	set.IntVar(&f.games, "games", 1000, "partidas en total (las ya guardadas cuentan)")
	set.IntVar(&f.workers, "workers", runtime.NumCPU(), "partidas en paralelo")
	set.IntVar(&f.report, "report", 50, "imprimir el resumen cada N partidas")
	set.StringVar(&f.cache, "cache", "", "partidas ya jugadas (JSONL)")
	f.register(set)
	return f, set.Parse(args)
}

func playMatch(f matchFlags, c candidate, store *kit.JSONLStore, done []matchRecord) error {
	r := newMatchReport(c.name, f.games, f.report, done)
	remaining := f.games - len(done)
	fmt.Printf("Partidas completas: HastyBot + finales con %s contra HastyBot puro.\n", c.name)
	fmt.Printf("Ya jugadas: %d. Por jugar: %d. En paralelo: %d. Ctrl+C para parar: lo jugado queda guardado.\n\n",
		len(done), max(remaining, 0), f.workers)
	if remaining > 0 {
		var mu sync.Mutex
		err := kit.MatchSeats(remaining, f.workers, endgameSeat(c), kit.BotSeat(kit.Hasty()),
			func(g *game.Game, seat int) {
				r.record(&mu, store, matchRecord{Seat: seat, Spread: kit.Spread(g, seat)})
			})
		if err != nil {
			return err
		}
	}
	r.summary()
	return nil
}

func endgameSeat(c candidate) kit.Seat {
	hasty := kit.BotSeat(kit.Hasty())
	return func(g *game.Game) (kit.Mover, error) {
		early, err := hasty(g)
		if err != nil {
			return nil, err
		}
		return func(g *game.Game) (*move.Move, error) {
			if !kit.BagEmpty(g) {
				return early(g)
			}
			ch, err := c.pick(g)
			return ch.move, err
		}, nil
	}
}

func (r *matchReport) record(mu *sync.Mutex, store *kit.JSONLStore, rec matchRecord) {
	mu.Lock()
	defer mu.Unlock()
	if err := store.Append(rec); err != nil {
		fmt.Fprintln(os.Stderr, "no se pudo guardar la partida:", err)
	}
	r.add(rec, true)
}
