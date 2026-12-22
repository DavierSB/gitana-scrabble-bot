package stuckletters

import (
	"math"
	"testing"
)

func TestKeptLetterIsMine(t *testing.T) {
	h := draw{kept: 1, drawn: 3, unseenTiles: 20, rivalRack: 7}.holdings()
	if h.Mine != 1 || h.Theirs != 0 {
		t.Fatalf("%+v", h)
	}
}

func TestUnseenLetterSplitsByDraws(t *testing.T) {
	h := draw{unseen: 1, drawn: 5, unseenTiles: 20, rivalRack: 7}.holdings()
	if !near(h.Mine, 0.25) || !near(h.Theirs, 0.75*7/15) {
		t.Fatalf("%+v", h)
	}
}

func TestExchangedLetterGoesToRivalOrBag(t *testing.T) {
	h := draw{returned: 1, exchanged: 2, drawn: 2, unseenTiles: 14, rivalRack: 7}.holdings()
	if h.Mine != 0 || !near(h.Theirs, 0.5) {
		t.Fatalf("%+v", h)
	}
}

func near(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}
