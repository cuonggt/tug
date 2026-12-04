package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

// A BatchID names a batch, which FindBatch finds it by: what Push gives
// back, for the app to keep beside whatever the batch is about.
type BatchID string

// Batch is a set of jobs pushed together, as a Store keeps it: how many
// there were, how many are left to run, how many failed, and the steps to
// push once it ends. A Queue's FindBatch gives one back.
type Batch struct {
	// ID is the Store's name for the batch, which PushBatch sets.
	ID BatchID

	// Name is what the app called it, for someone reading a list of them.
	// It needn't be unique, and may be empty.
	Name string

	// Total is how many jobs were pushed with it.
	Total int

	// Pending is how many of them are still to run: a job counts off once
	// it's done or has failed for good, and the jobs cancelled count off
	// together.
	Pending int

	// Failed is how many of its jobs have failed for good.
	Failed int

	// KeepGoing says that a job that fails doesn't cancel the rest, for
	// PendingBatch.KeepGoing.
	KeepGoing bool

	// Cancelled says the batch was cancelled: the jobs of it that waited
	// are gone, and no Then runs.
	Cancelled bool

	// Callbacks is the Then, Catch and Finally to push once the batch
	// ends, as JSON the queue reads and the Store keeps, byte for byte.
	Callbacks []byte

	// CreatedAt is when it was pushed, and EndedAt when its last job was
	// counted off, which is zero while it's running.
	CreatedAt time.Time
	EndedAt   time.Time
}

// Ended says whether every job of the batch has run or been counted off.
func (b *Batch) Ended() bool { return !b.EndedAt.IsZero() }

// PendingBatch is a batch being built, which Push puts on the queue.
// NewBatch makes one.
type PendingBatch struct {
	q     *Queue
	steps []Step
	name  string

	then, catch, finally *Step

	keepGoing bool
	store     Store
	in        bool
	err       error
}

// NewBatch returns a batch of the steps, which run as the queue's workers
// come free, in no particular order, under their own kinds' limits. Its
// Then runs once they're all done.
//
// It panics without a step, for steps of more than one Queue, or for a
// step of a Unique kind, as NewChain does: a push that did nothing would
// leave the batch waiting for a job that was never pushed.
func NewBatch(steps ...Step) *PendingBatch {
	b := &PendingBatch{steps: steps}
	if len(steps) == 0 {
		panic("queue: NewBatch() without a step: a batch needs something to run")
	}
	b.q = steps[0].q
	for _, s := range steps {
		if s.q == nil {
			panic("queue: a batch with a step that no Kind.Step made; a Step's zero value is no job")
		}
		if s.q != b.q {
			panic(fmt.Sprintf("queue: a batch of steps of two queues, %s and %s", steps[0].kind, s.kind))
		}
		if b.err == nil {
			b.err = s.err
		}
	}
	b.store = b.q.store
	b.q.chainable(steps)
	return b
}

// Name names the batch, for someone reading a list of them: "the November
// newsletter", say. It needn't be unique.
func (b *PendingBatch) Name(name string) *PendingBatch {
	b.name = name
	return b
}

// Then is a step to run once every job of the batch is done, and none has
// failed. A cancelled batch doesn't run it.
func (b *PendingBatch) Then(s Step) *PendingBatch { return b.callback(&b.then, s) }

// Catch is a step to run once the batch has ended with a job that failed
// for good. It runs once, however many of them failed.
func (b *PendingBatch) Catch(s Step) *PendingBatch { return b.callback(&b.catch, s) }

// Finally is a step to run once the batch has ended, whether its jobs ran,
// failed or were cancelled. It's pushed beside the Then or the Catch, so
// the two may run at once: a step that must follow them is a Chain of its
// own.
func (b *PendingBatch) Finally(s Step) *PendingBatch { return b.callback(&b.finally, s) }

// callback keeps s as one of the batch's callbacks.
func (b *PendingBatch) callback(at **Step, s Step) *PendingBatch {
	b.q.chainable([]Step{s})
	if b.err == nil {
		b.err = s.err
	}
	*at = &s
	return b
}

// KeepGoing has the jobs of the batch that haven't run run even once one
// of them has failed for good. Without it, the first failure cancels the
// jobs of the batch that wait. Either way the batch ends in its Catch.
func (b *PendingBatch) KeepGoing() *PendingBatch {
	b.keepGoing = true
	return b
}

// In is the batch, pushing to s rather than to the queue's Store: one the
// app makes from a transaction of its own, as a Kind's In is, so the batch
// and its jobs are kept with what else the transaction writes, or not at
// all.
func (b *PendingBatch) In(s Store) *PendingBatch {
	if s == nil {
		panic("queue: PendingBatch.In(nil): a batch needs a Store to go in")
	}
	batchStore(s)
	b.store, b.in = s, true
	return b
}

// Push puts the batch's jobs on the queue, to run as workers come free,
// and gives back the ID to find the batch by.
func (b *PendingBatch) Push(ctx context.Context) (BatchID, error) {
	return b.PushAt(ctx, b.q.now())
}

