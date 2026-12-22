package main

import (
	"errors"
	"fmt"
	"os"

	"gitana/kit"
)

var errUsage = errors.New("uso: stuckletters match [-games N] [-workers N] [-table costes.json]")

var commands = map[string]func(args []string) error{
	"match": match,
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
	return command(args[1:])
}
