package preendgame

import (
	"testing"
	"time"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"
	"github.com/domino14/word-golib/tilemapping"

	"gitana/kit"
)

const twoSpots = "15/15/6ESO6/15/15/15/15/15/15/15/15/15/6ESO6/15/15 Q/ 0/0 0"

const oneSpot = "15/15/15/15/15/15/15/6ESO6/15/15/15/15/15/15/15 Q/ 0/0 0"

func TestMain(m *testing.M) {
	if err := kit.Init(); err != nil {
		panic(err)
	}
	m.Run()
}

func TestPartners(t *testing.T) {
	ls := mustLetters(t)
	cases := map[string]bool{
		"UE": true, "UI": true, "UAD": true, "UA": false, "UD": false, "U": false,
		"?E": true, "?A": false, "??": true, "?AD": true, "U?": true, "UA?": true,
		"EAD": false, "": false,
	}
	for tiles, want := range cases {
		if got := ls.partnered(rackOf(t, tiles)); got != want {
			t.Errorf("%q: compañeras %v, esperado %v", tiles, got, want)
		}
	}
}

func TestCanPlaceNeedsTwoSeparateSpots(t *testing.T) {
	for cgp, want := range map[string]bool{twoSpots: true, oneSpot: false} {
		g, err := kit.FromCGP(cgp)
		if err != nil {
			t.Fatal(err)
		}
		f, err := newSpotFinder(g.Board(), mustLetters(t).q)
		if err != nil {
			t.Fatal(err)
		}
		pass := move.NewPassMove(nil, g.Alphabet())
		if got := f.canPlace(g.Board(), pass, wordOf(t, "QU")); got != want {
			t.Errorf("tablero %q: puedoponerQ %v, esperado %v", cgp, got, want)
		}
	}
}

func TestFootprintsTouchingSideBySideAreNotApart(t *testing.T) {
	a := footprint{}
	a.cells.set(7, 7, 15)
	a.halo.surround(7, 7, 15)
	side, diagonal := footprint{}, footprint{}
	side.cells.set(7, 8, 15)
	diagonal.cells.set(8, 8, 15)
	if a.apart(side) || !a.apart(diagonal) {
		t.Fatal("los lados se tocan; en diagonal no")
	}
}

func TestDrawOddsCapAtOne(t *testing.T) {
	exch := move.NewExchangeMove(wordOf(t, "QU"), nil, nil)
	cases := []struct {
		m    *move.Move
		base int
		want float64
	}{{exch, 4, 0.5}, {exch, 1, 1}, {move.NewPassMove(nil, nil), 3, 0}}
	for _, c := range cases {
		if got := drawOdds(c.m, c.base); got != c.want {
			t.Errorf("probabilidad %v, esperado %v", got, c.want)
		}
	}
}

func TestBotFinishesPairs(t *testing.T) {
	c := quick()
	for index := range 6 {
		start, ok, err := Start(index)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			continue
		}
		for seat := range 2 {
			if _, err := PlayGame(start, index, seat, c); err != nil {
				t.Fatalf("posición %d, asiento %d: %v", index, seat, err)
			}
		}
	}
}

func TestWinsByPassingAnswersInTime(t *testing.T) {
	c := quick()
	checked := 0
	for index := 0; checked < 4 && index < 60; index++ {
		g, ok := passingSpot(t, index)
		if !ok {
			continue
		}
		checked++
		b, err := New(g, c)
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		answer := b.winsByPassing(g, b.situation(g))
		t.Logf("posición %d: bolsa %d, gano pasándome %v en %v (%+v)", index, g.Bag().TilesRemaining(),
			answer, time.Since(start).Round(time.Millisecond), b.Stats)
		if time.Since(start) > c.ScanBudget+3*c.Endgame.Budget {
			t.Errorf("posición %d: tardó %v", index, time.Since(start))
		}
	}
	if checked == 0 {
		t.Fatal("no apareció ninguna posición para probar")
	}
}

func TestDealsGiveMeTheQAndTheRivalSeven(t *testing.T) {
	b := &Bot{letters: mustLetters(t)}
	unseenTiles := rackOf(t, "QUEAADRSOI")
	deals, err := b.deals(unseenTiles, 3)
	if err != nil || len(deals) == 0 {
		t.Fatalf("sin repartos: %v", err)
	}
	seen := map[string]bool{}
	for _, d := range deals {
		if d.mine.NumTiles() != 3 || d.mine.CountOf(b.letters.q) != 1 || d.theirs.NumTiles() != 7 {
			t.Fatalf("reparto mal hecho: %s / %s", d.mine.String(), d.theirs.String())
		}
		if seen[d.mine.String()] {
			t.Fatalf("reparto repetido: %s", d.mine.String())
		}
		seen[d.mine.String()] = true
	}
}

func TestDealsAreCapped(t *testing.T) {
	b := &Bot{letters: mustLetters(t)}
	deals, err := b.deals(rackOf(t, "QABCDEFGHIJLMN"), 7)
	if err != nil || len(deals) != maxDeals {
		t.Fatalf("%d repartos, esperado %d (%v)", len(deals), maxDeals, err)
	}
}

func TestBingoCheckPlaysLegalMove(t *testing.T) {
	g, ok := passingSpot(t, 21)
	if !ok {
		t.Fatal("la posición 21 ya no sirve: buscar otra con scrabble, Q no vista y voy ganando")
	}
	b, err := New(g, quick())
	if err != nil {
		t.Fatal(err)
	}
	m, err := b.Move(g)
	if err != nil {
		t.Fatal(err)
	}
	if b.Stats.BingoChecks != 1 {
		t.Fatalf("comprobaciones de scrabble: %d", b.Stats.BingoChecks)
	}
	if err := g.PlayMove(m, true, 0); err != nil {
		t.Fatalf("jugada ilegal %s: %v", m.ShortDescription(), err)
	}
}

func quick() Config {
	c := Default
	c.Endgame.Budget, c.ScanBudget = 300*time.Millisecond, 300*time.Millisecond
	return c
}

func passingSpot(t *testing.T, index int) (*game.Game, bool) {
	start, ok, err := Start(index)
	if err != nil || !ok {
		return nil, false
	}
	players, err := hastyPair(start)
	if err != nil {
		t.Fatal(err)
	}
	stop := func(g *game.Game) bool { return g.Bag().TilesRemaining() > game.RackTileLimit }
	if err := playWhile(start, players, stop); err != nil || kit.Over(start) || kit.BagEmpty(start) {
		return nil, false
	}
	ls := mustLetters(t)
	me := start.PlayerOnTurn()
	return start, ls.whereIsQ(start.RackFor(me), unseenRack(start, 1-me)) == unseen
}

func mustLetters(t *testing.T) letters {
	ls, err := newLetters()
	if err != nil {
		t.Fatal(err)
	}
	return ls
}

func rackOf(t *testing.T, tiles string) *tilemapping.Rack {
	r, err := kit.NewRack(wordOf(t, tiles)...)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func wordOf(t *testing.T, tiles string) tilemapping.MachineWord {
	var w tilemapping.MachineWord
	for _, ch := range tiles {
		ml, err := kit.Letter(string(ch))
		if err != nil {
			t.Fatal(err)
		}
		w = append(w, ml)
	}
	return w
}
