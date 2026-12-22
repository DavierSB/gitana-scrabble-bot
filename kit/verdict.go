package kit

import (
	"fmt"
	"math"
)

func Verdict(t *Tally) string {
	p, margin := t.WinRate(), t.WinRateMargin()
	switch {
	case p-margin > 0.5:
		return fmt.Sprintf("veredicto: gana más de la mitad con seguridad (95%%): límite inferior %.1f%%", 100*(p-margin))
	case p+margin < 0.5:
		return fmt.Sprintf("veredicto: gana menos de la mitad con seguridad (95%%): límite superior %.1f%%", 100*(p+margin))
	case p > 0.5:
		return fmt.Sprintf("veredicto: aún no es seguro; a este ritmo harían falta unas %d partidas", needed(p, t.Games()))
	}
	return "veredicto: aún no es seguro y, de momento, no va por encima del 50%"
}

func needed(p float64, games int) int {
	n := z95 * z95 * p * (1 - p) / ((p - 0.5) * (p - 0.5))
	return max(int(math.Ceil(n)), games+1)
}
