package main

import (
	"flag"
	"os"
	"runtime"

	"gitana/kit"
	"gitana/stuckletters"
)

type matchFlags struct {
	games   int
	workers int
	table   string
}

func match(args []string) error {
	f, err := parseMatch(args)
	if err != nil {
		return err
	}
	table, err := loadTable(f.table)
	if err != nil {
		return err
	}
	return playMatch(f, table)
}

func parseMatch(args []string) (matchFlags, error) {
	var f matchFlags
	set := flag.NewFlagSet("match", flag.ContinueOnError)
	set.IntVar(&f.games, "games", 1000, "partidas")
	set.IntVar(&f.workers, "workers", runtime.NumCPU(), "partidas en paralelo")
	set.StringVar(&f.table, "table", "", "tabla de costes (vacía: sin ajuste)")
	return f, set.Parse(args)
}

func loadTable(path string) (*stuckletters.Table, error) {
	if path == "" {
		return stuckletters.NewTable(), nil
	}
	return stuckletters.LoadTable(path)
}

func playMatch(f matchFlags, table *stuckletters.Table) error {
	r, err := newReport(stuckletters.Q)
	if err != nil {
		return err
	}
	err = kit.Match(f.games, f.workers, stuckletters.Bot(stuckletters.Q, table), kit.Hasty(), r.record)
	if err != nil {
		return err
	}
	r.print(os.Stdout)
	return nil
}
