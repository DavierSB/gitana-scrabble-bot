package kit

import (
	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"
)

type Mover func(g *game.Game) (*move.Move, error)

type Seat func(g *game.Game) (Mover, error)

func BotSeat(b Bot) Seat {
	return func(g *game.Game) (Mover, error) {
		p, err := b(g)
		if err != nil {
			return nil, err
		}
		return func(g *game.Game) (*move.Move, error) { return CopyMove(p.GenerateMoves(1)[0]), nil }, nil
	}
}
