package main

import (
	"fmt"
	"time"

	"gitana/preendgame"
)

type report struct {
	total   int
	every   int
	skipped int
	shown   int
	wins    sample
	points  sample
	flips   [3]int
	won     float64
	stuck   [2]int
	stats   preendgame.Stats
}

func newReport(total, every int) *report {
	return &report{total: total, every: max(every, 1)}
}

func (r *report) resume(done []pairRecord) map[int]bool {
	finished := map[int]bool{}
	for _, rec := range done {
		if !finished[rec.Index] {
			finished[rec.Index] = true
			r.add(rec, false)
		}
	}
	return finished
}

func (r *report) add(rec pairRecord, verbose bool) {
	if rec.Skipped {
		r.skipped++
		return
	}
	r.count(rec)
	r.line(verbose, "[%d/%d] posición %d · A en el asiento 1 %+d, en el 2 %+d → %s · vueltas A %d, B %d, igual %d · victorias A−B por posición %s · puntos por par %s · A cambió la Q %d (por la regla %d), pasó por ganar %d, scrabbles en vez de pasar %d · %s\n",
		r.pairs(), r.total, rec.Index+1, rec.Games[0].Spread, rec.Games[1].Spread, flipText(rec.wins()),
		r.flips[0], r.flips[2], r.flips[1], r.wins.percentText(), r.points.meanText(),
		r.stats.ExchangedQ, r.stats.DumpedQ, r.stats.Passes, r.stats.Bingos, rec.Elapsed.Round(time.Second))
	if verbose && r.pairs()%r.every == 0 {
		r.summary()
	}
}

func (r *report) count(rec pairRecord) {
	r.wins.add(rec.wins())
	r.points.add(float64(rec.sum()))
	r.flips[outcome(rec.wins())]++
	for _, g := range rec.Games {
		r.won += won(g.Spread)
		r.stuck[0] += boolInt(g.QStuck[0])
		r.stuck[1] += boolInt(g.QStuck[1])
		r.stats.Merge(g.Stats)
	}
}

func (r *report) pairs() int {
	return r.wins.n
}

func (r *report) done() int {
	return r.pairs()
}

func (r *report) games() int {
	return 2 * r.pairs()
}

func (r *report) line(verbose bool, format string, args ...any) {
	if verbose {
		fmt.Printf(format, args...)
	}
}

func (r *report) final() {
	if r.shown != r.pairs() || r.shown == 0 {
		r.summary()
	}
}

func (r *report) summary() {
	r.shown = r.pairs()
	if r.pairs() == 0 {
		fmt.Printf("\n== Aún no hay pares completos (%d posiciones saltadas).\n\n", r.skipped)
		return
	}
	fmt.Printf("\n== Tras %d pares (%d partidas; %d posiciones saltadas porque la Q ya había salido)\n", r.pairs(), r.games(), r.skipped)
	fmt.Printf("   Victorias (medida principal): A da la vuelta a %d posiciones, B a %d, mismo resultado en %d · victorias de A − B por posición %s\n",
		r.flips[0], r.flips[2], r.flips[1], r.wins.percentText())
	fmt.Printf("   %s\n", verdict(r.wins))
	fmt.Printf("   Puntos (secundario): diferencia media por par %s · A gana el %.1f%% de las partidas\n",
		r.points.meanText(), 100*r.won/float64(r.games()))
	fmt.Printf("   Q trabada al terminar: A en el %.1f%% de sus partidas, B en el %.1f%%\n",
		percent(r.stuck[0], r.games()), percent(r.stuck[1], r.games()))
	r.rules()
	fmt.Println()
}

func (r *report) rules() {
	s := r.stats
	fmt.Printf("   Reglas de A: %d turnos con la Q en juego y bolsa ≤ 14; jugó distinto de HastyBot en %d (con la Q en el atril %d)\n",
		s.Turns, s.Changed, s.ChangedWithQ)
	fmt.Printf("   A cambió la Q %d veces (%d por la regla, donde HastyBot no la habría cambiado) · pasó porque pasando gana %d veces (%.1f%% de las partidas)\n",
		s.ExchangedQ, s.DumpedQ, s.Passes, percent(s.Passes, r.games()))
	fmt.Printf("   Gano pasándome: %d comprobaciones; voy ganando en %d; fase 1: el rival se pone delante %d, sin tiempo %d; fase 2: no gano %d; pases %d\n",
		s.PassChecks, s.Ahead, s.ScanBlocked, s.ScanTimeouts, s.EndgameLost, s.Passes)
	fmt.Printf("   Scrabble en vez de pasar: %d comprobaciones, %d jugados (gana el final con el peor reparto de la Q)\n",
		s.BingoChecks, s.Bingos)
	fmt.Printf("   Tiempo de A con bolsa 1–14: media %s, máximo %s · gano pasándome: media %s, máximo %s\n",
		ms(s.Think.Mean()), ms(s.Think.Slowest), ms(s.PassThink.Mean()), ms(s.PassThink.Slowest))
	fmt.Printf("   Tiempo de la comprobación del scrabble: media %s, máximo %s\n", ms(s.BingoThink.Mean()), ms(s.BingoThink.Slowest))
}

func verdict(s sample) string {
	mean, margin := s.mean(), s.margin()
	switch {
	case s.n < 2:
		return "veredicto: aún pocos pares"
	case mean-margin > 0:
		return "veredicto: A gana más partidas que B con seguridad (95%)"
	case mean+margin < 0:
		return "veredicto: A gana menos partidas que B con seguridad (95%)"
	}
	return "veredicto: aún no se distinguen (el margen cruza el cero)"
}

func flipText(w float64) string {
	switch {
	case w > 0:
		return "A da la vuelta"
	case w < 0:
		return "B da la vuelta"
	}
	return "mismo resultado"
}

func outcome(w float64) int {
	switch {
	case w > 0:
		return 0
	case w == 0:
		return 1
	}
	return 2
}

func won(spread int) float64 {
	switch {
	case spread > 0:
		return 1
	case spread == 0:
		return 0.5
	}
	return 0
}

func percent(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return 100 * float64(part) / float64(whole)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func ms(d time.Duration) string {
	return fmt.Sprintf("%d ms", d.Milliseconds())
}
