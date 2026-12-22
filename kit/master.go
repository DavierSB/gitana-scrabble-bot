package kit

import (
	"math/rand/v2"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"
)

func MasterSeat(rng *rand.Rand) Seat {
	return func(g *game.Game) (Mover, error) {
		gen, err := NewGenerator(g.Board())
		if err != nil {
			return nil, err
		}
		return func(g *game.Game) (*move.Move, error) {
			gen.GenAll(g.RackFor(g.PlayerOnTurn()), false)
			return masterMove(g, topScoring(gen.Plays()), rng), nil
		}, nil
	}
}

func topScoring(plays []*move.Move) []*move.Move {
	var top []*move.Move
	for _, m := range plays {
		switch {
		case m.Action() != move.MoveTypePlay:
		case len(top) == 0 || m.Score() > top[0].Score():
			top = []*move.Move{m}
		case m.Score() == top[0].Score():
			top = append(top, m)
		}
	}
	return top
}

func masterMove(g *game.Game, top []*move.Move, rng *rand.Rand) *move.Move {
	if len(top) > 0 {
		return CopyMove(top[rng.IntN(len(top))])
	}
	rack := g.RackFor(g.PlayerOnTurn()).TilesOn()
	if len(rack) > 0 && g.Bag().TilesRemaining() >= len(rack) {
		return move.NewExchangeMove(rack, nil, g.Alphabet())
	}
	return move.NewPassMove(rack, g.Alphabet())
}
