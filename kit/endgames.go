package kit

import (
	"encoding/binary"
	"errors"

	"github.com/domino14/macondo/game"
)

const endgameAttempts = 20

var errNoEndgame = errors.New("ninguna partida llegó a la bolsa vacía con el juego en marcha")

func NextEndgame(seed uint64, first, second Bot) (g *game.Game, next uint64, err error) {
	for s := seed; s < seed+endgameAttempts; s++ {
		g, err := playToEndgame(s, first, second)
		if err != nil {
			return nil, s, err
		}
		if BagEmpty(g) && !Over(g) {
			return g, s + 1, nil
		}
	}
	return nil, seed, errNoEndgame
}

func playToEndgame(seed uint64, first, second Bot) (*game.Game, error) {
	g, err := NewSeededGame(SeedFrom(seed))
	if err != nil {
		return nil, err
	}
	movers, err := seat(g, BotSeat(first), BotSeat(second))
	if err != nil {
		return nil, err
	}
	return g, playOut(g, movers, BagEmpty)
}

func SeedFrom(n uint64) (seed [32]byte) {
	binary.LittleEndian.PutUint64(seed[:], n)
	return seed
}

func BagEmpty(g *game.Game) bool {
	return g.Bag().TilesRemaining() == 0
}

func BlanksOnRacks(g *game.Game) int {
	return g.RackFor(0).CountOf(Blank) + g.RackFor(1).CountOf(Blank)
}

func TilesOnRacks(g *game.Game) int {
	return int(g.RackFor(0).NumTiles() + g.RackFor(1).NumTiles())
}
