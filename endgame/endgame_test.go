package endgame

import (
	"testing"
	"time"

	"github.com/domino14/macondo/game"

	"gitana/kit"
)

func TestMain(m *testing.M) {
	if err := kit.Init(); err != nil {
		panic(err)
	}
	m.Run()
}

func TestPlayoutLeavesPositionUntouched(t *testing.T) {
	pos, err := NewPosition(newEndgame(t))
	if err != nil {
		t.Fatal(err)
	}
	player, spread, tiles := pos.OnTurn(), pos.Spread(0), pos.RackSize(0)+pos.RackSize(1)
	pos.Playout(player)
	if pos.OnTurn() != player || pos.Spread(0) != spread || pos.RackSize(0)+pos.RackSize(1) != tiles {
		t.Fatal("el playout no deshizo sus jugadas")
	}
}

func TestSearchPlaysLegalMoveInTime(t *testing.T) {
	g := newEndgame(t)
	c := Default
	c.Budget = 500 * time.Millisecond
	r, err := Search(g, c)
	if err != nil {
		t.Fatal(err)
	}
	if r.Move == nil || r.Depth < 1 || r.Elapsed > 5*time.Second {
		t.Fatalf("resultado inesperado: %+v", r)
	}
	if err := g.Copy().PlayMove(r.Move, false, 0); err != nil {
		t.Fatalf("jugada ilegal %s: %v", r.Move.ShortDescription(), err)
	}
}

func TestAdaptiveSearchPlaysLegalMoveInTime(t *testing.T) {
	g := newEndgame(t)
	c := Adaptive
	c.Budget = 500 * time.Millisecond
	r, err := Search(g, c)
	if err != nil {
		t.Fatal(err)
	}
	if r.Move == nil || r.Elapsed > 5*time.Second {
		t.Fatalf("resultado inesperado: %+v", r)
	}
	if err := g.Copy().PlayMove(r.Move, false, 0); err != nil {
		t.Fatalf("jugada ilegal %s: %v", r.Move.ShortDescription(), err)
	}
}

func TestVariedSearchPlaysLegalMoveInTime(t *testing.T) {
	g := newEndgame(t)
	c := Varied
	c.Budget = 500 * time.Millisecond
	r, err := Search(g, c)
	if err != nil {
		t.Fatal(err)
	}
	if r.Move == nil || r.Elapsed > 5*time.Second {
		t.Fatalf("resultado inesperado: %+v", r)
	}
	if err := g.Copy().PlayMove(r.Move, false, 0); err != nil {
		t.Fatalf("jugada ilegal %s: %v", r.Move.ShortDescription(), err)
	}
}

func TestEmptyBoardPlaysEveryLetter(t *testing.T) {
	g, err := kit.NewGame()
	if err != nil {
		t.Fatal(err)
	}
	if playableLetters(g.Board()) == 0 {
		t.Fatal("en un tablero vacío toda letra debería caber")
	}
}

func TestQIsStuckInFinal48(t *testing.T) {
	g, err := kit.FromCGP("3S11/HEDED8I1/1N1X9[CH]1/1L1YA6C1AJ/1I2N6A1LO/1Z1GAÑIR3L2P/RAD1F2I3C2E/E1ACAMPEN2A2A/C1T1SO1L3S2R/O1E1EH1A2Be1VA/[RR]1E1SU1R2U2U1/I4R1I2[LL]2E1/D5MAGUETOS1/O9N2O1/S14 DEOOQTU/?BENOT 370/473 0")
	if err != nil {
		t.Fatal(err)
	}
	pos, err := NewPosition(g)
	if err != nil {
		t.Fatal(err)
	}
	q, err := kit.Letter("Q")
	if err != nil {
		t.Fatal(err)
	}
	if pos.stuckLetters(pos.OnTurn())&(1<<uint(q)) == 0 {
		t.Fatal("la Q de DEOOQTU debería estar trabada")
	}
}

func TestAdaptiveReplySearchPlaysLegalMoveInTime(t *testing.T) {
	g := newEndgame(t)
	c := AdaptiveReply
	c.Budget = 500 * time.Millisecond
	r, err := Search(g, c)
	if err != nil {
		t.Fatal(err)
	}
	if r.Move == nil || r.Elapsed > 5*time.Second {
		t.Fatalf("resultado inesperado: %+v", r)
	}
	if err := g.Copy().PlayMove(r.Move, false, 0); err != nil {
		t.Fatalf("jugada ilegal %s: %v", r.Move.ShortDescription(), err)
	}
}

func TestAdaptiveMixedSearchPlaysLegalMoveInTime(t *testing.T) {
	g := newEndgame(t)
	c := AdaptiveMixedYield
	c.Budget = 500 * time.Millisecond
	r, err := Search(g, c)
	if err != nil {
		t.Fatal(err)
	}
	if r.Move == nil || r.Elapsed > 5*time.Second {
		t.Fatalf("resultado inesperado: %+v", r)
	}
	if err := g.Copy().PlayMove(r.Move, false, 0); err != nil {
		t.Fatalf("jugada ilegal %s: %v", r.Move.ShortDescription(), err)
	}
}

func TestConservingSearchPlaysLegalMoveInTime(t *testing.T) {
	g := newEndgame(t)
	c := AdaptiveConserving
	c.Budget = 500 * time.Millisecond
	r, err := Search(g, c)
	if err != nil {
		t.Fatal(err)
	}
	if r.Move == nil || r.Elapsed > 5*time.Second {
		t.Fatalf("resultado inesperado: %+v", r)
	}
	if err := g.Copy().PlayMove(r.Move, false, 0); err != nil {
		t.Fatalf("jugada ilegal %s: %v", r.Move.ShortDescription(), err)
	}
}

func newEndgame(t *testing.T) *game.Game {
	g, _, err := kit.NextEndgame(1, kit.Hasty(), kit.Hasty())
	if err != nil {
		t.Fatal(err)
	}
	return g
}
