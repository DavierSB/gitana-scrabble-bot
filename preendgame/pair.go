package preendgame

import (
	"encoding/binary"
	"errors"

	"github.com/domino14/macondo/game"
	"lukechampine.com/frand"

	"gitana/kit"
)

const maxTurns = 120

var errEndless = errors.New("la partida no termina")

type GameResult struct {
	Spread int     `json:"spread"`
	QStuck [2]bool `json:"qStuck"`
	Stats  Stats   `json:"stats"`
}

func Start(index int) (*game.Game, bool, error) {
	g, err := kit.NewSeededGame(seedOf(index, 0))
	if err != nil {
		return nil, false, err
	}
	players, err := hastyPair(g)
	if err != nil {
		return nil, false, err
	}
	if err := playWhile(g, players, func(g *game.Game) bool { return g.Bag().TilesRemaining() > reach }); err != nil {
		return nil, false, err
	}
	return g, !kit.Over(g) && qInPlay(g), nil
}

func PlayGame(start *game.Game, index, seatA int, c Config) (GameResult, error) {
	g := start.CopyWithHistory()
	seed := seedOf(index, 1)
	g.Bag().SetRNG(frand.NewCustom(seed[:], 0, 0))
	a, err := New(g, c)
	if err != nil {
		return GameResult{}, err
	}
	b, err := NewBaseline(g, c)
	if err != nil {
		return GameResult{}, err
	}
	var players [2]Player
	players[seatA], players[1-seatA] = a, b
	if err := playWhile(g, players, func(*game.Game) bool { return true }); err != nil {
		return GameResult{}, err
	}
	return result(g, seatA, a.Stats)
}

func result(g *game.Game, seatA int, s Stats) (GameResult, error) {
	q, err := kit.Letter("Q")
	r := GameResult{Spread: kit.Spread(g, seatA), Stats: s}
	r.QStuck = [2]bool{g.RackFor(seatA).CountOf(q) > 0, g.RackFor(1-seatA).CountOf(q) > 0}
	return r, err
}

func playWhile(g *game.Game, players [2]Player, keep func(*game.Game) bool) error {
	for turn := 0; !kit.Over(g) && keep(g); turn++ {
		if turn == maxTurns {
			return errEndless
		}
		m, err := players[g.PlayerOnTurn()].Move(g)
		if err != nil {
			return err
		}
		if err := g.PlayMove(m, true, 0); err != nil {
			return err
		}
	}
	return nil
}

func hastyPair(g *game.Game) ([2]Player, error) {
	a, err := NewBaseline(g, Default)
	if err != nil {
		return [2]Player{}, err
	}
	b, err := NewBaseline(g, Default)
	return [2]Player{a, b}, err
}

func qInPlay(g *game.Game) bool {
	q, err := kit.Letter("Q")
	if err != nil {
		return false
	}
	return kit.Count(g.Bag().Peek(), q)+g.RackFor(0).CountOf(q)+g.RackFor(1).CountOf(q) > 0
}

func seedOf(index int, salt byte) [32]byte {
	var seed [32]byte
	binary.LittleEndian.PutUint64(seed[:8], uint64(index))
	seed[8] = salt
	return seed
}
