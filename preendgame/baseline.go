package preendgame

import (
	"github.com/domino14/macondo/ai/bot"
	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gitana/kit"
)

type Baseline struct {
	config Config
	hasty  *bot.BotTurnPlayer
}

func NewBaseline(g *game.Game, c Config) (*Baseline, error) {
	hasty, err := kit.Hasty()(g)
	return &Baseline{config: c, hasty: hasty}, err
}

func (b *Baseline) Move(g *game.Game) (*move.Move, error) {
	if kit.BagEmpty(g) {
		return endgameMove(g, b.config)
	}
	return kit.CopyMove(b.hasty.GenerateMoves(1)[0]), nil
}
