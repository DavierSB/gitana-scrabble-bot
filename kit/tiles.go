package kit

import (
	"github.com/domino14/word-golib/tilemapping"
)

const Blank tilemapping.MachineLetter = 0

func Letter(s string) (tilemapping.MachineLetter, error) {
	if err := ready(); err != nil {
		return 0, err
	}
	return rules.LetterDistribution().TileMapping().Val(s)
}

func Count(word tilemapping.MachineWord, letter tilemapping.MachineLetter) int {
	n := 0
	for _, t := range word {
		if t == letter {
			n++
		}
	}
	return n
}

func Unseen(bag *tilemapping.Bag, oppRack *tilemapping.Rack, letter tilemapping.MachineLetter) int {
	return Count(bag.Tiles(), letter) + oppRack.CountOf(letter)
}

func NewRack(letters ...tilemapping.MachineLetter) (*tilemapping.Rack, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	r := tilemapping.NewRack(rules.LetterDistribution().TileMapping())
	r.Set(letters)
	return r, nil
}

func Distribution() (*tilemapping.LetterDistribution, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	return rules.LetterDistribution(), nil
}
