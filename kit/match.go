package kit

import (
	"sync"

	"github.com/domino14/macondo/game"
	"golang.org/x/sync/errgroup"
)

type Recorder func(g *game.Game, seatA int)

func Match(games, workers int, a, b Bot, record Recorder) error {
	return MatchSeats(games, workers, BotSeat(a), BotSeat(b), record)
}

func MatchSeats(games, workers int, a, b Seat, record Recorder) error {
	jobs := numbered(games)
	var group errgroup.Group
	var mu sync.Mutex
	for range workers {
		group.Go(func() error { return playJobs(jobs, a, b, synced(&mu, record)) })
	}
	return group.Wait()
}

func numbered(n int) <-chan int {
	jobs := make(chan int, n)
	for i := range n {
		jobs <- i
	}
	close(jobs)
	return jobs
}

func playJobs(jobs <-chan int, a, b Seat, record Recorder) error {
	for i := range jobs {
		g, seatA, err := playSeated(i, a, b)
		if err != nil {
			return err
		}
		record(g, seatA)
	}
	return nil
}

func playSeated(i int, a, b Seat) (*game.Game, int, error) {
	if i%2 == 0 {
		g, err := PlaySeats(a, b, Over)
		return g, 0, err
	}
	g, err := PlaySeats(b, a, Over)
	return g, 1, err
}

func synced(mu *sync.Mutex, record Recorder) Recorder {
	return func(g *game.Game, seatA int) {
		mu.Lock()
		defer mu.Unlock()
		record(g, seatA)
	}
}
