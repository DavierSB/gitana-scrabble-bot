package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/rs/zerolog"

	"gitana/kit"
)

var errUsage = errors.New("uso: preendgame duel [-pairs N] [-penalty 30] [-budget 2s] [-workers W] [-report N] [-cache F]\n     preendgame master [-games N] [-budget 2s] [-workers W] [-report N] [-cache F]\n     preendgame versus [-games N] [-budget 2s] [-workers W] [-report N] [-cache F]")

var commands = map[string]func(args []string) error{
	"duel":   duel,
	"master": master,
	"versus": versus,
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
