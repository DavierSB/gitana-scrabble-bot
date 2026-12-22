package stuckletters

import (
	"github.com/domino14/macondo/board"
	"github.com/domino14/macondo/move"
	"github.com/domino14/word-golib/tilemapping"

	"gitana/kit"
)

type Calculator struct {
	tiles tiles
	table *Table
	spots *spotCounter
}

func NewCalculator(spec Spec, table *Table) (*Calculator, error) {
	t, err := spec.tiles()
	if err != nil {
		return nil, err
	}
	spots, err := newSpotCounter(t.letter)
	return &Calculator{tiles: t, table: table, spots: spots}, err
}

func (c *Calculator) Equity(play *move.Move, b *board.GameBoard, bag *tilemapping.Bag,
	rivalRack *tilemapping.Rack) float64 {
	if bag.TilesRemaining() == 0 {
		return 0
	}
	d := c.drawOf(play, bag, rivalRack)
	if !d.involved() {
		return 0
	}
	return c.adjustment(d.holdings(), c.contextOf(play, b, bag, rivalRack, d))
}

func (c *Calculator) Type() string {
	return "StuckLetterCalculator"
}

func (c *Calculator) Context(play *move.Move, b *board.GameBoard, bag *tilemapping.Bag,
	rivalRack *tilemapping.Rack) Context {
	return c.contextOf(play, b, bag, rivalRack, c.drawOf(play, bag, rivalRack))
}

func (c *Calculator) adjustment(h Holdings, ctx Context) float64 {
	return c.table.Cost(ctx.forRival().Key())*h.Theirs - c.table.Cost(ctx.Key())*h.Mine
}

func (c *Calculator) drawOf(play *move.Move, bag *tilemapping.Bag, rivalRack *tilemapping.Rack) draw {
	return draw{
		kept:        kit.Count(play.Leave(), c.tiles.letter),
		unseen:      kit.Unseen(bag, rivalRack, c.tiles.letter),
		returned:    c.returned(play),
		exchanged:   exchanged(play),
		drawn:       min(play.TilesPlayed(), bag.TilesRemaining()),
		unseenTiles: bag.TilesRemaining() + int(rivalRack.NumTiles()),
		rivalRack:   int(rivalRack.NumTiles()),
	}
}

func (c *Calculator) returned(play *move.Move) int {
	if play.Action() != move.MoveTypeExchange {
		return 0
	}
	return kit.Count(play.Tiles(), c.tiles.letter)
}

func exchanged(play *move.Move) int {
	if play.Action() != move.MoveTypeExchange {
		return 0
	}
	return play.TilesPlayed()
}

func (c *Calculator) contextOf(play *move.Move, b *board.GameBoard, bag *tilemapping.Bag,
	rivalRack *tilemapping.Rack, d draw) Context {
	return Context{
		Bag:         bag.TilesRemaining() - d.drawn + d.exchanged,
		Partners:    c.unseenPartners(bag, rivalRack),
		PartnerKept: c.keepsPartner(play.Leave()),
		Spots:       c.spots.count(b),
	}
}

func (c *Calculator) unseenPartners(bag *tilemapping.Bag, rivalRack *tilemapping.Rack) int {
	return kit.Unseen(bag, rivalRack, c.tiles.partner) + kit.Unseen(bag, rivalRack, kit.Blank)
}

func (c *Calculator) keepsPartner(leave tilemapping.MachineWord) bool {
	return kit.Count(leave, c.tiles.partner)+kit.Count(leave, kit.Blank) > 0
}
