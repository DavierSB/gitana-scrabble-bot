package stuckletters

import (
	"github.com/domino14/word-golib/tilemapping"

	"gitana/kit"
)

type Spec struct {
	Letter  string
	Partner string
}

var Q = Spec{Letter: "Q", Partner: "U"}

type tiles struct {
	letter  tilemapping.MachineLetter
	partner tilemapping.MachineLetter
}

func (s Spec) tiles() (tiles, error) {
	letter, err := kit.Letter(s.Letter)
	if err != nil {
		return tiles{}, err
	}
	partner, err := kit.Letter(s.Partner)
	return tiles{letter: letter, partner: partner}, err
}
