package main

import (
	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"
	"github.com/domino14/word-golib/tilemapping"

	"gitana/kit"
)

type side struct {
	Points     int  `json:"points"`
	Bingos     int  `json:"bingos"`
	Placed     int  `json:"placed"`
	Exchanged  int  `json:"exchanged"`
	Left       int  `json:"left"`
	Drawn      int  `json:"drawn"`
	A          int  `json:"a"`
	S          int  `json:"s"`
	Blanks     int  `json:"blanks"`
	QDrawn     bool `json:"qDrawn"`
	QFirst     bool `json:"qFirst"`
	QAfterDump bool `json:"qAfterDump"`
	QStuck     bool `json:"qStuck"`
}

type watched struct {
	a, s, q tilemapping.MachineLetter
}

type tracker struct {
	letters watched
	seats   [2]side
	qSeen   bool
	dumped  [2]bool
}

func newTracker(g *game.Game) (*tracker, error) {
	ls, err := watchedLetters()
	if err != nil {
		return nil, err
	}
	t := &tracker{letters: ls}
	for seat := range 2 {
		t.draw(seat, g.RackFor(seat).TilesOn())
	}
	return t, nil
}

func (t *tracker) turn(seat int, before tilemapping.MachineWord, m *move.Move, after tilemapping.MachineWord) {
	used := t.use(seat, m)
	t.draw(seat, minus(after, minus(before, used)))
}

func (t *tracker) finish(g *game.Game) {
	for seat := range 2 {
		rack := g.RackFor(seat)
		t.seats[seat].Points = g.PointsFor(seat)
		t.seats[seat].Left = int(rack.NumTiles())
		t.seats[seat].QStuck = rack.CountOf(t.letters.q) > 0
	}
}

func (t *tracker) use(seat int, m *move.Move) tilemapping.MachineWord {
	s := &t.seats[seat]
	switch m.Action() {
	case move.MoveTypePlay:
		s.Bingos += boolInt(m.BingoPlayed())
		used := placedTiles(m.Tiles())
		s.Placed += len(used)
		return used
	case move.MoveTypeExchange:
		s.Exchanged += len(m.Tiles())
		t.dumped[seat] = t.dumped[seat] || kit.Count(m.Tiles(), t.letters.q) > 0
		return m.Tiles()
	}
	return nil
}

func (t *tracker) draw(seat int, tiles tilemapping.MachineWord) {
	s := &t.seats[seat]
	s.Drawn += len(tiles)
	s.A += kit.Count(tiles, t.letters.a)
	s.S += kit.Count(tiles, t.letters.s)
	s.Blanks += kit.Count(tiles, kit.Blank)
	if kit.Count(tiles, t.letters.q) > 0 {
		t.drawQ(seat)
	}
}

func (t *tracker) drawQ(seat int) {
	s := &t.seats[seat]
	s.QDrawn = true
	s.QFirst = s.QFirst || !t.qSeen
	s.QAfterDump = s.QAfterDump || t.dumped[1-seat]
	t.qSeen = true
}

func watchedLetters() (watched, error) {
	var w watched
	var err error
	for _, l := range []struct {
		name string
		to   *tilemapping.MachineLetter
	}{{"A", &w.a}, {"S", &w.s}, {"Q", &w.q}} {
		if *l.to, err = kit.Letter(l.name); err != nil {
			return w, err
		}
	}
	return w, nil
}

func placedTiles(tiles tilemapping.MachineWord) tilemapping.MachineWord {
	var out tilemapping.MachineWord
	for _, t := range tiles {
		if t.IsPlayedTile() {
			out = append(out, t.IntrinsicTileIdx())
		}
	}
	return out
}

func minus(from, take tilemapping.MachineWord) tilemapping.MachineWord {
	left := append(tilemapping.MachineWord(nil), from...)
	for _, t := range take {
		for i, l := range left {
			if l == t {
				left = append(left[:i], left[i+1:]...)
				break
			}
		}
	}
	return left
}
