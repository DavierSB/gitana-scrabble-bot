package main

import (
	"fmt"
	"math"
	"time"
)

type matchup struct {
	n     int
	winsA int
	ties  int
	winsB int
	sum   float64
	sumSq float64
}

func (m *matchup) add(diff int) {
	m.n++
	m.winsA += boolInt(diff > 0)
	m.ties += boolInt(diff == 0)
	m.winsB += boolInt(diff < 0)
	m.sum += float64(diff)
	m.sumSq += float64(diff * diff)
}

func (m matchup) meanText() string {
	n := float64(m.n)
	mean := m.sum / n
	if m.n < 2 {
		return fmt.Sprintf("%+.1f", mean)
	}
	variance := (m.sumSq - n*mean*mean) / (n - 1)
	return fmt.Sprintf("%+.1f ± %.1f", mean, 1.96*math.Sqrt(max(variance, 0)/n))
}

type standings struct {
	names    []string
	matchups map[[2]int]*matchup
	thinking []thinking
}

func newStandings(cs []candidate) *standings {
	s := &standings{matchups: map[[2]int]*matchup{}, thinking: make([]thinking, len(cs))}
	for _, c := range cs {
		s.names = append(s.names, c.name)
	}
	return s
}

func (s *standings) think(first, second int, rec gameRecord) {
	for side, who := range [2]int{first, second} {
		t := &s.thinking[who]
		t.Moves += rec.Think[side].Moves
		t.Total += rec.Think[side].Total
		t.Slowest = max(t.Slowest, rec.Think[side].Slowest)
	}
}

func (s *standings) add(a, b, spreadA, spreadB int) {
	if a > b {
		a, b, spreadA, spreadB = b, a, spreadB, spreadA
	}
	m, ok := s.matchups[[2]int{a, b}]
	if !ok {
		m = &matchup{}
		s.matchups[[2]int{a, b}] = m
	}
	m.add(spreadA - spreadB)
}

func (s *standings) print(completed int) {
	fmt.Printf("\n== Clasificación (%d finales completos)\n", completed)
	fmt.Printf("%-26s  %7s  %6s  %6s  %6s  %s\n", "enfrentamiento (A vs B)", "finales", "gana A", "empate", "gana B", "diferencia media A−B (95%)")
	for a := range s.names {
		for b := a + 1; b < len(s.names); b++ {
			s.printMatchup(a, b)
		}
	}
	s.printThinking()
	fmt.Println()
}

func (s *standings) printMatchup(a, b int) {
	m, ok := s.matchups[[2]int{a, b}]
	if !ok {
		return
	}
	fmt.Printf("%-26s  %7d  %6d  %6d  %6d  %s\n", s.names[a]+" vs "+s.names[b], m.n, m.winsA,
		m.ties, m.winsB, m.meanText())
}

func (s *standings) printThinking() {
	fmt.Printf("%-12s  %8s  %12s  %8s\n", "tiempo", "jugadas", "media/jugada", "máximo")
	for i, t := range s.thinking {
		if t.Moves == 0 {
			continue
		}
		fmt.Printf("%-12s  %8d  %12s  %8s\n", s.names[i], t.Moves, ms(t.Total/time.Duration(t.Moves)), ms(t.Slowest))
	}
}
