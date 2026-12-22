package main

import (
	"fmt"
	"strings"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gitana/endgame"
)

func playAfter(g *game.Game, moves string) error {
	for _, wanted := range strings.Split(moves, ",") {
		if wanted = strings.Join(strings.Fields(wanted), " "); wanted == "" {
			continue
		}
		m, err := findMove(g, wanted)
		if err != nil {
			return err
		}
		if err := g.PlayMove(m, false, 0); err != nil {
			return err
		}
	}
	return nil
}

func findMove(g *game.Game, wanted string) (*move.Move, error) {
	pos, err := endgame.NewPosition(g)
	if err != nil {
		return nil, err
	}
	for _, m := range pos.Moves() {
		if key(m) == wanted {
			return m, nil
		}
	}
	return nil, fmt.Errorf("la jugada «%s» no es legal en esta posición", wanted)
}
