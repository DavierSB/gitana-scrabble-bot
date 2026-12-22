package preendgame

import (
	"time"

	"github.com/domino14/macondo/ai/bot"
	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gitana/endgame"
	"gitana/kit"
)

const reach = 2 * game.RackTileLimit

type Player interface {
	Move(g *game.Game) (*move.Move, error)
}

type Bot struct {
	config  Config
	hasty   *bot.BotTurnPlayer
	spots   *spotFinder
	letters letters
	Stats   Stats
}

func New(g *game.Game, c Config) (*Bot, error) {
	hasty, err := kit.Hasty()(g)
	if err != nil {
		return nil, err
	}
	ls, err := newLetters()
	if err != nil {
		return nil, err
	}
	spots, err := newSpotFinder(g.Board(), ls.q)
	return &Bot{config: c, hasty: hasty, spots: spots, letters: ls}, err
}

func (b *Bot) Move(g *game.Game) (*move.Move, error) {
	if kit.BagEmpty(g) {
		return endgameMove(g, b.config)
	}
	if g.Bag().TilesRemaining() > reach {
		return b.hastyMove(), nil
	}
	start := time.Now()
	m := b.preEndgameMove(g)
	b.Stats.Think.Add(time.Since(start))
	return m, nil
}

func (b *Bot) preEndgameMove(g *game.Game) *move.Move {
	s := b.situation(g)
	top := b.hastyMove()
	if s.where == onBoard {
		return top
	}
	b.Stats.Turns++
	plays := b.hasty.GenerateMoves(allPlays)
	if m := b.bingoOrPass(g, s, plays); m != nil {
		return m
	}
	best := b.choose(top, plays, s)
	b.Stats.count(best, top, s, b.letters)
	return kit.CopyMove(best)
}

func (b *Bot) bingoOrPass(g *game.Game, s situation, plays []*move.Move) *move.Move {
	if s.where != unseen || s.bag > game.RackTileLimit {
		return nil
	}
	b.Stats.PassChecks++
	if !ahead(g, g.PlayerOnTurn(), s.unseen) {
		return nil
	}
	b.Stats.Ahead++
	if bingo := bestBingo(plays); bingo != nil && b.bingoWins(g, s, bingo) {
		b.Stats.Bingos++
		return kit.CopyMove(bingo)
	}
	if b.winsByPassing(g, s) {
		b.Stats.Passes++
		return move.NewPassMove(g.RackFor(g.PlayerOnTurn()).TilesOn(), g.Alphabet())
	}
	return nil
}

func (b *Bot) hastyMove() *move.Move {
	return kit.CopyMove(b.hasty.GenerateMoves(1)[0])
}

func endgameMove(g *game.Game, c Config) (*move.Move, error) {
	r, err := endgame.Search(g, c.Endgame)
	return r.Move, err
}
