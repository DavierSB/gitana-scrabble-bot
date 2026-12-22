package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitana/kit"
)

type duelGame struct {
	pos    int
	first  int
	second int
}

type gameKey struct {
	position string
	first    string
	second   string
}

type gameResult struct {
	game   duelGame
	record gameRecord
	err    error
}

type tournament struct {
	positions []string
	index     map[string]int
	cs        []candidate
	byName    map[string]int
	results   map[gameKey]gameRecord
	done      []int
	completed int
	played    int
	report    int
	standings *standings
}

func newTournament(positions []string, cs []candidate, report int) *tournament {
	t := &tournament{positions: positions, cs: cs, report: max(report, 1), index: map[string]int{},
		byName: map[string]int{}, results: map[gameKey]gameRecord{}, done: make([]int, len(positions)),
		standings: newStandings(cs)}
	for i, p := range positions {
		t.index[p] = i
	}
	for i, c := range cs {
		t.byName[c.name] = i
	}
	return t
}

func (t *tournament) perPosition() int {
	return len(t.cs) * (len(t.cs) - 1)
}

func (t *tournament) resume(records []gameRecord) []duelGame {
	for _, rec := range records {
		if t.known(rec) {
			t.record(rec, true)
		}
	}
	return t.pending()
}

func (t *tournament) known(rec gameRecord) bool {
	_, pos := t.index[rec.Position]
	_, first := t.byName[rec.First]
	_, second := t.byName[rec.Second]
	_, seen := t.results[keyOf(rec)]
	return pos && first && second && !seen
}

func (t *tournament) pending() []duelGame {
	var games []duelGame
	for pos, position := range t.positions {
		for a := range t.cs {
			for b := range t.cs {
				if _, ok := t.results[gameKey{position, t.cs[a].name, t.cs[b].name}]; a != b && !ok {
					games = append(games, duelGame{pos: pos, first: a, second: b})
				}
			}
		}
	}
	return games
}

func (t *tournament) run(pending []duelGame, workers int, store *kit.JSONLStore) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	results := t.launch(ctx, pending, workers)
	for range pending {
		select {
		case <-ctx.Done():
			fmt.Println("\nDetenido. Lo jugado está guardado: al relanzar se sigue desde aquí.")
			t.standings.print(t.completed)
			return nil
		case r := <-results:
			if err := t.collect(r, store); err != nil {
				return err
			}
		}
	}
	t.standings.print(t.completed)
	return nil
}

func (t *tournament) launch(ctx context.Context, pending []duelGame, workers int) <-chan gameResult {
	jobs := make(chan duelGame)
	results := make(chan gameResult, len(pending))
	go feed(ctx, jobs, pending)
	for range workers {
		go t.work(ctx, jobs, results)
	}
	return results
}

func feed(ctx context.Context, jobs chan<- duelGame, pending []duelGame) {
	defer close(jobs)
	for _, g := range pending {
		select {
		case jobs <- g:
		case <-ctx.Done():
			return
		}
	}
}

func (t *tournament) work(ctx context.Context, jobs <-chan duelGame, results chan<- gameResult) {
	for g := range jobs {
		if ctx.Err() != nil {
			return
		}
		rec, err := playDuel(t.positions[g.pos], t.cs[g.first], t.cs[g.second])
		results <- gameResult{game: g, record: rec, err: err}
	}
}

func (t *tournament) collect(r gameResult, store *kit.JSONLStore) error {
	if r.err != nil {
		return fmt.Errorf("final %d: %w", r.game.pos+1, r.err)
	}
	if err := store.Append(r.record); err != nil {
		return err
	}
	t.record(r.record, false)
	return nil
}

func (t *tournament) record(rec gameRecord, quiet bool) {
	t.results[keyOf(rec)] = rec
	t.played++
	t.standings.think(t.byName[rec.First], t.byName[rec.Second], rec)
	if !quiet {
		t.printGame(rec)
	}
	if mirror, ok := t.results[gameKey{rec.Position, rec.Second, rec.First}]; ok {
		t.pairDone(rec, mirror, quiet)
	}
	t.positionDone(t.index[rec.Position], quiet)
}

func (t *tournament) pairDone(rec, mirror gameRecord, quiet bool) {
	t.standings.add(t.byName[rec.First], t.byName[rec.Second], rec.Spread, mirror.Spread)
	if !quiet {
		fmt.Printf("      final %d · %s %+d / %s %+d → %s\n", t.index[rec.Position]+1, rec.First,
			rec.Spread, rec.Second, mirror.Spread, verdictText(rec.First, rec.Second, rec.Spread-mirror.Spread))
	}
}

func (t *tournament) positionDone(pos int, quiet bool) {
	t.done[pos]++
	if t.done[pos] < t.perPosition() {
		return
	}
	t.completed++
	if !quiet && t.completed%t.report == 0 && t.completed < len(t.positions) {
		t.standings.print(t.completed)
	}
}

func (t *tournament) printGame(rec gameRecord) {
	fmt.Printf("[%d/%d] final %d · %s abre contra %s → %+d · %d jugadas · %s\n", t.played,
		len(t.positions)*t.perPosition(), t.index[rec.Position]+1, rec.First, rec.Second, rec.Spread,
		rec.Think[0].Moves+rec.Think[1].Moves, rec.Elapsed.Round(100*time.Millisecond))
}

func keyOf(rec gameRecord) gameKey {
	return gameKey{rec.Position, rec.First, rec.Second}
}

func verdictText(a, b string, diff int) string {
	switch {
	case diff > 0:
		return fmt.Sprintf("gana %s por %d", a, diff)
	case diff < 0:
		return fmt.Sprintf("gana %s por %d", b, -diff)
	}
	return "empate"
}
