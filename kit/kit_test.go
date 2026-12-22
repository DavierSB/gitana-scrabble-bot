package kit

import (
	"testing"

	"github.com/domino14/macondo/game"
)

func TestMain(m *testing.M) {
	if err := Init(); err != nil {
		panic(err)
	}
	m.Run()
}

func TestPlayGameEnds(t *testing.T) {
	g, err := PlayGame(Hasty(), Hasty())
	if err != nil {
		t.Fatal(err)
	}
	if !Over(g) || g.PointsFor(0)+g.PointsFor(1) < 300 {
		t.Fatalf("partida sin terminar o sin jugar: %d-%d", g.PointsFor(0), g.PointsFor(1))
	}
}

func TestMatchAlternatesSeats(t *testing.T) {
	seats := map[int]int{}
	err := Match(4, 2, Hasty(), Hasty(), func(g *game.Game, seatA int) { seats[seatA]++ })
	if err != nil {
		t.Fatal(err)
	}
	if seats[0] != 2 || seats[1] != 2 {
		t.Fatalf("asientos de A: %v", seats)
	}
}

func TestSimulateRanksPlays(t *testing.T) {
	g, err := NewGame()
	if err != nil {
		t.Fatal(err)
	}
	b, err := Hasty()(g)
	if err != nil {
		t.Fatal(err)
	}
	simmed, err := Simulate(g, TopPlays(b, 3), 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(simmed) != 3 {
		t.Fatalf("%d jugadas simuladas", len(simmed))
	}
}

func TestLetterQ(t *testing.T) {
	q, err := Letter("Q")
	if err != nil {
		t.Fatal(err)
	}
	if q == Blank {
		t.Fatal("la Q no puede ser el comodín")
	}
}

func TestCGPRoundTrip(t *testing.T) {
	g, _, err := NextEndgame(1, Hasty(), Hasty())
	if err != nil {
		t.Fatal(err)
	}
	position := ToCGP(g)
	parsed, err := FromCGP(position)
	if err != nil {
		t.Fatal(err)
	}
	if ToCGP(parsed) != position || !BagEmpty(parsed) || TilesOnRacks(parsed) != TilesOnRacks(g) {
		t.Fatalf("la posición no sobrevive al CGP:\n%s\n%s", position, ToCGP(parsed))
	}
}
