package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

// A Step is one job of a kind, with the value it would be pushed with,
// which hasn't been pushed: a link in a Chain, or a batch's job or one of
// its callbacks. Kind.Step makes one.
//
// A step is pushed when its turn comes, by whichever instance of the app
// gets there, so it's kept as its kind's name and its value as JSON, and
// run as any other job of the kind: with the kind's attempts, timeout,
// Rate and OnFail, and listed as failed like any other.
type Step struct {
	q       *Queue
	kind    string
	payload []byte

	// err is what the value failed to become JSON with, which the push
	// that would have used the step returns.
	err error
}

// Step is one job of this kind, with v, for a Chain or a Batch to run. It
// isn't pushed: the chain or the batch pushes it when its turn comes.
func (k *Kind[T]) Step(v T) Step {
	s := Step{q: k.q, kind: k.name}
	payload, err := json.Marshal(v)
	if err != nil {
		s.err = fmt.Errorf("queue: the value of a %s step: %w", k.name, err)
		return s
	}
	s.payload = payload
	return s
}

// stepWire is a step as a chain or a batch keeps it, where the queue it
// belongs to and the handler's options are found again by its kind.
type stepWire struct {
	Kind    string          `json:"kind"`
	Payload json.RawMessage `json:"payload"`
}

// wire is s as a Store keeps it.
func (s Step) wire() stepWire {
	return stepWire{Kind: s.kind, Payload: s.payload}
}

// A Chain runs its steps in order: the first is pushed when the chain is,
// and each one after it as the one before it is done, in the same step as
// that one's Done, so nothing between them can lose it. A step that fails
// for good drops the steps after it and runs the chain's Catch.
//
// Only one of a chain's steps is on the queue at a time, so a chain of a
// hundred steps is a hundred pushes over its life and never a hundred jobs
// waiting. NewChain makes one.
type Chain struct {
	q     *Queue
	steps []Step
	catch *Step
	store Store
	in    bool
	err   error
}

// NewChain returns a Chain of the steps, in the order they're to run.
//
// It panics without a step, for steps of more than one Queue, or for a
// step of a Unique kind, whose push does nothing while a job of its value
// waits, which would leave the chain with nothing to run and nothing to
// wait for.
func NewChain(steps ...Step) *Chain {
	c := &Chain{steps: steps}
	if len(steps) == 0 {
		panic("queue: NewChain() without a step: a chain needs something to run")
	}
	c.q = steps[0].q
	for _, s := range steps {
		if s.q == nil {
			panic("queue: a chain with a step that no Kind.Step made; a Step's zero value is no job")
		}
		if s.q != c.q {
			panic(fmt.Sprintf("queue: a chain of steps of two queues, %s and %s", steps[0].kind, s.kind))
		}
		if c.err == nil {
			c.err = s.err
		}
	}
	c.store = c.q.store
	c.q.chainable(steps)
	return c
}

// Catch is a step to run once a step of the chain has failed for good, in
// place of the steps after it: to mark what the chain was about, or to
// tell someone. It runs as a job of its own kind, so what it does is the
// app's, and what the chain's failure was is in the log and in the job
// that failed, which a FailedStore lists.
//
// It panics for a step of a Unique kind, as NewChain does.
func (c *Chain) Catch(s Step) *Chain {
	c.q.chainable([]Step{s})
	if c.err == nil {
		c.err = s.err
	}
	c.catch = &s
	return c
}

// In is the chain, pushing to s rather than to the queue's Store: one the
// app makes from a transaction of its own, as a Kind's In is, so the
// chain's first step is kept with what else the transaction writes, or not
// at all. The steps after it are pushed by the workers that run the ones
// before, through the queue's own Store.
func (c *Chain) In(s Store) *Chain {
	if s == nil {
		panic("queue: Chain.In(nil): a chain needs a Store to go in")
	}
	chainStore(s)
	c.store, c.in = s, true
	return c
}

// Push puts the chain's first step on the queue, to run as soon as a
// worker is free, and keeps the rest with it.
func (c *Chain) Push(ctx context.Context) error {
	return c.PushAt(ctx, c.q.now())
}

// PushAt puts the chain's first step on the queue to run at at, or as soon
// after as a worker is free, and keeps the rest with it. The steps after
// it run as the one before each is done, whenever that is.
func (c *Chain) PushAt(ctx context.Context, at time.Time) error {
	if c.err != nil {
		return c.err
	}
	chainStore(c.store)
	rest := &chainWire{Catch: c.catch.wireOrNil()}
	for _, s := range c.steps[1:] {
		rest.Steps = append(rest.Steps, s.wire())
	}
	next, err := rest.bytes()
	if err != nil {
		return err
	}
	j, err := c.q.jobFor(c.steps[0].wire(), at, next, "")
	if err != nil {
		return err
	}
	if j.Carried, err = c.q.carried(ctx, c.store); err != nil {
		return fmt.Errorf("queue: pushing a %s chain: %w", j.Kind, err)
	}
	if err := c.store.Push(ctx, j); err != nil {
		return fmt.Errorf("queue: pushing a %s chain: %w", j.Kind, err)
	}
	if !c.in && !at.After(c.q.now()) {
		c.q.poke()
	}
	return nil
}

