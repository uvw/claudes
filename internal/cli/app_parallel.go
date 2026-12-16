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

// defaultParallel is how many sessions restart, pause, resume, and ping handle
// at a time. Each restart starts a claude process and its MCP servers, so all
// at once would spike CPU, memory, and keychain logins.
const defaultParallel = 4

// addParallel adds --parallel, which defaults to restart.parallel from the
// config, or to defaultParallel.
func (app *App) addParallel(cmd *cobra.Command, n *countFlag) {
	*n = countFlag{n: defaultParallel, least: 1}
	if p := int(app.Config.Restart.Parallel); p > 0 {
		n.n = p
	}
	cmd.Flags().Var(n, "parallel", "how many sessions to handle at a time")
}

// inParallel runs do for each of items, up to n at a time, starting them in
// order. Once ctx ends, as at the first Ctrl-C, it starts no more and returns
// the items it never started; those in flight finish, since do runs under ctx
// without its cancel. do prints through inLane.
func inParallel[T any](ctx context.Context, n int, items []T, do func(ctx context.Context, item T)) (notStarted []T) {
	hand := context.WithoutCancel(ctx)
	all := &lanes{queued: make([][]func(), len(items)), done: make([]bool, len(items))}
	slots := make(chan struct{}, max(n, 1))
	var wg sync.WaitGroup
	// A panic goes on in the caller's goroutine once the rest finish, so the
	// deferred calls up the stack, such as freeing the run lock, still run.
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
			// The lane prints before the slot frees, so with one slot each
			// item's output is out before the next item starts.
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

// lanes holds the output of items that run at once, so it prints in their
// order: the first unfinished item prints as it goes, and each later one keeps
// its output until every item before it has finished.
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
// of the item ctx belongs to. Outside inParallel it runs at once. The calls of
// every lane run one at a time, so print may append to what they share, and
// must not call inLane itself.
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

// finish marks item i done, and prints what the items after it kept, up to the
// next one still running.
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

// polls lets the waits of sessions in flight share claude agents listings, so
// each poll lists an account once however many sessions wait on it.
type polls struct {
	mu sync.Mutex
	// started counts the listings started, and numbers each.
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

// waitList returns a function that lists the sessions of dir's account,
// finished ones too, for a wait that starts now. Each call returns a listing
// that started after the wait's previous look, and waits that look while one
// runs share it.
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
			// A listing that started before this wait last looked may
			// predate what it waits for, and one that another wait's Ctrl-C
			// cut short says nothing.
			if f.n <= seen || errors.Is(f.err, context.Canceled) && ctx.Err() == nil {
				continue
			}
			seen = f.n
			return slices.Clone(f.sessions), f.err
		}
	}
}
