package endgame

import (
	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"
)

type RootView struct {
	Cheap []*move.Move
	Noted []*move.Move
	Kept  []*move.Move
	Full  []*move.Move
}

func Root(g *game.Game, c Config) (RootView, error) {
	pos, err := NewPosition(g)
	if err != nil {
		return RootView{}, err
	}
	s := newSearcher(pos, c)
	n := node{player: s.pos.OnTurn()}
	all := s.cheapOrder(s.pos.Moves())
	l := c.limits(0, len(all))
	v := RootView{Cheap: all, Kept: s.narrow(all, n), Full: s.playoutOrder(all, n.player)}
	if l.width > 0 && len(all) > l.width {
		v.Noted = s.playoutOrder(all[:min(len(all), l.prefilter)], n.player)
	}
	return v, nil
}
