package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/domino14/macondo/game"

	"gitana/endgame"
	"gitana/kit"
)

func cost(args []string) error {
	set := flag.NewFlagSet("cost", flag.ContinueOnError)
	positions := set.Int("positions", 10, "finales a medir")
	if err := set.Parse(args); err != nil {
		return err
	}
	fmt.Println("final  fichas  jugadas  ms/playout  nivel1  nivel2  playouts2")
	seed := uint64(0)
	for i := range *positions {
		g, next, err := kit.NextEndgame(seed, kit.Hasty(), kit.Hasty())
		if err != nil {
			return err
		}
		if err := measure(i, g); err != nil {
			return err
		}
		seed = next
	}
	return nil
}

func measure(i int, g *game.Game) error {
	one, err := fullDepth(g, 1)
	if err != nil {
		return err
	}
	two, err := fullDepth(g, 2)
	if err != nil {
		return err
	}
	printCost(i, g, one, two)
	return nil
}

func fullDepth(g *game.Game, depth int) (endgame.Result, error) {
	return endgame.Search(g, endgame.Config{MaxDepth: depth})
}

func printCost(i int, g *game.Game, one, two endgame.Result) {
	perPlayout := float64(one.Elapsed.Microseconds()) / 1000 / float64(max(one.Playouts, 1))
	fmt.Printf("%5d  %6d  %7d  %10.3f  %6s  %6s  %9d\n", i, kit.TilesOnRacks(g), one.Playouts,
		perPlayout, ms(one.Elapsed), ms(two.Elapsed), two.Playouts)
}

func ms(d time.Duration) string {
	return d.Round(time.Millisecond).String()
}
