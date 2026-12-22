package stuckletters

import (
	"github.com/domino14/macondo/board"
	"github.com/domino14/macondo/move"
	"github.com/domino14/macondo/movegen"
	"github.com/domino14/word-golib/tilemapping"

	"gitana/kit"
)

type spotCounter struct {
	letter      tilemapping.MachineLetter
	rack        *tilemapping.Rack
	board       *board.GameBoard
	gen         *movegen.GordonGenerator
	fingerprint uint64
	spots       int
}

func newSpotCounter(letter tilemapping.MachineLetter) (*spotCounter, error) {
	rack, err := kit.NewRack(letter, kit.Blank)
	return &spotCounter{letter: letter, rack: rack}, err
}

func (s *spotCounter) count(b *board.GameBoard) int {
	if f := fingerprint(b); b != s.board || f != s.fingerprint {
		s.refresh(b, f)
	}
	return s.spots
}

func (s *spotCounter) refresh(b *board.GameBoard, f uint64) {
	s.bind(b)
	s.fingerprint = f
	s.gen.GenAll(s.rack, false)
	s.spots = len(squaresOf(s.gen.Plays(), s.letter))
}

func (s *spotCounter) bind(b *board.GameBoard) {
	if b == s.board {
		return
	}
	gen, err := kit.NewGenerator(b)
	if err != nil {
		panic(err)
	}
	s.board, s.gen = b, gen
}

func squaresOf(plays []*move.Move, letter tilemapping.MachineLetter) map[[2]int]bool {
	squares := map[[2]int]bool{}
	for _, m := range plays {
		if square, ok := squareOf(m, letter); ok {
			squares[square] = true
		}
	}
	return squares
}

func squareOf(m *move.Move, letter tilemapping.MachineLetter) ([2]int, bool) {
	row, col, vertical := m.CoordsAndVertical()
	for i, t := range m.Tiles() {
		if t == letter {
			return step(row, col, vertical, i), true
		}
	}
	return [2]int{}, false
}

func step(row, col int, vertical bool, i int) [2]int {
	if vertical {
		return [2]int{row + i, col}
	}
	return [2]int{row, col + i}
}

const (
	fnvOffset uint64 = 14695981039346656037
	fnvPrime  uint64 = 1099511628211
)

func fingerprint(b *board.GameBoard) uint64 {
	h := fnvOffset
	for row := range b.Dim() {
		for col := range b.Dim() {
			h = (h ^ uint64(b.GetLetter(row, col))) * fnvPrime
		}
	}
	return h
}
