package preendgame

import (
	"time"

	"github.com/domino14/macondo/move"
)

type Thinking struct {
	Moves   int           `json:"moves"`
	Total   time.Duration `json:"total"`
	Slowest time.Duration `json:"slowest"`
}

func (t *Thinking) Add(d time.Duration) {
	t.Moves++
	t.Total += d
	t.Slowest = max(t.Slowest, d)
}

func (t *Thinking) Merge(o Thinking) {
	t.Moves += o.Moves
	t.Total += o.Total
	t.Slowest = max(t.Slowest, o.Slowest)
}

func (t Thinking) Mean() time.Duration {
	if t.Moves == 0 {
		return 0
	}
	return t.Total / time.Duration(t.Moves)
}

type Stats struct {
	Turns        int      `json:"turns"`
	Changed      int      `json:"changed"`
	ChangedWithQ int      `json:"changedWithQ"`
	DumpedQ      int      `json:"dumpedQ"`
	ExchangedQ   int      `json:"exchangedQ"`
	PassChecks   int      `json:"passChecks"`
	Ahead        int      `json:"ahead"`
	ScanBlocked  int      `json:"scanBlocked"`
	ScanTimeouts int      `json:"scanTimeouts"`
	EndgameLost  int      `json:"endgameLost"`
	Passes       int      `json:"passes"`
	BingoChecks  int      `json:"bingoChecks"`
	Bingos       int      `json:"bingos"`
	Think        Thinking `json:"think"`
	PassThink    Thinking `json:"passThink"`
	BingoThink   Thinking `json:"bingoThink"`
}

func (s *Stats) Merge(o Stats) {
	s.Turns += o.Turns
	s.Changed += o.Changed
	s.ChangedWithQ += o.ChangedWithQ
	s.DumpedQ += o.DumpedQ
	s.ExchangedQ += o.ExchangedQ
	s.PassChecks += o.PassChecks
	s.Ahead += o.Ahead
	s.ScanBlocked += o.ScanBlocked
	s.ScanTimeouts += o.ScanTimeouts
	s.EndgameLost += o.EndgameLost
	s.Passes += o.Passes
	s.BingoChecks += o.BingoChecks
	s.Bingos += o.Bingos
	s.Think.Merge(o.Think)
	s.PassThink.Merge(o.PassThink)
	s.BingoThink.Merge(o.BingoThink)
}

func (s *Stats) count(best, top *move.Move, sit situation, ls letters) {
	if ls.exchanges(best) {
		s.ExchangedQ++
	}
	if best == top {
		return
	}
	s.Changed++
	if sit.where == mine {
		s.ChangedWithQ++
	}
	if ls.exchanges(best) {
		s.DumpedQ++
	}
}
