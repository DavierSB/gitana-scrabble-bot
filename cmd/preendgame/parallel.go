package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"gitana/kit"
)

type numbered interface {
	number() int
}

type collector[T numbered] interface {
	done() int
	add(rec T, verbose bool)
	final()
}

type result[T numbered] struct {
	record T
	err    error
}

func playAll[T numbered](target, workers int, finished map[int]bool, playOne func(int) (T, error),
	store *kit.JSONLStore, c collector[T]) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	results := launch(ctx, finished, workers, playOne)
	for c.done() < target {
		select {
		case <-ctx.Done():
			fmt.Println("\nDetenido. Lo jugado está guardado: al relanzar se sigue desde aquí.")
			c.final()
			return nil
		case res := <-results:
			if err := collect(res, store, c); err != nil {
				return err
			}
		}
	}
	c.final()
	return nil
}

func launch[T numbered](ctx context.Context, finished map[int]bool, workers int, playOne func(int) (T, error)) <-chan result[T] {
	jobs := make(chan int)
	results := make(chan result[T], workers)
	go feed(ctx, jobs, finished)
	for range workers {
		go work(ctx, jobs, results, playOne)
	}
	return results
}

func feed(ctx context.Context, jobs chan<- int, finished map[int]bool) {
	defer close(jobs)
	for index := 0; ; index++ {
		if finished[index] {
			continue
		}
		select {
		case jobs <- index:
		case <-ctx.Done():
			return
		}
	}
}

func work[T numbered](ctx context.Context, jobs <-chan int, results chan<- result[T], playOne func(int) (T, error)) {
	for index := range jobs {
		if ctx.Err() != nil {
			return
		}
		rec, err := playOne(index)
		select {
		case results <- result[T]{record: rec, err: err}:
		case <-ctx.Done():
			return
		}
	}
}

func collect[T numbered](res result[T], store *kit.JSONLStore, c collector[T]) error {
	if res.err != nil {
		return fmt.Errorf("número %d: %w", res.record.number()+1, res.err)
	}
	if err := store.Append(res.record); err != nil {
		return err
	}
	c.add(res.record, true)
	return nil
}
