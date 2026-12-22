package preendgame

import (
	"github.com/domino14/macondo/move"
	"github.com/domino14/word-golib/tilemapping"

	"gitana/kit"
)

type letters struct {
	q, u, e, i, a, d tilemapping.MachineLetter
}

func newLetters() (letters, error) {
	var ls letters
	for name, target := range map[string]*tilemapping.MachineLetter{"Q": &ls.q, "U": &ls.u, "E": &ls.e,
		"I": &ls.i, "A": &ls.a, "D": &ls.d} {
		ml, err := kit.Letter(name)
		if err != nil {
			return ls, err
		}
		*target = ml
	}
	return ls, nil
}

func (l letters) whereIsQ(rack, unseenTiles *tilemapping.Rack) place {
	switch {
	case rack.CountOf(l.q) > 0:
		return mine
	case unseenTiles.CountOf(l.q) > 0:
		return unseen
	}
	return onBoard
}

func (l letters) partnered(r *tilemapping.Rack) bool {
	blanks := r.CountOf(kit.Blank)
	if r.CountOf(l.u) == 0 {
		if blanks == 0 {
			return false
		}
		blanks--
	}
	if r.CountOf(l.e)+r.CountOf(l.i) > 0 || blanks > 0 {
		return true
	}
	return r.CountOf(l.a) > 0 && r.CountOf(l.d) > 0
}

func (l letters) plays(m *move.Move) bool {
	return m.Action() == move.MoveTypePlay && kit.Count(m.Tiles(), l.q) > 0
}

func (l letters) exchanges(m *move.Move) bool {
	return m.Action() == move.MoveTypeExchange && kit.Count(m.Tiles(), l.q) > 0
}
