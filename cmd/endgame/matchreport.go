package main

import (
	"fmt"

	"gitana/kit"
)

type matchReport struct {
	name   string
	total  int
	every  int
	tally  kit.Tally
	played int
}

func newMatchReport(name string, total, every int, done []matchRecord) *matchReport {
	r := &matchReport{name: name, total: total, every: max(every, 1)}
	for _, rec := range done {
		r.add(rec, false)
	}
	return r
}

func (r *matchReport) add(rec matchRecord, verbose bool) {
	r.tally.Add(rec.Spread)
	r.played++
	if !verbose {
		return
	}
	fmt.Printf("[%d/%d] %s sale %s → %+d · victorias %.1f%% ± %.1f\n", r.played, r.total, r.name,
		[2]string{"primero", "segundo"}[rec.Seat], rec.Spread, 100*r.tally.WinRate(), 100*r.tally.WinRateMargin())
	if r.played%r.every == 0 && r.played < r.total {
		r.summary()
	}
}

func (r *matchReport) summary() {
	if r.played == 0 {
		return
	}
	t := &r.tally
	fmt.Printf("\n== Tras %d partidas: %s gana el %.1f%% ± %.1f · diferencia media %+.1f ± %.1f\n", r.played, r.name,
		100*t.WinRate(), 100*t.WinRateMargin(), t.MeanSpread(), t.SpreadMargin())
	fmt.Printf("   %s\n\n", kit.Verdict(t))
}
