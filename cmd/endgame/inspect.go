package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gitana/endgame"
	"gitana/kit"
)

type inspectFlags struct {
	candidateFlags
	file  string
	final int
	after string
	exact time.Duration
	top   int
}

type inspected struct {
	name     string
	move     *move.Move
	estimate string
}

func inspect(args []string) error {
	f, err := parseInspect(args)
	if err != nil {
		return err
	}
	g, err := loadFinal(f.file, f.final)
	if err != nil {
		return err
	}
	if err := playAfter(g, f.after); err != nil {
		return err
	}
	printPosition(g, f.final)
	best, err := printExact(g, f.exact)
	if err != nil {
		return err
	}
	picks, err := printCandidates(g, f)
	if err != nil {
		return err
	}
	return printNotes(g, f.top, append(picks, inspected{name: "óptima", move: best}))
}

func parseInspect(args []string) (inspectFlags, error) {
	var f inspectFlags
	set := flag.NewFlagSet("inspect", flag.ContinueOnError)
	set.StringVar(&f.file, "file", defaultPositions(), "archivo de finales (CGP, uno por línea)")
	set.IntVar(&f.final, "final", 1, "número del final (empezando en 1)")
	set.StringVar(&f.after, "after", "", "jugadas a hacer antes de analizar, separadas por comas (p. ej. \"K1 MI[RR].\")")
	set.DurationVar(&f.exact, "exact", 2*time.Minute, "tiempo máximo del solver exacto")
	set.IntVar(&f.top, "top", 10, "jugadas a mostrar en el ranking por nota")
	f.register(set)
	return f, set.Parse(args)
}

func loadFinal(file string, final int) (*game.Game, error) {
	positions, err := loadPositions(file, 0)
	if err != nil {
		return nil, err
	}
	if final < 1 || final > len(positions) {
		return nil, fmt.Errorf("no hay final %d (el archivo tiene %d)", final, len(positions))
	}
	return kit.FromCGP(positions[final-1])
}

func printPosition(g *game.Game, final int) {
	fmt.Printf("== Final %d\n\n%s\n", final, g.Board().ToDisplayText(g.Alphabet()))
	for side, label := range [2]string{"J1 (en turno)", "J2"} {
		player := (g.PlayerOnTurn() + side) % 2
		fmt.Printf("%-14s atril %-8s %4d puntos\n", label, g.RackFor(player).String(), g.PointsFor(player))
	}
	fmt.Println()
}

func printExact(g *game.Game, timeout time.Duration) (*move.Move, error) {
	fmt.Printf("== Solver exacto (hasta %s)\n", timeout)
	s, err := kit.SolveEndgame(g, timeout)
	if err != nil {
		return nil, err
	}
	fmt.Printf("óptimo para J1: %+d%s\nlínea: %s\n\n", s.Spread, incomplete(s.Complete), formatLine(s.Line, 0))
	return s.Best, nil
}

func printCandidates(g *game.Game, f inspectFlags) ([]inspected, error) {
	fmt.Println("== Candidatos: lo que eligen, lo que creen y lo que vale de verdad")
	picks, err := choose(g, f.candidateFlags)
	if err != nil {
		return nil, err
	}
	for _, p := range picks {
		if err := printTruth(g, p, f.exact); err != nil {
			return nil, err
		}
	}
	return picks, nil
}

func choose(g *game.Game, f candidateFlags) ([]inspected, error) {
	r, err := endgame.Search(g, endgame.Config{Beam: endgame.Default.Beam, Prefilter: endgame.Default.Prefilter, Budget: f.budget, MaxDepth: endgame.Default.MaxDepth})
	if err != nil {
		return nil, err
	}
	hasty, err := hastyPick(g)
	return []inspected{
		{"búsqueda" + f.budget.String(), r.Move, fmt.Sprintf("cree %+d (nivel %d)", r.Spread, r.Depth)},
		{"hasty", hasty.move, fmt.Sprintf("equity estática %.1f", hasty.move.Equity())},
	}, err
}

func printTruth(g *game.Game, p inspected, timeout time.Duration) error {
	value, line, complete, err := exactAfter(g, p.move, timeout)
	if err != nil {
		return err
	}
	fmt.Printf("%-12s %-16s %s\n%12s vale de verdad %+d%s; línea: %s\n\n", p.name, key(p.move), p.estimate, "",
		value, incomplete(complete), formatLine(line, 0))
	return nil
}

func exactAfter(g *game.Game, m *move.Move, timeout time.Duration) (int, []*move.Move, bool, error) {
	player := g.PlayerOnTurn()
	gc := g.Copy()
	if err := gc.PlayMove(m, false, 0); err != nil {
		return 0, nil, false, err
	}
	if kit.Over(gc) {
		return gc.SpreadFor(player), []*move.Move{m}, true, nil
	}
	s, err := kit.SolveEndgame(gc, timeout)
	return -s.Spread, append([]*move.Move{m}, s.Line...), s.Complete, err
}

func incomplete(complete bool) string {
	if complete {
		return ""
	}
	return " (sin terminar: orientativo)"
}

func formatLine(line []*move.Move, first int) string {
	text := ""
	for i, m := range line {
		text += fmt.Sprintf("  J%d %s (%d)", (first+i)%2+1, key(m), m.Score())
	}
	return text
}
