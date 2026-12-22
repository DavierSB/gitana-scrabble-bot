package endgame

import (
	"errors"
	"slices"
	"time"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"
)

type Result struct {
	Move     *move.Move
	Spread   int
	Depth    int
	Exact    bool
	Playouts int
	Elapsed  time.Duration
}

func Search(g *game.Game, c Config) (Result, error) {
	pos, err := NewPosition(g)
	if err != nil {
		return Result{}, err
	}
	return SearchFrom(pos, c)
}

func SearchFrom(p *Position, c Config) (Result, error) {
	start := time.Now()
	s := newSearcher(p, c)
	r, err := s.deepen(c, start)
	r.Playouts, r.Elapsed = s.playouts, time.Since(start)
	return r, err
}

func newSearcher(p *Position, c Config) *searcher {
	p.conserve = c.Conserve
	return &searcher{pos: p, config: c}
}

func (s *searcher) deepen(c Config, start time.Time) (Result, error) {
	moves := s.rootMoves()
	var best Result
	for depth := 1; depth <= c.MaxDepth && !best.Exact; depth++ {
		r, err := s.root(moves, depth)
		if errors.Is(err, errTimeout) {
			break
		}
		if err != nil {
			return best, err
		}
		best, moves = r, first(moves, r.Move)
		s.setDeadline(c, start)
	}
	return best, nil
}

func (s *searcher) root(moves []*move.Move, depth int) (Result, error) {
	n := node{player: s.pos.OnTurn(), depth: depth}
	s.truncated, s.estimated = false, false
	best := Result{Spread: -infinity, Depth: depth}
	for _, m := range moves {
		v, err := s.after(n, m, -infinity, -best.Spread)
		if err != nil {
			return best, err
		}
		if -v > best.Spread {
			best.Spread, best.Move = -v, m
		}
	}
	best.Exact = !s.truncated && !s.estimated && !s.rootNarrowed
	return best, nil
}

func (s *searcher) rootMoves() []*move.Move {
	all := s.cheapOrder(s.pos.Moves())
	moves := s.narrow(all, node{player: s.pos.OnTurn()})
	s.rootNarrowed = len(moves) < len(all)
	return moves
}

func (s *searcher) setDeadline(c Config, start time.Time) {
	if c.Budget > 0 {
		s.deadline = start.Add(c.Budget)
	}
}

func first(moves []*move.Move, m *move.Move) []*move.Move {
	i := slices.Index(moves, m)
	return slices.Concat([]*move.Move{m}, moves[:i], moves[i+1:])
}
