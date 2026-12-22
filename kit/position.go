package kit

import (
	"strings"

	"github.com/domino14/macondo/cgp"
	"github.com/domino14/macondo/game"
)

const cgpOps = " lex " + Lexicon + "; ld " + distribution + ";"

func FromCGP(position string) (*game.Game, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	parsed, err := cgp.ParseCGP(cfg, position+cgpOps)
	if err != nil {
		return nil, err
	}
	parsed.RecalculateBoard()
	return parsed.Game, nil
}

func ToCGP(g *game.Game) string {
	position, _, _ := strings.Cut(g.ToCGP(false), " lex ")
	return position
}
