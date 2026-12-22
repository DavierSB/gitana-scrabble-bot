package stuckletters

import (
	"github.com/domino14/macondo/equity"

	"gitana/kit"
)

func Bot(spec Spec, table *Table) kit.Bot {
	return kit.HastyWith(func() ([]equity.EquityCalculator, error) {
		c, err := NewCalculator(spec, table)
		return []equity.EquityCalculator{c}, err
	})
}
