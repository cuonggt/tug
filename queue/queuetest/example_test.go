package queuetest_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/cuonggt/tug/queue"
	"github.com/cuonggt/tug/queue/queuetest"
)

// Memory is a queue.Store in memory with every extra a Store may have, so
// a test runs any kind on it: a unique one, here, whose push of a value
// already waiting does nothing.
func ExampleMemory() {
	q := queue.New(queue.Config{Store: &queuetest.Memory{}})
	reindex := queue.Handle(q, "reindex", func(ctx context.Context, post int) error {
		fmt.Println("reindexing", post)
		return nil
	}, queue.Unique())

	ctx := context.Background()
	for _, post := range []int{7, 7, 8} {
		if err := reindex.Push(ctx, post); err != nil {
			panic(err)
		}
	}
	if err := q.Drain(ctx); err != nil {
		panic(err)
	}
	// Output:
	// reindexing 7
	// reindexing 8
}

// TestStore runs the promises a queue.Store makes, as tests, on one of the
// app's own, and those of each extra it has.
func ExampleTestStore() {
	// The test's own, as in func TestJobsTable(t *testing.T).
	var t *testing.T

	queuetest.TestStore(t, func(t *testing.T) queue.Store {
		return &queuetest.Memory{} // the app's Store, as the starters' jobs table
	})
}
