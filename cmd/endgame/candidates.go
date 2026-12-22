package main

import (
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gitana/endgame"
	"gitana/kit"
)

type choice struct {
	move    *move.Move
	detail  string
	elapsed time.Duration
}

type candidate struct {
	name string
	pick func(g *game.Game) (choice, error)
}

type candidateFlags struct {
	budget time.Duration
	names  string
}

func (f *candidateFlags) register(set *flag.FlagSet) {
	set.DurationVar(&f.budget, "budget", endgame.Default.Budget, "tiempo de nuestra búsqueda por jugada")
	set.StringVar(&f.names, "candidates", "búsqueda,hasty", "candidatos separados por comas: búsqueda, haz, haz-réplica, haz-mixto, haz-mixto-r, haz-mixto-rc, variado, hasty")
}

func candidates(f candidateFlags) ([]candidate, error) {
	known := catalog(f.budget)
	var cs []candidate
	for _, name := range strings.Split(f.names, ",") {
		c, ok := known[strings.TrimSpace(name)]
		if !ok {
			return nil, fmt.Errorf("candidato desconocido «%s» (hay: búsqueda, haz, haz-réplica, haz-mixto, haz-mixto-r, haz-mixto-rc, variado, hasty)", strings.TrimSpace(name))
		}
		cs = append(cs, c)
	}
	return cs, nil
}

func catalog(budget time.Duration) map[string]candidate {
	return map[string]candidate{
		"búsqueda":     {"búsqueda" + budget.String(), searchWith(endgame.Default, budget)},
		"haz":          {"haz" + budget.String(), searchWith(endgame.Adaptive, budget)},
		"variado":      {"variado" + budget.String(), searchWith(endgame.Varied, budget)},
		"haz-réplica":  {"haz-réplica" + budget.String(), searchWith(endgame.AdaptiveReply, budget)},
		"haz-mixto":    {"haz-mixto" + budget.String(), searchWith(endgame.AdaptiveMixed, budget)},
		"haz-mixto-r":  {"haz-mixto-r" + budget.String(), searchWith(endgame.AdaptiveMixedYield, budget)},
		"haz-mixto-rc": {"haz-mixto-rc" + budget.String(), searchWith(endgame.AdaptiveConserving, budget)},
		"hasty":        {"hasty", hastyPick},
	}
}

func searchWith(c endgame.Config, budget time.Duration) func(*game.Game) (choice, error) {
	c.Budget = budget
	return func(g *game.Game) (choice, error) { return searchPick(g, c) }
}

func searchPick(g *game.Game, c endgame.Config) (choice, error) {
	r, err := endgame.Search(g, c)
	return choice{move: r.Move, detail: fmt.Sprintf("nivel %d", r.Depth), elapsed: r.Elapsed}, err
}

func hastyPick(g *game.Game) (choice, error) {
	start := time.Now()
	b, err := kit.Hasty()(g)
	if err != nil {
		return choice{}, err
	}
	return choice{move: kit.TopPlays(b, 1)[0], detail: "estática", elapsed: time.Since(start)}, nil
}
