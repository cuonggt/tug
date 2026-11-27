package cachetest_test

import (
	"testing"

	"github.com/cuonggt/tug/cache"
	"github.com/cuonggt/tug/cache/cachetest"
)

// TestStore runs the promises a cache.Store makes, as tests, on one of the
// app's own, each test given one of its own to start from.
func ExampleTestStore() {
	// The test's own, as in func TestCacheTable(t *testing.T).
	var t *testing.T
	// The app's Store, as the starters' cacheTable on a test's database.
	var store cache.Store

	cachetest.TestStore(t, func(t *testing.T) cache.Store {
		return store
	})
}
