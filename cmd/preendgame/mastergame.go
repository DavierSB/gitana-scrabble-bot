package main

import (
	"encoding/binary"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gitana/kit"
	"gitana/preendgame"
)

const (
	masterTurns = 200
	masterSalt  = 2
)

var errEndless = errors.New("la partida no termina")

type masterRecord struct {
	Index   int           `json:"index"`
	BotSeat int           `json:"botSeat"`
	Bot     side          `json:"bot"`
	Master  side          `json:"master"`
	Slowest time.Duration `json:"slowest"`
	Elapsed time.Duration `json:"elapsed"`
}

func playMaster(index int, c preendgame.Config) (masterRecord, error) {
	begin := time.Now()
	rec := masterRecord{Index: index, BotSeat: index % 2}
	g, err := kit.NewSeededGame(masterSeed(index))
	if err != nil {
		return rec, err
	}
	t, err := playTracked(g, index, c, &rec.Slowest)
	if err != nil {
		return rec, err
	}
	rec.Bot, rec.Master = t.seats[rec.BotSeat], t.seats[1-rec.BotSeat]
	rec.Elapsed = time.Since(begin)
	return rec, nil
}

func playTracked(g *game.Game, index int, c preendgame.Config, slowest *time.Duration) (*tracker, error) {
	movers, err := masterMovers(g, index, c, slowest)
	if err != nil {
		return nil, err
	}
	t, err := newTracker(g)
	if err != nil {
		return nil, err
	}
	for turn := 0; !kit.Over(g); turn++ {
		if err := trackedTurn(g, movers, t, turn); err != nil {
			return nil, err
		}
	}
	t.finish(g)
	return t, nil
}

func trackedTurn(g *game.Game, movers [2]kit.Mover, t *tracker, turn int) error {
	if turn == masterTurns {
		return errEndless
	}
	seat := g.PlayerOnTurn()
	before := g.RackFor(seat).TilesOn()
	m, err := movers[seat](g)
	if err != nil {
		return err
	}
	if err := g.PlayMove(m, true, 0); err != nil {
		return err
	}
	t.turn(seat, before, m, g.RackFor(seat).TilesOn())
	return nil
}

func masterMovers(g *game.Game, index int, c preendgame.Config, slowest *time.Duration) ([2]kit.Mover, error) {
	var movers [2]kit.Mover
	bot, err := preendgame.New(g, c)
	if err != nil {
		return movers, err
	}
	master, err := kit.MasterSeat(rand.New(rand.NewPCG(uint64(index), masterSalt)))(g)
	movers[index%2], movers[1-index%2] = timed(bot.Move, slowest), master
	return movers, err
}

func timed(mover kit.Mover, slowest *time.Duration) kit.Mover {
	return func(g *game.Game) (*move.Move, error) {
		start := time.Now()
		m, err := mover(g)
		*slowest = max(*slowest, time.Since(start))
		return m, err
	}
}

func masterSeed(index int) [32]byte {
	var seed [32]byte
	binary.LittleEndian.PutUint64(seed[:8], uint64(index/2))
	seed[8] = masterSalt
	return seed
}

func (r masterRecord) number() int {
	return r.Index
}

func (r masterRecord) spread() int {
	return r.Bot.Points - r.Master.Points
}
