package throttletest_test

import (
	"testing"

	"github.com/cuonggt/tug/auth"
	"github.com/cuonggt/tug/auth/throttletest"
)

// TestStore runs the promises an auth.ThrottleStore makes, as tests, on
// one of the app's own, each test given one of its own to start from.
func ExampleTestStore() {
	// The test's own, as in func TestThrottleTable(t *testing.T).
	var t *testing.T
	// The app's store, as the starters' throttles on a test's database.
	var store auth.ThrottleStore

	throttletest.TestStore(t, func(t *testing.T) auth.ThrottleStore {
		return store
	})
}
