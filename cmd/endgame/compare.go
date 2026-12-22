package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/domino14/macondo/game"

	"gitana/kit"
)

type compareFlags struct {
	candidateFlags
	file      string
	cache     string
	positions int
	exact     time.Duration
}

func compare(args []string) error {
	f, err := parseCompare(args)
	if err != nil {
		return err
	}
	positions, err := loadPositions(f.file, f.positions)
	if err != nil {
		return err
	}
	a, err := openArbiter(f.cache, f.exact)
	if err != nil {
		return err
	}
	cs, err := candidates(f.candidateFlags)
	if err != nil {
		return err
	}
	fmt.Printf("Comparando %d finales: búsqueda %s, árbitro hasta %s por resolución\n\n",
		len(positions), f.budget, f.exact)
	return compareAll(positions, cs, a)
}

func parseCompare(args []string) (compareFlags, error) {
	var f compareFlags
	set := flag.NewFlagSet("compare", flag.ContinueOnError)
	set.StringVar(&f.file, "file", defaultPositions(), "archivo de finales (CGP, uno por línea)")
	set.StringVar(&f.cache, "cache", defaultCache(), "caché de resoluciones exactas")
	set.IntVar(&f.positions, "positions", 0, "usar solo los N primeros finales (0 = todos)")
	f.register(set)
	set.DurationVar(&f.exact, "exact", time.Minute, "tiempo máximo del solver exacto")
	return f, set.Parse(args)
}

func compareAll(positions []string, cs []candidate, a *arbiter) error {
	s := newSummary(cs)
	for i, position := range positions {
		fmt.Fprintf(os.Stderr, "final %d/%d\n", i+1, len(positions))
		o, err := compareOne(position, cs, a)
		if err != nil {
			return fmt.Errorf("final %d: %w", i+1, err)
		}
		s.add(o)
		o.print()
	}
	s.print()
	return nil
}

func compareOne(position string, cs []candidate, a *arbiter) (outcome, error) {
	g, err := kit.FromCGP(position)
	if err != nil {
		return outcome{}, err
	}
	o := outcome{tiles: kit.TilesOnRacks(g)}
	for _, c := range cs {
		fmt.Fprintf(os.Stderr, "    pensando: %s...\n", c.name)
		ch, err := c.pick(g)
		if err != nil {
			return o, fmt.Errorf("%s: %w", c.name, err)
		}
		o.picks = append(o.picks, pick{name: c.name, choice: ch})
	}
	return o, judge(position, g, &o, a)
}

func judge(position string, g *game.Game, o *outcome, a *arbiter) error {
	var err error
	if o.best, err = a.best(position, g); err != nil {
		return err
	}
	for i := range o.picks {
		if o.picks[i].value, err = a.value(position, g, o.picks[i].choice.move); err != nil {
			return err
		}
	}
	return nil
}
