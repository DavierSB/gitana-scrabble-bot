package main

import (
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gitana/endgame"
)

type rootRank struct {
	ours   string
	theirs string
	cheap  int
	noted  int
	kept   bool
	full   int
	total  int
}

func rootrank(args []string) error {
	set := flag.NewFlagSet("rootrank", flag.ContinueOnError)
	file := set.String("file", defaultPositions(), "archivo de finales (CGP, uno por línea)")
	finals := set.String("finals", "", "finales a analizar, separados por comas")
	budget := set.Duration("budget", endgame.Default.Budget, "tiempo de cada búsqueda")
	if err := set.Parse(args); err != nil {
		return err
	}
	var ranks []rootRank
	for _, text := range strings.Split(*finals, ",") {
		r, err := rankFinal(*file, strings.TrimSpace(text), *budget)
		if err != nil {
			return err
		}
		ranks = append(ranks, r)
	}
	printRankSummary(ranks)
	return nil
}

func rankFinal(file, text string, budget time.Duration) (rootRank, error) {
	final, err := strconv.Atoi(text)
	if err != nil {
		return rootRank{}, fmt.Errorf("final «%s» no es un número", text)
	}
	g, err := loadFinal(file, final)
	if err != nil {
		return rootRank{}, err
	}
	r, err := rankOpening(g, budget)
	if err == nil {
		printRank(final, r)
	}
	return r, err
}

func rankOpening(g *game.Game, budget time.Duration) (rootRank, error) {
	ours, err := opening(g, endgame.Default, budget)
	if err != nil {
		return rootRank{}, err
	}
	theirs, err := opening(g, endgame.Adaptive, budget)
	if err != nil {
		return rootRank{}, err
	}
	v, err := endgame.Root(g, endgame.Adaptive)
	return rootRank{ours: key(ours), theirs: key(theirs), cheap: position(v.Cheap, ours),
		noted: position(v.Noted, ours), kept: position(v.Kept, ours) > 0, full: position(v.Full, ours),
		total: len(v.Cheap)}, err
}

func opening(g *game.Game, c endgame.Config, budget time.Duration) (*move.Move, error) {
	c.Budget = budget
	r, err := endgame.Search(g, c)
	return r.Move, err
}

func position(moves []*move.Move, m *move.Move) int {
	return slices.IndexFunc(moves, func(x *move.Move) bool { return key(x) == key(m) }) + 1
}

func printRank(final int, r rootRank) {
	fmt.Printf("final %3d · búsqueda %-16s · haz %-16s · %s\n", final, r.ours, r.theirs, r.verdict())
}

func (r rootRank) verdict() string {
	switch {
	case r.ours == r.theirs:
		return "misma apertura: la diferencia viene de jugadas posteriores"
	case r.kept:
		return fmt.Sprintf("dentro del haz (puesto %d por nota): el haz la vio y prefirió otra", r.noted)
	case r.noted > 0:
		return fmt.Sprintf("recortada por nota (puesto %d de %d del prefiltro)", r.noted, endgame.Adaptive.WidePrefilter)
	}
	return fmt.Sprintf("fuera del prefiltro (puesto %d de %d en el orden barato; %d por nota entre todas)", r.cheap,
		r.total, r.full)
}

func printRankSummary(ranks []rootRank) {
	groups := classify(ranks)
	fmt.Printf("\nResumen de %d finales:\n", len(ranks))
	fmt.Printf("  misma apertura (la diferencia es posterior):  %d\n", len(groups[0]))
	fmt.Printf("  la de búsqueda estaba dentro del haz:        %d  puestos por nota %v\n", len(groups[1]), groups[1])
	fmt.Printf("  recortada por nota (puesto 21–80):           %d  puestos %v\n", len(groups[2]), groups[2])
	fmt.Printf("  fuera del prefiltro (más allá del 80):       %d  puestos en el orden barato %v\n", len(groups[3]), groups[3])
}

func classify(ranks []rootRank) [4][]int {
	var groups [4][]int
	for _, r := range ranks {
		switch {
		case r.ours == r.theirs:
			groups[0] = append(groups[0], 0)
		case r.kept:
			groups[1] = append(groups[1], r.noted)
		case r.noted > 0:
			groups[2] = append(groups[2], r.noted)
		default:
			groups[3] = append(groups[3], r.cheap)
		}
	}
	return groups
}
