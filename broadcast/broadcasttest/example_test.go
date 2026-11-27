package broadcasttest_test

import (
	"testing"

	"github.com/cuonggt/tug/broadcast"
	"github.com/cuonggt/tug/broadcast/broadcasttest"
)

// TestStore runs the promises a broadcast.Store makes, as tests, on one of
// the app's own: what one publishes, another listening hears.
func ExampleTestStore() {
	// The test's own, as in func TestBroadcastsTable(t *testing.T).
	var t *testing.T

	broadcasttest.TestStore(t, func(t *testing.T) broadcast.Store {
		return &broadcasttest.Memory{} // the app's Store, as the starters' broadcasts
	})
}

// TestPresenceStore runs the promises a broadcast.PresenceStore makes, as
// tests, on one of the app's own.
func ExampleTestPresenceStore() {
	// The test's own, as in func TestPresencesTable(t *testing.T).
	var t *testing.T
	// The app's store, as the starters' presences on a test's database.
	var presence broadcast.PresenceStore

	broadcasttest.TestPresenceStore(t, func(t *testing.T) broadcast.PresenceStore {
		return presence
	})
}
