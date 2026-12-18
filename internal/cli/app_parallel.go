package cli

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/spf13/cobra"

	"github.com/uvw/claudes/internal/claude"
)

// defaultParallel is how many sessions restart, hop, pause, resume, and ping
// handle at a time. Each restart starts claude and its MCP servers, so all at
// once spikes CPU, memory, and keychain logins.
const defaultParallel = 4

// addParallel adds --parallel, which defaults to restart.parallel, else
// defaultParallel.
func (app *App) addParallel(cmd *cobra.Command, n *countFlag) {
	*n = countFlag{n: defaultParallel, least: 1}
	if p := int(app.Config.Restart.Parallel); p > 0 {
		n.n = p
	}
	cmd.Flags().VarP(n, "parallel", "j", "how many sessions to handle at a time")
}

// inParallel runs do for each item, up to n at a time, in order. Once ctx
// ends, as at the first Ctrl-C, it starts no more and returns the items it
// never started. Items in flight finish, since do gets ctx without its cancel.
// do prints through inLane.
func inParallel[T any](ctx context.Context, n int, items []T, do func(ctx context.Context, item T)) (notStarted []T) {
	hand := context.WithoutCancel(ctx)
	all := &lanes{queued: make([][]func(), len(items)), done: make([]bool, len(items))}
	slots := make(chan struct{}, max(n, 1))
	var wg sync.WaitGroup
	// A panic is raised again in the caller once the rest finish, so deferred
	// calls such as freeing the run lock still run.
	var panicked atomic.Pointer[any]
	for i, item := range items {
		slots <- struct{}{}
		if ctx.Err() != nil || panicked.Load() != nil {
			notStarted = items[i:]
			break
		}
		wg.Go(func() {
			defer func() {
				if r := recover(); r != nil {
					panicked.CompareAndSwap(nil, &r)
				}
			}()
			// The lane finishes before the slot frees, so with one slot each
			// item's output prints before the next item starts.
			defer func() { <-slots }()
			defer all.finish(i)
			do(context.WithValue(hand, laneKey{}, lane{all, i}), item)
		})
	}
	wg.Wait()
	if r := panicked.Load(); r != nil {
		panic(*r)
	}
	return notStarted
}

// lanes prints the output of items that run at once in item order. The first
// unfinished item prints as it goes, and each later one holds its output until
// every item before it finishes.
type lanes struct {
	mu     sync.Mutex
	head   int
	queued [][]func()
	done   []bool
}

// lane is one item's place in lanes.
type lane struct {
	all *lanes
	i   int
}

type laneKey struct{}

// inLane runs print, which prints or collects one item's results, in the order
// of ctx's item. Outside inParallel it runs at once. Calls never overlap, so
// print may append to shared results, but it must not call inLane.
func inLane(ctx context.Context, print func()) {
	l, ok := ctx.Value(laneKey{}).(lane)
	if !ok {
		print()
		return
	}
	l.all.mu.Lock()
	defer l.all.mu.Unlock()
	if l.i == l.all.head {
		print()
		return
	}
	l.all.queued[l.i] = append(l.all.queued[l.i], print)
}

// finish marks item i done and prints the held output of the items after it,
// up to the next unfinished one.
func (all *lanes) finish(i int) {
	all.mu.Lock()
	defer all.mu.Unlock()
	all.done[i] = true
	for all.head < len(all.done) && all.done[all.head] {
		all.head++
		if all.head < len(all.queued) {
			for _, print := range all.queued[all.head] {
				print()
			}
			all.queued[all.head] = nil
		}
	}
}

// polls lets concurrent waits share claude agents listings: one listing per
// account per poll, however many sessions wait.
type polls struct {
	mu sync.Mutex
	// started numbers the listings.
	started int
	// flights are the listings running now, by account.
	flights map[claude.ConfigDir]*flight
}

// flight is one listing that several waits can share.
type flight struct {
	n        int
	done     chan struct{}
	sessions []claude.Session
	err      error
}

// waitList returns a lister for one wait on dir's account, finished sessions
// included. Each call returns a listing that started after the wait's previous
// call, shared with other waits that call while it runs.
func (app *App) waitList(dir claude.ConfigDir) func(ctx context.Context) ([]claude.Session, error) {
	p := &app.polls
	p.mu.Lock()
	seen := p.started
	p.mu.Unlock()
	return func(ctx context.Context) ([]claude.Session, error) {
		for {
			p.mu.Lock()
			f, running := p.flights[dir]
			if !running {
				p.started++
				f = &flight{n: p.started, done: make(chan struct{})}
				if p.flights == nil {
					p.flights = map[claude.ConfigDir]*flight{}
				}
				p.flights[dir] = f
				p.mu.Unlock()
				f.sessions, f.err = app.Agents.Sessions(ctx, dir, true)
				p.mu.Lock()
				delete(p.flights, dir)
				p.mu.Unlock()
				close(f.done)
			} else {
				p.mu.Unlock()
				select {
				case <-f.done:
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			// Skip a listing that started before this wait's last call, since
			// it may predate what the wait is for, and one another wait's
			// Ctrl-C cut short.
			if f.n <= seen || errors.Is(f.err, context.Canceled) && ctx.Err() == nil {
				continue
			}
			seen = f.n
			return slices.Clone(f.sessions), f.err
		}
	}
}
