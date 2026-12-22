package main

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gitana/endgame"
)

type noted struct {
	move *move.Move
	note int
	line []*move.Move
}

func printNotes(g *game.Game, top int, marked []inspected) error {
	notes, err := rootNotes(g)
	if err != nil {
		return err
	}
	fmt.Printf("== Vista de nuestra búsqueda: nota (jugada + playout codicioso) de las %d jugadas de la raíz\n", len(notes))
	for i, n := range notes[:min(top, len(notes))] {
		fmt.Printf("%4d. %-16s %3d puntos  nota %+d\n", i+1, key(n.move), n.move.Score(), n.note)
	}
	fmt.Println()
	for _, p := range marked {
		printNoted(notes, p)
	}
	return nil
}

func rootNotes(g *game.Game) ([]noted, error) {
	pos, err := endgame.NewPosition(g)
	if err != nil {
		return nil, err
	}
	player := pos.OnTurn()
	var notes []noted
	for _, m := range pos.Moves() {
		if err := pos.Play(m); err != nil {
			return nil, err
		}
		line, note := pos.PlayoutLine(player)
		pos.Undo()
		notes = append(notes, noted{move: m, note: note, line: line})
	}
	slices.SortStableFunc(notes, func(a, b noted) int { return cmp.Compare(b.note, a.note) })
	return notes, nil
}

func printNoted(notes []noted, p inspected) {
	i := slices.IndexFunc(notes, func(n noted) bool { return key(n.move) == key(p.move) })
	if i < 0 {
		fmt.Printf("%s (%s): no está entre las jugadas de la raíz\n", p.name, key(p.move))
		return
	}
	n := notes[i]
	fmt.Printf("%s %s: puesto %d por nota, nota %+d\n   playout: %s\n", p.name, key(n.move), i+1, n.note,
		formatLine(append([]*move.Move{n.move}, n.line...), 0))
}
