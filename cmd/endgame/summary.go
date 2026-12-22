package main

import (
	"fmt"
	"strings"
	"time"
)

type pick struct {
	name   string
	choice choice
	value  verdict
}

type outcome struct {
	best  verdict
	tiles int
	picks []pick
}

func (o outcome) complete() bool {
	complete := o.best.Complete
	for _, p := range o.picks {
		complete = complete && p.value.Complete
	}
	return complete
}

func (o outcome) print() {
	var b strings.Builder
	fmt.Fprintf(&b, "  => %d fichas | exacto %+d", o.tiles, o.best.Spread)
	for _, p := range o.picks {
		fmt.Fprintf(&b, " | %s %+d (pierde %d; %s, %s)", p.name, p.value.Spread,
			o.best.Spread-p.value.Spread, p.choice.detail, ms(p.choice.elapsed))
	}
	if !o.complete() {
		b.WriteString("  (exacto incompleto: no cuenta)")
	}
	fmt.Println(b.String())
}

type tally struct {
	name    string
	hits    int
	loss    int
	flips   int
	better  int
	worse   int
	elapsed time.Duration
	slowest time.Duration
}

func (t *tally) add(best verdict, p pick, baseline verdict) {
	loss := best.Spread - p.value.Spread
	t.loss += loss
	t.hits += boolInt(loss <= 0)
	t.flips += boolInt(sign(best.Spread) != sign(p.value.Spread))
	t.better += boolInt(p.value.Spread > baseline.Spread)
	t.worse += boolInt(p.value.Spread < baseline.Spread)
	t.elapsed += p.choice.elapsed
	t.slowest = max(t.slowest, p.choice.elapsed)
}

func (t tally) print(n int) {
	f := float64(n)
	fmt.Printf("%-10s  %5.0f%%  %13.1f  %7d  %10d / %-4d  %12s  %7s\n", t.name, 100*float64(t.hits)/f,
		float64(t.loss)/f, t.flips, t.better, t.worse, ms(t.elapsed/time.Duration(n)), ms(t.slowest))
}

type summary struct {
	judged  int
	skipped int
	tallies []tally
}

func newSummary(cs []candidate) *summary {
	s := &summary{tallies: make([]tally, len(cs))}
	for i, c := range cs {
		s.tallies[i].name = c.name
	}
	return s
}

func (s *summary) add(o outcome) {
	if !o.complete() {
		s.skipped++
		return
	}
	s.judged++
	baseline := o.picks[len(o.picks)-1].value
	for i, p := range o.picks {
		s.tallies[i].add(o.best, p, baseline)
	}
}

func (s *summary) print() {
	fmt.Printf("\nFinales juzgados: %d (descartados por exacto incompleto: %d)\n", s.judged, s.skipped)
	if s.judged == 0 {
		return
	}
	fmt.Println("\ncandidato   óptima  pérdida media  cambios  mejor/peor que hasty  tiempo medio   máximo")
	for _, t := range s.tallies {
		t.print(s.judged)
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func sign(x int) int {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	}
	return 0
}
