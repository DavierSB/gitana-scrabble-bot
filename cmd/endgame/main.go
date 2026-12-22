package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/rs/zerolog"

	"gitana/kit"
)

var errUsage = errors.New("uso: endgame cost [-positions N] | generate [-positions N] [-file F] | duel [-positions N] [-workers W] [-budget 2s] | inspect -final N | replay -final N | match [-games N] [-candidate C] | compare [-file F] [-cache F] [-budget 2s] [-exact 60s]")

var commands = map[string]func(args []string) error{
	"cost":     cost,
	"generate": generate,
	"duel":     duel,
	"inspect":  inspect,
	"replay":   replay,
	"rootrank": rootrank,
	"match":    match,
	"compare":  compare,
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errUsage
	}
	command, ok := commands[args[0]]
	if !ok {
		return errUsage
	}
	if err := kit.Init(); err != nil {
		return err
	}
	zerolog.SetGlobalLevel(zerolog.Disabled)
	return command(args[1:])
}
