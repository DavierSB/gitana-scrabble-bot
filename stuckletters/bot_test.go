package stuckletters

import (
	"testing"

	"github.com/domino14/macondo/board"
	"github.com/domino14/macondo/game"

	"gitana/kit"
)

func TestMain(m *testing.M) {
	if err := kit.Init(); err != nil {
		panic(err)
	}
	m.Run()
}

func TestBotWithCostsPlaysFullGames(t *testing.T) {
	err := kit.Match(4, 2, Bot(Q, flatTable(10)), kit.Hasty(), func(g *game.Game, seatA int) {
		if !kit.Over(g) {
			t.Error("partida sin terminar")
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSpotsFindRoomForQueso(t *testing.T) {
	g, err := kit.FromCGP("15/15/15/15/15/15/15/6ESO6/15/15/15/15/15/15/15 Q/ 0/0 0")
	if err != nil {
		t.Fatal(err)
	}
	if spotsOf(t, g.Board()) == 0 {
		t.Fatal("QUESO cabe delante de ESO")
	}
}

func TestNoSpotsOnAnEmptyBoard(t *testing.T) {
	g, err := kit.NewGame()
	if err != nil {
		t.Fatal(err)
	}
	if n := spotsOf(t, g.Board()); n != 0 {
		t.Fatalf("%d huecos para la Q con dos fichas en un tablero vacío", n)
	}
}

func spotsOf(t *testing.T, b *board.GameBoard) int {
	q, err := kit.Letter("Q")
	if err != nil {
		t.Fatal(err)
	}
	counter, err := newSpotCounter(q)
	if err != nil {
		t.Fatal(err)
	}
	return counter.count(b)
}

func flatTable(cost float64) *Table {
	t := NewTable()
	for bag := range uint8(4) {
		for partners := range uint8(4) {
			for spots := range uint8(3) {
				t.Set(Key{Bag: bag, Partners: partners, Spots: spots}, cost)
				t.Set(Key{Bag: bag, Partners: partners, Spots: spots, PartnerKept: true}, cost)
			}
		}
	}
	return t
}
