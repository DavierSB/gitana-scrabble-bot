package endgame

import (
	"errors"
	"time"

	"github.com/domino14/macondo/move"
)

const infinity = 1 << 20

var errTimeout = errors.New("tiempo agotado")

type node struct {
	player int
	depth  int
	ply    int
}

func (n node) child() node {
	return node{player: 1 - n.player, depth: n.depth - 1, ply: n.ply + 1}
}

type searcher struct {
	pos          *Position
	config       Config
	deadline     time.Time
	playouts     int
	truncated    bool
	estimated    bool
	rootNarrowed bool
}

func (s *searcher) value(n node, alpha, beta int) (int, error) {
	if s.pos.Over() {
		return s.pos.Spread(n.player), nil
	}
	if s.pos.Forced() {
		return s.forcedPass(n, alpha, beta)
	}
	if n.depth == 0 {
		return s.leaf(n.player), nil
	}
	if err := s.checkTime(); err != nil {
		return 0, err
	}
	return s.best(n, s.candidates(n), alpha, beta)
}

func (s *searcher) best(n node, moves []*move.Move, alpha, beta int) (int, error) {
	best := -infinity
	for _, m := range moves {
		v, err := s.after(n, m, -beta, -alpha)
		if err != nil {
			return 0, err
		}
		best = max(best, -v)
		alpha = max(alpha, best)
		if alpha >= beta {
			break
		}
	}
	return best, nil
}

func (s *searcher) after(n node, m *move.Move, alpha, beta int) (int, error) {
	if err := s.pos.Play(m); err != nil {
		return 0, err
	}
	defer s.pos.Undo()
	return s.value(n.child(), alpha, beta)
}

func (s *searcher) leaf(player int) int {
	s.playouts++
	s.estimated = true
	return s.pos.Playout(player)
}

func (s *searcher) checkTime() error {
	if !s.deadline.IsZero() && time.Now().After(s.deadline) {
		return errTimeout
	}
	return nil
}
