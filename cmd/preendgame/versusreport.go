package main

import (
	"fmt"

	"gitana/kit"
)

type versusReport struct {
	total  int
	every  int
	tally  kit.Tally
	played int
}

func newVersusReport(total, every int, done []versusRecord) *versusReport {
	r := &versusReport{total: total, every: max(every, 1)}
	for _, rec := range done {
		r.add(rec, false)
	}
	return r
}

func (r *versusReport) add(rec versusRecord, verbose bool) {
	r.tally.Add(rec.Spread)
	r.played++
	if !verbose {
		return
	}
	fmt.Printf("[%d/%d] Gitana sale %s → %+d · victorias %.1f%% ± %.1f\n", r.played, r.total,
		[2]string{"primero", "segundo"}[rec.Seat], rec.Spread, 100*r.tally.WinRate(), 100*r.tally.WinRateMargin())
	if r.played%r.every == 0 && r.played < r.total {
		r.summary()
	}
}

func (r *versusReport) summary() {
	if r.played == 0 {
		return
	}
	t := &r.tally
	fmt.Printf("\n== Tras %d partidas: Gitana gana el %.1f%% ± %.1f\n", r.played, 100*t.WinRate(), 100*t.WinRateMargin())
	fmt.Printf("   %s\n\n", kit.Verdict(t))
}
