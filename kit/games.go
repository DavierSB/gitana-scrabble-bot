package kit

import (
	"github.com/domino14/macondo/game"
	pb "github.com/domino14/macondo/gen/api/proto/macondo"
	"github.com/domino14/macondo/move"
)

func NewGame() (*game.Game, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	g, err := game.NewGame(rules, players())
	if err != nil {
		return nil, err
	}
	g.StartGame()
	return g, nil
}

func NewSeededGame(seed [32]byte) (*game.Game, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	g, err := game.NewGame(rules, players())
	if err != nil {
		return nil, err
	}
	g.SeedBag(seed)
	g.StartGame()
	return g, nil
}

func Over(g *game.Game) bool {
	return g.Playing() == pb.PlayState_GAME_OVER
}

func Spread(g *game.Game, player int) int {
	return g.PointsFor(player) - g.PointsFor(1-player)
}

func CopyMove(m *move.Move) *move.Move {
	c := new(move.Move)
	c.CopyFrom(m)
	return c
}

func players() []*pb.PlayerInfo {
	return []*pb.PlayerInfo{
		{Nickname: "a", RealName: "A"},
		{Nickname: "b", RealName: "B"},
	}
}
