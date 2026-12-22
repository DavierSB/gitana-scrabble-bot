package kit

import (
	"github.com/domino14/macondo/equity"
	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/montecarlo"
	"github.com/domino14/macondo/move"
)

type Simmed struct {
	Move    *move.Move
	Equity  float64
	StdErr  float64
	WinProb float64
}

func Simulate(g *game.Game, plays []*move.Move, plies, iterations int) ([]Simmed, error) {
	s, err := newSimmer(g)
	if err != nil {
		return nil, err
	}
	if err := s.PrepareSim(plies, plays); err != nil {
		return nil, err
	}
	s.SimSingleThread(iterations, plies)
	return simmed(s), nil
}

func newSimmer(g *game.Game) (*montecarlo.Simmer, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	calc, err := equity.NewCombinedStaticCalculator(Lexicon, cfg, "", equity.PEGAdjustmentFilename)
	if err != nil {
		return nil, err
	}
	s := &montecarlo.Simmer{}
	s.Init(g, []equity.EquityCalculator{calc}, calc, cfg)
	s.SetThreads(1)
	return s, nil
}

func simmed(s *montecarlo.Simmer) []Simmed {
	plays := s.PlaysByWinProb().PlaysNoLock()
	out := make([]Simmed, len(plays))
	for i, p := range plays {
		out[i] = Simmed{Move: p.Move(), Equity: p.EquityMean(), StdErr: p.EquityStdErr(), WinProb: p.WinProb()}
	}
	return out
}
