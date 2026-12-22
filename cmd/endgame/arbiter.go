package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gitana/kit"
)

type verdict struct {
	Spread   int           `json:"spread"`
	Complete bool          `json:"complete"`
	Limit    time.Duration `json:"limit"`
}

type entry struct {
	Best     verdict            `json:"best"`
	BestMove string             `json:"bestMove"`
	Moves    map[string]verdict `json:"moves"`
}

type arbiter struct {
	path    string
	limit   time.Duration
	entries map[string]*entry
}

func openArbiter(path string, limit time.Duration) (*arbiter, error) {
	a := &arbiter{path: path, limit: limit, entries: map[string]*entry{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return a, nil
	}
	if err != nil {
		return nil, err
	}
	return a, json.Unmarshal(data, &a.entries)
}

func (a *arbiter) best(position string, g *game.Game) (verdict, error) {
	e := a.entry(position)
	if a.reusable(e.Best) {
		return e.Best, nil
	}
	s, err := timed("jugada óptima", func() (kit.Solution, error) { return kit.SolveEndgame(g, a.limit) })
	if err != nil {
		return verdict{}, err
	}
	e.Best, e.BestMove = verdict{Spread: s.Spread, Complete: s.Complete, Limit: a.limit}, key(s.Best)
	return e.Best, a.save()
}

func (a *arbiter) value(position string, g *game.Game, m *move.Move) (verdict, error) {
	e := a.entry(position)
	if key(m) == e.BestMove && e.Best.Complete {
		return e.Best, nil
	}
	if v, ok := e.Moves[key(m)]; ok && a.reusable(v) {
		return v, nil
	}
	v, err := timed("valor de "+key(m), func() (verdict, error) { return a.after(g, m) })
	if err != nil {
		return verdict{}, err
	}
	e.Moves[key(m)] = v
	return v, a.save()
}

func (a *arbiter) entry(position string) *entry {
	e, ok := a.entries[position]
	if !ok {
		e = &entry{Moves: map[string]verdict{}}
		a.entries[position] = e
	}
	return e
}

func (a *arbiter) reusable(v verdict) bool {
	return v.Complete || (v.Limit > 0 && v.Limit >= a.limit)
}

func timed[T any](label string, solve func() (T, error)) (T, error) {
	start := time.Now()
	fmt.Fprintf(os.Stderr, "    árbitro: %s... ", label)
	r, err := solve()
	fmt.Fprintf(os.Stderr, "%s\n", time.Since(start).Round(100*time.Millisecond))
	return r, err
}

func key(m *move.Move) string {
	return strings.Join(strings.Fields(m.ShortDescription()), " ")
}

func (a *arbiter) after(g *game.Game, m *move.Move) (verdict, error) {
	player := g.PlayerOnTurn()
	gc := g.Copy()
	if err := gc.PlayMove(m, false, 0); err != nil {
		return verdict{}, err
	}
	if kit.Over(gc) {
		return verdict{Spread: gc.SpreadFor(player), Complete: true, Limit: a.limit}, nil
	}
	reply, err := kit.SolveEndgame(gc, a.limit)
	return verdict{Spread: -reply.Spread, Complete: reply.Complete, Limit: a.limit}, err
}

func (a *arbiter) save() error {
	data, err := json.MarshalIndent(a.entries, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(a.path, data, 0o644)
}
