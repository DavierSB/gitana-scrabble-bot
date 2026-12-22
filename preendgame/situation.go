package preendgame

import (
	"github.com/domino14/macondo/board"
	"github.com/domino14/macondo/game"
	pb "github.com/domino14/macondo/gen/api/proto/macondo"
	"github.com/domino14/word-golib/tilemapping"
)

type place int

const (
	onBoard place = iota
	mine
	unseen
)

type situation struct {
	where    place
	bag      int
	drawBase int
	unseen   *tilemapping.Rack
	board    *board.GameBoard
}

func (b *Bot) situation(g *game.Game) situation {
	me := g.PlayerOnTurn()
	s := situation{bag: g.Bag().TilesRemaining(), unseen: unseenRack(g, 1-me), board: g.Board()}
	s.where = b.letters.whereIsQ(g.RackFor(me), s.unseen)
	s.drawBase = drawBase(g, s.bag)
	return s
}

func unseenRack(g *game.Game, opponent int) *tilemapping.Rack {
	r := tilemapping.NewRack(g.Alphabet())
	r.Set(append(g.Bag().Peek(), g.RackFor(opponent).TilesOn()...))
	return r
}

func drawBase(g *game.Game, bag int) int {
	last := g.LastEvent()
	if last != nil && last.GetType() == pb.GameEvent_TILE_PLACEMENT_MOVE {
		return bag + int(last.GetNumTilesFromRack())
	}
	return bag
}
