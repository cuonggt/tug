package migratetest_test

import (
	"testing"

	"github.com/cuonggt/tug/migrate"
	"github.com/cuonggt/tug/migrate/migratetest"
)

// TestStore runs the promises a migrate.Store makes, as tests, on two of
// the app's own over one empty database, as two instances of the app
// migrating it at once.
func ExampleTestStore() {
	// The test's own, as in func TestMigrationsTable(t *testing.T).
	var t *testing.T
	// The app's Store, as the starters' migrationsTable, on one database.
	var one, another migrate.Store

	migratetest.TestStore(t, func(t *testing.T) (migrate.Store, migrate.Store) {
		return one, another
	})
}
