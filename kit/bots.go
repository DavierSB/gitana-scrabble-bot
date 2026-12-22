package kit

import (
	"slices"

	"github.com/domino14/macondo/ai/bot"
	"github.com/domino14/macondo/equity"
	"github.com/domino14/macondo/game"
	pb "github.com/domino14/macondo/gen/api/proto/macondo"
	"github.com/domino14/macondo/move"
)

type Bot func(g *game.Game) (*bot.BotTurnPlayer, error)

type Calculators func() ([]equity.EquityCalculator, error)

func Hasty() Bot {
	return HastyWith(func() ([]equity.EquityCalculator, error) { return nil, nil })
}

func HastyWith(extra Calculators) Bot {
	return func(g *game.Game) (*bot.BotTurnPlayer, error) {
		b, err := newHasty(g)
		if err != nil {
			return nil, err
		}
		more, err := extra()
		b.SetEquityCalculators(slices.Concat(b.Calculators(), more))
		return b, err
	}
}

func TopPlays(b *bot.BotTurnPlayer, n int) []*move.Move {
	plays := b.GenerateMoves(n)
	copies := make([]*move.Move, len(plays))
	for i, m := range plays {
		copies[i] = CopyMove(m)
	}
	return copies
}

func newHasty(g *game.Game) (*bot.BotTurnPlayer, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	return bot.NewBotTurnPlayerFromGame(g, botConfig, pb.BotRequest_HASTY_BOT)
}
