package queue_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/cuonggt/tug/queue"
	"github.com/cuonggt/tug/queue/queuetest"
)

func TestABatchsJobsAllRunAndThenItsThen(t *testing.T) {
	q, _, _, ran, k := steps(t, queue.Config{}, false)
	id, err := queue.NewBatch(
		k["import"].Step(greeting{Name: "a"}),
		k["import"].Step(greeting{Name: "b"}),
		k["import"].Step(greeting{Name: "c"}),
	).Name("three files").Then(k["notify"].Step(greeting{Name: "done"})).Push(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if id == "" {
		t.Fatal("Push gave back no BatchID")
	}
	if err := q.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	// The three jobs run in any order; the Then runs after all of them.
	if len(*ran) != 4 {
		t.Fatalf("ran %v, want the three jobs and the Then", *ran)
	}
	if last := (*ran)[3]; last != "notify:done" {
		t.Errorf("ran %v: the Then should come last, not %s", *ran, last)
	}
	for _, want := range []string{"import:a", "import:b", "import:c"} {
		if !slices.Contains(*ran, want) {
			t.Errorf("ran %v, with no %s", *ran, want)
		}
	}
	b, err := q.FindBatch(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if b == nil {
		t.Fatal("the batch isn't there after its jobs ran")
	}
	if b.Name != "three files" || b.Total != 3 || b.Pending != 0 || b.Failed != 0 || !b.Ended() {
		t.Errorf("the batch is %+v, want three files, 3 total, none pending or failed, ended", b)
	}
}

func TestAJobThatFailsForGoodEndsABatchInItsCatch(t *testing.T) {
	q, _, _, ran, k := steps(t, queue.Config{}, true)
	id, err := queue.NewBatch(
		k["import"].Step(greeting{Name: "a"}),
		k["resize"].Step(greeting{Name: "b"}),
	).Then(k["notify"].Step(greeting{Name: "then"})).
		Catch(k["notify"].Step(greeting{Name: "catch"})).
		Finally(k["sweep"].Step(greeting{Name: "finally"})).Push(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(*ran, "notify:then") {
		t.Errorf("ran %v: the Then shouldn't run for a batch with a failure", *ran)
	}
	for _, want := range []string{"notify:catch", "sweep:finally"} {
		if !slices.Contains(*ran, want) {
			t.Errorf("ran %v, with no %s", *ran, want)
		}
	}
	b, err := q.FindBatch(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if b.Failed != 1 || !b.Ended() {
		t.Errorf("the batch is %+v, want one failure and ended", b)
	}
}

func TestAFailureCancelsTheRestOfABatchUnlessItKeepsGoing(t *testing.T) {
	for _, keepGoing := range []bool{false, true} {
		name := "a failure cancels the jobs of a batch that wait"
		if keepGoing {
			name = "KeepGoing lets them run"
		}
		t.Run(name, func(t *testing.T) {
			q, s, c, ran, k := steps(t, queue.Config{}, true)
			b := queue.NewBatch(
				k["resize"].Step(greeting{Name: "fails"}),
				k["import"].Step(greeting{Name: "waits"}),
			)
			if keepGoing {
				b = b.KeepGoing()
			}
			if _, err := b.Push(ctx); err != nil {
				t.Fatal(err)
			}
			// Run the failing job alone: resize has no attempts left, as
			// it fails permanently.
			first, err := s.Claim(ctx, c.now(), c.now().Add(time.Minute))
			if err != nil {
				t.Fatal(err)
			}
			for first != nil && first.Kind != "resize" {
				// Put it back and look for the resize job.
				first.RunAt = c.now().Add(time.Hour)
				if err := s.Retry(ctx, first); err != nil {
					t.Fatal(err)
				}
				if first, err = s.Claim(ctx, c.now(), c.now().Add(time.Minute)); err != nil {
					t.Fatal(err)
				}
			}
			if first == nil {
				t.Fatal("the failing job was never claimed")
			}
			first.RunAt = c.now()
			if err := s.Retry(ctx, first); err != nil {
				t.Fatal(err)
			}
			c.add(2 * time.Hour)
			if err := q.Drain(ctx); err != nil {
				t.Fatal(err)
			}
			switch ranImport := slices.Contains(*ran, "import:waits"); {
			case keepGoing && !ranImport:
				t.Errorf("ran %v: with KeepGoing the other job should still run", *ran)
			case !keepGoing && ranImport:
				t.Errorf("ran %v: without KeepGoing the other job should be cancelled", *ran)
			}
		})
	}
}

func TestACancelledBatchDropsTheJobsThatWaitAndRunsNoThen(t *testing.T) {
	q, _, _, ran, k := steps(t, queue.Config{}, false)
	id, err := queue.NewBatch(
		k["import"].Step(greeting{Name: "a"}),
		k["import"].Step(greeting{Name: "b"}),
	).Then(k["notify"].Step(greeting{Name: "then"})).
		Finally(k["sweep"].Step(greeting{Name: "finally"})).Push(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cancelled, err := q.CancelBatch(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if !cancelled {
		t.Fatal("CancelBatch found no batch to cancel")
	}
	if err := q.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(*ran, "import:a") || slices.Contains(*ran, "import:b") {
		t.Errorf("ran %v: a cancelled batch's waiting jobs shouldn't run", *ran)
	}
	if slices.Contains(*ran, "notify:then") {
		t.Errorf("ran %v: a cancelled batch runs no Then", *ran)
	}
	if !slices.Contains(*ran, "sweep:finally") {
		t.Errorf("ran %v, with no sweep:finally: a cancelled batch still ends in its Finally", *ran)
	}
	b, err := q.FindBatch(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Cancelled || !b.Ended() {
		t.Errorf("the batch is %+v, want cancelled and ended", b)
	}
}

func TestCancellingABatchTwiceEndsItOnce(t *testing.T) {
	q, _, _, ran, k := steps(t, queue.Config{}, false)
	id, err := queue.NewBatch(k["import"].Step(greeting{Name: "a"})).
		Finally(k["sweep"].Step(greeting{Name: "finally"})).Push(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if found, err := q.CancelBatch(ctx, id); err != nil || !found {
			t.Fatalf("CancelBatch: %v, %v", found, err)
		}
	}
	if err := q.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if n := slices.IndexFunc(*ran, func(s string) bool { return s == "sweep:finally" }); n < 0 {
		t.Fatalf("ran %v, with no Finally", *ran)
	}
	var times int
	for _, r := range *ran {
		if r == "sweep:finally" {
			times++
		}
	}
	if times != 1 {
		t.Errorf("the Finally ran %d times, want once", times)
	}
}

func TestFindingABatchThatIsntThere(t *testing.T) {
	q, _, _, _, _ := steps(t, queue.Config{}, false)
	b, err := q.FindBatch(ctx, "999")
	if err != nil {
		t.Fatal(err)
	}
	if b != nil {
		t.Errorf("found %+v for a batch that was never pushed", b)
	}
	if found, err := q.CancelBatch(ctx, "999"); err != nil || found {
		t.Errorf("CancelBatch: %v, %v, want false", found, err)
	}
}

func TestABatchNeedsAStoreThatKeepsBatches(t *testing.T) {
	q := queue.New(queue.Config{Store: plain{&queuetest.Memory{}}})
	one := queue.Handle(q, "one", func(context.Context, greeting) error { return nil })
	mustPanic(t, "a batch with a Store that keeps none", func() {
		queue.NewBatch(one.Step(greeting{Name: "a"})).Push(ctx)
	})
	mustPanic(t, "FindBatch with a Store that keeps none", func() { q.FindBatch(ctx, "1") })
	mustPanic(t, "CancelBatch with a Store that keeps none", func() { q.CancelBatch(ctx, "1") })
}

func TestABatchRefusesStepsItCantRun(t *testing.T) {
	q, _, _, _, k := steps(t, queue.Config{}, false)
	unique := queue.Handle(q, "reindex", func(context.Context, greeting) error { return nil }, queue.Unique())
	mustPanic(t, "a batch of no steps", func() { queue.NewBatch() })
	mustPanic(t, "a batch with a step of a unique kind", func() {
		queue.NewBatch(unique.Step(greeting{Name: "a"}))
	})
	mustPanic(t, "a Then of a unique kind", func() {
		queue.NewBatch(k["import"].Step(greeting{Name: "a"})).Then(unique.Step(greeting{Name: "b"}))
	})
}
