package queue_test

import (
	"context"
	"fmt"
	"time"

	"github.com/cuonggt/tug/queue"
	"github.com/cuonggt/tug/queue/queuetest"
)

// A kind of job is handled once, and pushed whenever the app needs one
// run: the queue runs each with the value it was pushed with, beside the
// server, by Run, and Drain runs what's due in the caller, as a test does.
func Example() {
	// An app's Store keeps the jobs in its database, as the starters'
	// tables do; Memory keeps them for a test.
	q := queue.New(queue.Config{Store: &queuetest.Memory{}})
	welcome := queue.Handle(q, "welcome-mail", func(ctx context.Context, email string) error {
		fmt.Println("mailing", email)
		return nil
	})

	ctx := context.Background()
	if err := welcome.Push(ctx, "ann@example.com"); err != nil {
		panic(err)
	}
	if err := q.Drain(ctx); err != nil {
		panic(err)
	}
	// Output: mailing ann@example.com
}

// Every is a schedule of a time's multiples, from midnight UTC, as a
// kind's Schedule runs it: every quarter of an hour, here.
func ExampleEvery() {
	quarters := queue.Every(15 * time.Minute)
	at := time.Date(2026, 11, 27, 9, 7, 0, 0, time.UTC)
	for range 3 {
		at = quarters.Next(at)
		fmt.Println(at.Format("15:04"))
	}
	// Output:
	// 09:15
	// 09:30
	// 09:45
}

// Cron is a schedule written as cron has it, in UTC, as a kind's Schedule
// runs it: prune.Schedule(queue.Cron("30 9 * * 1-5"), Prune{}) runs at
// 9:30 on weekdays.
func ExampleCron() {
	weekdays := queue.Cron("30 9 * * 1-5")
	at := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	for range 3 {
		at = weekdays.Next(at)
		fmt.Println(at.Format("Mon 2 Jan 15:04"))
	}
	// Output:
	// Mon 30 Nov 09:30
	// Tue 1 Dec 09:30
	// Wed 2 Dec 09:30
}

// NewChain runs its steps in order: each is pushed as the one before it is
// done, so only one of them is on the queue at a time, and a step that
// fails for good drops the steps after it and runs the chain's Catch.
func ExampleNewChain() {
	q := queue.New(queue.Config{Store: &queuetest.Memory{}})
	unpack := queue.Handle(q, "unpack", func(_ context.Context, upload int) error {
		fmt.Println("unpacking", upload)
		return nil
	})
	notify := queue.Handle(q, "notify", func(_ context.Context, upload int) error {
		fmt.Println("telling the owner of", upload)
		return nil
	})

	ctx := context.Background()
	chain := queue.NewChain(unpack.Step(7), notify.Step(7))
	if err := chain.Push(ctx); err != nil {
		panic(err)
	}
	if err := q.Drain(ctx); err != nil {
		panic(err)
	}
	// Output:
	// unpacking 7
	// telling the owner of 7
}

// NewBatch pushes a set of jobs, which run in no order, and whose last one
// ends the batch and runs its Then. FindBatch says where one stands, by
// the BatchID the push gives back.
func ExampleNewBatch() {
	q := queue.New(queue.Config{Store: &queuetest.Memory{}})
	mail := queue.Handle(q, "newsletter", func(context.Context, int) error { return nil })
	report := queue.Handle(q, "report", func(_ context.Context, sent int) error {
		fmt.Println("sent", sent)
		return nil
	})

	ctx := context.Background()
	id, err := queue.NewBatch(mail.Step(1), mail.Step(2), mail.Step(3)).
		Name("the November newsletter").
		Then(report.Step(3)).
		Push(ctx)
	if err != nil {
		panic(err)
	}
	if err := q.Drain(ctx); err != nil {
		panic(err)
	}
	b, err := q.FindBatch(ctx, id)
	if err != nil {
		panic(err)
	}
	fmt.Println(b.Name, "ended:", b.Ended(), "— failed:", b.Failed)
	// Output:
	// sent 3
	// the November newsletter ended: true — failed: 0
}
