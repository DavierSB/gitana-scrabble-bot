package endgame

import (
	"github.com/domino14/macondo/move"
	"github.com/domino14/word-golib/tilemapping"
)

const (
	conservationTileWeight  = 7
	conservationValueWeight = 2
)

func (p *Position) stuckFractions() [2]float64 {
	if !p.conserve {
		return [2]float64{}
	}
	return [2]float64{p.stuckFraction(0), p.stuckFraction(1)}
}

func (p *Position) stuckFraction(player int) float64 {
	total, stuck := p.RackValue(player), p.stuckLetters(player)
	if total == 0 || stuck == 0 {
		return 0
	}
	stuck &^= p.lettersInPlays(player)
	return float64(p.lettersValue(player, stuck)) / float64(total)
}

func (p *Position) lettersInPlays(player int) uint64 {
	p.gen.GenAll(p.rack(player), false)
	var used uint64
	for _, m := range p.gen.Plays() {
		for _, t := range m.Tiles() {
			if t != 0 && !t.IsBlanked() {
				used |= 1 << uint(t)
			}
		}
	}
	return used
}

func (p *Position) conservation(m *move.Move, frac float64) int {
	if frac == 0 {
		return 0
	}
	if m.Action() == move.MoveTypePass {
		return int(float64(p.RackValue(0)+p.RackValue(1)) * frac)
	}
	weight := conservationTileWeight*m.TilesPlayed() + conservationValueWeight*playedFaceValue(m, p.ld)
	return int(float64(weight) * frac)
}

func playedFaceValue(m *move.Move, ld *tilemapping.LetterDistribution) int {
	value := 0
	for _, t := range m.Tiles() {
		if t != 0 && !t.IsBlanked() {
			value += ld.Score(t)
		}
	}
	return value
}
