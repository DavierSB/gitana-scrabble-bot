package kit

import (
	"context"
	"errors"
	"time"

	"github.com/domino14/macondo/endgame/negamax"
	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"
)

const solverExtraPlies = 4

var errNoMove = errors.New("el solver no devolvió ninguna jugada")

type Solution struct {
	Spread   int
	Best     *move.Move
	Line     []*move.Move
	Complete bool
}

func SolveEndgame(g *game.Game, timeout time.Duration) (Solution, error) {
	gc := g.Copy()
	gc.SetBackupMode(game.SimulationMode)
	s, err := newSolver(gc)
	if err != nil {
		return Solution{}, err
	}
	return solve(s, gc, TilesOnRacks(gc)+solverExtraPlies, timeout)
}

func newSolver(g *game.Game) (*negamax.Solver, error) {
	gen, err := NewGenerator(g.Board())
	if err != nil {
		return nil, err
	}
	s := new(negamax.Solver)
	return s, s.Init(gen, g)
}

func solve(s *negamax.Solver, g *game.Game, plies int, timeout time.Duration) (Solution, error) {
	initial := g.SpreadFor(g.PlayerOnTurn())
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	v, seq, err := s.Solve(ctx, plies)
	if err != nil {
		return Solution{}, err
	}
	if len(seq) == 0 {
		return Solution{}, errNoMove
	}
	return Solution{Spread: initial + int(v), Best: seq[0], Line: seq, Complete: ctx.Err() == nil}, nil
}