// wireOrNil is the step as a Store keeps it, or nil for no step.
func (s *Step) wireOrNil() *stepWire {
	if s == nil {
		return nil
	}
	w := s.wire()
	return &w
}

// chainWire is what's left of a chain, which the job that's running
// carries in its Next: the steps after it, and the chain's Catch.
type chainWire struct {
	Steps []stepWire `json:"steps,omitempty"`
	Catch *stepWire  `json:"catch,omitempty"`
}

// bytes is the rest of the chain as a Store keeps it, or nil when there's
// nothing left of it to keep.
func (w *chainWire) bytes() ([]byte, error) {
	if len(w.Steps) == 0 && w.Catch == nil {
		return nil, nil
	}
	b, err := json.Marshal(w)
	if err != nil {
		return nil, fmt.Errorf("queue: the rest of a chain: %w", err)
	}
	return b, nil
}

// chainOf is what's left of j's chain, or nil for a job that isn't a
// chain's. An error is the app's own doing: a Store that gave back
// something else, or a version of the app that wrote it another way.
func chainOf(j *Job) (*chainWire, error) {
	if len(j.Next) == 0 {
		return nil, nil
	}
	w := new(chainWire)
	if err := json.Unmarshal(j.Next, w); err != nil {
		return nil, fmt.Errorf("queue: the rest of the chain of job %s: %w", j.ID, err)
	}
	return w, nil
}

// chainable panics for a step the queue can't run in a chain or a batch:
// one of a kind it has no handler for, or of a Unique kind, whose push
// does nothing while a job of its value waits.
func (q *Queue) chainable(steps []Step) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, s := range steps {
		h, ok := q.handlers[s.kind]
		if !ok {
			panic(fmt.Sprintf("queue: a step of kind %q, which has no handler; give the queue its handlers first", s.kind))
		}
		if h.unique {
			panic(fmt.Sprintf("queue: a step of kind %q, whose jobs are unique: a push that does nothing while a job of its value waits would leave the chain or batch waiting for a job that was never pushed", s.kind))
		}
	}
}

// chainStore panics unless s pushes a chain's next job as the one before
// it is done.
func chainStore(s Store) {
	if _, ok := s.(ChainStore); !ok {
		panic(fmt.Sprintf("queue: a chain needs a Store that pushes its next job as the one before is done, a ChainStore, and %T isn't one", s))
	}
}

// jobFor is the job for the step w, due at at, with the flags its kind's
// handler gives its jobs, as Push would, and with the rest of its chain
// and the batch it belongs to.
func (q *Queue) jobFor(w stepWire, at time.Time, next []byte, batch string) (*Job, error) {
	q.mu.Lock()
	h, ok := q.handlers[w.Kind]
	q.mu.Unlock()
	if !ok {
		return nil, errNoHandler(w.Kind)
	}
	return &Job{
		Kind:    w.Kind,
		Payload: w.Payload,
		RunAt:   at,
		AtOnce:  h.atOnce,
		Next:    next,
		Batch:   batch,
	}, nil
}

// done tells the Store that j ran, and pushes the next step of its chain
// in the same step, so a chain can't be lost between the two. A job that
// isn't a chain's, or that was its last step, is simply done. A batch's
// job counts off its batch instead, and done gives the batch back when
// that job was the last of it.
func (q *Queue) done(ctx context.Context, j *Job) (*Batch, error) {
	if j.Batch != "" {
		return q.batchDone(ctx, j)
	}
	rest, err := chainOf(j)
	if err != nil || rest == nil || len(rest.Steps) == 0 {
		if err != nil {
			slog.Error("a job's chain can't be read, and the chain stops here", about(j, "err", err)...)
		}
		return nil, q.store.Done(ctx, j)
	}
	left := &chainWire{Steps: rest.Steps[1:], Catch: rest.Catch}
	kept, err := left.bytes()
	if err != nil {
		return nil, err
	}
	next, err := q.jobFor(rest.Steps[0], q.now(), kept, "")
	if err != nil {
		// A step of a kind this instance has no handler for: another may,
		// so the chain shouldn't be dropped. The job goes back to run
		// again, and the instance that knows the kind pushes it.
		return nil, err
	}
	next.Carried = j.Carried
	if err := q.store.(ChainStore).DoneAndPush(ctx, j, next); err != nil {
		return nil, err
	}
	q.poke()
	return nil, nil
}

// caught runs the Catch of the chain j belongs to, once j has failed for
// good, in place of the steps after it. Its error goes to the log, as
// OnFail's does: there's no job left to fail.
func (q *Queue) caught(ctx context.Context, j *Job) {
	rest, err := chainOf(j)
	if err != nil || rest == nil || rest.Catch == nil {
		if err != nil {
			slog.Error("a failed job's chain can't be read, so its Catch doesn't run", about(j, "err", err)...)
		}
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	catch, err := q.jobFor(*rest.Catch, q.now(), nil, "")
	if err != nil {
		slog.Error("the Catch of a failed job's chain can't be pushed", about(j, "err", err)...)
		return
	}
	catch.Carried = j.Carried
	if err := q.store.Push(ctx, catch); err != nil {
		slog.Error("the Catch of a failed job's chain can't be pushed", about(j, "catch", catch.Kind, "err", err)...)
		return
	}
	q.poke()
}
