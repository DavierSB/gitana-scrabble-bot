package main

import (
	"fmt"
	"math"
)

type sample struct {
	n     int
	sum   float64
	sumSq float64
}

func (s *sample) add(x float64) {
	s.n++
	s.sum += x
	s.sumSq += x * x
}

func (s sample) mean() float64 {
	return s.sum / float64(s.n)
}

func (s sample) margin() float64 {
	if s.n < 2 {
		return math.Inf(1)
	}
	n, m := float64(s.n), s.mean()
	variance := (s.sumSq - n*m*m) / (n - 1)
	return 1.96 * math.Sqrt(max(variance, 0)/n)
}

func (s sample) meanText() string {
	if s.n < 2 {
		return fmt.Sprintf("%+.1f", s.mean())
	}
	return fmt.Sprintf("%+.1f ± %.1f", s.mean(), s.margin())
}

func (s sample) percentText() string {
	if s.n < 2 {
		return fmt.Sprintf("%+.1f%%", 100*s.mean())
	}
	return fmt.Sprintf("%+.1f%% ± %.1f", 100*s.mean(), 100*s.margin())
}

func (s sample) percentPlain() string {
	if s.n < 2 {
		return fmt.Sprintf("%.1f%%", 100*s.mean())
	}
	return fmt.Sprintf("%.1f%% ± %.1f", 100*s.mean(), 100*s.margin())
}
