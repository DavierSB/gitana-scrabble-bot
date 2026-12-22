package preendgame

import (
	"time"

	"gitana/endgame"
)

type Config struct {
	Penalty    float64
	Endgame    endgame.Config
	ScanBudget time.Duration
}

var Default = Config{
	Penalty:    30,
	Endgame:    endgame.AdaptiveMixedYield,
	ScanBudget: 2 * time.Second,
}
