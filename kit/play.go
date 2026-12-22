package kit

import (
	"github.com/domino14/macondo/game"
)

const maxTurns = 200

type Stop func(g *game.Game) bool

func PlayGame(first, second Bot) (*game.Game, error) {
	return PlayUntil(first, second, Over)
}

func PlayUntil(first, second Bot, stop Stop) (*game.Game, error) {
	return PlaySeats(BotSeat(first), BotSeat(second), stop)
}

func PlaySeats(first, second Seat, stop Stop) (*game.Game, error) {
	g, err := NewGame()
	if err != nil {
		return nil, err
	}
	movers, err := seat(g, first, second)
	if err != nil {
		return nil, err
	}
	return g, playOut(g, movers, stop)
}

func seat(g *game.Game, first, second Seat) ([2]Mover, error) {
	a, err := first(g)
	if err != nil {
		return [2]Mover{}, err
	}
	b, err := second(g)
	return [2]Mover{a, b}, err
}

func playOut(g *game.Game, movers [2]Mover, stop Stop) error {
	for turn := 0; !Over(g) && !stop(g) && turn < maxTurns; turn++ {
		m, err := movers[g.PlayerOnTurn()](g)
		if err != nil {
			return err
		}
		if err := g.PlayMove(m, true, 0); err != nil {
			return err
		}
	}
	return nil
}
