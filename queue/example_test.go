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
