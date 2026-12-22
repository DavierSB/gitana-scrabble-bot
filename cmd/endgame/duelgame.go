package main

import (
	"fmt"
	"time"

	"github.com/domino14/macondo/game"

	"gitana/kit"
)

const maxDuelTurns = 60

type thinking struct {
	Moves   int           `json:"moves"`
	Total   time.Duration `json:"total"`
	Slowest time.Duration `json:"slowest"`
}

func (t *thinking) add(d time.Duration) {
	t.Moves++
	t.Total += d
	t.Slowest = max(t.Slowest, d)
}

type gameRecord struct {
	Position string        `json:"position"`
	First    string        `json:"first"`
	Second   string        `json:"second"`
	Spread   int           `json:"spread"`
	Think    [2]thinking   `json:"think"`
	Elapsed  time.Duration `json:"elapsed"`
}

func playDuel(position string, first, second candidate) (gameRecord, error) {
	start := time.Now()
	rec := gameRecord{Position: position, First: first.name, Second: second.name}
	g, err := kit.FromCGP(position)
	if err != nil {
		return rec, err
	}
	g.SetEndgameMode(true)
	opener := g.PlayerOnTurn()
	if err := playTurns(g, [2]candidate{first, second}, &rec); err != nil {
		return rec, err
	}
	rec.Spread, rec.Elapsed = g.SpreadFor(opener), time.Since(start)
	return rec, nil
}

func playTurns(g *game.Game, seats [2]candidate, rec *gameRecord) error {
	opener := g.PlayerOnTurn()
	for turn := 0; !kit.Over(g); turn++ {
		if turn == maxDuelTurns {
			return fmt.Errorf("%s contra %s: la partida no termina", seats[0].name, seats[1].name)
		}
		side := min(g.PlayerOnTurn()^opener, 1)
		elapsed, err := playTurn(g, seats[side])
		if err != nil {
			return err
		}
		rec.Think[side].add(elapsed)
	}
	return nil
}

func playTurn(g *game.Game, c candidate) (time.Duration, error) {
	ch, err := c.pick(g)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", c.name, err)
	}
	if err := g.PlayMove(ch.move, false, 0); err != nil {
		return 0, fmt.Errorf("%s jugó %s: %w", c.name, key(ch.move), err)
	}
	return ch.elapsed, nil
}
