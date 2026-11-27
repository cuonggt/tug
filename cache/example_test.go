package cache_test

import (
	"context"
	"fmt"
	"time"

	"github.com/cuonggt/tug/cache"
)

// Remember works a value out once and keeps it for its time, and the
// callers meanwhile get what's kept. A Cache with no Store keeps it in
// memory; one with a Store, as the starters' table, keeps it across the
// app's instances.
func ExampleRemember() {
	var c cache.Cache
	ctx := context.Background()
	for range 3 {
		count, err := cache.Remember(ctx, &c, "posts:count", time.Minute, func(ctx context.Context) (int, error) {
			fmt.Println("counting")
			return 42, nil
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(count)
	}
	// Output:
	// counting
	// 42
	// 42
	// 42
}

// A lock is held by one caller at a time, and with a Store, one in all the
// app's instances, until it's let go or its time runs out.
func ExampleCache_Lock() {
	var c cache.Cache
	ctx := context.Background()
	report := c.Lock("monthly-report", time.Minute)
	another := c.Lock("monthly-report", time.Minute)

	fmt.Println(report.Try(ctx))
	fmt.Println(another.Try(ctx))
	if err := report.Release(ctx); err != nil {
		panic(err)
	}
	fmt.Println(another.Try(ctx))
	// Output:
	// true <nil>
	// false <nil>
	// true <nil>
}
