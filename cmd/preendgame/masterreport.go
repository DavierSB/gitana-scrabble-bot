package main

import (
	"fmt"
	"math"
	"time"

	"gitana/kit"
)

type masterReport struct {
	total    int
	every    int
	shown    int
	outcomes [3]int
	win      sample
	spread   sample
	sides    [2]totals
	expected [3]float64
	slowest  time.Duration
	elapsed  time.Duration
}

type totals struct {
	points, bingos, placed, exchanged, left, drawn int
	a, s, blanks                                   int
	qDrawn, qFirst, qAfterDump, qStuck             int
}

func newMasterReport(total, every int) (*masterReport, error) {
	r := &masterReport{total: total, every: max(every, 1)}
	for i, name := range []string{"A", "S", "?"} {
		share, err := shareOf(name)
		if err != nil {
			return nil, err
		}
		r.expected[i] = share
	}
	return r, nil
}

func (r *masterReport) resume(done []masterRecord) map[int]bool {
	finished := map[int]bool{}
	for _, rec := range done {
		if !finished[rec.Index] {
			finished[rec.Index] = true
			r.add(rec, false)
		}
	}
	return finished
}

func (r *masterReport) add(rec masterRecord, verbose bool) {
	r.count(rec)
	if !verbose {
		return
	}
	fmt.Printf("[%d/%d] partida %d · bot en el asiento %d: %d a %d (%+d) · bot gana el %s · %s\n",
		r.done(), r.total, rec.Index+1, rec.BotSeat+1, rec.Bot.Points, rec.Master.Points, rec.spread(),
		r.win.percentPlain(), rec.Elapsed.Round(time.Second))
	if r.done()%r.every == 0 {
		r.summary()
	}
}

func (r *masterReport) count(rec masterRecord) {
	r.outcomes[outcome(float64(rec.spread()))]++
	r.win.add(won(rec.spread()))
	r.spread.add(float64(rec.spread()))
	r.sides[0].add(rec.Bot)
	r.sides[1].add(rec.Master)
	r.slowest = max(r.slowest, rec.Slowest)
	r.elapsed += rec.Elapsed
}

func (r *masterReport) done() int {
	return r.win.n
}

func (r *masterReport) final() {
	if r.shown != r.done() || r.shown == 0 {
		r.summary()
	}
}

func (r *masterReport) summary() {
	r.shown = r.done()
	if r.done() == 0 {
		fmt.Printf("\n== Aún no hay partidas completas.\n\n")
		return
	}
	n := r.done()
	fmt.Printf("\n== Tras %d partidas (bot / Máster)\n", n)
	fmt.Printf("   Victorias: %d / %d, empates %d · el bot gana el %s · Elo del bot − Elo del Máster: %s\n",
		r.outcomes[0], r.outcomes[2], r.outcomes[1], r.win.percentPlain(), eloText(r.win))
	b, m := r.sides[0], r.sides[1]
	fmt.Printf("   Puntos: %d / %d (%s / %s por partida) · diferencia media del bot %s\n",
		b.points, m.points, perGame(b.points, n), perGame(m.points, n), r.spread.meanText())
	fmt.Printf("   Scrabbles: %d / %d (%s / %s por partida)\n", b.bingos, m.bingos, perGame(b.bingos, n), perGame(m.bingos, n))
	r.tiles()
	r.q()
	fmt.Printf("   Tiempo: jugada más lenta del bot %s · partida media %s\n\n", ms(r.slowest), (r.elapsed / time.Duration(n)).Round(time.Second))
}

func (r *masterReport) tiles() {
	n := r.done()
	for i, name := range []string{"bot", "Máster"} {
		t := r.sides[i]
		fmt.Printf("   Fichas por la mano del %s: %d (%s por partida) = colocadas %d + cambiadas %d + en el atril al final %d\n",
			name, t.drawn, perGame(t.drawn, n), t.placed, t.exchanged, t.left)
	}
	fmt.Println("   Fichas robadas, por cada 100 que pasaron por la mano (bot / Máster / en la bolsa inicial):")
	b, m := r.sides[0], r.sides[1]
	r.letter(0, "A", b.a, m.a)
	r.letter(1, "S", b.s, m.s)
	r.letter(2, "comodín", b.blanks, m.blanks)
}

func (r *masterReport) letter(i int, name string, bot, master int) {
	fmt.Printf("     %-8s %d / %d veces · %.2f / %.2f / %.2f\n", name, bot, master,
		per100(bot, r.sides[0].drawn), per100(master, r.sides[1].drawn), 100*r.expected[i])
}

func (r *masterReport) q() {
	n := r.done()
	b, m := r.sides[0], r.sides[1]
	fmt.Printf("   Q (partidas, bot / Máster): le tocó %d / %d · le tocó la primera vez %d / %d (%.1f%% / %.1f%%)\n",
		b.qDrawn, m.qDrawn, b.qFirst, m.qFirst, percent(b.qFirst, n), percent(m.qFirst, n))
	fmt.Printf("     le tocó después de que el rival la cambiara %d / %d · trabada al final %d / %d (%.1f%% / %.1f%%)\n",
		b.qAfterDump, m.qAfterDump, b.qStuck, m.qStuck, percent(b.qStuck, n), percent(m.qStuck, n))
}

func (t *totals) add(s side) {
	t.points += s.Points
	t.bingos += s.Bingos
	t.placed += s.Placed
	t.exchanged += s.Exchanged
	t.left += s.Left
	t.drawn += s.Drawn
	t.a += s.A
	t.s += s.S
	t.blanks += s.Blanks
	t.qDrawn += boolInt(s.QDrawn)
	t.qFirst += boolInt(s.QFirst)
	t.qAfterDump += boolInt(s.QAfterDump)
	t.qStuck += boolInt(s.QStuck)
}

func eloText(s sample) string {
	if s.n < 2 {
		return "aún pocas partidas"
	}
	p, m := s.mean(), s.margin()
	return fmt.Sprintf("%s (95%%: de %s a %s)", elo(p), elo(p-m), elo(p+m))
}

func elo(p float64) string {
	p = min(max(p, 0.001), 0.999)
	return fmt.Sprintf("%+.0f", 400*math.Log10(p/(1-p)))
}

func shareOf(name string) (float64, error) {
	ld, err := kit.Distribution()
	if err != nil {
		return 0, err
	}
	ml := kit.Blank
	if name != "?" {
		if ml, err = kit.Letter(name); err != nil {
			return 0, err
		}
	}
	return float64(ld.Distribution()[ml]) / float64(ld.NumTotalLetters()), nil
}

func perGame(x, n int) string {
	return fmt.Sprintf("%.1f", float64(x)/float64(n))
}

func per100(x, of int) float64 {
	if of == 0 {
		return 0
	}
	return 100 * float64(x) / float64(of)
}
