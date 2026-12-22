package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/domino14/macondo/game"

	"gitana/kit"
)

func replay(args []string) error {
	var f candidateFlags
	set := flag.NewFlagSet("replay", flag.ContinueOnError)
	file := set.String("file", defaultPositions(), "archivo de finales (CGP, uno por línea)")
	final := set.Int("final", 1, "número del final (empezando en 1)")
	f.register(set)
	if err := set.Parse(args); err != nil {
		return err
	}
	cs, err := candidates(f)
	if err != nil {
		return err
	}
	if len(cs) != 2 {
		return fmt.Errorf("replay necesita exactamente dos candidatos (hay %d)", len(cs))
	}
	for _, seats := range [][2]candidate{{cs[0], cs[1]}, {cs[1], cs[0]}} {
		if err := replayGame(*file, *final, seats); err != nil {
			return err
		}
	}
	return nil
}

func replayGame(file string, final int, seats [2]candidate) error {
	g, err := loadFinal(file, final)
	if err != nil {
		return err
	}
	g.SetEndgameMode(true)
	opener := g.PlayerOnTurn()
	fmt.Printf("== Final %d: abre %s (J1 %s), responde %s (J2 %s)\n", final, seats[0].name,
		g.RackFor(opener).String(), seats[1].name, g.RackFor(1-opener).String())
	for turn := 0; !kit.Over(g) && turn < maxDuelTurns; turn++ {
		if err := replayTurn(g, seats, opener); err != nil {
			return err
		}
	}
	fmt.Printf("   final: diferencia para J1 %+d\n\n", g.SpreadFor(opener))
	return nil
}

func replayTurn(g *game.Game, seats [2]candidate, opener int) error {
	side := min(g.PlayerOnTurn()^opener, 1)
	rack := g.RackFor(g.PlayerOnTurn()).String()
	ch, err := seats[side].pick(g)
	if err != nil {
		return err
	}
	if err := g.PlayMove(ch.move, false, 0); err != nil {
		return err
	}
	fmt.Printf("   J%d %-10s atril %-8s juega %-16s %3d puntos  (%s, %s)  → J1 %+d\n", side+1, seats[side].name,
		rack, key(ch.move), ch.move.Score(), ch.detail, ch.elapsed.Round(time.Millisecond), g.SpreadFor(opener))
	return nil
}
