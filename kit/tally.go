package kit

import "math"

const z95 = 1.96

type Tally struct {
	spreads []float64
	wins    float64
}

func (t *Tally) Add(spread int) {
	t.spreads = append(t.spreads, float64(spread))
	t.wins += winValue(spread)
}

func (t *Tally) Games() int {
	return len(t.spreads)
}

func (t *Tally) WinRate() float64 {
	return t.wins / float64(t.Games())
}

func (t *Tally) WinRateMargin() float64 {
	p := t.WinRate()
	return z95 * math.Sqrt(p*(1-p)/float64(t.Games()))
}

func (t *Tally) MeanSpread() float64 {
	return mean(t.spreads)
}

func (t *Tally) SpreadMargin() float64 {
	return z95 * stdDev(t.spreads) / math.Sqrt(float64(t.Games()))
}

func winValue(spread int) float64 {
	switch {
	case spread > 0:
		return 1
	case spread == 0:
		return 0.5
	}
	return 0
}

func mean(xs []float64) float64 {
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

func stdDev(xs []float64) float64 {
	m, sum := mean(xs), 0.0
	for _, x := range xs {
		sum += (x - m) * (x - m)
	}
	return math.Sqrt(sum / float64(len(xs)-1))
}
