package endgame

import "github.com/domino14/macondo/move"

func (s *searcher) replyOrder(moves []*move.Move) []*move.Move {
	return sortedBy(moves, func(m *move.Move) int { return s.pos.replyMargin(m) })
}

func (p *Position) replyMargin(m *move.Move) int {
	mine := p.valueFor(m, p.OnTurn())
	if p.Play(m) != nil {
		return -infinity
	}
	defer p.Undo()
	if p.Over() {
		return mine
	}
	return mine - p.bestReply()
}

func (p *Position) bestReply() int {
	player := p.OnTurn()
	p.gen.GenAll(p.rack(player), false)
	best := -infinity
	for _, m := range p.gen.Plays() {
		best = max(best, p.valueFor(m, player))
	}
	return best
}