// PushAt puts the batch's jobs on the queue to run at at, or as soon after
// as workers are free, and gives back the ID to find the batch by.
func (b *PendingBatch) PushAt(ctx context.Context, at time.Time) (BatchID, error) {
	if b.err != nil {
		return "", b.err
	}
	batchStore(b.store)
	callbacks, err := (&callbacksWire{
		Then:    b.then.wireOrNil(),
		Catch:   b.catch.wireOrNil(),
		Finally: b.finally.wireOrNil(),
	}).bytes()
	if err != nil {
		return "", err
	}
	carried, err := b.q.carried(ctx, b.store)
	if err != nil {
		return "", fmt.Errorf("queue: pushing a batch: %w", err)
	}
	batch := &Batch{
		Name:      b.name,
		Total:     len(b.steps),
		Pending:   len(b.steps),
		KeepGoing: b.keepGoing,
		Callbacks: callbacks,
		CreatedAt: b.q.now(),
	}
	jobs := make([]*Job, 0, len(b.steps))
	for _, s := range b.steps {
		j, err := b.q.jobFor(s.wire(), at, nil, "")
		if err != nil {
			return "", err
		}
		j.Carried = carried
		jobs = append(jobs, j)
	}
	if err := b.store.(BatchStore).PushBatch(ctx, batch, jobs); err != nil {
		return "", fmt.Errorf("queue: pushing a batch: %w", err)
	}
	if !b.in && !at.After(b.q.now()) {
		b.q.poke()
	}
	return batch.ID, nil
}

// FindBatch is the batch with the ID, or nil for one the Store hasn't:
// one that was never pushed, or that has been pruned.
//
// It panics when the queue's Store isn't a BatchStore.
func (q *Queue) FindBatch(ctx context.Context, id BatchID) (*Batch, error) {
	batchStore(q.store)
	b, err := q.store.(BatchStore).FindBatch(ctx, string(id))
	if err != nil {
		return nil, fmt.Errorf("queue: finding batch %s: %w", id, err)
	}
	return b, nil
}

// CancelBatch stops a batch: the jobs of it that wait are dropped, and it
// runs no Then. The jobs a claim holds run to the end, as a claim can't be
// taken back, and the batch's Finally is pushed once the last of them has.
// It says whether there was a batch to cancel.
//
// It panics when the queue's Store isn't a BatchStore.
func (q *Queue) CancelBatch(ctx context.Context, id BatchID) (bool, error) {
	batchStore(q.store)
	ended, found, err := q.store.(BatchStore).CancelBatch(ctx, string(id))
	if err != nil {
		return false, fmt.Errorf("queue: cancelling batch %s: %w", id, err)
	}
	q.ended(ctx, ended)
	return found, nil
}

// callbacksWire is a batch's callbacks, as its Store keeps them.
type callbacksWire struct {
	Then    *stepWire `json:"then,omitempty"`
	Catch   *stepWire `json:"catch,omitempty"`
	Finally *stepWire `json:"finally,omitempty"`
}

// bytes is the callbacks as a Store keeps them, or nil for none.
func (w *callbacksWire) bytes() ([]byte, error) {
	if w.Then == nil && w.Catch == nil && w.Finally == nil {
		return nil, nil
	}
	b, err := json.Marshal(w)
	if err != nil {
		return nil, fmt.Errorf("queue: a batch's callbacks: %w", err)
	}
	return b, nil
}

// batchStore panics unless s keeps batches.
func batchStore(s Store) {
	if _, ok := s.(BatchStore); !ok {
		panic(fmt.Sprintf("queue: a batch needs a Store that keeps batches, a BatchStore, and %T isn't one", s))
	}
}

// ended pushes the callbacks of a batch that has just ended: its Then when
// every job ran, its Catch when one failed, and its Finally either way. A
// cancelled batch runs no Then. Their errors go to the log, as OnFail's
// do: the batch is over, and there's no job left to fail.
func (q *Queue) ended(ctx context.Context, b *Batch) {
	if b == nil || len(b.Callbacks) == 0 {
		return
	}
	w := new(callbacksWire)
	if err := json.Unmarshal(b.Callbacks, w); err != nil {
		slog.Error("a batch's callbacks can't be read, and don't run", "batch", b.ID, "name", b.Name, "err", err)
		return
	}
	push := []*stepWire{w.Finally}
	switch {
	case b.Failed > 0:
		push = append(push, w.Catch)
	case !b.Cancelled:
		push = append(push, w.Then)
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	for _, step := range push {
		if step == nil {
			continue
		}
		j, err := q.jobFor(*step, q.now(), nil, "")
		if err != nil {
			slog.Error("a callback of a batch that ended can't be pushed", "batch", b.ID, "name", b.Name, "callback", step.Kind, "err", err)
			continue
		}
		if err := q.store.Push(ctx, j); err != nil {
			slog.Error("a callback of a batch that ended can't be pushed", "batch", b.ID, "name", b.Name, "callback", step.Kind, "err", err)
			continue
		}
		q.poke()
	}
}

// batchDone counts j off its batch as having run, with its Done, and gives
// back the batch when j was the last of it left to run. A Store that keeps
// no batches, where the job belongs to one an instance with another Store
// pushed, simply finishes the job.
func (q *Queue) batchDone(ctx context.Context, j *Job) (*Batch, error) {
	s, ok := q.store.(BatchStore)
	if !ok {
		slog.Error("a job of a batch, in a Store that keeps no batches: the batch is left as it was", about(j, "batch", j.Batch)...)
		return nil, q.store.Done(ctx, j)
	}
	return s.BatchDone(ctx, j)
}

// fail keeps j as failed, and counts it off its batch, if it has one,
// giving the batch back when j was the last of it.
func (q *Queue) fail(ctx context.Context, j *Job) (*Batch, error) {
	s, ok := q.store.(BatchStore)
	if j.Batch == "" || !ok {
		return nil, q.store.Fail(ctx, j)
	}
	return s.BatchFailed(ctx, j)
}
