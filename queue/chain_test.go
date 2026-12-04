package queue_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/cuonggt/tug/queue"
	"github.com/cuonggt/tug/queue/queuetest"
)

// steps gives a queue four kinds that write their name and value to ran,
// resize failing for good when fail is set, and returns the kinds by name
// for a chain or a batch to make steps of.
func steps(t *testing.T, cfg queue.Config, fail bool) (*queue.Queue, *store, *clock, *[]string, map[string]*queue.Kind[greeting]) {
	t.Helper()
	q, s, c := newQueue(cfg)
	var ran []string
	note := func(name string) func(context.Context, greeting) error {
		return func(_ context.Context, g greeting) error {
			ran = append(ran, name+":"+g.Name)
			if fail && name == "resize" {
				return queue.Permanent(errors.New("the file isn't an image"))
			}
			return nil
		}
	}
	kinds := make(map[string]*queue.Kind[greeting])
	for _, name := range []string{"import", "resize", "notify", "sweep"} {
		kinds[name] = queue.Handle(q, name, note(name))
	}
	return q, s, c, &ran, kinds
}

func TestAChainsStepsRunInOrderWithTheValuesTheyWerePushedWith(t *testing.T) {
	q, _, _, ran, k := steps(t, queue.Config{}, false)
	chain := queue.NewChain(
		k["import"].Step(greeting{Name: "a"}),
		k["resize"].Step(greeting{Name: "b"}),
		k["notify"].Step(greeting{Name: "c"}),
	)
	if err := chain.Push(ctx); err != nil {
		t.Fatal(err)
	}
	if err := q.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	want := []string{"import:a", "resize:b", "notify:c"}
	if !slices.Equal(*ran, want) {
		t.Fatalf("ran %v, want %v", *ran, want)
	}
}

func TestOnlyOneOfAChainsStepsIsOnTheQueueAtATime(t *testing.T) {
	q, s, c, ran, k := steps(t, queue.Config{}, false)
	err := queue.NewChain(
		k["import"].Step(greeting{Name: "a"}),
		k["resize"].Step(greeting{Name: "b"}),
	).Push(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// One job waits, not two: the second isn't pushed until the first is
	// done.
	first, err := s.Claim(ctx, c.now(), c.now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if first == nil {
		t.Fatal("no job was claimed, with a chain pushed")
	}
	if first.Kind != "import" {
		t.Errorf("claimed a %s job first, want import", first.Kind)
	}
	if next, err := s.Claim(ctx, c.now(), c.now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	} else if next != nil {
		t.Errorf("claimed a second job, %s, while the chain's first step runs", next.Kind)
	}
	// Put it back so Drain runs the chain from the start.
	first.RunAt = c.now()
	if err := s.Retry(ctx, first); err != nil {
		t.Fatal(err)
	}
	if err := q.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(*ran, []string{"import:a", "resize:b"}) {
		t.Fatalf("ran %v", *ran)
	}
}

func TestAStepThatFailsForGoodDropsTheRestOfTheChainAndRunsItsCatch(t *testing.T) {
	q, _, _, ran, k := steps(t, queue.Config{}, true)
	chain := queue.NewChain(
		k["import"].Step(greeting{Name: "a"}),
		k["resize"].Step(greeting{Name: "b"}),
		k["notify"].Step(greeting{Name: "c"}),
	).Catch(k["sweep"].Step(greeting{Name: "d"}))
	if err := chain.Push(ctx); err != nil {
		t.Fatal(err)
	}
	if err := q.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	want := []string{"import:a", "resize:b", "sweep:d"}
	if !slices.Equal(*ran, want) {
		t.Fatalf("ran %v, want %v: the step after the failure should be dropped and the Catch run", *ran, want)
	}
}

func TestAChainWithNoCatchStopsAtTheStepThatFailed(t *testing.T) {
	q, s, _, ran, k := steps(t, queue.Config{}, true)
	err := queue.NewChain(
		k["import"].Step(greeting{Name: "a"}),
		k["resize"].Step(greeting{Name: "b"}),
		k["notify"].Step(greeting{Name: "c"}),
	).Push(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(*ran, []string{"import:a", "resize:b"}) {
		t.Fatalf("ran %v, want the chain to stop where it failed", *ran)
	}
	if len(s.failed) != 1 || s.failed[0].Kind != "resize" {
		t.Errorf("failed %v, want the resize step alone", s.failed)
	}
}

func TestAChainsStepsCarryWhatItsPushCarried(t *testing.T) {
	q, _, _, _, _ := steps(t, queue.Config{Carry: []queue.Carrier{tenant{}}}, false)
	var carried []string
	watch := queue.Handle(q, "watch", func(ctx context.Context, _ greeting) error {
		carried = append(carried, tenantOf(ctx))
		return nil
	})
	chain := queue.NewChain(
		watch.Step(greeting{Name: "a"}),
		watch.Step(greeting{Name: "b"}),
	)
	if err := chain.Push(context.WithValue(ctx, tenantKey{}, "acme")); err != nil {
		t.Fatal(err)
	}
	if err := q.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(carried, []string{"acme", "acme"}) {
		t.Fatalf("the steps carried %v, want acme twice: a chain's later steps carry what its push did", carried)
	}
}

func TestAChainOfOneStepIsJustAJob(t *testing.T) {
	q, _, _, ran, k := steps(t, queue.Config{}, false)
	if err := queue.NewChain(k["import"].Step(greeting{Name: "a"})).Push(ctx); err != nil {
		t.Fatal(err)
	}
	if err := q.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(*ran, []string{"import:a"}) {
		t.Fatalf("ran %v, want import:a", *ran)
	}
}

func TestAChainNeedsAStoreThatPushesItsNextJobWithTheOneBeforeDone(t *testing.T) {
	q := queue.New(queue.Config{Store: plain{&queuetest.Memory{}}})
	one := queue.Handle(q, "one", func(context.Context, greeting) error { return nil })
	mustPanic(t, "a chain with a Store that doesn't push its next job", func() {
		queue.NewChain(one.Step(greeting{Name: "a"})).Push(ctx)
	})
}

func TestAChainRefusesStepsItCantRun(t *testing.T) {
	q, _, _, _, k := steps(t, queue.Config{}, false)
	unique := queue.Handle(q, "reindex", func(context.Context, greeting) error { return nil }, queue.Unique())
	other := queue.New(queue.Config{Store: &queuetest.Memory{}})
	elsewhere := queue.Handle(other, "import", func(context.Context, greeting) error { return nil })

	mustPanic(t, "a chain of no steps", func() { queue.NewChain() })
	mustPanic(t, "a chain with a step of a unique kind", func() {
		queue.NewChain(k["import"].Step(greeting{Name: "a"}), unique.Step(greeting{Name: "b"}))
	})
	mustPanic(t, "a Catch of a unique kind", func() {
		queue.NewChain(k["import"].Step(greeting{Name: "a"})).Catch(unique.Step(greeting{Name: "b"}))
	})
	mustPanic(t, "a chain of steps of two queues", func() {
		queue.NewChain(k["import"].Step(greeting{Name: "a"}), elsewhere.Step(greeting{Name: "b"}))
	})
	mustPanic(t, "a chain with a step of no queue", func() {
		queue.NewChain(k["import"].Step(greeting{Name: "a"}), queue.Step{})
	})
	mustPanic(t, "a batch with a step of no queue", func() {
		queue.NewBatch(queue.Step{})
	})
}
