package main

import (
	"time"

	"gitana/preendgame"
)

type pairRecord struct {
	Index   int                      `json:"index"`
	Skipped bool                     `json:"skipped,omitempty"`
	Games   [2]preendgame.GameResult `json:"games"`
	Elapsed time.Duration            `json:"elapsed"`
}

func playPair(index int, c preendgame.Config) (pairRecord, error) {
	begin := time.Now()
	rec := pairRecord{Index: index}
	start, ok, err := preendgame.Start(index)
	if err != nil || !ok {
		rec.Skipped = true
		return rec, err
	}
	for seat := range 2 {
		if rec.Games[seat], err = preendgame.PlayGame(start, index, seat, c); err != nil {
			return rec, err
		}
	}
	rec.Elapsed = time.Since(begin)
	return rec, nil
}

func (r pairRecord) sum() int {
	return r.Games[0].Spread + r.Games[1].Spread
}

func (r pairRecord) wins() float64 {
	return won(r.Games[0].Spread) + won(r.Games[1].Spread) - 1
}

func (r pairRecord) number() int {
	return r.Index
}
