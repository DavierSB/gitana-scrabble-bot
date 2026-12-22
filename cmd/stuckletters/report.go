package main

import (
	"fmt"
	"io"

	"github.com/domino14/macondo/game"
	"github.com/domino14/word-golib/tilemapping"

	"gitana/kit"
	"gitana/stuckletters"
)

type report struct {
	spec   stuckletters.Spec
	letter tilemapping.MachineLetter
	tally  kit.Tally
	stuck  [2]int
}

func newReport(spec stuckletters.Spec) (*report, error) {
	letter, err := kit.Letter(spec.Letter)
	return &report{spec: spec, letter: letter}, err
}

func (r *report) record(g *game.Game, seatA int) {
	r.tally.Add(kit.Spread(g, seatA))
	r.countStuck(g, seatA, 0)
	r.countStuck(g, 1-seatA, 1)
}

func (r *report) countStuck(g *game.Game, seat, side int) {
	if g.RackFor(seat).Has(r.letter) {
		r.stuck[side]++
	}
}

func (r *report) print(w io.Writer) {
	t := &r.tally
	fmt.Fprintf(w, "Partidas: %d\n", t.Games())
	fmt.Fprintf(w, "Victorias del bot nuevo: %.1f%% ± %.1f\n", 100*t.WinRate(), 100*t.WinRateMargin())
	fmt.Fprintf(w, "Diferencia media: %+.1f ± %.1f\n", t.MeanSpread(), t.SpreadMargin())
	fmt.Fprintf(w, "Terminan con la %s en el atril: nuevo %s, HastyBot %s\n",
		r.spec.Letter, r.percent(r.stuck[0]), r.percent(r.stuck[1]))
}

func (r *report) percent(n int) string {
	return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(r.tally.Games()))
}
