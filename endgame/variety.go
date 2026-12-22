package endgame

import (
	"cmp"
	"slices"

	"github.com/domino14/macondo/move"
)

const (
	perCriterion = 8
	threatCount  = 10
	criteriaKept = 6*perCriterion + 1
	boardSide    = 15
)

type squares [4]uint64

type threat struct {
	value   int
	squares squares
}

type facts struct {
	threats  []threat
	hard     uint64
	oppStuck int
	oppRack  int
}

type criterion func(m *move.Move) int

func (s *searcher) varied(moves []*move.Move) []*move.Move {
	if len(moves) <= criteriaKept {
		return moves
	}
	var picked []*move.Move
	for _, c := range s.pos.criteria(s.pos.facts()) {
		picked = union(picked, topBy(moves, c))
	}
	return union(picked, passes(moves))
}

func (p *Position) facts() facts {
	me := p.OnTurn()
	return facts{threats: p.threats(1 - me), hard: p.stuckLetters(me), oppStuck: p.stuckValue(1 - me),
		oppRack: p.RackValue(1 - me)}
}

func (p *Position) criteria(f facts) []criterion {
	return []criterion{
		func(m *move.Move) int { return m.Score() },
		func(m *move.Move) int { return f.blocked(m) },
		func(m *move.Move) int { return p.trapped(m, f) },
		func(m *move.Move) int { return p.hardPlayed(m, f.hard) },
		func(m *move.Move) int { return yield(m) },
		func(m *move.Move) int { return p.closing(m, f) },
	}
}

func (p *Position) threats(opponent int) []threat {
	p.gen.GenAll(p.rack(opponent), false)
	var all []threat
	for _, m := range p.gen.Plays() {
		all = append(all, threat{value: p.valueFor(m, opponent), squares: squaresOf(m)})
	}
	slices.SortStableFunc(all, func(a, b threat) int { return cmp.Compare(b.value, a.value) })
	return all[:min(len(all), threatCount)]
}

func (f facts) blocked(m *move.Move) int {
	mine := squaresOf(m)
	for _, t := range f.threats {
		if mine.overlaps(t.squares) {
			return t.value
		}
	}
	return 0
}

func (p *Position) trapped(m *move.Move, f facts) int {
	opponent := 1 - p.OnTurn()
	if m.TilesPlayed() == 0 || p.Play(m) != nil {
		return 0
	}
	defer p.Undo()
	return p.stuckValue(opponent) - f.oppStuck
}

func (p *Position) hardPlayed(m *move.Move, hard uint64) int {
	value := 0
	for _, t := range m.Tiles() {
		if t != 0 && !t.IsBlanked() && hard&(1<<uint(t)) != 0 {
			value += p.ld.Score(t)
		}
	}
	return value
}

func yield(m *move.Move) int {
	if m.TilesPlayed() == 0 {
		return 0
	}
	return 100 * m.Score() / m.TilesPlayed()
}

func (p *Position) closing(m *move.Move, f facts) int {
	if m.TilesPlayed() != p.RackSize(p.OnTurn()) {
		return 0
	}
	return m.Score() + 2*f.oppRack
}

func topBy(moves []*move.Move, value criterion) []*move.Move {
	var pairs []scored
	for _, m := range moves {
		if v := value(m); v > 0 {
			pairs = append(pairs, scored{m, v})
		}
	}
	slices.SortStableFunc(pairs, func(a, b scored) int { return cmp.Compare(b.value, a.value) })
	return movesOf(pairs[:min(len(pairs), perCriterion)])
}

func passes(moves []*move.Move) []*move.Move {
	var out []*move.Move
	for _, m := range moves {
		if m.Action() == move.MoveTypePass {
			out = append(out, m)
		}
	}
	return out
}

func union(into, more []*move.Move) []*move.Move {
	for _, m := range more {
		if !slices.Contains(into, m) {
			into = append(into, m)
		}
	}
	return into
}

func squaresOf(m *move.Move) squares {
	row, col, vertical := m.CoordsAndVertical()
	var set squares
	for i, t := range m.Tiles() {
		if t != 0 {
			set.add(row+boolInt(vertical)*i, col+boolInt(!vertical)*i)
		}
	}
	return set
}

func (s *squares) add(r, c int) {
	i := r*boardSide + c
	s[i/64] |= 1 << uint(i%64)
}

func (s squares) overlaps(o squares) bool {
	return s[0]&o[0] != 0 || s[1]&o[1] != 0 || s[2]&o[2] != 0 || s[3]&o[3] != 0
}

func (s squares) within(o squares) bool {
	return s[0]&^o[0] == 0 && s[1]&^o[1] == 0 && s[2]&^o[2] == 0 && s[3]&^o[3] == 0
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
